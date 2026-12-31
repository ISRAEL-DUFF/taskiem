package schools_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/schools"
)

// A payment answers one claim, of its own amount: a claim of another
// amount stays open, to find, and one answered by a payment since undone
// is open again.
func TestClaimsAnsweredByTheirAmount(t *testing.T) {
	w := newCashWorld(t)
	tn := w.env.Tenant
	claim := func(kobo int64) uuid.UUID {
		t.Helper()
		var c schools.Claim
		w.in(func(tx pgx.Tx) error {
			var err error
			c, err = w.s.RecordClaim(ctx, tx, tn, w.fam.ID, schools.ClaimIn{StudentID: w.a.ID, AmountKobo: kobo, PaidOn: w.s.Yesterday().Format("2006-01-02"), How: "transfer"}, "family")
			return err
		})
		return c.ID
	}
	is := func(when string, id uuid.UUID, want string) {
		t.Helper()
		w.in(func(tx pgx.Tx) error {
			c, err := w.s.Claim(ctx, tx, tn, id)
			if err == nil && (c.Status != want || (c.ResolvedAt == nil) != (want == "open")) {
				t.Errorf("%s: %+v, want %s", when, c, want)
			}
			return err
		})
	}
	first, twin, other := claim(3_000_000), claim(3_000_000), claim(4_500_000)
	// Money of another amount answers none of them.
	if _, err := w.post("GCA/001", 1_000_000, "cash", "user:ada"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []uuid.UUID{first, twin, other} {
		is("after another amount", id, "open")
	}
	// One payment of the amount answers one claim, the oldest.
	p, err := w.post("GCA/001", 3_000_000, "transfer", "user:ada")
	if err != nil {
		t.Fatal(err)
	}
	is("counted", first, "matched")
	is("its twin", twin, "open")
	is("the other", other, "open")
	// Undone, it is to find again.
	w.in(func(tx pgx.Tx) error {
		x, err := w.s.Invoices.Get(ctx, tx, tn, w.invA.ID.String())
		if err != nil {
			return err
		}
		for _, part := range x.Payments {
			if part.EntryID != nil && *part.EntryID == *p.Result.EntryID {
				_, err = w.s.Invoices.UndoPayment(ctx, tx, tn, x.Number, part.ID, "user:ada")
			}
		}
		return err
	})
	is("undone", first, "open")
	is("undone", twin, "open")
	// Money over what is owed: the claim is of the whole money, though the
	// invoice takes only a part of it.
	whole := claim(20_000_000)
	if _, err := w.post("GCA/001", 20_000_000, "transfer", "user:ada"); err != nil {
		t.Fatal(err)
	}
	is("more than was owed", whole, "matched")
	is("more than was owed", other, "open")
}

// A receipt that cannot go because the phone had too many messages is not
// kept as sent: it goes when tried again, once. The family that was sent
// one is told when it is voided; the family that was not is told nothing.
func TestReceiptsReachTheFamily(t *testing.T) {
	w := newCashWorld(t)
	tn := w.env.Tenant
	q := w.s.Invoices.Messages
	send := func(r schools.Receipt, again string) (sent schools.FamilySent) {
		t.Helper()
		w.in(func(tx pgx.Tx) error {
			var err error
			if again == "" {
				sent, err = w.s.SendReceipt(ctx, tx, tn, r, "workflow:x")
			} else {
				sent, err = w.s.SendReceiptAgain(ctx, tx, tn, r, again, "user:ada")
			}
			return err
		})
		return sent
	}
	undo := func(inv invoicing.Invoice, r schools.Receipt) {
		t.Helper()
		w.in(func(tx pgx.Tx) error {
			_, err := w.s.Invoices.UndoPayment(ctx, tx, tn, inv.Number, r.PartID, "user:ada")
			return err
		})
	}
	// What the family's phone was sent about receipts.
	texts := func() int { return w.count(`SELECT count(*) FROM school_family_messages WHERE purpose = 'receipt'`) }
	if _, err := w.post("GCA/001", 1_000_000, "cash", "user:ada"); err != nil {
		t.Fatal(err)
	}
	if _, err := w.post("GCA/002", 2_000_000, "cash", "user:ada"); err != nil {
		t.Fatal(err)
	}
	a := w.receipts(schools.ReceiptFilter{Student: &w.a.ID})[0]
	b := w.receipts(schools.ReceiptFilter{Student: &w.b.ID})[0]
	q.PerHour = 1
	if sent := send(a, ""); !sent.Nobody || !sent.Limited || texts() != 0 {
		t.Fatalf("over the hour's limit: %+v, %d kept", sent, texts())
	}
	q.PerHour = 50
	if sent := send(a, ""); sent.Nobody || sent.Limited || sent.Channels["sms"] != 1 || texts() != 1 {
		t.Fatalf("tried again: %+v, %d kept", sent, texts())
	}
	if send(a, ""); texts() != 1 {
		t.Fatalf("sent twice: %d", texts())
	}
	// At the school's word it goes again, once for a press; one never sent
	// goes as the workflow would send it.
	if send(a, "k1"); texts() != 2 {
		t.Fatalf("again: %d", texts())
	}
	if send(a, "k1"); texts() != 2 {
		t.Fatalf("the same press: %d", texts())
	}
	// Voided: told, once. The other child's receipt never went: nothing.
	undo(w.invA, a)
	if texts() != 3 {
		t.Fatalf("voided after it was sent: %d", texts())
	}
	undo(w.invB, b)
	if texts() != 3 {
		t.Fatalf("voided, never sent: %d", texts())
	}
	if got := schools.ReceiptVoidedText(schools.Receipt{Number: "RCT-2026T1-0001", AmountKobo: 1_000_000, Name: "Ebube Eze", InvoiceNumber: "INV-0001", VoidReason: "the payment was undone"}, 11_800_000); got != "Receipt RCT-2026T1-0001, ₦10,000 for Ebube Eze, no longer counts: the payment was undone. ₦118,000 is now left to pay on invoice INV-0001. Ask the school if this is not right." {
		t.Errorf("words: %s", got)
	}
	if err := w.try(func(tx pgx.Tx) error {
		_, err := w.s.SendReceiptAgain(ctx, tx, tn, w.receipts(schools.ReceiptFilter{Student: &w.a.ID})[0], "k2", "user:ada")
		return err
	}); err == nil || !strings.Contains(err.Error(), "voided") {
		t.Errorf("a voided receipt sent again: %v", err)
	}
}
