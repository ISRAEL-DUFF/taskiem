package api

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/moderation"
	"github.com/israel-duff/taskiem/engine/ops"
)

// A business's app in Discover (docs/spec/business-apps.md §6.10, phase
// A5): its business says what it is and which example cards are shown,
// Taskiem's people look at it, and then people who do not know the app yet
// can find it. Nobody can pay for a place.

// --- the business ---

// appListingOut is an app's place in Discover, as its business sees it.
type appListingOut struct {
	// On: the business wants it there.
	On    bool                 `json:"on"`
	Draft bizapps.ListingDraft `json:"draft"`
	// Examples are the cards to choose from.
	Examples []bizapps.Example `json:"examples"`
	// Waiting: it was sent, and Taskiem's people have not answered. Live is
	// what people see now.
	Waiting bool             `json:"waiting"`
	SentAt  *time.Time       `json:"sent_at,omitempty"`
	Live    *bizapps.Listing `json:"live,omitempty"`
	LiveAt  *time.Time       `json:"live_at,omitempty"`
	// Note is why Taskiem's people said no, or took it out.
	Note string `json:"note,omitempty"`
	// Changed: what is written is not what was sent last, or is live.
	Changed bool           `json:"changed"`
	Kinds   []bizapps.Kind `json:"kinds"`
	// CanExample: some of its commands can be made into an example.
	CanExample bool `json:"can_example"`
	// AppLive: the app answers people, so it can be in Discover.
	AppLive    bool `json:"app_live"`
	CanPublish bool `json:"can_publish"`
	// Open: Discover shows apps now; until then a live one waits for
	// others, From of them.
	Open bool  `json:"open"`
	From int64 `json:"from"`
}

type appListingRow struct {
	Wanted   bool
	Draft    bizapps.ListingDraft
	Examples []bizapps.Example
	Sent     *bizapps.Listing
	SentRev  int
	SentAt   *time.Time
	Live     *bizapps.Listing
	LiveAt   *time.Time
	Note     *string
}

// loadAppListing is what the business keeps; with nothing kept, a draft from
// the app itself.
func loadAppListing(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, d *bizapps.Document) (appListingRow, error) {
	var l appListingRow
	err := tx.QueryRow(ctx, `SELECT wanted, draft, examples, sent, sent_rev, sent_at, live, live_at, decided_note FROM app_listings WHERE tenant_id = $1`, tenant).
		Scan(&l.Wanted, &l.Draft, &l.Examples, &l.Sent, &l.SentRev, &l.SentAt, &l.Live, &l.LiveAt, &l.Note)
	if errors.Is(err, pgx.ErrNoRows) {
		l.Draft.Line, err = cutRunes(d.About, bizapps.MaxListingLine), nil
	}
	l.Draft = l.Draft.Clean()
	return l, err
}

// frozen is the listing as it would be sent.
func (l appListingRow) frozen() bizapps.Listing {
	out := bizapps.Listing{Kind: l.Draft.Kind, Line: l.Draft.Line, Words: l.Draft.Words, Examples: []bizapps.Example{}}
	for _, name := range l.Draft.Shown {
		if i := slices.IndexFunc(l.Examples, func(e bizapps.Example) bool { return e.Command == name }); i >= 0 {
			out.Examples = append(out.Examples, l.Examples[i])
		}
	}
	return out
}

func sameListing(a, b *bizapps.Listing) bool {
	if a == nil || b == nil {
		return a == b
	}
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	var m, n any
	_, _ = json.Unmarshal(x, &m), json.Unmarshal(y, &n)
	return reflect.DeepEqual(m, n)
}

// listedAppTx is the business's app and the version people have; errNoRows
// answers as a business with no app does.
func listedAppTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, lock bool) (businessAppRow, *bizapps.Document, error) {
	a, err := loadBusinessApp(ctx, tx, tenant, lock)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, nil, customerSendErr{http.StatusConflict, "Make your app first."}
	}
	if err != nil {
		return a, nil, err
	}
	if a.Live == nil {
		d, err := bizapps.Parse(a.Draft)
		return a, d, err
	}
	vs, err := appVersions(ctx, tx, tenant, `state = 'live'`)
	if err != nil {
		return a, nil, err
	}
	if len(vs) == 0 {
		d, err := bizapps.Parse(a.Draft)
		return a, d, err
	}
	return a, vs[0].Doc, nil
}

// answersNow reports whether an app answers everyone, and is to go on.
func (a businessAppRow) answersNow() bool {
	return a.Status == "live" && a.Live != nil && a.StoppedAt == nil && a.ClosesOn == nil
}

