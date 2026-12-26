package invoicing

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Who owes you (docs/spec/app-finishing-touches.md, items 2 and 3): every
// customer with an open invoice, whoever they are to the invoices (a
// customer of the book, a phone's, an email's or a key's), not only the
// book's and the phones' that the name lookup knew. A customer whose
// invoice was sent to an email, or never sent, owes as much as any other.

// openStatuses are the statuses of an invoice still owed.
const openStatuses = `('recorded', 'sent', 'part_paid', 'overdue')`

// dueSoonDays is how near a due date is "due soon" on the list.
const dueSoonDays = 3

// Debtor is a customer who owes: what, on how many invoices, how late the
// oldest is, and the credit they hold.
type Debtor struct {
	// CustomerID is who they are to their invoices (Invoice.CustomerID).
	CustomerID string `json:"customer_id"`
	Name       string `json:"name"`
	Phone      string `json:"phone,omitempty"`
	Email      string `json:"email,omitempty"`
	// Book is the key of their record in the book, when it keeps one.
	Book     string `json:"book,omitempty"`
	OwedKobo int64  `json:"owed_kobo"`
	Open     int    `json:"open"`
	// OldestDue is the earliest due date of their open invoices (YYYY-MM-DD),
	// "" when none has one.
	OldestDue string `json:"oldest_due,omitempty"`
	// OldestTime is the time of that day it is due by (HH:MM), "" for its
	// end; Late whether that moment is past.
	OldestTime string `json:"oldest_time,omitempty"`
	Late       bool   `json:"late,omitempty"`
	// DaysLate is how many days that date is past, Lagos time; 0 when it is
	// not past.
	DaysLate int `json:"days_late"`
	// DueSoon is a due date within dueSoonDays, not past.
	DueSoon    bool  `json:"due_soon"`
	CreditKobo int64 `json:"credit_kobo"`
	// From is where a search found someone not yet in the book or on an
	// invoice: link (a linked business), chat (a customer who chatted) or
	// saved (a saved person or account); their CustomerID is then a ref
	// (link:…, chat:…, saved:…) a payment to them takes, making them a
	// customer of the book (a linked business's record private).
	From string `json:"from,omitempty"`
}

// Owed is what customers still owe over every open invoice, however many a
// page of the list shows, and how much of it is overdue.
type Owed struct {
	Invoices    int   `json:"invoices"`
	DueKobo     int64 `json:"due_kobo"`
	Overdue     int   `json:"overdue"`
	OverdueKobo int64 `json:"overdue_kobo"`
}

// Owed sums the open invoices.
func (s *Invoices) Owed(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (Owed, error) {
	var o Owed
	err := tx.QueryRow(ctx, `SELECT count(*), COALESCE(sum(total_kobo - paid_kobo), 0)::bigint,
		count(*) FILTER (WHERE status = 'overdue'), COALESCE(sum(total_kobo - paid_kobo) FILTER (WHERE status = 'overdue'), 0)::bigint
		FROM customer_invoices WHERE tenant_id = $1 AND status IN `+openStatuses+` AND total_kobo > paid_kobo`, tenant).
		Scan(&o.Invoices, &o.DueKobo, &o.Overdue, &o.OverdueKobo)
	return o, err
}

// Debtors lists every customer who owes, late first (the latest first),
// then the rest by what they owe, biggest first; and the total owed.
func (s *Invoices) Debtors(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Debtor, int64, error) {
	rows, err := tx.Query(ctx, `SELECT customer_id, sum(total_kobo - paid_kobo)::bigint, count(*)::int,
		COALESCE(to_char((array_agg(due_on ORDER BY due_on NULLS LAST, due_time NULLS LAST))[1], 'YYYY-MM-DD'), ''),
		COALESCE(to_char((array_agg(due_time ORDER BY due_on NULLS LAST, due_time NULLS LAST))[1], 'HH24:MI'), ''), (array_agg(id ORDER BY COALESCE(sent_at, recorded_at, created_at) DESC, id))[1]
		FROM customer_invoices WHERE tenant_id = $1 AND status IN `+openStatuses+`
		GROUP BY customer_id HAVING sum(total_kobo - paid_kobo) > 0`, tenant)
	if err != nil {
		return nil, 0, err
	}
	type row struct {
		Debtor
		latest uuid.UUID
	}
	got, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		return x, r.Scan(&x.CustomerID, &x.OwedKobo, &x.Open, &x.OldestDue, &x.OldestTime, &x.latest)
	})
	if err != nil {
		return nil, 0, err
	}
	ids := make([]string, 0, len(got))
	for _, x := range got {
		ids = append(ids, x.CustomerID)
	}
	book, err := s.bookRecords(ctx, tx, tenant, ids)
	if err != nil {
		return nil, 0, err
	}
	now := s.now()
	out := make([]Debtor, 0, len(got))
	var total int64
	for _, x := range got {
		d := x.Debtor
		if b, ok := book[d.CustomerID]; ok {
			d.Name, d.Phone, d.Email, d.Book = b.Name, b.Phone, b.Email, b.Key
		} else {
			inv, err := s.Get(ctx, tx, tenant, x.latest.String())
			if err != nil {
				return nil, 0, err
			}
			d.Name, d.Phone, d.Email = strings.Join(strings.Fields(inv.Customer.Name), " "), inv.Customer.Phone, inv.Customer.Email
		}
		if d.Name == "" {
			d.Name = "(erased)"
		}
		d.lateBy(now)
		if d.CreditKobo, err = CreditOf(ctx, tx, tenant, d.CustomerID); err != nil {
			return nil, 0, err
		}
		total += d.OwedKobo
		out = append(out, d)
	}
	SortDebtors(out)
	return out, total, nil
}

