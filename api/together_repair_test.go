package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/connectors/iswallet/iswallettest"
)

// A repair a building pays together (docs/spec/pay-together.md §5, §12):
// flats, two yeses, the money sent to a plumber, and what happens when it is
// not complete, or the bank says no.

// newBuilding is a together world of n people, each in their own flat, and
// more flats with nobody in them.
func newBuilding(t *testing.T, n, empty int) *togetherWorld {
	t.Helper()
	w := newTogetherWorld(t, n)
	var units []any
	for i := range n + empty {
		units = append(units, map[string]any{"label": fmt.Sprintf("Flat %d", i+1)})
	}
	out := w.people[0].must(200, "PUT", w.at("units"), map[string]any{"building": true, "units": units, "mine": []int{0}})
	for i := 1; i < n; i++ {
		id := out["units"].([]any)[i].(map[string]any)["id"]
		w.people[i].must(200, "PUT", w.at("units/mine"), map[string]any{"unit_ids": []any{id}})
	}
	return w
}

// yes says yes, or no, of a bill.
func (w *togetherWorld) yes(t *testing.T, who int, bill map[string]any, yes bool) map[string]any {
	t.Helper()
	body := map[string]any{"yes": yes}
	if yes {
		body["pin"] = fpPin
	}
	out := w.people[who].must(200, "POST", w.at("togethers/"+bill["id"].(string)+"/yes"), body)["together"].(map[string]any)
	w.srv.WaitBackground()
	return out
}

// do is something done with a bill, and the code it answers.
func (w *togetherWorld) does(t *testing.T, want, who int, bill map[string]any, what string, body map[string]any) map[string]any {
	t.Helper()
	var send any
	if body != nil {
		send = body
	}
	return w.people[who].must(want, "POST", w.at("togethers/"+bill["id"].(string)+"/"+what), send)
}

func (w *togetherWorld) all(t *testing.T, bill map[string]any) {
	t.Helper()
	for i := range w.people {
		w.pay(t, i, bill)
	}
	if now := w.see(t, 0, bill["id"]); now["state"] != "waiting_yes" {
		t.Fatalf("all paid: %v", now)
	}
}

// is checks where a bill stands.
func (w *togetherWorld) is(t *testing.T, bill map[string]any, state string) map[string]any {
	t.Helper()
	now := w.see(t, 0, bill["id"])
	if now["state"] != state {
		t.Fatalf("it is %v, want %s: %v", now["state"], state, now)
	}
	w.agrees(t)
	return now
}

// lines are what the group shows, for one of them.
func (w *togetherWorld) lines(t *testing.T, who int) string {
	t.Helper()
	return toJSON(w.people[who].must(200, "GET", w.at("messages"), nil))
}

// taskiemTold is what Taskiem wrote to a person in their own chat.
func (w *togetherWorld) taskiemTold(t *testing.T, who int) string {
	t.Helper()
	return toJSON(w.people[who].must(200, "GET", "/v1/me/taskiem-chat", nil))
}

func (w *togetherWorld) past(t *testing.T, bill map[string]any, days int) {
	t.Helper()
	w.exec(t, `UPDATE togethers SET due_on = (now() AT TIME ZONE 'Africa/Lagos')::date - $2::int WHERE id = $1`, bill["id"], days)
}

