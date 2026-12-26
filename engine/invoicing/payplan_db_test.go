package invoicing_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
)

// A payment's preview (docs/spec/app-finishing-touches.md, items 2 and 3):
// the tester's ispend paying ₦17,000 on ₦16,800, paid in full with ₦200
// kept as credit; two open invoices paid oldest first, the second in part;
// the ones chosen paid first; nothing for an amount of ₦0.
func TestPlanPayment(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	tenant := w.env.Tenant
	lagos, _ := time.LoadLocation("Africa/Lagos")
	day := func(n int) string { return time.Now().In(lagos).AddDate(0, 0, n).Format(time.DateOnly) }
	send := func(d invoicing.Draft) invoicing.Invoice {
		t.Helper()
		x := w.create(d)
		if _, err := w.inv.Send(ctx, tenant, x.Number, "user:ada", ""); err != nil {
			t.Fatal(err)
		}
		return x
	}
	plan := func(customer string, kobo int64, first ...uuid.UUID) invoicing.PaymentPlan {
		t.Helper()
		var p invoicing.PaymentPlan
		w.in(func(tx pgx.Tx) error {
			var err error
			p, err = w.inv.PlanPayment(ctx, tx, tenant, customer, kobo, first)
			return err
		})
		return p
	}

	ear := send(invoicing.Draft{Customer: invoicing.Customer{Name: "ispend", Email: "pay@ispend.test"}, Lines: []invoicing.Line{{Description: "Ear cleaner", Quantity: 1, UnitKobo: 1680000}}, DueOn: day(-7)})
	p := plan(ear.CustomerID(), 1700000)
	if len(p.Parts) != 1 || p.Parts[0].Number != ear.Number || p.Parts[0].Description != "Ear cleaner" || !p.Parts[0].Full || p.Parts[0].PaysKobo != 1680000 ||
		p.Parts[0].DaysLate != 7 || p.OwedKobo != 1680000 || p.LeftKobo != 0 || p.CreditKobo != 20000 || len(p.Open) != 0 {
		t.Errorf("ispend: %+v", p)
	}

	xen := invoicing.Customer{Name: "Xenos cloud technologies", Phone: "+2348030000001"}
	hosting := send(invoicing.Draft{Customer: xen, AmountKobo: 1200000, Description: "Cloud hosting", DueOn: day(-13)})
	domain := send(invoicing.Draft{Customer: xen, AmountKobo: 970000, Description: "Domain renewal", DueOn: day(5)})
	p = plan(hosting.CustomerID(), 1700000)
	if len(p.Parts) != 2 || p.Parts[0].Number != hosting.Number || !p.Parts[0].Full || p.Parts[1].Number != domain.Number || p.Parts[1].Full ||
		p.Parts[1].PaysKobo != 500000 || p.LeftKobo != 470000 || p.CreditKobo != 0 {
		t.Errorf("oldest first: %+v", p)
	}
	// Too little for the second: it stays open, to choose.
	p = plan(hosting.CustomerID(), 1000000)
	if len(p.Parts) != 1 || p.Parts[0].Full || len(p.Open) != 1 || p.Open[0].Number != domain.Number || p.LeftKobo != 1170000 {
		t.Errorf("part of the oldest: %+v", p)
	}
	// Chosen first: the domain, then the rest to hosting.
	p = plan(hosting.CustomerID(), 1700000, domain.ID)
	if len(p.Parts) != 2 || p.Parts[0].Number != domain.Number || !p.Parts[0].Full || p.Parts[1].PaysKobo != 730000 || p.LeftKobo != 470000 {
		t.Errorf("chosen first: %+v", p)
	}
	w.in(func(tx pgx.Tx) error {
		if _, err := w.inv.PlanPayment(ctx, tx, tenant, hosting.CustomerID(), 0, nil); err == nil {
			t.Error("₦0 planned")
		}
		return nil
	})
}
