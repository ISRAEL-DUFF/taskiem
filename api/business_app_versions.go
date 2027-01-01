package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
)

// A business's app over time (docs/spec/business-apps.md §9.7, phase A4): a
// version for some people first, an earlier one again with one press, and a
// day it closes, which people are told of.

// appShares is whom a version may be published to, of a hundred people. The
// business's own people always have it.
var appShares = func() map[string]*int {
	n := func(v int) *int { return &v }
	return map[string]*int{"everyone": nil, "half": n(50), "some": n(10), "team": n(0)}
}()

// appShareWord is a share in the word it was asked with.
func appShareWord(share *int) string {
	switch {
	case share == nil:
		return "everyone"
	case *share == 0:
		return "team"
	case *share < 50:
		return "some"
	}
	return "half"
}

// appVersionLine is a version in the list of them.
type appVersionLine struct {
	Version int    `json:"version"`
	State   string `json:"state"`
	// Changed is what it changed from the one before it, in a few words each.
	Changed     []string   `json:"changed"`
	By          string     `json:"by,omitempty"`
	PublishedAt time.Time  `json:"published_at"`
	LiveAt      *time.Time `json:"live_at,omitempty"`
	OverAt      *time.Time `json:"over_at,omitempty"`
	// Back: it can be gone back to; BackWhy why not, for one that was live.
	Back    bool   `json:"back,omitempty"`
	BackWhy string `json:"back_why,omitempty"`
}

// appSomeOut is how a version given to some people first is doing, beside
// the one the rest have, since it was given.
type appSomeOut struct {
	Version int       `json:"version"`
	Live    int       `json:"live"`
	To      string    `json:"to"`
	Since   time.Time `json:"since"`
	// People have it, Of all who have the app.
	People     int `json:"people"`
	Of         int `json:"of"`
	Asked      int `json:"asked"`
	Missed     int `json:"missed"`
	LiveAsked  int `json:"live_asked"`
	LiveMissed int `json:"live_missed"`
}

// appBackWhy is why the app cannot go back to an earlier version with one
// press; "" when it can. Where people's details go, what opens their PINs
// and the word are never changed that way.
func appBackWhy(live, old *bizapps.Document) string {
	switch {
	case live.Handle != old.Handle:
		return "Another word"
	case old.Connection != nil && (old.Host() != live.Host() || live.Connection == nil || old.Connection.URL != live.Connection.URL):
		return "Older address"
	case old.Pin != nil && (live.Pin == nil || live.Pin.Key != old.Pin.Key):
		return "Older PIN key"
	}
	return ""
}

