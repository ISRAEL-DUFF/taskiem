package api

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/productstock"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/understanding"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Stock by chat (docs/spec/stock.md §4): "add 50 cartons of Indomie at
// 8,500" adds an item or tops one up, "stock indomie" and "how many bags
// of rice do I have?" answer from the catalogue table, "stock" alone is
// the low list, "adjust rice -2 spoilt" corrects a count with a reason,
// and "stock rice 12" (a count) sets it. Each change is shown and written
// on yes, through the same functions as the web's (stock.go), as a
// movement. Seeing stock needs table.read, changing it table.edit;
// starting to keep stock where nothing does also needs storefront.manage.

// stockChat is a stock change being confirmed, kept on the session's
// chatShop.
type stockChat struct {
	Quantity int64  `json:"quantity,omitempty"`
	Unit     string `json:"unit,omitempty"`
	CostKobo *int64 `json:"cost_kobo,omitempty"`
	Change   int64  `json:"change,omitempty"`
	Note     string `json:"note,omitempty"`
	// Setup: nothing keeps stock yet; yes starts it.
	Setup bool `json:"setup,omitempty"`
	// Shown is the item's unit, as the answer says the count in it.
	Shown string `json:"shown,omitempty"`
	// Sale is a sale being confirmed.
	Sale *saleChat `json:"sale,omitempty"`
	// Purchase is a supplier or purchase step being confirmed
	// (whatsapp_purchases.go).
	Purchase *purchaseChat `json:"purchase,omitempty"`
	// Count is a count being taken (stock_counts.go).
	Count *countChat `json:"count,omitempty"`
	// SaleAsk is a sale waiting on a size (whatsapp_sizes.go).
	SaleAsk *saleAsk `json:"sale_ask,omitempty"`
	// CountAsk is a count waiting on a size (whatsapp_sizes.go).
	CountAsk *countSizeAsk `json:"count_ask,omitempty"`
	// Received: goods that came in ("received 12 air max 90"), received
	// against the item's supplier's open order once it is chosen.
	Received bool `json:"received,omitempty"`
	// From is the supplier they were said to come from, whoever the item
	// is usually bought from.
	From string `json:"from,omitempty"`
	// Material: something new counted in was answered No to "Do you sell
	// it?" (stock_new): a stock item with no product.
	Material bool `json:"material,omitempty"`
}

// waStockPartOff answers stock's own words when the business has the Stock
// part of Taskiem off: that is why they do nothing, not the person's role.
// "stock rice 12" stays the shop's word while the shop is on.
func (s *Server) waStockPartOff(ctx context.Context, c *chat, text, cmd string) (bool, error) {
	words := strings.Fields(cmd)
	if !s.Stock.Ready() || len(words) == 0 || c.p == nil {
		return false, nil
	}
	ours := cmd == "stock" || cmd == "low stock" || cmd == "stock low" || cmd == "count stock"
	if words[0] == "stock" && len(words) > 1 {
		_, err := strconv.ParseInt(words[len(words)-1], 10, 64)
		ours = err != nil || !s.chatAreas(ctx, c).On(areas.Storefront)
	}
	if a, ok := stock.ParseCountIn(text); ok && a.Unit != "" && words[0] == "add" {
		ours = true // "add 5 bags of salt"
	}
	if !ours {
		return false, nil
	}
	return true, c.say(ctx, s, c.t("wa.stock.part_off", "org", c.tenant.Name))
}

// waStockCommand acts on a stock command; false when cmd is not one (or
// stock is not kept on this platform), so the storefront's words answer.
func (s *Server) waStockCommand(ctx context.Context, c *chat, text, cmd string) (bool, error) {
	if !s.Stock.Ready() {
		return false, nil
	}
	words := strings.Fields(cmd)
	if len(words) == 0 {
		return false, nil
	}
	// Suppliers and purchase orders (K3).
	if done, err := s.waPurchaseCommand(ctx, c, text, cmd); done || err != nil {
		return done, err
	}
	// Counts, losses, prices and what is low in people's words (VC4,
	// stock_words.go); a sale while no stock is kept, as money in.
	if done, err := s.waStockWords(ctx, c, text); done || err != nil {
		return done, err
	}
	if done, err := s.waSaleNoStock(ctx, c, text); done || err != nil {
		return done, err
	}
	// "add 20 yards of ankara fabric", "stock in 5 cartons of Indomie":
	// counting in; something new asks Do you sell it? (stockAskAdd).
	if a, ok := stock.ParseCountIn(text); ok {
		return true, s.waStockAdd(ctx, c, a)
	}
	switch {
	case words[0] == "count" && (len(words) == 1 || len(words) > 2):
		// "count", asked item by item, or "count rice 12, indomie 40".
		return true, s.waStockCount(ctx, c, strings.Join(strings.Fields(text)[1:], " "))
	case (words[0] == "sold" || words[0] == "sell") && len(words) > 1:
		return true, s.waStockSale(ctx, c, strings.Join(strings.Fields(text)[1:], " "))
	case cmd == "stock" || cmd == "low stock" || cmd == "what is low" || cmd == "what's low":
		return true, s.waStockLow(ctx, c)
	case words[0] == "how" && len(words) > 2 && (words[1] == "many" || words[1] == "much"):
		if owingRe.MatchString(strings.TrimSpace(strings.TrimRight(strings.TrimSpace(text), "?!."))) {
			// "how much is Bisi owing?": what a customer owes (VC3).
			return false, nil
		}
		name, ok := stock.ParseHowMany(text)
		if !ok {
			return false, nil
		}
		if notAnItem.MatchString(name) {
			// "how much money came in", "how much do I owe Dangote": asked
			// of the business, unless an item is called that.
			if ok, err := s.stockHas(ctx, c, name); err != nil || !ok {
				return false, err
			}
		}
		return true, s.waStockShow(ctx, c, name)
	case words[0] == "stock" && len(words) >= 2:
		if _, err := strconv.ParseInt(words[len(words)-1], 10, 64); err == nil && len(words) > 2 {
			// "stock rice 12": a count, the storefront's word. Whoever only
			// keeps the stock, and what is not sold, count as "count rice 12".
			args := strings.Join(strings.Fields(text)[1:], " ")
			if only, err := s.countsOnly(ctx, c, args); err != nil || !only {
				return false, err
			}
			return true, s.waStockCount(ctx, c, args)
		} else if err == nil {
			return false, nil
		}
		return true, s.waStockShow(ctx, c, strings.Join(strings.Fields(text)[1:], " "))
	case words[0] == "adjust":
		return true, s.waStockAdjust(ctx, c, strings.Join(strings.Fields(text)[1:], " "))
	case len(words) > 2 && words[0] == "show" && words[1] == "me":
		// "show me sneakers": a category; anything else is not this.
		return s.waStockCategoryAsked(ctx, c, strings.Join(strings.Fields(text)[2:], " "))
	case len(words) <= 3:
		// A category's name alone: "sneakers", "soft drinks".
		return s.waStockCategoryAsked(ctx, c, text)
	}
	return false, nil
}

// categoryPage is how many of a category's items one message lists.
const categoryPage = 10

// countsOnly reports whether "stock <item> <n>" is a stock count alone: c may
// not change the shop (a cashier), the shop is off, or the item is only used
// and in no catalogue.
func (s *Server) countsOnly(ctx context.Context, c *chat, args string) (bool, error) {
	if !c.p.Can(PermStorefrontManage) {
		return c.p.Can(PermTableEdit), nil
	}
	if !s.chatAreas(ctx, c).On(areas.Storefront) {
		return true, nil
	}
	_, items, err := s.stockItems(s.waTablesCtx(ctx, c), c.tenant.ID)
	if err != nil {
		return false, nil //nolint:nilerr // the storefront's words say what is wrong
	}
	f := strings.Fields(args)
	match := matchStock(items, strings.Join(f[:len(f)-1], " "))
	return len(match) > 0 && !slices.ContainsFunc(match, func(it stock.Item) bool { return !it.Material }), nil
}

// stockCategory is the category a name asks for, as the items spell it,
// a plural or singular alike; "" when none matches.
func stockCategory(items []stock.Item, name string) string {
	want := matchKey(name)
	if want == "" {
		return ""
	}
	for _, it := range items {
		if it.Category == "" {
			continue
		}
		k := matchKey(it.Category)
		if k == want || matchKey(stock.Singular(it.Category)) == matchKey(stock.Singular(name)) {
			return it.Category
		}
	}
	return ""
}

// inCategory is a category's items, by name.
func inCategory(items []stock.Item, category string) []stock.Item {
	var out []stock.Item
	for _, it := range items {
		if it.Category != "" && matchKey(it.Category) == matchKey(category) {
			out = append(out, it)
		}
	}
	return out
}

// waStockCategoryAsked lists a category's items when the words name one;
// false when they do not (or the catalogue keeps no categories), so the
// other words answer. Nothing is read unless the catalogue has a category
// column.
func (s *Server) waStockCategoryAsked(ctx context.Context, c *chat, name string) (bool, error) {
	name = strings.Trim(strings.TrimSpace(name), "?!.")
	if name == "" || !c.p.Can(PermTableRead) {
		return false, nil
	}
	sh, err := s.stockShopOf(s.waTablesCtx(ctx, c), c.tenant.ID)
	switch {
	case errors.Is(err, errStockOff):
		return false, nil // no stock kept: no categories either
	case err != nil:
		return false, err
	case sh.cols().Category == "":
		return false, nil
	}
	_, items, ok, err := s.stockChatItems(ctx, c)
	if !ok || err != nil {
		return true, err
	}
	cat := stockCategory(items, name)
	if cat == "" {
		return false, nil
	}
	return true, s.waStockCategoryPage(ctx, c, items, cat, 0)
}

