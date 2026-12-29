package api_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/stock"
)

// The awkward ends of an order to be paid now (docs/spec/business-links.md,
// "Paying for an order now"): each money movement once, neither side left
// with an order, a bill or an invoice that can never end.

// as runs fn in a business's own scope.
func (w *payNowWorld) as(tenant string, fn func(ctx context.Context, tx pgx.Tx, id uuid.UUID) error) {
	w.t.Helper()
	id := uuid.MustParse(tenant)
	if err := db.InTenantTx(context.Background(), w.env.DB.App, []uuid.UUID{id}, func(tx pgx.Tx) error { return fn(context.Background(), tx, id) }); err != nil {
		w.t.Fatal(err)
	}
}

// credit is money into the seller's bank, and its entry.
func (w *payNowWorld) credit(key string) uuid.UUID {
	w.t.Helper()
	var entry uuid.UUID
	amount, at := int64(5600000), time.Now()
	w.as(w.sellerID, func(ctx context.Context, tx pgx.Tx, seller uuid.UUID) error {
		var err error
		entry, _, err = w.env.Store.MoneyLog.RecordTx(ctx, tx, seller, moneylog.Entry{Direction: "in", Kind: "account_credit", Status: "settled", Channel: "bank",
			Reference: key, Event: "in", Source: "event", AmountKobo: &amount, OccurredAt: &at})
		return err
	})
	return entry
}

func (w *payNowWorld) invoice(ref string) (id, status string) {
	w.t.Helper()
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT i.id::text, i.status FROM customer_invoices i JOIN link_orders o ON o.invoice_id = i.id WHERE o.purchase_reference = $1`, ref).
		Scan(&id, &status); err != nil {
		w.t.Fatal(err)
	}
	return id, status
}

// byBank pays the order's invoice with money into the seller's bank.
func (w *payNowWorld) byBank(ref, key string) uuid.UUID {
	w.t.Helper()
	entry := w.credit(key)
	inv, _ := w.invoice(ref)
	w.as(w.sellerID, func(ctx context.Context, tx pgx.Tx, seller uuid.UUID) error {
		_, err := w.srv.Invoices.CountPayment(ctx, tx, seller, inv, invoicing.PaymentIn{AmountKobo: 5600000, PaymentID: key, How: "exact", By: "system:test", EntryID: &entry})
		return err
	})
	drainLinked(w.t, w.world)
	return entry
}

// mirrored puts the invoices' state with the buyer's bills, as the worker
// does.
func (w *payNowWorld) mirrored() {
	w.t.Helper()
	if _, err := w.srv.LinkMirrorTick(context.Background()); err != nil {
		w.t.Fatal(err)
	}
}

func (w *payNowWorld) left(entry uuid.UUID) int {
	w.t.Helper()
	return w.count(`SELECT taskiem_money_entry_left($1)`, entry)
}

// closed checks that both sides are done with an order never paid for.
func (w *payNowWorld) closed(what, id, ref string) {
	w.t.Helper()
	w.mirrored()
	o, p := w.sellers(ref), w.buyers(id)
	w.check(what+", the seller's", o["status"] == "cancelled", o)
	w.check(what+", the buyer's", p["status"] == "cancelled" && p["seller_status"] == "cancelled" && p["owed_kobo"] == float64(0), p)
	_, status := w.invoice(ref)
	w.check(what+": the invoice", status == "void", status)
	w.check(what+": the bill", w.count(`SELECT count(*) FROM bills WHERE purchase_id = $1 AND voided`, id) == 1, nil)
}

// A refund the seller sent itself takes the money out of its books as one
// sent by Taskiem does, and never goes a second time.
func TestOrderRefundedByHandOnce(t *testing.T) {
	w := newPayNowWorld(t, false)
	id, ref := w.order("now")
	w.accept(ref)
	entry := w.byBank(ref, "bank-1")
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/cancel", nil)
	drainLinked(t, w.world)
	var r links.OrderRefund
	w.as(w.sellerID, func(ctx context.Context, tx pgx.Tx, _ uuid.UUID) error {
		var refund uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT id FROM link_refunds WHERE entry_id = $1`, entry).Scan(&refund); err != nil {
			return err
		}
		var err error
		r, err = links.RefundTx(ctx, tx, refund)
		return err
	})
	queue := w.sellers(ref)["order_reference"].(string)
	w.seller.must(200, "POST", "/v1/storefront/orders/"+queue+"/refunded", map[string]any{})
	drainLinked(t, w.world)
	w.mirrored()
	_, status := w.invoice(ref)
	w.check("the invoice", status == "void", status)
	w.check("the bill", w.count(`SELECT count(*) FROM bills WHERE purchase_id = $1 AND voided`, id) == 1, w.bill(id))
	w.check("nothing left to count", w.left(entry) == 0, w.left(entry))
	w.check("out of its money", w.count(`SELECT count(*) FROM money_entries WHERE corrects = $1 AND direction = 'out' AND kind = 'refund' AND amount_kobo = 5600000 AND entered_by <> ''`, entry) == 1, nil)
	// The wallet's answer to an ask made before it was marked comes now.
	w.as(w.sellerID, func(ctx context.Context, tx pgx.Tx, _ uuid.UUID) error {
		news, err := links.HoldRefundTx(ctx, tx, r, stock.RefundShort, 100)
		w.check("no news", !news, news)
		return err
	})
	w.check("still sent, not due again", w.count(`SELECT count(*) FROM link_refunds r WHERE r.id = $1 AND r.status = 'sent' AND NOT EXISTS (SELECT 1 FROM link_orders_due d WHERE d.object_id = r.id)`, r.ID) == 1, nil)

	// Late money waiting to be sent back is offered to nothing else.
	_, ref = w.order("now")
	w.accept(ref)
	w.day(ref)
	entry = w.credit("bank-2")
	inv, _ := w.invoice(ref)
	late := func() {
		t.Helper()
		w.as(w.sellerID, func(ctx context.Context, tx pgx.Tx, seller uuid.UUID) error {
			back, err := links.LateMoneyTx(ctx, tx, seller, uuid.MustParse(inv), entry)
			w.check("goes back", back, back)
			return err
		})
		drainLinked(t, w.world)
	}
	late()
	late() // heard of twice
	w.check("one refund, by hand", w.count(`SELECT count(*) FROM link_refunds WHERE entry_id = $1 AND status = 'by_hand'`, entry) == 1, nil)
	w.check("not to match", w.left(entry) == 0 && w.count(`SELECT count(*) FROM money_match_state WHERE entry_id = $1 AND state = 'matched'`, entry) == 1, w.left(entry))
	w.seller.must(200, "POST", "/v1/storefront/orders/"+w.sellers(ref)["order_reference"].(string)+"/refunded", map[string]any{})
	w.check("given back", w.left(entry) == 0 && w.count(`SELECT count(*) FROM money_reversals WHERE entry_id = $1`, entry) == 1, w.left(entry))
}

