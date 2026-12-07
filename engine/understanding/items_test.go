package understanding

import (
	"strings"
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
		{"record a sale of 2 bags of rice 30k", []string{"2 bag of rice"}, 3000000},
		{"sold a crate of 30 eggs 4k", []string{"1 crate of 30 eggs"}, 400000},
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

// What is no thing, and names that start with a number.
func TestItemsNotThings(t *testing.T) {
	for _, c := range []struct {
		text   string
		want   []string // String() of each line, read by ItemsAll
		unsure bool
		money  int64
	}{
		// Where it goes, a house's number, a line pointed at by its place.
		{"I need 2 bags of rice, deliver to 15 Allen avenue", []string{"2 bag of rice"}, false, 0},
		{"I need 2 bags of rice. No 3 Bode Thomas street", []string{"2 bag of rice"}, false, 0},
		{"I need 2 bags of rice, my address is 4 Ojo road", []string{"2 bag of rice"}, false, 0},
		{"I need 2 bags of rice\n15 Allen avenue, Ikeja", []string{"2 bag of rice"}, false, 0},
		{"I need 3 bags of rice, 2nd one should be ofada", []string{"3 bag of rice"}, true, 0},
		{"I need 2 bags of rice, Allen avenue", []string{"2 bag of rice", "Allen avenue"}, true, 0},
		{"I need 2 packs of close-up and 3 golden morn", []string{"2 pack of close-up", "3 golden morn"}, false, 0},
		// A name that starts with a number.
		{"I want 2 cartons of 7up and 3 crates of 33 export", []string{"2 carton of 7up", "3 crate of 33 export"}, false, 0},
		{"sold 2 cartons of 7up 9k", []string{"2 carton of 7up"}, false, 900000},
		{"sold 3in1 coffee 2 packs 3k", []string{"2 pack of 3in1 coffee"}, false, 300000},
		// A reference's number is no money and no thing.
		{"sold 2 indomie, receipt 12345", []string{"2 indomie"}, false, 0},
		{"sold 2 indomie 1500, ref no 99881", []string{"2 indomie"}, false, 150000},
		// A size before the unit stays with the name.
		{"sold 2 25kg bags of rice", []string{"2 bag of 25kg rice"}, false, 0},
		// How many and the unit after the name.
		{"sold rice 3 bags 45k", []string{"3 bag of rice"}, false, 4500000},
		// Part of one: counts are whole, so not sure.
		{"sold 1 and half carton indomie", []string{"carton of indomie"}, true, 0},
		{"sold 1.5 kg meat", []string{"kg of meat"}, true, 0},
		{"a dozen eggs", []string{"1 dozen of eggs"}, false, 0},
	} {
		a := Read(c.text, Options{})
		ls, unsure := a.ItemsAll([]string{"sold", "need", "want"})
		var got []string
		for _, l := range ls {
			got = append(got, l.String())
		}
		if strings.Join(got, "|") != strings.Join(c.want, "|") || unsure != c.unsure {
			t.Errorf("%q: lines %q unsure %v, want %q %v", c.text, got, unsure, c.want, c.unsure)
		}
		if c.unsure && a.Items([]string{"sold", "need", "want"}) != nil {
			t.Errorf("%q: Items read though not sure", c.text)
		}
		if m, _ := a.MoneyBesides(ls); m.Kobo != c.money {
			t.Errorf("%q: money %d, want %d", c.text, m.Kobo, c.money)
		}
	}
}

// Units as people write them, as the unit for one.
func TestUnitOne(t *testing.T) {
	for in, want := range map[string]string{"pcs": "piece", "ctns": "carton", "Cartons": "carton", "packs": "pack", "pack": "pack", "boxes": "box",
		"pieces": "piece", "doz": "dozen", "loaves": "loaf", "shirt": ""} {
		if got := UnitOne(in); got != want {
			t.Errorf("UnitOne(%q) = %q, want %q", in, got, want)
		}
	}
	if !PackUnit("ctns") || !PackUnit("crates") || PackUnit("bottle") || PackUnit("kg") {
		t.Error("PackUnit")
	}
	for w, want := range map[string]bool{"cartons": true, "the one": true, "please": true, "rice": false, "usual": false, "my usual": false} {
		if Plain(w) != want {
			t.Errorf("Plain(%q) = %v", w, !want)
		}
	}
}
