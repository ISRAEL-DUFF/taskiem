package api_test

import (
	"context"
	"testing"
)

// handOrder sends a purchase order the buyer wrote by hand for an item of
// its own called name, at its own cost.
func (x *sellersItemWorld) handOrder(t *testing.T, key, name string, quantity, cost int) string {
	t.Helper()
	item := x.buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": name, "quantity": 0, "unit": "unit"},
		"Idempotency-Key", "it-"+key)["item"].(map[string]any)["id"].(string)
	po := x.buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": x.sup,
		"lines": []any{map[string]any{"item_id": item, "quantity": quantity, "cost_kobo": cost}}}, "Idempotency-Key", key)["purchase"].(map[string]any)["id"].(string)
	return x.buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
}

// inverter gives the seller an "Inverter" sold in two sizes, at ₦300,000
// and ₦900,000, whose own price is ₦20. It returns the product's id.
func (x *sellersItemWorld) inverter(t *testing.T) string {
	t.Helper()
	id := x.seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Inverter", "quantity": 0, "unit": "unit", "price_kobo": 2000},
		"Idempotency-Key", "inv")["item"].(map[string]any)["id"].(string)
	x.seller.must(200, "PUT", "/v1/stock/items/"+id+"/variants", map[string]any{"choices": []any{map[string]any{"name": "Size", "values": []string{"3kVA", "10kVA"}}},
		"cells": []any{map[string]any{"variant": map[string]any{"Size": "3kVA"}, "count": 5, "price_kobo": 30000000},
			map[string]any{"variant": map[string]any{"Size": "10kVA"}, "count": 5, "price_kobo": 90000000}}}, "Idempotency-Key", "v")
	drainLinked(t, x.w.world)
	return id
}

// With no list shared, a buyer is offered a product sold in sizes as its
// sizes, each at its own price, and never as itself. A line written by
// hand that names the product is matched to it, and is priced by no one:
// the product's own price is nobody's offer. The order waits for a
// person.
func TestLinkedOrderOfAProductSoldInSizesIsNotPricedAsItself(t *testing.T) {
	x, _ := offeredWorld(t, false)
	x.inverter(t)
	ref := x.handOrder(t, "h", "Inverter", 3, 2000)
	drainLinked(t, x.w.world)
	o := x.order(t, ref)
	l := o["lines"].([]any)[0].(map[string]any)
	if o["status"] != "received" || l["priced_by"] != nil {
		t.Errorf("a product sold in sizes, ordered as itself: status %v, priced by %v at %v", o["status"], l["priced_by"], l["price_kobo"])
	}
	if ch := x.buyersChange(t, ref); ch != nil {
		t.Errorf("the buyer was answered with a change: %v", ch)
	}
}

// By its id the product is not orderable either: a buyer links its own
// item to a size, which is priced at the size's price, and never to the
// product.
func TestLinkedBuyerLinksASizeAndNotTheProductItIsASizeOf(t *testing.T) {
	x, _ := offeredWorld(t, false)
	product := x.inverter(t)
	if st, body := x.buyer.do("PUT", "/v1/item-links/"+x.link, map[string]any{"seller_item_id": product, "seller_item": "Inverter", "item_id": x.gen}); st == 200 {
		t.Fatalf("the product itself was linked: %v", body)
	}
	var size string
	for _, s := range x.buyer.must(200, "GET", "/v1/supplier-prices", nil)["suppliers"].([]any) {
		for _, it := range s.(map[string]any)["items"].([]any) {
			if it := it.(map[string]any); it["item_id"] == product {
				for _, z := range it["sizes"].([]any) {
					if z := z.(map[string]any); z["variant"].(map[string]any)["Size"] == "3kVA" {
						size = z["item_id"].(string)
					}
				}
			}
		}
	}
	if size == "" {
		t.Fatal("the buyer is not offered the 3kVA size")
	}
	x.buyer.must(200, "PUT", "/v1/item-links/"+x.link, map[string]any{"seller_item_id": size, "item_id": x.gen})
	ref := x.byHand(t, "hand", 2)
	drainLinked(t, x.w.world)
	o := x.order(t, ref)
	l := o["lines"].([]any)[0].(map[string]any)
	if l["priced_by"] != "catalogue" || l["price_kobo"] != float64(30000000) {
		t.Errorf("a size, ordered by its id: status %v, priced by %v at %v", o["status"], l["priced_by"], l["price_kobo"])
	}
}

// A service, an item with options to pick and an event are bought on the
// storefront itself: a linked buyer is offered none of them, so the
// catalogue prices no order line for one. Each is the seller's water,
// made that kind on the storefront's copy.
func TestLinkedOrderOfWhatIsNotOfferedAsItselfWaitsForAPerson(t *testing.T) {
	for name, kind := range map[string]string{
		"a service":            `{"duration_minutes": 30}`,
		"an item with options": `{"options": [{"name": "Size", "choices": [{"name": "Big", "price_kobo": 500}]}]}`,
		"an event":             `{"starts": "2030-01-01T10:00:00Z"}`,
		"hidden":               `{"available": false}`,
		"sold as it is":        `{}`,
	} {
		t.Run(name, func(t *testing.T) {
			x, _ := offeredWorld(t, false)
			seller := x.seller.must(200, "GET", "/v1/me", nil)["tenant_id"].(string)
			tag, err := x.w.env.DB.Admin.Exec(context.Background(), `UPDATE storefront_catalogue SET item = item || $3::jsonb WHERE tenant_id = $1 AND item->>'id' = $2`, seller, x.water, kind)
			if err != nil || tag.RowsAffected() != 1 {
				t.Fatalf("the storefront's copy of the water: %v, %d rows", err, tag.RowsAffected())
			}
			ref := x.handOrder(t, "h", "Sachet water", 3, 2000)
			drainLinked(t, x.w.world)
			o := x.order(t, ref)
			l := o["lines"].([]any)[0].(map[string]any)
			if kind == `{}` {
				if o["status"] != "accepted" || l["priced_by"] != "catalogue" || l["price_kobo"] != float64(2000) {
					t.Errorf("an item offered as itself: status %v, line %v", o["status"], l)
				}
				return
			}
			if o["status"] != "received" || l["priced_by"] != nil {
				t.Errorf("status %v, priced by %v at %v", o["status"], l["priced_by"], l["price_kobo"])
			}
			if ch := x.buyersChange(t, ref); ch != nil {
				t.Errorf("the buyer was answered with a change: %v", ch)
			}
		})
	}
}
