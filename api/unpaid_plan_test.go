package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/ingest"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// A business whose plan is unpaid (the admin platform plan's step 0.9):
// its automations stop, its shop takes orders for 30 days and then says it
// does not, and its own money goes to its bank throughout, asked for by
// hand or on its schedule. Paid, everything is back.
func TestUnpaidPlanShopAndWithdrawals(t *testing.T) {
	ctx := context.Background()
	w, _ := receiveWorld(t)
	cfg, err := billing.LoadConfig("../deploy/plans.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := billing.Store(ctx, w.env.DB.App, cfg, "test"); err != nil {
		t.Fatal(err)
	}
	w.env.Store.Billing = true
	w.srv.Billing = &billing.Service{Pool: w.env.DB.App, Store: w.env.Store, Config: cfg, Enabled: true}
	w.srv.PublicHosts = []string{"shops.taskiem.test"}
	owner := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	tenant := uuid.MustParse(tenantOf(t, owner))
	verifyPhone(t, w, owner, "phone", "business")
	owner.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "ada-obi", "draft": map[string]any{"name": "Ada Obi Stores", "phone": "0803 123 4567", "template": "bold", "accent": "orange"}})
	owner.must(200, "POST", "/v1/storefront/publish", nil)
	owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "ada@obi.test", "bvn": "22212345678"})
	owner.must(200, "PUT", "/v1/settings/receive-money/withdrawals", map[string]any{"bank_code": "058", "account_number": "0123456789"})
	sw := owner.must(200, "PUT", "/v1/settings/receive-money/sweep", map[string]any{"mode": "weekly", "day": "friday", "time": "17:00"})["sweep"].(map[string]any)
	if _, err := w.env.DB.Admin.Exec(ctx, `SELECT taskiem_wa_pin_set($1, $2)`, userID(t, owner), pinHash("4829")); err != nil {
		t.Fatal(err)
	}
	auto := publishFlow(t, owner, `{"schema":"wd/v1","id":"wf_t","version":1,"name":"t","trigger":{"type":"schedule","config":{"cron":"0 9 * * *"}},"steps":[{"id":"t","type":"transform","config":{"output":{"x":1}}}]}`)
	owner.must(200, "GET", "/v1/billing/status", nil) // its trial starts

	plan := func(status string, days int) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE subscriptions SET status = $2, past_due_since = CASE WHEN $2 = 'active' THEN NULL ELSE now() - make_interval(days => $3) END WHERE tenant_id = $1`, tenant, status, days); err != nil {
			t.Fatal(err)
		}
		w.env.Store.ForgetLimits(tenant)
		if err := w.srv.TrustTick(ctx); err != nil {
			t.Fatal(err)
		}
	}
	paused := func() any { return owner.must(200, "GET", "/v1/storefront/trust", nil)["orders_paused"] }
	runs := func(wf string) (n int) {
		t.Helper()
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM runs WHERE workflow_id = $1`, wf).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	cron := &ingest.Cron{Store: w.env.Store, Logger: w.srv.Logger}
	at := time.Now().Add(-time.Hour).Truncate(time.Second)
	fire := func() {
		t.Helper()
		at = at.Add(time.Minute) // each its own time, so each its own run
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE triggers SET next_fire_at = $1, lease_until = NULL WHERE workflow_id = ANY ($2::uuid[])`, at, []string{sw["workflow_id"].(string), auto}); err != nil {
			t.Fatal(err)
		}
		if _, err := cron.Tick(ctx); err != nil {
			t.Fatal(err)
		}
	}
	withdraw := func(key string) {
		t.Helper()
		owner.must(201, "POST", "/v1/receive-money/withdraw", map[string]any{"amount_kobo": 1500000, "pin": "4829"}, "Idempotency-Key", key)
	}

	plan("degraded", 10)
	if p := paused(); p != nil {
		t.Errorf("day 10, orders are paused: %v", p)
	}
	withdraw("day-10")
	fire()
	if a, b := runs(sw["workflow_id"].(string)), runs(auto); a != 1 || b != 0 {
		t.Errorf("day 10: %d sweeps and %d automations; want 1 and 0", a, b)
	}
	st, out := owner.do("POST", "/v1/workflows/"+auto+"/runs", map[string]any{"input": map[string]any{}})
	if st != 402 || !strings.Contains(out["error"].(string), "Customer orders and withdrawals still work") {
		t.Errorf("day 10, an automation by hand: %d %v", st, out)
	}

	plan("degraded", 31)
	if p := paused(); p != storefront.PausedUnpaid {
		t.Errorf("day 31, orders are not paused: %v", p)
	}
	withdraw("day-31")
	fire()
	if a, b := runs(sw["workflow_id"].(string)), runs(auto); a != 2 || b != 0 {
		t.Errorf("day 31: %d sweeps and %d automations; want 2 and 0", a, b)
	}

	plan("active", 0)
	if p := paused(); p != nil {
		t.Errorf("paid, orders are still paused: %v", p)
	}
	fire()
	if n := runs(auto); n != 1 {
		t.Errorf("paid, the automation ran %d times", n)
	}
}
