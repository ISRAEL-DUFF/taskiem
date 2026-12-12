package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/oidc/oidctest"
)

// Nothing a business controls makes, enters or resets a person's account
// (security audit AUTH-1): a member added by email gets no password the
// business chose. The account is made with none; the person chooses
// theirs from the link sent to their mailbox, which proves it is theirs.
func TestBusinessChoosesNoPasswordForAMember(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	mail := mailWorld(t, w)
	evil := w.tenant(t, "EvilCo", "eve@evil.test")
	anon := &client{t: t, base: w.base}

	// A password with the member is refused, and signs nobody in.
	body := map[string]any{"email": "victim@corp.test", "name": "Victim", "password": testPassword, "roles": []string{"viewer"}}
	if st, out := evil.send("POST", "/v1/members", body, invalidBody("a password a business chose is refused")...); st != 400 {
		t.Fatalf("a member added with a password of the business's choosing: %d %v", st, out)
	}
	if st, _ := anon.do("POST", "/v1/auth/login", map[string]any{"email": "victim@corp.test", "password": testPassword, "bearer": true}); st != 401 {
		t.Fatalf("signing in with the password the business chose: %d", st)
	}

	// Without one the member is made, with no password at all.
	before := len(mail.all())
	evil.must(201, "POST", "/v1/members", map[string]any{"email": "victim@corp.test", "name": "Victim", "roles": []string{"viewer"}})
	var none, unconfirmed bool
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT password_hash IS NULL, email_verified_at IS NULL FROM users WHERE email = 'victim@corp.test'`).Scan(&none, &unconfirmed); err != nil || !none || !unconfirmed {
		t.Fatalf("the new member's account: no password %v, unconfirmed %v (%v)", none, unconfirmed, err)
	}
	if st, _ := anon.do("POST", "/v1/auth/login", map[string]any{"email": "victim@corp.test", "password": testPassword, "bearer": true}); st != 401 {
		t.Fatalf("signing in to an account with no password: %d", st)
	}

	// They are told, with a link to choose their own; it confirms the email.
	w.srv.WaitBackground()
	sent := mail.all()[before:]
	if len(sent) != 1 || !strings.Contains(sent[0], "To: victim@corp.test") || !strings.Contains(sent[0], "EvilCo added you") {
		t.Fatalf("the member's email: %v", sent)
	}
	m := resetLink.FindStringSubmatch(sent[0])
	if m == nil {
		t.Fatalf("no link in:\n%s", sent[0])
	}
	if st, out := reset(t, w, m[1], newPassword); st != 200 {
		t.Fatalf("choosing a password from the link: %d %v", st, out)
	}
	victim := w.login(t, "victim@corp.test", newPassword)
	if me := victim.must(200, "GET", "/v1/me", nil); me["user"].(map[string]any)["email_verified"] != true {
		t.Errorf("the link confirmed the email: %v", me["user"])
	}
	// Forgot password sends a new link to an account still unclaimed.
	evil.must(201, "POST", "/v1/members", map[string]any{"email": "late@corp.test", "roles": []string{"viewer"}})
	w.srv.WaitBackground()
	if st, out := reset(t, w, w.tokenFor(t, mail, "late@corp.test"), newPassword); st != 200 {
		t.Fatalf("claiming by Forgot password: %d %v", st, out)
	}
	w.login(t, "late@corp.test", newPassword)
}

// An invitation is to an email's owner. Someone who signed up under an
// address nobody has confirmed is theirs cannot accept what another
// business sends to that address, cannot be joined to a business on the
// strength of it, and cannot move the account to a mailbox of their own
// (security audit AUTH-1).
func TestUnprovedAccountAcceptsNoInvitation(t *testing.T) {
	ctx := context.Background()
	w := ssoWorld(t)
	mailWorld(t, w)
	anon := &client{t: t, base: w.base}
	// Eve signs up with an address that is not hers, and a password that is.
	anon.must(201, "POST", "/v1/signup", map[string]any{"tenant": "EvilCo", "email": "victim@corp.test", "name": "Eve", "password": testPassword, "accept_terms": true})
	eve := w.login(t, "victim@corp.test", testPassword)

	// Another business invites the address.
	corp := w.tenant(t, "Corp", "boss@corp.test")
	corp.must(201, "POST", "/v1/members", map[string]any{"email": "victim@corp.test", "roles": []string{"admin"}})
	if st, body := eve.do("POST", "/v1/me/invitations/"+tenantOf(t, corp)+"/accept", nil); st != 403 || body["verify_email"] != true {
		t.Fatalf("an account on an unconfirmed email accepted an invitation: %d %v", st, body)
	}
	// Nor does she make the account "confirmed" on a mailbox she holds.
	if st, body := eve.do("POST", "/v1/me/email", map[string]any{"email": "eve@evil.test", "password": testPassword}); st != 403 || body["verify_email"] != true {
		t.Fatalf("an account on an unconfirmed email moved to another mailbox: %d %v", st, body)
	}
	// A business that speaks for the address's domain does not take her in
	// on the strength of it either: she is invited, like anyone.
	idp := oidctest.New()
	defer idp.Close()
	w.oidcConnection(t, corp, idp, "corp.test")
	corp.must(201, "POST", "/v1/members", map[string]any{"email": "victim@corp.test", "roles": []string{"viewer"}})
	if strings.Contains(toJSON(corp.must(200, "GET", "/v1/members", nil)), "victim@corp.test") {
		t.Fatal("an account on an unconfirmed email was joined to the business that owns its domain")
	}
	// Once the mailbox is proved, the invitation is theirs to accept.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET email_verified_at = now() WHERE email = 'victim@corp.test'`); err != nil {
		t.Fatal(err)
	}
	eve.must(200, "POST", "/v1/me/invitations/"+tenantOf(t, corp)+"/accept", nil)
}

