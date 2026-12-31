package billing_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/moneywatch"
)

// paidWrong is a checkout paid with amount more (or less) than it asked for.
func (w *world) paidWrong(t *testing.T, tenant uuid.UUID, more int64) (billing.CheckoutResult, uuid.UUID) {
	t.Helper()
	res, err := w.svc.Checkout(ctx, tenant, billing.CheckoutRequest{Plan: "growth", Interval: "monthly", Email: "finance@acme.test"}, "user:u1")
	if err != nil {
		t.Fatal(err)
	}
	w.pay.pay(res.Reference, res.Invoice.TotalKobo+more)
	body := chargeSuccess(res.Reference, res.Invoice.TotalKobo)
	if err := w.svc.HandleWebhook(ctx, "paystack", signed(body), body); err != nil {
		t.Fatal(err)
	}
	return res, w.paymentID(t, res.Reference)
}

func (w *world) paymentID(t *testing.T, ref string) (id uuid.UUID) {
	t.Helper()
	if err := w.e.DB.Admin.QueryRow(ctx, `SELECT id FROM billing_payments WHERE reference = $1`, ref).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (w *world) in(t *testing.T, tenant uuid.UUID, fn func(tx pgx.Tx) error) error {
	t.Helper()
	return db.InTenantTx(ctx, w.e.DB.App, []uuid.UUID{tenant}, fn)
}

func (w *world) back(t *testing.T, tenant uuid.UUID, b billing.Back) (billing.PaymentBack, error) {
	t.Helper()
	b.Reason, b.AskedBy, b.ApprovedBy = "Paid twice", "a@taskiem.test", "operator:b@taskiem.test"
	var out billing.PaymentBack
	err := w.in(t, tenant, func(tx pgx.Tx) (err error) {
		out, _, err = w.svc.RefundTx(ctx, tx, tenant, b)
		return err
	})
	return out, err
}

func (w *world) paid(t *testing.T, tenant, id uuid.UUID) (p billing.Paid, refunds []billing.PaymentBack) {
	t.Helper()
	if err := w.in(t, tenant, func(tx pgx.Tx) (err error) {
		if p, err = billing.PaidByID(ctx, tx, tenant, id, false); err == nil {
			refunds, err = billing.RefundsOf(ctx, tx, tenant, id)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return p, refunds
}

func (w *world) send(t *testing.T) {
	t.Helper()
	if err := w.svc.SendRefunds(ctx); err != nil {
		t.Fatal(err)
	}
}

func (w *world) alarms(t *testing.T) (refs []string) {
	t.Helper()
	list, err := moneywatch.Open(ctx, w.e.DB.App)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range list {
		refs = append(refs, a.Ref)
	}
	return refs
}

// A wrong amount raises the alarm and is owed back whole; it goes once, and
// is followed until the payment company says it is done.
func TestAWrongAmountIsSentBack(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	res, id := w.paidWrong(t, tenant, -100_00)
	p, _ := w.paid(t, tenant, id)
	if want := res.Invoice.TotalKobo - 100_00; p.Status != "mismatch" || p.PaidKobo != want || p.OwedKobo != want || p.AppliedKobo != 0 {
		t.Fatalf("the payment: %+v", p)
	}
	if got := w.alarms(t); len(got) != 1 || got[0] != res.Reference {
		t.Fatalf("alarms: %v", got)
	}
	// Never more than was paid, over all its refunds.
	if _, err := w.back(t, tenant, billing.Back{Payment: id, AmountKobo: p.PaidKobo + 1}); !errors.Is(err, billing.ErrInvalid) {
		t.Fatalf("more than was paid: %v", err)
	}
	if _, err := w.back(t, tenant, billing.Back{Payment: id, AmountKobo: 50_00}); err != nil {
		t.Fatal(err)
	}
	w.clock.add(time.Second)
	if _, err := w.back(t, tenant, billing.Back{Payment: id, AmountKobo: p.PaidKobo}); !errors.Is(err, billing.ErrInvalid) {
		t.Fatalf("the whole after a part: %v", err)
	}
	if _, err := w.back(t, tenant, billing.Back{Payment: id, AmountKobo: p.PaidKobo - 50_00}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.back(t, tenant, billing.Back{Payment: id, AmountKobo: 1}); !errors.Is(err, billing.ErrConflict) {
		t.Fatalf("after all of it: %v", err)
	}
	w.send(t)
	w.send(t)
	if w.pay.calls["refund"] != 2 || len(w.pay.refunds) != 2 || w.pay.refunds[0]["of"] != res.Reference || w.pay.refunds[0]["amount"] != float64(50_00) {
		t.Fatalf("asked for %d times: %v", w.pay.calls["refund"], w.pay.refunds)
	}
	if _, r := w.paid(t, tenant, id); r[0].State != "sent" || r[1].State != "sent" || r[1].ProviderID != "100" {
		t.Fatalf("refunds: %+v", r)
	}
	w.pay.refunds[0]["status"], w.pay.refunds[1]["status"] = "processed", "failed"
	w.clock.add(2 * time.Hour)
	w.send(t)
	p, r := w.paid(t, tenant, id)
	if r[1].State != "done" || r[1].EndedAt == nil || r[0].State != "failed" || p.OwedKobo != p.PaidKobo-50_00 {
		t.Fatalf("how they ended: %+v %+v", p, r)
	}
	// The one that did not go is owed again, and an alarm says so.
	if got := w.alarms(t); len(got) != 2 || got[1] != res.Reference+"#"+r[0].ID.String() {
		t.Fatalf("alarms: %v", got)
	}
	w.clock.add(48 * time.Hour)
	w.send(t)
	if w.pay.calls["refund"] != 2 {
		t.Fatal("a refund that ended was asked for again")
	}
}

// A lost answer is looked up, never asked for again.
func TestARefundWhoseAnswerIsLost(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	_, id := w.paidWrong(t, tenant, 500_00)
	w.pay.refund = "lose"
	if _, err := w.back(t, tenant, billing.Back{Payment: id, AmountKobo: 100_00}); err != nil {
		t.Fatal(err)
	}
	w.send(t)
	if _, r := w.paid(t, tenant, id); r[0].State != "sending" {
		t.Fatalf("answer lost: %+v", r)
	}
	w.clock.add(6 * time.Minute)
	w.send(t)
	if _, r := w.paid(t, tenant, id); r[0].State != "sent" || r[0].ProviderID != "100" || w.pay.calls["refund"] != 1 {
		t.Fatalf("looked up: %+v, asked %d times", r, w.pay.calls["refund"])
	}
	// The company has never heard of the next one.
	w.pay.refund = "drop"
	b, err := w.back(t, tenant, billing.Back{Payment: id, AmountKobo: 200_00})
	if err != nil {
		t.Fatal(err)
	}
	w.send(t)
	w.clock.add(6 * time.Minute)
	w.send(t)
	p, r := w.paid(t, tenant, id)
	if r[0].State != "unknown" || p.RefundedKobo != 300_00 || w.pay.calls["refund"] != 2 {
		t.Fatalf("not found: %+v %+v", p, r)
	}
	if got := strings.Join(w.alarms(t), " "); !strings.Contains(got, b.ID.String()+"?") {
		t.Fatalf("alarms: %v", got)
	}
	// A person looked: it did not go.
	ended := func(refund uuid.UUID, went bool) error {
		return w.in(t, tenant, func(tx pgx.Tx) error {
			return w.svc.RefundEndedTx(ctx, tx, tenant, id, refund, went, "operator:b@taskiem.test", "Seen there")
		})
	}
	if err := ended(r[1].ID, true); !errors.Is(err, billing.ErrConflict) {
		t.Fatalf("one the company still answers for: %v", err)
	}
	if err := ended(b.ID, false); err != nil {
		t.Fatal(err)
	}
	if err := ended(b.ID, true); !errors.Is(err, billing.ErrConflict) {
		t.Fatalf("said twice: %v", err)
	}
	if p, r = w.paid(t, tenant, id); r[0].State != "failed" || r[0].EndedBy == "" || p.RefundedKobo != 100_00 {
		t.Fatalf("said by hand: %+v %+v", p, r)
	}
}

// Two processes at once: one asks, and the other does not take a refund still
// being asked for as one nobody knows.
func TestARefundIsSentByOneAtATime(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	_, id := w.paidWrong(t, tenant, 500_00)
	w.pay.refund = "drop"
	for range 5 {
		if _, err := w.back(t, tenant, billing.Back{Payment: id, AmountKobo: 100}); err != nil {
			t.Fatal(err)
		}
	}
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() {
			if err := w.svc.SendRefunds(ctx); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	_, r := w.paid(t, tenant, id)
	for _, x := range r {
		if x.State != "sending" {
			t.Errorf("a refund being asked for is %s", x.State)
		}
	}
	if w.pay.calls["refund"] != 5 {
		t.Errorf("5 refunds were asked for %d times", w.pay.calls["refund"])
	}
}

func TestARefusedRefund(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	_, id := w.paidWrong(t, tenant, 500_00)
	w.pay.refund = "refuse"
	if _, err := w.back(t, tenant, billing.Back{Payment: id, AmountKobo: 100_00}); err != nil {
		t.Fatal(err)
	}
	w.send(t)
	p, r := w.paid(t, tenant, id)
	if r[0].State != "failed" || !strings.Contains(r[0].Says, "Insufficient balance") || p.RefundedKobo != 0 || len(w.alarms(t)) != 2 {
		t.Fatalf("refused: %+v %+v %v", p, r, w.alarms(t))
	}
	// One sent by hand is written down, and asked of nobody.
	if b, err := w.back(t, tenant, billing.Back{Payment: id, AmountKobo: p.PaidKobo, ByHand: true}); err != nil || b.State != "done" {
		t.Fatalf("by hand: %+v %v", b, err)
	}
	w.send(t)
	if w.pay.calls["refund"] != 1 {
		t.Fatal("one sent by hand was asked for")
	}
	var seen []billing.SentBack
	if err := w.in(t, tenant, func(tx pgx.Tx) (err error) { seen, err = billing.SentBacks(ctx, tx, tenant); return err }); err != nil || len(seen) != 1 || !seen[0].Done || seen[0].AmountKobo != p.PaidKobo {
		t.Fatalf("what its business sees: %+v %v", seen, err)
	}
}

// Paying more can count as paid, and only the rest is owed back; paying
// less cannot, and money an invoice used never goes back this way.
func TestAPaymentOfTooMuchCounts(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	count := func(id uuid.UUID) error {
		return w.in(t, tenant, func(tx pgx.Tx) error {
			return w.svc.CountPaymentTx(ctx, tx, tenant, id, "operator:b@taskiem.test", nil)
		})
	}
	_, less := w.paidWrong(t, tenant, -1)
	if err := count(less); !errors.Is(err, billing.ErrConflict) {
		t.Fatalf("less than it asks for: %v", err)
	}
	res, id := w.paidWrong(t, tenant, 500_00)
	if err := count(id); err != nil {
		t.Fatal(err)
	}
	p, _ := w.paid(t, tenant, id)
	if s := w.sub(t, tenant); s.Status != billing.StatusActive || s.PlanID != "growth" || p.OwedKobo != 500_00 || p.AppliedKobo != res.Invoice.TotalKobo {
		t.Fatalf("counted: %+v %+v", s, p)
	}
	if err := count(id); !errors.Is(err, billing.ErrConflict) {
		t.Fatalf("counted twice: %v", err)
	}
	if _, err := w.back(t, tenant, billing.Back{Payment: id, AmountKobo: 500_01}); !errors.Is(err, billing.ErrInvalid) {
		t.Fatalf("more than the rest: %v", err)
	}
	if _, err := w.back(t, tenant, billing.Back{Payment: id, AmountKobo: 500_00}); err != nil {
		t.Fatal(err)
	}
	// A payment that was right has nothing to send back.
	w = newWorld(t)
	tenant = w.e.Tenant
	other := w.checkoutAndPay(t, tenant, "growth")
	if _, err := w.back(t, tenant, billing.Back{Payment: w.paymentID(t, other.Reference), AmountKobo: 100}); !errors.Is(err, billing.ErrConflict) {
		t.Fatalf("a right payment: %v", err)
	}
}

// Another currency than naira goes back by hand only.
func TestAnotherCurrencyGoesBackByHand(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	res, err := w.svc.Checkout(ctx, tenant, billing.CheckoutRequest{Plan: "growth", Interval: "monthly", Email: "finance@acme.test"}, "user:u1")
	if err != nil {
		t.Fatal(err)
	}
	w.pay.pay(res.Reference, res.Invoice.TotalKobo)
	w.pay.txns[res.Reference]["currency"] = "USD"
	body := chargeSuccess(res.Reference, res.Invoice.TotalKobo)
	if err := w.svc.HandleWebhook(ctx, "paystack", signed(body), body); err != nil {
		t.Fatal(err)
	}
	id := w.paymentID(t, res.Reference)
	p, _ := w.paid(t, tenant, id)
	if p.Currency != "USD" || p.OwedKobo != res.Invoice.TotalKobo {
		t.Fatalf("the payment: %+v", p)
	}
	if _, err := w.back(t, tenant, billing.Back{Payment: id, AmountKobo: 100}); !errors.Is(err, billing.ErrConflict) {
		t.Fatalf("by the company: %v", err)
	}
	if b, err := w.back(t, tenant, billing.Back{Payment: id, AmountKobo: 100, ByHand: true}); err != nil || b.Currency != "USD" {
		t.Fatalf("by hand: %+v %v", b, err)
	}
}

// Flutterwave takes naira, by its own id of the payment, and "completed" is
// not yet that the money is back.
func TestFlutterwaveRefunds(t *testing.T) {
	var asked map[string]any
	status := "completed"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		one := map[string]any{"id": 77, "status": status}
		switch r.Method + " " + r.URL.Path {
		case "POST /transactions/4411/refund":
			_ = json.NewDecoder(r.Body).Decode(&asked)
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": one})
		case "GET /refunds/77":
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": one})
		case "GET /refunds":
			list := []map[string]any{{"id": 5, "comment": "tkr-other", "status": "completed-mpgs"}}
			if r.URL.Query().Get("page") == "2" {
				list = []map[string]any{{"id": 77, "comment": "tkr-1", "status": status}}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": list, "meta": map[string]any{"page_info": map[string]any{"total_pages": 2}}})
		default:
			w.WriteHeader(400)
			_, _ = fmt.Fprint(w, `{"status":"error","message":"No transaction"}`)
		}
	}))
	defer srv.Close()
	f := &billing.Flutterwave{SecretKey: "x", BaseURL: srv.URL}
	in := billing.Refund{ProviderTxn: "4411", AmountKobo: 1500_50, Key: "tkr-1", At: time.Now()}
	got, err := f.Refund(ctx, in)
	if err != nil || got.State != "sent" || got.ID != "77" || asked["amount"] != 1500.5 || asked["comments"] != "tkr-1" {
		t.Fatalf("asked %v: %+v %v", asked, got, err)
	}
	if got, err = f.FindRefund(ctx, in); err != nil || got.ID != "77" {
		t.Fatalf("found by its name: %+v %v", got, err)
	}
	in.ID, status = "77", "completed-bank-transfer"
	if got, err = f.FindRefund(ctx, in); err != nil || got.State != "done" {
		t.Fatalf("done: %+v %v", got, err)
	}
	if _, err = f.FindRefund(ctx, billing.Refund{Key: "tkr-9", At: time.Now()}); !errors.Is(err, billing.ErrNotFound) {
		t.Fatalf("one it does not know: %v", err)
	}
	if _, err = f.Refund(ctx, billing.Refund{ProviderTxn: "1"}); !errors.Is(err, billing.ErrRefused) {
		t.Fatalf("refused: %v", err)
	}
}
