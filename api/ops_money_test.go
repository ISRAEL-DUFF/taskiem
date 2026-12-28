package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/moneywatch"
	"github.com/israel-duff/taskiem/engine/ops"
)

// Finance sees the money alarms and closes one saying how; the jobs are
// the Engineer's; a person's wallet is never named.
func TestStaffDealWithMoneyAlarms(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	acme := uuid.MustParse(tenantOf(t, w.tenant(t, "Acme", "owner@acme.test")))
	kobo := int64(1_500_000)
	for _, a := range []moneywatch.Alarm{
		{Kind: moneywatch.ChargedTwice, Ref: "ps_1", Tenant: &acme, AmountKobo: &kobo, Detail: map[string]string{"why": "already_paid"}},
		{Kind: moneywatch.NoOwner, Ref: "isw_1"},
	} {
		if err := moneywatch.Raise(ctx, w.env.Store.Pool, a); err != nil {
			t.Fatal(err)
		}
	}
	moneywatch.Beat(ctx, w.env.Store.Pool, w.srv.Logger, moneywatch.JobPayouts)
	fin, fk := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	eng, _ := enrolOperator(t, w, "eng@taskiem.test", ops.Engineer)
	sup, _ := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	alarms := func() []any { t.Helper(); return fin.must(200, "GET", "/v1/ops/money/alarms", nil)["alarms"].([]any) }
	list := alarms()
	if a := list[0].(map[string]any); len(list) != 2 || a["business_name"] != "Acme" || a["amount_kobo"] != float64(kobo) || list[1].(map[string]any)["business"] != nil {
		t.Fatalf("the alarms: %v", list)
	}
	id := list[0].(map[string]any)["id"].(string)
	closing := func(want int, note string) {
		t.Helper()
		body := map[string]any{"note": note}
		if strings.TrimSpace(note) != "" {
			body["step_up"] = fin.stepUp(fk, "ops.money.alarm.close", id)
		}
		fin.must(want, "POST", "/v1/ops/money/alarms/"+id+"/close", body)
	}
	fin.must(403, "POST", "/v1/ops/money/alarms/"+id+"/close", map[string]any{"note": "no passkey"})
	closing(409, " ")
	closing(200, "Refunded on Paystack, 3 January")
	closing(404, "again")
	if len(alarms()) != 1 || w.one(t, `SELECT count(*) FROM audit_log WHERE action = 'money.alarm.close' AND actor_id = 'operator:fin@taskiem.test' AND detail->>'note' LIKE 'Refunded%'`) != 1 {
		t.Error("not closed, or not in the record")
	}

	if jobs := eng.must(200, "GET", "/v1/ops/money/jobs", nil)["jobs"].([]any); len(jobs) != 1 || jobs[0].(map[string]any)["stopped"] != false {
		t.Errorf("the jobs: %v", jobs)
	}
	fin.must(403, "GET", "/v1/ops/money/jobs", nil)
	eng.must(403, "GET", "/v1/ops/money/alarms", nil)
	sup.must(403, "GET", "/v1/ops/money/stuck", nil)
}