// waStockCategoryPage says a page of a category's items, each with its
// count and whether it is low, and keeps the place for *more*.
func (s *Server) waStockCategoryPage(ctx context.Context, c *chat, items []stock.Item, category string, from int) error {
	in := inCategory(items, category)
	from = min(from, len(in))
	end := min(from+categoryPage, len(in))
	lines := make([]string, 0, end-from)
	for _, it := range in[from:end] {
		line := "• " + whatsapp.SafeText(it.Name)
		if it.Stock != nil {
			line += ": " + whatsapp.SafeText(it.Quantity(*it.Stock))
			if it.Low() {
				line += " " + c.t("wa.stock.low_tag")
			}
		}
		lines = append(lines, line)
	}
	msg := c.t("wa.stock.category", "category", whatsapp.SafeText(category), "count", strconv.Itoa(len(in)), "list", strings.Join(lines, "\n"))
	if end < len(in) {
		if err := s.saveSession(ctx, c, stateCollecting, chatData{Shop: &chatShop{Action: "stock_category", Category: category, From: end}}, waPendingTTL); err != nil {
			return err
		}
		msg += "\n\n" + c.t("wa.stock.category_more")
	} else if c.state != stateIdle {
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
	}
	return c.say(ctx, s, msg)
}

// waStockCategoryReply takes a message while a category's list is kept:
// *more* is the next page; anything else lets the list go (false).
func (s *Server) waStockCategoryReply(ctx context.Context, c *chat, cmd string) (bool, error) {
	sh := c.data.Shop
	if cmd == "more" || cmd == "next" {
		_, items, ok, err := s.stockChatItems(ctx, c)
		if !ok || err != nil {
			return true, err
		}
		return true, s.waStockCategoryPage(ctx, c, items, sh.Category, sh.From)
	}
	return false, s.saveSession(ctx, c, stateIdle, chatData{}, 0)
}

// stockChatItems reads the business's items for a chat, or says why it
// cannot (ok false).
func (s *Server) stockChatItems(ctx context.Context, c *chat) (stockShop, []stock.Item, bool, error) {
	sh, items, err := s.stockItems(s.waTablesCtx(ctx, c), c.tenant.ID)
	switch {
	case errors.Is(err, errStockOff):
		return sh, nil, false, c.say(ctx, s, c.t("wa.stock.off", "org", c.tenant.Name))
	case err != nil:
		s.Logger.Warn("chat: reading stock", "tenant", c.tenant.ID, "err", err)
		return sh, nil, false, c.say(ctx, s, c.t("wa.table.unavailable"))
	}
	return sh, items, true, nil
}

// stockChatItemsIfKept is stockChatItems for a chat about what the business
// buys: one that keeps no stock yet has no items, and buys all the same.
func (s *Server) stockChatItemsIfKept(ctx context.Context, c *chat) ([]stock.Item, bool, error) {
	if _, err := s.stockShopOf(s.waTablesCtx(ctx, c), c.tenant.ID); errors.Is(err, errStockOff) {
		return nil, true, nil
	}
	_, items, ok, err := s.stockChatItems(ctx, c)
	return items, ok, err
}

// matchStock finds items by name as the storefront's words do, a unit's
// plural or singular alike.
func matchStock(items []stock.Item, name string) []stock.Item {
	cat := make([]storefront.Item, len(items))
	for i, it := range items {
		cat[i] = storefront.Item{ID: it.ID, Name: it.Name}
	}
	found := matchItems(cat, name)
	if len(found) == 0 && stock.Singular(name) != name {
		found = matchItems(cat, stock.Singular(name))
	}
	out := make([]stock.Item, 0, len(found))
	for _, f := range found {
		for _, it := range items {
			if it.ID == f.ID {
				out = append(out, it)
			}
		}
	}
	if len(out) == 0 {
		// The name on the Stock page of what is sold under another name:
		// "Pepper soup", sold as "Goat pepper soup, bowl".
		out = byStockName(items, name)
	}
	held := stockHolders(items, out)
	// "air max 90 size 42", "air max 90 black": a product sold in sizes
	// named with values said after it.
	if len(held) == 0 {
		if product, have, ok := findSized(items, name); ok {
			// A value it does not have ("air max 90 45 black"): none, never
			// the one size the rest of the words leave.
			if unknownWords(product, name) != "" {
				return nil
			}
			return narrowSizes(items, product.ID, have)
		}
	}
	return held
}

// byStockName finds the products counted by a stock item called name, or by
// one whose name starts so.
func byStockName(items []stock.Item, name string) []stock.Item {
	cat := make([]storefront.Item, 0, len(items))
	for _, it := range items {
		if it.CountedAs != "" && !strings.EqualFold(it.CountedAs, it.Name) {
			cat = append(cat, storefront.Item{ID: it.ID, Name: it.CountedAs})
		}
	}
	found := matchItems(cat, name)
	if len(found) == 0 && stock.Singular(name) != name {
		found = matchItems(cat, stock.Singular(name))
	}
	var out []stock.Item
	for _, f := range found {
		for _, it := range items {
			if it.ID == f.ID {
				out = append(out, it)
			}
		}
	}
	return out
}

// stockHolders narrows matches to the items that hold stock: a product
// sold in sizes and colours keeps none of its own, so it stands for its
// sizes and colours on sale; one taken off sale is offered nowhere.
func stockHolders(items, match []stock.Item) []stock.Item {
	out := make([]stock.Item, 0, len(match))
	seen := map[string]bool{}
	add := func(it stock.Item) {
		if !seen[it.ID] && !it.Retired() {
			seen[it.ID] = true
			out = append(out, it)
		}
	}
	for _, it := range match {
		if !it.HasSizes() {
			add(it)
			continue
		}
		for _, v := range items {
			if v.VariantOf == it.ID {
				add(v)
			}
		}
	}
	return out
}

// sizesOfOne is the product whose sizes and colours all the matches are,
// when they are several of one product's.
func sizesOfOne(items, match []stock.Item) (stock.Item, bool) {
	if len(match) < 2 || match[0].VariantOf == "" {
		return stock.Item{}, false
	}
	for _, it := range match {
		if it.VariantOf != match[0].VariantOf {
			return stock.Item{}, false
		}
	}
	for _, it := range items {
		if it.ID == match[0].VariantOf {
			return it, true
		}
	}
	return stock.Item{}, false
}

// whichSizeOf asks for the size and colour by name, when a product has
// more than a list shows: "Air Max 90 comes in 33 sizes and colours. Say
// which, like stock Air Max 90 – 42, Black".
func whichSizeOf(c *chat, product string, n int, example string) string {
	return c.t("wa.stock.which_size", "name", whatsapp.SafeText(product), "count", strconv.Itoa(n), "example", whatsapp.SafeText(example))
}

// stockPick offers a numbered list when several items match.
func (s *Server) stockPick(ctx context.Context, c *chat, sh *chatShop, match []stock.Item) error {
	// Several sizes of one product: asked one choice at a time.
	if done, err := s.sizedPick(ctx, c, sh, sh.Name, match); done || err != nil {
		return err
	}
	for _, it := range match[:min(shopPickMax, len(match))] {
		sh.Pick = append(sh.Pick, shopChoice{Row: it.ID, Name: it.Name})
	}
	if err := s.saveSession(ctx, c, stateCollecting, chatData{Shop: sh}, waPendingTTL); err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.shop.which_item", "list", numberedChoices(sh.Pick)))
}

// waStockPick takes the number of an item from the list offered.
func (s *Server) waStockPick(ctx context.Context, c *chat, text string) error {
	sh := c.data.Shop
	n := pickedOf(text, choiceNames(sh.Pick))
	if n == 0 {
		return c.say(ctx, s, c.t("wa.shop.pick_again", "list", numberedChoices(sh.Pick)))
	}
	chosen := sh.Pick[n-1]
	_, items, ok, err := s.stockChatItems(ctx, c)
	if !ok || err != nil {
		return err
	}
	for _, it := range items {
		if it.ID == chosen.Row {
			sh.Pick = nil
			switch sh.Action {
			case "stock_show":
				if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
					return err
				}
				return s.stockSay(ctx, c, it)
			case "stock_add":
				return s.stockAddChosen(ctx, c, sh, it)
			case "stock_adjust":
				return s.stockAskAdjust(ctx, c, sh, it)
			}
		}
	}
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.shop.no_item", "name", whatsapp.SafeText(chosen.Name)))
}

// waStockShow answers "stock <item>" and "how many <item>": the count,
// the unit, and the last movement.
func (s *Server) waStockShow(ctx context.Context, c *chat, name string) error {
	if !c.p.Can(PermTableRead) {
		return c.say(ctx, s, c.t("wa.stock.denied_read", "org", c.tenant.Name))
	}
	_, items, ok, err := s.stockChatItems(ctx, c)
	if !ok || err != nil {
		return err
	}
	match := matchStock(items, name)
	// "stock sneakers": a category's items, unless an item is called that.
	if cat := stockCategory(items, name); cat != "" && (len(match) != 1 || matchKey(match[0].Name) != matchKey(name)) {
		return s.waStockCategoryPage(ctx, c, items, cat, 0)
	}
	// "stock Air Max 90": its sizes and colours in words, when only the
	// product is named.
	if product, one := sizesOfOne(items, match); one {
		if _, have, found := findSized(items, name); !found || len(have) == 0 {
			return c.say(ctx, s, sizesGrid(c, product, sizesOnSale(items, product.ID)))
		}
	}
	switch {
	case len(match) == 0:
		if done, err := s.sizeNotSold(ctx, c, items, name); done || err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.shop.no_item", "name", whatsapp.SafeText(name)))
	case len(match) > 1:
		return s.stockPick(ctx, c, &chatShop{Action: "stock_show", Name: name}, match)
	}
	return s.stockSay(ctx, c, match[0])
}

func (s *Server) stockSay(ctx context.Context, c *chat, it stock.Item) error {
	name := whatsapp.SafeText(it.Name)
	if it.Stock == nil {
		return c.say(ctx, s, c.t("wa.stock.no_count", "name", name))
	}
	msg := c.t("wa.stock.count", "name", name, "count", whatsapp.SafeText(it.Quantity(*it.Stock)))
	if it.Low() {
		msg += " " + c.t("wa.stock.is_low", "level", strconv.FormatInt(*it.Reorder, 10))
	}
	var last []stock.Movement
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		last, err = stock.ListTx(ctx, tx, c.tenant.ID, stock.Filter{ItemID: it.ID, Limit: 1})
		return err
	}); err != nil {
		return err
	}
	if len(last) == 1 {
		msg += "\n" + c.t("wa.stock.last", "what", stockWhat(c, it, last[0]), "when", stockWhen(last[0]))
	}
	if err := c.say(ctx, s, msg); err != nil {
		return err
	}
	// In the Taskiem chat, Reorder under it (chat_stock_cards.go).
	s.sayReorderCard(ctx, c, it)
	return nil
}

