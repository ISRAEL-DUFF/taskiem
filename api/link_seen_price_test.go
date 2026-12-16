package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// An order from a linked supplier's price list sent at the price the buyer
// was shown (docs/spec/storefronts.md, "Prices at once"): charged that
// price when it was the supplier's within the last two hours, else the
// price now with a note; a quantity break's price is honoured as its own
// (₦900 at 10 or more, raised to ₦950), and so is the item's own price.
func TestLinkedOrderSeenPrice(t *testing.T) {
	ctx := context.Background()
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	seller, buyer, _, buyerID := linkedPair(t, w.waWorld)
	for _, c := range []*client{seller, buyer} {
		c.must(200, "POST", "/v1/stock/setup", nil)
	}
	oil := seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Palm oil, 1L", "quantity": 400, "unit": "bottle", "price_kobo": 100000},
		"Idempotency-Key", "so")["item"].(map[string]any)["id"].(string)
	sellerLink := seller.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	list := seller.must(201, "POST", "/v1/price-lists", map[string]any{"name": "Trade"})["list"].(map[string]any)["id"].(string)
	price := func(base, brk int64) {
		t.Helper()
		seller.must(200, "PUT", "/v1/price-lists/"+list+"/items", map[string]any{"items": []any{map[string]any{"item_id": oil, "price_kobo": base, "min_quantity": 1,
			"breaks": []any{map[string]any{"min_quantity": 10, "price_kobo": brk}}}}})
		drainLinked(t, w.world)
	}
	price(100000, 90000)
	seller.must(200, "PUT", "/v1/price-lists/"+list+"/links", map[string]any{"links": []string{sellerLink}})
	drainLinked(t, w.world)
	own := buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Palm oil", "quantity": 2, "unit": "bottle"}, "Idempotency-Key", "bo")["item"].(map[string]any)["id"].(string)
	link := buyer.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	sup := buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Oil Mills", "phone": "0803 123 4788"})["supplier"].(map[string]any)["id"].(string)
	buyer.must(200, "PUT", "/v1/stock/suppliers/"+sup+"/link", map[string]any{"link_id": link})

	n := 0
	order := func(qty, seen int64) (cost float64, note string) {
		t.Helper()
		n++
		po := buyer.must(201, "POST", "/v1/supplier-prices/"+link+"/order", map[string]any{"lines": []any{map[string]any{"seller_item_id": oil, "quantity": qty,
			"item_id": own, "seen_price_kobo": seen}}}, "Idempotency-Key", "o"+string(rune('a'+n)))["purchase"].(map[string]any)
		note, _ = po["note"].(string)
		buyer.must(200, "POST", "/v1/stock/purchases/"+po["id"].(string)+"/cancel", nil)
		return po["lines"].([]any)[0].(map[string]any)["cost_kobo"].(float64), note
	}
	// ago sets when a price of the buyer's history of the item (base, or
	// its break from 10) was set.
	ago := func(suffix string, kobo int64, d time.Duration) {
		t.Helper()
		tag, err := w.env.DB.Admin.Exec(ctx, `UPDATE product_price_history SET set_at = now() - $4 * interval '1 second'
			WHERE tenant_id = $1 AND item_id = $2 AND price_kobo = $3`, uuid.MustParse(buyerID), "link:"+link+":"+oil+suffix, kobo, int64(d/time.Second))
		if err != nil || tag.RowsAffected() == 0 {
			t.Fatalf("the price history of %s%s at %d: %v", oil, suffix, kobo, err)
		}
	}

	// The break raised to ₦950: an order of 10 shown ₦900 within two
	// hours is charged ₦900.
	price(100000, 95000)
	ago("@10", 90000, 5*time.Hour)
	ago("@10", 95000, 30*time.Minute)
	if cost, note := order(10, 90000); cost != 90000 || note != "" {
		t.Fatalf("10 at the break shown 30 minutes ago: %v %q", cost, note)
	}
	// Three hours on: ₦950, with a note.
	ago("@10", 95000, 3*time.Hour)
	if cost, note := order(10, 90000); cost != 95000 || !strings.Contains(note, "is now ₦950") {
		t.Fatalf("10 at the break shown 3 hours ago: %v %q", cost, note)
	}

	// The item's own price raised to ₦1,100: one shown ₦1,000 within two
	// hours is charged ₦1,000; three hours on, ₦1,100 with a note.
	price(110000, 95000)
	ago("", 100000, 5*time.Hour)
	ago("", 110000, 30*time.Minute)
	if cost, note := order(1, 100000); cost != 100000 || note != "" {
		t.Fatalf("1 at its price shown 30 minutes ago: %v %q", cost, note)
	}
	ago("", 110000, 3*time.Hour)
	if cost, note := order(1, 100000); cost != 110000 || !strings.Contains(note, "is now ₦1,100") {
		t.Fatalf("1 at its price shown 3 hours ago: %v %q", cost, note)
	}
	// The item's own price is not the break's: 10 shown ₦1,000 is at the
	// break, lower, with a note.
	if cost, note := order(10, 100000); cost != 95000 || !strings.Contains(note, "is now ₦950") {
		t.Fatalf("10 shown the item's price: %v %q", cost, note)
	}
}
