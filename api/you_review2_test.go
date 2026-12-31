package api_test

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/lang"
)

// The phase 2 review of money on You (docs/spec/personal-money.md, "Phase
// 2 review fixes").

// youChatMessages is the person's Taskiem chat on You as GET answers it.
func youChatMessages(t *testing.T, c *client) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, m := range c.must(200, "GET", "/v1/me/taskiem-chat", nil)["messages"].([]any) {
		out = append(out, m.(map[string]any))
	}
	return out
}

// The Taskiem chat on You keeps its history (a money space has no
// memberships): after "balance", a reload has the person's words and the
// reply; a menu has its id and can be closed; the live stream carries the
// reply; another person sees none of it.
func TestYouChatKept(t *testing.T) {
	w := newYouPayWorld(t)
	tolu, _, _, _ := w.person(t, "+2348031119301")
	kemi, _, _, _ := w.person(t, "+2348031119302")

	if got, _, _ := youSays(t, tolu, "balance"); !strings.Contains(got, "Your Taskiem wallet holds") {
		t.Fatalf("balance: %q", got)
	}
	var heard, replied bool
	for _, m := range youChatMessages(t, tolu) {
		switch {
		case m["inbound"] == true && m["text"] == "balance":
			heard = true
		case m["inbound"] == false && strings.Contains(m["text"].(string), "Your Taskiem wallet holds"):
			replied = true
		}
	}
	if !heard || !replied {
		t.Fatalf("after a reload: heard %v, replied %v", heard, replied)
	}

	// A menu is kept with its id, and closes.
	youSays(t, tolu, "help")
	menu := ""
	for _, m := range youChatMessages(t, tolu) {
		if m["kind"] == "menu" {
			menu, _ = m["id"].(string)
		}
	}
	if menu == "" || menu == uuid.Nil.String() {
		t.Fatal("no menu kept")
	}
	if st, _ := kemi.do("POST", "/v1/me/taskiem-chat/menus/"+menu+"/close", nil); st != 404 {
		t.Fatalf("another person closing the menu: %d", st)
	}
	if st, e := tolu.do("POST", "/v1/me/taskiem-chat/menus/"+menu+"/close", nil); st != 204 {
		t.Fatalf("closing the menu: %d %v", st, e)
	}

	// The live stream carries the reply.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", w.base+"/v1/me/taskiem-chat/stream", nil)
	req.Header.Set("Authorization", "Bearer "+tolu.token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	lines := make(chan string, 256)
	go func() {
		sc := bufio.NewScanner(res.Body)
		sc.Buffer(make([]byte, 1<<16), 1<<20)
		for sc.Scan() {
			lines <- sc.Text()
		}
		close(lines)
	}()
	youSays(t, tolu, "my account number")
	streamed := false
	for !streamed {
		select {
		case l, ok := <-lines:
			if !ok {
				t.Fatal("the stream ended without the reply")
			}
			streamed = strings.HasPrefix(l, "data:") && strings.Contains(l, "Wema Bank")
		case <-ctx.Done():
			t.Fatal("the stream never carried the reply")
		}
	}

	// Another person's chat has none of it.
	for _, m := range youChatMessages(t, kemi) {
		if strings.Contains(stringOf(m), "Wema Bank") || m["text"] == "balance" {
			t.Fatalf("another person's chat: %v", m)
		}
	}
}

// Wallet to wallet, the wallet paid's line is durable: kept with the
// transfer and written by the sweep when the server stopped before it
// could; once, however often it runs; to a wallet on hold too; to a closed
// money space's, no line, counted as dropped.
func TestYouWalletToWalletLineKept(t *testing.T) {
	ctx := context.Background()
	w := newYouPayWorld(t)
	tolu, toluID, toluSpace, _ := w.person(t, "+2348031119311")
	_, _, olaSpace, _ := w.person(t, "+2348031119312")
	_, _, kemiSpace, _ := w.person(t, "+2348031119313")
	w.pin(t, toluID)
	inLines := func(space uuid.UUID) int {
		t.Helper()
		return w.count(t, `SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND direction = 'in' AND kind = 'account_credit' AND reference LIKE 'transfer:%'`, space)
	}
	pay := func(space uuid.UUID, amount int) map[string]any {
		t.Helper()
		x := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"account_number": w.number(t, space), "bank_name": "Wema Bank", "amount_kobo": amount, "purpose": "other"})["payment"].(map[string]any)
		if x["route"] != "wallet" {
			t.Fatalf("not wallet to wallet: %v", x)
		}
		return w.paid(t, tolu, x["id"].(string))
	}
	admin := func(q string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}

	// Paid: the line, and the transfer kept as written.
	if p := pay(olaSpace, 100_000); p["status"] != "paid" {
		t.Fatalf("paid: %v", p)
	}
	if inLines(olaSpace) != 1 || w.count(t, `SELECT count(*) FROM wallet_transfers_in WHERE tenant_id = $1 AND outcome = 'written'`, toluSpace) != 1 {
		t.Fatal("no line, or the transfer not marked written")
	}
	// The server stopped before the line: the sweep writes it, once.
	admin(`DELETE FROM money_match_state WHERE entry_id IN (SELECT id FROM money_entries WHERE tenant_id = $1 AND reference LIKE 'transfer:%')`, olaSpace)
	admin(`DELETE FROM money_entries WHERE tenant_id = $1 AND reference LIKE 'transfer:%'`, olaSpace)
	admin(`UPDATE wallet_transfers_in SET done_at = NULL, outcome = NULL WHERE tenant_id = $1`, toluSpace)
	for range 2 {
		if _, err := w.srv.WriteWalletTransfersIn(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if inLines(olaSpace) != 1 {
		t.Fatalf("after the sweep: %d lines", inLines(olaSpace))
	}
	// Marked done, not written: the sweep writes nothing new.
	admin(`UPDATE wallet_transfers_in SET done_at = NULL, outcome = NULL WHERE tenant_id = $1`, toluSpace)
	if _, err := w.srv.WriteWalletTransfersIn(ctx); err != nil || inLines(olaSpace) != 1 {
		t.Fatalf("written twice: %d %v", inLines(olaSpace), err)
	}

	// A wallet put on hold once the payment was prepared still gets its
	// line: the money reached it.
	held := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"account_number": w.number(t, kemiSpace), "bank_name": "Wema Bank", "amount_kobo": 200_000, "purpose": "other"})["payment"].(map[string]any)
	admin(`UPDATE tenants SET status = 'suspended' WHERE id = $1`, kemiSpace)
	if p := w.paid(t, tolu, held["id"].(string)); p["status"] != "paid" || p["route"] != "wallet" {
		t.Fatalf("paid a wallet on hold: %v", p)
	}
	if inLines(kemiSpace) != 1 {
		t.Fatal("a wallet on hold has no line")
	}

	// A closed money space: no line, counted as dropped, the transfer done.
	admin(`UPDATE tenants SET status = 'active' WHERE id = $1`, kemiSpace)
	number := w.number(t, kemiSpace)
	x := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"account_number": number, "bank_name": "Wema Bank", "amount_kobo": 300_000, "purpose": "other"})["payment"].(map[string]any)
	admin(`UPDATE tenants SET status = 'deleted' WHERE id = $1`, kemiSpace)
	before := w.count(t, `SELECT COALESCE(sum(hits), 0)::int FROM app_event_drops WHERE connector = 'iswallet' AND trigger_name = 'wallet_transfer_in'`)
	if p := w.paid(t, tolu, x["id"].(string)); p["status"] != "paid" {
		t.Fatalf("paid a closed wallet: %v", p)
	}
	if inLines(kemiSpace) != 1 {
		t.Fatal("a closed money space got a line")
	}
	if after := w.count(t, `SELECT COALESCE(sum(hits), 0)::int FROM app_event_drops WHERE connector = 'iswallet' AND trigger_name = 'wallet_transfer_in'`); after != before+1 {
		t.Fatalf("not counted as dropped: %d, %d", before, after)
	}
	if w.count(t, `SELECT count(*) FROM wallet_transfers_in WHERE tenant_id = $1 AND outcome = 'dropped'`, toluSpace) != 1 {
		t.Fatal("the dropped transfer is not done")
	}
	// Test money raises no alarm; real money does, once.
	alarms := func() int {
		t.Helper()
		return w.count(t, `SELECT count(*) FROM money_alarms WHERE kind = 'no_owner' AND ref LIKE 'transfer:%' AND amount_kobo = 300000 AND detail->>'from_tenant' = $1`, toluSpace.String())
	}
	if n := alarms(); n != 0 {
		t.Fatalf("alarms on test money: %d", n)
	}
	admin(`UPDATE receive_money SET mode = 'live' WHERE tenant_id = $1`, toluSpace)
	for range 2 {
		admin(`UPDATE wallet_transfers_in SET done_at = NULL, outcome = NULL WHERE tenant_id = $1 AND outcome = 'dropped'`, toluSpace)
		if _, err := w.srv.WriteWalletTransfersIn(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if n := alarms(); n != 1 {
		t.Fatalf("alarms on a transfer to a closed wallet: %d", n)
	}
}

// pushesOn turns on pushes for a person on You and answers what they were
// pushed, as "title: body".
func pushesOn(t *testing.T, w *world, c *client, path string) func() []string {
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

// A payment on You that ends is told: pushed and said in the person's
// Taskiem chat on You, once for each end; with money pushes off, said in
// the chat only. Wallet to wallet that fails is not paid by bank after it
// on You: it ends failed, in plain words, with no bank fee. The wallet's
// INSUFFICIENT_FUNDS is said in plain words.
func TestYouPaymentEndsTold(t *testing.T) {
	ctx := context.Background()
	w := newYouPayWorld(t)
	tolu, toluID, _, _ := w.person(t, "+2348031119321")
	_, _, olaSpace, _ := w.person(t, "+2348031119322")
	w.pin(t, toluID)
	pushed := pushesOn(t, w.world, tolu, "/tolu")
	tell := func(want int) {
		t.Helper()
		if n, err := w.srv.TellYouPayments(ctx); err != nil || n != want {
			t.Fatalf("told: %d %v, want %d", n, err, want)
		}
	}
	chatSays := func(words string) bool {
		t.Helper()
		for _, m := range youChatMessages(t, tolu) {
			if m["inbound"] == false && strings.Contains(m["text"].(string), words) {
				return true
			}
		}
		return false
	}

	// Wallet to wallet refused by iswallet: failed, no bank after it.
	x := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"account_number": w.number(t, olaSpace), "bank_name": "Wema Bank", "amount_kobo": 100_000, "purpose": "other"})["payment"].(map[string]any)
	if x["route"] != "wallet" {
		t.Fatalf("not wallet to wallet: %v", x)
	}
	w.sv.RefuseNextPayout("WALLET_FROZEN")
	got := w.paid(t, tolu, x["id"].(string))
	if got["status"] != "failed" || got["route"] != "wallet" || got["fee_kobo"] != nil && got["fee_kobo"] != float64(0) ||
		!strings.Contains(fmt.Sprint(got["reason"]), "Their Taskiem wallet could not be paid just now") {
		t.Fatalf("wallet to wallet refused: %v", got)
	}
	if outs := w.sv.Outflows(); len(outs) != 0 {
		t.Fatalf("paid by bank after it: %+v", outs)
	}
	tell(1)
	tell(0)
	if p := pushed(); len(p) != 1 || !strings.HasPrefix(p[0], "Payment: Not paid") || !strings.Contains(p[0], "₦1,000") {
		t.Fatalf("pushed: %q", p)
	}
	if !chatSays("Not paid") {
		t.Fatal("not said in the Taskiem chat on You")
	}

	// By bank, the wallet short at iswallet: in plain words.
	acct := fitting(t, "058", "012345673")
	w.sv.Names[acct] = "ADA OBI"
	short := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"account_number": acct, "bank_name": "GTBank", "amount_kobo": 200_000, "purpose": "other"})["payment"].(map[string]any)
	w.sv.RefuseNextPayout("INSUFFICIENT_FUNDS")
	if got := w.paid(t, tolu, short["id"].(string)); got["status"] != "failed" || !strings.Contains(fmt.Sprint(got["reason"]), "Your wallet does not hold enough") {
		t.Fatalf("short: %v", got)
	}
	tell(1)

	// Paid, with money pushes off: said in the chat, not pushed.
	tolu.must(200, "PUT", "/v1/me/notifications", map[string]any{"money": false})
	ok := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"account_number": acct, "bank_name": "GTBank", "amount_kobo": 300_000, "purpose": "other"})["payment"].(map[string]any)
	if got := w.paid(t, tolu, ok["id"].(string)); got["status"] != "paid" {
		t.Fatalf("paid: %v", got)
	}
	tell(1)
	if p := pushed(); len(p) != 2 {
		t.Fatalf("pushed with money pushes off: %q", p)
	}
	if !chatSays("Paid ADA OBI ₦3,000") {
		t.Fatalf("the paid end not in the chat: %v", youChatMessages(t, tolu))
	}

	// One that failed is pushed all the same.
	lost := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"account_number": acct, "bank_name": "GTBank", "amount_kobo": 250_000, "purpose": "other"})["payment"].(map[string]any)
	w.sv.RefuseNextPayout("INSUFFICIENT_FUNDS")
	if got := w.paid(t, tolu, lost["id"].(string)); got["status"] != "failed" {
		t.Fatalf("lost: %v", got)
	}
	tell(1)
	if p := pushed(); len(p) != 3 || !strings.Contains(p[2], "₦2,500") {
		t.Fatalf("a failed payment with money pushes off: %q", p)
	}
}

