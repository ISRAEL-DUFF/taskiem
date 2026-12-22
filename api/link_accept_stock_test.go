package api_test

import (
	"context"
	"testing"
)

// sharedCrates gives the seller a second product, "Reserve twin", counted
// by the stock item that counts "Reserve stock" (50 crates), each sale
// using uses of it, and the buyer an item of its own for each. It
// answers the buyer's two items.
func (x *sellersItemWorld) sharedCrates(t *testing.T, reserve string, uses int) (a, b string) {
	t.Helper()
	var stockItem string
	for _, it := range x.seller.must(200, "GET", "/v1/stock/stock-items", nil)["items"].([]any) {
		if m := it.(map[string]any); m["name"] == "Reserve stock" {
			stockItem = m["id"].(string)
		}
	}
	if stockItem == "" {
		t.Fatal("no stock item for Reserve stock")
	}
	twin := x.seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Reserve twin", "quantity": 0, "unit": "crate", "price_kobo": 2000},
		"Idempotency-Key", "twin")["item"].(map[string]any)["id"].(string)
	x.seller.must(200, "PUT", "/v1/stock/products/"+twin+"/counted-by", map[string]any{"stock_item_id": stockItem, "uses": uses})
	x.seller.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)
	drainLinked(t, x.w.world)
	item := func(key, name string) string {
		return x.buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": name, "quantity": 0, "unit": "unit"},
			"Idempotency-Key", "own-"+key)["item"].(map[string]any)["id"].(string)
	}
	a, b = item("a", "Reserve stock"), item("b", "Reserve twin")
	for own, sellers := range map[string]string{a: reserve, b: twin} {
		x.buyer.must(200, "PUT", "/v1/item-links/"+x.link, map[string]any{"seller_item_id": sellers, "item_id": own})
	}
	return a, b
}

// both sends one order with a line of each of the buyer's two items.
func (x *sellersItemWorld) both(t *testing.T, key, a, b string, qa, qb int) string {
	t.Helper()
	po := x.buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": x.sup, "lines": []any{
		map[string]any{"item_id": a, "quantity": qa, "cost_kobo": 2000},
		map[string]any{"item_id": b, "quantity": qb, "cost_kobo": 2000}}}, "Idempotency-Key", key)["purchase"].(map[string]any)["id"].(string)
	return x.buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
}

// Two products counted by one stock item are weighed together: an order
// whose lines each fit what is left, and together do not, waits for a
// person; one that fits together is accepted by itself.
func TestProductsCountedByOneStockItemAreWeighedTogether(t *testing.T) {
	x, reserve := offeredWorld(t, false)
	a, b := x.sharedCrates(t, reserve, 1)
	over := x.both(t, "over", a, b, 40, 40)
	drainLinked(t, x.w.world)
	if o := x.order(t, over); o["status"] != "received" {
		t.Errorf("80 crates of 50: %v, decided by %v", o["status"], o["decided_by"])
	}
	within := x.both(t, "within", a, b, 20, 25)
	drainLinked(t, x.w.world)
	if o := x.order(t, within); o["status"] != "accepted" {
		t.Errorf("45 crates of 50: %v", o["status"])
	}
	// Five are left: the next order of six waits.
	last := x.both(t, "last", a, b, 3, 3)
	drainLinked(t, x.w.world)
	if o := x.order(t, last); o["status"] != "received" {
		t.Errorf("6 crates of the 5 left: %v", o["status"])
	}
}

// A product that uses several of its stock item at a sale is weighed by
// what it uses.
func TestProductsAreWeighedByWhatASaleUses(t *testing.T) {
	x, reserve := offeredWorld(t, false)
	a, b := x.sharedCrates(t, reserve, 4)
	over := x.both(t, "over", a, b, 11, 10) // 11 + 10 x 4 = 51 of 50
	drainLinked(t, x.w.world)
	if o := x.order(t, over); o["status"] != "received" {
		t.Errorf("51 crates of 50: %v", o["status"])
	}
	within := x.both(t, "within", a, b, 10, 10) // 50 of 50
	drainLinked(t, x.w.world)
	if o := x.order(t, within); o["status"] != "accepted" {
		t.Errorf("50 crates of 50: %v", o["status"])
	}
}

// A seller whose count cannot be answered (the business is suspended)
// has no order accepted by itself: the buyer's taking of the seller's
// own prices is refused.
func TestSuspendedSellersOrderIsNotAcceptedByItself(t *testing.T) {
	x, _ := offeredWorld(t, false)
	ref := x.handOrder(t, "s", "Reserve stock", 10, 1500)
	drainLinked(t, x.w.world)
	if o := x.order(t, ref); o["status"] != "changed" {
		t.Fatalf("setup: %v", o["status"])
	}
	po := x.purchase(t, ref)["id"].(string)
	if _, err := x.w.env.DB.Admin.Exec(context.Background(), `UPDATE tenants SET status = 'suspended' WHERE id = $1`, tenantOf(t, x.seller)); err != nil {
		t.Fatal(err)
	}
	st, body := x.buyer.do("POST", "/v1/stock/purchases/"+po+"/accept-change", nil)
	var status string
	if err := x.w.env.DB.Admin.QueryRow(context.Background(), `SELECT s.status FROM storefront_orders s JOIN link_orders o ON o.order_id = s.id
		WHERE o.purchase_reference = $1`, ref).Scan(&status); err != nil {
		t.Fatal(err)
	}
	t.Logf("answer: %d %v", st, body)
	if st < 400 || status == "accepted" {
		t.Errorf("a suspended seller's order: %d %v; the order is %s", st, body, status)
	}
}
