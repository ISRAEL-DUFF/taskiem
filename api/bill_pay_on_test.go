package api_test

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	billsconn "github.com/israel-duff/taskiem/connectors/bills"
	"github.com/israel-duff/taskiem/connectors/iswallet"
	"github.com/israel-duff/taskiem/connectors/iswallet/iswallettest"
	"github.com/israel-duff/taskiem/connectors/notify"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/engine/sender"
)

// billsOn is two linked businesses, each with a Taskiem wallet, the
// buyer's with money in it and its owner's PIN set: Pay from wallet goes
// wallet to wallet.
type billsOn struct {
	w                         *waWorld
	seller, buyer             *client
	sellerID, buyerID         string
	sv                        *iswallettest.Server
	buyerWallet, sellerWallet string
}

func newBillsOn(t *testing.T) *billsOn {
	t.Helper()
	ctx := context.Background()
	w := newWAWorld(t)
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
	o := &billsOn{w: w, seller: seller, buyer: buyer, sellerID: sellerID, buyerID: buyerID, sv: sv}
	o.buyerWallet = o.walletOn(t, buyer)
	o.sellerWallet = o.walletOn(t, seller)
	sv.SetBalance(o.buyerWallet, 100_000_000)
	if _, err := w.env.DB.Admin.Exec(ctx, `SELECT taskiem_wa_pin_set($1, $2)`, userID(t, buyer), pinHash(fpPin)); err != nil {
		t.Fatal(err)
	}
	return o
}

func (o *billsOn) walletOn(t *testing.T, c *client) string {
	t.Helper()
	c.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": uuid.NewString()[:8] + "@bills.test", "bvn": "22212345678"})
	var wallet string
	if err := o.w.env.DB.Admin.QueryRow(context.Background(), `SELECT wallet_id FROM receive_money WHERE tenant_id = $1`, tenantOf(t, c)).Scan(&wallet); err != nil {
		t.Fatal(err)
	}
	return wallet
}

// bill is a new bill of amount from the seller, as the buyer reads it.
func (o *billsOn) bill(t *testing.T, amount int64) map[string]any {
	t.Helper()
	x := o.seller.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Ada's Kitchen", "key": "link:" + o.buyerID},
		"amount_kobo": amount}, "Idempotency-Key", uuid.NewString())
	o.seller.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", uuid.NewString())
	if _, err := o.w.srv.LinkMirrorTick(context.Background()); err != nil {
		t.Fatal(err)
	}
	return o.buyer.must(200, "GET", "/v1/bills/"+x["number"].(string), nil)
}

