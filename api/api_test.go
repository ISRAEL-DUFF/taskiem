package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
)

// client calls the API as one principal.
type client struct {
	t     *testing.T
	base  string
	token string
}

func (c *client) do(method, path string, body any, hdr ...string) (int, map[string]any) {
	c.t.Helper()
	var claim func()
	if method == "POST" && path == "/v1/members" {
		body, claim = memberWithPassword(c, body)
	}
	st, out := c.send(method, path, body, hdr...)
	if claim != nil && st == http.StatusCreated {
		claim()
	}
	return st, out
}

// worlds are the test worlds by their address, so a client can reach its
// world's database.
var worlds sync.Map

func known(w *world) *world {
	worlds.Store(w.base, w)
	return w
}

// memberWithPassword lets a test say the password a new member ends up
// with. The API takes none: a business chooses nothing of how a person
// signs in, and a member made by POST /v1/members has no password until
// they choose one from the link sent to their mailbox (security audit
// AUTH-1; TestBusinessChoosesNoPasswordForAMember walks that link). A test
// that gives "password" has it taken out of what is sent, and, once the
// member is made, the person's part is played for them: the password is
// theirs, chosen from their mailbox, which so counts as confirmed. Only an
// account with no password is touched, so someone who had an account is
// left as they were.
func memberWithPassword(c *client, body any) (any, func()) {
	m, ok := body.(map[string]any)
	if !ok {
		return body, nil
	}
	pw, ok := m["password"].(string)
	if !ok {
		return body, nil
	}
	sent := map[string]any{}
	for k, v := range m {
		if k != "password" {
			sent[k] = v
		}
	}
	if pw == "" {
		return sent, nil
	}
	return sent, func() {
		c.t.Helper()
		v, ok := worlds.Load(c.base)
		if !ok {
			c.t.Fatalf("no world at %s to choose the member's password in", c.base)
		}
		w := v.(*world)
		if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE users SET password_hash = $2, password_chosen_at = now(),
			email_verified_at = COALESCE(email_verified_at, now()) WHERE lower(email) = lower($1) AND password_hash IS NULL`, m["email"], api.HashPassword(pw)); err != nil {
			c.t.Fatal(err)
		}
		// The link they chose it from is not among the emails tests expect.
		if w.srv.Alerts != nil {
			if mail, ok := w.srv.Alerts.Mailer.(*fakeMail); ok {
				w.srv.WaitBackground()
				mail.drop("Subject: You were added to")
			}
		}
	}
}

// send makes the request.
func (c *client) send(method, path string, body any, hdr ...string) (int, map[string]any) {
	c.t.Helper()
	var rd io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		rd = bytes.NewReader(raw)
	}
	req, _ := http.NewRequest(method, c.base+path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var out map[string]any
	raw, _ := io.ReadAll(resp.Body)
	_ = json.Unmarshal(raw, &out)
	if out == nil {
		out = map[string]any{"raw": string(raw)}
	}
	return resp.StatusCode, out
}

func (c *client) must(want int, method, path string, body any, hdr ...string) map[string]any {
	c.t.Helper()
	got, out := c.do(method, path, body, hdr...)
	if got != want {
		c.t.Fatalf("%s %s: status %d, want %d: %v", method, path, got, want, out)
	}
	return out
}

type world struct {
	env  *rt.Env
	base string
	srv  *api.Server
	txt  map[string][]string // DNS TXT records, for SSO domain checks
}

func newWorld(t *testing.T) *world {
	e := rt.New(t)
	// fakework: fakepay's actions on a connector that is not a payments
	// rail, for tests that need a step that writes and are not about
	// paying (a workflow that pays waits for an approval: moneyguard_test.go).
	if err := e.Registry.Register(e.Provider.Work()); err != nil {
		t.Fatal(err)
	}
	srv := &api.Server{Store: e.Store, Vault: e.Vault, Registry: e.Registry, Connectors: e.Connectors, AllowSignup: true, Egress: e.Egress, Logger: slog.New(slog.DiscardHandler),
		SignupPerAddress: -1} // many tenants sign up from 127.0.0.1 here; onboarding_test.go tests the limit
	// Every answer is checked against the OpenAPI document (openapi_test.go).
	ts := httptest.NewServer(specCheck(t, srv.Handler()))
	t.Cleanup(ts.Close)
	return known(&world{env: e, base: ts.URL, srv: srv})
}

// tenant signs up a new tenant and returns its owner's client. The
// owner's email counts as confirmed (onboarding_test.go tests confirming
// it), so worlds that send email can invite people at once.
func (w *world) tenant(t *testing.T, name, email string) *client {
	anon := &client{t: t, base: w.base}
	anon.must(201, "POST", "/v1/signup", map[string]any{"tenant": name, "email": email, "name": "Owner", "password": "correct horse battery", "accept_terms": true})
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE users SET email_verified_at = now() WHERE lower(email) = lower($1)`, email); err != nil {
		t.Fatal(err)
	}
	// Nor does its confirmation email count among the emails tests expect.
	if w.srv.Alerts != nil {
		if m, ok := w.srv.Alerts.Mailer.(*fakeMail); ok {
			w.srv.WaitBackground()
			m.drop("Subject: Confirm your email for Taskiem")
		}
	}
	return w.login(t, email, "correct horse battery")
}

