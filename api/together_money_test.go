package api_test

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/people"
	"github.com/israel-duff/taskiem/engine/peoplechats"
)

// Pay together (docs/spec/pay-together.md): a group's wallet, its ledger, and
// money in from its members' wallets and back to them; what it pays is in
// together_repair_test.go. After every step what the group's wallet holds is what its records
// say, and every naira is somebody's.

// togetherMember is one of them, with what they started with.
type togetherMember struct {
	*client
	id, space uuid.UUID
	wallet    string
	start     int64
}

type togetherWorld struct {
	*youPayWorld
	group  string
	space  uuid.UUID
	wallet string
	start  int64
	people []togetherMember
	// ours is what Taskiem owes the group's wallet, of a fee larger than a
	// bill left for it; kept what the bank kept of a payment it sent back.
	ours, kept int64
}

var togetherNames = []string{"Musa Landlord", "Ada Obi", "Tolu Ade", "Chidi Eze", "Zainab Bello", "Emeka Nwosu", "Funke Alabi", "Ibrahim Sani", "Bisi Cole"}

// togetherAccount is a bank account nobody of the group has.
const togetherAccount = "0123456789"

// newTogetherWorld is Unity House: n people with wallets and PINs in one
// group, the first its admin, and the group's wallet opened; not a building.
func newTogetherWorld(t *testing.T, n int) *togetherWorld {
	t.Helper()
	w := &togetherWorld{youPayWorld: newYouPayWorld(t)}
	w.srv.People = peoplechats.JoinPeople(&people.People{Pool: w.env.DB.App, Key: bytes.Repeat([]byte{7}, 32), Base: w.base})
	w.srv.TogetherMoney = true
	var ids []uuid.UUID
	for i := range n {
		c, id, space, wallet := w.person(t, fmt.Sprintf("+23480311170%02d", i+1))
		w.pin(t, id)
		w.exec(t, `UPDATE users SET created_at = now() - interval '30 days', name = $2 WHERE id = $1`, id, togetherNames[i])
		w.people = append(w.people, togetherMember{client: c, id: id, space: space, wallet: wallet, start: w.sv.Balance(wallet)})
		if i > 0 {
			adds(t, w.people[0].client, c)
			adds(t, c, w.people[0].client)
			ids = append(ids, id)
		}
	}
	var added map[uuid.UUID]string
	w.group, added = newGroup(t, w.people[0].client, "Unity House", ids...)
	if got := w.count(t, `SELECT count(*) FROM group_members WHERE group_id = $1 AND left_at IS NULL`, w.group); got != n {
		t.Fatalf("%d in the group: %v", got, added)
	}
	out := w.people[0].must(201, "POST", w.at("money"), map[string]any{"name": "Unity House", "email": "unity@you.test"})
	if out["open"] != true || out["name"] != "Unity House" || out["test"] != true {
		t.Fatalf("opened: %v", out)
	}
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT g.tenant_id, r.wallet_id FROM group_money_spaces g JOIN receive_money r ON r.tenant_id = g.tenant_id WHERE g.group_id = $1`, w.group).
		Scan(&w.space, &w.wallet); err != nil {
		t.Fatal(err)
	}
	w.start = w.sv.Balance(w.wallet)
	w.sv.Names[togetherAccount] = "KUNLE PUMPS LTD"
	w.people[0].must(200, "PUT", w.at("units"), map[string]any{"building": false})
	return w
}

func (w *togetherWorld) at(path string) string { return "/v1/me/groups/" + w.group + "/" + path }

// togetherFee is what a bill that pays a bank leaves for its fee.
const togetherFee = 100_00

// asks is a bill of total in all, paid to a plumber's bank.
func asks(title string, total int64) map[string]any {
	return map[string]any{"what": "repair", "title": title, "amount_kobo": total - togetherFee, "payee": map[string]any{"bank_code": "058", "account_number": togetherAccount}}
}

// ask asks for a bill, everyone the same.
func (w *togetherWorld) ask(t *testing.T, by int, title string, total int64) map[string]any {
	t.Helper()
	return w.askFor(t, by, asks(title, total))
}

func sharing(body map[string]any, shares []any) map[string]any {
	body["shares"] = shares
	return body
}

func (w *togetherWorld) askFor(t *testing.T, by int, body map[string]any) map[string]any {
	t.Helper()
	return w.people[by].must(201, "POST", w.at("togethers"), body)["together"].(map[string]any)
}

func (w *togetherWorld) see(t *testing.T, who int, id any) map[string]any {
	t.Helper()
	return w.people[who].must(200, "GET", w.at("togethers/"+id.(string)), nil)["together"].(map[string]any)
}

// unit is the i-th person's own unit on a bill.
func (w *togetherWorld) unit(t *testing.T, bill map[string]any, who int) string {
	t.Helper()
	for _, x := range w.see(t, who, bill["id"])["shares"].([]any) {
		if h := x.(map[string]any); h["mine"] == true {
			return h["unit_id"].(string)
		}
	}
	t.Fatalf("no share of %d: %v", who, bill)
	return ""
}

func (w *togetherWorld) wants(bill map[string]any, unit string) map[string]any {
	return map[string]any{"together": map[string]any{"group_id": w.group, "id": bill["id"], "unit_id": unit}}
}

// prepare prepares a payment of one's own share, and answers its id.
func (w *togetherWorld) prepare(t *testing.T, who int, bill map[string]any) string {
	t.Helper()
	return w.people[who].must(201, "POST", "/v1/me/payments", w.wants(bill, w.unit(t, bill, who)))["payment"].(map[string]any)["id"].(string)
}

func (w *togetherWorld) pay(t *testing.T, who int, bill map[string]any) map[string]any {
	t.Helper()
	x := w.paid(t, w.people[who].client, w.prepare(t, who, bill))
	w.round(t)
	return x
}

// round is the sweeps of every 15 seconds.
func (w *togetherWorld) round(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	w.srv.WaitBackground()
	if _, err := w.srv.WriteWalletTransfersIn(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := w.srv.SettleYouPays(ctx); err != nil {
		t.Fatal(err)
	}
	w.srv.WaitBackground()
	// A return that could not go says so; the test looks at where it stands.
	if _, err := w.srv.RunTogetherMoney(ctx); err != nil {
		t.Logf("a round: %v", err)
	}
	w.srv.WaitBackground()
	if _, err := w.srv.WriteWalletTransfersIn(ctx); err != nil {
		t.Fatal(err)
	}
	w.srv.WaitBackground()
}

// soon makes all that waits for its next try due now (replica: with no
// trigger run, a test's own included), a dead worker's hold included.
func (w *togetherWorld) soon(t *testing.T) {
	t.Helper()
	w.exec(t, `BEGIN; SET LOCAL session_replication_role = replica;
		UPDATE together_backs SET next_at = now() - interval '1 second' WHERE state IN ('due', 'waiting');
		UPDATE together_outs SET next_at = now() - interval '1 second' WHERE state IN ('due', 'waiting', 'pending');
		UPDATE you_pays SET next_at = now() - interval '1 second' WHERE next_at > now();
		UPDATE wallet_transfers_in SET next_at = now() - interval '1 second' WHERE done_at IS NULL;
		UPDATE tasks SET lease_until = now() - interval '1 second' WHERE lease_owner IS NOT NULL;
		UPDATE runs SET orch_lease_until = now() - interval '1 second' WHERE orch_lease_owner IS NOT NULL;
		COMMIT`)
}

func (w *togetherWorld) exec(t *testing.T, q string, args ...any) {
	t.Helper()
	if _, err := w.env.DB.Admin.Exec(context.Background(), q, args...); err != nil {
		t.Fatal(err)
	}
}

// agrees checks every record against the wallets: the group's ledger, its
// money log and its wallet say one thing, and nothing was made or lost.
func (w *togetherWorld) agrees(t *testing.T) {
	t.Helper()
	held := w.sv.Balance(w.wallet) - w.start
	ledger := int64(w.count(t, `SELECT COALESCE(sum(CASE WHEN direction IN ('in', 'undone') THEN amount_kobo ELSE -amount_kobo END), 0) FROM together_moves WHERE tenant_id = $1`, w.space))
	// Money going back is out of its bill from when it is owed.
	going := int64(w.count(t, `SELECT COALESCE(sum(amount_kobo), 0) FROM together_backs WHERE tenant_id = $1 AND state <> 'sent'`, w.space))
	if ledger+going != held+w.ours {
		t.Errorf("the ledger holds %d, with %d going back, the wallet %d, and Taskiem owes it %d", ledger, going, held, w.ours)
	}
	sent := int64(w.count(t, `SELECT COALESCE(sum(amount_kobo), 0) FROM together_backs WHERE tenant_id = $1 AND state = 'sent'`, w.space))
	if back := int64(w.count(t, `SELECT COALESCE(sum(amount_kobo), 0) FROM together_moves WHERE tenant_id = $1 AND direction = 'back'`, w.space)); sent+going != back {
		t.Errorf("%d went back and %d is going, and the ledger says %d", sent, going, back)
	}
	log := int64(w.count(t, `SELECT COALESCE(sum(CASE direction WHEN 'in' THEN amount_kobo ELSE -amount_kobo - COALESCE(fee_kobo, 0) END), 0) FROM money_entries WHERE tenant_id = $1 AND status NOT IN ('failed', 'reversed')`, w.space))
	if log != held+w.kept {
		t.Errorf("the money log holds %d, the wallet %d", log, held)
	}
	paid := int64(w.count(t, `SELECT COALESCE(sum(h.amount_kobo), 0) FROM together_shares h JOIN togethers t ON t.id = h.together_id WHERE h.tenant_id = $1 AND h.state = 'paid' AND t.state <> 'done'`, w.space))
	if paid != ledger {
		t.Errorf("shares paid come to %d, the ledger to %d", paid, ledger)
	}
	var total, out int64
	for _, p := range w.people {
		total += w.sv.Balance(p.wallet) - p.start
	}
	for _, o := range w.sv.Outflows() {
		if o.WalletID == w.wallet && o.Status != "failed" {
			out += o.AmountKobo + o.FeeKobo
		}
	}
	if total+held+out+w.kept != 0 {
		t.Errorf("%d kobo appeared or was lost", total+held+out+w.kept)
	}
}

// back says whether everyone has all they started with.
func (w *togetherWorld) back(t *testing.T) {
	t.Helper()
	for i, p := range w.people {
		if got := w.sv.Balance(p.wallet); got != p.start {
			t.Errorf("person %d has %d, and started with %d", i, got, p.start)
		}
	}
	if got := w.sv.Balance(w.wallet); got != w.start {
		t.Errorf("the group's wallet has %d, and started with %d", got, w.start)
	}
}

// Opening, asking, three paying in from their own wallets, and all of it
// given back: each step seen by all, and every record agreeing.
func TestTogetherInAndBack(t *testing.T) {
	w := newTogetherWorld(t, 3)
	// Opened again, it is the same wallet.
	if out := w.people[1].must(200, "POST", w.at("money"), map[string]any{"name": "Other", "email": "x@you.test"}); out["name"] != "Unity House" {
		t.Fatalf("opened again: %v", out)
	}
	bill := w.ask(t, 0, "Fix the pumping machine", 45_000_00)
	if bill["state"] != "collecting" || len(bill["shares"].([]any)) != 3 || bill["asked_by"] == "" {
		t.Fatalf("asked: %v", bill)
	}
	w.agrees(t)
	for i := range w.people {
		x := w.pay(t, i, bill)
		if x["status"] != "paid" || x["fee_kobo"] != nil && x["fee_kobo"] != 0.0 {
			t.Fatalf("paid by %d: %v", i, x)
		}
		if pays := x["pays"].(map[string]any); pays["kind"] != "together" || pays["settled"] != true || pays["business_id"] != nil {
			t.Fatalf("pays: %v", pays)
		}
		if s := toJSON(x); strings.Contains(s, w.wallet) || !strings.Contains(s, `"account":"wallet"`) {
			t.Fatalf("the payment says: %s", s)
		}
		w.agrees(t)
	}
	now := w.see(t, 1, bill["id"])
	if now["state"] != "waiting_yes" || now["paid_kobo"] != 45_000_00.0 {
		t.Fatalf("all paid: %v", now)
	}
	// Only who asked, or an admin, cancels.
	if out := w.people[1].must(403, "POST", w.at("togethers/"+bill["id"].(string)+"/cancel"), nil); !strings.Contains(toJSON(out), "not_yours") {
		t.Fatalf("%v", out)
	}
	w.people[0].must(200, "POST", w.at("togethers/"+bill["id"].(string)+"/cancel"), nil)
	w.round(t)
	w.agrees(t)
	w.back(t)
	now = w.see(t, 2, bill["id"])
	if now["state"] != "returned" || now["why"] != "cancelled" || now["paid_kobo"] != 0.0 || toJSON(now["back"]) == "[]" {
		t.Fatalf("given back: %v", now)
	}
	// Cancelled again, and swept again, nothing more goes.
	w.people[0].must(200, "POST", w.at("togethers/"+bill["id"].(string)+"/cancel"), nil)
	w.round(t)
	w.round(t)
	w.back(t)
	if n := w.count(t, `SELECT count(*) FROM money_alarms WHERE kind IN ('group_back', 'no_owner')`); n != 0 {
		t.Errorf("%d alarms", n)
	}
}

// The last two pay at once; and two pay one person's share at once: each
// share is counted once, and the money that came second goes back.
func TestTogetherAtOnce(t *testing.T) {
	w := newTogetherWorld(t, 3)
	bill := w.ask(t, 0, "Water", 9_000_00)
	both := func(a, b string, ca, cb *client) []int {
		t.Helper()
		var wg sync.WaitGroup
		codes := make([]int, 2)
		for i, x := range []struct {
			c  *client
			id string
		}{{ca, a}, {cb, b}} {
			wg.Go(func() {
				codes[i], _ = x.c.do("POST", "/v1/me/payments/"+x.id+"/confirm", map[string]any{"pin": fpPin})
			})
		}
		wg.Wait()
		w.env.Drain(t)
		w.round(t)
		w.agrees(t)
		slices.Sort(codes)
		return codes
	}
	// Person 1 and person 2 both pay person 1's share: one is taken, and the
	// other refused with nothing moved.
	unit := w.unit(t, bill, 1)
	other := func() string {
		return w.people[2].must(201, "POST", "/v1/me/payments", w.wants(bill, unit))["payment"].(map[string]any)["id"].(string)
	}
	a, b := w.prepare(t, 1, bill), other()
	if got := both(a, b, w.people[1].client, w.people[2].client); fmt.Sprint(got) != "[202 409]" {
		t.Fatalf("confirmed: %v", got)
	}
	now := w.see(t, 0, bill["id"])
	if now["state"] != "collecting" || now["paid_kobo"] != 3_000_00.0 {
		t.Fatalf("one share: %v", now)
	}
	// The last two at once.
	if got := both(w.prepare(t, 0, bill), w.prepare(t, 2, bill), w.people[0].client, w.people[2].client); fmt.Sprint(got) != "[202 202]" {
		t.Fatalf("confirmed: %v", got)
	}
	if now = w.see(t, 0, bill["id"]); now["state"] != "waiting_yes" || now["paid_kobo"] != 9_000_00.0 {
		t.Fatalf("complete: %v", now)
	}

	// If two ever did land on one share, the second goes back. The first is
	// hidden from the check that refuses it, to get there.
	bill = w.ask(t, 0, "Water again", 9_000_00)
	unit = w.unit(t, bill, 1)
	a, b = w.prepare(t, 1, bill), other()
	w.people[1].must(202, "POST", "/v1/me/payments/"+a+"/confirm", map[string]any{"pin": fpPin})
	w.exec(t, `UPDATE you_pays SET target = 'hidden' WHERE payment_id = $1`, a)
	w.people[2].must(202, "POST", "/v1/me/payments/"+b+"/confirm", map[string]any{"pin": fpPin})
	w.env.Drain(t)
	w.round(t)
	w.round(t)
	w.agrees(t)
	if n := w.count(t, `SELECT count(*) FROM together_backs WHERE reason = 'twice' AND state = 'sent'`); n != 1 {
		t.Fatalf("%d went back for being paid twice", n)
	}
	if now = w.see(t, 0, bill["id"]); now["state"] != "collecting" || now["paid_kobo"] != 3_000_00.0 {
		t.Fatalf("one share: %v", now)
	}
}

// A payment confirmed before the bill was cancelled, arriving after: it goes
// back. One not yet confirmed is refused, and nothing leaves the wallet.
func TestTogetherLate(t *testing.T) {
	w := newTogetherWorld(t, 3)
	bill := w.ask(t, 0, "Diesel", 30_000_00)
	w.pay(t, 1, bill)
	going, not := w.prepare(t, 2, bill), w.prepare(t, 0, bill)
	w.people[2].must(202, "POST", "/v1/me/payments/"+going+"/confirm", map[string]any{"pin": fpPin})
	w.people[0].must(200, "POST", w.at("togethers/"+bill["id"].(string)+"/cancel"), nil)
	if out := w.people[0].must(409, "POST", "/v1/me/payments/"+not+"/confirm", map[string]any{"pin": fpPin}); !strings.Contains(toJSON(out), "closed") {
		t.Fatalf("after the end: %v", out)
	}
	w.env.Drain(t)
	w.round(t)
	w.round(t)
	w.agrees(t)
	w.back(t)
	if now := w.see(t, 2, bill["id"]); now["state"] != "returned" || !strings.Contains(toJSON(now["back"]), `"late"`) {
		t.Fatalf("late: %v", now)
	}
}

// Answers that never come, on the way in and on the way back: once each, and
// nobody is short at the end.
func TestTogetherLostAnswers(t *testing.T) {
	w := newTogetherWorld(t, 2)
	bill := w.ask(t, 0, "Light", 20_000_00)
	id := w.prepare(t, 0, bill)
	w.sv.LoseNextPayment()
	w.people[0].must(202, "POST", "/v1/me/payments/"+id+"/confirm", map[string]any{"pin": fpPin})
	w.env.Drain(t)
	w.round(t)
	w.pay(t, 1, bill)
	if n := len(w.sv.Transfers()); n != 2 {
		t.Fatalf("%d transfers in", n)
	}
	// Not known to have come: not counted, and not asked of them twice.
	if now := w.see(t, 0, bill["id"]); now["state"] != "collecting" || now["paid_kobo"] != 10_000_00.0 {
		t.Fatalf("before it is known: %v", now)
	}
	if out := w.people[1].must(409, "POST", "/v1/me/payments", w.wants(bill, w.unit(t, bill, 0))); out["code"] != "being_paid" {
		t.Fatalf("its share meanwhile: %v", out)
	}
	// The bank's records say it went: it counts.
	var run uuid.UUID
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT run_id FROM payments WHERE id = $1`, id).Scan(&run); err != nil {
		t.Fatal(err)
	}
	if c, err := w.srv.SettleStuckPayment(context.Background(), run, "Ticket 20", "cli:ada", ""); err != nil || c.Verdict != api.StuckPaid {
		t.Fatalf("settled: %+v %v", c, err)
	}
	w.env.Drain(t)
	w.round(t)
	w.agrees(t)
	if now := w.see(t, 0, bill["id"]); now["state"] != "waiting_yes" {
		t.Fatalf("once it is known: %v", now)
	}

	w.sv.LoseNextPayment()
	w.people[0].must(200, "POST", w.at("togethers/"+bill["id"].(string)+"/cancel"), nil)
	for range 3 {
		w.srv.WaitBackground()
		w.soon(t)
		w.round(t)
	}
	if n := len(w.sv.Transfers()); n != 4 {
		t.Fatalf("%d transfers, want two in and two back", n)
	}
	w.agrees(t)
	w.back(t)
}

