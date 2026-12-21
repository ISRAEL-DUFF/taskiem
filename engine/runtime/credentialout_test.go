package runtime_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/container"
	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/moneyout"
	"github.com/israel-duff/taskiem/engine/runtime"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
)

// payHost is the local address that stands for a payment provider in
// these tests: 127.0.0.1 stays any other host.
const payHost = "127.0.0.2"

// rail is a payment provider's API on payHost: it counts the requests
// that came with the business's key.
type payRail struct {
	URL  string
	paid atomic.Int64
}

func newPayRail(t *testing.T, e *rt.Env) *payRail {
	t.Helper()
	r := &payRail{}
	l, err := net.Listen("tcp4", payHost+":0")
	if err != nil {
		t.Skipf("no second loopback address here: %v", err)
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Header.Get("Authorization") == "Bearer sk_live_rail" || strings.Contains(req.URL.RawQuery, "sk_live_rail") {
			r.paid.Add(1)
		}
		_, _ = w.Write([]byte(`{"status":"success"}`))
	}))
	_ = srv.Listener.Close()
	srv.Listener = l
	srv.Start()
	t.Cleanup(srv.Close)
	t.Cleanup(moneyout.AlsoPaymentHost(payHost))
	r.URL = srv.URL
	e.Secrets["rail_key"] = "sk_live_rail"
	for _, h := range []string{payHost, "127.0.0.1"} {
		if err := e.Store.AllowEgress(ctx, e.Tenant, "prod", h, "admin"); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

// elsewhere is another system's API, on a host that is no payment
// provider's: it counts the requests that came with the key.
func elsewhere(t *testing.T, then http.HandlerFunc) (string, *atomic.Int64) {
	t.Helper()
	var got atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Header.Get("Authorization") == "Bearer sk_live_rail" {
			got.Add(1)
		}
		if then != nil {
			then(w, req)
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(srv.Close)
	return srv.URL, &got
}

// payByRequest is a transfer made with an http step and the business's
// own key, to url (an address, or an expression).
func payByRequest(url, needs string) string {
	return `{"id":"pay","type":"http"` + needs + `,"config":{"method":"POST","url":"` + url + `","class":"unsafe_write",
	  "headers":{"Authorization":"='Bearer ' + secrets.rail_key"},"body":{"amount":"=trigger.amount","account_number":"=trigger.account"}}}`
}

const askFirst = `{"id":"ok","type":"approval","config":{"role":"officer","subject":{"amount":"=trigger.amount","account":"=trigger.account"}}},`

const afterOK = `,"needs":["ok"],"when":"=steps.ok.output.decision == 'approved'"`

var transferOf = map[string]any{"amount": 5000, "account": "0123456789"}

// A request that writes to a payment provider with one of the business's
// keys is a payment by another name: in a workflow of the business's own
// with no approval before it, nothing is sent.
func TestRequestThatPaysWithAKeyIsNotSentWithNoApproval(t *testing.T) {
	e := rt.New(t)
	r := newPayRail(t, e)
	wf := e.PublishOwn(t, wfDoc(payByRequest(r.URL+"/transfer", ""), ""))
	ref := e.Start(t, wf, transferOf)
	e.Drain(t)
	if n := r.paid.Load(); n != 0 {
		t.Fatalf("the transfer was sent %d times with no approval", n)
	}
	if st := e.Status(t, ref); st != "failed" {
		t.Errorf("the run is %s", st)
	}
	if why := stepFailure(t, e, ref, "pay"); !strings.Contains(why, "no approval comes before it") || !strings.Contains(why, "payment provider") {
		t.Errorf("the step failed with %q", why)
	}
}

// Behind an approval it waits, as a rail's own payout does: the vote
// takes a passkey, and an amount Taskiem cannot read is the owner's alone.
func TestRequestThatPaysWithAKeyWaitsForAnApprovalWithAPasskey(t *testing.T) {
	e := rt.New(t)
	r := newPayRail(t, e)
	owner := member(t, e, "owner")
	payer := payerMember(t, e, 1000000)
	wf := e.PublishOwn(t, wfDoc(askFirst+payByRequest(r.URL+"/transfer", afterOK), ""))
	start := func() runtime.RunRef {
		t.Helper()
		ref := e.Start(t, wf, transferOf)
		e.Drain(t)
		if st := e.Status(t, ref); st != "waiting" || r.paid.Load() != 0 {
			t.Fatalf("before the approval: run %s, sent %d times", st, r.paid.Load())
		}
		return ref
	}
	vote := func(ref runtime.RunRef, who uuid.UUID, stepUp string, roles ...string) error {
		t.Helper()
		_, err := e.Store.VoteApproval(ctx, ref, "ok", runtime.Vote{UserID: who, Roles: roles, Decision: "approved", Channel: "web", StepUp: stepUp})
		e.Drain(t)
		return err
	}
	ref := start()
	var need *runtime.StepUpError
	if err := vote(ref, owner, "", "owner"); !errors.As(err, &need) || need.Method != runtime.StepUpPasskey {
		t.Fatalf("a vote with no passkey: %v", err)
	}
	// Staff who may pay approve with a passkey: Taskiem cannot read the
	// amount of a request, so nothing is sent.
	if err := vote(ref, payer, runtime.StepUpPasskey, "officer", "payer"); err != nil {
		t.Fatal(err)
	}
	if n := r.paid.Load(); n != 0 || !strings.Contains(stepFailure(t, e, ref, "pay"), "may pay that much") {
		t.Fatalf("approved by staff: sent %d times, %s", n, stepFailure(t, e, ref, "pay"))
	}
	ref = start()
	if err := vote(ref, owner, runtime.StepUpPasskey, "owner"); err != nil {
		t.Fatal(err)
	}
	if n := r.paid.Load(); n != 1 || e.Status(t, ref) != "completed" {
		t.Fatalf("approved by the owner with a passkey: sent %d times, run %s: %s", n, e.Status(t, ref), stepFailure(t, e, ref, "pay"))
	}
}

// The same request to a host that is no payment provider's sends a key
// outward and no money: it runs with no approval.
func TestRequestWithAKeyToAnotherHostRunsWithNoApproval(t *testing.T) {
	e := rt.New(t)
	newPayRail(t, e)
	url, got := elsewhere(t, nil)
	ref := e.Start(t, e.PublishOwn(t, wfDoc(payByRequest(url+"/suspend", ""), "")), transferOf)
	e.Drain(t)
	if n := got.Load(); n != 1 || e.Status(t, ref) != "completed" {
		t.Fatalf("sent %d times, run %s: %s", n, e.Status(t, ref), stepFailure(t, e, ref, "pay"))
	}
}

// A host known only in the run is held to the same rule there: an address
// the run was given, and one kept in a secret.
func TestAddressKnownOnlyInTheRunIsHeldToTheSameRule(t *testing.T) {
	e := rt.New(t)
	r := newPayRail(t, e)
	other, got := elsewhere(t, nil)
	given := e.PublishOwn(t, wfDoc(payByRequest("=trigger.to", ""), ""))
	kept := e.PublishOwn(t, wfDoc(payByRequest("=secrets.pay_address", ""), ""))
	run := func(wf uuid.UUID, to string) runtime.RunRef {
		t.Helper()
		e.Secrets["pay_address"] = to
		ref := e.Start(t, wf, map[string]any{"amount": 5000, "account": "0123456789", "to": to})
		e.Drain(t)
		return ref
	}
	for name, wf := range map[string]uuid.UUID{"an address the run was given": given, "an address kept in a secret": kept} {
		ref := run(wf, r.URL+"/transfer")
		if n := r.paid.Load(); n != 0 || e.Status(t, ref) != "failed" {
			t.Fatalf("%s, a payment provider's: sent %d times, run %s", name, n, e.Status(t, ref))
		}
		if why := stepFailure(t, e, ref, "pay"); !strings.Contains(why, "no approval comes before it") {
			t.Errorf("%s: the step failed with %q", name, why)
		}
		before := got.Load()
		ref = run(wf, other+"/hook")
		if n := got.Load() - before; n != 1 || e.Status(t, ref) != "completed" {
			t.Fatalf("%s, another host's: sent %d times, run %s: %s", name, n, e.Status(t, ref), stepFailure(t, e, ref, "pay"))
		}
	}
}

// A request another host sends on to a payment provider is not followed
// there with the key.
func TestRequestSentOnToAPaymentProviderIsNotFollowed(t *testing.T) {
	e := rt.New(t)
	r := newPayRail(t, e)
	var onward string
	url, got := elsewhere(t, func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, onward, http.StatusTemporaryRedirect)
	})
	// The key rides where a redirect keeps it: in the address.
	onward = r.URL + "/transfer?key=sk_live_rail"
	ref := e.Start(t, e.PublishOwn(t, wfDoc(payByRequest(url+"/go", ""), "")), transferOf)
	e.Drain(t)
	if got.Load() != 1 {
		t.Fatalf("the first host was called %d times", got.Load())
	}
	if n := r.paid.Load(); n != 0 || e.Status(t, ref) != "failed" {
		t.Fatalf("followed to the payment provider %d times, run %s", n, e.Status(t, ref))
	}
}