// stockWhat says a movement in a few words: "sold 2 bags", "order
// AK-7QX4KD: 1".
func stockWhat(c *chat, it stock.Item, m stock.Movement) string {
	n := int64(0)
	switch {
	case m.Change != nil:
		n = *m.Change
	case m.Delta != nil:
		n = *m.Delta
	case m.SetTo != nil:
		n = *m.SetTo
	}
	if n < 0 {
		n = -n
	}
	qty := whatsapp.SafeText(it.Quantity(n))
	if m.Reason == stock.Count {
		qty = whatsapp.SafeText(it.Quantity(*m.SetTo))
	}
	reason := m.Reason
	if reason == stock.Adjustment && (m.Change != nil && *m.Change < 0 || m.Change == nil && m.Delta != nil && *m.Delta < 0) {
		reason += "_down"
	}
	return c.t("wa.stock.reason_"+reason, "qty", qty, "reference", whatsapp.SafeText(m.Reference))
}

func stockWhen(m stock.Movement) string {
	at := m.CreatedAt
	if m.DoneAt != nil {
		at = *m.DoneAt
	}
	at = at.In(storefront.Lagos)
	now := time.Now().In(storefront.Lagos)
	if at.Year() == now.Year() && at.YearDay() == now.YearDay() {
		return at.Format("15:04")
	}
	return at.Format("2 Jan 15:04")
}

// waStockLow answers "stock": the items at or below their reorder level,
// with what to order.
func (s *Server) waStockLow(ctx context.Context, c *chat) error {
	if !c.p.Can(PermTableRead) {
		return c.say(ctx, s, c.t("wa.stock.denied_read", "org", c.tenant.Name))
	}
	_, items, ok, err := s.stockChatItems(ctx, c)
	if !ok || err != nil {
		return err
	}
	levels := 0
	for _, it := range items {
		if it.Reorder != nil {
			levels++
		}
	}
	if levels == 0 {
		return c.say(ctx, s, c.t("wa.stock.no_levels", "items", strconv.Itoa(len(items)))+s.waLink(c, "/storefront/stock"))
	}
	low := stock.Low(items)
	if len(low) == 0 {
		return c.say(ctx, s, c.t("wa.stock.none_low", "items", strconv.Itoa(len(items))))
	}
	lines := []string{c.t("wa.stock.low_title")}
	for i, it := range low {
		if i == 10 {
			lines = append(lines, c.t("wa.stock.low_more", "count", strconv.Itoa(len(low)-10)))
			break
		}
		lines = append(lines, c.t("wa.stock.low_line", "name", whatsapp.SafeText(it.Name), "count", whatsapp.SafeText(it.Quantity(*it.Stock)),
			"level", strconv.FormatInt(*it.Reorder, 10), "suggest", whatsapp.SafeText(it.Quantity(it.Suggest()))))
	}
	if err := c.say(ctx, s, strings.Join(lines, "\n")); err != nil {
		return err
	}
	// In the Taskiem chat, the grouped card under it (chat_stock_cards.go).
	s.sayLowStockCard(ctx, c, items)
	return nil
}

// waStockAdd answers "add 50 cartons of Indomie at 8,500": an item added,
// or goods received on one there, shown first.
func (s *Server) waStockAdd(ctx context.Context, c *chat, a stock.Added) error {
	return s.waStockAddFrom(ctx, c, a, false)
}

// waStockAddFrom is waStockAdd; received, the goods came from a supplier
// ("received …"): the item chosen is received against its open order.
func (s *Server) waStockAddFrom(ctx context.Context, c *chat, a stock.Added, received bool) error {
	if !c.p.Can(PermTableEdit) {
		return c.say(ctx, s, c.t("wa.stock.denied", "org", c.tenant.Name))
	}
	sh := &chatShop{Action: "stock_add", Name: a.Name, Stock: &a.Quantity, Old: a.Unit}
	sh.StockChat = &stockChat{Quantity: a.Quantity, Unit: a.Unit, CostKobo: a.CostKobo, Received: received, From: a.From}
	_, items, err := s.stockItems(s.waTablesCtx(ctx, c), c.tenant.ID)
	if errors.Is(err, errStockOff) {
		if !c.p.Can(PermStorefrontManage) {
			return c.say(ctx, s, c.t("wa.stock.off_denied", "org", c.tenant.Name))
		}
		sh.StockChat.Setup = true
		return s.stockAskAdd(ctx, c, sh, nil)
	}
	if err != nil {
		s.Logger.Warn("chat: reading stock", "tenant", c.tenant.ID, "err", err)
		return c.say(ctx, s, c.t("wa.table.unavailable"))
	}
	match := matchStock(items, a.Name)
	var exact []stock.Item
	for _, it := range match {
		if matchKey(it.Name) == matchKey(a.Name) || matchKey(it.Name) == matchKey(stock.Singular(a.Name)) {
			exact = append(exact, it)
		}
	}
	switch {
	case len(exact) == 1:
		return s.stockAskAdd(ctx, c, sh, &exact[0])
	case len(match) == 1:
		return s.stockAskAdd(ctx, c, sh, &match[0])
	case len(match) > 1:
		return s.stockPick(ctx, c, sh, match)
	}
	if done, err := s.sizeNotSold(ctx, c, items, a.Name); done || err != nil {
		return err
	}
	return s.stockAskAdd(ctx, c, sh, nil)
}

// unitsIn is how many of an item's own unit n of another are ("2 cartons"
// of a thing counted by the piece), by what the business told. did false
// when nothing is to be converted; known false when nothing was told.
func (s *Server) unitsIn(ctx context.Context, c *chat, it stock.Item, unit string, n int64) (qty int64, did, known bool, err error) {
	err = chatTx(ctx, s, c, func(tx pgx.Tx) error {
		per := func(u string) (int64, bool, error) { return unitPerTx(ctx, tx, c.tenant.ID, it.Name, u) }
		if it.Unit == "" {
			p, ok, err := per(unit)
			qty, did, known = n*p, ok && p > 0, true
			return err
		}
		var err error
		qty, did, known, err = unitCount(per, it.Unit, unit, n)
		return err
	})
	return qty, did, known, err
}

// stockAskAdd shows an add: goods received on an item, or something new
// (it nil), which asks one question, Do you sell it? (what-a-business-buys
// §4.5): yes adds a product counted by a new stock item, no a material.
func (s *Server) stockAskAdd(ctx context.Context, c *chat, sh *chatShop, it *stock.Item) error {
	in := sh.StockChat
	cost := ""
	if in.CostKobo != nil {
		cost = c.t("wa.stock.at_cost", "price", storefront.FormatNaira(*in.CostKobo))
	}
	if it == nil {
		qty := whatsapp.SafeText((stock.Item{Unit: in.Unit}).Quantity(in.Quantity))
		key := "wa.stock.ask_sell"
		if in.Setup {
			key = "wa.stock.ask_sell_first"
		}
		sh.Row, sh.Action, sh.Nonce = "", "stock_new", uuid.NewString()
		if err := s.saveSession(ctx, c, stateConfirming, chatData{Shop: sh}, waPendingTTL); err != nil {
			return err
		}
		return c.say(ctx, s, c.t(key, "name", whatsapp.SafeText(sh.Name), "qty", qty, "cost", cost)+"\n\n"+c.t("wa.stock.sell_how"), sellButtons(c)...)
	}
	sh.Row, sh.Name = it.ID, it.Name
	// A product using more than one of its stock item ("Rice 1kg" uses
	// 1000 g) is counted in as a purchase line of it is (stock.ReceiveTx):
	// its stock item moves by the quantity times the uses, in the stock
	// item's own unit, which the pack's word ("bags") does not change.
	uses := max(it.Uses, 1)
	converted := ""
	if in.Unit != "" && uses == 1 && !sameUnit(in.Unit, it.Unit) {
		// "2 cartons" in of a thing counted by the piece: converted by what
		// the business told, as a sale is; with nothing told, asked, never
		// guessed. A thing with no unit told nothing takes the unit said.
		qty, did, known, err := s.unitsIn(ctx, c, *it, in.Unit, in.Quantity)
		if err != nil {
			return err
		}
		switch {
		case !known:
			if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
				return err
			}
			return c.say(ctx, s, unitUnknown(c, "wa.unit.unknown", it.Name, in.Unit, it.Unit))
		case did && qty > stock.MaxDelta:
			return c.say(ctx, s, c.t("wa.stock.adjust_how"))
		case did:
			converted = countedAs(in.Quantity, in.Unit, qty, it.Unit)
			if in.CostKobo != nil {
				// Paid so much a carton: so much a piece, to the kobo.
				one := (*in.CostKobo*in.Quantity + qty/2) / qty
				in.CostKobo, cost = &one, ""
				if one > 0 {
					cost = c.t("wa.stock.at_cost", "price", storefront.FormatNaira(one))
				} else {
					in.CostKobo = nil
				}
			}
			in.Quantity, in.Unit = qty, ""
		}
	}
	if in.Unit == "" || it.Unit != "" || uses > 1 {
		in.Unit = ""
	}
	unitItem := *it
	if unitItem.Unit == "" {
		unitItem.Unit = in.Unit
	}
	in.Shown = unitItem.Unit
	qty := unitItem.Quantity(in.Quantity)
	if uses > 1 {
		qty = strconv.FormatInt(in.Quantity, 10) + " × " + unitItem.Quantity(uses)
	}
	from, to := "?", "?"
	if it.Stock != nil {
		from, to = unitItem.Quantity(*it.Stock), unitItem.Quantity(*it.Stock+in.Quantity*uses)
	}
	text := c.t("wa.stock.confirm_topup", "name", whatsapp.SafeText(it.Name), "qty", whatsapp.SafeText(qty),
		"from", whatsapp.SafeText(from), "to", whatsapp.SafeText(to), "cost", cost)
	if converted != "" {
		text += "\n" + c.t("wa.sale.converted", "list", converted)
	}
	return s.shopAsk(ctx, c, sh, text)
}

