package matching_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Money in that is not for an invoice, the phase 2 leftovers (docs/spec/
// money-in-not-for-an-invoice.md, "As built: phase 2 leftovers
// (server)"): who said it by name, a claim showing explained money near
// it, and a sale recorded from money undone when the money goes back.

// member makes a member of the business with a name.
func (w *world) member(name string) uuid.UUID {
	w.t.Helper()
	id := uuid.New()
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO users (id, email, name) VALUES ($1, $2, $3)`, id, id.String()+"@names.test", name); err != nil {
		w.t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'staff')`, w.env.Tenant, id); err != nil {
		w.t.Fatal(err)
	}
	return id
}

// Who said it, undid it and sent it back, by name: a member's name, never
// their email; Taskiem for itself; "A member" for anyone else.
func TestExplanationsByName(t *testing.T) {
	w := newWorld(t)
	bisi := w.member("  Bisi Ade ")
	nameless := w.member("")
	outsider := uuid.New()
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO users (id, email, name) VALUES ($1, 'out@names.test', 'Outsider')`, outsider); err != nil {
		t.Fatal(err)
	}
	w.heard("payment.received", map[string]any{"payment_id": "NAME-1", "amount_kobo": int64(3000000)})
	e := w.entryOf("NAME-1")
	x, err := w.m.Explain(ctx, w.env.Tenant, e, matching.Explain{Reason: matching.ReasonNotOurs, AmountKobo: 1000000}, bisi.String())
	if err != nil || x.ByName != "Bisi Ade" {
		t.Fatalf("explained: %+v %v", x, err)
	}
	y, err := w.m.Explain(ctx, w.env.Tenant, e, matching.Explain{Reason: matching.ReasonLoan, AmountKobo: 1000000}, nameless.String())
	if err != nil || y.ByName != matching.NameMember {
		t.Fatalf("nameless: %+v %v", y, err)
	}
	z, err := w.m.Explain(ctx, w.env.Tenant, e, matching.Explain{Reason: matching.ReasonOwnerMoney}, outsider.String())
	if err != nil || z.ByName != matching.NameMember {
		t.Fatalf("not a member: %+v %v", z, err)
	}
	if _, err := w.m.UndoExplanation(ctx, w.env.Tenant, y.ID, "system:test"); err != nil {
		t.Fatal(err)
	}
	if _, err := w.m.SendBack(ctx, w.env.Tenant, x.ID, nil, "sent from my bank", bisi.String()); err != nil {
		t.Fatal(err)
	}
	var list []matching.Explanation
	w.in(func(tx pgx.Tx) error {
		var err error
		list, err = matching.ExplanationsOf(ctx, tx, w.env.Tenant, e)
		return err
	})
	if len(list) != 3 || list[0].ByName != "Bisi Ade" || list[0].SentBack == nil || list[0].SentBack.ByName != "Bisi Ade" ||
		list[1].UndoneByName != matching.NameTaskiem || list[2].ByName != matching.NameMember {
		t.Fatalf("names: %+v", list)
	}
	for _, c := range []struct{ actor, want string }{
		{"system:reversal", "Taskiem"}, {"workflow:" + uuid.NewString(), "A workflow"}, {"key:" + uuid.NewString(), "An API key"},
		{"user:ada", matching.NameMember}, {"", "Taskiem"},
	} {
		var got string
		w.in(func(tx pgx.Tx) error { got = matching.ActorName(ctx, tx, w.env.Tenant, c.actor); return nil })
		if got != c.want {
			t.Errorf("%q: %q, want %q", c.actor, got, c.want)
		}
	}
}

// A claim shows money someone explained of its amount from a day before
// the day paid to three after; not money of another amount, nor further
// off, nor explanations undone.
func TestExplainedNearAClaim(t *testing.T) {
	w := newWorld(t)
	bisi := w.member("Bisi")
	w.heard("payment.received", map[string]any{"payment_id": "FEES-1", "amount_kobo": int64(15000000)})
	w.heard("payment.received", map[string]any{"payment_id": "FEES-2", "amount_kobo": int64(9000000)})
	e1, e2 := w.entryOf("FEES-1"), w.entryOf("FEES-2")
	x1, err := w.m.Explain(ctx, w.env.Tenant, e1, matching.Explain{Reason: matching.ReasonOther, Words: "Donation"}, bisi.String())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.m.Explain(ctx, w.env.Tenant, e2, matching.Explain{Reason: matching.ReasonOther, Words: "Donation"}, bisi.String()); err != nil {
		t.Fatal(err)
	}
	var came time.Time
	w.in(func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT COALESCE(occurred_at, recorded_at) FROM money_entries WHERE id = $1`, e1).Scan(&came)
	})
	day := came.In(storefront.Lagos)
	near := func(kobo int64, d time.Time) []matching.ExplainedMoney {
		var list []matching.ExplainedMoney
		w.in(func(tx pgx.Tx) error {
			var err error
			list, err = matching.ExplainedNear(ctx, tx, w.env.Tenant, kobo, d.Format(time.DateOnly))
			return err
		})
		return list
	}
	if got := near(15000000, day); len(got) != 1 || got[0].ID != x1.ID || got[0].ByName != "Bisi" || got[0].WhatItWas != "Donation" ||
		got[0].Reference == "" || got[0].EntryAmountKobo == nil || *got[0].EntryAmountKobo != 15000000 {
		t.Fatalf("near: %+v", got)
	}
	if got := near(15000000, day.AddDate(0, 0, 1)); len(got) != 1 {
		t.Errorf("paid the day after it came: %+v", got)
	}
	if got := near(15000000, day.AddDate(0, 0, -3)); len(got) != 1 {
		t.Errorf("came three days after: %+v", got)
	}
	if got := near(15000000, day.AddDate(0, 0, -4)); len(got) != 0 {
		t.Errorf("four days after: %+v", got)
	}
	if got := near(15000000, day.AddDate(0, 0, 2)); len(got) != 0 {
		t.Errorf("two days before: %+v", got)
	}
	if got := near(12000000, day); len(got) != 0 {
		t.Errorf("another amount: %+v", got)
	}
	if _, err := w.m.UndoExplanation(ctx, w.env.Tenant, x1.ID, bisi.String()); err != nil {
		t.Fatal(err)
	}
	if got := near(15000000, day); len(got) != 0 {
		t.Errorf("undone: %+v", got)
	}
	if got := near(9000000, day); len(got) != 1 {
		t.Errorf("the other: %+v", got)
	}
}

