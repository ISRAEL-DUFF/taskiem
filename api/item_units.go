package api

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/orders/read"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/understanding"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// How a business's things come (docs/spec/understanding.md, phase 4;
// item_units, migration 00840). "1 carton of Indomie is 40 pieces", told
// in the chat, or learnt when staff answer how many pieces a customer's
// "2 cartons" is, converts a sale or an order in that unit into the one
// the thing is sold or counted by. With none known, Taskiem asks; it
// never guesses a carton's size.

// unitOne is a unit as one, in lower case, as the item reader knows it
// ("Cartons", "ctns" and "ctn" are "carton"; "pcs" is "piece"), else as
// the stock words make one of several.
func unitOne(u string) string {
	u = strings.TrimSpace(u)
	if one := understanding.UnitOne(u); one != "" {
		return one
	}
	return strings.ToLower(stock.Singular(u))
}

// unitMany is a unit as several: "piece" is "pieces", "box" "boxes".
func unitMany(u string) string {
	u = unitOne(u)
	switch {
	case u == "", u == "dozen":
		return u // "2 dozen"
	case strings.HasSuffix(u, "s"), strings.HasSuffix(u, "x"), strings.HasSuffix(u, "ch"), strings.HasSuffix(u, "sh"):
		return u + "es"
	}
	return u + "s"
}

// unitWords is a unit for n of it: "carton" or "cartons".
func unitWords(n int64, u string) string {
	if n == 1 {
		return unitOne(u)
	}
	return unitMany(u)
}

// sameUnit reports whether two units are one ("cartons", "carton").
func sameUnit(a, b string) bool { return unitOne(a) == unitOne(b) }

// unitPerTx is how many of what a thing is sold by one of unit is, as
// the business told it; ok false when it never did.
func unitPerTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, item, unit string) (int64, bool, error) {
	var per int64
	// Kept before units were read through the item reader's table, a unit
	// may be under the word as written ("ctn"): found too, the unit for
	// one first.
	one, old := unitOne(unit), strings.ToLower(stock.Singular(strings.TrimSpace(unit)))
	err := tx.QueryRow(ctx, `SELECT per FROM item_units WHERE tenant_id = $1 AND item = $2 AND unit IN ($3, $4) ORDER BY unit = $3 DESC LIMIT 1`,
		tenant, matchKey(item), one, old).Scan(&per)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	return per, err == nil, err
}

// keepUnitTx keeps how many of what a thing is sold by one of unit is.
func keepUnitTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, item, unit string, per int64, by string) error {
	key, u := matchKey(item), unitOne(unit)
	if key == "" || u == "" || len(u) > 40 || len(key) > 200 || per < 1 || per > 1_000_000 {
		return nil
	}
	_, err := tx.Exec(ctx, `INSERT INTO item_units (tenant_id, item, unit, per, made_by) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (tenant_id, item, unit) DO UPDATE SET per = EXCLUDED.per, made_by = EXCLUDED.made_by, updated_at = now()`,
		tenant, key, u, per, clipBy(by))
	return err
}

// unitIsRe reads "1 carton of Indomie is 40 pieces" ("one bag rice na 50
// kg", "a crate of eggs = 30 pieces").
var unitIsRe = regexp.MustCompile(`(?i)^\s*(?:1|one|a|an)\s+([a-z]+)\s+(?:of\s+)?(.+?)\s+(?:is|=|na|has|contains|get|carries|holds)\s+(\d{1,7})\s+([a-z]+)\s*[.!]?\s*$`)

// moneyWords after a number say it is a price, not how many ("8500
// naira", "8500 N").
var moneyWords = map[string]bool{"naira": true, "n": true, "ngn": true, "k": true, "kobo": true, "thousand": true, "bucks": true}

// measureUnits measure a thing rather than count it: a kg of a thing
// counted one by one is not one of it.
var measureUnits = map[string]bool{"kg": true, "kilo": true, "g": true, "gram": true, "litre": true, "l": true, "cl": true, "ml": true,
	"paint": true, "mudu": true, "derica": true, "yard": true, "metre": true, "meter": true, "gallon": true}

// measureUnit reports whether a unit measures ("kgs", "litres", "yard").
func measureUnit(u string) bool { return measureUnits[unitOne(u)] }

// countBase reports whether a thing's unit counts it one by one: none, a
// piece, or one of the thing itself (a bottle, an egg), not a pack or a
// measure. A dozen of it is 12.
func countBase(base string) bool {
	switch unitOne(base) {
	case "", "piece", "unit", "each", "item", "one":
		return true
	}
	return !understanding.PackUnit(base) && !measureUnit(base)
}

