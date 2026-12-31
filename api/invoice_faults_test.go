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
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/sender"
)

// An invoice whose number has a / in it is opened, amended and voided by
// its number, as any other is.
func TestInvoiceNumberWithASlash(t *testing.T) {
	w := newWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	owner.must(200, "PUT", "/v1/invoice-settings", map[string]any{"prefix": "AK/26-", "next_number": 1, "connection": "main", "fee_paid_by": "business", "allow_part_payments": false})
	x := owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Bola", "phone": "+2348031234567"}, "amount_kobo": 900000})
	number := x["number"].(string)
	if !strings.HasPrefix(number, "AK/26-") {
		t.Fatalf("number %q", number)
	}
	path := "/v1/invoices/" + url.PathEscape(number)
	owner.must(200, "POST", path+"/send", nil, "Idempotency-Key", "s-1")
	if got := owner.must(200, "GET", path, nil)["invoice"].(map[string]any); got["id"] != x["id"] || got["status"] != "sent" {
		t.Fatalf("by its number: %v", got)
	}
	owner.must(201, "POST", path+"/amendments", map[string]any{"kind": "discount", "description": "Goodwill", "amount_kobo": 100000, "reason": "Late"})
	owner.must(200, "POST", path+"/void", map[string]any{"reason": "Twice"})
	owner.must(404, "GET", "/v1/invoices/AK%2F26-9999", nil)
}

// A payment recorded for a customer who owes nothing, and is in no book,
// answers with whose it is and that it is their credit.
func TestDebtPaymentOwesNothing(t *testing.T) {
	w := newWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	x := owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Efe Obi", "phone": "+2348031234567"}, "amount_kobo": 900000})
	owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", "s-1")
	customer := owner.must(200, "GET", "/v1/debtors", nil)["debtors"].([]any)[0].(map[string]any)["customer_id"].(string)
	pay := func(key string, kobo int) map[string]any {
		return owner.must(200, "POST", "/v1/debtors/payments", map[string]any{"customer_id": customer, "amount_kobo": kobo, "how": "cash"}, "Idempotency-Key", key)
	}
	pay("p-1", 900000)
	got := pay("p-2", 400000)
	if got["name"] != "Efe Obi" || got["credit_kobo"] != float64(400000) || len(got["parts"].([]any)) != 0 {
		t.Fatalf("owing nothing: %v", got)
	}
}

