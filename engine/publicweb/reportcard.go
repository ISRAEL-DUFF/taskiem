package publicweb

import (
	"context"
	"encoding/hex"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/time/rate"

	"github.com/israel-duff/taskiem/engine/formguard"
	"github.com/israel-duff/taskiem/engine/schools"
	"github.com/israel-duff/taskiem/engine/telemetry"
)

// A report card's check, on the form host (docs/spec/school-results.md 9;
// docs/schools.md#report-cards): /rc asks for the code printed at the
// card's foot, and /rc/{code} (where the card's QR leads) says whether a
// card with that code was published and is the current one, with the
// student, class, term and average to compare with the card in hand. What
// it shows is sealed under the code, so only the code opens it.
//
// A code is twelve letters and digits, one of 32^12, so trying codes
// finds nothing. Cards published before had eight: such a code opens its
// check only together with the student's name, which the family has on
// the card and someone trying codes does not, and a wrong name is
// answered as a code no card has. Tries are slowed three ways: per
// address in this process (CardChecksPerIP); and by the misses of the
// last hour counted in the database (CardMisses), overall and for each
// school, past which every check waits CardSlowBy and the operators are
// told (TaskiemReportCardGuessing).

// CardChecksPerIP is how many codes one address may check: thirty at
// once, then one each six seconds.
var CardChecksPerIP = formguard.Bucket{Rate: rate.Every(6 * time.Second), Burst: 30}

// The misses in an hour past which every check is slowed: overall, and
// of one school's older codes with a wrong name. A school publishing a
// term's cards sees a few mistyped codes a day, not hundreds an hour.
const (
	CardMissCeiling       = 2000
	CardSchoolMissCeiling = 200
	// CardSlowBy is how long a check waits while a ceiling is passed.
	CardSlowBy = 2 * time.Second
)

// CardPressure is the misses of the last hour: every school's together,
// and one school's. Read with no school (uuid.Nil), School is the most
// any one school has.
type CardPressure struct{ All, School int }

// CardMisses counts checks that found nothing where every form host sees
// the count. school is uuid.Nil when no card had the code.
type CardMisses interface {
	Miss(ctx context.Context, school uuid.UUID) (CardPressure, error)
	Pressure(ctx context.Context, school uuid.UUID) (CardPressure, error)
}

// DBCardMisses counts with taskiem_public_report_card_miss and reads with
// taskiem_public_report_card_pressure. A reading is kept for a few
// seconds, so a check costs no extra query while nothing is wrong.
func DBCardMisses(pool *pgxpool.Pool) CardMisses { return &dbCardMisses{pool: pool} }

type dbCardMisses struct {
	pool *pgxpool.Pool
	mu   sync.Mutex
	read map[uuid.UUID]cardReading
}

type cardReading struct {
	p  CardPressure
	at time.Time
}

const cardReadingTTL = 5 * time.Second

func (d *dbCardMisses) keep(school uuid.UUID, p CardPressure) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.read == nil || len(d.read) > 2000 {
		d.read = map[uuid.UUID]cardReading{}
	}
	now := time.Now()
	d.read[school] = cardReading{p, now}
	if all, ok := d.read[uuid.Nil]; ok && school != uuid.Nil {
		// The reading with no school keeps its age, and its School is
		// the most any one school has: at least this school's.
		all.p.All, all.p.School = p.All, max(all.p.School, p.School)
		d.read[uuid.Nil] = all
	}
}

func (d *dbCardMisses) query(ctx context.Context, sql string, school uuid.UUID) (CardPressure, error) {
	var t *uuid.UUID
	if school != uuid.Nil {
		t = &school
	}
	var p CardPressure
	if err := d.pool.QueryRow(ctx, sql, t).Scan(&p.All, &p.School); err != nil {
		return CardPressure{}, err
	}
	d.keep(school, p)
	return p, nil
}

func (d *dbCardMisses) Miss(ctx context.Context, school uuid.UUID) (CardPressure, error) {
	return d.query(ctx, `SELECT all_misses, school_misses FROM taskiem_public_report_card_miss($1)`, school)
}

func (d *dbCardMisses) Pressure(ctx context.Context, school uuid.UUID) (CardPressure, error) {
	d.mu.Lock()
	r, ok := d.read[school]
	d.mu.Unlock()
	if ok && time.Since(r.at) < cardReadingTTL {
		return r.p, nil
	}
	return d.query(ctx, `SELECT all_misses, school_misses FROM taskiem_public_report_card_pressure($1)`, school)
}

// cardSlow makes a check wait while the misses of the last hour are past
// a ceiling, overall (school uuid.Nil) or for the school, and tells the
// operators. A count that cannot be read slows nothing.
func (s *Server) cardSlow(ctx context.Context, school uuid.UUID) {
	s.cardSlowFor(ctx, school, false)
}

