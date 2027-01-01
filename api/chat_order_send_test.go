package api_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/whatsapp"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// An order to another business in chat (docs/spec/business-links.md
// §16.13): typed on WhatsApp or in the Taskiem chat, it is paid by the same
// rule as anywhere else, and who may say how is asked.

const orderedOn = "+2348010000733"

// treat remembers what the business does with Tissue, so an order in chat
// goes straight to its question.
func (w *payNowWorld) treat() {
	w.t.Helper()
	w.bind(w.t, w.buyer, orderedOn)
	if r := w.say(w.t, orderedOn, "links"); r == "" {
		w.t.Fatal("no answer")
	}
	r := w.say(w.t, orderedOn, "order 1 pack of tissue from dangote")
	if strings.Contains(r, "how should we treat it?") {
		w.say(w.t, orderedOn, "add to stock, tissue, stock bought")
	}
	w.say(w.t, orderedOn, "no")
}

func (w *payNowWorld) lastOrder() map[string]any {
	w.t.Helper()
	drainLinked(w.t, w.world)
	return w.buyer.must(200, "GET", "/v1/stock/purchases", nil)["purchases"].([]any)[0].(map[string]any)
}

func buttonsOf(m whatsapptest.Sent) string {
	var out []string
	for _, b := range m.Buttons {
		out = append(out, b.Title)
	}
	return strings.Join(out, ", ")
}

func buttonOf(t *testing.T, m whatsapptest.Sent, title string) string {
	t.Helper()
	for _, b := range m.Buttons {
		if b.Title == title {
			return b.ID
		}
	}
	t.Fatalf("no button %q under %q: %v", title, m.Text, m.Buttons)
	return ""
}

func (w *payNowWorld) ask(text string) whatsapptest.Sent {
	w.t.Helper()
	got := w.send(w.t, orderedOn, whatsapptest.Text(text))
	if len(got) == 0 {
		w.t.Fatalf("no answer to %q", text)
	}
	return got[len(got)-1]
}

func TestChatOrderPaidHow(t *testing.T) {
	w := newPayNowWorld(t, true)
	w.treat()

	// Not let pay later: said, and sent by its button.
	m := w.ask("order 20 packs of tissue from dangote")
	w.check("paid once accepted", strings.Contains(m.Text, "from *Dangote Stores*: 20 packs Tissue, ₦56,000.\n\nYou pay once they accept. Send it to them?") && buttonsOf(m) == "Send order, Cancel", m)
	m = w.press(t, orderedOn, buttonOf(t, m, "Send order"))[0]
	x := w.lastOrder()
	w.check("sent", strings.Contains(m.Text, "Sent "+x["reference"].(string)+" to Dangote Stores. You are told when they accept.") && w.how(x["id"].(string)) == "now", m.Text)
	// "Pay later" typed all the same: why not, and asked again.
	w.ask("order 2 packs of tissue from dangote")
	m = w.ask("pay later")
	w.check("not later", strings.Contains(m.Text, "Dangote Stores does not let you pay later.") && buttonsOf(m) == "Send order, Cancel", m)
	w.check("yes still sends", strings.Contains(w.ask("yes").Text, "You are told when they accept."), nil)
	w.check("now", w.how(w.lastOrder()["id"].(string)) == "now", nil)

	// Let: asked which.
	w.give(200, map[string]any{"pay_later": true, "credit_limit_kobo": 62000000, "terms_days": 14})
	m = w.ask("order 20 packs of tissue from dangote")
	w.check("which way", strings.Contains(m.Text, "*Pay now*: once they accept.\n*Pay later*: in 14 days. You have ₦620,000 left to use.\n\nHow will you pay?") && buttonsOf(m) == "Pay now, Pay later, Cancel", m)
	old := buttonOf(t, m, "Pay now")
	r := w.ask("maybe")
	w.check("not understood", strings.Contains(r.Text, "Reply *pay now*, *pay later* or *cancel*.") && buttonsOf(r) == "Pay now, Pay later, Cancel", r)
	m = w.press(t, orderedOn, buttonOf(t, m, "Pay later"))[0]
	x = w.lastOrder()
	w.check("sent, later", strings.Contains(m.Text, "Sent "+x["reference"].(string)+" to Dangote Stores, to pay in 14 days. You are told when they accept.") && w.how(x["id"].(string)) == "later", m.Text)
	w.check("pressed again, nothing", strings.Contains(w.press(t, orderedOn, old)[0].Text, "already") || w.lastOrder()["id"] == x["id"], nil)
	for words, how := range map[string]string{"pay now": "now", "yes": "later", "send it": "later"} {
		w.ask("order 1 pack of tissue from dangote")
		r := w.ask(words)
		x := w.lastOrder()
		w.check(words, strings.Contains(r.Text, "Sent "+x["reference"].(string)) && w.how(x["id"].(string)) == how, r.Text)
	}
	// Over what is left: said, and still the buyer's to choose.
	r = whatsapptest.Sent{Text: taskiemSays(t, w.buyer, "order 230 packs of tissue from dangote")}
	w.check("over the limit", strings.Contains(r.Text, "How will you pay?") && !strings.Contains(r.Text, "in 14 days. You have"), r.Text)
	taskiemSays(t, w.buyer, "yes")
	w.check("yes is now, over the limit", w.lastOrder()["status"] == "sent" && w.how(w.lastOrder()["id"].(string)) == "now", w.lastOrder())
}

