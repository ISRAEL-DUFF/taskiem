package api_test

import (
	"context"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/webauthn/webauthntest"
)

func (c *opsClient) staff() map[string]map[string]any {
	c.t.Helper()
	out := map[string]map[string]any{}
	for _, p := range c.must(200, "GET", "/v1/ops/staff", nil)["staff"].([]any) {
		out[p.(map[string]any)["email"].(string)] = p.(map[string]any)
	}
	return out
}

func (c *opsClient) turnOff(a *webauthntest.Authenticator, want int, id any, reason string) map[string]any {
	c.t.Helper()
	return c.must(want, "POST", "/v1/ops/staff/"+id.(string)+"/off", map[string]any{"reason": reason, "step_up": c.stepUp(a, "ops.staff.off", id.(string))})
}

// Two Owners invite someone, who signs in from the link sent to them; two
// change their role; one turns them off, and what they had open ends.
func TestOwnersManageStaff(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	mail := &fakeMail{}
	w.srv.Alerts = &alerts.Alerter{Pool: w.env.Store.Pool, Secrets: w.env.Vault, Mailer: mail, From: "alerts@taskiem.test"}
	ada, ak := enrolOperator(t, w, "ada@taskiem.test", ops.Owner)
	bola, bk := enrolOperator(t, w, "bola@taskiem.test", ops.Owner)
	mod, mk := enrolOperator(t, w, "mod@taskiem.test", ops.Moderator)

	// Owners only.
	mod.must(403, "GET", "/v1/ops/staff", nil)
	mod.askTo(mk, 403, "staff.invite", "x@taskiem.test", "x", map[string]any{"name": "X", "roles": []string{"owner"}})
	mod.must(403, "POST", "/v1/ops/staff/"+uuid.NewString()+"/off", map[string]any{"reason": "x"})

	// What is not an invitation.
	good := map[string]any{"name": "Chidi Eze", "roles": []string{"support", "finance"}}
	ada.askTo(ak, 400, "staff.invite", "not-an-email", "x", good)
	ada.askTo(ak, 400, "staff.invite", "chidi@taskiem.test", "x", map[string]any{"name": "Chidi", "roles": []string{}})
	ada.askTo(ak, 400, "staff.invite", "chidi@taskiem.test", "x", map[string]any{"name": "Chidi", "roles": []string{"boss"}})
	ada.askTo(ak, 400, "staff.invite", "chidi@taskiem.test", "x", map[string]any{"roles": []string{"support"}})
	ada.askTo(ak, 409, "staff.invite", "mod@taskiem.test", "x", good)

	q := ada.askTo(ak, 201, "staff.invite", "Chidi@Taskiem.test", "Our first support hire", good)
	if _, ok := ada.staff()["chidi@taskiem.test"]; ok {
		t.Error("one Owner made an account")
	}
	ada.decide(ak, 403, q, "approve", "")
	mod.decide(mk, 403, q, "approve", "")
	out := bola.decide(bk, 200, q, "approve", "")
	if out["link"] != "sent" || strings.Contains(toJSON(out), "enrol#") {
		t.Errorf("the approver is told: %v", out)
	}
	msgs := strings.ReplaceAll(strings.Join(mail.all(), "\n"), "=\r\n", "")
	link := regexp.MustCompile(`/ops/enrol#([\w-]+)`).FindStringSubmatch(msgs)
	if link == nil || !strings.Contains(msgs, "chidi@taskiem.test") {
		t.Fatalf("no link was sent: %s", msgs)
	}
	if got := toJSON(bola.staff()["chidi@taskiem.test"]["roles"]); got != `["support","finance"]` {
		t.Errorf("roles: %s", got)
	}

	// The link sent to them signs them in, once.
	chidi, ck := opsEnrolWith(t, w, "chidi@taskiem.test", link[1])
	chidi.must(200, "GET", "/v1/ops/tenants", nil)
	chidi.must(403, "GET", "/v1/ops/staff", nil)
	id := bola.staff()["chidi@taskiem.test"]["id"]
	ada.must(409, "POST", "/v1/ops/staff/"+id.(string)+"/link", map[string]any{"reason": "the first did not come", "step_up": ada.stepUp(ak, "ops.staff.link", id.(string))})

	// Their role, by two: never one's own, in either half.
	engineer := map[string]any{"roles": []string{"engineer"}}
	ada.askTo(ak, 403, "staff.roles", "ada@taskiem.test", "x", engineer)
	ada.askTo(ak, 409, "staff.roles", "chidi@taskiem.test", "x", good)
	ada.askTo(ak, 404, "staff.roles", "nobody@taskiem.test", "x", engineer)
	q = ada.askTo(ak, 201, "staff.roles", "chidi@taskiem.test", "Moving to operations", engineer)
	chidi.must(200, "GET", "/v1/ops/tenants", nil)
	bola.decide(bk, 200, q, "approve", "")
	if got := toJSON(chidi.must(200, "GET", "/v1/ops/me", nil)["operator"].(map[string]any)["roles"]); got != `["engineer"]` {
		t.Errorf("their next click: %s", got)
	}
	// Of two Owners, neither can have the other's role changed here.
	ada.askTo(ak, 409, "staff.roles", "bola@taskiem.test", "x", engineer)
	enrolOperator(t, w, "efe@taskiem.test", ops.Owner)
	about := ada.askTo(ak, 201, "staff.roles", "bola@taskiem.test", "x", engineer)
	if v := bola.requests("waiting")[0].(map[string]any); v["decides"] != false || v["about_you"] != true {
		t.Errorf("about oneself: %v", v)
	}
	if out := bola.decide(bk, 403, about, "refuse", "no"); !strings.Contains(out["error"].(string), "their own role") {
		t.Errorf("deciding about oneself: %v", out)
	}
	ada.decide(ak, 200, about, "withdraw", "")

	// Asked for when their roles were others: not done.
	q = ada.askTo(ak, 201, "staff.roles", "chidi@taskiem.test", "x", map[string]any{"roles": []string{"content"}})
	if err := ops.SetRoles(ctx, w.env.Store.Pool, "chidi@taskiem.test", []ops.Role{ops.Support}, "cli:test"); err != nil {
		t.Fatal(err)
	}
	bola.decide(bk, 409, q, "approve", "")
	bola.decide(bk, 200, q, "refuse", "Out of date")

	// One Owner turns them off, with a reason and a passkey for this.
	adaID, bolaID := ada.staff()["ada@taskiem.test"]["id"], ada.staff()["bola@taskiem.test"]["id"]
	ada.must(422, "POST", "/v1/ops/staff/"+id.(string)+"/off", map[string]any{"reason": ""})
	ada.must(403, "POST", "/v1/ops/staff/"+id.(string)+"/off", map[string]any{"reason": "x", "step_up": ada.stepUp(ak, "ops.staff.off", bolaID.(string))})
	ada.turnOff(ak, 403, adaID, "x")
	ada.turnOff(ak, 404, uuid.NewString(), "x")
	ada.turnOff(ak, 200, id, "Left on Friday")
	chidi.must(401, "GET", "/v1/ops/me", nil)
	opsSignIn(t, w, ck, 401)
	ada.turnOff(ak, 409, id, "x")
	w.srv.WaitBackground()
	if s := strings.Join(mail.all(), "\n"); !strings.Contains(s, "someone was turned off") {
		t.Error("the other Owner was not told")
	}

	// Back later: a fresh start, not the passkey they had.
	q = bola.askTo(bk, 201, "staff.invite", "chidi@taskiem.test", "Back for December", good)
	ada.decide(ak, 200, q, "approve", "")
	opsSignIn(t, w, ck, 401)
	if p := ada.staff()["chidi@taskiem.test"]; p["status"] != "active" || p["passkeys"] != float64(0) {
		t.Errorf("back: %v", p)
	}
	// A new link, by one Owner, while they have no way in; sent to them only.
	before := len(mail.all())
	ada.must(422, "POST", "/v1/ops/staff/"+id.(string)+"/link", map[string]any{"step_up": ada.stepUp(ak, "ops.staff.link", id.(string))}) // no reason
	if out := ada.must(200, "POST", "/v1/ops/staff/"+id.(string)+"/link", map[string]any{"reason": "the first did not come", "step_up": ada.stepUp(ak, "ops.staff.link", id.(string))}); strings.Contains(toJSON(out), "enrol#") {
		t.Errorf("the link was shown: %v", out)
	}
	if n := w.one(t, `SELECT count(*) FROM audit_log WHERE action = 'operator.enrol.issue' AND detail->>'reason' = 'the first did not come'`); n != 1 {
		t.Errorf("why is on the record %d times", n)
	}
	if n := len(mail.all()); n != before+1 {
		t.Errorf("%d emails, want one more than %d", n, before)
	}

	// The last link is the only one.
	links := regexp.MustCompile(`/ops/enrol#([\w-]+)`).FindAllStringSubmatch(strings.ReplaceAll(strings.Join(mail.all(), "\n"), "=\r\n", ""), -1)
	for i, l := range links {
		want := 401
		if i == len(links)-1 {
			want = 200
		}
		newOpsClient(t, w.base).must(want, "POST", "/v1/ops/auth/enrol/options", map[string]any{"token": l[1]})
	}
	if len(links) != 3 {
		t.Errorf("%d links, want 3", len(links))
	}

	// On the record, with who asked and why.
	var n int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE target = 'chidi@taskiem.test' AND
		(action = 'operator.add' AND actor_id = 'operator:bola@taskiem.test' AND detail->>'asked_by' = 'ada@taskiem.test'
		OR action = 'operator.roles' AND detail->>'asked_by' = 'ada@taskiem.test' AND detail->'was' = '["support", "finance"]'
		OR action = 'operator.disable' AND actor_id = 'operator:ada@taskiem.test' AND detail->>'reason' = 'Left on Friday')`).Scan(&n); err != nil || n != 3 {
		t.Errorf("on the record: %d of 3 (%v)", n, err)
	}
}

// Without email the approver is told so, and never given the link: with
// it, one Owner alone could be the second person.
func TestInvitingWithoutEmail(t *testing.T) {
	w := opsWorld(t)
	w.srv.WaitBackground() // a message still on its way reads it
	w.srv.Alerts = nil
	ada, ak := enrolOperator(t, w, "ada@taskiem.test", ops.Owner)
	bola, bk := enrolOperator(t, w, "bola@taskiem.test", ops.Owner)
	q := ada.askTo(ak, 201, "staff.invite", "chidi@taskiem.test", "x", map[string]any{"name": "Chidi", "roles": []string{"support"}})
	if out := bola.decide(bk, 200, q, "approve", ""); out["link"] != "no_mail" || strings.Contains(toJSON(out), "enrol#") {
		t.Errorf("the approver is told: %v", out)
	}
	id := ada.staff()["chidi@taskiem.test"]["id"].(string)
	ada.must(409, "POST", "/v1/ops/staff/"+id+"/link", map[string]any{"reason": "the first did not come", "step_up": ada.stepUp(ak, "ops.staff.link", id)})
}

// Two Owners turning each other off at the same moment: one of them stays.
func TestAnOwnerIsAlwaysLeft(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	for range 8 {
		ids := map[string]uuid.UUID{}
		for _, e := range []string{"ada@taskiem.test", "bola@taskiem.test"} {
			id, err := ops.Add(ctx, w.env.Store.Pool, e, "", "cli:test", ops.Owner)
			if err != nil {
				t.Fatal(err)
			}
			ids[e] = id
		}
		// Past their first day, in which an Owner turns no other off.
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE operators SET approves_from = now() - interval '1 minute'`); err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		for by, whom := range map[string]string{"ada@taskiem.test": "bola@taskiem.test", "bola@taskiem.test": "ada@taskiem.test"} {
			wg.Go(func() {
				_, _ = w.env.Store.Pool.Exec(ctx, `SELECT taskiem_ops_staff_off($1, $2)`, ids[whom], ids[by])
			})
		}
		wg.Wait()
		var n int
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM operators WHERE status = 'active' AND 'owner' = ANY (roles)`).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%d Owners left (%v)", n, err)
		}
	}
}
