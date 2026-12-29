package api_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/ops"
)

// Finance gives some of a paid invoice back, as credit alone and as money
// with a second person; Support asks, and sends the note again.
func TestStaffGiveSomeOfAnInvoiceBack(t *testing.T) {
	w := opsWorld(t)
	mail := opsBilling(t, w)
	ps := opsPaystack(t, w)
	acme := w.tenant(t, "Acme", "owner@acme.test")
	id := tenantOf(t, acme)
	in := w.owing(t, id)
	sup, sk := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	fin, fk := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	mod, _ := enrolOperator(t, w, "mod@taskiem.test", ops.Moderator)
	inv := in.ID.String()
	path := "/v1/ops/invoices/" + inv

	// Not while it is unpaid.
	fin.change(fk, 409, path+"/credit", "ops.credit.give", inv+"/0/100000", map[string]any{"line": 0, "subtotal_kobo": 1000_00})
	sup.askTo(sk, 409, "billing.note", inv, "It was down", map[string]any{"subtotal_kobo": 1000_00})
	w.paidTo(t, ps, in, id, "aa11", in.TotalKobo)
	given := func(c *opsClient) map[string]any { return c.must(200, "GET", path, nil)["given"].(map[string]any) }
	if g := given(sup); g["left_kobo"] != float64(in.SubtotalKobo) || g["no_credit"] != "" || g["no_note"] != "" || g["by_hand_only"] != "" {
		t.Fatalf("what can be given: %v", g)
	}

	// A plan that is set to end gets no next invoice: said, and refused.
	ends := func(v bool) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE subscriptions SET cancel_at_period_end = $2 WHERE tenant_id = $1`, id, v); err != nil {
			t.Fatal(err)
		}
	}
	ends(true)
	if g := given(fin); !strings.Contains(g["no_credit"].(string), "set to end") {
		t.Errorf("credit for a plan that ends: %v", g["no_credit"])
	}
	fin.change(fk, 409, path+"/credit", "ops.credit.give", inv+"/0/100000", map[string]any{"line": 0, "subtotal_kobo": 1000_00})
	ends(false)
	// Nor does one that is free with no end.
	free := func(status string) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE subscriptions SET status = $2, comp_until = NULL WHERE tenant_id = $1`, id, status); err != nil {
			t.Fatal(err)
		}
	}
	free("comped")
	if g := given(fin); !strings.Contains(g["no_credit"].(string), "free with no end") {
		t.Errorf("credit for a free plan: %v", g["no_credit"])
	}
	fin.change(fk, 409, path+"/credit", "ops.credit.give", inv+"/0/100000", map[string]any{"line": 0, "subtotal_kobo": 1000_00})
	free("active")

	sup.must(403, "POST", path+"/credit", map[string]any{"subtotal_kobo": 1, "reason": "x"})
	// A passkey is for the amount it was asked with.
	if st, _ := fin.do("POST", path+"/credit", map[string]any{"line": 0, "subtotal_kobo": 9000_00, "reason": "x", "step_up": fin.stepUp(fk, "ops.credit.give", inv+"/0/100000")}); st != 401 && st != 403 {
		t.Errorf("another amount: %d", st)
	}
	fin.change(fk, 200, path+"/credit", "ops.credit.give", inv+"/0/100000", map[string]any{"line": 0, "subtotal_kobo": 1000_00})
	w.srv.WaitBackground()
	if !strings.Contains(strings.Join(mail.all(), "\n"), "comes off your next invoice") {
		t.Error("its owner was not told of the credit")
	}
	w.loggedBoth(t, id, inv, "ops.credit.give", "billing.credit")

	mod.must(403, "POST", "/v1/ops/requests", map[string]any{"kind": "billing.note", "target": inv, "reason": "x"})
	sup.askTo(sk, 404, "billing.note", uuid.NewString(), "They asked", map[string]any{"subtotal_kobo": 1})
	sup.askTo(sk, 422, "billing.note", inv, "They asked", map[string]any{"subtotal_kobo": in.SubtotalKobo})
	q := sup.askTo(sk, 201, "billing.note", inv, "They asked", map[string]any{"line": 0, "subtotal_kobo": 2000_00})
	sup.askTo(sk, 409, "billing.note", inv, "They asked", map[string]any{"subtotal_kobo": 1})
	fin.change(fk, 409, path+"/credit", "ops.credit.give", inv+"/all/100", map[string]any{"subtotal_kobo": 100})
	if given(fin)["asked"] != true {
		t.Error("the invoice does not say it was asked for")
	}
	if seen := toJSON(fin.requests("waiting")); !strings.Contains(seen, "₦2,150.00 of "+in.Number+" to Acme") {
		t.Errorf("Finance reads: %s", seen)
	}
	fin.decide(fk, 200, q, "approve", "")
	w.srv.WaitBackground()
	notes := given(fin)["credits"].([]any)
	if len(notes) != 2 || ps.asked != 1 {
		t.Fatalf("given: %v, %d refunds", notes, ps.asked)
	}
	n := notes[1].(map[string]any)
	number, note := n["number"].(string), n["id"].(string)
	if n["total_kobo"] != float64(2150_00) || !strings.HasPrefix(number, "TKM-CN-") {
		t.Errorf("the note: %v", n)
	}
	w.loggedBoth(t, id, inv, "ops.credit.note", "billing.note.issue")
	if all := strings.Join(mail.all(), "\n"); !strings.Contains(all, number+".pdf") {
		t.Error("its owner did not get the note")
	}
	// Its number finds the invoice, and so do the lists.
	for _, q := range []string{"?number=" + number, "?state=credited"} {
		if got := sup.must(200, "GET", "/v1/ops/invoices"+q, nil)["invoices"].([]any); len(got) != 1 {
			t.Errorf("%s: %v", q, got)
		}
	}
	if got := sup.must(200, "GET", "/v1/ops/invoices?state=extra", nil)["invoices"].([]any); len(got) != 0 {
		t.Errorf("with extra use: %v", got)
	}
	// It was emailed a moment ago.
	sup.change(sk, 409, path+"/notes/"+note+"/send", "ops.credit.send", note, map[string]any{})
	sup.must(404, "GET", path+"/notes/"+uuid.NewString()+"/pdf", nil)
	if seen := acme.must(200, "GET", "/v1/billing", nil)["credit_notes"].([]any); len(seen) != 1 || seen[0].(map[string]any)["number"] != number {
		t.Errorf("its business sees: %v", seen)
	}
	pdf := func(h *http.Client, p, token string) int {
		req, _ := http.NewRequest("GET", w.base+p, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := h.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode == 200 && !strings.HasPrefix(string(raw), "%PDF") {
			t.Errorf("%s: %.40q", p, raw)
		}
		return resp.StatusCode
	}
	if pdf(fin.http, path+"/notes/"+note+"/pdf", "") != 200 || pdf(http.DefaultClient, "/v1/billing/credit-notes/"+note, acme.token) != 200 {
		t.Error("no PDF")
	}
	other := w.tenant(t, "Other", "owner@other.test")
	if got := pdf(http.DefaultClient, "/v1/billing/credit-notes/"+note, other.token); got != 404 {
		t.Errorf("another business's: %d", got)
	}
}

