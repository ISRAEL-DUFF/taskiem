package api_test

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/orders/read"
	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/whatsapp"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// The customer's yes to an order sent to them whole to confirm (the
// founder, 9 December 2026), as reviewed on 10 December: only a yes to the
// order as sent confirms it; anything else hands it back to staff.

// sent sends the order to the customer to confirm, as it is now.
func (w *newOrderWorld) sent(t *testing.T, id string) map[string]any {
	t.Helper()
	d := w.draft(t, id)
	return w.cashier.must(200, "POST", "/v1/order-drafts/"+id+"/ask", map[string]any{"version": d["version"]})
}

// staffSay is a member's message in the customer's chat.
func (w *newOrderWorld) staffSay(t *testing.T, text string) {
	t.Helper()
	w.cashier.must(201, "POST", "/v1/customer-chats/"+w.chat+"/messages", map[string]any{"text": text, "client_id": uuid.NewString()})
}

func (w *newOrderWorld) bell(t *testing.T) string {
	t.Helper()
	return toJSON(w.cashier.must(200, "GET", "/v1/notifications", nil))
}

// A "no, make it 3" hands the order back to staff: a later "ok" (to staff's
// own question) confirms nothing at 2; once staff send it again, the next
// yes confirms it.
func TestNewOrderNoHandsBack(t *testing.T) {
	w := newOrderSetup(t, false)
	id := w.ready(t)["id"].(string)
	w.sent(t, id)
	w.say(t, "No please make it 3, not 2")
	if got := w.draft(t, id); got["status"] != "open" || got["to_confirm"] != nil || got["reference"] != nil {
		t.Fatalf("after their no: %s", toJSON(got))
	}
	if n := len(w.asked(w.cashier)); n != 0 {
		t.Fatalf("still waiting on them: %d", n)
	}
	w.staffSay(t, "ok, will change it, alright?")
	w.say(t, "ok")
	got := w.draft(t, id)
	if got["status"] != "open" || got["reference"] != nil || got["lines"].([]any)[0].(map[string]any)["quantity"] != float64(2) {
		t.Fatalf("an ok to staff confirmed the old order: %s", toJSON(got))
	}
	// Changed and sent again: their yes confirms it, at 3.
	d := w.change(t, got, map[string]any{"op": "quantity", "line": 0, "quantity": 3})
	w.cashier.must(200, "POST", "/v1/order-drafts/"+id+"/ask", map[string]any{"version": d["version"]})
	w.say(t, "yes")
	if got := w.draft(t, id); got["status"] != "confirmed" || got["lines"].([]any)[0].(map[string]any)["quantity"] != float64(3) {
		t.Fatalf("their yes after it was sent again: %s", toJSON(got))
	}
}

// A yes to another question staff asked after the order went, or one
// older than the ask, is not a yes to the order: back to staff.
func TestNewOrderYesToAnotherQuestion(t *testing.T) {
	w := newOrderSetup(t, false)
	id := w.ready(t)["id"].(string)
	w.sent(t, id)
	w.staffSay(t, "Should I add a drink?")
	before := len(w.graph.Sent(newOrderCustomer))
	w.say(t, "👍")
	if got := w.draft(t, id); got["status"] != "open" || got["reference"] != nil {
		t.Fatalf("a 👍 to another question: %s", toJSON(got))
	}
	if told := w.graph.Sent(newOrderCustomer)[before:]; len(told) != 0 {
		t.Fatalf("told: %+v", told)
	}

	// Sent again; their "ok" was written before it went (it is read late).
	w.sent(t, id)
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE order_drafts SET asked_at = now() + interval '1 hour' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	w.say(t, "ok")
	if got := w.draft(t, id); got["status"] != "open" || got["reference"] != nil {
		t.Fatalf("an ok older than the ask: %s", toJSON(got))
	}
}

