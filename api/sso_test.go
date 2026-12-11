package api_test

import (
	"bytes"
	"compress/flate"
	"context"
	"encoding/base64"
	"encoding/xml"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/oidc/oidctest"
	"github.com/israel-duff/taskiem/engine/saml/samltest"
)

const publicURL = "https://app.taskiem.test"

func ssoWorld(t *testing.T) *world {
	w := newWorld(t)
	ssoOn(t, w)
	return w
}

// ssoOn gives a world what single sign-on needs: a public address and DNS
// answers of the test's own.
func ssoOn(t *testing.T, w *world) {
	w.srv.PublicURL = publicURL
	w.srv.LoginBurst = 100
	txt := map[string][]string{}
	old := api.LookupTXT
	api.LookupTXT = func(_ context.Context, name string) ([]string, error) { return txt[name], nil }
	t.Cleanup(func() { api.LookupTXT = old })
	w.txt = txt
}

// oidcConnection sets up an OIDC connection for domain, verified, whose
// people join as viewers, and returns its id.
func (w *world) oidcConnection(t *testing.T, owner *client, idp *oidctest.Provider, domain string) string {
	t.Helper()
	id := owner.must(201, "POST", "/v1/sso", map[string]any{"protocol": "oidc", "name": "Okta",
		"oidc":          map[string]any{"issuer": idp.URL, "client_id": idp.ClientID, "client_secret": idp.ClientSecret},
		"default_roles": []string{"viewer"}})["id"].(string)
	dom := owner.must(201, "POST", "/v1/sso/"+id+"/domains", map[string]any{"domain": domain})
	w.txt["_taskiem-verify."+domain] = []string{dom["txt_value"].(string)}
	owner.must(204, "POST", "/v1/sso/domains/"+domain+"/verify", nil)
	return id
}

var noRedirect = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// local turns a public URL of ours into the test server's.
func (w *world) local(u string) string { return strings.Replace(u, publicURL, w.base, 1) }

// follow makes a request without following redirects and returns where it
// points and the session cookie it set, if any.
func follow(t *testing.T, req *http.Request) (string, string) {
	t.Helper()
	loc, cookies := followCookies(t, req)
	tok := ""
	if c := cookies["taskiem_session"]; c != nil {
		tok = c.Value
	}
	return loc, tok
}

func followCookies(t *testing.T, req *http.Request) (string, map[string]*http.Cookie) {
	t.Helper()
	resp, err := noRedirect.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusFound {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("%s %s: %d %s", req.Method, req.URL, resp.StatusCode, b)
	}
	cookies := map[string]*http.Cookie{}
	for _, c := range resp.Cookies() {
		cookies[c.Name] = c
	}
	return resp.Header.Get("Location"), cookies
}

// ssoStart starts a sign-in and returns where it sends the browser and the
// cookie that binds the sign-in to it.
func ssoStart(t *testing.T, u string) (string, *http.Cookie) {
	t.Helper()
	loc, cookies := followCookies(t, get(t, u))
	if cookies["taskiem_sso"] == nil {
		t.Fatalf("start set no binding cookie")
	}
	return loc, cookies["taskiem_sso"]
}

// with adds a cookie to a request.
func with(req *http.Request, c *http.Cookie) *http.Request {
	if c != nil {
		req.AddCookie(&http.Cookie{Name: c.Name, Value: c.Value})
	}
	return req
}

func get(t *testing.T, u string) *http.Request {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		t.Fatal(err)
	}
	return req
}

// oidcSignIn runs the whole code flow and returns where it lands and the
// session.
func (w *world) oidcSignIn(t *testing.T, idp *oidctest.Provider, conn string) (string, *client) {
	t.Helper()
	toIdP, bind := ssoStart(t, w.base+"/v1/auth/sso/"+conn+"/start?return_to=/runs")
	back, _ := follow(t, get(t, toIdP))
	landed, tok := follow(t, with(get(t, w.local(back)), bind))
	if tok == "" {
		return landed, nil
	}
	return landed, &client{t: t, base: w.base, token: tok}
}