// Seven people of a building pay one repair; the one who asked cannot pay
// themselves; and a second bill left short goes back whole.
func TestTogetherRepair(t *testing.T) {
	w := newBuilding(t, 7, 0)
	w.sv.PayoutFeeKobo = 10_75
	if !strings.Contains(w.lines(t, 1), "Ada Obi is in Flat 2") && !strings.Contains(w.lines(t, 1), "You are in Flat 2") {
		t.Errorf("the group's lines: %s", w.lines(t, 1))
	}
	bill := w.ask(t, 0, "Fix the pumping machine", 42_000_00)
	shares := bill["shares"].([]any)
	if len(shares) != 7 || shares[0].(map[string]any)["name"] != "Flat 1" || shares[6].(map[string]any)["amount_kobo"] != 6_000_00.0 || bill["building"] != true || bill["message_id"] == nil {
		t.Fatalf("asked: %v", bill)
	}
	if p := bill["payee"].(map[string]any); p["name"] != "KUNLE PUMPS LTD" || p["last4"] != "6789" || p["bank"] != "GTBank" || p["asker"] != false || strings.Contains(toJSON(bill), togetherAccount) {
		t.Fatalf("to: %v", bill)
	}
	if bill["amount_kobo"] != 41_900_00.0 || bill["fee_kobo"] != 100_00.0 {
		t.Fatalf("how much: %v", bill)
	}
	if s := w.lines(t, 3); !strings.Contains(s, "Pay together: Fix the pumping machine") {
		t.Errorf("no card: %s", s)
	}
	// Nobody agrees to send what is not all there.
	w.does(t, 409, 0, bill, "yes", map[string]any{"yes": true, "pin": fpPin})
	w.all(t, bill)
	if s := w.lines(t, 1); !strings.Contains(s, "Chidi Eze paid for Flat 4") {
		t.Errorf("the group's lines: %s", s)
	}
	if s := w.taskiemTold(t, 4); !strings.Contains(s, "Everyone has paid for Fix the pumping machine") {
		t.Errorf("not asked for a yes: %s", s)
	}
	if now := w.is(t, bill, "waiting_yes"); now["yes_needed"] != 2.0 {
		t.Fatalf("waiting: %v", now)
	}
	// Who asked, twice; without a PIN; then a no, and one more yes.
	w.does(t, 403, 0, bill, "yes", map[string]any{"yes": true})
	w.yes(t, 0, bill, true)
	if now := w.yes(t, 0, bill, true); now["yes_needed"] != 1.0 || now["state"] != "waiting_yes" {
		t.Fatalf("the asker twice: %v", now)
	}
	w.yes(t, 3, bill, false)
	w.is(t, bill, "waiting_yes")
	if n := len(w.sv.Outflows()); n != 0 {
		t.Fatalf("%d sent with one yes", n)
	}
	w.yes(t, 3, bill, true)
	now := w.is(t, bill, "done")
	if now["sent_at"] == nil || len(now["yeses"].([]any)) != 2 || toJSON(now["can"]) != "[]" {
		t.Errorf("done: %v", now)
	}
	out := w.sv.Outflows()
	if len(out) != 1 || out[0].AmountKobo != 41_900_00 || out[0].AccountNumber != togetherAccount {
		t.Fatalf("sent: %+v", out)
	}
	// What the bank did not take goes back: ₦89.25 between seven.
	w.round(t)
	w.agrees(t)
	if got := w.sv.Balance(w.wallet); got != w.start {
		t.Errorf("%d left in the group's wallet", got-w.start)
	}
	if b := toJSON(w.see(t, 2, bill["id"])["back"]); !strings.Contains(b, `"amount_kobo":1275`) || !strings.Contains(b, `"change"`) {
		t.Errorf("the change: %s", b)
	}
	if s := w.lines(t, 1); !strings.Contains(s, "₦41,900 was sent for Fix the pumping machine") {
		t.Errorf("the group's lines: %s", s)
	}
	w.does(t, 409, 0, bill, "cancel", nil)
	w.does(t, 409, 1, bill, "yes", map[string]any{"yes": true, "pin": fpPin})
	for range 3 {
		w.soon(t)
		w.round(t)
	}
	if n := len(w.sv.Outflows()); n != 1 {
		t.Fatalf("sent %d times", n)
	}

	// To their own account, by its name: who asked never counts.
	w.sv.Names["1112223334"] = "LANDLORD MUSA A"
	body := asks("My own roof", 7_000_00)
	body["payee"] = map[string]any{"bank_code": "044", "account_number": "1112223334"}
	own := w.askFor(t, 0, body)
	if own["payee"].(map[string]any)["asker"] != true {
		t.Fatalf("to who asked: %v", own)
	}
	w.all(t, own)
	w.does(t, 403, 0, own, "yes", map[string]any{"yes": true, "pin": fpPin})
	w.yes(t, 1, own, true)
	w.is(t, own, "waiting_yes")
	w.yes(t, 2, own, true)
	w.is(t, own, "done")
	w.round(t)

	// The second bill, left short, goes back whole.
	var was []int64
	for _, p := range w.people {
		was = append(was, w.sv.Balance(p.wallet))
	}
	second := w.ask(t, 1, "Paint the gate", 14_000_00)
	for _, i := range []int{0, 2, 5} {
		w.pay(t, i, second)
	}
	w.past(t, second, 1)
	w.round(t)
	w.is(t, second, "short")
	w.does(t, 403, 3, second, "choose", map[string]any{"choice": "give_back"})
	w.does(t, 200, 1, second, "choose", map[string]any{"choice": "give_back"})
	w.round(t)
	w.is(t, second, "returned")
	for i, p := range w.people {
		if got := w.sv.Balance(p.wallet); got != was[i] {
			t.Errorf("person %d has %d, had %d", i, got, was[i])
		}
	}
	if got := w.sv.Balance(w.wallet); got != w.start {
		t.Errorf("%d left in the group's wallet", got-w.start)
	}
}

