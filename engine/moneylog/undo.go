package moneylog

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ErrNotUndoable refuses an undo, in plain words.
var ErrNotUndoable = errors.New("moneylog: cannot be undone")

// UndoEnteredTx undoes money a person entered (cash, money spent, takings,
// a payment received by hand): the entry stays, and a later entry naming
// it says reversed, so its movement counts for nothing in any figure
// (each movement's latest entry is the one read). An entry that already
// counts for something (an invoice, an order, a sale) is refused unless
// counted says the caller undoes what it counts for in the same
// transaction. Undoing it twice is refused.
func (l *Log) UndoEnteredTx(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID, by string, counted bool) (uuid.UUID, error) {
	if err := LockEntry(ctx, tx, entry); err != nil {
		return uuid.Nil, err
	}
	var e Entry
	var occurred *time.Time
	var desc, category *string
	err := tx.QueryRow(ctx, `SELECT direction, kind, amount_kobo, currency, status, channel, reference, source, occurred_at, description, category
		FROM money_entries WHERE tenant_id = $1 AND id = $2 AND corrects IS NULL`, tenant, entry).
		Scan(&e.Direction, &e.Kind, &e.AmountKobo, &e.Currency, &e.Status, &e.Channel, &e.Reference, &e.Source, &occurred, &desc, &category)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, fmt.Errorf("%w: that money is not in the log", ErrNotUndoable)
	}
	if err != nil {
		return uuid.Nil, err
	}
	if e.Source != "entered" {
		return uuid.Nil, fmt.Errorf("%w: only money entered by hand is undone; money the bank reported stays", ErrNotUndoable)
	}
	var later bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM money_entries WHERE tenant_id = $1 AND corrects = $2)`, tenant, entry).Scan(&later); err != nil {
		return uuid.Nil, err
	}
	if later {
		return uuid.Nil, fmt.Errorf("%w: it was changed after; it is no longer as entered", ErrNotUndoable)
	}
	if !counted {
		var n int64
		if err := tx.QueryRow(ctx, `SELECT taskiem_money_entry_counted($1)`, entry).Scan(&n); err != nil {
			return uuid.Nil, err
		}
		var customer bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM money_entry_customers WHERE entry_id = $1)`, entry).Scan(&customer); err != nil {
			return uuid.Nil, err
		}
		if n > 0 || customer {
			return uuid.Nil, fmt.Errorf("%w: that money already counts for an invoice, an order or a sale", ErrNotUndoable)
		}
	}
	back := Entry{Direction: e.Direction, Kind: e.Kind, AmountKobo: e.AmountKobo, Currency: e.Currency, Status: "reversed", Channel: e.Channel,
		Reference: e.Reference, Source: "entered", OccurredAt: occurred, Note: "Undone", EnteredBy: by, Corrects: &entry}
	if desc != nil {
		back.Description = *desc
	}
	if category != nil {
		back.Category = *category
	}
	id, fresh, err := l.RecordTx(ctx, tx, tenant, back)
	if err == nil && !fresh {
		return uuid.Nil, fmt.Errorf("%w: it was undone already", ErrNotUndoable)
	}
	return id, err
}

// EnteredUndone reports whether an entry entered by hand has been undone
// (or otherwise changed after).
func EnteredUndone(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID) (bool, error) {
	var later bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM money_entries WHERE tenant_id = $1 AND corrects = $2)`, tenant, entry).Scan(&later)
	return later, err
}
