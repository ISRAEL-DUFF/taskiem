package invoicing_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
)

// Merging two customers (docs/spec/app-finishing-touches.md, item 2): the
// book's "Xenos" (a notebook debt and ₦3,000 of credit) merged into the
// phone's "Xenos cloud technologies" makes one debtor owing both, with the
// credit; the book's Xenos leaves the name lookup; each invoice keeps the
// name it was sent with. Undone, each is as it was; undone once.
func TestMergeCustomers(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	tenant := w.env.Tenant
	lagos, _ := time.LoadLocation("Africa/Lagos")
	day := func(n int) string { return time.Now().In(lagos).AddDate(0, 0, n).Format(time.DateOnly) }

	xen := invoicing.Customer{Name: "Xenos cloud technologies", Phone: "+2348030000001"}
	hosting := w.create(invoicing.Draft{Customer: xen, AmountKobo: 1200000, Description: "Cloud hosting", DueOn: day(10)})
	if _, err := w.inv.Send(ctx, tenant, hosting.Number, "user:ada", ""); err != nil {
		t.Fatal(err)
	}
	into := hosting.CustomerID()

	var book invoicing.BookCustomer
	var rice invoicing.Invoice
	w.in(func(tx pgx.Tx) error {
		var err error
		if book, err = w.inv.NewBookCustomer(ctx, tx, tenant, "Xenos", "", "user:owner"); err != nil {
			return err
		}
		rice, err = w.inv.RecordCredit(ctx, tx, tenant, "", book, invoicing.CreditDraft{AmountKobo: 650000, Description: "Rice", DueOn: day(-3)}, "user:owner")
		return err
	})
	from := rice.CustomerID()
	money := w.entry("trf-xenos-1", 300000, 0)
	w.in(func(tx pgx.Tx) error {
		return invoicing.MarkCustomers(ctx, tx, tenant, money, from, nil, "person", "user:owner")
	})

	debtors := func() []invoicing.Debtor {
		t.Helper()
		var list []invoicing.Debtor
		w.in(func(tx pgx.Tx) error {
			var err error
			list, _, err = w.inv.Debtors(ctx, tx, tenant)
			return err
		})
		return list
	}
	credit := func(customer string) int64 {
		t.Helper()
		var n int64
		w.in(func(tx pgx.Tx) error {
			var err error
			n, err = invoicing.CreditOf(ctx, tx, tenant, customer)
			return err
		})
		return n
	}
	found := func(typed string) []string {
		t.Helper()
		var s invoicing.CustomerSearch
		w.in(func(tx pgx.Tx) error {
			var err error
			s, err = w.inv.SearchCustomers(ctx, tx, tenant, typed)
			return err
		})
		var ids []string
		for _, m := range s.Matches {
			ids = append(ids, m.CustomerID)
		}
		return ids
	}
	if l := debtors(); len(l) != 2 || credit(from) != 300000 {
		t.Fatalf("before: %+v, credit %d", l, credit(from))
	}

	// Not into themselves, nor a key's customer.
	w.in(func(tx pgx.Tx) error {
		if _, err := w.inv.MergeCustomers(ctx, tx, tenant, from, from, "user:owner"); !errors.Is(err, invoicing.ErrInvalid) {
			t.Errorf("into themselves: %v", err)
		}
		if _, err := w.inv.MergeCustomers(ctx, tx, tenant, "key:student:"+book.ID.String(), into, "user:owner"); !errors.Is(err, invoicing.ErrInvalid) {
			t.Errorf("a student: %v", err)
		}
		return nil
	})

	var m invoicing.Merge
	w.in(func(tx pgx.Tx) error {
		var err error
		m, err = w.inv.MergeCustomers(ctx, tx, tenant, from, into, "user:owner")
		return err
	})
	if m.Invoices != 1 || m.FromName != "Xenos" || m.IntoName != "Xenos cloud technologies" {
		t.Errorf("merge: %+v", m)
	}
	l := debtors()
	if len(l) != 1 || l[0].CustomerID != into || l[0].OwedKobo != 1850000 || l[0].Open != 2 || l[0].DaysLate != 3 || l[0].CreditKobo != 300000 {
		t.Fatalf("merged: %+v", l)
	}
	if credit(from) != 0 {
		t.Errorf("credit left behind: %d", credit(from))
	}
	for _, id := range found("xenos") {
		if id == from {
			t.Errorf("the one merged is still looked up")
		}
	}
	var was invoicing.Invoice
	w.in(func(tx pgx.Tx) error {
		var err error
		was, err = w.inv.Get(ctx, tx, tenant, rice.Number)
		return err
	})
	if was.CustomerID() != into || was.Customer.Name != "Xenos" {
		t.Errorf("rice after the merge: %s %q", was.CustomerID(), was.Customer.Name)
	}

	w.in(func(tx pgx.Tx) error {
		u, err := w.inv.UndoMerge(ctx, tx, tenant, m.ID, "user:owner")
		if err == nil && u.UndoneAt == nil {
			t.Errorf("undo: %+v", u)
		}
		return err
	})
	if l := debtors(); len(l) != 2 || credit(from) != 300000 || credit(into) != 0 {
		t.Errorf("undone: %+v, credit %d/%d", l, credit(from), credit(into))
	}
	w.in(func(tx pgx.Tx) error {
		was, _ = w.inv.Get(ctx, tx, tenant, rice.Number)
		return nil
	})
	if was.CustomerID() != from {
		t.Errorf("rice after undo: %s", was.CustomerID())
	}
	if ids := found("xenos"); len(ids) != 2 {
		t.Errorf("both looked up again: %v", ids)
	}
	w.in(func(tx pgx.Tx) error {
		if _, err := w.inv.UndoMerge(ctx, tx, tenant, m.ID, "user:owner"); !errors.Is(err, invoicing.ErrState) {
			t.Errorf("undone twice: %v", err)
		}
		return nil
	})
}

