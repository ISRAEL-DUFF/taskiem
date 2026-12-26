package api_test

import (
	"strings"
	"testing"
)

// Units in the chat: a pack of a thing with no unit is asked, never
// dropped; short forms are the unit for one ("ctn", "pcs"); a price is no
// unit's size; a count corrected in a unit is converted; a sale's one
// thing not in the catalogue carries its money.
func TestItemsFixesByChat(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	owner := w.tenant(t, "Iya Bisi Stores", "bisi@stores.test")
	const on = "+2348010000071"
	w.bind(t, owner, on)
	owner.must(200, "POST", "/v1/stock/setup", nil)
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Indomie", "quantity": 400, "price_kobo": 25000}, "Idempotency-Key", "i")
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Peak Milk", "quantity": 100, "unit": "pcs", "price_kobo": 30000},
		"Idempotency-Key", "p")

	// No unit, a carton said: asked, not sold as 2.
	if r := w.say(t, on, "sold 2 cartons of indomie 20,000 cash"); !strings.Contains(r, "How many *Indomie* come in 1 carton?") {
		t.Fatalf("no unit: %q", r)
	}
	// A price is not how many.
	if r := w.say(t, on, "1 carton of indomie is 8500 naira"); !strings.Contains(r, "That reads as a price") {
		t.Fatalf("price as a size: %q", r)
	}
	if r := w.say(t, on, "1 ctn of indomie is 40 pieces"); !strings.Contains(r, "Got it: 1 carton of *Indomie* is 40 pieces.") {
		t.Fatalf("kept: %q", r)
	}
	// Kept under "carton": "2 ctns" finds it.
	if r := w.say(t, on, "sold 2 ctns of indomie 20,000 cash"); !strings.Contains(r, "Counted as: 2 cartons = 80.") {
		t.Fatalf("converted: %q", r)
	}
	w.say(t, on, "no")
	// Sold by "pcs": "pieces" is its unit.
	if r := w.say(t, on, "1 carton of peak milk is 24 pieces"); !strings.Contains(r, "Got it: 1 carton of *Peak Milk* is 24 pieces.") {
		t.Fatalf("pcs: %q", r)
	}
	// A count corrected in cartons.
	if r := w.say(t, on, "adjust 2 cartons indomie spoilt"); !strings.Contains(r, "Counted as: 2 cartons = 80.") || !strings.Contains(r, "-80") {
		t.Fatalf("adjust: %q", r)
	}
	w.say(t, on, "no")

	// "3 bread 1000": the line carries the ₦1,000, once.
	if r := w.say(t, on, "sold 3 bread 1000 cash"); !strings.Contains(r, "₦1,000") {
		t.Fatalf("unlisted: %q", r)
	}
	w.yes(t, on)
	day := owner.must(200, "GET", "/v1/stock/sales", nil)
	if day["total_kobo"] != float64(100000) {
		t.Fatalf("the day: %+v", day)
	}
	sales := day["sales"].([]any)
	line := sales[0].(map[string]any)["lines"].([]any)[0].(map[string]any)
	if line["line_kobo"] != float64(100000) {
		t.Fatalf("the line's money: %+v", line)
	}

	// Words customers use, forgotten on staff's word.
	if r := w.say(t, on, "forget order words zobo"); !strings.Contains(r, "No product was kept for *zobo*") {
		t.Fatalf("forget: %q", r)
	}
}