// What cannot go back now waits, and goes: a limit, a hold on the group, the
// payer's wallet on hold, and the switch turned off. A payer's wallet that
// is gone is told to a person, and the money stays where it is.
func TestTogetherBackWaits(t *testing.T) {
	w := newTogetherWorld(t, 2)
	waiting := func(why string) {
		t.Helper()
		if n := w.count(t, `SELECT count(*) FROM together_backs WHERE state = 'waiting' AND why LIKE '%' || $1 || '%'`, why); n != 1 {
			t.Fatalf("not waiting for %q", why)
		}
		w.agrees(t)
	}
	for _, x := range []struct{ name, why, hold, lift string }{
		{"a limit", "limit", "", ""},
		{"the group on hold", "group's wallet is on hold", `UPDATE tenants SET status = 'suspended' WHERE id = $1`, `UPDATE tenants SET status = 'active' WHERE id = $1`},
		{"the payer on hold", "payer's wallet is on hold", `UPDATE tenants SET status = 'suspended' WHERE id = $2`, `UPDATE tenants SET status = 'active' WHERE id = $2`},
	} {
		bill := w.ask(t, 0, "Waste", 2_000_00)
		w.pay(t, 1, bill)
		which := func(q string) []any {
			if strings.Contains(q, "$2") {
				return []any{w.people[1].space}
			}
			return []any{w.space}
		}
		if x.hold != "" {
			w.exec(t, strings.ReplaceAll(x.hold, "$2", "$1"), which(x.hold)...)
		} else {
			w.sv.RefuseNextPayout("EXCEEDS_DAILY_LIMIT")
		}
		w.srv.TogetherMoney = false
		w.people[0].must(200, "POST", w.at("togethers/"+bill["id"].(string)+"/cancel"), nil)
		w.srv.WaitBackground()
		waiting(x.why)
		if s := toJSON(w.see(t, 0, bill["id"])); strings.Contains(s, x.why) {
			t.Errorf("others see why: %s", s)
		}
		if x.lift != "" {
			w.exec(t, strings.ReplaceAll(x.lift, "$2", "$1"), which(x.lift)...)
		}
		w.soon(t)
		w.round(t)
		w.srv.TogetherMoney = true
		w.agrees(t)
		w.back(t)
		if now := w.see(t, 0, bill["id"]); now["state"] != "returned" {
			t.Fatalf("%s: %v", x.name, now)
		}
	}

	bill := w.ask(t, 0, "Gate", 2_000_00)
	w.pay(t, 1, bill)
	w.exec(t, `UPDATE tenants SET status = 'deleted' WHERE id = $1`, w.people[1].space)
	w.people[0].must(200, "POST", w.at("togethers/"+bill["id"].(string)+"/cancel"), nil)
	w.round(t)
	w.soon(t)
	w.round(t)
	w.agrees(t)
	if n := w.count(t, `SELECT count(*) FROM money_alarms WHERE kind = 'group_back' AND tenant_id = $1 AND amount_kobo = 100000`, w.space); n != 1 {
		t.Fatalf("%d alarms", n)
	}
	if n := w.count(t, `SELECT count(*) FROM together_backs WHERE state = 'stuck'`); n != 1 || w.sv.Balance(w.wallet)-w.start != 1_000_00 {
		t.Fatalf("stuck: %d", n)
	}
}

