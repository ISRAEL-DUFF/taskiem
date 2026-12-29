package api_test

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/webauthn/webauthntest"
)

var recoveryLinkRe = regexp.MustCompile(`/account-recovery#token=([\w-]+)`)

// recoveryWorld is a person with a wallet, a PIN and an email, who lost
// their phone, and the staff.
type recoveryWorld struct {
	*stuckWorld
	mail           *fakeMail
	sup, mod, boss *opsClient
	sk, mk, bk     *webauthntest.Authenticator
	me, old        string
}

func newRecoveryWorld(t *testing.T) *recoveryWorld {
	t.Helper()
	w := &recoveryWorld{stuckWorld: newStuckWorld(t), mail: &fakeMail{}, old: "+2348031119401"}
	w.srv.RequireAdminPasskeys = false
	w.srv.Ops = &api.OpsSettings{}
	w.srv.PublicURL = "https://app.taskiem.test"
	w.srv.LoginBurst = 100
	w.srv.Alerts = &alerts.Alerter{Pool: w.env.Store.Pool, Secrets: w.env.Vault, Mailer: w.mail, From: "alerts@taskiem.test"}
	w.me = w.toluID.String()
	w.exec(t, `UPDATE users SET email = 'tolu@mail.test', email_verified_at = now(), password_hash = 'x' WHERE id = $1`, w.me)
	w.sup, w.sk = enrolOperator(t, w.world, "sup@taskiem.test", ops.Support)
	w.mod, w.mk = enrolOperator(t, w.world, "mod@taskiem.test", ops.Moderator)
	w.boss, w.bk = enrolOperator(t, w.world, "boss@taskiem.test", ops.Owner)
	return w
}

func (w *recoveryWorld) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := w.env.DB.Admin.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func (w *recoveryWorld) lock(t *testing.T, person string) {
	t.Helper()
	w.sup.must(201, "POST", "/v1/ops/accounts/"+person+"/lock", map[string]any{"reason": "Lost phone", "step_up": w.sup.stepUp(w.sk, "ops.person.lock", person)})
}

// start asks for a recovery and approves it, and gives the token of the
// link to the new number.
func (w *recoveryWorld) start(t *testing.T, number string, more map[string]any) string {
	t.Helper()
	detail := map[string]any{"number": number, "keep_email": true, "proofs": []string{"id", "history"}}
	for k, v := range more {
		detail[k] = v
	}
	q := w.sup.askTo(w.sk, 201, "person.recover", w.me, "Saw their NIN slip", detail)
	w.mod.decide(w.mk, 403, q, "approve", "")
	w.boss.decide(w.bk, 200, q, "approve", "")
	w.srv.WaitBackground()
	return w.link(t, w.sms.last(number))
}

func (w *recoveryWorld) link(t *testing.T, text string) string {
	t.Helper()
	m := recoveryLinkRe.FindStringSubmatch(text)
	if m == nil {
		t.Fatalf("no link in %q", text)
	}
	return m[1]
}

func (w *recoveryWorld) press(t *testing.T, want int, what, token string) map[string]any {
	t.Helper()
	return (&client{t: t, base: w.base}).must(want, "POST", "/v1/auth/recovery/"+what, map[string]any{"token": token})
}

func (w *recoveryWorld) sweep(t *testing.T) {
	t.Helper()
	if err := w.srv.RecoverySweep(context.Background()); err != nil {
		t.Fatal(err)
	}
	w.srv.WaitBackground()
}

func (w *recoveryWorld) later(t *testing.T, hours int) {
	t.Helper()
	w.exec(t, `UPDATE account_recoveries SET ends_at = ends_at - make_interval(hours => $1), pays_from = pays_from - make_interval(hours => $1), started_at = started_at - make_interval(hours => $1)`, hours)
}

func (w *recoveryWorld) standing(t *testing.T) map[string]any {
	t.Helper()
	p := w.sup.must(200, "POST", "/v1/ops/accounts/"+w.me, map[string]any{"why": "Lost phone"})["person"].(map[string]any)
	return p["recoveries"].([]any)[0].(map[string]any)
}

