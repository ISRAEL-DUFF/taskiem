package api_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/forms"
)

const survey = `{"schema":"wd/v1","id":"wf_survey","version":1,"name":"Survey",
 "trigger":{"type":"form","config":{"title":"Win a phone","access":"public"}},
 "inputs":{"schema":{"type":"object","properties":{"name":{"type":"string"}}}},
 "steps":[{"id":"n","type":"transform","config":{"output":{"x":1}}}]}`

// Staff stop a hosted form: it is gone from its address and takes
// nothing, its business cannot reopen it, sell with it or publish it back,
// and its reports are acted on. Restored, it is as it was, its reports
// dismissed.
func TestOpsStopsAForm(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	keys, _ := forms.NewKeys(bytes.Repeat([]byte{5}, 32))
	w.srv.Forms = &forms.Service{Pool: w.env.DB.App, Vault: w.env.Vault, Keys: keys, Start: w.env.Store.Start, Retention: w.env.Store.Retention,
		Signal: w.env.Store.DeliverSignalOnce, FormHost: "forms.shops.taskiem.test", AppURL: "https://app.taskiem.test"}
	op, a := enrolOperator(t, w, "reviewer@taskiem.test")
	owner := w.tenant(t, "Bisi Bags", "bisi@bags.test")
	tenant := tenantOf(t, owner)
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET email_verified_at = now()`); err != nil {
		t.Fatal(err)
	}
	wf := publishFlow(t, owner, survey)
	form := func() map[string]any {
		t.Helper()
		for _, x := range owner.must(200, "GET", "/v1/forms", nil)["forms"].([]any) {
			if f := x.(map[string]any); f["environment"] == "prod" {
				return f
			}
		}
		t.Fatal("no form")
		return nil
	}
	id, public := form()["id"].(string), form()["public_id"].(string)
	pub := w.env.DB.PublicPool(t, 1)
	served := func() bool {
		t.Helper()
		var doc []byte
		if err := pub.QueryRow(ctx, `SELECT taskiem_public_form($1)`, public).Scan(&doc); err != nil {
			t.Fatal(err)
		}
		return doc != nil
	}
	takes := func() bool {
		t.Helper()
		ref, idem := uuid.NewString()[:8], sha256.Sum256([]byte(uuid.NewString()))
		var got *uuid.UUID
		if err := pub.QueryRow(ctx, `SELECT taskiem_public_form_submit($1, NULL, NULL, NULL, $2, $3, $3, '\x00')`, id, ref, idem[:]).Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got != nil
	}
	h := sha256.Sum256([]byte("a stranger"))
	report := func() {
		t.Helper()
		var ok bool
		if err := pub.QueryRow(ctx, `SELECT taskiem_public_report('form', $1, 'scam', 'asks for my PIN', NULL, $2)`, public, h[:]).Scan(&ok); err != nil || !ok {
			t.Fatalf("report: %v %v", ok, err)
		}
	}
	act := func(status int, action, reason string) map[string]any {
		t.Helper()
		return op.must(status, "POST", "/v1/ops/forms/"+id+"/"+action, map[string]any{"reason": reason, "step_up": op.stepUp(a, "ops.form."+action, id)})
	}
	reports := func(status string) []any {
		t.Helper()
		return op.must(200, "GET", "/v1/ops/reports?status="+status, nil)["reports"].([]any)
	}

	// The report says which form, and staff find it by its address, its id
	// or its business.
	report()
	if r := reports("open"); len(r) != 1 || r[0].(map[string]any)["form_title"] != "Win a phone" || r[0].(map[string]any)["form_public_id"] != public ||
		r[0].(map[string]any)["site_status"] != "live" || r[0].(map[string]any)["site_id"] != id {
		t.Fatalf("the report: %v", r)
	}
	for _, q := range []string{"https://forms.shops.taskiem.test/f/" + public + "?src=wa", "https://forms.shops.taskiem.test/embed/f/" + public, public, id, tenant} {
		got := op.must(200, "GET", "/v1/ops/forms?q="+strings.NewReplacer(":", "%3A", "/", "%2F", "?", "%3F", "=", "%3D").Replace(q), nil)["forms"].([]any)
		// The business has the form in its test environment too.
		if want := map[bool]int{true: 2, false: 1}[q == tenant]; len(got) != want || got[0].(map[string]any)["id"] != id || got[0].(map[string]any)["reporters"] != float64(1) || got[0].(map[string]any)["business"] != "Bisi Bags" {
			t.Fatalf("by %s: %v", q, got)
		}
	}
	op.must(422, "GET", "/v1/ops/forms", nil)
	owner.must(401, "GET", "/v1/ops/forms?q="+tenant, nil)

	// Stopping needs a reason and a passkey for this form and this action.
	act(422, "suspend", " ")
	op.must(403, "POST", "/v1/ops/forms/"+id+"/suspend", map[string]any{"reason": "It asks for PINs"})
	op.must(403, "POST", "/v1/ops/forms/"+id+"/suspend", map[string]any{"reason": "It asks for PINs", "step_up": op.stepUp(a, "ops.form.restore", id)})
	other := uuid.NewString()
	op.must(404, "POST", "/v1/ops/forms/"+other+"/suspend", map[string]any{"reason": "It asks for PINs", "step_up": op.stepUp(a, "ops.form.suspend", other)})
	act(409, "restore", "")
	owner.must(200, "PATCH", "/v1/forms/"+id, map[string]any{"status": "live"})
	if !served() || !takes() {
		t.Fatal("the form was stopped without a passkey")
	}

	act(200, "suspend", "It asks for PINs")
	if served() || takes() {
		t.Fatal("a stopped form is still open")
	}
	if f := form(); f["status"] != "suspended" || f["suspended_reason"] != "It asks for PINs" {
		t.Fatalf("the owner sees: %v", f)
	}
	if r := reports("actioned"); len(r) != 1 || len(reports("open")) != 0 || r[0].(map[string]any)["site_status"] != "suspended" {
		t.Fatalf("its report: %v", r)
	}
	act(409, "suspend", "Again")
	// The business cannot open it again, by its switch, by selling with it
	// or by publishing the workflow again.
	owner.must(409, "PATCH", "/v1/forms/"+id, map[string]any{"status": "live"})
	owner.must(201, "POST", "/v1/workflows/"+wf+"/versions", map[string]any{"definition": json.RawMessage(strings.Replace(survey, "Win a phone", "Win a car", 1))})
	owner.must(200, "POST", "/v1/workflows/"+wf+"/versions/2/publish", nil)
	if served() || form()["status"] != "suspended" {
		t.Fatal("publishing again opened a stopped form")
	}

	// Restored: as it was, nothing kept of the suspension, its reports
	// dismissed.
	report()
	act(200, "restore", "")
	if f := form(); f["status"] != "live" || f["suspended_reason"] != nil || !served() || !takes() {
		t.Fatalf("restored: %v", f)
	}
	if len(reports("open")) != 0 || len(reports("dismissed")) != 1 {
		t.Fatalf("restored, its reports: %v", reports("all"))
	}
	// A paused form comes back paused.
	owner.must(200, "PATCH", "/v1/forms/"+id, map[string]any{"status": "paused"})
	act(200, "suspend", "Checking")
	if out := act(200, "restore", ""); out["status"] != "paused" {
		t.Fatalf("a paused form came back %v", out)
	}
	// One whose workflow was taken out meanwhile comes back closed.
	owner.must(200, "PATCH", "/v1/forms/"+id, map[string]any{"status": "live"})
	act(200, "suspend", "Checking")
	if _, err := w.env.DB.Admin.Exec(ctx, `DELETE FROM triggers WHERE workflow_id = $1`, wf); err != nil {
		t.Fatal(err)
	}
	if out := act(200, "restore", ""); out["status"] != "closed" {
		t.Fatalf("a form with no workflow live came back %v", out)
	}

	for who, chain := range map[string]string{"platform": toJSON(op.must(200, "GET", "/v1/ops/audit", nil)), "business": toJSON(owner.must(200, "GET", "/v1/audit", nil))} {
		for _, x := range []string{"form.suspend", "form.restore", "It asks for PINs"} {
			if !strings.Contains(chain, x) {
				t.Errorf("no %s in the %s's chain", x, who)
			}
		}
	}
}

// Staff take a Verified badge away: the page shows it no more, payment
// when ordering stops on the published page too, a proved phone stays
// proved, the record is kept, and the business may ask again.
func TestOpsRemovesAVerification(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	w.srv.PublicHosts = []string{"shops.taskiem.test"}
	op, a := enrolOperator(t, w, "reviewer@taskiem.test")
	owner := w.tenant(t, "Bisi Bags", "bisi@bags.test")
	tenant := tenantOf(t, owner)
	remove := func(status int, reason string) map[string]any {
		t.Helper()
		return op.must(status, "POST", "/v1/ops/tenants/"+tenant+"/verification/remove", map[string]any{"reason": reason, "step_up": op.stepUp(a, "ops.verification.remove", tenant)})
	}
	verifyPhone(t, w, owner)
	remove(409, "It is not verified")
	verifyPhone(t, w, owner, "business", "agent_onboarded")
	owner.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "bisi-bags",
		"draft": map[string]any{"name": "Bisi Bags", "tagline": "Bags for every day", "phone": "0803 123 4567", "template": "bold", "accent": "orange"}})
	owner.must(200, "POST", "/v1/storefront/publish", nil)
	// As its forms would be: an order form paid when ordering with a
	// commitment fee, and a ticket form, on the published page.
	set := func(q string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	actions := `[{"kind":"order","label":"Order now","payment":"at_order","commitment_kobo":50000},{"kind":"tickets","label":"Buy tickets","payment":"at_order"},{"kind":"enquiry","label":"Ask","payment":"none"}]`
	set(`INSERT INTO storefront_actions (storefront_id, tenant_id, kind, label, enabled, payment, options)
		SELECT s.id, s.tenant_id, k, 'Go', true, 'at_order', '{"commitment_kobo": 50000}' FROM storefronts s, unnest(ARRAY['order', 'tickets']) k WHERE s.tenant_id = $1`, tenant)
	set(`UPDATE storefront_snapshots SET model = jsonb_set(jsonb_set(model, '{actions}', $2::jsonb), '{fronts,0,actions}', $2::jsonb) WHERE tenant_id = $1`, tenant, actions)
	pub := w.env.DB.PublicPool(t, 1)
	page := func() (verified bool, model string, version int) {
		t.Helper()
		var sf string
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id::text FROM storefronts WHERE tenant_id = $1`, tenant).Scan(&sf); err != nil {
			t.Fatal(err)
		}
		if err := pub.QueryRow(ctx, `SELECT verified, model::text, version FROM taskiem_public_storefront($1)`, sf).Scan(&verified, &model, &version); err != nil {
			t.Fatal(err)
		}
		return verified, model, version
	}
	was, model, before := page()
	if !was || !strings.Contains(model, "at_order") {
		t.Fatalf("before: %v %s", was, model)
	}
	// The draft the owner has not published stays unpublished.
	owner.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "bisi-bags",
		"draft": map[string]any{"name": "Bisi Bags", "tagline": "Not yet said", "phone": "0803 123 4567", "template": "bold", "accent": "orange"}})

	remove(422, "")
	op.must(403, "POST", "/v1/ops/tenants/"+tenant+"/verification/remove", map[string]any{"reason": "Not theirs"})
	if v, _, _ := page(); !v {
		t.Fatal("the badge went without a passkey")
	}
	if out := remove(200, "The CAC number is another company's"); out["pay_on_order_stopped"] != true {
		t.Fatalf("removed: %v", out)
	}
	is, model, after := page()
	if is || strings.Contains(model, "at_order") || strings.Contains(model, "commitment_kobo") || strings.Contains(model, "tickets") ||
		strings.Contains(model, "Not yet said") || !strings.Contains(model, "after_accept") || !strings.Contains(model, "enquiry") || after != before+1 {
		t.Fatalf("after: verified %v, version %d to %d, %s", is, before, after, model)
	}
	var payment string
	var fee *string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT payment, options->>'commitment_kobo' FROM storefront_actions WHERE tenant_id = $1 AND kind = 'order'`, tenant).Scan(&payment, &fee); err != nil ||
		payment != "after_accept" || fee != nil {
		t.Fatalf("the order form: %s %v %v", payment, fee, err)
	}
	var tickets bool
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT enabled FROM storefront_actions WHERE tenant_id = $1 AND kind = 'tickets'`, tenant).Scan(&tickets); err != nil || tickets {
		t.Fatalf("the ticket form is on: %v %v", tickets, err)
	}
	trust := owner.must(200, "GET", "/v1/storefront/trust", nil)["verification"].(map[string]any)
	if trust["phone"] != true || trust["business"] != false || trust["agent_onboarded"] != false {
		t.Fatalf("what is left: %v", trust)
	}
	owner.must(409, "PUT", "/v1/storefront/actions/order", map[string]any{"enabled": true, "payment": "at_order"})
	remove(409, "Again")

	// Staff see what was given and what was taken away, by whom and why.
	v := op.must(200, "GET", "/v1/ops/tenants/"+tenant, nil)["verification"].(map[string]any)
	gone := v["removed"].([]any)
	if v["business"] != false || len(v["given"].([]any)) != 1 || len(gone) != 2 || gone[0].(map[string]any)["reason"] != "The CAC number is another company's" ||
		gone[0].(map[string]any)["removed_by"] != "operator:reviewer@taskiem.test" {
		t.Fatalf("the business's page: %v", v)
	}
	for _, chain := range []string{toJSON(op.must(200, "GET", "/v1/ops/audit", nil)), toJSON(owner.must(200, "GET", "/v1/audit", nil))} {
		if !strings.Contains(chain, "The CAC number is another company's") {
			t.Errorf("not in the chain: %s", chain)
		}
	}
	// Only an operators' transaction takes one away.
	if _, err := w.env.DB.App.Exec(ctx, `SELECT taskiem_ops_unverify($1, 'x', 'y')`, tenant); err == nil {
		t.Fatal("the app's own role took a verification away")
	}
	owner.must(202, "POST", "/v1/storefront/verification", map[string]any{"legal_name": "Bisi Bags Ltd", "address": "14 Balogun St, Lagos"})
}
