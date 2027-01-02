// Package moneywatch keeps the money alarms (docs/runbooks/money-alarms.md):
// money that went wrong in a way only a person can put right, each kept
// until someone says how it was dealt with. The jobs that move or count
// money are watched with the others (engine/jobwatch).
//
// Three readers raise the alarm from the same records: `taskiem alarms`,
// the single server's own check (deploy/vm/taskiem-vps, every 5 minutes, by
// email or webhook) and Prometheus's rules (engine/slo).
package moneywatch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/ops"
)

// The kinds of alarm.
const (
	// ChargedTwice: a business paid Taskiem for an invoice already paid or
	// cancelled, or another amount than it asks for. The payment changed
	// nothing: it is owed back. Or it was, and the refund did not go.
	ChargedTwice = "charged_twice"
	// NoOwner: money reached a Taskiem wallet that no business or person holds.
	NoOwner = "no_owner"
	// ClosedWallet: moderators closed an account whose wallet held money, or
	// could not say that it was empty.
	ClosedWallet = "closed_wallet"
	// RecordsDiffer: a day of Taskiem's records does not agree with
	// iswallet's or Paystack's, looked at twice.
	RecordsDiffer = "records_differ"
	// AppUntold: a person paid in a company's app, and the company did not
	// answer for a day that it has the payment.
	AppUntold = "app_untold"
	// GroupBack: money a people's group owes back to one of its members has
	// not gone for a day, or cannot go (docs/spec/pay-together.md §7.1).
	GroupBack = "group_back"
	// GroupOut: a payment a people's group agreed to has not gone for a day,
	// or took more than its bill held (docs/spec/pay-together.md).
	GroupOut = "group_out"
)

// Kinds are the kinds, each with what it is in words, one and many.
var Kinds = []struct{ Kind, One, Many string }{
	{ChargedTwice, "a business is owed a payment back", "businesses are owed payments back"},
	{NoOwner, "money came in for a wallet with no owner", "payments came in for wallets with no owner"},
	{ClosedWallet, "a closed account may still hold money", "closed accounts may still hold money"},
	{RecordsDiffer, "a day of records does not agree with the payment company's", "days of records do not agree with the payment company's"},
	{AppUntold, "a payment in an app its company never answered about", "payments in apps their companies never answered about"},
	{GroupBack, "money a group owes back has not gone", "payments groups owe back have not gone"},
	{GroupOut, "a payment a group agreed to has not gone", "payments groups agreed to have not gone"},
}

// Alarm is one thing for a person to deal with.
type Alarm struct {
	ID   uuid.UUID
	Kind string
	// Ref is what it is about; the same one raised again is one alarm.
	Ref string
	// Tenant is the business charged, or the closed account's money space.
	Tenant *uuid.UUID
	// AmountKobo is nil when it is not known.
	AmountKobo *int64
	// Detail are ids to look it up by: never a person's name or number.
	Detail map[string]string
	At     time.Time
}

type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// Raise records an alarm: in the transaction that found it, or on a pool.
// One already raised, open or closed, is not raised again.
func Raise(ctx context.Context, q execer, a Alarm) error {
	if a.Detail == nil {
		a.Detail = map[string]string{}
	}
	raw, err := json.Marshal(a.Detail)
	if err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `SELECT taskiem_money_alarm_raise($1, $2, $3, $4, $5)`, a.Kind, a.Ref, a.Tenant, a.AmountKobo, raw); err != nil {
		return fmt.Errorf("money alarm %s: %w", a.Kind, err)
	}
	return nil
}

// Open lists the alarms nobody has dealt with, the oldest first.
func Open(ctx context.Context, pool *pgxpool.Pool) ([]Alarm, error) {
	return open(ctx, pool)
}

func open(ctx context.Context, q interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}) ([]Alarm, error) {
	rows, err := q.Query(ctx, `SELECT id, kind, ref, tenant_id, amount_kobo, detail, raised_at FROM taskiem_ops_money_alarms()`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Alarm])
}

// ErrNoAlarm is an alarm that is not open.
var ErrNoAlarm = errors.New("no open alarm with that id")

// Close records how an alarm was dealt with, in the platform's audit chain
// too.
func Close(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID, note, by string) error {
	note = strings.TrimSpace(note)
	if note == "" || utf8.RuneCountInString(note) > 1000 {
		return errors.New("say how it was dealt with, in at most 1000 characters")
	}
	return db.InTenantTx(ctx, pool, []uuid.UUID{ops.PlatformChain}, func(tx pgx.Tx) error {
		return closeTx(ctx, tx, id, note, by)
	})
}

func closeTx(ctx context.Context, tx pgx.Tx, id uuid.UUID, note, by string) error {
	var kind, ref string
	var tenant *uuid.UUID
	var kobo *int64
	err := tx.QueryRow(ctx, `SELECT kind, ref, tenant_id, amount_kobo FROM taskiem_ops_money_alarm_close($1, $2, $3)`, id, note, by).Scan(&kind, &ref, &tenant, &kobo)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNoAlarm
	}
	if err != nil {
		return err
	}
	return ops.AuditTx(ctx, tx, by, "money.alarm.close", id.String(), map[string]any{"kind": kind, "ref": ref, "tenant": tenant, "amount_kobo": kobo, "note": note})
}

// CloseRefsTx closes the open alarms of a kind whose ref is one meant, if
// there are any, in a transaction with the platform's chain in scope.
func CloseRefsTx(ctx context.Context, tx pgx.Tx, kind string, is func(ref string) bool, note, by string) error {
	list, err := open(ctx, tx)
	if err != nil {
		return err
	}
	for _, a := range list {
		if a.Kind == kind && is(a.Ref) {
			if err := closeTx(ctx, tx, a.ID, note, by); err != nil && !errors.Is(err, ErrNoAlarm) {
				return err
			}
		}
	}
	return nil
}

// Read is the figures Prometheus scrapes: open alarms by kind.
func Read(ctx context.Context, pool *pgxpool.Pool) (map[string]int, error) {
	open, err := Open(ctx, pool)
	if err != nil {
		return nil, err
	}
	alarms := map[string]int{}
	for _, k := range Kinds {
		alarms[k.Kind] = 0
	}
	for _, a := range open {
		alarms[a.Kind]++
	}
	return alarms, nil
}

// Problems are the alarms up now, a line each. A line changes only when
// there is something new to say: the server's check alerts on a change.
func Problems(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
	open, err := Open(ctx, pool)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, k := range Kinds {
		n := 0
		var newest time.Time
		for _, a := range open {
			if a.Kind == k.Kind {
				n++
				newest = a.At
			}
		}
		words := k.One
		if n > 1 {
			words = fmt.Sprintf("%d %s", n, k.Many)
		}
		if n > 0 {
			// The time of the latest: one closed and one raised between two
			// checks is news, though the count is the same.
			out = append(out, fmt.Sprintf("money: %s (latest %s UTC): open Money alarms in the staff console", words, newest.UTC().Format("2 January 15:04")))
		}
	}
	return out, nil
}
