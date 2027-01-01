package builder

import (
	"slices"
	"testing"

	"github.com/israel-duff/taskiem/connectors/app"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/wd"
)

// A goal naming a business linked on Taskiem is offered the link
// templates as one saying "a linked business" is (business links L6).
func TestNamesLinked(t *testing.T) {
	c := Context{Linked: []LinkedBusiness{{Name: "Dangote Stores", Role: "supplier"}, {Name: "Ada's Kitchen", Role: "customer"}}}
	for goal, want := range map[string]bool{
		"pay Dangote's bills every Friday after I approve": true,
		"tell me when ada orders":                          true,
		"pay my staff every Friday":                        false,
		"pay the dan bills":                                false,
	} {
		if got := c.NamesLinked(goal); got != want {
			t.Errorf("%q: %v, want %v", goal, got, want)
		}
	}
	if (Context{}).NamesLinked("pay Dangote") {
		t.Error("no links: nothing named")
	}
}

// The steps of the business's app are offered only where they can work: a
// goal that names the app, or a tool for customers being changed.
func TestAppStepsOffered(t *testing.T) {
	reg := connector.NewRegistry()
	if err := reg.Register(app.New(nil)); err != nil {
		t.Fatal(err)
	}
	b := &Builder{}
	tool := []byte(`{"schema":"wd/v1","id":"wf_t","version":1,"name":"Book","trigger":{"type":"manual"},"inputs":{"schema":{"type":"object","properties":{}}},"outputs":[{"name":"ok","title":"Paid","description":"Whether it was paid","type":"boolean","value":"=true"}],"tool":{"name":"Book","command":"book","about":"Book a time","for":"customers"},"steps":[{"id":"a","type":"connector","connector":"app@1","action":"payment","input":{"payment":"p"}}]}`)
	if _, err := wd.Load(tool); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		goal string
		base []byte
		want bool
	}{
		{"open a case with the recovery agency's system and ask the head of collections to approve", nil, false},
		{"when someone uses our app, ask them to pay for the booking", nil, true},
		{"ask them to pay before it is booked", tool, true},
		{"remind customers on WhatsApp to pay", nil, false},
	} {
		_, refs, _ := b.contextDoc(Request{Goal: c.goal, Base: c.base}, reg)
		if got := slices.Contains(refs, "app@1"); got != c.want {
			t.Errorf("%q: offered %v, want %v (%v)", c.goal, got, c.want, refs)
		}
	}
}
