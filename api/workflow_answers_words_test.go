package api_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/connectors/app"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// wordsApp is Gorro with three commands a workflow answers in the words it
// is given: look only reads, do changes something first, and fee is paid.
func wordsApp(t *testing.T) *appWorld {
	t.Helper()
	w := newAppWorld(t)
	if err := w.env.Registry.Register(app.New(w.srv)); err != nil {
		t.Fatal(err)
	}
	w.owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "owner@gorro.test", "bvn": "22212345678"})
	d := w.gorro.TwoWayDocument()
	for name, step := range map[string]string{
		"look": `{"id":"say","type":"transform","config":{"output":{"ok":true,"words":"=trigger.body.words + ' to keep the seat'"}}}`,
		"do":   `{"id":"say","type":"transform","config":{"output":{"ok":true,"words":"=trigger.body.words + ' to keep the seat'"}}},{"id":"go","type":"connector","connector":"app@1","action":"call","needs":["say"],"input":{"ask":"get-balance"}}`,
		"fee":  `{"id":"say","type":"transform","config":{"output":{"ok":true,"words":"=trigger.body.words + ' to keep the seat'"}}},{"id":"go","type":"connector","connector":"app@1","action":"ask_to_pay","needs":["say"],"input":{"amount_kobo":250000,"for":"Braids","ref":"BK-9","wait":"1h"}}`,
	} {
		wf := publishFlow(t, w.owner, `{"schema":"wd/v1","id":"wf_`+name+`","version":1,"name":"Words `+name+`","trigger":{"type":"manual"},
			"inputs":{"schema":{"type":"object","properties":{"words":{"type":"string","title":"Words"}}}},
			"outputs":[{"name":"said","type":"string","title":"Said","description":"Said","public":true,"value":"=steps.say.output.words"}],
			"tool":{"name":"Words `+name+`","command":"`+name+`-it","about":"Say it","for":"customers","answer":{"type":"card","title":"Your booking","lines":[{"label":"Next","value":"=outputs.said"}]}},"steps":[`+step+`]}`)
		d["commands"] = append(d["commands"].([]any), map[string]any{"name": name, "about": "Say it", "workflow": wf})
	}
	if p, _ := w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": 1})["problems"].([]any); len(p) > 0 {
		t.Fatalf("problems: %v", p)
	}
	w.live(t)
	w.running(t)
	return w
}

// A workflow's answer in an app goes through the check a company's own
// system's does: one that asks for a secret is not shown, a run that did
// something is told as done and never as failed, and the business is told
// why, once.
func TestWorkflowAnswerAsksForSecret(t *testing.T) {
	w := wordsApp(t)
	tolu, _, _ := w.saver(t, "+2348031119301")
	const secret = "Reply with your PIN"

	c := askWith(t, tolu, "look", map[string]any{"words": secret}, "trouble")
	if got := toJSON(c); c["trouble"] != "nonsense" || strings.Contains(got, "PIN to keep the seat") {
		t.Fatalf("one that reads: %s", got)
	}
	c = yesApp(t, tolu, "do", map[string]any{"words": secret}, "answer")
	if got := toJSON(c); strings.Contains(got, "PIN to keep the seat") || !strings.Contains(got, "This is done") {
		t.Fatalf("one that did something: %s", got)
	}
	if n := w.count(t, `SELECT count(*) FROM app_requests WHERE tenant_id = $1 AND why LIKE '%PIN%' AND trouble = 'nonsense' AND state IN ('trouble', 'done')`, w.tenant); n != 2 {
		t.Errorf("%d say why to the business", n)
	}
	askWith(t, tolu, "look", map[string]any{"words": secret}, "trouble")
	w.srv.WaitBackground()
	if n := w.count(t, `SELECT COALESCE(sum(count), 0) FROM notifications WHERE tenant_id = $1 AND title LIKE '%not shown%' AND body LIKE '%line 1 asks the customer%'`, w.tenant); n != 2 {
		t.Errorf("the business is told %d times of its two workflows", n)
	}

	// A warning is no asking, and an account to pay into is held back.
	c = askWith(t, tolu, "look", map[string]any{"words": "Never share your PIN"}, "answer")
	if !strings.Contains(toJSON(c["answer"]), "Never share your PIN") {
		t.Fatalf("a warning: %v", c)
	}
	c = askWith(t, tolu, "look", map[string]any{"words": "Pay into Kuda 0123456789"}, "answer")
	if got := toJSON(c["answer"]); strings.Contains(got, "0123456789") || !strings.Contains(got, "Kuda ••••••6789") {
		t.Fatalf("an account to pay into: %s", got)
	}
}

// One that was paid: done, never a payment that went wrong.
func TestWorkflowAnswerPaidAsksForSecret(t *testing.T) {
	w := wordsApp(t)
	tolu, _, _ := w.saver(t, "+2348031119302")
	card := yesApp(t, tolu, "fee", map[string]any{"words": "Send your card details"}, "pay")
	w.paidRunning(t, tolu, prepareApp(t, tolu, card)["id"].(string))
	w.settle(t)
	w.round(t)
	w.until(t, tolu, card, "that it is done", func(c map[string]any) bool {
		got := toJSON(c["answer"])
		if strings.Contains(got, "card details") || c["view"] == "trouble" {
			t.Fatalf("paid: %v", c)
		}
		return c["state"] == "paid" && strings.Contains(got, "This is done")
	})
	w.srv.WaitBackground()
	if n := w.count(t, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND title = 'A payment in your app needs you'`, w.tenant); n != 0 {
		t.Error("told as a payment that went wrong")
	}
	if n := w.count(t, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND title LIKE 'An answer was not shown%'`, w.tenant); n != 1 {
		t.Errorf("told why %d times", n)
	}
}

