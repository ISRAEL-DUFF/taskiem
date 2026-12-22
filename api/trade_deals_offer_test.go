package api_test

import (
	"testing"
)

// An offer is the buyer's own price. A seller who accepts a link's orders
// by itself still agrees an offer in person: the offer waits as received,
// however low, while an order at the seller's prices is accepted as
// before.
func TestOfferIsNotAcceptedByItself(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	seller, buyer, _, _ := linkedPair(t, w.waWorld)
	for _, c := range []*client{seller, buyer} {
		c.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
		c.must(200, "POST", "/v1/stock/setup", nil)
	}
	sRice := seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice, 25kg bag", "quantity": 400, "unit": "bag", "price_kobo": 4100000},
		"Idempotency-Key", "sr")["item"].(map[string]any)["id"].(string)
	sellerLink := seller.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	list := seller.must(201, "POST", "/v1/price-lists", map[string]any{"name": "Trade"})["list"].(map[string]any)["id"].(string)
	seller.must(200, "PUT", "/v1/price-lists/"+list+"/items", map[string]any{"items": []any{map[string]any{"item_id": sRice, "price_kobo": 4100000}}})
	seller.must(200, "PUT", "/v1/price-lists/"+list+"/links", map[string]any{"links": []string{sellerLink}})
	seller.must(200, "PUT", "/v1/links/"+sellerLink+"/trade", map[string]any{"auto_accept": true})
	rice := buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice 25kg", "quantity": 2, "unit": "bag"}, "Idempotency-Key", "br")["item"].(map[string]any)["id"].(string)
	link := buyer.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	sup := buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Bayo Rice Mills", "phone": "0803 123 4777"})["supplier"].(map[string]any)["id"].(string)
	buyer.must(200, "PUT", "/v1/stock/suppliers/"+sup+"/link", map[string]any{"link_id": link})

	send := func(key string, body map[string]any) (string, string) {
		t.Helper()
		po := buyer.must(201, "POST", "/v1/supplier-prices/"+link+"/order", body, "Idempotency-Key", key)["purchase"].(map[string]any)["id"].(string)
		ref := buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
		drainLinked(t, w.world)
		return po, ref
	}
	order := func(ref string) map[string]any {
		t.Helper()
		for _, x := range seller.must(200, "GET", "/v1/trade-orders", nil)["orders"].([]any) {
			if o := x.(map[string]any); o["order_reference"] == ref || o["reference"] == ref {
				return seller.must(200, "GET", "/v1/trade-orders/"+o["id"].(string), nil)["order"].(map[string]any)
			}
		}
		t.Fatalf("no order %s", ref)
		return nil
	}
	lines := []any{map[string]any{"seller_item_id": sRice, "quantity": 20, "item_id": rice}}

	// At the seller's prices: accepted by itself, as before.
	_, ref := send("plain", map[string]any{"lines": lines})
	if o := order(ref); o["status"] != "accepted" || o["lines"].([]any)[0].(map[string]any)["price_kobo"] != float64(4100000) {
		t.Fatalf("an order at the seller's prices: %v", o)
	}

	// The buyer offers ₦20 for 20 bags listed at ₦820,000.
	po, ref := send("low", map[string]any{"lines": lines, "offer": true, "total_kobo": 2000})
	o := order(ref)
	if l := o["lines"].([]any)[0].(map[string]any); l["priced_by"] != "offer" || l["price_kobo"] != float64(100) {
		t.Fatalf("the offer at the seller: %v", o)
	}
	if o["status"] != "received" {
		t.Fatalf("an offer of ₦20 for ₦820,000 of rice was %v by itself; it waits for the seller", o["status"])
	}
	if p := buyer.must(200, "GET", "/v1/stock/purchases/"+po, nil)["purchase"].(map[string]any); p["seller_status"] != "received" {
		t.Fatalf("the buyer's order after its offer: %v", p["seller_status"])
	}
	// The seller still agrees it in person.
	seller.must(200, "POST", "/v1/trade-orders/"+o["id"].(string)+"/accept", nil)
	if o := order(ref); o["status"] != "accepted" {
		t.Fatalf("the offer the seller accepted: %v", o["status"])
	}
}
