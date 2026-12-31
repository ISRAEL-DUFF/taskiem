package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/ops"
)

// paidTo is a payment of the invoice that Paystack says brought kobo.
func (w *world) paidTo(t *testing.T, ps *opsPays, in billing.Invoice, tenant, ref string, kobo int64) string {
	t.Helper()
	ctx, id := context.Background(), uuid.New()
	ref = "tkm-" + tenant + "-" + ref
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO billing_payments (id, tenant_id, invoice_id, provider, reference, method, amount_kobo, created_by) VALUES ($1, $2, $3, 'paystack', $4, 'checkout', $5, 'user:u1')`,
		id, tenant, in.ID, ref, in.TotalKobo); err != nil {
		t.Fatal(err)
	}
	ps.brings = kobo
	if err := w.srv.Billing.Reconcile(ctx, -1); err != nil {
		t.Fatal(err)
	}
	return id.String()
}

func (w *world) openAlarms(t *testing.T) (n int) {
	t.Helper()
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM money_alarms WHERE closed_at IS NULL`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// opsPays is Paystack for the staff console: every payment brings the same,
// and refunds are taken.
type opsPays struct {
	brings int64 // kobo
	asked  int   // refunds
}

func opsPaystack(t *testing.T, w *world) *opsPays {
	t.Helper()
	ps := &opsPays{}
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		data := map[string]any{"id": 9, "status": "success", "currency": "NGN", "amount": ps.brings, "channel": "bank_transfer"}
		if strings.HasPrefix(r.URL.Path, "/refund") {
			if r.Method == http.MethodPost {
				ps.asked++
			}
			data = map[string]any{"id": 700, "status": "processed"}
		}
		_ = json.NewEncoder(rw).Encode(map[string]any{"status": true, "data": data})
	}))
	t.Cleanup(srv.Close)
	w.srv.Billing.Default = "paystack"
	w.srv.Billing.Providers = map[string]billing.Provider{"paystack": &billing.Paystack{SecretKey: "x", BaseURL: srv.URL}}
	return ps
}

// Support asks for a payment to go back and Finance says yes; a business
// that paid too much can have it counted.
func TestStaffSendPaymentsBack(t *testing.T) {
	w := opsWorld(t)
	mail := opsBilling(t, w)
	ps := opsPaystack(t, w)
	acme := w.tenant(t, "Acme", "owner@acme.test")
	id := tenantOf(t, acme)
	in := w.owing(t, id)
	sup, sk := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	fin, fk := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	mod, _ := enrolOperator(t, w, "mod@taskiem.test", ops.Moderator)

	// Paid with 500 naira too much, and then paid again.
	over := w.paidTo(t, ps, in, id, "aa11", in.TotalKobo+500_00)
	for _, path := range []string{"/v1/ops/payments", "/v1/ops/payments/" + over} {
		mod.must(403, "GET", path, nil)
	}
	list := sup.must(200, "GET", "/v1/ops/payments?state=back", nil)["payments"].([]any)
	if len(list) != 1 {
		t.Fatalf("to send back: %v", list)
	}
	row := list[0].(map[string]any)
	if row["id"] != over || row["name"] != "Acme" || row["owed_kobo"] != float64(in.TotalKobo+500_00) || row["invoice"] != in.Number || row["status"] != "mismatch" {
		t.Errorf("the payment: %v", row)
	}
	if got := toJSON(sup.must(200, "GET", "/v1/ops/home/needs", nil)); !strings.Contains(got, `"payments_back"`) {
		t.Errorf("Home: %v", got)
	}
	one := sup.must(200, "GET", "/v1/ops/payments/"+over, nil)
	if one["can_count"] != true || one["by_hand_only"] != "" || one["asked"] != false {
		t.Errorf("what can be done: %v", one)
	}
	if got := sup.must(200, "GET", "/v1/ops/payments?reference=tkm-"+id+"-aa11", nil)["payments"].([]any); len(got) != 1 {
		t.Errorf("by its reference: %v", got)
	}
	sup.must(422, "GET", "/v1/ops/payments?reference=aa11", nil)

	count := "/v1/ops/payments/" + over + "/count"
	sup.must(403, "POST", count, map[string]any{"reason": "x"})
	w.srv.WaitBackground()
	if out := fin.change(fk, 200, count, "ops.refund.count", over, map[string]any{}); out["owed_kobo"] != float64(500_00) {
		t.Errorf("counted: %v", out)
	}
	fin.change(fk, 409, count, "ops.refund.count", over, map[string]any{})
	w.srv.WaitBackground()
	if !strings.Contains(strings.Join(mail.all(), "\n"), "more than it asked for") {
		t.Error("its owner was not told that it counts")
	}
	w.loggedBoth(t, id, over, "ops.refund.count", "billing.payment.count")
	if fin.must(200, "GET", "/v1/ops/invoices/"+in.ID.String(), nil)["invoice"].(map[string]any)["status"] != "paid" {
		t.Error("the invoice is not paid")
	}

	twice := w.paidTo(t, ps, in, id, "bb22", in.TotalKobo)
	give := map[string]any{"amount_kobo": in.TotalKobo}
	sup.askTo(sk, 422, "billing.refund", twice, "Paid twice", map[string]any{"amount_kobo": in.TotalKobo + 1})
	sup.askTo(sk, 404, "billing.refund", uuid.NewString(), "Paid twice", give)
	mod.must(403, "POST", "/v1/ops/requests", map[string]any{"kind": "billing.refund", "target": twice, "reason": "x"})
	q := sup.askTo(sk, 201, "billing.refund", twice, "They asked", give)
	sup.askTo(sk, 409, "billing.refund", twice, "Paid twice", give)
	if fin.must(200, "GET", "/v1/ops/payments/"+twice, nil)["asked"] != true {
		t.Error("the payment does not say it was asked for")
	}
	if seen := toJSON(fin.requests("waiting")); !strings.Contains(seen, "to Acme") || !strings.Contains(seen, in.Number) {
		t.Errorf("Finance reads: %s", seen)
	}
	alarms := func() int { return w.openAlarms(t) }
	if alarms() != 2 {
		t.Fatalf("%d alarms before", alarms())
	}
	fin.decide(fk, 200, q, "approve", "")
	w.srv.WaitBackground()
	got := fin.must(200, "GET", "/v1/ops/payments/"+twice, nil)
	r := got["refunds"].([]any)[0].(map[string]any)
	if ps.asked != 1 || r["state"] != "done" || r["asked_by"] != "sup@taskiem.test" || got["payment"].(map[string]any)["owed_kobo"] != float64(0) || alarms() != 1 {
		t.Fatalf("sent: %v, asked %d times, %d alarms", got, ps.asked, alarms())
	}
	if !strings.Contains(strings.Join(mail.all(), "\n"), "you paid for invoice "+in.Number) {
		t.Error("its owner was not told that it goes back")
	}
	w.loggedBoth(t, id, twice, "ops.refund.send", "billing.refund")
	if seen := acme.must(200, "GET", "/v1/billing", nil)["refunds"].([]any); len(seen) != 1 || seen[0].(map[string]any)["invoice"] != in.Number {
		t.Errorf("what its business sees: %v", seen)
	}

	// The rest of the first, sent by a transfer; and nothing is left.
	boss, bk := enrolOperator(t, w, "boss@taskiem.test", ops.Owner)
	q = fin.askTo(fk, 201, "billing.refund", over, "By transfer, ref 88", map[string]any{"amount_kobo": 500_00, "by_hand": true})
	fin.decide(fk, 403, q, "approve", "")
	boss.decide(bk, 200, q, "approve", "")
	w.srv.WaitBackground()
	if ps.asked != 1 || alarms() != 0 || len(sup.must(200, "GET", "/v1/ops/payments?state=back", nil)["payments"].([]any)) != 0 ||
		len(sup.must(200, "GET", "/v1/ops/payments?state=refunded", nil)["payments"].([]any)) != 2 {
		t.Errorf("by hand: %d asked, %d alarms", ps.asked, alarms())
	}
	fin.askTo(fk, 409, "billing.refund", over, "Again", map[string]any{"amount_kobo": 1})
}

