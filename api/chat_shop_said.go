package api

// Products, the shop page, suppliers and linked businesses in people's
// own words (docs/spec/voice.md §45, VT6): "increase rice by 2,000",
// "close till Monday", "how much do I owe Dangote". Typed and said are
// read by the same rules.
//
// This file reads the words alone. What they are of is looked for after
// (chat_shop_find.go), and they become the chat's own command. Whole
// sentences only: nothing in them is left unread.

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// What is said to be done (shopSaid.Do).
const (
	saidAdd     = "add"
	saidPrice   = "price"
	saidSells   = "sells" // "we now sell zobo at 500": a new product, or a new price
	saidHide    = "hide"
	saidShow    = "show"
	saidService = "service"
	saidHours   = "hours"
	saidClose   = "close"
	saidFront   = "front"
	saidSay     = "say"

	supplierAdd     = "supplier_add"
	supplierOwed    = "supplier_owed"
	supplierPrices  = "supplier_prices"
	supplierPaid    = "supplier_paid"
	supplierOrder   = "supplier_order"
	supplierCame    = "supplier_came"
	supplierDeliver = "supplier_deliver"
	supplierBill    = "supplier_bill"
	linkedTell      = "linked_tell"
)

// shopSaid is a sentence read.
type shopSaid struct {
	Do string
	// Item is a product or a service; Who a supplier or a linked business.
	Item, Who string
	// Kobo is a price or an amount, 0 when not said. By: the price goes up
	// (or, Down, down) by it, or by Percent.
	Kobo     int64
	By, Down bool
	Percent  float64
	Minutes  int
	Hours    shopHoursSaid
	// Until is what follows "till", For a time from now, Why the rest.
	Until string
	Days  int
	// Later is a day to come it was said to be closed on.
	Later string
	Why   string
	On    bool
	// Phone and For are a new supplier's; How is cash or transfer; Lines
	// what is ordered or came; Text what a business is told.
	Phone, For, How, Lines, Text string
	// To: "tell them to …".
	To bool
	// Say is the chat's own command, whole.
	Say, Kind, Action string
	// Sure: it can be of nothing else. Else it is one only when what it
	// names is found.
	Sure bool
}

const (
	shMoney = `((?:₦|n|ngn\s?)?\d[\d,]*(?:\.\d+)?\s?[km]?)(?:\s*(?:naira|bucks))?`
	shPct   = `(\d+(?:\.\d+)?)\s*(?:%|percent|per\s+cent)`
	shWe    = `(?:i|we)(?:'ve|'re)?`
	shMy    = `(?:(?:my|our|the|this|di)\s+)?`
	// shPage is the shop page, however it is called.
	shPage = `(?:(?:online\s+)?(?:shop|store)(?:\s+(?:page|front))?|(?:web\s?)?(?:page|site)|storefront|catalogue|catalog|products?|product\s+list|menu)`
	shDid  = `(?:(?:has|have|had|don|just|already|now|finally|been)\s+)*`
	shShow = `(?:(?:show|give|send|tell|let)\s+(?:me|us)(?:\s+see)?\s+|(?:see|open|view|check|list|what(?:'s|\s+is|\s+are)|where(?:'s|\s+is))\s+|i\s+(?:want|wan|need)\s+(?:to\s+see\s+)?)`
	shUp   = `(?:increase|raise|up|bump(?:\s+up)?|hike|push\s+up|jack\s+up)`
	shDown = `(?:reduce|lower|decrease|drop|cut|slash|bring\s+down|comot\s+from)`
	shSet  = `(?:change|set|make|update|put|adjust|move|bring|take|edit|correct)`
	shAt   = `(?:\s*(?:,|at|for|to|is|be|na|=|now|costs?|goes\s+for|sell(?:ing|s)?\s+(?:at|for)|with\s+(?:a\s+)?price\s+of|price\s*(?:is|na)?|the\s+price\s+is|each)\s*)+`
)

func shRe(s string) *regexp.Regexp { return regexp.MustCompile(`(?i)^(?:` + s + `)$`) }

var (
	// shWish comes before a change that is only shown and asked for, so
	// wanting it is asking for it.
	shWish  = regexp.MustCompile(`(?i)^(?:(?:i|we)\s+(?:want|wan|wanna|need|would\s+like|like)(?:\s+to)?|(?:i|we)'d\s+like\s+to|(?:let's|let\s+us|make\s+(?:i|we)|help\s+me(?:\s+to)?|go\s+ahead\s+and|you\s+(?:can|should)|time\s+to))\s+`)
	shAskMe = regexp.MustCompile(`(?i)^(?:please\s+|pls\s+|abeg\s+)?(?:can|could|will|would)\s+you\b`)

	// shNoItem are words no product's name is: a sentence taken for a name
	// is none.
	shNoItem  = regexp.MustCompile(`(?i)(?:^(?:on|to|in|for|at|add|create|upload|put|new\s+product|set|change)\b|^(?:it|that|this|them|am|one|everything|all|something|anything|nothing|money|cash|stock|price|the|my|our|a|an|me|us|you|him|her|sale|customer|order|booking|rider|invoice|bill|supplier|staff|list|note|reminder|task|debt|expense|automation|rent|salary|fuel|diesel)$|\b(?:if|when|because|who|what|which|where|how|why|i|we|is|are|was|were|has|have|had|will|would|should|not|never|don't|didn't|sold|bought|paid|owes?|owing|received|customer|supplier|invoice|reminder)\b|[?!;:]|n't\b)`)
	shCounted = regexp.MustCompile(`(?i)^\d[\d,]*\s*(?:x\s+)?(?:bags?|cartons?|pieces?|pcs|crates?|packs?|packets?|bottles?|mudus?|dozens?|sachets?|rolls?|yards?|tins?|cups?|kilos?|kg|litres?|boxe?s?|bundles?|more|of|units?)\b`)
	shOwn     = regexp.MustCompile(`(?i)(?:'s|s')$`)
	shEvery   = shRe(`(?:all|every|everything|each)(?:\s+(?:of\s+)?(?:my|our|the))?(?:\s+(?:products?|prices?|items?|things?|goods))?(?:\s+(?:in|on)\s+` + shMy + shPage + `)?|(?:my|our|the)\s+(?:products|prices|items|goods)`)
)

// saidItem is a product's name as said, without what is no part of it.
func saidItem(s string) (string, bool) {
	s = strings.Trim(strings.TrimSpace(s), " ,.-\"'“”")
	for {
		cut := s
		for _, w := range []string{"the ", "my ", "our ", "called ", "named ", "price of ", "price for ", "a new product ", "a product ", "new product ", "product ", "item ", "one ", "di "} {
			if len(cut) > len(w) && strings.EqualFold(cut[:len(w)], w) {
				cut = strings.TrimLeft(cut[len(w):], " ,:")
			}
		}
		if cut == s {
			break
		}
		s = cut
	}
	s = strings.TrimSpace(regexp.MustCompile(`(?i)(?:'s)?\s+price$`).ReplaceAllString(s, ""))
	if s == "" || len([]rune(s)) > 80 || len(strings.Fields(s)) > 7 || shNoItem.MatchString(s) || shCounted.MatchString(s) {
		return "", false
	}
	return s, true
}

// saidWho is a business's name as said: a supplier's or a linked one's.
func saidWho(s string) (string, bool) {
	s = strings.Trim(strings.TrimSpace(s), " ,.-:")
	for _, w := range []string{"my supplier ", "our supplier ", "the supplier ", "supplier ", "called ", "named "} {
		if len(s) > len(w) && strings.EqualFold(s[:len(w)], w) {
			s = strings.TrimSpace(s[len(w):])
		}
	}
	if len(strings.Fields(s)) > 5 || !namedName(s) || nmTheirs.MatchString(s) || nmNobody.MatchString(s) {
		return "", false
	}
	return s, true
}

func saidKobo(s string) (int64, bool) {
	return storefront.ParsePrice(strings.Join(strings.Fields(s), ""))
}