// getAppListing is GET /v1/app/listing.
func (s *Server) getAppListing(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	out := appListingOut{Examples: []bizapps.Example{}, Kinds: bizapps.Kinds, CanPublish: p.Can(PermAppPublish), From: s.discoverAppsFrom()}
	if err := s.tx(r, func(tx pgx.Tx) error {
		a, d, err := listedAppTx(ctx, tx, p.TenantID, false)
		if err != nil {
			return err
		}
		l, err := loadAppListing(ctx, tx, p.TenantID, d)
		if err != nil {
			return err
		}
		out.On, out.Draft, out.Examples, out.Live, out.LiveAt, out.Note = l.Wanted, l.Draft, nonNil(l.Examples), l.Live, l.LiveAt, strOr(l.Note)
		out.AppLive, out.CanExample = a.answersNow(), d.Connection != nil && len(d.ExampleCommands()) > 0
		if l.Sent != nil {
			out.Waiting, out.SentAt = true, l.SentAt
		}
		now := l.frozen()
		out.Changed = !sameListing(&now, cmp.Or(l.Sent, l.Live))
		return nil
	}); err != nil {
		s.personFail(w, r, err)
		return
	}
	var err error
	if out.Open, err = s.appsInDiscover(ctx, s.Store.Pool); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// putAppListing is PUT /v1/app/listing {on, kind, line, words, shown,
// send}: what the business writes, kept; with send, sent to Taskiem's
// people. Off takes the app out at once, and on again puts back what was
// looked at.
func (s *Server) putAppListing(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	var in struct {
		On bool `json:"on"`
		bizapps.ListingDraft
		Send bool `json:"send"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	draft := in.Clean()
	if m := draft.Problem(in.Send); m != "" {
		writeErr(w, http.StatusUnprocessableEntity, m)
		return
	}
	word := ""
	err := s.tx(r, func(tx pgx.Tx) error {
		a, d, err := listedAppTx(ctx, tx, p.TenantID, true)
		if err != nil {
			return err
		}
		if a.Status == "closed" {
			return customerSendErr{http.StatusConflict, "This app is closed."}
		}
		word = d.Handle
		l, err := loadAppListing(ctx, tx, p.TenantID, d)
		if err != nil {
			return err
		}
		for _, name := range draft.Shown {
			if !slices.ContainsFunc(l.Examples, func(e bizapps.Example) bool { return e.Command == name }) {
				return customerSendErr{http.StatusConflict, "That example is not there any more. Make the examples again."}
			}
		}
		was := l.frozen()
		l.Draft = draft
		if _, err := tx.Exec(ctx, `INSERT INTO app_listings (tenant_id, wanted, draft, updated_by) VALUES ($1, $2, $3, $4)
			ON CONFLICT (tenant_id) DO UPDATE SET wanted = $2, draft = $3, updated_at = now(), updated_by = $4`, p.TenantID, in.On, draft, p.Actor()); err != nil {
			return err
		}
		if in.Send {
			switch {
			case !in.On:
				return customerSendErr{http.StatusConflict, "Turn on In Discover first."}
			case !a.answersNow():
				return customerSendErr{http.StatusConflict, "Your app is not answering people now, so it cannot be in Discover."}
			}
			sent := l.frozen()
			if sameListing(&sent, l.Live) {
				if l.Sent == nil && sameListing(&was, l.Live) {
					return customerSendErr{http.StatusConflict, "This is what people see already."}
				}
				// Back to what people see: what was sent waits no more.
				if _, err := tx.Exec(ctx, `UPDATE app_listings SET sent = NULL WHERE tenant_id = $1`, p.TenantID); err != nil {
					return err
				}
				return auditTx(r, tx, "app.discover_withdraw", "/"+word, nil)
			}
			if err := s.listingWordsTx(ctx, tx, p.TenantID, sent); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE app_listings SET sent = $2, sent_rev = sent_rev + 1, sent_at = now(), sent_by = $3 WHERE tenant_id = $1`, p.TenantID, sent, p.Actor()); err != nil {
				return err
			}
		}
		if !in.Send && in.On == l.Wanted {
			return nil
		}
		action := map[bool]string{true: "app.discover_on", false: "app.discover_off"}[in.On]
		if in.Send {
			action = "app.discover_send"
		}
		return auditTx(r, tx, action, "/"+word, nil)
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	s.getAppListing(w, r)
}