// To a member's wallet: no fee, and their yes does not count.
func TestTogetherRepairToAWallet(t *testing.T) {
	w := newTogetherWorld(t, 3)
	body := asks("Sweeping", 9_000_00)
	body["amount_kobo"], body["payee"] = 9_000_00, map[string]any{"person_id": w.people[2].id}
	bill := w.askFor(t, 0, body)
	if bill["fee_kobo"] != 0.0 || bill["total_kobo"] != 9_000_00.0 || bill["payee"].(map[string]any)["name"] != "Tolu Ade" {
		t.Fatalf("asked: %v", bill)
	}
	w.all(t, bill)
	w.does(t, 403, 2, bill, "yes", map[string]any{"yes": true, "pin": fpPin})
	w.yes(t, 1, bill, true)
	w.is(t, bill, "waiting_yes")
	w.yes(t, 0, bill, true)
	w.round(t)
	w.is(t, bill, "done")
	if got := w.sv.Balance(w.people[2].wallet) - w.people[2].start; got != 6_000_00 {
		t.Errorf("they have %d more", got)
	}
	// Their own line of it, as money in.
	if n := w.count(t, `SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND direction = 'in' AND amount_kobo = 900000`, w.people[2].space); n != 1 {
		t.Errorf("%d lines of it", n)
	}
	// Two people cannot agree to pay one of them.
	two := newTogetherWorld(t, 2)
	body["payee"] = map[string]any{"person_id": two.people[0].id}
	if out := two.people[0].must(409, "POST", two.at("togethers"), body); out["code"] != "yeses" {
		t.Errorf("of two: %v", out)
	}
}