func (w *world) login(t *testing.T, email, pw string) *client {
	anon := &client{t: t, base: w.base}
	out := anon.must(200, "POST", "/v1/auth/login", map[string]any{"email": email, "password": pw, "bearer": true})
	return &client{t: t, base: w.base, token: out["token"].(string)}
}

const loanFlow = `{"schema":"wd/v1","id":"wf_loan","version":1,"name":"loan","trigger":{"type":"manual"},
  "inputs":{"schema":{"$ref":"#/types/Loan"}},
  "types":{"Loan":{"type":"object","required":["bvn","amount"],"properties":{
    "bvn":{"type":"string","x-pii":"bvn"},"amount":{"type":"integer","minimum":1}}}},
  "steps":[
    {"id":"ok","type":"approval","config":{"role":"credit_officer","count":2,"subject":{"bvn":"=trigger.body.bvn","amount":"=trigger.body.amount"}}},
    {"id":"done","type":"transform","needs":["ok"],"config":{"output":{"decision":"=steps.ok.output.decision"}}}]}`

func publishFlow(t *testing.T, c *client, doc string) string {
	t.Helper()
	out := c.must(201, "POST", "/v1/workflows", map[string]any{"name": "loan", "definition": json.RawMessage(doc)})
	if probs := out["problems"].([]any); len(probs) > 0 {
		t.Fatalf("problems: %v", probs)
	}
	id := out["id"].(string)
	c.must(200, "POST", "/v1/workflows/"+id+"/versions/1/publish", nil)
	return id
}

func TestAuthAndCSRF(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	me := owner.must(200, "GET", "/v1/me", nil)
	if !strings.Contains(toJSON(me["permissions"]), "workflow.publish") {
		t.Fatalf("owner permissions: %v", me["permissions"])
	}
	if me["tenant_name"] != "Acme" {
		t.Errorf("business name: %v", me["tenant_name"])
	}

	anon := &client{t: t, base: w.base}
	if st, _ := anon.do("GET", "/v1/me", nil); st != 401 {
		t.Errorf("anonymous /me: %d", st)
	}
	if st, _ := anon.do("POST", "/v1/auth/login", map[string]any{"email": "owner@acme.test", "password": "wrong password!!"}); st != 401 {
		t.Errorf("bad password: %d", st)
	}

	// Cookie sessions need the CSRF header on mutations.
	req, _ := http.NewRequest("POST", w.base+"/v1/validate", strings.NewReader(`{"definition":{}}`))
	req.AddCookie(&http.Cookie{Name: "taskiem_session", Value: owner.token})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Errorf("cookie POST without %s: %d", "X-Taskiem-Request", resp.StatusCode)
	}
	req, _ = http.NewRequest("POST", w.base+"/v1/validate", strings.NewReader(`{"definition":{}}`))
	req.AddCookie(&http.Cookie{Name: "taskiem_session", Value: owner.token})
	req.Header.Set("X-Taskiem-Request", "1")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Errorf("cookie POST with header: %d", resp.StatusCode)
	}

	owner.must(204, "POST", "/v1/auth/logout", nil)
	if st, _ := owner.do("GET", "/v1/me", nil); st != 401 {
		t.Errorf("after logout: %d", st)
	}
}

