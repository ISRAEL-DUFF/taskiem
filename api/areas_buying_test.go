package api_test

import (
	"context"
	"testing"
)

// TestBuyingFromALinkedSupplierWithStockOff: buying from a linked supplier
// is Linked businesses', not Stock's (docs/spec/business-areas.md). A
// business with Stock off and Linked businesses on opens its supplier's
// prices, makes the supplier from the link, drafts and sends an order,
// which the supplier takes, delivers and bills; All came records what came
// without raising any stock, and the bill is paid. What is Stock's alone
// stays refused: the stock itself, a supplier or order not on a link,
// orders drafted from what is low. With Linked businesses off too, the
// buying routes answer with its sentence; with Stock back on, a delivery
// raises the stock as before.
func TestBuyingFromALinkedSupplierWithStockOff(t *testing.T) {
	ctx := context.Background()
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	seller, buyer, _, _ := linkedPair(t, w.waWorld)
	letPayLater(t, seller)
	areaOff := func(c *client, method, path string, body any, want string) {
		t.Helper()
		if st, out := c.do(method, path, body, "Idempotency-Key", "off-key"); st != 404 || out["area_off"] != want {
			t.Errorf("%s %s: %d %v, want refused for %s", method, path, st, out, want)
		}
	}

	// The supplier's things, from its storefront.
	seller.must(200, "POST", "/v1/stock/setup", nil)
	sRice := seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice 50kg", "quantity": 40, "unit": "bag", "price_kobo": 8000000},
		"Idempotency-Key", "sr")["item"].(map[string]any)["id"].(string)
	seller.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)

	// While the buyer still keeps stock: an item of its own, an order to
	// its supplier that adds to it (sent later), and a supplier not on a link.
	link := buyer.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	buyer.must(200, "POST", "/v1/stock/setup", nil)
	mine := buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice 50kg", "quantity": 1, "unit": "bag"},
		"Idempotency-Key", "r")["item"].(map[string]any)["id"].(string)
	byPhone := buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Mama Nkechi", "phone": "0803 123 4888"})["supplier"].(map[string]any)["id"].(string)
	byPhoneOrder := buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": byPhone, "lines": []any{map[string]any{"item_id": mine, "quantity": 2}}},
		"Idempotency-Key", "p0")["purchase"].(map[string]any)["id"].(string)
	w.srv.WaitBackground()
	drainLinked(t, w.world)

	// Stock off.
	buyer.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"stock": false}, "confirm": true})
	areaOff(buyer, "GET", "/v1/stock", nil, "stock")
	areaOff(buyer, "GET", "/v1/price-lists", nil, "stock")
	areaOff(buyer, "GET", "/v1/stock/purchases/"+byPhoneOrder, nil, "stock")
	areaOff(buyer, "POST", "/v1/stock/purchases/"+byPhoneOrder+"/send", nil, "stock")
	areaOff(buyer, "PATCH", "/v1/stock/suppliers/"+byPhone, map[string]any{"name": "Mama N"}, "stock")
	areaOff(buyer, "POST", "/v1/stock/suppliers", map[string]any{"name": "Iya Basira", "phone": "0803 123 4889"}, "stock")
	areaOff(buyer, "POST", "/v1/stock/purchases/low", nil, "stock")
	areaOff(buyer, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": byPhone, "lines": []any{map[string]any{"item": "Rice", "unit": "bag", "quantity": 2}}}, "stock")

	// The supplier's shop.
	shop := buyer.must(200, "GET", "/v1/supplier-prices?link="+link, nil)["suppliers"].([]any)
	if len(shop) != 1 || len(shop[0].(map[string]any)["items"].([]any)) != 1 {
		t.Fatalf("the supplier's prices with Stock off: %v", shop)
	}
	buyer.must(200, "GET", "/v1/item-links/"+link, nil)
	buyer.must(200, "PUT", "/v1/stock/deliver-to", map[string]any{"address": "12 Admiralty Way, Lekki", "phone": "0803 123 4599"})

	// The supplier, made from the link; the lists hold linked ones only.
	if sups := buyer.must(200, "GET", "/v1/stock/suppliers", nil)["suppliers"].([]any); len(sups) != 0 {
		t.Errorf("suppliers not on a link, with Stock off: %v", sups)
	}
	sup := buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Dangote Stores", "link_id": link})["supplier"].(map[string]any)["id"].(string)
	if sups := buyer.must(200, "GET", "/v1/stock/suppliers", nil)["suppliers"].([]any); len(sups) != 1 || sups[0].(map[string]any)["id"] != sup {
		t.Errorf("the linked supplier: %v", sups)
	}
	buyer.must(200, "GET", "/v1/stock/suppliers/"+sup+"/items", nil)

	// Ordered from its prices, and sent.
	po := buyer.must(201, "POST", "/v1/supplier-prices/"+link+"/order",
		map[string]any{"lines": []any{map[string]any{"seller_item_id": sRice, "quantity": 3, "treatment": "record"}}, "note": "By Friday"},
		"Idempotency-Key", "o1")["purchase"].(map[string]any)["id"].(string)
	ref := buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	if list := buyer.must(200, "GET", "/v1/stock/purchases", nil)["purchases"].([]any); len(list) != 1 || list[0].(map[string]any)["id"] != po {
		t.Errorf("the orders with Stock off: %v", list)
	}
	buyer.must(200, "GET", "/v1/stock/purchases/"+po+"/deliver-to", nil)
	drainLinked(t, w.world)

	// The supplier takes it, and delivers.
	seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", nil)
	seller.must(200, "POST", "/v1/trade-orders/"+ref+"/delivered", nil)
	drainLinked(t, w.world)
	if p := buyer.must(200, "GET", "/v1/stock/purchases/"+po, nil)["purchase"].(map[string]any); p["seller_status"] != "delivered" {
		t.Fatalf("delivered: %v", p)
	}

	// All came: recorded, with no stock to raise.
	if p := buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/all-came", nil)["purchase"].(map[string]any); p["status"] != "received" || p["received_kobo"] != float64(24000000) {
		t.Fatalf("all came with Stock off: %v", p)
	}

	// The bill, and paid.
	drainLinked(t, w.world)
	if _, err := w.srv.LinkMirrorTick(ctx); err != nil {
		t.Fatal(err)
	}
	w.srv.WaitBackground()
	bills := buyer.must(200, "GET", "/v1/bills", nil)["bills"].([]any)
	if len(bills) != 1 || bills[0].(map[string]any)["amount_kobo"] != float64(24000000) {
		t.Fatalf("the bill: %v", bills)
	}
	num := bills[0].(map[string]any)["reference"].(string)
	if b := buyer.must(200, "POST", "/v1/bills/"+num+"/declare", map[string]any{"amount_kobo": 24000000, "how": "transfer"}); b["declared_paid_kobo"] != float64(24000000) {
		t.Errorf("paid: %v", b)
	}

	// An order drafted to add to stock while it was kept: sent and
	// received with Stock off, it records what came and raises nothing.
	buyer.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"stock": true}})
	po2 := buyer.must(201, "POST", "/v1/supplier-prices/"+link+"/order",
		map[string]any{"lines": []any{map[string]any{"seller_item_id": sRice, "quantity": 2, "item_id": mine}}}, "Idempotency-Key", "o2")["purchase"].(map[string]any)["id"].(string)
	buyer.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"stock": false}, "confirm": true})
	ref2 := buyer.must(200, "POST", "/v1/stock/purchases/"+po2+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	drainLinked(t, w.world)
	seller.must(200, "POST", "/v1/trade-orders/"+ref2+"/accept", nil)
	seller.must(200, "POST", "/v1/trade-orders/"+ref2+"/delivered", nil)
	drainLinked(t, w.world)
	if p := buyer.must(200, "POST", "/v1/stock/purchases/"+po2+"/all-came", nil)["purchase"].(map[string]any); p["status"] != "received" {
		t.Fatalf("all came, a stock line, with Stock off: %v", p)
	}
	drainLinked(t, w.world)

	// Linked businesses off too: the buying routes answer with its sentence.
	buyer.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"links": false}, "confirm": true})
	for _, path := range []string{"/v1/supplier-prices?link=" + link, "/v1/item-links/" + link, "/v1/stock/deliver-to", "/v1/stock/purchases/" + po, "/v1/stock/suppliers/" + sup + "/items"} {
		if st, out := buyer.do("GET", path, nil); st != 404 || out["area_off"] != "links" || out["error"] != "Linked businesses is not turned on for this business. An owner turns it on in Settings." {
			t.Errorf("GET %s with Linked businesses off: %d %v", path, st, out)
		}
	}
	areaOff(buyer, "GET", "/v1/stock/purchases", nil, "stock")

	// Stock back on (Linked businesses still off): its orders and
	// suppliers are all its own again, as before; nothing was raised
	// above; a delivery now raises the stock.
	buyer.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"stock": true}})
	if list := buyer.must(200, "GET", "/v1/stock/purchases", nil)["purchases"].([]any); len(list) != 3 {
		t.Errorf("every order with Stock on: %v", list)
	}
	buyer.must(200, "GET", "/v1/stock/purchases/"+po, nil)
	areaOff(buyer, "GET", "/v1/supplier-prices?link="+link, nil, "links")
	if items := itemsByName(t, buyer.must(200, "GET", "/v1/stock", nil)); items["Rice 50kg"]["stock"] != float64(1) {
		t.Errorf("stock raised while it was off: %v", items["Rice 50kg"])
	}
	buyer.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"links": true}})
	po3 := buyer.must(201, "POST", "/v1/supplier-prices/"+link+"/order",
		map[string]any{"lines": []any{map[string]any{"seller_item_id": sRice, "quantity": 4, "item_id": mine}}}, "Idempotency-Key", "o3")["purchase"].(map[string]any)["id"].(string)
	ref3 := buyer.must(200, "POST", "/v1/stock/purchases/"+po3+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	drainLinked(t, w.world)
	seller.must(200, "POST", "/v1/trade-orders/"+ref3+"/accept", nil)
	seller.must(200, "POST", "/v1/trade-orders/"+ref3+"/delivered", nil)
	drainLinked(t, w.world)
	buyer.must(200, "POST", "/v1/stock/purchases/"+po3+"/all-came", nil)
	if items := itemsByName(t, buyer.must(200, "GET", "/v1/stock", nil)); items["Rice 50kg"]["stock"] != float64(5) {
		t.Errorf("stock raised with Stock on: %v", items["Rice 50kg"])
	}
}

