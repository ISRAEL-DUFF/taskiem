package billing_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/runtime"
)

const day = 24 * time.Hour

func (w *world) staff(t *testing.T, tenant uuid.UUID, do func(tx pgx.Tx) error) error {
	t.Helper()
	err := db.InTenantTx(ctx, w.e.DB.App, []uuid.UUID{tenant}, do)
	w.e.Store.ForgetLimits(tenant)
	return err
}

func (w *world) extend(t *testing.T, tenant uuid.UUID, days int) (end time.Time, err error) {
	err = w.staff(t, tenant, func(tx pgx.Tx) (err error) {
		end, err = w.svc.ExtendTrialTx(ctx, tx, tenant, days, "operator:op", map[string]any{"reason": "asked"})
		return err
	})
	return end, err
}

func (w *world) next(t *testing.T, tenant uuid.UUID, plan string) (at *time.Time, err error) {
	err = w.staff(t, tenant, func(tx pgx.Tx) (err error) {
		at, err = w.svc.SetNextPlanTx(ctx, tx, tenant, plan, "operator:op", nil)
		return err
	})
	return at, err
}

// A trial gets 14 more days in all, whoever gives them, and one that ended
// unpaid starts again with its invoice dropped; one that paid never does.
func TestStaffExtendATrial(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	if err := w.svc.Ensure(ctx, tenant, "user:u1"); err != nil {
		t.Fatal(err)
	}
	was := *w.sub(t, tenant).TrialEnd
	if end, err := w.extend(t, tenant, 5); err != nil || !end.Equal(was.AddDate(0, 0, 5)) {
		t.Fatalf("extended to %v (%v), want 5 days after %v", end, err, was)
	}
	for _, d := range []int{10, 0, -3} {
		if _, err := w.extend(t, tenant, d); !errors.Is(err, billing.ErrInvalid) {
			t.Errorf("%d more days: %v", d, err)
		}
	}
	// It ends unpaid.
	w.clock.t = was.AddDate(0, 0, 5).Add(time.Minute)
	if _, err := w.svc.Advance(ctx, tenant); err != nil {
		t.Fatal(err)
	}
	if s := w.sub(t, tenant); s.Status != billing.StatusPastDue {
		t.Fatalf("after the trial: %s", s.Status)
	}
	end, err := w.extend(t, tenant, 9)
	if s := w.sub(t, tenant); err != nil || s.Status != billing.StatusTrial || !s.TrialEnd.Equal(end) || !end.Equal(w.clock.t.AddDate(0, 0, 9)) || s.PastDueSince != nil {
		t.Fatalf("started again: %+v (%v)", s, err)
	}
	if in := w.invoices(t, tenant); len(in) != 1 || in[0].Status != "void" {
		t.Errorf("its invoice: %+v", in)
	}
	if _, err := w.extend(t, tenant, 1); !errors.Is(err, billing.ErrInvalid) {
		t.Errorf("a fifteenth day: %v", err)
	}
	w.checkoutAndPay(t, tenant, "starter")
	if _, err := w.extend(t, tenant, 1); !errors.Is(err, billing.ErrConflict) {
		t.Errorf("one that paid: %v", err)
	}
}

// A plan given free ends on its day, and the business is then charged for
// the plan it chose, never the one it was given.
func TestAPlanGivenGoesBackToItsOwn(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	w.checkoutAndPay(t, tenant, "starter")
	paidTo := w.sub(t, tenant).PeriodEnd
	give := func(until time.Time) error {
		return w.svc.Grant(ctx, tenant, "business", &until, "operator:op")
	}
	if err := give(paidTo.Add(-day)); !errors.Is(err, billing.ErrInvalid) {
		t.Errorf("free until before it paid to: %v", err)
	}
	until := paidTo.Add(10 * day)
	if err := give(until); err != nil {
		t.Fatal(err)
	}
	// Given again for longer, it still goes back to its own.
	until = until.Add(5 * day)
	if err := give(until); err != nil {
		t.Fatal(err)
	}
	if s := w.sub(t, tenant); s.PlanID != "business" || s.Status != billing.StatusComped || s.PendingPlanID != "starter" {
		t.Fatalf("given: %+v", s)
	}
	n := len(w.invoices(t, tenant))
	w.clock.t = until.Add(time.Minute)
	if _, err := w.svc.Advance(ctx, tenant); err != nil {
		t.Fatal(err)
	}
	if s := w.sub(t, tenant); s.PlanID != "starter" || s.Status == billing.StatusComped {
		t.Errorf("after: %+v", s)
	}
	if in := w.invoices(t, tenant); len(in) != n+1 || in[0].PlanID != "starter" {
		t.Errorf("invoiced: %+v", in)
	}
}

