package api

// A busy day of orders, phase 1 (engine/orderqueue; build plan "a busy
// day of orders"): the stages a business works its orders in and what it
// calls them, who is on an order ("I'm on it"), moving an order on, and
// how many orders there are today at each stage, read from counts kept as
// the orders change.
//
//	GET  /v1/orders/today            the day's counts by stage
//	GET  /v1/order-settings          stages, names, day end, idle time
//	PUT  /v1/order-settings          (those who run the storefront)
//	POST /v1/orders/{reference}/take     I'm on it
//	POST /v1/orders/{reference}/let-go   no longer
//	POST /v1/orders/{reference}/reassign {user_id} or {} for nobody (managers)
//	POST /v1/orders/{reference}/move     {stage, back}
//	POST /v1/orders/{reference}/place    {place_id} to another place (order_places.go)
//	GET  /v1/orders/holding          who is on how many (managers)
//	GET  /v1/order-notices           how the person hears of orders (order_days.go)
//	GET  /v1/order-items/{id}/kind   how an item is sold
//	PUT  /v1/order-items/{id}/kind   (those who run the storefront)

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/orderqueue"
	"github.com/israel-duff/taskiem/engine/storefront"
)

func (s *Server) orderQueueRoutes(r chi.Router) {
	orders, manage := s.need(PermOrders), s.need(PermStorefrontManage)
	r.With(orders).Get("/orders/today", s.ordersToday)
	r.With(orders).Get("/order-settings", s.getOrderSettings)
	r.With(manage, s.tenantWide).Put("/order-settings", s.putOrderSettings)
	r.With(orders).Post("/orders/{reference}/take", s.takeOrder)
	r.With(orders, s.inMyPlaces("reference")).Post("/orders/{reference}/let-go", s.letGoOrder)
	r.With(manage).Post("/orders/{reference}/reassign", s.reassignOrder)
	r.With(orders).Post("/orders/{reference}/move", s.moveOrder)
	r.With(orders, s.tenantWide, s.inMyPlaces("reference")).Post("/orders/{reference}/place", s.orderToPlace) // order_places.go
	r.With(manage).Get("/orders/holding", s.ordersHolding)
	r.With(orders).Get("/order-items/{id}/kind", s.getItemKind)
	r.With(manage, s.tenantWide).Put("/order-items/{id}/kind", s.putItemKind)
	r.With(orders).Get("/order-notices", s.getOrderNotices) // order_days.go
	r.With(orders).Put("/order-notices", s.putOrderNotices)
}

// stageCount is one stage of the day.
type stageCount struct {
	Stage     string `json:"stage"`
	Name      string `json:"name"`
	Orders    int64  `json:"orders"`
	TotalKobo int64  `json:"total_kobo"`
}

// dayCounts is a business's day of orders: each stage it uses with its
// orders and their total, every order not cancelled and their total, how
// many need someone (to accept), are done and were cancelled.
type dayCounts struct {
	Stages    []stageCount `json:"stages"`
	Orders    int64        `json:"orders"`
	TotalKobo int64        `json:"total_kobo"`
	NeedYou   int64        `json:"need_you"`
	Done      int64        `json:"done"`
	Cancelled int64        `json:"cancelled"`
}

// dayCountsTx reads a day's counts (those places', or every place's: nil).
func dayCountsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, set orderqueue.Settings, day time.Time, places []uuid.UUID) (dayCounts, error) {
	counts, err := orderqueue.CountsTx(ctx, tx, tenant, day, places)
	if err != nil {
		return dayCounts{}, err
	}
	// Each count shown under the stage the business uses for it.
	shown := map[string]orderqueue.Count{}
	var out dayCounts
	for st, c := range counts {
		k := set.Shown(st)
		x := shown[k]
		x.Orders += c.Orders
		x.TotalKobo += c.TotalKobo
		shown[k] = x
		if st != orderqueue.Cancelled {
			out.Orders += c.Orders
			out.TotalKobo += c.TotalKobo
		}
	}
	out.Stages = []stageCount{}
	for _, st := range set.Used() {
		c := shown[st]
		out.Stages = append(out.Stages, stageCount{Stage: st, Name: set.Name(st), Orders: c.Orders, TotalKobo: c.TotalKobo})
	}
	out.NeedYou = shown[orderqueue.ToAccept].Orders
	out.Done = counts[orderqueue.Done].Orders
	out.Cancelled = counts[orderqueue.Cancelled].Orders
	return out, nil
}