// shopTold reports whether an amount is surely money: said with a k, a
// comma, ₦ or naira, or no small count.
func shopTold(s string, kobo int64) bool {
	return kobo >= 100_00 || regexp.MustCompile(`(?i)[₦k,]|naira`).MatchString(s)
}

type shopShape struct {
	re *regexp.Regexp
	to func(m []string) (shopSaid, bool)
	// told: said of what has happened, so wanting it is not saying it.
	told bool
}

func shSay(re, say, kind, action string) shopShape {
	return shopShape{re: shRe(re), to: func([]string) (shopSaid, bool) {
		return shopSaid{Do: saidSay, Say: say, Kind: kind, Action: action, Sure: true}, true
	}}
}

// shPriceTo is a price changed to an amount; sure when "price" was said.
func shPriceTo(re string, item, amount int, sure bool) shopShape {
	return shopShape{re: shRe(re), to: func(m []string) (shopSaid, bool) {
		k, ok := saidKobo(m[amount])
		if shEvery.MatchString(strings.TrimSpace(m[item])) {
			return shopSaid{Do: saidPrice, Item: "", Kobo: k, Sure: sure}, ok && sure
		}
		it, named := saidItem(m[item])
		return shopSaid{Do: saidPrice, Item: it, Kobo: k, Sure: sure}, ok && named && (sure || shopTold(m[amount], k))
	}}
}

// shPriceBy is a price put up or down by an amount, or by so many percent.
func shPriceBy(re string, item, amount int, down, sure bool) shopShape {
	return shopShape{re: shRe(re), to: func(m []string) (shopSaid, bool) {
		n := shopSaid{Do: saidPrice, By: true, Down: down, Sure: sure}
		if p := regexp.MustCompile(`(?i)^` + shPct + `$`).FindStringSubmatch(strings.TrimSpace(m[amount])); p != nil {
			n.Percent, _ = strconv.ParseFloat(p[1], 64)
			if n.Percent <= 0 || n.Percent > 500 || down && n.Percent >= 100 {
				return shopSaid{}, false
			}
		} else {
			k, ok := saidKobo(regexp.MustCompile(`(?i)\s*(?:naira|bucks)$`).ReplaceAllString(strings.TrimSpace(m[amount]), ""))
			if !ok || !sure && !shopTold(m[amount], k) {
				return shopSaid{}, false // "increase rice by 20": bags, it may be
			}
			n.Kobo = k
		}
		if shEvery.MatchString(strings.TrimSpace(m[item])) {
			n.Sure = true
			return n, true
		}
		it, ok := saidItem(m[item])
		n.Item = it
		return n, ok
	}}
}

func shItem(re, do string, sure bool) shopShape {
	return shopShape{re: shRe(re), to: func(m []string) (shopSaid, bool) {
		it, ok := saidItem(m[1])
		return shopSaid{Do: do, Item: it, Sure: sure}, ok
	}}
}

// shNew is a new product, its price asked for when not said.
// shTwoItems is a name with another thing's price in it.
var shTwoItems = regexp.MustCompile(`(?i)\s(?:at|for|to|is)\s+₦?\d[\d,]*k?\s*(?:,|and\b)`)

func shNew(re string, do string, sure bool) shopShape {
	return shopShape{re: shRe(re), to: func(m []string) (shopSaid, bool) {
		n := shopSaid{Do: do, Sure: sure}
		var ok bool
		if n.Item, ok = saidItem(m[1]); !ok {
			return n, false
		}
		if shTwoItems.MatchString(n.Item) {
			n.Item = "" // "zobo at 500 and chapman": one at a time
			return n, true
		}
		if m[2] != "" {
			if n.Kobo, ok = saidKobo(m[2]); !ok {
				return n, false
			}
		}
		return n, true
	}}
}

func shSupplier(re, do string, sure bool) shopShape {
	return shopShape{re: shRe(re), to: func(m []string) (shopSaid, bool) {
		who, ok := saidWho(m[1])
		return shopSaid{Do: do, Who: shOwn.ReplaceAllString(who, ""), Sure: sure}, ok
	}}
}

func shPaid(re string, who, amount, how int) shopShape {
	return shopShape{told: true, re: shRe(re), to: func(m []string) (shopSaid, bool) {
		k, ok := saidKobo(m[amount])
		w, named := saidWho(m[who])
		h := m[how]
		if h == "" && len(m) > how+1 {
			h = m[how+1] // "for the last supply, cash"
		}
		return shopSaid{Do: supplierPaid, Who: w, Kobo: k, How: nmHowOf(h)}, ok && named
	}}
}

// shOrder is goods wanted from a supplier; lines and who are its groups.
func shOrder(re string, lines, who int) shopShape {
	return shopShape{re: shRe(re), to: func(m []string) (shopSaid, bool) {
		w, ok := saidWho(m[who])
		l := strings.Trim(strings.TrimSpace(m[lines]), " ,.")
		if len(m) > 3 && strings.TrimSpace(m[3]) != "" { // "order rice from Dangote", then "20 bags"
			l = strings.TrimSpace(m[3]) + " of " + l
		}
		return shopSaid{Do: supplierOrder, Who: w, Lines: l}, ok && l != "" && len([]rune(l)) <= 200 && !regexp.MustCompile(`(?i)\b(?:if|when|money|invoice|receipt|account|because|and\s+tell)\b`).MatchString(l)
	}}
}

const (
	shLow     = `(?:(?:what|the\s+things?|things?|everything|items?|goods|whatever)(?:\s+(?:that|which|wey))?(?:'s|\s+is|\s+are|\s+dey)?\s+(?:running\s+)?(?:low|finish(?:ed|ing)?|short|out(?:\s+of\s+stock)?)|stock|more\s+stock|again)`
	shHow     = `(?:[\s,]+(?:by\s+|in\s+|with\s+|via\s+)?(cash|(?:bank\s+)?transfer))?`
	shForWhat = `(?:\s+for\s+(?:the\s+|my\s+|our\s+|their\s+|last\s+)?[a-z][\w ,'-]{1,50}?)?`
	shWant    = `(?:order|re-?order|buy|get|bring\s+in|request(?:\s+for)?|place\s+an?\s+order\s+(?:for|of))`
)

