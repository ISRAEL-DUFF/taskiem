package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// Things in the chat as people write them: a dozen of a thing by the
// crate is asked; each line's own money is the sale's in all; big counts
// are counts; a model's number, a size and two numbers in a row are a
// name's; stock in by a pack of known size is converted; a pack or a
// measure of a thing with no unit is asked; "on credit today" names no
// thing; an order "from the market" is no supplier's.
func TestItemsFixes2ByChat(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	owner := w.tenant(t, "Iya Femi Stores", "femi@stores.test")
	owner.must(200, "POST", "/v1/stock/setup", nil)
	for _, it := range []struct {
		name, unit string
		price      int
	}{{"Eggs", "crate", 300000}, {"Rice", "", 150000}, {"Beans", "", 80000}, {"Peak Milk", "pcs", 30000}, {"33 Export", "bottle", 50000},
		{"Pure Water", "sachet", 2000}, {"Bread", "piece", 100000}} {
		owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": it.name, "quantity": 100, "unit": it.unit, "price_kobo": it.price},
			"Idempotency-Key", strings.ReplaceAll(it.name, " ", "_"))
	}
	// A number gets twenty messages: several, each message on the next.
	var nums []string
	for i := range 4 {
		n := fmt.Sprintf("+2348010007%03d", i)
		w.bind(t, w.member(t, owner, fmt.Sprintf("m%d@stores.test", i), "admin"), n)
		nums = append(nums, n)
	}
	at := 0
	say := func(text string) string {
		t.Helper()
		return w.say(t, nums[at%len(nums)], text)
	}
	for _, c := range []struct{ say, want string }{
		// A dozen: 12 of a thing counted one by one; of eggs by the crate,
		// said again in crates.
		{"sold 2 dozen eggs", "a dozen is 12 pieces, not 12 crates"},
		{"I sold 2 dozen eggs", "a dozen is 12 pieces, not 12 crates"},
		{"sold 1 dozen bread", "Counted as: 1 dozen = 12 pieces."},
		// Each line's own money.
		{"I sold 2 rice 5k and 3 beans 2k", "Sold 2 Rice, 3 Beans for ₦7,000, in cash?"},
		{"I sold 12 rice 1800 and 1 beans 1200", "for ₦3,000, in cash?"},
		{"I sold 3 bread for 1,500 and 2 rice 800", "for ₦2,300, in cash?"},
		{"sold 2 rice 5k and 3 beans 2k", "Sold 2 Rice, 3 Beans for ₦7,000, in cash?"},
		{"sold 2 rice 5k and 3 beans", "Write it like"},
		// Big counts.
		{"I sold 100000 sachets water", "Sold 100000 sachets Pure Water for ₦2,000,000"},
		{"I sold 1,000 sachets of pure water 20k", "Sold 1000 sachets Pure Water for ₦20,000"},
		{"sold 1,000 sachets of pure water 20k", "Sold 1000 sachets Pure Water for ₦20,000"},
		// A number of a name.
		{"I sold 2 33 export 3k cash", "Sold 2 bottles 33 Export for ₦3,000"},
		{"2 33 export spoilt", "Change *33 Export* by -2 bottles"},
		{"adjust 33 export -2 spoilt", "Change *33 Export* by -2 bottles"},
		{"I sold 2 iPhone 13 pro 850k", "Not in your products yet: iPhone 13 pro."},
		{"I sold 1 Air Max 90 size 42 20k", "Not in your products yet: Air Max 90 size 42."},
		{"I sold 3 Hennessy VS 70cl 50k", "Not in your products yet: Hennessy VS 70cl."},
		{"I sold 5 Peak milk 400g tin 3k", "Not in your products yet: Peak milk 400g tin."},
		// No unit: a measure or a pack is asked; its size only in pieces.
		{"sold 5 kg of rice", "How many *Rice* come in 1 kg?"},
		{"1 bag of rice is 50 kg", "*Rice* has no unit, so it is counted one by one."},
		{"sold 2 bags of rice", "How many *Rice* come in 1 bag?"},
		// On credit, said with when.
		{"sold 2 rice on credit today", "On credit to whom? Send: *sold 2 rice on credit to* and their name."},
	} {
		if r := say(c.say); !strings.Contains(r, c.want) {
			t.Errorf("%q: %q, want %q", c.say, r, c.want)
		}
		say("cancel")
		at++
	}

	// Stock in by the carton of a thing counted in pieces, its size told.
	if r := say("2 cartons of peak milk came in"); !strings.Contains(r, "How many pieces is 1 carton?") {
		t.Errorf("unknown: %q", r)
	}
	say("1 carton of peak milk is 24 pieces")
	for _, m := range []string{"2 cartons of peak milk came in", "add 2 cartons of peak milk at 6000"} {
		n := nums[0]
		r := w.say(t, n, m)
		if !strings.Contains(r, "Add 48 pcs to *Peak Milk* (100 pcs → 148 pcs)") || !strings.Contains(r, "Counted as: 2 cartons = 48 pieces.") {
			t.Fatalf("%q: %q", m, r)
		}
		if strings.Contains(m, "6000") && !strings.Contains(r, "at ₦250 each") {
			t.Errorf("cost a piece: %q", r)
		}
		if m == "2 cartons of peak milk came in" {
			w.say(t, n, "cancel")
		}
	}
	if r := w.yes(t, nums[0]); !strings.Contains(r, "148") {
		t.Errorf("counted in: %q", r)
	}

	// An order to a supplier: only from one; a line with no number asked.
	if r := say("add supplier Dangote Depot 0803 123 4567 for rice"); !strings.Contains(r, "Dangote Depot") {
		t.Fatalf("add: %q", r)
	}
	w.yes(t, nums[at%len(nums)])
	if r := say("order 10 rice and beans from Dangote"); !strings.Contains(r, "How many *beans*?") {
		t.Errorf("no number: %q", r)
	}
	if r := say("get 2 rice from the market"); strings.Contains(r, "No supplier is called") {
		t.Errorf("the market: %q", r)
	}
}