// The same order in the Taskiem chat, drawn as a slip: answered on it, the
// slip says what became of the order and nothing more is said.
func TestChatOrderSlip(t *testing.T) {
	w := newPayNowWorld(t, true)
	w.treat()
	w.give(200, map[string]any{"pay_later": true, "credit_limit_kobo": 62000000, "terms_days": 14})
	say := func(body map[string]any) []any {
		t.Helper()
		out := w.buyer.must(200, "POST", "/v1/taskiem-chat", body)["messages"].([]any)
		w.srv.WaitBackground()
		return out
	}
	slip := func(m any) (p, o map[string]any) {
		t.Helper()
		p, _ = m.(map[string]any)["purchase"].(map[string]any)
		if p == nil {
			t.Fatalf("no slip: %v", m)
		}
		if l, _ := p["orders"].([]any); len(l) > 0 {
			o = l[0].(map[string]any)
		}
		return p, o
	}
	history := func() []any {
		t.Helper()
		return w.buyer.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any)
	}
	out := say(map[string]any{"text": "order 20 packs of tissue from dangote"})
	p, o := slip(out[len(out)-1])
	order := o["order"].(map[string]any)
	w.check("the slip", p["kind"] == "confirm" && strings.HasPrefix(p["answer"].(string), "yes:") && o["state"] == "drafted" && o["connected"] == true &&
		order["total_kobo"] == float64(5600000) && waysOf(order)["later"] != nil && o["may_pay"] == true, p)
	on := out[len(out)-1].(map[string]any)["id"]
	had := len(history())
	out = say(map[string]any{"text": "Pay later", "reply": p["answer"].(string) + ":later", "on": on})
	p, o = slip(out[0])
	w.check("answered on it", len(out) == 1 && out[0].(map[string]any)["id"] == on && p["answer"] == nil && o["state"] == "sent" && w.how(order["id"].(string)) == "later", out)
	w.check("nothing more said", len(history()) == had, history())
	// Answered again, on a phone left open: nothing is done twice.
	out = say(map[string]any{"text": "Pay now", "reply": "yes:" + strings.Repeat("0", 8), "on": on})
	_, o = slip(out[0])
	w.check("again", len(out) == 2 && o["state"] == "sent", out)

	// Cancelled on it.
	out = say(map[string]any{"text": "order 2 packs of tissue from dangote"})
	on = out[len(out)-1].(map[string]any)["id"]
	out = say(map[string]any{"text": "Cancel", "reply": "cancel", "on": on})
	p, o = slip(out[0])
	w.check("left", len(out) == 1 && p["answer"] == nil && o["state"] == "drafted", out)
	w.check("left, nothing more said", history()[len(history())-1].(map[string]any)["id"] == on, history())
	// Cancelled in words, on no slip: what became of it is said.
	say(map[string]any{"text": "order 2 packs of tissue from dangote"})
	out = say(map[string]any{"text": "cancel"})
	said, _ := out[len(out)-1].(map[string]any)["text"].(string)
	w.check("left, in words", strings.Contains(said, "stays a draft in Orders to suppliers"), out)
	if code, _ := w.buyer.do("POST", "/v1/taskiem-chat", map[string]any{"text": "x", "on": on}); code != 400 {
		t.Errorf("on with no reply: %d", code)
	}

	// Another's slip is not theirs to read.
	other := addMember(t, w.world, w.buyer, "other", "operator")
	res := other.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "Cancel", "reply": "cancel", "on": on})["messages"].([]any)
	for _, m := range res {
		if m.(map[string]any)["id"] == on {
			t.Errorf("another person's message: %v", m)
		}
	}
}

