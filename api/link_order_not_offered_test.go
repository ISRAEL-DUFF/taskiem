package api_test

import (
	"context"
	"testing"
)

// offeredWorld is a linked seller and buyer where the seller keeps
// "Sachet water" and "Reserve stock", both at ₦20 in its catalogue, and
// accepts the link's orders by itself. With a list, the water alone is
// on the price list shared with the buyer. The buyer keeps a
// "Generator 5kVA" of its own, linked to no item of the seller's yet.
func offeredWorld(t *testing.T, withList bool) (x *sellersItemWorld, reserve string) {
	t.Helper()
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	x = &sellersItemWorld{w: w, minQuantity: 1, available: true, sellerItemQuantityAtTheOutset: 100000}
	x.seller, x.buyer, _, _ = linkedPair(t, w.waWorld)
	for _, c := range []*client{x.seller, x.buyer} {
		c.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
		c.must(200, "POST", "/v1/stock/setup", nil)
	}
	x.water = x.seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Sachet water", "quantity": 100000, "unit": "sachet", "price_kobo": 2000},
		"Idempotency-Key", "sw")["item"].(map[string]any)["id"].(string)
	reserve = x.seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Reserve stock", "quantity": 50, "unit": "crate", "price_kobo": 2000},
		"Idempotency-Key", "rs")["item"].(map[string]any)["id"].(string)
	x.sellerLink = x.seller.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	if withList {
		x.list = x.seller.must(201, "POST", "/v1/price-lists", map[string]any{"name": "Trade"})["list"].(map[string]any)["id"].(string)
		x.price(2000)
		x.seller.must(200, "PUT", "/v1/price-lists/"+x.list+"/links", map[string]any{"links": []string{x.sellerLink}})
	}
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": true})
	x.gen = x.buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Generator 5kVA", "quantity": 0, "unit": "truckload"},
		"Idempotency-Key", "bg")["item"].(map[string]any)["id"].(string)
	x.link = x.buyer.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	x.sup = x.buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Bayo Rice Mills", "phone": "0803 123 4777"})["supplier"].(map[string]any)["id"].(string)
	x.buyer.must(200, "PUT", "/v1/stock/suppliers/"+x.sup+"/link", map[string]any{"link_id": x.link})
	drainLinked(t, w.world)
	return x, reserve
}

// buyersChange is the seller's answering change to an order, as the buyer
// reads it on its purchase order (nil when there is none).
func (x *sellersItemWorld) buyersChange(t *testing.T, ref string) []any {
	t.Helper()
	for _, p := range x.buyer.must(200, "GET", "/v1/stock/purchases", nil)["purchases"].([]any) {
		if m := p.(map[string]any); m["reference"] == ref {
			ch, _ := m["change"].([]any)
			return ch
		}
	}
	t.Fatalf("no purchase order %s", ref)
	return nil
}

// With no price list shared, an order is priced at the seller's
// catalogue, which is what its storefront shows. An item the seller has
// taken off sale is not offered there: the catalogue does not price it,
// and the order waits for a person. An item on sale is priced and
// accepted as before.
func TestLinkedOrderOfAnItemOffSaleIsNotPricedByTheCatalogue(t *testing.T) {
	for name, onSale := range map[string]bool{"off sale": false, "on sale": true} {
		t.Run(name, func(t *testing.T) {
			x, _ := offeredWorld(t, false)
			x.buyer.must(200, "PUT", "/v1/item-links/"+x.link, map[string]any{"seller_item_id": x.water, "seller_item": "Sachet water", "item_id": x.gen})
			if !onSale {
				x.seller.must(200, "PATCH", "/v1/stock/items/"+x.water, map[string]any{"available": false})
			}
			ref := x.byHand(t, "hand", 3)
			drainLinked(t, x.w.world)
			o := x.order(t, ref)
			l := o["lines"].([]any)[0].(map[string]any)
			if onSale {
				if o["status"] != "accepted" || l["priced_by"] != "catalogue" || l["price_kobo"] != float64(2000) {
					t.Errorf("an item on sale, no list shared: status %v, line %v", o["status"], l)
				}
				return
			}
			if o["status"] != "received" || l["priced_by"] != nil {
				t.Errorf("an item off sale: status %v, priced by %v at %v", o["status"], l["priced_by"], l["price_kobo"])
			}
			if ch := x.buyersChange(t, ref); ch != nil {
				t.Errorf("the buyer was answered with a change: %v", ch)
			}
		})
	}
}

