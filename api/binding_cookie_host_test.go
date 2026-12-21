package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/connectors/xenibase/xenibasetest"
	"github.com/israel-duff/taskiem/engine/oidc/oidctest"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/saml/samltest"
)

// The cookie that ties a redirect flow to the browser that started it is
// host-locked where cookies are Secure, as the session cookie is: named
// __Host-, with Path=/ and no Domain, and the plain name is not read. So
// a host beside this one cannot plant a binding of its own and have this
// browser finish a flow someone else started (signing it in to their
// account, or linking their connection).

// hostLocked is the binding cookie named __Host-<name> among cookies,
// checked for what a browser asks of the prefix.
func hostLocked(t *testing.T, cookies []*http.Cookie, name string) *http.Cookie {
	t.Helper()
	var got *http.Cookie
	for _, c := range cookies {
		if c.Name == name {
			t.Fatalf("the plain name was set: %+v", c)
		}
		if c.Name == "__Host-"+name {
			got = c
		}
	}
	if got == nil || !got.Secure || !got.HttpOnly || got.Path != "/" || got.Domain != "" || got.MaxAge <= 0 {
		t.Fatalf("the binding cookie %s: %+v (of %v)", name, got, cookies)
	}
	return got
}

// planted is the cookie a host beside this one could set: the plain name,
// with the starter's own value.
func planted(c *http.Cookie) *http.Cookie {
	return &http.Cookie{Name: strings.TrimPrefix(c.Name, "__Host-"), Value: c.Value}
}

func startRedirect(t *testing.T, u string) (string, []*http.Cookie) {
	t.Helper()
	resp, err := noRedirect.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("GET %s: %d", u, resp.StatusCode)
	}
	return resp.Header.Get("Location"), resp.Cookies()
}

func TestSSOBindingCookieIsHostLocked(t *testing.T) {
	w := ssoWorld(t)
	idp := oidctest.New()
	defer idp.Close()
	owner := w.tenant(t, "Bank", "owner@bank.test")
	conn := w.oidcConnection(t, owner, idp, "bank.test")
	w.srv.SecureCookies = true
	idp.Claims = map[string]any{"sub": "u-eve", "email": "eve@bank.test", "email_verified": true}

	finish := func(plant bool) (string, map[string]*http.Cookie) {
		toIdP, cookies := startRedirect(t, w.base+"/v1/auth/sso/"+conn+"/start")
		bind := hostLocked(t, cookies, "taskiem_sso")
		if bind.SameSite != http.SameSiteLaxMode {
			t.Fatalf("the OIDC binding cookie: %+v", bind)
		}
		if plant {
			bind = planted(bind)
		}
		back, _ := follow(t, get(t, toIdP))
		return followCookies(t, with(get(t, w.local(back)), bind))
	}
	// A sign-in someone else started, with their binding planted under
	// the plain name: the browser is not signed in.
	if landed, got := finish(true); got["__Host-taskiem_session"] != nil || !strings.Contains(landed, "sso_error") {
		t.Fatalf("a planted binding cookie finished the sign-in: %s %v", landed, got)
	}
	// The browser that started it still signs in.
	if landed, got := finish(false); got["__Host-taskiem_session"] == nil || got["__Host-taskiem_session"].Value == "" {
		t.Fatalf("the starter's own browser did not sign in: %s %v", landed, got)
	}
}

