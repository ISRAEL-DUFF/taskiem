package api

import (
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/understanding"
)

// An invoice said about a saved person by "@name", in people's own order
// of words (the founder, 24 December 2026: "Send a 50k invoice to @ade for
// cleaning services rendered"): who, how much and for what are read, as
// they are for a name written plainly.
func TestInvoiceToSavedNameInWords(t *testing.T) {
	read := func(text string, known ...understanding.Known) engineReading {
		return engineRead(text, chatActions, understanding.Options{Known: known})
	}
	ade := []understanding.Known{{ID: "ade", Kind: "person", Name: "ade", Nicknames: []string{"Ade"}}, {ID: "ade", Kind: "payee", Name: "ade"}}
	for _, in := range []string{
		"send a 50k invoice to @ade for cleaning services rendered",
		"Send an 50k invoice to @ade for cleaning services rendered",
		"send an invoice of 50k to @ade for cleaning services rendered",
		"send @ade an invoice of 50k for cleaning services rendered",
		"send @ade a 50k invoice for cleaning services rendered",
		"create a 50k invoice for @ade for cleaning services rendered",
		"send an invoice to @ade for 50k for cleaning services rendered",
		"send a 50k invoice for cleaning services rendered to @ade",
	} {
		for name, er := range map[string]engineReading{"saved": read(in, ade...), "not saved": read(in),
			"a customer of the name too": read(in, append([]understanding.Known{{ID: "c1", Kind: knownCustomer, Name: "Ade"}}, ade...)...)} {
			if er.Action != "money.invoice" || !er.Sure || er.Values["amount"] != "50000" || er.Values["for"] != "cleaning services rendered" ||
				er.Values["who"] != "@ade" && name != "a customer of the name too" {
				t.Errorf("%q (%s): %s sure=%v %v missing %v", in, name, er.Action, er.Sure, er.Values, er.Missing)
			}
		}
	}
	// No amount: asked, for the one said.
	if er := read("send an invoice to @ade for cleaning", ade...); er.Sure || er.Values["who"] != "@ade" {
		t.Errorf("no amount: %v %v", er.Sure, er.Values)
	}
	// One named in passing is not who it is for; two are asked.
	if er := read("send a 50k invoice to Bisi for the trip with @ade", ade...); er.Values["who"] == "@ade" {
		t.Errorf("in passing: %v", er.Values)
	}
	if er := read("send a 50k invoice to @ade and to @bola", ade...); er.Sure {
		t.Errorf("two: %v", er.Values)
	}
	// Not invoices.
	for _, in := range []string{"send 20k to @ade for groceries", "don't send a 50k invoice to @ade"} {
		if er := read(in, ade...); er.Action == "money.invoice" {
			t.Errorf("%q: an invoice %v", in, er.Values)
		}
	}
}

// "create" also asks to build a workflow: one invoice to a saved name is
// not a build, whatever makes it happen again is.
func TestCreateInvoiceIsNotABuild(t *testing.T) {
	for in, build := range map[string]bool{
		"create an invoice of 50k to @ade for cleaning":      false,
		"Create a 50k invoice for @ade for cleaning":         false,
		"create @ade an invoice of 50k for monthly cleaning": false,
		"create an invoice for @ade for cleaning":            false,
		"create a 50k invoice for @ade every month":          true,
		"create a monthly 50k invoice for @ade":              true,
		"create an invoice for @ade when an order is paid":   true,
		"create a workflow that sends a 50k invoice to @ade": true,
		"create an invoice reminder":                         true,
		"create a page for my shop":                          true,
		"create a workflow that texts @ade":                  true,
		"build an invoice tool for @ade":                     true,
		"every Friday send a 50k invoice to @ade":            true,
	} {
		if _, got := waBuildGoal(in, strings.ToLower(in)); got != build {
			t.Errorf("%q: build %v, want %v", in, got, build)
		}
	}
}
