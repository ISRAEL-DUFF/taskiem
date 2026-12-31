package api_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
)

// paidAndSent places an order of 20 packs (₦56,000), paid from the buyer's
// wallet and on its way.
func (w *payNowWorld) paidAndSent() (id, ref string) {
	w.t.Helper()
	id, ref = w.order("now")
	w.accept(ref)
	w.fromWallet(id)
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/dispatched", nil)
	w.srv.WaitBackground()
	return id, ref
}

func (w *payNowWorld) deliver(ref string, n int) {
	w.t.Helper()
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/delivered", map[string]any{"delivered": []int{n}})
	drainLinked(w.t, w.world)
}

// Not all of a paid order came: once the seller said so itself, or agreed
// the buyer's count, the money for the rest goes back by itself, the order
// stands delivered, and both books are right.
func TestMissingItemsRefunded(t *testing.T) {
	w := newPayNowWorld(t, true)
	id, ref := w.paidAndSent()
	had := w.sv.Balance(w.buyerOwn)
	if _, err := w.srv.TellReceipts(context.Background()); err != nil {
		t.Fatal(err)
	}

	// The seller delivered 18 of 20: ₦5,600 goes back.
	w.deliver(ref, 18)
	o, p := w.sellers(ref), w.buyers(id)
	for side, x := range map[string]map[string]any{"the seller's": o, "the buyer's": p} {
		r := refundOf(x)
		w.check(side, r["status"] == "sent" && r["amount_kobo"] == float64(560000) && r["missing"] == true && r["sent_at"] != nil, x)
	}
	w.check("still delivered and paid", o["status"] == "delivered" && p["seller_status"] == "delivered" && payOf(o)["paid_at"] != nil && payOf(o)["how"] == "now", o)
	w.check("the wallet", w.sv.Balance(w.buyerOwn) == had+560000, w.sv.Balance(w.buyerOwn))
	b := w.bill(id)
	w.check("the bill is paid, and less", b["status"] == "paid" && b["amount_kobo"] == float64(5040000) && b["paid_kobo"] == float64(5040000) && b["due_kobo"] == float64(0) &&
		(b["uncounted_kobo"] == nil || b["uncounted_kobo"] == float64(0)), b)
	inv := w.seller.must(200, "GET", "/v1/invoices/"+o["invoice_id"].(string), nil)["invoice"].(map[string]any)
	w.check("the invoice", inv["status"] == "paid" && inv["total_kobo"] == float64(5040000) && inv["paid_kobo"] == float64(5040000), inv)
	w.check("the seller's lines", w.count(`SELECT count(*) FROM money_entries e JOIN money_match_state m ON m.entry_id = e.id
		WHERE e.tenant_id = $1 AND e.direction = 'in' AND m.state = 'matched' AND taskiem_money_entry_left(e.id) = 0`, w.sellerID) == 1 &&
		w.count(`SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND direction = 'out' AND kind = 'refund' AND amount_kobo = 560000`, w.sellerID) == 1, nil)
	w.check("the buyer's line back", w.count(`SELECT count(*) FROM money_entries e JOIN money_match_state m ON m.entry_id = e.id
		WHERE e.tenant_id = $1 AND e.direction = 'in' AND e.amount_kobo = 560000 AND m.state NOT IN ('unmatched', 'suggested')`, w.buyerID) == 1, nil)
	cards := w.cards(w.buyer, "purchase")
	w.check("the buyer's slips", refundOf(cards["delivered"])["missing"] == true && refundOf(cards["refunded"])["status"] == "sent", cards)
	w.check("the seller's slip", w.cards(w.seller, "order")["refunded"] != nil, w.cards(w.seller, "order"))
	if _, err := w.srv.TellReceipts(context.Background()); err != nil {
		t.Fatal(err)
	}
	w.check("no more receipt slips", w.count(`SELECT count(*) FROM link_messages WHERE tenant_id = $1 AND card->>'doc' = 'receipt'`, w.buyerID) == 1, nil)
	w.check("one receipt stands", w.count(`SELECT count(*) FROM customer_receipts WHERE tenant_id = $1 AND voided_at IS NULL AND amount_kobo = 5040000`, w.sellerID) == 1, nil)

	// The buyer counts 15 of the 18: nothing until the seller agrees, then
	// the rest, and never the same twice.
	w.buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/not-all-came", map[string]any{"counts": []int{15}})
	drainLinked(t, w.world)
	w.check("nothing before the seller agrees", w.sv.Balance(w.buyerOwn) == had+560000, w.sv.Balance(w.buyerOwn))
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/agree", nil)
	drainLinked(t, w.world)
	w.check("the rest, once", w.sv.Balance(w.buyerOwn) == had+1400000, w.sv.Balance(w.buyerOwn))
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/agree", nil)
	drainLinked(t, w.world)
	w.mirrored()
	b = w.bill(id)
	w.check("not twice", w.sv.Balance(w.buyerOwn) == had+1400000 && b["status"] == "paid" && b["amount_kobo"] == float64(4200000), []any{w.sv.Balance(w.buyerOwn), b})
	w.check("all that went", refundOf(w.buyers(id))["amount_kobo"] == float64(1400000), w.buyers(id))
	w.check("the agreed slip says it", refundOf(w.cards(w.buyer, "purchase")["agree"])["missing"] == true, w.cards(w.buyer, "purchase"))
	w.check("owing nothing", w.buyers(id)["owed_kobo"] == float64(0), w.buyers(id))
	w.check("books square", w.sv.Balance(w.sellerOwn) >= 0, nil)

	// All of it came: nothing goes back.
	id, ref = w.paidAndSent()
	n := len(w.sv.Transfers())
	w.deliver(ref, 20)
	w.check("nothing back", w.buyers(id)["pay"].(map[string]any)["refund"] == nil && len(w.sv.Transfers()) == n, w.buyers(id))

	// None of it came, as the seller agrees: everything goes back and the
	// bill is void.
	w.buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/not-all-came", map[string]any{"counts": []int{0}})
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/agree", nil)
	drainLinked(t, w.world)
	w.mirrored()
	w.check("everything", refundOf(w.buyers(id))["amount_kobo"] == float64(5600000) && refundOf(w.buyers(id))["status"] == "sent", w.buyers(id))
	_, status := w.invoice(ref)
	w.check("nothing charged", status == "void" && w.count(`SELECT count(*) FROM bills WHERE purchase_id = $1 AND voided`, id) == 1, status)
}

