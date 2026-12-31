// Package jobwatch watches Taskiem's background jobs: each writes down when
// it finished a round, or why it could not, so that one that stops raises an
// alarm (docs/runbooks/background-jobs.md).
//
// Four readers raise it from the same records: Background jobs and Home in
// the staff console, `taskiem alarms`, the single server's own check
// (deploy/vm/taskiem-vps) and Prometheus's rules (engine/slo).
package jobwatch

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/pii"
)

// The jobs that move or count money.
const (
	Billing         = "billing"
	InvoicePayments = "invoice_payments"
	Matching        = "matching"
	InvoiceRuns     = "invoice_runs"
	Orders          = "orders"
	OrderPayments   = "order_payments"
	Wallets         = "wallets"
	BillPayments    = "bill_payments"
	LookBack        = "look_back"
	Iswallet        = "iswallet"
	Payouts         = "payouts"
	Poller          = "poller"
	Schedules       = "schedules"
	Records         = "records"
)

// The others.
const (
	Overdue         = "overdue"
	Receipts        = "receipts"
	ReceiptBackfill = "receipt_backfill"
	Leaks           = "leaks"
	MoneyLog        = "money_log"
	MoneyDigest     = "money_digest"
	MoneyWeek       = "money_week"
	PayrollFunds    = "payroll_funds"
	Due             = "due"
	UsageSnapshots  = "usage_snapshots"

	AutoAccept        = "auto_accept"
	Bookings          = "bookings"
	OrderDays         = "order_days"
	OrderDesk         = "order_desk"
	OrderPages        = "order_pages"
	OrderRetention    = "order_retention"
	Shops             = "shops"
	ShopChecks        = "shop_checks"
	ShopDomains       = "shop_domains"
	ShopReopen        = "shop_reopen"
	Stock             = "stock"
	StockEvening      = "stock_evening"
	StockWatch        = "stock_watch"
	StaffClock        = "staff_clock"
	ExploreScores     = "explore_scores"
	PhoneIndex        = "phone_index"
	LinkedBills       = "linked_bills"
	LinkedBillsHourly = "linked_bills_hourly"

	SchoolAccounts = "school_accounts"
	SchoolFamilies = "school_families"
	SchoolDays     = "school_days"
	SchoolCopies   = "school_copies"

	Chats         = "chats"
	USSD          = "ussd"
	Messages      = "messages"
	EmailIn       = "email_in"
	Push          = "push"
	PushExpiry    = "push_expiry"
	Bell          = "bell"
	CustomerChats = "customer_chats"
	Reminders     = "reminders"
	Discover      = "discover"
	Templates     = "templates"
	ChannelChecks = "channel_checks"
	Alerts        = "alerts"

	Forms         = "forms"
	FormFollowUps = "form_follow_ups"
	FormFiles     = "form_files"

	Scheduler     = "scheduler"
	Sweep         = "sweep"
	RunCleanUp    = "run_clean_up"
	Subscriptions = "subscriptions"
	Repairs       = "repairs"
	GitSyncs      = "git_syncs"
	Containers    = "containers"
	Partners      = "partners"
	PartnerSites  = "partner_sites"
	EmbedSites    = "embed_sites"
	Keys          = "keys"
	KeyReads      = "key_reads"
	TableKeys     = "table_keys"

	PeopleSafety  = "people_safety"
	StaffRequests = "staff_requests"
	Limits        = "limits"
	Totals        = "totals"
	AuditAnchors  = "audit_anchors"
	Canary        = "canary"
	ReadReplica   = "read_replica"
	ServerCheck   = "server_check"
	Backup        = "backup"
)

// The groups the jobs are shown in, in order.
const (
	GroupMoney    = "Money"
	GroupOrders   = "Orders and shops"
	GroupMessages = "Messages"
	GroupForms    = "Forms and schools"
	GroupWork     = "Workflows and connections" //nolint:gosec // words, no credential
	GroupPlatform = "Taskiem itself"
)

