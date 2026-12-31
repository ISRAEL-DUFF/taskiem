package api_test

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/connectors/iswallet"
	"github.com/israel-duff/taskiem/connectors/iswallet/iswallettest"
	"github.com/israel-duff/taskiem/connectors/notify"
	"github.com/israel-duff/taskiem/engine/ingest"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/pdf"
	"github.com/israel-duff/taskiem/engine/push"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/engine/webauthn"
)

// youWorld is a Taskiem holding its own iswallet client (test mode), faked,
// whose codes go by SMS, with iswallet's events delivered to it: money on
// You (docs/spec/personal-money.md, phase 1).
type youWorld struct {
	*world
	sms   *fakeSMS
	f     *fakeWallets
	hooks string
}

const youSecret = "whsec_platform_test"

func newYouWorld(t *testing.T) *youWorld {
	t.Helper()
	w, sms := phoneWorld(t)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	f := newFakeWallets(t)
	if err := w.env.Registry.Register(iswallet.New(iswallet.Options{BaseURL: f.srv.URL, TestURL: f.srv.URL})); err != nil {
		t.Fatal(err)
	}
	if err := w.env.Registry.Register(notify.New(&notify.Late{})); err != nil {
		t.Fatal(err)
	}
	w.env.Vault.Platform = secrets.PlatformClients{"iswallet": {"test": {"api_key": "isw_platform_test", "shared_client": "true"}}}
	w.env.Store.MoneyLog = &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	h := &ingest.Handler{Store: w.env.Store, Secrets: w.env.Vault, Connections: w.env.Vault, Registry: w.env.Registry,
		MoneyLog: &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault},
		Platform: map[string]ingest.Platform{"iswallet": {WebhookSecrets: map[string]string{"test": youSecret}}}}
	mux := http.NewServeMux()
	mux.Handle("/hooks/", http.StripPrefix("/hooks", h))
	edge := httptest.NewServer(mux)
	t.Cleanup(edge.Close)
	return &youWorld{world: w, sms: sms, f: f, hooks: edge.URL + "/hooks/platform/iswallet@1?mode=test"}
}

// person signs a new person in by phone, on their own side.
func (w *youWorld) person(t *testing.T, number, device string) (*client, uuid.UUID) {
	t.Helper()
	c, _ := phoneIn(t, w.world, w.sms, number, appDevice(uuid.NewSHA1(uuid.NameSpaceOID, []byte(device)).String()))
	return c, userID(t, c)
}

