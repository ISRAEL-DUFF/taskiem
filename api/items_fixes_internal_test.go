package api

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/orders/read"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// A plain order's lines: where it goes, a house's number and a line
// pointed at by its place are no lines; a name may start with a number.
func TestEngineOrderLines(t *testing.T) {
	for _, c := range []struct {
		text string
		want []string // each line's words
		sure bool
	}{
		{"I need 2 bags of rice, deliver to 15 Allen avenue", []string{"2 bags of rice"}, true},
		{"I need 2 bags of rice. No 3 Bode Thomas street", []string{"2 bags of rice"}, true},
		{"I need 3 bags of rice, 2nd one should be ofada", []string{"3 bags of rice"}, false},
		{"I need 2 bags of rice, Allen avenue", []string{"2 bags of rice", "Allen avenue"}, false},
		{"I want 2 cartons of 7up and 3 crates of 33 export", []string{"2 cartons of 7up", "3 crates of 33 export"}, true},
		{"I want 1 and half carton indomie", []string{"1 and half carton indomie"}, false},
	} {
		said, _, sure := engineOrder(c.text)
		var got []string
		for _, l := range said.Lines {
			got = append(got, l.Words)
		}
		if strings.Join(got, "|") != strings.Join(c.want, "|") || sure != c.sure {
			t.Errorf("%q: lines %q sure %v, want %q %v", c.text, got, sure, c.want, c.sure)
		}
	}
	said, _, _ := engineOrder("I want 2 cartons of 7up and 3 crates of 33 export")
	if len(said.Lines) == 2 && (said.Lines[0].Unit != "carton" || said.Lines[1].Quantity != 3) {
		t.Errorf("units: %+v", said.Lines)
	}
}

// Units as written are the item reader's: "pcs" is "piece", "ctns"
// "carton", "packs" "pack".
func TestUnitOneShortForms(t *testing.T) {
	for in, want := range map[string]string{"pcs": "piece", "ctns": "carton", "ctn": "carton", "packs": "pack", "Cartons": "carton", "boxes": "box"} {
		if got := unitOne(in); got != want {
			t.Errorf("unitOne(%q) = %q, want %q", in, got, want)
		}
	}
	if !sameUnit("pcs", "pieces") || !sameUnit("ctn", "cartons") {
		t.Error("sameUnit")
	}
	// "1 carton of indomie is 8500 naira": a price, refused.
	m := unitIsRe.FindStringSubmatch("1 carton of indomie is 8500 naira")
	if m == nil || !moneyWords[strings.ToLower(m[4])] {
		t.Errorf("money: %q", m)
	}
	if m := unitIsRe.FindStringSubmatch("1 ctn of indomie is 40 pcs"); m == nil || moneyWords[m[4]] || unitOne(m[1]) != "carton" || unitOne(m[4]) != "piece" {
		t.Errorf("unit: %q", m)
	}
}

