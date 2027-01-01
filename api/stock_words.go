package api

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/understanding"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Stock in the words people say (VC4, docs/spec/build-plan-voice-more.md),
// typed or said: a count ("we counted 18 bags of rice", "rice is 18 bags
// now", "we have 18 bags of rice left"), stock gone with why ("used 3 bags
// of flour", "2 crates spoilt", "1 carton missing"), the price ("how much
// is rice?"), and what is running low.

var (
	// countedRe: "we counted 18 bags of rice", "counted 18 rice".
	countedRe = regexp.MustCompile(`(?i)^(?:we\s+|i\s+)?counted\s+(\d[\d,]*)\s+(.+)$`)
	// countLeftRe: "we have 18 bags of rice left", "18 bags of rice remain".
	countLeftRe = regexp.MustCompile(`(?i)^(?:(?:we|i)\s+(?:have|get|got)\s+|there\s+(?:is|are)\s+)?(\d[\d,]*)\s+(.+?)\s+(?:left|remaining|remain|remains)$`)
	// countNowRe: "rice is 18 bags now", "rice is now 18".
	countNowRe = regexp.MustCompile(`(?i)^(.+?)\s+(?:is|are)\s+(?:now\s+)?(\d[\d,]*)(?:\s+(\S+))?(?:\s+now)?$`)
	// usedRe: "used 3 bags of flour", "we used 3 bags of flour".
	usedRe = regexp.MustCompile(`(?i)^(?:we\s+|i\s+)?(?:used|use|consumed|finished)\s+(\d[\d,]*\s+.+)$`)
	// lostLeadRe: "lost 1 carton of milo", "we lost 1 carton".
	lostLeadRe = regexp.MustCompile(`(?i)^(?:we\s+|i\s+)?(lost|damaged|wasted|threw\s+away)\s+(\d[\d,]*\s+.+)$`)
	// removeRe: "remove 2 crates of coke", "take 2 crates of coke out of
	// stock": no reason said, so it is always asked first.
	removeRe = regexp.MustCompile(`(?i)^(?:please\s+)?(?:(?:remove|deduct|minus|subtract)\s+(\d[\d,]*\s+.+?)(?:\s+(?:from|out\s+of)\s+(?:the\s+|my\s+|our\s+)?(?:stock|store|shop))?|take\s+(\d[\d,]*\s+.+?)\s+(?:from|out\s+of|off)\s+(?:the\s+|my\s+|our\s+)?(?:stock|store|shop))$`)
	// remainRe: "coke remain 30 bottles", "rice left 5".
	remainRe = regexp.MustCompile(`(?i)^(.+?)\s+(?:(?:don|e|now|is|are)\s+)?(?:remain|remains|remaining|left)\s+(?:only\s+|just\s+)?(\d[\d,]*)(?:\s+(\S+))?$`)
	// pricedRe: "how much is rice", "what is the price of rice", "how much
	// does rice cost".
	pricedRe = regexp.MustCompile(`(?i)^(?:how\s+much\s+(?:is|are)\s+(?:a\s+|the\s+|one\s+)?(.+?)|what(?:'s|\s+is)\s+the\s+price\s+of\s+(?:a\s+|the\s+)?(.+?)|how\s+much\s+(?:does|do)\s+(?:a\s+|the\s+|one\s+)?(.+?)\s+cost)$`)
	// lowRe: "what's running low", "what is low", "running low", "what do
	// we need to buy".
	lowRe = regexp.MustCompile(`(?i)^(?:what(?:'s|\s+is|\s+are)\s+(?:running\s+)?low|(?:what\s+is\s+|what's\s+)?running\s+(?:low|out)|what\s+do\s+(?:we|i)\s+need\s+to\s+(?:buy|restock|order)|what\s+should\s+(?:we|i)\s+(?:buy|restock|order)|(?:what|which)\s+(?:stock|items?|goods|things?)\s+(?:is|are)\s+(?:running\s+)?low)(?:\s+(?:in|on)\s+(?:my\s+|our\s+|the\s+)?(?:stock|shop|store))?$`)
)