// listingWordsTx refuses a listing with words Taskiem does not allow.
func (s *Server) listingWordsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, l bizapps.Listing) error {
	texts := []moderation.Text{{Field: "line", Text: l.Line}, {Field: "words", Text: strings.Join(l.Words, ", ")}}
	for _, e := range l.Examples {
		texts = append(texts, moderation.Text{Field: e.Command, Text: strings.Join(e.Answer.Says(), "\n")})
	}
	texts = slices.DeleteFunc(texts, func(t moderation.Text) bool { return strings.TrimSpace(t.Text) == "" })
	got, err := s.moderator().Texts(ctx, txCache{tx, tenant}, texts)
	if err != nil {
		return err
	}
	for _, f := range got.Findings {
		if got.Verdict == moderation.Blocked && f.Verdict == moderation.Blocked {
			return customerSendErr{http.StatusUnprocessableEntity, fmt.Sprintf("Taskiem does not allow “%s” (%s). Say it another way.", truncateRunes(f.Text, 60), f.Reason)}
		}
	}
	return nil
}

// makeAppExamples is POST /v1/app/listing/examples: the live app's commands
// asked on the company's test address for a customer who is nobody, and the
// cards that came back kept to choose from. What people see does not change.
func (s *Server) makeAppExamples(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	if s.appCheckLimited(w, p.TenantID) {
		return
	}
	var d *bizapps.Document
	var conn *appConnRow
	var hosts []string
	if err := s.tx(r, func(tx pgx.Tx) error {
		a, doc, err := listedAppTx(ctx, tx, p.TenantID, false)
		if err != nil {
			return err
		}
		if d = doc; a.Status == "closed" {
			return customerSendErr{http.StatusConflict, "This app is closed."}
		}
		if conn, err = loadAppConn(ctx, tx, p.TenantID); err != nil {
			return err
		}
		hosts, err = provedHosts(ctx, tx, p.TenantID)
		return err
	}); err != nil {
		s.personFail(w, r, err)
		return
	}
	if d.Connection == nil || conn == nil || len(d.ExampleCommands()) == 0 {
		writeErr(w, http.StatusConflict, "Examples are made from commands your own system answers at once, and your app has none.")
		return
	}
	if u, err := url.Parse(cmp.Or(d.Connection.TestURL, d.Connection.URL)); err != nil || !bizapps.OnHosts(u.Hostname(), hosts) {
		writeErr(w, http.StatusConflict, "Prove that this web address is yours first, under Your websites.")
		return
	}
	keys, err := s.appKeys(ctx, p.TenantID, conn)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	got, err := s.appCaller().Examples(ctx, p.TenantID, d, keys, hosts)
	if len(got) == 0 {
		why := "it answered with no card to show"
		if t := new(bizapps.Trouble); errors.As(err, &t) {
			why = t.Why
		}
		writeErr(w, http.StatusConflict, "Your system gave no example: "+why+". On its test address, let it answer the test customer with made-up figures.")
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		// Locked, as writing it is: what somebody saves now is not lost.
		a, _, err := listedAppTx(ctx, tx, p.TenantID, true)
		if err != nil {
			return err
		}
		if a.Status == "closed" {
			return customerSendErr{http.StatusConflict, "This app is closed."}
		}
		l, err := loadAppListing(ctx, tx, p.TenantID, d)
		if err != nil {
			return err
		}
		has := func(name string) bool {
			return slices.ContainsFunc(got, func(e bizapps.Example) bool { return e.Command == name })
		}
		l.Draft.Shown = slices.DeleteFunc(l.Draft.Shown, func(name string) bool { return !has(name) })
		if len(l.Draft.Shown) == 0 {
			for _, e := range got[:min(len(got), 2)] {
				l.Draft.Shown = append(l.Draft.Shown, e.Command)
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO app_listings (tenant_id, wanted, draft, examples, updated_by) VALUES ($1, false, $2, $3, $4)
			ON CONFLICT (tenant_id) DO UPDATE SET draft = $2, examples = $3, updated_at = now(), updated_by = $4`, p.TenantID, l.Draft, got, p.Actor())
		return err
	}); err != nil {
		s.personFail(w, r, err)
		return
	}
	s.getAppListing(w, r)
}

// --- Taskiem's people ---

// opsAppListing is an app's listing as the operators' list shows it.
type opsAppListing struct {
	Tenant    uuid.UUID        `json:"tenant"`
	Business  string           `json:"business"`
	CheckedAs *string          `json:"checked_as,omitempty"`
	Handle    string           `json:"handle"`
	Name      string           `json:"name"`
	Colour    string           `json:"colour"`
	Wanted    bool             `json:"wanted"`
	Sent      *bizapps.Listing `json:"sent,omitempty"`
	SentRev   int              `json:"sent_rev"`
	SentAt    *time.Time       `json:"sent_at,omitempty"`
	SentBy    *string          `json:"sent_by,omitempty"`
	Live      *bizapps.Listing `json:"live,omitempty"`
	LiveAt    *time.Time       `json:"live_at,omitempty"`
}

// opsAppListings is GET /v1/ops/app-listings?waiting=1, with how many are in
// Discover and from how many it shows them.
func (s *Server) opsAppListings(w http.ResponseWriter, r *http.Request) {
	var list []opsAppListing
	var listed int64
	err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		if err := tx.QueryRow(r.Context(), `SELECT taskiem_apps_listed()`).Scan(&listed); err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `SELECT * FROM taskiem_ops_app_listings($1)`, r.URL.Query().Get("waiting") == "1")
		if err != nil {
			return err
		}
		list, err = pgx.CollectRows(rows, pgx.RowToStructByPos[opsAppListing])
		return err
	})
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"listings": nonNil(list), "listed": listed, "from": s.discoverAppsFrom()})
}

// opsAppListingAction is POST /v1/ops/app-listings/{tenant}/{action} {rev,
// words}: put what was sent in Discover (approve), say what it needs
// (refuse), or take the app out (remove).
func (s *Server) opsAppListingAction(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	tenant, err := uuid.Parse(chi.URLParam(r, "tenant"))
	action := chi.URLParam(r, "action")
	if err != nil || !slices.Contains([]string{"approve", "refuse", "remove"}, action) {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var req struct {
		Rev    int        `json:"rev"`
		Words  string     `json:"words"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	req.Words = strings.Join(strings.Fields(req.Words), " ")
	if action != "approve" && req.Words == "" {
		writeErr(w, http.StatusUnprocessableEntity, "say why: the company is told")
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.app_listing."+action, tenant.String()) {
		return
	}
	o := operatorFrom(ctx)
	err = s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		if err := widen(tenant); err != nil {
			return err
		}
		var done bool
		if err := tx.QueryRow(ctx, `SELECT taskiem_app_listing_decide($1, $2, $3, $4, $5)`, tenant, action, req.Rev, req.Words, o.Email).Scan(&done); err != nil {
			return err
		}
		if !done {
			return fmt.Errorf("%w: that one does not wait any more; open the list again", errConflict)
		}
		detail := map[string]any{"words": req.Words, "via": "console"}
		if err := tenantAudit(r, tx, tenant, "taskiem", "app.discover_"+action, "app", detail); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.app_listing."+action, tenant.String(), detail)
	})
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	title, body := "Your app is in Discover", "People who do not know you yet can find it."
	switch action {
	case "refuse":
		title, body = "Your place in Discover needs a change", req.Words
	case "remove":
		title, body = "Taskiem took your app out of Discover", req.Words
	default:
		if open, err := s.appsInDiscover(ctx, s.Store.Pool); err == nil && !open {
			title, body = "Your app is ready for Discover", "People see apps there once a few more companies have joined."
		}
	}
	s.background(ctx, "app listing decided", func(ctx context.Context) { s.tellOwnersAt(ctx, tenant, title, body, "/app?tab=discover") })
	writeJSON(w, http.StatusOK, map[string]any{"tenant": tenant, "action": action})
}

// --- people ---

// appsShownFrom is how many apps must be in Discover before it shows them:
// a page of two says nothing (docs/spec/business-apps.md, decision 8).
const appsShownFrom = 10

func (s *Server) discoverAppsFrom() int64 {
	return cmp.Or(max(s.DiscoverAppsFrom, 0), appsShownFrom)
}

// appsInDiscover reports whether Discover shows apps now.
func (s *Server) appsInDiscover(ctx context.Context, q interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}) (bool, error) {
	var n int64
	err := q.QueryRow(ctx, `SELECT taskiem_apps_listed()`).Scan(&n)
	return n >= s.discoverAppsFrom(), err
}