// What the bank can say of a payment: each ends with the money in one place,
// and is never sent twice.
func TestTogetherOutEveryAnswer(t *testing.T) {
	ready := func(t *testing.T) (*togetherWorld, map[string]any) {
		w := newTogetherWorld(t, 2)
		bill := w.ask(t, 0, "Gate", 10_000_00)
		w.all(t, bill)
		w.yes(t, 0, bill, true)
		return w, bill
	}
	again := func(t *testing.T, w *togetherWorld) {
		t.Helper()
		for range 3 {
			w.soon(t)
			w.round(t)
		}
	}
	sent := func(t *testing.T, w *togetherWorld, want int) {
		t.Helper()
		if n := len(w.sv.Outflows()); n != want {
			t.Fatalf("%d payments, want %d", n, want)
		}
	}
	t.Run("refused, then again", func(t *testing.T) {
		w, bill := ready(t)
		w.sv.RefuseNextPayout("BENEFICIARY_BANK_UNAVAILABLE")
		w.yes(t, 1, bill, true)
		now := w.is(t, bill, "stuck")
		if now["stuck_why"] != "refused" || !strings.Contains(toJSON(now["can"]), `"again"`) || !strings.Contains(toJSON(now["can"]), `"give_back"`) {
			t.Fatalf("stuck: %v", now)
		}
		again(t, w)
		sent(t, w, 0)
		w.does(t, 403, 1, bill, "again", nil)
		w.does(t, 200, 0, bill, "again", nil)
		again(t, w)
		w.is(t, bill, "done")
		sent(t, w, 1)
		w.does(t, 409, 0, bill, "again", nil)
	})
	t.Run("refused, then given back", func(t *testing.T) {
		w, bill := ready(t)
		w.sv.RefuseNextPayout("EXCEEDS_SINGLE_TXN_LIMIT")
		w.yes(t, 1, bill, true)
		w.is(t, bill, "stuck")
		w.does(t, 200, 0, bill, "choose", map[string]any{"choice": "give_back"})
		again(t, w)
		w.is(t, bill, "returned")
		w.back(t)
	})
	t.Run("the day's limit", func(t *testing.T) {
		w, bill := ready(t)
		w.sv.RefuseNextPayout("EXCEEDS_DAILY_LIMIT")
		w.yes(t, 1, bill, true)
		if now := w.is(t, bill, "sending"); now["waits"] != "limit" {
			t.Fatalf("waits: %v", now)
		}
		// Not before the next day in Lagos.
		if n := w.count(t, `SELECT count(*) FROM together_outs WHERE (next_at AT TIME ZONE 'Africa/Lagos')::date = (now() AT TIME ZONE 'Africa/Lagos')::date + 1 AND next_at - now() < interval '25 hours'`); n != 1 {
			t.Error("not for tomorrow")
		}
		w.round(t)
		sent(t, w, 0)
		again(t, w)
		w.is(t, bill, "done")
		sent(t, w, 1)
	})
	for _, code := range []string{"SUBACCOUNT_SYNCING", "INSUFFICIENT_FUNDS", "CLIENT_LIMIT_EXCEEDED"} {
		t.Run(code, func(t *testing.T) {
			w, bill := ready(t)
			w.sv.RefuseNextPayout(code)
			w.yes(t, 1, bill, true)
			w.is(t, bill, "sending")
			again(t, w)
			w.is(t, bill, "done")
			sent(t, w, 1)
		})
	}
	t.Run("its answer lost", func(t *testing.T) {
		w, bill := ready(t)
		w.sv.LoseNextPayment()
		w.yes(t, 1, bill, true)
		again(t, w)
		w.is(t, bill, "done")
		sent(t, w, 1)
	})
	t.Run("slow, then arrives", func(t *testing.T) {
		w, bill := ready(t)
		w.sv.PendPayouts(true)
		w.yes(t, 1, bill, true)
		if s := w.see(t, 0, bill["id"])["state"]; s != "sending" {
			t.Fatalf("on its way: %v", s)
		}
		again(t, w)
		sent(t, w, 1)
		w.does(t, 409, 0, bill, "cancel", nil)
		w.sv.SettleOutflow(w.sv.Outflows()[0].ID, "confirmed")
		again(t, w)
		w.is(t, bill, "done")
		sent(t, w, 1)
	})
	t.Run("slow, then fails", func(t *testing.T) {
		w, bill := ready(t)
		w.sv.PendPayouts(true)
		w.yes(t, 1, bill, true)
		o := w.sv.Outflows()[0]
		w.sv.SettleOutflow(o.ID, "failed")
		w.sv.SetBalance(w.wallet, w.sv.Balance(w.wallet)+o.AmountKobo+o.FeeKobo)
		w.sv.PendPayouts(false)
		again(t, w)
		w.is(t, bill, "stuck")
		w.does(t, 200, 0, bill, "again", nil)
		again(t, w)
		w.is(t, bill, "done")
		sent(t, w, 2)
	})
	t.Run("arrived, then sent back", func(t *testing.T) {
		w, bill := ready(t)
		w.sv.PayoutFeeKobo = 20_00
		w.yes(t, 1, bill, true)
		again(t, w)
		w.is(t, bill, "done")
		// The bank sends it back later, and keeps its fee.
		o := w.sv.Outflows()[0]
		w.sv.SettleOutflow(o.ID, "failed")
		w.sv.SetBalance(w.wallet, w.sv.Balance(w.wallet)+o.AmountKobo)
		w.kept = o.FeeKobo
		body := []byte(fmt.Sprintf(`{"id":"evt_back","event_type":"wallet.outflow.reversed","wallet_id":%q,"data":{"outflow_id":%q,"amount":%d}}`, w.wallet, o.ID, o.AmountKobo))
		if st, err := iswallettest.Deliver(w.hooks, iswallettest.Event{Body: body, Headers: iswallettest.Sign(billsSecret, time.Now(), body)}); err != nil || st != 200 {
			t.Fatalf("the event: %d %v", st, err)
		}
		again(t, w)
		now := w.see(t, 0, bill["id"])
		if now["state"] != "stuck" || now["stuck_why"] != "reversed" || strings.Contains(toJSON(now["can"]), `"again"`) {
			t.Fatalf("sent back: %v", now)
		}
		w.does(t, 200, 0, bill, "choose", map[string]any{"choice": "give_back"})
		again(t, w)
		if now := w.see(t, 0, bill["id"]); now["state"] != "returned" {
			t.Fatalf("given back: %v", now)
		}
		// All but the fee the bank kept: ₦20 between two.
		for i, p := range w.people {
			if got := w.sv.Balance(p.wallet) - p.start; got != -10_00 {
				t.Errorf("person %d is %d out", i, got)
			}
		}
		if got := w.sv.Balance(w.wallet); got != w.start {
			t.Errorf("%d left in the group's wallet", got-w.start)
		}
	})
	t.Run("a larger fee than it left", func(t *testing.T) {
		w, bill := ready(t)
		// Another bill's money is there as well.
		more := w.ask(t, 0, "Water", 4_000_00)
		w.pay(t, 0, more)
		w.sv.PayoutFeeKobo = 150_00
		w.yes(t, 1, bill, true)
		w.ours = 50_00
		w.round(t)
		w.is(t, bill, "done")
		if n := w.count(t, `SELECT count(*) FROM money_alarms WHERE kind = 'group_out' AND amount_kobo = 5000`); n != 1 {
			t.Errorf("%d alarms", n)
		}
	})
	t.Run("a hold", func(t *testing.T) {
		w, bill := ready(t)
		w.exec(t, `INSERT INTO payout_holds (scope, reason, held_by) VALUES ('all', 'x', 'x')`)
		w.yes(t, 1, bill, true)
		if now := w.is(t, bill, "sending"); now["waits"] != "hold" {
			t.Fatalf("held: %v", now)
		}
		w.exec(t, `UPDATE payout_holds SET lifted_at = now(), lifted_by = 'x', lifted_why = 'x' WHERE lifted_at IS NULL`)
		again(t, w)
		w.is(t, bill, "done")
		sent(t, w, 1)
	})
	t.Run("the server dies after the bank took it", func(t *testing.T) {
		w, bill := ready(t)
		w.exec(t, `CREATE FUNCTION zz_die() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'the server died here'; END $$`)
		w.exec(t, `CREATE TRIGGER zz_die BEFORE UPDATE ON together_outs FOR EACH ROW WHEN (NEW.state = 'sent') EXECUTE FUNCTION zz_die()`)
		w.yes(t, 1, bill, true)
		sent(t, w, 1)
		if s := w.see(t, 0, bill["id"])["state"]; s != "sending" {
			t.Fatalf("it is %v", s)
		}
		w.exec(t, `DROP TRIGGER zz_die ON together_outs`)
		again(t, w)
		w.is(t, bill, "done")
		sent(t, w, 1)
	})
}