// Job is a background job.
type Job struct {
	Name  string
	Group string
	// What it does, as the alarm says it.
	What string
	// Late is how long without a finished round means it has stopped: many
	// times what a slow round takes.
	Late time.Duration
	// Money is that it moves or counts money: one that stops wakes someone.
	Money bool
	// Outside is that it is the server's own, not Taskiem's: it says it ran
	// with `taskiem ran`.
	Outside bool
}

const (
	minute = time.Minute
	hour   = time.Hour
)

// Jobs are every job. One that never ran here (its role is not run, or what
// it needs is not set up) is not known, and raises nothing.
var Jobs = []Job{
	{Name: Billing, Group: GroupMoney, What: "charging businesses for Taskiem", Late: hour, Money: true},
	{Name: InvoicePayments, Group: GroupMoney, What: "looking up payments of invoices", Late: 30 * minute, Money: true},
	{Name: Matching, Group: GroupMoney, What: "counting money towards invoices", Late: 15 * minute, Money: true},
	{Name: InvoiceRuns, Group: GroupMoney, What: "issuing account numbers, and starting what a payment starts", Late: 15 * minute, Money: true},
	{Name: Orders, Group: GroupMoney, What: "taking in shops' orders and bookings", Late: 15 * minute, Money: true},
	{Name: OrderPayments, Group: GroupMoney, What: "looking up payments of orders", Late: 30 * minute, Money: true},
	{Name: Wallets, Group: GroupMoney, What: "settling and telling what people's wallets paid and received", Late: 15 * minute, Money: true},
	{Name: BillPayments, Group: GroupMoney, What: "settling payments of bills", Late: 30 * minute, Money: true},
	{Name: LookBack, Group: GroupMoney, What: "looking back for money we were not told of", Late: hour, Money: true},
	{Name: Iswallet, Group: GroupMoney, What: "asking iswallet whether it answers Taskiem", Late: 20 * minute, Money: true},
	{Name: Payouts, Group: GroupMoney, What: "reading what payment companies paid out", Late: hour, Money: true},
	{Name: Poller, Group: GroupMoney, What: "asking payment companies for new payments", Late: hour, Money: true},
	{Name: Schedules, Group: GroupMoney, What: "starting scheduled workflows, such as sending money to a bank", Late: 15 * minute, Money: true},
	{Name: Records, Group: GroupMoney, What: "checking Taskiem's records against iswallet and Paystack", Late: hour, Money: true},
	{Name: Overdue, Group: GroupMoney, What: "marking invoices overdue", Late: hour},
	{Name: Receipts, Group: GroupMoney, What: "sending receipts into chats", Late: 30 * minute},
	{Name: ReceiptBackfill, Group: GroupMoney, What: "making receipts for past payments", Late: 2 * hour},
	{Name: Leaks, Group: GroupMoney, What: "looking for payments a business missed", Late: 2 * hour},
	{Name: MoneyLog, Group: GroupMoney, What: "copying each business's money log to its own tables", Late: hour},
	{Name: MoneyDigest, Group: GroupMoney, What: "sending owners their money summaries", Late: hour},
	{Name: MoneyWeek, Group: GroupMoney, What: "sending Monday's money card", Late: hour},
	{Name: PayrollFunds, Group: GroupMoney, What: "checking there is money for payroll", Late: 4 * hour},
	{Name: Due, Group: GroupMoney, What: "reminding businesses of bills due and invoices not paid", Late: hour},
	{Name: UsageSnapshots, Group: GroupMoney, What: "counting what each business used", Late: 4 * hour},

	{Name: AutoAccept, Group: GroupOrders, What: "accepting orders where a shop chose that", Late: 15 * minute},
	{Name: Bookings, Group: GroupOrders, What: "ending unpaid bookings, and moving deliveries on", Late: 30 * minute},
	{Name: OrderDays, Group: GroupOrders, What: "keeping the day's order cards", Late: 30 * minute},
	{Name: OrderDesk, Group: GroupOrders, What: "reminding order desks of call-backs and new orders", Late: 30 * minute},
	{Name: OrderPages, Group: GroupOrders, What: "sending the codes of customers' order pages", Late: 15 * minute},
	{Name: OrderRetention, Group: GroupOrders, What: "erasing customers' details from old orders", Late: 6 * hour},
	{Name: LinkedBills, Group: GroupOrders, What: "copying orders and bills between linked businesses", Late: 30 * minute},
	{Name: LinkedBillsHourly, Group: GroupOrders, What: "comparing linked businesses' bills", Late: 4 * hour},
	{Name: Shops, Group: GroupOrders, What: "refreshing shops' items", Late: 2 * hour},
	{Name: ShopChecks, Group: GroupOrders, What: "acting on reported shops", Late: hour},
	{Name: ShopDomains, Group: GroupOrders, What: "checking shops' own domains", Late: 2 * hour},
	{Name: ShopReopen, Group: GroupOrders, What: "opening shops closed for the day", Late: 30 * minute},
	{Name: Stock, Group: GroupOrders, What: "copying stock, and matching sales to money", Late: hour},
	{Name: StockEvening, Group: GroupOrders, What: "sending the evening's sales total", Late: hour},
	{Name: StockWatch, Group: GroupOrders, What: "looking for items running low", Late: 4 * hour},
	{Name: StaffClock, Group: GroupOrders, What: "telling who is late to work", Late: hour},
	{Name: ExploreScores, Group: GroupOrders, What: "ordering the shops in Explore", Late: 2 * hour},
	{Name: PhoneIndex, Group: GroupOrders, What: "matching past orders to phone numbers", Late: 2 * hour},

	{Name: Chats, Group: GroupMessages, What: "sending approvals and results to WhatsApp, Telegram and Slack", Late: 15 * minute},
	{Name: USSD, Group: GroupMessages, What: "sending what follows a USSD session", Late: 15 * minute},
	{Name: Messages, Group: GroupMessages, What: "sending texts and emails to customers", Late: 15 * minute},
	{Name: EmailIn, Group: GroupMessages, What: "taking in email", Late: 15 * minute},
	{Name: Push, Group: GroupMessages, What: "sending notifications to phones and browsers", Late: 30 * minute},
	{Name: PushExpiry, Group: GroupMessages, What: "clearing old notifications", Late: 4 * hour},
	{Name: Bell, Group: GroupMessages, What: "telling people of approvals waiting", Late: 15 * minute},
	{Name: CustomerChats, Group: GroupMessages, What: "looking after customers' chats", Late: 30 * minute},
	{Name: Reminders, Group: GroupMessages, What: "sending reminders on saved dates", Late: hour},
	{Name: Discover, Group: GroupMessages, What: "looking after introductions between people", Late: hour},
	{Name: Templates, Group: GroupMessages, What: "asking Meta which message templates it approved", Late: 4 * hour},
	{Name: ChannelChecks, Group: GroupMessages, What: "asking WhatsApp, email and the others whether they answer", Late: 15 * minute},
	{Name: Alerts, Group: GroupMessages, What: "sending businesses their alerts", Late: 30 * minute},

	{Name: Forms, Group: GroupForms, What: "taking in forms", Late: 15 * minute},
	{Name: FormFollowUps, Group: GroupForms, What: "sending forms' links, codes and reminders", Late: 30 * minute},
	{Name: FormFiles, Group: GroupForms, What: "deleting the files of deleted forms", Late: hour},
	{Name: SchoolAccounts, Group: GroupForms, What: "issuing students' account numbers", Late: hour},
	{Name: SchoolFamilies, Group: GroupForms, What: "taking in what families send schools", Late: 15 * minute},
	{Name: SchoolDays, Group: GroupForms, What: "closing schools' days, and checking promises", Late: 4 * hour},
	{Name: SchoolCopies, Group: GroupForms, What: "copying students and classes to a school's own tables", Late: hour},

	{Name: Scheduler, Group: GroupWork, What: "moving workflow runs on", Late: 15 * minute},
	{Name: Sweep, Group: GroupWork, What: "deciding what a run does next", Late: 15 * minute},
	{Name: RunCleanUp, Group: GroupWork, What: "archiving and deleting old runs", Late: hour},
	{Name: Subscriptions, Group: GroupWork, What: "keeping webhooks at providers", Late: hour},
	{Name: Repairs, Group: GroupWork, What: "looking at failed runs with AI", Late: 6 * hour},
	{Name: GitSyncs, Group: GroupWork, What: "copying workflows from Git", Late: 2 * hour},
	{Name: Containers, Group: GroupWork, What: "clearing away finished container steps", Late: hour},
	{Name: Partners, Group: GroupWork, What: "telling partners how their businesses' runs went", Late: hour},
	{Name: PartnerSites, Group: GroupWork, What: "checking partners' own domains", Late: 2 * hour},
	{Name: EmbedSites, Group: GroupWork, What: "checking websites that show a shop or form", Late: 2 * hour},
	{Name: Keys, Group: GroupWork, What: "checking businesses' own encryption keys", Late: hour},
	{Name: KeyReads, Group: GroupWork, What: "writing down which connections were used", Late: 2 * hour},
	{Name: TableKeys, Group: GroupWork, What: "renewing the access to businesses' tables", Late: 20 * hour},

	{Name: PeopleSafety, Group: GroupPlatform, What: "ending and starting what moderators decided, and account recoveries", Late: hour},
	{Name: StaffRequests, Group: GroupPlatform, What: "doing what staff approved", Late: 30 * minute},
	{Name: Limits, Group: GroupPlatform, What: "ending limits raised until a date", Late: hour},
	{Name: Totals, Group: GroupPlatform, What: "counting Home's figures", Late: 3 * hour},
	{Name: AuditAnchors, Group: GroupPlatform, What: "sealing the audit logs", Late: 4 * hour},
	{Name: Canary, Group: GroupPlatform, What: "trying Taskiem from outside", Late: hour},
	{Name: ReadReplica, Group: GroupPlatform, What: "asking the second database whether it keeps up", Late: 15 * minute},
	{Name: ServerCheck, Group: GroupPlatform, What: "the server's own check, which sends these alarms by email", Late: hour, Outside: true},
	{Name: Backup, Group: GroupPlatform, What: "backing up the server's keys, archive and settings", Late: 36 * hour, Outside: true},
}