// sellButtons answer Do you sell it?
func sellButtons(c *chat) []whatsapp.Button {
	return []whatsapp.Button{{ID: "yes", Title: c.t("button.yes_sell")}, {ID: "no", Title: c.t("button.no_sell")}, {ID: "cancel", Title: c.t("button.cancel")}}
}

// waStockSellReply takes the answer to Do you sell it?: yes a product, no
// a material, each counted in on the answer; anything else asks again.
func (s *Server) waStockSellReply(ctx context.Context, c *chat, cmd string) error {
	sh := c.data.Shop
	switch cmd {
	case "yes", "y":
		sh.StockChat.Material = false
	case "no", "n":
		sh.StockChat.Material = true
	default:
		return c.say(ctx, s, c.t("wa.stock.sell_reminder", "name", whatsapp.SafeText(sh.Name)), sellButtons(c)...)
	}
	return s.waStockApply(ctx, c)
}

// waStockAdjust answers "adjust rice -2 spoilt".
func (s *Server) waStockAdjust(ctx context.Context, c *chat, args string) error {
	if !c.p.Can(PermTableEdit) {
		return c.say(ctx, s, c.t("wa.stock.denied", "org", c.tenant.Name))
	}
	a, unit, ok := adjustSaid(args)
	if !ok {
		return c.say(ctx, s, c.t("wa.stock.adjust_how"))
	}
	_, items, ok, err := s.stockChatItems(ctx, c)
	if !ok || err != nil {
		return err
	}
	sh := &chatShop{Action: "stock_adjust", Name: a.Name, StockChat: &stockChat{Change: a.Change, Note: a.Note, Unit: unit}}
	match := matchStock(items, a.Name)
	if u, rest, said := unitOfName(a.Name); len(match) == 0 && unit == "" && said {
		// "1 glass of chapman lost": a unit of the business's own, never
		// before an item whose name has the words ("Leg of lamb").
		if m := matchStock(items, rest); len(m) > 0 {
			match, a.Name, sh.Name, sh.StockChat.Unit = m, rest, rest, u
		}
	}
	switch {
	case len(match) == 0:
		if done, err := s.sizeNotSold(ctx, c, items, a.Name); done || err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.shop.no_item", "name", whatsapp.SafeText(a.Name)))
	case len(match) > 1:
		return s.stockPick(ctx, c, sh, match)
	}
	return s.stockAskAdjust(ctx, c, sh, match[0])
}

func (s *Server) stockAskAdjust(ctx context.Context, c *chat, sh *chatShop, it stock.Item) error {
	sh.Row, sh.Name = it.ID, it.Name
	in := sh.StockChat
	in.Shown = it.Unit
	converted := ""
	if in.Unit != "" && it.Uses <= 1 {
		// "2 cartons" of a thing counted by the piece: converted by what
		// the business told, else asked, never guessed.
		n := in.Change
		if n < 0 {
			n = -n
		}
		var qty int64
		var did, known bool
		if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
			var err error
			qty, did, known, err = unitCount(func(u string) (int64, bool, error) { return unitPerTx(ctx, tx, c.tenant.ID, it.Name, u) },
				it.Unit, in.Unit, n)
			return err
		}); err != nil {
			return err
		}
		if !known {
			if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
				return err
			}
			return c.say(ctx, s, unitUnknown(c, "wa.unit.unknown", it.Name, in.Unit, it.Unit))
		}
		if did {
			if qty > stock.MaxDelta {
				return c.say(ctx, s, c.t("wa.stock.adjust_how"))
			}
			converted = countedAs(n, in.Unit, qty, it.Unit)
			if in.Change < 0 {
				qty = -qty
			}
			in.Change = qty
		}
		in.Unit = ""
	}
	change := it.Quantity(in.Change)
	if in.Change > 0 {
		change = "+" + change
	}
	from, to := "?", "?"
	if it.Stock != nil {
		from, to = it.Quantity(*it.Stock), it.Quantity(max(0, *it.Stock+in.Change))
	}
	note := in.Note
	if note == "" {
		note = c.t("wa.stock.no_reason")
	}
	text := c.t("wa.stock.confirm_adjust", "name", whatsapp.SafeText(it.Name), "change", whatsapp.SafeText(change),
		"from", whatsapp.SafeText(from), "to", whatsapp.SafeText(to), "note", whatsapp.SafeText(note))
	if converted != "" {
		text += "\n" + c.t("wa.sale.converted", "list", converted)
	}
	return s.shopAsk(ctx, c, sh, text)
}

// lossWords say stock was lost: a count said with them, unsigned, is
// taken off ("2 cartons indomie spoilt").
var lossWords = map[string]bool{"spoilt": true, "spoiled": true, "spoil": true, "damaged": true, "expired": true, "missing": true,
	"stolen": true, "broken": true, "lost": true, "rotten": true, "wasted": true, "bad": true, "theft": true,
	"used": true, "consumed": true}

// adjustLeadRe reads a count corrected that starts with how many: "2
// cartons indomie spoilt", "-3 bags of rice missing".
var adjustLeadRe = regexp.MustCompile(`(?i)^\s*([+\-−]?)(\d[\d,]*)\s+(.+)$`)

// signedRe finds a signed number among words: "-2", "+3".
var signedRe = regexp.MustCompile(`(?:^|\s)[+\-−]\d`)

// adjustSaid reads the words after "adjust": as stock.ParseAdjust does
// ("rice -2 spoilt", "indomie -2 cartons spoilt"), or with how many and
// its unit first ("2 cartons indomie spoilt", unsigned taken off when
// the reason is a loss); the unit said is kept ("" for none), to convert
// by the item's.
func adjustSaid(args string) (stock.Adjusted, string, bool) {
	// A signed number after the first word is how many ("33 export -2
	// spoilt"): the number first is the name's then.
	if m := adjustLeadRe.FindStringSubmatch(args); m != nil && !signedRe.MatchString(m[3]) {
		n, err := strconv.ParseInt(strings.ReplaceAll(m[2], ",", ""), 10, 64)
		if err != nil || n == 0 || n > stock.MaxDelta {
			return stock.Adjusted{}, "", false
		}
		rest := strings.Fields(m[3])
		unit := ""
		if len(rest) > 1 && understanding.UnitOne(rest[0]) != "" {
			unit, rest = rest[0], rest[1:]
			if len(rest) > 1 && strings.EqualFold(rest[0], "of") {
				rest = rest[1:]
			}
		}
		// The name runs to the first word of why.
		name, note := rest, []string(nil)
		for i, w := range rest {
			if i > 0 && lossWords[strings.ToLower(strings.Trim(w, ".,!"))] {
				name, note = rest[:i], rest[i:]
				break
			}
		}
		a := stock.Adjusted{Name: strings.Join(name, " "), Change: n, Note: strings.Trim(strings.Join(note, " "), " -:,.")}
		switch {
		case m[1] == "-" || m[1] == "−":
			a.Change = -n
		case m[1] == "" && len(note) > 0:
			a.Change = -n
		}
		if a.Name == "" || len([]rune(a.Note)) > 200 {
			return stock.Adjusted{}, "", false
		}
		return a, unit, true
	}
	a, ok := stock.ParseAdjust(args)
	if !ok {
		return a, "", false
	}
	// "indomie -2 cartons spoilt": the unit after how many.
	f := strings.Fields(strings.TrimSpace(args))
	for i := len(strings.Fields(a.Name)); i+1 < len(f); i++ {
		if strings.ContainsAny(f[i], "0123456789") {
			if understanding.UnitOne(f[i+1]) != "" {
				return a, f[i+1], true
			}
			break
		}
	}
	return a, "", true
}

// unitOfName splits "glass of chapman" into its unit and the thing.
func unitOfName(name string) (unit, rest string, ok bool) {
	f := strings.Fields(name)
	if len(f) < 3 || !strings.EqualFold(f[1], "of") {
		return "", "", false
	}
	return f[0], strings.Join(f[2:], " "), true
}

