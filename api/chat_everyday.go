package api

// What owners say every day, in English and Pidgin, read as the chat's own
// commands (docs/spec/voice.md §42, VT3): "I buy fuel 5k" is "spent 5,000
// on fuel", "indomie don finish" is "count Indomie 0". Typed and said are
// read by the same rules.
//
// Two readers. everyday knows whole sentences by their shape: nothing in
// them is left unread, so what they say may be done as the command would
// be. everydayLoose knows a sentence's parts (chat_everyday_loose.go): a
// thing the shop stocks, how many, the money, how it was paid, who. Words
// around them are not read, so what it finds always waits for a tap.
//
// Neither makes a record of what has not happened (everydayNot): it says
// nothing then, and the words are read as before.

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// everydayRead is a sentence read: the chat's own words for it.
type everydayRead struct {
	Say string
	// Kind and Action are how voice takes it where its words alone do not
	// say (voiceKind): at_once, held, waiting, pay or read.
	Kind, Action string
	// Tap: never at once when said; shown first.
	Tap bool
}

// record reports whether it changes the books.
func (r everydayRead) record() bool { return r.Kind != "read" }

// evAnother is another thing done, told after money spent ("spent 5,000 on
// fuel and I sold 1 bag of rice for 45,000"): not what it was spent on.
var evAnother = regexp.MustCompile(`(?i)(?:\b(?:and|then|also)|[,;.])\s+(?:(?:and|then|also)\s+)*(?:(?:(?:i|we)(?:'ve)?\s+)?(?:(?:have|has|had|don|just|also|already)\s+)*sold\s+\S.*\d|(?:i|we)(?:'ve)?\s+(?:(?:have|has|had|don|just|also|already)\s+)*(?:spent|received|collected|paid|bought)\s.*\d|(?:[\p{L}\p{M}'-]+\s+){1,3}?(?:(?:have|has|had|don|just|also|already)\s+)*paid\s+(?:me|us)\b)`)

// everydayItem is a thing the shop stocks.
type everydayItem struct {
	Name, Unit string
	PriceKobo  int64
}

// everydayWorld is what the business has that its sentences speak of,
// asked for only when a sentence needs it.
type everydayWorld struct {
	items func() []everydayItem
	// owing are the names of those who owe it.
	owing func() []string
	// has reports whether a name is of a thing stocked, as stock words
	// find it.
	has func(name string) bool
}

const (
	// evMoney is an amount: "5k", "₦5,000", "5,000 naira".
	evMoney = `(₦?\d[\d,]*(?:\.\d+)?\s?k?)(?:\s+(?:naira|bucks))?`
	// evMe is the business doing something: "I", "we have", "I don".
	evMe = `(?:i|we)(?:'ve)?\s+(?:(?:have|has|had|don|just|also|even|finally|already|did)\s+)*`
	// evCost are things money is spent on, that are no one's name.
	evCost = `(?:(?:shop|office|store|house|my|our|the)\s+)*(?:rent|light(?:\s+bill)?|nepa(?:\s+bill)?|electricity(?:\s+bill)?|power\s+bill|fuel|petrol|diesel|gas|kerosene|` +
		`transport(?:ation)?|t-?fare|fare|logistics|waybill|salary|salaries|wages|tax(?:es)?|levy|dues|(?:market|union|association|estate|council)\s+(?:association\s+)?(?:dues|levy|fees?|money)|` +
		`lawma|waste(?:\s+bill)?|airtime|data|recharge\s+cards?|security|water(?:\s+bill)?|internet|repairs?|maintenance|servicing|loading|offloading|packaging|nylon|printing|stationery|` +
		`food|lunch|breakfast|dinner|feeding|school\s+fees|medicine|cleaning|advert(?:s|ising)?|ads|parking|toll|ticket)(?:\s+(?:for|in|to)\s+(?:the\s+|my\s+|our\s+)?[\p{L}' ]{2,40})?`
	// evWorker are people paid for work, by what they do.
	evWorker = `(?:electrician|plumber|carpenter|mechanic|tailor|welder|painter|cleaner|gate\s?man|security(?:\s+(?:man|guard))?|guard|driver|bricklayer|labou?rers?|loaders?|offloaders?|` +
		`technician|engineer|repairer|vulcani[sz]er|barrow\s+(?:man|boy|pusher)|keke(?:\s+man)?|okada(?:\s+man)?|bike\s?man|landlord|landlady|caretaker|cook|washman|dry\s+cleaner|lawyer|accountant|` +
		`photographer|designer|printer|apprentices?|boys?|girls?|workers?|staff|police|lawma(?:\s+people)?|council(?:\s+people)?|agberos?|ac\s+man|gen(?:erator)?\s+(?:man|repairer)|diesel\s+man|fuel\s+man|water\s+man)`
	// evHow is how money moved.
	evHow  = `(?:[\s,]+(?:by\s+|in\s+|with\s+|on\s+|via\s+)?(cash|transfer|pos))?`
	evWhen = `(?:\s+(today|yesterday|this\s+week|last\s+week|this\s+month|last\s+month))?`
)

var (
	// evLead are words before what is said that say nothing of it.
	evLead = regexp.MustCompile(`(?i)^(?:please|pls|abeg|okay|ok|ehen|hello|hi|hey|well|taskiem|kindly|biko|jare|so|good\s+(?:morning|afternoon|evening)(?:\s+(?:ma|sir|boss|o))?|` +
		`(?:can|could|will|would)\s+you(?:\s+please)?|help\s+me(?:\s+to)?|(?:please\s+)?(?:record|note|add)\s+(?:this|that|it)(?:\s+(?:one|down))?|(?:(?:today's|this\s+week's|my|the|our)\s+)?(?:expenses?|spending)|(?:na|this\s+is|it's|it\s+is|i'm)\s+[A-Z][\p{L}]+(?:\s+here)?[.,]|(?:boss|oga|madam|ma|sir)[,.!])(?:[\s,.:!]+)`)
	// evTail are words after it that say nothing of it.
	evTail = regexp.MustCompile(`(?i)[\s,.!]+(?:please|pls|abeg|o+|oh|sha|sef|jare|biko|thanks|thank\s+you|for\s+me|ma|sir|boss|now\s+now|there\s+and\s+then|(?:abeg\s+)?(?:record|note|write|put)\s+(?:am|it)(?:\s+down)?)$`)
	// evToday is when a record is of, said of now: a record is of today
	// unless another day is said.
	evToday = regexp.MustCompile(`(?i)[\s,]+(?:(?:just\s+)?now|today|this\s+(?:morning|afternoon|evening)|tonight)\b`)

	// everydayNot is a sentence of what has not happened, or not surely:
	// a plan, a wish, a condition, a near miss, a no, a habit.
	everydayNot = regexp.MustCompile(`(?i)\b(?:not|never|nobody|no\s+one|none|cannot|cant|dont|didnt|will|shall|would|should|could|might|must|want(?:s|ed)?|wan|wanna|gonna|going\s+to|about\s+to|` +
		`plan(?:s|ned|ning)?|hop(?:e|es|ing)|if|unless|until|when|whenever|almost|nearly|tomorrow|next\s+(?:week|month|year|time|market)|later|soon|make\s+(?:i|we|nobody|dem)|let|lemme|think(?:ing)?|suppose[d]?|` +
		`try(?:ing)?|tried|promised?|every|usually|always|normally|needs?|have\s+to|has\s+to|asked|forgot|refused?|instead|rather|maybe|perhaps|expect(?:ing|ed)?|cancel(?:led)?|returned|refund(?:ed)?|supposed)\b|n't\b|'ll\b|'d\b|` +
		`\b(?:i|we|he|she|e|they|dem|una|you)\s+(?:no|go|for)\s+[a-z]+|\bno\s+(?:be|dey|gree|fit|buy|pay|sell|spend|get|vex)\b`)

	evAskLead = regexp.MustCompile(`(?i)^(?:how|what|what's|whats|which|who|who's|where|when|why|is|are|was|were|has|have|had|do|does|did|can|could|any|anybody|anyone|wetin|show|list|tell\s+(?:me|us)|give\s+me|compare|check|total|summary)\b`)
)

