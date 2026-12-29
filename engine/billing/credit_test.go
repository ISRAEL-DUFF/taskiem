package billing_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/ops"
)

func (w *world) credit(t *testing.T, tenant uuid.UUID, g billing.Give) (c billing.Credit, err error) {
	t.Helper()
	g.Reason, g.AskedBy, g.ApprovedBy = "It was down", "a@taskiem.test", "operator:a@taskiem.test"
	err = w.in(t, tenant, func(tx pgx.Tx) (err error) {
		c, err = w.svc.GiveCreditTx(ctx, tx, tenant, g, nil)
		return err
	})
	return c, err
}

func (w *world) note(t *testing.T, tenant uuid.UUID, g billing.Give, byHand bool) (c billing.Credit, err error) {
	t.Helper()
	g.Reason, g.AskedBy, g.ApprovedBy = "It was down", "a@taskiem.test", "operator:b@taskiem.test"
	err = w.in(t, tenant, func(tx pgx.Tx) error {
		// The platform's transaction (taskiem_platform_check).
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_scope', $1, true)`, db.Scope(ops.PlatformChain, tenant)); err != nil {
			return err
		}
		c, _, err = w.svc.IssueNoteTx(ctx, tx, tenant, g, byHand)
		return err
	})
	return c, err
}

// noCard drops the saved card, so that the next invoice is left unpaid.
func (w *world) noCard(t *testing.T, tenant uuid.UUID) {
	t.Helper()
	if _, err := w.e.DB.Admin.Exec(ctx, `UPDATE subscriptions SET authorization_code = NULL WHERE tenant_id = $1`, tenant); err != nil {
		t.Fatal(err)
	}
}

// Credit staff give comes off the next invoice before its VAT, and never
// more than was paid.
func TestCreditComesOffTheNextInvoice(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	res := w.checkoutAndPay(t, tenant, "growth")
	in := w.invoices(t, tenant)[0]
	line := 0
	if _, err := w.credit(t, tenant, billing.Give{Invoice: in.ID, Line: &line, SubtotalKobo: in.SubtotalKobo + 1}); !errors.Is(err, billing.ErrInvalid) {
		t.Fatalf("more than was paid: %v", err)
	}
	c, err := w.credit(t, tenant, billing.Give{Invoice: in.ID, Line: &line, SubtotalKobo: 5_000_00})
	if err != nil {
		t.Fatal(err)
	}
	if c.VATKobo != 0 || c.Number != "" || !strings.HasPrefix(c.Description, "Part of: ") || w.sub(t, tenant).CreditKobo != 5_000_00 {
		t.Fatalf("credit: %+v", c)
	}
	// Never twice: what is left of the invoice, whichever way it is given.
	if _, err := w.note(t, tenant, billing.Give{Invoice: in.ID, SubtotalKobo: in.SubtotalKobo - 5_000_00 + 1}, false); !errors.Is(err, billing.ErrInvalid) {
		t.Fatalf("the same money twice: %v", err)
	}
	w.noCard(t, tenant)
	w.clock.t = w.sub(t, tenant).PeriodEnd.Add(time.Minute)
	if err := w.svc.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	next := w.invoices(t, tenant)[0]
	if next.ID == in.ID || next.SubtotalKobo != in.SubtotalKobo-5_000_00 || next.VATKobo != billing.VAT(next.SubtotalKobo, next.VATRateBP) || w.sub(t, tenant).CreditKobo != 0 {
		t.Fatalf("the next invoice: %+v", next)
	}
	// One not paid is cancelled instead.
	if _, err := w.credit(t, tenant, billing.Give{Invoice: next.ID, SubtotalKobo: 1}); !errors.Is(err, billing.ErrConflict) {
		t.Fatalf("credit for an unpaid invoice: %v", err)
	}
	// The first is as it was.
	if again := w.invoices(t, tenant)[1]; again.TotalKobo != res.Invoice.TotalKobo || again.Status != "paid" {
		t.Fatalf("the first invoice: %+v", again)
	}
}

