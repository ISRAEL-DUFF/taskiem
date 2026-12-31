package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/discover"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/ops"
)

// Discover (docs/spec/taskiem-for-everyone.md §10, engine/discover): the
// public finding businesses in the Taskiem app, kept apart from Explore.
//
// A person signed in (a personal session, or a business session for its
// person; never an API key) searches the listings by name, what they want
// and area, opens a business's profile, starts a chat with it through the
// customer door (POST /v1/me/chats {business_id, from: "discover"}) and
// reports a listing. Everything is read through the narrow definers, so
// nothing of a business beyond its listing is reached, and nothing of a
// search is kept: a person's place comes in the request body, for that
// search only, and is never written or logged.
//
// The market (§10.1) reads the products and services of the listed
// businesses: POST /v1/discover/items (filtered, sorted, in pages) and
// POST /v1/discover/home (the first screen in one call), POSTs as the
// search is, to keep the person's place out of addresses; an item's page
// (GET /v1/discover/{business}/items/{item}) and a service's free times
// (GET /v1/discover/{business}/services/{service}/times), without a chat,
// look through the customer door (customer.look, discover_item.go).
//
// A business turns its listing on or off and gives what it lacks in
// GET/PUT /v1/settings/discover. Taskiem's moderators take a listing out
// or put it back (POST /v1/ops/discover/{tenant}/{remove,restore}).

func (s *Server) discoverRoutes(r chi.Router) {
	r.Post("/discover/search", s.discoverSearch)
	r.Get("/discover/categories", s.discoverCategories)
	r.Post("/discover/items", s.discoverItems)
	r.Post("/discover/home", s.discoverHome)
	r.Post("/discover/apps", s.discoverApps)
	r.Get("/discover/apps/{handle}", s.discoverApp)
	r.Get("/discover/{business}", s.discoverProfile)
	r.Post("/discover/{business}/report", s.discoverReport)
	r.Get("/discover/{business}/items/{item}", s.discoverItemRoute)
	r.Get("/discover/{business}/services/{service}/times", s.discoverServiceTimes)
}

// discoverPerson is the person a Discover route is for: any user session
// for its own person; API keys, embed users and agents are refused.
func discoverPerson(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	person, err := personOf(r)
	if err != nil {
		writeErr(w, http.StatusForbidden, "Discover is for a person signed in to their own account.")
		return uuid.Nil, false
	}
	return person, true
}

// discoverSearch is POST /v1/discover/search {q, area, category,
// categories, near: {lat, lng}, offset}: listings (in any of the
// categories), nearest first when near is given. A POST,
// so the person's place travels in the body, where no address bar,
// history or access log keeps it.
func (s *Server) discoverSearch(w http.ResponseWriter, r *http.Request) {
	person, ok := discoverPerson(w, r)
	if !ok {
		return
	}
	var in discover.Query
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Words, in.Area, in.Category = strings.TrimSpace(in.Words), strings.TrimSpace(in.Area), strings.TrimSpace(in.Category)
	if utf8.RuneCountInString(in.Words) > 100 || utf8.RuneCountInString(in.Area) > 80 {
		writeErr(w, http.StatusBadRequest, "A search is up to 100 letters, and an area up to 80.")
		return
	}
	// One category (the apps before Filters) or several, together; each
	// one of Discover's, each once, so never more than there are.
	if len(in.Categories) > discover.MaxCategories {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("A search names up to %d categories.", discover.MaxCategories))
		return
	}
	for _, c := range in.Wanted() {
		if !links.IsCategory(c) {
			writeErr(w, http.StatusBadRequest, "That is not one of Discover's categories.")
			return
		}
	}
	if !okNear(in.Near) {
		writeErr(w, http.StatusBadRequest, badNear)
		return
	}
	if in.Offset < 0 || in.Offset > discover.MaxOffset {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("offset is from 0 to %d.", discover.MaxOffset))
		return
	}
	if !s.limiter("discover-search:"+person.String(), 2*time.Second, 30).Allow() {
		writeErr(w, http.StatusTooManyRequests, "You are searching too fast. Wait a moment and try again.")
		return
	}
	results, more, err := discover.Search(r.Context(), s.Store.Pool, in, time.Now())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"results": results, "more": more})
}

// badNear: a place that is not a latitude and a longitude.
const badNear = "near is a latitude (-90 to 90) and a longitude (-180 to 180)."