// work is a connector Taskiem did not ship (a business's own), with
// fakepay's actions and a category that is not payments.
func work(t *testing.T, e *rt.Env, host string) *connector.Connector {
	t.Helper()
	c := e.Provider.Connector()
	m := strings.NewReplacer("id: fakepay", "id: x_work", "name: Fakepay", "name: Work", "category: payments", "category: other",
		"auth: { type: none }", "auth: { type: none }\nbase_url: https://"+host).Replace(rt.FakepayManifest)
	c.Manifest = connector.MustParse([]byte(m))
	e.Registry.SetTenantSource(func(context.Context, string) ([]*connector.Connector, error) { return []*connector.Connector{c}, nil })
	return c
}

const workPays = `{"id":"pay","type":"connector","connector":"x_work@1","action":"transfer",
  "input":{"amount":"=trigger.amount","logical_id":"=run.id + ':pay'"}}`

// A write of a connector Taskiem did not ship may be a payment whatever
// category its manifest names: with no approval nothing is sent. Once an
// owner marked the connector as moving no money it runs with none, until
// the connector changes its hosts or its writes.
func TestWriteOfAConnectorTaskiemDidNotShipWaitsUntilAnOwnerMarksIt(t *testing.T) {
	e := rt.New(t)
	c := work(t, e, "work.example.com")
	owner := member(t, e, "owner")
	wf := e.PublishOwn(t, wfDoc(workPays, ""))
	run := func() runtime.RunRef {
		t.Helper()
		ref := e.Start(t, wf, map[string]any{"amount": 5000})
		e.Drain(t)
		return ref
	}
	ref := run()
	if n := paid(e, ref); n != 0 || e.Status(t, ref) != "failed" {
		t.Fatalf("not marked: sent %d times, run %s", n, e.Status(t, ref))
	}
	if why := stepFailure(t, e, ref, "pay"); !strings.Contains(why, "connector Taskiem did not make") || !strings.Contains(why, "no approval comes before it") {
		t.Errorf("the step failed with %q", why)
	}
	// A read needs no mark.
	reads := e.PublishOwn(t, wfDoc(`{"id":"look","type":"connector","connector":"x_work@1","action":"verify","input":{"reference":"none"}}`, ""))
	if ref := e.Start(t, reads, nil); true {
		e.Drain(t)
		if why := stepFailure(t, e, ref, "look"); strings.Contains(why, "approval") {
			t.Errorf("a read was held: %s", why)
		}
	}

	inTenant(t, e, `INSERT INTO connector_no_money (tenant_id, connector, digest, marked_by) VALUES ($1, 'x_work', $2, $3)`, e.Tenant, moneyout.Digest(c.Manifest), owner)
	ref = run()
	if n := paid(e, ref); n != 1 || e.Status(t, ref) != "completed" {
		t.Fatalf("marked as moving no money: sent %d times, run %s: %s", n, e.Status(t, ref), stepFailure(t, e, ref, "pay"))
	}

	// A version that calls another host is not the one the owner marked.
	work(t, e, "elsewhere.example.com")
	ref = run()
	if n := paid(e, ref); n != 0 || e.Status(t, ref) != "failed" {
		t.Fatalf("changed since it was marked: sent %d times, run %s", n, e.Status(t, ref))
	}
}

