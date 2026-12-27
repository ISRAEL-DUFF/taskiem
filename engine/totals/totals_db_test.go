package totals_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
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
	for i, of := range []*uuid.UUID{&taken, nil} {
		w.exec(`INSERT INTO customer_invoices (id, tenant_id, number, status, customer, subject_id, lines, total_kobo, connection, fee_paid_by, allow_part_payments, page_token_hash, page_token, created_by, sent_at, order_id)
			VALUES (gen_random_uuid(), $1, $2, 'sent', '{}', 'x', '[]', 10000, 'main', 'business', false, sha256(convert_to($2, 'UTF8')), '{}', 'x', '2027-03-09T23:16:00Z', $3)`, shop, []string{"A", "B"}[i], of)
	}
	w.exec(`INSERT INTO stock_sales (id, tenant_id, reference, lines, amount_kobo, paid_how, status, actor, key, sold_at)
		SELECT gen_random_uuid(), $1, 'S-' || lpad(n::text, 6, '0'), '[{}]', 100, 'transfer', 'waiting', 'x', n::text, '2027-03-08T12:00:00Z' FROM generate_series(1, 600) n`, shop)

	w.exec(`INSERT INTO tenant_usage (tenant_id, day, runs_started) VALUES ($1, '2027-03-09', 4), ($2, '2027-03-09', 6)`, shop, quiet)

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
		totals.SalesKobo: 205_00, totals.Runs: 0, totals.RunsFailed: 0, totals.WalletIn: 1, totals.WalletInKobo: 500_00, totals.WalletOut: 1, totals.WalletOutKobo: 200_00,
		totals.PersonalInKobo: 25_00, totals.PersonalOutKobo: 0})
	w.want("10th", d.Levels, map[string]int64{totals.Businesses: 3, totals.Suspended: 1, totals.Active30: 3, totals.Spaces: 1, totals.Shops: 0,
		totals.PlanPrefix + "self_hosted": 3, totals.AreaPrefix + "orders": 2})
	if d.Levels[totals.People] == 0 || d.Counted != 5 || d.Missed != 0 {
		t.Errorf("people %d, counted %d, missed %d", d.Levels[totals.People], d.Counted, d.Missed)
	}
	d = w.day("2027-03-09")
	w.want("9th", d.Flows, map[string]int64{totals.Orders: 1, totals.SalesKobo: 40_00, totals.Runs: 10, totals.Active: 2})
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
	w.want("10th, a day on", d.Flows, map[string]int64{totals.Orders: 1, totals.SalesKobo: 200_00, totals.Active: 1, totals.NewBusinesses: 1})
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

func TestTotalsAreReadOnlyThroughTheirFunction(t *testing.T) {
	d := dbtest.New(t)
	for _, q := range []string{`SELECT 1 FROM platform_totals`, `INSERT INTO platform_totals (day, counted, missed) VALUES ('2027-01-01', 0, 0)`} {
		if _, err := d.App.Exec(context.Background(), q); err == nil {
			t.Errorf("the app ran %s", q)
		}
	}
}
