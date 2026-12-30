package api

// What a sentence of a product, the shop page, a supplier or a linked
// business comes to (docs/spec/voice.md §45, VT6): the words
// (chat_shop_said.go) checked against the products, the page, the
// suppliers and the links there are, and made the chat's own command,
// which shows the change and asks. Two that fit are asked, never guessed;
// a price that goes up "by 2,000" is worked out from the one it has.

import (
	"context"
	"errors"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// ownWords reads a sentence in people's own words: of an order, a rider or
// a booking first, then of the shop and who it buys from, then of the staff,
// the payroll, what is kept, the account or a page; false when it is none,
// and is read as before.
func (s *Server) ownWords(ctx context.Context, c *chat, text string, said bool) (namedOut, bool, error) {
	// What a school says and Taskiem does not do (VT8): a daily register,
	// a notice to a class's parents.
	if n, ok, err := s.schoolCant(ctx, c, text, said); ok || err != nil {
		return n, ok, err
	}
	n, ok, err := s.named(ctx, c, text, said)
	if ok || err != nil {
		return n, ok, err
	}
	if n, ok, err = s.shopWords(ctx, c, text, said); ok || err != nil {
		return n, ok, err
	}
	return s.officeWords(ctx, c, text, said)
}

// shopKept are typed commands that do as they always did: "ask Dangote …"
// is sent there and then, "paid Dangote 200k" is by transfer.
var shopKept = []*regexp.Regexp{regexp.MustCompile(`(?i)^\s*ask\s`), paidRe}

// hoursCmd is the chat's own "hours mon-fri 9-6": every day not in it is
// closed, where hours said in a sentence change only the days said.
var hoursCmd = regexp.MustCompile(`(?i)^\s*(?:opening\s+)?hours\b`)

func (s *Server) shopWords(ctx context.Context, c *chat, text string, said bool) (namedOut, bool, error) {
	no := namedOut{}
	if c.p == nil || c.tenant.ID == uuid.Nil || c.p.you {
		return no, false, nil
	}
	if strings.Contains(text, "@") {
		return no, false, nil // a business or a place by its @name (mentions.go)
	}
	if hoursCmd.MatchString(text) {
		return no, false, nil // the whole week, as the command gives it
	}
	if !said && slices.ContainsFunc(shopKept, func(re *regexp.Regexp) bool { return re.MatchString(text) }) {
		return no, false, nil
	}
	n, ok := readShop(text)
	if !ok {
		return no, false, nil
	}
	if !said && (n.Do == saidHide || n.Do == saidShow) && matchKey(text) == n.Do+" "+matchKey(n.Item) {
		return no, false, nil // the chat's own command
	}
	out, ok, err := s.shopOut(ctx, c, n, said)
	if ok && !said {
		// The commands typed as the menus have them: a product added as it
		// always was, and one half typed told how it goes.
		if m := addCmd.FindStringSubmatch(text); m != nil && (out.Cmd == "" || strings.EqualFold(m[1], "product")) {
			return no, false, err
		}
	}
	return out, ok, err
}

var addCmd = regexp.MustCompile(`(?i)^\s*add\s+(product|service|supplier)\s`)

func (s *Server) shopOut(ctx context.Context, c *chat, n shopSaid, said bool) (namedOut, bool, error) {
	no := namedOut{}
	on := s.chatAreas(ctx, c)
	switch n.Do {
	case supplierAdd, supplierOwed, supplierPrices, supplierBill, supplierPaid, supplierOrder, supplierCame, supplierDeliver:
		return s.supplierWords(ctx, c, on, n, said)
	case linkedTell:
		if !on.On(areas.Links) {
			return no, false, nil
		}
		return s.linkedWords(ctx, c, n, said)
	}
	if n.Do == saidSay {
		out := namedOut{Cmd: n.Say, Kind: n.Kind, Action: n.Action}
		switch n.Action {
		case "links.list":
			return out, on.On(areas.Links), nil
		case "buying.list":
			return out, on.On(areas.Stock) && s.Purchases.Ready() && s.Stock.Ready(), nil
		case "buying.bills":
			return out, on.On(areas.Stock) || on.On(areas.Money), nil
		}
	}
	if !on.On(areas.Storefront) {
		return no, false, nil
	}
	sf, err := s.shopOf(ctx, c)
	if errors.Is(err, storefront.ErrNotFound) {
		if !n.Sure || n.Do == saidClose || n.Do == saidHours {
			return no, false, nil // no page there is to speak of
		}
		return namedOut{
			Action: "page.see",
			Tell:   c.t("wa.shop.none_yet", "org", c.tenant.Name),
		}, true, nil
	}
	if err != nil {
		return no, false, err
	}
	if !c.p.Can(PermStorefrontManage) {
		if !n.Sure {
			return no, false, nil
		}
		return namedOut{Tell: c.t("wa.shop.denied", "org", c.tenant.Name)}, true, nil
	}
	switch n.Do {
	case saidSay:
		return namedOut{Cmd: n.Say, Kind: n.Kind, Action: n.Action}, true, nil
	case saidHours:
		out := namedOut{Kind: "waiting", Action: "page.hours"}
		cmd, ok := n.Hours.week(sf.Draft.Hours)
		if !ok {
			out.Ask = c.t("wa.own.hours_which")
			return out, true, nil
		}
		out.Cmd = cmd
		return out, true, nil
	case saidClose:
		return s.closeWords(c, n), true, nil
	case saidFront:
		return s.frontWords(ctx, c, n, said)
	case saidService:
		out := namedOut{Kind: "waiting", Action: "products.service"}
		name := whatsapp.SafeText(n.Item)
		out.Values = givenValues("name", n.Item, "minutes", strconv.Itoa(n.Minutes), "price", saidNaira(n.Kobo))
		switch {
		case n.Kobo == 0 && n.Minutes == 0:
			out.Ask, out.More = c.t("wa.own.service_both", "name", name), true
		case n.Kobo == 0:
			out.Ask, out.More = c.t("wa.own.how_much", "name", name), true
		case n.Minutes == 0:
			out.Ask, out.More = c.t("wa.own.how_long", "name", name), true
		default:
			out.Values = nil
			out.Cmd = "add service " + n.Item + " " + strconv.Itoa(n.Minutes) + " " + saidNaira(n.Kobo)
		}
		return out, true, nil
	}
	return s.productWords(ctx, c, n)
}

// givenValues are an action's values said, those not said left out: typed,
// the chat's own questions ask for the rest (modelPicked).
func givenValues(kv ...string) map[string]string {
	out := map[string]string{}
	for i := 0; i+1 < len(kv); i += 2 {
		if kv[i+1] != "" && kv[i+1] != "0" {
			out[kv[i]] = kv[i+1]
		}
	}
	return out
}

// saidNaira is an amount as a command takes it: 47000, or 47000.50.
func saidNaira(kobo int64) string {
	if kobo%100 == 0 {
		return strconv.FormatInt(kobo/100, 10)
	}
	return strconv.FormatFloat(float64(kobo)/100, 'f', 2, 64)
}

// closeWords closes the shop, till a day when one is said, or opens it.
func (s *Server) closeWords(c *chat, n shopSaid) namedOut {
	out := namedOut{Kind: "waiting", Action: "page.shut"}
	now := s.chatNow(c).In(storefront.Lagos)
	switch {
	case n.Later != "":
		// The page closes from now, never by itself on a later day.
		out.Tell = c.t("wa.own.close_later", "day", daySaid(n.Later))
	case n.On:
		out.Cmd = "open shop"
	case n.Days > 0:
		out.Cmd = "close shop till " + strings.ToLower(now.AddDate(0, 0, n.Days).Format("2 January"))
	case n.Until != "":
		if _, _, ok := shopUntil(n.Until, now); !ok {
			if strings.HasSuffix(n.Until, "notice") {
				out.Cmd = "close shop Closed until " + n.Until
				break
			}
			out.Ask = c.t("wa.own.till_when")
			break
		}
		out.Cmd = "close shop till " + n.Until
	default:
		out.Cmd = strings.TrimSpace("close shop " + n.Why)
	}
	return out
}

var closeTill = regexp.MustCompile(`(?i)^(?:till|until|un?til)\s+(.+?)$`)

// closedUntil reads "till Monday" of "close shop till Monday": when the
// shop opens again, and what its page says till then.
func closedUntil(rest string, now time.Time) (msg string, at time.Time, ok bool) {
	m := closeTill.FindStringSubmatch(strings.Trim(strings.TrimSpace(rest), " .!"))
	if m == nil {
		return "", time.Time{}, false
	}
	at, timed, ok := shopUntil(m[1], now)
	if !ok {
		return "", time.Time{}, false
	}
	l := at.In(storefront.Lagos)
	day := l.Format("Monday 2 January")
	if timed {
		clock := l.Format("3:04pm")
		clock = strings.Replace(clock, ":00", "", 1)
		if n := now.In(storefront.Lagos); n.YearDay() == l.YearDay() && n.Year() == l.Year() {
			return "Closed until " + clock + " today.", at, true
		}
		return "Closed until " + clock + " on " + day + ".", at, true
	}
	return "Closed until " + day + ".", at, true
}

// frontWords turns a page of the shop on or off, by its name; no page's
// name is not ours ("close the accounts page").
func (s *Server) frontWords(ctx context.Context, c *chat, n shopSaid, said bool) (namedOut, bool, error) {
	var list []frontView
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		list, err = frontViews(ctx, tx, c.tenant.ID)
		return err
	}); err != nil {
		return namedOut{}, false, err
	}
	f, ok := findFront(list, n.Item)
	if !ok {
		return namedOut{}, false, nil
	}
	to := "off"
	if n.On {
		to = "on"
	}
	out := namedOut{Kind: "waiting", Action: "page.fronts"}
	cmd := "front " + f.Name + " " + to
	if said {
		out.Cmd = cmd
		return out, true, nil
	}
	// Typed, the command acts there and then: asked first.
	out.Ask = c.t("wa.own.turn_off", "name", whatsapp.SafeText(f.Name))
	if n.On {
		out.Ask = c.t("wa.own.turn_on", "name", whatsapp.SafeText(f.Name))
	}
	out.Choices = []namedChoice{{c.t("button.yes"), cmd}}
	return out, true, nil
}

