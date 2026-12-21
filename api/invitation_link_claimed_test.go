package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/webauthn"
)

// An invitation link makes a passkey for whoever reads the mailbox, so it
// goes only to an account nobody is using. A person whose account began
// with their phone has no password, passkey or business, yet the account
// is theirs: a partner's invitation to their email is the ordinary one,
// which asks them to sign in and accept, and no link makes a passkey on
// their account.
func TestInvitationLinkIsNotForAPhoneBornAccount(t *testing.T) {
	ctx := context.Background()
	w, sms := phoneWorld(t)
	mail := mailWorld(t, w)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}

	const number = "+2348030000951"
	tolu, made := phoneIn(t, w, sms, number, nil)
	id := made["user_id"].(string)
	// Her email, confirmed, as adding one and following its link leave it.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET email = 'tolu@mail.test', email_verified_at = now() WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	tolu.must(200, "GET", "/v1/me", nil)
	var unclaimed bool
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT taskiem_auth_unclaimed($1)`, id).Scan(&unclaimed); err != nil || unclaimed {
		t.Fatalf("an account with a verified phone counts as unclaimed: %v %v", unclaimed, err)
	}

	p := w.partner(t, "Wagely", "owner@wagely.test")
	sub := p.sub(t, "Company 9", nil)
	before := len(mail.all())
	inv := p.key.must(201, "POST", "/v1/partner/sub-tenants/"+sub+"/invitations", map[string]any{"email": "tolu@mail.test", "name": "Renamed By Partner", "roles": []string{"viewer"}})
	// The partner is told the same as for anyone.
	if inv["status"] != "pending" || inv["user_id"] != id {
		t.Fatalf("invite: %v", inv)
	}
	emails := sentTo(t, w, mail, before, "tolu@mail.test")
	if len(emails) != 1 {
		t.Fatalf("emails: %v", emails)
	}
	if invitationLink.MatchString(emails[0]) || !strings.Contains(emails[0], "/login") {
		t.Fatalf("a person with an account was sent a link that makes a passkey:\n%s", emails[0])
	}
	var links, passkeys int
	var name string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT (SELECT count(*) FROM invitation_links WHERE user_id = $1), (SELECT count(*) FROM webauthn_credentials WHERE user_id = $1),
		(SELECT name FROM users WHERE id = $1)`, id).Scan(&links, &passkeys, &name); err != nil {
		t.Fatal(err)
	}
	if links != 0 || passkeys != 0 || name != "Tolu Ade" {
		t.Fatalf("links %d, passkeys %d, name %q", links, passkeys, name)
	}
	// She accepts as herself, signed in.
	if list := tolu.must(200, "GET", "/v1/me/invitations", nil)["invitations"].([]any); len(list) != 1 {
		t.Fatalf("her invitations: %v", list)
	}
}

// Each of a person's marks alone makes the account theirs: a link is for
// an account with none of them.
func TestUnclaimedMeansNeverUsed(t *testing.T) {
	ctx := context.Background()
	w, _ := onboardingWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	acme := tenantOf(t, owner)
	admin := w.env.DB.Admin
	marks := map[string]string{
		"a verified phone":         `INSERT INTO user_phones (user_id, number) VALUES ($1, '+2348030000' || lpad((floor(random() * 1000))::text, 3, '0'))`,
		"a session, since removed": `WITH s AS (INSERT INTO sessions (token_hash, user_id, expires_at, auth_method) VALUES (sha256($1::text::bytea), $1::uuid, now() + interval '1 hour', 'phone') RETURNING token_hash) SELECT 1 FROM s`,
		"a WhatsApp chat":          `INSERT INTO whatsapp_bindings (user_id, number) VALUES ($1, '+2348031111' || lpad((floor(random() * 1000))::text, 3, '0'))`,
		"a Telegram chat":          `INSERT INTO telegram_bindings (user_id, telegram_id) VALUES ($1, (floor(random() * 1000000) + 1)::bigint)`,
		"a PIN":                    `INSERT INTO whatsapp_pins (user_id, pin_mac) VALUES ($1, sha256('x'))`,
		"a pay key":                `INSERT INTO pay_keys (user_id, device_id, device_name, platform, public_key) VALUES ($1, gen_random_uuid(), 'Phone', 'android', decode(repeat('ab', 64), 'hex'))`,
		"an authenticator":         `INSERT INTO member_mfa (tenant_id, user_id, totp_confirmed_at) VALUES ('` + acme + `', $1, now())`,
	}
	n := 0
	for what, mark := range marks {
		n++
		var id string
		if err := admin.QueryRow(ctx, `INSERT INTO users (id, email, name) VALUES (gen_random_uuid(), $1, 'Someone') RETURNING id::text`, "someone"+string(rune('a'+n))+"@mail.test").Scan(&id); err != nil {
			t.Fatal(err)
		}
		var unclaimed bool
		if err := admin.QueryRow(ctx, `SELECT taskiem_auth_unclaimed($1)`, id).Scan(&unclaimed); err != nil || !unclaimed {
			t.Fatalf("an account with nothing should be unclaimed: %v %v", unclaimed, err)
		}
		if _, err := admin.Exec(ctx, mark, id); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		if what == "a session, since removed" {
			if _, err := admin.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, id); err != nil {
				t.Fatal(err)
			}
		}
		if err := admin.QueryRow(ctx, `SELECT taskiem_auth_unclaimed($1)`, id).Scan(&unclaimed); err != nil || unclaimed {
			t.Errorf("an account with %s counts as unclaimed (%v)", what, err)
		}
	}
}

// A link sent while the account was nobody's stops working once someone
// has signed in to it, and the accept route never renames such an account
// nor adds a passkey to it.
func TestInvitationLinkLapsesOnceTheAccountIsUsed(t *testing.T) {
	ctx := context.Background()
	w, mail := onboardingWorld(t)
	p := w.partner(t, "Wagely", "owner@wagely.test")
	sub := p.sub(t, "Company 9", nil)
	before := len(mail.all())
	inv := p.key.must(201, "POST", "/v1/partner/sub-tenants/"+sub+"/invitations", map[string]any{"email": "ada@company.test", "name": "Ada", "roles": []string{"viewer"}})
	id := inv["user_id"].(string)
	emails := sentTo(t, w, mail, before, "ada@company.test")
	if len(emails) != 1 {
		t.Fatalf("emails: %v", emails)
	}
	m := invitationLink.FindStringSubmatch(emails[0])
	if m == nil {
		t.Fatalf("someone with no account was sent no link:\n%s", emails[0])
	}
	// She signs in some other way first (her session has ended since).
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO sessions (token_hash, user_id, expires_at, auth_method) VALUES (sha256('s'), $1, now() + interval '1 hour', 'phone')`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, id); err != nil {
		t.Fatal(err)
	}
	anon := &client{t: t, base: w.base}
	anon.must(400, "POST", "/v1/auth/invitation/options", map[string]any{"token": m[1]})
	anon.must(400, "POST", "/v1/auth/invitation/accept", map[string]any{"token": m[1], "name": "Renamed By The Mailbox", "credential": map[string]any{}})
	var passkeys int
	var name string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT (SELECT count(*) FROM webauthn_credentials WHERE user_id = $1), (SELECT name FROM users WHERE id = $1)`, id).Scan(&passkeys, &name); err != nil {
		t.Fatal(err)
	}
	if passkeys != 0 || name != "Ada" {
		t.Fatalf("passkeys %d, name %q", passkeys, name)
	}
}
