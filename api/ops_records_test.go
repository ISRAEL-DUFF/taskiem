package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/moneycheck"
	"github.com/israel-duff/taskiem/engine/ops"
)

// morning is five in the morning in Lagos, the day after today: when today
// is looked at.
func morning() time.Time {
	from, _ := moneycheck.Day(time.Now().In(moneycheck.Lagos))
	return from.AddDate(0, 0, 1).Add(5 * time.Hour)
}

func (w *returnsWorld) checkRecords(t *testing.T) (day map[string]any, wrong []any) {
	t.Helper()
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE money_checks SET next_at = now() WHERE next_at IS NOT NULL`); err != nil {
		t.Fatal(err)
	}
	if err := w.srv.CheckRecords(context.Background(), morning()); err != nil {
		t.Fatal(err)
	}
	out := w.fin.must(200, "GET", "/v1/ops/records", nil)
	return out["days"].([]any)[0].(map[string]any), out["wrong"].([]any)
}

// A wallet's day at iswallet is compared with its money log: what both have
// agrees, what Taskiem was never told of is read back, and what it cannot
// put right raises one alarm, after a second look.
func TestOpsRecordsOfWallets(t *testing.T) {
	w := newReturnsWorld(t)
	ctx := context.Background()
	run := w.withdraw(t, 200_000)
	if w.stuckWorld.state(t, run) != "paid" {
		t.Fatalf("the withdrawal: %s", w.stuckWorld.state(t, run))
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE receive_money SET mode = 'live'`); err != nil { // the fake's are test ones, which no check is for
		t.Fatal(err)
	}
	day, wrong := w.checkRecords(t)
	if len(wrong) != 0 || day["source"] != "iswallet" || day["differ"] != float64(0) || day["failed"] != float64(0) || day["waiting"] != float64(0) || day["looked"] == float64(0) ||
		day["their_out_kobo"] != day["our_out_kobo"] || day["our_out_kobo"] != float64(200_000) {
		t.Fatalf("all agrees: %v %v", day, wrong)
	}
	alarms := func() int { return w.count(t, `SELECT count(*) FROM money_alarms WHERE kind = 'records_differ'`) }
	if alarms() != 0 {
		t.Fatal("an alarm with nothing wrong")
	}

	var wallet, ref string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT wallet_id, account_reference FROM receive_money WHERE tenant_id = $1`, w.space).Scan(&wallet, &ref); err != nil {
		t.Fatal(err)
	}
	again := func() {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE money_checks SET next_at = now(), looks = 0, state = 'due'`); err != nil {
			t.Fatal(err)
		}
	}
	// A payment in that iswallet never told Taskiem of is read back.
	w.sv.Credit(wallet, ref, "cr_missed", 90_000, time.Now())
	again()
	day, wrong = w.checkRecords(t)
	if len(wrong) != 0 || day["our_in_kobo"] != day["their_in_kobo"] || day["our_in_kobo"].(float64) < 90_000 {
		t.Fatalf("read back: %v %v", day, wrong)
	}

	// iswallet has a payment out that Taskiem has not.
	w.sv.Debit(wallet, "od_9", 70_000, time.Now())
	again()
	day, wrong = w.checkRecords(t)
	if len(wrong) != 1 || day["differ"] != float64(1) || day["kobo"] != float64(70_000) || day["waiting"] != float64(1) || alarms() != 0 {
		t.Fatalf("once: %v %v, %d alarms", day, wrong, alarms())
	}
	x := wrong[0].(map[string]any)
	if d := x["found"].([]any)[0].(map[string]any); x["person"] != w.toluID.String() || x["tenant_name"] != nil || x["again"] != true || d["what"] != "not_here" || d["in"] != false || d["ref"] != "od_9" {
		t.Fatalf("what differs: %v", x)
	}
	if day, wrong = w.checkRecords(t); len(wrong) != 1 || day["waiting"] != float64(0) || alarms() != 1 {
		t.Fatalf("twice: %v, %d alarms", wrong, alarms())
	}
	w.checkRecords(t)
	if alarms() != 1 || !w.fin.needs()["money_alarms"] {
		t.Fatalf("%d alarms for one day", alarms())
	}
	// Support does not see it; Finance looks again, and it agrees.
	help, _ := enrolOperator(t, w.world, "ngozi@taskiem.test", ops.Support)
	help.must(403, "GET", "/v1/ops/records", nil)
	w.sv.ForgetDebit(wallet, "od_9")
	on := day["day"].(string)
	body := func(d string) map[string]any {
		return map[string]any{"day": d, "source": "iswallet", "tenant_id": w.space, "step_up": w.fin.stepUp(w.fk, "ops.records.check", d+"/iswallet/"+w.space.String())}
	}
	if out := w.fin.must(200, "POST", "/v1/ops/records/check", body(on)); out["state"] != "agrees" {
		t.Fatalf("looked again: %v", out)
	}
	w.fin.must(404, "POST", "/v1/ops/records/check", body("2020-01-01"))
	if w.count(t, `SELECT count(*) FROM audit_log WHERE action = 'money.records.check'`) != 1 {
		t.Error("not in the record")
	}

	// iswallet down: said so, and tried again.
	w.sv.Off(true)
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE money_checks SET next_at = now()`); err != nil {
		t.Fatal(err)
	}
	day, wrong = w.checkRecords(t)
	if day["failed"] == float64(0) || day["waiting"] == float64(0) || wrong[0].(map[string]any)["state"] != "failed" || wrong[0].(map[string]any)["fault"] != "down" {
		t.Fatalf("iswallet down: %v %v", day, wrong)
	}
}

// What Paystack took for plans is compared by its reference, never by an
// amount: two businesses pay one price.
func TestOpsRecordsOfPlans(t *testing.T) {
	w := newReturnsWorld(t)
	ctx := context.Background()
	mine, none, lost := billing.NewReference(w.space), billing.NewReference(w.space), billing.NewReference(uuid.New())
	at := time.Now().UTC().Format(time.RFC3339)
	pay := func(ref string, kobo int64) map[string]any {
		return map[string]any{"id": 1, "reference": ref, "amount": kobo, "currency": "NGN", "status": "success", "paid_at": at}
	}
	ps := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/transaction" || r.URL.Query().Get("status") != "success" {
			rw.WriteHeader(404)
			return
		}
		_ = json.NewEncoder(rw).Encode(map[string]any{"status": true, "data": []any{pay(mine, 1_500_000), pay(lost, 1_500_000), pay("another shop's", 99)}, "meta": map[string]any{"pageCount": 1}})
	}))
	t.Cleanup(ps.Close)
	cfg, err := billing.LoadConfig("../deploy/plans.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := billing.Store(ctx, w.env.DB.App, cfg, "test"); err != nil {
		t.Fatal(err)
	}
	w.srv.Billing = &billing.Service{Pool: w.env.DB.App, Store: w.env.Store, Config: cfg, Enabled: true, Default: "paystack",
		Providers: map[string]billing.Provider{"paystack": &billing.Paystack{SecretKey: "sk_test", BaseURL: ps.URL}}}
	inv := uuid.New()
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO invoices (id, tenant_id, number, kind, plan_id, billing_interval, period_start, period_end, lines, subtotal_kobo, vat_rate_bp, vat_kobo, total_kobo, status, issued_at, due_at)
		SELECT $1, $2, 'T-1', 'subscription', (SELECT id FROM plans LIMIT 1), 'monthly', now(), now() + interval '30 days', '[]', 1500000, 0, 0, 1500000, 'paid', now(), now()`, inv, w.space); err != nil {
		t.Fatal(err)
	}
	for _, ref := range []string{mine, none} {
		if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO billing_payments (id, tenant_id, invoice_id, provider, reference, method, amount_kobo, status, verified_at, created_by)
			VALUES (gen_random_uuid(), $1, $2, 'paystack', $3, 'checkout', 1500000, 'success', now(), 'x')`, w.space, inv, ref); err != nil {
			t.Fatal(err)
		}
	}
	_, wrong := w.checkRecords(t)
	if len(wrong) != 1 {
		t.Fatalf("wrong: %v", wrong)
	}
	what := map[string]string{}
	for _, d := range wrong[0].(map[string]any)["found"].([]any) {
		m := d.(map[string]any)
		what[m["ref"].(string)] = m["what"].(string)
	}
	if len(what) != 2 || what[lost] != "not_here" || what[none] != "not_there" {
		t.Fatalf("what differs: %v", what)
	}
}
