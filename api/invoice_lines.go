package api

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Invoices with lines said or typed (VC3, docs/spec/build-plan-voice-more.md):
// "invoice Bisi 2 cakes at 5,000 and delivery 1,500" is an invoice of two
// lines, 2 × cake at ₦5,000 and delivery ₦1,500, its total read back; a
// line is named as the product it is where the business sells one.

var (
	// invoiceLineSplit is where one line ends and the next begins.
	// A comma only with a space after it: never inside "5,000".
	invoiceLineSplit = regexp.MustCompile(`(?i),\s+|;\s*|\s+(?:and|plus)\s+|\s*&\s*`)
	// invoiceLineWords is one line: [how many] what [at|@] amount [each].
	invoiceLineWords = regexp.MustCompile(`(?i)^(?:(\d{1,4})\s*(?:x\s+|×\s*)?)?(.+?)\s+(?:(at|@)\s*)?((?:₦|n|ngn)?\s*\d{1,3}(?:,\d{3})+(?:\.\d{1,2})?k?|(?:₦|n|ngn)?\s*\d+(?:\.\d{1,2})?k?)(?:\s+(each|apiece|a\s+piece|per\s+\S+))?$`)
	// invoiceQty is a number of things said first ("2", not "2,000").
	invoiceQty = regexp.MustCompile(`^\d{1,4}$`)
)

// parseInvoiceLines reads "invoice <name> <lines>": the customer's name
// and two or more lines, or one with how many and its price each ("2
// cakes at 5,000"). ok false for words that are not that; one plain
// amount ("invoice Bisi 5,000 for cake") is parseInvoiceCommand's.
func parseInvoiceLines(text string) (name string, lines []invoicing.Line, ok bool) {
	f := strings.Fields(text)
	if len(f) < 4 {
		return "", nil, false
	}
	switch strings.ToLower(f[0]) {
	case "invoice", "bill":
	default:
		return "", nil, false
	}
	rest := strings.Join(f[1:], " ")
	segs := invoiceLineSplit.Split(rest, -1)
	// The first part holds the name: up to the number of things, or its
	// first word when no number is said.
	first := strings.Fields(segs[0])
	cut := -1
	for i, w := range first {
		if i > 0 && invoiceQty.MatchString(w) {
			cut = i
			break
		}
	}
	if cut < 0 {
		if len(segs) < 2 || len(first) < 3 {
			return "", nil, false
		}
		cut = 1
	}
	name = strings.Join(first[:cut], " ")
	segs[0] = strings.Join(first[cut:], " ")
	each := false
	for _, seg := range segs {
		m := invoiceLineWords.FindStringSubmatch(strings.TrimSpace(seg))
		if m == nil {
			return "", nil, false
		}
		kobo, ok := parseKobo(strings.ReplaceAll(strings.TrimSpace(m[4]), " ", ""))
		if !ok {
			return "", nil, false
		}
		qty := int64(1)
		if m[1] != "" {
			qty, _ = strconv.ParseInt(m[1], 10, 64)
		}
		what := strings.TrimSpace(m[2])
		if qty < 1 || what == "" {
			return "", nil, false
		}
		unit := kobo
		switch {
		case m[3] != "" || m[5] != "":
			// "at 5,000", "5,000 each": the price of one.
			each = each || qty > 1
		case qty > 1 && kobo%qty == 0:
			// "2 cakes 10,000": the two together.
			unit = kobo / qty
		case qty > 1:
			// Not shared evenly: one line of the whole.
			what, unit, qty = strconv.FormatInt(qty, 10)+" "+what, kobo, 1
		}
		lines = append(lines, invoicing.Line{Description: invoiceLineName(what), Quantity: qty, UnitKobo: unit})
	}
	if len(lines) < 2 && !each {
		return "", nil, false
	}
	var total int64
	for _, l := range lines {
		total += l.Quantity * l.UnitKobo
	}
	if name == "" || total < 100 || total > invoicing.MaxTotalKobo {
		return "", nil, false
	}
	return name, lines, true
}

