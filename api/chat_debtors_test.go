package api_test

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// The debtor book in chat (decision 0060, R5): "Ada owes 5,000" records a
// notebook debt after the owner's credit terms and a yes; "Ada paid 2,000
// cash" counts cash towards it, oldest first, the extra kept as credit;
// "who owes me?" lists one balance per customer; a transfer into an
// account Taskiem does not see is entered under that account's name; two
// customers of one name are picked by number; a phone given later is
// kept; someone without invoice.manage is refused.
func TestChatDebtorBook(t *testing.T) {
	w := newWAWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	owner := w.tenant(t, "Mama Put", "owner@mamaput.test")
	const on, bn, cn, vn = "+2348010000051", "+2348010000052", "+2348010000053", "+2348010000054"
	w.bind(t, owner, on)
	w.bind(t, w.member(t, owner, "bisi@mamaput.test", "admin"), bn)
	w.bind(t, w.member(t, owner, "chidi@mamaput.test", "admin"), cn)
	vic := w.member(t, owner, "vic@mamaput.test", "viewer")
	w.bind(t, vic, vn)
	all := func(from, text string) string {
		t.Helper()
		var out []string
		for _, m := range w.send(t, from, whatsapptest.Text(text)) {
			out = append(out, m.Text)
		}
		return strings.Join(out, "\n")
	}
	invoice := func(number string) map[string]any {
		t.Helper()
		return owner.must(200, "GET", "/v1/invoices/"+number, nil)["invoice"].(map[string]any)
	}

	if r := w.say(t, vn, "Ada owes 5,000"); !strings.Contains(r, "invoice.manage") {
		t.Errorf("viewer: %q", r)
	}
	if r := w.say(t, on, "who owes me?"); !strings.Contains(r, "Nobody owes you") {
		t.Errorf("nobody: %q", r)
	}

	// A new customer: the phone asked once (skipped), the owner's terms
	// asked once, then the read-back and yes.
	if r := w.say(t, on, "Ada owes 5,000"); !strings.Contains(r, "Ada is new") || !strings.Contains(r, "*skip*") {
		t.Fatalf("new customer: %q", r)
	}
	if r := w.say(t, on, "skip"); !strings.Contains(r, "How long do you give customers to pay") || !strings.Contains(r, "2. 14 days") || !strings.Contains(r, "4. No fixed time") {
		t.Fatalf("terms asked: %q", r)
	}
	r := all(on, "2")
	if !strings.Contains(r, "Customers now have 14 days") || !strings.Contains(r, "Record that Ada owes ₦5,000?") || !strings.Contains(r, "Due ") ||
		!strings.Contains(r, "Ada will owe ₦5,000 in all") {
		t.Fatalf("read back: %q", r)
	}
	if r := w.say(t, on, "yes"); !strings.Contains(r, "Recorded: Ada owes ₦5,000 (INV-0001)") {
		t.Fatalf("recorded: %q", r)
	}
	x := invoice("INV-0001")
	if x["status"] != "recorded" || x["kind"] != "credit" || x["due_on"] == nil || x["sent_at"] != nil {
		t.Fatalf("the line: %v", x)
	}
	// A second debt: the terms are not asked again.
	if r := w.say(t, on, "Ada owes 1,000 for soap"); !strings.Contains(r, "Record that Ada owes ₦1,000?") || !strings.Contains(r, "₦6,000 in all") {
		t.Fatalf("second: %q", r)
	}
	w.say(t, on, "yes")

	// Cash: counted oldest first; the money is in the log.
	if r := w.say(t, bn, "Ada paid 2,000 cash"); !strings.Contains(r, "Record ₦2,000 from Ada in cash?") || !strings.Contains(r, "Ada will owe ₦4,000") {
		t.Fatalf("paid read back: %q", r)
	}
	if r := w.say(t, bn, "yes"); !strings.Contains(r, "Recorded ₦2,000 from Ada. Ada owes ₦4,000 now.") {
		t.Fatalf("paid: %q", r)
	}
	if x := invoice("INV-0001"); x["status"] != "part_paid" || x["paid_kobo"] != float64(200000) {
		t.Fatalf("oldest first: %v", x)
	}
	var cash int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM money_entries WHERE kind = 'cash' AND direction = 'in' AND amount_kobo = 200000`).Scan(&cash); err != nil || cash != 1 {
		t.Errorf("cash in the log: %d %v", cash, err)
	}
	if r := w.say(t, bn, "who owes me"); !strings.Contains(r, "Who owes you: ₦4,000 in all, from 1.") || !strings.Contains(r, "1. Ada: ₦4,000 (2 open)") {
		t.Fatalf("who owes: %q", r)
	}

	// A transfer into an account Taskiem does not see: named once, entered
	// under it, counted now.
	if r := w.say(t, cn, "Ada paid 1,000 transfer"); !strings.Contains(r, "Into which account") || !strings.Contains(r, "1. Another account") {
		t.Fatalf("which account: %q", r)
	}
	if r := w.say(t, cn, "1"); !strings.Contains(r, "gtbank/shop") {
		t.Fatalf("name it: %q", r)
	}
	if r := w.say(t, cn, "GTBank Shop"); !strings.Contains(r, "small letters") {
		t.Errorf("bad name: %q", r)
	}
	if r := w.say(t, cn, "gtbank/shop"); !strings.Contains(r, "by transfer into gtbank/shop") {
		t.Fatalf("transfer read back: %q", r)
	}
	if r := w.say(t, cn, "yes"); !strings.Contains(r, "Ada owes ₦3,000 now") {
		t.Fatalf("transfer: %q", r)
	}
	var entered int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM money_entries WHERE channel = 'gtbank/shop' AND source = 'entered'`).Scan(&entered); err != nil || entered != 1 {
		t.Errorf("entered transfer: %d %v", entered, err)
	}

	// More than she owes: the extra is her credit.
	if r := w.say(t, on, "Ada paid 4,000 cash"); !strings.Contains(r, "₦1,000 more than they owe is kept as their credit") {
		t.Fatalf("over: %q", r)
	}
	if r := w.say(t, on, "yes"); !strings.Contains(r, "Ada owes ₦0 now") || !strings.Contains(r, "Credit kept for them: ₦1,000") {
		t.Fatalf("credit: %q", r)
	}
	if x := invoice("INV-0002"); x["status"] != "paid" {
		t.Errorf("both paid: %v", x)
	}

	// Names: the exact one, else a numbered pick, or someone new.
	if r := w.say(t, bn, "Ada owes 500"); !strings.Contains(r, "Record that Ada owes ₦500") {
		t.Fatalf("one Ada: %q", r)
	}
	w.say(t, bn, "cancel")
	// A longer name of someone in the book may be them: asked, with
	// Someone new.
	if r := w.say(t, bn, "Ada Obi owes 700"); !strings.Contains(r, "Which Ada Obi?") || !strings.Contains(r, "1. Ada") || !strings.Contains(r, "2. Someone new") {
		t.Fatalf("may be Ada: %q", r)
	}
	if r := w.say(t, bn, "2"); !strings.Contains(r, "Ada Obi is new") {
		t.Fatalf("someone new: %q", r)
	}
	w.say(t, bn, "skip")
	w.say(t, bn, "yes")
	// The exact name is one customer; words several names start are a
	// pick, who owes more first.
	if r := w.say(t, cn, "Ad owes 300"); !strings.Contains(r, "Which Ad?") || !strings.Contains(r, "1. Ada Obi") || !strings.Contains(r, "2. Ada:") || !strings.Contains(r, "3. Someone new") {
		t.Fatalf("pick: %q", r)
	}
	if r := w.say(t, cn, "1"); !strings.Contains(r, "Record that Ada Obi owes ₦300?") || !strings.Contains(r, "₦1,000 in all") {
		t.Fatalf("picked: %q", r)
	}
	w.say(t, cn, "yes")

	// A statement, and a phone given later.
	if r := w.say(t, on, "balance ada obi"); !strings.Contains(r, "Ada Obi owes ₦1,000:") || !strings.Contains(r, "INV-0003: ₦700") {
		t.Fatalf("statement: %q", r)
	}
	if r := w.say(t, on, "Ada Obi's number is 0803 123 4567"); !strings.Contains(r, "Ada Obi's number is +234") || strings.Contains(r, "1234567") {
		t.Fatalf("phone: %q", r)
	}
	if c := invoice("INV-0003")["customer"].(map[string]any); c["phone"] == nil {
		t.Errorf("the phone on her line: %v", c)
	}
	if r := w.say(t, on, "credit terms 30 days"); !strings.Contains(r, "Customers now have 30 days") || !strings.Contains(r, "Apply them to the debts already recorded too (2 open)") {
		t.Fatalf("terms changed: %q", r)
	}
	if r := w.say(t, on, "yes"); !strings.Contains(r, "open debts now follow these terms (2 changed)") {
		t.Errorf("applied: %q", r)
	}
	if r := w.say(t, vn, "who owes me?"); !strings.Contains(r, "Who owes you: ₦1,000 in all") {
		t.Errorf("viewer reads: %q", r)
	}

	// On the web: the notebook debts listed apart, a customer's statement,
	// and the credit terms.
	if l := owner.must(200, "GET", "/v1/invoices?kind=credit", nil)["invoices"].([]any); len(l) != 4 {
		t.Errorf("credit list: %d", len(l))
	}
	owner.must(200, "GET", "/v1/invoices?status=recorded", nil)
	owner.must(400, "GET", "/v1/invoices?kind=loan", nil)
	st := owner.must(200, "GET", "/v1/invoices/INV-0003/customer", nil)
	if st["owed_kobo"] != float64(100000) || len(st["open"].([]any)) != 2 || st["open"].([]any)[0].(map[string]any)["kind"] != "credit" {
		t.Errorf("statement: %v", st)
	}
	vic.must(403, "PUT", "/v1/invoice-settings/credit-terms", map[string]any{"credit_days": 7})
	if r := owner.must(200, "PUT", "/v1/invoice-settings/credit-terms", map[string]any{"credit_days": 21, "apply_open": true}); r["applied"] != float64(2) ||
		r["settings"].(map[string]any)["credit_days"] != float64(21) {
		t.Errorf("credit terms: %v", r)
	}
	owner.must(400, "PUT", "/v1/invoice-settings/credit-terms", map[string]any{"credit_days": 400})

	// Her balance in one message: read back, sent once, her lines sent
	// with it, her payment link in it.
	if r := w.say(t, vn, "send Ada Obi her balance"); !strings.Contains(r, "invoice.manage") {
		t.Errorf("viewer sends: %q", r)
	}
	if r := w.say(t, on, "send Ada her balance"); !strings.Contains(r, "Ada owes nothing") {
		t.Errorf("nothing owed: %q", r)
	}
	r = w.say(t, on, "send Ada Obi her balance")
	if !strings.Contains(r, "Send Ada Obi what they owe, ₦1,000 (INV-0003, INV-0004), to •••567, with a link to pay it, all or part?") ||
		!strings.Contains(r, "notebook debts will show as sent (2)") || strings.Contains(r, "1234567") {
		t.Fatalf("send read back: %q", r)
	}
	if r := w.say(t, on, "yes"); !strings.Contains(r, "Sent Ada Obi their balance of ₦1,000 by SMS") {
		t.Fatalf("sent: %q", r)
	}
	if x := invoice("INV-0003"); x["status"] != "sent" || x["sent_at"] == nil {
		t.Errorf("sent with it: %v", x)
	}
	var links int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM invoice_customer_links`).Scan(&links); err != nil || links != 1 {
		t.Errorf("her link: %d %v", links, err)
	}
	// Someone with no phone yet is asked for one first.
	w.say(t, on, "Bola owes 200")
	w.say(t, on, "skip")
	w.say(t, on, "yes")
	if r := w.say(t, on, "send balance to Bola"); !strings.Contains(r, "Bola has no phone number yet") {
		t.Errorf("no phone: %q", r)
	}
}

// A customer of a sent invoice is offered when their name is looked up:
// chosen, they join the book as their phone's customer, so a notebook line
// and the invoice sent to them are one balance. Someone new given a phone
// that invoices were sent to owes those too.
func TestChatDebtorBookSentInvoices(t *testing.T) {
	w := newWAWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	owner := w.tenant(t, "Kemi Wears", "owner@kemiwears.test")
	const on = "+2348010000071"
	w.bind(t, owner, on)
	all := func(text string) string {
		t.Helper()
		var out []string
		for _, m := range w.send(t, on, whatsapptest.Text(text)) {
			out = append(out, m.Text)
		}
		return strings.Join(out, "\n")
	}
	send := func(name, phone string, kobo int, key string) {
		t.Helper()
		x := owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": name, "phone": phone}, "amount_kobo": kobo})
		owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", key)
	}
	invoice := func(number string) map[string]any {
		t.Helper()
		return owner.must(200, "GET", "/v1/invoices/"+number, nil)["invoice"].(map[string]any)
	}
	send("Kemi Bello", "+2348035550101", 250000, "k1")

	// One customer found, from her invoice: asked which Kemi (another may
	// be meant), the line joins hers.
	if r := w.say(t, on, "Kemi owes 1,000"); !strings.Contains(r, "Which Kemi?") || !strings.Contains(r, "1. Kemi Bello") || !strings.Contains(r, "2. Someone new") {
		t.Fatalf("which Kemi: %q", r)
	}
	if r := w.say(t, on, "1"); !strings.Contains(r, "How long do you give customers to pay") {
		t.Fatalf("terms first: %q", r)
	}
	if r := all("4"); !strings.Contains(r, "Record that Kemi Bello owes ₦1,000?") || !strings.Contains(r, "₦3,500 in all") {
		t.Fatalf("read back: %q", r)
	}
	if r := w.say(t, on, "yes"); !strings.Contains(r, "INV-0002") || !strings.Contains(r, "₦3,500") {
		t.Fatalf("recorded: %q", r)
	}
	if c := invoice("INV-0002")["customer"].(map[string]any); c["phone"] == nil || c["key"] != nil {
		t.Errorf("her line: %v", c)
	}
	if r := w.say(t, on, "who owes me"); !strings.Contains(r, "Who owes you: ₦3,500 in all, from 1.") || !strings.Contains(r, "(2 open)") {
		t.Fatalf("one balance: %q", r)
	}
	// Paid: oldest first, so the invoice sent to her.
	w.say(t, on, "Kemi paid 500 cash")
	if r := w.say(t, on, "yes"); !strings.Contains(r, "Kemi Bello owes ₦3,000 now") {
		t.Fatalf("paid: %q", r)
	}
	if x := invoice("INV-0001"); x["status"] != "part_paid" {
		t.Errorf("the invoice first: %v", x)
	}

	// Two of a name: the book's own first, then the customer of an invoice.
	send("Kemi Ade", "+2348035550102", 50000, "k2")
	if r := w.say(t, on, "Kemi owes 300"); !strings.Contains(r, "1. Kemi Bello") || !strings.Contains(r, "2. Kemi Ade") || !strings.Contains(r, "3. Someone new") {
		t.Fatalf("pick: %q", r)
	}
	if r := w.say(t, on, "2"); !strings.Contains(r, "Record that Kemi Ade owes ₦300?") || !strings.Contains(r, "₦800 in all") {
		t.Fatalf("picked: %q", r)
	}
	if r := w.say(t, on, "yes"); !strings.Contains(r, "₦800") {
		t.Fatalf("recorded for Kemi Ade: %q", r)
	}
	if r := w.say(t, on, "Kemi Ade's number is 0803 555 0109"); !strings.Contains(r, "has a phone number in the book already") {
		t.Errorf("a second number: %q", r)
	}

	// Someone new, given a number invoices went to, owes them too.
	send("Funmi Alade", "+2348035550104", 70000, "k3")
	if r := w.say(t, on, "Mama Twins owes 400"); !strings.Contains(r, "Mama Twins is new") {
		t.Fatalf("new: %q", r)
	}
	if r := w.say(t, on, "0803 555 0104"); !strings.Contains(r, "Record that Mama Twins owes ₦400?") || !strings.Contains(r, "₦1,100 in all") {
		t.Fatalf("new with a known number: %q", r)
	}
	if r := w.say(t, on, "yes"); !strings.Contains(r, "₦1,100") {
		t.Fatalf("recorded for her: %q", r)
	}
}

// The debtor book in Yoruba, Hausa and Igbo (R5f): the name first, then
// the language's words, matched without accents; a sentence about the
// business itself ("mo ti san …") is not a customer's.
func TestChatDebtorBookLanguages(t *testing.T) {
	w := newWAWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN, lang.YO, lang.HA, lang.IG}}
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	const yn, hn, in = "+2348010000061", "+2348010000062", "+2348010000063"
	w.bind(t, owner, yn)
	w.bind(t, w.member(t, owner, "musa@adafoods.test", "admin"), hn)
	w.bind(t, w.member(t, owner, "nkem@adafoods.test", "admin"), in)
	w.say(t, yn, "language yoruba")
	w.say(t, hn, "language hausa")
	w.say(t, in, "language igbo")
	tr := func(l lang.Tag, id string, kv ...string) string { return lang.Default().Text(l, id, kv...) }

	// Yoruba: "Adé jẹ mí 5,000", the name as written.
	if r := w.say(t, yn, "Adé jẹ mí 5,000"); !strings.Contains(r, tr(lang.YO, "wa.debt.ask_phone", "name", "Adé")) {
		t.Fatalf("yo owes: %q", r)
	}
	w.say(t, yn, "skip")
	w.send(t, yn, whatsapptest.Text("2"))
	if r := w.say(t, yn, "bẹ́ẹ̀ni"); !strings.Contains(r, "INV-0001") {
		t.Fatalf("yo recorded: %q", r)
	}
	// Without accents, and paid in cash.
	if r := w.say(t, yn, "ade ti san 2,000 cash"); !strings.Contains(r, "₦2,000") || !strings.Contains(r, "Adé") {
		t.Fatalf("yo paid: %q", r)
	}
	w.say(t, yn, "beeni")
	if r := w.say(t, yn, "ta ló jẹ mí?"); !strings.Contains(r, "₦3,000") {
		t.Errorf("yo who: %q", r)
	}
	if r := w.say(t, yn, "mo ti san 2,000"); strings.Contains(r, tr(lang.YO, "wa.debt.no_one", "name", "mo")) {
		t.Errorf("the business taken for a customer: %q", r)
	}
	// Hausa and Igbo.
	// In Hausa the one who is owed comes first: "Adé yana bina" is the
	// business owing Adé, never Adé's debt.
	for _, mine := range []string{"Adé yana bina 1,000", "Adé na bina bashi 1,000", "Hajiya tana bin mu 1,000"} {
		if r := w.say(t, hn, mine); !strings.HasSuffix(r, tr(lang.HA, "wa.debt.i_owe")) {
			t.Fatalf("ha, what the business owes: %q: %q", mine, r)
		}
	}
	if r := w.say(t, hn, "Ina bin Adé 1,000"); !strings.Contains(r, "₦1,000") || !strings.Contains(r, "ana bin Adé") {
		t.Fatalf("ha owes: %q", r)
	}
	if r := w.say(t, hn, "na'am"); !strings.Contains(r, "ana bin Adé ₦1,000") {
		t.Fatalf("ha recorded: %q", r)
	}
	if r := w.say(t, hn, "wa nake bi bashi?"); !strings.Contains(r, "₦4,000") || !strings.Contains(r, "Kana bin") {
		t.Errorf("ha who: %q", r)
	}
	if r := w.say(t, hn, "wa ke bina?"); strings.Contains(r, "₦4,000") {
		t.Errorf("ha, whom the business owes, answered with who owes it: %q", r)
	}
	// What the business owes, in the other two.
	if r := w.say(t, yn, "mo jẹ Adé 1,000"); !strings.HasSuffix(r, tr(lang.YO, "wa.debt.i_owe")) {
		t.Errorf("yo, what the business owes: %q", r)
	}
	if r := w.say(t, in, "eji m Adé 1,000"); !strings.HasSuffix(r, tr(lang.IG, "wa.debt.i_owe")) {
		t.Errorf("ig, what the business owes: %q", r)
	}
	if r := w.say(t, in, "onye ji m ugwo"); !strings.Contains(r, "₦4,000") {
		t.Errorf("ig who: %q", r)
	}
	if r := w.say(t, in, "Adé akwụọla 4,000 cash"); !strings.Contains(r, "₦4,000") {
		t.Fatalf("ig paid: %q", r)
	}
	w.say(t, in, "ee")
	if r := w.say(t, in, "onye ji m ugwo"); strings.Contains(r, "₦4,000") {
		t.Errorf("ig after paying: %q", r)
	}
}

// How long customers have to pay is the owner's own time, not only one of
// the list: a time as said, or in other words read by the model; what is
// not a time is told so, and the debt waits on.
func TestChatCreditTermsOwnTime(t *testing.T) {
	w := newWAWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	const ask = "How long do you give customers to pay"
	owner := w.tenant(t, "Mama Put", "owner@mamaput.test")
	const on = "+2348010000071"
	w.bind(t, owner, on)
	// asked is a first debt waiting on the question, the terms not yet set.
	asked := func() string {
		t.Helper()
		w.srv.ResetLimiters()
		w.say(t, on, "cancel")
		if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE customer_invoice_settings SET credit_days = NULL, credit_time = NULL, credit_terms_at = NULL`); err != nil {
			t.Fatal(err)
		}
		w.say(t, on, "Ada owes 5,000")
		if r := w.say(t, on, "skip"); !strings.Contains(r, ask) || !strings.Contains(r, "*5 days*") {
			t.Fatalf("asked: %q", r)
		}
		return on
	}
	answer := func(on, text string) string {
		t.Helper()
		var out []string
		for _, m := range w.send(t, on, whatsapptest.Text(text)) {
			out = append(out, m.Text)
		}
		return strings.Join(out, "\n")
	}
	for text, want := range map[string]string{"1 day": "1 day ", "1 days": "1 day ", "5": "5 days", "2 weeks": "14 days", "a month": "30 days", "3": "30 days",
		"credit terms 5 days": "5 days"} {
		if r := answer(asked(), text); !strings.Contains(r, "Customers now have "+want) || !strings.Contains(r, "Record that Ada owes ₦5,000?") {
			t.Errorf("%q: %q", text, r)
		}
	}
	asked()
	for _, text := range []string{"0", "400 days", "soon"} {
		if r := answer(on, text); !strings.Contains(r, "1 to 365 days") || strings.Contains(r, ask) {
			t.Errorf("%q: %q", text, r)
		}
	}
	// A time of the day beside the days, or the same day.
	for text, want := range map[string]string{"1 day by 5pm": "1 day, by 5:00 pm,", "5 days 17:30": "5 days, by 5:30 pm,", "same day": "the same day ",
		"same day by noon": "the same day, by 12:00 pm,"} {
		r := answer(asked(), text)
		if !strings.Contains(r, "Customers now have "+want) || !strings.Contains(r, "Record that Ada owes ₦5,000?") ||
			strings.Contains(want, "5:00") && !strings.Contains(r, "Due tomorrow, 5:00 pm.") {
			t.Errorf("%q: %q", text, r)
		}
	}
	asked()
	if r := answer(on, "none"); !strings.Contains(r, "No fixed time") || !strings.Contains(r, "Record that Ada owes ₦5,000?") {
		t.Errorf("none: %q", r)
	}
	if r := w.say(t, on, "no"); !strings.Contains(r, "Nothing was recorded") {
		t.Errorf("no: %q", r)
	}
	if r := w.say(t, on, "credit terms 3 weeks"); !strings.Contains(r, "Customers now have 21 days") {
		t.Errorf("the command: %q", r)
	}

	if r := w.say(t, on, "credit terms 5 days 5pm"); !strings.Contains(r, "Customers now have 5 days, by 5:00 pm, to pay what they owe. New debts follow this.") {
		t.Errorf("with a time: %q", r)
	}
	if r := w.say(t, on, "credit terms 5 days"); !strings.Contains(r, "5 days to pay what they owe, to the end of the day.") {
		t.Errorf("the time taken off: %q", r)
	}

	// One debt's own time, said with it: no terms asked, and kept on it.
	asked()
	w.say(t, on, "cancel")
	w.say(t, on, "Musa owes 12,000 for rice by 5pm tomorrow")
	if r := w.say(t, on, "skip"); strings.Contains(r, ask) || !strings.Contains(r, "Record that Musa owes ₦12,000? Due tomorrow, 5:00 pm.") {
		t.Errorf("its own time: %q", r)
	}
	w.say(t, on, "yes")
	var dueAt, what string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT to_char(due_on + due_time, 'YYYY-MM-DD HH24:MI'), lines->0->>'description' FROM customer_invoices
		WHERE total_kobo = 1200000`).Scan(&dueAt, &what); err != nil {
		t.Fatal(err)
	}
	if want := time.Now().UTC().Add(time.Hour).AddDate(0, 0, 1).Format(time.DateOnly) + " 17:00"; dueAt != want || what != "rice" {
		t.Errorf("kept: %q %q, want %q rice", dueAt, what, want)
	}
	if r := w.say(t, on, "who owes me"); !strings.Contains(r, "due tomorrow, 5:00 pm") {
		t.Errorf("who owes me: %q", r)
	}

	// In other words: the model is given the question, its answer read by
	// the same rules.
	reply := `{"kind":"command","command":"credit terms 10 days","reply":""}`
	fake := &ai.Fake{Respond: func(ai.Request) (*ai.Response, error) { return &ai.Response{Text: reply}, nil }}
	w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN}, Model: fake}
	if r := answer(asked(), "let them have ten days please"); !strings.Contains(r, "Customers now have 10 days") {
		t.Errorf("by the model: %q", r)
	}
	// When a debt is due, in words only the model reads.
	soon := time.Now().UTC().Add(time.Hour).AddDate(0, 0, 1)
	owes := func(said string) string {
		w.srv.ResetLimiters()
		w.say(t, on, "cancel")
		return w.say(t, on, "Musa owes 7,000 "+said)
	}
	reply = `{"kind":"command","command":"by ` + soon.Format(time.DateOnly) + ` 09:00","reply":""}`
	if r := owes("for rice by first thing next morning"); !strings.Contains(r, "₦7,000? Due tomorrow, 9:00 am.") {
		t.Errorf("due by the model: %q", r)
	}
	// Not a day, or one past: nothing is taken.
	for _, cmd := range []string{"cannot", "by weekend", "by 2020-01-01", "by " + soon.Format(time.DateOnly) + " 25:00"} {
		reply = `{"kind":"command","command":"` + cmd + `","reply":""}`
		if r := owes("for rice by the bag"); !strings.Contains(r, "₦7,000") || strings.Contains(r, "am.") || strings.Contains(r, "2020") {
			t.Errorf("%q: %q", cmd, r)
		}
	}
	w.say(t, on, "cancel")

	reply = `{"kind":"command","command":"who owes me","reply":""}`
	if r := answer(asked(), "let them have some time"); !strings.Contains(r, "1 to 365 days") {
		t.Errorf("another command from the model: %q", r)
	}
}