// space is the person's money space and its wallet's number and reference.
func (w *youWorld) space(t *testing.T, person uuid.UUID) (tenant uuid.UUID, wallet, ref string) {
	t.Helper()
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT m.tenant_id, COALESCE(r.wallet_id, ''), COALESCE(r.account_reference, '')
		FROM money_spaces m LEFT JOIN receive_money r ON r.tenant_id = m.tenant_id WHERE m.user_id = $1`, person).Scan(&tenant, &wallet, &ref); err != nil {
		t.Fatal(err)
	}
	return
}

// credit delivers iswallet's signed event for money into a wallet's own
// account number, from a payer.
func (w *youWorld) credit(t *testing.T, wallet, ref, number, id string, kobo int64, payer string) {
	t.Helper()
	body := []byte(fmt.Sprintf(`{"id":"evt_%s","event_type":"wallet.credit.posted","wallet_id":%q,"occurred_at":%q,"data":{"txn_id":"t-%s",
		"provider_reference":%q,"amount":%d,"amount_credited":%d,"currency":"NGN","counterparty":{"name":%q,"account_number":"0099887766","bank_name":"GTBank"},
		"virtual_account":{"reference":%q,"account_number":%q,"status":"active"}}}`, id, wallet, time.Now().UTC().Format(time.RFC3339), id, id, kobo, kobo, payer, ref, number))
	st, err := iswallettest.Deliver(w.hooks, iswallettest.Event{Body: body, Headers: iswallettest.Sign(youSecret, time.Now(), body)})
	if err != nil || st != 200 {
		t.Fatalf("the credit: %d %v", st, err)
	}
}

// pdfDraws reports whether a PDF draws text, in either of its fonts.
func pdfDraws(t *testing.T, doc []byte, text string) bool {
	t.Helper()
	reg, bld, err := pdf.Fonts()
	if err != nil {
		t.Fatal(err)
	}
	var all strings.Builder
	rest := doc
	for {
		i := bytes.Index(rest, []byte("stream\n"))
		if i < 0 {
			break
		}
		j := bytes.Index(rest[i:], []byte("\nendstream"))
		if j < 0 {
			break
		}
		if r, err := zlib.NewReader(bytes.NewReader(rest[i+len("stream\n") : i+j])); err == nil {
			b, _ := io.ReadAll(r)
			all.Write(b)
		}
		rest = rest[i+j+len("\nendstream"):]
	}
	for _, f := range []*pdf.Font{reg, bld} {
		var hex strings.Builder
		for _, r := range text {
			fmt.Fprintf(&hex, "%04X", f.Glyph(r))
		}
		if strings.Contains(all.String(), hex.String()) {
			return true
		}
	}
	return false
}

// Opening a wallet on You: what it asks; the email and BVN required, sent
// to iswallet once as the person's (client_end_user, person:<id>, their
// names) and kept nowhere; its own account number in their name; a second
// open refused; a money space of the kind personal with no members, named
// after them. A person with no verified phone cannot open one.
func TestYouWalletOpens(t *testing.T) {
	ctx := context.Background()
	w := newYouWorld(t)
	tolu, toluID := w.person(t, "+2348031112201", "dev-tolu")

	before := tolu.must(200, "GET", "/v1/me/wallet", nil)
	if before["wallet"] != nil || before["available"] != true || fmt.Sprint(before["asks"]) != "[email bvn]" || before["withdraw_to"] != nil || before["pay_limit_kobo"] != nil {
		t.Fatalf("before: %v", before)
	}
	if st, e := tolu.do("POST", "/v1/me/wallet", map[string]any{"email": "tolu@ade.test", "bvn": "123"}); st != 400 || e["code"] != "bvn" {
		t.Fatalf("a short BVN: %d %v", st, e)
	}
	if st, e := tolu.do("POST", "/v1/me/wallet", map[string]any{"email": "not an email", "bvn": "22212345678"}); st != 400 || e["code"] != "email" {
		t.Fatalf("no email: %d %v", st, e)
	}
	tolu.must(400, "POST", "/v1/me/wallet", map[string]any{"bvn": "22212345678"})
	if n := w.f.sent("POST /v1/wallets "); n != 0 {
		t.Fatalf("a wallet asked for before the checks: %d", n)
	}
	open := tolu.must(201, "POST", "/v1/me/wallet", map[string]any{"email": "tolu@ade.test", "bvn": "22212345678"})
	wl, _ := open["wallet"].(map[string]any)
	if wl == nil || wl["account_number"] == nil || wl["bank_name"] != "Wema Bank" || wl["account_name"] != "Tolu Ade" || wl["tier"] != "TIER_3" || wl["balance_kobo"] != float64(7000000) ||
		len(open["asks"].([]any)) != 0 {
		t.Fatalf("opened: %v", open)
	}
	// iswallet was asked for a person's wallet, once, with the person's names.
	var made string
	for _, b := range w.f.bodies {
		if strings.HasPrefix(b, "POST /v1/wallets ") {
			made = b
		}
	}
	var sent map[string]any
	_ = json.Unmarshal([]byte(strings.TrimPrefix(made, "POST /v1/wallets ")), &sent)
	if sent["owner_type"] != "client_end_user" || sent["owner_ref"] != "person:"+toluID.String() || sent["email"] != "tolu@ade.test" || sent["bvn"] != "22212345678" ||
		sent["first_name"] != "Tolu" || sent["last_name"] != "Ade" {
		t.Fatalf("the wallet asked for: %s", made)
	}
	// Opened once: asked again, refused, nothing new made.
	if st, e := tolu.do("POST", "/v1/me/wallet", map[string]any{"email": "tolu@ade.test", "bvn": "22212345678"}); st != 409 || e["code"] != "wallet_open" {
		t.Fatalf("opened again: %d %v", st, e)
	}
	if n := w.f.sent("POST /v1/wallets "); n != 1 || w.f.sent("22212345678") != 1 {
		t.Fatalf("wallets made %d, the BVN sent %d times", n, w.f.sent("22212345678"))
	}
	// The BVN and the email are nowhere in Taskiem.
	var leaked int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT (SELECT count(*) FROM audit_log WHERE detail::text LIKE '%22212345678%' OR detail::text LIKE '%tolu@ade.test%')
		+ (SELECT count(*) FROM receive_money WHERE row_to_json(receive_money)::text LIKE '%22212345678%')`).Scan(&leaked); err != nil || leaked != 0 {
		t.Fatalf("the BVN or email kept: %d %v", leaked, err)
	}
	// The money space: personal, the person's name, no members, only Money on.
	space, _, _ := w.space(t, toluID)
	var kind, name string
	var members, on int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT t.kind, t.name, (SELECT count(*) FROM memberships WHERE tenant_id = t.id),
		(SELECT count(*) FROM business_areas WHERE tenant_id = t.id AND enabled) FROM tenants t WHERE t.id = $1`, space).Scan(&kind, &name, &members, &on); err != nil {
		t.Fatal(err)
	}
	if kind != "personal" || name != "Tolu Ade" || members != 0 || on != 1 {
		t.Fatalf("the money space: %s %q, %d members, %d areas on", kind, name, members, on)
	}
	if got := tolu.must(200, "GET", "/v1/me/wallet", nil); fmt.Sprint(got["wallet"]) != fmt.Sprint(wl) {
		t.Fatalf("read again: %v", got)
	}

	// Someone with no verified phone: refused, nothing made.
	owner := w.tenant(t, "Ada Foods", "ada@foods.test")
	if st, e := owner.do("POST", "/v1/me/wallet", map[string]any{"email": "ada@foods.test", "bvn": "22212345679"}); st != 409 || e["code"] != "phone_needed" {
		t.Fatalf("no phone: %d %v", st, e)
	}
	// Without Taskiem's own client, none can be opened.
	w.env.Vault.Platform = nil
	bola, _ := w.person(t, "+2348031112202", "dev-bola")
	if got := bola.must(200, "GET", "/v1/me/wallet", nil); got["available"] != false {
		t.Fatalf("not available: %v", got)
	}
	if st, e := bola.do("POST", "/v1/me/wallet", map[string]any{"email": "bola@x.test", "bvn": "22212345670"}); st != 409 || e["code"] != "not_available" {
		t.Fatalf("not available: %d %v", st, e)
	}
}

// The money space is never a business: not in the switcher or the
// person's businesses, not switched to, never findable, never billed,
// shown as personal to operators. The same person reaches their wallet
// from a business session; another person never reaches it; every
// business route is still refused on You.
func TestYouMoneySpaceIsNeverABusiness(t *testing.T) {
	ctx := context.Background()
	w := newYouWorld(t)
	owner := w.tenant(t, "Ada Foods", "ada@foods.test")
	ada := userID(t, owner)
	biz := tenantOf(t, owner)
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO user_phones (user_id, number) VALUES ($1, '+2348031112210')`, ada); err != nil {
		t.Fatal(err)
	}
	// From the business session: the person's own wallet.
	owner.must(201, "POST", "/v1/me/wallet", map[string]any{"email": "ada@foods.test", "bvn": "22212345678"})
	space, _, _ := w.space(t, ada)
	if got := owner.must(200, "GET", "/v1/me/wallet", nil); got["wallet"] == nil {
		t.Fatalf("the wallet from a business session: %v", got)
	}
	// Not a business of theirs anywhere.
	for _, path := range []string{"/v1/me/businesses", "/v1/me"} {
		out := owner.must(200, "GET", path, nil)
		bs, _ := out["businesses"].([]any)
		if len(bs) != 1 || bs[0].(map[string]any)["id"] != biz || strings.Contains(stringOf(out), space.String()) {
			t.Fatalf("%s lists the money space: %v", path, out)
		}
	}
	if st, _ := owner.do("POST", "/v1/me/switch", map[string]any{"tenant_id": space}); st < 400 {
		t.Fatalf("switched into the money space: %d", st)
	}
	var findable bool
	var billed, sessions int
	var opsKind string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT taskiem_link_findable($1), (SELECT count(*) FROM taskiem_billing_tenants() WHERE tenant_id = $1),
		(SELECT count(*) FROM sessions WHERE tenant_id = $1), (SELECT kind FROM taskiem_ops_tenants($1::text, 1, 0))`, space).Scan(&findable, &billed, &sessions, &opsKind); err != nil {
		t.Fatal(err)
	}
	if findable || billed != 0 || sessions != 0 || opsKind != "personal" {
		t.Fatalf("findable %v, billed %d, sessions %d, operators see %q", findable, billed, sessions, opsKind)
	}
	if n, err := w.env.DB.Admin.Exec(ctx, `UPDATE link_settings SET findable = true WHERE tenant_id = $1`, space); err == nil && n.RowsAffected() > 0 {
		t.Fatal("the money space has link settings")
	}
	// The business's own money log is the business's; the person's is theirs.
	if list := owner.must(200, "GET", "/v1/money/entries?movements=true", nil); strings.Contains(stringOf(list), space.String()) {
		t.Fatalf("the business sees the money space: %v", list)
	}

	// Another person reaches only their own.
	tolu, toluID := w.person(t, "+2348031112211", "dev-tolu")
	if got := tolu.must(200, "GET", "/v1/me/wallet", nil); got["wallet"] != nil {
		t.Fatalf("another person's wallet: %v", got)
	}
	for _, path := range []string{"/v1/me/transactions", "/v1/me/statement?format=pdf"} {
		if st, e := tolu.do("GET", path, nil); st != 409 || e["code"] != "no_wallet" {
			t.Fatalf("%s with no wallet: %d %v", path, st, e)
		}
	}
	if st, _ := tolu.do("GET", "/v1/me/transactions/"+uuid.NewString(), nil); st != 409 {
		t.Fatalf("a movement with no wallet: %d", st)
	}
	var made int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM money_spaces WHERE user_id = $1`, toluID).Scan(&made); err != nil || made != 0 {
		t.Fatalf("a money space made by reading: %d %v", made, err)
	}
	// Every business route is still refused on You.
	for _, r := range [][2]string{{"GET", "/v1/workflows"}, {"GET", "/v1/money/entries"}, {"GET", "/v1/receive-money/balance"}, {"POST", "/v1/receive-money/withdraw"},
		{"GET", "/v1/settings/receive-money"}, {"GET", "/v1/payments"}, {"GET", "/v1/bills/billers"}, {"GET", "/v1/settings/areas"}} {
		var body any
		if r[0] == "POST" {
			body = map[string]any{"amount_kobo": 100_000}
		}
		if st, e := tolu.do(r[0], r[1], body); st != 403 || e["personal_only"] != true {
			t.Fatalf("%s %s on You: %d %v", r[0], r[1], st, e)
		}
	}
	// An API key of the business never reaches the person's wallet.
	key := keyFor(t, owner, "", "invoice.read")
	if st, _ := key.do("GET", "/v1/me/wallet", nil); st != 403 {
		t.Fatalf("a key: %d", st)
	}
}