func TestOIDCSignIn(t *testing.T) {
	w := ssoWorld(t)
	idp := oidctest.New()
	defer idp.Close()
	owner := w.tenant(t, "Bank", "owner@bank.test")

	conn := owner.must(201, "POST", "/v1/sso", map[string]any{"protocol": "oidc", "name": "Okta",
		"oidc":          map[string]any{"issuer": idp.URL, "client_id": idp.ClientID, "client_secret": idp.ClientSecret, "groups_claim": "groups"},
		"default_roles": []string{"viewer"}, "group_roles": map[string]any{"treasury": []string{"operator"}}})
	id := conn["id"].(string)
	if conn["redirect_uri"] != publicURL+"/v1/auth/sso/oidc/callback" {
		t.Errorf("redirect uri %v", conn["redirect_uri"])
	}

	// The domain routes nobody, and signs nobody in, until verified.
	dom := owner.must(201, "POST", "/v1/sso/"+id+"/domains", map[string]any{"domain": "bank.test"})
	anon := &client{t: t, base: w.base}
	if out := anon.must(200, "POST", "/v1/auth/sso/discover", map[string]any{"email": "ada@bank.test"}); out["sso"] != false {
		t.Errorf("unverified domain routes: %v", out)
	}
	idp.Claims = map[string]any{"sub": "u-ada", "email": "ada@bank.test", "email_verified": true, "name": "Ada", "groups": []any{"treasury"}}
	if landed, c := w.oidcSignIn(t, idp, id); c != nil || !strings.Contains(landed, "sso_error") {
		t.Fatalf("signed in on an unverified domain: %s", landed)
	}
	owner.must(409, "POST", "/v1/sso/domains/bank.test/verify", nil)
	w.txt["_taskiem-verify.bank.test"] = []string{dom["txt_value"].(string)}
	owner.must(204, "POST", "/v1/sso/domains/bank.test/verify", nil)
	if out := anon.must(200, "POST", "/v1/auth/sso/discover", map[string]any{"email": "Ada@Bank.test"}); out["sso"] != true || out["connection_id"] != id {
		t.Errorf("discover: %v", out)
	}

	// First sign-in creates the member with mapped roles.
	landed, ada := w.oidcSignIn(t, idp, id)
	if ada == nil || landed != "/runs" {
		t.Fatalf("sign-in landed %s", landed)
	}
	me := ada.must(200, "GET", "/v1/me", nil)
	if me["auth_method"] != "sso" || strings.Join(toStrings(me["roles"]), ",") != "operator,viewer" {
		t.Fatalf("me: %v", me)
	}
	// Ada has no factor of her own, and the sign-in was her employer's
	// word, not hers: it sets up no factor on her account, however fresh
	// (security audit AUTH-10; sso_boundary_test.go).
	if st, body := ada.do("POST", "/v1/me/totp", nil); st != 403 || toJSON(body["reauth"]) != `["sign_in"]` {
		t.Fatalf("an SSO session sets up a factor: %d %v", st, body)
	}
	// Leaving the group takes away the role SSO gave, not others.
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "ada@bank.test", "roles": []string{"approver"}})
	idp.Claims["groups"] = []any{}
	_, ada = w.oidcSignIn(t, idp, id)
	if roles := strings.Join(toStrings(ada.must(200, "GET", "/v1/me", nil)["roles"]), ","); roles != "approver,viewer" {
		t.Errorf("after leaving the group: %s", roles)
	}

	// Refusals: another domain, an unverified email, a replayed callback.
	idp.Claims = map[string]any{"sub": "u-eve", "email": "eve@evil.test", "email_verified": true}
	if _, c := w.oidcSignIn(t, idp, id); c != nil {
		t.Error("signed in someone outside the connection's domains")
	}
	idp.Claims = map[string]any{"sub": "u-bob", "email": "bob@bank.test", "email_verified": false}
	if _, c := w.oidcSignIn(t, idp, id); c != nil {
		t.Error("signed in an unverified email")
	}
	idp.Claims = map[string]any{"sub": "u-ada", "email": "ada@bank.test", "email_verified": true}
	toIdP, bind := ssoStart(t, w.base+"/v1/auth/sso/"+id+"/start")
	back, _ := follow(t, get(t, toIdP))
	follow(t, with(get(t, w.local(back)), bind))
	if landed, tok := follow(t, with(get(t, w.local(back)), bind)); tok != "" || !strings.Contains(landed, "sso_error") {
		t.Error("a replayed callback signed in")
	}
	// A sign-in finishes only in the browser that started it: someone
	// cannot start one and send the callback to a victim (login CSRF).
	toIdP, _ = ssoStart(t, w.base+"/v1/auth/sso/"+id+"/start")
	back, _ = follow(t, get(t, toIdP))
	if landed, tok := follow(t, get(t, w.local(back))); tok != "" || !strings.Contains(landed, "sso_error") {
		t.Error("a callback without the starting browser's cookie signed in")
	}
	_, other := ssoStart(t, w.base+"/v1/auth/sso/"+id+"/start")
	toIdP, _ = ssoStart(t, w.base+"/v1/auth/sso/"+id+"/start")
	back, _ = follow(t, get(t, toIdP))
	if landed, tok := follow(t, with(get(t, w.local(back)), other)); tok != "" || !strings.Contains(landed, "sso_error") {
		t.Error("a callback with another sign-in's cookie signed in")
	}
	// Return addresses stay on our pages.
	for _, ret := range []string{"//evil.test/x", "/%5Cevil.test", "/%5C%5Cevil.test", "/%09/evil.test", "/%2F/evil.test", `/\evil.test`, "/\t/evil.test", "https://evil.test"} {
		toIdP, bind = ssoStart(t, w.base+"/v1/auth/sso/"+id+"/start?return_to="+url.QueryEscape(ret))
		back, _ = follow(t, get(t, toIdP))
		if landed, _ := follow(t, with(get(t, w.local(back)), bind)); landed != "/" {
			t.Errorf("open redirect with %s: %s", ret, landed)
		}
	}

	// Enforced: members on the domain cannot use their password.
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "bob@bank.test", "password": "correct horse battery", "roles": []string{"viewer"}})
	owner.must(204, "PUT", "/v1/sso/"+id, map[string]any{"default_roles": []string{"viewer"}, "group_roles": map[string]any{}, "enforce": true})
	if st, body := anon.do("POST", "/v1/auth/login", map[string]any{"email": "bob@bank.test", "password": "correct horse battery"}); st != 401 || body["sso_required"] != true {
		t.Errorf("password under enforcement: %d %v", st, body)
	}
	if _, c := w.oidcSignIn(t, idp, id); c == nil {
		t.Error("SSO stopped working under enforcement")
	}
	// Owners are exempt: a broken identity provider cannot lock the tenant out.
	w.login(t, "owner@bank.test", "correct horse battery")
}

