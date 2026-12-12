package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/oidc/oidctest"
)

// A signed-in session's chat is not a phone: "sign in", "password" and
// "sign out everywhere" asked there give no link and end nothing. They
// are the chat's doors for who holds the chat's number; in the web chat
// they would hand a session (one made by single sign-on above all) the
// person's own side, their password and every session they have
// (security audit R2-1 to R2-3).
func TestSessionChatOpensNoAccountDoor(t *testing.T) {
	ctx := context.Background()
	w := newYouWorld(t)
	ssoOn(t, w.world)
	idp := oidctest.New()
	t.Cleanup(idp.Close)
	tolu, id := w.person(t, "+2348030000101", "tolu")
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET email = 'tolu@bank.test', email_verified_at = now() WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	tolu.must(200, "GET", "/v1/me/wallet", nil)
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
	for name, c := range map[string]*client{"single sign-on": sso, "password": owner} {
		for _, text := range []string{"sign in", "login", "password", "change password", "sign out everywhere"} {
			out := toJSON(c.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": text}))
			if strings.Contains(out, "#token=") || !strings.Contains(out, "/account") {
				t.Errorf("%s session, %q in the web chat: %s", name, text, out)
			}
		}
	}
	// Nothing of hers ended: her own session still reads her wallet.
	tolu.must(200, "GET", "/v1/me/wallet", nil)
	owner.must(200, "GET", "/v1/me", nil)
}
