package api_test

import (
	"context"
	"testing"

	"github.com/israel-duff/taskiem/engine/oidc/oidctest"
)

// A session made by single sign-on is a business session only (security
// audit AUTHZ-1, AUTH-10). The identity provider is the business's, so
// what it vouches for stops at that business: such a session reaches
// nothing of the person's own side (their wallet, their chats, their
// phone, their PIN), cannot move there, and is no proof for adding or
// changing how the person signs in.
func TestSSOSessionIsABusinessSessionOnly(t *testing.T) {
	ctx := context.Background()
	w := newYouWorld(t)
	ssoOn(t, w.world)
	idp := oidctest.New()
	defer idp.Close()

	// Tolu is a person on Taskiem, by her phone, with her work email.
	tolu, id := w.person(t, "+2348030000101", "tolu")
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET email = 'tolu@bank.test', email_verified_at = now() WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	tolu.must(200, "GET", "/v1/me/wallet", nil)

	// Her employer's identity provider says it is her.
	owner := w.tenant(t, "Bank", "owner@bank.test")
	conn := w.oidcConnection(t, owner, idp, "bank.test")
	idp.Claims = map[string]any{"sub": "u-tolu", "email": "tolu@bank.test", "email_verified": true}
	_, sso := w.oidcSignIn(t, idp, conn)
	if sso == nil {
		t.Fatal("not signed in")
	}
	me := sso.must(200, "GET", "/v1/me", nil)
	if me["auth_method"] != "sso" || me["user"].(map[string]any)["id"] != id.String() {
		t.Fatalf("the single sign-on session: %v", me)
	}
	// The business it vouches for is open; her own side is not.
	sso.must(200, "GET", "/v1/workflows", nil)
	sso.must(200, "GET", "/v1/me/businesses", nil)
	phone := map[string]any{"phone": "+2348030000199"}
	for _, route := range []struct {
		method, path string
		body         any
	}{
		{"GET", "/v1/me/wallet", nil}, {"GET", "/v1/me/transactions", nil}, {"GET", "/v1/me/payments", nil}, {"GET", "/v1/me/chats", nil},
		{"GET", "/v1/me/people", nil}, {"GET", "/v1/me/conversations", nil}, {"GET", "/v1/me/saved", nil}, {"GET", "/v1/me/pin", nil},
		{"GET", "/v1/me/fingerprint", nil}, {"GET", "/v1/me/push", nil}, {"POST", "/v1/me/phone/start", phone},
		{"POST", "/v1/me/phone/verify", map[string]any{"phone": "+2348030000199", "code": "000000"}},
	} {
		if st, body := sso.do(route.method, route.path, route.body); st != 403 || body["sso_session"] != true {
			t.Errorf("%s %s from a single sign-on session: %d %v", route.method, route.path, st, body)
		}
	}
	if w.sms.count("+2348030000199") != 0 {
		t.Error("a single sign-on session had a code sent to change the person's phone")
	}
	// It does not move to her own side either.
	if st, body := sso.do("POST", "/v1/me/switch", map[string]any{"tenant_id": nil}); st != 409 || body["sign_in"] != true {
		t.Errorf("a single sign-on session switched to the person's own side: %d %v", st, body)
	}
	// Tolu has no passkey, authenticator or password: the sign-in moments
	// ago was the provider's word, so it adds no factor to her account.
	for _, route := range []string{"/v1/me/passkeys/options", "/v1/me/totp"} {
		if st, body := sso.do("POST", route, nil); st != 403 || toJSON(body["reauth"]) != `["sign_in"]` {
			t.Errorf("POST %s from a single sign-on session: %d %v", route, st, body)
		}
	}
	// Her own session still reaches her own side.
	tolu.must(200, "GET", "/v1/me/wallet", nil)
}
