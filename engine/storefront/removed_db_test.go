package storefront_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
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

	// Everything given back item by item: a later full refund asks
	// nothing of Paystack (an amount of 0 would refund it all again).
	ref = w.twoLines("after_accept")
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET payment_ref = 'pay-3', paid_at = now(), paid_kobo = 300000, part_refunded_kobo = 300000,
		status = 'refund_due' WHERE reference = $1`, ref); err != nil {
		t.Fatal(err)
	}
	before = w.messages(ref)
	if o, err := w.orders.Refund(ctx, w.env.Tenant, ref, "user:ada"); err != nil || o.Status != "refunded" {
		t.Fatalf("nothing left to refund: %+v %v", o, err)
	}
	if len(w.pay.parts["pay-3"]) != 0 || w.pay.refunded["pay-3"] != 0 || w.messages(ref) != before {
		t.Fatalf("asked of Paystack, or told of ₦0: %v %v", w.pay.parts, w.pay.refunded)
	}
}

// A card part refund that fails is never taken for one made: refused,
// the owner sends it; not answered, the owner looks in Paystack first.
// Either way the customer is told the business sends it, and it can be
// marked sent; one Paystack is still making cannot.
func TestRemoveItemRefundFails(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	paid := func(payRef string) string {
		ref := w.twoLines("after_accept")
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET payment_ref = $2, paid_at = now(), paid_kobo = 300000 WHERE reference = $1`, ref, payRef); err != nil {
			t.Fatal(err)
		}
		return ref
	}
	one := func(ref string) storefront.PartRefund {
		t.Helper()
		var parts []storefront.PartRefund
		w.in(func(tx pgx.Tx) error {
			var err error
			parts, err = storefront.PartRefundsTx(ctx, tx, w.env.Tenant, ref)
			return err
		})
		if len(parts) != 1 {
			t.Fatalf("one record: %+v", parts)
		}
		return parts[0]
	}

	w.pay.refuse = "Transaction has a pending refund"
	ref := paid("pay-4")
	got, err := w.orders.RemoveItem(ctx, w.env.Tenant, ref, "1", "out", "user:ada")
	if err != nil || got.RefundHow != "card" || got.RefundFailed == "" {
		t.Fatalf("refused: %+v %v", got, err)
	}
	if x := one(ref); x.Status != "failed" || !strings.Contains(x.Note, "did not make the refund") {
		t.Fatalf("refused, recorded: %+v", x)
	}
	w.pay.refuse = ""

	w.pay.partErr = errors.New("paystack: timeout")
	ref = paid("pay-5")
	if _, err := w.orders.RemoveItem(ctx, w.env.Tenant, ref, "1", "out", "user:ada"); err != nil {
		t.Fatal(err)
	}
	x := one(ref)
	if x.Status != "failed" || !strings.Contains(x.Note, "may already be on its way") {
		t.Fatalf("no answer, recorded: %+v", x)
	}
	w.pay.partErr = nil
	if _, err := w.orders.MarkPartRefunded(ctx, w.env.Tenant, x.ID, "user:ada"); err != nil {
		t.Fatalf("marked after a look: %v", err)
	}

	// One Paystack is still making cannot be marked sent by hand.
	ref = paid("pay-6")
	id := uuid.New()
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO order_part_refunds (id, tenant_id, order_id, product_id, name, amount_kobo, how, status, created_by)
		SELECT $1, tenant_id, id, '1', 'Jollof rice', 200000, 'card', 'due', 'user:ada' FROM storefront_orders WHERE reference = $2`, id, ref); err != nil {
		t.Fatal(err)
	}
	if _, err := w.orders.MarkPartRefunded(ctx, w.env.Tenant, id, "user:ada"); !errors.Is(err, storefront.ErrDecision) {
		t.Fatalf("marked while Paystack makes it: %v", err)
	}
}

// An item is not taken off an order asked to be paid elsewhere at its
// old total: a balance still to pay, or an account number given for it.
// Taken off an accepted order, what it took of the stock goes back once.
func TestRemoveItemRefusesOtherPayments(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	ref := w.twoLines("on_delivery")
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET pay_to_kobo = 300000 WHERE reference = $1`, ref); err != nil {
		t.Fatal(err)
	}
	if _, err := w.orders.RemoveItem(ctx, w.env.Tenant, ref, "1", "out", "user:ada"); !errors.Is(err, storefront.ErrDecision) {
		t.Fatalf("a balance to pay: %v", err)
	}
	ref = w.twoLines("on_delivery")
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO customer_invoice_accounts (id, tenant_id, order_id, seq, kind, connector, connection, payment_id, amount_kobo, status, expires_at)
		SELECT $1, tenant_id, id, 1, 'transfer', 'paystack@1', 'main', $2, 300000, 'open', now() + interval '1 hour' FROM storefront_orders WHERE reference = $3`,
		uuid.New(), "acct-"+ref, ref); err != nil {
		t.Fatal(err)
	}
	if _, err := w.orders.RemoveItem(ctx, w.env.Tenant, ref, "1", "out", "user:ada"); !errors.Is(err, storefront.ErrDecision) {
		t.Fatalf("an account number to pay into: %v", err)
	}
}

// A size's or colour's sales count on its product, where its daily limit
// is set; every door reads its product's limit for it, and an order over
// it is checked again as it is recorded.
func TestDailyLimitOfSizes(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO storefront_catalogue (storefront_id, row_id, tenant_id, position, item) VALUES
		($1, 'parfait', $2, 90, '{"id":"parfait","name":"Parfait","available":true,"sizes":[{"id":"parfait-small","variant":{"Size":"Small"}},{"id":"parfait-large","variant":{"Size":"Large"}}]}')`,
		w.sf.ID, w.env.Tenant); err != nil {
		t.Fatal(err)
	}
	var keys map[string]string
	w.in(func(tx pgx.Tx) error {
		var err error
		keys, err = storefront.ProductKeysTx(ctx, tx, w.env.Tenant, []string{"parfait-small", "water"})
		return err
	})
	if keys["parfait-small"] != "parfait" || keys["water"] != "water" {
		t.Fatalf("keys: %v", keys)
	}
	send := func(id string, n int) string {
		ref := storefront.NewReference("ada-kitchen")
		key, hash := storefront.NewStatusKey()
		w.keys[ref] = key
		sub := storefront.Submission{Kind: "order", Customer: storefront.Customer{Name: "Bola", Phone: "+2348031234567"},
			Basket: []storefront.Line{{ID: id, Name: "Parfait", Quantity: n, PriceKobo: 100000, LineKobo: int64(n) * 100000}}, TotalKobo: int64(n) * 100000,
			Fulfilment: "pickup", Payment: "on_delivery", Channel: "direct", Submitted: time.Now(), StatusKey: key}
		ref = w.send(ref, hash, sub)
		if err := w.orders.Drain(ctx); err != nil {
			t.Fatal(err)
		}
		return ref
	}
	send("parfait-small", 1)
	var place string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM business_places WHERE tenant_id = $1 AND main`, w.env.Tenant).Scan(&place); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO product_kinds (tenant_id, product_id, kind) VALUES ($1, 'parfait', 'daily');
		`, w.env.Tenant); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO product_place_limits (tenant_id, product_id, place_id, daily_limit) VALUES ($1, 'parfait', $2, 3)`, w.env.Tenant, place); err != nil {
		t.Fatal(err)
	}
	send("parfait-large", 1)
	var sold int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT sold FROM product_days WHERE tenant_id = $1 AND product_id = 'parfait'`, w.env.Tenant).Scan(&sold); err != nil {
		t.Fatal(err)
	}
	if sold != 2 {
		t.Fatalf("both sizes on the product: %d", sold)
	}
	left := map[string]int64{}
	w.in(func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT product_id, sales_left FROM taskiem_product_left($1, '{parfait,parfait-small}')`, w.env.Tenant)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id string
			var n int64
			if err := rows.Scan(&id, &n); err != nil {
				return err
			}
			left[id] = n
		}
		return rows.Err()
	})
	if left["parfait"] != 1 || left["parfait-small"] != 1 {
		t.Fatalf("left by the product's limit: %v", left)
	}
	if o := w.order(send("parfait-small", 2)); o.Status != "cancelled" {
		t.Fatalf("over the product's limit, recorded: %s", o.Status)
	}
}
