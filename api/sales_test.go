package api_test

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
)

// pdfPages is how many pages a PDF has.
func pdfPages(body string) int { return strings.Count(body, "/Type /Page /Parent") }

// saleRow is the sale of a list whose references include ref.
func saleRow(t *testing.T, list map[string]any, ref string) map[string]any {
	t.Helper()
	for _, x := range list["sales"].([]any) {
		s := x.(map[string]any)
		for _, r := range s["references"].([]any) {
			if r == ref {
				return s
			}
		}
	}
	t.Fatalf("no sale %s in %v", ref, list["sales"])
	return nil
}

func stepsOf(sale map[string]any, kind string) []map[string]any {
	var out []map[string]any
	for _, x := range sale["steps"].([]any) {
		if st := x.(map[string]any); st["kind"] == kind {
			out = append(out, st)
		}
	}
	return out
}

func hasMessage(t *testing.T, page map[string]any, id string) bool {
	t.Helper()
	for _, m := range page["messages"].([]any) {
		if m.(map[string]any)["id"] == id {
			return true
		}
	}
	return false
}

// Sales between two parties (docs/spec/invoices-and-money-log.md §6.8), a
// business and a person in the app: both sides list the same sales, an
// order paid without an invoice, invoices paid in full, part paid and
// with a credit note, an order invoiced with "Invoice this order", and an
// order cancelled after it was accepted; the four figures, the filters,
// the search by reference, item and amount, and the pages. A sale's page
// tells what happened with each step's time, document and message (See in
// chat opens the chat around it, on both sides); Download all is a PDF of
// a page a document; the order and invoice PDFs. Another person sees
// none of it; an order not yet accepted is no sale.
func TestSalesBetweenABusinessAndAPerson(t *testing.T) {
	ctx := context.Background()
	w := newPay5World(t)
	w.srv.Invoices.MoneyLog = &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "owner@mamas.test", "bvn": "22212345678"})
	const phone = "+2348031152101"
	tolu, _ := w.walletPerson(t, phone, "Tolu Ade", true, true)
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	biz := w.biz
	tell := func() {
		t.Helper()
		if _, err := w.srv.TellReceipts(ctx); err != nil {
			t.Fatal(err)
		}
	}
	cash := func(inv string, amount int64, id string) {
		t.Helper()
		if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{biz}, func(tx pgx.Tx) error {
			_, err := w.srv.Invoices.CountPayment(ctx, tx, biz, inv, invoicing.PaymentIn{AmountKobo: amount, PaymentID: id, How: "manual", By: "user:owner"})
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}

	// An order paid by transfer, with no invoice.
	ref := w.order(t, tolu, chat)
	thread := w.owner.must(200, "POST", "/v1/customer-chats/app", map[string]any{"reference": ref})["id"].(string)
	base := "/v1/customer-chats/" + thread + "/sales"
	mine := "/v1/me/chats/" + chat + "/sales"
	// Waiting for its payment at ordering: no sale yet.
	if got := w.owner.must(200, "GET", base, nil); got["totals"].(map[string]any)["sales"] != float64(0) || len(got["sales"].([]any)) != 0 {
		t.Fatalf("an order not yet paid is a sale: %v", got)
	}
	tolu.must(200, "POST", "/v1/me/chats/"+chat+"/orders/"+ref+"/transfer", map[string]any{})
	var orderID, oacc uuid.UUID
	var opid string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT o.id, a.id, a.payment_id FROM storefront_orders o JOIN customer_invoice_accounts a ON a.order_id = o.id
		WHERE o.tenant_id = $1 AND o.reference = $2`, w.biz, ref).Scan(&orderID, &oacc, &opid); err != nil {
		t.Fatal(err)
	}
	if err := w.srv.Orders.TransferReceived(ctx, biz, orderID, opid, "paystack/main", 450000, oacc); err != nil {
		t.Fatal(err)
	}
	sendCard := func(inv string) {
		w.owner.must(201, "POST", "/v1/customer-chats/"+thread+"/messages", map[string]any{"card": map[string]any{"type": "invoice", "invoice_id": inv}})
	}
	newInvoice := func(amount int64) map[string]any {
		x := w.owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Tolu", "phone": phone}, "amount_kobo": amount,
			"allow_part_payments": true, "description": fmt.Sprintf("Catering, %d guests", amount/10000)}, "Idempotency-Key", uuid.NewString())
		w.owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", uuid.NewString())
		sendCard(x["id"].(string))
		return x
	}
	// Paid in full; part paid.
	inv1 := newInvoice(140000)
	cash(inv1["id"].(string), 140000, "cash-1")
	inv3 := newInvoice(120000)
	cash(inv3["id"].(string), 50000, "cash-3")
	tell()

	// An order accepted, then invoiced from its sale ("Invoice this
	// order"): one invoice, of the order, grouped with it.
	ref2 := w.order(t, tolu, chat)
	w.exec(t, `UPDATE storefront_orders SET status = 'received', payment = 'after_accept' WHERE tenant_id = $1 AND reference = $2`, w.biz, ref2)
	e := w.owner.must(409, "POST", "/v1/storefront/orders/"+ref2+"/invoice", nil)
	if !strings.Contains(e["error"].(string), "accept it first") {
		t.Fatalf("an order not accepted invoiced: %v", e)
	}
	w.exec(t, `UPDATE storefront_orders SET status = 'accepted', decided_at = now(), decided_by = 'user:owner' WHERE tenant_id = $1 AND reference = $2`, w.biz, ref2)
	made := w.owner.must(201, "POST", "/v1/storefront/orders/"+ref2+"/invoice", map[string]any{"due_on": "2099-01-31"})
	inv4 := made["invoice"].(map[string]any)
	if inv4["status"] != "sent" || inv4["total_kobo"] != float64(450000) {
		t.Fatalf("the order's invoice: %v", made)
	}
	if e := w.owner.must(409, "POST", "/v1/storefront/orders/"+ref2+"/invoice", nil); !strings.Contains(e["error"].(string), inv4["number"].(string)) {
		t.Fatalf("a second invoice for the order: %v", e)
	}
	if n := w.count(t, `SELECT count(*) FROM customer_invoices WHERE tenant_id = $1 AND order_id = (SELECT id FROM storefront_orders WHERE reference = $2)`, w.biz, ref2); n != 1 {
		t.Fatalf("invoices of the order: %d", n)
	}
	w.owner.must(409, "POST", "/v1/storefront/orders/"+ref+"/invoice", nil) // paid in full
	w.owner.must(404, "POST", "/v1/storefront/orders/P-NOSUCH/invoice", nil)

	// Paid, then paid again by transfer: kept as credit, with a credit note.
	inv2 := newInvoice(90000)
	tolu.must(200, "POST", "/v1/me/chats/"+chat+"/invoices/"+inv2["id"].(string)+"/transfer", map[string]any{})
	cash(inv2["id"].(string), 90000, "cash-2")
	var acc2 uuid.UUID
	var pid2 string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id, payment_id FROM customer_invoice_accounts WHERE invoice_id = $1 ORDER BY seq DESC LIMIT 1`, inv2["id"]).Scan(&acc2, &pid2); err != nil {
		t.Fatal(err)
	}
	if err := w.srv.Invoices.Received(ctx, biz, uuid.MustParse(inv2["id"].(string)), invoicing.Received{PaymentID: pid2, AmountKobo: 90000, Connection: "paystack/main", Account: acc2}); err != nil {
		t.Fatal(err)
	}
	tell()

	// An order accepted, then cancelled: a sale, cancelled.
	ref3 := w.order(t, tolu, chat)
	w.exec(t, `UPDATE storefront_orders SET status = 'accepted', payment = 'after_accept', decided_at = now() WHERE tenant_id = $1 AND reference = $2`, w.biz, ref3)
	w.exec(t, `UPDATE storefront_orders SET status = 'cancelled' WHERE tenant_id = $1 AND reference = $2`, w.biz, ref3)
	w.owner.must(409, "POST", "/v1/storefront/orders/"+ref3+"/invoice", nil)

	// The list, both sides: the same sales and figures.
	list := w.owner.must(200, "GET", base, nil)
	tot := list["totals"].(map[string]any)
	want := map[string]float64{"sales": 5, "sold_kobo": 1250000, "paid_kobo": 730000, "receipts": 4, "owed_kobo": 520000, "owed_sales": 2, "credit_notes": 1}
	for k, v := range want {
		if tot[k] != v {
			t.Errorf("totals %s: %v, want %v (%v)", k, tot[k], v, tot)
		}
	}
	if tot["credit_kobo"].(float64) <= 0 {
		t.Errorf("no credit: %v", tot)
	}
	if list["title"] != "Sales to Tolu Ade" || list["side"] != "seller" || len(list["sales"].([]any)) != 6 || list["since"] == nil || list["more"] != false {
		t.Fatalf("the business's list: %v", list)
	}
	theirs := tolu.must(200, "GET", mine, nil)
	if theirs["side"] != "person" || !strings.HasPrefix(theirs["title"].(string), "Your orders with ") || len(theirs["sales"].([]any)) != 6 {
		t.Fatalf("the person's list: %v", theirs)
	}
	for k, v := range want {
		if theirs["totals"].(map[string]any)[k] != v {
			t.Errorf("the person's totals %s: %v", k, theirs["totals"])
		}
	}
	paid, part := saleRow(t, list, ref), saleRow(t, list, inv3["number"].(string))
	if paid["kind"] != "order" || paid["state"] != "paid" || paid["amount_kobo"] != float64(450000) || paid["receipts"] != float64(1) || !strings.Contains(paid["what"].(string), "Jollof rice") {
		t.Fatalf("the paid order: %v", paid)
	}
	if part["kind"] != "invoice" || part["state"] != "part_paid" || part["left_kobo"] != float64(70000) || part["paid_kobo"] != float64(50000) {
		t.Fatalf("the part paid invoice: %v", part)
	}
	invoiced := saleRow(t, list, ref2)
	if refs := fmt.Sprint(invoiced["references"]); refs != "["+ref2+" "+inv4["number"].(string)+"]" || invoiced["state"] != "to_pay" || invoiced["kind"] != "order" {
		t.Fatalf("the invoiced order: %v", invoiced)
	}
	if c := saleRow(t, list, ref3); c["state"] != "cancelled" || c["left_kobo"] != float64(0) {
		t.Fatalf("the cancelled order: %v", c)
	}
	// Filters and search.
	for f, n := range map[string]int{"all": 6, "to_pay": 1, "part_paid": 1, "paid": 3, "cancelled": 1} {
		if got := len(w.owner.must(200, "GET", base+"?filter="+f, nil)["sales"].([]any)); got != n {
			t.Errorf("filter %s: %d, want %d", f, got, n)
		}
	}
	w.owner.must(400, "GET", base+"?filter=owing", nil)
	for q, n := range map[string]int{inv3["number"].(string): 1, "jollof": 3, "₦700": 1, "450,000": 0, "4500": 3, "catering": 3, "rct-": 4} {
		if got := len(w.owner.must(200, "GET", base+"?q="+url.QueryEscape(q), nil)["sales"].([]any)); got != n {
			t.Errorf("search %q: %d, want %d", q, got, n)
		}
	}
	// Pages of two.
	seen := map[string]bool{}
	cursor := ""
	for range 3 {
		page := w.owner.must(200, "GET", base+"?limit=2&cursor="+url.QueryEscape(cursor), nil)
		for _, x := range page["sales"].([]any) {
			seen[x.(map[string]any)["id"].(string)] = true
		}
		cursor, _ = page["next"].(string)
		if (cursor != "") != (page["more"] == true) {
			t.Fatalf("more and next disagree: %v", page)
		}
	}
	if len(seen) != 6 || cursor != "" {
		t.Fatalf("paged: %d sales, cursor %q", len(seen), cursor)
	}
	w.owner.must(400, "GET", base+"?cursor=nonsense", nil)
	if s := w.owner.must(200, "GET", base+"?summary=true", nil); len(s["sales"].([]any)) != 0 || s["totals"].(map[string]any)["sales"] != float64(5) {
		t.Fatalf("the summary: %v", s)
	}

	// A sale's page: what happened, with times, documents and messages.
	page := w.owner.must(200, "GET", base+"/"+part["id"].(string), nil)
	if page["title"] != "Invoice "+inv3["number"].(string) || page["ordered"] != false || page["invoiced"] != true || page["paid"] != "part" {
		t.Fatalf("the part paid sale: %v", page)
	}
	is, ps := stepsOf(page, "invoice"), stepsOf(page, "payment")
	if len(is) != 1 || is[0]["message_id"] == nil || is[0]["doc"].(map[string]any)["pdf_path"] != base+"/"+part["id"].(string)+"/invoices/"+inv3["id"].(string)+"/pdf" {
		t.Fatalf("its invoice step: %v", is)
	}
	if len(ps) != 1 || ps[0]["left_kobo"] != float64(70000) || ps[0]["method"] != "other" || ps[0]["message_id"] == nil ||
		!strings.HasPrefix(ps[0]["doc"].(map[string]any)["number"].(string), "RCT-") {
		t.Fatalf("its payment step: %v", ps)
	}
	// Titled from the seller's view; the box names the document.
	if is[0]["title"] != "You invoiced Tolu Ade" || ps[0]["title"] != "Tolu Ade paid ₦500" || ps[0]["words"] != "Payment" ||
		is[0]["doc"].(map[string]any)["label"] != "Invoice" || ps[0]["doc"].(map[string]any)["label"] != "Receipt" {
		t.Fatalf("the seller's words: %v %v", is[0], ps[0])
	}
	if a := page["actions"].(map[string]any); a["remind"] == nil || a["pay"] != nil || a["invoice_order"] != nil {
		t.Fatalf("the seller's actions: %v", a)
	}
	// See in chat, on both sides: the messages around the invoice's card.
	msg := is[0]["message_id"].(string)
	if got := w.owner.must(200, "GET", "/v1/customer-chats/"+thread+"/messages?around="+msg, nil); !hasMessage(t, got, msg) || got["newer"] == nil {
		t.Fatalf("around, the business: %v", got)
	}
	tpage := tolu.must(200, "GET", mine+"/"+part["id"].(string), nil)
	tmsg := stepsOf(tpage, "invoice")[0]["message_id"].(string)
	if got := tolu.must(200, "GET", "/v1/me/chats/"+chat+"/messages?around="+tmsg, nil); !hasMessage(t, got, tmsg) {
		t.Fatalf("around, the person: %v", got)
	}
	tolu.must(404, "GET", "/v1/me/chats/"+chat+"/messages?around="+uuid.NewString(), nil)
	w.owner.must(404, "GET", "/v1/customer-chats/"+thread+"/messages?around="+uuid.NewString(), nil)
	if a := tpage["actions"].(map[string]any); a["pay"] == nil || a["pay"].(map[string]any)["amount_kobo"] != float64(70000) || a["remind"] != nil {
		t.Fatalf("the person's actions: %v", a)
	}

	// The order paid with no invoice: its steps, with the order's statuses.
	op := w.owner.must(200, "GET", base+"/"+paid["id"].(string), nil)
	os := stepsOf(op, "order")
	if len(os) != 1 || len(os[0]["progress"].([]any)) == 0 || len(os[0]["lines"].([]any)) != 1 || len(stepsOf(op, "payment")) != 1 || op["paid"] != "full" {
		t.Fatalf("the paid order's page: %v", op)
	}
	// The invoiced order: Invoice this order no more; its order and invoice.
	ip := w.owner.must(200, "GET", base+"/"+invoiced["id"].(string), nil)
	if len(stepsOf(ip, "order")) != 1 || len(stepsOf(ip, "invoice")) != 1 || ip["invoiced"] != true || ip["actions"].(map[string]any)["invoice_order"] != nil {
		t.Fatalf("the invoiced order's page: %v", ip)
	}
	var progress []string
	for _, p := range stepsOf(ip, "order")[0]["progress"].([]any) {
		progress = append(progress, p.(map[string]any)["status"].(string))
	}
	if !strings.Contains(strings.Join(progress, ","), "received,accepted") {
		t.Fatalf("the order's statuses: %v", progress)
	}
	cp := w.owner.must(200, "GET", base+"/"+saleRow(t, list, ref3)["id"].(string), nil)
	if len(stepsOf(cp, "cancel")) != 1 || cp["state"] != "cancelled" {
		t.Fatalf("the cancelled order's page: %v", cp)
	}

	// Download all: a page a document; the order's and an invoice's own.
	credited := saleRow(t, list, inv2["number"].(string))
	cr := w.owner.must(200, "GET", base+"/"+credited["id"].(string), nil)
	if len(stepsOf(cr, "credit")) != 1 || len(stepsOf(cr, "payment")) != 1 {
		t.Fatalf("the credited invoice's page: %v", cr)
	}
	for _, c := range []struct {
		c     *client
		path  string
		pages int
	}{
		{w.owner, base + "/" + credited["id"].(string) + "/pdf", 3},    // invoice, receipt, credit note
		{tolu, mine + "/" + credited["id"].(string) + "/pdf", 3},       // the person's
		{w.owner, base + "/" + invoiced["id"].(string) + "/pdf", 2},    // order, invoice
		{w.owner, base + "/" + paid["id"].(string) + "/pdf", 2},        // order, receipt
		{w.owner, base + "/" + paid["id"].(string) + "/order/pdf", 1},  // the order alone
		{tolu, mine + "/" + invoiced["id"].(string) + "/order/pdf", 1}, // the person's order
		{tolu, mine + "/" + invoiced["id"].(string) + "/invoices/" + inv4["id"].(string) + "/pdf", 1},
	} {
		st, _, body := c.c.rawGet(t, c.path)
		if st != 200 || !strings.HasPrefix(body, "%PDF") || pdfPages(body) != c.pages {
			t.Errorf("%s: %d, %d pages, want %d", c.path, st, pdfPages(body), c.pages)
		}
	}
	if st, _, _ := w.owner.rawGet(t, base+"/"+part["id"].(string)+"/order/pdf"); st != 404 {
		t.Errorf("an invoice's sale has no order: %d", st)
	}
	if st, _, _ := w.owner.rawGet(t, base+"/"+part["id"].(string)+"/invoices/"+inv1["id"].(string)+"/pdf"); st != 404 {
		t.Errorf("another sale's invoice: %d", st)
	}

	// Another person sees none of it, even by its id.
	ola, _ := w.walletPerson(t, "+2348031152102", "Ola Bello", true, false)
	olaChat := ola.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	if got := ola.must(200, "GET", "/v1/me/chats/"+olaChat+"/sales", nil); len(got["sales"].([]any)) != 0 || got["totals"].(map[string]any)["sold_kobo"] != float64(0) {
		t.Fatalf("another person's sales: %v", got)
	}
	ola.must(404, "GET", "/v1/me/chats/"+olaChat+"/sales/"+part["id"].(string), nil)
	ola.must(404, "GET", "/v1/me/chats/"+chat+"/sales", nil)
	if st, _, _ := ola.rawGet(t, "/v1/me/chats/"+olaChat+"/sales/"+paid["id"].(string)+"/pdf"); st != 404 {
		t.Errorf("another person's PDF: %d", st)
	}
	// Each reading through the door is audited.
	if n := w.count(t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'customer.sales'`, w.biz); n < 5 {
		t.Errorf("the person's readings audited %d times", n)
	}

	// A customer with no thread, by one of their documents.
	byDoc := w.owner.must(200, "GET", "/v1/customer-sales/invoice:"+inv1["number"].(string)+"/sales", nil)
	if len(byDoc["sales"].([]any)) < 4 {
		t.Fatalf("by an invoice: %v", byDoc)
	}
	// As the app's client sends it: the colon percent-encoded.
	byOrder := w.owner.must(200, "GET", "/v1/customer-sales/invoice%3A"+inv1["number"].(string)+"/sales?summary=true", nil)
	if byOrder["totals"] == nil {
		t.Fatalf("by an invoice, encoded: %v", byOrder)
	}
	w.owner.must(400, "GET", "/v1/customer-sales/nonsense/sales", nil)
	w.owner.must(404, "GET", "/v1/customer-sales/order:P-NOSUCH/sales", nil)
}

// A phone order made before the person's phone was on their account is
// not among their sales (the earlier rule), though the business sees it.
func TestSalesLeaveOutEarlierPhoneOrders(t *testing.T) {
	ctx := context.Background()
	w := newPay5World(t)
	const phone = "+2348031152111"
	tolu, toluID := w.walletPerson(t, phone, "Tolu Ade", true, false)
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	ref := w.order(t, tolu, chat)
	thread := w.owner.must(200, "POST", "/v1/customer-chats/app", map[string]any{"reference": ref})["id"].(string)
	// The order, made by the phone alone, before the phone was verified.
	w.exec(t, `UPDATE storefront_orders SET person_id = NULL, status = 'accepted', decided_at = now(), created_at = now() - interval '30 days'
		WHERE tenant_id = $1 AND reference = $2`, w.biz, ref)
	w.exec(t, `UPDATE user_phones SET verified_at = now() - interval '1 day' WHERE user_id = $1`, toluID)
	if got := w.owner.must(200, "GET", "/v1/customer-chats/"+thread+"/sales", nil); len(got["sales"].([]any)) != 1 {
		t.Fatalf("the business's: %v", got)
	}
	if got := tolu.must(200, "GET", "/v1/me/chats/"+chat+"/sales", nil); len(got["sales"].([]any)) != 0 {
		t.Fatalf("an earlier order among the person's sales: %v", got)
	}
	// Made since: theirs.
	w.exec(t, `UPDATE storefront_orders SET created_at = now() WHERE tenant_id = $1 AND reference = $2`, w.biz, ref)
	if got := tolu.must(200, "GET", "/v1/me/chats/"+chat+"/sales", nil); len(got["sales"].([]any)) != 1 {
		t.Fatalf("an order since: %v", got)
	}
	_ = ctx
}

// Sales between two linked businesses, from both sides: the seller's
// order from the buyer with the invoice raised from it, part paid, and an
// invoice of no order; the buyer's purchase order grouped with its bill
// (bills.purchase_id) from its own rows, with the seller's receipt as its
// card came, Download all with the seller's papers read through the link,
// and Pay. Another business reads none of it.
func TestSalesBetweenLinkedBusinesses(t *testing.T) {
	ctx := context.Background()
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	seller, buyer, sellerID, buyerID := linkedPair(t, w.waWorld)
	sellerT := uuid.MustParse(sellerID)
	buyer.must(200, "POST", "/v1/stock/setup", nil)
	rice := buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 3, "unit": "bag", "cost_kobo": 3000000},
		"Idempotency-Key", "r")["item"].(map[string]any)["id"].(string)
	seller.must(200, "POST", "/v1/stock/setup", nil)
	seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": "rice", "quantity": 500, "unit": "bag", "price_kobo": 3000000}, "Idempotency-Key", "sr")
	sup := buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Dangote", "phone": "0803 123 4791"})["supplier"].(map[string]any)["id"].(string)
	buyerLink := buyer.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	sellerLink := seller.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	buyer.must(200, "PUT", "/v1/stock/suppliers/"+sup+"/link", map[string]any{"link_id": buyerLink})
	seller.must(200, "PUT", "/v1/links/"+sellerLink+"/trade", map[string]any{"invoice_at": "accepted", "credit_limit_kobo": 100000000})
	byItself(t, seller, true)

	// An order of 2 bags, accepted and invoiced at acceptance; mirrored.
	po := buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": sup, "lines": []any{map[string]any{"item_id": rice, "quantity": 2}}},
		"Idempotency-Key", "po-1")["purchase"].(map[string]any)["id"].(string)
	ref := buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	drainLinked(t, w.world)
	mirror := func() {
		t.Helper()
		if _, err := w.srv.LinkMirrorTick(ctx); err != nil {
			t.Fatal(err)
		}
		w.srv.WaitBackground()
	}
	mirror()
	o := seller.must(200, "GET", "/v1/trade-orders/"+ref, nil)["order"].(map[string]any)
	if o["status"] != "accepted" || o["invoice_id"] == nil {
		t.Fatalf("the order: %v", o)
	}
	inv := o["invoice_id"].(string)
	// Part paid, in cash, counted by the seller; the receipt into the chat.
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{sellerT}, func(tx pgx.Tx) error {
		_, err := w.srv.Invoices.CountPayment(ctx, tx, sellerT, inv, invoicing.PaymentIn{AmountKobo: 2000000, PaymentID: "cash-l1", How: "manual", By: "user:d"})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.srv.TellReceipts(ctx); err != nil {
		t.Fatal(err)
	}
	// An invoice of no order.
	x := seller.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Ada's Kitchen", "key": "link:" + buyerID},
		"amount_kobo": 1000000}, "Idempotency-Key", "l-2")
	seller.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", "l-2s")
	mirror()

	// The seller's side.
	sbase := "/v1/link-chats/" + sellerLink + "/sales"
	sl := seller.must(200, "GET", sbase, nil)
	if sl["side"] != "seller" || sl["title"] != "Sales to Ada's Kitchen" || len(sl["sales"].([]any)) != 2 {
		t.Fatalf("the seller's list: %v", sl)
	}
	so := saleRow(t, sl, ref)
	if so["kind"] != "order" || so["state"] != "part_paid" || so["left_kobo"] != float64(4000000) || len(so["references"].([]any)) != 2 {
		t.Fatalf("the seller's order: %v", so)
	}
	sp := seller.must(200, "GET", sbase+"/"+so["id"].(string), nil)
	if p := stepsOf(sp, "payment"); len(p) != 1 || p[0]["message_id"] == nil {
		t.Fatalf("the seller's payment step: %v", sp)
	}
	if o := stepsOf(sp, "order"); len(o) != 1 || o[0]["message_id"] == nil || len(o[0]["progress"].([]any)) < 2 {
		t.Fatalf("the seller's order step: %v", o)
	}
	if a := sp["actions"].(map[string]any); a["remind"] == nil || a["invoice_order"] != nil {
		t.Fatalf("the seller's actions: %v", a)
	}
	// Ready, picked up, arrived and delivered, as they are set: the order's
	// steps, once each (set again, no second).
	for _, q := range []string{`UPDATE link_orders SET ready_at = now() + interval '1 minute' WHERE tenant_id = $1 AND order_id = $2`,
		`UPDATE link_orders SET picked_up_at = now() + interval '2 minutes', ready_at = now() + interval '3 minutes' WHERE tenant_id = $1 AND order_id = $2`,
		`UPDATE link_orders SET arrived_at = now() + interval '4 minutes' WHERE tenant_id = $1 AND order_id = $2`,
		`UPDATE link_orders SET delivered_at = now() + interval '5 minutes' WHERE tenant_id = $1 AND order_id = $2`} {
		if _, err := w.env.DB.Admin.Exec(ctx, q, sellerT, so["id"]); err != nil {
			t.Fatal(err)
		}
	}
	var progress []string
	for _, p := range stepsOf(seller.must(200, "GET", sbase+"/"+so["id"].(string), nil), "order")[0]["progress"].([]any) {
		progress = append(progress, p.(map[string]any)["status"].(string))
	}
	if got := strings.Join(progress, ","); !strings.HasSuffix(got, "ready,on_the_way,arrived,delivered") || strings.Count(got, "ready") != 1 {
		t.Fatalf("the linked order's steps: %s", got)
	}
	if st, _, body := seller.rawGet(t, sbase+"/"+so["id"].(string)+"/pdf"); st != 200 || pdfPages(body) != 3 {
		t.Fatalf("the seller's Download all: %d %d", st, pdfPages(body))
	}

	// The buyer's side, from its own rows.
	bbase := "/v1/link-chats/" + buyerLink + "/sales"
	bl := buyer.must(200, "GET", bbase, nil)
	if bl["side"] != "buyer" || bl["title"] != "Purchases from Dangote Stores" || len(bl["sales"].([]any)) != 2 {
		t.Fatalf("the buyer's list: %v", bl)
	}
	bt := bl["totals"].(map[string]any)
	if bt["sold_kobo"] != float64(7000000) || bt["paid_kobo"] != float64(2000000) || bt["owed_kobo"] != float64(5000000) || bt["receipts"] != float64(1) || bt["owed_sales"] != float64(2) {
		t.Fatalf("the buyer's totals: %v", bt)
	}
	bo := saleRow(t, bl, ref)
	if bo["kind"] != "order" || bo["state"] != "part_paid" || len(bo["references"].([]any)) != 2 || bo["id"] != po {
		t.Fatalf("the buyer's purchase, with its bill: %v", bo)
	}
	bp := buyer.must(200, "GET", bbase+"/"+po, nil)
	pay := stepsOf(bp, "payment")
	if bp["title"] != "Purchase order "+ref || len(pay) != 1 || pay[0]["message_id"] == nil ||
		pay[0]["doc"].(map[string]any)["pdf_path"] != "/v1/link-chats/"+buyerLink+"/receipts/"+pay[0]["doc"].(map[string]any)["id"].(string)+"/pdf" {
		t.Fatalf("the buyer's sale: %v", bp)
	}
	// Titled from the buyer's view; the boxes keep the references.
	if o := stepsOf(bp, "order"); len(o) != 1 || o[0]["title"] != "You ordered" || o[0]["doc"].(map[string]any)["label"] != "Purchase order" ||
		o[0]["doc"].(map[string]any)["number"] != ref || pay[0]["title"] != "You paid ₦20,000" || pay[0]["doc"].(map[string]any)["label"] != "Their receipt" {
		t.Fatalf("the buyer's words: %v %v", o, pay)
	}
	if b := stepsOf(bp, "invoice"); len(b) != 1 || b[0]["title"] != "Dangote Stores billed you" || b[0]["doc"].(map[string]any)["label"] != "Their invoice" {
		t.Fatalf("the buyer's bill words: %v", b)
	}
	if b := stepsOf(bp, "invoice"); len(b) != 1 || b[0]["doc"].(map[string]any)["type"] != "bill" || b[0]["message_id"] == nil {
		t.Fatalf("the buyer's bill step: %v", b)
	}
	if a := bp["actions"].(map[string]any); a["pay"] == nil || a["pay"].(map[string]any)["bill_id"] == nil || a["pay"].(map[string]any)["amount_kobo"] != float64(4000000) {
		t.Fatalf("the buyer's Pay: %v", a)
	}
	billID := stepsOf(bp, "invoice")[0]["doc"].(map[string]any)["id"].(string)
	for path, pages := range map[string]int{bbase + "/" + po + "/pdf": 3, bbase + "/" + po + "/order/pdf": 1, bbase + "/" + po + "/invoices/" + billID + "/pdf": 1} {
		if st, _, body := buyer.rawGet(t, path); st != 200 || pdfPages(body) != pages {
			t.Errorf("%s: %d, %d pages, want %d", path, st, pdfPages(body), pages)
		}
	}
	var crossed int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(DISTINCT tenant_id) FROM audit_log WHERE action = 'link.bill.sale'`).Scan(&crossed); err != nil || crossed != 2 {
		t.Errorf("the crossing audited in %d chains: %v", crossed, err)
	}
	// Another business sees none of it.
	other := w.tenant(t, "Bisi Foods", "bisi@sales.test")
	other.must(404, "GET", bbase, nil)
	other.must(404, "GET", bbase+"/"+po+"/pdf", nil)
	buyer.must(404, "GET", bbase+"/"+uuid.NewString(), nil)
	buyer.must(400, "GET", bbase+"?side=middle", nil)
}

