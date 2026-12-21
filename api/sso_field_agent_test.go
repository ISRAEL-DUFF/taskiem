package api_test

import (
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/oidc/oidctest"
	"github.com/israel-duff/taskiem/engine/webauthn"
)

// A session made by a business's single sign-on opens that business only.
// A field agent's work is the person's own, and reaches into businesses
// that invited them: the agent's routes and the header that names an
// agent session are refused to such a session, as the rest of the
// person's own side is. Signed in as themselves, the agent works as
// before.
func TestSSOSessionIsNoFieldAgent(t *testing.T) {
	w := ssoWorld(t)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.Ops = &api.OpsSettings{}
	mail := mailWorld(t, w)
	op, a := enrolOperator(t, w, "ops@taskiem.test")

	reg := map[string]any{"email": "tunde@agency.test", "name": "Tunde Bello", "phone": "0802 000 1111", "region": "Lagos",
		"checks": map[string]any{"id_type": "nin", "id_checked": true, "referee_name": "Mrs Ade", "referee_phone": "08030000000"}}
	reg["step_up"] = op.stepUp(a, "ops.agent.add", "tunde@agency.test")
	code := op.must(201, "POST", "/v1/ops/agents", reg)["agent"].(map[string]any)["code"].(string)
	w.srv.WaitBackground()
	var welcome string
	for _, m := range mail.all() {
		if strings.Contains(m, "Welcome, Taskiem field agent") {
			welcome = m
		}
	}
	tok := agentResetLink.FindStringSubmatch(welcome)
	if tok == nil {
		t.Fatalf("welcome: %q", welcome)
	}
	(&client{t: t, base: w.base}).must(200, "POST", "/v1/auth/password/reset", map[string]any{"token": tok[1], "password": testPassword})

	// Acme, which has nothing to do with the agency, invites him.
	acme := w.tenant(t, "Acme", "owner@acme.test")
	visit := acme.must(201, "POST", "/v1/agent-visits", map[string]any{"agent_code": code, "hours": 2})["visit"].(map[string]any)["id"].(string)

	// Signed in as himself, he works in Acme through the visit.
	own := w.login(t, "tunde@agency.test", testPassword)
	own.must(200, "GET", "/v1/agent/sessions", nil)
	if st, out := agentDo(t, own, visit, "GET", "/v1/tables", nil); st != 200 {
		t.Fatalf("the agent's own session in Acme: %d %v", st, out)
	}

	// His agency's identity provider says who he is, for the agency.
	idp := oidctest.New()
	defer idp.Close()
	agency := w.tenant(t, "Agency", "owner@agency.test")
	conn := w.oidcConnection(t, agency, idp, "agency.test")
	idp.Claims = map[string]any{"sub": "u-tunde", "email": "tunde@agency.test", "email_verified": true}
	_, sso := w.oidcSignIn(t, idp, conn)
	if sso == nil {
		t.Fatal("single sign-on did not sign in")
	}
	if me := sso.must(200, "GET", "/v1/me", nil); me["auth_method"] != "sso" || me["tenant_id"] != tenantOf(t, agency) {
		t.Fatalf("not the agency's single sign-on session: %v", toJSON(me))
	}
	refused := func(what string, st int, out map[string]any) {
		t.Helper()
		if st != 403 || out["sso_session"] != true {
			t.Errorf("%s from a single sign-on session: %d %v, want 403 sso_session", what, st, out)
		}
	}
	// The header that carries a session into the inviting business.
	st, out := agentDo(t, sso, visit, "GET", "/v1/tables", nil)
	refused("reading Acme's tables as the agent", st, out)
	st, out = agentDo(t, sso, visit, "POST", "/v1/tables", map[string]any{"name": "planted", "columns": []map[string]any{{"name": "x", "type": "text"}}})
	refused("making a table in Acme as the agent", st, out)
	// The agent's own routes.
	for _, r := range [][2]string{{"GET", "/v1/agent/me"}, {"GET", "/v1/agent/sessions"}, {"GET", "/v1/agent/sessions/" + visit}, {"POST", "/v1/agent/sessions/" + visit + "/end"}} {
		st, out = sso.do(r[0], r[1], nil)
		refused(r[0]+" "+r[1], st, out)
	}
	// The visit was not ended by the refused request, and the session
	// still works in its own business.
	if st, out := agentDo(t, own, visit, "GET", "/v1/tables", nil); st != 200 {
		t.Fatalf("the agent's own session afterwards: %d %v", st, out)
	}
	sso.must(200, "GET", "/v1/workflows", nil)
}