// Too little in the seller's wallet, the money for what did not come waits
// for more and goes by itself; the order is among those needing the seller.
func TestMissingItemsRefundWaits(t *testing.T) {
	w := newPayNowWorld(t, true)
	id, ref := w.paidAndSent()
	w.sv.SetBalance(w.sellerOwn, 60000)
	w.deliver(ref, 18)
	w.check("short", refundOf(w.sellers(ref))["status"] == "short" && refundOf(w.sellers(ref))["short_kobo"] == float64(500000), w.sellers(ref))
	w.check("on its way, for the buyer", refundOf(w.buyers(id))["status"] == "due", w.buyers(id))
	short := w.cards(w.seller, "order")["refund_short"]
	w.check("the seller's slip", refundOf(short)["missing"] == true && refundOf(short)["short_kobo"] == float64(500000), short)
	w.check("among those needing it", len(w.seller.must(200, "GET", "/v1/trade-orders?open=true", nil)["orders"].([]any)) == 1, nil)
	w.check("paid meanwhile", w.bill(id)["status"] == "paid" && w.sellers(ref)["status"] == "delivered", w.bill(id))
	w.sv.SetBalance(w.sellerOwn, 560000)
	w.exec(`UPDATE link_orders_due SET due_at = now() - interval '1 second' WHERE kind = 'refund'`)
	drainLinked(t, w.world)
	w.check("gone by itself", refundOf(w.buyers(id))["status"] == "sent" && w.sv.Balance(w.sellerOwn) == 0, w.buyers(id))
	w.check("done", len(w.seller.must(200, "GET", "/v1/trade-orders?open=true", nil)["orders"].([]any)) == 0, nil)
}

