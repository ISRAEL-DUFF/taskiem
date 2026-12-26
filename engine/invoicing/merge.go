package invoicing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Merging two customers (docs/spec/app-finishing-touches.md, item 2): the
// same customer kept as two ("Xenos" and "Xenos cloud technologies") made
// one, by the owner, and undone if it was wrong. Every invoice of the one
// merged counts as the other's (each keeping the details it was sent
// with), and with them the money
// marked theirs (their payments and credit), the payers they were learnt to
// pay as, and their accounts. The book's record of the one merged stays,
// marked merged_into, out of the name lookup. What moved, as it was, is
// kept on the merge (sealed values sealed), so Undo puts each back.
//
// Only customers of the book and customers known by a phone or an email
// merge: a key's customer (a school's student, a linked business) is who
// their key says.

// Merge is a merge done, or undone.
type Merge struct {
	ID       uuid.UUID  `json:"id"`
	From     string     `json:"from"`
	Into     string     `json:"into"`
	FromName string     `json:"from_name"`
	IntoName string     `json:"into_name"`
	Invoices int        `json:"invoices"`
	MergedAt time.Time  `json:"merged_at"`
	UndoneAt *time.Time `json:"undone_at,omitempty"`
}

// mergeMoved is what a merge moved, as it was before.
type mergeMoved struct {
	FromName string         `json:"from_name"`
	IntoName string         `json:"into_name"`
	Invoices []movedInvoice `json:"invoices"`
	Entries  []uuid.UUID    `json:"entries"`
	Payers   []movedPayer   `json:"payers"`
	Accounts []uuid.UUID    `json:"accounts"`
	Book     *uuid.UUID     `json:"book,omitempty"`
}

type movedInvoice struct {
	ID          uuid.UUID `json:"id"`
	SubjectID   string    `json:"subject_id"`
	CustomerKey *string   `json:"customer_key,omitempty"`
}

// movedPayer is a payer the merge moved (Dropped false), or dropped for
// the other already having it (Dropped true, its row kept to put back).
type movedPayer struct {
	ID        uuid.UUID       `json:"id"`
	Dropped   bool            `json:"dropped,omitempty"`
	Kind      string          `json:"kind,omitempty"`
	PayerKey  string          `json:"payer_key,omitempty"`
	Payer     json.RawMessage `json:"payer,omitempty"`
	Times     int             `json:"times,omitempty"`
	FirstBy   string          `json:"first_by,omitempty"`
	CreatedAt time.Time       `json:"created_at,omitzero"`
	LastAt    time.Time       `json:"last_at,omitzero"`
}

// mergeable is a customer a merge may move or keep: the book's, or a
// phone's or an email's (a personal-data subject).
func mergeable(customer string) bool {
	return strings.HasPrefix(customer, "key:"+BookKeyPrefix) || !strings.HasPrefix(customer, "key:")
}

// whoIs is a customer as invoices made for them are written: their
// subject, the key their lines carry ("" for a phone's or an email's), and
// their details.
type whoIs struct {
	subject string
	key     string
	cust    Customer
	book    *BookCustomer
}

func (s *Invoices) whoIs(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, customer string) (whoIs, error) {
	if b, err := s.bookByCustomer(ctx, tx, tenant, customer); err == nil {
		return whoIs{subject: b.subject, key: b.lineKey(), cust: Customer{Name: b.Name, Phone: b.Phone, Email: b.Email, Key: b.lineKey()}, book: &b}, nil
	} else if !errors.Is(err, ErrNotFound) {
		return whoIs{}, err
	}
	var id uuid.UUID
	err := tx.QueryRow(ctx, `SELECT id FROM customer_invoices WHERE tenant_id = $1 AND customer_id = $2 AND status <> 'void'
		ORDER BY COALESCE(sent_at, recorded_at, created_at) DESC, id LIMIT 1`, tenant, customer).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return whoIs{}, fmt.Errorf("%w: no such customer", ErrNotFound)
	}
	if err != nil {
		return whoIs{}, err
	}
	x, err := s.Get(ctx, tx, tenant, id.String())
	if err != nil {
		return whoIs{}, err
	}
	key, _ := strings.CutPrefix(customer, "key:")
	if key == customer {
		key = ""
	}
	c := x.Customer
	c.Address, c.Key = "", key
	return whoIs{subject: x.subject, key: key, cust: c}, nil
}

// maxMergeHops bounds following merges one after another (A into B, B
// into C): a chain longer than this is not followed further.
const maxMergeHops = 8

