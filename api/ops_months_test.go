package api_test

import (
	"context"
	"encoding/csv"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/ops"
)

// Finance reads a month with its VAT, takes it away for the accountant, and
// closes it. A month stays as it was: what happens later counts later.
func TestFinanceClosesAMonth(t *testing.T) {
	w := opsWorld(t)
	opsBilling(t, w)
	ctx := context.Background()
	acme := tenantOf(t, w.tenant(t, "=Acme", "owner@acme.test"))
	lagos := time.FixedZone("WAT", 3600)
	now := time.Now().In(lagos)
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, lagos).AddDate(0, -2, 0)
	month, after := first.Format("2006-01"), first.AddDate(0, 1, 0).Format("2006-01")
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	ids := map[string]uuid.UUID{}
	invoice := func(number, status, meta string, kobo int64, issued time.Time, paid *time.Time) {
		t.Helper()
		id := uuid.New()
		ids[number] = id
		lines := `[{"kind":"plan","description":"Growth","quantity":1,"unit_kobo":1,"amount_kobo":` + strconv.FormatInt(kobo, 10) + `},{"kind":"ai_overage","description":"AI","quantity":1,"unit_kobo":1,"amount_kobo":20000},{"kind":"credit","description":"Credit","quantity":1,"unit_kobo":-1,"amount_kobo":-20000}]`
		exec(`INSERT INTO invoices (id, tenant_id, number, kind, plan_id, billing_interval, period_start, period_end, bill_to, lines, meta, subtotal_kobo, vat_rate_bp, vat_kobo, total_kobo, status, issued_at, due_at, paid_at, paid_reference)
			VALUES ($1, $2, $3, 'renewal', 'growth', 'monthly', $4, $4, '{}', $5::jsonb, $6::jsonb, $7::bigint, 750, $8::bigint, $7::bigint + $8::bigint, $9, $4, $4, $10, $3)`, id, acme, number, issued, lines, meta, kobo, kobo*75/1000, status, paid)
	}
	at := func(days int) time.Time { return first.AddDate(0, 0, days).Add(30 * time.Minute) }
	ptr := func(x time.Time) *time.Time { return &x }
	invoice("TKM-2020-000001", "paid", `{}`, 1000_00, at(0), ptr(at(3)))                        // half past midnight in Lagos: still the month before in UTC
	invoice("TKM-2020-000002", "open", `{}`, 2000_00, at(5), nil)                               // cancelled below, a month later
	invoice("TKM-2020-000003", "open", `{"credit_left_kobo": 0}`, 4000_00, at(6), nil)          // only begun: nobody owes it
	invoice("TKM-2020-000004", "paid", `{"credit_left_kobo": 0}`, 8000_00, at(29), ptr(at(33))) // begun in the month, paid the next
	exec(`UPDATE invoices SET status = 'void', closed_reason = 'x' WHERE number = 'TKM-2020-000002'`)
	exec(`ALTER TABLE invoices DISABLE TRIGGER invoices_voided_at`)
	exec(`UPDATE invoices SET voided_at = $1 WHERE number = 'TKM-2020-000002'`, at(32))
	exec(`ALTER TABLE invoices ENABLE TRIGGER invoices_voided_at`)
	exec(`INSERT INTO billing_credits (id, tenant_id, invoice_id, way, number, description, subtotal_kobo, vat_rate_bp, vat_kobo, total_kobo, bill_to, reason, asked_by, approved_by, issued_at)
		VALUES ($1, $2, $3, 'note', 'TKM-CN-2020-000001', 'Part', 10000, 750, 750, 10750, '{}', 'x', 'a', 'b', $4), ($5, $2, $3, 'next', NULL, 'Part', 5000, 750, 0, 5000, '{}', 'x', 'a', 'a', $4)`, uuid.New(), acme, ids["TKM-2020-000001"], at(10), uuid.New())
	pay := uuid.New()
	exec(`INSERT INTO billing_payments (id, tenant_id, invoice_id, provider, reference, method, amount_kobo, status, channel, created_by, created_at, verified_at)
		VALUES ($1, $2, $3, 'paystack', 'TKM-2020-000001', 'checkout', 107500, 'success', 'card', 'user:u1', $4, $4), (gen_random_uuid(), $2, $3, 'paystack', 'tkm-x-2', 'checkout', 107500, 'failed', NULL, 'user:u1', $4, $4)`, pay, acme, ids["TKM-2020-000001"], at(3))
	exec(`INSERT INTO billing_refunds (id, tenant_id, payment_id, amount_kobo, currency, way, state, reason, asked_by, approved_by, made_at, ended_at)
		VALUES (gen_random_uuid(), $1, $2, 10750, 'NGN', 'provider', 'done', 'x', 'a', 'b', $3, $3), (gen_random_uuid(), $1, $2, 1, 'NGN', 'provider', 'sent', 'x', 'a', 'b', $3, NULL)`, acme, pay, at(10))

	fin, fk := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	sup, _ := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	path := "/v1/ops/months/" + month
	sup.must(403, "GET", path, nil)
	sup.must(403, "GET", path+"/invoiced.csv", nil)
	fin.must(400, "GET", "/v1/ops/months/soon", nil)
	d := fin.must(200, "GET", path, nil)
	sum := func(d map[string]any, by, what string) map[string]any {
		return d["figures"].(map[string]any)[by].(map[string]any)[what].(map[string]any)
	}
	for _, x := range []struct {
		by, what string
		n        int
		vat      float64
		total    float64
	}{
		{"issued", "invoices", 2, 225_00, 3225_00}, {"issued", "cancelled", 0, 0, 0}, {"issued", "notes", 1, -7_50, -107_50}, {"issued", "all", 3, 217_50, 3117_50},
		{"paid", "invoices", 1, 75_00, 1075_00}, {"paid", "all", 2, 67_50, 967_50},
	} {
		if s := sum(d, x.by, x.what); s["n"] != float64(x.n) || s["vat_kobo"] != x.vat || s["total_kobo"] != x.total {
			t.Errorf("%s %s: %v, want %+v", x.by, x.what, s, x)
		}
	}
	took := d["figures"].(map[string]any)["takings"].([]any)
	if len(took) != 1 || took[0].(map[string]any)["in_kobo"] != float64(1075_00) || took[0].(map[string]any)["back_kobo"] != float64(-107_50) {
		t.Errorf("money: %v", took)
	}
	if d["ended"] != true || d["changed"] != false || d["refunds_going"] != float64(1) || d["tax_number"] != false {
		t.Errorf("before closing: %v", d)
	}
	// The month after has the cancelled one, and the one paid late.
	next := fin.must(200, "GET", "/v1/ops/months/"+after, nil)
	if c, i := sum(next, "issued", "cancelled"), sum(next, "issued", "invoices"); c["total_kobo"] != float64(-2150_00) || i["n"] != float64(1) || i["total_kobo"] != float64(8600_00) {
		t.Errorf("the month after: %v %v", c, i)
	}

	file := func(name string) [][]string {
		t.Helper()
		resp, err := fin.http.Get(w.base + path + "/" + name)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/csv") || !strings.HasPrefix(string(raw), "\uFEFF") {
			t.Fatalf("%s: %d %s", name, resp.StatusCode, raw)
		}
		rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(raw), "\uFEFF"))).ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	rows := file("invoiced.csv")
	if len(rows) != 5 || rows[1][0] != month+"-01" || rows[1][2] != "TKM-2020-000001" || rows[1][4] != "'=Acme" || rows[1][10] != "200.00" || rows[1][11] != "-200.00" || rows[1][14] != "75.00" {
		t.Errorf("the file: %v", rows)
	}
	if last := rows[len(rows)-1]; last[14] != "217.50" || last[15] != "3117.50" {
		t.Errorf("its total: %v", last)
	}
	if rows := file("paid.csv"); len(rows) != 4 {
		t.Errorf("paid: %v", rows)
	}
	if rows := file("money.csv"); len(rows) != 3 || rows[2][8] != "-107.50" {
		t.Errorf("money: %v", rows)
	}
	fin.must(404, "GET", path+"/other.csv", nil)

	// Two months are not closed; then one, and it is closed once.
	need := func() float64 {
		for _, n := range fin.must(200, "GET", "/v1/ops/home/needs", nil)["needs"].([]any) {
			if n.(map[string]any)["key"] == "months_open" {
				return n.(map[string]any)["count"].(float64)
			}
		}
		return 0
	}
	if need() != 2 {
		t.Errorf("Home: %v months", need())
	}
	if o := fin.must(200, "GET", path, nil)["open"].([]any); len(o) != 2 || o[0] != month || o[1] != after {
		t.Errorf("not closed: %v", o)
	}
	this := now.Format("2006-01")
	seen := func() map[string]any { return map[string]any{"figures": fin.must(200, "GET", path, nil)["figures"]} }
	old := seen()
	fin.change(fk, 409, path+"/close", "ops.month.close", month, map[string]any{}) // it says not what was looked at
	fin.change(fk, 409, "/v1/ops/months/"+this+"/close", "ops.month.close", this, map[string]any{})
	fin.change(fk, 200, path+"/close", "ops.month.close", month, seen())
	fin.change(fk, 409, path+"/close", "ops.month.close", month, seen())
	d = fin.must(200, "GET", path, nil)
	if c := d["closings"].([]any); len(c) != 1 || c[0].(map[string]any)["by"] != "operator:fin@taskiem.test" || d["changed"] != false || need() != 1 {
		t.Errorf("closed: %v", d)
	}
	// Should its figures change after all, it is said, and can be closed again.
	invoice("TKM-2020-000005", "open", `{}`, 100_00, at(8), nil)
	if d := fin.must(200, "GET", path, nil); d["changed"] != true {
		t.Error("nothing says that the figures changed")
	}
	fin.change(fk, 409, path+"/close", "ops.month.close", month, old) // others than those looked at
	fin.change(fk, 200, path+"/close", "ops.month.close", month, seen())
	if d := fin.must(200, "GET", path, nil); d["changed"] != false || len(d["closings"].([]any)) != 2 {
		t.Errorf("closed again: %v", d)
	}
}

// The day an invoice is cancelled is written down with it.
func TestACancelledInvoiceKeepsItsDay(t *testing.T) {
	w := opsWorld(t)
	opsBilling(t, w)
	id := tenantOf(t, w.tenant(t, "Acme", "owner@acme.test"))
	in := w.owing(t, id)
	fin, fk := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	fin.change(fk, 200, "/v1/ops/invoices/"+in.ID.String()+"/cancel", "ops.invoice.cancel", in.ID.String()+"/end", map[string]any{"end": true})
	var at *time.Time
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT voided_at FROM invoices WHERE id = $1`, in.ID).Scan(&at); err != nil || at == nil || time.Since(*at) > time.Minute {
		t.Errorf("cancelled at %v (%v)", at, err)
	}
}
