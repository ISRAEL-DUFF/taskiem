package api_test

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	payconn "github.com/israel-duff/taskiem/connectors/payments"
	"github.com/israel-duff/taskiem/connectors/paystack"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/webauthn"
)

// Paying several people (paying people, phase 3): a batch's rows are each
// prepared as one payment is, a row failing a check held out with why
// before anything moves; one passkey sends the rest, each its own payment;
// staff's rows over their limit wait, and the owner's one passkey gives the
// OK for all of them; a pasted list is read a line at a time; the failed
// rows are paid again as a new batch; last time's is copied.
func TestPaySeveral(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.LoginBurst = 100
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	w.srv.AccountRails = payRails{}
	for _, c := range []*connector.Connector{payconn.New(w.srv.PaymentsOps()), paystack.New(paystack.Options{})} {
		if err := w.env.Registry.Register(c); err != nil {
			t.Fatal(err)
		}
	}
	banks := []map[string]any{{"name": "Access Bank", "code": "044"}, {"name": "Guaranty Trust Bank", "code": "058"}}
	w.srv.BillBanks = func(context.Context, uuid.UUID, string) ([]map[string]any, error) { return banks, nil }
	owner := w.tenant(t, "Ada Foods", "ada@batch.test")
	biz := uuid.MustParse(tenantOf(t, owner))
	owner.must(201, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "paystack@1", "name": "main", "mode": "test",
		"credentials": map[string]string{"secret_key": "sk_test_good"}})
	for _, s := range []map[string]any{
		{"name": "bayo", "title": "Bayo Rice Mills", "kind": "bank_account", "bank_name": "Access Bank", "account_number": "0123456789"},
		{"name": "chidi", "title": "Chidi Okeke", "kind": "bank_account", "bank_name": "Guaranty Trust Bank", "account_number": "0987654321"},
	} {
		owner.must(201, "POST", "/v1/saved", s)
	}
	key := addPasskey(t, owner, "Phone")
	runOf := func(payment string) uuid.UUID {
		t.Helper()
		var r uuid.UUID
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT run_id FROM payments WHERE id = $1`, payment).Scan(&r); err != nil {
			t.Fatal(err)
		}
		return r
	}

	// Prepared: two rows, one held out with why.
	b := owner.must(201, "POST", "/v1/payment-batches", map[string]any{"title": "Riders, week 45", "rows": []map[string]any{
		{"payee": "bayo", "amount_kobo": 1000000, "purpose": "delivery"},
		{"payee": "chidi", "amount_kobo": 2000000, "purpose": "delivery"},
		{"payee": "nobody", "amount_kobo": 500000, "purpose": "delivery"},
	}})["batch"].(map[string]any)
	id := b["id"].(string)
	held := b["held"].([]any)
	if b["count"] != float64(2) || b["total_kobo"] != float64(3000000) || len(held) != 1 || held[0].(map[string]any)["code"] != "no_payee" || held[0].(map[string]any)["row"] != float64(2) {
		t.Fatalf("prepared: %v", b)
	}
	// The held rows are kept with the batch.
	if got := owner.must(200, "GET", "/v1/payment-batches/"+id, nil)["batch"].(map[string]any); len(got["held"].([]any)) != 1 {
		t.Fatalf("held kept: %v", got["held"])
	}
	owner.must(400, "POST", "/v1/payment-batches", map[string]any{"rows": []map[string]any{}})
	// Every row held out: nothing to send, the batch let go.
	if all := owner.must(201, "POST", "/v1/payment-batches", map[string]any{"rows": []map[string]any{{"payee": "nobody", "amount_kobo": 100000}}})["batch"].(map[string]any); all["status"] != "cancelled" {
		t.Fatalf("all held: %v", all)
	}

	// One passkey for the batch; each row sent as its own payment.
	idsOf := func(b map[string]any, status string) []string {
		var out []string
		for _, x := range b["payments"].([]any) {
			if p := x.(map[string]any); p["status"] == status {
				out = append(out, p["id"].(string))
			}
		}
		return out
	}
	rows := idsOf(b, "prepared")
	if e := owner.must(403, "POST", "/v1/payment-batches/"+id+"/confirm", map[string]any{"payments": rows}); e["step_up"] == nil {
		t.Fatalf("no passkey: %v", e)
	}
	// The rows the person saw, exactly.
	if e := owner.must(409, "POST", "/v1/payment-batches/"+id+"/confirm", map[string]any{"payments": rows[:1], "passkey": stepUp(t, owner, key, "money.pay.batch", "batch:"+id)}); e["code"] != "changed" {
		t.Fatalf("not the rows shown: %v", e)
	}
	sent := owner.must(202, "POST", "/v1/payment-batches/"+id+"/confirm", map[string]any{"payments": rows, "passkey": stepUp(t, owner, key, "money.pay.batch", "batch:"+id)})["batch"].(map[string]any)
	if sent["status"] != "sent" {
		t.Fatalf("sent: %v", sent)
	}
	for _, x := range sent["payments"].([]any) {
		if p := x.(map[string]any); p["status"] != "sending" || p["run_id"] == nil {
			t.Fatalf("a row: %v", p)
		}
	}
	owner.must(409, "POST", "/v1/payment-batches/"+id+"/confirm", map[string]any{"payments": rows, "passkey": stepUp(t, owner, key, "money.pay.batch", "batch:"+id)})

	// A row fails at the bank: paid again as a new batch, its row alone.
	first := sent["payments"].([]any)[0].(map[string]any)["id"].(string)
	if _, err := w.srv.PaymentsOps().Finish(ctx, biz, runOf(first), uuid.MustParse(first), "failed", "", "", "The bank refused it.", nil, ""); err != nil {
		t.Fatal(err)
	}
	again := owner.must(201, "POST", "/v1/payment-batches/"+id+"/again", nil)["batch"].(map[string]any)
	if again["count"] != float64(1) || again["total_kobo"] != float64(1000000) {
		t.Fatalf("again: %v", again)
	}
	// Last time's, copied: the rows that went (not the failed one).
	if cp := owner.must(201, "POST", "/v1/payment-batches", map[string]any{"copy_of": id})["batch"].(map[string]any); cp["count"] != float64(1) || cp["title"] != "Riders, week 45" {
		t.Fatalf("copied: %v", cp)
	}

	// Staff: a row over their limit waits, and so does one to an account
	// the business never paid (Bayo's earlier payment failed); the owner's
	// one passkey gives the OK for every row waiting.
	owner.must(201, "PUT", "/v1/roles/payer", map[string]any{"permissions": []string{"money.pay"}})
	clerk := w.member(t, owner, "clerk@batch.test", "payer")
	ckey := addPasskey(t, clerk, "Phone")
	owner.must(200, "PUT", "/v1/pay-limits/payer", map[string]any{"one_kobo": 1500000, "day_kobo": 10000000})
	cb := clerk.must(201, "POST", "/v1/payment-batches", map[string]any{"rows": []map[string]any{
		{"payee": "bayo", "amount_kobo": 1200000, "purpose": "stock"},
		{"payee": "chidi", "amount_kobo": 1800000, "purpose": "stock"},
	}})["batch"].(map[string]any)
	cid := cb["id"].(string)
	cs := clerk.must(202, "POST", "/v1/payment-batches/"+cid+"/confirm", map[string]any{"payments": idsOf(cb, "prepared"),
		"passkey": stepUp(t, clerk, ckey, "money.pay.batch", "batch:"+cid)})["batch"].(map[string]any)
	if cs["waiting"] != float64(2) {
		t.Fatalf("staff's batch: %v", cs)
	}
	clerk.must(403, "POST", "/v1/payment-batches/"+cid+"/approve", map[string]any{"payments": idsOf(cs, "waiting_ok")})
	ok := owner.must(200, "POST", "/v1/payment-batches/"+cid+"/approve", map[string]any{"payments": idsOf(cs, "waiting_ok"),
		"passkey": stepUp(t, owner, key, "money.pay.approve", "batch:"+cid)})["batch"].(map[string]any)
	for _, r := range ok["results"].([]any) {
		if r.(map[string]any)["code"] != nil {
			t.Fatalf("approved: %v", ok)
		}
	}
	// The waiting row's run now passes its check.
	var wid string
	for _, x := range ok["payments"].([]any) {
		if p := x.(map[string]any); p["needs_ok"] == "limit" {
			wid = p["id"].(string)
		}
	}
	if out, err := w.srv.PaymentsOps().Check(ctx, biz, runOf(wid), uuid.MustParse(wid),
		payconn.CheckIn{AmountKobo: 1800000, BankCode: "058", AccountNumber: "0987654321", NeedsOK: true}); err != nil || out["status"] != "sending" {
		t.Fatalf("after the owner's OK: %v %v", out, err)
	}

	// A pasted list, a line at a time.
	lines := owner.must(200, "POST", "/v1/payment-batches/read", map[string]any{"text": "Chidi 0987654321 GTBank 45k\nnot a payment\nMusa 0123456789 30k"})["lines"].([]any)
	l0, l1, l2 := lines[0].(map[string]any), lines[1].(map[string]any), lines[2].(map[string]any)
	if l0["name"] != "Chidi" || l0["account_number"] != "0987654321" || l0["bank_name"] != "Guaranty Trust Bank" || l0["amount_kobo"] != float64(4500000) || l0["payee"] != "chidi" || l0["problem"] != nil {
		t.Fatalf("line 1: %v", l0)
	}
	if l1["problem"] == nil || l2["problem"] == nil || l2["payee"] != "bayo" {
		t.Fatalf("lines 2 and 3: %v %v", l1, l2)
	}

	// A line by a saved name, what it says it is for, and one with no
	// account: what it does say is kept.
	lines = owner.must(200, "POST", "/v1/payment-batches/read", map[string]any{"text": "@bayo 45k for wages\nChidi 0987654321 GTBank 45k for wages\nMusa 5000"})["lines"].([]any)
	l0, l1, l2 = lines[0].(map[string]any), lines[1].(map[string]any), lines[2].(map[string]any)
	if l0["payee"] != "bayo" || l0["amount_kobo"] != float64(4500000) || l0["purpose"] != "wages" || l0["problem"] != nil {
		t.Fatalf("a saved name: %v", l0)
	}
	if l1["name"] != "Chidi" || l1["purpose"] != "wages" || l1["amount_kobo"] != float64(4500000) || l1["problem"] != nil {
		t.Fatalf("for wages: %v", l1)
	}
	if l2["name"] != "Musa" || l2["amount_kobo"] != float64(500000) || l2["problem"] == nil {
		t.Fatalf("no account: %v", l2)
	}

	// Cancelled: what was not sent is let go.
	c := owner.must(201, "POST", "/v1/payment-batches", map[string]any{"rows": []map[string]any{{"payee": "bayo", "amount_kobo": 100000}}})["batch"].(map[string]any)
	if got := owner.must(200, "POST", "/v1/payment-batches/"+c["id"].(string)+"/cancel", nil)["batch"].(map[string]any); got["status"] != "cancelled" || got["count"] != float64(0) {
		t.Fatalf("cancelled: %v", got)
	}
	if list := owner.must(200, "GET", "/v1/payment-batches", nil)["batches"].([]any); len(list) < 5 {
		t.Fatalf("batches: %d", len(list))
	}

	// A row whose saved account changed since the batch was prepared is
	// refused and cancelled; the rest go.
	dayo := owner.must(201, "POST", "/v1/saved", map[string]any{"name": "dayo", "title": "Dayo Oils", "kind": "bank_account", "bank_name": "Access Bank",
		"account_number": fitting(t, "044", "111222333")})["saved"].(map[string]any)
	ab := owner.must(201, "POST", "/v1/payment-batches", map[string]any{"rows": []map[string]any{
		{"payee": "bayo", "amount_kobo": 210000, "purpose": "stock"},
		{"payee": "dayo", "amount_kobo": 220000, "purpose": "stock"},
	}})["batch"].(map[string]any)
	aid := ab["id"].(string)
	ch := challengeFrom(t, owner.must(200, "POST", "/v1/saved/step-up/options", map[string]any{"operation": "saved.change", "target": dayo["id"]}))
	owner.must(200, "PUT", "/v1/saved/"+dayo["id"].(string), map[string]any{"account_number": fitting(t, "044", "444555666"), "passkey": key.Assert(ch).JSON()})
	as := owner.must(202, "POST", "/v1/payment-batches/"+aid+"/confirm", map[string]any{"payments": idsOf(ab, "prepared"),
		"passkey": stepUp(t, owner, key, "money.pay.batch", "batch:"+aid)})["batch"].(map[string]any)
	codes := map[string]any{}
	for _, r := range as["results"].([]any) {
		codes[r.(map[string]any)["payment"].(string)] = r.(map[string]any)["code"]
	}
	for _, x := range as["payments"].([]any) {
		p := x.(map[string]any)
		want, code := "sending", any(nil)
		if p["payee"] == "Dayo Oils" {
			want, code = "cancelled", "account_changed"
		}
		if p["status"] != want || codes[p["id"].(string)] != code {
			t.Fatalf("a changed row: %v %v", p, codes)
		}
	}

	// More accounts to check than the bank is asked about in a minute: the
	// rows over are held, said as they are.
	var many []map[string]any
	for range 31 {
		many = append(many, map[string]any{"account_number": "0123456789", "bank_name": "Access Bank", "amount_kobo": 100000, "purpose": "stock"})
	}
	mb := owner.must(201, "POST", "/v1/payment-batches", map[string]any{"rows": many})["batch"].(map[string]any)
	limited := false
	for _, h := range mb["held"].([]any) {
		if h := h.(map[string]any); h["code"] == "name_not_checked" && strings.HasPrefix(h["problem"].(string), "Too many accounts to check at once") {
			limited = true
		}
	}
	if !limited {
		t.Fatalf("no row held for checking too many: %v", mb["held"])
	}

	// The same payment again, not said to pay again: refused, and counted as
	// refused where the batch is read, not only left out of its count.
	rb := owner.must(201, "POST", "/v1/payment-batches", map[string]any{"rows": []map[string]any{{"payee": "bayo", "amount_kobo": 210000, "purpose": "stock"}}})["batch"].(map[string]any)
	rid := rb["id"].(string)
	rs := owner.must(202, "POST", "/v1/payment-batches/"+rid+"/confirm", map[string]any{"payments": idsOf(rb, "prepared"),
		"passkey": stepUp(t, owner, key, "money.pay.batch", "batch:"+rid)})["batch"].(map[string]any)
	if rs["count"] != float64(0) || rs["rejected"] != float64(1) || rs["results"].([]any)[0].(map[string]any)["code"] != "pay_again" {
		t.Fatalf("refused: %v", rs)
	}
	for _, x := range owner.must(200, "GET", "/v1/payment-batches", nil)["batches"].([]any) {
		if b := x.(map[string]any); b["id"] == rid && b["rejected"] != float64(1) {
			t.Fatalf("refused, listed: %v", b)
		}
	}

	// The payments, a page at a time: none left out past the first 100.
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO payments SELECT (jsonb_populate_record(p, jsonb_build_object('id', gen_random_uuid(), 'batch_id', NULL, 'run_id', NULL))).*
		FROM payments p, generate_series(1, 100) WHERE p.id = $1`, first); err != nil {
		t.Fatal(err)
	}
	seen, offset := map[string]bool{}, 0
	for {
		page := owner.must(200, "GET", fmt.Sprintf("/v1/payments?offset=%d", offset), nil)
		for _, x := range page["payments"].([]any) {
			seen[x.(map[string]any)["id"].(string)] = true
		}
		next, ok := page["next_offset"].(float64)
		if !ok {
			break
		}
		offset = int(next)
	}
	var all int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM payments WHERE tenant_id = $1`, biz).Scan(&all); err != nil {
		t.Fatal(err)
	}
	if offset == 0 || len(seen) != all {
		t.Fatalf("pages gave %d of %d", len(seen), all)
	}
}
