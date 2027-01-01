package api_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/connectors/iswallet"
	"github.com/israel-duff/taskiem/connectors/iswallet/iswallettest"
	"github.com/israel-duff/taskiem/connectors/notify"
	payconn "github.com/israel-duff/taskiem/connectors/payments"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/ingest"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/engine/webauthn"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// youPayWorld is a Taskiem whose own iswallet client (test mode) is the
// fake iswallet, people signing in by phone on their own side: money
// on You, paying (docs/spec/personal-money.md, phase 2).
type youPayWorld struct {
	*world
	sms   *fakeSMS
	sv    *iswallettest.Server
	hooks string
}

func newYouPayWorld(t *testing.T) *youPayWorld {
	t.Helper()
	w, sms := phoneWorld(t)
	w.srv.ChatSigner, w.srv.PublicURL = whatsapp.Signer{Key: waKey}, waPublicURL
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	sv, srv := iswallettest.Start(t)
	sv.Secret = billsSecret
	sv.Names = map[string]string{}
	for _, c := range []*connector.Connector{iswallet.New(iswallet.Options{BaseURL: srv.URL, TestURL: srv.URL, LiveURL: srv.URL}), payconn.New(w.srv.PaymentsOps()), notify.New(&notify.Late{})} {
		if err := w.env.Registry.Register(c); err != nil {
			t.Fatal(err)
		}
	}
	w.env.Vault.Platform = secrets.PlatformClients{"iswallet": {"test": {"api_key": "isw_platform_test", "shared_client": "true"}}}
	w.srv.AccountRails = &invoicing.RegistryRails{Pool: w.env.DB.App, Registry: w.env.Registry, Vault: w.env.Vault, Guard: w.env.Egress}
	w.env.Store.MoneyLog = &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.env.Store.PayoutSent = &links.Payments{Pool: w.env.DB.App}
	h := &ingest.Handler{Store: w.env.Store, Secrets: w.env.Vault, Connections: w.env.Vault, Registry: w.env.Registry,
		MoneyLog: &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault},
		Platform: map[string]ingest.Platform{"iswallet": {WebhookSecrets: map[string]string{"test": billsSecret}}}}
	mux := http.NewServeMux()
	mux.Handle("/hooks/", http.StripPrefix("/hooks", h))
	edge := httptest.NewServer(mux)
	t.Cleanup(edge.Close)
	return &youPayWorld{world: w, sms: sms, sv: sv, hooks: edge.URL + "/hooks/platform/iswallet@1?mode=test"}
}

// person signs a new person in by phone on their own side, with a wallet
// opened; their money space and wallet.
func (w *youPayWorld) person(t *testing.T, number string) (*client, uuid.UUID, uuid.UUID, string) {
	t.Helper()
	c, _ := phoneIn(t, w.world, w.sms, number, appDevice(uuid.NewSHA1(uuid.NameSpaceOID, []byte(number)).String()))
	id := userID(t, c)
	c.must(201, "POST", "/v1/me/wallet", map[string]any{"email": strings.TrimPrefix(number, "+") + "@you.test", "bvn": "22212345678"})
	space, wallet := w.space(t, id)
	return c, id, space, wallet
}

// space is a person's money space and its wallet.
func (w *youPayWorld) space(t *testing.T, person uuid.UUID) (uuid.UUID, string) {
	t.Helper()
	var space uuid.UUID
	var wallet string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT m.tenant_id, COALESCE(r.wallet_id, '') FROM money_spaces m
		LEFT JOIN receive_money r ON r.tenant_id = m.tenant_id WHERE m.user_id = $1`, person).Scan(&space, &wallet); err != nil {
		t.Fatal(err)
	}
	return space, wallet
}

// number is a wallet's own account number.
func (w *youPayWorld) number(t *testing.T, tenant uuid.UUID) string {
	t.Helper()
	var n string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT account_number FROM receive_money WHERE tenant_id = $1`, tenant).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// pin sets a person's PIN.
func (w *youPayWorld) pin(t *testing.T, person uuid.UUID) {
	t.Helper()
	if _, err := w.env.DB.Admin.Exec(context.Background(), `SELECT taskiem_wa_pin_set($1, $2)`, person, pinHash(fpPin)); err != nil {
		t.Fatal(err)
	}
}

// paid confirms a payment on You with the PIN, runs it and answers it.
func (w *youPayWorld) paid(t *testing.T, c *client, id string) map[string]any {
	t.Helper()
	c.must(202, "POST", "/v1/me/payments/"+id+"/confirm", map[string]any{"pin": fpPin})
	w.env.Drain(t)
	return c.must(200, "GET", "/v1/me/payments/"+id, nil)["payment"].(map[string]any)
}

