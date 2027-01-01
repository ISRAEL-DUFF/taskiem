package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// meetWorld is a payNowWorld whose seller has an open shop and whose buyer,
// Rivers Foods, was never linked with it.
type meetWorld struct {
	*payNowWorld
	other *client // Ada's Kitchen, linked
}

func newMeetWorld(t *testing.T) *meetWorld {
	t.Helper()
	w := &meetWorld{payNowWorld: newPayNowWorld(t, true)}
	w.other = w.buyer
	w.bind(t, w.seller, "+2348010000997")
	sf := w.seller.must(200, "GET", "/v1/storefront", nil)
	if x, _ := sf["storefront"].(map[string]any); x != nil {
		sf = x
	}
	w.seller.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "dangote-stores", "draft": map[string]any{"name": "Dangote Stores"},
		"catalogue_table": sf["catalogue_table"], "catalogue_columns": sf["catalogue_columns"]})
	w.seller.must(200, "POST", "/v1/storefront/publish", nil)
	w.exec(`UPDATE storefronts SET status = 'published' WHERE tenant_id = $1`, w.sellerID) // looked at by us
	w.seller.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)
	w.srv.WaitBackground()
	drainLinked(t, w.world)
	w.buyer = w.tenant(t, "Rivers Foods", "r@bills.test")
	w.buyerID = tenantOf(t, w.buyer)
	w.buyerOwn = w.walletOn(w.buyer, "r@bills.test")
	w.sv.SetBalance(w.buyerOwn, 100_000_000)
	w.buyer.must(200, "PUT", "/v1/bills/pay/setup", map[string]any{})
	w.exec(`SELECT taskiem_wa_pin_set($1, $2)`, userID(t, w.buyer), pinHash(fpPin))
	w.buyer.must(200, "POST", "/v1/stock/setup", nil)
	w.item = w.buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Tissue", "quantity": 0, "unit": "pack"}, "Idempotency-Key", "t")["item"].(map[string]any)["id"].(string)
	w.link = ""
	return w
}

// open opens the seller's shop for the buyer, and puts it among the buyer's
// suppliers as the order's sheet does.
func (w *meetWorld) open() {
	w.t.Helper()
	first := w.link == ""
	shop := w.buyer.must(200, "POST", "/v1/explore/"+w.sellerID+"/shop", nil)
	w.link = shop["link"].(string)
	if first {
		w.buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Dangote Stores", "link_id": w.link})
	}
}

// supplier is the seller among the buyer's suppliers.
func (w *meetWorld) supplier() map[string]any {
	w.t.Helper()
	return w.buyer.must(200, "GET", "/v1/stock/suppliers", nil)["suppliers"].([]any)[0].(map[string]any)
}

func (w *meetWorld) links(c *client) []any {
	w.t.Helper()
	return c.must(200, "GET", "/v1/links", nil)["links"].([]any)
}

// linkWith is c's link with a business, nil when its list has none.
func (w *meetWorld) linkWith(c *client, business string) map[string]any {
	w.t.Helper()
	for _, x := range w.links(c) {
		if m := x.(map[string]any); m["business"] == business {
			return m
		}
	}
	return nil
}

func (w *meetWorld) chat(c *client) map[string]any {
	w.t.Helper()
	for _, x := range c.must(200, "GET", "/v1/link-chats", nil)["conversations"].([]any) {
		if m := x.(map[string]any); m["link"] == w.link {
			return m
		}
	}
	return nil
}

func (w *meetWorld) about(c *client) map[string]any {
	w.t.Helper()
	return c.must(200, "GET", "/v1/links/"+w.link+"/about", nil)
}

func (w *meetWorld) said(c *client) string {
	w.t.Helper()
	var out []string
	for _, x := range c.must(200, "GET", "/v1/link-chats/"+w.link+"/messages", nil)["messages"].([]any) {
		if b, _ := x.(map[string]any)["body"].(string); b != "" {
			out = append(out, b)
		}
	}
	return strings.Join(out, " | ")
}

