package api_test

import (
	"context"
	"testing"

	"github.com/israel-duff/taskiem/connectors/payrolla/payrollatest"
)

// A person who prepares payroll does not set their own pay. Adding
// themselves (as the staff member they are, or under their own email), or
// changing the pay of the employee they are linked to, is refused and the
// owners are told. Another person who prepares payroll, or the owner,
// does it; their other details they may still change.
func TestPreparerDoesNotSetTheirOwnPay(t *testing.T) {
	w := newPayrollaWorld(t)
	team := payrollatest.NewTeam(w.fake)
	team.AddAccount("058", "0123456789", "TUNDE BAYO")
	owner := w.tenant(t, "Amara Foods", "ngozi@amara.test")
	owner.must(201, "PUT", "/v1/roles/preparer", map[string]any{"permissions": []string{"payroll.prepare"}})
	tunde := w.member(t, owner, "tunde@amara.test", "preparer")
	bisi := w.member(t, owner, "bisi@amara.test", "preparer")
	w.connect(t, owner, map[string]any{"mode": "test"})
	alerts := func() int {
		t.Helper()
		var n int
		if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM alerts WHERE tenant_id = $1 AND kind = 'payroll_own_pay'`, tenantID(t, owner)).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	add := func(key string, extra map[string]any) map[string]any {
		body := map[string]any{"key": key, "first_name": "Tunde", "last_name": "Bayo", "phone": "0801 111 2202", "start_date": "2026-12-01",
			"pay":  map[string]any{"gross_kobo": 45000000, "basic_kobo": 30000000, "housing_kobo": 10000000, "pensionable": true},
			"bank": map[string]any{"bank_code": "058", "account_number": "0123456789"}}
		for k, v := range extra {
			body[k] = v
		}
		return body
	}

	// Himself, as the staff member he is.
	if e := tunde.must(403, "POST", "/v1/payroll/team", add("self-1", map[string]any{"staff_user": personID(t, tunde)})); e["code"] != "own_pay" {
		t.Fatalf("added himself: %v", e)
	}
	// Himself as someone new, under his own email.
	if e := tunde.must(403, "POST", "/v1/payroll/team", add("self-2", map[string]any{"email": "Tunde@amara.test"})); e["code"] != "own_pay" {
		t.Fatalf("added himself by email: %v", e)
	}
	if n := alerts(); n != 1 {
		t.Fatalf("%d alerts to the owners, want 1 for the day", n)
	}
	if n := len(tunde.must(200, "GET", "/v1/payroll/team", nil)["team"].([]any)); n != 0 {
		t.Fatalf("%d people in Payrolla", n)
	}

	// Another preparer adds him; he may not then raise his own pay.
	emp := bisi.must(201, "POST", "/v1/payroll/team", add("by-bisi", map[string]any{"staff_user": personID(t, tunde)}))["employee"].(map[string]any)["id"].(string)
	if e := tunde.must(403, "PATCH", "/v1/payroll/team/"+emp, map[string]any{"key": "raise-1", "pay": map[string]any{"gross_kobo": 90000000}}); e["code"] != "own_pay" {
		t.Fatalf("raised his own pay: %v", e)
	}
	if got := team.Employee(emp); got.Pay == nil || got.Pay.Gross != 45000000 {
		t.Fatalf("his pay in Payrolla: %+v", got.Pay)
	}
	if n := alerts(); n != 2 {
		t.Fatalf("%d alerts to the owners, want 2", n)
	}
	// His department is his to correct; his pay is another's to change.
	tunde.must(200, "PATCH", "/v1/payroll/team/"+emp, map[string]any{"key": "dept-1", "department": "Kitchen"})
	bisi.must(200, "PATCH", "/v1/payroll/team/"+emp, map[string]any{"key": "raise-2", "pay": map[string]any{"gross_kobo": 50000000}})
}
