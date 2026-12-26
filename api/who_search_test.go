package api_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/whatsapp"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// Who a name means when a debt or a payment is recorded (who_search.go):
// a linked business is found by its name, its debt kept private (no bill
// in the other business) with the choice to invoice it instead, and the
// next debt and a payment go to the same private record; a saved person is
// found by their title, and becomes a customer of the book under their
// phone; the phone and web search offers both, and a payment to one found
// so makes them a customer of the book.
func TestWhoSearchDebtsAndPayments(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	seller, buyer, _, buyerID := linkedPair(t, w)
	const sn, bn = "+2348010000461", "+2348010000462"
	w.bind(t, seller, sn)
	w.bind(t, buyer, bn)
	w.say(t, sn, "credit terms 14 days")
	w.say(t, bn, "credit terms none")
	bills := func() int {
		t.Helper()
		var n int
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM customer_invoices WHERE customer_id LIKE 'key:link:%'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		var b int
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM bills WHERE tenant_id = $1`, buyerID).Scan(&b); err != nil {
			t.Fatal(err)
		}
		return n + b
	}

	// The buyer buys from the seller: a linked business, found by its name,
	// not "new"; private, with Invoice offered.
	r := w.say(t, sn, "Ada's Kitchen owes me 5,000 for a refund that never happened")
	if strings.Contains(r, "is new") || !strings.Contains(r, "Record that Ada's Kitchen owes ₦5,000?") ||
		!strings.Contains(r, "Only your business sees this") || !strings.Contains(r, "*invoice*") {
		t.Fatalf("linked business: %q", r)
	}
	if r := w.say(t, sn, "yes"); !strings.Contains(r, "Recorded: Ada's Kitchen owes ₦5,000") {
		t.Fatalf("recorded: %q", r)
	}
	if n := bills(); n != 0 {
		t.Fatalf("a private debt reached the other business: %d", n)
	}
	var records int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM invoice_customers WHERE link_business = $1`, buyerID).Scan(&records); err != nil || records != 1 {
		t.Fatalf("the private record: %d %v", records, err)
	}
	// Again: the same record, what it owes counted together.
	if r := w.say(t, sn, "Ada's Kitchen owes 1,000"); !strings.Contains(r, "₦6,000 in all") || !strings.Contains(r, "*invoice*") {
		t.Fatalf("second debt: %q", r)
	}
	w.say(t, sn, "yes")
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM invoice_customers WHERE link_business = $1`, buyerID).Scan(&records); err != nil || records != 1 {
		t.Fatalf("one private record: %d %v", records, err)
	}
	// Invoice instead: the debt becomes an invoice into their bills, read
	// back for yes; nothing recorded privately.
	if r := w.say(t, sn, "Ada's Kitchen owes 2,000 for crates"); !strings.Contains(r, "*invoice*") {
		t.Fatalf("third: %q", r)
	}
	if r := w.say(t, sn, "invoice"); !strings.Contains(r, "Send Ada's Kitchen, a business on Taskiem you are linked with, an invoice for ₦2,000: crates?") {
		t.Fatalf("invoice instead: %q", r)
	}
	if r := w.say(t, sn, "no"); r == "" {
		t.Fatal("no answer to no")
	}
	// A payment: on the private record; their Taskiem invoices untouched.
	if r := w.say(t, sn, "Ada's Kitchen paid 2,000 cash"); !strings.Contains(r, "Record ₦2,000 from Ada's Kitchen in cash?") ||
		!strings.Contains(r, "Ada's Kitchen will owe ₦4,000") || !strings.Contains(r, "This is your own record of Ada's Kitchen") {
		t.Fatalf("paid: %q", r)
	}
	if r := w.say(t, sn, "yes"); !strings.Contains(r, "Ada's Kitchen owes ₦4,000 now") {
		t.Fatalf("paid recorded: %q", r)
	}

	// The buyer's side: the seller sells to it, buys nothing from it, so a
	// private debt with no Invoice.
	if r := w.say(t, bn, "Dangote Stores owes 300"); !strings.Contains(r, "Only your business sees this") || strings.Contains(r, "*invoice*") {
		t.Fatalf("supplier: %q", r)
	}
	w.say(t, bn, "cancel")

	// A saved person, by their title: no phone asked, theirs is kept.
	seller.must(201, "POST", "/v1/saved", map[string]any{"kind": "person", "name": "bisi", "title": "Bisi Ade", "details": map[string]any{"phone": "08031234560"}})
	r = w.say(t, sn, "Bisi Ade owes 700")
	if strings.Contains(r, "is new") || !strings.Contains(r, "Record that Bisi Ade owes ₦700?") || strings.Contains(r, "Only your business sees this") {
		t.Fatalf("saved person: %q", r)
	}
	w.say(t, sn, "yes")
	book := seller.must(200, "GET", "/v1/debtors/search?q=Bisi%20Ade", nil)["matches"].([]any)
	if len(book) != 1 || book[0].(map[string]any)["book"] == nil || !strings.HasSuffix(book[0].(map[string]any)["phone"].(string), "4560") {
		t.Fatalf("Bisi in the book with her phone, once: %v", book)
	}

	// The phone and web search: someone saved, not yet in the book, by a
	// ref a payment takes.
	seller.must(201, "POST", "/v1/saved", map[string]any{"kind": "person", "name": "tunde", "title": "Tunde Bakare", "details": map[string]any{"phone": "08031234561"}})
	found := seller.must(200, "GET", "/v1/debtors/search?q=Tunde", nil)["matches"].([]any)
	if len(found) != 1 || found[0].(map[string]any)["from"] != "saved" || !strings.HasPrefix(found[0].(map[string]any)["customer_id"].(string), "saved:") {
		t.Fatalf("saved in the search: %v", found)
	}
	paid := seller.must(200, "POST", "/v1/debtors/payments", map[string]any{"customer_id": found[0].(map[string]any)["customer_id"], "amount_kobo": 50000, "how": "cash"},
		"Idempotency-Key", "tunde-paid")
	if paid == nil {
		t.Fatal("no answer")
	}
	again := seller.must(200, "GET", "/v1/debtors/search?q=Tunde", nil)["matches"].([]any)
	if len(again) != 1 || again[0].(map[string]any)["from"] != nil || again[0].(map[string]any)["credit_kobo"] != float64(50000) {
		t.Fatalf("Tunde in the book with his credit: %v", again)
	}
	// The linked business in the search: its private record, once.
	ada := seller.must(200, "GET", "/v1/debtors/search?q=Ada", nil)["matches"].([]any)
	if len(ada) != 1 || ada[0].(map[string]any)["owed_kobo"] != float64(400000) {
		t.Fatalf("the linked business's record, once: %v", ada)
	}
}

// A customer who chatted with the business, never invoiced nor in the
// book, is found by their name in the search; a payment to them makes them
// a customer of the book under their number.
func TestWhoSearchCustomerChat(t *testing.T) {
	w := newOrderSetup(t, false)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	body := bytes.Replace(whatsapptest.Delivery(pnA, "+2348035556666", "wamid.ngozi", whatsapptest.Text("Hello")), []byte(`"Someone"`), []byte(`"Ngozi Bakery"`), 1)
	if st, raw := w.post(t, "/channels/whatsapp", body, whatsapp.Sign(waSecret, body)); st != 200 {
		t.Fatalf("delivery: %d %s", st, raw)
	}
	found := w.alpha.must(200, "GET", "/v1/debtors/search?q=Ngozi%20Bakery", nil)["matches"].([]any)
	if len(found) != 1 || found[0].(map[string]any)["from"] != "chat" || !strings.HasSuffix(found[0].(map[string]any)["phone"].(string), "6666") {
		t.Fatalf("the customer who chatted: %v", found)
	}
	w.alpha.must(200, "POST", "/v1/debtors/payments", map[string]any{"customer_id": found[0].(map[string]any)["customer_id"], "amount_kobo": 30000, "how": "cash"},
		"Idempotency-Key", "ngozi-paid")
	again := w.alpha.must(200, "GET", "/v1/debtors/search?q=Ngozi%20Bakery", nil)["matches"].([]any)
	if len(again) != 1 || again[0].(map[string]any)["from"] != nil || again[0].(map[string]any)["book"] == nil || again[0].(map[string]any)["credit_kobo"] != float64(30000) {
		t.Fatalf("in the book with their credit, once: %v", again)
	}
}

// "I want to issue an invoice to <a linked business> for testing Taskiem",
// with a customer called Taskiem in the book: the invoice is for the linked
// business named after "to", never the name in what it is for; and it goes
// into its bills, with no phone or email asked.
func TestInvoiceToLinkedBusinessByName(t *testing.T) {
	w := newWAWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	seller, _, _, _ := linkedPair(t, w)
	const sn = "+2348010000471"
	w.bind(t, seller, sn)
	w.say(t, sn, "credit terms none")
	w.say(t, sn, "Taskiem owes 100")
	w.say(t, sn, "skip")
	w.say(t, sn, "yes")
	r := w.say(t, sn, "I want to issue an invoice to Ada's Kitchen for testing Taskiem")
	if !strings.Contains(r, "Ada's Kitchen") || strings.Contains(r, "Send an invoice: Taskiem") {
		t.Fatalf("who the invoice is for: %q", r)
	}
	w.say(t, sn, "cancel")
	// The business's own name (in the book from testing) is never the
	// customer, wherever it is said.
	w.say(t, sn, "Dangote Stores owes 100")
	w.say(t, sn, "skip")
	w.say(t, sn, "yes")
	r = w.say(t, sn, "issue an invoice for testing Dangote Stores to Ada's Kitchen")
	if strings.Contains(r, "Send an invoice: Dangote Stores") {
		t.Fatalf("its own name as the customer: %q", r)
	}
	w.say(t, sn, "cancel")
	r = w.say(t, sn, "I want to issue an invoice to Ada's Kitchen for testing Taskiem")
	if strings.Contains(r, "How much") {
		r = w.say(t, sn, "50")
	}
	if !strings.Contains(r, "a business on Taskiem you are linked with") || strings.Contains(r, "phone number or email") {
		t.Fatalf("into its bills, nothing asked: %q", r)
	}
}

// The model is told who the business is (never the customer), the
// businesses linked with it by name, and only the customers the message
// itself names: never the rest of the book.
func TestModelToldTheBusinessesPeople(t *testing.T) {
	w := newWAWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	fake := &ai.Fake{Respond: func(req ai.Request) (*ai.Response, error) {
		return &ai.Response{Text: `{"kind":"cannot","command":"","reply":"Not that."}`}, nil
	}}
	w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN}, Model: fake}
	seller, _, _, _ := linkedPair(t, w)
	const sn = "+2348010000491"
	w.bind(t, seller, sn)
	w.say(t, sn, "credit terms none")
	for _, who := range []string{"Bisi Ade", "Zainab Musa"} {
		w.say(t, sn, who+" owes 100")
		w.say(t, sn, "skip")
		w.say(t, sn, "yes")
	}
	w.say(t, sn, "cancel") // the conversation so far is let go
	before := len(fake.Requests())
	w.say(t, sn, "could you sort out the bill for Bisi Ade and the crates for Ada's Kitchen please")
	reqs := fake.Requests()[before:]
	if len(reqs) == 0 {
		t.Fatal("the model was not asked")
	}
	p := ai.PromptText(reqs[0])
	for _, want := range []string{`This business is "Dangote Stores"`, `"Ada's Kitchen"`, `Customers of this business the message names: "Bisi Ade"`} {
		if !strings.Contains(p, want) {
			t.Fatalf("not told %q: %s", want, p)
		}
	}
	if strings.Contains(p, "Zainab") {
		i := strings.Index(p, "Zainab")
		t.Fatalf("a customer the message does not name was sent: …%s…", p[max(0, i-300):min(len(p), i+100)])
	}
}
