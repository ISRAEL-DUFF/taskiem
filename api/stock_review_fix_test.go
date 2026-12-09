package api_test

import (
	"strings"
	"testing"
)

// stockItemByName is a stock item of GET /v1/stock/stock-items by name.
func stockItemByName(t *testing.T, owner *client, name string) map[string]any {
	t.Helper()
	for _, x := range owner.must(200, "GET", "/v1/stock/stock-items", nil)["items"].([]any) {
		if x.(map[string]any)["name"] == name {
			return x.(map[string]any)
		}
	}
	t.Fatalf("no stock item %s", name)
	return nil
}

// PR review fix 2: counting in by a product's name moves its stock item
// as a purchase line of it does (stock.ReceiveTx): "Rice 1kg" uses 1000 g,
// so 10 bags are 10,000 g, and ₦1,500 a bag is ₦1.50 a gram. The stock
// item keeps its unit.
func TestCountingInAProductByItsUses(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	owner := w.tenant(t, "Ada Foods", "ada@foods.test")
	owner.must(200, "POST", "/v1/stock/setup", nil)
	rice := owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 500, "unit": "g", "material": true},
		"Idempotency-Key", "r1")["item"].(map[string]any)["id"].(string)
	added := owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice 1kg", "quantity": 0, "price_kobo": 200000},
		"Idempotency-Key", "r2")["item"].(map[string]any)
	kg := added["id"].(string)
	owner.must(200, "PUT", "/v1/stock/products/"+kg+"/counted-by", map[string]any{"stock_item_id": rice, "uses": 1000})
	// Its own stock item from when it was added, a material now, named
	// apart.
	owner.must(200, "PATCH", "/v1/stock/items/"+added["stock_item_id"].(string), map[string]any{"name": "Old bags"})
	const on = "+2348010000231"
	w.bind(t, owner, on)

	if r := w.say(t, on, "add 10 bags of Rice 1kg at 1,500"); !strings.Contains(r, "Add 10 × 1000 g to *Rice 1kg* (500 g → 10500 g)") {
		t.Fatalf("asked: %q", r)
	}
	if r := w.yes(t, on); !strings.Contains(r, "10500 g") {
		t.Fatalf("done: %q", r)
	}
	x := stockItemByName(t, owner, "Rice")
	if x["count"] != float64(10500) || x["cost_kobo"] != float64(150) || x["unit"] != "g" {
		t.Fatalf("the rice after 10 bags: %v", x)
	}
	// received … with no open order counts in the same way.
	if r := w.say(t, on, "received 1 bag of Rice 1kg at 1,500"); !strings.Contains(r, "(10500 g → 11500 g)") {
		t.Fatalf("received: %q", r)
	}
	w.yes(t, on)
	if x := stockItemByName(t, owner, "Rice"); x["count"] != float64(11500) || x["cost_kobo"] != float64(150) {
		t.Fatalf("the rice after a bag received: %v", x)
	}
}

// PR review fix: the warning before a sale takes each stock item's lines
// together. 4 cups and 1 jug of 6, both of the one stock item of 8, are
// 10: beyond, though neither line is alone.
func TestSaleWarningSumsAStockItem(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	owner := w.tenant(t, "Ada Drinks", "ada@drinks.test")
	owner.must(200, "POST", "/v1/stock/setup", nil)
	zobo := owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Zobo", "quantity": 8, "unit": "cup", "material": true},
		"Idempotency-Key", "z1")["item"].(map[string]any)["id"].(string)
	for i, p := range []struct {
		name string
		uses int
	}{{"Zobo cup", 1}, {"Zobo jug", 6}} {
		added := owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": p.name, "quantity": 0, "price_kobo": 50000},
			"Idempotency-Key", "p"+string(rune('a'+i)))["item"].(map[string]any)
		owner.must(200, "PUT", "/v1/stock/products/"+added["id"].(string)+"/counted-by", map[string]any{"stock_item_id": zobo, "uses": p.uses})
		owner.must(200, "PATCH", "/v1/stock/items/"+added["stock_item_id"].(string), map[string]any{"name": "Old " + string(rune('a'+i))})
	}
	const on = "+2348010000232"
	w.bind(t, owner, on)
	if r := w.say(t, on, "sold 4 zobo cup and 1 zobo jug cash"); !strings.Contains(r, "than Taskiem counts on your shelf") {
		t.Fatalf("10 of 8 sold, no warning: %q", r)
	}
	w.say(t, on, "cancel")
	if r := w.say(t, on, "sold 2 zobo cup and 1 zobo jug cash"); strings.Contains(r, "than Taskiem counts on your shelf") {
		t.Fatalf("8 of 8 sold, a warning: %q", r)
	}
	w.say(t, on, "cancel")
}

