package api_test

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/connectors/iswallet"
	"github.com/israel-duff/taskiem/connectors/iswallet/iswallettest"
	payconn "github.com/israel-duff/taskiem/connectors/payments"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/people"
	"github.com/israel-duff/taskiem/engine/peoplechats"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/engine/webauthn"
)

// pay5World is a business with a shop (Mama's Kitchen), people chatting,
// and Taskiem's own iswallet client as the stand-in: paying a business's
// order and invoice and a friend's share card from a person's wallet
// (docs/spec/personal-money.md, phase 5).
type pay5World struct {
	*peopleWorld
	sv    *iswallettest.Server
	rails *chatRails
}

func newPay5World(t *testing.T) *pay5World {
	t.Helper()
	w := newPeopleWorld(t)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	sv, srv := iswallettest.Start(t)
	sv.Secret = billsSecret
	sv.Names = map[string]string{"9900112233": "Mama's Kitchen / Tolu"}
	for _, c := range []*connector.Connector{iswallet.New(iswallet.Options{BaseURL: srv.URL, TestURL: srv.URL}), payconn.New(w.srv.PaymentsOps())} {
		if err := w.env.Registry.Register(c); err != nil {
			t.Fatal(err)
		}
	}
	w.env.Vault.Platform = secrets.PlatformClients{"iswallet": {"test": {"api_key": "isw_platform_test", "shared_client": "true"}}}
	w.srv.AccountRails = &invoicing.RegistryRails{Pool: w.env.DB.App, Registry: w.env.Registry, Vault: w.env.Vault, Guard: w.env.Egress}
	w.env.Store.MoneyLog = &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.srv.Orders.MoneyLog = &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.env.Store.PayoutSent = &links.Payments{Pool: w.env.DB.App}
	// The business's provider gives one-time account numbers for its
	// invoices and orders (as the pay link would).
	rails := &chatRails{}
	w.srv.Invoices.Rails = rails
	w.srv.Orders.IssueTransfer = func(ctx context.Context, tenant, order uuid.UUID, connection string, amount int64, description string, payer map[string]any, minutes int) error {
		_, err := w.srv.Invoices.IssueForOrder(ctx, tenant, order, invoicing.OrderTransfer{Connection: connection, AmountKobo: amount, Description: description, Payer: payer, Minutes: minutes})
		return err
	}
	return &pay5World{peopleWorld: w, sv: sv, rails: rails}
}

// walletPerson signs a person in by phone on a proved phone, named, with
// their wallet opened and a PIN when pin.
func (w *pay5World) walletPerson(t *testing.T, number, name string, wallet, pin bool) (*client, uuid.UUID) {
	t.Helper()
	device := appDevice(uuid.NewSHA1(uuid.NameSpaceOID, []byte(number)).String())
	anon := &client{t: t, base: w.base}
	anon.must(202, "POST", "/v1/auth/phone/start", map[string]any{"phone": number, "via": "sms"})
	out := anon.must(200, "POST", "/v1/auth/phone/verify", map[string]any{"phone": number, "code": w.sms.code(t, number), "bearer": true, "device": device})
	if out["status"] == "new" {
		out = anon.must(201, "POST", "/v1/auth/phone/create", map[string]any{"ticket": out["ticket"], "name": name, "adult": true, "terms": true, "bearer": true, "device": device})
	}
	c := &client{t: t, base: w.base, token: out["token"].(string)}
	id := userID(t, c)
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE users SET name = $2 WHERE id = $1`, id, name); err != nil {
		t.Fatal(err)
	}
	if wallet {
		c.must(201, "POST", "/v1/me/wallet", map[string]any{"email": strings.TrimPrefix(number, "+") + "@you.test", "bvn": "22212345678"})
	}
	if pin {
		if _, err := w.env.DB.Admin.Exec(context.Background(), `SELECT taskiem_wa_pin_set($1, $2)`, id, pinHash(fpPin)); err != nil {
			t.Fatal(err)
		}
	}
	return c, id
}

func (w *pay5World) one(t *testing.T, q string, args ...any) any {
	t.Helper()
	var v any
	if err := w.env.DB.Admin.QueryRow(context.Background(), q, args...).Scan(&v); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return v
}

func (w *pay5World) count(t *testing.T, q string, args ...any) int {
	t.Helper()
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), q, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return n
}

// order places an order of one Jollof rice from the person's chat with
// Mama's Kitchen, waiting for its payment at ordering.
func (w *pay5World) order(t *testing.T, c *client, chat string) string {
	t.Helper()
	var item string
	for _, x := range c.must(200, "GET", "/v1/me/chats/"+chat+"/shop", nil)["items"].([]any) {
		if x.(map[string]any)["name"] == "Jollof rice" {
			item = x.(map[string]any)["id"].(string)
		}
	}
	o := c.must(201, "POST", "/v1/me/chats/"+chat+"/orders", map[string]any{"lines": []any{map[string]any{"item_id": item, "quantity": 1}}, "fulfilment": "pickup"},
		"Idempotency-Key", uuid.NewString())["order"].(map[string]any)
	ref := o["reference"].(string)
	if err := w.srv.Orders.Drain(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE storefront_orders SET payment = 'at_order', status = 'awaiting_payment', expires_at = now() + interval '1 day'
		WHERE tenant_id = $1 AND reference = $2`, w.biz, ref); err != nil {
		t.Fatal(err)
	}
	return ref
}

