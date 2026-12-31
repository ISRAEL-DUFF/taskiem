package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/discover"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Ratings (docs/spec/taskiem-for-everyone.md §10.1, "As built: the
// market's server", step 5; migration 01495). A person rates what they
// ordered or booked through Taskiem, and the business, once it was
// delivered or the booking took place: one rating per order, its stars
// for each item and for the business ("Their service, packing and
// delivery"), words if they want (at most 500, shown with their first
// name and initial; stars without words name no one, the business
// included), changed for 30 days. They are asked once, a day after, by a
// card in their chat with the business (the sweep, RatingAsksTick); never
// again for that order if they pass it over. A business reads its
// ratings and reports an abusive one to Taskiem's review queue, which
// hides it while it looks; it never changes or deletes one, and never
// learns who gave stars without words. Averages show from 3 ratings
// (engine/discover).

// ratingDays is how long after delivery an order may be rated, and how
// long after it was first given a rating may be changed.
const ratingDays = 30

// maxRatingWords is how long a rating's words may be.
const maxRatingWords = 500

// ratingItem is an item of an order to rate: what it is, its photo, and
// the stars given it (none until rated).
type ratingItem struct {
	ItemID string `json:"item_id"`
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Photo  string `json:"photo,omitempty"`
	Stars  int    `json:"stars,omitempty"`
}

// personRating is an order's rating as the person who gave it sees it:
// what they can rate, and what they gave.
type personRating struct {
	Reference string `json:"reference"`
	Business  string `json:"business"`
	// Booking: a booking (the business's row reads "Their service").
	Booking bool `json:"booking"`
	// ShownAs is the name words are shown with ("Chidi O.").
	ShownAs string `json:"shown_as"`
	// CanRate: it can be rated (or the rating changed) now; Closed says
	// why not.
	CanRate       bool         `json:"can_rate"`
	Closed        string       `json:"closed,omitempty"`
	Items         []ratingItem `json:"items"`
	BusinessStars int          `json:"business_stars,omitempty"`
	Words         string       `json:"words"`
	RatedAt       *time.Time   `json:"rated_at,omitempty"`
	ChangeUntil   *time.Time   `json:"change_until,omitempty"`
	// Removed: Taskiem removed this rating after the business reported
	// it; it cannot be changed (CanRate false, Closed says so).
	Removed bool `json:"removed,omitempty"`
}

// cardRated is a rate card's "You rated it", added as the person's
// messages are read: the stars (the business's, else the items' average)
// and whether Change is still offered.
type cardRated struct {
	Stars  int  `json:"stars"`
	Change bool `json:"change"`
	// Removed: Taskiem removed it (Change is then never offered).
	Removed bool `json:"removed,omitempty"`
}

// shownAs is a person's name as their words are shown: the first name and
// the last name's initial ("Chidi O."), the first alone, or "A customer".
func shownAs(name string) string {
	f := strings.Fields(name)
	switch len(f) {
	case 0:
		return "A customer"
	case 1:
		return f[0]
	}
	last, _ := utf8.DecodeRuneInString(f[len(f)-1])
	return f[0] + " " + string(unicode.ToUpper(last)) + "."
}

// rateOrder is what a rating reads of an order, the business in scope.
type rateOrder struct {
	id          uuid.UUID
	ref         string
	kind        string
	status      string
	person      *uuid.UUID
	basket      []storefront.Line
	serviceID   string
	serviceName string
	startsAt    *time.Time
	completedAt *time.Time
	updatedAt   time.Time
}

func rateOrderTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, where string, arg any) (rateOrder, error) {
	var o rateOrder
	var basket []byte
	err := tx.QueryRow(ctx, `SELECT id, reference, kind, status, person_id, basket, COALESCE(service_id, ''), COALESCE(service_name, ''), starts_at, completed_at, updated_at
		FROM storefront_orders WHERE tenant_id = $1 AND `+where+` = $2`, tenant, arg).
		Scan(&o.id, &o.ref, &o.kind, &o.status, &o.person, &basket, &o.serviceID, &o.serviceName, &o.startsAt, &o.completedAt, &o.updatedAt)
	if err == nil {
		_ = json.Unmarshal(basket, &o.basket)
	}
	return o, err
}

