package matching

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/moneylog"
)

// TakeBackTx records money given back that the business itself sent back:
// by, the settled refund of amount kobo of entry, written in the same
// transaction. What the entry counted towards invoice (nil: nothing) is
// undone, and it counts for that much less, as money the rail took back
// does (reverse), but nobody is told an invoice is open again: whoever
// sends it back closes the invoice with it. (engine/links: a cancelled
// order's money.)
func (m *Matcher) TakeBackTx(ctx context.Context, tx pgx.Tx, tenant, entry, by uuid.UUID, amount int64, invoice *uuid.UUID) error {
	if err := moneylog.LockEntry(ctx, tx, entry); err != nil {
		return err
	}
	now := m.now()
	var undone int
	if invoice != nil {
		rows, err := tx.Query(ctx, `SELECT p.id FROM customer_invoice_payments p
			WHERE p.tenant_id = $1 AND p.entry_id = $2 AND p.invoice_id = $3 AND p.undoes IS NULL AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id)
			ORDER BY p.created_at DESC, p.id`, tenant, entry, *invoice)
		if err != nil {
			return err
		}
		parts, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return err
		}
		for _, p := range parts {
			if _, err := m.Invoices.UndoPayment(ctx, tx, tenant, invoice.String(), p, "system:reversal"); err != nil {
				return err
			}
		}
		undone = len(parts)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO money_reversals (by_entry, tenant_id, entry_id, amount_kobo, checked_at, undone) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT DO NOTHING`, by, tenant, entry, amount, now, undone); err != nil {
		return err
	}
	left, _, err := moneylog.EntryLeft(ctx, tx, entry)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE money_suggestions SET status = 'closed', decided_at = now() WHERE tenant_id = $1 AND entry_id = $2 AND status = 'open'`, tenant, entry); err != nil {
		return err
	}
	if left <= 0 {
		return setState(ctx, tx, tenant, entry, "matched", HeldReversed)
	}
	var whose bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM money_entry_customers WHERE entry_id = $1)`, entry).Scan(&whose); err != nil {
		return err
	}
	if whose { // what is left is their credit, as it was
		return matched(ctx, tx, tenant, entry, now)
	}
	return setState(ctx, tx, tenant, entry, "unmatched", HeldPartlyReversed)
}