func (o *billsOn) count(t *testing.T, q string, args ...any) int {
	t.Helper()
	var n int
	if err := o.w.env.DB.Admin.QueryRow(context.Background(), q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (o *billsOn) admin(t *testing.T, q string, args ...any) {
	t.Helper()
	if _, err := o.w.env.DB.Admin.Exec(context.Background(), q, args...); err != nil {
		t.Fatal(err)
	}
}

// transfers waits for the payments' workflows to make n transfers.
func (o *billsOn) transfers(t *testing.T, n int) []iswallettest.Transfer {
	t.Helper()
	for range 50 {
		o.w.env.Drain(t)
		if tr := o.sv.Transfers(); len(tr) >= n {
			return tr
		}
		time.Sleep(100 * time.Millisecond)
	}
	return o.sv.Transfers()
}

func ways(b map[string]any) []string {
	var out []string
	for _, x := range b["ways_to_pay"].([]any) {
		out = append(out, x.(string))
	}
	return out
}

// Paying bills from the wallet is on for everyone with no setup
// (docs/spec/invoices-and-money-log.md §6.7): a bill offers Pay from
// wallet, wallet to wallet, before paying bills was ever set up, and
// reading it changes nothing; the first Pay from wallet sets it up (the
// wallet shape, the Taskiem wallet, the owner) and pays wallet to wallet,
// saying it turned it on; the next one says nothing of it. Two first taps
// at once make one setup.
func TestBillPayOnForEveryone(t *testing.T) {
	o := newBillsOn(t)
	b := o.bill(t, 50000)
	if w := ways(b); !slices.Contains(w, "wallet_now") || !slices.Contains(w, "taskiem") {
		t.Fatalf("no setup, a wallet: %v", w)
	}
	if pn := b["pay_now"].(map[string]any); pn["route"] != "wallet" || pn["fee_kobo"] != float64(0) {
		t.Fatalf("no setup, the way it goes: %v", pn)
	}
	o.buyer.must(200, "GET", "/v1/bills", nil)
	if n := o.count(t, `SELECT count(*) FROM bill_pay_settings WHERE tenant_id = $1`, o.buyerID); n != 0 {
		t.Fatalf("reading bills set paying bills up: %d", n)
	}
	st := o.buyer.must(200, "GET", "/v1/bills/pay/settings", nil)
	if st["on"] != true || st["set_up"] != false || st["approver_role"] != "owner" || st["account"].(map[string]any)["wallet"] != true || st["shape"] != float64(2) {
		t.Fatalf("settings, never set up: %v", st)
	}

	out := o.buyer.must(202, "POST", "/v1/bills/"+b["id"].(string)+"/pay-now", map[string]any{"pin": fpPin, "route": "wallet"}, "Idempotency-Key", "on-1")
	if out["turned_on"] != true || out["route"] != "wallet" || (out["state"] != "paid" && out["state"] != "paying") {
		t.Fatalf("first payment: %v", out)
	}
	if n := o.count(t, `SELECT count(*) FROM bill_pay_settings WHERE tenant_id = $1 AND shape = 2 AND connection = 'taskiem' AND approver_role = 'owner' AND NOT off AND workflow_id IS NOT NULL`, o.buyerID); n != 1 {
		t.Fatalf("set up by the first payment: %d", n)
	}
	if tr := o.transfers(t, 1); len(tr) != 1 || tr[0].From != o.buyerWallet || tr[0].To != o.sellerWallet {
		t.Fatalf("wallet to wallet: %+v", tr)
	}
	// The next payment says nothing of it.
	c := o.bill(t, 20000)
	next := o.buyer.must(202, "POST", "/v1/bills/"+c["id"].(string)+"/pay-now", map[string]any{"pin": fpPin, "route": "wallet"}, "Idempotency-Key", "on-2")
	if next["turned_on"] != nil {
		t.Fatalf("second payment: %v", next)
	}
	if n := o.count(t, `SELECT count(*) FROM workflows WHERE tenant_id = $1 AND name = 'Pay bills from linked suppliers'`, o.buyerID); n != 1 {
		t.Fatalf("workflows: %d", n)
	}
}

// Two first taps at once, on two bills: one setup, one workflow, one
// version; both paid.
func TestBillPayOnOnceAtOnce(t *testing.T) {
	o := newBillsOn(t)
	a, b := o.bill(t, 30000), o.bill(t, 40000)
	var wg sync.WaitGroup
	outs := make([]map[string]any, 2)
	for i, x := range []map[string]any{a, b} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			st, body := o.buyer.do("POST", "/v1/bills/"+x["id"].(string)+"/pay-now", map[string]any{"pin": fpPin, "route": "wallet"}, "Idempotency-Key", "at-once-"+x["id"].(string))
			if st != 202 {
				t.Errorf("tap %d: %d %v", i, st, body)
			}
			outs[i] = body
		}()
	}
	wg.Wait()
	if n := o.count(t, `SELECT count(*) FROM workflows WHERE tenant_id = $1 AND name = 'Pay bills from linked suppliers'`, o.buyerID); n != 1 {
		t.Fatalf("workflows: %d", n)
	}
	if n := o.count(t, `SELECT count(*) FROM workflow_versions v JOIN workflows w ON w.id = v.workflow_id WHERE w.tenant_id = $1 AND w.name = 'Pay bills from linked suppliers'`, o.buyerID); n != 1 {
		t.Fatalf("versions: %d", n)
	}
	if on := (outs[0]["turned_on"] == true) != (outs[1]["turned_on"] == true); !on {
		t.Fatalf("turned on said once: %v / %v", outs[0], outs[1])
	}
	if tr := o.transfers(t, 2); len(tr) != 2 {
		t.Fatalf("both paid: %+v", tr)
	}
}

// A business set up before wallet to wallet (shape 1, from its wallet,
// with its own approver): its settings stay as they are until it pays from
// the wallet; then the same first tap upgrades it, keeping the account and
// the approver, and pays wallet to wallet.
func TestBillPayOnUpgradesOldSetup(t *testing.T) {
	o := newBillsOn(t)
	o.buyer.must(200, "PUT", "/v1/bills/pay/setup", map[string]any{"approver_role": "admin"})
	o.admin(t, `UPDATE bill_pay_settings SET shape = 1 WHERE tenant_id = $1`, o.buyerID)
	b := o.bill(t, 25000)
	if n := o.count(t, `SELECT count(*) FROM bill_pay_settings WHERE tenant_id = $1 AND shape = 1`, o.buyerID); n != 1 {
		t.Fatalf("changed by reading: %d", n)
	}
	out := o.buyer.must(202, "POST", "/v1/bills/"+b["id"].(string)+"/pay-now", map[string]any{"pin": fpPin, "route": "wallet"}, "Idempotency-Key", "up-1")
	if out["turned_on"] != true || out["route"] != "wallet" {
		t.Fatalf("upgraded: %v", out)
	}
	if n := o.count(t, `SELECT count(*) FROM bill_pay_settings WHERE tenant_id = $1 AND shape = 2 AND approver_role = 'admin' AND connection = 'taskiem'`, o.buyerID); n != 1 {
		t.Fatalf("kept its approver and account: %d", n)
	}
	if n := o.count(t, `SELECT count(*) FROM workflow_versions v JOIN workflows w ON w.id = v.workflow_id WHERE w.tenant_id = $1 AND w.name = 'Pay bills from linked suppliers'`, o.buyerID); n != 2 {
		t.Fatalf("a new version: %d", n)
	}
	if tr := o.transfers(t, 1); len(tr) != 1 {
		t.Fatalf("paid wallet to wallet: %+v", tr)
	}
}

