package api_test

import (
	"context"
	"testing"

	"github.com/israel-duff/taskiem/engine/ops"
)

// quiet makes everyone's last use of Taskiem lie days in the past.
func (w *recoveryWorld) quiet(t *testing.T, person string) {
	t.Helper()
	w.exec(t, `UPDATE sessions SET created_at = created_at - interval '40 days', last_used_at = last_used_at - interval '40 days' WHERE user_id = $1`, person)
}

// A business whose only owner is lost gets another: asked for with two
// proofs, agreed to by an Owner, told to those who run it, and 72 hours
// later. An owner who comes back stops it.
func TestOpsReplaceALostOwner(t *testing.T) {
	w := newRecoveryWorld(t)
	owner := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	id, ada := tenantOf(t, owner), userID(t, owner).String()
	other := w.tenant(t, "Bisi Foods", "bisi@foods.test")
	bisi := userID(t, other).String()
	ask := func(want int, who string, proofs ...string) string {
		t.Helper()
		return w.sup.askTo(w.sk, want, "business.owner", id, "Her sister called", map[string]any{"who": who, "proofs": proofs})
	}
	view := func() map[string]any { return w.sup.must(200, "GET", "/v1/ops/tenants/"+id+"/owners", nil) }
	owns := func(person string) int {
		return w.count(t, `SELECT count(*) FROM memberships WHERE tenant_id = $1 AND user_id = $2 AND role = 'owner'`, id, person)
	}
	sweep := func() {
		t.Helper()
		if err := w.srv.OwnerSweep(context.Background()); err != nil {
			t.Fatal(err)
		}
		w.srv.WaitBackground()
	}

	// While its owner uses Taskiem, that is theirs to do.
	ask(409, "bisi@foods.test", "id", "registration")
	if view()["quiet"] != false {
		t.Errorf("quiet: %v", view())
	}
	w.quiet(t, ada)
	if view()["quiet"] != true {
		t.Errorf("not quiet: %v", view())
	}
	ask(409, "ada@obi.test", "id", "registration") // is one already
	ask(400, "bisi@foods.test", "id", "id")
	ask(400, "bisi@foods.test", "id", "a hunch")
	ask(409, "nobody@foods.test", "id", "lost")
	w.sup.askTo(w.sk, 404, "business.owner", w.space.String(), "x", map[string]any{"who": "bisi@foods.test", "proofs": []string{"id", "lost"}})
	fin, fk := enrolOperator(t, w.world, "fin@taskiem.test", ops.Finance)
	fin.askTo(fk, 403, "business.owner", id, "x", map[string]any{"who": "bisi@foods.test", "proofs": []string{"id", "lost"}})

	before := len(w.mail.all())
	q := ask(201, "bisi@foods.test", "registration", "id")
	if n := w.count(t, `SELECT count(*) FROM audit_log WHERE detail::text LIKE '%bisi@foods.test%'`); n != 0 {
		t.Errorf("their email is in the audit log %d times", n)
	}
	w.mod.decide(w.mk, 403, q, "approve", "")
	w.boss.decide(w.bk, 200, q, "approve", "")
	if len(sentTo(t, w.world, w.mail, before, "ada@obi.test")) != 1 || len(sentTo(t, w.world, w.mail, before, "bisi@foods.test")) != 1 {
		t.Errorf("told: %q", w.mail.all()[before:])
	}
	ask(409, "bisi@foods.test", "registration", "id")
	sweep()
	if owns(bisi) != 0 {
		t.Fatal("an owner before the wait was over")
	}

	// Its owner signs in: it stops by itself.
	w.exec(t, `UPDATE sessions SET last_used_at = now() + interval '1 second' WHERE user_id = $1`, ada)
	sweep()
	if r := view()["replacements"].([]any)[0].(map[string]any); r["stopped_by"] != "owner" || owns(bisi) != 0 {
		t.Errorf("the owner came back: %v", r)
	}
	w.quiet(t, ada)

	// Staff stop one alone.
	q = ask(201, "bisi@foods.test", "registration", "id")
	w.boss.decide(w.bk, 200, q, "approve", "")
	w.srv.WaitBackground()
	before = len(w.mail.all())
	w.mod.must(200, "POST", "/v1/ops/tenants/"+id+"/owners/stop", map[string]any{"reason": "A cousin says no", "step_up": w.mod.stepUp(w.mk, "ops.tenant.owner_stop", id)})
	w.srv.WaitBackground()
	if a, b := sentTo(t, w.world, w.mail, before, "ada@obi.test"), sentTo(t, w.world, w.mail, before, "bisi@foods.test"); len(a) != 1 || len(b) != 1 {
		t.Errorf("told it was stopped: %q %q", a, b)
	}
	w.mod.must(409, "POST", "/v1/ops/tenants/"+id+"/owners/stop", map[string]any{"reason": "Again", "step_up": w.mod.stepUp(w.mk, "ops.tenant.owner_stop", id)})
	w.exec(t, `UPDATE owner_replacements SET ends_at = now() - interval '1 minute'`)
	sweep()
	if owns(bisi) != 0 {
		t.Fatal("a stopped one went through")
	}

	// Nobody stops it: they are an owner, and the old one stays.
	q = ask(201, "bisi@foods.test", "registration", "id")
	w.boss.decide(w.bk, 200, q, "approve", "")
	w.exec(t, `UPDATE owner_replacements SET ends_at = now() - interval '1 minute'`)
	sweep()
	if owns(bisi) != 1 || owns(ada) != 1 {
		t.Errorf("owners: %d and %d", owns(bisi), owns(ada))
	}
	if n := w.count(t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'member.owner_replaced'`, id); n != 1 {
		t.Errorf("in its own log: %d", n)
	}
	sweep()

	// One whose new owner's account was locked meanwhile does not.
	third := userID(t, w.tenant(t, "Chi Cakes", "chi@cakes.test")).String()
	w.quiet(t, bisi)
	q = ask(201, "chi@cakes.test", "lost", "members")
	w.boss.decide(w.bk, 200, q, "approve", "")
	w.exec(t, `UPDATE owner_replacements SET ends_at = now() - interval '1 minute' WHERE done_at IS NULL`)
	w.lock(t, third)
	sweep()
	if owns(third) != 0 {
		t.Error("a locked account became an owner")
	}
}