// Credit given while a business is part-way through paying for a plan is
// still there once it has paid.
func TestCreditGivenDuringACheckoutStays(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	w.checkoutAndPay(t, tenant, "starter")
	in := w.invoices(t, tenant)[0]
	w.clock.t = w.clock.t.Add(time.Hour)
	up, err := w.svc.ChangePlan(ctx, tenant, "growth", "monthly", "user:u1")
	if err != nil || up.Invoice == nil {
		t.Fatalf("moving up: %+v %v", up, err)
	}
	w.clock.t = w.clock.t.Add(time.Minute)
	if _, err := w.credit(t, tenant, billing.Give{Invoice: in.ID, SubtotalKobo: 300_00}); err != nil {
		t.Fatal(err)
	}
	w.pay.pay(up.Reference, up.Invoice.TotalKobo)
	body := chargeSuccess(up.Reference, up.Invoice.TotalKobo)
	if err := w.svc.HandleWebhook(ctx, "paystack", signed(body), body); err != nil {
		t.Fatal(err)
	}
	if s := w.sub(t, tenant); s.PlanID != "growth" || s.CreditKobo != 300_00 {
		t.Fatalf("after it paid: %s, %d in credit", s.PlanID, s.CreditKobo)
	}
}

// A credit note has its own number and the invoice's VAT, sends its money
// back, and can never be changed.
func TestACreditNoteSendsMoneyBack(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	res := w.checkoutAndPay(t, tenant, "growth")
	in := w.invoices(t, tenant)[0]
	pay := w.paymentID(t, res.Reference)
	third := in.SubtotalKobo/3 + 1
	a, err := w.note(t, tenant, billing.Give{Invoice: in.ID, SubtotalKobo: third}, false)
	if err != nil {
		t.Fatal(err)
	}
	year := w.clock.Now().Add(time.Hour).Format("2006") // in Lagos
	if a.Number != "TKM-CN-"+year+"-000001" || a.VATKobo != billing.VAT(third, in.VATRateBP) || a.TotalKobo != a.SubtotalKobo+a.VATKobo {
		t.Fatalf("the note: %+v", a)
	}
	w.send(t)
	p, refunds := w.paid(t, tenant, pay)
	if len(refunds) != 1 || refunds[0].AmountKobo != a.TotalKobo || p.OwedKobo != 0 || p.AppliedKobo != in.TotalKobo-a.TotalKobo || len(w.pay.refunds) != 1 {
		t.Fatalf("its money: %+v %+v", p, refunds)
	}
	// The rest: together they are the invoice to the kobo, VAT and all.
	w.clock.t = w.clock.t.Add(time.Minute)
	b, err := w.note(t, tenant, billing.Give{Invoice: in.ID, SubtotalKobo: in.SubtotalKobo - third}, true)
	if err != nil {
		t.Fatal(err)
	}
	if b.Number != "TKM-CN-"+year+"-000002" || a.TotalKobo+b.TotalKobo != in.TotalKobo || a.VATKobo+b.VATKobo != in.VATKobo {
		t.Fatalf("both notes: %+v %+v, of %+v", a, b, in)
	}
	if _, err := w.note(t, tenant, billing.Give{Invoice: in.ID, SubtotalKobo: 1}, false); !errors.Is(err, billing.ErrConflict) {
		t.Fatalf("a third: %v", err)
	}
	// Each says how its money goes.
	for id, want := range map[uuid.UUID]string{a.ID: "a card can take up to 15 working days", b.ID: "We have sent you the money."} {
		before := w.mail.count(want)
		if err := w.svc.MailNote(ctx, tenant, id); err != nil || w.mail.count(want) != before+1 {
			t.Errorf("its email does not say %q (%v)", want, err)
		}
	}
	ov, err := w.svc.Overview(ctx, tenant)
	if err != nil || len(ov.CreditNotes) != 2 || ov.CreditNotes[1].Number != a.Number || ov.CreditNotes[0].Invoice != in.Number {
		t.Fatalf("its business sees: %+v %v", ov.CreditNotes, err)
	}
	if err := w.in(t, tenant, func(tx pgx.Tx) error {
		c, err := billing.CreditNoteByID(ctx, tx, tenant, a.ID)
		if err != nil {
			return err
		}
		raw, err := c.PDF()
		if err == nil && !bytes.HasPrefix(raw, []byte("%PDF")) {
			t.Errorf("PDF: %.20q", raw)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{`UPDATE billing_credits SET total_kobo = 1`, `DELETE FROM billing_credits`, `UPDATE billing_note_counters SET last = 0`} {
		if err := w.in(t, tenant, func(tx pgx.Tx) error { _, err := tx.Exec(ctx, q); return err }); err == nil {
			t.Errorf("%s: allowed", q)
		}
	}
}

// A credit note whose money did not go leaves it owed, to be sent again.
func TestACreditNotesRefundThatFails(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	res := w.checkoutAndPay(t, tenant, "growth")
	w.pay.refund = "refuse"
	c, err := w.note(t, tenant, billing.Give{Invoice: res.Invoice.ID, SubtotalKobo: 1_000_00}, false)
	if err != nil {
		t.Fatal(err)
	}
	w.send(t)
	if p, _ := w.paid(t, tenant, w.paymentID(t, res.Reference)); p.OwedKobo != c.TotalKobo {
		t.Fatalf("owed: %+v", p)
	}
	if got := w.alarms(t); len(got) != 1 {
		t.Fatalf("alarms: %v", got)
	}
}

// Extra use a business should not pay for is left out of the invoice that
// takes the place of one it has not paid.
func TestExtraUseIsLeftOut(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	w.checkoutAndPay(t, tenant, "growth")
	last := time.Date(w.clock.Now().Year(), w.clock.Now().Month(), 1, 0, 0, 0, 0, time.UTC)
	if _, err := w.e.DB.Admin.Exec(ctx, `INSERT INTO whatsapp_template_usage (tenant_id, month, category, sent, over_allowance)
		VALUES ($1, $2, 'marketing', 530, 30), ($1, $2, 'utility', 10, 10)`, tenant, last); err != nil {
		t.Fatal(err)
	}
	w.noCard(t, tenant)
	w.clock.t = w.sub(t, tenant).PeriodEnd.Add(time.Minute)
	if err := w.svc.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	in := w.invoices(t, tenant)[0]
	k := -1
	for i, l := range in.Lines {
		if l.Extra() && strings.Contains(l.Description, "marketing") {
			k = i
		}
	}
	if k < 1 {
		t.Fatalf("no extra use on %+v", in)
	}
	if _, err := w.cancel(t, tenant, in.ID, &billing.Instead{Plan: "growth", Interval: "monthly", Without: []int{0}}); !errors.Is(err, billing.ErrInvalid) {
		t.Fatalf("without the plan: %v", err)
	}
	next, err := w.cancel(t, tenant, in.ID, &billing.Instead{Plan: "growth", Interval: "monthly", Without: []int{k}})
	if err != nil {
		t.Fatal(err)
	}
	if next.SubtotalKobo != in.SubtotalKobo-in.Lines[k].AmountKobo || len(next.Lines) != len(in.Lines)-1 {
		t.Fatalf("its place: %+v", next)
	}
}

// Staff remind a business of what it has not paid, once a day at most,
// Taskiem's own reminders counted.
func TestStaffRemindABusiness(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	remind := func() (n int, err error) {
		err = w.in(t, tenant, func(tx pgx.Tx) (err error) {
			n, err = w.svc.RemindTx(ctx, tx, tenant, "operator:a@taskiem.test", nil)
			return err
		})
		return n, err
	}
	w.checkoutAndPay(t, tenant, "growth")
	if _, err := remind(); !errors.Is(err, billing.ErrConflict) {
		t.Fatalf("one that has paid: %v", err)
	}
	w.noCard(t, tenant)
	w.clock.t = w.sub(t, tenant).PeriodEnd.Add(time.Minute)
	if err := w.svc.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := remind(); !errors.Is(err, billing.ErrRemindedToday) {
		t.Fatalf("just after Taskiem's own: %v", err)
	}
	w.clock.t = w.clock.t.Add(26 * time.Hour)
	in := w.invoices(t, tenant)[0]
	if n, err := remind(); err != nil || n == 0 {
		t.Fatalf("a day later: %d %v", n, err)
	}
	if _, err := remind(); !errors.Is(err, billing.ErrRemindedToday) {
		t.Fatalf("again: %v", err)
	}
	var subject string
	var n int
	if err := w.e.DB.Admin.QueryRow(ctx, `SELECT subject, sent_n FROM billing_notices WHERE tenant_id = $1 AND kind = 'reminder'`, tenant).Scan(&subject, &n); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(subject, in.Number) || n == 0 {
		t.Fatalf("kept: %q to %d", subject, n)
	}
	if got := w.auditCount(t, tenant, "billing.remind"); got != 1 {
		t.Errorf("%d in its log", got)
	}
}

// settled pays a checkout at the provider, which tells us.
func (w *world) settled(t *testing.T, ref string, kobo int64) {
	t.Helper()
	w.pay.pay(ref, kobo)
	body := chargeSuccess(ref, kobo)
	if err := w.svc.HandleWebhook(ctx, "paystack", signed(body), body); err != nil {
		t.Fatal(err)
	}
}

// Moving up is paid only after the plan renewed, or ended: that invoice
// counted the time and credit of a period that is over. Its money goes
// back, and nothing changes.
func TestAnUpgradePaidAfterThePeriodGoesBack(t *testing.T) {
	for _, ends := range []bool{false, true} {
		w := newWorld(t)
		tenant := w.e.Tenant
		w.checkoutAndPay(t, tenant, "starter")
		w.noCard(t, tenant)
		in := w.invoices(t, tenant)[0]
		if _, err := w.credit(t, tenant, billing.Give{Invoice: in.ID, SubtotalKobo: 1000_00}); err != nil {
			t.Fatal(err)
		}
		up, err := w.svc.ChangePlan(ctx, tenant, "growth", "monthly", "user:u1")
		if err != nil || up.Reference == "" {
			t.Fatalf("moving up: %+v %v", up, err)
		}
		if ends {
			if _, err := w.svc.Cancel(ctx, tenant, false, "user:u1"); err != nil {
				t.Fatal(err)
			}
		}
		w.clock.t = w.sub(t, tenant).PeriodEnd.Add(time.Minute)
		if err := w.svc.Tick(ctx); err != nil {
			t.Fatal(err)
		}
		was := w.sub(t, tenant)
		w.settled(t, up.Reference, up.Invoice.TotalKobo)
		s := w.sub(t, tenant)
		if s.PlanID != "starter" || s.Status != was.Status || s.CreditKobo != was.CreditKobo || !s.PeriodStart.Equal(was.PeriodStart) || !s.PeriodEnd.Equal(was.PeriodEnd) {
			t.Errorf("ends %v: was %+v, is %+v", ends, was, s)
		}
		if refs := w.alarms(t); len(refs) != 1 || refs[0] != up.Reference {
			t.Errorf("ends %v: owed back: %v", ends, refs)
		}
	}
}

// What is paid for a closed business's plan goes back, whether or not its
// data is removed, and its unpaid invoice is dropped with it.
func TestAPaymentForAClosedBusinessGoesBack(t *testing.T) {
	w := newWorld(t)
	tenant, in := w.unpaidRenewal(t)
	w.noCard(t, tenant)
	if _, err := w.e.DB.Admin.Exec(ctx, `UPDATE subscriptions SET billing_email = 'finance@acme.test' WHERE tenant_id = $1`, tenant); err != nil {
		t.Fatal(err)
	}
	var refs []string
	for range 2 {
		res, err := w.svc.Checkout(ctx, tenant, billing.CheckoutRequest{Invoice: &in.ID}, "user:u1")
		if err != nil {
			t.Fatal(err)
		}
		refs = append(refs, res.Reference)
	}
	if _, err := w.e.DB.Admin.Exec(ctx, `INSERT INTO tenant_closings (tenant_id, reason, closed_by, was_suspended, remove_at, try_at) VALUES ($1, 'x', 'x', false, now() - interval '1 day', now() - interval '1 day')`, tenant); err != nil {
		t.Fatal(err)
	}
	w.settled(t, refs[0], in.TotalKobo)
	if s, now := w.sub(t, tenant), w.invoices(t, tenant)[0]; s.Status != billing.StatusPastDue || now.Status != "open" {
		t.Errorf("closed, then paid: %s, invoice %s", s.Status, now.Status)
	}
	if _, err := w.e.DB.App.Exec(ctx, `SELECT taskiem_closing_start(id) FROM (SELECT id FROM taskiem_closing_next()) x`); err != nil {
		t.Fatal(err)
	}
	if err := w.in(t, tenant, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `SELECT taskiem_closing_done($1)`, w.closing(t, tenant))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	w.settled(t, refs[1], in.TotalKobo)
	if s, now := w.sub(t, tenant), w.invoices(t, tenant)[0]; s.Status != billing.StatusCancelled || now.Status != "void" {
		t.Errorf("removed, then paid: %s, invoice %s", s.Status, now.Status)
	}
	if got := w.alarms(t); len(got) != 2 {
		t.Errorf("owed back: %v", got)
	}
}

func (w *world) closing(t *testing.T, tenant uuid.UUID) (id uuid.UUID) {
	t.Helper()
	if err := w.e.DB.Admin.QueryRow(ctx, `SELECT id FROM tenant_closings WHERE tenant_id = $1`, tenant).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// Numbers are of the year in Lagos, an hour before UTC's.
func TestNumbersAreOfTheYearInLagos(t *testing.T) {
	w := newWorld(t)
	w.clock.set(time.Date(2026, 12, 31, 23, 30, 0, 0, time.UTC))
	w.checkoutAndPay(t, w.e.Tenant, "growth")
	in := w.invoices(t, w.e.Tenant)[0]
	note, err := w.note(t, w.e.Tenant, billing.Give{Invoice: in.ID, SubtotalKobo: 100}, true)
	if err != nil || in.Number != "TKM-2027-000001" || note.Number != "TKM-CN-2027-000001" {
		t.Errorf("half past midnight on 1 January: %s, %s (%v)", in.Number, note.Number, err)
	}
}
