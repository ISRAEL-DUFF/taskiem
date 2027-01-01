package wdtext

import (
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/wd"
)

// A tool is read back after its steps (made tools §13, Describe it): the
// command that calls it, who may use it, what it asks and what it says
// back, in the person's language; a workflow that is no tool is not.
func TestDescribeReadsTheToolBack(t *testing.T) {
	def, err := wd.Load([]byte(changesV1))
	if err != nil {
		t.Fatal(err)
	}
	text := Text(Describe(def, nil))
	for _, want := range []string{"• Use it from the chat with /fuel: Log fuel", "• Your own people can use it", "• It asks for: amount", "• It answers with words"} {
		if !strings.Contains(text, want) {
			t.Errorf("lacks %q:\n%s", want, text)
		}
	}
	cust := strings.Replace(changesV1, `"says":["fuel"],`, `"for":"customers",`, 1)
	cust = strings.Replace(cust, `"description":"Spent",`, `"description":"Spent","public":true,`, 1)
	if def, err = wd.Load([]byte(cust)); err != nil {
		t.Fatal(err)
	}
	if text := Text(DescribeIn(def, nil, lang.PCM)); !strings.Contains(text, "Your customers fit use am") || !strings.Contains(text, "/fuel") {
		t.Errorf("for customers, in Pidgin:\n%s", text)
	}
	// With roles, who may use it says them; for linked businesses, words
	// of its own, not a change's (review M6, 7).
	roles := strings.Replace(changesV1, `"trigger":{"type":"manual"},`, `"trigger":{"type":"manual"},"roles":["owner","manager"],`, 1)
	if def, err = wd.Load([]byte(roles)); err != nil {
		t.Fatal(err)
	}
	if text := Text(Describe(def, nil)); !strings.Contains(text, "• Only these can use it, besides the owners: owner, manager") || strings.Contains(text, "Your own people") {
		t.Errorf("roles:\n%s", text)
	}
	linked := &wd.Definition{Tool: &wd.Tool{Name: "Prices", Command: "prices-now", For: wd.ToolForLinked}}
	if got := Text(describer{lang: lang.EN}.tool(linked)); !strings.Contains(got, "Businesses you are linked with can use it") || strings.Contains(got, "can now use") {
		t.Errorf("linked: %s", got)
	}
	plain := strings.Replace(changesV1, `"tool":{"name":"Log fuel","command":"fuel","about":"Record fuel","says":["fuel"],
	  "answer":{"type":"text","text":"='Logged'"}},`, "", 1)
	if def, err = wd.Load([]byte(plain)); err != nil {
		t.Fatal(err)
	}
	if text := Text(Describe(def, nil)); strings.Contains(text, "chat") {
		t.Errorf("no tool, yet:\n%s", text)
	}
}

// Why a tool asks is shown to a person: its steps by name, or in words
// what one without a name does, never by id.
func TestStepNames(t *testing.T) {
	def, err := wd.Load([]byte(`{"schema":"wd/v1","id":"wf_x","version":1,"name":"Expense","trigger":{"type":"manual"},"steps":[
		{"id":"big","type":"branch","config":{"paths":[{"name":"yes","when":"=true","steps":[
			{"id":"ask","type":"approval","name":"Ask the owner","config":{"role":"owner"}}]}]}},
		{"id":"tell_her","type":"approval","config":{"role":"finance_manager"}},
		{"id":"pay","type":"template","name":"Pay the_supplier","template":"pay-one"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	got := StepNames(def, nil, []string{"ask", "tell_her", "pay__send", "pay__check", "gone"})
	if len(got) != 3 || got[0] != "Ask the owner" || !strings.Contains(got[1], "finance manager") || strings.Contains(got[1], "tell_her") || got[2] != "Pay the supplier" {
		t.Errorf("%q", got)
	}
}