func TestSSOMappingCannotEscalate(t *testing.T) {
	w := ssoWorld(t)
	idp := oidctest.New()
	defer idp.Close()
	owner := w.tenant(t, "Bank", "owner@bank.test")
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "adm@bank.test", "password": "correct horse battery", "roles": []string{"admin"}})
	adm := w.login(t, "adm@bank.test", "correct horse battery")
	cfg := map[string]any{"issuer": idp.URL, "client_id": idp.ClientID, "client_secret": idp.ClientSecret}
	// An administrator changes the roles of a connection an owner set up,
	// held to what they could grant.
	conn := owner.must(201, "POST", "/v1/sso", map[string]any{"protocol": "oidc", "name": "x", "oidc": cfg, "default_roles": []string{"viewer"}})["id"].(string)
	adm.must(403, "PUT", "/v1/sso/"+conn, map[string]any{"group_roles": map[string]any{"it": []string{"owner"}}})
	owner.must(201, "PUT", "/v1/roles/privacy", map[string]any{"permissions": []string{"pii.reveal"}})
	adm.must(403, "PUT", "/v1/sso/"+conn, map[string]any{"default_roles": []string{"privacy"}})
	adm.must(204, "PUT", "/v1/sso/"+conn, map[string]any{"default_roles": []string{"viewer"}, "group_roles": map[string]any{"ops": []string{"operator"}}})
}

