package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/sender"
)

// moneyCards are a person's Taskiem chat messages of kind, newest last,
// each with its text read as JSON (under "card").
func moneyCards(t *testing.T, c *client, kind string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, x := range c.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
		m := x.(map[string]any)
		if m["kind"] != kind {
			continue
		}
		var v map[string]any
		if err := json.Unmarshal([]byte(m["text"].(string)), &v); err != nil {
			t.Fatalf("%s %q: %v", kind, m["text"], err)
		}
		m["card"] = v
		out = append(out, m)
	}
	return out
}

func cardOf(m map[string]any) map[string]any { return m["card"].(map[string]any) }

func cardFrom(t *testing.T, m any) map[string]any {
	t.Helper()
	var v map[string]any
	if err := json.Unmarshal([]byte(m.(map[string]any)["text"].(string)), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// Money in, in the Taskiem chat on the web and in the app: a payment with
// a likely invoice is a card asking about it to each member who may match
// money; No turns it down on every member's card; one that fits nothing
// has Later; a match from a card is followed by "Matched to …" with Undo,
// which takes it back as the invoice's undo does; one that matched by
// itself shows only from the owner's amount; the morning card counts what
// came in and what is to match.
func TestMoneyInCards(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	log := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test", MoneyLog: log,
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	manager := w.member(t, owner, "op@adafoods.test", "operator")
	viewer := w.member(t, owner, "vic@adafoods.test", "viewer")
	tenant := tenantIDNamed(t, w.world, "Ada Foods")
	m := &matching.Matcher{Invoices: w.srv.Invoices, PII: w.env.Vault, Considered: w.srv.MoneyInConsidered}
	invoice := func(name string, kobo int) map[string]any {
		x := owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": name, "phone": "+2348031234567"}, "amount_kobo": kobo})
		owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", "send-"+name)
		return x
	}
	heard := func(fields map[string]any) {
		t.Helper()
		if _, err := log.RecordEvent(ctx, tenant, "prod", "paystack", "main", "virtual_account.credited", fields); err != nil {
			t.Fatal(err)
		}
		if err := m.Tick(ctx); err != nil {
			t.Fatal(err)
		}
	}
	status := func(number string) string {
		return owner.must(200, "GET", "/v1/invoices/"+number, nil)["invoice"].(map[string]any)["status"].(string)
	}

	// Chat tools off: no card.
	bola := invoice("Bola Ade", 900000)
	heard(map[string]any{"credit_id": "C-1", "reference": "VA-0", "amount_kobo": int64(900000), "payer_name": "BOLA ADE"})
	if got := moneyCards(t, owner, "money_in"); len(got) != 0 {
		t.Fatalf("chat tools off: %v", got)
	}
	owner.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	owner.must(200, "POST", "/v1/money/suggestions/"+owner.must(200, "GET", "/v1/money/suggestions", nil)["suggestions"].([]any)[0].(map[string]any)["id"].(string)+"/reject", nil)

	// A likely invoice: asked of the owner and the manager, not the viewer;
	// names masked.
	heard(map[string]any{"credit_id": "C-1", "reference": "VA-1", "amount_kobo": int64(900000), "payer_name": "BOLA ADE"})
	oc, mc := moneyCards(t, owner, "money_in"), moneyCards(t, manager, "money_in")
	if len(oc) != 1 || len(mc) != 1 || len(moneyCards(t, viewer, "money_in")) != 0 {
		t.Fatalf("cards: owner %v, manager %v", oc, mc)
	}
	c := cardOf(oc[0])
	sug, _ := c["suggestion"].(map[string]any)
	if c["state"] != "ask" || c["amount_kobo"] != float64(900000) || c["from"] != "B•••" || c["into"] != "Paystack (main)" || sug == nil ||
		sug["number"] != bola["number"] || sug["customer"] != "B•••" || sug["due_kobo"] != float64(900000) || sug["kind"] != "invoice" {
		t.Fatalf("ask: %v", c)
	}
	if strings.Contains(oc[0]["text"].(string), "BOLA") || strings.Contains(oc[0]["text"].(string), "Bola") {
		t.Fatalf("a name shown: %s", oc[0]["text"])
	}
	// Looked at again: no second card.
	w.srv.MoneyInConsidered(ctx, tenant, uuid.MustParse(c["entry_id"].(string)))
	if len(moneyCards(t, owner, "money_in")) != 1 {
		t.Fatal("a second card")
	}

	// No: someone else's card is not found; a viewer may not; then every
	// member's card says so, and a second No is refused.
	owner.must(404, "POST", "/v1/taskiem-chat/money-in/"+mc[0]["id"].(string)+"/answer", map[string]any{"answer": "no"})
	viewer.must(403, "POST", "/v1/taskiem-chat/money-in/"+oc[0]["id"].(string)+"/answer", map[string]any{"answer": "no"})
	owner.must(400, "POST", "/v1/taskiem-chat/money-in/"+oc[0]["id"].(string)+"/answer", map[string]any{"answer": "maybe"})
	got := owner.must(200, "POST", "/v1/taskiem-chat/money-in/"+oc[0]["id"].(string)+"/answer", map[string]any{"answer": "no"})["cards"].([]any)
	if len(got) != 1 || cardFrom(t, got[0])["state"] != "declined" || cardFrom(t, got[0])["done"] != "Not for "+bola["number"].(string)+". It waits in To match." {
		t.Fatalf("no: %v", got)
	}
	if mcard := cardOf(moneyCards(t, manager, "money_in")[0]); mcard["state"] != "declined" {
		t.Fatalf("the manager's card: %v", mcard)
	}
	owner.must(409, "POST", "/v1/taskiem-chat/money-in/"+oc[0]["id"].(string)+"/answer", map[string]any{"answer": "no"})
	if status(bola["number"].(string)) != "sent" {
		t.Fatal("No changed the invoice")
	}

	// Which is it for? Matched from the chat: the matched message with
	// Undo, the cards say so, the invoice is paid, a diary line.
	entry := c["entry_id"].(string)
	owner.must(400, "POST", "/v1/taskiem-chat/money-match", map[string]any{"entry": entry})
	viewer.must(403, "POST", "/v1/taskiem-chat/money-match", map[string]any{"entry": entry, "invoice": bola["number"]})
	out := owner.must(200, "POST", "/v1/taskiem-chat/money-match", map[string]any{"entry": entry, "invoice": bola["number"]})
	said := out["messages"].([]any)
	if len(said) != 1 || said[0].(map[string]any)["kind"] != "matched" {
		t.Fatalf("matched: %v", out)
	}
	mt := cardFrom(t, said[0])
	if mt["words"] != "Matched to "+bola["number"].(string)+". It is now paid." || mt["state"] != "matched" || mt["kind"] != "invoice" || mt["payment_id"] == "" {
		t.Fatalf("matched card: %v", mt)
	}
	if cs := out["cards"].([]any); len(cs) != 1 || cardFrom(t, cs[0])["state"] != "matched" || cardFrom(t, cs[0])["done"] != "Matched to "+bola["number"].(string)+"." {
		t.Fatalf("cards after the match: %v", cs)
	}
	if status(bola["number"].(string)) != "paid" {
		t.Fatal("not paid")
	}
	if d := diaryOf(t, owner); !hasLine(d, "Matched a payment to invoice "+bola["number"].(string)) {
		t.Fatalf("diary: %q", d)
	}
	if len(moneyCards(t, owner, "matched")) != 1 {
		t.Fatal("the matched message is not kept")
	}

	// Undo: as the invoice's undo; the money is to match again.
	matchedID := said[0].(map[string]any)["id"].(string)
	manager.must(404, "POST", "/v1/taskiem-chat/matched/"+matchedID+"/undo", nil)
	un := owner.must(200, "POST", "/v1/taskiem-chat/matched/"+matchedID+"/undo", nil)
	if u := cardFrom(t, un["card"]); u["state"] != "undone" || u["words"] != "Match undone. The ₦9,000 is to match again." {
		t.Fatalf("undone: %v", un)
	}
	if cs := un["cards"].([]any); len(cs) != 1 || cardFrom(t, cs[0])["state"] != "undone" {
		t.Fatalf("cards after undo: %v", cs)
	}
	if status(bola["number"].(string)) != "sent" {
		t.Fatal("undo did not take the payment out")
	}
	owner.must(409, "POST", "/v1/taskiem-chat/matched/"+matchedID+"/undo", nil)
	toMatch, _ := json.Marshal([]any{owner.must(200, "GET", "/v1/money/suggestions", nil), owner.must(200, "GET", "/v1/money/unmatched", nil)})
	if !strings.Contains(string(toMatch), entry) {
		t.Fatal("undone, not to match again")
	}

	// Fits no invoice: Later on the card puts the alert off too.
	heard(map[string]any{"credit_id": "C-1", "reference": "VA-2", "amount_kobo": int64(123400)})
	oc = moneyCards(t, owner, "money_in")
	none := oc[len(oc)-1]
	if cardOf(none)["state"] != "none" || cardOf(none)["suggestion"] != nil || cardOf(none)["from"] != "" {
		t.Fatalf("none: %v", cardOf(none))
	}
	later := owner.must(200, "POST", "/v1/taskiem-chat/money-in/"+none["id"].(string)+"/answer", map[string]any{"answer": "later"})["cards"].([]any)
	if len(later) != 1 || cardFrom(t, later[0])["state"] != "later" {
		t.Fatalf("later: %v", later)
	}
	for _, x := range owner.must(200, "GET", "/v1/chat-alerts", nil)["alerts"].([]any) {
		if x.(map[string]any)["id"] == cardOf(none)["entry_id"] {
			t.Fatal("put off, still an alert")
		}
	}
	if mcs := moneyCards(t, manager, "money_in"); cardOf(mcs[len(mcs)-1])["state"] != "none" {
		t.Fatal("Later is the caller's own")
	}

	// Yes on a card's suggestion.
	chidi := invoice("Chidi Eze", 450000)
	heard(map[string]any{"credit_id": "C-1", "reference": "VA-3", "amount_kobo": int64(450000), "payer_name": "CHIDI EZE"})
	oc = moneyCards(t, owner, "money_in")
	ask := cardOf(oc[len(oc)-1])
	s := ask["suggestion"].(map[string]any)
	if s["number"] != chidi["number"] {
		t.Fatalf("ask: %v", ask)
	}
	owner.must(400, "POST", "/v1/taskiem-chat/money-match", map[string]any{"entry": entry, "suggestion": s["id"]})
	owner.must(200, "POST", "/v1/taskiem-chat/money-match", map[string]any{"entry": ask["entry_id"], "suggestion": s["id"]})
	if status(chidi["number"].(string)) != "paid" {
		t.Fatal("yes did not match")
	}
	if mcs := moneyCards(t, manager, "money_in"); cardOf(mcs[len(mcs)-1])["state"] != "matched" {
		t.Fatal("the manager's card still asks")
	}

	// Matched by itself: under ₦50,000 no card; from the owner's amount, one.
	set := owner.must(200, "GET", "/v1/money/settings", nil)
	if set["show_matched_from_kobo"] != float64(5000000) || set["recognise"] != true {
		t.Fatalf("settings: %v", set)
	}
	st := owner.must(200, "GET", "/v1/invoice-settings", nil)
	st["auto_match"] = true
	owner.must(200, "PUT", "/v1/invoice-settings", st)
	efe := invoice("Efe Okon", 700000)
	n := len(moneyCards(t, owner, "money_in"))
	heard(map[string]any{"credit_id": "C-1", "reference": "VA-4", "amount_kobo": int64(700000), "payer_name": "EFE OKON"})
	if status(efe["number"].(string)) != "paid" || len(moneyCards(t, owner, "money_in")) != n {
		t.Fatal("a small automatic match shown")
	}
	manager.must(403, "PUT", "/v1/money/settings", map[string]any{"show_matched_from_kobo": 500000})
	owner.must(400, "PUT", "/v1/money/settings", map[string]any{"show_matched_from_kobo": -1})
	owner.must(400, "PUT", "/v1/money/settings", map[string]any{})
	if got := owner.must(200, "PUT", "/v1/money/settings", map[string]any{"show_matched_from_kobo": 500000}); got["show_matched_from_kobo"] != float64(500000) || got["recognise"] != true {
		t.Fatalf("set: %v", got)
	}
	dayo := invoice("Dayo Bello", 800000)
	heard(map[string]any{"credit_id": "C-1", "reference": "VA-5", "amount_kobo": int64(800000), "payer_name": "DAYO BELLO"})
	oc = moneyCards(t, owner, "money_in")
	if len(oc) != n+1 || cardOf(oc[n])["state"] != "auto" || cardOf(oc[n])["done"] != "Matched by itself to "+dayo["number"].(string)+"." {
		t.Fatalf("auto: %v", oc)
	}

	// The morning card, read as if tomorrow: today's money in, and what
	// is to match (the first ₦9,000, turned down while chat tools were off,
	// the undone one and the ₦1,234).
	w.srv.BriefingClock = func() time.Time { return time.Now().Add(24 * time.Hour) }
	b := owner.must(200, "GET", "/v1/chat-briefing?show=1", nil)
	if b["money_in_yesterday_kobo"] != float64(900000*2+123400+450000+700000+800000) || b["to_match"] != float64(3) {
		t.Fatalf("briefing: in %v, to match %v", b["money_in_yesterday_kobo"], b["to_match"])
	}
}

// Many payments at once (a statement uploaded, a backlog): the first few
// are cards of their own, the rest one card that counts them and their
// total, to see in To match; answering a payment leaves that count be.
func TestMoneyInManyAtOnce(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	log := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test", MoneyLog: log,
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	tenant := tenantIDNamed(t, w.world, "Ada Foods")
	m := &matching.Matcher{Invoices: w.srv.Invoices, PII: w.env.Vault, Considered: w.srv.MoneyInConsidered}
	owner.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	for i := range 8 {
		kobo := int64(100000 * (i + 1))
		if _, err := log.RecordEvent(ctx, tenant, "prod", "paystack", "main", "virtual_account.credited",
			map[string]any{"credit_id": "C-" + string(rune('a'+i)), "reference": "VB-" + string(rune('a'+i)), "amount_kobo": kobo, "payer_name": "SOMEONE"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := m.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	cards := moneyCards(t, owner, "money_in")
	if len(cards) != 6 {
		t.Fatalf("cards: %d %v", len(cards), cards)
	}
	singles, more := 0, map[string]any(nil)
	for _, c := range cards {
		if cardOf(c)["state"] == "more" {
			more = cardOf(c)
		} else {
			singles++
		}
	}
	if singles != 5 || more == nil || more["more"] != float64(3) {
		t.Fatalf("singles %d, more %v", singles, more)
	}
	var total float64
	for _, c := range cards {
		if cardOf(c)["state"] != "more" {
			total += cardOf(c)["amount_kobo"].(float64)
		}
	}
	if total+more["amount_kobo"].(float64) != float64(100000*(1+2+3+4+5+6+7+8)) {
		t.Fatalf("totals: %v + %v", total, more["amount_kobo"])
	}
	// Later on a card of its own: the count stands.
	for _, c := range cards {
		if cardOf(c)["state"] == "none" {
			owner.must(200, "POST", "/v1/taskiem-chat/money-in/"+c["id"].(string)+"/answer", map[string]any{"answer": "later"})
			break
		}
	}
	for _, c := range moneyCards(t, owner, "money_in") {
		if cardOf(c)["state"] == "more" && cardOf(c)["more"] != float64(3) {
			t.Fatalf("the count changed: %v", cardOf(c))
		}
	}
}
