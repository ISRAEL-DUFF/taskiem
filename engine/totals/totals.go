// Package totals keeps Taskiem's own totals, a row for each day
// (docs/operator-console.md#totals): how many businesses and people there
// are, and what the businesses sold, ran and moved. The database keeps
// each business's rows apart, so a job (scheduler role) reads each business
// in its own scope and adds it up; the operator console reads only the
// sums, never a business's tables.
//
// A day is a day in Lagos, except where a figure says otherwise. Every
// round counts the last Days days again, so an order cancelled later, or a
// day the job was down, comes right by itself.
package totals

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/canary"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/sales"
)

// What happened on a day: each is counted for every day.
const (
	NewBusinesses = "businesses_new"
	// Active is businesses that did anything that day, with any part.
	Active     = "businesses_active"
	NewPeople  = "people_new"
	SalesKobo  = "sales_kobo"
	Orders     = "orders"
	OrdersKobo = "orders_kobo"
	// Runs and RunsFailed are by UTC day, as plans count runs. RunsFailed is
	// how many of that day's runs have failed, counted for today and
	// yesterday only: a run's record is not kept for ever.
	Runs       = "runs"
	RunsFailed = "runs_failed"
	AITokens   = "ai_tokens"
	// RevenueKobo is Taskiem's own invoices paid that day, VAT included.
	RevenueKobo = "revenue_kobo"
	// Money in and out of businesses' Taskiem wallets, and of people's own.
	WalletIn        = "wallet_in"
	WalletInKobo    = "wallet_in_kobo"
	WalletOut       = "wallet_out"
	WalletOutKobo   = "wallet_out_kobo"
	PersonalInKobo  = "personal_in_kobo"
	PersonalOutKobo = "personal_out_kobo"
)

// What there is, as it stood when the day was last counted.
const (
	Businesses = "businesses" // not closed; suspended ones too
	Suspended  = "businesses_suspended"
	// Active30 is businesses that did anything in 30 days.
	Active30 = "businesses_active_30"
	Shops    = "shops" // pages open to the public
	People   = "people"
	Spaces   = "personal_spaces"
	// AreaPrefix, PlanPrefix and StatePrefix are businesses with a part of
	// Taskiem on, on a plan, and with a subscription in a state. UsedPrefix
	// is those with a part on that used it in 30 days.
	AreaPrefix  = "area."
	UsedPrefix  = "used."
	PlanPrefix  = "plan."
	StatePrefix = "subscription."
)

// Days is how many days a round counts, today included: enough for 30 days
// against the 30 before.
const Days = 62

// activeDays is how far back Active30 looks, today included.
const activeDays = 30

// Every is how often the job counts.
const Every = time.Hour

const dayFormat = "2006-01-02"

// Lagos is UTC+1 all year.
var lagos = time.FixedZone("WAT", 60*60)

// Figures are one day's, or one business's, by name.
type Figures map[string]int64

func (f Figures) add(g Figures) {
	for k, v := range g {
		f[k] += v
	}
}

// flows is a day with nothing in it: every figure is written, so that none
// is mistaken for not counted.
func flows() Figures {
	return Figures{NewBusinesses: 0, Active: 0, NewPeople: 0, SalesKobo: 0, Orders: 0, OrdersKobo: 0, Runs: 0, AITokens: 0, RevenueKobo: 0,
		WalletIn: 0, WalletInKobo: 0, WalletOut: 0, WalletOutKobo: 0, PersonalInKobo: 0, PersonalOutKobo: 0}
}

// Counter counts the totals.
type Counter struct {
	Pool   *pgxpool.Pool
	Logger *slog.Logger
	Clock  func() time.Time // nil is time.Now
}

func (c *Counter) now() time.Time {
	if c.Clock != nil {
		return c.Clock()
	}
	return time.Now()
}

func (c *Counter) log() *slog.Logger {
	if c.Logger != nil {
		return c.Logger
	}
	return slog.Default()
}

