package api_test

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/ops"
)

// An Owner with nobody to approve what they ask for does what can be
// undone at once, and is told; with a second Owner who can approve, it
// takes two again, and one turned off a moment ago does not make the other
// alone.
func TestAnOwnerAloneActsAtOnce(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	mail := &fakeMail{}
	w.srv.Alerts = &alerts.Alerter{Pool: w.env.Store.Pool, Secrets: w.env.Vault, Mailer: mail, From: "alerts@taskiem.test"}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	ada, ak := enrolOperator(t, w, "ada@taskiem.test", ops.Owner)
	sup, sk := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	alone := func(c *opsClient) any { t.Helper(); return c.must(200, "GET", "/v1/ops/me", nil)["alone"] }
	if alone(ada) != true || alone(sup) != false {
		t.Error("who is alone")
	}

	good := map[string]any{"name": "Bola Ade", "roles": []string{"owner"}}
	if out := ada.must(201, "POST", "/v1/ops/requests", map[string]any{"kind": "staff.invite", "target": "bola@taskiem.test", "reason": "Our second Owner", "detail": good,
		"step_up": ada.stepUp(ak, "ops.request.ask", "staff.invite/bola@taskiem.test")}); out["state"] != "approved" || out["link"] != "sent" {
		t.Fatalf("alone, at once: %v", out)
	}
	if p := ada.staff()["bola@taskiem.test"]; p == nil || p["status"] != "active" {
		t.Fatalf("not added: %v", p)
	}
	d := ada.requests("decided")[0].(map[string]any)
	if d["alone"] != true || d["state"] != "approved" || d["decided_by"] != "ada@taskiem.test" {
		t.Errorf("shown as: %v", d)
	}
	// Nobody but the Owner: another role's request needs someone else.
	acme := tenantOf(t, w.tenant(t, "Acme", "owner@acme.test"))
	q := sup.askTo(sk, 201, "business.suspend", acme, "x", nil)
	sup.decide(sk, 403, q, "approve", "")
	ada.decide(ak, 200, q, "approve", "")

	// Bola has a passkey, and approves nothing for a day: Ada is alone still.
	tok := lastLink(t, mail)
	bola, bk := opsEnrolWith(t, w, "bola@taskiem.test", tok)
	if alone(ada) != true || alone(bola) != false {
		t.Error("a new Owner ends it before they can approve")
	}
	q = sup.askTo(sk, 201, "business.resume", acme, "Settled", nil)
	if v := bola.requests("waiting")[0].(map[string]any); v["decides"] != true || v["approves_from"] == nil {
		t.Errorf("a new Owner is told from when: %v", v)
	}
	if out := bola.decide(bk, 403, q, "approve", ""); !strings.Contains(out["error"].(string), "first 24 hours") {
		t.Errorf("approved on their first day: %v", out)
	}
	adaID := ada.staff()["ada@taskiem.test"]["id"]
	bola.turnOff(bk, 403, adaID, "x")

	// Past it, it takes two.
	exec(`UPDATE operators SET approves_from = now() - interval '1 minute' WHERE email = 'bola@taskiem.test'`)
	if alone(ada) != false {
		t.Error("alone with a second Owner")
	}
	bola.decide(bk, 200, q, "approve", "")
	q = ada.askTo(ak, 201, "staff.roles", "sup@taskiem.test", "x", map[string]any{"roles": []string{"finance"}})
	ada.decide(ak, 403, q, "approve", "")
	if got := toJSON(ada.staff()["sup@taskiem.test"]["roles"]); got != `["support"]` {
		t.Errorf("one of two changed a role: %s", got)
	}
	ada.decide(ak, 200, q, "withdraw", "")

	// A role they had not begins their day again; fewer do not.
	from := func() (at time.Time) {
		t.Helper()
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT approves_from FROM operators WHERE email = 'sup@taskiem.test'`).Scan(&at); err != nil {
			t.Fatal(err)
		}
		return at
	}
	set := func(roles ...ops.Role) {
		t.Helper()
		if err := ops.SetRoles(ctx, w.env.Store.Pool, "sup@taskiem.test", roles, "cli:test"); err != nil {
			t.Fatal(err)
		}
	}
	set(ops.Support, ops.Moderator)
	if time.Until(from()) < 23*time.Hour {
		t.Error("a new role approves at once")
	}
	exec(`UPDATE operators SET approves_from = now() - interval '1 minute' WHERE email = 'sup@taskiem.test'`)
	set(ops.Support)
	if time.Until(from()) > 0 {
		t.Error("fewer roles began the day again")
	}

	// Turning the other Owner off, or their passkey going, does not make one
	// alone for a day.
	if _, err := ops.Reset(ctx, w.env.Store.Pool, "bola@taskiem.test", "cli:test"); err != nil {
		t.Fatal(err)
	}
	if alone(ada) != false {
		t.Error("alone once the other's passkey was reset")
	}
	ada.turnOff(ak, 200, ada.staff()["bola@taskiem.test"]["id"], "Left")
	if alone(ada) != false {
		t.Error("alone at once after turning the other off")
	}
	w.srv.WaitBackground()
	if s := strings.Join(mail.all(), "\n"); !strings.Contains(s, "you did this alone") || !strings.Contains(s, "someone was turned off") {
		t.Errorf("who was told: %s", s)
	}
	roles := map[string]any{"roles": []string{"finance"}}
	ada.askTo(ak, 409, "staff.roles", "sup@taskiem.test", "x", roles)
	exec(`UPDATE operators SET disabled_at = now() - interval '25 hours' WHERE email = 'bola@taskiem.test'`)
	ada.askTo(ak, 403, "staff.roles", "ada@taskiem.test", "never one's own", roles)
	ada.askTo(ak, 201, "staff.roles", "sup@taskiem.test", "x", roles)
	if got := toJSON(ada.staff()["sup@taskiem.test"]["roles"]); got != `["finance"]` {
		t.Errorf("alone again: %s", got)
	}
	var n int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action = 'ops.request.approved' AND actor_id = 'operator:ada@taskiem.test' AND detail->>'alone' = 'true'`).Scan(&n); err != nil || n != 2 {
		t.Errorf("done alone, on the record: %d of 2 (%v)", n, err)
	}
}

