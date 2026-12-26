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

// The customers' names the chat knows (chat-understanding-plan.md): the
// book's first, then those of invoices sent to a phone or an email, those
// who owe before those who paid; never more than asked for, so a large
// book is never read whole for a message.
func TestCustomerNames(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	tenant := w.env.Tenant
	w.in(func(tx pgx.Tx) error {
		_, err := w.inv.NewBookCustomer(ctx, tx, tenant, "Xenos", "", "user:owner")
		return err
	})
	for _, d := range []invoicing.Draft{
		{Customer: invoicing.Customer{Name: "Paid Up Ltd", Phone: "+2348030000009"}, AmountKobo: 100000},
		{Customer: invoicing.Customer{Name: "ispend", Email: "pay@ispend.test"}, AmountKobo: 1680000},
	} {
		x := w.create(d)
		if _, err := w.inv.Send(ctx, tenant, x.Number, "user:ada", ""); err != nil {
			t.Fatal(err)
		}
	}
	// Paid Up Ltd pays: still known, after those who owe.
	var paidUp string
	w.in(func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT number FROM customer_invoices WHERE tenant_id = $1 AND total_kobo = 100000`, tenant).Scan(&paidUp)
	})
	w.in(func(tx pgx.Tx) error {
		_, _, err := w.inv.RecordPayment(ctx, tx, tenant, paidUp, invoicing.PaymentIn{AmountKobo: 100000, PaymentID: "p-paid-up", How: "manual", By: "user:ada"})
		return err
	})
	names := func(limit int) []string {
		t.Helper()
		var got []string
		w.in(func(tx pgx.Tx) error {
			var err error
			got, err = w.inv.CustomerNames(ctx, tx, tenant, limit)
			return err
		})
		return got
	}
	if got := names(10); len(got) != 3 || got[0] != "xenos" || got[1] != "ispend" || got[2] != "Paid Up Ltd" {
		t.Errorf("all: %q", got)
	}
	if got := names(2); len(got) != 2 || got[0] != "xenos" || got[1] != "ispend" {
		t.Errorf("two: %q", got)
	}
	if got := names(1); len(got) != 1 || got[0] != "xenos" {
		t.Errorf("one: %q", got)
	}
	if got := names(0); len(got) != 0 {
		t.Errorf("none: %q", got)
	}
	// ispend merged into Paid Up Ltd: "ispend" is no longer known, though
	// its invoice, the newest, now counts as Paid Up's and keeps the name it
	// was sent with; undone, it is known again.
	var paidUpID, ispendID string
	w.in(func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT customer_id FROM customer_invoices WHERE tenant_id = $1 AND total_kobo = 100000`, tenant).Scan(&paidUpID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT customer_id FROM customer_invoices WHERE tenant_id = $1 AND total_kobo = 1680000`, tenant).Scan(&ispendID)
	})
	var m invoicing.Merge
	w.in(func(tx pgx.Tx) error {
		var err error
		m, err = w.inv.MergeCustomers(ctx, tx, tenant, ispendID, paidUpID, "user:owner")
		return err
	})
	if got := names(10); len(got) != 2 || got[0] != "xenos" || got[1] != "Paid Up Ltd" {
		t.Errorf("merged: %q", got)
	}
	w.in(func(tx pgx.Tx) error {
		_, err := w.inv.UndoMerge(ctx, tx, tenant, m.ID, "user:owner")
		return err
	})
	if got := names(10); len(got) != 3 {
		t.Errorf("undone: %q", got)
	}
}