func (w *youPayWorld) count(t *testing.T, q string, args ...any) int {
	t.Helper()
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Send on You (docs/spec/personal-money.md §5, §6): before the wallet,
// no_wallet; to a saved account of the person's own (Mine), once per key;
// confirmed with the PIN, paid from the wallet; asked again, the payment
// as it stands; the receipt in the person's name with its link; to an
// account number, its name checked; cancelled; failed with the wallet's
// limit in plain words, and tried again; a business's payees refused.
func TestYouSend(t *testing.T) {
	ctx := context.Background()
	w := newYouPayWorld(t)
	anon, _ := phoneIn(t, w.world, w.sms, "+2348031119001", appDevice(uuid.NewString()))
	if st, e := anon.do("POST", "/v1/me/payments", map[string]any{"account_number": "0123456789", "bank_name": "GTBank", "amount_kobo": 100_000}); st != 409 || e["code"] != "no_wallet" {
		t.Fatalf("before a wallet: %d %v", st, e)
	}
	tolu, toluID, space, wallet := w.person(t, "+2348031119002")
	w.pin(t, toluID)
	if st, e := tolu.do("GET", "/v1/payments", nil); st != 403 || e["personal_only"] != true {
		t.Fatalf("a business's payments on You: %d %v", st, e)
	}
	// Balance: the person's wallet.
	if b := tolu.must(200, "GET", "/v1/me/payments/balance", nil); b["available_kobo"] != float64(50_000_000) || b["wallet"] != true ||
		b["add_money"].(map[string]any)["account_number"] != w.number(t, space) {
		t.Fatalf("the balance: %v", b)
	}
	// A saved account of their own (Mine).
	ade := fitting(t, "058", "012345678")
	w.sv.Names[ade] = "ADEYEMI BELLO"
	tolu.must(201, "POST", "/v1/me/saved", map[string]any{"name": "adeyemi", "title": "Adeyemi", "bank_name": "GTBank", "account_number": ade})
	body := map[string]any{"payee": "adeyemi", "amount_kobo": 2_000_000, "purpose": "other", "purpose_note": "baby snacks"}
	x := tolu.must(201, "POST", "/v1/me/payments", body, "Idempotency-Key", "pay-1")["payment"].(map[string]any)
	id := x["id"].(string)
	if x["status"] != "prepared" || x["payee"] != "Adeyemi" || x["needs_ok"] != "" || x["may_tell"] != false || x["route"] != "bank" || x["balance_kobo"] != float64(50_000_000) {
		t.Fatalf("prepared: %v", x)
	}
	// The same request with its key: the same payment; another, refused.
	if again := tolu.must(200, "POST", "/v1/me/payments", body, "Idempotency-Key", "pay-1")["payment"].(map[string]any); again["id"] != id {
		t.Fatalf("asked again: %v", again)
	}
	if st, e := tolu.do("POST", "/v1/me/payments", map[string]any{"payee": "adeyemi", "amount_kobo": 3_000_000}, "Idempotency-Key", "pay-1"); st != 409 || e["code"] != "key_reused" ||
		!strings.Contains(fmt.Sprint(e["error"]), "₦20,000") {
		t.Fatalf("another request with the key: %d %v", st, e)
	}
	if n := w.count(t, `SELECT count(*) FROM payments WHERE tenant_id = $1`, space); n != 1 {
		t.Fatalf("payments made: %d", n)
	}
	// A business's payees are not You's.
	for _, b := range []map[string]any{{"rider_id": uuid.NewString(), "amount_kobo": 1000}, {"staff_id": uuid.NewString(), "amount_kobo": 1000},
		{"account_number": ade, "bank_name": "GTBank", "amount_kobo": 1000, "order_reference": "P-1"}} {
		if st, e := tolu.do("POST", "/v1/me/payments", b); st != 400 || e["code"] != "payee" {
			t.Fatalf("a business's payee: %d %v", st, e)
		}
	}
	// Confirmed with the PIN: no owner's OK, paid from the wallet.
	got := w.paid(t, tolu, id)
	if got["status"] != "paid" || got["confirmed_by"] != toluID.String() {
		t.Fatalf("paid: %v", got)
	}
	if outs := w.sv.Outflows(); len(outs) != 1 || outs[0].WalletID != wallet || outs[0].AccountNumber != ade || outs[0].AmountKobo != 2_000_000 {
		t.Fatalf("the payout: %+v", outs)
	}
	// Confirmed again: as it stands, nothing sent again.
	if again := tolu.must(200, "POST", "/v1/me/payments/"+id+"/confirm", map[string]any{"pin": fpPin}); again["already"] != true || again["payment"].(map[string]any)["status"] != "paid" {
		t.Fatalf("confirmed again: %v", again)
	}
	if len(w.sv.Outflows()) != 1 {
		t.Fatal("paid twice")
	}
	// The receipt: the person's name, with its link for Adeyemi.
	rc := tolu.must(200, "GET", "/v1/me/payments/"+id+"/receipt", nil)
	if r := rc["receipt"].(map[string]any); r["business"] != "Tolu Ade" || r["payee"] != "ADEYEMI BELLO" && r["payee"] != "Adeyemi" || rc["url"] == "" {
		t.Fatalf("the receipt: %v", rc)
	}
	link := rc["url"].(string)
	res, err := http.Get(w.base + link[strings.Index(link, "/v1/"):])
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "application/pdf" {
		t.Fatalf("the receipt's link: %d", res.StatusCode)
	}
	if pdf := tolu.raw(t, "GET", "/v1/me/payments/"+id+"/receipt/pdf"); !pdfDraws(t, []byte(pdf), "Tolu Ade") {
		t.Fatal("the PDF names no payer")
	}
	tolu.must(201, "POST", "/v1/me/payments/"+id+"/share", map[string]any{"where": "taskiem"})
	// The diary line and the receipt are in the person's Taskiem chat on You.
	kinds := map[string]bool{}
	for _, m := range tolu.must(200, "GET", "/v1/me/taskiem-chat", nil)["messages"].([]any) {
		if mm := m.(map[string]any); mm["payment"] == id {
			kinds[mm["kind"].(string)] = true
		}
	}
	if !kinds["diary"] || !kinds["receipt"] {
		t.Fatalf("in the chat on You: %v", kinds)
	}

	// An account number: its name checked with the bank.
	chidi := fitting(t, "044", "076543210")
	w.sv.Names[chidi] = "CHIDI OKEKE"
	raw := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"account_number": chidi, "bank_name": "Access Bank", "amount_kobo": 500_000, "purpose": "other"})["payment"].(map[string]any)
	if raw["account_name"] != "CHIDI OKEKE" || raw["first_payment"] != true || raw["personal"] != false {
		t.Fatalf("an account number: %v", raw)
	}
	if st, e := tolu.do("POST", "/v1/me/payments", map[string]any{"account_number": "0000000000", "bank_name": "Access Bank", "amount_kobo": 500_000}); st != 400 || e["code"] != "no_account" {
		t.Fatalf("no such account: %d %v", st, e)
	}
	// OPay as the chat reads it ("Send 3k to Opay 9037583643": OPay
	// Digital Services Limited) and as typed, paid though iswallet lists it
	// as "OPay", 999992: once refused as a bank the wallet does not pay to.
	for _, bank := range []string{"OPay Digital Services Limited", "Opay"} {
		o := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"account_number": "9037583643", "bank_name": bank, "amount_kobo": 300_000, "purpose": "other"})["payment"].(map[string]any)
		tolu.must(200, "POST", "/v1/me/payments/"+o["id"].(string)+"/cancel", nil)
	}
	// Cancelled.
	if c := tolu.must(200, "POST", "/v1/me/payments/"+raw["id"].(string)+"/cancel", nil)["payment"].(map[string]any); c["status"] != "cancelled" {
		t.Fatalf("cancelled: %v", c)
	}
	// The wallet's limit for today reached at iswallet: failed, in the
	// person's words; tried again.
	fail := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"account_number": chidi, "bank_name": "Access Bank", "amount_kobo": 300_000})["payment"].(map[string]any)
	w.sv.RefuseNextPayout("LIMIT_EXCEEDED")
	if f := w.paid(t, tolu, fail["id"].(string)); f["status"] != "failed" || !strings.Contains(fmt.Sprint(f["reason"]), "Your wallet's limit for today is reached") {
		t.Fatalf("failed: %v", f)
	}
	ag := tolu.must(201, "POST", "/v1/me/payments/"+fail["id"].(string)+"/again", nil)["payment"].(map[string]any)
	if ag["status"] != "prepared" || ag["amount_kobo"] != float64(300_000) || ag["id"] == fail["id"] {
		t.Fatalf("again: %v", ag)
	}
	if p := w.paid(t, tolu, ag["id"].(string)); p["status"] != "paid" {
		t.Fatalf("paid again: %v", p)
	}
	// Nothing of it in any business, nobody told on a chat app.
	if n := w.count(t, `SELECT count(*) FROM whatsapp_outbox WHERE tenant_id = $1`, space); n != 0 {
		t.Fatalf("told on a chat app: %d", n)
	}
	if n := w.count(t, `SELECT count(*) FROM payments p JOIN tenants t ON t.id = p.tenant_id WHERE p.prepared_by = $1 AND t.kind <> 'personal'`, toluID.String()); n != 0 {
		t.Fatalf("payments in a business: %d", n)
	}
	_ = ctx
}