// --- products ---

// productList is every product there is, on every page of the shop.
func (s *Server) productList(ctx context.Context, c *chat) ([]storefront.Item, error) {
	items, err := s.shopItems(ctx, c)
	if err != nil {
		return nil, err
	}
	more, err := s.frontItems(ctx, c)
	if err != nil {
		return nil, err
	}
	for _, x := range more {
		items = append(items, x.Item)
	}
	return items, nil
}

// shSoMany is how many of a thing, before its name.
var shSoMany = regexp.MustCompile(`^(\d[\d,]*)\s+(\p{L}.*)$`)

func (s *Server) productWords(ctx context.Context, c *chat, n shopSaid) (namedOut, bool, error) {
	no := namedOut{}
	name := whatsapp.SafeText(n.Item)
	if n.Item == "" && n.Do == saidAdd {
		return namedOut{
			Action: "products.add",
			Tell:   c.t("wa.own.one_add"),
		}, true, nil
	}
	if n.Item == "" {
		return namedOut{
			Action: "products.price",
			Tell:   c.t("wa.own.one_price"),
		}, true, nil
	}
	items, err := s.productList(ctx, c)
	if err != nil {
		return no, false, err
	}
	match := matchItems(items, n.Item)
	match = slices.DeleteFunc(match, func(it storefront.Item) bool { return it.VariantOf != "" && !it.Available })
	exact := len(match) > 0 && matchKey(match[0].Name) == matchKey(n.Item)
	if n.Do == saidSells {
		n.Do = saidAdd
	}
	if m := shSoMany.FindStringSubmatch(n.Item); n.Do == saidAdd && n.Kobo == 0 && !exact && m != nil {
		// "Add 20 Indomie to the shop": 20 more of what there is.
		if of := matchItems(items, m[2]); len(of) > 0 && matchKey(of[0].Name) == matchKey(m[2]) {
			return namedOut{Cmd: "add " + m[1] + " " + of[0].Name, Kind: "waiting", Action: "stock.add"}, true, nil
		}
	}
	switch n.Do {
	case saidAdd:
		out := namedOut{Kind: "waiting", Action: "products.add"}
		switch {
		case exact && n.Kobo == 0:
			out.Tell = c.t("wa.own.have_already", "name", whatsapp.SafeText(match[0].Name), "price", priceText(c, match[0].PriceKobo))
		case exact:
			// Never a second one of the same name: its price, asked.
			out.Action = "products.price"
			out.Ask = c.t("wa.own.have_already", "name", whatsapp.SafeText(match[0].Name), "price", priceText(c, match[0].PriceKobo))
			out.Choices = []namedChoice{{c.t("wa.own.change_to", "price", storefront.FormatNaira(n.Kobo)), "price " + match[0].Name + " " + saidNaira(n.Kobo)}}
		case n.Kobo == 0:
			out.Ask, out.More = c.t("wa.own.how_much", "name", name), true
			out.Values = givenValues("name", n.Item)
		default:
			out.Cmd = "add product " + n.Item + " " + saidNaira(n.Kobo)
		}
		return out, true, nil
	case saidHide, saidShow:
		out := namedOut{Kind: "waiting", Action: "products.hide"}
		return s.whichProduct(c, n, out, match, func(it storefront.Item) (string, string) { return it.Name, n.Do + " " + it.Name })
	}
	// A price.
	out := namedOut{Kind: "waiting", Action: "products.price"}
	if n.By {
		known := slices.DeleteFunc(slices.Clone(match), func(it storefront.Item) bool { return it.PriceKobo == nil || *it.PriceKobo <= 0 })
		if len(match) > 0 && len(known) == 0 {
			out.Ask, out.More = c.t("wa.own.no_price", "name", whatsapp.SafeText(match[0].Name)), true
			out.Values = givenValues("name", match[0].Name)
			return out, true, nil
		}
		can := slices.DeleteFunc(slices.Clone(known), func(it storefront.Item) bool { return n.newPrice(*it.PriceKobo) <= 0 })
		if len(known) > 0 && len(can) == 0 {
			out.Ask, out.More = c.t("wa.own.price_gone", "name", whatsapp.SafeText(known[0].Name), "price", priceText(c, known[0].PriceKobo)), true
			out.Values = givenValues("name", known[0].Name)
			return out, true, nil
		}
		match = can
	}
	return s.whichProduct(c, n, out, match, func(it storefront.Item) (string, string) {
		to := n.Kobo
		if n.By {
			to = n.newPrice(*it.PriceKobo)
		}
		return it.Name + refSep + priceText(c, it.PriceKobo) + " → " + storefront.FormatNaira(to), "price " + it.Name + " " + saidNaira(to)
	})
}