// redirectMerged is who an invoice made now for a customer (their subject,
// and the key their lines carry) belongs to: the customer they were merged
// into, while that merge stands (followed across merges one after
// another), else themselves. A merge then holds for what comes after it:
// the next invoice to a merged phone joins the customer it was merged
// into. The invoice's own details stay as given (sealed under their own
// subject), as a moved invoice's do.
func (s *Invoices) redirectMerged(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, subject, key string) (string, string, error) {
	customer := subject
	if key != "" {
		customer = "key:" + key
	}
	start := customer
	for range maxMergeHops {
		var into string
		err := tx.QueryRow(ctx, `SELECT into_customer FROM customer_merges WHERE tenant_id = $1 AND from_customer = $2 AND undone_at IS NULL
			ORDER BY merged_at DESC LIMIT 1`, tenant, customer).Scan(&into)
		if errors.Is(err, pgx.ErrNoRows) {
			break
		}
		if err != nil {
			return "", "", err
		}
		customer = into
	}
	if customer == start {
		return subject, key, nil
	}
	dst, err := s.whoIs(ctx, tx, tenant, customer)
	if errors.Is(err, ErrNotFound) {
		// The one kept has nothing left to be known by: as given.
		return subject, key, nil
	}
	if err != nil {
		return "", "", err
	}
	return dst.subject, dst.key, nil
}