// Confirming on You, and the limits (§6): the fingerprint within its
// caps, a passkey from a business session for the person's own wallet;
// the PIN's day shared with paying in every business; the person's own
// daily limit and the wallet's tier counting payments, bills and
// withdrawals together, said as it is prepared and again as it is
// confirmed; a withdrawal confirmed by fingerprint too, counted in the
// fingerprint's day.
func TestYouConfirmAndLimits(t *testing.T) {
	ctx := context.Background()
	w := newYouPayWorld(t)
	tolu, toluID, space, toluWallet := w.person(t, "+2348031119011")
	w.pin(t, toluID)
	w.sv.SetBalance(toluWallet, 200_000_000)
	chidi := fitting(t, "044", "076543211")
	w.sv.Names[chidi] = "CHIDI OKEKE"
	prep := func(c *client, kobo int64) string {
		t.Helper()
		return c.must(201, "POST", "/v1/me/payments", map[string]any{"account_number": chidi, "bank_name": "Access Bank", "amount_kobo": kobo})["payment"].(map[string]any)["id"].(string)
	}

	// The fingerprint, turned on with the PIN: a challenge for the payment,
	// signed by the phone; ₦500,000 a time at most.
	k := newPhoneKey(t)
	keyID := tolu.must(201, "POST", "/v1/me/fingerprint", k.body(t, map[string]any{"pin": fpPin}))["device"].(map[string]any)["id"].(string)
	id := prep(tolu, 2_000_000)
	c := tolu.must(200, "POST", "/v1/me/payments/"+id+"/fingerprint", map[string]any{"key_id": keyID})
	words := c["challenge"].(string)
	if !strings.Contains(words, id) || c["limit_kobo"] != float64(50_000_000) {
		t.Fatalf("the challenge: %v", c)
	}
	if st, e := tolu.do("POST", "/v1/me/payments/"+id+"/fingerprint/confirm", map[string]any{"key_id": keyID, "challenge": words, "signature": k.sign(t, words)}); st != 202 ||
		e["payment"].(map[string]any)["status"] != "sending" {
		t.Fatalf("by fingerprint: %d %v", st, e)
	}
	w.env.Drain(t)
	big := prep(tolu, 60_000_000)
	if st, e := tolu.do("POST", "/v1/me/payments/"+big+"/fingerprint", map[string]any{"key_id": keyID}); st != 403 || e["code"] != "fingerprint_limit" {
		t.Fatalf("over the fingerprint's cap: %d %v", st, e)
	}
	// Over the PIN's ₦100,000: the passkey only (step_up lists no pin).
	if st, e := tolu.do("POST", "/v1/me/payments/"+big+"/confirm", map[string]any{"pin": fpPin}); st != 403 || e["code"] != "pin_limit" {
		t.Fatalf("over the PIN's cap: %d %v", st, e)
	}
	tolu.must(200, "POST", "/v1/me/payments/"+big+"/cancel", nil)

	// The PIN's day across You and a business: ₦170,000 paid by PIN in a
	// business leaves ₦30,000 here.
	biz := w.tenant(t, "Ada Foods", "ada@youpay.test")
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO payments (id, tenant_id, payee_title, bank_name, bank_code, account_sealed, last4, amount_kobo, purpose, prepared_by,
		status, confirmed_with, confirmed_by, confirmed_at) VALUES ($1, $2, 'Musa', 'GTBank', '058', '{"$pii": "x"}', '6789', 17000000, 'other', $3, 'paid', 'pin', $3, now())`,
		uuid.New(), tenantOf(t, biz), toluID.String()); err != nil {
		t.Fatal(err)
	}
	over := prep(tolu, 4_000_000)
	if st, e := tolu.do("POST", "/v1/me/payments/"+over+"/confirm", map[string]any{"pin": fpPin}); st != 403 || e["code"] != "pin_limit" ||
		!strings.Contains(fmt.Sprint(e["error"]), "₦30,000 left today") {
		t.Fatalf("the PIN's day: %d %v", st, e)
	}
	if st, e := tolu.do("POST", "/v1/me/payments/"+over+"/confirm", map[string]any{}); st != 403 || e["step_up"] != "required" || e["pin_why"] != "pin_limit" {
		t.Fatalf("the ways for it: %d %v", st, e)
	}
	tolu.must(200, "POST", "/v1/me/payments/"+over+"/cancel", nil)

	// A purchase and a withdrawal count with payments: ₦20,000 paid, ₦5,000
	// of airtime, ₦10,000 withdrawn.
	air := tolu.must(201, "POST", "/v1/me/bills/purchases", map[string]any{"category": "airtime", "provider": "MTN", "customer": "08031234567", "amount_kobo": 500_000})["payment"].(map[string]any)
	if p := w.paid(t, tolu, air["id"].(string)); p["status"] != "paid" {
		t.Fatalf("airtime: %v", p)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO money_space_spends (tenant_id, key, user_id, kind, amount_kobo, confirmed_with, run_id)
		VALUES ($1, 'withdraw:w-1', $2, 'withdraw', 1000000, 'passkey', gen_random_uuid())`, space, toluID); err != nil {
		t.Fatal(err)
	}
	if l := tolu.must(200, "GET", "/v1/me/pay-limit", nil); l["spent_today_kobo"] != float64(3_500_000) {
		t.Fatalf("spent today: %v", l)
	}
	// The person's own limit: ₦40,000 a day leaves ₦5,000.
	tolu.must(200, "PUT", "/v1/me/pay-limit", map[string]any{"daily_limit_kobo": 4_000_000})
	if st, e := tolu.do("POST", "/v1/me/payments", map[string]any{"account_number": chidi, "bank_name": "Access Bank", "amount_kobo": 600_000}); st != 409 ||
		e["code"] != "over_daily_limit" || !strings.Contains(fmt.Sprint(e["error"]), "₦5,000 left today") {
		t.Fatalf("over the own limit: %d %v", st, e)
	}
	if st, e := tolu.do("POST", "/v1/me/bills/purchases", map[string]any{"category": "airtime", "provider": "MTN", "customer": "08031234567", "amount_kobo": 600_000}); st != 409 ||
		e["code"] != "over_daily_limit" {
		t.Fatalf("a purchase over the own limit: %d %v", st, e)
	}
	// Prepared within it, then more left meanwhile: refused as it is
	// confirmed.
	late := prep(tolu, 400_000)
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO money_space_spends (tenant_id, key, user_id, kind, amount_kobo, confirmed_with, run_id)
		VALUES ($1, 'withdraw:w-2', $2, 'withdraw', 200000, 'pin', gen_random_uuid())`, space, toluID); err != nil {
		t.Fatal(err)
	}
	if st, e := tolu.do("POST", "/v1/me/payments/"+late+"/confirm", map[string]any{"pin": fpPin}); st != 409 || e["code"] != "over_daily_limit" {
		t.Fatalf("over the own limit as it is confirmed: %d %v", st, e)
	}
	tolu.must(200, "PUT", "/v1/me/pay-limit", map[string]any{"daily_limit_kobo": nil, "pin": fpPin})
	// The wallet's tier: TIER_1 moves ₦50,000 a payment and, by bank, a day.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE receive_money SET tier = 'TIER_1' WHERE tenant_id = $1`, space); err != nil {
		t.Fatal(err)
	}
	if st, e := tolu.do("POST", "/v1/me/payments", map[string]any{"account_number": chidi, "bank_name": "Access Bank", "amount_kobo": 6_000_000}); st != 409 || e["code"] != "tier_limit" {
		t.Fatalf("over the tier a payment: %d %v", st, e)
	}
	if st, e := tolu.do("POST", "/v1/me/payments", map[string]any{"account_number": chidi, "bank_name": "Access Bank", "amount_kobo": 1_400_000}); st != 409 || e["code"] != "tier_limit" ||
		!strings.Contains(fmt.Sprint(e["error"]), "₦13,000 left today") {
		t.Fatalf("over the tier's day: %d %v", st, e)
	}
	// A withdrawal counts what was paid: ₦37,000 left, ₦13,000 of the day.
	w.sv.Names["0123456789"] = "TOLU ADE"
	tolu.must(200, "PUT", "/v1/me/payout-account", map[string]any{"bank": "GTBank", "bank_code": "058", "account_number": "0123456789", "account_name": ""})
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 2_000_000, "pin": fpPin}); st != 409 || e["code"] != "tier_limit" {
		t.Fatalf("a withdrawal over the tier's day: %d %v", st, e)
	}

	// A withdrawal confirmed with the fingerprint: its challenge bound to
	// the withdrawal's key and amount; counted in the fingerprint's day.
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 1_000_000}); st != 403 || !strings.Contains(fmt.Sprint(e["methods"]), "fingerprint") ||
		e["fingerprint_limit_kobo"] == nil {
		t.Fatalf("the ways for a withdrawal: %d %v", st, e)
	}
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw/fingerprint", map[string]any{"amount_kobo": 1_000_000, "key_id": keyID}); st != 400 || e["code"] != "key_needed" {
		t.Fatalf("a challenge with no key: %d %v", st, e)
	}
	wc := tolu.must(200, "POST", "/v1/me/wallet/withdraw/fingerprint", map[string]any{"amount_kobo": 1_000_000, "key_id": keyID}, "Idempotency-Key", "wd-fp")
	ww := wc["challenge"].(string)
	// Another amount, or another withdrawal, with that challenge: refused.
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 900_000, "fingerprint": map[string]any{"key_id": keyID, "challenge": ww, "signature": k.sign(t, ww)}},
		"Idempotency-Key", "wd-fp"); st != 403 || e["code"] != "fingerprint_expired" {
		t.Fatalf("another amount: %d %v", st, e)
	}
	wc = tolu.must(200, "POST", "/v1/me/wallet/withdraw/fingerprint", map[string]any{"amount_kobo": 1_000_000, "key_id": keyID}, "Idempotency-Key", "wd-fp")
	ww = wc["challenge"].(string)
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 1_000_000, "fingerprint": map[string]any{"key_id": keyID, "challenge": ww, "signature": newPhoneKey(t).sign(t, ww)}},
		"Idempotency-Key", "wd-fp"); st != 403 || e["code"] != "fingerprint_wrong" {
		t.Fatalf("signed by another key: %d %v", st, e)
	}
	before := tolu.must(200, "GET", "/v1/me/fingerprint", nil)["left_today_kobo"].(float64)
	wc = tolu.must(200, "POST", "/v1/me/wallet/withdraw/fingerprint", map[string]any{"amount_kobo": 1_000_000, "key_id": keyID}, "Idempotency-Key", "wd-fp")
	ww = wc["challenge"].(string)
	out := tolu.must(201, "POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": 1_000_000, "fingerprint": map[string]any{"key_id": keyID, "challenge": ww, "signature": k.sign(t, ww)}},
		"Idempotency-Key", "wd-fp")
	if out["run_id"] == nil {
		t.Fatalf("withdrawn by fingerprint: %v", out)
	}
	if after := tolu.must(200, "GET", "/v1/me/fingerprint", nil)["left_today_kobo"].(float64); before-after != 1_000_000 {
		t.Fatalf("the fingerprint's day: %v then %v", before, after)
	}
	if n := w.count(t, `SELECT count(*) FROM money_space_spends WHERE tenant_id = $1 AND confirmed_with = 'fingerprint'`, space); n != 1 {
		t.Fatalf("withdrawals by fingerprint: %d", n)
	}
	if st, e := tolu.do("POST", "/v1/me/wallet/withdraw/fingerprint", map[string]any{"amount_kobo": 60_000_000, "key_id": keyID}, "Idempotency-Key", "wd-big"); st != 403 || e["code"] != "fingerprint_limit" {
		t.Fatalf("a withdrawal over the fingerprint's cap: %d %v", st, e)
	}

	// A business owner pays from their own wallet from their business
	// session, with a passkey; the business's payments stay its own.
	ada := userID(t, biz)
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO user_phones (user_id, number) VALUES ($1, '+2348031119012')`, ada); err != nil {
		t.Fatal(err)
	}
	key := addPasskey(t, biz, "Phone")
	biz.must(201, "POST", "/v1/me/wallet", map[string]any{"email": "ada@youpay.test", "bvn": "22212345678"})
	mine := prep(biz, 25_000_000)
	if st, e := biz.do("POST", "/v1/me/payments/"+mine+"/confirm", map[string]any{}); st != 403 || fmt.Sprint(e["methods"]) != "[passkey]" {
		t.Fatalf("the ways: %d %v", st, e)
	}
	if st, _ := biz.do("POST", "/v1/me/wallet/step-up/options", map[string]any{"operation": "money.pay", "target": "payment:" + uuid.NewString()}); st != 404 {
		t.Fatalf("a challenge for a payment not the person's: %d", st)
	}
	ch := challengeFrom(t, biz.must(200, "POST", "/v1/me/wallet/step-up/options", map[string]any{"operation": "money.pay", "target": "payment:" + mine}))
	if got := biz.must(202, "POST", "/v1/me/payments/"+mine+"/confirm", map[string]any{"passkey": key.Assert(ch).JSON()})["payment"].(map[string]any); got["status"] != "sending" {
		t.Fatalf("by passkey: %v", got)
	}
	w.env.Drain(t)
	// (Musa's, written above, is the business's only one.)
	if l := biz.must(200, "GET", "/v1/payments", nil)["payments"].([]any); len(l) != 1 || l[0].(map[string]any)["payee"] != "Musa" {
		t.Fatalf("the business's payments: %v", l)
	}
	if l := biz.must(200, "GET", "/v1/me/payments", nil)["payments"].([]any); len(l) != 1 || l[0].(map[string]any)["status"] != "paid" {
		t.Fatalf("their own: %v", l)
	}
	// Another person reaches none of it.
	if st, _ := tolu.do("GET", "/v1/me/payments/"+mine, nil); st != 404 {
		t.Fatalf("another's payment: %d", st)
	}
	if st, _ := tolu.do("POST", "/v1/me/payments/"+mine+"/cancel", nil); st != 404 {
		t.Fatalf("another's payment cancelled: %d", st)
	}
	if st, _ := biz.do("GET", "/v1/payments/"+mine, nil); st != 404 {
		t.Fatalf("the business reaches the person's: %d", st)
	}
}

// Wallet to wallet (§2): a person's wallet number is paid wallet to
// wallet, free and at once, from another person or a business, and a
// person pays a business's wallet so too; each side's money log has its
// line, and the person paid sees it in Transactions. A person's number is
// kept only as its bank and number hashed, for this alone.
func TestYouWalletToWallet(t *testing.T) {
	ctx := context.Background()
	w := newYouPayWorld(t)
	tolu, toluID, toluSpace, toluWallet := w.person(t, "+2348031119021")
	ola, _, olaSpace, olaWallet := w.person(t, "+2348031119022")
	w.pin(t, toluID)
	owner := w.tenant(t, "Bola Stores", "bola@w2w.test")
	owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "owner@w2w.test", "bvn": "22212345678"})
	biz := uuid.MustParse(tenantOf(t, owner))
	key := addPasskey(t, owner, "Phone")
	olaNumber, bizNumber := w.number(t, olaSpace), w.number(t, biz)
	// Kept as a key of its bank's code and its number, never the number.
	var olaKey string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT account_key FROM wallet_accounts WHERE tenant_id = $1`, olaSpace).Scan(&olaKey); err != nil || strings.Contains(olaKey, olaNumber) {
		t.Fatalf("Ola's wallet kept: %q %v", olaKey, err)
	}
	inLine := func(space uuid.UUID, amount int64) int {
		t.Helper()
		return w.count(t, `SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND direction = 'in' AND kind = 'account_credit' AND status = 'settled' AND amount_kobo = $2`, space, amount)
	}

	// Person to person: free, at once.
	x := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"account_number": olaNumber, "bank_name": "Wema Bank", "amount_kobo": 1_500_000, "purpose": "other"})["payment"].(map[string]any)
	if x["route"] != "wallet" || x["fee_quote_kobo"] != float64(0) || strings.Contains(stringOf(x), olaWallet) || strings.Contains(stringOf(x), olaSpace.String()) {
		t.Fatalf("to Ola's wallet: %v", x)
	}
	if p := w.paid(t, tolu, x["id"].(string)); p["status"] != "paid" || p["route"] != "wallet" {
		t.Fatalf("paid: %v", p)
	}
	if tr := w.sv.Transfers(); len(tr) != 1 || tr[0].From != toluWallet || tr[0].To != olaWallet || tr[0].AmountKobo != 1_500_000 || len(w.sv.Outflows()) != 0 {
		t.Fatalf("the transfer: %+v %+v", tr, w.sv.Outflows())
	}
	if inLine(olaSpace, 1_500_000) != 1 {
		t.Fatal("Ola's money log has no line")
	}
	if n := w.count(t, `SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND direction = 'out'`, toluSpace); n == 0 {
		t.Fatal("Tolu's money log has no line")
	}
	found := false
	for _, e := range ola.must(200, "GET", "/v1/me/transactions", nil)["entries"].([]any) {
		if m := e.(map[string]any); m["amount_kobo"] == float64(1_500_000) && m["direction"] == "in" {
			found = true
		}
	}
	if !found {
		t.Fatal("not in Ola's transactions")
	}

	// A business to a person.
	bx := owner.must(201, "POST", "/v1/payments", map[string]any{"account_number": olaNumber, "bank_name": "Wema Bank", "amount_kobo": 700_000, "purpose": "other"})["payment"].(map[string]any)
	if bx["route"] != "wallet" {
		t.Fatalf("a business to Ola: %v", bx)
	}
	bid := bx["id"].(string)
	owner.must(202, "POST", "/v1/payments/"+bid+"/confirm", map[string]any{"passkey": stepUp(t, owner, key, "money.pay", "payment:"+bid)})
	w.env.Drain(t)
	if p := owner.must(200, "GET", "/v1/payments/"+bid, nil)["payment"].(map[string]any); p["status"] != "paid" {
		t.Fatalf("the business paid Ola: %v", p)
	}
	if inLine(olaSpace, 700_000) != 1 {
		t.Fatal("Ola's money log has no line from the business")
	}

	// A person to a business.
	px := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"account_number": bizNumber, "bank_name": "Wema Bank", "amount_kobo": 300_000, "purpose": "other"})["payment"].(map[string]any)
	if px["route"] != "wallet" {
		t.Fatalf("Tolu to the business: %v", px)
	}
	if p := w.paid(t, tolu, px["id"].(string)); p["status"] != "paid" {
		t.Fatalf("paid the business: %v", p)
	}
	if inLine(biz, 300_000) != 1 {
		t.Fatal("the business's money log has no line")
	}
	if b := w.sv.Balance(olaWallet); b != 50_000_000+1_500_000+700_000 {
		t.Fatalf("Ola's balance: %d", b)
	}
	// The same number at another bank is a bank account: paid by bank.
	if other := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"account_number": olaNumber, "bank_name": "GTBank", "amount_kobo": 100_000})["payment"].(map[string]any); other["route"] != "bank" {
		t.Fatalf("another bank: %v", other)
	}
}

