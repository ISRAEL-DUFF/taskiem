package runtime_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/moneylog"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
)

// A payout the rail answers settled at once is in the money log with the
// step's outcome, keyed as the rail's payout.settled event would be: the
// event, if it comes later, is the same entry. A pending answer writes
// nothing (its event will).
func TestSettledPayoutReachesTheMoneyLog(t *testing.T) {
	e := rt.New(t)
	log := &moneylog.Log{Pool: e.DB.App, PII: e.Vault}
	e.Store.MoneyLog = log
	newRail(t, e, "testrail", "Test Rail")
	connect(t, e, "rail", "testrail")
	c, _ := e.Registry.Get("testrail@1")
	send := c.Actions["send"]
	c.Actions["send"] = connector.ActionFunc(func(ctx context.Context, req connector.Request) (connector.Response, error) {
		resp, err := send.Execute(ctx, req)
		if out, ok := resp.Output.(map[string]any); ok && err == nil && fmt.Sprint(req.Input["kobo"]) == "500000" {
			out["state"] = "done" // Bola's settles at once; Ada's is queued
		}
		return resp, err
	})
	wf := e.Publish(t, payrollWD)
	e.Start(t, wf, people)
	e.Drain(t)

	type row struct {
		dir, kind, status, channel, ref, event, source, currency string
		amount, fee                                              int64
	}
	read := func() []row {
		t.Helper()
		var out []row
		if err := db.InTenantTx(ctx, e.DB.App, []uuid.UUID{e.Tenant}, func(tx pgx.Tx) error {
			rows, err := tx.Query(ctx, `SELECT direction, kind, status, channel, reference, event, source, currency, amount_kobo, fee_kobo FROM money_entries`)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var r row
				if err := rows.Scan(&r.dir, &r.kind, &r.status, &r.channel, &r.ref, &r.event, &r.source, &r.currency, &r.amount, &r.fee); err != nil {
					return err
				}
				out = append(out, r)
			}
			return rows.Err()
		}); err != nil {
			t.Fatal(err)
		}
		return out
	}
	got := read()
	if len(got) != 1 {
		t.Fatalf("logged %d: %+v", len(got), got)
	}
	r := got[0]
	if r.dir != "out" || r.kind != "payout" || r.status != "settled" || r.channel != "testrail/rail" || r.event != "payout.settled" ||
		r.source != "step" || r.currency != "NGN" || r.amount != 500000 || r.fee != 1075 || r.ref == "" {
		t.Errorf("entry %+v", r)
	}

	// The rail's own event for it later is the same entry.
	if ok, err := log.RecordEvent(ctx, e.Tenant, "prod", "testrail", "rail", "payout.settled", map[string]any{"payout_id": r.ref, "amount_kobo": int64(500000)}); err != nil || !ok {
		t.Fatalf("event: %v %v", ok, err)
	}
	if got := read(); len(got) != 1 {
		t.Errorf("after the event, %d entries: %+v", len(got), got)
	}
}

