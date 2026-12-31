package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ops"
)

// Payments out on hold: one of the staff stops a business's, a person's or
// everyone's at once; two take it off. Money that comes in is recorded all
// the while, and those whose money it is are told.
func TestOpsPayoutsOnHold(t *testing.T) {
	ctx := context.Background()
	w := newStuckWorld(t)
	w.srv.RequireAdminPasskeys = false
	w.srv.Ops = &api.OpsSettings{}
	owner := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	id := tenantOf(t, owner)
	w.pin(t, userID(t, owner))
	owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "ada@obi.test", "bvn": "22212345678"})
	owner.must(200, "PUT", "/v1/settings/receive-money/withdrawals", map[string]any{"bank_code": "058", "bank_name": "GTBank", "account_number": "0123456789", "pin": fpPin})
	var wallet, ref, number, spaceWallet, spaceRef, spaceNumber string
	for _, x := range []struct {
		id        any
		a, b, num *string
	}{{id, &wallet, &ref, &number}, {w.space, &spaceWallet, &spaceRef, &spaceNumber}} {
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT wallet_id, account_reference, account_number FROM receive_money WHERE tenant_id = $1`, x.id).Scan(x.a, x.b, x.num); err != nil {
			t.Fatal(err)
		}
	}
	w.sv.SetBalance(wallet, 100_000_000)
	credit := (&youWorld{world: w.world, hooks: w.hooks}).credit
	outs := func() int { return len(w.sv.Outflows()) }
	in := func(tenant any) int {
		return w.count(t, `SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND direction = 'in' AND status = 'settled'`, tenant)
	}
	body := func() (map[string]any, string, string) {
		return map[string]any{"amount_kobo": 100_000, "pin": fpPin}, "Idempotency-Key", uuid.NewString()
	}
	withdraw := func(want int) map[string]any {
		t.Helper()
		b, k, v := body()
		return owner.must(want, "POST", "/v1/receive-money/withdraw", b, k, v)
	}
	person := func(want int) map[string]any {
		t.Helper()
		return w.tolu.must(want, "POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 100_000, "pin": fpPin})
	}

	fin, fk := enrolOperator(t, w.world, "fin@taskiem.test", ops.Finance)
	boss, bk := enrolOperator(t, w.world, "ada@taskiem.test", ops.Owner)
	sup, sk := enrolOperator(t, w.world, "sup@taskiem.test", ops.Support)
	put := func(want int, tenant, scope string) map[string]any {
		t.Helper()
		who := tenant
		if who == "" {
			who = "everyone"
		}
		return fin.must(want, "POST", "/v1/ops/money/holds", map[string]any{"tenant": tenant, "scope": scope, "reason": "Case 12: hidden words", "step_up": fin.stepUp(fk, "ops.payouts.hold", who+"/"+scope)})
	}
	lift := func(hold string) {
		t.Helper()
		q := fin.askTo(fk, 201, "payouts.lift", hold, "It was them", nil)
		withdraw(423) // one person's word is not enough
		boss.decide(bk, 200, q, "approve", "")
	}
	sup.must(403, "POST", "/v1/ops/money/holds", map[string]any{"tenant": id, "scope": "all", "reason": "Case 12", "step_up": sup.stepUp(sk, "ops.payouts.hold", id+"/all")})
	put(422, id, "some")
	put(404, uuid.NewString(), "all")

	// One that waits for a yes in the business when the hold is put on.
	waits := withdraw(201)["run_id"].(string)
	w.env.Drain(t)
	var step string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT step_id FROM approvals WHERE run_id = $1`, waits).Scan(&step); err != nil {
		t.Fatal(err)
	}
	hold := put(201, id, "wallets")["id"].(string)
	put(409, id, "wallets")
	if out := withdraw(423); out["code"] != "payouts_held" || !strings.Contains(out["error"].(string), "Nothing was sent") {
		t.Errorf("asked while held: %v", out)
	}
	owner.must(200, "POST", "/v1/approvals/"+waits+"/"+step, map[string]any{"decision": "approved"})
	w.env.Drain(t)
	if n := outs(); n != 0 {
		t.Fatalf("%d left", n)
	}
	if n := w.count(t, `SELECT count(*) FROM runs WHERE id = $1 AND status = 'failed'`, waits); n != 1 {
		t.Error("the one that waited did not end")
	}
	credit(t, wallet, ref, number, "C1", 700_000, "EZE NGOZI")
	if n := in(id); n != 1 {
		t.Errorf("paid in while held: %d recorded", n)
	}
	if n := w.count(t, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND body LIKE '%paused payments%' AND body NOT LIKE '%hidden%'`, id); n == 0 {
		t.Error("its owner is not told")
	}
	if n := w.count(t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'payouts.hold' AND actor_id = 'operator:fin@taskiem.test'`, id); n != 1 {
		t.Error("not in its log")
	}
	x := sup.must(200, "GET", "/v1/ops/tenants/"+id+"/wallet", nil)["wallet"].(map[string]any)
	if x["payouts_held"] != "one" || x["trouble"].([]any)[0].(map[string]any)["fault"].(map[string]any)["class"] != "held" {
		t.Errorf("its wallet, for staff: %v", x)
	}
	if s := owner.must(200, "GET", "/v1/settings/receive-money", nil); s["payouts_held"] != "one" {
		t.Errorf("its wallet, for its owner: %v", s)
	}
	// Somebody else's goes on.
	person(201)
	w.env.Drain(t)
	if n := outs(); n != 1 {
		t.Fatalf("another's: %d left", n)
	}
	lift(hold)
	run := withdraw(201)["run_id"].(string)
	w.env.Drain(t)
	owner.do("POST", "/v1/approvals/"+run+"/"+step, map[string]any{"decision": "approved"})
	w.env.Drain(t)
	if n := outs(); n != 2 {
		t.Errorf("once it is off: %d left", n)
	}

	// A person's.
	hold = put(201, w.space.String(), "wallets")["id"].(string)
	if out := person(423); out["code"] != "payouts_held" {
		t.Errorf("a person's: %v", out)
	}
	if y := w.tolu.must(200, "GET", "/v1/me/wallet", nil)["wallet"].(map[string]any); y["payouts_held"] != "one" {
		t.Errorf("their wallet, for them: %v", y)
	}
	credit(t, spaceWallet, spaceRef, spaceNumber, "C2", 300_000, "EZE NGOZI")
	if n := in(w.space); n != 1 {
		t.Errorf("a person paid in while held: %d recorded", n)
	}
	if got := toJSON(fin.must(200, "GET", "/v1/ops/money/holds", nil)["holds"]); !strings.Contains(got, w.toluID.String()) || strings.Contains(got, "2348031119401") {
		t.Errorf("Finance see: %s", got)
	}
	if got := toJSON(sup.must(200, "GET", "/v1/ops/money/holds", nil)["holds"]); got != "[]" {
		t.Errorf("Support see: %s", got)
	}
	q := fin.askTo(fk, 201, "payouts.lift", hold, "It was them", nil)
	if v := boss.requests("waiting")[0].(map[string]any); v["target_name"] != "A person's own wallet" {
		t.Errorf("the second person reads: %v", v)
	}
	boss.decide(bk, 200, q, "approve", "")
	fin.askTo(fk, 409, "payouts.lift", hold, "Again", nil)

	// Everyone's.
	hold = put(201, "", "all")["id"].(string)
	if out := withdraw(423); !strings.Contains(out["error"].(string), "for everyone") {
		t.Errorf("everyone's, a business: %v", out)
	}
	person(423)
	credit(t, wallet, ref, number, "C3", 800_000, "EZE NGOZI")
	credit(t, spaceWallet, spaceRef, spaceNumber, "C4", 400_000, "EZE NGOZI")
	if a, b := in(id), in(w.space); a != 2 || b != 2 {
		t.Errorf("paid in while everyone's are held: %d and %d recorded", a, b)
	}
	if !fin.needs()["payouts_held"] {
		t.Error("Home does not say so")
	}
	lift(hold)
	person(201)
	w.env.Drain(t)
	if n := outs(); n != 3 {
		t.Errorf("once everyone's is off: %d left", n)
	}
	if past := fin.must(200, "GET", "/v1/ops/money/holds", nil)["past"].([]any); len(past) != 3 {
		t.Errorf("the holds there were: %v", past)
	}
}