var shopShapes = []shopShape{
	// --- prices ---
	shPriceTo(shSet+`\s+(?:the\s+|my\s+)?(?:selling\s+)?price\s+(?:of|for|on)\s+(.+?)\s+(?:from\s+`+shMoney+`\s+)?(?:to|at|=|be|is)\s+`+shMoney, 1, 3, true),
	shPriceTo(shSet+`\s+(.+?)(?:'s)?\s+(?:selling\s+)?price\s+(?:from\s+`+shMoney+`\s+)?(?:to|at|be)\s+`+shMoney, 1, 3, true),
	shPriceTo(`(?:`+shUp+`|`+shDown+`)\s+(?:the\s+)?price\s+(?:of|for)\s+(.+?)\s+(?:from\s+`+shMoney+`\s+)?to\s+`+shMoney, 1, 3, true),
	shPriceTo(`(?:`+shUp+`|`+shDown+`)\s+(.+?)(?:'s)?(?:\s+price)?\s+(?:from\s+`+shMoney+`\s+)?to\s+`+shMoney, 1, 3, false),
	shPriceTo(`(?:the\s+)?(?:new\s+)?price\s+(?:of|for)\s+(.+?)\s+(?:is|na|be|should\s+be|is\s+now|don\s+be|has\s+changed\s+to|don\s+change\s+to)\s+(?:now\s+)?`+shMoney+`(?:\s+now)?`, 1, 2, true),
	shPriceTo(`(?:the\s+)?(?:new\s+)?(.+?)(?:'s)?\s+(?:new\s+)?price\s+(?:is|na|should\s+be|is\s+now|has\s+changed\s+to)\s+(?:now\s+)?`+shMoney+`(?:\s+now)?`, 1, 2, true),
	shPriceTo(`(?:the\s+)?(.+?)\s+(?:should\s+(?:now\s+)?(?:be|cost|sell\s+(?:for|at))|now\s+(?:costs?|sells?\s+(?:for|at)|goes\s+for)|is\s+now|na)\s+`+shMoney+`(?:\s+now)?`, 1, 2, false),
	shPriceTo(`(?:change|set|update|make|adjust|edit)\s+(.+?)\s+(?:from\s+`+shMoney+`\s+)?(?:to|at)\s+`+shMoney, 1, 3, false),
	shPriceTo(`make\s+(.+?)\s+()`+shMoney, 1, 3, false),
	shPriceTo(`sell\s+(.+?)\s+(?:at|for)\s+`+shMoney+`\s+(?:from\s+(?:now|today)(?:\s+on)?|from\s+now\s+on)`, 1, 2, false),

	shPriceBy(`(?:`+shUp+`)\s+(?:the\s+|my\s+)?prices?\s+(?:of|for|on)\s+(.+?)\s+(?:by|with)\s+(`+shPct+`|`+shMoney+`)`, 1, 2, false, true),
	shPriceBy(`(?:`+shUp+`)\s+(.+?)(?:'s)?\s+prices?\s+(?:by|with)\s+(`+shPct+`|`+shMoney+`)`, 1, 2, false, true),
	shPriceBy(`(?:`+shUp+`)\s+(.+?)\s+(?:by|with)\s+(`+shPct+`|`+shMoney+`)`, 1, 2, false, false),
	shPriceBy(`add\s+(`+shPct+`|`+shMoney+`)\s+(?:to|on(?:\s+top(?:\s+of)?)?|on\s+top)\s+(?:the\s+)?price\s+(?:of|for)\s+(.+?)`, 4, 1, false, true),
	shPriceBy(`add\s+(`+shPct+`|`+shMoney+`)\s+to\s+(.+?)(?:'s)?\s+price`, 4, 1, false, true),
	shPriceBy(`(.+?)\s+(?:(?:has|have|don|just)\s+)*(?:go(?:ne)?|went)\s+up\s+(?:by|with)\s+(`+shPct+`|`+shMoney+`)`, 1, 2, false, false),
	shPriceBy(`(?:`+shDown+`)\s+(?:the\s+|my\s+)?prices?\s+(?:of|for|on)\s+(.+?)\s+(?:by|with)\s+(`+shPct+`|`+shMoney+`)`, 1, 2, true, true),
	shPriceBy(`(?:`+shDown+`)\s+(.+?)(?:'s)?\s+prices?\s+(?:by|with)\s+(`+shPct+`|`+shMoney+`)`, 1, 2, true, true),
	shPriceBy(`(?:`+shDown+`)\s+(.+?)\s+(?:by|with)\s+(`+shPct+`|`+shMoney+`)`, 1, 2, true, false),
	shPriceBy(`(?:take|remove|knock|comot|cut)\s+(`+shPct+`|`+shMoney+`)\s+(?:off|from)\s+(?:the\s+price\s+of\s+)?(.+?)(?:'s\s+price)?`, 4, 1, true, false),
	shPriceBy(`(.+?)\s+(?:(?:has|have|don|just)\s+)*(?:come|came|go(?:ne)?|went)\s+down\s+(?:by|with)\s+(`+shPct+`|`+shMoney+`)`, 1, 2, true, false),
	shPriceBy(`(?:do|give|put|run|make|add)\s+(?:an?\s+)?(`+shPct+`|`+shMoney+`)\s+(?:discount|off)\s+(?:on|for|off)\s+(.+?)`, 4, 1, true, false),
	shPriceBy(`(?:discount|mark\s+down)\s+(.+?)\s+by\s+(`+shPct+`|`+shMoney+`)`, 1, 2, true, false),

	// --- services, before products ---
	{re: shRe(`(?:add|create|new|put)\s+(?:an?\s+|another\s+)?(?:new\s+)?service[\s,:]+(.+)`), to: shServiceOf},
	{re: shRe(`(?:add|put)\s+(.+?)\s+(?:as|to)\s+(?:an?\s+|my\s+|our\s+)?(?:new\s+)?services?\b(.*)`), to: shServiceOf},
	{re: shRe(`(?:i|we)\s+(?:now|also)\s+(?:do|offer)\s+(.+)`), to: func(m []string) (shopSaid, bool) {
		n, ok := shServiceOf(m)
		n.Sure = false
		return n, ok && n.Minutes > 0 && n.Kobo > 0
	}},

	// --- off the page, and back ---
	shItem(`(?:.+?\s+(?:is|don|has|have|are)\s+(?:out\s+of\s+stock|finish(?:ed)?|sold\s+out|run\s+out)[\s,.]+(?:so\s+|please\s+|abeg\s+)?)?(?:remove|take|hide|comot|delete|pull)\s+(?:down\s+|out\s+)?(.+?)\s+(?:off|from|out\s+of|on|for|comot\s+for)\s+(?:of\s+)?`+shMy+shPage+`(?:\s+(?:for\s+now|for\s+today))?`, saidHide, true).orBefore(),
	shItem(`(.+?)\s+(?:is|don|has|have|are)\s+(?:out\s+of\s+stock|finish(?:ed)?|sold\s+out|run\s+out)[\s,.]+(?:so\s+|please\s+|abeg\s+)?(?:remove|take|hide|comot)\s+(?:it|am|them)(?:\s+(?:off|down|from|out|for)(?:\s+(?:of\s+)?`+shMy+shPage+`)?)?`, saidHide, true),
	shItem(`(?:hide|unpublish|take\s+down|stop\s+(?:selling|showing))\s+(.+?)(?:\s+(?:for\s+now|for\s+today|till\s+further\s+notice))?`, saidHide, false),
	shItem(`(?:don't|do\s+not|no)\s+(?:show|sell)\s+(.+?)\s+(?:again|for\s+now|any\s?more|on\s+`+shMy+shPage+`)`, saidHide, false),
	shItem(`(?:show|put|bring|display|unhide|return)\s+(?:back\s+)?(.+?)\s+(?:again|back)(?:\s+(?:on|to|in|for)\s+`+shMy+shPage+`)?`, saidShow, false),
	shItem(`(?:show|unhide|display|put\s+back|bring\s+back)\s+(.+?)(?:\s+(?:on|to|in|for)\s+`+shMy+shPage+`)`, saidShow, true),
	shItem(`(?:unhide|put\s+back|bring\s+back)\s+(.+?)`, saidShow, false),
	shItem(`(.+?)\s+(?:is|don|are|has\s+come|dey)\s+(?:back(?:\s+in\s+stock)?|available(?:\s+again)?)[\s,.]+(?:so\s+)?(?:show|put|return)\s+(?:it|am|them)(?:\s+(?:again|back))?(?:\s+(?:on|to)\s+`+shMy+shPage+`)?`, saidShow, true),

	// --- new products ---
	shNew(`(?:add|create|upload|put)\s+(?:an?\s+|another\s+|one\s+)?new\s+(?:product|item)[\s,:]+(.+?)(?:`+shAt+shMoney+`|\s+`+shMoney+`)?(?:\s+(?:to|on|in)\s+`+shMy+shPage+`)?`, saidAdd, true).money2(),
	shNew(`(?:add|create|upload|put)\s+(?:an?\s+|another\s+)?product[\s,:]+(.+?)(?:`+shAt+shMoney+`|\s+`+shMoney+`)?(?:\s+(?:to|on|in)\s+`+shMy+shPage+`)?`, saidAdd, true).money2(),
	shNew(`new\s+(?:product|item)[\s,:]+(.+?)(?:`+shAt+shMoney+`|\s+`+shMoney+`)?`, saidAdd, true).money2(),
	shNew(`(?:add|put|upload|include)\s+(.+?)`+shAt+shMoney+`\s+(?:to|on|in|for)\s+`+shMy+shPage+`()`, saidAdd, true),
	shNew(`(?:add|put|upload|include)\s+(.+?)\s+(?:to|on|in|for)\s+`+shMy+shPage+`(?:`+shAt+shMoney+`|\s+`+shMoney+`)?`, saidAdd, true).money2(),
	shNew(`(?:add|upload)\s+(\p{L}.*?)\s+(?:at|for)\s+`+shMoney+`()`, saidAdd, false),
	// Never "I don sell 3 garri 2,400", which is a sale.
	shNew(`(?:i|we)\s+(?:(?:now|also|have|just|don|started|start)\s+)*(?:now|also|have|just|started|start)\s+(?:to\s+)?(?:sell|selling)\s+(.+?)(?:\s+(?:at|for|na)\s+|\s*,\s*)`+shMoney+`()`, saidSells, false),

	// --- the price list ---
	shSay(`(?:`+shShow+`)?(?:my|our)\s+(?:(?:products?\s+)?price\s?list|products?(?:\s+list)?(?:\s+and\s+(?:their\s+)?prices?)?|(?:selling\s+)?prices|catalogue)`, "my prices", "read", "products.list"),
	shSay(`what\s+(?:products?\s+)?(?:do|dey)\s+(?:i|we)\s+(?:sell|have\s+on\s+`+shMy+shPage+`)|(?:how\s+much|what)\s+(?:do|are)\s+(?:i|we)\s+(?:sell(?:ing)?)\s+(?:my\s+|our\s+)?(?:things|goods|products|everything)(?:\s+for)?|what(?:'s|\s+is)\s+on\s+(?:my|our)\s+`+shPage, "my prices", "read", "products.list"),

	// --- the page ---
	shSay(`(?:`+shShow+`)(?:my|our)\s+(?:(?:online\s+)?(?:shop|store)(?:\s+(?:page|front))?|storefront|web\s?(?:page|site)|page)`, "my page", "read", "page.see"),
	shSay(`(?:`+shShow+`)?(?:the\s+)?(?:(?:my|our)\s+(?:(?:online\s+)?(?:shop|store|page|web\s?site)(?:'s)?\s+)?(?:page\s+)?(?:link|address|url)|link\s+(?:to|of|for)\s+(?:my|our)\s+`+shPage+`)`, "my page", "read", "page.see"),
	shSay(`(?:is|are)\s+(?:my|our|the|we)\s*(?:(?:online\s+)?(?:shop|store|page|site)\s+)?(?:still\s+)?(?:open|closed|live|up|on)(?:\s+(?:now|online))?\?`, "my page", "read", "page.see"),
	shSay(`(?:`+shShow+`)?(?:my|our)\s+(?:other\s+)?pages|(?:what|which)\s+(?:other\s+)?pages\s+(?:do\s+)?(?:i|we)\s+(?:have|get)`, "fronts", "read", "page.fronts"),
	{re: shRe(`(?:turn|switch|put|take)\s+(on|off)\s+(?:the\s+|my\s+|our\s+)?(.+?)\s+(?:page|menu)`), to: func(m []string) (shopSaid, bool) {
		return shopSaid{Do: saidFront, Item: m[2], On: strings.EqualFold(m[1], "on")}, true
	}},
	{re: shRe(`(?:turn|switch|put)\s+(?:the\s+|my\s+|our\s+)?(.+?)\s+(?:page|menu)\s+(on|off)`), to: func(m []string) (shopSaid, bool) {
		return shopSaid{Do: saidFront, Item: m[1], On: strings.EqualFold(m[2], "on")}, true
	}},
	{re: shRe(`(open|close|hide|show|shut)\s+(?:the\s+|my\s+|our\s+)?(.+?)\s+(?:page|menu)(?:\s+(?:again|for\s+now))?`), to: func(m []string) (shopSaid, bool) {
		return shopSaid{Do: saidFront, Item: m[2], On: strings.EqualFold(m[1], "open") || strings.EqualFold(m[1], "show")}, !shRe(`(?:shop|store|online|web|online\s+(?:shop|store))`).MatchString(m[2])
	}},

	// --- suppliers ---
	shSay(`(?:who\s+(?:are|be|is)|`+shShow+`)\s*(?:all\s+)?(?:my|our)\s+suppliers?|who\s+(?:do|dey)\s+(?:i|we)\s+(?:buy|order|get\s+(?:goods|things|stock))\s+from|who\s+supplies\s+(?:me|us)`, "suppliers", "read", "buying.list"),
	{re: shRe(`(?:add|save|put)\s+(?:an?\s+)?(?:new\s+)?supplier[\s,:]+(.+?)(?:[\s,]+(?:(?:his|her|their|the|whose|phone)\s+)*(?:number\s+|phone\s+)?(?:is\s+|na\s+)?` + nmPhone + `)?(?:[\s,]+(?:for|(?:he|she|they)\s+(?:sells?|supply|supplies)|who\s+(?:sells?|supplies)|sells|supplies)\s+(.+))?`), to: shNewSupplier},
	{re: shRe(`(?:add|save|put|make)\s+(.+?)\s+(?:as\s+|to\s+)?(?:an?\s+|my\s+|our\s+)?(?:new\s+)?suppliers?(?:[\s,]+(?:(?:his|her|their|the|on|with|whose|phone)\s+)*(?:number\s+|phone\s+)?(?:is\s+|na\s+)?` + nmPhone + `)?(?:[\s,]+(?:for|(?:he|she|they)\s+(?:sells?|supply|supplies)|who\s+(?:sells?|supplies))\s+(.+))?`), to: shNewSupplier},
	shSay(`(?:how\s+much|what|who|whom|wetin|which\s+suppliers?)\s+(?:(?:do|dey|am|are)\s+)?(?:i|we)\s+(?:(?:still|dey|am|are)\s+)*(?:owe|owing)(?:\s+(?:my\s+|our\s+|the\s+)?(?:suppliers?|people))?(?:\s+(?:money|now|in\s+all))?\??`, "what do i owe", "read", "buying.bills"),
	shSupplier(`(?:how\s+much|what|wetin)\s+(?:(?:do|dey|did)\s+)?(?:i|we)\s+(?:(?:still|dey|am|are)\s+)*(?:owe|owing)\s+(?:to\s+)?(.+?)(?:\s+(?:now|in\s+all|altogether|so\s+far))?\??`, supplierOwed, true),
	shSupplier(`(?:how\s+much|what)\s+(?:am|are|is)\s+(?:i|we)\s+(?:still\s+)?owing\s+(.+?)(?:\s+now)?\??`, supplierOwed, true),
	shSupplier(`(?:`+shShow+`|how\s+much\s+is\s+)(?:my\s+|our\s+|the\s+)?(?:balance|debt|account)\s+(?:with|to)\s+(.+?)\??`, supplierOwed, false),
	shSupplier(`(?:what|wetin)\s+(?:did|have|has)\s+(?:i|we)\s+(?:order(?:ed)?|buy|bought)\s+from\s+(.+?)\??`, supplierOwed, false),
	shSupplier(`(?:where(?:'s|\s+is)|`+shShow+`|any\s+news\s+(?:on|of|about))\s*(?:my|our|the)\s+(?:orders?|goods)\s+from\s+(.+?)\??`, supplierOwed, false),
	shSupplier(`(?:has|have|did|don)\s+(.+?)\s+(?:confirm(?:ed)?|see|seen|accept(?:ed)?|sent?|deliver(?:ed)?)\s+(?:my|our|the)\s+(?:orders?|goods)(?:\s+yet)?\??`, supplierOwed, false),
	shSay(`(?:(?:what|which)\s+bills\s+(?:(?:do|dey)\s+)?(?:i|we)\s+(?:have|get|need|must)(?:\s+to\s+pay)?|(?:what|which)\s+(?:bills?|invoices?)\s+(?:is|are|dey)\s+(?:due|coming\s+up)|(?:`+shShow+`)(?:my|our)\s+(?:unpaid\s+)?bills|any\s+bills?(?:\s+(?:to\s+pay|due))?|bills\s+(?:to\s+pay|due))\s+(?:(?:due|for)\s+)?this\s+week\??`, "what do i owe this week", "read", "buying.bills"),
	shSay(`(?:what|which)\s+bills\s+(?:(?:do|dey)\s+)?(?:i|we)\s+(?:have|get|need|must)(?:\s+to\s+pay)?\??|(?:what|which)\s+bills\s+(?:is|are|dey)\s+(?:due|unpaid|open|left)\??|(?:`+shShow+`)(?:my|our)\s+(?:unpaid\s+|open\s+)?bills|any\s+bills?\s+(?:to\s+pay|due)\??`, "what do i owe", "read", "buying.bills"),
	shSupplier(`(?:`+shShow+`)?(.+?'s)\s+(?:prices?|price\s+list)\??`, supplierPrices, false),
	shSupplier(`(?:how\s+much|what|wetin)\s+(?:does|do|dey|is)\s+(.+?)\s+(?:sell(?:ing)?|charg(?:e|ing))(?:\s+(?:things|for|now|goods))*\??`, supplierPrices, false),

	shSupplier(`(?:pay|settle)\s+(?:the\s+|my\s+|our\s+)?(.+?)(?:'s|s')?\s+(?:bill|invoice)`, supplierBill, false),
	shSupplier(`(?:pay|settle)\s+(?:the\s+|my\s+|our\s+)?(?:bill|invoice)\s+(?:from|of)\s+(.+?)`, supplierBill, false),

	shPaid(shWe+`\s+`+shDid+`(?:paid|settled|gave|sent)\s+(.+?)\s+`+shMoney+shHow+shForWhat+shHow, 1, 2, 3),
	shPaid(shWe+`\s+`+shDid+`(?:paid|gave|sent)\s+`+shMoney+`\s+to\s+(.+?)`+shHow, 2, 1, 3),
	shPaid(`(?:paid|settled)\s+(.+?)\s+`+shMoney+shHow+shForWhat+shHow, 1, 2, 3),

	shSupplier(`(?:order|re-?order|re-?stock|buy)\s+`+shLow+`\s+from\s+(.+?)`, supplierOrder, false),
	shSupplier(`(?:re-?order|re-?stock)\s+from\s+(.+?)`, supplierOrder, false),
	shOrder(shWant+`\s+(.+?)\s+from\s+(.+?)[\s,]+(\d[\d,]*\s*[a-z]*)`, 1, 2),
	shOrder(shWant+`\s+(.+?)\s+from\s+(.+?)`, 1, 2),
	shOrder(`(.+?)\s+from\s+(.+?)[\s,]+(?:please\s+)?order\s+(?:it|am|them)`, 1, 2),
	shOrderTo(`(?:tell|ask|message)\s+(.+?)\s+(?:to\s+(?:send|bring|supply|deliver|give)(?:\s+(?:me|us))?|for|say\s+make\s+(?:dem|he|she|e)\s+(?:send|bring))\s+(.+?)`),
	{told: true, re: shRe(`(.+?)\s+` + shDid + `(?:delivered|brought|supplied|dropped(?:\s+off)?|sent(?:\s+(?:me|us))?|supply|deliver|bring)\s+(?:me\s+|us\s+)?(\d[\d,]*\s+.+?)`), to: func(m []string) (shopSaid, bool) {
		who, ok := saidWho(m[1])
		return shopSaid{Do: supplierCame, Who: who, Lines: m[2]}, ok
	}},
	{re: shRe(`(?:deliver|send|bring)\s+(?:the\s+|my\s+|our\s+)?(.+?)(?:'s)?\s+(?:order|goods)\s+to\s+(?:the\s+|my\s+|our\s+)?@?(.+?)`), to: shDeliver},
	{re: shRe(`(?:deliver|send|bring)\s+(?:the\s+|my\s+|our\s+)?(?:order|goods)\s+from\s+(.+?)\s+to\s+(?:the\s+|my\s+|our\s+)?@?(.+?)`), to: shDeliver},
	{re: shRe(`(?:tell\s+)?(.+?)\s+(?:should|to)\s+deliver\s+(?:the\s+order\s+|it\s+|the\s+goods\s+)?to\s+(?:the\s+|my\s+|our\s+)?@?(.+?)`), to: shDeliver},

	// --- linked businesses ---
	shSay(`(?:which|what|who(?:\s+are)?)\s+(?:business(?:es)?\s+)?(?:(?:are|am|is)\s+)?(?:my\s+linked\s+business(?:es)?|(?:i|we)\s+linked(?:\s+(?:to|with))?)|which\s+business(?:es)?\s+(?:am|are)\s+(?:i|we)\s+linked\s+(?:to|with)|who\s+(?:am|are)\s+(?:i|we)\s+linked\s+(?:to|with)|(?:`+shShow+`)(?:my|our)\s+(?:linked\s+businesses|links)`, "links", "read", "links.list"),
	{re: shRe(`(?:send|write|drop)\s+(?:an?\s+)?(?:message|msg|text)\s+(?:to|for)\s+(.+)`), to: shTell},
	{re: shRe(`(?:send|write|drop)\s+(.+?)\s+an?\s+(?:message|msg|text)(?:\s+(?:saying|that|to\s+say))?[\s,:]+(.+)`), to: func(m []string) (shopSaid, bool) {
		return shTell([]string{"", m[1] + " " + m[2]})
	}},
	{re: shRe(`(?:tell|message|msg|text|inform|ask)\s+(.+)`), to: shTell},
}

