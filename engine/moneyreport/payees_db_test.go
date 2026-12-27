package moneyreport_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/moneyreport"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
)

// A payout says who it paid and what for where Taskiem made it, a refused
// one its amount too; names only to who may pay people, an owner's own
// only to owners; and the search finds what the row says.
func TestMovementsSayWhoWasPaid(t *testing.T) {
	e := rt.New(t)
	log := &moneylog.Log{Pool: e.DB.App, PII: e.Vault}
	const channel = "iswallet/taskiem"
	heard := func(event, ref string, amount int64) {
		t.Helper()
		f := map[string]any{"payout_id": ref}
		if amount > 0 {
			f["amount_kobo"] = amount
		}
		if _, err := log.RecordEvent(ctx, e.Tenant, "prod", "iswallet", "taskiem", event, f); err != nil {
			t.Fatal(err)
		}
	}
	pay := func(ref, kind, title string, name *string, bank, purpose, note string, amount int64, personal bool, category string) {
		t.Helper()
		id := uuid.New()
		if _, err := e.DB.Admin.Exec(ctx, `INSERT INTO payments (id, tenant_id, kind, personal, payee_title, bank_name, bank_code, account_sealed, last4, account_name,
			amount_kobo, purpose, purpose_note, prepared_by, provider_channel, payout_ref) VALUES ($1, $2, $3, $4, $5, $6, '044', '{"$pii":"x"}', '4821', $7, $8, $9, $10, 'user:ada', $11, $12)`,
			id, e.Tenant, kind, personal, title, bank, name, amount, purpose, note, channel, ref); err != nil {
			t.Fatal(err)
		}
		if category == "" {
			return
		}
		if _, err := e.DB.Admin.Exec(ctx, `INSERT INTO payment_bills (payment_id, tenant_id, category, biller_id, biller_name, customer_field) VALUES ($1, $2, $3, '1', 'MTN', 'phone')`,
			id, e.Tenant, category); err != nil {
			t.Fatal(err)
		}
	}
	name := func(s string) *string { return &s }
	pay("R-1", "transfer", "Israel", name("ISRAEL DUFF SATURDAY"), "Opay", "refund", "", 300000, false, "")
	pay("R-2", "transfer", "Israel", name("ISRAEL DUFF SATURDAY"), "Opay", "refund", "", 310000, false, "")
	pay("A-1", "bill", "••4821", nil, "MTN", "airtime", "", 20000, false, "airtime")
	pay("D-1", "bill", "Bola Adeyemi", nil, "MTN", "airtime", "", 50000, false, "data")
	pay("O-1", "transfer", "Musa", nil, "Opay", "other", "diesel", 70000, false, "")
	pay("P-1", "transfer", "My cousin", name("SADE OBI"), "Opay", "other", "", 90000, true, "")
	heard("payout.settled", "R-1", 300000)
	heard("payout.failed", "R-2", 0)
	heard("payout.settled", "A-1", 20000)
	heard("payout.settled", "D-1", 50000)
	heard("payout.settled", "O-1", 70000)
	heard("payout.failed", "P-1", 0)
	heard("payout.settled", "X-1", 1000)
	if _, _, err := log.Record(ctx, e.Tenant, moneylog.FeeEntry(channel, "R-1", 1000, "Fee: Paid ISRAEL DUFF SATURDAY ₦3,000 (refund) · Opay ••5485")); err != nil {
		t.Fatal(err)
	}

	if _, _, err := log.Record(ctx, e.Tenant, moneylog.FeeEntry(channel, "P-1", 1500, "Fee: Paid SADE OBI ₦900 (other) · Opay ••7700")); err != nil {
		t.Fatal(err)
	}

	list := func(f moneyreport.Filter) map[string]moneyreport.Movement {
		t.Helper()
		out := map[string]moneyreport.Movement{}
		if err := db.InTenantTx(ctx, e.DB.App, []uuid.UUID{e.Tenant}, func(tx pgx.Tx) error {
			l, _, err := moneyreport.Movements(ctx, tx, e.Tenant, f, nil, 0)
			if err != nil {
				return err
			}
			for _, m := range l {
				out[m.Reference+" "+m.Kind] = m
			}
			sum, err := moneyreport.SumMovements(ctx, tx, e.Tenant, f)
			if err == nil && sum.Count != len(l) {
				t.Errorf("%+v: %d rows, %d counted", f, len(l), sum.Count)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return out
	}
	owner := moneyreport.Payees{On: true, Names: true, Personal: true}
	type row struct {
		to, into, what string
		amount         int64
	}
	of := func(m moneyreport.Movement) row {
		r := row{to: m.PaidTo, into: m.PaidInto, what: m.PaidFor, amount: -1}
		if m.AmountKobo != nil {
			r.amount = *m.AmountKobo
		}
		return r
	}
	check := func(who string, p moneyreport.Payees, want map[string]row) {
		t.Helper()
		got := list(moneyreport.Filter{Payees: p})
		if len(got) != 9 {
			t.Fatalf("%s: %d rows", who, len(got))
		}
		for ref, w := range want {
			if g := of(got[ref]); g != w {
				t.Errorf("%s, %s: %+v, want %+v", who, ref, g, w)
			}
		}
	}
	check("an owner", owner, map[string]row{
		"R-1 payout": {"Israel Duff Saturday", "Opay ••4821", "Refund", 300000},
		"R-2 payout": {"Israel Duff Saturday", "Opay ••4821", "Refund", 310000},
		"A-1 payout": {"MTN ••4821", "", "Airtime", 20000},
		"D-1 payout": {"Bola Adeyemi", "MTN ••4821", "Data", 50000},
		"O-1 payout": {"Musa", "Opay ••4821", "Diesel", 70000},
		"P-1 payout": {"Sade Obi", "Opay ••4821", "", 90000},
		"X-1 payout": {"", "", "", 1000},
		"R-1 fee":    {"", "", "", 1000},
	})
	check("who may pay", moneyreport.Payees{On: true, Names: true}, map[string]row{"R-2 payout": {"Israel Duff Saturday", "Opay ••4821", "Refund", 310000}, "P-1 payout": {"", "", "", -1}})
	check("who may only read", moneyreport.Payees{On: true}, map[string]row{"O-1 payout": {"", "", "Diesel", 70000}, "R-2 payout": {"", "", "Refund", 310000}, "P-1 payout": {"", "", "", -1}})
	check("the log alone", moneyreport.Payees{}, map[string]row{"R-1 payout": {"", "", "", 300000}, "R-2 payout": {"", "", "", -1}})

	// The fee of an owner's own payment, written before its line stopped
	// naming who was paid: named to owners only, here and in the files.
	for _, c := range []struct {
		p    moneyreport.Payees
		want string
	}{
		{owner, "Fee: Paid SADE OBI ₦900 (other) · Opay ••7700"},
		{moneyreport.Payees{On: true, Names: true}, "Transfer fee"},
		{moneyreport.Payees{}, "Transfer fee"},
	} {
		if got := list(moneyreport.Filter{Payees: c.p}); got["P-1 fee"].Description != c.want || !strings.Contains(got["R-1 fee"].Description, "ISRAEL DUFF") {
			t.Errorf("the fees as %+v: %q, %q", c.p, got["P-1 fee"].Description, got["R-1 fee"].Description)
		}
		var csv strings.Builder
		if err := db.InTenantTx(ctx, e.DB.App, []uuid.UUID{e.Tenant}, func(tx pgx.Tx) error {
			return moneyreport.ExportLogOf(ctx, tx, e.Tenant, time.Now().Add(-time.Hour), time.Now().Add(time.Hour), moneyreport.Filter{Payees: c.p}, &csv)
		}); err != nil {
			t.Fatal(err)
		}
		if named := strings.Contains(csv.String(), "SADE OBI"); named != c.p.Personal || !strings.Contains(csv.String(), "Fee: Paid ISRAEL DUFF") {
			t.Errorf("the log's file as %+v:\n%s", c.p, csv.String())
		}
	}
	var journal strings.Builder
	if err := db.InTenantTx(ctx, e.DB.App, []uuid.UUID{e.Tenant}, func(tx pgx.Tx) error {
		return moneyreport.ExportJournal(ctx, tx, e.Tenant, time.Now().Add(-time.Hour), time.Now().Add(time.Hour), &journal)
	}); err != nil {
		t.Fatal(err)
	}
	if j := journal.String(); strings.Contains(j, "SADE") || !strings.Contains(j, "Transfer fee") || !strings.Contains(j, "ISRAEL DUFF") {
		t.Errorf("the journal:\n%s", j)
	}

	// The search finds what the row says, and only for who may see it.
	for _, c := range []struct {
		q    string
		p    moneyreport.Payees
		want int
	}{
		{"israel duff", owner, 3}, // both payouts, and the fee's own words
		{"4821", owner, 1},
		{"3,100", owner, 1},
		{"data", owner, 1},
		{"sade", owner, 2}, // the payout, and the fee's own words
		{"sade", moneyreport.Payees{On: true, Names: true}, 0},
		{"musa", moneyreport.Payees{On: true}, 0},
		{"diesel", owner, 1},
		{"diesel", moneyreport.Payees{On: true}, 1},
		{"musa", moneyreport.Payees{}, 0},
	} {
		if got := list(moneyreport.Filter{Search: c.q, Payees: c.p}); len(got) != c.want {
			t.Errorf("%q as %+v: %d rows, want %d", c.q, c.p, len(got), c.want)
		}
	}
}
