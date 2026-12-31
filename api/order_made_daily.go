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
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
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
// first place the principal works: the main place (made when the business
// has none yet) for one who works every place. A member limited to places
// names only theirs (phase 7).
func placeOf(ctx context.Context, tx pgx.Tx, p *Principal, named string) (uuid.UUID, error) {
	if named == "" {
		mine, err := myPlacesTx(ctx, tx, p)
		if err != nil || len(mine) > 0 {
			return firstOr(mine), err
		}
		return mainPlaceTx(ctx, tx, p.TenantID)
	}
	return myNamedPlace(ctx, tx, p, named)
}

// readPlaceOf is placeOf for a read: with no place yet, uuid.Nil (nothing
// there), and nothing is made.
func readPlaceOf(ctx context.Context, tx pgx.Tx, p *Principal, named string) (uuid.UUID, error) {
	if named != "" {
		return myNamedPlace(ctx, tx, p, named)
	}
	mine, err := myPlacesTx(ctx, tx, p)
	if err != nil || len(mine) > 0 {
		return firstOr(mine), err
	}
	var id uuid.UUID
	err = tx.QueryRow(ctx, `SELECT id FROM business_places WHERE tenant_id = $1 AND main`, p.TenantID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, nil
	}
	return id, err
}

func firstOr(list []uuid.UUID) uuid.UUID {
	if len(list) == 0 {
		return uuid.Nil
	}
	return list[0]
}

// myNamedPlace is namedPlace, one the principal works.
func myNamedPlace(ctx context.Context, tx pgx.Tx, p *Principal, named string) (uuid.UUID, error) {
	id, err := namedPlace(ctx, tx, p.TenantID, named)
	if err != nil {
		return id, err
	}
	return id, orderInMyPlacesTx(ctx, tx, p, &id)
}

// namedPlace is one of the business's places, by id.
func namedPlace(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, named string) (uuid.UUID, error) {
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
	// Name is the item as the order names it.
	Name     string `json:"name,omitempty"`
	Kind     string `json:"kind"`
	Stage    string `json:"stage"`
	Quantity int    `json:"quantity"`
	LineKobo int64  `json:"line_kobo"`
	// Paid: paid (in part or whole); RefundKobo what taking it off gives back.
	Paid       bool  `json:"paid"`
	RefundKobo int64 `json:"refund_kobo,omitempty"`
	// Whole: the item is all the order has (Remove declines it).
	Whole bool `json:"whole,omitempty"`
	// lines are the ids its lines have the item under: its own, or its
	// sizes' and colours', in the order's order.
	lines []string
}

// withSizesTx is product with the ids of its sizes and colours: an order's
// line names the size, not the product.
func withSizesTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, product string) ([]string, error) {
	rows, err := tx.Query(ctx, `SELECT DISTINCT z->>'id' FROM storefront_catalogue c JOIN storefronts f ON f.id = c.storefront_id,
		     jsonb_array_elements(CASE WHEN jsonb_typeof(c.item->'sizes') = 'array' THEN c.item->'sizes' ELSE '[]'::jsonb END) z
		WHERE f.tenant_id = $1 AND c.row_id = $2 AND COALESCE(z->>'id', '') NOT IN ('', $2)`, tenant, product)
	if err != nil {
		return nil, err
	}
	sizes, err := pgx.CollectRows(rows, pgx.RowTo[string])
	return append([]string{product}, sizes...), err
}

// sizeNameTx is the full name of a size or colour ("Trainers – 42,
// Black"), "" when id is none's.
func sizeNameTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, id string) (string, error) {
	var it storefront.Item
	err := tx.QueryRow(ctx, `SELECT c.item FROM storefront_catalogue c JOIN storefronts f ON f.id = c.storefront_id
		WHERE f.tenant_id = $1 AND jsonb_typeof(c.item->'sizes') = 'array'
		  AND c.item->'sizes' @> jsonb_build_array(jsonb_build_object('id', $2::text)) ORDER BY c.row_id LIMIT 1`, tenant, id).Scan(&it)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	for _, z := range it.Sizes {
		if z.ID == id {
			return z.Name(it), nil
		}
	}
	return "", nil
}

