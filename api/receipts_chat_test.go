package api_test

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
)

// On WhatsApp (docs/spec/invoices-and-money-log.md §6.7): when money lands
// in the account number the chat gave for an invoice, a message says it
// is paid, with the receipt's number and its link (nothing was sent
// before); a customer no chat reaches gets the receipt by SMS.
func TestReceiptsOnWhatsAppAndBySMS(t *testing.T) {
	w := newReachWorld(t)
	ctx := context.Background()
	inv := &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://" + reachFormHost, Messages: w.srv.Messages,
		Signal: w.env.Store.DeliverSignalOnce, Rails: &chatRails{}, Reach: w.srv.Reach, Chat: []string{"whatsapp", "telegram"}}
	inv.Answered = w.srv.InvoiceAnswered
	w.srv.Invoices = inv
	owner := w.tenant(t, "Ada Stores", "ada@ada.test")
	tenant := tenantIDNamed(t, w.world, "Ada Stores")

	pageURL, _ := owner.must(200, "GET", "/v1/reach", nil)["page_url"].(string)
	path := strings.TrimPrefix(pageURL, "https://"+reachFormHost)
	loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
	const chidi = "+2348039998888"
	w.whatsapp(t, chidi, loc.Query().Get("text"))
	x := owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Chidi Eze", "phone": "0803 999 8888"}, "amount_kobo": 2500000})
	owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", "send-chidi")
	w.tick(t)
	pay := w.graph.Last(t, chidi).Buttons[0].ID
	w.press(t, chidi, pay)
	if err := inv.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	var acc uuid.UUID
	var pid string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id, payment_id FROM customer_invoice_accounts WHERE invoice_id = $1`, x["id"]).Scan(&acc, &pid); err != nil {
		t.Fatal(err)
	}
	texts := w.texts(t)
	if err := inv.Received(ctx, tenant, uuid.MustParse(x["id"].(string)), invoicing.Received{PaymentID: pid, AmountKobo: 2500000, Connection: "paystack/main", Account: acc}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.srv.TellReceipts(ctx); err != nil {
		t.Fatal(err)
	}
	w.tick(t)
	msg := w.graph.Last(t, chidi)
	if !strings.Contains(msg.Text, "✓ Paid. We received ₦25,000 for invoice INV-0001 at ") || !strings.Contains(msg.Text, "Receipt RCT-") ||
		!strings.Contains(msg.Text, "View receipt: https://"+reachFormHost+"/r/") {
		t.Fatalf("the paid message: %+v", msg)
	}
	if w.texts(t) != texts {
		t.Fatal("an SMS as well, to a customer the chat reaches")
	}
	var queued int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM whatsapp_outbox WHERE tenant_id = $1 AND kind = 'receipt'`, tenant).Scan(&queued); err != nil || queued != 1 {
		t.Fatalf("queued %d: %v", queued, err)
	}

	// No chat reaches Efe: the receipt goes by SMS.
	y := owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Efe", "phone": "0803 111 2222"}, "amount_kobo": 500000})
	owner.must(200, "POST", "/v1/invoices/"+y["id"].(string)+"/send", nil, "Idempotency-Key", "send-efe")
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := inv.CountPayment(ctx, tx, tenant, y["id"].(string), invoicing.PaymentIn{AmountKobo: 500000, PaymentID: "cash-efe", How: "manual", By: "user:ada"})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	var sms int
	count := func() int {
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM platform_messages WHERE tenant_id = $1 AND channel = 'sms' AND dedup_key LIKE 'rct:%'`, tenant).Scan(&sms); err != nil {
			t.Fatal(err)
		}
		return sms
	}
	before := count()
	if _, err := w.srv.TellReceipts(ctx); err != nil {
		t.Fatal(err)
	}
	if count() != before+1 {
		t.Fatalf("the SMS receipt: %d then %d", before, sms)
	}
}
