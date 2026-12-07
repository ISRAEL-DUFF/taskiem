package matching_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
)

// Money in that is not for an invoice (docs/spec/
// money-in-not-for-an-invoice.md, phase 1).

// entryOf is the settled money-in entry with a reference.
func (w *world) entryOf(ref string) uuid.UUID {
	w.t.Helper()
	var id uuid.UUID
	w.in(func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT id FROM money_entries WHERE reference = $1 AND direction = 'in' AND status = 'settled' ORDER BY recorded_at LIMIT 1`, ref).Scan(&id)
	})
	return id
}

func (w *world) state(entry uuid.UUID) (state string, left int64) {
	w.t.Helper()
	w.in(func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT COALESCE((SELECT state FROM money_match_state WHERE entry_id = $1), ''), COALESCE(taskiem_money_entry_left($1), 0)`, entry).Scan(&state, &left)
	})
	return state, left
}

func (w *world) explain(entry uuid.UUID, x matching.Explain) (matching.Explanation, error) {
	w.t.Helper()
	return w.m.Explain(ctx, w.env.Tenant, entry, x, "user:ada")
}

func refused(err error) string {
	var r *matching.Refusal
	if errors.As(err, &r) {
		return r.Code
	}
	return ""
}

// A payment explained in part then whole, with Other's words kept as quick
// choices (most used first), each refusal, and undo.
func TestExplainWholeAndPart(t *testing.T) {
	w := newWorld(t)
	w.heard("payment.received", map[string]any{"payment_id": "OWN-1", "amount_kobo": int64(10000000)})
	e := w.entryOf("OWN-1")
	if s, left := w.state(e); s != "unmatched" || left != 10000000 {
		t.Fatalf("before: %s %d", s, left)
	}

	// Refused: bad words, too much.
	if _, err := w.explain(e, matching.Explain{Reason: "gift"}); !errors.Is(err, invoicing.ErrInvalid) {
		t.Errorf("an unknown reason: %v", err)
	}
	if _, err := w.explain(e, matching.Explain{Reason: matching.ReasonOther}); !errors.Is(err, invoicing.ErrInvalid) {
		t.Errorf("Other with no words: %v", err)
	}
	if _, err := w.explain(e, matching.Explain{Reason: matching.ReasonLoan, Words: "x"}); !errors.Is(err, invoicing.ErrInvalid) {
		t.Errorf("words on a loan: %v", err)
	}
	if _, err := w.explain(e, matching.Explain{Reason: matching.ReasonLoan, AmountKobo: 10000001}); refused(err) != "too_much" {
		t.Errorf("more than the payment: %v", err)
	}
	if _, err := w.explain(uuid.New(), matching.Explain{Reason: matching.ReasonLoan}); !errors.Is(err, invoicing.ErrNotFound) {
		t.Errorf("no such payment: %v", err)
	}

	// Part: ₦40,000 a loan.
	loan, err := w.explain(e, matching.Explain{Reason: matching.ReasonLoan, AmountKobo: 4000000, Note: "  From   Mama Bisi "})
	if err != nil || loan.AmountKobo != 4000000 || loan.Note != "From Mama Bisi" || loan.WhatItWas != "A loan: From Mama Bisi" || loan.Account != matching.AccountLoans {
		t.Fatalf("loan: %v %+v", err, loan)
	}
	if s, left := w.state(e); s != "unmatched" || left != 6000000 {
		t.Errorf("after part: %s %d", s, left)
	}
	if u := w.unmatched(); len(u) != 1 || *u[0].LeftKobo != 6000000 || u[0].CouldBeOwed {
		t.Errorf("To match after part: %+v", u)
	}
	if _, err := w.explain(e, matching.Explain{Reason: matching.ReasonSale, AmountKobo: 6000001}); refused(err) != "too_much" {
		t.Errorf("more than is left: %v", err)
	}
	// The rest: Other, in the business's words.
	other, err := w.explain(e, matching.Explain{Reason: matching.ReasonOther, Words: "POS settlement"})
	if err != nil || other.AmountKobo != 6000000 || other.WhatItWas != "POS settlement" || other.Account != matching.AccountOtherIncome {
		t.Fatalf("other: %v %+v", err, other)
	}
	if s, left := w.state(e); s != "explained" || left != 0 {
		t.Errorf("after whole: %s %d", s, left)
	}
	if u := w.unmatched(); len(u) != 0 {
		t.Errorf("still in To match: %+v", u)
	}
	if _, err := w.explain(e, matching.Explain{Reason: matching.ReasonLoan}); refused(err) != "nothing_left" {
		t.Errorf("nothing left: %v", err)
	}

	// Quick choices: the most used first, folded.
	for i, words := range []string{"Grant from LSETF", "pos   SETTLEMENT", "POS settlement"} {
		w.heard("payment.received", map[string]any{"payment_id": "W-" + string(rune('A'+i)), "amount_kobo": int64(100000)})
		if _, err := w.explain(w.entryOf("W-"+string(rune('A'+i))), matching.Explain{Reason: matching.ReasonOther, Words: words}); err != nil {
			t.Fatal(err)
		}
	}
	var quick []matching.Words
	w.in(func(tx pgx.Tx) error {
		var err error
		quick, err = matching.QuickWords(ctx, tx, w.env.Tenant, 0)
		return err
	})
	if len(quick) != 2 || quick[0].Words != "POS settlement" || quick[0].Uses != 3 || quick[1].Words != "Grant from LSETF" {
		t.Errorf("quick choices: %+v", quick)
	}

	// Undo: the money is back in To match; once.
	x, err := w.m.UndoExplanation(ctx, w.env.Tenant, other.ID, "user:bisi")
	if err != nil || x.UndoneAt == nil || x.UndoneBy != "user:bisi" {
		t.Fatalf("undo: %v %+v", err, x)
	}
	if s, left := w.state(e); s != "unmatched" || left != 6000000 {
		t.Errorf("after undo: %s %d", s, left)
	}
	if _, err := w.m.UndoExplanation(ctx, w.env.Tenant, other.ID, "user:bisi"); refused(err) != "undone" {
		t.Errorf("undone twice: %v", err)
	}
	var list []matching.Explanation
	w.in(func(tx pgx.Tx) error {
		var err error
		list, err = matching.ExplanationsOf(ctx, tx, w.env.Tenant, e)
		return err
	})
	if len(list) != 2 || list[0].UndoneAt != nil || list[1].UndoneAt == nil {
		t.Errorf("both stay in the record: %+v", list)
	}
	// The table refuses a change.
	if err := tryExec(w, `UPDATE money_entry_reasons SET note = 'changed' WHERE id = '`+loan.ID.String()+`'`); err == nil {
		t.Error("an explanation was changed")
	}
}

