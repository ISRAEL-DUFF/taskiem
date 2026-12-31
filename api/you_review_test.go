package api_test

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/alerts"
)

// Money on You after review (docs/spec/personal-money.md, As built: phase
// 1, Review fixes).

// youPushes turns on pushes for a person on You and answers what they
// were pushed, decrypted, as "title: body".
func (w *youWorld) youPushes(t *testing.T, c *client, path string) func() []string {
	t.Helper()
	w.srv.Push = pushSender(t)
	w.srv.Push.Validate = func(string) error { return nil }
	svc := newPushService(t)
	br := newPushBrowser(t)
	c.must(200, "PUT", "/v1/me/push", map[string]any{"endpoint": svc.srv.URL + path, "keys": map[string]any{"p256dh": br.p256dh, "auth": br.au}})
	return func() []string {
		t.Helper()
		pushSettle(t, w.srv)
		svc.mu.Lock()
		defer svc.mu.Unlock()
		var out []string
		for _, b := range svc.bodies[path] {
			p := br.decrypt(t, b)
			out = append(out, p.Title+": "+p.Body)
		}
		return out
	}
}

// walletReady is a person with a wallet, their own bank account (named by
// the bank in their name) and a PIN.
func (w *youWorld) walletReady(t *testing.T, number, device string) (*client, uuid.UUID, uuid.UUID) {
	t.Helper()
	c, id := w.person(t, number, device)
	c.must(201, "POST", "/v1/me/wallet", map[string]any{"email": "tolu@ade.test", "bvn": "22212345678"})
	w.f.names["0123456789"] = "TOLU ADE"
	c.must(200, "PUT", "/v1/me/payout-account", map[string]any{"bank": "", "bank_code": "058", "account_number": "0123456789", "account_name": ""})
	if _, err := w.env.DB.Admin.Exec(context.Background(), `SELECT taskiem_wa_pin_set($1, $2)`, id, pinHash("4829")); err != nil {
		t.Fatal(err)
	}
	space, _, _ := w.space(t, id)
	return c, id, space
}

