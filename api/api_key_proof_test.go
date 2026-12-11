package api_test

import (
	"testing"
)

// An API key is not made by a session alone (security review AUTH-6): a
// key outlives the session that made it, so whoever took a session would
// keep the account. Making one needs a fresh proof, and a key makes none.
func TestAPIKeyIsNotMintedWithoutAFreshProof(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	body := func(extra map[string]any) map[string]any {
		out := map[string]any{"name": "ci", "permissions": []string{"workflow.read"}}
		for k, v := range extra {
			out[k] = v
		}
		return out
	}
	if st, o := owner.do("POST", "/v1/api-keys", body(nil)); st != 403 || toJSON(o["reauth"]) != `["password"]` {
		t.Fatalf("a key made with a session alone: %d %v", st, o)
	}
	if st, o := owner.do("POST", "/v1/api-keys", body(map[string]any{"password": "not the password"})); st != 403 {
		t.Fatalf("a wrong password: %d %v", st, o)
	}
	if keys, _ := owner.must(200, "GET", "/v1/api-keys", nil)["api_keys"].([]any); len(keys) != 0 {
		t.Fatalf("keys were made: %v", keys)
	}
	made := owner.must(201, "POST", "/v1/api-keys", body(map[string]any{"password": testPassword, "permissions": []string{"workflow.read", "member.manage"}}))
	key := &client{t: t, base: w.base, token: made["key"].(string)}
	key.must(200, "GET", "/v1/workflows", nil)
	// A key makes no key, with the password or without.
	if st, o := key.do("POST", "/v1/api-keys", body(map[string]any{"password": testPassword})); st != 403 {
		t.Fatalf("a key made a key: %d %v", st, o)
	}

	// With an authenticator, its code is asked, not the password.
	secret := enrol(t, owner)
	if st, o := owner.do("POST", "/v1/api-keys", body(map[string]any{"password": testPassword})); st != 403 || toJSON(o["reauth"]) != `["totp"]` {
		t.Fatalf("the password stood in for the authenticator: %d %v", st, o)
	}
	owner.must(201, "POST", "/v1/api-keys", body(map[string]any{"totp": codeAfter(secret, 1)}))
}

// A password reset ends the person's API keys (AUTH-6): the reset says
// the account may have been in other hands, and a key made then would
// outlive the sessions the reset ends.
func TestPasswordResetEndsAPIKeys(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	bob := addMember(t, w, owner, "bob", "admin")
	key := keyFor(t, owner, "", "workflow.read")
	bobs := keyFor(t, bob, "", "workflow.read")
	mail := mailWorld(t, w)
	key.must(200, "GET", "/v1/workflows", nil)

	if st, o := reset(t, w, w.tokenFor(t, mail, "owner@acme.test"), "a new long password 1"); st != 200 {
		t.Fatalf("reset: %d %v", st, o)
	}
	key.must(401, "GET", "/v1/workflows", nil)
	// Another person's key is theirs.
	bobs.must(200, "GET", "/v1/workflows", nil)
	if got := auditActions(t, bob, "auth.api_keys_ended"); len(got) != 1 {
		t.Fatalf("audit: %v", got)
	}
}

// "sign out everywhere" in chat ends the person's API keys with their
// sessions (AUTH-6): it is what someone says when another has been in.
func TestSignOutEverywhereEndsAPIKeys(t *testing.T) {
	w := newWAWorld(t)
	const ada = "+2348031230191"
	signUpOnWhatsApp(t, w, ada, "Ada Foods", "Ada Obi")
	anon := &client{t: t, base: w.base}
	m := signinLinkRe.FindStringSubmatch(w.say(t, ada, "sign in"))
	if m == nil {
		t.Fatal("no sign-in link")
	}
	web := &client{t: t, base: w.base, token: anon.must(200, "POST", "/v1/auth/chat/link", map[string]any{"token": m[1], "bearer": true})["token"].(string)}
	// Ada has no passkey, authenticator or password: having just signed in
	// is her proof.
	made := web.must(201, "POST", "/v1/api-keys", map[string]any{"name": "till", "permissions": []string{"workflow.read"}})
	key := &client{t: t, base: w.base, token: made["key"].(string)}
	key.must(200, "GET", "/v1/workflows", nil)

	w.say(t, ada, "sign out everywhere")
	web.must(401, "GET", "/v1/me", nil)
	key.must(401, "GET", "/v1/workflows", nil)
}
