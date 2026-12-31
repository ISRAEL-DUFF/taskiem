package api_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/connectors/paystack"
)

const unapprovedPayFlow = `{"schema":"wd/v1","id":"wf_rent","version":1,"name":"Pay rent","trigger":{"type":"manual"},
  "steps":[{"id":"pay","type":"connector","name":"Pay the landlord","connector":"paystack@1","action":"transfer",
    "connection":"main","input":{"amount":4500000,"recipient":"RCP_1"},"effect":{"idempotency_seed":"='rent-' + run.id"}}]}`

// A workflow that sends money with nobody asked first is said to before it
// is published, on the web (readiness) and in chat (a yes that has seen
// it), and is never refused for it; with an approval step before it,
// nothing is said.
func TestUnapprovedPaymentSaid(t *testing.T) {
	w := shopWorld(t)
	if err := w.env.Registry.Register(paystack.New(paystack.Options{})); err != nil {
		t.Fatal(err)
	}
	owner := w.tenant(t, "Acme", "owner@acme.test")
	verifyPhone(t, w.world, owner, "phone", "business")
	const on = "+2348010000082"
	w.bind(t, owner, on)
	owner.must(201, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "paystack@1", "name": "main",
		"credentials": map[string]string{"secret_key": "sk_test_abc"}})

	made := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Pay rent", "definition": json.RawMessage(unapprovedPayFlow)})
	if p := made["problems"].([]any); len(p) > 0 {
		t.Fatalf("problems: %v", p)
	}
	wf := made["id"].(string)
	r := owner.must(200, "GET", "/v1/workflows/"+wf+"/versions/1/readiness", nil)
	n := needsOf(t, r["needs"])["approval/pay/prod"]
	if r["ready"] != true || n == nil || n["problem"] != "no_approval" || n["blocking"] != false ||
		!strings.Contains(n["message"].(string), "“Pay the landlord” sends money, and nobody is asked first.") ||
		!strings.Contains(n["message"].(string), "do not apply to workflows") {
		t.Fatalf("readiness: %v", r)
	}

	state := func() string {
		return owner.must(200, "GET", "/v1/workflows/"+wf+"/versions/1", nil)["version"].(map[string]any)["state"].(string)
	}
	// In chat: said, and published only after yes.
	if got := w.say(t, on, "publish Pay rent"); !strings.Contains(got, "“Pay the landlord” sends money") || !strings.Contains(got, "Publish *Pay rent* anyway") || state() != "draft" {
		t.Fatalf("publish: %q (%s)", got, state())
	}
	if w.say(t, on, "no"); state() != "draft" {
		t.Fatal("no published it")
	}
	w.say(t, on, "publish Pay rent")
	if got := w.say(t, on, "maybe"); !strings.Contains(got, "“Pay the landlord” sends money") || state() != "draft" {
		t.Fatalf("asked again: %q", got)
	}
	if got := w.say(t, on, "yes"); !strings.Contains(got, "*Pay rent* is published") || state() != "published" {
		t.Fatalf("yes: %q", got)
	}
	if got := w.say(t, on, "publish Pay rent"); strings.Contains(got, "sends money") {
		t.Fatalf("running already: %q", got)
	}
	// Two people needed since: live already, so nobody is asked to look.
	owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish": true})
	if got := w.say(t, on, "publish Pay rent"); !strings.Contains(got, "*Pay rent* is published") {
		t.Fatalf("live already, two people: %q", got)
	}
	var asked2 int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM publish_requests WHERE workflow_id = $1`, wf).Scan(&asked2); err != nil || asked2 != 0 {
		t.Fatalf("asked a second person for what is live: %d %v", asked2, err)
	}
	owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish": false})

	// Asked for approval first (and a no stops it), or only taking money in: nothing to say.
	asked := strings.Replace(strings.Replace(unapprovedPayFlow, `"steps":[`, `"steps":[{"id":"ok","type":"approval","config":{"role":"owner","on_reject":"stop"}},`, 1), `"id":"pay",`, `"id":"pay","needs":["ok"],`, 1)
	takes := strings.Replace(strings.Replace(unapprovedPayFlow, `"action":"transfer"`, `"action":"initialize_transaction"`, 1), `"recipient":"RCP_1"`, `"email":"ada@ada.test"`, 1)
	for name, doc := range map[string]string{"asked": asked, "takes": takes} {
		r := owner.must(200, "POST", "/v1/readiness", map[string]any{"definition": json.RawMessage(doc)})
		if needsOf(t, r["needs"])["approval/pay/prod"] != nil {
			t.Errorf("%s: %v", name, r["needs"])
		}
	}
}

// What else is said before a publish, and never refused for: a step that
// pays though the approval before it was refused, a value nobody filled in,
// and a web address the business's workflows may not reach. Each goes once it
// is put right.
func TestSaidBeforePublish(t *testing.T) {
	w := shopWorld(t)
	if err := w.env.Registry.Register(paystack.New(paystack.Options{})); err != nil {
		t.Fatal(err)
	}
	owner := w.tenant(t, "Acme", "owner@acme.test")
	verifyPhone(t, w.world, owner, "phone", "business")
	const on = "+2348010000083"
	w.bind(t, owner, on)
	owner.must(201, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "paystack@1", "name": "main",
		"credentials": map[string]string{"secret_key": "sk_test_abc"}})
	const asks = `{"id":"ok","type":"approval","name":"Ask Ada","config":{"role":"owner"}}`
	doc := strings.Replace(strings.Replace(unapprovedPayFlow, `"steps":[`, `"steps":[`+asks+`,`, 1), `"id":"pay",`, `"id":"pay","needs":["ok"],`, 1)
	needs := func(doc string) map[string]map[string]any {
		t.Helper()
		r := owner.must(200, "POST", "/v1/readiness", map[string]any{"definition": json.RawMessage(doc)})
		if r["ready"] != true {
			t.Fatalf("none of these blocks: %v", r)
		}
		return needsOf(t, r["needs"])
	}
	n := needs(doc)["approval/pay/prod"]
	if n == nil || n["problem"] != "ignored_no" || !strings.Contains(n["message"].(string), "“Pay the landlord” goes ahead even if the answer to “Ask Ada” is no.") {
		t.Fatalf("ignored no: %v", n)
	}
	stops := strings.Replace(doc, `{"role":"owner"}`, `{"role":"owner","on_reject":"stop"}`, 1)
	checks := strings.Replace(doc, `"needs":["ok"],`, `"needs":["ok"],"when":"=steps.ok.output.decision == 'approved'",`, 1)
	for name, d := range map[string]string{"stops": stops, "checks": checks} {
		if n := needs(d)["approval/pay/prod"]; n != nil {
			t.Errorf("%s: %v", name, n)
		}
	}

	call := func(url string) string {
		b, _ := json.Marshal(url)
		return `{"schema":"wd/v1","id":"wf_call","version":1,"name":"Prices","trigger":{"type":"manual"},"steps":[
		  {"id":"get","type":"http","name":"Get prices","config":{"method":"GET","url":` + string(b) + `,"query":{"shop":"=env.shop_code"}}}]}`
	}
	for url, host := range map[string]string{
		"https://Stock.Partner.example/prices":                "stock.partner.example",
		"='https://stock.partner.example/p/' + string(1)":     "stock.partner.example",
		"='https://stock.partner.example'":                    "stock.partner.example",
		"='https://stock.' + env.shop_code + '.example/list'": "",
		"=env.address": "",
	} {
		found := ""
		for k := range needs(call(url)) {
			if h, ok := strings.CutPrefix(k, "host/"); ok {
				found = strings.TrimSuffix(strings.TrimSuffix(h, "/prod"), "/dev")
			}
		}
		if found != host {
			t.Errorf("%s: host %q, want %q", url, found, host)
		}
	}

	// In chat both are said, and published only after yes.
	made := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Prices", "definition": json.RawMessage(call("https://stock.partner.example/prices"))})
	if p := made["problems"].([]any); len(p) > 0 {
		t.Fatalf("problems: %v", p)
	}
	wf := made["id"].(string)
	state := func() string {
		return owner.must(200, "GET", "/v1/workflows/"+wf+"/versions/1", nil)["version"].(map[string]any)["state"].(string)
	}
	if got := w.say(t, on, "publish Prices"); !strings.Contains(got, "Fill in shop code.") || !strings.Contains(got, "Allow stock.partner.example") || !strings.Contains(got, "Publish *Prices* anyway?") || state() != "draft" {
		t.Fatalf("publish: %q (%s)", got, state())
	}
	w.say(t, on, "no")
	// Put right, there is nothing to say.
	owner.must(204, "PUT", "/v1/variables/prod/shop_code", map[string]any{"value": "A1"})
	owner.must(204, "POST", "/v1/egress", map[string]any{"environment": "prod", "host": "*.partner.example"})
	if got := w.say(t, on, "publish Prices"); !strings.Contains(got, "*Prices* is published") || state() != "published" {
		t.Fatalf("published: %q (%s)", got, state())
	}
}