// everydayTidy is a sentence without what says nothing of it, its numbers
// and money as people type them.
func everydayTidy(text string) string {
	t := voiceCurly.Replace(strings.Join(strings.Fields(text), " "))
	for {
		next := evLead.ReplaceAllString(t, "")
		if next == t || strings.TrimSpace(next) == "" {
			break
		}
		t = next
	}
	q := strings.HasSuffix(t, "?")
	t = strings.TrimRight(t, " .,!?;:")
	for {
		next := strings.TrimRight(evTail.ReplaceAllString(t, ""), " .,!?;:")
		if next == t || next == "" {
			break
		}
		t = next
	}
	t = voiceToRead(t)
	if q {
		t += "?"
	}
	return t
}

// everydayAsks reports whether a sentence asks.
func everydayAsks(t string) bool {
	return strings.HasSuffix(t, "?") || evAskLead.MatchString(t) || voiceIsQuestion(t)
}

// evKobo is an amount as read, in kobo; 0 when it is none.
func evKobo(s string) int64 {
	k, ok := parseKobo(strings.TrimRight(strings.ReplaceAll(strings.TrimSpace(s), " ", ""), ".,"))
	if !ok {
		return 0
	}
	return k
}

// evFigure is an amount as the chat's commands take it.
func evFigure(kobo int64) string { return strings.TrimPrefix(invoicing.Naira(kobo), "₦") }

// spent is money spent on something; nothing for an amount too small to
// be one ("2 fuel").
func evSpent(money, what string, tap bool) (everydayRead, bool) {
	k := evKobo(money)
	what = strings.Trim(evToday.ReplaceAllString(" "+what, ""), " ,.")
	if len(what) > 4 && strings.EqualFold(what[:4], "for ") {
		what = strings.TrimSpace(what[4:]) // "paid 1,500 for transport": on transport
	}
	if k < 5000 || what == "" || evStillIs.MatchString(what) {
		return everydayRead{}, false
	}
	return everydayRead{Say: "spent " + evFigure(k) + " on " + what, Kind: "at_once", Action: "money.spent", Tap: tap}, true
}

// evStillIs ends what is said of a price, not of money spent ("transport to
// Lagos is 5k").
var evStillIs = regexp.MustCompile(`(?i)\b(?:is|are|be|now|about)$`)

func evCash(way, money, why string, tap bool) (everydayRead, bool) {
	k := evKobo(money)
	if k < 5000 {
		return everydayRead{}, false
	}
	say := "cash " + way + " " + evFigure(k)
	if why = strings.TrimSpace(why); why != "" {
		say += " " + why
	}
	return everydayRead{Say: say, Kind: "at_once", Action: "money.cash", Tap: tap}, true
}

// everydayShape is a whole sentence known by its shape.
type everydayShape struct {
	re *regexp.Regexp
	// asks: it is a question, or asks for something to be shown or sent;
	// what everydayNot refuses does not matter to it.
	asks bool
	to   func(m []string, w everydayWorld) (everydayRead, bool)
}

func evRe(s string) *regexp.Regexp { return regexp.MustCompile(`(?i)^(?:` + s + `)$`) }

// evSays is a shape that always means the same command, $1… its words.
func evSays(re, say, kind, action string) everydayShape {
	r := evRe(re)
	return everydayShape{re: r, asks: true, to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		out := say
		for i := len(m) - 1; i > 0; i-- {
			out = strings.ReplaceAll(out, "$"+strconv.Itoa(i), strings.TrimSpace(m[i]))
		}
		return everydayRead{Say: strings.Join(strings.Fields(out), " "), Kind: kind, Action: action}, true
	}}
}

// evNotWho are words that are no one's name where a customer's stands.
var evNotWho = regexp.MustCompile(`(?i)^(?:i|we|me|us|you|he|she|e|they|dem|them|it|who|him|her|that|this|the\s.*|my\s+(?:supplier|suppliers|staff|boy|girl)s?|everybody|everyone|all|people|customers?|a\s.*|one\s.*|some.*|any.*|nobody|how\s.*|what\s.*|has\s.*|did\s.*|if\s.*)$`)

func evWho(name string) (string, bool) {
	name = strings.Trim(strings.TrimSpace(name), " ,.")
	for _, w := range []string{" has", " have", " don", " just", " finally", " still"} {
		if len(name) > len(w) && strings.EqualFold(name[len(name)-len(w):], w) {
			name = name[:len(name)-len(w)]
		}
	}
	return name, name != "" && !evNotWho.MatchString(name) && !evUs.MatchString(name) && len(strings.Fields(name)) <= 4
}

// evCapital starts a name, as heard.
var evCapital = regexp.MustCompile(`^\p{Lu}`)

// evUs is the business itself in what should be a name ("VAT do I").
var evUs = regexp.MustCompile(`(?i)\b(?:i|we|me|us)\b`)

