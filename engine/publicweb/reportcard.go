package publicweb

import (
	"context"
	"encoding/hex"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/time/rate"

	"github.com/israel-duff/taskiem/engine/formguard"
	"github.com/israel-duff/taskiem/engine/schools"
)

// A report card's check, on the form host (docs/spec/school-results.md 9;
// docs/schools.md#report-cards): /rc asks for the code printed at the
// card's foot, and /rc/{code} (where the card's QR leads) says whether a
// card with that code was published and is the current one, with the
// student, class, term and average to compare with the card in hand. What
// it shows is sealed under the code, so only the code opens it; too many
// tries from one address are slowed down.

// CardChecksPerIP is how many codes one address may check: thirty at
// once, then one each six seconds. A code is one of 32^8, so guessing
// finds nothing; the limit keeps it so.
var CardChecksPerIP = formguard.Bucket{Rate: rate.Every(6 * time.Second), Burst: 30}

// ReportCardFound is a card found by its code's hash.
type ReportCardFound struct {
	Tenant     uuid.UUID
	Business   string
	Card       uuid.UUID
	MadeAt     time.Time
	ReplacedAt *time.Time
	View       []byte
}

// ReportCards reads a card by its code's hash; ok is false for no card
// or an inactive school.
type ReportCards func(ctx context.Context, codeHash []byte) (ReportCardFound, bool, error)

// DBReportCards reads cards with taskiem_public_report_card and the
// school's name with taskiem_public_brand.
func DBReportCards(pool *pgxpool.Pool) ReportCards {
	return func(ctx context.Context, codeHash []byte) (ReportCardFound, bool, error) {
		var c ReportCardFound
		var business *string
		err := pool.QueryRow(ctx, `SELECT c.tenant_id, c.card_id, c.made_at, c.replaced_at, c.check_view, taskiem_public_brand(c.tenant_id)->>'name'
			FROM taskiem_public_report_card($1) c`, codeHash).Scan(&c.Tenant, &c.Card, &c.MadeAt, &c.ReplacedAt, &c.View, &business)
		if errors.Is(err, pgx.ErrNoRows) {
			return ReportCardFound{}, false, nil
		}
		if err != nil {
			return ReportCardFound{}, false, err
		}
		if business != nil {
			c.Business = *business
		}
		return c, true, nil
	}
}

// cardFact is one line of what a check shows.
type cardFact struct{ Label, Value string }

// cardCheckData is the check page's input: the form, or what a code
// found.
type cardCheckData struct {
	pageData
	Business string
	Home     string
	// Found: "genuine" or "replaced"; "" shows the form.
	Found   string
	Heading string
	Message string
	Facts   []cardFact
	Note    string
	Code    string
	Error   string
}