// A yes to an order changed since it was sent: back with staff, who are
// told, and the customer has a holding reply in their language.
func TestNewOrderOutdatedYesAnswered(t *testing.T) {
	w := newOrderSetup(t, false)
	id := w.ready(t)["id"].(string)
	w.sent(t, id)
	w.change(t, w.draft(t, id), map[string]any{"op": "quantity", "line": 0, "quantity": 3})
	before := len(w.graph.Sent(newOrderCustomer))
	w.say(t, "Yes please")
	if got := w.draft(t, id); got["status"] != "open" || got["reference"] != nil {
		t.Fatalf("an outdated yes: %s", toJSON(got))
	}
	told := w.graph.Sent(newOrderCustomer)[before:]
	if len(told) != 1 || told[0].Text != "Thanks, we'll get back to you shortly." {
		t.Fatalf("the holding reply: %+v", told)
	}
	if b := w.bell(t); !strings.Contains(b, "A customer said yes to an order changed since you sent it") || !strings.Contains(b, "/chat?with=c-"+w.chat) {
		t.Fatalf("staff not told: %s", b)
	}
	// Their yes said once more is not answered twice (the order is back
	// with staff, not waiting on them).
	w.say(t, "Yes please")
	if n := len(w.graph.Sent(newOrderCustomer)[before:]); n != 1 {
		t.Fatalf("answered again: %d", n)
	}
}

// A bell that cannot be written never undoes the customer's yes.
func TestNewOrderYesBellFails(t *testing.T) {
	w := newOrderSetup(t, false)
	id := w.ready(t)["id"].(string)
	w.sent(t, id)
	if _, err := w.env.DB.Admin.Exec(context.Background(), `ALTER TABLE notifications ADD CONSTRAINT zz_no_yes_bell CHECK (title <> 'A customer confirmed their order')`); err != nil {
		t.Fatal(err)
	}
	before := len(w.graph.Sent(newOrderCustomer))
	w.say(t, "yes")
	got := w.draft(t, id)
	if got["status"] != "confirmed" || got["reference"] == nil {
		t.Fatalf("a failed bell undid the yes: %s", toJSON(got))
	}
	if told := w.graph.Sent(newOrderCustomer)[before:]; len(told) != 1 || !strings.Contains(told[0].Text, got["reference"].(string)) {
		t.Fatalf("the customer not told: %+v", told)
	}
}

// With no page to pay on, a customer's yes to a delivery is paid on
// delivery, and they are told so; a pickup is paid as arranged.
func TestNewOrderYesPaysOnDelivery(t *testing.T) {
	w := newOrderSetup(t, false)
	id := w.ready(t)["id"].(string)
	w.sent(t, id)
	before := len(w.graph.Sent(newOrderCustomer))
	w.say(t, "confirm")
	if got := w.draft(t, id); got["status"] != "confirmed" || got["pay"] != "on_delivery" {
		t.Fatalf("a delivery: %s", toJSON(got))
	}
	if told := w.graph.Sent(newOrderCustomer)[before:]; len(told) != 1 || !strings.Contains(told[0].Text, "You pay when it arrives.") {
		t.Fatalf("told: %+v", told)
	}

	d := w.cashier.must(201, "POST", "/v1/customer-chats/"+w.chat+"/orders", nil)
	d = w.change(t, d, map[string]any{"op": "add", "item_id": w.chapman, "quantity": 1})
	d = w.change(t, d, map[string]any{"op": "details", "fulfilment": "pickup"})
	w.cashier.must(200, "POST", "/v1/order-drafts/"+d["id"].(string)+"/ask", map[string]any{"version": d["version"]})
	w.say(t, "ok")
	if got := w.draft(t, d["id"].(string)); got["status"] != "confirmed" || got["pay"] != "later" {
		t.Fatalf("a pickup: %s", toJSON(got))
	}
}

// A voice note that is not a yes hands the order back too.
func TestNewOrderVoiceNoHandsBack(t *testing.T) {
	w := newOrderSetup(t, false)
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Text: "no make it three"},
		Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 30 * time.Second}, Retention: time.Hour}
	w.alpha.must(200, "PUT", "/v1/languages", map[string]any{"languages": []string{}, "voice_notes": true})
	id := w.ready(t)["id"].(string)
	w.sent(t, id)
	w.graph.AddMedia("v-1", "audio/ogg; codecs=opus", voice.TestOgg(3, 100), 0)
	w.sendTo(t, "/channels/whatsapp", pnA, waSecret, newOrderCustomer, whatsapptest.Audio("v-1", "audio/ogg; codecs=opus", true))
	if got := w.draft(t, id); got["status"] != "open" || got["reference"] != nil {
		t.Fatalf("after their voice note: %s", toJSON(got))
	}
}

