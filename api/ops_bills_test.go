package api_test

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/connectors/iswallet"
	"github.com/israel-duff/taskiem/connectors/iswallet/iswallettest"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/webauthn/webauthntest"
)

type purchasesWorld struct {
	*billsWorld
	help, fin *opsClient
	hk, fk    *webauthntest.Authenticator
}

func newPurchasesWorld(t *testing.T) *purchasesWorld {
	t.Helper()
	w := &purchasesWorld{billsWorld: newBillsWorld(t, "Bisi Stores")}
	w.srv.RequireAdminPasskeys = false
	w.srv.Ops = &api.OpsSettings{}
	w.help, w.hk = enrolOperator(t, w.world, "ngozi@taskiem.test", ops.Support)
	w.fin, w.fk = enrolOperator(t, w.world, "fin@taskiem.test", ops.Finance)
	return w
}

func (w *purchasesWorld) act(t *testing.T, want int, id, what string) map[string]any {
	t.Helper()
	return w.help.must(want, "POST", "/v1/ops/purchases/"+id+"/"+what, map[string]any{"reason": "They wrote in, case 12", "step_up": w.help.stepUp(w.hk, "ops.purchase."+what, id)})
}

func (w *purchasesWorld) seen(t *testing.T, id string) map[string]any {
	t.Helper()
	return w.help.must(200, "GET", "/v1/ops/purchases/"+id, nil)["purchase"].(map[string]any)
}

// light prepares prepaid electricity for the business.
func (w *purchasesWorld) light(t *testing.T) string {
	t.Helper()
	return w.owner.must(201, "POST", "/v1/bills/purchases", map[string]any{"category": "electricity", "biller_id": "ikeja-electric", "customer": iswallettest.KnownMeter, "meter_type": "prepaid", "amount_kobo": 500_000})["payment"].(map[string]any)["id"].(string)
}