// at runs each request at once and answers their statuses and bodies.
func at(reqs ...func() (int, map[string]any)) ([]int, []map[string]any) {
	sts, bodies := make([]int, len(reqs)), make([]map[string]any, len(reqs))
	var wg sync.WaitGroup
	for i, r := range reqs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sts[i], bodies[i] = r()
		}()
	}
	wg.Wait()
	return sts, bodies
}

// Limits and keys under races: a payment and a withdrawal confirmed at
// once against the person's own limit, two payments confirmed at once,
// the same key raced; a key used for a payment then for a bill.
func TestYouRaces(t *testing.T) {
	w := newYouPayWorld(t)
	tolu, toluID, space, _ := w.person(t, "+2348031119331")
	w.pin(t, toluID)
	acct := fitting(t, "058", "012345674")
	w.sv.Names[acct] = "TOLU ADE"
	tolu.must(200, "PUT", "/v1/me/payout-account", map[string]any{"bank": "", "bank_code": "058", "account_number": acct, "account_name": ""})
	tolu.must(200, "PUT", "/v1/me/pay-limit", map[string]any{"daily_limit_kobo": 1_000_000})
	payee := fitting(t, "058", "012345675")
	w.sv.Names[payee] = "ADA OBI"
	prepare := func(amount int, key string) string {
		t.Helper()
		return tolu.must(201, "POST", "/v1/me/payments", map[string]any{"account_number": payee, "bank_name": "GTBank", "amount_kobo": amount, "purpose": "other"},
			"Idempotency-Key", key)["payment"].(map[string]any)["id"].(string)
	}

	// A payment and a withdrawal at once: one fits the ₦10,000 left.
	pay := prepare(800_000, "race-1")
	sts, bodies := at(
		func() (int, map[string]any) {
			return tolu.do("POST", "/v1/me/payments/"+pay+"/confirm", map[string]any{"pin": fpPin})
		},
		func() (int, map[string]any) {
			return tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 800_000, "pin": fpPin}, "Idempotency-Key", "w-race-1")
		})
	ok := 0
	for i, st := range sts {
		switch {
		case st == 202 || st == 201:
			ok++
		case st == 409 && bodies[i]["code"] == "over_daily_limit":
		default:
			t.Fatalf("payment and withdrawal at once: %v %v", sts, bodies)
		}
	}
	if ok != 1 {
		t.Fatalf("both fit the limit: %v %v", sts, bodies)
	}
	w.env.Drain(t)

	// Two payments confirmed at once, by another person with ₦10,000.
	kemi, kemiID, _, _ := w.person(t, "+2348031119332")
	w.pin(t, kemiID)
	kemi.must(200, "PUT", "/v1/me/pay-limit", map[string]any{"daily_limit_kobo": 1_000_000})
	ids := make([]string, 2)
	for i, amount := range []int{600_000, 500_000} {
		ids[i] = kemi.must(201, "POST", "/v1/me/payments", map[string]any{"account_number": payee, "bank_name": "GTBank", "amount_kobo": amount, "purpose": "other"})["payment"].(map[string]any)["id"].(string)
	}
	sts, bodies = at(
		func() (int, map[string]any) {
			return kemi.do("POST", "/v1/me/payments/"+ids[0]+"/confirm", map[string]any{"pin": fpPin})
		},
		func() (int, map[string]any) {
			return kemi.do("POST", "/v1/me/payments/"+ids[1]+"/confirm", map[string]any{"pin": fpPin})
		})
	oneFits := sts[0] == 202 && sts[1] == 409 && bodies[1]["code"] == "over_daily_limit" || sts[1] == 202 && sts[0] == 409 && bodies[0]["code"] == "over_daily_limit"
	if !oneFits {
		t.Fatalf("two confirms at once: %v %v", sts, bodies)
	}
	w.env.Drain(t)

	// The same key raced: one payment, the same for both.
	body := map[string]any{"account_number": payee, "bank_name": "GTBank", "amount_kobo": 10_000, "purpose": "other"}
	req := func() (int, map[string]any) {
		return tolu.do("POST", "/v1/me/payments", body, "Idempotency-Key", "race-key")
	}
	sts, bodies = at(req, req, req)
	first := ""
	for i, st := range sts {
		if st != 201 && st != 200 {
			t.Fatalf("the key raced: %v %v", sts, bodies)
		}
		id := bodies[i]["payment"].(map[string]any)["id"].(string)
		if first == "" {
			first = id
		}
		if id != first {
			t.Fatalf("two payments for one key: %v", bodies)
		}
	}
	if n := w.count(t, `SELECT count(*) FROM payments WHERE tenant_id = $1 AND request_key = 'race-key'`, space); n != 1 {
		t.Fatalf("payments for the key: %d", n)
	}

	// A key a payment used, asked for a bill: refused.
	if st, e := tolu.do("POST", "/v1/me/bills/purchases", map[string]any{"category": "airtime", "provider": "MTN", "customer": "08031234567", "amount_kobo": 50_000},
		"Idempotency-Key", "race-key"); st != 409 || e["code"] != "key_reused" {
		t.Fatalf("a payment's key for a bill: %d %v", st, e)
	}
	// "@name" and "name" are one request.
	tolu.must(201, "POST", "/v1/me/saved", map[string]any{"name": "adeyemi", "title": "Adeyemi", "bank_name": "GTBank", "account_number": payee})
	one := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"payee": "@adeyemi", "amount_kobo": 10_000}, "Idempotency-Key", "named")["payment"].(map[string]any)
	if again := tolu.must(200, "POST", "/v1/me/payments", map[string]any{"payee": "Adeyemi", "amount_kobo": 10_000}, "Idempotency-Key", "named")["payment"].(map[string]any); again["id"] != one["id"] {
		t.Fatalf("the same payee another way: %v", again)
	}
}