// TestSellingToALinkedBuyerWithStockOff: a supplier with Stock off and
// Linked businesses on still shares its storefront's prices, takes the
// order (Orders), delivers it and invoices it; and a buyer that never kept
// stock here orders from those prices all the same.
func TestSellingToALinkedBuyerWithStockOff(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	seller, buyer, _, _ := linkedPair(t, w.waWorld)
	letPayLater(t, seller)
	seller.must(200, "POST", "/v1/stock/setup", nil)
	sRice := seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice 50kg", "quantity": 40, "unit": "bag", "price_kobo": 8000000},
		"Idempotency-Key", "sr")["item"].(map[string]any)["id"].(string)
	seller.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"stock": false}, "confirm": true})
	seller.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)
	w.srv.WaitBackground()
	drainLinked(t, w.world)

	link := buyer.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	if shop := buyer.must(200, "GET", "/v1/supplier-prices?link="+link, nil)["suppliers"].([]any); len(shop) != 1 {
		t.Fatalf("the seller's storefront prices: %v", shop)
	}
	buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Dangote Stores", "link_id": link})
	po := buyer.must(201, "POST", "/v1/supplier-prices/"+link+"/order",
		map[string]any{"lines": []any{map[string]any{"seller_item_id": sRice, "quantity": 2, "treatment": "record"}}}, "Idempotency-Key", "o1")["purchase"].(map[string]any)["id"].(string)
	ref := buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	drainLinked(t, w.world)
	seller.must(200, "GET", "/v1/trade-orders/"+ref, nil)
	seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", nil)
	seller.must(200, "POST", "/v1/trade-orders/"+ref+"/delivered", nil)
	drainLinked(t, w.world)
	buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/all-came", nil)
	drainLinked(t, w.world)
	if o := seller.must(200, "GET", "/v1/trade-orders/"+ref, nil)["order"].(map[string]any); o["invoice_id"] == nil {
		t.Errorf("not invoiced: %v", o)
	}

	// Accepting with Stock off left the seller's count alone; with Stock
	// back on, accepting lowers it again.
	seller.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"stock": true}})
	if items := itemsByName(t, seller.must(200, "GET", "/v1/stock", nil)); items["Rice 50kg"]["stock"] != float64(40) {
		t.Errorf("the seller's stock lowered while Stock was off: %v", items["Rice 50kg"])
	}
	po2 := buyer.must(201, "POST", "/v1/supplier-prices/"+link+"/order",
		map[string]any{"lines": []any{map[string]any{"seller_item_id": sRice, "quantity": 3, "treatment": "record"}}}, "Idempotency-Key", "o2")["purchase"].(map[string]any)["id"].(string)
	ref2 := buyer.must(200, "POST", "/v1/stock/purchases/"+po2+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	drainLinked(t, w.world)
	seller.must(200, "POST", "/v1/trade-orders/"+ref2+"/accept", nil)
	if items := itemsByName(t, seller.must(200, "GET", "/v1/stock", nil)); items["Rice 50kg"]["stock"] != float64(37) {
		t.Errorf("the seller's stock with Stock on: %v", items["Rice 50kg"])
	}
}
