package invoicing_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
)

// Finding a customer by what is typed (docs/spec/app-finishing-touches.md,
// items 2 and 3): the book's customers and the customers of invoices sent
// to a phone or only an email, each with what they owe; a name typed as it
// is answered exact, one typed longer or shorter offered to be chosen
// ("Did you mean…?"); the tester's ispend, sent an invoice by email, found
// (the old lookup knew only the phones').
func TestSearchCustomers(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	tenant := w.env.Tenant
	var xenos invoicing.BookCustomer
	w.in(func(tx pgx.Tx) error {
		var err error
		if xenos, err = w.inv.NewBookCustomer(ctx, tx, tenant, "Xenos", "", "user:owner"); err != nil {
			return err
		}
		_, err = w.inv.RecordCredit(ctx, tx, tenant, "", xenos, invoicing.CreditDraft{AmountKobo: 5500000, Description: "Laptop repairs"}, "user:owner")
		return err
	})
	send := func(d invoicing.Draft) invoicing.Invoice {
		t.Helper()
		x := w.create(d)
		if _, err := w.inv.Send(ctx, tenant, x.Number, "user:ada", ""); err != nil {
			t.Fatal(err)
		}
		return x
	}
	cloud := send(invoicing.Draft{Customer: invoicing.Customer{Name: "Xenos cloud technologies", Phone: "+2348030000001"}, AmountKobo: 2170000})
	ispend := send(invoicing.Draft{Customer: invoicing.Customer{Name: "ispend", Email: "pay@ispend.test"}, AmountKobo: 1680000})

	search := func(typed string) invoicing.CustomerSearch {
		t.Helper()
		var got invoicing.CustomerSearch
		w.in(func(tx pgx.Tx) error {
			var err error
			got, err = w.inv.SearchCustomers(ctx, tx, tenant, typed)
			return err
		})
		return got
	}
	names := func(s invoicing.CustomerSearch) []string {
		var out []string
		for _, m := range s.Matches {
			out = append(out, m.Name)
		}
		return out
	}

	// Typing: both, the bigger debt first; not exact.
	got := search("xen")
	if got.Exact || len(got.Matches) != 2 || got.Matches[0].Name != "Xenos" || got.Matches[0].OwedKobo != 5500000 || got.Matches[0].Book != xenos.Key ||
		got.Matches[1].CustomerID != cloud.CustomerID() || got.Matches[1].OwedKobo != 2170000 || got.Matches[1].Phone == "" {
		t.Errorf("xen: %+v", got)
	}
	// The name as it is: exact, first.
	if got := search("XENOS"); !got.Exact || got.Matches[0].Name != "Xenos" {
		t.Errorf("Xenos: %+v", names(got))
	}
	// Longer than either name: no exact one, both offered, the closer first.
	if got := search("Xenos Cloud Tech"); got.Exact || len(got.Matches) != 2 || got.Matches[0].Name != "Xenos cloud technologies" {
		t.Errorf("Did you mean: %+v %v", names(got), got.Exact)
	}
	// The email's customer, and a typo of it.
	for _, typed := range []string{"ispend", "ispnd"} {
		got := search(typed)
		if len(got.Matches) != 1 || got.Matches[0].CustomerID != ispend.CustomerID() || got.Matches[0].Email != "pay@ispend.test" || got.Matches[0].OwedKobo != 1680000 {
			t.Errorf("%s: %+v", typed, got)
		}
	}
	// Nobody of that name.
	if got := search("Chidi"); len(got.Matches) != 0 || got.Exact {
		t.Errorf("Chidi: %+v", got)
	}
}