// The routes on You the review found untested: the banks, a name checked,
// a message read; an allowed action run; the fingerprint's challenge for a
// withdrawal before a wallet.
func TestYouPayHelpers(t *testing.T) {
	w := newYouPayWorld(t)
	tolu, _, _, _ := w.person(t, "+2348031119341")
	acct := fitting(t, "058", "012345676")
	w.sv.Names[acct] = "BAYO RICE MILLS"
	if banks := tolu.must(200, "GET", "/v1/me/payments/banks", nil)["banks"].([]any); len(banks) == 0 {
		t.Fatal("no banks")
	}
	checked := tolu.must(200, "POST", "/v1/me/payments/name-check", map[string]any{"account_number": acct, "bank_codes": []string{"058"}})["banks"].([]any)
	if len(checked) != 1 || checked[0].(map[string]any)["account_name"] != "BAYO RICE MILLS" {
		t.Fatalf("the name checked: %v", checked)
	}
	if got := tolu.must(200, "POST", "/v1/me/payments/read", map[string]any{"text": "Pls send 45k to " + acct + " GTBank"}); got["account_number"] != acct || got["amount_kobo"] != float64(4_500_000) {
		t.Fatalf("read: %v", got)
	}
	// An action of You's, run.
	out := tolu.must(200, "POST", "/v1/me/chat/actions/saved.reminders/run", map[string]any{})
	if said := out["messages"].([]any); len(said) < 2 || said[0].(map[string]any)["inbound"] != true {
		t.Fatalf("saved.reminders: %v", said)
	}
	// The fingerprint's challenge needs the wallet (the money space made by
	// the chat alone has none).
	kemi, _ := phoneIn(t, w.world, w.sms, "+2348031119342", appDevice(uuid.NewString()))
	youSays(t, kemi, "help")
	if st, e := kemi.do("POST", "/v1/me/wallet/withdraw/fingerprint", map[string]any{"amount_kobo": 10_000, "key_id": uuid.NewString()}, "Idempotency-Key", "fp-1"); st != 409 || e["code"] != "no_wallet" {
		t.Fatalf("the fingerprint before a wallet: %d %v", st, e)
	}
}

