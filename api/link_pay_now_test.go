package api_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	billsconn "github.com/israel-duff/taskiem/connectors/bills"
	"github.com/israel-duff/taskiem/connectors/iswallet"
	"github.com/israel-duff/taskiem/connectors/iswallet/iswallettest"
	"github.com/israel-duff/taskiem/connectors/notify"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/engine/webauthn"
)

// payNowWorld is two linked businesses, the seller with a shop price, both
// with a Taskiem wallet when asked, and the buyer able to pay from its own.
type payNowWorld struct {
	*waTablesWorld
	t                   *testing.T
	sv                  *iswallettest.Server
	seller, buyer       *client
	sellerID, buyerID   string
	sellerOwn, buyerOwn string // their wallets
	link, item, stocked string
	orders              int
}

func newPayNowWorld(t *testing.T, sellerWallet bool) *payNowWorld {
	t.Helper()
	w := &payNowWorld{waTablesWorld: shopWorld(t), t: t}
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.LoginBurst = 100
	w.srv.BillPayNowWait = 20 * time.Second
	w.srv.BillPayNowSync = 20 * time.Millisecond
	sv, isw := iswallettest.Start(t)
	sv.Secret, sv.Names, w.sv = billsSecret, map[string]string{}, sv
	payments := &links.Payments{Pool: w.env.DB.App}
	for _, c := range []*connector.Connector{iswallet.New(iswallet.Options{BaseURL: isw.URL, TestURL: isw.URL}), billsconn.New(payments), notify.New(&notify.Late{})} {
		if err := w.env.Registry.Register(c); err != nil {
			t.Fatal(err)
		}
	}
	w.env.Vault.Platform = secrets.PlatformClients{"iswallet": {"test": {"api_key": "isw_platform_test", "shared_client": "true"}}}
	w.env.Store.MoneyLog = &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.env.Store.PayoutSent = payments
	w.srv.AccountRails = &linkRails{}
	w.seller, w.buyer, w.sellerID, w.buyerID = linkedPair(t, w.waWorld)
	w.srv.AccountRails = &invoicing.RegistryRails{Pool: w.env.DB.App, Registry: w.env.Registry, Vault: w.env.Vault, Guard: w.env.Egress}
	w.buyerOwn = w.walletOn(w.buyer, "ada@bills.test")
	sv.SetBalance(w.buyerOwn, 100_000_000)
	w.buyer.must(200, "PUT", "/v1/bills/pay/setup", map[string]any{})
	w.exec(`SELECT taskiem_wa_pin_set($1, $2)`, userID(t, w.buyer), pinHash(fpPin))
	if sellerWallet {
		w.sellerOwn = w.walletOn(w.seller, "d@bills.test")
	}

	w.seller.must(200, "POST", "/v1/stock/setup", nil)
	w.stocked = w.seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Tissue", "quantity": 100, "unit": "pack", "price_kobo": 280000},
		"Idempotency-Key", "t")["item"].(map[string]any)["id"].(string)
	sellerLink := w.seller.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	list := w.seller.must(201, "POST", "/v1/price-lists", map[string]any{"name": "Trade"})["list"].(map[string]any)["id"].(string)
	w.seller.must(200, "PUT", "/v1/price-lists/"+list+"/items", map[string]any{"items": []any{map[string]any{"item_id": w.stocked, "price_kobo": 280000}}})
	w.seller.must(200, "PUT", "/v1/price-lists/"+list+"/links", map[string]any{"links": []string{sellerLink}})
	w.buyer.must(200, "POST", "/v1/stock/setup", nil)
	w.item = w.buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Tissue", "quantity": 0, "unit": "pack"}, "Idempotency-Key", "t")["item"].(map[string]any)["id"].(string)
	w.link = w.buyer.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	w.buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Dangote Stores", "link_id": w.link})
	return w
}

func (w *payNowWorld) exec(q string, args ...any) {
	w.t.Helper()
	if _, err := w.env.DB.Admin.Exec(context.Background(), q, args...); err != nil {
		w.t.Fatal(err)
	}
}

func (w *payNowWorld) count(q string, args ...any) int {
	w.t.Helper()
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), q, args...).Scan(&n); err != nil {
		w.t.Fatal(err)
	}
	return n
}