// A withdrawal's key is its truth: two requests with one key and two
// amounts at once make one withdrawal, of the first's amount; asked again
// with the key it answers that withdrawal, with its own amount and bank
// account, without the limits or the PIN; another amount with the key is
// refused. A spend whose run never started holds the day's limits only
// for a while.
func TestYouWithdrawKeyIsTheTruth(t *testing.T) {
	ctx := context.Background()
	w := newYouWorld(t)
	tolu, _, space := w.walletReady(t, "+2348031112301", "dev-tolu")

	type answer struct {
		st  int
		out map[string]any
	}
	var wg sync.WaitGroup
	got := make([]answer, 2)
	for i, amount := range []int64{1_000_000, 2_000_000} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			st, out := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": amount, "pin": "4829"}, "Idempotency-Key", "same-key")
			got[i] = answer{st, out}
		}()
	}
	wg.Wait()
	var made map[string]any
	refused := 0
	for _, a := range got {
		switch {
		case a.st == 201:
			made = a.out
		case a.st == 409 && a.out["code"] == "key_reused":
			refused++
		default:
			t.Fatalf("at once: %+v", got)
		}
	}
	if made == nil || refused != 1 {
		t.Fatalf("at once: %+v", got)
	}
	var runs int
	var stored int64
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT (SELECT count(*) FROM runs WHERE tenant_id = $1), (SELECT amount_kobo FROM money_space_spends WHERE tenant_id = $1)`, space).
		Scan(&runs, &stored); err != nil {
		t.Fatal(err)
	}
	if runs != 1 || float64(stored) != made["amount_kobo"] {
		t.Fatalf("%d runs, the spend %d, answered %v", runs, stored, made)
	}
	var input string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT payload::text FROM run_events WHERE run_id = $1 AND type = 'RunStarted'`, made["run_id"]).Scan(&input); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(input, fmt.Sprintf(`"amount_naira": %d`, stored/100)) {
		t.Fatalf("the run's amount: %s, the spend's %d", input, stored)
	}
	// Asked again: the same, without the PIN and over limits set since.
	tolu.must(200, "PUT", "/v1/me/pay-limit", map[string]any{"daily_limit_kobo": 100})
	again := tolu.must(200, "POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": stored}, "Idempotency-Key", "same-key")
	if again["run_id"] != made["run_id"] || again["amount_kobo"] != made["amount_kobo"] || again["created"] != false ||
		again["to"].(map[string]any)["account_number"] != "0123456789" {
		t.Fatalf("asked again: %v", again)
	}
	// Another amount with the key, later: refused, in plain words.
	other := int64(3_000_000)
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": other, "pin": "4829"}, "Idempotency-Key", "same-key"); st != 409 || e["code"] != "key_reused" ||
		!strings.Contains(fmt.Sprint(e["error"]), "start a new withdrawal") {
		t.Fatalf("another amount with the key: %d %v", st, e)
	}
	// A key too long has a code.
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 100_000}, "Idempotency-Key", strings.Repeat("k", 81)); st != 400 || e["code"] != "key_too_long" {
		t.Fatalf("a long key: %d %v", st, e)
	}

	// A spend whose run never started: counted while it may still start,
	// not once it is stale.
	tolu.must(200, "PUT", "/v1/me/pay-limit", map[string]any{"daily_limit_kobo": nil, "pin": "4829"})
	before := tolu.must(200, "GET", "/v1/me/pay-limit", nil)["spent_today_kobo"].(float64)
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO money_space_spends (tenant_id, key, user_id, kind, amount_kobo, confirmed_with, at)
		SELECT $1, 'withdraw:stale', user_id, 'withdraw', 400000, 'pin', now() - interval '1 hour' FROM money_spaces WHERE tenant_id = $1`, space); err != nil {
		t.Fatal(err)
	}
	if after := tolu.must(200, "GET", "/v1/me/pay-limit", nil)["spent_today_kobo"].(float64); after != before {
		t.Fatalf("a stale spend counted: %v then %v", before, after)
	}
	// Asked again with its key: asked afresh (the PIN again), then made.
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 400000}, "Idempotency-Key", "stale"); st != 403 || e["code"] != "step_up" {
		t.Fatalf("a stale key: %d %v", st, e)
	}
	if out := tolu.must(201, "POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 400000, "pin": "4829"}, "Idempotency-Key", "stale"); out["run_id"] == nil {
		t.Fatalf("a stale key, made: %v", out)
	}
	if after := tolu.must(200, "GET", "/v1/me/pay-limit", nil)["spent_today_kobo"].(float64); after != before+400000 {
		t.Fatalf("made: %v then %v", before, after)
	}
}

// How a withdrawal ended is told, once: paid ("₦5,000 sent to GTBank
// ••6789", on Transactions too), failed (in plain words, the wallet's
// limit), or unknown (its payment accepted, its confirmation never came:
// counted in the day's limits and the PIN's day). A withdrawal over the
// balance is refused before the PIN; GET /v1/me/wallet/withdrawals/{run}
// follows one.
func TestYouWithdrawOutcomesAreTold(t *testing.T) {
	ctx := context.Background()
	w := newYouWorld(t)
	tolu, toluID, space := w.walletReady(t, "+2348031112311", "dev-tolu")
	pushed := w.youPushes(t, tolu, "/tolu")

	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 8_000_000}); st != 409 || e["code"] != "not_enough" ||
		!strings.Contains(fmt.Sprint(e["error"]), "fee comes on top") {
		t.Fatalf("over the balance: %d %v", st, e)
	}

	// Paid.
	paid := tolu.must(201, "POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 500_000, "pin": "4829"})
	if one := tolu.must(200, "GET", "/v1/me/wallet/withdrawals/"+paid["run_id"].(string), nil); one["amount_kobo"] != float64(500_000) {
		t.Fatalf("one withdrawal: %v", one)
	}
	w.env.Drain(t)
	if n, err := w.srv.TellWithdrawals(ctx); err != nil || n != 1 {
		t.Fatalf("told: %d %v", n, err)
	}
	if n, err := w.srv.TellWithdrawals(ctx); err != nil || n != 0 {
		t.Fatalf("told again: %d %v", n, err)
	}
	if got := pushed(); len(got) != 1 || got[0] != "Withdrawal: ₦5,000 sent to GTBank ••6789." {
		t.Fatalf("pushed: %q", got)
	}
	if one := tolu.must(200, "GET", "/v1/me/wallet/withdrawals/"+paid["run_id"].(string), nil); one["state"] != "paid" {
		t.Fatalf("followed: %v", one)
	}
	list := tolu.must(200, "GET", "/v1/me/transactions", nil)["entries"].([]any)
	var out bool
	for _, e := range list {
		if m := e.(map[string]any); m["direction"] == "out" && m["amount_kobo"] == float64(500_000) {
			// Where it went, never its key.
			out = m["paid_to"] == "GTBank ••6789" && m["paid_for"] == "Withdrawal" && m["description"] == nil
		}
	}
	if !out {
		t.Fatalf("the withdrawal on Transactions: %v", list)
	}
	day := time.Now().In(time.FixedZone("WAT", 3600)).Format("2006-01-02")
	if st, _, body := tolu.rawGet(t, "/v1/me/statement?format=pdf&from="+day+"&to="+day); st != 200 || !pdfDraws(t, []byte(body), "Withdrawal to GTBank ••6789") {
		t.Fatalf("the withdrawal on the statement: %d", st)
	}

	// Failed: the wallet's limit at iswallet; told, and not counted.
	before := tolu.must(200, "GET", "/v1/me/pay-limit", nil)["spent_today_kobo"].(float64)
	w.f.payout = "LIMIT_EXCEEDED"
	failed := tolu.must(201, "POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 300_000, "pin": "4829"})
	w.env.Drain(t)
	if n, err := w.srv.TellWithdrawals(ctx); err != nil || n != 1 {
		t.Fatalf("told the failure: %d %v", n, err)
	}
	if got := pushed(); len(got) != 2 || got[1] != "Withdrawal: ₦3,000 was not sent: your wallet's limit for today is reached. Nothing left your wallet." {
		t.Fatalf("pushed: %q", got)
	}
	if one := tolu.must(200, "GET", "/v1/me/wallet/withdrawals/"+failed["run_id"].(string), nil); one["state"] != "failed" {
		t.Fatalf("the failure followed: %v", one)
	}
	if after := tolu.must(200, "GET", "/v1/me/pay-limit", nil)["spent_today_kobo"].(float64); after != before {
		t.Fatalf("a failed withdrawal counted: %v then %v", before, after)
	}

	// Unknown: its payment accepted, the run failed after it (the bank's
	// confirmation never came): counted in the limits and the PIN's day.
	w.f.payout, w.f.pending = "", true
	unknown := tolu.must(201, "POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 200_000, "pin": "4829"})
	w.env.Drain(t)
	if one := tolu.must(200, "GET", "/v1/me/wallet/withdrawals/"+unknown["run_id"].(string), nil); one["state"] != "sending" {
		t.Fatalf("waiting for the bank: %v", one)
	}
	// The bank's word never came: the run ended failed (as its wait
	// timing out ends it).
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE runs SET status = 'failed', ended_at = now() WHERE id = $1`, unknown["run_id"]); err != nil {
		t.Fatal(err)
	}
	if n, err := w.srv.TellWithdrawals(ctx); err != nil || n != 1 {
		t.Fatalf("told the unknown: %d %v", n, err)
	}
	if got := pushed(); len(got) != 3 || !strings.Contains(got[2], "We cannot yet say whether ₦2,000 reached GTBank ••6789") {
		t.Fatalf("pushed: %q", got)
	}
	var outcome string
	var pinDay int64
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT (SELECT outcome FROM money_space_spends WHERE run_id = $1), taskiem_pin_paid_today($2)`, unknown["run_id"], toluID).
		Scan(&outcome, &pinDay); err != nil {
		t.Fatal(err)
	}
	if after := tolu.must(200, "GET", "/v1/me/pay-limit", nil)["spent_today_kobo"].(float64); outcome != "unknown" || after != before+200_000 || pinDay != 700_000 {
		t.Fatalf("the unknown: %s, spent %v then %v, the PIN's day %d", outcome, before, after, pinDay)
	}
	_ = space
}

// "Your bank account" is guarded once the bank named one: the first is
// saved with the session's proof; a change needs the PIN or a passkey, is
// audited and pushed, and withdrawals reach the new account 24 hours
// later. The bank's name is the list's, the account's name the bank's,
// and with a wallet it must be the person's. Only "no such account" is
// no_such_account.
func TestYouBankAccountIsGuarded(t *testing.T) {
	ctx := context.Background()
	w := newYouWorld(t)
	tolu, toluID, _ := w.walletReady(t, "+2348031112321", "dev-tolu")
	pushed := w.youPushes(t, tolu, "/tolu")
	// Told by email too, as every change of the account.
	mail := &fakeMail{}
	w.srv.Alerts = &alerts.Alerter{Mailer: mail, From: "ops@taskiem.test"}
	w.srv.PublicURL = "https://app.taskiem.test"
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET email = 'tolu@ade.test', email_verified_at = now() WHERE id = $1`, toluID); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE user_devices SET proved_at = now(), proved_by = 'email' WHERE user_id = $1`, toluID); err != nil {
		t.Fatal(err)
	}
	platform := "ffffffff-ffff-ffff-ffff-ffffffffffff"
	if got := tolu.must(200, "GET", "/v1/me/payout-account", nil)["account"].(map[string]any); got["bank"] != "GTBank" {
		t.Fatalf("the bank's name from the list: %v", got)
	}
	if n := auditCount(t, w.world, platform, "you.bank_account.change"); n != 1 {
		t.Fatalf("the first account audited: %d", n)
	}
	// The first one ever: withdrawals reach it at once.
	if to := tolu.must(200, "GET", "/v1/me/wallet", nil)["withdraw_to"].(map[string]any); to["withdraw_from"] != nil {
		t.Fatalf("the first account waits: %v", to)
	}

	w.f.names["1112223334"] = "ADE TOLULOPE"
	change := map[string]any{"bank": "Typed Bank", "bank_code": "058", "account_number": "1112223334", "account_name": ""}
	if st, e := tolu.do("PUT", "/v1/me/payout-account", change); st != 403 || e["code"] != "step_up" || e["operation"] != "you.bank_account" || fmt.Sprint(e["methods"]) != "[pin]" {
		t.Fatalf("a change with no proof: %d %v", st, e)
	}
	change["pin"] = "1111"
	if st, e := tolu.do("PUT", "/v1/me/payout-account", change); st != 403 || e["code"] != "pin_wrong" {
		t.Fatalf("a wrong PIN: %d %v", st, e)
	}
	// Another's name: refused.
	w.f.names["5556667778"] = "MUSA BELLO"
	if st, e := tolu.do("PUT", "/v1/me/payout-account", map[string]any{"bank": "", "bank_code": "058", "account_number": "5556667778", "account_name": "", "pin": "4829"}); st != 409 ||
		e["code"] != "not_your_name" || e["error"] != "This account is in another name: withdrawals go only to an account in your name." {
		t.Fatalf("another's account: %d %v", st, e)
	}
	// A failure that is not "no such account": the provider's.
	w.f.names["9990001112"] = ""
	if st, e := tolu.do("PUT", "/v1/me/payout-account", map[string]any{"bank": "", "bank_code": "058", "account_number": "9990001112", "account_name": "", "pin": "4829"}); st != 502 || e["code"] != "provider" {
		t.Fatalf("the bank refusing for its own reasons: %d %v", st, e)
	}
	if st, e := tolu.do("PUT", "/v1/me/payout-account", map[string]any{"bank": "", "bank_code": "999", "account_number": "1112223334", "account_name": "", "pin": "4829"}); st != 400 || e["code"] != "no_such_bank" {
		t.Fatalf("a bank not in the list: %d %v", st, e)
	}
	change["pin"] = "4829"
	changed := tolu.must(200, "PUT", "/v1/me/payout-account", change)
	if a := changed["account"].(map[string]any); a["bank"] != "GTBank" || a["account_name"] != "ADE TOLULOPE" || changed["withdraw_from"] == nil {
		t.Fatalf("changed: %v", changed)
	}
	if got := pushed(); len(got) != 1 || !strings.HasPrefix(got[0], "Your bank account: Your bank account changed to GTBank ••3334.") {
		t.Fatalf("pushed: %q", got)
	}
	w.srv.WaitBackground()
	if got := strings.Join(mail.all(), "\n"); !strings.Contains(got, "Your Taskiem account changed") || !strings.Contains(got, "is now GTBank ••3334") || strings.Contains(got, "1112223334") {
		t.Fatalf("the change told by email: %q", got)
	}
	if got := tolu.must(200, "GET", "/v1/me/payout-account", nil); got["withdraw_from"] == nil {
		t.Fatalf("the wait on the account: %v", got)
	}
	if n := auditCount(t, w.world, platform, "you.bank_account.change"); n != 2 {
		t.Fatalf("the change audited: %d", n)
	}
	// Withdrawals wait 24 hours.
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 100_000, "pin": "4829"}); st != 409 || e["code"] != "bank_account_new" {
		t.Fatalf("a withdrawal to a new account: %d %v", st, e)
	}
	if to := tolu.must(200, "GET", "/v1/me/wallet", nil)["withdraw_to"].(map[string]any); to["withdraw_from"] == nil {
		t.Fatalf("the wait on the wallet: %v", to)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE person_bank_changes SET changed_at = now() - interval '25 hours' WHERE person_id = $1`, toluID); err != nil {
		t.Fatal(err)
	}
	if out := tolu.must(201, "POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 100_000, "pin": "4829"}); out["to"].(map[string]any)["account_number"] != "1112223334" {
		t.Fatalf("after 24 hours: %v", out)
	}
	// Removing it needs the PIN too, and is told.
	if st, e := tolu.do("DELETE", "/v1/me/payout-account", nil); st != 403 || e["code"] != "step_up" {
		t.Fatalf("removed with no proof: %d %v", st, e)
	}
	tolu.must(204, "DELETE", "/v1/me/payout-account", map[string]any{"pin": "4829"})
	if got := pushed(); len(got) != 2 || !strings.Contains(got[1], "••3334 was removed") {
		t.Fatalf("pushed: %q", got)
	}
	w.srv.WaitBackground()
	if got := strings.Join(mail.all(), "\n"); !strings.Contains(got, "GTBank ••3334, was removed") {
		t.Fatalf("the removal told by email: %q", got)
	}
	if n := auditCount(t, w.world, platform, "you.bank_account.remove"); n != 1 {
		t.Fatalf("the removal audited: %d", n)
	}
	// Added again: a change, which waits.
	tolu.must(200, "PUT", "/v1/me/payout-account", map[string]any{"bank": "", "bank_code": "058", "account_number": "0123456789", "account_name": "", "pin": "4829"})
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 100_000, "pin": "4829"}); st != 409 || e["code"] != "bank_account_new" {
		t.Fatalf("added again: %d %v", st, e)
	}
}