var everydayShapes = []everydayShape{
	// --- money spent ---
	// "I bought fuel 5k", "bought fuel for the gen, 5k cash", "I buy fuel
	// 5k". What is counted in comes in by stock's words, not as spending.
	{re: evRe(`(?:(?:` + evMe + `)?bought|` + evMe + `buy)\s+(.{2,60}?)[\s,]+(?:(?:for|at|na|it\s+(?:was|cost))\s+)?` + evMoney + evHow), to: func(m []string, w everydayWorld) (everydayRead, bool) {
		if _, goods := stock.ParseBought(m[1] + " at " + strings.ReplaceAll(m[2], " ", "")); goods || evGoods(m[1], w) {
			return everydayRead{}, false
		}
		return evSpent(m[2], m[1], false)
	}},
	// "bought 5k fuel", "I buy 5k worth of fuel".
	{re: evRe(`(?:(?:` + evMe + `)?bought|` + evMe + `buy)\s+(₦?\d[\d,]*(?:\.\d+)?\s?k|₦\d[\d,.]*|\d{1,3}(?:,\d{3})+)(?:\s+naira)?(?:\s+worth)?(?:\s+of)?\s+(.{2,60}?)` + evHow), to: func(m []string, w everydayWorld) (everydayRead, bool) {
		if evGoods(m[2], w) {
			return everydayRead{}, false
		}
		return evSpent(m[1], m[2], false)
	}},
	// "I paid the electrician 15k", "paid shop rent 250,000", "I gave the
	// driver 3k", "paid for transport 2k".
	{re: evRe(`(?:(?:` + evMe + `)?(?:paid|settled|gave)|` + evMe + `(?:pay|give|dash))[\s,]+(?:for\s+)?((?:the\s+|my\s+|our\s+|one\s+)?` + evWorker + `|` + evCost + `)[\s,]+(?:him\s+|her\s+|them\s+)?` + evMoney + `(?:\s+(?:for|to)\s+(.{2,60}?))?` + evHow), to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		return evSpent(m[2], evFor(m[1], m[3]), false)
	}},
	// "paid 15k to the electrician", "I gave 3k to the driver for fuel".
	{re: evRe(`(?:(?:` + evMe + `)?(?:paid|gave)|` + evMe + `(?:pay|give))\s+` + evMoney + `\s+(?:to\s+)?((?:the\s+|my\s+|our\s+)?` + evWorker + `)(?:\s+(?:for|to)\s+(.{2,60}?))?` + evHow), to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		return evSpent(m[1], evFor(m[2], m[3]), false)
	}},
	// "we used 5,000 for diesel", "I use 5k buy fuel", "I take 5k buy fuel".
	{re: evRe(evMe + `?(?:used|use|spent|spend|took|take|carry|carried)\s+` + evMoney + `\s+(?:for|on|(?:take\s+)?buy|to\s+buy|buying)\s+(.{2,60}?)` + evHow), to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		return evSpent(m[1], m[2], false)
	}},
	{re: evRe(`(?:used|use|spent)\s+` + evMoney + `\s+(?:for|to\s+buy|buying)\s+(.{2,60}?)` + evHow), to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		return evSpent(m[1], m[2], false)
	}},
	// "I buy fuel for gen": how much is asked.
	{re: evRe(`(?:(?:` + evMe + `)?bought|` + evMe + `(?:buy|paid\s+for|pay\s+for))\s+(` + evCost + `)`), to: func(m []string, w everydayWorld) (everydayRead, bool) {
		if evGoods(m[1], w) {
			return everydayRead{}, false
		}
		return everydayRead{Say: "spent on " + strings.TrimSpace(evToday.ReplaceAllString(m[1], "")), Action: "money.spent"}, true
	}},
	// "fuel cost me 5k", "transport took 2,000".
	{re: evRe(`(` + evCost + `)\s+(?:cost(?:\s+(?:me|us))?|took|na|was)\s+` + evMoney), to: func(m []string, w everydayWorld) (everydayRead, bool) {
		if evGoods(m[1], w) {
			return everydayRead{}, false
		}
		return evSpent(m[2], m[1], true)
	}},
	// "transport 2,000", "2k transport": no word says it was spent, so it
	// is shown first when said.
	{re: evRe(`(` + evCost + `)[\s,:]+` + evMoney + evHow), to: func(m []string, w everydayWorld) (everydayRead, bool) {
		if evGoods(m[1], w) {
			return everydayRead{}, false
		}
		return evSpent(m[2], m[1], true)
	}},
	{re: evRe(evMoney + `\s+(?:for\s+)?(` + evCost + `)`), to: func(m []string, w everydayWorld) (everydayRead, bool) {
		if evGoods(m[2], w) {
			return everydayRead{}, false
		}
		return evSpent(m[1], m[2], true)
	}},

	// --- cash and the bank ---
	// "I took 200,000 to the bank", "banked 200k", "bank 200,000 from the
	// till".
	{re: evRe(`(?:` + evMe + `)?(?:(?:took|take|carried|carry|put|deposited|deposit|paid|moved)\s+` + evMoney + `\s+(?:(?:from\s+the\s+(?:till|drawer|shop)\s+)?(?:to|in|into|inside|for)\s+(?:the\s+|my\s+)?bank)|(?:banked|bank|deposited|deposit)\s+` + evMoney + `(?:\s+from\s+the\s+(?:till|drawer|shop|box))?)`), to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		return evCash("out", m[1]+m[2], "for bank deposit", !evDone.MatchString(m[0]))
	}},
	// "I took 10,000 from the till [for …]", "I comot 5k from drawer".
	{re: evRe(`(?:(?:` + evMe + `)?(?:took|removed|withdrew)|` + evMe + `(?:take|remove|comot|carry))\s+` + evMoney + `(?:\s+cash)?\s+(?:out\s+)?(?:of|from)\s+(?:the\s+|my\s+)?(?:till|drawer|cash\s*box|box|shop\s+money|shop)(?:[\s,]+(?:for|to|na\s+for)\s+(.{2,60}?))?`), to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		why := "from the till"
		if m[2] != "" {
			why = "for " + m[2]
		}
		return evCash("out", m[1], why, false)
	}},
	// "I put 20k in the till for change".
	{re: evRe(`(?:` + evMe + `)(?:put|added|add|dropped|drop)\s+` + evMoney + `\s+(?:in|into|inside|for|to)\s+(?:the\s+|my\s+)?(?:till|drawer|cash\s*box|box)(?:\s+(?:for|as)\s+(.{2,60}?))?`), to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		why := "till"
		if m[2] != "" {
			why = "for " + m[2]
		}
		return evCash("in", m[1], why, false)
	}},

	// --- sold ---
	// "Sold 2 bags of rice to Bisi for 90,000. She paid by transfer."
	{re: evRe(`((?:` + evMe + `)?(?:sold|sell)\s+.{3,120}?)[\s,.;]+(?:and\s+)?(?:he|she|they|e|dem)\s+(?:(?:has|have|don|just)\s+)?(?:paid|pay)\s+(?:me\s+)?(?:(?:by|with|in|via|through)\s+)?(cash|transfer|pos)`), to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		return everydayRead{Say: evToWhom.ReplaceAllString(m[1], "$1$2") + " " + strings.ToLower(m[2]), Kind: "at_once", Action: "sales.sell"}, true
	}},
	// "sold half bag of rice 23,000": half of one is not counted off.
	{re: evRe(`(?:` + evMe + `)?(?:sold|sell)\s+(half\s+(?:a\s+)?(?:of\s+a\s+)?[\p{L}]+(?:\s+of)?\s+[\p{L} ]{2,40}?)\s+(?:(?:for|at)\s+)?` + evMoney + evHow), to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		if evKobo(m[2]) < 5000 {
			return everydayRead{}, false
		}
		return everydayRead{Say: strings.TrimSpace("sold " + m[1] + " " + evFigure(evKobo(m[2])) + " " + strings.ToLower(m[3])), Kind: "at_once", Action: "sales.sell", Tap: true}, true
	}},

	// --- stock gone ---
	// "indomie don finish, only one carton remain": what is left is counted.
	{re: evRe(`(.{2,40}?)\s+(?:is|are|has|have|don|dey)?\s*(?:almost\s+|nearly\s+)?(?:finished|finish|sold\s+out|exhausted)(?:\s+o+)?[\s,.;]+(?:but\s+|e\s+)?(?:remain\s+|(?:it's|na)\s+)?(?:only|just)\s+(\d{1,4}|an?|one)\s+(?:(\p{L}+)\s+)?(?:(?:is|are|dey|don)\s+)?(?:remain(?:s|ing)?|left)`), to: func(m []string, w everydayWorld) (everydayRead, bool) {
		name, n := evThing(m[1]), m[2]
		if name == "" || w.has == nil || !w.has(name) {
			return everydayRead{}, false
		}
		if n[0] > '9' {
			n = "1"
		}
		if evIsUnit(m[3]) {
			n += " " + m[3]
		}
		return everydayRead{Say: "count " + name + " " + n, Kind: "at_once", Action: "stock.count", Tap: true}, true
	}},
	// "rice is finished", "indomie don finish", "we have run out of rice".
	{re: evRe(`(.{2,40}?)\s+(?:is|are|has|have|don|dey)?\s*(?:finished|finish|sold\s+out|exhausted)(?:\s+(?:for|from)\s+(?:the\s+)?(?:shop|store|shelf))?|(?:` + evMe + `)?(?:run|ran)\s+out\s+of\s+(.{2,40}?)|(?:we\s+are\s+|we're\s+)?out\s+of\s+(.{2,40}?)|no\s+more\s+(.{2,40}?)(?:\s+(?:left|again|for\s+shop))?`), to: func(m []string, w everydayWorld) (everydayRead, bool) {
		name := evThing(m[1] + m[2] + m[3] + m[4])
		if name == "" || w.has == nil || !w.has(name) {
			return everydayRead{}, false
		}
		return everydayRead{Say: "count " + name + " 0", Kind: "at_once", Action: "stock.count", Tap: true}, true
	}},
	// "rat ate one bag of rice", "rain spoil 2 bags of rice", "they stole
	// 1 carton indomie".
	{re: evRe(`((?:the\s+)?(?:rats?|mouse|mice|rain|water|fire|goats?|fowls?|chickens?|ants?|weevils?|insects?|children|(?:they|dem|someone|somebody|thief|thieves|armed\s+robbers)))\s+(?:(?:has|have|don|just)\s+)*(ate|eat|chop|spoil|spoilt|spoiled|destroyed|destroy|damaged|damage|soaked|soak|wet|burnt|burn|stole|steal|tore|tear|carry|broke|break)\s+(\d[\d,]*|an?|one)\s+(.{2,50}?)(?:\s+(?:from|in|inside)\s+(?:the\s+)?(?:shop|store|front|shelf|warehouse))?`), to: func(m []string, w everydayWorld) (everydayRead, bool) {
		return evGone(m[3], m[4], evLossWhy(m[1], m[2]), w)
	}},

	// --- goods in ---
	// "we received 20 cartons of indomie from the supplier": which one is
	// not said, so they are goods in.
	{re: evRe(`((?:` + evMe + `)?(?:received|got|get|collected|bought)\s+\d[\d,]*\s+.{2,60}?)\s+from\s+(?:the|my|our|a)\s+(?:supplier|distributor|wholesaler|dealer|company|market|depot)(\s+(?:at|for)\s+.+)?`), to: func(m []string, w everydayWorld) (everydayRead, bool) {
		at := evQty.FindStringIndex(m[1])
		if at == nil {
			return everydayRead{}, false
		}
		return everydayRead{Say: "add " + m[1][at[0]:] + m[2], Kind: "at_once", Action: "stock.add"}, true
	}},

	// --- who owes, and who paid ---
	// "Papa Nkechi dey owe me 8k", "Bisi still owes us 5,000 for rice".
	{re: evRe(`(.{2,40}?)\s+(?:(?:is|are|dey|still|also|now)\s+)*(?:owes?|owing)\s+(?:(?:me|us|the\s+shop)\s+)?` + evMoney + `(?:\s+for\s+(.{2,60}?))?`), to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		who, ok := evWho(m[1])
		k := evKobo(m[2])
		if !ok || k < 5000 || !evCapital.MatchString(who) {
			return everydayRead{}, false
		}
		say := who + " owes " + evFigure(k)
		if m[3] != "" {
			say += " for " + m[3]
		}
		return everydayRead{Say: say, Kind: "at_once", Action: "owe.add"}, true
	}},
	evSays(`(?:who|wey)(?:\s+and\s+who)?\s+(?:(?:is|are|dey|don|still|all)\s+)*(?:owes?|owing|owe)\s+(?:me|us|the\s+shop)(?:\s+(?:money|now|my\s+money))?|(?:show\s+(?:me\s+)?)?(?:the\s+)?(?:list\s+of\s+)?(?:people|customers|everybody|everyone|those)\s+(?:(?:who|that|wey)\s+)?(?:(?:is|are|dey|still)\s+)*(?:owe|owes|owing)(?:\s+(?:me|us))?(?:\s+money)?|(?:show\s+(?:me\s+)?)?my\s+debtors|who\s+(?:never|no|has\s+not|hasn't|have\s+not|haven't|still\s+never)\s+(?:pay|paid)(?:\s+(?:me|us|yet))*`,
		"who owes me", "read", "owe.list"),
	evSays(`(?:what(?:'s|\s+is)?|how\s+much(?:\s+is)?|show\s+me)\s+(?:the\s+)?(?:total\s+)?(?:(?:that|wey)\s+)?(?:(?:all\s+)?(?:my\s+)?(?:customers|people|everybody|everyone|dem|they))\s+(?:(?:is|are|dey|still)\s+)*(?:owe|owes|owing)(?:\s+(?:me|us|the\s+shop))?`, "who owes me", "read", "owe.list"),
	{re: evRe(`(?:how\s+much|what|wetin)\s+(?:(?:is|does|do)\s+)?(.{2,40}?)\s+(?:(?:is|dey|still)\s+)*(?:owe|owes|owing)(?:\s+(?:me|us))?|(.{2,40}?)\s+(?:is|dey)\s+(?:owe|owing)(?:\s+(?:me|us))?\s+how\s+much|(?:has|did)\s+(.{2,40}?)\s+(?:paid|pay)(?:\s+(?:me|us|(?:her|his|their|the|my)\s+(?:invoice|money|debt|balance)))?(?:\s+(?:yet|now|or\s+not|yet\s+or\s+not))?|(.{2,40}?)\s+don\s+(?:pay|paid)(?:\s+(?:me|us|(?:her|his|their|the|my)\s+(?:invoice|money|debt|balance)))?(?:\s+(?:yet|now))?\?`), asks: true, to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		who, ok := evWho(m[1] + m[2] + m[3] + m[4])
		return everydayRead{Say: "how much does " + who + " owe", Kind: "read", Action: "owe.list"}, ok
	}},
	// "remind Bisi", of one who owes: a member of the team is not reminded so.
	{re: evRe(`(?:please\s+)?remind\s+(\p{L}[\p{L}' -]{1,40})`), asks: true, to: func(m []string, w everydayWorld) (everydayRead, bool) {
		if w.owing == nil {
			return everydayRead{}, false
		}
		for _, n := range w.owing() {
			if strings.EqualFold(n, strings.TrimSpace(m[1])) {
				return everydayRead{Say: "remind " + n + " to pay", Kind: "held", Action: "owe.send"}, true
			}
		}
		return everydayRead{}, false
	}},
	// Something new to count: it is asked whether it is sold. "add product X
	// 3,000" is the shop page's own command, and its number a price.
	{re: evRe(`(?:(?:please\s+)?add\s+(?:a\s+)?new\s+(?:item|stock|goods|thing)s?[\s,:]+|(?:(?:i|we)\s+(?:want|wan|need)\s+(?:to\s+)?(?:start\s+)?(?:count(?:ing)?|track(?:ing)?)|(?:start|begin)\s+(?:count|track)ing)\s+)(?:called\s+|named\s+)?(\p{L}[\p{L}' -]{1,40}?)[\s,]+([1-9]\d{0,2}(?:,?\d{3})?)(?:\s+(\p{L}{2,20}))?`), asks: true, to: func(m []string, w everydayWorld) (everydayRead, bool) {
		name := evThing(m[1])
		if name == "" || w.has == nil || w.has(name) || m[3] != "" && !evIsUnit(m[3]) {
			return everydayRead{}, false
		}
		say := "add " + m[2] + " " + name
		if m[3] != "" {
			say = "add " + m[2] + " " + m[3] + " of " + name
		}
		return everydayRead{Say: say, Kind: "waiting", Action: "stock.new", Tap: true}, true
	}},
	{re: evRe(`remind\s+(.{2,40}?)\s+(?:to\s+(?:pay|bring)(?:\s+(?:me|us|up|(?:her|his|their|my|our|the)\s+(?:money|debt|balance)))*|(?:about|of)\s+(?:her|his|their|my|our|the)\s+(?:money|debt|payment|balance|invoice))`), asks: true, to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		if evAll.MatchString(m[1]) {
			return everydayRead{Say: evRemindAll, Kind: "held", Action: "owe.send"}, true
		}
		who, ok := evWho(m[1])
		return everydayRead{Say: "remind " + who + " to pay", Kind: "held", Action: "owe.send"}, ok
	}},
	{re: evRe(`(?:remind|send\s+(?:a\s+)?reminders?\s+to|message)\s+(?:all\s+)?(?:everybody|everyone|all|people|customers|my\s+(?:customers|debtors)|the\s+(?:customers|people|debtors)|those|debtors)(?:\s+(?:(?:(?:who|that|wey)\s+)?(?:(?:is|are|dey|still)\s+)*(?:owe|owes|owing)(?:\s+(?:me|us))?(?:\s+(?:money|to\s+pay))?|to\s+pay(?:\s+(?:me|us))?))?`), asks: true, to: func([]string, everydayWorld) (everydayRead, bool) {
		return everydayRead{Say: evRemindAll, Kind: "held", Action: "owe.send"}, true
	}},
	{re: evRe(`(?:send|show|give)\s+(.{2,40}?)\s+(?:(?:her|his|their|a|the)\s+)(?:account\s+statement|statement(?:\s+of\s+account)?|account|debt|what\s+(?:she|he|they)\s+owes?)`), asks: true, to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		who, ok := evWho(m[1])
		return everydayRead{Say: "send " + who + " their balance", Kind: "held", Action: "owe.send"}, ok
	}},
	// "Bisi has paid everything", "Bisi don clear her debt, cash".
	{re: evRe(`(.{2,40}?)\s+(?:(?:has|have|don|just|finally)\s+)*(?:paid|pay|cleared|clear|settled|settle|finished|finish)\s+(?:(?:paying|pay|me|us)\s+)*(?:everything|all(?:\s+(?:of\s+it|(?:her|his|their|the|my)\s+(?:money|debt)|she\s+owes?|he\s+owes?|they\s+owe))?|(?:her|his|their|the|my)\s+(?:whole\s+|full\s+)?(?:debts?|money|balance)|in\s+full)` + evHow), to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		who, ok := evWho(m[1])
		how := strings.ToLower(m[2])
		if how == "pos" {
			how = "" // asked: how, and into which account
		}
		return everydayRead{Say: strings.TrimSpace(who + " paid all they owe " + how), Kind: "at_once", Action: "owe.paid"}, ok
	}},

	// "Bisi paid her invoice by transfer".
	{re: evRe(`(.{2,40}?)\s+(?:(?:has|have|don|just|finally)\s+)*(?:paid|pay|settled|settle|cleared|clear)\s+(?:me\s+)?(?:for\s+)?(?:(?:her|his|their|the|my)\s+)invoice` + evHow), to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		who, ok := evWho(m[1])
		how := strings.ToLower(m[2])
		if how == "pos" {
			how = ""
		}
		return everydayRead{Say: strings.TrimSpace(who + " paid the invoice " + how), Kind: "at_once", Action: "owe.paid"}, ok
	}},

	// --- invoices ---
	evSays(`(?:show\s+(?:me\s+)?|list\s+|see\s+|check\s+)?(?:(?:the|my|our|all)\s+)*(?:unpaid|open|late|overdue|due|pending)\s+(?:the\s+)?invoices?|(?:show\s+(?:me\s+)?|list\s+)?(?:(?:the|my|our|all)\s+)*invoices?\s+(?:(?:that|which|wey)\s+)?(?:(?:is|are|have|has|dey|still)\s+)*(?:not\s+(?:been\s+)?paid|unpaid|never\s+pay|overdue|due|late)|(?:how\s+many|which|any|what|wetin)\s+invoices?\s+(?:(?:is|are|have|has|dey|still|remain|that)\s+)*(?:not\s+(?:been\s+)?paid|unpaid|never\s+(?:pay|paid)|overdue|due|late|pending|left|remain(?:ing)?)(?:\s+(?:yet|now))?`,
		"unpaid invoices", "read", "money.invoices"),
	// "create an invoice for Bisi for 20,000 for catering".
	{re: evRe(`(?:(?:create|make|raise|prepare|write|do|draft|send|generate|issue)\s+(?:me\s+)?(?:an?\s+|the\s+)?)?invoice\s+(?:for|to)\s+(.{2,40}?)[\s,]+(?:(?:for|of|at)\s+)?` + evMoney + `(?:[\s,]+(?:for|of|being)\s+(.{2,80}?))?`), asks: true, to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		who, ok := evWho(m[1])
		k := evKobo(m[2])
		if !ok || k < 5000 || strings.ContainsAny(who, "0123456789") {
			return everydayRead{}, false
		}
		say := "invoice " + who + " " + evFigure(k)
		if m[3] != "" {
			say += " for " + m[3]
		}
		return everydayRead{Say: say, Kind: "held", Action: "money.invoice"}, true
	}},

	// --- sales, asked ---
	// How many of one thing sold: what sold, each with how many; never the
	// day's takings as though that was asked.
	{re: evRe(`how\s+many\s+(.{2,40}?)\s+(?:(?:did|have|has|do)\s+)?(?:i|we)\s+(?:(?:don|have)\s+)?(?:sell|sold)` + evWhen), asks: true, to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		return everydayRead{Say: strings.TrimSpace("what sold " + strings.Join(m[2:], "")), Kind: "read", Action: "sales.today"}, true
	}},
	{re: evRe(`how\s+many\s+(.{2,40}?)\s+(?:still\s+)?dey(?:\s+(?:for\s+|inside\s+)?(?:ground|shop|store|shelf))?(?:\s+now)?`), asks: true, to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		return everydayRead{Say: "how many " + evThing(m[1]), Kind: "read", Action: "stock.one"}, true
	}},
	evSays(`(?:did|has|don)\s+\p{L}[\p{L}'-]*(?:\s+\p{L}[\p{L}'-]*)?\s+(?:don\s+)?(?:pay|paid)(?:\s+(?:me|us))?\s+(today|yesterday|this\s+week|this\s+month)`, "who paid $1", "read", "money.week"),
	evSays(`(?:who|which\s+(?:customers?|people|orders?))\s+(?:(?:has|have|is|are|still)\s+)*(?:not|never|hasn't|haven't|yet\s+to)\s+(?:yet\s+)?(?:been\s+)?(?:paid?|pay)\s+(?:for\s+)?(?:their|his|her|the|an?|dem)?\s*orders?(?:\s+yet)?|(?:which\s+)?(?:unpaid|not\s+paid)\s+orders?|which\s+orders?\s+(?:is|are|have|has)\s+(?:not|never)\s+(?:been\s+)?paid(?:\s+for)?(?:\s+yet)?`, "orders", "read", "orders.open"),
	evSays(`(?:what|wetin)\s+(?:did\s+|do\s+|have\s+)?(?:i|we)\s+(?:don\s+)?(?:sell|sold)`+evWhen, "what sold $1", "read", "sales.today"),
	evSays(`(?:what|which\s+(?:one|item|product|goods|thing)s?|wetin)\s+(?:(?:is|are|has|have|dey|did|don|that)\s+)*(?:sell(?:s|ing)?|sold|move|moves|moving|go|going)\s+(?:the\s+)?(?:most|best|pass|well(?:\s+pass)?|fast(?:est)?|more)`+evWhen+`|(?:what(?:'s|\s+is|\s+are)\s+|show\s+(?:me\s+)?)?(?:my|our|the)?\s*(?:best|top|fast(?:est)?)[\s-]+(?:sell(?:er|ers|ing)|moving|products?|items?)(?:\s+(?:products?|items?|goods|things?))?`+evWhen,
		"best sellers $1 $2", "read", "sales.week"),
	evSays(`(?:give\s+me\s+)?(?:a\s+|the\s+)?(?:quick\s+)?(?:summary|total\s+sales|total|sales)\s+(?:of|for)?\s*`+`(today|yesterday|this\s+week|last\s+week|this\s+month)`, "sales $1", "read", "sales.today"),

	evSays(`(?:(?:show\s+me|what(?:'s|\s+(?:is|are|were)))\s+)?(today|yesterday)'?s\s+sales?`, "what sold $1", "read", "sales.today"),
	// What one person sold: never the whole shop's sales as though theirs.
	{re: evRe(`(?:what|wetin|how\s+much(?:\s+(?:goods|stock))?)\s+(?:(?:did|has|have|does|don)\s+)?(.{2,40}?)\s+(?:(?:don|has|have)\s+)?(?:sell|sold)` + evWhen), asks: true, to: evSoldBy},
	{re: evRe(`(?:(?:show|give)\s+me\s+|what\s+(?:is|are|were)\s+|what's\s+|how\s+much\s+(?:is|are|were)\s+)?(\p{L}[\p{L}-]{1,30}(?:\s+\p{L}[\p{L}-]{1,30})?)'s\s+sales?` + evWhen), asks: true, to: evSoldBy},
	evSays(`(?:who|which\s+(?:staff|person|one\s+of\s+(?:my|our|the)\s+(?:staff|boys|girls)))\s+(?:don\s+)?(?:sell|sells|sold|dey\s+sell)(?:\s+(?:the\s+)?(?:most|pass|best|more|what|wetin))?`+evWhen, "who sold: $1", "read", "sales.today"),

	// --- money, asked ---
	evSays(`how\s+much(?:\s+(?:money|cash))?\s+(?:(?:has|have|did|do|don)\s+)*(?:(?:i|we)\s+)?(?:(?:don|has|have)\s+)?(?:come|came|comes|enter|entered|collect|collected|receive|received|get|got)(?:\s+(?:in|inside|money))?(?:\s+(?:by|in|with|via|through|as)\s+(cash|transfer|pos))?`+evWhen, "money in $2 $1", "read", "money.week"),
	evSays(`(?:money|what)\s+(?:(?:that|wey)\s+)?(?:came\s+in|come\s+in|enter|entered|received)`+evWhen, "money in $1", "read", "money.week"),
	evSays(`(?:who|which\s+(?:customers?|people))\s+(?:(?:has|have|don|all)\s+)*(?:paid|pay)(?:\s+(?:me|us|money))?`+evWhen, "who paid $1", "read", "money.week"),
	evSays(`(?:what(?:'s|\s+is)\s+|show\s+me\s+|check\s+|tell\s+me\s+)?(?:my|our|the)\s+(?:account\s+|bank\s+|wallet\s+)?balance|(?:what(?:'s|\s+is)\s+|how\s+much\s+(?:money\s+)?(?:is\s+|dey\s+|(?:do\s+)?(?:i|we)\s+(?:have|get)\s+)(?:left\s+)?)in(?:side)?\s+(?:my|our|the)\s+(?:account|bank|wallet)|how\s+much\s+dey\s+(?:my|our)\s+(?:account|bank|wallet)`,
		"my balance", "read", "money.week"),
	evSays(`(?:how\s+much\s+(?:cash|money)\s+(?:(?:is|dey|should\s+be|do\s+(?:i|we)\s+have|(?:i|we)\s+get)\s+)?(?:in|inside)\s+(?:the\s+|my\s+)?(?:till|drawer|cash\s*box|box)|(?:how\s+much\s+|what(?:'s|\s+is)\s+)(?:is\s+)?(?:in|inside)\s+(?:the\s+|my\s+)?(?:till|drawer|cash\s*box))(?:\s+(?:right\s+)?now|\s+today)?`, "cash in the till", "read", "money.week"),
	evSays(`(?:what|wetin)\s+(?:did\s+|do\s+|have\s+)?(?:i|we)\s+(?:don\s+)?(?:spend|spent)\s+(?:the\s+)?(?:most|pass|more)(?:\s+(?:money\s+)?on)?`+evWhen+`|(?:what|where)\s+(?:is\s+|did\s+)?(?:my|our|the|most\s+of\s+my)\s+(?:biggest\s+(?:spending|expenses?)|money\s+(?:go|going|went))(?:\s+to)?`+evWhen+
		`|(?:(?:show\s+me|what(?:'s|\s+is|\s+are|\s+was|\s+were))\s+)?(?:(?:my|our|the)\s+)?(?:biggest|highest|top|main|largest)\s+(?:spendings?|expenses?|costs?)`+evWhen+
		`|(?:what|wetin)\s+(?:are|am|is)?\s*(?:i|we)\s+(?:dey\s+)?(?:spend|spending)\s+(?:the\s+)?(?:most\s+)?(?:money\s+)?on(?:\s+(?:the\s+)?most)?`+evWhen+
		`|(?:what|wetin)\s+(?:is|dey)\s+(?:chop(?:ping)?|eat(?:ing)?|finish(?:ing)?)\s+(?:my|our)\s+money(?:\s+(?:pass|most|the\s+most))?`+evWhen, "what did i spend $1 $2 $3 $4 $5", "read", "money.week"),
	{re: evRe(`(?:how\s+much|what|wetin)\s+(?:(?:did|have|has|don)\s+)*(?:i|we)\s+(?:(?:don|have)\s+)?(?:spend|spent|use|used|pay|paid)\s+(?:on|for)\s+(.{2,40}?)` + evWhen), asks: true, to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		return everydayRead{Say: strings.TrimSpace("spent on " + m[1] + ": " + m[2]), Kind: "read", Action: "money.week"}, true
	}},
	evSays(`(?:send|give|show|get)\s+(?:me\s+)?(?:my|our|the)\s+(?:account\s+|bank\s+)?statement(?:\s+(?:for|of)\s+(.{3,20}?))?|(?:i\s+(?:need|want)\s+)?my\s+statement(?:\s+(?:for|of)\s+(.{3,20}?))?`, "my statement for $1 $2", "read", "money.week"),

	// --- a price ---
	{re: evRe(`(?:how\s+much|what(?:'s|\s+is)\s+the\s+price|(?:the\s+)?price\s+(?:of|for))\s+(?:(?:is|are|for|of|na|be|do\s+(?:i|we)\s+sell|(?:i|we)\s+dey\s+sell)\s+)*(?:an?\s+|one\s+|1\s+|the\s+|our\s+|my\s+)?(.{2,40}?)(?:\s+(?:again|now|dey\s+go))?`), asks: true, to: func(m []string, w everydayWorld) (everydayRead, bool) {
		name := evThing(m[1])
		if name == "" || notAnItem.MatchString(m[1]) || w.has == nil || !w.has(name) {
			return everydayRead{}, false
		}
		return everydayRead{Say: "how much is " + name, Kind: "read", Action: "stock.one"}, true
	}},

	// --- pay, bills ---
	// "transfer 5,000 naira to Bisi": the amount alone.
	{re: evRe(`(?:send|transfer|pay)\s+(₦?\d[\d,]*(?:\.\d+)?\s?k?)\s+naira\s+to\s+(.{2,80})`), asks: true, to: func(m []string, _ everydayWorld) (everydayRead, bool) {
		k := evKobo(m[1])
		return everydayRead{Say: "send " + evFigure(k) + " to " + m[2], Kind: "pay", Action: "pay.person"}, k > 0
	}},
	// "pay payroll now" is a command of its own: it pays before the day.
	evSays(`(?:pay|do|run|process|let's\s+(?:do|pay))\s+(?:(?:the|my|our|staff|this\s+month's)\s+)*(?:(?:salaries|salary|wages)(?:\s+(?:for\s+)?(?:this\s+month|now|today))?|payroll(?:\s+(?:for\s+)?this\s+month)?)`, "payroll", "read", "pay.payroll"),
}