// Run counts now and every hour until ctx ends. With two schedulers, a
// round one is on is left to it.
func (c *Counter) Run(ctx context.Context) error {
	tick := time.NewTicker(Every)
	defer tick.Stop()
	jobwatch.Began(ctx, c.Pool, c.log(), jobwatch.Totals)
	for {
		// One that hangs elsewhere is not a round of ours: it must still
		// raise the alarm.
		if err := c.Count(ctx); !errors.Is(err, ErrElsewhere) {
			if err != nil && ctx.Err() == nil {
				c.log().Error("platform totals", "err", err)
			}
			jobwatch.Beat(ctx, c.Pool, c.log(), jobwatch.Totals, err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		}
	}
}

type tenant struct {
	ID        uuid.UUID
	Kind      string
	Status    string
	CreatedAt time.Time
	Plan      string
	State     string
}

// ErrElsewhere is that another scheduler is counting.
var ErrElsewhere = errors.New("totals: another scheduler is counting")

// alone runs fn unless another scheduler is counting.
func (c *Counter) alone(ctx context.Context, fn func() error) error {
	conn, err := c.Pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	var got bool
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock(hashtextextended('taskiem platform totals', 0))`).Scan(&got); err != nil {
		return err
	} else if !got {
		return ErrElsewhere
	}
	defer func() {
		// ctx may be over: unlock regardless.
		if _, err := conn.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock(hashtextextended('taskiem platform totals', 0))`); err != nil {
			conn.Conn().Close(context.WithoutCancel(ctx)) //nolint:errcheck // closing the connection ends its locks
		}
	}()
	return fn()
}

// Count counts the last Days days and writes them, unless another
// scheduler is doing so (ErrElsewhere). A business that cannot be read, twice, is left out
// and said so (Day.Missed), and the error names it.
func (c *Counter) Count(ctx context.Context) error {
	return c.alone(ctx, func() error { return c.count(ctx) })
}

func (c *Counter) count(ctx context.Context) error {
	now := c.now().In(lagos)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, lagos)
	from := today.AddDate(0, 0, 1-Days)
	to := today.AddDate(0, 0, 1)

	byDay := map[string]Figures{}
	for d := from; d.Before(to); d = d.AddDate(0, 0, 1) {
		byDay[d.Format(dayFormat)] = flows()
	}
	recent := []string{today.AddDate(0, 0, -1).Format(dayFormat), today.Format(dayFormat)}
	for _, d := range recent {
		byDay[d][RunsFailed] = 0
	}
	levels := Figures{Businesses: 0, Suspended: 0, Active30: 0, Shops: 0, People: 0, Spaces: 0}

	list, err := c.tenants(ctx)
	if err != nil {
		return err
	}
	activeFrom := today.AddDate(0, 0, 1-activeDays).Format(dayFormat)
	var errs []error
	counted, missed := 0, 0
	var did []activity
	first := len(list)
	for i := 0; i < len(list); i++ {
		t := list[i]
		days, there, act, err := c.tenant(ctx, t, from, to)
		if ctx.Err() != nil {
			return ctx.Err() // stopping: half a count is not written
		}
		if errors.Is(err, errOwn) {
			continue
		}
		if err != nil && i < first {
			list = append(list, t) // once more, after the rest
			continue
		}
		if err != nil {
			missed++
			errs = append(errs, fmt.Errorf("business %s: %w", t.ID, err))
			continue
		}
		counted++
		if act != nil {
			did = append(did, *act)
		}
		if !areas.IsMoneySpace(t.Kind) {
			if day, ok := byDay[t.CreatedAt.In(lagos).Format(dayFormat)]; ok {
				day[NewBusinesses]++
			}
		}
		lately := false
		for d, f := range days {
			day, ok := byDay[d]
			if !ok {
				continue
			}
			lately = lately || f[Active] != 0 && d >= activeFrom
			day.add(f)
		}
		if t.Status == "deleted" {
			continue // what it did is counted; it is not there any more
		}
		levels.add(there)
		if lately {
			levels[Active30]++
		}
	}
	if err := c.people(ctx, from, byDay, levels); err != nil {
		return fmt.Errorf("people: %w", errors.Join(append(errs, err)...)) // nothing is counted, whoever's work failed
	}
	if err := c.write(ctx, today.Format(dayFormat), byDay, levels, did, counted, missed); err != nil {
		return fmt.Errorf("writing the totals: %w", errors.Join(append(errs, err)...))
	}
	return errors.Join(errs...)
}

// busy reports whether the business did anything: its plan being paid for,
// which a saved card does by itself, is not that.
func (f Figures) busy() bool {
	for k, v := range f {
		if v != 0 && k != RevenueKobo {
			return true
		}
	}
	return false
}

func (c *Counter) tenants(ctx context.Context) ([]tenant, error) {
	rows, err := c.Pool.Query(ctx, `SELECT id, kind, status, created_at, COALESCE(plan_id, ''), COALESCE(subscription_status, '') FROM taskiem_totals_tenants()`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[tenant])
}

// errOwn is a business that is Taskiem's own.
var errOwn = errors.New("totals: Taskiem's own")