// newPrice is a price after it goes up or down, to the naira.
func (n shopSaid) newPrice(was int64) int64 {
	by := n.Kobo
	if n.Percent > 0 {
		by = int64(math.Round(float64(was)*n.Percent/100/100)) * 100
	}
	if n.Down {
		return was - by
	}
	return was + by
}

// whichProduct is the one product a change is to, or those it may be.
func (s *Server) whichProduct(c *chat, n shopSaid, out namedOut, match []storefront.Item, as func(storefront.Item) (label, say string)) (namedOut, bool, error) {
	switch {
	case len(match) == 0 && !n.Sure:
		return namedOut{}, false, nil
	case len(match) == 0:
		out.Ask = c.t("wa.shop.no_item", "name", whatsapp.SafeText(n.Item))
	case len(match) == 1:
		_, out.Cmd = as(match[0])
	default:
		out.Ask = c.t("wa.own.which_product")
		for _, it := range match {
			label, say := as(it)
			// One name on two pages of the shop: the command asks which.
			if len(out.Choices) < namedAsked && !slices.ContainsFunc(out.Choices, func(x namedChoice) bool { return x.Say == say }) {
				out.Choices = append(out.Choices, namedChoice{whatsapp.SafeText(label), say})
			}
		}
		if len(out.Choices) == 1 {
			out.Cmd, out.Ask, out.Choices = out.Choices[0].Say, "", nil
		}
	}
	return out, true, nil
}

