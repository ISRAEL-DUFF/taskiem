package understand_test

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/ai/understand"
	"github.com/israel-duff/taskiem/engine/lang"
)

func TestUnderstandSendsTheCommandsAndTheMessage(t *testing.T) {
	fake := &ai.Fake{Script: []ai.Response{{Text: `{"kind":"command","command":"*sold* 3 bags of rice 45,000 cash","reply":""}`}}}
	h := &understand.Helper{Provider: fake}
	en, _ := lang.Lookup(lang.EN)
	r, resp, err := h.Understand(context.Background(), "I just sold 3 bags of rice for 45k cash, call me 08031234567", "• *sold 3 bags of rice 45,000 cash*: record a sale", nil, en)
	if err != nil || resp == nil || r.Kind != understand.Command || r.Command != "sold 3 bags of rice 45,000 cash" {
		t.Fatalf("%+v %v", r, err)
	}
	req := fake.Requests()[0]
	prompt := ai.PromptText(req)
	if !strings.Contains(prompt, "record a sale") || !strings.Contains(prompt, "English (en)") || req.Schema == nil {
		t.Fatalf("prompt: %s", prompt)
	}
	if strings.Contains(prompt, "08031234567") {
		t.Fatalf("phone number reached the model: %s", prompt)
	}
}

func TestParseRefusesWhatCannotBeUsed(t *testing.T) {
	long := strings.Repeat("a ", understand.MaxCommand)
	cases := []struct {
		answer string
		want   understand.Result
		bad    bool
	}{
		{`{"kind":"command","command":"  stock   rice ","reply":"x"}`, understand.Result{Kind: understand.Command, Command: "stock rice"}, false},
		{`{"kind":"ask","command":"","reply":"How much did Musa pay?"}`, understand.Result{Kind: understand.Ask, Reply: "How much did Musa pay?"}, false},
		{`{"kind":"cannot","command":"","reply":"I can't book flights."}`, understand.Result{Kind: understand.Cannot, Reply: "I can't book flights."}, false},
		{`{"kind":"action","id":"riders.add","pick":"","values":[{"field":"name","value":" Musa  Bello "},{"field":"phone","value":""}],"command":"","reply":""}`,
			understand.Result{Kind: understand.Action, ID: "riders.add", Values: map[string]string{"name": "Musa Bello"}}, false},
		{`{"kind":"topic","id":"riders","pick":"riders.add","values":[{"field":"name","value":"Musa"}],"command":"","reply":""}`,
			understand.Result{Kind: understand.Topic, ID: "riders", Pick: "riders.add"}, false},
		{`{"kind":"action","id":"Riders; drop","pick":"","values":[],"command":"","reply":""}`, understand.Result{}, true},
		{`{"kind":"action","id":"riders.add","pick":"","values":[{"field":"Name!","value":"x"}],"command":"","reply":""}`, understand.Result{}, true},
		{`{"kind":"command","command":"","reply":""}`, understand.Result{}, true},
		{`{"kind":"command","command":"` + long + `","reply":""}`, understand.Result{}, true},
		{`{"kind":"ask","command":"","reply":""}`, understand.Result{}, true},
		{`{"kind":"run","command":"x","reply":""}`, understand.Result{}, true},
		{`not json`, understand.Result{}, true},
	}
	for _, c := range cases {
		got, err := understand.Parse(&ai.Response{Text: c.answer})
		if c.bad != (err != nil) || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v %v", c.answer, got, err)
		}
	}
	if _, err := understand.Parse(&ai.Response{StopReason: ai.StopRefusal}); err == nil {
		t.Error("a refusal was used")
	}
}

// The request in three parts (chat-understanding-plan.md, PR 2): the
// rules and the person's commands, each kept by the provider (the same
// for every message of a person), then the tools, the earlier messages,
// what is waiting, Taskiem's own reading and the message, never kept.
// The earlier messages are bounded, the newest kept.
func TestRequestWithTheConversation(t *testing.T) {
	en, _ := lang.Lookup(lang.EN)
	in := understand.Input{Text: "They paid 17,000", Commands: "- owe.paid: Someone paid", Lang: en,
		Earlier: "Person: ispend\nTaskiem: What would you like to do for ispend?", Waiting: "Someone paid: ispend; asked: Cash, or transfer?",
		Hint: "Taskiem's own reading: owe.paid"}
	req := understand.RequestFor(in, 0)
	if len(req.System) != 2 || !req.System[0].Cache || !req.System[1].Cache || !strings.Contains(req.System[1].Text, "owe.paid: Someone paid") ||
		!strings.Contains(req.System[0].Text, "Only the last message is the request") {
		t.Fatalf("the kept parts: %+v", req.System)
	}
	msg := req.Messages[0].Text
	for _, want := range []string{"<earlier>\nPerson: ispend\nTaskiem: What would you like to do for ispend?\n</earlier>",
		"<waiting>\nSomeone paid: ispend; asked: Cash, or transfer?\n</waiting>", "Taskiem's own reading: owe.paid", "<message>\nThey paid 17,000\n</message>"} {
		if !strings.Contains(msg, want) {
			t.Errorf("the message part lacks %q: %s", want, msg)
		}
	}
	if strings.Contains(msg, "owe.paid: Someone paid") {
		t.Errorf("the commands are in the part not kept: %s", msg)
	}
	// Without a conversation: no earlier, no waiting; the kept parts the same.
	alone := understand.RequestFor(understand.Input{Text: "who owes me", Commands: in.Commands, Lang: en}, 0)
	if strings.Contains(alone.Messages[0].Text, "<earlier>") || strings.Contains(alone.Messages[0].Text, "<waiting>") ||
		alone.System[0].Text != req.System[0].Text || alone.System[1].Text != req.System[1].Text {
		t.Errorf("alone: %+v", alone)
	}
	// A long conversation: the newest kept, at most MaxEarlier.
	long := understand.RequestFor(understand.Input{Text: "x", Lang: en, Earlier: strings.Repeat("a", 3000) + "THE END"}, 0)
	got := long.Messages[0].Text
	if !strings.Contains(got, "THE END") || strings.Contains(got, strings.Repeat("a", understand.MaxEarlier)) {
		t.Errorf("long: %d", len(got))
	}
}