// A seed shared by every item of a foreach gives every payment one key:
// saving lists the problem and publishing is refused until the seed reads
// the item.
func TestSharedSeedInForeachRefused(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	payroll := func(seed string) json.RawMessage {
		return json.RawMessage(`{"schema":"wd/v1","id":"wf_payroll","version":1,"name":"payroll","trigger":{"type":"manual"},"steps":[
		  {"id":"pay_all","type":"foreach","config":{"items":"=trigger.body.employees","steps":[
		    {"id":"pay_employee","type":"http","config":{"method":"POST","url":"https://pay.example/transfer","class":"idempotent_write","idempotency_header":"Idempotency-Key"},
		     "effect":{"idempotency_seed":"` + seed + `"}}]}}]}`)
	}
	bad := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "payroll", "definition": payroll("=trigger.body.payroll_id")})
	if probs := toJSON(bad["problems"]); !strings.Contains(probs, "idempotency_seed inside a foreach must read item or index") {
		t.Fatalf("problems: %s", probs)
	}
	owner.must(422, "POST", "/v1/workflows/"+bad["id"].(string)+"/versions/1/publish", nil)

	good := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "payroll", "definition": payroll("=trigger.body.payroll_id + '/' + item.employee_id")})
	if probs := good["problems"].([]any); len(probs) != 0 {
		t.Fatalf("item-specific seed: %v", probs)
	}
	owner.must(200, "POST", "/v1/workflows/"+good["id"].(string)+"/versions/1/publish", nil)
}

func TestWorkflowLifecycleAndRuns(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")

	// A draft may be incomplete; it cannot be published.
	bad := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "draft", "definition": json.RawMessage(`{"schema":"wd/v1","id":"x","version":1,"name":"x","trigger":{"type":"manual"},"steps":[{"id":"a","type":"connector","connector":"nope@1","action":"go"}]}`)})
	if len(bad["problems"].([]any)) == 0 {
		t.Fatal("expected problems for an unknown connector")
	}
	owner.must(422, "POST", "/v1/workflows/"+bad["id"].(string)+"/versions/1/publish", nil)
	// But it is a definition: an object with a list of steps, or the
	// builder could not draw it.
	for _, doc := range []string{`{"schema":"wd/v1","id":"x","name":"x"}`, `[]`, `"x"`, `{"steps":{}}`, `{"steps":null}`, `{"steps":[1]}`} {
		owner.must(400, "POST", "/v1/workflows", map[string]any{"name": "draft", "definition": json.RawMessage(doc)})
		owner.must(400, "POST", "/v1/workflows/"+bad["id"].(string)+"/versions", map[string]any{"definition": json.RawMessage(doc)})
	}
	owner.must(201, "POST", "/v1/workflows/"+bad["id"].(string)+"/versions", map[string]any{"definition": json.RawMessage(`{"schema":"wd/v1","steps":[]}`)})

	wf := publishFlow(t, owner, loanFlow)
	owner.must(204, "PUT", "/v1/workflows/"+wf+"/versions/1/layout", map[string]any{"ok": map[string]any{"x": 10, "y": 20}})
	v := owner.must(200, "GET", "/v1/workflows/"+wf+"/versions/1", nil)
	if v["layout"] == nil || v["version"].(map[string]any)["state"] != "published" {
		t.Fatalf("version: %v", v)
	}

	// Input is checked against the inputs schema.
	owner.must(422, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"input": map[string]any{"amount": 0}})

	// Idempotency-Key returns the same run.
	in := map[string]any{"input": map[string]any{"bvn": "22212345678", "amount": 5000}}
	a := owner.must(201, "POST", "/v1/workflows/"+wf+"/runs", in, "Idempotency-Key", "loan-1")
	b := owner.must(200, "POST", "/v1/workflows/"+wf+"/runs", in, "Idempotency-Key", "loan-1")
	if a["run_id"] != b["run_id"] || a["created"] != true || b["created"] != false {
		t.Fatalf("idempotent start: %v vs %v", a, b)
	}
	runs := owner.must(200, "GET", "/v1/runs?workflow="+wf, nil)["runs"].([]any)
	if len(runs) != 1 {
		t.Fatalf("runs: %v", runs)
	}
	// The list says what starts each workflow and counts today's run last.
	owner.must(400, "GET", "/v1/workflows?tz=Mars/Olympus", nil)
	for _, it := range owner.must(200, "GET", "/v1/workflows?tz=UTC", nil)["workflows"].([]any) {
		s := it.(map[string]any)
		if s["id"] != wf {
			continue
		}
		recent := s["recent"].([]any)
		if s["trigger"].(map[string]any)["type"] != "manual" || len(recent) != 14 || recent[13] != float64(1) || recent[12] != float64(0) {
			t.Errorf("summary: trigger %v, recent %v", s["trigger"], recent)
		}
	}

	// History is sealed unless revealed, and revealing is audited.
	run := a["run_id"].(string)
	sealed := owner.must(200, "GET", "/v1/runs/"+run, nil)
	if strings.Contains(toJSON(sealed), "22212345678") {
		t.Error("sealed history shows the BVN")
	}
	open := owner.must(200, "GET", "/v1/runs/"+run+"?reveal=true", nil)
	if !strings.Contains(toJSON(open), "22212345678") {
		t.Error("revealed history should show the BVN")
	}
	// A page that refreshes what it revealed is audited once per window,
	// not once per fetch; another run revealed is audited on its own.
	owner.must(200, "GET", "/v1/runs/"+run+"?reveal=true", nil)
	owner.must(200, "GET", "/v1/runs/"+run+"?reveal=true", nil)
	other := owner.must(201, "POST", "/v1/workflows/"+wf+"/runs", in, "Idempotency-Key", "loan-2")["run_id"].(string)
	owner.must(200, "GET", "/v1/runs/"+other+"?reveal=true", nil)
	reveals := map[string]int{}
	for _, e := range owner.must(200, "GET", "/v1/audit?action=pii.reveal", nil)["entries"].([]any) {
		reveals[e.(map[string]any)["target"].(string)]++
	}
	if reveals["run:"+run] != 1 || reveals["run:"+other] != 1 {
		t.Errorf("reveal audit entries: %v", reveals)
	}

	owner.must(200, "POST", "/v1/runs/"+run+"/cancel", nil)
	if st := owner.must(200, "GET", "/v1/runs/"+run, nil)["run"].(map[string]any)["status"]; st != "cancelled" {
		t.Errorf("after cancel: %v", st)
	}

	audit := owner.must(200, "GET", "/v1/audit", nil)
	for _, action := range []string{"workflow.publish", "pii.reveal", "run.cancel", "auth.login"} {
		if !strings.Contains(toJSON(audit), `"`+action+`"`) {
			t.Errorf("audit lacks %s", action)
		}
	}
	if v := owner.must(200, "GET", "/v1/audit/verify", nil); v["intact"] != true {
		t.Errorf("audit chain: %v", v)
	}
}