// A business finds a shop, orders and pays without waiting for a yes
// (docs/spec/business-links.md §16.12): the shop's prices, paid once the
// order is accepted, the order opening a conversation on both sides; what
// needs a connection is refused until one asks and the other says yes.
func TestBuyWithoutConnecting(t *testing.T) {
	w := newMeetWorld(t)
	card := w.buyer.must(200, "GET", "/v1/explore/"+w.sellerID, nil)["card"].(map[string]any)
	w.check("the card", card["state"] == "none" && card["takes_orders"] == true, card)
	// Items kept for another of their lists are not the shop's.
	w.exec(`UPDATE storefront_catalogue SET table_name = 'x_' || table_name WHERE tenant_id = $1`, w.sellerID)
	card = w.buyer.must(200, "GET", "/v1/explore/"+w.sellerID, nil)["card"].(map[string]any)
	w.check("an empty shop's card", card["takes_orders"] == false, card)
	w.exec(`UPDATE storefront_catalogue SET table_name = substr(table_name, 3) WHERE tenant_id = $1`, w.sellerID)

	w.open()
	prices := w.buyer.must(200, "GET", "/v1/supplier-prices?link="+w.link, nil)
	items := prices["suppliers"].([]any)[0].(map[string]any)["items"].([]any)
	w.check("the shop's prices", prices["connected"] == false && prices["closed"] == nil && len(items) == 1 && items[0].(map[string]any)["price_kobo"] == float64(280000), prices)
	w.check("looking is nothing said", w.chat(w.seller) == nil && w.chat(w.buyer) == nil && len(w.links(w.buyer)) == 0 && len(w.links(w.seller)) == 1, w.links(w.seller))
	if code, _ := w.seller.do("GET", "/v1/links/"+w.link+"/about", nil); code != 404 {
		t.Errorf("who looked at the shop is not the seller's to read: %d", code)
	}

	if code, body := w.buyer.do("POST", "/v1/supplier-prices/"+w.link+"/order", map[string]any{"pay": "later",
		"lines": []any{map[string]any{"seller_item_id": w.stocked, "quantity": 20, "item_id": w.item}}}, "Idempotency-Key", uuid.NewString()); code != 400 || !strings.Contains(fmt.Sprint(body), "does not let you pay later") {
		t.Errorf("paying later: %d %v", code, body)
	}
	id, ref := w.order("")
	for side, c := range map[string]*client{"the buyer's": w.buyer, "the seller's": w.seller} {
		x := w.chat(c)
		w.check(side+" conversation", x != nil && x["state"] == "active" && x["connected"] == false && x["connect"] == nil, x)
		w.check(side+" connections", w.linkWith(c, w.sellerID) == nil && w.linkWith(c, w.buyerID) == nil, w.links(c))
	}
	o := w.sellers(ref)
	w.check("to be paid now", o["status"] == "received" && o["pay"] != nil && o["later"] == nil, o)
	w.check("at the shop's price before it is accepted", o["total_kobo"] == float64(5600000) && o["lines"].([]any)[0].(map[string]any)["price_kobo"] == float64(280000), o)
	w.check("a supplier not connected", w.supplier()["unconnected"] == true, w.supplier())
	f := w.about(w.seller)
	first, _ := f["first"].(map[string]any)
	block := f["block"].(map[string]any)
	w.check("what the seller is shown", f["name"] == "Rivers Foods" && f["since"] != nil && f["connected"] == false && f["orders"] == float64(1) &&
		first["reference"] == ref && first["bought"] == false && len(block["declined"].([]any)) == 1 && block["refund_kobo"] == float64(0), f)
	w.accept(ref)
	w.check("waits to be paid", w.buyers(id)["seller_status"] == "awaiting_payment", w.buyers(id))
	w.fromWallet(id)
	w.check("paid", w.sellers(ref)["status"] == "accepted" && payOf(w.sellers(ref))["paid_at"] != nil && w.bill(id)["status"] == "paid", w.sellers(ref))
	w.check("what blocking gives back", w.about(w.seller)["block"].(map[string]any)["refund_kobo"] == float64(5600000), w.about(w.seller))

	// What a connection has waits for one.
	line := []any{map[string]any{"seller_item_id": w.stocked, "quantity": 20, "item_id": w.item, "price_kobo": 200000}}
	if code, body := w.buyer.do("POST", "/v1/supplier-prices/"+w.link+"/order", map[string]any{"lines": line, "offer": true}, "Idempotency-Key", uuid.NewString()); code != 409 || !strings.Contains(fmt.Sprint(body), "not connected") {
		t.Errorf("an offer: %d %s", code, body)
	}
	if code, body := w.seller.do("PUT", "/v1/links/"+w.link+"/trade", map[string]any{"pay_later": true, "no_limit": true}); code != 409 || !strings.Contains(fmt.Sprint(body), "not connected") {
		t.Errorf("paying later: %d %s", code, body)
	}
	if code, body := w.seller.do("PUT", "/v1/link-prices/"+w.link, map[string]any{"prices": map[string]any{w.stocked: 200000}}); code != 409 {
		t.Errorf("a price of their own: %d %s", code, body)
	}

	// Asked, orders carry on; the answer connects them.
	w.buyer.must(201, "POST", "/v1/links", map[string]any{"business": w.sellerID, "role": "supplier"})
	w.srv.WaitBackground()
	w.check("asked", w.chat(w.buyer)["connect"] == "requested" && w.chat(w.seller)["connect"] == "asked_us" && w.linkWith(w.buyer, w.sellerID)["state"] == "requested" &&
		w.linkWith(w.seller, w.buyerID)["state"] == "asked_us", w.chat(w.seller))
	w.check("the seller is told", w.count(`SELECT count(*) FROM notifications WHERE tenant_id = $1 AND title ILIKE '%Rivers Foods%link%'`, w.sellerID) >= 1, nil)
	w.seller.must(204, "POST", "/v1/links/"+w.link+"/decline", nil)
	w.check("not now is not told", w.chat(w.buyer)["connect"] == "requested" && w.chat(w.seller)["connect"] == nil && w.linkWith(w.seller, w.buyerID) == nil, w.chat(w.seller))
	_, second := w.order("")
	w.check("orders carry on", w.sellers(second)["status"] == "received", w.sellers(second))
	w.buyer.must(204, "POST", "/v1/links/"+w.link+"/cancel", nil)
	w.check("withdrawn", w.chat(w.buyer)["connect"] == nil, w.chat(w.buyer))
	w.seller.must(201, "POST", "/v1/links", map[string]any{"business": w.buyerID, "role": "customer"})
	w.srv.WaitBackground()
	w.check("the seller asks", w.chat(w.buyer)["connect"] == "asked_us" && w.chat(w.seller)["connect"] == "requested", w.chat(w.buyer))
	w.buyer.must(200, "POST", "/v1/links/"+w.link+"/accept", nil)
	drainLinked(t, w.world)
	for _, c := range []*client{w.buyer, w.seller} {
		w.check("connected", w.chat(c)["connected"] == true && w.chat(c)["connect"] == nil && strings.Contains(w.said(c), "You are connected with "), w.said(c))
	}
	w.check("a supplier connected", w.supplier()["unconnected"] == nil, w.supplier())
	w.check("linked as ever", w.linkWith(w.seller, w.buyerID)["state"] == "active" && w.linkWith(w.seller, w.buyerID)["role"] == "customer", w.links(w.seller))
	w.seller.must(200, "PUT", "/v1/links/"+w.link+"/trade", map[string]any{"pay_later": true, "no_limit": true})
	w.check("connected prices", w.buyer.must(200, "GET", "/v1/supplier-prices?link="+w.link, nil)["connected"] == true, nil)

	// The link ended, they may still buy as anyone does, at the shop's
	// prices and paying now, whatever they had.
	w.seller.must(200, "POST", "/v1/links/"+w.link+"/end", nil)
	was := w.link
	w.open()
	w.check("the same conversation", w.link == was && w.chat(w.seller)["connected"] == false, w.chat(w.seller))
	_, third := w.order("")
	w.check("paid now again", w.sellers(third)["pay"] != nil, w.sellers(third))
}