// tryExec runs one statement in the tenant's scope and says how it went.
func tryExec(w *world, q string) error {
	var out error
	w.in(func(tx pgx.Tx) error {
		_, out = tx.Exec(ctx, "SAVEPOINT s")
		if out != nil {
			return out
		}
		if _, out = tx.Exec(ctx, q); out != nil {
			_, err := tx.Exec(ctx, "ROLLBACK TO SAVEPOINT s")
			return err
		}
		return nil
	})
	return out
}

// Explaining money with a suggestion closes the suggestion; undoing it
// offers the suggestion again.
func TestExplainClosesAndUndoReopensSuggestions(t *testing.T) {
	w := newWorld(t)
	x := w.invoice("Ada Obi", 2500000)
	w.heard("payment.received", map[string]any{"payment_id": "SUG-1", "amount_kobo": int64(2500000)})
	e := w.entryOf("SUG-1")
	if len(w.open()) != 1 || w.open()[0].Number != x.Number {
		t.Fatalf("suggested: %+v", w.open())
	}
	ex, err := w.explain(e, matching.Explain{Reason: matching.ReasonOwnerMoney})
	if err != nil {
		t.Fatal(err)
	}
	if s, _ := w.state(e); s != "explained" || len(w.open()) != 0 {
		t.Errorf("after: %s, open %+v", s, w.open())
	}
	// Matching never takes explained money.
	if _, err := w.m.Match(ctx, w.env.Tenant, e, x.Number, "user:ada"); err == nil {
		t.Error("explained money was matched")
	}
	if _, err := w.m.UndoExplanation(ctx, w.env.Tenant, ex.ID, "user:ada"); err != nil {
		t.Fatal(err)
	}
	if s, _ := w.state(e); s != "suggested" || len(w.open()) != 1 {
		t.Errorf("after undo: %s, open %+v", s, w.open())
	}
}