// ratableKinds are the kinds of order a person rates (migration 01495's
// taskiem_rating_asks_due): products bought (an order from the page, one
// placed in the app, one confirmed from the person's messages), and a
// booking of a service. An enquiry, a callback, a quote or a trade is no
// purchase; a hire, a space, tickets or a class is a front's form whose
// lines are not the market's items, so it has nothing to rate: none of
// them is asked about, and none can be rated (as if there were no such
// order).
var ratableKinds = []string{"order", "app", "chat", "booking"}

// ratable is whether the order is of a kind a person rates.
func (o rateOrder) ratable() bool { return slices.Contains(ratableKinds, o.kind) }

// doneAt is when the order was delivered, or the booking took place
// (its start, once it went ahead); ok false while neither, and never for
// a kind that is not rated.
func (o rateOrder) doneAt(now time.Time) (time.Time, bool) {
	if !o.ratable() {
		return time.Time{}, false
	}
	if o.kind == "booking" {
		if o.startsAt == nil || o.startsAt.After(now) || !slices.Contains([]string{"accepted", "paid", "completed"}, o.status) {
			return time.Time{}, false
		}
		return *o.startsAt, true
	}
	if o.status != "completed" {
		return time.Time{}, false
	}
	if o.completedAt != nil {
		return *o.completedAt, true
	}
	return o.updatedAt, true
}

// notYet is why an order cannot be rated yet.
func (o rateOrder) notYet() string {
	if !o.ratable() {
		return "Only an order or a booking can be rated."
	}
	if o.kind == "booking" {
		return "You can rate this booking once it has taken place."
	}
	return "You can rate this order once it has been delivered."
}

