package api_test

import (
	"context"
	"testing"

	"github.com/israel-duff/taskiem/engine/oidc/oidctest"
	"github.com/israel-duff/taskiem/engine/saml/samltest"
)

// A business's single sign-on, on a domain it has verified, speaks for the
// address, not for whoever holds an account under it. A stranger who
// signed up with an employee's address and a password of their own, and
// never confirmed the email, holds an account nobody has proved. When the
// employee first signs in through the provider, that account is hers
// before it is joined: the stranger's password, sessions and API keys end
// and the email counts as confirmed. The stranger's password opens
// nothing afterwards.

// strangerSignsUp makes the unproved account and returns its session.
func strangerSignsUp(t *testing.T, w *world, email string) *client {
	t.Helper()
	anon := &client{t: t, base: w.base}
	out := anon.must(201, "POST", "/v1/signup", map[string]any{"tenant": "Stranger", "email": email, "name": "Not Alice", "password": "the stranger knows this", "accept_terms": true, "bearer": true})
	var unproved, canSignIn bool
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT a.unproved, a.can_sign_in FROM users u, taskiem_auth_account_unproved(u.id) a WHERE u.email = $1`, email).Scan(&unproved, &canSignIn); err != nil || !unproved || !canSignIn {
		t.Fatalf("the stranger's account should be unproved, with a password: %v %v %v", unproved, canSignIn, err)
	}
	return &client{t: t, base: w.base, token: out["token"].(string)}
}

// strangerShutOut checks what is left of the stranger's ways in.
func strangerShutOut(t *testing.T, w *world, stranger *client, email, bank string) {
	t.Helper()
	ctx := context.Background()
	anon := &client{t: t, base: w.base}
	if st, out := anon.do("POST", "/v1/auth/login", map[string]any{"email": email, "password": "the stranger knows this", "bearer": true}); st != 401 {
		t.Fatalf("the stranger's password still signs in: %d %v", st, out)
	}
	if st, _ := stranger.do("GET", "/v1/me", nil); st != 401 {
		t.Fatalf("the stranger's session from before still works: %d", st)
	}
	var hasPassword, verified bool
	var roles, live int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT u.password_hash IS NOT NULL, u.email_verified_at IS NOT NULL,
		(SELECT count(*) FROM memberships m WHERE m.user_id = u.id AND m.tenant_id = $2),
		(SELECT count(*) FROM sessions s WHERE s.user_id = u.id AND s.revoked_at IS NULL AND s.auth_method <> 'sso')
		FROM users u WHERE u.email = $1`, email, bank).Scan(&hasPassword, &verified, &roles, &live); err != nil {
		t.Fatal(err)
	}
	if hasPassword || !verified || roles == 0 || live != 0 {
		t.Fatalf("after the provider's sign-in: password %v, email confirmed %v, roles in the bank %d, other live sessions %d", hasPassword, verified, roles, live)
	}
}

func TestSSOClaimsAnUnprovedAccountBeforeJoiningIt(t *testing.T) {
	w := ssoWorld(t)
	mailWorld(t, w)
	idp := oidctest.New()
	defer idp.Close()
	owner := w.tenant(t, "Bank", "owner@bank.test")
	conn := w.oidcConnection(t, owner, idp, "bank.test")
	bank := tenantOf(t, owner)

	stranger := strangerSignsUp(t, w, "alice@bank.test")
	stranger.must(200, "GET", "/v1/me", nil)

	idp.Claims = map[string]any{"sub": "u-alice", "email": "alice@bank.test", "email_verified": true, "name": "Alice"}
	_, alice := w.oidcSignIn(t, idp, conn)
	if alice == nil {
		t.Fatal("single sign-on did not sign in")
	}
	if me := alice.must(200, "GET", "/v1/me", nil); me["auth_method"] != "sso" || me["tenant_id"] != bank {
		t.Fatalf("her session: %v", toJSON(me))
	}
	strangerShutOut(t, w, stranger, "alice@bank.test", bank)
	// The bank's owners see what was done.
	claims := auditActions(t, owner, "auth.sso.claim")
	if len(claims) != 1 {
		t.Fatalf("audit: %v", claims)
	}
	if d := claims[0]["detail"].(map[string]any); d["password_cleared"] != true || d["sessions_ended"].(float64) < 1 {
		t.Fatalf("audit detail: %v", d)
	}
	// Signing in again clears nothing more: the account is proved now.
	if _, again := w.oidcSignIn(t, idp, conn); again == nil {
		t.Fatal("the second sign-in failed")
	}
	if n := len(auditActions(t, owner, "auth.sso.claim")); n != 1 {
		t.Fatalf("claimed %d times", n)
	}
}

