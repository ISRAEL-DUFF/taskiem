package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
)

// Who can pay later (docs/spec/business-links.md, §16.11, the third step).

// give changes how the seller trades with the buyer.
func (w *payNowWorld) give(status int, in map[string]any) map[string]any {
	w.t.Helper()
	out := w.seller.must(status, "PUT", "/v1/links/"+w.sellerLink()+"/trade", in)
	drainLinked(w.t, w.world)
	return out
}

func (w *payNowWorld) sellerLink() string {
	w.t.Helper()
	return w.seller.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
}

// offered is how the buyer may pay, as its review reads it.
func (w *payNowWorld) offered() map[string]any {
	w.t.Helper()
	return w.buyer.must(200, "GET", "/v1/supplier-prices/"+w.link+"/checkout", nil)["pay"].(map[string]any)
}

// notGiven places an order to be paid later and then stops the buyer paying
// later: one the seller has not agreed to pay later any more. The switch is
// off while it goes.
func (w *payNowWorld) notGiven(back map[string]any) (id, ref string) {
	w.t.Helper()
	w.give(200, map[string]any{"pay_later": true, "no_limit": true})
	id, ref = w.order("later")
	w.give(200, back)
	return id, ref
}

func laterOf(x map[string]any) map[string]any {
	m, _ := x["later"].(map[string]any)
	if m == nil {
		return map[string]any{}
	}
	return m
}

func backOf(x map[string]any) map[string]any {
	m, _ := laterOf(x)["refund"].(map[string]any)
	if m == nil {
		return map[string]any{}
	}
	return m
}

// lines are the small lines of a side's conversation, newest last.
func (w *payNowWorld) lines(c *client) string {
	w.t.Helper()
	link := c.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	var out []string
	for _, x := range c.must(200, "GET", "/v1/link-chats/"+link+"/messages", nil)["messages"].([]any) {
		if m := x.(map[string]any); m["kind"] == "diary" {
			out = append(out, m["body"].(string))
		}
	}
	return strings.Join(out, " | ")
}