// waStockApply writes a confirmed stock change.
func (s *Server) waStockApply(ctx context.Context, c *chat) error {
	sh := c.data.Shop
	in := sh.StockChat
	if in != nil && in.Purchase != nil {
		return s.waPurchaseApply(ctx, c)
	}
	if in != nil && in.Count != nil {
		return s.waStockCountApply(ctx, c)
	}
	if sh.Action == "stock_sale" && in != nil && in.Sale != nil && c.p.Can(PermTableEdit) {
		if !s.limiter("wa-shop:"+c.addr, 20*time.Second, 10).Allow() {
			return c.say(ctx, s, c.t("wa.shop.too_many"))
		}
		return s.waStockSaleApply(ctx, c)
	}
	if !c.p.Can(PermTableEdit) || in == nil {
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.stock.denied", "org", c.tenant.Name))
	}
	if !s.limiter("wa-shop:"+c.addr, 20*time.Second, 10).Allow() {
		return c.say(ctx, s, c.t("wa.shop.too_many"))
	}
	audit := func(tx pgx.Tx, action, target string, detail map[string]any) error {
		return waAudit(ctx, tx, c.ch.Name(), c.p, action, target, detail)
	}
	tctx := s.waTablesCtx(ctx, c)
	key := "wa-" + sh.Nonce
	if in.Setup {
		if !c.p.Can(PermStorefrontManage) {
			if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
				return err
			}
			return c.say(ctx, s, c.t("wa.stock.off_denied", "org", c.tenant.Name))
		}
		if _, err := s.stockSetup(tctx, c.tenant.ID, c.p.Actor(), audit); err != nil {
			s.Logger.Warn("chat: keeping stock", "tenant", c.tenant.ID, "err", err)
			// The session stays: yes again tries again.
			return c.say(ctx, s, c.t("wa.shop.no_tables", "reason", tablesChatReason(err)))
		}
	}
	var msg string
	switch sh.Action {
	case "stock_new":
		// Do you sell it? Yes: a product, as the Stock page adds one, counted
		// by a new stock item; no: a material. Either holds the quantity as
		// received, a movement with its reason.
		it, _, err := s.stockAdd(tctx, c.tenant.ID, c.p.Actor(), key, stockNew{Name: sh.Name, Quantity: in.Quantity, Unit: in.Unit, CostKobo: in.CostKobo,
			Material: in.Material}, audit)
		if errors.Is(err, errItemExists) {
			if serr := s.saveSession(ctx, c, stateIdle, chatData{}, 0); serr != nil {
				return serr
			}
			return c.say(ctx, s, c.t("wa.stock.exists", "name", whatsapp.SafeText(it.Name)))
		}
		if err != nil {
			s.Logger.Warn("chat: adding an item", "tenant", c.tenant.ID, "err", err)
			return c.say(ctx, s, c.t("wa.shop.add_failed", "reason", tablesChatReason(err)))
		}
		msg = c.t("wa.stock.added", "name", whatsapp.SafeText(it.Name), "count", whatsapp.SafeText(it.Quantity(stockOf(it))))
		switch {
		case in.Material:
			msg += " " + c.t("wa.stock.added_material")
		case it.PriceKobo == nil:
			msg += " " + c.t("wa.stock.no_price", "name", whatsapp.SafeText(it.Name))
		}
	case "stock_add":
		shop, err := s.stockShopOf(tctx, c.tenant.ID)
		if err != nil {
			return s.stockChatFail(ctx, c, err)
		}
		// A product using more than one of its stock item is counted in as
		// a purchase line of it is (stock.ReceiveTx): the stock item moves
		// by the quantity times the uses, at the price paid over the uses
		// (whole kobo), and keeps its unit.
		var uses int64 = 1
		if err := db.InTenantTx(tctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
			x, ok, err := productstock.ItemOfTx(tctx, tx, c.tenant.ID, sh.Row)
			if ok {
				uses = max(x.Uses, 1)
			}
			return err
		}); err != nil {
			return s.stockChatFail(ctx, c, err)
		}
		cost := in.CostKobo
		if cost != nil && uses > 1 {
			unit := *cost / uses
			cost = &unit
			if unit <= 0 {
				cost = nil
			}
		}
		// Its unit and the price paid go on its stock item.
		if (in.Unit != "" && uses == 1) || cost != nil {
			it, err := s.stockItem(tctx, c.tenant.ID, shop, sh.Row)
			if err != nil {
				return s.stockChatFail(ctx, c, err)
			}
			d := stockDetails{CostKobo: cost}
			if u := in.Unit; u != "" && uses == 1 {
				d.Unit = &u
			}
			if err := db.InTenantTx(tctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
				_, err := stockSetDetailsTx(tctx, tx, c.tenant.ID, it, d, c.p.Actor())
				return err
			}); err != nil {
				return s.stockChatFail(ctx, c, err)
			}
		}
		q := in.Quantity
		m, err := s.stockMove(tctx, c.tenant.ID, stock.Move{ItemID: sh.Row, Item: sh.Name, Reason: stock.Received, Delta: &q, Uses: uses, Actor: c.p.Actor(),
			Key: key, CostKobo: cost}, audit)
		if err != nil {
			return s.stockChatFail(ctx, c, err)
		}
		if c.made != nil {
			c.made("stock", m.ID)
		}
		msg = stockDone(c, sh, m)
	case "stock_adjust":
		d := in.Change
		m, err := s.stockMove(tctx, c.tenant.ID, stock.Move{ItemID: sh.Row, Item: sh.Name, Reason: stock.Adjustment, Delta: &d, Note: in.Note,
			Actor: c.p.Actor(), Key: key}, audit)
		if err != nil {
			return s.stockChatFail(ctx, c, err)
		}
		if c.made != nil {
			c.made("stock", m.ID)
		}
		msg = stockDone(c, sh, m)
	}
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	return c.say(ctx, s, msg)
}

func stockOf(it stock.Item) int64 {
	if it.Stock == nil {
		return 0
	}
	return *it.Stock
}

// stockDone says a movement was made: the count now.
func stockDone(c *chat, sh *chatShop, m stock.Movement) string {
	it := stock.Item{Unit: sh.StockChat.Shown}
	return c.t("wa.stock.now", "name", whatsapp.SafeText(sh.Name), "count", whatsapp.SafeText(it.Quantity(*m.After)))
}

// stockChatFail says why a stock change could not be made; the session
// stays, so yes again tries again.
func (s *Server) stockChatFail(ctx context.Context, c *chat, err error) error {
	switch {
	case errors.Is(err, errStockOff):
		if serr := s.saveSession(ctx, c, stateIdle, chatData{}, 0); serr != nil {
			return serr
		}
		return c.say(ctx, s, c.t("wa.stock.off", "org", c.tenant.Name))
	case errors.Is(err, errNoItem):
		if serr := s.saveSession(ctx, c, stateIdle, chatData{}, 0); serr != nil {
			return serr
		}
		return c.say(ctx, s, c.t("wa.shop.no_item", "name", whatsapp.SafeText(c.data.Shop.Name)))
	}
	c.refused = true
	s.Logger.Warn("chat: a stock change", "tenant", c.tenant.ID, "err", err)
	return c.say(ctx, s, c.t("wa.shop.add_failed", "reason", tablesChatReason(err)))
}

// shopCountItem writes "stock <item> <n>" as a count: a movement setting
// the stock, so the count says why it changed.
func (s *Server) shopCountItem(ctx context.Context, c *chat, sf storefront.Storefront) error {
	sh := c.data.Shop
	n := *sh.Stock
	m, err := s.stockMove(s.waTablesCtx(ctx, c), c.tenant.ID, stock.Move{ItemID: sh.Row, Item: sh.Name, Reason: stock.Count, SetTo: &n,
		Actor: c.p.Actor(), Key: "wa-" + sh.Nonce}, func(tx pgx.Tx, action, target string, detail map[string]any) error {
		return waAudit(ctx, tx, c.ch.Name(), c.p, action, target, detail)
	})
	if err != nil {
		return s.stockChatFail(ctx, c, err)
	}
	if c.made != nil {
		c.made("stock", m.ID)
	}
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.shop.changed", "name", whatsapp.SafeText(sh.Name))+" "+s.shopPublishedNote(c, sf))
}

// saleChat is a sale being confirmed.
type saleChat struct {
	Lines      []stock.SaleLine `json:"lines"`
	AmountKobo *int64           `json:"amount_kobo,omitempty"`
	PaidHow    string           `json:"paid_how"`
	// Beyond names the items sold beyond the stock there is.
	Beyond []string `json:"beyond,omitempty"`
	// Customer is who owes for a sale on credit: their name as written,
	// how the debtor book names them (BookCustomer.Ref; "" for someone
	// new), and who they are as their invoices group.
	Customer    string `json:"customer,omitempty"`
	CustomerKey string `json:"customer_key,omitempty"`
	CustomerID  string `json:"customer_id,omitempty"`
	// PaidKobo is what they paid of it at once, PaidNow how: cash is
	// taken off the debt with the sale; a transfer once it is seen.
	PaidKobo int64  `json:"paid_kobo,omitempty"`
	PaidNow  string `json:"paid_now,omitempty"`
	// Unlisted are the things sold that are not in the catalogue yet, as
	// written: their money is recorded, nothing counted (phase 4).
	Unlisted []string `json:"unlisted,omitempty"`
	// NotLowered are those of them in the stock but not sold as products,
	// by the words that take them off: "2 cartons of Coke".
	NotLowered map[string]string `json:"not_lowered,omitempty"`
	// Converted say the lines sold in another unit than their item's, as
	// converted ("2 cartons = 80 pieces").
	Converted []string `json:"converted,omitempty"`
	// On is the day it was of, when typed as another day's ("yesterday").
	On time.Time `json:"on,omitzero"`
}

// unlistedID is a sale line's item for a thing not in the catalogue: its
// words, kept apart from every item's id (no stock moves by it).
func unlistedID(name string) string {
	id := "unlisted:" + matchKey(name)
	if len(id) > 100 {
		id = id[:100]
	}
	return id
}

// creditSaleRe finds who a sale on credit is to: "… credit to Ada", "… on
// credit to Ada", "… on credit for Ada", "… for Ada on credit".
// creditBareRe is a sale's words ending "on credit" with no one named;
// creditWordRe "credit" anywhere in them ("2 rice on credit 5k"), which
// is never part of a thing's name; creditTailRe the words of when or
// asking after it ("on credit today", "credit abeg"), set aside.
var (
	creditBareRe = regexp.MustCompile(`(?i)\s+(?:on\s+)?(?:credit|account)$`)
	creditWordRe = regexp.MustCompile(`(?i)\s+(?:on\s+)?credit\b`)
	creditTailRe = regexp.MustCompile(`(?i)(?:\s+(?:today|yesterday|now|just\s+now|this\s+(?:morning|afternoon|evening)|o+|please|pls|abeg|sha|again))+$`)
)

// creditPaidRe is a sale on credit with what was paid of it at once.
var creditPaidRe = regexp.MustCompile(`(?i)^(.+?),\s*(?:and\s+)?paid\s+(₦?\d[\d,]*(?:\.\d+)?\s?k?)\s+(cash|transfer)$`)

var creditSaleRe = regexp.MustCompile(`(?i)^(.+?)\s+(?:(?:on\s+)?credit\s+(?:to|for)\s+(.{1,60}?)|(?:to|for)\s+(.{1,60}?)\s+on\s+credit)$`)

