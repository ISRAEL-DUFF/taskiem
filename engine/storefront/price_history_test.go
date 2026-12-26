package storefront_test

import (
	"testing"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// What a line is charged when the buyer was shown a price (docs/spec/
// storefronts.md, "Prices at once"): the price now when nothing was shown
// or it is the same; a lower price now always; the price shown when it was
// the item's in the last two hours, else the price now, said changed; a
// seen price of 0 or less is none shown.
func TestSeenPrice(t *testing.T) {
	k := func(n int64) *int64 { return &n }
	for _, c := range []struct {
		seen    *int64
		now     int64
		was     bool
		charge  int64
		changed bool
	}{
		{nil, 500, false, 500, false},
		{k(500), 500, false, 500, false},
		{k(450), 500, true, 450, false},
		{k(450), 500, false, 500, true},
		{k(600), 500, true, 500, true},
		{k(600), 500, false, 500, true},
		// Nothing shown, as a client that sends 0 or less for no price.
		{k(0), 500, false, 500, false},
		{k(-1), 500, true, 500, false},
	} {
		charge, changed := storefront.SeenPrice(c.seen, c.now, c.was)
		if charge != c.charge || changed != c.changed {
			t.Errorf("SeenPrice(%v, %d, %v) = %d, %v; want %d, %v", c.seen, c.now, c.was, charge, changed, c.charge, c.changed)
		}
	}
}

// Each item's price, and each size's: its own, else its product's.
func TestItemPrices(t *testing.T) {
	k := func(n int64) *int64 { return &n }
	got := storefront.ItemPrices([]storefront.Item{
		{ID: "jollof", PriceKobo: k(500000)},
		{ID: "shirt", PriceKobo: k(700000), Sizes: []storefront.Size{{ID: "m"}, {ID: "l", PriceKobo: k(750000)}}},
		{ID: "unpriced"},
	})
	want := map[string]int64{"jollof": 500000, "shirt": 700000, "m": 700000, "l": 750000}
	if len(got) != len(want) {
		t.Fatalf("prices: %v", got)
	}
	for id, p := range want {
		if got[id] != p {
			t.Errorf("%s: %d, want %d", id, got[id], p)
		}
	}
}
