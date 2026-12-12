package api_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/webauthn"
	"github.com/israel-duff/taskiem/engine/webauthn/webauthntest"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// paysFlow is a workflow of the business's own that pays: the transfer
// behind an approval that shows what is sent.
const paysFlow = `{"schema":"wd/v1","id":"wf_payout","version":1,"name":"Payout","trigger":{"type":"manual"},
  "steps":[{"id":"ok","type":"approval","config":{"role":"owner","subject":{"amount":5000,"id":"=run.id + ':pay'"}}},
  {"id":"pay","type":"connector","connector":"fakepay@1","action":"transfer","needs":["ok"],"when":"=steps.ok.output.decision == 'approved'",
   "input":{"amount":5000,"logical_id":"=run.id + ':pay'"}}]}`

// paysBare is the same transfer with nothing before it.
const paysBare = `{"schema":"wd/v1","id":"wf_payout","version":1,"name":"Payout","trigger":{"type":"manual"},
  "steps":[{"id":"pay","type":"connector","connector":"fakepay@1","action":"transfer","input":{"amount":5000,"logical_id":"=run.id + ':pay'"}}]}`

// moneyWorld is a business with an owner who has a passkey, an admin, and
// a chat.
func moneyWorld(t *testing.T) (*waWorld, *client, *webauthntest.Authenticator, *client) {
	t.Helper()
	w := newWAWorld(t)
	withPasskeys(w.world)
	owner := w.tenant(t, "Ada Foods", "ada@money.test")
	key := addPasskey(t, owner, "Phone")
	admin := w.member(t, owner, "admin@money.test", "admin")
	return w, owner, key, admin
}

// withPasskeys lets a world's people add and use passkeys.
func withPasskeys(w *world) {
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.LoginBurst = 100
}

// saveDraft saves doc as a new workflow's first version.
func saveDraft(t *testing.T, c *client, doc string) string {
	t.Helper()
	return c.must(201, "POST", "/v1/workflows", map[string]any{"name": "Payout", "definition": json.RawMessage(doc)})["id"].(string)
}

// ownerPublishes publishes version 1 of a paying workflow as its owner,
// with the passkey asked for it.
func ownerPublishes(t *testing.T, owner *client, key *webauthntest.Authenticator, wf string) {
	t.Helper()
	path := "/v1/workflows/" + wf + "/versions/1/publish"
	asked := owner.must(403, "POST", path, nil)
	if asked["step_up"] != "required" || asked["operation"] != "workflow.publish" {
		t.Fatalf("the owner was not asked for a passkey: %v", asked)
	}
	owner.must(200, "POST", path, map[string]any{"passkey": stepUp(t, owner, key, "workflow.publish", asked["target"].(string))})
}

// publishPaying saves doc, a workflow that pays, and publishes it as its
// owner does: with a passkey, added here.
func publishPaying(t *testing.T, w *world, owner *client, doc string) (string, *webauthntest.Authenticator) {
	t.Helper()
	withPasskeys(w)
	key := addPasskey(t, owner, "Phone")
	wf := saveDraft(t, owner, doc)
	ownerPublishes(t, owner, key, wf)
	return wf, key
}

// approveToPay gives run's approval (the step ok) as the owner, with a
// passkey, and lets the run go on.
func approveToPay(t *testing.T, w *world, owner *client, key *webauthntest.Authenticator, run string) {
	t.Helper()
	w.env.Drain(t)
	owner.must(200, "POST", "/v1/approvals/"+run+"/ok", map[string]any{"decision": "approved", "passkey": stepUp(t, owner, key, "approval.decide", run+"/ok/approved")})
	w.env.Drain(t)
}