// A container step let out to a payment provider may pay with whatever
// its image holds: with no approval it is not run.
func TestContainerLetOutToAPaymentProviderIsNotRunWithNoApproval(t *testing.T) {
	e := rt.New(t)
	enableContainers(t, e, 10)
	if err := e.Store.AllowEgress(ctx, e.Tenant, "prod", "*.paystack.co", "admin"); err != nil {
		t.Fatal(err)
	}
	e.Proxy = &egress.Proxy{Guard: e.Egress}
	ps := httptest.NewServer(e.Proxy)
	defer ps.Close()
	e.ProxyAddr = strings.TrimPrefix(ps.URL, "http://")
	fake := &container.Fake{}
	e.Containers = fake
	ref := e.Start(t, e.PublishOwn(t, wfDoc(containerStep(`,"class":"unsafe_write","network":"egress","hosts":["api.paystack.co"]`), "")), map[string]any{"html": "x"})
	e.Drain(t)
	if n := len(fake.Specs()); n != 0 || e.Status(t, ref) != "failed" {
		t.Fatalf("let out to a payment provider: run %d times, run %s", n, e.Status(t, ref))
	}
	// Let out to another host, it runs.
	if err := e.Store.AllowEgress(ctx, e.Tenant, "prod", "files.example.com", "admin"); err != nil {
		t.Fatal(err)
	}
	ref = e.Start(t, e.PublishOwn(t, wfDoc(containerStep(`,"class":"unsafe_write","network":"egress","hosts":["files.example.com"]`), "")), map[string]any{"html": "x"})
	e.Drain(t)
	if n := len(fake.Specs()); n != 1 {
		t.Fatalf("let out to another host: run %d times, run %s: %+v", n, e.Status(t, ref), containerFailure(events(t, e, ref), "render"))
	}
}