// A new product sent again once it is made (the order moved on before
// it was put on its line) is the one put on the line, not refused as in
// the catalogue already.
func TestNewProductSentAgain(t *testing.T) {
	w := newWATablesWorld(t)
	w.srv.PublicHosts = []string{shopDomain}
	w.graph.AddNumber(pnA, tokA, "+234 800 000 0001")
	alpha := w.tenant(t, "Mama Put Kitchen", "owner@mamaput.test")
	verifyPhone(t, w.world, alpha, "phone", "business")
	alpha.must(200, "PUT", "/v1/whatsapp/number", map[string]any{"phone_number_id": pnA, "waba_id": "300000000000001", "access_token": tokA, "own_app": false})
	alpha.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	w.srv.Orders = &storefront.Orders{Pool: w.env.DB.App, Vault: w.env.Vault, PreviewDomain: shopDomain,
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}}
	w.srv.Orders.ChatNotify = w.srv.ChatNotify
	w.srv.OrderReadInline = true
	w.srv.OrderTransfers = func(context.Context, uuid.UUID) bool { return true }
	alpha.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "mama-put", "draft": map[string]any{"name": "Mama Put Kitchen"}})
	table := alpha.must(201, "POST", "/v1/storefront/catalogue/make", map[string]any{"kind": "products"})["table_id"].(string)
	alpha.must(201, "POST", "/v1/tables/"+table+"/rows", map[string]any{"row": map[string]any{"name": "Chapman", "price": 1500, "available": true}})
	alpha.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)
	w.srv.AI = &api.AISettings{Provider: &ai.Fake{Respond: func(ai.Request) (*ai.Response, error) {
		return &ai.Response{JSON: json.RawMessage(`{"orderable":false,"lines":[],"fulfilment":"","address":"","when":"","note":"","answers":[]}`)}, nil
	}}}
	const customer = "+2348031119001"
	w.sendTo(t, "/channels/whatsapp", pnA, waSecret, customer, whatsapptest.Text("I need 3 bottles of malt and 2 bottles of maltina, I'll pick it up"))
	var chat string
	for _, c := range alpha.must(200, "GET", "/v1/customer-chats", nil)["chats"].([]any) {
		if c := c.(map[string]any); c["phone"] == customer {
			chat = c["id"].(string)
		}
	}
	os := alpha.must(200, "GET", "/v1/customer-chats/"+chat+"/orders", nil)["orders"].([]any)
	if len(os) == 0 {
		t.Fatal("no order")
	}
	d := os[len(os)-1].(map[string]any)
	d = alpha.must(200, "PUT", "/v1/order-drafts/"+d["id"].(string), map[string]any{"version": d["version"], "op": "new_product", "line": 0, "name": "Malt", "price_kobo": 50000})
	// The second line's thing, named as the one just made: it goes on.
	d = alpha.must(200, "PUT", "/v1/order-drafts/"+d["id"].(string), map[string]any{"version": d["version"], "op": "new_product", "line": 1, "name": "malt", "price_kobo": 50000})
	ls := d["lines"].([]any)
	if a, b := ls[0].(map[string]any), ls[1].(map[string]any); a["item_id"] == nil || b["item_id"] != a["item_id"] {
		t.Fatalf("sent again: %s", toJSON(d))
	}
	// A price past the most is refused in plain words.
	r := alpha.must(400, "PUT", "/v1/order-drafts/"+d["id"].(string), map[string]any{"version": d["version"], "op": "price", "line": 0, "price_kobo": 2_000_000_000})
	if !strings.Contains(fmt.Sprint(r["error"]), "at most ₦10,000,000") {
		t.Errorf("past the most: %v", r)
	}
}