// SAML reaches the same step.
func TestSAMLClaimsAnUnprovedAccountBeforeJoiningIt(t *testing.T) {
	w := ssoWorld(t)
	mailWorld(t, w)
	owner := w.tenant(t, "Bank", "owner@bank.test")
	idp := samltest.New("https://idp.bank.test", "https://idp.bank.test/sso")
	conn := owner.must(201, "POST", "/v1/sso", map[string]any{"protocol": "saml", "name": "ADFS",
		"saml": map[string]any{"metadata_xml": string(idp.Metadata())}, "default_roles": []string{"viewer"}})["id"].(string)
	dom := owner.must(201, "POST", "/v1/sso/"+conn+"/domains", map[string]any{"domain": "bank.test"})
	w.txt["_taskiem-verify.bank.test"] = []string{dom["txt_value"].(string)}
	owner.must(204, "POST", "/v1/sso/domains/bank.test/verify", nil)

	stranger := strangerSignsUp(t, w, "alice@bank.test")
	if _, alice := w.samlSignIn(t, idp, conn, "alice@bank.test"); alice == nil {
		t.Fatal("single sign-on did not sign in")
	}
	strangerShutOut(t, w, stranger, "alice@bank.test", tenantOf(t, owner))
}

// A phone the stranger put on the account is a way in too: it goes, so a
// code to it no longer signs in to her account.
func TestSSOClaimRemovesAStrangersPhone(t *testing.T) {
	ctx := context.Background()
	w := ssoWorld(t)
	mailWorld(t, w)
	idp := oidctest.New()
	defer idp.Close()
	owner := w.tenant(t, "Bank", "owner@bank.test")
	conn := w.oidcConnection(t, owner, idp, "bank.test")

	stranger := strangerSignsUp(t, w, "alice@bank.test")
	var id string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id::text FROM users WHERE email = 'alice@bank.test'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	// As adding a first phone moments after signing in leaves it.
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO user_phones (user_id, number) VALUES ($1, '+2348030000961')`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO whatsapp_pins (user_id, pin_mac) VALUES ($1, sha256('x'))`, id); err != nil {
		t.Fatal(err)
	}
	idp.Claims = map[string]any{"sub": "u-alice", "email": "alice@bank.test", "email_verified": true}
	if _, alice := w.oidcSignIn(t, idp, conn); alice == nil {
		t.Fatal("single sign-on did not sign in")
	}
	strangerShutOut(t, w, stranger, "alice@bank.test", tenantOf(t, owner))
	var phones, pins int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT (SELECT count(*) FROM user_phones WHERE user_id = $1), (SELECT count(*) FROM whatsapp_pins WHERE user_id = $1)`, id).Scan(&phones, &pins); err != nil {
		t.Fatal(err)
	}
	if phones != 0 || pins != 0 {
		t.Fatalf("the stranger's phone (%d) and PIN (%d) are still on her account", phones, pins)
	}
}

// An account whose email is proved keeps everything: the provider's word
// joins it, and its own password still signs its owner in.
func TestSSOLeavesAProvedAccountAsItIs(t *testing.T) {
	ctx := context.Background()
	w := ssoWorld(t)
	mailWorld(t, w)
	idp := oidctest.New()
	defer idp.Close()
	owner := w.tenant(t, "Bank", "owner@bank.test")
	conn := w.oidcConnection(t, owner, idp, "bank.test")

	anon := &client{t: t, base: w.base}
	anon.must(201, "POST", "/v1/signup", map[string]any{"tenant": "Alice's shop", "email": "alice@bank.test", "name": "Alice", "password": "alice chose this one", "accept_terms": true})
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET email_verified_at = now() WHERE email = 'alice@bank.test'`); err != nil {
		t.Fatal(err)
	}
	idp.Claims = map[string]any{"sub": "u-alice", "email": "alice@bank.test", "email_verified": true}
	if _, alice := w.oidcSignIn(t, idp, conn); alice == nil {
		t.Fatal("single sign-on did not sign in")
	}
	w.login(t, "alice@bank.test", "alice chose this one")
	if n := len(auditActions(t, owner, "auth.sso.claim")); n != 0 {
		t.Fatalf("a proved account was claimed: %d", n)
	}
}