// Money in: a deposit to the person's wallet number is routed to their
// money space by the wallet, is in their transactions (who paid masked,
// theirs to reveal) and their statement (in their name), and is pushed
// to their devices once: "₦20,000 came in from Chidi Okeke".
func TestYouMoneyIn(t *testing.T) {
	ctx := context.Background()
	w := newYouWorld(t)
	w.srv.Push = pushSender(t)
	w.srv.Push.Validate = func(string) error { return nil }
	svc := newPushService(t)
	tolu, toluID := w.person(t, "+2348031112221", "dev-tolu")
	br := newPushBrowser(t)
	tolu.must(200, "PUT", "/v1/me/push", map[string]any{"endpoint": svc.srv.URL + "/tolu", "keys": map[string]any{"p256dh": br.p256dh, "auth": br.au}})
	open := tolu.must(201, "POST", "/v1/me/wallet", map[string]any{"email": "tolu@ade.test", "bvn": "22212345678"})
	number := open["wallet"].(map[string]any)["account_number"].(string)
	space, wallet, ref := w.space(t, toluID)
	// A business with a wallet too: the deposit is the person's alone.
	ada := w.tenant(t, "Ada Foods", "ada@foods.test")
	ada.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "ada@foods.test", "bvn": "22212345671"})

	w.credit(t, wallet, ref, number, "c1", 2_000_000, "Chidi Okeke")
	var where string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT string_agg(t.kind || ' ' || e.amount_kobo, ';') FROM money_entries e JOIN tenants t ON t.id = e.tenant_id
		WHERE e.credit_id = 'c1'`).Scan(&where); err != nil || where != "personal 2000000" {
		t.Fatalf("the deposit landed in: %q %v", where, err)
	}
	if t2 := ada.must(200, "GET", "/v1/money/entries?movements=true", nil); len(t2["entries"].([]any)) != 0 {
		t.Fatalf("the business sees it: %v", t2)
	}
	// The matcher left it for a person, as it does a business's: on You
	// nothing waits to be matched, and nothing is "not counted yet".
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO money_match_state (entry_id, tenant_id, state) SELECT id, tenant_id, 'unmatched' FROM money_entries WHERE credit_id = 'c1'
		ON CONFLICT (entry_id) DO UPDATE SET state = 'unmatched'`); err != nil {
		t.Fatal(err)
	}
	list := tolu.must(200, "GET", "/v1/me/transactions?channel=paystack/main&matched=yes", nil)
	es := list["entries"].([]any)
	if m := es[0].(map[string]any); m["to_match"] != false || m["left_kobo"] != nil {
		t.Fatalf("a person's own money to match: %v", m)
	}
	if len(es) != 1 || es[0].(map[string]any)["direction"] != "in" || es[0].(map[string]any)["amount_kobo"] != float64(2_000_000) || list["totals"] == nil {
		t.Fatalf("transactions: %v", list)
	}
	id := es[0].(map[string]any)["id"].(string)
	one := tolu.must(200, "GET", "/v1/me/transactions/"+id, nil)
	if e := one["entry"].(map[string]any); one["payer"] != "C•••" || e["to_match"] != false || e["left_kobo"] != nil {
		t.Fatalf("a movement: %v", one)
	}
	if one = tolu.must(200, "GET", "/v1/me/transactions/"+id+"?reveal=true", nil); one["payer"] != "Chidi Okeke" {
		t.Fatalf("revealed: %v", one)
	}
	// Told once, on the person's devices.
	if n, err := w.srv.TellMoneyIn(ctx); err != nil || n != 1 {
		t.Fatalf("told: %d %v", n, err)
	}
	pushSettle(t, w.srv)
	if svc.count("/tolu") != 1 {
		t.Fatalf("pushes: %d", svc.count("/tolu"))
	}
	p := br.decrypt(t, svc.bodies["/tolu"][0])
	if p.Kind != push.KindYou || p.Body != "₦20,000 came in from Chidi Okeke" || p.Link != "/you/wallet" {
		t.Fatalf("the push: %+v", p)
	}
	// The same deposit heard again (iswallet's retry): told no more.
	w.credit(t, wallet, ref, number, "c1", 2_000_000, "Chidi Okeke")
	if n, err := w.srv.TellMoneyIn(ctx); err != nil || n != 0 {
		t.Fatalf("told again: %d %v", n, err)
	}
	pushSettle(t, w.srv)
	if svc.count("/tolu") != 1 {
		t.Fatalf("pushed again: %d", svc.count("/tolu"))
	}

	// The account is not deleted while the wallet holds money.
	if st, e := tolu.do("POST", "/v1/me/delete/start", nil); st != 409 || e["wallet_money"] != true {
		t.Fatalf("deleting with money in the wallet: %d %v", st, e)
	}
	// The statement: the person's name on it, not a business's.
	day := time.Now().In(time.FixedZone("WAT", 3600)).Format("2006-01-02")
	st, hdr, body := tolu.rawGet(t, "/v1/me/statement?format=pdf&from="+day+"&to="+day)
	if st != 200 || hdr.Get("Content-Type") != "application/pdf" || !pdfDraws(t, []byte(body), "Tolu Ade") || pdfDraws(t, []byte(body), "My business") {
		t.Fatalf("the statement: %d %v", st, hdr)
	}
	st, _, csv := tolu.rawGet(t, "/v1/me/statement?from="+day+"&to="+day)
	if st != 200 || !strings.Contains(csv, "20000.00") && !strings.Contains(csv, "20,000") {
		t.Fatalf("the CSV: %d %q", st, csv)
	}
	if n := auditCount(t, w.world, space.String(), "money.export"); n != 2 {
		t.Fatalf("exports audited: %d", n)
	}
}