// itemsTx is what an order's rating rates: each product once (a size
// counts for its product, by the market's item id), or a booking's
// service; with names and photos from the catalogue as it is now.
func (o rateOrder) itemsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]ratingItem, error) {
	out := []ratingItem{}
	if o.kind == "booking" {
		if o.serviceID == "" {
			return out, nil
		}
		x := ratingItem{ItemID: o.serviceID, Kind: discover.KindService, Name: o.serviceName}
		it, ok, err := storefront.ServiceItem(ctx, tx, tenant, o.serviceID)
		if err != nil {
			return nil, err
		}
		if ok {
			if x.Name == "" {
				x.Name = it.Name
			}
			x.Photo = discover.PhotoAt(it.Photo, 320)
		}
		if x.Name == "" {
			x.Name = "The service"
		}
		return append(out, x), nil
	}
	cat, err := storefront.Catalogue(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	// A line names a size (its own id) or a product: the sizes as items
	// (as a basket takes them), each mapped to its product below.
	byID := map[string]storefront.Item{}
	for _, it := range storefront.WithSizes(cat) {
		byID[it.ID] = it
	}
	seen := map[string]bool{}
	for _, l := range o.basket {
		if l.ID == "" || len(l.ID) > 200 {
			continue
		}
		x := ratingItem{ItemID: l.ID, Kind: discover.KindProduct, Name: l.Name}
		if it, ok := byID[l.ID]; ok {
			if p, ok := byID[it.VariantOf]; ok && it.VariantOf != "" {
				it = p
			}
			x.ItemID, x.Name, x.Photo = it.ID, it.Name, discover.PhotoAt(it.Photo, 320)
		}
		if seen[x.ItemID] {
			continue
		}
		seen[x.ItemID] = true
		x.Name = strings.TrimSpace(x.Name)
		if x.Name == "" {
			x.Name = "An item"
		}
		if utf8.RuneCountInString(x.Name) > 200 {
			x.Name = string([]rune(x.Name)[:200])
		}
		out = append(out, x)
	}
	return out, nil
}

// ratingView is the person's view of an order's rating, the business in
// scope: its items with the stars given, and whether it can be rated or
// changed now.
func ratingViewTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, o rateOrder, business, shown string, now time.Time) (personRating, uuid.UUID, error) {
	out := personRating{Reference: o.ref, Business: business, Booking: o.kind == "booking", ShownAs: shown}
	items, err := o.itemsTx(ctx, tx, tenant)
	if err != nil {
		return out, uuid.Nil, err
	}
	out.Items = items
	var id uuid.UUID
	var bstars *int
	var created, updated time.Time
	err = tx.QueryRow(ctx, `SELECT id, business_stars, words, created_at, updated_at, COALESCE(review, '') = 'removed' FROM order_ratings WHERE tenant_id = $1 AND order_id = $2`, tenant, o.id).
		Scan(&id, &bstars, &out.Words, &created, &updated, &out.Removed)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		done, ok := o.doneAt(now)
		switch {
		case !ok:
			out.Closed = o.notYet()
		case now.Sub(done) > ratingDays*24*time.Hour:
			out.Closed = fmt.Sprintf("Orders can be rated for %d days after they arrive.", ratingDays)
		default:
			out.CanRate = true
		}
		return out, uuid.Nil, nil
	case err != nil:
		return out, uuid.Nil, err
	}
	if bstars != nil {
		out.BusinessStars = *bstars
	}
	out.RatedAt = &updated
	until := created.Add(ratingDays * 24 * time.Hour)
	out.ChangeUntil = &until
	switch {
	case out.Removed:
		out.Closed = "Taskiem removed this rating, so it cannot be changed."
	case now.Before(until):
		out.CanRate = true
	default:
		out.Closed = fmt.Sprintf("A rating can be changed for %d days.", ratingDays)
	}
	rows, err := tx.Query(ctx, `SELECT kind, item_id, name, stars FROM order_rating_items WHERE rating_id = $1`, id)
	if err != nil {
		return out, id, err
	}
	type given struct {
		kind, id, name string
		stars          int
	}
	got, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (given, error) {
		var g given
		return g, r.Scan(&g.kind, &g.id, &g.name, &g.stars)
	})
	if err != nil {
		return out, id, err
	}
	for _, g := range got {
		found := false
		for i := range out.Items {
			if out.Items[i].Kind == g.kind && out.Items[i].ItemID == g.id {
				out.Items[i].Stars, found = g.stars, true
			}
		}
		if !found {
			out.Items = append(out.Items, ratingItem{ItemID: g.id, Kind: g.kind, Name: g.name, Stars: g.stars})
		}
	}
	return out, id, nil
}

// rateRefused is a rating that cannot be given now, in words; its
// transaction is undone (nothing is written to the business's chain).
type rateRefused string

func (e rateRefused) Error() string { return string(e) }

// personNameTx is the person's own name.
func personNameTx(ctx context.Context, tx pgx.Tx, person uuid.UUID) (string, error) {
	var name string
	err := tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, person).Scan(&name)
	return name, err
}

// rateIn is what the rate sheet sends.
type rateIn struct {
	Items []struct {
		ItemID string `json:"item_id"`
		Stars  int    `json:"stars"`
	} `json:"items"`
	BusinessStars int    `json:"business_stars"`
	Words         string `json:"words"`
}