func versionState(t *testing.T, w *waWorld, wf string) (state string) {
	t.Helper()
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT state FROM workflow_versions WHERE workflow_id = $1 AND version = 1`, wf).Scan(&state); err != nil {
		t.Fatal(err)
	}
	return state
}

// A workflow with a step that sends money out is an owner's to publish
// (findings PAY-1, AUTHZ-2; the founder's decision 2): an admin saves it
// as a draft and cannot publish it, with a key or without.
func TestAdminCannotPublishAWorkflowThatPays(t *testing.T) {
	w, owner, key, admin := moneyWorld(t)
	wf := saveDraft(t, admin, paysFlow)
	path := "/v1/workflows/" + wf + "/versions/1/publish"
	if code, body := admin.do("POST", path, nil); code != 403 || body["code"] != "owner_publishes" {
		t.Fatalf("an admin published a workflow that pays: %d %v", code, body)
	}
	adminKey := keyFor(t, admin, "", "workflow.edit", "workflow.publish", "workflow.read")
	if code, body := adminKey.do("POST", path, nil); code != 403 {
		t.Fatalf("an admin's API key published a workflow that pays: %d %v", code, body)
	}
	ownerKey := keyForPasskey(t, owner, key, "", "workflow.edit", "workflow.publish", "workflow.read")
	if code, body := ownerKey.do("POST", path, nil); code != 403 {
		t.Fatalf("the owner's API key published a workflow that pays: %d %v", code, body)
	}
	// Nor with a passkey of the admin's own.
	adminPasskey := addPasskey(t, admin, "Laptop")
	if code, body := admin.do("POST", path, map[string]any{"passkey": adminPasskey.Assert(challengeFrom(t, admin.must(200, "POST", "/v1/me/step-up/options",
		map[string]any{"operation": "workflow.publish", "target": wf + "/1"}))).JSON()}); code != 403 {
		t.Fatalf("an admin published a workflow that pays with their own passkey: %d %v", code, body)
	}
	if st := versionState(t, w, wf); st != "draft" {
		t.Fatalf("the version is %s", st)
	}
	// The owner does, and a workflow that pays nothing is still an admin's.
	ownerPublishes(t, owner, key, wf)
	plain := admin.must(201, "POST", "/v1/workflows", map[string]any{"name": "Plain", "definition": json.RawMessage(waPayFlow)})["id"].(string)
	admin.must(200, "POST", "/v1/workflows/"+plain+"/versions/1/publish", nil)
}

// The owner publishes it only with a passkey asked for that version: not
// with nothing, not with an authenticator code, not with a passkey asked
// for something else.
func TestOwnerPublishesAWorkflowThatPaysOnlyWithAPasskey(t *testing.T) {
	w, owner, key, _ := moneyWorld(t)
	wf := saveDraft(t, owner, paysFlow)
	path := "/v1/workflows/" + wf + "/versions/1/publish"
	asked := owner.must(403, "POST", path, nil)
	if asked["step_up"] != "required" || asked["code"] != "owner_publishes" {
		t.Fatalf("with no passkey: %v", asked)
	}
	if code, body := owner.do("POST", path, map[string]any{"totp": "000000"}); code != 403 {
		t.Fatalf("with an authenticator code: %d %v", code, body)
	}
	other := saveDraft(t, owner, paysFlow)
	otherTarget := owner.must(403, "POST", "/v1/workflows/"+other+"/versions/1/publish", nil)["target"].(string)
	if code, body := owner.do("POST", path, map[string]any{"passkey": stepUp(t, owner, key, "workflow.publish", otherTarget)}); code != 403 {
		t.Fatalf("with a passkey asked for another workflow: %d %v", code, body)
	}
	if code, body := owner.do("POST", path, map[string]any{"passkey": stepUp(t, owner, key, "account.reauth", "passkey.add")}); code != 403 {
		t.Fatalf("with a passkey asked for something else: %d %v", code, body)
	}
	if st := versionState(t, w, wf); st != "draft" {
		t.Fatalf("the version is %s", st)
	}
	owner.must(200, "POST", path, map[string]any{"passkey": stepUp(t, owner, key, "workflow.publish", asked["target"].(string))})
	if st := versionState(t, w, wf); st != "published" {
		t.Fatalf("after the owner's passkey the version is %s", st)
	}
}

// A paying step with no approval before it is not published at all: the
// author is told to put one there.
func TestWorkflowThatPaysWithNoApprovalIsNotPublished(t *testing.T) {
	w, owner, key, _ := moneyWorld(t)
	wf := saveDraft(t, owner, paysBare)
	path := "/v1/workflows/" + wf + "/versions/1/publish"
	code, body := owner.do("POST", path, nil)
	if code == 403 && body["target"] != nil {
		code, body = owner.do("POST", path, map[string]any{"passkey": stepUp(t, owner, key, "workflow.publish", body["target"].(string))})
	}
	if code != 422 || !strings.Contains(toJSON(body), "no approval comes before it") {
		t.Fatalf("a paying workflow with no approval: %d %v", code, body)
	}
	if st := versionState(t, w, wf); st != "draft" {
		t.Fatalf("the version is %s", st)
	}
}

// However a run of a paying workflow is started (a person on the run API,
// an API key, a chat's run, a schedule, a webhook), nothing is sent until
// its approval is given: the run waits there. Approved by the owner with
// a passkey, it pays, once.
func TestPayingWorkflowSendsNothingWithoutItsApproval(t *testing.T) {
	ctx := context.Background()
	w, owner, key, admin := moneyWorld(t)
	owner.must(201, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "fakepay@1", "name": "main", "credentials": map[string]string{}})
	wf := saveDraft(t, admin, paysFlow)
	ownerPublishes(t, owner, key, wf)
	tenant := uuid.MustParse(tenantOf(t, owner))
	paid := func(run string) int { return w.env.Provider.Executions(run + ":pay") }

	runs := map[string]string{}
	runs["a person on the run API"] = admin.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{})["run_id"].(string)
	apiKey := keyFor(t, admin, "prod", "run.start", "run.read")
	runs["an API key"] = apiKey.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{})["run_id"].(string)
	const on = "+2348010000077"
	w.bind(t, admin, on)
	w.say(t, on, "run payout")
	if got := w.send(t, on, whatsapptest.ButtonReply("yes", "Yes, run it")); len(got) != 1 || !strings.Contains(got[0].Text, "Started Payout") {
		t.Fatalf("the chat's run: %+v", got)
	}
	var chatRun string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id::text FROM runs WHERE workflow_id = $1 AND NOT (id::text = ANY($2))`, wf,
		[]string{runs["a person on the run API"], runs["an API key"]}).Scan(&chatRun); err != nil {
		t.Fatal(err)
	}
	runs["a chat's run"] = chatRun
	for name, by := range map[string]string{"a schedule": "schedule", "a webhook": "webhook"} {
		ref, _, err := w.env.Store.StartRun(ctx, runtime.StartRequest{TenantID: tenant, WorkflowID: uuid.MustParse(wf), Version: 1, Environment: "prod",
			Trigger: map[string]any{"type": by, "body": map[string]any{}}, StartedBy: by})
		if err != nil {
			t.Fatal(err)
		}
		runs[name] = ref.ID.String()
	}
	w.env.Drain(t)
	for name, run := range runs {
		if n := paid(run); n != 0 {
			t.Errorf("started by %s: the transfer was sent %d times with no approval", name, n)
		}
		if st := owner.must(200, "GET", "/v1/runs/"+run, nil)["run"].(map[string]any)["status"]; st != "waiting" {
			t.Errorf("started by %s: the run is %v, not waiting for its approval", name, st)
		}
	}

	// The approval takes a passkey, whatever its step says; the owner's
	// pays, once.
	run := runs["an API key"]
	path := "/v1/approvals/" + run + "/ok"
	if code, body := owner.do("POST", path, map[string]any{"decision": "approved"}); code != 403 {
		t.Fatalf("approved with no passkey: %d %v", code, body)
	}
	owner.must(200, "POST", path, map[string]any{"decision": "approved", "passkey": stepUp(t, owner, key, "approval.decide", run+"/ok/approved")})
	w.env.Drain(t)
	if n := paid(run); n != 1 {
		t.Fatalf("approved by the owner with a passkey: sent %d times: %s", n, toJSON(owner.must(200, "GET", "/v1/runs/"+run, nil)["events"]))
	}
	for name, other := range runs {
		if other != run && paid(other) != 0 {
			t.Errorf("started by %s: paid on another run's approval", name)
		}
	}
}

