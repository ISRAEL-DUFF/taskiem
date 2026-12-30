package dispatch

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/riders"
)

// A rider's statement and the transfers that may be theirs (ecommerce §8,
// phase E4): what a rider far from the business delivered, collected,
// kept and sent back in a period, and what they owe and hold now.

// Statement is a rider's period in figures.
type Statement struct {
	RiderID uuid.UUID `json:"rider_id"`
	Rider   string    `json:"rider"`
	From    time.Time `json:"from"`
	To      time.Time `json:"to"`
	// KeepsFee: they keep their fee from the cash and send back the rest.
	KeepsFee bool `json:"keeps_fee"`
	// Delivered and Failed are deliveries in the period.
	Delivered int `json:"delivered"`
	Failed    int `json:"failed"`
	// CollectedKobo is cash taken at the door in the period.
	CollectedKobo int64 `json:"collected_kobo"`
	// KeptKobo is fees kept from that cash; FeesDueKobo fees of the
	// period's deliveries still to be paid to them.
	KeptKobo    int64 `json:"kept_kobo"`
	FeesDueKobo int64 `json:"fees_due_kobo"`
	// SentBackKobo is what they sent or handed back in the period;
	// NettedKobo what was taken off their pay instead.
	SentBackKobo int64 `json:"sent_back_kobo"`
	NettedKobo   int64 `json:"netted_kobo"`
	// OwedKobo is what they owe now, over OwedOrders orders, the oldest
	// from OwedSince.
	OwedKobo   int64      `json:"owed_kobo"`
	OwedOrders int        `json:"owed_orders"`
	OwedSince  *time.Time `json:"owed_since"`
	// StockUnits is how much of the business's stock they hold now, and
	// StockValueKobo its value at cost (items with no cost count nothing).
	StockUnits     int64 `json:"stock_units"`
	StockValueKobo int64 `json:"stock_value_kobo"`
}