// waStockSale answers "sold 3 bags of rice 45,000 cash" (and the same in
// the other languages, after their sale word): the sale shown, recorded on
// yes. Items are found as the other stock words find them; one that
// matches several, or none, is said, and nothing is recorded.
func (s *Server) waStockSale(ctx context.Context, c *chat, args string) error {
	if !c.p.Can(PermTableEdit) {
		return c.say(ctx, s, c.t("wa.stock.denied", "org", c.tenant.Name))
	}
	// On credit: who owes for it, from the debtor book (decision 0060).
	var customer string
	words := strings.TrimRight(strings.TrimSpace(args), ".!")
	if creditWordRe.MatchString(words) {
		// "on credit today": when it was is not who owes, nor the thing.
		words = strings.TrimRight(creditTailRe.ReplaceAllString(words, ""), ".!")
	}
	// "…on credit to Bisi, paid 50,000 cash": some of it paid there and
	// then (VT3).
	var paidKobo int64
	paidNow := ""
	if m := creditPaidRe.FindStringSubmatch(words); m != nil && creditWordRe.MatchString(m[1]) {
		if k, ok := parseKobo(strings.ReplaceAll(m[2], " ", "")); ok {
			words, paidKobo, paidNow = m[1], k, strings.ToLower(m[3])
		}
	}
	if m := creditSaleRe.FindStringSubmatch(words); m != nil {
		args, customer = m[1], strings.Join(strings.Fields(m[2]+m[3]), " ")
	} else if creditBareRe.MatchString(words) || creditWordRe.MatchString(words) {
		// "on credit" with no one named: who owes for it is asked, nothing
		// recorded (never a sale for cash).
		said := creditWordRe.ReplaceAllString(creditBareRe.ReplaceAllString(words, ""), "")
		c.creditTo = true
		return c.say(ctx, s, c.t("wa.sale.credit_who", "said", whatsapp.SafeText(strings.TrimSpace(said))))
	}
	// "sold 2 rice yesterday 7000": of that day, and no part of the name.
	var on time.Time
	if !c.said {
		rest, phrase, day := voiceDay(args, s.chatNow(c))
		if phrase != "" && day.IsZero() {
			return c.say(ctx, s, c.t("wa.sale.which_day", "day", whatsapp.SafeText(phrase)))
		}
		if !day.IsZero() {
			args, on = rest, day
		}
	}
	said, ok := stock.ParseSale(args)
	if !ok {
		return c.say(ctx, s, c.t("wa.sale.how"))
	}
	var customerKey, customerID string
	var which []invoicing.BookCustomer // whose name it may be, asked
	if customer != "" {
		if s.Invoices == nil || !c.p.Can(PermInvoiceManage) {
			return c.say(ctx, s, c.t("wa.debt.denied", "org", c.tenant.Name))
		}
		var found []invoicing.BookCustomer
		var best int
		if !c.newWho {
			var err error
			if found, best, err = s.waFindDebtor(ctx, c, customer); err != nil {
				return err
			}
			if !takeOne(found, best, true) {
				c.askWho = customer
				for _, f := range found {
					c.askNames = append(c.askNames, f.Name)
				}
			}
		}
		switch {
		case len(found) > 0 && !c.whoLater && !takeOne(found, best, true):
			// No one's own name: which of them, or someone new, is asked
			// before a debt is written, as "Ada owes 5,000" asks.
			which = found
		// One found, however near: the caller asks (askWho), and the sale's
		// read-back names them.
		case len(found) == 1:
			customerKey, customerID, customer = found[0].Ref(), found[0].CustomerID, found[0].Name
		}
	}
	_, items, ok, err := s.stockChatItems(ctx, c)
	if !ok || err != nil {
		return err
	}
	items = sold(items)
	if said, ok = saleSaid(args, items); !ok {
		return c.say(ctx, s, c.t("wa.sale.how"))
	}
	if customer != "" {
		said.PaidHow = stock.Credit
	}
	ask := &saleAsk{Said: said, Customer: customer, CustomerKey: customerKey, CustomerID: customerID, PaidKobo: paidKobo, PaidNow: paidNow, On: on}
	if len(which) == 0 {
		return s.saleFrom(ctx, c, ask)
	}
	for _, f := range which {
		ask.Who = append(ask.Who, f.Ref())
	}
	if err := s.saveSession(ctx, c, stateCollecting, chatData{Shop: &chatShop{Action: "stock_sale_who", Name: customer, StockChat: &stockChat{SaleAsk: ask}}}, waPendingTTL); err != nil {
		return err
	}
	list, err := s.pickList(ctx, c, which, true)
	if err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.debt.which", "name", whatsapp.SafeText(customer), "list", list))
}

// waSaleWho takes who a sale on credit is to: the number of a customer
// listed, or of someone new, and the sale goes on.
func (s *Server) waSaleWho(ctx context.Context, c *chat, text string) error {
	ask := c.data.Shop.StockChat.SaleAsk
	n, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || n < 1 || n > len(ask.Who)+1 {
		return c.say(ctx, s, c.t("wa.rows.pick_again", "max", strconv.Itoa(len(ask.Who)+1)))
	}
	if n <= len(ask.Who) {
		if err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
			f, err := s.whoByRef(ctx, tx, c.tenant.ID, ask.Who[n-1])
			ask.Customer, ask.CustomerKey, ask.CustomerID = f.Name, f.Ref(), f.CustomerID
			return err
		}); err != nil {
			return err
		}
	} else {
		ask.Customer, ask.CustomerKey, ask.CustomerID = tidyName(ask.Customer), "", ""
	}
	ask.Who = nil
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	return s.saleFrom(ctx, c, ask)
}

// sold is the items that can be sold: the products, not the materials.
func sold(items []stock.Item) []stock.Item {
	out := make([]stock.Item, 0, len(items))
	for _, it := range items {
		if !it.Material {
			out = append(out, it)
		}
	}
	return out
}

// saleBuyerRe is who a sale paid for was to, after what was sold or its
// price; saleBuyerFirstRe, before ("sold Chidi 2 rice").
var (
	saleBuyerRe      = regexp.MustCompile(`(?i)\s+to\s+[\p{L}'’-]+(?:\s+[\p{L}'’-]+){0,2}?(\s*,|\s+(?:for|at|cash|transfer|pos|by|₦?\d)|$)`)
	saleBuyerFirstRe = regexp.MustCompile(`(?i)^(?:to\s+)?[\p{L}'’-]+(?:\s+[\p{L}'’-]+)?\s+(\d.*)$`)
)

// saleBuyer is a sale's words without who it was to; as they are when they
// name no one.
func saleBuyer(args string) string {
	args = strings.TrimSpace(args)
	if at := saleBuyerRe.FindStringSubmatchIndex(args); at != nil {
		return strings.TrimSpace(args[:at[0]] + args[at[2]:])
	}
	if m := saleBuyerFirstRe.FindStringSubmatch(args); m != nil {
		return m[1]
	}
	return args
}

// saleSaid reads a sale's words as the catalogue has its items: a size
// written out with a comma ("2 Air Max 90 – 42, Black") is one item, not
// two; and a number after a product sold in sizes that is one of its
// values is that value ("sold 2 air max 90 42"), not the amount.
func saleSaid(args string, items []stock.Item) (stock.Sold, bool) {
	args = countsLast(args, items)
	names := make([]string, len(items))
	for i, it := range items {
		names[i] = it.Name
	}
	args = stock.WholeNames(args, names)
	said, ok := stock.ParseSale(args)
	// Each item of it names exactly one of the catalogue's.
	exact := func(sd stock.Sold) bool {
		for _, x := range sd.Items {
			if len(matchStock(items, x.Name)) != 1 {
				return false
			}
		}
		return len(sd.Items) > 0
	}
	// Whom it was sold to is no part of the thing's name: "2 rice to Chidi
	// 90,000" is 2 rice, when the business sells rice and no "rice to
	// Chidi".
	if !ok || !exact(said) {
		if rest := saleBuyer(args); rest != args {
			// "3000 transfer to Musa": how it was paid, hidden by who it was
			// to, is read whatever the thing is called.
			if without, ok2 := stock.ParseSale(rest); ok2 && (exact(without) || said.PaidHow == "" && without.PaidHow != "") {
				said, ok, args = without, true, rest
			}
		}
	}
	if ok && strings.Contains(args, ",") && !exact(said) {
		if joined, ok2 := stock.ParseSale(strings.ReplaceAll(args, ",", " ")); ok2 && exact(joined) {
			said = joined
		}
	}
	if ok && said.AmountKobo != nil && *said.AmountKobo%100 == 0 && len(said.Items) == 1 {
		n := strconv.FormatInt(*said.AmountKobo/100, 10)
		x := said.Items[0]
		// A thing called with the number ("Malt 33") is that thing, not a
		// price of ₦33.
		if slices.ContainsFunc(items, func(it stock.Item) bool { return matchKey(it.Name) == matchKey(x.Name+" "+n) }) {
			said.Items[0].Name, said.AmountKobo = x.Name+" "+n, nil
			return said, ok
		}
		if _, have, found := findSized(items, x.Name+" "+n); found {
			for _, v := range have {
				if matchKey(v) == n {
					said.Items[0].Name = x.Name + " " + n
					said.AmountKobo = nil
					break
				}
			}
		}
	}
	return said, ok
}

// countLastRe is a thing with how many after it ("jollof rice 2"), then
// its price or how it was paid.
var countLastRe = regexp.MustCompile(`(?i)^([^\d,]+?)\s+x?(\d{1,2})((?:\s+(?:for|at|cash|transfer|pos|by|in|on|to|₦?\d).*)?)$`)

// countsLast is a sale's words with how many put before each thing said
// with it after ("jollof rice 2, moi moi 1" is 2 jollof rice, 1 moi moi).
// Only a number under 50, which is no price, after a thing the business
// sells that is not called that with the number ("Malt 33").
func countsLast(args string, items []stock.Item) string {
	parts := saleSplitRe.Split(args, -1)
	seps := saleSplitRe.FindAllString(args, -1)
	for i, p := range parts {
		m := countLastRe.FindStringSubmatch(strings.TrimSpace(p))
		if m == nil {
			continue
		}
		if n, err := strconv.Atoi(m[2]); err != nil || n < 1 || n >= 50 {
			continue
		}
		numbered := m[1] + " " + m[2]
		if len(matchStock(items, m[1])) == 0 || slices.ContainsFunc(items, func(it stock.Item) bool { return strings.Contains(" "+matchKey(it.Name)+" ", " "+m[2]+" ") }) && len(matchStock(items, numbered)) > 0 {
			continue
		}
		if _, have, found := findSized(items, numbered); found && slices.ContainsFunc(slices.Collect(maps.Values(have)), func(v string) bool { return matchKey(v) == m[2] }) {
			continue
		}
		parts[i] = m[2] + " " + m[1] + m[3]
	}
	var b strings.Builder
	for i, p := range parts {
		b.WriteString(p)
		if i < len(seps) {
			b.WriteString(seps[i])
		}
	}
	return b.String()
}

