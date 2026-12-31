package api_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/ops"
)

// Home's totals are sums of full days against as many before them, and a
// figure missing on one of its days is not half summed.
func TestHomeTotals(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	reader, _ := enrolOperator(t, w, "reader@taskiem.test", ops.ReadOnly)

	if r := reader.must(200, "GET", "/v1/ops/home/totals", nil); r["counted_at"] != nil || r["levels"] != nil || r["days"] != 30.0 || r["late"] != false {
		t.Errorf("before the first count: %v", r)
	}
	reader.must(400, "GET", "/v1/ops/home/totals?days=9", nil)

	// 61 days: 10 orders a day in the last 7 full ones, 4 before; failed
	// runs counted on the last 8 only.
	lagos := time.FixedZone("WAT", 3600)
	day := func(ago int) string { return time.Now().In(lagos).AddDate(0, 0, -ago).Format("2006-01-02") }
	exec(`INSERT INTO platform_totals (day, flows, levels, counted_at, counted, missed)
		SELECT $1::date - n, jsonb_build_object('orders', CASE WHEN n BETWEEN 1 AND 7 THEN 10 ELSE 4 END, 'businesses_active', 2)
		       || CASE WHEN n <= 8 THEN '{"runs_failed": 1}' ELSE '{}' END::jsonb,
		       CASE WHEN n <= 7 THEN jsonb_build_object('businesses', 20 - n) END, ($1::date - n + 1)::timestamp AT TIME ZONE 'Africa/Lagos' + interval '1 hour' * CASE WHEN n = 0 THEN -24 ELSE 1 END, 5, CASE WHEN n = 0 THEN 2 ELSE 0 END
		  FROM generate_series(0, 61) n`, day(0))
	r := reader.must(200, "GET", "/v1/ops/home/totals?days=7", nil)
	of := func(k, f string) any {
		m, _ := r[k].(map[string]any)
		return m[f]
	}
	if of("sums", "orders") != 70.0 || of("before", "orders") != 28.0 || of("today", "orders") != 4.0 {
		t.Errorf("orders %v against %v, today %v", of("sums", "orders"), of("before", "orders"), of("today", "orders"))
	}
	if of("sums", "runs_failed") != 7.0 || of("before", "runs_failed") != nil || of("sums", "businesses_active") != nil {
		t.Errorf("sums %v before %v", r["sums"], r["before"])
	}
	if of("levels", "businesses") != 20.0 || of("levels_then", "businesses") != 13.0 || r["missed"] != 2.0 {
		t.Errorf("levels %v then %v, missed %v", r["levels"], r["levels_then"], r["missed"])
	}
	series := r["series"].([]any)
	if len(series) != 7 || series[0].(map[string]any)["day"] != day(7) || series[6].(map[string]any)["day"] != day(1) || r["from"] != day(7) || r["before_from"] != day(14) || r["before_to"] != day(8) {
		t.Errorf("days: %v", r)
	}
	r = reader.must(200, "GET", "/v1/ops/home/totals", nil)
	if of("sums", "orders") != 162.0 || of("before", "orders") != 120.0 || of("levels", "businesses") != 20.0 || r["levels_then"] != nil {
		t.Errorf("30 days: %v %v %v", r["sums"], r["before"], r["levels_then"])
	}

	// A day never counted: its period has no sums. And an old count is said.
	exec(`DELETE FROM platform_totals WHERE day = $1::date`, day(3))
	exec(`UPDATE platform_totals SET counted_at = now() - interval '4 hours' WHERE day = $1::date`, day(0))
	r = reader.must(200, "GET", "/v1/ops/home/totals?days=7", nil)
	series = r["series"].([]any)
	if of("sums", "orders") != nil || of("before", "orders") != 28.0 || r["late"] != true || len(series) != 7 || len(series[4].(map[string]any)["figures"].(map[string]any)) != 0 {
		t.Errorf("a day is missing: %v", r)
	}

	// Yesterday counted for some of its hours only is not a day yet.
	exec(`INSERT INTO platform_totals (day, flows, counted, missed, counted_at) VALUES ($1::date, '{"orders": 10}', 5, 0, now())`, day(3))
	exec(`UPDATE platform_totals SET counted_at = counted_at - interval '3 hours' WHERE day = $1::date`, day(1))
	r = reader.must(200, "GET", "/v1/ops/home/totals?days=7", nil)
	if r["to"] != day(2) || r["from"] != day(8) || of("sums", "orders") != 64.0 || of("before", "orders") != 28.0 {
		t.Errorf("a day not over when counted: %v", r)
	}
}

