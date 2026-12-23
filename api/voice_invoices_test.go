package api_test

import (
	"context"
	"strings"
	"testing"
	"time"
)

// VC3 (docs/spec/build-plan-voice-more.md): an invoice of lines said in
// one sentence, each named as the product it is, the total read back;
// typed and by voice alike.
func TestInvoiceLinesSaid(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vc3.test")
	owner := g.owner
	owner.must(200, "POST", "/v1/stock/setup", nil)
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Cake", "quantity": 40, "unit": "piece", "price_kobo": 500000}, "Idempotency-Key", "cake")
	// Typed.
	if said := taskiemSays(t, owner, "invoice Bisi 2 cakes at 5,000 and delivery 1,500"); !strings.Contains(said, "What is Bisi's phone number or email?") {
		t.Fatalf("typed, who: %q", said)
	}
	if said := taskiemSays(t, owner, "08031234567"); !strings.Contains(said, "₦11,500") || !strings.Contains(said, "2 × Cake ₦5,000, Delivery ₦1,500") {
		t.Fatalf("typed, read back: %q", said)
	}
	if said := taskiemSays(t, owner, "yes"); !strings.Contains(said, "INV-0001") {
		t.Fatalf("typed, made: %q", said)
	}
	var lines int
	if err := g.w.env.DB.Admin.QueryRow(context.Background(), `SELECT jsonb_array_length(lines) FROM customer_invoices ORDER BY created_at DESC LIMIT 1`).Scan(&lines); err != nil || lines != 2 {
		t.Fatalf("lines on the invoice: %d %v", lines, err)
	}
	time.Sleep(3 * time.Second) // the chat's own pace
	// Said: Bisi known now, made and held for Send.
	v := g.say(t, owner, "invoice Bisi 3 cakes at 5,000 and delivery 2,000")
	if v["state"] != "held" || v["made_kind"] != "invoice" || !strings.Contains(v["line"].(string)+v["reason"].(string), "17,000") {
		t.Fatalf("said: %v", v)
	}
}

// VC3: doing things to invoices in words, typed and said: send and remind
// send what is owed, held for Send by voice; paid the invoice is a payment
// of what is owed; void asks Yes first (a tap by voice); who hasn't paid
// and how much one owes are answered.
func TestInvoiceWords(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vc3b.test")
	owner := g.owner
	say := func(text string) string {
		t.Helper()
		time.Sleep(200 * time.Millisecond) // the chat's own pace
		return taskiemSays(t, owner, text)
	}
	say("invoice Bisi 5,000 for cake")
	say("08031234567")
	if s := say("yes"); !strings.Contains(s, "INV-0001") {
		t.Fatalf("an invoice: %q", s)
	}
	say("no") // not saved as @bisi
	for _, typed := range []string{"who hasn't paid?", "how much is Bisi owing?", "how much does Bisi owe"} {
		if s := say(typed); !strings.Contains(s, "₦5,000") {
			t.Fatalf("%q: %q", typed, s)
		}
	}
	for _, typed := range []string{"send Bisi's invoice", "remind Bisi about the invoice"} {
		if s := say(typed); !strings.Contains(s, "Send Bisi what they owe, ₦5,000") {
			t.Fatalf("%q: %q", typed, s)
		}
		say("no")
	}
	// Said: the questions answered at once.
	for _, said := range []string{"who hasn't paid", "how much does Bisi owe"} {
		if v := g.say(t, owner, said); v["state"] != "answered" || !strings.Contains(v["line"].(string), "₦5,000") {
			t.Fatalf("%q said: %v", said, v)
		}
	}
	// Said: held for Send, never sent at once.
	v := g.say(t, owner, "send Bisi's invoice")
	if v["state"] != "held" {
		t.Fatalf("send by voice is held: %v", v)
	}
	// Void: asked first, kept on No, void on Yes.
	if s := say("void the last invoice for Bisi"); !strings.Contains(s, "Void INV-0001 to Bisi for ₦5,000?") {
		t.Fatalf("void asked: %q", s)
	}
	if s := say("no"); !strings.Contains(s, "kept as it was") {
		t.Fatalf("void kept: %q", s)
	}
	// By voice: the void waits for a tap.
	v = g.say(t, owner, "void INV-0001")
	if v["state"] != "waiting" && v["state"] != "unsorted" {
		t.Fatalf("void by voice waits: %v", v)
	}
	var st string
	if err := g.w.env.DB.Admin.QueryRow(context.Background(), `SELECT status FROM customer_invoices WHERE number = 'INV-0001'`).Scan(&st); err != nil || st == "void" {
		t.Fatalf("voided before a tap: %s %v", st, err)
	}
	if s := say("void INV-0001"); !strings.Contains(s, "Void INV-0001") {
		t.Fatalf("void typed again: %q", s)
	}
	if s := say("yes"); !strings.Contains(s, "INV-0001 is void") {
		t.Fatalf("voided: %q", s)
	}
	// Paid the invoice: a payment of what is owed.
	say("invoice Kemi 7,000 for bread")
	say("08031234568")
	say("yes")
	say("no")
	if s := say("Kemi paid the invoice by cash"); !strings.Contains(s, "₦7,000") {
		t.Fatalf("paid the invoice: %q", s)
	}
}

// VC3: voiding by a customer's name with two open invoices asks which, by
// number; nothing is voided.
func TestInvoiceVoidWhich(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vc3c.test")
	say := func(text string) string {
		t.Helper()
		time.Sleep(200 * time.Millisecond)
		return taskiemSays(t, g.owner, text)
	}
	for i, amt := range []string{"2,000", "3,000"} {
		say("invoice Tolu " + amt + " for buns")
		if i == 0 {
			say("08031234569")
		}
		say("yes")
		say("no")
	}
	if s := say("void the last invoice for Tolu"); !strings.Contains(s, "more than one open invoice") || !strings.Contains(s, "void INV-0002") {
		t.Fatalf("which to void: %q", s)
	}
}