// What cannot be undone waits a day, can be stopped until then, is done by
// itself after it, and says so when it cannot be done.
func TestWhatCannotBeUndoneWaitsADay(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	mail := &fakeMail{}
	w.srv.Alerts = &alerts.Alerter{Pool: w.env.Store.Pool, Secrets: w.env.Vault, Mailer: mail, From: "alerts@taskiem.test"}
	t.Cleanup(api.OpsKindForGood("business.suspend"))
	id := tenantOf(t, w.tenant(t, "Acme", "owner@acme.test"))
	ada, ak := enrolOperator(t, w, "ada@taskiem.test", ops.Owner)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	tick := func() error { t.Helper(); err := w.srv.StaffRequestsTick(ctx); w.srv.WaitBackground(); return err }
	status := func() (s string) {
		t.Helper()
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status FROM tenants WHERE id = $1`, id).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	dayPassed := func(q string) {
		t.Helper()
		exec(`UPDATE operator_requests SET asked_at = asked_at - interval '25 hours', expires_at = expires_at - interval '25 hours', goes_at = goes_at - interval '25 hours' WHERE id = $1`, q)
	}

	q := ada.askTo(ak, 201, "business.suspend", id, "Fraud", nil)
	v := ada.requests("waiting")[0].(map[string]any)
	at, err := time.Parse(time.RFC3339, v["goes_at"].(string))
	if err != nil || time.Until(at) < 23*time.Hour || time.Until(at) > 24*time.Hour {
		t.Errorf("goes at %v (%v)", v["goes_at"], err)
	}
	ada.decide(ak, 403, q, "approve", "")
	ada.decide(ak, 403, q, "refuse", "x")
	if err := tick(); err != nil || status() != "active" {
		t.Fatalf("before its day: %s (%v)", status(), err)
	}
	if s := strings.Join(mail.all(), "\n"); !strings.Contains(s, "goes through in 24 hours") {
		t.Error("not told straight away")
	}
	// Stopped.
	ada.decide(ak, 200, q, "withdraw", "")
	dayPassed(q)
	if err := tick(); err != nil || status() != "active" {
		t.Fatalf("done after it was stopped: %s (%v)", status(), err)
	}

	// Someone with the role approves it sooner.
	mod, mk := enrolOperator(t, w, "mod@taskiem.test", ops.Moderator)
	q = ada.askTo(ak, 201, "business.suspend", id, "Fraud", nil)
	mod.decide(mk, 200, q, "approve", "")
	if status() != "suspended" {
		t.Error("not done when approved")
	}
	ada.must(200, "POST", "/v1/ops/tenants/"+id+"/resume", map[string]any{"reason": "x", "step_up": ada.stepUp(ak, "ops.tenant.resume", id)})

	// A second Owner who can approve meanwhile: it needs them.
	q = ada.askTo(ak, 201, "business.suspend", id, "Fraud", nil)
	dayPassed(q)
	enrolOperator(t, w, "bola@taskiem.test", ops.Owner)
	if err := tick(); err != nil || status() != "active" {
		t.Fatalf("one of two Owners' went through: %s (%v)", status(), err)
	}
	if v := ada.requests("waiting")[0].(map[string]any); v["goes_at"] != nil {
		t.Errorf("says it goes through by itself: %v", v)
	}
	exec(`UPDATE operators SET status = 'disabled', disabled_at = now() - interval '2 days', disabled_by = 'x' WHERE email = 'bola@taskiem.test'`)

	// It cannot be done: said once, and tried again later.
	exec(`UPDATE tenants SET status = 'deleted' WHERE id = $1`, id)
	before := len(mail.all())
	if err := tick(); err == nil {
		t.Error("a request that could not be done says nothing")
	}
	if v := ada.requests("waiting")[0].(map[string]any); !strings.Contains(v["fault"].(string), "deleted") {
		t.Errorf("why not: %v", v)
	}
	if err := tick(); err != nil {
		t.Errorf("tried again at once: %v", err)
	}
	exec(`UPDATE operator_requests SET tried_at = now() - interval '11 minutes' WHERE id = $1`, q)
	if err := tick(); err == nil {
		t.Error("not tried again")
	}
	if n := len(mail.all()); n != before+1 {
		t.Errorf("told %d times that it could not be done", n-before)
	}
	exec(`UPDATE tenants SET status = 'active' WHERE id = $1`, id)
	exec(`UPDATE operator_requests SET tried_at = now() - interval '11 minutes' WHERE id = $1`, q)
	if err := tick(); err != nil || status() != "suspended" {
		t.Fatalf("after its day: %s (%v)", status(), err)
	}
	if s := strings.Join(mail.all(), "\n"); !strings.Contains(s, "your request went through") {
		t.Error("not told that it was done")
	}
	if err := tick(); err != nil {
		t.Errorf("done twice: %v", err)
	}
	var n int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'tenant.suspend' AND actor_id = 'operator:ada@taskiem.test'`, id).Scan(&n); err != nil || n != 1 {
		t.Errorf("in the business's record as hers: %d (%v)", n, err)
	}
}