// personRatingRoute is GET (read) and POST (give or change) of
// /v1/me/chats/{id}/ratings/{reference}: the person's rating of one of
// their orders or bookings with the business of the chat.
func (s *Server) personRatingRoute(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	ref := strings.TrimSpace(chi.URLParam(r, "reference"))
	if ref == "" || len(ref) > 40 {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var in rateIn
	write := r.Method == http.MethodPost
	if write {
		if !s.limiter("rate:"+person.String(), time.Minute, 20).Allow() {
			writeErr(w, http.StatusTooManyRequests, "Too many tries. Wait a moment and try again.")
			return
		}
		if err := decodeBody(r, &in); err != nil {
			writeErr(w, http.StatusBadRequest, "Send items (item_id and stars), business_stars and words.")
			return
		}
		in.Words = strings.TrimSpace(in.Words)
		if utf8.RuneCountInString(in.Words) > maxRatingWords {
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("Your words can be at most %d characters.", maxRatingWords))
			return
		}
		given := in.BusinessStars > 0
		if in.BusinessStars < 0 || in.BusinessStars > 5 {
			writeErr(w, http.StatusBadRequest, "Stars are 1 to 5.")
			return
		}
		for _, it := range in.Items {
			if it.Stars < 0 || it.Stars > 5 {
				writeErr(w, http.StatusBadRequest, "Stars are 1 to 5.")
				return
			}
			given = given || it.Stars > 0
		}
		if !given {
			writeErr(w, http.StatusBadRequest, "Give at least one star.")
			return
		}
	}
	var out personRating
	created := false
	var business, rating uuid.UUID
	now := time.Now()
	err = db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		c, err := personChatTx(ctx, tx, person, chi.URLParam(r, "id"))
		if err != nil {
			return err
		}
		if err := nameOneTx(ctx, tx, &c); err != nil {
			return err
		}
		name, err := personNameTx(ctx, tx, person)
		if err != nil {
			return err
		}
		detail := map[string]any{"reference": ref}
		if !write {
			detail["read"] = true
		}
		if err := enterTx(ctx, tx, person, c.Business, "customer.rate", detail); err != nil {
			return err
		}
		o, err := rateOrderTx(ctx, tx, c.Business, "reference", ref)
		if err != nil {
			return err
		}
		if o.person == nil || *o.person != person || !o.ratable() {
			// Someone else's, or not a purchase (an enquiry, a quote…): as
			// if there were none.
			return pgx.ErrNoRows
		}
		view, id, err := ratingViewTx(ctx, tx, c.Business, o, c.Name, shownAs(name), now)
		if err != nil || !write {
			out = view
			return err
		}
		if !view.CanRate {
			return rateRefused(view.Closed)
		}
		stars := map[string]int{}
		for _, it := range in.Items {
			if it.Stars == 0 {
				continue
			}
			found := false
			for _, x := range view.Items {
				if x.ItemID == it.ItemID {
					found = true
				}
			}
			if !found {
				return rateRefused("That item is not on this order.")
			}
			stars[it.ItemID] = it.Stars
		}
		shown := ""
		if in.Words != "" {
			shown = view.ShownAs
		}
		var bstars *int
		if in.BusinessStars > 0 {
			bstars = &in.BusinessStars
		}
		created = id == uuid.Nil
		if created {
			id = uuid.Must(uuid.NewV7())
		}
		if err := tx.QueryRow(ctx, `INSERT INTO order_ratings (id, tenant_id, order_id, person_id, reference, business_stars, words, name)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (order_id) DO UPDATE SET business_stars = EXCLUDED.business_stars, words = EXCLUDED.words, name = EXCLUDED.name, updated_at = now(),
			  -- Changed, a rating Taskiem kept is a new rating: shown, and
			  -- open to a report again. One reported stays hidden until
			  -- Taskiem decides (on its words now); a removed one is
			  -- refused above.
			  review = CASE WHEN order_ratings.review = 'kept' THEN NULL ELSE order_ratings.review END,
			  report_reason = CASE WHEN order_ratings.review = 'kept' THEN NULL ELSE order_ratings.report_reason END,
			  reported_by = CASE WHEN order_ratings.review = 'kept' THEN NULL ELSE order_ratings.reported_by END,
			  reported_at = CASE WHEN order_ratings.review = 'kept' THEN NULL ELSE order_ratings.reported_at END,
			  reviewed_at = CASE WHEN order_ratings.review = 'kept' THEN NULL ELSE order_ratings.reviewed_at END
			RETURNING id`, id, c.Business, o.id, person, o.ref, bstars, in.Words, shown).Scan(&id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM order_rating_items WHERE rating_id = $1`, id); err != nil {
			return err
		}
		for _, x := range view.Items {
			if n := stars[x.ItemID]; n > 0 {
				if _, err := tx.Exec(ctx, `INSERT INTO order_rating_items (rating_id, tenant_id, person_id, kind, item_id, name, stars) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
					id, c.Business, person, x.Kind, x.ItemID, x.Name, n); err != nil {
					return err
				}
			}
		}
		business, rating = c.Business, id
		out, _, err = ratingViewTx(ctx, tx, c.Business, o, c.Name, view.ShownAs, now)
		return err
	})
	var refused rateRefused
	switch {
	case errors.As(err, &refused):
		writeErr(w, http.StatusConflict, string(refused))
	case err != nil:
		s.personFail(w, r, err)
	case created:
		// Told once, when it is given: a change of it is not news.
		s.background(ctx, "telling a business of a rating", func(ctx context.Context) { s.tellRating(ctx, business, rating) })
		writeJSON(w, http.StatusCreated, out)
	default:
		writeJSON(w, http.StatusOK, out)
	}
}

