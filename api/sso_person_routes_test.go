package api_test

import (
	"context"
	"testing"

	"github.com/israel-duff/taskiem/engine/oidc/oidctest"
)

// A single sign-on session is refused everything that acts on the person,
// whatever its address: her PIN by its second address, her phones, turning
// code sign-in off, her passkeys and her linked chats. With these a
// business's identity provider could remove the PIN that pays from her own
// wallet, end her own phone's sessions and shut the only door she has to
// her own side.
func TestSSOSessionReachesNothingOfThePerson(t *testing.T) {
	ctx := context.Background()
	w := newYouWorld(t)
	ssoOn(t, w.world)
	idp := oidctest.New()
	t.Cleanup(idp.Close)
	const number = "+2348030000121"
	tolu, id := w.person(t, number, "tolu-own")
	tolu.must(200, "GET", "/v1/me/wallet", nil)
	// Her own PIN, set on her own side behind a code to her phone.
	tolu.must(202, "POST", "/v1/me/pin/code", map[string]any{"via": "sms"})
	tolu.must(200, "PUT", "/v1/me/pin", map[string]any{"pin": "4829", "code": w.sms.code(t, number)})
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET email = 'tolu@bank.test', email_verified_at = now() WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE user_devices SET proved_at = COALESCE(proved_at, now()), proved_by = COALESCE(proved_by, 'email') WHERE user_id = $1`, id); err != nil {
		t.Fatal(err)
	}

	owner := w.tenant(t, "Bank", "owner@bank.test")
	conn := w.oidcConnection(t, owner, idp, "bank.test")
	idp.Claims = map[string]any{"sub": "u-tolu", "email": "tolu@bank.test", "email_verified": true}
	_, sso := w.oidcSignIn(t, idp, conn)
	if sso == nil {
		t.Fatal("not signed in")
	}
	if me := sso.must(200, "GET", "/v1/me", nil); me["auth_method"] != "sso" {
		t.Fatalf("not a single sign-on session: %v", toJSON(me))
	}
	// Her own phone is also open in the business she now belongs to.
	tolu = &client{t: t, base: w.base, token: tolu.must(200, "POST", "/v1/me/switch", map[string]any{"tenant_id": tenantID(t, sso).String()})["token"].(string)}
	devices, _ := tolu.must(200, "GET", "/v1/me/devices", nil)["devices"].([]any)
	if len(devices) == 0 {
		t.Fatal("she has no phone listed")
	}
	phone := devices[0].(map[string]any)["id"].(string)

	for _, route := range []struct {
		method, path string
		body         any
	}{
		{"DELETE", "/v1/me/pin", nil}, {"DELETE", "/v1/me/whatsapp/pin", nil}, {"PUT", "/v1/me/whatsapp/pin", map[string]any{"pin": "4829"}},
		{"PUT", "/v1/me/chat-signin", map[string]any{"on": false}}, {"PUT", "/v1/me/passkey-only", map[string]any{"on": false}},
		{"GET", "/v1/me/devices", nil}, {"DELETE", "/v1/me/devices/" + phone, nil},
		{"GET", "/v1/me/passkeys", nil}, {"DELETE", "/v1/me/passkeys/AAAA", nil},
		{"GET", "/v1/me/whatsapp", nil}, {"POST", "/v1/me/whatsapp", map[string]any{"number": number}}, {"DELETE", "/v1/me/whatsapp", nil},
		{"GET", "/v1/me/telegram", nil}, {"POST", "/v1/me/telegram", map[string]any{}}, {"DELETE", "/v1/me/telegram", nil},
		{"GET", "/v1/me/slack", nil}, {"POST", "/v1/me/slack", map[string]any{}}, {"DELETE", "/v1/me/slack", nil},
		{"POST", "/v1/me/email", map[string]any{"email": "other@evil.test"}}, {"POST", "/v1/me/password", map[string]any{"new_password": "a long enough password"}},
		{"POST", "/v1/me/chat-link", map[string]any{"token": "x"}}, {"GET", "/v1/me/invitations", nil}, {"POST", "/v1/me/start", map[string]any{"kind": "workflows"}},
		{"POST", "/v1/auth/second-proof/password", map[string]any{"password": "x"}},
	} {
		if st, body := sso.do(route.method, route.path, route.body); st != 403 || body["sso_session"] != true {
			t.Errorf("%s %s from a single sign-on session: %d %v, want 403 sso_session", route.method, route.path, st, body)
		}
	}

	// Nothing of hers changed: her PIN stands, her phone's session lives,
	// and a code to her phone still signs her in.
	if got := tolu.must(200, "GET", "/v1/me/pin", nil); got["set"] != true {
		t.Errorf("her PIN after the single sign-on session: %v", got)
	}
	var chatSignin bool
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT chat_signin FROM users WHERE id = $1`, id).Scan(&chatSignin); err != nil || !chatSignin {
		t.Errorf("code sign-in after the single sign-on session: %v %v", chatSignin, err)
	}

	// What a business session needs stays open: who it is, its businesses,
	// its notices in this business, and step-up for the business's approvals.
	for _, route := range [][2]string{{"GET", "/v1/me"}, {"GET", "/v1/me/businesses"}, {"GET", "/v1/me/notification-settings"}, {"GET", "/v1/workflows"}} {
		sso.must(200, route[0], route[1], nil)
	}
	if st, body := sso.do("POST", "/v1/me/step-up/options", map[string]any{"operation": "approval.decide", "target": "x"}); body["sso_session"] == true {
		t.Errorf("step-up from a single sign-on session: %d %v", st, body)
	}
	sso.must(204, "POST", "/v1/auth/logout", nil)
}