// Turned off in Money › Bills: bills offer transfer only, Pay from wallet
// is refused in words, and nothing is set up; on again, they come back.
// Only someone who may pay money changes it; the settings say the
// accounts and roles to choose from.
func TestBillPayOnSettings(t *testing.T) {
	o := newBillsOn(t)
	op := addMember(t, o.w.world, o.buyer, "op", "operator")
	if st := op.must(200, "GET", "/v1/bills/pay/settings", nil); st["on"] != true {
		t.Fatalf("staff read: %v", st)
	}
	op.must(403, "PUT", "/v1/bills/pay/settings", map[string]any{"on": false})
	viewer := addMember(t, o.w.world, o.buyer, "vic", "viewer")
	viewer.must(403, "GET", "/v1/bills/pay/settings", nil)

	st := o.buyer.must(200, "PUT", "/v1/bills/pay/settings", map[string]any{"on": false})
	if st["on"] != false || st["set_up"] != false {
		t.Fatalf("off: %v", st)
	}
	if roles := stringOf(st["roles"]); !strings.Contains(roles, "owner") || !strings.Contains(roles, "approver") {
		t.Fatalf("roles: %v", st["roles"])
	}
	if acc := st["accounts"].([]any); len(acc) == 0 || acc[0].(map[string]any)["wallet"] != true {
		t.Fatalf("accounts: %v", st["accounts"])
	}
	b := o.bill(t, 30000)
	for _, w := range ways(b) {
		if w == "wallet_now" || w == "wallet_approval" || w == "taskiem" {
			t.Fatalf("off, offered %s: %v", w, ways(b))
		}
	}
	if b["pay_now"] != nil {
		t.Fatalf("off, pay_now: %v", b["pay_now"])
	}
	e := o.buyer.must(409, "POST", "/v1/bills/"+b["id"].(string)+"/pay-now", map[string]any{"pin": fpPin}, "Idempotency-Key", "off-1")
	if !strings.Contains(e["error"].(string), "turned off") {
		t.Fatalf("off, pay-now: %v", e)
	}
	if n := o.count(t, `SELECT count(*) FROM bill_pay_settings WHERE tenant_id = $1 AND workflow_id IS NULL AND off`, o.buyerID); n != 1 {
		t.Fatalf("off, nothing set up: %d", n)
	}
	o.buyer.must(400, "PUT", "/v1/bills/pay/settings", map[string]any{"approver_role": "nobody"})

	// On again, with another approver: set up as the first payment would.
	st = o.buyer.must(200, "PUT", "/v1/bills/pay/settings", map[string]any{"on": true, "approver_role": "approver"})
	if st["on"] != true || st["set_up"] != true || st["approver_role"] != "approver" || st["shape"] != float64(2) {
		t.Fatalf("on: %v", st)
	}
	if b = o.buyer.must(200, "GET", "/v1/bills/"+b["id"].(string), nil); !slices.Contains(ways(b), "wallet_now") {
		t.Fatalf("on again: %v", ways(b))
	}
	// The old setup call still works, and keeps what was chosen.
	if old := o.buyer.must(200, "PUT", "/v1/bills/pay/setup", map[string]any{}); old["approver_role"] != "approver" || old["connection"] != "taskiem" {
		t.Fatalf("the old setup: %v", old)
	}
}