// Support looks a purchase up by its receipt, asks iswallet again when its
// notice never came, and sends the token to its buyer, never seeing it.
func TestOpsPurchaseLookedUpAgain(t *testing.T) {
	w := newPurchasesWorld(t)
	ctx := context.Background()
	id := w.light(t)
	w.act(t, 409, id, "look") // never confirmed
	w.sv.Next(iswallettest.Pending)
	w.buy(t, w.owner, w.key, id)
	if p := w.seen(t, id); p["status"] != "sending" || p["stuck"] != false || p["prepaid"] != true || p["business"].(map[string]any)["name"] != "Bisi Stores" {
		t.Fatalf("on its way: %v", p)
	}
	if out := w.act(t, 200, id, "look"); out["came"] != "on_its_way" || out["did"] != "" {
		t.Fatalf("asked too soon: %v", out)
	}
	w.act(t, 409, id, "token")
	// Delivered, and the notice lost.
	ps := w.sv.Payments()
	ev, err := w.sv.Complete(ps[len(ps)-1].ID)
	if err != nil {
		t.Fatal(err)
	}
	if out := w.act(t, 200, id, "look"); out["came"] != "delivered" || out["did"] != "moved" {
		t.Fatalf("asked again: %v", out)
	}
	w.env.Drain(t)
	p := w.payment(t, w.owner, id)
	token, _ := p["bill"].(map[string]any)["token"].(string)
	if p["status"] != "paid" || token == "" {
		t.Fatalf("not moved on: %v", p)
	}
	entries := func() (n int) {
		t.Helper()
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND direction = 'out' AND reference = $2`, w.biz, ps[len(ps)-1].ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := entries(); n != 1 {
		t.Fatalf("%d lines in the money log", n)
	}
	w.deliverEvent(t, ev, nil) // late: the same line, and nothing woken
	if n := entries(); n != 1 {
		t.Fatalf("its late notice made %d lines", n)
	}
	// Found by its receipt's number, however it is typed.
	ref := strings.ToUpper(strings.ReplaceAll(id, "-", "")[:12])
	for _, said := range []string{ref, strings.ToLower(ref[:4] + " " + ref[4:8] + "-" + ref[8:]), "https://taskiem.test/payments/" + id} {
		list := w.help.must(200, "POST", "/v1/ops/purchases/find", map[string]any{"number": said})["purchases"].([]any)
		if len(list) != 1 || list[0].(map[string]any)["id"] != id || list[0].(map[string]any)["reference"] != ref {
			t.Fatalf("by %q: %v", said, list)
		}
	}
	w.help.must(422, "POST", "/v1/ops/purchases/find", map[string]any{"number": "BS-123"})
	// The token again, once a day; staff are shown neither it nor the meter.
	if out := w.act(t, 200, id, "token"); out["chat"] != false {
		t.Fatalf("no chat is linked: %v", out)
	}
	w.act(t, 409, id, "token")
	v := w.seen(t, id)
	all, _ := json.Marshal([]any{v, w.help.must(200, "GET", "/v1/ops/tenants/"+w.biz.String()+"/wallet", nil)})
	if v["has_token"] != true || v["token_sent_again_at"] == nil || strings.Contains(string(all), token) || strings.Contains(string(all), "last4") || strings.Contains(string(all), iswallettest.KnownMeter) {
		t.Fatalf("staff see: %s", all)
	}
	var told, kept int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT (SELECT count(*) FROM notifications WHERE tenant_id = $1 AND link = '/payments/' || $2),
		(SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action IN ('purchase.look', 'purchase.token'))`, w.biz, id).Scan(&told, &kept); err != nil {
		t.Fatal(err)
	}
	if told != 1 || kept != 3 {
		t.Fatalf("told %d times, recorded %d times", told, kept)
	}
	// A token that never came with it is kept when iswallet has it.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE payment_bills SET token_sealed = NULL WHERE payment_id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if out := w.act(t, 200, id, "look"); out["did"] != "token" || w.seen(t, id)["has_token"] != true {
		t.Fatalf("the missing token: %v", out)
	}
	if out := w.act(t, 200, id, "look"); out["came"] != "delivered" || out["did"] != "" {
		t.Fatalf("nothing left to do: %v", out)
	}
	// The buyer left: nobody else is sent it.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE payments SET prepared_by = $2 WHERE id = $1`, id, uuid.NewString()); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `DELETE FROM staff_nudges`); err != nil {
		t.Fatal(err)
	}
	w.act(t, 409, id, "token")
	w.help.must(404, "GET", "/v1/ops/purchases/"+uuid.NewString(), nil)
}