// tenant counts one: what happened by day, what it adds to what there is,
// and its own row, which a money space has none of.
func (c *Counter) tenant(ctx context.Context, t tenant, from, to time.Time) (map[string]Figures, Figures, *activity, error) {
	var days map[string]Figures
	var act *activity
	there := Figures{}
	err := db.InTenantTx(ctx, c.Pool, []uuid.UUID{t.ID}, func(tx pgx.Tx) error {
		var err error
		if t.Kind == areas.TenantGroup {
			// A group's wallet only holds its members' money on its way: it is
			// counted on their own wallets, and the group is no business.
			days = map[string]Figures{}
			return nil
		}
		if t.Kind == areas.TenantPersonal {
			there[Spaces] = 1
			days = map[string]Figures{}
			return wallet(ctx, tx, t.ID, from, to, days, "", PersonalInKobo, "", PersonalOutKobo)
		}
		// The one the canary probes (engine/canary) runs every minute.
		var own bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM workflows WHERE tenant_id = $1 AND name = $2)`, t.ID, strings.TrimPrefix(canary.HookPath, "/")).Scan(&own); err != nil {
			return err
		}
		if own {
			return errOwn
		}
		if days, err = Business(ctx, tx, t.ID, from, to); err != nil {
			return err
		}
		there[Businesses] = 1
		if t.Status == "suspended" {
			there[Suspended] = 1
		}
		plan := t.Plan
		if plan == "" {
			plan = billing.InternalPlanID
		}
		there[PlanPrefix+plan] = 1
		if t.State != "" {
			there[StatePrefix+t.State] = 1
		}
		on, err := areas.Load(ctx, tx, t.ID)
		if err != nil {
			return err
		}
		used, err := uses(ctx, tx, t.ID, from, to)
		if err != nil {
			return err
		}
		active(days, used)
		lately := to.In(lagos).AddDate(0, 0, -activeDays).Format(dayFormat)
		for _, a := range areas.All {
			if on.On(a) {
				there[AreaPrefix+string(a)] = 1
				if d := used[a]; len(d) > 0 && slices.Max(d) >= lately {
					there[UsedPrefix+string(a)] = 1
				}
			}
		}
		if act, err = activityOf(ctx, tx, t.ID, days, used); err != nil {
			return err
		}
		var shops int64
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM storefronts WHERE tenant_id = $1 AND status = 'published'`, t.ID).Scan(&shops); err != nil {
			return err
		}
		there[Shops] = shops
		return nil
	})
	return days, there, act, err
}