// waMyPrices answers "my prices": what is sold and for how much, those off
// the page said to be.
func (s *Server) waMyPrices(ctx context.Context, c *chat) error {
	if !c.p.Can(PermStorefrontManage) {
		return c.say(ctx, s, c.t("wa.shop.denied", "org", c.tenant.Name))
	}
	if _, ok, err := s.shopNeed(ctx, c); !ok || err != nil {
		return err
	}
	items, err := s.productList(ctx, c)
	if err != nil {
		return err
	}
	items = slices.DeleteFunc(items, func(it storefront.Item) bool { return it.VariantOf != "" })
	if len(items) == 0 {
		return c.say(ctx, s, c.t("wa.own.no_products"))
	}
	const most = 30
	lines := []string{c.t("wa.own.prices")}
	for _, it := range items[:min(len(items), most)] {
		l := "• " + whatsapp.SafeText(it.Name) + ": " + priceText(c, it.PriceKobo)
		if !it.Available {
			l += " (" + c.t("wa.own.off_page") + ")"
		}
		lines = append(lines, l)
	}
	if n := len(items) - most; n > 0 {
		lines = append(lines, c.t("wa.own.and_more", "count", strconv.Itoa(n)))
	}
	return c.say(ctx, s, strings.Join(lines, "\n"))
}

// --- suppliers ---

// supplierNamed are the suppliers a name said may be, the surest only.
// Whole words of their name, so "Ali" is not Khalid Stores.
func supplierNamed(list []stock.Supplier, said string) (found []stock.Supplier, sure bool) {
	best := 1
	for _, x := range list {
		n := namedScore(said, x.Name)
		if n == 3 && matchKey(said) == matchKey(x.Name) {
			n = 4
		}
		switch {
		case n > best:
			found, best = []stock.Supplier{x}, n
		case n == best:
			found = append(found, x)
		}
	}
	return found, best >= 3
}

// whoSells are the business's suppliers, and the linked businesses it has
// not put among them (no ID): their bills and price lists are theirs all
// the same.
func (s *Server) whoSells(ctx context.Context, c *chat, on areas.State) ([]stock.Supplier, error) {
	list, err := s.chatSuppliers(ctx, c)
	if err != nil || !on.On(areas.Links) {
		return list, err
	}
	linked, _, err := s.chatLinks(ctx, c)
	if err != nil {
		return nil, err
	}
	for _, l := range linked {
		if l.State != links.Active || l.Role == "customer" || slices.ContainsFunc(list, func(x stock.Supplier) bool {
			return x.LinkID != nil && *x.LinkID == l.ID || matchKey(x.Name) == matchKey(l.Name)
		}) {
			continue
		}
		id := l.ID
		list = append(list, stock.Supplier{Name: l.Name, LinkID: &id})
	}
	return list, nil
}