// The database refuses explanations and matches that add up to more than
// the payment, however they come: two people at once never count more.
func TestExplainNeverMoreThanThePayment(t *testing.T) {
	w := newWorld(t)
	x := w.invoice("Ada Obi", 2500000)
	w.heard("payment.received", map[string]any{"payment_id": "RACE-1", "amount_kobo": int64(2500000)})
	e := w.entryOf("RACE-1")
	// Past the engine: the table's own check.
	if err := tryExec(w, `INSERT INTO money_entry_reasons (id, tenant_id, entry_id, reason, amount_kobo, how, by)
		VALUES (gen_random_uuid(), '`+w.env.Tenant.String()+`', '`+e.String()+`', 'loan', 2500001, 'person', 'user:ada')`); err == nil {
		t.Error("the database took more than the payment")
	}
	var wg sync.WaitGroup
	errs := make([]error, 2)
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, errs[0] = w.m.Explain(ctx, w.env.Tenant, e, matching.Explain{Reason: matching.ReasonLoan}, "user:ada")
	}()
	go func() {
		defer wg.Done()
		_, errs[1] = w.m.Match(ctx, w.env.Tenant, e, x.Number, "user:bisi")
	}()
	wg.Wait()
	_, left := w.state(e)
	var counted int64
	w.in(func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT taskiem_money_entry_counted($1)`, e).Scan(&counted)
	})
	if counted != 2500000 || left != 0 || (errs[0] == nil) == (errs[1] == nil) {
		t.Errorf("counted %d, left %d, errors %v", counted, left, errs)
	}
}

// A split: part for an invoice, the rest the owner's money, in one go.
func TestSplitWithTheRestExplained(t *testing.T) {
	w := newWorld(t)
	x := w.invoice("Ada Obi", 6000000)
	w.heard("payment.received", map[string]any{"payment_id": "SPLIT-1", "amount_kobo": int64(10000000)})
	e := w.entryOf("SPLIT-1")
	s, err := w.m.MatchWithRest(ctx, w.env.Tenant, e, []matching.Part{{Invoice: x.Number, AmountKobo: 6000000}}, matching.Explain{Reason: matching.ReasonOwnerMoney}, "user:ada")
	if err != nil || s.Rest == nil || s.Rest.AmountKobo != 4000000 || s.LeftKobo != 0 {
		t.Fatalf("split: %v %+v", err, s)
	}
	if st, left := w.state(e); st != "explained" || left != 0 || w.read(x.Number).Status != "paid" {
		t.Errorf("after: %s %d %s", st, left, w.read(x.Number).Status)
	}

	// Confirming a suggestion: the invoice takes what is due, the rest is
	// explained.
	y := w.invoice("Bola Ade", 3000000)
	// The reference names the invoice: suggested.
	w.heard("payment.received", map[string]any{"payment_id": "SPLIT3-" + y.Number, "amount_kobo": int64(5000000)})
	var sug *matching.Waiting
	for _, o := range w.open() {
		if o.EntryID == w.entryOf("SPLIT3-"+y.Number) && o.Number == y.Number {
			sug = &o
		}
	}
	if sug == nil {
		t.Fatalf("no suggestion for SPLIT-3: %+v", w.open())
	}
	s, err = w.m.ConfirmWithRest(ctx, w.env.Tenant, sug.ID, nil, matching.Explain{Reason: matching.ReasonLoan, Note: "Bola's loan"}, "user:ada")
	if err != nil || s.Rest == nil || s.Rest.AmountKobo != 2000000 {
		t.Fatalf("confirm with rest: %v %+v", err, s)
	}
	// Nothing left for a rest: refused, nothing counted.
	w.heard("payment.received", map[string]any{"payment_id": "SPLIT-4", "amount_kobo": int64(500000)})
	z := w.invoice("Chidi Obi", 500000)
	if _, err := w.m.MatchWithRest(ctx, w.env.Tenant, w.entryOf("SPLIT-4"), []matching.Part{{Invoice: z.Number, AmountKobo: 500000}}, matching.Explain{Reason: matching.ReasonLoan}, "user:ada"); refused(err) != "nothing_left" {
		t.Errorf("a rest of nothing: %v", err)
	}
	if w.read(z.Number).PaidKobo != 0 {
		t.Error("the part counted although the rest was refused")
	}
}

// Money that went back undoes what was said of it, and is never offered;
// money that went back cannot be explained.
func TestExplainedThenReversed(t *testing.T) {
	w := newWorld(t)
	w.heard("payment.received", map[string]any{"payment_id": "BACK-1", "amount_kobo": int64(2500000)})
	e := w.entryOf("BACK-1")
	ex, err := w.explain(e, matching.Explain{Reason: matching.ReasonSale})
	if err != nil {
		t.Fatal(err)
	}
	w.heard("payment.returned", map[string]any{"payment_id": "BACK-1", "reason": "other"})
	var got matching.Explanation
	w.in(func(tx pgx.Tx) error {
		var err error
		got, err = matching.ExplanationOf(ctx, tx, w.env.Tenant, ex.ID)
		return err
	})
	if got.UndoneAt == nil || got.UndoneBy != "system:reversal" {
		t.Errorf("not undone with the reversal: %+v", got)
	}
	if s, left := w.state(e); left != 0 || s != "matched" || len(w.unmatched()) != 0 {
		t.Errorf("after: %s %d %+v", s, left, w.unmatched())
	}
	if _, err := w.explain(e, matching.Explain{Reason: matching.ReasonLoan}); refused(err) != "reversed" {
		t.Errorf("explaining money that went back: %v", err)
	}
	// Refunded in part: what is left goes back to To match.
	w.heard("payment.received", map[string]any{"payment_id": "BACK-2", "amount_kobo": int64(2500000)})
	e2 := w.entryOf("BACK-2")
	if _, err := w.explain(e2, matching.Explain{Reason: matching.ReasonOwnerMoney}); err != nil {
		t.Fatal(err)
	}
	w.heard("refund.processed", map[string]any{"payment_id": "BACK-2", "refund_id": "RB2", "amount_kobo": int64(1000000)})
	if s, left := w.state(e2); left != 1500000 || s != "unmatched" {
		t.Errorf("refunded in part: %s %d", s, left)
	}
}

// A customer's credit, money not yet settled, and money going out are
// never explained; nor money paid into a student's own account (the
// school's fees path: matched exactly, or the student's credit).
func TestExplainRefusals(t *testing.T) {
	w := newWorld(t)
	c := invoicing.Customer{Name: "Ada Obi", Phone: "+2348031234567", Key: "student:1"}
	w.register(c, "9900000001", "CUS_ADA")
	id := w.credit(moneylog.Entry{Reference: "CUS_ADA", AccountNumber: "9900000001", AmountKobo: kobo(500000)})
	if _, err := w.explain(id, matching.Explain{Reason: matching.ReasonOther, Words: "fees"}); refused(err) != "customer_credit" {
		t.Errorf("a student's credit: %v", err)
	}
	out, _, err := w.log.Record(ctx, w.env.Tenant, moneylog.Entry{Direction: "out", Kind: "payout", Status: "settled", Channel: "paystack/main", Reference: "PO-1",
		AmountKobo: kobo(500000), Source: "event", Event: "transfer.success"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.explain(out, matching.Explain{Reason: matching.ReasonLoan}); refused(err) != "not_money_in" {
		t.Errorf("money out: %v", err)
	}
	pending, _, err := w.log.Record(ctx, w.env.Tenant, moneylog.Entry{Direction: "in", Kind: "payment", Status: "pending", Channel: "paystack/main", Reference: "PEN-1",
		AmountKobo: kobo(500000), Source: "event", Event: "payment.pending"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.explain(pending, matching.Explain{Reason: matching.ReasonLoan}); refused(err) != "not_settled" {
		t.Errorf("pending money: %v", err)
	}
}

// Not ours: to send back, listed until sent back by a payout (offered when
// one of the same amount followed) or a person's word; then it cannot be
// undone.
func TestToSendBack(t *testing.T) {
	w := newWorld(t)
	w.heard("payment.received", map[string]any{"payment_id": "MIS-1", "amount_kobo": int64(700000)})
	e := w.entryOf("MIS-1")
	ex, err := w.explain(e, matching.Explain{Reason: matching.ReasonNotOurs, Note: "Sent by mistake by Femi"})
	if err != nil {
		t.Fatal(err)
	}
	list := func() []matching.ToSendBack {
		var out []matching.ToSendBack
		w.in(func(tx pgx.Tx) error {
			var err error
			out, err = matching.ToSendBackList(ctx, tx, w.env.Tenant, 0)
			return err
		})
		return out
	}
	if l := list(); len(l) != 1 || l[0].ID != ex.ID || l[0].AmountKobo != 700000 || l[0].Offered != nil {
		t.Fatalf("to send back: %+v", l)
	}
	payout, _, err := w.log.Record(ctx, w.env.Tenant, moneylog.Entry{Direction: "out", Kind: "payout", Status: "settled", Channel: "paystack/main", Reference: "PO-MIS",
		AmountKobo: kobo(700000), Source: "event", Event: "transfer.success", OccurredAt: ptr(time.Now().Add(time.Hour))})
	if err != nil {
		t.Fatal(err)
	}
	if l := list(); len(l) != 1 || l[0].Offered == nil || *l[0].Offered != payout {
		t.Fatalf("the payout offered: %+v", l)
	}
	// Only money that was not ours is sent back.
	w.heard("payment.received", map[string]any{"payment_id": "MIS-2", "amount_kobo": int64(100000)})
	loan, _ := w.explain(w.entryOf("MIS-2"), matching.Explain{Reason: matching.ReasonLoan})
	if _, err := w.m.SendBack(ctx, w.env.Tenant, loan.ID, nil, "sent", "user:ada"); refused(err) != "not_to_send_back" {
		t.Errorf("a loan sent back: %v", err)
	}
	if _, err := w.m.SendBack(ctx, w.env.Tenant, ex.ID, &e, "", "user:ada"); refused(err) != "not_a_payout" {
		t.Errorf("money in as the payout: %v", err)
	}
	got, err := w.m.SendBack(ctx, w.env.Tenant, ex.ID, &payout, "", "user:ada")
	if err != nil || got.SentBack == nil || got.SentBack.EntryID == nil || *got.SentBack.EntryID != payout {
		t.Fatalf("sent back: %v %+v", err, got)
	}
	if l := list(); len(l) != 0 {
		t.Errorf("still to send back: %+v", l)
	}
	if _, err := w.m.SendBack(ctx, w.env.Tenant, ex.ID, nil, "again", "user:ada"); refused(err) != "sent_back" {
		t.Errorf("sent back twice: %v", err)
	}
	if _, err := w.m.UndoExplanation(ctx, w.env.Tenant, ex.ID, "user:ada"); refused(err) != "sent_back" {
		t.Errorf("undone after sent back: %v", err)
	}
	// By a person's word.
	w.heard("payment.received", map[string]any{"payment_id": "MIS-3", "amount_kobo": int64(300000)})
	ex3, _ := w.explain(w.entryOf("MIS-3"), matching.Explain{Reason: matching.ReasonNotOurs})
	if got, err := w.m.SendBack(ctx, w.env.Tenant, ex3.ID, nil, "sent from my bank", "user:ada"); err != nil || got.SentBack.Note != "sent from my bank" {
		t.Errorf("by word: %v %+v", err, got)
	}
}

func ptr[T any](v T) *T { return &v }