// Killed after the bank took a return and before it was written down: asked
// again, it is found, and sent once.
func TestTogetherBackKilled(t *testing.T) {
	w := newTogetherWorld(t, 2)
	bill := w.ask(t, 0, "Security", 10_000_00)
	w.pay(t, 1, bill)
	// The write after the answer fails, as when the server dies there.
	w.exec(t, `CREATE FUNCTION zz_die() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'the server died here'; END $$`)
	w.exec(t, `CREATE TRIGGER zz_die BEFORE UPDATE ON together_backs FOR EACH ROW WHEN (NEW.state = 'sent') EXECUTE FUNCTION zz_die()`)
	w.people[0].must(200, "POST", w.at("togethers/"+bill["id"].(string)+"/cancel"), nil)
	w.srv.WaitBackground()
	if got := w.sv.Balance(w.wallet); got != w.start {
		t.Fatalf("it did not go: %d", got)
	}
	if n := w.count(t, `SELECT count(*) FROM together_backs WHERE state = 'sent'`); n != 0 {
		t.Fatal("written down")
	}
	w.exec(t, `DROP TRIGGER zz_die ON together_backs`)
	w.soon(t)
	w.round(t)
	w.agrees(t)
	w.back(t)
}

// A group deleted, and one closed by moderators, give everything back.
func TestTogetherGroupGone(t *testing.T) {
	for _, why := range []string{"group_closed", "group_gone"} {
		t.Run(why, func(t *testing.T) {
			w := newTogetherWorld(t, 2)
			bill := w.ask(t, 0, "Paint", 8_000_00)
			w.pay(t, 1, bill)
			// Another on its way while the group goes.
			w.people[0].must(202, "POST", "/v1/me/payments/"+w.prepare(t, 0, bill)+"/confirm", map[string]any{"pin": fpPin})
			if why == "group_gone" {
				// The last one out closes it.
				w.people[1].must(200, "POST", w.at("leave"), nil)
				w.people[0].must(200, "POST", w.at("leave"), nil)
				if n := w.count(t, `SELECT count(*) FROM people_groups WHERE id = $1`, w.group); n != 0 {
					t.Fatal("the group stands")
				}
			} else {
				w.exec(t, `INSERT INTO group_standing (group_id, closed_at) VALUES ($1, now()) ON CONFLICT (group_id) DO UPDATE SET closed_at = now()`, w.group)
			}
			w.round(t)
			w.env.Drain(t)
			w.round(t)
			w.round(t)
			w.agrees(t)
			w.back(t)
			if n := w.count(t, `SELECT count(*) FROM togethers WHERE id = $1 AND state = 'returned' AND why = $2`, bill["id"], why); n != 1 {
				t.Fatalf("not ended")
			}
		})
	}
}

