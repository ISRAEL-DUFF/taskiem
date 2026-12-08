package api

import (
	"testing"

	"github.com/israel-duff/taskiem/engine/understanding"
)

// The model's free words may be its own, but never a number the message
// does not hold: an order's number, an account or an amount in a note.
func TestGroundFreeWordsNumbers(t *testing.T) {
	one, _ := chatActionByID("orders.one")
	an := understanding.Read("where is my last order?", understanding.Options{})
	if got, refused := groundValues(an, one, map[string]string{"ref": "TK-A1B2C3"}, nil); got["ref"] != "" || len(refused) != 1 {
		t.Errorf("an order's number made up: %v refused %v", got, refused)
	}
	an = understanding.Read("where is TK-A1B2C3", understanding.Options{})
	if got, refused := groundValues(an, one, map[string]string{"ref": "TK-A1B2C3"}, nil); got["ref"] != "TK-A1B2C3" || len(refused) > 0 {
		t.Errorf("an order's number said: %v refused %v", got, refused)
	}
	ask, _ := chatActionByID("saved.ask")
	mum := []understanding.Known{{ID: "mum", Kind: "person", Name: "mum"}}
	an = understanding.Read("wetin be mama number?", understanding.Options{Known: mum})
	if got, _ := groundValues(an, ask, map[string]string{"name": "@mum", "what": "phone"}, mum); got["what"] != "phone" {
		t.Errorf("the model's own words, no number: %v", got)
	}
	if got, refused := groundValues(an, ask, map[string]string{"name": "@mum", "what": "phone 08031234567"}, mum); got["what"] != "" || len(refused) != 1 {
		t.Errorf("a number the message does not hold: %v refused %v", got, refused)
	}
}