// Four eyes: where publishing needs a second person, the first Pay from
// wallet pays nothing and asks them (setup_approval); the bill says whom,
// and offers no way from the wallet meanwhile (transfer still); once they
// approve publishing it, every bill offers Pay from wallet and it pays.
func TestBillPayOnFourEyes(t *testing.T) {
	o := newBillsOn(t)
	tunde := addMember(t, o.w.world, o.buyer, "tunde", "admin")
	o.admin(t, `UPDATE users SET name = 'Tunde Bakare' WHERE email = 'tunde@acme.test'`)
	o.buyer.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish": true})
	b := o.bill(t, 36000)
	if !slices.Contains(ways(b), "wallet_now") {
		t.Fatalf("offered before: %v", ways(b))
	}
	path := "/v1/bills/" + b["id"].(string) + "/pay-now"
	out := o.buyer.must(202, "POST", path, map[string]any{"pin": fpPin, "route": "wallet"}, "Idempotency-Key", "fe-1")
	if out["state"] != "setup_approval" || len(out["approvers"].([]any)) == 0 || out["payment"] != nil || out["since"] == nil {
		t.Fatalf("four eyes: %v", out)
	}
	if tr := o.sv.Transfers(); len(tr) != 0 {
		t.Fatalf("paid while waiting: %+v", tr)
	}
	b = o.buyer.must(200, "GET", "/v1/bills/"+b["id"].(string), nil)
	pend, _ := b["pending"].(map[string]any)
	if pend == nil || pend["state"] != "setup_approval" || len(pend["approvers"].([]any)) == 0 || pend["since"] == nil || b["pay_now"] != nil {
		t.Fatalf("the bill waits: %v", b)
	}
	for _, w := range ways(b) {
		if w == "wallet_now" || w == "wallet_approval" {
			t.Fatalf("offered while waiting: %v", ways(b))
		}
	}
	// The supplier's own ways stay (here its invoice's page).
	if !slices.Contains(ways(b), "checkout") {
		t.Fatalf("other ways while waiting: %v", ways(b))
	}
	// A second tap meanwhile asks nothing new.
	if again := o.buyer.must(202, "POST", path, map[string]any{"pin": fpPin, "route": "wallet"}, "Idempotency-Key", "fe-2"); again["state"] != "setup_approval" {
		t.Fatalf("again: %v", again)
	}
	if n := o.count(t, `SELECT count(*) FROM publish_requests WHERE tenant_id = $1 AND status = 'pending'`, o.buyerID); n != 1 {
		t.Fatalf("publish requests: %d", n)
	}
	if st := o.buyer.must(200, "GET", "/v1/bills/pay/settings", nil); st["waiting"] == nil {
		t.Fatalf("settings say it waits: %v", st)
	}
	// The payer cannot approve it; Tunde does, in Approvals.
	reqs := tunde.must(200, "GET", "/v1/publish-requests", nil)["requests"].([]any)
	if len(reqs) != 1 {
		t.Fatalf("requests: %v", reqs)
	}
	q := reqs[0].(map[string]any)
	approve := "/v1/workflows/" + q["workflow_id"].(string) + "/versions/1/publish/approve"
	o.buyer.must(403, "POST", approve, nil)
	tunde.must(200, "POST", approve, nil)
	for _, x := range []map[string]any{b, o.bill(t, 12000)} {
		y := o.buyer.must(200, "GET", "/v1/bills/"+x["id"].(string), nil)
		if y["pending"] != nil || !slices.Contains(ways(y), "wallet_now") {
			t.Fatalf("approved, the bill: %v", y)
		}
	}
	paid := o.buyer.must(202, "POST", path, map[string]any{"pin": fpPin, "route": "wallet"}, "Idempotency-Key", "fe-3")
	if paid["route"] != "wallet" || (paid["state"] != "paid" && paid["state"] != "paying") {
		t.Fatalf("paid once approved: %v", paid)
	}
	if tr := o.transfers(t, 1); len(tr) != 1 {
		t.Fatalf("paid: %+v", tr)
	}
}

// A business that never pays from the wallet keeps its settings: one set
// up from another account, reading its bills, changes nothing.
func TestBillPayOnLeavesOthers(t *testing.T) {
	o := newBillsOn(t)
	o.buyer.must(200, "PUT", "/v1/bills/pay/setup", map[string]any{})
	o.admin(t, `UPDATE bill_pay_settings SET shape = 1 WHERE tenant_id = $1`, o.buyerID)
	var before string
	if err := o.w.env.DB.Admin.QueryRow(context.Background(), `SELECT row_to_json(s)::text FROM bill_pay_settings s WHERE tenant_id = $1`, o.buyerID).Scan(&before); err != nil {
		t.Fatal(err)
	}
	b := o.bill(t, 10000)
	o.buyer.must(200, "GET", "/v1/bills", nil)
	o.buyer.must(200, "GET", "/v1/bills/"+b["id"].(string), nil)
	o.buyer.must(200, "GET", "/v1/bills/pay/settings", nil)
	o.buyer.must(200, "GET", "/v1/bills/pay", nil)
	var after string
	if err := o.w.env.DB.Admin.QueryRow(context.Background(), `SELECT row_to_json(s)::text FROM bill_pay_settings s WHERE tenant_id = $1`, o.buyerID).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if before != after {
		t.Fatalf("changed:\n%s\n%s", before, after)
	}
}
