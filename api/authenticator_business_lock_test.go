package api_test

import (
	"context"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/totp"
	"github.com/israel-duff/taskiem/engine/webauthn"
)

// An authenticator app is a second proof its person can give in the
// business where it is kept. So a session made by a code to their phone,
// on a device with no second proof, gives that app's code before it
// enters that business: it is not let in as someone with no proof to give
// is. Giving up one's own role asks a proof too, and the authenticator
// goes on counting after the person has left. Together these keep whoever
// holds the person's number from making the account theirs.

// authenticatorWorld is Acme, and Ada: an account by phone, an admin of
// Acme (or whatever role is asked), with an authenticator there.
type authenticatorWorld struct {
	*world
	sms            *fakeSMS
	owner          *client
	acme, ada      string
	inAcme         *client // her own session in Acme, from before
	secret, number string
	t              *testing.T
}

func newAuthenticatorWorld(t *testing.T, number, role string) *authenticatorWorld {
	t.Helper()
	w, sms := phoneWorld(t)
	mailWorld(t, w)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	a := &authenticatorWorld{world: w, sms: sms, number: number, t: t}
	a.owner = w.tenant(t, "Acme", "owner@acme.test")
	a.acme = tenantOf(t, a.owner)
	you, made := phoneIn(t, w, sms, number, nil)
	a.ada = made["user_id"].(string)
	if _, err := w.env.DB.Admin.Exec(context.Background(), `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, $3)`, a.acme, a.ada, role); err != nil {
		t.Fatal(err)
	}
	a.inAcme = a.into(t, you, a.acme, nil)
	a.secret = enrol(t, a.inAcme)
	return a
}

// code is a fresh code from her authenticator app.
func (a *authenticatorWorld) code() string {
	// As if the last code were from an earlier half minute.
	if _, err := a.env.DB.Admin.Exec(context.Background(), `UPDATE member_mfa SET totp_last_step = 0 WHERE user_id = $1`, a.ada); err != nil {
		a.t.Fatal(err)
	}
	c, _ := totp.Code(a.secret, totp.Step(time.Now()))
	return c
}

func (a *authenticatorWorld) into(t *testing.T, c *client, tenant string, more map[string]any) *client {
	t.Helper()
	body := map[string]any{"tenant_id": tenant}
	for k, v := range more {
		body[k] = v
	}
	return &client{t: t, base: a.base, token: c.must(200, "POST", "/v1/me/switch", body)["token"].(string)}
}