// Find is the job of a name.
func Find(name string) (Job, bool) {
	i := slices.IndexFunc(Jobs, func(j Job) bool { return j.Name == name })
	if i < 0 {
		return Job{}, false
	}
	return Jobs[i], true
}

// State is a job and how it goes.
type State struct {
	Job
	LastOK time.Time
	// Idle is since its last finished round; Stopped when that is Late, and
	// nobody said that it was switched off.
	Idle    time.Duration
	Stopped bool
	// Error is why it could not finish a round since, if it said.
	Error string
	// Some is how many businesses' work failed in the last round in which
	// any did, within a day: the job itself goes on.
	Some      int
	SomeError string
	SomeAt    *time.Time
	// Off is when someone said that it was switched off on purpose.
	Off    *time.Time
	OffBy  *string
	OffWhy *string
}

// States are the jobs that have run here, in Jobs' order.
func States(ctx context.Context, pool *pgxpool.Pool) ([]State, error) {
	rows, err := pool.Query(ctx, `SELECT job, last_ok_at, idle_seconds, COALESCE(last_error, ''), some_failed, COALESCE(some_error, ''), some_at, off_at, off_by, off_why
		FROM taskiem_ops_jobs()`)
	if err != nil {
		return nil, err
	}
	known := map[string]State{}
	if _, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (struct{}, error) {
		var s State
		var name string
		var idle float64
		err := r.Scan(&name, &s.LastOK, &idle, &s.Error, &s.Some, &s.SomeError, &s.SomeAt, &s.Off, &s.OffBy, &s.OffWhy)
		s.Idle = time.Duration(idle * float64(time.Second))
		known[name] = s
		return struct{}{}, err
	}); err != nil {
		return nil, err
	}
	var out []State
	for _, j := range Jobs {
		if s, ok := known[j.Name]; ok {
			s.Job = j
			s.Stopped = s.Off == nil && s.Idle >= j.Late
			out = append(out, s)
		}
	}
	return out, nil
}