// Money recorded as a sale that goes back to the payer: the explanation
// is undone with the reversal, and so is its sale.
func TestSaleFromMoneyReversed(t *testing.T) {
	w := newWorld(t)
	w.heard("payment.received", map[string]any{"payment_id": "SOLD-1", "amount_kobo": int64(2000000)})
	e := w.entryOf("SOLD-1")
	var x matching.Explanation
	w.in(func(tx pgx.Tx) error {
		var err error
		x, _, err = stock.SaleFromMoneyTx(ctx, tx, w.env.Tenant, e, stock.SaleIn{Key: "sold-1",
			Lines: []stock.SaleLine{{ItemID: "cake", Item: "Cake", Quantity: 4, PriceKobo: 500000}}}, "", "user:ada", time.Now())
		return err
	})
	if x.Sale == nil || x.AmountKobo != 2000000 {
		t.Fatalf("recorded: %+v", x)
	}
	w.heard("payment.returned", map[string]any{"payment_id": "SOLD-1", "reason": "other"})
	w.in(func(tx pgx.Tx) error {
		var err error
		x, err = matching.ExplanationOf(ctx, tx, w.env.Tenant, x.ID)
		return err
	})
	if x.UndoneAt == nil || x.UndoneBy != "system:reversal" || x.UndoneByName != matching.NameTaskiem || x.Sale.UndoneAt == nil {
		t.Fatalf("after the reversal: %+v %+v", x, x.Sale)
	}
}
