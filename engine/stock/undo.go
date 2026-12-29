package stock

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/spend"
)

// Undo (docs/spec/voice.md §7): something recorded by mistake is put back
// with records of its own, never by changing what was recorded. A
// movement is undone by a counter movement (an adjustment by the change it
// made); a sale is marked undone, its movements countered and its takings
// reversed in the money log.

// ErrNotUndoable refuses an undo, in plain words.
var ErrNotUndoable = errors.New("stock: cannot be undone")

// undoKey is the key of the counter movement that undoes movement id.
func undoKey(id uuid.UUID) string { return "undo:" + id.String() }

// MovementUndoneTx reports whether a movement has been undone.
func MovementUndoneTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (bool, error) {
	var done bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM stock_movements WHERE tenant_id = $1 AND key = $2)`, tenant, undoKey(id)).Scan(&done)
	return done, err
}

// UndoMovementTx undoes a movement by an adjustment of the change it made
// to its stock item's count. A movement that changed nothing needs none.
func UndoMovementTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, actor, note string) error {
	m, err := GetTx(ctx, tx, tenant, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: that stock change is not there", ErrNotUndoable)
	}
	if err != nil {
		return err
	}
	if done, err := MovementUndoneTx(ctx, tx, tenant, id); err != nil || done {
		if done {
			return fmt.Errorf("%w: it was undone already", ErrNotUndoable)
		}
		return err
	}
	if m.Change == nil || *m.Change == 0 {
		return nil
	}
	d := -*m.Change
	if d > MaxDelta || d < -MaxDelta {
		return fmt.Errorf("%w: the change is too large to put back at once", ErrNotUndoable)
	}
	_, err = RecordTx(ctx, tx, tenant, Move{ItemID: m.ItemID, Item: m.Item, Reason: Adjustment, Delta: &d, Note: cut(note, 200),
		Reference: m.Reference, Actor: actor, Key: undoKey(id)})
	return err
}

// UndoSaleTx undoes a sale whose money has not been matched to it: it is
// marked undone, its stock goes back, and its takings (a cash sale's) are
// reversed. A sale on credit's debt is the caller's to void, in the same
// transaction: the sale answered names it (InvoiceID).
func UndoSaleTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, actor string, log *moneylog.Log) (CounterSale, error) {
	x, err := scanSale(tx.QueryRow(ctx, `SELECT `+saleCols+` FROM stock_sales WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return x, fmt.Errorf("%w: that sale is not there", ErrNotUndoable)
	}
	if err != nil {
		return x, err
	}
	var undone bool
	if err := tx.QueryRow(ctx, `SELECT undone_at IS NOT NULL FROM stock_sales WHERE tenant_id = $1 AND id = $2`, tenant, id).Scan(&undone); err != nil {
		return x, err
	}
	switch {
	case undone:
		return x, fmt.Errorf("%w: it was undone already", ErrNotUndoable)
	case x.Status == "matched":
		return x, fmt.Errorf("%w: its money has come in and counts for it", ErrNotUndoable)
	}
	if _, err := tx.Exec(ctx, `UPDATE stock_sales SET undone_at = now(), undone_by = $3 WHERE tenant_id = $1 AND id = $2`, tenant, id, cut(actor, 200)); err != nil {
		return x, err
	}
	rows, err := tx.Query(ctx, `SELECT id FROM stock_movements WHERE tenant_id = $1 AND key LIKE $2 ORDER BY created_at, id`, tenant, "sale:"+id.String()+":%")
	if err != nil {
		return x, err
	}
	moves, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return x, err
	}
	for _, m := range moves {
		if err := UndoMovementTx(ctx, tx, tenant, m, actor, "Sale "+x.Reference+" undone"); err != nil {
			return x, err
		}
	}
	if x.Status == "recorded" && x.EntryID != nil && log != nil {
		if _, err := log.UndoEnteredTx(ctx, tx, tenant, *x.EntryID, actor, true); err != nil {
			return x, err
		}
	}
	return x, nil
}

