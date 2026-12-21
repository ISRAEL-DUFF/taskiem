package api_test

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/israel-duff/taskiem/engine/moneyout"
	"github.com/israel-duff/taskiem/engine/wasmconn/wasmtest"
	"github.com/israel-duff/taskiem/engine/webauthn/webauthntest"
)

// payHost is the local address that stands for a payment provider here:
// 127.0.0.1 stays any other host.
const payHost = "127.0.0.2"

// keyedServer counts the requests that came with the business's key.
func keyedServer(t *testing.T, host string) (string, *atomic.Int64) {
	t.Helper()
	var got atomic.Int64
	l, err := net.Listen("tcp4", host+":0")
	if err != nil {
		t.Skipf("no address %s here: %v", host, err)
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer sk_live_rail" {
			got.Add(1)
		}
		_, _ = w.Write([]byte(`{"status":"success"}`))
	}))
	_ = srv.Listener.Close()
	srv.Listener = l
	srv.Start()
	t.Cleanup(srv.Close)
	return srv.URL, &got
}

// keyWorld is moneyWorld with the business's key for a rail kept as a
// secret, a payment provider on payHost and another system on 127.0.0.1.
type keyWorld struct {
	*waWorld
	owner, admin *client
	key          *webauthntest.Authenticator
	rail, other  string
	paid, got    *atomic.Int64
}

func newKeyWorld(t *testing.T) *keyWorld {
	t.Helper()
	w, owner, key, admin := moneyWorld(t)
	k := &keyWorld{waWorld: w, owner: owner, admin: admin, key: key}
	k.rail, k.paid = keyedServer(t, payHost)
	k.other, k.got = keyedServer(t, "127.0.0.1")
	t.Cleanup(moneyout.AlsoPaymentHost(payHost))
	owner.must(204, "PUT", "/v1/secrets/prod/rail_key", map[string]any{"value": "sk_live_rail"})
	w.env.Secrets["rail_key"] = "sk_live_rail" // where this world's workers read secrets
	for _, h := range []string{payHost, "127.0.0.1"} {
		owner.must(204, "POST", "/v1/egress", map[string]any{"environment": "prod", "host": h})
	}
	return k
}

// requestFlow is a workflow whose one step sends the business's key with
// a request that writes; behind an approval when ask.
func requestFlow(method, url string, ask bool) string {
	needs, first := "", ""
	if ask {
		first = `{"id":"ok","type":"approval","config":{"role":"owner","subject":{"amount":"=trigger.body.amount"}}},`
		needs = `"needs":["ok"],"when":"=steps.ok.output.decision == 'approved'",`
	}
	class := `,"class":"unsafe_write","body":{"amount":"=trigger.body.amount"}`
	if method == "GET" {
		class = ""
	}
	return `{"schema":"wd/v1","id":"wf_request","version":1,"name":"Payout","trigger":{"type":"manual"},"steps":[` + first +
		`{"id":"pay","type":"http",` + needs + `"config":{"method":"` + method + `","url":"` + url + `","headers":{"Authorization":"='Bearer ' + secrets.rail_key"}` + class + `}}]}`
}

func publishPath(wf string) string { return "/v1/workflows/" + wf + "/versions/1/publish" }

// refusedAsOwners checks that c may not publish wf because an owner must,
// for why (money_out or key_out).
func refusedAsOwners(t *testing.T, who string, c *client, wf, why string) {
	t.Helper()
	if code, body := c.do("POST", publishPath(wf), nil); code != 403 || body["code"] != "owner_publishes" || body["why"] != why {
		t.Fatalf("%s published it, or was refused for another reason: %d %v", who, code, body)
	}
}