func TestPayLaterGiven(t *testing.T) {
	w := newPayNowWorld(t, true)
	refuse := func(pay string) {
		t.Helper()
		out := w.buyer.must(400, "POST", "/v1/supplier-prices/"+w.link+"/order", map[string]any{"pay": pay,
			"lines": []any{map[string]any{"seller_item_id": w.stocked, "quantity": 1, "item_id": w.item}}}, "Idempotency-Key", uuid.NewString())
		w.check("refused in plain words", strings.Contains(out["error"].(string), "does not let you pay later"), out)
	}

	// A new business pays as soon as its order is accepted.
	w.check("pay now only", w.offered()["now"] == true && w.offered()["later"] == nil, w.offered())
	refuse("later")
	list := w.seller.must(200, "GET", "/v1/pay-later", nil)
	w.check("nobody pays later", len(list["later"].([]any)) == 0 && len(list["now"].([]any)) == 1 && list["now"].([]any)[0].(map[string]any)["orders"] == float64(0), list)

	// Let pay later: a limit or No limit has to be chosen.
	out := w.give(400, map[string]any{"pay_later": true})
	w.check("choose one", strings.Contains(out["error"].(string), "limit"), out)
	w.give(400, map[string]any{"pay_later": true, "no_limit": true, "credit_limit_kobo": 100})
	tr := w.give(200, map[string]any{"pay_later": true, "no_limit": true, "terms_days": 14})
	w.check("no limit", tr["pay_later"] == true && tr["no_limit"] == true && tr["needs_limit"] == false && tr["credit_limit_kobo"] == nil, tr)
	w.check("the buyer may", laterOf(w.offered())["terms_days"] == float64(14) && laterOf(w.offered())["limit_kobo"] == nil, w.offered())
	w.check("said to the seller", strings.Contains(w.lines(w.seller), "You let Ada's Kitchen pay later: no limit, 14 days to pay"), w.lines(w.seller))
	w.check("said to the buyer", strings.Contains(w.lines(w.buyer), "lets you pay later: no limit, 14 days to pay"), w.lines(w.buyer))
	tr = w.give(200, map[string]any{"credit_limit_kobo": 10000000})
	w.check("a limit instead", tr["no_limit"] == false && tr["credit_limit_kobo"] == float64(10000000) && tr["left_kobo"] == float64(10000000), tr)
	w.check("what is left", laterOf(w.offered())["left_kobo"] == float64(10000000), w.offered())

	// Within the limit, the one switch accepts it by itself.
	w.byItself(true)
	id, ref := w.order("later")
	o, p := w.sellers(ref), w.buyers(id)
	w.check("accepted by itself", o["status"] == "accepted" && laterOf(o)["terms_days"] == float64(14) && o["pay"] == nil, o)
	w.check("on the buyer's order", laterOf(p)["terms_days"] == float64(14) && laterOf(p)["limit_kobo"] == nil, p)
	w.check("the slips", laterOf(w.cards(w.seller, "order")["auto_accepted"])["terms_days"] == float64(14) && laterOf(w.cards(w.buyer, "purchase")["auto_accepted"])["terms_days"] == float64(14), nil)
	list = w.seller.must(200, "GET", "/v1/pay-later", nil)
	x := list["later"].([]any)[0].(map[string]any)
	w.check("listed", x["owed_kobo"] == float64(5600000) && x["left_kobo"] == float64(4400000) && x["terms_days"] == float64(14) && len(list["now"].([]any)) == 0, list)

	// Over it, it waits, saying by how much; one paid now does not.
	over, overRef := w.order("later")
	o = w.sellers(overRef)
	w.check("waits", o["status"] == "received" && o["over_limit_at"] != nil && laterOf(o)["over_kobo"] == float64(1200000) && laterOf(o)["left_kobo"] == float64(4400000), o)
	w.check("its slip says so", laterOf(w.cards(w.seller, "order")["ordered"])["over_kobo"] == float64(1200000), w.cards(w.seller, "order")["ordered"])
	w.check("never the buyer's", laterOf(w.cards(w.buyer, "purchase")["ordered"])["over_kobo"] == nil, nil)
	_, now := w.order("now")
	w.check("paid now is taken", w.sellers(now)["status"] == "awaiting_payment", w.sellers(now))

	// A higher limit takes the one that waited, at once.
	w.give(200, map[string]any{"credit_limit_kobo": 20000000})
	w.srv.WaitBackground()
	w.check("taken by itself", w.sellers(overRef)["status"] == "accepted" && w.buyers(over)["seller_status"] == "accepted", w.sellers(overRef))

	// Stopped: what is owed stays as agreed, a new order pays now, also one
	// not saying (an app from before); one sent before waits for the seller.
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/dispatched", nil)
	w.deliver(ref, 20)
	w.buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/all-came", nil)
	drainLinked(t, w.world)
	due := w.count(`SELECT count(*) FROM customer_invoices WHERE tenant_id = $1 AND due_on = (now() AT TIME ZONE 'Africa/Lagos')::date + 14 AND status = 'sent'`, w.sellerID)
	w.check("its invoice, in 14 days", due == 1, due)
	tr = w.give(200, map[string]any{"pay_later": false})
	w.check("stopped, its limit kept to give again", tr["pay_later"] == false && tr["credit_limit_kobo"] == float64(20000000) && tr["left_kobo"] == nil && tr["owed_kobo"] == float64(11200000), tr)
	w.check("said", strings.Contains(w.lines(w.seller), "no longer pays later") && strings.Contains(w.lines(w.buyer), "no longer lets you pay later"), w.lines(w.buyer))
	w.check("only now", w.offered()["later"] == nil, w.offered())
	refuse("later")
	w.check("still due then", w.count(`SELECT count(*) FROM customer_invoices WHERE tenant_id = $1 AND due_on IS NOT NULL AND status = 'sent'`, w.sellerID) == 1, nil)
	w.mirrored()
	st := w.buyer.must(200, "GET", "/v1/links/"+w.link+"/statement", nil)["we_owe"].(map[string]any)
	w.check("no limit on the statement", st["credit_limit_kobo"] == nil && st["terms_days"] == nil && st["owed_kobo"] == float64(5600000), st)
	_, older := w.order("")
	w.check("an older app's is paid once accepted", w.sellers(older)["status"] == "awaiting_payment", w.sellers(older))
	w.byItself(false)
	w.give(200, map[string]any{"pay_later": true})
	_, old := w.order("later")
	w.give(200, map[string]any{"pay_later": false})
	w.byItself(true)
	drainLinked(t, w.world)
	w.check("one sent before it was stopped waits", w.sellers(old)["status"] == "received" && waitsOf(w.sellers(old))["why"] == "later", w.sellers(old))

	// Given again: only what it was, unless said.
	tr = w.give(200, map[string]any{"pay_later": true})
	w.check("again", tr["pay_later"] == true && tr["credit_limit_kobo"] == float64(20000000), tr)
	w.check("the one that waited is taken", w.sellers(old)["status"] == "accepted", w.sellers(old))
}