// markRated adds "You rated it" to the rate cards among the person's
// messages: their own ratings, read in their own scope.
func (s *Server) markRated(ctx context.Context, person, business uuid.UUID, msgs []personMessage) {
	var refs []string
	for _, m := range msgs {
		if m.Card != nil && m.Card.Type == "rate" && m.Card.Reference != "" {
			refs = append(refs, m.Card.Reference)
		}
	}
	if len(refs) == 0 {
		return
	}
	got := map[string]cardRated{}
	err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT r.reference, COALESCE(r.business_stars, round((SELECT avg(i.stars) FROM order_rating_items i WHERE i.rating_id = r.id))::int, 0),
			  r.created_at > now() - make_interval(days => $4) AND COALESCE(r.review, '') <> 'removed', COALESCE(r.review, '') = 'removed'
			FROM order_ratings r WHERE r.person_id = $1 AND r.tenant_id = $2 AND r.reference = ANY ($3)`, person, business, refs, ratingDays)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var ref string
			var x cardRated
			if err := rows.Scan(&ref, &x.Stars, &x.Change, &x.Removed); err != nil {
				return err
			}
			got[ref] = x
		}
		return rows.Err()
	})
	if err != nil {
		s.Logger.Warn("ratings: the cards' ratings", "err", err)
		return
	}
	for i := range msgs {
		c := msgs[i].Card
		if c == nil || c.Type != "rate" {
			continue
		}
		if x, ok := got[c.Reference]; ok {
			cc := *c
			cc.Rated = &x
			msgs[i].Card = &cc
		}
	}
}

// --- asking ---

// RatingAsksTick asks, once, the person of each order delivered (or
// booking that took place) a day ago to rate it: a rate card in their app
// chat with the business, with the order's reference and items. Each
// order is claimed first (rating_asked_at), so it is never asked twice,
// by this sweep again or by another replica, even when the card cannot
// go (a chat blocked or gone: it is then not asked at all). Quiet as any
// message from the business: no push into a muted chat.
func (s *Server) RatingAsksTick(ctx context.Context) error {
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, order_id FROM taskiem_rating_asks_due($1)`, 100)
	if err != nil {
		return err
	}
	type due struct{ Tenant, Order uuid.UUID }
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[due])
	if err != nil {
		return err
	}
	var errs []error
	for _, d := range list {
		if ctx.Err() != nil {
			break
		}
		if err := s.askRating(ctx, d.Tenant, d.Order); err != nil {
			errs = append(errs, fmt.Errorf("ratings: asking about an order of %s: %w", d.Tenant, err))
		}
	}
	return errors.Join(errs...)
}

