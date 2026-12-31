package api

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/understanding"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// An order to a supplier by its lines (docs/spec/understanding.md, phase
// 4): "order 20 bags of rice and 10 cartons of indomie from Dangote"
// drafts a purchase order of those lines from any supplier, each matched
// to the stock it adds to, as "order from Dangote" drafts what is low;
// it is shown and sent on Yes, as those are. The lines are read by the
// understanding engine's item reader. A line in another unit than its
// item is counted by is converted by what the business told
// (item_units.go), else asked for. Something not counted yet is said, not
// ordered. One line from a linked supplier, or lines not all in stock
// (a product by its size), is ordered from its price list instead
// (price_lists_chat.go).

// orderLinesRe reads "order|buy|get … from <supplier>".
var orderLinesRe = regexp.MustCompile(`(?is)^\s*(?:please\s+|pls\s+|abeg\s+)?(?:order|reorder|buy|get|i\s+need\s+to\s+order|i\s+want\s+to\s+order|we\s+need\s+to\s+order)\s+(.+?)\s+from\s+(.+?)(?:\s+(?:for\s+me|for\s+us|please|pls|today|tomorrow|asap|abeg))*\s*[.!]?\s*$`)

// orderWordRe is an order's own word ("order", "reorder"): "get" and
// "buy" from somewhere no supplier is called are not an order.
var orderWordRe = regexp.MustCompile(`(?i)\b(?:re)?order\b`)