// Who reaches what: a stranger, and someone who left with and without money
// in it; what can be asked for; and off, nothing new.
func TestTogetherWho(t *testing.T) {
	w := newTogetherWorld(t, 3)
	other, otherID, _, _ := w.person(t, "+2348031117099")
	w.pin(t, otherID)
	bill := w.ask(t, 1, "Roof", 10_000_00)
	id := bill["id"].(string)
	// ₦10,000 between three: the kobo never split, the whole always kept.
	var got []float64
	for _, x := range bill["shares"].([]any) {
		got = append(got, x.(map[string]any)["amount_kobo"].(float64))
	}
	if fmt.Sprint(got) != "[333400 333300 333300]" {
		t.Errorf("shares: %v", got)
	}
	for _, r := range []struct {
		m, p string
		b    any
	}{{"GET", w.at("money"), nil}, {"POST", w.at("money"), map[string]any{"name": "Mine now", "email": "a@you.test"}},
		{"POST", w.at("togethers"), asks("x", 1000_00)}, {"GET", w.at("togethers/" + id), nil}, {"POST", w.at("togethers/" + id + "/cancel"), nil},
		{"POST", "/v1/me/payments", w.wants(bill, w.unit(t, bill, 0))}} {
		if code, out := other.do(r.m, r.p, r.b); code != 404 {
			t.Errorf("a stranger's %s %s: %d %s", r.m, r.p, code, out)
		}
	}
	w.pay(t, 2, bill)
	// Person 2 paid and leaves; person 0 sees all, person 2 their own part.
	w.people[2].must(200, "POST", w.at("leave"), nil)
	mine := w.people[2].must(200, "GET", w.at("togethers/"+id), nil)["together"].(map[string]any)
	if n := len(mine["shares"].([]any)); n != 1 || toJSON(mine["can"]) != "[]" {
		t.Errorf("after leaving: %v", mine)
	}
	next := w.ask(t, 0, "Later", 2_000_00)
	if code, _ := w.people[2].do("GET", w.at("togethers/"+next["id"].(string)), nil); code != 404 {
		t.Errorf("a later bill, after leaving: %d", code)
	}
	if code, _ := w.people[2].do("POST", w.at("togethers/"+id+"/cancel"), nil); code == 200 {
		t.Error("cancelled after leaving")
	}
	// Someone who joins now sees what is asked from now on.
	adds(t, w.people[0].client, other)
	adds(t, other, w.people[0].client)
	w.people[0].must(200, "POST", w.at("members"), map[string]any{"person_ids": []uuid.UUID{otherID}})
	if code, out := other.do("GET", w.at("togethers/"+id), nil); code != 404 {
		t.Errorf("a bill asked before they joined: %d %s", code, out)
	}
	if out := other.must(200, "GET", w.at("togethers"), nil); len(out["togethers"].([]any)) != 0 {
		t.Errorf("listed to who just joined: %v", out)
	}
	now := w.ask(t, 0, "Now", 4_000_00)
	if out := other.must(200, "GET", w.at("togethers"), nil)["togethers"].([]any); len(out) != 1 || out[0].(map[string]any)["id"] != now["id"] {
		t.Errorf("listed after: %v", out)
	}
	w.people[1].must(200, "POST", w.at("togethers/"+id+"/cancel"), nil) // who asked
	w.round(t)
	w.agrees(t)
	w.back(t)

	refused := func(code string, status int, body map[string]any) {
		t.Helper()
		if out := w.people[0].must(status, "POST", w.at("togethers"), body); !strings.Contains(toJSON(out), `"`+code+`"`) {
			t.Errorf("%v: %v", body, out)
		}
	}
	a, b := w.people[0].id, w.people[1].id
	refused("title", 400, asks(" ", 1000_00))
	refused("amount", 400, asks("x", 1000_50))
	refused("shares", 400, sharing(asks("x", 1000_00), []any{map[string]any{"person_id": a, "amount_kobo": 500_00}, map[string]any{"person_id": b, "amount_kobo": 400_00}}))
	refused("shares", 400, sharing(asks("x", 1000_00), []any{map[string]any{"person_id": a, "amount_kobo": 500_00}, map[string]any{"person_id": uuid.New(), "amount_kobo": 500_00}}))

	w.exec(t, `UPDATE receive_money SET tier = 'TIER_1' WHERE tenant_id = $1`, w.space)
	refused("too_big", 409, asks("x", 50_001_00))

	// A payment of a share shows nobody the group's wallet, and the group's
	// money space is nobody's business to enter.
	if n := w.count(t, `SELECT count(*) FROM memberships WHERE tenant_id = $1`, w.space); n != 0 {
		t.Errorf("%d members of the money space", n)
	}
	w.srv.TogetherMoney = false
	refused("not_available", 409, asks("x", 1000_00))
	if out := w.people[0].must(409, "POST", "/v1/me/payments", w.wants(next, w.unit(t, next, 0))); !strings.Contains(toJSON(out), "not_available") {
		t.Errorf("paid with it off: %v", out)
	}
	if out := w.people[0].must(200, "GET", w.at("money"), nil); out["available"] != false {
		t.Errorf("off: %v", out)
	}
}

