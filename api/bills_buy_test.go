package api_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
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
	"github.com/israel-duff/taskiem/engine/webauthn/webauthntest"
)

// billsWorld is a Taskiem whose own iswallet client (test mode) is the
// fake iswallet, which speaks iswallet's real bills API
// (docs/spec/bills-airtime.md §8): a business turns on Receive money and
// buys from its Taskiem wallet; the fake's events reach Taskiem as
// iswallet's do.
type billsWorld struct {
	*waWorld
	sv    *iswallettest.Server
	hooks string
	owner *client
	key   *webauthntest.Authenticator
	biz   uuid.UUID
}

const billsSecret = "whsec_platform_test"

func newBillsWorld(t *testing.T, business string) *billsWorld {
	t.Helper()
	w := newWAWorld(t)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.LoginBurst = 100
	sv, srv := iswallettest.Start(t)
	sv.Secret = billsSecret
	for _, c := range []*connector.Connector{iswallet.New(iswallet.Options{BaseURL: srv.URL, TestURL: srv.URL}), payconn.New(w.srv.PaymentsOps()), notify.New(&notify.Late{})} {
		if err := w.env.Registry.Register(c); err != nil {
			t.Fatal(err)
		}
	}
	w.env.Vault.Platform = secrets.PlatformClients{"iswallet": {"test": {"api_key": "isw_platform_test", "shared_client": "true"}}}
	w.srv.AccountRails = &invoicing.RegistryRails{Pool: w.env.DB.App, Registry: w.env.Registry, Vault: w.env.Vault, Guard: w.env.Egress}
	// The money log hears a purchase paid at once, and what it was for.
	w.env.Store.MoneyLog = &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.env.Store.PayoutSent = &links.Payments{Pool: w.env.DB.App}
	h := &ingest.Handler{Store: w.env.Store, Secrets: w.env.Vault, Connections: w.env.Vault, Registry: w.env.Registry,
		MoneyLog: &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault},
		Platform: map[string]ingest.Platform{"iswallet": {WebhookSecrets: map[string]string{"test": billsSecret}}}}
	mux := http.NewServeMux()
	mux.Handle("/hooks/", http.StripPrefix("/hooks", h))
	edge := httptest.NewServer(mux)
	t.Cleanup(edge.Close)
	owner := w.tenant(t, business, strings.ToLower(strings.Fields(business)[0])+"@bills.test")
	owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "owner@bills.test", "bvn": "22212345678"})
	return &billsWorld{waWorld: w, sv: sv, hooks: edge.URL + "/hooks/platform/iswallet@1?mode=test", owner: owner, key: addPasskey(t, owner, "Phone"),
		biz: uuid.MustParse(tenantOf(t, owner))}
}

// say sends words to Taskiem in c's own chat and answers its reply and
// the purchase its card carries ("" when none).
func (w *billsWorld) say(t *testing.T, c *client, text string) (string, string) {
	t.Helper()
	var reply, payment string
	for _, x := range c.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": text})["messages"].([]any) {
		m := x.(map[string]any)
		if m["inbound"] == false {
			reply += m["text"].(string)
			if p, ok := m["payment"].(string); ok && m["kind"] == "pay_ready" {
				payment = p
			}
		}
	}
	return reply, payment
}

// buy confirms a purchase with c's passkey and runs its workflow.
func (w *billsWorld) buy(t *testing.T, c *client, key *webauthntest.Authenticator, id string) map[string]any {
	t.Helper()
	got := c.must(202, "POST", "/v1/payments/"+id+"/confirm", map[string]any{"passkey": stepUp(t, c, key, "money.pay", "payment:"+id)})["payment"].(map[string]any)
	w.env.Drain(t)
	return got
}

func (w *billsWorld) payment(t *testing.T, c *client, id string) map[string]any {
	t.Helper()
	return c.must(200, "GET", "/v1/payments/"+id, nil)["payment"].(map[string]any)
}

// deliver posts one of the fake's events to Taskiem, as iswallet does.
func (w *billsWorld) deliver(t *testing.T) func(iswallettest.Event, error) {
	return func(ev iswallettest.Event, err error) { w.deliverEvent(t, ev, err) }
}

func (w *billsWorld) deliverEvent(t *testing.T, ev iswallettest.Event, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if st, err := iswallettest.Deliver(w.hooks, ev); err != nil || st != 200 {
		t.Fatalf("the %s event: %d %v", ev.Type, st, err)
	}
	w.env.Drain(t)
}

