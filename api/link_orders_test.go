package api_test

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/riders"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
	"github.com/israel-duff/taskiem/templates"
)

// withLinkedOrders keeps invoices, and storefront orders that take linked
// businesses' orders: their stock lowered on accepting, and what is meant
// for their customer told to the buyer.
func withLinkedOrders(w *world) {
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	key, _ := storefront.InboxKey(bytes.Repeat([]byte{5}, 32))
	w.srv.Orders = &storefront.Orders{Pool: w.env.DB.App, Vault: w.env.Vault, InboxKey: key, PreviewDomain: shopDomain,
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)},
		Start:    w.env.Store.Start, Signal: w.env.Store.DeliverSignalOnce, Cancel: w.env.Store.CancelRun}
	if w.srv.Stock != nil {
		w.srv.Orders.Moves = w.srv.Stock
	}
	w.srv.Orders.TradeNotify = w.srv.TradeNotify
	// The catalogue's table as it is now, read when an order is accepted
	// with no person. The storefront's own price check before a run stays
	// off in this world (Orders.Live), as it was.
	w.srv.CatalogueNow = &storefront.XenibaseCatalogue{Pool: w.env.DB.App, Registry: w.env.Registry, Vault: w.env.Vault, Guard: w.env.Egress}
	w.srv.Orders.TradeGate, w.srv.Orders.TradePrepare = links.TradeGate, links.TradePrepare(w.env.DB.App, w.srv.TableNow)
	w.srv.Invoices.DueFor, w.srv.Invoices.Reminded = w.srv.InvoiceDueFor, w.srv.InvoiceReminded
}

