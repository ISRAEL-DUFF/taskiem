package moneyreport_test

import (
	"bytes"
	"encoding/csv"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/moneyreport"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
	"github.com/israel-duff/taskiem/engine/sender"
)

// A shop with POS sales and its bank statement for the same week sees its
// income once (docs/spec/reconciliation-plan.md, R0): the payout of the
// terminal's sales is not money in again, cash a customer withdrew at the
// terminal is not a sale, and each terminal has its own total.
func TestPosWeekCountedOnce(t *testing.T) {
	e := rt.New(t)
	log := &moneylog.Log{Pool: e.DB.App, PII: e.Vault}
	inv := &invoicing.Invoices{Pool: e.DB.App, Vault: e.Vault, PageBase: "https://forms.test", MoneyLog: log,
		Messages: &sender.Queue{Vault: e.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}}
	m := &matching.Matcher{Invoices: inv, PII: e.Vault}
	in := func(fn func(pgx.Tx) error) {
		t.Helper()
		if err := db.InTenantTx(ctx, e.DB.App, []uuid.UUID{e.Tenant}, fn); err != nil {
			t.Fatal(err)
		}
	}
	at := time.Now().Add(-48 * time.Hour).UTC()
	pos := func(event, ref, terminal string, kobo, fee int64) {
		t.Helper()
		if _, err := log.RecordEvent(ctx, e.Tenant, "prod", "moniepoint_pos", "shop", event, map[string]any{"reference": ref, "amount_kobo": kobo, "fee_kobo": fee,
			"settled_kobo": kobo - fee, "status": "approved", "terminal": terminal, "method": "card", "occurred_at": at.Format(time.RFC3339)}); err != nil {
			t.Fatal(err)
		}
	}
	pos("pos.sale", "S-1", "T-ONE", 6000000, 30000)
	pos("pos.sale", "S-2", "T-ONE", 1000000, 5000)
	pos("pos.sale", "S-3", "T-TWO", 3000000, 15000)
	pos("pos.withdrawal", "W-1", "T-TWO", 2000000, 10000)
	line := func(ref, words string, kobo int64) uuid.UUID {
		t.Helper()
		on := at.Add(24 * time.Hour)
		id, _, err := log.Record(ctx, e.Tenant, moneylog.Entry{Direction: "in", Kind: "statement", Status: "settled", Channel: "statement/GTBank", Reference: ref,
			AmountKobo: &kobo, OccurredAt: &on, Description: words, Source: "upload"})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	payout := line("B-1", "MONIEPOINT POS SETTLEMENT 12/12", 11940000)
	line("B-2", "TRF FROM CHIDI", 500000)
	if err := m.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	from, to := time.Now().AddDate(0, 0, -7), time.Now().Add(time.Hour)
	sum := func() moneyreport.Summary {
		t.Helper()
		var s moneyreport.Summary
		in(func(tx pgx.Tx) error {
			var err error
			s, err = moneyreport.Summarise(ctx, tx, e.Tenant, from, to)
			return err
		})
		if s.InByKind.Sum() != s.InSettled {
			t.Fatalf("money in by kind adds up to %d, money in is %d", s.InByKind.Sum(), s.InSettled)
		}
		var channels int64
		for _, c := range s.Channels {
			channels += c.InSettled
		}
		if channels != s.InSettled {
			t.Fatalf("the channels add up to %d, money in is %d", channels, s.InSettled)
		}
		return s
	}

	// Before anyone says what the line was: sales, the transfer and the
	// line; the withdrawal is not in it.
	if s := sum(); s.InSettled != 10000000+500000+11940000 || s.WithdrawnKobo != 2000000 {
		t.Fatalf("before: in %d, withdrawn %d", s.InSettled, s.WithdrawnKobo)
	}
	x, err := m.Explain(ctx, e.Tenant, payout, matching.Explain{Reason: matching.ReasonSettlement}, "user:ada")
	if err != nil {
		t.Fatal(err)
	}
	s := sum()
	if s.InSettled != 10500000 || s.IncomeKobo != 10500000 || s.InByKind.SalesKobo != 10000000 || s.PayoutsKobo != 11940000 || s.WithdrawnKobo != 2000000 {
		t.Fatalf("after: in %d, income %d, sales %d, payouts %d, withdrawn %d", s.InSettled, s.IncomeKobo, s.InByKind.SalesKobo, s.PayoutsKobo, s.WithdrawnKobo)
	}
	if len(s.Terminals) != 2 || s.Terminals[0].Terminal != "T-ONE" || s.Terminals[0].SalesKobo != 7000000 || s.Terminals[0].Sales != 2 ||
		s.Terminals[1].SalesKobo != 3000000 || s.Terminals[1].WithdrawnKobo != 2000000 || s.Terminals[1].Withdrawals != 1 || s.Terminals[1].FeesKobo != 25000 {
		t.Fatalf("terminals: %+v", s.Terminals)
	}

	// Transactions adds up as the summary does.
	in(func(tx pgx.Tx) error {
		tot, err := moneyreport.SumMovements(ctx, tx, e.Tenant, moneyreport.Filter{})
		if err != nil {
			return err
		}
		// Each movement's own part adds up to the same (the chat's figure).
		var cameIn int64
		rows, _, err := moneyreport.Movements(ctx, tx, e.Tenant, moneyreport.Filter{Direction: "in"}, nil, 200)
		if err != nil {
			return err
		}
		for _, m := range rows {
			cameIn += m.CameInKobo()
		}
		if cameIn != s.InSettled {
			t.Errorf("movements came to %d, the summary %d", cameIn, s.InSettled)
		}
		if tot.InSettled != s.InSettled || tot.PayoutsKobo != 11940000 || tot.WithdrawnKobo != 2000000 {
			t.Errorf("transactions: %+v", tot)
		}
		return nil
	})

	// The journal balances, with the payout in its own account and the
	// withdrawal out of the till.
	var book bytes.Buffer
	in(func(tx pgx.Tx) error {
		return moneyreport.ExportJournal(ctx, tx, e.Tenant, from, to, &book)
	})
	rows, err := csv.NewReader(&book).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, r := range rows {
		for _, c := range r {
			found[c] = true
		}
	}
	if !found["Payouts from payment companies"] || !found[moneyreport.Bank("cash")] {
		t.Errorf("the journal's accounts: %v", rows)
	}

	// Undone, it is money in again until someone says.
	if _, err := m.UndoExplanation(ctx, e.Tenant, x.ID, "user:ada"); err != nil {
		t.Fatal(err)
	}
	if s := sum(); s.InSettled != 10000000+500000+11940000 {
		t.Errorf("undone: %d", s.InSettled)
	}
	var no *matching.Refusal
	if _, err := m.Explain(ctx, e.Tenant, line("B-3", "POS SETTLEMENT", 90000000), matching.Explain{Reason: matching.ReasonSettlement}, "user:ada"); !errors.As(err, &no) || no.Code != "more_than_sales" {
		t.Errorf("a payout of more than was sold: %v", err)
	}
}
