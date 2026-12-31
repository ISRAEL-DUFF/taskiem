package api_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/connectors/paystack"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/switches"
)

const plainFlow = `{"schema":"wd/v1","id":"wf_plain","version":1,"name":"Plain %","trigger":{"type":"manual"},"steps":[{"id":"a","type":"transform","config":{"output":{"x":1}}}]}`

// New accounts, publishing and AI: one of the staff switches each off for
// everyone at once, and it takes two to switch it back on. Whoever is
// refused is told so in plain words, and what was live goes on.
func TestOpsSwitchesOffAndOn(t *testing.T) {
	w := opsWorld(t)
	w.srv.Switches = &switches.Watch{Pool: w.env.Store.Pool}
	w.srv.AI = &api.AISettings{Provider: &ai.Fake{Respond: func(ai.Request) (*ai.Response, error) { return &ai.Response{Text: "{}"}, nil }}}
	owner := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	anon := &client{t: t, base: w.base}
	eng, ek := enrolOperator(t, w, "eng@taskiem.test", ops.Engineer)
	boss, bk := enrolOperator(t, w, "boss@taskiem.test", ops.Owner)
	sup, sk := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	con, _ := enrolOperator(t, w, "con@taskiem.test", ops.Content)

	flow := func(name string) string {
		t.Helper()
		return owner.must(201, "POST", "/v1/workflows", map[string]any{"name": name, "definition": json.RawMessage(strings.Replace(plainFlow, "%", name, 1))})["id"].(string)
	}
	live, later := flow("one"), flow("two")
	publishWF(t, owner, "Ticket counts", toolDef("wf_counts", "Ticket counts", "ticket-counts", "", `{}`, `[{"name":"open","type":"integer","title":"Open","description":"Open","value":"=steps.look.output.open"}]`, `{"type":"text","text":"done"}`, `{"id":"look","type":"transform","config":{"output":{"open":7}}}`))
	owner.must(201, "POST", "/v1/pages", map[string]any{"document": map[string]any{"page": "page/v1", "name": "desk", "title": "Desk", "roles": []string{"operator"},
		"blocks": []map[string]any{{"id": "open", "type": "figure", "label": "Open", "value": "output", "source": map[string]any{"tool": "ticket-counts", "output": "open"}}}}})
	owner.must(201, "POST", "/v1/environments", map[string]any{"name": "staging"})
	owner.must(200, "PUT", "/v1/environments/staging", map[string]any{"promotion_from": "dev"})
	verifyPhone(t, w, owner, "phone", "business")
	owner.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "ada-obi", "draft": map[string]any{"name": "Ada Obi Stores"}})
	owner.must(200, "POST", "/v1/workflows/"+live+"/versions/1/publish", nil)

	set := func(c *opsClient, want int, what, reason string, up any) map[string]any {
		t.Helper()
		return c.must(want, "POST", "/v1/ops/switches/off", map[string]any{"what": what, "reason": reason, "step_up": up})
	}
	set(sup, 403, "ai", "Case 9", sup.stepUp(sk, "ops.switch.off", "ai"))
	set(eng, 422, "ai", " ", eng.stepUp(ek, "ops.switch.off", "ai"))
	set(eng, 422, "connector", "Case 9", eng.stepUp(ek, "ops.switch.off", "connector")) // takes two
	set(eng, 403, "ai", "Case 9", eng.stepUp(ek, "ops.switch.off", "signup"))
	con.must(403, "GET", "/v1/ops/switches", nil)
	off := func(what string) string {
		t.Helper()
		set(eng, 204, what, "Case 9: hidden words", eng.stepUp(ek, "ops.switch.off", what))
		w.srv.Switches.Forget()
		set(eng, 409, what, "Again", eng.stepUp(ek, "ops.switch.off", what))
		for _, x := range sup.must(200, "GET", "/v1/ops/switches", nil)["off"].([]any) {
			if m := x.(map[string]any); m["what"] == what {
				return m["id"].(string)
			}
		}
		t.Fatalf("%s is not off", what)
		return ""
	}
	on := func(id string) {
		t.Helper()
		sup.askTo(sk, 403, "switch.on", id, "It is over", nil)
		q := eng.askTo(ek, 201, "switch.on", id, "It is over", nil)
		eng.decide(ek, 403, q, "approve", "")
		if m := eng.must(200, "GET", "/v1/ops/switches", nil)["off"].([]any)[0].(map[string]any); m["asked"] != true {
			t.Errorf("it does not say it waits: %v", m)
		}
		boss.decide(bk, 200, q, "approve", "")
		w.srv.Switches.Forget()
		eng.askTo(ek, 409, "switch.on", id, "Again", nil)
	}
	says := func(got map[string]any, code string) {
		t.Helper()
		if msg, _ := got["error"].(string); !strings.Contains(msg, "for now") || strings.Contains(msg, "hidden words") || code != "" && got["code"] != code {
			t.Errorf("refused with %v", got)
		}
	}

	id := off("signup")
	signup := map[string]any{"tenant": "New Stores", "email": "new@stores.test", "name": "Nneka Eze", "password": "correct horse battery", "accept_terms": true}
	got := anon.must(403, "POST", "/v1/signup", signup)
	says(got, "")
	if strings.Contains(got["error"].(string), "another way") {
		t.Errorf("it sends them to another way: %v", got)
	}
	on(id)
	anon.must(201, "POST", "/v1/signup", signup)

	id = off("publishing")
	says(owner.must(423, "POST", "/v1/workflows/"+later+"/versions/1/publish", nil), switches.Code)
	says(owner.must(423, "POST", "/v1/workflows/"+live+"/promote", map[string]any{"from": "dev", "to": "staging"}), switches.Code)
	says(owner.must(423, "POST", "/v1/environments", map[string]any{"name": "live2"}), switches.Code) // puts what is active there
	owner.must(201, "POST", "/v1/environments", map[string]any{"name": "later", "promotion_from": "dev"})
	says(owner.must(423, "POST", "/v1/pages/desk/publish", nil), switches.Code)
	says(owner.must(423, "POST", "/v1/storefront/publish", nil), switches.Code)
	owner.must(201, "POST", "/v1/workflows/"+live+"/runs", map[string]any{"input": map[string]any{}}, "Idempotency-Key", "one")
	on(id)
	owner.must(200, "POST", "/v1/workflows/"+later+"/versions/1/publish", nil)

	id = off("ai")
	says(owner.must(423, "POST", "/v1/ai/build", map[string]any{"goal": "Greet every new customer"}), switches.Code)
	on(id)
	owner.must(202, "POST", "/v1/ai/build", map[string]any{"goal": "Greet every new customer"})

	seen := eng.must(200, "GET", "/v1/ops/switches", nil)
	if len(seen["off"].([]any)) != 0 || len(seen["past"].([]any)) != 3 {
		t.Errorf("at the end: %v", seen)
	}
	w.srv.WaitBackground()
}

