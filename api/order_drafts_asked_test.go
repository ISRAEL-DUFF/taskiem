package api_test

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// newOrderWorld is a business for the app's New order (docs/spec/
// mobile-app-look.md, "New order"): its own WhatsApp number, a page and a
// catalogue (Chapman at ₦1,500, Zobo with 3 left), a cashier and a viewer,
// a customer who wrote, and another business. Customers' messages are
// read as they come, with no model.
type newOrderWorld struct {
	*waTablesWorld
	alpha, cashier, viewer, beta *client
	chapman, zobo, chat          string
}

const newOrderCustomer = "+2348031112222"

func newOrderSetup(t *testing.T, payPage bool) *newOrderWorld {
	t.Helper()
	w := &newOrderWorld{waTablesWorld: newWATablesWorld(t)}
	w.srv.PublicHosts = []string{shopDomain}
	w.graph.AddNumber(pnA, tokA, "+234 800 000 0001")
	w.alpha = w.tenant(t, "Mama Put Kitchen", "owner@mamaput.test")
	verifyPhone(t, w.world, w.alpha, "phone", "business")
	w.alpha.must(200, "PUT", "/v1/whatsapp/number", map[string]any{"phone_number_id": pnA, "waba_id": "300000000000001", "access_token": tokA, "own_app": false})
	w.alpha.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	w.cashier = w.member(t, w.alpha, "cashier@mamaput.test", "cashier")
	w.viewer = w.member(t, w.alpha, "viewer@mamaput.test", "viewer")
	w.beta = w.tenant(t, "Other Shop", "owner@other.test")

	w.srv.Orders = &storefront.Orders{Pool: w.env.DB.App, Vault: w.env.Vault, PreviewDomain: shopDomain,
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}}
	w.srv.Orders.ChatNotify = w.srv.ChatNotify
	w.srv.OrderTransfers = func(context.Context, uuid.UUID) bool { return payPage }
	w.srv.OrderReadInline = true

	w.alpha.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "mama-put", "draft": map[string]any{"name": "Mama Put Kitchen"}})
	table := w.alpha.must(201, "POST", "/v1/storefront/catalogue/make", map[string]any{"kind": "products"})["table_id"].(string)
	w.alpha.must(201, "POST", "/v1/tables/"+table+"/rows", map[string]any{"row": map[string]any{"name": "Chapman", "price": 1500, "available": true}})
	w.alpha.must(201, "POST", "/v1/tables/"+table+"/rows", map[string]any{"row": map[string]any{"name": "Zobo", "price": 800, "available": true}})
	for _, it := range w.alpha.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)["items"].([]any) {
		switch it := it.(map[string]any); it["name"] {
		case "Chapman":
			w.chapman = it["id"].(string)
		case "Zobo":
			w.zobo = it["id"].(string)
		}
	}
	w.say(t, "Good afternoon")
	w.chat = w.cashier.must(200, "GET", "/v1/customer-chats", nil)["chats"].([]any)[0].(map[string]any)["id"].(string)
	return w
}

func (w *newOrderWorld) say(t *testing.T, text string) []whatsapptest.Sent {
	t.Helper()
	return w.sendTo(t, "/channels/whatsapp", pnA, waSecret, newOrderCustomer, whatsapptest.Text(text))
}

func (w *newOrderWorld) asked(c *client) []any {
	return c.must(200, "GET", "/v1/order-drafts?status=asked", nil)["orders"].([]any)
}

// draft is the thread's draft by its id, as the card reads it.
func (w *newOrderWorld) draft(t *testing.T, id string) map[string]any {
	t.Helper()
	for _, o := range w.cashier.must(200, "GET", "/v1/customer-chats/"+w.chat+"/orders", nil)["orders"].([]any) {
		if o := o.(map[string]any); o["id"] == id {
			return o
		}
	}
	t.Fatalf("no draft %s", id)
	return nil
}

func (w *newOrderWorld) change(t *testing.T, d map[string]any, op map[string]any) map[string]any {
	t.Helper()
	op["version"] = d["version"]
	return w.cashier.must(200, "PUT", "/v1/order-drafts/"+d["id"].(string), op)
}