// serveReportCard serves /rc and /rc/{code}.
func (s *Server) serveReportCard(w http.ResponseWriter, r *http.Request, typed string) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("X-Robots-Tag", "noindex")
	w.Header().Set("Referrer-Policy", "no-referrer")
	form := func(status int, code, msg string) {
		s.renderPrivate(w, r, status, "reportcard.html", cardCheckData{pageData: pageData{Title: "Check a report card", Lang: "en", Look: s.lookFor(r.Context(), uuid.Nil, "Taskiem")},
			Business: "Taskiem", Code: code, Error: msg})
	}
	// The form's answer comes as ?code=; it moves to the card's own address.
	if typed == "" {
		q := r.URL.Query().Get("code")
		if q == "" {
			form(http.StatusOK, "", "")
			return
		}
		code, ok := schools.CardCode(q)
		if !ok {
			form(http.StatusOK, q, "A code is eight letters and digits, as printed at the foot of the card.")
			return
		}
		http.Redirect(w, r, "/rc/"+url.PathEscape(code), http.StatusSeeOther)
		return
	}
	code, ok := schools.CardCode(typed)
	if !ok {
		form(http.StatusNotFound, typed, "A code is eight letters and digits, as printed at the foot of the card.")
		return
	}
	ip := formguard.HashIP(s.ipHashKey(), s.ClientIP(r), s.now())
	if s.CardChecks != nil && !s.CardChecks.Allow(hex.EncodeToString(ip[:])) {
		w.Header().Set("Retry-After", "60")
		form(http.StatusTooManyRequests, schools.ShowCode(code), "Too many tries from this connection. Please wait a few minutes and try again.")
		return
	}
	if s.ReportCards == nil {
		form(http.StatusServiceUnavailable, schools.ShowCode(code), "Report cards can't be checked here yet. Please try again later.")
		return
	}
	c, ok, err := s.ReportCards(r.Context(), schools.CardCodeHash(s.CardKey, code))
	if err != nil {
		s.tryLater(w, r, "report card", err)
		return
	}
	if !ok {
		form(http.StatusNotFound, schools.ShowCode(code), "No report card has this code. Check each letter: a forged card has no code that works.")
		return
	}
	lagos, _ := time.LoadLocation("Africa/Lagos")
	if lagos == nil {
		lagos = time.UTC
	}
	if len(c.View) == 0 {
		// The student was erased: the card was published, but whose it
		// was is gone.
		business := c.Business
		if business == "" {
			business = "The school"
		}
		d := cardCheckData{pageData: pageData{Lang: "en", Look: s.lookFor(r.Context(), c.Tenant, business)}, Business: business, Code: schools.ShowCode(code)}
		d.Title, d.Found, d.Heading = "A report card", "erased", "A report card from "+business
		d.Message = business + " published this card, but the student's details have since been erased, so they can't be shown here."
		d.Facts = []cardFact{{"Published", c.MadeAt.In(lagos).Format("2 Jan 2006")}}
		if c.ReplacedAt != nil {
			d.Facts = append(d.Facts, cardFact{"Replaced", c.ReplacedAt.In(lagos).Format("2 Jan 2006")})
		}
		d.Facts = append(d.Facts, cardFact{"Code", d.Code})
		d.Note = "Ask the school if you need to know more about this card."
		s.renderPrivate(w, r, http.StatusOK, "reportcard.html", d)
		return
	}
	v, err := schools.OpenCardCheck(code, c.Card, c.View)
	if err != nil {
		s.tryLater(w, r, "report card", err)
		return
	}
	business := c.Business
	if business == "" {
		business = v.School
	}
	avg := "–"
	if v.Average != nil {
		avg = strconv.FormatFloat(*v.Average, 'f', 1, 64)
	}
	d := cardCheckData{pageData: pageData{Lang: "en", Look: s.lookFor(r.Context(), c.Tenant, business)}, Business: business, Code: schools.ShowCode(code)}
	if c.ReplacedAt == nil {
		d.Title, d.Found, d.Heading = "A genuine report card", "genuine", "A genuine report card"
		d.Message = business + " published this card, and it is the current one."
		d.Facts = []cardFact{{"Student", v.Student}, {"Class", v.Class}, {"Term", v.Term}, {"Average", avg}}
		d.Note = "Check the name and average match the card in your hand. Scores are not shown here."
		if v.SessionAverage != nil {
			d.Facts = append(d.Facts, cardFact{"Session average", strconv.FormatFloat(*v.SessionAverage, 'f', 1, 64)})
			d.Note = "Check the name and averages match the card in your hand. Scores are not shown here."
		}
		d.Facts = append(d.Facts, cardFact{"Published", c.MadeAt.In(lagos).Format("2 Jan 2006")}, cardFact{"Code", d.Code})
	} else {
		d.Title, d.Found, d.Heading = "This card was replaced", "replaced", "This card was replaced"
		d.Message = business + " corrected " + v.Student + "'s " + v.Term + " result on " + c.ReplacedAt.In(lagos).Format("2 Jan 2006") + ". Ask the school for the new card."
		d.Facts = []cardFact{{"Student", v.Student}, {"Class", v.Class}, {"Average on this card", avg}}
		if v.SessionAverage != nil {
			d.Facts = append(d.Facts, cardFact{"Session average on this card", strconv.FormatFloat(*v.SessionAverage, 'f', 1, 64)})
		}
		d.Facts = append(d.Facts, cardFact{"Code", d.Code})
	}
	s.renderPrivate(w, r, http.StatusOK, "reportcard.html", d)
}