func TestApprovalsSeparationOfDuties(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	for _, m := range []struct {
		email string
		roles []string
	}{
		{"alice@acme.test", []string{"approver", "credit_officer"}},
		{"bob@acme.test", []string{"approver", "credit_officer"}},
		{"carol@acme.test", []string{"approver"}},
		{"vic@acme.test", []string{"viewer"}},
	} {
		owner.must(201, "POST", "/v1/members", map[string]any{"email": m.email, "password": "correct horse battery", "roles": m.roles})
	}
	alice, bob := w.login(t, "alice@acme.test", "correct horse battery"), w.login(t, "bob@acme.test", "correct horse battery")
	carol, vic := w.login(t, "carol@acme.test", "correct horse battery"), w.login(t, "vic@acme.test", "correct horse battery")

	wf := publishFlow(t, owner, loanFlow)
	run := owner.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"input": map[string]any{"bvn": "22212345678", "amount": 5000}})["run_id"].(string)
	path := "/v1/approvals/" + run + "/ok"

	// The inbox shows the opened subject to qualified approvers only.
	inbox := alice.must(200, "GET", "/v1/approvals", nil)["approvals"].([]any)
	if len(inbox) != 1 || !strings.Contains(toJSON(inbox), "22212345678") {
		t.Fatalf("alice's inbox: %v", inbox)
	}
	if n := len(carol.must(200, "GET", "/v1/approvals", nil)["approvals"].([]any)); n != 0 {
		t.Errorf("carol lacks the role but sees %d approvals", n)
	}

	vic.must(403, "POST", path, map[string]any{"decision": "approved"})   // no approval.decide
	carol.must(403, "POST", path, map[string]any{"decision": "approved"}) // wrong role
	owner.must(403, "POST", path, map[string]any{"decision": "approved"}) // maker (and no role)
	vic.must(403, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil)

	if st := alice.must(200, "POST", path, map[string]any{"decision": "approved"})["status"]; st != "open" {
		t.Fatalf("one of two approvals: %v", st)
	}
	alice.must(409, "POST", path, map[string]any{"decision": "approved"}) // counts once
	if st := bob.must(200, "POST", path, map[string]any{"decision": "approved"})["status"]; st != "approved" {
		t.Fatalf("two approvals: %v", st)
	}
	bob.must(409, "POST", path, map[string]any{"decision": "rejected"}) // closed
	w.env.Drain(t)
	got := owner.must(200, "GET", "/v1/runs/"+run, nil)
	if st := got["run"].(map[string]any)["status"]; st != "completed" {
		t.Errorf("run after approval: %v\n%s", st, toJSON(got["events"]))
	}
}