// ordersToday is the business's day so far: each stage it uses with its
// orders, every order and their total, and how many need someone (to
// accept; need_rider: paid for delivery, no rider asked yet). ?place= for one place's; ?day=2026-12-16 for an earlier day's
// (closed: the day has ended). Places are listed only when there is more
// than one; a member limited to places counts and lists only theirs.
func (s *Server) ordersToday(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var place *uuid.UUID
	if v := r.URL.Query().Get("place"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			s.fail(w, r, fmt.Errorf("%w: place is a place's id", errBadRequest))
			return
		}
		place = &id
	}
	var asked *time.Time
	if v := r.URL.Query().Get("day"); v != "" {
		d, err := time.Parse(time.DateOnly, v)
		if err != nil {
			s.fail(w, r, fmt.Errorf("%w: day is a date, 2026-12-16", errBadRequest))
			return
		}
		asked = &d
	}
	out := map[string]any{}
	if err := s.tx(r, func(tx pgx.Tx) error {
		set, err := orderqueue.SettingsTx(r.Context(), tx, p.TenantID)
		if err != nil {
			return err
		}
		today := set.Day(time.Now())
		day := today
		if asked != nil {
			day = *asked
		}
		// A member limited to places counts only theirs (phase 7).
		scope, err := placeScopeTx(r.Context(), tx, p, place)
		if err != nil {
			return err
		}
		c, err := dayCountsTx(r.Context(), tx, p.TenantID, set, day, scope)
		if err != nil {
			return err
		}
		places, err := myPlaceListTx(r.Context(), tx, p)
		if err != nil {
			return err
		}
		out["day"] = day.Format(time.DateOnly)
		out["day_end"] = set.DayEnd
		out["closed"] = day.Format(time.DateOnly) < today.Format(time.DateOnly)
		out["stages"] = c.Stages
		out["orders"] = c.Orders
		out["total_kobo"] = c.TotalKobo
		out["need_you"] = c.NeedYou
		out["done"] = c.Done
		out["cancelled"] = c.Cancelled
		// What else needs someone, beside the orders to accept: the paid
		// orders for delivery no rider has been asked to take (as the
		// needs-a-rider alert had them), with riders to ask.
		var needRider int64
		if s.Dispatch != nil {
			if err := tx.QueryRow(r.Context(), `SELECT count(*) FROM storefront_orders o
				WHERE o.tenant_id = $1 AND o.fulfilment = 'delivery' AND o.status IN ('paid', 'accepted') AND o.created_at > now() - interval '14 days'
				  AND ($2::uuid[] IS NULL OR o.place_id = ANY ($2))
				  AND (o.paid_at IS NOT NULL OR o.payment IN ('none', 'on_delivery'))
				  AND EXISTS (SELECT 1 FROM riders x WHERE x.tenant_id = $1 AND x.retired_at IS NULL AND x.active)
				  AND NOT EXISTS (SELECT 1 FROM deliveries d WHERE d.tenant_id = $1 AND d.order_id = o.id
				                  AND d.status IN ('offered', 'accepted', 'picked_up', 'arrived', 'delivered'))`, p.TenantID, scope).Scan(&needRider); err != nil {
				return err
			}
		}
		out["need_rider"] = needRider
		// Whether To make today has anything to show (order_made_daily.go).
		var toMake bool
		if err := tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM product_kinds WHERE tenant_id = $1 AND kind IN ('daily', 'to_order'))`, p.TenantID).Scan(&toMake); err != nil {
			return err
		}
		out["to_make"] = toMake
		if len(places) > 1 {
			out["places"] = places
		}
		return nil
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// settingsView is the settings with each stage's name as shown.
func settingsView(set orderqueue.Settings) map[string]any {
	stages := []map[string]string{}
	for _, st := range set.Used() {
		stages = append(stages, map[string]string{"stage": st, "name": set.Name(st)})
	}
	return map[string]any{"settings": set, "stages": stages}
}

func (s *Server) getOrderSettings(w http.ResponseWriter, r *http.Request) {
	var set orderqueue.Settings
	var places []orderqueue.Place
	var mine []uuid.UUID
	zones := []string{}
	p := principalFrom(r.Context())
	tenant := p.TenantID
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if set, err = orderqueue.SettingsTx(r.Context(), tx, tenant); err != nil {
			return err
		}
		// Its places, with whether each accepts by itself; the main one
		// made now when it takes no orders yet.
		if err := orderqueue.EnsureMainPlaceTx(r.Context(), tx, tenant); err != nil {
			return err
		}
		if places, err = orderqueue.PlacesTx(r.Context(), tx, tenant); err != nil {
			return err
		}
		// The shop's delivery areas, which a place may serve (phase 7).
		list, err := storefront.Zones(r.Context(), tx, tenant)
		if err != nil {
			return err
		}
		for _, z := range list {
			zones = append(zones, z.Name)
		}
		mine, err = myPlacesTx(r.Context(), tx, p)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	out := settingsView(set)
	out["places"] = places
	out["zones"] = zones
	// my_places: the places this person works; absent, every place.
	if mine != nil {
		out["my_places"] = mine
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) putOrderSettings(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var set orderqueue.Settings
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		// What is left out stays as it was.
		if set, err = orderqueue.SettingsTx(r.Context(), tx, p.TenantID); err != nil {
			return err
		}
		if err := decodeBody(r, &set); err != nil {
			return err
		}
		if set, err = orderqueue.SaveSettingsTx(r.Context(), tx, p.TenantID, set); err != nil {
			return err
		}
		return auditTx(r, tx, "orders.settings", "", map[string]any{"day_end": set.DayEnd, "take_idle_minutes": set.TakeIdleMins})
	}); err != nil {
		s.fail(w, r, queueErr(err))
		return
	}
	writeJSON(w, http.StatusOK, settingsView(set))
}

// queueErr is an orderqueue error as the API answers it.
func queueErr(err error) error {
	var te *orderqueue.TakenError
	switch {
	case errors.As(err, &te):
		return err // answered by takenAnswer
	case errors.Is(err, orderqueue.ErrNoOrder):
		return pgx.ErrNoRows
	case errors.Is(err, orderqueue.ErrClosed):
		return fmt.Errorf("%w: %s", errConflict, "This order is done or cancelled.")
	case errors.Is(err, orderqueue.ErrMove):
		return fmt.Errorf("%w: %s", errConflict, queueWords(strings.TrimPrefix(err.Error(), orderqueue.ErrMove.Error()+": ")))
	case errors.Is(err, orderqueue.ErrNotYours):
		return fmt.Errorf("%w: %s", errConflict, "Someone else is on this order.")
	case errors.Is(err, orderqueue.ErrSettings):
		return fmt.Errorf("%w: %s", errBadRequest, queueWords(strings.TrimPrefix(err.Error(), orderqueue.ErrSettings.Error()+": ")))
	}
	return err
}

func queueWords(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:] + "."
}

// failQueue answers err; an order someone else is on says who, and since
// when, as 409 {"error": "Ada is on it.", "taken_by": {...}}.
func (s *Server) failQueue(w http.ResponseWriter, r *http.Request, tx func(func(pgx.Tx) error) error, err error) {
	var te *orderqueue.TakenError
	if !errors.As(err, &te) {
		s.fail(w, r, queueErr(err))
		return
	}
	name := ""
	_ = tx(func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT name FROM users WHERE id = $1`, te.By).Scan(&name)
	})
	who := firstWord(name)
	if who == "" {
		who = "Someone else"
	}
	writeJSON(w, http.StatusConflict, map[string]any{"error": who + " is on it.", "code": "taken",
		"taken_by": map[string]any{"user_id": te.By, "name": name, "since": te.Since}})
}

