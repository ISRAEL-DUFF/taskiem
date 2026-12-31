package api_test

import (
	"context"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/moneywatch"
)

// closedWallet is a person's closed wallet with ₦3,000 in it, its alarm, and
// how to ask for that to go to a bank account of theirs.
func (w *returnsWorld) closedWallet(t *testing.T) (alarm, wallet string, to map[string]any) {
	t.Helper()
	w.srv.ReceivePayoutFeeKobo = 5_000
	_, wallet = w.youPayWorld.space(t, w.toluID)
	w.exec(t, `UPDATE tenants SET status = 'deleted', name = 'Closed personal wallet' WHERE id = $1`, w.space)
	w.exec(t, `UPDATE receive_money SET account_name = 'Taskiem / TOLU ADE' WHERE tenant_id = $1`, w.space)
	w.sv.SetBalance(wallet, 300_000)
	return w.alarm(moneywatch.Alarm{Kind: moneywatch.ClosedWallet, Ref: w.space.String(), Tenant: &w.space, Detail: map[string]string{"wallet": wallet, "why": "wallet_money"}}), wallet,
		map[string]any{"bank_code": "058", "account_number": "0123456789"}
}

// agreed is as though a second person said yes, and nothing was sent yet.
func (w *returnsWorld) agreed(t *testing.T, alarm string) {
	t.Helper()
	w.exec(t, `UPDATE wallet_returns SET state = 'sending', next_at = now(), approved_by = 'operator:ada@taskiem.test' WHERE alarm_id = $1 AND state = 'asked'`, alarm)
}

func (w *returnsWorld) stopped(t *testing.T, alarm, state, code string) {
	t.Helper()
	r, _ := w.open(t, alarm)["return"].(map[string]any)
	if r == nil || r["state"] != state || r["error"] != code {
		t.Fatalf("want %s, %s: %v", state, code, r)
	}
}

// A bank account staff froze is paid nothing out of a closed wallet either,
// asked for before it was frozen or after.
func TestOpsReturnToAFrozenAccount(t *testing.T) {
	w := newReturnsWorld(t)
	id, _, to := w.closedWallet(t)
	w.fin.askTo(w.fk, 201, "money.return", id, "Case 10", to)
	// Whose account it is stays out of the record, which is kept for good.
	asked := `SELECT count(*) FROM audit_log WHERE action = 'ops.request.ask' AND detail::text LIKE '%'||$1||'%'`
	if n, all := w.count(t, asked, "TOLU ADE"), w.count(t, asked, "money.return"); n != 0 || all != 1 {
		t.Errorf("the name is in the record %d times, of %d", n, all)
	}
	w.fin.must(201, "POST", "/v1/ops/money/frozen", map[string]any{"account_number": "0123456789", "reason": "A thief's", "step_up": w.fin.stepUp(w.fk, "ops.payouts.freeze", "number/6789")})
	w.agreed(t, id)
	w.tick(t)
	w.stopped(t, id, "failed", "ACCOUNT_FROZEN")
	w.fin.askTo(w.fk, 409, "money.return", id, "Case 10", to)
	if out := w.sv.Outflows(); len(out) != 0 {
		t.Fatalf("paid: %v", out)
	}
}

// A wallet that has its owner again keeps its money.
func TestOpsReturnOutOfAWalletTakenAgain(t *testing.T) {
	w := newReturnsWorld(t)
	id, _, to := w.closedWallet(t)
	q := w.fin.askTo(w.fk, 201, "money.return", id, "Case 10", to)
	w.exec(t, `UPDATE tenants SET status = 'active' WHERE id = $1`, w.space)
	w.boss.decide(w.bk, 409, q, "approve", "")
	w.agreed(t, id)
	w.tick(t)
	w.stopped(t, id, "failed", "WALLET_TAKEN")
	if out := w.sv.Outflows(); len(out) != 0 {
		t.Fatalf("paid: %v", out)
	}
}