// A request that writes to a payment provider with one of the business's
// keys is a payment by another name. An admin, who may publish and may
// not pay, does not publish it; nor does the owner with no passkey. The
// owner with a passkey does, and each run waits for an approval.
func TestRequestThatPaysWithAKeyIsAnOwnersToPublish(t *testing.T) {
	k := newKeyWorld(t)
	wf := saveDraft(t, k.admin, requestFlow("POST", k.rail+"/transfer", true))
	refusedAsOwners(t, "an admin", k.admin, wf, "money_out")
	refusedAsOwners(t, "an admin's API key", keyFor(t, k.admin, "", "workflow.edit", "workflow.publish", "workflow.read"), wf, "money_out")
	if asked := k.owner.must(403, "POST", publishPath(wf), nil); asked["step_up"] != "required" || asked["why"] != "money_out" {
		t.Fatalf("the owner with no passkey: %v", asked)
	}
	if st := versionState(t, k.waWorld, wf); st != "draft" {
		t.Fatalf("the version is %s", st)
	}

	// With nothing before it, it is not published at all.
	bare := saveDraft(t, k.owner, requestFlow("POST", k.rail+"/transfer", false))
	code, body := k.owner.do("POST", publishPath(bare), nil)
	if code == 403 && body["target"] != nil {
		code, body = k.owner.do("POST", publishPath(bare), map[string]any{"passkey": stepUp(t, k.owner, k.key, "workflow.publish", body["target"].(string))})
	}
	if code != 422 || !strings.Contains(toJSON(body), "no approval comes before it") || !strings.Contains(toJSON(body), "payment provider") {
		t.Fatalf("with no approval: %d %v", code, body)
	}

	ownerPublishes(t, k.owner, k.key, wf)
	run := k.admin.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"input": map[string]any{"amount": 5000}})["run_id"].(string)
	k.env.Drain(t)
	if n := k.paid.Load(); n != 0 {
		t.Fatalf("sent %d times with no approval", n)
	}
	if code, body := k.owner.do("POST", "/v1/approvals/"+run+"/ok", map[string]any{"decision": "approved"}); code != 403 {
		t.Fatalf("approved with no passkey: %d %v", code, body)
	}
	approveToPay(t, k.world, k.owner, k.key, run)
	if n := k.paid.Load(); n != 1 {
		t.Fatalf("approved by the owner with a passkey: sent %d times: %s", n, toJSON(k.owner.must(200, "GET", "/v1/runs/"+run, nil)["events"]))
	}
}

// An address worked out in the run is not known as written: the version
// is the owner's to publish, as one that sends a key outward, with or
// without an approval, and the run decides whether it pays.
func TestRequestWithAKeyToAnAddressNotKnownIsAnOwnersToPublish(t *testing.T) {
	k := newKeyWorld(t)
	flows := map[bool]string{}
	for _, approval := range []bool{false, true} {
		// The approval shows where the request goes, as one for a payment does.
		doc := strings.Replace(requestFlow("POST", "=trigger.body.to", approval), `"subject":{`, `"subject":{"to":"=trigger.body.to",`, 1)
		wf := saveDraft(t, k.admin, doc)
		refusedAsOwners(t, "an admin", k.admin, wf, "key_out")
		ownerPublishes(t, k.owner, k.key, wf)
		flows[approval] = wf
	}
	start := func(wf, to string) string {
		t.Helper()
		run := k.admin.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"input": map[string]any{"amount": 5000, "to": to}})["run_id"].(string)
		k.env.Drain(t)
		return run
	}
	// With no approval: another system's address is called, a payment
	// provider's is not.
	start(flows[false], k.other+"/hook")
	if n := k.got.Load(); n != 1 {
		t.Fatalf("to another system: sent %d times", n)
	}
	run := start(flows[false], k.rail+"/transfer")
	if st := k.owner.must(200, "GET", "/v1/runs/"+run, nil)["run"].(map[string]any)["status"]; k.paid.Load() != 0 || st != "failed" {
		t.Fatalf("to a payment provider with no approval: sent %d times, run %v", k.paid.Load(), st)
	}
	// Behind an approval: the vote takes a passkey, and then it is sent.
	run = start(flows[true], k.rail+"/transfer")
	if code, body := k.owner.do("POST", "/v1/approvals/"+run+"/ok", map[string]any{"decision": "approved"}); code != 403 {
		t.Fatalf("approved with no passkey: %d %v", code, body)
	}
	if n := k.paid.Load(); n != 0 {
		t.Fatalf("sent %d times before the approval", n)
	}
	approveToPay(t, k.world, k.owner, k.key, run)
	if n := k.paid.Load(); n != 1 {
		t.Fatalf("approved by the owner with a passkey: sent %d times: %s", n, toJSON(k.owner.must(200, "GET", "/v1/runs/"+run, nil)["events"]))
	}
}