// A payout that went out in prod remembers the account it went to, for the
// approvals warning "First payment to this account"; one that never went
// out does not.
func TestPayoutRemembersTheAccount(t *testing.T) {
	e := rt.New(t)
	newRail(t, e, "testrail", "Test Rail")
	connect(t, e, "rail", "testrail")
	wf := e.Publish(t, payrollWD)
	e.Start(t, wf, people)
	e.Drain(t)

	paid := func(account string) bool {
		t.Helper()
		var p bool
		if err := db.InTenantTx(ctx, e.DB.App, []uuid.UUID{e.Tenant}, func(tx pgx.Tx) error {
			var err error
			p, _, err = moneylog.PaidBefore(ctx, tx, e.Vault, e.Tenant, account, "058")
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return p
	}
	for _, a := range []string{"0123456789", "0987654321"} {
		if !paid(a) {
			t.Errorf("%s was paid and is not remembered", a)
		}
	}
	if paid("0111111111") {
		t.Error("an account never paid is remembered")
	}
	// Where each payout went, by the account's pseudonym, for pairing a
	// transfer to one of the business's own accounts with its statement
	// line (docs/spec/money-in-not-for-an-invoice.md 4.2).
	for _, a := range []string{"0123456789", "0987654321"} {
		var n int
		if err := db.InTenantTx(ctx, e.DB.App, []uuid.UUID{e.Tenant}, func(tx pgx.Tx) error {
			key, err := moneylog.AccountKey(ctx, tx, e.Vault, e.Tenant, a)
			if err != nil {
				return err
			}
			return tx.QueryRow(ctx, `SELECT count(*) FROM money_payout_to WHERE tenant_id = $1 AND account_key = $2 AND reference <> ''`, e.Tenant, key).Scan(&n)
		}); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Errorf("payouts to %s remembered: %d", a, n)
		}
	}
}

const walletRailManifest = `
manifest: connector/v1
id: iswallet
version: 1.0.0
name: Wallet
category: payments
kind: rail
auth: { type: none }
base_url: https://api.wallet.example
actions:
  move:
    title: Move
    class: idempotent_write
    idempotency: { field: ref, encoding: base32_lower, length: 32, prefix: "tsk_" }
    input:
      type: object
      required: [from, to, amount]
      properties:
        from: { type: string }
        to: { type: string }
        amount: { type: integer }
        memo: { type: string }
        ref: { type: string }
    output: { type: object, properties: { transfer_id: { type: string }, status: { type: string }, amount: { type: integer }, currency: { type: string } } }
capabilities:
  pay_wallet:
    action: move
    input: { from: "=input.source", to: "=input.wallet_id", amount: "=input.amount_kobo", memo: "=input.narration" }
    output: { payout_id: "=output.transfer_id", status: settled, fee_kobo: 0 }
    requires: [source]
    fixed: { currency: NGN }
`

const payWalletWD = `{"schema":"wd/v1","id":"wf_paywallet","version":1,"name":"Pay a wallet","trigger":{"type":"manual"},"steps":[
  {"id":"pay","type":"capability","uses":"pay_wallet","connection":"taskiem",
   "input":{"amount_kobo":"=trigger.kobo","wallet_id":"=trigger.to","source":"w_from","narration":"Thanks"},
   "effect":{"idempotency_seed":"='pw:' + trigger.to"},"retry":{"max":1,"initial":"10ms","backoff":"fixed"}}
]}`

// The line kept for the wallet paid is what the provider says it moved, in
// naira: never the amount the payer's step asked for. An answer with no
// amount, or in another currency, keeps no line at all.
func TestWalletPaidIsCreditedWhatTheProviderMoved(t *testing.T) {
	e := rt.New(t)
	e.Store.MoneyLog = &moneylog.Log{Pool: e.DB.App, PII: e.Vault}
	m, probs := connector.Parse([]byte(walletRailManifest))
	if len(probs) > 0 {
		t.Fatal(probs)
	}
	answers := map[string]map[string]any{
		"w_short":  {"amount": 300000, "currency": "NGN"},
		"w_usd":    {"amount": 500000, "currency": "USD"},
		"w_silent": {},
		"w_right":  {"amount": 500000, "currency": "NGN"},
	}
	if err := e.Registry.Register(&connector.Connector{Manifest: m, Actions: map[string]connector.Action{
		"move": connector.ActionFunc(func(_ context.Context, req connector.Request) (connector.Response, error) {
			to, _ := req.Input["to"].(string)
			out := map[string]any{"transfer_id": "tr_" + to, "status": "completed"}
			for k, v := range answers[to] {
				out[k] = v
			}
			return connector.Response{Output: out}, nil
		}),
	}}); err != nil {
		t.Fatal(err)
	}
	connect(t, e, "taskiem", "iswallet")
	wf := e.Publish(t, payWalletWD)
	for to := range answers {
		e.Start(t, wf, map[string]any{"kobo": 500000, "to": to})
	}
	e.Drain(t)

	got := map[string]int64{}
	if err := db.InTenantTx(ctx, e.DB.App, []uuid.UUID{e.Tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT to_wallet, amount_kobo FROM wallet_transfers_in`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var to string
			var n int64
			if err := rows.Scan(&to, &n); err != nil {
				return err
			}
			got[to] = n
		}
		return rows.Err()
	}); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got["w_short"] != 300000 || got["w_right"] != 500000 {
		t.Errorf("kept %v, want w_short 300000 and w_right 500000 only", got)
	}
}