// A business that sells to one it is not connected with can block it: what
// it did not accept is declined, what was paid and not sent is cancelled
// and the money goes back in the same step, what is on its way carries on;
// the one blocked is not told, and sees a shop that takes no orders.
func TestBlockABusinessThatBuys(t *testing.T) {
	w := newMeetWorld(t)
	w.open()
	sentID, sentRef := w.paidAndSent()
	paidID, paidRef := w.order("")
	w.accept(paidRef)
	w.fromWallet(paidID)
	toPayID, toPayRef := w.order("")
	w.accept(toPayRef)
	newID, newRef := w.order("")
	had, shelf := w.sv.Balance(w.buyerOwn), w.shelf()
	b := w.about(w.seller)["block"].(map[string]any)
	w.check("what it would do", len(b["declined"].([]any)) == 1 && len(b["cancelled"].([]any)) == 2 && b["refund_kobo"] == float64(5600000), b)

	w.seller.must(200, "POST", "/v1/links/"+w.link+"/block", nil)
	w.srv.WaitBackground()
	w.check("declined at once", w.sellers(newRef)["status"] == "declined" && w.buyers(newID)["seller_status"] == "declined", w.buyers(newID))
	w.check("one to be paid cancelled", w.sellers(toPayRef)["status"] == "cancelled" && w.buyers(toPayID)["seller_status"] == "cancelled" && w.buyers(toPayID)["status"] == "cancelled", w.buyers(toPayID))
	w.check("nothing to pay", w.count(`SELECT count(*) FROM bills WHERE purchase_id = $1 AND voided`, toPayID) == 1, nil)
	w.check("the paid one cancelled", w.sellers(paidRef)["status"] == "cancelled" && w.buyers(paidID)["seller_status"] == "cancelled", w.buyers(paidID))
	drainLinked(t, w.world)
	w.check("the money is back", w.sv.Balance(w.buyerOwn) == had+5600000 && refundOf(w.buyers(paidID))["status"] == "sent", w.buyers(paidID))
	w.check("stock is back", w.shelf() == shelf+40, w.shelf())
	w.check("settled", w.count(`SELECT count(*) FROM link_orders_due WHERE kind = 'blocked'`) == 0, nil)

	// What is on its way arrives, and is received, on both sides.
	w.deliver(sentRef, 20)
	w.check("arrived", w.buyers(sentID)["seller_status"] == "delivered", w.buyers(sentID))
	w.buyer.must(200, "POST", "/v1/stock/purchases/"+sentID+"/all-came", nil)
	w.check("received", w.sellers(sentRef)["receipt_at"] != nil, w.sellers(sentRef))

	// Not told; and no more orders or messages.
	w.check("not told", w.count(`SELECT count(*) FROM notifications WHERE tenant_id = $1 AND (title || ' ' || body) ILIKE '%block%'`, w.buyerID) == 0 &&
		!strings.Contains(strings.ToLower(w.said(w.buyer)), "block") && w.chat(w.buyer)["state"] == "ended", w.said(w.buyer))
	card := w.buyer.must(200, "GET", "/v1/explore/"+w.sellerID, nil)["card"].(map[string]any)
	w.check("a shop taking no orders", card["takes_orders"] == false && card["state"] != "blocked", card)
	w.check("its page", w.buyer.must(200, "GET", "/v1/supplier-prices?link="+w.link, nil)["closed"] == true, nil)
	for _, x := range []struct {
		path string
		in   any
	}{
		{"/v1/explore/" + w.sellerID + "/shop", nil},
		{"/v1/supplier-prices/" + w.link + "/order", map[string]any{"lines": []any{map[string]any{"seller_item_id": w.stocked, "quantity": 20, "item_id": w.item}}}},
	} {
		if code, body := w.buyer.do("POST", x.path, x.in, "Idempotency-Key", uuid.NewString()); code != 409 || !strings.Contains(fmt.Sprint(body), "not taking orders right now") {
			t.Errorf("%s: %d %s", x.path, code, body)
		}
	}
	if code, _ := w.buyer.do("POST", "/v1/link-chats/"+w.link+"/messages", map[string]any{"text": "Hello"}); code == 200 || code == 201 {
		t.Error("a message went to a business that blocked us")
	}
	// Asking to connect reads as waiting, and reaches no one.
	n := w.count(`SELECT count(*) FROM notifications WHERE tenant_id = $1`, w.sellerID)
	w.buyer.must(201, "POST", "/v1/links", map[string]any{"business": w.sellerID, "role": "supplier"})
	w.srv.WaitBackground()
	w.check("asked as ever", w.linkWith(w.buyer, w.sellerID)["state"] == "requested" && w.linkWith(w.seller, w.buyerID)["state"] == "blocked" &&
		w.count(`SELECT count(*) FROM notifications WHERE tenant_id = $1`, w.sellerID) == n, w.links(w.buyer))

	// Unblocked, they may buy again.
	w.seller.must(204, "POST", "/v1/links/"+w.link+"/unblock", nil)
	w.open()
	_, ref := w.order("")
	w.check("buying again", w.sellers(ref)["status"] == "received", w.sellers(ref))
}

