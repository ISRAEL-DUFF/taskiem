package api_test

import (
	"regexp"
	"testing"

	"github.com/israel-duff/taskiem/connectors/paystack"
	"github.com/israel-duff/taskiem/engine/oidc/oidctest"
)

// A connect link is used by the person who asked for it, signed in. A
// session made by single sign-on is its business's only: it does not use
// a link the person asked for in another business.
func TestSSOSessionUsesNoOtherBusinessConnectLink(t *testing.T) {
	w := newWAWorld(t)
	ssoOn(t, w.world)
	ps := fakePaystack(t, "sk_test_good0000000000")
	if err := w.env.Registry.Register(paystack.New(paystack.Options{BaseURL: ps.URL})); err != nil {
		t.Fatal(err)
	}
	idp := oidctest.New()
	t.Cleanup(idp.Close)
	// Tolu owns a business of her own, and asks for a link in its chat.
	tolu := w.tenant(t, "Tolu Foods", "tolu@bank.test")
	said := tolu.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "connect Paystack"})["messages"].([]any)
	m := regexp.MustCompile(`/c/([A-Za-z0-9_-]{32})`).FindStringSubmatch(said[len(said)-1].(map[string]any)["text"].(string))
	if m == nil {
		t.Fatalf("no connect link: %v", said)
	}
	// Her employer's identity provider says it is her.
	owner := w.tenant(t, "Bank", "owner@bank.test")
	conn := w.oidcConnection(t, owner, idp, "bank.test")
	idp.Claims = map[string]any{"sub": "u-tolu", "email": "tolu@bank.test", "email_verified": true}
	_, sso := w.oidcSignIn(t, idp, conn)
	if sso == nil {
		t.Fatal("not signed in")
	}
	if me := sso.must(200, "GET", "/v1/me", nil); me["auth_method"] != "sso" || me["user"].(map[string]any)["id"] != userID(t, tolu).String() {
		t.Fatalf("the single sign-on session: %v", toJSON(me))
	}
	if info := sso.must(200, "GET", "/v1/connect/"+m[1], nil); info["sign_in"] != true {
		t.Errorf("another business's connect link takes a single sign-on session for its asker: %v", info["sign_in"])
	}
	if st, body := sso.do("POST", "/v1/connect/"+m[1], map[string]any{"credentials": map[string]any{"secret_key": "sk_test_good0000000000"}, "mode": "test"}); st != 401 || body["sign_in"] != true {
		t.Errorf("a single sign-on session used another business's connect link: %d %v", st, body)
	}
	// Her own session uses it.
	if info := tolu.must(200, "GET", "/v1/connect/"+m[1], nil); info["sign_in"] != false {
		t.Errorf("the link does not take its asker's own session: %v", info["sign_in"])
	}
}