// SwitchedOff says that a stopped job was switched off on purpose, in the
// caller's transaction in the platform's scope: it raises nothing until it
// runs again. False when it is not stopped, or not known.
func SwitchedOff(ctx context.Context, tx pgx.Tx, j Job, by, why string) (bool, error) {
	var done bool
	err := tx.QueryRow(ctx, `SELECT taskiem_ops_job_off($1, $2::interval, $3, $4)`, j.Name, j.Late.String(), by, why).Scan(&done)
	return done, err
}

// Problems are the jobs that stopped, a line each, as the server's check
// tells them. A line changes only when there is something new to say: that
// check alerts on a change. It looks at the last backup itself, and cannot
// say that it does not run.
func Problems(states []State) []string {
	var out []string
	for _, s := range states {
		if !s.Stopped || s.Outside {
			continue
		}
		kind := "jobs"
		if s.Money {
			kind = "money"
		}
		out = append(out, kind+": a job has stopped, "+s.What+" ("+s.Name+"): open Background jobs in the staff console")
	}
	return out
}

// Queue is one queue of one pool of workers.
type Queue struct {
	Pool  string
	Queue string
	// Workers seen in the last two minutes, and when the last was seen (nil:
	// not in the last day).
	Workers int
	Seen    *time.Time
	Ready   int64
	Leased  int64
	Oldest  time.Duration
}