func (w *payNowWorld) walletOn(c *client, email string) string {
	w.t.Helper()
	c.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": email, "bvn": "22212345678"})
	var wallet string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT wallet_id FROM receive_money WHERE tenant_id = $1`, tenantOf(w.t, c)).Scan(&wallet); err != nil {
		w.t.Fatal(err)
	}
	return wallet
}

// order places an order of 20 packs, ₦56,000, paid as said, and returns
// the purchase and its reference.
func (w *payNowWorld) order(pay string) (id, ref string) {
	w.t.Helper()
	w.orders++
	in := map[string]any{"lines": []any{map[string]any{"seller_item_id": w.stocked, "quantity": 20, "item_id": w.item}}}
	if pay != "" {
		in["pay"] = pay
	}
	p := w.buyer.must(201, "POST", "/v1/supplier-prices/"+w.link+"/order", in, "Idempotency-Key", uuid.NewString())["purchase"].(map[string]any)
	id = p["id"].(string)
	ref = w.buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	drainLinked(w.t, w.world)
	return id, ref
}

func (w *payNowWorld) accept(ref string) {
	w.t.Helper()
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", nil)
	w.srv.WaitBackground()
}

func (w *payNowWorld) sellers(ref string) map[string]any {
	w.t.Helper()
	return w.seller.must(200, "GET", "/v1/trade-orders/"+ref, nil)["order"].(map[string]any)
}

func (w *payNowWorld) buyers(id string) map[string]any {
	w.t.Helper()
	return w.buyer.must(200, "GET", "/v1/stock/purchases/"+id, nil)["purchase"].(map[string]any)
}

func (w *payNowWorld) bill(id string) map[string]any {
	w.t.Helper()
	pay, _ := w.buyers(id)["pay"].(map[string]any)
	if pay == nil || pay["bill"] == nil {
		w.t.Fatalf("no bill on the order: %v", w.buyers(id))
	}
	return w.buyer.must(200, "GET", "/v1/bills/"+pay["bill"].(string), nil)
}

// fromWallet pays the order's bill from the buyer's wallet, as the sheet
// does, and lets it settle on both sides.
func (w *payNowWorld) fromWallet(id string) {
	w.t.Helper()
	out := w.buyer.must(202, "POST", "/v1/bills/"+w.bill(id)["id"].(string)+"/pay-now", map[string]any{"pin": fpPin, "route": "wallet"}, "Idempotency-Key", uuid.NewString())
	w.settle(out["payment"].(map[string]any)["id"].(string))
}

func (w *payNowWorld) settle(payment string) {
	w.t.Helper()
	for range 50 {
		w.env.Drain(w.t)
		if w.count(`SELECT count(*) FROM bill_payments WHERE id = $1 AND status = 'pending'`, payment) == 0 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if _, err := w.srv.WriteWalletTransfersIn(context.Background()); err != nil {
		w.t.Fatal(err)
	}
	w.srv.WaitBackground()
	drainLinked(w.t, w.world)
}

// day is the order's day to pay over: the worker's look at it is due.
func (w *payNowWorld) day(ref string) {
	w.t.Helper()
	w.exec(`UPDATE link_orders SET pay_by = now() - interval '1 minute' WHERE purchase_reference = $1`, ref)
	w.exec(`UPDATE link_orders_due SET due_at = now() - interval '1 second' WHERE kind = 'unpaid'`)
	drainLinked(w.t, w.world)
}

func (w *payNowWorld) cards(c *client, doc string) map[string]map[string]any {
	w.t.Helper()
	link := c.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	out := map[string]map[string]any{}
	for _, x := range c.must(200, "GET", "/v1/link-chats/"+link+"/messages", nil)["messages"].([]any) {
		m := x.(map[string]any)
		if card, _ := m["card"].(map[string]any); card != nil && (doc == "" || card["doc"] == doc) {
			card["mine"] = m["mine"]
			out[card["event"].(string)] = card
		}
	}
	return out
}

func (w *payNowWorld) shelf() float64 {
	w.t.Helper()
	return itemsByName(w.t, w.seller.must(200, "GET", "/v1/stock", nil))["Tissue"]["stock"].(float64)
}

func (w *payNowWorld) check(what string, ok bool, got any) {
	w.t.Helper()
	if !ok {
		w.t.Errorf("%s: %v", what, got)
	}
}

func payOf(x map[string]any) map[string]any {
	m, _ := x["pay"].(map[string]any)
	if m == nil {
		return map[string]any{}
	}
	return m
}

func refundOf(x map[string]any) map[string]any {
	m, _ := payOf(x)["refund"].(map[string]any)
	if m == nil {
		return map[string]any{}
	}
	return m
}

// An order paid now (docs/spec/business-links.md, "Paying for an order
// now"): accepted, it waits for its payment with its bill already there
// and nothing owed by anyone; it is not prepared before it is paid; paid
// from the wallet, both sides see it paid, the bill and the invoice with
// it, a receipt each, and it goes on as any order does.
func TestOrderPaidNow(t *testing.T) {
	w := newPayNowWorld(t, true)
	id, ref := w.order("now")
	o := w.sellers(ref)
	w.check("the seller sees how it is paid", o["status"] == "received" && payOf(o)["how"] == "now", o)

	w.accept(ref)
	o, p := w.sellers(ref), w.buyers(id)
	w.check("the seller waits for the payment", o["status"] == "awaiting_payment" && payOf(o)["by"] != nil && o["invoice_id"] != nil, o)
	w.check("the buyer is to pay", p["seller_status"] == "awaiting_payment" && payOf(p)["by"] != nil && p["owed_kobo"] == float64(0), p)
	b := w.bill(id)
	w.check("the bill", b["amount_kobo"] == float64(5600000) && b["due_kobo"] == float64(5600000) && b["pay_by"] != nil, b)
	inv := w.seller.must(200, "GET", "/v1/invoices/"+o["invoice_id"].(string), nil)["invoice"].(map[string]any)
	w.check("the invoice", inv["status"] == "awaiting_payment" && inv["pay_by"] != nil && inv["allow_part_payments"] != true, inv)

	// Nobody owes anything: not in who owes, not a limit used, no reminder.
	owing := w.seller.must(200, "GET", "/v1/debtors", nil)
	w.check("not a debt", !strings.Contains(stringOf(owing), "5600000"), owing)
	bills := w.buyer.must(200, "GET", "/v1/bills", nil)
	w.check("not among what the buyer owes", bills["owed_kobo"] == nil || bills["owed_kobo"] == float64(0), bills)
	w.check("no reminder", w.count(`SELECT count(*) FROM customer_invoices WHERE tenant_id = $1 AND (due_on IS NOT NULL OR status IN ('sent', 'part_paid', 'overdue'))`, w.sellerID) == 0, nil)

	// The cards: accepted, with the payment, and no invoice slip of its own.
	cards := w.cards(w.buyer, "")
	w.check("the accepted card", cards["accept"] != nil && payOf(cards["accept"])["by"] != nil && payOf(cards["accept"])["bill"] != nil, cards)
	w.check("no bill slip in the chat", cards["bill"] == nil, cards["bill"])

	w.seller.must(409, "POST", "/v1/trade-orders/"+ref+"/ready", nil)
	w.seller.must(409, "POST", "/v1/trade-orders/"+ref+"/dispatched", nil)

	w.fromWallet(id)
	o, p, b = w.sellers(ref), w.buyers(id), w.bill(id)
	w.check("paid, the seller's", o["status"] == "accepted" && payOf(o)["paid_at"] != nil && payOf(o)["paid_how"] == "wallet", o)
	w.check("paid, the buyer's", p["seller_status"] == "accepted" && payOf(p)["paid_at"] != nil && payOf(p)["paid_how"] == "wallet", p)
	w.check("the bill is paid", b["status"] == "paid", b)
	sold, bought := w.cards(w.seller, "order")["paid"], w.cards(w.buyer, "purchase")["paid"]
	w.check("the seller's paid card", sold != nil && sold["mine"] == false && payOf(sold)["paid_how"] == "wallet", sold)
	w.check("the buyer's paid card", bought != nil && bought["mine"] == false, bought)
	if _, err := w.srv.TellReceipts(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, tenant := range []string{w.sellerID, w.buyerID} {
		if n := w.count(`SELECT count(*) FROM link_messages WHERE tenant_id = $1 AND card->>'doc' = 'receipt'`, tenant); n != 1 {
			t.Errorf("receipts told to %s: %d", tenant, n)
		}
	}
	w.check("the buyer's money out", w.count(`SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND direction = 'out' AND amount_kobo = 5600000`, w.buyerID) == 1, nil)
	w.check("the seller's money in", w.count(`SELECT count(*) FROM money_entries e JOIN money_match_state m ON m.entry_id = e.id
		WHERE e.tenant_id = $1 AND e.direction = 'in' AND e.amount_kobo = 5600000 AND m.state = 'matched'`, w.sellerID) == 1, nil)

	// On it goes; the day passing changes nothing.
	w.day(ref)
	w.check("still paid", w.sellers(ref)["status"] == "accepted", w.sellers(ref))
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/ready", nil)
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/dispatched", nil)
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/delivered", nil)
	w.srv.WaitBackground()
	p = w.buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/all-came", nil)["purchase"].(map[string]any)
	w.check("received, owing nothing", p["status"] == "received" && p["owed_kobo"] == float64(0), p)
	drainLinked(t, w.world)
	w.check("one invoice", w.count(`SELECT count(*) FROM customer_invoices WHERE tenant_id = $1`, w.sellerID) == 1, nil)

	// Said later, or not said (an app from before): as it was.
	w.give(200, map[string]any{"pay_later": true, "no_limit": true})
	for _, pay := range []string{"", "later"} {
		id, ref := w.order(pay)
		w.accept(ref)
		o, p := w.sellers(ref), w.buyers(id)
		w.check("paid later "+pay, o["status"] == "accepted" && o["pay"] == nil && p["pay"] == nil && p["seller_status"] == "accepted", []any{o, p})
	}
	w.buyer.must(400, "POST", "/v1/supplier-prices/"+w.link+"/order", map[string]any{"pay": "soon",
		"lines": []any{map[string]any{"seller_item_id": w.stocked, "quantity": 1, "item_id": w.item}}}, "Idempotency-Key", uuid.NewString())
}

// An order not paid in a day cancels itself on both sides, its bill and
// invoice void, the stock kept for it back; a payment only waiting for
// approval goes with it. The buyer cancels one before paying at once, and
// so does the seller.
func TestOrderNotPaidInTime(t *testing.T) {
	w := newPayNowWorld(t, true)
	was := w.shelf()
	void := func(what, id, ref string) {
		t.Helper()
		drainLinked(t, w.world)
		o, p := w.sellers(ref), w.buyers(id)
		w.check(what+", the seller's", o["status"] == "cancelled", o)
		w.check(what+", the buyer's", p["status"] == "cancelled" && p["seller_status"] == "cancelled" && p["owed_kobo"] == float64(0), p)
		if n := w.count(`SELECT count(*) FROM customer_invoices i JOIN link_orders o ON o.invoice_id = i.id WHERE o.purchase_reference = $1 AND i.status = 'void'`, ref); n != 1 {
			t.Errorf("%s: void invoices %d", what, n)
		}
		if n := w.count(`SELECT count(*) FROM bills WHERE purchase_id = $1 AND voided`, id); n != 1 {
			t.Errorf("%s: void bills %d", what, n)
		}
		w.check(what+": the stock", w.shelf() == was, w.shelf())
	}

	id, ref := w.order("now")
	w.accept(ref)
	// Its day not over: left alone.
	w.exec(`UPDATE link_orders_due SET due_at = now() - interval '1 second' WHERE kind = 'unpaid'`)
	drainLinked(t, w.world)
	w.check("not over yet", w.sellers(ref)["status"] == "awaiting_payment", w.sellers(ref))
	w.day(ref)
	void("not paid", id, ref)
	w.check("said to be unpaid", payOf(w.sellers(ref))["unpaid"] == true && payOf(w.buyers(id))["unpaid"] == true, []any{w.sellers(ref), w.buyers(id)})
	w.check("told in the chat", w.cards(w.seller, "order")["unpaid"] != nil && w.cards(w.buyer, "purchase")["unpaid"] != nil, w.cards(w.buyer, ""))

	// Sent for approval, never approved.
	op := addMember(t, w.world, w.buyer, "op", "operator")
	id, ref = w.order("now")
	w.accept(ref)
	sent := op.must(202, "POST", "/v1/bills/"+w.bill(id)["id"].(string)+"/pay-now", nil, "Idempotency-Key", uuid.NewString())
	w.check("for approval", sent["state"] == "approval", sent)
	w.env.Drain(t)
	w.day(ref)
	void("never approved", id, ref)
	w.check("the approval is closed", w.count(`SELECT count(*) FROM approvals WHERE tenant_id = $1 AND status = 'open'`, w.buyerID) == 0, nil)

	// The buyer cancels before paying: at once, no asking.
	id, ref = w.order("now")
	w.accept(ref)
	out := w.buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/cancel", nil)
	w.check("cancelled at once", out["cancel"] == "cancelled", out)
	void("the buyer cancels", id, ref)

	// So does the seller.
	id, ref = w.order("now")
	w.accept(ref)
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/cancel", nil)
	void("the seller cancels", id, ref)
	w.check("nothing sent", len(w.sv.Transfers()) == 0, w.sv.Transfers())
}

// A paid order cancelled gives the money back, wallet to wallet: the
// buyer asks, the seller agrees; both see where it is, both books match.
// Too little in the seller's wallet, it waits, says how much to add, and
// goes by itself.
func TestPaidOrderRefunded(t *testing.T) {
	w := newPayNowWorld(t, true)
	pay := func() (string, string) {
		t.Helper()
		id, ref := w.order("now")
		w.accept(ref)
		w.fromWallet(id)
		return id, ref
	}
	id, ref := pay()
	had := w.sv.Balance(w.buyerOwn)
	out := w.buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/cancel", nil)
	w.check("asked", out["cancel"] == "asked", out)
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/cancel", nil)
	drainLinked(t, w.world)
	o, p := w.sellers(ref), w.buyers(id)
	w.check("refunded, the seller's", o["status"] == "cancelled" && refundOf(o)["status"] == "sent" && refundOf(o)["amount_kobo"] == float64(5600000), o)
	w.check("refunded, the buyer's", p["status"] == "cancelled" && refundOf(p)["status"] == "sent" && refundOf(p)["sent_at"] != nil && refundOf(p)["by_hand"] == nil, p)
	w.check("the wallet", w.sv.Balance(w.buyerOwn) == had+5600000 && len(w.sv.Transfers()) == 2, w.sv.Transfers())
	w.check("the bill is void", w.count(`SELECT count(*) FROM bills WHERE purchase_id = $1 AND voided`, id) == 1, w.bill(id))
	w.check("the seller's refund line", w.count(`SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND direction = 'out' AND kind = 'refund' AND amount_kobo = 5600000`, w.sellerID) == 1, nil)
	w.check("the buyer's line back", w.count(`SELECT count(*) FROM money_entries e JOIN money_match_state m ON m.entry_id = e.id
		WHERE e.tenant_id = $1 AND e.direction = 'in' AND e.amount_kobo = 5600000 AND m.state NOT IN ('unmatched', 'suggested')`, w.buyerID) == 1, nil)
	cards := w.cards(w.buyer, "purchase")
	w.check("the buyer's cards", cards["cancel_agreed"] != nil && cards["refunded"] != nil && refundOf(cards["cancel_agreed"])["amount_kobo"] == float64(5600000), cards)
	w.check("the seller's card", w.cards(w.seller, "order")["refunded"] != nil, w.cards(w.seller, "order"))

	// Too little there: it waits, and goes once there is enough.
	id, ref = pay()
	w.sv.SetBalance(w.sellerOwn, 1200000)
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/cancel", nil)
	drainLinked(t, w.world)
	o, p = w.sellers(ref), w.buyers(id)
	w.check("short, the seller's", refundOf(o)["status"] == "short" && refundOf(o)["short_kobo"] == float64(4400000), o)
	w.check("short, never said to the buyer", refundOf(p)["status"] == "due" && refundOf(p)["short_kobo"] == nil, p)
	short := w.cards(w.seller, "order")["refund_short"]
	w.check("the seller's card", short != nil && refundOf(short)["short_kobo"] == float64(4400000), short)
	w.check("not on the buyer's side", w.cards(w.buyer, "")["refund_short"] == nil, nil)
	w.sv.SetBalance(w.sellerOwn, 5600000)
	w.exec(`UPDATE link_orders_due SET due_at = now() - interval '1 second' WHERE kind = 'refund'`)
	drainLinked(t, w.world)
	w.check("gone by itself", refundOf(w.buyers(id))["status"] == "sent" && w.sv.Balance(w.sellerOwn) == 0, []any{w.buyers(id), w.sv.Balance(w.sellerOwn)})
	w.check("one transfer back each", len(w.sv.Transfers()) == 4, w.sv.Transfers())
}

// Payments out of the seller's wallet on hold (operator-console.md
// #payouts-on-hold): a refund waits as any payment does, and goes once they
// are not.
func TestOrderRefundWaitsForAHold(t *testing.T) {
	w := newPayNowWorld(t, true)
	id, ref := w.order("now")
	w.accept(ref)
	w.fromWallet(id)
	for _, whose := range []any{w.sellerID, nil} {
		w.exec(`INSERT INTO payout_holds (tenant_id, scope, reason, held_by) VALUES ($1, 'wallets', 'Looking into it', 'ops:test')`, whose)
	}
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/cancel", nil)
	again := func() {
		t.Helper()
		w.exec(`UPDATE link_orders_due SET due_at = now() - interval '1 second' WHERE kind = 'refund'`)
		drainLinked(t, w.world)
	}
	lift := func(where string) {
		t.Helper()
		w.exec(`UPDATE payout_holds SET lifted_by = 'ops:test', lifted_why = 'All is well', lifted_at = now() WHERE lifted_at IS NULL AND ` + where)
	}
	drainLinked(t, w.world)
	again()
	w.check("held", len(w.sv.Transfers()) == 1 && refundOf(w.sellers(ref))["status"] == "due", []any{w.sv.Transfers(), w.sellers(ref)})
	lift("tenant_id IS NOT NULL")
	again()
	w.check("everyone's still", len(w.sv.Transfers()) == 1 && refundOf(w.sellers(ref))["status"] == "due", w.sv.Transfers())
	lift("true")
	again()
	w.check("gone by itself", len(w.sv.Transfers()) == 2 && refundOf(w.buyers(id))["status"] == "sent", []any{w.sv.Transfers(), w.buyers(id)})
}

// A refund whose answer was lost is only looked up while payments are on
// hold: gone, it is recorded; else it waits. Long after, its records say how
// it went before the seller is asked to send it by hand.
func TestOrderRefundWhoseAnswerWasLost(t *testing.T) {
	w := newPayNowWorld(t, true)
	again := func() {
		t.Helper()
		w.exec(`UPDATE link_orders_due SET due_at = now() - interval '1 second' WHERE kind = 'refund'`)
		drainLinked(t, w.world)
	}
	hold := func(on bool) {
		t.Helper()
		if on {
			w.exec(`INSERT INTO payout_holds (scope, reason, held_by) VALUES ('wallets', 'x', 'x')`)
			return
		}
		w.exec(`UPDATE payout_holds SET lifted_by = 'x', lifted_why = 'x', lifted_at = now() WHERE lifted_at IS NULL`)
	}
	lose := false
	cancelled := func() string {
		t.Helper()
		id, ref := w.order("now")
		w.accept(ref)
		w.fromWallet(id)
		if lose {
			w.sv.LoseNextPayment()
		}
		w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/cancel", nil)
		return id
	}
	status := func(id string) any { t.Helper(); return refundOf(w.buyers(id))["status"] }

	lose = true
	gone := cancelled()
	drainLinked(t, w.world)
	w.check("its answer was lost", len(w.sv.Transfers()) == 2 && status(gone) == "due", w.sv.Transfers())
	hold(true)
	again()
	w.check("found under the hold", len(w.sv.Transfers()) == 2 && status(gone) == "sent", w.buyers(gone))
	hold(false)

	lose = false
	never := cancelled()
	w.exec(`UPDATE link_refunds SET asked_at = now() - interval '1 hour' WHERE status = 'due'`)
	hold(true)
	again()
	w.check("never went, and waits", len(w.sv.Transfers()) == 3 && status(never) == "due" && w.count(`SELECT count(*) FROM link_refunds WHERE status = 'due' AND asked_at IS NULL`) == 1, w.sv.Transfers())
	hold(false)
	again()
	w.check("goes after", len(w.sv.Transfers()) == 4 && status(never) == "sent", w.buyers(never))

	lose = true
	old := cancelled()
	drainLinked(t, w.world)
	w.exec(`UPDATE link_refunds SET asked_at = now() - interval '25 hours' WHERE status = 'due'`)
	w.sv.RefuseNextPayout("IDEMPOTENCY_KEY_REUSED")
	again()
	w.check("found a day later", len(w.sv.Transfers()) == 6 && status(old) == "sent" && refundOf(w.buyers(old))["by_hand"] == nil, w.buyers(old))
}

// With no wallet to send it from, the seller sends the money back itself
// and says so; money that comes for an order already cancelled goes back
// the same way, never lost.
func TestOrderRefundByHandAndLateMoney(t *testing.T) {
	ctx := context.Background()
	w := newPayNowWorld(t, false)
	id, ref := w.order("now")
	w.accept(ref)
	seller := uuid.MustParse(w.sellerID)
	paid := func(ref, key string) {
		t.Helper()
		var entry uuid.UUID
		amount, at := int64(5600000), time.Now()
		if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{seller}, func(tx pgx.Tx) error {
			var err error
			entry, _, err = w.env.Store.MoneyLog.RecordTx(ctx, tx, seller, moneylog.Entry{Direction: "in", Kind: "account_credit", Status: "settled", Channel: "bank",
				Reference: key, Event: "in", Source: "event", AmountKobo: &amount, OccurredAt: &at})
			if err != nil {
				return err
			}
			var inv string
			if err := tx.QueryRow(ctx, `SELECT invoice_id::text FROM link_orders WHERE purchase_reference = $1`, ref).Scan(&inv); err != nil {
				return err
			}
			var status string
			if err := tx.QueryRow(ctx, `SELECT status FROM customer_invoices WHERE id = $1`, inv).Scan(&status); err != nil {
				return err
			}
			if status == "void" {
				_, err = links.LateMoneyTx(ctx, tx, seller, uuid.MustParse(inv), entry)
				return err
			}
			_, err = w.srv.Invoices.CountPayment(ctx, tx, seller, inv, invoicing.PaymentIn{AmountKobo: 5600000, PaymentID: key, How: "exact", By: "system:test", EntryID: &entry})
			return err
		}); err != nil {
			t.Fatal(err)
		}
		drainLinked(t, w.world)
	}
	paid(ref, "bank-1")
	w.check("paid by transfer", payOf(w.sellers(ref))["paid_how"] == "transfer", w.sellers(ref))
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/cancel", nil)
	drainLinked(t, w.world)
	o, p := w.sellers(ref), w.buyers(id)
	w.check("by hand, the seller's", refundOf(o)["status"] == "by_hand", o)
	w.check("by hand, the buyer's", refundOf(p)["status"] == "by_hand" && refundOf(p)["by_hand"] == true, p)
	w.check("the cards", w.cards(w.seller, "order")["refund_to_send"] != nil && w.cards(w.buyer, "purchase")["refund_by_hand"] != nil, w.cards(w.seller, ""))
	w.seller.must(200, "POST", "/v1/storefront/orders/"+o["order_reference"].(string)+"/refunded", map[string]any{})
	drainLinked(t, w.world)
	p = w.buyers(id)
	w.check("sent by hand", refundOf(p)["status"] == "sent" && refundOf(p)["by_hand"] == true, p)
	w.seller.must(200, "POST", "/v1/storefront/orders/"+o["order_reference"].(string)+"/refunded", map[string]any{})

	// Late: the order cancelled itself, then the money came.
	id, ref = w.order("now")
	w.accept(ref)
	w.day(ref)
	w.sellerOwn = w.walletOn(w.seller, "d@bills.test")
	w.sv.SetBalance(w.sellerOwn, 5600000)
	had := w.sv.Balance(w.buyerOwn)
	paid(ref, "bank-2")
	p = w.buyers(id)
	w.check("late money goes back", refundOf(p)["status"] == "sent" && w.sv.Balance(w.buyerOwn) == had+5600000, p)
	w.check("still cancelled", p["status"] == "cancelled" && w.sellers(ref)["status"] == "cancelled", p)
	w.check("told once each", w.cards(w.buyer, "purchase")["refunded"] != nil, w.cards(w.buyer, "purchase"))
}

// By transfer: the order's bill gives a number for its exact amount until
// it is to be paid; the money counted, both sides see it paid by transfer
// and the seller goes on. Those who may not pay see who can approve it.
func TestOrderPaidByTransfer(t *testing.T) {
	ctx := context.Background()
	w := newPayNowWorld(t, true)
	rails := &chatRails{}
	w.srv.Invoices.Rails, w.srv.Invoices.Answered, w.srv.Invoices.MoneyLog = rails, w.srv.InvoiceAnswered, w.env.Store.MoneyLog
	op := addMember(t, w.world, w.buyer, "op", "operator")
	id, ref := w.order("now")
	w.accept(ref)
	b := w.bill(id)
	w.check("both ways to pay", strings.Contains(stringOf(b["ways_to_pay"]), "transfer") && strings.Contains(stringOf(b["ways_to_pay"]), "wallet_now"), b["ways_to_pay"])
	asks := op.must(200, "GET", "/v1/bills/"+b["id"].(string), nil)
	now, _ := asks["pay_now"].(map[string]any)
	w.check("who can approve", strings.Contains(stringOf(asks["ways_to_pay"]), "wallet_approval") && now != nil && now["approvers"] != nil, asks)

	ask := func(id string) {
		t.Helper()
		w.buyer.must(202, "POST", "/v1/bills/"+w.bill(id)["id"].(string)+"/transfer", map[string]any{})
		if err := w.srv.Invoices.Drain(ctx); err != nil {
			t.Fatal(err)
		}
		w.srv.WaitBackground()
		tr, _ := w.bill(id)["transfer"].(map[string]any)
		w.check("the number", tr != nil && tr["state"] == "open" && tr["amount_kobo"] == float64(5600000) && tr["account_number"] != nil, tr)
	}
	comes := func(ref string) {
		t.Helper()
		invoice := w.sellers(ref)["invoice_id"].(string)
		var pid string
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT payment_id FROM customer_invoice_accounts WHERE invoice_id = $1 ORDER BY seq DESC LIMIT 1`, invoice).Scan(&pid); err != nil {
			t.Fatal(err)
		}
		if err := w.srv.Invoices.Received(ctx, uuid.MustParse(w.sellerID), uuid.MustParse(invoice), invoicing.Received{PaymentID: pid, AmountKobo: 5600000, Connection: "shop"}); err != nil {
			t.Fatal(err)
		}
		if _, err := w.srv.LinkMirrorTick(ctx); err != nil {
			t.Fatal(err)
		}
		drainLinked(t, w.world)
	}
	ask(id)
	comes(ref)
	o, p := w.sellers(ref), w.buyers(id)
	w.check("paid by transfer, the seller's", o["status"] == "accepted" && payOf(o)["paid_how"] == "transfer", o)
	w.check("paid by transfer, the buyer's", p["seller_status"] == "accepted" && payOf(p)["paid_how"] == "transfer", p)
	w.check("the bill is paid", w.bill(id)["status"] == "paid", w.bill(id))
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/ready", nil)

	// Sent too late, to the number of an order that cancelled itself: the
	// buyer's wallet has it back.
	id, ref = w.order("now")
	w.accept(ref)
	ask(id)
	w.day(ref)
	w.sv.SetBalance(w.sellerOwn, 5600000)
	had := w.sv.Balance(w.buyerOwn)
	comes(ref)
	p = w.buyers(id)
	w.check("late, given back", p["status"] == "cancelled" && refundOf(p)["status"] == "sent" && w.sv.Balance(w.buyerOwn) == had+5600000, p)
}

