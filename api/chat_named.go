package api

// Orders, riders and bookings spoken of by name (docs/spec/voice.md §44,
// VT5): "Bola's order is ready", "take the order back from Musa", "move
// Bisi's booking to 3pm". Typed and said are read by the same rules.
//
// This file reads the words alone: what is to be done, and of which
// order: whose, of what, the last, the new one, today's. Which one that
// is in the business's books is found after (chat_named_find.go), and the
// words become the chat's own command with its number ("order TK-A1B2C3
// ready"). Whole sentences only: nothing in them is left unread, so "if
// Bola's order is ready…" is not one.

import (
	"regexp"
	"strings"
	"time"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// What is said to be done (namedSaid.Do).
const (
	namedShow      = "show"
	namedReady     = "ready"
	namedDelivered = "delivered"
	// namedGot is "Musa has collected the order": picked up when Musa is
	// a rider, handed over when a customer.
	namedGot     = "got"
	namedPaid    = "paid"
	namedRefund  = "refund"
	namedAccept  = "accept"
	namedDecline = "decline"
	namedCancel  = "cancel"
	namedGive    = "give"
	namedBack    = "back"
	namedMove    = "move"
	namedNoShow  = "noshow"
	namedRider   = "rider"
	namedAdd     = "add"
	namedBook    = "book"
	namedSay     = "say"
)

// namedOf is which order or booking is meant.
type namedOf struct {
	// Booking: a booking or an appointment was said, not an order.
	Booking bool
	// Terms are whose it is, or of what ("Bola", "jollof rice"): each must
	// fit it.
	Terms []string
	Ref   string
	// Newest and Oldest are "the last order", "the first order"; Today is
	// "today's order".
	Newest, Oldest, Today bool
	// Day is the day a booking was said to be on, as said ("today").
	Day string
}

// bare reports whether nothing said which: "the order".
func (o namedOf) bare() bool {
	return len(o.Terms) == 0 && o.Ref == "" && !o.Newest && !o.Oldest && !o.Today
}

// namedSaid is a sentence read.
type namedSaid struct {
	Do string
	Of namedOf
	// Who is someone who may be a rider or a customer; Rider surely one.
	Who, Rider string
	// How is cash or transfer; When a time or a day to move to.
	How, When string
	// Phone and Areas are a new rider's.
	Phone, Areas string
	// Say is the chat's own command, whole: nothing to be found.
	Say, Kind, Action string
	// Sure: named as an order, a booking or a rider. Else it is one only
	// when it is found ("refund Bola").
	Sure bool
	// NeedsBookings and NeedsRiders: only where the business takes them.
	NeedsBookings, NeedsRiders bool
}

const (
	nmOrder   = `(?:order|package|parcel)`
	nmBooking = `(?:booking|appointment|reservation)`
	nmThing   = `(?:` + nmOrder + `|` + nmBooking + `|delivery)`
	// nmTheir is whose, after the person was named: "her order".
	nmTheir = `(?:his|her|their|the|im|e|dem|that|this)`
	nmHave  = `(?:has|have|had|don|just|already|now|finally)`
	nmBeen  = `(?:(?:` + nmHave + `|is|was|been|be)\s+)+`
	nmDone  = `(?:(?:` + nmHave + `)\s+)*`
	// nmTail says nothing more of what is done.
	nmTail = `(?:\s+(?:now|already|just\s+now|today|this\s+(?:morning|afternoon|evening)|o))*`
	nmHow  = `(?:\s+(?:in\s+|by\s+|with\s+|via\s+)?(cash|(?:bank\s+)?transfer))?`
	nmSpan = `(today|yesterday|this\s+week|last\s+week|this\s+month|last\s+month)`
	nmDay  = `((?:next\s+|this\s+)?(?:mon|tues?|wed(?:nes)?|thur?s?|fri|sat(?:ur)?|sun)(?:day)?|today|tomorrow|the\s+\d{1,2}(?:st|nd|rd|th)|\d{1,2}(?:st|nd|rd|th)?(?:\s+of)?\s+[a-z]{3,9}|[a-z]{3,9}\s+\d{1,2}(?:st|nd|rd|th)?)`
	nmWe   = `(?:i|we)`
	nmMy   = `(?:my|our|the)`
	// nmPhone is a phone number as heard.
	nmPhone = `(\+?\d[\d ()-]{6,}\d)`
)

func nmRe(s string) *regexp.Regexp { return regexp.MustCompile(`(?i)^(?:` + s + `)$`) }

var (
	nmPhrase = nmRe(`(?:(?:the|that|this|dat|dis|di)\s+)?(?:(.+?)\s+)?(` + nmThing + `)(?:\s+(?:number\s+)?([a-z]{2}-[a-z0-9]{6}))?(?:\s+(for|of|from|by|with)\s+(.+))?`)
	nmRefRe  = nmRe(`[a-z]{2}-[a-z0-9]{6}`)
	nmOwn    = regexp.MustCompile(`(?i)(?:'s|s')$`)
	// nmNoName are words no name or thing ordered has: a sentence taken
	// for a name is none.
	nmNoName = regexp.MustCompile(`(?i)\b(?:a|an|every|all|each|any|some|no|not|never|if|when|once|until|before|after|is|are|was|were|be|been|will|would|should|can|could|may|might|must|to|and|or|but|so|because|who|what|which|where|how|why|i|we|me|us|you|your|has|have|had|do|does|did|don|don't|purchase|supplier|almost|nearly|think|hope|want|wants|make|let|tell|ask|please|maybe|orders?|bookings?|₦\S*)\b|n't\b|\d{3,}|[?!,;:]`)
	// nmTheirs stand for whoever was spoken of.
	nmTheirs = nmRe(nmTheir + `|her\s+own|his\s+own`)
	nmWhich  = map[string]string{"last": "new", "latest": "new", "newest": "new", "new": "", "recent": "new", "just": "", "first": "old", "oldest": "old",
		"today's": "today", "today": "today", "todays": "today", "only": "", "open": "", "pending": "", "current": "", "one": "", "same": "", "particular": ""}
)

// namedPhrase reads which order a phrase means: "Bola's order", "the last
// order", "the order of jollof rice", "order TK-A1B2C3". False when it is
// no such phrase, or one of the business's own buying.
func namedPhrase(s string) (namedOf, bool) {
	s = strings.Trim(strings.TrimSpace(s), " ,.")
	if nmRefRe.MatchString(s) {
		return namedOf{Ref: strings.ToUpper(s)}, true
	}
	m := nmPhrase.FindStringSubmatch(s)
	if m == nil {
		return namedOf{}, false
	}
	of := namedOf{Ref: strings.ToUpper(m[3])}
	of.Booking = regexp.MustCompile(`(?i)^` + nmBooking + `$`).MatchString(m[2])
	mine := false
	var name []string
	for _, w := range strings.Fields(m[1]) {
		lw := strings.ToLower(w)
		which, known := nmWhich[lw]
		switch {
		case lw == "my" || lw == "our":
			mine = true
		case nmTheirs.MatchString(lw):
		case known && len(name) == 0:
			of.Newest = of.Newest || which == "new"
			of.Oldest = of.Oldest || which == "old"
			of.Today = of.Today || which == "today"
		default:
			name = append(name, w)
		}
	}
	if q := nmOwn.ReplaceAllString(strings.Join(name, " "), ""); q != "" {
		if !namedName(q) {
			return namedOf{}, false
		}
		of.Terms = append(of.Terms, q)
	}
	if q := strings.TrimSpace(m[5]); q != "" {
		if mine && strings.EqualFold(m[4], "from") {
			return namedOf{}, false // "my order from Dangote": what the business buys
		}
		for _, art := range []string{"the ", "that ", "this "} {
			if len(q) > len(art) && strings.EqualFold(q[:len(art)], art) {
				q = q[len(art):]
			}
		}
		switch {
		case strings.EqualFold(q, "today"):
			of.Today = true
		case !namedName(q):
			return namedOf{}, false
		default:
			of.Terms = append(of.Terms, q)
		}
	}
	return of, true
}

// namedName reports whether words may be someone's name, or a thing
// ordered.
func namedName(s string) bool {
	s = strings.TrimSpace(s)
	return s != "" && len(strings.Fields(s)) <= 4 && !nmNoName.MatchString(s)
}

// namedPerson is a person's name as said, without what is not of it.
func namedPerson(s string) (string, bool) {
	s = strings.Trim(strings.TrimSpace(s), " ,.")
	for _, w := range []string{"my rider ", "our rider ", "the rider ", "rider ", "my customer ", "the customer ", "customer "} {
		if len(s) > len(w) && strings.EqualFold(s[:len(w)], w) {
			s = s[len(w):]
		}
	}
	if len(strings.Fields(s)) > 3 || !namedName(s) || nmTheirs.MatchString(s) || nmNobody.MatchString(s) {
		return "", false
	}
	return nmOwn.ReplaceAllString(s, ""), true
}

// nmNobody are words that name no one, where a name stands.
var nmNobody = nmRe(`(?:my\s+|our\s+)?(?:customers?|riders?|people|staff|everyone|everybody|nobody|they|she|he|it|e|dem|una|money|there|here|things?|today|tomorrow|cash|transfer|order|goods|flight|ride|ticket|table|room|hall|taxi|cab|bus|that|this|them|him|her)`)

// nmAnyRider is no rider by name: whoever is next.
var nmAnyRider = nmRe(`(?:any|a|the\s+next|another|one\s+of\s+(?:my|our|the))\s*(?:free\s+|available\s+)?riders?|any\s*one|any\s*body|riders?`)

// namedShape is a sentence known by its shape.
type namedShape struct {
	re *regexp.Regexp
	to func(m []string) (namedSaid, bool)
}

// nmOrders is a command of its own, nothing to be found in it: say's $1 is
// the words of its first group that has any.
func nmOrders(re, say, kind, action string) namedShape {
	return namedShape{nmRe(re), func(m []string) (namedSaid, bool) {
		arg := ""
		for _, x := range m[1:] {
			if arg == "" {
				arg = strings.ToLower(strings.Join(strings.Fields(x), " "))
			}
		}
		return namedSaid{Do: namedSay, Sure: true, Kind: kind, Action: action, Say: strings.TrimSpace(strings.ReplaceAll(say, "$1", arg))}, true
	}}
}

// nmDoes is a shape that does one thing to one order: its group of is
// which.
func nmDoes(re, do string, of int) namedShape {
	return namedShape{nmRe(re), func(m []string) (namedSaid, bool) {
		o, ok := namedPhrase(m[of])
		return namedSaid{Do: do, Of: o, Sure: true}, ok
	}}
}

// nmTo does one thing to one order, with a rider: groups of and rider.
func nmTo(re, do string, of, rider int) namedShape {
	return namedShape{nmRe(re), func(m []string) (namedSaid, bool) {
		if nmMoney.MatchString(m[of]) || rider > 0 && nmMoney.MatchString(m[rider]) {
			return namedSaid{}, false // "send 45k to @chidi for delivery": a payment
		}
		o, ok := namedPhrase(m[of])
		if !ok || o.Booking {
			return namedSaid{}, false
		}
		n := namedSaid{Do: do, Of: o, Sure: true}
		if rider == 0 || m[rider] == "" {
			return n, do == namedBack
		}
		if nmAnyRider.MatchString(strings.TrimSpace(m[rider])) {
			n.Rider = "any rider"
			return n, do == namedGive
		}
		n.Rider, ok = namedPerson(m[rider])
		return n, ok
	}}
}

// nmMoney is an amount and nothing else ("45k", "₦45,000", "5000 naira"): it
// names no order and no rider.
var nmMoney = regexp.MustCompile(`(?i)^\s*(?:(?:₦|#|ngn|n)\s*\d[\d,.]*\s*(?:k|m|thousand|million)?|\d[\d,.]*\s*(?:k|m|thousand|million|naira|ngn)(?:\s*naira)?)\s*$`)

// nmTheirOrder does one thing to someone's order: "Bola has paid for her
// order". Group who is theirs, what the phrase ("her order"), "" for none.
func nmTheirOrder(re, do string, who, what int, sure bool) namedShape {
	return namedShape{nmRe(re), func(m []string) (namedSaid, bool) {
		name, ok := namedPerson(m[who])
		if !ok {
			return namedSaid{}, false
		}
		var o namedOf
		if what > 0 {
			if o, ok = namedPhrase(m[what]); !ok || o.Ref != "" {
				return namedSaid{}, false
			}
		}
		o.Terms = append([]string{name}, o.Terms...)
		return namedSaid{Do: do, Of: o, Who: name, Sure: sure}, true
	}}
}

var namedShapes = []namedShape{
	// --- lists, with nothing to be found ---
	nmOrders(`(?:(?:do\s+`+nmWe+`\s+have|is\s+there|are\s+there|have\s+`+nmWe+`\s+(?:got(?:ten)?|received)|(?:`+nmWe+`\s+)?get|did\s+`+nmWe+`\s+get|check(?:\s+for)?|show(?:\s+me)?|see|list|what\s+are|which\s+are)\s+)?(?:(?:any|the|my|our|all)\s+)*(?:new|pending|open|fresh|incoming)\s+orders?(?:\s+(?:come|came|dey|in|now|there|waiting))*\??`, "orders", "read", "orders.open"),
	nmOrders(`any\s+orders?(?:\s+(?:come|came|dey|in|now|yet))*\??|(?:show(?:\s+me)?|list|see|check|open)\s+(?:(?:all|my|our|the)\s+)*orders|(?:what|which|wetin\s+be)\s+(?:(?:the|my|our)\s+)?orders?(?:\s+(?:do|did)\s+`+nmWe+`\s+(?:have|get)|\s+(?:are|is|dey)(?:\s+(?:there|open|pending|waiting|left|ready|on\s+ground|not\s+(?:done|delivered|ready)(?:\s+yet)?))?|\s+(?:remain|remaining|left))?(?:\s+now)?\??`, "orders", "read", "orders.open"),
	nmOrders(`(?:what|which)\s+orders?\s+(?:(?:do|did|have)\s+)?`+nmWe+`\s+(?:have|got|get|gotten|receive|received)\s+`+nmSpan+`\??|(?:(?:show(?:\s+me)?|list|see|what\s+are)\s+)?(?:(?:all|my|our|the)\s+)*orders?\s+(?:for|from|of|we\s+got|i\s+got)?\s*`+nmSpan+`\??|(?:show(?:\s+me)?\s+|list\s+|what\s+are\s+)?(?:the\s+)?`+nmSpan+`'?s\s+orders\??|(?:what|which)\s+orders?\s+(?:came|come)(?:\s+in)?\s+`+nmSpan+`\??|who\s+(?:ordered|order|placed\s+(?:an\s+)?orders?)\s+`+nmSpan+`\??`, "orders $1", "read", "orders.open"),
	nmOrders(`how\s+many\s+(?:(?:new|total)\s+)?orders?(?:\s+(?:(?:did|have|do|don|has|we've|i've)\s+)?(?:`+nmWe+`\s+)?(?:don\s+)?(?:get|got|gotten|receive|received|have|had|make|made|come|came|collect(?:ed)?|take|took)(?:\s+in)?)?(?:\s+(?:for|in))?\s+`+nmSpan+`\??`, "orders $1", "read", "orders.open"),
	nmOrders(`how\s+many\s+(?:(?:new|open|pending)\s+)?orders?(?:\s+(?:(?:do|have)\s+)?`+nmWe+`\s+(?:have|get|got)|\s+(?:are|is|dey|remain|remaining)(?:\s+(?:there|open|pending|waiting|left|ground))?|\s+left)?(?:\s+now)?\??`, "orders open", "read", "orders.open"),

	nmOrders(`(?:who|which\s+(?:of\s+(?:my|our|the)\s+)?riders?|which\s+one\s+of\s+(?:my|our|the)\s+riders)(?:\s+(?:is|are|dey))?\s+(?:free|available|around|on\s+ground|idle)(?:\s+(?:now|today|to\s+(?:deliver|go|carry|ride|take|collect)(?:\s+(?:it|an\s+order|orders|the\s+order|this(?:\s+order)?))?|for\s+(?:a\s+)?deliver(?:y|ies)|(?:among|amongst|of|from)\s+(?:(?:all|my|our|the)\s+)*riders))*\??|(?:is\s+(?:there\s+)?|are\s+(?:there\s+)?|do\s+`+nmWe+`\s+have\s+)?(?:any|a)\s+(?:free|available)\s+riders?(?:\s+now)?\??|(?:is|are)\s+any\s+(?:of\s+(?:my|our)\s+)?riders?\s+(?:free|available|around)(?:\s+now)?\??|any\s+riders?\s+(?:free|available|around|dey)(?:\s+now)?\??|(?:are\s+)?(?:my|our|the)\s+riders\s+(?:free|available|around)(?:\s+now)?\??|who\s+(?:can|fit|go\s+fit)\s+(?:deliver|carry|take|go\s+(?:and\s+)?deliver)(?:\s+(?:it|an\s+order|orders|the\s+order|this(?:\s+order)?|now|today))*\??|free\s+riders?`, "free riders", "read", "riders.list"),
	nmOrders(`(?:show(?:\s+me)?|list|see|who\s+are)\s+(?:(?:all|my|our|the)\s+)*riders\??|which\s+riders\s+do\s+`+nmWe+`\s+have\??`, "riders", "read", "riders.list"),
	nmOrders(`(?:(?:show(?:\s+me)?|list|see|what|which|how\s+many|what\s+are)\s+)(?:(?:all|my|our|the)\s+)*deliver(?:y|ies)(?:\s+(?:do|did)\s+`+nmWe+`\s+(?:have|make|do)|\s+(?:are|dey)(?:\s+(?:there|out|pending|left|on\s+the\s+way))?)?(?:\s+(?:for\s+)?today)?\??|(?:which|what)\s+orders?\s+(?:is|are|dey)\s+(?:out|on\s+the\s+way|on\s+the\s+road|with\s+(?:my\s+|the\s+|our\s+)?riders?|out\s+for\s+delivery)(?:\s+now)?\??|how\s+(?:are|is|far\s+with)\s+(?:(?:my|our|the|today's)\s+)*deliver(?:y|ies)(?:\s+going)?(?:\s+today)?\??|(?:any|which)\s+(?:late\s+)?deliver(?:y|ies)\s+(?:is\s+|are\s+|dey\s+)?(?:late|pending|delayed)\??|any\s+late\s+deliver(?:y|ies)\??`, "deliveries", "read", "riders.today"),
	nmOrders(`(?:offer|give|send)\s+(?:all|every)\s+(?:(?:my|our|the|new)\s+)*orders?\s+to\s+(?:(?:my|our|the)\s+)?riders?(?:\s+(?:from\s+now(?:\s+on)?|automatically|by\s+itself))?|(?:let|make)\s+(?:(?:my|our|the)\s+)?riders\s+(?:take|carry|get|see)\s+(?:all|every)\s+(?:(?:my|our|the|new)\s+)*orders?`, "turn on deliveries", "waiting", "riders.auto"),

	{nmRe(`(?:what|which|show(?:\s+me)?|list|how\s+many|any|see|do\s+` + nmWe + `\s+have(?:\s+any)?|what\s+are|is\s+there\s+any|are\s+there\s+any)\s+(?:(?:my|our|the|all|new)\s+)*(?:bookings?|appointments?|reservations?)(?:\s+(?:do\s+` + nmWe + `\s+have|` + nmWe + `\s+(?:have|get)|are\s+there|dey))?(?:\s+(?:for|on))?(?:\s+` + nmDay + `|\s+(this\s+week|coming\s+up|next|now))?\??`), nmBookingsOn(true)},
	{nmRe(`(?:(?:my|our|the)\s+)?(?:bookings|appointments)\s+(?:for\s+|on\s+)?` + nmDay + `\??|(?:show(?:\s+me)?\s+|what\s+are\s+)?` + nmDay + `'?s\s+(?:bookings|appointments)\??`), nmBookingsOn(true)},
	{nmRe(`who(?:\s+all)?(?:'s|\s+(?:is|are|dey|go))?\s+(?:coming|come|booked|on\s+the\s+list|next)(?:\s+in)?(?:\s+(?:for|on))?(?:\s+` + nmDay + `)?\??|(?:who|what)\s+(?:do|did)\s+` + nmWe + `\s+have(?:\s+(?:for|on|coming))?\s+` + nmDay + `\??|(?:am\s+i|are\s+we)\s+(?:booked|free|busy)(?:\s+on)?\s+` + nmDay + `\??|(?:what's|what\s+is|how\s+is)\s+(?:my|our|the)\s+(?:schedule|diary|day)\s+(?:for\s+|like\s+)?` + nmDay + `\??`), nmBookingsOn(false)},

	// --- a rider ---
	{nmRe(`add\s+(.+?)\s+as\s+(?:(?:a|my|our|the)\s+)?(?:new\s+)?rider(?:[\s,.:]+(?:with\s+|on\s+|(?:his|her|their|the)\s+)?(?:(?:phone\s+)?number\s+(?:is\s+)?|phone\s+(?:is\s+)?)?` + nmPhone + `)?(?:[\s,.]+(?:(?:he|she|they)\s+)?(?:for|in|covers?|covering|around)\s+(.+))?`), nmAddRider},
	{nmRe(`add\s+(?:(?:a|my|our)\s+)?new\s+rider[\s,:]+(?:(?:called|named|name\s+is|his\s+name\s+is|her\s+name\s+is)\s+)?(.+?)(?:[\s,.:]+(?:(?:his|her|their|the)\s+)?(?:(?:phone\s+)?number\s+(?:is\s+)?|phone\s+(?:is\s+)?)?` + nmPhone + `)?(?:[\s,.]+(?:for|in|covers?|covering|around)\s+(.+))?`), nmAddRider},
	{nmRe(`(.+?)\s+(?:is|na)\s+(?:my|our)\s+new\s+rider[\s,.:]+(?:(?:his|her|their|the)\s+)?(?:(?:phone\s+)?number\s+(?:is\s+)?|phone\s+(?:is\s+)?)?` + nmPhone), nmAddRider},
	{nmRe(`where(?:'s|\s+(?:is|dey))?\s+(.+?)(?:\s+(?:now|dey|at))*\??|(?:what|wetin)(?:'s|\s+is)?\s+(.+?)\s+(?:dey\s+)?(?:doing|do|carrying|carry|delivering|deliver)(?:\s+now)?\??|(?:is|has|did)\s+(.+?)\s+(?:free|available|around|busy|off|back|out|delivered|deliver|reached|reach|arrived|on\s+the\s+way|on\s+the\s+road)(?:\s+(?:now|yet|today))*\??|how\s+(?:far\s+(?:with\s+)?|is\s+)(.+?)(?:\s+doing)?\??`), func(m []string) (namedSaid, bool) {
		who := strings.TrimSpace(m[1] + m[2] + m[3] + m[4])
		if of, ok := namedPhrase(who); ok {
			return namedSaid{Do: namedShow, Of: of, Sure: true}, m[1] != "" || m[4] != ""
		}
		who, ok := namedPerson(who)
		return namedSaid{Do: namedRider, Rider: who, NeedsRiders: true}, ok
	}},

	// --- one order, shown ---
	nmDoes(`(?:show|open|check|find|see|view|bring\s+up|pull\s+up|give)\s+(?:me\s+)?(?:the\s+(?:details|status)\s+(?:of|for)\s+)?(.+?)\??`, namedShow, 1),
	nmDoes(`(?:what's\s+in(?:side)?|what\s+is\s+in(?:side)?|where(?:'s|\s+is|\s+dey)?|how(?:'s|\s+is|\s+about|\s+far(?:\s+with)?)?|what(?:'s|\s+is|\s+about|\s+of|\s+happened\s+to|\s+is\s+happening\s+(?:with|to))|(?:the\s+)?status\s+of|wetin\s+(?:dey\s+)?(?:happen\s+to|dey\s+inside))\s+(.+?)(?:\s+(?:now|going|dey))*\??`, namedShow, 1),
	nmDoes(`(?:is|has|was|did|don)\s+(.+?)\s+(?:been\s+)?(?:ready|done|delivered|collected|picked\s+up|paid(?:\s+for)?|out|on\s+the\s+way|accepted|cancelled|arrived|reach(?:ed)?)(?:\s+(?:yet|now|already))*\??`, namedShow, 1),
	nmTheirOrder(`(?:has|did|have)\s+(.+?)\s+(?:paid|pay|collected|collect|picked\s+up|received|gotten|got|get)(?:\s+for)?\s+(`+nmTheir+`\s+`+nmOrder+`)(?:\s+yet)?\?*`, namedShow, 1, 2, true),
	nmTheirOrder(`(?:what|wetin)(?:\s+did)?\s+(.+?)\s+(?:order|ordered|buy\s+online)\??`, namedShow, 1, 0, false),

	// --- riders and orders ---
	nmTo(`(?:give|assign|send|hand|offer|pass)\s+(.+?)\s+(?:over\s+)?to\s+(.+)`, namedGive, 1, 2),
	nmTo(`(?:find|get)\s+(?:me\s+)?((?:a|any|another)\s+rider)\s+(?:for|to\s+(?:deliver|carry|take))\s+(.+)`, namedGive, 2, 1),
	nmTo(`(?:send|give|assign|ask|tell|let|make|get)\s+(.+?)\s+(?:(?:with|to|should|must|go|on|for)\s+)?(?:(?:come\s+and\s+|come\s+|go\s+and\s+)?(?:deliver|carry|take|pick(?:\s+up)?|collect|handle|do)\s+)?(.+)`, namedGive, 2, 1),
	nmTo(`(.+?)\s+(?:should|will|go|is\s+to)\s+(?:deliver|carry|take|handle)\s+(.+)`, namedGive, 2, 1),
	nmTo(`(?:take|get|collect|bring|withdraw|remove)\s+(.+?)\s+back(?:\s+from\s+(.+?))?`, namedBack, 1, 2),
	nmTo(`(?:take|get|collect|bring)\s+back\s+(.+?)(?:\s+from\s+(.+?))?`, namedBack, 1, 2),
	nmTo(`(?:take|withdraw|remove|release|unassign)\s+(.+?)\s+from\s+(.+?)`, namedBack, 1, 2),
	nmTo(`(?:release|unassign)\s+(.+?)`, namedBack, 1, 0),
	nmTo(`(.+?)\s+(?:can't|cannot|can\s+not|no\s+fit|could\s+not|couldn't)\s+(?:deliver|carry|take|go\s+with|do|make)\s+(.+?)(?:\s+(?:again|anymore|today|now))*`, namedBack, 2, 1),

	// --- one order moved on ---
	nmDoes(`(.+?)\s+(?:(?:is|don|has\s+been|now|be)\s+)+(?:(?:all|now|already)\s+)?(?:ready|packed|prepared)(?:\s+(?:for\s+(?:pick\s*up|collection|delivery)|to\s+(?:go|be\s+(?:collected|picked\s+up|delivered))))?`+nmTail, namedReady, 1),
	nmDoes(`(?:mark|set|make|put)\s+(.+?)\s+(?:as\s+)?(?:ready|packed|prepared)`, namedReady, 1),
	nmDoes(nmWe+`(?:'ve)?\s+`+nmDone+`(?:finish(?:ed)?|pack(?:ed)?|prepare(?:d)?)\s+(?:(?:with|making|packing|cooking|preparing)\s+)?(.+?)`+nmTail, namedReady, 1),
	nmTheirOrder(`(?:tell|let|inform|text|message|alert)\s+(.+?)\s+(?:know\s+)?(?:(?:that|say)\s+)?(`+nmTheir+`\s+`+nmOrder+`)\s+(?:is|don|has\s+been)\s+(?:now\s+)?(?:ready|packed)(?:\s+for\s+(?:pick\s*up|collection))?`, namedReady, 1, 2, true),
	{nmRe(`(.+?)\s+` + nmDone + `(?:collected|collect|picked\s+up|picked|pick(?:\s+up)?|received|gotten|got|taken|carried|carry)\s+(.+?)` + nmTail), func(m []string) (namedSaid, bool) {
		of, ok := namedPhrase(m[2])
		if !ok || of.Booking {
			return namedSaid{}, false
		}
		who, ok := namedPerson(m[1])
		return namedSaid{Do: namedGot, Of: of, Who: who, Sure: true}, ok
	}},
	{nmRe(`(.+?)\s+` + nmDone + `(?:delivered|deliver|dropped|drop(?:ped)?\s+off)\s+(.+?)` + nmTail), func(m []string) (namedSaid, bool) {
		of, ok := namedPhrase(m[2])
		if !ok || of.Booking {
			return namedSaid{}, false
		}
		if nmRe(nmWe + `(?:'ve)?(?:\s+` + nmHave + `)*`).MatchString(m[1]) {
			return namedSaid{Do: namedDelivered, Of: of, Sure: true}, true
		}
		who, ok := namedPerson(m[1])
		return namedSaid{Do: namedDelivered, Of: of, Rider: who, Sure: true}, ok
	}},
	nmDoes(`(.+?)\s+`+nmBeen+`(?:delivered|deliver|completed|collected|picked\s+up|dropped(?:\s+off)?)`+nmTail, namedDelivered, 1),
	nmDoes(`(?:mark|set)\s+(.+?)\s+(?:as\s+)?(?:delivered|completed|collected|picked\s+up|done)`, namedDelivered, 1),
	nmDoes(`complete\s+(.+?)`, namedDelivered, 1),

	nmDoes(`(order\s+[a-z]{2}-[a-z0-9]{6})\s+picked\s+up`, namedGot, 1),

	// --- money ---
	{nmRe(`(.+?)\s+` + nmDone + `(?:paid|pay|settled?|cleared?)(?:\s+(cash|(?:bank\s+)?transfer))?(?:\s+for)?\s+(.+?)` + nmHow + nmTail), func(m []string) (namedSaid, bool) {
		n, ok := nmTheirOrderOf(m[1], m[3], namedPaid)
		n.How = nmHowOf(m[2] + m[4])
		return n, ok
	}},
	{nmRe(`(.+?)\s+` + nmBeen + `paid(?:\s+for)?` + nmHow + nmTail), func(m []string) (namedSaid, bool) {
		of, ok := namedPhrase(m[1])
		return namedSaid{Do: namedPaid, Of: of, How: nmHowOf(m[2]), Sure: true}, ok
	}},
	{nmRe(`(?:mark|set|record)\s+(.+?)\s+(?:as\s+)?paid(?:\s+for)?` + nmHow), func(m []string) (namedSaid, bool) {
		of, ok := namedPhrase(m[1])
		return namedSaid{Do: namedPaid, Of: of, How: nmHowOf(m[2]), Sure: true}, ok
	}},
	nmDoes(`(?:refund|return\s+(?:the\s+)?money\s+for|give\s+back\s+(?:the\s+)?money\s+for)\s+(.+?)`, namedRefund, 1),
	nmTheirOrder(`refund\s+(.+?)(?:'s)?(?:\s+(?:his|her|their)(?:\s+money)?|\s+money)?`, namedRefund, 1, 0, false),
	nmTheirOrder(`refund\s+(.+?)\s+for\s+(`+nmTheir+`\s+`+nmThing+`)`, namedRefund, 1, 2, true),
	nmTheirOrder(`(?:give|send|return|pay)\s+(?:back\s+)?(.+?)\s+(?:back\s+)?(?:his|her|their|im)\s+money(?:\s+back)?`, namedRefund, 1, 0, false),

	// --- taken, refused, called off ---
	nmDoes(`(?:accept|approve)\s+(.+?)`, namedAccept, 1),
	nmDoes(`(?:decline|reject|refuse|turn\s+down|don't\s+accept|do\s+not\s+accept)\s+(.+?)`, namedDecline, 1),
	nmDoes(`(?:cancel|call\s+off|remove|delete)\s+(.+?)`, namedCancel, 1),
	nmTheirOrder(`(.+?)\s+(?:(?:has|don|just|is|wants?\s+(?:me\s+|us\s+)?to|wan)\s+)*cancel(?:led|ed|ling)?\s+(`+nmTheir+`\s+`+nmThing+`)`+nmTail, namedCancel, 1, 2, true),
	{nmRe(`(.+?)\s+(?:(?:is|are)\s+(?:not|no\s+longer)|isn't|no\s+dey|won't(?:\s+be)?|will\s+not(?:\s+be)?|can't|cannot|no\s+fit)\s+(?:coming|come|make\s+it)(?:\s+(?:again|anymore|any\s+more|o|on))*(?:\s+` + nmDay + `)?(?:\s+(?:again|anymore|any\s+more|o))*`), nmBookingOn(namedCancel)},

	// --- bookings ---
	{nmRe(`(?:move|change|shift|reschedule|postpone|push|bring)\s+(.+?)\s+(?:(?:forward|back)\s+)?(?:to|till|until)\s+(.+)`), func(m []string) (namedSaid, bool) {
		if of, ok := namedPhrase(m[1]); ok {
			return namedSaid{Do: namedMove, Of: of, When: m[2], Sure: true, NeedsBookings: true}, of.Booking || of.Ref != ""
		}
		who, ok := namedPerson(m[1])
		if nmNoMove.MatchString(m[1]) || nmMoneyTo.MatchString(strings.TrimSpace(m[2])) {
			return namedSaid{}, false // "change haircut price to 5,000", "my closing time to 9"
		}
		return namedSaid{Do: namedMove, Of: namedOf{Booking: true, Terms: []string{who}}, Who: who, When: m[2], NeedsBookings: true}, ok
	}},
	{nmRe(`(.+?)\s+(?:(?:did\s+not|didn't|no|never|has\s+not|hasn't|don't)\s+)(?:show(?:ed)?(?:\s+up)?|come|came|turn(?:ed)?\s+up)(?:\s+(?:for\s+` + nmTheir + `\s+` + nmBooking + `|today|again|at\s+all|o))*`), nmBookingOf(namedNoShow)},
	{nmRe(`(?:mark\s+)?(.+?)\s+(?:as\s+|was\s+|is\s+)?(?:a\s+)?no[\s-]?show`), nmBookingOf(namedNoShow)},
	{nmRe(`(?:` + nmWe + `(?:'m|'re)?\s+(?:(?:am|are)\s+)?(?:(?:not|no\s+dey)\s+(?:going\s+to\s+(?:be\s+)?)?(?:working|work|open|opening|available|around|coming(?:\s+in)?|at\s+work)|off|closed|closing)|` + nmWe + `(?:'ll|\s+will)\s+(?:not\s+(?:be\s+)?(?:working|work|open|available|around|come(?:\s+in)?)|be\s+(?:off|closed|away))|` + nmWe + `\s+won't\s+(?:be\s+)?(?:working|work|open|available|around|come(?:\s+in)?))\s+(?:on\s+)?` + nmDay), nmDayOff},
	{nmRe(`(?:take|give\s+me|block|close|mark|put)\s+(?:off\s+)?` + nmDay + `(?:\s+(?:as\s+)?(?:a\s+)?(?:day\s+)?(?:off|out|closed))?|(?:take|mark|block)\s+(?:a\s+day\s+)?off\s+(?:on\s+)?` + nmDay + `|(?:don't|do\s+not|stop)\s+(?:take|taking|accept|accepting)\s+(?:any\s+)?(?:bookings?|appointments?)\s+(?:for\s+|on\s+)?` + nmDay + `|no\s+(?:bookings?|appointments?)\s+(?:for\s+|on\s+)?` + nmDay), nmDayOff},
	{nmRe(`book\s+(.+?)\s+(?:(?:in|down)\s+)?(?:for|on|at)\s+(.+)|(?:make|create|add|fix|set(?:\s+up)?|put)\s+(?:a|an)\s+(?:new\s+)?` + nmBooking + `\s+for\s+(.+?)(?:\s+(?:for|on|at|tomorrow|today)\b.*)?|book\s+(?:a|an)\s+` + nmBooking + `\s+for\s+(.+?)(?:\s+(?:for|on|at|tomorrow|today)\b.*)?|book\s+(.+?)\s+(?:today|tomorrow)(?:\s.*)?`), func(m []string) (namedSaid, bool) {
		who, ok := namedPerson(m[1] + m[3] + m[4] + m[5])
		return namedSaid{Do: namedBook, Who: who, Sure: true}, ok
	}},
}

// nmTheirOrderOf is one order, someone's: "Bola", "her order".
func nmTheirOrderOf(who, what, do string) (namedSaid, bool) {
	name, ok := namedPerson(who)
	if !ok {
		return namedSaid{}, false
	}
	of, ok := namedPhrase(what)
	if !ok {
		return namedSaid{}, false
	}
	if of.Ref == "" {
		of.Terms = append([]string{name}, of.Terms...)
	}
	return namedSaid{Do: do, Of: of, Who: name, Sure: true}, true
}

func nmHowOf(s string) string {
	switch s = strings.ToLower(strings.Join(strings.Fields(s), " ")); s {
	case "bank transfer":
		return "transfer"
	}
	return s
}

// nmBookingOf does something to a person's booking, one only when they
// have one.
func nmBookingOf(do string) func(m []string) (namedSaid, bool) {
	return func(m []string) (namedSaid, bool) {
		who, ok := namedPerson(m[1])
		if of, is := namedPhrase(m[1]); is && of.Booking {
			return namedSaid{Do: do, Of: of, Sure: true, NeedsBookings: true}, true
		}
		return namedSaid{Do: do, Of: namedOf{Booking: true, Terms: []string{who}}, Who: who, NeedsBookings: true}, ok
	}
}

// nmBookingOn is nmBookingOf with the day it was said to be on.
func nmBookingOn(do string) func(m []string) (namedSaid, bool) {
	of := nmBookingOf(do)
	return func(m []string) (namedSaid, bool) {
		n, ok := of(m)
		n.Of.Day = strings.ToLower(strings.TrimSpace(m[2]))
		return n, ok
	}
}

var (
	// nmNoMove is what is changed and is no one's booking.
	nmNoMove = regexp.MustCompile(`(?i)\b(?:prices?|cost|fees?|rate|time|hours?|name|number|address|account|pin|password|message|link|status|balance)$|^(?:my|our|the)\s+(?:closing|opening)\b`)
	// nmMoneyTo is an amount, never a time.
	nmMoneyTo = regexp.MustCompile(`(?i)^(?:₦\s?\d.*|\d{1,3}(?:,\d{3})+(?:\s*naira)?|\d{3,}(?:\s*naira)?|\d[\d.]*\s?k|\d[\d,]*\s*naira)(?:\s+(?:now|each))?$`)
	// nmFromTime and nmTheirTime are the time a booking was at, said with
	// where it goes: "from 2pm to 4pm", "Bisi's 2pm booking".
	nmFromTime  = regexp.MustCompile(`(?i)\s+from\s+(?:` + shClock + `|` + nmDay + `)\s+to\s+`)
	nmTheirTime = regexp.MustCompile(`(?i)('s?)\s+(?:` + shClock + `)\s+(` + nmBooking + `)\b`)
)

// nmBookingsOn lists the bookings of a day, or the week's. sure: bookings
// were named.
func nmBookingsOn(sure bool) func(m []string) (namedSaid, bool) {
	return func(m []string) (namedSaid, bool) {
		day := ""
		for _, x := range m[1:] {
			if day == "" {
				day = strings.ToLower(strings.TrimSpace(x))
			}
		}
		n := namedSaid{Do: namedSay, Say: "bookings", Kind: "read", Action: "bookings.today", Sure: sure, NeedsBookings: !sure}
		switch day {
		case "", "this week", "coming up", "now", "next":
			if !sure {
				n.Say = "bookings today" // "who is next?"
			}
			return n, true
		}
		if day == "today" {
			n.Say = "bookings today"
			return n, true
		}
		d, ok := namedDay(day, time.Now())
		n.Say = "bookings " + d
		return n, ok
	}
}

func nmDayOff(m []string) (namedSaid, bool) {
	day := ""
	for _, x := range m[1:] {
		if day == "" {
			day = x
		}
	}
	d, ok := namedDay(day, time.Now())
	return namedSaid{Do: namedSay, Say: "off " + d, Kind: "waiting", Action: "bookings.off", NeedsBookings: true}, ok
}

func nmAddRider(m []string) (namedSaid, bool) {
	name, ok := namedPerson(m[1])
	n := namedSaid{Do: namedAdd, Rider: name, Phone: strings.TrimSpace(m[2]), Sure: true}
	if len(m) > 3 {
		n.Areas = strings.Trim(strings.TrimSpace(m[3]), ".")
	}
	return n, ok
}

// namedDay is a day as the chat's commands take one ("sat", "24 dec"),
// from the ways one is said: "next Saturday", "the 25th", "24th of
// December".
func namedDay(s string, now time.Time) (string, bool) {
	f := strings.Fields(strings.ToLower(strings.TrimSpace(s)))
	now = now.In(storefront.Lagos)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, storefront.Lagos)
	next := false
	if len(f) > 1 && (f[0] == "next" || f[0] == "this" || f[0] == "the") {
		next, f = f[0] == "next", f[1:]
	}
	if len(f) == 3 && f[1] == "of" {
		f = []string{f[0], f[2]}
	}
	if len(f) == 1 {
		if n := strings.TrimRight(f[0], "stndrh"); n != f[0] && len(n) > 0 && len(n) <= 2 && n[0] >= '0' && n[0] <= '9' {
			// "the 25th": the next one there is.
			for i := range 62 {
				if d := today.AddDate(0, 0, i); d.Format("2") == n {
					return strings.ToLower(d.Format("2 Jan")), true
				}
			}
			return "", false
		}
	}
	d, ok := parseDay(f, today)
	if !ok {
		return "", false
	}
	if next {
		// "next Saturday": of the week after this one.
		sunday := today.AddDate(0, 0, (7-int(today.Weekday()))%7)
		if !d.After(sunday) {
			d = d.AddDate(0, 0, 7)
		}
	}
	return strings.ToLower(d.Format("2 Jan")), true
}