// The same key again is the same bill; another bill under it is refused.
func TestTogetherAskedOnce(t *testing.T) {
	w := newTogetherWorld(t, 2)
	body := asks("Water", 5_000_00)
	key := uuid.NewString()
	first := w.people[0].must(201, "POST", w.at("togethers"), body, "Idempotency-Key", key)
	again := w.people[0].must(200, "POST", w.at("togethers"), body, "Idempotency-Key", key)
	if first["together"].(map[string]any)["id"] != again["together"].(map[string]any)["id"] {
		t.Error("two bills")
	}
	body["amount_kobo"] = 6_000_00
	w.people[0].must(409, "POST", w.at("togethers"), body, "Idempotency-Key", key)
}

// Refused by the bank, nothing left the wallet and the share is asked still;
// Try again pays the same share. Over what iswallet lets the wallet send
// today, it is refused before anything is asked of iswallet.
func TestTogetherRefusedThenAgain(t *testing.T) {
	w := newTogetherWorld(t, 2)
	bill := w.ask(t, 0, "Water", 60_000_00)
	w.sv.RefuseNextPayout("EXCEEDS_DAILY_LIMIT")
	id := w.prepare(t, 1, bill)
	if x := w.paid(t, w.people[1].client, id); x["status"] != "failed" {
		t.Fatalf("refused: %v", x)
	}
	w.round(t)
	w.agrees(t)
	w.back(t)
	again := w.people[1].must(201, "POST", "/v1/me/payments/"+id+"/again", nil)["payment"].(map[string]any)
	if again["amount_kobo"] != 30_000_00.0 {
		t.Fatalf("again: %v", again)
	}
	w.paid(t, w.people[1].client, again["id"].(string))
	w.round(t)
	w.agrees(t)
	if now := w.see(t, 1, bill["id"]); now["paid_kobo"] != 30_000_00.0 {
		t.Fatalf("after again: %v", now)
	}

	w.exec(t, `UPDATE receive_money SET tier = 'TIER_1' WHERE tenant_id = $1`, w.people[1].space)
	more := w.ask(t, 0, "Light", 60_000_00)
	// What goes wallet to wallet does not add to the day; what left by bank
	// does, and a share is held to it.
	w.exec(t, `UPDATE payments SET route = 'bank', last4 = '1111', to_wallet = NULL WHERE id = $1`, again["id"])
	if code, out := w.people[1].do("POST", "/v1/me/payments", w.wants(more, w.unit(t, more, 1))); code != 409 || !strings.Contains(toJSON(out), "limit") {
		t.Fatalf("over the day: %d %v", code, out)
	}
}

