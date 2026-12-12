package api_test

import (
	"context"
	"encoding/json"
	"testing"
)

const secondWayFlow = `{"schema":"wd/v1","id":"wf_note","version":1,"name":"note","trigger":{"type":"manual"},
  "steps":[{"id":"done","type":"transform","config":{"output":{"ok":true}}}]}`

// The owner's switch, "require a second way to sign in" (AUTH-4, the
// founder's decision 3): optional by default; an owner turns it on with a
// second way of their own and a fresh proof; seven days later a member it
// covers with no passkey or authenticator cannot publish (nor pay, approve
// or manage members) until they add one. Members it does not cover carry
// on; under "everyone", nobody without one does anything.
func TestOwnerRequiresASecondWay(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	acme := tenantOf(t, owner)
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "ada@acme.test", "password": testPassword, "roles": []string{"admin"}})
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "vic@acme.test", "password": testPassword, "roles": []string{"viewer"}})
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET email_verified_at = now() WHERE email IN ('ada@acme.test', 'vic@acme.test')`); err != nil {
		t.Fatal(err)
	}
	ada, vic := w.login(t, "ada@acme.test", testPassword), w.login(t, "vic@acme.test", testPassword)
	draft := func(c *client) string {
		t.Helper()
		return c.must(201, "POST", "/v1/workflows", map[string]any{"name": "note", "definition": json.RawMessage(secondWayFlow)})["id"].(string)
	}
	publish := func(c *client, id string) (int, map[string]any) {
		return c.do("POST", "/v1/workflows/"+id+"/versions/1/publish", nil)
	}

	// Off by default: Ada publishes with her password alone.
	if sec := owner.must(200, "GET", "/v1/settings/security", nil); sec["require_second_way"] != "off" || sec["second_way_grace_days"] != float64(7) {
		t.Fatalf("by default: %v", sec)
	}
	if st, o := publish(ada, draft(ada)); st != 200 {
		t.Fatalf("publish with the switch off: %d %v", st, o)
	}

	// Only an owner sets it, with a second way of their own and a fresh proof.
	if st, o := ada.do("PUT", "/v1/settings/security", map[string]any{"require_second_way": "privileged", "password": testPassword}); st != 403 {
		t.Fatalf("an admin set the switch: %d %v", st, o)
	}
	if st, o := owner.do("PUT", "/v1/settings/security", map[string]any{"require_second_way": "privileged", "password": testPassword}); st != 409 {
		t.Fatalf("an owner with no second way turned it on: %d %v", st, o)
	}
	secret := enrol(t, owner)
	// A code is good once and codes come every half minute: the test winds
	// the owner's last used step back rather than wait for the next one.
	code := func() string {
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE member_mfa SET totp_last_step = 0 WHERE user_id = (SELECT id FROM users WHERE email = 'owner@acme.test')`); err != nil {
			t.Fatal(err)
		}
		return codeAfter(secret, 1)
	}
	if st, o := owner.do("PUT", "/v1/settings/security", map[string]any{"require_second_way": "privileged"}); st != 403 || toJSON(o["reauth"]) != `["totp"]` {
		t.Fatalf("no proof: %d %v", st, o)
	}
	if st, o := owner.do("PUT", "/v1/settings/security", map[string]any{"require_second_way": "some", "totp": code()}); st != 400 {
		t.Fatalf("a scope that is none of them: %d %v", st, o)
	}
	set := owner.must(200, "PUT", "/v1/settings/security", map[string]any{"require_second_way": "privileged", "totp": code()})
	if set["require_second_way"] != "privileged" || set["second_way_due_at"] == nil {
		t.Fatalf("set: %v", set)
	}
	if sec := owner.must(200, "GET", "/v1/settings/security", nil); sec["require_second_way"] != "privileged" || sec["members_without_second_way"] != float64(1) {
		t.Fatalf("after: %v", sec)
	}

	// The grace: Ada is told, and still publishes.
	me := ada.must(200, "GET", "/v1/me", nil)
	if sw, _ := me["second_way"].(map[string]any); sw == nil || sw["covered"] != true || sw["held"] != false || sw["due_at"] == nil {
		t.Fatalf("in the grace: %v", me["second_way"])
	}
	if st, o := publish(ada, draft(ada)); st != 200 {
		t.Fatalf("publish in the grace: %d %v", st, o)
	}

	// Seven days on: held back, for her session and her API key alike.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE tenants SET require_second_way_at = now() - interval '8 days' WHERE id = $1`, acme); err != nil {
		t.Fatal(err)
	}
	held := draft(ada)
	if st, o := publish(ada, held); st != 403 || o["second_way_required"] != true {
		t.Fatalf("a member with no second way published after the grace: %d %v", st, o)
	}
	if st, o := ada.do("GET", "/v1/members", nil); st != 403 || o["second_way_required"] != true {
		t.Fatalf("managing members: %d %v", st, o)
	}
	if sw := ada.must(200, "GET", "/v1/me", nil)["second_way"].(map[string]any); sw["held"] != true {
		t.Fatalf("held: %v", sw)
	}
	// What the switch does not name she still does; Vic, whom it does not
	// cover, is untouched; the owner, with a second way, publishes.
	ada.must(200, "GET", "/v1/workflows", nil)
	vic.must(200, "GET", "/v1/workflows", nil)
	if vic.must(200, "GET", "/v1/me", nil)["second_way"] != nil {
		t.Fatal("Vic is covered by privileged")
	}
	if st, o := publish(owner, held); st != 200 {
		t.Fatalf("the owner: %d %v", st, o)
	}

	// Ada adds an authenticator: her powers are back.
	enrol(t, ada)
	if st, o := publish(ada, draft(ada)); st != 200 {
		t.Fatalf("publish with a second way: %d %v", st, o)
	}

	// Everyone: Vic, with none, does nothing but add one.
	owner.must(200, "PUT", "/v1/settings/security", map[string]any{"require_second_way": "everyone", "totp": code()})
	vic.must(200, "GET", "/v1/workflows", nil) // a fresh grace on widening
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE tenants SET require_second_way_at = now() - interval '8 days' WHERE id = $1`, acme); err != nil {
		t.Fatal(err)
	}
	if st, o := vic.do("GET", "/v1/workflows", nil); st != 403 || o["second_way_required"] != true {
		t.Fatalf("everyone, after the grace: %d %v", st, o)
	}
	enrol(t, vic)
	vic.must(200, "GET", "/v1/workflows", nil)

	// Off again: nothing is held.
	owner.must(200, "PUT", "/v1/settings/security", map[string]any{"require_second_way": "off", "totp": code()})
	if sec := owner.must(200, "GET", "/v1/settings/security", nil); sec["require_second_way"] != "off" || sec["second_way_due_at"] != nil {
		t.Fatalf("off: %v", sec)
	}
}