// MergeCustomers makes from the same customer as into: everything of
// from's becomes into's, the record of what moved kept for UndoMerge.
func (s *Invoices) MergeCustomers(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, into, by string) (Merge, error) {
	if from == "" || into == "" || from == into {
		return Merge{}, invalid("choose two different customers to merge")
	}
	if !mergeable(from) || !mergeable(into) {
		return Merge{}, invalid("only customers of the book, or known by a phone or an email, can be merged")
	}
	src, err := s.whoIs(ctx, tx, tenant, from)
	if err != nil {
		return Merge{}, err
	}
	dst, err := s.whoIs(ctx, tx, tenant, into)
	if err != nil {
		return Merge{}, err
	}
	moved := mergeMoved{FromName: src.cust.Name, IntoName: dst.cust.Name, Invoices: []movedInvoice{}, Entries: []uuid.UUID{}, Payers: []movedPayer{}, Accounts: []uuid.UUID{}}

	// The invoices, counted as into's. Each keeps the details it was sent
	// with (a sent invoice is not changed; its sealed details carry their
	// own subject, so erasing the one merged still erases them).
	rows, err := tx.Query(ctx, `UPDATE customer_invoices i SET subject_id = $3, customer_key = $4, updated_at = now()
		FROM (SELECT id, subject_id, customer_key FROM customer_invoices WHERE tenant_id = $1 AND customer_id = $2 FOR UPDATE) was
		WHERE i.tenant_id = $1 AND i.id = was.id RETURNING was.id, was.subject_id, was.customer_key`, tenant, from, dst.subject, nullable(dst.key))
	if err != nil {
		return Merge{}, err
	}
	if moved.Invoices, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (movedInvoice, error) {
		var m movedInvoice
		return m, r.Scan(&m.ID, &m.SubjectID, &m.CustomerKey)
	}); err != nil {
		return Merge{}, err
	}

	// Their money (payments and credit).
	rows, err = tx.Query(ctx, `UPDATE money_entry_customers SET customer_id = $3 WHERE tenant_id = $1 AND customer_id = $2 RETURNING entry_id`, tenant, from, into)
	if err != nil {
		return Merge{}, err
	}
	if moved.Entries, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID]); err != nil {
		return Merge{}, err
	}

	// The payers they paid as: moved, or dropped where into has one.
	rows, err = tx.Query(ctx, `SELECT p.id, p.kind, p.payer_key, p.payer, p.times, p.first_by, p.created_at, p.last_at,
		EXISTS (SELECT 1 FROM money_payers q WHERE q.tenant_id = p.tenant_id AND q.kind = p.kind AND q.payer_key = p.payer_key AND q.customer_id = $3)
		FROM money_payers p WHERE p.tenant_id = $1 AND p.customer_id = $2 ORDER BY p.created_at, p.id`, tenant, from, into)
	if err != nil {
		return Merge{}, err
	}
	payers, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (movedPayer, error) {
		var p movedPayer
		var raw []byte
		err := r.Scan(&p.ID, &p.Kind, &p.PayerKey, &raw, &p.Times, &p.FirstBy, &p.CreatedAt, &p.LastAt, &p.Dropped)
		p.Payer = raw
		return p, err
	})
	if err != nil {
		return Merge{}, err
	}
	for _, p := range payers {
		if p.Dropped {
			if _, err := tx.Exec(ctx, `DELETE FROM money_payers WHERE tenant_id = $1 AND id = $2`, tenant, p.ID); err != nil {
				return Merge{}, err
			}
			moved.Payers = append(moved.Payers, p)
			continue
		}
		if _, err := tx.Exec(ctx, `UPDATE money_payers SET customer_id = $3 WHERE tenant_id = $1 AND id = $2`, tenant, p.ID, into); err != nil {
			return Merge{}, err
		}
		moved.Payers = append(moved.Payers, movedPayer{ID: p.ID})
	}

	// Their accounts: money into them is into's from now on.
	rows, err = tx.Query(ctx, `UPDATE customer_accounts SET customer_id = $3 WHERE tenant_id = $1 AND customer_id = $2 RETURNING id`, tenant, from, into)
	if err != nil {
		return Merge{}, err
	}
	if moved.Accounts, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID]); err != nil {
		return Merge{}, err
	}

	// The book's record of the one merged, out of the lookup.
	if src.book != nil {
		if _, err := tx.Exec(ctx, `UPDATE invoice_customers SET merged_into = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, src.book.ID, into); err != nil {
			return Merge{}, err
		}
		moved.Book = &src.book.ID
	}
	if len(moved.Invoices) == 0 && moved.Book == nil {
		return Merge{}, fmt.Errorf("%w: no such customer", ErrNotFound)
	}

	m := Merge{ID: uuid.New(), From: from, Into: into, FromName: moved.FromName, IntoName: moved.IntoName, Invoices: len(moved.Invoices)}
	raw, _ := json.Marshal(moved)
	if err := tx.QueryRow(ctx, `INSERT INTO customer_merges (id, tenant_id, from_customer, into_customer, moved, merged_by) VALUES ($1, $2, $3, $4, $5, $6) RETURNING merged_at`,
		m.ID, tenant, from, into, raw, by).Scan(&m.MergedAt); err != nil {
		return Merge{}, err
	}
	return m, audit(ctx, tx, tenant, by, "invoice.customer.merged", m.ID.String(), map[string]any{"invoices": m.Invoices, "entries": len(moved.Entries), "accounts": len(moved.Accounts)})
}

// UndoMerge puts back what a merge moved: each invoice written as it was,
// the money, payers and accounts the one merged's again, their book record
// in the lookup. A merge is undone once.
func (s *Invoices) UndoMerge(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, by string) (Merge, error) {
	var m Merge
	var raw []byte
	err := tx.QueryRow(ctx, `SELECT id, from_customer, into_customer, moved, merged_at, undone_at FROM customer_merges WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id).
		Scan(&m.ID, &m.From, &m.Into, &raw, &m.MergedAt, &m.UndoneAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Merge{}, fmt.Errorf("%w: no such merge", ErrNotFound)
	}
	if err != nil {
		return Merge{}, err
	}
	if m.UndoneAt != nil {
		return Merge{}, fmt.Errorf("%w: this merge was undone already", ErrState)
	}
	var moved mergeMoved
	if err := json.Unmarshal(raw, &moved); err != nil {
		return Merge{}, err
	}
	m.FromName, m.IntoName, m.Invoices = moved.FromName, moved.IntoName, len(moved.Invoices)
	for _, x := range moved.Invoices {
		if _, err := tx.Exec(ctx, `UPDATE customer_invoices SET subject_id = $3, customer_key = $4, updated_at = now() WHERE tenant_id = $1 AND id = $2`,
			tenant, x.ID, x.SubjectID, x.CustomerKey); err != nil {
			return Merge{}, err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE money_entry_customers SET customer_id = $3 WHERE tenant_id = $1 AND entry_id = ANY ($2)`, tenant, moved.Entries, m.From); err != nil {
		return Merge{}, err
	}
	for _, p := range moved.Payers {
		if !p.Dropped {
			if _, err := tx.Exec(ctx, `UPDATE money_payers SET customer_id = $3 WHERE tenant_id = $1 AND id = $2`, tenant, p.ID, m.From); err != nil {
				return Merge{}, err
			}
			continue
		}
		if _, err := tx.Exec(ctx, `INSERT INTO money_payers (id, tenant_id, kind, payer_key, payer, customer_id, times, first_by, created_at, last_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) ON CONFLICT DO NOTHING`,
			p.ID, tenant, p.Kind, p.PayerKey, []byte(p.Payer), m.From, p.Times, p.FirstBy, p.CreatedAt, p.LastAt); err != nil {
			return Merge{}, err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE customer_accounts SET customer_id = $3 WHERE tenant_id = $1 AND id = ANY ($2)`, tenant, moved.Accounts, m.From); err != nil {
		return Merge{}, err
	}
	if moved.Book != nil {
		if _, err := tx.Exec(ctx, `UPDATE invoice_customers SET merged_into = NULL, updated_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, *moved.Book); err != nil {
			return Merge{}, err
		}
	}
	if err := tx.QueryRow(ctx, `UPDATE customer_merges SET undone_by = $3, undone_at = now() WHERE tenant_id = $1 AND id = $2 RETURNING undone_at`, tenant, id, by).
		Scan(&m.UndoneAt); err != nil {
		return Merge{}, err
	}
	return m, audit(ctx, tx, tenant, by, "invoice.customer.merge_undone", m.ID.String(), map[string]any{"invoices": m.Invoices})
}