// saleSplitRe is what stands between a sale's things.
var saleSplitRe = regexp.MustCompile(`(?i)\s*[,;]\s+|\s+(?:and|&|plus)\s+`)

// beyondTogether names the items of a sale's lines (items[i] is lines[i]'s)
// sold beyond the stock there is, each stock item's lines taken together:
// "4 Malt bottle and 1 Malt pack of 6" are 10 bottles of the one stock
// item, beyond 8 though neither line is alone.
func beyondTogether(items []stock.Item, lines []stock.SaleLine) []string {
	key := func(it stock.Item) string {
		if it.StockItemID != "" {
			return it.StockItemID
		}
		return it.ID
	}
	need := map[string]int64{}
	for i, it := range items {
		if it.Stock != nil {
			need[key(it)] += lines[i].Quantity * max(it.Uses, 1)
		}
	}
	var out []string
	for _, it := range items {
		if it.Stock != nil && need[key(it)] > *it.Stock && !slices.Contains(out, it.Name) {
			out = append(out, it.Name)
		}
	}
	return out
}

// saleFrom shows a sale for yes: its items found as the other stock words
// find them, a product's size asked one choice at a time (the sale waits,
// then goes on). One that matches several others, or none, is said, and
// nothing is recorded.
func (s *Server) saleFrom(ctx context.Context, c *chat, ask *saleAsk) error {
	said := ask.Said
	_, items, ok, err := s.stockChatItems(ctx, c)
	if !ok || err != nil {
		return err
	}
	all := items
	items = sold(items)
	byID := map[string]stock.Item{}
	for _, it := range items {
		byID[it.ID] = it
	}
	sale := &saleChat{AmountKobo: said.AmountKobo, PaidHow: said.PaidHow, Customer: ask.Customer, CustomerKey: ask.CustomerKey, CustomerID: ask.CustomerID, PaidKobo: ask.PaidKobo, PaidNow: ask.PaidNow, On: ask.On}
	if sale.PaidHow == "" {
		sale.PaidHow = stock.Cash
	}
	var total int64
	var soldItems []stock.Item // each line's item, in the lines' order
	for i, x := range said.Items {
		var match []stock.Item
		if id, chosen := ask.Chosen[i]; chosen {
			if it, ok := byID[id]; ok {
				match = []stock.Item{it}
			}
		}
		if match == nil {
			match = matchStock(items, x.Name)
		}
		if len(match) > 1 {
			var exact []stock.Item
			for _, it := range match {
				if matchKey(it.Name) == matchKey(x.Name) {
					exact = append(exact, it)
				}
			}
			if len(exact) == 1 {
				match = exact
			}
		}
		// Several sizes of one product: its size asked, the sale waiting.
		if product, one := sizesOfOne(items, match); one {
			ask.At = i
			have := map[string]string{}
			if p, h, found := findSized(items, x.Name); found && p.ID == product.ID {
				have = h
			}
			return s.askSize(ctx, c, &chatShop{Action: "stock_sale_size", Name: x.Name, StockChat: &stockChat{SaleAsk: ask}}, product, have)
		}
		switch {
		case len(match) == 0:
			if done, err := s.sizeNotSold(ctx, c, items, x.Name); done || err != nil {
				return err
			}
			// Not in the catalogue yet: kept as written, its money
			// recorded with the sale, nothing counted; adding it is offered
			// once the sale is recorded.
			name := strings.TrimSpace(x.Name)
			line := stock.SaleLine{ItemID: unlistedID(name), Item: name, Quantity: x.Quantity, Unit: x.Unit}
			if x.LineKobo > 0 {
				line.PriceKobo, line.LineKobo = lineMoney(x.LineKobo, x.Quantity)
				total += x.LineKobo
			}
			sale.Lines = append(sale.Lines, line)
			sale.Unlisted = append(sale.Unlisted, name)
			if m := matchStock(all, name); len(m) == 1 {
				// Counted in the stock, but not sold as a product: said, as
				// its count stays.
				off := strconv.FormatInt(x.Quantity, 10) + " " + m[0].Name
				if x.Unit != "" {
					off = strconv.FormatInt(x.Quantity, 10) + " " + unitWords(x.Quantity, x.Unit) + " of " + m[0].Name
				}
				if sale.NotLowered == nil {
					sale.NotLowered = map[string]string{}
				}
				sale.NotLowered[name] = off
			}
			soldItems = append(soldItems, stock.Item{})
			continue
		case len(match) > 1:
			names := make([]string, 0, min(shopPickMax, len(match)))
			for _, it := range match[:min(shopPickMax, len(match))] {
				names = append(names, whatsapp.SafeText(it.Name))
			}
			return c.say(ctx, s, c.t("wa.sale.which", "name", whatsapp.SafeText(x.Name), "list", strings.Join(names, ", ")))
		}
		it := match[0]
		price := int64(0)
		if it.PriceKobo != nil {
			price = *it.PriceKobo
		} else if said.AmountKobo == nil {
			return c.say(ctx, s, c.t("wa.sale.no_price", "name", whatsapp.SafeText(it.Name)))
		}
		unit := it.SaleUnit()
		qty := x.Quantity
		if x.Unit != "" && it.Uses <= 1 {
			// Sold in another unit than the item is counted by (or in a pack
			// of a thing with no unit): converted by what the business told,
			// else asked for, never guessed.
			var converted, known bool
			if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
				var err error
				qty, converted, known, err = unitCount(func(u string) (int64, bool, error) { return unitPerTx(ctx, tx, c.tenant.ID, it.Name, u) },
					unit, x.Unit, x.Quantity)
				return err
			}); err != nil {
				return err
			}
			if !known {
				return c.say(ctx, s, unitUnknown(c, "wa.sale.unit_unknown", it.Name, x.Unit, unit))
			}
			if converted {
				sale.Converted = append(sale.Converted, countedAs(x.Quantity, x.Unit, qty, unit))
			}
		}
		line := stock.SaleLine{ItemID: it.ID, Item: it.Name, Quantity: qty, Unit: unit, PriceKobo: price, LineKobo: price * qty, CostKobo: it.CostKobo}
		if x.LineKobo > 0 {
			// Sold for its own money ("2 rice 5k and 3 beans 2k"): the line's.
			line.PriceKobo, line.LineKobo = lineMoney(x.LineKobo, qty)
		}
		sale.Lines = append(sale.Lines, line)
		total += line.LineKobo
		soldItems = append(soldItems, it)
	}
	sale.Beyond = beyondTogether(soldItems, sale.Lines)
	if len(sale.Unlisted) > 0 && !eachPriced(said) {
		if said.AmountKobo == nil {
			// Its price is not known: the sale's amount is needed.
			return c.say(ctx, s, c.t("wa.sale.unlisted_amount", "name", whatsapp.SafeText(sale.Unlisted[0])))
		}
		unlistedMoney(sale.Lines, *said.AmountKobo, total)
	}
	if sale.AmountKobo == nil {
		sale.AmountKobo = &total
	}
	if *sale.AmountKobo <= 0 {
		return c.say(ctx, s, c.t("wa.sale.how"))
	}
	if sale.PaidHow == stock.Credit && sale.PaidKobo >= *sale.AmountKobo {
		if sale.PaidKobo > *sale.AmountKobo {
			// More than it came to: what the rest is for is not known, and
			// it is never left out unsaid.
			if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
				return err
			}
			return c.say(ctx, s, c.t("wa.sale.paid_over", "paid", invoicing.Naira(sale.PaidKobo), "amount", invoicing.Naira(*sale.AmountKobo),
				"items", whatsapp.SafeText(stock.SaleWords(sale.Lines)), "name", whatsapp.SafeText(sale.Customer)))
		}
		// All of it paid: nothing is on credit.
		sale.PaidHow, sale.PaidKobo, sale.PaidNow = sale.PaidNow, 0, ""
		sale.Customer, sale.CustomerKey, sale.CustomerID = "", "", ""
		c.askWho, c.askNames = "", nil // no debt: no one to ask about
	}
	text := c.t("wa.sale.confirm", "items", whatsapp.SafeText(stock.SaleWords(sale.Lines)), "amount", storefront.FormatNaira(*sale.AmountKobo),
		"how", c.t("sales.how_"+sale.PaidHow))
	if sale.PaidHow == stock.Credit {
		var before int64
		if sale.CustomerKey != "" {
			if err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
				var err error
				before, _, err = owedBy(ctx, tx, c.tenant.ID, sale.CustomerID)
				return err
			}); err != nil {
				return err
			}
		}
		off := int64(0)
		if sale.PaidNow == "cash" {
			off = sale.PaidKobo
		}
		text += "\n" + c.t("wa.sale.credit_owes", "name", whatsapp.SafeText(sale.Customer), "total", invoicing.Naira(before+*sale.AmountKobo-off))
		if sale.CustomerKey == "" {
			text += " " + c.t("wa.sale.credit_new", "name", whatsapp.SafeText(sale.Customer))
		}
		if off > 0 {
			text += "\n" + c.t("wa.sale.part_cash", "paid", invoicing.Naira(off), "left", invoicing.Naira(*sale.AmountKobo-off))
		} else if sale.PaidKobo > 0 {
			text += "\n" + c.t("wa.sale.part_transfer", "paid", invoicing.Naira(sale.PaidKobo), "name", whatsapp.SafeText(sale.Customer))
		}
	}
	if !sale.On.IsZero() {
		text += "\n" + c.t("wa.money.of_day", "day", sale.On.In(storefront.Lagos).Format("02/01/2006"))
	}
	if len(sale.Beyond) > 0 {
		text += "\n" + c.t("wa.sale.beyond", "names", whatsapp.SafeText(strings.Join(sale.Beyond, ", ")))
	}
	if len(sale.Unlisted) > 0 {
		text += "\n" + c.t("wa.sale.unlisted", "names", whatsapp.SafeText(strings.Join(sale.Unlisted, ", ")))
	}
	if len(sale.Converted) > 0 {
		text += "\n" + c.t("wa.sale.converted", "list", strings.Join(sale.Converted, ", "))
	}
	return s.shopAsk(ctx, c, &chatShop{Action: "stock_sale", StockChat: &stockChat{Sale: sale}}, text)
}