// Block pressed in chat on the ask of a business that already buys from us
// says what it ends and asks once more; only the second Block does it.
func TestBlockInChatSaysWhatItEnds(t *testing.T) {
	w := newMeetWorld(t)
	w.open()
	paidID, paidRef := w.order("")
	w.accept(paidRef)
	w.fromWallet(paidID)
	_, newRef := w.order("")
	const on = "+2348010000997"
	w.say(t, on, "links")
	w.buyer.must(201, "POST", "/v1/links", map[string]any{"business": w.sellerID, "role": "supplier"})
	w.srv.WaitBackground()
	block := func(ms []whatsapptest.Sent) string {
		for _, m := range ms {
			for _, b := range m.Buttons {
				if b.Title == "Block" {
					return b.ID
				}
			}
		}
		t.Fatalf("no Block: %+v", ms)
		return ""
	}
	first := block(w.send(t, on, whatsapptest.Text("links")))
	asked := w.press(t, on, first)
	text := asked[len(asked)-1].Text
	w.check("what it ends", strings.Contains(text, "ends the orders open between you") && strings.Contains(text, newRef) && strings.Contains(text, paidRef) &&
		strings.Contains(text, "₦56,000 they paid goes back to them") && strings.Contains(text, "Nothing is blocked yet") && len(asked[len(asked)-1].Buttons) == 1, asked)
	w.check("nothing done yet", w.sellers(newRef)["status"] == "received" && w.linkWith(w.seller, w.buyerID)["state"] != "blocked", w.sellers(newRef))
	w.press(t, on, block(asked))
	w.srv.WaitBackground()
	drainLinked(t, w.world)
	w.check("blocked", w.linkWith(w.seller, w.buyerID)["state"] == "blocked" && w.sellers(newRef)["status"] == "declined" && w.sellers(paidRef)["status"] == "cancelled", w.sellers(paidRef))
	w.check("the money is back", refundOf(w.buyers(paidID))["status"] == "sent", w.buyers(paidID))
}

