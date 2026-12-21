package moneyout_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/net/publicsuffix"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/moneyout"
	"github.com/israel-duff/taskiem/engine/wd"
)

// step loads one step of a definition.
func step(t *testing.T, doc string) *wd.Step {
	t.Helper()
	def, err := wd.Load([]byte(`{"schema":"wd/v1","id":"wf_x","version":1,"name":"x","trigger":{"type":"manual"},"steps":[` + doc + `]}`))
	if err != nil {
		t.Fatal(err)
	}
	return def.Steps[0]
}

const ledger = `
manifest: connector/v1
id: ID
version: 1.0.0
name: Ledger
category: CATEGORY
auth: { type: none }
base_url: https://HOST
actions:
  balance: { title: Balance, class: read, input: { type: object, properties: {} } }
  post:    { title: Post an entry, class: unsafe_write, input: { type: object, properties: {} } }
`

func manifest(id, category, host string) *connector.Manifest {
	return connector.MustParse([]byte(strings.NewReplacer("ID", id, "CATEGORY", category, "HOST", host).Replace(ledger)))
}

func lookup(t *testing.T, ms ...*connector.Manifest) connector.Lookup {
	t.Helper()
	return found(ms)
}

type found []*connector.Manifest

func (f found) Get(ref string) (*connector.Connector, bool) {
	for _, m := range f {
		if m.ID+"@1" == ref {
			return &connector.Connector{Manifest: m}, true
		}
	}
	return nil, false
}
func (f found) List() []*connector.Connector { return nil }
func (f found) Pins() map[string]string      { return nil }

// An http step that writes with a secret sends a credential outward; to a
// payment provider it may be a payment; to a host not known when it is
// published, the run decides. One that only reads, or carries no secret, is neither.
func TestHTTPStepTiers(t *testing.T) {
	const key = `"headers":{"Authorization":"='Bearer ' + secrets.rail_key"}`
	for name, c := range map[string]struct {
		config string
		want   moneyout.Tier
	}{
		"a write with a key to a payment provider":            {`"method":"POST","url":"https://api.paystack.co/transfer",` + key, moneyout.Money},
		"a write with a key under a provider's domain":        {`"method":"POST","url":"https://sandbox.api.flutterwave.com/v3/transfers",` + key, moneyout.Money},
		"a write with a key to another host":                  {`"method":"POST","url":"https://billing.example.com/suspend",` + key, moneyout.Credential},
		"a write with a key to a host worked out later":       {`"method":"POST","url":"=env.api + '/pay'",` + key, moneyout.Credential},
		"a write to an address kept in a secret":              {`"method":"POST","url":"=secrets.hook_url"`, moneyout.Credential},
		"a write with a key to a number on the open internet": {`"method":"POST","url":"https://104.18.2.3/transfer",` + key, moneyout.Money},
		"a write with a key to a number on the machine":       {`"method":"POST","url":"http://127.0.0.1:9000/hook",` + key, moneyout.Credential},
		"a read that carries a body to a payment provider":    {`"method":"GET","url":"https://api.paystack.co/transfer","body":{"amount":1},` + key, moneyout.Money},
		"a write with a key in its body":                      {`"method":"PUT","url":"https://billing.example.com/x","body":{"token":"=secrets.t"}`, moneyout.Credential},
		"a write with a key in its address":                   {`"method":"DELETE","url":"https://billing.example.com/x","query":{"key":"=secrets.t"}`, moneyout.Credential},
		"a read with a key":                                   {`"method":"GET","url":"https://api.paystack.co/balance",` + key, moneyout.None},
		"a write with no key":                                 {`"method":"POST","url":"https://api.paystack.co/transfer","body":{"a":1},"class":"unsafe_write"`, moneyout.None},
		"a write of words that only look like a key":          {`"method":"POST","url":"https://hooks.example.com/x","body":{"text":"our secrets.plan"},"class":"unsafe_write"`, moneyout.None},
	} {
		cfg := c.config
		if !strings.Contains(cfg, `"class"`) && !strings.Contains(cfg, `"GET"`) {
			cfg += `,"class":"unsafe_write"`
		}
		if got := moneyout.Classify(step(t, `{"id":"s","type":"http","config":{`+cfg+`}}`), found{}, nil); got != c.want {
			t.Errorf("%s: tier %d, want %d", name, got, c.want)
		}
	}
}

