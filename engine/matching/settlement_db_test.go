package matching_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
)

// bankLine is money in on the bank's statement, looked at by matching.
func (w *world) bankLine(ref, words string, kobo int64) uuid.UUID {
	w.t.Helper()
	at := time.Now()
	id, _, err := w.log.Record(ctx, w.env.Tenant, moneylog.Entry{Direction: "in", Kind: "statement", Status: "settled", Channel: "statement/GTBank", Reference: ref,
		AmountKobo: &kobo, OccurredAt: &at, Description: words, Source: "upload"})
	if err != nil {
		w.t.Fatal(err)
	}
	w.tick()
	return id
}

func (w *world) sold(connector, ref string, kobo int64) {
	w.t.Helper()
	at := time.Now().Add(-time.Hour)
	if _, _, err := w.log.Record(ctx, w.env.Tenant, moneylog.Entry{Direction: "in", Kind: "pos_sale", Status: "settled", Channel: connector + "/shop", Reference: ref,
		AmountKobo: &kobo, OccurredAt: &at, Source: "event", Event: "pos.sale.approved", Terminal: "T-1"}); err != nil {
		w.t.Fatal(err)
	}
	w.tick()
}

// said are the reasons standing on an entry.
func (w *world) said(entry uuid.UUID) []string {
	var out []string
	for _, x := range w.explanations(entry) {
		if x.UndoneAt == nil {
			out = append(out, x.Reason)
		}
	}
	return out
}

func one(got []string, want string) bool { return len(got) == 1 && got[0] == want }

// A business whose terminal is not connected has the payout as its only
// record of its sales: it may not be marked as counted already, and the
// words "POS settlement" stay income.
func TestSettlementNeedsSales(t *testing.T) {
	w := newWorld(t)
	e := w.bankLine("B-1", "POS SETTLEMENT", 5000000)
	if _, err := w.explain(e, matching.Explain{Reason: matching.ReasonSettlement}); refused(err) != "no_sales" {
		t.Fatalf("with no sales in the log: %v", err)
	}
	x, err := w.explain(e, matching.Explain{Reason: matching.ReasonOther, Words: "POS settlement"})
	if err != nil || x.Reason != matching.ReasonOther {
		t.Fatalf("other income: %+v %v", x, err)
	}
	w.in(func(tx pgx.Tx) error {
		list, err := matching.ReasonsFor(ctx, tx, w.env.Tenant)
		for _, r := range list {
			if r.Reason == matching.ReasonSettlement {
				t.Error("a payout of sales is offered to a business with none")
			}
		}
		return err
	})
	// The bank statement's own lines are never the sales.
	w.bankLine("B-2", "TRF FROM ADA", 9000000)
	if _, err := w.explain(w.bankLine("B-3", "POS SETTLEMENT", 100000), matching.Explain{Reason: matching.ReasonSettlement}); refused(err) != "no_sales" {
		t.Errorf("a statement's line taken as a sale: %v", err)
	}
}

// Sales cover payouts once: what one payout took, the next cannot.
func TestSettlementRoom(t *testing.T) {
	w := newWorld(t)
	w.sold("moniepoint_pos", "S-1", 5000000)
	if _, err := w.explain(w.bankLine("B-1", "POS SETTLEMENT", 3000000), matching.Explain{Reason: matching.ReasonSettlement}); err != nil {
		t.Fatal(err)
	}
	second := w.bankLine("B-2", "POS SETTLEMENT", 2500000)
	if _, err := w.explain(second, matching.Explain{Reason: matching.ReasonSettlement}); refused(err) != "more_than_sales" {
		t.Fatalf("more than is left: %v", err)
	}
	// What is left of the sales, then what the rest was.
	if _, err := w.explain(second, matching.Explain{Reason: matching.ReasonSettlement, AmountKobo: 2000000}); err != nil {
		t.Fatal(err)
	}
	// Typed in the business's own words, with the sales in the log, it is
	// a payout of them; past the sales, it stays other income.
	w.sold("moniepoint_pos", "S-2", 1000000)
	x, err := w.explain(w.bankLine("B-3", "NIP", 1000000), matching.Explain{Reason: matching.ReasonOther, Words: "POS settlement"})
	if err != nil || x.Reason != matching.ReasonSettlement || x.Note != "POS settlement" {
		t.Fatalf("words that mean a payout: %+v %v", x, err)
	}
	if x, err = w.explain(w.bankLine("B-4", "NIP", 1000000), matching.Explain{Reason: matching.ReasonOther, Words: "POS settlement"}); err != nil || x.Reason != matching.ReasonOther {
		t.Fatalf("past the sales: %+v %v", x, err)
	}
}