// cardSlowOlder makes a check of an older code wait while any one
// school's misses of the last hour are past its ceiling. It asks nothing
// of the code, so a code a card has and one no card has wait alike: only
// a wrong name for an older code counts for a school, so this is what
// slows guessing at names without the wait saying which codes exist.
func (s *Server) cardSlowOlder(ctx context.Context) {
	s.cardSlowFor(ctx, uuid.Nil, true)
}

func (s *Server) cardSlowFor(ctx context.Context, school uuid.UUID, anySchool bool) {
	if s.CardMisses == nil {
		return
	}
	p, err := s.CardMisses.Pressure(ctx, school)
	if err != nil {
		s.Logger.Warn("form host: reading report card misses", "err", err)
		return
	}
	switch {
	case anySchool || school != uuid.Nil:
		if p.School <= CardSchoolMissCeiling {
			return
		}
	case p.All <= CardMissCeiling:
		return
	}
	telemetry.CardChecksSlowed.Inc()
	if s.tripNotes.Allow("report cards " + school.String()) {
		s.Logger.Warn("form host: report card checks are slowed: too many found nothing in the last hour", "tenant", school, "misses", p.All, "school_misses", p.School)
	}
	wait := s.cardWait
	if wait == nil {
		wait = func(ctx context.Context, d time.Duration) {
			select {
			case <-ctx.Done():
			case <-time.After(d):
			}
		}
	}
	wait(ctx, CardSlowBy)
}

// cardMiss counts a check that found nothing.
func (s *Server) cardMiss(ctx context.Context, school uuid.UUID) {
	if s.CardMisses == nil {
		return
	}
	if _, err := s.CardMisses.Miss(context.WithoutCancel(ctx), school); err != nil {
		s.Logger.Warn("form host: counting a report card miss", "err", err)
	}
}

const (
	msgCardCode   = "A code is twelve letters and digits (eight on an older card), as printed at the foot of the card."
	msgNoCard     = "No report card has this code. Check each letter: a forged card has no code that works."
	msgNoCardName = "No report card has this code and name. Check each letter of the code, and type the student's surname as the card spells it."
)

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
	// AskName: the code is an older, shorter one, so the form asks for
	// the student's surname too, at NameAction.
	AskName    bool
	NameAction string
}

// serveReportCard serves /rc and /rc/{code}.
func (s *Server) serveReportCard(w http.ResponseWriter, r *http.Request, typed string) {
	// A name for an older code is posted, so it stays out of addresses.
	named := r.Method == http.MethodPost && typed != ""
	if r.Method != http.MethodGet && r.Method != http.MethodHead && !named {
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
			form(http.StatusOK, q, msgCardCode)
			return
		}
		http.Redirect(w, r, "/rc/"+url.PathEscape(code), http.StatusSeeOther)
		return
	}
	code, ok := schools.CardCode(typed)
	if !ok {
		form(http.StatusNotFound, typed, msgCardCode)
		return
	}
	old := len(code) == schools.OldCodeLength
	// An older code: asked for the name with it, whether or not a card
	// has the code, so the question says nothing.
	ask := func(status int, msg string) {
		s.renderPrivate(w, r, status, "reportcard.html", cardCheckData{pageData: pageData{Title: "Check a report card", Lang: "en", Look: s.lookFor(r.Context(), uuid.Nil, "Taskiem")},
			Business: "Taskiem", Code: schools.ShowCode(code), Error: msg, AskName: true, NameAction: "/rc/" + url.PathEscape(code)})
	}
	if named && !old {
		http.Redirect(w, r, "/rc/"+url.PathEscape(code), http.StatusSeeOther)
		return
	}
	if old && !named {
		ask(http.StatusOK, "")
		return
	}
	name := ""
	if named {
		r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
		if err := r.ParseForm(); err != nil {
			ask(http.StatusBadRequest, "Type the student's surname as the card spells it.")
			return
		}
		name = r.PostForm.Get("name")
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
	s.cardSlow(r.Context(), uuid.Nil)
	c, ok, err := s.ReportCards(r.Context(), schools.CardCodeHash(s.CardKey, code))
	if err != nil {
		s.tryLater(w, r, "report card", err)
		return
	}
	if old {
		// Before anything is known of the code: both answers wait alike.
		s.cardSlowOlder(r.Context())
	}
	if !ok {
		s.cardMiss(r.Context(), uuid.Nil)
		if old {
			ask(http.StatusNotFound, msgNoCardName)
			return
		}
		form(http.StatusNotFound, schools.ShowCode(code), msgNoCard)
		return
	}
	if !old {
		s.cardSlow(r.Context(), c.Tenant)
	}
	if old && len(c.View) == 0 {
		// The student was erased, and the name went with them: an older
		// code shows nothing without the name, so this one shows nothing.
		s.cardMiss(r.Context(), c.Tenant)
		ask(http.StatusNotFound, msgNoCardName)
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
	if old && !schools.NameOnCard(v.Student, name) {
		s.cardMiss(r.Context(), c.Tenant)
		ask(http.StatusNotFound, msgNoCardName)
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