// ready is a started order of two Chapman, delivered with its fee.
func (w *newOrderWorld) ready(t *testing.T) map[string]any {
	t.Helper()
	d := w.cashier.must(201, "POST", "/v1/customer-chats/"+w.chat+"/orders", nil)
	d = w.change(t, d, map[string]any{"op": "add", "item_id": w.chapman, "quantity": 2})
	return w.change(t, d, map[string]any{"op": "details", "fulfilment": "delivery", "address": "Shop 14, Bodija market", "delivery_kobo": 250000})
}

// Staff start an order in a customer's thread, put a one-off line on it,
// and send the whole order to the customer to confirm; it waits on the
// business's list of orders sent to customers until it is confirmed.
// Only orders asked, only this business's, only for those who handle
// orders.
func TestNewOrderSentToConfirm(t *testing.T) {
	w := newOrderSetup(t, false)
	cashier := w.cashier
	if n := len(w.asked(cashier)); n != 0 {
		t.Fatalf("asked before any: %d", n)
	}
	cashier.must(400, "GET", "/v1/order-drafts", nil)
	cashier.must(400, "GET", "/v1/order-drafts?status=open", nil)
	w.viewer.must(403, "GET", "/v1/order-drafts?status=asked", nil)

	// Started by hand: nothing to send yet.
	d := cashier.must(201, "POST", "/v1/customer-chats/"+w.chat+"/orders", nil)
	id := d["id"].(string)
	if e := cashier.must(400, "POST", "/v1/order-drafts/"+id+"/ask", map[string]any{"version": d["version"]}); !strings.Contains(e["error"].(string), "no items") {
		t.Fatalf("an empty order sent: %v", e)
	}
	// How many an item is added at: 1 to 10,000.
	for _, q := range []any{0, -1, 10_001} {
		cashier.must(400, "PUT", "/v1/order-drafts/"+id, map[string]any{"version": d["version"], "op": "add", "item_id": w.chapman, "quantity": q})
	}
	d = w.change(t, d, map[string]any{"op": "add", "item_id": w.chapman, "quantity": 2})
	// Not ready (pickup or delivery not said), but not empty: refused,
	// with why.
	if e := cashier.must(400, "POST", "/v1/order-drafts/"+id+"/ask", map[string]any{"version": d["version"]}); !strings.Contains(e["error"].(string), "delivered or picked up") {
		t.Fatalf("a not-ready order sent: %v", e)
	}
	// A one-off line: on this order only, never a product.
	for _, bad := range []map[string]any{{"name": "", "price_kobo": 150000}, {"name": "Crate", "price_kobo": 0}, {"name": "Crate", "price_kobo": 150000, "quantity": 10_001},
		{"name": strings.Repeat("x", 121), "price_kobo": 150000}} {
		bad["op"], bad["version"] = "own", d["version"]
		cashier.must(400, "PUT", "/v1/order-drafts/"+id, bad)
	}
	w.viewer.must(403, "PUT", "/v1/order-drafts/"+id, map[string]any{"version": d["version"], "op": "own", "name": "Crate packaging", "price_kobo": 150000})
	d = w.change(t, d, map[string]any{"op": "own", "name": "Crate  packaging", "price_kobo": 150000})
	lines := d["lines"].([]any)
	own := lines[1].(map[string]any)
	if len(lines) != 2 || own["name"] != "Crate packaging" || own["price_kobo"] != float64(150000) || own["quantity"] != float64(1) || own["item_id"] != nil || own["own"] != true {
		t.Fatalf("own line: %s", toJSON(d))
	}
	// A one-off line named as a product keeps its own price, on its own line.
	d = w.change(t, d, map[string]any{"op": "own", "name": "Chapman", "price_kobo": 120000, "quantity": 2})
	if l := d["lines"].([]any)[2].(map[string]any); l["item_id"] != nil || l["price_kobo"] != float64(120000) || d["items_kobo"] != float64(2*150000+150000+2*120000) {
		t.Fatalf("own line named as a product: %s", toJSON(d))
	}
	// Its how many and price change as any line's; no item is picked for it.
	d = w.change(t, d, map[string]any{"op": "quantity", "line": 2, "quantity": 3})
	d = w.change(t, d, map[string]any{"op": "price", "line": 2, "price_kobo": 100000})
	cashier.must(400, "PUT", "/v1/order-drafts/"+id, map[string]any{"version": d["version"], "op": "choose", "line": 2, "item_id": w.chapman})
	cashier.must(400, "PUT", "/v1/order-drafts/"+id, map[string]any{"version": d["version"], "op": "new_product", "line": 2, "name": "Chapman", "price_kobo": 100000})
	cashier.must(400, "PUT", "/v1/order-drafts/"+id, map[string]any{"version": d["version"], "op": "new_product", "line": -1, "name": "Ice", "price_kobo": 50000})
	d = w.change(t, d, map[string]any{"op": "remove", "line": 2})
	// The catalogue has no product of it.
	for _, it := range w.alpha.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)["items"].([]any) {
		if it.(map[string]any)["name"] == "Crate packaging" {
			t.Fatal("a one-off line was added to the products")
		}
	}

	// Delivered, with its fee and a note: ready, and sent whole.
	d = w.change(t, d, map[string]any{"op": "details", "fulfilment": "delivery", "address": "Shop 14, Bodija market", "delivery_kobo": 250000, "note": "Friday morning"})
	if d["ready"] != true || d["total_kobo"] != float64(2*150000+150000+250000) {
		t.Fatalf("ready: %s", toJSON(d))
	}
	before := len(w.graph.Sent(newOrderCustomer))
	d = cashier.must(200, "POST", "/v1/order-drafts/"+id+"/ask", map[string]any{"version": d["version"]})
	got := w.graph.Sent(newOrderCustomer)[before:]
	if d["status"] != "asked" || d["to_confirm"] != true || d["changed_since_sent"] != nil || len(got) != 1 {
		t.Fatalf("sent: %s %+v", toJSON(d), got)
	}
	for _, want := range []string{"Here is your order:", "2 × Chapman  ₦3,000", "1 × Crate packaging  ₦1,500", "Delivery to Shop 14, Bodija market  ₦2,500",
		"Note: Friday morning", "Total  ₦7,000", "Reply YES to confirm it, or tell us what to change."} {
		if !strings.Contains(got[0].Text, want) {
			t.Fatalf("sent lacks %q: %q", want, got[0].Text)
		}
	}

	// Waiting for the customer: this business's, with who it is for.
	list := w.asked(cashier)
	if len(list) != 1 {
		t.Fatalf("asked: %s", toJSON(list))
	}
	a := list[0].(map[string]any)
	if a["id"] != id || a["chat_id"] != w.chat || a["customer_name"] == nil || a["customer_name"] == "" || a["total_kobo"] != float64(700000) {
		t.Fatalf("asked: %s", toJSON(a))
	}
	if n := len(w.asked(w.beta)); n != 0 {
		t.Fatalf("another business sees %d", n)
	}
	// Confirmed by staff: an order, its one-off line kept by its name, and
	// off the list.
	c := cashier.must(200, "POST", "/v1/order-drafts/"+id+"/confirm", map[string]any{"version": d["version"]})
	ord := c["order"].(map[string]any)
	if ord["status"] != "confirmed" {
		t.Fatalf("confirmed: %s", toJSON(c))
	}
	so := cashier.must(200, "GET", "/v1/storefront/orders/"+ord["reference"].(string), nil)["order"].(map[string]any)
	if s := toJSON(so); !strings.Contains(s, `"name":"Crate packaging"`) || !strings.Contains(s, `"line_kobo":150000`) || so["total_kobo"] != float64(700000) {
		t.Fatalf("the order: %s", s)
	}
	if told := w.graph.Sent(newOrderCustomer); !strings.Contains(told[len(told)-1].Text, "1 × Crate packaging  ₦1,500") {
		t.Fatalf("told: %q", told[len(told)-1].Text)
	}
	if n := len(w.asked(cashier)); n != 0 {
		t.Fatalf("asked after confirm: %d", n)
	}
	cashier.must(409, "PUT", "/v1/order-drafts/"+id, map[string]any{"version": ord["version"], "op": "own", "name": "Ice", "price_kobo": 50000})
}

