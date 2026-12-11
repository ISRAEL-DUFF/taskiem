package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// In production the session cookie is host-locked (security review WEB-6):
// it is named __Host-taskiem_session, which a browser takes only from this
// host over https, and the plain name is not read at all. So a cookie
// another host under the same domain planted (taskiem_session with a
// Domain) signs nobody in, and cannot take the place of the real one.
func TestSessionCookieIsHostLocked(t *testing.T) {
	w := newWorld(t)
	w.srv.SecureCookies = true
	victim := w.tenant(t, "Acme", "owner@acme.test")
	attacker := w.tenant(t, "Evil", "owner@evil.test")
	acme := tenantOf(t, victim)

	raw, _ := json.Marshal(map[string]any{"email": "owner@acme.test", "password": testPassword})
	resp, err := http.Post(w.base+"/v1/auth/login", "application/json", bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	var session *http.Cookie
	for _, c := range resp.Cookies() {
		if strings.HasSuffix(c.Name, "taskiem_session") {
			session = c
		}
	}
	if session == nil || session.Name != "__Host-taskiem_session" || !session.Secure || !session.HttpOnly || session.Path != "/" || session.Domain != "" {
		t.Fatalf("the session cookie: %+v", session)
	}

	anon := &client{t: t, base: w.base}
	// The plain name is not a session here, whoever set it.
	if st, _ := anon.do("GET", "/v1/me", nil, "Cookie", "taskiem_session="+attacker.token); st != 401 {
		t.Fatalf("a cookie with the plain name signed in: %d", st)
	}
	// Planted beside the real one, and sent first, it changes nothing.
	me := anon.must(200, "GET", "/v1/me", nil, "Cookie", "taskiem_session="+attacker.token+"; __Host-taskiem_session="+session.Value)
	if me["tenant_id"] != acme {
		t.Fatalf("the planted cookie won: %v", me["tenant_id"])
	}
	// Signing out clears the host-locked cookie.
	req, _ := http.NewRequest("POST", w.base+"/v1/auth/logout", nil)
	req.Header.Set("Cookie", "__Host-taskiem_session="+session.Value)
	req.Header.Set("X-Taskiem-Request", "1")
	out, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = out.Body.Close()
	cleared := false
	for _, c := range out.Cookies() {
		cleared = cleared || c.Name == "__Host-taskiem_session" && c.MaxAge < 0
	}
	if out.StatusCode != 204 || !cleared {
		t.Fatalf("sign-out: %d %v", out.StatusCode, out.Cookies())
	}
}
