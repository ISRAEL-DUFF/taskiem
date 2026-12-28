package storefront

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// A linked business's order it chose to pay now (docs/spec/business-links.md,
// "Paying for an order now"): accepted, it waits for its payment
// (awaiting_payment) until link_orders.pay_by, is paid through its invoice
// (links.PayNow...), and only then is prepared (paid). Its own paid_at and
// expires_at stay empty: they are of orders paid through a storefront.

// PayNowFor is how long an accepted order to be paid now waits for its
// payment before it is cancelled by itself.
const PayNowFor = 24 * time.Hour

// Whether a linked order is to be paid now, and is paid, in the queue's
// filters.
const (
	tradePayNowSQL = `EXISTS (SELECT 1 FROM link_orders lp WHERE lp.order_id = storefront_orders.id AND lp.pay = 'now')`
	tradePaidSQL   = `EXISTS (SELECT 1 FROM link_orders lp WHERE lp.order_id = storefront_orders.id AND lp.paid_at IS NOT NULL)`
)

// tradePaySQL is where the payment of a linked order to be paid now stands
// (Order.TradePay), "" for any other order. Money back for what did not
// come leaves the order paid: its own page says it.
const tradePaySQL = `CASE WHEN storefront_orders.kind = 'trade' THEN COALESCE((SELECT CASE
	  WHEN EXISTS (SELECT 1 FROM link_refunds r WHERE r.order_id = lp.order_id AND r.reason <> 'missing' AND r.status = 'by_hand') THEN 'refund_by_hand'
	  WHEN EXISTS (SELECT 1 FROM link_refunds r WHERE r.order_id = lp.order_id AND r.reason <> 'missing' AND r.status = 'short') THEN 'refund_short'
	  WHEN EXISTS (SELECT 1 FROM link_refunds r WHERE r.order_id = lp.order_id AND r.reason <> 'missing' AND r.status = 'due') THEN 'refund_due'
	  WHEN EXISTS (SELECT 1 FROM link_refunds r WHERE r.order_id = lp.order_id AND r.reason <> 'missing' AND r.status = 'sent') THEN 'refunded'
	  WHEN lp.paid_at IS NOT NULL THEN 'paid' ELSE 'to_pay' END
	FROM link_orders lp WHERE lp.order_id = storefront_orders.id AND lp.pay = 'now'), '') ELSE '' END`

// AcceptTradeTx is the status an accepted order of a linked business
// takes, by whichever path accepts it, in the seller's scope:
// awaiting_payment with a day to pay it when the buyer chose to pay now,
// its end put on the worker's list, else accepted.
func AcceptTradeTx(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID) (string, error) {
	tag, err := tx.Exec(ctx, `UPDATE link_orders SET pay_by = now() + $2 * interval '1 second', updated_at = now()
		WHERE order_id = $1 AND pay = 'now' AND paid_at IS NULL`, order, int64(PayNowFor/time.Second))
	if err != nil {
		return "", err
	}
	if tag.RowsAffected() == 0 {
		return "accepted", nil
	}
	_, err = tx.Exec(ctx, `INSERT INTO link_orders_due (tenant_id, kind, object_id, due_at)
		SELECT $1, 'unpaid', order_id, pay_by FROM link_orders WHERE order_id = $2
		ON CONFLICT (tenant_id, kind, object_id) DO UPDATE SET due_at = EXCLUDED.due_at, tries = 0`, tenant, order)
	return "awaiting_payment", err
}

// TradeRefundsTx puts down what goes back to the buyer of a linked order
// being called off that it chose to pay now: every payment counted towards
// its invoice, each on the worker's list (link_refunds). It reports
// whether there is any; the order is then refund_due until all of it went.
func TradeRefundsTx(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID) (bool, error) {
	if _, err := tx.Exec(ctx, `DELETE FROM link_orders_due WHERE tenant_id = $1 AND kind = 'unpaid' AND object_id = $2`, tenant, order); err != nil {
		return false, err
	}
	rows, err := tx.Query(ctx, `INSERT INTO link_refunds (id, tenant_id, order_id, link_id, buyer_tenant, entry_id, reason, amount_kobo, status)
		SELECT gen_random_uuid(), o.tenant_id, o.order_id, o.link_id, o.buyer_tenant, p.entry_id, 'cancelled', sum(p.amount_kobo),
			CASE WHEN p.entry_id IS NULL THEN 'by_hand' ELSE 'due' END
		FROM link_orders o JOIN customer_invoice_payments p ON p.invoice_id = o.invoice_id
		WHERE o.tenant_id = $1 AND o.order_id = $2 AND o.pay = 'now' AND p.undoes IS NULL
		  AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id)
		GROUP BY o.tenant_id, o.order_id, o.link_id, o.buyer_tenant, p.entry_id
		ON CONFLICT (order_id, entry_id) WHERE reason <> 'missing' DO NOTHING RETURNING id`, tenant, order)
	if err != nil {
		return false, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil || len(ids) == 0 {
		return false, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO link_orders_due (tenant_id, kind, object_id) SELECT $1, 'refund', x FROM unnest($2::uuid[]) x
		ON CONFLICT (tenant_id, kind, object_id) DO NOTHING`, tenant, ids)
	return true, err
}

// tradeRefundedTx says the seller sent a cancelled linked order's money
// back itself (MarkRefunded), what of it had not gone by itself. Refused
// while one goes by itself, asked for yet or not: it would go twice.
func (o *Orders) tradeRefundedTx(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID, actor string) error {
	var going bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM link_refunds WHERE order_id = $1 AND status = 'due')`, order).Scan(&going); err != nil {
		return err
	}
	if going {
		return fmt.Errorf("%w: the money is on its way back from your wallet already", ErrDecision)
	}
	if o.HandRefunded != nil {
		// (Of money for what did not come, only what does not go from the
		// seller's wallet by itself.)
		return o.HandRefunded(ctx, tx, tenant, order, actor)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM link_orders_due d USING link_refunds r WHERE d.tenant_id = $1 AND d.kind = 'refund' AND d.object_id = r.id
		AND r.order_id = $2 AND r.status IN ('short', 'by_hand')`, tenant, order); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE link_refunds SET status = 'sent', short_kobo = NULL, sent_at = now(), updated_at = now()
		WHERE order_id = $1 AND status IN ('short', 'by_hand')`, order)
	return err
}

// missingWaitsTx is whether money for what did not come of a linked order
// waits for the seller to send it back.
func missingWaitsTx(ctx context.Context, tx pgx.Tx, ord Order) (bool, error) {
	waits := false
	if ord.Kind != "trade" {
		return false, nil
	}
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM link_refunds WHERE order_id = $1 AND reason = 'missing' AND status IN ('short', 'by_hand'))`, ord.ID).Scan(&waits)
	return waits, err
}
