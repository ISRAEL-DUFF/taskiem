package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// Confirm and Confirm and pay under an order sent to a customer to confirm
// (the founder's New order demo; api/order_buttons.go): a press is their
// yes, through the same path and checks as a typed one.

// press sends the customer's press of a reply button.
func (w *newOrderWorld) press(t *testing.T, id, title string) []whatsapptest.Sent {
	t.Helper()
	return w.sendTo(t, "/channels/whatsapp", pnA, waSecret, newOrderCustomer, whatsapptest.ButtonReply(id, title))
}

// sentButtons sends the order to confirm and answers the buttons it went
// with.
func (w *newOrderWorld) sentButtons(t *testing.T, id string) []string {
	t.Helper()
	w.sent(t, id)
	last := w.graph.Last(t, newOrderCustomer)
	var out []string
	for _, b := range last.Buttons {
		out = append(out, b.Title+"="+b.ID)
	}
	return out
}

func buttonID(t *testing.T, buttons []string, title string) string {
	t.Helper()
	for _, b := range buttons {
		if got, id, _ := strings.Cut(b, "="); got == title {
			return id
		}
	}
	t.Fatalf("no %q in %v", title, buttons)
	return ""
}

func (w *newOrderWorld) chatOrders(t *testing.T) int {
	t.Helper()
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM storefront_orders WHERE kind = 'chat'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// On WhatsApp the order goes with Confirm and, where the business has a
// page to pay on, Confirm and pay; a press confirms it, paid by the link;
// a second press, or a typed yes after it, confirms nothing more.
func TestNewOrderButtonConfirms(t *testing.T) {
	w := newOrderSetup(t, true)
	id := w.ready(t)["id"].(string)
	buttons := w.sentButtons(t, id)
	if last := w.graph.Last(t, newOrderCustomer); last.Type != "interactive" || len(buttons) != 2 || !strings.Contains(last.Text, "Reply YES to confirm it") {
		t.Fatalf("sent: %+v", last)
	}
	pay := buttonID(t, buttons, "Confirm and pay")
	before := len(w.graph.Sent(newOrderCustomer))
	w.press(t, pay, "Confirm and pay")
	got := w.draft(t, id)
	if got["status"] != "confirmed" || got["pay"] != "transfer" || got["reference"] == nil {
		t.Fatalf("pressed: %s", toJSON(got))
	}
	if told := w.graph.Sent(newOrderCustomer)[before:]; len(told) != 1 || !strings.Contains(told[0].Text, "Pay by bank transfer here:") {
		t.Fatalf("told: %+v", told)
	}
	if b := w.bell(t); !strings.Contains(b, "A customer confirmed their order") {
		t.Fatalf("staff not told: %s", b)
	}
	// Pressed twice, Confirm too, then a typed yes: one order, told once.
	w.press(t, pay, "Confirm and pay")
	w.press(t, buttonID(t, buttons, "Confirm"), "Confirm")
	w.say(t, "yes")
	if n := w.chatOrders(t); n != 1 {
		t.Fatalf("orders: %d", n)
	}
	for _, m := range w.graph.Sent(newOrderCustomer)[before+1:] {
		if strings.Contains(m.Text, got["reference"].(string)) || strings.Contains(m.Text, "get back to you") {
			t.Fatalf("answered again: %+v", m)
		}
	}
}

// With no page to pay on, only Confirm; it confirms as a yes does (a
// delivery paid on delivery).
func TestNewOrderButtonNoPayPage(t *testing.T) {
	w := newOrderSetup(t, false)
	id := w.ready(t)["id"].(string)
	buttons := w.sentButtons(t, id)
	if len(buttons) != 1 {
		t.Fatalf("buttons: %v", buttons)
	}
	w.press(t, buttonID(t, buttons, "Confirm"), "Confirm")
	if got := w.draft(t, id); got["status"] != "confirmed" || got["pay"] != "on_delivery" {
		t.Fatalf("pressed: %s", toJSON(got))
	}
}

// A press on an order changed since it was sent, or on the version before
// it was sent again, is held as an outdated yes is: back with staff, who
// are told, and the customer has the holding reply.
func TestNewOrderButtonOutdated(t *testing.T) {
	w := newOrderSetup(t, false)
	id := w.ready(t)["id"].(string)
	first := buttonID(t, w.sentButtons(t, id), "Confirm")
	w.change(t, w.draft(t, id), map[string]any{"op": "quantity", "line": 0, "quantity": 3})
	before := len(w.graph.Sent(newOrderCustomer))
	w.press(t, first, "Confirm")
	if got := w.draft(t, id); got["status"] != "open" || got["reference"] != nil {
		t.Fatalf("an outdated press: %s", toJSON(got))
	}
	if told := w.graph.Sent(newOrderCustomer)[before:]; len(told) != 1 || told[0].Text != "Thanks, we'll get back to you shortly." {
		t.Fatalf("the holding reply: %+v", told)
	}
	if b := w.bell(t); !strings.Contains(b, "A customer said yes to an order changed since you sent it") {
		t.Fatalf("staff not told: %s", b)
	}

	// Sent again: the first message's button is still the old version.
	second := buttonID(t, w.sentButtons(t, id), "Confirm")
	if second == first {
		t.Fatal("the same button for another version")
	}
	w.press(t, first, "Confirm")
	if got := w.draft(t, id); got["status"] != "open" || got["reference"] != nil {
		t.Fatalf("the old version's press: %s", toJSON(got))
	}
	w.sent(t, id)
	third := buttonID(t, func() []string {
		var out []string
		for _, b := range w.graph.Last(t, newOrderCustomer).Buttons {
			out = append(out, b.Title+"="+b.ID)
		}
		return out
	}(), "Confirm")
	w.press(t, third, "Confirm")
	if got := w.draft(t, id); got["status"] != "confirmed" || got["lines"].([]any)[0].(map[string]any)["quantity"] != float64(3) {
		t.Fatalf("the version sent: %s", toJSON(got))
	}
}

// A button altered, or pressed in another customer's thread, confirms
// nothing, and is not read as their words either.
func TestNewOrderButtonForged(t *testing.T) {
	w := newOrderSetup(t, false)
	id := w.ready(t)["id"].(string)
	good := buttonID(t, w.sentButtons(t, id), "Confirm")
	// One character of the signed part changed.
	i := strings.LastIndex(good, ".") - 2
	forged := good[:i] + map[bool]string{true: "B", false: "A"}[good[i] == 'A'] + good[i+1:]
	before := len(w.graph.Sent(newOrderCustomer))
	w.press(t, forged, "Confirm")
	w.press(t, "oc1.nonsense", "Confirm")
	if got := w.draft(t, id); got["status"] != "asked" || got["reference"] != nil {
		t.Fatalf("a forged press: %s", toJSON(got))
	}
	if told := w.graph.Sent(newOrderCustomer)[before:]; len(told) != 0 {
		t.Fatalf("answered: %+v", told)
	}

	// Another customer of the business presses it in their own thread.
	other := "+2348035550000"
	w.sendTo(t, "/channels/whatsapp", pnA, waSecret, other, whatsapptest.Text("Hello"))
	w.sendTo(t, "/channels/whatsapp", pnA, waSecret, other, whatsapptest.ButtonReply(good, "Confirm"))
	if got := w.draft(t, id); got["status"] != "asked" || got["reference"] != nil {
		t.Fatalf("pressed in another thread: %s", toJSON(got))
	}
	// Their own press still confirms it.
	w.press(t, good, "Confirm")
	if got := w.draft(t, id); got["status"] != "confirmed" {
		t.Fatalf("their press: %s", toJSON(got))
	}
}

// In the app, the business's message that is the order sent to confirm
// carries Confirm and Confirm and pay while it waits on the person: a
// press confirms it (kept as their message), answers the pay link for
// Confirm and pay, and a second press answers already; another chat's
// button, or a forged one, is refused; once confirmed, no buttons.
func TestNewOrderAppButtons(t *testing.T) {
	w := newDoorShopWorld(t)
	w.srv.OrderReadInline = true
	w.srv.OrderTransfers = func(context.Context, uuid.UUID) bool { return true }
	w.owner.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	tolu, _ := w.personIn(t, "+2348031120092")
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz})["id"].(string)
	tolu.must(201, "POST", "/v1/me/chats/"+chat+"/messages", map[string]any{"text": "Good evening"})
	var item string
	for _, x := range tolu.must(200, "GET", "/v1/me/chats/"+chat+"/shop", nil)["items"].([]any) {
		if x.(map[string]any)["name"] == "Chapman" {
			item = x.(map[string]any)["id"].(string)
		}
	}
	thread := w.threadOf(t, personID(t, tolu))
	d := w.owner.must(201, "POST", "/v1/customer-chats/"+thread+"/orders", nil)
	did := d["id"].(string)
	d = w.owner.must(200, "PUT", "/v1/order-drafts/"+did, map[string]any{"version": d["version"], "op": "add", "item_id": item, "quantity": 2})
	d = w.owner.must(200, "PUT", "/v1/order-drafts/"+did, map[string]any{"version": d["version"], "op": "details", "fulfilment": "pickup"})

	confirmOf := func() map[string]any {
		var found map[string]any
		for _, m := range tolu.must(200, "GET", "/v1/me/chats/"+chat+"/messages", nil)["messages"].([]any) {
			if c, ok := m.(map[string]any)["confirm"].(map[string]any); ok {
				if found != nil {
					t.Fatal("two messages with buttons")
				}
				found = c
			}
		}
		return found
	}
	if c := confirmOf(); c != nil {
		t.Fatalf("buttons before it was sent: %v", c)
	}
	w.owner.must(200, "POST", "/v1/order-drafts/"+did+"/ask", map[string]any{"version": d["version"]})
	c := confirmOf()
	if c == nil || c["draft_id"] != did || c["button"] == nil || c["pay_button"] == nil {
		t.Fatalf("the buttons: %v", c)
	}

	// Forged, or for another chat: refused.
	tolu.must(400, "POST", "/v1/me/chats/"+chat+"/orders/confirm", map[string]any{"button": c["button"].(string) + "x"})
	ade, _ := w.personIn(t, "+2348031120093")
	adeChat := ade.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz})["id"].(string)
	ade.must(201, "POST", "/v1/me/chats/"+adeChat+"/messages", map[string]any{"text": "Hi"})
	ade.must(400, "POST", "/v1/me/chats/"+adeChat+"/orders/confirm", map[string]any{"button": c["button"]})

	got := tolu.must(200, "POST", "/v1/me/chats/"+chat+"/orders/confirm", map[string]any{"button": c["pay_button"], "client_id": "press-1"})
	if got["status"] != "confirmed" || got["reference"] == nil || !strings.HasPrefix(got["url"].(string), "https://") ||
		got["message"].(map[string]any)["body"] != "Confirm and pay" {
		t.Fatalf("pressed: %v", got)
	}
	again := tolu.must(200, "POST", "/v1/me/chats/"+chat+"/orders/confirm", map[string]any{"button": c["button"]})
	if again["status"] != "already" || again["reference"] != got["reference"] {
		t.Fatalf("again: %v", again)
	}
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM storefront_orders WHERE kind = 'chat'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("orders: %d %v", n, err)
	}
	if c := confirmOf(); c != nil {
		t.Fatalf("buttons once confirmed: %v", c)
	}
}