func (s *Server) supplierWords(ctx context.Context, c *chat, on areas.State, n shopSaid, said bool) (namedOut, bool, error) {
	no := namedOut{}
	if !on.On(areas.Stock) || !s.Purchases.Ready() || !s.Stock.Ready() {
		return no, false, nil
	}
	if !c.p.Can(PermStorefrontManage) {
		if !n.Sure {
			return no, false, nil
		}
		return namedOut{Tell: c.t("wa.supplier.denied", "org", c.tenant.Name)}, true, nil
	}
	list, err := s.whoSells(ctx, c, on)
	if err != nil {
		return no, false, err
	}
	found, sure := supplierNamed(list, n.Who)
	who := whatsapp.SafeText(n.Who)
	out := namedOut{Kind: "waiting"}
	if n.Do == supplierAdd {
		out.Action = "buying.add"
		switch {
		case len(found) > 0 && found[0].ID != uuid.Nil && matchKey(found[0].Name) == matchKey(n.Who):
			out.Tell = c.t("wa.own.supplier_already", "name", whatsapp.SafeText(found[0].Name))
		case n.Phone == "":
			out.Ask, out.More = c.t("wa.own.supplier_phone", "name", who), true
			out.Values = givenValues("name", n.Who, "for", n.For)
		default:
			out.Cmd = "add supplier " + n.Who + " " + n.Phone
			if n.For != "" {
				out.Cmd += " for " + n.For
			}
		}
		return out, true, nil
	}
	if len(found) == 0 {
		if n.Do == supplierOwed && n.Sure {
			return namedOut{
				Action: "buying.bills",
				Tell:   c.t("wa.own.not_supplier", "name", who),
			}, true, nil
		}
		return no, false, nil
	}
	if len(found) > 1 || !sure {
		// Two it may be, or one only like the name said: asked. Each choice
		// is the same thing said of that one.
		out.Ask = c.t("wa.own.which_supplier")
		if !sure {
			out.Ask = c.t("wa.named.like", "name", who)
		}
		for _, x := range found[:min(len(found), namedAsked)] {
			one, ok, err := s.supplierDo(ctx, c, on, n, x, said)
			if err != nil {
				return no, false, err
			}
			if ok && one.Cmd != "" {
				out.Action, out.Kind = one.Action, one.Kind
				out.Choices = append(out.Choices, namedChoice{whatsapp.SafeText(x.Name), one.Cmd})
			}
		}
		if len(out.Choices) == 0 {
			return no, false, nil
		}
		return out, true, nil
	}
	return s.supplierDo(ctx, c, on, n, found[0], said)
}

