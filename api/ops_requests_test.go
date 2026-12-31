package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/webauthn/webauthntest"
)

// askTo asks for kind on target, and returns the request's id.
func (c *opsClient) askTo(a *webauthntest.Authenticator, want int, kind, target, reason string, detail map[string]any) string {
	c.t.Helper()
	out := c.must(want, "POST", "/v1/ops/requests", map[string]any{"kind": kind, "target": target, "reason": reason, "detail": detail,
		"step_up": c.stepUp(a, "ops.request.ask", kind+"/"+target)})
	id, _ := out["id"].(string)
	return id
}

func (c *opsClient) decide(a *webauthntest.Authenticator, want int, id, decision, note string) map[string]any {
	c.t.Helper()
	return c.must(want, "POST", "/v1/ops/requests/"+id+"/"+decision, map[string]any{"note": note, "step_up": c.stepUp(a, "ops.request."+decision, id)})
}

func (c *opsClient) requests(state string) []any {
	c.t.Helper()
	return c.must(200, "GET", "/v1/ops/requests?state="+state, nil)["requests"].([]any)
}

// Support asks for a business to be suspended, and a Moderator does it by
// approving: never the one who asked, once, with both on the record.
func TestASecondPersonApproves(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	mail := &fakeMail{}
	w.srv.Alerts = &alerts.Alerter{Pool: w.env.Store.Pool, Secrets: w.env.Vault, Mailer: mail, From: "alerts@taskiem.test"}
	acme := w.tenant(t, "Acme", "owner@acme.test")
	id := tenantOf(t, acme)
	sup, sk := enrolOperator(t, w, "support@taskiem.test", ops.Support)
	mod, mk := enrolOperator(t, w, "mod@taskiem.test", ops.Moderator)
	eng, ek := enrolOperator(t, w, "eng@taskiem.test", ops.Engineer)

	// Asking takes the role, a reason, a passkey for this, and a business.
	if out := eng.askTo(ek, 403, "business.suspend", id, "x", nil); out != "" {
		t.Error("an engineer asked")
	}
	sup.must(403, "POST", "/v1/ops/tenants/"+id+"/suspend", map[string]any{"reason": "x", "step_up": sup.stepUp(sk, "ops.tenant.suspend", id)})
	sup.must(422, "POST", "/v1/ops/requests", map[string]any{"kind": "business.suspend", "target": id, "reason": " "})
	sup.must(403, "POST", "/v1/ops/requests", map[string]any{"kind": "business.suspend", "target": id, "reason": "x"})
	sup.must(400, "POST", "/v1/ops/requests", map[string]any{"kind": "business.delete", "target": id, "reason": "x"})
	sup.askTo(sk, 404, "business.suspend", uuid.NewString(), "x", nil)
	sup.askTo(sk, 409, "business.resume", id, "it is not suspended", nil)
	sup.askTo(sk, 400, "business.suspend", id, "a\x00b", nil)
	q := sup.askTo(sk, 201, "business.suspend", id, "Selling fake phones", nil)
	sup.askTo(sk, 409, "business.suspend", strings.ToUpper(id), "again", nil)
	w.srv.WaitBackground()
	if s := toJSON(mail.all()); !strings.Contains(s, "a request waits for you") || !strings.Contains(s, "mod@taskiem.test") ||
		strings.Contains(s, "eng@taskiem.test") || strings.Contains(s, "Acme") || strings.Contains(s, "fake phones") {
		t.Errorf("who was told, and what: %s", s)
	}

	// A business with another's id in its name does not hide it, and who gave
	// a badge is for those who look after them.
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), 'Not '||id, plan_id FROM tenants WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if out := sup.must(200, "GET", "/v1/ops/tenants/"+id, nil); out["verification"] != nil {
		t.Errorf("Support reads badge records: %v", out["verification"])
	}
	if out := mod.must(200, "GET", "/v1/ops/tenants/"+id, nil); out["verification"] == nil {
		t.Error("a Moderator does not")
	}

	// Each sees what concerns them.
	mine := sup.requests("waiting")
	if len(mine) != 1 || mine[0].(map[string]any)["mine"] != true || mine[0].(map[string]any)["decides"] != false {
		t.Errorf("the one who asked sees: %v", mine)
	}
	theirs := mod.requests("waiting")
	if len(theirs) != 1 || theirs[0].(map[string]any)["decides"] != true || theirs[0].(map[string]any)["target_name"] != "Acme" ||
		theirs[0].(map[string]any)["reason"] != "Selling fake phones" {
		t.Errorf("the one who decides sees: %v", theirs)
	}
	if n := eng.requests("waiting"); len(n) != 0 {
		t.Errorf("an engineer sees: %v", n)
	}

	// Not by who asked, whatever roles they are given since; nor by someone
	// whose role does not include it; nor with a passkey for something else.
	sup.decide(sk, 403, q, "approve", "")
	eng.decide(ek, 403, q, "approve", "")
	eng.decide(ek, 403, q, "withdraw", "")
	if err := ops.SetRoles(ctx, w.env.Store.Pool, "support@taskiem.test", []ops.Role{ops.Owner}, "cli:test"); err != nil {
		t.Fatal(err)
	}
	if out := sup.decide(sk, 403, q, "approve", ""); !strings.Contains(out["error"].(string), "someone else decides") {
		t.Errorf("their own: %v", out)
	}
	mod.must(403, "POST", "/v1/ops/requests/"+q+"/approve", map[string]any{"step_up": mod.stepUp(mk, "ops.request.refuse", q)})
	mod.decide(mk, 422, q, "refuse", "")
	acme.must(200, "GET", "/v1/workflows", nil)

	if out := mod.decide(mk, 200, q, "approve", "Seen the listings"); out["state"] != "approved" {
		t.Errorf("approved: %v", out)
	}
	if st, _ := acme.do("GET", "/v1/workflows", nil); st == 200 {
		t.Error("the business is not suspended")
	}
	// Once.
	mod.decide(mk, 409, q, "approve", "")
	sup.decide(sk, 409, q, "withdraw", "")
	done := sup.requests("decided")
	if len(done) != 1 || done[0].(map[string]any)["decided_by"] != "mod@taskiem.test" || done[0].(map[string]any)["note"] != "Seen the listings" {
		t.Errorf("decided: %v", done)
	}
	// On the record: who asked, who approved, and it in the business's own.
	var n int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE (action = 'ops.request.ask' AND actor_id = 'operator:support@taskiem.test'
		OR action = 'ops.request.approved' AND actor_id = 'operator:mod@taskiem.test' AND detail->>'asked_by' = 'support@taskiem.test'
		OR action = 'tenant.suspend' AND tenant_id = $1 AND detail->>'asked_by' = 'support@taskiem.test' AND detail->>'reason' = 'Selling fake phones'
		OR action = 'ops.tenant.suspend') AND (target = $2)`, id, id).Scan(&n); err != nil || n != 4 {
		t.Errorf("on the record: %d of 4 (%v)", n, err)
	}
	w.srv.WaitBackground()
	if s := toJSON(mail.all()); !strings.Contains(s, "your request was approved") {
		t.Errorf("the one who asked is told: %s", s)
	}
}

// What stops a request from being approved: it was refused, taken back,
// lapsed, overtaken, or its asker was turned off.
func TestRequestsThatEndOtherwise(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	acme := w.tenant(t, "Acme", "owner@acme.test")
	id := tenantOf(t, acme)
	fin, fk := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	mod, mk := enrolOperator(t, w, "mod@taskiem.test", ops.Moderator)
	ask := func() string { t.Helper(); return fin.askTo(fk, 201, "business.suspend", id, "x", nil) }

	q := ask()
	mod.decide(mk, 200, q, "refuse", "They were right")
	mod.decide(mk, 409, q, "approve", "")
	q = ask()
	mod.decide(mk, 403, q, "withdraw", "")
	fin.decide(fk, 200, q, "withdraw", "")

	// Its week passed: it reads as lapsed, cannot be approved, and the same
	// can be asked for again.
	q = ask()
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE operator_requests SET asked_at = now() - interval '8 days', expires_at = now() - interval '1 day' WHERE id = $1`, q); err != nil {
		t.Fatal(err)
	}
	mod.decide(mk, 409, q, "approve", "")
	if n := mod.requests("waiting"); len(n) != 0 {
		t.Errorf("a lapsed request waits: %v", n)
	}
	if d := mod.requests("decided"); d[0].(map[string]any)["state"] == "waiting" || !strings.Contains(toJSON(d), `"lapsed"`) {
		t.Errorf("decided: %v", d)
	}

	// Done meanwhile: approving says so, and nothing is half done.
	q = ask()
	setStatus := func(status string) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE tenants SET status = $2 WHERE id = $1`, id, status); err != nil {
			t.Fatal(err)
		}
	}
	setStatus("deleted")
	mod.decide(mk, 409, q, "approve", "")
	if n := mod.requests("waiting"); len(n) != 1 {
		t.Errorf("one that could not be done is not waiting still: %v", n)
	}
	setStatus("active")

	// Done from the business's page: what waited about it is settled, so an
	// old request never undoes a newer change.
	mod.must(200, "POST", "/v1/ops/tenants/"+id+"/suspend", map[string]any{"reason": "faster", "step_up": mod.stepUp(mk, "ops.tenant.suspend", id)})
	mod.decide(mk, 409, q, "approve", "")
	if n := mod.requests("waiting"); len(n) != 0 {
		t.Errorf("settled, and waiting still: %v", n)
	}
	mod.must(200, "POST", "/v1/ops/tenants/"+id+"/resume", map[string]any{"reason": "again", "step_up": mod.stepUp(mk, "ops.tenant.resume", id)})
	q = ask()
	if err := ops.Disable(ctx, w.env.Store.Pool, "fin@taskiem.test", "cli:test"); err != nil {
		t.Fatal(err)
	}
	// It ended with them, and stays so if they come back.
	if n := mod.requests("waiting"); len(n) != 0 {
		t.Errorf("asked by someone turned off: %v", n)
	}
	old := fk
	fin, fk = enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	opsSignIn(t, w, old, 401) // nor does the passkey they had before
	mod.decide(mk, 409, q, "approve", "")

	// Asked by someone who may not ask for it any more.
	q = ask()
	if err := ops.SetRoles(ctx, w.env.Store.Pool, "fin@taskiem.test", []ops.Role{ops.Content}, "cli:test"); err != nil {
		t.Fatal(err)
	}
	if out := mod.decide(mk, 409, q, "approve", ""); !strings.Contains(out["error"].(string), "may not ask") {
		t.Errorf("asked by someone moved: %v", out)
	}
	mod.decide(mk, 200, q, "refuse", "They moved")

	// Nobody else to approve it.
	if err := ops.SetRoles(ctx, w.env.Store.Pool, "fin@taskiem.test", []ops.Role{ops.Finance}, "cli:test"); err != nil {
		t.Fatal(err)
	}
	if err := ops.Disable(ctx, w.env.Store.Pool, "mod@taskiem.test", "cli:test"); err != nil {
		t.Fatal(err)
	}
	fin.askTo(fk, 409, "business.suspend", id, "x", nil)
	var status string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status FROM tenants WHERE id = $1`, id).Scan(&status); err != nil || status != "active" {
		t.Errorf("the business is %s (%v)", status, err)
	}
}

