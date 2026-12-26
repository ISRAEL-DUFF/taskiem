package api

// Who a name means, when a debt or a payment is recorded (the shared
// search): the debtor book and the customers of invoices
// (invoicing.SearchCustomers), then the businesses linked with this one,
// the customers who chatted with it, and the people and accounts it saved.
// One found outside the book is named by a ref of its own (chat:, saved:,
// link:) until something is recorded for them; then they become a customer
// of the book (whoBook). A linked business's debts are the business's own
// notes, kept private: never an invoice the other business sees.

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/links"
)

const (
	whoChatPrefix  = "chat:"
	whoSavedPrefix = "saved:"
	whoLinkPrefix  = "link:"
	// whoChatDepth is how many of the latest customer threads a name is
	// looked for in (their names are sealed: each is opened).
	whoChatDepth = 2000
	whoLimit     = 8
)

// whoMatch is someone a name may mean, with how well it fits.
type whoMatch struct {
	invoicing.BookCustomer
	Score int
	// Link is the linked business it is, or stands for (its private record).
	Link uuid.UUID
}

// isWhoRef is whether a ref names someone not yet in the book.
func isWhoRef(ref string) bool {
	return strings.HasPrefix(ref, whoChatPrefix) || strings.HasPrefix(ref, whoSavedPrefix) || strings.HasPrefix(ref, whoLinkPrefix)
}

// searchWho is who typed may mean, best first: the book's and invoices'
// customers, then the others; when one is the name itself, only those that
// are. Each person once: a customer of the book is not offered again from
// their chat or a saved card (the same phone), nor a linked business with a
// private record.
func (s *Server) searchWho(ctx context.Context, tenant uuid.UUID, typed string) ([]whoMatch, error) {
	if invoicing.SearchForm(typed) == "" {
		return nil, nil
	}
	var out []whoMatch
	seen := map[string]bool{} // customer ids and refs offered
	add := func(m whoMatch) {
		if m.CustomerID != "" && seen[m.CustomerID] || seen[m.Ref()] {
			return
		}
		if m.CustomerID != "" {
			seen[m.CustomerID] = true
		}
		seen[m.Ref()] = true
		out = append(out, m)
	}
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		got, err := s.Invoices.SearchCustomers(ctx, tx, tenant, typed)
		if err != nil {
			return err
		}
		linked, err := s.Invoices.LinkedBooks(ctx, tx, tenant)
		if err != nil {
			return err
		}
		byKey := map[string]uuid.UUID{}
		for b, key := range linked {
			byKey[key] = b
		}
		for _, m := range got.Matches {
			// A key's customer (a school's student, a linked business's
			// invoices) is who their key says: not a debt of the book's.
			if strings.HasPrefix(m.CustomerID, "key:") && m.Book == "" {
				continue
			}
			f, err := s.pickedCustomer(ctx, tx, tenant, m.CustomerID)
			if errors.Is(err, invoicing.ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			add(whoMatch{BookCustomer: f, Score: m.Score, Link: byKey[f.Key]})
		}
		// The businesses linked with this one, by their names.
		ls, _, err := links.ListTx(ctx, tx)
		if err != nil {
			return err
		}
		for _, l := range ls {
			if l.State != links.Active {
				continue
			}
			sc := invoicing.NameScore(typed, l.Name)
			if sc == 0 {
				continue
			}
			if key, ok := linked[l.Business]; ok {
				// Its private record, found under the name it has now.
				f, err := s.Invoices.BookCustomerByKey(ctx, tx, tenant, key)
				if err != nil {
					return err
				}
				add(whoMatch{BookCustomer: f, Score: sc, Link: l.Business})
				continue
			}
			add(whoMatch{BookCustomer: invoicing.BookCustomer{Key: whoLinkPrefix + l.Business.String(), Name: l.Name}, Score: sc, Link: l.Business})
		}
		// The customers who chatted, by their names.
		threads, _, err := s.customerThreadsWith(ctx, tx, tenant, `AND c.archived = false`, nil, whoChatDepth, true)
		if err != nil {
			return err
		}
		for _, v := range threads {
			sc := invoicing.NameScore(typed, v.Name)
			if sc == 0 || v.Name == "" {
				continue
			}
			f := invoicing.BookCustomer{Key: whoChatPrefix + v.ID.String(), Name: v.Name, Phone: v.Phone}
			if v.Phone != "" {
				if f.CustomerID, err = s.Invoices.Vault.SubjectForTx(ctx, tx, tenant, "phone", v.Phone); err != nil {
					return err
				}
			}
			add(whoMatch{BookCustomer: f, Score: sc})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	// The business's saved people and accounts, by their titles and names.
	var cards []savedDebtor
	if err := s.savedTx(ctx, savedOwner{tenant: tenant}, func(tx pgx.Tx) error {
		var err error
		cards, err = savedDebtorsTx(ctx, tx, tenant, uuid.Nil)
		return err
	}); err != nil {
		return nil, err
	}
	if len(cards) > 0 {
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			for _, w := range cards {
				sc := max(invoicing.NameScore(typed, w.title), invoicing.NameScore(typed, w.name))
				if sc == 0 {
					continue
				}
				f := invoicing.BookCustomer{Key: whoSavedPrefix + w.id.String(), Name: w.title, Phone: w.phone}
				if w.phone != "" {
					var err error
					if f.CustomerID, err = s.Invoices.Vault.SubjectForTx(ctx, tx, tenant, "phone", w.phone); err != nil {
						return err
					}
				}
				add(whoMatch{BookCustomer: f, Score: sc})
			}
			return nil
		}); err != nil {
			return nil, err
		}
	}
	// The best first, the book's before others on a tie; when one is the
	// name itself, only those that are.
	slices.SortStableFunc(out, func(a, b whoMatch) int { return b.Score - a.Score })
	if len(out) > 0 && out[0].Score >= invoicing.ScoreExact {
		out = slices.DeleteFunc(out, func(m whoMatch) bool { return m.Score < invoicing.ScoreExact })
	}
	if len(out) > whoLimit {
		out = out[:whoLimit]
	}
	return out, nil
}