// youSays sends words to the person's Taskiem chat on You and answers its
// reply, the payment its card carries ("" when none) and the buttons.
func youSays(t *testing.T, c *client, text string) (string, string, []any) {
	t.Helper()
	var reply, payment string
	var buttons []any
	for _, x := range c.must(200, "POST", "/v1/me/taskiem-chat", map[string]any{"text": text})["messages"].([]any) {
		m := x.(map[string]any)
		if m["inbound"] == false {
			reply += m["text"].(string) + "\n"
			if p, ok := m["payment"].(string); ok && m["kind"] == "pay_ready" {
				payment = p
			}
			buttons = append(buttons, asSlice(m["buttons"])...)
		}
	}
	return reply, payment, buttons
}

// The amount after the name, and a saved name with no @: the payment is made
// ready as "send 5k to @adeyemi" is.
func TestYouPayWords(t *testing.T) {
	w := newYouPayWorld(t)
	tolu, toluID, _, _ := w.person(t, "+2348031119061")
	w.pin(t, toluID)
	tolu.must(201, "POST", "/v1/me/saved", map[string]any{"name": "adeyemi", "title": "Adeyemi", "bank_name": "GTBank", "account_number": fitting(t, "058", "012345670")})
	for _, words := range []string{"send @adeyemi 5k", "send 5k to adeyemi"} {
		if got, id, _ := youSays(t, tolu, words); id == "" || !strings.Contains(got, "₦5,000") {
			t.Fatalf("%q: %q", words, got)
		}
	}
}