// A person who lost their phone gets back in: with two proofs, two of the
// staff, their contacts told, 72 hours, and their new number's yes.
func TestRecoverAnAccount(t *testing.T) {
	w := newRecoveryWorld(t)
	const number = "+2348035550101"
	ask := func(want int, detail map[string]any) {
		t.Helper()
		w.sup.askTo(w.sk, want, "person.recover", w.me, "r", detail)
	}
	// Something in every place that could sign in to it, pay from it, or
	// hear from it.
	for _, sql := range []string{
		`INSERT INTO webauthn_credentials (id, user_id, public_key, alg) VALUES ('\x01', $1, '\x02', -7)`,
		`INSERT INTO member_mfa (tenant_id, user_id) SELECT id, $1 FROM tenants WHERE kind <> 'personal' LIMIT 1`,
		`INSERT INTO telegram_bindings (user_id, telegram_id) VALUES ($1, 990) ON CONFLICT DO NOTHING`,
		`INSERT INTO whatsapp_bindings (user_id, number) VALUES ($1, '+2348031119401') ON CONFLICT DO NOTHING`,
		`INSERT INTO slack_bindings (tenant_id, user_id, team_id, slack_user_id, verified_at) SELECT id, $1, 'T1', 'U1', now() FROM tenants WHERE kind <> 'personal' LIMIT 1`,
		`INSERT INTO push_subscriptions (id, tenant_id, user_id, endpoint, endpoint_hash, p256dh, auth, label) SELECT gen_random_uuid(), id, $1, 'https://push.test/1', '\x01', 'a', 'b', 'Phone' FROM tenants WHERE kind <> 'personal' LIMIT 1`,
		`INSERT INTO user_devices (user_id, device_hash) VALUES ($1, sha256('old'))`,
		`INSERT INTO pay_keys (id, user_id, device_id, device_name, platform, public_key) VALUES (gen_random_uuid(), $1, gen_random_uuid(), 'Phone', 'android', decode(repeat('01', 80), 'hex'))`,
		`INSERT INTO invitation_links (selector, secret_hash, tenant_id, user_id, expires_at) SELECT decode(repeat('0a', 16), 'hex'), sha256('x'), id, $1, now() + interval '7 days' FROM tenants WHERE kind <> 'personal' LIMIT 1`,
		`INSERT INTO password_resets (selector, secret_hash, user_id, expires_at) VALUES (decode(repeat('0b', 16), 'hex'), sha256('x'), $1, now() + interval '7 days')`,
	} {
		w.exec(t, sql, w.me)
	}
	gone := []string{"webauthn_credentials", "member_mfa", "whatsapp_pins", "pay_keys", "whatsapp_bindings", "telegram_bindings", "slack_bindings", "user_devices", "push_subscriptions", "invitation_links", "password_resets"}
	for _, table := range gone {
		if w.one(t, `SELECT count(*) FROM `+table+` WHERE user_id = $1`, w.me) == 0 { //nolint:gosec // names of ours
			t.Fatalf("nothing in %s to lose", table)
		}
	}
	good := map[string]any{"number": number, "keep_email": true, "proofs": []string{"id", "history"}}
	ask(409, good) // not locked yet
	w.lock(t, w.me)
	ask(400, map[string]any{"number": "12", "keep_email": true, "proofs": []string{"id", "history"}})
	ask(400, map[string]any{"number": number, "keep_email": true, "proofs": []string{"id", "id"}})
	ask(400, map[string]any{"number": number, "keep_email": true, "proofs": []string{"id", "a feeling"}})
	yes := w.start(t, number, nil)
	ask(409, good)

	// Every contact is told, with the way to stop it; nobody is told more
	// of the new number than its end.
	mails := sentTo(t, w.world, w.mail, 0, "tolu@mail.test")
	told := mails[len(mails)-1]
	if !strings.Contains(told, "lost their phone") || strings.Contains(told, number) {
		t.Errorf("their email: %q", told)
	}
	stop := w.link(t, told)
	if old := w.sms.last(w.old); w.link(t, old) != stop {
		t.Errorf("the old number: %q", old)
	}
	if out := w.press(t, 200, "look", stop); out["confirms"] != false || out["state"] != "waiting" {
		t.Errorf("their link: %v", out)
	}
	if out := w.press(t, 200, "look", yes); out["confirms"] != true || out["confirmed"] != false {
		t.Errorf("the new number's link: %v", out)
	}
	w.press(t, 404, "look", "nonsense")
	w.press(t, 404, "confirm", stop) // the old phone cannot say yes for the new

	// Its day comes, and the new number has not said yes: nothing happens.
	w.later(t, 49)
	w.sweep(t)
	if again := w.sms.last(w.old); !strings.Contains(again, "another number") || w.link(t, again) == stop {
		t.Errorf("they are not told again the day before: %q", again)
	}
	w.press(t, 200, "look", stop) // the first link still works
	w.later(t, 24)
	w.sweep(t)
	if w.standing(t)["done_at"] != nil {
		t.Fatal("it finished without the new number's yes")
	}
	// Texted again: the link before stops working.
	w.sup.must(200, "POST", "/v1/ops/accounts/"+w.me+"/recovery/resend", map[string]any{"reason": "It did not come", "step_up": w.sup.stepUp(w.sk, "ops.person.recovery_resend", w.me)})
	w.srv.WaitBackground()
	w.press(t, 404, "confirm", yes)
	yes = w.link(t, w.sms.last(number))
	w.press(t, 200, "confirm", yes)
	// Meanwhile it is not simply unlocked.
	q := w.sup.askTo(w.sk, 201, "person.unlock", w.me, "found it", nil)
	w.boss.decide(w.bk, 409, q, "approve", "")

	w.sweep(t)
	if r := w.standing(t); r["done_at"] == nil || r["paid_at"] != nil {
		t.Fatalf("it is not finished: %v", r)
	}
	// Nothing that signed in or paid before is left.
	for _, table := range gone {
		if n := w.one(t, `SELECT count(*) FROM `+table+` WHERE user_id = $1`, w.me); n != 0 { //nolint:gosec // names of ours
			t.Errorf("%d left in %s", n, table)
		}
	}
	w.tolu.must(401, "GET", "/v1/me", nil)
	if w.one(t, `SELECT count(*) FROM users WHERE id = $1 AND password_hash IS NULL AND email = 'tolu@mail.test'`, w.me) != 1 {
		t.Error("the password stands, or the email they kept is gone")
	}
	// The new number opens it, and the old one a new account.
	in := codeTo(t, w.world, w.sms, number, newPhone)
	if in["user_id"] != w.me {
		t.Fatalf("the new number opens: %v", in)
	}
	if out := codeTo(t, w.world, w.sms, w.old, oldPhone); out["status"] != "new" {
		t.Errorf("the old number opens: %v", out)
	}
	// Payments out wait 72 hours more.
	holds := func() int {
		t.Helper()
		return w.one(t, `SELECT count(*) FROM payout_holds WHERE tenant_id = $1 AND lifted_at IS NULL`, w.space)
	}
	w.sweep(t)
	if holds() != 1 {
		t.Fatal("their wallet is not on hold after it")
	}
	w.later(t, 73)
	w.sweep(t)
	if holds() != 0 || w.standing(t)["paid_at"] == nil {
		t.Error("their wallet is on hold for good")
	}
	w.sweep(t)
	if n := w.one(t, `SELECT count(*) FROM audit_log WHERE target = $1 AND action IN ('account.recovery', 'account.recovery_confirmed', 'account.recovery_done', 'account.recovery_pays')`, w.me); n != 4 {
		t.Errorf("%d entries in the platform audit", n)
	}
}

