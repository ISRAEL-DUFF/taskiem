package understanding

import (
	"slices"
	"testing"
)

// The words an action is said by, the free words after one, names no
// reader placed, and a model's values checked against the message.
func TestWords(t *testing.T) {
	a := Read("pls Cash in 20,000 till", Options{})
	if !a.Says("cash in") || a.Says("cash out") || !a.Says("please") {
		t.Error("Says")
	}
	if got := Read("make an invoice for Bola Ahmed 40k for catering", Options{}).After(6, "for"); got != "catering" {
		t.Errorf("After = %q", got)
	}
	if got := Read("I spent 12k on diesel, thanks", Options{}).After(6, "on"); got != "diesel" {
		t.Errorf("After stops at punctuation: %q", got)
	}
	if got := Read("remind Ngozi of what she owes", Options{}).NameRuns("remind"); !slices.Equal(got, []string{"Ngozi"}) {
		t.Errorf("NameRuns = %q", got)
	}
	// A name a reader took is not a run; its title is kept by TitleBefore.
	a = Read("Iya Bisi is owing me 4k", Options{})
	if n, ok := a.Best(KindName); !ok || a.TitleBefore(n.Value, n.Span) != "Iya Bisi" {
		t.Errorf("TitleBefore: %+v", n)
	}
}

func TestCheck(t *testing.T) {
	known := []Known{{ID: "chidi", Kind: "payee", Name: "chidi", Nicknames: []string{"Chidi Okeke"}}, {ID: "home", Kind: "place", Name: "home"}}
	a := Read("send 45k to 0123456789 gtb, or Chidi Okeke, call 08031234567", Options{Known: known})
	for _, c := range []struct {
		fd   Field
		said string
		want string
	}{
		{Field{Kind: KindAccount}, "0123456789", "0123456789"},
		{Field{Kind: KindAccount}, "0123456780", ""},  // not in the message
		{Field{Kind: KindAccount}, "08031234567", ""}, // a phone
		{Field{Kind: KindBank}, "GTBank", "Guaranty Trust Bank"},
		{Field{Kind: KindBank}, "Access Bank", ""},
		{Field{Kind: KindAmount}, "45,000", "4500000"},
		{Field{Kind: KindAmount}, "450000", ""},
		{Field{Kind: KindKnown, Known: []string{"payee"}}, "@chidi", "chidi"},
		{Field{Kind: KindKnown, Known: []string{"payee"}}, "home", ""}, // not a payee, nor named
	} {
		v, ok := a.Check(c.fd, c.said)
		if c.want == "" && ok || c.want != "" && v.Value != c.want {
			t.Errorf("Check(%s, %q) = %q %v, want %q", c.fd.Kind, c.said, v.Value, ok, c.want)
		}
	}
	// A payee field is filled by a payee only.
	r := Read("send home 5k", Options{Known: known}).Fill(Frame{Fields: []Field{{Name: "who", Kind: KindKnown, Known: []string{"payee"}}}})
	if r.Get("who") != "" {
		t.Errorf("a place filled a payee field: %+v", r.Values)
	}
}