// A limit taken away while an order waits over it: it only waits for the
// seller, and nobody is told it is within anything.
func TestPayLaterStoppedWhileOneWaits(t *testing.T) {
	w := newPayNowWorld(t, true)
	w.byItself(true)
	w.give(200, map[string]any{"credit_limit_kobo": 1000000})
	_, ref := w.order("later")
	w.check("over", w.sellers(ref)["over_limit_at"] != nil && laterOf(w.sellers(ref))["over_kobo"] == float64(4600000), w.sellers(ref))
	w.give(200, map[string]any{"pay_later": false})
	o := w.sellers(ref)
	w.check("only waits", o["status"] == "received" && o["over_limit_at"] == nil && laterOf(o)["not_given"] == true && waitsOf(o)["why"] == "later", o)
	w.srv.WaitBackground()
	w.check("no word of a limit", w.count(`SELECT count(*) FROM notifications WHERE title LIKE '%within your credit limit%'`) == 0, nil)
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", nil)
	w.check("accepted by a person", w.sellers(ref)["status"] == "accepted", w.sellers(ref))
}

// The switch a business had of its own works until its day; its seller is
// told before, and the one switch takes over, for a limit chosen.
func TestOneSwitchForEveryOrder(t *testing.T) {
	w := newPayNowWorld(t, true)
	link := w.sellerLink()
	w.seller.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	ownSwitchOn(t, w.world, w.seller, link)
	w.exec(`INSERT INTO link_orders_due (tenant_id, kind, object_id) VALUES ($1, 'switch', $1)`, w.sellerID)
	w.give(200, map[string]any{"terms_days": 30}) // (the buyer's side of it)
	alert := func() map[string]any {
		t.Helper()
		for _, a := range w.seller.must(200, "GET", "/v1/chat-alerts", nil)["alerts"].([]any) {
			if x := a.(map[string]any); x["kind"] == "one_switch" {
				return x
			}
		}
		return nil
	}
	w.srv.WaitBackground()
	w.check("told once", w.count(`SELECT count(*) FROM notifications WHERE title = 'One switch for every order'`) == 1 && w.count(`SELECT count(*) FROM link_orders_due WHERE kind = 'switch'`) == 0, nil)
	day := time.Now().Add(7 * 24 * time.Hour).In(lagosTZ(t)).Format("2 January")
	a := alert()
	w.check("the note", a != nil && a["line"] == "You accept Ada's Kitchen's orders by themselves today. From "+day+", one switch in Orders settings does it for every business. Turn it on to keep it that way. "+
		"Set a limit for Ada's Kitchen too, or choose No limit, or their orders wait for you.", a)

	// Until then, as it was: with no limit chosen too.
	_, ref := w.order("later")
	w.check("as before", w.sellers(ref)["status"] == "accepted", w.sellers(ref))
	tr := w.seller.must(200, "GET", "/v1/links/"+link+"/trade", nil)
	w.check("until", tr["auto_accept"] == true && tr["auto_accept_until"] != nil && tr["needs_limit"] == true, tr)

	// The day comes: the main switch, off, takes none; on, only once a limit
	// is chosen.
	w.exec(`UPDATE trade_settings SET auto_accept_until = now() - interval '1 second' WHERE auto_accept`)
	_, ref = w.order("later")
	w.check("waits", w.sellers(ref)["status"] == "received" && w.sellers(ref)["waits"] == nil, w.sellers(ref))
	w.check("no note after", alert() == nil, alert())
	tr = w.seller.must(200, "GET", "/v1/links/"+link+"/trade", nil)
	w.check("over", tr["auto_accept"] == false && tr["auto_accept_until"] == nil && tr["pay_later"] == true, tr)
	out := w.give(409, map[string]any{"auto_accept": true})
	w.check("never on again", strings.Contains(out["error"].(string), "Orders settings"), out)
	w.byItself(true)
	drainLinked(t, w.world)
	w.check("needs a limit", w.sellers(ref)["status"] == "received" && waitsOf(w.sellers(ref))["why"] == "limit" && laterOf(w.sellers(ref))["needs_limit"] == true, w.sellers(ref))
	x := w.seller.must(200, "GET", "/v1/pay-later", nil)["later"].([]any)[0].(map[string]any)
	w.check("in the list", x["needs_limit"] == true && x["left_kobo"] == nil, x)
	w.give(200, map[string]any{"pay_later": true, "no_limit": true})
	w.check("no limit takes it", w.sellers(ref)["status"] == "accepted", w.sellers(ref))
}