// drainLinked does the linked-order work due (orders written, mirrors,
// invoices) until there is none, and waits for the telling.
func drainLinked(t *testing.T, w *world) {
	t.Helper()
	for range 20 {
		n, err := w.srv.LinkOrdersTick(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		w.srv.WaitBackground()
		if n == 0 {
			return
		}
	}
	t.Fatal("linked-order work never ran out")
}

// Linked orders (L2, docs/spec/business-links.md §7): a purchase order to a
// supplier that is a linked business goes through the link, not by chat,
// and arrives as an order in the seller's business; the seller's change,
// accepted by the buyer, the order readied, dispatched and delivered, flow
// back to the purchase order; All came raises the buyer's stock and, the
// invoice being raised on delivery, the seller's invoice becomes the
// buyer's bill. A cancel before acceptance cancels both sides; after, it
// is a request the seller keeps or grants. Invoiced at acceptance, a short
// delivery the seller agrees takes what did not come off the invoice. A
// delivery no one answers is received from the seller's count a day later.
func TestLinkedOrders(t *testing.T) {
	ctx := context.Background()
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	seller, buyer, sellerID, buyerID := linkedPair(t, w.waWorld)
	const sellerOn, buyerOn = "+2348010000361", "+2348010000362"
	w.bind(t, seller, sellerOn)
	w.bind(t, buyer, buyerOn)
	w.say(t, sellerOn, "links")
	w.say(t, buyerOn, "links")
	tick := func(int) { t.Helper(); drainLinked(t, w.world) }

	// The buyer's stock and its supplier, said to be the linked business.
	buyer.must(200, "POST", "/v1/stock/setup", nil)
	rice := buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 3, "unit": "bag", "cost_kobo": 4000000, "reorder_level": 5,
		"target_level": 20}, "Idempotency-Key", "r")["item"].(map[string]any)["id"].(string)
	indomie := buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Indomie", "quantity": 4, "unit": "carton", "cost_kobo": 850000},
		"Idempotency-Key", "i")["item"].(map[string]any)["id"].(string)
	sup := buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Dangote", "phone": "0803 123 4500"})["supplier"].(map[string]any)
	link := buyer.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	sellerLink := seller.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	buyer.must(400, "PUT", "/v1/stock/suppliers/"+sup["id"].(string)+"/link", map[string]any{"link_id": uuid.NewString()})
	if x := buyer.must(200, "PUT", "/v1/stock/suppliers/"+sup["id"].(string)+"/link", map[string]any{"link_id": link})["supplier"].(map[string]any); x["reached"] != "link" || x["link_id"] != link {
		t.Fatalf("linked supplier: %v", x)
	}
	tenant := uuid.MustParse(buyerID)
	sms := smsCount(t, w.world, tenant)
	draft := func(key string, lines ...map[string]any) string {
		t.Helper()
		return buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": sup["id"], "lines": lines}, "Idempotency-Key", key)["purchase"].(map[string]any)["id"].(string)
	}
	purchase := func(id string) map[string]any {
		t.Helper()
		return buyer.must(200, "GET", "/v1/stock/purchases/"+id, nil)["purchase"].(map[string]any)
	}
	orderOf := func(ref string) map[string]any {
		t.Helper()
		return seller.must(200, "GET", "/v1/trade-orders/"+ref, nil)["order"].(map[string]any)
	}

	// Sent: through the link, not by SMS or chat.
	po := draft("po-1", map[string]any{"item_id": rice, "quantity": 10}, map[string]any{"item_id": indomie, "quantity": 5})
	sent := buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)
	ref := sent["reference"].(string)
	if sent["status"] != "sent" || sent["link_id"] != link || smsCount(t, w.world, tenant) != sms {
		t.Fatalf("sent: %v", sent)
	}
	before := len(w.graph.Sent(sellerOn))
	tick(1)
	tick(0)
	o := orderOf(ref)
	if o["status"] != "received" || o["buyer_name"] != "Ada's Kitchen" || o["total_kobo"] != float64(44250000) || o["buyer"] != buyerID {
		t.Fatalf("the order: %v", o)
	}
	if told := w.lastTo(t, sellerOn, before); len(told) != 1 || !strings.Contains(told[0].Text, "*Ada's Kitchen* ordered 10 bags Rice, 5 cartons Indomie, ₦442,500") ||
		len(told[0].Buttons) != 2 || told[0].Buttons[0].ID != "lo:accept:"+orderOf(ref)["id"].(string) {
		t.Errorf("the seller told: %+v", told)
	}
	if p := purchase(po); p["seller_status"] != "received" {
		t.Errorf("the purchase: %v", p)
	}
	// The buyer sees no orders; the seller sees no purchase orders of the buyer's.
	if got := buyer.must(200, "GET", "/v1/trade-orders", nil)["orders"].([]any); len(got) != 0 {
		t.Errorf("the buyer's orders: %v", got)
	}
	seller.must(404, "GET", "/v1/stock/purchases/"+po, nil)

	// The seller's change, accepted by the buyer.
	seller.must(409, "POST", "/v1/trade-orders/"+ref+"/ready", nil)
	before = len(w.graph.Sent(buyerOn))
	change := map[string]any{"lines": []any{map[string]any{"item": "Rice", "quantity": 8, "price_kobo": 4200000}, map[string]any{"item": "Indomie", "quantity": 5, "price_kobo": 850000}},
		"note": "Only 8 bags left"}
	if o := seller.must(200, "POST", "/v1/trade-orders/"+o["id"].(string)+"/change", change)["order"].(map[string]any); o["status"] != "changed" {
		t.Fatalf("changed: %v", o)
	}
	seller.must(409, "POST", "/v1/trade-orders/"+ref+"/accept", nil)
	if p := purchase(po); p["seller_status"] != "changed" || len(p["change"].([]any)) != 2 || !strings.Contains(p["counter"].(string), "8 Rice at ₦42,000") {
		t.Errorf("the change mirrored: %v", p)
	}
	if told := w.lastTo(t, buyerOn, before); len(told) != 1 || !strings.Contains(told[0].Text, "*Dangote Stores* can supply order "+ref+" like this: 8 Rice at ₦42,000. Only 8 bags left") {
		t.Errorf("the buyer told: %+v", told)
	}
	// The change's card says what it would come to, not the order's old total.
	var changed map[string]any
	for _, x := range buyer.must(200, "GET", "/v1/link-chats/"+link+"/messages", nil)["messages"].([]any) {
		if c, _ := x.(map[string]any)["card"].(map[string]any); c != nil && c["event"] == "change" {
			changed = c
		}
	}
	// An order at the seller's prices is no deal: no history, nothing "was".
	if changed == nil || changed["amount_kobo"] != float64(37850000) || changed["deal"] != nil || changed["was_kobo"] != nil {
		t.Errorf("the change's card: %v", changed)
	}
	p := buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/accept-change", nil)["purchase"].(map[string]any)
	if p["status"] != "confirmed" || p["seller_status"] != "accepted" || p["total_kobo"] != float64(37850000) || p["change"] != nil {
		t.Fatalf("the change accepted: %v", p)
	}
	buyer.must(409, "POST", "/v1/stock/purchases/"+po+"/accept-change", nil)
	if o := orderOf(ref); o["status"] != "accepted" || o["total_kobo"] != float64(37850000) {
		t.Fatalf("accepted with the change: %v", o)
	}

	// Readied, dispatched and delivered; All came.
	buyer.must(409, "POST", "/v1/stock/purchases/"+po+"/all-came", nil)
	seller.must(200, "POST", "/v1/trade-orders/"+ref+"/ready", nil)
	seller.must(200, "POST", "/v1/trade-orders/"+ref+"/dispatched", map[string]any{"note": "Musa is bringing it"})
	w.srv.WaitBackground()
	before = len(w.graph.Sent(buyerOn))
	seller.must(200, "POST", "/v1/trade-orders/"+ref+"/delivered", nil)
	if told := w.lastTo(t, buyerOn, before); len(told) != 1 || !strings.Contains(told[0].Text, "*Dangote Stores* delivered your order "+ref+": 8 Rice, 5 Indomie") {
		t.Errorf("the buyer told of the delivery: %+v", told)
	}
	if p := purchase(po); p["seller_status"] != "delivered" || p["lines"].([]any)[0].(map[string]any)["delivered"] != float64(8) || p["seller_note"] != "Musa is bringing it" {
		t.Errorf("delivered: %v", p)
	}
	tick(0) // no invoice until the receipt settles; the day's wait is not up
	before = len(w.graph.Sent(sellerOn))
	if p := buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/all-came", nil)["purchase"].(map[string]any); p["status"] != "received" || p["received_kobo"] != float64(37850000) {
		t.Fatalf("all came: %v", p)
	}
	buyer.must(409, "POST", "/v1/stock/purchases/"+po+"/all-came", nil)
	if items := itemsByName(t, buyer.must(200, "GET", "/v1/stock", nil)); items["Rice"]["stock"] != float64(11) || items["Indomie"]["stock"] != float64(9) {
		t.Errorf("stock: %v", items)
	}
	if told := w.lastTo(t, sellerOn, before); len(told) != 1 || !strings.Contains(told[0].Text, "*Ada's Kitchen* says all of order "+ref+" came.") {
		t.Errorf("the seller told of the receipt: %+v", told)
	}
	tick(1) // the invoice, raised and sent
	o = orderOf(ref)
	if o["invoice_id"] == nil || o["receipt_at"] == nil {
		t.Fatalf("invoiced: %v", o)
	}
	inv := seller.must(200, "GET", "/v1/invoices/"+o["invoice_id"].(string), nil)["invoice"].(map[string]any)
	if inv["total_kobo"] != float64(37850000) || inv["sent_at"] == nil || inv["customer"].(map[string]any)["key"] != "link:"+buyerID {
		t.Fatalf("the invoice: %v", inv)
	}
	if n, err := w.srv.LinkMirrorTick(ctx); err != nil || n != 1 {
		t.Fatalf("mirrored %d: %v", n, err)
	}
	if bills := buyer.must(200, "GET", "/v1/bills", nil)["bills"].([]any); len(bills) != 1 || bills[0].(map[string]any)["amount_kobo"] != float64(37850000) {
		t.Fatalf("the bill: %v", bills)
	}

	// A cancel before acceptance cancels both sides.
	send := func(key string, lines ...map[string]any) (string, string) {
		t.Helper()
		id := draft(key, lines...)
		r := buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
		tick(1)
		return id, r
	}
	po2, ref2 := send("po-2", map[string]any{"item_id": rice, "quantity": 2})
	if out := buyer.must(200, "POST", "/v1/stock/purchases/"+po2+"/cancel", nil); out["cancel"] != "cancelled" || out["purchase"].(map[string]any)["status"] != "cancelled" {
		t.Fatalf("cancelled: %v", out)
	}
	if o := orderOf(ref2); o["status"] != "cancelled" {
		t.Errorf("the seller's: %v", o)
	}
	seller.must(409, "POST", "/v1/trade-orders/"+ref2+"/accept", nil)

	// After acceptance, a cancel is asked: kept, asked again, granted.
	po3, ref3 := send("po-3", map[string]any{"item_id": rice, "quantity": 2})
	seller.must(200, "POST", "/v1/trade-orders/"+ref3+"/accept", nil)
	if out := buyer.must(200, "POST", "/v1/stock/purchases/"+po3+"/cancel", nil); out["cancel"] != "asked" || out["purchase"].(map[string]any)["status"] != "confirmed" {
		t.Fatalf("asked: %v", out)
	}
	if o := orderOf(ref3); o["cancel_asked_at"] == nil || o["status"] != "accepted" {
		t.Errorf("asked, the seller's: %v", o)
	}
	seller.must(200, "POST", "/v1/trade-orders/"+ref3+"/keep", map[string]any{"note": "It is on the truck"})
	if p := purchase(po3); p["cancel_asked_at"] != nil || p["seller_note"] != "It is on the truck" {
		t.Errorf("kept: %v", p)
	}
	seller.must(409, "POST", "/v1/trade-orders/"+ref3+"/keep", nil)
	buyer.must(200, "POST", "/v1/stock/purchases/"+po3+"/cancel", nil)
	// The word that it was kept goes in the background: counted before the
	// cancel, not taken for the cancel's (CI failed on it once).
	w.srv.WaitBackground()
	before = len(w.graph.Sent(buyerOn))
	seller.must(200, "POST", "/v1/trade-orders/"+ref3+"/cancel", nil)
	if p := purchase(po3); p["status"] != "cancelled" || p["seller_status"] != "cancelled" {
		t.Errorf("granted: %v", p)
	}
	if told := w.lastTo(t, buyerOn, before); len(told) != 1 || !strings.Contains(told[0].Text, "*Dangote Stores* agreed to cancel your order "+ref3) {
		t.Errorf("the buyer told of the cancel: %+v", told)
	}

	// Declined, with a reason.
	po4, ref4 := send("po-4", map[string]any{"item_id": indomie, "quantity": 1})
	seller.must(200, "POST", "/v1/trade-orders/"+ref4+"/decline", map[string]any{"note": "We do not sell single cartons"})
	if p := purchase(po4); p["status"] != "cancelled" || p["seller_status"] != "declined" || p["seller_note"] != "We do not sell single cartons" {
		t.Errorf("declined: %v", p)
	}

	// Invoiced at acceptance; a short delivery, agreed.
	addMember(t, w.world, seller, "vic", "viewer").must(403, "PUT", "/v1/links/"+sellerLink+"/trade", map[string]any{"invoice_at": "accepted"})
	if got := seller.must(200, "PUT", "/v1/links/"+sellerLink+"/trade", map[string]any{"invoice_at": "accepted"}); got["invoice_at"] != "accepted" {
		t.Fatalf("invoice at: %v", got)
	}
	seller.must(400, "PUT", "/v1/links/"+sellerLink+"/trade", map[string]any{"invoice_at": "never"})
	po5, ref5 := send("po-5", map[string]any{"item_id": rice, "quantity": 10})
	seller.must(200, "POST", "/v1/trade-orders/"+ref5+"/accept", nil)
	tick(1) // the invoice, at acceptance
	o5 := orderOf(ref5)
	if o5["invoice_id"] == nil || o5["invoice_at"] != "accepted" {
		t.Fatalf("invoiced at acceptance: %v", o5)
	}
	seller.must(200, "POST", "/v1/trade-orders/"+ref5+"/delivered", map[string]any{"delivered": []int64{10}})
	buyer.must(400, "POST", "/v1/stock/purchases/"+po5+"/not-all-came", map[string]any{"counts": []int64{7, 1}})
	before = len(w.graph.Sent(sellerOn))
	buyer.must(200, "POST", "/v1/stock/purchases/"+po5+"/not-all-came", map[string]any{"counts": []int64{7}})
	if told := w.lastTo(t, sellerOn, before); len(told) != 1 || !strings.Contains(told[0].Text, "*Ada's Kitchen* says not all of order "+ref5+" came. They counted: 7 Rice.") {
		t.Errorf("the seller told of the short count: %+v", told)
	}
	if items := itemsByName(t, buyer.must(200, "GET", "/v1/stock", nil)); items["Rice"]["stock"] != float64(18) {
		t.Errorf("stock after a short delivery: %v", items["Rice"])
	}
	if o := orderOf(ref5); o["short"] == nil || o["short"].([]any)[0] != float64(7) {
		t.Errorf("short: %v", o)
	}
	seller.must(200, "POST", "/v1/trade-orders/"+ref5+"/agree", nil)
	seller.must(200, "POST", "/v1/trade-orders/"+ref5+"/agree", nil) // once
	inv5 := seller.must(200, "GET", "/v1/invoices/"+o5["invoice_id"].(string), nil)["invoice"].(map[string]any)
	if inv5["total_kobo"] != float64(29400000) { // 10 at the ₦42,000 the first receipt set, less the 3 that did not come
		t.Errorf("the invoice after the count agreed: %v", inv5["total_kobo"])
	}

	// No answer: received from the seller's count a day after.
	po6, ref6 := send("po-6", map[string]any{"item_id": indomie, "quantity": 4})
	seller.must(200, "POST", "/v1/trade-orders/"+ref6+"/accept", nil)
	tick(1) // its invoice (at acceptance)
	seller.must(200, "POST", "/v1/trade-orders/"+ref6+"/delivered", nil)
	tick(0)
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE link_orders_due SET due_at = now() WHERE kind = 'receipt' AND object_id = $1`, po6); err != nil {
		t.Fatal(err)
	}
	tick(1)
	if p := purchase(po6); p["status"] != "received" {
		t.Errorf("received by itself: %v", p)
	}
	if o := orderOf(ref6); o["receipt_at"] == nil {
		t.Errorf("the seller's: %v", o)
	}

	// By chat: Accept on the new order, All came on its delivery; a button
	// pressed again, or by someone who may not, answers so.
	before = len(w.graph.Sent(sellerOn))
	po7, ref7 := send("po-7", map[string]any{"item_id": rice, "quantity": 1})
	asked := w.lastTo(t, sellerOn, before)
	if len(asked) != 1 || len(asked[0].Buttons) != 2 {
		t.Fatalf("the order in chat: %+v", asked)
	}
	if r := w.press(t, sellerOn, asked[0].Buttons[0].ID); len(r) != 1 || !strings.Contains(r[0].Text, "Accepted "+ref7+". They are told.") {
		t.Fatalf("accepted by chat: %+v", r)
	}
	if r := w.press(t, sellerOn, asked[0].Buttons[1].ID); len(r) != 1 || !strings.Contains(r[0].Text, "That order has moved on") {
		t.Errorf("declined after accepting: %+v", r)
	}
	w.srv.WaitBackground() // the buyer is told of the acceptance first
	if r := w.press(t, buyerOn, asked[0].Buttons[0].ID); len(r) != 1 || !strings.Contains(r[0].Text, "That order has moved on") {
		t.Errorf("the buyer pressing the seller's button: %+v", r)
	}
	tick(1) // its invoice (at acceptance)
	before = len(w.graph.Sent(buyerOn))
	seller.must(200, "POST", "/v1/trade-orders/"+ref7+"/delivered", nil)
	came := w.lastTo(t, buyerOn, before)
	if len(came) != 1 || len(came[0].Buttons) != 1 || came[0].Buttons[0].ID != "lo:all_came:"+po7 {
		t.Fatalf("the delivery in chat: %+v", came)
	}
	if r := w.press(t, buyerOn, came[0].Buttons[0].ID); len(r) != 1 || !strings.Contains(r[0].Text, "Recorded: all of "+ref7+" came.") {
		t.Fatalf("all came by chat: %+v", r)
	}
	if p := purchase(po7); p["status"] != "received" {
		t.Errorf("received by chat: %v", p)
	}

	// Each step is audited in both businesses.
	var n int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(DISTINCT tenant_id) FROM audit_log WHERE action = 'link.order.mirror' AND tenant_id IN ($1, $2)`,
		sellerID, buyerID).Scan(&n); err != nil || n != 2 {
		t.Errorf("audited in %d businesses: %v", n, err)
	}
}