// Two orders by one answer: how is asked for the one that can be paid
// later, and each is paid as the slip says.
func TestChatOrdersPaidEachTheirWay(t *testing.T) {
	w := newMeetWorld(t)
	w.buyer, w.buyerID = w.other, tenantOf(t, w.other)
	w.link = w.buyer.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	w.treat()
	w.give(200, map[string]any{"pay_later": true, "no_limit": true, "terms_days": 14})
	cherry := w.tenant(t, "Cherry Blocks", "c@pays.test")
	cherry.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": true})
	w.buyer.must(201, "POST", "/v1/links", map[string]any{"business": tenantOf(t, cherry), "role": "supplier"})
	link := cherry.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	cherry.must(200, "POST", "/v1/links/"+link+"/accept", nil)
	cherry.must(200, "POST", "/v1/stock/setup", nil)
	item := cherry.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Tissue", "quantity": 500, "unit": "pack", "price_kobo": 300000},
		"Idempotency-Key", "c")["item"].(map[string]any)["id"].(string)
	list := cherry.must(201, "POST", "/v1/price-lists", map[string]any{"name": "Trade"})["list"].(map[string]any)["id"].(string)
	cherry.must(200, "PUT", "/v1/price-lists/"+list+"/items", map[string]any{"items": []any{map[string]any{"item_id": item, "price_kobo": 300000}}})
	cherry.must(200, "PUT", "/v1/price-lists/"+list+"/links", map[string]any{"links": []string{link}})
	theirs := w.linkWith(w.buyer, tenantOf(t, cherry))["id"].(string)
	w.buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Cherry Blocks", "link_id": theirs})
	w.srv.WaitBackground()
	drainLinked(t, w.world)

	const both = "Buy 2 packs of tissue from @Dangote Stores and 3 packs of tissue from @Cherry Blocks"
	m := w.ask(both)
	if strings.Contains(m.Text, "how should we treat it?") {
		m = w.ask("add to stock, tissue, stock bought")
	}
	w.check("asked", strings.Contains(m.Text, "2 orders, one for each business:") && strings.Contains(m.Text, "You can pay Dangote Stores later: 14 days") &&
		strings.Contains(m.Text, "Cherry Blocks is paid once they accept.") && strings.Contains(m.Text, "How will you pay Dangote Stores?") && buttonsOf(m) == "Pay now, Pay later, Cancel", m)
	hows := func() map[string]string {
		t.Helper()
		drainLinked(t, w.world)
		out := map[string]string{}
		for _, x := range w.buyer.must(200, "GET", "/v1/stock/purchases", nil)["purchases"].([]any)[:2] {
			p := x.(map[string]any)
			out[p["supplier"].(string)] = p["status"].(string) + " " + w.how(p["id"].(string))
		}
		return out
	}
	r := w.ask("pay later")
	h := hows()
	w.check("each its way", strings.Contains(r.Text, "to pay in 14 days") && h["Dangote Stores"] == "sent later" && h["Cherry Blocks"] == "sent now", []any{r.Text, h})

	out := w.buyer.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": both})["messages"].([]any)
	last := out[len(out)-1].(map[string]any)
	p := last["purchase"].(map[string]any)
	how := map[string]string{}
	var each []string
	for _, x := range p["orders"].([]any) {
		o := x.(map[string]any)["order"].(map[string]any)
		each = append(each, "now")
		how[o["supplier"].(string)] = "sent now"
	}
	out = w.buyer.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "Send both", "reply": p["answer"].(string) + ":" + strings.Join(each, ","), "on": last["id"]})["messages"].([]any)
	w.check("one answer for each", len(out) == 1 && fmt.Sprint(hows()) == fmt.Sprint(how), []any{out, hows()})
}

