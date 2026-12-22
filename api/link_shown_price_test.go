package api_test

import (
	"testing"

	linkconn "github.com/israel-duff/taskiem/connectors/link"
)

// noPrice sends a purchase order of the buyer's linked item that names
// no price: it asks for the supplier's price the buyer is shown.
func (x *sellersItemWorld) noPrice(t *testing.T, key string, quantity int) string {
	t.Helper()
	po := x.buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": x.sup,
		"lines": []any{map[string]any{"item_id": x.gen, "quantity": quantity}}}, "Idempotency-Key", key)["purchase"].(map[string]any)["id"].(string)
	return x.buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
}

// notBound fails when the buyer's order stands confirmed, or the
// seller's accepted, at anything but the total the buyer was shown.
func (x *sellersItemWorld) notBound(t *testing.T, what, ref string, shown float64) {
	t.Helper()
	o, p := x.order(t, ref), x.purchase(t, ref)
	if o["status"] == "accepted" && o["total_kobo"] != shown {
		t.Errorf("%s: the seller's order is accepted at %v, and the buyer was shown %v", what, o["total_kobo"], shown)
	}
	if p["status"] == "confirmed" && p["total_kobo"] != shown {
		t.Errorf("%s: the buyer's order is confirmed at %v, and it was shown %v", what, p["total_kobo"], shown)
	}
}

// An order that names no price asks for the price the buyer was shown
// when it sent it, kept on the buyer's own order. Accepted at that price
// it is accepted outright. At any other price (the list raised and the
// line priced again, a price for this link alone) the accept is put to
// the buyer as the seller's change, which the buyer takes or not.
func TestOrderWithNoPriceIsAcceptedOnlyAtThePriceTheBuyerWasShown(t *testing.T) {
	sayAgain := func(x *sellersItemWorld, ref string) map[string]any {
		out := x.seller.must(200, "PUT", "/v1/trade-orders/"+ref+"/lines/0/item", map[string]any{"item_id": x.water})
		return out["order"].(map[string]any)["lines"].([]any)[0].(map[string]any)
	}
	for name, reprice := range map[string]func(x *sellersItemWorld){
		"at the price shown": nil,
		"the list raised":    func(x *sellersItemWorld) { x.price(900000) },
		"a price for this link alone": func(x *sellersItemWorld) {
			x.seller.must(200, "PUT", "/v1/link-prices/"+x.sellerLink, map[string]any{"prices": map[string]any{x.water: 900000}})
		},
	} {
		t.Run(name, func(t *testing.T) {
			x := newSellersItemWorld(t, 1, true)
			x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
			drainLinked(t, x.w.world)
			ref := x.noPrice(t, "np", 3)
			if l := x.purchase(t, ref)["lines"].([]any)[0].(map[string]any); l["shown_kobo"] != float64(2000) || l["cost_kobo"] != float64(0) {
				t.Fatalf("the buyer's line as sent: shown %v, cost %v", l["shown_kobo"], l["cost_kobo"])
			}
			drainLinked(t, x.w.world)
			if l := x.order(t, ref)["lines"].([]any)[0].(map[string]any); l["price_kobo"] != float64(2000) || l["shown_kobo"] != float64(2000) {
				t.Fatalf("the line as it arrived: price %v, shown %v", l["price_kobo"], l["shown_kobo"])
			}
			if reprice == nil {
				x.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", map[string]any{})
				drainLinked(t, x.w.world)
				if o, p := x.order(t, ref), x.purchase(t, ref); o["status"] != "accepted" || p["status"] != "confirmed" || p["total_kobo"] != float64(6000) {
					t.Fatalf("accepted at the price shown: seller's %v, buyer's %v at %v", o["status"], p["status"], p["total_kobo"])
				}
				return
			}
			reprice(x)
			drainLinked(t, x.w.world)
			if l := sayAgain(x, ref); l["price_kobo"] != float64(900000) || l["shown_kobo"] != float64(2000) {
				t.Fatalf("the line priced again: price %v, shown %v", l["price_kobo"], l["shown_kobo"])
			}
			x.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", map[string]any{})
			drainLinked(t, x.w.world)
			x.notBound(t, "a person's accept", ref, 6000)
			if o, p := x.order(t, ref), x.purchase(t, ref); o["status"] != "changed" || p["status"] != "sent" || p["seller_status"] != "changed" {
				t.Fatalf("the accept is the seller's change: seller's %v, buyer's %v/%v", o["status"], p["status"], p["seller_status"])
			}
			// The buyer's own step takes the seller's price.
			if code, out := x.acceptChange(t, ref); code != 200 {
				t.Fatalf("the buyer takes the change: %d %v", code, out)
			}
			drainLinked(t, x.w.world)
			if o, p := x.order(t, ref), x.purchase(t, ref); o["status"] != "accepted" || p["status"] != "confirmed" || p["total_kobo"] != float64(2700000) {
				t.Fatalf("the change taken: seller's %v, buyer's %v at %v", o["status"], p["status"], p["total_kobo"])
			}
		})
	}
}

