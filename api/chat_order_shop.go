package api

// An order in chat to a business we are not connected with
// (docs/spec/business-links.md §16.12, §16.13): "order 6 cartons of Indomie
// from BrightMart" finds BrightMart on Taskiem, opens its shop and orders at
// its shop prices, paid once it accepts. Several of the name are asked
// about, never picked in silence; the words are then read again with the one
// picked.

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// shopPickPrefix starts the button of one of several businesses of a name;
// what follows is the business. shopTitleSep is between its name and where
// it is.
const (
	shopPickPrefix = "shop:"
	shopTitleSep   = " · "
	shopPickMost   = 5
)

// chatShopPick is an order waiting for which of several businesses.
type chatShopPick struct {
	// Text is the order's words, read again once it is known.
	Text string `json:"text"`
	// Name is what was typed; Picked are the ones picked already, by the
	// name typed, as the link of each. Called is the name as they write it
	// themselves, when all write it the same.
	Name   string               `json:"name"`
	Called string               `json:"called,omitempty"`
	Picked map[string]uuid.UUID `json:"picked,omitempty"`
	Shops  []chatShopChoice     `json:"shops"`
}

type chatShopChoice struct {
	Business uuid.UUID `json:"business"`
	Name     string    `json:"name"`
	About    string    `json:"about,omitempty"`
	Area     string    `json:"area,omitempty"`
}

// shopNamed is the business on Taskiem a name typed in an order means, its
// shop opened for us, as the link orders to it go through. uuid.Nil with
// said true once the chat has answered (which one, or not taking orders);
// uuid.Nil with said false when no business we can order from has the name.
func (s *Server) shopNamed(ctx context.Context, c *chat, name, text string) (link uuid.UUID, said bool, err error) {
	name = strings.Trim(strings.Join(strings.Fields(name), " "), " .,!?*")
	want := shopKey(name)
	if l, ok := c.shops[want]; ok {
		return l, false, nil
	}
	cards, err := s.shopsCalled(ctx, c, name)
	if err != nil {
		return uuid.Nil, false, err
	}
	var exact, near []links.ExploreCard
	for _, x := range cards {
		switch {
		case strings.ToLower(strings.TrimSpace(x.Name)) == want:
			exact = append(exact, x)
		case shopNameFits(x.Name, want):
			near = append(near, x)
		}
	}
	if len(exact) == 0 {
		exact = near
	}
	open := slices.DeleteFunc(slices.Clone(exact), func(x links.ExploreCard) bool { return !x.TakesOrders })
	switch {
	case len(exact) == 0:
		return uuid.Nil, false, nil
	case len(open) == 0:
		return uuid.Nil, true, c.say(ctx, s, c.t("wa.order.shop_closed", "name", whatsapp.SafeText(exact[0].Name)))
	case len(open) == 1:
		link, err := s.openShopChat(ctx, c, open[0].Business)
		if errors.Is(err, links.ErrState) || errors.Is(err, links.ErrNotFound) {
			return uuid.Nil, true, c.say(ctx, s, c.t("wa.order.shop_closed", "name", whatsapp.SafeText(open[0].Name)))
		}
		return link, false, err
	}
	pick := chatShopPick{Text: text, Name: name, Picked: c.shops}
	for _, x := range open[:min(len(open), shopPickMost)] {
		category := ""
		if len(x.Categories) > 0 {
			if i := slices.IndexFunc(links.Categories, func(k links.Category) bool { return k.Key == x.Categories[0] }); i >= 0 {
				category = links.Categories[i].Name
			}
		}
		pick.Shops = append(pick.Shops, chatShopChoice{Business: x.Business, Name: x.Name, Area: x.Area, About: joinNonEmpty(", ", category, x.Area)})
	}
	if !slices.ContainsFunc(pick.Shops, func(x chatShopChoice) bool { return !strings.EqualFold(x.Name, pick.Shops[0].Name) }) {
		pick.Called = pick.Shops[0].Name
	}
	return uuid.Nil, true, s.askShop(ctx, c, pick)
}