// The managed Pay one person still pays, on the worker, once the payment
// is confirmed with a passkey; and is not started by hand with a body
// written in.
func TestManagedPayStillPaysAfterAPasskeyConfirm(t *testing.T) {
	ctx := context.Background()
	var transfers atomic.Int64
	var sentTo atomic.Value
	rail := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "application/json")
		body, _ := io.ReadAll(r.Body)
		var in map[string]any
		_ = json.Unmarshal(body, &in)
		switch {
		case r.URL.Path == "/bank":
			_, _ = rw.Write([]byte(`{"status":true,"data":[{"name":"Access Bank","code":"044"}]}`))
		case r.URL.Path == "/bank/resolve":
			_, _ = rw.Write([]byte(`{"status":true,"data":{"account_number":"` + r.URL.Query().Get("account_number") + `","account_name":"BAYO RICE MILLS"}}`))
		case r.URL.Path == "/balance":
			_, _ = rw.Write([]byte(`{"status":true,"data":[{"currency":"NGN","balance":100000000}]}`))
		case r.URL.Path == "/transferrecipient":
			sentTo.Store(in["account_number"])
			_, _ = rw.Write([]byte(`{"status":true,"data":{"recipient_code":"RCP_bayo","details":{"account_number":"0123456789","account_name":"BAYO RICE MILLS","bank_code":"044"}}}`))
		case r.URL.Path == "/transfer" && r.Method == "POST":
			transfers.Add(1)
			ref, _ := in["reference"].(string)
			_, _ = rw.Write([]byte(`{"status":true,"data":{"reference":"` + ref + `","transfer_code":"TRF_1","status":"success","amount":4500000,"currency":"NGN","fees_breakdown":null}}`))
		case strings.HasPrefix(r.URL.Path, "/transfer/verify/"):
			_, _ = rw.Write([]byte(`{"status":true,"data":{"reference":"` + strings.TrimPrefix(r.URL.Path, "/transfer/verify/") + `","transfer_code":"TRF_1","status":"success","amount":4500000,"currency":"NGN"}}`))
		default:
			rw.WriteHeader(http.StatusNotFound)
			_, _ = rw.Write([]byte(`{"status":false,"message":"not found"}`))
		}
	}))
	t.Cleanup(rail.Close)
	w, owner, key := payWorldAt(t, rail.URL)
	code, body := payBayo(t, owner, key, 4500000)
	if code != 202 {
		t.Fatalf("the payment: %d %v", code, body)
	}
	w.env.Drain(t)
	if n := transfers.Load(); n != 1 || sentTo.Load() != "0123456789" {
		run := body["payment"].(map[string]any)["run_id"].(string)
		t.Fatalf("the confirmed payment was sent %d times, to %v: %s", n, sentTo.Load(), toJSON(owner.must(200, "GET", "/v1/runs/"+run, nil)["events"]))
	}

	// By hand, with a body written in: refused, and nothing more is sent.
	var wf string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT workflow_id::text FROM pay_settings`).Scan(&wf); err != nil {
		t.Fatal(err)
	}
	if code, body := owner.do("POST", "/v1/workflows/"+wf+"/runs", map[string]any{"input": map[string]any{"payment_id": uuid.NewString(), "payee": "x",
		"bank_code": "044", "account_number": "0999999999", "amount_kobo": 900000}}); code != 403 {
		t.Fatalf("Pay one person was started by hand: %d %v", code, body)
	}
	w.env.Drain(t)
	if n := transfers.Load(); n != 1 {
		t.Fatalf("after the hand start: %d transfers", n)
	}
}

// The approval rules Taskiem keeps (who approves a payment, a withdrawal)
// are written by its own settings alone, not through the policy routes
// (finding AUTHZ-2).
func TestTaskiemPoliciesAreNotWrittenThroughThePolicyRoutes(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	admin := addMember(t, w, owner, "ade", "admin")
	anyone := json.RawMessage(`{"rules":[{"levels":[{"role":"viewer"}]}]}`)
	for _, name := range []string{"taskiem_payments", "taskiem_withdrawals", "taskiem_anything"} {
		for who, c := range map[string]*client{"an admin": admin, "the owner": owner} {
			if code, body := c.do("PUT", "/v1/policies/"+name, map[string]any{"document": anyone}); code != 403 {
				t.Errorf("%s wrote the policy %s: %d %v", who, name, code, body)
			}
		}
	}
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM approval_policies WHERE name LIKE 'taskiem\_%'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("policies written: %d %v", n, err)
	}
	admin.must(201, "PUT", "/v1/policies/payouts", map[string]any{"document": anyone})
}

// A tool's care holds on the run API too (finding ENG-2): one that asks
// before it runs, by its steps or by the owner's always ask, is started
// as the tool, by a person; one that only reads still starts here.
func TestToolThatAsksIsNotStartedOnTheRunAPI(t *testing.T) {
	w := newWAWorld(t)
	owner := w.tenant(t, "Acme", "owner@care.test")
	def := func(id, name, command, step string) json.RawMessage {
		return json.RawMessage(`{"schema":"wd/v1","id":"` + id + `","version":1,"name":"` + name + `","trigger":{"type":"manual"},
			"outputs":[{"name":"left","type":"integer","title":"Left","description":"Days left","value":"=1"}],
			"inputs":{"schema":{"type":"object","properties":{}}},
			"tool":{"name":"` + name + `","command":"` + command + `","about":"Days of leave left","answer":{"type":"text","text":"=string(outputs.left) + ' days'"}},
			"steps":[` + step + `]}`)
	}
	read := `{"id":"look","type":"transform","config":{"output":{"left":1}}}`
	tell := `{"id":"tell","type":"http","config":{"method":"POST","class":"unsafe_write","url":"https://api.example.com/leave","body":{"asked":true}}}`
	publish := func(doc json.RawMessage) string {
		wf := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "tool", "definition": doc})["id"].(string)
		owner.must(200, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil)
		return wf
	}
	reads, writes := publish(def("wf_leave", "Leave left", "leave-left", read)), publish(def("wf_ask", "Ask leave", "ask-leave", tell))
	key := keyFor(t, owner, "prod", "run.start", "run.read")
	for who, c := range map[string]*client{"a member": owner, "an API key": key} {
		c.must(201, "POST", "/v1/workflows/"+reads+"/runs", map[string]any{})
		if code, body := c.do("POST", "/v1/workflows/"+writes+"/runs", map[string]any{}); code != 403 {
			t.Errorf("%s started a tool that asks yes on the run API: %d %v", who, code, body)
		}
	}
	// The owner's always ask holds here as well.
	owner.must(204, "PUT", "/v1/tools/leave-left/settings", map[string]any{"always_ask": true})
	if code, body := key.do("POST", "/v1/workflows/"+reads+"/runs", map[string]any{}); code != 403 {
		t.Errorf("an API key started a tool the owner made always ask: %d %v", code, body)
	}
	var runs int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM runs WHERE workflow_id = $1`, writes).Scan(&runs); err != nil || runs != 0 {
		t.Fatalf("runs of the tool that asks: %d %v", runs, err)
	}
}

