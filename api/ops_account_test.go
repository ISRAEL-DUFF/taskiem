package api_test

import (
	"context"
	"encoding/base64"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/webauthn/webauthntest"
)

func (c *opsClient) own(a *webauthntest.Authenticator, want int, path, op, target string) map[string]any {
	c.t.Helper()
	return c.must(want, "POST", "/v1/ops/account/"+path, map[string]any{"step_up": c.stepUp(a, op, target)})
}

// addKey makes a spare passkey, confirmed with one they have.
func (c *opsClient) addKey(a *webauthntest.Authenticator, name string) (*webauthntest.Authenticator, string) {
	c.t.Helper()
	out := c.own(a, 200, "passkeys/options", "ops.account.passkey.add", "self")
	spare := webauthntest.New(rpID, origin)
	spare.UserHandle, _ = base64.RawURLEncoding.DecodeString(out["publicKey"].(map[string]any)["user"].(map[string]any)["id"].(string))
	made := c.must(201, "POST", "/v1/ops/account/passkeys", map[string]any{"name": name, "credential": spare.Register(challengeFrom(c.t, out)).JSON()})
	return spare, made["id"].(string)
}

func opsMail(w *world) *fakeMail {
	mail := &fakeMail{}
	w.srv.Alerts = &alerts.Alerter{Pool: w.env.Store.Pool, Secrets: w.env.Vault, Mailer: mail, From: "alerts@taskiem.test"}
	return mail
}