// In a run the address is known: the same step is asked again with it.
func TestHTTPStepIsAskedAgainWithTheAddressTheRunWorkedOut(t *testing.T) {
	st := step(t, `{"id":"s","type":"http","config":{"method":"POST","url":"=trigger.body.to","class":"unsafe_write","headers":{"X-Key":"=secrets.k"}}}`)
	for url, want := range map[string]moneyout.Tier{
		"https://api.paystack.co/transfer": moneyout.Money,
		"https://billing.example.com/x":    moneyout.Credential,
		"not an address":                   moneyout.Money,
	} {
		if got := moneyout.Classify(st, found{}, &moneyout.Sent{URL: url}); got != want {
			t.Errorf("%s: tier %d, want %d", url, got, want)
		}
	}
	if got := moneyout.Classify(st, found{}, &moneyout.Sent{URLHidden: true}); got != moneyout.Money {
		t.Errorf("an address not yet read: tier %d", got)
	}
}

// A container step given a secret, or let out, sends a credential outward;
// let out to a payment provider, or to hosts nobody can name, it may pay.
func TestContainerStepTiers(t *testing.T) {
	const image = `"image":"registry.example.com/job@sha256:0000000000000000000000000000000000000000000000000000000000000000","command":["/job"]`
	allow := func(hosts ...string) moneyout.Scope { return moneyout.Scope{Egress: hosts, EgressKnown: true} }
	for name, c := range map[string]struct {
		config string
		scope  moneyout.Scope
		want   moneyout.Tier
	}{
		"no secret and no way out":                    {image, moneyout.Scope{}, moneyout.None},
		"a secret and no way out":                     {image + `,"secrets":["k"]`, moneyout.Scope{}, moneyout.Credential},
		"out to a host that is no provider":           {image + `,"network":"egress","hosts":["files.example.com"]`, moneyout.Scope{}, moneyout.Credential},
		"out to a payment provider":                   {image + `,"network":"egress","hosts":["api.paystack.co"]`, moneyout.Scope{}, moneyout.Money},
		"out to every host under a provider's domain": {image + `,"network":"egress","hosts":["*.stripe.com"]`, moneyout.Scope{}, moneyout.Money},
		"out to a domain a provider lies under":       {image + `,"network":"egress","hosts":["*.co"]`, moneyout.Scope{}, moneyout.Money},
		"out, by the allow-list, to no provider":      {image + `,"network":"egress"`, allow("files.example.com"), moneyout.Credential},
		"out, by the allow-list, to a provider":       {image + `,"network":"egress"`, allow("files.example.com", "api.wise.com"), moneyout.Money},
		"out, by an allow-list nobody read":           {image + `,"network":"egress"`, moneyout.Scope{}, moneyout.Money},
	} {
		// The schema asks a step that is let out to name its hosts; one
		// saved before it did names none.
		bare := !strings.Contains(c.config, `"hosts"`) && strings.Contains(c.config, `"egress"`)
		if bare {
			c.config += `,"hosts":["placeholder.example.com"]`
		}
		st := step(t, `{"id":"s","type":"container","config":{`+c.config+`}}`)
		if bare {
			st.Container.Hosts = nil
		}
		if got := moneyout.Classify(st, moneyout.In(found{}, c.scope), nil); got != c.want {
			t.Errorf("%s: tier %d, want %d", name, got, c.want)
		}
	}
}