// One connected service: two people switch it off, for every business, and
// two switch it back on. Home keeps it in sight while it is off.
func TestOpsServiceSwitchedOff(t *testing.T) {
	w := opsWorld(t)
	if _, ok := w.env.Registry.Get("paystack@1"); !ok {
		if err := w.env.Registry.Register(paystack.New(paystack.Options{})); err != nil {
			t.Fatal(err)
		}
	}
	eng, ek := enrolOperator(t, w, "eng@taskiem.test", ops.Engineer)
	boss, bk := enrolOperator(t, w, "boss@taskiem.test", ops.Owner)
	isOff := func() bool {
		t.Helper()
		off, err := switches.Off(context.Background(), w.env.Store.Pool)
		if err != nil {
			t.Fatal(err)
		}
		return off[switches.Switch{What: switches.Connector, Name: "paystack"}]
	}
	need := func() any {
		t.Helper()
		for _, n := range eng.must(200, "GET", "/v1/ops/home/needs", nil)["needs"].([]any) {
			if m := n.(map[string]any); m["key"] == "switches" {
				return m["count"]
			}
		}
		return nil
	}
	eng.askTo(ek, 400, "connector.off", "nobody", "It fails", nil)
	q := eng.askTo(ek, 201, "connector.off", "paystack", "It charges twice", nil)
	eng.decide(ek, 403, q, "approve", "")
	if isOff() {
		t.Fatal("one person switched a service off")
	}
	boss.decide(bk, 200, q, "approve", "")
	if !isOff() || need() != 1.0 {
		t.Fatalf("off: %v, Home says %v", isOff(), need())
	}
	eng.askTo(ek, 409, "connector.off", "paystack", "Again", nil)
	x := eng.must(200, "GET", "/v1/ops/switches", nil)["off"].([]any)[0].(map[string]any)
	if x["label"] != "Paystack" || x["reason"] != "It charges twice" {
		t.Errorf("shown as %v", x)
	}
	boss.decide(bk, 200, eng.askTo(ek, 201, "switch.on", x["id"].(string), "They put it right", nil), "approve", "")
	if isOff() || need() != nil {
		t.Errorf("on again: %v, Home says %v", isOff(), need())
	}
	w.srv.WaitBackground()
}