// shopNameFits reports whether a business's name is the one said (its
// shopKey), or has it as whole words.
func shopNameFits(name, want string) bool {
	return want != "" && strings.Contains(" "+strings.ToLower(strings.TrimSpace(name))+" ", " "+want+" ")
}

// orderNamesShop reports whether an order's words name a business on
// Taskiem ("order 5 packs of tissue from Dangote Stores"), a supplier of
// ours or not. "Buy" and "get" are said of the market too, so with them the
// name is the business's whole name.
func (s *Server) orderNamesShop(ctx context.Context, c *chat, text string) bool {
	m := orderLinesRe.FindStringSubmatch(text)
	if m == nil {
		return false
	}
	want, order := shopKey(m[2]), orderWordRe.MatchString(text[:strings.Index(text, m[1])])
	cards, err := s.shopsCalled(ctx, c, want)
	if err != nil {
		s.Logger.Warn("chat: the shop an order names", "err", err)
		return false
	}
	return slices.ContainsFunc(cards, func(x links.ExploreCard) bool {
		return strings.EqualFold(strings.TrimSpace(x.Name), want) || order && shopNameFits(x.Name, want)
	})
}

// shopsCalled are the businesses on Taskiem a name could be.
func (s *Server) shopsCalled(ctx context.Context, c *chat, name string) (cards []links.ExploreCard, err error) {
	if len([]rune(name)) < 3 {
		return nil, nil
	}
	err = chatTx(ctx, s, c, func(tx pgx.Tx) error {
		cards, err = links.ExploreTx(ctx, tx, links.SectionSearch, name, links.Where{}, 20, 0)
		return err
	})
	return cards, err
}

// shopMentioned is shopNamed for an "@" that names no linked business:
// first is its first word in text, and the name is as much of what follows
// as a business is called ("@Bright Mart and …").
func (s *Server) shopMentioned(ctx context.Context, c *chat, first, text string) (l links.Link, ok, said bool, err error) {
	cards, err := s.shopsCalled(ctx, c, first)
	if err != nil {
		return l, false, false, err
	}
	name := first
	if i := strings.Index(text, "@"+first); i >= 0 {
		rest := strings.ToLower(text[i+1:])
		for _, x := range cards {
			if n := strings.TrimSpace(x.Name); len(n) > len(name) && strings.HasPrefix(rest, strings.ToLower(n)) {
				if r, _ := utf8.DecodeRuneInString(rest[len(strings.ToLower(n)):]); !unicode.IsLetter(r) && !unicode.IsDigit(r) {
					name = n
				}
			}
		}
	}
	id, said, err := s.shopNamed(ctx, c, name, text)
	if err != nil || said || id == uuid.Nil {
		return l, false, said, err
	}
	err = chatTx(ctx, s, c, func(tx pgx.Tx) error {
		l, err = links.GetTx(ctx, tx, id)
		return err
	})
	return l, err == nil, false, err
}

// askShop asks which of several businesses is meant.
func (s *Server) askShop(ctx context.Context, c *chat, pick chatShopPick) error {
	if err := s.saveSession(ctx, c, stateCollecting, chatData{ShopPick: &pick}, waPendingTTL); err != nil {
		return err
	}
	name := pick.Called
	if name == "" {
		name = pick.Name
	}
	text := c.t("wa.order.which_shop", "name", whatsapp.SafeText(name))
	if c.ch.Name() == "whatsapp" {
		// A list has room for where each is.
		l := &whatsapp.List{Button: c.t("menu.choose"), Sections: []whatsapp.ListSection{{}}}
		for _, x := range pick.Shops {
			l.Sections[0].Rows = append(l.Sections[0].Rows, whatsapp.ListRow{ID: shopPickPrefix + x.Business.String(), Title: clipRow(x.Name), Description: x.About})
		}
		if c.note != "" {
			text, c.note = c.note+"\n\n"+text, ""
		}
		_, err := c.ch.Send(purchaseSent(ctx, purchaseWhich), c.addr, whatsapp.Message{Text: c.ch.Prefix(c.tenant.Name) + text, List: l})
		return err
	}
	bs := make([]whatsapp.Button, 0, len(pick.Shops)+1)
	for _, x := range pick.Shops {
		title := x.Name
		if x.Area != "" {
			title += shopTitleSep + x.Area
		}
		bs = append(bs, whatsapp.Button{ID: shopPickPrefix + x.Business.String(), Title: title})
	}
	bs = append(bs, whatsapp.Button{ID: "cancel", Title: c.t("button.cancel")})
	return c.say(purchaseSent(ctx, purchaseWhich), s, text, bs...)
}