// evRemindAll is the chat's command that reminds everyone who owes.
const evRemindAll = "remind everyone who owes me"

var (
	evAll = regexp.MustCompile(`(?i)^(?:all\s+)?(?:everybody|everyone|all|all\s+of\s+them|people|(?:all\s+)?(?:my\s+|the\s+)?(?:customers|debtors)|them)(?:\s+(?:who|that|wey|owing).*)?$`)
	// evToWhom is who a sale paid for was to, which a sale does not keep.
	evToWhom = regexp.MustCompile(`(?i)^(.+?)\s+to\s+[\p{L}][\p{L}' ]{1,40}?(\s+(?:for|at)\s+₦?\d.*)?$`)
	evQty    = regexp.MustCompile(`\d[\d,]*`)
	evDone   = regexp.MustCompile(`(?i)\b(?:took|carried|put|deposited|paid|moved|banked)\b`)
)

// evNaira is a figure with its money's name, which a sale's words do not
// take.
var evNaira = regexp.MustCompile(`(?i)(\d[\d,]*)\s+naira\b`)

// evThing is a thing's name without its unit: "a bag of rice" is rice.
func evThing(s string) string {
	s = strings.TrimSpace(s)
	for _, lead := range []string{"a ", "an ", "one ", "the ", "some ", "my ", "our ", "all ", "all the "} {
		if len(s) > len(lead) && strings.EqualFold(s[:len(lead)], lead) {
			s = strings.TrimSpace(s[len(lead):])
		}
	}
	f := strings.Fields(s)
	if len(f) > 1 && evIsUnit(f[0]) {
		f = f[1:]
		if len(f) > 1 && strings.EqualFold(f[0], "of") {
			f = f[1:]
		}
	}
	return strings.Trim(strings.Join(f, " "), " ,.")
}

