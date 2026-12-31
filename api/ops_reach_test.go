package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/embedsites"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/webauthn/webauthntest"
)

// What of a business's could not be sent, its own addresses and forms, and
// the little staff may do about each (operator-console.md#messages-and-addresses).
func TestOpsMessagesAndAddresses(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	txt := map[string][]string{}
	w.srv.SiteProver = &embedsites.Prover{LookupTXT: func(_ context.Context, name string) ([]string, error) { return txt[name], nil }}
	w.srv.PublicURL = "https://app.taskiem.test"
	w.srv.PublicHosts = []string{"shops.taskiem.test"}
	w.srv.DomainTarget = storefront.DomainTarget{Addresses: []string{"203.0.113.7"}}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	page := func(c *client, slug string) {
		t.Helper()
		c.must(200, "PUT", "/v1/storefront", map[string]any{"slug": slug, "draft": map[string]any{"name": "A Page", "template": "classic", "accent": "green"}})
	}
	ada, bola := w.tenant(t, "Ada Foods", "ada@ada.test"), w.tenant(t, "Bola Bakes", "bola@bola.test")
	id, other := tenantOf(t, ada), tenantOf(t, bola)
	verifyPhone(t, w, ada, "phone", "business")
	page(ada, "ada-foods")
	ada.must(200, "POST", "/v1/storefront/publish", nil)
	page(bola, "sweet-things")

	msg, old := uuid.New(), uuid.New()
	for m, ago := range map[uuid.UUID]string{msg: "1 hour", old: "8 days"} {
		exec(`INSERT INTO whatsapp_outbox (id, tenant_id, kind, channel, reach_reference, dedup_key, status, attempts, last_error, finished_at)
			VALUES ($1, $2, 'message', 'whatsapp', 'SECRET-REF', gen_random_uuid()::text, 'dead', 8, 'http 401: secret words for +2348031234567', now() - $3::interval)`, m, id, ago)
	}
	exec(`INSERT INTO platform_messages (id, tenant_id, channel, purpose, dedup_key, subject_id, sender_name, status, last_error, finished_at, expires_at)
		SELECT gen_random_uuid(), $1, 'sms', 'notice', n::text, 's', 'Ada', 'dead', 'http 503: secret', now(), now() FROM generate_series(1, 2) n`, id)
	flow, form := uuid.New(), uuid.New()
	exec(`INSERT INTO workflows (id, tenant_id, name, created_by) VALUES ($1, $2, 'Secret Flow', $1)`, flow, id)
	exec(`INSERT INTO workflow_versions (workflow_id, tenant_id, version, definition, digest) VALUES ($1, $2, 1, '{}', sha256('x'))`, flow, id)
	exec(`INSERT INTO form_endpoints (id, tenant_id, workflow_id, environment, public_id, version, form, status, guarded_since, guarded_until)
		VALUES ($1, $2, $3, 'prod', 'abcdef123456', 1, '{"trigger": {"title": "Secret Form"}}', 'live', now(), now() + interval '1 hour')`, form, id, flow)

	sup, sk := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	fin, fk := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	out := fin.must(200, "GET", "/v1/ops/tenants/"+id+"/reach", nil)
	raw, _ := json.Marshal(out)
	if strings.Contains(strings.ToLower(string(raw)), "secret") || strings.Contains(string(raw), "80312") {
		t.Errorf("it shows what is the business's own: %s", raw)
	}
	x := out["reach"].(map[string]any)
	if l := x["unsent"].([]any); len(l) != 1 || l[0].(map[string]any)["id"] != msg.String() || l[0].(map[string]any)["fault"].(map[string]any)["class"] != "credential" || l[0].(map[string]any)["to_customer"] != true {
		t.Errorf("not sent: %v", l)
	}
	if l := x["notes"].([]any); len(l) != 1 || l[0].(map[string]any)["count"] != 2.0 {
		t.Errorf("SMS not sent: %v", l)
	}
	if a := x["page_address"].(map[string]any); a["slug"] != "ada-foods" || a["may_release"] != false {
		t.Errorf("its page: %v", a)
	}

	do := func(c *opsClient, k *webauthntest.Authenticator, want int, path, op, target string) map[string]any {
		t.Helper()
		return c.must(want, "POST", "/v1/ops/tenants/"+path, map[string]any{"reason": "They wrote to us", "step_up": c.stepUp(k, op, target)})
	}
	// A message goes again, once, and never an old one.
	retry := id + "/messages/%s/retry"
	do(fin, fk, 403, fmt.Sprintf(retry, msg), "ops.message.retry", msg.String())
	do(sup, sk, 409, fmt.Sprintf(retry, old), "ops.message.retry", old.String())
	do(sup, sk, 409, other+"/messages/"+msg.String()+"/retry", "ops.message.retry", msg.String())
	do(sup, sk, 200, fmt.Sprintf(retry, msg), "ops.message.retry", msg.String())
	do(sup, sk, 409, fmt.Sprintf(retry, msg), "ops.message.retry", msg.String())
	if w.one(t, `SELECT count(*) FROM whatsapp_outbox WHERE id = $1 AND status = 'pending' AND attempts = 0`, msg) != 1 {
		t.Error("it does not go again")
	}
	if w.one(t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'staff.message_retry' AND detail->>'reason' = 'They wrote to us'`, id) != 1 {
		t.Error("the business does not see it")
	}

	// A form by its address, and its guard lifted once.
	if f := sup.must(200, "GET", "/v1/ops/forms/abcdef123456", nil); f["tenant"].(map[string]any)["id"] != id || f["form"].(map[string]any)["guarded_until"] == nil || strings.Contains(toJSON(f), "Secret") {
		t.Errorf("the form: %v", f)
	}
	sup.must(404, "GET", "/v1/ops/forms/nothere00000", nil)
	lift := id + "/forms/" + form.String() + "/lift-guard"
	do(sup, sk, 200, lift, "ops.form.lift_guard", form.String())
	do(sup, sk, 409, lift, "ops.form.lift_guard", form.String())

	// A domain: served once it is proven, kept while it is, and released
	// when it is not, for the business that has it now.
	const host, record = "adafoods.ng", "_taskiem-verify.adafoods.ng"
	mine := ada.must(201, "POST", "/v1/storefront/domains", map[string]any{"domain": host})
	dom := mine["id"].(string)
	at := id + "/domains/" + dom
	do(sup, sk, 409, at+"/verify", "ops.domain.verify", dom)
	txt[record] = []string{mine["token"].(string)}
	do(sup, sk, 200, at+"/verify", "ops.domain.verify", dom)
	theirs := bola.must(201, "POST", "/v1/storefront/domains", map[string]any{"domain": host})
	txt[record] = append(txt[record], theirs["token"].(string))
	to := other + "/domains/" + theirs["id"].(string)
	if e := do(sup, sk, 409, to+"/verify", "ops.domain.verify", theirs["id"].(string)); !strings.Contains(e["error"].(string), "another business") {
		t.Errorf("taken: %v", e)
	}
	do(sup, sk, 409, at+"/release", "ops.domain.release", dom) // still proven
	txt[record] = []string{theirs["token"].(string)}
	do(sup, sk, 200, at+"/release", "ops.domain.release", dom)
	do(sup, sk, 409, at+"/release", "ops.domain.release", dom)
	do(sup, sk, 200, to+"/verify", "ops.domain.verify", theirs["id"].(string))
	w.srv.WaitBackground()
	if w.one(t, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND title = 'adafoods.ng no longer shows your page'`, id) != 1 {
		t.Error("the business was not told")
	}

	// The address of a page nobody published, left alone for 90 days.
	free := func(want int) {
		t.Helper()
		do(sup, sk, want, other+"/page-address/release", "ops.address.release", other)
	}
	free(409)
	exec(`UPDATE storefronts SET updated_at = now() - interval '91 days' WHERE tenant_id = $1`, other)
	free(200)
	free(409) // what it has now was never chosen, but is not old
	do(sup, sk, 409, id+"/page-address/release", "ops.address.release", id)
	if w.one(t, `SELECT count(*) FROM storefronts WHERE slug = 'sweet-things'`) != 0 {
		t.Error("the address is still held")
	}
	page(ada, "sweet-things")

	exec(`UPDATE tenants SET kind = 'personal' WHERE id = $1`, id)
	sup.must(404, "GET", "/v1/ops/tenants/"+id+"/reach", nil)
	sup.must(404, "GET", "/v1/ops/forms/abcdef123456", nil)
	exec(`UPDATE tenants SET kind = 'business' WHERE id = $1`, id)
}

