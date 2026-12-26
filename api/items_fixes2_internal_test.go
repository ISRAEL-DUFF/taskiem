package api

import (
	"testing"

	"github.com/israel-duff/taskiem/engine/orders/read"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// A dozen is 12 only of a thing counted one by one; a pack or a measure
// of a thing with no unit is asked, never taken as one of it.
func TestUnitCountDozenAndMeasures(t *testing.T) {
	none := func(string) (int64, bool, error) { return 0, false, nil }
	for _, c := range []struct {
		base, unit string
		n, qty     int64
		known      bool
	}{
		{"", "dozen", 2, 24, true},
		{"piece", "dozen", 2, 24, true},
		{"egg", "dozen", 2, 24, true},
		{"bottle", "dozen", 1, 12, true},
		{"crate", "dozen", 2, 0, false},
		{"carton", "dozen", 1, 0, false},
		{"kg", "dozen", 1, 0, false},
		{"", "kg", 5, 0, false},
		{"", "litres", 2, 0, false},
		{"", "paint", 1, 0, false},
		{"", "bottle", 3, 3, true},
		{"", "carton", 2, 0, false},
	} {
		qty, _, known, err := unitCount(none, c.base, c.unit, c.n)
		if err != nil || qty != c.qty || known != c.known {
			t.Errorf("%d %s of a thing by the %q: %d %v, want %d %v", c.n, c.unit, c.base, qty, known, c.qty, c.known)
		}
	}
	// Told: a dozen of a crate's thing is what the business said.
	told := func(u string) (int64, bool, error) { return 2, unitOne(u) == "dozen", nil }
	if qty, did, known, _ := unitCount(told, "crate", "dozen", 3); qty != 6 || !did || !known {
		t.Errorf("told: %d %v %v", qty, did, known)
	}
	// A customer's order: the same rule.
	items := []storefront.Item{{ID: "e", Name: "Eggs", Unit: "crate", Available: true}}
	d := read.Draft{Lines: []read.Line{{ItemID: "e", Name: "Eggs", Quantity: 2, SaidUnit: "dozen", SaidQuantity: 2}}}
	if err := convertUnits(&d, items, func(string, string) (int64, bool, error) { return 0, false, nil }); err != nil {
		t.Fatal(err)
	}
	if l := d.Lines[0]; l.Quantity != 0 || l.Ask == nil {
		t.Errorf("a dozen of eggs by the crate: %+v", l)
	}
}

// A signed number after the name is how many: a number first is the
// name's then ("33 export -2 spoilt").
func TestAdjustSaidNameNumber(t *testing.T) {
	for _, c := range []struct {
		args, name, unit, note string
		change                 int64
	}{
		{"33 export -2 spoilt", "33 export", "", "spoilt", -2},
		{"33 export -2 crates spoilt", "33 export", "crates", "spoilt", -2},
		{"2 cartons indomie spoilt", "indomie", "cartons", "spoilt", -2},
	} {
		a, unit, ok := adjustSaid(c.args)
		if !ok || a.Name != c.name || unit != c.unit || a.Note != c.note || a.Change != c.change {
			t.Errorf("%q: %+v %q %v", c.args, a, unit, ok)
		}
	}
}

// A sale's words: each item's own money is the sale's in all; some with
// money and some not is not read; a count grouped by thousands is one.
func TestParseSaleEachLine(t *testing.T) {
	said, ok := stock.ParseSale("2 rice 5k and 3 beans 2k")
	if !ok || said.AmountKobo == nil || *said.AmountKobo != 700000 || len(said.Items) != 2 || said.Items[0].Name != "rice" ||
		said.Items[0].LineKobo != 500000 || said.Items[1].Name != "beans" || said.Items[1].LineKobo != 200000 {
		t.Errorf("each: %+v %v", said, ok)
	}
	said, ok = stock.ParseSale("3 bread for 1,500, 2 rice 800 cash")
	if !ok || *said.AmountKobo != 230000 || said.Items[0].Name != "bread" || said.PaidHow != stock.Cash {
		t.Errorf("for, commas: %+v %v", said, ok)
	}
	if said, ok := stock.ParseSale("2 rice 5k and 3 beans"); ok {
		t.Errorf("money of one of two: %+v", said)
	}
	said, ok = stock.ParseSale("1,000 sachets of pure water 20k")
	if !ok || len(said.Items) != 1 || said.Items[0].Quantity != 1000 || said.Items[0].Name != "pure water" || *said.AmountKobo != 2000000 {
		t.Errorf("thousands: %+v %v", said, ok)
	}
	// One amount after several: the sale's, as before.
	said, ok = stock.ParseSale("2 cartons indomie, 1 bag rice 60,000 transfer")
	if !ok || len(said.Items) != 2 || *said.AmountKobo != 6000000 || said.Items[1].LineKobo != 0 {
		t.Errorf("one amount: %+v %v", said, ok)
	}
	// Each line's money on the sale's lines, its price the nearest kobo.
	if p, l := lineMoney(100000, 3); p != 33333 || l != 100000 {
		t.Errorf("lineMoney: %d %d", p, l)
	}
}
