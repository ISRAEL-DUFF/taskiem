package links

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Paying for an order now (docs/spec/business-links.md, "Paying for an
// order now"; migration 01860). The buyer says how it pays when it places
// the order. To be paid now, an order the seller accepts waits for its
// payment (OrderToPay) until pay_by; its invoice waits with it and is
// never counted owed. Paid, the seller prepares it; not paid in a day,
// order, invoice and bill are cancelled and nobody owes anything. Money
// that came for an order then cancelled goes back (link_refunds).

// RefundMissing is money going back for what did not come of a paid order
// (link_refunds.reason), the order itself standing.
const RefundMissing = "missing"

// OrderToPay is an accepted order waiting to be paid.
const OrderToPay = "awaiting_payment"

// ErrPaying: a payment of the order is on its way, so it is not cancelled
// now.
var ErrPaying = errors.New("links: a payment of the order is on its way")

// refundSQL is what goes back of an order's money, as one figure
// (stock.PayRefund's JSON), null when nothing does: what is still to go
// back while any is, else all that went.
// Of money for what did not come, some for the seller to send itself and
// some going from its wallet: what it sends itself, first.
const refundSQL = `(SELECT jsonb_build_object('amount_kobo', COALESCE(sum(r.amount_kobo) FILTER (WHERE r.status = 'by_hand' AND r.reason = 'missing'),
	sum(r.amount_kobo) FILTER (WHERE r.status <> 'sent'), sum(r.amount_kobo)),
	'status', CASE WHEN bool_or(r.status = 'by_hand') THEN 'by_hand' WHEN bool_or(r.status = 'short') THEN 'short'
		WHEN bool_or(r.status = 'due') THEN 'due' ELSE 'sent' END,
	'short_kobo', COALESCE(max(r.short_kobo) FILTER (WHERE r.status = 'short'), 0),
	'by_hand', bool_or(r.status = 'by_hand' OR r.status = 'sent' AND r.payout_ref IS NULL),
	'missing', bool_and(r.reason = 'missing'),
	'sent_at', CASE WHEN bool_and(r.status = 'sent') THEN max(r.sent_at) END)
	FROM link_refunds r WHERE r.order_id = o.order_id AND r.status <> 'void' HAVING count(*) > 0)`

// SetPurchasePayTx keeps how the buyer in scope pays a purchase it has not
// sent yet: now, or later on the seller's terms ("" leaves it unsaid, and
// sending it settles it: stock.SettlePayTx).
func SetPurchasePayTx(ctx context.Context, tx pgx.Tx, buyer, id uuid.UUID, how string) error {
	switch how {
	case "":
		return nil
	case stock.PayNow, stock.PayLater:
	default:
		return fmt.Errorf("%w: pay is now or later", ErrInvalid)
	}
	var linked bool
	if err := tx.QueryRow(ctx, `SELECT COALESCE(p.link_id, s.link_id) IS NOT NULL FROM purchase_orders p JOIN suppliers s ON s.tenant_id = p.tenant_id AND s.id = p.supplier_id
		WHERE p.tenant_id = $1 AND p.id = $2`, buyer, id).Scan(&linked); err != nil {
		return err
	}
	if !linked {
		return fmt.Errorf("%w: how an order is paid is said of a business on Taskiem", ErrInvalid)
	}
	if how == stock.PayLater {
		// Only a business the seller lets pay later (its terms, mirrored);
		// one sent so already, asked again, is as it was.
		var given bool
		var name string
		err := tx.QueryRow(ctx, `SELECT s.name, EXISTS (SELECT 1 FROM supplier_terms t WHERE t.tenant_id = p.tenant_id AND t.link_id = COALESCE(p.link_id, s.link_id))
			OR p.status <> 'drafted' AND p.pay = 'later'
			FROM purchase_orders p JOIN suppliers s ON s.tenant_id = p.tenant_id AND s.id = p.supplier_id WHERE p.tenant_id = $1 AND p.id = $2`, buyer, id).Scan(&name, &given)
		if err != nil {
			return err
		}
		if !given {
			return fmt.Errorf("%w: %s does not let you pay later; pay for this order now", ErrInvalid, name)
		}
	}
	if how == stock.PayNow {
		// Paid through its bill, which only a business using Money gets.
		if on, err := areas.Enabled(ctx, tx, buyer, areas.Money); err != nil {
			return err
		} else if !on {
			return fmt.Errorf("%w: turn on Money to pay for an order now", ErrInvalid)
		}
	}
	// Asked again with what it was sent with, it is the same.
	tag, err := tx.Exec(ctx, `UPDATE purchase_orders SET pay = $3, updated_at = CASE WHEN status = 'drafted' THEN now() ELSE updated_at END
		WHERE tenant_id = $1 AND id = $2 AND (status = 'drafted' OR pay = $3)`, buyer, id, how)
	if err == nil && tag.RowsAffected() == 0 {
		err = fmt.Errorf("%w: the order was sent already", ErrState)
	}
	return err
}

// PayNowOf is the seller in scope's order an invoice was raised for, when
// it is to be paid now; ok false for any other invoice.
func PayNowOf(ctx context.Context, tx pgx.Tx, seller, invoice uuid.UUID) (uuid.UUID, bool, error) {
	var id uuid.UUID
	err := tx.QueryRow(ctx, `SELECT order_id FROM link_orders WHERE tenant_id = $1 AND invoice_id = $2 AND pay = 'now'`, seller, invoice).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return id, false, nil
	}
	return id, err == nil, err
}