// The server dies at each step in turn, between what the bank did and what
// Taskiem writes: whatever was written stands, the rest is done once by the
// sweeps, and nobody is a kobo short.
func TestTogetherKilledAtEveryStep(t *testing.T) {
	for _, x := range []struct{ step, table, when string }{
		{"the group's line written", "money_entries", "AFTER INSERT"},
		{"the share counted", "together_moves", "AFTER INSERT"},
		{"the share paid", "together_shares", "BEFORE UPDATE"},
		{"the payment settled", "you_pays", "BEFORE UPDATE"},
		{"the return asked for", "together_backs", "BEFORE UPDATE"},
		{"the payer's line of a return", "wallet_transfers_in", "AFTER INSERT"},
		{"the bill over", "togethers", "BEFORE UPDATE"},
	} {
		t.Run(x.step, func(t *testing.T) {
			w := newTogetherWorld(t, 2)
			ctx := context.Background()
			// Each dies the first two times it is reached. Counted by a
			// sequence, which a rolled back transaction does not undo.
			w.exec(t, `CREATE SEQUENCE zz_deaths; GRANT USAGE ON SEQUENCE zz_deaths TO PUBLIC`)
			w.exec(t, `CREATE FUNCTION zz_die() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
				IF nextval('zz_deaths') <= 2 THEN RAISE EXCEPTION 'the server died here'; END IF; RETURN NEW; END $$`)
			die := func() {
				w.exec(t, `CREATE TRIGGER zz_die `+x.when+` ON `+x.table+` FOR EACH ROW EXECUTE FUNCTION zz_die()`)
			}
			rounds := func() {
				for range 5 {
					w.srv.WaitBackground()
					w.soon(t)
					worker, clock := w.env.Worker("dies"), w.env.Scheduler()
					for range 60 {
						a, err := worker.RunOnce(ctx)
						st, err2 := clock.Tick(ctx)
						if err != nil || err2 != nil {
							w.soon(t)
						} else if a+st.TimersFired+st.RunsSwept+st.LeasesRecovered+st.RunsAdmitted == 0 {
							break
						}
					}
					w.soon(t)
					_, _ = w.srv.WriteWalletTransfersIn(ctx)
					_, _ = w.srv.SettleYouPays(ctx)
					_, _ = w.srv.RunTogetherMoney(ctx)
				}
				w.srv.WaitBackground()
				w.round(t)
			}
			bill := w.ask(t, 0, "Diesel", 12_000_00)
			ids := []string{w.prepare(t, 0, bill), w.prepare(t, 1, bill)}
			die()
			for i, id := range ids {
				// The answer may be an error, as when the server dies: what
				// counts is where the money is after.
				for range 3 {
					if code, _ := w.people[i].do("POST", "/v1/me/payments/"+id+"/confirm", map[string]any{"pin": fpPin}); code == 202 {
						break
					}
				}
			}
			rounds()
			w.agrees(t)
			if now := w.see(t, 0, bill["id"]); now["state"] != "waiting_yes" {
				t.Fatalf("paid in: %v", now)
			}
			// Again, on the way back.
			died := w.count(t, `SELECT nextval('zz_deaths')`) >= 3
			w.exec(t, `ALTER SEQUENCE zz_deaths RESTART`)
			for range 3 {
				if code, _ := w.people[0].do("POST", w.at("togethers/"+bill["id"].(string)+"/cancel"), nil); code == 200 {
					break
				}
			}
			rounds()
			if died = w.count(t, `SELECT nextval('zz_deaths')`) >= 3 || died; !died {
				t.Fatal("it never died there")
			}
			w.agrees(t)
			w.back(t)
			if now := w.see(t, 0, bill["id"]); now["state"] != "returned" {
				t.Fatalf("given back: %v", now)
			}
			if n := len(w.sv.Transfers()); n != 4 {
				t.Errorf("%d transfers, want two in and two back", n)
			}
		})
	}
}

