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
// a payment received by hand) or a line of a statement they uploaded: the entry stays, and a later entry naming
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
	var key string
	err := tx.QueryRow(ctx, `SELECT direction, kind, amount_kobo, currency, status, channel, reference, source, occurred_at, description, category, entry_key
		FROM money_entries WHERE tenant_id = $1 AND id = $2 AND corrects IS NULL`, tenant, entry).
		Scan(&e.Direction, &e.Kind, &e.AmountKobo, &e.Currency, &e.Status, &e.Channel, &e.Reference, &e.Source, &occurred, &desc, &category, &key)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, fmt.Errorf("%w: that money is not in the log", ErrNotUndoable)
	}
	if err != nil {
		return uuid.Nil, err
	}
	if e.Source != "entered" && (e.Source != "upload" || e.Kind != "statement") {
		return uuid.Nil, fmt.Errorf("%w: only money a person entered is undone; money the bank reported stays", ErrNotUndoable)
	}
	var later bool
	if err := tx.QueryRow(ctx, `SELECT NOT `+asEntered+` FROM money_entries e WHERE e.tenant_id = $1 AND e.id = $2`, tenant, entry).Scan(&later); err != nil {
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
	if e.Kind == "statement" {
		back.key = key + "|reversed"
	}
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

// removableSQL is whether money (e) is one a person added on its own and
// may take out again (RemoveTx): cash or an expense written down
// (EnterTx), a payment posted at a school's desk whose fees part was undone
// (schools.PostPayment), or a line of a statement they uploaded, not
// changed since and counting for nothing but what someone said it was. What
// a sale, an order, a delivery or a supplier's order wrote is undone there.
const removableSQL = `e.corrects IS NULL AND (e.source = 'entered' AND e.kind IN ('cash', 'expense') AND starts_with(e.reference, 'entered:')
		OR e.source = 'entered' AND e.kind IN ('cash', 'statement', 'pos_sale') AND starts_with(e.reference, 'posting:') OR e.source = 'upload' AND e.kind = 'statement')
	AND ` + asEntered + `
	AND NOT EXISTS (SELECT 1 FROM money_entry_customers c WHERE c.entry_id = e.id)
	AND NOT EXISTS (SELECT 1 FROM money_entry_reasons r WHERE r.entry_id = e.id AND r.sent_back_at IS NOT NULL)
	AND taskiem_money_entry_counted(e.id) = COALESCE((SELECT sum(r.amount_kobo) FROM money_entry_reasons r WHERE r.entry_id = e.id AND r.undoes IS NULL
		AND NOT EXISTS (SELECT 1 FROM money_entry_reasons u WHERE u.undoes = r.id)), 0)`

// Removable reports whether RemoveTx takes the entry out.
func Removable(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID) (ok bool, err error) {
	err = tx.QueryRow(ctx, `SELECT COALESCE((SELECT `+removableSQL+` FROM money_entries e WHERE e.tenant_id = $1 AND e.id = $2), false)`, tenant, entry).Scan(&ok)
	return ok, err
}

// RemoveTx takes out money a person added by mistake (a slip in the
// amount, the wrong file): it stays in the log as reversed, in no figure,
// and waits to be matched no more. unsay undoes first what someone said
// the money was (matching.UndoExplanationsTx). Refused (ErrNotUndoable)
// for money that is not a person's own, or counts for something.
func (l *Log) RemoveTx(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID, by string, unsay func(entry uuid.UUID) error) error {
	if err := LockEntry(ctx, tx, entry); err != nil {
		return err
	}
	ok, err := Removable(ctx, tx, tenant, entry)
	if err != nil {
		return err
	}
	if !ok {
		return l.whyNotRemovable(ctx, tx, tenant, entry)
	}
	if err := unsay(entry); err != nil {
		return err
	}
	return l.takeOut(ctx, tx, tenant, entry, by, false)
}

// TakeOutTx takes out money written down with something else (a payment of
// a supplier's order) that the caller undoes in the same transaction.
func (l *Log) TakeOutTx(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID, by string) error {
	return l.takeOut(ctx, tx, tenant, entry, by, true)
}

func (l *Log) takeOut(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID, by string, counted bool) error {
	if _, err := l.UndoEnteredTx(ctx, tx, tenant, entry, by, counted); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE money_suggestions SET status = 'closed', decided_at = $3 WHERE tenant_id = $1 AND entry_id = $2 AND status = 'open'`, tenant, entry, l.now()); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `INSERT INTO money_match_state (entry_id, tenant_id, state, considered_at) VALUES ($1, $2, 'matched', $3)
		ON CONFLICT (entry_id) DO UPDATE SET state = 'matched', considered_at = $3, held_reason = NULL`, entry, tenant, l.now())
	return err
}

func (l *Log) whyNotRemovable(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID) error {
	var source, reference string
	var later, counted bool
	err := tx.QueryRow(ctx, `SELECT e.source, e.reference, e.corrects IS NOT NULL OR NOT `+asEntered+`,
			taskiem_money_entry_counted(e.id) > 0 OR EXISTS (SELECT 1 FROM money_entry_customers c WHERE c.entry_id = e.id)
		FROM money_entries e WHERE e.tenant_id = $1 AND e.id = $2`, tenant, entry).Scan(&source, &reference, &later, &counted)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return fmt.Errorf("%w: that money is not in the log", ErrNotUndoable)
	case err != nil:
		return err
	case source != "entered" && source != "upload":
		return fmt.Errorf("%w: only money a person added is taken out; money the bank or payment company reported stays", ErrNotUndoable)
	case later:
		return fmt.Errorf("%w: it was taken out or changed already", ErrNotUndoable)
	case counted:
		return fmt.Errorf("%w: it counts for an invoice, an order or a sale; undo that first", ErrNotUndoable)
	}
	return fmt.Errorf("%w: it was written down with something else (a sale, an order, a delivery or a purchase), so it is undone there", ErrNotUndoable)
}

// Upload is a statement uploaded, and what of it still stands.
type Upload struct {
	ID       uuid.UUID `json:"id"`
	Channel  string    `json:"channel"`
	At       time.Time `json:"at"`
	Lines    int       `json:"lines"`
	InKobo   int64     `json:"in_kobo"`
	OutKobo  int64     `json:"out_kobo"`
	TakenOut int       `json:"taken_out"`
}

// Uploads lists the last statements uploaded, newest first.
func Uploads(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, limit int) ([]Upload, error) {
	rows, err := tx.Query(ctx, `SELECT e.upload_id, min(e.channel), min(e.recorded_at), count(*)::int,
			COALESCE(sum(e.amount_kobo) FILTER (WHERE e.direction = 'in'), 0)::bigint, COALESCE(sum(e.amount_kobo) FILTER (WHERE e.direction = 'out'), 0)::bigint,
			(count(*) FILTER (WHERE EXISTS (SELECT 1 FROM money_entries c WHERE c.tenant_id = $1 AND c.corrects = e.id AND c.status = 'reversed')))::int
		FROM money_entries e WHERE e.tenant_id = $1 AND e.upload_id IS NOT NULL GROUP BY e.upload_id ORDER BY 3 DESC LIMIT $2`, tenant, limit)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Upload])
	if out == nil {
		out = []Upload{}
	}
	return out, err
}

// UndoUploadTx takes out every line of a statement uploaded that may be
// (RemoveTx), and those waiting for a person; kept is how many stay: they
// count for something, or confirm money written down by hand.
func (l *Log) UndoUploadTx(ctx context.Context, tx pgx.Tx, tenant, upload uuid.UUID, by string, unsay func(entry uuid.UUID) error) (out, kept int, err error) {
	rows, err := tx.Query(ctx, `SELECT e.id FROM money_entries e WHERE e.tenant_id = $1 AND e.upload_id = $2
		AND NOT EXISTS (SELECT 1 FROM money_entries c WHERE c.tenant_id = $1 AND c.corrects = e.id AND c.status = 'reversed') ORDER BY e.id`, tenant, upload)
	if err != nil {
		return 0, 0, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return 0, 0, err
	}
	for _, id := range ids {
		if err := LockEntry(ctx, tx, id); err != nil {
			return 0, 0, err
		}
		ok, err := Removable(ctx, tx, tenant, id)
		if err != nil {
			return 0, 0, err
		}
		if !ok {
			kept++
			continue
		}
		if err := l.RemoveTx(ctx, tx, tenant, id, by, unsay); err != nil {
			return 0, 0, err
		}
		out++
	}
	tag, err := tx.Exec(ctx, `UPDATE money_statement_waiting SET decision = 'removed', decided_by = $3, decided_at = $4 WHERE tenant_id = $1 AND upload_id = $2 AND decision IS NULL`,
		tenant, upload, by, l.now())
	if err != nil {
		return 0, 0, err
	}
	return out + int(tag.RowsAffected()), kept, nil
}

// EnteredUndone reports whether an entry entered by hand has been undone
// (or otherwise changed after).
func EnteredUndone(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID) (bool, error) {
	var later bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM money_entries WHERE tenant_id = $1 AND corrects = $2)`, tenant, entry).Scan(&later)
	return later, err
}

// StandsAsEntered is whether money a person wrote down stands as they wrote
// it: not taken out, and no bank line says it is the same money.
func StandsAsEntered(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID) (bool, error) {
	var ok bool
	err := tx.QueryRow(ctx, `SELECT e.source = 'entered' AND `+asEntered+` FROM money_entries e WHERE e.tenant_id = $1 AND e.id = $2`, tenant, entry).Scan(&ok)
	return ok, err
}
