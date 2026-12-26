package api_test

import (
	"strings"
	"testing"
)

// How things come (item_units.go) and orders to a supplier by their lines
// (supplier_lines.go), in the chat: a sale in another unit than the item
// is counted by is asked about until the business says how big that unit
// is, then converted; an order to a supplier by name takes the lines said,
// converted the same way, and says what is not counted yet.
func TestUnitsAndSupplierLinesByChat(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	owner := w.tenant(t, "Mama Put Stores", "ada@mama.test")
	const on = "+2348010000095"
	w.bind(t, owner, on)
	owner.must(200, "POST", "/v1/stock/setup", nil)
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Indomie", "quantity": 400, "unit": "piece", "price_kobo": 25000, "cost_kobo": 20000},
		"Idempotency-Key", "i")
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 3, "unit": "bag", "cost_kobo": 4000000}, "Idempotency-Key", "r")

	// A carton of a thing counted in pieces: asked, never guessed.
	if r := w.say(t, on, "sold 2 cartons of indomie 20,000 cash"); !strings.Contains(r, "*Indomie* is counted in pieces. How many pieces is 1 carton?") {
		t.Fatalf("unknown unit: %q", r)
	}
	if r := w.say(t, on, "1 carton of indomie is 40 pieces"); !strings.Contains(r, "Got it: 1 carton of *Indomie* is 40 pieces.") {
		t.Fatalf("kept: %q", r)
	}
	if r := w.say(t, on, "1 bag of rice is 50 cartons"); !strings.Contains(r, "*Rice* is counted in bags.") {
		t.Fatalf("not its unit: %q", r)
	}
	// Now converted, in the owner's own words too.
	if r := w.say(t, on, "I sold 2 cartons of indomie 20,000 cash"); !strings.Contains(r, "Sold 80 pieces Indomie for ₦20,000, in cash?") ||
		!strings.Contains(r, "Counted as: 2 cartons = 80 pieces.") {
		t.Fatalf("converted: %q", r)
	}
	w.say(t, on, "no")

	// An order to a supplier by name, by its lines.
	if r := w.say(t, on, "add supplier Dangote Depot 0803 123 4567 for rice"); !strings.Contains(r, "Add *Dangote Depot* as a supplier") {
		t.Fatalf("add: %q", r)
	}
	w.yes(t, on)
	r := w.say(t, on, "order 10 bags of rice, 3 cartons of indomie and 2 crates of malt from Dangote")
	if !strings.Contains(r, "Dangote Depot") || !strings.Contains(r, "10 bags Rice") || !strings.Contains(r, "120 pieces Indomie") ||
		!strings.Contains(r, "Not counted yet, so not on the order: malt.") {
		t.Fatalf("order by lines: %q", r)
	}
}