// itemOrdersTx are the orders at place not made yet (to accept, waiting
// to be paid, being made) that have product, or a size or colour of it,
// oldest first; the first names
// of them with their customer's (masked) name, the rest without (opening
// a customer's sealed details is the costly part), all when names < 0.
func (s *Server) itemOrdersTx(ctx context.Context, tx pgx.Tx, tenant, place uuid.UUID, product string, names int) ([]itemOrder, error) {
	if place == uuid.Nil {
		return []itemOrder{}, nil
	}
	return s.itemOrdersAtTx(ctx, tx, tenant, []uuid.UUID{place}, product, names)
}

// itemOrdersAtTx is itemOrdersTx at any of places.
func (s *Server) itemOrdersAtTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, places []uuid.UUID, product string, names int) ([]itemOrder, error) {
	if len(places) == 0 {
		return []itemOrder{}, nil
	}
	ids, err := withSizesTx(ctx, tx, tenant, product)
	if err != nil {
		return nil, err
	}
	holds := make([]string, len(ids))
	for i, id := range ids {
		b, err := json.Marshal([]map[string]string{{"id": id}})
		if err != nil {
			return nil, err
		}
		holds[i] = string(b)
	}
	rows, err := tx.Query(ctx, `SELECT reference, kind, stage, paid_kobo, part_refunded_kobo, total_kobo, extra_kobo, basket FROM storefront_orders
		WHERE tenant_id = $1 AND place_id = ANY ($2) AND stage IN ('to_accept', 'awaiting', 'working', 'working2')
		  AND kind IN ('order', 'app', 'chat', 'trade') AND basket @> ANY ($3::text[]::jsonb[])
		ORDER BY created_at LIMIT 500`, tenant, places, holds)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (itemOrder, error) {
		var x itemOrder
		var paid, part, total, extra int64
		var basket []storefront.Line
		if err := r.Scan(&x.Reference, &x.Kind, &x.Stage, &paid, &part, &total, &extra, &basket); err != nil {
			return x, err
		}
		x.Paid = paid > 0
		others := 0
		for _, l := range basket {
			if slices.Contains(ids, l.ID) {
				x.Quantity += l.Quantity
				x.LineKobo += l.LineKobo
				x.Name = l.Name
				if !slices.Contains(x.lines, l.ID) {
					x.lines = append(x.lines, l.ID)
				}
			} else {
				others++
			}
		}
		x.Whole = others == 0
		if over := paid - part - (total - x.LineKobo + extra); paid > 0 && over > 0 && !x.Whole {
			x.RefundKobo = over
		}
		return x, nil
	})
	if err != nil {
		return nil, err
	}
	if s.Orders != nil {
		for i := range out {
			if names >= 0 && i >= names {
				break
			}
			o, err := s.Orders.GetOrder(ctx, tx, tenant, out[i].Reference)
			if errors.Is(err, storefront.ErrNoOrder) {
				continue
			}
			if err != nil {
				return nil, err
			}
			out[i].Customer = maskName(o.Customer.Name)
		}
	}
	return out, nil
}