// Bills on You (§5 Bills): the billers, their plans and a customer
// checked; airtime, data, prepaid electricity with its token on the
// receipt and TV, from the API and from words in the Taskiem chat on You,
// to a number typed or a saved thing of the person's own; once per key;
// a purchase's event reaches the money space by its wallet.
func TestYouBills(t *testing.T) {
	w := newYouPayWorld(t)
	tolu, toluID, space, wallet := w.person(t, "+2348031119031")
	w.pin(t, toluID)
	if b := tolu.must(200, "GET", "/v1/me/bills/billers?category=airtime", nil)["billers"].([]any); len(b) != 4 {
		t.Fatalf("billers: %v", b)
	}
	if p := tolu.must(200, "GET", "/v1/me/bills/billers/mtn-data/products", nil)["products"].([]any); len(p) != 4 {
		t.Fatalf("plans: %v", p)
	}
	if v := tolu.must(200, "POST", "/v1/me/bills/validate", map[string]any{"biller_id": "ikeja-electric", "customer": iswallettest.KnownMeter, "meter_type": "prepaid"}); v["customer_name"] != "ADEYEMI STORES" {
		t.Fatalf("the meter: %v", v)
	}
	buy := func(body map[string]any, hdr ...string) map[string]any {
		t.Helper()
		x := tolu.must(201, "POST", "/v1/me/bills/purchases", body, hdr...)["payment"].(map[string]any)
		return w.paid(t, tolu, x["id"].(string))
	}
	// Airtime, once per key.
	air := map[string]any{"category": "airtime", "provider": "MTN", "customer": "08031234567", "amount_kobo": 50_000}
	x := tolu.must(201, "POST", "/v1/me/bills/purchases", air, "Idempotency-Key", "air-1")["payment"].(map[string]any)
	if again := tolu.must(200, "POST", "/v1/me/bills/purchases", air, "Idempotency-Key", "air-1")["payment"].(map[string]any); again["id"] != x["id"] {
		t.Fatalf("asked again: %v", again)
	}
	if p := w.paid(t, tolu, x["id"].(string)); p["status"] != "paid" || p["kind"] != "bill" {
		t.Fatalf("airtime: %v", p)
	}
	// Data, to a saved person of their own.
	tolu.must(201, "POST", "/v1/me/saved", map[string]any{"kind": "person", "name": "mum", "title": "Mum", "details": map[string]any{"phone": "08051234567"}})
	if p := buy(map[string]any{"category": "data", "provider": "MTN", "payee": "mum", "product_words": "1GB"}); p["status"] != "paid" || p["amount_kobo"] != float64(100_000) {
		t.Fatalf("data: %v", p)
	}
	// Prepaid electricity: its token on the purchase and the receipt.
	el := buy(map[string]any{"category": "electricity", "biller_id": "ikeja-electric", "customer": iswallettest.KnownMeter, "meter_type": "prepaid", "amount_kobo": 500_000})
	token := billOf(el)["token"]
	if el["status"] != "paid" || token == nil {
		t.Fatalf("electricity: %v", el)
	}
	if r := tolu.must(200, "GET", "/v1/me/payments/"+el["id"].(string)+"/receipt", nil)["receipt"].(map[string]any); r["token"] != token || r["business"] != "Tolu Ade" {
		t.Fatalf("the token's receipt: %v", r)
	}
	// TV.
	if p := buy(map[string]any{"category": "tv", "biller_id": "dstv", "customer": iswallettest.KnownDStv, "product_code": "dstv-padi"}); p["status"] != "paid" || p["amount_kobo"] != float64(440_000) {
		t.Fatalf("TV: %v", p)
	}
	ps := w.sv.Payments()
	for _, p := range ps {
		if p.WalletID != wallet {
			t.Fatalf("bought from another wallet: %+v", p)
		}
	}

	// From words in the Taskiem chat on You.
	got, id, _ := youSays(t, tolu, "recharge N700 MTN airtime to @mum")
	if id == "" || !strings.Contains(got, "₦700") {
		t.Fatalf("airtime in words: %q", got)
	}
	w.paid(t, tolu, id)
	got, id, _ = youSays(t, tolu, "buy 6k ikeja prepaid electricity for meter "+iswallettest.KnownMeter)
	if id == "" || !strings.Contains(got, "ADEYEMI STORES") {
		t.Fatalf("electricity in words: %q", got)
	}
	// Pending at iswallet: its event (four fields, no token) reaches the
	// money space by its wallet, and the payment is looked up for its token.
	w.sv.Next(iswallettest.Pending)
	tolu.must(202, "POST", "/v1/me/payments/"+id+"/confirm", map[string]any{"pin": fpPin})
	w.env.Drain(t)
	if p := tolu.must(200, "GET", "/v1/me/payments/"+id, nil)["payment"].(map[string]any); p["status"] != "sending" {
		t.Fatalf("pending: %v", p)
	}
	ps = w.sv.Payments()
	ev, err := w.sv.Complete(ps[len(ps)-1].ID)
	if err != nil {
		t.Fatal(err)
	}
	if st, err := iswallettest.Deliver(w.hooks, ev); err != nil || st != 200 {
		t.Fatalf("the event: %d %v", st, err)
	}
	w.env.Drain(t)
	if p := tolu.must(200, "GET", "/v1/me/payments/"+id, nil)["payment"].(map[string]any); p["status"] != "paid" || billOf(p)["token"] == nil {
		t.Fatalf("completed by its event: %v", p)
	}
	if n := w.count(t, `SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND kind = 'payout' AND reference = $2`, space, ps[len(ps)-1].ID); n == 0 {
		t.Fatal("the event's line is not in the money space's log")
	}
	got, id, _ = youSays(t, tolu, "renew DStv padi for "+iswallettest.KnownDStv)
	if id == "" || !strings.Contains(got, "DStv") {
		t.Fatalf("TV in words: %q", got)
	}
}

