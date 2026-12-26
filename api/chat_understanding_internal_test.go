package api

import (
	"reflect"
	"testing"

	"github.com/israel-duff/taskiem/engine/understanding"
)

func catalogueAction(t *testing.T, id string) chatAction {
	t.Helper()
	for _, a := range chatActions {
		if a.ID == id {
			return a
		}
	}
	t.Fatalf("no action %s", id)
	return chatAction{}
}

// A catalogue action is a frame of the understanding engine: Pay an
// account number is filled from a message by the readers that read a
// payment, in the forms its questions take.
func TestActionFrames(t *testing.T) {
	pay := catalogueAction(t, "pay.account")
	got := actionValues(pay, "pls send 45k to 0123456789 gtb chidi okeke for stock bought", understanding.Options{})
	want := map[string]string{"number": "0123456789", "bank": "Guaranty Trust Bank", "amount": "45000", "for": "stock bought"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("pay.account: %v, want %v", got, want)
	}
	// A saved payee by its name, from the business's own.
	person := catalogueAction(t, "pay.person")
	got = actionValues(person, "pay mama 12,500.50 for wages", understanding.Options{Known: []understanding.Known{{ID: "mum", Kind: "payee", Name: "Mum", Nicknames: []string{"mama"}}}})
	if got["who"] != "mum" || got["amount"] != "12500.50" || got["for"] != "wages" {
		t.Errorf("pay.person: %v", got)
	}
	// Every action's frame is well formed: at most one anchor, choices only
	// on choice fields.
	for _, a := range chatActions {
		anchors := 0
		for _, f := range actionFrame(a).Fields {
			if f.Anchor {
				anchors++
			}
			if len(f.Choices) > 0 && f.Kind != understanding.KindChoice {
				t.Errorf("%s.%s: choices on a %s field", a.ID, f.Name, f.Kind)
			}
		}
		if anchors > 1 {
			t.Errorf("%s: %d anchors", a.ID, anchors)
		}
	}
}
