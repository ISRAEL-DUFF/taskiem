package totals_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/totals"
)

type world struct {
	*testing.T
	d   *dbtest.DB
	c   *totals.Counter
	now time.Time
}

func newWorld(t *testing.T) *world {
	// 23:30 UTC on 9 March: already the 10th in Lagos.
	w := &world{T: t, d: dbtest.New(t), now: time.Date(2027, 3, 9, 23, 30, 0, 0, time.UTC)}
	w.c = &totals.Counter{Pool: w.d.App, Clock: func() time.Time { return w.now }}
	w.exec(`UPDATE users SET created_at = '2020-01-01'`)
	return w
}

func (w *world) exec(sql string, args ...any) {
	w.Helper()
	if _, err := w.d.Admin.Exec(context.Background(), sql, args...); err != nil {
		w.Fatalf("%s: %v", sql, err)
	}
}

func (w *world) tenant(kind string, created string) uuid.UUID {
	w.Helper()
	id := w.d.SeedTenant(w.T, nil).ID
	w.exec(`UPDATE tenants SET kind = $2, created_at = $3::timestamptz WHERE id = $1`, id, kind, created)
	return id
}

func (w *world) order(tenant uuid.UUID, status string, kobo int64, decided string) uuid.UUID {
	w.Helper()
	id := uuid.New()
	w.exec(`INSERT INTO storefront_orders (id, tenant_id, kind, reference, status_hash, status, customer, subject_id, total_kobo, payment, decided_at)
		VALUES ($1, $2, 'chat', $3::text, sha256(convert_to($3::text, 'UTF8')), $4, '{}', 'x', $5, 'none', $6::timestamptz)`, id, tenant, "R-"+id.String()[:8], status, kobo, decided)
	return id
}

func (w *world) invoice(tenant uuid.UUID, number string, of *uuid.UUID) {
	w.Helper()
	w.exec(`INSERT INTO customer_invoices (id, tenant_id, number, status, customer, subject_id, lines, total_kobo, connection, fee_paid_by, allow_part_payments, page_token_hash, page_token, created_by, sent_at, order_id)
			VALUES (gen_random_uuid(), $1, $2, 'sent', '{}', 'x', '[]', 10000, 'main', 'business', false, sha256(convert_to($2, 'UTF8')), '{}', 'x', '2027-03-09T23:16:00Z', $3)`, tenant, number, of)
}

func (w *world) money(tenant uuid.UUID, direction, kind, status string, kobo int64, at string, corrects *uuid.UUID) uuid.UUID {
	w.Helper()
	id := uuid.New()
	w.exec(`INSERT INTO money_entries (id, tenant_id, entry_key, occurred_at, direction, kind, amount_kobo, currency, status, channel, reference, source, corrects)
		VALUES ($1::uuid, $2, $1::uuid::text, $3::timestamptz, $4, $5, $6, 'NGN', $7, 'iswallet/taskiem', $1::uuid::text, 'event', $8)`, id, tenant, at, direction, kind, kobo, status, corrects)
	return id
}

func (w *world) day(day string) totals.Day {
	w.Helper()
	list, err := totals.Read(context.Background(), w.d.App, day, day)
	if err != nil || len(list) != 1 {
		w.Fatalf("%s: %v %v", day, list, err)
	}
	return list[0]
}

func (w *world) want(day string, got totals.Figures, want map[string]int64) {
	w.Helper()
	for k, v := range want {
		if n, ok := got[k]; !ok || n != v {
			w.Errorf("%s %s = %d (%v), want %d", day, k, n, ok, v)
		}
	}
}