// An order still on its way to the seller as its shop closes, or as the
// buyer is blocked, comes back declined, in the same words.
func TestShopClosesBeforeTheOrder(t *testing.T) {
	w := newMeetWorld(t)
	w.open()
	send := func() (id string) {
		t.Helper()
		in := map[string]any{"lines": []any{map[string]any{"seller_item_id": w.stocked, "quantity": 20, "item_id": w.item}}}
		id = w.buyer.must(201, "POST", "/v1/supplier-prices/"+w.link+"/order", in, "Idempotency-Key", uuid.NewString())["purchase"].(map[string]any)["id"].(string)
		return id
	}
	id := send()
	w.buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/send", nil)
	w.exec(`UPDATE storefronts SET orders_paused = 'manual' WHERE tenant_id = $1`, w.sellerID)
	drainLinked(t, w.world)
	x := w.buyers(id)
	w.check("came back", x["status"] == "cancelled" && x["seller_status"] == "declined" && x["seller_note"] == "They are not taking orders right now.", x)
	w.check("the seller has nothing", w.count(`SELECT count(*) FROM link_orders WHERE tenant_id = $1`, w.sellerID) == 0, nil)
	card := w.buyer.must(200, "GET", "/v1/explore/"+w.sellerID, nil)["card"].(map[string]any)
	w.check("closed", card["takes_orders"] == false, card)
	w.exec(`UPDATE storefronts SET orders_paused = NULL WHERE tenant_id = $1`, w.sellerID)

	// Drafted, and closed before it is sent: refused, and still a draft.
	id = send()
	w.exec(`UPDATE storefronts SET orders_paused = 'manual' WHERE tenant_id = $1`, w.sellerID)
	if code, body := w.buyer.do("POST", "/v1/stock/purchases/"+id+"/send", nil); code != 409 || !strings.Contains(fmt.Sprint(body), "not taking orders right now") {
		t.Errorf("sent to a closed shop: %d %s", code, body)
	}
	w.exec(`UPDATE storefronts SET orders_paused = NULL WHERE tenant_id = $1`, w.sellerID)

	// A price changed since is what the next order pays.
	w.seller.must(200, "PATCH", "/v1/stock/items/"+w.stocked, map[string]any{"price_kobo": 300000})
	w.srv.WaitBackground()
	p := w.buyer.must(200, "GET", "/v1/supplier-prices?link="+w.link, nil)["suppliers"].([]any)[0].(map[string]any)["items"].([]any)[0].(map[string]any)
	w.check("the new price", p["price_kobo"] == float64(300000), p)
	// Not opened for days, the copy is written again as it is read.
	w.exec(`UPDATE business_links SET opened_at = now() - interval '4 days' WHERE id = $1`, w.link)
	w.seller.must(200, "PATCH", "/v1/stock/items/"+w.stocked, map[string]any{"price_kobo": 310000})
	drainLinked(t, w.world)
	w.check("left as it was", w.count(`SELECT price_kobo FROM supplier_prices WHERE link_id = $1`, w.link) == 300000, nil)
	p = w.buyer.must(200, "GET", "/v1/supplier-prices?link="+w.link, nil)["suppliers"].([]any)[0].(map[string]any)["items"].([]any)[0].(map[string]any)
	w.check("fresh once opened", p["price_kobo"] == float64(310000), p)
}