// LockPayInvoiceTx locks the invoice of the seller in scope's order to be
// paid now before the order itself is locked, the order a payment of it
// takes them in.
func LockPayInvoiceTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID, ref string) error {
	o, err := GetOrderTx(ctx, tx, ref, false)
	if err != nil || o.InvoiceID == nil {
		return err
	}
	_, err = tx.Exec(ctx, `SELECT 1 FROM customer_invoices WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, seller, *o.InvoiceID)
	return err
}

// PaidNowTx moves the order of an invoice just paid in full to paid, in
// the seller's scope and the payment's transaction: how it was paid, its
// day to pay done with. ok false when the invoice is no order's to be paid
// now, or it was paid already.
func PaidNowTx(ctx context.Context, tx pgx.Tx, seller, invoice uuid.UUID, how string) (uuid.UUID, bool, error) {
	var id uuid.UUID
	err := tx.QueryRow(ctx, `UPDATE link_orders SET paid_at = now(), paid_how = $3, updated_at = now()
		WHERE tenant_id = $1 AND invoice_id = $2 AND pay = 'now' AND paid_at IS NULL RETURNING order_id`, seller, invoice, how).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return id, false, nil
	}
	if err != nil {
		return id, false, err
	}
	tag, err := tx.Exec(ctx, `UPDATE storefront_orders SET status = 'paid', updated_at = now() WHERE id = $1 AND status = 'awaiting_payment'`, id)
	if err != nil {
		return id, false, err
	}
	if tag.RowsAffected() == 0 {
		// Called off before the money was counted: it goes back.
		tag, err := tx.Exec(ctx, `UPDATE storefront_orders SET status = 'refund_due', updated_at = now() WHERE id = $1 AND status IN ('cancelled', 'declined')`, id)
		if err != nil {
			return id, false, err
		}
		if tag.RowsAffected() > 0 {
			if _, err := storefront.TradeRefundsTx(ctx, tx, seller, id); err != nil {
				return id, false, err
			}
			if err := dueTx(ctx, tx, seller, "mirror", id, 0); err != nil {
				return id, false, err
			}
		}
	}
	return id, true, Undue(ctx, tx, seller, "unpaid", id)
}

// UnpaidAgainTx follows a payment of an invoice being undone (a wrong
// match, or money the bank took back), in the seller's scope: an order
// paid and still with the seller waits for its payment again, a new day;
// one that went out already is owed as any order is. A refund of that
// payment not sent yet goes nowhere; closed says none of a cancelled
// order's money waits any more, so the caller voids its invoice; missing is
// what of the payment was still to go back for what did not come, for the
// caller to take off the invoice instead.
func UnpaidAgainTx(ctx context.Context, tx pgx.Tx, seller, invoice uuid.UUID, entry *uuid.UUID) (closed bool, missing int64, err error) {
	id, ok, err := PayNowOf(ctx, tx, seller, invoice)
	if err != nil || !ok {
		return false, 0, err
	}
	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM storefront_orders WHERE id = $1 FOR UPDATE`, id).Scan(&status); err != nil {
		return false, 0, err
	}
	switch status {
	case "paid":
		if _, err := tx.Exec(ctx, `UPDATE link_orders SET paid_at = NULL, paid_how = NULL, ready_at = NULL WHERE order_id = $1`, id); err != nil {
			return false, 0, err
		}
		next, err := storefront.AcceptTradeTx(ctx, tx, seller, id)
		if err != nil {
			return false, 0, err
		}
		if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET status = $2, updated_at = now() WHERE id = $1`, id, next); err != nil {
			return false, 0, err
		}
		_, err = tx.Exec(ctx, `UPDATE customer_invoices SET pay_by = (SELECT pay_by FROM link_orders WHERE order_id = $3), updated_at = now() WHERE tenant_id = $1 AND id = $2`,
			seller, invoice, id)
		return false, 0, err
	case "dispatched", "on_the_way", "arrived", "completed":
		if _, err := tx.Exec(ctx, `UPDATE link_orders SET pay = 'later', pay_by = NULL, paid_at = NULL, paid_how = NULL, updated_at = now() WHERE order_id = $1`, id); err != nil {
			return false, 0, err
		}
		if _, err := tx.Exec(ctx, `UPDATE customer_invoices SET pay_by = NULL, updated_at = now() WHERE tenant_id = $1 AND id = $2`, seller, invoice); err != nil {
			return false, 0, err
		}
		err := tx.QueryRow(ctx, `WITH gone AS (UPDATE link_refunds SET status = 'void', short_kobo = NULL, updated_at = now()
			WHERE order_id = $1 AND reason = 'missing' AND entry_id IS NOT DISTINCT FROM $2 AND status IN ('due', 'short', 'by_hand') AND asked_at IS NULL RETURNING amount_kobo)
			SELECT COALESCE(sum(amount_kobo), 0)::bigint FROM gone`, id, entry).Scan(&missing)
		return false, missing, err
	case "refund_due":
		// (A payment only recorded, with no money of the log's: once none of
		// those is counted any more.)
		if _, err := tx.Exec(ctx, `UPDATE link_refunds r SET status = 'void', short_kobo = NULL, updated_at = now()
			WHERE r.order_id = $1 AND r.entry_id IS NOT DISTINCT FROM $2 AND r.status IN ('due', 'short', 'by_hand') AND r.asked_at IS NULL
			  AND ($2::uuid IS NOT NULL OR NOT EXISTS (SELECT 1 FROM customer_invoice_payments p WHERE p.invoice_id = $3 AND p.entry_id IS NULL AND p.undoes IS NULL
			       AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id)))`, id, entry, invoice); err != nil {
			return false, 0, err
		}
		if err := refundsDoneTx(ctx, tx, seller, id); err != nil {
			return false, 0, err
		}
		err := tx.QueryRow(ctx, `SELECT status <> 'refund_due' FROM storefront_orders WHERE id = $1`, id).Scan(&closed)
		return closed, 0, err
	}
	return false, 0, nil
}

// LateMoneyTx puts money that came for an order already cancelled on its
// way back, in the seller's scope: what is left of the entry, paid into
// its void invoice. ok false when the invoice is no such order's, and the
// money is left for a person as any is.
func LateMoneyTx(ctx context.Context, tx pgx.Tx, seller, invoice, entry uuid.UUID) (bool, error) {
	id, ok, err := PayNowOf(ctx, tx, seller, invoice)
	if err != nil || !ok {
		return false, err
	}
	left, ok, err := moneylog.LockLeft(ctx, tx, entry)
	if err != nil || !ok {
		return false, err
	}
	// Going back already (heard of again): what is left of it is what
	// nothing else has, that refund's not included.
	var going bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM link_refunds WHERE order_id = $1 AND entry_id = $2 AND status <> 'void')`, id, entry).Scan(&going); err != nil || going {
		return going, err
	}
	if left <= 0 {
		return false, nil
	}
	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM storefront_orders WHERE id = $1 FOR UPDATE`, id).Scan(&status); err != nil {
		return false, err
	}
	if TradeStatus(status, false) != OrderCancelled && status != "declined" {
		return false, nil
	}
	var refund uuid.UUID
	err = tx.QueryRow(ctx, `INSERT INTO link_refunds (id, tenant_id, order_id, link_id, buyer_tenant, entry_id, reason, amount_kobo)
		SELECT $2, tenant_id, order_id, link_id, buyer_tenant, $3, 'late', $4 FROM link_orders WHERE order_id = $1
		ON CONFLICT (order_id, entry_id) WHERE reason <> 'missing' DO UPDATE SET status = 'due', reason = 'late', amount_kobo = EXCLUDED.amount_kobo, short_kobo = NULL,
			asked_at = NULL, attempt = link_refunds.attempt + 1, updated_at = now() WHERE link_refunds.status = 'void'
		RETURNING id`, id, uuid.Must(uuid.NewV7()), entry, left).Scan(&refund)
	if err != nil {
		return false, err
	}
	// Nothing else is offered it meanwhile (taskiem_money_entry_left leaves
	// it out too).
	if _, err := tx.Exec(ctx, `INSERT INTO money_match_state (entry_id, tenant_id, state, held_reason) VALUES ($1, $2, 'matched', $3)
		ON CONFLICT (entry_id) DO UPDATE SET state = EXCLUDED.state, held_reason = EXCLUDED.held_reason, considered_at = now()`, entry, seller, HeldGoingBack); err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET status = 'refund_due', updated_at = now() WHERE id = $1`, id); err != nil {
		return false, err
	}
	if err := dueTx(ctx, tx, seller, "mirror", id, 0); err != nil {
		return false, err
	}
	return true, dueTx(ctx, tx, seller, "refund", refund, 0)
}

