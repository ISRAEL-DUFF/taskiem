package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/matching"
)

// An order marked paid in the Taskiem chat (chat-understanding-plan.md,
// the tester's "mark order TK-A1B2C3 as paid", once read as a look at the
// order): how is asked; in cash, shown, recorded on Yes, and undone with
// Undo; by transfer, the money that came in and waits to be matched is
// offered, and used on Yes; none yet, said.
func TestChatOrderMarkedPaid(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	owner := w.tenant(t, "Ada's Kitchen", "ada@ada.test")
	log, tenant, ref, another := orderToMatch(t, w.world, owner)
	say := func(text string) string {
		t.Helper()
		var out []string
		for _, x := range owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": text})["messages"].([]any) {
			if m := x.(map[string]any); m["inbound"] != true {
				out = append(out, m["text"].(string))
			}
		}
		return strings.Join(out, "\n")
	}
	paid := func(ref string) bool {
		t.Helper()
		o := owner.must(200, "GET", "/v1/storefront/orders/"+ref, nil)
		if x, ok := o["order"].(map[string]any); ok {
			o = x
		}
		return o["paid_at"] != nil
	}
	low := strings.ToLower(ref)

	// Asked, not said: the order shown, nothing recorded.
	if r := say(ref + " is paid?"); !strings.Contains(r, "*"+ref+"*:") || strings.Contains(r, "How was") {
		t.Fatalf("asked: %q", r)
	}
	if r := say("mark order " + ref + " as paid"); !strings.Contains(r, "How was "+ref+" paid (₦3,000)?") {
		t.Fatalf("how: %q", r)
	}
	if r := say("order " + low + " paid cash"); !strings.Contains(r, "Mark "+ref+" paid in cash: ₦3,000 from B•••?") {
		t.Fatalf("cash shown: %q", r)
	}
	if paid(ref) {
		t.Fatal("paid before Yes")
	}
	// The Undo shown names this very payment.
	undoOf := func(msgs []any) string {
		t.Helper()
		for _, x := range msgs {
			bs, _ := x.(map[string]any)["buttons"].([]any)
			for _, b := range bs {
				if id, _ := b.(map[string]any)["id"].(string); strings.HasPrefix(id, "undo cash "+low+" ") {
					return id
				}
			}
		}
		t.Fatalf("no Undo in %v", msgs)
		return ""
	}
	first := owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "yes"})["messages"].([]any)
	undoFirst := undoOf(first)
	if !paid(ref) {
		t.Fatalf("cash: %v", first)
	}
	if r := say("mark " + ref + " paid in cash"); !strings.Contains(r, ref+" is already paid.") {
		t.Fatalf("again: %q", r)
	}
	// A cashier who works another place only: the order is not theirs to
	// undo (it is not found, as every road to it says).
	cashier := addMember(t, w.world, owner, "cash-yaba", "cashier")
	yaba := owner.must(201, "POST", "/v1/order-places", map[string]any{"name": "Yaba shop", "address": "1 Herbert Macaulay Way", "pickup": true})["places"].([]any)[1].(map[string]any)
	owner.must(200, "PUT", "/v1/order-staff/"+userID(t, cashier).String(), map[string]any{"place_ids": []string{yaba["id"].(string)}})
	cashierSays := func(text string) string {
		t.Helper()
		var out []string
		for _, x := range cashier.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": text})["messages"].([]any) {
			if m := x.(map[string]any); m["inbound"] != true {
				out = append(out, m["text"].(string))
			}
		}
		return strings.Join(out, "\n")
	}
	if r := cashierSays("undo cash " + low); !strings.Contains(r, "There is no order "+ref) || !paid(ref) {
		t.Fatalf("another place's undo: %q", r)
	}
	if r := say("undo cash " + low); !strings.Contains(r, "Undone: "+ref+" is not paid") || paid(ref) {
		t.Fatalf("undo: %q", r)
	}
	if r := say("undo cash " + low); !strings.Contains(r, "can't be undone now") {
		t.Fatalf("undo twice: %q", r)
	}
	// Marked paid in cash again after Undo: its own cash, recorded; the
	// first payment's Undo, pressed again, never takes back this one.
	say("order " + low + " paid cash")
	if r := say("yes"); !strings.Contains(r, ref+" is paid: ₦3,000 in cash.") || !paid(ref) {
		t.Fatalf("cash after undo: %q", r)
	}
	if r := say(undoFirst); !strings.Contains(r, "can't be undone now") || !paid(ref) {
		t.Fatalf("the first Undo again: %q", r)
	}

	// One paid only its deposit asks for the rest, and takes it.
	ref3 := another("Ngozi Ade", "+2348031234569", 1000000)
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE storefront_orders SET deposit_kobo = 300000 WHERE reference = $1`, ref3); err != nil {
		t.Fatal(err)
	}
	low3 := strings.ToLower(ref3)
	if r := say("order " + low3 + " paid cash"); !strings.Contains(r, "₦3,000 from") {
		t.Fatalf("the deposit: %q", r)
	}
	if r := say("yes"); !strings.Contains(r, "₦3,000 in cash is recorded on "+ref3+". ₦7,000 is still to pay.") {
		t.Fatalf("the deposit, yes: %q", r)
	}
	if r := say("order " + low3 + " paid cash"); !strings.Contains(r, "₦7,000 from") {
		t.Fatalf("the rest: %q", r)
	}
	if r := say("yes"); !strings.Contains(r, ref3+" is paid: ₦7,000 in cash.") {
		t.Fatalf("the rest, yes: %q", r)
	}
	if r := say("order " + low3 + " paid cash"); !strings.Contains(r, "already paid") {
		t.Fatalf("all of it paid: %q", r)
	}
	if r := say("undo cash " + low3); !strings.Contains(r, "₦7,000 is still to pay") {
		t.Fatalf("undo the rest: %q", r)
	}

	// By transfer: none yet, said; one that came in, offered and used.
	// Only by those who manage the money, as Money's To match.
	ref2 := another("Chidi Obi", "+2348031234568", 450000)
	owner.must(200, "PUT", "/v1/order-staff/"+userID(t, cashier).String(), map[string]any{"place_ids": []string{}})
	if r := cashierSays("mark order " + ref2 + " as paid by transfer"); !strings.Contains(r, "Only someone who manages") {
		t.Fatalf("a cashier's transfer: %q", r)
	}
	for _, x := range cashier.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "mark order " + ref2 + " as paid"})["messages"].([]any) {
		bs, _ := x.(map[string]any)["buttons"].([]any)
		for _, b := range bs {
			if strings.HasSuffix(b.(map[string]any)["id"].(string), "transfer") {
				t.Fatalf("a cashier offered Transfer: %v", x)
			}
		}
	}
	cashierSays("cancel")
	if r := say("mark order " + ref2 + " as paid by transfer"); !strings.Contains(r, "No transfer of ₦4,500 has come in yet for "+ref2) {
		t.Fatalf("no transfer: %q", r)
	}
	if _, err := log.RecordEvent(ctx, tenant, "prod", "paystack", "main", "virtual_account.credited",
		map[string]any{"credit_id": "C-9", "reference": "from a friend", "amount_kobo": int64(450000)}); err != nil {
		t.Fatal(err)
	}
	m := &matching.Matcher{Invoices: w.srv.Invoices, Orders: w.srv.Orders, PII: w.env.Vault, Suggested: w.srv.MatchSuggested}
	if err := m.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	r := say("mark order " + ref2 + " as paid by transfer")
	if !strings.Contains(r, "Use the ₦4,500 transfer that came in") || !strings.Contains(r, "for "+ref2+" (C•••)?") || strings.Contains(r, "Chidi") {
		t.Fatalf("transfer offered: %q", r)
	}
	if r := say("yes"); !strings.Contains(r, ref2+" is paid: the ₦4,500 transfer is counted for it.") || !paid(ref2) {
		t.Fatalf("transfer: %q", r)
	}
}
