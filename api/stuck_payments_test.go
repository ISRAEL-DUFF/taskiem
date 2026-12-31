package api_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/connectors/iswallet/iswallettest"
)

// stuckWorld is a person with a wallet, a PIN and a bank account of their
// own, on the fake iswallet.
type stuckWorld struct {
	*youPayWorld
	tolu   *client
	toluID uuid.UUID
	space  uuid.UUID
	pushed func() []string
}

func newStuckWorld(t *testing.T) *stuckWorld {
	t.Helper()
	w := newYouPayWorld(t)
	tolu, id, space, _ := w.person(t, "+2348031119401")
	w.pin(t, id)
	w.sv.Names["0123456789"] = "TOLU ADE"
	tolu.must(200, "PUT", "/v1/me/payout-account", map[string]any{"bank": "", "bank_code": "058", "account_number": "0123456789", "account_name": ""})
	return &stuckWorld{youPayWorld: w, tolu: tolu, toluID: id, space: space, pushed: (&youWorld{world: w.world}).youPushes(t, tolu, "/tolu")}
}

func (w *stuckWorld) withdraw(t *testing.T, kobo int64) uuid.UUID {
	t.Helper()
	run := uuid.MustParse(w.tolu.must(201, "POST", "/v1/me/wallet/withdraw", map[string]any{"amount_kobo": kobo, "pin": fpPin})["run_id"].(string))
	w.env.Drain(t)
	return run
}

func (w *stuckWorld) state(t *testing.T, run uuid.UUID) string {
	t.Helper()
	return w.tolu.must(200, "GET", "/v1/me/wallet/withdrawals/"+run.String(), nil)["state"].(string)
}

