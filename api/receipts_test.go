package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/receipts"
)

// receiptYear is this year's receipt numbers' (Lagos's year).
func receiptYear() int {
	l, err := time.LoadLocation("Africa/Lagos")
	if err != nil {
		l = time.FixedZone("WAT", 3600)
	}
	return time.Now().In(l).Year()
}

// cardsOf are the cards of a person's chat, by type, in order.
func cardsOf(t *testing.T, c *client, chat string) map[string][]map[string]any {
	t.Helper()
	out := map[string][]map[string]any{}
	for _, m := range c.must(200, "GET", "/v1/me/chats/"+chat+"/messages", nil)["messages"].([]any) {
		if card, ok := m.(map[string]any)["card"].(map[string]any); ok {
			out[card["type"].(string)] = append(out[card["type"].(string)], card)
		}
	}
	return out
}

// invoiceCard is the invoice card of inv among cards.
func invoiceCard(t *testing.T, cards map[string][]map[string]any, inv string) map[string]any {
	t.Helper()
	for _, c := range cards["invoice"] {
		if c["invoice_id"] == inv {
			return c
		}
	}
	t.Fatalf("no invoice card %s in %v", inv, cards["invoice"])
	return nil
}

// Pay in the chat, then a receipt (docs/spec/invoices-and-money-log.md
// §6.6), in a person's app chat with a business: the invoice card offers
// transfer and wallet and turns Paid, live; a receipt card follows for both
// copies, once, with its PDF and check page; the business's own chat says
// it came in. Paying from the wallet closes an open transfer number, and a
// transfer that still comes is kept as credit, with a credit note; a
// wallet payment that comes after a transfer is kept as credit too. An
// undone payment's receipt is voided, and the chat says so. An order paid
// by transfer from its card gets a receipt naming the order.
func TestReceiptsInTheAppChat(t *testing.T) {
	ctx := context.Background()
	w := newPay5World(t)
	// Payments into account numbers are kept in the money log, as served.
	w.srv.Invoices.MoneyLog = &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "owner@mamas.test", "bvn": "22212345678"})
	const phone = "+2348031152001"
	tolu, _ := w.walletPerson(t, phone, "Tolu Ade", true, true)
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	ref := w.order(t, tolu, chat)
	thread := w.owner.must(200, "POST", "/v1/customer-chats/app", map[string]any{"reference": ref})["id"].(string)
	sendCard := func(inv string) {
		w.owner.must(201, "POST", "/v1/customer-chats/"+thread+"/messages", map[string]any{"card": map[string]any{"type": "invoice", "invoice_id": inv}})
	}
	tell := func() int {
		t.Helper()
		n, err := w.srv.TellReceipts(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	account := func(inv string) (uuid.UUID, string) {
		var id uuid.UUID
		var pid string
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id, payment_id FROM customer_invoice_accounts WHERE invoice_id = $1 ORDER BY seq DESC LIMIT 1`, inv).Scan(&id, &pid); err != nil {
			t.Fatal(err)
		}
		return id, pid
	}
	year := receiptYear()

	// The invoice card offers both ways; a transfer pays it.
	inv := w.invoice(t, phone, 140000)
	sendCard(inv)
	c := invoiceCard(t, cardsOf(t, tolu, chat), inv)
	if ways := fmt.Sprint(c["ways_to_pay"]); ways != "[transfer wallet]" || c["status"] != "sent" || c["due_kobo"] != float64(140000) || c["pay_from_wallet"] != true {
		t.Fatalf("the invoice card: %v", c)
	}
	tpath := "/v1/me/chats/" + chat + "/invoices/" + inv + "/transfer"
	if got := tolu.must(200, "POST", tpath, map[string]any{}); got["state"] != "open" {
		t.Fatalf("the number: %v", got)
	}
	accID, pid := account(inv)
	if err := w.srv.Invoices.Received(ctx, w.biz, uuid.MustParse(inv), invoicing.Received{PaymentID: pid, AmountKobo: 140000, Connection: "paystack/main", Account: accID}); err != nil {
		t.Fatal(err)
	}
	if n := tell(); n != 1 {
		t.Fatalf("told %d (%d receipts, %d due)", n, w.count(t, `SELECT count(*) FROM customer_receipts`), w.count(t, `SELECT count(*) FROM taskiem_customer_docs_due(10)`))
	}
	if n := tell(); n != 0 {
		t.Fatalf("told again: %d", n)
	}
	cards := cardsOf(t, tolu, chat)
	if c := invoiceCard(t, cards, inv); c["status"] != "paid" || c["paid_kobo"] != float64(140000) || c["due_kobo"] != float64(0) || c["ways_to_pay"] != nil {
		t.Fatalf("the invoice card, paid: %v", c)
	}
	if len(cards["receipt"]) != 1 {
		t.Fatalf("receipt cards: %v", cards["receipt"])
	}
	rc := cards["receipt"][0]
	r := rc["receipt"].(map[string]any)
	number := fmt.Sprintf("RCT-%d-0001", year)
	if rc["status"] != "paid" || r["number"] != number || r["method"] != "transfer" || r["method_detail"] != "Wema Bank" || r["left_kobo"] != float64(0) ||
		r["invoice_id"] != inv || !strings.Contains(r["link"].(string), "/r/") {
		t.Fatalf("the receipt card: %v", rc)
	}
	// The business's copy, and its own Taskiem chat's line.
	var biz map[string]any
	for _, m := range w.owner.must(200, "GET", "/v1/customer-chats/"+thread+"/messages", nil)["messages"].([]any) {
		if card, ok := m.(map[string]any)["card"].(map[string]any); ok && card["type"] == "receipt" {
			biz = card
		}
		if card, ok := m.(map[string]any)["card"].(map[string]any); ok && card["type"] == "invoice" && card["invoice_id"] == inv && card["status"] != "paid" {
			t.Errorf("the business's invoice card is not paid: %v", card)
		}
	}
	if biz == nil || biz["receipt"].(map[string]any)["number"] != number {
		t.Fatalf("the business's receipt card: %v", biz)
	}
	if n := w.count(t, `SELECT count(*) FROM chat_history WHERE tenant_id = $1 AND kind = 'customer_receipt'`, w.biz); n != 1 {
		t.Fatalf("the Taskiem chat's lines: %d", n)
	}
	// Its PDF, for the person and the business; another person sees none.
	id := r["id"].(string)
	for _, get := range []func() (int, string){
		func() (int, string) {
			st, _, b := tolu.rawGet(t, "/v1/me/chats/"+chat+"/receipts/"+id+"/pdf")
			return st, b
		},
		func() (int, string) { st, _, b := w.owner.rawGet(t, "/v1/receipts/"+number+"/pdf"); return st, b },
	} {
		if st, body := get(); st != 200 || !strings.HasPrefix(body, "%PDF") {
			t.Fatalf("the PDF: %d %.80s", st, body)
		}
	}
	if got := w.owner.must(200, "GET", "/v1/invoices/"+inv+"/receipts", nil); len(got["receipts"].([]any)) != 1 {
		t.Fatalf("the invoice's receipts: %v", got)
	}
	ola, _ := w.walletPerson(t, "+2348031152002", "Ola Bello", true, false)
	olaChat := ola.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	ola.must(404, "GET", "/v1/me/chats/"+olaChat+"/receipts/"+id, nil)
	// The check page's answer, by the token in the link; a guess finds none.
	token := r["link"].(string)[strings.Index(r["link"].(string), "/r/")+3:]
	var kind, num string
	var voided bool
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT kind, number, voided FROM taskiem_public_receipt($1)`, receipts.TokenHash(token)).Scan(&kind, &num, &voided); err != nil ||
		kind != "receipt" || num != number || voided {
		t.Fatalf("the check page: %s %s %v %v", kind, num, voided, err)
	}
	if n := w.count(t, `SELECT count(*) FROM taskiem_public_receipt($1)`, receipts.TokenHash(token+"x")); n != 0 {
		t.Fatal("a guessed token found a receipt")
	}

	// Paying from the wallet closes the open number; a transfer into it
	// that still comes is kept as credit, with a credit note.
	inv2 := w.invoice(t, phone, 90000)
	sendCard(inv2)
	tpath2 := "/v1/me/chats/" + chat + "/invoices/" + inv2 + "/transfer"
	tolu.must(200, "POST", tpath2, map[string]any{})
	x := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"invoice": map[string]any{"chat_id": chat, "invoice_id": inv2}})["payment"].(map[string]any)
	if p := w.pay(t, tolu, x["id"].(string)); p["status"] != "paid" {
		t.Fatalf("paid from the wallet: %v", p)
	}
	if got := tolu.must(200, "GET", tpath2, nil); got["state"] != "closed" || got["closed_by"] != "wallet" {
		t.Fatalf("the number, closed: %v", got)
	}
	accID2, pid2 := account(inv2)
	if err := w.srv.Invoices.Received(ctx, w.biz, uuid.MustParse(inv2), invoicing.Received{PaymentID: pid2, AmountKobo: 90000, Connection: "paystack/main", Account: accID2}); err != nil {
		t.Fatal(err)
	}
	tell()
	cards = cardsOf(t, tolu, chat)
	if len(cards["receipt"]) != 2 || cards["receipt"][1]["receipt"].(map[string]any)["method"] != "wallet" {
		t.Fatalf("the wallet's receipt: %v", cards["receipt"])
	}
	if len(cards["credit"]) != 1 {
		t.Fatalf("credit cards: %v", cards["credit"])
	}
	cc := cards["credit"][0]
	if cr := cc["credit"].(map[string]any); cr["reason"] != "paid_twice" || cr["amount_kobo"] != float64(90000) || !strings.HasPrefix(cr["number"].(string), fmt.Sprintf("CRN-%d-", year)) ||
		!strings.Contains(cc["line"].(string), "also arrived") || !strings.Contains(cc["line"].(string), "ask them for a refund here") {
		t.Fatalf("the credit card: %v", cc)
	}
	tolu.must(200, "GET", "/v1/me/chats/"+chat+"/credit-notes/"+cc["credit"].(map[string]any)["id"].(string), nil)

	// That credit pays the next invoice sent: a receipt saying so.
	inv3 := w.invoice(t, phone, 60000)
	if n := w.count(t, `SELECT count(*) FROM customer_receipts WHERE invoice_id = $1 AND method = 'credit' AND amount_kobo = 60000 AND left_kobo = 0`, inv3); n != 1 {
		t.Fatalf("paid by the credit: %d", n)
	}

	// A wallet payment that comes after a transfer paid the invoice: kept
	// as credit too (Taskiem cannot send it back to the wallet itself).
	inv4 := w.invoice(t, phone, 100000) // ₦300 of credit is left: ₦700 due
	sendCard(inv4)
	tolu.must(200, "POST", "/v1/me/chats/"+chat+"/invoices/"+inv4+"/transfer", map[string]any{})
	y := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"invoice": map[string]any{"chat_id": chat, "invoice_id": inv4}})["payment"].(map[string]any)
	tolu.must(202, "POST", "/v1/me/payments/"+y["id"].(string)+"/confirm", map[string]any{"pin": fpPin})
	accID4, pid4 := account(inv4)
	if err := w.srv.Invoices.Received(ctx, w.biz, uuid.MustParse(inv4), invoicing.Received{PaymentID: pid4, AmountKobo: 70000, Connection: "paystack/main", Account: accID4}); err != nil {
		t.Fatal(err)
	}
	w.env.Drain(t)
	if out := w.one(t, `SELECT outcome FROM you_pays WHERE payment_id = $1`, y["id"]); out != "credit" {
		t.Fatalf("the wallet's second payment: %v", out)
	}
	if n := w.count(t, `SELECT count(*) FROM customer_credit_notes WHERE invoice_id = $1 AND reason = 'wallet_after_paid' AND amount_kobo = 70000`, inv4); n != 1 {
		t.Fatalf("its credit note: %d", n)
	}
	tell()
	found := false
	for _, c := range cardsOf(t, tolu, chat)["credit"] {
		if strings.Contains(c["line"].(string), "Your wallet payment of ₦700") {
			found = true
		}
	}
	if !found {
		t.Fatal("the wallet's credit not said")
	}

	// Undone: the receipt is voided and the chat says so.
	var part string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM customer_invoice_payments WHERE invoice_id = $1 AND undoes IS NULL`, inv).Scan(&part); err != nil {
		t.Fatal(err)
	}
	w.owner.must(200, "POST", "/v1/invoices/"+inv+"/payments/"+part+"/undo", nil)
	tell()
	cards = cardsOf(t, tolu, chat)
	voidedCards := 0
	for _, c := range cards["receipt"] {
		if c["receipt"].(map[string]any)["number"] == number && c["status"] == "voided" {
			voidedCards++
		}
	}
	if voidedCards != 2 { // the receipt's card, read live, and the voiding's
		t.Fatalf("voided cards: %d in %v", voidedCards, cards["receipt"])
	}
	if c := invoiceCard(t, cards, inv); c["status"] == "paid" {
		t.Fatalf("an undone invoice still paid: %v", c)
	}

	// An order paid by transfer from its card: its own receipt.
	opath := "/v1/me/chats/" + chat + "/orders/" + ref + "/transfer"
	if got := tolu.must(200, "GET", opath, nil); got["state"] != "none" || got["order"] != ref || got["due_kobo"] != float64(450000) {
		t.Fatalf("the order's number, before: %v", got)
	}
	if got := tolu.must(200, "POST", opath, map[string]any{}); got["state"] != "open" || got["amount_kobo"] != float64(450000) {
		t.Fatalf("the order's number: %v", got)
	}
	ola.must(404, "GET", "/v1/me/chats/"+olaChat+"/orders/"+ref+"/transfer", nil)
	var orderID, oacc uuid.UUID
	var opid string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT o.id, a.id, a.payment_id FROM storefront_orders o JOIN customer_invoice_accounts a ON a.order_id = o.id
		WHERE o.tenant_id = $1 AND o.reference = $2`, w.biz, ref).Scan(&orderID, &oacc, &opid); err != nil {
		t.Fatal(err)
	}
	if err := w.srv.Orders.TransferReceived(ctx, w.biz, orderID, opid, "paystack/main", 450000, oacc); err != nil {
		t.Fatal(err)
	}
	tell()
	var or map[string]any
	for _, c := range cardsOf(t, tolu, chat)["receipt"] {
		if rr := c["receipt"].(map[string]any); rr["order_reference"] == ref {
			or = rr
		}
	}
	if or == nil || or["method"] != "transfer" || or["amount_kobo"] != float64(450000) || or["left_kobo"] != float64(0) {
		t.Fatalf("the order's receipt: %v", or)
	}
	if got := tolu.must(200, "GET", opath, nil); got["state"] != "paid" {
		t.Fatalf("the order's number, paid: %v", got)
	}
	for _, c := range cardsOf(t, tolu, chat)["order"] {
		if c["reference"] == ref && (c["paid_kobo"] != float64(450000) || c["ways_to_pay"] != nil) {
			t.Fatalf("the order card, paid: %v", c)
		}
	}
}