// Someone who looked on the company's dashboard says how a refund ended.
func TestStaffSayHowARefundEnded(t *testing.T) {
	w := opsWorld(t)
	opsBilling(t, w)
	ps := opsPaystack(t, w)
	id := tenantOf(t, w.tenant(t, "Acme", "owner@acme.test"))
	in := w.owing(t, id)
	fin, fk := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	sup, _ := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	pay := w.paidTo(t, ps, in, id, "cc33", 100_00)
	var refund uuid.UUID
	ctx, tenant := context.Background(), uuid.MustParse(id)
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		b, p, err := w.srv.Billing.RefundTx(ctx, tx, tenant, billing.Back{Payment: uuid.MustParse(pay), AmountKobo: 100_00, Reason: "x", AskedBy: "a", ApprovedBy: "operator:b"})
		if err != nil {
			return err
		}
		refund = b.ID
		_, err = tx.Exec(ctx, `SELECT taskiem_money_alarm_raise('charged_twice', $1, $2, 10000, '{}')`, p.Reference+"#"+b.ID.String()+"?", tenant)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	path := "/v1/ops/payments/" + pay + "/refunds/" + refund.String()
	fin.change(fk, 409, path, "ops.refund.ended", refund.String()+"/went", map[string]any{"went": true})
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE billing_refunds SET state = 'unknown'`); err != nil {
		t.Fatal(err)
	}
	sup.must(403, "POST", path, map[string]any{"went": true, "reason": "x"})
	fin.change(fk, 422, path, "ops.refund.ended", refund.String()+"/went", map[string]any{})
	fin.change(fk, 403, path, "ops.refund.ended", refund.String()+"/went", map[string]any{"went": false})
	fin.change(fk, 404, "/v1/ops/payments/"+uuid.NewString()+"/refunds/"+refund.String(), "ops.refund.ended", refund.String()+"/went", map[string]any{"went": true})
	fin.change(fk, 200, path, "ops.refund.ended", refund.String()+"/went", map[string]any{"went": true, "reason": "They asked"})
	w.loggedBoth(t, id, pay, "ops.refund.ended", "billing.refund.done")
	if n := w.openAlarms(t); n != 1 { // that it was a wrong amount
		t.Errorf("%d alarms on it still", n)
	}
}