// Opened for the first time by two at once, the second waits for the first
// and gets the same shop.
func TestShopOpenedAtOnce(t *testing.T) {
	w := newMeetWorld(t)
	seller := uuid.MustParse(w.sellerID)
	open := func(ctx context.Context, tx pgx.Tx) (link uuid.UUID, err error) {
		err = tx.QueryRow(ctx, `SELECT link FROM taskiem_link_shop($1, 'user', 'ada')`, seller).Scan(&link)
		return link, err
	}
	type got struct {
		link uuid.UUID
		err  error
	}
	second := make(chan got, 1)
	var first uuid.UUID
	w.as(w.buyerID, func(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
		var err error
		if first, err = open(ctx, tx); err != nil {
			return err
		}
		go func() {
			var x got
			x.err = db.InTenantTx(ctx, w.srv.Store.Pool, []uuid.UUID{id}, func(tx pgx.Tx) (err error) {
				x.link, err = open(ctx, tx)
				return err
			})
			second <- x
		}()
		select {
		case x := <-second:
			t.Errorf("did not wait for the first: %+v", x)
			second <- x
		case <-time.After(300 * time.Millisecond):
		}
		return nil
	})
	if x := <-second; x.err != nil || x.link != first {
		t.Errorf("the second to open it: %+v, want %s", x, first)
	}
	// The same, asked by the page.
	w.open()
	w.check("the same shop", w.link == first.String(), w.link)
}

// With Money off its bill would never come, so nothing is sent that nobody
// could pay; it is still a draft, and goes once Money is on.
func TestShopOrderNeedsMoney(t *testing.T) {
	w := newMeetWorld(t)
	w.open()
	w.buyer.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"money": false}, "confirm": true})
	in := map[string]any{"lines": []any{map[string]any{"seller_item_id": w.stocked, "quantity": 20, "item_id": w.item}}}
	id := w.buyer.must(201, "POST", "/v1/supplier-prices/"+w.link+"/order", in, "Idempotency-Key", uuid.NewString())["purchase"].(map[string]any)["id"].(string)
	code, body := w.buyer.do("POST", "/v1/stock/purchases/"+id+"/send", nil)
	if said := fmt.Sprint(body); code != 409 || !strings.Contains(said, "turn on Money first") || strings.Contains(said, "second_approval") {
		t.Errorf("sent with Money off: %d %s", code, body)
	}
	w.check("still a draft", w.buyers(id)["status"] == "drafted", w.buyers(id))
	w.buyer.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"money": true}})
	w.buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/send", nil)
	w.check("to be paid now", w.how(id) == "now", w.buyers(id))
}