// waShopPickReply reads which of several businesses was meant (its button,
// its number, or its name or place typed), and reads the order again with
// it; false for other words, which let the order go and are read as new.
func (s *Server) waShopPickReply(ctx context.Context, c *chat, text, cmd string) (bool, error) {
	pick := *c.data.ShopPick
	i := -1
	if id, ok := strings.CutPrefix(text, shopPickPrefix); ok {
		if i = slices.IndexFunc(pick.Shops, func(x chatShopChoice) bool { return x.Business.String() == id }); i < 0 {
			return true, c.say(ctx, s, c.t("wa.yes_stale"))
		}
	} else if n, err := strconv.Atoi(strings.Trim(cmd, " .)")); err == nil && n >= 1 && n <= len(pick.Shops) {
		i = n - 1
	} else {
		w, hits := matchKey(text), []int{}
		for k, x := range pick.Shops {
			if w != "" && (w == matchKey(x.Name+shopTitleSep+x.Area) || w == matchKey(x.Name) || w == matchKey(x.Area)) {
				hits = append(hits, k)
			}
		}
		if len(hits) == 1 {
			i = hits[0]
		} else if len(hits) > 1 {
			return true, s.askShop(ctx, c, pick)
		}
	}
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return true, err
	}
	if i < 0 {
		return false, nil
	}
	link, err := s.openShopChat(ctx, c, pick.Shops[i].Business)
	if errors.Is(err, links.ErrState) || errors.Is(err, links.ErrNotFound) {
		return true, c.say(ctx, s, c.t("wa.order.shop_closed", "name", whatsapp.SafeText(pick.Shops[i].Name)))
	}
	if err != nil {
		return true, err
	}
	c.shops = pick.Picked
	c.pickShop(pick.Name, link)
	return s.waPurchaseCommand(ctx, c, pick.Text, normalizeCommand(pick.Text))
}

// pickShop says the business a name means in the words being read.
func (c *chat) pickShop(name string, link uuid.UUID) {
	if c.shops == nil {
		c.shops = map[string]uuid.UUID{}
	}
	c.shops[shopKey(name)] = link
}

func shopKey(name string) string {
	return strings.ToLower(strings.Trim(strings.Join(strings.Fields(name), " "), " .,!?*"))
}

// openShopChat opens a business's shop for us, its prices written for us to
// order at when we are not connected.
func (s *Server) openShopChat(ctx context.Context, c *chat, business uuid.UUID) (uuid.UUID, error) {
	var shop links.Shop
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		shop, err = links.OpenShopTx(ctx, tx, business, actorOf(c.p))
		return err
	}); err != nil {
		return uuid.Nil, err
	}
	if !shop.Connected {
		s.mirrorPrices(ctx, business, []uuid.UUID{shop.Link})
	}
	return shop.Link, nil
}

// shopPrices is the prices of the business on link as we may order at them
// now: nil when it shares none, or takes no orders (closed true).
func (s *Server) shopPrices(ctx context.Context, c *chat, link uuid.UUID) (p *links.SupplierPrices, l links.Link, closed bool, err error) {
	l, open, err := s.freshShop(ctx, c.p, link)
	if err != nil || !open {
		return nil, l, err == nil, err
	}
	err = chatTx(ctx, s, c, func(tx pgx.Tx) error {
		got, err := links.SupplierPricesTx(ctx, tx, c.tenant.ID, link)
		if err == nil && len(got) > 0 && len(got[0].Items) > 0 {
			p = &got[0]
		}
		return err
	})
	return p, l, false, err
}

