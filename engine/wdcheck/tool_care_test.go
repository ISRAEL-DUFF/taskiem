package wdcheck_test

import (
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/expansion"
	"github.com/israel-duff/taskiem/engine/wdcheck"
	"github.com/israel-duff/taskiem/templates"
)

// A members' tool answers at once only when the conditions of its writing
// steps are false for what it was asked. A condition that reads anything
// of the trigger but what was asked (the tool, the channel: there in the
// run, not when care is worked out) relaxes nothing (finding ENG-4).
func TestToolCareIsNotRelaxedByWhatOnlyTheRunHas(t *testing.T) {
	reg := registry(t)
	find := expansion.Library(templates.Default())
	tell := func(when string) []byte {
		return toolDoc(plainTool, `[{"id":"tell","type":"connector","connector":"notify@1","action":"tell","when":"`+when+`","input":{"message":"Hello"}}]`, "")
	}
	for _, when := range []string{"=has(trigger.tool)", "=trigger.channel != ''", "=has(trigger.body.done) || has(trigger.tool)", "=trigger['tool'] != null", "=size(trigger) > 1"} {
		care, err := wdcheck.ToolCare(tell(when), reg, find, nil)
		if err != nil {
			t.Fatalf("%s: %v", when, err)
		}
		if got := care.For(map[string]any{}); got != wdcheck.CareYes {
			t.Errorf("a write when %s: a call meets %q, not yes (%+v)", when, got, care)
		}
	}
	// What was asked still does.
	care, err := wdcheck.ToolCare(tell("=has(trigger.body.done)"), reg, find, nil)
	if err != nil {
		t.Fatal(err)
	}
	if care.For(map[string]any{}) != wdcheck.CareAnswers || care.For(map[string]any{"done": true}) != wdcheck.CareYes {
		t.Errorf("a write when asked: %+v", care)
	}
}

// A step that runs another workflow takes that workflow's care: one that
// pays makes the tool ask for a passkey, and one Taskiem cannot read
// counts as paying.
func TestToolCareFollowsSubflows(t *testing.T) {
	reg := registry(t)
	find := expansion.Library(templates.Default())
	doc := toolDoc(plainTool, `[{"id":"sub","type":"subflow","config":{"workflow":"0198c0de-0000-7000-8000-000000000001"}}]`, "")
	child := func(level string) wdcheck.Children {
		return func(string, int) string { return level }
	}
	for name, c := range map[string]struct {
		children wdcheck.Children
		want     string
	}{
		"a child that pays":       {child(wdcheck.CareStepUp), wdcheck.CareStepUp},
		"a child that writes":     {child(wdcheck.CareYes), wdcheck.CareYes},
		"a child that only reads": {child(wdcheck.CareAnswers), wdcheck.CareYes},
		"a child not known":       {child(""), wdcheck.CareStepUp},
		"no way to read children": {nil, wdcheck.CareStepUp},
	} {
		care, err := wdcheck.ToolCare(doc, reg, find, c.children)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if care.Level != c.want {
			t.Errorf("%s: %s, want %s", name, care.Level, c.want)
		}
	}
}

// A tool for customers may not send a request that writes with one of the
// business's secrets: that can be a payment by another name.
func TestCustomersToolMayNotWriteWithASecret(t *testing.T) {
	reg := registry(t)
	post := `[{"id":"send","type":"http","config":{"method":"POST","class":"unsafe_write","url":"https://api.pay.example/transfers","headers":{"Authorization":"='Bearer ' + secrets.pay_key"},"body":{"amount":5000}}}]`
	customers := `{"name":"P","command":"refund-me","about":"x","for":"customers"}`
	probs := wdcheck.Check(toolDoc(customers, post, ""), reg)
	found := false
	for _, p := range probs {
		if p.Path == "/steps/send" && strings.Contains(p.Message, "secret") {
			found = true
		}
	}
	if !found {
		t.Errorf("a customers' tool that writes with a secret passed: %v", probs)
	}
	// A members' tool may: it asks its member yes.
	for _, p := range wdcheck.Check(toolDoc(plainTool, post, ""), reg) {
		if p.Path == "/steps/send" && strings.Contains(p.Message, "secret") {
			t.Errorf("a members' tool was refused: %v", p)
		}
	}
}
