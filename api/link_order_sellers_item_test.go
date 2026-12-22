package api_test

import (
	"context"
	"strings"
	"testing"
)

// sellersItemWorld is a linked seller and buyer where the buyer keeps the
// seller's "Sachet water" as its own "Generator 5kVA", counted in
// truckloads, and the seller accepts the link's orders by itself. The
// seller's price list has the water at ₦20.
type sellersItemWorld struct {
	w                             *waTablesWorld
	seller, buyer                 *client
	water, gen, sup, list         string
	link, sellerLink              string
	minQuantity                   int
	available                     bool
	sellerItemQuantityAtTheOutset float64
}

func newSellersItemWorld(t *testing.T, minQuantity int, available bool) *sellersItemWorld {
	t.Helper()
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	x := &sellersItemWorld{w: w, minQuantity: minQuantity, available: available, sellerItemQuantityAtTheOutset: 100000}
	x.seller, x.buyer, _, _ = linkedPair(t, w.waWorld)
	for _, c := range []*client{x.seller, x.buyer} {
		c.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
		c.must(200, "POST", "/v1/stock/setup", nil)
	}
	x.water = x.seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Sachet water", "quantity": 100000, "unit": "sachet", "price_kobo": 2000},
		"Idempotency-Key", "sw")["item"].(map[string]any)["id"].(string)
	x.sellerLink = x.seller.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	x.list = x.seller.must(201, "POST", "/v1/price-lists", map[string]any{"name": "Trade"})["list"].(map[string]any)["id"].(string)
	x.price(2000)
	x.seller.must(200, "PUT", "/v1/price-lists/"+x.list+"/links", map[string]any{"links": []string{x.sellerLink}})
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": true})

	x.gen = x.buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Generator 5kVA", "quantity": 0, "unit": "truckload"},
		"Idempotency-Key", "bg")["item"].(map[string]any)["id"].(string)
	x.link = x.buyer.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	x.sup = x.buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Bayo Rice Mills", "phone": "0803 123 4777"})["supplier"].(map[string]any)["id"].(string)
	x.buyer.must(200, "PUT", "/v1/stock/suppliers/"+x.sup+"/link", map[string]any{"link_id": x.link})
	x.buyer.must(200, "PUT", "/v1/item-links/"+x.link, map[string]any{"seller_item_id": x.water, "item_id": x.gen})
	return x
}

// price puts the water on the seller's list at a price.
func (x *sellersItemWorld) price(kobo int) {
	x.seller.must(200, "PUT", "/v1/price-lists/"+x.list+"/items", map[string]any{"items": []any{
		map[string]any{"item_id": x.water, "price_kobo": kobo, "min_quantity": x.minQuantity, "available": x.available}}})
}

// byHand sends a purchase order the buyer wrote itself, for its own item.
func (x *sellersItemWorld) byHand(t *testing.T, key string, quantity int) string {
	t.Helper()
	po := x.buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": x.sup,
		"lines": []any{map[string]any{"item_id": x.gen, "quantity": quantity, "cost_kobo": 2000}}}, "Idempotency-Key", key)["purchase"].(map[string]any)["id"].(string)
	return x.buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
}

func (x *sellersItemWorld) order(t *testing.T, ref string) map[string]any {
	t.Helper()
	return x.seller.must(200, "GET", "/v1/trade-orders/"+ref, nil)["order"].(map[string]any)
}

// An order written by hand that reaches the seller as one of its own
// items keeps to the seller's price list as an order from the list does:
// below the list's minimum, or while the list says the item is not
// available, the list does not price it and it waits for a person. The
// seller reads its own item's name and unit on it either way.
func TestLinkedOrderByHandKeepsToTheSellersPriceList(t *testing.T) {
	for name, c := range map[string]struct {
		min       int
		available bool
	}{"below the minimum": {500, true}, "not available": {1, false}} {
		t.Run(name, func(t *testing.T) {
			x := newSellersItemWorld(t, c.min, c.available)
			ref := x.byHand(t, "hand", 3)
			drainLinked(t, x.w.world)
			o := x.order(t, ref)
			l := o["lines"].([]any)[0].(map[string]any)
			if o["status"] != "received" || l["priced_by"] == "list" {
				t.Errorf("status %v, priced by %v: the order was priced from the list and accepted with no person", o["status"], l["priced_by"])
			}
			if l["item"] != "Sachet water" || l["unit"] != "sachet" || l["item_id"] != x.water {
				t.Errorf("the seller reads %v (%v), item %v; it is its Sachet water, in sachets", l["item"], l["unit"], l["item_id"])
			}
			// It has no price of the seller's: a person gives it one.
			x.seller.must(400, "POST", "/v1/trade-orders/"+ref+"/accept", map[string]any{})
		})
	}
}

