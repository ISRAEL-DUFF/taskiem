package api_test

import (
	"bytes"
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/sender"
)

// A customer whose invoice was sent is told when it is amended and when it
// is voided, once each: by SMS and email, and on their chat app. A draft
// voided, the same amendment sent again and an invoice voided twice tell
// nobody; the reason is never said.
func TestInvoiceChangesTold(t *testing.T) {
	w := newReachWorld(t)
	ctx := context.Background()
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://" + reachFormHost, Messages: w.srv.Messages,
		Signal: w.env.Store.DeliverSignalOnce, Rails: &chatRails{}, Reach: w.srv.Reach, Chat: []string{"whatsapp", "telegram"}}
	owner := w.tenant(t, "Ada Stores", "ada@ada.test")
	tenant := tenantIDNamed(t, w.world, "Ada Stores")
	pageURL, _ := owner.must(200, "GET", "/v1/reach", nil)["page_url"].(string)
	loc, _ := url.Parse(w.page(t, strings.TrimPrefix(pageURL, "https://"+reachFormHost)+"/whatsapp", nil).Header().Get("Location"))
	const chidi = "+2348039998888"
	w.whatsapp(t, chidi, loc.Query().Get("text"))
	told := func(channel string) int {
		t.Helper()
		w.srv.WaitBackground()
		var n int
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM platform_messages WHERE tenant_id = $1 AND channel = $2 AND dedup_key LIKE 'inv-%'`, tenant, channel).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// A draft, voided: nobody has it.
	draft := owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Chidi Eze", "phone": "0803 999 8888"}, "amount_kobo": 100000})
	owner.must(200, "POST", "/v1/invoices/"+draft["id"].(string)+"/void", map[string]any{"reason": "Typed wrong"})

	x := owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Chidi Eze", "phone": "0803 999 8888", "email": "chidi@eze.test"}, "amount_kobo": 2500000})
	path := "/v1/invoices/" + x["id"].(string)
	owner.must(200, "POST", path+"/send", nil, "Idempotency-Key", "send-chidi")
	w.tick(t)
	if n := told("sms") + told("email"); n != 0 {
		t.Fatalf("told before anything changed: %d", n)
	}

	in := map[string]any{"kind": "discount", "description": "Late delivery", "amount_kobo": 500000, "reason": "They complained twice"}
	owner.must(201, "POST", path+"/amendments", in, "Idempotency-Key", "amend-1")
	owner.must(201, "POST", path+"/amendments", in, "Idempotency-Key", "amend-1")
	if s, e := told("sms"), told("email"); s != 1 || e != 1 {
		t.Fatalf("the change: %d SMS, %d emails", s, e)
	}
	text := w.lastSMS(t, tenant, "inv-amend:%")
	if !strings.Contains(text, "was changed. It is now ₦20,000, with ₦20,000 still to pay.") || !strings.Contains(text, "See it: https://"+reachFormHost+"/i/") || strings.Contains(text, "complained") {
		t.Fatalf("the change by SMS: %q", text)
	}
	w.tick(t)
	if msg := w.graph.Last(t, chidi); !strings.Contains(msg.Text, "It is now ₦20,000") || !strings.Contains(msg.Text, "/i/") {
		t.Fatalf("the change on WhatsApp: %+v", msg)
	}

	owner.must(200, "POST", path+"/void", map[string]any{"reason": "They complained again"})
	owner.must(200, "POST", path+"/void", map[string]any{"reason": "They complained again"})
	if s, e := told("sms"), told("email"); s != 2 || e != 2 {
		t.Fatalf("cancelled: %d SMS, %d emails", s, e)
	}
	if text = w.lastSMS(t, tenant, "inv-void:%"); !strings.Contains(text, "for ₦20,000 was cancelled. You do not need to pay it.") || strings.Contains(text, "complained") || strings.Contains(text, "https://") {
		t.Fatalf("cancelled by SMS: %q", text)
	}
	w.tick(t)
	if msg := w.graph.Last(t, chidi); !strings.Contains(msg.Text, "was cancelled") {
		t.Fatalf("cancelled on WhatsApp: %+v", msg)
	}
}

// Part paid, then voided: the customer is told to ask about what they
// paid; an amendment that what they paid covers says nothing is left.
func TestInvoiceChangesPartPaid(t *testing.T) {
	ctx := context.Background()
	w := newReachWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://" + reachFormHost, Messages: w.srv.Messages, Signal: w.env.Store.DeliverSignalOnce}
	owner := w.tenant(t, "Ada Stores", "ada@ada.test")
	tenant := tenantIDNamed(t, w.world, "Ada Stores")
	customer := map[string]any{"name": "Efe", "phone": "0803 111 2222"}
	sent := func(key string) string {
		x := owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": customer, "amount_kobo": 1000000}, "Idempotency-Key", key)
		owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", key+"-s")
		if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			_, err := w.srv.Invoices.CountPayment(ctx, tx, tenant, x["id"].(string), invoicing.PaymentIn{AmountKobo: 400000, PaymentID: "cash-" + key, How: "manual", By: "user:ada"})
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return "/v1/invoices/" + x["id"].(string)
	}
	a := sent("a")
	owner.must(201, "POST", a+"/amendments", map[string]any{"kind": "discount", "description": "Goodwill", "amount_kobo": 600000, "reason": "Late"})
	w.srv.WaitBackground()
	if text := w.lastSMS(t, tenant, "inv-amend:%"); !strings.Contains(text, "It is now ₦4,000, and nothing is left to pay.") {
		t.Fatalf("settled by the change: %q", text)
	}
	b := sent("b")
	owner.must(200, "POST", b+"/void", map[string]any{"reason": "Out of stock"})
	w.srv.WaitBackground()
	if text := w.lastSMS(t, tenant, "inv-void:%"); !strings.Contains(text, "You paid ₦4,000 on it: ask Ada Stores about that money.") {
		t.Fatalf("part paid, then cancelled: %q", text)
	}
}

// A person whose invoice is in their app chat reads the change there, not
// by SMS.
func TestInvoiceChangesInTheAppChat(t *testing.T) {
	w := newDoorShopWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce, Rails: &chatRails{}}
	tolu, _ := w.personIn(t, "+2348031110051")
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	x := w.owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Tolu", "phone": "+2348031110051"}, "amount_kobo": 1200000}, "Idempotency-Key", "pp-1")
	w.owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", "pp-s-1")
	tolu.must(201, "POST", "/v1/me/chats/"+chat+"/invoices/"+x["id"].(string)+"/declare", map[string]any{"amount_kobo": 1200000, "how": "cash", "client_id": "claim-1"})
	w.owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/void", map[string]any{"reason": "Twice"})
	w.srv.WaitBackground()
	told := 0
	for _, raw := range tolu.must(200, "GET", "/v1/me/chats/"+chat+"/messages", nil)["messages"].([]any) {
		if text, _ := raw.(map[string]any)["body"].(string); strings.Contains(text, x["number"].(string)+" for ₦12,000 was cancelled") {
			told++
		}
	}
	var sms int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM platform_messages WHERE dedup_key LIKE 'inv-%'`).Scan(&sms); err != nil || told != 1 || sms != 0 {
		t.Fatalf("in the chat %d, by SMS %d: %v", told, sms, err)
	}
}