// An attempt to steal an account is stopped by its owner, from any contact.
func TestARecoveryIsStopped(t *testing.T) {
	w := newRecoveryWorld(t)
	const number = "+2348035550102"
	w.lock(t, w.me)
	yes := w.start(t, number, nil)
	w.press(t, 200, "confirm", yes)
	mails := sentTo(t, w.world, w.mail, 0, "tolu@mail.test")
	stop := w.link(t, mails[len(mails)-1])
	before := len(sentTo(t, w.world, w.mail, 0, "boss@taskiem.test"))
	w.press(t, 200, "stop", stop)
	w.press(t, 404, "stop", stop)
	w.press(t, 404, "confirm", yes)
	w.srv.WaitBackground()
	if len(sentTo(t, w.world, w.mail, 0, "boss@taskiem.test")) <= before {
		t.Error("the Owner is not told that it was stopped")
	}
	w.later(t, 80)
	w.sweep(t)
	if r := w.standing(t); r["done_at"] != nil || r["stopped_by"] != "a contact" {
		t.Fatalf("a stopped one went on: %v", r)
	}
	if out := codeTo(t, w.world, w.sms, number, newPhone); out["status"] != "new" {
		t.Errorf("the thief's number opens: %v", out)
	}

	// The next may go by the email alone, where a thief has the phone.
	yes = w.start(t, number, map[string]any{"email_only": true})
	if old := w.sms.last(w.old); recoveryLinkRe.MatchString(old) || !strings.Contains(old, "another number") {
		t.Errorf("the stolen phone can stop it: %q", old)
	}
	mails = sentTo(t, w.world, w.mail, 0, "tolu@mail.test")
	w.link(t, mails[len(mails)-1])
	// One of the staff stops it alone, and it stays locked.
	w.mod.must(200, "POST", "/v1/ops/accounts/"+w.me+"/recovery/stop", map[string]any{"reason": "Second thoughts", "step_up": w.mod.stepUp(w.mk, "ops.person.recovery_stop", w.me)})
	w.press(t, 404, "confirm", yes)
	if w.one(t, `SELECT count(*) FROM account_locks WHERE user_id = $1 AND ended_at IS NULL`, w.me) != 1 {
		t.Error("stopping it unlocked the account")
	}

	// A number that never answers ends it.
	w.start(t, number, map[string]any{"keep_email": false})
	w.later(t, 24*20)
	w.sweep(t)
	if r := w.standing(t); r["stopped_by"] != "lapsed" {
		t.Errorf("it waits for good: %v", r)
	}
}