// Receipts for payments counted before receipts were issued (§6.8,
// migration 01498): once, in the order they were paid, numbered by the
// year each was paid in after the receipts already issued; told already,
// so nothing goes into any chat; voided where the payment was undone; a
// school's term invoice gets none; run again, nothing more.
func TestReceiptsBackfill(t *testing.T) {
	ctx := context.Background()
	w := newPay5World(t)
	biz := w.biz
	const phone = "+2348031152121"
	tolu, _ := w.walletPerson(t, phone, "Tolu Ade", true, false)
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	year := receiptYear()
	// A receipt issued as payments are now.
	now := w.invoice(t, phone, 50000)
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{biz}, func(tx pgx.Tx) error {
		_, err := w.srv.Invoices.CountPayment(ctx, tx, biz, now, invoicing.PaymentIn{AmountKobo: 50000, PaymentID: "cash-now", How: "manual", By: "user:owner"})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.srv.TellReceipts(ctx); err != nil {
		t.Fatal(err)
	}
	lines := w.count(t, `SELECT count(*) FROM chat_history WHERE tenant_id = $1 AND kind = 'customer_receipt'`, w.biz)
	// Past payments, as they were kept before receipts: one last year, one
	// since undone; a school's; an order's part; an order paid at its
	// checkout.
	old := w.invoice(t, phone, 100000)
	school := w.invoice(t, phone, 80000)
	p1, p2, p2u, ps := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	last := year - 1
	w.exec(t, `INSERT INTO customer_invoice_payments (id, tenant_id, invoice_id, amount_kobo, payment_id, how, by, created_at) VALUES
		($1, $4, $5, 30000, 'old-1', 'manual', 'user:owner', make_timestamptz($7, 6, 1, 10, 0, 0, 'Africa/Lagos')),
		($2, $4, $5, 20000, 'old-2', 'manual', 'user:owner', make_timestamptz($8, 1, 2, 10, 0, 0, 'Africa/Lagos')),
		($3, $4, $6, 80000, 'old-3', 'manual', 'user:owner', make_timestamptz($8, 1, 4, 10, 0, 0, 'Africa/Lagos'))`,
		p1, p2, ps, w.biz, old, school, last, year)
	w.exec(t, `INSERT INTO customer_invoice_payments (id, tenant_id, invoice_id, amount_kobo, payment_id, how, by, undoes, created_at) VALUES
		($1, $2, $3, 20000, 'old-2', 'manual', 'user:owner', $4, make_timestamptz($5, 1, 3, 10, 0, 0, 'Africa/Lagos'))`, p2u, w.biz, old, p2, year)
	ref := w.order(t, tolu, chat)
	ref2 := w.order(t, tolu, chat)
	w.exec(t, `UPDATE storefront_orders SET status = 'accepted', paid_kobo = 100000, decided_at = now() WHERE tenant_id = $1 AND reference = $2`, w.biz, ref)
	w.exec(t, `UPDATE storefront_orders SET status = 'paid', paid_kobo = 450000, payment_ref = 'chk_1', paid_at = make_timestamptz($3, 1, 6, 10, 0, 0, 'Africa/Lagos')
		WHERE tenant_id = $1 AND reference = $2`, w.biz, ref2, year)
	// Rows whose other rows are not this test's (a money log entry, a
	// school's term and student), their keys not checked.
	tx, err := w.env.DB.Admin.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{`SET LOCAL session_replication_role = replica`,
		`INSERT INTO school_term_invoices (tenant_id, term_id, student_id, class_id, invoice_id, created_by) VALUES ('` + w.biz.String() + `', gen_random_uuid(), gen_random_uuid(), gen_random_uuid(), '` + school + `', 'test')`,
		`INSERT INTO storefront_order_payments (id, tenant_id, order_id, entry_id, amount_kobo, how, by, created_at)
		 SELECT gen_random_uuid(), tenant_id, id, gen_random_uuid(), 100000, 'manual', 'user:owner', make_timestamptz(` + fmt.Sprint(year) + `, 1, 5, 10, 0, 0, 'Africa/Lagos')
		   FROM storefront_orders WHERE reference = '` + ref + `'`} {
		if _, err := tx.Exec(ctx, q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	// The past payments are up to 6 January's, which may not have come yet.
	w.exec(t, `INSERT INTO receipt_backfill_due (tenant_id, before) VALUES ($1, GREATEST(now(), make_timestamptz($2, 1, 7, 10, 0, 0, 'Africa/Lagos')))`, w.biz, year)
	if n := w.count(t, `SELECT count(*) FROM taskiem_receipt_backfill_due(10)`); n != 1 {
		t.Fatalf("due: %d", n)
	}

	did, err := w.srv.BackfillReceipts(ctx)
	if err != nil || did.Issued != 4 || did.Voided != 1 {
		t.Fatalf("backfilled %+v: %v", did, err)
	}
	type rc struct {
		number, method                string
		amount, left                  int64
		told, voided, voidTold, order bool
	}
	got := map[string]rc{}
	rows, err := w.env.DB.Admin.Query(ctx, `SELECT COALESCE(part_id::text, 'order'), number, method, amount_kobo, left_kobo, told_at IS NOT NULL, voided_at IS NOT NULL,
		void_told_at IS NOT NULL, order_id IS NOT NULL FROM customer_receipts WHERE tenant_id = $1 AND issued_by = 'system:receipts-backfill'`, w.biz)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var k string
		var r rc
		if err := rows.Scan(&k, &r.number, &r.method, &r.amount, &r.left, &r.told, &r.voided, &r.voidTold, &r.order); err != nil {
			t.Fatal(err)
		}
		if r.order && k != "order" {
			k = "order-part"
		}
		got[k] = r
	}
	rows.Close()
	// This year's live receipt was numbered before the backfill ran: this
	// year's past ones take their own series after it, never interleaved;
	// last year's had none, and keep the year's own.
	want := map[string]rc{
		p1.String():  {number: fmt.Sprintf("RCT-%d-0001", last), method: "other", amount: 30000, left: 70000, told: true},
		p2.String():  {number: fmt.Sprintf("RCT-%d-P0001", year), method: "other", amount: 20000, left: 70000, told: true, voided: true, voidTold: true},
		"order-part": {number: fmt.Sprintf("RCT-%d-P0002", year), method: "other", amount: 100000, left: 350000, told: true, order: true},
		"order":      {number: fmt.Sprintf("RCT-%d-P0003", year), method: "card", amount: 450000, left: 0, told: true, order: true},
	}
	if len(got) != len(want) {
		t.Fatalf("backfilled receipts: %+v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: %+v, want %+v", k, got[k], v)
		}
	}
	if n := w.count(t, `SELECT count(*) FROM customer_receipts WHERE invoice_id = $1`, school); n != 0 {
		t.Errorf("a school's term invoice given %d receipts", n)
	}
	// Nothing sent into any chat.
	if n, err := w.srv.TellReceipts(ctx); err != nil || n != 0 {
		t.Fatalf("told %d: %v", n, err)
	}
	if n := w.count(t, `SELECT count(*) FROM chat_history WHERE tenant_id = $1 AND kind = 'customer_receipt'`, w.biz); n != lines {
		t.Errorf("the Taskiem chat told of past payments: %d lines, was %d", n, lines)
	}
	// Done: its row gone; again, nothing more.
	if n := w.count(t, `SELECT count(*) FROM receipt_backfill_due`); n != 0 {
		t.Fatalf("still due: %d", n)
	}
	w.exec(t, `INSERT INTO receipt_backfill_due (tenant_id, before) VALUES ($1, GREATEST(now(), make_timestamptz($2, 1, 7, 10, 0, 0, 'Africa/Lagos')))`, w.biz, year)
	if did, err := w.srv.BackfillReceipts(ctx); err != nil || did.Issued != 0 {
		t.Fatalf("again: %+v %v", did, err)
	}
	// The sale of the invoice paid last year shows its receipt.
	thread := w.owner.must(200, "POST", "/v1/customer-chats/app", map[string]any{"reference": ref})["id"].(string)
	list := w.owner.must(200, "GET", "/v1/customer-chats/"+thread+"/sales", nil)
	var oldNumber string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT number FROM customer_invoices WHERE id = $1`, old).Scan(&oldNumber); err != nil {
		t.Fatal(err)
	}
	if s := saleRow(t, list, oldNumber); s["receipts"] != float64(1) {
		t.Fatalf("the old invoice's sale: %v", s)
	}
}