// An authority's request an Owner alone recorded is approved a day later,
// unless they refuse it.
func TestALawfulRequestAloneWaitsADay(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	ada, ak := enrolOperator(t, w, "ada@taskiem.test", ops.Owner)
	person := uuid.New()
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO users (id, email, name) VALUES ($1, 'chi@example.com', 'Chi')`, person); err != nil {
		t.Fatal(err)
	}
	record := func() string {
		t.Helper()
		out := ada.must(201, "POST", "/v1/ops/lawful-requests", map[string]any{"authority": "The court", "reference": "FHC/1", "legal_basis": "An order", "person_id": person,
			"from": time.Now().Add(-48 * time.Hour), "to": time.Now(), "received_at": time.Now(), "step_up": ada.stepUp(ak, "ops.lawful.record", person.String())})["request"].(map[string]any)
		if out["goes_at"] == nil {
			t.Errorf("not told when: %v", out)
		}
		return out["id"].(string)
	}
	state := func(id string) any {
		t.Helper()
		return ada.must(200, "GET", "/v1/ops/lawful-requests/"+id, nil)["request"].(map[string]any)["state"]
	}
	a, b := record(), record()
	ada.must(403, "POST", "/v1/ops/lawful-requests/"+a+"/approve", map[string]any{"step_up": ada.stepUp(ak, "ops.lawful.approve", a)})
	ada.must(200, "POST", "/v1/ops/lawful-requests/"+b+"/refuse", map[string]any{"reason": "Not a proper order", "step_up": ada.stepUp(ak, "ops.lawful.refuse", b)})
	if err := w.srv.StaffRequestsTick(ctx); err != nil || state(a) != "recorded" {
		t.Fatalf("before its day: %v (%v)", state(a), err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE lawful_requests SET recorded_at = recorded_at - interval '25 hours'`); err != nil {
		t.Fatal(err)
	}
	if err := w.srv.StaffRequestsTick(ctx); err != nil || state(a) != "approved" || state(b) != "refused" {
		t.Fatalf("after it: %v, %v (%v)", state(a), state(b), err)
	}
}

// lastLink is the token of the last sign-in link emailed.
func lastLink(t *testing.T, mail *fakeMail) string {
	t.Helper()
	all := regexp.MustCompile(`/ops/enrol#([\w-]+)`).FindAllStringSubmatch(strings.ReplaceAll(strings.Join(mail.all(), "\n"), "=\r\n", ""), -1)
	if len(all) == 0 {
		t.Fatal("no link was sent")
	}
	return all[len(all)-1][1]
}