// Half an hour without use locks a session, on the server: only the
// person's passkey, for this, opens it, and what is in use stays open.
func TestAnUnusedSessionLocks(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	ada, ak := enrolOperator(t, w, "ada@taskiem.test", ops.Owner)
	_, bk := enrolOperator(t, w, "bola@taskiem.test", ops.Owner)
	idle := func(for_ string) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE operator_sessions SET last_used_at = now() - $1::interval`, for_); err != nil {
			t.Fatal(err)
		}
	}
	// Used within the half hour, over and over: open.
	for range 3 {
		idle("29 minutes")
		ada.must(200, "GET", "/v1/ops/me", nil)
	}
	idle("31 minutes")
	if out := ada.must(423, "GET", "/v1/ops/me", nil); out["locked"] != true || out["email"] != "ada@taskiem.test" {
		t.Errorf("locked: %v", out)
	}
	ada.must(423, "GET", "/v1/ops/tenants", nil) // asking does not open it
	ada.must(423, "POST", "/v1/ops/step-up/options", map[string]any{"operation": "ops.account.codes", "target": "self"})
	ada.must(423, "GET", "/v1/ops/me", nil)

	unlock := func(want int, a *webauthntest.Authenticator) {
		t.Helper()
		ch := challengeFrom(t, ada.must(200, "POST", "/v1/ops/auth/unlock/options", nil))
		ada.must(want, "POST", "/v1/ops/auth/unlock", map[string]any{"step_up": map[string]any{"passkey": a.Assert(ch).JSON()}})
	}
	ada.must(403, "POST", "/v1/ops/auth/unlock", map[string]any{})
	unlock(403, bk) // another's passkey
	ada.must(423, "GET", "/v1/ops/me", nil)
	unlock(204, ak)
	ada.must(200, "GET", "/v1/ops/me", nil)

	// The page can lock it sooner, and signing out needs no unlocking.
	ada.must(204, "POST", "/v1/ops/auth/lock", nil)
	ada.must(423, "GET", "/v1/ops/me", nil)
	ada.must(204, "POST", "/v1/ops/auth/logout", nil)
	ada.must(401, "GET", "/v1/ops/me", nil)
	// Unlocking is not a way back into a session that has ended.
	ada.must(401, "POST", "/v1/ops/auth/unlock/options", nil)
}

// Someone adds a spare passkey and removes one, never the last, and signs
// out everywhere else.
func TestOnesOwnPasskeys(t *testing.T) {
	w := opsWorld(t)
	mail := opsMail(w)
	ada, ak := enrolOperator(t, w, "ada@taskiem.test", ops.Owner)
	mod, mk := enrolOperator(t, w, "mod@taskiem.test", ops.Moderator)

	ada.must(403, "POST", "/v1/ops/account/passkeys/options", map[string]any{})
	ada.must(400, "POST", "/v1/ops/account/passkeys", map[string]any{"name": "x"})
	// A passkey made for another challenge is not added.
	stray := webauthntest.New(rpID, origin)
	ch := challengeFrom(t, ada.must(200, "POST", "/v1/ops/step-up/options", map[string]any{"operation": "ops.account.codes", "target": "self"}))
	ada.must(403, "POST", "/v1/ops/account/passkeys", map[string]any{"credential": stray.Register(ch).JSON()})
	// Nor one made with another person's challenge.
	ch = challengeFrom(t, mod.own(mk, 200, "passkeys/options", "ops.account.passkey.add", "self"))
	ada.must(403, "POST", "/v1/ops/account/passkeys", map[string]any{"credential": stray.Register(ch).JSON()})

	first := ada.must(200, "GET", "/v1/ops/account", nil)["passkeys"].([]any)[0].(map[string]any)["id"].(string)
	if out := ada.own(ak, 409, "passkeys/"+first+"/remove", "ops.account.passkey.remove", first); !strings.Contains(out["error"].(string), "only passkey") {
		t.Errorf("the last one: %v", out)
	}
	spare, id := ada.addKey(ak, "Office laptop")
	elsewhere := opsSignIn(t, w, spare, 200)
	if n := len(ada.must(200, "GET", "/v1/ops/account", nil)["passkeys"].([]any)); n != 2 {
		t.Errorf("passkeys: %d", n)
	}
	// Another person's is not theirs to remove, nor named to them.
	mod.own(mk, 404, "passkeys/"+id+"/remove", "ops.account.passkey.remove", id)

	if out := ada.own(ak, 200, "sessions/end", "ops.account.sessions.end", "self"); out["ended"] != 1.0 {
		t.Errorf("ended: %v", out)
	}
	elsewhere.must(401, "GET", "/v1/ops/me", nil)
	ada.must(200, "GET", "/v1/ops/me", nil)
	mod.must(200, "GET", "/v1/ops/me", nil)

	ada.own(spare, 200, "passkeys/"+first+"/remove", "ops.account.passkey.remove", first)
	opsSignIn(t, w, ak, 401)
	opsSignIn(t, w, spare, 200)
	w.srv.WaitBackground()
	if s := strings.Join(mail.all(), "\n"); !strings.Contains(s, "a passkey was added") || !strings.Contains(s, "a passkey was removed") {
		t.Errorf("they were not told: %s", s)
	}
}

// An Owner who lost every passkey comes back with one of their codes, once.
func TestAnOwnersRecoveryCodes(t *testing.T) {
	w := opsWorld(t)
	mail := opsMail(w)
	ada, ak := enrolOperator(t, w, "ada@taskiem.test", ops.Owner)
	mod, mk := enrolOperator(t, w, "mod@taskiem.test", ops.Moderator)
	mod.own(mk, 403, "codes", "ops.account.codes", "self") // an Owner brings them back
	if !ada.needs()["no_spare"] {
		t.Error("one passkey and no codes is not on Home")
	}
	old := ada.own(ak, 201, "codes", "ops.account.codes", "self")["codes"].([]any)[0].(string)
	codes := ada.own(ak, 201, "codes", "ops.account.codes", "self")["codes"].([]any)
	if len(codes) != ops.RecoveryCodes || ada.needs()["no_spare"] {
		t.Errorf("codes %d, needs %v", len(codes), ada.needs())
	}
	code := codes[0].(string)

	anon := newOpsClient(t, w.base)
	recoverWith := func(want int, email, code string) map[string]any {
		t.Helper()
		return anon.must(want, "POST", "/v1/ops/auth/recover", map[string]any{"email": email, "code": code})
	}
	recoverWith(401, "ada@taskiem.test", old)
	recoverWith(401, "mod@taskiem.test", code)
	recoverWith(401, "ada@taskiem.test", "")
	recoverWith(401, "nobody", code)
	// However it is typed.
	tok := recoverWith(200, " Ada@Taskiem.test ", strings.ToLower(strings.ReplaceAll(code, "-", " ")))["token"].(string)
	recoverWith(401, "ada@taskiem.test", code)
	back, bk := opsEnrolWith(t, w, "ada@taskiem.test", tok)
	if out := back.must(200, "GET", "/v1/ops/account", nil); out["codes_left"] != float64(ops.RecoveryCodes-1) {
		t.Errorf("left: %v", out)
	}
	opsSignIn(t, w, bk, 200)
	w.srv.WaitBackground()
	if s := strings.Join(mail.all(), "\n"); !strings.Contains(s, "a recovery code was used") {
		t.Error("they were not told")
	}

	// They end with the role, and with a reset.
	left := func() (n int) {
		t.Helper()
		if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM operator_recovery_codes`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	enrolOperator(t, w, "bola@taskiem.test", ops.Owner)
	if err := ops.SetRoles(context.Background(), w.env.Store.Pool, "ada@taskiem.test", []ops.Role{ops.Support}, "cli:test"); err != nil {
		t.Fatal(err)
	}
	if n := left(); n != 0 {
		t.Errorf("codes after they stopped being an Owner: %d", n)
	}
	recoverWith(401, "ada@taskiem.test", codes[1].(string))
}