// A withdrawal stuck on its way out of a person's own wallet is settled
// with iswallet's answer, once a second person agrees.
func TestTwoPeopleSettleAStuckWithdrawal(t *testing.T) {
	w := newStuckWorld(t)
	w.srv.RequireAdminPasskeys = false
	w.srv.Ops = &api.OpsSettings{}
	w.sv.LoseNextPayment()
	paid := w.withdraw(t, 500_000)
	w.sv.RefuseNextPayout("IDEMPOTENCY_KEY_REUSED")
	gone := w.withdraw(t, 300_000)

	owner, ok := enrolOperator(t, w.world, "ada@taskiem.test", ops.Owner)
	fin, fk := enrolOperator(t, w.world, "fin@taskiem.test", ops.Finance)
	stuck := func() []any { t.Helper(); return fin.must(200, "GET", "/v1/ops/money/stuck", nil)["payments"].([]any) }
	list := stuck()
	if x := list[0].(map[string]any); len(list) != 2 || x["run"] != paid.String() || x["to"] != "GTBank ••6789" || strings.Contains(toJSON(list), w.toluID.String()) || strings.Contains(toJSON(list), w.space.String()) {
		t.Fatalf("the list: %v", list)
	}
	check := func(run uuid.UUID) map[string]any {
		t.Helper()
		return fin.must(200, "POST", "/v1/ops/money/stuck/"+run.String()+"/check", nil)
	}
	if c := check(paid); c["verdict"] != api.StuckPaid || c["settles"] != true {
		t.Errorf("checked: %v", c)
	}
	if c := check(gone); c["verdict"] != api.StuckNoAnswer || c["settles"] != false || c["needs_told"] != false {
		t.Errorf("sent a moment ago: %v", c)
	}
	fin.must(409, "POST", "/v1/ops/money/stuck/"+uuid.NewString()+"/check", nil)

	fin.askTo(fk, 409, "payment.settle", gone.String(), "x", nil)
	fin.askTo(fk, 409, "payment.settle", paid.String(), "x", map[string]any{"told": api.StuckNotPaid})
	q := fin.askTo(fk, 201, "payment.settle", paid.String(), "Ticket 12: asked by the person", nil)
	fin.decide(fk, 403, q, "approve", "")
	if v := owner.requests("waiting")[0].(map[string]any); v["target_name"] != "withdrawal, ₦5,000 to GTBank ••6789" || !strings.Contains(toJSON(v["detail"]), "iswallet paid it") {
		t.Errorf("the second person reads: %v", v)
	}
	if stuck()[0].(map[string]any)["settling"] != true || w.state(t, paid) != "checking" {
		t.Error("settled by one, or not shown as asked for")
	}
	if out := owner.decide(ok, 200, q, "approve", ""); out["settled"] != api.StuckPaid {
		t.Fatalf("approved: %v", out)
	}
	w.env.Drain(t)
	if _, err := w.srv.TellWithdrawals(context.Background()); err != nil {
		t.Fatal(err)
	}
	if w.state(t, paid) != "paid" || w.movedOut(t, 500_000) != 1 || len(stuck()) != 1 {
		t.Fatalf("settled: %s", w.state(t, paid))
	}
	if n := w.count(t, `SELECT count(*) FROM audit_log WHERE action = 'payment.settle' AND actor_id = 'operator:ada@taskiem.test' AND target = $1::uuid::text AND detail->>'note' LIKE 'Ticket 12%'`, w.space); n != 1 {
		t.Errorf("in the record %d times", n)
	}
}

// An Owner who is alone waits a day for it, and iswallet's answer then is
// what settles it.
func TestAnOwnerAloneSettlesAStuckWithdrawalAfterADay(t *testing.T) {
	ctx := context.Background()
	w := newStuckWorld(t)
	w.srv.RequireAdminPasskeys = false
	w.srv.Ops = &api.OpsSettings{}
	w.sv.LoseNextPayment()
	run := w.withdraw(t, 500_000)
	ada, ak := enrolOperator(t, w.world, "ada@taskiem.test", ops.Owner)
	q := ada.askTo(ak, 201, "payment.settle", run.String(), "Ticket 12: asked by the person", nil)
	if err := w.srv.StaffRequestsTick(ctx); err != nil || w.state(t, run) != "checking" {
		t.Fatalf("before its day: %s %v", w.state(t, run), err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE operator_requests SET asked_at = asked_at - interval '25 hours', expires_at = expires_at - interval '25 hours', goes_at = goes_at - interval '25 hours' WHERE id = $1`, q); err != nil {
		t.Fatal(err)
	}
	if err := w.srv.StaffRequestsTick(ctx); err != nil {
		t.Fatalf("after its day: %v", err)
	}
	w.env.Drain(t)
	if _, err := w.srv.TellWithdrawals(ctx); err != nil {
		t.Fatal(err)
	}
	if w.state(t, run) != "paid" || w.movedOut(t, 500_000) != 1 || len(ada.requests("waiting")) != 0 {
		t.Fatalf("after its day: %s", w.state(t, run))
	}
}