// A business not connected with is found by its name, and ordered from at
// its shop's prices; of two of one name, which is asked.
func TestChatOrderFromAShop(t *testing.T) {
	w := newMeetWorld(t)
	w.bind(t, w.buyer, orderedOn)
	w.say(t, orderedOn, "links")

	m := w.ask("order 5 packs of tissue from nobody known")
	w.check("no one", strings.Contains(strings.ToLower(m.Text), "nobody known"), m.Text)
	m = w.ask("order 5 packs of tissue from dangote stores")
	if strings.Contains(m.Text, "how should we treat it?") {
		m = w.ask("add to stock, tissue, stock bought")
	}
	w.check("at its shop's prices", strings.Contains(m.Text, "from *Dangote Stores*") && strings.Contains(m.Text, "₦14,000.") &&
		strings.Contains(m.Text, "You are not connected yet, so it is at shop prices, paid once they accept. They see your business's name and this order. Send it to them?") && buttonsOf(m) == "Send order, Cancel", m)
	m = w.ask("yes")
	x := w.lastOrder()
	w.check("sent", strings.Contains(m.Text, "Sent "+x["reference"].(string)+" to Dangote Stores.") && w.how(x["id"].(string)) == "now" && x["seller_status"] == "received", []any{m.Text, x})
	w.check("no connection", w.linkWith(w.buyer, w.sellerID) == nil, nil)
	// By now a supplier of theirs, still at the shop's prices.
	m = w.ask("order 2 packs of tissue from dangote stores")
	w.check("again", strings.Contains(m.Text, "You are not connected yet") && strings.Contains(m.Text, "₦5,600."), m.Text)
	w.ask("no")
	m = w.ask("buy 2 packs of tissue from @Dangote Stores")
	w.check("mentioned", strings.Contains(m.Text, "You are not connected yet") && strings.Contains(m.Text, "₦5,600."), m.Text)
	w.ask("no")

	// A second shop of the name.
	w.link = ""
	fresh := w.tenant(t, "Bala Foods", "b@pays.test")
	w.buyer, w.buyerID = fresh, tenantOf(t, fresh)
	const on = "+2348010000744"
	w.bind(t, fresh, on)
	fresh.must(200, "POST", "/v1/stock/setup", nil)
	fresh.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Tissue", "quantity": 1, "unit": "pack"}, "Idempotency-Key", "fresh")
	w.say(t, on, "links")
	twin := w.tenant(t, "Dangote Stores", "twin@pays.test")
	w.bind(t, twin, "+2348010000755")
	twin.must(200, "POST", "/v1/stock/setup", nil)
	twin.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Tissue", "quantity": 100, "unit": "pack", "price_kobo": 310000}, "Idempotency-Key", "twin")
	sf := twin.must(200, "GET", "/v1/storefront", nil)
	if x, _ := sf["storefront"].(map[string]any); x != nil {
		sf = x
	}
	twin.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "dangote-two", "draft": map[string]any{"name": "Dangote Stores"},
		"catalogue_table": sf["catalogue_table"], "catalogue_columns": sf["catalogue_columns"]})
	twin.must(200, "POST", "/v1/storefront/publish", nil)
	w.exec(`UPDATE storefronts SET status = 'published' WHERE tenant_id = $1`, tenantOf(t, twin))
	twin.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)
	w.srv.WaitBackground()
	got := w.send(t, on, whatsapptest.Text("order 5 packs of tissue from dangote stores"))
	m = got[len(got)-1]
	w.check("which", strings.Contains(m.Text, "Which Dangote Stores?") && len(m.List) == 2, m)
	var id string
	for _, r := range m.List {
		if r.ID == "shop:"+tenantOf(t, twin) {
			id = r.ID
		}
	}
	got = w.press(t, on, id)
	m = got[len(got)-1]
	if strings.Contains(m.Text, "how should we treat it?") {
		got = w.send(t, on, whatsapptest.Text("add to stock, tissue, stock bought"))
		m = got[len(got)-1]
	}
	w.check("the one picked", strings.Contains(m.Text, "₦15,500."), m)
	w.say(t, on, "no")
	// In the Taskiem chat, a slip with where each is.
	out := fresh.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "order 5 packs of tissue from dangote stores"})["messages"].([]any)
	last := out[len(out)-1].(map[string]any)
	p, _ := last["purchase"].(map[string]any)
	w.check("the web's which", p != nil && p["kind"] == "which" && len(p["shops"].([]any)) == 2, last)
	out = fresh.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "Dangote Stores", "reply": id, "on": last["id"]})["messages"].([]any)
	w.check("asked for it", len(out) >= 2 && out[0].(map[string]any)["id"] == last["id"], out)
}