// invoiceLinesDue takes when an invoice of lines is due off its end: "…
// and delivery 1,500 by Friday" is the lines, and "by Friday". due is ""
// when no such words follow the last amount.
func invoiceLinesDue(text string) (lines, due string) {
	f := strings.Fields(text)
	for i := len(f) - 1; i > 1; i-- {
		w := strings.ToLower(f[i])
		if w != "by" && w != "due" && w != "before" {
			continue
		}
		before := strings.TrimRight(f[i-1], ",")
		if invoiceAmount.MatchString(before) || strings.EqualFold(before, "each") || strings.EqualFold(before, "naira") {
			return strings.TrimRight(strings.Join(f[:i], " "), ", "), strings.Join(f[i:], " ")
		}
	}
	return text, ""
}

// invoiceLineName is a line's words as a line's name: "cakes" Cakes.
func invoiceLineName(what string) string {
	what = strings.TrimSpace(what)
	if what == "" {
		return what
	}
	r, n := utf8.DecodeRuneInString(what)
	return string(unicode.ToUpper(r)) + what[n:]
}

// invoiceLinesAsProducts names each line as the product it is, where the
// business sells one by that name ("cakes" is Cake).
func (s *Server) invoiceLinesAsProducts(ctx context.Context, tenant uuid.UUID, lines []invoicing.Line) []invoicing.Line {
	_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		items, err := storefront.Catalogue(ctx, tx, tenant)
		if err != nil {
			return err
		}
		for i, l := range lines {
			said := strings.ToLower(l.Description)
			for _, it := range items {
				name := strings.ToLower(it.Name)
				if name != "" && (said == name || strings.TrimSuffix(said, "s") == name || strings.TrimSuffix(said, "es") == name) {
					lines[i].Description = it.Name
					break
				}
			}
		}
		return nil
	})
	return lines
}

// invoiceLinesWords say an invoice's lines: "2 × Cake ₦5,000, Delivery ₦1,500".
func invoiceLinesWords(lines []invoicing.Line) string {
	var out []string
	for _, l := range lines {
		w := l.Description + " " + invoicing.Naira(l.UnitKobo)
		if l.Quantity > 1 {
			w = strconv.FormatInt(l.Quantity, 10) + " × " + w
		}
		out = append(out, w)
	}
	return strings.Join(out, ", ")
}

// invoiceNameFromBook takes a customer's longer name from the first
// line's words where the book has one by it: "invoice Ade Bello cake
// 5,000 and delivery 1,500" is to Ade Bello, its line Cake, when Ade
// Bello is a customer. A one-word name and the line as said otherwise.
func (s *Server) invoiceNameFromBook(ctx context.Context, c *chat, name string, lines []invoicing.Line) (string, []invoicing.Line) {
	words := strings.Fields(lines[0].Description)
	if len(strings.Fields(name)) != 1 || len(words) < 2 {
		return name, lines
	}
	// The longest first: "Ade Bello Okafor" before "Ade Bello".
	for k := min(2, len(words)-1); k >= 1; k-- {
		cand := name + " " + strings.Join(words[:k], " ")
		exact := false
		_ = s.waBookIn(ctx, c, func(tx pgx.Tx) error {
			got, err := s.Invoices.SearchCustomers(ctx, tx, c.tenant.ID, cand)
			if err != nil {
				return err
			}
			for _, m := range got.Matches {
				if m.Score >= invoicing.ScoreExact && strings.EqualFold(strings.Join(strings.Fields(m.Name), " "), cand) {
					exact = true
				}
			}
			return nil
		})
		if exact {
			out := slices.Clone(lines)
			out[0].Description = invoiceLineName(strings.Join(words[k:], " "))
			return cand, out
		}
	}
	return name, lines
}