// Taskiem marks a statement's line itself only when it names a payment
// company nobody banks with and says it is a payout; else it offers, or
// says nothing.
func TestSettlementRecognised(t *testing.T) {
	w := newWorld(t)
	w.sold("paystack", "P-1", 5000000)
	w.sold("opay_business", "O-1", 5000000)
	if e := w.bankLine("B-1", "NIP/PAYSTACK/Settlement TKM", 1000000); !one(w.said(e), matching.ReasonSettlement) {
		t.Errorf("a Paystack settlement: %v", w.said(e))
	}
	for ref, words := range map[string]string{"B-2": "PAYSTACK PAYMENTS LTD", "B-3": "OPAY SETTLEMENT"} {
		e := w.bankLine(ref, words, 1000000)
		if got := w.suggested(e); len(w.said(e)) != 0 || got == nil || got.Reason != matching.ReasonSettlement {
			t.Errorf("%s: said %v, offered %+v", words, w.said(e), got)
		}
	}
	for ref, words := range map[string]string{"B-4": "TRF FROM ADA OPAY", "B-5": "FLUTTERWAVE SETTLEMENT", "B-6": "SETTLEMENT OF DEBT"} {
		e := w.bankLine(ref, words, 1000000)
		if got := w.suggested(e); len(w.said(e)) != 0 || got != nil && got.Reason == matching.ReasonSettlement {
			t.Errorf("%s: said %v, offered %+v", words, w.said(e), got)
		}
	}
	// More than the sales: not a payout of them.
	if e := w.bankLine("B-7", "PAYSTACK SETTLEMENT", 90000000); len(w.said(e)) != 0 {
		t.Errorf("a payout of more than was sold: %v", w.said(e))
	}
}

// What was marked "POS settlement" as other income before is asked about
// once, and never changed on its own.
func TestCountedTwiceReviewed(t *testing.T) {
	for _, payouts := range []bool{true, false} {
		w := newWorld(t)
		e := w.bankLine("B-1", "NIP", 3000000)
		if _, err := w.explain(e, matching.Explain{Reason: matching.ReasonOther, Words: "POS settlement"}); err != nil {
			t.Fatal(err)
		}
		found := func() (out *matching.CountedTwice) {
			w.in(func(tx pgx.Tx) error {
				var err error
				out, err = matching.CountedTwiceTx(ctx, tx, w.env.Tenant)
				return err
			})
			return out
		}
		if got := found(); got != nil {
			t.Fatalf("with no sales in the log: %+v", got)
		}
		w.sold("moniepoint_pos", "S-1", 4000000)
		if got := found(); got == nil || got.Count != 1 || got.AmountKobo != 3000000 || !one(got.Words, "POS settlement") {
			t.Fatalf("to ask about: %+v", got)
		}
		if !one(w.said(e), matching.ReasonOther) {
			t.Fatal("changed before anyone answered")
		}
		w.in(func(tx pgx.Tx) error {
			_, err := matching.ReviewCountedTwiceTx(ctx, tx, w.env.Tenant, payouts, "user:ada", time.Now())
			return err
		})
		want := matching.ReasonOther
		if payouts {
			want = matching.ReasonSettlement
		}
		if !one(w.said(e), want) {
			t.Errorf("answered %v: %v", payouts, w.said(e))
		}
		if got := found(); got != nil {
			t.Errorf("asked again: %+v", got)
		}
	}
}