// Raising the person's own daily limit needs the PIN; lowering it does not.
func TestYouPayLimitRaisedWithThePIN(t *testing.T) {
	w := newYouWorld(t)
	tolu, _, space := w.walletReady(t, "+2348031112331", "dev-tolu")
	tolu.must(200, "PUT", "/v1/me/pay-limit", map[string]any{"daily_limit_kobo": 2_000_000})
	tolu.must(200, "PUT", "/v1/me/pay-limit", map[string]any{"daily_limit_kobo": 1_000_000})
	if st, e := tolu.do("PUT", "/v1/me/pay-limit", map[string]any{"daily_limit_kobo": 3_000_000}); st != 403 || e["code"] != "step_up" {
		t.Fatalf("raised with no proof: %d %v", st, e)
	}
	if st, e := tolu.do("PUT", "/v1/me/pay-limit", map[string]any{"daily_limit_kobo": 3_000_000, "pin": "0000"}); st != 403 || e["code"] != "pin_wrong" {
		t.Fatalf("raised with a wrong PIN: %d %v", st, e)
	}
	if l := tolu.must(200, "PUT", "/v1/me/pay-limit", map[string]any{"daily_limit_kobo": 3_000_000, "pin": "4829"}); l["daily_limit_kobo"] != float64(3_000_000) {
		t.Fatalf("raised: %v", l)
	}
	if n := auditCount(t, w.world, space.String(), "you.pay_limit.pin_fail"); n != 1 {
		t.Fatalf("the wrong PIN audited: %d", n)
	}
}