func TestTotalsAddUpEveryBusiness(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	shop := w.tenant("business", "2027-03-09T23:10:00Z") // the 10th in Lagos
	other := w.tenant("business", "2026-01-01T00:00:00Z")
	closed := w.tenant("business", "2026-01-01T00:00:00Z")
	quiet := w.tenant("workflows", "2026-01-01T00:00:00Z")
	space := w.tenant("personal", "2027-03-09T23:10:00Z")
	w.exec(`UPDATE tenants SET status = 'deleted' WHERE id = $1`, closed)
	w.exec(`UPDATE tenants SET status = 'suspended' WHERE id = $1`, quiet)
	w.exec(`INSERT INTO business_areas (tenant_id, area, enabled, updated_by) SELECT $1, unnest(ARRAY['storefront','orders','stock','money','links']), false, 'x'
		ON CONFLICT (tenant_id, area) DO UPDATE SET enabled = false`, quiet)

	// Late on the 9th in UTC is the 10th in Lagos.
	taken := w.order(shop, "accepted", 100_00, "2027-03-09T23:15:00Z")
	w.order(shop, "accepted", 40_00, "2027-03-09T22:15:00Z")
	w.order(shop, "declined", 7_00, "2027-03-09T23:15:00Z")
	w.order(other, "completed", 5_00, "2027-03-09T23:20:00Z")
	w.order(closed, "completed", 3_00, "2027-02-01T10:00:00Z")
	// An invoice made for the order is that sale; another is one of its own.
	w.invoice(shop, "A", &taken)
	w.invoice(shop, "B", nil)
	w.exec(`INSERT INTO stock_sales (id, tenant_id, reference, lines, amount_kobo, paid_how, status, actor, key, sold_at)
		SELECT gen_random_uuid(), $1, 'S-' || lpad(n::text, 6, '0'), '[{}]', 100, 'transfer', 'waiting', 'x', n::text, '2027-03-08T12:00:00Z' FROM generate_series(1, 600) n`, shop)

	w.exec(`INSERT INTO tenant_usage (tenant_id, day, runs_started) VALUES ($1, '2027-03-09', 4), ($2, '2027-03-09', 6)`, shop, quiet)

	w.exec(`SELECT taskiem_put_plan('{"id":"starter","name":"S","tier":"starter","monthly_kobo":1000,"annual_kobo":10000,"limits":{},"features":{},"partner":{},"overage":{},"public":true,"active":true,"sort":1}', 'x')`)
	for i, state := range []string{"paid", "open"} {
		w.exec(`INSERT INTO invoices (id, tenant_id, number, kind, plan_id, billing_interval, bill_to, meta, period_start, period_end, currency, lines, subtotal_kobo, vat_rate_bp, vat_kobo, total_kobo, status, issued_at, due_at, paid_at)
			VALUES (gen_random_uuid(), $1, $2, 'subscription', 'starter', 'monthly', '{}', '{}', now(), now(), 'NGN', '[]', 1000, 750, 75, 1075, $3::text, now(), now(), CASE WHEN $3::text = 'paid' THEN timestamptz '2027-03-09T23:20:00Z' END)`,
			other, []string{"TKM-1", "TKM-2"}[i], state)
	}

	in := "2027-03-09T23:20:00Z"
	w.money(shop, "in", "account_credit", "settled", 500_00, in, nil)
	went := w.money(shop, "out", "payout", "pending", 200_00, in, nil)
	w.money(shop, "out", "payout", "settled", 200_00, in, &went)
	bounced := w.money(shop, "out", "payout", "pending", 90_00, in, nil)
	w.money(shop, "out", "payout", "failed", 90_00, in, &bounced)
	w.money(space, "in", "account_credit", "settled", 25_00, in, nil)

	w.exec(`INSERT INTO users (id, email, name, status, created_at) VALUES (gen_random_uuid(), 'new@x.test', 'N', 'active', '2027-03-09T23:01:00Z'),
		(gen_random_uuid(), 'off@x.test', 'O', 'disabled', '2027-03-09T23:01:00Z')`)

	if err := w.c.Count(ctx); err != nil {
		t.Fatal(err)
	}
	d := w.day("2027-03-10")
	w.want("10th", d.Flows, map[string]int64{totals.NewBusinesses: 1, totals.Active: 2, totals.NewPeople: 2, totals.Orders: 2, totals.OrdersKobo: 105_00,
		totals.SalesKobo: 205_00, totals.Runs: 0, totals.RunsFailed: 0, totals.RevenueKobo: 1075, totals.WalletIn: 1, totals.WalletInKobo: 500_00, totals.WalletOut: 1, totals.WalletOutKobo: 200_00,
		totals.PersonalInKobo: 25_00, totals.PersonalOutKobo: 0})
	w.want("10th", d.Levels, map[string]int64{totals.Businesses: 3, totals.Suspended: 1, totals.Active30: 3, totals.Spaces: 1, totals.Shops: 0,
		totals.PlanPrefix + "self_hosted": 3, totals.AreaPrefix + "orders": 2})
	if d.Levels[totals.People] == 0 || d.Counted != 5 || d.Missed != 0 {
		t.Errorf("people %d, counted %d, missed %d", d.Levels[totals.People], d.Counted, d.Missed)
	}
	d = w.day("2027-03-09")
	w.want("9th", d.Flows, map[string]int64{totals.Orders: 1, totals.SalesKobo: 40_00, totals.Runs: 10, totals.Active: 2, totals.RevenueKobo: 0})
	if d.Levels != nil {
		t.Errorf("what there was on a day not counted: %v", d.Levels)
	}
	w.want("8th", w.day("2027-03-08").Flows, map[string]int64{totals.SalesKobo: 600_00, totals.Orders: 0})
	w.want("a business closed since", w.day("2027-02-01").Flows, map[string]int64{totals.Orders: 1, totals.SalesKobo: 3_00, totals.Active: 1})
	if list, err := totals.Read(ctx, w.d.App, "2027-01-01", "2027-12-31"); err != nil || len(list) != totals.Days || list[0].Day != "2027-01-08" {
		t.Errorf("%d days from %v: %v", len(list), list[0].Day, err)
	}

	// Counted again, nothing doubles; the next day, an order cancelled since
	// comes off the day it was accepted, and what there was stays.
	w.now = w.now.Add(24 * time.Hour)
	w.exec(`UPDATE storefront_orders SET status = 'cancelled' WHERE tenant_id = $1`, other)
	w.exec(`UPDATE tenants SET status = 'deleted' WHERE id = $1`, other)
	for range 2 {
		if err := w.c.Count(ctx); err != nil {
			t.Fatal(err)
		}
	}
	d = w.day("2027-03-10")
	// Accepting it was still something the business did that day.
	w.want("10th, a day on", d.Flows, map[string]int64{totals.Orders: 1, totals.SalesKobo: 200_00, totals.Active: 2, totals.NewBusinesses: 1})
	w.want("10th, a day on", d.Levels, map[string]int64{totals.Businesses: 3})
	w.want("11th", w.day("2027-03-11").Levels, map[string]int64{totals.Businesses: 2})
}