// The note goes once there is nothing left to do: the one switch on and a
// limit chosen.
func TestOneSwitchNoteDone(t *testing.T) {
	w := newPayNowWorld(t, true)
	w.seller.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	ownSwitchOn(t, w.world, w.seller, w.sellerLink())
	has := func() string {
		for _, a := range w.seller.must(200, "GET", "/v1/chat-alerts", nil)["alerts"].([]any) {
			if x := a.(map[string]any); x["kind"] == "one_switch" {
				return x["line"].(string)
			}
		}
		return ""
	}
	w.byItself(true)
	w.check("the limit only", strings.Contains(has(), "Set a limit for Ada's Kitchen, or choose No limit") && !strings.Contains(has(), "Turn it on"), has())
	w.give(200, map[string]any{"credit_limit_kobo": 50000000})
	w.check("done", has() == "", has())
}

// paidLater places an order of 20 packs (₦56,000) to pay later, invoiced as
// it is accepted, on its way; paid in kobo of its bill already, from the
// buyer's wallet.
func (w *payNowWorld) paidLater(paid int64) (id, ref, number string) {
	w.t.Helper()
	w.give(200, map[string]any{"pay_later": true, "no_limit": true, "terms_days": 30, "invoice_at": "accepted"})
	id, ref = w.order("later")
	w.accept(ref)
	drainLinked(w.t, w.world)
	w.exec(`UPDATE customer_invoices SET allow_part_payments = true, updated_at = now() WHERE tenant_id = $1`, w.sellerID)
	w.mirrored()
	inv, _ := w.invoice(ref)
	number = w.seller.must(200, "GET", "/v1/invoices/"+inv, nil)["invoice"].(map[string]any)["number"].(string)
	if paid > 0 {
		out := w.buyer.must(202, "POST", "/v1/bills/"+number+"/pay-now", map[string]any{"pin": fpPin, "route": "wallet", "amount_kobo": paid}, "Idempotency-Key", uuid.NewString())
		w.settle(out["payment"].(map[string]any)["id"].(string))
		w.mirrored()
	}
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/dispatched", nil)
	return id, ref, number
}

func (w *payNowWorld) theBill(number string) map[string]any {
	w.t.Helper()
	w.mirrored()
	return w.buyer.must(200, "GET", "/v1/bills/"+number, nil)
}

