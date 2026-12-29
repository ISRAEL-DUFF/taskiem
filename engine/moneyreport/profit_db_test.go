package moneyreport_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/db/dbtest"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/moneyreport"
	"github.com/israel-duff/taskiem/engine/spend"
)

// Profit counts what the business earned and what it cost: a loan, the
// owner's money, a transfer from its own account and money sent by mistake
// are no income; what Pay people paid (wages, stock) is a cost under what
// it was for, with its fees; a refund comes off the money in; money sent
// back, or to the business's own bank, is neither.
func TestProfitLeavesOutLoansAndCountsWages(t *testing.T) {
	d := dbtest.New(t)
	tenant := d.SeedTenant(t, nil).ID
	log := &moneylog.Log{Pool: d.App}
	in := func(fn func(pgx.Tx) error) {
		t.Helper()
		if err := db.InTenantTx(ctx, d.App, []uuid.UUID{tenant}, fn); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	came := func(kobo int64, reason string) {
		t.Helper()
		id, _, err := log.Enter(ctx, tenant, "user:ada", moneylog.Entered{Kind: "cash", Direction: "in", AmountKobo: kobo, Description: "In", Key: uuid.NewString()})
		if err != nil {
			t.Fatal(err)
		}
		if reason != "" {
			in(func(tx pgx.Tx) error {
				_, err := matching.ExplainTx(ctx, tx, tenant, id, matching.Explain{Reason: reason}, "user:ada", now)
				return err
			})
		}
	}
	came(10_000_000, "") // sales
	came(50_000_000, matching.ReasonLoan)
	came(20_000_000, matching.ReasonOwnerMoney)
	came(3_000_000, matching.ReasonOwnTransfer)
	came(700_000, matching.ReasonNotOurs)
	paid := func(kobo, fee int64, purpose, note string) uuid.UUID {
		t.Helper()
		ref := "TR-" + uuid.NewString()[:8]
		if purpose != "" {
			if _, err := d.Admin.Exec(ctx, `INSERT INTO payments (id, tenant_id, payee_title, bank_name, bank_code, account_sealed, last4, amount_kobo, purpose, purpose_note,
				prepared_by, status, provider_channel, payout_ref, finished_at) VALUES ($1, $2, 'Bayo', 'Access Bank', '044', '{}', '6789', $3, $4, $5, 'user:ada', 'paid', 'paystack/main', $6, now())`,
				uuid.New(), tenant, kobo, purpose, note, ref); err != nil {
				t.Fatal(err)
			}
		}
		e := moneylog.Entry{Direction: "out", Kind: "payout", Status: "settled", Channel: "paystack/main", Reference: ref, Event: "payout.settled", AmountKobo: &kobo, Source: "event"}
		id, _, err := log.Record(ctx, tenant, e)
		if err != nil {
			t.Fatal(err)
		}
		if fee > 0 {
			if _, _, err := log.Record(ctx, tenant, moneylog.FeeEntry("paystack/main", ref, fee, "Fee")); err != nil {
				t.Fatal(err)
			}
		}
		return id
	}
	paid(4_000_000, 5_000, "wages", "")
	paid(1_000_000, 0, "wages", "")
	paid(2_000_000, 0, "stock", "")
	paid(300_000, 0, "other", "generator repair")
	paid(200_000, 0, "refund", "")
	paid(6_000_000, 0, "", "") // to the business's own bank
	back := paid(700_000, 0, "refund", "")
	if _, err := d.Admin.Exec(ctx, `UPDATE money_entry_reasons SET sent_back_entry = $2, sent_back_by = 'user:ada', sent_back_at = now() WHERE tenant_id = $1 AND reason = 'not_ours'`, tenant, back); err != nil {
		t.Fatal(err)
	}
	var wages spend.Label
	from, to := moneyreport.Day(now)
	report := func() (s moneyreport.Spending) {
		t.Helper()
		in(func(tx pgx.Tx) error {
			var err error
			s, err = moneyreport.SpendingOf(ctx, tx, tenant, from, to)
			return err
		})
		return s
	}
	s := report()
	p := s.Profit
	if p.InKobo != 10_000_000-200_000 || p.NotIncomeKobo != 73_700_000 || p.RefundsKobo != 200_000 || p.CostsKobo != 7_300_000 || p.FeesKobo != 5_000 ||
		p.ProfitKobo != 9_800_000-7_300_000-5_000 {
		t.Fatalf("profit %+v", p)
	}
	if s.TotalKobo != 7_300_000 || s.ToSellKobo != 2_000_000 || s.RunningKobo != 5_300_000 || len(s.Labels) != 3 ||
		s.Labels[0].Name != "Wages" || s.Labels[0].LabelID != nil || s.Labels[0].Kobo != 5_000_000 || s.Labels[0].Entries != 2 ||
		s.Labels[1].Name != "Stock bought" || s.Labels[2].Name != "Generator repair" {
		t.Fatalf("spending %+v", s)
	}
	// Under the business's own label of that name, when it has one.
	in(func(tx pgx.Tx) error {
		var err error
		wages, _, err = spend.FindOrMakeTx(ctx, tx, tenant, "wages", "user:ada")
		return err
	})
	if s := report(); s.Labels[0].LabelID == nil || *s.Labels[0].LabelID != wages.ID || s.Labels[0].Kobo != 5_000_000 {
		t.Fatalf("under its label: %+v", s.Labels)
	}
}