// money2 takes a new product's price from either of two groups, one with a
// word before it and one with none.
func (x shopShape) money2() shopShape {
	to := x.to
	x.to = func(m []string) (shopSaid, bool) {
		if len(m) > 3 && m[2] == "" {
			m = []string{m[0], m[1], m[3]}
		}
		return to(m)
	}
	return x
}

// orBefore: "rice is out of stock, remove it from my shop": what "it" is
// was said before, which the next shape reads.
func (x shopShape) orBefore() shopShape {
	to := x.to
	x.to = func(m []string) (shopSaid, bool) {
		if nmTheirs.MatchString(m[1]) || shRe(`it|am|them`).MatchString(strings.TrimSpace(m[1])) {
			return shopSaid{}, false
		}
		return to(m)
	}
	return x
}

func shNewSupplier(m []string) (shopSaid, bool) {
	who, ok := saidWho(m[1])
	return shopSaid{Do: supplierAdd, Who: who, Phone: strings.TrimSpace(m[2]), For: strings.Trim(strings.TrimSpace(m[3]), " ."), Sure: true}, ok
}

func shOrderTo(re string) shopShape {
	x := shOrder(re, 2, 1)
	to := x.to
	x.to = func(m []string) (shopSaid, bool) {
		n, ok := to(m)
		return n, ok && regexp.MustCompile(`^\d`).MatchString(n.Lines) // else it is something to tell them
	}
	return x
}