// The customer's yes confirms the order sent to them by itself (the
// founder, 9 December 2026): paid by the pay link where the business takes
// payment on the order's page; the customer told as staff confirming would
// tell them, those who handle orders told too. A yes to an order changed
// since it was sent confirms nothing: it goes back to staff, while staff's
// change keeps it waiting, marked changed. Anything else they say is not a
// yes.
func TestNewOrderCustomersYes(t *testing.T) {
	w := newOrderSetup(t, true)
	d := w.ready(t)
	id := d["id"].(string)
	w.cashier.must(200, "POST", "/v1/order-drafts/"+id+"/ask", map[string]any{"version": d["version"]})

	// Not a yes: still waiting.
	w.say(t, "yes but make it 3")
	if got := w.draft(t, id); got["status"] != "asked" {
		t.Fatalf("a question confirmed it: %s", toJSON(got))
	}
	// Staff change it after it went: still waiting, marked changed; their
	// yes to the old one is not a confirm, and it goes back to staff.
	d = w.change(t, w.draft(t, id), map[string]any{"op": "quantity", "line": 0, "quantity": 3})
	if d["status"] != "asked" || d["changed_since_sent"] != true {
		t.Fatalf("changed since sent: %s", toJSON(d))
	}
	if a := w.asked(w.cashier); len(a) != 1 || a[0].(map[string]any)["changed_since_sent"] != true {
		t.Fatalf("waiting: %s", toJSON(a))
	}
	before := len(w.graph.Sent(newOrderCustomer))
	w.say(t, "Yes please")
	if got := w.draft(t, id); got["status"] != "open" || got["reference"] != nil {
		t.Fatalf("an outdated yes: %s", toJSON(got))
	}
	if n := len(w.asked(w.cashier)); n != 0 || len(w.graph.Sent(newOrderCustomer)) != before {
		t.Fatalf("an outdated yes: waiting %d, told %v", n, w.graph.Sent(newOrderCustomer)[before:])
	}

	// Sent again: their yes confirms it.
	d = w.draft(t, id)
	d = w.cashier.must(200, "POST", "/v1/order-drafts/"+id+"/ask", map[string]any{"version": d["version"]})
	if d["changed_since_sent"] != nil || d["status"] != "asked" {
		t.Fatalf("sent again: %s", toJSON(d))
	}
	before = len(w.graph.Sent(newOrderCustomer))
	w.say(t, "OK, thank you!")
	got := w.draft(t, id)
	if got["status"] != "confirmed" || got["pay"] != "transfer" || got["reference"] == nil {
		t.Fatalf("their yes: %s", toJSON(got))
	}
	told := w.graph.Sent(newOrderCustomer)[before:]
	if len(told) != 1 || !strings.Contains(told[0].Text, got["reference"].(string)) || !strings.Contains(told[0].Text, "3 × Chapman") {
		t.Fatalf("told: %+v", told)
	}
	if n := len(w.asked(w.cashier)); n != 0 {
		t.Fatalf("still waiting: %d", n)
	}
	// An order, as staff confirming makes one; and the bell for those who
	// handle orders.
	so := w.cashier.must(200, "GET", "/v1/storefront/orders/"+got["reference"].(string), nil)["order"].(map[string]any)
	if so["status"] != "awaiting_payment" || so["total_kobo"] != float64(3*150000+250000) {
		t.Fatalf("the order: %s", toJSON(so))
	}
	if s := toJSON(w.cashier.must(200, "GET", "/v1/notifications", nil)); !strings.Contains(s, "A customer confirmed their order") || !strings.Contains(s, got["reference"].(string)) {
		t.Fatalf("not told: %s", s)
	}
	// A second yes changes nothing.
	w.say(t, "yes")
	if again := w.draft(t, id); again["version"] != got["version"] {
		t.Fatalf("a second yes: %s", toJSON(again))
	}
}