// itemOrdersSum is what the orders an item is on come to: how many, how
// many get money back if it is taken off, and how much.
func itemOrdersSum(list []itemOrder) (count, refunded int, refund int64) {
	for _, o := range list {
		if o.RefundKobo > 0 {
			refunded++
			refund += o.RefundKobo
		}
	}
	return len(list), refunded, refund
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
		place, err := readPlaceOf(r.Context(), tx, p, r.URL.Query().Get("place"))
		if err != nil {
			return err
		}
		list, err = s.itemOrdersTx(r.Context(), tx, p.TenantID, place, id, -1)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	// paid: the customers who get money back if it is taken off (a paid
	// order of nothing else is declined and refunded in full instead).
	count, refunded, refund := itemOrdersSum(list)
	writeJSON(w, http.StatusOK, map[string]any{"orders": list, "count": count, "paid": refunded, "refund_kobo": refund})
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
		// ExpectCount and ExpectRefundKobo are what the person was shown
		// (GET …/orders): refused when the orders changed since.
		ExpectCount      *int   `json:"expect_count"`
		ExpectRefundKobo *int64 `json:"expect_refund_kobo"`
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
	if in.Orders != "keep" && p.Environment != "" {
		// Refunds and cancellations reach the live payments, as the refund
		// and cancel routes do: never with a key limited to one environment.
		writeErr(w, http.StatusForbidden, "this key is limited to "+p.Environment+"; this reaches every environment")
		return
	}
	if len(id) == 0 || len(id) > 100 {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var list []itemOrder
	if err := s.tx(r, func(tx pgx.Tx) error {
		place, err := placeOf(r.Context(), tx, p, in.PlaceID)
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
		if list, err = s.itemOrdersTx(r.Context(), tx, p.TenantID, place, id, 0); err != nil {
			return err
		}
		if in.Orders != "keep" {
			count, _, refund := itemOrdersSum(list)
			if (in.ExpectCount != nil && *in.ExpectCount != count) || (in.ExpectRefundKobo != nil && *in.ExpectRefundKobo != refund) {
				return &ordersChanged{count: count, refund: refund}
			}
		}
		return auditTx(r, tx, "orders.item_out", id, map[string]any{"orders": in.Orders, "place": place, "count": len(list)})
	}); err != nil {
		var changed *ordersChanged
		if errors.As(err, &changed) {
			// Nothing was marked or done: the person looks again.
			writeJSON(w, http.StatusConflict, map[string]any{"error": "The orders changed while you looked. Check them again.",
				"count": changed.count, "refund_kobo": changed.refund})
			return
		}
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
				for _, line := range o.lines {
					if why = s.removeFromOrder(r, p, o, line, &card, &hand); why != "" {
						break
					}
				}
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

// ordersChanged: the orders an item is on are not what the person was
// shown.
type ordersChanged struct {
	count  int
	refund int64
}

func (e *ordersChanged) Error() string { return "the orders changed" }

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
	if o.Kind == "chat" {
		// The order read from the chat shows its lines from its draft.
		if err := s.draftItemRemoved(r.Context(), p, o.Reference, product); err != nil {
			s.Logger.Warn("orders: the chat order's lines after taking an item off", "reference", o.Reference, "err", err)
		}
	}
	return ""
}

// draftItemRemoved takes product off the lines of the chat order draft an
// order was placed from, so the chat shows the order as it is now.
func (s *Server) draftItemRemoved(ctx context.Context, p *Principal, reference, product string) error {
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `SELECT d.id FROM order_drafts d JOIN storefront_orders o ON o.id = d.order_id
			WHERE d.tenant_id = $1 AND o.reference = $2`, p.TenantID, reference).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		d, err := s.draftTx(ctx, tx, p.TenantID, id.String(), true)
		if err != nil {
			return err
		}
		keep := d.body.Lines[:0:0]
		for _, l := range d.body.Lines {
			if l.ItemID != product {
				keep = append(keep, l)
			}
		}
		if len(keep) == len(d.body.Lines) {
			return nil
		}
		d.body.Lines = keep
		return s.saveDraftTx(ctx, tx, &d, p.Actor())
	})
}

