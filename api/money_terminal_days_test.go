package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/moneylog"
)

// What terminals paid into the business's accounts, over the API: the days,
// one day's sales, one sale with the words to send, and saying it did not
// arrive.
func TestMoneyTerminalDaysAPI(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	other := w.tenant(t, "Bola Stores", "bola@bola.test")
	viewer := addMember(t, w, owner, "vic", "viewer")
	tenant := tenantIDNamed(t, w, "Ada Foods")
	if got := owner.must(200, "GET", "/v1/money/terminal-days", nil); len(got["days"].([]any)) != 0 || got["next"] != "" || len(got["sources"].([]any)) != 0 {
		t.Fatalf("with no terminal: %v", got)
	}
	log := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	sell := func(ref, status, at string, kobo int64) {
		t.Helper()
		_, err := log.RecordEvent(ctx, tenant, "prod", "opay_business", "main", "pos.sale",
			map[string]any{"reference": ref, "status": status, "amount_kobo": kobo, "fee_kobo": kobo / 200, "settled_kobo": kobo - kobo/200, "terminal": "2033", "occurred_at": at})
		if err != nil {
			t.Fatal(err)
		}
	}
	sell("PAY-1", "approved", "2026-12-21T13:10:00Z", 1000000)
	sell("PAY-2", "pending", "2026-12-21T14:10:00Z", 500000)
	for i := range 15 {
		sell("OLD-"+string(rune('A'+i)), "approved", time.Date(2026, 12, 1+i, 9, 0, 0, 0, time.UTC).Format(time.RFC3339), 100000)
	}
	owner.must(200, "PUT", "/v1/money/terminals", map[string]any{"channel": "opay_business/main", "terminal": "2033", "name": "Counter 1"})

	got := viewer.must(200, "GET", "/v1/money/terminal-days", nil)
	days := got["days"].([]any)
	if d := days[0].(map[string]any); len(days) != 7 || d["day"] != "2026-12-21" || d["name"] != "OPay" || d["reached_kobo"] != float64(995000) || d["pending"] != float64(1) {
		t.Errorf("days: %v", days)
	}
	next, _ := got["next"].(string)
	if older := owner.must(200, "GET", "/v1/money/terminal-days?before="+next, nil); len(older["days"].([]any)) != 7 || older["next"] == "" {
		t.Errorf("older than %s: %v", next, older)
	}
	owner.must(400, "GET", "/v1/money/terminal-days?before=x", nil)
	if got := other.must(200, "GET", "/v1/money/terminal-days", nil); len(got["days"].([]any)) != 0 {
		t.Errorf("another business's: %v", got)
	}

	day := "/v1/money/terminal-days/2026-12-21?channel=opay_business/main"
	one := viewer.must(200, "GET", day, nil)
	if sales := one["sales"].([]any); len(sales) != 2 || sales[1].(map[string]any)["terminal_name"] != "Counter 1" || one["day"].(map[string]any)["sales_kobo"] != float64(1000000) {
		t.Errorf("the day: %v", one)
	}
	other.must(404, "GET", day, nil)
	owner.must(404, "GET", "/v1/money/terminal-days/2026-12-20?channel=opay_business/main", nil)
	owner.must(404, "GET", "/v1/money/terminal-days/x?channel=opay_business/main", nil)

	id := func(i int) string { return one["sales"].([]any)[i].(map[string]any)["entry_id"].(string) }
	p, sale := id(0), "/v1/money/terminal-sales/"+id(1)
	if ask, _ := viewer.must(200, "GET", sale, nil)["ask"].(string); !strings.Contains(ask, "Hello OPay. A sale of ₦10,000 on terminal 2033 at 14:10 on 21 December 2026, reference PAY-1, is approved") {
		t.Errorf("ask: %q", ask)
	}
	other.must(404, "GET", sale, nil)
	owner.must(404, "GET", "/v1/money/terminal-sales/"+uuid.NewString(), nil)
	viewer.must(403, "POST", sale+"/missing", map[string]any{"missing": true})
	other.must(404, "POST", sale+"/missing", map[string]any{"missing": true})
	other.must(404, "POST", sale+"/missing", map[string]any{"missing": false})
	owner.must(400, "POST", sale+"/missing", map[string]any{})
	owner.must(409, "POST", "/v1/money/terminal-sales/"+p+"/missing", map[string]any{"missing": true})
	if got := owner.must(200, "POST", sale+"/missing", map[string]any{"missing": true}); got["missing_at"] == nil {
		t.Errorf("said missing: %v", got)
	}
	if got := owner.must(200, "POST", sale+"/missing", map[string]any{"missing": false}); got["missing_at"] != nil {
		t.Errorf("taken back: %v", got)
	}
	var n int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'money.sale_missing'`, tenant).Scan(&n); err != nil || n != 2 {
		t.Errorf("%d audited, %v", n, err)
	}
}