// The price shown is the buyer's, read from its own copy of the seller's
// prices as it sends the order. A list raised while the order is on its
// way prices the line at the new price when it arrives; no accept with
// no person at the seller (a run's, Taskiem's own) binds the buyer to it.
func TestListRaisedWhileAnOrderWithNoPriceIsOnItsWay(t *testing.T) {
	for name, alone := range map[string]bool{"a run accepts": false, "Taskiem accepts": true} {
		t.Run(name, func(t *testing.T) {
			x := newSellersItemWorld(t, 1, true)
			x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": alone})
			drainLinked(t, x.w.world)
			if !alone {
				if err := x.w.env.Registry.Register(linkconn.New(x.w.srv)); err != nil {
					t.Fatal(err)
				}
				publishFlow(t, x.seller, acceptsLinkedOrders)
			}
			ref := x.noPrice(t, "np", 3)
			x.price(900000)
			settleRuns(t, x.w)
			o := x.order(t, ref)
			if l := o["lines"].([]any)[0].(map[string]any); l["price_kobo"] != float64(900000) || l["shown_kobo"] != float64(2000) {
				t.Fatalf("the line as it arrived: price %v, shown %v", l["price_kobo"], l["shown_kobo"])
			}
			x.notBound(t, name, ref, 6000)
			if p := x.purchase(t, ref); o["status"] != "changed" || p["status"] != "sent" {
				t.Fatalf("the seller's price is put to the buyer: seller's %v, buyer's %v/%v", o["status"], p["status"], p["seller_status"])
			}
		})
	}
}

// A line written by hand, for an item of the buyer's own that it has not
// said is one of the seller's, is shown the price of the seller's one
// item of that name, as the seller's side matches it by name. A line
// whose name is no item of the seller's is shown none: whatever price
// the seller gives it is the seller's change.
func TestLineByHandIsShownThePriceOfTheSellersItemOfItsName(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	drainLinked(t, x.w.world)
	byHand := func(key, name string) string {
		item := x.buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": name, "quantity": 0, "unit": "sachet"},
			"Idempotency-Key", "own-"+key)["item"].(map[string]any)["id"].(string)
		po := x.buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": x.sup,
			"lines": []any{map[string]any{"item_id": item, "quantity": 3}}}, "Idempotency-Key", key)["purchase"].(map[string]any)["id"].(string)
		return x.buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	}
	named := byHand("named", "sachet  WATER")
	if l := x.purchase(t, named)["lines"].([]any)[0].(map[string]any); l["shown_kobo"] != float64(2000) {
		t.Fatalf("a line with the name of the seller's item is shown %v", l["shown_kobo"])
	}
	drainLinked(t, x.w.world)
	x.seller.must(200, "POST", "/v1/trade-orders/"+named+"/accept", map[string]any{})
	drainLinked(t, x.w.world)
	if o, p := x.order(t, named), x.purchase(t, named); o["status"] != "accepted" || p["status"] != "confirmed" || p["total_kobo"] != float64(6000) {
		t.Errorf("accepted at the price shown: seller's %v, buyer's %v at %v", o["status"], p["status"], p["total_kobo"])
	}

	other := byHand("other", "Cement 50kg")
	if l := x.purchase(t, other)["lines"].([]any)[0].(map[string]any); l["shown_kobo"] != nil {
		t.Fatalf("a line that is no item of the seller's is shown %v", l["shown_kobo"])
	}
	drainLinked(t, x.w.world)
	// The seller says it is its water: priced by the list, at a price the
	// buyer was not shown for this line.
	x.seller.must(200, "PUT", "/v1/trade-orders/"+other+"/lines/0/item", map[string]any{"item_id": x.water})
	x.seller.must(200, "POST", "/v1/trade-orders/"+other+"/accept", map[string]any{})
	drainLinked(t, x.w.world)
	if o, p := x.order(t, other), x.purchase(t, other); o["status"] != "changed" || p["status"] != "sent" {
		t.Errorf("a price for a line shown none: seller's %v, buyer's %v", o["status"], p["status"])
	}
}
