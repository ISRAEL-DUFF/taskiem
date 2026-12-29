package api_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/webauthn"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// "Talk to a person" on WhatsApp: what is said next opens a case, more is
// added to it, and the staff's answer has a button to write back.
func TestTalkToAPerson(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.LoginBurst, w.srv.SupportEmail, w.srv.Ops = 100, "help@taskiem.test", &api.OpsSettings{}
	mail := mailWorld(t, w.world)
	const ada, ngozi = "+2348010000001", "+2348010000002"
	owner := w.tenant(t, "Acme", "owner@acme.test")
	w.bind(t, owner, ada)
	ng := w.tenant(t, "Beta", "ngozi@beta.test")
	w.bind(t, ng, ngozi)
	sup, sk := enrolOperator(t, w.world, "sup@taskiem.test", ops.Support)
	cases := func(c *client) []any {
		t.Helper()
		return c.must(200, "GET", "/v1/me/support", nil)["cases"].([]any)
	}
	buttons := func(s whatsapptest.Sent) (ids []string) {
		for _, b := range s.Buttons {
			ids = append(ids, b.ID)
		}
		return ids
	}

	// Words nothing understands offer it; asked in one's own words, the
	// matter is asked for, and nothing is opened yet.
	if got := w.send(t, ada, whatsapptest.Text("qwerty zxcvb")); len(got) != 1 || !slices.Contains(buttons(got[0]), "support:talk") {
		t.Fatalf("not understood: %+v", got)
	}
	if got := w.say(t, ada, "I need help, I want to talk to a person"); !strings.Contains(got, "Say what happened") {
		t.Fatalf("asked: %q", got)
	}
	if got := w.say(t, ada, "cancel"); !strings.Contains(got, "Cancelled") || len(cases(owner)) != 0 {
		t.Fatalf("cancelled: %q, %v", got, cases(owner))
	}
	w.say(t, ada, "talk to a person")
	if got := w.say(t, ada, strings.Repeat("a", 3001)); !strings.Contains(got, "too long") {
		t.Fatalf("too long: %q", got)
	}
	before := len(mail.all())
	// What would be a command is what happened, word for word.
	const said = "Sold 3 bags to Bisi 5000\nand order T10032 was not sent"
	got := w.say(t, ada, said)
	list := cases(owner)
	if len(list) != 1 {
		t.Fatalf("cases: %v", list)
	}
	n := int64(list[0].(map[string]any)["id"].(float64))
	if !strings.Contains(got, fmt.Sprintf("question %d", n)) || !strings.Contains(got, fmt.Sprintf("/you/help/%d", n)) {
		t.Fatalf("sent: %q", got)
	}
	one := func() []any {
		t.Helper()
		return owner.must(200, "GET", fmt.Sprintf("/v1/me/support/%d", n), nil)["messages"].([]any)
	}
	if m := one(); len(m) != 1 || m[0].(map[string]any)["text"] != said {
		t.Fatalf("kept: %v", m)
	}
	if got := sentTo(t, w.world, mail, before, "sup@taskiem.test"); len(got) != 1 {
		t.Errorf("staff told: %v", got)
	}
	row := sup.must(200, "GET", fmt.Sprintf("/v1/ops/cases/%d", n), nil)["case"].(map[string]any)
	if row["source"] != "whatsapp" || row["tenant_name"] != "Acme" {
		t.Errorf("the case: %v", row)
	}
	// The next message is a command again.
	if got := w.say(t, ada, "status"); strings.Contains(got, "question") {
		t.Errorf("after: %q", got)
	}

	// Asked again: that question first, or something else.
	open := w.send(t, ada, whatsapptest.Text("speak to someone"))
	add := fmt.Sprintf("support:%d", n)
	if len(open) != 1 || !slices.Equal(buttons(open[0]), []string{add, "support:new"}) {
		t.Fatalf("open one: %+v", open)
	}
	w.press(t, ada, add)
	if got := w.say(t, ada, "It is urgent"); !strings.Contains(got, "Added") || len(one()) != 2 {
		t.Fatalf("added: %q", got)
	}
	// Another's question is not theirs to write in, nor said to exist.
	if got := w.press(t, ngozi, add); len(got) != 1 || !strings.Contains(got[0].Text, "Say what happened") {
		t.Fatalf("another's: %+v", got)
	}
	w.say(t, ngozi, "Mine is different")
	if len(one()) != 2 || len(cases(ng)) != 1 {
		t.Fatal("another person's words went into the question")
	}

	// The staff's answer has a button, whose words are added to it.
	was := len(w.graph.Sent(ada))
	sup.caseDo(sk, 200, n, "reply", fmt.Sprint(n), map[string]any{"text": "Which phone?"})
	w.srv.WaitBackground()
	ans := w.graph.Sent(ada)[was:]
	if len(ans) != 1 || !slices.Contains(buttons(ans[0]), add) || !strings.Contains(ans[0].Text, "Which phone?") {
		t.Fatalf("answer: %+v", ans)
	}
	w.press(t, ada, add)
	w.say(t, ada, "The black one")
	if m := one(); len(m) != 4 || m[3].(map[string]any)["text"] != "The black one" {
		t.Fatalf("after the answer: %v", m)
	}

	// A long answer is whole, with what staff wrote as they wrote it; the
	// link and the button come in a short message after it.
	was = len(w.graph.Sent(ada))
	long := "Write to pay@shop.test or call 08031234567, ref 0123456789.\n" + strings.Repeat("And then this. ", 100) + "The end."
	sup.caseDo(sk, 200, n, "reply", fmt.Sprint(n), map[string]any{"text": long})
	w.srv.WaitBackground()
	if ans = w.graph.Sent(ada)[was:]; len(ans) != 2 || !strings.HasSuffix(ans[0].Text, long) || len(ans[0].Buttons) != 0 ||
		!strings.Contains(ans[1].Text, fmt.Sprintf("/you/help/%d", n)) || !slices.Contains(buttons(ans[1]), add) {
		t.Fatalf("a long answer: %+v", ans)
	}

	// After 20 messages in an hour, that is what is said.
	for range 20 {
		owner.do("POST", fmt.Sprintf("/v1/me/support/%d", n), map[string]any{"text": "Hello?"})
	}
	w.press(t, ada, add)
	if got := w.say(t, ada, "Anyone?"); !strings.Contains(got, "many messages in an hour") {
		t.Fatalf("too fast: %q", got)
	}

	// Five open at most; the sixth is refused in words.
	for i := range 5 {
		ng.do("POST", "/v1/me/support", map[string]any{"text": fmt.Sprintf("Question %d", i)})
	}
	w.press(t, ngozi, "support:new")
	if got := w.say(t, ngozi, "One more"); !strings.Contains(got, "5 questions open") || len(cases(ng)) != 5 {
		t.Fatalf("too many: %q", got)
	}

	// Where the chat cannot take it, the way to Help: a number no one
	// linked, and a business that is suspended.
	if got := w.say(t, "+2348010000009", "talk to a person"); !strings.Contains(got, "/you/help") || !strings.Contains(got, "help@taskiem.test") {
		t.Errorf("not linked: %q", got)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE tenants SET status = 'suspended' WHERE name = 'Beta'`); err != nil {
		t.Fatal(err)
	}
	if got := w.say(t, ngozi, "talk to a person"); !strings.Contains(got, "/you/help") {
		t.Errorf("suspended: %q", got)
	}
}

// The same in the Taskiem chat: a business's, and one's own on You.
func TestTalkToAPersonInTheTaskiemChat(t *testing.T) {
	w := newYouPayWorld(t)
	w.srv.PublicURL = "https://app.taskiem.test"
	tolu, _, _, _ := w.person(t, "+2348031119071")
	reply, _, _ := youSays(t, tolu, "can I speak to a human please")
	if !strings.Contains(reply, "Say what happened") {
		t.Fatalf("on You: %q", reply)
	}
	reply, _, _ = youSays(t, tolu, "send 5000 to Ada did not work")
	if !strings.Contains(reply, "/you/help/") {
		t.Fatalf("told: %q", reply)
	}
	list := tolu.must(200, "GET", "/v1/me/support", nil)["cases"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["subject"] != "send 5000 to Ada did not work" {
		t.Fatalf("cases: %v", list)
	}
	if _, _, buttons := youSays(t, tolu, "qwerty zxcvb"); !strings.Contains(fmt.Sprint(buttons), "support:talk") {
		t.Errorf("not understood on You: %v", buttons)
	}
	var src string
	var business *string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT source, tenant_id::text FROM support_cases`).Scan(&src, &business); err != nil || src != "chat" || business != nil {
		t.Errorf("from %q about %v: %v", src, business, err)
	}
	owner := w.tenant(t, "Acme", "owner@acme.test")
	if said, _ := chatSay(t, owner, "/v1/taskiem-chat", "talk to a person"); !strings.Contains(said, "Say what happened") {
		t.Fatalf("a business's: %q", said)
	}
	if said, _ := chatSay(t, owner, "/v1/taskiem-chat", "Our page is blank"); !strings.Contains(said, "/you/help/") {
		t.Fatalf("a business's told: %q", said)
	}
}
