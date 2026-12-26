package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/receipts"
)

// Sales between two parties, after review (docs/spec/invoices-and-money-log.md
// §6.7, §6.8): the server's fixes.

// orderCard is the order card of ref among a page of messages.
func orderCard(t *testing.T, page map[string]any, ref string) map[string]any {
	t.Helper()
	for _, m := range page["messages"].([]any) {
		if c, ok := m.(map[string]any)["card"].(map[string]any); ok && (c["type"] == "order" || c["type"] == "pay") && c["reference"] == ref {
			return c
		}
	}
	t.Fatalf("no card of %s in %v", ref, page["messages"])
	return nil
}

// An order invoiced is paid through its invoice, never on its own: its
// open account number is closed (invoiced) as the invoice is sent, its
// cards on both sides say "Invoiced as INV-…" with no way to pay of their
// own, a number for it and paying it from the wallet are refused (409,
// pointing to the invoice). Made and not sent ("Invoice this order" with
// send false, or a send that failed), it is not yet invoiced: its sale
// shows the invoice as not sent and offers Send; asked again, that same
// invoice is sent, never a second one made.
func TestInvoicedOrderIsPaidThroughItsInvoice(t *testing.T) {
	ctx := context.Background()
	w := newPay5World(t)
	const phone = "+2348031152131"
	tolu, _ := w.walletPerson(t, phone, "Tolu Ade", true, true)
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	ref := w.order(t, tolu, chat)
	w.exec(t, `UPDATE storefront_orders SET status = 'accepted', payment = 'after_accept', decided_at = now(), decided_by = 'user:owner'
		WHERE tenant_id = $1 AND reference = $2`, w.biz, ref)
	transfer := "/v1/me/chats/" + chat + "/orders/" + ref + "/transfer"
	// Payable on its own now: a number, both ways on its card.
	tolu.must(200, "POST", transfer, map[string]any{})
	if c := orderCard(t, tolu.must(200, "GET", "/v1/me/chats/"+chat+"/messages", nil), ref); c["invoice"] != nil || c["ways_to_pay"] == nil {
		t.Fatalf("the order's card before invoicing: %v", c)
	}
	thread := w.owner.must(200, "POST", "/v1/customer-chats/app", map[string]any{"reference": ref})["id"].(string)
	base := "/v1/customer-chats/" + thread + "/sales"

	// Made, not sent: not invoiced yet; the sale shows it not sent, with Send.
	made := w.owner.must(201, "POST", "/v1/storefront/orders/"+ref+"/invoice", map[string]any{"send": false})
	draft := made["invoice"].(map[string]any)
	if made["sent"] != false || draft["status"] != "draft" {
		t.Fatalf("made, not sent: %v", made)
	}
	if c := orderCard(t, tolu.must(200, "GET", "/v1/me/chats/"+chat+"/messages", nil), ref); c["invoice"] != nil || c["ways_to_pay"] == nil {
		t.Fatalf("a draft invoices the order: %v", c)
	}
	// Orders on You: a draft does not invoice the order either.
	onYou := func() map[string]any {
		t.Helper()
		for _, o := range tolu.must(200, "GET", "/v1/me/orders", nil)["orders"].([]any) {
			if o.(map[string]any)["reference"] == ref {
				return o.(map[string]any)
			}
		}
		t.Fatalf("%s not on Orders on You", ref)
		return nil
	}
	if o := onYou(); o["invoice"] != nil || o["pay"] != true {
		t.Fatalf("a draft invoices the order on Orders on You: %v", o)
	}
	sale := saleRow(t, w.owner.must(200, "GET", base, nil), ref)
	page := w.owner.must(200, "GET", base+"/"+sale["id"].(string), nil)
	is := stepsOf(page, "invoice")
	a := page["actions"].(map[string]any)
	if len(is) != 1 || is[0]["state"] != "not_sent" || page["invoiced"] != false || a["send"] == nil || a["remind"] != nil || a["invoice_order"] != nil ||
		a["send"].(map[string]any)["invoice_id"] != draft["id"] {
		t.Fatalf("the sale with its invoice not sent: %v", page)
	}
	// The person sees no draft.
	if theirs := tolu.must(200, "GET", "/v1/me/chats/"+chat+"/sales", nil); strings.Contains(fmt.Sprint(theirs), draft["number"].(string)) {
		t.Fatalf("the person sees a draft: %v", theirs)
	}
	// A send that fails answers the invoice all the same, not sent.
	msgs := w.srv.Invoices.Messages
	w.srv.Invoices.Messages = nil
	again := w.owner.must(200, "POST", "/v1/storefront/orders/"+ref+"/invoice", nil)
	w.srv.Invoices.Messages = msgs
	if again["sent"] != false || again["problem"] == nil || again["invoice"].(map[string]any)["id"] != draft["id"] {
		t.Fatalf("a send that failed: %v", again)
	}
	// Asked again: that invoice, sent; never a second.
	sent := w.owner.must(200, "POST", "/v1/storefront/orders/"+ref+"/invoice", nil)
	inv := sent["invoice"].(map[string]any)
	if sent["sent"] != true || inv["id"] != draft["id"] || inv["status"] != "sent" {
		t.Fatalf("sent at last: %v", sent)
	}
	if n := w.count(t, `SELECT count(*) FROM customer_invoices WHERE tenant_id = $1 AND order_id = (SELECT id FROM storefront_orders WHERE reference = $2)`, w.biz, ref); n != 1 {
		t.Fatalf("invoices of the order: %d", n)
	}
	w.owner.must(409, "POST", "/v1/storefront/orders/"+ref+"/invoice", nil)
	page = w.owner.must(200, "GET", base+"/"+sale["id"].(string), nil)
	if a := page["actions"].(map[string]any); a["remind"] == nil || a["send"] != nil || page["invoiced"] != true {
		t.Fatalf("the sale once sent: %v", page)
	}

	// Invoiced: its number closed, as invoiced.
	if by := w.one(t, `SELECT closed_by FROM customer_invoice_accounts WHERE order_id = (SELECT id FROM storefront_orders WHERE reference = $1)`, ref); by != "invoiced" {
		t.Fatalf("the order's number: closed by %v", by)
	}
	got := tolu.must(200, "GET", transfer, nil)
	if got["state"] != "closed" || got["closed_by"] != "invoiced" || got["pay_from_wallet"] != false ||
		got["invoiced_as"].(map[string]any)["number"] != inv["number"] {
		t.Fatalf("the order's number once invoiced: %v", got)
	}
	// Its cards, both sides: invoiced, no way to pay of its own.
	c := orderCard(t, tolu.must(200, "GET", "/v1/me/chats/"+chat+"/messages", nil), ref)
	if c["ways_to_pay"] != nil || c["pay_from_wallet"] == true || c["invoice"].(map[string]any)["number"] != inv["number"] ||
		c["invoice"].(map[string]any)["status"] != "sent" {
		t.Fatalf("the person's card: %v", c)
	}
	if c := orderCard(t, w.owner.must(200, "GET", "/v1/customer-chats/"+thread+"/messages", nil), ref); c["invoice"].(map[string]any)["id"] != inv["id"] {
		t.Fatalf("the business's card: %v", c)
	}
	// Refused: a number for the order, paying it from the wallet.
	if e := tolu.must(409, "POST", transfer, map[string]any{}); !strings.Contains(e["error"].(string), inv["number"].(string)) {
		t.Fatalf("a number for an invoiced order: %v", e)
	}
	if st, e := tolu.do("POST", "/v1/me/payments", w.orderBody(ref)); st != 409 || e["code"] != "invoiced" {
		t.Fatalf("paying an invoiced order from the wallet: %d %v", st, e)
	}
	// "Your orders with" and the order's own page on You: no Pay, its
	// invoice named; neither pay link handed out.
	var listed map[string]any
	for _, o := range tolu.must(200, "GET", "/v1/me/chats/"+chat+"/orders", nil)["orders"].([]any) {
		if o.(map[string]any)["reference"] == ref {
			listed = o.(map[string]any)
		}
	}
	if listed == nil || listed["pay"] != false || listed["pay_from_wallet"] == true || listed["invoice"].(map[string]any)["number"] != inv["number"] {
		t.Fatalf("the order in Your orders with: %v", listed)
	}
	if e := tolu.must(409, "GET", "/v1/me/chats/"+chat+"/orders/"+ref+"/pay", nil); !strings.Contains(e["error"].(string), inv["number"].(string)) {
		t.Fatalf("a pay link for an invoiced order, in the chat: %v", e)
	}
	mine := "/v1/me/orders/" + w.biz.String() + "/" + ref
	if d := tolu.must(200, "GET", mine, nil); d["pay"] != false || d["pay_from_wallet"] == true || d["invoice"].(map[string]any)["id"] != inv["id"] {
		t.Fatalf("the order's page on You: %v", d)
	}
	if e := tolu.must(409, "GET", mine+"/pay", nil); !strings.Contains(e["error"].(string), inv["number"].(string)) {
		t.Fatalf("a pay link for an invoiced order, on You: %v", e)
	}
	// Orders on You: its invoice named, no Pay of its own.
	if o := onYou(); o["pay"] != false || o["pay_from_wallet"] == true || o["invoice"].(map[string]any)["number"] != inv["number"] ||
		o["invoice"].(map[string]any)["id"] != inv["id"] || o["invoice"].(map[string]any)["status"] != "sent" {
		t.Fatalf("the order on Orders on You: %v", o)
	}
	// Any way a number is asked for: refused by the engine too.
	var orderID uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM storefront_orders WHERE reference = $1`, ref).Scan(&orderID); err != nil {
		t.Fatal(err)
	}
	if _, err := w.srv.Invoices.IssueForOrder(ctx, w.biz, orderID, invoicing.OrderTransfer{AmountKobo: 1000, Description: "x"}); err == nil ||
		!strings.Contains(err.Error(), "invoiced") {
		t.Fatalf("a number for an invoiced order, in the engine: %v", err)
	}
	// Voided: the order is its own again.
	w.owner.must(200, "POST", "/v1/invoices/"+inv["id"].(string)+"/void", map[string]any{"reason": "made in error"})
	if c := orderCard(t, tolu.must(200, "GET", "/v1/me/chats/"+chat+"/messages", nil), ref); c["invoice"] != nil || c["ways_to_pay"] == nil {
		t.Fatalf("the order once its invoice was voided: %v", c)
	}
	if o := onYou(); o["invoice"] != nil || o["pay"] != true {
		t.Fatalf("the order on Orders on You once its invoice was voided: %v", o)
	}
}

// Undoing a payment that paid an invoice opens its account number again
// (closed as paid, not yet expired), so it takes money again; one closed
// by the order being invoiced stays closed.
func TestUndoReopensClosedNumbers(t *testing.T) {
	ctx := context.Background()
	w := newPay5World(t)
	const phone = "+2348031152132"
	tolu, _ := w.walletPerson(t, phone, "Tolu Ade", true, false)
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	ref := w.order(t, tolu, chat)
	thread := w.owner.must(200, "POST", "/v1/customer-chats/app", map[string]any{"reference": ref})["id"].(string)
	inv := w.invoice(t, phone, 90000)
	w.owner.must(201, "POST", "/v1/customer-chats/"+thread+"/messages", map[string]any{"card": map[string]any{"type": "invoice", "invoice_id": inv}})
	tolu.must(200, "POST", "/v1/me/chats/"+chat+"/invoices/"+inv+"/transfer", map[string]any{})
	var part uuid.UUID
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		k, err := w.srv.Invoices.CountPayment(ctx, tx, w.biz, inv, invoicing.PaymentIn{AmountKobo: 90000, PaymentID: "cash-1", How: "manual", By: "user:owner"})
		part = k.PaymentID
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if by := w.one(t, `SELECT closed_by FROM customer_invoice_accounts WHERE invoice_id = $1`, inv); by != "paid" {
		t.Fatalf("closed by %v", by)
	}
	w.owner.must(200, "POST", "/v1/invoices/"+inv+"/payments/"+part.String()+"/undo", nil)
	if n := w.count(t, `SELECT count(*) FROM customer_invoice_accounts WHERE invoice_id = $1 AND closed_at IS NULL AND closed_by IS NULL`, inv); n != 1 {
		t.Fatalf("the number after the undo: %d open", n)
	}
	if got := tolu.must(200, "GET", "/v1/me/chats/"+chat+"/invoices/"+inv+"/transfer", nil); got["state"] != "open" {
		t.Fatalf("the number's card after the undo: %v", got)
	}
	// Expired meanwhile: stays closed.
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		k, err := w.srv.Invoices.CountPayment(ctx, tx, w.biz, inv, invoicing.PaymentIn{AmountKobo: 90000, PaymentID: "cash-2", How: "manual", By: "user:owner"})
		part = k.PaymentID
		return err
	}); err != nil {
		t.Fatal(err)
	}
	w.exec(t, `UPDATE customer_invoice_accounts SET expires_at = now() - interval '1 minute' WHERE invoice_id = $1`, inv)
	w.owner.must(200, "POST", "/v1/invoices/"+inv+"/payments/"+part.String()+"/undo", nil)
	if n := w.count(t, `SELECT count(*) FROM customer_invoice_accounts WHERE invoice_id = $1 AND closed_by = 'paid'`, inv); n != 1 {
		t.Fatalf("an expired number opened again: %d still closed", n)
	}
}

// Undoing a payment that paid an order opens again its other account
// number closed as it was paid.
func TestOrderUndoReopensClosedNumbers(t *testing.T) {
	ctx := context.Background()
	w := newPay5World(t)
	const phone = "+2348031152133"
	tolu, _ := w.walletPerson(t, phone, "Tolu Ade", true, false)
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	ref := w.order(t, tolu, chat)
	// Accepted, paid outside its checkout: any payment counts towards it.
	w.exec(t, `UPDATE storefront_orders SET status = 'accepted', payment = 'none', decided_at = now() WHERE tenant_id = $1 AND reference = $2`, w.biz, ref)
	var order uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM storefront_orders WHERE reference = $1`, ref).Scan(&order); err != nil {
		t.Fatal(err)
	}
	// Two numbers: the one that pays it, and another left open.
	a, err := w.srv.Invoices.IssueForOrder(ctx, w.biz, order, invoicing.OrderTransfer{AmountKobo: 450000, Description: "Order " + ref})
	if err != nil {
		t.Fatal(err)
	}
	b, err := w.srv.Invoices.IssueForOrder(ctx, w.biz, order, invoicing.OrderTransfer{AmountKobo: 440000, Description: "Order " + ref})
	if err != nil || a.ID == b.ID {
		t.Fatalf("a second number: %v", err)
	}
	if err := w.srv.Orders.TransferReceived(ctx, w.biz, order, a.PaymentID, "paystack/main", 450000, a.ID); err != nil {
		t.Fatal(err)
	}
	if by := w.one(t, `SELECT closed_by FROM customer_invoice_accounts WHERE id = $1`, b.ID); by != "paid" {
		t.Fatalf("the other number: closed by %v", by)
	}
	var part uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM storefront_order_payments WHERE order_id = $1`, order).Scan(&part); err != nil {
		t.Fatal(err)
	}
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		_, _, err := w.srv.Orders.UndoPayment(ctx, tx, w.biz, part, "user:owner")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if n := w.count(t, `SELECT count(*) FROM customer_invoice_accounts WHERE id = $1 AND closed_at IS NULL`, b.ID); n != 1 {
		t.Fatal("the other number stays closed after the undo")
	}
}

// A receipt that cannot be told is let go to be tried again later,
// backing off, and never holds the others back; after ten tries it is
// given up on (and no longer makes its business due). A receipt claimed
// by one server is told by no other until its lease runs out.
func TestReceiptTellingBacksOffAndLeases(t *testing.T) {
	ctx := context.Background()
	w := newPay5World(t)
	const phone = "+2348031152134"
	tolu, _ := w.walletPerson(t, phone, "Tolu Ade", true, false)
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	ref := w.order(t, tolu, chat)
	thread := w.owner.must(200, "POST", "/v1/customer-chats/app", map[string]any{"reference": ref})["id"].(string)
	cash := func(inv, id string) {
		t.Helper()
		if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
			_, err := w.srv.Invoices.CountPayment(ctx, tx, w.biz, inv, invoicing.PaymentIn{AmountKobo: 10000, PaymentID: id, How: "manual", By: "user:owner"})
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	// One whose invoice cannot be read just now (its sealed customer
	// spoilt), issued first; one to Tolu's app chat.
	bad := w.invoice(t, "+2348031152199", 10000)
	good := w.invoice(t, phone, 10000)
	w.owner.must(201, "POST", "/v1/customer-chats/"+thread+"/messages", map[string]any{"card": map[string]any{"type": "invoice", "invoice_id": good}})
	cash(bad, "cash-bad")
	cash(good, "cash-good")
	spoil, err := w.env.DB.Admin.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{`SET LOCAL session_replication_role = replica`, `UPDATE customer_invoices SET customer = '{"v": 99, "ct": "spoilt"}' WHERE id = '` + bad + `'`} {
		if _, err := spoil.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if err := spoil.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	n, err := w.srv.TellReceipts(ctx)
	if err != nil || n != 1 {
		t.Fatalf("told %d: %v", n, err)
	}
	told := func(inv string) bool {
		return w.count(t, `SELECT count(*) FROM customer_receipts WHERE invoice_id = $1 AND told_at IS NOT NULL`, inv) == 1
	}
	if !told(good) || told(bad) {
		t.Fatalf("told: the good one %v, the bad one %v", told(good), told(bad))
	}
	if n := w.count(t, `SELECT count(*) FROM customer_receipts WHERE invoice_id = $1 AND tell_tries = 1 AND tell_after > now() AND tell_claimed_until IS NULL`, bad); n != 1 {
		t.Fatal("the failed one is not backing off")
	}
	// Backing off: not tried again at once; its business not due.
	if n, err := w.srv.TellReceipts(ctx); err != nil || n != 0 {
		t.Fatalf("again at once: %d %v", n, err)
	}
	if n := w.count(t, `SELECT count(*) FROM customer_receipts WHERE invoice_id = $1 AND tell_tries = 1`, bad); n != 1 {
		t.Fatal("tried again while backing off")
	}
	if n := w.count(t, `SELECT count(*) FROM taskiem_customer_docs_due(10) WHERE tenant_id = $1`, w.biz); n != 0 {
		t.Fatal("due while backing off")
	}
	// The tenth try fails: given up, never due again.
	w.exec(t, `UPDATE customer_receipts SET tell_tries = 9, tell_after = now() - interval '1 second' WHERE invoice_id = $1`, bad)
	if n, err := w.srv.TellReceipts(ctx); err != nil || n != 0 {
		t.Fatalf("the tenth try: %d %v", n, err)
	}
	if n := w.count(t, `SELECT count(*) FROM customer_receipts WHERE invoice_id = $1 AND tell_tries = 10`, bad); n != 1 {
		t.Fatal("the tenth try not counted")
	}
	w.exec(t, `UPDATE customer_receipts SET tell_after = now() - interval '1 second' WHERE invoice_id = $1`, bad)
	if n := w.count(t, `SELECT count(*) FROM taskiem_customer_docs_due(10) WHERE tenant_id = $1`, w.biz); n != 0 {
		t.Fatal("given up, yet due")
	}

	// Leased: claimed by another server, told by none here until its
	// lease runs out.
	third := w.invoice(t, phone, 10000)
	w.owner.must(201, "POST", "/v1/customer-chats/"+thread+"/messages", map[string]any{"card": map[string]any{"type": "invoice", "invoice_id": third}})
	cash(third, "cash-third")
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		rs, err := receipts.Untold(ctx, tx, w.biz, 50)
		if err == nil && len(rs) != 1 {
			t.Errorf("claimed %d", len(rs))
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if n, err := w.srv.TellReceipts(ctx); err != nil || n != 0 || told(third) {
		t.Fatalf("told one leased to another server: %d %v", n, err)
	}
	w.exec(t, `UPDATE customer_receipts SET tell_claimed_until = now() - interval '1 second' WHERE invoice_id = $1`, third)
	if n, err := w.srv.TellReceipts(ctx); err != nil || n != 1 || !told(third) {
		t.Fatalf("the lease ran out: %d %v", n, err)
	}
	if n := w.count(t, `SELECT count(*) FROM customer_receipts WHERE invoice_id = $1 AND tell_claimed_until IS NULL`, third); n != 1 {
		t.Fatal("the lease kept once told")
	}
}

// A business's first live receipt, while its past payments are still due
// theirs, issues those first: the numbers keep the order things were paid
// in, and the backfill is done. Given up on after twenty tries, a
// business is no longer swept; the fewest tries go first.
func TestFirstLiveReceiptIssuesPastOnesFirst(t *testing.T) {
	ctx := context.Background()
	w := newPay5World(t)
	const phone = "+2348031152135"
	year := receiptYear()
	old := w.invoice(t, phone, 100000)
	p1, p2 := uuid.New(), uuid.New()
	w.exec(t, `INSERT INTO customer_invoice_payments (id, tenant_id, invoice_id, amount_kobo, payment_id, how, by, created_at) VALUES
		($1, $3, $4, 30000, 'old-1', 'manual', 'user:owner', make_timestamptz($5, 1, 2, 10, 0, 0, 'Africa/Lagos')),
		($2, $3, $4, 20000, 'old-2', 'manual', 'user:owner', make_timestamptz($5, 1, 3, 10, 0, 0, 'Africa/Lagos'))`, p1, p2, w.biz, old, year)
	w.exec(t, `INSERT INTO receipt_backfill_due (tenant_id, before) VALUES ($1, now())`, w.biz)
	live := w.invoice(t, phone, 50000)
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		_, err := w.srv.Invoices.CountPayment(ctx, tx, w.biz, live, invoicing.PaymentIn{AmountKobo: 50000, PaymentID: "cash-live", How: "manual", By: "user:owner"})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	number := func(q string, args ...any) string {
		t.Helper()
		v, _ := w.one(t, q, args...).(string)
		return v
	}
	for want, part := range map[string]uuid.UUID{fmt.Sprintf("RCT-%d-0001", year): p1, fmt.Sprintf("RCT-%d-0002", year): p2} {
		if got := number(`SELECT number FROM customer_receipts WHERE part_id = $1`, part); got != want {
			t.Errorf("a past payment's receipt: %s, want %s", got, want)
		}
	}
	if got := number(`SELECT number FROM customer_receipts WHERE invoice_id = $1`, live); got != fmt.Sprintf("RCT-%d-0003", year) {
		t.Errorf("the live receipt: %s", got)
	}
	if n := w.count(t, `SELECT count(*) FROM receipt_backfill_due WHERE tenant_id = $1`, w.biz); n != 0 {
		t.Fatal("still due once done")
	}
	if n := w.count(t, `SELECT count(*) FROM customer_receipts WHERE part_id IN ($1, $2) AND told_at IS NOT NULL AND issued_by = 'system:receipts-backfill'`, p1, p2); n != 2 {
		t.Fatal("the past receipts not marked told")
	}

	// Given up after twenty tries: no longer swept.
	w.exec(t, `INSERT INTO receipt_backfill_due (tenant_id, before, tries) VALUES ($1, now(), 20)`, w.biz)
	if n := w.count(t, `SELECT count(*) FROM taskiem_receipt_backfill_due(10)`); n != 0 {
		t.Fatalf("a business given up on is swept: %d", n)
	}
	w.exec(t, `UPDATE receipt_backfill_due SET tries = 19 WHERE tenant_id = $1`, w.biz)
	if n := w.count(t, `SELECT count(*) FROM taskiem_receipt_backfill_due(10)`); n != 1 {
		t.Fatalf("a business still tried: %d", n)
	}
}

// The person's sales find their phone's orders and invoices only once the
// phone is verified, and only since; their credit is only money that came
// since too, so a number someone else had before never shows that
// person's credit.
func TestPersonSalesByAVerifiedPhoneOnly(t *testing.T) {
	ctx := context.Background()
	w := newPay5World(t)
	w.srv.Invoices.MoneyLog = &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "owner@mamas.test", "bvn": "22212345678"})
	const phone = "+2348031152136"
	tolu, toluID := w.walletPerson(t, phone, "Tolu Ade", true, false)
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	ref := w.order(t, tolu, chat)
	thread := w.owner.must(200, "POST", "/v1/customer-chats/app", map[string]any{"reference": ref})["id"].(string)
	mine := "/v1/me/chats/" + chat + "/sales"
	// An invoice to the number, paid, then paid again by transfer: kept
	// as the number's credit.
	inv := w.invoice(t, phone, 90000)
	w.owner.must(201, "POST", "/v1/customer-chats/"+thread+"/messages", map[string]any{"card": map[string]any{"type": "invoice", "invoice_id": inv}})
	tolu.must(200, "POST", "/v1/me/chats/"+chat+"/invoices/"+inv+"/transfer", map[string]any{})
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		_, err := w.srv.Invoices.CountPayment(ctx, tx, w.biz, inv, invoicing.PaymentIn{AmountKobo: 90000, PaymentID: "cash-1", How: "manual", By: "user:owner"})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	var acc uuid.UUID
	var pid string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id, payment_id FROM customer_invoice_accounts WHERE invoice_id = $1`, inv).Scan(&acc, &pid); err != nil {
		t.Fatal(err)
	}
	if err := w.srv.Invoices.Received(ctx, w.biz, uuid.MustParse(inv), invoicing.Received{PaymentID: pid, AmountKobo: 90000, Connection: "paystack/main", Account: acc}); err != nil {
		t.Fatal(err)
	}
	credit := func(c *client, path string) float64 {
		t.Helper()
		return c.must(200, "GET", path, nil)["totals"].(map[string]any)["credit_kobo"].(float64)
	}
	if credit(w.owner, "/v1/customer-chats/"+thread+"/sales") <= 0 {
		t.Fatal("no credit kept")
	}
	// Verified long ago: theirs, credit and all.
	w.exec(t, `UPDATE user_phones SET verified_at = now() - interval '1 day' WHERE user_id = $1`, toluID)
	if got := tolu.must(200, "GET", mine, nil); credit(tolu, mine) <= 0 || len(got["sales"].([]any)) != 1 {
		t.Fatalf("a verified phone's: %v", got)
	}
	// The number was someone else's until now: their invoice and their
	// credit are not this person's.
	w.exec(t, `UPDATE user_phones SET verified_at = now() + interval '1 minute' WHERE user_id = $1`, toluID)
	got := tolu.must(200, "GET", mine, nil)
	if c := credit(tolu, mine); c != 0 || strings.Contains(fmt.Sprint(got["sales"]), "invoice") {
		t.Fatalf("a recycled number shows another's credit %v or invoice: %v", c, got)
	}
	// No verified number on the account (a phone is on it only once
	// verified): nothing by the phone.
	w.exec(t, `DELETE FROM user_phones WHERE user_id = $1`, toluID)
	got = tolu.must(200, "GET", mine, nil)
	if c := credit(tolu, mine); c != 0 || strings.Contains(fmt.Sprint(got["sales"]), "invoice") {
		t.Fatalf("no verified number, yet credit %v or an invoice: %v", c, got)
	}
	// The summary is not written to the chain; the list is.
	before := w.count(t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'customer.sales'`, w.biz)
	tolu.must(200, "GET", mine+"?summary=true", nil)
	if n := w.count(t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'customer.sales'`, w.biz); n != before {
		t.Fatalf("the summary audited: %d, was %d", n, before)
	}
	tolu.must(200, "GET", mine, nil)
	if n := w.count(t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'customer.sales'`, w.biz); n != before+1 {
		t.Fatalf("the list not audited: %d, was %d", n, before)
	}
}

// See in chat (?around=<message>) on both sides: the message and 25 either
// side; more says older ones are past these, newer that newer ones are.
func TestAroundSaysWhenThereIsMore(t *testing.T) {
	ctx := context.Background()
	w := newPay5World(t)
	tolu, _ := w.walletPerson(t, "+2348031152137", "Tolu Ade", true, false)
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	ref := w.order(t, tolu, chat)
	thread := w.owner.must(200, "POST", "/v1/customer-chats/app", map[string]any{"reference": ref})["id"].(string)
	w.owner.must(201, "POST", "/v1/customer-chats/"+thread+"/messages", map[string]any{"text": "Thank you", "client_id": "t1"})
	// 60 more, a second apart, after the order's card: copies of the reply,
	// in both copies of the chat.
	for _, c := range []struct{ table, where string }{{"customer_messages", "tenant_id = '" + w.biz.String() + "'"}, {"person_messages", "conversation_id = '" + chat + "'"}} {
		w.exec(t, `INSERT INTO `+c.table+` SELECT (jsonb_populate_record(NULL::`+c.table+`, to_jsonb(m) || jsonb_build_object('id', gen_random_uuid(), 'client_id', NULL,
				'created_at', m.created_at + make_interval(secs => g)))).*
			FROM `+c.table+` m, generate_series(1, 60) g
			WHERE m.id = (SELECT id FROM `+c.table+` WHERE `+c.where+` AND kind = 'text' ORDER BY created_at DESC LIMIT 1)`)
	}
	ids := func(table, where string, args ...any) []string {
		t.Helper()
		rows, err := w.env.DB.Admin.Query(ctx, `SELECT id::text FROM `+table+` WHERE `+where+` ORDER BY created_at, id`, args...)
		if err != nil {
			t.Fatal(err)
		}
		out, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	for _, side := range []struct {
		name string
		c    *client
		path string
		ids  []string
	}{
		{"the business", w.owner, "/v1/customer-chats/" + thread + "/messages", ids("customer_messages", `tenant_id = $1`, w.biz)},
		{"the person", tolu, "/v1/me/chats/" + chat + "/messages", ids("person_messages", `conversation_id = $1`, chat)},
	} {
		n := len(side.ids)
		if n < 62 {
			t.Fatalf("%s: %d messages", side.name, n)
		}
		for _, c := range []struct {
			at           int
			older, newer bool
			count        int
		}{
			{at: n / 2, older: true, newer: true, count: 51},
			{at: 26, older: true, newer: true, count: 51},
			{at: 25, older: false, newer: true, count: 51},
			{at: 5, older: false, newer: true, count: 31},
			{at: n - 26, older: true, newer: false, count: 51},
			{at: n - 1, older: true, newer: false, count: 26},
		} {
			got := side.c.must(200, "GET", side.path+"?around="+side.ids[c.at], nil)
			if got["more"] != c.older || got["newer"] != c.newer || len(got["messages"].([]any)) != c.count || !hasMessage(t, got, side.ids[c.at]) {
				t.Errorf("%s around the %dth of %d: more %v newer %v, %d messages; want %v %v %d", side.name, c.at, n, got["more"], got["newer"],
					len(got["messages"].([]any)), c.older, c.newer, c.count)
			}
		}
	}
}

// Remind (and Send) with an Idempotency-Key: a double tap, even at once,
// sends one message.
func TestRemindTwiceSendsOnce(t *testing.T) {
	w := newPay5World(t)
	inv := w.invoice(t, "+2348031152138", 50000)
	sms := func() int {
		return w.count(t, `SELECT count(*) FROM platform_messages WHERE tenant_id = $1 AND channel = 'sms' AND body IS NOT NULL`, w.biz)
	}
	before := sms()
	path := "/v1/invoices/" + inv + "/send"
	done := make(chan int, 2)
	for range 2 {
		go func() {
			st, _ := w.owner.do("POST", path, nil, "Idempotency-Key", "remind:1")
			done <- st
		}()
	}
	if a, b := <-done, <-done; a != 200 || b != 200 {
		t.Fatalf("two taps: %d %d", a, b)
	}
	w.owner.must(200, "POST", path, nil, "Idempotency-Key", "remind:1")
	if n := sms(); n != before+1 {
		t.Fatalf("a reminder tapped three times sent %d", n-before)
	}
	// Another key: another reminder.
	w.owner.must(200, "POST", path, nil, "Idempotency-Key", "remind:2")
	if n := sms(); n != before+2 {
		t.Fatalf("a second reminder: %d", n-before)
	}
}
