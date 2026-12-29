package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/matching"
)

// What a person adds by hand can be put right: a category is a label, and
// a label can be given or changed after; cash in says what it was as it is
// written; a thing's facts are corrected or it is taken off, and what it
// sold for is not money to match; a fee is taken away; no more is recovered
// than the leak was; a merged label's name is free again.
func TestMoneyPutRight(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	owner := w.tenant(t, "Ada's Kitchen", "ada@ada.test")
	orderToMatch(t, w, owner)
	m := &matching.Matcher{Invoices: w.srv.Invoices, Orders: w.srv.Orders, PII: w.env.Vault}
	now := time.Now()
	from, to := now.AddDate(0, 0, -20).Format("2006-01-02"), now.Format("2006-01-02")
	waiting := func() int {
		t.Helper()
		if err := m.Tick(ctx); err != nil {
			t.Fatal(err)
		}
		return len(owner.must(200, "GET", "/v1/money/unmatched", nil)["payments"].([]any))
	}
	spent := func(label string) float64 {
		t.Helper()
		for _, x := range owner.must(200, "GET", "/v1/money/spending?from="+from+"&to="+to, nil)["labels"].([]any) {
			if x := x.(map[string]any); x["name"] == label {
				return x["kobo"].(float64)
			}
		}
		return 0
	}

	// A category becomes a label; the expense takes another after.
	id := owner.must(201, "POST", "/v1/money/entries", map[string]any{"kind": "expense", "amount_kobo": 1200000, "description": "Diesel", "category": "fuel"})["entry_id"].(string)
	if spent("fuel") != 1200000 {
		t.Fatalf("spending %s", toJSON(owner.must(200, "GET", "/v1/money/spending?from="+from+"&to="+to, nil)))
	}
	if d := owner.must(200, "GET", "/v1/money/entries/"+id, nil); d["can_label"] != true || d["removable"] != true {
		t.Errorf("the expense: %s", toJSON(d))
	}
	owner.must(200, "PUT", "/v1/money/entries/"+id+"/label", map[string]any{"label": "Generator"})
	if spent("fuel") != 0 || spent("Generator") != 1200000 {
		t.Fatalf("changed: %v %v", spent("fuel"), spent("Generator"))
	}
	owner.must(200, "POST", "/v1/money/entries/"+id+"/remove", nil)
	owner.must(409, "PUT", "/v1/money/entries/"+id+"/label", map[string]any{"label": "fuel"})
	if spent("Generator") != 0 {
		t.Error("taken out, still spent")
	}

	// Cash in says what it was.
	owner.must(201, "POST", "/v1/money/entries", map[string]any{"kind": "cash", "direction": "in", "amount_kobo": 500000, "description": "Change", "explain": map[string]any{"reason": "owner_money"}})
	owner.must(400, "POST", "/v1/money/entries", map[string]any{"kind": "cash", "direction": "out", "amount_kobo": 500000, "description": "Change", "explain": map[string]any{"reason": "loan"}})
	owner.must(400, "POST", "/v1/money/entries", map[string]any{"kind": "expense", "amount_kobo": 500000, "description": "Rent", "occurred_at": now.AddDate(0, 0, 2).Format("2006-01-02")})
	if n := waiting(); n != 0 {
		t.Fatalf("waiting %d", n)
	}

	// A thing: put right, sold (not to match), taken off.
	th := func(x map[string]any) map[string]any { return x["thing"].(map[string]any) }
	owner.must(400, "POST", "/v1/things", map[string]any{"name": "Genarator", "received_at": now.AddDate(0, 0, 3).Format(time.RFC3339)})
	gen := th(owner.must(201, "POST", "/v1/things", map[string]any{"name": "Genarator", "cost_kobo": 5000000}))["id"].(string)
	if x := th(owner.must(200, "PATCH", "/v1/things/"+gen, map[string]any{"name": "Generator", "cost_kobo": 50000000, "received_at": now.AddDate(0, -1, 0).Format(time.RFC3339)})); x["name"] != "Generator" || x["cost_kobo"] != 50000000.0 {
		t.Errorf("put right: %s", toJSON(x))
	}
	fan := th(owner.must(201, "POST", "/v1/things", map[string]any{"name": "Fan"}))["id"].(string)
	owner.must(204, "DELETE", "/v1/things/"+fan, nil)
	owner.must(404, "GET", "/v1/things/"+fan, nil)
	owner.must(200, "PATCH", "/v1/things/"+gen, map[string]any{"status": "sold", "sale_price_kobo": 30000000})
	if n := waiting(); n != 0 {
		t.Errorf("a thing sold waits: %d", n)
	}
	owner.must(400, "DELETE", "/v1/things/"+gen, nil)
	builder := addMember(t, w, owner, "bim", "builder")
	if l := builder.must(200, "GET", "/v1/things/suppliers", nil)["suppliers"].([]any); len(l) != 0 {
		t.Errorf("suppliers %v", l)
	}

	// A fee, taken away.
	owner.must(200, "PUT", "/v1/money/fee-rates", map[string]any{"channel": "paystack/main", "percent_bp": 150, "flat_kobo": 0})
	owner.must(204, "DELETE", "/v1/money/fee-rates?channel=paystack/main", nil)
	owner.must(404, "DELETE", "/v1/money/fee-rates?channel=paystack/main", nil)

	// A merged label's name: Petrol into Fuel, then Fuel takes it.
	made := func(name string) string {
		return owner.must(201, "POST", "/v1/money/labels", map[string]any{"name": name})["id"].(string)
	}
	petrol, transport, rent := made("Petrol"), made("Transport"), made("Rent")
	fuel := owner.must(200, "POST", "/v1/money/labels", map[string]any{"name": "Fuel"})["id"].(string)
	owner.must(200, "POST", "/v1/money/labels/"+petrol+"/merge", map[string]any{"into": fuel})
	owner.must(200, "POST", "/v1/money/labels/"+transport+"/merge", map[string]any{"into": rent})
	if e := owner.must(400, "PATCH", "/v1/money/labels/"+fuel, map[string]any{"name": "Transport"}); !strings.Contains(toJSON(e), "merged into Rent") {
		t.Errorf("merged elsewhere: %s", toJSON(e))
	}
	if l := owner.must(200, "PATCH", "/v1/money/labels/"+fuel, map[string]any{"name": "petrol"}); l["name"] != "petrol" {
		t.Errorf("renamed: %s", toJSON(l))
	}
	if l := owner.must(200, "POST", "/v1/money/labels", map[string]any{"name": "Fuel"}); l["id"] != fuel {
		t.Errorf("the old name finds it: %s", toJSON(l))
	}
}