// However an order is cancelled, its invoice and bill end with it; a
// payment undone while its refund waits leaves nothing payable.
func TestOrderToPayEndsByAnyPath(t *testing.T) {
	ctx := context.Background()
	w := newPayNowWorld(t, false)
	was := w.shelf()
	id, ref := w.order("now")
	w.accept(ref)
	queue := w.sellers(ref)["order_reference"].(string)
	if _, err := w.srv.Orders.Decide(ctx, uuid.MustParse(w.sellerID), queue, "cancel", "", "run:desk"); err != nil {
		t.Fatal(err)
	}
	drainLinked(t, w.world)
	w.closed("a workflow cancels", id, ref)
	w.check("its stock", w.shelf() == was, w.shelf())
	// Its stock, still on the worker's list, stays on the shelf.
	w.exec(`INSERT INTO link_orders_due (tenant_id, kind, object_id) SELECT tenant_id, 'stock', order_id FROM link_orders WHERE purchase_reference = $1 ON CONFLICT DO NOTHING`, ref)
	drainLinked(t, w.world)
	w.check("nothing taken for it later", w.shelf() == was, w.shelf())

	// Paid, cancelled, and the payment then found to be someone else's.
	id, ref = w.order("now")
	w.accept(ref)
	entry := w.byBank(ref, "bank-1")
	w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/cancel", nil)
	drainLinked(t, w.world)
	inv, _ := w.invoice(ref)
	w.as(w.sellerID, func(ctx context.Context, tx pgx.Tx, seller uuid.UUID) error {
		var part uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT id FROM customer_invoice_payments WHERE entry_id = $1 AND undoes IS NULL`, entry).Scan(&part); err != nil {
			return err
		}
		_, err := w.srv.Invoices.UndoPayment(ctx, tx, seller, inv, part, "user:test")
		return err
	})
	drainLinked(t, w.world)
	w.closed("the payment undone", id, ref)
	w.check("no refund, the money free", refundOf(w.buyers(id))["status"] == nil && w.left(entry) == 5600000, w.buyers(id))
	// It was for the order after all.
	w.as(w.sellerID, func(ctx context.Context, tx pgx.Tx, seller uuid.UUID) error {
		back, err := links.LateMoneyTx(ctx, tx, seller, uuid.MustParse(inv), entry)
		w.check("goes back again", back, back)
		return err
	})
	drainLinked(t, w.world)
	w.check("a refund again", refundOf(w.sellers(ref))["status"] == "by_hand", w.sellers(ref))
}

// A link ended, or a part of Taskiem turned off, while an order waits to
// be paid: either side can still cancel it, and it still ends by itself.
func TestOrderToPayEndsWithoutTheOther(t *testing.T) {
	w := newPayNowWorld(t, true)
	off := func(c *client, area string, on bool) {
		t.Helper()
		c.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{area: on, "storefront": on}, "confirm": true})
	}
	id, ref := w.order("now")
	w.accept(ref)
	off(w.seller, "orders", false)
	w.buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/cancel", nil)
	off(w.seller, "orders", true)
	drainLinked(t, w.world)
	w.closed("the seller's Orders off, the buyer cancels", id, ref)

	id, ref = w.order("now")
	w.accept(ref)
	off(w.seller, "orders", false)
	w.day(ref)
	off(w.seller, "orders", true)
	w.closed("the seller's Orders off, the day over", id, ref)

	// Paid now through a bill: not offered to a business without Money.
	now := func() any {
		return w.buyer.must(200, "GET", "/v1/supplier-prices/"+w.link+"/checkout", nil)["pay"].(map[string]any)["now"]
	}
	w.check("offered", now() == true, now())
	off(w.buyer, "money", false)
	w.check("not offered", now() == false, now())
	w.buyer.must(400, "POST", "/v1/supplier-prices/"+w.link+"/order", map[string]any{"pay": "now",
		"lines": []any{map[string]any{"seller_item_id": w.stocked, "quantity": 1, "item_id": w.item}}}, "Idempotency-Key", uuid.NewString())
	off(w.buyer, "money", true)

	// The link ended: the seller cancels one, the buyer the other, and one
	// waiting for someone's approval ends with its day.
	op := addMember(t, w.world, w.buyer, "op", "operator")
	a, aRef := w.order("now")
	b, bRef := w.order("now")
	c, cRef := w.order("now")
	for _, x := range []string{aRef, bRef, cRef} {
		w.accept(x)
	}
	op.must(202, "POST", "/v1/bills/"+w.bill(c)["id"].(string)+"/pay-now", nil, "Idempotency-Key", uuid.NewString())
	w.env.Drain(t)
	w.buyer.must(200, "POST", "/v1/links/"+w.link+"/end", nil)
	w.seller.must(200, "POST", "/v1/trade-orders/"+aRef+"/cancel", nil)
	drainLinked(t, w.world)
	w.closed("ended, the seller cancels", a, aRef)
	w.buyer.must(200, "POST", "/v1/stock/purchases/"+b+"/cancel", nil)
	w.check("ended, the buyer's own at once", w.buyers(b)["status"] == "cancelled", w.buyers(b))
	w.day(bRef)
	w.closed("ended, the buyer cancels", b, bRef)
	w.day(cRef)
	w.closed("ended, its approval withdrawn", c, cRef)
}

// "I have paid" holds an order until the seller says whether the money
// came: it is neither cancelled by itself nor by either side meanwhile.
func TestOrderSaidToBePaid(t *testing.T) {
	w := newPayNowWorld(t, true)
	said := func() (id, ref, claim, number string) {
		t.Helper()
		id, ref = w.order("now")
		w.accept(ref)
		w.buyer.must(200, "POST", "/v1/bills/"+w.bill(id)["id"].(string)+"/declare", map[string]any{"amount_kobo": 5600000, "how": "transfer"})
		inv, _ := w.invoice(ref)
		if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT c.id::text, i.number FROM payment_claims c JOIN customer_invoices i ON i.id = c.invoice_id WHERE i.id = $1`, inv).
			Scan(&claim, &number); err != nil {
			t.Fatal(err)
		}
		return id, ref, claim, number
	}
	id, ref, claim, number := said()
	w.day(ref)
	w.check("not cancelled", w.sellers(ref)["status"] == "awaiting_payment", w.sellers(ref))
	w.seller.must(409, "POST", "/v1/trade-orders/"+ref+"/cancel", nil)
	w.buyer.must(409, "POST", "/v1/stock/purchases/"+id+"/cancel", nil)
	w.seller.must(200, "POST", "/v1/invoices/"+number+"/claims/"+claim+"/confirm", map[string]any{"amount_kobo": 5600000, "how": "transfer"})
	drainLinked(t, w.world)
	w.check("paid", w.sellers(ref)["status"] == "accepted" && w.buyers(id)["seller_status"] == "accepted" && payOf(w.buyers(id))["paid_at"] != nil, w.sellers(ref))

	id, ref, claim, number = said()
	w.seller.must(200, "POST", "/v1/invoices/"+number+"/claims/"+claim+"/decline", map[string]any{})
	w.day(ref)
	w.closed("it never came", id, ref)
}

// An invoice still to be paid now is not changed; more charged after it was
// paid is a debt as any is.
func TestPaidOrderCharged(t *testing.T) {
	w := newPayNowWorld(t, true)
	id, ref := w.order("now")
	w.accept(ref)
	inv, _ := w.invoice(ref)
	more := map[string]any{"kind": "add", "description": "Extra packs", "amount_kobo": 500000, "reason": "Two more"}
	w.seller.must(409, "POST", "/v1/invoices/"+inv+"/amendments", more, "Idempotency-Key", "a")
	w.fromWallet(id)
	w.seller.must(201, "POST", "/v1/invoices/"+inv+"/amendments", more, "Idempotency-Key", "b")
	drainLinked(t, w.world)
	w.mirrored()
	_, status := w.invoice(ref)
	w.check("owed as any debt", status != "awaiting_payment" && status != "paid", status)
	bill := w.count(`SELECT count(*) FROM bills WHERE purchase_id = $1 AND pay_by IS NULL AND amount_kobo - paid_kobo = 500000`, id)
	w.check("the buyer owes it", bill == 1, w.bill(id))
}
