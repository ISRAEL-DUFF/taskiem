package api

import (
	"context"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/riders"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// The business's own names in the Taskiem chat (docs/spec/understanding.md,
// phase 3): besides the person's saved things, the engine finds the
// business's customers (its debtor book), its team, its riders, its
// products and the things it counts by name, so "remind Mama Tunde of her
// balance" is the customer in the book, "give TK-A1B2C3 to Musa" the rider
// Musa Bello, "how many indomie do we have?" the stock item. Only the
// kinds the actions said need are read, and only from the parts the
// person may use (the actions are theirs already).

// maxKnownOfKind is how many of one kind are read (the most recent first).
const maxKnownOfKind = 300

// Kinds of the business's own things.
const (
	knownCustomer = "customer"
	knownStaff    = "staff"
	knownRider    = "rider"
	knownProduct  = "product"
	knownItem     = "item"
	knownSupplier = "supplier"
)

// knownKindsFor are the kinds of the business's own things the actions'
// fields take, and their names said.
func knownKindsFor(actions []chatAction) []string {
	var out []string
	add := func(kinds ...string) {
		for _, k := range kinds {
			if !slices.Contains(out, k) {
				out = append(out, k)
			}
		}
	}
	for _, a := range actions {
		for _, fl := range a.Fields {
			add(knownKinds[fl.Kind]...)
		}
		add(chatIntents[a.ID].WhoIs...)
	}
	return out
}

// saidActions are the actions whose words a message says.
func saidActions(an *understanding.Analysis, actions []chatAction) []chatAction {
	var out []chatAction
	for _, a := range actions {
		if in, ok := chatIntents[a.ID]; ok && an.Says(in.Words...) && !an.Says(in.Not...) {
			out = append(out, a)
		}
	}
	return out
}

// businessKnown are the business's own things of the kinds asked for.
func (s *Server) businessKnown(ctx context.Context, c *chat, kinds []string) []understanding.Known {
	if c.tenant.ID == uuid.Nil || len(kinds) == 0 {
		return nil
	}
	var out []understanding.Known
	// first is a person's first name as another name for them ("Musa" for
	// Musa Bello).
	first := func(name string) []string {
		if f := strings.Fields(name); len(f) > 1 && len([]rune(f[0])) > 2 {
			return []string{f[0]}
		}
		return nil
	}
	warn := func(what string, err error) {
		if err != nil {
			s.Logger.Warn("chat understanding: reading the business's "+what, "err", err)
		}
	}
	for _, kind := range kinds {
		switch kind {
		case knownCustomer:
			if s.Invoices == nil || !c.p.Can(PermInvoiceManage) {
				continue
			}
			// The book's names as it searches them (folded): a customer's
			// name is sealed, its search form is not.
			warn("customers", s.waBookIn(ctx, c, func(tx pgx.Tx) error {
				rows, err := tx.Query(ctx, `SELECT search FROM invoice_customers WHERE tenant_id = $1 AND search <> '' ORDER BY created_at DESC LIMIT $2`,
					c.tenant.ID, maxKnownOfKind)
				if err != nil {
					return err
				}
				names, err := pgx.CollectRows(rows, pgx.RowTo[string])
				for _, n := range names {
					out = append(out, understanding.Known{ID: n, Kind: knownCustomer, Name: n, Nicknames: first(n)})
				}
				return err
			}))
		case knownStaff:
			warn("team", chatTx(ctx, s, c, func(tx pgx.Tx) error {
				rows, err := tx.Query(ctx, `SELECT DISTINCT u.name FROM memberships m JOIN users u ON u.id = m.user_id
					WHERE m.tenant_id = $1 AND u.name <> '' LIMIT $2`, c.tenant.ID, maxKnownOfKind)
				if err != nil {
					return err
				}
				names, err := pgx.CollectRows(rows, pgx.RowTo[string])
				for _, n := range names {
					out = append(out, understanding.Known{ID: n, Kind: knownStaff, Name: n, Nicknames: first(n)})
				}
				return err
			}))
		case knownRider:
			if !s.Riders.Ready() {
				continue
			}
			warn("riders", chatTx(ctx, s, c, func(tx pgx.Tx) error {
				list, err := s.Riders.ListTx(ctx, tx, c.tenant.ID, riders.Filter{})
				for _, r := range list[:min(len(list), maxKnownOfKind)] {
					out = append(out, understanding.Known{ID: r.Name, Kind: knownRider, Name: r.Name, Nicknames: first(r.Name)})
				}
				return err
			}))
		case knownProduct:
			warn("products", chatTx(ctx, s, c, func(tx pgx.Tx) error {
				list, err := storefront.Catalogue(ctx, tx, c.tenant.ID)
				for _, it := range list[:min(len(list), maxKnownOfKind)] {
					if it.Name != "" {
						out = append(out, understanding.Known{ID: it.Name, Kind: knownProduct, Name: it.Name})
					}
				}
				return err
			}))
		case knownSupplier:
			if !s.Purchases.Ready() {
				continue
			}
			list, err := s.chatSuppliers(ctx, c)
			warn("suppliers", err)
			for _, sup := range list[:min(len(list), maxKnownOfKind)] {
				if sup.Name != "" {
					out = append(out, understanding.Known{ID: sup.Name, Kind: knownSupplier, Name: sup.Name, Nicknames: first(sup.Name)})
				}
			}
		case knownItem:
			if !s.Stock.Ready() {
				continue
			}
			list, err := s.Stock.Items(ctx, c.tenant.ID)
			warn("stock", err)
			for _, it := range list[:min(len(list), maxKnownOfKind)] {
				if it.Name != "" {
					out = append(out, understanding.Known{ID: it.Name, Kind: knownItem, Name: it.Name})
				}
			}
		}
	}
	return out
}

// savedDetail is what a question about a saved thing asks of it: the
// words after its name ("mum's phone number": phone number; "car's
// insurance date"), else a detail named before it ("the account number of
// chidi"); a person's "number" is their phone. "" for the thing whole.
func savedDetail(an *understanding.Analysis, name understanding.Value) string {
	rest := an.Text[name.Span.End:]
	for _, cut := range []string{"'s", "’s", "'", "’"} {
		if strings.HasPrefix(rest, cut) {
			rest = rest[len(cut):]
			break
		}
	}
	if i := strings.IndexAny(rest, "?.!,;\n"); i >= 0 {
		rest = rest[:i]
	}
	var words []string
	for _, w := range strings.Fields(strings.ToLower(rest)) {
		if !detailFiller[w] {
			words = append(words, w)
		}
	}
	detail := strings.Join(words[:min(len(words), 5)], " ")
	if detail == "" {
		// Before the name: the longest detail's words said.
		low := " " + strings.ToLower(an.Text[:name.Span.Start]) + " "
		for _, w := range savedFieldWords {
			if labelAsked(low, w.words) {
				detail = w.words
				break
			}
		}
	}
	if detail == "number" && name.Code == "person" {
		return "phone"
	}
	return detail
}

// detailFiller are words after a saved thing's name that ask nothing of it.
var detailFiller = map[string]bool{"is": true, "be": true, "are": true, "please": true, "pls": true, "abeg": true, "o": true, "now": true,
	"again": true, "for": true, "me": true, "biko": true, "the": true, "dey": true}

// knownOne is the one of the business's own things of these kinds the
// message names, as it writes it ("Mama Tunde"), and whether it was read
// one letter off; none when it names none, or two as well.
func knownOne(an *understanding.Analysis, kinds []string) (understanding.Entity, string, bool) {
	var found []understanding.Entity
	for _, e := range an.All(understanding.KindKnown) {
		if slices.Contains(kinds, e.Code) {
			found = append(found, e)
		}
	}
	if len(found) != 1 || len(found[0].Others) > 0 {
		return understanding.Entity{}, "", false
	}
	return found[0], noPossessive(an.Text[found[0].Span.Start:found[0].Span.End]), true
}