// Support reminds a business of its unpaid invoice, and sees every email
// about plans, and to how many.
func TestStaffRemindOfAnUnpaidPlan(t *testing.T) {
	w := opsWorld(t)
	mail := opsBilling(t, w)
	acme := tenantOf(t, w.tenant(t, "Acme", "owner@acme.test"))
	calm := tenantOf(t, w.tenant(t, "Calm", "owner@calm.test"))
	in := w.owing(t, acme)
	sup, sk := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	mod, _ := enrolOperator(t, w, "mod@taskiem.test", ops.Moderator)
	path := "/v1/ops/tenants/" + acme + "/reminder"
	mod.must(403, "GET", path, nil)
	mod.must(403, "GET", "/v1/ops/billing-emails", nil)
	if d := sup.must(200, "GET", path, nil); d["reminder"] == nil || !strings.Contains(toJSON(d["reminder"]), in.Number) {
		t.Fatalf("what it would say: %v", d)
	}
	if d := sup.must(200, "GET", "/v1/ops/tenants/"+calm+"/reminder", nil); !strings.Contains(toJSON(d["reminder"]), "trial ends") {
		t.Errorf("one on trial: %v", d)
	}
	if out := sup.change(sk, 200, path, "ops.invoice.remind", acme, map[string]any{}); out["to"] != float64(1) {
		t.Errorf("sent: %v", out)
	}
	if !strings.Contains(strings.Join(mail.all(), "\n"), "is not paid yet") {
		t.Error("its owner was not reminded")
	}
	sup.change(sk, 409, path, "ops.invoice.remind", acme, map[string]any{})
	w.loggedBoth(t, acme, acme, "ops.invoice.remind", "billing.remind")
	list := sup.must(200, "GET", "/v1/ops/billing-emails?about=reminders", nil)["emails"].([]any)
	if len(list) != 1 {
		t.Fatalf("reminders: %v", list)
	}
	e := list[0].(map[string]any)
	if e["name"] != "Acme" || e["to"] != float64(1) || !strings.Contains(e["subject"].(string), in.Number) || strings.Contains(toJSON(list), "owner@acme.test") {
		t.Errorf("the reminder: %v", e)
	}
	if got := sup.must(200, "GET", "/v1/ops/billing-emails?tenant="+calm, nil)["emails"].([]any); len(got) != 0 {
		t.Errorf("another's: %v", got)
	}
	// Someone's own money space is not reminded of a bill.
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE tenants SET kind = 'personal' WHERE id = $1`, calm); err != nil {
		t.Fatal(err)
	}
	sup.change(sk, 404, "/v1/ops/tenants/"+calm+"/reminder", "ops.invoice.remind", calm, map[string]any{})
}