// Each role is told what waits for it, and of nothing else.
func TestHomeNeeds(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	cfg, err := billing.LoadConfig("../deploy/plans.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := billing.Store(ctx, w.env.DB.App, cfg, "test"); err != nil {
		t.Fatal(err)
	}
	names := []string{"Unpaid", "Ending", "Stuck", "Busy", "New", "Parent", "Ran"}
	id := map[string]any{}
	for i, n := range names {
		id[n] = tenantOf(t, w.tenant(t, n+" Ltd", fmt.Sprintf("o%d@x.test", i)))
	}
	exec(`UPDATE tenants SET created_at = now() - interval '5 days' WHERE id <> $1`, id["New"])
	sub := func(n, status, end string) {
		t.Helper()
		exec(`INSERT INTO subscriptions (tenant_id, plan_id, status, period_start, period_end, trial_end, updated_by)
			SELECT $1, 'shop', $2, now(), now() + $3::interval, now() + $3::interval, 'test'
			ON CONFLICT (tenant_id) DO UPDATE SET status = EXCLUDED.status, trial_end = EXCLUDED.trial_end`, id[n], status, end)
	}
	sub("Unpaid", "past_due", "20 days")
	sub("Ending", "trial", "6 days")
	sub("Stuck", "trial", "20 days")
	sub("New", "trial", "20 days")
	sub("Parent", "trial", "20 days") // a business under it trades
	sub("Ran", "trial", "20 days")    // its run's own record is gone
	sub("Busy", "trial", "20 days")
	id["Child"] = uuid.New()
	exec(`INSERT INTO tenants (id, name, plan_id, parent_id) SELECT $1, 'Child Ltd', plan_id, id FROM tenants WHERE id = $2`, id["Child"], id["Parent"])
	exec(`INSERT INTO tenant_usage (tenant_id, day, runs_started) VALUES ($1, '2026-01-01', 1)`, id["Ran"])
	for _, n := range []string{"Busy", "Ending", "Child"} {
		exec(`INSERT INTO storefront_orders (id, tenant_id, kind, reference, status_hash, status, customer, subject_id, total_kobo, payment)
			VALUES (gen_random_uuid(), $1, 'chat', 'R-' || $2, sha256(convert_to($2, 'UTF8')), 'received', '{}', 'x', 100, 'none')`, id[n], n)
	}
	exec(`SELECT taskiem_money_alarm_raise('charged_twice', 'x', NULL, 100, '{}')`)
	exec(`INSERT INTO page_reports (id, tenant_id, kind, site_id, reason, ip_hash) VALUES (gen_random_uuid(), $1, 'discover', $1, 'scam', sha256('x'))`, id["Busy"])

	owner, _ := enrolOperator(t, w, "owner@taskiem.test", ops.Owner)
	support, _ := enrolOperator(t, w, "support@taskiem.test", ops.Support)
	engineer, _ := enrolOperator(t, w, "engineer@taskiem.test", ops.Engineer)
	needs := func(c *opsClient) map[string]float64 {
		t.Helper()
		out := map[string]float64{}
		for _, n := range c.must(200, "GET", "/v1/ops/home/needs", nil)["needs"].([]any) {
			n := n.(map[string]any)
			out[n["key"].(string)] = n["count"].(float64)
		}
		return out
	}
	is := func(who string, got map[string]float64, want ...string) {
		t.Helper()
		keys := []string{}
		for k, n := range got {
			keys = append(keys, fmt.Sprintf("%s %v", k, n))
		}
		slices.Sort(keys)
		slices.Sort(want)
		if !slices.Equal(keys, want) {
			t.Errorf("%s is told of %q, want %q", who, keys, want)
		}
	}
	exec(`INSERT INTO operator_requests (kind, target, target_name, detail, reason, asked_by, expires_at) SELECT 'business.suspend', $1::text, 'Busy Ltd', '{}', 'Scam', id, now() + interval '1 day' FROM operators WHERE email = 'support@taskiem.test'`, id["Busy"])
	is("an Owner", needs(owner), "money_alarms 1", "no_spare 1", "page_reports 1", "requests 1", "trials_ending 1", "trials_stuck 1", "unpaid 1")
	is("Support", needs(support), "trials_ending 1", "trials_stuck 1", "unpaid 1") // not their own request
	is("an Engineer", needs(engineer))
	for role, want := range map[ops.Role][]string{
		ops.Finance:   {"money_alarms 1", "trials_ending 1", "trials_stuck 1", "unpaid 1"},
		ops.Moderator: {"page_reports 1", "requests 1"},
		ops.Content:   {"trials_ending 1", "trials_stuck 1"},
		ops.ReadOnly:  {},
	} {
		c, _ := enrolOperator(t, w, string(role)+"@taskiem.test", role)
		is(string(role), needs(c), want...)
	}

	// The lists a count leads to hold the same businesses.
	for filter, want := range map[string]string{"unpaid": "Unpaid Ltd", "ending": "Ending Ltd", "stuck": "Stuck Ltd"} {
		list := support.must(200, "GET", "/v1/ops/tenants?filter="+filter, nil)["tenants"].([]any)
		if len(list) != 1 || list[0].(map[string]any)["name"] != want {
			t.Errorf("%s: %v", filter, list)
		}
	}

	exec(`INSERT INTO background_jobs (job, last_ok_at) VALUES ('payouts', now() - interval '5 hours')`)
	is("an Engineer, a job stopped", needs(engineer), "jobs 1")

	// Work of their own that another must decide is not theirs to do; nor
	// is a connector, for one not on the reviewer list.
	exec(`INSERT INTO catalogue_reviewers (email, added_by) VALUES ('read_only@taskiem.test', 'cli:test')`)
	mod, _ := enrolOperator(t, w, "mod2@taskiem.test", ops.Moderator)
	owner2, _ := enrolOperator(t, w, "owner2@taskiem.test", ops.Owner)
	exec(`INSERT INTO data_requests (kind, contact, note, received_on, recorded_by) VALUES ('copy', 'a@x.test', 'x', current_date - 40, 'x'), ('copy', 'b@x.test', 'x', current_date - 25, 'x'), ('copy', 'c@x.test', 'x', current_date, 'x')`)
	exec(`INSERT INTO lawful_requests (id, authority, reference, legal_basis, scope_from, scope_to, received_at, recorded_by) VALUES (gen_random_uuid(), 'A', 'B', 'C', now() - interval '1 day', now(), now(), 'operator:owner@taskiem.test')`)
	exec(`WITH u AS (SELECT id FROM users LIMIT 1), m AS (INSERT INTO people_moderation (id, person_id, action, reason, operator) SELECT gen_random_uuid(), id, 'warn', 'Rude', 'operator:mod2@taskiem.test' FROM u RETURNING id, person_id)
		INSERT INTO people_appeals (id, action_id, person_id, text) SELECT gen_random_uuid(), id, person_id, 'It was not me' FROM m`)
	exec(`INSERT INTO explore_featured (id, business, until, created_by) VALUES (gen_random_uuid(), $1, now() + interval '3 days', 'x')`, id["Busy"])
	is("Support, data requests", needs(support), "data_requests 2", "trials_ending 1", "trials_stuck 1", "unpaid 1")
	is("the Owner who recorded the lawful request", needs(owner), "appeals 1", "data_requests 2", "featured_ending 1", "featured_hidden 1", "jobs 1", "money_alarms 1", "no_spare 1", "page_reports 1", "requests 1", "trials_ending 1", "trials_stuck 1", "unpaid 1")
	if n := needs(owner2); n["lawful"] != 1 || n["appeals"] != 1 {
		t.Errorf("the other Owner: %v", n)
	}
	if n := needs(mod); n["appeals"] != 0 || n["page_reports"] != 1 {
		t.Errorf("the Moderator who decided: %v", n)
	}
}

