package api_test

import (
	"strings"
	"testing"
)

// A price is shown for an item. The buyer orders the seller's Sachet
// water with no price, shown ₦20; the seller says the line is another
// item of its own that also costs ₦20, and accepts. The buyer is not
// bound to the other item: the accept is put to it as the seller's
// change, which names the item, and it is accepted when the buyer takes
// it.
func TestAcceptAsAnotherItemAtTheSamePriceIsTheSellersChange(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	other := x.seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Empty sachet", "quantity": 100000, "unit": "piece", "price_kobo": 100},
		"Idempotency-Key", "es")["item"].(map[string]any)["id"].(string)
	x.seller.must(200, "PUT", "/v1/price-lists/"+x.list+"/items", map[string]any{"items": []any{
		map[string]any{"item_id": x.water, "price_kobo": 2000, "min_quantity": 1, "available": true},
		map[string]any{"item_id": other, "price_kobo": 2000, "min_quantity": 1, "available": true}}})
	drainLinked(t, x.w.world)
	ref := x.noPrice(t, "np", 3)
	drainLinked(t, x.w.world)
	if l := x.order(t, ref)["lines"].([]any)[0].(map[string]any); l["asked_item_id"] != x.water || l["asked_unit"] != "sachet" {
		t.Fatalf("the order arrives saying the item and unit it asks for: %v", l)
	}
	x.seller.must(200, "PUT", "/v1/trade-orders/"+ref+"/lines/0/item", map[string]any{"item_id": other})
	x.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", map[string]any{})
	drainLinked(t, x.w.world)
	o, p := x.order(t, ref), x.purchase(t, ref)
	if o["status"] != "changed" || p["status"] != "sent" {
		t.Fatalf("accepted as another item with no change put to the buyer: the seller's %v, the buyer's %v", o["status"], p["status"])
	}
	c := p["change"].([]any)[0].(map[string]any)
	if c["seller_item"] != "Empty sachet" || c["seller_unit"] != "piece" || !strings.Contains(p["counter"].(string), "Empty sachet") {
		t.Fatalf("the change does not say the item it would be: %v; %v", c, p["counter"])
	}
	if code, out := x.acceptChange(t, ref); code != 200 {
		t.Fatalf("the buyer takes the change: %d %v", code, out)
	}
	drainLinked(t, x.w.world)
	o, p = x.order(t, ref), x.purchase(t, ref)
	bl := p["lines"].([]any)[0].(map[string]any)
	if o["status"] != "accepted" || p["status"] != "confirmed" || bl["seller_item_id"] != other || bl["treatment"] != "record" || bl["unconfirmed"] != true {
		t.Fatalf("taken: the seller's %v, the buyer's %v, its line %v", o["status"], p["status"], bl)
	}
}

// The same item at the price shown is accepted outright, as before.
func TestAcceptAsTheItemAskedAtThePriceShownStands(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	drainLinked(t, x.w.world)
	ref := x.noPrice(t, "np", 3)
	drainLinked(t, x.w.world)
	x.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", map[string]any{})
	drainLinked(t, x.w.world)
	if o, p := x.order(t, ref), x.purchase(t, ref); o["status"] != "accepted" || p["status"] != "confirmed" || p["total_kobo"] != float64(6000) {
		t.Fatalf("the seller's %v, the buyer's %v at %v", o["status"], p["status"], p["total_kobo"])
	}
}

// A line written by hand is shown the price of the seller's item of its
// name only in that item's unit: "3 cartons" of an item the seller sells
// by the sachet is shown no price, so the seller's price for it is put
// to the buyer as a change; "3 sachets" is shown the sachet's price.
func TestLineByHandInAnotherUnitIsShownNoPrice(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	drainLinked(t, x.w.world)
	byHand := func(key, unit string) map[string]any {
		po := x.buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": x.sup,
			"lines": []any{map[string]any{"item": "Sachet water", "unit": unit, "quantity": 3, "treatment": "record"}}}, "Idempotency-Key", key)["purchase"].(map[string]any)
		return po["lines"].([]any)[0].(map[string]any)
	}
	if l := byHand("cartons", "carton"); l["shown_kobo"] != nil {
		t.Fatalf("3 cartons of an item sold by the sachet are shown the sachet's price: %v", l)
	}
	if l := byHand("sachets", "sachets"); l["shown_kobo"] != float64(2000) || l["shown_item_id"] != x.water || l["shown_unit"] != "sachet" {
		t.Fatalf("3 sachets are shown the sachet's price, for that item: %v", l)
	}
}