// aged moves when a run's payment was sent into the past.
func (w *stuckWorld) aged(t *testing.T, run uuid.UUID) {
	t.Helper()
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE run_events SET recorded_at = recorded_at - interval '1 hour' WHERE run_id = $1 AND type = 'EffectIntent'`, run); err != nil {
		t.Fatal(err)
	}
}

func (w *stuckWorld) settle(t *testing.T, run uuid.UUID, told, verdict string) {
	t.Helper()
	c, err := w.srv.SettleStuckPayment(context.Background(), run, "Asked by the person, ticket 12", "cli:ada", told)
	if err != nil || c.Verdict != verdict {
		t.Fatalf("settled: %+v %v", c, err)
	}
	w.env.Drain(t)
	if _, err := w.srv.TellWithdrawals(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func (w *stuckWorld) refused(t *testing.T, run uuid.UUID, note, told, why string) {
	t.Helper()
	if _, err := w.srv.SettleStuckPayment(context.Background(), run, note, "cli:ada", told); !errors.Is(err, api.ErrStuckPayment) || !strings.Contains(err.Error(), why) {
		t.Fatalf("settled, want %q refused: %v", why, err)
	}
}

func (w *stuckWorld) stuck(t *testing.T) []api.StuckPayment {
	t.Helper()
	list, err := w.srv.StuckPayments(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func (w *stuckWorld) movedOut(t *testing.T, kobo int64) int {
	t.Helper()
	n := 0
	for _, e := range w.tolu.must(200, "GET", "/v1/me/transactions", nil)["entries"].([]any) {
		if m := e.(map[string]any); m["direction"] == "out" && m["amount_kobo"] == float64(kobo) {
			n++
		}
	}
	return n
}

// told checks that the person's phone shows words: a withdrawal's newer
// push takes the place of its last one.
func (w *stuckWorld) told(t *testing.T, words string) {
	t.Helper()
	got := w.pushed()
	for _, g := range got {
		if strings.Contains(g, words) {
			return
		}
	}
	t.Fatalf("not told %q: %q", words, got)
}

// A withdrawal from a person's own wallet that Taskiem could not tell the
// end of waits for a person, and nobody could settle it. An engineer does,
// with iswallet's answer: paid, with its line on Transactions; or never
// sent, and then it holds neither the day's limit nor the account.
func TestStuckWithdrawalIsSettledByISwallet(t *testing.T) {
	w := newStuckWorld(t)
	ctx := context.Background()

	// It went through, and the answer said otherwise.
	w.sv.LoseNextPayment()
	paid := w.withdraw(t, 500_000)
	if w.state(t, paid) != "checking" || len(w.sv.Outflows()) != 1 {
		t.Fatalf("not stuck: %s", w.state(t, paid))
	}
	// It never left.
	w.sv.RefuseNextPayout("IDEMPOTENCY_KEY_REUSED")
	gone := w.withdraw(t, 300_000)
	list := w.stuck(t)
	if len(list) != 2 || list[0].Run != paid || list[0].State != "parked" || list[0].Kind != "withdrawal" || list[0].AmountKobo != 500_000 || list[0].To != "GTBank ••6789" {
		t.Fatalf("the list: %+v", list)
	}

	// Checking says, and changes nothing.
	c, err := w.srv.CheckStuckPayment(ctx, paid)
	if err != nil || c.Verdict != api.StuckPaid || w.state(t, paid) != "checking" {
		t.Fatalf("checked: %+v %v", c, err)
	}
	w.refused(t, paid, " ", "", "say why")
	w.refused(t, paid, "the person says it never came", api.StuckNotPaid, "not what iswallet's records say")
	w.settle(t, paid, "", api.StuckPaid)
	if w.state(t, paid) != "paid" || w.movedOut(t, 500_000) != 1 {
		t.Fatalf("settled as paid: %s, %d on Transactions", w.state(t, paid), w.movedOut(t, 500_000))
	}
	w.told(t, "₦5,000 sent to GTBank ••6789.")
	w.refused(t, paid, "again", "", "no stuck payment")

	// "No record" is not believed of a payment sent a moment ago.
	w.refused(t, gone, "the person asked", "", "ask again")
	w.aged(t, gone)
	w.settle(t, gone, "", api.StuckNotPaid)
	if w.state(t, gone) != "failed" || w.movedOut(t, 300_000) != 0 {
		t.Fatalf("settled as never sent: %s", w.state(t, gone))
	}
	w.told(t, "₦3,000 could not be sent to GTBank ••6789. Nothing left your wallet")
	if spent := w.tolu.must(200, "GET", "/v1/me/pay-limit", nil)["spent_today_kobo"]; spent != float64(500_000) {
		t.Fatalf("today's limit holds %v", spent)
	}
	if len(w.sv.Outflows()) != 1 || len(w.stuck(t)) != 0 {
		t.Fatalf("payouts %d, stuck %v", len(w.sv.Outflows()), w.stuck(t))
	}
	// Recorded for the person and for Taskiem, with why and by whom.
	for _, q := range []string{
		`SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'run.resolve' AND actor_id = 'cli:ada' AND detail->>'note' LIKE '%ticket 12'`,
		`SELECT count(*) FROM audit_log WHERE action = 'payment.settle' AND actor_type = 'platform_admin' AND target = $1::uuid::text AND detail->>'note' LIKE '%ticket 12'`} {
		if n := w.count(t, q, w.space); n != 2 {
			t.Fatalf("recorded %d times: %s", n, q)
		}
	}
}

// A withdrawal iswallet took, whose end the bank never said: settled by
// iswallet's records once they say, else by what someone there told us.
func TestStuckWithdrawalTheBankNeverConfirmed(t *testing.T) {
	w := newStuckWorld(t)
	ctx := context.Background()
	w.sv.PendPayouts(true)
	unknown := func(kobo int64) uuid.UUID {
		t.Helper()
		run := w.withdraw(t, kobo)
		// Its wait for the bank ran out.
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE runs SET status = 'failed', ended_at = now() WHERE id = $1`, run); err != nil {
			t.Fatal(err)
		}
		if _, err := w.srv.TellWithdrawals(ctx); err != nil {
			t.Fatal(err)
		}
		if w.state(t, run) != "unknown" {
			t.Fatalf("the end is known: %s", w.state(t, run))
		}
		return run
	}
	first, second, third, fourth := unknown(200_000), unknown(210_000), unknown(220_000), unknown(230_000)
	if list := w.stuck(t); len(list) != 4 || list[0].State != "unknown" {
		t.Fatalf("the list: %+v", list)
	}
	outs := w.sv.Outflows()
	// iswallet's records say paid, and that another came back.
	w.sv.SettleOutflow(outs[0].ID, "confirmed")
	w.settle(t, first, "", api.StuckPaid)
	if w.state(t, first) != "paid" || w.movedOut(t, 200_000) != 1 {
		t.Fatalf("paid: %s, %d on Transactions", w.state(t, first), w.movedOut(t, 200_000))
	}
	w.told(t, "₦2,000 sent to GTBank ••6789.")
	w.sv.SettleOutflow(outs[1].ID, "failed")
	w.refused(t, second, "they said paid", api.StuckPaid, "not what iswallet's records say")
	w.settle(t, second, "", api.StuckNotPaid)
	if w.state(t, second) != "failed" || w.movedOut(t, 210_000) != 0 {
		t.Fatalf("came back: %s", w.state(t, second))
	}
	w.told(t, "₦2,100 did not reach GTBank ••6789: the bank did not take it, and the money is back in your wallet.")
	// They do not say: only what someone there told us settles it.
	w.sv.SettleOutflow(outs[2].ID, "unresolved")
	w.refused(t, third, "the person asked", "", "say what they told you")
	w.settle(t, third, api.StuckNotPaid, api.StuckNotPaid)
	if w.state(t, third) != "failed" {
		t.Fatalf("told by iswallet: %s", w.state(t, third))
	}
	// Told it was paid: it is on Transactions, as any paid one.
	w.sv.SettleOutflow(outs[3].ID, "unresolved")
	w.settle(t, fourth, api.StuckPaid, api.StuckPaid)
	if w.state(t, fourth) != "paid" || w.movedOut(t, 230_000) != 1 || len(w.stuck(t)) != 0 {
		t.Fatalf("told it was paid: %s, %d on Transactions", w.state(t, fourth), w.movedOut(t, 230_000))
	}
	if n := w.count(t, `SELECT count(*) FROM audit_log WHERE action = 'payment.settle' AND actor_type = 'platform_admin' AND detail->>'told' = 'true' AND detail->>'records' = 'on_its_way'`); n != 2 {
		t.Fatalf("what we were told is recorded %d times", n)
	}
}