// unitCount is how many of what a thing is counted by n of unit is, the
// thing's unit base ("" when it has none): as said when unit is its own,
// none, or one thing's own (a bottle, a plate, of a thing with no unit);
// converted by what the business told, or a dozen's 12 when the thing is
// counted one by one; else known is false, and how big the unit is must
// be asked: never guessed. A pack or a measure (a carton, a kg) of a thing
// with no unit is asked too, never taken as one.
func unitCount(per func(unit string) (int64, bool, error), base, unit string, n int64) (qty int64, converted, known bool, err error) {
	if unit == "" || sameUnit(base, unit) || base == "" && !understanding.PackUnit(unit) && !measureUnit(unit) {
		return n, false, true, nil
	}
	p, ok, err := per(unit)
	if err != nil {
		return 0, false, false, err
	}
	if !ok && countBase(base) {
		p, ok = understanding.DozenOf(unit), understanding.DozenOf(unit) > 0
	}
	if !ok || n*p > 1_000_000_000 {
		return 0, false, false, nil
	}
	return n * p, true, true, nil
}

// unitUnknown asks how big a unit of a thing is: in its own unit's words
// (key) when it has one, else as a count.
func unitUnknown(c *chat, key, name, unit, base string) string {
	if understanding.DozenOf(unit) > 0 && !countBase(base) {
		// A dozen is 12 pieces, and the thing is counted in crates: said in
		// its own unit, never guessed.
		return c.t("wa.unit.dozen_pack", "name", whatsapp.SafeText(name), "base", unitMany(base), "one", unitOne(base))
	}
	if base == "" {
		return c.t("wa.unit.unknown_count", "name", whatsapp.SafeText(name), "unit", unitOne(unit))
	}
	return c.t(key, "name", whatsapp.SafeText(name), "unit", unitOne(unit), "base", unitMany(base))
}

// countedAs says a line converted: "2 cartons = 80 pieces", "2 cartons =
// 80" for a thing with no unit.
func countedAs(n int64, unit string, qty int64, base string) string {
	out := fmt.Sprintf("%d %s = %d", n, unitWords(n, unit), qty)
	if base != "" {
		out += " " + unitWords(qty, base)
	}
	return out
}

// waUnitCommand answers "1 carton of Indomie is 40 pieces": kept for the
// thing, which must be the business's, counted or sold in the second unit
// when it says one. False when the words are not that.
func (s *Server) waUnitCommand(ctx context.Context, c *chat, text string) (bool, error) {
	// "forget order words zobo" (order_words.go), with the units' words.
	if done, err := s.waForgetOrderWords(ctx, c, text); done || err != nil {
		return done, err
	}
	m := unitIsRe.FindStringSubmatch(text)
	if m == nil || c.tenant.ID == uuid.Nil || c.p == nil {
		return false, nil
	}
	unit, name, base := unitOne(m[1]), strings.TrimSpace(m[2]), unitOne(m[4])
	per, err := strconv.ParseInt(m[3], 10, 64)
	if err != nil || per < 1 || per > 1_000_000 || unit == base {
		return false, nil //nolint:nilerr // not a size: these are not the words of one
	}
	if !c.p.Can(PermTableEdit) {
		return true, c.say(ctx, s, c.t("wa.stock.denied", "org", c.tenant.Name))
	}
	if moneyWords[strings.ToLower(m[4])] {
		// "1 carton of indomie is 8500 naira": a price, not how many.
		return true, c.say(ctx, s, c.t("wa.unit.money", "unit", unit, "name", whatsapp.SafeText(name)))
	}
	// The thing: one of the stock's or the catalogue's, by its name.
	type thing struct{ name, unit string }
	var found []thing
	seen := map[string]bool{}
	add := func(n, u string) {
		if k := matchKey(n); !seen[k] {
			seen[k] = true
			found = append(found, thing{n, u})
		}
	}
	if s.Stock.Ready() {
		if _, items, err := s.stockItems(s.waTablesCtx(ctx, c), c.tenant.ID); err == nil {
			for _, it := range matchStock(items, name) {
				add(it.Name, it.SaleUnit())
			}
		}
	}
	if len(found) == 0 {
		if items, err := s.catalogueFor(ctx, c.tenant.ID); err == nil {
			for _, it := range items {
				if matchKey(it.Name) == matchKey(name) || strings.Contains(matchKey(it.Name), matchKey(name)) {
					add(it.Name, it.Unit)
				}
			}
		}
	}
	switch {
	case len(found) == 0:
		return true, c.say(ctx, s, c.t("wa.shop.no_item", "name", whatsapp.SafeText(name)))
	case len(found) > 1:
		var names []string
		for _, f := range found {
			names = append(names, whatsapp.SafeText(f.name))
		}
		return true, c.say(ctx, s, c.t("wa.sale.which", "name", whatsapp.SafeText(name), "list", strings.Join(names, ", ")))
	}
	it := found[0]
	if it.unit != "" && !sameUnit(it.unit, base) {
		return true, c.say(ctx, s, c.t("wa.unit.not_its_unit", "name", whatsapp.SafeText(it.name), "unit", unitMany(it.unit)))
	}
	if it.unit == "" && (understanding.PackUnit(base) || measureUnit(base)) {
		// A thing with no unit is counted one by one: "1 bag of rice is 50
		// kg" would make each kg one rice. Its size is said in pieces, or
		// it is given its unit first.
		return true, c.say(ctx, s, c.t("wa.unit.no_unit", "name", whatsapp.SafeText(it.name), "unit", unit))
	}
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		return keepUnitTx(ctx, tx, c.tenant.ID, it.name, unit, per, c.p.Actor())
	}); err != nil {
		return true, err
	}
	return true, c.say(ctx, s, c.t("wa.unit.kept", "unit", unit, "name", whatsapp.SafeText(it.name), "per", strconv.FormatInt(per, 10),
		"base", unitMany(base)))
}

