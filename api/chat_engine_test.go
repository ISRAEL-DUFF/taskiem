package api_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// The Taskiem chat reads with the understanding engine first
// (chat_engine.go): an action its words say, with every value read, is
// done with no model, as the menu's row would be; one with a value
// missing goes to the model with the engine's reading beside it, and with
// no model is asked for the rest; what the model answers is checked
// against the message, and a value the message does not hold is not
// used.
func TestChatEngineReadsBeforeTheModel(t *testing.T) {
	w := newWAWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	answers := map[string]string{
		// A made-up amount: the message says 9k.
		"Chinedu needs to settle 9k with me": `{"kind":"action","id":"owe.add","pick":"","values":[{"field":"who","value":"Chinedu"},{"field":"amount","value":"90000"}],"command":"","reply":""}`,
		"Ada still owes me":                  `{"kind":"ask","id":"","pick":"","values":[],"command":"","reply":"How much does Ada owe you?"}`,
	}
	fake := &ai.Fake{Respond: func(req ai.Request) (*ai.Response, error) {
		p := ai.PromptText(req)
		msg := p[strings.Index(p, "<message>\n")+len("<message>\n") : strings.Index(p, "\n</message>")]
		return &ai.Response{Text: answers[msg]}, nil
	}}
	w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN}, Model: fake}
	owner := w.tenant(t, "Mama Put", "owner@mamaput.test")
	const on = "+2348010000071"
	w.bind(t, owner, on)
	asked := func() int { return len(fake.Requests()) }

	// Every value read: done with no model. A debt asks by itself.
	if r := w.say(t, on, "Ada is owing me 5k for rice"); !strings.Contains(r, "Ada is new") {
		t.Fatalf("owes: %q", r)
	}
	if asked() != 0 {
		t.Fatalf("the model was asked %d times for what the engine read", asked())
	}
	w.say(t, on, "cancel")

	// A value missing: the model, told the engine's reading.
	if r := w.say(t, on, "Ada still owes me"); !strings.Contains(r, "How much does Ada owe you?") {
		t.Fatalf("missing: %q", r)
	}
	if asked() != 1 {
		t.Fatalf("asked %d", asked())
	}
	prompt := ai.PromptText(fake.Requests()[0])
	if !strings.Contains(prompt, "Taskiem's own reading of the message") || !strings.Contains(prompt, "the action owe.add, with who Ada") || !strings.Contains(prompt, "not read: amount") {
		t.Fatalf("the engine's reading was not given: %s", prompt)
	}
	w.say(t, on, "cancel")

	// The model's amount is not the message's: the message's is used.
	if r := w.say(t, on, "Chinedu needs to settle 9k with me"); !strings.Contains(r, "Chinedu is new") {
		t.Fatalf("grounded: %q", r)
	}
	r := w.say(t, on, "skip")
	if strings.Contains(r, "How long do you give customers") {
		got := w.send(t, on, whatsapptest.Text("1"))
		r = got[len(got)-1].Text
	}
	if !strings.Contains(r, "₦9,000") || strings.Contains(r, "90,000") {
		t.Fatalf("grounded amount: %q", r)
	}
	w.say(t, on, "cancel")

	// No model: the engine's action, asking for the rest.
	w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN}}
	if r := w.say(t, on, "Ada still owes me"); !strings.Contains(r, "How much?") {
		t.Fatalf("no model: %q", r)
	}
}