// savedDebtor is a saved person or account a name may mean.
type savedDebtor struct {
	id                 uuid.UUID
	name, title, phone string
}

// savedDebtorsTx are the business's saved people and bank accounts (one, by
// id, when id is set): a phone only where it is kept in the open.
func savedDebtorsTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) ([]savedDebtor, error) {
	rows, err := tx.Query(ctx, `SELECT id, name, title, COALESCE(details->>'phone', '') FROM saved_objects
		WHERE tenant_id = $1 AND archived_at IS NULL AND kind IN ('person', 'bank_account') AND ($2 = '00000000-0000-0000-0000-000000000000'::uuid OR id = $2)
		ORDER BY updated_at DESC LIMIT 2000`, tenant, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (savedDebtor, error) {
		var w savedDebtor
		return w, r.Scan(&w.id, &w.name, &w.title, &w.phone)
	})
}

// whoByRef is the customer a ref names: one of the book's or invoices'
// (invoicing refs), or one found elsewhere, read again from where it was
// found. A linked business with a private record is that record.
func (s *Server) whoByRef(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, ref string) (invoicing.BookCustomer, error) {
	switch {
	case strings.HasPrefix(ref, whoLinkPrefix):
		b, err := uuid.Parse(strings.TrimPrefix(ref, whoLinkPrefix))
		if err != nil {
			return invoicing.BookCustomer{}, invoicing.ErrNotFound
		}
		if f, err := s.Invoices.BookCustomerByLink(ctx, tx, tenant, b); err == nil || !errors.Is(err, invoicing.ErrNotFound) {
			return f, err
		}
		ls, _, err := links.ListTx(ctx, tx)
		if err != nil {
			return invoicing.BookCustomer{}, err
		}
		for _, l := range ls {
			if l.Business == b && l.State == links.Active {
				return invoicing.BookCustomer{Key: ref, Name: l.Name}, nil
			}
		}
		return invoicing.BookCustomer{}, invoicing.ErrNotFound
	case strings.HasPrefix(ref, whoChatPrefix):
		id, err := uuid.Parse(strings.TrimPrefix(ref, whoChatPrefix))
		if err != nil {
			return invoicing.BookCustomer{}, invoicing.ErrNotFound
		}
		vs, _, err := s.customerThreadsWith(ctx, tx, tenant, `AND c.id = $2`, []any{id}, 1, true)
		if err != nil {
			return invoicing.BookCustomer{}, err
		}
		if len(vs) == 0 {
			return invoicing.BookCustomer{}, invoicing.ErrNotFound
		}
		return s.whoWithPhone(ctx, tx, tenant, ref, vs[0].Name, vs[0].Phone)
	case strings.HasPrefix(ref, whoSavedPrefix):
		id, err := uuid.Parse(strings.TrimPrefix(ref, whoSavedPrefix))
		if err != nil {
			return invoicing.BookCustomer{}, invoicing.ErrNotFound
		}
		ws, err := savedDebtorsTx(ctx, tx, tenant, id)
		if err != nil {
			return invoicing.BookCustomer{}, err
		}
		if len(ws) == 0 {
			return invoicing.BookCustomer{}, invoicing.ErrNotFound
		}
		return s.whoWithPhone(ctx, tx, tenant, ref, ws[0].title, ws[0].phone)
	}
	return s.Invoices.BookCustomerByRef(ctx, tx, tenant, ref)
}

// whoWithPhone is someone found by a ref, as the book keeps them when it
// keeps their phone already.
func (s *Server) whoWithPhone(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, ref, name, phone string) (invoicing.BookCustomer, error) {
	f := invoicing.BookCustomer{Key: ref, Name: name, Phone: phone}
	if phone == "" {
		return f, nil
	}
	subject, err := s.Invoices.Vault.SubjectForTx(ctx, tx, tenant, "phone", phone)
	if err != nil {
		return f, err
	}
	if b, err := s.Invoices.BookCustomerByCustomer(ctx, tx, tenant, subject); err == nil || !errors.Is(err, invoicing.ErrNotFound) {
		return b, err
	}
	f.CustomerID = subject
	return f, nil
}