func okNear(near *discover.Location) bool {
	return near == nil || !(math.IsNaN(near.Lat) || math.IsNaN(near.Lng) || near.Lat < -90 || near.Lat > 90 || near.Lng < -180 || near.Lng > 180)
}

// decodeMaybeBody decodes a JSON body as decodeBody does; no body at all
// is an empty one.
func decodeMaybeBody(r *http.Request, v any) error {
	err := decodeBody(r, v)
	if errors.Is(err, io.EOF) {
		return nil
	}
	return err
}

// marketRequest is what the market is asked: the body of POST
// /v1/discover/items (and, of it, area and near, of POST
// /v1/discover/home).
type marketRequest struct {
	Kind       string             `json:"kind"`
	Words      string             `json:"q"`
	Category   string             `json:"category"`
	Area       string             `json:"area"`
	Near       *discover.Location `json:"near"`
	OpenNow    bool               `json:"open_now"`
	DeliversTo string             `json:"delivers_to"`
	MinKobo    *int64             `json:"min_kobo"`
	MaxKobo    *int64             `json:"max_kobo"`
	Sort       string             `json:"sort"`
	Offset     int                `json:"offset"`
}

// discoverItems is POST /v1/discover/items {kind, q, category, area,
// near: {lat, lng}, open_now, delivers_to, min_kobo, max_kobo, sort,
// offset}: the market (§10.1), the products and services of the
// businesses shown in Discover, in pages of 20: kind (product or service;
// both), q (an item's name, description and category, the business's
// name), category (one of the businesses'), area, near (how far, and the
// nearest first), open_now, delivers_to (an area the shop delivers to),
// min_kobo and max_kobo, sort (nearest, price_up, price_down; nearest by
// default with near, else the best matches, those with a photo, then the
// newest) and offset. Never a business the person reported. A POST, as
// the search is, so the person's place travels in the body, where no
// address bar, history or access log keeps it; nothing of the request is
// kept.
func (s *Server) discoverItems(w http.ResponseWriter, r *http.Request) {
	person, ok := discoverPerson(w, r)
	if !ok {
		return
	}
	var req marketRequest
	if err := decodeMaybeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	in := discover.MarketQuery{Kind: strings.TrimSpace(req.Kind), Words: strings.TrimSpace(req.Words), Category: strings.TrimSpace(req.Category),
		Area: strings.TrimSpace(req.Area), DeliversTo: strings.TrimSpace(req.DeliversTo), Sort: strings.TrimSpace(req.Sort), Near: req.Near,
		OpenNow: req.OpenNow, MinKobo: req.MinKobo, MaxKobo: req.MaxKobo, Offset: req.Offset}
	if in.Kind != "" && in.Kind != discover.KindProduct && in.Kind != discover.KindService {
		writeErr(w, http.StatusBadRequest, "kind is product or service.")
		return
	}
	if utf8.RuneCountInString(in.Words) > 100 || utf8.RuneCountInString(in.Area) > 80 || utf8.RuneCountInString(in.DeliversTo) > 80 {
		writeErr(w, http.StatusBadRequest, "A search is up to 100 letters, and an area up to 80.")
		return
	}
	if in.Category != "" && !links.IsCategory(in.Category) {
		writeErr(w, http.StatusBadRequest, "That is not one of Discover's categories.")
		return
	}
	if !okNear(in.Near) {
		writeErr(w, http.StatusBadRequest, badNear)
		return
	}
	for _, p := range []struct {
		name string
		v    *int64
	}{{"min_kobo", in.MinKobo}, {"max_kobo", in.MaxKobo}} {
		if p.v != nil && *p.v < 0 {
			writeErr(w, http.StatusBadRequest, p.name+" is a whole number of kobo, 0 or more.")
			return
		}
	}
	switch in.Sort {
	case "":
		if in.Near != nil {
			in.Sort = discover.SortNearest
		}
	case discover.SortNearest, discover.SortPriceUp, discover.SortPriceDown:
	default:
		writeErr(w, http.StatusBadRequest, "sort is nearest, price_up or price_down.")
		return
	}
	if in.Offset < 0 || in.Offset > discover.MaxOffset {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("offset is from 0 to %d.", discover.MaxOffset))
		return
	}
	if !s.limiter("discover-search:"+person.String(), 2*time.Second, 30).Allow() {
		writeErr(w, http.StatusTooManyRequests, "You are searching too fast. Wait a moment and try again.")
		return
	}
	in.Reporter = s.reporterDigest(person)
	items, more, err := discover.Market(r.Context(), s.Store.Pool, in, time.Now())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "more": more})
}