// Paying and cancelling at the same moment: one of them wins. Never a
// cancelled order whose money is kept, nor a paid one that is cancelled.
func TestOrderPaidAsItIsCancelled(t *testing.T) {
	w := newPayNowWorld(t, true)
	for i := range 4 {
		id, ref := w.order("now")
		w.accept(ref)
		bill := w.bill(id)["id"].(string)
		had, sent := w.sv.Balance(w.buyerOwn), len(w.sv.Transfers())
		var wg sync.WaitGroup
		var paid, gone int
		var out map[string]any
		wg.Go(func() {
			paid, out = w.buyer.do("POST", "/v1/bills/"+bill+"/pay-now", map[string]any{"pin": fpPin, "route": "wallet"}, "Idempotency-Key", uuid.NewString())
		})
		wg.Go(func() {
			if i%2 == 0 {
				gone, _ = w.buyer.do("POST", "/v1/stock/purchases/"+id+"/cancel", nil)
			} else {
				gone, _ = w.seller.do("POST", "/v1/trade-orders/"+ref+"/cancel", nil)
			}
		})
		wg.Wait()
		if paid == 202 {
			w.settle(out["payment"].(map[string]any)["id"].(string))
		}
		drainLinked(t, w.world)
		o, p := w.sellers(ref), w.buyers(id)
		went := len(w.sv.Transfers()) - sent
		switch {
		case o["status"] == "cancelled" && went == 0: // cancelled before it was paid
			w.check("cancelled, nothing taken", p["status"] == "cancelled" && w.sv.Balance(w.buyerOwn) == had, []any{paid, gone, o, p})
		case o["status"] == "cancelled": // paid, then cancelled: it goes back
			w.check("cancelled, given back", went == 2 && refundOf(p)["status"] == "sent" && w.sv.Balance(w.buyerOwn) == had, []any{paid, gone, o, p, went})
		default:
			w.check("paid, going on", went == 1 && o["status"] == "accepted" && payOf(p)["paid_at"] != nil && p["status"] != "cancelled", []any{paid, gone, o, p, went})
		}
	}
}