// whoBook is the book's customer a ref names, made when they are not one
// yet: someone who chatted or a saved person under their name and phone;
// a linked business as its private record.
func (s *Server) whoBook(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, ref, by string) (invoicing.BookCustomer, error) {
	f, err := s.whoByRef(ctx, tx, tenant, ref)
	if err != nil || !isWhoRef(f.Key) {
		return f, err
	}
	if b, ok := strings.CutPrefix(f.Key, whoLinkPrefix); ok {
		return s.Invoices.LinkBookCustomer(ctx, tx, tenant, uuid.MustParse(b), f.Name, by)
	}
	return s.Invoices.NewBookCustomer(ctx, tx, tenant, f.Name, f.Phone, by)
}

// waFindWho is who a name in the chat means for a debt or a payment: the
// shared search, as the debt's steps take it (the book's customers, refs
// for the others), with the best score.
func (s *Server) waFindWho(ctx context.Context, c *chat, name string) ([]invoicing.BookCustomer, int, error) {
	if id := strings.TrimSpace(name); pickedCustomerRe.MatchString(id) {
		return s.waFindDebtor(ctx, c, name)
	}
	ms, err := s.searchWho(ctx, c.tenant.ID, name)
	if err != nil || len(ms) == 0 {
		return nil, 0, err
	}
	out := make([]invoicing.BookCustomer, 0, len(ms))
	for _, m := range ms {
		out = append(out, m.BookCustomer)
	}
	return out, ms[0].Score, nil
}

// debtLink notes on the debt whether its customer is a linked business
// (or its private record), and whether that business buys from this one,
// so may be invoiced instead.
func (s *Server) debtLink(ctx context.Context, c *chat, d *chatDebt) error {
	d.Link, d.Invoiceable = "", false
	return chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var b uuid.UUID
		if id, ok := strings.CutPrefix(d.Key, whoLinkPrefix); ok {
			parsed, err := uuid.Parse(id)
			if err != nil {
				return fmt.Errorf("debt: a linked business's ref: %w", err)
			}
			b = parsed
		} else {
			got, ok, err := s.Invoices.LinkOfBook(ctx, tx, c.tenant.ID, d.Key)
			if err != nil || !ok {
				return err
			}
			b = got
		}
		ls, _, err := links.ListTx(ctx, tx)
		if err != nil {
			return err
		}
		for _, l := range ls {
			if l.Business == b && l.State == links.Active {
				d.Link = b.String()
				d.Invoiceable = l.Role == links.RoleCustomer || l.Role == links.RoleBoth
			}
		}
		return nil
	})
}

// waDebtToInvoice turns a debt read back for a linked business into an
// invoice into its bills, read back in its turn for Yes (whatsapp_invoices.go).
func (s *Server) waDebtToInvoice(ctx context.Context, c *chat, d *chatDebt) error {
	inv := &chatInvoice{AmountKobo: d.AmountKobo, For: d.Description, DueOn: d.DueOn, DueTime: d.DueTime, LinkKey: whoLinkPrefix + d.Link, LinkName: d.Name}
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		inv.Name, err = s.Store.PII.SealTx(ctx, tx, c.tenant.ID, "name", d.Name)
		return err
	}); err != nil {
		return err
	}
	return s.waInvoiceConfirmLinked(ctx, c, inv)
}

// moreDebtorMatches adds to a search of the book and invoices the others
// the name may mean, each named by its ref, best first again; when one is
// the name itself, only those that are.
func (s *Server) moreDebtorMatches(ctx context.Context, tenant uuid.UUID, q string, out *invoicing.CustomerSearch) error {
	ms, err := s.searchWho(ctx, tenant, q)
	if err != nil {
		return err
	}
	for _, m := range ms {
		if !isWhoRef(m.Key) {
			continue
		}
		from := "saved"
		switch {
		case strings.HasPrefix(m.Key, whoLinkPrefix):
			from = "link"
		case strings.HasPrefix(m.Key, whoChatPrefix):
			from = "chat"
		}
		out.Matches = append(out.Matches, invoicing.CustomerMatch{Debtor: invoicing.Debtor{CustomerID: m.Key, Name: m.Name, Phone: m.Phone, From: from}, Score: m.Score})
		out.Exact = out.Exact || m.Score >= invoicing.ScoreExact
	}
	slices.SortStableFunc(out.Matches, func(a, b invoicing.CustomerMatch) int { return b.Score - a.Score })
	if out.Exact {
		out.Matches = slices.DeleteFunc(out.Matches, func(m invoicing.CustomerMatch) bool { return m.Score < invoicing.ScoreExact })
	}
	if len(out.Matches) > whoLimit {
		out.Matches = out.Matches[:whoLimit]
	}
	return nil
}