func shDeliver(m []string) (shopSaid, bool) {
	who, ok := saidWho(m[1])
	return shopSaid{Do: supplierDeliver, Who: shOwn.ReplaceAllString(who, ""), Text: strings.ToLower(strings.TrimSpace(m[2]))}, ok
}

// shTell keeps all that follows: whose name begins it is known by the
// links (links.Mentioned).
func shTell(m []string) (shopSaid, bool) {
	t := strings.TrimSpace(m[1])
	return shopSaid{Do: linkedTell, Text: t}, len(strings.Fields(t)) > 1
}

var (
	shHalf    = regexp.MustCompile(`(?i)\b(?:half\s+an?|an?\s+half)\s+hour\b|\bhalf\s+hour\b`)
	shHourAnd = regexp.MustCompile(`(?i)\b(?:(\d+)|an?|one)\s+(?:and\s+a\s+half\s+hours?|hours?\s+and\s+a\s+half|hours?\s+(?:and\s+)?30\s*(?:minutes?|mins?))\b`)
	shHour    = regexp.MustCompile(`(?i)\b(?:(\d+(?:\.\d+)?)|an|one)\s*-?\s*(?:hours?|hrs?|h)\b`)
	shMins    = regexp.MustCompile(`(?i)\b(\d+)\s*-?\s*(?:minutes?|mins?|m)\b`)
	shSum     = regexp.MustCompile(`(?i)(?:₦\s?)?\b\d[\d,]*(?:\.\d+)?\s?k?\b(?:\s+naira\b)?`)
	shFiller  = regexp.MustCompile(`(?i)(?:[\s,.:-]|\b(?:for|at|takes?|taking|it|and|the|price|is|costs?|each|lasts?|of|per|session|naira|with|na|to|be|it's|its)\b)+$`)
)