// A hold on all payments (decision 0085) stops a return that was not asked
// for, and the sweep sends it once the hold is lifted.
func TestTogetherBackUnderAHold(t *testing.T) {
	w := newTogetherWorld(t, 2)
	bill := w.ask(t, 0, "Gate", 4_000_00)
	w.pay(t, 1, bill)
	w.exec(t, `INSERT INTO payout_holds (scope, reason, held_by) VALUES ('all', 'x', 'x')`)
	w.people[0].must(200, "POST", w.at("togethers/"+bill["id"].(string)+"/cancel"), nil)
	w.round(t)
	w.agrees(t)
	if n := w.count(t, `SELECT count(*) FROM together_backs WHERE state = 'waiting' AND why = 'payments are on hold'`); n != 1 {
		t.Fatal("not waiting under the hold")
	}
	// Asked for before the hold, and not known to the bank: kept under the
	// same key, since it may only now be on its way there.
	w.exec(t, `UPDATE together_backs SET asked_at = now() - interval '5 minutes'`)
	w.soon(t)
	w.round(t)
	if n := w.count(t, `SELECT count(*) FROM together_backs WHERE state = 'waiting' AND attempt = 1 AND asked_at IS NOT NULL`); n != 1 {
		t.Fatal("a new key for one that may be on its way")
	}
	w.exec(t, `UPDATE payout_holds SET lifted_at = now(), lifted_by = 'x', lifted_why = 'x' WHERE lifted_at IS NULL`)
	w.soon(t)
	w.round(t)
	w.agrees(t)
	w.back(t)
}