// With no wallet to send it from, the seller sends the money for what did
// not come itself, and says so once; an order that waits for no refund
// takes no such word.
func TestMissingItemsRefundedByHand(t *testing.T) {
	w := newPayNowWorld(t, false)
	id, ref := w.order("now")
	w.accept(ref)
	entry := w.byBank(ref, "bank-1")
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/dispatched", nil)
	w.deliver(ref, 18)
	w.check("by hand", refundOf(w.sellers(ref))["status"] == "by_hand" && refundOf(w.buyers(id))["status"] == "by_hand" && refundOf(w.buyers(id))["missing"] == true, w.sellers(ref))
	w.check("the seller is asked", w.cards(w.seller, "order")["refund_to_send"] != nil, w.cards(w.seller, "order"))
	queue := w.sellers(ref)["order_reference"].(string)
	w.seller.must(200, "POST", "/v1/storefront/orders/"+queue+"/refunded", map[string]any{})
	drainLinked(t, w.world)
	w.mirrored()
	o, p := w.sellers(ref), w.buyers(id)
	w.check("sent", refundOf(o)["status"] == "sent" && refundOf(p)["status"] == "sent" && refundOf(p)["by_hand"] == true, p)
	w.check("still delivered", o["status"] == "delivered" && o["order_status"] == "completed" && p["seller_status"] == "delivered", o)
	b := w.bill(id)
	w.check("the bill", b["status"] == "paid" && b["amount_kobo"] == float64(5040000) && b["due_kobo"] == float64(0), b)
	w.check("out of its money, none left to count", w.count(`SELECT count(*) FROM money_entries WHERE corrects = $1 AND direction = 'out' AND amount_kobo = 560000`, entry) == 1 && w.left(entry) == 0, w.left(entry))
	w.seller.must(409, "POST", "/v1/storefront/orders/"+queue+"/refunded", map[string]any{})
}

// A payment only recorded (cash, no money of the log's) is the seller's to
// give back.
func TestMissingItemsOfARecordedPayment(t *testing.T) {
	w := newPayNowWorld(t, true)
	id, ref := w.order("now")
	w.accept(ref)
	inv, _ := w.invoice(ref)
	w.as(w.sellerID, func(ctx context.Context, tx pgx.Tx, seller uuid.UUID) error {
		_, err := w.srv.Invoices.CountPayment(ctx, tx, seller, inv, invoicing.PaymentIn{AmountKobo: 5600000, PaymentID: "cash-1", How: "exact", By: "system:test"})
		return err
	})
	drainLinked(t, w.world)
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/dispatched", nil)
	w.deliver(ref, 18)
	w.check("by hand", refundOf(w.sellers(ref))["status"] == "by_hand", w.sellers(ref))
	w.check("the seller is asked", w.cards(w.seller, "order")["refund_to_send"] != nil, w.cards(w.seller, "order"))
	w.seller.must(200, "POST", "/v1/storefront/orders/"+w.sellers(ref)["order_reference"].(string)+"/refunded", map[string]any{})
	drainLinked(t, w.world)
	w.mirrored()
	b := w.bill(id)
	w.check("the bill", b["status"] == "paid" && b["amount_kobo"] == float64(5040000) && b["paid_kobo"] == float64(5040000), b)
	w.check("sent", refundOf(w.buyers(id))["status"] == "sent" && payOf(w.buyers(id))["how"] == "now", w.buyers(id))
}

// The payment of a delivered order is undone (it was another's) before the
// money for what did not come went back: none goes, and what did come is
// owed.
func TestMissingItemsOfAPaymentUndone(t *testing.T) {
	w := newPayNowWorld(t, true)
	id, ref := w.paidAndSent()
	w.sv.SetBalance(w.sellerOwn, 0)
	w.deliver(ref, 18)
	w.check("short", refundOf(w.sellers(ref))["status"] == "short", w.sellers(ref))
	inv, _ := w.invoice(ref)
	paid := w.seller.must(200, "GET", "/v1/invoices/"+inv, nil)["invoice"].(map[string]any)["payments"].([]any)[0].(map[string]any)["id"].(string)
	w.seller.must(200, "POST", "/v1/invoices/"+inv+"/payments/"+paid+"/undo", nil)
	drainLinked(t, w.world)
	w.mirrored()
	x := w.seller.must(200, "GET", "/v1/invoices/"+inv, nil)["invoice"].(map[string]any)
	w.check("what came is owed", x["total_kobo"] == float64(5040000) && x["due_kobo"] == float64(5040000) && x["status"] == "sent", x)
	w.check("nothing goes back", payOf(w.sellers(ref))["refund"] == nil && payOf(w.buyers(id))["refund"] == nil, []any{w.sellers(ref), w.buyers(id)})
	w.check("the bill", w.count(`SELECT count(*) FROM bills WHERE purchase_id = $1 AND NOT voided AND amount_kobo - paid_kobo = 5040000`, id) == 1, nil)
	w.sv.SetBalance(w.sellerOwn, 100_000_000)
	w.exec(`UPDATE link_orders_due SET due_at = now() - interval '1 second' WHERE kind = 'refund'`)
	drainLinked(t, w.world)
	w.check("nor later", w.count(`SELECT count(*) FROM link_refunds WHERE status <> 'void'`) == 0 && w.sv.Balance(w.sellerOwn) == 100_000_000, nil)
}