func (s *Server) takeOrder(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil {
		s.fail(w, r, fmt.Errorf("%w: a person takes an order", errForbidden))
		return
	}
	var t orderqueue.Taking
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if err := refInMyPlacesTx(r.Context(), tx, p, chi.URLParam(r, "reference")); err != nil {
			return err
		}
		t, err = orderqueue.TakeTx(r.Context(), tx, p.TenantID, chi.URLParam(r, "reference"), p.UserID)
		return err
	})
	if err != nil {
		s.failQueue(w, r, func(fn func(pgx.Tx) error) error { return s.tx(r, fn) }, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"taken": t})
}

func (s *Server) letGoOrder(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if err := s.tx(r, func(tx pgx.Tx) error {
		return orderqueue.ReleaseTx(r.Context(), tx, p.TenantID, chi.URLParam(r, "reference"), p.UserID)
	}); err != nil {
		s.fail(w, r, queueErr(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) reassignOrder(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var in struct {
		UserID *uuid.UUID `json:"user_id"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	ref := chi.URLParam(r, "reference")
	if err := s.tx(r, func(tx pgx.Tx) error {
		if in.UserID != nil {
			var member bool
			if err := tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM memberships WHERE tenant_id = $1 AND user_id = $2)`, p.TenantID, *in.UserID).Scan(&member); err != nil {
				return err
			}
			if !member {
				return fmt.Errorf("%w: they do not work here", errBadRequest)
			}
		}
		if err := orderqueue.ReassignTx(r.Context(), tx, p.TenantID, ref, in.UserID); err != nil {
			return err
		}
		return auditTx(r, tx, "orders.reassign", ref, map[string]any{"to": in.UserID})
	}); err != nil {
		s.fail(w, r, queueErr(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) moveOrder(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var in struct {
		Stage string `json:"stage"`
		Back  bool   `json:"back"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var was string
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if err := refInMyPlacesTx(r.Context(), tx, p, chi.URLParam(r, "reference")); err != nil {
			return err
		}
		was, err = orderqueue.MoveTx(r.Context(), tx, p.TenantID, chi.URLParam(r, "reference"), in.Stage, p.UserID, in.Back)
		return err
	})
	if err != nil {
		s.failQueue(w, r, func(fn func(pgx.Tx) error) error { return s.tx(r, fn) }, err)
		return
	}
	if !in.Back && s.Orders != nil {
		// The customer hears of it where it is a step they hear of
		// (order_batch.go, tellMoved).
		s.tellMoved(context.WithoutCancel(r.Context()), p.TenantID, chi.URLParam(r, "reference"), in.Stage)
	}
	writeJSON(w, http.StatusOK, map[string]any{"stage": in.Stage, "was": was})
}

func (s *Server) ordersHolding(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	type held struct {
		orderqueue.Holding
		Name string `json:"name"`
	}
	out := []held{}
	if err := s.tx(r, func(tx pgx.Tx) error {
		list, err := orderqueue.HoldingsTx(r.Context(), tx, p.TenantID)
		if err != nil {
			return err
		}
		for _, h := range list {
			x := held{Holding: h}
			_ = tx.QueryRow(r.Context(), `SELECT name FROM users WHERE id = $1`, h.User).Scan(&x.Name)
			out = append(out, x)
		}
		return nil
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"holding": out})
}

func (s *Server) getItemKind(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id := chi.URLParam(r, "id")
	var k orderqueue.Kind
	var today []itemDay
	if err := s.tx(r, func(tx pgx.Tx) error {
		m, err := orderqueue.KindsTx(r.Context(), tx, p.TenantID, []string{id})
		if err != nil {
			return err
		}
		k = m[id]
		set, err := orderqueue.SettingsTx(r.Context(), tx, p.TenantID)
		if err != nil {
			return err
		}
		// Today at each place: sold, made, its limit, out for today
		// (order_made_daily.go). The main place is made when there is none
		// yet, as GET /v1/order-settings makes it: a limit is set per
		// place, so the item's page always has one to show.
		if _, err := mainPlaceTx(r.Context(), tx, p.TenantID); err != nil {
			return err
		}
		if today, err = itemDaysTx(r.Context(), tx, p.TenantID, id, set.Day(time.Now())); err != nil {
			return err
		}
		// One limited to places sees (and marks out) their places alone,
		// their first first (phase 7).
		mine, err := myPlacesTx(r.Context(), tx, p)
		if err != nil || mine == nil {
			return err
		}
		today = slices.DeleteFunc(today, func(d itemDay) bool { return !slices.Contains(mine, d.PlaceID) })
		return nil
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if today == nil {
		today = []itemDay{}
	}
	writeJSON(w, http.StatusOK, struct {
		orderqueue.Kind
		Today []itemDay `json:"today"`
	}{k, today})
}

func (s *Server) putItemKind(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id := chi.URLParam(r, "id")
	if len(id) == 0 || len(id) > 100 {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var in orderqueue.Kind
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var k orderqueue.Kind
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := orderqueue.SetKindTx(r.Context(), tx, p.TenantID, id, in); err != nil {
			return err
		}
		m, err := orderqueue.KindsTx(r.Context(), tx, p.TenantID, []string{id})
		k = m[id]
		if err != nil {
			return err
		}
		return auditTx(r, tx, "orders.item_kind", id, map[string]any{"kind": in.Kind})
	}); err != nil {
		s.fail(w, r, queueErr(err))
		return
	}
	writeJSON(w, http.StatusOK, k)
}