// A linked business is reminded from Debtors on its bill, once for a key;
// with every bill queried, nothing is sent and why is said.
func TestDebtorsRemindALinkedBusiness(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	w.srv.Invoices.Reminded = w.srv.InvoiceReminded
	w.srv.AccountRails = &linkRails{}
	seller, buyer, _, buyerID := linkedPair(t, w)
	x := seller.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Ada's Kitchen", "key": "link:" + buyerID}, "amount_kobo": 2500000})
	seller.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", "s-1")
	if n, err := w.srv.LinkMirrorTick(ctx); err != nil || n != 1 {
		t.Fatalf("mirrored %d: %v", n, err)
	}
	customer := seller.must(200, "GET", "/v1/debtors", nil)["debtors"].([]any)[0].(map[string]any)["customer_id"].(string)
	remind := func(key string) map[string]any {
		got := seller.must(200, "POST", "/v1/debtors/remind", map[string]any{"customer_id": customer}, "Idempotency-Key", key)
		w.srv.WaitBackground()
		return got
	}
	told := func() int {
		n := 0
		for _, raw := range buyer.must(200, "GET", "/v1/notifications", nil)["notifications"].([]any) {
			if body, _ := raw.(map[string]any)["body"].(string); strings.Contains(body, "You still have ₦25,000 to pay.") {
				n++
			}
		}
		return n
	}
	if got := remind("r-1"); got["sent"] != float64(1) || told() != 1 {
		t.Fatalf("reminded: %v, told %d", got, told())
	}
	var kept int
	if remind("r-1"); true {
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action = 'invoice.link_reminded'`).Scan(&kept); err != nil || kept != 1 || told() != 1 {
			t.Fatalf("the same press again: %d kept, told %d: %v", kept, told(), err)
		}
	}
	buyer.must(200, "POST", "/v1/bills/"+buyer.must(200, "GET", "/v1/bills", nil)["bills"].([]any)[0].(map[string]any)["id"].(string)+"/query", map[string]any{"reason": "Short by two bags"})
	got := remind("r-2")
	if why, _ := got["reminded"].([]any)[0].(map[string]any)["why"].(string); got["sent"] != float64(0) || !strings.Contains(why, "query") {
		t.Fatalf("queried: %v", got)
	}
}

// Money waiting in To match: a card in the chat stops asking once it is
// answered elsewhere, or its invoice is paid by other money; a suggestion
// for a paid invoice is not offered, and comes back when that payment is
// undone; a smaller payment names no customer's invoice; one recorded by
// hand and undone says whose it was.
func TestMoneyWaitingFollowsWhatWasDone(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	log := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test", MoneyLog: log,
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	tenant := tenantIDNamed(t, w.world, "Ada Foods")
	owner.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	m := &matching.Matcher{Invoices: w.srv.Invoices, PII: w.env.Vault, Considered: w.srv.MoneyInConsidered}
	invoice := func(name, phone string, kobo int) map[string]any {
		x := owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": name, "phone": phone}, "amount_kobo": kobo, "allow_part_payments": true})
		owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", "send-"+name)
		return x
	}
	heard := func(credit string, kobo int64, payer string) {
		t.Helper()
		if _, err := log.RecordEvent(ctx, tenant, "prod", "paystack", "main", "virtual_account.credited",
			map[string]any{"credit_id": credit, "reference": "VA-" + credit, "amount_kobo": kobo, "payer_name": payer}); err != nil {
			t.Fatal(err)
		}
		if err := m.Tick(ctx); err != nil {
			t.Fatal(err)
		}
	}
	suggestions := func() []any {
		return owner.must(200, "GET", "/v1/money/suggestions", nil)["suggestions"].([]any)
	}
	waiting := func() []any { return owner.must(200, "GET", "/v1/money/unmatched", nil)["payments"].([]any) }
	last := func() map[string]any { c := moneyCards(t, owner, "money_in"); return cardOf(c[len(c)-1]) }

	// Answered on To match: the card says so.
	bola := invoice("Bola Ade", "+2348031234567", 900000)
	heard("C-1", 900000, "BOLA ADE")
	if c := last(); c["state"] != "ask" {
		t.Fatalf("asks: %v", c)
	}
	owner.must(200, "POST", "/v1/money/suggestions/"+suggestions()[0].(map[string]any)["id"].(string)+"/confirm", nil)
	if c := last(); c["state"] != "matched" || c["done"] != "Matched to "+bola["number"].(string)+"." || c["suggestion"] != nil {
		t.Fatalf("after To match: %v", c)
	}

	// The invoice paid by cash since: not offered, the card asks which it is
	// for, and the money waits; the cash undone, it is offered again.
	chidi := invoice("Chidi Obi", "+2348031234568", 700000)
	heard("C-2", 700000, "CHIDI OBI")
	if len(suggestions()) != 1 {
		t.Fatalf("suggested: %v", suggestions())
	}
	var cash uuid.UUID
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		c, err := w.srv.Invoices.CountPayment(ctx, tx, tenant, chidi["id"].(string), invoicing.PaymentIn{AmountKobo: 700000, PaymentID: "cash-1", How: "manual", By: "user:ada"})
		cash = c.PaymentID
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(suggestions()) != 0 || len(waiting()) != 1 {
		t.Fatalf("paid by other money: %v, waiting %v", suggestions(), waiting())
	}
	if why, _ := waiting()[0].(map[string]any)["owed_why"].(string); strings.Contains(why, chidi["number"].(string)) {
		t.Fatalf("a paid invoice named: %q", why)
	}
	if c := last(); c["state"] != "none" || c["suggestion"] != nil {
		t.Fatalf("its card: %v", c)
	}
	owner.must(200, "POST", "/v1/invoices/"+chidi["id"].(string)+"/payments/"+cash.String()+"/undo", nil)
	if s := suggestions(); len(s) != 1 || len(waiting()) != 0 {
		t.Fatalf("the cash undone: %v, waiting %v", s, waiting())
	}
	owner.must(200, "POST", "/v1/money/suggestions/"+suggestions()[0].(map[string]any)["id"].(string)+"/confirm", nil)

	// A smaller payment from someone else: no customer's invoice named.
	zainab := invoice("Zainab Musa", "+2348031234569", 5000000)
	heard("C-3", 123400, "TUNDE BELLO")
	list := waiting()
	if len(list) != 1 || list[0].(map[string]any)["could_be_owed"] != true || strings.Contains(list[0].(map[string]any)["owed_why"].(string), zainab["number"].(string)) {
		t.Fatalf("a smaller payment: %v", list)
	}

	// Recorded by hand for Zainab, then undone on the invoice: whose it was.
	customer := owner.must(200, "GET", "/v1/debtors", nil)["debtors"].([]any)[0].(map[string]any)["customer_id"].(string)
	owner.must(200, "POST", "/v1/debtors/payments", map[string]any{"customer_id": customer, "amount_kobo": 600000, "how": "cash"}, "Idempotency-Key", "p-1")
	pays := owner.must(200, "GET", "/v1/invoices/"+zainab["id"].(string), nil)["invoice"].(map[string]any)["payments"].([]any)
	owner.must(200, "POST", "/v1/invoices/"+zainab["id"].(string)+"/payments/"+pays[0].(map[string]any)["id"].(string)+"/undo", nil)
	found := false
	for _, raw := range waiting() {
		if ref, _ := raw.(map[string]any)["reference"].(string); ref == "recorded by hand, paid by Z•••" {
			found = true
		} else if strings.Contains(ref, "api-paid") {
			t.Fatalf("the record's own code: %q", ref)
		}
	}
	if !found {
		t.Fatalf("undone: %v", waiting())
	}
}

// Asked for an account number in the app where the business has no
// payments connection, the business is told, once.
func TestCustomerInvoiceTransferUnavailable(t *testing.T) {
	w := newDoorShopWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	w.srv.Invoices.PayUnavailable = w.srv.InvoicePayUnavailable
	tolu, _ := w.personIn(t, "+2348031110043")
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	x := w.owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Tolu", "phone": "+2348031110043"}, "amount_kobo": 4500000}, "Idempotency-Key", "cu-1")
	w.owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", "cu-s-1")
	path := "/v1/me/chats/" + chat + "/invoices/" + x["id"].(string) + "/transfer"
	tolu.must(409, "POST", path, map[string]any{})
	tolu.must(409, "POST", path, map[string]any{})
	w.srv.WaitBackground()
	told := 0
	for _, raw := range w.owner.must(200, "GET", "/v1/notifications", nil)["notifications"].([]any) {
		if n := raw.(map[string]any); n["title"] == "A customer could not pay online" && strings.Contains(n["body"].(string), x["number"].(string)) {
			told++
		}
	}
	if told != 1 {
		t.Fatalf("told %d times, want once", told)
	}
}

// In chat: an invoice voided by the business's own numbers; a list of
// items with the day they are due; "no" to the contact question; a name
// that may be two people voids nothing and says so; "no" to applying new
// terms is answered.
func TestChatInvoiceWordsFaults(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	verifyPhone(t, w.world, owner, "phone", "business")
	const on = "+2348010000412"
	w.bind(t, owner, on)
	owner.must(200, "PUT", "/v1/invoice-settings", map[string]any{"prefix": "AK-", "next_number": 1, "connection": "main", "fee_paid_by": "business", "allow_part_payments": false})
	send := func(name, phone string, kobo int) string {
		x := owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": name, "phone": phone}, "amount_kobo": kobo})
		owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", "s-"+x["id"].(string))
		return x["number"].(string)
	}
	has := func(said, got string, want ...string) {
		t.Helper()
		for _, x := range want {
			if !strings.Contains(got, x) {
				t.Fatalf("%q: %q has no %q", said, got, x)
			}
		}
	}
	n := send("Femi Ade", "+2348031234561", 900000)
	for _, said := range []string{"void " + n, "void invoice " + strings.ToLower(n)} {
		has(said, w.say(t, on, said), n, "Femi Ade")
		w.say(t, on, "no")
	}
	// Two of his open: the last one, read back by his name.
	last := send("Femi Ade", "+2348031234561", 700000)
	has("the last for Femi", w.say(t, on, "void the last invoice for Femi"), last, "Femi Ade")
	w.say(t, on, "no")
	// Two people it may be: nothing voided, and said.
	send("Femi Bello", "+2348031234562", 500000)
	has("two Femis", w.say(t, on, "void the last invoice for Femi"), "Nothing was voided")

	r := w.say(t, on, "invoice Zainab cake 5,000 and delivery 1,500 by Friday")
	has("the contact asked", r, "phone number or email")
	has("no", w.say(t, on, "no"), "Not sent")
	w.say(t, on, "invoice Zainab cake 5,000 and delivery 1,500 by tomorrow")
	has("the items and the day", w.say(t, on, "+2348031234563"), "₦6,500", "Zainab", "Cake ₦5,000, Delivery ₦1,500", "Due ")
	w.say(t, on, "yes")
	var lines, due int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT jsonb_array_length(lines), due_on - (now() AT TIME ZONE 'Africa/Lagos')::date FROM customer_invoices WHERE total_kobo = 650000`).Scan(&lines, &due); err != nil || lines != 2 || due != 1 {
		t.Fatalf("made: %d lines, due in %d days: %v", lines, due, err)
	}
}
