package api_test

import (
	"encoding/json"
	"strings"
	"testing"
)

// Stock cards in the Taskiem chat (chat_stock_cards.go): the low-stock
// alerts carry the numbers the grouped card's bar needs; "stock" keeps a
// low_stock card (its items with Reorder, or the open order they are on);
// "how many" of a low item a linked supplier sells keeps a reorder card,
// as its alert would offer it, and none once it is on order.
func TestChatStockCards(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	seller, buyer, _, _ := linkedPair(t, w.waWorld)

	buyer.must(200, "POST", "/v1/stock/setup", nil)
	rice := buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice 50kg", "quantity": 4, "unit": "bag", "reorder_level": 10, "target_level": 24},
		"Idempotency-Key", "r")["item"].(map[string]any)["id"].(string)
	paste := buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Tomato paste", "quantity": 2, "unit": "carton", "reorder_level": 4},
		"Idempotency-Key", "p")["item"].(map[string]any)["id"].(string)
	seller.must(200, "POST", "/v1/stock/setup", nil)
	sRice := seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice, 50kg bag", "quantity": 40, "unit": "bag", "price_kobo": 7800000},
		"Idempotency-Key", "sr")["item"].(map[string]any)["id"].(string)
	sellerLink := seller.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	list := seller.must(201, "POST", "/v1/price-lists", map[string]any{"name": "Trade"})["list"].(map[string]any)["id"].(string)
	seller.must(200, "PUT", "/v1/price-lists/"+list+"/items", map[string]any{"items": []any{map[string]any{"item_id": sRice, "price_kobo": 7800000, "min_quantity": 2}}})
	seller.must(200, "PUT", "/v1/price-lists/"+list+"/links", map[string]any{"links": []string{sellerLink}})
	link := buyer.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	sup := buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Dangote Stores", "phone": "0803 123 4888"})["supplier"].(map[string]any)["id"].(string)
	buyer.must(200, "PUT", "/v1/stock/suppliers/"+sup+"/link", map[string]any{"link_id": link})
	buyer.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	// Ordered once and cancelled: the rice is linked to theirs.
	first := buyer.must(201, "POST", "/v1/supplier-prices/"+link+"/order", map[string]any{"lines": []any{map[string]any{"seller_item_id": sRice, "quantity": 2, "item_id": rice}}},
		"Idempotency-Key", "o0")["purchase"].(map[string]any)
	buyer.must(200, "POST", "/v1/stock/purchases/"+first["id"].(string)+"/cancel", nil)

	// The alerts carry the bar's numbers: left, the levels, the unit.
	byID := map[string]map[string]any{}
	for _, x := range buyer.must(200, "GET", "/v1/chat-alerts", nil)["alerts"].([]any) {
		a := x.(map[string]any)
		if a["kind"] == "low_stock" {
			byID[a["id"].(string)] = a
		}
	}
	r, p := byID[rice], byID[paste]
	if r == nil || r["name"] != "Rice 50kg" || r["left"] != float64(4) || r["reorder_level"] != float64(10) || r["target_level"] != float64(24) || r["unit"] != "bag" || r["reorder"] == nil {
		t.Fatalf("rice's alert: %v", r)
	}
	if p == nil || p["left"] != float64(2) || p["reorder_level"] != float64(4) || p["target_level"] != nil || p["reorder"] != nil || p["on_order"] != nil {
		t.Fatalf("paste's alert: %v", p)
	}

	// The last card of a kind the conversation keeps.
	card := func(kind string) map[string]any {
		t.Helper()
		var out map[string]any
		for _, x := range buyer.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
			if m := x.(map[string]any); m["kind"] == kind {
				out = nil
				if err := json.Unmarshal([]byte(m["text"].(string)), &out); err != nil {
					t.Fatalf("%s: %v", kind, err)
				}
			}
		}
		return out
	}
	say := func(text string) []any {
		t.Helper()
		return buyer.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": text})["messages"].([]any)
	}
	kinds := func(msgs []any) string {
		var k []string
		for _, x := range msgs {
			if m := x.(map[string]any); m["inbound"] == false {
				k = append(k, m["kind"].(string))
			}
		}
		return strings.Join(k, ",")
	}

	// "how many": the words, then Reorder as the alert offers it.
	if got := kinds(say("how many Rice 50kg")); got != "text,reorder" {
		t.Fatalf("how many rice: %s", got)
	}
	re := card("reorder")
	ro, _ := re["reorder"].(map[string]any)
	if re["name"] != "Rice 50kg" || ro == nil || ro["supplier"] != "Dangote Stores" || ro["quantity"] != float64(20) || ro["price_kobo"] != float64(7800000) || ro["seller_item_id"] != sRice {
		t.Fatalf("reorder card: %v", re)
	}
	// Paste: low, but no supplier sells it: the words alone.
	if got := kinds(say("how many Tomato paste")); got != "text" {
		t.Fatalf("how many paste: %s", got)
	}

	// "stock": the words, then the grouped card with both.
	// (The stock tool's menu may follow.)
	if got := kinds(say("stock")); !strings.HasPrefix(got, "text,low_stock") {
		t.Fatalf("stock: %s", got)
	}
	items := func() map[string]map[string]any {
		out := map[string]map[string]any{}
		for _, x := range card("low_stock")["items"].([]any) {
			a := x.(map[string]any)
			out[a["id"].(string)] = a
		}
		return out
	}
	got := items()
	if got[rice] == nil || got[rice]["reorder"] == nil || got[rice]["on_order"] != nil || got[rice]["left"] != float64(4) {
		t.Fatalf("stock card, rice: %v", got[rice])
	}
	if got[paste] == nil || got[paste]["reorder"] != nil || got[paste]["line"] != "2 cartons left · you reorder at 4" {
		t.Fatalf("stock card, paste: %v", got[paste])
	}

	// Ordered: the card keeps it, On order with the reference, no Reorder;
	// "how many" offers no Reorder.
	po := buyer.must(201, "POST", "/v1/supplier-prices/"+link+"/order", map[string]any{"lines": []any{map[string]any{"seller_item_id": sRice, "quantity": 20, "item_id": rice}}},
		"Idempotency-Key", "o1")["purchase"].(map[string]any)
	say("stock")
	got = items()
	if got[rice] == nil || got[rice]["on_order"] != po["reference"] || got[rice]["reorder"] != nil {
		t.Fatalf("stock card, rice on order: %v", got[rice])
	}
	if k := kinds(say("how many Rice 50kg")); k != "text" {
		t.Fatalf("how many rice on order: %s", k)
	}

	// A viewer: the card, with no Reorder; "how many" in words alone.
	viewer := addMember(t, w.world, buyer, "vic", "viewer")
	viewer.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "stock"})
	buyer.must(200, "POST", "/v1/stock/purchases/"+po["id"].(string)+"/cancel", nil)
	for _, x := range viewer.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "how many Rice 50kg"})["messages"].([]any) {
		if m := x.(map[string]any); m["kind"] == "reorder" {
			t.Fatalf("a viewer offered Reorder: %v", m)
		}
	}
}