// convertDraftUnits puts each line of a customer's order said in another
// unit than its item is sold by into that one ("2 cartons" of a thing
// sold by the piece, 40 to a carton, is 80), by what the business told;
// with nothing told, how many is asked, the customer's words shown.
func convertDraftUnits(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, d *read.Draft, items []storefront.Item) error {
	return convertUnits(d, items, func(item, unit string) (int64, bool, error) { return unitPerTx(ctx, tx, tenant, item, unit) })
}

// convertUnits is convertDraftUnits with how big a unit of a thing is
// from perOf.
func convertUnits(d *read.Draft, items []storefront.Item, perOf func(item, unit string) (int64, bool, error)) error {
	units := map[string]string{}
	for _, it := range items {
		units[it.ID] = it.Unit
		for _, z := range it.Sizes {
			units[z.ID] = it.Unit
		}
	}
	for i := range d.Lines {
		l := &d.Lines[i]
		if l.ItemID == "" || l.SaidUnit == "" || l.SaidQuantity < 1 {
			continue
		}
		base := units[l.ItemID]
		qty, converted, known, err := unitCount(func(unit string) (int64, bool, error) { return perOf(l.Name, unit) }, base, l.SaidUnit, l.SaidQuantity)
		if err != nil {
			return err
		}
		said := fmt.Sprintf("%d %s", l.SaidQuantity, unitWords(l.SaidQuantity, l.SaidUnit))
		switch {
		case known && !converted:
			// In its own unit, or a count: as said.
		case known && qty <= read.MaxQuantity:
			l.Quantity, l.AskedFor = qty, said
			if l.Ask != nil && l.Ask.Kind == read.AskHowMany {
				l.Ask = nil
			}
		default:
			// Asked, the customer's words kept on the line until staff
			// answer (learnDraftUnit).
			l.Quantity, l.AskedFor = 0, said
			if base == "" {
				l.Ask = &read.Question{Kind: read.AskHowMany, About: l.Name,
					Text: fmt.Sprintf("They asked for %s. How many %s is that?", said, l.Name)}
			} else {
				l.Ask = &read.Question{Kind: read.AskHowMany, About: l.Name + " (" + unitMany(base) + ")",
					Text: fmt.Sprintf("They asked for %s. %s is sold by the %s: how many %s?", said, l.Name, unitOne(base), unitMany(base))}
			}
			continue
		}
		// Settled: the unit said is not asked or learnt again.
		l.SaidUnit, l.SaidQuantity = "", 0
	}
	return nil
}

// learnDraftUnit keeps how many of what an item is sold by one of the
// unit a customer said is, from staff's answer to how many it was ("2
// cartons" answered 80: 40 to a carton). Only an answer to that question
// teaches it: a later change of how many (80 cut to 60) is that order's
// alone.
func learnDraftUnit(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, l read.Line, quantity int64, by string) error {
	if l.SaidUnit == "" || l.SaidQuantity < 1 || quantity < l.SaidQuantity || quantity%l.SaidQuantity != 0 || l.ItemID == "" ||
		l.Ask == nil || l.Ask.Kind != read.AskHowMany {
		return nil
	}
	return keepUnitTx(ctx, tx, tenant, l.Name, l.SaidUnit, quantity/l.SaidQuantity, by)
}