// shServiceOf is a service to add: its name, how long and how much, in
// whatever order.
func shServiceOf(m []string) (shopSaid, bool) {
	t := " " + strings.Join(m[1:], " ")
	n := shopSaid{Do: saidService, Sure: true}
	blank := func(at []int) { t = t[:at[0]] + strings.Repeat("\x00", at[1]-at[0]) + t[at[1]:] }
	num := func(s string) int {
		if s == "" {
			return 1
		}
		x, _ := strconv.Atoi(s)
		return x
	}
	if x := shHourAnd.FindStringSubmatchIndex(t); x != nil {
		h := ""
		if x[2] >= 0 {
			h = t[x[2]:x[3]]
		}
		n.Minutes = num(h)*60 + 30
		blank(x)
	} else if x := shHalf.FindStringIndex(t); x != nil {
		n.Minutes = 30
		blank(x)
	} else {
		if x := shHour.FindStringSubmatchIndex(t); x != nil {
			h := 1.0
			if x[2] >= 0 {
				h, _ = strconv.ParseFloat(t[x[2]:x[3]], 64)
			}
			n.Minutes = int(h * 60)
			blank(x)
		}
		if x := shMins.FindStringSubmatchIndex(t); x != nil {
			n.Minutes += num(t[x[2]:x[3]])
			blank(x)
		}
	}
	sums := shSum.FindAllStringIndex(t, -1)
	if n.Minutes == 0 && len(sums) == 2 {
		// "haircut 3,000 30": the small one is its minutes.
		for i, x := range sums {
			if v, ok := storefront.ParseMinutes(strings.TrimSpace(t[x[0]:x[1]])); ok && v <= 240 {
				n.Minutes = v
				blank(x)
				sums = slices.Delete(sums, i, i+1)
				break
			}
		}
	}
	if len(sums) > 1 {
		return shopSaid{}, false
	}
	if len(sums) == 1 {
		k, ok := saidKobo(regexp.MustCompile(`(?i)\s*naira$`).ReplaceAllString(t[sums[0][0]:sums[0][1]], ""))
		if !ok {
			return shopSaid{}, false
		}
		n.Kobo = k
		blank(sums[0])
	}
	// The name is what comes first; after it only words that say nothing.
	name, rest, _ := strings.Cut(t, "\x00")
	name = shFiller.ReplaceAllString(name, "")
	if strings.Trim(shFiller.ReplaceAllString(strings.ReplaceAll(rest, "\x00", " "), ""), " ,.") != "" {
		return shopSaid{}, false
	}
	var ok bool
	n.Item, ok = saidItem(name)
	return n, ok
}

// --- opening hours ---

// shopHoursSaid are the hours said, for the days said: those not said stay
// as they are.
type shopHoursSaid struct {
	// Days are the days set: open for their spans, or closed with none.
	Days [7]*[]storefront.Span
	// Every: no day was said, so each day the shop opens.
	Every []storefront.Span
	// Open and Close are one end of the day alone, "we now close at 9".
	Open, Close string
	// EndOn are the days Open or Close is of, "we close at 9 on Fridays";
	// none for every day.
	EndOn []int
	// OpenOn are days opened with no hours said, "we open on Sundays": the
	// other days' hours.
	OpenOn []int
}

const (
	shClock = `\d{1,2}(?:[:.]\d{2})?\s*(?:o'?\s*clock)?\s*(?:a\.?m\b\.?|p\.?m\b\.?|(?:in|for)\s+the\s+(?:morning|afternoon|evening)|(?:for|at)\s+night|noon)?`
	shDayN  = `(?:mon|tues?|wed(?:nes)?|thur?s?|fri|sat(?:ur)?|sun)(?:days?)?`
	shDaysN = `(?:` + shDayN + `\s*(?:-|–|to|through|till|until)\s*` + shDayN + `|` + shDayN + `|weekdays?|week\s+days|weekends?|every\s?day|daily|all\s+days|all\s+week|every\s+day\s+of\s+the\s+week|(?:7|seven)\s+days\s+a\s+week)`
)

var (
	shSpanRe   = regexp.MustCompile(`(?i)(?:\bfrom\s+|\bbetween\s+)?\b(` + shClock + `)\s*(?:-|–|\bto\b|\btill\b|\buntil\b|\band\b)\s*(` + shClock + `|midnight)|\b24\s?(?:hours|hrs|/7)\b|\b(?:all\s+day|round\s+the\s+clock)\b`)
	shDaysRe   = regexp.MustCompile(`(?i)\b(?:every\s+)?(` + shDaysN + `)\b`)
	shShutRe   = regexp.MustCompile(`(?i)\b(?:(?:we're|we\s+are|are|is|be|we|but|i|and)\s+)*(?:always\s+)?(?:closed|don't\s+open|do\s+not\s+open|no\s+dey\s+open|not\s+open|don't\s+work)\s+(?:on\s+|every\s+)*((?:` + shDaysN + `)(?:(?:\s*,\s*|\s+and\s+|\s+or\s+)(?:on\s+)?(?:` + shDaysN + `))*)`)
	shHabit    = regexp.MustCompile(`(?i)\b(?:every|mondays|tuesdays|wednesdays|thursdays|fridays|saturdays|sundays|weekends?|weekdays)\b|\b(?:don't|do\s+not|no\s+dey)\s+(?:open|work)\b`)
	shOpenW    = regexp.MustCompile(`(?i)\b(?:open(?:s|ing)?|hours|closed|close|24\s?(?:hours|hrs|/7))\b`)
	shHoursOK  = regexp.MustCompile(`(?i)\b(?:we're|we|are|is|be|open(?:s|ing)?|hours?|times?|from|on|and|our|my|the|shop|store|business|now|change|set|make|update|to|it|dey|also|but|only|at|will|then|between|new|of|for|should|i)\b|[\s,.;&:]`)
	shEndRe    = shRe(`(?:(?:we|i|the\s+shop|our\s+shop|my\s+shop|shop)\s+)?(?:(?:now|dey|will\s+now|always)\s+)?(open|close)s?\s+(?:by|at)\s+(` + shClock + `|midnight)(?:\s+(?:now|every\s?day|daily|from\s+now(?:\s+on)?))?(?:\s+(?:on\s+|every\s+)*(` + shDaysN + `))?`)
	shTimeTo   = shRe(`(?:change|set|move|make|shift)\s+(?:my|our|the)\s+(?:shop(?:'s)?\s+)?(closing|opening)\s+time\s+(?:to|be)\s+(.+)`)
	shOpenOnRe = shRe(`(?:(?:we|i|the\s+shop|our\s+shop|my\s+shop|shop)\s+)(?:(?:now|dey|will\s+now|also|even|always)\s+)*opens?\s+(?:also\s+)?(?:on\s+|every\s+)+(` + shDaysN + `)(?:\s+(?:too|also|as\s+well|now))?`)
	shOnce     = regexp.MustCompile(`(?i)\b(?:today|tonight|tomorrow|yesterday|this\s+(?:morning|afternoon|evening|week|weekend|mon\w*|tue\w*|wed\w*|thu\w*|fri\w*|sat\w*|sun\w*)|next\s+\w+)\b`)
)

