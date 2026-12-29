package api_test

import (
	"context"
	"testing"
)

// A business ordering from a linked business chooses pickup or delivery
// from what the seller offers (docs/spec/business-links.md, "Pickup or
// delivery"): the seller's areas with their fees, its pickup places when it
// has two or more. A delivery's fee is on the seller's order, its invoice
// and the buyer's purchase; a pickup goes to the place chosen.
func TestLinkedOrderPickupOrDelivery(t *testing.T) {
	ctx := context.Background()
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	seller, buyer, _, _ := linkedPair(t, w.waWorld)
	letPayLater(t, seller)
	seller.must(200, "POST", "/v1/stock/setup", nil)
	sRice := seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice 50kg", "quantity": 40, "unit": "bag", "price_kobo": 8000000},
		"Idempotency-Key", "sr")["item"].(map[string]any)["id"].(string)
	seller.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)
	link := buyer.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	buyer.must(200, "POST", "/v1/stock/setup", nil)
	w.srv.WaitBackground()
	drainLinked(t, w.world)
	buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Dangote Stores", "link_id": link})
	order := func(key string, body map[string]any) (int, map[string]any) {
		body["lines"] = []any{map[string]any{"seller_item_id": sRice, "quantity": 2, "treatment": "record"}}
		return buyer.do("POST", "/v1/supplier-prices/"+link+"/order", body, "Idempotency-Key", key)
	}

	// A seller offering no choice: ordered as before.
	if c := buyer.must(200, "GET", "/v1/supplier-prices/"+link+"/checkout", nil); c["pickup"] != false || c["delivery"] != false {
		t.Fatalf("nothing offered: %v", c)
	}
	if st, out := order("none", map[string]any{}); st != 201 || out["purchase"].(map[string]any)["fulfilment"] != nil {
		t.Fatalf("no choice: %d %v", st, out)
	}

	// The seller offers both, two areas, and two pickup places.
	seller.must(200, "PUT", "/v1/storefront/actions/order", map[string]any{"enabled": false, "payment": "none",
		"options": map[string]any{"pickup": true, "delivery": true, "zones": []any{
			map[string]any{"name": "Yaba", "fee_kobo": 250000}, map[string]any{"name": "Ikeja", "fee_kobo": 150000}}}})
	places := seller.must(201, "POST", "/v1/order-places", map[string]any{"name": "Lekki shop", "address": "4 Admiralty Way", "pickup": true,
		"zones": []string{"Ikeja"}})["places"].([]any)
	main, lekki := places[0].(map[string]any)["id"].(string), places[1].(map[string]any)["id"].(string)
	seller.must(200, "PUT", "/v1/order-places/"+main, map[string]any{"name": "Ikeja mill", "address": "4 Mill Road", "pickup": true})
	// Only the business on the link reads it.
	buyer.must(404, "GET", "/v1/supplier-prices/01a1f840-0000-7000-8000-000000000000/checkout", nil)
	c := buyer.must(200, "GET", "/v1/supplier-prices/"+link+"/checkout", nil)
	zones, pickups := c["zones"].([]any), c["pickup_places"].([]any)
	if c["pickup"] != true || c["delivery"] != true || len(zones) != 2 || len(pickups) != 2 {
		t.Fatalf("offered: %v", c)
	}
	if z := zones[1].(map[string]any); z["name"] != "Ikeja" || z["fee_kobo"] != float64(150000) || z["from"] != "Lekki shop" {
		t.Errorf("an area and where it comes from: %v", z)
	}
	if p := pickups[1].(map[string]any); p["name"] != "Lekki shop" || p["address"] != "4 Admiralty Way" {
		t.Errorf("a pickup place: %v", p)
	}

	// Asked for: a choice, an area they deliver to, an address, one of
	// their places.
	for _, bad := range []map[string]any{
		{},
		{"fulfilment": "delivery", "zone": "Lekki"},
		{"fulfilment": "delivery", "zone": "Yaba"},
		{"fulfilment": "pickup"},
		{"fulfilment": "pickup", "pickup_place_id": "01a1f840-0000-7000-8000-000000000000"},
		{"fulfilment": "drone"},
	} {
		if st, out := order("bad", bad); st != 400 {
			t.Errorf("%v: %d %v", bad, st, out)
		}
	}

	// Delivery to Yaba: its fee on the purchase, the address kept.
	po := buyer.must(201, "POST", "/v1/supplier-prices/"+link+"/order", map[string]any{
		"lines":      []any{map[string]any{"seller_item_id": sRice, "quantity": 2, "treatment": "record"}},
		"fulfilment": "delivery", "zone": "yaba", "save_deliver_to": true,
		"deliver_to": map[string]any{"address": "14 Herbert Macaulay Way, Yaba", "phone": "0803 123 4599"}},
		"Idempotency-Key", "d1")["purchase"].(map[string]any)
	if po["fulfilment"] != "delivery" || po["zone"] != "Yaba" || po["delivery_kobo"] != float64(250000) || po["total_kobo"] != float64(16250000) {
		t.Fatalf("the delivery purchase: %v", po)
	}
	if d := buyer.must(200, "GET", "/v1/stock/deliver-to", nil); d["address"] != "14 Herbert Macaulay Way, Yaba" {
		t.Errorf("saved for next time: %v", d)
	}
	ref := buyer.must(200, "POST", "/v1/stock/purchases/"+po["id"].(string)+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	drainLinked(t, w.world)
	got := seller.must(200, "GET", "/v1/trade-orders/"+ref, nil)
	o := got
	if v, ok := got["order"].(map[string]any); ok {
		o = v
	}
	if o["fulfilment"] != "delivery" || o["zone"] != "Yaba" || o["delivery_kobo"] != float64(250000) || o["total_kobo"] != float64(16250000) {
		t.Fatalf("the seller's order: %v", o)
	}
	seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", nil)
	seller.must(200, "POST", "/v1/trade-orders/"+ref+"/delivered", nil)
	drainLinked(t, w.world)
	if p := buyer.must(200, "GET", "/v1/stock/purchases/"+po["id"].(string), nil)["purchase"].(map[string]any); p["total_kobo"] != float64(16250000) || p["delivery_kobo"] != float64(250000) {
		t.Errorf("the buyer's purchase once accepted: %v", p)
	}
	// All came: the invoice raised, its delivery a line of its own.
	buyer.must(200, "POST", "/v1/stock/purchases/"+po["id"].(string)+"/all-came", nil)
	drainLinked(t, w.world)
	got = seller.must(200, "GET", "/v1/trade-orders/"+ref, nil)
	if v, ok := got["order"].(map[string]any); ok {
		got = v
	}
	inv := seller.must(200, "GET", "/v1/invoices/"+got["invoice_id"].(string), nil)["invoice"].(map[string]any)
	lines := inv["lines"].([]any)
	if last := lines[len(lines)-1].(map[string]any); last["description"] != "Delivery to Yaba" || inv["total_kobo"] != float64(16250000) {
		t.Fatalf("the invoice: %v", inv)
	}

	// Pickup at Lekki shop: no fee, its place's queue.
	po2 := buyer.must(201, "POST", "/v1/supplier-prices/"+link+"/order", map[string]any{
		"lines":      []any{map[string]any{"seller_item_id": sRice, "quantity": 1, "treatment": "record"}},
		"fulfilment": "pickup", "pickup_place_id": lekki}, "Idempotency-Key", "p1")["purchase"].(map[string]any)
	if po2["fulfilment"] != "pickup" || po2["pickup_place"] != "Lekki shop, 4 Admiralty Way" || po2["total_kobo"] != float64(8000000) {
		t.Fatalf("the pickup purchase: %v", po2)
	}
	ref2 := buyer.must(200, "POST", "/v1/stock/purchases/"+po2["id"].(string)+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	drainLinked(t, w.world)
	var place string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT place_id::text FROM storefront_orders WHERE reference = $1`, ref2).Scan(&place); err != nil || place != lekki {
		t.Fatalf("the pickup's place: %s %v, want Lekki shop %s", place, err, lekki)
	}
}
