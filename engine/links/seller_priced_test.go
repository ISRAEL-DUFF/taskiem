package links

import "testing"

// Whose price a line carries decides whether an order may be accepted by
// itself: the seller's list, catalogue or own price may; the buyer's
// proposal and the buyer's offer may not.
func TestSellerPriced(t *testing.T) {
	for _, c := range []struct {
		name  string
		lines []OrderLine
		want  bool
	}{
		{"the list", []OrderLine{{PriceKobo: 4100000, PricedBy: PricedByList}}, true},
		{"the catalogue and the seller", []OrderLine{{PriceKobo: 100, PricedBy: PricedByCatalogue}, {PriceKobo: 200, PricedBy: PricedBySeller}}, true},
		{"the buyer's proposal", []OrderLine{{PriceKobo: 100, ProposedKobo: 100}}, false},
		{"no price", []OrderLine{{PricedBy: PricedByList}}, false},
		{"the buyer's offer", []OrderLine{{PriceKobo: 100, ProposedKobo: 100, PricedBy: PricedByOffer, ListKobo: 4100000}}, false},
		{"an offer among the seller's prices", []OrderLine{{PriceKobo: 4100000, PricedBy: PricedByList}, {PriceKobo: 1, PricedBy: PricedByOffer}}, false},
	} {
		if got := SellerPriced(c.lines); got != c.want {
			t.Errorf("%s: SellerPriced = %v, want %v", c.name, got, c.want)
		}
	}
}