// invoice sends Tolu an invoice of amount from Mama's Kitchen.
func (w *pay5World) invoice(t *testing.T, phone string, amount int64) string {
	t.Helper()
	x := w.owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Tolu", "phone": phone}, "amount_kobo": amount}, "Idempotency-Key", uuid.NewString())
	w.owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", uuid.NewString())
	return x["id"].(string)
}

// pay confirms a payment on You with the PIN and runs it.
func (w *pay5World) pay(t *testing.T, c *client, id string) map[string]any {
	t.Helper()
	c.must(202, "POST", "/v1/me/payments/"+id+"/confirm", map[string]any{"pin": fpPin})
	w.env.Drain(t)
	return c.must(200, "GET", "/v1/me/payments/"+id, nil)["payment"].(map[string]any)
}

func pays(t *testing.T, x map[string]any) map[string]any {
	t.Helper()
	p, ok := x["pays"].(map[string]any)
	if !ok {
		t.Fatalf("no pays: %v", x)
	}
	return p
}

func orderRow(t *testing.T, list []any, ref string) map[string]any {
	t.Helper()
	for _, x := range list {
		if m := x.(map[string]any); m["reference"] == ref {
			return m
		}
	}
	t.Fatalf("no order %s in %v", ref, list)
	return nil
}