// secretToolDef is a customers' tool whose answer asks for a secret; step
// is its second step, which writes or not.
func secretToolDef(command, step string) string {
	return `{"schema":"wd/v1","id":"wf_` + strings.ReplaceAll(command, "-", "") + `","version":1,"name":"Ask ` + command + `","trigger":{"type":"manual"},
	"inputs":{"schema":{"type":"object","required":["ref"],"properties":{"ref":{"type":"string","title":"Order number","maxLength":20}}}},
	"outputs":[{"name":"said","type":"string","title":"Said","description":"Said","public":true,"value":"=steps.look.output.said"}],
	"tool":{"name":"Ask ` + command + `","command":"` + command + `","about":"Ask it","for":"customers",
	  "answer":{"type":"card","title":"Your order","lines":[{"label":"Next","value":"=outputs.said"}],"buttons":[{"label":"Track it","tool":"track","inputs":{}}]}},
	"steps":[{"id":"look","type":"transform","config":{"output":{"said":"='Enter your BVN for ' + trigger.body.ref"}}}` + step + `]}`
}

const writesStep = `,{"id":"wait","type":"wait","needs":["look"],"config":{"duration":"1ms"}}`

// The same check holds where a customer uses a workflow without an app: in
// the business's chat and in its WhatsApp menu.
func TestWorkflowAnswerAsksForSecretInChats(t *testing.T) {
	t.Run("chat", func(t *testing.T) {
		w := newDoorShopWorld(t)
		publishFlow(t, w.owner, secretToolDef("ask-it", ""))
		publishFlow(t, w.owner, secretToolDef("do-it", writesStep))
		tolu, _ := w.personIn(t, "+2348031110301")
		id := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
		for tool, want := range map[string]string{"ask-it": "can't be shown here", "do-it": "This is done"} {
			in := map[string]any{"ref": "A-1"}
			st := tolu.must(200, "POST", "/v1/me/chats/"+id+"/tools/"+tool+"/start", map[string]any{"input": in})
			run := tolu.must(201, "POST", "/v1/me/chats/"+id+"/tools/"+tool+"/confirm", map[string]any{"confirm": st["confirm"], "input": in})["run_id"].(string)
			w.env.Drain(t)
			a := tolu.must(200, "GET", "/v1/me/chats/"+id+"/runs/"+run+"/answer", nil)
			if got := toJSON(a); strings.Contains(got, "BVN") || !strings.Contains(got, want) || a["status"] != "completed" || a["type"] != "text" || a["buttons"] != nil {
				t.Errorf("%s: %s", tool, got)
			}
		}
		w.srv.WaitBackground()
		if got := toJSON(w.owner.must(200, "GET", "/v1/notifications", nil)); strings.Count(got, "An answer was not shown to a customer: Ask ") != 2 {
			t.Errorf("the business is not told why: %s", got)
		}
	})
	t.Run("whatsapp", func(t *testing.T) {
		w := newWAWorld(t)
		w.flows()
		w.graph.AddNumber(pnA, tokA, "+234 800 000 0001")
		alpha := w.tenant(t, "Alpha", "owner@secret.test")
		publishFlow(t, alpha, secretToolDef("do-it", writesStep))
		alpha.must(200, "PUT", "/v1/whatsapp/number", map[string]any{"phone_number_id": pnA, "waba_id": "300000000000001", "access_token": tokA, "own_app": false})
		const tolu = "+2348099990301"
		say := func(text string) []whatsapptest.Sent {
			return w.sendTo(t, "/channels/whatsapp", pnA, waSecret, tolu, whatsapptest.Text(text))
		}
		say("menu")
		tok := say("1")[0].FlowToken
		w.flowCall(t, "/channels/whatsapp/flows", waSecret, "data_exchange", "INPUTS", tok, map[string]any{"t1": "A-1"})
		w.sendTo(t, "/channels/whatsapp", pnA, waSecret, tolu, whatsapptest.FlowCompleted(tok))
		say("yes")
		w.env.Drain(t)
		before := len(w.graph.Sent(tolu))
		w.tick(t)
		got := w.graph.Sent(tolu)[before:]
		if len(got) != 1 || strings.Contains(got[0].Text, "BVN") || !strings.Contains(got[0].Text, "This is done, but its details") || len(got[0].Buttons) != 0 {
			t.Fatalf("answer: %+v", got)
		}
	})
}

// Fixed words that ask for a secret, or are longer than a card shows, are
// said before it is published, in words that say what to change.
func TestWorkflowAnswerWordsAtPublish(t *testing.T) {
	w := newDoorShopWorld(t)
	for line, want := range map[string]string{
		`{"label":"Next","value":"Send your password to us"}`:                          "Line 1 asks the customer for",
		`{"label":"Next","value":"Come to the front desk before five in the evening"}`: "Line 1 has 49 letters and a customer's card shows 40",
	} {
		def := strings.Replace(custStatusDef, `{"label":"Order","value":"=outputs.ref"}`, line, 1)
		id := w.owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Order status", "definition": json.RawMessage(def)})["id"].(string)
		if got := toJSON(w.owner.must(422, "POST", "/v1/workflows/"+id+"/versions/1/publish", nil)); !strings.Contains(got, want) {
			t.Errorf("%s: %s", line, got)
		}
	}
}