// The Taskiem chat on You (§5, §6): its own, in the person's money space
// (made with no wallet); money words with the card, its Change and the
// diary line; balance and the account number; a business's command
// answered as one, with Start something; Orders pointed at; Smarto words
// and questions on the person's own saved things; the menus of what You
// has; the live stream; nobody else's.
func TestYouTaskiemChat(t *testing.T) {
	w := newYouPayWorld(t)
	// With no wallet: the chat works, and says to open one.
	kemi, _ := phoneIn(t, w.world, w.sms, "+2348031119040", appDevice(uuid.NewString()))
	if got, _, _ := youSays(t, kemi, "add money to my wallet"); !strings.Contains(got, "Open your Taskiem wallet first") {
		t.Fatalf("add money before a wallet: %s", got)
	}
	if got, _, _ := youSays(t, kemi, "balance"); !strings.Contains(got, "Open your Taskiem wallet first") {
		t.Fatalf("balance before a wallet: %q", got)
	}
	if got, _, _ := youSays(t, kemi, "send 5k to 0123456789 gtbank"); !strings.Contains(got, "Open your Taskiem wallet first") {
		t.Fatalf("paying before a wallet: %q", got)
	}
	// Airtime, light and an account number alone: the same, never "not
	// available on Taskiem yet" or a business's step.
	for _, words := range []string{"recharge 500 MTN to 08031234567", "buy 5k electricity for meter " + iswallettest.KnownMeter, "0123456789 gtbank"} {
		if got, _, _ := youSays(t, kemi, words); !strings.Contains(got, "Open your Taskiem wallet first") {
			t.Fatalf("%q before a wallet: %q", words, got)
		}
	}
	if got, _, _ := youSays(t, kemi, "remind me when @car insurance is due"); !strings.Contains(got, "nothing saved as @car") {
		t.Fatalf("a reminder about nothing saved: %q", got)
	}

	tolu, toluID, space, _ := w.person(t, "+2348031119041")
	w.pin(t, toluID)
	tolu.must(201, "POST", "/v1/me/saved", map[string]any{"name": "adeyemi", "title": "Adeyemi", "bank_name": "GTBank", "account_number": fitting(t, "058", "012345670")})
	g := tolu.must(201, "POST", "/v1/me/saved/group", map[string]any{"name": "adeyemi", "saved": map[string]any{"title": "Adeyemi", "bank_name": "OPay", "account_number": "2222225485"}})
	var opay string
	for _, p := range g["saved"].(map[string]any)["parts"].([]any) {
		if p.(map[string]any)["label"] == "Opay" {
			opay = p.(map[string]any)["id"].(string)
		}
	}
	if opay == "" {
		t.Fatalf("grouped: %v", g)
	}

	// Paying from words: the card, Change, confirmed, the diary line.
	got, id, _ := youSays(t, tolu, "send 20k to @adeyemi gtbank for baby snacks")
	if id == "" || !strings.Contains(got, "₦20,000") {
		t.Fatalf("the card: %q", got)
	}
	ch := tolu.must(200, "GET", "/v1/me/payments/"+id+"/choices", nil)
	if len(ch["choices"].([]any)) != 2 {
		t.Fatalf("choices: %v", ch)
	}
	changed := tolu.must(200, "POST", "/v1/me/payments/"+id+"/change", map[string]any{"saved_id": opay})["payment"].(map[string]any)
	if changed["account"] != "••5485" || changed["smart"].(map[string]any)["label"] != "Opay" {
		t.Fatalf("changed: %v", changed)
	}
	id = changed["id"].(string)
	if p := w.paid(t, tolu, id); p["status"] != "paid" {
		t.Fatalf("paid: %v", p)
	}
	diary := false
	for _, m := range tolu.must(200, "GET", "/v1/me/taskiem-chat", nil)["messages"].([]any) {
		// The card it was prepared on is its line in the chat, as it stands.
		if mm := m.(map[string]any); (mm["kind"] == "diary" || mm["kind"] == "pay_ready") && mm["payment"] == id && mm["payment_status"] == "paid" && strings.Contains(mm["text"].(string), "₦20,000") {
			diary = true
		}
	}
	if !diary {
		t.Fatal("no diary line on You")
	}
	if got, id, _ := youSays(t, tolu, "transfer 5k to "+fitting(t, "044", "012345671")+" access bank"); id == "" || !strings.Contains(got, "₦5,000") {
		t.Fatalf("to an account number: %q", got)
	}

	// The wallet's words.
	if got, _, _ := youSays(t, tolu, "balance"); !strings.Contains(got, "Your Taskiem wallet holds ₦") {
		t.Fatalf("balance: %q", got)
	}
	if got, _, _ := youSays(t, tolu, "Add money"); !strings.Contains(got, w.number(t, space)) || strings.Contains(got, "for a business") {
		t.Fatalf("add money: %s", got)
	}
	if got, _, _ := youSays(t, tolu, "my account number"); !strings.Contains(got, w.number(t, space)) || !strings.Contains(got, "Wema Bank") {
		t.Fatalf("the account number: %q", got)
	}

	// A business's command, and Start something.
	for _, words := range []string{"record a sale", "sold 3 bags of rice 45,000 cash", "invoice Ada 5k for rice", "cash in 5,000 till", "stock", "invite +2348031119049 as cashier"} {
		got, _, buttons := youSays(t, tolu, words)
		if !strings.Contains(got, "That is for a business. Start something to have one.") || len(buttons) != 1 || buttons[0].(map[string]any)["id"] != "you:start" {
			t.Fatalf("%q: %q %v", words, got, buttons)
		}
	}
	start := tolu.must(200, "POST", "/v1/me/taskiem-chat", map[string]any{"reply": "you:start", "text": "Start something"})["messages"].([]any)
	if !strings.Contains(stringOf(start), "/start-something") {
		t.Fatalf("Start something: %v", start)
	}
	if got, _, _ := youSays(t, tolu, "Where is my order?"); !strings.Contains(got, "Orders") {
		t.Fatalf("an order: %q", got)
	}

	// Smarto words and questions, on the person's own.
	tolu.must(201, "POST", "/v1/me/saved", map[string]any{"name": "bola-gtb", "title": "Bola", "bank_name": "GTBank", "account_number": fitting(t, "058", "012345672")})
	tolu.must(201, "POST", "/v1/me/saved", map[string]any{"name": "bola-opay", "title": "Bola", "bank_name": "OPay", "account_number": "2222221234"})
	if got, _, _ := youSays(t, tolu, "group @bola-gtb and @bola-opay as @bola"); !strings.Contains(got, "@bola") {
		t.Fatalf("grouped in words: %q", got)
	}
	if got, _, _ := youSays(t, tolu, "make @bola-opay the main one"); !strings.Contains(got, "Done.") {
		t.Fatalf("main in words: %q", got)
	}
	if got, _, _ := youSays(t, tolu, "what's @adeyemi's opay account number?"); !strings.Contains(got, "••5485") {
		t.Fatalf("a question: %q", got)
	}
	if got, _, _ := youSays(t, tolu, "ungroup @bola"); !strings.Contains(got, "@bola") {
		t.Fatalf("ungrouped in words: %q", got)
	}
	var business int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM saved_objects WHERE tenant_id = $1`, space).Scan(&business); err != nil || business != 0 {
		t.Fatalf("saved in the money space, not Mine: %d %v", business, err)
	}

	// The menus: paying, saved things, Smartos, and a person to talk to.
	topics := map[string]bool{}
	for _, tp := range tolu.must(200, "GET", "/v1/me/chat/actions", nil)["topics"].([]any) {
		topics[tp.(map[string]any)["id"].(string)] = true
	}
	if !topics["pay"] || !topics["saved"] || !topics["smarto"] || !topics["account"] || len(topics) != 4 {
		t.Fatalf("the menus' topics: %v", topics)
	}
	if st, _ := tolu.do("POST", "/v1/me/chat/actions/sales.today/run", nil); st != 404 {
		t.Fatalf("a business's action on You: %d", st)
	}
	if got, _, _ := youSays(t, tolu, "help"); got == "" {
		t.Fatal("no help")
	}

	// The live stream: the person's Taskiem chat on You.
	req, _ := http.NewRequestWithContext(context.Background(), "GET", w.base+"/v1/me/taskiem-chat/stream", nil)
	req.Header.Set("Authorization", "Bearer "+tolu.token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 64)
	n, _ := res.Body.Read(buf)
	_ = res.Body.Close()
	if res.StatusCode != 200 || !strings.Contains(string(buf[:n]), "ready") {
		t.Fatalf("the stream: %d %q", res.StatusCode, buf[:n])
	}

	// Nobody else's.
	for _, m := range kemi.must(200, "GET", "/v1/me/taskiem-chat", nil)["messages"].([]any) {
		if strings.Contains(stringOf(m), "adeyemi") {
			t.Fatalf("another person's chat: %v", m)
		}
	}
	if st, _ := kemi.do("POST", "/v1/me/taskiem-chat/menus/"+uuid.NewString()+"/close", nil); st != 404 {
		t.Fatalf("closing another's menu: %d", st)
	}
}

// Smartos on You by their routes (§5): from the person's own side, on
// their own saved things: grouped under a name, a part labelled and made
// the main one, ungrouped.
func TestYouSmartoRoutes(t *testing.T) {
	w := newYouPayWorld(t)
	tolu, _ := phoneIn(t, w.world, w.sms, "+2348031119051", appDevice(uuid.NewString()))
	tolu.must(201, "POST", "/v1/me/saved", map[string]any{"name": "chidi", "title": "Chidi", "bank_name": "GTBank", "account_number": "0123456789"})
	g := tolu.must(201, "POST", "/v1/me/saved/group", map[string]any{"name": "chidi", "saved": map[string]any{"title": "Chidi", "bank_name": "OPay", "account_number": "2222225485"}})
	smart := g["saved"].(map[string]any)
	parts := smart["parts"].([]any)
	if smart["kind"] != "smart" || len(parts) != 2 {
		t.Fatalf("grouped: %v", g)
	}
	var in []map[string]any
	for _, p := range parts {
		pm := p.(map[string]any)
		in = append(in, map[string]any{"id": pm["id"], "label": map[bool]string{true: "Work", false: "Home"}[pm["label"] == "Opay"], "main": pm["label"] == "Opay"})
	}
	set := tolu.must(200, "PUT", "/v1/me/saved/"+smart["id"].(string)+"/parts", map[string]any{"parts": in})["saved"].(map[string]any)
	labels := map[string]bool{}
	for _, p := range set["parts"].([]any) {
		pm := p.(map[string]any)
		labels[fmt.Sprint(pm["label"], " ", pm["main"])] = true
	}
	if !labels["Work true"] || !labels["Home false"] {
		t.Fatalf("labelled: %v", set)
	}
	tolu.must(204, "POST", "/v1/me/saved/"+smart["id"].(string)+"/ungroup", map[string]any{})
	if l := tolu.must(200, "GET", "/v1/me/saved", nil); strings.Contains(stringOf(l), "kind:smart") {
		t.Fatalf("ungrouped: %v", l)
	}
	// Another person's Smarto is not theirs to change.
	ola, _ := phoneIn(t, w.world, w.sms, "+2348031119052", appDevice(uuid.NewString()))
	ola.must(201, "POST", "/v1/me/saved", map[string]any{"name": "xavi", "title": "X", "bank_name": "GTBank", "account_number": "0123456788"})
	og := ola.must(201, "POST", "/v1/me/saved/group", map[string]any{"name": "xavi", "saved": map[string]any{"title": "X", "bank_name": "OPay", "account_number": "2222225486"}})
	if st, _ := tolu.do("POST", "/v1/me/saved/"+og["saved"].(map[string]any)["id"].(string)+"/ungroup", map[string]any{}); st != 404 {
		t.Fatalf("another's Smarto: %d", st)
	}
}