// Growth: trials by month, parts in use, and who has gone quiet; which ones
// is not Content's to see.
func TestOpsGrowth(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	for _, n := range []string{"Paid Ltd", "Trying Ltd", "Left Ltd", "Free Ltd", "Shut Ltd"} {
		w.tenant(t, n, strings.ToLower(n[:4])+"@growth.test")
	}
	exec(`INSERT INTO plans (id, name, tier, monthly_kobo, annual_kobo, updated_by) VALUES ('starter', 'Starter', 'starter', 100, 1000, 'test') ON CONFLICT DO NOTHING`)
	for n, x := range map[string][3]string{ // state, days ago it last did anything, days it did
		"Paid Ltd": {"past_due", "1", "9"}, "Trying Ltd": {"trial", "14", "3"}, "Left Ltd": {"degraded", "61", "5"}, "Free Ltd": {"comped", "20", "2"}, "Shut Ltd": {"past_due", "20", "9"},
	} {
		exec(`INSERT INTO subscriptions (tenant_id, plan_id, status, period_start, period_end, trial_end, updated_by) SELECT id, 'starter', $2, now(), now() + interval '9 days', now() + interval '9 days', 'test' FROM tenants WHERE name = $1`, n, x[0])
		exec(`INSERT INTO tenant_activity (tenant_id, active_days, last_day, used, trial_started, first_paid) SELECT id, $3::int, (now() AT TIME ZONE 'Africa/Lagos')::date - $2::int, '{orders}',
			(now() AT TIME ZONE 'Africa/Lagos')::date, CASE WHEN $1 = 'Paid Ltd' THEN current_date END FROM tenants WHERE name = $1`, n, x[1], x[2])
	}
	exec(`UPDATE tenants SET status = 'suspended' WHERE name = 'Shut Ltd'`)
	today := time.Now().In(time.FixedZone("WAT", 3600))
	exec(`INSERT INTO platform_totals (day, levels, counted, missed) VALUES ($1::date, '{"area.orders": 5, "used.orders": 3, "area.stock": 5}', 5, 0), ($1::date - 30, '{"area.orders": 4}', 5, 0)`, today.Format("2006-01-02"))

	content, _ := enrolOperator(t, w, "content@taskiem.test", ops.Content)
	g := content.must(200, "GET", "/v1/ops/growth", nil)
	m := g["trials"].([]any)[0].(map[string]any)
	if m["month"] != today.Format("2006-01") || m["started"] != 5.0 || m["paid"] != 1.0 || m["on_trial"] != 1.0 || m["free"] != 1.0 {
		t.Errorf("trials: %v", m)
	}
	if u := g["areas"].([]any)[0].(map[string]any); u["area"] != "orders" || u["used"] != 3.0 || u["on"] != 5.0 || u["on_then"] != 4.0 || u["used_then"] != nil {
		t.Errorf("areas: %v", u)
	}
	if g["quiet"] != 2.0 {
		t.Errorf("quiet: %v", g["quiet"])
	}
	content.must(403, "GET", "/v1/ops/growth/quiet", nil)
	support, _ := enrolOperator(t, w, "support@taskiem.test", ops.Support)
	list := support.must(200, "GET", "/v1/ops/growth/quiet", nil)["businesses"].([]any)
	if len(list) != 2 || list[0].(map[string]any)["name"] != "Left Ltd" || list[1].(map[string]any)["name"] != "Trying Ltd" {
		t.Errorf("quiet: %v", list)
	}
	readonly, _ := enrolOperator(t, w, "read@taskiem.test", ops.ReadOnly)
	readonly.must(403, "GET", "/v1/ops/growth", nil)
}