// shopSupplier puts a business we order from without a connection among our
// suppliers, as the order's sheet does; one called as another of ours is,
// with where it is.
func (s *Server) shopSupplier(ctx context.Context, c *chat, l links.Link) error {
	if l.Connected {
		return nil // chosen on the Suppliers page
	}
	add := func(name string) error {
		return chatTx(ctx, s, c, func(tx pgx.Tx) error {
			_, err := s.Purchases.AddLinkedSupplierTx(ctx, tx, c.tenant.ID, name, l.ID, c.p.Actor())
			return err
		})
	}
	err := add(l.Name)
	if !errors.Is(err, stock.ErrSupplierExists) {
		return err
	}
	var f links.Facts
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		f, err = links.AboutTx(ctx, tx, c.tenant.ID, l.ID)
		return err
	}); err != nil {
		return err
	}
	where := f.Area
	if where == "" {
		where = "2"
	}
	return add(l.Name + " (" + where + ")")
}

// shopOrder drafts an order's words ("6 cartons of indomie and 2 bags of
// rice") at the prices of the business on link, and shows it.
func (s *Server) shopOrder(ctx context.Context, c *chat, link uuid.UUID, words string) error {
	p, l, closed, err := s.shopPrices(ctx, c, link)
	if err != nil {
		return err
	}
	name := whatsapp.SafeText(l.Name)
	if closed {
		return c.say(ctx, s, c.t("wa.order.shop_closed", "name", name))
	}
	if p == nil {
		return c.say(ctx, s, c.t("wa.prices.none", "name", name))
	}
	got, bad, which := askedItems(words, p.Items)
	switch {
	case len(which) > 0:
		return c.say(ctx, s, c.t("wa.prices.which", "name", name, "list", whatsapp.SafeText(strings.Join(priceNames(which[0]), ", "))))
	case len(bad) > 0:
		return c.say(ctx, s, c.t("wa.prices.no_item", "name", name, "item", whatsapp.SafeText(bad[0])))
	case len(got) == 0:
		return c.say(ctx, s, c.t("wa.prices.how"))
	}
	if err := s.shopSupplier(ctx, c, l); err != nil {
		return s.purchaseChatFail(ctx, c, err)
	}
	items, ok, err := s.stockChatItemsIfKept(ctx, c)
	if !ok || err != nil {
		return err
	}
	own := map[string]stock.Item{}
	for _, x := range items {
		own[x.ID] = x
	}
	in := make([]orderLineIn, len(got))
	for i, x := range got {
		in[i] = orderLineIn{SellerItemID: x.Item.ItemID, Quantity: x.Quantity, suggest: sameNamed(items, x.Item.Name)}
	}
	var x stock.Purchase
	err = chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		x, err = s.draftSaidTx(ctx, tx, c, link, in, own, c.draftKey())
		return err
	})
	var unlinked errUnlinkedItem
	switch {
	case errAs(err, &unlinked):
		return c.say(ctx, s, c.t("wa.prices.unlinked", "item", whatsapp.SafeText(unlinked.Item.Name), "name", name))
	case errIsAny(err, links.ErrInvalid, links.ErrState):
		return c.say(ctx, s, c.t("wa.prices.refused", "reason", whatsapp.SafeText(linkReason(err))))
	case errIsAny(err, stock.ErrPurchase, stock.ErrNoSupplier):
		return s.purchaseChatFail(ctx, c, err)
	case err != nil:
		return err
	}
	return s.orderAsk(ctx, c, []uuid.UUID{x.ID}, orderNote{})
}

func priceNames(items []links.PriceItem) []string {
	out := make([]string, len(items))
	for i, x := range items {
		out[i] = x.Name
	}
	return out
}