// A business that had cancelled is not billed when a plan given ends.
func TestAPlanGivenToOneThatCancelledJustEnds(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	w.checkoutAndPay(t, tenant, "starter")
	if _, err := w.svc.Cancel(ctx, tenant, false, "user:u1"); err != nil {
		t.Fatal(err)
	}
	until := w.sub(t, tenant).PeriodEnd.Add(day)
	if err := w.svc.Grant(ctx, tenant, "business", &until, "operator:op"); err != nil {
		t.Fatal(err)
	}
	n := len(w.invoices(t, tenant))
	w.clock.t = until.Add(time.Minute)
	if _, err := w.svc.Advance(ctx, tenant); err != nil {
		t.Fatal(err)
	}
	if s := w.sub(t, tenant); s.Status != billing.StatusCancelled || len(w.invoices(t, tenant)) != n {
		t.Errorf("after: %+v, %d invoices", s, len(w.invoices(t, tenant)))
	}
}

// Staff change a plan at once on a trial, from the next invoice once paid,
// and never charge for it.
func TestStaffChangeAPlan(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	if err := w.svc.Ensure(ctx, tenant, "user:u1"); err != nil {
		t.Fatal(err)
	}
	if at, err := w.next(t, tenant, "business"); err != nil || at != nil || w.sub(t, tenant).PlanID != "business" {
		t.Fatalf("on a trial: %v %v", at, err)
	}
	if _, err := w.next(t, tenant, billing.InternalPlanID); !errors.Is(err, billing.ErrInvalid) {
		t.Errorf("the self-hosted plan: %v", err)
	}
	w.checkoutAndPay(t, tenant, "starter")
	n, charges := len(w.invoices(t, tenant)), w.pay.calls["charge"]
	at, err := w.next(t, tenant, "business")
	s := w.sub(t, tenant)
	if err != nil || at == nil || !at.Equal(s.PeriodEnd) || s.PlanID != "starter" || s.PendingPlanID != "business" || s.PendingInterval != s.Interval {
		t.Fatalf("once paid: %v %+v (%v)", at, s, err)
	}
	if len(w.invoices(t, tenant)) != n || w.pay.calls["charge"] != charges {
		t.Error("it was charged")
	}
	if _, err := w.next(t, tenant, "starter"); err != nil || w.sub(t, tenant).PendingPlanID != "" {
		t.Errorf("undone: %v", err)
	}
	// Free with no end: nothing comes next.
	if err := w.svc.Grant(ctx, tenant, "business", nil, "op"); err != nil {
		t.Fatal(err)
	}
	if _, err := w.next(t, tenant, "starter"); !errors.Is(err, billing.ErrConflict) {
		t.Errorf("free with no end: %v", err)
	}
}