// A linked business has a card on both sides and a notice, for an
// amendment and a void, and no Pay once voided.
func TestInvoiceChangesLinked(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	w.srv.AccountRails = &linkRails{}
	seller, buyer, sellerID, buyerID := linkedPair(t, w)
	x := seller.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Ada's Kitchen", "key": "link:" + buyerID}, "amount_kobo": 2500000}, "Idempotency-Key", "c-1")
	path, num := "/v1/invoices/"+x["id"].(string), x["number"].(string)
	seller.must(200, "POST", path+"/send", nil, "Idempotency-Key", "c-1-s")
	mirror := func() {
		t.Helper()
		if _, err := w.srv.LinkMirrorTick(ctx); err != nil {
			t.Fatal(err)
		}
		w.srv.WaitBackground()
	}
	mirror()
	card := func(tenant, event string, kobo int64) int {
		return claimRows(t, w, `SELECT count(*) FROM link_messages WHERE tenant_id = $1 AND card->>'event' = $2 AND card->>'reference' = $3 AND (card->>'amount_kobo')::bigint = $4`, tenant, event, num, kobo)
	}
	seller.must(201, "POST", path+"/amendments", map[string]any{"kind": "add", "description": "Delivery", "amount_kobo": 300000, "reason": "Forgot it"}, "Idempotency-Key", "am-1")
	mirror()
	if card(sellerID, "amended", 2800000) != 1 || card(buyerID, "amended", 2800000) != 1 {
		t.Fatal("no card of the change on both sides")
	}
	seller.must(200, "POST", path+"/void", map[string]any{"reason": "Twice"})
	mirror()
	if card(sellerID, "voided", 2800000) != 1 || card(buyerID, "voided", 2800000) != 1 {
		t.Fatal("no card of the void on both sides")
	}
	if n := claimRows(t, w, `SELECT count(*) FROM link_messages WHERE tenant_id = $1 AND card->>'note' LIKE '%Twice%'`, buyerID); n != 0 {
		t.Fatal("the buyer reads the reason")
	}
	bell := buyer.must(200, "GET", "/v1/notifications", nil)
	raw := strings.ToLower(string(jsonOf(t, bell)))
	if !strings.Contains(raw, "cancelled bill "+strings.ToLower(num)) {
		t.Fatalf("the buyer's bell: %s", raw)
	}
}
