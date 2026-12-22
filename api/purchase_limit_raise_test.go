package api_test

import (
	"testing"
)

// Raising the purchase limit, or taking it away, is an owner's; anyone
// who may change the stock settings lowers it. And a raise does not
// cover an order the person who raised it drafted before: the owner who
// drafts above the limit, lifts the limit and sends is still refused, a
// second person sends that order, and an order drafted after the raise
// is weighed at the new limit.
func TestRaisingThePurchaseLimitIsTheOwnersAndNotForTheirOwnDraft(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	x.price(900000)
	drainLinked(t, x.w.world)
	x.buyer.must(200, "PUT", "/v1/stock/settings", map[string]any{"purchase_limit_kobo": 100000})
	bisi := x.secondOwner(t)
	draft := func(c *client, key string) string {
		return c.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": x.sup,
			"lines": []any{map[string]any{"item_id": x.gen, "quantity": 3}}}, "Idempotency-Key", key)["purchase"].(map[string]any)["id"].(string)
	}
	send := func(c *client, po string) int {
		code, _ := c.do("POST", "/v1/stock/purchases/"+po+"/send", nil)
		return code
	}

	// An admin who is no owner drafts ₦27,000, and may not lift the limit.
	hers := draft(bisi, "b1")
	if code := send(bisi, hers); code != 409 {
		t.Fatalf("the drafter sends above the limit alone: %d", code)
	}
	for name, body := range map[string]any{"raises it": map[string]any{"purchase_limit_kobo": 10000000000}, "takes it away": map[string]any{"purchase_limit_kobo": nil}} {
		if code, out := bisi.do("PUT", "/v1/stock/settings", body); code != 403 {
			t.Fatalf("an admin who is no owner %s: %d %v", name, code, out)
		}
	}
	ownerKey := keyFor(t, x.buyer, "", "table.read", "table.edit", "storefront.manage")
	if code, out := ownerKey.do("PUT", "/v1/stock/settings", map[string]any{"purchase_limit_kobo": 10000000000}); code != 403 {
		t.Fatalf("an owner's API key raises the limit: %d %v", code, out)
	}
	if code := send(bisi, hers); code != 409 {
		t.Fatalf("the drafter sends above the limit alone after trying to lift it: %d", code)
	}
	// Lowering it, and the other setting, stay hers.
	bisi.must(200, "PUT", "/v1/stock/settings", map[string]any{"purchase_limit_kobo": 90000, "count_limit_kobo": 100000})

	// The owner drafts above the limit, lifts it, and is still refused
	// for that draft; a second person sends it.
	own := draft(x.buyer, "o1")
	if code := send(x.buyer, own); code != 409 {
		t.Fatalf("the owner sends their own draft above the limit: %d", code)
	}
	x.buyer.must(200, "PUT", "/v1/stock/settings", map[string]any{"purchase_limit_kobo": 10000000000})
	if code := send(x.buyer, own); code != 409 {
		t.Fatalf("the owner lifted the limit and sent the order they drafted before: %d", code)
	}
	if code := send(bisi, own); code != 200 {
		t.Fatalf("a second person sends the owner's draft: %d", code)
	}
	// An order drafted after the raise, and another person's draft, are
	// weighed at the limit as it now is.
	if code := send(x.buyer, draft(x.buyer, "o2")); code != 200 {
		t.Fatalf("an order the owner drafted after raising the limit: %d", code)
	}
	if code := send(bisi, hers); code != 200 {
		t.Fatalf("another person's draft, within the raised limit: %d", code)
	}
	x.buyer.must(200, "PUT", "/v1/stock/settings", map[string]any{"purchase_limit_kobo": 100000})
}