// businessAppVersions is GET /v1/app/versions: every version, the latest
// first, and how one given to some people is doing.
func (s *Server) businessAppVersions(w http.ResponseWriter, r *http.Request) {
	ctx, tenant := r.Context(), principalFrom(r.Context()).TenantID
	out := struct {
		Versions []appVersionLine `json:"versions"`
		Some     *appSomeOut      `json:"some,omitempty"`
	}{Versions: []appVersionLine{}}
	err := s.tx(r, func(tx pgx.Tx) error {
		a, err := loadBusinessApp(ctx, tx, tenant, false)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		vs, err := appVersions(ctx, tx, tenant, `true`)
		if err != nil {
			return err
		}
		var live *bizapps.Document
		if i := slices.IndexFunc(vs, func(v appVersionRow) bool { return v.State == "live" }); i >= 0 {
			live = vs[i].Doc
		} else if lives, err := appVersions(ctx, tx, tenant, `state = 'live'`); err != nil {
			return err
		} else if len(lives) > 0 {
			live = lives[0].Doc
			vs = append(vs, lives[0]) // older than the last twenty: gone back to
		}
		names := map[string]string{}
		for i, v := range vs {
			l := appVersionLine{Version: v.Version, State: v.State, PublishedAt: v.PublishedAt, LiveAt: v.LiveAt, OverAt: v.OverAt}
			switch {
			case i+1 < len(vs) && vs[i+1].Version == v.Version-1:
				l.Changed = bizapps.Changes(vs[i+1].Doc, v.Doc)
			case v.Version == 1:
				l.Changed = bizapps.Changes(nil, v.Doc)
			}
			l.Changed = nonNil(l.Changed)
			if v.State == "past" && v.LiveAt != nil && live != nil && a.Status != "closed" {
				l.BackWhy = appBackWhy(live, v.Doc)
				l.Back = l.BackWhy == ""
			}
			if _, ok := names[v.By]; !ok {
				var name string
				if err := tx.QueryRow(ctx, `SELECT COALESCE((SELECT name FROM users WHERE id::text = taskiem_actor_human($1)), '')`, strings.TrimPrefix(v.By, "user:")).Scan(&name); err != nil {
					return err
				}
				names[v.By] = name
			}
			l.By = names[v.By]
			out.Versions = append(out.Versions, l)
		}
		if a.Some == nil || a.Live == nil || a.SomeAt == nil {
			return nil
		}
		x := appSomeOut{Version: *a.Some, Live: *a.Live, To: appShareWord(&a.SomeShare), Since: *a.SomeAt}
		if err := tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE taskiem_app_version_of($1, $2, $3, $4, person_id) = $3), count(*) FROM app_customers WHERE tenant_id = $1 AND removed_at IS NULL`,
			tenant, *a.Live, *a.Some, a.SomeShare).Scan(&x.People, &x.Of); err != nil {
			return err
		}
		const missed = `state IN ('trouble', 'unknown')`
		if err := tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE version = $3), count(*) FILTER (WHERE version = $3 AND `+missed+`), count(*) FILTER (WHERE version = $2), count(*) FILTER (WHERE version = $2 AND `+missed+`)
			FROM app_requests WHERE tenant_id = $1 AND kind = 'command' AND created_at >= $4 AND state NOT IN ('asking', 'cancelled')`, tenant, *a.Live, *a.Some, *a.SomeAt).
			Scan(&x.Asked, &x.Missed, &x.LiveAsked, &x.LiveMissed); err != nil {
			return err
		}
		out.Some = &x
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// rollOutBusinessApp is POST /v1/app/rollout {to, version}: the version some people
// have goes to everyone, to half, to some or to the business's own people
// only, or is taken back (none) and they have the live one again. version is
// the one whoever presses it looked at: refused when it is another by now.
func (s *Server) rollOutBusinessApp(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	var req struct {
		To      string `json:"to"`
		Version int    `json:"version"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	share, ok := appShares[req.To]
	if !ok && req.To != "none" {
		s.fail(w, r, fmt.Errorf("%w: to is everyone, half, some, team or none", errBadRequest))
		return
	}
	version := 0
	var doc *bizapps.Document
	err := s.tx(r, func(tx pgx.Tx) error {
		a, err := loadBusinessApp(ctx, tx, p.TenantID, true)
		if err != nil {
			return err
		}
		if a.Some == nil || a.Status == "closed" {
			return fmt.Errorf("%w: no version is with some people now", errConflict)
		}
		if version = *a.Some; req.Version != 0 && req.Version != version {
			return fmt.Errorf("%w: version %d is with some people now, not version %d. Look at it first", errConflict, version, req.Version)
		}
		if waits, word, err := appWordWaits(ctx, tx, p.TenantID, version); err != nil {
			return err
		} else if waits != 0 && req.To == "everyone" {
			return fmt.Errorf("%w: version %d, with the word /%s, is waiting for Taskiem. Wait for that, or publish with the word you have now", errConflict, waits, word)
		}
		if req.To == "none" {
			if _, err := tx.Exec(ctx, `UPDATE business_app_versions SET state = 'past', over_at = now() WHERE tenant_id = $1 AND version = $2`, p.TenantID, version); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE business_apps SET some_version = NULL, some_share = 0, some_at = NULL, updated_by = $2 WHERE tenant_id = $1`, p.TenantID, p.Actor()); err != nil {
				return err
			}
		} else {
			if _, err := tx.Exec(ctx, `UPDATE business_app_versions SET share = $3 WHERE tenant_id = $1 AND version = $2`, p.TenantID, version, share); err != nil {
				return err
			}
			if err := appGoLiveTx(ctx, tx, p.TenantID, version, p.Actor()); err != nil {
				return err
			}
			if req.To == "everyone" {
				vs, err := appVersions(ctx, tx, p.TenantID, `state = 'live'`)
				if err != nil || len(vs) == 0 {
					return errors.Join(err, errConflict)
				}
				doc = vs[0].Doc
			}
		}
		return auditTx(r, tx, "app.rollout", "app", map[string]any{"version": version, "to": req.To})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if doc != nil {
		s.background(ctx, "app to git", func(ctx context.Context) { s.proposeAppToGit(ctx, p.TenantID, version, doc, p.Actor()) })
		s.background(ctx, "app rolled out", func(ctx context.Context) {
			s.tellOwnersGood(ctx, p.TenantID, "Your app changed", fmt.Sprintf("Version %d is with everyone now.", version), "/app")
		})
	}
	s.getBusinessApp(w, r)
}

