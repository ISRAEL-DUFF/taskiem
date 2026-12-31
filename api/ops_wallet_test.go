package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/ops"
)

// A business's wallet without an account number: staff see why, ask
// iswallet again, read back what was paid in that nobody heard of, and see
// how its withdrawals went. It is in the business's own log.
func TestOpsWalletOfABusiness(t *testing.T) {
	ctx := context.Background()
	w := newYouPayWorld(t)
	w.srv.RequireAdminPasskeys = false
	w.srv.Ops = &api.OpsSettings{}
	w.srv.AccountRails = &invoicing.RegistryRails{Pool: w.env.DB.App, Registry: w.env.Registry, Vault: w.env.Vault, Guard: w.env.Egress}
	owner := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	id := tenantOf(t, owner)
	page := "/v1/ops/tenants/" + id + "/wallet"
	sup, sk := enrolOperator(t, w.world, "sup@taskiem.test", ops.Support)
	eng, _ := enrolOperator(t, w.world, "eng@taskiem.test", ops.Engineer)
	eng.must(403, "GET", page, nil)
	look := func() map[string]any {
		t.Helper()
		x, _ := sup.must(200, "GET", page, nil)["wallet"].(map[string]any)
		return x
	}
	if x := look(); x != nil {
		t.Fatalf("before it has one: %v", x)
	}
	ask := func(want int) map[string]any {
		t.Helper()
		return sup.must(want, "POST", page+"/number", map[string]any{"reason": "Case 12", "step_up": sup.stepUp(sk, "ops.wallet.number", id)})
	}
	ask(409)

	w.sv.RefuseNumbers("KYC_REQUIRED")
	owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "ada@obi.test", "bvn": "22212345678"})
	x := look()
	if x["has_number"] != false || x["problem"] != "KYC_REQUIRED" || strings.Contains(toJSON(x), "bvn") || strings.Contains(toJSON(x), "w_") {
		t.Fatalf("refused a number: %v", x)
	}
	if out := ask(200); out["came"] != "refused" || out["problem"] != "KYC_REQUIRED" {
		t.Errorf("asked again: %v", out)
	}
	w.sv.Off(true)
	ask(502)
	w.sv.Off(false)
	w.sv.RefuseNumbers("")
	sup.must(403, "POST", page+"/number", map[string]any{"reason": "Case 12", "step_up": sup.stepUp(sk, "ops.wallet.number", uuid.NewString())})
	if out := ask(200); out["came"] != "issued" || strings.Contains(toJSON(out), "88") {
		t.Errorf("then: %v", out)
	}
	ask(409)
	if x := look(); x["has_number"] != true || x["problem"] != "" || x["bank"] != "Wema Bank" || strings.Contains(toJSON(x), `"88`) {
		t.Errorf("with a number: %v", x)
	}
	if n := w.count(t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'wallet.number.ask' AND actor_id = 'operator:sup@taskiem.test'`, id); n != 3 {
		t.Errorf("in its log %d times", n)
	}

	// Money that came in 20 days ago, and nobody told Taskiem.
	var wallet, ref string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT wallet_id, account_reference FROM receive_money WHERE tenant_id = $1`, id).Scan(&wallet, &ref); err != nil {
		t.Fatal(err)
	}
	w.sv.Credit(wallet, ref, "OLD1", 250_000, time.Now().AddDate(0, 0, -20))
	back := func(want, days int) map[string]any {
		t.Helper()
		return sup.must(want, "POST", page+"/read-back", map[string]any{"days": days, "reason": "Case 12", "step_up": sup.stepUp(sk, "ops.wallet.read_back", id+"/"+itoa(days))})
	}
	back(422, 0)
	back(422, 91)
	if out := back(200, 7); out["read"] != float64(0) || out["all"] != true {
		t.Errorf("a week back: %v", out)
	}
	for i, found := range []float64{1, 0} {
		if out := back(200, 30); out["read"] != float64(1) || out["found"] != found {
			t.Errorf("a month back, time %d: %v", i, out)
		}
	}
	if n := w.count(t, `SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND direction = 'in' AND amount_kobo = 250000`, id); n != 1 {
		t.Errorf("recorded %d times", n)
	}
	w.sv.Off(true)
	back(502, 30)
	w.sv.Off(false)
	if n := w.count(t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'wallet.read_back'`, id); n != 4 {
		t.Errorf("read back in its log %d times", n)
	}

	// The whole platform's.
	h := eng.must(200, "GET", "/v1/ops/money/health", nil)
	if m := h["wallets"].(map[string]any); m["wallets"] != float64(1) || m["in_day"] != float64(1) || m["read_back"] != float64(1) || h["iswallet"] != nil {
		t.Errorf("health: %v", h)
	}
	eng.must(403, "GET", "/v1/ops/money/wallets", nil)
	trouble := func() string {
		t.Helper()
		return toJSON(sup.must(200, "GET", "/v1/ops/money/wallets", nil)["wallets"])
	}
	if got := trouble(); got != "[]" {
		t.Errorf("nothing is wrong: %s", got)
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`UPDATE receive_money SET account_number = NULL, created_at = now() - interval '2 hours' WHERE tenant_id = $1`, id)
	exec(`UPDATE money_lookbacks SET failures = 3, last_error = 'iswallet 503 UNAVAILABLE' WHERE tenant_id = $1`, id)
	if got := trouble(); !strings.Contains(got, "no_number") || !strings.Contains(got, "not_read") || !strings.Contains(got, "Ada Obi Stores") {
		t.Errorf("two things wrong: %s", got)
	}
	if !sup.needs()["wallets"] {
		t.Error("Home does not say so")
	}
}

func itoa(n int) string { return strings.TrimSpace(toJSON(n)) }

// How a business's withdrawals went, one by one, and one whose last failed.
func TestOpsWalletWithdrawals(t *testing.T) {
	ctx := context.Background()
	w := newYouPayWorld(t)
	w.srv.RequireAdminPasskeys = false
	w.srv.Ops = &api.OpsSettings{}
	owner := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	id := tenantOf(t, owner)
	w.pin(t, userID(t, owner))
	owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "ada@obi.test", "bvn": "22212345678"})
	owner.must(200, "PUT", "/v1/settings/receive-money/withdrawals", map[string]any{"bank_code": "058", "bank_name": "GTBank", "account_number": "0123456789", "pin": fpPin})
	var wallet string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT wallet_id FROM receive_money WHERE tenant_id = $1`, id).Scan(&wallet); err != nil {
		t.Fatal(err)
	}
	w.sv.SetBalance(wallet, 100_000_000)
	withdraw := func(kobo int64) {
		t.Helper()
		run := owner.must(201, "POST", "/v1/receive-money/withdraw", map[string]any{"amount_kobo": kobo, "pin": fpPin}, "Idempotency-Key", uuid.NewString())["run_id"].(string)
		w.env.Drain(t)
		var step string
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT step_id FROM approvals WHERE run_id = $1`, run).Scan(&step); err == nil {
			owner.do("POST", "/v1/approvals/"+run+"/"+step, map[string]any{"decision": "approved"})
			w.env.Drain(t)
		}
	}
	fin, _ := enrolOperator(t, w.world, "fin@taskiem.test", ops.Finance)
	// Someone in the business said no to one: nothing is wrong with it.
	run := owner.must(201, "POST", "/v1/receive-money/withdraw", map[string]any{"amount_kobo": 70_000, "pin": fpPin}, "Idempotency-Key", uuid.NewString())["run_id"].(string)
	w.env.Drain(t)
	var asked, ended string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT step_id FROM approvals WHERE run_id = $1`, run).Scan(&asked); err != nil {
		t.Fatal(err)
	}
	owner.must(200, "POST", "/v1/approvals/"+run+"/"+asked, map[string]any{"decision": "rejected"})
	w.env.Drain(t)
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status FROM runs WHERE id = $1`, run).Scan(&ended); err != nil {
		t.Fatal(err)
	}
	if got := toJSON(fin.must(200, "GET", "/v1/ops/money/wallets", nil)); strings.Contains(got, id) {
		t.Errorf("said no to (%s): %s", ended, got)
	}
	if x := fin.must(200, "GET", "/v1/ops/tenants/"+id+"/wallet", nil)["wallet"].(map[string]any); len(x["trouble"].([]any)) != 0 {
		t.Errorf("said no to (%s): %v", ended, x)
	}
	withdraw(100_000)
	look := func() map[string]any {
		t.Helper()
		return fin.must(200, "GET", "/v1/ops/tenants/"+id+"/wallet", nil)["wallet"].(map[string]any)
	}
	x := look()
	if sent := x["withdrawals"].([]any); len(sent) != 1 || sent[0].(map[string]any)["status"] != "settled" || sent[0].(map[string]any)["amount_kobo"] != float64(100_000) || len(x["trouble"].([]any)) != 0 || x["bank_set"] != true {
		t.Fatalf("one went: %v", x)
	}
	w.sv.RefuseNextPayout("PROVIDER_REJECTED")
	withdraw(200_000)
	x = look()
	bad := x["trouble"].([]any)
	if len(bad) != 1 || bad[0].(map[string]any)["status"] != "failed" || bad[0].(map[string]any)["sweep"] != false || bad[0].(map[string]any)["fault"] == nil || strings.Contains(toJSON(x), "0123456789") {
		t.Fatalf("one refused: %v", x)
	}
	if got := toJSON(fin.must(200, "GET", "/v1/ops/money/wallets", nil)); !strings.Contains(got, `"failed"`) {
		t.Errorf("its last failed: %s", got)
	}
	withdraw(50_000)
	if got := toJSON(fin.must(200, "GET", "/v1/ops/money/wallets", nil)); strings.Contains(got, `"failed"`) {
		t.Errorf("and the next went: %s", got)
	}
}

// Finance see how a person's own wallet does from their account; nobody
// else sees that they have one.
func TestOpsWalletOfAPerson(t *testing.T) {
	w := newStuckWorld(t)
	w.srv.RequireAdminPasskeys = false
	w.srv.Ops = &api.OpsSettings{}
	w.withdraw(t, 500_000)
	open := func(c *opsClient) map[string]any {
		t.Helper()
		return c.must(200, "POST", "/v1/ops/accounts/"+w.toluID.String(), map[string]any{"why": "Case 12"})["person"].(map[string]any)
	}
	fin, _ := enrolOperator(t, w.world, "fin@taskiem.test", ops.Finance)
	x, _ := open(fin)["wallet"].(map[string]any)
	if x == nil || x["has_number"] != true || x["status"] != "active" || x["space"] != w.space.String() || strings.Contains(toJSON(x), "500000") || strings.Contains(toJSON(x), `"88`) {
		t.Fatalf("Finance: %v", x)
	}
	fin.must(404, "GET", "/v1/ops/tenants/"+w.space.String()+"/wallet", nil)
	sup, _ := enrolOperator(t, w.world, "sup@taskiem.test", ops.Support)
	if _, there := open(sup)["wallet"]; there {
		t.Error("Support see it")
	}
	if got := toJSON(fin.must(200, "GET", "/v1/ops/money/wallets", nil)); strings.Contains(got, w.space.String()) {
		t.Errorf("listed among businesses: %s", got)
	}
}

// Taskiem's own key at iswallet is tried: refused, or not answered, is a
// money job that cannot finish.
func TestAskIswallet(t *testing.T) {
	ctx := context.Background()
	w := newYouPayWorld(t)
	if err := w.srv.AskIswallet(ctx); err != nil {
		t.Fatalf("it answers: %v", err)
	}
	w.sv.Off(true)
	err := w.srv.AskIswallet(ctx)
	if err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatalf("it is down: %v", err)
	}
	jobwatch.Began(ctx, w.env.DB.App, nil, jobwatch.Iswallet)
	jobwatch.Beat(ctx, w.env.DB.App, nil, jobwatch.Iswallet, err)
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE background_jobs SET last_ok_at = now() - interval '21 minutes' WHERE job = $1`, jobwatch.Iswallet); err != nil {
		t.Fatal(err)
	}
	jobs, err := jobwatch.States(ctx, w.env.DB.App)
	if err != nil {
		t.Fatal(err)
	}
	if lines := jobwatch.Problems(jobs); len(lines) != 1 || !strings.Contains(lines[0], "asking iswallet whether it answers") {
		t.Errorf("the alarm: %v %v", lines, err)
	}
}