// discoverHome is POST /v1/discover/home {area, near: {lat, lng}}: the
// market's first screen in one call: a row for each category with
// products in the area (3 or more, up to 10 each), the Book row (up to 10
// services with a free time, the soonest first) and up to 10 businesses
// open now, the nearest first. When the area has none of them, anywhere:
// scope says which (area or anywhere). A POST, so the place is never in
// an address.
func (s *Server) discoverHome(w http.ResponseWriter, r *http.Request) {
	person, ok := discoverPerson(w, r)
	if !ok {
		return
	}
	var in struct {
		Area string             `json:"area"`
		Near *discover.Location `json:"near"`
	}
	if err := decodeMaybeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	area := strings.TrimSpace(in.Area)
	if utf8.RuneCountInString(area) > 80 {
		writeErr(w, http.StatusBadRequest, "An area is up to 80 letters.")
		return
	}
	if !okNear(in.Near) {
		writeErr(w, http.StatusBadRequest, badNear)
		return
	}
	if !s.limiter("discover-search:"+person.String(), 2*time.Second, 30).Allow() {
		writeErr(w, http.StatusTooManyRequests, "You are searching too fast. Wait a moment and try again.")
		return
	}
	var out struct {
		discover.Home
		// Apps are companies' apps for the Taskiem chat, once there are enough.
		Apps []foundApp `json:"apps,omitempty"`
	}
	var err error
	if out.Home, err = discover.HomeOf(r.Context(), s.Store.Pool, area, in.Near, s.reporterDigest(person), time.Now()); err != nil {
		s.fail(w, r, err)
		return
	}
	if out.Apps, err = s.homeApps(r.Context(), person); err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

// discoverCategories is GET /v1/discover/categories: the categories a
// listing has, in the order Discover shows them.
func (s *Server) discoverCategories(w http.ResponseWriter, r *http.Request) {
	if _, ok := discoverPerson(w, r); !ok {
		return
	}
	type category struct {
		Key  string `json:"key"`
		Name string `json:"name"`
	}
	out := []category{}
	for _, c := range links.Categories {
		out = append(out, category{Key: c.Key, Name: c.Name})
	}
	writeJSON(w, http.StatusOK, map[string]any{"categories": out})
}

// notInDiscover is what a person is told of a business whose listing is
// gone (never listed, turned off, taken out or hidden): the app and the
// web show it as it comes.
const notInDiscover = "This business is not in Discover any more."

// discoverProfile is GET /v1/discover/{business}: a business's profile in
// Discover, with the person's own chat with it when they have one (Their
// shop and Book open in that chat, as its tools). 404 for a business that
// is not listed, or whose listing may not be shown now.
func (s *Server) discoverProfile(w http.ResponseWriter, r *http.Request) {
	person, ok := discoverPerson(w, r)
	if !ok {
		return
	}
	business, err := uuid.Parse(chi.URLParam(r, "business"))
	if err != nil {
		writeErr(w, http.StatusNotFound, notInDiscover)
		return
	}
	if !s.limiter("discover-profile:"+person.String(), time.Second, 60).Allow() {
		writeErr(w, http.StatusTooManyRequests, "Too many tries. Wait a moment and try again.")
		return
	}
	type profileOut struct {
		discover.Profile
		// Chat is the person's own conversation with the business, when
		// they have one.
		Chat *uuid.UUID `json:"chat,omitempty"`
		// App is the business's own app for the Taskiem chat, when it
		// offers one.
		App *profileApp `json:"app,omitempty"`
	}
	var out profileOut
	err = db.InPersonTx(r.Context(), s.Store.Pool, person, func(tx pgx.Tx) error {
		var err error
		if out.Profile, err = discover.ProfileOf(r.Context(), tx, business, time.Now()); err != nil {
			return err
		}
		var chat uuid.UUID
		err = tx.QueryRow(r.Context(), `SELECT id FROM person_conversations WHERE person_id = $1 AND tenant_id = $2`, person, business).Scan(&chat)
		if err == nil {
			out.Chat = &chat
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		var app profileApp
		err = tx.QueryRow(r.Context(), `SELECT handle, name, about, added FROM taskiem_app_offered($1, $2)`, person, business).Scan(&app.Handle, &app.Name, &app.About, &app.Added)
		if err == nil {
			out.App = &app
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	})
	if errors.Is(err, discover.ErrNotFound) {
		writeErr(w, http.StatusNotFound, notInDiscover)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

// discoverReport is POST /v1/discover/{business}/report {reason, note}: a
// report on a listing to Taskiem's moderators, beside the reports on
// pages. Three counting reports from different people (an account at
// least 7 days old, not one whose earlier reports were dismissed) put the
// listing first in the moderators' queue, and hide it when one says scam
// (engine/discover FlagAtReporters). Twelve Discover reports in two hours
// per person, three a day per listing, are kept in the database.
func (s *Server) discoverReport(w http.ResponseWriter, r *http.Request) {
	person, ok := discoverPerson(w, r)
	if !ok {
		return
	}
	business, err := uuid.Parse(chi.URLParam(r, "business"))
	if err != nil {
		writeErr(w, http.StatusNotFound, notInDiscover)
		return
	}
	var in struct {
		Reason string `json:"reason"`
		Note   string `json:"note"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	switch in.Reason {
	case "scam", "impersonation", "prohibited", "offensive", "other":
	default:
		writeErr(w, http.StatusBadRequest, "reason is scam, impersonation, prohibited, offensive or other")
		return
	}
	in.Note = strings.TrimSpace(in.Note)
	if utf8.RuneCountInString(in.Note) > 500 {
		writeErr(w, http.StatusBadRequest, "A note is up to 500 characters.")
		return
	}
	if !s.limiter("person-report:"+person.String(), 2*time.Hour, 12).Allow() {
		writeErr(w, http.StatusTooManyRequests, "You have sent many reports. Try again later.")
		return
	}
	var taken string
	err = db.InPersonTx(r.Context(), s.Store.Pool, person, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT taskiem_discover_report($1, $2, $3, $4, $5)`, person, business, in.Reason, in.Note, s.reporterDigest(person)).Scan(&taken)
	})
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "P0002" {
		writeErr(w, http.StatusNotFound, notInDiscover)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	switch taken {
	case "taken":
	case "listing":
		writeErr(w, http.StatusTooManyRequests, "You have reported this business several times today. Taskiem's moderators have your reports.")
		return
	default:
		writeErr(w, http.StatusTooManyRequests, "You have sent many reports. Try again later.")
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"reported": true, "words": "Thank you. Taskiem's moderators will look at this business."})
}

// reporterDigest names a reporter to the reports, only to count different
// people: keyed with the chat links' key where there is one.
func (s *Server) reporterDigest(person uuid.UUID) []byte {
	msg := []byte("discover reporter:" + person.String())
	if s.ChatLinks.Ready() {
		m := hmac.New(sha256.New, s.ChatLinks.Key)
		m.Write(msg)
		return m.Sum(nil)
	}
	h := sha256.Sum256(msg)
	return h[:]
}

// --- the business's settings ---

// getDiscoverSettings is GET /v1/settings/discover: the switch, what the
// listing lacks, why it is hidden, and the listing as it would show.
func (s *Server) getDiscoverSettings(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var out discover.Settings
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, err = discover.RefreshTx(r.Context(), tx, p.TenantID, s.previewDomain())
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// putDiscoverSettings is PUT /v1/settings/discover: turns the listing on or
// off, and gives its own category, area, hours and place; the listing is
// written again at once. Audited as discover.settings.
func (s *Server) putDiscoverSettings(w http.ResponseWriter, r *http.Request) {
	var in discover.SettingsIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var out discover.Settings
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, err = discover.SaveTx(r.Context(), tx, p.TenantID, in, p.ActorType()+":"+p.Actor(), s.previewDomain())
		switch {
		case errors.Is(err, discover.ErrWorkspace):
			return err
		case errors.Is(err, discover.ErrInvalid):
			return fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(err.Error(), "discover: invalid: "))
		case err != nil:
			return err
		}
		return auditTx(r, tx, "discover.settings", "discover", map[string]any{"listed": out.Listed, "chosen": out.Chosen, "category": out.Category,
			"area": out.Area, "own_hours": out.Hours != nil, "location": out.Location != nil, "shown": out.Shown})
	})
	if errors.Is(err, discover.ErrWorkspace) {
		writeErr(w, http.StatusConflict, "A workflows workspace is not listed in Discover. Turn on an area of a business first.")
		return
	}
	if errors.Is(err, errConflict) {
		writeErr(w, http.StatusConflict, strings.TrimPrefix(err.Error(), "conflict: "))
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// --- the moderators ---

// opsDiscoverStanding is GET /v1/ops/discover/{tenant}: whether customers
// find the business in Discover and, when they do not, why.
func (s *Server) opsDiscoverStanding(w http.ResponseWriter, r *http.Request) {
	tenant, ok := opsID(w, r, "tenant", "business")
	if !ok {
		return
	}
	var out discover.Standing
	err := db.InTenantTx(r.Context(), s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) (err error) {
		out, err = discover.StandingTx(r.Context(), tx, tenant, s.previewDomain())
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, errNotFoundTenant.Error())
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// opsDiscoverAction is POST /v1/ops/discover/{tenant}/{remove,restore}: a
// moderator takes a listing out of Discover (a reason is required; the
// owners are told it) or puts it back. Open reports on it are acted on, or
// dismissed: restore on a listing that was not taken out is how its
// reports are dismissed (the reports' own buttons refuse a Discover
// report). A passkey step-up; audited in both chains.
func (s *Server) opsDiscoverAction(w http.ResponseWriter, r *http.Request) {
	tenant, err := uuid.Parse(chi.URLParam(r, "tenant"))
	action := chi.URLParam(r, "action")
	if err != nil || (action != "remove" && action != "restore") {
		writeErr(w, http.StatusNotFound, "the action is remove or restore")
		return
	}
	var req struct {
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	req.Reason = strings.TrimSpace(req.Reason)
	if action == "remove" && (req.Reason == "" || utf8.RuneCountInString(req.Reason) > 500) {
		writeErr(w, http.StatusUnprocessableEntity, "taking a listing out needs a reason (up to 500 characters): the owner is told")
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.discover."+action, tenant.String()) {
		return
	}
	o := operatorFrom(r.Context())
	var out discover.Settings
	err = s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		ctx := r.Context()
		if err := widen(tenant); err != nil {
			return err
		}
		var err error
		if out, err = discover.RemoveTx(ctx, tx, tenant, action == "restore", req.Reason, o.Actor(), s.previewDomain()); err != nil {
			return err
		}
		if err := tenantAudit(r, tx, tenant, o.Actor(), "discover."+action, tenant.String(), map[string]any{"reason": req.Reason}); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.discover."+action, tenant.String(), map[string]any{"reason": req.Reason})
	})
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	if action == "remove" {
		s.tellOwnersAt(r.Context(), tenant, "Your listing was taken out of Discover", req.Reason+" Customers can still reach you through your chat link.", discover.SettingsPath)
	} else if out.WasRemoved {
		// Restoring a listing that was not taken out only dismisses its
		// reports: the owners have nothing to hear.
		s.tellOwnersGood(r.Context(), tenant, "Your listing is back in Discover", "Taskiem put your listing back in Discover.", discover.SettingsPath)
	}
	writeJSON(w, http.StatusOK, map[string]any{"tenant_id": tenant, "shown": out.Shown, "hidden": out.Hidden})
}

// --- the sweep ---

// discoverSweeper is the index's sweep, made from the server's settings.
func (s *Server) discoverSweeper() *discover.Sweeper {
	return &discover.Sweeper{Pool: s.Store.Pool, PreviewDomain: s.previewDomain(), PublicURL: s.PublicURL}
}

// DiscoverTick writes again the listings whose sources changed, and tells
// the businesses listed by default, once (§10).
func (s *Server) DiscoverTick(ctx context.Context) error {
	sw := s.discoverSweeper()
	_, err := sw.Sweep(ctx, 200)
	_, terr := sw.Tell(ctx, 50)
	return errors.Join(err, terr)
}

// RunDiscover runs DiscoverTick every minute until ctx ends.
func (s *Server) RunDiscover(ctx context.Context) error {
	s.jobBegan(ctx, jobwatch.Discover)
	for {
		err := s.DiscoverTick(ctx)
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("discover", "err", err)
		}
		s.jobBeat(ctx, jobwatch.Discover, err)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(time.Minute):
		}
	}
}
