package api_test

import (
	"testing"
)

// An API key acts as the person who made it. When an administrator resets
// a member's passkeys, their sessions end, and so do the keys they made:
// a key otherwise outlives the reset, for whoever held the lost passkey.
func TestPasskeyResetEndsTheMembersKeys(t *testing.T) {
	w := passkeyWorld(t)
	w.srv.RequireAdminPasskeys = false
	owner := w.tenant(t, "Acme", "owner@acme.test")
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "ada@acme.test", "password": testPassword, "roles": []string{"admin"}})
	ada := w.login(t, "ada@acme.test", testPassword)
	adaKey := addPasskey(t, ada, "Phone")
	key := keyForPasskey(t, ada, adaKey, "", "workflow.read")
	key.must(200, "GET", "/v1/workflows", nil)

	owner.must(204, "DELETE", "/v1/members/"+memberID(t, owner, "ada@acme.test")+"/passkeys", map[string]any{"password": testPassword})
	if st, body := key.do("GET", "/v1/workflows", nil); st != 401 {
		t.Fatalf("the member's key after their passkeys were reset: %d %v, want 401", st, body)
	}
}

// A person with no factor proves a phone change with a code to the old
// number. Whoever held that number could have signed in by its code and
// made a key: the change ends the person's other sessions, and their keys
// with them.
func TestPhoneChangeByOldCodeEndsKeys(t *testing.T) {
	w, sms := phoneWorld(t)
	const old, next = "+2348030000351", "+2348030000352"
	you, _ := phoneIn(t, w, sms, old, nil)
	started := you.must(201, "POST", "/v1/me/start", map[string]any{"kind": "workflows"})
	mine := &client{t: t, base: w.base, token: started["token"].(string)}
	// A key made on the strength of a sign-in moments ago, by a code.
	key := &client{t: t, base: w.base, token: mine.must(201, "POST", "/v1/api-keys", map[string]any{"name": "k", "permissions": []string{"workflow.read"}})["key"].(string)}
	key.must(200, "GET", "/v1/workflows", nil)

	if out := mine.must(202, "POST", "/v1/me/phone/start", map[string]any{"phone": next, "confirm_old": true}); out["needs_old_code"] != true {
		t.Fatalf("starting the change: %v", out)
	}
	mine.must(200, "POST", "/v1/me/phone/verify", map[string]any{"phone": next, "code": sms.code(t, next), "old_code": sms.code(t, old)})
	if st, body := key.do("GET", "/v1/workflows", nil); st != 401 {
		t.Fatalf("the key after the phone change: %d %v, want 401", st, body)
	}
	mine.must(200, "GET", "/v1/me", nil) // the session that made the change stands
}