// TestSSOSetupIsOwners: a provider and its domains decide who can sign in
// as an existing member, owners included, so only an owner adds a
// connection, adds a domain or verifies one. Otherwise an administrator
// could point a provider they run at the owners' domain and sign in as
// an owner (finding F39).
func TestSSOSetupIsOwners(t *testing.T) {
	w := ssoWorld(t)
	idp := oidctest.New()
	defer idp.Close()
	owner := w.tenant(t, "Acme", "owner@acme.test")
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "adm@acme.test", "password": "correct horse battery", "roles": []string{"admin"}})
	adm := w.login(t, "adm@acme.test", "correct horse battery")
	cfg := map[string]any{"issuer": idp.URL, "client_id": idp.ClientID, "client_secret": idp.ClientSecret}

	adm.must(403, "POST", "/v1/sso", map[string]any{"protocol": "oidc", "name": "mine", "oidc": cfg, "default_roles": []string{"viewer"}})
	id := owner.must(201, "POST", "/v1/sso", map[string]any{"protocol": "oidc", "name": "Okta", "oidc": cfg, "default_roles": []string{"viewer"}})["id"].(string)
	adm.must(403, "POST", "/v1/sso/"+id+"/domains", map[string]any{"domain": "acme.test"})
	dom := owner.must(201, "POST", "/v1/sso/"+id+"/domains", map[string]any{"domain": "acme.test"})
	w.txt["_taskiem-verify.acme.test"] = []string{dom["txt_value"].(string)}
	adm.must(403, "POST", "/v1/sso/domains/acme.test/verify", nil)
	owner.must(204, "POST", "/v1/sso/domains/acme.test/verify", nil)
	// An owner's key acts with no roles of its own: setup stays a person's.
	key := keyFor(t, owner, "", "member.manage", "workflow.read", "run.read", "table.read", "invoice.read", "school.read")
	key.must(403, "POST", "/v1/sso", map[string]any{"protocol": "oidc", "name": "k", "oidc": cfg, "default_roles": []string{"viewer"}})
	// The administrator still sees connections and changes their roles.
	adm.must(200, "GET", "/v1/sso", nil)
	adm.must(204, "PUT", "/v1/sso/"+id, map[string]any{"default_roles": []string{"viewer"}})
}

func TestSSODomainClaims(t *testing.T) {
	w := ssoWorld(t)
	idp := oidctest.New()
	defer idp.Close()
	cfg := map[string]any{"issuer": idp.URL, "client_id": idp.ClientID, "client_secret": idp.ClientSecret}
	owner := w.tenant(t, "Bank", "owner@bank.test")
	bank := owner.must(201, "POST", "/v1/sso", map[string]any{"protocol": "oidc", "name": "x", "oidc": cfg, "default_roles": []string{"viewer"}})["id"].(string)
	other := w.tenant(t, "Other", "owner@other.test")
	oc := other.must(201, "POST", "/v1/sso", map[string]any{"protocol": "oidc", "name": "y", "oidc": cfg})["id"].(string)

	// A tenant cannot hang a domain on another tenant's connection, through
	// the API or past it: the key includes the tenant.
	other.must(404, "POST", "/v1/sso/"+bank+"/domains", map[string]any{"domain": "other.test"})
	otherTenant, _ := uuid.Parse(other.must(200, "GET", "/v1/me", nil)["tenant_id"].(string))
	err := db.InTenantTx(context.Background(), w.env.Store.Pool, []uuid.UUID{otherTenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(), `INSERT INTO sso_domains (domain, connection_id, tenant_id, token) VALUES ('other.test', $1, $2, 'x')`, bank, otherTenant)
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "23503") {
		t.Fatalf("a domain on another tenant's connection: %v", err)
	}

	// An unverified claim does not keep the domain's owner from claiming
	// it; a verified claim is exclusive.
	squat := other.must(201, "POST", "/v1/sso/"+oc+"/domains", map[string]any{"domain": "bank.test"})
	dom := owner.must(201, "POST", "/v1/sso/"+bank+"/domains", map[string]any{"domain": "bank.test"})
	owner.must(409, "POST", "/v1/sso/"+bank+"/domains", map[string]any{"domain": "bank.test"})
	w.txt["_taskiem-verify.bank.test"] = []string{dom["txt_value"].(string), squat["txt_value"].(string)}
	owner.must(204, "POST", "/v1/sso/domains/bank.test/verify", nil)
	other.must(409, "POST", "/v1/sso/domains/bank.test/verify", nil)
	if out := (&client{t: t, base: w.base}).must(200, "POST", "/v1/auth/sso/discover", map[string]any{"email": "ada@bank.test"}); out["connection_id"] != bank {
		t.Errorf("discover: %v", out)
	}
}