// Not all came of an order paid later: its bill paid already, the money
// goes back to the buyer's wallet; part paid, it comes off what is owed
// first; not paid, all of it does.
func TestMissingItemsOfAPaidLaterBill(t *testing.T) {
	w := newPayNowWorld(t, true)
	id, ref, number := w.paidLater(5600000)
	w.check("paid", w.theBill(number)["status"] == "paid", w.theBill(number))
	had := w.sv.Balance(w.buyerOwn)
	w.deliver(ref, 20)
	w.buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/not-all-came", map[string]any{"counts": []int{18}})
	drainLinked(t, w.world)
	w.check("nothing before the seller agrees", w.sv.Balance(w.buyerOwn) == had && laterOf(w.sellers(ref))["refund"] == nil, w.sellers(ref))
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/agree", nil)
	w.srv.WaitBackground()
	agreed := w.cards(w.buyer, "purchase")["agree"]
	w.check("the slip says what goes back", backOf(agreed)["amount_kobo"] == float64(560000) && backOf(agreed)["missing"] == true, agreed)
	drainLinked(t, w.world)
	w.check("in the wallet", w.sv.Balance(w.buyerOwn) == had+560000, w.sv.Balance(w.buyerOwn))
	for side, x := range map[string]map[string]any{"the seller's": w.sellers(ref), "the buyer's": w.buyers(id)} {
		w.check(side, backOf(x)["status"] == "sent" && backOf(x)["amount_kobo"] == float64(560000) && x["pay"] == nil, x)
	}
	w.check("both slips", backOf(w.cards(w.buyer, "purchase")["refunded"])["status"] == "sent" && backOf(w.cards(w.seller, "order")["refunded"])["status"] == "sent", nil)
	b := w.theBill(number)
	w.check("the bill", b["status"] == "paid" && b["amount_kobo"] == float64(5040000) && b["paid_kobo"] == float64(5040000) && b["back_kobo"] == float64(560000) && b["back_at"] != nil &&
		b["off_kobo"] == nil && b["back_by_hand"] == nil && (b["uncounted_kobo"] == nil || b["uncounted_kobo"] == float64(0)), b)
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/agree", nil)
	drainLinked(t, w.world)
	w.check("not twice", w.sv.Balance(w.buyerOwn) == had+560000, w.sv.Balance(w.buyerOwn))

	// Part paid, the seller itself saying 18 were delivered: off what is owed.
	id, ref, number = w.paidLater(2000000)
	had = w.sv.Balance(w.buyerOwn)
	w.deliver(ref, 18)
	b = w.theBill(number)
	w.check("off what is owed", b["amount_kobo"] == float64(5040000) && b["paid_kobo"] == float64(2000000) && b["due_kobo"] == float64(3040000) && b["off_kobo"] == float64(560000) &&
		b["off_at"] != nil && b["back_kobo"] == nil, b)
	w.check("nothing back", w.sv.Balance(w.buyerOwn) == had && laterOf(w.buyers(id))["refund"] == nil, w.buyers(id))

	// Nearly all paid: what is owed first, then the rest back.
	id, ref, number = w.paidLater(5400000)
	had = w.sv.Balance(w.buyerOwn)
	w.deliver(ref, 18)
	drainLinked(t, w.world)
	b = w.theBill(number)
	w.check("both", b["status"] == "paid" && b["amount_kobo"] == float64(5040000) && b["off_kobo"] == float64(200000) && b["back_kobo"] == float64(360000), b)
	w.check("only the rest back", w.sv.Balance(w.buyerOwn) == had+360000 && backOf(w.buyers(id))["amount_kobo"] == float64(360000), w.buyers(id))

	// Nothing came of one not paid: nothing is owed.
	id, ref, number = w.paidLater(0)
	w.deliver(ref, 20)
	w.buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/not-all-came", map[string]any{"counts": []int{0}})
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/agree", nil)
	drainLinked(t, w.world)
	b = w.theBill(number)
	w.check("void", b["status"] == "void" && b["due_kobo"] == float64(0), b)
}