// HeldGoingBack is why late money is not for anything else.
const HeldGoingBack = "the money went back to the payer, or is on its way back: the order it came for was cancelled"

// ClaimedTx is whether the buyer said it paid the invoice of the seller in
// scope and the seller has not said yet whether the money came.
func ClaimedTx(ctx context.Context, tx pgx.Tx, seller, invoice uuid.UUID) (bool, error) {
	var open bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM payment_claims WHERE tenant_id = $1 AND invoice_id = $2 AND status = 'open')`, seller, invoice).Scan(&open)
	return open, err
}

// PayWaitsTx is the run of a payment of an order to be paid now that waits
// for a person of the buyer in scope to approve it, nothing sent yet: what
// cancelling the order withdraws. Nil when there is none.
func PayWaitsTx(ctx context.Context, tx pgx.Tx, purchase uuid.UUID) (*uuid.UUID, error) {
	var run uuid.UUID
	err := tx.QueryRow(ctx, `SELECT p.run_id FROM bill_payments p JOIN bills b ON b.id = p.bill_id
		WHERE b.purchase_id = $1 AND b.pay_by IS NOT NULL AND p.status = 'pending' AND p.sent_at IS NULL
		  AND EXISTS (SELECT 1 FROM approvals a WHERE a.run_id = p.run_id AND a.status = 'open') LIMIT 1`, purchase).Scan(&run)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &run, nil
}

// CloseMineTx cancels the buyer in scope's own order still to be paid, and
// its bill, and nothing of the seller's: for a link that ended, where
// neither side can be entered from the other.
func CloseMineTx(ctx context.Context, tx pgx.Tx, buyer, id uuid.UUID) error {
	tag, err := tx.Exec(ctx, `UPDATE purchase_orders SET status = 'cancelled', cancelled_at = now(), seller_status = 'cancelled', cancel_asked_at = NULL, updated_at = now()
		WHERE id = $1 AND seller_status = 'awaiting_payment'`, id)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	return closeBillTx(ctx, tx, buyer, id)
}

// EndedTx is whether the purchase of the buyer in scope is one still to be
// paid whose link has ended: the seller's side is out of its reach (a link
// one of them blocked is not, until its orders are settled).
func EndedTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (bool, error) {
	p, err := purchaseTx(ctx, tx, id)
	if err != nil || p.Link == nil || p.SellerStatus != OrderToPay || p.Status == "cancelled" {
		return false, err
	}
	on, err := reaches(ctx, tx, *p.Link)
	return !on, err
}

// LinkEndedTx is whether an order's link has ended, for either side.
func LinkEndedTx(ctx context.Context, tx pgx.Tx, link uuid.UUID) (bool, error) {
	on, err := reaches(ctx, tx, link)
	return !on, err
}

// CloseToPayTx cancels an accepted order still to be paid, from the
// buyer's scope: its own order and bill first, then the seller's side,
// entered through the door, with the order and its invoice locked, for
// the caller to cancel them in the same transaction. unpaid: its day to
// pay is over (the worker); else the buyer cancels it. Refused while a
// payment is on its way (ErrPaying), and when it is not waiting to be paid
// any more (ErrState).
func CloseToPayTx(ctx context.Context, tx pgx.Tx, buyer, id uuid.UUID, unpaid bool, by Actor) (*Told, Order, error) {
	p, err := purchaseTx(ctx, tx, id)
	if err != nil {
		return nil, Order{}, err
	}
	if p.Link == nil || p.SellerStatus != OrderToPay || p.Status == "cancelled" {
		return nil, Order{}, fmt.Errorf("%w: %s is not waiting to be paid", ErrState, p.Reference)
	}
	if err := closeBillTx(ctx, tx, buyer, id); err != nil {
		return nil, Order{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE purchase_orders SET status = 'cancelled', cancelled_at = now(), seller_status = 'cancelled', seller_note = NULL, cancel_asked_at = NULL, updated_at = now()
		WHERE id = $1`, id); err != nil {
		return nil, Order{}, err
	}
	word := "cancelled"
	if unpaid {
		word = "unpaid"
	}
	if err := stockAuditTx(ctx, tx, buyer, "purchase."+word, p.Reference, id, by); err != nil {
		return nil, Order{}, err
	}
	name, err := businessName(ctx, tx, buyer)
	if err != nil {
		return nil, Order{}, err
	}
	detail, _ := json.Marshal(map[string]any{"reference": p.Reference})
	seller, err := EnterTx(ctx, tx, *p.Link, "link.order."+word, detail, by)
	if err != nil {
		return nil, Order{}, err
	}
	// The invoice's lock first, as a payment of it takes them.
	if _, err := tx.Exec(ctx, `SELECT 1 FROM customer_invoices WHERE id = (SELECT invoice_id FROM link_orders WHERE link_id = $1 AND source_id = $2) FOR UPDATE`, *p.Link, p.ID); err != nil {
		return nil, Order{}, err
	}
	o, err := orderOf(ctx, tx, *p.Link, p.ID)
	if err != nil {
		return nil, Order{}, err
	}
	if o.Status != OrderToPay {
		return nil, o, fmt.Errorf("%w: %s is %s", ErrState, p.Reference, o.Status)
	}
	// "I have paid" waits for the seller's word first: money may be with it.
	if o.InvoiceID != nil {
		if claimed, err := ClaimedTx(ctx, tx, seller, *o.InvoiceID); err != nil {
			return nil, o, err
		} else if claimed {
			return nil, o, ErrPaying
		}
	}
	if unpaid {
		if _, err := tx.Exec(ctx, `UPDATE link_orders SET unpaid_at = now(), updated_at = now() WHERE order_id = $1`, o.ID); err != nil {
			return nil, o, err
		}
	}
	// The seller's older words ("Only 4 bags left") were not about this.
	if _, err := tx.Exec(ctx, `UPDATE link_orders SET seller_note = NULL, updated_at = now() WHERE order_id = $1 AND seller_note IS NOT NULL`, o.ID); err != nil {
		return nil, o, err
	}
	event := "cancelled_to_pay"
	if unpaid {
		event = "unpaid"
	}
	return &Told{Tenant: seller, Event: event, Reference: p.Reference, From: name, Order: o.ID, Purchase: p.ID, Link: *p.Link, FromTenant: buyer}, o, nil
}