// A pack said of a thing with no unit is asked, never dropped; a dozen
// is 12; a bare count or a single thing's unit stays; once converted the
// said unit is cleared and their words kept to show.
func TestConvertUnitsNoUnit(t *testing.T) {
	items := []storefront.Item{{ID: "i", Name: "Indomie", Available: true}, {ID: "e", Name: "Eggs", Available: true},
		{ID: "c", Name: "Coke", Available: true}, {ID: "p", Name: "Peak", Unit: "piece", Available: true}}
	d := read.Draft{Lines: []read.Line{
		{ItemID: "i", Name: "Indomie", Quantity: 2, SaidUnit: "cartons", SaidQuantity: 2},
		{ItemID: "e", Name: "Eggs", Quantity: 2, SaidUnit: "dozen", SaidQuantity: 2},
		{ItemID: "c", Name: "Coke", Quantity: 3, SaidUnit: "bottles", SaidQuantity: 3},
		{ItemID: "p", Name: "Peak", Quantity: 2, SaidUnit: "ctns", SaidQuantity: 2},
	}}
	known := func(item, unit string) (int64, bool, error) {
		if item == "Peak" && unitOne(unit) == "carton" {
			return 24, true, nil
		}
		return 0, false, nil
	}
	if err := convertUnits(&d, items, known); err != nil {
		t.Fatal(err)
	}
	if l := d.Lines[0]; l.Quantity != 0 || l.Ask == nil || l.Ask.Text != "They asked for 2 cartons. How many Indomie is that?" || l.SaidUnit == "" || l.AskedFor != "2 cartons" {
		t.Errorf("no unit, a pack: %+v %+v", l, l.Ask)
	}
	if l := d.Lines[1]; l.Quantity != 24 || l.Ask != nil || l.SaidUnit != "" || l.AskedFor != "2 dozen" {
		t.Errorf("dozen: %+v", l)
	}
	if l := d.Lines[2]; l.Quantity != 3 || l.Ask != nil || l.SaidUnit != "" || l.AskedFor != "" {
		t.Errorf("a single thing's unit: %+v", l)
	}
	if l := d.Lines[3]; l.Quantity != 48 || l.SaidUnit != "" || l.SaidQuantity != 0 || l.AskedFor != "2 cartons" {
		t.Errorf("converted: %+v", l)
	}
	// Converted again (a later change): nothing moves.
	d.Lines[3].Quantity = 30
	if err := convertUnits(&d, items, known); err != nil || d.Lines[3].Quantity != 30 {
		t.Errorf("reconverted: %+v", d.Lines[3])
	}
}

// unitsTx keeps item_units in memory.
type unitsTx struct {
	pgx.Tx
	kept map[string]int64
}

func (u *unitsTx) Exec(_ context.Context, _ string, args ...any) (pgconn.CommandTag, error) {
	u.kept[args[1].(string)+"/"+args[2].(string)] = args[3].(int64)
	return pgconn.CommandTag{}, nil
}

// A unit's size is learnt only from staff's answer to how many it is: a
// later change of how many is the order's alone.
func TestLearnDraftUnitOnlyAnswer(t *testing.T) {
	ctx := context.Background()
	tx := &unitsTx{kept: map[string]int64{}}
	items := []storefront.Item{{ID: "i", Name: "Indomie", Unit: "piece", Available: true, PriceKobo: ptr(int64(30000))}}
	b := draftBody{Draft: read.Draft{Lines: []read.Line{{ItemID: "i", Name: "Indomie", SaidUnit: "cartons", SaidQuantity: 2,
		Ask: &read.Question{Kind: read.AskHowMany}}}}}
	// The answer: 80 for 2 cartons.
	if err := learnDraftUnit(ctx, tx, uuid.New(), b.Lines[0], 80, "Ada"); err != nil {
		t.Fatal(err)
	}
	if tx.kept["indomie/carton"] != 40 {
		t.Fatalf("learnt: %v", tx.kept)
	}
	if err := applyDraftChange(&b, draftChange{Op: "quantity", Line: 0, Quantity: 80}, items); err != nil {
		t.Fatal(err)
	}
	if l := b.Lines[0]; l.SaidUnit != "" || l.SaidQuantity != 0 || l.Ask != nil {
		t.Fatalf("settled: %+v", l)
	}
	// Staff cut it to 60: nothing is learnt.
	if err := learnDraftUnit(ctx, tx, uuid.New(), b.Lines[0], 60, "Ada"); err != nil || tx.kept["indomie/carton"] != 40 {
		t.Fatalf("relearnt: %v %v", tx.kept, err)
	}
	// A line converted on the way in is not learnt from either.
	l := read.Line{ItemID: "i", Name: "Indomie", Quantity: 80, AskedFor: "2 cartons"}
	if err := learnDraftUnit(ctx, tx, uuid.New(), l, 60, "Ada"); err != nil || tx.kept["indomie/carton"] != 40 {
		t.Fatalf("converted line learnt: %v", tx.kept)
	}
}