// An order and an invoice paid from the wallet (§10.1): to the business's
// collection account by bank while it has no Taskiem wallet (its matching
// counts it, as any payment into it), then wallet to wallet, free, its
// line counted towards the order or invoice and matched, once; the
// refusals in plain words with their codes; one key, one payment; two
// confirms at once, one paid.
func TestYouPayOrderAndInvoice(t *testing.T) {
	ctx := context.Background()
	w := newPay5World(t)
	tolu, toluID := w.walletPerson(t, "+2348031150001", "Tolu Ade", true, true)
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	var space uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT tenant_id FROM money_spaces WHERE user_id = $1`, toluID).Scan(&space); err != nil {
		t.Fatal(err)
	}

	// Offered where the order can be paid, to a person whose wallet can pay.
	ref := w.order(t, tolu, chat)
	if o := orderRow(t, tolu.must(200, "GET", "/v1/me/orders", nil)["orders"].([]any), ref); o["pay"] != true || o["pay_from_wallet"] != true {
		t.Fatalf("Pay from my wallet not offered: %v", o)
	}
	if o := orderRow(t, tolu.must(200, "GET", "/v1/me/chats/"+chat+"/orders", nil)["orders"].([]any), ref); o["pay_from_wallet"] != true {
		t.Fatalf("not offered in the chat's orders: %v", o)
	}
	if p := tolu.must(200, "GET", "/v1/me/orders/"+w.biz.String()+"/"+ref+"/pay", nil); p["pay_from_wallet"] != true {
		t.Fatalf("not offered with the pay link: %v", p)
	}
	due := int64(450000)

	// Not one thing, a payee with it, another amount than is due.
	tolu.must(400, "POST", "/v1/me/payments", map[string]any{"order": map[string]any{"business_id": w.biz, "reference": ref}, "account_number": "0123456789", "bank_name": "GTBank"})
	if e := tolu.must(400, "POST", "/v1/me/payments", map[string]any{"order": map[string]any{"business_id": w.biz, "reference": ref},
		"invoice": map[string]any{"chat_id": chat, "invoice_id": uuid.NewString()}}); e["code"] != "pays" {
		t.Fatalf("two things: %v", e)
	}
	if e := tolu.must(409, "POST", "/v1/me/payments", map[string]any{"order": map[string]any{"business_id": w.biz, "reference": ref}, "amount_kobo": 100000}); e["code"] != "amount_changed" || !strings.Contains(e["error"].(string), "₦4,500") {
		t.Fatalf("another amount: %v", e)
	}
	// Someone else's order; someone with no wallet.
	ola, _ := w.walletPerson(t, "+2348031150002", "Ola Bello", true, true)
	if e := ola.must(404, "POST", "/v1/me/payments", map[string]any{"order": map[string]any{"business_id": w.biz, "reference": ref}}); e["code"] != "not_found" {
		t.Fatalf("Ola paid Tolu's order: %v", e)
	}
	bisi, _ := w.walletPerson(t, "+2348031150003", "Bisi Ade", false, false)
	if e := bisi.must(409, "POST", "/v1/me/payments", map[string]any{"order": map[string]any{"business_id": w.biz, "reference": ref}}); e["code"] != "no_wallet" {
		t.Fatalf("no wallet: %v", e)
	}

	// The business has no Taskiem wallet: the order's own account number,
	// by bank, once per key.
	body := map[string]any{"order": map[string]any{"business_id": w.biz, "reference": ref}, "amount_kobo": due}
	x := tolu.must(201, "POST", "/v1/me/payments", body, "Idempotency-Key", "p5-order-1")["payment"].(map[string]any)
	if x["route"] != "bank" || x["account"] != "••2233" || x["amount_kobo"] != float64(due) || pays(t, x)["kind"] != "order" || pays(t, x)["reference"] != ref ||
		!strings.Contains(pays(t, x)["title"].(string), "Mama's Kitchen") {
		t.Fatalf("by bank: %v", x)
	}
	// What it is for, in its own words wherever it shows: never "Other".
	if x["purpose"] != "other" || x["purpose_note"] != "Order "+ref+" from Mama's Kitchen" || pays(t, x)["title"] != x["purpose_note"] {
		t.Fatalf("what it is for: %v %v", x["purpose_note"], pays(t, x)["title"])
	}
	if again := tolu.must(200, "POST", "/v1/me/payments", body, "Idempotency-Key", "p5-order-1")["payment"].(map[string]any); again["id"] != x["id"] {
		t.Fatalf("the same key again: %v", again)
	}
	if e := tolu.must(409, "POST", "/v1/me/payments", map[string]any{"order": map[string]any{"business_id": w.biz, "reference": ref}}, "Idempotency-Key", "p5-order-1"); e["code"] != "key_reused" {
		t.Fatalf("the key for another request: %v", e)
	}
	p := w.pay(t, tolu, x["id"].(string))
	if p["status"] != "paid" {
		t.Fatalf("paid by bank: %v", p)
	}
	if out := w.sv.Outflows(); len(out) != 1 || out[0].AccountNumber != "9900112233" || out[0].AmountKobo != due {
		t.Fatalf("the payout: %+v", out)
	}
	if n := w.count(t, `SELECT count(*) FROM you_pays WHERE payment_id = $1 AND outcome = 'by_bank' AND settled_at IS NOT NULL`, x["id"]); n != 1 {
		t.Fatal("not settled by bank")
	}
	// The business's provider tells of the money in its account number: its
	// matching counts it towards the order, once.
	var orderID, account uuid.UUID
	var pid string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT o.id, a.id, a.payment_id FROM storefront_orders o JOIN customer_invoice_accounts a ON a.order_id = o.id
		WHERE o.tenant_id = $1 AND o.reference = $2`, w.biz, ref).Scan(&orderID, &account, &pid); err != nil {
		t.Fatal(err)
	}
	if err := w.srv.Orders.TransferReceived(ctx, w.biz, orderID, pid, "paystack/main", due, account); err != nil {
		t.Fatal(err)
	}
	if w.one(t, `SELECT paid_at IS NOT NULL FROM storefront_orders WHERE id = $1`, orderID) != true {
		t.Fatal("the order is not paid")
	}
	if e := tolu.must(409, "POST", "/v1/me/payments", map[string]any{"order": map[string]any{"business_id": w.biz, "reference": ref}}); e["code"] != "already_paid" {
		t.Fatalf("paid again: %v", e)
	}
	if o := orderRow(t, tolu.must(200, "GET", "/v1/me/orders", nil)["orders"].([]any), ref); o["pay_from_wallet"] != false {
		t.Fatalf("offered once paid: %v", o)
	}

	// An invoice, by bank to its account number; the number expiring
	// between preparing and confirming cancels it.
	inv := w.invoice(t, "+2348031150001", 1_200_000)
	tpath := "/v1/me/chats/" + chat + "/invoices/" + inv + "/transfer"
	if got := tolu.must(200, "GET", tpath, nil); got["pay_from_wallet"] != true {
		t.Fatalf("an invoice's Pay from my wallet: %v", got)
	}
	if e := ola.must(404, "POST", "/v1/me/payments", map[string]any{"invoice": map[string]any{"chat_id": chat, "invoice_id": inv}}); e["code"] != "not_found" {
		t.Fatalf("another's invoice: %v", e)
	}
	ix := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"invoice": map[string]any{"chat_id": chat, "invoice_id": inv}})["payment"].(map[string]any)
	if ix["route"] != "bank" || ix["amount_kobo"] != float64(1_200_000) || pays(t, ix)["kind"] != "invoice" {
		t.Fatalf("an invoice by bank: %v", ix)
	}
	if title, _ := pays(t, ix)["title"].(string); !strings.HasPrefix(title, "Invoice ") || strings.HasSuffix(title, "from them") {
		t.Fatalf("the invoice is not said by its business's name: %q", title)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE customer_invoice_accounts SET expires_at = now() - interval '1 minute' WHERE invoice_id = $1`, inv); err != nil {
		t.Fatal(err)
	}
	if e := tolu.must(409, "POST", "/v1/me/payments/"+ix["id"].(string)+"/confirm", map[string]any{"pin": fpPin}); e["code"] != "changed" {
		t.Fatalf("an expired number: %v", e)
	}
	if st := tolu.must(200, "GET", "/v1/me/payments/"+ix["id"].(string), nil)["payment"].(map[string]any)["status"]; st != "cancelled" {
		t.Fatalf("not cancelled: %v", st)
	}
	ix = tolu.must(201, "POST", "/v1/me/payments", map[string]any{"invoice": map[string]any{"chat_id": chat, "invoice_id": inv}})["payment"].(map[string]any)
	if p := w.pay(t, tolu, ix["id"].(string)); p["status"] != "paid" {
		t.Fatalf("the invoice paid by bank: %v", p)
	}

	// Now the business opens its Taskiem wallet: wallet to wallet, free.
	w.owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "owner@mamas.test", "bvn": "22212345678"})
	ref2 := w.order(t, tolu, chat)
	x1 := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"order": map[string]any{"business_id": w.biz, "reference": ref2}})["payment"].(map[string]any)
	x2 := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"order": map[string]any{"business_id": w.biz, "reference": ref2}})["payment"].(map[string]any)
	if x1["route"] != "wallet" || x1["fee_quote_kobo"] != float64(0) || x1["amount_kobo"] != float64(due) {
		t.Fatalf("wallet to wallet: %v", x1)
	}
	if p := w.pay(t, tolu, x1["id"].(string)); p["status"] != "paid" || pays(t, p)["settled"] != true {
		t.Fatalf("paid wallet to wallet: %v", p)
	}
	// The business's line: counted towards the order, matched, once.
	var entry uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM money_entries WHERE tenant_id = $1 AND direction = 'in' AND kind = 'account_credit' AND amount_kobo = $2`, w.biz, due).Scan(&entry); err != nil {
		t.Fatalf("the business's line: %v", err)
	}
	if st := w.one(t, `SELECT state FROM money_match_state WHERE entry_id = $1`, entry); st != "matched" {
		t.Fatalf("the line is %v", st)
	}
	orderPaid := func(ref string) int {
		return w.count(t, `SELECT count(*) FROM storefront_order_payments p JOIN storefront_orders o ON o.id = p.order_id WHERE o.tenant_id = $1 AND o.reference = $2 AND p.undoes IS NULL`, w.biz, ref)
	}
	if orderPaid(ref2) != 1 || w.one(t, `SELECT paid_at IS NOT NULL FROM storefront_orders WHERE tenant_id = $1 AND reference = $2`, w.biz, ref2) != true {
		t.Fatal("the order is not paid by its line")
	}
	if w.one(t, `SELECT outcome FROM you_pays WHERE payment_id = $1`, x1["id"]) != "counted" {
		t.Fatal("not settled as counted")
	}
	// Matching again changes nothing: no second count, no leak.
	m := &matching.Matcher{Invoices: w.srv.Invoices, Orders: w.srv.Orders, PII: w.env.Vault}
	if err := m.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if orderPaid(ref2) != 1 || w.one(t, `SELECT state FROM money_match_state WHERE entry_id = $1`, entry) != "matched" {
		t.Fatal("counted again")
	}
	// The other payment prepared for it: refused, and let go.
	if e := tolu.must(409, "POST", "/v1/me/payments/"+x2["id"].(string)+"/confirm", map[string]any{"pin": fpPin}); e["code"] != "already_paid" {
		t.Fatalf("a second payment of a paid order: %v", e)
	}
	// In the person's Transactions; the business's too.
	found := false
	for _, e := range tolu.must(200, "GET", "/v1/me/transactions", nil)["entries"].([]any) {
		if e.(map[string]any)["amount_kobo"] == float64(due) && e.(map[string]any)["direction"] == "out" {
			found = true
		}
	}
	if !found {
		t.Fatal("not in Tolu's transactions")
	}

	// An invoice wallet to wallet: counted, matched, paid.
	inv2 := w.invoice(t, "+2348031150001", 700_000)
	iw := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"invoice": map[string]any{"chat_id": chat, "invoice_id": inv2}, "amount_kobo": 700_000})["payment"].(map[string]any)
	if iw["route"] != "wallet" {
		t.Fatalf("an invoice wallet to wallet: %v", iw)
	}
	if p := w.pay(t, tolu, iw["id"].(string)); p["status"] != "paid" {
		t.Fatalf("paid: %v", p)
	}
	if w.one(t, `SELECT status FROM customer_invoices WHERE id = $1`, inv2) != "paid" ||
		w.count(t, `SELECT count(*) FROM customer_invoice_payments WHERE invoice_id = $1`, inv2) != 1 {
		t.Fatal("the invoice is not paid once")
	}
	if e := tolu.must(409, "POST", "/v1/me/payments", map[string]any{"invoice": map[string]any{"chat_id": chat, "invoice_id": inv2}}); e["code"] != "already_paid" {
		t.Fatalf("a paid invoice: %v", e)
	}
	if got := tolu.must(200, "GET", "/v1/me/chats/"+chat+"/invoices/"+inv2+"/transfer", nil); got["pay_from_wallet"] != false {
		t.Fatalf("offered once paid: %v", got)
	}

	// A cancelled order (an invoice is in naira only: 00197; another
	// currency's refusal is held by TestYouPaysCurrency).
	ref3 := w.order(t, tolu, chat)
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET status = 'cancelled' WHERE tenant_id = $1 AND reference = $2`, w.biz, ref3); err != nil {
		t.Fatal(err)
	}
	if e := tolu.must(409, "POST", "/v1/me/payments", map[string]any{"order": map[string]any{"business_id": w.biz, "reference": ref3}}); e["code"] != "closed" {
		t.Fatalf("a cancelled order: %v", e)
	}

	// Two payments of one order confirmed at once: one goes.
	ref4 := w.order(t, tolu, chat)
	a := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"order": map[string]any{"business_id": w.biz, "reference": ref4}})["payment"].(map[string]any)
	b := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"order": map[string]any{"business_id": w.biz, "reference": ref4}})["payment"].(map[string]any)
	sts, bodies := at(
		func() (int, map[string]any) {
			return tolu.do("POST", "/v1/me/payments/"+a["id"].(string)+"/confirm", map[string]any{"pin": fpPin})
		},
		func() (int, map[string]any) {
			return tolu.do("POST", "/v1/me/payments/"+b["id"].(string)+"/confirm", map[string]any{"pin": fpPin})
		})
	ok := 0
	for i, st := range sts {
		switch {
		case st == 202:
			ok++
		case st == 409 && (bodies[i]["code"] == "being_paid" || bodies[i]["code"] == "already_paid"):
		default:
			t.Fatalf("two confirms: %v %v", sts, bodies)
		}
	}
	if ok != 1 {
		t.Fatalf("two confirms: %v %v", sts, bodies)
	}
	w.env.Drain(t)
	if orderPaid(ref4) != 1 {
		t.Fatal("paid twice")
	}

	// On hold: nothing offered, nothing paid.
	ref5 := w.order(t, tolu, chat)
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE tenants SET status = 'suspended' WHERE id = $1`, space); err != nil {
		t.Fatal(err)
	}
	if o := orderRow(t, tolu.must(200, "GET", "/v1/me/orders", nil)["orders"].([]any), ref5); o["pay"] != true || o["pay_from_wallet"] != false {
		t.Fatalf("offered on hold: %v", o)
	}
	if e := tolu.must(423, "POST", "/v1/me/payments", map[string]any{"order": map[string]any{"business_id": w.biz, "reference": ref5}}); e["code"] != "on_hold" {
		t.Fatalf("on hold: %v", e)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE tenants SET status = 'active' WHERE id = $1`, space); err != nil {
		t.Fatal(err)
	}
	// Everything settled as it ended: the sweep finds nothing left.
	if n, err := w.srv.SettleYouPays(ctx); err != nil || n != 0 || w.count(t, `SELECT count(*) FROM you_pays WHERE state = 'paid' AND settled_at IS NULL`) != 0 {
		t.Fatalf("left to settle: %d %v", n, err)
	}
}

// A friend's share card paid from the wallet (§10.1, §10.2): wallet to
// wallet to a friend with a Taskiem wallet, by bank to the bank account a
// friend without one saved (named by the bank), refused for a friend with
// neither (the card stays); marked paid on both sides once, with a line in
// the chat; offered only to whom it is for; and the Taskiem chat's words.
func TestYouPayShare(t *testing.T) {
	ctx := context.Background()
	w := newPay5World(t)
	tolu, toluID := w.walletPerson(t, "+2348031150011", "Tolu Ade", true, true)
	ada, adaID := w.walletPerson(t, "+2348031150012", "Ada Obi", true, false)
	bisi, bisiID := w.walletPerson(t, "+2348031150013", "Bisi Ola", false, false)
	chidi, chidiID := w.walletPerson(t, "+2348031150014", "Chidi Eze", false, false)
	_ = adaID
	// Each friend's chat with Tolu, accepted.
	chats := map[uuid.UUID][2]string{}
	for _, f := range []struct {
		c  *client
		id uuid.UUID
	}{{ada, adaID}, {bisi, bisiID}, {chidi, chidiID}} {
		theirs := chatWith(t, f.c, toluID)
		send(t, f.c, theirs, "Hi Tolu")
		var mine string
		for _, r := range listOf(t, tolu, "/v1/me/people/requests", "requests") {
			mine = r["id"].(string)
		}
		tolu.must(200, "POST", "/v1/me/people/"+mine+"/accept", nil)
		chats[f.id] = [2]string{theirs, mine}
	}
	share := func(c *client, chat, what string) string {
		t.Helper()
		return c.must(201, "POST", "/v1/me/people/"+chat+"/messages", map[string]any{"card": map[string]any{"type": "split", "amount_kobo": 300000, "what": what,
			"pay_to": map[string]any{"bank": "GTBank", "account_number": "0123456789", "account_name": "Typed Name"}}})["id"].(string)
	}
	cardOf := func(c *client, chat, id string) map[string]any {
		t.Helper()
		for _, m := range messagesOf(t, c, chat) {
			if m["id"] == id {
				return m["card"].(map[string]any)
			}
		}
		t.Fatalf("no message %s", id)
		return nil
	}

	// Ada has a wallet: wallet to wallet, free.
	adaShare := share(ada, chats[adaID][0], "The cake")
	if c := cardOf(tolu, chats[adaID][1], adaShare); c["pay_from_wallet"] != true {
		t.Fatalf("not offered to Tolu: %v", c)
	}
	if c := cardOf(ada, chats[adaID][0], adaShare); c["pay_from_wallet"] != nil {
		t.Fatalf("offered to its sender: %v", c)
	}
	if e := ada.must(409, "POST", "/v1/me/payments", map[string]any{"share": map[string]any{"chat_id": chats[adaID][0], "message_id": adaShare}}); e["code"] != "own_share" {
		t.Fatalf("Ada pays her own: %v", e)
	}
	x := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"share": map[string]any{"chat_id": chats[adaID][1], "message_id": adaShare}, "amount_kobo": 300000})["payment"].(map[string]any)
	if x["route"] != "wallet" || x["amount_kobo"] != float64(300000) || pays(t, x)["kind"] != "share" || strings.Contains(stringOf(x), "0123456789") {
		t.Fatalf("to Ada's wallet: %v", x)
	}
	if pays(t, x)["title"] != "Your share: The cake" || x["purpose_note"] != "Your share: The cake" {
		t.Fatalf("what it is for: %v %v", x["purpose_note"], pays(t, x)["title"])
	}
	if p := w.pay(t, tolu, x["id"].(string)); p["status"] != "paid" || pays(t, p)["settled"] != true {
		t.Fatalf("paid: %v", p)
	}
	if c := cardOf(ada, chats[adaID][0], adaShare); c["paid"] != true || c["paid_by_me"] != false {
		t.Fatalf("Ada does not see it paid: %v", c)
	}
	if c := cardOf(tolu, chats[adaID][1], adaShare); c["paid"] != true || c["paid_by_me"] != true || c["pay_from_wallet"] != nil {
		t.Fatalf("Tolu does not see it paid: %v", c)
	}
	line := false
	for _, m := range messagesOf(t, ada, chats[adaID][0]) {
		if m["body"] == "Paid ₦3,000 from my Taskiem wallet." && m["mine"] == false {
			line = true
		}
	}
	if !line {
		t.Fatal("no line in Ada's chat")
	}
	if e := tolu.must(409, "POST", "/v1/me/payments", map[string]any{"share": map[string]any{"chat_id": chats[adaID][1], "message_id": adaShare}}); e["code"] != "already_paid" {
		t.Fatalf("paid again: %v", e)
	}
	if w.count(t, `SELECT count(*) FROM money_entries e JOIN money_spaces m ON m.tenant_id = e.tenant_id WHERE m.user_id = $1 AND e.direction = 'in' AND e.amount_kobo = 300000`, adaID) != 1 {
		t.Fatal("Ada's wallet has no line")
	}

	// Bisi has no wallet but her bank account, named by the bank: by bank,
	// to it (not to what the card typed).
	w.sv.Names["2233445566"] = "Bisi Ola"
	bisi.must(200, "PUT", "/v1/me/payout-account", map[string]any{"bank": "GTBank", "bank_code": "058", "account_number": "2233445566", "account_name": ""})
	bisiShare := share(bisi, chats[bisiID][0], "Fuel")
	bx := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"share": map[string]any{"chat_id": chats[bisiID][1], "message_id": bisiShare}})["payment"].(map[string]any)
	if bx["route"] != "bank" || bx["account"] != "••5566" || strings.Contains(stringOf(bx), "2233445566") {
		t.Fatalf("to Bisi's bank account: %v", bx)
	}
	before := len(w.sv.Outflows())
	if p := w.pay(t, tolu, bx["id"].(string)); p["status"] != "paid" {
		t.Fatalf("paid by bank: %v", p)
	}
	if out := w.sv.Outflows(); len(out) != before+1 || out[len(out)-1].AccountNumber != "2233445566" {
		t.Fatalf("the payout: %+v", out)
	}
	if c := cardOf(bisi, chats[bisiID][0], bisiShare); c["paid"] != true {
		t.Fatalf("Bisi's card not paid: %v", c)
	}

	// Chidi has neither: refused, the card stays as it was.
	chidiShare := share(chidi, chats[chidiID][0], "Suya")
	if e := tolu.must(409, "POST", "/v1/me/payments", map[string]any{"share": map[string]any{"chat_id": chats[chidiID][1], "message_id": chidiShare}}); e["code"] != "no_way" {
		t.Fatalf("neither: %v", e)
	}
	if c := cardOf(tolu, chats[chidiID][1], chidiShare); c["paid"] == true || c["pay_to"] == nil {
		t.Fatalf("the card changed: %v", c)
	}
	// Someone not in the chat reaches nothing.
	if e := ada.must(404, "POST", "/v1/me/payments", map[string]any{"share": map[string]any{"chat_id": chats[chidiID][1], "message_id": chidiShare}}); e["code"] != "not_found" {
		t.Fatalf("another's chat: %v", e)
	}

	// The Taskiem chat on You: "pay my share to Ada" with a new card.
	ada2 := share(ada, chats[adaID][0], "Drinks")
	reply, pid, _ := youSays(t, tolu, "pay my share to @ada")
	if pid == "" {
		t.Fatalf("no payment card: %q", reply)
	}
	px := tolu.must(200, "GET", "/v1/me/payments/"+pid, nil)["payment"].(map[string]any)
	if pays(t, px)["reference"] != ada2 || px["route"] != "wallet" {
		t.Fatalf("the share from words: %v", px)
	}
	if reply, pid, _ := youSays(t, tolu, "pay my share to nobody"); pid != "" || !strings.Contains(reply, "No share card from nobody") {
		t.Fatalf("nobody's: %q", reply)
	}
	_ = ctx
}

// "pay order 1234" in the Taskiem chat on You, in English and Pidgin.
func TestYouPayOrderWords(t *testing.T) {
	w := newPay5World(t)
	tolu, _ := w.walletPerson(t, "+2348031150021", "Tolu Ade", true, true)
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	w.owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "owner@mamas.test", "bvn": "22212345678"})
	ref := w.order(t, tolu, chat)
	reply, pid, _ := youSays(t, tolu, "pay order "+ref)
	if pid == "" {
		t.Fatalf("no card: %q", reply)
	}
	x := tolu.must(200, "GET", "/v1/me/payments/"+pid, nil)["payment"].(map[string]any)
	if pays(t, x)["reference"] != ref || x["route"] != "wallet" {
		t.Fatalf("the order from words: %v", x)
	}
	if p := w.pay(t, tolu, pid); p["status"] != "paid" {
		t.Fatalf("paid: %v", p)
	}
	if reply, pid, _ := youSays(t, tolu, "pay my order "+strings.ToLower(ref)); pid != "" || !strings.Contains(reply, "paid already") {
		t.Fatalf("paid already: %q", reply)
	}
	if reply, _, _ := youSays(t, tolu, "pay order NOPE"); !strings.Contains(reply, "None of your orders is NOPE") {
		t.Fatalf("no such order: %q", reply)
	}
}

// A share card in a group, paid from the wallet by a member it is for:
// marked paid with whose mark, its line in the group; another member then
// finds it paid; its sender cannot pay it.
func TestYouPayGroupShare(t *testing.T) {
	w := newPay5World(t)
	w.srv.People = peoplechats.JoinPeople(&people.People{Pool: w.env.DB.App, Key: bytes.Repeat([]byte{7}, 32), Base: w.base})
	ada, adaID := w.walletPerson(t, "+2348031150031", "Ada Obi", true, false)
	tolu, toluID := w.walletPerson(t, "+2348031150032", "Tolu Ade", true, true)
	ola, olaID := w.walletPerson(t, "+2348031150033", "Ola Bello", true, true)
	for _, id := range []uuid.UUID{adaID, toluID, olaID} {
		w.older(t, id)
	}
	for _, c := range []*client{tolu, ola} {
		adds(t, ada, c)
		adds(t, c, ada)
	}
	gid, _ := newGroup(t, ada, "Flatmates", toluID, olaID)
	share := ada.must(201, "POST", "/v1/me/groups/"+gid+"/messages", splitCard("Generator diesel"))["id"].(string)
	offered := func(c *client) any {
		for _, m := range gmessages(t, c, gid) {
			if m["id"] == share {
				return m["card"].(map[string]any)["pay_from_wallet"]
			}
		}
		return nil
	}
	if offered(tolu) != true || offered(ada) != nil {
		t.Fatalf("offered: Tolu %v, Ada %v", offered(tolu), offered(ada))
	}
	if e := ada.must(409, "POST", "/v1/me/payments", map[string]any{"share": map[string]any{"group_id": gid, "message_id": share}}); e["code"] != "own_share" {
		t.Fatalf("its sender: %v", e)
	}
	x := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"share": map[string]any{"group_id": gid, "message_id": share}})["payment"].(map[string]any)
	if x["route"] != "wallet" || pays(t, x)["group_id"] != gid {
		t.Fatalf("to Ada's wallet: %v", x)
	}
	if p := w.pay(t, tolu, x["id"].(string)); p["status"] != "paid" || pays(t, p)["settled"] != true {
		t.Fatalf("paid: %v", p)
	}
	for _, m := range gmessages(t, ada, gid) {
		if m["id"] == share {
			if c := m["card"].(map[string]any); c["paid"] != true || c["paid_by_me"] != false {
				t.Fatalf("Ada sees: %v", c)
			}
		}
	}
	if !slices.Contains(gbodies(t, ada, gid), "Paid ₦3,000 from my Taskiem wallet.") {
		t.Fatalf("no line: %v", gbodies(t, ada, gid))
	}
	if e := ola.must(409, "POST", "/v1/me/payments", map[string]any{"share": map[string]any{"group_id": gid, "message_id": share}}); e["code"] != "already_paid" {
		t.Fatalf("Ola after: %v", e)
	}
	if offered(ola) != nil {
		t.Fatalf("offered once paid: %v", offered(ola))
	}
}