func TestSafeReturn(t *testing.T) {
	for in, want := range map[string]string{
		"/runs": "/runs", "/runs/1?tab=steps#x": "/runs/1?tab=steps#x", "": "/", "runs": "/",
		"//evil.test": "/", `/\evil.test`: "/", "/%5Cevil.test": "/", "/%5c%5cevil.test": "/", "/\t/evil.test": "/",
		"/%09/evil.test": "/", "/%2F/evil.test": "/", "/x\r\nSet-Cookie: a=b": "/", "/\x7f": "/", "https://evil.test/": "/",
	} {
		if got := api.SafeReturn(in); got != want {
			t.Errorf("safeReturn(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSAMLSignIn(t *testing.T) {
	w := ssoWorld(t)
	owner := w.tenant(t, "Bank", "owner@bank.test")
	idp := samltest.New("https://idp.bank.test", "https://idp.bank.test/sso")
	conn := owner.must(201, "POST", "/v1/sso", map[string]any{"protocol": "saml", "name": "ADFS",
		"saml":          map[string]any{"metadata_xml": string(idp.Metadata()), "name_attr": "name", "groups_attr": "groups"},
		"default_roles": []string{"viewer"}, "group_roles": map[string]any{"approvers": []string{"approver"}}})
	id := conn["id"].(string)
	dom := owner.must(201, "POST", "/v1/sso/"+id+"/domains", map[string]any{"domain": "bank.test"})
	w.txt["_taskiem-verify.bank.test"] = []string{dom["txt_value"].(string)}
	owner.must(204, "POST", "/v1/sso/domains/bank.test/verify", nil)

	md, err := http.Get(w.local(conn["metadata_url"].(string)))
	if err != nil {
		t.Fatal(err)
	}
	mdb, _ := io.ReadAll(md.Body)
	_ = md.Body.Close()
	if !strings.Contains(string(mdb), "/v1/auth/sso/saml/acs") {
		t.Errorf("sp metadata: %s", mdb)
	}

	signIn := func(edit func(*samltest.Assertion)) string {
		toIdP, bind := ssoStart(t, w.base+"/v1/auth/sso/"+id+"/start?return_to=/approvals")
		// The answer comes back as a cross-site POST, which carries only a
		// SameSite=None cookie.
		if bind.SameSite != http.SameSiteNoneMode || !bind.Secure || !bind.HttpOnly {
			t.Errorf("saml binding cookie: %+v", bind)
		}
		u, _ := url.Parse(toIdP)
		a := samltest.Assertion{InResponseTo: requestID(t, u.Query().Get("SAMLRequest")), Audience: conn["entity_id"].(string), Recipient: conn["acs_url"].(string),
			NameID: "ada@bank.test", Attributes: map[string][]string{"name": {"Ada"}, "groups": {"approvers"}}}
		if edit != nil {
			edit(&a)
		}
		form := url.Values{"SAMLResponse": {idp.Response(a)}, "RelayState": {u.Query().Get("RelayState")}}
		req, _ := http.NewRequest("POST", w.base+"/v1/auth/sso/saml/acs", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		with(req, bind)
		landed, tok := follow(t, req)
		if tok == "" {
			return landed
		}
		c := &client{t: t, base: w.base, token: tok}
		if roles := strings.Join(toStrings(c.must(200, "GET", "/v1/me", nil)["roles"]), ","); roles != "approver,viewer" {
			t.Errorf("roles %s", roles)
		}
		return landed
	}
	if landed := signIn(nil); landed != "/approvals" {
		t.Fatalf("saml sign-in landed %s", landed)
	}
	if landed := signIn(func(a *samltest.Assertion) { a.InResponseTo = "_another" }); !strings.Contains(landed, "sso_error") {
		t.Error("an answer to another request signed in")
	}
	if landed := signIn(func(a *samltest.Assertion) { a.NameID = "eve@evil.test" }); !strings.Contains(landed, "sso_error") {
		t.Error("someone outside the domains signed in")
	}
}

// requestID reads the ID of a deflated, base64 AuthnRequest.
func requestID(t *testing.T, encoded string) string {
	t.Helper()
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	xmlb, err := io.ReadAll(flate.NewReader(bytes.NewReader(raw)))
	if err != nil {
		t.Fatal(err)
	}
	var req struct {
		ID string `xml:"ID,attr"`
	}
	if err := xml.Unmarshal(xmlb, &req); err != nil {
		t.Fatal(err)
	}
	return req.ID
}

// An administrator who signs in through SSO is not confined to adding a
// passkey (decision 0068, amendment of 11 December 2026): single sign-on is the
// business's own proof of them, and it cannot add a passkey to the
// person's account, which is theirs in every business and on their own
// side. An administrator who signs in with a password is still held
// (TestAdminsAreHeldToPasskeys).
func TestSSOAdminsAreNotConfinedToEnrolling(t *testing.T) {
	w := ssoWorld(t)
	idp := oidctest.New()
	defer idp.Close()
	owner := w.tenant(t, "Bank", "owner@bank.test")
	conn := owner.must(201, "POST", "/v1/sso", map[string]any{"protocol": "oidc", "name": "Okta",
		"oidc":          map[string]any{"issuer": idp.URL, "client_id": idp.ClientID, "client_secret": idp.ClientSecret, "groups_claim": "groups"},
		"default_roles": []string{"viewer"}, "group_roles": map[string]any{"it": []string{"admin"}}})
	id := conn["id"].(string)
	dom := owner.must(201, "POST", "/v1/sso/"+id+"/domains", map[string]any{"domain": "bank.test"})
	w.txt["_taskiem-verify.bank.test"] = []string{dom["txt_value"].(string)}
	owner.must(204, "POST", "/v1/sso/domains/bank.test/verify", nil)
	w.srv.RequireAdminPasskeys = true

	idp.Claims = map[string]any{"sub": "u-ada", "email": "ada@bank.test", "email_verified": true, "groups": []any{"it"}}
	_, ada := w.oidcSignIn(t, idp, id)
	if ada == nil {
		t.Fatal("not signed in")
	}
	if me := ada.must(200, "GET", "/v1/me", nil); me["enrol_passkey"] != false || me["auth_method"] != "sso" {
		t.Fatalf("an SSO administrator without a passkey: %v", me)
	}
	ada.must(200, "GET", "/v1/workflows", nil)
	if st, body := ada.do("POST", "/v1/me/passkeys/options", nil); st != 403 || toJSON(body["reauth"]) != `["sign_in"]` {
		t.Fatalf("an SSO session was offered a passkey to add: %d %v", st, body)
	}
	// A member without administrative permissions is not held.
	idp.Claims = map[string]any{"sub": "u-bob", "email": "bob@bank.test", "email_verified": true}
	_, bob := w.oidcSignIn(t, idp, id)
	bob.must(200, "GET", "/v1/workflows", nil)
}

// samlSignIn signs nameID in through a SAML connection and returns where
// it lands and the session, if one was made.
func (w *world) samlSignIn(t *testing.T, idp *samltest.IdP, conn, nameID string) (string, *client) {
	t.Helper()
	toIdP, bind := ssoStart(t, w.base+"/v1/auth/sso/"+conn+"/start")
	u, _ := url.Parse(toIdP)
	a := samltest.Assertion{InResponseTo: requestID(t, u.Query().Get("SAMLRequest")),
		Audience: publicURL + "/v1/auth/sso/saml/" + conn + "/metadata", Recipient: publicURL + "/v1/auth/sso/saml/acs", NameID: nameID}
	form := url.Values{"SAMLResponse": {idp.Response(a)}, "RelayState": {u.Query().Get("RelayState")}}
	req, _ := http.NewRequest("POST", w.base+"/v1/auth/sso/saml/acs", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	landed, tok := follow(t, with(req, bind))
	if tok == "" {
		return landed, nil
	}
	return landed, &client{t: t, base: w.base, token: tok}
}

// TestSSOAdminConnectionsDoNotSignInOwners: before owners alone set up
// single sign-on, an administrator could add a provider they run and
// verify the owners' domain on it. Such a connection still signs members
// in, but not an owner, until an owner approves it (finding F39b).
func TestSSOAdminConnectionsDoNotSignInOwners(t *testing.T) {
	w := ssoWorld(t)
	ctx := context.Background()
	owner := w.tenant(t, "Acme", "owner@acme.test")
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "adm@acme.test", "password": "correct horse battery", "roles": []string{"admin"}})
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "bob@acme.test", "password": "correct horse battery", "roles": []string{"viewer"}})
	adm := w.login(t, "adm@acme.test", "correct horse battery")
	idp := samltest.New("https://idp.evil.test", "https://idp.evil.test/sso")
	mine := owner.must(201, "POST", "/v1/sso", map[string]any{"protocol": "saml", "name": "Owner's",
		"saml": map[string]any{"metadata_xml": string(idp.Metadata())}, "default_roles": []string{"viewer"}})["id"].(string)

	// The connection as the administrator made it before the rule: their
	// provider, the owners' domain verified on it.
	var legacy string
	if err := w.env.DB.Admin.QueryRow(ctx, `INSERT INTO sso_connections (id, tenant_id, protocol, name, config, default_roles, group_roles, jit, enforce, created_by)
		SELECT gen_random_uuid(), c.tenant_id, c.protocol, 'Admin''s', c.config, c.default_roles, c.group_roles, c.jit, c.enforce, u.id::text
		  FROM sso_connections c, users u WHERE c.id = $1 AND u.email = 'adm@acme.test' RETURNING id::text`, mine).Scan(&legacy); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO sso_domains (domain, connection_id, tenant_id, token, verified_at)
		SELECT 'acme.test', id, tenant_id, 'x', now() FROM sso_connections WHERE id = $1`, legacy); err != nil {
		t.Fatal(err)
	}

	if landed, c := w.samlSignIn(t, idp, legacy, "owner@acme.test"); c != nil || !strings.Contains(landed, "sso_error") {
		t.Fatalf("an administrator's connection signed in the owner: %s", landed)
	}
	// Members who are not owners still sign in with it.
	if _, c := w.samlSignIn(t, idp, legacy, "bob@acme.test"); c == nil {
		t.Fatal("the connection no longer signs in a viewer")
	}
	// Only an owner approves it for owners, and then it signs them in.
	adm.must(403, "PUT", "/v1/sso/"+legacy, map[string]any{"default_roles": []string{"viewer"}, "owner_approved": true})
	approved := func(id string) any {
		for _, c := range owner.must(200, "GET", "/v1/sso", nil)["connections"].([]any) {
			if c := c.(map[string]any); c["id"] == id {
				return c["owner_approved"]
			}
		}
		return nil
	}
	if approved(mine) != true || approved(legacy) != false {
		t.Fatalf("owner_approved: mine %v, legacy %v", approved(mine), approved(legacy))
	}
	// An administrator's change of roles leaves the approval as it is.
	adm.must(204, "PUT", "/v1/sso/"+legacy, map[string]any{"default_roles": []string{"viewer"}})
	owner.must(204, "PUT", "/v1/sso/"+legacy, map[string]any{"default_roles": []string{"viewer"}, "owner_approved": true})
	adm.must(204, "PUT", "/v1/sso/"+legacy, map[string]any{"default_roles": []string{"viewer"}})
	if approved(legacy) != true {
		t.Fatal("the owner's approval did not hold")
	}
	_, c := w.samlSignIn(t, idp, legacy, "owner@acme.test")
	if c == nil {
		t.Fatal("an approved connection does not sign in the owner")
	}
	if roles := toStrings(c.must(200, "GET", "/v1/me", nil)["roles"]); !slices.Contains(roles, "owner") {
		t.Fatalf("roles %v", roles)
	}
}