// StatementTx is a rider's statement for [from, to).
func (d *Dispatch) StatementTx(ctx context.Context, tx pgx.Tx, tenant, rider uuid.UUID, from, to time.Time) (Statement, error) {
	r, err := d.Riders.GetTx(ctx, tx, tenant, rider)
	if err != nil {
		return Statement{}, err
	}
	s := Statement{RiderID: rider, Rider: r.Name, From: from, To: to}
	if err := tx.QueryRow(ctx, `SELECT keeps_fee FROM riders WHERE tenant_id = $1 AND id = $2`, tenant, rider).Scan(&s.KeepsFee); err != nil {
		return Statement{}, err
	}
	if err := tx.QueryRow(ctx, `SELECT
			count(*) FILTER (WHERE x.status = 'delivered' AND x.delivered_at >= $3 AND x.delivered_at < $4),
			count(*) FILTER (WHERE x.status = 'failed' AND x.failed_at >= $3 AND x.failed_at < $4),
			COALESCE(sum(COALESCE(m.amount_kobo, 0) + x.fee_kept_kobo) FILTER (WHERE x.paid_how = 'cash' AND x.status = 'delivered' AND x.delivered_at >= $3 AND x.delivered_at < $4), 0),
			COALESCE(sum(x.fee_kept_kobo) FILTER (WHERE x.status = 'delivered' AND x.delivered_at >= $3 AND x.delivered_at < $4), 0),
			COALESCE(sum(x.fee_kobo - x.fee_kept_kobo - x.fee_part_kobo) FILTER (WHERE x.status = 'delivered' AND x.payout_id IS NULL AND x.delivered_at >= $3 AND x.delivered_at < $4), 0)
		FROM deliveries x LEFT JOIN rider_remittances m ON m.delivery_id = x.id
		WHERE x.tenant_id = $1 AND x.rider_id = $2`, tenant, rider, from, to).Scan(&s.Delivered, &s.Failed, &s.CollectedKobo, &s.KeptKobo, &s.FeesDueKobo); err != nil {
		return Statement{}, err
	}
	if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(p.amount_kobo) FILTER (WHERE p.how IN ('transfer', 'cash')), 0), COALESCE(sum(p.amount_kobo) FILTER (WHERE p.how = 'netted'), 0)
		FROM rider_remittance_parts p JOIN rider_remittances m ON m.id = p.remittance_id
		WHERE p.tenant_id = $1 AND m.rider_id = $2 AND p.created_at >= $3 AND p.created_at < $4`, tenant, rider, from, to).Scan(&s.SentBackKobo, &s.NettedKobo); err != nil {
		return Statement{}, err
	}
	if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(amount_kobo - paid_kobo), 0), count(*), min(created_at) FROM rider_remittances
		WHERE tenant_id = $1 AND rider_id = $2 AND settled_at IS NULL`, tenant, rider).Scan(&s.OwedKobo, &s.OwedOrders, &s.OwedSince); err != nil {
		return Statement{}, err
	}
	if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(h.count), 0), COALESCE(sum(h.count * COALESCE(i.cost_kobo, 0)), 0) FROM rider_stock h
		JOIN stock_items i ON i.tenant_id = h.tenant_id AND i.id = h.stock_item_id WHERE h.tenant_id = $1 AND h.rider_id = $2`, tenant, rider).Scan(&s.StockUnits, &s.StockValueKobo); err != nil {
		return Statement{}, err
	}
	return s, nil
}

// SetKeepsFeeTx says whether a rider keeps their fee from the cash they
// take. It changes deliveries from now on, not what they owe already.
func (d *Dispatch) SetKeepsFeeTx(ctx context.Context, tx pgx.Tx, tenant, rider uuid.UUID, keeps bool, actor string) error {
	tag, err := tx.Exec(ctx, `UPDATE riders SET keeps_fee = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2 AND retired_at IS NULL`, tenant, rider, keeps)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return riders.ErrNoRider
	}
	return audit(ctx, tx, tenant, "dispatch.keeps_fee", rider.String(), map[string]any{"by": actor, "keeps_fee": keeps})
}

// Transfer is money in the business's money log that may be a rider's
// one transfer for the orders they owe.
type Transfer struct {
	EntryID     uuid.UUID `json:"entry_id"`
	AmountKobo  int64     `json:"amount_kobo"`
	LeftKobo    int64     `json:"left_kobo"`
	Description string    `json:"description"`
	At          time.Time `json:"at"`
	// Exact: what is left of it is just what the rider owes.
	Exact bool `json:"exact"`
}

// TransfersForTx offers the money that came in during the last fortnight,
// by transfer, not yet counted for anything, and no more than a rider
// owes: the transfer for just what they owe first, then the newest. A
// manager says which is the rider's; nothing is counted here.
func (d *Dispatch) TransfersForTx(ctx context.Context, tx pgx.Tx, tenant, rider uuid.UUID) ([]Transfer, error) {
	var owed int64
	if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(amount_kobo - paid_kobo), 0) FROM rider_remittances WHERE tenant_id = $1 AND rider_id = $2 AND settled_at IS NULL`, tenant, rider).Scan(&owed); err != nil || owed == 0 {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT e.id, COALESCE(e.amount_kobo, 0), taskiem_money_entry_left(e.id), COALESCE(e.description, ''), e.recorded_at FROM money_entries e
		WHERE e.tenant_id = $1 AND e.direction = 'in' AND e.kind <> 'cash' AND e.status = 'settled' AND e.recorded_at > now() - interval '14 days'
		  AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments p WHERE p.entry_id = e.id AND p.undoes IS NULL)
		  AND NOT EXISTS (SELECT 1 FROM storefront_order_payments p WHERE p.entry_id = e.id AND p.undoes IS NULL)
		ORDER BY e.recorded_at DESC LIMIT 200`, tenant)
	if err != nil {
		return nil, err
	}
	all, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Transfer, error) {
		var t Transfer
		var left *int64
		if err := r.Scan(&t.EntryID, &t.AmountKobo, &left, &t.Description, &t.At); err != nil {
			return t, err
		}
		if left != nil {
			t.LeftKobo = *left
		}
		return t, nil
	})
	if err != nil {
		return nil, err
	}
	var exact, rest []Transfer
	for _, t := range all {
		switch {
		case t.LeftKobo <= 0 || t.LeftKobo > owed:
		case t.LeftKobo == owed:
			t.Exact = true
			exact = append(exact, t)
		default:
			rest = append(rest, t)
		}
	}
	out := append(exact, rest...)
	if len(out) > 5 {
		out = out[:5]
	}
	return out, nil
}

// RemitEntryTx counts what is left of a money log entry (a rider's one
// transfer) against what they owe, oldest order first: all of it, which
// must be no more than they owe.
func (d *Dispatch) RemitEntryTx(ctx context.Context, tx pgx.Tx, tenant, rider, entry uuid.UUID, by string) (left int64, counted int64, err error) {
	if _, err := tx.Exec(ctx, moneylog.EntryLockSQL, entry); err != nil {
		return 0, 0, err
	}
	var direction, kind string
	if err := tx.QueryRow(ctx, `SELECT direction, kind FROM money_entries WHERE tenant_id = $1 AND id = $2`, tenant, entry).Scan(&direction, &kind); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, 0, fmt.Errorf("%w: that is not money in your records", ErrInvalid)
		}
		return 0, 0, err
	}
	if direction != "in" {
		return 0, 0, fmt.Errorf("%w: that is not money that came in", ErrInvalid)
	}
	amount, ok, err := moneylog.EntryLeft(ctx, tx, entry)
	if err != nil {
		return 0, 0, err
	}
	if !ok || amount <= 0 {
		return 0, 0, fmt.Errorf("%w: that money is counted for something else already", ErrInvalid)
	}
	how := "transfer"
	if kind == "cash" {
		how = "cash"
	}
	left, err = d.remitTx(ctx, tx, tenant, rider, amount, how, &entry, nil, by)
	return left, amount, err
}
