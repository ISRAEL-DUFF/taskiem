package dispatch

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Riders paid from Payments (a list with "Add riders", or on their own)
// for deliveries: the payment is a payout too. It takes the deliveries it
// pays for as it is confirmed, so Pay riders never pays them again, and
// ends as the payment does: paid, its deliveries are paid; failed,
// cancelled or sent back, they are due again.

// lockPayoutsTx makes one change to a business's payouts at a time.
func lockPayoutsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('rider_payouts:' || $1::text, 0))`, tenant)
	return err
}

// PaidSincePaymentTx is whether the rider was paid for deliveries (or is
// being paid) after a payment to them was prepared: what it was to pay may
// be paid already.
func (d *Dispatch) PaidSincePaymentTx(ctx context.Context, tx pgx.Tx, tenant, rider, payment uuid.UUID) (bool, error) {
	if err := d.SyncPaymentsTx(ctx, tx, tenant); err != nil {
		return false, err
	}
	var yes bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM rider_payouts p JOIN payments x ON x.id = $3
		WHERE p.tenant_id = $1 AND p.rider_id = $2 AND p.status IN ('pending', 'paid') AND p.net_kobo > 0
		  AND p.payment_id IS DISTINCT FROM $3 AND p.created_at > x.created_at)`, tenant, rider, payment).Scan(&yes)
	return yes, err
}