// foundApp is an app in Discover, as a row.
type foundApp struct {
	Handle string `json:"handle"`
	Name   string `json:"name"`
	// Line is one line about it.
	Line    string `json:"line"`
	Colour  string `json:"colour,omitempty"`
	Company string `json:"company"`
	Kind    string `json:"kind,omitempty"`
	// Added: the person has it. Known: they chat with its business, or
	// bought from it.
	Added bool `json:"added"`
	Known bool `json:"known"`
}

// profileApp is a business's app on its page in Discover.
type profileApp struct {
	Handle string `json:"handle"`
	Name   string `json:"name"`
	About  string `json:"about"`
	Added  bool   `json:"added"`
}

const (
	appsPage   = 30
	appsAtHome = 8
	maxAppsOff = 500
)

func (s *Server) findApps(ctx context.Context, tx pgx.Tx, person uuid.UUID, words, kind string, limit, offset int) ([]foundApp, error) {
	rows, err := tx.Query(ctx, `SELECT * FROM taskiem_apps_discover($1, $2, $3, $4, $5, $6)`, person, words, kind, s.reporterDigest(person), limit, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[foundApp])
}

// homeApps are the apps on Discover's first screen; none until it shows them.
func (s *Server) homeApps(ctx context.Context, person uuid.UUID) ([]foundApp, error) {
	var out []foundApp
	err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		open, err := s.appsInDiscover(ctx, tx)
		if err != nil || !open {
			return err
		}
		out, err = s.findApps(ctx, tx, person, "", "", appsPage, 0)
		return err
	})
	// Two of theirs at most, so there is something new to find.
	mine := 0
	out = slices.DeleteFunc(out, func(a foundApp) bool {
		if a.Added {
			mine++
		}
		return a.Added && mine > 2
	})
	return out[:min(len(out), appsAtHome)], err
}