// declineForOut declines one order (to accept) or cancels it (accepted),
// refunding it where it was paid; it answers why not, or "".
func (s *Server) declineForOut(r *http.Request, p *Principal, o itemOrder) string {
	note := "Sorry, something on your order is sold out today."
	if o.Name != "" {
		note = "Sorry, " + o.Name + " is sold out today."
	}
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
		place, err := placeOf(r.Context(), tx, p, r.URL.Query().Get("place"))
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
		place, err := placeOf(r.Context(), tx, p, in.PlaceID)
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
	// Unpaid is how many of Sold are on checkouts not paid yet (they hold
	// their place under the limit until they lapse); ToMake is what is
	// sold, paid or not paid ahead, and not made yet.
	Unpaid int  `json:"unpaid,omitempty"`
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
	var place uuid.UUID
	all := r.URL.Query().Get("place") == "all"
	if err := s.tx(r, func(tx pgx.Tx) error {
		ctx := r.Context()
		var err error
		// The places it is for: one (?place=, else the caller's first), or
		// all those the caller works (?place=all), their counts together.
		var places []uuid.UUID
		if all {
			list, err := myPlaceListTx(ctx, tx, p)
			if err != nil {
				return err
			}
			for _, x := range list {
				places = append(places, x.ID)
			}
		} else {
			if place, err = readPlaceOf(ctx, tx, p, r.URL.Query().Get("place")); err != nil {
				return err
			}
			if place != uuid.Nil {
				places = []uuid.UUID{place}
			}
		}
		set, err := orderqueue.SettingsTx(ctx, tx, p.TenantID)
		if err != nil {
			return err
		}
		day = set.Day(time.Now())
		if places == nil {
			places = []uuid.UUID{}
		}
		// A daily limit across places is their limits added up, none when
		// any of them has none; out for today, when every one of them is.
		rows, err := tx.Query(ctx, `WITH ids AS (
			  SELECT product_id FROM product_kinds WHERE tenant_id = $1 AND kind IN ('daily', 'to_order')
			  UNION SELECT product_id FROM product_days WHERE tenant_id = $1 AND place_id = ANY ($2) AND day = $3 AND (sold > 0 OR made > 0 OR out_at IS NOT NULL))
			SELECT i.product_id, COALESCE((SELECT c.item->>'name' FROM storefront_catalogue c JOIN storefronts f ON f.id = c.storefront_id
			                                WHERE f.tenant_id = $1 AND c.row_id = i.product_id LIMIT 1), ''),
			       COALESCE(k.kind, CASE WHEN EXISTS (SELECT 1 FROM product_stock ps WHERE ps.tenant_id = $1 AND ps.product_id = i.product_id) THEN 'counted' ELSE 'unlimited' END),
			       COALESCE(d.sold, 0)::int, COALESCE(d.made, 0)::int,
			       CASE WHEN k.kind = 'daily' THEN CASE WHEN COALESCE(l.n, 0) = cardinality($2::uuid[]) THEN COALESCE(l.total, 0) ELSE 0 END
			            WHEN k.kind = 'to_order' THEN COALESCE(k.day_cap, 0) ELSE 0 END::int,
			       cardinality($2::uuid[]) > 0 AND COALESCE(d.outs, 0) = cardinality($2::uuid[]),
			       COALESCE((SELECT sum(COALESCE((x->>'quantity')::int, 0)) FROM storefront_orders o, jsonb_array_elements(o.basket) x
			                  WHERE o.tenant_id = $1 AND o.place_id = ANY ($2) AND o.business_day = $3 AND o.stage = 'awaiting'
			                    AND o.kind IN ('order', 'app', 'chat', 'trade')
			                    AND (x->>'id' = i.product_id OR x->>'id' IN (
			                      SELECT z->>'id' FROM storefront_catalogue c JOIN storefronts f ON f.id = c.storefront_id,
			                             jsonb_array_elements(CASE WHEN jsonb_typeof(c.item->'sizes') = 'array' THEN c.item->'sizes' ELSE '[]'::jsonb END) z
			                       WHERE f.tenant_id = $1 AND c.row_id = i.product_id))), 0)::int
			  FROM ids i
			  LEFT JOIN product_kinds k ON k.tenant_id = $1 AND k.product_id = i.product_id
			  LEFT JOIN LATERAL (SELECT count(*) AS n, sum(x.daily_limit) AS total FROM product_place_limits x
			                      WHERE x.tenant_id = $1 AND x.product_id = i.product_id AND x.place_id = ANY ($2)) l ON true
			  LEFT JOIN LATERAL (SELECT sum(x.sold) AS sold, sum(x.made) AS made, count(*) FILTER (WHERE x.out_at IS NOT NULL) AS outs FROM product_days x
			                      WHERE x.tenant_id = $1 AND x.product_id = i.product_id AND x.place_id = ANY ($2) AND x.day = $3) d ON true`, p.TenantID, places, day)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (toMakeItem, error) {
			var x toMakeItem
			err := r.Scan(&x.ProductID, &x.Name, &x.Kind, &x.Sold, &x.Made, &x.Limit, &x.Out, &x.Unpaid)
			x.ToMake = max(x.Sold-x.Unpaid-x.Made, 0)
			x.SoldOut = x.Out || (x.Limit > 0 && x.Sold >= x.Limit)
			return x, err
		})
		if err != nil {
			return err
		}
		var counted []string
		for i := range out {
			if out[i].Name == "" {
				if out[i].Name, err = sizeNameTx(ctx, tx, p.TenantID, out[i].ProductID); err != nil {
					return err
				}
			}
			switch out[i].Kind {
			case orderqueue.KindCounted:
				counted = append(counted, out[i].ProductID)
			case orderqueue.KindToOrder:
				if s.Orders == nil {
					continue
				}
				next, err := s.itemOrdersAtTx(ctx, tx, p.TenantID, places, out[i].ProductID, 5)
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
	res := map[string]any{"day": day.Format(time.DateOnly), "items": out}
	if all {
		res["all"] = true // every place the caller works, together
	} else if place != uuid.Nil {
		res["place_id"] = place // the place it is (phase 7)
	}
	writeJSON(w, http.StatusOK, res)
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