// closeBillTx voids the bill of an order being cancelled unpaid, in the
// buyer's scope, unless a payment of it is on its way.
func closeBillTx(ctx context.Context, tx pgx.Tx, buyer, purchase uuid.UUID) error {
	var bill uuid.UUID
	var paying, sent int64
	err := tx.QueryRow(ctx, `SELECT id, paying_kobo, `+uncountedSQL+` FROM bills WHERE tenant_id = $1 AND purchase_id = $2 AND pay_by IS NOT NULL FOR UPDATE`, buyer, purchase).
		Scan(&bill, &paying, &sent)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // its bill has not come yet
	}
	if err != nil {
		return err
	}
	if paying > 0 || sent > 0 {
		return ErrPaying
	}
	_, err = tx.Exec(ctx, `UPDATE bills SET voided = true, mirrored_at = now() WHERE id = $1`, bill)
	return err
}

// OrderRefund is money going back to a linked buyer (link_refunds).
type OrderRefund struct {
	ID         uuid.UUID
	Seller     uuid.UUID
	Order      uuid.UUID
	Link       uuid.UUID
	Buyer      uuid.UUID
	Entry      *uuid.UUID
	Reason     string
	AmountKobo int64
	Status     string
	PayoutRef  string
	Asked      bool
	AskedAt    *time.Time
	Attempt    int
	Reference  string // the buyer's order
	Invoice    *uuid.UUID
	BuyerName  string
}