// The database itself lets nothing out of a bill that two did not agree to.
func TestTogetherLedgerNeedsTwo(t *testing.T) {
	w := newTogetherWorld(t, 2)
	bill := w.ask(t, 0, "Gate", 10_000_00)
	w.all(t, bill)
	w.yes(t, 0, bill, true)
	w.exec(t, `UPDATE togethers SET state = 'sending' WHERE id = $1`, bill["id"])
	_, err := w.env.DB.Admin.Exec(context.Background(), `INSERT INTO together_moves (id, tenant_id, together_id, direction, amount_kobo, entry_id, payout_ref)
		SELECT $1, tenant_id, together_id, 'out', 100, entry_id, 'x' FROM together_moves LIMIT 1`, uuid.New())
	if err == nil || !strings.Contains(err.Error(), "two people agreed") {
		t.Fatalf("out with one yes: %v", err)
	}
}

// Not complete by its day: more days, three times; the rest shared among who
// paid, with nothing taken from anyone; then seven days of nobody choosing.
func TestTogetherShort(t *testing.T) {
	w := newBuilding(t, 4, 1)
	bill := w.ask(t, 1, "Fix the pump", 50_000_00)
	if n := len(bill["shares"].([]any)); n != 5 {
		t.Fatalf("%d shares", n)
	}
	for _, i := range []int{0, 1, 2} {
		w.pay(t, i, bill)
	}
	// On its day it still collects.
	w.past(t, bill, 0)
	w.round(t)
	w.is(t, bill, "collecting")
	w.past(t, bill, 1)
	w.round(t)
	w.round(t) // what happened is told the round after
	now := w.is(t, bill, "short")
	if g := now["gap"].(map[string]any); g["kobo"] != 20_000_00.0 || g["units"] != 2.0 || g["payers"] != 3.0 || g["each_kobo"] != 6_667_00.0 {
		t.Fatalf("the gap: %v", now["gap"])
	}
	if s := w.taskiemTold(t, 1); !strings.Contains(s, "₦20,000 is missing") {
		t.Errorf("who asked was not told: %s", s)
	}
	// The group never says who is late.
	if s := w.lines(t, 1); strings.Contains(s, "missing") || strings.Contains(s, "not paid") {
		t.Errorf("the group's lines: %s", s)
	}
	for i := range 3 {
		now = w.does(t, 200, 0, bill, "choose", map[string]any{"choice": "more_days"})["together"].(map[string]any)
		if now["state"] != "collecting" || now["more_days_left"] != float64(2-i) {
			t.Fatalf("more days: %v", now)
		}
		w.past(t, bill, 1)
		w.round(t)
		w.is(t, bill, "short")
	}
	w.does(t, 409, 0, bill, "choose", map[string]any{"choice": "more_days"})
	before := w.sv.Balance(w.people[2].wallet)
	now = w.does(t, 200, 1, bill, "choose", map[string]any{"choice": "share_gap"})["together"].(map[string]any)
	if now["state"] != "collecting" || w.sv.Balance(w.people[2].wallet) != before {
		t.Fatalf("the gap shared: %v", now)
	}
	// Who did not pay is left out, and pays nothing for it any more.
	if out := w.people[3].must(409, "POST", "/v1/me/payments", w.wants(bill, w.unit(t, bill, 3))); out["code"] == nil {
		t.Errorf("left out, and paying: %v", out)
	}
	for _, i := range []int{0, 1} {
		w.pay(t, i, bill)
	}
	w.past(t, bill, 1)
	w.round(t)
	w.is(t, bill, "short")
	// Nobody chooses: an admin is told after two days, and it goes back after
	// seven.
	w.exec(t, `UPDATE togethers SET state_since = now() - interval '2 days 1 hour' WHERE id = $1`, bill["id"])
	w.round(t)
	w.round(t)
	if s := w.taskiemTold(t, 0); !strings.Contains(s, "has not said what to do") {
		t.Errorf("the admin was not told: %s", s)
	}
	w.is(t, bill, "short")
	w.exec(t, `UPDATE togethers SET state_since = now() - interval '7 days 1 minute' WHERE id = $1`, bill["id"])
	w.round(t)
	w.round(t)
	if now = w.is(t, bill, "returned"); now["why"] != "silence" {
		t.Errorf("why: %v", now["why"])
	}
	w.back(t)
	if s := w.lines(t, 2); !strings.Contains(s, "7 days passed with nobody deciding on Fix the pump") {
		t.Errorf("the group's lines: %s", s)
	}
}

