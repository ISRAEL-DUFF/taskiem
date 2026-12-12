package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/oidc/oidctest"
)

// No command in a signed-in session's chat changes how the person signs
// in. Adding an email under Account asks a proof (a fresh sign-in, the
// password, a passkey); "email eve@evil.test" typed in the web chat asked
// none, sent the link to that mailbox, and its holder confirmed it as the
// account's email. The chat says where the Account page is instead, for an
// old session, a fresh one and one made by single sign-on alike; and the
// PIN, which pays, is not set there either.
func TestSessionChatChangesNoSignInWay(t *testing.T) {
	ctx := context.Background()
	w, sms := phoneWorld(t)
	mail := mailWorld(t, w)
	you, made := phoneIn(t, w, sms, "+2348030000311", nil)
	started := you.must(201, "POST", "/v1/me/start", map[string]any{"kind": "workflows"})
	mine := &client{t: t, base: w.base, token: started["token"].(string)}

	say := func(c *client, text string) string {
		t.Helper()
		out := toJSON(c.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": text}))
		w.srv.WaitBackground()
		return out
	}
	noDoor := func(who string, c *client) {
		t.Helper()
		for _, text := range []string{"email eve@evil.test", "Email eve@evil.test", "email", "add my email", "pin", "set pin"} {
			if out := say(c, text); !strings.Contains(out, "/account") || strings.Contains(out, "on its way") {
				t.Errorf("%s session, %q in the web chat: %s", who, text, out)
			}
		}
		for _, m := range mail.all() {
			if strings.Contains(m, "To: eve@evil.test") {
				t.Fatalf("%s session: the chat sent a confirmation link to the mailbox it was given:\n%s", who, m)
			}
		}
	}
	noDoor("a fresh", mine)
	// A session someone took, long after the sign-in: the Account page's
	// door is shut to it, and so is the chat's.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE sessions SET created_at = now() - interval '3 days' WHERE user_id = $1`, made["user_id"]); err != nil {
		t.Fatal(err)
	}
	if st, body := mine.do("POST", "/v1/me/email", map[string]any{"email": "eve@evil.test"}); st != 403 || toJSON(body["reauth"]) != `["sign_in"]` {
		t.Fatalf("POST /v1/me/email from an old session: %d %v", st, body)
	}
	noDoor("an old", mine)
	var email string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT email FROM users WHERE id = $1`, made["user_id"]).Scan(&email); err != nil || email == "eve@evil.test" {
		t.Fatalf("the account's email: %q %v", email, err)
	}
}

// The same for a session made by single sign-on, whose chat reaches
// nothing of the person's own.
func TestSSOSessionChatChangesNoSignInWay(t *testing.T) {
	w := newYouWorld(t)
	ssoOn(t, w.world)
	mail := mailWorld(t, w.world)
	idp := oidctest.New()
	t.Cleanup(idp.Close)
	owner := w.tenant(t, "Bank", "owner@bank.test")
	conn := w.oidcConnection(t, owner, idp, "bank.test")
	idp.Claims = map[string]any{"sub": "u-new", "email": "new@bank.test", "email_verified": true}
	_, sso := w.oidcSignIn(t, idp, conn)
	if sso == nil {
		t.Fatal("not signed in")
	}
	for _, text := range []string{"email eve@evil.test", "email", "pin"} {
		out := toJSON(sso.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": text}))
		if !strings.Contains(out, "/account") {
			t.Errorf("a single sign-on session, %q in the web chat: %s", text, out)
		}
	}
	w.srv.WaitBackground()
	for _, m := range mail.all() {
		if strings.Contains(m, "To: eve@evil.test") {
			t.Fatalf("the chat sent a confirmation link to the mailbox it was given:\n%s", m)
		}
	}
}
