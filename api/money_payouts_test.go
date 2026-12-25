package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/moneylog"
)

// What payment companies paid to the bank, over the API: the list with
// what is held, one with its payments and the words to send about it, and
// saying one did not arrive.
func TestMoneyPayoutsAPI(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	other := w.tenant(t, "Bola Stores", "bola@bola.test")
	viewer := addMember(t, w, owner, "vic", "viewer")
	tenant := tenantIDNamed(t, w, "Ada Foods")
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	if got := owner.must(200, "GET", "/v1/money/settlements", nil); len(got["settlements"].([]any)) != 0 || got["more"] != false || len(got["held"].([]any)) != 0 || len(got["sources"].([]any)) != 0 {
		t.Fatalf("with nothing connected: %v", got)
	}
	exec(`INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status, mode) VALUES (gen_random_uuid(), $1, 'prod', 'paystack', 'main', 'api_key', 'active', 'live')`, tenant)
	exec(`INSERT INTO money_settlement_reads (tenant_id, channel, name, covers_from, last_run_at, last_ok_at) VALUES ($1, 'paystack/main', 'Paystack', now() - interval '60 days', now(), now())`, tenant)
	kobo, at := int64(700000), time.Now().Add(-time.Hour)
	if _, _, err := (&moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}).Record(ctx, tenant, moneylog.Entry{Direction: "in", Kind: "payment", Status: "settled",
		Channel: "paystack/main", Reference: "HELD", AmountKobo: &kobo, OccurredAt: &at, Source: "event"}); err != nil {
		t.Fatal(err)
	}
	paid, due := uuid.New(), uuid.New()
	exec(`INSERT INTO money_settlements (id, tenant_id, channel, settlement_id, status, net_kobo, gross_kobo, fee_kobo, settled_at, read_at, payments_read_at)
		VALUES ($1, $2, 'paystack/main', '3090024', 'paid', 9820000, 10000000, 150000, now() - interval '2 days', now(), now()),
		       ($3, $2, 'paystack/main', '3090025', 'pending', 500000, NULL, NULL, now(), now(), now())`, paid, tenant, due)
	exec(`INSERT INTO money_settlement_payments (tenant_id, channel, reference, settlement, amount_kobo, fee_kobo, occurred_at) VALUES ($1, 'paystack/main', 'R1', $2, 10000000, 150000, now() - interval '3 days')`, tenant, paid)

	got := viewer.must(200, "GET", "/v1/money/settlements", nil)
	list := got["settlements"].([]any)
	if len(list) != 2 || list[1].(map[string]any)["name"] != "Paystack" || list[1].(map[string]any)["taken_kobo"] != float64(30000) || list[1].(map[string]any)["payments"] != float64(1) {
		t.Errorf("list: %v", list)
	}
	if held := got["held"].([]any); len(held) != 1 || held[0].(map[string]any)["kobo"] != float64(700000) {
		t.Errorf("held: %v", held)
	}
	if older := owner.must(200, "GET", "/v1/money/settlements?before="+due.String(), nil); len(older["settlements"].([]any)) != 1 {
		t.Errorf("older: %v", older)
	}
	owner.must(400, "GET", "/v1/money/settlements?before=x", nil)

	path := "/v1/money/settlements/" + paid.String()
	one := viewer.must(200, "GET", path, nil)
	if ask, _ := one["ask"].(string); !strings.Contains(ask, "3090024") || !strings.Contains(ask, "₦98,200") || !strings.Contains(ask, "session ID") {
		t.Errorf("ask: %v", one["ask"])
	}
	if pays := one["payments"].([]any); len(pays) != 1 || pays[0].(map[string]any)["reference"] != "R1" {
		t.Errorf("payments: %v", one["payments"])
	}
	other.must(404, "GET", path, nil)
	owner.must(404, "GET", "/v1/money/settlements/"+uuid.NewString(), nil)

	viewer.must(403, "POST", path+"/missing", map[string]any{"missing": true})
	other.must(404, "POST", path+"/missing", map[string]any{"missing": true})
	owner.must(400, "POST", path+"/missing", map[string]any{})
	owner.must(409, "POST", "/v1/money/settlements/"+due.String()+"/missing", map[string]any{"missing": true})
	if got := owner.must(200, "POST", path+"/missing", map[string]any{"missing": true}); got["missing_at"] == nil {
		t.Errorf("said missing: %v", got)
	}
	if got := owner.must(200, "POST", path+"/missing", map[string]any{"missing": false}); got["missing_at"] != nil {
		t.Errorf("taken back: %v", got)
	}
	var n int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'money.settlement_missing'`, tenant).Scan(&n); err != nil || n != 2 {
		t.Errorf("%d audited, %v", n, err)
	}
}
