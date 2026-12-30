package api_test

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	payconn "github.com/israel-duff/taskiem/connectors/payments"
	"github.com/israel-duff/taskiem/connectors/paystack"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/webauthn"
)

// How a payment ended reaches who made it, in words: refused by the owner
// (with what they wrote), not paid by the bank (with why), paid (with the
// receipt to send, when asked for); a list once. A rider paid from
// Payments is not due the same deliveries again. Somebody paid the same
// today is said on a list before it is confirmed, and can be paid after.
func TestPaymentEndsAreTold(t *testing.T) {
	ctx := context.Background()
	w, owner := newDispatchWorld(t, "Ada Foods")
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.LoginBurst = 100
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	w.srv.AccountRails = &standInRails{balance: 100_000_000, names: map[string]string{}}
	for _, c := range []*connector.Connector{payconn.New(w.srv.PaymentsOps()), paystack.New(paystack.Options{})} {
		if err := w.env.Registry.Register(c); err != nil {
			t.Fatal(err)
		}
	}
	banks := []map[string]any{{"name": "Access Bank", "code": "044"}, {"name": "Guaranty Trust Bank", "code": "058"}}
	w.srv.BillBanks = func(context.Context, uuid.UUID, string) ([]map[string]any, error) { return banks, nil }
	owner.must(201, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "paystack@1", "name": "main", "mode": "test",
		"credentials": map[string]string{"secret_key": "sk_test_good"}})
	key := addPasskey(t, owner, "Phone")
	acct := fitting(t, "044", "076543210")
	owner.must(201, "POST", "/v1/saved", map[string]any{"name": "bayo", "title": "Bayo Rice", "kind": "bank_account", "bank_name": "Access Bank", "account_number": acct})
	owner.must(201, "PUT", "/v1/roles/payer", map[string]any{"permissions": []string{"money.pay"}})
	clerk := addMember(t, w.world, owner, "kim", "payer")
	ckey := addPasskey(t, clerk, "Phone")

	pay := func(c *client, amount int, more map[string]any) string {
		t.Helper()
		in := map[string]any{"payee": "bayo", "amount_kobo": amount, "purpose": "stock"}
		for k, v := range more {
			if k == "rider_id" {
				delete(in, "payee")
			}
			in[k] = v
		}
		return c.must(201, "POST", "/v1/payments", in)["payment"].(map[string]any)["id"].(string)
	}
	confirm := func(c *client, id string) map[string]any {
		t.Helper()
		k := key
		if c == clerk {
			k = ckey
		}
		return c.must(202, "POST", "/v1/payments/"+id+"/confirm", map[string]any{"passkey": stepUp(t, c, k, "money.pay", "payment:"+id)})["payment"].(map[string]any)
	}
	// The bank's answer, and the end of the run that carried it.
	ended := func(x map[string]any, status, reason string) {
		t.Helper()
		run := uuid.MustParse(x["run_id"].(string))
		if _, err := w.srv.PaymentsOps().Finish(ctx, w.biz, run, uuid.MustParse(x["id"].(string)), status, "BAYO RICE MILLS", "po_"+x["id"].(string), reason, nil, "bank"); err != nil {
			t.Fatal(err)
		}
		if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
			return runtime.QueueOutcome(ctx, tx, run, "completed")
		}); err != nil {
			t.Fatal(err)
		}
		outcomes(t, w.world)
	}
	last := func(c *client, title, body, link string) {
		t.Helper()
		list := notifications(t, c)
		if len(list) == 0 || list[0]["title"] != title || !strings.Contains(fmt.Sprint(list[0]["body"]), body) || list[0]["link"] != link || list[0]["count"] != float64(1) {
			t.Fatalf("told %v, want %q, %q, %s", list, title, body, link)
		}
	}

	// Refused by the owner, with why: on the payment, and in the bell.
	id := pay(clerk, 1_000_000, nil)
	x := confirm(clerk, id)
	if x["status"] != "waiting_ok" {
		t.Fatalf("over the limit: %v", x)
	}
	w.env.Drain(t)
	run := x["run_id"].(string)
	owner.must(200, "POST", "/v1/approvals/"+run+"/approve", map[string]any{"decision": "rejected", "comment": "We paid Bayo on Monday.",
		"passkey": key.Assert(options(t, owner, "approval.decide", run+"/approve/rejected")).JSON()})
	w.env.Drain(t)
	outcomes(t, w.world)
	if p := clerk.must(200, "GET", "/v1/payments/"+id, nil)["payment"].(map[string]any); p["status"] != "rejected" || p["reason"] != "We paid Bayo on Monday" {
		t.Fatalf("refused: %v", p)
	}
	last(clerk, "Refused, not paid: BAYO RICE MILLS ₦10,000", "refused it: We paid Bayo on Monday.", "/payments/"+id)

	// Not paid by the bank; paid, with the receipt asked for.
	owner.must(200, "PUT", "/v1/pay-limits/payer", map[string]any{"one_kobo": 50_000_000, "day_kobo": 90_000_000})
	id = pay(owner, 1_100_000, nil)
	ended(confirm(owner, id), "failed", "The account is closed.")
	last(owner, "Not paid: BAYO RICE MILLS ₦11,000", "The account is closed. Any money taken is returned", "/payments/"+id)
	id = pay(owner, 1_200_000, map[string]any{"send_receipt": true})
	ended(confirm(owner, id), "paid", "")
	last(owner, "Paid BAYO RICE MILLS ₦12,000", "open this payment and send it", "/payments/"+id)

	// A list: the one paid the same today is said before it is confirmed,
	// left out unless paid again, and can be paid again after.
	batch := func(path string, in any) (string, []any) {
		t.Helper()
		b := owner.must(201, "POST", path, in)["batch"].(map[string]any)
		return b["id"].(string), b["payments"].([]any)
	}
	ids := func(rows []any) []string {
		var out []string
		for _, r := range rows {
			out = append(out, r.(map[string]any)["id"].(string))
		}
		return out
	}
	send := func(bid string, rows []any, again []string) []any {
		t.Helper()
		return owner.must(202, "POST", "/v1/payment-batches/"+bid+"/confirm", map[string]any{"payments": ids(rows), "again": again,
			"passkey": stepUp(t, owner, key, "money.pay.batch", "batch:"+bid)})["batch"].(map[string]any)["payments"].([]any)
	}
	bid, rows := batch("/v1/payment-batches", map[string]any{"title": "Week 45", "rows": []map[string]any{
		{"payee": "bayo", "amount_kobo": 1_200_000}, {"payee": "bayo", "amount_kobo": 1_300_000}, {"payee": "bayo", "amount_kobo": 1_400_000}, {"payee": "bayo", "amount_kobo": 1_400_000}}})
	var marks []any
	for _, r := range rows {
		marks = append(marks, r.(map[string]any)["again"])
	}
	if fmt.Sprint(marks) != "[true false false true]" {
		t.Fatalf("paid the same today, or on the list twice: %v", marks)
	}
	got := send(bid, rows, []string{})
	before := len(notifications(t, owner))
	ended(got[1].(map[string]any), "paid", "")
	if n := len(notifications(t, owner)); n != before {
		t.Fatalf("told before the list ended: %d, had %d", n, before)
	}
	ended(got[2].(map[string]any), "failed", "")
	last(owner, "Your list Week 45: 1 of 4 paid, ₦13,000", "BAYO RICE MILLS (not paid)", "/payments/batches/"+bid)
	bid2, rows := batch("/v1/payment-batches/"+bid+"/again", nil)
	if len(rows) != 3 || rows[0].(map[string]any)["again"] != true {
		t.Fatalf("those not paid, again: %v", rows)
	}
	for _, r := range send(bid2, rows, ids(rows)) {
		if r.(map[string]any)["status"] != "sending" {
			t.Fatalf("paid again: %v", r)
		}
	}

	// A rider paid from Payments what they are due is due nothing more; a
	// payment that failed leaves it due. A rider held out is named.
	const musa = "+2348031110071"
	path := strings.TrimPrefix(owner.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
	loc := w.page(t, path+"/whatsapp", nil).Header().Get("Location")
	w.whatsapp(t, musa, loc[strings.Index(loc, "text=")+5:])
	rider := owner.must(201, "POST", "/v1/riders", map[string]any{"name": "Musa Bello", "phone": musa, "zones": []string{"Lekki"}, "fee_kobo": 100000})["rider"].(map[string]any)
	held := owner.must(201, "POST", "/v1/payment-batches", map[string]any{"rows": []map[string]any{{"rider_id": rider["id"], "amount_kobo": 100000}}})["batch"].(map[string]any)["held"].([]any)
	if len(held) != 1 || held[0].(map[string]any)["payee"] != "Musa Bello" {
		t.Fatalf("a rider held out: %v", held)
	}
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		_, err := w.srv.Dispatch.SetBankTx(ctx, tx, w.biz, uuid.MustParse(rider["id"].(string)), dispatch.Bank{BankCode: "044", AccountNumber: acct}, "user:ada", "passkey")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	ref := w.order(t, "none")
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO deliveries (id, tenant_id, order_id, rider_id, status, offered_by, expires_at, fee_kobo, delivered_at)
		SELECT gen_random_uuid(), $1, id, $2, 'delivered', 'owner', now(), 100000, now() FROM storefront_orders WHERE reference = $3`, w.biz, rider["id"], ref); err != nil {
		t.Fatal(err)
	}
	due := func() int { return len(owner.must(200, "GET", "/v1/riders/pay", nil)["lines"].([]any)) }
	if due() != 1 {
		t.Fatal("not due")
	}
	x = confirm(owner, pay(owner, 100000, map[string]any{"rider_id": rider["id"], "purpose": "delivery"}))
	if due() != 0 {
		t.Fatal("due while it is being paid")
	}
	ended(x, "failed", "")
	if due() != 1 {
		t.Fatal("not due after the bank did not pay it")
	}
	ended(confirm(owner, pay(owner, 100000, map[string]any{"rider_id": rider["id"], "purpose": "delivery"})), "paid", "")
	if due() != 0 {
		t.Fatal("due again after it was paid")
	}
}

// A bill whose supplier has no wallet and gave no account number is never
// offered from the wallet, and is refused before anything is confirmed.
func TestBillWithNoWayFromWallet(t *testing.T) {
	w := newPayNowWorld(t, false)
	id, ref := w.order("now")
	w.accept(ref)
	b := w.bill(id)
	if b["due_kobo"] == float64(0) {
		t.Fatalf("the bill: %v", b)
	}
	bill := b["id"].(string)
	w.exec(`UPDATE bills SET pay_account_number = NULL, pay_bank_name = NULL WHERE id = $1`, bill)
	for _, x := range []map[string]any{w.buyer.must(200, "GET", "/v1/bills/"+bill, nil), w.buyer.must(200, "GET", "/v1/bills", nil)["bills"].([]any)[0].(map[string]any)} {
		if ways := fmt.Sprint(x["ways_to_pay"]); strings.Contains(ways, "wallet") || strings.Contains(ways, "taskiem") || x["pay_now"] != nil {
			t.Fatalf("offered from the wallet: %v", x)
		}
	}
	if e := w.buyer.must(409, "POST", "/v1/bills/"+bill+"/pay-now", map[string]any{}, "Idempotency-Key", "none-1"); e["code"] != "no_account" || !strings.Contains(fmt.Sprint(e["error"]), "has no Taskiem wallet") {
		t.Fatalf("refused: %v", e)
	}
}