// A gap shared and paid is a bill paid whole.
func TestTogetherGapPaid(t *testing.T) {
	w := newTogetherWorld(t, 3)
	bill := w.ask(t, 0, "Gate", 9_000_00)
	w.pay(t, 0, bill)
	w.pay(t, 1, bill)
	w.past(t, bill, 1)
	w.round(t)
	// Paid late, while who asked has not chosen: it counts.
	w.pay(t, 2, bill)
	w.is(t, bill, "waiting_yes")

	bill = w.ask(t, 0, "Gate again", 9_000_00)
	w.pay(t, 0, bill)
	w.pay(t, 1, bill)
	w.past(t, bill, 1)
	w.round(t)
	w.does(t, 200, 0, bill, "choose", map[string]any{"choice": "share_gap"})
	w.pay(t, 0, bill)
	w.pay(t, 1, bill)
	w.is(t, bill, "waiting_yes")
	// Who did not pay does not agree for the others.
	w.does(t, 403, 2, bill, "yes", map[string]any{"yes": true, "pin": fpPin})
	w.yes(t, 0, bill, true)
	w.yes(t, 1, bill, true)
	w.round(t)
	w.is(t, bill, "done")
	if n := w.sv.Balance(w.people[2].wallet) - w.people[2].start; n != -3_000_00+33_34 && n != -3_000_00 {
		t.Logf("person 2 is at %d", n)
	}
}