func (c *opsClient) needs() map[string]bool {
	c.t.Helper()
	out := map[string]bool{}
	for _, n := range c.must(200, "GET", "/v1/ops/home/needs", nil)["needs"].([]any) {
		out[n.(map[string]any)["key"].(string)] = true
	}
	return out
}

func (c *opsClient) reset(a *webauthntest.Authenticator, want int, id, reason string) map[string]any {
	c.t.Helper()
	return c.must(want, "POST", "/v1/ops/staff/"+id+"/reset", map[string]any{"reason": reason, "step_up": c.stepUp(a, "ops.staff.reset", id)})
}

// An Owner replaces a lost passkey: the old one and its sessions stop, and
// the person makes a new one from the link sent to them.
func TestAnOwnerReplacesALostPasskey(t *testing.T) {
	w := opsWorld(t)
	mail := opsMail(w)
	ada, ak := enrolOperator(t, w, "ada@taskiem.test", ops.Owner)
	bola, bk := enrolOperator(t, w, "bola@taskiem.test", ops.Owner)
	mod, mk := enrolOperator(t, w, "mod@taskiem.test", ops.Moderator)
	id := func(email string) string { return ada.staff()[email]["id"].(string) }

	mod.must(403, "POST", "/v1/ops/staff/"+id("bola@taskiem.test")+"/reset", map[string]any{"reason": "x"})
	ada.reset(ak, 422, id("mod@taskiem.test"), " ")
	ada.reset(ak, 403, id("ada@taskiem.test"), "Mine")
	ada.reset(ak, 404, uuid.NewString(), "x")
	ada.must(403, "POST", "/v1/ops/staff/"+id("mod@taskiem.test")+"/reset", map[string]any{"reason": "x", "step_up": ada.stepUp(ak, "ops.staff.off", id("mod@taskiem.test"))})

	out := ada.reset(ak, 200, id("mod@taskiem.test"), "Phone stolen on Friday")
	if out["link"] != "sent" || strings.Contains(toJSON(out), "enrol#") {
		t.Errorf("the Owner is told: %v", out)
	}
	mod.must(401, "GET", "/v1/ops/me", nil)
	opsSignIn(t, w, mk, 401)
	w.srv.WaitBackground()
	mod, _ = opsEnrolWith(t, w, "mod@taskiem.test", lastLink(t, mail))
	mod.must(200, "GET", "/v1/ops/me", nil)

	// Of two Owners, one who has lost theirs is still an Owner: the other
	// is not alone for having reset them.
	ada.own(ak, 201, "codes", "ops.account.codes", "self")
	bola.reset(bk, 200, id2(bola, "ada@taskiem.test"), "Lost it")
	if bola.must(200, "GET", "/v1/ops/me", nil)["alone"] != false {
		t.Error("resetting the other Owner left one alone")
	}
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM operator_recovery_codes`).Scan(&n); err != nil || n != 0 {
		t.Errorf("their codes still work: %d %v", n, err)
	}

	// A new Owner cannot take over from another on their first day.
	efe, ek := enrolOperator(t, w, "efe@taskiem.test", ops.Owner)
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE operators SET approves_from = now() + interval '1 hour' WHERE email = 'efe@taskiem.test'`); err != nil {
		t.Fatal(err)
	}
	efe.reset(ek, 403, id2(bola, "bola@taskiem.test"), "x")
	efe.reset(ek, 200, id2(bola, "mod@taskiem.test"), "x")

	// With no email, a link that could reach nobody is not made.
	w.srv.WaitBackground() // a message still on its way reads it
	w.srv.Alerts = nil
	bola.reset(bk, 409, id2(bola, "mod@taskiem.test"), "x")
}

