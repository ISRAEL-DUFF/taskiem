package api_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/sender"
)

// Debtors through the API (docs/spec/app-finishing-touches.md, items
// 2 and 3): the list, late first, with merges suggested to the owner; a
// name typed roughly found; a debt recorded for a new name and for the
// tester's ispend, known only by the email an invoice went to; a payment
// previewed and recorded once, the rest kept as credit; a reminder; and
// the owner alone merging, with undo.
func TestDebtors(t *testing.T) {
	w := newWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	admin := addMember(t, w, owner, "ade", "admin")
	viewer := addMember(t, w, owner, "vic", "viewer")

	send := func(customer map[string]any, kobo int, desc, due string) map[string]any {
		t.Helper()
		x := owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": customer, "amount_kobo": kobo, "description": desc, "due_on": due})
		return owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil)["invoice"].(map[string]any)
	}
	send(map[string]any{"name": "Xenos cloud technologies", "phone": "+2348030000001"}, 1200000, "Cloud hosting", "2099-01-31")
	send(map[string]any{"name": "ispend", "email": "pay@ispend.test"}, 1680000, "Ear cleaner", "2020-01-31")

	// A debt for someone new: the name tidied.
	viewer.must(403, "POST", "/v1/debtors/debts", map[string]any{"name": "xenos", "amount_kobo": 650000})
	owner.must(400, "POST", "/v1/debtors/debts", map[string]any{"amount_kobo": 650000})
	// A phone no message can reach is refused, as the chat refuses it.
	owner.must(400, "POST", "/v1/debtors/debts", map[string]any{"name": "Bisi", "phone": "0803 abc", "amount_kobo": 650000})
	d := owner.must(201, "POST", "/v1/debtors/debts", map[string]any{"name": "xenos", "amount_kobo": 650000, "description": "Rice", "due_on": "2099-02-28"},
		"Idempotency-Key", "debt:1")
	if again := owner.must(201, "POST", "/v1/debtors/debts", map[string]any{"name": "xenos", "amount_kobo": 650000, "description": "Rice", "due_on": "2099-02-28"},
		"Idempotency-Key", "debt:1"); again["customer_id"] != d["customer_id"] {
		t.Fatalf("the key recorded it twice: %v", again)
	}
	xenosBook := d["customer_id"].(string)

	list := owner.must(200, "GET", "/v1/debtors", nil)
	debtors := list["debtors"].([]any)
	if len(debtors) != 3 || list["total_kobo"] != float64(1200000+1680000+650000) || list["can_merge"] != true {
		t.Fatalf("debtors %v", list)
	}
	first := debtors[0].(map[string]any)
	if first["name"] != "ispend" || first["days_late"].(float64) < 300 || first["email"] != "p•••@ispend.test" {
		t.Errorf("late first, its email masked: %v", first)
	}
	merges := list["merges"].([]any)
	if len(merges) != 1 || merges[0].(map[string]any)["why"] != "name" {
		t.Errorf("Xenos and Xenos cloud technologies suggested: %v", merges)
	}
	var xenosCloud string
	for _, m := range []any{merges[0].(map[string]any)["a"], merges[0].(map[string]any)["b"]} {
		if id := m.(map[string]any)["customer_id"].(string); id != xenosBook {
			xenosCloud = id
		}
	}
	if v := viewer.must(200, "GET", "/v1/debtors", nil); v["can_merge"] != false || len(v["merges"].([]any)) != 0 {
		t.Errorf("merges are the owner's: %v", v)
	}
	viewer.must(403, "GET", "/v1/debtors?reveal=true", nil)

	// Found when typed roughly.
	found := viewer.must(200, "GET", "/v1/debtors/search?q=ispnd", nil)
	m := found["matches"].([]any)
	if len(m) != 1 || found["exact"] != false || m[0].(map[string]any)["name"] != "ispend" {
		t.Fatalf("ispnd: %v", found)
	}
	ispend := m[0].(map[string]any)["customer_id"].(string)

	// The tester's ispend: known by an email only, a debt recorded for
	// them joins the invoice sent to them.
	owner.must(201, "POST", "/v1/debtors/debts", map[string]any{"customer_id": ispend, "amount_kobo": 100000, "description": "Delivery"})
	if s := owner.must(200, "GET", "/v1/debtors/search?q=ispend", nil)["matches"].([]any); len(s) != 1 || s[0].(map[string]any)["owed_kobo"] != float64(1780000) ||
		s[0].(map[string]any)["open"] != float64(2) {
		t.Fatalf("one ispend owing both: %v", s)
	}

	// ₦18,000 on ₦17,800: both paid, ₦200 kept as credit.
	plan := viewer.must(200, "POST", "/v1/debtors/payment-plan", map[string]any{"customer_id": ispend, "amount_kobo": 1800000})
	if len(plan["parts"].([]any)) != 2 || plan["left_kobo"] != float64(0) || plan["credit_kobo"] != float64(20000) {
		t.Fatalf("plan %v", plan)
	}
	pay := map[string]any{"customer_id": ispend, "amount_kobo": 1800000, "how": "cash"}
	viewer.must(403, "POST", "/v1/debtors/payments", pay)
	admin.must(400, "POST", "/v1/debtors/payments", map[string]any{"customer_id": ispend, "amount_kobo": 1800000, "how": "transfer", "channel": "rail:paystack/main"})
	paid := admin.must(200, "POST", "/v1/debtors/payments", pay, "Idempotency-Key", "pay:1")
	if paid["owed_kobo"] != float64(0) || paid["credit_kobo"] != float64(20000) || len(paid["parts"].([]any)) != 2 || paid["repeated"] != false || paid["name"] != "ispend" {
		t.Fatalf("paid %v", paid)
	}
	if again := admin.must(200, "POST", "/v1/debtors/payments", pay, "Idempotency-Key", "pay:1"); again["repeated"] != true || again["credit_kobo"] != float64(20000) {
		t.Fatalf("the key recorded it twice: %v", again)
	}
	if l := owner.must(200, "GET", "/v1/debtors", nil)["debtors"].([]any); len(l) != 2 {
		t.Errorf("ispend owes nothing now: %v", l)
	}

	// Taken back: ispend owes both again, no credit left; once only.
	entry := paid["entry_id"].(string)
	viewer.must(403, "POST", "/v1/debtors/payments/"+entry+"/undo", nil)
	if u := admin.must(200, "POST", "/v1/debtors/payments/"+entry+"/undo", nil); u["owed_kobo"] != float64(1780000) || u["credit_kobo"] != float64(0) {
		t.Fatalf("undone: %v", u)
	}
	admin.must(409, "POST", "/v1/debtors/payments/"+entry+"/undo", nil)
	if l := owner.must(200, "GET", "/v1/debtors", nil)["debtors"].([]any); len(l) != 3 {
		t.Errorf("ispend owes again: %v", l)
	}
	// A transfer recorded by hand is taken back the same way, once.
	moved := map[string]any{}
	for k, v := range pay {
		moved[k] = v
	}
	moved["how"], moved["channel"] = "transfer", "gtbank/current"
	by := admin.must(200, "POST", "/v1/debtors/payments", moved, "Idempotency-Key", "pay:moved")["entry_id"].(string)
	if u := admin.must(200, "POST", "/v1/debtors/payments/"+by+"/undo", nil); u["owed_kobo"] != float64(1780000) || u["credit_kobo"] != float64(0) {
		t.Fatalf("a transfer undone: %v", u)
	}
	admin.must(409, "POST", "/v1/debtors/payments/"+by+"/undo", nil)
	// From the chat's sheet: the card kept in the Taskiem chat.
	pay["in_chat"] = true
	admin.must(200, "POST", "/v1/debtors/payments", pay, "Idempotency-Key", "pay:2")
	var card map[string]any
	for _, m := range admin.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
		if m := m.(map[string]any); m["kind"] == "debt_paid" {
			_ = json.Unmarshal([]byte(m["text"].(string)), &card)
		}
	}
	if card == nil || card["name"] != "ispend" || card["how"] != "cash" || card["credit_kobo"] != float64(20000) {
		t.Fatalf("the card in the chat: %v", card)
	}
	// That one taken back: read again, its card says so, and as before else.
	last := func(admin *client) map[string]any {
		var c map[string]any
		for _, m := range admin.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
			if m := m.(map[string]any); m["kind"] == "debt_paid" {
				c = nil
				_ = json.Unmarshal([]byte(m["text"].(string)), &c)
			}
		}
		return c
	}
	if card["undone"] != nil {
		t.Fatalf("not undone: %v", card)
	}
	admin.must(200, "POST", "/v1/debtors/payments/"+card["entry_id"].(string)+"/undo", nil)
	if c := last(admin); c["undone"] != true || c["entry_id"] != card["entry_id"] || c["amount_kobo"] != card["amount_kobo"] || len(c["parts"].([]any)) != 2 {
		t.Fatalf("the card once undone: %v", c)
	}
	admin.must(200, "POST", "/v1/debtors/payments", pay, "Idempotency-Key", "pay:2b")
	if c := last(admin); c["undone"] != nil {
		t.Fatalf("the next one is not undone: %v", c)
	}
	// Owing nothing, with ₦200 of credit, they pay ₦1,000: the card keeps
	// the ₦1,000 this payment left, not the ₦1,200 they hold now.
	more := map[string]any{"customer_id": ispend, "amount_kobo": 100000, "how": "cash", "in_chat": true}
	if r := admin.must(200, "POST", "/v1/debtors/payments", more, "Idempotency-Key", "pay:3"); r["credit_kobo"] != float64(120000) {
		t.Fatalf("their credit now: %v", r)
	}
	card = nil
	for _, m := range admin.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
		if m := m.(map[string]any); m["kind"] == "debt_paid" {
			_ = json.Unmarshal([]byte(m["text"].(string)), &card)
		}
	}
	if card == nil || card["amount_kobo"] != float64(100000) || card["credit_kobo"] != float64(100000) {
		t.Fatalf("this payment's credit: %v", card)
	}

	// A reminder to one who owes; none to one who doesn't.
	viewer.must(403, "POST", "/v1/debtors/remind", map[string]any{"customer_id": xenosCloud})
	r := admin.must(200, "POST", "/v1/debtors/remind", map[string]any{"customer_id": xenosCloud}, "Idempotency-Key", "remind:1")
	if r["sent"] != float64(1) {
		t.Errorf("reminded %v", r)
	}
	admin.must(409, "POST", "/v1/debtors/remind", map[string]any{"customer_id": ispend})
	admin.must(400, "POST", "/v1/debtors/remind", map[string]any{})

	// The owner alone merges, and undoes once.
	admin.must(403, "POST", "/v1/debtors/merges", map[string]any{"from": xenosBook, "into": xenosCloud})
	owner.must(400, "POST", "/v1/debtors/merges", map[string]any{"from": xenosBook, "into": xenosBook})
	mg := owner.must(201, "POST", "/v1/debtors/merges", map[string]any{"from": xenosBook, "into": xenosCloud})
	if mg["from_name"] != "Xenos" || mg["invoices"] != float64(1) {
		t.Fatalf("merge %v", mg)
	}
	if l := owner.must(200, "GET", "/v1/debtors", nil)["debtors"].([]any); len(l) != 1 || l[0].(map[string]any)["owed_kobo"] != float64(1850000) {
		t.Fatalf("merged %v", l)
	}
	id := mg["id"].(string)
	admin.must(403, "POST", "/v1/debtors/merges/"+id+"/undo", nil)
	owner.must(200, "POST", "/v1/debtors/merges/"+id+"/undo", nil)
	owner.must(409, "POST", "/v1/debtors/merges/"+id+"/undo", nil)
	if l := owner.must(200, "GET", "/v1/debtors", nil)["debtors"].([]any); len(l) != 2 {
		t.Fatalf("undone %v", l)
	}
}