func TestTotalsSayWhoWasMissed(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	a, b := w.tenant("business", "2026-01-01T00:00:00Z"), w.tenant("business", "2026-01-01T00:00:00Z")
	w.order(a, "accepted", 5_00, "2027-03-10T08:00:00Z")
	w.now = time.Date(2027, 3, 10, 12, 0, 0, 0, time.UTC)
	for range 2 { // more than a number holds: this business cannot be added up
		w.money(b, "in", "account_credit", "settled", 9e18, "2027-03-10T08:00:00Z", nil)
	}
	err := w.c.Count(ctx)
	if err == nil || !strings.Contains(err.Error(), b.String()) || strings.Contains(err.Error(), a.String()) {
		t.Fatalf("the business that could not be read: %v", err)
	}
	d := w.day("2027-03-10")
	w.want("the rest", d.Flows, map[string]int64{totals.SalesKobo: 5_00, totals.Orders: 1})
	if d.Counted != 1 || d.Missed != 1 {
		t.Errorf("counted %d, missed %d", d.Counted, d.Missed)
	}
}

// An order cancelled after its invoice was made is no sale: the invoice it
// leaves behind does not count in its place.
func TestTotalsAnInvoicedOrderCancelled(t *testing.T) {
	w := newWorld(t)
	shop := w.tenant("business", "2026-01-01T00:00:00Z")
	order := w.order(shop, "cancelled", 100_00, "2027-03-09T12:00:00Z")
	w.invoice(shop, "A", &order)
	if err := w.c.Count(context.Background()); err != nil {
		t.Fatal(err)
	}
	w.want("9th", w.day("2027-03-09").Flows, map[string]int64{totals.SalesKobo: 0, totals.Orders: 0})
	w.want("10th", w.day("2027-03-10").Flows, map[string]int64{totals.SalesKobo: 0, totals.Orders: 0})
}