// wallet is the business's Taskiem wallet at the fake.
func (w *billsWorld) wallet(t *testing.T) string {
	t.Helper()
	var wallet string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT wallet_id FROM receive_money WHERE tenant_id = $1`, w.biz).Scan(&wallet); err != nil {
		t.Fatal(err)
	}
	return wallet
}

// moneyLine is the money log's entry for a purchase's payout: its
// category and amount.
func (w *billsWorld) moneyLine(t *testing.T, ref string) string {
	t.Helper()
	var cat string
	var amount int64
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT COALESCE(category, ''), amount_kobo FROM money_entries WHERE tenant_id = $1 AND reference = $2 AND kind = 'payout'
		ORDER BY recorded_at LIMIT 1`, w.biz, ref).Scan(&cat, &amount); err != nil {
		t.Fatalf("the money log's line for %s: %v", ref, err)
	}
	return fmt.Sprintf("%s %d", cat, amount)
}

func billOf(x map[string]any) map[string]any { b, _ := x["bill"].(map[string]any); return b }

// Airtime and data in words, from words to done (docs/spec/bills-airtime.md
// §7): a recharge to a Smarto's phone (the one on the network said) is
// prepared as a purchase and answered with its card, the number masked;
// confirmed with a passkey it is paid from the Taskiem wallet by the
// business's buy-bill workflow under the purchase's own key, recorded in
// the money log as airtime and in the chat's diary. Data takes the plan
// said, or asks which; a number typed is bought on its own network; a
// network said that the prefix does not show is shown as a guess.
func TestBuyAirtimeAndDataInWords(t *testing.T) {
	ctx := context.Background()
	w := newBillsWorld(t, "Ada Foods")
	owner := w.owner
	owner.must(201, "POST", "/v1/saved", map[string]any{"kind": "person", "name": "adeyemi", "title": "Adeyemi", "details": map[string]any{"phone": "08031234567"}})
	owner.must(201, "POST", "/v1/saved/group", map[string]any{"name": "adeyemi", "saved": map[string]any{"kind": "provider_account", "title": "Adeyemi Glo",
		"details": map[string]any{"type": "phone", "provider": "Glo", "number": "09051234567"}}})

	got, id := w.say(t, owner, "recharge N500 MTN airtime to @adeyemi")
	if id == "" || !strings.Contains(got, "Ready to buy ₦500 MTN airtime for @adeyemi") || !strings.Contains(got, "MTN ••4567") || strings.Contains(got, "08031234567") {
		t.Fatalf("the card: %q %q", got, id)
	}
	x := w.payment(t, owner, id)
	if b := billOf(x); x["kind"] != "bill" || x["purpose"] != "airtime" || x["status"] != "prepared" || b["category"] != "airtime" || b["biller_id"] != "mtn" ||
		b["customer"] != "••4567" || x["amount_kobo"] != float64(50_000) {
		t.Fatalf("prepared: %v", x)
	}
	if strings.Contains(stringOf(x), "08031234567") {
		t.Fatalf("the number in full: %v", x)
	}
	if got := w.buy(t, owner, w.key, id); got["status"] != "sending" || got["run_id"] == nil {
		t.Fatalf("confirmed: %v", got)
	}
	if x = w.payment(t, owner, id); x["status"] != "paid" || x["finished_at"] == nil {
		t.Fatalf("bought: %v", x)
	}
	ps := w.sv.Payments()
	if len(ps) != 1 || ps[0].CustomerRef != "08031234567" || ps[0].Amount != 50_000 || ps[0].BillerCode != "mtn" || !strings.HasPrefix(ps[0].Key, "tsk_") {
		t.Fatalf("at iswallet: %+v", ps)
	}
	if w.sv.Balance(w.wallet(t)) != 50_000_000-50_000 {
		t.Errorf("the wallet: %d", w.sv.Balance(w.wallet(t)))
	}
	if line := w.moneyLine(t, ps[0].ID); line != "airtime 50000" {
		t.Errorf("the money log: %s", line)
	}
	// Its card is its line in the chat's diary (it shows the purchase as it
	// stands): no second line.
	var lines int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM chat_history WHERE payment_id = $1 AND kind IN ('diary', 'pay_ready')`, id).Scan(&lines); err != nil || lines != 1 {
		t.Errorf("its line in the chat: %d %v", lines, err)
	}

	// The network said takes his number on it.
	if got, id := w.say(t, owner, "recharge 1k glo airtime for @adeyemi"); id == "" || !strings.Contains(got, "₦1,000 Glo airtime") || !strings.Contains(got, "••4567") || strings.Contains(got, "MTN") {
		t.Fatalf("Glo: %q", got)
	}
	// Data: the plan said, at its price.
	got, id = w.say(t, owner, "buy 1GB MTN data for @adeyemi")
	if x := w.payment(t, owner, id); !strings.Contains(got, "MTN data, 1GB, 7 days") || x["amount_kobo"] != float64(100_000) || billOf(x)["product_code"] != "mtn-1gb" {
		t.Fatalf("data: %q %v", got, x)
	}
	// No plan said: asked, with the plans.
	if got, id := w.say(t, owner, "buy MTN data for @adeyemi"); id != "" || !strings.Contains(got, "Which MTN plan?") || !strings.Contains(got, "2GB, 30 days ₦2,000") {
		t.Fatalf("which plan: %q", got)
	}
	// No amount said: asked.
	if got, _ := w.say(t, owner, "recharge MTN airtime for @adeyemi"); !strings.Contains(got, "How much airtime?") {
		t.Fatalf("how much: %q", got)
	}
	// A number typed: its network from its prefix.
	if got, id := w.say(t, owner, "send 1k airtime to 08051234567"); id == "" || !strings.Contains(got, "Glo airtime") || !strings.Contains(got, "••4567") {
		t.Fatalf("a number: %q", got)
	}
	// A network said that its prefix does not show: bought on as said,
	// the guess shown.
	got, id = w.say(t, owner, "recharge 500 airtel airtime to 08031234567")
	if x := w.payment(t, owner, id); !strings.Contains(got, "looks like MTN") || billOf(x)["network_guess"] != "MTN" || billOf(x)["biller_id"] != "airtel" {
		t.Fatalf("a guess: %q %v", got, x)
	}
	// The network tapped in the form (by its id): said the same.
	if x := owner.must(201, "POST", "/v1/bills/purchases", map[string]any{"category": "airtime", "biller_id": "airtel", "customer": "08031234567", "amount_kobo": 60_000})["payment"].(map[string]any); billOf(x)["network_guess"] != "MTN" {
		t.Fatalf("a guess in the form: %v", x)
	}
}

// Electricity in words, from words to done: a light bill to a saved
// electricity account (a Smarto's part of that type) on the side said
// (prepaid: the company's prepaid plan) is checked with the company, the
// name and address on the meter shown, the provider's fee said on top;
// paid, its prepaid token is shown to who may see the payment and kept
// sealed; the money log keeps it under utilities, with the fee as its own
// line. A meter whose side is not said is asked; a meter typed with no
// company said asks which; an unknown meter is refused ("We couldn't find
// that…"). Pending at iswallet, its four-field completed event is followed
// by a look up for the token. Staff buy within their limit; over it, the
// owner's OK.
func TestBuyElectricity(t *testing.T) {
	ctx := context.Background()
	w := newBillsWorld(t, "Bayo Stores")
	w.sv.PublishFees = true
	owner := w.owner
	owner.must(201, "POST", "/v1/saved", map[string]any{"kind": "place", "name": "shop", "title": "The shop", "details": map[string]any{"line": "12 Allen Avenue", "area": "Ikeja"}})
	owner.must(201, "POST", "/v1/saved/group", map[string]any{"name": "shop", "saved": map[string]any{"kind": "provider_account", "title": "Shop meter",
		"details": map[string]any{"type": "electricity", "provider": "Ikeja Electric", "number": iswallettest.KnownMeter}}})

	// The side not said: asked, with the company's plans.
	if got, id := w.say(t, owner, "pay light bill for @shop 10k"); id != "" || !strings.Contains(got, "Is it a prepaid or postpaid Ikeja Electric meter?") ||
		!strings.Contains(got, "Ikeja Electric Prepaid; Ikeja Electric Postpaid") || strings.Contains(got, "₦0") {
		t.Fatalf("which side: %q", got)
	}
	got, id := w.say(t, owner, "pay prepaid light bill for @shop 10k")
	for _, want := range []string{"₦10,000 Ikeja Electric prepaid electricity for @shop", "••5678", "ADEYEMI STORES", "12 Allen Avenue, Ikeja", "provider's fee of ₦100"} {
		if !strings.Contains(got, want) {
			t.Fatalf("the card %q lacks %q", got, want)
		}
	}
	if strings.Contains(got, iswallettest.KnownMeter) {
		t.Fatalf("the meter in full: %q", got)
	}
	w.buy(t, owner, w.key, id)
	x := w.payment(t, owner, id)
	b := billOf(x)
	if x["status"] != "paid" || x["purpose"] != "utilities" || b["meter_type"] != "prepaid" || b["token"] == nil || b["units"] != nil ||
		x["fee_kobo"] != float64(10_000) || x["fee_quote_kobo"] != float64(10_000) || b["fee_on_top"] != true || b["address"] != "12 Allen Avenue, Ikeja" ||
		b["product_code"] != "ikeja-electric-prepaid" {
		t.Fatalf("paid: %v", x)
	}
	token := b["token"].(string)
	ps := w.sv.Payments()
	if len(ps) != 1 || ps[0].FulfillmentToken != token || ps[0].PlanCode != "ikeja-electric-prepaid" {
		t.Fatalf("the token: %q, iswallet's %+v", token, ps)
	}
	// Kept sealed: the token is in no column as it is.
	var kept string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT token_sealed::text FROM payment_bills WHERE payment_id = $1`, id).Scan(&kept); err != nil || strings.Contains(kept, token) || !strings.Contains(kept, "$pii") {
		t.Fatalf("kept: %s %v", kept, err)
	}
	// On the receipt, and its PDF, with what holding it means: light is
	// often bought for someone else (bills-airtime.md, Settled).
	rc := owner.must(200, "GET", "/v1/payments/"+id+"/receipt", nil)
	if r := rc["receipt"].(map[string]any); r["token"] != token || r["meter"] != "••5678" || r["units"] != nil {
		t.Fatalf("the receipt: %v", rc)
	}
	st, _, raw := owner.getRaw(t, "/v1/payments/"+id+"/receipt/pdf")
	grouped := ""
	for i, c := range strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, token) {
		if i > 0 && i%4 == 0 {
			grouped += " "
		}
		grouped += string(c)
	}
	if st != 200 || !pdfDraws(t, raw, grouped) || !pdfDraws(t, raw, "Anyone holding this receipt") || !pdfDraws(t, raw, "Sent with Taskiem by Bayo Stores.") {
		t.Fatalf("the receipt's PDF: %d, token %q", st, grouped)
	}
	// Not in the list of payments, only on the payment itself.
	if list := stringOf(owner.must(200, "GET", "/v1/payments", nil)); strings.Contains(list, token) {
		t.Errorf("the token in the list")
	}
	if line := w.moneyLine(t, ps[0].ID); line != "utilities 1000000" {
		t.Errorf("the money log: %s", line)
	}
	var fee int64
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT amount_kobo FROM money_entries WHERE tenant_id = $1 AND reference = $2 AND kind = 'fee' AND category = 'bank charges'`,
		w.biz, ps[0].ID).Scan(&fee); err != nil || fee != 10_000 {
		t.Errorf("the fee's line: %d %v", fee, err)
	}

	// A meter typed with no company: asked which.
	if got, id := w.say(t, owner, "buy 5k electricity for meter "+iswallettest.KnownPostpaidMeter); id != "" || !strings.Contains(got, "Which electricity company?") ||
		!strings.Contains(got, "Ikeja Electric; Eko Electric") {
		t.Fatalf("which company: %q", got)
	}
	// Its company and side said: postpaid, checked on the postpaid plan.
	got, id = w.say(t, owner, "buy 5k ikeja postpaid electricity for meter "+iswallettest.KnownPostpaidMeter)
	if x := w.payment(t, owner, id); !strings.Contains(got, "postpaid") || billOf(x)["meter_type"] != "postpaid" || x["account_name"] != "ADA OBI" ||
		billOf(x)["product_code"] != "ikeja-electric-postpaid" {
		t.Fatalf("postpaid: %q %v", got, x)
	}
	// A prepaid meter said to be postpaid: not found on that side.
	if got, id := w.say(t, owner, "buy 5k ikeja postpaid electricity for meter "+iswallettest.KnownMeter); id != "" || !strings.Contains(got, "We couldn't find that meter number with Ikeja Electric") {
		t.Fatalf("the wrong side: %q", got)
	}
	// An unknown meter: refused, nothing prepared.
	if got, id := w.say(t, owner, "buy 5k ikeja prepaid electricity for meter 45000000000"); id != "" || !strings.Contains(got, "We couldn't find that meter number with Ikeja Electric") {
		t.Fatalf("an unknown meter: %q", got)
	}
	if e := owner.must(400, "POST", "/v1/bills/purchases", map[string]any{"category": "electricity", "biller_id": "eko-electric", "customer": "04100000000", "amount_kobo": 500_000,
		"meter_type": "prepaid"}); e["code"] != "invalid_customer" {
		t.Fatalf("an unknown meter by the API: %v", e)
	}
	// Not whole naira: refused before anything is sent.
	n := len(w.sv.Requests())
	if e := owner.must(400, "POST", "/v1/bills/purchases", map[string]any{"category": "electricity", "biller_id": "eko-electric", "customer": iswallettest.KnownEkoMeter,
		"amount_kobo": 500_050, "meter_type": "prepaid"}); e["code"] != "whole_naira" || !strings.Contains(fmt.Sprint(e["error"]), "₦5,000 or ₦5,001") {
		t.Fatalf("fractional: %v", e)
	}
	for _, r := range w.sv.Requests()[n:] {
		if strings.HasPrefix(r, "POST /v1/bills/") {
			t.Fatalf("sent: %v", w.sv.Requests()[n:])
		}
	}

	// Pending at iswallet: its completed event carries four fields and no
	// token, so the payment is looked up for it.
	w.sv.Next(iswallettest.Pending)
	pend := owner.must(201, "POST", "/v1/bills/purchases", map[string]any{"category": "electricity", "biller_id": "eko-electric", "customer": iswallettest.KnownEkoMeter,
		"amount_kobo": 300_000, "meter_type": "prepaid"})["payment"].(map[string]any)["id"].(string)
	w.buy(t, owner, w.key, pend)
	if x := w.payment(t, owner, pend); x["status"] != "sending" {
		t.Fatalf("pending: %v", x)
	}
	ps = w.sv.Payments()
	last := ps[len(ps)-1]
	n = len(w.sv.Requests())
	w.deliver(t)(w.sv.Complete(last.ID))
	p, _ := w.sv.Payment(last.ID)
	if x := w.payment(t, owner, pend); x["status"] != "paid" || billOf(x)["token"] != p.FulfillmentToken || p.FulfillmentToken == "" {
		t.Fatalf("the token looked up: %v, iswallet's %+v", x, p)
	}
	if !slices.Contains(w.sv.Requests()[n:], "GET /v1/bills/payments/"+last.ID) {
		t.Fatalf("not looked up: %v", w.sv.Requests()[n:])
	}
	// With the payment on the event, as iswallet proposes: no look up.
	w.sv.PaymentOnEvent = true
	pend = owner.must(201, "POST", "/v1/bills/purchases", map[string]any{"category": "electricity", "biller_id": "eko-electric", "customer": iswallettest.KnownEkoMeter,
		"amount_kobo": 400_000, "meter_type": "prepaid"})["payment"].(map[string]any)["id"].(string)
	w.buy(t, owner, w.key, pend)
	ps = w.sv.Payments()
	last = ps[len(ps)-1]
	n = len(w.sv.Requests())
	w.deliver(t)(w.sv.Complete(last.ID))
	p, _ = w.sv.Payment(last.ID)
	if x := w.payment(t, owner, pend); x["status"] != "paid" || billOf(x)["token"] != p.FulfillmentToken || slices.Contains(w.sv.Requests()[n:], "GET /v1/bills/payments/"+last.ID) {
		t.Fatalf("the token on the event: %v %v", x, w.sv.Requests()[n:])
	}
	w.sv.PaymentOnEvent = false
	w.sv.Next(iswallettest.Successful)

	// Staff buy for the business within their limit; over it, the owner's
	// OK in Approvals, and then it is bought.
	owner.must(201, "PUT", "/v1/roles/payer", map[string]any{"permissions": []string{"money.pay"}})
	clerk := w.member(t, owner, "clerk@bills.test", "payer")
	ckey := addPasskey(t, clerk, "Phone")
	owner.must(200, "PUT", "/v1/pay-limits/payer", map[string]any{"one_kobo": 2_000_000, "day_kobo": 3_000_000})
	small := clerk.must(201, "POST", "/v1/bills/purchases", map[string]any{"category": "electricity", "provider": "eko", "customer": iswallettest.KnownEkoMeter,
		"amount_kobo": 1_500_000, "meter_type": "prepaid"})["payment"].(map[string]any)["id"].(string)
	if got := w.buy(t, clerk, ckey, small); got["needs_ok"] != "" {
		t.Fatalf("within the limit: %v", got)
	}
	if x := w.payment(t, clerk, small); x["status"] != "paid" {
		t.Fatalf("staff's: %v", x)
	}
	big := clerk.must(201, "POST", "/v1/bills/purchases", map[string]any{"category": "electricity", "provider": "eko", "customer": iswallettest.KnownEkoMeter,
		"amount_kobo": 2_500_000, "meter_type": "prepaid"})["payment"].(map[string]any)["id"].(string)
	if got := w.buy(t, clerk, ckey, big); got["status"] != "waiting_ok" || got["needs_ok"] != "limit" {
		t.Fatalf("over the limit: %v", got)
	}
	before := len(w.sv.Payments())
	if x := w.payment(t, clerk, big); x["status"] != "waiting_ok" || before != 4 {
		t.Fatalf("bought before the owner's OK: %v", x)
	}
	run := w.payment(t, owner, big)["run_id"].(string)
	owner.must(200, "POST", "/v1/approvals/"+run+"/approve", map[string]any{"decision": "approved",
		"passkey": w.key.Assert(options(t, owner, "approval.decide", run+"/approve/approved")).JSON()})
	w.env.Drain(t)
	if x := w.payment(t, owner, big); x["status"] != "paid" || len(w.sv.Payments()) != before+1 {
		t.Fatalf("after the owner's OK: %v", x)
	}

	// On WhatsApp: the words and the link to confirm; once bought, the one
	// who asked is told there, with the token.
	on := "+2348031110009"
	w.bind(t, w.member(t, owner, "shop@bills.test", "payer"), on)
	said := w.waWorld.say(t, on, "buy 5k ikeja prepaid electricity for meter "+iswallettest.KnownMeter)
	if !strings.Contains(said, "Ready to buy ₦5,000 Ikeja Electric prepaid electricity") || !strings.Contains(said, "ADEYEMI STORES") || !strings.Contains(said, "/payments/") {
		t.Fatalf("on WhatsApp: %q", said)
	}
	var wa string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM payments WHERE tenant_id = $1 AND started_from = 'chat' ORDER BY created_at DESC LIMIT 1`, w.biz).Scan(&wa); err != nil {
		t.Fatal(err)
	}
	w.buy(t, owner, w.key, wa)
	before = len(w.graph.Sent(on))
	w.tick(t)
	if told := w.graph.Sent(on)[before:]; len(told) != 1 || !strings.Contains(told[0].Text, "Bought ₦5,000 Ikeja Electric prepaid electricity") || !strings.Contains(told[0].Text, "Token: ") {
		t.Fatalf("told on WhatsApp: %+v", told)
	}
}