// TakeForPaymentTx binds a payment to a rider, just confirmed, to the
// deliveries it pays for, oldest first: all of them when it is what they
// are due, else as far as the money goes, the last one in part. The cash
// they owe is netted as any payout nets it. With nothing due it takes
// nothing: the payment is extra.
func (d *Dispatch) TakeForPaymentTx(ctx context.Context, tx pgx.Tx, tenant, rider, payment uuid.UUID, amount int64) error {
	if err := d.SyncPaymentsTx(ctx, tx, tenant); err != nil {
		return err
	}
	if err := lockPayoutsTx(ctx, tx, tenant); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT id, fee_kobo - fee_kept_kobo - fee_part_kobo FROM deliveries
		WHERE tenant_id = $1 AND rider_id = $2 AND status = 'delivered' AND payout_id IS NULL ORDER BY delivered_at, id FOR UPDATE`, tenant, rider)
	if err != nil {
		return err
	}
	type due struct {
		ID  uuid.UUID
		Fee int64
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[due])
	if err != nil {
		return err
	}
	var fees, owed int64
	for _, x := range list {
		fees += x.Fee
	}
	if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(amount_kobo - paid_kobo), 0) FROM rider_remittances WHERE tenant_id = $1 AND rider_id = $2 AND settled_at IS NULL`,
		tenant, rider).Scan(&owed); err != nil {
		return err
	}
	owed = min(owed, fees)
	net := min(amount, fees-owed)
	if net <= 0 {
		return nil
	}
	left := net + owed
	var whole []uuid.UUID
	var part *uuid.UUID
	var partKobo int64
	for _, x := range list {
		if x.Fee > left {
			if left > 0 {
				id := x.ID
				part, partKobo = &id, left
			}
			break
		}
		whole = append(whole, x.ID)
		left -= x.Fee
	}
	id := uuid.Must(uuid.NewV7())
	if _, err := tx.Exec(ctx, `INSERT INTO rider_payouts (id, tenant_id, batch_id, rider_id, deliveries, fees_kobo, owed_kobo, net_kobo, status, payment_id, part_delivery_id, part_kobo)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending', $9, $10, $11)`,
		id, tenant, uuid.Must(uuid.NewV7()), rider, len(whole), net+owed, owed, net, payment, part, partKobo); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE deliveries SET payout_id = $3 WHERE tenant_id = $1 AND id = ANY ($2)`, tenant, whole, id); err != nil {
		return err
	}
	if part != nil {
		if _, err := tx.Exec(ctx, `UPDATE deliveries SET fee_part_kobo = fee_part_kobo + $3 WHERE tenant_id = $1 AND id = $2`, tenant, *part, partKobo); err != nil {
			return err
		}
	}
	return audit(ctx, tx, tenant, "dispatch.payout_from_payment", id.String(), map[string]any{"payment": payment, "deliveries": len(whole), "part_kobo": partKobo, "net_kobo": net, "owed_kobo": owed})
}

// SyncPaymentsTx ends the payouts that follow a payment as their payments
// stand now: paid, or let go (not confirmed after all, refused, failed, or
// sent back by the bank after it was paid). Anything that shows or pays
// what riders are due calls it first, so it holds however a payment ended.
func (d *Dispatch) SyncPaymentsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) error {
	const behind = `FROM rider_payouts p JOIN payments x ON x.id = p.payment_id WHERE p.tenant_id = $1
		AND (p.status = 'pending' AND x.status NOT IN ('sending', 'waiting_ok', 'unknown') OR p.status = 'paid' AND x.status <> 'paid')`
	var any bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 `+behind+`)`, tenant).Scan(&any); err != nil || !any {
		return err
	}
	if err := lockPayoutsTx(ctx, tx, tenant); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT p.id, p.rider_id, p.owed_kobo, p.status, x.status `+behind+` ORDER BY p.created_at FOR UPDATE OF p`, tenant)
	if err != nil {
		return err
	}
	type open struct {
		ID, Rider    uuid.UUID
		Owed         int64
		Was, Payment string
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[open])
	if err != nil {
		return err
	}
	for _, p := range list {
		if p.Payment == "paid" {
			if _, err := tx.Exec(ctx, `UPDATE rider_payouts SET status = 'paid', settled_at = now() WHERE id = $1`, p.ID); err != nil {
				return err
			}
			if err := d.settlePayoutTx(ctx, tx, tenant, p.ID, p.Rider, p.Owed); err != nil {
				return err
			}
			continue
		}
		status := "failed"
		if p.Payment == "prepared" || p.Payment == "cancelled" || p.Payment == "rejected" {
			status = "cancelled"
		}
		if err := d.releasePayoutTx(ctx, tx, tenant, p.ID, status); err != nil {
			return err
		}
	}
	return nil
}

// releasePayoutTx ends a payout that did not pay, or whose money came
// back: its deliveries, and the part of one it paid, are due again, less
// the rider's own cash that had already gone towards them.
func (d *Dispatch) releasePayoutTx(ctx context.Context, tx pgx.Tx, tenant, payout uuid.UUID, status string) error {
	var part *uuid.UUID
	var partKobo, netted int64
	if err := tx.QueryRow(ctx, `UPDATE rider_payouts SET status = $3, settled_at = now() WHERE tenant_id = $1 AND id = $2 RETURNING part_delivery_id, part_kobo,
		(SELECT COALESCE(sum(amount_kobo), 0) FROM rider_remittance_parts WHERE payout_id = $2 AND how = 'netted')`, tenant, payout, status).Scan(&part, &partKobo, &netted); err != nil {
		return err
	}
	if part != nil {
		if _, err := tx.Exec(ctx, `UPDATE deliveries SET fee_part_kobo = GREATEST(fee_part_kobo - $3, 0) WHERE tenant_id = $1 AND id = $2`, tenant, *part, partKobo); err != nil {
			return err
		}
	}
	rows, err := tx.Query(ctx, `SELECT id, fee_kobo - fee_kept_kobo - fee_part_kobo FROM deliveries WHERE tenant_id = $1 AND (payout_id = $2 OR id = $3)
		ORDER BY delivered_at, id FOR UPDATE`, tenant, payout, part)
	if err != nil {
		return err
	}
	type due struct {
		ID  uuid.UUID
		Fee int64
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[due])
	if err != nil {
		return err
	}
	for _, x := range list {
		if netted <= 0 {
			break
		}
		n := min(netted, x.Fee)
		if _, err := tx.Exec(ctx, `UPDATE deliveries SET fee_part_kobo = fee_part_kobo + $2 WHERE id = $1`, x.ID, n); err != nil {
			return err
		}
		netted -= n
	}
	if _, err := tx.Exec(ctx, `UPDATE deliveries SET payout_id = NULL WHERE tenant_id = $1 AND payout_id = $2`, tenant, payout); err != nil {
		return err
	}
	return audit(ctx, tx, tenant, "dispatch.payout_let_go", payout.String(), map[string]any{"status": status})
}

// paymentHoldsPayoutTx refuses "not paid" for a payout that follows a
// payment which may yet pay: the payment ends it.
func paymentHoldsPayoutTx(ctx context.Context, tx pgx.Tx, payment uuid.UUID) error {
	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM payments WHERE id = $1`, payment).Scan(&status); err != nil {
		return err
	}
	if status != "unknown" {
		return fmt.Errorf("%w: this was paid from Payments and may yet go through; look at it under Payments", ErrMove)
	}
	return nil
}
