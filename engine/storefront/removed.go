package storefront

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/effects"
)

// Taking an item off an order (a busy day of orders, phase 5: "We're out
// for today", Remove it from all). The rest of the order stays: its lines
// for the item are taken off and its total drops by what they cost. A
// customer who paid more than the order now costs gets the difference
// back, recorded on its own (order_part_refunds): through Paystack where
// the order was paid by one card payment, else owed by hand (the owner
// sends it and marks it, MarkPartRefunded). The customer is told.

var (
	// ErrNotOnOrder: the order has none of the item (already taken off).
	ErrNotOnOrder = errors.New("storefront: the item is not on the order")
	// ErrWholeOrder: the item is all the order has; decline or cancel it
	// instead.
	ErrWholeOrder = errors.New("storefront: the item is the whole order")
)

// Removed is an item taken off an order.
type Removed struct {
	Reference string `json:"reference"`
	Name      string `json:"name"`
	Quantity  int    `json:"quantity"`
	// LessKobo is what the order's total dropped by; TotalKobo what it is now.
	LessKobo  int64 `json:"less_kobo"`
	TotalKobo int64 `json:"total_kobo"`
	// RefundKobo is what goes back to the customer; RefundHow card
	// (through Paystack, RefundFailed when it was refused) or hand.
	RefundKobo   int64  `json:"refund_kobo,omitempty"`
	RefundHow    string `json:"refund_how,omitempty"`
	RefundFailed string `json:"refund_failed,omitempty"`
}

// removableKinds are the orders an item can be taken off: a linked
// business's is changed from the order (its own change, both sides).
var removableKinds = map[string]bool{"order": true, "app": true, "chat": true}

// removableStages are the orders not made yet: waiting to be accepted or
// paid, or being made.
var removableStages = map[string]bool{"to_accept": true, "awaiting": true, "working": true, "working2": true}

// RemoveItem takes product off the order reference, and gives back what
// the customer paid over the order's new total.
func (o *Orders) RemoveItem(ctx context.Context, tenant uuid.UUID, reference, product, why, actor string) (Removed, error) {
	var out Removed
	var ord Order
	var refundID uuid.UUID
	var connection string
	err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		ord, err = scanOrder(tx.QueryRow(ctx, `SELECT `+orderCols+` FROM storefront_orders WHERE tenant_id = $1 AND reference = $2 FOR UPDATE`, tenant, reference))
		if err != nil {
			return err
		}
		switch {
		case !removableKinds[ord.Kind]:
			return fmt.Errorf("%w: a linked business's order is changed from the order", ErrDecision)
		case ord.Status == "awaiting_payment" || ord.Status == "price_changed":
			return fmt.Errorf("%w: the customer is paying or deciding on it now; decline it instead", ErrDecision)
		case !removableStages[ord.Stage]:
			return fmt.Errorf("%w: it is already made", ErrDecision)
		}
		var keep []Line
		for _, l := range ord.Basket {
			if l.ID != product {
				keep = append(keep, l)
				continue
			}
			if l.PackageQty > 0 {
				return fmt.Errorf("%w: it is part of a package; decline it instead", ErrDecision)
			}
			out.Name, out.Quantity, out.LessKobo = l.Name, out.Quantity+l.Quantity, out.LessKobo+l.LineKobo
		}
		if out.Quantity == 0 {
			return ErrNotOnOrder
		}
		if len(keep) == 0 {
			return ErrWholeOrder
		}
		out.Reference = ord.Reference
		out.TotalKobo = max(ord.TotalKobo-out.LessKobo, 0)
		if ord.DepositKobo != nil && *ord.DepositKobo > out.TotalKobo {
			return fmt.Errorf("%w: its deposit is more than it now costs; decline it instead", ErrDecision)
		}
		basket, err := json.Marshal(keep)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET basket = $3, total_kobo = $4, updated_at = now() WHERE tenant_id = $1 AND id = $2`,
			tenant, ord.ID, basket, out.TotalKobo); err != nil {
			return err
		}
		// What was paid over what it now costs goes back.
		over := ord.PaidKobo - ord.PartRefundedKobo - (out.TotalKobo + ord.ExtraKobo)
		if ord.PaidKobo > 0 && over > 0 {
			out.RefundKobo = over
			if err := tx.QueryRow(ctx, `SELECT COALESCE(options->>'connection', '') FROM storefront_actions WHERE storefront_id = $1 AND id = $2`,
				ord.storefront, ord.action).Scan(&connection); err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			_, card := paystackConnection(connection)
			out.RefundHow = "hand"
			if ord.PaidBy == "card" && card && ord.paymentRef != "" && ord.PaySeq == 0 && o.Payments != nil {
				out.RefundHow = "card"
			}
			refundID = uuid.Must(uuid.NewV7())
			if _, err := tx.Exec(ctx, `INSERT INTO order_part_refunds (id, tenant_id, order_id, product_id, name, amount_kobo, how, status, created_by)
				VALUES ($1, $2, $3, $4, $5, $6, $7, 'due', $8)`, refundID, tenant, ord.ID, product, out.Name, over, out.RefundHow, actor); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET part_refunded_kobo = part_refunded_kobo + $3 WHERE tenant_id = $1 AND id = $2`,
				tenant, ord.ID, over); err != nil {
				return err
			}
		}
		return audit(ctx, tx, tenant, "storefront.order_item_removed", reference, map[string]any{"by": actor, "product": product,
			"quantity": out.Quantity, "less_kobo": out.LessKobo, "refund_kobo": out.RefundKobo, "refund_how": out.RefundHow, "why": why})
	})
	if err != nil {
		return out, err
	}
	if out.RefundHow == "card" {
		name, _ := paystackConnection(connection)
		_, rerr := o.Payments.RefundPart(ctx, tenant, name, ord.paymentRef, out.RefundKobo, out.Name+" taken off "+reference)
		if rerr != nil && !errors.Is(rerr, effects.ErrFatal) {
			// Not refused, not made: the owner sends it by hand rather than
			// risk a second refund on a retry.
			rerr = fmt.Errorf("%w: %w", effects.ErrFatal, rerr)
		}
		status, note := "refunded", ""
		if rerr != nil {
			status, note = "failed", "The refund could not be made: "+rerr.Error()+". Send it back by hand and mark it refunded."
			out.RefundFailed = rerr.Error()
		}
		if err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE order_part_refunds SET status = $3, note = NULLIF($4, ''), done_at = CASE WHEN $3 = 'refunded' THEN now() END,
				done_by = CASE WHEN $3 = 'refunded' THEN 'system:paystack' END WHERE tenant_id = $1 AND id = $2`, tenant, refundID, status, note)
			return err
		}); err != nil {
			return out, err
		}
	}
	text := fmt.Sprintf("Sorry, %s is sold out today, so we took it off your order %s. Your order is now %s.", out.Name, reference, FormatNaira(out.TotalKobo))
	if why != "" && why != "out" {
		text = fmt.Sprintf("Sorry, we took %s off your order %s. Your order is now %s.", out.Name, reference, FormatNaira(out.TotalKobo))
	}
	switch {
	case out.RefundKobo > 0 && out.RefundHow == "card" && out.RefundFailed == "":
		text += " " + FormatNaira(out.RefundKobo) + " is on its way back to you; it reaches you in about 5 to 10 working days."
	case out.RefundKobo > 0:
		text += " We will send " + FormatNaira(out.RefundKobo) + " back to you."
	}
	if err := o.tell(ctx, tenant, reference, text, "removed:"+reference+":"+product); err != nil {
		o.log().Warn("storefront: telling of an item taken off", "reference", reference, "err", err)
	}
	return out, nil
}

// PartRefund is money owed back, or given back, for an item taken off a
// paid order.
type PartRefund struct {
	ID         uuid.UUID  `json:"id"`
	Reference  string     `json:"reference"`
	ProductID  string     `json:"product_id"`
	Name       string     `json:"name"`
	AmountKobo int64      `json:"amount_kobo"`
	How        string     `json:"how"`
	Status     string     `json:"status"`
	Note       string     `json:"note,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	DoneAt     *time.Time `json:"done_at,omitempty"`
}

