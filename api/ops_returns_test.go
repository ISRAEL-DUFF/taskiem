package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/moneywatch"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/webauthn/webauthntest"
)

type returnsWorld struct {
	*stuckWorld
	fin, boss *opsClient
	fk, bk    *webauthntest.Authenticator
	alarm     func(moneywatch.Alarm) string
}

func newReturnsWorld(t *testing.T) *returnsWorld {
	t.Helper()
	w := &returnsWorld{stuckWorld: newStuckWorld(t)}
	w.srv.RequireAdminPasskeys = false
	w.srv.Ops = &api.OpsSettings{}
	w.env.Vault.Platform["iswallet"]["live"] = map[string]string{"api_key": "isw_platform_live", "shared_client": "true"}
	w.fin, w.fk = enrolOperator(t, w.world, "fin@taskiem.test", ops.Finance)
	w.boss, w.bk = enrolOperator(t, w.world, "ada@taskiem.test", ops.Owner)
	w.alarm = func(a moneywatch.Alarm) string {
		t.Helper()
		if err := moneywatch.Raise(context.Background(), w.env.Store.Pool, a); err != nil {
			t.Fatal(err)
		}
		var id uuid.UUID
		if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT id FROM money_alarms WHERE ref = $1`, a.Ref).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id.String()
	}
	return w
}

func (w *returnsWorld) look(t *testing.T, want int, id string) map[string]any {
	t.Helper()
	out := w.fin.must(want, "POST", "/v1/ops/money/alarms/"+id+"/look", nil)
	if want != 200 {
		return out
	}
	return out["found"].(map[string]any)
}

func (w *returnsWorld) open(t *testing.T, id string) map[string]any {
	t.Helper()
	for _, a := range w.fin.must(200, "GET", "/v1/ops/money/alarms", nil)["alarms"].([]any) {
		if m := a.(map[string]any); m["id"] == id {
			return m
		}
	}
	return nil
}

func (w *returnsWorld) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := w.env.DB.Admin.Exec(context.Background(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

func (w *returnsWorld) tick(t *testing.T) {
	t.Helper()
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE wallet_returns SET next_at = now() WHERE state IN ('sending', 'sent')`); err != nil {
		t.Fatal(err)
	}
	if err := w.srv.SendReturns(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func (w *returnsWorld) state(t *testing.T, alarm string) string {
	t.Helper()
	var st string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT state FROM wallet_returns WHERE alarm_id = $1 ORDER BY created_at DESC LIMIT 1`, alarm).Scan(&st); err != nil {
		t.Fatal(err)
	}
	return st
}

// waited waits for what approving starts by itself to have looked at it.
func (w *returnsWorld) waited(t *testing.T, alarm string) {
	t.Helper()
	for range 100 {
		if w.count(t, `SELECT count(*) FROM wallet_returns WHERE alarm_id = $1 AND (error IS NOT NULL OR state IN ('sent', 'paid', 'failed'))`, alarm) > 0 {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("nothing was sent")
}

// Money in a wallet nobody holds goes back to the bank account it came
// from: once, though the first answer is lost, and only when two agree.
func TestOpsMoneyWithNoOwnerGoesBack(t *testing.T) {
	w := newReturnsWorld(t)
	w.srv.ReceivePayoutFeeKobo = 5_000
	w.sv.PayoutFeeKobo = 5_000
	w.sv.SetBalance("w_gone", 0)
	w.sv.CreditFrom("w_gone", "cr_1", "GTBank", "058", "0099887766", 500_000, time.Now())
	w.sv.CreditFrom("w_gone", "cr_2", "Access Bank", "", "0011223344", 200_000, time.Now())
	one, two := int64(500_000), int64(200_000)
	id := w.alarm(moneywatch.Alarm{Kind: moneywatch.NoOwner, Ref: "iswallet:cr_1", AmountKobo: &one, Detail: map[string]string{"wallet": "w_gone"}})
	id2 := w.alarm(moneywatch.Alarm{Kind: moneywatch.NoOwner, Ref: "iswallet:cr_2", AmountKobo: &two, Detail: map[string]string{"wallet": "w_gone"}})

	x := w.look(t, 200, id)
	if x["whose"] != "nobody" || x["can"] != "return" || x["to"] != "GTBank ••7766" || x["amount_kobo"] != float64(495_000) || x["holds_kobo"] != float64(700_000) {
		t.Fatalf("found: %v", x)
	}
	w.fin.must(409, "POST", "/v1/ops/money/alarms/"+id+"/record", map[string]any{"reason": "x", "step_up": w.fin.stepUp(w.fk, "ops.money.record", id)})

	q := w.fin.askTo(w.fk, 201, "money.return", id, "Case 9: nobody's wallet", nil)
	w.fin.askTo(w.fk, 409, "money.return", id, "again", nil)
	if a := w.open(t, id); a["returning"] != true || a["return"] != nil {
		t.Errorf("asked for: %v", a)
	}
	w.fin.decide(w.fk, 403, q, "approve", "")
	seen := w.boss.requests("waiting")[0].(map[string]any)
	if seen["target_name"] != "₦4,950 to GTBank ••7766" || strings.Contains(toJSON(seen), "0099887766") || !strings.Contains(toJSON(seen), "EZE NGOZI") && !strings.Contains(toJSON(seen), "account_name") {
		t.Errorf("the second person reads: %v", seen)
	}
	w.sv.LoseNextPayment()
	w.boss.decide(w.bk, 200, q, "approve", "")
	w.waited(t, id)
	if len(w.sv.Outflows()) != 1 || w.state(t, id) != "sending" {
		t.Fatalf("after a lost answer: %s, %v", w.state(t, id), w.sv.Outflows())
	}
	w.look(t, 409, id) // on its way
	w.fin.must(409, "POST", "/v1/ops/money/alarms/"+id+"/close", map[string]any{"note": "x", "step_up": w.fin.stepUp(w.fk, "ops.money.alarm.close", id)})
	w.tick(t)
	w.tick(t)
	if out := w.sv.Outflows(); len(out) != 1 || out[0].AmountKobo != 495_000 || out[0].AccountNumber != "0099887766" || out[0].WalletID != "w_gone" || w.state(t, id) != "paid" {
		t.Fatalf("sent back: %s, %v", w.state(t, id), out)
	}
	if w.open(t, id) != nil || w.count(t, `SELECT count(*) FROM money_alarms WHERE id = $1 AND note = 'Sent back: ₦4,950 to GTBank ••7766.' AND closed_by = 'operator:ada@taskiem.test'`, id) != 1 {
		t.Error("the alarm is still open, or does not say how it ended")
	}
	if w.count(t, `SELECT count(*) FROM wallet_returns WHERE sealed IS NOT NULL`)+w.count(t, `SELECT count(*) FROM audit_log WHERE detail::text LIKE '%0099887766%'`)+
		w.count(t, `SELECT count(*) FROM operator_requests WHERE detail::text LIKE '%0099887766%'`) != 0 {
		t.Error("an account number is kept")
	}

	// The second, whose bank iswallet names without its code, through a bank
	// that says no: it can be asked for again, and pays only its own fee.
	w.sv.PendPayouts(true)
	q = w.fin.askTo(w.fk, 201, "money.return", id2, "Case 9", nil)
	w.boss.decide(w.bk, 200, q, "approve", "")
	w.waited(t, id2)
	if w.state(t, id2) != "sent" {
		t.Fatalf("with the bank: %s", w.state(t, id2))
	}
	w.sv.SettleOutflow(w.sv.Outflows()[1].ID, "failed")
	w.tick(t)
	if a := w.open(t, id2); a == nil || a["return"].(map[string]any)["state"] != "failed" {
		t.Fatalf("sent back by the bank: %v", a)
	}
	w.sv.PendPayouts(false)
	w.sv.SetBalance("w_gone", 200_000)
	q = w.fin.askTo(w.fk, 201, "money.return", id2, "Case 9", nil)
	w.boss.decide(w.bk, 200, q, "approve", "")
	w.waited(t, id2)
	for range 40 { // the first's failure is there already: wait for this one
		if w.state(t, id2) == "paid" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if out := w.sv.Outflows(); len(out) != 3 || out[2].AmountKobo != 195_000 || out[2].BankCode != "044" || w.open(t, id2) != nil {
		t.Fatalf("again: %v", out)
	}
	// Money of a kind only a dashboard refunds, and a wallet not said.
	w.look(t, 409, w.alarm(moneywatch.Alarm{Kind: moneywatch.ChargedTwice, Ref: "ps_1"}))
	w.look(t, 409, w.alarm(moneywatch.Alarm{Kind: moneywatch.NoOwner, Ref: "iswallet:x"}))
}

// What a closed account's wallet holds goes only to an account in the name
// it was in, and not while a hold is on it.
func TestOpsClosedWalletIsPaidOut(t *testing.T) {
	ctx := context.Background()
	w := newReturnsWorld(t)
	w.srv.ReceivePayoutFeeKobo = 5_000
	_, wallet := w.youPayWorld.space(t, w.toluID)
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE tenants SET status = 'deleted', name = 'Closed personal wallet' WHERE id = $1`, w.space); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE receive_money SET account_name = 'Taskiem / TOLU ADE' WHERE tenant_id = $1`, w.space); err != nil {
		t.Fatal(err)
	}
	w.sv.SetBalance(wallet, 300_000)
	id := w.alarm(moneywatch.Alarm{Kind: moneywatch.ClosedWallet, Ref: w.space.String(), Tenant: &w.space, Detail: map[string]string{"wallet": wallet, "why": "wallet_money"}})
	x := w.look(t, 200, id)
	if x["whose"] != "closed_person" || x["can"] != "pay_person" || x["amount_kobo"] != float64(295_000) || strings.Contains(toJSON(x), "TOLU") {
		t.Fatalf("found: %v", x)
	}
	to := func(number string) map[string]any {
		return map[string]any{"bank_code": "058", "account_number": number}
	}
	w.sv.Names["0111111111"] = "TOLU BAKARE"
	w.fin.askTo(w.fk, 409, "money.return", id, "x", nil)
	w.fin.askTo(w.fk, 409, "money.return", id, "x", to("123"))
	w.fin.askTo(w.fk, 409, "money.return", id, "x", to("0111111111"))
	w.fin.askTo(w.fk, 409, "money.return", id, "x", to("0000000000"))
	w.fin.askTo(w.fk, 409, "money.return", id, "x", map[string]any{"bank_code": "nope", "account_number": "0123456789"})

	// Someone else's deposit in it comes first.
	kobo := int64(50_000)
	other := w.alarm(moneywatch.Alarm{Kind: moneywatch.NoOwner, Ref: "iswallet:late", AmountKobo: &kobo, Detail: map[string]string{"wallet": wallet}})
	if x := w.look(t, 200, id); x["can"] != "nothing" {
		t.Errorf("with someone else's money in it: %v", x)
	}
	w.fin.must(200, "POST", "/v1/ops/money/alarms/"+other+"/close", map[string]any{"note": "iswallet sent it back", "step_up": w.fin.stepUp(w.fk, "ops.money.alarm.close", other)})

	w.fin.must(201, "POST", "/v1/ops/money/holds", map[string]any{"tenant": w.space.String(), "scope": "wallets", "reason": "Fraud?", "step_up": w.fin.stepUp(w.fk, "ops.payouts.hold", w.space.String()+"/wallets")})
	w.fin.askTo(w.fk, 409, "money.return", id, "x", to("0123456789"))
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE payout_holds SET lifted_at = now(), lifted_by = 'x', lifted_why = 'x'`); err != nil {
		t.Fatal(err)
	}
	q := w.fin.askTo(w.fk, 201, "money.return", id, "Case 10", to("0123456789"))
	// Put on hold after two agreed: it waits, and nothing is sent.
	w.exec(t, `UPDATE wallet_returns SET state = 'sending', next_at = now(), approved_by = 'x' WHERE alarm_id = $1`, id)
	w.exec(t, `INSERT INTO payout_holds (scope, reason, held_by) VALUES ('all', 'x', 'x')`)
	w.tick(t)
	if a := w.open(t, id); len(w.sv.Outflows()) != 0 || a["return"].(map[string]any)["error"] != "ON_HOLD" {
		t.Fatalf("on hold: %v", a)
	}
	w.exec(t, `UPDATE payout_holds SET lifted_at = now(), lifted_by = 'x', lifted_why = 'x' WHERE lifted_at IS NULL`)
	w.exec(t, `UPDATE wallet_returns SET state = 'asked', next_at = NULL, approved_by = NULL, error = NULL WHERE alarm_id = $1`, id)
	w.boss.decide(w.bk, 200, q, "approve", "")
	w.waited(t, id)
	if out := w.sv.Outflows(); len(out) != 1 || out[0].AmountKobo != 295_000 || out[0].AccountNumber != "0123456789" || w.open(t, id) != nil {
		t.Fatalf("paid out: %v, %s", out, w.state(t, id))
	}
}

