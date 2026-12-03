package understanding

import (
	"testing"
)

// Lines of things: how many, the unit, the name as written, with no
// catalogue; money said besides them; words around them set aside.
func TestItems(t *testing.T) {
	for _, c := range []struct {
		text  string
		want  []string // String() of each line
		money int64
	}{
		{"I sell 3 bag rice and 2 carton indomie, 45k cash", []string{"3 bag of rice", "2 carton of indomie"}, 4500000},
		{"today I sold 1 crate eggs, 3 bread, 2 peak milk for 12k cash", []string{"1 crate of eggs", "3 bread", "2 peak milk"}, 1200000},
		{"sold 4 plates jollof rice and 2 chicken 14500 pos", []string{"4 plate of jollof rice", "2 chicken"}, 1450000},
		{"I need 2 carton indomie chicken and one crate egg. Deliver tomorrow before 12", []string{"2 carton of indomie chicken", "1 crate of egg"}, 0},
		{"12 crates of Star came in today, 4,200 per crate", []string{"12 crate of Star"}, 420000},
		{"3 pcs of shirt 9k", []string{"3 piece of shirt"}, 900000},
		{"good morning ma", nil, 0},
	} {
		a := Read(c.text, Options{})
		ls := a.Items([]string{"sold", "sell", "came in", "need"})
		var got []string
		for _, l := range ls {
			got = append(got, l.String())
		}
		if len(got) != len(c.want) {
			t.Errorf("%q: lines %q, want %q", c.text, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%q: line %d %q, want %q", c.text, i, got[i], c.want[i])
			}
		}
		m, _ := a.MoneyBesides(ls)
		if m.Kobo != c.money {
			t.Errorf("%q: money %d, want %d", c.text, m.Kobo, c.money)
		}
	}
	// The line as written, for staff to see.
	if ls := Read("I need 2 carton indomie chicken", Options{}).Items(nil); len(ls) != 1 || ls[0].Text != "2 carton indomie chicken" || ls[0].Name != "indomie chicken" {
		t.Errorf("text: %+v", ls)
	}
	// An address: the rest of its line.
	if got := Read("2 jolof, deliver to 12 Herbert Macaulay, Yaba. Thanks", Options{}).Rest("deliver to"); got != "12 Herbert Macaulay, Yaba" {
		t.Errorf("Rest = %q", got)
	}
}
