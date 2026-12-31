package billing_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/runtime"
)

// unpaid puts a tenant's plan in a status, unpaid for days.
func (w *world) unpaid(t *testing.T, tenant uuid.UUID, status string, days int) {
	t.Helper()
	at := time.Now().Add(-time.Duration(days) * 24 * time.Hour)
	q := `UPDATE subscriptions SET status = $2, past_due_since = $3 WHERE tenant_id = $1`
	if status == billing.StatusCancelled {
		// Ended as asked, in good standing: from the end of what was paid.
		q = `UPDATE subscriptions SET status = $2, past_due_since = NULL, period_start = $3::timestamptz - interval '30 days', period_end = $3 WHERE tenant_id = $1`
	}
	if _, err := w.e.DB.Admin.Exec(ctx, q, tenant, status, at); err != nil {
		t.Fatal(err)
	}
	w.e.Store.ForgetLimits(tenant)
}

// On an unpaid plan reports and automations stop, customers' orders and
// payments go on for 30 days, and the business's own money never stops.
func TestUnpaidPlanKeepsTheEssentials(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	if err := w.svc.Ensure(ctx, tenant, "test"); err != nil {
		t.Fatal(err)
	}
	wf := w.e.Publish(t, `{"schema":"wd/v1","id":"wf_t","version":1,"name":"t","trigger":{"type":"manual"},"steps":[{"id":"t","type":"transform","config":{"output":{"x":1}}}]}`)
	start := func(when runtime.WhenUnpaid, taken time.Time) string {
		t.Helper()
		_, err := w.e.Store.Start(ctx, runtime.StartRequest{TenantID: tenant, WorkflowID: wf, Version: 1, Environment: "prod", WhenUnpaid: when, TakenAt: taken})
		if err == nil {
			return "started"
		}
		le, ok := runtime.IsLimit(err)
		if !ok || le.Code != "billing_degraded" || le.NotStarted() != "Not started: your Taskiem plan is unpaid." {
			t.Fatalf("refused otherwise: %v", err)
		}
		return le.Message
	}
	now := time.Time{}
	for _, status := range []string{billing.StatusDegraded, billing.StatusCancelled} {
		w.unpaid(t, tenant, status, 29)
		if m := start(runtime.UnpaidRefused, now); !strings.Contains(m, "Customer orders and withdrawals still work") {
			t.Errorf("%s day 29, an automation: %s", status, m)
		}
		if m := start(runtime.UnpaidUntilOrdersStop, now); m != "started" {
			t.Errorf("%s day 29, a customer's payment: %s", status, m)
		}
		if m := start(runtime.UnpaidAlways, now); m != "started" {
			t.Errorf("%s day 29, a withdrawal: %s", status, m)
		}
		w.unpaid(t, tenant, status, 31)
		for _, when := range []runtime.WhenUnpaid{runtime.UnpaidRefused, runtime.UnpaidUntilOrdersStop} {
			if m := start(when, now); !strings.Contains(m, "only withdrawals still work") {
				t.Errorf("%s day 31, %d: %s", status, when, m)
			}
		}
		// Taken on day 28, started late: a customer is not left waiting.
		if m := start(runtime.UnpaidUntilOrdersStop, time.Now().Add(-3*24*time.Hour)); m != "started" {
			t.Errorf("%s day 31, an order of day 28: %s", status, m)
		}
		if m := start(runtime.UnpaidAlways, now); m != "started" {
			t.Errorf("%s day 31, a withdrawal: %s", status, m)
		}
	}
	// In good standing nothing is held, whatever the start.
	w.unpaid(t, tenant, billing.StatusPastDue, 3)
	if m := start(runtime.UnpaidRefused, now); m != "started" {
		t.Errorf("in the grace period: %s", m)
	}
}

// A run let through finishes: the workflows its steps start are part of it.
func TestUnpaidPlanFinishesSubflows(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	if err := w.svc.Ensure(ctx, tenant, "test"); err != nil {
		t.Fatal(err)
	}
	child := w.e.Publish(t, `{"schema":"wd/v1","id":"wf_c","version":1,"name":"Child","trigger":{"type":"subflow"},"steps":[{"id":"t","type":"transform","config":{"output":{"x":1}}}]}`)
	parent := w.e.Publish(t, `{"schema":"wd/v1","id":"wf_p","version":1,"name":"Parent","trigger":{"type":"manual"},"steps":[{"id":"sub","type":"subflow","config":{"workflow":"`+child.String()+`"}}]}`)
	w.unpaid(t, tenant, billing.StatusDegraded, 10)
	st, err := w.e.Store.Start(ctx, runtime.StartRequest{TenantID: tenant, WorkflowID: parent, Version: 1, Environment: "prod", WhenUnpaid: runtime.UnpaidAlways})
	if err != nil {
		t.Fatal(err)
	}
	w.e.Drain(t)
	if got := w.e.Status(t, st.Ref); got != "completed" {
		t.Fatalf("a run with a subflow on an unpaid plan: %s", got)
	}
}

// The owners are told a week before orders stop, once, unpaid or ended,
// and the banner says what still works.
func TestUnpaidPlanSaysWhenOrdersStop(t *testing.T) {
	w := newWorld(t)
	tick := func(days int) {
		t.Helper()
		w.clock.add(time.Duration(days) * 24 * time.Hour)
		if err := w.svc.Tick(ctx); err != nil {
			t.Fatal(err)
		}
	}
	unpaid, ended := w.e.Tenant, w.e.AddTenant(t)
	for _, x := range []uuid.UUID{unpaid, ended} {
		if err := w.svc.Ensure(ctx, x, "test"); err != nil {
			t.Fatal(err)
		}
		if _, err := w.e.DB.Admin.Exec(ctx, `UPDATE subscriptions SET billing_email = 'finance@acme.test' WHERE tenant_id = $1`, x); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := w.svc.Cancel(ctx, ended, false, "user:u1"); err != nil {
		t.Fatal(err)
	}
	trial := w.sub(t, unpaid).TrialEnd.Sub(w.clock.Now())
	w.clock.add(trial + time.Minute)
	tick(0)
	tick(7)
	if a, b := w.sub(t, unpaid).Status, w.sub(t, ended).Status; a != billing.StatusDegraded || b != billing.StatusCancelled {
		t.Fatalf("day 7: %s %s", a, b)
	}
	if b := w.svc.Banner(w.sub(t, unpaid)); b == nil || !strings.Contains(b.Message, "Customer orders keep working until") {
		t.Errorf("the banner on day 7: %+v", b)
	}
	tick(15)
	if n := w.mail.count("new orders stop"); n != 0 {
		t.Fatalf("day 22: told %d times", n)
	}
	tick(1)
	tick(1)
	if n := w.mail.count("new orders stop"); n != 2 {
		t.Fatalf("day 23: told %d times, not once each", n)
	}
	for _, x := range []uuid.UUID{unpaid, ended} {
		if s := w.sub(t, x); s.NextActionAt != nil {
			t.Errorf("still due after it was said: %+v", s)
		}
	}
	tick(7)
	if n := w.mail.count("new orders stop"); n != 2 {
		t.Errorf("told again: %d", n)
	}
	for _, x := range []uuid.UUID{unpaid, ended} {
		if b := w.svc.Banner(w.sub(t, x)); b == nil || !strings.Contains(b.Message, "stopped taking new orders. Withdrawals still work") {
			t.Errorf("the banner on day 31: %+v", b)
		}
	}
}