// RefundTx is a refund of the seller in scope, locked.
func RefundTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (OrderRefund, error) {
	var r OrderRefund
	err := tx.QueryRow(ctx, `SELECT r.id, r.tenant_id, r.order_id, r.link_id, r.buyer_tenant, r.entry_id, r.reason, r.amount_kobo, r.status, COALESCE(r.payout_ref, ''),
		r.asked_at, r.attempt, o.purchase_reference, o.invoice_id, o.buyer_name
		FROM link_refunds r JOIN link_orders o ON o.order_id = r.order_id WHERE r.id = $1 FOR UPDATE OF r`, id).
		Scan(&r.ID, &r.Seller, &r.Order, &r.Link, &r.Buyer, &r.Entry, &r.Reason, &r.AmountKobo, &r.Status, &r.PayoutRef, &r.AskedAt, &r.Attempt, &r.Reference, &r.Invoice, &r.BuyerName)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrNotFound
	}
	r.Asked = r.AskedAt != nil
	return r, err
}

// AskRefundTx says the rail is about to be asked to send a refund: from
// now on it is only asked the same again, never sent another way.
func AskRefundTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	tag, err := tx.Exec(ctx, `UPDATE link_refunds SET asked_at = COALESCE(asked_at, now()), status = 'due', short_kobo = NULL, updated_at = now()
		WHERE id = $1 AND status IN ('due', 'short')`, id)
	if err == nil && tag.RowsAffected() == 0 {
		err = fmt.Errorf("%w: the refund was settled meanwhile", ErrState) // the seller sent it itself
	}
	return err
}

