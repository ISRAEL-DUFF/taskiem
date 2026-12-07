package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

// The chat's Invoices and Money tools (docs/spec/chat-five-more-flows.md,
// phase 2 additions): an invoice made, sent, paid in cash and cancelled
// from the chat, the money log listed with what each entry counts towards,
// money matched to an invoice by hand, and each change told as a diary line.
func TestChatInvoicesAndMoney(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	withLinkedOrders(w.world)
	seller, _, _, _ := linkedPair(t, w.waWorld)
	seller.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	cust := map[string]any{"name": "Bisi Okafor", "phone": "+2348030000556"}

	// A new invoice, sent.
	a := seller.must(201, "POST", "/v1/invoices", map[string]any{"customer": cust, "description": "Catering for 50", "amount_kobo": 4500000}, "Idempotency-Key", "m-a")
	seller.must(200, "POST", "/v1/invoices/"+a["id"].(string)+"/send", nil, "Idempotency-Key", "m-as")
	num := a["number"].(string)

	// Paid in cash: the entry, then matched to the invoice.
	e := seller.must(201, "POST", "/v1/money/entries", map[string]any{"kind": "cash", "direction": "in", "amount_kobo": 2000000, "description": "Payment for " + num, "channel": "cash"}, "Idempotency-Key", "m-pay")
	entry := e["entry_id"].(string)
	seller.must(200, "POST", "/v1/money/entries/"+entry+"/match", map[string]any{"invoice": num})
	inv := seller.must(200, "GET", "/v1/invoices/"+a["id"].(string), nil)["invoice"].(map[string]any)
	if inv["status"] != "part_paid" || inv["due_kobo"] != float64(2500000) {
		t.Fatalf("paid in part: %v", inv)
	}

	// An expense, and cash left to match.
	seller.must(201, "POST", "/v1/money/entries", map[string]any{"kind": "expense", "amount_kobo": 300000, "description": "Diesel", "vendor": "Total"}, "Idempotency-Key", "m-ex")
	loose := seller.must(201, "POST", "/v1/money/entries", map[string]any{"kind": "cash", "direction": "in", "amount_kobo": 2500000, "description": "Cash from Bisi"}, "Idempotency-Key", "m-loose")["entry_id"].(string)

	list := seller.must(200, "GET", "/v1/money/entries", nil)["entries"].([]any)
	if len(list) != 3 {
		t.Fatalf("the money log: %v", list)
	}
	byID := map[string]map[string]any{}
	for _, x := range list {
		m := x.(map[string]any)
		byID[m["id"].(string)] = m
	}
	if p := byID[entry]; p["towards"] != "invoice "+num || p["direction"] != "in" || p["amount_kobo"] != float64(2000000) || p["left_kobo"] != float64(0) {
		t.Fatalf("the payment: %v", p)
	}
	if first := list[0].(map[string]any); first["id"] != loose {
		t.Fatalf("newest first: %v", list)
	}
	for _, x := range list {
		if m := x.(map[string]any); m["kind"] == "expense" && (m["direction"] != "out" || m["vendor"] != "Total" || m["left_kobo"] != nil) {
			t.Fatalf("the expense: %v", m)
		}
	}
	// Paging: before the newest, the rest.
	if older := seller.must(200, "GET", "/v1/money/entries?limit=1&before="+list[0].(map[string]any)["when"].(string), nil)["entries"].([]any); len(older) != 1 {
		t.Fatalf("a page: %v", older)
	}
	seller.must(400, "GET", "/v1/money/entries?before=yesterday", nil)

	// The loose cash matched by hand: the invoice paid.
	seller.must(200, "POST", "/v1/money/entries/"+loose+"/match", map[string]any{"invoice": num})
	if inv := seller.must(200, "GET", "/v1/invoices/"+a["id"].(string), nil)["invoice"].(map[string]any); inv["status"] != "paid" {
		t.Fatalf("paid: %v", inv)
	}

	// Another invoice, cancelled.
	b := seller.must(201, "POST", "/v1/invoices", map[string]any{"customer": cust, "description": "Chairs", "amount_kobo": 100000}, "Idempotency-Key", "m-b")
	seller.must(200, "POST", "/v1/invoices/"+b["id"].(string)+"/void", map[string]any{"reason": "Made by mistake"})

	d := diaryOf(t, seller)
	for _, want := range []string{
		"Made invoice " + num + " for ₦45,000",
		"Sent invoice " + num,
		"Matched a payment to invoice " + num,
		"Added an expense of ₦3,000 to the money log",
		"Cancelled invoice " + b["number"].(string),
	} {
		found := false
		for _, l := range d {
			if strings.Contains(l, want) {
				found = true
			}
		}
		if !found {
			t.Errorf("diary %q missing from %q", want, d)
		}
	}

	// Only those who may see invoices see the money log.
	builder := addMember(t, w.world, seller, "build", "builder")
	builder.must(403, "GET", "/v1/money/entries", nil)
}

