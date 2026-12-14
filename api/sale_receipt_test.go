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

// A sale's receipt from the counter (docs/spec/counter.md §7; C2): the Sale
// card's receipt says what the buyer gave and the change; its link is sent
// to a buyer's number once, the number kept only in the message and masked
// in the audit; WhatsApp sends nothing and answers a link to open.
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

	// The receipt's link is the Sale card's (stock_sale_card.go): one receipt,
	// with what the buyer gave and the change when the counter said.
	one := viewer.must(200, "GET", "/v1/stock/sales/"+id, nil)
	link := one["receipt_url"].(string)
	if !strings.HasPrefix(link, "https://app.taskiem.test/v1/sale-receipts/") {
		t.Fatalf("the link: %s", link)
	}
	other.must(404, "POST", "/v1/stock/sales/"+id+"/receipt/send", map[string]any{"phone": "08031234567", "how": "sms"})
	res, err := http.Get(owner.base + strings.TrimPrefix(link, "https://app.taskiem.test"))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	page := string(body)
	if res.StatusCode != 200 || !strings.Contains(page, "Given") || !strings.Contains(page, "₦2,000") || !strings.Contains(page, "Change") || !strings.Contains(page, "₦800") {
		t.Fatalf("the receipt's page: %d %s", res.StatusCode, page)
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
	if open := wa["open"].(string); !strings.HasPrefix(open, "https://wa.me/2348031234567?text=") || !strings.Contains(open, "app.taskiem.test%2Fv1%2Fsale-receipts%2F") {
		t.Fatalf("whatsapp: %v", wa)
	}
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM platform_messages WHERE dedup_key LIKE 'sale-receipt:%'`).Scan(&texts); err != nil || texts != 1 {
		t.Fatalf("whatsapp queued something: %d", texts)
	}
	if audit := toJSON(owner.must(200, "GET", "/v1/audit", nil)); !strings.Contains(audit, "stock.receipt_send") || strings.Contains(audit, "8031234567") {
		t.Fatalf("the audit: sends recorded, the number masked: %s", audit)
	}

	// A sale with nothing given says no change: the page has neither line.
	waiting := cashier.must(201, "POST", "/v1/stock/sales", map[string]any{"lines": []any{map[string]any{"item_id": milk, "quantity": 1}}, "paid_how": "transfer", "via": "counter"}, "Idempotency-Key", "r2")["sale"].(map[string]any)
	wlink := viewer.must(200, "GET", "/v1/stock/sales/"+waiting["id"].(string), nil)["receipt_url"].(string)
	res, err = http.Get(owner.base + strings.TrimPrefix(wlink, "https://app.taskiem.test"))
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(res.Body)
	_ = res.Body.Close()
	if strings.Contains(string(body), "Change") {
		t.Fatalf("a transfer's receipt says no change: %s", body)
	}
}