// The Taskiem chat on You in the person's language: their money words
// answered in Pidgin, Hausa, Igbo and Yoruba, their orders theirs, and only
// a business's command refused. Start something with no link to give; a
// wallet on hold keeps the chat, its money answered with how it stands.
func TestYouChatLanguagesAndHold(t *testing.T) {
	w := newYouPayWorld(t)
	w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN, lang.PCM, lang.HA, lang.IG, lang.YO}}
	tolu, _, space, _ := w.person(t, "+2348031119351")
	number := w.number(t, space)
	isBusiness := func(buttons []any) bool {
		for _, b := range buttons {
			if b.(map[string]any)["id"] == "you:start" {
				return true
			}
		}
		return false
	}
	for _, c := range []struct{ lang, balance, account, business, orders string }{
		{"pidgin", "wetin remain for my wallet", "wetin be my account number", "i don sell 3 bags rice 45000", "my orders"},
		{"hausa", "kudina", "lambar asusuna", "na sayar da buhu 3 na shinkafa 45000", "odar dina"},
		{"igbo", "ego m", "nọmba akaụntụ m", "erere m akpa osikapa 3 45000", "iwu m"},
		{"yoruba", "owo mi", "nọmba akanti mi", "mo ta apo iresi 3 45000", "àwọn àṣẹ mi"},
	} {
		youSays(t, tolu, "language "+c.lang)
		if got, _, b := youSays(t, tolu, c.balance); isBusiness(b) || !strings.Contains(got, "₦") {
			t.Fatalf("%s balance %q: %q %v", c.lang, c.balance, got, b)
		}
		if got, _, b := youSays(t, tolu, c.account); isBusiness(b) || !strings.Contains(got, number) {
			t.Fatalf("%s account number %q: %q %v", c.lang, c.account, got, b)
		}
		if got, _, b := youSays(t, tolu, c.business); !isBusiness(b) {
			t.Fatalf("%s business %q: %q %v", c.lang, c.business, got, b)
		}
		if c.orders != "" {
			if got, _, b := youSays(t, tolu, c.orders); isBusiness(b) || got == "" {
				t.Fatalf("%s orders %q: %q %v", c.lang, c.orders, got, b)
			}
		}
	}
	// (Another person from here: the chat takes 20 messages at once.)
	ola, _, olaSpace, _ := w.person(t, "+2348031119352")

	// Start something with no link to give: no dangling link.
	url := w.srv.PublicURL
	w.srv.PublicURL = ""
	start := stringOf(ola.must(200, "POST", "/v1/me/taskiem-chat", map[string]any{"reply": "you:start", "text": "Start something"})["messages"])
	w.srv.PublicURL = url
	if !strings.Contains(start, "Start something makes you a business") || strings.Contains(start, ": ]") || strings.Contains(start, ":  ") {
		t.Fatalf("Start something without a link: %s", start)
	}

	// On hold: the chat stays, money answered with how the wallet stands.
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE tenants SET status = 'suspended' WHERE id = $1`, olaSpace); err != nil {
		t.Fatal(err)
	}
	if got, _, _ := youSays(t, ola, "balance"); !strings.Contains(got, "Your Taskiem wallet is on hold") {
		t.Fatalf("balance on hold: %q", got)
	}
	if got, id, _ := youSays(t, ola, "send 5k to 0123456789 gtbank"); id != "" || !strings.Contains(got, "on hold") {
		t.Fatalf("paying on hold: %q %q", got, id)
	}
	if len(youChatMessages(t, tolu)) == 0 {
		t.Fatal("no history on hold")
	}
	for _, tp := range ola.must(200, "GET", "/v1/me/chat/actions", nil)["topics"].([]any) {
		if tp.(map[string]any)["id"] == "pay" {
			t.Fatal("paying offered on hold")
		}
	}
	if st, e := ola.do("GET", "/v1/me/payments", nil); st != 423 || e["code"] != "on_hold" {
		t.Fatalf("payments on hold: %d %v", st, e)
	}
}