// shopClock is a time as the hours are kept, 24-hour: with neither am nor
// pm, a shop's: it opens in the morning and closes in the evening.
func shopClock(s string, closing bool) (string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "midnight" {
		return "23:59", closing
	}
	m := regexp.MustCompile(`^(\d{1,2})(?:[:.](\d{2}))?\s*(?:o'?\s*clock)?\s*(.*)$`).FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	h, mm, part := atoiOr(m[1]), atoiOr(m[2]), strings.ReplaceAll(m[3], ".", "")
	switch {
	case part == "am" || strings.Contains(part, "morning"):
		if h == 12 {
			h = 0
		}
	case part != "":
		if h < 12 {
			h += 12
		}
	case len(m[1]) == 2 && m[1][0] == '0':
		// "08:00" is as written.
	case closing && h >= 1 && h <= 11, !closing && h >= 1 && h <= 4:
		h += 12
	}
	if h > 23 || mm > 59 {
		return "", false
	}
	return twoDigits(h) + ":" + twoDigits(mm), true
}

func twoDigits(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// shopDays are the days a phrase names, Monday 0.
func shopDays(s string) []int {
	s = strings.ToLower(strings.Join(strings.Fields(s), " "))
	switch {
	case strings.HasPrefix(s, "weekday") || s == "week days":
		return []int{0, 1, 2, 3, 4}
	case strings.HasPrefix(s, "weekend"):
		return []int{5, 6}
	}
	day := func(w string) int {
		return slices.IndexFunc([]string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}, func(d string) bool { return strings.HasPrefix(strings.TrimSpace(w), d) })
	}
	if p := regexp.MustCompile(`\s*(?:-|–|\bto\b|\bthrough\b|\btill\b|\buntil\b)\s*`).Split(s, 2); len(p) == 2 && day(p[0]) >= 0 && day(p[1]) >= 0 {
		var out []int
		for d := day(p[0]); ; d = (d + 1) % 7 {
			out = append(out, d)
			if d == day(p[1]) {
				return out
			}
		}
	}
	if d := day(s); d >= 0 {
		return []int{d}
	}
	return []int{0, 1, 2, 3, 4, 5, 6}
}

// readShopHours reads when the shop opens: "8 to 6 on weekdays and 10 to 4
// on Saturdays", "we don't open on Sundays". Never of one day alone
// ("today", "this Friday").
func readShopHours(t string) (shopSaid, bool) {
	if m := shTimeTo.FindStringSubmatch(t); m != nil {
		t = "we " + map[string]string{"closing": "close", "opening": "open"}[strings.ToLower(m[1])] + " at " + m[2]
	}
	if shOnce.MatchString(t) || !shOpenW.MatchString(t) || strings.HasSuffix(t, "?") {
		return shopSaid{}, false
	}
	n := shopSaid{Do: saidHours, Sure: true}
	if m := shEndRe.FindStringSubmatch(t); m != nil {
		closing := strings.EqualFold(m[1], "close")
		at, ok := shopClock(m[2], closing)
		if closing {
			n.Hours.Close = at
		} else {
			n.Hours.Open = at
		}
		if m[3] != "" {
			n.Hours.EndOn = shopDays(m[3])
			return n, ok && shHabit.MatchString(t) // "at 9 on Friday" is one Friday's
		}
		return n, ok
	}
	if m := shOpenOnRe.FindStringSubmatch(t); m != nil && shHabit.MatchString(t) {
		n.Hours.OpenOn = shopDays(m[1])
		return n, true
	}
	rest := t
	set := func(days []int, spans []storefront.Span) {
		for _, d := range days {
			s := slices.Clone(spans)
			if had := n.Hours.Days[d]; had != nil && len(*had) > 0 && len(spans) > 0 {
				s = append(slices.Clone(*had), spans...)
			}
			n.Hours.Days[d] = &s
		}
	}
	shut := false
	for _, m := range shShutRe.FindAllStringSubmatch(rest, -1) {
		for _, d := range shDaysRe.FindAllString(m[1], -1) {
			set(shopDays(regexp.MustCompile(`(?i)^every\s+`).ReplaceAllString(d, "")), nil)
		}
		shut = true
		rest = strings.Replace(rest, m[0], " ", 1)
	}
	// Each opening with the days beside it: those before, or after when it
	// is said first.
	type part struct {
		at   int
		span *storefront.Span
		days []int
	}
	var parts []part
	for _, x := range shSpanRe.FindAllStringSubmatchIndex(rest, -1) {
		sp := storefront.Span{Open: "00:00", Close: "23:59"}
		if x[2] >= 0 {
			var ok1, ok2 bool
			from, to := rest[x[2]:x[3]], rest[x[4]:x[5]]
			sp.Open, ok1 = shopClock(from, false)
			sp.Close, ok2 = shopClock(to, true)
			if !ok1 || !ok2 || sp.Open == sp.Close {
				return shopSaid{}, false
			}
		}
		parts = append(parts, part{at: x[0], span: &sp})
	}
	left := shSpanRe.ReplaceAllStringFunc(rest, func(s string) string { return strings.Repeat(" ", len(s)) })
	for _, x := range shDaysRe.FindAllStringSubmatchIndex(left, -1) {
		parts = append(parts, part{at: x[0], days: shopDays(left[x[2]:x[3]])})
	}
	left = shDaysRe.ReplaceAllString(left, " ")
	if strings.TrimSpace(shHoursOK.ReplaceAllString(left, "")) != "" {
		return shopSaid{}, false // something in it is not read
	}
	slices.SortFunc(parts, func(a, b part) int { return a.at - b.at })
	var days []int
	var spans []storefront.Span
	flush := func() bool {
		if len(spans) == 0 {
			return len(days) == 0
		}
		if len(days) == 0 {
			if len(n.Hours.Every) > 0 {
				return false
			}
			n.Hours.Every = spans
		} else {
			set(days, spans)
		}
		days, spans = nil, nil
		return true
	}
	first := len(parts) > 0 && parts[0].span != nil // times, then their days
	for i, p := range parts {
		starts := i > 0 && (first && p.span != nil && parts[i-1].days != nil || !first && p.days != nil && parts[i-1].span != nil)
		if starts && !flush() {
			return shopSaid{}, false
		}
		if p.span != nil {
			spans = append(spans, *p.span)
		} else {
			days = append(days, p.days...)
		}
	}
	if !flush() || len(parts) == 0 && !shut {
		return shopSaid{}, false
	}
	// "We are closed on Friday" alone is this Friday: a day off, not every
	// week's.
	if len(parts) == 0 && !shHabit.MatchString(t) {
		return shopSaid{}, false
	}
	return n, true
}

// week is the hours for the whole week as "hours …" takes them, from those
// there were. False when nothing would be open, or what was said needs
// hours there are none of.
func (h shopHoursSaid) week(was storefront.Hours) (string, bool) {
	out := was.Days
	opens := false
	for _, d := range was.Days {
		opens = opens || len(d) > 0
	}
	if h.Open != "" || h.Close != "" {
		if !opens {
			return "", false
		}
		for d := range out {
			if len(out[d]) == 0 || h.EndOn != nil && !slices.Contains(h.EndOn, d) {
				continue
			}
			s := slices.Clone(out[d])
			if h.Open != "" {
				s[0].Open = h.Open
			}
			if h.Close != "" {
				s[len(s)-1].Close = h.Close
			}
			out[d] = s
		}
	}
	for _, d := range h.OpenOn {
		if len(out[d]) > 0 {
			continue
		}
		i := slices.IndexFunc(out[:], func(x []storefront.Span) bool { return len(x) > 0 })
		if i < 0 {
			return "", false
		}
		out[d] = slices.Clone(out[i])
	}
	for d := range out {
		if h.Every != nil && (!opens || len(was.Days[d]) > 0) {
			out[d] = h.Every
		}
		if h.Days[d] != nil {
			out[d] = *h.Days[d]
		}
	}
	var p []string
	for d, spans := range out {
		if len(spans) == 0 {
			continue
		}
		p = append(p, []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}[d])
		for _, s := range spans {
			p = append(p, s.Open+"-"+s.Close)
		}
	}
	return "hours " + strings.Join(p, " "), len(p) > 0
}

