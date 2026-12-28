// Package moneywatch keeps the money alarms (docs/runbooks/money-alarms.md):
// money that went wrong in a way only a person can put right, each kept
// until someone says how it was dealt with, and the background jobs that
// move or count money, with when each last finished a round.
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
	"log/slog"
	"strings"
	"sync"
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
	// ChargedTwice: a business paid Taskiem for an invoice already paid, or
	// cancelled. The payment changed nothing: it is owed back.
	ChargedTwice = "charged_twice"
	// NoOwner: money reached a Taskiem wallet that no business or person holds.
	NoOwner = "no_owner"
	// ClosedWallet: moderators closed an account whose wallet held money, or
	// could not say that it was empty.
	ClosedWallet = "closed_wallet"
	// RecordsDiffer: a day of Taskiem's records does not agree with
	// iswallet's or Paystack's, looked at twice.
	RecordsDiffer = "records_differ"
)

// Kinds are the kinds, each with what it is in words, one and many.
var Kinds = []struct{ Kind, One, Many string }{
	{ChargedTwice, "a business was charged twice", "businesses were charged twice"},
	{NoOwner, "money came in for a wallet with no owner", "payments came in for wallets with no owner"},
	{ClosedWallet, "a closed account may still hold money", "closed accounts may still hold money"},
	{RecordsDiffer, "a day of records does not agree with the payment company's", "days of records do not agree with the payment company's"},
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
	rows, err := pool.Query(ctx, `SELECT id, kind, ref, tenant_id, amount_kobo, detail, raised_at FROM taskiem_ops_money_alarms()`)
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
	})
}

// The money jobs.
const (
	JobBilling         = "billing"
	JobInvoicePayments = "invoice_payments"
	JobMatching        = "matching"
	JobInvoiceRuns     = "invoice_runs"
	JobOrders          = "orders"
	JobOrderPayments   = "order_payments"
	JobWallets         = "wallets"
	JobBillPayments    = "bill_payments"
	JobLookBack        = "look_back"
	JobIswallet        = "iswallet"
	JobPayouts         = "payouts"
	JobPoller          = "poller"
	JobSchedules       = "schedules"
	JobRecords         = "records"
)

// Job is a background job that moves or counts money.
type Job struct {
	Name string
	// What it does, as the alarm says it.
	What string
	// Late is how long without a finished round means it has stopped: many
	// times what a slow round takes.
	Late time.Duration
}

// Jobs are the money jobs watched. A job that never ran here (its role is
// not run, or what it needs is not set up) is not known, and raises nothing.
var Jobs = []Job{
	{JobBilling, "charging businesses for Taskiem", time.Hour},
	{JobInvoicePayments, "looking up payments of invoices", 30 * time.Minute},
	{JobMatching, "counting money towards invoices", 15 * time.Minute},
	{JobInvoiceRuns, "issuing account numbers, and starting what a payment starts", 15 * time.Minute},
	{JobOrders, "taking in shops' orders and bookings", 15 * time.Minute},
	{JobOrderPayments, "looking up payments of orders", 30 * time.Minute},
	{JobWallets, "settling and telling what people's wallets paid and received", 15 * time.Minute},
	{JobBillPayments, "settling payments of bills", 30 * time.Minute},
	{JobLookBack, "looking back for money we were not told of", time.Hour},
	{JobIswallet, "asking iswallet whether it answers Taskiem", 20 * time.Minute},
	{JobPayouts, "reading what payment companies paid out", time.Hour},
	{JobPoller, "asking payment companies for new payments", time.Hour},
	{JobSchedules, "starting scheduled workflows, such as sending money to a bank", 15 * time.Minute},
	{JobRecords, "checking Taskiem's records against iswallet and Paystack", time.Hour},
}

// JobState is a job and how it goes.
type JobState struct {
	Job
	// Idle is since its last finished round; Stopped when that is Late.
	Idle    time.Duration
	Stopped bool
	// Error is why it could not finish a round since, if it said.
	Error string
}