func TestCodeSessionGivesTheAuthenticatorCodeToEnterItsBusiness(t *testing.T) {
	ctx := context.Background()
	a := newAuthenticatorWorld(t, "+2348030000941", "admin")

	// Someone signs in with a code to her number: nothing else.
	someone, _ := phoneIn(t, a.world, a.sms, a.number, nil)
	st, out := someone.do("POST", "/v1/me/switch", map[string]any{"tenant_id": a.acme})
	if st != 401 || out["second_proof_required"] != true || out["totp"] != true {
		t.Fatalf("a code session entering the business of her authenticator: %d %v, want 401 asking for its code", st, out)
	}
	for _, b := range someone.must(200, "GET", "/v1/me/businesses", nil)["businesses"].([]any) {
		if b := b.(map[string]any); b["id"] == a.acme && (b["locked"] != true || b["lock"] != "second_proof_required" || b["totp"] != true) {
			t.Fatalf("the switcher: %v", b)
		}
	}
	if st, out := someone.do("POST", "/v1/me/switch", map[string]any{"tenant_id": a.acme, "totp": "000000"}); st != 403 || out["totp_wrong"] != true {
		t.Fatalf("a wrong code: %d %v", st, out)
	}
	// Still on her own side, and held there from adding a way in.
	if me := someone.must(200, "GET", "/v1/me", nil); me["personal"] != true {
		t.Fatalf("after the refusals: %v", toJSON(me))
	}

	// She gives the code: in, and it is recorded as her second proof.
	in := a.into(t, someone, a.acme, map[string]any{"totp": a.code()})
	if me := in.must(200, "GET", "/v1/me", nil); me["tenant_id"] != a.acme {
		t.Fatalf("after the code: %v", toJSON(me))
	}
	var how int
	if err := a.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'auth.switch' AND detail->>'second_proof' = 'totp'`, a.acme).Scan(&how); err != nil || how != 1 {
		t.Fatalf("the switch by her code is not recorded: %d %v", how, err)
	}
	if err := a.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'auth.switch' AND detail->>'second_proof' = 'none_possible' AND at > now() - interval '1 minute'
		AND seq > (SELECT max(seq) FROM audit_log WHERE tenant_id = $1 AND action = 'mfa.totp.enrol')`, a.acme).Scan(&how); err == nil && how != 0 {
		t.Fatalf("a code session was let in as one with no proof to give, %d times", how)
	}

	// On a phone, the code proves the phone: back on her own side, the
	// same sign-in enters again without it.
	app, _ := phoneIn(t, a.world, a.sms, a.number, appDevice("0b1f6f0e-52a8-4d53-9c0e-000000000941"))
	if st, out := app.do("POST", "/v1/me/switch", map[string]any{"tenant_id": a.acme}); st != 401 || out["totp"] != true {
		t.Fatalf("a new phone: %d %v", st, out)
	}
	appIn := a.into(t, app, a.acme, map[string]any{"totp": a.code()})
	back := &client{t: t, base: a.base, token: appIn.must(200, "POST", "/v1/me/switch", map[string]any{"tenant_id": nil})["token"].(string)}
	if me := back.must(200, "GET", "/v1/me", nil); me["second_proof"].(map[string]any)["device_proved"] != true {
		t.Fatalf("the phone is not proved by her code: %v", toJSON(me["second_proof"]))
	}
	a.into(t, back, a.acme, nil)

	// A business of hers with no authenticator opens as before to a
	// person with no other proof to give.
	other := a.tenant(t, "Other", "owner@other.test")
	if _, err := a.env.DB.Admin.Exec(ctx, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'viewer')`, tenantOf(t, other), a.ada); err != nil {
		t.Fatal(err)
	}
	fresh, _ := phoneIn(t, a.world, a.sms, a.number, nil)
	a.into(t, fresh, tenantOf(t, other), nil)
}

func TestGivingUpOnesOwnRoleAsksProof(t *testing.T) {
	ctx := context.Background()
	a := newAuthenticatorWorld(t, "+2348030000942", "admin")
	own := "/v1/members/" + a.ada + "/roles/admin"

	// Her session alone does not take her out of the business.
	if st, out := a.inAcme.do("DELETE", own, nil); st != 403 || toJSON(out["reauth"]) != `["totp"]` {
		t.Fatalf("giving up her own role with no proof: %d %v, want 403 asking for her authenticator", st, out)
	}
	if st, out := a.inAcme.do("DELETE", own, map[string]any{"totp": "000000"}); st != 403 {
		t.Fatalf("a wrong code: %d %v", st, out)
	}
	var roles int
	if err := a.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM memberships WHERE tenant_id = $1 AND user_id = $2`, a.acme, a.ada).Scan(&roles); err != nil || roles != 1 {
		t.Fatalf("her roles after the refusals: %d %v", roles, err)
	}
	// A co-owner is asked the same of the owner role.
	if _, err := a.env.DB.Admin.Exec(ctx, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'owner')`, a.acme, a.ada); err != nil {
		t.Fatal(err)
	}
	if st, out := a.inAcme.do("DELETE", "/v1/members/"+a.ada+"/roles/owner", nil); st != 403 || toJSON(out["reauth"]) != `["totp"]` {
		t.Fatalf("a co-owner giving up the owner role with no proof: %d %v", st, out)
	}
	// With her code, she does.
	if st, out := a.inAcme.do("DELETE", "/v1/members/"+a.ada+"/roles/owner", map[string]any{"totp": a.code()}); st != 204 {
		t.Fatalf("with her code: %d %v", st, out)
	}
	// Someone else's role is taken as before: no proof of the taker.
	if st, out := a.owner.do("DELETE", own, nil); st != 204 {
		t.Fatalf("an owner taking her role: %d %v", st, out)
	}

	// A person with no factor at all: a sign-in moments ago, no later.
	const number = "+2348030000943"
	c, made := phoneIn(t, a.world, a.sms, number, nil)
	ben := made["user_id"].(string)
	if _, err := a.env.DB.Admin.Exec(ctx, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'admin')`, a.acme, ben); err != nil {
		t.Fatal(err)
	}
	benIn := a.into(t, c, a.acme, nil)
	if _, err := a.env.DB.Admin.Exec(ctx, `UPDATE sessions SET created_at = now() - interval '11 minutes' WHERE user_id = $1`, ben); err != nil {
		t.Fatal(err)
	}
	if st, out := benIn.do("DELETE", "/v1/members/"+ben+"/roles/admin", nil); st != 403 || toJSON(out["reauth"]) != `["sign_in"]` {
		t.Fatalf("an old session giving up its person's role: %d %v", st, out)
	}
	c2, _ := phoneIn(t, a.world, a.sms, number, nil)
	if st, out := a.into(t, c2, a.acme, nil).do("DELETE", "/v1/members/"+ben+"/roles/admin", nil); st != 204 {
		t.Fatalf("moments after signing in: %d %v", st, out)
	}
}

