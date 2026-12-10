package api_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// A sale's receipt (docs/spec/counter.md §7; C2): what was sold and paid,
// the change and who sold it; a PDF in a till roll's shape; a signed link
// that shows the receipt and nothing else, to anyone; sent to a buyer's
// number once, the number kept only in the message and masked in the audit.
func TestSaleReceipt(t *testing.T) {
	ctx := context.Background()
	w := newTablesWorld(t)
	withStock(w.world)
	w.srv.ChatSigner = whatsapp.Signer{Key: bytes.Repeat([]byte{7}, 32)}
	w.srv.PublicURL = "https://app.taskiem.test"
	w.srv.Messages = &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}
	owner := w.tenant(t, "Ada's Supermarket", "ada@super.test")
	cashier := addMember(t, w.world, owner, "chi", "cashier")
	viewer := addMember(t, w.world, owner, "vic", "viewer")
	other := w.tenant(t, "Bayo Stores", "bayo@stores.test")
	owner.must(200, "POST", "/v1/stock/setup", nil)
	item := func(name string, price int) string {
		return owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": name, "quantity": 20, "price_kobo": price}, "Idempotency-Key", "add-"+name)["item"].(map[string]any)["id"].(string)
	}
	indomie, milk := item("Indomie", 25000), item("Milk", 70000)
	sale := cashier.must(201, "POST", "/v1/stock/sales", map[string]any{"lines": []any{map[string]any{"item_id": indomie, "quantity": 2}, map[string]any{"item_id": milk, "quantity": 1}},
		"paid_how": "cash", "via": "counter", "tendered_kobo": 200000}, "Idempotency-Key", "r1")["sale"].(map[string]any)
	id := sale["id"].(string)

	// The receipt, for anyone who may see sales; not another business's.
	got := viewer.must(200, "GET", "/v1/stock/sales/"+id+"/receipt", nil)
	rc := got["receipt"].(map[string]any)
	if rc["business"] != "Ada's Supermarket" || rc["reference"] != sale["reference"] || rc["amount_kobo"] != float64(120000) || rc["paid"] != "paid" ||
		rc["tendered_kobo"] != float64(200000) || rc["change_kobo"] != float64(80000) || len(rc["lines"].([]any)) != 2 {
		t.Fatalf("the receipt: %v", rc)
	}
	link := got["url"].(string)
	if !strings.HasPrefix(link, "https://app.taskiem.test/receipt/") {
		t.Fatalf("the link: %s", link)
	}
	other.must(404, "GET", "/v1/stock/sales/"+id+"/receipt", nil)
	other.must(404, "POST", "/v1/stock/sales/"+id+"/receipt/send", map[string]any{"phone": "08031234567", "how": "sms"})

	// By its link alone, with no session: the receipt and its PDF, and
	// nothing for a link changed by a letter.
	token := strings.TrimPrefix(link, "https://app.taskiem.test/receipt/")
	anyone := &client{t: t, base: owner.base}
	open := anyone.must(200, "GET", "/v1/sale-receipts/"+token, nil)
	if pub := open["receipt"].(map[string]any); pub["reference"] != sale["reference"] || pub["amount_kobo"] != float64(120000) {
		t.Fatalf("by its link: %v", open)
	}
	if keys := len(open); keys != 2 {
		t.Fatalf("the link answers the receipt and its PDF only: %v", open)
	}
	// A letter of its signature changed, whatever the letter was.
	other1 := "A"
	if token[len(token)-5] == 'A' {
		other1 = "B"
	}
	anyone.must(404, "GET", "/v1/sale-receipts/"+token[:len(token)-5]+other1+token[len(token)-4:], nil)
	anyone.must(404, "GET", "/v1/sale-receipts/nonsense", nil)
	res, err := http.Get(owner.base + open["pdf"].(string))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "application/pdf" || !bytes.HasPrefix(body, []byte("%PDF-")) {
		t.Fatalf("the PDF: %d %s", res.StatusCode, res.Header.Get("Content-Type"))
	}
	// A till roll: 80 mm wide, and no longer than the sale needs.
	if !bytes.Contains(body, []byte("/MediaBox [0 0 226.77 ")) {
		t.Fatalf("the PDF is not a till roll's width")
	}

	// Sent by text once to a number; a viewer may not; a number that is
	// none is refused; WhatsApp sends nothing and answers a link to open.
	viewer.must(403, "POST", "/v1/stock/sales/"+id+"/receipt/send", map[string]any{"phone": "08031234567", "how": "sms"})
	cashier.must(400, "POST", "/v1/stock/sales/"+id+"/receipt/send", map[string]any{"phone": "12", "how": "sms"})
	cashier.must(400, "POST", "/v1/stock/sales/"+id+"/receipt/send", map[string]any{"phone": "08031234567", "how": "email"})
	sent := cashier.must(200, "POST", "/v1/stock/sales/"+id+"/receipt/send", map[string]any{"phone": "0803 123 4567", "how": "sms"})
	if sent["sent"] != "sms" || strings.Contains(toJSON(sent), "8031234567") {
		t.Fatalf("sent: %v", sent)
	}
	cashier.must(200, "POST", "/v1/stock/sales/"+id+"/receipt/send", map[string]any{"phone": "+2348031234567", "how": "sms"})
	var texts int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM platform_messages WHERE channel = 'sms' AND dedup_key LIKE 'sale-receipt:%'`).Scan(&texts); err != nil || texts != 1 {
		t.Fatalf("texts queued: %d, %v", texts, err)
	}
	wa := cashier.must(200, "POST", "/v1/stock/sales/"+id+"/receipt/send", map[string]any{"phone": "08031234567", "how": "whatsapp"})
	if open := wa["open"].(string); !strings.HasPrefix(open, "https://wa.me/2348031234567?text=") || !strings.Contains(open, "app.taskiem.test%2Freceipt%2F") {
		t.Fatalf("whatsapp: %v", wa)
	}
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM platform_messages WHERE dedup_key LIKE 'sale-receipt:%'`).Scan(&texts); err != nil || texts != 1 {
		t.Fatalf("whatsapp queued something: %d", texts)
	}
	if audit := toJSON(owner.must(200, "GET", "/v1/audit", nil)); !strings.Contains(audit, "stock.receipt_send") || strings.Contains(audit, "8031234567") {
		t.Fatalf("the audit: sends recorded, the number masked: %s", audit)
	}

	// A transfer not yet seen says so; credit is to be paid.
	waiting := cashier.must(201, "POST", "/v1/stock/sales", map[string]any{"lines": []any{map[string]any{"item_id": milk, "quantity": 1}}, "paid_how": "transfer", "via": "counter"}, "Idempotency-Key", "r2")["sale"].(map[string]any)
	if rc := viewer.must(200, "GET", "/v1/stock/sales/"+waiting["id"].(string)+"/receipt", nil)["receipt"].(map[string]any); rc["paid"] != "waiting" || rc["tendered_kobo"] != nil {
		t.Fatalf("a waiting sale's receipt: %v", rc)
	}
}
