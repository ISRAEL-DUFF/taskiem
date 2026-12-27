package api_test

import (
	"context"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneywatch"
)

// Moderators close a person's account: money left in their wallet raises an
// alarm with how much, an empty wallet none, and one that cannot be read
// raises it without an amount.
func TestClosedAccountHoldingMoneyRaisesAnAlarm(t *testing.T) {
	ctx := context.Background()
	w := newYouWorld(t)
	w.srv.Ops = &api.OpsSettings{}
	c, key := enrolOperator(t, w.world, "mod@taskiem.test")
	mod := moderator{c, key}
	alarms := func() []moneywatch.Alarm {
		t.Helper()
		open, err := moneywatch.Open(ctx, w.env.DB.App)
		if err != nil {
			t.Fatal(err)
		}
		return open
	}
	for i, x := range []struct {
		number, mode     string
		available, total int64
		unread           bool
		raised           bool
		why              string
	}{
		{"+2348031112361", "live", 250_000, 300_000, false, true, "wallet_money"},
		{"+2348031112362", "live", 0, 0, false, false, ""},
		{"+2348031112363", "live", 0, 0, true, true, "wallet_unknown"},
		{"+2348031112364", "test", 250_000, 250_000, false, false, ""},
	} {
		w.f.available, w.f.total, w.f.noBalance = 0, 0, false
		c, id := w.person(t, x.number, "dev-"+x.number)
		c.must(201, "POST", "/v1/me/wallet", map[string]any{"email": "p@ade.test", "bvn": "22212345678"})
		space, wallet, _ := w.space(t, id)
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE receive_money SET mode = $2 WHERE tenant_id = $1`, space, x.mode); err != nil {
			t.Fatal(err)
		}
		target := id.String()
		cl := mod.write(201, "ops.people.close", target, "/v1/ops/people/persons/"+target+"/actions", map[string]any{"action": "close", "reason": "Scams"})
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE people_moderation SET until = now() - interval '1 minute' WHERE id = $1`, cl["id"]); err != nil {
			t.Fatal(err)
		}
		before := len(alarms())
		w.f.available, w.f.total, w.f.noBalance = x.available, x.total, x.unread
		if err := w.srv.SafetyTick(ctx); err != nil {
			t.Fatal(err)
		}
		if n := adminCountOf(t, w, `SELECT count(*) FROM users WHERE id = $1 AND deleted_at IS NOT NULL`, id); n != 1 {
			t.Fatalf("%d: the account is not closed", i)
		}
		open := alarms()
		if got := len(open) > before; got != x.raised {
			t.Fatalf("%d: raised %v, want %v: %+v", i, got, x.raised, open)
		}
		if !x.raised {
			continue
		}
		a := open[len(open)-1]
		if a.Kind != moneywatch.ClosedWallet || a.Tenant == nil || *a.Tenant != space || a.Detail["wallet"] != wallet || a.Detail["why"] != x.why {
			t.Fatalf("%d: the alarm: %+v", i, a)
		}
		if x.unread != (a.AmountKobo == nil) || a.AmountKobo != nil && *a.AmountKobo != x.total {
			t.Fatalf("%d: how much: %v", i, a.AmountKobo)
		}
	}
}

// The money jobs the API runs are known once they start, and those that go
// round at once finish a round.
func TestMoneyJobsWriteTheirRounds(t *testing.T) {
	w := newYouWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test"}
	w.srv.AccountRails = &linkRails{}
	ctx, stop := context.WithCancel(context.Background())
	// Long ago: starting again finishes nothing, a round does.
	round := []string{moneywatch.JobMatching, moneywatch.JobInvoiceRuns, moneywatch.JobWallets}
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO money_jobs (job, last_ok_at) SELECT unnest($1::text[]), now() - interval '2 hours'`, round); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { defer close(done); _ = w.srv.RunInvoices(ctx) }()
	defer func() { stop(); <-done }()
	want := append(round, moneywatch.JobInvoicePayments, moneywatch.JobBillPayments, moneywatch.JobLookBack, moneywatch.JobPayouts)
	for end := time.Now().Add(40 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		n := adminCountOf(t, w, `SELECT count(*) FROM money_jobs WHERE job = ANY ($1) AND last_ok_at > now() - interval '1 hour'`, want)
		if n == len(want) {
			break
		}
		if time.Now().After(end) {
			t.Fatalf("jobs that go round: %d of %d", n, len(want))
		}
	}
}

func adminCountOf(t *testing.T, w *youWorld, q string, args ...any) int {
	t.Helper()
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
