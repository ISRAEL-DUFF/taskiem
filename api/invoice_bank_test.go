package api_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/invoicing"
)

// noRails take no invoice's payments: the business has no payments
// connection.
type noRails struct{}

func (noRails) Resolve(context.Context, uuid.UUID, string) (invoicing.Rail, error) {
	return invoicing.Rail{}, invoicing.ErrNoRail
}

func (noRails) Key(invoicing.Rail, string, effects.KeyInput) (string, error) {
	return "", invoicing.ErrNoRail
}

func (noRails) Call(context.Context, uuid.UUID, invoicing.Rail, string, map[string]any, effects.KeyInput) (map[string]any, error) {
	return nil, invoicing.ErrNoRail
}

// A business with no Taskiem wallet and no payments connection
// (docs/spec/invoice-bank-account.md): its own bank account, set by an
// owner who confirms it, is on its customer's invoice card in place of a
// one-time number; Pay from wallet sends a bank transfer there, and the
// invoice is counted paid once it goes through, its line on the business's
// money; every owner is told of a change.
func TestInvoiceBankAccount(t *testing.T) {
	ctx := context.Background()
	w := newPay5World(t)
	w.srv.Invoices.Rails = noRails{}
	tolu, _ := w.walletPerson(t, "+2348031150071", "Tolu Ade", true, true)
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)

	// None yet: no way to pay from the wallet.
	if got := w.owner.must(200, "GET", "/v1/invoice-settings/bank-account", nil); got["bank_account"] != nil {
		t.Fatalf("none yet: %v", got)
	}
	inv := w.invoice(t, "+2348031150071", 450_000)
	if e := tolu.must(409, "POST", "/v1/me/payments", map[string]any{"invoice": map[string]any{"chat_id": chat, "invoice_id": inv}}); e["code"] != "no_account" {
		t.Fatalf("nowhere to pay: %v", e)
	}

	// Set by an owner who confirms it; never without the confirmation.
	body := map[string]any{"bank_name": "GTBank", "account_number": "0123456789", "account_name": "Ada Stores Limited"}
	if e := w.owner.must(403, "PUT", "/v1/invoice-settings/bank-account", body); e["step_up"] != "required" {
		t.Fatalf("without a passkey or code: %v", e)
	}
	secret := enrol(t, w.owner)
	body["totp"] = codeAfter(secret, 1)
	w.owner.must(400, "PUT", "/v1/invoice-settings/bank-account", map[string]any{"bank_name": "GTBank", "account_number": "12345", "totp": codeAfter(secret, 2)})
	got := w.owner.must(200, "PUT", "/v1/invoice-settings/bank-account", body)["bank_account"].(map[string]any)
	if got["account_number"] != "0123456789" || got["account_name"] != "Ada Stores Limited" || got["name_checked"] != false {
		t.Fatalf("set: %v", got)
	}
	if n := w.count(t, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND title = 'Your bank account for payments changed'`, w.biz); n == 0 {
		t.Error("the owners were not told")
	}

	// The customer's card: the account, in place of a one-time number.
	ref := w.order(t, tolu, chat)
	thread := w.owner.must(200, "POST", "/v1/customer-chats/app", map[string]any{"reference": ref})["id"].(string)
	w.owner.must(201, "POST", "/v1/customer-chats/"+thread+"/messages", map[string]any{"card": map[string]any{"type": "invoice", "invoice_id": inv}})
	var card map[string]any
	for _, m := range tolu.must(200, "GET", "/v1/me/chats/"+chat+"/messages", nil)["messages"].([]any) {
		if c, _ := m.(map[string]any)["card"].(map[string]any); c != nil && c["type"] == "invoice" && c["invoice_id"] == inv {
			card = c
		}
	}
	if card == nil {
		t.Fatal("no invoice card")
	}
	ba, _ := card["bank_account"].(map[string]any)
	if ba == nil || ba["account_number"] != "0123456789" || len(card["ways_to_pay"].([]any)) == 0 || card["ways_to_pay"].([]any)[0] != "bank" {
		t.Fatalf("the card: %v", card)
	}

	// Paid from the wallet: a bank transfer into it, the invoice paid.
	ix := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"invoice": map[string]any{"chat_id": chat, "invoice_id": inv}})["payment"].(map[string]any)
	if ix["route"] != "bank" || ix["amount_kobo"] != float64(450_000) {
		t.Fatalf("by bank: %v", ix)
	}
	if p := w.pay(t, tolu, ix["id"].(string)); p["status"] != "paid" {
		t.Fatalf("not paid: %v", p)
	}
	if _, err := w.srv.SettleYouPays(ctx); err != nil {
		t.Fatal(err)
	}
	if st := w.one(t, `SELECT status FROM customer_invoices WHERE id = $1`, inv); st != "paid" {
		t.Fatalf("the invoice: %v", st)
	}
	if n := w.count(t, `SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND channel = 'taskiem/wallet_to_bank' AND direction = 'in'`, w.biz); n != 1 {
		t.Fatalf("the business's line: %d", n)
	}
	// Counted under its own channel, naming the account it went into.
	if c := w.one(t, `SELECT connection || ' ' || reasons::text FROM customer_invoice_payments WHERE invoice_id = $1`, inv).(string); c != `taskiem/wallet_to_bank ["Paid from Tolu's Taskiem wallet into GTBank ••6789"]` {
		t.Fatalf("the count: %s", c)
	}
	// Settled once: another sweep counts nothing more.
	if _, err := w.srv.SettleYouPays(ctx); err != nil {
		t.Fatal(err)
	}
	if n := w.count(t, `SELECT count(*) FROM customer_invoice_payments WHERE invoice_id = $1`, inv); n != 1 {
		t.Fatalf("counted %d times", n)
	}

	// Taken off only with a confirmation; then nowhere to pay again.
	// (A second authenticator code in one test would mean waiting for the
	// next step: taken off directly once the refusal is seen.)
	if e := w.owner.must(403, "DELETE", "/v1/invoice-settings/bank-account", nil); e["step_up"] != "required" {
		t.Fatalf("taken off without a confirmation: %v", e)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `DELETE FROM business_bank_accounts WHERE tenant_id = $1`, w.biz); err != nil {
		t.Fatal(err)
	}
	inv2 := w.invoice(t, "+2348031150071", 100_000)
	if e := tolu.must(409, "POST", "/v1/me/payments", map[string]any{"invoice": map[string]any{"chat_id": chat, "invoice_id": inv2}}); e["code"] != "no_account" {
		t.Fatalf("taken off: %v", e)
	}
}