// The first of them cannot be by the email alone, and a number on another
// account is released there first: that account waits for its owner.
func TestRecoverToANumberOfAnotherAccount(t *testing.T) {
	w := newRecoveryWorld(t)
	const number = "+2348035550103"
	_, made := phoneIn(t, w.world, w.sms, number, appDevice(newPhone))
	other := made["user_id"].(string)
	w.exec(t, `UPDATE sessions SET revoked_at = now() WHERE user_id = $1`, other)
	w.lock(t, w.me)
	detail := map[string]any{"number": number, "keep_email": false, "proofs": []string{"id", "bank"}}
	q := w.sup.askTo(w.sk, 201, "person.recover", w.me, "r", detail)
	if out := w.boss.decide(w.bk, 409, q, "approve", ""); !strings.Contains(out["error"].(string), "another account") {
		t.Errorf("why not: %v", out)
	}
	w.boss.decide(w.bk, 200, q, "refuse", "release it first")
	detail["email_only"] = true
	detail["number"] = "+2348035550104"
	q = w.sup.askTo(w.sk, 201, "person.recover", w.me, "r", detail)
	w.boss.decide(w.bk, 409, q, "approve", "")
	w.boss.decide(w.bk, 200, q, "refuse", "no")

	q = w.sup.askTo(w.sk, 201, "number.release", other, "They showed the SIM's paper", nil)
	w.mod.decide(w.mk, 403, q, "approve", "")
	w.boss.decide(w.bk, 200, q, "approve", "")
	if w.one(t, `SELECT count(*) FROM accounts_set_aside WHERE user_id = $1`, other) != 1 || w.one(t, `SELECT count(*) FROM user_phones WHERE number = $1`, number) != 0 {
		t.Fatal("the number is not released")
	}
	w.sup.askTo(w.sk, 409, "number.release", other, "again", nil)

	yes := w.start(t, number, map[string]any{"keep_email": false})
	w.press(t, 200, "confirm", yes)
	// Someone signs up with it before its day: said once, and it waits.
	_, made = phoneIn(t, w.world, w.sms, number, appDevice(uuid.NewString()))
	w.later(t, 73)
	w.sweep(t)
	w.sweep(t)
	if r := w.standing(t); r["done_at"] != nil || r["problem"] == nil {
		t.Fatalf("it took a number of another account: %v", r)
	}
	q = w.sup.askTo(w.sk, 201, "number.release", made["user_id"].(string), "It is theirs too", nil)
	w.boss.decide(w.bk, 200, q, "approve", "")
	w.sweep(t)
	if w.standing(t)["done_at"] == nil {
		t.Fatal("it does not go on once the number is free")
	}
	if w.one(t, `SELECT count(*) FROM users WHERE id = $1 AND email LIKE '%.taskiem.invalid'`, w.me) != 1 {
		t.Error("the email they lost is still there")
	}
	// The log is for good, so it never has the number; and a deleted account
	// leaves none with staff.
	if n := w.one(t, `SELECT count(*) FROM audit_log WHERE detail::text LIKE '%8035550103%'`); n != 0 {
		t.Errorf("%d entries of the audit chain have the whole number", n)
	}
	w.exec(t, `UPDATE users SET status = 'disabled', deleted_at = now() WHERE id = $1`, w.me)
	if w.one(t, `SELECT count(*) FROM account_recoveries WHERE user_id = $1`, w.me) != 0 || w.one(t, `SELECT count(*) FROM operator_requests WHERE detail::text LIKE '%8035550103%'`) != 0 {
		t.Error("a deleted account's number is still with staff")
	}
}