// evGoods reports whether words name a thing the shop stocks, with or
// without how many: bought, it comes in as stock.
func evGoods(s string, w everydayWorld) bool {
	if evFromWho.MatchString(s) {
		return true // "bought from Dangote": a supplier's to settle, not what was bought
	}
	name := evThing(strings.TrimSpace(evQty.ReplaceAllString(s, "")))
	return name != "" && w.has != nil && w.has(name)
}

// evFromWho names who it was bought from, where what was bought belongs.
var evFromWho = regexp.MustCompile(`(?i)(?:^|\s)from\s+\S`)

// evFor is who was paid, with what for.
func evFor(who, what string) string {
	if what = strings.TrimSpace(what); what != "" {
		return what + " (" + strings.TrimSpace(who) + ")"
	}
	return who
}

// evLossWhy is why stock is gone, as its count's note.
func evLossWhy(who, did string) string {
	did = strings.ToLower(did)
	switch did {
	case "eat", "chop", "ate":
		did = "ate it"
	case "spoil", "spoilt", "spoiled":
		did = "spoilt it"
	case "destroy", "destroyed":
		did = "destroyed it"
	case "steal", "stole", "carry":
		return "stolen"
	default:
		did = "damaged it"
	}
	return "lost: " + strings.ToLower(who) + " " + did
}