// A leftover empty order staff started does not stop a new one: it is
// taken up again. One with lines still does.
func TestNewOrderLeftoverEmptyDraft(t *testing.T) {
	w := newOrderSetup(t, false)
	a := w.cashier.must(201, "POST", "/v1/customer-chats/"+w.chat+"/orders", nil)
	b := w.cashier.must(201, "POST", "/v1/customer-chats/"+w.chat+"/orders", nil)
	if b["id"] != a["id"] || b["status"] != "open" || len(b["lines"].([]any)) != 0 {
		t.Fatalf("started again: %s", toJSON(b))
	}
	w.change(t, b, map[string]any{"op": "add", "item_id": w.chapman, "quantity": 1})
	if e := w.cashier.must(409, "POST", "/v1/customer-chats/"+w.chat+"/orders", nil); !strings.Contains(e["error"].(string), "being worked on") {
		t.Fatalf("an order with lines: %v", e)
	}
}

// A customer's order read while staff's empty order filled is not merged
// into staff's order: theirs is left as staff made it, the message for
// staff to read.
func TestNewOrderNotMergedIntoStaffOrder(t *testing.T) {
	w := newOrderSetup(t, false)
	d := w.cashier.must(201, "POST", "/v1/customer-chats/"+w.chat+"/orders", nil)
	id := d["id"].(string)
	const words = "abeg send zobo for the office"
	model := &ai.Fake{Respond: func(r ai.Request) (*ai.Response, error) {
		if strings.HasSuffix(r.Messages[len(r.Messages)-1].Text, words) {
			// Staff fill their order while the message is read.
			w.change(t, w.draft(t, id), map[string]any{"op": "add", "item_id": w.chapman, "quantity": 1})
			raw, _ := json.Marshal(read.Said{Orderable: true, Lines: []read.SaidLine{{Words: "zobo", Item: "Zobo", Quantity: 4}}})
			return &ai.Response{JSON: raw}, nil
		}
		return &ai.Response{JSON: json.RawMessage(`{"orderable":false,"lines":[],"fulfilment":"","address":"","when":"","note":"","answers":[]}`)}, nil
	}}
	w.srv.AI = &api.AISettings{Provider: model}
	w.say(t, words)
	if len(model.Requests()) == 0 {
		t.Fatal("the model did not read it")
	}
	got := w.draft(t, id)
	lines := got["lines"].([]any)
	if len(lines) != 1 || lines[0].(map[string]any)["item_id"] != w.chapman {
		t.Fatalf("merged into staff's order: %s", toJSON(got))
	}
}

// searchWorld is a New order world with a second customer, Olá, whose
// WhatsApp name is 40 letters with tone marks (more than 100 bytes).
func searchWorld(t *testing.T) (*newOrderWorld, string) {
	t.Helper()
	w := newOrderSetup(t, false)
	name := "Ọ̀ṣọ́ọ̀ṣẹ́ Ẹ̀ṣọ́ọ̀ṣẹ́ Ọ̀ṣẹ́ẹ̀ṣọ́"
	for utf8.RuneCountInString(name) < 40 {
		name += "ẹ"
	}
	if n := utf8.RuneCountInString(name); n != 40 || len(name) <= 100 {
		t.Fatalf("the name: %d characters, %d bytes", n, len(name))
	}
	body := []byte(strings.Replace(string(whatsapptest.Delivery(pnA, "+2348035556666", "wamid.ola", whatsapptest.Text("Hello"))), `"Someone"`, `"`+name+`"`, 1))
	if st, raw := w.post(t, "/channels/whatsapp", body, whatsapp.Sign(waSecret, body)); st != 200 {
		t.Fatalf("delivery: %d %s", st, raw)
	}
	return w, name
}

// A search's length is counted in characters, not bytes.
func TestCustomerChatsSearchCharacters(t *testing.T) {
	w, name := searchWorld(t)
	found := w.cashier.must(200, "GET", "/v1/customer-chats?q="+url.QueryEscape(name), nil)["chats"].([]any)
	if len(found) != 1 || found[0].(map[string]any)["name"] != name {
		t.Fatalf("by the whole name: %s", toJSON(found))
	}
	w.cashier.must(400, "GET", "/v1/customer-chats?q="+url.QueryEscape(strings.Repeat("ẹ", 101)), nil)
}

// A number typed as it is written at home is found as it is kept.
func TestCustomerChatsSearchLocalNumber(t *testing.T) {
	w, _ := searchWorld(t)
	for _, q := range []string{"08035556666", "0803 555 6666", "0803-555-6666", "+234 803 555 6666", "080355"} {
		if found := w.cashier.must(200, "GET", "/v1/customer-chats?q="+url.QueryEscape(q), nil)["chats"].([]any); len(found) != 1 {
			t.Fatalf("by %q: %s", q, toJSON(found))
		}
	}
}

