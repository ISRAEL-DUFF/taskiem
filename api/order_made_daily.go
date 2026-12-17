package api

// A busy day of orders, phase 5: what is made daily (docs/spec/busy-day.md).
//
//	GET    /v1/order-items/{id}/kind     how it is sold, with today at each place
//	GET    /v1/order-items/{id}/orders   the orders not made yet that have it
//	POST   /v1/order-items/{id}/out      {orders: keep|remove|decline}  We're out for today
//	DELETE /v1/order-items/{id}/out      back on sale today
//	POST   /v1/order-items/{id}/made     {add}  how many were made today
//	GET    /v1/orders/to-make            To make today
//	GET    /v1/storefront/part-refunds   money still to send back for items taken off
//	POST   /v1/storefront/part-refunds/{id}/refunded   sent back by hand
//
// What is sold today is counted by the database as orders come and
// change (product_days); every door that refuses what is sold out
// refuses what is over its daily limit or out for today
// (taskiem_product_left), and it comes back the next day by itself.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/orderqueue"
	"github.com/israel-duff/taskiem/engine/productstock"
	"github.com/israel-duff/taskiem/engine/storefront"
)

func (s *Server) madeDailyRoutes(r chi.Router) {
	orders, manage := s.need(PermOrders), s.need(PermStorefrontManage)
	r.With(orders).Get("/order-items/{id}/orders", s.itemOrders)
	r.With(orders).Post("/order-items/{id}/out", s.itemOut)
	r.With(orders).Delete("/order-items/{id}/out", s.itemBackOn)
	r.With(orders).Post("/order-items/{id}/made", s.itemMade)
	r.With(orders).Get("/orders/to-make", s.toMake)
	r.With(manage).Get("/storefront/part-refunds", s.listPartRefunds)
	r.With(manage, s.tenantWide).Post("/storefront/part-refunds/{id}/refunded", s.markPartRefunded)
}

// itemDay is an item's day at one place.
type itemDay struct {
	PlaceID uuid.UUID `json:"place_id"`
	Sold    int       `json:"sold"`
	Made    int       `json:"made"`
	// Limit is its daily limit there (made daily) or its cap (made to
	// order); 0 for none.
	Limit int        `json:"limit,omitempty"`
	Out   bool       `json:"out"`
	OutAt *time.Time `json:"out_at,omitempty"`
}

// mainPlaceTx is the business's main place, made when it has none.
func mainPlaceTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (uuid.UUID, error) {
	if err := orderqueue.EnsureMainPlaceTx(ctx, tx, tenant); err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err := tx.QueryRow(ctx, `SELECT id FROM business_places WHERE tenant_id = $1 AND main`, tenant).Scan(&id)
	return id, err
}

