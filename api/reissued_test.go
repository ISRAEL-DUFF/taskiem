package api_test

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/alerts"
)

var accountBackRe = regexp.MustCompile(`/account-back#token=([A-Za-z0-9_-]+)`)

const (
	oldPhone = "0192f000-0000-7000-8000-0000000e0001"
	newPhone = "0192f000-0000-7000-8000-0000000e0002"
)

// unusedFor makes everything known of a person's use that much older.
func (w *world) unusedFor(t *testing.T, user string, days int) {
	t.Helper()
	for _, q := range []string{
		`UPDATE users SET created_at = created_at - make_interval(days => $2) WHERE id = $1`,
		`UPDATE user_phones SET verified_at = verified_at - make_interval(days => $2), last_signin_at = last_signin_at - make_interval(days => $2) WHERE user_id = $1`,
		`UPDATE user_devices SET last_signin_at = last_signin_at - make_interval(days => $2) WHERE user_id = $1`,
		`UPDATE sessions SET created_at = created_at - make_interval(days => $2), last_used_at = last_used_at - make_interval(days => $2), expires_at = expires_at - make_interval(days => $2) WHERE user_id = $1`,
	} {
		if _, err := w.env.DB.Admin.Exec(context.Background(), q, user, days); err != nil {
			t.Fatal(err)
		}
	}
}

// codeTo sends a code to number and answers it from a device.
func codeTo(t *testing.T, w *world, sms *fakeSMS, number, device string) map[string]any {
	t.Helper()
	// Not this hour's sixth code to the number.
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE phone_codes SET sends = 1 WHERE number = $1`, number); err != nil {
		t.Fatal(err)
	}
	anon := &client{t: t, base: w.base}
	anon.must(202, "POST", "/v1/auth/phone/start", map[string]any{"phone": number})
	return anon.must(200, "POST", "/v1/auth/phone/verify", map[string]any{"phone": number, "code": sms.code(t, number), "bearer": true, "device": appDevice(device)})
}

func (w *world) one(t *testing.T, q string, args ...any) int {
	t.Helper()
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Who is asked "Is this a new number for you?"
// (docs/spec/taskiem-for-everyone.md §5.4): a personal account unused for
// 180 days, on a device it was never signed in on. Not one in use, on its
// own phone, in a business, or whose phone stayed signed in and in use.
func TestReissuedNumberWhoIsAsked(t *testing.T) {
	ctx := context.Background()
	w, sms := phoneWorld(t)
	const tolu = "+2348031230901"
	_, made := phoneIn(t, w, sms, tolu, appDevice(oldPhone))
	user := made["user_id"].(string)

	w.unusedFor(t, user, 179)
	if out := codeTo(t, w, sms, tolu, newPhone); out["status"] != "signed_in" {
		t.Fatalf("179 days: %v", out)
	}
	w.unusedFor(t, user, 181)
	const third = "0192f000-0000-7000-8000-0000000e0003"
	out := codeTo(t, w, sms, tolu, third)
	if out["status"] != "ask_new" || out["ticket"] == nil {
		t.Fatalf("181 days on a new phone: %v", out)
	}
	for _, k := range []string{"token", "user_id", "ways", "tenants"} {
		if out[k] != nil {
			t.Fatalf("the question says %s of the account: %v", k, out)
		}
	}
	// The phone stayed signed in and in use, its session since purged.
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO sessions (token_hash, user_id, expires_at, auth_method, created_at, last_used_at)
		VALUES (decode(repeat('ab', 32), 'hex'), $1, now() - interval '40 days', 'phone', now() - interval '300 days', now() - interval '70 days')`, user); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.Store.Pool.Exec(ctx, `SELECT taskiem_purge_sessions(1000)`); err != nil {
		t.Fatal(err)
	}
	if n := w.one(t, `SELECT count(*) FROM sessions WHERE token_hash = decode(repeat('ab', 32), 'hex')`); n != 0 {
		t.Fatal("the old session was not purged")
	}
	if out := codeTo(t, w, sms, tolu, third); out["status"] != "signed_in" {
		t.Fatalf("used 70 days ago: %v", out)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE user_phones SET last_used_at = NULL WHERE user_id = $1`, user); err != nil {
		t.Fatal(err)
	}
	// Their own phone, long unused: not asked.
	w.unusedFor(t, user, 200)
	if out := codeTo(t, w, sms, tolu, oldPhone); out["status"] != "signed_in" {
		t.Fatalf("their own phone: %v", out)
	}
	// Someone in a business is held to a second proof instead.
	owner := w.tenant(t, "Ada Foods", "ada@foods.test")
	tenant := owner.must(200, "GET", "/v1/me", nil)["tenant_id"].(string)
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'viewer')`, tenant, user); err != nil {
		t.Fatal(err)
	}
	w.unusedFor(t, user, 200)
	if out := codeTo(t, w, sms, tolu, "0192f000-0000-7000-8000-0000000e0004"); out["status"] != "signed_in" {
		t.Fatalf("in a business: %v", out)
	}
}

