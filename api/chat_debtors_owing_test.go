package api_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/sender"
)

// Who owes you in the Taskiem chat (docs/spec/app-finishing-touches.md,
// items 2 and 3), from the tester's report: ispend, sent an invoice by
// email only, "ispend paid 17,000" was not found; now it is, the ₦200
// over kept as credit, with the payment's card. A name a letter off is
// asked about, not taken. The form's customer picker names the customer
// by id, shown by name. "who owes me" answers with the card. A new name in
// small letters is kept capitalised.
func TestChatWhoOwesYou(t *testing.T) {
	w := newWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	owner := w.tenant(t, "Ada Foods", "ada@owing.test")

	type said struct {
		words []string
		cards map[string]map[string]any
	}
	read := func(out map[string]any) said {
		t.Helper()
		got := said{cards: map[string]map[string]any{}}
		for _, x := range out["messages"].([]any) {
			m := x.(map[string]any)
			if m["inbound"] == true {
				continue
			}
			switch k, _ := m["kind"].(string); k {
			case "debtors", "debt_paid":
				var body map[string]any
				if err := json.Unmarshal([]byte(m["text"].(string)), &body); err != nil {
					t.Fatalf("%s card: %v", k, err)
				}
				got.cards[k] = body
			default:
				got.words = append(got.words, m["text"].(string))
			}
		}
		return got
	}
	say := func(text string) said {
		t.Helper()
		return read(owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": text}))
	}
	words := func(s said) string { return strings.Join(s.words, "\n") }

	x := owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "ispend", "email": "pay@ispend.test"},
		"amount_kobo": 1680000, "description": "Ear cleaner"})
	owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil)

	// A letter off: asked, not taken.
	if r := words(say("ispnd paid 17,000 cash")); !strings.Contains(r, "Which ispnd?") || !strings.Contains(r, "1. ispend") {
		t.Fatalf("a letter off: %q", r)
	}
	say("cancel")

	// The tester's: found by the email's invoice, read back, recorded.
	if r := words(say("ispend paid 17,000 cash")); !strings.Contains(r, "Record ₦17,000 from ispend in cash?") || !strings.Contains(r, "₦200 more than they owe is kept as their credit") {
		t.Fatalf("ispend: %q", r)
	}
	got := say("yes")
	if r := words(got); !strings.Contains(r, "Recorded ₦17,000 from ispend. ispend owes ₦0 now.") || !strings.Contains(r, "Credit kept for them: ₦200") {
		t.Fatalf("recorded: %q", r)
	}
	card := got.cards["debt_paid"]
	if card == nil || card["name"] != "ispend" || card["amount_kobo"] != float64(1700000) || card["owed_kobo"] != float64(0) || card["credit_kobo"] != float64(20000) ||
		len(card["parts"].([]any)) != 1 || card["parts"].([]any)[0].(map[string]any)["paid"] != true {
		t.Fatalf("the payment's card: %v", got.cards)
	}

	// One found, near but not sure ("isp" in ispend's name): their
	// balance, never "More than one matches" with one name.
	if r := words(say("balance for spend")); strings.Contains(r, "More than one") || !strings.Contains(r, "ispend") {
		t.Fatalf("one near: %q", r)
	}

	// Someone new, written in small letters: kept capitalised.
	if r := words(say("chidi eze owes 5,000")); !strings.Contains(r, "Chidi Eze is new") {
		t.Fatalf("new: %q", r)
	}
	say("skip")
	r := words(say("4"))
	if !strings.Contains(r, "Record that Chidi Eze owes ₦5,000?") {
		t.Fatalf("read back: %q", r)
	}
	say("yes")

	// Who owes: the card, under a line.
	got = say("who owes me")
	if r := words(got); !strings.Contains(r, "Who owes you: ₦5,000 in all, from 1.") || strings.Contains(r, "1. Chidi Eze") {
		t.Fatalf("who owes: %q", r)
	}
	if c := got.cards["debtors"]; c == nil || c["total_kobo"] != float64(500000) || c["count"] != float64(1) {
		t.Fatalf("the card: %v", got.cards)
	}
	// Both cards are kept in the conversation.
	kept := map[string]bool{}
	for _, m := range owner.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
		kept[m.(map[string]any)["kind"].(string)] = true
	}
	if !kept["debtors"] || !kept["debt_paid"] {
		t.Errorf("kept: %v", kept)
	}

	// The form's picker: the customer by id, shown by name.
	debtors := owner.must(200, "GET", "/v1/debtors", nil)["debtors"].([]any)
	chidi := debtors[0].(map[string]any)["customer_id"].(string)
	fields := map[string]map[string]any{}
	for _, tp := range owner.must(200, "GET", "/v1/chat/actions", nil)["topics"].([]any) {
		for _, a := range tp.(map[string]any)["actions"].([]any) {
			if a := a.(map[string]any); a["id"] == "owe.paid" {
				for _, f := range a["fields"].([]any) {
					fields[f.(map[string]any)["key"].(string)] = f.(map[string]any)
				}
			}
		}
	}
	if fields["who"]["picker"] != "customer" || fields["who"]["kind"] != "text" {
		t.Fatalf("owe.paid's who: %v", fields)
	}
	out := owner.must(200, "POST", "/v1/chat/actions/owe.paid/run", map[string]any{"values": map[string]string{"who": chidi, "amount": "2000", "how": "cash"}})
	var asked string
	for _, x := range out["messages"].([]any) {
		if m := x.(map[string]any); m["inbound"] == true {
			asked = m["text"].(string)
		}
	}
	if !strings.Contains(asked, "Chidi Eze") || strings.Contains(asked, chidi) {
		t.Errorf("shown as: %q", asked)
	}
	if r := words(read(out)); !strings.Contains(r, "Record ₦2,000 from Chidi Eze in cash?") {
		t.Fatalf("picked: %q", r)
	}
}