// Opening: a wallet opened without its number is finished without the
// email and BVN; GET says so. Tries that reach iswallet are limited, and
// iswallet's refusals are said in plain words, never its own text.
func TestYouWalletOpeningFinishesAndIsLimited(t *testing.T) {
	w := newYouWorld(t)
	tolu, _ := w.person(t, "+2348031112341", "dev-tolu")
	w.f.kycOnce = true
	half := tolu.must(201, "POST", "/v1/me/wallet", map[string]any{"email": "tolu@ade.test", "bvn": "22212345678"})
	wl := half["wallet"].(map[string]any)
	if wl["account_number"] != nil || half["finish"] != true || len(half["asks"].([]any)) != 0 || strings.Contains(fmt.Sprint(wl["account_problem"]), "KYC") {
		t.Fatalf("halfway: %v", half)
	}
	if got := tolu.must(200, "GET", "/v1/me/wallet", nil); got["finish"] != true {
		t.Fatalf("halfway, read: %v", got)
	}
	done := tolu.must(200, "POST", "/v1/me/wallet", nil)
	if done["wallet"].(map[string]any)["account_number"] == nil || done["finish"] != false {
		t.Fatalf("finished: %v", done)
	}
	if n := w.f.sent("POST /v1/wallets "); n != 1 || w.f.sent("22212345678") != 1 {
		t.Fatalf("wallets asked for %d, the BVN sent %d times", n, w.f.sent("22212345678"))
	}

	// A BVN iswallet refuses: plain words, then too many tries.
	bola, _ := w.person(t, "+2348031112342", "dev-bola")
	for i := range 5 {
		st, e := bola.do("POST", "/v1/me/wallet", map[string]any{"email": "bola@x.test", "bvn": "22200000001"})
		if st != 400 || e["code"] != "not_opened" || !strings.Contains(fmt.Sprint(e["error"]), "the name on your BVN") || strings.Contains(fmt.Sprint(e["error"]), "internal") {
			t.Fatalf("try %d: %d %v", i+1, st, e)
		}
	}
	if st, e := bola.do("POST", "/v1/me/wallet", map[string]any{"email": "bola@x.test", "bvn": "22200000001"}); st != 429 || e["code"] != "slow_down" {
		t.Fatalf("a sixth try: %d %v", st, e)
	}
	// A bad BVN never reached iswallet and is not counted.
	if st, e := bola.do("POST", "/v1/me/wallet", map[string]any{"email": "bola@x.test", "bvn": "1"}); st != 400 || e["code"] != "bvn" {
		t.Fatalf("a short BVN: %d %v", st, e)
	}

	// No name: refused in plain words, before iswallet.
	kemi, kemiID := w.person(t, "+2348031112343", "dev-kemi")
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE users SET name = '' WHERE id = $1`, kemiID); err != nil {
		t.Fatal(err)
	}
	if st, e := kemi.do("POST", "/v1/me/wallet", map[string]any{"email": "kemi@x.test", "bvn": "22212345670"}); st != 409 || e["code"] != "name_needed" {
		t.Fatalf("no name: %d %v", st, e)
	}
	// A key reaching You: refused with a code.
	owner := w.tenant(t, "Ada Foods", "ada@foods.test")
	key := keyFor(t, owner, "", "invoice.read")
	if st, e := key.do("GET", "/v1/me/wallet", nil); st != 403 || e["code"] == nil {
		t.Fatalf("a key: %d %v", st, e)
	}
}

// Deleting the account: refused while the wallet holds money (pending
// too), while a withdrawal has not ended, or while it cannot say; then the
// money space is closed in the same transaction (no longer the person's
// name, its routes refused, never told of), its money log kept, and a
// deposit after is not routed to it but counted for operators.
func TestYouDeletingTheAccountClosesTheWallet(t *testing.T) {
	ctx := context.Background()
	w := newYouWorld(t)
	tolu, toluID := w.person(t, "+2348031112351", "dev-tolu")
	open := tolu.must(201, "POST", "/v1/me/wallet", map[string]any{"email": "tolu@ade.test", "bvn": "22212345678"})
	number := open["wallet"].(map[string]any)["account_number"].(string)
	space, wallet, ref := w.space(t, toluID)
	w.credit(t, wallet, ref, number, "d1", 100_000, "Chidi Okeke")

	start := func() (int, map[string]any) {
		return tolu.do("POST", "/v1/me/delete/start", map[string]any{"via": "sms"})
	}
	w.f.available, w.f.total = 0, 500_000
	if st, e := start(); st != 409 || e["code"] != "wallet_money" {
		t.Fatalf("money on its way in: %d %v", st, e)
	}
	w.f.total, w.f.noBalance = 0, true
	if st, e := start(); st != 409 || e["code"] != "wallet_unknown" {
		t.Fatalf("a balance not known: %d %v", st, e)
	}
	w.f.noBalance = false
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO money_space_spends (tenant_id, key, user_id, kind, amount_kobo, confirmed_with) VALUES ($1, 'withdraw:x', $2, 'withdraw', 100000, 'pin')`,
		space, toluID); err != nil {
		t.Fatal(err)
	}
	if st, e := start(); st != 409 || e["code"] != "wallet_sending" {
		t.Fatalf("a withdrawal on its way: %d %v", st, e)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE money_space_spends SET at = now() - interval '1 hour' WHERE tenant_id = $1`, space); err != nil {
		t.Fatal(err)
	}
	tolu.must(202, "POST", "/v1/me/delete/start", map[string]any{"via": "sms"})
	tolu.must(200, "POST", "/v1/me/delete", map[string]any{"confirm": true, "code": w.sms.code(t, "+2348031112351")})

	var status, name string
	var entries int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status, name, (SELECT count(*) FROM money_entries WHERE tenant_id = $1) FROM tenants WHERE id = $1`, space).
		Scan(&status, &name, &entries); err != nil {
		t.Fatal(err)
	}
	if status != "deleted" || name != "Closed personal wallet" || entries == 0 {
		t.Fatalf("the money space: %s %q, %d entries", status, name, entries)
	}
	if n := auditCount(t, w.world, space.String(), "you.wallet.close"); n != 1 {
		t.Fatalf("closing audited: %d", n)
	}
	// A deposit after: not routed to it, counted for operators.
	var drops int64
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT COALESCE(sum(hits), 0) FROM app_event_drops WHERE connector = 'iswallet@1'`).Scan(&drops)
	w.credit(t, wallet, ref, number, "d2", 200_000, "Chidi Okeke")
	var landed int
	var after int64
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT (SELECT count(*) FROM money_entries WHERE credit_id = 'd2'),
		(SELECT COALESCE(sum(hits), 0) FROM app_event_drops WHERE connector = 'iswallet@1')`).Scan(&landed, &after); err != nil {
		t.Fatal(err)
	}
	if landed != 0 || after != drops+1 {
		t.Fatalf("a deposit after: landed %d, drops %d then %d", landed, drops, after)
	}
	// Never told of: the money-in push skips it.
	var due int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM taskiem_money_in_due(500) WHERE tenant_id = $1`, space).Scan(&due); err != nil || due != 0 {
		t.Fatalf("still told of: %d %v", due, err)
	}
}

// The money-in push is a kind the person may turn off; on by default.
func TestYouMoneyInPushCanBeTurnedOff(t *testing.T) {
	ctx := context.Background()
	w := newYouWorld(t)
	tolu, toluID := w.person(t, "+2348031112361", "dev-tolu")
	pushed := w.youPushes(t, tolu, "/tolu")
	if n := tolu.must(200, "GET", "/v1/me/notifications", nil); n["money"] != true {
		t.Fatalf("on by default: %v", n)
	}
	open := tolu.must(201, "POST", "/v1/me/wallet", map[string]any{"email": "tolu@ade.test", "bvn": "22212345678"})
	number := open["wallet"].(map[string]any)["account_number"].(string)
	_, wallet, ref := w.space(t, toluID)
	if n := tolu.must(200, "PUT", "/v1/me/notifications", map[string]any{"money": false}); n["money"] != false || n["messages"] != true {
		t.Fatalf("turned off: %v", n)
	}
	w.credit(t, wallet, ref, number, "m1", 100_000, "Chidi Okeke")
	if n, err := w.srv.TellMoneyIn(ctx); err != nil || n != 1 {
		t.Fatalf("told: %d %v", n, err)
	}
	if got := pushed(); len(got) != 0 {
		t.Fatalf("pushed while off: %q", got)
	}
	tolu.must(200, "PUT", "/v1/me/notifications", map[string]any{"money": true})
	w.credit(t, wallet, ref, number, "m2", 200_000, "Chidi Okeke")
	if n, err := w.srv.TellMoneyIn(ctx); err != nil || n != 1 {
		t.Fatalf("told: %d %v", n, err)
	}
	if got := pushed(); len(got) != 1 || got[0] != "Money in: ₦2,000 came in from Chidi Okeke" {
		t.Fatalf("pushed: %q", got)
	}
}

// The statement on You is headed with the wallet's account number, bank
// and name, in the PDF and the CSV.
func TestYouStatementNamesTheAccount(t *testing.T) {
	w := newYouWorld(t)
	tolu, toluID := w.person(t, "+2348031112371", "dev-tolu")
	open := tolu.must(201, "POST", "/v1/me/wallet", map[string]any{"email": "tolu@ade.test", "bvn": "22212345678"})
	number := open["wallet"].(map[string]any)["account_number"].(string)
	_, wallet, ref := w.space(t, toluID)
	w.credit(t, wallet, ref, number, "s1", 2_000_000, "CHIDI OKEKE")
	day := time.Now().In(time.FixedZone("WAT", 3600)).Format("2006-01-02")
	st, _, body := tolu.rawGet(t, "/v1/me/statement?format=pdf&from="+day+"&to="+day)
	if st != 200 || !pdfDraws(t, []byte(body), "Account "+number+", Wema Bank") || !pdfDraws(t, []byte(body), "In the name of Tolu Ade") {
		t.Fatalf("the PDF's header: %d", st)
	}
	// Who it came from, as the bank said, in ordinary letters.
	if !pdfDraws(t, []byte(body), "Money in from Chidi Okeke") {
		t.Fatal("the PDF does not say who the money came from")
	}
	st, _, csv := tolu.rawGet(t, "/v1/me/statement?from="+day+"&to="+day)
	if st != 200 || !strings.HasPrefix(csv, "Statement of,Tolu Ade\nAccount number,"+number+"\nBank,Wema Bank\nPeriod,"+day+" to "+day+"\n\ndate,entry_id,") {
		t.Fatalf("the CSV's header: %d %q", st, csv)
	}
}

// A deposit whose payer cannot be read is told without the payer's name,
// and one money space that cannot be told does not hold up the others.
func TestYouMoneyInToldWhatever(t *testing.T) {
	ctx := context.Background()
	w := newYouWorld(t)
	tolu, toluID := w.person(t, "+2348031112381", "dev-tolu")
	pushed := w.youPushes(t, tolu, "/tolu")
	open := tolu.must(201, "POST", "/v1/me/wallet", map[string]any{"email": "tolu@ade.test", "bvn": "22212345678"})
	number := open["wallet"].(map[string]any)["account_number"].(string)
	space, wallet, ref := w.space(t, toluID)
	w.credit(t, wallet, ref, number, "p1", 100_000, "Chidi Okeke")
	// Its payer made unreadable (past the log's own guard, as only a broken
	// row could be).
	if _, err := w.env.DB.Admin.Exec(ctx, fmt.Sprintf(`BEGIN; SET LOCAL session_replication_role = replica;
		UPDATE money_entries SET payer = '{"$pii": "name"}' WHERE tenant_id = '%s' AND credit_id = 'p1'; COMMIT`, space)); err != nil {
		t.Fatal(err)
	}
	if n, err := w.srv.TellMoneyIn(ctx); err != nil || n != 1 {
		t.Fatalf("told: %d %v", n, err)
	}
	if got := pushed(); len(got) != 1 || got[0] != "Money in: ₦1,000 came in to your wallet" {
		t.Fatalf("pushed: %q", got)
	}
}