// lineMoney is a line's own money for qty of it: its price for one, to
// the nearest kobo, and the line's total as said.
func lineMoney(kobo, qty int64) (price, line int64) {
	qty = max(qty, 1)
	return (kobo + qty/2) / qty, kobo
}

// eachPriced reports whether every item of a sale was said with its own
// money.
func eachPriced(said stock.Sold) bool {
	for _, x := range said.Items {
		if x.LineKobo <= 0 {
			return false
		}
	}
	return len(said.Items) > 0
}

// unlistedMoney puts the sale's money on its one line not in the
// catalogue: what the amount says besides the lines the catalogue prices
// (listed), all of it when the line is alone. The line's money is that
// total ("3 bread 1000" is ₦1,000), its price for one the nearest kobo;
// the sale's amount counts it once, as before. With several such lines
// the money cannot be told apart: theirs stays with the sale's amount.
func unlistedMoney(lines []stock.SaleLine, amount, listed int64) {
	at := -1
	for i, l := range lines {
		if strings.HasPrefix(l.ItemID, "unlisted:") {
			if at >= 0 {
				return
			}
			at = i
		} else if l.PriceKobo == 0 {
			return // a listed line with no price: the rest is not this line's alone
		}
	}
	if at < 0 {
		return
	}
	money := amount - listed
	if money <= 0 || lines[at].Quantity < 1 {
		return
	}
	l := &lines[at]
	l.PriceKobo = (money + l.Quantity/2) / l.Quantity
	l.LineKobo = money
}

// waStockSaleApply records a confirmed sale.
func (s *Server) waStockSaleApply(ctx context.Context, c *chat) error {
	sh := c.data.Shop
	sale := sh.StockChat.Sale
	in := stock.SaleIn{Lines: sale.Lines, AmountKobo: sale.AmountKobo, PaidHow: sale.PaidHow, Actor: c.p.Actor(), Key: "wa-" + sh.Nonce, SoldAt: c.on}
	if in.SoldAt.IsZero() {
		in.SoldAt = sale.On
	}
	var credit invoicing.Invoice
	if sale.PaidHow == stock.Credit {
		in.OnCredit = func(ctx context.Context, tx pgx.Tx, lines []stock.SaleLine, amount int64) (uuid.UUID, error) {
			var err error
			if credit, err = s.creditSale(ctx, tx, c, sale, lines, amount, "sale:wa-"+sh.Nonce); err != nil || sale.PaidKobo <= 0 || sale.PaidNow != "cash" {
				return credit.ID, err
			}
			_, err = s.recordDebtPayment(ctx, tx, c.tenant.ID, debtPayment{Customer: credit.CustomerID(), Name: sale.Customer, AmountKobo: sale.PaidKobo, How: "cash",
				First: []uuid.UUID{credit.ID}, Key: salePartKey + "wa-" + sh.Nonce, By: c.p.Actor(), Reason: "Paid with the sale"})
			return credit.ID, err
		}
	}
	x, err := s.Stock.RecordSale(s.waTablesCtx(ctx, c), c.tenant.ID, in, s.moneyLog())
	if err != nil {
		if errors.Is(err, stock.ErrSaleInvalid) {
			if serr := s.saveSession(ctx, c, stateIdle, chatData{}, 0); serr != nil {
				return serr
			}
			return c.say(ctx, s, c.t("wa.sale.how"))
		}
		return s.stockChatFail(ctx, c, err)
	}
	if c.made != nil {
		c.made("sale", x.ID)
	}
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		return waAudit(ctx, tx, c.ch.Name(), c.p, "stock.sale", x.Reference, map[string]any{"sale_id": x.ID, "amount_kobo": x.AmountKobo, "paid_how": x.PaidHow})
	}); err != nil {
		return err
	}
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	lines := []string{c.t("wa.sale.recorded", "reference", x.Reference, "items", whatsapp.SafeText(stock.SaleWords(x.Lines)),
		"amount", storefront.FormatNaira(x.AmountKobo), "how", c.t("sales.how_"+x.PaidHow))}
	switch x.Status {
	case "waiting":
		lines = append(lines, c.t("wa.sale.waiting_"+x.PaidHow))
	case "matched":
		lines = append(lines, c.t("wa.sale.matched"))
	case stock.Credit:
		if x.InvoiceID != nil {
			var owed int64
			var number string
			if err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
				inv, err := s.Invoices.Get(ctx, tx, c.tenant.ID, x.InvoiceID.String())
				if err != nil {
					return err
				}
				number = inv.Number
				owed, _, err = owedBy(ctx, tx, c.tenant.ID, inv.CustomerID())
				return err
			}); err != nil {
				return err
			}
			lines = append(lines, c.t("wa.sale.credit_recorded", "name", whatsapp.SafeText(sale.Customer), "number", number, "total", invoicing.Naira(owed)))
			if sale.PaidNow == "cash" && sale.PaidKobo > 0 {
				lines = append(lines, c.t("wa.sale.part_recorded", "paid", invoicing.Naira(sale.PaidKobo)))
			} else if sale.PaidKobo > 0 {
				lines = append(lines, c.t("wa.sale.part_transfer", "paid", invoicing.Naira(sale.PaidKobo), "name", whatsapp.SafeText(sale.Customer)))
			}
		}
	}
	if len(x.Short) > 0 {
		lines = append(lines, c.t("wa.sale.short", "names", whatsapp.SafeText(strings.Join(x.Short, ", ")), "name", whatsapp.SafeText(x.Short[0])))
	}
	// What was not in the catalogue: adding it is one message away, with
	// its price for one when the sale says it.
	_, byVoice := c.ch.(*voiceChannel)
	for _, name := range sale.Unlisted {
		if off := sale.NotLowered[name]; off != "" {
			lines = append(lines, c.t("wa.sale.not_lowered", "name", whatsapp.SafeText(name), "off", whatsapp.SafeText(off)))
		}
		if byVoice {
			continue // words to type are no use to who speaks
		}
		price := ""
		for _, l := range x.Lines {
			if l.Item == name && l.PriceKobo > 0 {
				price = storefront.FormatNaira(l.PriceKobo)
			}
		}
		if price != "" {
			lines = append(lines, c.t("wa.sale.add_unlisted_price", "name", whatsapp.SafeText(name), "price", strings.TrimPrefix(price, "₦")))
		} else {
			lines = append(lines, c.t("wa.sale.add_unlisted", "name", whatsapp.SafeText(name)))
		}
	}
	return c.say(ctx, s, strings.Join(lines, "\n"))
}

// takeOff turns "rice 2 spoilt" (stock taken off, in another language's
// words) into an adjustment down: "rice -2 spoilt". A signed number stays.
func takeOff(args string) string {
	f := strings.Fields(args)
	for i, w := range f {
		if _, err := strconv.ParseInt(w, 10, 64); err == nil && i > 0 {
			f[i] = "-" + w
			break
		}
		if strings.HasPrefix(w, "-") || strings.HasPrefix(w, "+") {
			break
		}
	}
	return strings.Join(f, " ")
}

// creditSale records what a customer owes for a sale on credit, in the
// sale's transaction: a notebook debt with the sale's lines (a customer
// of the book made first when the name is new), under the sale's key, so a
// yes delivered twice records one.
func (s *Server) creditSale(ctx context.Context, tx pgx.Tx, c *chat, sale *saleChat, lines []stock.SaleLine, amount int64, key string) (invoicing.Invoice, error) {
	var cust invoicing.BookCustomer
	var err error
	switch {
	case sale.CustomerKey == "":
		cust, err = s.Invoices.NewBookCustomer(ctx, tx, c.tenant.ID, sale.Customer, "", c.p.Actor())
	case strings.HasPrefix(sale.CustomerKey, invoicing.SentRefPrefix):
		cust, err = s.Invoices.AdoptCustomer(ctx, tx, c.tenant.ID, sale.CustomerID, c.p.Actor())
	default:
		cust, err = s.Invoices.BookCustomerByKey(ctx, tx, c.tenant.ID, sale.CustomerKey)
	}
	if err != nil {
		return invoicing.Invoice{}, err
	}
	d := invoicing.CreditDraft{}
	var sum int64
	for _, l := range lines {
		desc := l.Item
		if l.Unit != "" {
			desc = l.Unit + " of " + l.Item
		}
		d.Lines = append(d.Lines, invoicing.Line{Description: desc, Quantity: l.Quantity, UnitKobo: l.PriceKobo})
		sum += l.PriceKobo * l.Quantity
	}
	if sum != amount {
		// Sold for one price for all: one line of that amount.
		d.Lines, d.AmountKobo, d.Description = nil, amount, stock.SaleWords(lines)
	}
	return s.Invoices.RecordCredit(ctx, tx, c.tenant.ID, key, cust, d, c.p.Actor())
}

// stockAddChosen goes on with goods in once their item is chosen: against
// its supplier's open order when they were received from one, else as
// stock in.
func (s *Server) stockAddChosen(ctx context.Context, c *chat, sh *chatShop, it stock.Item) error {
	if sc := sh.StockChat; sc != nil && sc.Received {
		a := stock.Added{Name: it.Name, Quantity: sc.Quantity, Unit: sc.Unit, CostKobo: sc.CostKobo}
		if done, err := s.receivedItem(ctx, c, a, it, cmp.Or(sc.From, it.Supplier)); done || err != nil {
			return err
		}
	}
	return s.stockAskAdd(ctx, c, sh, &it)
}
