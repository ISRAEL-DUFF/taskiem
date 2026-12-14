package api_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/stock"
)

// The counter (docs/spec/counter.md §5, §6; C0 and C1): a cashier sells at
// the listed price and may not change one; a manager may, and the change
// is audited with both prices; cash says what was given; a sale on credit
// names its customer and is for those who may; the day says how much was
// sold where; a barcode finds its item.
func TestCounter(t *testing.T) {
	w := newTablesWorld(t)
	withStock(w.world)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test"}
	owner := w.tenant(t, "Ada's Supermarket", "ada@super.test")
	cashier := addMember(t, w.world, owner, "chi", "cashier")
	manager := addMember(t, w.world, owner, "musa", "shift_manager")
	viewer := addMember(t, w.world, owner, "vic", "viewer")
	owner.must(200, "POST", "/v1/stock/setup", nil)
	add := func(name string, qty, price int) string {
		return owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": name, "quantity": qty, "price_kobo": price, "cost_kobo": price / 2}, "Idempotency-Key", "add-"+strings.ReplaceAll(name, " ", "-"))["item"].(map[string]any)["id"].(string)
	}
	indomie, milk, paste := add("Indomie", 48, 25000), add("Peak Milk", 30, 70000), add("Closeup", 2, 150000)
	line := func(id string, n int) map[string]any { return map[string]any{"item_id": id, "quantity": n} }

	// What the Sell screen opens with: a cashier's rights, no top yet.
	viewer.must(403, "GET", "/v1/counter", nil)
	c := cashier.must(200, "GET", "/v1/counter", nil)
	if may := toJSON(c["may"]); may != `{"add_item":false,"credit":false,"price":false}` || len(c["items"].([]any)) != 3 || len(c["top"].([]any)) != 0 {
		t.Fatalf("a cashier's counter: %s, %v", may, c)
	}
	if strings.Contains(toJSON(c["items"]), "cost_kobo") {
		t.Fatalf("the counter shows no cost: %v", c["items"])
	}
	if may := toJSON(manager.must(200, "GET", "/v1/counter", nil)["may"]); may != `{"add_item":true,"credit":true,"price":true}` {
		t.Fatalf("a manager's counter: %s", may)
	}

	// Cash at the listed prices, with what the buyer gave.
	sale := cashier.must(201, "POST", "/v1/stock/sales", map[string]any{"lines": []any{line(indomie, 2), line(milk, 1)}, "paid_how": "cash",
		"via": "counter", "tendered_kobo": 200000}, "Idempotency-Key", "c1")["sale"].(map[string]any)
	if sale["amount_kobo"] != float64(120000) || sale["via"] != "counter" || sale["tendered_kobo"] != float64(200000) || sale["status"] != "recorded" {
		t.Fatalf("cash sale: %v", sale)
	}
	// Less than the amount given, what was given for a transfer, and a via
	// the route does not take: refused.
	cashier.must(400, "POST", "/v1/stock/sales", map[string]any{"lines": []any{line(milk, 1)}, "paid_how": "cash", "tendered_kobo": 50000}, "Idempotency-Key", "c2")
	cashier.must(400, "POST", "/v1/stock/sales", map[string]any{"lines": []any{line(milk, 1)}, "paid_how": "transfer", "tendered_kobo": 70000}, "Idempotency-Key", "c3")
	cashier.must(400, "POST", "/v1/stock/sales", map[string]any{"lines": []any{line(milk, 1)}, "paid_how": "cash", "via": "voice"}, "Idempotency-Key", "c4")

	// A price changed: not a cashier's, by a line or by the amount; the
	// listed price sent back is no change.
	cut := map[string]any{"item_id": milk, "quantity": 1, "price_kobo": 60000}
	if out := cashier.must(403, "POST", "/v1/stock/sales", map[string]any{"lines": []any{cut}, "paid_how": "cash", "via": "counter"}, "Idempotency-Key", "c5"); !strings.Contains(toJSON(out), "only a manager can change a price") {
		t.Fatalf("a cashier's price: %v", out)
	}
	cashier.must(403, "POST", "/v1/stock/sales", map[string]any{"lines": []any{line(milk, 1)}, "amount_kobo": 60000, "paid_how": "cash"}, "Idempotency-Key", "c6")
	cashier.must(201, "POST", "/v1/stock/sales", map[string]any{"lines": []any{map[string]any{"item_id": milk, "quantity": 1, "price_kobo": 70000}}, "amount_kobo": 70000,
		"paid_how": "cash", "via": "counter"}, "Idempotency-Key", "c7")
	changed := manager.must(201, "POST", "/v1/stock/sales", map[string]any{"lines": []any{cut}, "paid_how": "transfer", "via": "counter"}, "Idempotency-Key", "c8")["sale"].(map[string]any)
	if l := changed["lines"].([]any)[0].(map[string]any); l["price_kobo"] != float64(60000) || l["listed_kobo"] != float64(70000) || changed["status"] != "waiting" {
		t.Fatalf("a manager's price: %v", changed)
	}
	if audit := toJSON(owner.must(200, "GET", "/v1/audit", nil)); !strings.Contains(audit, `"price_changes":[{"item":"Peak Milk","listed_kobo":70000,"sold_kobo":60000}]`) {
		t.Fatalf("the price change is not audited: %s", audit)
	}

	// An item with no price does not open the rule: the amount may set its
	// money, never lower what the priced lines come to, nor give it away.
	garri := owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Garri", "quantity": 5}, "Idempotency-Key", "add-garri")["item"].(map[string]any)["id"].(string)
	mixed := []any{line(milk, 1), line(garri, 1)}
	cashier.must(403, "POST", "/v1/stock/sales", map[string]any{"lines": mixed, "amount_kobo": 100, "paid_how": "cash"}, "Idempotency-Key", "g1")
	cashier.must(403, "POST", "/v1/stock/sales", map[string]any{"lines": mixed, "amount_kobo": 70000, "paid_how": "cash"}, "Idempotency-Key", "g2")
	if x := cashier.must(201, "POST", "/v1/stock/sales", map[string]any{"lines": mixed, "amount_kobo": 100000, "paid_how": "pos", "via": "counter"}, "Idempotency-Key", "g3")["sale"].(map[string]any); x["amount_kobo"] != float64(100000) {
		t.Fatalf("an unpriced item's money: %v", x)
	}

	// The same key is the same sale; with other items it is refused, not
	// answered as if recorded. A total the screen did not show is refused.
	cashier.must(201, "POST", "/v1/stock/sales", map[string]any{"lines": mixed, "amount_kobo": 100000, "paid_how": "pos", "via": "counter"}, "Idempotency-Key", "g3")
	if e := cashier.must(409, "POST", "/v1/stock/sales", map[string]any{"lines": []any{line(milk, 2)}, "paid_how": "pos", "via": "counter"}, "Idempotency-Key", "g3"); e["code"] != "key_used" {
		t.Fatalf("a key used for another sale: %v", e)
	}
	if e := cashier.must(409, "POST", "/v1/stock/sales", map[string]any{"lines": []any{line(milk, 1)}, "paid_how": "pos", "expect_kobo": 60000}, "Idempotency-Key", "g4"); e["code"] != "prices_changed" || e["amount_kobo"] != float64(70000) {
		t.Fatalf("a price changed under the screen: %v", e)
	}
	cashier.must(201, "POST", "/v1/stock/sales", map[string]any{"lines": []any{line(milk, 1)}, "paid_how": "pos", "via": "counter", "expect_kobo": 70000}, "Idempotency-Key", "g4")

	// Made on a phone with no connection (§8): the sale stands at the price
	// the phone showed, though the owner has changed it since and the
	// seller may not change a price; it keeps both prices, is audited, and
	// the day counts it for the owner. Sent twice, it is one sale.
	owner.must(200, "PATCH", "/v1/stock/items/"+indomie, map[string]any{"price_kobo": 30000})
	when := time.Now().Add(-40 * time.Minute).UTC().Format(time.RFC3339)
	away := map[string]any{"lines": []any{map[string]any{"item_id": indomie, "quantity": 2, "price_kobo": 25000}}, "paid_how": "cash", "via": "counter",
		"offline": true, "sold_at": when, "tendered_kobo": 50000, "expect_kobo": 50000}
	kept := cashier.must(201, "POST", "/v1/stock/sales", away, "Idempotency-Key", "o1")["sale"].(map[string]any)
	if l := kept["lines"].([]any)[0].(map[string]any); kept["offline"] != true || kept["amount_kobo"] != float64(50000) || l["listed_kobo"] != float64(30000) ||
		!strings.HasPrefix(kept["sold_at"].(string), when[:16]) {
		t.Fatalf("a sale made offline: %v", kept)
	}
	if again := cashier.must(201, "POST", "/v1/stock/sales", away, "Idempotency-Key", "o1")["sale"].(map[string]any); again["id"] != kept["id"] {
		t.Fatalf("sent twice: %v", again)
	}
	if audit := toJSON(owner.must(200, "GET", "/v1/audit", nil)); !strings.Contains(audit, `"offline":true`) || !strings.Contains(audit, `{"item":"Indomie","listed_kobo":30000,"sold_kobo":25000}`) {
		t.Fatalf("the offline sale's prices are not audited: %s", audit)
	}
	// Sent again after the price moved once more: still the sale that was
	// made, not a refusal for today's price.
	owner.must(200, "PATCH", "/v1/stock/items/"+indomie, map[string]any{"price_kobo": 31000})
	if again := cashier.must(201, "POST", "/v1/stock/sales", away, "Idempotency-Key", "o1")["sale"].(map[string]any); again["id"] != kept["id"] || again["amount_kobo"] != float64(50000) {
		t.Fatalf("sent again after the price changed: %v", again)
	}
	owner.must(200, "PATCH", "/v1/stock/items/"+indomie, map[string]any{"price_kobo": 30000})
	if day := viewer.must(200, "GET", "/v1/stock/sales", nil); day["offline_priced"] != float64(1) || day["offline_priced_kobo"] != float64(50000) {
		t.Fatalf("the day's offline sales: %v", day)
	}
	// Not a way round the rules online: no price left out, no amount of its
	// own, no credit, no sale older than a fortnight or from tomorrow, and
	// sold_at only with it.
	for i, bad := range []map[string]any{
		{"lines": []any{line(indomie, 1)}, "paid_how": "cash", "via": "counter", "offline": true, "sold_at": when},
		{"lines": away["lines"], "paid_how": "cash", "via": "counter", "offline": true, "sold_at": when, "amount_kobo": 100},
		{"lines": away["lines"], "paid_how": "credit", "via": "counter", "offline": true, "sold_at": when, "customer": map[string]any{"name": "Ada"}},
		{"lines": away["lines"], "paid_how": "cash", "via": "counter", "offline": true, "sold_at": time.Now().Add(-15 * 24 * time.Hour).UTC().Format(time.RFC3339)},
		{"lines": away["lines"], "paid_how": "cash", "via": "counter", "offline": true, "sold_at": time.Now().Add(time.Hour).UTC().Format(time.RFC3339)},
		{"lines": away["lines"], "paid_how": "cash", "via": "counter", "offline": true},
		{"lines": away["lines"], "paid_how": "cash", "offline": true, "sold_at": when},
		{"lines": []any{line(indomie, 1)}, "paid_how": "cash", "via": "counter", "sold_at": when},
	} {
		cashier.must(400, "POST", "/v1/stock/sales", bad, "Idempotency-Key", "ob"+strconv.Itoa(i))
	}
	owner.must(200, "PATCH", "/v1/stock/items/"+indomie, map[string]any{"price_kobo": 25000})

	// Sold out is sold short: the sale is recorded and says so.
	short := cashier.must(201, "POST", "/v1/stock/sales", map[string]any{"lines": []any{line(paste, 3)}, "paid_how": "pos", "via": "counter"}, "Idempotency-Key", "c9")["sale"].(map[string]any)
	if toJSON(short["short"]) != `["Closeup"]` {
		t.Fatalf("sold short: %v", short)
	}

	// On credit: not a cashier's until the owner says; then with someone
	// new, and again with them by their key.
	credit := func(who map[string]any) map[string]any {
		return map[string]any{"lines": []any{line(indomie, 4)}, "paid_how": "credit", "via": "counter", "customer": who}
	}
	cashier.must(403, "POST", "/v1/stock/sales", credit(map[string]any{"name": "Mama Chidi"}), "Idempotency-Key", "k1")
	cashier.must(403, "GET", "/v1/counter/customers?q=mama", nil)
	manager.must(400, "POST", "/v1/stock/sales", map[string]any{"lines": []any{line(indomie, 4)}, "paid_how": "credit"}, "Idempotency-Key", "k2")
	first := manager.must(201, "POST", "/v1/stock/sales", credit(map[string]any{"name": "Mama Chidi", "phone": "0803 123 4567"}), "Idempotency-Key", "k3")["sale"].(map[string]any)
	if first["status"] != "credit" || first["invoice_id"] == nil {
		t.Fatalf("on credit: %v", first)
	}
	found := manager.must(200, "GET", "/v1/counter/customers?q=mama", nil)["customers"].([]any)
	if len(found) != 1 {
		t.Fatalf("customers: %v", found)
	}
	mama := found[0].(map[string]any)
	if mama["name"] != "Mama Chidi" || mama["owes_kobo"] != float64(100000) || mama["phone"] != "…4567" {
		t.Fatalf("the customer: %v", mama)
	}
	owner.must(200, "PUT", "/v1/stock/settings", map[string]any{"cashier_credit": true})
	if may := toJSON(cashier.must(200, "GET", "/v1/counter", nil)["may"]); may != `{"add_item":false,"credit":true,"price":false}` {
		t.Fatalf("a cashier let to sell on credit: %s", may)
	}
	cashier.must(201, "POST", "/v1/stock/sales", credit(map[string]any{"key": mama["key"]}), "Idempotency-Key", "k4")
	if again := cashier.must(200, "GET", "/v1/counter/customers?q=mama+chidi", nil)["customers"].([]any)[0].(map[string]any); again["owes_kobo"] != float64(200000) {
		t.Fatalf("owed after two: %v", again)
	}
	manager.must(400, "POST", "/v1/stock/sales", credit(map[string]any{"key": "book:00000000-0000-0000-0000-000000000000"}), "Idempotency-Key", "k5")

	// The day says how much was sold where, and the most sold lead the
	// counter's buttons.
	day := viewer.must(200, "GET", "/v1/stock/sales", nil)
	if via := day["by_via"].(map[string]any); via["counter"] != day["total_kobo"] || day["count"] != float64(9) {
		t.Fatalf("the day: %v", day)
	}
	owner.must(201, "POST", "/v1/stock/sales", map[string]any{"lines": []any{line(milk, 1)}, "paid_how": "cash"}, "Idempotency-Key", "w1")
	if via := viewer.must(200, "GET", "/v1/stock/sales", nil)["by_via"].(map[string]any); via["web"] != float64(70000) {
		t.Fatalf("by via: %v", via)
	}
	if top := toJSON(cashier.must(200, "GET", "/v1/counter", nil)["top"]); !strings.HasPrefix(top, `["`+indomie+`"`) {
		t.Fatalf("top: %s", top)
	}

	// A barcode: taught to an item, found by it; one nobody has is unknown.
	stockItem := itemsByName(t, owner.must(200, "GET", "/v1/stock", nil))["Indomie"]["stock_item_id"].(string)
	cashier.must(404, "GET", "/v1/stock/lookup?code=6151100050014", nil)
	cashier.must(200, "PATCH", "/v1/stock/items/"+stockItem, map[string]any{"code": "6151100050014"})
	if it := viewer.must(200, "GET", "/v1/stock/lookup?code=6151100050014", nil)["item"].(map[string]any); it["id"] != indomie {
		t.Fatalf("lookup: %v", it)
	}
	// The same code as an iPhone reads a UPC-A, and in another case.
	cashier.must(200, "PATCH", "/v1/stock/items/"+milk, map[string]any{"code": "036000291452"})
	if it := viewer.must(200, "GET", "/v1/stock/lookup?code=0036000291452", nil)["item"].(map[string]any); it["id"] != milk || it["cost_kobo"] != nil {
		t.Fatalf("a UPC-A read as 13 digits: %v", it)
	}
	// Taken off sale: not at the counter, nor found by its code.
	owner.must(200, "PATCH", "/v1/stock/items/"+milk, map[string]any{"available": false})
	if items := toJSON(cashier.must(200, "GET", "/v1/counter", nil)["items"]); strings.Contains(items, "Peak Milk") {
		t.Fatalf("an item off sale at the counter: %s", items)
	}
	cashier.must(404, "GET", "/v1/stock/lookup?code=036000291452", nil)
	viewer.must(400, "GET", "/v1/stock/lookup", nil)
}

// The morning summary tells the owner of sales made offline at a price
// that had changed by the time the phone sent them.
func TestOfflineSalesInTheMorning(t *testing.T) {
	d := stock.Day{TotalKobo: 500000, Count: 4, ByHow: map[string]int64{"cash": 500000}}
	if line := api.SalesDailyLine(lang.EN, d); strings.Contains(line, "offline") {
		t.Fatalf("none offline: %s", line)
	}
	d.OfflinePriced, d.OfflinePricedKobo = 2, 120000
	line := api.SalesDailyLine(lang.EN, d)
	if !strings.Contains(line, "Sold offline at a price that has changed since: 2, ₦1,200 in all.") {
		t.Fatalf("the morning's line: %s", line)
	}
}
