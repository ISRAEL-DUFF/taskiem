package api_test

import (
	"context"
	"strings"
	"testing"
	"time"
)

// A shift is counted from the last handover, whoever's it was: the second
// shift manager of a day answers for their own cash only, a sale is in
// exactly one shift, and a wrong count is put right by counting again.
func TestHandoverSinceTheLast(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	owner.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	owner.must(200, "POST", "/v1/stock/setup", nil)
	rice := owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 900, "unit": "bag", "price_kobo": 100000},
		"Idempotency-Key", "r")["item"].(map[string]any)["id"].(string)
	sam := addMember(t, w.world, owner, "sam", "shift_manager")
	bola := addMember(t, w.world, owner, "bola", "shift_manager")
	key := 0
	sell := func(bags int, how string) string {
		t.Helper()
		key++
		return owner.must(201, "POST", "/v1/stock/sales", map[string]any{"lines": []any{map[string]any{"item_id": rice, "quantity": bags}}, "paid_how": how},
			"Idempotency-Key", "s"+string(rune('a'+key)))["sale"].(map[string]any)["id"].(string)
	}
	shift := func(c *client) (cash, count float64, h map[string]any) {
		t.Helper()
		h = c.must(200, "GET", "/v1/chat-handover", nil)
		s := h["sales"].(map[string]any)
		return s["by_how"].(map[string]any)["cash"].(float64), s["count"].(float64), h
	}
	over := func(c *client, body map[string]any) string {
		t.Helper()
		time.Sleep(3 * time.Millisecond) // a sale's moment is kept to the millisecond
		words := c.must(200, "POST", "/v1/chat-handover", body)["words"].(string)
		time.Sleep(3 * time.Millisecond)
		return words
	}
	id := func(c *client) string {
		return c.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"].(string)
	}

	// Before the first: today's.
	sell(5, "cash")
	sell(2, "pos")
	if cash, n, h := shift(sam); cash != 500000 || n != 2 || h["since"] != nil || h["replaces"] != nil {
		t.Fatalf("the first shift: %v", h)
	}
	if r := over(sam, map[string]any{"cash_counted_kobo": 500000}); !strings.Contains(r, "Sold ₦7,000 in 2 sales today") || !strings.Contains(r, "as sold") {
		t.Fatalf("the first handover: %q", r)
	}

	// The second of the day answers for what was sold after it only.
	if cash, n, h := shift(bola); cash != 0 || n != 0 || h["since"] == nil || h["replaces"] != nil {
		t.Fatalf("a new shift: %v", h)
	}
	sell(3, "cash")
	if r := over(bola, map[string]any{"cash_counted_kobo": 200000}); !strings.Contains(r, "Sold ₦3,000 in 1 sale since the last handover, ") ||
		!strings.Contains(r, "Cash counted: ₦2,000, ₦1,000 short of the ₦3,000 sold") {
		t.Fatalf("the second handover: %q", r)
	}

	// Counted wrong: the same person again, a moment later, replaces it,
	// with what was sold since.
	sell(1, "cash")
	if cash, _, h := shift(bola); cash != 400000 || h["replaces"] == nil || h["since"] == nil {
		t.Fatalf("counting again: %v", h)
	}
	if cash, _, h := shift(sam); cash != 100000 || h["replaces"] != nil {
		t.Fatalf("somebody else's is a new shift: %v", h)
	}
	if r := over(bola, map[string]any{"cash_counted_kobo": 400000}); !strings.Contains(r, "bola counted again. This replaces the handover of ") || !strings.Contains(r, "as sold") {
		t.Fatalf("counted again: %q", r)
	}
	f := owner.must(200, "GET", "/v1/staff/"+id(bola)+"/figures?period=day", nil)
	if hs := f["handovers"].([]any); len(hs) != 1 || hs[0].(map[string]any)["diff_kobo"] != float64(0) {
		t.Fatalf("the last count only is kept: %v", f["handovers"])
	}

	// A sale put in late, dated before the last handover, is not lost; one
	// undone is not counted.
	late := sell(4, "cash")
	ctx := context.Background()
	if _, err := w.env.DB.Admin.Exec(ctx, `ALTER TABLE stock_sales DISABLE TRIGGER USER`); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE stock_sales SET sold_at = now() - interval '2 days' WHERE id = $1`, late); err != nil {
		t.Fatal(err)
	}
	owner.must(200, "POST", "/v1/stock/sales/"+sell(6, "cash")+"/undo", nil)
	if cash, n, h := shift(sam); cash != 400000 || n != 1 {
		t.Fatalf("a late sale: %v", h)
	}
	// Not counted: said, as nobody will count it after.
	if r := over(sam, map[string]any{"note": "No time"}); !strings.Contains(r, "The cash was not counted") {
		t.Fatalf("no count: %q", r)
	}

	// Yesterday's handover: a night shift has all it sold, past midnight;
	// and after half an hour their own next one is a new shift.
	if _, err := w.env.DB.Admin.Exec(ctx, `ALTER TABLE audit_log DISABLE TRIGGER USER`); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE audit_log SET at = at - interval '26 hours', detail = detail || jsonb_build_object('to', (detail->>'to')::timestamptz - interval '26 hours', 'from', (detail->>'from')::timestamptz - interval '26 hours')
		WHERE action = 'chat.handover'`); err != nil {
		t.Fatal(err)
	}
	if cash, n, h := shift(sam); cash != 1300000 || n != 5 || h["replaces"] != nil {
		t.Fatalf("since yesterday's: %v", h)
	}
}
