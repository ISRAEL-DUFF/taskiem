package dispatch_test

import (
	"bytes"
	"context"
	"encoding/csv"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/moneyreport"
)

// Cash a rider took at a door is money in once: when they took it. Half
// sent by transfer and half handed over later, the money page still says
// what the customer paid, and the books move it out of the cash.
func TestRiderCashCountedOnce(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	musa := w.rider("Musa", "+2348031110001")
	ref := w.order("Lekki", "on_delivery")
	out, err := w.d.Offer(ctx, w.env.Tenant, ref, dispatch.OfferIn{Rider: &musa.ID})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []string{dispatch.Accept, dispatch.PickedUp, dispatch.Arrived, dispatch.Cash} {
		w.must(*out.Delivery, a)
	}
	paid := w.get(ref).PaidKobo
	if paid == 0 {
		t.Fatal("the cash at the door did not pay the order")
	}
	from, to := time.Now().AddDate(0, 0, -7), time.Now().Add(time.Hour)
	same := func(when string, payouts int64) {
		t.Helper()
		w.in(func(tx pgx.Tx) error {
			s, err := moneyreport.Summarise(ctx, tx, w.env.Tenant, from, to)
			if err != nil {
				return err
			}
			if s.InSettled != paid || s.InByKind.Sum() != s.InSettled || s.PayoutsKobo != payouts {
				t.Errorf("%s: money in %d (by kind %d), the customer paid %d; payouts %d", when, s.InSettled, s.InByKind.Sum(), paid, s.PayoutsKobo)
			}
			tot, err := moneyreport.SumMovements(ctx, tx, w.env.Tenant, moneyreport.Filter{})
			if err != nil {
				return err
			}
			if tot.InSettled != paid || tot.PayoutsKobo != payouts {
				t.Errorf("%s: transactions %+v", when, tot)
			}
			return nil
		})
	}
	same("taken at the door", 0)
	half := paid / 2
	w.in(func(tx pgx.Tx) error {
		_, _, err := w.d.MoneyLog.RecordTx(ctx, tx, w.env.Tenant, moneylog.Entry{Direction: "in", Kind: "statement", Status: "settled", Channel: "bank",
			Reference: "stmt-1", AmountKobo: &half, Source: "upload", Description: "TRF FROM MUSA " + ref})
		return err
	})
	w.in(func(tx pgx.Tx) error {
		n, err := w.d.MatchRemittances(ctx, tx, w.env.Tenant)
		if n != 1 {
			t.Errorf("matched %d", n)
		}
		return err
	})
	same("half sent by transfer", 0)
	w.in(func(tx pgx.Tx) error {
		left, _, err := w.d.RemitCashTx(ctx, tx, w.env.Tenant, musa.ID, paid-half, "k-1", "user:ada")
		if left != 0 {
			t.Errorf("%d left owing", left)
		}
		return err
	})
	same("the rest handed over", 0)

	// The books: they balance, and sales are the customer's money once.
	var book bytes.Buffer
	w.in(func(tx pgx.Tx) error { return moneyreport.ExportJournal(ctx, tx, w.env.Tenant, from, to, &book) })
	rows, err := csv.NewReader(&book).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	t.Log(rows)
	col := map[string]int{}
	for i, h := range rows[0] {
		col[strings.ToLower(h)] = i
	}
	var debit, credit, sales float64
	for _, r := range rows[1:] {
		d, _ := strconv.ParseFloat(r[col["debit"]], 64)
		c, _ := strconv.ParseFloat(r[col["credit"]], 64)
		debit, credit = debit+d, credit+c
		if strings.Contains(strings.ToLower(r[col["account"]]), "sales") {
			sales += c - d
		}
	}
	if debit == 0 || debit != credit || int64(sales*100) != paid {
		t.Errorf("the books: debit %v, credit %v, sales %v, the customer paid %d", debit, credit, sales, paid)
	}
}