// A transfer between Taskiem wallets goes back to the wallet it came from,
// whose own list then has it; and money whose wallet is a business's after
// all is recorded for it by one person, and moves nowhere.
func TestOpsTransferGoesBackAndMoneyIsRecorded(t *testing.T) {
	ctx := context.Background()
	w := newReturnsWorld(t)
	_, tolu := w.youPayWorld.space(t, w.toluID)
	w.sv.SetBalance(tolu, 0)
	w.sv.SetBalance("w_gone", 80_000)
	kobo := int64(80_000)
	id := w.alarm(moneywatch.Alarm{Kind: moneywatch.NoOwner, Ref: "transfer:trf_9", AmountKobo: &kobo, Detail: map[string]string{"wallet": "w_gone", "from_tenant": w.space.String()}})
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE receive_money SET mode = 'live' WHERE tenant_id = $1`, w.space); err != nil {
		t.Fatal(err)
	}
	if x := w.look(t, 200, id); x["can"] != "return" || x["amount_kobo"] != float64(kobo) {
		t.Fatalf("found: %v", x)
	}
	q := w.fin.askTo(w.fk, 201, "money.return", id, "Case 11", nil)
	w.boss.decide(w.bk, 200, q, "approve", "")
	w.waited(t, id)
	w.tick(t)
	if w.sv.Balance(tolu) != kobo || w.sv.Balance("w_gone") != 0 || len(w.sv.Transfers()) != 1 || w.open(t, id) != nil {
		t.Fatalf("back: %s, %v", w.state(t, id), w.sv.Transfers())
	}
	if n := w.count(t, `SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND direction = 'in' AND amount_kobo = $2`, w.space, kobo); n != 1 {
		t.Errorf("written to the wallet's own list %d times", n)
	}

	owner := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	shop := uuid.MustParse(tenantOf(t, owner))
	owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "ada@obi.test", "bvn": "22212345678"})
	var wallet, ref string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT wallet_id, account_reference FROM receive_money WHERE tenant_id = $1`, shop).Scan(&wallet, &ref); err != nil {
		t.Fatal(err)
	}
	w.sv.Credit(wallet, ref, "cr_7", 90_000, time.Now().Add(-time.Hour))
	id = w.alarm(moneywatch.Alarm{Kind: moneywatch.NoOwner, Ref: "iswallet:cr_7", Detail: map[string]string{"wallet": wallet}})
	lost := w.alarm(moneywatch.Alarm{Kind: moneywatch.NoOwner, Ref: "iswallet:cr_8", Detail: map[string]string{"wallet": wallet}})
	if x := w.look(t, 200, id); x["whose"] != "business" || x["can"] != "record" || x["business_name"] != "Ada Obi Stores" {
		t.Fatalf("found: %v", x)
	}
	w.fin.askTo(w.fk, 409, "money.return", id, "x", nil)
	record := func(want int, id string) {
		t.Helper()
		w.fin.must(want, "POST", "/v1/ops/money/alarms/"+id+"/record", map[string]any{"reason": "Case 12", "step_up": w.fin.stepUp(w.fk, "ops.money.record", id)})
	}
	record(200, id)
	record(409, lost) // iswallet has no such payment: the alarm stays
	if w.open(t, id) != nil || w.open(t, lost) == nil || w.count(t, `SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND amount_kobo = 90000`, shop) != 1 ||
		w.count(t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'money.recorded'`, shop) != 1 {
		t.Error("not recorded once, in the business's own record too")
	}

	// One dropped between two wallets, for a person who does hold theirs.
	other, _, space, toWallet := w.person(t, "+2348031119402")
	_ = other
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO wallet_transfers_in (tenant_id, transfer_id, to_wallet, amount_kobo, occurred_at, done_at, outcome) VALUES ($1, 'trf_5', $2, 7000, now(), now(), 'dropped')`, shop, toWallet); err != nil {
		t.Fatal(err)
	}
	id = w.alarm(moneywatch.Alarm{Kind: moneywatch.NoOwner, Ref: "transfer:trf_5", Detail: map[string]string{"wallet": toWallet, "from_tenant": shop.String()}})
	if x := w.look(t, 200, id); x["whose"] != "person" || x["business"] != nil {
		t.Fatalf("a person's: %v", x)
	}
	record(200, id)
	if w.count(t, `SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND amount_kobo = 7000`, space) != 1 {
		t.Error("the person's transfer was not recorded")
	}
}