// "No, it's still mine": with a second proof, a session that reaches
// nothing until it is given; without one, no session.
func TestReissuedNumberStillMine(t *testing.T) {
	ctx := context.Background()
	w, sms := phoneWorld(t)
	w.srv.SupportEmail = "help@taskiem.test"
	w.srv.PublicURL = "https://taskiem.test"
	mail := &fakeMail{}
	w.srv.Alerts = &alerts.Alerter{Mailer: mail, From: "no-reply@taskiem.test"}
	const tolu = "+2348031230902"
	_, made := phoneIn(t, w, sms, tolu, appDevice(oldPhone))
	user := made["user_id"].(string)
	w.unusedFor(t, user, 200)
	anon := &client{t: t, base: w.base}
	mine := func(ticket any) map[string]any {
		t.Helper()
		return anon.must(200, "POST", "/v1/auth/phone/mine", map[string]any{"ticket": ticket, "bearer": true, "device": appDevice(newPhone)})
	}

	// No way to prove it: nothing opens, and support is named.
	out := mine(codeTo(t, w, sms, tolu, newPhone)["ticket"])
	if out["status"] != "no_way" || out["token"] != nil || out["user_id"] != nil || out["support_email"] != "help@taskiem.test" {
		t.Fatalf("no way: %v", out)
	}
	if st, out := anon.do("POST", "/v1/auth/phone/mine", map[string]any{"ticket": "nonsense", "bearer": true, "device": appDevice(newPhone)}); st != 401 || out["ticket_expired"] != true {
		t.Fatalf("a made-up ticket: %d %v", st, out)
	}

	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET email = 'tolu@mail.test', email_verified_at = now() WHERE id = $1`, user); err != nil {
		t.Fatal(err)
	}
	ask := codeTo(t, w, sms, tolu, newPhone)
	out = mine(ask["ticket"])
	if out["status"] != "prove" || out["ways"].(map[string]any)["email"] != true || out["token"] == nil {
		t.Fatalf("a way: %v", out)
	}
	held := &client{t: t, base: w.base, token: out["token"].(string)}
	me := held.must(200, "GET", "/v1/me", nil)
	if u := me["user"].(map[string]any); u["name"] != "" || u["email"] != "" || u["phone"] != nil || me["second_proof"].(map[string]any)["required"] != true {
		t.Fatalf("a held session's me: %v", me)
	}
	for _, x := range []struct {
		method, path string
		body         map[string]any
	}{
		{"GET", "/v1/me/chats", nil}, {"GET", "/v1/me/orders", nil}, {"GET", "/v1/me/wallet", nil}, {"GET", "/v1/me/invitations", nil},
		{"GET", "/v1/workflows", nil}, {"POST", "/v1/me/switch", map[string]any{"personal": true}},
		{"POST", "/v1/me/phone/start", map[string]any{"phone": "+2348031230999"}}, {"POST", "/v1/me/delete", map[string]any{"confirm": true}},
	} {
		var body any
		if x.body != nil {
			body = x.body
		}
		if st, out := held.do(x.method, x.path, body); st != 401 || out["second_proof_required"] != true {
			t.Fatalf("held, %s %s: %d %v", x.method, x.path, st, out)
		}
	}
	// Being held is not using the account: the question stands.
	if out := codeTo(t, w, sms, tolu, newPhone); out["status"] != "ask_new" {
		t.Fatalf("asked again: %v", out)
	}
	held.must(202, "POST", "/v1/auth/second-proof/email/start", nil)
	token := ""
	for _, m := range mail.all() {
		if g := proofLinkRe.FindStringSubmatch(strings.ReplaceAll(m, "=\r\n", "")); g != nil {
			token = g[1]
		}
	}
	held.must(200, "POST", "/v1/auth/second-proof/email/verify", map[string]any{"token": token})
	me = held.must(200, "GET", "/v1/me", nil)
	if me["user"].(map[string]any)["name"] != "Tolu Ade" || me["second_proof"].(map[string]any)["device_proved"] != true || me["held"] != nil {
		t.Fatalf("proved: %v", me)
	}
	held.must(200, "GET", "/v1/me/chats", nil)
	// In use again: the old ticket sets nothing aside, and no one is asked.
	if st, _ := anon.do("POST", "/v1/auth/phone/create", map[string]any{"ticket": ask["ticket"], "name": "Kemi", "adult": true, "terms": true, "new_to_me": true, "bearer": true, "device": appDevice(newPhone)}); st == 201 {
		t.Fatal("an account just proved was set aside")
	}
	if out := codeTo(t, w, sms, tolu, "0192f000-0000-7000-8000-0000000e0005"); out["status"] != "signed_in" {
		t.Fatalf("after proving: %v", out)
	}
}

// "Yes, it's new to me": a new account on the number; the old one set
// aside, nothing of it seen, told by email, taken back with the link, or
// deleted after 90 days.
func TestReissuedNumberNewToMe(t *testing.T) {
	ctx := context.Background()
	w, sms := phoneWorld(t)
	w.srv.PublicURL = "https://taskiem.test"
	mail := &fakeMail{}
	w.srv.Alerts = &alerts.Alerter{Mailer: mail, From: "no-reply@taskiem.test"}
	const number = "+2348031230903"
	_, made := phoneIn(t, w, sms, number, appDevice(oldPhone))
	old := made["user_id"].(string)
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET email = 'tolu@mail.test', email_verified_at = now(), chat_signin = false WHERE id = $1`, old); err != nil {
		t.Fatal(err)
	}
	w.unusedFor(t, old, 200)
	anon := &client{t: t, base: w.base}

	// Asked even when the old owner closed signing in by code: the number's
	// new holder can still make an account.
	ask := codeTo(t, w, sms, number, newPhone)
	if ask["status"] != "ask_new" {
		t.Fatalf("asked: %v", ask)
	}
	create := map[string]any{"ticket": ask["ticket"], "name": "Kemi Bello", "adult": true, "terms": true, "bearer": true, "device": appDevice(newPhone)}
	// Without the answer, the number is taken, and the ticket still good.
	if st, out := anon.do("POST", "/v1/auth/phone/create", create); st != 409 {
		t.Fatalf("no answer: %d %v", st, out)
	}
	create["new_to_me"] = true
	out := anon.must(201, "POST", "/v1/auth/phone/create", create)
	if out["status"] != "created" || out["user_id"] == old {
		t.Fatalf("made: %v", out)
	}
	kemi := &client{t: t, base: w.base, token: out["token"].(string)}
	if u := kemi.must(200, "GET", "/v1/me", nil)["user"].(map[string]any); u["name"] != "Kemi Bello" || u["phone"] != number {
		t.Fatalf("the new account: %v", u)
	}
	if n := w.one(t, `SELECT count(*) FROM accounts_set_aside WHERE user_id = $1`, old); n != 1 {
		t.Fatal("the old account was not set aside")
	}
	if n := w.one(t, `SELECT count(*) FROM audit_log WHERE action = 'person.set_aside' AND target = $1`, old); n != 1 {
		t.Fatal("not recorded")
	}
	w.srv.WaitBackground()
	token := ""
	for _, m := range mail.all() {
		if g := accountBackRe.FindStringSubmatch(strings.ReplaceAll(m, "=\r\n", "")); g != nil {
			token = g[1]
		}
	}
	if token == "" {
		t.Fatalf("the owner was not written to: %v", mail.all())
	}

	// While it is locked the link does nothing, and works once it is not.
	if _, err := w.env.DB.Admin.Exec(context.Background(), `INSERT INTO account_locks (id, user_id, reason, locked_by) VALUES (gen_random_uuid(), $1, 'x', 'operator:sup@taskiem.test')`, old); err != nil {
		t.Fatal(err)
	}
	if st, out := anon.do("POST", "/v1/auth/set-aside/claim", map[string]any{"token": token, "bearer": true, "device": appDevice(oldPhone)}); st < 400 || !strings.Contains(toJSON(out), "locked") {
		t.Fatalf("taken back while locked: %d %v", st, out)
	}
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE account_locks SET ended_at = now(), ended_by = 'operator:ada@taskiem.test', ended_why = 'x' WHERE user_id = $1`, old); err != nil {
		t.Fatal(err)
	}

	// Its owner takes it back, once; the number stays its new holder's.
	back := anon.must(200, "POST", "/v1/auth/set-aside/claim", map[string]any{"token": token, "bearer": true, "device": appDevice(oldPhone)})
	if back["user_id"] != old {
		t.Fatalf("taken back: %v", back)
	}
	tolu := &client{t: t, base: w.base, token: back["token"].(string)}
	me := tolu.must(200, "GET", "/v1/me", nil)
	if me["user"].(map[string]any)["phone"] != nil || me["second_proof"].(map[string]any)["device_proved"] != true {
		t.Fatalf("the old account back: %v", me)
	}
	if st, _ := anon.do("POST", "/v1/auth/set-aside/claim", map[string]any{"token": token, "bearer": true}); st != 401 {
		t.Fatalf("the link twice: %d", st)
	}
	if n := w.one(t, `SELECT count(*) FROM accounts_set_aside`); n != 0 {
		t.Fatal("still set aside")
	}
}

// An account set aside: kept while its owner used it since, deleted after
// 90 days, kept again while its wallet may hold money.
func TestSetAsideSweep(t *testing.T) {
	ctx := context.Background()
	w, sms := phoneWorld(t)
	people := map[string]string{"used": "+2348031230911", "waiting": "+2348031230912", "due": "+2348031230913", "asked": "+2348031230914"}
	ids := map[string]string{}
	anon := &client{t: t, base: w.base}
	for k, n := range people {
		_, made := phoneIn(t, w, sms, n, appDevice(uuid.NewString()))
		ids[k] = made["user_id"].(string)
		w.unusedFor(t, ids[k], 200)
		ask := codeTo(t, w, sms, n, newPhone)
		anon.must(201, "POST", "/v1/auth/phone/create", map[string]any{"ticket": ask["ticket"], "name": "New " + k, "adult": true, "terms": true, "new_to_me": true, "bearer": true, "device": appDevice(uuid.NewString())})
	}
	age := func(who string, days int) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE accounts_set_aside SET set_aside_at = now() - make_interval(days => $2) WHERE user_id = $1`, ids[who], days); err != nil {
			t.Fatal(err)
		}
	}
	age("used", 95)
	age("waiting", 85)
	age("due", 91)
	// An authority's request about them is open: nothing goes meanwhile.
	age("asked", 91)
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO lawful_requests (id, authority, reference, legal_basis, person_id, scope_from, scope_to, received_at, recorded_by)
		VALUES (gen_random_uuid(), 'Police', 'R1', 'Order', $1, now() - interval '9 days', now(), now(), 'x')`, ids["asked"]); err != nil {
		t.Fatal(err)
	}
	// Signed in with their passkey 50 days ago.
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO sessions (token_hash, user_id, expires_at, auth_method, created_at)
		VALUES (decode(repeat('cd', 32), 'hex'), $1, now() - interval '49 days', 'passkey', now() - interval '50 days')`, ids["used"]); err != nil {
		t.Fatal(err)
	}
	if err := w.srv.SweepSetAside(ctx); err != nil {
		t.Fatal(err)
	}
	for who, want := range map[string][2]int{"used": {1, 0}, "waiting": {1, 1}, "due": {0, 0}, "asked": {1, 1}} {
		live := w.one(t, `SELECT count(*) FROM users WHERE id = $1 AND deleted_at IS NULL AND status = 'active'`, ids[who])
		aside := w.one(t, `SELECT count(*) FROM accounts_set_aside WHERE user_id = $1`, ids[who])
		if live != want[0] || (who != "due" && aside != want[1]) {
			t.Errorf("%s: live %d, set aside %d", who, live, aside)
		}
	}
	// The next pass drops the deleted one's row, and does not try it again.
	if err := w.srv.SweepSetAside(ctx); err != nil {
		t.Fatal(err)
	}
	if n := w.one(t, `SELECT count(*) FROM accounts_set_aside`); n != 2 {
		t.Fatalf("%d left set aside, want the one waiting and the one asked about", n)
	}
}