// placeOf is the place a request names (?place= or place_id), else the
// main place.
func placeOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, named string) (uuid.UUID, error) {
	if named == "" {
		return mainPlaceTx(ctx, tx, tenant)
	}
	id, err := uuid.Parse(named)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%w: place is a place's id", errBadRequest)
	}
	var ok bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM business_places WHERE tenant_id = $1 AND id = $2 AND retired_at IS NULL)`, tenant, id).Scan(&ok); err != nil {
		return uuid.Nil, err
	}
	if !ok {
		return uuid.Nil, pgx.ErrNoRows
	}
	return id, nil
}

// itemDaysTx is product's day at each of the business's places.
func itemDaysTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, product string, day time.Time) ([]itemDay, error) {
	rows, err := tx.Query(ctx, `SELECT b.id, COALESCE(d.sold, 0), COALESCE(d.made, 0),
		CASE WHEN k.kind = 'daily' THEN COALESCE(l.daily_limit, 0) WHEN k.kind = 'to_order' THEN COALESCE(k.day_cap, 0) ELSE 0 END, d.out_at
		FROM business_places b
		LEFT JOIN product_days d ON d.tenant_id = b.tenant_id AND d.place_id = b.id AND d.product_id = $2 AND d.day = $3
		LEFT JOIN product_kinds k ON k.tenant_id = b.tenant_id AND k.product_id = $2
		LEFT JOIN product_place_limits l ON l.tenant_id = b.tenant_id AND l.product_id = $2 AND l.place_id = b.id
		WHERE b.tenant_id = $1 AND b.retired_at IS NULL ORDER BY b.main DESC, b.created_at`, tenant, product, day)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (itemDay, error) {
		var x itemDay
		err := r.Scan(&x.PlaceID, &x.Sold, &x.Made, &x.Limit, &x.OutAt)
		x.Out = x.OutAt != nil
		return x, err
	})
}

// itemOrder is an order not made yet that has the item.
type itemOrder struct {
	Reference string `json:"reference"`
	Customer  string `json:"customer"`
	Kind      string `json:"kind"`
	Stage     string `json:"stage"`
	Quantity  int    `json:"quantity"`
	LineKobo  int64  `json:"line_kobo"`
	// Paid: paid (in part or whole); RefundKobo what taking it off gives back.
	Paid       bool  `json:"paid"`
	RefundKobo int64 `json:"refund_kobo,omitempty"`
	// Whole: the item is all the order has (Remove declines it).
	Whole bool `json:"whole,omitempty"`
}

// itemOrdersTx are the orders at place not made yet (to accept, waiting
// to be paid, being made) that have product, oldest first.
func (s *Server) itemOrdersTx(ctx context.Context, tx pgx.Tx, tenant, place uuid.UUID, product string) ([]itemOrder, error) {
	rows, err := tx.Query(ctx, `SELECT reference FROM storefront_orders
		WHERE tenant_id = $1 AND place_id = $2 AND stage IN ('to_accept', 'awaiting', 'working', 'working2')
		  AND kind IN ('order', 'app', 'chat', 'trade') AND basket @> jsonb_build_array(jsonb_build_object('id', $3::text))
		ORDER BY created_at LIMIT 500`, tenant, place, product)
	if err != nil {
		return nil, err
	}
	refs, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	out := make([]itemOrder, 0, len(refs))
	for _, ref := range refs {
		o, err := s.Orders.GetOrder(ctx, tx, tenant, ref)
		if errors.Is(err, storefront.ErrNoOrder) {
			continue
		}
		if err != nil {
			return nil, err
		}
		x := itemOrder{Reference: ref, Customer: maskName(o.Customer.Name), Kind: o.Kind, Stage: o.Stage, Paid: o.PaidKobo > 0}
		others := 0
		for _, l := range o.Basket {
			if l.ID == product {
				x.Quantity += l.Quantity
				x.LineKobo += l.LineKobo
			} else {
				others++
			}
		}
		x.Whole = others == 0
		if over := o.PaidKobo - o.PartRefundedKobo - (o.TotalKobo - x.LineKobo + o.ExtraKobo); o.PaidKobo > 0 && over > 0 && !x.Whole {
			x.RefundKobo = over
		}
		out = append(out, x)
	}
	return out, nil
}

// itemOrders lists the orders an item being out for today touches.
func (s *Server) itemOrders(w http.ResponseWriter, r *http.Request) {
	if s.Orders == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	id := chi.URLParam(r, "id")
	var list []itemOrder
	if err := s.tx(r, func(tx pgx.Tx) error {
		place, err := placeOf(r.Context(), tx, p.TenantID, r.URL.Query().Get("place"))
		if err != nil {
			return err
		}
		list, err = s.itemOrdersTx(r.Context(), tx, p.TenantID, place, id)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	var paid int
	var refund int64
	for _, o := range list {
		if o.Paid {
			paid++
		}
		refund += o.RefundKobo
	}
	writeJSON(w, http.StatusOK, map[string]any{"orders": list, "count": len(list), "paid": paid, "refund_kobo": refund})
}

// itemOut marks an item out for today at a place, and deals with the
// orders not made yet that have it: keep them, take it off each (the rest
// of each order stays; what was paid over goes back), or decline them.
func (s *Server) itemOut(w http.ResponseWriter, r *http.Request) {
	if s.Orders == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	id := chi.URLParam(r, "id")
	var in struct {
		Orders  string `json:"orders"`
		PlaceID string `json:"place_id"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Orders == "" {
		in.Orders = "keep"
	}
	if in.Orders != "keep" && in.Orders != "remove" && in.Orders != "decline" {
		s.fail(w, r, fmt.Errorf("%w: orders is keep, remove or decline", errBadRequest))
		return
	}
	if in.Orders != "keep" && !p.Can(PermStorefrontManage) {
		s.fail(w, r, errForbidden)
		return
	}
	if len(id) == 0 || len(id) > 100 {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var list []itemOrder
	if err := s.tx(r, func(tx pgx.Tx) error {
		place, err := placeOf(r.Context(), tx, p.TenantID, in.PlaceID)
		if err != nil {
			return err
		}
		set, err := orderqueue.SettingsTx(r.Context(), tx, p.TenantID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `INSERT INTO product_days (tenant_id, product_id, place_id, day, out_at, out_by) VALUES ($1, $2, $3, $4, now(), $5)
			ON CONFLICT (tenant_id, product_id, place_id, day) DO UPDATE SET out_at = COALESCE(product_days.out_at, now()), out_by = COALESCE(product_days.out_by, EXCLUDED.out_by)`,
			p.TenantID, id, place, set.Day(time.Now()), p.Actor()); err != nil {
			return err
		}
		if list, err = s.itemOrdersTx(r.Context(), tx, p.TenantID, place, id); err != nil {
			return err
		}
		return auditTx(r, tx, "orders.item_out", id, map[string]any{"orders": in.Orders, "place": place, "count": len(list)})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	type notMoved struct {
		Reference string `json:"reference"`
		Why       string `json:"why"`
	}
	moved, not := []string{}, []notMoved{}
	var card, hand int64
	ctx := context.WithoutCancel(r.Context())
	r = r.WithContext(ctx)
	if in.Orders != "keep" {
		for _, o := range list {
			why := ""
			if in.Orders == "remove" && !o.Whole {
				why = s.removeFromOrder(r, p, o, id, &card, &hand)
			} else {
				why = s.declineForOut(r, p, o)
			}
			if why != "" {
				not = append(not, notMoved{Reference: o.Reference, Why: why})
				continue
			}
			moved = append(moved, o.Reference)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"out": true, "orders": in.Orders, "moved": moved, "not_moved": not,
		"refund_card_kobo": card, "refund_hand_kobo": hand})
}

// removeFromOrder takes the item off one order; it answers why not, or "".
func (s *Server) removeFromOrder(r *http.Request, p *Principal, o itemOrder, product string, card, hand *int64) string {
	if o.Kind == "trade" {
		return "A linked business's order: change it from the order."
	}
	got, err := s.Orders.RemoveItem(r.Context(), p.TenantID, o.Reference, product, "out", p.Actor())
	switch {
	case errors.Is(err, storefront.ErrNotOnOrder):
		return "" // taken off already
	case errors.Is(err, storefront.ErrWholeOrder):
		return s.declineForOut(r, p, o)
	case errors.Is(err, storefront.ErrDecision):
		msg := err.Error()
		if i := strings.LastIndex(msg, ": "); i >= 0 {
			msg = msg[i+2:]
		}
		return queueSentence(msg)
	case err != nil:
		s.Logger.Warn("orders: taking an item off", "reference", o.Reference, "err", err)
		return "Something went wrong; try it alone."
	}
	switch {
	case got.RefundHow == "card" && got.RefundFailed == "":
		*card += got.RefundKobo
	case got.RefundKobo > 0:
		*hand += got.RefundKobo
	}
	return ""
}

// declineForOut declines one order (to accept) or cancels it (accepted),
// refunding it where it was paid; it answers why not, or "".
func (s *Server) declineForOut(r *http.Request, p *Principal, o itemOrder) string {
	note := "Sorry, something on your order is sold out today."
	if o.Stage == orderqueue.ToAccept || o.Kind == "trade" {
		return s.batchOne(r, p, o.Reference, "decline", note)
	}
	return s.subCall(r, s.cancelStorefrontOrder, map[string]string{"reference": o.Reference}, map[string]any{"reason": note})
}

// itemBackOn puts an item out for today back on sale today.
func (s *Server) itemBackOn(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id := chi.URLParam(r, "id")
	if err := s.tx(r, func(tx pgx.Tx) error {
		place, err := placeOf(r.Context(), tx, p.TenantID, r.URL.Query().Get("place"))
		if err != nil {
			return err
		}
		set, err := orderqueue.SettingsTx(r.Context(), tx, p.TenantID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `UPDATE product_days SET out_at = NULL, out_by = NULL WHERE tenant_id = $1 AND product_id = $2 AND place_id = $3 AND day = $4`,
			p.TenantID, id, place, set.Day(time.Now())); err != nil {
			return err
		}
		return auditTx(r, tx, "orders.item_back_on", id, map[string]any{"place": place})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"out": false})
}

// itemMade counts what the kitchen made today (+10 made; a negative add
// corrects a slip, never below none).
func (s *Server) itemMade(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id := chi.URLParam(r, "id")
	var in struct {
		Add     int    `json:"add"`
		PlaceID string `json:"place_id"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Add == 0 || in.Add < -10000 || in.Add > 10000 || len(id) == 0 || len(id) > 100 {
		s.fail(w, r, fmt.Errorf("%w: add is how many more were made, -10,000 to 10,000, not 0", errBadRequest))
		return
	}
	var made int
	if err := s.tx(r, func(tx pgx.Tx) error {
		place, err := placeOf(r.Context(), tx, p.TenantID, in.PlaceID)
		if err != nil {
			return err
		}
		set, err := orderqueue.SettingsTx(r.Context(), tx, p.TenantID)
		if err != nil {
			return err
		}
		return tx.QueryRow(r.Context(), `INSERT INTO product_days AS d (tenant_id, product_id, place_id, day, made) VALUES ($1, $2, $3, $4, GREATEST($5, 0))
			ON CONFLICT (tenant_id, product_id, place_id, day) DO UPDATE SET made = GREATEST(d.made + $5, 0) RETURNING made`,
			p.TenantID, id, place, set.Day(time.Now()), in.Add).Scan(&made)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"made": made})
}

// toMakeItem is one item of To make today.
type toMakeItem struct {
	ProductID string `json:"product_id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Sold      int    `json:"sold"`
	Made      int    `json:"made"`
	// Limit: made daily, its daily limit here; made to order, its cap a
	// day; 0 for none.
	Limit int `json:"limit,omitempty"`
	// ToMake is what is sold and not made yet.
	ToMake int  `json:"to_make"`
	Out    bool `json:"out"`
	// SoldOut: its limit is reached (or it is out for today).
	SoldOut bool `json:"sold_out"`
	// Left: counted stock, how many sales are left.
	Left *int64 `json:"left,omitempty"`
	// Next: made to order, the next orders to make (oldest first).
	Next []itemOrder `json:"next,omitempty"`
}

// toMake is To make today at a place: each item made daily (sold, made,
// still to make), each made to order with its next jobs, and the counted
// items sold today with how many are left.
func (s *Server) toMake(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var out []toMakeItem
	var day time.Time
	if err := s.tx(r, func(tx pgx.Tx) error {
		ctx := r.Context()
		place, err := placeOf(ctx, tx, p.TenantID, r.URL.Query().Get("place"))
		if err != nil {
			return err
		}
		set, err := orderqueue.SettingsTx(ctx, tx, p.TenantID)
		if err != nil {
			return err
		}
		day = set.Day(time.Now())
		rows, err := tx.Query(ctx, `WITH ids AS (
			  SELECT product_id FROM product_kinds WHERE tenant_id = $1 AND kind IN ('daily', 'to_order')
			  UNION SELECT product_id FROM product_days WHERE tenant_id = $1 AND place_id = $2 AND day = $3 AND (sold > 0 OR made > 0 OR out_at IS NOT NULL))
			SELECT i.product_id, COALESCE((SELECT c.item->>'name' FROM storefront_catalogue c JOIN storefronts f ON f.id = c.storefront_id
			                                WHERE f.tenant_id = $1 AND c.row_id = i.product_id LIMIT 1), ''),
			       COALESCE(k.kind, CASE WHEN EXISTS (SELECT 1 FROM product_stock ps WHERE ps.tenant_id = $1 AND ps.product_id = i.product_id) THEN 'counted' ELSE 'unlimited' END),
			       COALESCE(d.sold, 0), COALESCE(d.made, 0),
			       CASE WHEN k.kind = 'daily' THEN COALESCE(l.daily_limit, 0) WHEN k.kind = 'to_order' THEN COALESCE(k.day_cap, 0) ELSE 0 END, d.out_at IS NOT NULL
			  FROM ids i
			  LEFT JOIN product_kinds k ON k.tenant_id = $1 AND k.product_id = i.product_id
			  LEFT JOIN product_place_limits l ON l.tenant_id = $1 AND l.product_id = i.product_id AND l.place_id = $2
			  LEFT JOIN product_days d ON d.tenant_id = $1 AND d.product_id = i.product_id AND d.place_id = $2 AND d.day = $3`, p.TenantID, place, day)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (toMakeItem, error) {
			var x toMakeItem
			err := r.Scan(&x.ProductID, &x.Name, &x.Kind, &x.Sold, &x.Made, &x.Limit, &x.Out)
			x.ToMake = max(x.Sold-x.Made, 0)
			x.SoldOut = x.Out || (x.Limit > 0 && x.Sold >= x.Limit)
			return x, err
		})
		if err != nil {
			return err
		}
		var counted []string
		for i := range out {
			switch out[i].Kind {
			case orderqueue.KindCounted:
				counted = append(counted, out[i].ProductID)
			case orderqueue.KindToOrder:
				if s.Orders == nil {
					continue
				}
				next, err := s.itemOrdersTx(ctx, tx, p.TenantID, place, out[i].ProductID)
				if err != nil {
					return err
				}
				out[i].Next = next[:min(len(next), 5)]
			}
		}
		left, err := productstock.LeftTx(ctx, tx, p.TenantID, counted)
		if err != nil {
			return err
		}
		for i := range out {
			if n, ok := left[out[i].ProductID]; ok {
				out[i].Left = &n
			}
		}
		return nil
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	// Made daily first, then made to order, then counted; each by name.
	rank := map[string]int{orderqueue.KindDaily: 0, orderqueue.KindToOrder: 1, orderqueue.KindCounted: 2, orderqueue.KindUnlimited: 3}
	sort.SliceStable(out, func(i, j int) bool {
		if rank[out[i].Kind] != rank[out[j].Kind] {
			return rank[out[i].Kind] < rank[out[j].Kind]
		}
		return out[i].Name < out[j].Name
	})
	if out == nil {
		out = []toMakeItem{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"day": day.Format(time.DateOnly), "items": out})
}

// listPartRefunds is the money still to send back for items taken off
// paid orders (?reference= for one order's, sent or not).
func (s *Server) listPartRefunds(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var list []storefront.PartRefund
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		list, err = storefront.PartRefundsTx(r.Context(), tx, p.TenantID, r.URL.Query().Get("reference"))
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if list == nil {
		list = []storefront.PartRefund{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"part_refunds": list})
}

// markPartRefunded records that the owner sent a part refund back.
func (s *Server) markPartRefunded(w http.ResponseWriter, r *http.Request) {
	if s.Orders == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	x, err := s.Orders.MarkPartRefunded(r.Context(), p.TenantID, id, p.Actor())
	if errors.Is(err, storefront.ErrNoOrder) {
		err = pgx.ErrNoRows
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, x)
}
