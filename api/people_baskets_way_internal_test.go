package api

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// A basket at a business with one way of having it takes that way with
// nothing chosen: no "Choose pick-up or delivery" problem, and the fee of
// a delivery-only shop with no areas is none.
func TestBasketOnlyWay(t *testing.T) {
	view := func(shop theirShop, fulfilment *string) basketOut {
		d := basketData{b: basketRow{ID: uuid.New(), State: "open", Holder: uuid.New(), Fulfilment: fulfilment}, shop: &shop, names: map[uuid.UUID]string{}}
		return d.view(d.b.Holder)
	}
	chose := func(problems []string) bool {
		return slices.Contains(problems, "Choose pick-up or delivery, as they offer it.")
	}
	pickup := view(theirShop{Open: true, Pickup: true}, nil)
	if pickup.Fulfilment != "pickup" || chose(pickup.Problems) {
		t.Fatalf("pickup only: %q %v", pickup.Fulfilment, pickup.Problems)
	}
	delivery := view(theirShop{Open: true, Delivery: true}, nil)
	if delivery.Fulfilment != "delivery" || chose(delivery.Problems) {
		t.Fatalf("delivery only: %q %v", delivery.Fulfilment, delivery.Problems)
	}
	zones := view(theirShop{Open: true, Delivery: true, Zones: []storefront.Zone{{Name: "Lekki", FeeKobo: 150000}}}, nil)
	if zones.Fulfilment != "delivery" || !slices.Contains(zones.Problems, "Choose one of the areas they deliver to.") {
		t.Fatalf("delivery only, with areas: %q %v", zones.Fulfilment, zones.Problems)
	}
	both := view(theirShop{Open: true, Pickup: true, Delivery: true}, nil)
	if both.Fulfilment != "" || !chose(both.Problems) {
		t.Fatalf("both: %q %v", both.Fulfilment, both.Problems)
	}
}
