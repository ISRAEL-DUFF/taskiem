package dispatch_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/dispatch"
)

// payFor is a payment to a rider from Payments, confirmed for amount.
func (w *world) payFor(rider uuid.UUID, amount int64) uuid.UUID {
	w.t.Helper()
	ctx := context.Background()
	id := uuid.Must(uuid.NewV7())
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO payments (id, tenant_id, payee_title, bank_name, bank_code, account_sealed, last4, amount_kobo, purpose, status, prepared_by, rider_id)
		VALUES ($1, $2, 'A rider', 'Access Bank', '044', '{}', '6789', $3, 'delivery', 'sending', 'user:ada', $4)`, id, w.env.Tenant, amount, rider); err != nil {
		w.t.Fatal(err)
	}
	w.in(func(tx pgx.Tx) error { return w.d.TakeForPaymentTx(ctx, tx, w.env.Tenant, rider, id, amount) })
	return id
}

func (w *world) payEnds(id uuid.UUID, status string) {
	w.t.Helper()
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE payments SET status = $2 WHERE id = $1`, id, status); err != nil {
		w.t.Fatal(err)
	}
}

// A rider paid from Payments is not due the same deliveries again: not
// while the payment is on its way, nor once it is paid; one that failed or
// came back leaves them due.
func TestRiderPaidFromPayments(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	musa := w.rider("Musa", "+2348031110021", "Lekki")
	w.in(func(tx pgx.Tx) error {
		_, err := w.d.SetBankTx(ctx, tx, w.env.Tenant, musa.ID, dispatch.Bank{BankCode: "044", AccountNumber: "0123456789"}, "user:ada", "totp")
		return err
	})
	w.deliver(musa.ID, 100000, false)
	w.deliver(musa.ID, 150000, false)
	none := func(when string) {
		t.Helper()
		if l := w.lines(); len(l) != 0 {
			t.Fatalf("%s: %+v", when, l)
		}
		b, err := w.d.PrepareBatch(ctx, w.env.Tenant, uuid.New(), uuid.Nil)
		if err != nil || len(b.Payouts) != 0 {
			t.Fatalf("%s, Pay riders pays: %+v %v", when, b, err)
		}
	}
	due := func(when string, net int64) {
		t.Helper()
		if l := w.lines()["Musa"]; l.NetKobo != net {
			t.Fatalf("%s: %+v, want %d", when, l, net)
		}
	}

	// All of it, failed, then all of it, paid.
	p := w.payFor(musa.ID, 250000)
	none("on its way")
	var payout uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM rider_payouts WHERE payment_id = $1`, p).Scan(&payout); err != nil {
		t.Fatal(err)
	}
	w.in(func(tx pgx.Tx) error {
		if err := w.d.MarkNotPaidTx(ctx, tx, w.env.Tenant, payout, "user:ada"); !errors.Is(err, dispatch.ErrMove) {
			t.Errorf("marked not paid while it may yet pay: %v", err)
		}
		return nil
	})
	w.payEnds(p, "failed")
	due("failed", 250000)

	// Part of it: the rest is due, and only the rest is paid.
	p = w.payFor(musa.ID, 180000)
	due("part, on its way", 70000)
	w.payEnds(p, "paid")
	due("part, paid", 70000)
	b, err := w.d.PrepareBatch(ctx, w.env.Tenant, uuid.New(), uuid.Nil)
	if err != nil || len(b.Payouts) != 1 || b.TotalKobo != 70000 {
		t.Fatalf("the rest: %+v %v", b, err)
	}
	if _, _, err := w.d.FinishBatch(ctx, w.env.Tenant, b.ID, nil, true); err != nil {
		t.Fatal(err)
	}
	// Sent back by the bank: due again, all of it.
	w.payEnds(p, "reversed")
	due("sent back", 250000)

	// More than is due (a tip): all paid, nothing left over.
	p = w.payFor(musa.ID, 300000)
	w.payEnds(p, "paid")
	none("paid")
	// With nothing due a payment is extra: no payout is made of it.
	p = w.payFor(musa.ID, 50000)
	var n int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM rider_payouts WHERE payment_id = $1`, p).Scan(&n); err != nil || n != 0 {
		t.Fatalf("extra: %d %v", n, err)
	}

	// Prepared before another payout, confirmed after: said.
	old := uuid.Must(uuid.NewV7())
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO payments (id, tenant_id, payee_title, bank_name, bank_code, account_sealed, last4, amount_kobo, purpose, prepared_by, rider_id, created_at)
		VALUES ($1, $2, 'Musa', 'Access Bank', '044', '{}', '6789', 40000, 'delivery', 'user:ada', $3, now() - interval '1 hour')`, old, w.env.Tenant, musa.ID); err != nil {
		t.Fatal(err)
	}
	w.in(func(tx pgx.Tx) error {
		if yes, err := w.d.PaidSincePaymentTx(ctx, tx, w.env.Tenant, musa.ID, old); err != nil || !yes {
			t.Errorf("paid since: %v %v", yes, err)
		}
		return nil
	})
}

// The cash a rider owes is netted once, and stays netted when the money
// is sent back.
func TestRiderPaidFromPaymentsNetsCash(t *testing.T) {
	w := newWorld(t)
	musa := w.rider("Musa", "+2348031110022", "Lekki")
	w.deliver(musa.ID, 400000, false)
	w.deliver(musa.ID, 400000, true)
	m := w.lines()["Musa"]
	if m.OwedKobo <= 0 || m.NetKobo <= 0 {
		t.Fatalf("Musa: %+v", m)
	}
	p := w.payFor(musa.ID, m.NetKobo)
	w.payEnds(p, "paid")
	if l := w.lines(); len(l) != 0 {
		t.Fatalf("paid and netted: %+v", l)
	}
	w.payEnds(p, "reversed")
	if l := w.lines()["Musa"]; l.NetKobo != m.NetKobo || l.OwedKobo != 0 {
		t.Fatalf("sent back: %+v, want net %d", l, m.NetKobo)
	}
}