// With a price list shared, the list is what the seller offers this
// buyer. An item that left the list after the buyer linked it is priced
// by no one: not by the catalogue either. The order waits for a person,
// and the buyer is told no price for it.
func TestLinkedOrderOfAnItemThatLeftTheSharedListWaitsForAPerson(t *testing.T) {
	x, reserve := offeredWorld(t, true)
	x.seller.must(200, "PUT", "/v1/price-lists/"+x.list+"/items", map[string]any{"items": []any{
		map[string]any{"item_id": x.water, "price_kobo": 2000, "min_quantity": 1, "available": true},
		map[string]any{"item_id": reserve, "price_kobo": 2000, "min_quantity": 1, "available": true}}})
	drainLinked(t, x.w.world)
	x.buyer.must(200, "PUT", "/v1/item-links/"+x.link, map[string]any{"seller_item_id": reserve, "item_id": x.gen})
	x.price(2000)
	drainLinked(t, x.w.world)
	ref := x.byHand(t, "hand", 3)
	drainLinked(t, x.w.world)
	o := x.order(t, ref)
	l := o["lines"].([]any)[0].(map[string]any)
	if o["status"] != "received" || l["priced_by"] != nil {
		t.Errorf("an item no longer on the shared list: status %v, priced by %v at %v", o["status"], l["priced_by"], l["price_kobo"])
	}
	if ch := x.buyersChange(t, ref); ch != nil {
		t.Errorf("the buyer was answered with a change: %v", ch)
	}
}

// A buyer links its own item to one on the list its supplier shares. An
// id that is not on that list is refused, whatever name is sent with it,
// and the answer is the same whether or not the seller keeps such an
// item.
func TestItemLinkRefusesASellerItemNotOnTheSharedList(t *testing.T) {
	x, reserve := offeredWorld(t, true)
	st, kept := x.buyer.do("PUT", "/v1/item-links/"+x.link, map[string]any{"seller_item_id": reserve, "seller_item": "Anything", "item_id": x.gen})
	if st == 200 {
		t.Fatalf("an item not on the shared list was linked: %v", kept)
	}
	st2, none := x.buyer.do("PUT", "/v1/item-links/"+x.link, map[string]any{"seller_item_id": "987654", "seller_item": "Anything", "item_id": x.gen})
	if st2 != st || toJSON(none) != toJSON(kept) {
		t.Errorf("an item the seller keeps: %d %v; one it does not: %d %v", st, kept, st2, none)
	}
	// One on the list is linked as before.
	x.buyer.must(200, "PUT", "/v1/item-links/"+x.link, map[string]any{"seller_item_id": x.water, "item_id": x.gen})
}

// An order that waited over the buyer's credit limit, priced from the
// shared list, is accepted by itself only while the list still prices
// it. Once the list is no longer shared, the catalogue's price for the
// item, though the same number, is not the price the order was written
// at: it waits for a person.
func TestLinkedOrderHeldOverCreditWaitsOnceTheListIsNoLongerShared(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": true, "credit_limit_kobo": 100})
	ref := x.byHand(t, "hand", 3)
	drainLinked(t, x.w.world)
	if o := x.order(t, ref); o["status"] != "received" || o["over_limit_at"] == nil {
		t.Fatalf("setup: over the limit, the order waits: %v", o)
	}
	x.seller.must(200, "PUT", "/v1/price-lists/"+x.list+"/links", map[string]any{"links": []string{}})
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": true, "credit_limit_kobo": 100000000})
	if _, err := x.w.env.DB.Admin.Exec(context.Background(), `UPDATE link_orders_due SET due_at = now() WHERE kind = 'credit'`); err != nil {
		t.Fatal(err)
	}
	drainLinked(t, x.w.world)
	if o := x.order(t, ref); o["status"] != "received" {
		t.Errorf("status %v, line %v: accepted with no person at the catalogue's price", o["status"], o["lines"].([]any)[0])
	}
}