// Bought for the business's own use under a label of its own, paid at
// once: it is that label's spending, and no longer once its money is back.
func TestOrderPaidNowUnderItsLabel(t *testing.T) {
	w := newPayNowWorld(t, true)
	label := w.buyer.must(201, "POST", "/v1/money/labels", map[string]any{"name": "Kitchen supplies"})["id"].(string)
	p := w.buyer.must(201, "POST", "/v1/supplier-prices/"+w.link+"/order", map[string]any{"pay": "now",
		"lines": []any{map[string]any{"seller_item_id": w.stocked, "quantity": 20, "treatment": "record", "label_id": label}}}, "Idempotency-Key", uuid.NewString())["purchase"].(map[string]any)
	id := p["id"].(string)
	ref := w.buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	drainLinked(t, w.world)
	w.accept(ref)
	spent := func() (float64, map[string]any) {
		t.Helper()
		rep := w.buyer.must(200, "GET", "/v1/money/spending", nil)
		for _, l := range rep["labels"].([]any) {
			if m := l.(map[string]any); m["name"] == "Kitchen supplies" {
				return m["kobo"].(float64), rep
			}
		}
		return 0, rep
	}
	profit := func(rep map[string]any, field string) any { return rep["profit"].(map[string]any)[field] }
	n, rep := spent()
	w.check("nothing before it is paid", n == 0 && rep["total_kobo"] == float64(0), rep)
	w.fromWallet(id)
	n, rep = spent()
	w.check("under its label", n == 5600000 && rep["total_kobo"] == n && profit(rep, "costs_kobo") == n, rep)
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/cancel", nil)
	drainLinked(t, w.world)
	w.check("refunded", refundOf(w.buyers(id))["status"] == "sent", w.buyers(id))
	n, rep = spent()
	w.check("no spending once it is back", n == 0 && rep["total_kobo"] == float64(0) && profit(rep, "in_kobo") == float64(0) && profit(rep, "profit_kobo") == float64(0), rep)
}