// Withdrawing on You: only to the person's own bank account, named by
// the bank; confirmed with the PIN within its caps (shared with paying in
// every business) or a passkey; the wallet's tier and the person's own
// daily limit hold; once per key; no approval in its workflow.
func TestYouWithdraw(t *testing.T) {
	ctx := context.Background()
	w := newYouWorld(t)
	tolu, toluID := w.person(t, "+2348031112231", "dev-tolu")
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 100_000}); st != 409 || e["code"] != "no_wallet" {
		t.Fatalf("no wallet: %d %v", st, e)
	}
	tolu.must(201, "POST", "/v1/me/wallet", map[string]any{"email": "tolu@ade.test", "bvn": "22212345678"})
	space, _, _ := w.space(t, toluID)
	w.f.available, w.f.total = 100_000_000, 100_000_000
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 100_000}); st != 409 || e["code"] != "no_bank_account" {
		t.Fatalf("no bank account: %d %v", st, e)
	}
	// Typed with no bank code: kept, but not for withdrawals.
	typed := tolu.must(200, "PUT", "/v1/me/payout-account", map[string]any{"bank": "GTBank", "account_number": "0123456789", "account_name": "Tolu Ade"})
	if typed["checked"] != false {
		t.Fatalf("typed: %v", typed)
	}
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 100_000}); st != 409 || e["code"] != "bank_account_unchecked" ||
		!strings.Contains(fmt.Sprint(e["error"]), "choose your bank again") {
		t.Fatalf("an unchecked account: %d %v", st, e)
	}
	if to := tolu.must(200, "GET", "/v1/me/wallet", nil)["withdraw_to"].(map[string]any); to["checked"] != false {
		t.Fatalf("the unchecked account on the wallet: %v", to)
	}
	if b := tolu.must(200, "GET", "/v1/me/wallet/banks", nil); len(b["banks"].([]any)) != 1 {
		t.Fatalf("banks: %v", b)
	}
	if st, e := tolu.do("PUT", "/v1/me/payout-account", map[string]any{"bank": "GTBank", "bank_code": "058", "account_number": "0000000000", "account_name": ""}); st != 400 || e["code"] != "no_such_account" {
		t.Fatalf("no such account: %d %v", st, e)
	}
	w.f.names["0123456789"] = "ADE TOLU"
	acct := tolu.must(200, "PUT", "/v1/me/payout-account", map[string]any{"bank": "GTBank", "bank_code": "058", "account_number": "0123456789", "account_name": "Someone Else"})
	if a := acct["account"].(map[string]any); acct["checked"] != true || a["account_name"] != "ADE TOLU" || a["bank_code"] != "058" {
		t.Fatalf("checked: %v", acct)
	}
	if got := tolu.must(200, "GET", "/v1/me/payout-account", nil); got["checked"] != true {
		t.Fatalf("read back: %v", got)
	}
	if to := tolu.must(200, "GET", "/v1/me/wallet", nil)["withdraw_to"].(map[string]any); to["checked"] != true || to["account_number"] != "0123456789" {
		t.Fatalf("the wallet's bank account: %v", to)
	}

	// Confirmed by the person: the ways they have, the PIN's caps.
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 1_500_000}); st != 403 || e["step_up"] != "required" || len(e["methods"].([]any)) != 0 {
		t.Fatalf("no way to confirm: %d %v", st, e)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `SELECT taskiem_wa_pin_set($1, $2)`, toluID, pinHash("4829")); err != nil {
		t.Fatal(err)
	}
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 1_500_000}); st != 403 || fmt.Sprint(e["methods"]) != "[pin]" ||
		e["operation"] != "you.withdraw" || e["pin_limit_kobo"] != float64(10_000_000) {
		t.Fatalf("the ways with a PIN: %d %v", st, e)
	}
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 1_500_000, "pin": "1111"}); st != 403 || e["code"] != "pin_wrong" {
		t.Fatalf("a wrong PIN: %d %v", st, e)
	}
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 15_000_000, "pin": "4829"}); st != 403 || e["code"] != "pin_limit" {
		t.Fatalf("over the PIN's limit a time: %d %v", st, e)
	}
	// The person's own daily limit.
	if st, e := tolu.do("PUT", "/v1/me/pay-limit", map[string]any{"daily_limit_kobo": 50}); st != 400 || e["code"] != "amount" {
		t.Fatalf("a limit under ₦1: %d %v", st, e)
	}
	if l := tolu.must(200, "PUT", "/v1/me/pay-limit", map[string]any{"daily_limit_kobo": 1_000_000}); l["daily_limit_kobo"] != float64(1_000_000) {
		t.Fatalf("the limit: %v", l)
	}
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 1_500_000, "pin": "4829"}); st != 409 || e["code"] != "over_daily_limit" {
		t.Fatalf("over the daily limit: %d %v", st, e)
	}
	// Taking it away is raising it: the PIN first.
	if st, e := tolu.do("PUT", "/v1/me/pay-limit", map[string]any{"daily_limit_kobo": nil}); st != 403 || e["code"] != "step_up" || e["operation"] != "you.pay_limit" {
		t.Fatalf("a limit taken away with no proof: %d %v", st, e)
	}
	tolu.must(200, "PUT", "/v1/me/pay-limit", map[string]any{"daily_limit_kobo": nil, "pin": "4829"})

	// Withdrawn, once per key.
	run := tolu.must(201, "POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 1_500_000, "pin": "4829"}, "Idempotency-Key", "wd-1")
	same := tolu.must(200, "POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 1_500_000, "pin": "4829"}, "Idempotency-Key", "wd-1")
	if run["run_id"] != same["run_id"] || run["to"].(map[string]any)["account_name"] != "ADE TOLU" || run["amount_kobo"] != float64(1_500_000) {
		t.Fatalf("withdrawn: %v %v", run, same)
	}
	var def, input string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT v.definition::text, e.payload::text FROM runs r JOIN workflow_versions v ON v.workflow_id = r.workflow_id AND v.version = r.version
		JOIN run_events e ON e.run_id = r.id AND e.type = 'RunStarted' WHERE r.id = $1 AND r.tenant_id = $2`, run["run_id"], space).Scan(&def, &input); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(def, `"0123456789"`) || !strings.Contains(def, `"058"`) || strings.Contains(def, "approval") || strings.Contains(def, "notify@1") ||
		strings.Contains(def, "trigger.body.account_number") || !strings.Contains(input, `"amount_naira": 15000`) {
		t.Fatalf("the withdrawal's workflow and input: %s %s", def, input)
	}
	if l := tolu.must(200, "GET", "/v1/me/pay-limit", nil); l["spent_today_kobo"] != float64(1_500_000) || l["daily_limit_kobo"] != nil {
		t.Fatalf("spent today: %v", l)
	}
	// The PIN's day is shared with paying in a business: ₦170,000 paid by
	// PIN there leaves ₦15,000 of the ₦200,000 here.
	biz := w.tenant(t, "Ada Foods", "ada@foods.test")
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO payments (id, tenant_id, payee_title, bank_name, bank_code, account_sealed, last4, amount_kobo, purpose, prepared_by,
		status, confirmed_with, confirmed_by, confirmed_at) VALUES ($1, $2, 'Musa', 'GTBank', '058', '{"$pii": "x"}', '6789', 17000000, 'other', $3, 'paid', 'pin', $3, now())`,
		uuid.New(), tenantOf(t, biz), toluID.String()); err != nil {
		t.Fatal(err)
	}
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 2_000_000, "pin": "4829"}); st != 403 || e["code"] != "pin_limit" ||
		!strings.Contains(fmt.Sprint(e["error"]), "₦15,000 left today") {
		t.Fatalf("the PIN's day across You and a business: %d %v", st, e)
	}
	// The wallet's tier: TIER_1 moves ₦50,000 a time.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE receive_money SET tier = 'TIER_1' WHERE tenant_id = $1`, space); err != nil {
		t.Fatal(err)
	}
	if lim := tolu.must(200, "GET", "/v1/me/wallet", nil)["wallet"].(map[string]any)["limits"].(map[string]any); lim["payment_kobo"] != float64(5_000_000) {
		t.Fatalf("the tier's limits: %v", lim)
	}
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 6_000_000, "pin": "4829"}); st != 409 || e["code"] != "tier_limit" {
		t.Fatalf("over the tier: %d %v", st, e)
	}
	// Asked again with its key it started nothing more.
	if n := auditCount(t, w.world, space.String(), "you.withdraw"); n != 1 {
		t.Fatalf("withdrawals audited: %d", n)
	}
}