// askRating claims one order and sends its rate card.
func (s *Server) askRating(ctx context.Context, tenant, order uuid.UUID) error {
	var card *customerCard
	var thread uuid.UUID
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE storefront_orders SET rating_asked_at = now() WHERE tenant_id = $1 AND id = $2 AND rating_asked_at IS NULL`, tenant, order)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		// Rated already, from the order's own card (Rate your order,
		// order_card.go): not asked again.
		var rated bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM order_ratings WHERE tenant_id = $1 AND order_id = $2)`, tenant, order).Scan(&rated); err != nil || rated {
			return err
		}
		o, err := rateOrderTx(ctx, tx, tenant, "id", order)
		if err != nil || o.person == nil {
			return err
		}
		err = tx.QueryRow(ctx, `SELECT id FROM customer_conversations WHERE tenant_id = $1 AND line = 'app' AND person_id = $2
			AND blocked_at IS NULL AND person_blocked_at IS NULL`, tenant, *o.person).Scan(&thread)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // no chat to ask in: not asked
		}
		if err != nil {
			return err
		}
		items, err := o.itemsTx(ctx, tx, tenant)
		if err != nil {
			return err
		}
		card = rateCard(o, items)
		return nil
	})
	if err != nil || card == nil {
		return err
	}
	_, _, err = s.sendCustomer(ctx, tenant, thread.String(), customerSend{Card: card, Text: card.Title, ClientID: "rate:" + card.Reference, SenderID: "system:ratings", Line: lineApp})
	var se customerSendErr
	if errors.As(err, &se) {
		return nil // stopped or blocked since: not asked
	}
	return err
}

// rateCard is the card that asks: "How was your order?", the reference
// and what it held.
func rateCard(o rateOrder, items []ratingItem) *customerCard {
	title := "How was your order?"
	if o.kind == "booking" {
		title = "How was your booking?"
	}
	var names []string
	for i, it := range items {
		if i == 3 {
			names = append(names, fmt.Sprintf("and %d more", len(items)-3))
			break
		}
		names = append(names, it.Name)
	}
	line := o.ref
	if len(names) > 0 {
		line += " · " + strings.Join(names, ", ")
	}
	return &customerCard{Type: "rate", Reference: o.ref, Title: title, Line: line}
}

// --- the business's side ---

func (s *Server) ratingRoutes(r chi.Router) {
	r.With(s.need(PermOrders)).Get("/ratings", s.listRatings)
	r.With(s.need(PermOrders), s.tenantWide).Post("/ratings/{id}/report", s.reportRating)
}

// businessRating is one rating as its business sees it: the stars, the
// words and when; the name only with words, and never the order.
type businessRating struct {
	ID            uuid.UUID           `json:"id"`
	Stars         int                 `json:"stars"`
	BusinessStars int                 `json:"business_stars,omitempty"`
	Items         []businessRatedItem `json:"items"`
	Words         string              `json:"words,omitempty"`
	Name          string              `json:"name,omitempty"`
	Date          string              `json:"date"`
	// Review: pending (reported, hidden while Taskiem looks), kept or
	// removed; none for one never reported.
	Review string `json:"review,omitempty"`
}

type businessRatedItem struct {
	Name  string `json:"name"`
	Stars int    `json:"stars"`
}

// listRatings is GET /v1/ratings: the business's ratings, the newest
// first (100), with its average and how many rated it (shown ones only).
func (s *Server) listRatings(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	ctx := r.Context()
	out := map[string]any{}
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		var avg *float64
		var n int
		if err := tx.QueryRow(ctx, `SELECT round(avg(r.business_stars), 1)::float8, count(r.business_stars)::int FROM order_ratings r WHERE r.tenant_id = $1 AND `+discover.Shown,
			p.TenantID).Scan(&avg, &n); err != nil {
			return err
		}
		if avg != nil {
			out["rating_avg"] = math.Round(*avg*10) / 10
		}
		out["rating_count"] = n
		rows, err := tx.Query(ctx, `SELECT r.id, r.business_stars, r.words, r.name, r.updated_at, COALESCE(r.review, ''),
			  COALESCE((SELECT jsonb_agg(jsonb_build_object('name', i.name, 'stars', i.stars) ORDER BY i.name COLLATE "C", i.item_id COLLATE "C")
			    FROM order_rating_items i WHERE i.rating_id = r.id), '[]')
			FROM order_ratings r WHERE r.tenant_id = $1 ORDER BY r.updated_at DESC, r.id DESC LIMIT 100`, p.TenantID)
		if err != nil {
			return err
		}
		list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (businessRating, error) {
			var x businessRating
			var bstars *int
			var at time.Time
			var items []byte
			if err := row.Scan(&x.ID, &bstars, &x.Words, &x.Name, &at, &x.Review, &items); err != nil {
				return x, err
			}
			_ = json.Unmarshal(items, &x.Items)
			if x.Items == nil {
				x.Items = []businessRatedItem{}
			}
			if bstars != nil {
				x.BusinessStars, x.Stars = *bstars, *bstars
			} else if len(x.Items) > 0 {
				sum := 0
				for _, it := range x.Items {
					sum += it.Stars
				}
				x.Stars = int(math.Round(float64(sum) / float64(len(x.Items))))
			}
			if x.Words == "" {
				x.Name = "" // never who gave stars alone
			}
			x.Date = at.In(storefront.Lagos).Format(time.DateOnly)
			return x, nil
		})
		out["ratings"] = nonNil(list)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// reportRating is POST /v1/ratings/{id}/report {reason}: the business