// SCIM puts nobody inside the business whose address the business does not
// speak for (security audit GAP-8): an address off its verified domains
// that has no account gets one with no password and no way in, holding
// nothing until the person claims it and accepts.
func TestSCIMDoesNotJoinAddressesItDoesNotSpeakFor(t *testing.T) {
	ctx := context.Background()
	w := ssoWorld(t)
	bank := w.tenant(t, "Bank", "owner@bank.test")
	idp := oidctest.New()
	defer idp.Close()
	w.oidcConnection(t, bank, idp, "bank.test")
	bank.must(200, "PUT", "/v1/scim", map[string]any{"default_roles": []string{"viewer"}, "group_roles": map[string]any{}})
	key := &client{t: t, base: w.base, token: bank.must(201, "POST", "/v1/api-keys", map[string]any{"password": testPassword, "name": "idp", "permissions": []string{"scim.provision"}})["key"].(string)}
	create := func(email string) {
		key.must(201, "POST", "/scim/v2/Users", map[string]any{"schemas": []string{"urn:ietf:params:scim:schemas:core:2.0:User"},
			"userName": email, "emails": []map[string]any{{"value": email, "primary": true}}})
	}
	create("someone@gmail.test")
	var memberships, invitations int
	var none bool
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT (SELECT count(*) FROM memberships m WHERE m.user_id = u.id), (SELECT count(*) FROM member_invitations i WHERE i.user_id = u.id),
		u.password_hash IS NULL FROM users u WHERE u.email = 'someone@gmail.test'`).Scan(&memberships, &invitations, &none); err != nil {
		t.Fatal(err)
	}
	if memberships != 0 || invitations != 1 || !none {
		t.Fatalf("an address off the business's domains: %d memberships, %d invitations, no password %v", memberships, invitations, none)
	}
	// Its own domain's people join at once, as before.
	create("ada@bank.test")
	if rolesOf(t, bank, "ada@bank.test") != "viewer" {
		t.Fatalf("an address on the business's domain: roles %q", rolesOf(t, bank, "ada@bank.test"))
	}
}

// A session alone does not attach a mailbox to an account that has none
// (security audit AUTH-8): a confirmed email proves new devices and resets
// the password, so whoever took a session would keep the account. Someone
// with no passkey, authenticator or password (an account born by phone)
// must have signed in, with a code to their phone, moments ago.
func TestAddingAnEmailNeedsMoreThanASession(t *testing.T) {
	ctx := context.Background()
	w, sms := phoneWorld(t)
	mail := mailWorld(t, w)
	you, made := phoneIn(t, w, sms, "+2348030000301", nil)
	started := you.must(201, "POST", "/v1/me/start", map[string]any{"kind": "workflows"})
	mine := &client{t: t, base: w.base, token: started["token"].(string)}

	// A session someone took, long after the sign-in.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE sessions SET created_at = now() - interval '11 minutes' WHERE user_id = $1`, made["user_id"]); err != nil {
		t.Fatal(err)
	}
	if st, body := mine.do("POST", "/v1/me/email", map[string]any{"email": "eve@evil.test"}); st != 403 || toJSON(body["reauth"]) != `["sign_in"]` {
		t.Fatalf("an old session attached a mailbox: %d %v", st, body)
	}
	w.srv.WaitBackground()
	if n := len(mail.all()); n != 0 {
		t.Fatalf("%d emails sent for an old session", n)
	}
	// The person, signed in a moment ago, adds theirs.
	again, _ := phoneIn(t, w, sms, "+2348030000301", nil)
	in := again.must(200, "POST", "/v1/me/switch", map[string]any{"tenant_id": started["tenant_id"]})
	fresh := &client{t: t, base: w.base, token: in["token"].(string)}
	fresh.must(202, "POST", "/v1/me/email", map[string]any{"email": "tolu@mail.test"})
}