// A write of a connector Taskiem did not ship may be a payment, whatever
// its category says, until an owner marks it as moving no money. The mark
// is for the connector as it was, and never holds for one that reaches a
// payment provider. Taskiem's own connectors are as they were.
func TestConnectorStepTiers(t *testing.T) {
	own := manifest("x_ledger", "other", "ledger.example.com")
	shipped := manifest("slackish", "other", "slackish.example.com")
	rail := manifest("fakerail", "payments", "rail.example.com")
	reaches := manifest("x_wallet", "other", "api.korapay.com")
	reg := lookup(t, own, shipped, rail, reaches)
	write := func(ref string) *wd.Step {
		return step(t, `{"id":"s","type":"connector","connector":"`+ref+`","action":"post","input":{}}`)
	}
	read := func(ref string) *wd.Step {
		return step(t, `{"id":"s","type":"connector","connector":"`+ref+`","action":"balance","input":{}}`)
	}
	tier := func(st *wd.Step, sc moneyout.Scope) moneyout.Tier {
		return moneyout.Classify(st, moneyout.In(reg, sc), nil)
	}
	none := moneyout.Scope{}
	if got := tier(write("x_ledger@1"), none); got != moneyout.Money {
		t.Errorf("a business's own connector's write, not marked: tier %d", got)
	}
	if got := tier(read("x_ledger@1"), none); got != moneyout.None {
		t.Errorf("a business's own connector's read: tier %d", got)
	}
	if got := tier(write("slackish@1"), none); got != moneyout.None {
		t.Errorf("a write of one of Taskiem's own connectors that is no rail: tier %d", got)
	}
	if got := tier(write("fakerail@1"), none); got != moneyout.Money {
		t.Errorf("a rail's write: tier %d", got)
	}
	if got := tier(write("x_gone@1"), none); got != moneyout.Money {
		t.Errorf("a connector Taskiem cannot find and did not ship: tier %d", got)
	}
	marked := moneyout.Scope{NoMoney: map[string]string{"x_ledger": moneyout.Digest(own), "x_wallet": moneyout.Digest(reaches)}}
	if got := tier(write("x_ledger@1"), marked); got != moneyout.Credential {
		t.Errorf("marked as moving no money: tier %d", got)
	}
	if got := tier(write("x_wallet@1"), marked); got != moneyout.Money {
		t.Errorf("marked, and reaching a payment provider: tier %d", got)
	}
	// The run asks of the version it holds.
	if got := moneyout.Classify(write("x_ledger@1"), moneyout.In(found{}, marked), &moneyout.Sent{Manifest: own, Action: "post"}); got != moneyout.Credential {
		t.Errorf("the run's version, marked: tier %d", got)
	}

	// A version with another host, or another write, is not the one marked.
	moved := manifest("x_ledger", "other", "ledger2.example.com")
	if moneyout.Digest(moved) == moneyout.Digest(own) || moneyout.Marked(moved, marked) {
		t.Error("a version with another host keeps the mark")
	}
	more := connector.MustParse([]byte(strings.NewReplacer("ID", "x_ledger", "CATEGORY", "other", "HOST", "ledger.example.com").Replace(ledger) +
		"  send: { title: Send, class: unsafe_write, input: { type: object, properties: {} } }\n"))
	if moneyout.Digest(more) == moneyout.Digest(own) || moneyout.Marked(more, marked) {
		t.Error("a version with another write keeps the mark")
	}
	renamed := manifest("x_ledger", "payments", "ledger.example.com")
	if moneyout.Digest(renamed) != moneyout.Digest(own) {
		t.Error("the category is part of what is marked")
	}
}

func TestPaymentHosts(t *testing.T) {
	for host, want := range map[string]bool{
		"api.paystack.co": true, "paystack.co": true, "API.Paystack.co.": true, "notpaystack.co": false,
		"api.stripe.com": true, "example.com": false, "127.0.0.1": false, "": false,
	} {
		if got := moneyout.PaymentHost(host); got != want {
			t.Errorf("%q: %v", host, got)
		}
	}
	for entry, want := range map[string]bool{
		"api.paystack.co": true, "*.paystack.co": true, "*.co": true, "*.api.paystack.co": true, "*.example.com": false,
		"files.example.com": false, "${connection.host}": true, "*": true, "": true,
	} {
		if got := moneyout.MayReachPayment(entry); got != want {
			t.Errorf("entry %q: %v", entry, got)
		}
	}
	// A host added is a provider's until it is taken off; the list itself
	// is never shortened.
	remove := moneyout.AlsoPaymentHost("127.0.0.2")
	if !moneyout.PaymentHost("127.0.0.2") {
		t.Error("an added host is not a provider's")
	}
	remove()
	if moneyout.PaymentHost("127.0.0.2") || !moneyout.PaymentHost("api.paystack.co") {
		t.Error("taking an added host off changed more than that host")
	}
}

// The list cannot fall behind Taskiem's own connectors: every host a
// payments connector calls, and every host of an action that spends a
// balance, is a payment provider's, by its registrable domain.
func TestPaymentHostsCoverTaskiemsPaymentsConnectors(t *testing.T) {
	files, err := filepath.Glob("../../connectors/*/manifest.yaml")
	if err != nil || len(files) < 20 {
		t.Fatalf("connector manifests: %d found, %v", len(files), err)
	}
	rails := 0
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		m, probs := connector.Parse(raw)
		if len(probs) > 0 {
			t.Fatalf("%s: %v", f, probs)
		}
		spends := false
		for action := range m.Actions {
			spends = spends || moneyout.Action(m, action)
		}
		if m.Category != "payments" && !spends {
			continue
		}
		rails++
		for _, h := range m.Hosts() {
			if strings.HasPrefix(h, "${") {
				continue
			}
			domain, err := publicsuffix.EffectiveTLDPlusOne(h)
			if err != nil {
				t.Errorf("%s: host %q: %v", m.ID, h, err)
				continue
			}
			if !moneyout.PaymentHost(domain) || !moneyout.PaymentHost(h) {
				t.Errorf("%s calls %s, and %s is not on the list of payment providers (engine/moneyout/hosts.go)", m.ID, h, domain)
			}
		}
	}
	if rails < 14 {
		t.Errorf("only %d payments connectors were read", rails)
	}
}