// The PIN and the fingerprint's phones are the person's on You too; a
// business session of a person with a passkey withdraws from their own
// wallet with it, beyond the PIN's caps.
func TestYouPinFingerprintAndPasskey(t *testing.T) {
	ctx := context.Background()
	w := newYouWorld(t)
	tolu, _ := w.person(t, "+2348031112241", "dev-tolu")
	tolu.must(200, "GET", "/v1/me/pin", nil)
	if fp := tolu.must(200, "GET", "/v1/me/fingerprint", nil); fp["devices"] == nil {
		t.Fatalf("fingerprint on You: %v", fp)
	}
	if st, _ := tolu.do("DELETE", "/v1/me/fingerprint/"+uuid.NewString(), nil); st == 403 {
		t.Fatal("removing a fingerprint phone refused on You")
	}

	owner := w.tenant(t, "Ada Foods", "ada@foods.test")
	ada := userID(t, owner)
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO user_phones (user_id, number) VALUES ($1, '+2348031112242')`, ada); err != nil {
		t.Fatal(err)
	}
	key := addPasskey(t, owner, "Phone")
	owner.must(201, "POST", "/v1/me/wallet", map[string]any{"email": "ada@foods.test", "bvn": "22212345678"})
	w.f.names["0123456789"], w.f.available, w.f.total = "OWNER ADA", 30_000_000, 30_000_000
	owner.must(200, "PUT", "/v1/me/payout-account", map[string]any{"bank": "GTBank", "bank_code": "058", "account_number": "0123456789", "account_name": ""})
	if st, e := owner.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 25_000_000}); st != 403 || fmt.Sprint(e["methods"]) != "[passkey]" {
		t.Fatalf("the ways: %d %v", st, e)
	}
	ch := challengeFrom(t, owner.must(200, "POST", "/v1/me/wallet/step-up/options", nil))
	out := owner.must(201, "POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 25_000_000, "passkey": key.Assert(ch).JSON()})
	if out["run_id"] == nil {
		t.Fatalf("by passkey: %v", out)
	}
	// A passkey asked for something else does not confirm it.
	other := stepUp(t, owner, key, "account.reauth", "x")
	if st, _ := owner.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 100_000, "passkey": other}); st != 403 {
		t.Fatalf("another passkey: %d", st)
	}
}
