package ingest_test

import (
	"crypto/sha512"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/connectors/moniepoint"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/ingest"
	"github.com/israel-duff/taskiem/engine/moneylog"
)

type logged struct {
	kind, status, channel, reference, source string
	amount                                   *int64
	corrects                                 *uuid.UUID
}

func (w *world) moneyLog(t *testing.T) []logged {
	t.Helper()
	var out []logged
	err := db.InTenantTx(ctx, w.DB.App, []uuid.UUID{w.Tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT kind, status, channel, reference, source, amount_kobo, corrects FROM money_entries ORDER BY recorded_at, id`)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (logged, error) {
			var l logged
			return l, r.Scan(&l.kind, &l.status, &l.channel, &l.reference, &l.source, &l.amount, &l.corrects)
		})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// The money log hears every normalised event of a connected rail in
// prod, with no workflow listening, once however often it is delivered;
// a later status of a payout is a new entry naming the first.
func TestMoneyLogHearsEveryEvent(t *testing.T) {
	w := newWorld(t)
	w.h.MoneyLog = &moneylog.Log{Pool: w.DB.App, PII: w.Vault}
	for _, env := range []string{"prod", "dev"} {
		if _, err := w.Vault.CreateConnection(ctx, w.Tenant, env, "paystack", "main", "api_key", map[string]string{"secret_key": "sk_test_x"}, "test"); err != nil {
			t.Fatal(err)
		}
	}
	deliver := func(trigger, env string, body []byte) {
		t.Helper()
		path := "/connectors/paystack@1/" + trigger
		if env != "" {
			path += "?env=" + env
		}
		if st, out := w.post(t, path, body, "x-paystack-signature", sign(sha512.New, "sk_test_x", body)); st != 202 {
			t.Fatalf("%s: %d %v", body, st, out)
		}
	}
	paid := []byte(`{"event":"charge.success","data":{"reference":"PAY-1","amount":250000,"currency":"NGN","paid_at":"2026-10-23T10:00:00Z"}}`)
	deliver("charge_event", "", paid)
	deliver("charge_event", "", paid) // a retry
	settled := []byte(`{"event":"transfer.success","data":{"reference":"T-1","amount":5000}}`)
	deliver("transfer_event", "", settled)
	deliver("transfer_event", "", []byte(`{"event":"transfer.reversed","data":{"reference":"T-1","amount":5000,"reason":"account closed"}}`))
	// Not prod: not the business's money.
	deliver("charge_event", "dev", []byte(`{"event":"charge.success","data":{"reference":"PAY-DEV","amount":100}}`))

	got := w.moneyLog(t)
	if len(got) != 3 {
		t.Fatalf("entries: %+v", got)
	}
	if g := got[0]; g.kind != "payment" || g.status != "settled" || g.channel != "paystack/main" || g.reference != "PAY-1" || g.source != "event" || g.amount == nil || *g.amount != 250000 {
		t.Errorf("payment: %+v", g)
	}
	if g := got[1]; g.kind != "payout" || g.status != "settled" || g.reference != "T-1" || g.corrects != nil {
		t.Errorf("payout: %+v", g)
	}
	if g := got[2]; g.kind != "payout" || g.status != "reversed" || g.corrects == nil {
		t.Errorf("reversal: %+v", g)
	}

	// Nobody changes or removes an entry, not even the app role.
	for _, q := range []string{`UPDATE money_entries SET amount_kobo = 1`, `DELETE FROM money_entries`, `UPDATE money_entries SET status = 'failed'`} {
		if err := db.InTenantTx(ctx, w.DB.App, []uuid.UUID{w.Tenant}, func(tx pgx.Tx) error { _, err := tx.Exec(ctx, q); return err }); err == nil {
			t.Errorf("the app role may %s", q)
		}
	}
}

// What Moniepoint says it paid to the business's bank is kept as a payout,
// once however often it is delivered, and is never money in; one heard in
// dev is nothing.
func TestSettlementHeardIsAPayoutNotMoney(t *testing.T) {
	w := newWorld(t)
	if err := w.Registry.Register(moniepoint.New(moniepoint.Options{})); err != nil {
		t.Fatal(err)
	}
	w.h.MoneyLog = &moneylog.Log{Pool: w.DB.App, PII: w.Vault}
	for _, env := range []string{"prod", "dev"} {
		if _, err := w.Vault.CreateConnection(ctx, w.Tenant, env, "moniepoint", "main", "api_key", map[string]string{"api_key": "MK_TEST_X", "secret_key": "sk_x"}, "test"); err != nil {
			t.Fatal(err)
		}
	}
	for i, d := range []struct{ env, ref string }{{"prod", "LB8HG1"}, {"prod", "LB8HG1"}, {"dev", "DEV1"}} {
		body := []byte(`{"eventType":"SETTLEMENT","eventData":{"amount":"1199.00","settlementReference":"` + d.ref + `","transactionsCount":1}}`)
		if st, out := w.post(t, "/connectors/moniepoint@1/event?env="+d.env, body, "monnify-signature", sign(sha512.New, "sk_x", body)); st != 202 {
			t.Fatalf("%d: %d %v", i, st, out)
		}
	}
	if got := w.moneyLog(t); len(got) != 0 {
		t.Errorf("in the log: %+v", got)
	}
	var n int
	var ref, channel, status, name string
	var kobo int64
	if err := w.DB.Admin.QueryRow(ctx, `SELECT count(*) OVER (), s.settlement_id, s.channel, s.status, s.net_kobo, r.name FROM money_settlements s
		JOIN money_settlement_reads r ON r.tenant_id = s.tenant_id AND r.channel = s.channel WHERE s.tenant_id = $1`, w.Tenant).Scan(&n, &ref, &channel, &status, &kobo, &name); err != nil {
		t.Fatal(err)
	}
	if n != 1 || ref != "LB8HG1" || channel != "moniepoint/main" || status != "paid" || kobo != 119900 || name == "" {
		t.Errorf("payouts: %d %s %s %s %d %q", n, ref, channel, status, kobo, name)
	}
}

// A Paystack refund, delivered to the payments address as Paystack sends
// every event, is money out of the business: one refund entry per status
// however often it is delivered, the later status naming the first.
func TestMoneyLogHearsRefunds(t *testing.T) {
	w := newWorld(t)
	w.h.MoneyLog = &moneylog.Log{Pool: w.DB.App, PII: w.Vault}
	if _, err := w.Vault.CreateConnection(ctx, w.Tenant, "prod", "paystack", "main", "api_key", map[string]string{"secret_key": "sk_test_x"}, "test"); err != nil {
		t.Fatal(err)
	}
	deliver := func(body []byte) {
		t.Helper()
		if st, out := w.post(t, "/connectors/paystack@1/charge_event", body, "x-paystack-signature", sign(sha512.New, "sk_test_x", body)); st != 202 {
			t.Fatalf("%s: %d %v", body, st, out)
		}
	}
	pending := []byte(`{"event":"refund.pending","data":{"status":"pending","transaction_reference":"PAY-9","refund_reference":null,"amount":"10000","currency":"NGN","processor":"instant-transfer","domain":"live"}}`)
	processed := []byte(`{"event":"refund.processed","data":{"status":"processed","transaction_reference":"PAY-9","refund_reference":"RF-1","amount":"10000","currency":"NGN","processor":"instant-transfer","domain":"live"}}`)
	deliver(pending)
	deliver(processed)
	deliver(processed) // a retry

	got := w.moneyLog(t)
	if len(got) != 2 {
		t.Fatalf("entries: %+v", got)
	}
	if g := got[0]; g.kind != "refund" || g.status != "pending" || g.reference != "PAY-9" || g.amount == nil || *g.amount != 10000 || g.corrects != nil {
		t.Errorf("pending: %+v", g)
	}
	if g := got[1]; g.kind != "refund" || g.status != "settled" || g.reference != "PAY-9" || g.source != "event" || g.corrects == nil {
		t.Errorf("processed: %+v", g)
	}
}

// Money that moves while a business is suspended is still in its money log:
// the delivery is verified and its movement recorded, then refused with 423
// as before, so nothing runs and the rail delivers it again after the
// resume, when it is the same entry.
func TestMoneyLogHearsASuspendedBusiness(t *testing.T) {
	w := newWorld(t)
	if _, err := w.Vault.CreateConnection(ctx, w.Tenant, "prod", "paystack", "main", "api_key", map[string]string{"secret_key": "sk_test_x"}, "test"); err != nil {
		t.Fatal(err)
	}
	w.setStatus(t, "suspended")
	// An edge that has not seen the tenant before refuses at its gate.
	fresh := &ingest.Handler{Store: w.Store, Secrets: w.Vault, Connections: w.Vault, Registry: w.Registry, MoneyLog: &moneylog.Log{Pool: w.DB.App, PII: w.Vault}}
	mux := http.NewServeMux()
	mux.Handle("/hooks/", http.StripPrefix("/hooks", fresh))
	edge := httptest.NewServer(mux)
	t.Cleanup(edge.Close)
	w.srv = edge

	paid := []byte(`{"event":"charge.success","data":{"reference":"PAY-1","amount":250000,"currency":"NGN","paid_at":"2026-10-23T10:00:00Z"}}`)
	// Not signed by the rail: refused, and nothing recorded.
	if st, _ := w.post(t, "/connectors/paystack@1/charge_event", paid, "x-paystack-signature", sign(sha512.New, "sk_wrong", paid)); st == 202 {
		t.Errorf("a forged delivery was taken")
	}
	if got := w.moneyLog(t); len(got) != 0 {
		t.Fatalf("a forged delivery is in the log: %+v", got)
	}
	for range 2 {
		if st, out := w.post(t, "/connectors/paystack@1/charge_event", paid, "x-paystack-signature", sign(sha512.New, "sk_test_x", paid)); st != 423 || out["code"] != "suspended" {
			t.Fatalf("while suspended: %d %v", st, out)
		}
	}
	if got := w.moneyLog(t); len(got) != 1 || got[0].reference != "PAY-1" || got[0].status != "settled" {
		t.Fatalf("while suspended, the log has %+v", got)
	}
	if n := w.countAll(t, `SELECT count(*) FROM runs WHERE tenant_id = $1`); n != 0 {
		t.Errorf("%d runs started", n)
	}
}

func (w *world) countAll(t *testing.T, q string) (n int) {
	t.Helper()
	if err := w.DB.Admin.QueryRow(ctx, q, w.Tenant).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