// RefundRetry is how often a refund waiting for the seller to add money is
// tried again by itself.
const RefundRetry = 5 * time.Minute

// RefundLaterTx tries a refund again in a while, as it stands: nothing about
// it changed.
func RefundLaterTx(ctx context.Context, tx pgx.Tx, r OrderRefund) error {
	return dueTx(ctx, tx, r.Seller, "refund", r.ID, RefundRetry)
}

// RefundUnaskedTx tries a refund again in a while whose rail has no record of
// it: nothing of it moved, so it is as if it was never asked for.
func RefundUnaskedTx(ctx context.Context, tx pgx.Tx, r OrderRefund) error {
	if _, err := tx.Exec(ctx, `UPDATE link_refunds SET asked_at = NULL, updated_at = now() WHERE id = $1 AND status IN ('due', 'short')`, r.ID); err != nil {
		return err
	}
	return RefundLaterTx(ctx, tx, r)
}

// HoldRefundTx keeps why a refund waits, nothing of it having moved: short,
// with what the seller adds to its wallet first (kobo), or by_hand, for the
// seller to send itself. It reports whether that is news; both sides'
// orders follow by the mirror. Settled meanwhile (the seller sent it
// itself while the wallet was asked), it stays so.
func HoldRefundTx(ctx context.Context, tx pgx.Tx, r OrderRefund, status string, short int64) (bool, error) {
	var kobo *int64
	if status == stock.RefundShort && short > 0 {
		kobo = &short
	}
	tag, err := tx.Exec(ctx, `UPDATE link_refunds SET status = $2, short_kobo = $3,
		attempt = attempt + CASE WHEN asked_at IS NULL THEN 0 ELSE 1 END, asked_at = NULL, updated_at = now() WHERE id = $1 AND status IN ('due', 'short')`, r.ID, status, kobo)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return false, Undue(ctx, tx, r.Seller, "refund", r.ID)
	}
	if status == stock.RefundByHand {
		if err := Undue(ctx, tx, r.Seller, "refund", r.ID); err != nil {
			return false, err
		}
	} else if err := dueTx(ctx, tx, r.Seller, "refund", r.ID, RefundRetry); err != nil {
		return false, err
	}
	return r.Status != status, dueTx(ctx, tx, r.Seller, "mirror", r.Order, 0)
}