// One person whose codes, links or notifications do not come.
func TestOpsHelpsSomeoneSignIn(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	mail := &fakeMail{}
	w.srv.Alerts = &alerts.Alerter{Pool: w.env.Store.Pool, Secrets: w.env.Vault, Mailer: mail, From: "alerts@taskiem.test"}
	w.srv.PublicURL = "https://app.taskiem.test"
	w.srv.Push = pushSender(t)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	acme := w.tenant(t, "Ada Foods", "ada@ada.test")
	tenant := tenantOf(t, acme)
	var id string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT user_id FROM memberships WHERE tenant_id = $1`, tenant).Scan(&id); err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO user_phones (user_id, number, verified_at) VALUES ($1, '+2348031230777', now())`, id)
	exec(`INSERT INTO phone_codes (number, purpose, user_id, code_hash, sent_via, expires_at, sends, window_start, locked_until)
		VALUES ('+2348031230777', 'sign_in', $1, sha256('x'), 'sms', now() + interval '10 minutes', 5, now(), now() + interval '1 hour')`, id)

	sup, sk := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	fin, fk := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	help := func(c *opsClient, k *webauthntest.Authenticator, want int, what, op string, more map[string]any) map[string]any {
		t.Helper()
		body := map[string]any{"reason": "Knew their last order", "step_up": c.stepUp(k, op, id)}
		for k, v := range more {
			body[k] = v
		}
		return c.must(want, "POST", "/v1/ops/accounts/"+id+"/"+what, body)
	}

	help(fin, fk, 403, "unlock-codes", "ops.person.unlock_codes", nil)
	if out := help(sup, sk, 200, "unlock-codes", "ops.person.unlock_codes", nil); out["unlocked"] != 1.0 {
		t.Errorf("unlocked: %v", out)
	}
	// The code sent before gives nobody more tries.
	if w.one(t, `SELECT count(*) FROM phone_codes WHERE user_id = $1 AND locked_until IS NULL AND sends = 0 AND expires_at <= now()`, id) != 1 {
		t.Error("the code is not unlocked, or the old one still works")
	}
	help(sup, sk, 409, "unlock-codes", "ops.person.unlock_codes", nil)
	w.srv.WaitBackground()
	if got := sentTo(t, w, mail, 0, "ada@ada.test"); len(got) != 1 || !strings.Contains(got[0], "unlocked your sign-in codes") {
		t.Errorf("they were not told: %v", got)
	}

	link := func(want int, kind string) map[string]any {
		t.Helper()
		return help(sup, sk, want, "email-link", "ops.person.email_link", map[string]any{"kind": kind})
	}
	link(400, "magic")
	exec(`UPDATE users SET email_verified_at = NULL WHERE id = $1`, id)
	before := len(mail.all())
	if out := link(200, "confirm"); strings.Contains(toJSON(out), "ada@ada.test") || strings.Contains(toJSON(out), "token") {
		t.Errorf("staff see too much: %v", out)
	}
	if got := sentTo(t, w, mail, before, "ada@ada.test"); len(got) != 1 || !strings.Contains(got[0], "/verify-email#token=") {
		t.Errorf("the link: %v", got)
	}
	exec(`UPDATE users SET email_verified_at = now(), password_hash = NULL WHERE id = $1`, id)
	link(409, "confirm")
	link(409, "password") // they have none
	exec(`UPDATE users SET password_hash = 'x' WHERE id = $1`, id)
	before = len(mail.all())
	link(200, "password")
	if got := sentTo(t, w, mail, before, "ada@ada.test"); len(got) != 1 || !strings.Contains(got[0], "/reset-password#token=") {
		t.Errorf("the link: %v", got)
	}
	link(200, "password")
	if out := link(409, "password"); !strings.Contains(out["error"].(string), "3 times") {
		t.Errorf("a fourth in a day: %v", out)
	}

	// Notifications: which devices, and a test to each.
	help(sup, sk, 409, "test-push", "ops.person.test_push", nil)
	for _, side := range []any{nil, tenant} {
		kinds := []string{"you"}
		if side != nil {
			kinds = []string{}
		}
		exec(`INSERT INTO push_subscriptions (id, tenant_id, user_id, kind, endpoint, endpoint_hash, p256dh, auth, label, kinds)
			VALUES (gen_random_uuid(), $1, $2, 'webpush', 'https://push.example/' || $3, sha256($3::text::bytea), 'k', 'a', 'Secret Phone', $4)`, side, id, uuid.NewString(), kinds)
	}
	p := sup.must(200, "POST", "/v1/ops/accounts/"+id, map[string]any{"why": "No notifications"})["person"].(map[string]any)
	if d := p["devices"].([]any); len(d) != 2 || d[1].(map[string]any)["business"] != "Ada Foods" || strings.Contains(toJSON(d), "Secret") || strings.Contains(toJSON(d), "push.example") {
		t.Errorf("their devices: %v", d)
	}
	if out := help(sup, sk, 200, "test-push", "ops.person.test_push", nil); out["devices"] != 2.0 {
		t.Errorf("tested: %v", out)
	}
	time.Sleep(10 * time.Millisecond)
	if n := w.one(t, `SELECT count(*) FROM push_outbox WHERE user_id = $1 AND tag = 'staff-test'`, id); n != 2 {
		t.Errorf("%d tests queued", n)
	}
	if w.one(t, `SELECT count(*) FROM audit_log WHERE action LIKE 'person.%' AND target = $1 AND detail->>'reason' = 'Knew their last order'`, id) != 5 {
		t.Error("not all on the record")
	}
}
