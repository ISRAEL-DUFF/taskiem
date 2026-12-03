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
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// How a business's things come (docs/spec/understanding.md, phase 4;
// item_units, migration 00840). "1 carton of Indomie is 40 pieces", told
// in the chat, or learnt when staff answer how many pieces a customer's
// "2 cartons" is, converts a sale or an order in that unit into the one
// the thing is sold or counted by. With none known, Taskiem asks; it
// never guesses a carton's size.

// unitOne is a unit as one, in lower case: "Cartons" is "carton".
func unitOne(u string) string { return strings.ToLower(stock.Singular(strings.TrimSpace(u))) }

// unitMany is a unit as several: "piece" is "pieces", "box" "boxes".
func unitMany(u string) string {
	u = unitOne(u)
	switch {
	case u == "":
		return ""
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
	err := tx.QueryRow(ctx, `SELECT per FROM item_units WHERE tenant_id = $1 AND item = $2 AND unit = $3`, tenant, matchKey(item), unitOne(unit)).Scan(&per)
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

// waUnitCommand answers "1 carton of Indomie is 40 pieces": kept for the
// thing, which must be the business's, counted or sold in the second unit
// when it says one. False when the words are not that.
func (s *Server) waUnitCommand(ctx context.Context, c *chat, text string) (bool, error) {
	m := unitIsRe.FindStringSubmatch(text)
	if m == nil || c.tenant.ID == uuid.Nil || c.p == nil {
		return false, nil
	}
	unit, name, base := unitOne(m[1]), strings.TrimSpace(m[2]), unitOne(m[4])
	per, err := strconv.ParseInt(m[3], 10, 64)
	if err != nil || per < 1 || per > 1_000_000 || unit == base {
		return false, nil
	}
	if !c.p.Can(PermTableEdit) {
		return true, c.say(ctx, s, c.t("wa.stock.denied", "org", c.tenant.Name))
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
		if base == "" || sameUnit(base, l.SaidUnit) {
			l.SaidUnit, l.SaidQuantity = "", 0
			continue
		}
		per, ok, err := perOf(l.Name, l.SaidUnit)
		if err != nil {
			return err
		}
		if ok && l.SaidQuantity*per <= read.MaxQuantity {
			l.Quantity = l.SaidQuantity * per
			if l.Ask != nil && l.Ask.Kind == read.AskHowMany {
				l.Ask = nil
			}
			continue
		}
		said := fmt.Sprintf("%d %s", l.SaidQuantity, unitOne(l.SaidUnit))
		if l.SaidQuantity > 1 {
			said = fmt.Sprintf("%d %s", l.SaidQuantity, unitMany(l.SaidUnit))
		}
		l.Quantity = 0
		l.Ask = &read.Question{Kind: read.AskHowMany, About: l.Name + " (" + unitMany(base) + ")",
			Text: fmt.Sprintf("They asked for %s. %s is sold by the %s: how many %s?", said, l.Name, unitOne(base), unitMany(base))}
	}
	return nil
}

// learnDraftUnit keeps how many of what an item is sold by one of the
// unit a customer said is, from staff's answer to how many it was ("2
// cartons" answered 80: 40 to a carton).
func learnDraftUnit(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, l read.Line, quantity int64, by string) error {
	if l.SaidUnit == "" || l.SaidQuantity < 1 || quantity < l.SaidQuantity || quantity%l.SaidQuantity != 0 || l.ItemID == "" {
		return nil
	}
	return keepUnitTx(ctx, tx, tenant, l.Name, l.SaidUnit, quantity/l.SaidQuantity, by)
}