// A buyer that keeps no stock is asked how to treat what it orders as
// another is; what it buys to sell starts its stock.
func TestChatOrderNoStockKept(t *testing.T) {
	w := newMeetWorld(t)
	bare := w.tenant(t, "Kano Snacks", "k@pays.test")
	w.buyer, w.buyerID = bare, tenantOf(t, bare)
	const bareOn = "+2348010000766"
	w.bind(t, bare, bareOn)
	w.say(t, bareOn, "links")
	got := w.send(t, bareOn, whatsapptest.Text("order 5 packs of tissue from dangote stores"))
	m := got[len(got)-1]
	w.check("no stock kept, asked how to treat it", strings.Contains(m.Text, "how should we treat it?"), m)
	got = w.send(t, bareOn, whatsapptest.Text("add to stock, tissue, stock bought"))
	m = got[len(got)-1]
	w.check("no stock kept, a new one", strings.Contains(m.Text, "None of your stock items is called *tissue*.") && buttonsOf(m) == "A new one", m)
	got = w.press(t, bareOn, "pt:item:new")
	m = got[len(got)-1]
	w.check("no stock kept, do you sell it", strings.Contains(m.Text, "will be a new stock item. Do you sell it?"), m)
	got = w.send(t, bareOn, whatsapptest.Text("yes"))
	m = got[len(got)-1]
	if strings.Contains(m.Text, "Label for") {
		got = w.press(t, bareOn, "pt:label:none")
		m = got[len(got)-1]
	}
	w.check("no stock kept, ready to send", strings.Contains(m.Text, "₦14,000.") && buttonsOf(m) == "Send order, Cancel", m)
	st := bare.must(200, "GET", "/v1/stock", nil)
	w.check("its stock began", st["keeps_stock"] == true && len(st["items"].([]any)) == 1, st)
}

// An accepted order is paid in chat: an account number for it alone, or
// the wallet in Taskiem; one who may not pay hears who is asked.
func TestChatOrderToPay(t *testing.T) {
	w := newPayNowWorld(t, true)
	rails := &chatRails{}
	w.srv.PublicURL = "https://taskiem.test"
	w.srv.Invoices.Rails, w.srv.Invoices.Answered, w.srv.Invoices.MoneyLog = rails, w.srv.InvoiceAnswered, w.env.Store.MoneyLog
	w.treat()
	op := addMember(t, w.world, w.buyer, "op", "builder") // writes orders, never pays
	w.exec(`UPDATE users SET name = 'Musa Bello' WHERE id = $1`, userID(t, op))
	p := op.must(201, "POST", "/v1/supplier-prices/"+w.link+"/order", map[string]any{
		"lines": []any{map[string]any{"seller_item_id": w.stocked, "quantity": 20, "item_id": w.item}}}, "Idempotency-Key", uuid.NewString())["purchase"].(map[string]any)
	id := p["id"].(string)
	ref := w.buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	drainLinked(t, w.world)
	before := len(w.graph.Sent(orderedOn))
	w.accept(ref)
	got := w.graph.Sent(orderedOn)[before:]
	w.check("told", len(got) == 1 && strings.Contains(got[0].Text, "accepted your order "+ref) && strings.Contains(got[0].Text, "₦56,000") && buttonsOf(got[0]) == "Pay by transfer, Pay from wallet", got)
	toPay := func(c *client) []map[string]any {
		t.Helper()
		var out []map[string]any
		for _, x := range c.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
			m := x.(map[string]any)
			if s, _ := m["purchase"].(map[string]any); s != nil && s["kind"] == "pay" {
				out = append(out, s["orders"].([]any)[0].(map[string]any))
			}
		}
		return out
	}
	mine, theirs := toPay(w.buyer), toPay(op)
	w.check("the payer's slip", len(mine) == 1 && mine[0]["state"] == "to_pay" && mine[0]["may_pay"] == true && mine[0]["ordered_by"] == "Musa", mine)
	w.check("the orderer's slip", len(theirs) == 1 && theirs[0]["may_pay"] == false && len(theirs[0]["asked"].([]any)) > 0 && theirs[0]["ordered_by"] == nil, theirs)

	m := w.press(t, orderedOn, buttonOf(t, got[0], "Pay from wallet"))
	w.check("the wallet, in Taskiem", len(m) == 1 && strings.Contains(m[0].Text, "₦56,000 to *Dangote Stores*, from your wallet.") && m[0].Link != nil &&
		*m[0].Link == (whatsapp.LinkButton{Title: "Open Taskiem", URL: "https://taskiem.test/purchases/" + id + "?pay=wallet"}), m)
	at := len(w.graph.Sent(orderedOn))
	w.press(t, orderedOn, buttonOf(t, got[0], "Pay by transfer"))
	if err := w.srv.Invoices.Drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	w.srv.WaitBackground()
	all := w.graph.Sent(orderedOn)[at:]
	last := all[len(all)-1].Text
	w.check("the account", strings.Contains(last, "Send *₦56,000* to:") && strings.Contains(last, "It is for this order only."), all)

	w.fromWallet(id)
	w.check("paid", toPay(w.buyer)[0]["state"] == "paid" && toPay(op)[0]["state"] == "paid", toPay(w.buyer))
	m = w.press(t, orderedOn, buttonOf(t, got[0], "Pay by transfer"))
	w.check("nothing to pay", len(m) == 1 && strings.Contains(m[0].Text, ref) && !strings.Contains(m[0].Text, "Send *"), m)
}
