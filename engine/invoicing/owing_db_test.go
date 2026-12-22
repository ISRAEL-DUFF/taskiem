package invoicing_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
)

// Who owes you (docs/spec/app-finishing-touches.md, items 2 and 3): every
// customer with an open invoice is a debtor, whoever they are to it (the
// book's, an email's, a phone's); the late first, the latest first, then
// the rest biggest first; what they owe, on how many, how late, and due
// soon.
func TestDebtors(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	tenant := w.env.Tenant
	day := func(n int) string {
		lagos, _ := time.LoadLocation("Africa/Lagos")
		return time.Now().In(lagos).AddDate(0, 0, n).Format(time.DateOnly)
	}
	// A notebook debt, 38 days late.
	var sule invoicing.BookCustomer
	w.in(func(tx pgx.Tx) error {
		var err error
		if sule, err = w.inv.NewBookCustomer(ctx, tx, tenant, "Suleiman", "", "user:owner"); err != nil {
			return err
		}
		_, err = w.inv.RecordCredit(ctx, tx, tenant, "", sule, invoicing.CreditDraft{AmountKobo: 650000, Description: "Rice", DueOn: day(-38)}, "user:owner")
		return err
	})
	// An invoice sent to an email only (the tester's ispend), due in two days.
	send := func(d invoicing.Draft) invoicing.Invoice {
		t.Helper()
		x := w.create(d)
		if _, err := w.inv.Send(ctx, tenant, x.Number, "user:ada", ""); err != nil {
			t.Fatal(err)
		}
		return x
	}
	ispend := send(invoicing.Draft{Customer: invoicing.Customer{Name: "ispend", Email: "pay@ispend.test"}, AmountKobo: 1680000, Description: "Ear cleaner", DueOn: day(2)})
	// Two invoices sent to a phone, the bigger debt, not late.
	xen := invoicing.Customer{Name: "Xenos cloud technologies", Phone: "+2348030000001"}
	send(invoicing.Draft{Customer: xen, AmountKobo: 1200000, Description: "Hosting", DueOn: day(10)})
	send(invoicing.Draft{Customer: xen, AmountKobo: 970000, Description: "Domain", DueOn: day(20)})
	// A draft owes nothing yet.
	w.create(invoicing.Draft{Customer: invoicing.Customer{Name: "Not sent", Phone: "+2348030000009"}, AmountKobo: 500})

	var list []invoicing.Debtor
	var total int64
	w.in(func(tx pgx.Tx) error {
		var err error
		list, total, err = w.inv.Debtors(ctx, tx, tenant)
		return err
	})
	if total != 650000+1680000+2170000 || len(list) != 3 {
		t.Fatalf("total %d, %d debtors: %+v", total, len(list), list)
	}
	s, x, i := list[0], list[1], list[2]
	if s.Name != "Suleiman" || s.Book != sule.Key || s.OwedKobo != 650000 || s.Open != 1 || s.DaysLate != 38 || s.DueSoon {
		t.Errorf("late first: %+v", s)
	}
	if x.Name != "Xenos cloud technologies" || x.OwedKobo != 2170000 || x.Open != 2 || x.DaysLate != 0 || x.DueSoon || x.Phone != xen.Phone || x.Book != "" {
		t.Errorf("then the biggest: %+v", x)
	}
	if i.Name != "ispend" || i.Email != "pay@ispend.test" || i.OwedKobo != 1680000 || !i.DueSoon || i.CustomerID != ispend.CustomerID() {
		t.Errorf("an email's, due soon: %+v", i)
	}
}