// stockSaid is what stock words are: "low", "price", "reprice", "count",
// "adjust", or "remain" and "remove" (a count and an adjustment always
// shown first, also when said), with the words the chat's own command takes ("rice 18",
// "3 bags of rice used"); "" for words that are not about stock. A count
// or a loss is only about something the business stocks: "we used 5,000
// for fuel" and "we have 2 days left" are not.
func (s *Server) stockSaid(ctx context.Context, c *chat, text string) (kind, args string, err error) {
	t := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(text), "?!."))
	if t == "" || owingRe.MatchString(t) {
		return "", "", nil
	}
	if lowRe.MatchString(t) {
		return "low", "", nil
	}
	has := func(name string) (bool, error) { return s.stockHas(ctx, c, name) }
	adjustFits := func(a string) (string, string, error) {
		adj, _, ok := adjustSaid(a)
		if !ok {
			return "", "", nil
		}
		ok, err := has(adj.Name)
		if _, rest, said := unitOfName(adj.Name); err == nil && !ok && said {
			// "1 glass of chapman", counted in glasses (waStockAdjust).
			ok, err = has(rest)
		}
		if err != nil || !ok {
			return "", "", err
		}
		return "adjust", a, nil
	}
	if m := countedRe.FindStringSubmatch(t); m != nil {
		return s.stockCountFits(ctx, c, m[2], m[1])
	}
	if m := countLeftRe.FindStringSubmatch(t); m != nil {
		return s.stockCountFits(ctx, c, m[2], m[1])
	}
	if m := removeRe.FindStringSubmatch(t); m != nil {
		kind, args, err := adjustFits("-" + m[1] + m[2])
		if kind != "" {
			kind = "remove"
		}
		return kind, args, err
	}
	if m := remainRe.FindStringSubmatch(t); m != nil {
		what := m[1]
		if understanding.UnitOne(m[3]) != "" {
			what = m[3] + " of " + what
		} else if m[3] != "" {
			return "", "", nil // "rice remain 2 days"
		}
		kind, args, err := s.stockCountFits(ctx, c, what, m[2])
		if kind != "" {
			kind = "remain"
		}
		return kind, args, err
	}
	if m := usedRe.FindStringSubmatch(t); m != nil {
		return adjustFits(m[1] + " used")
	}
	if m := lostLeadRe.FindStringSubmatch(t); m != nil {
		return adjustFits(m[2] + " " + strings.Fields(strings.ToLower(m[1]))[0])
	}
	// "2 crates spoilt", "1 carton of milo missing": how many first, a
	// loss word last.
	if f := strings.Fields(t); len(f) >= 3 && adjustLeadRe.MatchString(t) && lossWords[strings.ToLower(f[len(f)-1])] {
		return adjustFits(t)
	}
	if m := countNowRe.FindStringSubmatch(t); m != nil {
		// "rice is 18 bags now"; "rice is 45,000 now" with no unit is
		// more likely its price than a count: not taken.
		n, _ := strconv.ParseInt(strings.ReplaceAll(m[2], ",", ""), 10, 64)
		switch unit := strings.ToLower(m[3]); {
		case (unit == "" || unit == "now") && n >= 1000:
			return "", "", nil
		case nairaUnits[unit]:
			// "rice is now 48,000 naira": its price, never a count.
			if ok, err := has(m[1]); err != nil || !ok {
				return "", "", err
			}
			return "reprice", "price " + m[1] + " " + strconv.FormatInt(n, 10), nil
		case unit != "" && unit != "now" && understanding.UnitOne(unit) == "":
			// "rice is 2 days old": a word that counts no stock, unless it
			// is the business's own unit for it ("cloth is 6 wrappers now").
			if ok, err := s.stockCountedIn(ctx, c, m[1], unit); err != nil || !ok {
				return "", "", err
			}
		}
		if ok, err := has(m[1]); err != nil || !ok {
			return "", "", err
		}
		if unit := m[3]; unit != "" && !strings.EqualFold(unit, "now") {
			args, _ := stockCountArgs(unit+" of "+m[1], strconv.FormatInt(n, 10))
			return "count", args, nil // in the unit said, which its own may not be
		}
		return "count", m[1] + " " + strconv.FormatInt(n, 10), nil
	}
	if m := pricedRe.FindStringSubmatch(t); m != nil {
		name := strings.TrimSpace(m[1] + m[2] + m[3])
		if ok, err := has(name); err != nil || !ok {
			return "", "", err
		}
		return "price", name, nil
	}
	return "", "", nil
}

