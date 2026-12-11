package api_test

import (
	"context"
	"testing"
)

// A session alone never moves the account's phone (security review
// AUTH-2): whoever took a password or passkey session would make the
// number theirs, sign in by its code from then on and set the PIN with
// it. A person with a passkey gives it, fresh, for this change only; the
// new number's code alone is refused.
func TestPhoneChangeNeedsAFreshProof(t *testing.T) {
	ctx := context.Background()
	w := passkeyWorld(t)
	w.srv.RequireAdminPasskeys = false
	sms := &fakeSMS{}
	w.srv.CodeSMS = sms
	owner := w.tenant(t, "Acme", "owner@acme.test")
	key := addPasskey(t, owner, "Phone")
	const old, thiefs, mine = "+2348031231601", "+2348031231602", "+2348031231603"
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO user_phones (user_id, number) SELECT id, $1 FROM users WHERE email = 'owner@acme.test'`, old); err != nil {
		t.Fatal(err)
	}
	phoneOf := func() string {
		t.Helper()
		var n string
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT p.number FROM user_phones p JOIN users u ON u.id = p.user_id WHERE u.email = 'owner@acme.test'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// A taken password session: the new number's code alone.
	taken := w.login(t, "owner@acme.test", testPassword)
	out := taken.must(202, "POST", "/v1/me/phone/start", map[string]any{"phone": thiefs, "via": "sms"})
	if out["needs_old_code"] != false || toJSON(out["reauth"]) != `["passkey"]` {
		t.Fatalf("what the change asks for: %v", out)
	}
	if st, o := taken.do("POST", "/v1/me/phone/verify", map[string]any{"code": sms.code(t, thiefs)}); st != 403 || toJSON(o["reauth"]) != `["passkey"]` {
		t.Fatalf("the new number's code alone moved the phone: %d %v", st, o)
	}
	// Nor with the password, which the thief may hold: the passkey is asked.
	if st, o := taken.do("POST", "/v1/me/phone/verify", map[string]any{"code": sms.code(t, thiefs), "password": testPassword}); st != 403 {
		t.Fatalf("a password moved the phone of a person with a passkey: %d %v", st, o)
	}
	// Nor with a passkey assertion made for something else.
	other := stepUp(t, taken, key, "account.reauth", "passkey.add")
	if st, o := taken.do("POST", "/v1/me/phone/verify", map[string]any{"code": sms.code(t, thiefs), "passkey": other}); st != 403 {
		t.Fatalf("a passkey proof for another change moved the phone: %d %v", st, o)
	}
	if got := phoneOf(); got != old {
		t.Fatalf("the phone moved to %s", got)
	}

	// The person, with their passkey, for this change.
	owner.must(202, "POST", "/v1/me/phone/start", map[string]any{"phone": mine, "via": "sms"})
	opts := owner.must(200, "POST", "/v1/me/phone/passkey/options", nil)
	if o := owner.must(200, "POST", "/v1/me/phone/verify", map[string]any{"code": sms.code(t, mine), "passkey": key.Assert(challengeFrom(t, opts)).JSON()}); o["phone"] != mine {
		t.Fatalf("changed: %v", o)
	}
	if got := phoneOf(); got != mine {
		t.Fatalf("the phone is %s", got)
	}
}

// A person with a password and nothing stronger gives the password; a
// session made by password is not itself the proof.
func TestPhoneChangeAsksThePassword(t *testing.T) {
	ctx := context.Background()
	w, sms := phoneWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	const old, next = "+2348031231611", "+2348031231612"
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO user_phones (user_id, number) SELECT id, $1 FROM users WHERE email = 'owner@acme.test'`, old); err != nil {
		t.Fatal(err)
	}
	out := owner.must(202, "POST", "/v1/me/phone/start", map[string]any{"phone": next, "via": "sms"})
	if out["needs_old_code"] != false || toJSON(out["reauth"]) != `["password"]` {
		t.Fatalf("what the change asks for: %v", out)
	}
	if st, o := owner.do("POST", "/v1/me/phone/verify", map[string]any{"code": sms.code(t, next)}); st != 403 || toJSON(o["reauth"]) != `["password"]` {
		t.Fatalf("no proof: %d %v", st, o)
	}
	if st, o := owner.do("POST", "/v1/me/phone/verify", map[string]any{"code": sms.code(t, next), "password": "not the password"}); st != 403 {
		t.Fatalf("a wrong password: %d %v", st, o)
	}
	if o := owner.must(200, "POST", "/v1/me/phone/verify", map[string]any{"code": sms.code(t, next), "password": testPassword}); o["phone"] != next {
		t.Fatalf("changed: %v", o)
	}
}
