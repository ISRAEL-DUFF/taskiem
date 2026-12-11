package moneyreport_test

import (
	"bytes"
	"encoding/csv"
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

// Money in said not to be for an invoice (docs/spec/
// money-in-not-for-an-invoice.md 3.1, 3.3, 8.3): the journal credits each
// reason's account and balances, a payout that sent money back is debited
// to Money to send back, the log export says what it was, Transactions
// filters by it, and Money in by kind adds up to money in.
func TestExplainedMoneyInReports(t *testing.T) {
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
	record := func(dir, kind, ref string, amount int64) uuid.UUID {
		t.Helper()
		id, _, err := log.Record(ctx, e.Tenant, moneylog.Entry{Direction: dir, Kind: kind, Status: "settled", Channel: "paystack/main", Reference: ref,
			Event: "x", AmountKobo: &amount, Source: "event"})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	explain := func(entry uuid.UUID, x matching.Explain) matching.Explanation {
		t.Helper()
		got, err := m.Explain(ctx, e.Tenant, entry, x, "user:ada")
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	// An invoice part and the owner's money; a loan; Other twice in one
	// business's words; a sale with no invoice; from our own account;
	// money not ours, sent back by a payout; a POS sale; money nobody
	// explained.
	var x invoicing.Invoice
	in(func(tx pgx.Tx) error {
		var err error
		x, err = inv.Create(ctx, tx, e.Tenant, invoicing.Draft{Customer: invoicing.Customer{Name: "Ada", Phone: "+2348031239999"}, AmountKobo: 6000000}, "user:ada")
		return err
	})
	if _, err := inv.Send(ctx, e.Tenant, x.Number, "user:ada", "k"+x.Number); err != nil {
		t.Fatal(err)
	}
	split := record("in", "payment", "SPLIT", 10000000)
	if err := m.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := m.MatchWithRest(ctx, e.Tenant, split, []matching.Part{{Invoice: x.Number, AmountKobo: 6000000}}, matching.Explain{Reason: matching.ReasonOwnerMoney}, "user:ada"); err != nil {
		t.Fatal(err)
	}
	explain(record("in", "payment", "LOAN", 5000000), matching.Explain{Reason: matching.ReasonLoan, Note: "From Mama Bisi"})
	explain(record("in", "payment", "POS-1", 300000), matching.Explain{Reason: matching.ReasonOther, Words: "POS settlement"})
	explain(record("in", "payment", "POS-2", 200000), matching.Explain{Reason: matching.ReasonOther, Words: "POS settlement"})
	explain(record("in", "payment", "GRANT", 100000), matching.Explain{Reason: matching.ReasonOther, Words: "Grant from LSETF"})
	explain(record("in", "payment", "SALE", 400000), matching.Explain{Reason: matching.ReasonSale})
	explain(record("in", "account_credit", "OWN", 800000), matching.Explain{Reason: matching.ReasonOwnTransfer})
	mistake := explain(record("in", "payment", "MISTAKE", 700000), matching.Explain{Reason: matching.ReasonNotOurs})
	back := record("out", "payout", "BACK", 700000)
	if _, err := m.SendBack(ctx, e.Tenant, mistake.ID, &back, "", "user:ada"); err != nil {
		t.Fatal(err)
	}
	record("in", "pos_sale", "TILL", 250000)
	record("in", "payment", "STRAY", 90000)
	if err := m.Tick(ctx); err != nil {
		t.Fatal(err)
	}

	from, to := moneyreport.Day(time.Now())
	var buf bytes.Buffer
	in(func(tx pgx.Tx) error { return moneyreport.ExportJournal(ctx, tx, e.Tenant, from, to, &buf) })
	lines, _ := csv.NewReader(&buf).ReadAll()
	posted := map[string][2]int64{}
	var debit, credit int64
	var otherWords []string
	for _, l := range lines[1:] {
		p := posted[l[2]]
		posted[l[2]] = [2]int64{p[0] + kobo(l[3]), p[1] + kobo(l[4])}
		debit += kobo(l[3])
		credit += kobo(l[4])
		if l[2] == "Other income" {
			otherWords = append(otherWords, l[5])
		}
	}
	if debit != credit {
		t.Errorf("journal: debits %d, credits %d: %v", debit, credit, lines)
	}
	for a, w := range map[string][2]int64{
		moneyreport.AccountReceivable:    {0, 6000000},
		"Owner's money put in":           {0, 4000000},
		"Loans received":                 {0, 5000000},
		"Other income":                   {0, 600000},
		moneyreport.AccountSales:         {0, 400000 + 250000},
		"Transfers between own accounts": {0, 800000},
		moneyreport.AccountToSendBack:    {700000, 700000},
		moneyreport.AccountUnmatched:     {0, 90000},
		moneyreport.AccountPayouts:       {0, 0},
		"Bank: paystack/main":            {10000000 + 5000000 + 600000 + 400000 + 800000 + 700000 + 250000 + 90000, 700000},
	} {
		if posted[a] != w {
			t.Errorf("%s: %v, want %v", a, posted[a], w)
		}
	}
	if len(otherWords) != 3 || otherWords[0] != "POS settlement" && otherWords[0] != "Grant from LSETF" {
		t.Errorf("Other's words on its lines: %v", otherWords)
	}

	// The log export's column.
	buf.Reset()
	in(func(tx pgx.Tx) error { return moneyreport.ExportLog(ctx, tx, e.Tenant, from, to, &buf) })
	lines, _ = csv.NewReader(&buf).ReadAll()
	what := map[string]string{}
	for _, l := range lines[1:] {
		what[l[9]] = l[len(l)-1]
	}
	if lines[0][len(lines[0])-1] != "what_it_was" || what["LOAN"] != "A loan: From Mama Bisi" || what["SPLIT"] != "Owner's money" || what["POS-1"] != "POS settlement" || what["STRAY"] != "" {
		t.Errorf("log export: %v", what)
	}

	// Transactions: the filters.
	in(func(tx pgx.Tx) error {
		list, _, err := moneyreport.Movements(ctx, tx, e.Tenant, moneyreport.Filter{Matched: "explained"}, nil, 50)
		if err != nil {
			return err
		}
		if len(list) != 8 {
			t.Errorf("explained: %d", len(list))
		}
		list, _, err = moneyreport.Movements(ctx, tx, e.Tenant, moneyreport.Filter{Reason: "loan"}, nil, 50)
		if err != nil {
			return err
		}
		if len(list) != 1 || list[0].WhatItWas != "A loan: From Mama Bisi" || list[0].ToMatch {
			t.Errorf("loans: %+v", list)
		}
		list, _, err = moneyreport.Movements(ctx, tx, e.Tenant, moneyreport.Filter{Matched: "no"}, nil, 50)
		if err != nil {
			return err
		}
		if len(list) != 2 { // the POS sale and the stray payment
			t.Errorf("not matched: %+v", list)
		}
		if _, _, err := moneyreport.Movements(ctx, tx, e.Tenant, moneyreport.Filter{Reason: "gift"}, nil, 50); err == nil {
			t.Error("an unknown reason was taken")
		}
		return nil
	})

	// Money in by kind adds up to money in.
	in(func(tx pgx.Tx) error {
		s, err := moneyreport.Summarise(ctx, tx, e.Tenant, from, to)
		if err != nil {
			return err
		}
		k := s.InByKind
		if k.Sum() != s.InSettled {
			t.Errorf("in by kind %d, money in %d: %+v", k.Sum(), s.InSettled, k)
		}
		if k.InvoicesAndOrdersKobo != 6000000 || k.OwnerMoneyKobo != 4000000 || k.LoansKobo != 5000000 || k.OtherKobo != 600000 || k.SalesKobo != 650000 ||
			k.OwnTransfersKobo != 800000 || k.ToSendBackKobo != 700000 || k.NotExplainedKobo != 90000 {
			t.Errorf("in by kind: %+v", k)
		}
		if len(k.OtherByWords) != 2 || k.OtherByWords[0].Words != "POS settlement" || k.OtherByWords[0].Kobo != 500000 {
			t.Errorf("other by words: %+v", k.OtherByWords)
		}
		if s.IncomeKobo != s.InSettled-4000000-5000000-800000-700000 {
			t.Errorf("income %d of %d", s.IncomeKobo, s.InSettled)
		}
		return nil
	})
}
