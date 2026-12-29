package links

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/productstock"
)

// Orders accepted by themselves (docs/spec/business-links.md, §16.11). A
// place that accepts every order by itself (business_places.auto_accept)
// takes a linked business's order too: one to be paid now, and one paid
// later by a business the seller lets pay later, within its limit. Only at
// the seller's prices, and never for more than the seller has left: any
// other waits for the seller, and says why. (The switch a business had of
// its own works until its day: trade_settings.auto_accept_until.)

// Why an order waits for the seller though it accepts orders by themselves.
const (
	WaitsLater   = "later"    // it would be paid later, and the seller has not let them
	WaitsLimit   = "limit"    // they pay later, with neither a limit nor No limit chosen
	WaitsPrice   = "price"    // the buyer suggested another price
	WaitsNoPrice = "no_price" // an item has no price of the seller's
	WaitsStock   = "stock"    // it asks for more than the seller has left
)

// Waits is why a new order waits for the seller, where orders are accepted
// by themselves.
type Waits struct {
	Why string `json:"why"`
	// Item is the item with no price, or too little of; Left how many of
	// it are left.
	Item string `json:"item,omitempty"`
	Unit string `json:"unit,omitempty"`
	Left *int64 `json:"left,omitempty"`
}

// ByItself reports whether the seller accepts orders like this one by
// themselves, whatever this one says: paid now, or later by a business that
// may, with its limit chosen (its own switch, while it lasts, asks for no
// limit).
func (o Order) ByItself() bool {
	return (o.AutoAccept || o.PlaceAccepts) && (o.Pay != nil || o.given() && (o.AutoAccept || !o.Later.NeedsLimit))
}

// given is whether the seller lets the order's business pay later.
func (o Order) given() bool { return o.Later != nil && !o.Later.NotGiven }

// FillWaitsTx says why each of the seller in scope's orders waits, on those
// that do (Order.Waits).
func FillWaitsTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID, orders []Order) error {
	for i := range orders {
		w, err := WaitsTx(ctx, tx, seller, orders[i])
		if err != nil {
			return err
		}
		orders[i].Waits = w
		if err := FillLaterTx(ctx, tx, seller, &orders[i]); err != nil {
			return err
		}
	}
	return nil
}

// FillLaterTx says, on a new order over its buyer's limit, what was left of
// it and by how much the order goes over (Order.Later), in the seller's
// scope.
func FillLaterTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID, o *Order) error {
	if o.Status != OrderReceived || o.OverLimitAt == nil || !o.given() || o.Later.LimitKobo == nil {
		return nil
	}
	owed, err := OpenBalanceTx(ctx, tx, seller, o.Buyer, o.LinkID)
	if err != nil {
		return err
	}
	left := max(*o.Later.LimitKobo-owed, 0)
	o.Later.LeftKobo = &left
	if over := owed + linesTotal(o.Lines) + o.DeliveryKobo - *o.Later.LimitKobo; over > 0 {
		o.Later.OverKobo = &over
	}
	return nil
}

// WaitsTx is why a new order of the seller in scope waits for it: nil when
// nothing holds it, or when the seller accepts no order by itself. (Its
// buyer's credit is the credit check's to say.)
func WaitsTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID, o Order) (*Waits, error) {
	if o.Status != OrderReceived || o.Delivery != nil || !o.AutoAccept && !o.PlaceAccepts {
		return nil, nil
	}
	if !o.ByItself() {
		if o.given() {
			return &Waits{Why: WaitsLimit}, nil
		}
		return &Waits{Why: WaitsLater}, nil
	}
	if IsOffer(o.Lines) {
		return &Waits{Why: WaitsPrice}, nil
	}
	for _, l := range o.Lines {
		if l.PriceKobo < 1 || l.PricedBy == "" {
			return &Waits{Why: WaitsNoPrice, Item: l.Item, Unit: l.Unit}, nil
		}
	}
	// The link's own setting answers another price with the seller's.
	if !o.AutoAccept && !AsProposed(o.Lines) {
		return &Waits{Why: WaitsPrice}, nil
	}
	return tooLittleTx(ctx, tx, seller, o)
}

// tooLittleTx is the first item of an order the seller in scope has too
// little of, counting what orders accepted a moment ago take and have not
// taken off the shelf yet; nil when there is enough, or nothing of it is
// counted.
func tooLittleTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID, o Order) (*Waits, error) {
	if on, err := areas.Enabled(ctx, tx, seller, areas.Stock); err != nil || !on {
		return nil, err
	}
	var ids []string
	for _, l := range o.Lines {
		if l.ItemID != "" && l.Quantity > 0 {
			ids = append(ids, l.ItemID)
		}
	}
	taken, err := takenTx(ctx, tx, seller, o.ID)
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	for id := range taken {
		ids = append(ids, id)
	}
	counted, err := productstock.CountsTx(ctx, tx, seller, ids)
	if err != nil {
		return nil, err
	}
	// Two products may be counted by one stock item.
	gone := map[uuid.UUID]int64{}
	for id, n := range taken {
		if c, ok := counted[id]; ok {
			gone[c.StockItemID] += n * c.Uses
		}
	}
	for _, l := range o.Lines {
		c, ok := counted[l.ItemID]
		if !ok || l.Quantity <= 0 {
			continue
		}
		c.Count -= gone[c.StockItemID]
		if l.Quantity > c.Left() {
			left := c.Left()
			return &Waits{Why: WaitsStock, Item: l.Item, Unit: l.Unit, Left: &left}, nil
		}
		gone[c.StockItemID] += l.Quantity * c.Uses
	}
	return nil, nil
}