// SortDebtors puts the late first, the latest first, then the rest by
// what they owe, biggest first; the same by name.
func SortDebtors(list []Debtor) {
	slices.SortStableFunc(list, func(a, b Debtor) int {
		switch {
		case a.Late != b.Late:
			if a.Late {
				return -1
			}
			return 1
		case a.DaysLate != b.DaysLate:
			return b.DaysLate - a.DaysLate
		case a.OwedKobo != b.OwedKobo:
			if a.OwedKobo > b.OwedKobo {
				return -1
			}
			return 1
		}
		return strings.Compare(SearchForm(a.Name), SearchForm(b.Name))
	})
}

// bookRecords opens the book's records of the customer ids given, by id.
func (s *Invoices) bookRecords(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, customerIDs []string) (map[string]BookCustomer, error) {
	if len(customerIDs) == 0 {
		return map[string]BookCustomer{}, nil
	}
	rows, err := tx.Query(ctx, `SELECT `+bookCols+` FROM invoice_customers WHERE tenant_id = $1 AND customer_id = ANY ($2)`, tenant, customerIDs)
	if err != nil {
		return nil, err
	}
	// Scanning opens sealed values with the transaction: collect the rows
	// first.
	type raw struct {
		id                 uuid.UUID
		customer, subject  string
		name, phone, email []byte
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (raw, error) {
		var x raw
		return x, r.Scan(&x.id, &x.customer, &x.subject, &x.name, &x.phone, &x.email)
	})
	if err != nil {
		return nil, err
	}
	out := make(map[string]BookCustomer, len(list))
	for _, x := range list {
		c := BookCustomer{ID: x.id, Key: BookKeyPrefix + x.id.String(), CustomerID: x.customer, subject: x.subject}
		for _, f := range []struct {
			raw []byte
			to  *string
		}{{x.name, &c.Name}, {x.phone, &c.Phone}, {x.email, &c.Email}} {
			v, err := s.openSealed(ctx, tx, tenant, f.raw)
			if err != nil {
				return nil, err
			}
			*f.to, _ = v.(string)
		}
		if c.Name == "" {
			c.Name = "(erased)"
		}
		out[c.CustomerID] = c
	}
	return out, nil
}

// lateBy fills in how late the customer is at a moment. Due soon is not
// late yet.
func (d *Debtor) lateBy(now time.Time) {
	d.DaysLate, d.DueSoon = lateness(lagosToday(now), d.OldestDue)
	d.Late = DuePast(d.OldestDue, d.OldestTime, now)
	d.DueSoon = d.DueSoon && !d.Late
}

// lateness is how many days late a due date (YYYY-MM-DD) is on today, and
// whether it is due soon: 0 and false with no date.
func lateness(today time.Time, due string) (int, bool) {
	d, err := time.Parse(time.DateOnly, due)
	if due == "" || err != nil {
		return 0, false
	}
	days := int(today.Sub(d).Hours() / 24)
	if days > 0 {
		return days, false
	}
	return 0, -days <= dueSoonDays
}

// lagosToday is the day it is in Lagos, at midnight UTC, to count whole
// days against a due date.
func lagosToday(now time.Time) time.Time {
	lagos, err := time.LoadLocation("Africa/Lagos")
	if err != nil {
		lagos = time.FixedZone("WAT", 3600)
	}
	d, _ := time.Parse(time.DateOnly, now.In(lagos).Format(time.DateOnly))
	return d
}
