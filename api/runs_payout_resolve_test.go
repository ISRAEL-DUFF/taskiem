package api_test

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/webauthn"
)

const resolveRail = `
manifest: connector/v1
id: parkrail
version: 1.0.0
name: Park Rail
category: payments
kind: rail
auth: { type: none }
base_url: https://api.rail.example
actions:
  send:
    title: Send
    class: idempotent_write
    idempotency: { field: ref, encoding: base32_lower, length: 32, prefix: "tsk_" }
    input:
      type: object
      required: [kobo, account, bank, holder]
      properties:
        kobo: { type: integer }
        account: { type: string }
        bank: { type: string }
        holder: { type: string }
        memo: { type: string }
        ref: { type: string }
    output: { type: object, properties: { id: { type: string }, state: { type: string } } }
    pii:
      - { field: account, category: account_number }
      - { field: holder, category: name }
capabilities:
  pay_bank:
    action: send
    input: { kobo: "=input.amount_kobo", account: "=input.account_number", bank: "=input.bank_code", holder: "=input.account_name", memo: "=input.narration" }
    output: { payout_id: "=output.id", status: settled }
    fixed: { currency: NGN }
    unsupported: [source]
`

// A parked step that pays money out is not an operator's to settle.
// Recording it as paid, or sending it again, asks what paying asks: the
// right to pay, within the person's limit, and their passkey. Without
// those a person may only say it did not happen. A retry goes under the
// key the payout was first sent with.
func TestParkedPayoutIsResolvedOnlyByWhoMayPay(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.LoginBurst = 100
	m, probs := connector.Parse([]byte(resolveRail))
	if len(probs) > 0 {
		t.Fatal(probs)
	}
	var mu sync.Mutex
	var keys []string
	lose := true
	if err := w.env.Registry.Register(&connector.Connector{Manifest: m, Actions: map[string]connector.Action{
		"send": connector.ActionFunc(func(_ context.Context, req connector.Request) (connector.Response, error) {
			mu.Lock()
			defer mu.Unlock()
			keys = append(keys, req.IdempotencyKey)
			if lose {
				return connector.Response{}, effects.ErrIndeterminate // the answer was lost
			}
			return connector.Response{Output: map[string]any{"id": "po_1", "state": "done"}}, nil
		}),
	}}); err != nil {
		t.Fatal(err)
	}
	owner := w.tenant(t, "Ada Foods", "ada@resolve.test")
	biz := uuid.MustParse(tenantOf(t, owner))
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{biz}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type) VALUES ($1, $2, 'prod', 'parkrail', 'rail', 'none')`,
			uuid.Must(uuid.NewV7()), biz)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	wf := w.env.PublishIn(t, biz, `{"schema":"wd/v1","id":"wf_one","version":1,"name":"One","trigger":{"type":"manual"},"steps":[
	  {"id":"pay","type":"capability","uses":"pay_bank","connection":"rail","retry":{"max":0},
	   "input":{"amount_kobo":"=trigger.kobo","bank_code":"058","account_number":"0123456789","account_name":"Bola Ade","narration":"Pay"}}]}`)
	parked := func(kobo int) string {
		t.Helper()
		ref, _, err := w.env.Store.StartRun(ctx, runtime.StartRequest{TenantID: biz, WorkflowID: wf, Version: 1, Environment: "prod", Trigger: map[string]any{"kobo": kobo}})
		if err != nil {
			t.Fatal(err)
		}
		w.env.Drain(t)
		if st, _ := w.env.Store.RunStatus(ctx, ref); st != "needs_reconciliation" {
			t.Fatalf("the payout is not parked: %s", st)
		}
		return ref.ID.String()
	}
	status := func(run string) any {
		t.Helper()
		return owner.must(200, "GET", "/v1/runs/"+run, nil)["run"].(map[string]any)["status"]
	}
	paid := map[string]any{"payout_id": "anything", "status": "settled"}
	run := parked(2000000)
	path := "/v1/runs/" + run + "/steps/pay/resolve"

	// An operator and an admin hold run.resolve, not money.pay.
	operator := w.member(t, owner, "ope@resolve.test", "operator")
	admin := w.member(t, owner, "amaka@resolve.test", "admin")
	addPasskey(t, admin, "Phone")
	for name, c := range map[string]*client{"operator": operator, "admin": admin} {
		if e := c.must(403, "POST", path, map[string]any{"resolution": "completed", "output": paid, "note": "ok"}); e["code"] != "money_pay" {
			t.Fatalf("%s recorded a payout as paid: %v", name, e)
		}
		if e := c.must(403, "POST", path, map[string]any{"resolution": "retry", "note": "ok"}); e["code"] != "money_pay" {
			t.Fatalf("%s sent a payout again: %v", name, e)
		}
	}
	if st := status(run); st != "needs_reconciliation" {
		t.Fatalf("the run moved: %v", st)
	}

	// Someone who may pay: within their limit, and with their passkey.
	owner.must(201, "PUT", "/v1/roles/payer", map[string]any{"permissions": []string{"money.pay", "run.resolve", "run.read"}})
	owner.must(200, "PUT", "/v1/pay-limits/payer", map[string]any{"one_kobo": 1000000, "day_kobo": 10000000})
	clerk := w.member(t, owner, "clerk@resolve.test", "payer")
	ckey := addPasskey(t, clerk, "Phone")
	if e := clerk.must(403, "POST", path, map[string]any{"resolution": "retry", "note": "ok"}); e["code"] != "over_limit" {
		t.Fatalf("over the clerk's limit: %v", e)
	}
	owner.must(200, "PUT", "/v1/pay-limits/payer", map[string]any{"one_kobo": 5000000, "day_kobo": 10000000})
	if e := clerk.must(403, "POST", path, map[string]any{"resolution": "retry", "note": "ok"}); e["step_up"] != "required" || e["operation"] != "run.resolve" {
		t.Fatalf("no passkey asked: %v", e)
	}
	if e := clerk.must(403, "POST", path, map[string]any{"resolution": "retry", "note": "ok", "totp": "123456"}); e["code"] != "passkey" {
		t.Fatalf("an authenticator code: %v", e)
	}
	// What is recorded as paid is a payout, not anything typed.
	if e := clerk.must(400, "POST", path, map[string]any{"resolution": "completed", "output": map[string]any{"ok": true}, "note": "ok",
		"passkey": stepUp(t, clerk, ckey, "run.resolve", run+"/pay")}); !strings.Contains(stringOf(e), "payout") {
		t.Fatalf("a made-up output: %v", e)
	}
	// Sent again: under the key it first went with.
	mu.Lock()
	lose = false
	mu.Unlock()
	clerk.must(200, "POST", path, map[string]any{"resolution": "retry", "note": "the rail shows nothing", "passkey": stepUp(t, clerk, ckey, "run.resolve", run+"/pay")})
	w.env.Drain(t)
	if st := status(run); st != "completed" {
		t.Fatalf("after the retry: %v", st)
	}
	mu.Lock()
	if len(keys) != 2 || keys[0] != keys[1] {
		t.Errorf("the retry went under another key: %v", keys)
	}
	lose = true
	mu.Unlock()

	// Saying it did not happen moves no money: run.resolve is enough.
	run2 := parked(300000)
	operator.must(200, "POST", "/v1/runs/"+run2+"/steps/pay/resolve", map[string]any{"resolution": "failed", "note": "the rail shows nothing"})
	// An API key is not a person who may pay.
	run3 := parked(300000)
	key := keyFor(t, owner, "prod", "run.resolve", "money.pay")
	key.must(403, "POST", "/v1/runs/"+run3+"/steps/pay/resolve", map[string]any{"resolution": "completed", "output": paid, "note": "ok"})
	// The owner has no limit, and confirms with a passkey.
	okey := addPasskey(t, owner, "Phone")
	owner.must(403, "POST", "/v1/runs/"+run3+"/steps/pay/resolve", map[string]any{"resolution": "completed", "output": paid, "note": "ok"})
	owner.must(200, "POST", "/v1/runs/"+run3+"/steps/pay/resolve", map[string]any{"resolution": "completed", "output": paid, "note": "the rail shows it paid",
		"passkey": stepUp(t, owner, okey, "run.resolve", run3+"/pay")})
}