// Support made sure of a person with no way to prove it: an engineer's
// word lets them in with a code (docs/runbooks/reissued-numbers.md).
func TestKeepNumber(t *testing.T) {
	ctx := context.Background()
	w, sms := phoneWorld(t)
	const tolu = "+2348031230921"
	_, made := phoneIn(t, w, sms, tolu, appDevice(oldPhone))
	w.unusedFor(t, made["user_id"].(string), 200)
	if out := codeTo(t, w, sms, tolu, newPhone); out["status"] != "ask_new" {
		t.Fatalf("asked: %v", out)
	}
	if err := api.KeepNumber(ctx, w.env.Store.Pool, "0803 123 0999", "ticket 12", "cli:ife"); err == nil {
		t.Fatal("a number on no account")
	}
	if err := api.KeepNumber(ctx, w.env.Store.Pool, "0803 123 0921", "ticket 12", "cli:ife"); err != nil {
		t.Fatal(err)
	}
	if n := w.one(t, `SELECT count(*) FROM audit_log WHERE action = 'person.keep_number' AND actor_id = 'cli:ife' AND detail->>'note' = 'ticket 12'`); n != 1 {
		t.Fatal("not recorded")
	}
	if out := codeTo(t, w, sms, tolu, newPhone); out["status"] != "signed_in" {
		t.Fatalf("let in: %v", out)
	}
}