// A limit raised until a date does not carry a business onto a plan too
// small for it.
func TestARaisedLimitDoesNotHideWhatAPlanLacks(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	w.checkoutAndPay(t, tenant, "growth")
	now := w.limits(t, tenant).EmbedSites // the same on every plan here
	for i := range now + 1 {
		if _, err := w.e.DB.Admin.Exec(ctx, `INSERT INTO embed_sites (id, tenant_id, origin, method, token, created_by)
			VALUES ($1, $2, $3, 'dns', 'taskiem-site-verify=' || repeat('a', 32), 'x')`, uuid.New(), tenant, fmt.Sprintf("https://s%d.example.com", i)); err != nil {
			t.Fatal(err)
		}
	}
	err := w.staff(t, tenant, func(tx pgx.Tx) error {
		_, err := w.e.Store.RaiseLimitTx(ctx, tx, tenant, "embed_sites", float64(now*2), time.Now().Add(day), "x", "operator:op")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	var down *billing.DowngradeError
	if _, err := w.next(t, tenant, "starter"); !errors.As(err, &down) {
		t.Errorf("moved to a plan it does not fit: %v", err)
	}
}

func (w *world) give(t *testing.T, tenant uuid.UUID, plan string, until *time.Time) error {
	t.Helper()
	return w.svc.Grant(ctx, tenant, plan, until, "operator:op")
}

// come passes to a moment, and runs the job.
func (w *world) come(t *testing.T, tenant uuid.UUID, at time.Time) *billing.Subscription {
	t.Helper()
	w.clock.t = at.Add(time.Minute)
	if _, err := w.svc.Advance(ctx, tenant); err != nil {
		t.Fatal(err)
	}
	return w.sub(t, tenant)
}

// A plan free with no end (a design partner, an internal tenant) comes back,
// still free, after another was given until a day; the same plan given until
// a day is how it gets an end.
func TestAPlanFreeWithNoEndComesBack(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	if err := w.give(t, tenant, billing.InternalPlanID, nil); err != nil {
		t.Fatal(err)
	}
	until := w.clock.t.Add(20 * day)
	if err := w.give(t, tenant, "business", &until); err != nil {
		t.Fatal(err)
	}
	// Shorter, again: it still goes back.
	until = w.clock.t.Add(10 * day)
	if err := w.give(t, tenant, "growth", &until); err != nil {
		t.Fatal(err)
	}
	if _, err := w.next(t, tenant, "starter"); !errors.Is(err, billing.ErrConflict) {
		t.Errorf("a plan to pay for after it: %v", err)
	}
	n := len(w.invoices(t, tenant))
	if s := w.come(t, tenant, until); s.PlanID != billing.InternalPlanID || s.Status != billing.StatusComped || s.CompUntil != nil || s.PendingPlanID != "" || len(w.invoices(t, tenant)) != n {
		t.Fatalf("after: %+v", s)
	}
	if s := w.come(t, tenant, until.Add(40*day)); s.Status != billing.StatusComped {
		t.Errorf("later: %+v", s)
	}
}

// What was paid for, and a trial, are never cut short, however many plans
// are given one after another.
func TestAPlanGivenKeepsWhatWasPaidFor(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	if err := w.svc.Ensure(ctx, tenant, "user:u1"); err != nil {
		t.Fatal(err)
	}
	soon := w.clock.t.Add(2 * day)
	if err := w.give(t, tenant, "business", &soon); !errors.Is(err, billing.ErrInvalid) {
		t.Errorf("given for less than its trial: %v", err)
	}
	w.checkoutAndPay(t, tenant, "starter")
	paid := w.sub(t, tenant).PeriodEnd
	long, short := paid.Add(40*day), paid.Add(-day)
	if err := w.give(t, tenant, "growth", &long); err != nil {
		t.Fatal(err)
	}
	if err := w.give(t, tenant, "growth", &short); !errors.Is(err, billing.ErrInvalid) {
		t.Errorf("then for less than it paid: %v", err)
	}
	if err := w.give(t, tenant, "growth", &paid); err != nil {
		t.Errorf("to the day it paid to: %v", err)
	}
}

// While a plan is given, staff set what comes after, by choosing any plan,
// the given one too; and its owner may end it, and change their mind.
func TestWhatComesAfterAPlanGiven(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	w.checkoutAndPay(t, tenant, "starter")
	until := w.sub(t, tenant).PeriodEnd.Add(day)
	if err := w.give(t, tenant, "growth", &until); err != nil {
		t.Fatal(err)
	}
	for _, plan := range []string{"growth", "starter"} {
		if at, err := w.next(t, tenant, plan); err != nil || !at.Equal(until) || w.sub(t, tenant).PendingPlanID != plan {
			t.Errorf("%s after it: %v %v", plan, at, err)
		}
	}
	for _, resume := range []bool{false, true, false} {
		if s, err := w.svc.Cancel(ctx, tenant, resume, "user:u1"); err != nil || s.CancelAtPeriodEnd == resume {
			t.Fatalf("cancel (resume %v): %+v %v", resume, s, err)
		}
	}
	if s := w.come(t, tenant, until); s.Status != billing.StatusCancelled || s.PlanID != "starter" || s.PendingPlanID != "" {
		t.Errorf("ended: %+v", s)
	}
}

// Dropping an unpaid renewal gives back the credit it had used; and nothing
// is dropped while a card is being charged for it.
func TestDroppingAnInvoiceGivesItsCreditBack(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	w.checkoutAndPay(t, tenant, "starter")
	if _, err := w.e.DB.Admin.Exec(ctx, `UPDATE subscriptions SET credit_kobo = 100000, authorization_code = NULL WHERE tenant_id = $1`, tenant); err != nil {
		t.Fatal(err)
	}
	if s := w.come(t, tenant, w.sub(t, tenant).PeriodEnd); s.Status != billing.StatusPastDue || s.CreditKobo != 0 {
		t.Fatalf("renewed: %+v", s)
	}
	in := w.invoices(t, tenant)[0]
	pay := func(status string) {
		if _, err := w.e.DB.Admin.Exec(ctx, `INSERT INTO billing_payments (id, tenant_id, invoice_id, reference, provider, method, status, amount_kobo, created_by)
			VALUES ($1, $2, $3, gen_random_uuid()::text, 'paystack', 'authorization', $4, 1, 'x')`, uuid.New(), tenant, in.ID, status); err != nil {
			t.Fatal(err)
		}
	}
	until := w.clock.t.Add(30 * day)
	pay("pending")
	if err := w.give(t, tenant, "growth", &until); !errors.Is(err, billing.ErrConflict) {
		t.Errorf("while its card is charged: %v", err)
	}
	if _, err := w.e.DB.Admin.Exec(ctx, `UPDATE billing_payments SET status = 'failed' WHERE tenant_id = $1 AND status = 'pending'`, tenant); err != nil {
		t.Fatal(err)
	}
	if err := w.give(t, tenant, "growth", &until); err != nil {
		t.Fatal(err)
	}
	if s := w.sub(t, tenant); s.CreditKobo != 100000 {
		t.Errorf("credit: %d", s.CreditKobo)
	}
	// Its open checkout, whose credit was never taken, gives none.
	if _, err := w.svc.Checkout(ctx, tenant, billing.CheckoutRequest{}, "user:u1"); err == nil {
		t.Error("a checkout while on a plan given free")
	}
}

// AI used within a raised budget is not billed once the raise has ended.
func TestARaisedAIBudgetIsNotBilledLater(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	if _, err := w.e.DB.Admin.Exec(ctx, `INSERT INTO limit_raises (id, tenant_id, limit_key, value, until, reason, raised_by, raised_at, ended_at, ended_how)
		VALUES ($1, $2, 'ai_monthly_tokens', 100, $3, 'x', 'x', $4, $3, 'over')`, uuid.New(), tenant, from.AddDate(0, 0, 20), from.AddDate(0, 0, 10)); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		now, want int64
		month     time.Time
	}{{50, 100, from}, {200, 200, from}, {0, 0, from}, {50, 50, from.AddDate(0, 1, 0)}, {50, 50, from.AddDate(0, -1, 0)}} {
		err := w.staff(t, tenant, func(tx pgx.Tx) error {
			got, err := runtime.RaisedIn(ctx, tx, tenant, "ai_monthly_tokens", c.now, c.month, c.month.AddDate(0, 1, 0))
			if got != c.want {
				t.Errorf("%d in %s: %d, want %d", c.now, c.month.Format("Jan"), got, c.want)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
