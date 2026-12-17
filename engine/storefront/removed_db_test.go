package storefront_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// twoLines submits an order of 2 jollof rice (product 1, ₦2,000) and a
// bottle of water (product 2, ₦1,000), for pickup.
func (w *world) twoLines(payment string) string {
	w.t.Helper()
	ref := storefront.NewReference("ada-kitchen")
	key, hash := storefront.NewStatusKey()
	w.keys[ref] = key
	sub := storefront.Submission{Kind: "order", Customer: storefront.Customer{Name: "Bola", Phone: "+2348031234567", Email: "bola@example.com"},
		Basket: []storefront.Line{{ID: "1", Name: "Jollof rice", Quantity: 2, PriceKobo: 100000, LineKobo: 200000},
			{ID: "2", Name: "Water", Quantity: 1, PriceKobo: 100000, LineKobo: 100000}}, TotalKobo: 300000,
		Fulfilment: "pickup", Payment: payment, Channel: "direct", Submitted: time.Now(), StatusKey: key}
	ref = w.send(ref, hash, sub)
	if err := w.orders.Drain(context.Background()); err != nil {
		w.t.Fatal(err)
	}
	return ref
}

// An item taken off a paid order (phase 5, Remove it from all): the rest
// stays, the total drops, what was paid over goes back through Paystack
// (a card payment) or is owed by hand, each its own record, the customer
// told each time; a later full refund gives back only the rest.
func TestRemoveItem(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()

	// Paid by card: the difference back through Paystack.
	ref := w.twoLines("after_accept")
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET payment_ref = 'pay-2', paid_at = now(), paid_kobo = 300000 WHERE reference = $1`, ref); err != nil {
		t.Fatal(err)
	}
	before := w.messages(ref)
	got, err := w.orders.RemoveItem(ctx, w.env.Tenant, ref, "1", "out", "user:ada")
	if err != nil || got.Quantity != 2 || got.LessKobo != 200000 || got.TotalKobo != 100000 || got.RefundKobo != 200000 || got.RefundHow != "card" {
		t.Fatalf("taken off: %+v %v", got, err)
	}
	if !slices.Equal(w.pay.parts["pay-2"], []int64{200000}) {
		t.Fatalf("the part refund: %v", w.pay.parts)
	}
	o := w.order(ref)
	if len(o.Basket) != 1 || o.Basket[0].ID != "2" || o.TotalKobo != 100000 || o.PartRefundedKobo != 200000 || o.RefundKobo() != 100000 {
		t.Fatalf("the order: %+v", o)
	}
	if n := w.messages(ref); n != before+1 {
		t.Fatalf("the customer told: %d messages", n-before)
	}
	var parts []storefront.PartRefund
	w.in(func(tx pgx.Tx) error {
		parts, err = storefront.PartRefundsTx(ctx, tx, w.env.Tenant, ref)
		return err
	})
	if len(parts) != 1 || parts[0].Status != "refunded" || parts[0].AmountKobo != 200000 || parts[0].How != "card" {
		t.Fatalf("its record: %+v", parts)
	}
	if _, err := w.orders.RemoveItem(ctx, w.env.Tenant, ref, "1", "out", "user:ada"); !errors.Is(err, storefront.ErrNotOnOrder) {
		t.Fatalf("twice: %v", err)
	}
	if _, err := w.orders.RemoveItem(ctx, w.env.Tenant, ref, "2", "out", "user:ada"); !errors.Is(err, storefront.ErrWholeOrder) {
		t.Fatalf("the last item: %v", err)
	}
	// Declined later: the rest goes back, not the whole payment again.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET status = 'refund_due' WHERE reference = $1`, ref); err != nil {
		t.Fatal(err)
	}
	if o, err := w.orders.Refund(ctx, w.env.Tenant, ref, "user:ada"); err != nil || o.Status != "refunded" {
		t.Fatalf("the rest refunded: %+v %v", o, err)
	}
	if !slices.Equal(w.pay.parts["pay-2"], []int64{200000, 100000}) || w.pay.refunded["pay-2"] != 0 {
		t.Fatalf("the rest: %v %v", w.pay.parts, w.pay.refunded)
	}

	// Paid another way: owed by hand until the owner marks it sent.
	ref = w.twoLines("after_accept")
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET paid_at = now(), paid_kobo = 300000 WHERE reference = $1`, ref); err != nil {
		t.Fatal(err)
	}
	got, err = w.orders.RemoveItem(ctx, w.env.Tenant, ref, "2", "out", "user:ada")
	if err != nil || got.RefundKobo != 100000 || got.RefundHow != "hand" {
		t.Fatalf("by hand: %+v %v", got, err)
	}
	w.in(func(tx pgx.Tx) error {
		parts, err = storefront.PartRefundsTx(ctx, tx, w.env.Tenant, "")
		return err
	})
	if len(parts) != 1 || parts[0].Reference != ref || parts[0].Status != "due" {
		t.Fatalf("still to send: %+v", parts)
	}
	before = w.messages(ref)
	if x, err := w.orders.MarkPartRefunded(ctx, w.env.Tenant, parts[0].ID, "user:ada"); err != nil || x.Status != "refunded" {
		t.Fatalf("marked: %+v %v", x, err)
	}
	if x, err := w.orders.MarkPartRefunded(ctx, w.env.Tenant, parts[0].ID, "user:ada"); err != nil || x.Status != "refunded" {
		t.Fatalf("marked twice: %+v %v", x, err)
	}
	if n := w.messages(ref); n != before+1 {
		t.Fatalf("told once: %d", n-before)
	}

	// Not paid: the total drops, nothing goes back.
	ref = w.twoLines("on_delivery")
	if got, err := w.orders.RemoveItem(ctx, w.env.Tenant, ref, "1", "out", "user:ada"); err != nil || got.RefundKobo != 0 || got.TotalKobo != 100000 {
		t.Fatalf("unpaid: %+v %v", got, err)
	}
}