// A transfer into a customer's own account number that the bank took back
// names the credit, not the entry.
func TestTotalsACreditTakenBack(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	shop := w.tenant("business", "2026-01-01T00:00:00Z")
	heard := func(event string, fields map[string]any) {
		t.Helper()
		e, ok := moneylog.FromEvent(moneylog.WalletChannel, event, fields)
		if !ok {
			t.Fatal(event)
		}
		if _, _, err := (&moneylog.Log{Pool: w.d.App}).Record(ctx, shop, e); err != nil {
			t.Fatal(err)
		}
	}
	for _, credit := range []string{"C1", "C2", "C3"} {
		heard("virtual_account.credited", map[string]any{"reference": "VA1", "credit_id": credit, "amount_kobo": 500_00.0, "occurred_at": "2027-03-09T12:00:00Z"})
	}
	heard("payment.returned", map[string]any{"payment_id": "C1", "reason": "late"})
	heard("payment.returned", map[string]any{"payment_id": "VA1", "credit_id": "C3", "reason": "late"})
	if err := w.c.Count(ctx); err != nil {
		t.Fatal(err)
	}
	w.want("9th", w.day("2027-03-09").Flows, map[string]int64{totals.WalletIn: 1, totals.WalletInKobo: 500_00})
}

func TestTotalsTwoSchedulers(t *testing.T) {
	w := newWorld(t)
	for range 5 {
		w.tenant("business", "2026-01-01T00:00:00Z")
	}
	var wg sync.WaitGroup
	for range 20 {
		for range 2 {
			wg.Go(func() {
				if err := w.c.Count(context.Background()); err != nil && !errors.Is(err, totals.ErrElsewhere) {
					t.Error(err)
				}
			})
		}
		wg.Wait()
	}
	if d := w.day("2027-03-10"); d.Counted != 5 {
		t.Errorf("counted %d", d.Counted)
	}
}