// A merge holds for what comes after it: the next invoice to a merged
// phone, and a notebook debt for a merged customer of the book, join the
// customer it was merged into; once undone, they are their own again.
func TestMergeHoldsForNewInvoices(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	tenant := w.env.Tenant
	phone := invoicing.Customer{Name: "Xenos cloud technologies", Phone: "+2348030000001"}
	first := w.create(invoicing.Draft{Customer: phone, AmountKobo: 100000})
	var book invoicing.BookCustomer
	w.in(func(tx pgx.Tx) error {
		var err error
		book, err = w.inv.NewBookCustomer(ctx, tx, tenant, "Xenos", "", "user:owner")
		if err != nil {
			return err
		}
		_, err = w.inv.RecordCredit(ctx, tx, tenant, "", book, invoicing.CreditDraft{AmountKobo: 50000, Description: "Rice"}, "user:owner")
		return err
	})
	into := "key:" + book.Key
	var m invoicing.Merge
	w.in(func(tx pgx.Tx) error {
		var err error
		m, err = w.inv.MergeCustomers(ctx, tx, tenant, first.CustomerID(), into, "user:owner")
		return err
	})
	if next := w.create(invoicing.Draft{Customer: phone, AmountKobo: 200000}); next.CustomerID() != into || next.Customer.Phone != phone.Phone {
		t.Errorf("the next invoice to the merged phone: %s %+v", next.CustomerID(), next.Customer)
	}
	w.in(func(tx pgx.Tx) error {
		_, err := w.inv.UndoMerge(ctx, tx, tenant, m.ID, "user:owner")
		return err
	})
	if after := w.create(invoicing.Draft{Customer: phone, AmountKobo: 300000}); after.CustomerID() != first.CustomerID() {
		t.Errorf("after undo, the phone's own: %s", after.CustomerID())
	}

	// The book's customer merged into the phone's: their next debt is the
	// phone's.
	w.in(func(tx pgx.Tx) error {
		var err error
		m, err = w.inv.MergeCustomers(ctx, tx, tenant, into, first.CustomerID(), "user:owner")
		return err
	})
	w.in(func(tx pgx.Tx) error {
		x, err := w.inv.RecordCredit(ctx, tx, tenant, "", book, invoicing.CreditDraft{AmountKobo: 70000, Description: "Beans"}, "user:owner")
		if err == nil && x.CustomerID() != first.CustomerID() {
			t.Errorf("a debt for the merged book customer: %s", x.CustomerID())
		}
		return err
	})
}
