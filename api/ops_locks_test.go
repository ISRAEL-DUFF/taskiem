package api_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/push"
	"github.com/israel-duff/taskiem/engine/telegram/telegramtest"
	"github.com/israel-duff/taskiem/engine/webauthn/webauthntest"
)

// Locking someone's account: one of the staff does it at once, and then
// nothing opens it, whoever knows its password or holds its phone, and no
// money leaves. Two unlock it.
func TestOpsLocksAnAccount(t *testing.T) {
	ctx := context.Background()
	w := newStuckWorld(t)
	w.srv.RequireAdminPasskeys = false
	w.srv.Ops = &api.OpsSettings{}
	w.srv.SupportEmail = "help@taskiem.test"
	mail := &fakeMail{}
	w.srv.Alerts = &alerts.Alerter{Pool: w.env.Store.Pool, Secrets: w.env.Vault, Mailer: mail, From: "alerts@taskiem.test"}
	owner := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	shop, id := tenantOf(t, owner), userID(t, owner).String()
	other := w.tenant(t, "Bola Bakes", "bola@bola.test")
	key := owner.must(201, "POST", "/v1/api-keys", map[string]any{"name": "ci", "permissions": []string{"run.read"}, "expires_days": 2})
	ci := &client{t: t, base: w.base, token: key["key"].(string)}
	ci.must(200, "GET", "/v1/runs", nil)
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET email_verified_at = now() WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}

	sup, sk := enrolOperator(t, w.world, "sup@taskiem.test", ops.Support)
	mod, mk := enrolOperator(t, w.world, "mod@taskiem.test", ops.Moderator)
	fin, fk := enrolOperator(t, w.world, "fin@taskiem.test", ops.Finance)
	boss, bk := enrolOperator(t, w.world, "boss@taskiem.test", ops.Owner)
	lock := func(c *opsClient, k *webauthntest.Authenticator, want int, person string, businesses ...string) map[string]any {
		t.Helper()
		return c.must(want, "POST", "/v1/ops/accounts/"+person+"/lock", map[string]any{"businesses": businesses, "reason": "Case 12: hidden words", "step_up": c.stepUp(k, "ops.person.lock", person)})
	}
	login := func(want int) map[string]any {
		t.Helper()
		return (&client{t: t, base: w.base}).must(want, "POST", "/v1/auth/login", map[string]any{"email": "ada@obi.test", "password": testPassword, "bearer": true})
	}
	login(200)

	lock(fin, fk, 403, id)
	lock(sup, sk, 404, uuid.NewString())
	lock(sup, sk, 409, id, tenantOf(t, other)) // not a business of theirs
	if login(200); w.one(t, `SELECT count(*) FROM account_locks`) != 0 {
		t.Fatal("a refused lock locked something")
	}
	// A page of theirs that stays open, and a browser that takes notifications.
	w.srv.PageLiveRecheck = 50 * time.Millisecond
	open, err := http.NewRequest("GET", w.base+"/v1/chat/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	open.Header.Set("Authorization", "Bearer "+owner.token)
	stream, err := (&http.Client{Timeout: 20 * time.Second}).Do(open)
	if err != nil || stream.StatusCode != 200 {
		t.Fatalf("the stream: %v %v", stream, err)
	}
	defer func() { _ = stream.Body.Close() }()
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO push_subscriptions (id, tenant_id, user_id, kind, endpoint, endpoint_hash, p256dh, auth, label)
		VALUES (gen_random_uuid(), $1, $2, 'webpush', 'https://push.example/1', sha256('1'), 'k', 'a', 'Laptop')`, shop, id); err != nil {
		t.Fatal(err)
	}
	pushes := func() int {
		t.Helper()
		var list []push.Target
		if err := db.InTenantTx(ctx, w.env.Store.Pool, []uuid.UUID{uuid.MustParse(shop)}, func(tx pgx.Tx) (err error) {
			list, err = push.TargetsTx(ctx, tx, uuid.MustParse(shop), []uuid.UUID{uuid.MustParse(id)})
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return len(list)
	}
	if pushes() != 1 {
		t.Fatal("the browser takes no notifications before")
	}
	if out := lock(sup, sk, 201, id, shop); out["signed_out"].(float64) < 3 {
		t.Errorf("signed out: %v", out)
	}
	lock(mod, mk, 409, id)

	if _, err := io.Copy(io.Discard, stream.Body); err != nil {
		t.Errorf("the open page still reads: %v", err)
	}
	if pushes() != 0 {
		t.Error("its browser still takes notifications")
	}

	// Nothing opens it.
	owner.must(401, "GET", "/v1/me", nil)
	ci.must(401, "GET", "/v1/runs", nil)
	if out := login(423); out["code"] != "account_locked" || !strings.Contains(out["error"].(string), "help@taskiem.test") || strings.Contains(toJSON(out), "hidden") {
		t.Errorf("what they are told: %v", out)
	}
	// Whoever does not know the password learns nothing.
	if st, out := (&client{t: t, base: w.base}).do("POST", "/v1/auth/login", map[string]any{"email": "ada@obi.test", "password": "wrong password!!"}); st != 401 {
		t.Errorf("a wrong password: %d %v", st, out)
	}
	w.srv.WaitBackground()
	if got := sentTo(t, w.world, mail, 0, "ada@obi.test"); len(got) == 0 || !strings.Contains(strings.Join(got, ""), "locked to keep it safe") || strings.Contains(strings.Join(got, ""), "hidden") {
		t.Errorf("they were not told, or told why: %v", got)
	}
	if w.one(t, `SELECT count(*) FROM payout_holds WHERE tenant_id = $1 AND lifted_at IS NULL AND scope = 'all'`, shop) != 1 {
		t.Error("the business's payments out are not on hold")
	}
	if w.one(t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'member.lock' AND detail::text NOT LIKE '%hidden%'`, shop) != 1 {
		t.Error("the business's log does not say it, or says why")
	}

	// Staff see it, and may not help someone in meanwhile.
	page := func() map[string]any {
		t.Helper()
		return sup.must(200, "POST", "/v1/ops/accounts/"+id, map[string]any{"why": "Case 12"})["person"].(map[string]any)
	}
	if l := page()["locks"].([]any); len(l) != 1 || l[0].(map[string]any)["locked_by"] != "operator:sup@taskiem.test" || len(l[0].(map[string]any)["businesses"].([]any)) != 1 {
		t.Errorf("the account's locks: %v", l)
	}
	if l := mod.must(200, "GET", "/v1/ops/accounts/locked", nil)["locks"].([]any); len(l) != 1 || strings.Contains(toJSON(l), "ada@obi.test") {
		t.Errorf("the locked accounts: %v", l)
	}
	sup.must(409, "POST", "/v1/ops/accounts/"+id+"/email-link", map[string]any{"kind": "password", "reason": "x", "step_up": sup.stepUp(sk, "ops.person.email_link", id)})

	// Unlocking takes an Owner, who did not ask.
	q := sup.askTo(sk, 201, "person.unlock", id, "It was them all along", nil)
	if l := page()["locks"].([]any); l[0].(map[string]any)["asked"] != true {
		t.Error("it does not say that unlocking it waits")
	}
	mod.decide(mk, 403, q, "approve", "")
	login(423)
	boss.decide(bk, 200, q, "approve", "")
	login(200)
	ci.must(200, "GET", "/v1/runs", nil)
	owner.must(401, "GET", "/v1/me", nil) // signed out for good
	if w.one(t, `SELECT count(*) FROM payout_holds WHERE lifted_at IS NULL`) != 0 {
		t.Error("a hold outlived the lock")
	}
	if l := page()["locks"].([]any); len(l) != 1 || l[0].(map[string]any)["ended_why"] != "It was them all along" {
		t.Errorf("the lock that ended: %v", l)
	}
	sup.askTo(sk, 409, "person.unlock", id, "again", nil)
	if n := w.one(t, `SELECT count(*) FROM audit_log WHERE action IN ('account.lock', 'account.unlock') AND target = $1`, id); n != 2 {
		t.Errorf("%d entries in the platform audit", n)
	}
	w.srv.WaitBackground()

	// Someone's own wallet: nothing leaves it. A hold Finance put on stays.
	me := w.toluID.String()
	fin.must(201, "POST", "/v1/ops/money/holds", map[string]any{"tenant": w.space.String(), "scope": "wallets", "reason": "r", "step_up": fin.stepUp(fk, "ops.payouts.hold", w.space.String()+"/wallets")})
	lock(mod, mk, 201, me)
	w.tolu.must(401, "GET", "/v1/me", nil)
	anon := &client{t: t, base: w.base}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE phone_codes SET sends = 1`); err != nil {
		t.Fatal(err)
	}
	const number = "+2348031119401"
	before := w.one(t, `SELECT count(*) FROM sessions WHERE user_id = $1`, me)
	anon.do("POST", "/v1/auth/phone/start", map[string]any{"phone": number})
	if st, out := anon.do("POST", "/v1/auth/phone/verify", map[string]any{"phone": number, "code": w.sms.code(t, number), "bearer": true, "device": appDevice(newPhone)}); st < 400 || out["token"] != nil {
		t.Errorf("a code signs them in: %d %v", st, out)
	}
	if w.one(t, `SELECT count(*) FROM sessions WHERE user_id = $1`, me) != before {
		t.Error("a session began")
	}
	// Removing how they pay works while it is locked, once.
	remove := func(want int) map[string]any {
		t.Helper()
		return mod.must(want, "POST", "/v1/ops/accounts/"+me+"/pay-ways/remove", map[string]any{"reason": "Someone saw it", "step_up": mod.stepUp(mk, "ops.person.pay_ways", me)})
	}
	if out := remove(200); out["pin"] != true {
		t.Errorf("removed: %v", out)
	}
	remove(409)
	q = mod.askTo(mk, 201, "person.unlock", me, "Found the phone", nil)
	boss.decide(bk, 200, q, "approve", "")
	if w.one(t, `SELECT count(*) FROM payout_holds WHERE lifted_at IS NULL AND scope = 'wallets'`) != 1 || w.one(t, `SELECT count(*) FROM payout_holds WHERE lifted_at IS NULL`) != 1 {
		t.Error("only what came with the lock goes with it")
	}
	w.srv.WaitBackground()
}

// While an account is locked, its chats answer once in a while that it is,
// and do nothing else.
func TestLockedAccountInTheChat(t *testing.T) {
	ctx := context.Background()
	w := newTGWorld(t)
	w.srv.SupportEmail = "help@taskiem.test"
	owner := w.tenant(t, "Ada Foods", "ada@ada.test")
	w.link(t, owner, 501, "ada")
	id := userID(t, owner)
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO account_locks (user_id, reason, locked_by) VALUES ($1, 'x', 'operator:a')`, id); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if got := w.say(t, 501, "menu"); !strings.Contains(got.Text, "locked to keep it safe") || !strings.Contains(got.Text, "help@taskiem.test") {
			t.Fatalf("what it says: %q", got.Text)
		}
	}
	if got := w.update(t, 501, func(n int64) []byte { return telegramtest.Message(n, 501, "", "menu") }); len(got) != 0 {
		t.Errorf("it goes on answering: %+v", got)
	}
}