// stockCountFits is a count said of something the business stocks.
func (s *Server) stockCountFits(ctx context.Context, c *chat, what, n string) (string, string, error) {
	args, name := stockCountArgs(what, n)
	if ok, err := s.stockHas(ctx, c, name); err != nil || !ok {
		return "", "", err
	}
	return "count", args, nil
}

// nairaUnits say a figure is money.
var nairaUnits = map[string]bool{"naira": true, "n": true, "ngn": true, "bucks": true}

// waStockWords answers those words; false for any other.
func (s *Server) waStockWords(ctx context.Context, c *chat, text string) (bool, error) {
	kind, args, err := s.stockSaid(ctx, c, text)
	if err != nil || kind == "" {
		return false, err
	}
	switch kind {
	case "low":
		return true, s.waStockLow(ctx, c)
	case "count", "remain":
		return true, s.waStockCount(ctx, c, args)
	case "adjust", "remove":
		return true, s.waStockAdjust(ctx, c, args)
	case "reprice":
		// The storefront's own word, with its right and its Yes.
		return s.waShopCommand(ctx, c, args, strings.ToLower(args))
	}
	return true, s.waStockPrice(ctx, c, args)
}

// stockCountArgs are "count"'s words for how many of what was said, and
// the thing's name: "bags of rice", 18: "18 bags of rice". The unit is
// kept, as it may not be the thing's own ("4 crates" of a thing counted in
// bottles is not 4).
func stockCountArgs(what, n string) (args, name string) {
	f := strings.Fields(what)
	n = strings.ReplaceAll(n, ",", "")
	unit := ""
	switch {
	case len(f) > 2 && strings.EqualFold(f[1], "of"):
		unit, f = f[0], f[2:]
	case len(f) > 1 && understanding.UnitOne(f[0]) != "":
		unit, f = f[0], f[1:]
	}
	name = strings.Join(f, " ")
	switch _, err := strconv.Atoi(f[len(f)-1]); {
	case unit == "":
		return name + " " + n, name
	case err == nil: // "iPhone 13": its number is not how many
		return name + " " + n + " " + unit, name
	}
	return n + " " + unit + " of " + name, name
}

// stockHas reports whether the stock has something by that name.
func (s *Server) stockHas(ctx context.Context, c *chat, name string) (bool, error) {
	_, items, err := s.stockItems(s.waTablesCtx(ctx, c), c.tenant.ID)
	if errors.Is(err, errStockOff) {
		return false, nil
	}
	return len(matchStock(items, name)) > 0, err
}

// stockCountedIn reports whether something stocked called name is counted
// in unit, one or many of it.
func (s *Server) stockCountedIn(ctx context.Context, c *chat, name, unit string) (bool, error) {
	_, items, err := s.stockItems(s.waTablesCtx(ctx, c), c.tenant.ID)
	if errors.Is(err, errStockOff) {
		return false, nil
	}
	one := func(u string) string { return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(u)), "s") }
	for _, it := range matchStock(items, name) {
		if it.Unit != "" && one(it.Unit) == one(unit) {
			return true, err
		}
	}
	return false, err
}

// waStockPrice answers what something costs, and how many there are.
func (s *Server) waStockPrice(ctx context.Context, c *chat, name string) error {
	if !c.p.Can(PermTableRead) {
		return c.say(ctx, s, c.t("wa.stock.denied_read", "org", c.tenant.Name))
	}
	_, items, ok, err := s.stockChatItems(ctx, c)
	if !ok || err != nil {
		return err
	}
	match := matchStock(items, name)
	switch {
	case len(match) == 0:
		return c.say(ctx, s, c.t("wa.shop.no_item", "name", whatsapp.SafeText(name)))
	case len(match) > 1:
		return s.stockPick(ctx, c, &chatShop{Action: "stock_show", Name: name}, match)
	}
	it := match[0]
	if it.PriceKobo == nil {
		return s.stockSay(ctx, c, it)
	}
	unit := it.Unit
	if unit == "" {
		unit = "one"
	}
	msg := c.t("wa.stock.price", "name", whatsapp.SafeText(it.Name), "price", invoicing.Naira(*it.PriceKobo), "unit", whatsapp.SafeText(stock.Singular(unit)))
	if it.Stock != nil {
		msg += " " + c.t("wa.stock.price_have", "count", whatsapp.SafeText(it.Quantity(*it.Stock)))
	}
	return c.say(ctx, s, msg)
}