// With no page to pay on, a customer's yes makes an order paid as arranged.
func TestNewOrderYesArranged(t *testing.T) {
	w := newOrderSetup(t, false)
	d := w.ready(t)
	w.cashier.must(200, "POST", "/v1/order-drafts/"+d["id"].(string)+"/ask", map[string]any{"version": d["version"]})
	w.say(t, "confirm")
	if got := w.draft(t, d["id"].(string)); got["status"] != "confirmed" || got["pay"] != "later" {
		t.Fatalf("arranged: %s", toJSON(got))
	}
}

// An order changed while its message went to the customer is not marked
// sent: 409, to be looked at and sent again.
func TestNewOrderAskRace(t *testing.T) {
	w := newOrderSetup(t, false)
	d := w.ready(t)
	id := d["id"].(string)
	w.graph.SetDelay(600 * time.Millisecond)
	type answer struct {
		code int
		body map[string]any
	}
	done := make(chan answer, 1)
	go func() {
		code, body := w.cashier.do("POST", "/v1/order-drafts/"+id+"/ask", map[string]any{"version": d["version"]})
		done <- answer{code, body}
	}()
	time.Sleep(250 * time.Millisecond)
	w.graph.SetDelay(0)
	changed := w.change(t, d, map[string]any{"op": "quantity", "line": 0, "quantity": 5})
	got := <-done
	if got.code != 409 || !strings.Contains(got.body["error"].(string), "while it was being sent") {
		t.Fatalf("ask over a change: %d %v", got.code, got.body)
	}
	now := w.draft(t, id)
	if now["status"] != "open" || now["version"] != changed["version"] || len(w.asked(w.cashier)) != 0 {
		t.Fatalf("marked sent: %s", toJSON(now))
	}
	// Sent again, as it is now.
	w.cashier.must(200, "POST", "/v1/order-drafts/"+id+"/ask", map[string]any{"version": now["version"]})
	if sent := w.graph.Sent(newOrderCustomer); !strings.Contains(sent[len(sent)-1].Text, "5 × Chapman") {
		t.Fatalf("sent again: %q", sent[len(sent)-1].Text)
	}
}

