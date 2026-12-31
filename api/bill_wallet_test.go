package api_test

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/api"
	billsconn "github.com/israel-duff/taskiem/connectors/bills"
	"github.com/israel-duff/taskiem/connectors/iswallet"
	"github.com/israel-duff/taskiem/connectors/iswallet/iswallettest"
	"github.com/israel-duff/taskiem/connectors/notify"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/webauthn"
)

// Pay from wallet on a linked supplier's bill, wallet to wallet
// (docs/spec/invoices-and-money-log.md §6.7): the route is told before
// paying (the supplier's wallet through the link, the buyer's bills paid
// from its wallet, the same mode, the workflow that can); the owner pays
// with the PIN in the sheet and the transfer is made at once and free;
// the supplier's invoice counts it exactly with its line, receipts go to
// both sides, the bill reads paid, the open transfer number is closed. A
// repeat answers the same payment; over the PIN's limit the passkey pays
// it inline; staff send it for approval; one payment of a bill at a time;
// money that lands after the invoice was paid is credit, with a credit
// note; the wallet's limit is said in words, with nothing sent by bank.
func TestBillPaidWalletToWallet(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.LoginBurst = 100
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	w.srv.AccountRails = &linkRails{}
	w.srv.BillPayNowWait = 20 * time.Second
	w.srv.BillPayNowSync = 20 * time.Millisecond
	sv, isw := iswallettest.Start(t)
	sv.Secret = billsSecret
	sv.Names = map[string]string{}
	payments := &links.Payments{Pool: w.env.DB.App}
	for _, c := range []*connector.Connector{iswallet.New(iswallet.Options{BaseURL: isw.URL, TestURL: isw.URL}), billsconn.New(payments), notify.New(&notify.Late{})} {
		if err := w.env.Registry.Register(c); err != nil {
			t.Fatal(err)
		}
	}
	w.env.Vault.Platform = secrets.PlatformClients{"iswallet": {"test": {"api_key": "isw_platform_test", "shared_client": "true"}}}
	w.env.Store.MoneyLog = &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.env.Store.PayoutSent = payments
	seller, buyer, sellerID, buyerID := linkedPair(t, w)
	w.srv.AccountRails = &invoicing.RegistryRails{Pool: w.env.DB.App, Registry: w.env.Registry, Vault: w.env.Vault, Guard: w.env.Egress}
	admin := func(q string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	count := func(q string, args ...any) int {
		t.Helper()
		var n int
		if err := w.env.DB.Admin.QueryRow(ctx, q, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	invoice := func(amount int64) map[string]any {
		t.Helper()
		x := seller.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Ada's Kitchen", "key": "link:" + buyerID},
			"amount_kobo": amount}, "Idempotency-Key", uuid.NewString())
		seller.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", uuid.NewString())
		if _, err := w.srv.LinkMirrorTick(ctx); err != nil {
			t.Fatal(err)
		}
		return x
	}
	billOf := func(x map[string]any) map[string]any {
		t.Helper()
		return buyer.must(200, "GET", "/v1/bills/"+x["number"].(string), nil)
	}
	payNow := func(b map[string]any) map[string]any {
		t.Helper()
		pn, _ := b["pay_now"].(map[string]any)
		if pn == nil {
			t.Fatalf("no pay_now: %v", b)
		}
		return pn
	}
	walletOn := func(c *client, email string) string {
		t.Helper()
		c.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": email, "bvn": "22212345678"})
		var wallet string
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT wallet_id FROM receive_money WHERE tenant_id = $1`, tenantOf(t, c)).Scan(&wallet); err != nil {
			t.Fatal(err)
		}
		return wallet
	}
	// paid runs the payment's workflow until it ends, and writes the
	// supplier's lines of money in.
	settle := func(payment string) map[string]any {
		t.Helper()
		var pay map[string]any
		read := func() {
			for _, x := range buyer.must(200, "GET", "/v1/bills/"+billIDOf(t, w, payment)+"/payments", nil)["payments"].([]any) {
				if m := x.(map[string]any); m["id"] == payment {
					pay = m
				}
			}
		}
		for range 50 {
			w.env.Drain(t)
			if read(); pay["status"] != "pending" {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		if _, err := w.srv.WriteWalletTransfersIn(ctx); err != nil {
			t.Fatal(err)
		}
		w.srv.WaitBackground()
		read()
		return pay
	}

	// The buyer pays bills from its Taskiem wallet; the supplier has none.
	buyerWallet := walletOn(buyer, "ada@bills.test")
	sv.SetBalance(buyerWallet, 100_000_000)
	st := buyer.must(200, "PUT", "/v1/bills/pay/setup", map[string]any{})
	if st["connection"] != "taskiem" {
		t.Fatalf("set up: %v", st)
	}
	admin(`SELECT taskiem_wa_pin_set($1, $2)`, userID(t, buyer), pinHash(fpPin))
	x := invoice(140000)
	pn := payNow(billOf(x))
	if pn["route"] != "bank" || pn["why"] != "supplier_no_wallet" || pn["arrives"] != "minutes" ||
		!strings.HasPrefix(pn["note"].(string), "Dangote Stores has no Taskiem wallet, so this goes by bank transfer.") || stringOf(pn["step_up"]) != stringOf([]any{"pin", "fingerprint", "passkey"}) {
		t.Fatalf("no supplier wallet: %v", pn)
	}

	// The supplier turns its wallet on: wallet to wallet, now, free.
	sellerWallet := walletOn(seller, "d@bills.test")
	if pn = payNow(billOf(x)); pn["route"] != "wallet" || pn["fee_kobo"] != float64(0) || pn["arrives"] != "now" || pn["why"] != nil {
		t.Fatalf("both wallets: %v", pn)
	}
	// Another mode; bills paid from another account; set up before: the bank.
	admin(`UPDATE receive_money SET mode = 'live' WHERE tenant_id = $1`, sellerID)
	if pn = payNow(billOf(x)); pn["route"] != "bank" || pn["why"] != "other_mode" {
		t.Fatalf("another mode: %v", pn)
	}
	admin(`UPDATE receive_money SET mode = 'test' WHERE tenant_id = $1`, sellerID)
	admin(`UPDATE bill_pay_settings SET connection = 'main' WHERE tenant_id = $1`, buyerID)
	if pn = payNow(billOf(x)); pn["route"] != "bank" || pn["why"] != "not_from_wallet" {
		t.Fatalf("bills paid from another account: %v", pn)
	}
	// Set up before wallet to wallet: told as it will go, wallet to
	// wallet, since the first Pay from wallet upgrades it (bill_pay_on.go).
	admin(`UPDATE bill_pay_settings SET connection = 'taskiem', shape = 1 WHERE tenant_id = $1`, buyerID)
	if pn = payNow(billOf(x)); pn["route"] != "wallet" {
		t.Fatalf("set up before wallet to wallet: %v", pn)
	}
	admin(`UPDATE bill_pay_settings SET shape = 2 WHERE tenant_id = $1`, buyerID)
	// The supplier's wallet not matched to a bank's code (its bank's name
	// not in the list) and so never kept as theirs: what is paid into it
	// is put on their books all the same (01512; it was dropped, both
	// sides left "to pay").
	admin(`DELETE FROM wallet_accounts WHERE tenant_id = $1`, sellerID)
	admin(`UPDATE receive_money SET bank_name = 'Nowhere Wallet Bank', bank_code = NULL WHERE tenant_id = $1`, sellerID)

	// The sheet showed the bank: refused, shown again, nothing paid.
	b := billOf(x)
	path := "/v1/bills/" + b["id"].(string) + "/pay-now"
	if e := buyer.must(409, "POST", path, map[string]any{"pin": fpPin, "route": "bank"}, "Idempotency-Key", "bw-0"); e["code"] != "route_changed" ||
		e["pay_now"].(map[string]any)["route"] != "wallet" {
		t.Fatalf("route changed: %v", e)
	}
	// An account number open for the bill is closed by paying from the wallet.
	admin(`INSERT INTO customer_invoice_accounts (id, tenant_id, invoice_id, seq, kind, connector, connection, payment_id, amount_kobo, status, account_number, bank_name, expires_at)
		VALUES ($1, $2, $3, 1, 'transfer', 'iswallet', 'taskiem', 'tsk_open', 140000, 'open', '9900112233', 'Wema Bank', now() + interval '30 minutes')`,
		uuid.New(), sellerID, x["id"])
	out := buyer.must(202, "POST", path, map[string]any{"pin": fpPin, "route": "wallet"}, "Idempotency-Key", "bw-1")
	if out["route"] != "wallet" || (out["state"] != "paying" && out["state"] != "paid") || out["payment"].(map[string]any)["route"] != "wallet" {
		t.Fatalf("paid now: %v", out)
	}
	payID := out["payment"].(map[string]any)["id"].(string)
	if p := settle(payID); p["status"] != "paid" || p["paired_at"] == nil {
		t.Fatalf("the payment: %v", p)
	}
	if tr := sv.Transfers(); len(tr) != 1 || tr[0].From != buyerWallet || tr[0].To != sellerWallet || tr[0].AmountKobo != 140000 || len(sv.Outflows()) != 0 {
		t.Fatalf("the transfer: %+v, outflows %+v", tr, sv.Outflows())
	}
	// The supplier's invoice counted it exactly, its line matched.
	if inv := seller.must(200, "GET", "/v1/invoices/"+x["id"].(string), nil)["invoice"].(map[string]any); inv["status"] != "paid" || inv["paid_kobo"] != float64(140000) {
		t.Fatalf("the supplier's invoice: %v", inv)
	}
	if n := count(`SELECT count(*) FROM money_entries e JOIN money_match_state m ON m.entry_id = e.id WHERE e.tenant_id = $1 AND e.reference LIKE 'transfer:%' AND m.state = 'matched'`, sellerID); n != 1 {
		t.Fatalf("the supplier's line matched: %d", n)
	}
	// The bill reads paid; its number closed by the wallet.
	if b = billOf(x); b["status"] != "paid" || b["due_kobo"] != float64(0) || b["uncounted_kobo"] != float64(0) {
		t.Fatalf("the bill: %v", b)
	}
	if tr := buyer.must(200, "GET", "/v1/bills/"+b["id"].(string)+"/transfer", nil)["transfer"].(map[string]any); tr["state"] != "closed" || tr["closed_by"] != "wallet" {
		t.Fatalf("the bill's number: %v", tr)
	}
	// Receipts, both sides.
	if _, err := w.srv.TellReceipts(ctx); err != nil {
		t.Fatal(err)
	}
	if n := count(`SELECT count(*) FROM link_messages WHERE tenant_id = $1 AND card->>'doc' = 'receipt'`, sellerID); n != 1 {
		t.Fatalf("the supplier's receipt card: %d", n)
	}
	if n := count(`SELECT count(*) FROM link_messages WHERE tenant_id = $1 AND card->>'doc' = 'receipt' AND card->>'note' LIKE 'You paid%'`, buyerID); n != 1 {
		t.Fatalf("the buyer's receipt card: %d", n)
	}
	// Again with the same key: the same payment, paid.
	if again := buyer.must(200, "POST", path, map[string]any{"pin": fpPin}, "Idempotency-Key", "bw-1"); again["state"] != "paid" || again["payment"].(map[string]any)["id"] != payID {
		t.Fatalf("again: %v", again)
	}
	if count(`SELECT count(*) FROM wallet_transfers_in WHERE tenant_id = $1`, buyerID) != 1 {
		t.Fatal("the transfer kept more than once")
	}

	// Over the PIN's limit: the fingerprint or the passkey, in the sheet.
	key := addPasskey(t, buyer, "Ada's laptop")
	big := invoice(15_000_000)
	bb := billOf(big)
	if pn = payNow(bb); stringOf(pn["step_up"]) != stringOf([]any{"fingerprint", "passkey"}) {
		t.Fatalf("over the PIN's limit: %v", pn)
	}
	bigPath := "/v1/bills/" + bb["id"].(string) + "/pay-now"
	if e := buyer.must(403, "POST", bigPath, map[string]any{"pin": fpPin}, "Idempotency-Key", "bw-2"); e["code"] != "pin_limit" {
		t.Fatalf("the PIN over its limit: %v", e)
	}
	if e := buyer.must(403, "POST", bigPath, nil, "Idempotency-Key", "bw-2"); e["code"] != "step_up" || stringOf(e["methods"]) != stringOf([]any{"fingerprint", "passkey"}) {
		t.Fatalf("no proof: %v", e)
	}
	out = buyer.must(202, "POST", bigPath, map[string]any{"passkey": stepUp(t, buyer, key, "money.pay", "bill:"+bb["id"].(string))}, "Idempotency-Key", "bw-2")
	if p := settle(out["payment"].(map[string]any)["id"].(string)); p["status"] != "paid" {
		t.Fatalf("paid with the passkey: %v", p)
	}
	if inv := seller.must(200, "GET", "/v1/invoices/"+big["id"].(string), nil)["invoice"].(map[string]any); inv["status"] != "paid" {
		t.Fatalf("the big invoice: %v", inv)
	}
	if n := count(`SELECT count(*) FROM bill_payments WHERE tenant_id = $1 AND confirmed_with = 'passkey'`, buyerID); n != 1 {
		t.Fatalf("confirmed with the passkey: %d", n)
	}

	// The fingerprint, up to its limit: the phone signs the bill's words.
	fk := newPhoneKey(t)
	dev := buyer.must(201, "POST", "/v1/me/fingerprint", fk.body(t, map[string]any{"pin": fpPin}))["device"].(map[string]any)
	fx := invoice(20_000_000)
	fb := billOf(fx)
	fpath := "/v1/bills/" + fb["id"].(string) + "/pay-now"
	ch := buyer.must(200, "POST", fpath+"/fingerprint", map[string]any{"key_id": dev["id"]})
	words := ch["challenge"].(string)
	if !strings.Contains(words, fb["id"].(string)+"\n20000000\n") {
		t.Fatalf("the words: %q", words)
	}
	if e := buyer.must(403, "POST", fpath, map[string]any{"fingerprint": map[string]any{"key_id": dev["id"], "challenge": words, "signature": newPhoneKey(t).sign(t, words)}},
		"Idempotency-Key", "bw-f1"); e["code"] != "fingerprint_wrong" {
		t.Fatalf("another key's signature: %v", e)
	}
	ch = buyer.must(200, "POST", fpath+"/fingerprint", map[string]any{"key_id": dev["id"]})
	words = ch["challenge"].(string)
	out = buyer.must(202, "POST", fpath, map[string]any{"fingerprint": map[string]any{"key_id": dev["id"], "challenge": words, "signature": fk.sign(t, words)}},
		"Idempotency-Key", "bw-f2")
	if p := settle(out["payment"].(map[string]any)["id"].(string)); p["status"] != "paid" {
		t.Fatalf("paid with the fingerprint: %v", p)
	}
	// The same words again: used.
	if e := buyer.must(403, "POST", fpath, map[string]any{"fingerprint": map[string]any{"key_id": dev["id"], "challenge": words, "signature": fk.sign(t, words)}},
		"Idempotency-Key", "bw-f3"); e["code"] != "fingerprint_expired" {
		t.Fatalf("used words: %v", e)
	}

	// Staff send it for approval; meanwhile it is not paid twice.
	op := addMember(t, w.world, buyer, "op", "operator")
	y := invoice(50000)
	yb := op.must(200, "GET", "/v1/bills/"+y["number"].(string), nil)
	if pn := payNow(yb); pn["route"] != "wallet" || len(pn["step_up"].([]any)) != 0 {
		t.Fatalf("staff's pay_now: %v", pn)
	}
	sent := op.must(202, "POST", "/v1/bills/"+yb["id"].(string)+"/pay-now", nil, "Idempotency-Key", "bw-3")
	if sent["state"] != "approval" || sent["route"] != "wallet" {
		t.Fatalf("sent for approval: %v", sent)
	}
	if e := buyer.must(409, "POST", "/v1/bills/"+yb["id"].(string)+"/pay-now", map[string]any{"pin": fpPin}, "Idempotency-Key", "bw-4"); !strings.Contains(e["error"].(string), "already under way") {
		t.Fatalf("a second payment: %v", e)
	}
	// Reopened, the bill says who it was sent to, and since when; no way to
	// pay from the wallet is offered again meanwhile.
	for _, c := range []*client{op, buyer} {
		yb = c.must(200, "GET", "/v1/bills/"+y["number"].(string), nil)
		pend, _ := yb["pending"].(map[string]any)
		if pend == nil || pend["state"] != "approval" || pend["since"] == nil || len(pend["approvers"].([]any)) == 0 ||
			pend["payment_id"] != sent["payment"].(map[string]any)["id"] || yb["pay_now"] != nil {
			t.Fatalf("the bill sent for approval, reopened: %v", yb)
		}
		for _, way := range yb["ways_to_pay"].([]any) {
			if way == "wallet_approval" || way == "wallet_now" || way == "taskiem" {
				t.Fatalf("offered again while one is pending: %v", yb["ways_to_pay"])
			}
		}
	}

	// Paid twice: the invoice paid in cash before the wallet's money
	// landed; the wallet's money is the buyer's credit, with a credit note.
	z := invoice(30000)
	zb := billOf(z)
	out = buyer.must(202, "POST", "/v1/bills/"+zb["id"].(string)+"/pay-now", map[string]any{"pin": fpPin}, "Idempotency-Key", "bw-5")
	for range 50 {
		w.env.Drain(t)
		if count(`SELECT count(*) FROM bill_payments WHERE id = $1 AND status = 'paid'`, out["payment"].(map[string]any)["id"]) == 1 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{uuid.MustParse(sellerID)}, func(tx pgx.Tx) error {
		_, err := w.srv.Invoices.CountPayment(ctx, tx, uuid.MustParse(sellerID), z["id"].(string), invoicing.PaymentIn{AmountKobo: 30000, PaymentID: "cash-z", How: "manual", By: "user:d"})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.srv.WriteWalletTransfersIn(ctx); err != nil {
		t.Fatal(err)
	}
	w.srv.WaitBackground()
	if n := count(`SELECT count(*) FROM customer_credit_notes WHERE tenant_id = $1 AND invoice_id = $2`, sellerID, z["id"]); n != 1 {
		t.Fatalf("the credit note: %d", n)
	}

	// The wallet's limit: in words, nothing by bank.
	l := invoice(40000)
	lb := billOf(l)
	// An account number open for it: a payment that fails leaves it open.
	lacc := uuid.New()
	admin(`INSERT INTO customer_invoice_accounts (id, tenant_id, invoice_id, seq, kind, connector, connection, payment_id, amount_kobo, status, account_number, bank_name, expires_at)
		VALUES ($1, $2, $3, 1, 'transfer', 'iswallet', 'taskiem', 'tsk_open_l', 40000, 'open', '9900112234', 'Wema Bank', now() + interval '30 minutes')`,
		lacc, sellerID, l["id"])
	sv.RefuseNextPayout("LIMIT_EXCEEDED")
	lpath := "/v1/bills/" + lb["id"].(string) + "/pay-now"
	out = buyer.must(202, "POST", lpath, map[string]any{"pin": fpPin}, "Idempotency-Key", "bw-6")
	if p := settle(out["payment"].(map[string]any)["id"].(string)); p["status"] != "failed" {
		t.Fatalf("over the wallet's limit: %v", p)
	}
	failed := buyer.must(200, "POST", lpath, map[string]any{"pin": fpPin}, "Idempotency-Key", "bw-6")
	if failed["state"] != "failed" || !strings.Contains(failed["reason"].(string), "Your wallet can't send this much at once; pay by transfer instead") {
		t.Fatalf("the limit in words: %v", failed)
	}
	if len(sv.Outflows()) != 0 {
		t.Fatalf("paid by bank after it: %+v", sv.Outflows())
	}
	if lb = billOf(l); lb["status"] == "paid" || lb["paying_kobo"] != float64(0) {
		t.Fatalf("the bill after the limit: %v", lb)
	}
	if _, err := w.srv.BillPaymentsTick(ctx); err != nil {
		t.Fatal(err)
	}
	if n := count(`SELECT count(*) FROM customer_invoice_accounts WHERE id = $1 AND closed_at IS NULL`, lacc); n != 1 {
		t.Fatal("a payment that failed closed the bill's number")
	}
	// Paid by bank, once the bank confirmed it: the tick closes the number,
	// as paid (not by the wallet).
	admin(`UPDATE bill_payments SET status = 'paid', route = 'bank', sent_at = now(), finished_at = now() WHERE id = $1`, out["payment"].(map[string]any)["id"])
	if _, err := w.srv.BillPaymentsTick(ctx); err != nil {
		t.Fatal(err)
	}
	if n := count(`SELECT count(*) FROM customer_invoice_accounts WHERE id = $1 AND closed_by = 'paid'`, lacc); n != 1 {
		t.Fatal("a payment paid by bank did not close the bill's number as paid")
	}
	if n := count(`SELECT count(*) FROM bill_payments WHERE id = $1 AND transfer_closed_at IS NOT NULL`, out["payment"].(map[string]any)["id"]); n != 1 {
		t.Fatal("the closing not kept")
	}

	// Two taps at once, the same key: one payment, the same answer, the
	// PIN tried once.
	d := invoice(700000)
	db2 := billOf(d)
	type answer struct {
		st  int
		out map[string]any
	}
	answers := make(chan answer, 2)
	for range 2 {
		go func() {
			st, out := buyer.do("POST", "/v1/bills/"+db2["id"].(string)+"/pay-now", map[string]any{"pin": fpPin}, "Idempotency-Key", "bw-twice")
			answers <- answer{st, out}
		}()
	}
	a1, a2 := <-answers, <-answers
	id1, _ := a1.out["payment"].(map[string]any)
	id2, _ := a2.out["payment"].(map[string]any)
	if id1 == nil || id2 == nil || id1["id"] != id2["id"] || a1.st+a2.st != 202+200 {
		t.Fatalf("two taps: %d %v / %d %v", a1.st, a1.out, a2.st, a2.out)
	}
	if n := count(`SELECT count(*) FROM bill_payments WHERE tenant_id = $1 AND pay_key = 'bill-pay-now:bw-twice'`, buyerID); n != 1 {
		t.Fatalf("payments of two taps: %d", n)
	}
	if n := count(`SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'bill.pay_now' AND detail->>'key' = 'bw-twice'`, buyerID); n != 1 {
		t.Fatalf("two taps paid %d times", n)
	}
	settle(id1["id"].(string))

	// A transfer whose answer was lost: it is in the staff's queue, and
	// iswallet's records settle it; so is one whose run ended first.
	stuckBill := func(amount int64, key string) (string, api.StuckPayment) {
		t.Helper()
		e := billOf(invoice(amount))
		sv.LoseNextPayment()
		id := buyer.must(202, "POST", "/v1/bills/"+e["id"].(string)+"/pay-now", map[string]any{"pin": fpPin}, "Idempotency-Key", key)["payment"].(map[string]any)["id"].(string)
		for range 50 {
			w.env.Drain(t)
			if list, err := w.srv.StuckPayments(ctx); err != nil {
				t.Fatal(err)
			} else if len(list) > 0 {
				return id, list[0]
			}
			time.Sleep(100 * time.Millisecond)
		}
		t.Fatal("not in the queue")
		return "", api.StuckPayment{}
	}
	for i, ended := range []bool{false, true} {
		id, st := stuckBill(int64(51000+i), fmt.Sprintf("bw-stuck-%d", i))
		if st.Kind != "bill" || st.To != "a Taskiem wallet" || st.AmountKobo != int64(51000+i) || st.State != "parked" {
			t.Fatalf("a bill in the queue: %+v", st)
		}
		if ended {
			admin(`UPDATE bill_payments SET sent_at = now() WHERE id = $1`, id)
			admin(`UPDATE runs SET status = 'cancelled', ended_at = now() WHERE id = $1`, st.Run)
			if _, err := w.srv.BillPaymentsTick(ctx); err != nil {
				t.Fatal(err)
			}
			if list, err := w.srv.StuckPayments(ctx); err != nil || len(list) != 1 || list[0].State != "unknown" || list[0].Kind != "bill" {
				t.Fatalf("a bill whose run ended: %+v %v", list, err)
			}
		}
		if c, err := w.srv.SettleStuckPayment(ctx, st.Run, "Ticket 16", "operator:fin@taskiem.test", ""); err != nil || c.Verdict != api.StuckPaid {
			t.Fatalf("settled: %+v %v", c, err)
		}
		if p := settle(id); p["status"] != "paid" {
			t.Fatalf("the bill's payment: %v", p)
		}
		if n := count(`SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND direction = 'out' AND amount_kobo = $2`, buyerID, 51000+i); n != 1 {
			t.Fatalf("its line in the money log: %d", n)
		}
		if n := count(`SELECT count(*) FROM wallet_transfers_in WHERE amount_kobo = $1`, 51000+i); n != 1 {
			t.Fatalf("the supplier's line: %d", n)
		}
		if list, err := w.srv.StuckPayments(ctx); err != nil || len(list) != 0 {
			t.Fatalf("still stuck: %+v %v", list, err)
		}
	}
}

// billIDOf is the bill a payment pays.
func billIDOf(t *testing.T, w *waWorld, payment string) string {
	t.Helper()
	var id string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT bill_id FROM bill_payments WHERE id = $1`, payment).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}
