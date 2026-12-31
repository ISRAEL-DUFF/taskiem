package storefront_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// An order whose customer pays only a deposit when ordering: the rest is
// still to pay (never said to be paid), can be recorded or matched at any
// time, and is asked for, with where to pay it, when the order is ready.
func TestTheRestAfterADeposit(t *testing.T) {
	ctx := context.Background()
	w := newMatchWorld(t)
	w.in(func(tx pgx.Tx) error {
		_, err := storefront.SaveAction(ctx, tx, w.env.Tenant, storefront.Action{Kind: "order", Enabled: true, Payment: "at_order",
			Options: storefront.ActionOptions{Pickup: true, DepositPercent: 30}})
		return err
	})
	place := func() (string, storefront.Order) {
		t.Helper()
		ref := storefront.NewReference("ada-kitchen")
		key, hash := storefront.NewStatusKey()
		w.keys[ref] = key
		w.send(ref, hash, storefront.Submission{Kind: "order", Customer: storefront.Customer{Name: "Bola", Phone: "+2348031234567"},
			Basket: []storefront.Line{{ID: "1", Name: "Cake", Quantity: 1, PriceKobo: 1000000, LineKobo: 1000000}}, TotalKobo: 1000000, DepositKobo: 300000,
			Fulfilment: "pickup", Payment: "at_order", Channel: "direct", Submitted: time.Now(), StatusKey: key})
		if err := w.orders.Drain(ctx); err != nil {
			t.Fatal(err)
		}
		o := w.order(ref)
		if o.AskedKobo() != 300000 || o.LeftKobo() != 0 {
			t.Fatalf("ordered: asked %d left %d %+v", o.AskedKobo(), o.LeftKobo(), o)
		}
		w.pay.pay(storefront.PaymentKey(o.ID))
		if err := w.orders.CheckPayments(ctx); err != nil {
			t.Fatal(err)
		}
		return ref, w.order(ref)
	}
	matchable := func(ref string) bool {
		t.Helper()
		found := false
		w.in(func(tx pgx.Tx) error {
			list, err := w.orders.Matchables(ctx, tx, w.env.Tenant, 0)
			for _, x := range list {
				found = found || x.Reference == ref
			}
			return err
		})
		return found
	}

	ref, o := place()
	if o.Status != "received" || o.PaidAt == nil || o.PaidKobo != 300000 || o.PaymentState() != "part_paid" || !o.RestOwed() || o.LeftKobo() != 700000 ||
		o.AskedKobo() != 700000 || !o.Matchable() || !matchable(ref) {
		t.Fatalf("the deposit paid: asked %d left %d matchable %v %+v", o.AskedKobo(), o.LeftKobo(), matchable(ref), o)
	}
	// Part of the rest in cash, then the rest of it: the order goes on as it
	// was, and then asks for nothing.
	cash := func(n string, kobo int64) {
		t.Helper()
		w.in(func(tx pgx.Tx) error {
			id, _, err := w.log.RecordTx(ctx, tx, w.env.Tenant, moneylog.Entry{Direction: "in", Kind: "cash", Status: "settled", Channel: "cash", Reference: n, AmountKobo: &kobo, Source: "entered"})
			if err != nil {
				return err
			}
			c, err := w.orders.CountPayment(ctx, tx, w.env.Tenant, ref, storefront.PaymentIn{EntryID: &id, AmountKobo: kobo, How: "manual", By: "user:ada"})
			if err == nil && (c.Became || c.Step) {
				t.Errorf("the rest moved the order: %+v", c)
			}
			return err
		})
	}
	cash("CASH-1", 200000)
	if o = w.order(ref); o.Status != "received" || o.LeftKobo() != 500000 {
		t.Fatalf("part of the rest: %+v", o)
	}
	cash("CASH-2", 500000)
	if o = w.order(ref); o.LeftKobo() != 0 || o.AskedKobo() != 0 || o.PaymentState() != "paid" || o.Matchable() || matchable(ref) {
		t.Fatalf("all of it: %+v", o)
	}

	// Another, asked for when it is ready, and paid on its page.
	ref, _ = place()
	if _, err := w.orders.Decide(ctx, w.env.Tenant, ref, "accept", "", "user:ada"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := w.orders.NotifyStep(ctx, w.env.Tenant, ref, storefront.StepReady, "Your order "+ref+" is ready.", "", "ready:"+ref); err != nil {
			t.Fatal(err)
		}
	}
	o = w.order(ref)
	if o.PayToKobo == nil || o.PaySeq != 1 || o.AskedKobo() != 700000 || o.LeftKobo() != 700000 || o.PaymentURL == "" || o.Status != "accepted" {
		t.Fatalf("asked when ready: %+v", o)
	}
	asked := w.pay.created[storefront.PaymentKey(o.ID)+"_1"]
	if asked.AmountKobo != 700000 {
		t.Fatalf("the page asks %+v", asked)
	}
	if n := w.count(`SELECT count(*) FROM platform_messages WHERE dedup_key LIKE '%ready:'||$1||'%'`, ref); n != 1 {
		t.Errorf("told %d times", n)
	}
	w.pay.pay(storefront.PaymentKey(o.ID) + "_1")
	if err := w.orders.CheckPayments(ctx); err != nil {
		t.Fatal(err)
	}
	if o = w.order(ref); o.PaidKobo != 1000000 || o.LeftKobo() != 0 || o.PaymentState() != "paid" || o.Status != "accepted" {
		t.Fatalf("the rest paid: %+v", o)
	}
	// Two payments: given back by hand, never one of them as if it were all.
	if !strings.Contains(o.PaidBy, "card") {
		t.Fatalf("paid by %q", o.PaidBy)
	}
}