// An empty order staff started does not stop a business with no model from
// reading the customer's plain order: its lines go onto it.
func TestNewOrderEmptyDraftReads(t *testing.T) {
	w := newOrderSetup(t, false)
	d := w.cashier.must(201, "POST", "/v1/customer-chats/"+w.chat+"/orders", nil)
	w.say(t, "I need 2 chapman")
	got := w.draft(t, d["id"].(string))
	lines := got["lines"].([]any)
	if len(lines) != 1 || lines[0].(map[string]any)["item_id"] != w.chapman || lines[0].(map[string]any)["quantity"] != float64(2) {
		t.Fatalf("read onto the empty order: %s", toJSON(got))
	}
}

// Who is it for?: the customers searched by name on the server, past the
// latest 200.
func TestCustomerChatsSearch(t *testing.T) {
	w := newOrderSetup(t, false)
	// Another customer, named on WhatsApp.
	body := bytes.Replace(whatsapptest.Delivery(pnA, "+2348035556666", "wamid.ngozi", whatsapptest.Text("Hello")), []byte(`"Someone"`), []byte(`"Ngozi Bakery"`), 1)
	if st, raw := w.post(t, "/channels/whatsapp", body, whatsapp.Sign(waSecret, body)); st != 200 {
		t.Fatalf("delivery: %d %s", st, raw)
	}
	w.cashier.must(400, "GET", "/v1/customer-chats?q=n", nil)
	all := w.cashier.must(200, "GET", "/v1/customer-chats", nil)["chats"].([]any)
	if len(all) != 2 {
		t.Fatalf("chats: %s", toJSON(all))
	}
	found := w.cashier.must(200, "GET", "/v1/customer-chats?q=ngozi%20bak", nil)["chats"].([]any)
	if len(found) != 1 || found[0].(map[string]any)["name"] != "Ngozi Bakery" {
		t.Fatalf("by name: %s", toJSON(found))
	}
	if found := w.cashier.must(200, "GET", "/v1/customer-chats?q=5556666", nil)["chats"].([]any); len(found) != 1 {
		t.Fatalf("by number: %s", toJSON(found))
	}
	if found := w.cashier.must(200, "GET", "/v1/customer-chats?q=zzz", nil)["chats"].([]any); len(found) != 0 {
		t.Fatalf("none: %s", toJSON(found))
	}
	w.viewer.must(403, "GET", "/v1/customer-chats?q=ngozi", nil)
}