// RetryRefundsTx tries the seller in scope's waiting refunds again now
// (money was added to its wallet).
func RetryRefundsTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID) (int, error) {
	tag, err := tx.Exec(ctx, `INSERT INTO link_orders_due (tenant_id, kind, object_id) SELECT tenant_id, 'refund', id FROM link_refunds WHERE tenant_id = $1 AND status = 'short'
		ON CONFLICT (tenant_id, kind, object_id) DO UPDATE SET due_at = now(), tries = 0`, seller)
	return int(tag.RowsAffected()), err
}

// RefundSentTx says a refund went, in the seller's scope: ref the wallet's
// own for the transfer ("" sent by hand). The order is refunded once all
// of its money went.
func RefundSentTx(ctx context.Context, tx pgx.Tx, r OrderRefund, ref string) error {
	if _, err := tx.Exec(ctx, `UPDATE link_refunds SET status = 'sent', short_kobo = NULL, payout_ref = NULLIF($2, ''), sent_at = now(), updated_at = now() WHERE id = $1`,
		r.ID, ref); err != nil {
		return err
	}
	if err := Undue(ctx, tx, r.Seller, "refund", r.ID); err != nil {
		return err
	}
	return refundsDoneTx(ctx, tx, r.Seller, r.Order)
}

// refundsDoneTx closes an order none of whose refunds wait any more:
// refunded, or cancelled when none went.
func refundsDoneTx(ctx context.Context, tx pgx.Tx, seller, order uuid.UUID) error {
	if _, err := tx.Exec(ctx, `UPDATE storefront_orders s SET status = CASE WHEN x.sent THEN 'refunded' ELSE 'cancelled' END,
		refunded_at = CASE WHEN x.sent THEN now() ELSE s.refunded_at END, updated_at = now()
		FROM (SELECT COALESCE(bool_or(status = 'sent'), false) AS sent, COALESCE(bool_or(status IN ('due', 'short', 'by_hand')), false) AS waits
			FROM link_refunds WHERE order_id = $1) x
		WHERE s.id = $1 AND s.status = 'refund_due' AND NOT x.waits`, order); err != nil {
		return err
	}
	return dueTx(ctx, tx, seller, "mirror", order, 0)
}