// TV, and the outcomes: a bouquet renewed for a saved TV account, pending
// at iswallet (202) until its signed event says it is done; a bouquet not
// said is asked; one that fails by event takes no money (iswallet refunds
// it before it says so) and is tried again; the Pay sheet's lists (TV is
// iswallet's cable_tv) and check (a meter on the side said, or asked);
// not enough money, a limit and a biller withdrawn end the purchase failed
// with why; a business with no wallet is told it cannot buy yet.
func TestBuyTVAndTheOutcomes(t *testing.T) {
	w := newBillsWorld(t, "Chidi Homes")
	owner := w.owner
	owner.must(201, "POST", "/v1/saved", map[string]any{"kind": "provider_account", "name": "home", "title": "Home DStv",
		"details": map[string]any{"type": "tv", "provider": "DStv", "number": iswallettest.KnownDStv}})
	wallet := w.wallet(t)

	// The Pay sheet's lists, and a customer checked.
	if l := owner.must(200, "GET", "/v1/bills/billers?category=tv", nil)["billers"].([]any); len(l) != 2 {
		t.Fatalf("TV billers: %v", l)
	}
	owner.must(400, "GET", "/v1/bills/billers?category=gas", nil)
	// An airtime or data biller answers its network's prefixes, from
	// Taskiem's own table, so a number typed picks its network; TV and
	// electricity have none.
	for _, cat := range []string{"airtime", "data"} {
		var mtn map[string]any
		for _, b := range owner.must(200, "GET", "/v1/bills/billers?category="+cat, nil)["billers"].([]any) {
			if b.(map[string]any)["short_name"] == "MTN" {
				mtn = b.(map[string]any)
			}
		}
		ps, _ := mtn["prefixes"].([]any)
		if !slices.Contains(ps, any("0803")) || !slices.Contains(ps, any("0906")) || slices.Contains(ps, any("0802")) {
			t.Fatalf("MTN %s's prefixes: %v", cat, mtn)
		}
	}
	for _, cat := range []string{"electricity", "tv"} {
		for _, b := range owner.must(200, "GET", "/v1/bills/billers?category="+cat, nil)["billers"].([]any) {
			if _, ok := b.(map[string]any)["prefixes"]; ok {
				t.Fatalf("%s with prefixes: %v", cat, b)
			}
		}
	}
	// iswallet's billers say no least or most amount, only what the number
	// is called: offered all the same, with what the number is, bought by
	// plan, the provider's fee on top; one with no code is not offered.
	w.sv.AddBiller(iswallettest.Biller{Code: "startimes", Name: "StarTimes", Category: "cable_tv", CustomerRefLabel: "Smartcard number"})
	w.sv.AddBiller(iswallettest.Biller{Name: "No Code TV", Category: "cable_tv"})
	l := owner.must(200, "GET", "/v1/bills/billers?category=tv", nil)["billers"].([]any)
	if len(l) != 3 {
		t.Fatalf("TV billers: %v", l)
	}
	// No fee published for it: none spoken of (iswallet charges none
	// today); fee_on_top only once the provider gives one.
	if st := l[2].(map[string]any); st["id"] != "startimes" || st["category"] != "tv" || st["customer_field"] != "smartcard_number" || st["fixed_price"] != true ||
		st["fee_on_top"] != false || st["customer_ref_label"] != "Smartcard number" {
		t.Fatalf("StarTimes: %v", st)
	}
	for _, b := range owner.must(200, "GET", "/v1/bills/billers?category=airtime", nil)["billers"].([]any) {
		if b := b.(map[string]any); b["min_amount_kobo"] != float64(10_000) || b["max_amount_kobo"] != float64(0) || b["fee_on_top"] != false {
			t.Fatalf("an airtime biller: %v", b)
		}
	}
	// Every network withdrawn: nothing to buy, said so.
	for _, n := range []string{"mtn", "airtel", "glo", "9mobile"} {
		w.sv.Down(n, true)
	}
	if l, ok := owner.must(200, "GET", "/v1/bills/billers?category=airtime", nil)["billers"].([]any); !ok || len(l) != 0 {
		t.Fatalf("billers withdrawn: %v", l)
	}
	if got, id := w.say(t, owner, "recharge N500 MTN airtime to 08031234567"); id != "" || !strings.Contains(got, "Airtime isn't available just now. Try again later.") {
		t.Fatalf("airtime asked for in words: %q %q", got, id)
	}
	for _, n := range []string{"mtn", "airtel", "glo", "9mobile"} {
		w.sv.Down(n, false)
	}
	if l := owner.must(200, "GET", "/v1/bills/billers/gotv/products", nil)["products"].([]any); len(l) != 5 {
		t.Fatalf("bouquets: %v", l)
	}
	// A meter checked on the side said; neither said, asked which plan.
	if v := owner.must(200, "POST", "/v1/bills/validate", map[string]any{"biller_id": "ikeja-electric", "customer": iswallettest.KnownMeter, "meter_type": "prepaid"}); v["valid"] != true ||
		v["customer_name"] != "ADEYEMI STORES" || v["meter_type"] != "prepaid" || v["product_code"] != "ikeja-electric-prepaid" {
		t.Fatalf("a meter checked: %v", v)
	}
	if e := owner.must(409, "POST", "/v1/bills/validate", map[string]any{"biller_id": "ikeja-electric", "customer": iswallettest.KnownMeter}); e["code"] != "which_product" ||
		len(e["options"].([]any)) != 2 {
		t.Fatalf("a meter with no side: %v", e)
	}
	// A smartcard checked before its bouquet is chosen: iswallet wants a
	// plan for it, so it is asked with one of the biller's.
	if v := owner.must(200, "POST", "/v1/bills/validate", map[string]any{"biller_id": "dstv", "category": "tv", "customer": iswallettest.KnownDStv}); v["valid"] != true ||
		v["customer_name"] != "ADA OBI" || v["current_product"] != "dstv-padi" {
		t.Fatalf("a smartcard checked: %v", v)
	}
	if v := owner.must(200, "POST", "/v1/bills/validate", map[string]any{"biller_id": "dstv", "customer": "7000000000"}); v["valid"] != false {
		t.Fatalf("an unknown smartcard: %v", v)
	}

	// Pending, then done by iswallet's event.
	w.sv.Next(iswallettest.Pending)
	got, id := w.say(t, owner, "renew DStv compact for @home")
	if !strings.Contains(got, "DStv Compact for @home") || !strings.Contains(got, "ADA OBI") || !strings.Contains(got, "••3456") {
		t.Fatalf("the card: %q", got)
	}
	w.buy(t, owner, w.key, id)
	if x := w.payment(t, owner, id); x["status"] != "sending" || x["amount_kobo"] != float64(1_900_000) {
		t.Fatalf("pending: %v", x)
	}
	ps := w.sv.Payments()
	w.deliver(t)(w.sv.Complete(ps[0].ID))
	if x := w.payment(t, owner, id); x["status"] != "paid" || x["purpose"] != "subscriptions" {
		t.Fatalf("done by the event: %v", x)
	}
	if line := w.moneyLine(t, ps[0].ID); line != "subscriptions 1900000" {
		t.Errorf("the money log: %s", line)
	}

	// No bouquet said: asked, with the bouquets.
	if got, id := w.say(t, owner, "pay GOtv for "+iswallettest.KnownGOtv); id != "" || !strings.Contains(got, "Which GOtv bouquet?") || !strings.Contains(got, "GOtv Jinja ₦3,900") {
		t.Fatalf("which bouquet: %q", got)
	}
	if e := owner.must(409, "POST", "/v1/bills/purchases", map[string]any{"category": "tv", "biller_id": "gotv", "customer": iswallettest.KnownGOtv}); e["code"] != "which_product" ||
		len(e["options"].([]any)) != 5 {
		t.Fatalf("which bouquet by the API: %v", e)
	}

	// Failed by its event: the money back, and Try again.
	before := w.sv.Balance(wallet)
	jinja := owner.must(201, "POST", "/v1/bills/purchases", map[string]any{"category": "tv", "biller_id": "gotv", "product_code": "gotv-jinja",
		"customer": iswallettest.KnownGOtv})["payment"].(map[string]any)["id"].(string)
	w.buy(t, owner, w.key, jinja)
	// Bought from the Pay sheet: its line in the person's chat diary.
	var diary int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM chat_history WHERE payment_id = $1 AND kind = 'diary'`, jinja).Scan(&diary); err != nil || diary != 1 {
		t.Errorf("the diary line: %d %v", diary, err)
	}
	ps = w.sv.Payments()
	w.deliver(t)(w.sv.Fail(ps[len(ps)-1].ID, "FULFILLMENT_FAILED"))
	if x := w.payment(t, owner, jinja); x["status"] != "failed" || w.sv.Balance(wallet) != before {
		t.Fatalf("failed: %v, balance %d then %d", x, before, w.sv.Balance(wallet))
	}
	again := owner.must(201, "POST", "/v1/payments/"+jinja+"/again", nil)["payment"].(map[string]any)
	if again["status"] != "prepared" || again["kind"] != "bill" || billOf(again)["product_code"] != "gotv-jinja" || again["id"] == jinja {
		t.Fatalf("tried again: %v", again)
	}
	owner.must(200, "POST", "/v1/payments/"+again["id"].(string)+"/cancel", nil)

	// Paid at once (200): done when it returns, no event waited for.
	w.sv.Next(iswallettest.Successful)
	padi := owner.must(201, "POST", "/v1/bills/purchases", map[string]any{"category": "tv", "biller_id": "dstv", "product_code": "dstv-padi",
		"payee": "home"})["payment"].(map[string]any)["id"].(string)
	// No fee known: none spoken of.
	if x := w.payment(t, owner, padi); billOf(x)["fee_on_top"] != false || x["fee_quote_kobo"] != nil {
		t.Fatalf("the fee said: %v", x)
	}
	w.buy(t, owner, w.key, padi)
	if x := w.payment(t, owner, padi); x["status"] != "paid" {
		t.Fatalf("paid at once: %v", x)
	}

	// A limit at iswallet: failed, with why, nothing taken.
	limited := owner.must(201, "POST", "/v1/bills/purchases", map[string]any{"category": "airtime", "customer": "08031234567", "amount_kobo": 20_000})["payment"].(map[string]any)["id"].(string)
	w.sv.RefuseNextBill("LIMIT_EXCEEDED")
	w.buy(t, owner, w.key, limited)
	if x := w.payment(t, owner, limited); x["status"] != "failed" || !strings.Contains(fmt.Sprint(x["reason"]), "limit") {
		t.Fatalf("a limit: %v", x)
	}

	// Not enough money when it is paid: failed, with why, nothing taken.
	short := owner.must(201, "POST", "/v1/bills/purchases", map[string]any{"category": "airtime", "customer": "08031234567", "amount_kobo": 20_000})["payment"].(map[string]any)["id"].(string)
	owner.must(202, "POST", "/v1/payments/"+short+"/confirm", map[string]any{"passkey": stepUp(t, owner, w.key, "money.pay", "payment:"+short)})
	w.sv.SetBalance(wallet, 10_000)
	w.env.Drain(t)
	if x := w.payment(t, owner, short); x["status"] != "failed" || !strings.Contains(fmt.Sprint(x["reason"]), "not enough money") || w.sv.Balance(wallet) != 10_000 {
		t.Fatalf("not enough money: %v", x)
	}
	// And refused before, when the balance shows it.
	if e := owner.must(409, "POST", "/v1/bills/purchases", map[string]any{"category": "airtime", "customer": "08031234567", "amount_kobo": 50_000}); e["code"] != "short" {
		t.Fatalf("short when prepared: %v", e)
	}
	w.sv.SetBalance(wallet, 50_000_000)
	// A biller withdrawn when it is paid: failed, "unavailable right now",
	// nothing taken.
	down := owner.must(201, "POST", "/v1/bills/purchases", map[string]any{"category": "airtime", "provider": "mtn", "customer": "08031234567", "amount_kobo": 30_000})["payment"].(map[string]any)["id"].(string)
	owner.must(202, "POST", "/v1/payments/"+down+"/confirm", map[string]any{"passkey": stepUp(t, owner, w.key, "money.pay", "payment:"+down)})
	w.sv.Down("mtn", true)
	w.env.Drain(t)
	if x := w.payment(t, owner, down); x["status"] != "failed" || w.sv.Balance(wallet) != 50_000_000 || !strings.Contains(fmt.Sprint(x["reason"]), "unavailable right now") {
		t.Fatalf("a biller withdrawn: %v", x)
	}
	w.sv.Down("mtn", false)

	// A business with no Taskiem wallet: told it cannot buy yet.
	other := w.tenant(t, "Dayo Prints", "dayo@bills.test")
	other.must(409, "POST", "/v1/bills/purchases", map[string]any{"category": "airtime", "customer": "08031234567", "amount_kobo": 50_000})
	if got := taskiemSays(t, other, "renew DStv compact for 7027123456"); !strings.Contains(got, "Receive money with Taskiem") {
		t.Fatalf("no wallet: %q", got)
	}
}