// The same request to a host that is no payment provider's sends a key
// outward and no money: an owner publishes it, with a passkey, and it
// runs with no approval.
func TestRequestWithAKeyToAnotherHostIsAnOwnersToPublish(t *testing.T) {
	k := newKeyWorld(t)
	wf := saveDraft(t, k.admin, requestFlow("POST", k.other+"/suspend", false))
	refusedAsOwners(t, "an admin", k.admin, wf, "key_out")
	asked := k.owner.must(403, "POST", publishPath(wf), nil)
	if asked["step_up"] != "required" || asked["why"] != "key_out" || !strings.Contains(asked["error"].(string), "sends one of your keys to an outside service") {
		t.Fatalf("the owner with no passkey: %v", asked)
	}
	if code, body := k.owner.do("POST", publishPath(wf), map[string]any{"totp": "000000"}); code != 403 {
		t.Fatalf("with an authenticator code: %d %v", code, body)
	}
	k.owner.must(200, "POST", publishPath(wf), map[string]any{"passkey": stepUp(t, k.owner, k.key, "workflow.publish", asked["target"].(string))})
	run := k.admin.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"input": map[string]any{"amount": 1}})["run_id"].(string)
	k.env.Drain(t)
	if n := k.got.Load(); n != 1 {
		t.Fatalf("sent %d times: %s", n, toJSON(k.owner.must(200, "GET", "/v1/runs/"+run, nil)["events"]))
	}
	if st := k.owner.must(200, "GET", "/v1/runs/"+run, nil)["run"].(map[string]any)["status"]; st != "completed" {
		t.Fatalf("the run is %v", st)
	}
}

// A request that only reads with a key, and one that writes with none,
// are an admin's to publish as before.
func TestReadWithAKeyAndWriteWithNoneAreAnAdminsToPublish(t *testing.T) {
	k := newKeyWorld(t)
	reads := saveDraft(t, k.admin, requestFlow("GET", k.rail+"/balance", false))
	k.admin.must(200, "POST", publishPath(reads), nil)
	noKey := `{"schema":"wd/v1","id":"wf_hook","version":1,"name":"Hook","trigger":{"type":"manual"},
	  "steps":[{"id":"tell","type":"http","config":{"method":"POST","url":"` + k.rail + `/hook","class":"unsafe_write","body":{"text":"hello"}}}]}`
	k.admin.must(200, "POST", publishPath(saveDraft(t, k.admin, noKey)), nil)
}

// The other ways a version goes live hold such a version to its owner
// too: a second person's approval under four-eyes publishing, and a chat.
func TestOtherWaysToPublishHoldAKeySentOutwardToItsOwner(t *testing.T) {
	k := newKeyWorld(t)
	second := k.member(t, k.owner, "second@money.test", "admin")
	doc := requestFlow("POST", k.other+"/suspend", false)

	// A chat cannot take a passkey: the version stays a draft.
	const on = "+2348010000078"
	k.bind(t, k.admin, on)
	chat := k.admin.must(201, "POST", "/v1/workflows", map[string]any{"name": "Suspend", "definition": json.RawMessage(strings.Replace(doc, `"name":"Payout"`, `"name":"Suspend"`, 1))})["id"].(string)
	said := k.say(t, on, "publish Suspend")
	if st := versionState(t, k.waWorld, chat); st != "draft" {
		t.Fatalf("published from an admin's chat (%q): the version is %s", said, st)
	}

	k.owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish": true})
	wf := saveDraft(t, k.admin, doc)
	if code, body := k.admin.do("POST", publishPath(wf), nil); code != 202 {
		t.Fatalf("asking to publish: %d %v", code, body)
	}
	if code, body := second.do("POST", publishPath(wf)+"/approve", nil); code != 403 || body["code"] != "owner_publishes" {
		t.Fatalf("a second admin approved it: %d %v", code, body)
	}
	if st := versionState(t, k.waWorld, wf); st != "draft" {
		t.Fatalf("the version is %s", st)
	}
	asked := k.owner.must(403, "POST", publishPath(wf)+"/approve", nil)
	if asked["step_up"] != "required" {
		t.Fatalf("the owner was not asked for a passkey: %v", asked)
	}
	k.owner.must(200, "POST", publishPath(wf)+"/approve", map[string]any{"passkey": stepUp(t, k.owner, k.key, "workflow.publish", asked["target"].(string))})
	if st := versionState(t, k.waWorld, wf); st != "published" {
		t.Fatalf("after the owner's passkey the version is %s", st)
	}
}

const containerImage = "registry.example.com/tools/job@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func containerFlow(extra string) string {
	return `{"schema":"wd/v1","id":"wf_job","version":1,"name":"Job","trigger":{"type":"manual"},
	  "steps":[{"id":"job","type":"container","input":{},"config":{"image":"` + containerImage + `","command":["/job"]` + extra + `}}]}`
}