// A number given to someone new: whoever a code to it let in is out, with
// their phone and what they were sent, and the account waits for its owner.
// The owner's own ways in stay.
func TestReleaseANumberSignsOutItsNewHolder(t *testing.T) {
	w := newRecoveryWorld(t)
	release := func(person string, want int) {
		t.Helper()
		q := w.sup.askTo(w.sk, 201, "number.release", person, "They changed SIM", nil)
		w.boss.decide(w.bk, want, q, "approve", "")
	}
	devices := func(id string) {
		t.Helper()
		w.exec(t, `INSERT INTO push_subscriptions (id, tenant_id, user_id, endpoint, endpoint_hash, p256dh, auth, label, kinds, device_id) SELECT gen_random_uuid(), NULL, s.user_id, 'https://push.test/' || s.device_id, sha256(s.device_id::text::bytea), 'a', 'b', 'Phone', '{you}', s.device_id FROM sessions s WHERE s.user_id = $1 AND s.device_id IS NOT NULL AND s.revoked_at IS NULL`, id)
	}
	const number, second = "+2348035550110", "+2348035550111"
	stranger, made := phoneIn(t, w.world, w.sms, number, appDevice(uuid.NewString()))
	id := made["user_id"].(string)
	devices(id)
	w.exec(t, `INSERT INTO chat_signin_links (token_hash, user_id, channel, expires_at) VALUES (sha256('x'), $1, 'telegram', now() + interval '1 hour')`, id)
	stranger.must(200, "GET", "/v1/me", nil)
	release(id, 200)
	stranger.must(401, "GET", "/v1/me", nil)
	if w.one(t, `SELECT count(*) FROM accounts_set_aside WHERE user_id = $1`, id) != 1 {
		t.Error("the account does not wait for its owner")
	}
	for _, table := range []string{"user_devices", "push_subscriptions", "chat_signin_links"} {
		if n := w.one(t, `SELECT count(*) FROM `+table+` WHERE user_id = $1`, id); n != 0 { //nolint:gosec // names of ours
			t.Errorf("%d left in %s", n, table)
		}
	}

	// The owner has a passkey session, and a phone they proved: both stay,
	// and the stranger's goes. Then the account is not set aside.
	stranger, made = phoneIn(t, w.world, w.sms, second, appDevice(uuid.NewString()))
	id = made["user_id"].(string)
	proved := codeTo(t, w.world, w.sms, second, uuid.NewString())
	mine := &client{t: t, base: w.base, token: proved["token"].(string)}
	devices(id)
	w.exec(t, `UPDATE user_devices SET proved_at = now(), proved_by = 'email' WHERE user_id = $1 AND device_hash = (SELECT sha256(convert_to('app:' || s.device_id, 'UTF8')) FROM sessions s WHERE s.user_id = $1 ORDER BY s.created_at DESC LIMIT 1)`, id)
	w.exec(t, `INSERT INTO sessions (token_hash, user_id, expires_at, auth_method) VALUES (sha256('passkey'), $1, now() + interval '1 hour', 'passkey')`, id)
	// And two browsers signed in by a code on different days, one proved.
	w.exec(t, `INSERT INTO sessions (token_hash, user_id, created_at, expires_at, auth_method) VALUES (sha256('web1'), $1, now() - interval '2 hours', now() + interval '1 hour', 'phone'), (sha256('web2'), $1, now() - interval '1 hour', now() + interval '1 hour', 'chat')`, id)
	w.exec(t, `INSERT INTO user_devices (user_id, device_hash, last_signin_at, proved_at, proved_by) VALUES ($1, sha256('b1'), now() - interval '2 hours', now(), 'passkey'), ($1, sha256('b2'), now() - interval '1 hour', NULL, NULL)`, id)
	release(id, 200)
	stranger.must(401, "GET", "/v1/me", nil)
	mine.must(200, "GET", "/v1/me", nil)
	if n := w.one(t, `SELECT count(*) FROM sessions WHERE user_id = $1 AND revoked_at IS NULL AND token_hash IN (sha256('passkey'), sha256('web1'))`, id); n != 2 {
		t.Errorf("%d of the owner's 2 sessions stay", n)
	}
	if w.one(t, `SELECT count(*) FROM sessions WHERE token_hash = sha256('web2') AND revoked_at IS NULL`) != 0 {
		t.Error("a browser let in by a chat link stays in")
	}
	if w.one(t, `SELECT count(*) FROM accounts_set_aside WHERE user_id = $1`, id) != 0 || w.one(t, `SELECT count(*) FROM push_subscriptions WHERE user_id = $1`, id) != 1 || w.one(t, `SELECT count(*) FROM user_devices WHERE user_id = $1`, id) != 2 {
		t.Error("the owner's account is set aside, or their phone is forgotten")
	}

	// In a business with no other way in, even signed in by a code: recovered
	// instead, and nothing changes.
	const third = "+2348035550112"
	boss, made := phoneIn(t, w.world, w.sms, third, appDevice(uuid.NewString()))
	id = made["user_id"].(string)
	w.exec(t, `INSERT INTO memberships (tenant_id, user_id, role) SELECT id, $1, 'owner' FROM tenants WHERE kind <> 'personal' LIMIT 1`, id)
	release(id, 409)
	boss.must(200, "GET", "/v1/me", nil)
	if w.one(t, `SELECT count(*) FROM user_phones WHERE user_id = $1`, id) != 1 {
		t.Error("the number went though it was refused")
	}
}

