package api

import (
	"context"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/links"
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

// businessKnown are the business's own things of the kinds asked for.
func (s *Server) businessKnown(ctx context.Context, c *chat, kinds []string) []understanding.Known {
	if c.tenant.ID == uuid.Nil || len(kinds) == 0 {
		return nil
	}
	var out []understanding.Known
	warn := func(what string, err error) {
		if err != nil {
			s.Logger.Warn("chat understanding: reading the business's "+what, "err", err)
		}
	}
	// names reads the names one query gives, the most recent first, as
	// people of a kind, their first names other names for them.
	names := func(kind, q string) {
		warn(kind, chatTx(ctx, s, c, func(tx pgx.Tx) error {
			rows, err := tx.Query(ctx, q, c.tenant.ID, maxKnownOfKind)
			if err != nil {
				return err
			}
			list, err := pgx.CollectRows(rows, pgx.RowTo[string])
			for _, n := range list {
				out = append(out, understanding.Known{ID: n, Kind: kind, Name: n, Nicknames: knownFirstName(n)})
			}
			return err
		}))
	}
	for _, kind := range kinds {
		switch kind {
		case knownCustomer:
			if s.Invoices == nil || !c.p.Can(PermInvoiceManage) {
				continue
			}
			// The book's names as it searches them (folded): a customer's
			// name is sealed, its search form is not. An erased customer's
			// is "(erased)": never a name.
			// With the customers of invoices sent to a phone or an email
			// (the tester's ispend, chat-understanding-plan.md).
			warn("customers", s.waBookIn(ctx, c, func(tx pgx.Tx) error {
				list, err := s.Invoices.CustomerNames(ctx, tx, c.tenant.ID, maxKnownOfKind)
				for _, n := range list {
					// The business's own name is never its customer
					// ("invoice ismarty for testing Taskiem", from Taskiem),
					// even when a test put it in the book.
					if invoicing.SearchForm(n) == invoicing.SearchForm(c.tenant.Name) {
						continue
					}
					out = append(out, understanding.Known{ID: n, Kind: knownCustomer, Name: n, Nicknames: knownFirstName(n)})
				}
				return err
			}))
			// And the businesses linked with this one, by their names: a
			// debt or an invoice may be theirs ("invoice ismarty 5,000"),
			// as who_search.go finds them.
			warn("linked businesses", chatTx(ctx, s, c, func(tx pgx.Tx) error {
				ls, _, err := links.ListTx(ctx, tx)
				for _, l := range ls {
					if l.State == links.Active && strings.TrimSpace(l.Name) != "" {
						out = append(out, understanding.Known{ID: l.Name, Kind: knownCustomer, Name: l.Name})
					}
				}
				return err
			}))
		case knownStaff:
			names(knownStaff, `SELECT DISTINCT u.name FROM memberships m JOIN users u ON u.id = m.user_id
				WHERE m.tenant_id = $1 AND u.name <> '' LIMIT $2`)
		case knownRider:
			if !s.Riders.Ready() {
				continue
			}
			// A rider's name is sealed: the list is read as the riders'
			// own commands read it (riders.ListTx keeps it to 500), and its
			// first names only are taken.
			warn("riders", chatTx(ctx, s, c, func(tx pgx.Tx) error {
				list, err := s.Riders.ListTx(ctx, tx, c.tenant.ID, riders.Filter{})
				for _, r := range list[:min(len(list), maxKnownOfKind)] {
					out = append(out, understanding.Known{ID: r.Name, Kind: knownRider, Name: r.Name, Nicknames: knownFirstName(r.Name)})
				}
				return err
			}))
		case knownSupplier:
			if !s.Purchases.Ready() {
				continue
			}
			names(knownSupplier, `SELECT name FROM suppliers WHERE tenant_id = $1 AND retired_at IS NULL AND name <> ''
				ORDER BY created_at DESC LIMIT $2`)
		case knownProduct:
			// The catalogue is read whole (it is kept to storefront.MaxItems
			// rows); its first names only are taken.
			warn("products", chatTx(ctx, s, c, func(tx pgx.Tx) error {
				list, err := storefront.Catalogue(ctx, tx, c.tenant.ID)
				for _, it := range list[:min(len(list), maxKnownOfKind)] {
					if it.Name != "" {
						out = append(out, understanding.Known{ID: it.Name, Kind: knownProduct, Name: it.Name})
					}
				}
				return err
			}))
		case knownItem:
			// The things counted, only for one who may see the stock (as
			// "how many indomie do we have?" may): a price change's product
			// is never looked for among them otherwise. The stock is read
			// whole, as its own commands read it; its first names only
			// are taken.
			if !s.Stock.Ready() || !s.mayReadStock(ctx, c) {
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

// mayReadStock reports whether the person may see the stock's counts here,
// as "how many of an item" (stock.one) may.
func (s *Server) mayReadStock(ctx context.Context, c *chat) bool {
	a, ok := chatActionByID("stock.one")
	return ok && s.mayAct(c, s.chatAreas(ctx, c), a)
}

// knownFirstName is a person's first name as another name for them ("Musa" for
// Musa Bello); never a title people put before a name ("Mama" of Mama
// Tunde, "Alhaji" of Alhaji Bello), which is no one's name alone.
func knownFirstName(name string) []string {
	if f := strings.Fields(name); len(f) > 1 && len([]rune(f[0])) > 2 && !understanding.IsTitle(f[0]) {
		return []string{f[0]}
	}
	return nil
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

// knownOneBefore is the one of the business's own things of these kinds
// the message names, as it writes it ("Mama Tunde"), and whether it was
// read one letter off; none when it names none, or two as well. Where two
// or more are named, those after the first of cues are left out ("invoice
// ismarty for testing Taskiem": what it is for, not who), when one is left
// before it.
func knownOneBefore(an *understanding.Analysis, kinds, cues []string) (understanding.Entity, string, bool) {
	found := an.KnownOf(kinds)
	if len(found) > 1 && len(cues) > 0 {
		if said := an.Saying(0, cues...); len(said) > 0 {
			cut := said[0].Span.Start
			if before := slices.DeleteFunc(slices.Clone(found), func(e understanding.Entity) bool { return e.Span.Start > cut }); len(before) > 0 {
				found = before
			}
		}
	}
	if len(found) != 1 || len(found[0].Others) > 0 {
		return understanding.Entity{}, "", false
	}
	return found[0], noPossessive(an.Text[found[0].Span.Start:found[0].Span.End]), true
}