// evGone is some of a thing stocked taken off, and why.
func evGone(n, what, why string, w everydayWorld) (everydayRead, bool) {
	name := evThing(what)
	if name == "" || w.has == nil || !w.has(name) {
		return everydayRead{}, false
	}
	if !evQty.MatchString(n) {
		n = "1"
	}
	unit := ""
	if f := strings.Fields(what); len(f) > 1 && evIsUnit(f[0]) {
		unit = " " + f[0]
	}
	return everydayRead{Say: "adjust " + name + " -" + strings.ReplaceAll(n, ",", "") + unit + " " + why, Kind: "at_once", Action: "stock.adjust"}, true
}

// evPartSale is a sale told with what was paid of it, or is left: "sold 2
// bags for 90,000, she paid 40,000", "… he has not paid".
var evPartSale = regexp.MustCompile(`(?i)\bsold\b.*\d.*\b(?:paid|pay|dropped|collected|balance|remain(?:s|ing)?|owing|owes|left)\b`)

// everyday reads a whole sentence said in people's own words as the
// chat's command; false for any it does not know the whole of, which are
// read as they always were.
func everyday(text string, w everydayWorld) (everydayRead, bool) {
	t := everydayTidy(text)
	if t == "" || len(t) > 300 || strings.ContainsAny(t, "@/") {
		return everydayRead{}, false
	}
	asks, not := everydayAsks(t), everydayNot.MatchString(t)
	if !asks && evPartSale.MatchString(t) && !creditPaidRe.MatchString(t) {
		// What was paid of it, or is left, is the sale's own (its parts are
		// read, not its shape).
		if r, ok := everydayLoose(text, w); ok && r.Action == "sales.sell" && strings.Contains(r.Say, " on credit") {
			return r, true
		}
	}
	bare := strings.TrimRight(t, "?")
	for _, x := range everydayShapes {
		if !x.asks && (asks || not) {
			continue
		}
		for _, words := range []string{bare, t} {
			m := x.re.FindStringSubmatch(words)
			if m == nil && !x.asks {
				m = x.re.FindStringSubmatch(strings.TrimRight(evToday.ReplaceAllString(words, ""), " ,"))
			}
			if m == nil {
				continue
			}
			if r, ok := x.to(m, w); ok {
				if r.Action == "money.spent" && evAnother.MatchString(r.Say) {
					continue
				}
				r.Say = evNaira.ReplaceAllString(strings.TrimSpace(r.Say), "$1")
				if strings.HasPrefix(r.Action, "sales.") && r.Kind == "read" {
					r.Action = evSalesPage(r.Say)
				}
				return r, true
			}
		}
	}
	return everydayRead{}, false
}