// States are the jobs that have run here, in Jobs' order.
func States(ctx context.Context, pool *pgxpool.Pool) ([]JobState, error) {
	rows, err := pool.Query(ctx, `SELECT job, idle_seconds, COALESCE(last_error, '') FROM taskiem_ops_money_jobs()`)
	if err != nil {
		return nil, err
	}
	type row struct {
		Job   string
		Idle  float64
		Error string
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[row])
	if err != nil {
		return nil, err
	}
	var out []JobState
	for _, j := range Jobs {
		for _, r := range list {
			if r.Job == j.Name {
				idle := time.Duration(r.Idle * float64(time.Second))
				out = append(out, JobState{Job: j, Idle: idle, Stopped: idle >= j.Late, Error: r.Error})
			}
		}
	}
	return out, nil
}

// Read is the figures Prometheus scrapes: open alarms by kind, and each
// known job, true when it has stopped.
func Read(ctx context.Context, pool *pgxpool.Pool) (alarms map[string]int, stopped map[string]bool, err error) {
	open, err := Open(ctx, pool)
	if err != nil {
		return nil, nil, err
	}
	states, err := States(ctx, pool)
	if err != nil {
		return nil, nil, err
	}
	alarms, stopped = map[string]int{}, map[string]bool{}
	for _, k := range Kinds {
		alarms[k.Kind] = 0
	}
	for _, a := range open {
		alarms[a.Kind]++
	}
	for _, s := range states {
		stopped[s.Name] = s.Stopped
	}
	return alarms, stopped, nil
}

// Problems are the alarms up now, a line each. A line changes only when
// there is something new to say: the server's check alerts on a change.
func Problems(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
	open, err := Open(ctx, pool)
	if err != nil {
		return nil, err
	}
	states, err := States(ctx, pool)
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
	for _, s := range states {
		if s.Stopped {
			out = append(out, "money: a job has stopped, "+s.What+" ("+s.Name+"): open Money alarms in the staff console")
		}
	}
	return out, nil
}

// beatEvery is how often a job's finished rounds are written down: some
// finish one every second.
const beatEvery = 30 * time.Second

type beatKey struct {
	pool   *pgxpool.Pool
	job    string
	failed bool
}

var (
	beatsMu sync.Mutex
	beats   = map[beatKey]time.Time{}
)

// Began says a job's loop started, so that one stuck in its first round
// ever is noticed.
func Began(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger, job string) {
	write(ctx, pool, log, job, true, nil)
}

// Beat says a job finished a round, or that it could not: errs are what
// the round's parts answered. A part in which some businesses' work failed,
// an errors.Join of theirs as the jobs answer it, is a finished one: the
// job goes on, and each failure is the job's own to log and tell.
func Beat(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger, job string, errs ...error) {
	if ctx.Err() != nil {
		return // stopping: the round was cut short
	}
	var err error
	for _, e := range errs {
		if _, some := e.(interface{ Unwrap() []error }); e != nil && !some { //nolint:errorlint // the part's own answer, not one inside it
			err = e
			break
		}
	}
	k := beatKey{pool, job, err != nil}
	beatsMu.Lock()
	recent := time.Since(beats[k]) < beatEvery
	beatsMu.Unlock()
	if recent {
		return
	}
	if write(ctx, pool, log, job, false, err) {
		beatsMu.Lock()
		beats[k] = time.Now()
		beatsMu.Unlock()
	}
}

func write(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger, job string, began bool, failed error) bool {
	var words *string
	if failed != nil {
		w := strings.ToValidUTF8(failed.Error(), "")
		if r := []rune(w); len(r) > 300 {
			w = string(r[:300])
		}
		words = &w
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if _, err := pool.Exec(ctx, `SELECT taskiem_money_job_beat($1, $2, $3)`, job, began, words); err != nil {
		if log == nil {
			log = slog.Default()
		}
		log.Warn("money jobs: writing down a round", "job", job, "err", err)
		return false
	}
	return true
}