// PR review fix: a business counting only materials keeps them with no
// catalogue table (the spec's tailor): its stock items are listed,
// counted, moved and low as before; what needs products (adding one) is
// off.
func TestMaterialsWithoutACatalogue(t *testing.T) {
	w := newTablesWorld(t)
	withStock(w.world)
	owner := w.tenant(t, "Ada Tailors", "ada@tailors.test")
	owner.must(200, "POST", "/v1/stock/setup", nil)
	thread := owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Thread", "quantity": 4, "unit": "roll", "material": true},
		"Idempotency-Key", "t1")["item"].(map[string]any)["id"].(string)
	sf := owner.must(200, "GET", "/v1/storefront", nil)
	owner.must(200, "PUT", "/v1/storefront", map[string]any{"slug": sf["slug"], "draft": sf["draft"], "catalogue_table": nil})

	out := owner.must(200, "GET", "/v1/stock", nil)
	if th := itemsByName(t, out)["Thread"]; out["keeps_stock"] != true || th == nil || th["stock"] != float64(4) {
		t.Fatalf("the materials with no catalogue: %v", out)
	}
	if x := stockItemByName(t, owner, "Thread"); x["count"] != float64(4) {
		t.Fatalf("the stock items: %v", x)
	}
	owner.must(200, "POST", "/v1/stock/movements", map[string]any{"item_id": thread, "reason": "count", "count": 3}, "Idempotency-Key", "m1")
	owner.must(200, "PATCH", "/v1/stock/items/"+thread, map[string]any{"reorder_level": 5})
	if out := owner.must(200, "GET", "/v1/stock", nil); out["low"] != float64(1) || itemsByName(t, out)["Thread"]["stock"] != float64(3) {
		t.Fatalf("counted and low: %v", out)
	} else if th := itemsByName(t, out)["Thread"]; th["counted_at"] == nil || th["counted_by"] == "" || th["counted_by"] == nil {
		t.Fatalf("when and by whom it was counted: %v", th)
	}
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Needles", "quantity": 10, "material": true}, "Idempotency-Key", "n1")
	if e := owner.must(409, "POST", "/v1/stock/items", map[string]any{"name": "Shirt", "quantity": 1, "price_kobo": 500000}, "Idempotency-Key", "s1"); e["code"] != "stock_off" {
		t.Fatalf("a product with no catalogue: %v", e)
	}
}

// PR review fix 3: POST /v1/stock/sales refuses a material, as chat's sold
// and stock@1 do: nothing is sold, nothing moves.
func TestSaleRefusesAMaterial(t *testing.T) {
	w := newTablesWorld(t)
	withStock(w.world)
	owner := w.tenant(t, "Ada Tailors", "ada@tailors.test")
	owner.must(200, "POST", "/v1/stock/setup", nil)
	thread := owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Thread", "quantity": 4, "unit": "roll", "material": true},
		"Idempotency-Key", "t1")["item"].(map[string]any)["id"].(string)
	owner.must(400, "POST", "/v1/stock/sales", map[string]any{"paid_how": "cash", "amount_kobo": 50000,
		"lines": []any{map[string]any{"item_id": thread, "quantity": 1}}}, "Idempotency-Key", "s1")
	if x := stockItemByName(t, owner, "Thread"); x["count"] != float64(4) {
		t.Fatalf("the material moved: %v", x)
	}
}
