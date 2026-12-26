package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// Customers' orders read by the understanding engine first (phase 4): a
// plain order is read with no model; one that names only things not in
// the catalogue is still an order, its lines kept as written; staff add
// such a thing as a new product, or say it is not sold (the customer is
// told with the order); the words of a line staff gave an item are kept,
// so the next order that says them is matched at once.
func TestCustomerOrdersWithThingsNotInTheCatalogue(t *testing.T) {
	w := newWATablesWorld(t)
	w.srv.PublicHosts = []string{shopDomain}
	w.graph.AddNumber(pnA, tokA, "+234 800 000 0001")
	alpha := w.tenant(t, "Mama Put Kitchen", "owner@mamaput.test")
	verifyPhone(t, w.world, alpha, "phone", "business")
	alpha.must(200, "PUT", "/v1/whatsapp/number", map[string]any{"phone_number_id": pnA, "waba_id": "300000000000001", "access_token": tokA, "own_app": false})
	alpha.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	cashier := w.member(t, alpha, "cashier@mamaput.test", "cashier")
	w.srv.Orders = &storefront.Orders{Pool: w.env.DB.App, Vault: w.env.Vault, PreviewDomain: shopDomain,
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}}
	w.srv.Orders.ChatNotify = w.srv.ChatNotify
	w.srv.OrderReadInline = true
	w.srv.OrderTransfers = func(context.Context, uuid.UUID) bool { return true }
	alpha.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "mama-put", "draft": map[string]any{"name": "Mama Put Kitchen"}})
	table := alpha.must(201, "POST", "/v1/storefront/catalogue/make", map[string]any{"kind": "products"})["table_id"].(string)
	for _, it := range []map[string]any{{"name": "Jollof rice plate", "price": 4500, "available": true}, {"name": "Chapman", "price": 1500, "available": true}} {
		alpha.must(201, "POST", "/v1/tables/"+table+"/rows", map[string]any{"row": it})
	}
	alpha.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)
	model := &ai.Fake{Respond: func(ai.Request) (*ai.Response, error) {
		return &ai.Response{JSON: json.RawMessage(`{"orderable":false,"lines":[],"fulfilment":"","address":"","when":"","note":"","answers":[]}`)}, nil
	}}
	w.srv.AI = &api.AISettings{Provider: model}

	orderOf := func(customer, text string) map[string]any {
		t.Helper()
		w.sendTo(t, "/channels/whatsapp", pnA, waSecret, customer, whatsapptest.Text(text))
		var chat string
		for _, c := range cashier.must(200, "GET", "/v1/customer-chats", nil)["chats"].([]any) {
			c := c.(map[string]any)
			if c["phone"] == customer {
				chat = c["id"].(string)
			}
		}
		if chat == "" {
			t.Fatalf("no thread for %s", customer)
		}
		os := cashier.must(200, "GET", "/v1/customer-chats/"+chat+"/orders", nil)["orders"].([]any)
		if len(os) == 0 {
			t.Fatalf("%q: no order", text)
		}
		return os[len(os)-1].(map[string]any)
	}
	lines := func(d map[string]any) []map[string]any {
		var out []map[string]any
		for _, l := range d["lines"].([]any) {
			out = append(out, l.(map[string]any))
		}
		return out
	}

	// A plain order, read with no model: Chapman matched, malt kept as
	// written.
	d := orderOf("+2348031110001", "I need 3 crates of malt and 2 chapman, I'll come and pick it up")
	if n := len(model.Requests()); n != 0 {
		t.Fatalf("the model was asked %d times about a plain order", n)
	}
	ls := lines(d)
	if len(ls) != 2 || ls[0]["item_id"] != nil || ls[0]["said"] != "3 crates of malt" || ls[1]["name"] != "Chapman" || ls[1]["quantity"] != float64(2) || d["fulfilment"] != "pickup" {
		t.Fatalf("order: %s", toJSON(d))
	}
	// Malt, added as a new product at ₦500, is on the line.
	d = cashier.must(200, "PUT", "/v1/order-drafts/"+d["id"].(string), map[string]any{"version": d["version"], "op": "new_product", "line": 0, "name": "Malt", "price_kobo": 50000})
	// Malt has no unit and they said crates: how many is asked, never
	// guessed, their words shown.
	if l := lines(d)[0]; l["name"] != "Malt" || l["price_kobo"] != float64(50000) || l["quantity"] != nil || l["asked_for"] != "3 crates" ||
		l["ask"].(map[string]any)["text"] != "They asked for 3 crates. How many Malt is that?" {
		t.Fatalf("new product: %s", toJSON(d))
	}
	d = cashier.must(200, "PUT", "/v1/order-drafts/"+d["id"].(string), map[string]any{"version": d["version"], "op": "quantity", "line": 0, "quantity": 72})
	if l := lines(d)[0]; l["quantity"] != float64(72) || l["ask"] != nil || l["said_unit"] != nil || l["asked_for"] != "3 crates" {
		t.Fatalf("answered: %s", toJSON(d))
	}

	// Only things not in the catalogue: still an order.
	d = orderOf("+2348031110002", "please send 2 bottles of zobo and 1 pack of puff puff")
	if ls := lines(d); len(ls) != 2 || ls[0]["item_id"] != nil || ls[1]["item_id"] != nil {
		t.Fatalf("unlisted only: %s", toJSON(d))
	}
	// Not sold: off the order, kept to tell the customer.
	d = cashier.must(200, "PUT", "/v1/order-drafts/"+d["id"].(string), map[string]any{"version": d["version"], "op": "not_sold", "line": 1})
	if ls := lines(d); len(ls) != 1 || len(d["not_sold"].([]any)) != 1 || d["not_sold"].([]any)[0] != "1 pack of puff puff" {
		t.Fatalf("not sold: %s", toJSON(d))
	}
	// Zobo is their Chapman: picked, and its words kept.
	chapman := ls[1]["item_id"].(string)
	d = cashier.must(200, "PUT", "/v1/order-drafts/"+d["id"].(string), map[string]any{"version": d["version"], "op": "choose", "line": 0, "item_id": chapman})
	if lines(d)[0]["name"] != "Chapman" {
		t.Fatalf("chosen: %s", toJSON(d))
	}
	// The next order that says zobo: Chapman at once; and malt, now sold.
	d = orderOf("+2348031110003", "I want 4 zobo and 1 crate of malt")
	if ls := lines(d); len(ls) != 2 || ls[0]["name"] != "Chapman" || ls[0]["quantity"] != float64(4) || ls[1]["name"] != "Malt" {
		t.Fatalf("learnt: %s", toJSON(d))
	}
	if n := len(model.Requests()); n != 0 {
		t.Fatalf("the model was asked %d times", n)
	}
	// With no model at all (AI not on the plan): a plain order is still read.
	w.srv.AI = nil
	if ls := lines(orderOf("+2348031110004", "please send 2 chapman")); len(ls) != 1 || ls[0]["name"] != "Chapman" {
		t.Fatalf("no model: %v", ls)
	}
}