// reports a rating it finds abusive to Taskiem's review queue (kind
// ratings); hidden from its averages and pages while Taskiem looks, then
// kept (shown again) or removed. Once only: a rating Taskiem kept stays.
func (s *Server) reportRating(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	ctx := r.Context()
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "No such rating.")
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "Say why you report it (reason).")
		return
	}
	req.Reason = strings.Join(strings.Fields(req.Reason), " ")
	if req.Reason == "" || utf8.RuneCountInString(req.Reason) > 80 {
		writeErr(w, http.StatusBadRequest, "Say why you report it, in at most 80 characters.")
		return
	}
	var refused string
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		var review string
		err := tx.QueryRow(ctx, `SELECT COALESCE(review, '') FROM order_ratings WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, p.TenantID, id).Scan(&review)
		if err != nil {
			return err
		}
		switch review {
		case "pending":
			return nil // reported already
		case "kept":
			refused = "Taskiem looked at this rating and kept it."
			return nil
		case "removed":
			refused = "Taskiem removed this rating already."
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE order_ratings SET review = 'pending', report_reason = $3, reported_by = $4, reported_at = now()
			WHERE tenant_id = $1 AND id = $2`, p.TenantID, id, req.Reason, p.Actor()); err != nil {
			return err
		}
		sf, err := storefront.Get(ctx, tx, p.TenantID)
		if err != nil {
			return err
		}
		detail, _ := json.Marshal(map[string]any{"ratings": []uuid.UUID{id}})
		if _, err := tx.Exec(ctx, `INSERT INTO storefront_reviews (id, tenant_id, storefront_id, kind, detail, created_by)
			VALUES ($1, $2, $3, 'ratings', $4, $5)
			ON CONFLICT (storefront_id, kind) WHERE status = 'pending'
			DO UPDATE SET detail = jsonb_set(storefront_reviews.detail, '{ratings}',
			  COALESCE(storefront_reviews.detail -> 'ratings', '[]'::jsonb) || (EXCLUDED.detail -> 'ratings'))`,
			uuid.Must(uuid.NewV7()), p.TenantID, sf.ID, detail, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "rating.report", id.String(), map[string]any{"reason": req.Reason})
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows), errors.Is(err, storefront.ErrNotFound):
		writeErr(w, http.StatusNotFound, "No such rating.")
	case err != nil:
		s.fail(w, r, err)
	case refused != "":
		writeErr(w, http.StatusConflict, refused)
	default:
		writeJSON(w, http.StatusOK, map[string]any{"review": "pending", "words": "Reported. Hidden while Taskiem looks at it"})
	}
}

// --- Taskiem's review ---

// reportedRating is a reported rating as Taskiem's reviewer sees it.
type reportedRating struct {
	ID            uuid.UUID `json:"id"`
	BusinessStars *int      `json:"business_stars"`
	Words         string    `json:"words"`
	Reason        string    `json:"reason"`
	ReportedBy    string    `json:"reported_by"`
	ReportedAt    time.Time `json:"reported_at"`
	Review        string    `json:"review"`
}

