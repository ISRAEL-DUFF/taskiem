package api_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ops"
)

// A business's stuck payments are in the same queue as people's: a
// withdrawal and a payment that may or may not have left, and those whose
// run ended before the bank's word. The payment company's records settle
// them, its money log gets the line its event would have written, and its
// owner is told.
func TestStuckBusinessPayments(t *testing.T) {
	ctx := context.Background()
	w := newYouPayWorld(t)
	w.srv.RequireAdminPasskeys = false
	w.srv.Ops = &api.OpsSettings{}
	owner := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	id := uuid.MustParse(tenantOf(t, owner))
	w.pin(t, userID(t, owner))
	owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "ada@obi.test", "bvn": "22212345678"})
	set := owner.must(200, "PUT", "/v1/settings/receive-money/withdrawals", map[string]any{"bank_code": "058", "bank_name": "GTBank", "account_number": "0123456789", "pin": fpPin})
	var wallet string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT wallet_id FROM receive_money WHERE tenant_id = $1`, id).Scan(&wallet); err != nil {
		t.Fatal(err)
	}
	w.sv.SetBalance(wallet, 100_000_000)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	// withdraw sends one, which the owner approves.
	withdraw := func(kobo int64) uuid.UUID {
		t.Helper()
		run := owner.must(201, "POST", "/v1/receive-money/withdraw", map[string]any{"amount_kobo": kobo, "pin": fpPin}, "Idempotency-Key", uuid.NewString())["run_id"].(string)
		w.env.Drain(t)
		var step string
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT step_id FROM approvals WHERE run_id = $1`, run).Scan(&step); err == nil {
			if st, _ := owner.do("POST", "/v1/approvals/"+run+"/"+step, map[string]any{"decision": "approved"}); st == 200 {
				w.env.Drain(t)
			}
		}
		return uuid.MustParse(run)
	}
	stuck := func() []api.StuckPayment {
		t.Helper()
		list, err := w.srv.StuckPayments(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return list
	}
	settle := func(run uuid.UUID, told, verdict string) {
		t.Helper()
		c, err := w.srv.SettleStuckPayment(ctx, run, "Ticket 14", "operator:fin@taskiem.test", told)
		if err != nil || c.Verdict != verdict {
			t.Fatalf("settled: %+v %v", c, err)
		}
		w.env.Drain(t)
	}
	lines := func(status string, kobo int64) int {
		t.Helper()
		return w.count(t, `SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND kind = 'payout' AND status = $2 AND amount_kobo = $3`, id, status, kobo)
	}
	told := func(words string) {
		t.Helper()
		if n := w.count(t, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND body LIKE '%' || $2 || '%'`, id, words); n == 0 {
			t.Errorf("the owner was not told %q", words)
		}
	}

	// One that went well is not in it, nor is a run that stopped at
	// something that is not a payment.
	withdraw(100_000)
	exec(`INSERT INTO runs (id, tenant_id, workflow_id, version, environment, status, started_at) VALUES ($1, $2, $3, 1, 'prod', 'needs_reconciliation', now())`, uuid.Must(uuid.NewV7()), id, set["withdraw_workflow_id"])
	if list := stuck(); len(list) != 0 || lines("settled", 100_000) != 1 {
		t.Fatalf("nothing is stuck: %+v, %d lines", list, lines("settled", 100_000))
	}

	// It may or may not have left.
	w.sv.LoseNextPayment()
	parked := withdraw(500_000)
	list := stuck()
	if len(list) != 1 || list[0].Run != parked || list[0].Kind != "withdrawal" || list[0].Business != "Ada Obi Stores" || list[0].AmountKobo != 500_000 || list[0].To != "its bank ••6789" || list[0].State != "parked" {
		t.Fatalf("a withdrawal: %+v", list)
	}
	// A test of a workflow pays nobody.
	exec(`UPDATE runs SET environment = 'dev' WHERE id = $1`, parked)
	if n := len(stuck()); n != 0 {
		t.Errorf("a test's run is in it: %d", n)
	}
	exec(`UPDATE runs SET environment = 'prod' WHERE id = $1`, parked)
	settle(parked, "", api.StuckPaid)
	if len(stuck()) != 0 || lines("settled", 500_000) != 1 {
		t.Fatalf("settled: %+v, %d lines", stuck(), lines("settled", 500_000))
	}
	told("₦5,000 to its bank ••6789 was paid. Taskiem checked with iswallet.")
	if n := w.count(t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'run.resolve' AND actor_type = 'system' AND actor_id = 'operator:fin@taskiem.test'`, id); n != 1 {
		t.Errorf("in the business's log %d times", n)
	}

	// The bank never said, and the wait ran out.
	w.sv.PendPayouts(true)
	var runs []uuid.UUID
	for _, n := range []int64{200_000, 210_000, 220_000} {
		run := withdraw(n)
		if len(stuck()) != len(runs) {
			t.Fatalf("one that waits for the bank is not stuck: %+v", stuck())
		}
		exec(`UPDATE runs SET status = 'failed', ended_at = now() WHERE id = $1`, run)
		runs = append(runs, run)
	}
	if list := stuck(); len(list) != 3 || list[0].State != "unknown" || list[0].AmountKobo != 200_000 {
		t.Fatalf("the list: %+v", list)
	}
	outs := w.sv.Outflows()
	outs = outs[len(outs)-3:]
	w.sv.SettleOutflow(outs[0].ID, "confirmed")
	w.sv.SettleOutflow(outs[1].ID, "failed")
	settle(runs[0], "", api.StuckPaid)
	settle(runs[1], "", api.StuckNotPaid)
	if _, err := w.srv.SettleStuckPayment(ctx, runs[2], "Ticket 14", "operator:fin@taskiem.test", ""); !errors.Is(err, api.ErrStuckPayment) || !strings.Contains(err.Error(), "say what they told you") {
		t.Fatalf("settled with no word: %v", err)
	}
	settle(runs[2], api.StuckNotPaid, api.StuckNotPaid)
	if len(stuck()) != 0 || lines("settled", 200_000) != 1 || lines("failed", 210_000) != 1 || lines("failed", 220_000) != 1 {
		t.Fatalf("settled: %+v; lines %d %d %d", stuck(), lines("settled", 200_000), lines("failed", 210_000), lines("failed", 220_000))
	}
	told("₦2,100 to its bank ••6789 was not paid")
	w.sv.PendPayouts(false)

	// A payment to someone, never sent; read and settled in the console.
	owner.must(201, "POST", "/v1/saved", map[string]any{"name": "bayo", "title": "Bayo Rice Mills", "kind": "bank_account", "bank_name": "GTBank", "account_number": "0123456780"})
	pay := owner.must(201, "POST", "/v1/payments", map[string]any{"payee": "bayo", "amount_kobo": 450_000, "purpose": "delivery"})["payment"].(map[string]any)["id"].(string)
	w.sv.RefuseNextPayout("IDEMPOTENCY_KEY_REUSED")
	owner.must(202, "POST", "/v1/payments/"+pay+"/confirm", map[string]any{"pin": fpPin})
	w.env.Drain(t)
	list = stuck()
	if len(list) != 1 || list[0].Kind != "payment" || list[0].To != "GTBank ••6780" {
		t.Fatalf("a payment: %+v", list)
	}
	exec(`UPDATE run_events SET recorded_at = recorded_at - interval '1 hour' WHERE run_id = $1 AND type = 'EffectIntent'`, list[0].Run)
	boss, bk := enrolOperator(t, w.world, "ada@taskiem.test", ops.Owner)
	fin, fk := enrolOperator(t, w.world, "fin@taskiem.test", ops.Finance)
	seen := fin.must(200, "GET", "/v1/ops/money/stuck", nil)["payments"].([]any)
	if x := seen[0].(map[string]any); x["business"] != id.String() || x["business_name"] != "Ada Obi Stores" || strings.Contains(toJSON(seen), "Bayo") {
		t.Fatalf("as staff see it: %v", seen)
	}
	need := func() float64 {
		t.Helper()
		for _, n := range fin.must(200, "GET", "/v1/ops/home/needs", nil)["needs"].([]any) {
			if m := n.(map[string]any); m["key"] == "money_stuck" {
				return m["count"].(float64)
			}
		}
		return 0
	}
	if need() != 1 {
		t.Errorf("on Home: %v", need())
	}
	q := fin.askTo(fk, 201, "payment.settle", list[0].Run.String(), "Ticket 15", nil)
	if v := boss.requests("waiting")[0].(map[string]any); v["target_name"] != "payment, ₦4,500 to GTBank ••6780 (Ada Obi Stores)" {
		t.Errorf("the second person reads: %v", v)
	}
	if out := boss.decide(bk, 200, q, "approve", ""); out["settled"] != api.StuckNotPaid || out["settled_for"] != "Ada Obi Stores" {
		t.Fatalf("approved: %v", out)
	}
	w.env.Drain(t)
	if p := owner.must(200, "GET", "/v1/payments/"+pay, nil)["payment"].(map[string]any); p["status"] != "failed" || len(stuck()) != 0 || need() != 0 {
		t.Fatalf("a payment never sent: %v, stuck %+v", p, stuck())
	}
}