// One that failed tells its buyer; one that stopped before anyone knew is
// Finance's to settle; and a biller that fails shows, without those the
// buyer's side stopped.
func TestOpsBillersAndFailedPurchases(t *testing.T) {
	w := newPurchasesWorld(t)
	ctx := context.Background()
	id := w.light(t)
	w.sv.Next(iswallettest.Pending)
	w.buy(t, w.owner, w.key, id)
	ps := w.sv.Payments()
	if _, err := w.sv.Fail(ps[len(ps)-1].ID, "BILLER_INACTIVE"); err != nil {
		t.Fatal(err)
	}
	if out := w.act(t, 200, id, "look"); out["came"] != "failed" || out["did"] != "moved" {
		t.Fatalf("it failed: %v", out)
	}
	w.env.Drain(t)
	if p := w.seen(t, id); p["status"] != "failed" || p["why"] == "" {
		t.Fatalf("after: %v", p)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE payments SET status = 'unknown' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if out := w.act(t, 200, id, "look"); out["did"] != "settle" || w.seen(t, id)["status"] != "unknown" {
		t.Fatalf("one person settled it: %v", out)
	}
	// Six more that failed: two for the buyer's own reasons, one with words
	// from the biller that staff do not see.
	for i, why := range []string{iswallet.BillRefusal("BILLER_INACTIVE"), "", "Meter 45012345678 is blocked", iswallet.BillRefusal("BILLER_INACTIVE"),
		iswallet.BillRefusal(iswallet.UnknownCustomer), iswallet.BillRefusal("INSUFFICIENT_FUNDS")} {
		x := w.light(t)
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE payments SET status = 'failed', reason = NULLIF($2, ''), finished_at = now() WHERE id = $1`, x, why); err != nil {
			t.Fatal(err)
		}
		if got := w.seen(t, x)["why"]; i == 2 && got != "other" || i != 1 && i != 2 && got != why {
			t.Fatalf("why %q shows as %q", why, got)
		}
	}
	// One iswallet refuses, as it happens: the wallet's limit.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE payments SET amount_kobo = 490000`); err != nil { // not the same again, which asks first
		t.Fatal(err)
	}
	x := w.light(t)
	w.sv.RefuseNextBill("LIMIT_EXCEEDED")
	w.buy(t, w.owner, w.key, x)
	if p := w.seen(t, x); p["status"] != "failed" || p["why"] != iswallet.BillRefusal("LIMIT_EXCEEDED") {
		t.Fatalf("over the limit: %v", p)
	}
	bs := w.fin.must(200, "GET", "/v1/ops/purchases", nil)["billers"].([]any)
	if len(bs) != 1 {
		t.Fatalf("billers: %v", bs)
	}
	b := bs[0].(map[string]any)
	if b["day"] != float64(8) || b["day_failed"] != float64(4) || b["day_theirs"] != float64(3) || b["failing"] != true {
		t.Fatalf("the biller: %v", b)
	}
	if n := w.help.needs(); !n["billers"] {
		t.Fatalf("not on Home: %v", n)
	}
}

// A person's own: from their account, and the token in their own chat.
func TestOpsPersonsPurchase(t *testing.T) {
	w := newStuckWorld(t)
	ctx := context.Background()
	w.srv.RequireAdminPasskeys = false
	w.srv.Ops = &api.OpsSettings{}
	help, hk := enrolOperator(t, w.world, "ngozi@taskiem.test", ops.Support)
	x := w.tolu.must(201, "POST", "/v1/me/bills/purchases", map[string]any{"category": "electricity", "biller_id": "ikeja-electric", "customer": iswallettest.KnownMeter, "meter_type": "prepaid", "amount_kobo": 500_000})["payment"].(map[string]any)
	id := x["id"].(string)
	w.paid(t, w.tolu, id)
	if _, err := w.srv.TellYouPayments(ctx); err != nil {
		t.Fatal(err)
	}
	list := help.must(200, "POST", "/v1/ops/accounts/"+w.toluID.String(), map[string]any{"why": "Asked where their token is"})["person"].(map[string]any)["purchases"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["id"] != id || list[0].(map[string]any)["business"] != nil {
		t.Fatalf("their purchases: %v", list)
	}
	said := func() (n int) {
		t.Helper()
		for _, m := range w.tolu.must(200, "GET", "/v1/me/taskiem-chat", nil)["messages"].([]any) {
			if strings.Contains(m.(map[string]any)["text"].(string), "Token:") {
				n++
			}
		}
		return n
	}
	before := said()
	help.must(200, "POST", "/v1/ops/purchases/"+id+"/token", map[string]any{"reason": "They deleted the chat", "step_up": help.stepUp(hk, "ops.purchase.token", id)})
	w.srv.WaitBackground()
	if n := said(); n != before+1 {
		t.Fatalf("the token was in their chat %d times, now %d", before, n)
	}
}

// Riders' pay that stopped, and cash held too long: the business is
// reminded, once a day, and staff change nothing.
func TestOpsRiderPay(t *testing.T) {
	w := newPurchasesWorld(t)
	ctx := context.Background()
	rows := func() []any {
		t.Helper()
		return w.fin.must(200, "GET", "/v1/ops/rider-pay", nil)["businesses"].([]any)
	}
	if len(rows()) != 0 {
		t.Fatal("nothing stands still yet")
	}
	remind := func(want int) {
		t.Helper()
		w.fin.must(want, "POST", "/v1/ops/tenants/"+w.biz.String()+"/rider-pay/remind", map[string]any{"reason": "It has been a week", "step_up": w.fin.stepUp(w.fk, "ops.rider_pay.remind", w.biz.String())})
	}
	remind(409)
	rider := uuid.New()
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO riders (id, tenant_id, phone_hash, phone, name, created_by) VALUES ($1, $2, sha256('r'), '{}', '{"name": "Musa"}', 'x')`, rider, w.biz); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO rider_payouts (id, tenant_id, batch_id, rider_id, deliveries, fees_kobo, owed_kobo, net_kobo, created_at) VALUES (gen_random_uuid(), $1, gen_random_uuid(), $2, 2, 300000, 0, 300000, now() - interval '2 days')`,
		`INSERT INTO rider_payouts (id, tenant_id, batch_id, rider_id, deliveries, fees_kobo, owed_kobo, net_kobo, status) VALUES (gen_random_uuid(), $1, gen_random_uuid(), $2, 2, 100000, 0, 100000, 'paid')`,
		`INSERT INTO rider_payouts (id, tenant_id, batch_id, rider_id, deliveries, fees_kobo, owed_kobo, net_kobo) VALUES (gen_random_uuid(), $1, gen_random_uuid(), $2, 1, 100000, 0, 100000)`, // just made
	} {
		if _, err := w.env.DB.Admin.Exec(ctx, q, w.biz, rider); err != nil {
			t.Fatal(err)
		}
	}
	list := rows()
	if len(list) != 1 {
		t.Fatalf("stopped: %v", list)
	}
	if x := list[0].(map[string]any); x["stopped"] != float64(1) || x["stopped_kobo"] != float64(300_000) || x["asked_at"] != nil {
		t.Fatalf("stopped: %v", x)
	}
	if !w.help.needs()["rider_pay"] {
		t.Fatal("not on Home")
	}
	remind(200)
	remind(409)
	w.srv.WaitBackground()
	var told int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND link = '/storefront/riders/pay'`, w.biz).Scan(&told); err != nil || told != 1 {
		t.Fatalf("told %d %v", told, err)
	}
	if rows()[0].(map[string]any)["asked_at"] == nil {
		t.Fatal("when it was reminded does not show")
	}
}

// Orders and invoices paid from a wallet that are late are counted.
func TestOpsWalletPaysCounted(t *testing.T) {
	w := newPurchasesWorld(t)
	ctx := context.Background()
	for i, q := range []string{
		`'paid', now() - interval '2 hours', NULL, NULL`,
		`'live', now() - interval '2 days', NULL, NULL`,
		`'paid', now() - interval '2 hours', now(), 'counted'`,
		`'paid', now() - interval '2 hours', now(), 'not_counted'`,
		`'paid', now(), NULL, NULL`, // just paid
	} {
		x := w.light(t)
		if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO you_pays (payment_id, tenant_id, person_id, kind, target, reference, to_wallet, title, amount_kobo, state, live_at, settled_at, outcome)
			VALUES ($1, $2, gen_random_uuid(), 'order', 'order:x:' || $3::text, 'x', true, 'x', 100, `+q+`)`, x, w.biz, strconv.Itoa(i)); err != nil {
			t.Fatal(err)
		}
	}
	got := w.help.must(200, "GET", "/v1/ops/purchases", nil)["from_wallets"].(map[string]any)
	if got["paid"] != float64(1) || got["late"] != float64(1) || got["slow"] != float64(1) || got["unmatched"] != float64(1) || got["oldest"] == nil {
		t.Fatalf("paid from wallets: %v", got)
	}
}
