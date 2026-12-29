package api_test

import (
	"context"
	"fmt"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/webauthn/webauthntest"
)

// opsBilling turns billing on for an ops world.
func opsBilling(t *testing.T, w *world) *fakeMail {
	t.Helper()
	cfg, err := billing.LoadConfig("../deploy/plans.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := billing.Store(context.Background(), w.env.DB.App, cfg, "test"); err != nil {
		t.Fatal(err)
	}
	mail := &fakeMail{}
	w.env.Store.Billing = true
	w.srv.Billing = &billing.Service{Pool: w.env.DB.App, Store: w.env.Store, Config: cfg, Enabled: true, Mailer: mail, From: "billing@taskiem.test"}
	return mail
}

// change makes a change to a business, with a passkey for op and target.
func (c *opsClient) change(a *webauthntest.Authenticator, want int, path, op, target string, body map[string]any) map[string]any {
	c.t.Helper()
	body["step_up"] = c.stepUp(a, op, target)
	if _, ok := body["reason"]; !ok {
		body["reason"] = "They asked"
	}
	return c.must(want, "POST", path, body)
}

func inDays(n int) string {
	return time.Now().In(time.FixedZone("WAT", 3600)).AddDate(0, 0, n).Format("2006-01-02")
}

// both reports whether action is in the platform's log and the business's
// own, each with the reason.
func (w *world) both(t *testing.T, id, platform, own string) {
	t.Helper()
	var p, o int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT
		(SELECT count(*) FROM audit_log WHERE action = $2 AND target = $1 AND tenant_id <> $1::uuid AND detail::text LIKE '%They asked%'),
		(SELECT count(*) FROM audit_log WHERE action = $3 AND tenant_id = $1::uuid AND detail::text LIKE '%They asked%')`, id, platform, own).Scan(&p, &o); err != nil || p == 0 || o == 0 {
		t.Errorf("%s recorded %d times, %s %d times (%v)", platform, p, own, o, err)
	}
}

// Finance changes a plan, and Support raises a limit, from the business's
// page: each only what its role may.
func TestStaffChangePlansAndTrials(t *testing.T) {
	w := opsWorld(t)
	acme := w.tenant(t, "Acme", "owner@acme.test")
	id := tenantOf(t, acme)
	path := "/v1/ops/tenants/" + id
	fin, fk := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	sup, sk := enrolOperator(t, w, "sup@taskiem.test", ops.Support)

	// No plans here: nothing to change, and the page says so.
	if p := fin.must(200, "GET", path, nil)["plans"].(map[string]any); p["billing"] != false {
		t.Errorf("billing off: %v", p)
	}
	fin.change(fk, 409, path+"/plan/next", "ops.plan.change", id+"/starter", map[string]any{"plan": "starter"})

	mail := opsBilling(t, w)
	acme.must(200, "GET", "/v1/billing", nil) // starts its trial
	side := sup.must(200, "GET", path, nil)["plans"].(map[string]any)
	if side["trial_days"] != float64(14) || len(side["plans"].([]any)) != 0 {
		t.Errorf("what Support is offered: %v %v", side["trial_days"], side["plans"])
	}

	// A trial: Support may; the passkey is for these days and this business.
	sup.change(sk, 403, path+"/trial", "ops.plan.trial", id+"/3", map[string]any{"days": 5})
	sup.change(sk, 422, path+"/trial", "ops.plan.trial", id+"/5", map[string]any{"days": 5, "reason": " "})
	sup.change(sk, 422, path+"/trial", "ops.plan.trial", id+"/15", map[string]any{"days": 15})
	sup.change(sk, 200, path+"/trial", "ops.plan.trial", id+"/5", map[string]any{"days": 5})
	w.both(t, id, "ops.plan.trial", "billing.trial.extend")
	// Finance may choose any plan, on the website or not.
	offered := map[string]bool{}
	for _, p := range fin.must(200, "GET", path, nil)["plans"].(map[string]any)["plans"].([]any) {
		offered[p.(map[string]any)["id"].(string)] = p.(map[string]any)["public"].(bool)
	}
	if !maps.Equal(offered, map[string]bool{"shop": false, "shop_plus": false, "starter": true, "growth": true, "business": false, "enterprise": true}) {
		t.Errorf("what Finance is offered: %v", offered)
	}
	if got := sup.must(200, "GET", path, nil)["plans"].(map[string]any)["trial_days"]; got != float64(9) {
		t.Errorf("days left: %v", got)
	}

	// A plan: Finance, not Support.
	sup.must(403, "POST", path+"/plan/next", map[string]any{"plan": "starter", "reason": "x", "step_up": sup.stepUp(sk, "ops.plan.trial", id)})
	fin.change(fk, 422, path+"/plan/next", "ops.plan.change", id+"/self_hosted", map[string]any{"plan": "self_hosted"})
	fin.change(fk, 200, path+"/plan/next", "ops.plan.change", id+"/starter", map[string]any{"plan": "starter"})
	w.both(t, id, "ops.plan.change", "billing.plan.change")
	for _, until := range []string{"", "tomorrow", inDays(-3), inDays(400)} {
		if st, out := fin.do("POST", path+"/plan/free", map[string]any{"plan": "business", "until": until, "reason": "x",
			"step_up": fin.stepUp(fk, "ops.plan.give", id+"/business/"+until)}); st != 400 && st != 422 {
			t.Errorf("free until %q: %d %v", until, st, out)
		}
	}
	until := inDays(30)
	fin.change(fk, 200, path+"/plan/free", "ops.plan.give", id+"/business/"+until, map[string]any{"plan": "business", "until": until})
	w.both(t, id, "ops.plan.give", "billing.grant")
	out := fin.must(200, "GET", path, nil)
	next, _ := out["plans"].(map[string]any)["next"].(map[string]any)
	if s := out["subscription"].(map[string]any); s["plan"] != "business" || s["status"] != "comped" || next["plan"] != "starter" {
		t.Errorf("given: %v, then %v", s, next)
	}

	// The owner is told, once for each change.
	sent := func() int {
		mail.mu.Lock()
		defer mail.mu.Unlock()
		return len(mail.sent)
	}
	for end := time.Now().Add(10 * time.Second); sent() < 3 && time.Now().Before(end); {
		time.Sleep(50 * time.Millisecond)
	}
	if n := sent(); n != 3 {
		t.Errorf("%d emails to the owner, want 3", n)
	}
	// Finance's own view of the platform's log has these.
	if got := fmt.Sprint(fin.must(200, "GET", "/v1/ops/audit", nil)); !strings.Contains(got, "ops.plan.give") {
		t.Error("Finance cannot see a plan it gave in the audit log")
	}
	fin.must(404, "POST", "/v1/ops/tenants/nope/trial", map[string]any{"days": 1, "reason": "x", "step_up": fin.stepUp(fk, "ops.plan.trial", "nope/1")})
}

func TestStaffRaiseALimit(t *testing.T) {
	w := opsWorld(t)
	mail := &fakeMail{}
	w.srv.Alerts = &alerts.Alerter{Pool: w.env.Store.Pool, Secrets: w.env.Vault, Mailer: mail, From: "alerts@taskiem.test"}
	acme := w.tenant(t, "Acme", "owner@acme.test")
	id := tenantOf(t, acme)
	path := "/v1/ops/tenants/" + id
	sup, sk := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	eng, ek := enrolOperator(t, w, "eng@taskiem.test", ops.Engineer)
	fin, fk := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)

	const key = "max_queued_runs"
	now := func() (n float64, raises []any) {
		side := sup.must(200, "GET", path, nil)["plans"].(map[string]any)
		for _, l := range side["limits"].([]any) {
			if l := l.(map[string]any); l["key"] == key {
				n = l["now"].(float64)
			}
		}
		return n, side["raises"].([]any)
	}
	was, _ := now()
	until := inDays(10)
	raise := func(c *opsClient, a *webauthntest.Authenticator, want int, value float64, until string) map[string]any {
		t.Helper()
		return c.change(a, want, path+"/limits", "ops.limit.raise", fmt.Sprintf("%s/%s/%.0f/%s", id, key, value, until), map[string]any{"key": key, "value": value, "until": until})
	}
	raise(fin, fk, 403, was*2, until) // Finance may not
	raise(sup, sk, 422, was, until)
	raise(sup, sk, 409, was*2+1, until) // a lot takes two
	raise(sup, sk, 409, was*2, inDays(40))
	raise(sup, sk, 200, was*2, until)
	w.both(t, id, "ops.limit.raise", "limits.raise")
	limit := func() float64 {
		return sup.must(200, "GET", path, nil)["limits"].(map[string]any)["limits"].(map[string]any)[key].(float64)
	}
	base, raises := now()
	if limit() != was*2 || base != was || len(raises) != 1 {
		t.Fatalf("raised: %v, without it %v, %v", limit(), base, raises)
	}
	// Twice as much is of what it has without the raise: no climbing.
	raise(sup, sk, 409, was*4, until)

	// More: Support asks, an Engineer approves, never the one who asked.
	detail := map[string]any{"key": key, "value": was * 10, "until": inDays(60)}
	q := sup.askTo(sk, 201, "business.limit", id+"/"+key, "They asked", detail)
	raise(fin, fk, 403, was*10, until)
	// On the record it is about the business, whichever limit.
	var about string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT target FROM audit_log WHERE action = 'ops.request.ask' ORDER BY id DESC LIMIT 1`).Scan(&about); err != nil || about != id {
		t.Errorf("the request is recorded about %q (%v)", about, err)
	}
	// Another limit does not wait for that one.
	sup.askTo(sk, 201, "business.limit", id+"/max_steps_per_run", "They asked", map[string]any{"key": "max_steps_per_run", "value": 9_000_000, "until": inDays(5)})
	fin.decide(fk, 403, q, "approve", "")
	eng.decide(ek, 200, q, "approve", "")
	if got := limit(); got != was*10 {
		t.Errorf("approved: %v, want %v", got, was*10)
	}
	own := eng.askTo(ek, 409, "business.limit", id+"/"+key, "They asked", detail)
	if own != "" {
		t.Error("an Engineer asked with nobody else to approve")
	}

	raise(sup, sk, 422, was*2, until) // and a small one does not undo it

	// Ending it early is one person's, and it goes back to its own.
	_, raises = now()
	r := raises[0].(map[string]any)
	if r["was"] != was || len(raises) != 1 {
		t.Errorf("raises: %v", raises)
	}
	rid := r["id"].(string)
	sup.change(sk, 200, path+"/limits/"+rid+"/end", "ops.limit.end", rid, map[string]any{})
	w.both(t, id, "ops.limit.end", "limits.raise.end")
	if got := limit(); got != was {
		t.Errorf("ended: %v, want %v", got, was)
	}
	sup.change(sk, 404, path+"/limits/"+rid+"/end", "ops.limit.end", rid, map[string]any{})
}