// takenTx is what the seller in scope's linked orders accepted a moment ago
// take, by item, whose stock is still to be lowered (DueStockTx).
func takenTx(ctx context.Context, tx pgx.Tx, seller, but uuid.UUID) (map[string]int64, error) {
	rows, err := tx.Query(ctx, `SELECT o.lines FROM link_orders_due d JOIN link_orders o ON o.order_id = d.object_id
		WHERE d.tenant_id = $1 AND d.kind = 'stock' AND d.object_id <> $2`, seller, but)
	if err != nil {
		return nil, err
	}
	all, err := pgx.CollectRows(rows, pgx.RowTo[[]byte])
	if err != nil {
		return nil, err
	}
	out := map[string]int64{}
	for _, raw := range all {
		var lines []OrderLine
		if err := json.Unmarshal(raw, &lines); err != nil {
			return nil, err
		}
		for _, l := range lines {
			if l.ItemID != "" {
				out[l.ItemID] += l.Quantity
			}
		}
	}
	return out, nil
}

// ByItselfTx is asked as an order is about to be accepted by itself, in the
// accepting transaction of the seller in scope: why it waits after all, nil
// to accept it, marked so. One order of a seller is accepted by itself at a
// time, so two for its last few are not both.
func ByItselfTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID, o Order) (*Waits, error) {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('taskiem accept by itself ' || $1::text, 0))`, seller); err != nil {
		return nil, err
	}
	w, err := WaitsTx(ctx, tx, seller, o)
	if err != nil || w != nil {
		return w, err
	}
	_, err = tx.Exec(ctx, `UPDATE storefront_orders SET accepted_by_itself = true WHERE tenant_id = $1 AND id = $2 AND status = 'received'`, seller, o.ID)
	return nil, err
}

// AcceptAgainTx has the worker look again in a minute at an order of the
// seller in scope that waits only for more stock (again); any other is
// taken off its list.
func AcceptAgainTx(ctx context.Context, tx pgx.Tx, seller, order uuid.UUID, again bool) error {
	if !again {
		return Undue(ctx, tx, seller, "accept", order)
	}
	_, err := tx.Exec(ctx, `INSERT INTO link_orders_due (tenant_id, kind, object_id, due_at) VALUES ($1, 'accept', $2, now() + interval '1 minute')
		ON CONFLICT (tenant_id, kind, object_id) DO UPDATE SET due_at = EXCLUDED.due_at, tries = 0`, seller, order)
	return err
}

// AcceptWaitingTx puts the orders that wait at the seller in scope's places
// that accept by themselves on the worker's list, those paid later only by
// businesses that may: a place's switch was turned on, or orders were moved
// to it.
func AcceptWaitingTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID) error {
	_, err := tx.Exec(ctx, `INSERT INTO link_orders_due (tenant_id, kind, object_id)
		SELECT s.tenant_id, 'accept', s.id FROM storefront_orders s JOIN link_orders o ON o.order_id = s.id
		  JOIN business_places b ON b.tenant_id = s.tenant_id AND b.id = s.place_id AND b.auto_accept AND b.retired_at IS NULL
		 WHERE s.tenant_id = $1 AND s.kind = 'trade' AND s.status = 'received'
		   AND (o.pay = 'now' OR EXISTS (SELECT 1 FROM trade_settings t WHERE t.tenant_id = o.tenant_id AND t.link_id = o.link_id AND t.pay_later))
		ON CONFLICT (tenant_id, kind, object_id) DO UPDATE SET due_at = now(), tries = 0`, seller)
	return err
}

// --- money back for what did not come ---

// MissingKobo is what an order already invoiced is worth less, once the
// seller said fewer were delivered, or agreed the buyer's count: the agreed
// price of what was billed and did not come. When nothing came at all, the
// delivery fee goes too.
func (o Order) MissingKobo() int64 {
	var t int64
	some := false
	for i, l := range o.Lines {
		billed := o.billed(i)
		came := billed
		if l.Delivered != nil {
			came = min(*l.Delivered, billed)
		}
		if o.ShortAgreedAt != nil && i < len(o.Short) {
			came = min(came, o.Short[i])
		}
		some = some || came > 0
		t += (billed - came) * l.PriceKobo
	}
	if t > 0 && !some {
		t += o.DeliveryKobo
	}
	return t
}

// MissingRefundsTx puts down what goes back of the money of an order paid
// before it went, for what did not come, in the seller's scope. Nothing when
// all of it was put down before.
func MissingRefundsTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID, o Order) error {
	if o.Pay == nil || o.Pay.PaidAt == nil || o.InvoiceID == nil || o.Status != OrderDelivered {
		return nil
	}
	owed, err := MissingLeftTx(ctx, tx, o)
	if err != nil {
		return err
	}
	return GiveBackTx(ctx, tx, seller, o, owed)
}

// GiveBackTx puts down owed kobo going back of what was paid of an order's
// invoice, for what did not come, in the seller's scope, each payment's part
// on the worker's list: the newest payment's first, never more than was paid
// and not going back already.
func GiveBackTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID, o Order, owed int64) error {
	if owed <= 0 || o.InvoiceID == nil {
		return nil
	}
	rows, err := tx.Query(ctx, `SELECT p.entry_id, sum(p.amount_kobo)::bigint - COALESCE((SELECT sum(r.amount_kobo) FROM link_refunds r
			WHERE r.order_id = $3 AND r.entry_id IS NOT DISTINCT FROM p.entry_id AND r.status NOT IN ('sent', 'void')), 0)::bigint
		FROM customer_invoice_payments p WHERE p.tenant_id = $1 AND p.invoice_id = $2 AND p.undoes IS NULL
		  AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id)
		GROUP BY p.entry_id ORDER BY max(p.created_at) DESC`, seller, *o.InvoiceID, o.ID)
	if err != nil {
		return err
	}
	type paid struct {
		Entry *uuid.UUID
		Kobo  int64
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (paid, error) {
		var p paid
		return p, r.Scan(&p.Entry, &p.Kobo)
	})
	if err != nil {
		return err
	}
	for _, p := range list {
		n := min(p.Kobo, owed)
		if n <= 0 {
			continue
		}
		id := uuid.Must(uuid.NewV7())
		if _, err := tx.Exec(ctx, `INSERT INTO link_refunds (id, tenant_id, order_id, link_id, buyer_tenant, entry_id, reason, amount_kobo)
			SELECT $2, tenant_id, order_id, link_id, buyer_tenant, $3, 'missing', $4 FROM link_orders WHERE order_id = $1`, o.ID, id, p.Entry, n); err != nil {
			return err
		}
		if err := dueTx(ctx, tx, seller, "refund", id, 0); err != nil {
			return err
		}
		owed -= n
	}
	return nil
}

// MissingUndoneTx follows a payment of the invoice of an order paid later
// being undone (a wrong match), in the seller's scope: what of it was still
// to go back for what did not come goes nowhere, and is for the caller to
// take off the invoice instead. (UnpaidAgainTx, for one paid now.)
func MissingUndoneTx(ctx context.Context, tx pgx.Tx, seller, invoice uuid.UUID, entry *uuid.UUID) (order uuid.UUID, kobo int64, err error) {
	err = tx.QueryRow(ctx, `WITH gone AS (UPDATE link_refunds r SET status = 'void', short_kobo = NULL, updated_at = now() FROM link_orders o
		WHERE o.order_id = r.order_id AND o.tenant_id = $1 AND o.invoice_id = $2 AND o.pay IS DISTINCT FROM 'now'
		  AND r.reason = 'missing' AND r.entry_id IS NOT DISTINCT FROM $3 AND r.status IN ('due', 'short', 'by_hand') AND r.asked_at IS NULL RETURNING r.order_id, r.amount_kobo)
		SELECT order_id, sum(amount_kobo)::bigint FROM gone GROUP BY order_id`, seller, invoice, entry).Scan(&order, &kobo)
	if errors.Is(err, pgx.ErrNoRows) {
		return order, 0, nil
	}
	return order, kobo, err
}

// MissingOffTx says kobo more came off what an order paid later is owed for
// what did not come (its bill says so), in the seller's scope.
func MissingOffTx(ctx context.Context, tx pgx.Tx, order uuid.UUID, kobo int64) error {
	_, err := tx.Exec(ctx, `UPDATE link_orders SET missing_off_kobo = missing_off_kobo + $2, missing_off_at = now(), updated_at = now() WHERE order_id = $1`, order, kobo)
	return err
}

// MissingLeftTx is what of an order's MissingKobo was neither taken off its
// invoice nor put down to go back yet, in the seller's scope.
func MissingLeftTx(ctx context.Context, tx pgx.Tx, o Order) (int64, error) {
	owed := o.MissingKobo()
	if owed <= 0 {
		return 0, nil
	}
	var done int64
	err := tx.QueryRow(ctx, `SELECT o.missing_off_kobo + COALESCE((SELECT sum(r.amount_kobo) FROM link_refunds r WHERE r.order_id = o.order_id AND r.reason = 'missing' AND r.status <> 'void'), 0)::bigint
		FROM link_orders o WHERE o.order_id = $1`, o.ID).Scan(&done)
	return max(owed-done, 0), err
}