var (
	nmTime = regexp.MustCompile(`(?i)(?:\bby\s+|\bat\s+|\baround\s+|^|\s)(?:(half)\s+past\s+)?(\d{1,2})(?:[:.](\d{2}))?\s*(?:o'?\s*clock)?\s*(a\.?m\.?|p\.?m\.?|in\s+the\s+(?:morning|afternoon|evening)|at\s+night)?$`)
	nmNoon = regexp.MustCompile(`(?i)(?:\bby\s+|\bat\s+|^|\s)(?:12\s+)?noon$`)
)

// namedWhen is when a booking is to be moved to: a day, a time, or both;
// what is not said is as the booking was. A time with neither am nor pm is
// in the hours people are seen: 7 to 11 the morning's, 1 to 6 the
// afternoon's.
func namedWhen(s string, was, now time.Time) (time.Time, bool) {
	s = strings.Trim(strings.ToLower(strings.TrimSpace(voiceCurly.Replace(s))), " .,!?")
	was = was.In(storefront.Lagos)
	hh, mm, timed := was.Hour(), was.Minute(), false
	day := s
	n := now.In(storefront.Lagos)
	today := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, storefront.Lagos)
	_, onlyDay := parseDay(strings.Fields(s), today) // "dec 24" ends in no time
	if m := nmTime.FindStringSubmatchIndex(s); m != nil && !onlyDay {
		g := func(i int) string {
			if m[2*i] < 0 {
				return ""
			}
			return s[m[2*i]:m[2*i+1]]
		}
		part := g(4)
		timed, day, hh, mm = true, strings.TrimSpace(s[:m[0]]), atoiOr(g(2)), atoiOr(g(3))
		if g(1) != "" {
			mm = 30
		}
		switch {
		case strings.HasPrefix(part, "a") && part != "at night", strings.HasSuffix(part, "morning"):
			if hh == 12 {
				hh = 0
			}
		case part != "":
			if hh < 12 {
				hh += 12
			}
		case hh >= 1 && hh <= 6:
			hh += 12
		}
	} else if m := nmNoon.FindStringIndex(s); m != nil {
		timed, day, hh, mm = true, strings.TrimSpace(s[:m[0]]), 12, 0
	}
	if hh > 23 || mm > 59 {
		return time.Time{}, false
	}
	d := time.Date(was.Year(), was.Month(), was.Day(), 0, 0, 0, 0, storefront.Lagos)
	for _, w := range []string{"on ", "by ", "at "} {
		day = strings.TrimPrefix(day, w)
	}
	day = strings.TrimSuffix(strings.TrimSpace(day), " at")
	switch {
	case day == "" && !timed:
		return time.Time{}, false
	case day != "":
		x, ok := namedDay(day, now)
		if !ok {
			return time.Time{}, false
		}
		if d, ok = parseDay(strings.Fields(x), today); !ok {
			return time.Time{}, false
		}
	}
	return d.Add(time.Duration(hh)*time.Hour + time.Duration(mm)*time.Minute), true
}

func atoiOr(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0
		}
		n = n*10 + int(r-'0')
	}
	return n
}

// readNamed reads a sentence of an order, a rider or a booking; false when
// it is none.
func readNamed(text string) (namedSaid, bool) {
	if strings.Contains(strings.TrimSpace(text), "\n") {
		return namedSaid{}, false
	}
	t := nmTheirTime.ReplaceAllString(nmFromTime.ReplaceAllString(everydayTidy(text), " to "), "$1 $2")
	for _, sh := range namedShapes {
		m := sh.re.FindStringSubmatch(t)
		if m == nil {
			continue
		}
		if n, ok := sh.to(m); ok {
			// Asked, nothing is done: "is Bola's order ready?" shows it.
			if strings.HasSuffix(t, "?") && n.Kind != "read" && n.Do != namedShow && n.Do != namedRider {
				if n.Do == namedSay || n.Do == namedAdd || n.Do == namedBook {
					return namedSaid{}, false
				}
				n = namedSaid{Do: namedShow, Of: n.Of, Who: n.Who, Sure: n.Sure, NeedsBookings: n.NeedsBookings}
			}
			return n, true
		}
	}
	return namedSaid{}, false
}
