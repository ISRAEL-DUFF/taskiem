package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// The Sale card (decided with the founder on 10 December 2026): a sale
// recorded from the Taskiem chat's Sell sheet stays there as its card,
// with what is left of each item; See the sale reads it again; Send
// receipt shares a signed link to a plain page and its PDF.
func TestSaleCard(t *testing.T) {
	ctx := context.Background()
	w := shopWorld(t)
	withStock(w.world)
	w.srv.PublicURL = w.base
	owner := w.tenant(t, "Mama Put Stores", "ada@mama.test")
	viewer := addMember(t, w.world, owner, "vic", "viewer")
	owner.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	owner.must(200, "POST", "/v1/stock/setup", nil)
	rice := owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice, 25kg bag", "quantity": 6, "unit": "bag", "price_kobo": 4800000, "reorder_level": 5},
		"Idempotency-Key", "r")["item"].(map[string]any)["id"]
	garri := owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Garri", "quantity": 12, "unit": "bag", "price_kobo": 3800000},
		"Idempotency-Key", "g")["item"].(map[string]any)["id"]

	kinds := func() map[string][]map[string]any {
		out := map[string][]map[string]any{}
		for _, x := range owner.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
			m := x.(map[string]any)
			kind := m["kind"].(string)
			if kind == "diary" && !strings.HasPrefix(m["text"].(string), "Sold ") {
				continue
			}
			out[kind] = append(out[kind], m)
		}
		return out
	}

	// From the chat: the card, and what is left in the answer.
	got := owner.must(201, "POST", "/v1/stock/sales", map[string]any{"lines": []any{
		map[string]any{"item_id": rice, "quantity": 3}, map[string]any{"item_id": garri, "quantity": 1}},
		"paid_how": "cash", "in_chat": true}, "Idempotency-Key", "s1")
	sale := got["sale"].(map[string]any)
	if toJSON(got["left"]) != `[{"left":3,"name":"Rice, 25kg bag","reorder_level":5,"unit":"bag"},{"left":11,"name":"Garri","reorder_level":null,"unit":"bag"}]` {
		t.Fatalf("left: %s", toJSON(got["left"]))
	}
	k := kinds()
	if len(k["sale"]) != 1 || len(k["diary"]) != 0 {
		t.Fatalf("the chat: %v", k)
	}
	var card struct {
		SaleID     string `json:"sale_id"`
		Reference  string `json:"reference"`
		AmountKobo int64  `json:"amount_kobo"`
		PaidHow    string `json:"paid_how"`
		Lines      []struct {
			Name      string `json:"name"`
			Quantity  int64  `json:"quantity"`
			Unit      string `json:"unit"`
			PriceKobo int64  `json:"price_kobo"`
			LineKobo  int64  `json:"line_kobo"`
		} `json:"lines"`
		Left []struct {
			Name    string `json:"name"`
			Left    int64  `json:"left"`
			Reorder *int64 `json:"reorder_level"`
		} `json:"left"`
	}
	if err := json.Unmarshal([]byte(k["sale"][0]["text"].(string)), &card); err != nil {
		t.Fatal(err)
	}
	if card.SaleID != sale["id"] || card.Reference != sale["reference"] || card.AmountKobo != 3*4800000+3800000 || card.PaidHow != "cash" ||
		len(card.Lines) != 2 || card.Lines[0].Name != "Rice, 25kg bag" || card.Lines[0].Quantity != 3 || card.Lines[0].LineKobo != 3*4800000 ||
		len(card.Left) != 2 || card.Left[0].Left != 3 || *card.Left[0].Reorder != 5 {
		t.Fatalf("the card: %+v", card)
	}
	// The same key again: the same sale, no second card.
	owner.must(201, "POST", "/v1/stock/sales", map[string]any{"lines": []any{
		map[string]any{"item_id": rice, "quantity": 3}, map[string]any{"item_id": garri, "quantity": 1}},
		"paid_how": "cash", "in_chat": true}, "Idempotency-Key", "s1")
	// Not from the chat: its diary line, as before.
	owner.must(201, "POST", "/v1/stock/sales", map[string]any{"lines": []any{map[string]any{"item_id": garri, "quantity": 1}}, "paid_how": "pos"}, "Idempotency-Key", "s2")
	if k := kinds(); len(k["sale"]) != 1 || len(k["diary"]) != 1 {
		t.Fatalf("after: %v", k)
	}

	// See the sale: one sale, for anyone who may read the sales.
	one := viewer.must(200, "GET", "/v1/stock/sales/"+sale["id"].(string), nil)
	if one["sale"].(map[string]any)["reference"] != sale["reference"] || one["business"] != "Mama Put Stores" || !strings.Contains(one["receipt_url"].(string), "/v1/sale-receipts/") {
		t.Fatalf("one sale: %v", one)
	}
	viewer.must(404, "GET", "/v1/stock/sales/0193a000-0000-7000-8000-000000000000", nil)
	viewer.must(404, "GET", "/v1/stock/sales/nope", nil)

	// The receipt: a plain page and its PDF, by the signed link alone.
	link := one["receipt_url"].(string)
	rel := link[strings.Index(link, "/v1/"):]
	fetch := func(path string) (int, string, []byte) {
		t.Helper()
		res, err := http.Get(w.base + path)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(res.Body)
		_ = res.Body.Close()
		return res.StatusCode, res.Header.Get("Content-Type"), b
	}
	st, ct, page := fetch(rel)
	for _, want := range []string{"Mama Put Stores", sale["reference"].(string), "3 bags Rice, 25kg bag", "₦48,000 each", "₦144,000", "₦182,000", "Cash", `href="`} {
		if !strings.Contains(string(page), want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	if st != 200 || !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("the page: %d %s", st, ct)
	}
	st, ct, pdf := fetch(rel + "/pdf")
	if st != 200 || ct != "application/pdf" || !bytes.HasPrefix(pdf, []byte("%PDF")) {
		t.Fatalf("the PDF: %d %s", st, ct)
	}
	// A changed link opens nothing.
	bad := rel[:len(rel)-1] + map[bool]string{true: "B", false: "A"}[strings.HasSuffix(rel, "A")]
	if st, _, _ := fetch(bad); st != 404 {
		t.Fatalf("a changed link: %d", st)
	}
	if st, _, _ := fetch(bad + "/pdf"); st != 404 {
		t.Fatalf("a changed link's PDF: %d", st)
	}
	if st, _, _ := fetch("/v1/sale-receipts/nothing"); st != 404 {
		t.Fatalf("no link: %d", st)
	}
	// Ninety days on, the link stops working.
	// (A sale is never changed: its guard is set aside to age it.)
	tx, err := w.env.DB.Admin.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `SET LOCAL session_replication_role = replica`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `UPDATE stock_sales SET sold_at = now() - interval '91 days' WHERE id = $1`, sale["id"]); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if st, _, _ := fetch(rel); st != 404 {
		t.Fatalf("an old link: %d", st)
	}
}