func TestTenantIsolationAndKeys(t *testing.T) {
	w := newWorld(t)
	acme := w.tenant(t, "Acme", "owner@acme.test")
	globex := w.tenant(t, "Globex", "owner@globex.test")
	wf := publishFlow(t, acme, loanFlow)
	globex.must(404, "GET", "/v1/workflows/"+wf, nil)
	globex.must(404, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"input": map[string]any{"bvn": "1", "amount": 1}})
	if n := len(globex.must(200, "GET", "/v1/workflows", nil)["workflows"].([]any)); n != 0 {
		t.Errorf("globex sees %d workflows", n)
	}

	// Keys: scoped permissions and environment; shown once; revocable.
	out := acme.must(201, "POST", "/v1/api-keys", map[string]any{"password": testPassword, "name": "ci", "permissions": []string{"run.start", "run.read"}, "environment": "dev"})
	key := &client{t: t, base: w.base, token: out["key"].(string)}
	in := map[string]any{"bvn": "22212345678", "amount": 10}
	key.must(403, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"input": in, "environment": "prod"})
	started := key.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"input": in})
	if started["environment"] != "dev" {
		t.Errorf("key run environment: %v", started["environment"])
	}
	key.must(403, "GET", "/v1/workflows", nil)
	key.must(403, "POST", "/v1/api-keys", map[string]any{"name": "x", "permissions": []string{"run.start"}})
	acme.must(204, "DELETE", "/v1/api-keys/"+out["id"].(string), nil)
	key.must(401, "GET", "/v1/runs", nil)

	// A builder cannot mint a key with permissions they lack.
	acme.must(201, "POST", "/v1/members", map[string]any{"email": "bld@acme.test", "password": "correct horse battery", "roles": []string{"builder"}})
	bld := w.login(t, "bld@acme.test", "correct horse battery")
	bld.must(403, "POST", "/v1/members", map[string]any{"email": "x@acme.test", "password": "correct horse battery", "roles": []string{"owner"}})
}

func TestAdminAndErasure(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	owner.must(204, "PUT", "/v1/secrets/prod/api_token", map[string]any{"value": "s3cr3t"})
	if s := toJSON(owner.must(200, "GET", "/v1/secrets", nil)); !strings.Contains(s, "api_token") || strings.Contains(s, "s3cr3t") {
		t.Errorf("secret list: %s", s)
	}
	owner.must(204, "PUT", "/v1/variables/prod/api_base", map[string]any{"value": "https://api.example"})
	if s := toJSON(owner.must(200, "GET", "/v1/variables", nil)); !strings.Contains(s, "api_base") {
		t.Errorf("variables: %s", s)
	}
	owner.must(200, "GET", "/v1/audit/anchors", nil)
	owner.must(204, "POST", "/v1/egress", map[string]any{"environment": "prod", "host": "api.example.com"})
	owner.must(400, "POST", "/v1/egress", map[string]any{"environment": "prod", "host": "http://bad"})
	if s := toJSON(owner.must(200, "GET", "/v1/egress?environment=prod", nil)); !strings.Contains(s, "api.example.com") {
		t.Errorf("egress: %s", s)
	}
	owner.must(201, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "fakepay@1", "name": "main", "credentials": map[string]string{}})
	owner.must(409, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "fakepay@1", "name": "main", "credentials": map[string]string{}})
	owner.must(400, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "nope@1", "credentials": map[string]string{}})
	listed := owner.must(200, "GET", "/v1/connectors", nil)["connectors"].([]any)
	if len(listed) == 0 {
		t.Error("no connectors listed")
	}
	// Each says what kind it is, for the catalogue (decision 0044).
	for _, x := range listed {
		c := x.(map[string]any)
		if k := c["kind"]; k != "rail" && k != "product" && k != "tool" {
			t.Errorf("%v: kind %v", c["ref"], k)
		}
		if c["id"] == "paystack" && c["kind"] != "rail" {
			t.Errorf("paystack is a %v", c["kind"])
		}
	}

	wf := publishFlow(t, owner, loanFlow)
	run := owner.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"input": map[string]any{"bvn": "22299999999", "amount": 5}})["run_id"].(string)
	// Erasure is never applied under a running workflow: the run holding
	// the BVN must finish or be cancelled first (spec 9.4).
	if st, body := owner.do("POST", "/v1/pii/erase", map[string]any{"category": "bvn", "value": "22299999999"}); st != 409 || body["code"] != "runs_in_flight" ||
		!strings.Contains(toJSON(body["runs"]), run) {
		t.Fatalf("erasure under a run in flight: %d %v", st, body)
	}
	// Erasure cannot be undone: a person confirms it with a second factor.
	if st, body := owner.do("POST", "/v1/pii/erase", map[string]any{"category": "bvn", "value": "22299999999", "cancel_runs": true}); st != 403 || body["step_up"] != "required" {
		t.Fatalf("erasure without step-up: %d %v", st, body)
	}
	if st := owner.must(200, "GET", "/v1/runs/"+run, nil)["run"].(map[string]any)["status"]; st == "cancelled" {
		t.Fatal("cancelled without the step-up")
	}
	secret := enrol(t, owner)
	// By value, in another format: the same person (canonical subject ids).
	if out := owner.must(200, "POST", "/v1/pii/erase", map[string]any{"category": "bvn", "value": "222 9999 9999", "cancel_runs": true, "totp": codeAfter(secret, 1)}); len(out["subjects"].([]any)) != 1 {
		t.Fatalf("erased: %v", out)
	}
	got := owner.must(200, "GET", "/v1/runs/"+run+"?reveal=true", nil)
	if s := toJSON(got); strings.Contains(s, "22299999999") {
		t.Error("erased BVN still readable")
	}
	if st := got["run"].(map[string]any)["status"]; st != "cancelled" {
		t.Errorf("the run in flight: %v", st)
	}
}