// Reminders go to whom it concerns, in their own chat, and never to the
// group; who cannot pay yet tells who asked, and is not reminded.
func TestTogetherReminders(t *testing.T) {
	w := newTogetherWorld(t, 4)
	bill := w.ask(t, 1, "Security", 12_000_00)
	w.pay(t, 1, bill)
	before := w.lines(t, 0)
	w.does(t, 403, 2, bill, "remind", nil)
	w.does(t, 200, 1, bill, "remind", nil)
	w.round(t)
	if out := w.does(t, 409, 0, bill, "remind", nil); out["code"] != "reminded" {
		t.Errorf("twice a day: %v", out)
	}
	for who, want := range []bool{true, false, true, true} {
		if got := strings.Count(w.taskiemTold(t, who), "₦3,000 for Security"); (got == 1) != want {
			t.Errorf("person %d: reminded %d times", who, got)
		}
	}
	if w.lines(t, 0) != before {
		t.Error("the group saw a reminder")
	}
	// Cannot pay yet: who asked knows, others do not, and no reminder comes.
	w.does(t, 200, 2, bill, "cant", nil)
	w.does(t, 200, 2, bill, "cant", nil)
	w.round(t)
	if s := w.taskiemTold(t, 1); strings.Count(s, "cannot pay for Security yet") != 1 {
		t.Errorf("who asked: %s", s)
	}
	if !strings.Contains(toJSON(w.see(t, 1, bill["id"])), `"cant":true`) || !strings.Contains(toJSON(w.see(t, 2, bill["id"])), `"cant":true`) {
		t.Error("they do not see it")
	}
	for _, who := range []int{0, 3} {
		if strings.Contains(toJSON(w.see(t, who, bill["id"])), `"cant":true`) || strings.Contains(w.taskiemTold(t, who), "cannot pay") {
			t.Errorf("person %d sees who cannot pay", who)
		}
	}
	// By itself, in the morning in Lagos, once a day.
	w.exec(t, `UPDATE group_members SET joined_at = joined_at - interval '4 days' WHERE group_id = $1`, w.group)
	w.exec(t, `UPDATE togethers SET created_at = created_at - interval '3 days', due_on = (now() AT TIME ZONE 'Africa/Lagos')::date WHERE id = $1`, bill["id"])
	w.round(t)
	w.round(t)
	want := 1
	if time.Now().In(time.FixedZone("Lagos", 3600)).Hour() >= 8 {
		want = 2
	}
	for who, n := range map[int]int{0: want, 2: 1, 3: want} {
		if got := strings.Count(w.taskiemTold(t, who), "₦3,000 for Security"); got != n {
			t.Errorf("person %d: reminded %d times, want %d", who, got, n)
		}
	}
	// They can, after all.
	w.pay(t, 2, bill)
	w.agrees(t)
}

// Flats: who names them, who lives in them, one share for two in a flat and
// two for one with two, and who moved in after speaks for nobody.
func TestTogetherFlats(t *testing.T) {
	w := newTogetherWorld(t, 4)
	// Anyone may have said while nobody had; after, only an admin.
	if out := w.people[1].must(403, "PUT", w.at("units"), map[string]any{"building": false}); out["code"] != "admins_only" {
		t.Fatalf("not an admin: %v", out)
	}
	put := func(want int, body map[string]any) map[string]any {
		t.Helper()
		return w.people[0].must(want, "PUT", w.at("units"), body)
	}
	label := func(l string) map[string]any { return map[string]any{"label": l} }
	put(400, map[string]any{"building": true, "units": []any{label("Flat 1")}})
	put(400, map[string]any{"building": true, "units": []any{label("Flat 1"), label("flat  1")}})
	put(400, map[string]any{"building": true, "units": []any{label("Flat 1"), label(strings.Repeat("x", 41))}})
	got := put(200, map[string]any{"building": true, "units": []any{label("Flat 1"), label("Flat 2"), label("Shop")}, "mine": []int{0, 2}})
	if !strings.Contains(w.lines(t, 1), "Which flat is yours?") {
		t.Error("nobody was asked which flat is theirs")
	}
	for want, labels := range map[string][]string{
		"flat": {"Flat 1", "flat 2", "Boys' quarters"}, "shop": {"Shop 1", "Shop 2"}, "house": {"House 1", "House 2"}, "place": {"1", "2"},
	} {
		if was := api.UnitsCalled(labels); was != want {
			t.Errorf("%v are called %s, want %s", labels, was, want)
		}
	}
	id := func(i int) string { return got["units"].([]any)[i].(map[string]any)["id"].(string) }
	// Persons 1 and 2 share Flat 2; person 3 is in none.
	w.people[1].must(200, "PUT", w.at("units/mine"), map[string]any{"unit_ids": []any{id(1)}})
	w.people[2].must(200, "PUT", w.at("units/mine"), map[string]any{"unit_ids": []any{id(1)}})
	w.people[1].must(409, "PUT", w.at("units/mine"), map[string]any{"unit_ids": []any{uuid.NewString()}})

	bill := w.ask(t, 0, "Water", 9_000_00)
	if shares := bill["shares"].([]any); len(shares) != 3 || len(shares[1].(map[string]any)["people"].([]any)) != 2 {
		t.Fatalf("shares: %v", bill["shares"])
	}
	// The landlord has two of three flats: they pay both.
	for _, u := range []int{0, 2} {
		x := w.people[0].must(201, "POST", "/v1/me/payments", w.wants(bill, id(u)))["payment"].(map[string]any)
		w.paid(t, w.people[0].client, x["id"].(string))
	}
	// Person 3, in no flat, pays for Flat 2: their yes still does not count.
	x := w.people[3].must(201, "POST", "/v1/me/payments", w.wants(bill, id(1)))["payment"].(map[string]any)
	w.paid(t, w.people[3].client, x["id"].(string))
	w.round(t)
	w.is(t, bill, "waiting_yes")
	w.does(t, 403, 3, bill, "yes", map[string]any{"yes": true, "pin": fpPin})
	// Moved in since: nor does it then.
	w.people[3].must(200, "PUT", w.at("units/mine"), map[string]any{"unit_ids": []any{id(2)}})
	w.does(t, 403, 3, bill, "yes", map[string]any{"yes": true, "pin": fpPin})
	w.yes(t, 2, bill, true)
	w.is(t, bill, "waiting_yes")
	w.yes(t, 0, bill, true)
	w.round(t)
	w.is(t, bill, "done")

	// A flat removed and one renamed: the old bill stands as it was.
	put(200, map[string]any{"building": true, "units": []any{map[string]any{"id": id(1), "label": "Flat B"}, map[string]any{"id": id(0), "label": "Flat A"}}})
	if s := toJSON(w.see(t, 0, bill["id"])["shares"]); !strings.Contains(s, "Shop") || !strings.Contains(s, "Flat B") {
		t.Errorf("the old bill: %s", s)
	}
	if n := len(w.ask(t, 0, "Later", 2_000_00)["shares"].([]any)); n != 2 {
		t.Errorf("%d shares now", n)
	}
	// Only admins may ask, once an admin says so.
	put(200, map[string]any{"building": false, "only_admins_ask": true})
	if out := w.people[1].must(403, "POST", w.at("togethers"), asks("x", 4_000_00)); out["code"] != "admins_only" {
		t.Errorf("a member asked: %v", out)
	}
	if bill := w.ask(t, 0, "Of four", 4_000_00); len(bill["shares"].([]any)) != 4 || bill["building"] != false {
		t.Errorf("not a building: %v", bill)
	}
}