// Who is it for?'s search reads lightly (no last message, no unread
// count, the book once for all, never per thread), and is limited per
// person, as it runs on each pause in typing.
func TestCustomerChatsSearchLight(t *testing.T) {
	w, _ := searchWorld(t)
	tenant := uuid.MustParse(w.alpha.must(200, "GET", "/v1/me", nil)["tenant_id"].(string))
	counts, stop := api.CustomerHeavyReads(tenant)
	defer stop()
	found := w.cashier.must(200, "GET", "/v1/customer-chats?q=5556666", nil)["chats"].([]any)
	if len(found) != 1 {
		t.Fatalf("found: %s", toJSON(found))
	}
	if f := found[0].(map[string]any); f["phone"] != "+2348035556666" || f["last"] != "" || f["unread"] != float64(0) || f["stopped"] != false || f["last_at"] == nil {
		t.Fatalf("a found customer: %s", toJSON(f))
	}
	if c := counts(); len(c) != 0 {
		t.Fatalf("a search read each thread in full: %v", c)
	}
	// The list itself still reads them in full (the counter counts).
	w.cashier.must(200, "GET", "/v1/customer-chats", nil)
	if counts()["last"] == 0 {
		t.Fatal("the counter counts nothing")
	}

	limited := false
	for range 40 {
		if code, _ := w.cashier.do("GET", "/v1/customer-chats?q=5556666", nil); code == 429 {
			limited = true
			break
		}
	}
	if !limited {
		t.Fatal("searches not limited")
	}
	// Another person searches on.
	w.alpha.must(200, "GET", "/v1/customer-chats?q=5556666", nil)
}

// In the app too: a message that is not a yes hands the order back, and
// a later "ok" confirms nothing; sent again, their yes confirms it.
func TestNewOrderAppNoHandsBack(t *testing.T) {
	w := newDoorShopWorld(t)
	w.srv.OrderReadInline = true
	w.owner.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	tolu, _ := w.personIn(t, "+2348031120092")
	id := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz})["id"].(string)
	tolu.must(201, "POST", "/v1/me/chats/"+id+"/messages", map[string]any{"text": "Good evening"})
	var item string
	for _, x := range tolu.must(200, "GET", "/v1/me/chats/"+id+"/shop", nil)["items"].([]any) {
		if x.(map[string]any)["name"] == "Chapman" {
			item = x.(map[string]any)["id"].(string)
		}
	}
	thread := w.threadOf(t, personID(t, tolu))
	d := w.owner.must(201, "POST", "/v1/customer-chats/"+thread+"/orders", nil)
	did := d["id"].(string)
	d = w.owner.must(200, "PUT", "/v1/order-drafts/"+did, map[string]any{"version": d["version"], "op": "add", "item_id": item, "quantity": 2})
	d = w.owner.must(200, "PUT", "/v1/order-drafts/"+did, map[string]any{"version": d["version"], "op": "details", "fulfilment": "pickup"})
	d = w.owner.must(200, "POST", "/v1/order-drafts/"+did+"/ask", map[string]any{"version": d["version"]})
	if d["to_confirm"] != true {
		t.Fatalf("sent: %s", toJSON(d))
	}
	status := func() string {
		for _, o := range w.owner.must(200, "GET", "/v1/customer-chats/"+thread+"/orders", nil)["orders"].([]any) {
			if o := o.(map[string]any); o["id"] == did {
				return o["status"].(string)
			}
		}
		return ""
	}
	tolu.must(201, "POST", "/v1/me/chats/"+id+"/messages", map[string]any{"text": "Make it 3 please"})
	if s := status(); s != "open" {
		t.Fatalf("after their no: %s", s)
	}
	tolu.must(201, "POST", "/v1/me/chats/"+id+"/messages", map[string]any{"text": "ok"})
	if s := status(); s != "open" {
		t.Fatalf("a later ok: %s", s)
	}
	d = w.owner.must(200, "GET", "/v1/customer-chats/"+thread+"/orders", nil)["orders"].([]any)[0].(map[string]any)
	w.owner.must(200, "POST", "/v1/order-drafts/"+did+"/ask", map[string]any{"version": d["version"]})
	tolu.must(201, "POST", "/v1/me/chats/"+id+"/messages", map[string]any{"text": "yes"})
	if s := status(); s != "confirmed" {
		t.Fatalf("their yes: %s", s)
	}
}