// payOf reads an order's payment from its columns: nil when it is not to
// be paid now.
func payOf(now *bool, p stock.Pay, refund []byte) (*stock.Pay, error) {
	if now == nil || !*now {
		return nil, nil
	}
	p.How = stock.PayNow
	if refund != nil {
		p.Refund = &stock.PayRefund{}
		if err := json.Unmarshal(refund, p.Refund); err != nil {
			return nil, err
		}
	}
	return &p, nil
}

// laterOf reads on whose terms an order is paid later: nil when it is paid
// now, or nothing is to be said of it. A new one of a buyer the seller does
// not let pay later says so (NotGiven): accepting it, the seller lets it.
func laterOf(o Order, terms, refund []byte) (*stock.Later, error) {
	if o.Pay != nil || o.Delivery != nil || terms == nil && refund == nil && o.OrderStatus != OrderReceived {
		return nil, nil
	}
	l := &stock.Later{NotGiven: terms == nil}
	if terms != nil {
		if err := json.Unmarshal(terms, l); err != nil {
			return nil, err
		}
	}
	if refund != nil {
		l.Refund = &stock.PayRefund{}
		if err := json.Unmarshal(refund, l.Refund); err != nil {
			return nil, err
		}
	}
	return l, nil
}

// mirroredPay is what of a seller's Pay the buyer's purchase order keeps:
// never what the seller's wallet has.
type mirroredPay struct {
	By, PaidAt *time.Time
	PaidHow    *string
	Status     *string
	Kobo       *int64
	SentAt     *time.Time
	ByHand     bool
	Missing    bool
}

func mirrorPay(o Order) mirroredPay {
	var m mirroredPay
	if p := o.Pay; p != nil {
		m.By, m.PaidAt = p.By, p.PaidAt
		if p.PaidHow != "" {
			m.PaidHow = &p.PaidHow
		}
	}
	if r := o.Refund(); r != nil {
		s := r.Status
		if s == stock.RefundShort {
			s = stock.RefundDue
		}
		m.Status, m.Kobo, m.SentAt, m.ByHand, m.Missing = &s, &r.AmountKobo, r.SentAt, r.ByHand, r.Missing
	}
	return m
}

// Refund is what goes back to the buyer of the order's money, however it is
// paid; nil when nothing does.
func (o Order) Refund() *stock.PayRefund {
	switch {
	case o.Pay != nil:
		return o.Pay.Refund
	case o.Later != nil:
		return o.Later.Refund
	}
	return nil
}

// billedAtAccept is whether the order's invoice is raised as it is
// accepted, for all that was agreed: always, for one to be paid now.
func (o Order) billedAtAccept() bool {
	return o.InvoiceAt == InvoiceAtAccepted || o.Pay != nil
}

// NotPaidYet says an order cannot be prepared before it is paid.
func NotPaidYet(o Order) error {
	return fmt.Errorf("%w: %s has not paid for %s yet; prepare it once they do", ErrState, strings.TrimSpace(o.BuyerName), o.Reference)
}