// "/invoice" and "/order" in a business's conversation (phase 2
// additions): what is between the two businesses only, named in a
// message with its total and status; the other side's copy carries no
// id of ours; someone else's invoice is refused.
func TestLinkChatRefs(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	withLinkedOrders(w.world)
	seller, buyer, _, buyerID := linkedPair(t, w.waWorld)
	x := seller.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Ada's Kitchen", "key": "link:" + buyerID},
		"amount_kobo": 4250000}, "Idempotency-Key", "r-1")
	seller.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", "r-1s")
	// Another customer's invoice: never offered here.
	other := seller.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Bisi", "phone": "+2348030000557"}, "amount_kobo": 100000}, "Idempotency-Key", "r-2")
	seller.must(200, "POST", "/v1/invoices/"+other["id"].(string)+"/send", nil, "Idempotency-Key", "r-2s")
	if _, err := w.srv.LinkMirrorTick(context.Background()); err != nil {
		t.Fatal(err)
	}
	link := seller.must(200, "GET", "/v1/link-chats", nil)["conversations"].([]any)[0].(map[string]any)["link"].(string)
	refs := seller.must(200, "GET", "/v1/link-chats/"+link+"/refs", nil)["refs"].([]any)
	if len(refs) != 1 {
		t.Fatalf("the seller's refs: %v", refs)
	}
	r := refs[0].(map[string]any)
	if r["kind"] != "invoice" || r["name"] != x["number"] || r["party"] != "Ada's Kitchen" || r["total_kobo"] != float64(4250000) || r["status"] != "sent" || r["when"] == nil {
		t.Fatalf("our invoice: %v", r)
	}
	bl := buyer.must(200, "GET", "/v1/link-chats", nil)["conversations"].([]any)[0].(map[string]any)["link"].(string)
	theirs := buyer.must(200, "GET", "/v1/link-chats/"+bl+"/refs", nil)["refs"].([]any)
	if len(theirs) != 1 || theirs[0].(map[string]any)["kind"] != "bill" || theirs[0].(map[string]any)["name"] != x["number"] || theirs[0].(map[string]any)["party"] != "Dangote Stores" {
		t.Fatalf("the buyer's refs: %v", theirs)
	}

	num := x["number"].(string)
	msg := seller.must(201, "POST", "/v1/link-chats/"+link+"/messages", map[string]any{
		"text": "#" + num + " is due on Friday", "mentions": []any{map[string]any{"kind": "invoice", "ref": x["id"]}}})["message"].(map[string]any)
	ms, _ := msg["mentions"].([]any)
	if len(ms) != 1 {
		t.Fatalf("mentions: %v", msg)
	}
	if m := ms[0].(map[string]any); m["kind"] != "invoice" || m["name"] != num || m["price_kobo"] != float64(4250000) || m["status"] != "sent" || m["ref"] != x["id"] {
		t.Fatalf("the invoice named: %v", m)
	}
	w.srv.WaitBackground()
	// Their copy is written after ours: wait for it, with its mention,
	// rather than take whatever is last at this instant.
	var theirCopy map[string]any
	for range 50 {
		for _, raw := range buyer.must(200, "GET", "/v1/link-chats/"+bl+"/messages", nil)["messages"].([]any) {
			if m := raw.(map[string]any); strings.Contains(fmt.Sprint(m["body"]), "is due on Friday") {
				if named, _ := m["mentions"].([]any); len(named) == 1 {
					theirCopy = named[0].(map[string]any)
				}
			}
		}
		if theirCopy != nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if m := theirCopy; m == nil || m["kind"] != "invoice" || m["name"] != num || m["ref"] != nil {
		t.Fatalf("their copy: %v", m)
	}
	// Each side's card of it, read now: ours an invoice with a reminder to
	// send, theirs a bill to pay; paid, both say so.
	card := seller.must(200, "GET", "/v1/link-chats/"+link+"/card?kind=invoice&name="+num, nil)
	if card["kind"] != "invoice" || card["due_kobo"] != float64(4250000) || card["action"] != "remind" || card["party"] != "Ada's Kitchen" {
		t.Fatalf("our card: %v", card)
	}
	bill := buyer.must(200, "GET", "/v1/link-chats/"+bl+"/card?kind=invoice&name="+num, nil)
	if bill["kind"] != "bill" || bill["party"] != "Dangote Stores" || bill["action"] != "pay" {
		t.Fatalf("their card: %v", bill)
	}
	buyer.must(404, "GET", "/v1/link-chats/"+bl+"/card?kind=invoice&name="+other["number"].(string), nil)
	e := seller.must(201, "POST", "/v1/money/entries", map[string]any{"kind": "cash", "direction": "in", "amount_kobo": 4250000, "description": "Ada paid"}, "Idempotency-Key", "r-pay")
	seller.must(200, "POST", "/v1/money/entries/"+e["entry_id"].(string)+"/match", map[string]any{"invoice": num})
	if card := seller.must(200, "GET", "/v1/link-chats/"+link+"/card?kind=invoice&name="+num, nil); card["status"] != "paid" || card["action"] != nil {
		t.Fatalf("paid, our card: %v", card)
	}

	// Someone else's invoice, and a made-up one.
	seller.must(400, "POST", "/v1/link-chats/"+link+"/messages", map[string]any{
		"text": "#" + other["number"].(string), "mentions": []any{map[string]any{"kind": "invoice", "ref": other["id"]}}})
	seller.must(400, "POST", "/v1/link-chats/"+link+"/messages", map[string]any{
		"text": "#INV-9999", "mentions": []any{map[string]any{"kind": "order", "ref": "nope"}}})
	// A bill named as if it were our invoice.
	seller.must(400, "POST", "/v1/link-chats/"+link+"/messages", map[string]any{
		"text": "#" + num, "mentions": []any{map[string]any{"kind": "bill", "ref": x["id"]}}})
	// Without invoice.read, no invoices are offered, nor their cards.
	builder := addMember(t, w.world, seller, "build2", "builder")
	if refs := builder.must(200, "GET", "/v1/link-chats/"+link+"/refs", nil)["refs"].([]any); len(refs) != 0 {
		t.Fatalf("a builder's refs: %v", refs)
	}
	builder.must(404, "GET", "/v1/link-chats/"+link+"/card?kind=invoice&name="+num, nil)
	builder.must(403, "GET", "/v1/chat-card?kind=invoice&id="+x["id"].(string), nil)

	// The Taskiem chat offers everything: the invoices, the other customer's
	// masked, the linked business's in full.
	all := seller.must(200, "GET", "/v1/chat-refs", nil)["refs"].([]any)
	names := map[string]string{}
	for _, x := range all {
		m := x.(map[string]any)
		names[m["name"].(string)] = m["kind"].(string) + ":" + m["party"].(string)
	}
	if names[num] != "invoice:Ada's Kitchen" || names[other["number"].(string)] != "invoice:B•••" {
		t.Fatalf("the Taskiem chat's refs: %v", names)
	}
	if bills := buyer.must(200, "GET", "/v1/chat-refs", nil)["refs"].([]any); len(bills) != 1 || bills[0].(map[string]any)["kind"] != "bill" {
		t.Fatalf("the buyer's Taskiem chat refs: %v", bills)
	}
	// Searched (menus-everywhere.md §7): by a customer's name though it is
	// shown masked, by part of a number, by its status; a kind at a time;
	// none found, an empty cursor; a business's conversation only what is
	// between the two.
	search := func(c *client, path string) ([]any, string) {
		t.Helper()
		out := c.must(200, "GET", path, nil)
		return out["refs"].([]any), out["cursor"].(string)
	}
	if got, cur := search(seller, "/v1/chat-refs?q=bisi"); len(got) != 1 || got[0].(map[string]any)["party"] != "B•••" || cur != "" {
		t.Fatalf("bisi: %v %q", got, cur)
	}
	if got, _ := search(seller, "/v1/chat-refs?kind=invoice&q="+num[len(num)-3:]); len(got) != 1 || got[0].(map[string]any)["name"] != num {
		t.Fatalf("part of %s: %v", num, got)
	}
	if got, _ := search(seller, "/v1/chat-refs?q=unpaid&kind=invoice,bill"); len(got) != 1 {
		t.Fatalf("unpaid: %v", got)
	}
	if got, cur := search(seller, "/v1/chat-refs?q=zzz"); len(got) != 0 || cur != "" {
		t.Fatalf("zzz: %v %q", got, cur)
	}
	if got, cur := search(seller, "/v1/chat-refs?limit=1&kind=invoice"); len(got) != 1 || cur == "" {
		t.Fatalf("a page of one: %v %q", got, cur)
	} else if more, end := search(seller, "/v1/chat-refs?limit=1&kind=invoice&cursor="+cur); len(more) != 1 || more[0].(map[string]any)["id"] == got[0].(map[string]any)["id"] || end != "" {
		t.Fatalf("the next page: %v %q", more, end)
	}
	if got, _ := search(seller, "/v1/link-chats/"+link+"/refs?q=bisi"); len(got) != 0 {
		t.Fatalf("Bisi is not between us: %v", got)
	}
	if got, _ := search(seller, "/v1/link-chats/"+link+"/refs?q=ada"); len(got) != 1 {
		t.Fatalf("ada, in her conversation: %v", got)
	}
	if got, _ := search(builder, "/v1/chat-refs?q=bisi"); len(got) != 0 {
		t.Fatalf("a builder finds no invoice: %v", got)
	}
	seller.must(400, "GET", "/v1/chat-refs?kind=dog", nil)
	c := seller.must(200, "GET", "/v1/chat-card?kind=invoice&id="+other["id"].(string), nil)
	if c["party"] != "B•••" || c["action"] != "remind" || c["total_kobo"] != float64(100000) {
		t.Fatalf("a card from the Taskiem chat: %v", c)
	}
	seller.must(404, "GET", "/v1/chat-card?kind=invoice&id=nope", nil)
	seller.must(404, "GET", "/v1/chat-card?kind=nothing&id=x", nil)
}