// Things said not to be sold leave the list once on the order again.
func TestKeepNotSold(t *testing.T) {
	items := []storefront.Item{{ID: "m", Name: "Malt", Available: true}}
	b := draftBody{NotSold: []string{"3 crates of malt", "2 zobo"}, Draft: read.Draft{Lines: []read.Line{{Said: "2 malt", ItemID: "m", Name: "Malt"}}}}
	b.keepNotSold(items)
	if strings.Join(b.NotSold, "|") != "2 zobo" {
		t.Errorf("not sold: %q", b.NotSold)
	}
}

// Words staff gave an item are used only when the catalogue's names fit
// none or several, and only while the item is on sale; never for words
// that are only a unit or everyday words.
func TestLearnedWords(t *testing.T) {
	items := []storefront.Item{{ID: "r", Name: "Rice", Available: true}, {ID: "b", Name: "Basmati rice", Available: true},
		{ID: "z", Name: "Zobo drink", Available: true}, {ID: "x", Name: "Old malt", Available: false}}
	d := read.Match(read.Said{Lines: []read.SaidLine{
		{Words: "2 basmati rice", Quantity: 2, Learned: "r"},
		{Words: "2 sobo", Quantity: 2, Learned: "z"},
		{Words: "2 malt", Quantity: 2, Learned: "x"},
	}}, items)
	if l := d.Lines[0]; l.ItemID != "b" {
		t.Errorf("the catalogue's own name first: %+v", l)
	}
	if l := d.Lines[1]; l.ItemID != "z" {
		t.Errorf("learnt: %+v", l)
	}
	if l := d.Lines[2]; l.ItemID != "" {
		t.Errorf("an item not on sale: %+v", l)
	}
	for w, want := range map[string]bool{"zobo": true, "my usual": true, "cartons": false, "the one": false, "zone yaba": false, "": false} {
		if learnable(w) != want {
			t.Errorf("learnable(%q) = %v", w, !want)
		}
	}
}

// A count corrected with its unit first, or after how many.
func TestAdjustSaid(t *testing.T) {
	for _, c := range []struct {
		args, name, unit, note string
		change                 int64
	}{
		{"2 cartons indomie spoilt", "indomie", "cartons", "spoilt", -2},
		{"-3 bags of rice missing", "rice", "bags", "missing", -3},
		{"4 indomie", "indomie", "", "", 4},
		{"indomie -2 cartons spoilt", "indomie", "cartons", "spoilt", -2},
		{"rice -2 spoilt", "rice", "", "spoilt", -2},
	} {
		a, unit, ok := adjustSaid(c.args)
		if !ok || a.Name != c.name || unit != c.unit || a.Note != c.note || a.Change != c.change {
			t.Errorf("%q: %+v %q %v", c.args, a, unit, ok)
		}
	}
}

// A sale's one line not in the catalogue carries its money: all of it
// alone ("3 bread 1000", not a whole price for one), the rest beside lines
// the catalogue prices.
func TestUnlistedMoney(t *testing.T) {
	lines := []stock.SaleLine{{ItemID: unlistedID("bread"), Item: "bread", Quantity: 3}}
	unlistedMoney(lines, 100000, 0)
	if lines[0].LineKobo != 100000 || lines[0].PriceKobo != 33333 {
		t.Errorf("alone: %+v", lines[0])
	}
	lines = []stock.SaleLine{{ItemID: "r", Item: "Rice", Quantity: 1, PriceKobo: 500000, LineKobo: 500000},
		{ItemID: unlistedID("malt"), Item: "malt", Quantity: 2}}
	unlistedMoney(lines, 800000, 500000)
	if lines[1].LineKobo != 300000 || lines[1].PriceKobo != 150000 {
		t.Errorf("beside: %+v", lines[1])
	}
	lines = []stock.SaleLine{{ItemID: unlistedID("a"), Item: "a", Quantity: 1}, {ItemID: unlistedID("b"), Item: "b", Quantity: 1}}
	unlistedMoney(lines, 800000, 0)
	if lines[0].LineKobo != 0 || lines[1].LineKobo != 0 {
		t.Errorf("several: %+v", lines)
	}
}
