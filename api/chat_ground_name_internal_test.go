package api

import (
	"testing"

	"github.com/israel-duff/taskiem/engine/understanding"
)

// The model's reading of who an invoice is for, a business's name written
// in small letters ("ismarty"), is kept: never put aside for another name
// the message holds (the tester's "I want to issue an invoice to ismarty
// for testing Taskiem", with a customer called Taskiem in the book).
func TestGroundModelLowercaseName(t *testing.T) {
	a, ok := chatActionByID("money.invoice")
	if !ok {
		t.Fatal("no invoice action")
	}
	text := "I want to issue an invoice to ismarty for testing Taskiem"
	known := []understanding.Known{{ID: "Taskiem", Kind: knownCustomer, Name: "Taskiem"}}
	an := understanding.Read(text, understanding.Options{Known: known})
	out, refused := groundValues(an, a, map[string]string{"who": "ismarty", "for": "testing Taskiem"}, known)
	if out["who"] != "ismarty" || len(refused) != 0 {
		t.Fatalf("who: %q, refused %v", out["who"], refused)
	}
	// A name the message does not hold is still refused.
	out, refused = groundValues(an, a, map[string]string{"who": "Kemi"}, known)
	if out["who"] == "Kemi" || len(refused) == 0 {
		t.Fatalf("a name not written: %q, refused %v", out["who"], refused)
	}
	// Nor the action's own word.
	if writtenIn(text, "invoice", chatIntents["money.invoice"].Words) {
		t.Fatal("the action's word taken as a name")
	}
}

// A bare number the model gives as money is taken only as the message
// writes it: never two numbers joined, nor a "k" the person did not write.
func TestGroundModelBareNumber(t *testing.T) {
	a, ok := chatActionByID("money.invoice")
	if !ok {
		t.Fatal("no invoice action")
	}
	for _, c := range []struct {
		text, amount string
		taken        bool
	}{
		{"bill ispend for the cleaner, 1500", "1500", true},
		{"bill ispend for the cleaner, 1,500.", "1,500", true},
		{"bill ispend for 1 bag, 500", "1 500", false},
		{"bill ispend 1500", "1500k", false},
		{"bill ispend for the cleaner, 21500", "1500", false},
	} {
		an := understanding.Read(c.text, understanding.Options{})
		out, _ := groundValues(an, a, map[string]string{"who": "ispend", "amount": c.amount}, nil)
		if got := out["amount"] != "" && out["amount"] != "₦0"; got != c.taken {
			t.Errorf("%q with %q: taken %v (%q)", c.text, c.amount, got, out["amount"])
		}
	}
}

// A model's command read back by its shape keeps a name of several words
// whole: "invoice Ada Obi 25,000 for rice" is Ada Obi, ₦25,000, rice.
func TestTypedValuesWholeName(t *testing.T) {
	a, ok := chatActionByID("money.invoice")
	if !ok {
		t.Fatal("no invoice action")
	}
	v := typedValues(a, "invoice Ada Obi 25,000 for rice")
	if v["who"] != "Ada Obi" || v["amount"] != "25,000" || v["for"] != "rice" {
		t.Fatalf("values: %v", v)
	}
	if v := typedValues(a, "invoice ispend 1500"); v["who"] != "ispend" || v["amount"] != "1500" {
		t.Fatalf("values: %v", v)
	}
}