// appWordWaits is the version that waits for Taskiem with another word than
// version's, and that word; 0 when none does. The word is the business's
// from the moment it was asked for, so nothing goes live with the old one
// beside it.
func appWordWaits(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, version int) (int, string, error) {
	var waits int
	var word string
	err := tx.QueryRow(ctx, `SELECT w.version, w.document ->> 'handle' FROM business_app_versions w JOIN business_app_versions v ON v.tenant_id = w.tenant_id AND v.version = $2
		WHERE w.tenant_id = $1 AND w.state = 'waiting' AND w.document ->> 'handle' <> v.document ->> 'handle'`, tenant, version).Scan(&waits, &word)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, "", nil
	}
	return waits, word, err
}

// errAppNotReady: an earlier version that cannot answer as things are now.
var errAppNotReady = errors.New("not ready")

// backBusinessApp is POST /v1/app/back {version}: an earlier version, once
// live, answers everyone again, at once. What is being written stays as it
// is; one that waits for Taskiem with another word is taken back.
func (s *Server) backBusinessApp(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	var req struct {
		Version int `json:"version"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	var probs []bizapps.Problem
	var old appVersionRow
	err := s.tx(r, func(tx pgx.Tx) error {
		a, err := loadBusinessApp(ctx, tx, p.TenantID, true)
		if err != nil {
			return err
		}
		if a.Status == "closed" {
			return fmt.Errorf("%w: this app is closed", errConflict)
		}
		lives, err := appVersions(ctx, tx, p.TenantID, `state = 'live'`)
		if err != nil {
			return err
		}
		olds, err := appVersions(ctx, tx, p.TenantID, fmt.Sprintf(`state = 'past' AND live_at IS NOT NULL AND version = %d`, req.Version))
		if err != nil {
			return err
		}
		if len(lives) == 0 || len(olds) == 0 {
			return fmt.Errorf("%w: that version was never live, or is live now", errConflict)
		}
		old = olds[0]
		if why := appBackWhy(lives[0].Doc, old.Doc); why != "" {
			return fmt.Errorf("%w: that version has another word, address or PIN key. Write it again and publish", errConflict)
		}
		conn, err := loadAppConn(ctx, tx, p.TenantID)
		if err != nil {
			return err
		}
		// Its workflows may be gone, or its web address no longer theirs.
		var hosts []string
		if probs, hosts, err = s.appProblems(ctx, tx, p.TenantID, old.Doc, conn); err != nil {
			return err
		}
		if len(probs) > 0 {
			return errAppNotReady
		}
		if _, err := tx.Exec(ctx, `UPDATE business_app_versions SET share = NULL, links = $3 WHERE tenant_id = $1 AND version = $2`, p.TenantID, old.Version, hosts); err != nil {
			return err
		}
		waits, _, err := appWordWaits(ctx, tx, p.TenantID, old.Version)
		if err != nil {
			return err
		}
		if waits != 0 {
			if _, err := tx.Exec(ctx, `UPDATE business_app_versions SET state = 'withdrawn' WHERE tenant_id = $1 AND version = $2`, p.TenantID, waits); err != nil {
				return err
			}
			var claimed string
			if err := tx.QueryRow(ctx, `SELECT taskiem_app_handle_claim($1, $2, $3)`, p.TenantID, old.Doc.Handle, bizapps.FoldHandle(old.Doc.Handle)).Scan(&claimed); err != nil {
				return err
			}
			if m := handleWords(old.Doc.Handle, claimed); m != "" {
				return fmt.Errorf("%w: %s", errConflict, m)
			}
		}
		if err := appGoLiveTx(ctx, tx, p.TenantID, old.Version, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "app.back", "/"+old.Doc.Handle, map[string]any{"version": old.Version, "from": lives[0].Version, "withdrawn": waits})
	})
	if errors.Is(err, errAppNotReady) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "That version cannot answer as things are now.", "code": "app_not_ready", "problems": probs, "tried": []bizapps.Tried{}})
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.background(ctx, "app to git", func(ctx context.Context) { s.proposeAppToGit(ctx, p.TenantID, old.Version, old.Doc, p.Actor()) })
	s.background(ctx, "app back", func(ctx context.Context) {
		s.tellOwnersAt(ctx, p.TenantID, "Your app went back", fmt.Sprintf("Version %d answers everyone again.", req.Version), "/app")
	})
	s.getBusinessApp(w, r)
}

// setBusinessAppInChats is PUT /v1/app/chats {show}: whether the business's
// chats with people offer its app.
func (s *Server) setBusinessAppInChats(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	var req struct {
		Show bool `json:"show"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE business_apps SET in_chats = $2, updated_by = $3 WHERE tenant_id = $1`, p.TenantID, req.Show, p.Actor())
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return auditTx(r, tx, "app.chats", "app", map[string]any{"show": req.Show})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	s.getBusinessApp(w, r)
}

// setBusinessAppOnWhatsApp is PUT /v1/app/whatsapp {on}: whether people may
// use the app in Taskiem's chat on WhatsApp. Taskiem speaks there and names
// the company, which Meta allows with the company's own yes: this is it,
// so it is off until somebody who may publish the app says so.
func (s *Server) setBusinessAppOnWhatsApp(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	var req struct {
		On bool `json:"on"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE business_apps SET on_whatsapp = $2, updated_by = $3 WHERE tenant_id = $1`, p.TenantID, req.On, p.Actor())
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return auditTx(r, tx, "app.whatsapp", "app", map[string]any{"on": req.On})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	s.getBusinessApp(w, r)
}

// --- a day it closes ---

// closeAppTx closes an app for good: nothing is answered any more, and its
// word is kept free for 12 months.
func closeAppTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, by string) error {
	for _, q := range []string{
		`UPDATE business_app_versions SET state = 'past', over_at = now() WHERE tenant_id = $1 AND state = 'some'`,
		`UPDATE business_app_versions SET state = 'withdrawn' WHERE tenant_id = $1 AND state = 'waiting'`,
		`SELECT taskiem_app_handle_mark($1, false)`,
	} {
		if _, err := tx.Exec(ctx, q, tenant); err != nil {
			return err
		}
	}
	// Nobody is paid again and again through an app that is no more.
	if err := endAgreementsTx(ctx, tx, bizapps.EndedClosed, `tenant_id = $2`, tenant); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE business_apps SET status = 'closed', some_version = NULL, some_share = 0, some_at = NULL, updated_by = $2 WHERE tenant_id = $1`, tenant, by)
	return err
}