// A container step given a secret, or let out to an outside host, sends a
// credential outward: an owner publishes it. Let out to a payment
// provider it may pay, and needs an approval too. One given neither is an
// admin's to publish.
func TestContainerStepThatReachesOutIsAnOwnersToPublish(t *testing.T) {
	k := newKeyWorld(t)
	k.owner.must(204, "POST", "/v1/egress", map[string]any{"environment": "prod", "host": "files.example.com"})
	k.admin.must(200, "POST", publishPath(saveDraft(t, k.admin, containerFlow(`,"class":"read"`))), nil)
	for name, extra := range map[string]string{
		"given a secret":       `,"class":"unsafe_write","secrets":["rail_key"]`,
		"let out to a host":    `,"class":"unsafe_write","network":"egress","hosts":["files.example.com"]`,
		"given one and let go": `,"class":"read","secrets":["rail_key"],"network":"egress","hosts":["files.example.com"]`,
	} {
		wf := saveDraft(t, k.admin, containerFlow(extra))
		refusedAsOwners(t, "an admin ("+name+")", k.admin, wf, "key_out")
		ownerPublishes(t, k.owner, k.key, wf)
	}
	// Let out to a payment provider, it is held as one that pays.
	pays := saveDraft(t, k.admin, containerFlow(`,"class":"unsafe_write","network":"egress","hosts":["api.paystack.co"]`))
	if code, body := k.admin.do("POST", publishPath(pays), nil); code != 422 || !strings.Contains(toJSON(body), "no approval comes before it") {
		t.Fatalf("let out to a payment provider with no approval: %d %v", code, body)
	}
}

// ledgerWrites writes through the example ledger with nothing before it.
const ledgerWrites = `{"schema":"wd/v1","id":"wf_post","version":1,"name":"post","trigger":{"type":"manual"},
  "steps":[{"id":"pay","type":"connector","connector":"x_example_ledger@1","action":"create_payment","connection":"main",
    "input":{"amount":"=trigger.body.amount","account_number":"=trigger.body.account_number"}}]}`

