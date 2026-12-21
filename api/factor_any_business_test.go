package api_test

import (
	"context"
	"testing"

	"github.com/israel-duff/taskiem/engine/webauthn"
)

// An authenticator app is kept per business, but it is the person's
// factor all the same. Someone who signs in with a code to the person's
// number and moves to a business where the person has no authenticator (a
// workspace they start for it) is not "a person with no factor": a sign-in
// moments ago is no proof there, and no passkey, password, email or phone
// is added or changed. The answer names the authenticator.
func TestAuthenticatorInAnyBusinessRefusesRecentSignInAsProof(t *testing.T) {
	ctx := context.Background()
	w, sms := phoneWorld(t)
	mailWorld(t, w)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	owner := w.tenant(t, "Acme", "owner@acme.test")
	acme := tenantOf(t, owner)

	// Ada: an account by phone, an admin of Acme, with an authenticator
	// there.
	const number = "+2348030000141"
	you, made := phoneIn(t, w, sms, number, nil)
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'admin')`, acme, made["user_id"]); err != nil {
		t.Fatal(err)
	}
	into := func(c *client, tenant string) *client {
		t.Helper()
		return &client{t: t, base: w.base, token: c.must(200, "POST", "/v1/me/switch", map[string]any{"tenant_id": tenant})["token"].(string)}
	}
	enrol(t, into(you, acme))

	// Someone else now holds her number. A code signs them in.
	// Acme, where her authenticator is, asks for its code first
	// (TestCodeSessionGivesTheAuthenticatorCodeToEnterItsBusiness).
	thief, _ := phoneIn(t, w, sms, number, nil)
	if st, body := thief.do("POST", "/v1/me/switch", map[string]any{"tenant_id": acme}); st != 401 || body["totp"] != true {
		t.Fatalf("entering Acme by a code alone: %d %v", st, body)
	}
	// They start a workspace of their own, and ask from there.
	started := thief.must(201, "POST", "/v1/me/start", map[string]any{"kind": "workflows"})
	hop := &client{t: t, base: w.base, token: started["token"].(string)}
	elsewhere := func(what, method, path string, body any) {
		t.Helper()
		st, out := hop.do(method, path, body)
		if st != 403 || toJSON(out["reauth"]) != `["totp"]` || out["totp_elsewhere"] != true {
			t.Errorf("%s from a business with no authenticator: %d %v, want 403 naming the authenticator", what, st, out)
		}
	}
	elsewhere("adding a passkey", "POST", "/v1/me/passkeys/options", nil)
	elsewhere("setting a first password", "POST", "/v1/me/password", map[string]any{"new_password": "a long enough password"})
	elsewhere("adding an email", "POST", "/v1/me/email", map[string]any{"email": "thief@evil.test"})
	// Her phone: no code to the old number stands in for the authenticator.
	const next = "+2348030000142"
	if out := hop.must(202, "POST", "/v1/me/phone/start", map[string]any{"phone": next, "confirm_old": true}); out["needs_old_code"] != false || toJSON(out["reauth"]) != `["totp"]` {
		t.Errorf("starting a phone change from a business with no authenticator: %v, want the authenticator asked for", out)
	}
	elsewhere("changing the phone", "POST", "/v1/me/phone/verify", map[string]any{"phone": next, "code": sms.code(t, next), "old_code": "000000"})
	if got := hop.must(200, "GET", "/v1/me/passkeys", nil); len(got["passkeys"].([]any)) != 0 {
		t.Fatalf("a passkey was added: %v", got)
	}

	// Removed from the business where the authenticator was, they are not
	// a person with no factor yet: it counts for 180 days more
	// (TestAuthenticatorCountsAfterLeavingItsBusiness).
	if _, err := w.env.DB.Admin.Exec(ctx, `DELETE FROM memberships WHERE tenant_id = $1 AND user_id = $2`, acme, made["user_id"]); err != nil {
		t.Fatal(err)
	}
	elsewhere("adding a passkey after leaving", "POST", "/v1/me/passkeys/options", nil)
}