// An order whose money cannot be taken (no Paystack, no wallet) is said to
// its customer and closed at once: never a payment page that does not come.
func TestNoWayToPay(t *testing.T) {
	ctx := context.Background()
	w := newMatchWorld(t)
	takes := false
	w.orders.TakesMoney = func(context.Context, pgx.Tx, string) (bool, error) { return takes, nil }
	w.in(func(tx pgx.Tx) error {
		_, err := storefront.SaveAction(ctx, tx, w.env.Tenant, storefront.Action{Kind: "order", Enabled: true, Payment: "at_order", Options: storefront.ActionOptions{Pickup: true}})
		return err
	})
	ref := w.submit("order", "at_order", 500000)
	if err := w.orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	o := w.order(ref)
	if o.Status != "cancelled" || o.Note == "" || o.PaymentURL != "" || o.Matchable() {
		t.Fatalf("no way to pay: %+v", o)
	}
	if n := w.count(`SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'storefront.order_no_way_to_pay' AND target = $2`, w.env.Tenant, ref); n != 1 {
		t.Fatalf("%d notes of it", n)
	}
	if n := w.count(`SELECT count(*) FROM alerts WHERE tenant_id = $1 AND title = $2`, w.env.Tenant, ref+" was cancelled: your customer had no way to pay"); n != 1 {
		t.Fatalf("the business told %d times", n)
	}
	takes = true
	ref = w.submit("order", "at_order", 500000)
	if err := w.orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	if o = w.order(ref); o.Status != "awaiting_payment" || o.PaymentURL == "" {
		t.Fatalf("with a way: %+v", o)
	}
	// Not paid in its time: closed, and its customer told, once.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET expires_at = now() - interval '1 minute' WHERE reference = $1`, ref); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := w.orders.CheckPayments(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if o = w.order(ref); o.Status != "expired" {
		t.Fatalf("unpaid: %+v", o)
	}
	closed := 0
	for _, s := range w.texts() {
		if strings.Contains(s, ref+" was not paid in time, so it is closed") {
			closed++
		}
	}
	if closed != 1 {
		t.Fatalf("told it closed %d times: %q", closed, w.texts())
	}
}