// What someone may see of the decided requests is not pushed out by the
// many they may not.
func TestDecidedRequestsAreTheirs(t *testing.T) {
	w := opsWorld(t)
	acme := tenantOf(t, w.tenant(t, "Acme", "owner@acme.test"))
	sup, sk := enrolOperator(t, w, "support@taskiem.test", ops.Support)
	enrolOperator(t, w, "mod@taskiem.test", ops.Moderator)
	eng, _ := enrolOperator(t, w, "eng@taskiem.test", ops.Engineer)
	q := sup.askTo(sk, 201, "business.suspend", acme, "Selling fake phones", nil)
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE operator_requests SET asked_at = now() - interval '8 days', expires_at = now() - interval '1 day' WHERE id = $1`, q); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(context.Background(), `INSERT INTO operator_requests (kind, target, reason, asked_by, expires_at, state)
		SELECT 'staff.roles', 'x' || n, 'x', $1, now(), 'lapsed' FROM generate_series(1, 300) n`, eng.id()); err != nil {
		t.Fatal(err)
	}
	if got := sup.requests("decided"); len(got) != 1 || got[0].(map[string]any)["id"] != q {
		t.Errorf("their own: %d of them", len(got))
	}
	if got := eng.requests("decided"); len(got) != 300 {
		t.Errorf("the engineer's: %d", len(got))
	}
}

// A person's own money space is no business: nothing of its chats and
// links is shown or stopped, and nobody is reminded of its bill.
func TestOwnSpaceHasNoContactOrReminder(t *testing.T) {
	w := opsWorld(t)
	id := tenantOf(t, w.tenant(t, "Tolu", "tolu@tolu.test"))
	ada, ak := enrolOperator(t, w, "ada@taskiem.test", ops.Owner)
	at := "/v1/ops/tenants/" + id
	ada.must(200, "GET", at+"/contact", nil)
	ada.must(200, "GET", at+"/reminder", nil)
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE tenants SET kind = 'personal' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	ada.must(404, "GET", at+"/contact", nil)
	ada.must(404, "POST", at+"/contact/offers/stop", map[string]any{"reason": "x", "step_up": ada.stepUp(ak, "ops.contact.stop", id+"/offers")})
	ada.must(404, "GET", at+"/reminder", nil)
}