// supplierDo is what is said of one supplier, as the chat's command.
func (s *Server) supplierDo(ctx context.Context, c *chat, on areas.State, n shopSaid, x stock.Supplier, said bool) (namedOut, bool, error) {
	no := namedOut{}
	name := whatsapp.SafeText(x.Name)
	switch n.Do {
	case supplierOwed:
		return namedOut{Cmd: "what do i owe " + x.Name, Kind: "read", Action: "buying.bills"}, true, nil
	case supplierPrices:
		if x.LinkID == nil || !on.On(areas.Links) {
			return namedOut{
				Action: "buying.list",
				Tell:   c.t("wa.own.no_price_list", "name", name),
			}, true, nil
		}
		return namedOut{Cmd: "prices from " + x.Name, Kind: "read", Action: "buying.list"}, true, nil
	case supplierBill:
		return s.billOf(ctx, c, on, x)
	case supplierPaid:
		if x.LinkID != nil {
			return no, false, nil // their bill's own payment (bills.go)
		}
		var owed []stock.Purchase
		if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
			var err error
			owed, err = stock.UnpaidOfTx(ctx, tx, c.tenant.ID, x.ID)
			return err
		}); err != nil {
			return no, false, err
		}
		if len(owed) == 0 || owed[0].OwedKobo <= 0 && !owed[0].Open() {
			return no, false, nil // nothing of theirs to pay: money spent
		}
		out := namedOut{Kind: "waiting", Action: "buying.pay"}
		cmd := "paid " + x.Name + " " + saidNaira(n.Kobo) + " "
		if n.How == "" {
			out.Ask = c.t("wa.own.paid_how", "name", name, "amount", storefront.FormatNaira(n.Kobo))
			out.Choices = []namedChoice{{c.t("wa.own.cash"), cmd + "cash"}, {c.t("wa.own.transfer"), cmd + "transfer"}}
			return out, true, nil
		}
		out.Cmd = cmd + n.How
		return out, true, nil
	case supplierOrder:
		out := namedOut{Kind: "waiting", Action: "buying.order"}
		switch {
		case n.Lines == "" && x.ID == uuid.Nil:
			return no, false, nil // nothing of theirs is counted here
		case n.Lines == "":
			out.Cmd = "order from " + x.Name
		case !saidCount.MatchString(n.Lines) && !said:
			out.Ask = c.t("wa.order.how_many", "name", whatsapp.SafeText(n.Lines), "supplier", name)
		case !saidCount.MatchString(n.Lines):
			out.Ask, out.More = c.t("wa.own.how_many", "name", whatsapp.SafeText(n.Lines), "supplier", name), true
		case x.LinkID != nil && on.On(areas.Links) && saidMore.MatchString(n.Lines):
			// Several things: the reader of "Buy … from @Dangote" takes them.
			out.Cmd = "Buy " + n.Lines + " from @" + x.Name
		default:
			out.Cmd = "order " + n.Lines + " from " + x.Name
		}
		return out, true, nil
	}
	// What came, or where to: of an order of theirs on its way.
	var open []stock.Purchase
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		if x.ID == uuid.Nil {
			return nil // never ordered from
		}
		var err error
		open, err = stock.PurchasesTx(ctx, tx, c.tenant.ID, stock.PurchaseFilter{Supplier: &x.ID, Open: true, Limit: 20})
		return err
	}); err != nil {
		return no, false, err
	}
	if n.Do == supplierCame {
		if !slices.ContainsFunc(open, func(o stock.Purchase) bool { return o.Status != stock.Drafted }) {
			return no, false, nil // counted in, as any goods bought
		}
		return namedOut{Cmd: "received " + n.Lines + " from " + x.Name, Kind: "waiting", Action: "buying.got"}, true, nil
	}
	out := namedOut{Kind: "waiting", Action: "buying.deliver"}
	if x.LinkID == nil {
		out.Tell = c.t("wa.own.deliver_unlinked", "name", name)
		return out, true, nil
	}
	// One they have is their own copy: told in the chat with them.
	open = slices.DeleteFunc(open, func(o stock.Purchase) bool {
		return o.Status != stock.Drafted && (o.Status != stock.Sent || o.SellerStatus != nil && *o.SellerStatus != "")
	})
	if len(open) == 0 {
		out.Ask = c.t("wa.own.no_open_order", "name", name)
		return out, true, nil
	}
	place := strings.Trim(savedNameGaps.ReplaceAllString(strings.ToLower(n.Text), "-"), "-")
	as := func(o stock.Purchase) string { return "deliver " + o.Reference + " to @" + place }
	if len(open) == 1 && said {
		out.Cmd, out.About = as(open[0]), voiceClip(whatsapp.SafeText(open[0].Words()), 60)
		return out, true, nil
	}
	// Typed, the command acts there and then: asked first.
	out.Ask = c.t("wa.own.deliver_which", "name", name, "place", "@"+place)
	for _, o := range open[:min(len(open), namedAsked)] {
		out.Choices = append(out.Choices, namedChoice{o.Reference + refSep + voiceClip(whatsapp.SafeText(o.Words()), 60), as(o)})
	}
	return out, true, nil
}

// billOf is a linked supplier's bill to pay: the one there is, or which.
// It is shown, with the account and the page to pay it on: no money moves.
func (s *Server) billOf(ctx context.Context, c *chat, on areas.State, x stock.Supplier) (namedOut, bool, error) {
	if x.LinkID == nil || !on.On(areas.Money) || !c.p.Can(PermInvoiceRead) {
		return namedOut{}, false, nil
	}
	var open []links.Bill
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		open, err = links.ListBillsTx(ctx, tx, "open", 200)
		return err
	}); err != nil {
		return namedOut{}, false, err
	}
	open = slices.DeleteFunc(open, func(b links.Bill) bool { return b.LinkID != *x.LinkID || b.DueKobo <= 0 })
	out := namedOut{Kind: "read", Action: "buying.bills"}
	as := func(b links.Bill) string { return "bill " + x.Name + " " + b.Reference }
	switch len(open) {
	case 0:
		out.Tell = c.t("wa.own.owe_one_none", "name", whatsapp.SafeText(x.Name))
	case 1:
		out.Cmd = as(open[0])
	default:
		out.Ask = c.t("wa.own.which_bill", "name", whatsapp.SafeText(x.Name))
		for _, b := range open[:min(len(open), namedAsked)] {
			out.Choices = append(out.Choices, namedChoice{b.Reference + refSep + storefront.FormatNaira(b.DueKobo) + billDue(c.lang.Tag, b), as(b)})
		}
	}
	return out, true, nil
}

var (
	saidCount     = regexp.MustCompile(`(?i)\d|\b(?:an?|one|half)\s+\w+`)
	saidMore      = regexp.MustCompile(`(?i)(?:,|\band\b|\bplus\b)\s*(?:\d|an?\s|one\s|half\s)`)
	savedNameGaps = regexp.MustCompile(`[^a-z0-9_-]+`)
)

