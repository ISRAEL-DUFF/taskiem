package api_test

import (
	"strings"
	"testing"
)

// A payment to an account never paid before says so, and who asks, on
// WhatsApp too, before the buttons, and in the chat's own card; and the
// words on when it ends are true: the buttons stop, the request does not.
func TestFirstPaymentIsSaidInTheChats(t *testing.T) {
	w := newWAWorld(t)
	owner := w.tenant(t, "Kunle Buyers", "owner@kunle.test")
	bob := w.member(t, owner, "bob@kunle.test", "approver", "credit_officer", "owner")
	const bn = "+2348010000002"
	w.bind(t, bob, bn)
	w.say(t, bn, "hi")
	wf := publishFlow(t, owner, payFlow)
	run := owner.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"input": map[string]any{"amount": 4500000, "account": "0123456789"}})["run_id"].(string)
	w.tick(t)
	m := w.graph.Last(t, bn)
	for _, want := range []string{"First payment to this account", "Asked by ", "These buttons work until", "send *approvals*"} {
		if !strings.Contains(m.Text, want) {
			t.Errorf("no %q in: %s", want, m.Text)
		}
	}
	if strings.Contains(m.Text, "This request expires") || len(m.Buttons) != 2 {
		t.Errorf("the request: %+v", m)
	}

	// The list and the chat's card say who asked, and tell the one who
	// asked that it is not theirs to decide.
	for _, a := range bob.must(200, "GET", "/v1/approvals", nil)["approvals"].([]any) {
		if x := a.(map[string]any); x["run_id"] == run && (x["asked_by"] == nil || x["first_payment"] != true || x["not_yours"] != nil) {
			t.Errorf("bob's list: %v", x)
		}
	}
	for _, a := range owner.must(200, "GET", "/v1/approvals", nil)["approvals"].([]any) {
		if x := a.(map[string]any); x["run_id"] == run && x["not_yours"] == nil {
			t.Errorf("the owner asked for it: %v", x)
		}
	}
	var card map[string]any
	for _, x := range bob.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
		if a, _ := x.(map[string]any)["approval"].(map[string]any); a != nil && a["run_id"] == run {
			card = a
		}
	}
	if card == nil || card["first_payment"] != true || card["asked_by"] == nil || card["not_yours"] != nil {
		t.Errorf("bob's card: %v", card)
	}
}