// Within the list's terms the order is accepted by itself, and everything
// the seller keeps of it names the seller's own item in the seller's
// unit: the order, its invoice, and the stock it takes.
func TestLinkedOrderByHandIsTheSellersItemOnItsDocuments(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": true, "invoice_at": "accepted"})
	ref := x.byHand(t, "hand", 3)
	drainLinked(t, x.w.world)
	o := x.order(t, ref)
	l := o["lines"].([]any)[0].(map[string]any)
	if o["status"] != "accepted" || l["priced_by"] != "list" || l["price_kobo"] != float64(2000) {
		t.Fatalf("within the list's terms: status %v, line %v", o["status"], l)
	}
	if l["item"] != "Sachet water" || l["unit"] != "sachet" {
		t.Errorf("the seller's order reads %v (%v)", l["item"], l["unit"])
	}
	var described string
	if err := x.w.env.DB.Admin.QueryRow(context.Background(), `SELECT lines::text FROM customer_invoices ORDER BY created_at DESC LIMIT 1`).Scan(&described); err != nil {
		t.Fatalf("the order's invoice: %v", err)
	}
	if !strings.Contains(described, "Sachet water (sachet)") || strings.Contains(described, "Generator") {
		t.Errorf("the seller's invoice reads %s", described)
	}
	for _, it := range x.seller.must(200, "GET", "/v1/stock", nil)["items"].([]any) {
		if m := it.(map[string]any); m["id"] == x.water && m["stock"] != x.sellerItemQuantityAtTheOutset-3 {
			t.Errorf("the seller's Sachet water after the order: %v, want 3 fewer than %v", m["stock"], x.sellerItemQuantityAtTheOutset)
		}
	}
	// The buyer's own order still reads as the buyer wrote it.
	for _, p := range x.buyer.must(200, "GET", "/v1/stock/purchases", nil)["purchases"].([]any) {
		if m := p.(map[string]any); m["reference"] == ref {
			if pl := m["lines"].([]any)[0].(map[string]any); pl["item"] != "Generator 5kVA" {
				t.Errorf("the buyer's own order reads %v", pl["item"])
			}
		}
	}
}

// An order that waited over the buyer's credit limit is not accepted by
// itself, once within it, at a price the seller's list no longer gives:
// the list's price moved, or the item is off sale, since the order came.
// It waits for a person at the seller.
func TestLinkedOrderHeldOverCreditIsNotAcceptedAtAPriceTheListLeft(t *testing.T) {
	ctx := context.Background()
	for name, change := range map[string]func(x *sellersItemWorld){
		"the price rose":       func(x *sellersItemWorld) { x.price(5000) },
		"the item is off sale": func(x *sellersItemWorld) { x.available = false; x.price(2000) },
		"nothing changed":      func(*sellersItemWorld) {},
	} {
		t.Run(name, func(t *testing.T) {
			x := newSellersItemWorld(t, 1, true)
			x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": true, "credit_limit_kobo": 100})
			ref := x.byHand(t, "hand", 3)
			drainLinked(t, x.w.world)
			if o := x.order(t, ref); o["status"] != "received" || o["over_limit_at"] == nil {
				t.Fatalf("setup: over the limit, the order waits: %v", o)
			}
			change(x)
			x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": true, "credit_limit_kobo": 100000000})
			if _, err := x.w.env.DB.Admin.Exec(ctx, `UPDATE link_orders_due SET due_at = now() WHERE kind = 'credit'`); err != nil {
				t.Fatal(err)
			}
			drainLinked(t, x.w.world)
			o := x.order(t, ref)
			if name == "nothing changed" {
				if o["status"] != "accepted" {
					t.Errorf("within the limit again and the list as it was: %v", o["status"])
				}
				return
			}
			if o["status"] != "received" || o["over_limit_at"] != nil {
				t.Errorf("status %v (over the limit: %v) at %v kobo each: accepted with no person at a price the list no longer gives",
					o["status"], o["over_limit_at"] != nil, o["lines"].([]any)[0].(map[string]any)["price_kobo"])
			}
		})
	}
}