// Business is what one business did, by day, from one time to another: what
// the totals add up. A day or a figure with nothing is absent.
func Business(ctx context.Context, tx pgx.Tx, id uuid.UUID, from, to time.Time) (map[string]Figures, error) {
	out := map[string]Figures{}
	at := func(day string) Figures {
		if out[day] == nil {
			out[day] = Figures{}
		}
		return out[day]
	}
	sold, err := sales.ByDay(ctx, tx, id, from, to, sales.Everything)
	if err != nil {
		return nil, err
	}
	for d, s := range sold {
		f := at(d)
		f[SalesKobo], f[Orders], f[OrdersKobo] = s.Kobo, s.Orders, s.OrdersKobo
	}
	if err := wallet(ctx, tx, id, from, to, out, WalletIn, WalletInKobo, WalletOut, WalletOutKobo); err != nil {
		return nil, err
	}
	first, last := from.In(lagos).Format(dayFormat), to.In(lagos).AddDate(0, 0, -1).Format(dayFormat)
	for _, q := range []struct {
		figure, sql string
		args        []any
	}{
		{Runs, `SELECT day::text, sum(runs_started)::bigint FROM tenant_usage WHERE tenant_id = $1 AND day BETWEEN $2::date AND $3::date GROUP BY day`, []any{id, first, last}},
		{RunsFailed, `SELECT (started_at AT TIME ZONE 'UTC')::date::text, count(*) FROM runs WHERE tenant_id = $1 AND status = 'failed'
			AND started_at >= GREATEST($2::date, $3::date - 1)::timestamp AT TIME ZONE 'UTC' AND started_at < ($3::date + 1)::timestamp AT TIME ZONE 'UTC' GROUP BY 1`, []any{id, first, last}},
		{AITokens, `SELECT (created_at AT TIME ZONE 'Africa/Lagos')::date::text, sum(total_tokens)::bigint FROM ai_interactions
			WHERE tenant_id = $1 AND created_at >= $2 AND created_at < $3 GROUP BY 1`, []any{id, from, to}},
		{RevenueKobo, `SELECT (paid_at AT TIME ZONE 'Africa/Lagos')::date::text, sum(total_kobo)::bigint FROM invoices
			WHERE tenant_id = $1 AND status = 'paid' AND paid_at >= $2 AND paid_at < $3 GROUP BY 1`, []any{id, from, to}},
	} {
		if err := scan(ctx, tx, q.sql, q.args, func(d string, n int64) { at(d)[q.figure] = n }); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func scan(ctx context.Context, tx pgx.Tx, sql string, args []any, each func(day string, n int64)) error {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return err
	}
	var d string
	var n int64
	_, err = pgx.ForEachRow(rows, []any{&d, &n}, func() error { each(d, n); return nil })
	return err
}

// wallet adds a Taskiem wallet's money in and out by day to out, each
// movement once, unless it failed or was sent back.
func wallet(ctx context.Context, tx pgx.Tx, id uuid.UUID, from, to time.Time, out map[string]Figures, in, inKobo, paid, paidKobo string) error {
	rows, err := tx.Query(ctx, `SELECT (at AT TIME ZONE 'Africa/Lagos')::date::text,
		count(*) FILTER (WHERE direction = 'in'), COALESCE(sum(amount_kobo) FILTER (WHERE direction = 'in'), 0)::bigint,
		count(*) FILTER (WHERE direction = 'out'), COALESCE(sum(amount_kobo) FILTER (WHERE direction = 'out'), 0)::bigint
		FROM (`+moneylog.WalletMovementsSQL+`) m WHERE at >= $3 AND at < $4 GROUP BY 1`, id, moneylog.WalletChannel, from, to)
	if err != nil {
		return err
	}
	var d string
	var nIn, kIn, nOut, kOut int64
	_, err = pgx.ForEachRow(rows, []any{&d, &nIn, &kIn, &nOut, &kOut}, func() error {
		if out[d] == nil {
			out[d] = Figures{}
		}
		for k, v := range map[string]int64{in: nIn, inKobo: kIn, paid: nOut, paidKobo: kOut} {
			if k != "" {
				out[d][k] = v
			}
		}
		return nil
	})
	return err
}

// people adds the accounts made each day, and how many there are.
func (c *Counter) people(ctx context.Context, from time.Time, byDay map[string]Figures, levels Figures) error {
	rows, err := c.Pool.Query(ctx, `SELECT COALESCE(day::text, ''), n FROM taskiem_totals_people($1::date)`, from.Format(dayFormat))
	if err != nil {
		return err
	}
	var d string
	var n int64
	_, err = pgx.ForEachRow(rows, []any{&d, &n}, func() error {
		if d == "" {
			levels[People] = n
		} else if day, ok := byDay[d]; ok {
			day[NewPeople] = n
		}
		return nil
	})
	return err
}

func (c *Counter) write(ctx context.Context, today string, byDay map[string]Figures, levels Figures, did []activity, counted, missed int) error {
	return pgx.BeginFunc(ctx, c.Pool, func(tx pgx.Tx) error {
		for _, d := range slices.Sorted(maps.Keys(byDay)) {
			f := byDay[d]
			raw, err := json.Marshal(f)
			if err != nil {
				return err
			}
			var there []byte
			if d == today {
				if there, err = json.Marshal(levels); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(ctx, `SELECT taskiem_totals_put($1::date, $2, $3, $4, $5)`, d, raw, there, counted, missed); err != nil {
				return err
			}
		}
		for some := range slices.Chunk(did, 500) {
			raw, err := json.Marshal(some)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `SELECT taskiem_totals_activity_put($1)`, raw); err != nil {
				return err
			}
		}
		return nil
	})
}

// Day is one day's totals.
type Day struct {
	Day string `json:"day"`
	// Flows is what happened that day. Levels is what there was at its last
	// count, nil for a day before the job first ran.
	Flows  Figures `json:"flows"`
	Levels Figures `json:"levels"`
	// Counted is businesses and money spaces read; Missed those that could
	// not be, which the figures leave out.
	Counted   int       `json:"counted"`
	Missed    int       `json:"missed"`
	CountedAt time.Time `json:"counted_at"`
}

// Read is the days from one to another (2006-01-02), oldest first; a day
// never counted is absent.
func Read(ctx context.Context, pool *pgxpool.Pool, from, to string) ([]Day, error) {
	rows, err := pool.Query(ctx, `SELECT day::text, flows, levels, counted, missed, counted_at FROM taskiem_ops_totals($1::date, $2::date)`, from, to)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Day, error) {
		var d Day
		var flows, levels []byte
		if err := r.Scan(&d.Day, &flows, &levels, &d.Counted, &d.Missed, &d.CountedAt); err != nil {
			return d, err
		}
		if err := json.Unmarshal(flows, &d.Flows); err != nil {
			return d, err
		}
		if levels == nil {
			return d, nil
		}
		return d, json.Unmarshal(levels, &d.Levels)
	})
}
