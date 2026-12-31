package billing_test

import (
	"bytes"
	"context"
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

func (w *world) cancel(t *testing.T, tenant, id uuid.UUID, then *billing.Instead) (next *billing.Invoice, err error) {
	err = w.staff(t, tenant, func(tx pgx.Tx) (err error) {
		next, err = w.svc.CancelInvoiceTx(ctx, tx, tenant, id, then, "operator:op", map[string]any{"reason": "wrong plan"})
		return err
	})
	return next, err
}

// unpaidRenewal is a tenant whose trial ended with its invoice unpaid.
func (w *world) unpaidRenewal(t *testing.T) (uuid.UUID, billing.Invoice) {
	t.Helper()
	tenant := w.e.Tenant
	if err := w.svc.Ensure(ctx, tenant, "user:u1"); err != nil {
		t.Fatal(err)
	}
	w.clock.t = w.sub(t, tenant).TrialEnd.Add(time.Minute)
	if _, err := w.svc.Advance(ctx, tenant); err != nil {
		t.Fatal(err)
	}
	return tenant, w.invoices(t, tenant)[0]
}

// An invoice a business owes is never just dropped, which would leave it
// with a plan it cannot pay for: another takes its place, which it can pay,
// or its plan ends.
func TestStaffCancelAnInvoiceThatIsOwed(t *testing.T) {
	w := newWorld(t)
	tenant, in := w.unpaidRenewal(t)
	if _, err := w.cancel(t, tenant, in.ID, nil); !errors.Is(err, billing.ErrInvalid) {
		t.Fatalf("with nothing after it: %v", err)
	}
	if _, err := w.cancel(t, tenant, in.ID, &billing.Instead{Plan: "nope"}); !errors.Is(err, billing.ErrInvalid) {
		t.Fatalf("for a plan there is not: %v", err)
	}
	// Past its grace, it is paused.
	w.clock.t = w.clock.t.Add(8 * day)
	if _, err := w.svc.Advance(ctx, tenant); err != nil {
		t.Fatal(err)
	}
	if s := w.sub(t, tenant); s.Status != billing.StatusDegraded {
		t.Fatalf("status %s", s.Status)
	}
	next, err := w.cancel(t, tenant, in.ID, &billing.Instead{Plan: "starter", Interval: "monthly"})
	if err != nil || next.PlanID != "starter" || next.Meta["replaces"] != in.Number || !next.PeriodStart.Equal(in.PeriodStart) {
		t.Fatalf("replaced: %+v %v", next, err)
	}
	s := w.sub(t, tenant)
	if s.Status != billing.StatusPastDue || s.PlanID != "starter" || !s.PastDueSince.Equal(w.clock.t) || s.NextActionAt == nil {
		t.Fatalf("its plan: %+v", s)
	}
	if l := w.invoices(t, tenant); len(l) != 2 || l[0].Status != "open" || l[1].Status != "void" {
		t.Fatalf("invoices: %+v", l)
	}
	if _, err := w.cancel(t, tenant, in.ID, &billing.Instead{End: true}); !errors.Is(err, billing.ErrConflict) {
		t.Fatalf("cancelled twice: %v", err)
	}
	// It can be paid, and that puts the plan right.
	res, err := w.svc.Checkout(ctx, tenant, billing.CheckoutRequest{Email: "a@acme.test"}, "user:u1")
	if err != nil || res.Invoice.Number != next.Number {
		t.Fatalf("checkout: %+v %v", res, err)
	}
	// With the plan ended nothing is owed, and it can begin again.
	if _, err := w.cancel(t, tenant, next.ID, &billing.Instead{End: true}); err != nil {
		t.Fatal(err)
	}
	if s := w.sub(t, tenant); s.Status != billing.StatusCancelled || s.CancelAtPeriodEnd {
		t.Fatalf("ended: %+v", s)
	}
	again := w.checkoutAndPay(t, tenant, "starter")
	if s := w.sub(t, tenant); s.Status != billing.StatusActive {
		t.Fatalf("after it paid %s: %+v", again.Invoice.Number, s)
	}
	if n := w.auditCount(t, tenant, "billing.invoice.cancel"); n != 2 {
		t.Errorf("%d in its own log, want 2", n)
	}
}

// What was used beyond the plan, and a credit, go to the invoice that takes
// its place.
func TestTheInvoiceThatReplacesKeepsExtraUseAndCredit(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	if err := w.svc.Ensure(ctx, tenant, "user:u1"); err != nil {
		t.Fatal(err)
	}
	month := time.Date(w.clock.t.Year(), w.clock.t.Month(), 1, 0, 0, 0, 0, time.UTC)
	if _, err := w.e.DB.Admin.Exec(ctx, `INSERT INTO whatsapp_template_usage (tenant_id, month, category, sent, over_allowance) VALUES ($1, $2, 'utility', 100, 10)`, tenant, month); err != nil {
		t.Fatal(err)
	}
	if _, err := w.e.DB.Admin.Exec(ctx, `UPDATE subscriptions SET credit_kobo = 50000, trial_end = $2, period_end = $2, next_action_at = $2, created_at = $3 WHERE tenant_id = $1`, tenant, month.AddDate(0, 1, 2), month); err != nil {
		t.Fatal(err)
	}
	w.clock.t = month.AddDate(0, 1, 2).Add(time.Minute)
	if _, err := w.svc.Advance(ctx, tenant); err != nil {
		t.Fatal(err)
	}
	in := w.invoices(t, tenant)[0]
	kinds := func(in billing.Invoice) string {
		var k []string
		for _, l := range in.Lines {
			k = append(k, l.Kind)
		}
		return strings.Join(k, " ")
	}
	if kinds(in) != "plan whatsapp_overage credit" {
		t.Fatalf("lines: %s", kinds(in))
	}
	next, err := w.cancel(t, tenant, in.ID, &billing.Instead{Plan: "starter"})
	if err != nil || kinds(*next) != "plan whatsapp_overage credit" || next.Lines[1] != in.Lines[1] || next.Lines[2].AmountKobo != -50000 {
		t.Fatalf("the new one: %+v %v", next, err)
	}
	if s := w.sub(t, tenant); s.CreditKobo != 0 {
		t.Errorf("credit left: %d", s.CreditKobo)
	}
}

// One a business only began to pay is dropped and changes nothing else.
func TestStaffCancelAnInvoiceNobodyOwes(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	res, err := w.svc.Checkout(ctx, tenant, billing.CheckoutRequest{Plan: "starter", Email: "a@acme.test"}, "user:u1")
	if err != nil {
		t.Fatal(err)
	}
	was := *w.sub(t, tenant)
	if !res.Invoice.Begun() {
		t.Error("not one it began to pay")
	}
	if _, err := w.cancel(t, tenant, res.Invoice.ID, &billing.Instead{End: true}); !errors.Is(err, billing.ErrInvalid) {
		t.Fatalf("ending a plan by it: %v", err)
	}
	if _, err := w.cancel(t, tenant, res.Invoice.ID, nil); err != nil {
		t.Fatal(err)
	}
	if s := w.sub(t, tenant); s.Status != was.Status || s.PlanID != was.PlanID {
		t.Errorf("its plan changed: %+v", s)
	}
	paid := w.checkoutAndPay(t, tenant, "starter")
	if _, err := w.cancel(t, tenant, paid.Invoice.ID, nil); !errors.Is(err, billing.ErrConflict) {
		t.Errorf("a paid one: %v", err)
	}
}

// failMail is an email server that takes nothing until it is on.
type failMail struct {
	on  bool
	got [][]byte
	to  []string
}

func (m *failMail) Send(_ context.Context, _ string, to []string, msg []byte) error {
	if !m.on {
		return errors.New("refused")
	}
	m.got, m.to = append(m.got, msg), to
	return nil
}

// An invoice is emailed as a PDF, once however often it is clicked; one that
// did not go leaves no trace of having gone. It carries who it is from, as
// that stood when it was issued.
func TestStaffSendAnInvoiceAgain(t *testing.T) {
	w := newWorld(t)
	issuer := func(name string) {
		t.Helper()
		if err := db.InTenantTx(ctx, w.e.DB.App, []uuid.UUID{ops.PlatformChain}, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `SELECT taskiem_ops_invoice_issuer_set($1, '1 Marina, Lagos', '12345678-0001', '', 'operator:op')`, name)
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	issuer("Taskiem Limited")
	tenant, _ := w.unpaidRenewal(t)
	issuer("Another Limited")
	in := w.invoices(t, tenant)[0]
	if i := in.Issuer(); i == nil || i.Name != "Taskiem Limited" || i.TIN != "12345678-0001" {
		t.Fatalf("issued by %+v", i)
	}
	raw, err := in.PDF()
	if err != nil || !bytes.HasPrefix(raw, []byte("%PDF")) {
		t.Fatalf("pdf: %v", err)
	}
	mail := &failMail{}
	w.svc.Mailer, w.svc.From = mail, "billing@taskiem.test"
	send := func() (n int, err error) {
		err = w.staff(t, tenant, func(tx pgx.Tx) (err error) {
			n, err = w.svc.SendInvoiceTx(ctx, tx, tenant, in.ID, "operator:op", nil)
			return err
		})
		return n, err
	}
	if _, err := send(); !errors.Is(err, billing.ErrConflict) {
		t.Fatalf("with no email server: %v", err)
	}
	mail.on = true
	if _, err := send(); err == nil || !strings.Contains(err.Error(), "nobody in this business") {
		t.Fatalf("to nobody: %v", err)
	}
	if _, err := w.e.DB.Admin.Exec(ctx, `UPDATE subscriptions SET billing_email = 'finance@acme.test' WHERE tenant_id = $1`, tenant); err != nil {
		t.Fatal(err)
	}
	if n, err := send(); err != nil || n != len(mail.to) || n == 0 || len(mail.got) != 1 || !bytes.Contains(mail.got[0], []byte(in.Number+".pdf")) {
		t.Fatalf("sent to %d: %v, %d emails", n, err, len(mail.got))
	}
	if _, err := send(); !errors.Is(err, billing.ErrSentJustNow) {
		t.Fatalf("twice: %v", err)
	}
	w.clock.t = w.clock.t.Add(11 * time.Minute)
	if _, err := send(); err != nil || len(mail.got) != 2 {
		t.Fatalf("later: %v", err)
	}
}

func (w *world) auditCount(t *testing.T, tenant uuid.UUID, action string) (n int) {
	t.Helper()
	if err := w.e.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = $2`, tenant, action).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Credit given while an invoice is owed is still there once it is paid.
func TestCreditGivenBeforePayingStays(t *testing.T) {
	w := newWorld(t)
	tenant, in := w.unpaidRenewal(t)
	if _, err := w.e.DB.Admin.Exec(ctx, `UPDATE subscriptions SET credit_kobo = 70000 WHERE tenant_id = $1`, tenant); err != nil {
		t.Fatal(err)
	}
	res, err := w.svc.Checkout(ctx, tenant, billing.CheckoutRequest{Email: "a@acme.test"}, "user:u1")
	if err != nil || res.Invoice.Number != in.Number {
		t.Fatalf("checkout: %+v %v", res, err)
	}
	w.pay.pay(res.Reference, in.TotalKobo)
	body := chargeSuccess(res.Reference, in.TotalKobo)
	if err := w.svc.HandleWebhook(ctx, "paystack", signed(body), body); err != nil {
		t.Fatal(err)
	}
	if s := w.sub(t, tenant); s.Status != billing.StatusActive || s.CreditKobo != 70000 {
		t.Errorf("after paying: %s with %d", s.Status, s.CreditKobo)
	}
}