// The isolation harness (§14) for L2: an order sent, written into the
// seller's business, accepted, delivered and received, its invoice raised
// and mirrored as a bill, every statement logged with its transaction's
// scope. No transaction holds both businesses, and one names the other
// only through the link functions or, past the door, in the other's scope.
func TestLinkedOrderIsolation(t *testing.T) {
	ctx := context.Background()
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	seller, buyer, sellerID, buyerID := linkedPair(t, w.waWorld)
	log := &scopeLog{scope: map[*pgx.Conn]string{}}
	cfg := w.env.Store.Pool.Config()
	cfg.ConnConfig.Tracer = log
	traced, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(traced.Close)
	w.srv.Store = &runtime.Store{Pool: traced, Registry: w.env.Store.Registry, PII: w.env.Store.PII}

	buyer.must(200, "POST", "/v1/stock/setup", nil)
	rice := buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 3, "unit": "bag", "cost_kobo": 4000000},
		"Idempotency-Key", "r")["item"].(map[string]any)["id"].(string)
	sup := buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Dangote", "phone": "0803 123 4501"})["supplier"].(map[string]any)["id"].(string)
	link := buyer.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	buyer.must(200, "PUT", "/v1/stock/suppliers/"+sup+"/link", map[string]any{"link_id": link})
	log.take()

	po := buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": sup, "lines": []any{map[string]any{"item_id": rice, "quantity": 4}}},
		"Idempotency-Key", "po")["purchase"].(map[string]any)["id"].(string)
	ref := buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	for _, step := range []func(){
		func() { _, _ = w.srv.LinkOrdersTick(ctx) },
		func() { seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", nil) },
		func() { seller.must(200, "POST", "/v1/trade-orders/"+ref+"/delivered", nil) },
		func() { buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/all-came", nil) },
		func() { _, _ = w.srv.LinkOrdersTick(ctx) },
		func() { _, _ = w.srv.LinkMirrorTick(ctx) },
	} {
		step()
		w.srv.WaitBackground()
	}
	if bills := buyer.must(200, "GET", "/v1/bills", nil)["bills"].([]any); len(bills) != 1 {
		t.Fatalf("the bill: %v", bills)
	}
	ofEach := checkIsolation(t, log.take(), sellerID, buyerID)
	if ofEach[sellerID] == 0 || ofEach[buyerID] == 0 {
		t.Errorf("statements by business: %v", ofEach)
	}
}

// The rest of L2 (§7, §17): a new order's lines are matched to the
// seller's own items, by name to confirm, then by the match it confirmed,
// taking its prices; accepting lowers the seller's stock and gives the
// buyer's order the agreed prices; orders a link set to accept by
// themselves arrive accepted; and an order the seller drafts for the
// buyer waits for the buyer's Confirm, saying which of its items each
// line is, or its cancel.
func TestLinkedOrdersMatchedAndPlaced(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	seller, buyer, _, _ := linkedPair(t, w.waWorld)
	const sellerOn, buyerOn = "+2348010000371", "+2348010000372"
	w.bind(t, seller, sellerOn)
	w.bind(t, buyer, buyerOn)
	w.say(t, sellerOn, "links")
	w.say(t, buyerOn, "links")
	tick := func(int) { t.Helper(); drainLinked(t, w.world) }
	// Both keep stock; the seller sells Rice at ₦45,000.
	buyer.must(200, "POST", "/v1/stock/setup", nil)
	rice := buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 3, "unit": "bag", "cost_kobo": 4000000},
		"Idempotency-Key", "r")["item"].(map[string]any)["id"].(string)
	seller.must(200, "POST", "/v1/stock/setup", nil)
	sRice := seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": "rice", "quantity": 50, "unit": "bag", "price_kobo": 4500000},
		"Idempotency-Key", "sr")["item"].(map[string]any)["id"].(string)
	sGarri := seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Garri", "quantity": 20, "unit": "bag", "price_kobo": 1500000},
		"Idempotency-Key", "sg")["item"].(map[string]any)["id"].(string)
	sellerStock := func(name string) any {
		t.Helper()
		return itemsByName(t, seller.must(200, "GET", "/v1/stock", nil))[name]["stock"]
	}
	sup := buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Dangote", "phone": "0803 123 4502"})["supplier"].(map[string]any)["id"].(string)
	link := buyer.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	sellerLink := seller.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	buyer.must(200, "PUT", "/v1/stock/suppliers/"+sup+"/link", map[string]any{"link_id": link})
	send := func(key string, n int) (string, string) {
		t.Helper()
		id := buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": sup, "lines": []any{map[string]any{"item_id": rice, "quantity": n}}},
			"Idempotency-Key", key)["purchase"].(map[string]any)["id"].(string)
		ref := buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
		tick(1)
		return id, ref
	}
	orderOf := func(ref string) map[string]any {
		t.Helper()
		return seller.must(200, "GET", "/v1/trade-orders/"+ref, nil)["order"].(map[string]any)
	}

	// Matched by name, at the seller's price; the seller confirms it.
	po, ref := send("m-1", 10)
	o := orderOf(ref)
	l0 := o["lines"].([]any)[0].(map[string]any)
	if l0["item_id"] != sRice || l0["matched"] != "name" || l0["price_kobo"] != float64(4500000) || o["total_kobo"] != float64(45000000) {
		t.Fatalf("matched by name: %v", o)
	}
	seller.must(400, "PUT", "/v1/trade-orders/"+ref+"/lines/0/item", map[string]any{"item_id": "nope"})
	if o := seller.must(200, "PUT", "/v1/trade-orders/"+ref+"/lines/0/item", map[string]any{"item_id": sRice})["order"].(map[string]any); o["lines"].([]any)[0].(map[string]any)["matched"] != "linked" {
		t.Fatalf("confirmed: %v", o)
	}
	// The seller accepts at its price, which the buyer did not propose:
	// the accept goes to the buyer as the seller's change, and binds the
	// buyer only once it takes it. Then the seller's stock is lowered and
	// the buyer's order takes the price.
	if out := seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", nil); out["order"].(map[string]any)["status"] != "changed" || len(out["short"].([]any)) != 0 {
		t.Fatalf("accepted at a price the buyer did not propose: %v", out)
	}
	if p := buyer.must(200, "GET", "/v1/stock/purchases/"+po, nil)["purchase"].(map[string]any); p["status"] != "sent" || p["seller_status"] != "changed" ||
		p["total_kobo"] != float64(40000000) {
		t.Fatalf("the buyer's order before it takes the seller's price: %v", p)
	}
	if got := sellerStock("rice"); got != float64(50) {
		t.Errorf("the seller's stock before the buyer takes its price: %v", got)
	}
	buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/accept-change", nil)
	w.srv.WaitBackground()
	seller.must(409, "PUT", "/v1/trade-orders/"+ref+"/lines/0/item", map[string]any{"item_id": sRice})
	if got := sellerStock("rice"); got != float64(40) {
		t.Errorf("the seller's stock after accepting: %v", got)
	}
	if p := buyer.must(200, "GET", "/v1/stock/purchases/"+po, nil)["purchase"].(map[string]any); p["total_kobo"] != float64(45000000) ||
		p["lines"].([]any)[0].(map[string]any)["cost_kobo"] != float64(4500000) {
		t.Errorf("the buyer's order at the agreed price: %v", p)
	}

	// Set to accept by itself: at the seller's price, which is not what the
	// buyer proposed, the order is the seller's change instead, for the
	// buyer to accept; the seller is told so.
	if got := seller.must(200, "PUT", "/v1/links/"+sellerLink+"/trade", map[string]any{"auto_accept": true}); got["auto_accept"] != true || got["invoice_at"] != "delivered" {
		t.Fatalf("auto accept: %v", got)
	}
	before := len(w.graph.Sent(sellerOn))
	po2, ref2 := send("m-2", 5)
	if o := orderOf(ref2); o["status"] != "changed" || o["lines"].([]any)[0].(map[string]any)["matched"] != "linked" ||
		o["lines"].([]any)[0].(map[string]any)["priced_by"] != "catalogue" || o["lines"].([]any)[0].(map[string]any)["proposed_kobo"] != float64(4000000) {
		t.Fatalf("changed by itself: %v", o)
	}
	if told := w.lastTo(t, sellerOn, before); len(told) != 1 || !strings.Contains(told[0].Text, "*Ada's Kitchen* ordered 5 bags rice, ₦225,000. It proposed other prices, so it is sent back at yours for them to accept, as you set for them.") ||
		len(told[0].Buttons) != 0 {
		t.Errorf("the seller told: %+v", told)
	}
	if got := sellerStock("rice"); got != float64(40) {
		t.Errorf("the seller's stock before the buyer accepts: %v", got)
	}
	if p := buyer.must(200, "POST", "/v1/stock/purchases/"+po2+"/accept-change", nil)["purchase"].(map[string]any); p["status"] != "confirmed" || p["seller_status"] != "accepted" ||
		p["total_kobo"] != float64(22500000) {
		t.Fatalf("the buyer's, accepted at the seller's price: %v", p)
	}
	w.srv.WaitBackground()
	if got := sellerStock("rice"); got != float64(35) {
		t.Errorf("the seller's stock after the buyer accepted: %v", got)
	}
	// Proposed at the seller's price, it is accepted by itself.
	before = len(w.graph.Sent(sellerOn))
	buyer.must(200, "PATCH", "/v1/stock/items/"+rice, map[string]any{"cost_kobo": 4500000})
	_, ref2b := send("m-2b", 1)
	if o := orderOf(ref2b); o["status"] != "accepted" {
		t.Fatalf("accepted by itself: %v", o)
	}
	if told := w.lastTo(t, sellerOn, before); len(told) != 1 || !strings.Contains(told[0].Text, "It is accepted, as you set for them.") {
		t.Errorf("the seller told: %+v", told)
	}
	if got := sellerStock("rice"); got != float64(34) {
		t.Errorf("the seller's stock after accepting by itself: %v", got)
	}

	// An order the seller drafts for the buyer: Confirm, saying which of
	// the buyer's items each line is.
	before = len(w.graph.Sent(buyerOn))
	placed := seller.must(201, "POST", "/v1/trade-orders", map[string]any{"link": sellerLink, "lines": []any{map[string]any{"item_id": sRice, "quantity": 4}},
		"note": "As we said on the phone"})["order"].(map[string]any)
	ref3 := placed["reference"].(string)
	if placed["status"] != "proposed" || placed["placed_by_seller"] != true || placed["total_kobo"] != float64(18000000) {
		t.Fatalf("placed: %v", placed)
	}
	if told := w.lastTo(t, buyerOn, before); len(told) != 1 || !strings.Contains(told[0].Text, "*Dangote Stores* drafted an order for you: 4 bags rice, ₦180,000.") {
		t.Errorf("the buyer told: %+v", told)
	}
	var po3 string
	for _, x := range buyer.must(200, "GET", "/v1/stock/purchases", nil)["purchases"].([]any) {
		if p := x.(map[string]any); p["reference"] == ref3 {
			po3 = p["id"].(string)
			if p["status"] != "drafted" || p["seller_status"] != "proposed" {
				t.Errorf("the buyer's proposed order: %v", p)
			}
		}
	}
	if po3 == "" {
		t.Fatal("no proposed order on the buyer's side")
	}
	buyer.must(400, "POST", "/v1/stock/purchases/"+po3+"/send", nil)
	buyer.must(400, "POST", "/v1/stock/purchases/"+po3+"/confirm-proposed", map[string]any{"items": []string{"nope"}})
	if p := buyer.must(200, "POST", "/v1/stock/purchases/"+po3+"/confirm-proposed", map[string]any{"items": []string{rice}})["purchase"].(map[string]any); p["status"] != "confirmed" ||
		p["lines"].([]any)[0].(map[string]any)["treatment"] != "stock" || p["lines"].([]any)[0].(map[string]any)["stock_item_id"] == nil {
		t.Fatalf("confirmed: %v", p)
	}
	buyer.must(409, "POST", "/v1/stock/purchases/"+po3+"/confirm-proposed", map[string]any{"items": []string{rice}})
	if o := orderOf(ref3); o["status"] != "accepted" {
		t.Errorf("the seller's, confirmed: %v", o)
	}
	if got := sellerStock("rice"); got != float64(30) {
		t.Errorf("the seller's stock after the buyer confirmed: %v", got)
	}

	// Another, cancelled by the buyer; the seller's withdrawn; and none
	// placed for a buyer that has not marked the seller as its supplier.
	placed = seller.must(201, "POST", "/v1/trade-orders", map[string]any{"link": sellerLink, "lines": []any{map[string]any{"item_id": sGarri, "quantity": 2}}})["order"].(map[string]any)
	var po4 string
	for _, x := range buyer.must(200, "GET", "/v1/stock/purchases", nil)["purchases"].([]any) {
		if p := x.(map[string]any); p["reference"] == placed["reference"] {
			po4 = p["id"].(string)
		}
	}
	if out := buyer.must(200, "POST", "/v1/stock/purchases/"+po4+"/cancel", nil); out["cancel"] != "cancelled" {
		t.Fatalf("cancelled: %v", out)
	}
	if o := orderOf(placed["reference"].(string)); o["status"] != "cancelled" {
		t.Errorf("the seller's, cancelled: %v", o)
	}
	placed = seller.must(201, "POST", "/v1/trade-orders", map[string]any{"link": sellerLink, "lines": []any{map[string]any{"item": "Palm oil", "quantity": 1, "price_kobo": 3000000}}})["order"].(map[string]any)
	seller.must(200, "POST", "/v1/trade-orders/"+placed["reference"].(string)+"/cancel", nil)
	for _, x := range buyer.must(200, "GET", "/v1/stock/purchases", nil)["purchases"].([]any) {
		if p := x.(map[string]any); p["reference"] == placed["reference"] && (p["status"] != "cancelled" || p["seller_status"] != "cancelled") {
			t.Errorf("withdrawn: %v", p)
		}
	}
	seller.must(400, "POST", "/v1/trade-orders", map[string]any{"link": sellerLink, "lines": []any{map[string]any{"item": "Palm oil", "quantity": 1}}})
	// Sent again after a request that timed out (the same key): the same
	// order, and the buyer has one purchase order of it, not two.
	oil := map[string]any{"link": sellerLink, "lines": []any{map[string]any{"item": "Palm oil", "quantity": 3, "price_kobo": 3000000}}}
	once := seller.must(201, "POST", "/v1/trade-orders", oil, "Idempotency-Key", "oil-1")["order"].(map[string]any)
	twice := seller.must(201, "POST", "/v1/trade-orders", oil, "Idempotency-Key", "oil-1")["order"].(map[string]any)
	if twice["reference"] != once["reference"] || twice["id"] != once["id"] {
		t.Fatalf("the same request again made another order: %v then %v", once["reference"], twice["reference"])
	}
	oils := 0
	for _, x := range buyer.must(200, "GET", "/v1/stock/purchases", nil)["purchases"].([]any) {
		if p := x.(map[string]any); p["reference"] == once["reference"] {
			oils++
		}
	}
	if oils != 1 {
		t.Fatalf("the buyer has %d purchase orders of one order", oils)
	}
	seller.must(400, "POST", "/v1/trade-orders", oil, "Idempotency-Key", "not a key!")
	buyer.must(200, "PUT", "/v1/stock/suppliers/"+sup+"/link", map[string]any{"link_id": nil})
	seller.must(409, "POST", "/v1/trade-orders", map[string]any{"link": sellerLink, "lines": []any{map[string]any{"item_id": sGarri, "quantity": 1}}})
}