// A run in flight whose history is kept out of line (payload_ref, in
// object storage) cannot be searched for the subject, so it counts as
// holding it: the erasure waits for it, or cancels it (F26b).
func TestErasureWaitsForRunsWithEventsOutOfLine(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	wf := publishFlow(t, owner, loanFlow)
	run := owner.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"input": map[string]any{"bvn": "22288888888", "amount": 5}})["run_id"].(string)
	// One of its events also has content kept out of line; the person
	// erased appears nowhere inline.
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE run_events SET payload_ref = '\x0123' WHERE run_id = $1 AND seq = (SELECT max(seq) FROM run_events WHERE run_id = $1)`, run); err != nil {
		t.Fatal(err)
	}
	if st, body := owner.do("POST", "/v1/pii/erase", map[string]any{"category": "bvn", "value": "22277777777"}); st != 409 || body["code"] != "runs_in_flight" ||
		!strings.Contains(toJSON(body["runs"]), run) {
		t.Fatalf("erasure under a run whose events are out of line: %d %v", st, body)
	}
}

// Free text is sealed under one subject for the organisation, not one a
// text: erasing by "other" and a text, or that subject, would erase every
// such text, so both are refused (F62b).
func TestFreeTextSubjectIsNotErased(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	owner.must(400, "POST", "/v1/pii/erase", map[string]any{"category": "other", "value": "Please call me back"})
	shared, err := w.env.Vault.SubjectFor(context.Background(), uuid.MustParse(tenantOf(t, owner)), "other", "anything")
	if err != nil {
		t.Fatal(err)
	}
	owner.must(400, "POST", "/v1/pii/erase", map[string]any{"subject": shared})
}

func toJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// raw returns a successful response's body as text (CSV and the like).
func (c *client) raw(t *testing.T, method, path string) string {
	t.Helper()
	status, out := c.do(method, path, nil)
	if status != 200 {
		t.Fatalf("%s %s: %d %v", method, path, status, out)
	}
	s, _ := out["raw"].(string)
	return s
}

// TestLogoutEndsTheAuthenticatingSession: sign-out ends the session the
// request was authenticated with, the bearer token before a cookie, as
// authentication chooses (finding F70).
func TestLogoutEndsTheAuthenticatingSession(t *testing.T) {
	w := newWorld(t)
	a := w.tenant(t, "Acme", "owner@acme.test")
	b := w.login(t, "owner@acme.test", "correct horse battery")
	a.must(204, "POST", "/v1/auth/logout", nil, "Cookie", "taskiem_session="+b.token)
	if st, _ := a.do("GET", "/v1/me", nil); st != 401 {
		t.Errorf("the bearer session that signed out still works: %d", st)
	}
}