// QueueLate is how long a step ready to run waits before the queue is behind.
const QueueLate = 10 * time.Minute

// Nobody is that steps wait with no worker to take them.
func (q Queue) Nobody() bool { return q.Workers == 0 && q.Ready > 0 }

// Behind is that steps have waited too long: nobody takes them, or not fast
// enough.
func (q Queue) Behind() bool { return q.Ready > 0 && q.Oldest >= QueueLate }

// Queues are the queues with workers seen in the last day, or with steps.
func Queues(ctx context.Context, pool *pgxpool.Pool) ([]Queue, error) {
	rows, err := pool.Query(ctx, `SELECT pool, queue, workers, seen_at, ready, leased, oldest_seconds FROM taskiem_ops_queues()`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Queue, error) {
		var q Queue
		var oldest float64
		err := r.Scan(&q.Pool, &q.Queue, &q.Workers, &q.Seen, &q.Ready, &q.Leased, &oldest)
		q.Oldest = time.Duration(oldest * float64(time.Second))
		return q, err
	})
}

// QueueProblems are the queues behind, a line each, in words that change
// only with what is wrong.
func QueueProblems(list []Queue) []string {
	var out []string
	for _, q := range list {
		if !q.Behind() {
			continue
		}
		why := "its workers are not keeping up"
		if q.Nobody() {
			why = "no worker takes them"
		}
		out = append(out, fmt.Sprintf("queues: steps have waited over %d minutes in %s of the %s pool, %s: open Background jobs in the staff console", int(QueueLate.Minutes()), q.Queue, q.Pool, why))
	}
	return out
}

// CleanUp is the old runs that wait to be archived and deleted.
type CleanUp struct {
	Runs    int64
	Failing int64
	// Oldest is how long the first of them has waited.
	Oldest time.Duration
}

// CleanUpLate is how long a run past its time may wait to be deleted before
// the clean-up is behind (as the alert TaskiemRetentionPurgeBehind).
const CleanUpLate = 6 * time.Hour

func (c CleanUp) Behind() bool { return c.Oldest >= CleanUpLate }

// OldRuns are the runs that wait to be deleted. It says nothing of whether
// this server deletes any: RunCleanUp is a job only where it does.
func OldRuns(ctx context.Context, pool *pgxpool.Pool) (CleanUp, error) {
	var c CleanUp
	var oldest float64
	err := pool.QueryRow(ctx, `SELECT runs, oldest_overdue_seconds, failing FROM taskiem_purge_backlog()`).Scan(&c.Runs, &oldest, &c.Failing)
	c.Oldest = time.Duration(oldest * float64(time.Second))
	return c, err
}