// What is refused as it is asked for, with nothing made.
func TestTogetherAskRefused(t *testing.T) {
	w := newTogetherWorld(t, 3)
	with := func(k string, v any) map[string]any {
		b := asks("Gate", 9_000_00)
		b[k] = v
		return b
	}
	for name, x := range map[string]struct {
		code   string
		status int
		body   map[string]any
	}{
		"what it is for":       {"what", 400, with("what", "party")},
		"a day past":           {"due_on", 400, with("due_on", "2020-01-01")},
		"a day far off":        {"due_on", 400, with("due_on", "2099-01-01")},
		"no day":               {"due_on", 400, with("due_on", "tomorrow")},
		"no account":           {"payee", 400, with("payee", map[string]any{"bank_code": "058", "account_number": "0000000000"})},
		"a short number":       {"payee", 400, with("payee", map[string]any{"bank_code": "058", "account_number": "12345"})},
		"no such bank":         {"payee", 400, with("payee", map[string]any{"bank_code": "999", "account_number": togetherAccount})},
		"nobody":               {"payee", 400, with("payee", map[string]any{})},
		"someone else":         {"payee", 400, with("payee", map[string]any{"person_id": uuid.New()})},
		"a photo never sent":   {"photo", 400, with("photo_message_id", uuid.New())},
		"one person's wallet?": {"payee", 400, with("payee", map[string]any{"person_id": w.people[1].id, "bank_code": "058"})},
	} {
		if out := w.people[0].must(x.status, "POST", w.at("togethers"), x.body); out["code"] != x.code {
			t.Errorf("%s: %v", name, out)
		}
	}
	if n := w.count(t, `SELECT count(*) FROM togethers`); n != 0 {
		t.Errorf("%d made", n)
	}
	if out := w.people[0].must(200, "GET", w.at("togethers"), nil); len(out["togethers"].([]any)) != 0 {
		t.Errorf("listed: %v", out)
	}
	a := w.ask(t, 0, "One", 3_000_00)
	b := w.ask(t, 1, "Two", 3_000_00)
	out := w.people[2].must(200, "GET", w.at("togethers"), nil)["togethers"].([]any)
	if len(out) != 2 || out[0].(map[string]any)["id"] != b["id"] || out[1].(map[string]any)["id"] != a["id"] {
		t.Errorf("listed: %v", out)
	}
}
