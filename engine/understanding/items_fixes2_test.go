package understanding

import (
	"strings"
	"testing"
)

// Lines read as people write them: a big count before a unit, two
// numbers in a row, a model's number or a size after a name, a name
// written as a person's after how many; each line's own money.
func TestItemsNamesAndCounts(t *testing.T) {
	for _, c := range []struct {
		text string
		want []string // String() of each line
	}{
		// A big count, grouped by thousands or not, before a unit.
		{"I sold 100000 sachets water", []string{"100000 sachet of water"}},
		{"I sold 1,000 sachets of pure water 20k", []string{"1000 sachet of pure water"}},
		// Two numbers in a row: how many, then the name's.
		{"I sold 2 33 export 3k cash", []string{"2 33 export"}},
		{"2 33 export spoilt", []string{"2 33 export"}},
		// A model's number after a name, followed only by more of it.
		{"I sold 2 iPhone 13 pro 850k", []string{"2 iPhone 13 pro"}},
		{"I need 2 HP 15 laptops", []string{"2 HP 15 laptops"}},
		{"sold 1 Air Max 90 size 42 20k", []string{"1 Air Max 90 size 42"}},
		// A size after a name stays in it.
		{"sold 3 Hennessy VS 70cl", []string{"3 Hennessy VS 70cl"}},
		{"sold 4 Indomie Chicken 70g", []string{"4 Indomie Chicken 70g"}},
		{"2 cartons of Indomie Super Pack 120g came in", []string{"2 carton of Indomie Super Pack 120g"}},
		{"5 Peak milk 400g tin", []string{"5 Peak milk 400g tin"}},
		// Still two lines, and still how many after a name.
		{"sold 3 rice 1500 2 beans 900", []string{"3 rice", "2 beans"}},
		{"sold rice 3 bags 45k", []string{"3 bag of rice"}},
		{"sold 2 rice 2000 or 3000", []string{"2 rice"}},
		{"sold 2 rice to Mama Tunde", []string{"2 rice"}},
	} {
		ls, _ := Read(c.text, Options{}).ItemsAll([]string{"sold", "need", "came in", "spoilt"})
		var got []string
		for _, l := range ls {
			got = append(got, l.String())
		}
		if strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("%q: lines %q, want %q", c.text, got, c.want)
		}
	}
	// A big number with nothing of a thing after it is money.
	a := Read("sold 2 rice 150000", Options{})
	if m, _ := a.MoneyBesides(a.Items([]string{"sold"})); m.Kobo != 15000000 {
		t.Errorf("money after: %+v", m)
	}
}

func TestMoneyByLine(t *testing.T) {
	for _, c := range []struct {
		text   string
		each   []int64
		unsure bool
	}{
		{"I sold 2 rice 5k and 3 beans 2k", []int64{500000, 200000}, false},
		{"I sold 12 rice 1800 and 1 beans 1200", []int64{180000, 120000}, false},
		{"I sold 3 bread for 1,500 and 2 milk 800", []int64{150000, 80000}, false},
		{"sold 2 rice and 3 beans 5k 2k", nil, true},
		{"sold 2 rice 5k and 3 beans", nil, true},
		// One amount after the lines, or one line: MoneyBesides's.
		{"sold 2 rice and 3 beans 5k", nil, false},
		{"today I sold 1 crate eggs, 3 bread, 2 peak milk for 12k cash", nil, false},
		{"sold 2 rice 5k", nil, false},
	} {
		a := Read(c.text, Options{})
		each, unsure := a.MoneyByLine(a.Items([]string{"sold"}))
		var got []int64
		for _, e := range each {
			got = append(got, e.Kobo)
		}
		if len(got) != len(c.each) || unsure != c.unsure {
			t.Errorf("%q: %v unsure %v, want %v %v", c.text, got, unsure, c.each, c.unsure)
			continue
		}
		for i := range got {
			if got[i] != c.each[i] {
				t.Errorf("%q: %v, want %v", c.text, got, c.each)
			}
		}
	}
}