// The sole owner cannot be walked out either: a second owner is invited
// only from inside, and the owner's own role is given up only with proof.
func TestSoleOwnerWithAuthenticatorIsNotWalkedOut(t *testing.T) {
	ctx := context.Background()
	w, sms := phoneWorld(t)
	mailWorld(t, w)
	const number = "+2348030000944"
	you, made := phoneIn(t, w, sms, number, nil)
	ada := made["user_id"].(string)
	started := you.must(201, "POST", "/v1/me/start", map[string]any{"kind": "workflows"})
	shop := &client{t: t, base: w.base, token: started["token"].(string)}
	mine := shop.must(200, "GET", "/v1/me", nil)["tenant_id"].(string)
	enrol(t, shop)

	// A code to her number does not enter her business.
	someone, _ := phoneIn(t, w, sms, number, nil)
	if st, out := someone.do("POST", "/v1/me/switch", map[string]any{"tenant_id": mine}); st != 401 || out["totp"] != true {
		t.Fatalf("a code session entering her own business: %d %v", st, out)
	}
	// Were a second owner there, her session alone would still not give
	// her role up.
	other := w.tenant(t, "Other", "owner@other.test")
	var second string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT user_id::text FROM memberships WHERE tenant_id = $1 AND role = 'owner'`, tenantOf(t, other)).Scan(&second); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'owner')`, mine, second); err != nil {
		t.Fatal(err)
	}
	if st, out := shop.do("DELETE", "/v1/members/"+ada+"/roles/owner", nil); st != 403 || toJSON(out["reauth"]) != `["totp"]` {
		t.Fatalf("the owner's own role with no proof: %d %v", st, out)
	}
}