// waWhatIOwe answers "what do i owe", "… this week" and "… <supplier>":
// for goods received from suppliers and not paid, and linked suppliers'
// bills. False when who is said is no supplier.
var whatIOweRe = regexp.MustCompile(`(?i)^\s*what\s+do\s+i\s+owe(?:\s+(.+?))?\s*\??\s*$`)

func (s *Server) waWhatIOwe(ctx context.Context, c *chat, who string) (bool, error) {
	on := s.chatAreas(ctx, c)
	week := strings.EqualFold(who, "this week")
	if week {
		who = ""
	}
	sees := on.On(areas.Stock) && s.Purchases.Ready() && c.p.Can(PermStorefrontManage)
	bills := on.On(areas.Money) && c.p.Can(PermInvoiceRead)
	if !sees && !bills {
		return true, c.say(ctx, s, c.t("wa.supplier.denied", "org", c.tenant.Name))
	}
	var list []stock.Supplier
	var open []links.Bill
	var orders []stock.Purchase
	var one *stock.Supplier
	if sees {
		var err error
		if list, err = s.whoSells(ctx, c, on); err != nil {
			return true, err
		}
	}
	if who != "" {
		x, _, err := stock.FindSupplier(list, who)
		if err != nil {
			return false, nil //nolint:nilerr // no supplier's name: not this
		}
		one = &x
	}
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		if bills {
			if open, err = links.ListBillsTx(ctx, tx, "open", 200); err != nil {
				return err
			}
		}
		if one != nil && one.ID != uuid.Nil {
			orders, err = stock.PurchasesTx(ctx, tx, c.tenant.ID, stock.PurchaseFilter{Supplier: &one.ID, Limit: 50})
		}
		return err
	}); err != nil {
		return true, err
	}
	billLine := func(b links.Bill) string {
		return c.t("bill.list_line", "reference", b.Reference, "supplier", whatsapp.SafeText(b.SupplierName), "amount", storefront.FormatNaira(b.DueKobo)) + billDue(c.lang.Tag, b)
	}
	if one != nil {
		return true, c.say(ctx, s, s.oweOne(c, *one, orders, open, bills, billLine))
	}
	var total int64
	var lines, later []string
	now := time.Now().In(storefront.Lagos)
	sunday := now.AddDate(0, 0, (7-int(now.Weekday()))%7).Format(time.DateOnly)
	var toPay []string // bills of orders to be paid now: not owed
	for _, b := range open {
		if b.PayBy != nil {
			toPay = append(toPay, billLine(b))
			continue
		}
		if week && (b.DueOn == "" || b.DueOn > sunday) {
			later = append(later, billLine(b))
			continue
		}
		total += b.DueKobo
		lines = append(lines, billLine(b))
	}
	for _, x := range list {
		if x.OwedKobo <= 0 {
			continue
		}
		l := c.t("wa.own.owed_line", "name", whatsapp.SafeText(x.Name), "amount", storefront.FormatNaira(x.OwedKobo))
		if week {
			later = append(later, l) // goods had: no day they are due by
			continue
		}
		total += x.OwedKobo
		lines = append(lines, l)
	}
	head := c.t("wa.own.owe_total", "amount", storefront.FormatNaira(total))
	if week {
		head = c.t("wa.own.due_week", "amount", storefront.FormatNaira(total))
	}
	if len(lines) == 0 {
		head = c.t("wa.own.owe_none")
		if week {
			head = c.t("wa.own.due_none")
		}
	}
	out := append([]string{head}, lines[:min(len(lines), 20)]...)
	if len(later) > 0 {
		out = append(append(out, c.t("wa.own.not_due")), later[:min(len(later), 10)]...)
	}
	if len(toPay) > 0 {
		out = append(append(out, c.t("bill.to_pay_title")), toPay[:min(len(toPay), 10)]...)
	}
	return true, c.say(ctx, s, strings.Join(out, "\n"))
}