func id2(c *opsClient, email string) string { return c.staff()[email]["id"].(string) }

// When Taskiem cannot send email, an Owner who is alone gets the link to
// hand over; one who is not, never.
func TestAnOwnerAloneGetsTheLink(t *testing.T) {
	w := opsWorld(t)
	ada, ak := enrolOperator(t, w, "ada@taskiem.test", ops.Owner)
	link := func(out map[string]any) string {
		t.Helper()
		u, _ := out["link_url"].(string)
		_, tok, ok := strings.Cut(u, "/ops/enrol#")
		if out["link"] != "no_mail" || !ok {
			t.Fatalf("no link: %v", out)
		}
		return tok
	}
	sup := map[string]any{"name": "Chidi", "roles": []string{"support"}}
	link(ada.must(201, "POST", "/v1/ops/requests", map[string]any{"kind": "staff.invite", "target": "chidi@taskiem.test", "reason": "x", "detail": sup,
		"step_up": ada.stepUp(ak, "ops.request.ask", "staff.invite/chidi@taskiem.test")}))
	id := id2(ada, "chidi@taskiem.test")
	chidi, ck := opsEnrolWith(t, w, "chidi@taskiem.test", link(ada.must(200, "POST", "/v1/ops/staff/"+id+"/link", map[string]any{"reason": "the first did not come", "step_up": ada.stepUp(ak, "ops.staff.link", id)})))
	chidi.must(200, "GET", "/v1/ops/me", nil)
	opsEnrolWith(t, w, "chidi@taskiem.test", link(ada.reset(ak, 200, id, "Lost")))
	opsSignIn(t, w, ck, 401)
}

// Owners keep the list of who reviews connectors.
func TestOwnersKeepTheReviewers(t *testing.T) {
	w := opsWorld(t)
	ada, ak := enrolOperator(t, w, "ada@taskiem.test", ops.Owner)
	eng, _ := enrolOperator(t, w, "eng@taskiem.test", ops.Content)
	set := func(want int, email string, on bool, op string) {
		t.Helper()
		ada.must(want, "POST", "/v1/ops/catalogue/reviewers", map[string]any{"email": email, "on": on, "reason": "Knows connectors", "step_up": ada.stepUp(ak, op, email)})
	}
	eng.must(403, "POST", "/v1/ops/catalogue/reviewers", map[string]any{"email": "eng@taskiem.test", "on": true, "reason": "x"})
	eng.must(403, "GET", "/v1/ops/catalogue/queue", nil)
	set(404, "nobody@taskiem.test", true, "ops.reviewer.add")
	set(409, "eng@taskiem.test", false, "ops.reviewer.remove")
	set(403, "eng@taskiem.test", true, "ops.reviewer.remove")
	set(200, "eng@taskiem.test", true, "ops.reviewer.add")
	set(409, "eng@taskiem.test", true, "ops.reviewer.add")
	eng.must(200, "GET", "/v1/ops/catalogue/queue", nil)
	set(200, "eng@taskiem.test", false, "ops.reviewer.remove")
	if st, _ := eng.do(http.MethodGet, "/v1/ops/catalogue/queue", nil); st != 403 {
		t.Errorf("off the list: %d", st)
	}
}