// appDay is a day (2027-01-31) in words: 31 January, with its year when
// it is not this one.
func appDay(day string) string {
	d, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return day
	}
	if d.Year() != time.Now().In(lagos()).Year() {
		return d.Format("2 January 2006")
	}
	return d.Format("2 January")
}

// setBusinessAppClosing is PUT /v1/app/closing {on, assertion | totp}: the
// last day the app answers, confirmed as closing it is; people are told now
// and a week before it. An empty day keeps the app open, and whoever was
// told hears that too.
func (s *Server) setBusinessAppClosing(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	var req struct {
		stepUpProof
		On string `json:"on"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	var on *time.Time
	if req.On != "" {
		d, err := time.Parse(time.DateOnly, req.On)
		today := s.appToday()
		if err != nil || !d.After(today) || d.After(today.AddDate(1, 0, 0)) {
			writeErr(w, http.StatusUnprocessableEntity, "Choose a day from tomorrow, within a year.")
			return
		}
		on = &d
		if _, ok := s.personStepUp(w, r, req.stepUpProof, appCloseOp, p.TenantID.String(), "closing an app", "closing your app"); !ok {
			return
		}
	}
	// Everyone who has the app is told of each change.
	if !s.limiter("app-closing:"+p.TenantID.String(), 8*time.Hour, 4).Allow() {
		writeErr(w, http.StatusTooManyRequests, "You changed this several times today, and people are told each time. Try again tomorrow.")
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE business_apps SET closes_on = $2, updated_by = $3 WHERE tenant_id = $1 AND status IN ('live', 'paused')`, p.TenantID, on, p.Actor())
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("%w: your app is not live", errConflict)
		}
		return auditTx(r, tx, "app.closing", "app", map[string]any{"on": req.On})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	s.background(ctx, "app closing", func(ctx context.Context) {
		if on == nil {
			s.tellOwnersGood(ctx, p.TenantID, "Your app stays open", "People who were told it closes are told so.", "/app")
			return
		}
		s.tellOwnersAt(ctx, p.TenantID, "Your app closes on "+appDay(req.On), "People who have it are told now, and again a week before.", "/app")
	})
	s.getBusinessApp(w, r)
}