// discoverApps is POST /v1/discover/apps {q, kind, offset}: the apps in
// Discover, the person's own first, then of businesses they know. shown is
// false, with none, until there are enough.
func (s *Server) discoverApps(w http.ResponseWriter, r *http.Request) {
	person, ok := discoverPerson(w, r)
	if !ok {
		return
	}
	var in struct {
		Q      string `json:"q"`
		Kind   string `json:"kind"`
		Offset int    `json:"offset"`
	}
	if err := decodeMaybeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Q = strings.TrimSpace(in.Q)
	if len([]rune(in.Q)) > 100 {
		writeErr(w, http.StatusBadRequest, "A search is up to 100 letters.")
		return
	}
	if in.Kind != "" && !bizapps.IsKind(in.Kind) {
		writeErr(w, http.StatusBadRequest, "That is not one of the kinds of app.")
		return
	}
	if in.Offset < 0 || in.Offset > maxAppsOff {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("offset is from 0 to %d.", maxAppsOff))
		return
	}
	if !s.limiter("discover-apps:"+person.String(), 2*time.Second, 30).Allow() {
		writeErr(w, http.StatusTooManyRequests, "You are searching too fast. Wait a moment and try again.")
		return
	}
	out := struct {
		Shown bool           `json:"shown"`
		Kinds []bizapps.Kind `json:"kinds"`
		Apps  []foundApp     `json:"apps"`
		More  bool           `json:"more"`
	}{Kinds: bizapps.Kinds}
	if err := db.InPersonTx(r.Context(), s.Store.Pool, person, func(tx pgx.Tx) error {
		var err error
		if out.Shown, err = s.appsInDiscover(r.Context(), tx); err != nil || !out.Shown {
			return err
		}
		out.Apps, err = s.findApps(r.Context(), tx, person, in.Q, in.Kind, appsPage+1, in.Offset)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if out.More = len(out.Apps) > appsPage && in.Offset+appsPage <= maxAppsOff; len(out.Apps) > appsPage {
		out.Apps = out.Apps[:appsPage]
	}
	out.Apps = nonNil(out.Apps)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

// discoverApp is GET /v1/discover/apps/{handle}: one app in Discover: what
// it is, examples of its cards, what it can be asked, who runs it and what
// it asks to see.
func (s *Server) discoverApp(w http.ResponseWriter, r *http.Request) {
	person, ok := discoverPerson(w, r)
	if !ok {
		return
	}
	a, err := s.lookForApp(r.Context(), person, strings.ToLower(chi.URLParam(r, "handle")))
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var l *bizapps.Listing
	if err := s.Store.Pool.QueryRow(r.Context(), `SELECT taskiem_app_listing($1)`, a.Tenant).Scan(&l); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		s.fail(w, r, err)
		return
	}
	if l == nil {
		writeErr(w, http.StatusNotFound, "This app is not in Discover any more.")
		return
	}
	// An example of what it does not do any more is not shown.
	l.Examples = slices.DeleteFunc(nonNil(l.Examples), func(e bizapps.Example) bool { _, ok := a.Doc.Command(e.Command); return !ok })
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"app": a.out(), "kind": l.Kind, "line": l.Line, "examples": l.Examples})
}