// An owner of a business keeps it, and its payments out stop meanwhile. A
// lost chat app is disconnected by two.
func TestRecoverAnOwner(t *testing.T) {
	w := newRecoveryWorld(t)
	owner := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	shop := tenantOf(t, owner)
	w.me = userID(t, owner).String()
	key := owner.must(201, "POST", "/v1/api-keys", map[string]any{"name": "ci", "permissions": []string{"run.read"}, "expires_days": 2})
	old := owner.must(201, "POST", "/v1/api-keys", map[string]any{"name": "old", "permissions": []string{"run.read"}, "expires_days": 90})
	w.exec(t, `UPDATE api_keys SET created_at = now() - interval '60 days' WHERE name = 'old'`)
	w.exec(t, `INSERT INTO telegram_bindings (user_id, telegram_id) VALUES ($1, 991)`, w.me)
	q := w.sup.askTo(w.sk, 201, "chat.unlink", w.me+"/telegram", "Lost that phone", nil)
	w.sup.askTo(w.sk, 400, "chat.unlink", w.me+"/email", "Lost that phone", nil)
	w.boss.decide(w.bk, 200, q, "approve", "")
	if w.one(t, `SELECT count(*) FROM telegram_bindings WHERE user_id = $1`, w.me) != 0 {
		t.Error("Telegram is still connected")
	}

	w.lock(t, w.me)
	const number = "+2348035550105"
	yes := w.start(t, number, map[string]any{"businesses": []string{shop}})
	if w.one(t, `SELECT count(*) FROM payout_holds WHERE tenant_id = $1 AND lifted_at IS NULL`, shop) != 1 {
		t.Error("the business's payments out go on")
	}
	w.press(t, 200, "confirm", yes)
	w.later(t, 73)
	w.sweep(t)
	(&client{t: t, base: w.base, token: key["key"].(string)}).must(401, "GET", "/v1/runs", nil)
	(&client{t: t, base: w.base, token: old["key"].(string)}).must(200, "GET", "/v1/runs", nil)
	in := codeTo(t, w.world, w.sms, number, newPhone)
	if in["user_id"] != w.me || !strings.Contains(toJSON(in["tenants"]), shop) {
		t.Fatalf("the new number opens: %v", in)
	}
	w.later(t, 73)
	w.sweep(t)
	if w.one(t, `SELECT count(*) FROM payout_holds WHERE lifted_at IS NULL`) != 0 {
		t.Error("a hold is left")
	}
	acts := []string{}
	for _, a := range []string{"member.lock", "member.recovery", "member.recovered", "payouts.hold", "payouts.lift"} {
		if w.one(t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = $2`, shop, a) == 1 {
			acts = append(acts, a)
		}
	}
	if len(acts) != 5 {
		t.Errorf("the business's log has only %v", acts)
	}
}