// A write of a connector Taskiem did not ship may be a payment whatever
// category its manifest names: it is published and run as one, until an
// owner says, with a passkey, that the connector moves no money. Then an
// owner still publishes it, and it runs with no approval. A new version
// of the connector that writes something more is not the one marked.
func TestConnectorTaskiemDidNotShipIsMoneyOutUntilAnOwnerMarksIt(t *testing.T) {
	manifest, module := wasmtest.Example(t)
	other := []byte(strings.Replace(string(manifest), "category: payments", "category: other", 1))
	var paid atomic.Int64
	ledger := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		ref, _ := b["reference"].(string)
		if r.URL.Path == "/v1/payments" {
			paid.Add(1)
		}
		_, _ = w.Write([]byte(`{"id":"pay_9","reference":"` + ref + `","status":"pending"}`))
	}))
	defer ledger.Close()
	w, owner, key, admin := moneyWorld(t)
	w.env.Connectors.BaseURLs = map[string]string{"x_example_ledger": ledger.URL}
	if st, out := owner.upload(other, module); st != 201 {
		t.Fatalf("upload: %d %v", st, out)
	}
	owner.must(201, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "x_example_ledger@1", "name": "main",
		"credentials": map[string]string{"api_key": "ledger-key"}})
	publishWith := func(wf string) (int, map[string]any) {
		t.Helper()
		asked := owner.must(403, "POST", publishPath(wf), nil)
		return owner.do("POST", publishPath(wf), map[string]any{"passkey": stepUp(t, owner, key, "workflow.publish", asked["target"].(string))})
	}
	run := func(wf string) string {
		t.Helper()
		id := admin.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"input": map[string]any{"amount": 5000, "account_number": "0123456789"}})["run_id"].(string)
		w.env.Drain(t)
		return owner.must(200, "GET", "/v1/runs/"+id, nil)["run"].(map[string]any)["status"].(string)
	}

	// Not marked: money out. Behind an approval it is an owner's to
	// publish; with none it is not published.
	asks := saveDraft(t, admin, strings.Replace(ledgerFlow, `"name":"pay"`, `"name":"asks"`, 1))
	refusedAsOwners(t, "an admin", admin, asks, "money_out")
	wf := saveDraft(t, admin, ledgerWrites)
	if code, body := admin.do("POST", publishPath(wf), nil); code != 422 || !strings.Contains(toJSON(body), "a connector Taskiem did not make") {
		t.Fatalf("not marked, with no approval: %d %v", code, body)
	}

	// The mark is an owner's, with a passkey.
	const mark = "/v1/connectors/x_example_ledger/no-money"
	if st := owner.must(200, "GET", mark, nil); st["marked"] != false || st["can_mark"] != true || !strings.Contains(toJSON(st["writes"]), "create_payment") {
		t.Fatalf("before the mark: %v", st)
	}
	admin.must(403, "PUT", mark, map[string]any{"marked": true})
	asked := owner.must(403, "PUT", mark, map[string]any{"marked": true})
	if asked["step_up"] != "required" || asked["operation"] != "connector.no_money" {
		t.Fatalf("the owner with no passkey: %v", asked)
	}
	if code, body := owner.do("PUT", mark, map[string]any{"marked": true, "passkey": stepUp(t, owner, key, "workflow.publish", wf+"/1/x")}); code != 403 {
		t.Fatalf("with a passkey asked for something else: %d %v", code, body)
	}
	if code, body := owner.do("PUT", mark, map[string]any{"marked": true, "totp": "000000"}); code != 403 {
		t.Fatalf("with an authenticator code: %d %v", code, body)
	}
	target := asked["target"].(string)
	if st := owner.must(200, "PUT", mark, map[string]any{"marked": true, "passkey": stepUp(t, owner, key, "connector.no_money", target)}); st["marked"] != true || st["holds"] != true {
		t.Fatalf("marked: %v", st)
	}
	var audited int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE action = 'connector.no_money.mark' AND target = 'x_example_ledger'`).Scan(&audited); err != nil || audited != 1 {
		t.Fatalf("the mark was audited %d times, %v", audited, err)
	}
	// Taskiem's own connectors take no mark.
	owner.must(400, "PUT", "/v1/connectors/fakepay/no-money", map[string]any{"marked": true})

	// Marked: it sends a key outward. An owner publishes; no approval.
	refusedAsOwners(t, "an admin", admin, wf, "key_out")
	if code, body := publishWith(wf); code != 200 {
		t.Fatalf("marked: %d %v", code, body)
	}
	if st := run(wf); st != "completed" || paid.Load() != 1 {
		t.Fatalf("marked: the run is %s, the ledger was written to %d times", st, paid.Load())
	}

	// A version with another action that writes is not the one the owner
	// marked.
	moved := strings.Replace(strings.Replace(string(other), "version: 1.0.0", "version: 1.1.0", 1), "actions:\n",
		"actions:\n  void_payment:\n    title: Void payment\n    class: unsafe_write\n    input: { type: object, properties: {} }\n", 1)
	if st, out := owner.upload([]byte(moved), module); st != 201 {
		t.Fatalf("upload of the changed version: %d %v", st, out)
	}
	if st := owner.must(200, "GET", mark, nil); st["marked"] != true || st["holds"] != false {
		t.Fatalf("after the connector changed: %v", st)
	}
	if st := run(wf); st != "failed" || paid.Load() != 1 {
		t.Fatalf("after the connector changed: the run is %s, the ledger was written to %d times", st, paid.Load())
	}
	if code, body := admin.do("POST", publishPath(saveDraft(t, admin, ledgerWrites)), nil); code != 422 {
		t.Fatalf("after the connector changed, with no approval: %d %v", code, body)
	}

	// The owner takes the mark off, with a passkey.
	asked = owner.must(403, "PUT", mark, map[string]any{"marked": false})
	if st := owner.must(200, "PUT", mark, map[string]any{"marked": false, "passkey": stepUp(t, owner, key, "connector.no_money", asked["target"].(string))}); st["marked"] != false {
		t.Fatalf("unmarked: %v", st)
	}
}

// A connector that may reach a payment provider is never marked.
func TestConnectorThatReachesAPaymentProviderIsNotMarked(t *testing.T) {
	manifest, module := wasmtest.Example(t)
	rail := strings.Replace(strings.Replace(string(manifest), "category: payments", "category: other", 1), "https://ledger.example.com", "https://api.korapay.com", 1)
	_, owner, key, _ := moneyWorld(t)
	if st, out := owner.upload([]byte(rail), module); st != 201 {
		t.Fatalf("upload: %d %v", st, out)
	}
	const mark = "/v1/connectors/x_example_ledger/no-money"
	if st := owner.must(200, "GET", mark, nil); st["can_mark"] != false || !strings.Contains(st["reason"].(string), "api.korapay.com") {
		t.Fatalf("state: %v", st)
	}
	if code, body := owner.do("PUT", mark, map[string]any{"marked": true}); code != 409 || body["code"] != "reaches_payment" {
		t.Fatalf("marking it: %d %v", code, body)
	}
	_ = key
}