// appToday is the day it is in Nigeria, by the clock a message goes by.
func (s *Server) appToday() time.Time {
	n := s.appNow().In(lagos())
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

// RunAppClosings closes the apps whose last day is over, and, between 7 am
// and 9 pm, tells people which close, which were closed at once and which do
// not close after all; how many people it told.
func (s *Server) RunAppClosings(ctx context.Context) (int, error) {
	today := s.appToday()
	rows, err := s.Store.Pool.Query(ctx, `SELECT * FROM taskiem_app_closings_over($1)`, today)
	if err != nil {
		return 0, err
	}
	over, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return 0, err
	}
	var errs []error
	for _, tenant := range over {
		if err := s.closeAppOnDay(ctx, tenant, today); err != nil {
			errs = append(errs, err)
		}
	}
	if h := s.appNow().In(lagos()).Hour(); h < 7 || h >= 21 {
		return 0, errors.Join(errs...)
	}
	if rows, err = s.Store.Pool.Query(ctx, `SELECT * FROM taskiem_app_closings($1, 200)`, today); err != nil {
		return 0, errors.Join(append(errs, err)...)
	}
	due, err := pgx.CollectRows(rows, pgx.RowToStructByPos[appClosingDue])
	if err != nil {
		return 0, errors.Join(append(errs, err)...)
	}
	n := 0
	for _, d := range due {
		told, err := s.tellAppClosing(ctx, d)
		if err != nil {
			errs = append(errs, err)
		} else if told {
			n++
		}
	}
	return n, errors.Join(errs...)
}

type appClosingDue struct {
	Tenant   uuid.UUID
	Customer string
	Person   uuid.UUID
	Space    uuid.UUID
	On       *time.Time
	Told     *string
	Was      *string
}

func (s *Server) closeAppOnDay(ctx context.Context, tenant uuid.UUID, today time.Time) error {
	word := ""
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		a, err := loadBusinessApp(ctx, tx, tenant, true)
		if err != nil {
			return err
		}
		if a.Status == "closed" || a.ClosesOn == nil || !a.ClosesOn.Before(today) {
			return nil // another server did, or the day was changed
		}
		lives, err := appVersions(ctx, tx, tenant, `state = 'live'`)
		if err != nil || len(lives) == 0 {
			return err
		}
		if err := closeAppTx(ctx, tx, tenant, "taskiem"); err != nil {
			return err
		}
		word = lives[0].Doc.Handle
		return auditSystem(ctx, tx, tenant, "app", "app.close", "/"+word, map[string]any{"on": a.ClosesOn.Format(time.DateOnly)})
	})
	if err == nil && word != "" {
		s.tellOwnersAt(ctx, tenant, "Your app is closed", "/"+word+" answers nobody any more, as you set.", "/app")
	}
	return err
}

// tellAppClosing tells one person, once: written down first, so that two
// servers do not both tell.
func (s *Server) tellAppClosing(ctx context.Context, d appClosingDue) (bool, error) {
	var a *personApp
	err := s.tenantTx(ctx, d.Tenant, func(tx pgx.Tx) error {
		// The app may have changed since the list was read.
		tag, err := tx.Exec(ctx, `UPDATE app_customers c SET closing_told = $3 FROM business_apps b
			WHERE b.tenant_id = c.tenant_id AND c.tenant_id = $1 AND c.customer_id = $2 AND c.closing_told IS DISTINCT FROM $3 AND c.removed_at IS NULL AND b.closes_on IS NOT DISTINCT FROM $4::date`, d.Tenant, d.Customer, d.Told, d.On)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		a, err = liveAppTx(ctx, tx, d.Tenant, d.Customer)
		return err
	})
	if err != nil || a == nil {
		return false, err
	}
	card := newAppCard(a)
	card.View, card.Help = "staying", &a.Doc.Help
	title := a.Doc.Name + " is not closing its app"
	switch {
	case strOr(d.Told) == "closed":
		card = newAppCard(a).off(a)
		title = a.Doc.Name + " has closed its app"
	case d.On != nil:
		card.View = "closing"
		title = a.Doc.Name + " closes its app on " + appDay(card.ClosesOn)
	}
	who := appWho{person: d.Person, space: d.Space}
	m, err := s.keepAppCard(ctx, who, card)
	if err != nil || !m.kept {
		// Not told: tried again.
		return false, errors.Join(err, s.tenantTx(ctx, d.Tenant, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE app_customers SET closing_told = $3 WHERE tenant_id = $1 AND customer_id = $2`, d.Tenant, d.Customer, d.Was)
			return err
		}))
	}
	s.tellYou(ctx, d.Person, title, "Open Taskiem to read it.", "/you/taskiem", "app:"+a.Handle)
	s.chatLater(ctx, who, d.Tenant, m, "")
	return true, nil
}