// --- closed for a while ---

const (
	shShop = `(?:(?:my|our|the|di)\s+)?(?:online\s+)?(?:shop|store|page|business)`
	shTill = `(?:till|until|til)\s+(.+?)`
)

var (
	shCloseUntil = shRe(`(?:(?:close|shut)(?:\s+down)?(?:\s+` + shShop + `)?|(?:` + shWe + `|` + shShop + `)\s+(?:(?:are|am|is|don|have|has|will\s+be|go\s+dey|dey)\s+)*(?:closed?|closing|shut|on\s+(?:break|holidays?|leave))|(?:closed|on\s+break|on\s+holidays?))(?:\s+from\s+(?:today|now))?\s+` + shTill)
	shCloseFor   = shRe(`(?:(?:close|shut)(?:\s+down)?(?:\s+` + shShop + `)?|(?:` + shWe + `|` + shShop + `)\s+(?:(?:are|am|is|don|have|has|will\s+be|go\s+dey|dey)\s+)*(?:closed?|closing|shut|on\s+(?:break|holidays?|leave)))\s+for\s+(?:(?:the\s+)?(?:next\s+)?)?(\d+|a|one|the)\s+(days?|weeks?|week|weekend)`)
	shCloseDay   = shRe(`(?:(?:close|shut)(?:\s+down)?\s+` + shShop + `(?:\s+(?:for\s+)?(?:today|the\s+day))|(?:` + shWe + `|` + shShop + `)\s+(?:(?:are|am|is|don|have|has|dey|just)\s+)*(?:closed?|closing|shut|not\s+open(?:ing)?)\s+(?:for\s+)?(?:today|the\s+day))`)
	shClosedOn   = regexp.MustCompile(`(?i)\b(?:are|is|dey)\s+(?:closed?|shut|not\s+open)\s+(?:on\s+)?(?:mon|tues|wednes|thurs|fri|satur|sun)day\b`)
	shCloseLater = shRe(`(?:(?:close|shut)(?:\s+down)?\s+` + shShop + `|(?:` + shWe + `|` + shShop + `)\s+(?:(?:are|am|is|will|go|going|to|be|dey)\s+)*(?:closed?|closing|shut|not\s+(?:be\s+)?open(?:ing)?))\s+(?:for\s+|on\s+|from\s+)*(tomorrow|next\s+(?:week|month)|(?:this\s+|next\s+)?(?:mon|tues|wednes|thurs|fri|satur|sun)day)`)
	shCloseWhy   = shRe(`(?:close|shut)(?:\s+down)?\s+` + shShop + `\s+for\s+((?:the\s+)?(?:christmas|new\s+year|easter|sallah|eid(?:[- ]\w+)*|holidays?|renovations?|repairs?|stock\s?taking|a\s+(?:wedding|burial|funeral)|prayers?|public\s+holiday))`)
	shCloseNow   = shRe(`(?:close|shut)(?:\s+down)?\s+` + shShop + `(?:\s+(?:now|for\s+now))?|(?:stop|pause|turn\s+off|switch\s+off|off)\s+(?:taking\s+)?(?:new\s+)?(?:(?:my|our|the)\s+)?orders(?:\s+(?:now|for\s+now))?|(?:` + shWe + `|` + shShop + `)\s+(?:(?:are|is|have|has|don|just)\s+)+closed?(?:\s+now)?`)
	shOpenNow    = shRe(`(?:re-?)?open(?:\s+up)?\s+` + shShop + `(?:\s+(?:now|again|back|today))?|(?:` + shWe + `|` + shShop + `)\s+(?:(?:are|am|is|have|has|don|just|dey)\s+)+(?:re-?)?open(?:ed)?(?:\s+(?:now|again|today|for\s+business))?|(?:` + shWe + `)\s+(?:are\s+)?back(?:\s+(?:in\s+business|now|open))?|resume\s+(?:taking\s+)?orders|start\s+taking\s+orders\s+again`)
)

func readShopShut(t string) (shopSaid, bool) {
	n := shopSaid{Do: saidClose, Sure: true}
	if m := shCloseUntil.FindStringSubmatch(t); m != nil {
		n.Until = strings.ToLower(strings.TrimSpace(m[1]))
		return n, len(strings.Fields(n.Until)) <= 6
	}
	if m := shCloseFor.FindStringSubmatch(t); m != nil {
		d := atoiOr(m[1])
		if d == 0 {
			d = 1
		}
		switch unit := strings.ToLower(m[2]); {
		case unit == "weekend":
			n.Until = "monday"
			return n, true
		case strings.HasPrefix(unit, "week"):
			d *= 7
		}
		n.Days = d
		return n, d <= 300
	}
	// "we are closed on Friday" may be of every Friday: not one to come.
	if m := shCloseLater.FindStringSubmatch(t); m != nil && !shClosedOn.MatchString(t) {
		n.Later = strings.ToLower(strings.TrimSpace(m[1]))
		return n, true
	}
	if shCloseDay.MatchString(t) {
		n.Why = "today"
		return n, true
	}
	if m := shCloseWhy.FindStringSubmatch(t); m != nil {
		n.Why = "Closed for " + m[1]
		return n, true
	}
	if shCloseNow.MatchString(t) {
		return n, true
	}
	if shOpenNow.MatchString(t) {
		n.On = true
		return n, true
	}
	return shopSaid{}, false
}

// shopUntil is when a shop closed till then opens again: the start of a
// day, or a time.
func shopUntil(s string, now time.Time) (at time.Time, timed, ok bool) {
	now = now.In(storefront.Lagos)
	s = strings.TrimPrefix(strings.Trim(strings.ToLower(strings.TrimSpace(s)), " .,!?"), "on ")
	if s == "next week" {
		s = "monday"
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, storefront.Lagos)
	if d, isDay := namedDay(s, now); isDay {
		at, ok = parseDay(strings.Fields(d), today)
		if ok && !at.After(today) {
			if _, wd := weekday(s); !wd {
				return time.Time{}, false, false
			}
			at = at.AddDate(0, 0, 7) // "till Monday", said on one
		}
		return at.Add(storefront.ReopenHour * time.Hour), false, ok
	}
	if at, ok = namedWhen(s, now, now); !ok {
		return time.Time{}, false, false
	}
	if !at.After(now) {
		at = at.AddDate(0, 0, 1)
	}
	return at, true, true
}

// readShop reads a sentence of a product, the shop page, a supplier or a
// linked business; false when it is none.
func readShop(text string) (shopSaid, bool) {
	if strings.Contains(strings.TrimSpace(text), "\n") {
		return shopSaid{}, false
	}
	t := everydayTidy(text)
	if shAskMe.MatchString(text) {
		t = strings.TrimSuffix(t, "?") // "can you hide rice?" asks for it
	}
	wished := false
	if rest := shWish.ReplaceAllString(t, ""); rest != t && strings.TrimSpace(rest) != "" {
		t, wished = rest, true
	}
	if n, ok := readShopShut(t); ok {
		return n, true
	}
	if n, ok := readShopHours(t); ok {
		return n, true
	}
	asks := strings.HasSuffix(t, "?")
	for _, sh := range shopShapes {
		m := sh.re.FindStringSubmatch(t)
		if m == nil && asks {
			m = sh.re.FindStringSubmatch(strings.TrimSuffix(t, "?"))
		}
		if m == nil || sh.told && wished {
			continue
		}
		n, ok := sh.to(m)
		if !ok {
			continue
		}
		// Asked, nothing is done.
		if asks && n.Kind != "read" && n.Do != supplierOwed && n.Do != supplierPrices && n.Do != linkedTell {
			return shopSaid{}, false
		}
		return n, true
	}
	return shopSaid{}, false
}