// Payments and purchases on You are settled the same way: a payment to a
// bank account, one wallet to wallet (the wallet paid gets its line too) and
// a prepaid meter's token.
func TestStuckPaymentsOnYou(t *testing.T) {
	w := newStuckWorld(t)
	ade := fitting(t, "058", "012345678")
	w.sv.Names[ade] = "ADEYEMI BELLO"
	send := func(route string, body map[string]any) (string, uuid.UUID) {
		t.Helper()
		id := w.tolu.must(201, "POST", route, body)["payment"].(map[string]any)["id"].(string)
		p := w.paid(t, w.tolu, id)
		if p["status"] != "sending" {
			t.Fatalf("not stuck: %v", p)
		}
		return id, uuid.MustParse(p["run_id"].(string))
	}
	status := func(id string) map[string]any {
		return w.tolu.must(200, "GET", "/v1/me/payments/"+id, nil)["payment"].(map[string]any)
	}
	w.sv.LoseNextPayment()
	id, run := send("/v1/me/payments", map[string]any{"account_number": ade, "bank_name": "GTBank", "amount_kobo": 400_000, "purpose": "other"})
	w.settle(t, run, "", api.StuckPaid)
	if p := status(id); p["status"] != "paid" || w.movedOut(t, 400_000) != 1 {
		t.Fatalf("a payment: %v", p)
	}
	w.sv.RefuseNextPayout("IDEMPOTENCY_KEY_REUSED")
	id, run = send("/v1/me/payments", map[string]any{"account_number": ade, "bank_name": "GTBank", "amount_kobo": 410_000, "purpose": "other"})
	w.aged(t, run)
	w.settle(t, run, "", api.StuckNotPaid)
	if p := status(id); p["status"] != "failed" {
		t.Fatalf("a payment never sent: %v", p)
	}
	w.sv.LoseNextPayment()
	id, run = send("/v1/me/bills/purchases", map[string]any{"category": "electricity", "biller_id": "ikeja-electric", "customer": iswallettest.KnownMeter, "meter_type": "prepaid", "amount_kobo": 500_000})
	if list := w.stuck(t); len(list) != 1 || list[0].Kind != "purchase" {
		t.Fatalf("the list: %+v", list)
	}
	w.settle(t, run, "", api.StuckPaid)
	if p := status(id); p["status"] != "paid" || billOf(p)["token"] == nil {
		t.Fatalf("a purchase: %v", p)
	}
	// Wallet to wallet.
	bola, _, bolaSpace, _ := w.person(t, "+2348031119402")
	w.sv.LoseNextPayment()
	id, run = send("/v1/me/payments", map[string]any{"account_number": w.number(t, bolaSpace), "bank_name": "Wema Bank", "amount_kobo": 430_000, "purpose": "other"})
	if len(w.sv.Transfers()) != 1 {
		t.Fatalf("not wallet to wallet: %v", status(id))
	}
	w.settle(t, run, "", api.StuckPaid)
	if _, err := w.srv.WriteWalletTransfersIn(context.Background()); err != nil {
		t.Fatal(err)
	}
	if in := bola.must(200, "GET", "/v1/me/transactions", nil)["entries"].([]any); status(id)["status"] != "paid" || len(in) != 1 {
		t.Fatalf("wallet to wallet: %v, in %v", status(id), in)
	}
	// The bank never said: ended unknown, then settled by the records.
	w.sv.PendPayouts(true)
	id = w.tolu.must(201, "POST", "/v1/me/payments", map[string]any{"account_number": ade, "bank_name": "GTBank", "amount_kobo": 420_000, "purpose": "other"})["payment"].(map[string]any)["id"].(string)
	w.paid(t, w.tolu, id)
	run = uuid.MustParse(status(id)["run_id"].(string))
	if _, err := w.srv.PaymentsOps().Finish(context.Background(), w.space, run, uuid.MustParse(id), "unknown", "", "", "", nil, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE runs SET status = 'completed', ended_at = now() WHERE id = $1`, run); err != nil {
		t.Fatal(err)
	}
	outs := w.sv.Outflows()
	w.sv.SettleOutflow(outs[len(outs)-1].ID, "confirmed")
	// It is settled with its record, or not at all.
	refuse := func(sql string) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(context.Background(), sql); err != nil {
			t.Fatal(err)
		}
	}
	refuse(`CREATE FUNCTION no_settle() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE 'no record'; END $$;
		CREATE TRIGGER no_settle BEFORE INSERT ON audit_log FOR EACH ROW WHEN (NEW.action = 'payment.settle' AND NEW.actor_type = 'system') EXECUTE FUNCTION no_settle()`)
	if _, err := w.srv.SettleStuckPayment(context.Background(), run, "Ticket 12", "cli:ada", ""); err == nil || status(id)["status"] != "unknown" {
		t.Fatalf("settled with no record of it: %v, %v", err, status(id))
	}
	refuse(`DROP TRIGGER no_settle ON audit_log; DROP FUNCTION no_settle()`)
	w.settle(t, run, "", api.StuckPaid)
	if p := status(id); p["status"] != "paid" || w.movedOut(t, 420_000) != 1 || len(w.stuck(t)) != 0 {
		t.Fatalf("confirmed late: %v, stuck %v", p, w.stuck(t))
	}
}