// One that hangs elsewhere raises the alarm: a scheduler that left the count
// to it does not say it was done.
func TestTotalsLeftToAnotherIsNoRound(t *testing.T) {
	w := newWorld(t)
	jobwatch.Began(context.Background(), w.d.App, nil, jobwatch.Totals)
	w.exec(`UPDATE background_jobs SET last_ok_at = '2020-01-01'`)
	ctx, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	conn, err := w.d.Admin.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock(hashtextextended('taskiem platform totals', 0))`); err != nil {
		t.Fatal(err)
	}
	_ = w.c.Run(ctx)
	var rounds int
	if err := w.d.Admin.QueryRow(context.Background(), `SELECT count(*) FROM background_jobs WHERE last_ok_at > '2020-01-01'`).Scan(&rounds); err != nil || rounds != 0 {
		t.Errorf("a round nobody finished is written down: %d (%v)", rounds, err)
	}
}

// A round that could read fewer businesses leaves the figures of a fuller
// one, for a day.
func TestTotalsAWorseRound(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	a := w.tenant("business", "2026-01-01T00:00:00Z")
	w.order(a, "accepted", 5_00, "2027-03-09T08:00:00Z")
	if err := w.c.Count(ctx); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		w.money(a, "in", "account_credit", "settled", 9e18, "2027-03-09T08:00:00Z", nil)
	}
	if err := w.c.Count(ctx); err == nil {
		t.Fatal("it was read")
	}
	if d := w.day("2027-03-09"); d.Flows[totals.SalesKobo] != 5_00 || d.Missed != 0 {
		t.Errorf("after an hour's trouble: %v, missed %d", d.Flows, d.Missed)
	}
	w.exec(`UPDATE platform_totals SET counted_at = now() - interval '25 hours'`)
	if err := w.c.Count(ctx); err == nil {
		t.Fatal("it was read")
	}
	if d := w.day("2027-03-09"); d.Flows[totals.SalesKobo] != 0 || d.Missed != 1 {
		t.Errorf("after a day of it: %v, missed %d", d.Flows, d.Missed)
	}
}

func TestTotalsLeaveOutTaskiemsOwn(t *testing.T) {
	w := newWorld(t)
	w.tenant("business", "2026-01-01T00:00:00Z")
	agent, probed := w.tenant("business", "2026-01-01T00:00:00Z"), w.tenant("business", "2026-01-01T00:00:00Z")
	w.exec(`INSERT INTO users (id, email, name, status) VALUES (gen_random_uuid(), 'agent@x.test', 'A', 'active')`)
	w.exec(`INSERT INTO agents (id, user_id, workspace_id, code, name, phone, region, status, checks, registered_by)
		SELECT gen_random_uuid(), (SELECT id FROM users LIMIT 1), $1, 'AG-ABCDE', 'A', '+2348030000001', 'Lagos', 'active', '{}', 'x'`, agent)
	w.exec(`INSERT INTO workflows (id, tenant_id, name, created_by) SELECT gen_random_uuid(), $1, 'taskiem-canary', id FROM users LIMIT 1`, probed)
	if err := w.c.Count(context.Background()); err != nil {
		t.Fatal(err)
	}
	d := w.day("2027-03-10")
	w.want("10th", d.Levels, map[string]int64{totals.Businesses: 1})
	if d.Counted != 1 {
		t.Errorf("counted %d", d.Counted)
	}
}

func TestTotalsAreReadOnlyThroughTheirFunction(t *testing.T) {
	d := dbtest.New(t)
	for _, q := range []string{`SELECT 1 FROM platform_totals`, `INSERT INTO platform_totals (day, counted, missed) VALUES ('2027-01-01', 0, 0)`} {
		if _, err := d.App.Exec(context.Background(), q); err == nil {
			t.Errorf("the app ran %s", q)
		}
	}
}

// A business's own row: the days it did anything, the parts it used, and
// when its trial began and it first paid; staff read trials by month and
// who has gone quiet.
func TestTotalsActivityOfABusiness(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	w.now = time.Now()
	at := func(daysAgo int) string { return w.now.AddDate(0, 0, -daysAgo).UTC().Format(time.RFC3339) }
	quiet, busy, unanswered := w.tenant("business", at(90)), w.tenant("business", at(90)), w.tenant("business", at(90))
	for _, d := range []int{50, 40, 20} {
		w.order(quiet, "accepted", 1000, at(d))
	}
	for _, d := range []int{50, 40, 2} {
		w.order(busy, "accepted", 1000, at(d))
	}
	// Customers still order from one that answers nobody.
	for _, d := range []int{50, 40, 30} {
		w.order(unanswered, "accepted", 1000, at(d))
	}
	w.order(unanswered, "received", 0, at(1))
	// Orders from a shop page, without the page.
	w.exec(`ALTER TABLE storefront_orders DROP CONSTRAINT storefront_orders_trade, DISABLE TRIGGER USER`)
	w.exec(`UPDATE storefront_orders SET kind = 'order', created_at = decided_at, decided_at = CASE status WHEN 'received' THEN NULL ELSE decided_at END WHERE tenant_id = $1 OR status = 'received'`, quiet)
	for i, id := range []uuid.UUID{quiet, busy, unanswered} {
		state, end := []string{"past_due", "active", "trial"}[i], []string{at(60), at(-20), at(-5)}[i]
		w.exec(`INSERT INTO plans (id, name, tier, monthly_kobo, annual_kobo, updated_by) VALUES ('starter', 'Starter', 'starter', 100, 1000, 'test') ON CONFLICT DO NOTHING`)
		w.exec(`INSERT INTO subscriptions (tenant_id, plan_id, status, period_start, period_end, trial_end, created_at, updated_by)
			VALUES ($1, 'starter', $2, now() - interval '100 days', $3::timestamptz, $3::timestamptz, $4::timestamptz, 'test')`, id, state, end, at(1))
	}
	for i, kobo := range []int{0, 5000} { // one all of credit, and one paid
		w.exec(`INSERT INTO invoices (id, tenant_id, number, kind, plan_id, billing_interval, period_start, period_end, lines, subtotal_kobo, vat_rate_bp, vat_kobo, total_kobo, status, issued_at, due_at, paid_at)
			VALUES (gen_random_uuid(), $1, $2, 'subscription', 'starter', 'monthly', now(), now(), '[]', $3::bigint, 0, 0, $3::bigint, 'paid', now(), now(), $4::timestamptz)`, busy, "T-"+uuid.NewString()[:8], kobo, at(30-i*20))
	}
	// A school that takes fees and marks scores, and nothing else.
	school := w.tenant("business", at(90))
	w.exec(`ALTER TABLE school_receipts DISABLE TRIGGER ALL`)
	for i, d := range []int{45, 31, 30, 16} {
		w.exec(`INSERT INTO school_receipts (id, tenant_id, number, term_id, student_id, class_id, invoice_id, part_id, amount_kobo, balance_after_kobo, how, paid_at, token_hash, token, issued_by, issued_at)
			SELECT gen_random_uuid(), $1, 'RCT-2026T1-000' || $2::int, x, x, x, x, x, 1000, 0, 'exact', now(), sha256(convert_to(x::text, 'UTF8')), '{}', 't', $3::timestamptz FROM gen_random_uuid() x`, school, i, at(d))
	}
	if err := w.c.Count(ctx); err != nil {
		t.Fatal(err)
	}
	var days int
	var last, paid string
	var used []string
	read := func(id uuid.UUID) {
		t.Helper()
		if err := w.d.Admin.QueryRow(ctx, `SELECT active_days, last_day::text, used, COALESCE(first_paid::text, '') FROM tenant_activity WHERE tenant_id = $1`, id).Scan(&days, &last, &used, &paid); err != nil {
			t.Fatal(err)
		}
	}
	lagosDay := func(ago int) string {
		return w.now.In(time.FixedZone("WAT", 3600)).AddDate(0, 0, -ago).Format("2006-01-02")
	}
	if read(quiet); days != 3 || last != lagosDay(20) || strings.Join(used, ",") != "storefront,orders" || paid != "" {
		t.Errorf("quiet: %d %s %v %q", days, last, used, paid)
	}
	if read(busy); days != 3 || last != lagosDay(2) || paid != lagosDay(10) {
		t.Errorf("busy: %d %s %q", days, last, paid)
	}
	if read(unanswered); last != lagosDay(30) {
		t.Errorf("one that answers nobody: %s", last)
	}
	if read(school); days != 4 || last != lagosDay(16) || strings.Join(used, ",") != "schools" {
		t.Errorf("a school: %d %s %v", days, last, used)
	}
	if d := w.day(lagosDay(31)); d.Flows[totals.Active] != 1 {
		t.Errorf("a day a school took fees: %v", d.Flows)
	}
	d := w.day(lagosDay(0))
	if d.Levels["used.orders"] != 2 || d.Levels["used.storefront"] != 2 || d.Levels["area.orders"] < 3 {
		t.Errorf("used: %v", d.Levels)
	}
}
