package api_test

import (
	"context"
	"strings"
	"testing"
	"time"
)

// VC3 (docs/spec/build-plan-voice-more.md): an invoice of lines said in
// one sentence, each named as the product it is, the total read back;
// typed and by voice alike.
func TestInvoiceLinesSaid(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vc3.test")
	owner := g.owner
	owner.must(200, "POST", "/v1/stock/setup", nil)
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Cake", "quantity": 40, "unit": "piece", "price_kobo": 500000}, "Idempotency-Key", "cake")
	// Typed.
	if said := taskiemSays(t, owner, "invoice Bisi 2 cakes at 5,000 and delivery 1,500"); !strings.Contains(said, "What is Bisi's phone number or email?") {
		t.Fatalf("typed, who: %q", said)
	}
	if said := taskiemSays(t, owner, "08031234567"); !strings.Contains(said, "₦11,500") || !strings.Contains(said, "2 × Cake ₦5,000, Delivery ₦1,500") {
		t.Fatalf("typed, read back: %q", said)
	}
	if said := taskiemSays(t, owner, "yes"); !strings.Contains(said, "INV-0001") {
		t.Fatalf("typed, made: %q", said)
	}
	var lines int
	if err := g.w.env.DB.Admin.QueryRow(context.Background(), `SELECT jsonb_array_length(lines) FROM customer_invoices ORDER BY created_at DESC LIMIT 1`).Scan(&lines); err != nil || lines != 2 {
		t.Fatalf("lines on the invoice: %d %v", lines, err)
	}
	time.Sleep(3 * time.Second) // the chat's own pace
	// Said: Bisi known now, made and held for Send.
	v := g.say(t, owner, "invoice Bisi 3 cakes at 5,000 and delivery 2,000")
	if v["state"] != "held" || v["made_kind"] != "invoice" || !strings.Contains(v["line"].(string)+v["reason"].(string), "17,000") {
		t.Fatalf("said: %v", v)
	}
}