// Of many payouts marked as other income, each is a payout only of the
// sales before it, on another channel, that no other took.
func TestCountedTwiceOfMany(t *testing.T) {
	w := newWorld(t)
	at := func(days int) *time.Time { a := time.Now().Add(-time.Duration(days) * 24 * time.Hour); return &a }
	record := func(e moneylog.Entry) uuid.UUID {
		id, _, err := w.log.Record(ctx, w.env.Tenant, e)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	kobo := func(n int64) *int64 { return &n }
	var lines []uuid.UUID
	for i, l := range []struct {
		days int
		kobo int64
	}{{30, 100}, {20, 300}, {10, 700}, {1, 500}} { // sold by then: 0, 400, 400, 1000
		lines = append(lines, record(moneylog.Entry{Direction: "in", Kind: "statement", Status: "settled", Channel: "statement/GTBank", Reference: string(rune('a' + i)), AmountKobo: kobo(l.kobo), OccurredAt: at(l.days), Source: "upload"}))
	}
	w.tick()
	for _, l := range lines {
		if _, err := w.explain(l, matching.Explain{Reason: matching.ReasonOther, Words: "POS settlement"}); err != nil {
			t.Fatal(err)
		}
	}
	for ref, s := range map[string]struct {
		days int
		kobo int64
	}{"S1": {25, 400}, "S2": {5, 600}} {
		record(moneylog.Entry{Direction: "in", Kind: "pos_sale", Status: "settled", Channel: "moniepoint_pos/shop", Reference: ref, AmountKobo: kobo(s.kobo), OccurredAt: at(s.days), Source: "event", Event: "pos.sale.settled"})
	}
	w.in(func(tx pgx.Tx) error {
		got, err := matching.CountedTwiceTx(ctx, tx, w.env.Tenant)
		if err == nil && (got == nil || got.Count != 2 || got.AmountKobo != 800) {
			t.Errorf("%+v", got)
		}
		return err
	})
}

// A sale on a terminal and money not in naira, marked in the same words, are
// not asked about; and one whose money went back since does not stop the
// others.
func TestCountedTwiceSkipsWhatCannotBeAPayout(t *testing.T) {
	w := newWorld(t)
	other := matching.Explain{Reason: matching.ReasonOther, Words: "POS settlement"}
	at := time.Now()
	record := func(kind, currency, ref string, kobo int64) uuid.UUID {
		id, _, err := w.log.Record(ctx, w.env.Tenant, moneylog.Entry{Direction: "in", Kind: kind, Status: "settled", Channel: "moniepoint_pos/shop", Reference: ref, Currency: currency,
			AmountKobo: &kobo, OccurredAt: &at, Source: "event"})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	var marked []uuid.UUID
	for _, next := range []func() uuid.UUID{ // each marked before the next: a payment is a sale the later ones could be a payout of
		func() uuid.UUID { return record("pos_sale", "NGN", "S-0", 500000) },
		func() uuid.UUID { return record("payment", "USD", "D-0", 500000) },
		func() uuid.UUID { return w.bankLine("B-1", "NIP", 1000000) },
		func() uuid.UUID { return w.paid("BACK", 3000000, "", "") },
	} {
		e := next()
		w.tick()
		if _, err := w.explain(e, other); err != nil {
			t.Fatal(err)
		}
		marked = append(marked, e)
	}
	w.sold("paystack", "P-1", 9000000)
	answer := func(want int) {
		t.Helper()
		w.in(func(tx pgx.Tx) error {
			got, err := matching.CountedTwiceTx(ctx, tx, w.env.Tenant)
			if err != nil || got == nil || got.Count != 2 || got.AmountKobo != 4000000 {
				t.Errorf("asked about %+v %v", got, err)
			}
			done, err := matching.ReviewCountedTwiceTx(ctx, tx, w.env.Tenant, true, "user:ada", time.Now())
			if done.Count != want {
				t.Errorf("%d put right, want %d", done.Count, want)
			}
			return err
		})
	}
	// One's money goes back, before matching looks at it.
	if _, err := w.log.RecordEvent(ctx, w.env.Tenant, "prod", "paystack", "main", "payment.returned", map[string]any{"payment_id": "BACK", "reason": "other"}); err != nil {
		t.Fatal(err)
	}
	answer(1)
	if !one(w.said(marked[3]), matching.ReasonOther) || !one(w.said(marked[2]), matching.ReasonSettlement) || !one(w.said(marked[0]), matching.ReasonOther) {
		t.Errorf("said %v %v %v", w.said(marked[2]), w.said(marked[3]), w.said(marked[0]))
	}
}

// A payer's rule in words like "POS settlement", made before the log had
// the sales, marks the next one a payout of them, as a person's own words
// would, up to what was sold.
func TestRuleInWordsForASettlement(t *testing.T) {
	w := newWorld(t)
	first := w.paid("R-1", 1000000, "MONIEPOINT MFB", "2223334445")
	w.in(func(tx pgx.Tx) error {
		x := matching.Explain{Reason: matching.ReasonOther, Words: "POS settlement", Note: "Lekki"}
		if _, err := matching.ExplainTx(ctx, tx, w.env.Tenant, first, x, "user:owner", time.Now()); err != nil {
			return err
		}
		_, err := w.m.MakeRuleTx(ctx, tx, w.env.Tenant, first, x, "user:owner", time.Now())
		return err
	})
	if e := w.paid("R-2", 600000, "MONIEPOINT MFB", "2223334445"); !one(w.said(e), matching.ReasonOther) {
		t.Errorf("with no sales in the log: %v", w.said(e))
	}
	w.sold("moniepoint_pos", "S-1", 2000000)
	got := w.explanations(w.paid("R-3", 700000, "MONIEPOINT MFB", "2223334445"))
	if len(got) != 1 || got[0].Reason != matching.ReasonSettlement || got[0].Words != "" || got[0].Note != "POS settlement: Lekki" || got[0].RuleID == nil {
		t.Errorf("with the sales: %+v", got)
	}
	if e := w.paid("R-4", 9000000, "MONIEPOINT MFB", "2223334445"); !one(w.said(e), matching.ReasonOther) {
		t.Errorf("past the sales: %v", w.said(e))
	}
}
