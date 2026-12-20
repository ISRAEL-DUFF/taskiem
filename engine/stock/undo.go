package stock

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/moneylog"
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