// evSoldBy is what one of the team sold: "what sold by Tunde: today". A
// thing sold is not a person ("how much rice did we sell" is read before).
func evSoldBy(m []string, w everydayWorld) (everydayRead, bool) {
	who, ok := evWho(m[1])
	if !ok || evNoPerson.MatchString(who) || strings.Contains(who, ":") || w.has != nil && w.has(who) {
		return everydayRead{}, false
	}
	return everydayRead{Say: strings.TrimSpace("what sold by " + who + ": " + m[2]), Kind: "read", Action: "sales.today"}, true
}

// evNoPerson are words that stand where a seller's name does and are none.
var evNoPerson = regexp.MustCompile(`(?i)\b(?:i|we|me|us|my|our|shop|store|business|today|yesterday|week|month|morning|money|goods|items?|products?|bags?|cartons?|did|has|have|total|much|many|the)\b`)

// evSalesPage is the sales page an answer's period is on.
func evSalesPage(say string) string {
	if strings.Contains(say, "week") || strings.Contains(say, "month") || say == "best sellers" {
		return "sales.week"
	}
	return "sales.today"
}

// evIsUnit reports whether a word is a unit things are counted in.
func evIsUnit(w string) bool { return understanding.UnitOne(strings.Trim(w, ",.")) != "" }