// One tried before a hold is only looked up under it: found, it is recorded;
// else it waits. Nothing is sent.
func TestOpsReturnTriedBeforeAHold(t *testing.T) {
	w := newReturnsWorld(t)
	id, _, to := w.closedWallet(t)
	w.fin.askTo(w.fk, 201, "money.return", id, "Case 10", to)
	w.agreed(t, id)
	w.exec(t, `UPDATE wallet_returns SET first_sent_at = now() - interval '1 hour', tries = 1 WHERE alarm_id = $1`, id)
	hold := `INSERT INTO payout_holds (scope, reason, held_by) VALUES ('all', 'x', 'x')`
	lift := `UPDATE payout_holds SET lifted_at = now(), lifted_by = 'x', lifted_why = 'x' WHERE lifted_at IS NULL`
	w.exec(t, hold)
	w.tick(t)
	if len(w.sv.Outflows()) != 0 {
		t.Fatalf("sent under a hold: %v", w.sv.Outflows())
	}
	w.stopped(t, id, "sending", "ON_HOLD")
	w.exec(t, lift)
	w.sv.LoseNextPayment()
	w.tick(t)
	w.exec(t, hold)
	w.tick(t)
	if len(w.sv.Outflows()) != 1 || w.state(t, id) != "paid" || w.open(t, id) != nil {
		t.Fatalf("not found under the hold: %s, %v", w.state(t, id), w.sv.Outflows())
	}
}

// One whose end iswallet never says is ended by two people, on what it told
// them, once a day has passed; one that arrived closes its alarm even when
// that did not work at first.
func TestOpsReturnThatNeverEnds(t *testing.T) {
	ctx := context.Background()
	w := newReturnsWorld(t)
	id, wallet, to := w.closedWallet(t)
	w.sv.PendPayouts(true)
	w.boss.decide(w.bk, 200, w.fin.askTo(w.fk, 201, "money.return", id, "Case 10", to), "approve", "")
	w.waited(t, id)
	told := func(want int, what string) string {
		t.Helper()
		return w.fin.askTo(w.fk, want, "money.returned", id, "iswallet support, ticket 81", map[string]any{"told": what})
	}
	told(409, "paid")
	w.exec(t, `UPDATE wallet_returns SET first_sent_at = now() - interval '25 hours' WHERE alarm_id = $1`, id)
	if r := w.open(t, id)["return"].(map[string]any); r["told"] != true || r["state"] != "sent" {
		t.Fatalf("after a day: %v", r)
	}
	told(400, "maybe")
	q := told(201, "not_paid")
	w.fin.decide(w.fk, 403, q, "approve", "")
	w.boss.decide(w.bk, 200, q, "approve", "")
	w.stopped(t, id, "failed", "told")
	if n := w.count(t, `SELECT count(*) FROM audit_log WHERE action = 'money.returned' AND detail->>'told' = 'not_paid'`); n != 1 {
		t.Errorf("in the record %d times", n)
	}

	// Again, and this one arrived.
	w.sv.SetBalance(wallet, 300_000)
	w.boss.decide(w.bk, 200, w.fin.askTo(w.fk, 201, "money.return", id, "Case 10", to), "approve", "")
	for i := 0; i < 100 && w.count(t, `SELECT count(*) FROM wallet_returns WHERE alarm_id = $1 AND state = 'sent'`, id) == 0; i++ {
		time.Sleep(50 * time.Millisecond)
	}
	w.exec(t, `UPDATE wallet_returns SET first_sent_at = now() - interval '25 hours' WHERE alarm_id = $1 AND state = 'sent'`, id)
	w.boss.decide(w.bk, 200, told(201, "paid"), "approve", "")
	if err := w.srv.SendReturns(ctx); err != nil {
		t.Fatal(err)
	}
	if w.open(t, id) != nil || w.count(t, `SELECT count(*) FROM wallet_returns WHERE sealed IS NOT NULL`) != 0 {
		t.Fatalf("arrived, and still open: %v", w.open(t, id))
	}
	// Its alarm did not close then: it does the next time.
	w.exec(t, `UPDATE money_alarms SET closed_at = NULL, closed_by = NULL, note = NULL WHERE id = $1`, id)
	w.exec(t, `UPDATE wallet_returns SET next_at = now() WHERE alarm_id = $1`, id)
	if err := w.srv.SendReturns(ctx); err != nil || w.open(t, id) != nil {
		t.Fatalf("still open: %v %v", w.open(t, id), err)
	}
}

// A day the check of records missed is looked at with the next one.
func TestOpsRecordsOfAMissedDay(t *testing.T) {
	w := newReturnsWorld(t)
	w.exec(t, `UPDATE receive_money SET mode = 'live'`)
	w.checkRecords(t)
	w.exec(t, `UPDATE money_checks SET day = day - 3, next_at = NULL`)
	w.exec(t, `UPDATE receive_money SET created_at = now() - interval '30 days'`)
	w.checkRecords(t)
	if n := w.count(t, `SELECT count(DISTINCT day) FROM money_checks WHERE looks > 0`); n != 4 {
		t.Fatalf("%d of 4 days looked at", n)
	}
}