// beatEvery is how often a job's finished rounds are written down: some
// finish one every second.
const beatEvery = 30 * time.Second

type beatKey struct {
	pool *pgxpool.Pool
	job  string
	how  string
}

var (
	beatsMu sync.Mutex
	beats   = map[beatKey]time.Time{}
)

// Began says a job's loop started, so that one stuck in its first round
// ever is noticed.
func Began(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger, job string) {
	write(ctx, pool, log, job, true, nil, nil)
}

// Beat says a job finished a round, or that it could not: errs are what
// the round's parts answered. A part in which some businesses' work failed,
// an errors.Join of theirs as the jobs answer it, is a finished one: the
// job goes on, each failure is the job's own to log and tell, and how many
// there were is kept for staff to see. Errors of the job's own that it
// joins all the same are told apart where they can be.
func Beat(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger, job string, errs ...error) {
	if ctx.Err() != nil {
		return // stopping: the round was cut short
	}
	some, first, failed := sort(errs)
	how := "ok"
	if failed != nil {
		how = "failed"
	} else if some > 0 {
		how = "some"
	}
	k := beatKey{pool, job, how}
	beatsMu.Lock()
	recent := time.Since(beats[k]) < beatEvery
	beatsMu.Unlock()
	if recent {
		return
	}
	ok := false
	if failed != nil {
		ok = write(ctx, pool, log, job, false, nil, failed)
	} else {
		ok = write(ctx, pool, log, job, false, &some, first)
	}
	if ok {
		beatsMu.Lock()
		beats[k] = time.Now()
		beatsMu.Unlock()
	}
}

// sort tells the parts' answers apart: how many businesses' work failed and
// the first of those, or the part that could not be done.
func sort(errs []error) (some int, first, failed error) {
	for _, e := range errs {
		if e == nil {
			continue
		}
		joined, ok := e.(interface{ Unwrap() []error }) //nolint:errorlint // the part's own answer, not one inside it
		if !ok {
			return 0, nil, e
		}
		for _, one := range flat(joined.Unwrap()) {
			var pe *pgconn.PgError
			if errors.As(one, &pe) && strings.HasPrefix(pe.Code, "42") {
				// The database does not know, or does not allow, what the job
				// asks: no business's doing, and the next round fares no better.
				return 0, nil, one
			}
			if some++; first == nil {
				first = one
			}
		}
	}
	return some, first, nil
}

// flat is the failures in joins of joins.
func flat(errs []error) []error {
	var out []error
	for _, e := range errs {
		if j, ok := e.(interface{ Unwrap() []error }); ok { //nolint:errorlint // as in sort
			out = append(out, flat(j.Unwrap())...)
		} else if e != nil {
			out = append(out, e)
		}
	}
	return out
}

// ErrUnknown is a job's name that is not one of the server's own.
var ErrUnknown = errors.New("not a job the server says it ran")

// Ran is `taskiem ran`: a job outside Taskiem says it finished, or that it
// failed.
func Ran(ctx context.Context, pool *pgxpool.Pool, name string, failed error) error {
	j, ok := Find(name)
	if !ok || !j.Outside {
		return ErrUnknown
	}
	return send(ctx, pool, name, false, nil, failed)
}

func write(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger, job string, began bool, some *int, err error) bool {
	if err := send(ctx, pool, job, began, some, err); err != nil {
		if log == nil {
			log = slog.Default()
		}
		log.Warn("background jobs: writing down a round", "job", job, "err", err)
		return false
	}
	return true
}

func send(ctx context.Context, pool *pgxpool.Pool, job string, began bool, some *int, failed error) error {
	var words *string
	if failed != nil {
		// Staff read it: no one's number or address.
		w := pii.Redact(strings.ToValidUTF8(strings.ReplaceAll(failed.Error(), "\x00", ""), ""))
		if r := []rune(w); len(r) > 300 {
			w = string(r[:300])
		}
		words = &w
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	_, err := pool.Exec(ctx, `SELECT taskiem_job_beat($1, $2, $3, $4)`, job, began, some, words)
	return err
}