// Too little in the seller's wallet, a paid-later bill's money back waits
// and goes by itself; its payment undone meanwhile, none goes and what came
// is owed.
func TestMissingItemsOfAPaidLaterBillWait(t *testing.T) {
	w := newPayNowWorld(t, true)
	id, ref, number := w.paidLater(5600000)
	w.sv.SetBalance(w.sellerOwn, 120000)
	w.deliver(ref, 18)
	w.srv.WaitBackground()
	w.check("short", backOf(w.sellers(ref))["status"] == "short" && backOf(w.sellers(ref))["short_kobo"] == float64(440000), w.sellers(ref))
	w.check("on its way, for the buyer", backOf(w.buyers(id))["status"] == "due" && backOf(w.buyers(id))["short_kobo"] == nil, w.buyers(id))
	w.check("the seller's slip", backOf(w.cards(w.seller, "order")["refund_short"])["short_kobo"] == float64(440000), w.cards(w.seller, "order"))
	w.check("among those needing it", len(w.seller.must(200, "GET", "/v1/trade-orders?open=true", nil)["orders"].([]any)) == 1, nil)

	inv, _ := w.invoice(ref)
	paid := w.seller.must(200, "GET", "/v1/invoices/"+inv, nil)["invoice"].(map[string]any)["payments"].([]any)[0].(map[string]any)["id"].(string)
	w.seller.must(200, "POST", "/v1/invoices/"+inv+"/payments/"+paid+"/undo", nil)
	drainLinked(t, w.world)
	b := w.theBill(number)
	w.check("what came is owed", b["amount_kobo"] == float64(5040000) && b["paid_kobo"] == float64(0) && b["off_kobo"] == float64(560000), b)
	w.check("nothing goes back", laterOf(w.sellers(ref))["refund"] == nil && laterOf(w.buyers(id))["refund"] == nil, w.buyers(id))

	// One paid by hand (cash): the seller gives it back and says so.
	id, ref, number = w.paidLater(0)
	inv, _ = w.invoice(ref)
	w.as(w.sellerID, func(ctx context.Context, tx pgx.Tx, seller uuid.UUID) error {
		_, err := w.srv.Invoices.CountPayment(ctx, tx, seller, inv, invoicing.PaymentIn{AmountKobo: 5600000, PaymentID: "cash-1", How: "exact", By: "system:test"})
		return err
	})
	w.deliver(ref, 18)
	w.check("by hand", backOf(w.sellers(ref))["status"] == "by_hand" && backOf(w.buyers(id))["status"] == "by_hand", w.sellers(ref))
	w.seller.must(200, "POST", "/v1/storefront/orders/"+w.sellers(ref)["order_reference"].(string)+"/refunded", map[string]any{})
	drainLinked(t, w.world)
	b = w.theBill(number)
	w.check("sent", backOf(w.buyers(id))["status"] == "sent" && backOf(w.buyers(id))["by_hand"] == true && b["status"] == "paid" && b["back_kobo"] == float64(560000) && b["back_by_hand"] == true, b)
}

// What did not come is counted from what the invoice charged, once, whatever
// is said again or set since.
func TestMissingItemsCountedOnce(t *testing.T) {
	w := newPayNowWorld(t, true)
	agree := func(ref string) {
		t.Helper()
		w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/agree", nil)
		drainLinked(t, w.world)
	}
	total := func(ref string, want float64) {
		t.Helper()
		inv, _ := w.invoice(ref)
		x := w.seller.must(200, "GET", "/v1/invoices/"+inv, nil)["invoice"].(map[string]any)
		w.check("the invoice of "+ref, x["total_kobo"] == want, x)
	}

	// Invoiced once the count is agreed, for what came: agreeing it again
	// takes nothing more off.
	w.give(200, map[string]any{"pay_later": true, "no_limit": true, "invoice_at": "delivered"})
	id, ref := w.order("later")
	w.accept(ref)
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/dispatched", nil)
	w.deliver(ref, 20)
	w.buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/not-all-came", map[string]any{"counts": []int{18}})
	agree(ref)
	total(ref, 5040000)
	agree(ref)
	total(ref, 5040000)
	w.give(200, map[string]any{"invoice_at": "accepted"})
	agree(ref)
	total(ref, 5040000)

	// Invoiced whole as it was accepted, invoices since raised on delivery:
	// what did not come still comes off.
	id, ref, _ = w.paidLater(0)
	w.give(200, map[string]any{"invoice_at": "delivered"})
	w.deliver(ref, 18)
	total(ref, 5040000)
	w.buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/not-all-came", map[string]any{"counts": []int{17}})
	agree(ref)
	total(ref, 4760000)

	// Delivered before its invoice was sent: off as it is.
	w.give(200, map[string]any{"invoice_at": "accepted"})
	_, ref = w.order("later")
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", nil)
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/dispatched", nil)
	w.deliver(ref, 18)
	total(ref, 5040000)
}