// reviewRatingIDs are the ratings a review of kind ratings names.
func reviewRatingIDs(detail json.RawMessage) []uuid.UUID {
	var d struct {
		Ratings []uuid.UUID `json:"ratings"`
	}
	_ = json.Unmarshal(detail, &d)
	return d.Ratings
}

// reportedRatingsTx are a review's ratings, the business in scope.
func reportedRatingsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, ids []uuid.UUID) ([]reportedRating, error) {
	rows, err := tx.Query(ctx, `SELECT id, business_stars, words, COALESCE(report_reason, ''), COALESCE(reported_by, ''), COALESCE(reported_at, created_at), COALESCE(review, '')
		FROM order_ratings WHERE tenant_id = $1 AND id = ANY ($2) ORDER BY reported_at, id`, tenant, ids)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[reportedRating])
}

// decideRatingsTx keeps a review's ratings still waiting (approve) but those
// in remove, or removes them all (reject); the business in scope. It answers
// what the owner is told.
func decideRatingsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, detail json.RawMessage, approve bool, remove []uuid.UUID, note string) ([2]string, error) {
	rows, err := tx.Query(ctx, `UPDATE order_ratings SET review = CASE WHEN $3 AND NOT id = ANY ($4) THEN 'kept' ELSE 'removed' END, reviewed_at = now()
		WHERE tenant_id = $1 AND id = ANY ($2) AND review = 'pending' RETURNING review`, tenant, reviewRatingIDs(detail), approve, nonNil(remove))
	if err != nil {
		return [2]string{}, err
	}
	done, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return [2]string{}, err
	}
	kept, gone := 0, 0
	for _, d := range done {
		if d == "kept" {
			kept++
		} else {
			gone++
		}
	}
	if note != "" {
		note = " " + note
	}
	switch {
	case kept > 0 && gone > 0:
		return [2]string{"Taskiem looked at the ratings you reported", fmt.Sprintf("Removed: %d. Kept, and shown again: %d.%s", gone, kept, note)}, nil
	case gone > 1:
		return [2]string{"The ratings you reported were removed", "Taskiem looked at the ratings you reported and removed them."}, nil
	case gone == 1 || !approve:
		return [2]string{"A rating you reported was removed", "Taskiem looked at the rating you reported and removed it."}, nil
	case kept > 1:
		return [2]string{"The ratings you reported stay", "Taskiem looked at the ratings you reported and kept them: they show again." + note}, nil
	}
	return [2]string{"A rating you reported stays", "Taskiem looked at the rating you reported and kept it: it shows again." + note}, nil
}

// --- an item's page ---

// itemReview is a rating with words on an item's page: the name it is
// shown with, the item's stars, the words and the day.
type itemReview struct {
	Name  string `json:"name"`
	Stars int    `json:"stars"`
	Words string `json:"words"`
	Date  string `json:"date"`
}

// itemReviewsTx are an item's newest 5 shown ratings with words, the
// business in scope.
func itemReviewsTx(ctx context.Context, tx pgx.Tx, business uuid.UUID, kind, id string) ([]itemReview, error) {
	rows, err := tx.Query(ctx, `SELECT r.name, i.stars, r.words, r.updated_at FROM order_ratings r JOIN order_rating_items i ON i.rating_id = r.id
		WHERE r.tenant_id = $1 AND i.tenant_id = $1 AND i.kind = $2 AND i.item_id = $3 AND r.words <> '' AND `+discover.Shown+`
		ORDER BY r.updated_at DESC, r.id DESC LIMIT 5`, business, kind, id)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (itemReview, error) {
		var x itemReview
		var at time.Time
		err := row.Scan(&x.Name, &x.Stars, &x.Words, &at)
		x.Date = at.In(storefront.Lagos).Format(time.DateOnly)
		return x, err
	})
	if out == nil {
		out = []itemReview{}
	}
	return out, err
}