// waOrderLines answers an order to a supplier by its lines; false when the
// words are not one (no line with how many), or they are one line from a
// linked supplier (its price list's order).
func (s *Server) waOrderLines(ctx context.Context, c *chat, text string) (bool, error) {
	m := orderLinesRe.FindStringSubmatch(text)
	if m == nil || !s.Purchases.Ready() || !s.Stock.Ready() {
		return false, nil
	}
	lines := understanding.Read(m[1], understanding.Options{}).Items(nil)
	counted := 0
	for _, l := range lines {
		if l.Quantity > 0 {
			counted++
		}
	}
	order := orderWordRe.MatchString(text[:strings.Index(text, m[1])])
	if counted == 0 && !order {
		return false, nil
	}
	list, err := s.chatSuppliers(ctx, c)
	if err != nil {
		return true, err
	}
	sup, names, err := stock.FindSupplier(list, m[2])
	if counted == 0 && (err == nil || len(names) > 0) {
		return false, nil
	}
	if err != nil && len(names) == 0 && (counted == 0 || !order) && !s.orderNamesShop(ctx, c, text) {
		// "get 2 bags of rice from the market": no supplier is named, nor
		// a business on Taskiem, so it is no order to one.
		return false, nil
	}
	if !c.p.Can(PermStorefrontManage) {
		return true, c.say(ctx, s, c.t("wa.supplier.denied", "org", c.tenant.Name))
	}
	if err != nil {
		if len(names) > 0 {
			return true, c.say(ctx, s, c.t("wa.order.which", "name", whatsapp.SafeText(m[2]), "list", whatsapp.SafeText(strings.Join(names, ", "))))
		}
		if counted == 0 {
			// "order tissue from Dangote Stores": how many is asked.
			return true, c.say(ctx, s, c.t("wa.order.how_many", "name", whatsapp.SafeText(m[1]), "supplier", whatsapp.SafeText(m[2])))
		}
		// No supplier of ours: a business on Taskiem of that name, its shop.
		link, said, err := s.shopNamed(ctx, c, m[2], text)
		if said || err != nil {
			return true, err
		}
		if link == uuid.Nil {
			return true, c.say(ctx, s, c.t("wa.order.no_supplier", "name", whatsapp.SafeText(m[2])))
		}
		if len(lines) == 1 && orderItemRe.MatchString(text) {
			// One line is ordered from its prices as a linked supplier's
			// is, a size among them (waOrderItem).
			c.pickShop(m[2], link)
			return false, nil
		}
		return true, s.shopOrder(ctx, c, link, m[1])
	}
	if sup.LinkID != nil && len(lines) == 1 {
		return false, nil
	}
	if sup.LinkID != nil {
		// Not connected, only what its shop sells is ordered.
		var l links.Link
		if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
			var err error
			l, err = links.GetTx(ctx, tx, *sup.LinkID)
			return err
		}); err != nil && !errors.Is(err, links.ErrNotFound) {
			return true, err
		} else if err == nil && l.State == links.Active && !l.Connected {
			return true, s.shopOrder(ctx, c, l.ID, m[1])
		}
	}
	items, err := s.Stock.Items(ctx, c.tenant.ID)
	if err != nil {
		return true, err
	}
	// From a linked supplier, lines that are not all the business's stock
	// may be one of its products by its size ("air max 90 43 black"): its
	// price list's order reads them.
	if sup.LinkID != nil {
		for _, l := range lines {
			if len(matchStock(items, l.Name)) == 0 {
				return false, nil
			}
		}
	}
	var asked []stock.PurchaseLine
	var unlisted []string
	for _, l := range lines {
		if l.Quantity < 1 {
			// "order 20 bags of rice and indomie": how many indomie is
			// asked, never taken as one.
			return true, c.say(ctx, s, c.t("wa.order.how_many", "name", whatsapp.SafeText(l.Name), "supplier", whatsapp.SafeText(sup.Name)))
		}
		qty := l.Quantity
		match := matchStock(items, l.Name)
		if len(match) > 1 {
			var exact []stock.Item
			for _, it := range match {
				if matchKey(it.Name) == matchKey(l.Name) {
					exact = append(exact, it)
				}
			}
			match = exact
		}
		switch len(match) {
		case 0:
			unlisted = append(unlisted, l.Name)
			continue
		case 1:
		default:
			var names []string
			for _, it := range match[:min(shopPickMax, len(match))] {
				names = append(names, whatsapp.SafeText(it.Name))
			}
			return true, c.say(ctx, s, c.t("wa.sale.which", "name", whatsapp.SafeText(l.Name), "list", strings.Join(names, ", ")))
		}
		it := match[0]
		if l.Unit != "" {
			// In another unit than it is counted by, or in a pack of a thing
			// with no unit: converted by what the business told, else asked.
			var known bool
			if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
				var err error
				qty, _, known, err = unitCount(func(u string) (int64, bool, error) { return unitPerTx(ctx, tx, c.tenant.ID, it.Name, u) },
					it.Unit, l.Unit, qty)
				return err
			}); err != nil {
				return true, err
			}
			if !known {
				return true, c.say(ctx, s, unitUnknown(c, "wa.order.unit_unknown", it.Name, l.Unit, it.Unit))
			}
		}
		asked = append(asked, stock.PurchaseLine{ItemID: it.ID, Quantity: qty})
	}
	if len(asked) == 0 {
		return true, c.say(ctx, s, c.t("wa.order.lines_unlisted", "names", whatsapp.SafeText(strings.Join(unlisted, ", ")), "first", whatsapp.SafeText(unlisted[0])))
	}
	ask := stock.DraftAsk{Supplier: sup.Name, Lines: asked, Actor: c.p.Actor(), Key: c.draftKey()}
	drafted, _, err := s.Purchases.DraftPurchase(ctx, c.tenant.ID, ask)
	if err == nil && c.byVoice() && slices.ContainsFunc(drafted, func(x stock.Purchase) bool { return x.Status != stock.Drafted }) {
		// Sent, or let go, since it was said: drafted anew.
		ask.Key = "wa-" + uuid.NewString()
		drafted, _, err = s.Purchases.DraftPurchase(ctx, c.tenant.ID, ask)
	}
	if err != nil {
		return true, err
	}
	if len(drafted) == 0 {
		return true, c.say(ctx, s, c.t("wa.order.none", "name", whatsapp.SafeText(sup.Name)))
	}
	note := ""
	if len(unlisted) > 0 {
		note = c.t("wa.order.lines_unlisted", "names", whatsapp.SafeText(strings.Join(unlisted, ", ")), "first", whatsapp.SafeText(unlisted[0]))
	}
	return true, s.orderAsk(ctx, c, []uuid.UUID{drafted[0].ID}, orderNote{Left: note})
}