// An order paid as it was accepted, its payment undone with money for what
// did not come still to go: that came off, and a later count takes only the
// rest.
func TestMissingItemsAfterAPaymentUndone(t *testing.T) {
	w := newPayNowWorld(t, true)
	id, ref := w.paidAndSent()
	w.sv.SetBalance(w.sellerOwn, 0)
	w.deliver(ref, 18)
	inv, _ := w.invoice(ref)
	paid := w.seller.must(200, "GET", "/v1/invoices/"+inv, nil)["invoice"].(map[string]any)["payments"].([]any)[0].(map[string]any)["id"].(string)
	w.seller.must(200, "POST", "/v1/invoices/"+inv+"/payments/"+paid+"/undo", nil)
	drainLinked(t, w.world)
	w.buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/not-all-came", map[string]any{"counts": []int{17}})
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/agree", nil)
	drainLinked(t, w.world)
	b := w.theBill(w.seller.must(200, "GET", "/v1/invoices/"+inv, nil)["invoice"].(map[string]any)["number"].(string))
	w.check("17 of 20", b["amount_kobo"] == float64(4760000) && b["off_kobo"] == float64(840000), b)

	// Undone before it was delivered: owed for what came, though invoices
	// are raised on delivery.
	_, ref = w.paidAndSent()
	inv, _ = w.invoice(ref)
	paid = w.seller.must(200, "GET", "/v1/invoices/"+inv, nil)["invoice"].(map[string]any)["payments"].([]any)[0].(map[string]any)["id"].(string)
	w.seller.must(200, "POST", "/v1/invoices/"+inv+"/payments/"+paid+"/undo", nil)
	w.deliver(ref, 18)
	x := w.seller.must(200, "GET", "/v1/invoices/"+inv, nil)["invoice"].(map[string]any)
	w.check("what came is owed", x["total_kobo"] == float64(5040000) && x["due_kobo"] == float64(5040000), x)
}

// Part of a bill paid in cash and part from the wallet: the seller sends
// back only what was cash, and the rest goes by itself.
func TestMissingItemsPaidTwoWays(t *testing.T) {
	w := newPayNowWorld(t, true)
	id, ref, number := w.paidLater(5400000)
	inv, _ := w.invoice(ref)
	w.as(w.sellerID, func(ctx context.Context, tx pgx.Tx, seller uuid.UUID) error {
		_, err := w.srv.Invoices.CountPayment(ctx, tx, seller, inv, invoicing.PaymentIn{AmountKobo: 200000, PaymentID: "cash-2", How: "exact", By: "system:test"})
		return err
	})
	w.sv.SetBalance(w.sellerOwn, 0)
	had := w.sv.Balance(w.buyerOwn)
	w.deliver(ref, 18)
	r := backOf(w.sellers(ref))
	w.check("only the cash", r["status"] == "by_hand" && r["amount_kobo"] == float64(200000), r)
	w.seller.must(200, "POST", "/v1/storefront/orders/"+w.sellers(ref)["order_reference"].(string)+"/refunded", map[string]any{})
	drainLinked(t, w.world)
	r = backOf(w.sellers(ref))
	w.check("then the rest waits", r["status"] == "short" && r["amount_kobo"] == float64(360000), r)
	w.sv.SetBalance(w.sellerOwn, 100_000_000)
	w.exec(`UPDATE link_orders_due SET due_at = now() - interval '1 second' WHERE kind = 'refund'`)
	drainLinked(t, w.world)
	b := w.theBill(number)
	w.check("all back once", w.sv.Balance(w.buyerOwn) == had+360000 && b["back_kobo"] == float64(560000) && b["amount_kobo"] == float64(5040000) && b["status"] == "paid", b)
	w.check("the order", backOf(w.buyers(id))["status"] == "sent", w.buyers(id))
}

// An order to pay later from a business not let: its seller is told so
// before it accepts.
func TestPayLaterNotGivenIsSaid(t *testing.T) {
	w := newPayNowWorld(t, true)
	_, ref := w.notGiven(map[string]any{"pay_later": false})
	w.check("said", laterOf(w.sellers(ref))["not_given"] == true, w.sellers(ref))
	w.accept(ref)
	w.check("not once accepted", w.sellers(ref)["later"] == nil, w.sellers(ref))
}
