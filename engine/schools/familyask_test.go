package schools

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// The family's questions and promises (docs/spec/voice.md §36), read
// against the family's own children only.
func TestReadFamilyAskAndPromise(t *testing.T) {
	due := time.Date(2099, 9, 7, 0, 0, 0, 0, time.UTC)
	kids := []AskChild{
		{ID: uuid.New(), Name: "Ebube Eze", Terms: []AskTerm{{Term: "First term", OwedKobo: 10_000_000, DueOn: &due}}, Account: "9199711905", Bank: "Wema Bank"},
		{ID: uuid.New(), Name: "Chidi Eze"},
	}
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, askLagos) // a Monday
	for _, c := range []struct{ words, kind, has, not string }{
		{"How much I still owe for Ebube?", AskOwe, "₦100,000 still to pay for Ebube", "Chidi"},
		{"wetin remain for Ebube fees", AskOwe, "Ebube", "Chidi"},
		{"Has Chidi result come out?", AskResults, "Chidi", "Ebube"},
		{"When do I pay the fees?", AskWhen, "due 7 Sep 2099", ""},
		{"How much does Tunde owe?", AskOther, "I can answer about Ebube and Chidi. For anything else, ask the school.", "₦"},
		{"Good morning", AskNone, "", ""},
	} {
		a := ReadFamilyAsk(c.words, kids, now)
		if a.Kind != c.kind || !strings.Contains(a.Text(), c.has) || (c.not != "" && strings.Contains(a.Text(), c.not)) {
			t.Errorf("%q: %q %q", c.words, a.Kind, a.Text())
		}
	}
	list, ok := ReadPromise("I go pay half on Friday, the rest next week", 10_000_000, now)
	if !ok || len(list) != 2 || list[0] != (Instalment{AmountKobo: 5_000_000, DueOn: "2026-12-11"}) || list[1] != (Instalment{AmountKobo: 5_000_000, DueOn: "2026-12-14"}) {
		t.Errorf("promise: %v %v", list, ok)
	}
	if _, ok := ReadPromise("When do I pay?", 10_000_000, now); ok {
		t.Error("a question read as a promise")
	}
	if got := AskWho("I will pay for Chidi tomorrow", kids); len(got) != 1 || got[0].Name != "Chidi Eze" {
		t.Errorf("who: %v", got)
	}
}