// oweOne is what is owed to one supplier: a linked one's bills, or
// another's orders received; then what is still to come from them.
func (s *Server) oweOne(c *chat, x stock.Supplier, orders []stock.Purchase, open []links.Bill, bills bool, billLine func(links.Bill) string) string {
	name := whatsapp.SafeText(x.Name)
	var total int64
	var lines, toPay []string
	if x.LinkID != nil {
		if !bills {
			return c.t("bill.denied", "org", c.tenant.Name)
		}
		for _, b := range open {
			if b.LinkID == *x.LinkID && b.PayBy != nil {
				toPay = append(toPay, billLine(b)) // an order to be paid now: not owed
			} else if b.LinkID == *x.LinkID {
				total += b.DueKobo
				lines = append(lines, billLine(b))
			}
		}
	} else {
		total = x.OwedKobo
		for _, o := range orders {
			if o.OwedKobo > 0 {
				lines = append(lines, c.t("wa.own.owed_order", "reference", o.Reference, "items", voiceClip(whatsapp.SafeText(o.Words()), 80), "amount", storefront.FormatNaira(o.OwedKobo)))
			}
		}
	}
	head := c.t("wa.own.owe_one", "name", name, "amount", storefront.FormatNaira(total))
	if total <= 0 {
		head = c.t("wa.own.owe_one_none", "name", name)
	}
	out := append([]string{head}, lines[:min(len(lines), 10)]...)
	if len(toPay) > 0 {
		out = append(append(out, c.t("bill.to_pay_title")), toPay[:min(len(toPay), 10)]...)
	}
	var coming []string
	for _, o := range orders {
		if o.Open() && o.Status != stock.Drafted && len(coming) < 5 {
			coming = append(coming, c.t("wa.own.coming_line", "reference", o.Reference, "items", voiceClip(whatsapp.SafeText(o.Words()), 80), "status", c.t("purchase.status_"+o.Status)))
		}
	}
	if len(coming) > 0 {
		out = append(append(out, c.t("wa.own.coming")), coming...)
	}
	return strings.Join(out, "\n")
}

// --- linked businesses ---

var (
	tellNotBiz = regexp.MustCompile(`(?i)^(?:me|us|him|her|them|it|the|my|our|your|a|an|everyone|everybody|all|customers?|staff|taskiem)\b`)
	tellThat   = regexp.MustCompile(`(?i)^[\s,:-]*(?:(?:that|say|saying)\s+)?`)
	tellTo     = regexp.MustCompile(`(?i)^to\s+`)
)

// linkedWords is a message to a linked business. One to anyone else is not
// ours, but to a supplier who is not linked, which is said.
func (s *Server) linkedWords(ctx context.Context, c *chat, n shopSaid, said bool) (namedOut, bool, error) {
	no := namedOut{}
	if tellNotBiz.MatchString(n.Text) {
		return no, false, nil
	}
	list, _, err := s.chatLinks(ctx, c)
	if err != nil {
		return no, false, err
	}
	hit, used := links.Mentioned(list, n.Text)
	out := namedOut{Kind: "waiting", Action: "links.ask"}
	if used == 0 {
		if !s.Purchases.Ready() || !c.p.Can(PermStorefrontManage) {
			return no, false, nil
		}
		sups, err := s.chatSuppliers(ctx, c)
		if err != nil {
			return no, false, err
		}
		text := " " + matchKey(n.Text) + " "
		for _, x := range sups {
			if strings.HasPrefix(text, " "+matchKey(x.Name)+" ") {
				out.Tell = c.t("wa.own.not_linked", "name", whatsapp.SafeText(x.Name))
				return out, true, nil
			}
		}
		return no, false, nil
	}
	rest := strings.TrimSpace(tellThat.ReplaceAllString(string([]rune(n.Text)[used:]), ""))
	if to := tellTo.ReplaceAllString(rest, ""); to != rest {
		rest = "Please " + to // "tell Dangote to call me"
	}
	if rest == "" {
		return no, false, nil
	}
	if len(hit) == 1 && said {
		out.Cmd = "ask " + hit[0].Name + " " + rest // waits for the tap
		return out, true, nil
	}
	out.Ask = c.t("wa.own.send_it", "name", whatsapp.SafeText(hit[0].Name), "text", whatsapp.SafeText(rest))
	if len(hit) > 1 {
		out.Ask = c.t("wa.own.send_which", "text", whatsapp.SafeText(rest))
	}
	for _, l := range hit[:min(len(hit), namedAsked)] {
		label := whatsapp.SafeText(l.Name)
		if len(hit) == 1 {
			label = c.t("wa.own.send")
		}
		out.Choices = append(out.Choices, namedChoice{label, "ask " + l.Name + " " + rest})
	}
	return out, true, nil
}

// waShopSaidCommand answers the commands these words come to that the chat
// had none for: "my prices" and "what do i owe".
func (s *Server) waShopSaidCommand(ctx context.Context, c *chat, text, cmd string) (bool, error) {
	if c.p == nil || c.tenant.ID == uuid.Nil {
		return false, nil // no business to speak of
	}
	if cmd == "my prices" && s.chatAreas(ctx, c).On(areas.Storefront) {
		return true, s.waMyPrices(ctx, c)
	}
	if m := whatIOweRe.FindStringSubmatch(text); m != nil {
		return s.waWhatIOwe(ctx, c, m[1])
	}
	return false, nil
}

// daySaid is a day as said, a weekday with its capital ("next Friday").
func daySaid(s string) string {
	w := strings.Fields(s)
	for i := range w {
		if strings.HasSuffix(w[i], "day") && w[i] != "today" {
			w[i] = strings.ToUpper(w[i][:1]) + w[i][1:]
		}
	}
	return whatsapp.SafeText(strings.Join(w, " "))
}