// A linked order is a storefront order (§7): it is on the seller's Orders
// page with every order, delivered to where the buyer said, starts the
// seller's order workflow, whose word for its customer reaches the
// buyer's people, not an SMS. A workflow's decision does not accept a
// line the buyer priced (a run is no person: §7.1); a person at the
// seller does, and delivered by the seller's rider, it reaches the
// buyer's purchase order.
func TestLinkedOrderLikeAnyOrder(t *testing.T) {
	ctx := context.Background()
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	w.srv.Riders = &riders.Riders{Pool: w.env.DB.App, Vault: w.env.Vault, Book: w.srv.Reach, Messages: w.srv.Messages, PageBase: "https://forms.test"}
	w.srv.Dispatch = &dispatch.Dispatch{Pool: w.env.DB.App, Vault: w.env.Vault, Riders: w.srv.Riders, Orders: w.srv.Orders, Chat: []string{"whatsapp"},
		MoneyLog: &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}, Delivered: dispatch.TellRun(w.env.Store), StatusLink: w.srv.Orders.StatusLink}
	seller, buyer, sellerID, _ := linkedPair(t, w.waWorld)
	const buyerOn = "+2348010000382"
	w.bind(t, buyer, buyerOn)
	w.say(t, buyerOn, "links")

	// The seller's order workflow, deployed for its orders.
	tpl, _ := templates.Default().Get("storefront-order")
	def, err := tpl.Instantiate(map[string]any{}, "Orders")
	if err != nil {
		t.Fatal(err)
	}
	sellerTenant := uuid.MustParse(sellerID)
	wf := w.env.PublishIn(t, sellerTenant, string(def))
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{sellerTenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO triggers (id, tenant_id, workflow_id, version, environment, type, storefront_action) VALUES ($1, $2, $3, 1, 'prod', 'storefront', 'order')`,
			uuid.New(), sellerTenant, wf)
		return err
	}); err != nil {
		t.Fatal(err)
	}

	// The buyer says where its orders are delivered, and orders.
	buyer.must(400, "PUT", "/v1/stock/deliver-to", map[string]any{"address": "12 Admiralty Way, Lekki", "phone": "not a phone"})
	if d := buyer.must(200, "PUT", "/v1/stock/deliver-to", map[string]any{"address": "12 Admiralty Way, Lekki", "phone": "0803 123 4599"}); d["phone"] != "+2348031234599" {
		t.Fatalf("deliver to: %v", d)
	}
	buyer.must(200, "POST", "/v1/stock/setup", nil)
	rice := buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 3, "unit": "bag", "cost_kobo": 4000000},
		"Idempotency-Key", "r")["item"].(map[string]any)["id"].(string)
	sup := buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Dangote", "phone": "0803 123 4503"})["supplier"].(map[string]any)["id"].(string)
	link := buyer.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	buyer.must(200, "PUT", "/v1/stock/suppliers/"+sup+"/link", map[string]any{"link_id": link})
	po := buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": sup, "lines": []any{map[string]any{"item_id": rice, "quantity": 6}}},
		"Idempotency-Key", "po")["purchase"].(map[string]any)["id"].(string)
	ref := buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	drainLinked(t, w.world)

	// On the seller's Orders page, as an order for delivery to the buyer,
	// its workflow started.
	var found map[string]any
	for _, x := range seller.must(200, "GET", "/v1/storefront/orders", nil)["orders"].([]any) {
		if o := x.(map[string]any); o["reference"] == ref {
			found = o
		}
	}
	if found == nil || found["kind"] != "trade" || found["status"] != "received" || found["fulfilment"] != "delivery" || found["total_kobo"] != float64(24000000) {
		t.Fatalf("on the Orders page: %v", found)
	}
	got := seller.must(200, "GET", "/v1/storefront/orders/"+ref, nil)
	order := got
	if v, ok := got["order"].(map[string]any); ok {
		order = v
	}
	c := order["customer"].(map[string]any)
	// (Shown masked, as every customer is.)
	if order["run_id"] == nil || c["name"] != "A•••" || c["phone"] != "•••4599" || c["address"] != "•••" {
		t.Fatalf("the order, its run and its customer: %v", order)
	}

	// The workflow's word for its customer reaches the buyer's people.
	before := len(w.graph.Sent(buyerOn))
	out, err := w.srv.Orders.NotifyCustomer(ctx, sellerTenant, ref, "We have your order and will deliver it tomorrow.", "", "k1")
	if err != nil || len(out["queued"].([]string)) != 1 || out["queued"].([]string)[0] != "link" {
		t.Fatalf("notify: %v %v", out, err)
	}
	if told := w.lastTo(t, buyerOn, before); len(told) != 1 || !strings.Contains(told[0].Text, "Dangote Stores about "+ref) ||
		!strings.Contains(told[0].Text, "We have your order and will deliver it tomorrow.") {
		t.Errorf("the buyer told: %+v", told)
	}

	// The seller does not keep rice: the line is at the buyer's price. A
	// workflow's decision does not accept it; it waits for a person.
	if _, err := w.srv.Orders.Decide(ctx, sellerTenant, ref, "accept", "", "workflow:"+order["run_id"].(string)); err == nil || !strings.Contains(err.Error(), "waits for a person") {
		t.Fatalf("a workflow's accept of a line the buyer priced: %v", err)
	}
	if _, err := w.srv.Orders.Decide(ctx, sellerTenant, ref, "accept", "", "workflow:orders"); err == nil {
		t.Fatal("accepted by what is no run")
	}
	// A person at the seller accepts it: the purchase order follows.
	seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", nil)
	drainLinked(t, w.world)
	if p := buyer.must(200, "GET", "/v1/stock/purchases/"+po, nil)["purchase"].(map[string]any); p["status"] != "confirmed" || p["seller_status"] != "accepted" {
		t.Fatalf("accepted by a person at the seller: %v", p)
	}

	// The seller's rider takes it to the buyer.
	r := seller.must(201, "POST", "/v1/riders", map[string]any{"name": "Musa Bello", "phone": "+2348031110021", "fee_kobo": 100000})["rider"].(map[string]any)
	offered := seller.must(200, "POST", "/v1/storefront/orders/"+ref+"/offer", map[string]any{"rider_id": r["id"]})
	if offered["status"] != "offered" {
		t.Fatalf("offered: %v", offered)
	}
	delivery := uuid.MustParse(offered["delivery"].(map[string]any)["id"].(string))
	for _, action := range []string{dispatch.Accept, dispatch.PickedUp, dispatch.Arrived} {
		if _, err := w.srv.Dispatch.Press(ctx, sellerTenant, delivery, action); err != nil {
			t.Fatalf("%s: %v", action, err)
		}
	}
	drainLinked(t, w.world)
	if p := buyer.must(200, "GET", "/v1/stock/purchases/"+po, nil)["purchase"].(map[string]any); p["seller_status"] != "dispatched" {
		t.Errorf("on its way: %v", p)
	}
	before = len(w.graph.Sent(buyerOn))
	if _, err := w.srv.Dispatch.Press(ctx, sellerTenant, delivery, dispatch.Delivered); err != nil {
		t.Fatal(err)
	}
	drainLinked(t, w.world)
	p := buyer.must(200, "GET", "/v1/stock/purchases/"+po, nil)["purchase"].(map[string]any)
	if p["seller_status"] != "delivered" || p["lines"].([]any)[0].(map[string]any)["delivered"] != float64(6) || p["delivered_at"] == nil {
		t.Fatalf("delivered by the rider: %v", p)
	}
	// (The seller's workflow, running, may tell the buyer things of its own
	// meanwhile: the delivery is among what the buyer was told.)
	told := w.lastTo(t, buyerOn, before)
	if !slices.ContainsFunc(told, func(m whatsapptest.Sent) bool {
		return strings.Contains(m.Text, "delivered your order "+ref+": 6 Rice")
	}) {
		t.Errorf("the buyer told of the delivery: %+v", told)
	}
	if p := buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/all-came", nil)["purchase"].(map[string]any); p["status"] != "received" {
		t.Errorf("all came: %v", p)
	}
}

// "send order P-… to @warehouse" (saved objects S2): a saved place is
// where a purchase from a linked supplier is delivered, its phone the
// rider's; the supplier's copy carries it, not the business's default;
// once the supplier has it, it is not changed; not a place, said.
func TestLinkedPurchaseDeliveredToSaved(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	seller, buyer, _, _ := linkedPair(t, w.waWorld)
	const buyerOn = "+2348010000392"
	w.bind(t, buyer, buyerOn)
	buyer.must(200, "PUT", "/v1/stock/deliver-to", map[string]any{"address": "12 Admiralty Way, Lekki", "phone": "0803 123 4599"})
	buyer.must(200, "POST", "/v1/stock/setup", nil)
	rice := buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 3, "unit": "bag", "cost_kobo": 4000000},
		"Idempotency-Key", "r")["item"].(map[string]any)["id"].(string)
	sup := buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Dangote", "phone": "0803 123 4503"})["supplier"].(map[string]any)["id"].(string)
	link := buyer.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	buyer.must(200, "PUT", "/v1/stock/suppliers/"+sup+"/link", map[string]any{"link_id": link})
	po := buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": sup, "lines": []any{map[string]any{"item_id": rice, "quantity": 6}}},
		"Idempotency-Key", "po")["purchase"].(map[string]any)
	ref := po["reference"].(string)
	buyer.must(201, "POST", "/v1/saved", map[string]any{"name": "warehouse", "title": "Warehouse", "kind": "place",
		"details": map[string]any{"line": "4 Creek Road", "area": "Apapa", "landmark": "by the port gate", "phone": "0803 112 0077"}})
	buyer.must(201, "POST", "/v1/saved", map[string]any{"name": "mum", "title": "Mum", "kind": "person", "details": map[string]any{"phone": "0803 112 0011"}})

	// The API: the default until it has its own, then its own.
	path := "/v1/stock/purchases/" + po["id"].(string) + "/deliver-to"
	if d := buyer.must(200, "GET", path, nil); d["own"] != false || d["phone"] != "+2348031234599" {
		t.Fatalf("the default: %v", d)
	}
	buyer.must(400, "PUT", path, map[string]any{"address": "1 Wharf Road", "phone": "not a phone"})
	if d := buyer.must(200, "PUT", path, map[string]any{"address": "1 Wharf Road, Apapa", "phone": "0803 112 0055"}); d["own"] != true || d["address"] != "1 Wharf Road, Apapa" {
		t.Fatalf("its own: %v", d)
	}
	buyer.must(404, "GET", "/v1/stock/purchases/01a1f840-0000-7000-8000-000000000000/deliver-to", nil)
	if r := w.say(t, buyerOn, "deliver "+ref+" to @mum"); !strings.Contains(r, "@mum is a person") {
		t.Errorf("a person: %q", r)
	}
	// Not sent, and whether or not the business keeps stock here.
	buyer.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"stock": false}, "confirm": true})
	if r := w.say(t, buyerOn, "deliver "+ref+" to @warehouse"); !strings.Contains(r, ref+" will be delivered to @warehouse") || strings.Contains(r, "Sent ") {
		t.Fatalf("deliver alone: %q", r)
	}
	buyer.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"stock": true}, "confirm": true})
	r := w.say(t, buyerOn, "send order "+ref+" to @warehouse")
	if !strings.Contains(r, "Sent "+ref) || !strings.Contains(r, ref+" will be delivered to @warehouse: 4 Creek Road, Apapa (by the port gate).") {
		t.Fatalf("sent: %q", r)
	}
	drainLinked(t, w.world)
	got := seller.must(200, "GET", "/v1/storefront/orders/"+ref, nil)
	order := got
	if v, ok := got["order"].(map[string]any); ok {
		order = v
	}
	if c := order["customer"].(map[string]any); c["phone"] != "•••0077" {
		t.Fatalf("the supplier's copy: %v", c)
	}
	// It reached the supplier: not changed.
	if r := w.say(t, buyerOn, "deliver "+ref+" to @warehouse"); !strings.Contains(r, "has reached the supplier already") {
		t.Errorf("after: %q", r)
	}
	buyer.must(409, "PUT", path, map[string]any{"address": "1 Wharf Road, Apapa", "phone": "0803 112 0055"})
}
