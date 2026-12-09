package api_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// The app's New order (docs/spec/mobile-app-look.md, "New order"): staff
// start an order in a customer's thread, put a line of their own on it at
// its price, and send the whole order to the customer to confirm; it waits
// on the business's list of orders sent to customers until it is
// confirmed. Only orders asked, only this business's, only for those who
// handle orders.
func TestNewOrderSentToConfirm(t *testing.T) {
	w := newWATablesWorld(t)
	w.srv.PublicHosts = []string{shopDomain}
	w.graph.AddNumber(pnA, tokA, "+234 800 000 0001")
	alpha := w.tenant(t, "Mama Put Kitchen", "owner@mamaput.test")
	verifyPhone(t, w.world, alpha, "phone", "business")
	alpha.must(200, "PUT", "/v1/whatsapp/number", map[string]any{"phone_number_id": pnA, "waba_id": "300000000000001", "access_token": tokA, "own_app": false})
	alpha.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	cashier := w.member(t, alpha, "cashier@mamaput.test", "cashier")
	viewer := w.member(t, alpha, "viewer@mamaput.test", "viewer")
	beta := w.tenant(t, "Other Shop", "owner@other.test")

	w.srv.Orders = &storefront.Orders{Pool: w.env.DB.App, Vault: w.env.Vault, PreviewDomain: shopDomain,
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}}
	w.srv.Orders.ChatNotify = w.srv.ChatNotify
	w.srv.OrderTransfers = func(context.Context, uuid.UUID) bool { return false }

	alpha.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "mama-put", "draft": map[string]any{"name": "Mama Put Kitchen"}})
	table := alpha.must(201, "POST", "/v1/storefront/catalogue/make", map[string]any{"kind": "products"})["table_id"].(string)
	alpha.must(201, "POST", "/v1/tables/"+table+"/rows", map[string]any{"row": map[string]any{"name": "Chapman", "price": 1500, "available": true}})
	var ch string
	for _, it := range alpha.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)["items"].([]any) {
		if it := it.(map[string]any); it["name"] == "Chapman" {
			ch = it["id"].(string)
		}
	}

	const customer = "+2348031112222"
	w.sendTo(t, "/channels/whatsapp", pnA, waSecret, customer, whatsapptest.Text("Good afternoon"))
	chat := cashier.must(200, "GET", "/v1/customer-chats", nil)["chats"].([]any)[0].(map[string]any)["id"].(string)
	asked := func(c *client) []any {
		return c.must(200, "GET", "/v1/order-drafts?status=asked", nil)["orders"].([]any)
	}
	if n := len(asked(cashier)); n != 0 {
		t.Fatalf("asked before any: %d", n)
	}
	// Only asked ones are listed so; only for those who handle orders.
	cashier.must(400, "GET", "/v1/order-drafts", nil)
	cashier.must(400, "GET", "/v1/order-drafts?status=open", nil)
	viewer.must(403, "GET", "/v1/order-drafts?status=asked", nil)

	// Started by hand: nothing to send yet.
	d := cashier.must(201, "POST", "/v1/customer-chats/"+chat+"/orders", nil)
	id := d["id"].(string)
	if e := cashier.must(400, "POST", "/v1/order-drafts/"+id+"/ask", map[string]any{"version": d["version"]}); !strings.Contains(e["error"].(string), "no items") {
		t.Fatalf("an empty order sent: %v", e)
	}
	// Two from the catalogue, and a line of their own at its price.
	d = cashier.must(200, "PUT", "/v1/order-drafts/"+id, map[string]any{"version": d["version"], "op": "add", "item_id": ch, "quantity": 2})
	d = cashier.must(200, "PUT", "/v1/order-drafts/"+id, map[string]any{"version": d["version"], "op": "new_product", "line": -1, "name": "Crate packaging", "price_kobo": 150000})
	lines := d["lines"].([]any)
	own := lines[len(lines)-1].(map[string]any)
	if len(lines) != 2 || own["name"] != "Crate packaging" || own["price_kobo"] != float64(150000) || own["quantity"] != float64(1) || own["item_id"] == nil {
		t.Fatalf("own line: %s", toJSON(d))
	}
	// A product there already by that name keeps the price given here.
	d = cashier.must(200, "PUT", "/v1/order-drafts/"+id, map[string]any{"version": d["version"], "op": "new_product", "line": -1, "name": "chapman", "price_kobo": 120000})
	if l := d["lines"].([]any)[2].(map[string]any); l["item_id"] != ch || l["price_kobo"] != float64(120000) {
		t.Fatalf("own line of a product there: %s", toJSON(d))
	}
	d = cashier.must(200, "PUT", "/v1/order-drafts/"+id, map[string]any{"version": d["version"], "op": "remove", "line": 2})
	// Delivered, with its fee: ready, and sent whole to the customer.
	d = cashier.must(200, "PUT", "/v1/order-drafts/"+id, map[string]any{"version": d["version"], "op": "details", "fulfilment": "delivery",
		"address": "Shop 14, Bodija market", "delivery_kobo": 250000})
	if d["ready"] != true || d["total_kobo"] != float64(2*150000+150000+250000) {
		t.Fatalf("ready: %s", toJSON(d))
	}
	before := len(w.graph.Sent(customer))
	d = cashier.must(200, "POST", "/v1/order-drafts/"+id+"/ask", map[string]any{"version": d["version"]})
	got := w.graph.Sent(customer)[before:]
	if d["status"] != "asked" || len(got) != 1 {
		t.Fatalf("sent: %s %+v", toJSON(d), got)
	}
	for _, want := range []string{"Here is your order:", "2 × Chapman  ₦3,000", "1 × Crate packaging  ₦1,500", "Delivery  ₦2,500", "Total  ₦7,000",
		"Reply YES to confirm it, or tell us what to change."} {
		if !strings.Contains(got[0].Text, want) {
			t.Fatalf("sent lacks %q: %q", want, got[0].Text)
		}
	}

	// Waiting for the customer: this business's, with who it is for.
	list := asked(cashier)
	if len(list) != 1 {
		t.Fatalf("asked: %s", toJSON(list))
	}
	a := list[0].(map[string]any)
	if a["id"] != id || a["chat_id"] != chat || a["customer_name"] == nil || a["customer_name"] == "" || a["total_kobo"] != float64(700000) {
		t.Fatalf("asked: %s", toJSON(a))
	}
	if n := len(asked(beta)); n != 0 {
		t.Fatalf("another business sees %d", n)
	}
	// Confirmed (they said yes): an order, and off the list.
	c := cashier.must(200, "POST", "/v1/order-drafts/"+id+"/confirm", map[string]any{"version": d["version"]})
	if c["order"].(map[string]any)["status"] != "confirmed" {
		t.Fatalf("confirmed: %s", toJSON(c))
	}
	if n := len(asked(cashier)); n != 0 {
		t.Fatalf("asked after confirm: %d", n)
	}
	// A confirmed order takes no line of its own.
	cashier.must(409, "PUT", "/v1/order-drafts/"+id, map[string]any{"version": c["order"].(map[string]any)["version"], "op": "new_product", "line": -1, "name": "Ice", "price_kobo": 50000})
}
