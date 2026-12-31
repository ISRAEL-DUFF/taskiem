package api_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ops"
)

// A frozen bank account is paid by nobody: Support freezes it at once by its
// number or from the page of whose it is, never seeing the number, and it
// takes two to unfreeze.
func TestOpsFreezeAnAccount(t *testing.T) {
	w := newStuckWorld(t)
	w.srv.RequireAdminPasskeys = false
	w.srv.Ops = &api.OpsSettings{}
	owner := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	id := tenantOf(t, owner)
	w.pin(t, userID(t, owner))
	owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "ada@obi.test", "bvn": "22212345678"})
	owner.must(200, "PUT", "/v1/settings/receive-money/withdrawals", map[string]any{"bank_code": "058", "bank_name": "GTBank", "account_number": "0123456789", "pin": fpPin})
	var wallet string
	if err := w.env.DB.Admin.QueryRow(t.Context(), `SELECT wallet_id FROM receive_money WHERE tenant_id = $1`, id).Scan(&wallet); err != nil {
		t.Fatal(err)
	}
	w.sv.SetBalance(wallet, 100_000_000)

	fin, fk := enrolOperator(t, w.world, "fin@taskiem.test", ops.Finance)
	boss, bk := enrolOperator(t, w.world, "ada@taskiem.test", ops.Owner)
	sup, sk := enrolOperator(t, w.world, "sup@taskiem.test", ops.Support)
	mod, mk := enrolOperator(t, w.world, "mod@taskiem.test", ops.Moderator)
	freeze := func(want int, target string, of map[string]any) map[string]any {
		t.Helper()
		body := map[string]any{"reason": "Case 12: hidden words", "step_up": sup.stepUp(sk, "ops.payouts.freeze", target)}
		for k, v := range of {
			body[k] = v
		}
		return sup.must(want, "POST", "/v1/ops/money/frozen", body)
	}
	outs := func() int { return len(w.sv.Outflows()) }

	mod.must(403, "POST", "/v1/ops/money/frozen", map[string]any{"account_number": "0123456789", "reason": "r", "step_up": mod.stepUp(mk, "ops.payouts.freeze", "number/6789")})
	freeze(422, "number/", map[string]any{})
	freeze(422, "number/6789", map[string]any{"account_number": "123456789"})
	freeze(422, "number/6789", map[string]any{"account_number": "0123456789", "tenant": id})
	freeze(403, "number/1111", map[string]any{"account_number": "0123456789"})
	freeze(404, "business/"+w.space.String(), map[string]any{"tenant": w.space.String()}) // a person's own money is not a business
	freeze(404, "business/"+uuid.Nil.String(), map[string]any{"tenant": uuid.Nil.String()})
	made := freeze(201, "number/6789", map[string]any{"account_number": "012 345 6789", "bank": "GTBank"})
	if made["last4"] != "6789" {
		t.Errorf("frozen: %v", made)
	}
	// The same account, from the page of someone it belongs to.
	freeze(409, "person/"+w.toluID.String(), map[string]any{"person": w.toluID.String()})
	freeze(409, "business/"+id, map[string]any{"tenant": id})

	// Nobody's payment goes there: not a person's, not a business's.
	run := w.withdraw(t, 100_000)
	if got := w.state(t, run); got != "failed" || outs() != 0 {
		t.Errorf("a person's withdrawal: %s, %d sent", got, outs())
	}
	if _, err := w.srv.TellWithdrawals(t.Context()); err != nil {
		t.Fatal(err)
	}
	w.told(t, "frozen a bank account")
	biz := owner.must(201, "POST", "/v1/receive-money/withdraw", map[string]any{"amount_kobo": 100_000, "pin": fpPin}, "Idempotency-Key", uuid.NewString())["run_id"].(string)
	w.env.Drain(t)
	var step string
	if err := w.env.DB.Admin.QueryRow(t.Context(), `SELECT step_id FROM approvals WHERE run_id = $1`, biz).Scan(&step); err != nil {
		t.Fatal(err)
	}
	owner.must(200, "POST", "/v1/approvals/"+biz+"/"+step, map[string]any{"decision": "approved"})
	w.env.Drain(t)
	if outs() != 0 || w.count(t, `SELECT count(*) FROM runs WHERE id = $1 AND status = 'failed'`, biz) != 1 {
		t.Errorf("a business's withdrawal: %d sent", outs())
	}

	list := sup.must(200, "GET", "/v1/ops/money/frozen", nil)
	one := list["frozen"].([]any)[0].(map[string]any)
	if one["last4"] != "6789" || one["bank"] != "GTBank" || list["ready"] != true {
		t.Errorf("listed: %v", list)
	}
	if n := w.count(t, `SELECT count(*) FROM audit_log WHERE actor_type = 'operator' AND detail::text || target LIKE '%0123456789%'`); n != 0 {
		t.Errorf("the number is in the audit log %d times", n)
	}

	// Two to unfreeze it, and then it is paid.
	sup.askTo(sk, 403, "account.unfreeze", one["id"].(string), "It was them", nil)
	q := fin.askTo(fk, 201, "account.unfreeze", one["id"].(string), "It was them", nil)
	if l := sup.must(200, "GET", "/v1/ops/money/frozen", nil)["frozen"].([]any)[0].(map[string]any); l["asked"] != true {
		t.Errorf("asked: %v", l)
	}
	boss.decide(bk, 200, q, "approve", "")
	fin.askTo(fk, 409, "account.unfreeze", one["id"].(string), "Again", nil)
	w.withdraw(t, 100_000)
	if outs() != 1 {
		t.Errorf("after unfreezing: %d sent", outs())
	}

	// From their pages, those whose it is are told, without the reason.
	freeze(201, "person/"+w.toluID.String(), map[string]any{"person": w.toluID.String()})
	w.srv.WaitBackground()
	w.told(t, "ending 6789")
	for _, p := range w.pushed() {
		if strings.Contains(p, "hidden words") {
			t.Errorf("the reason was told: %s", p)
		}
	}
	id2 := sup.must(200, "GET", "/v1/ops/money/frozen", nil)["frozen"].([]any)[0].(map[string]any)["id"].(string)
	q = fin.askTo(fk, 201, "account.unfreeze", id2, "It was them", nil)
	boss.decide(bk, 200, q, "approve", "")
	freeze(201, "business/"+id, map[string]any{"tenant": id})
	if n := w.count(t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'payouts.freeze'`, id); n != 1 {
		t.Errorf("in the business's own log: %d", n)
	}
}