// SAML's answer is a cross-site POST, so its binding cookie stays
// SameSite=None; it is host-locked all the same.
func TestSAMLBindingCookieIsHostLocked(t *testing.T) {
	w := ssoWorld(t)
	owner := w.tenant(t, "Bank", "owner@bank.test")
	idp := samltest.New("https://idp.bank.test", "https://idp.bank.test/sso")
	conn := owner.must(201, "POST", "/v1/sso", map[string]any{"protocol": "saml", "name": "ADFS",
		"saml": map[string]any{"metadata_xml": string(idp.Metadata())}, "default_roles": []string{"viewer"}})["id"].(string)
	dom := owner.must(201, "POST", "/v1/sso/"+conn+"/domains", map[string]any{"domain": "bank.test"})
	w.txt["_taskiem-verify.bank.test"] = []string{dom["txt_value"].(string)}
	owner.must(204, "POST", "/v1/sso/domains/bank.test/verify", nil)
	w.srv.SecureCookies = true

	finish := func(plant bool) (string, map[string]*http.Cookie) {
		toIdP, cookies := startRedirect(t, w.base+"/v1/auth/sso/"+conn+"/start")
		bind := hostLocked(t, cookies, "taskiem_sso")
		if bind.SameSite != http.SameSiteNoneMode {
			t.Fatalf("the SAML binding cookie must cross sites: %+v", bind)
		}
		if plant {
			bind = planted(bind)
		}
		u, _ := url.Parse(toIdP)
		a := samltest.Assertion{InResponseTo: requestID(t, u.Query().Get("SAMLRequest")),
			Audience: publicURL + "/v1/auth/sso/saml/" + conn + "/metadata", Recipient: publicURL + "/v1/auth/sso/saml/acs", NameID: "eve@bank.test"}
		form := url.Values{"SAMLResponse": {idp.Response(a)}, "RelayState": {u.Query().Get("RelayState")}}
		req, _ := http.NewRequest("POST", w.base+"/v1/auth/sso/saml/acs", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return followCookies(t, with(req, bind))
	}
	if landed, got := finish(true); got["__Host-taskiem_session"] != nil || !strings.Contains(landed, "sso_error") {
		t.Fatalf("a planted binding cookie finished the sign-in: %s %v", landed, got)
	}
	if landed, got := finish(false); got["__Host-taskiem_session"] == nil || got["__Host-taskiem_session"].Value == "" {
		t.Fatalf("the starter's own browser did not sign in: %s %v", landed, got)
	}
}

func TestOAuthBindingCookieIsHostLocked(t *testing.T) {
	w := newOAuthWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	w.srv.SecureCookies = true

	start := func(name string) (url.Values, *http.Cookie) {
		raw, _ := json.Marshal(map[string]any{"connector": "xenibase@1", "environment": "prod", "name": name})
		req, _ := http.NewRequest("POST", w.base+"/v1/connections/oauth/start", bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+owner.token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		var out map[string]any
		if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&out) != nil {
			t.Fatalf("start: status %d", resp.StatusCode)
		}
		u, err := url.Parse(out["url"].(string))
		if err != nil {
			t.Fatal(err)
		}
		return u.Query(), hostLocked(t, resp.Cookies(), "taskiem_oauth")
	}
	q, bind := start("planted")
	w.fake.AddOAuthCode(xenibasetest.OAuthCode{Code: "code-1", Challenge: q.Get("code_challenge"), Scopes: []string{"read", "write"}, ProjectIDs: []string{oauthProject}})
	if back := w.callbackFrom(t, url.Values{"code": {"code-1"}, "state": {q.Get("state")}}, planted(bind)); back.Get("linked") != "" || back.Get("error") == "" {
		t.Fatalf("a planted binding cookie finished linking: %v", back)
	}
	q, bind = start("own")
	w.fake.AddOAuthCode(xenibasetest.OAuthCode{Code: "code-2", Challenge: q.Get("code_challenge"), Scopes: []string{"read", "write"}, ProjectIDs: []string{oauthProject}})
	if back := w.callbackFrom(t, url.Values{"code": {"code-2"}, "state": {q.Get("state")}}, bind); back.Get("linked") == "" {
		t.Fatalf("the starter's own browser did not link: %v", back)
	}
}

func TestSlackInstallBindingCookieIsHostLocked(t *testing.T) {
	w := newSlackInstallWorld(t)
	w.srv.SecureCookies = true

	start := func() (string, *http.Cookie) {
		loc, cookies := startRedirect(t, w.base+"/v1/slack/install")
		u, err := url.Parse(loc)
		if err != nil {
			t.Fatal(err)
		}
		return u.Query().Get("state"), hostLocked(t, cookies, "taskiem_slack_install")
	}
	state, bind := start()
	if loc := w.finishInstall(t, state, "good-code", planted(bind)); !strings.Contains(loc, "/slack/added?error=") {
		t.Fatalf("a planted binding cookie finished the install: %s", loc)
	}
	state, bind = start()
	if loc := w.finishInstall(t, state, "good-code", &http.Cookie{Name: bind.Name, Value: bind.Value}); loc != "https://slack.com/app_redirect?app=A0TASKIEM&team=T0ACME" {
		t.Fatalf("the starter's own browser did not install: %s", loc)
	}
}

func TestOperatorSSOBindingCookieIsHostLocked(t *testing.T) {
	w := opsWorld(t)
	w.srv.PublicURL = publicURL
	idp := oidctest.New()
	defer idp.Close()
	w.srv.Ops.OIDC = &api.OpsOIDC{Name: "Okta", Issuer: idp.URL, ClientID: idp.ClientID, ClientSecret: idp.ClientSecret}
	if _, err := ops.Add(context.Background(), w.env.Store.Pool, "ada@taskiem.test", "Ada", "cli:test"); err != nil {
		t.Fatal(err)
	}
	w.srv.SecureCookies = true
	idp.Claims = map[string]any{"sub": "u-ada", "email": "ada@taskiem.test", "email_verified": true}

	finish := func(plant bool) (string, map[string]*http.Cookie) {
		toIdP, cookies := startRedirect(t, w.base+"/v1/ops/auth/sso/start")
		bind := hostLocked(t, cookies, "taskiem_ops_sso")
		if plant {
			bind = planted(bind)
		}
		back, _ := follow(t, get(t, toIdP))
		return followCookies(t, with(get(t, w.local(back)), bind))
	}
	session := func(got map[string]*http.Cookie) bool {
		c := got["__Secure-taskiem_ops_session"]
		return c != nil && c.Value != ""
	}
	if landed, got := finish(true); session(got) || !strings.Contains(landed, "sso_error") {
		t.Fatalf("a planted binding cookie signed an operator in: %s %v", landed, got)
	}
	if landed, got := finish(false); !session(got) {
		t.Fatalf("the starter's own browser did not sign in: %s %v", landed, got)
	}
}