// A workflow that starts on a webhook is not started by hand with a body
// written in (finding ENG-3): not on the run API, and a chat's run does
// not offer it. An owner can still try it, and in dev so can someone who
// may publish.
func TestWebhookWorkflowIsNotStartedByHand(t *testing.T) {
	w := newWAWorld(t)
	owner := w.tenant(t, "Acme", "owner@hook.test")
	operator := w.member(t, owner, "op@hook.test", "operator")
	admin := w.member(t, owner, "adm@hook.test", "admin")
	wf := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Order paid", "definition": hookFlow("trigger.body.paid")})["id"].(string)
	owner.must(200, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil)
	forged := map[string]any{"environment": "prod", "input": map[string]any{"paid": true, "order": "A-1"}}
	for who, c := range map[string]*client{"an operator": operator, "an admin": admin, "an owner's API key": keyFor(t, owner, "prod", "run.start")} {
		if code, body := c.do("POST", "/v1/workflows/"+wf+"/runs", forged); code != 403 {
			t.Errorf("%s started a webhook's workflow by hand: %d %v", who, code, body)
		}
	}
	forged["environment"] = "dev"
	if code, body := operator.do("POST", "/v1/workflows/"+wf+"/runs", forged); code != 403 {
		t.Errorf("an operator started a webhook's workflow by hand in dev: %d %v", code, body)
	}
	admin.must(201, "POST", "/v1/workflows/"+wf+"/runs", forged)
	const on = "+2348010000078"
	w.bind(t, operator, on)
	if r := w.say(t, on, "run order paid"); !strings.Contains(r, "No workflow") {
		t.Errorf("a chat's run offered a webhook's workflow: %q", r)
	}
	var runs int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM runs WHERE workflow_id = $1 AND environment = 'prod'`, wf).Scan(&runs); err != nil || runs != 0 {
		t.Fatalf("runs in prod: %d %v", runs, err)
	}
	// The owner tries it where it runs.
	forged["environment"] = "prod"
	owner.must(201, "POST", "/v1/workflows/"+wf+"/runs", forged)
}