// Leaving the business where the authenticator was does not make its
// person one with no factor: for 180 days a sign-in moments ago still
// adds no passkey.
func TestAuthenticatorCountsAfterLeavingItsBusiness(t *testing.T) {
	ctx := context.Background()
	a := newAuthenticatorWorld(t, "+2348030000945", "admin")

	// A workspace of her own, reached by a code to her number.
	someone, _ := phoneIn(t, a.world, a.sms, a.number, nil)
	started := someone.must(201, "POST", "/v1/me/start", map[string]any{"kind": "workflows"})
	hop := &client{t: t, base: a.base, token: started["token"].(string)}
	elsewhere := func(when string) {
		t.Helper()
		if st, out := hop.do("POST", "/v1/me/passkeys/options", nil); st != 403 || out["totp_elsewhere"] != true {
			t.Fatalf("adding a passkey %s: %d %v, want 403 naming the authenticator", when, st, out)
		}
	}
	elsewhere("while she is in Acme")
	// She leaves Acme, properly, with her code.
	if st, out := a.inAcme.do("DELETE", "/v1/members/"+a.ada+"/roles/admin", map[string]any{"totp": a.code()}); st != 204 {
		t.Fatalf("leaving with her code: %d %v", st, out)
	}
	elsewhere("after she left Acme")
	var counts bool
	if err := a.env.DB.Admin.QueryRow(ctx, `SELECT taskiem_auth_has_totp_anywhere($1)`, a.ada).Scan(&counts); err != nil || !counts {
		t.Fatalf("the authenticator stopped counting on leaving: %v %v", counts, err)
	}
	// Removed by someone else, by any route, counts the same: back in,
	// then out through the table itself.
	if _, err := a.env.DB.Admin.Exec(ctx, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'viewer')`, a.acme, a.ada); err != nil {
		t.Fatal(err)
	}
	if _, err := a.env.DB.Admin.Exec(ctx, `UPDATE member_mfa SET member_until = NULL WHERE user_id = $1`, a.ada); err != nil {
		t.Fatal(err)
	}
	if _, err := a.env.DB.Admin.Exec(ctx, `DELETE FROM memberships WHERE tenant_id = $1 AND user_id = $2`, a.acme, a.ada); err != nil {
		t.Fatal(err)
	}
	elsewhere("after she was removed from Acme")
	// 180 days on, she is a person with no factor again.
	if _, err := a.env.DB.Admin.Exec(ctx, `UPDATE member_mfa SET member_until = now() - interval '181 days' WHERE user_id = $1`, a.ada); err != nil {
		t.Fatal(err)
	}
	hop.must(200, "POST", "/v1/me/passkeys/options", nil)
}

// A code to a chat is a code too: it lands on the person's own side, not
// in the business where their authenticator is, until its code is given.
func TestChatCodeDoesNotEnterTheAuthenticatorsBusiness(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	const ada = "+2348031230946"
	signUpOnWhatsApp(t, w, ada, "Ada Foods", "Ada Obi")
	anon := &client{t: t, base: w.base}
	signIn := func() map[string]any {
		t.Helper()
		anon.must(202, "POST", "/v1/auth/chat/start", map[string]any{"phone": ada})
		w.srv.WaitBackground()
		out := anon.must(200, "POST", "/v1/auth/chat/verify", map[string]any{"phone": ada, "code": codeRe.FindString(w.graph.Last(t, ada).Text), "bearer": true})
		w.srv.WaitBackground()
		return out
	}
	// With no second proof to give she enters her business, as before.
	first := signIn()
	if first["personal"] == true || first["tenant_id"] == nil {
		t.Fatalf("with no proof to give: %v", first)
	}
	foods := first["tenant_id"].(string)
	secret := enrol(t, &client{t: t, base: w.base, token: first["token"].(string)})

	// Now the same code lands on her own side.
	second := signIn()
	if second["personal"] != true || second["second_proof_required"] != true {
		t.Fatalf("a chat code with an authenticator in the business: %v", second)
	}
	own := &client{t: t, base: w.base, token: second["token"].(string)}
	if st, out := own.do("POST", "/v1/me/switch", map[string]any{"tenant_id": foods}); st != 401 || out["totp"] != true {
		t.Fatalf("switching in with no code: %d %v", st, out)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE member_mfa SET totp_last_step = 0`); err != nil {
		t.Fatal(err)
	}
	now, _ := totp.Code(secret, totp.Step(time.Now()))
	own.must(200, "POST", "/v1/me/switch", map[string]any{"tenant_id": foods, "totp": now})
}
