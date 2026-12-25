package stock_test

import (
	"testing"

	"github.com/israel-duff/taskiem/engine/stock"
)

func TestParseSale(t *testing.T) {
	type item struct {
		q          int64
		unit, name string
	}
	for _, c := range []struct {
		in     string
		items  []item
		amount int64 // kobo; -1 none
		how    string
	}{
		{"3 bags of rice this morning for 135,000 cash", []item{{3, "bag", "rice"}}, 13500000, "cash"},
		{"2 cartons indomie in the afternoon 18,000", []item{{2, "carton", "indomie"}}, 1800000, ""},
		{"3 bags of rice 45,000 cash", []item{{3, "bag", "rice"}}, 4500000, "cash"},
		{"2 cartons indomie, 1 bag rice 60,000 transfer", []item{{2, "carton", "indomie"}, {1, "bag", "rice"}}, 6000000, "transfer"},
		{"indomie 500", []item{{1, "", "indomie"}}, 50000, ""},
		{"2 indomie and 3 bread for 2k on pos", []item{{2, "", "indomie"}, {3, "", "bread"}}, 200000, "pos"},
		{"5 sachets of pure water", []item{{5, "sachet", "pure water"}}, -1, ""},
		{"2x malt 1200 by transfer", []item{{2, "", "malt"}}, 120000, "transfer"},
		{"1 crate eggs N4500 owo", []item{{1, "crate", "eggs"}}, 450000, "cash"},
	} {
		got, ok := stock.ParseSale(c.in)
		if !ok || len(got.Items) != len(c.items) || got.PaidHow != c.how {
			t.Errorf("%q: %+v %v", c.in, got, ok)
			continue
		}
		for i, it := range c.items {
			if g := got.Items[i]; g.Quantity != it.q || g.Unit != it.unit || g.Name != it.name {
				t.Errorf("%q item %d: %+v", c.in, i, g)
			}
		}
		if (c.amount < 0) != (got.AmountKobo == nil) || got.AmountKobo != nil && *got.AmountKobo != c.amount {
			t.Errorf("%q: amount %v", c.in, got.AmountKobo)
		}
	}
	for _, in := range []string{"", "cash", "45,000 cash"} {
		if got, ok := stock.ParseSale(in); ok {
			t.Errorf("%q read as %+v", in, got)
		}
	}
}

// "Each" is the price of one (VT1): the sale is how many times it, and a
// comma before how it was paid is not the price's.
func TestParseSaleEach(t *testing.T) {
	for in, want := range map[string]int64{
		"2 bags of rice at 45k each, transfer":            9000000,
		"6 bags of rice for 45,000 each cash":             27000000,
		"2 bags of rice for 90,000, transfer":             9000000,
		"2 rice at 45k each and 3 beans at 40k each cash": 21000000,
		"2 rice at 45k each and 3 beans for 40k cash":     13000000,
	} {
		got, ok := stock.ParseSale(in)
		if !ok || got.AmountKobo == nil || *got.AmountKobo != want || got.PaidHow == "" {
			t.Errorf("%q: %+v %v", in, got, ok)
			continue
		}
		for _, it := range got.Items {
			if it.Name != "rice" && it.Name != "beans" {
				t.Errorf("%q: named %q", in, it.Name)
			}
		}
	}
	if got, ok := stock.ParseSale("2 rice and 3 beans at 40k each cash"); ok {
		t.Errorf("whose price it is was guessed: %+v", got)
	}
}