// PartRefundsTx are the part refunds of the business: of one order when
// reference is set, else those still to send (due or failed).
func PartRefundsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference string) ([]PartRefund, error) {
	rows, err := tx.Query(ctx, `SELECT r.id, o.reference, r.product_id, r.name, r.amount_kobo, r.how, r.status, COALESCE(r.note, ''), r.created_at, r.done_at
		FROM order_part_refunds r JOIN storefront_orders o ON o.id = r.order_id
		WHERE r.tenant_id = $1 AND (CASE WHEN $2 = '' THEN r.status <> 'refunded' ELSE o.reference = $2 END)
		ORDER BY r.created_at LIMIT 500`, tenant, reference)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (PartRefund, error) {
		var x PartRefund
		return x, r.Scan(&x.ID, &x.Reference, &x.ProductID, &x.Name, &x.AmountKobo, &x.How, &x.Status, &x.Note, &x.CreatedAt, &x.DoneAt)
	})
}

// MarkPartRefunded records that the owner sent a part refund back
// themselves, and tells the customer. A second call reports the first.
func (o *Orders) MarkPartRefunded(ctx context.Context, tenant, id uuid.UUID, actor string) (PartRefund, error) {
	var x PartRefund
	marked := false
	err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT r.id, o.reference, r.product_id, r.name, r.amount_kobo, r.how, r.status, COALESCE(r.note, ''), r.created_at, r.done_at
			FROM order_part_refunds r JOIN storefront_orders o ON o.id = r.order_id WHERE r.tenant_id = $1 AND r.id = $2 FOR UPDATE OF r`, tenant, id).
			Scan(&x.ID, &x.Reference, &x.ProductID, &x.Name, &x.AmountKobo, &x.How, &x.Status, &x.Note, &x.CreatedAt, &x.DoneAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNoOrder
		}
		if err != nil || x.Status == "refunded" {
			return err
		}
		if err := tx.QueryRow(ctx, `UPDATE order_part_refunds SET status = 'refunded', done_at = now(), done_by = $3, note = NULL
			WHERE tenant_id = $1 AND id = $2 RETURNING done_at`, tenant, id, actor).Scan(&x.DoneAt); err != nil {
			return err
		}
		x.Status, x.Note, marked = "refunded", "", true
		return audit(ctx, tx, tenant, "storefront.part_refunded", x.Reference, map[string]any{"by": actor, "amount_kobo": x.AmountKobo, "product": x.ProductID})
	})
	if err != nil || !marked {
		return x, err
	}
	if err := o.tell(ctx, tenant, x.Reference, FormatNaira(x.AmountKobo)+" for "+x.Name+" on your order "+x.Reference+" has been sent back to you.",
		"part-refunded:"+x.ID.String()); err != nil {
		o.log().Warn("storefront: telling of a part refund", "reference", x.Reference, "err", err)
	}
	return x, nil
}
