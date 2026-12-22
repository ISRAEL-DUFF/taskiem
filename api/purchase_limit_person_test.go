package api_test

import (
	"strings"
	"testing"
)

// Above the purchase limit an order is sent by a second person, signed
// in themselves. An API key is its owner's: the owner's key does not
// send the owner's draft, the owner does not send their key's draft, and
// no key gives the second approval, not even another person's. That
// other person, signed in, does.
func TestPurchaseLimitIsNotPassedByOnePersonWithTheirKey(t *testing.T) {
	for _, way := range []string{"drafted in the app, sent by the key", "drafted by the key, sent in the app"} {
		t.Run(way, func(t *testing.T) {
			x := newSellersItemWorld(t, 1, true)
			x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
			x.price(900000)
			drainLinked(t, x.w.world)
			x.buyer.must(200, "PUT", "/v1/stock/settings", map[string]any{"purchase_limit_kobo": 100000}, "Idempotency-Key", "limit")
			key := keyFor(t, x.buyer, "", "table.read", "table.edit", "storefront.manage")
			drafter, sender := x.buyer, key
			if strings.HasPrefix(way, "drafted by the key") {
				drafter, sender = key, x.buyer
			}
			po := drafter.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": x.sup,
				"lines": []any{map[string]any{"item_id": x.gen, "quantity": 3}}}, "Idempotency-Key", "k1")["purchase"].(map[string]any)["id"].(string)
			for name, c := range map[string]*client{"the drafter": drafter, "the same person the other way": sender} {
				if code, out := c.do("POST", "/v1/stock/purchases/"+po+"/send", nil); code != 409 {
					t.Fatalf("%s sent an order of ₦27,000 above the limit of ₦1,000 alone: %d %v", name, code, out)
				}
			}
			other := x.secondOwner(t)
			otherKey := keyFor(t, other, "", "table.read", "table.edit", "storefront.manage")
			if code, out := otherKey.do("POST", "/v1/stock/purchases/"+po+"/send", nil); code != 409 || !strings.Contains(toJSON(out), "a person") {
				t.Fatalf("a key gave the second approval: %d %v", code, out)
			}
			if got := other.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["status"]; got != "sent" {
				t.Fatalf("a second person, signed in, sends it: %v", got)
			}
		})
	}
}