// UndoPaymentTx takes a payment of a supplier's order out, recorded by
// mistake: every part of it (one expense per label on the order) is
// reversed in the money log, and the order owes it again. entry is any of
// its expenses. ErrNoPurchase when the money paid no order.
func UndoPaymentTx(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID, actor string, log *moneylog.Log) (Purchase, int64, error) {
	order, parts, kobo, err := spend.PaymentOfTx(ctx, tx, tenant, entry)
	if err != nil {
		return Purchase{}, 0, err
	}
	if len(parts) == 0 {
		return Purchase{}, 0, ErrNoPurchase
	}
	x, err := PurchaseTx(ctx, tx, tenant, order, true)
	if err != nil {
		return x, 0, err
	}
	for _, p := range parts {
		if err := log.TakeOutTx(ctx, tx, tenant, p, actor); err != nil {
			return x, 0, err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE purchase_orders SET paid_kobo = GREATEST(paid_kobo - $3, 0), updated_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, order, kobo); err != nil {
		return x, 0, err
	}
	if err := stockAudit(ctx, tx, tenant, "purchase.payment_undone", x.Reference, map[string]any{"purchase_id": order, "amount_kobo": kobo, "by": actor}); err != nil {
		return x, 0, err
	}
	x, err = PurchaseTx(ctx, tx, tenant, order, false)
	return x, kobo, err
}

// PaymentOfTx is the supplier's order an expense paid, and all that
// payment came to; ErrNoPurchase when it paid none.
func PaymentOfTx(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID) (Purchase, int64, error) {
	order, parts, kobo, err := spend.PaymentOfTx(ctx, tx, tenant, entry)
	if err != nil {
		return Purchase{}, 0, err
	}
	if len(parts) == 0 {
		return Purchase{}, 0, ErrNoPurchase
	}
	x, err := PurchaseTx(ctx, tx, tenant, order, false)
	return x, kobo, err
}

// UnmatchSaleTx takes a sale's money back from it, in tx: the sale waits for
// its money again, the money goes back to be matched, and it is not taken
// for this sale by itself again. Only money matched to the sale: a cash
// sale's takings are the sale itself (UndoSaleTx). It answers the sale as
// it is now, and the money it had.
func UnmatchSaleTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, actor string) (CounterSale, uuid.UUID, error) {
	x, err := scanSale(tx.QueryRow(ctx, `SELECT `+saleCols+` FROM stock_sales WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return x, uuid.Nil, ErrNoSale
	}
	if err != nil {
		return x, uuid.Nil, err
	}
	if x.Status != "matched" || x.EntryID == nil {
		return x, uuid.Nil, fmt.Errorf("%w: no money is matched to that sale", ErrNotUndoable)
	}
	entry := *x.EntryID
	var matched *time.Time
	if err := tx.QueryRow(ctx, `SELECT matched_at FROM stock_sales WHERE tenant_id = $1 AND id = $2`, tenant, id).Scan(&matched); err != nil {
		return x, uuid.Nil, err
	}
	if err := moneylog.LockEntry(ctx, tx, entry); err != nil {
		return x, uuid.Nil, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO stock_sale_refusals (tenant_id, sale_id, entry_id, by) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`, tenant, id, entry, cut(actor, 200)); err != nil {
		return x, uuid.Nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE stock_sales SET status = 'waiting', entry_id = NULL, matched_how = NULL, matched_at = NULL WHERE tenant_id = $1 AND id = $2`, tenant, id); err != nil {
		return x, uuid.Nil, err
	}
	if err := invoicing.ReopenEntry(ctx, tx, tenant, entry); err != nil {
		return x, uuid.Nil, err
	}
	// A sale recorded by saying what this money was for (its row and its
	// match written together) has no money of its own to wait for: it goes
	// with the match, and its stock comes back, so that saying again what
	// was sold does not take the stock twice. Not once a count has it.
	var ofIt bool
	if err := tx.QueryRow(ctx, `SELECT $3::timestamptz = created_at FROM stock_sales WHERE tenant_id = $1 AND id = $2`, tenant, id, matched).Scan(&ofIt); err != nil {
		return x, uuid.Nil, err
	}
	if ofIt {
		item, err := CountedSinceTx(ctx, tx, tenant, id)
		if err != nil {
			return x, uuid.Nil, err
		}
		if item == "" {
			if _, err := UndoSaleTx(ctx, tx, tenant, id, actor, nil); err != nil {
				return x, uuid.Nil, err
			}
		}
	}
	x, err = GetSaleTx(ctx, tx, tenant, id)
	return x, entry, err
}

// SaleUndoneTx reports whether a sale has been undone, and whether it may
// still be (not undone, its money not matched).
func SaleUndoneTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (undone, canUndo bool, err error) {
	var status string
	err = tx.QueryRow(ctx, `SELECT undone_at IS NOT NULL, status FROM stock_sales WHERE tenant_id = $1 AND id = $2`, tenant, id).Scan(&undone, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, false, nil
	}
	return undone, err == nil && !undone && status != "matched", err
}

// CountedSinceTx names the first of the things a sale or a movement moved
// that was counted after it: what was counted is what there is, so putting
// the change back would make the count wrong. "" for none. A count undone
// since is no count.
func CountedSinceTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (string, error) {
	var item string
	err := tx.QueryRow(ctx, `SELECT m.item FROM stock_movements m
		WHERE m.tenant_id = $1 AND (m.id = $2 OR m.key LIKE $3) AND coalesce(m.change, 0) <> 0 AND (
		  EXISTS (SELECT 1 FROM stock_movements c WHERE c.tenant_id = $1 AND c.stock_item_id = m.stock_item_id AND c.reason = 'count' AND c.created_at > m.created_at
		    AND NOT EXISTS (SELECT 1 FROM stock_movements u WHERE u.tenant_id = $1 AND u.key = 'undo:' || c.id::text))
		  OR EXISTS (SELECT 1 FROM stock_counts n WHERE n.tenant_id = $1 AND n.counted_at > m.created_at
		    AND EXISTS (SELECT 1 FROM jsonb_array_elements(n.lines) l WHERE l->>'item_id' = m.stock_item_id::text OR lower(l->>'item') = lower(m.item))
		    AND NOT EXISTS (SELECT 1 FROM stock_movements c JOIN stock_movements u ON u.tenant_id = $1 AND u.key = 'undo:' || c.id::text
		      WHERE c.tenant_id = $1 AND c.stock_item_id = m.stock_item_id AND c.reason = 'count' AND c.reference = n.reference)))
		ORDER BY m.created_at, m.id LIMIT 1`, tenant, id, "sale:"+id.String()+":%").Scan(&item)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return item, err
}