// waSaleNoStock records a sale said while no stock is kept (VD6): as
// money in for the sale, and the offer to keep stock said once.
func (s *Server) waSaleNoStock(ctx context.Context, c *chat, text string) (bool, error) {
	f := strings.Fields(text)
	if len(f) < 3 || (!strings.EqualFold(f[0], "sold") && !strings.EqualFold(f[0], "sell")) {
		return false, nil
	}
	if creditWordRe.MatchString(text) {
		// Sold on credit: no money came in; the chat's own words for it.
		return false, nil
	}
	if _, err := s.stockShopOf(ctx, c.tenant.ID); !errors.Is(err, errStockOff) {
		return false, err
	}
	// The amount: the last figure said as money ("for 90,000", "90k
	// cash"), never how many ("sold 3 bags of rice" is asked how much).
	var kobo int64
	cut := -1
	for i := len(f) - 1; i > 0; i-- {
		if k, ok := parseKobo(strings.Trim(f[i], ".,;:")); ok && k > 0 && soldForFigure(f, i, k) {
			kobo, cut = k, i
			break
		}
	}
	if kobo == 0 {
		return false, nil
	}
	// "sold 2 bags at 45,000 each": the price of one, times how many.
	if tail := strings.ToLower(strings.Join(f[cut+1:], " ")); strings.HasPrefix(tail, "each") || strings.HasPrefix(tail, "apiece") ||
		strings.HasPrefix(tail, "a piece") || strings.HasPrefix(tail, "per ") {
		if n, err := strconv.ParseInt(f[1], 10, 64); err == nil && n > 1 && n <= 10000 {
			kobo *= n
		}
	}
	what := strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(strings.Join(f[1:cut], " ")), " for"), " at"))
	if what == "" {
		// "sold 5000 naira bread": what it was follows the money.
		what = expenseHow.ReplaceAllString(soldForLead.ReplaceAllString(strings.TrimSpace(strings.Join(f[cut+1:], " ")), ""), "$1")
		if what == "" || evHowOnly.MatchString(what) {
			what = "a sale"
		}
	}
	// The offer, once, over what the money words say next (a Yes, or
	// what was recorded).
	once, err := s.saidOnce(ctx, c.tenant.ID, "keep_stock_offer")
	if err != nil {
		return true, err
	}
	if once {
		c.note = c.t("wa.stock.offer_keep", "example", "add 50 bags of rice at 45,000")
	}
	_, err = s.waMoneyCommand(ctx, c, "cash in "+strconv.FormatInt(kobo/100, 10)+" for sale: "+what)
	return true, err
}

var (
	soldForLead = regexp.MustCompile(`(?i)^(?:(?:naira|worth|of)\s+)+`)
	evHowOnly   = regexp.MustCompile(`(?i)^(?:naira|cash|transfer|pos|today|each)$`)
)

// soldForAfter are the words that may follow what something was sold for,
// besides voiceBareAfter's.
var soldForAfter = map[string]bool{"each": true, "apiece": true, "a": true, "per": true, "worth": true, "of": true, "this": true}

// soldForFigure reports whether the figure at i of a sale's words is what
// it was sold for: said as money (₦, "k", "naira"), after "for" or "at",
// or ₦100 or more with nothing after it that it could be counting. "3" of
// "sold 3 bags of rice" and "13" of "sold iphone 13" are not.
func soldForFigure(f []string, i int, kobo int64) bool {
	word := func(k int) string {
		if k < 0 || k >= len(f) {
			return ""
		}
		return strings.ToLower(strings.Trim(f[k], ".,;:!?"))
	}
	if strings.Trim(word(i), "0123456789.,") != "" || word(i+1) == "naira" || word(i-1) == "for" || word(i-1) == "at" {
		return true
	}
	next := word(i + 1)
	return kobo >= 10_000 && (next == "" || voiceBareAfter[next] || soldForAfter[next])
}

// saidOnce reports whether what is said now for the first time to the
// business, marking it said.
func (s *Server) saidOnce(ctx context.Context, tenant uuid.UUID, what string) (bool, error) {
	first := false
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `INSERT INTO tenant_said_once (tenant_id, what) VALUES ($1, $2) ON CONFLICT DO NOTHING`, tenant, what)
		first = err == nil && tag.RowsAffected() == 1
		return err
	})
	return first, err
}
