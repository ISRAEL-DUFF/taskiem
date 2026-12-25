package api

// A sentence's parts (VT3): what is said in no set order ("Rice, one bag,
// forty-five thousand, cash", "Na transfer Blessing use buy am, two carton
// Indomie, 18k") has the parts of a command: a thing the shop stocks, how
// many, the money, how it was paid, who. Only those are read, so a word
// that changes the meaning may be missed: what is found is always shown
// first, never recorded at once, and nothing is found where a figure
// could be two things.

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/stock"
)

var evPatterns sync.Map

// evRx is a fixed pattern, made once.
func evRx(re string) *regexp.Regexp {
	if x, ok := evPatterns.Load(re); ok {
		return x.(*regexp.Regexp)
	}
	x := regexp.MustCompile(re)
	evPatterns.Store(re, x)
	return x
}

// evPart is a thing stocked, named in a sentence.
type evPart struct {
	// unit is what it was said to be counted in; empty for none said.
	unit string
	item everydayItem
	qty  int64 // 0 when not said
	half bool  // half of one, or some and a half
	from int
	to   int
}

// words are the part as the chat's commands take it: "2 bag Rice".
func (p evPart) words() string {
	unit := p.item.Unit
	if p.unit != "" {
		unit = p.unit // as said: "2 dozen eggs" is never 2 crates
	}
	if unit != "" {
		unit += " "
	}
	return strconv.FormatInt(p.qty, 10) + " " + unit + p.item.Name
}

// usual reports whether it was counted in the unit its price is for.
func (p evPart) usual() bool {
	return p.unit == "" || strings.EqualFold(stock.Singular(p.unit), stock.Singular(p.item.Unit))
}

// evNamed are the things a sentence may name: by the whole name, or by a
// word of it people use for it ("indomie" of Indomie Chicken 70g), which
// is then what it is called here: the chat asks which, of several.
func evNamed(t string, items []everydayItem) []everydayItem {
	low := strings.ToLower(t)
	words := map[string]bool{}
	for _, w := range strings.FieldsFunc(low, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '\'' }) {
		words[w], words[strings.TrimSuffix(w, "s")] = true, true
	}
	var out []everydayItem
	whole := map[string]bool{}
	for _, it := range items {
		if strings.Contains(low, strings.ToLower(it.Name)) {
			out = append(out, it)
			for _, w := range strings.Fields(strings.ToLower(it.Name)) {
				whole[w] = true
			}
		}
	}
	by := map[string]int{}
	for _, it := range items {
		for _, w := range strings.Fields(strings.ToLower(it.Name)) {
			w = strings.Trim(w, ",.()–-")
			if len([]rune(w)) < 4 || !words[w] || whole[w] || evIsUnit(w) || evPlainWord.MatchString(w) || strings.ContainsAny(w, "0123456789") {
				continue
			}
			if i, ok := by[w]; ok {
				// Several are called so: no one unit or price.
				out[i].PriceKobo = 0
				if !strings.EqualFold(out[i].Unit, it.Unit) {
					out[i].Unit = ""
				}
				continue
			}
			by[w] = len(out)
			out = append(out, everydayItem{Name: w, Unit: it.Unit, PriceKobo: it.PriceKobo})
		}
	}
	return out
}

// evPlainWord are words of a thing's name that say something else alone.
var evPlainWord = regexp.MustCompile(`(?i)^(?:small|large|medium|size|with|plain|black|white|blue|green|brown|yellow|orange|pink|purple|grey|gray|gold|silver|half|full|water|light|shop|cash|card|money|service|delivery|transport|repairs?|fuel|good|best|original|fresh|special|classic|the|and|for|from|today|week|month|bank|account|customer|people|house|office|store|food|lunch|school|power)$`)

const evCount = `(half(?:\s+of)?(?:\s+an?)?|\d[\d,]*\.5|\d[\d,]*(?:\s+and\s+(?:a\s+)?half)?|an?|one(?:\s+and\s+(?:a\s+)?half)?)`

// evParts are the things stocked that a sentence names, in its order. A
// thing named twice counts where its number is said.
func evParts(t string, items []everydayItem) []evPart {
	items = evNamed(t, items)
	slices.SortStableFunc(items, func(a, b everydayItem) int { return len(b.Name) - len(a.Name) })
	var out []evPart
	taken := func(a, b int) bool {
		return slices.ContainsFunc(out, func(p evPart) bool { return a < p.to && b > p.from })
	}
	for _, it := range items {
		if len([]rune(it.Name)) < 2 {
			continue
		}
		name := regexp.QuoteMeta(it.Name)
		found := evPart{item: it, from: -1}
		// unit reports whether a word between is one things are counted
		// in, or the item's own.
		unit := func(w string) bool {
			return w == "" || evIsUnit(w) || it.Unit != "" && strings.EqualFold(strings.TrimSuffix(w, "s"), strings.TrimSuffix(it.Unit, "s"))
		}
		before := regexp.MustCompile(`(?i)\b` + evCount + `\s+(?:([\p{L}]+)\s+)?(?:of\s+)?(?:the\s+)?` + name + `(?:s|es)?\b(?:\s+([\p{L}]+))?`)
		after := regexp.MustCompile(`(?i)\b` + name + `(?:s|es)?\b(?:\s+(?:is|na|it's|now|don\s+(?:go|land|spoil|finish)))?[\s,:.]+(?:it's\s+|is\s+|na\s+|that's\s+|that\s+is\s+)?` + evCount + `\s*([\p{L}]+)?`)
		for _, m := range before.FindAllStringSubmatchIndex(t, -1) {
			w := ""
			if m[4] >= 0 {
				w = t[m[4]:m[5]]
			}
			if taken(m[0], m[1]) || !unit(w) {
				continue
			}
			end := m[1]
			if m[6] >= 0 && !evIsUnit(t[m[6]:m[7]]) {
				end = m[6]
			}
			found.qty, found.half = evHowMany(t[m[2]:m[3]])
			found.from, found.to, found.unit = m[0], end, strings.ToLower(w)
		}
		if found.from < 0 {
			for _, m := range after.FindAllStringSubmatchIndex(t, -1) {
				w := ""
				if m[4] >= 0 {
					w = t[m[4]:m[5]]
				}
				// With no unit the number may be money ("Rice, 45,000").
				n, half := evHowMany(t[m[2]:m[3]])
				if taken(m[0], m[1]) || w == "" && n >= 100 || w != "" && !unit(w) && !evCountEnds.MatchString(w) || w != "" && !unit(w) && n >= 100 {
					continue
				}
				end := m[1]
				if w != "" && !unit(w) {
					end, w = m[3], ""
				}
				found.unit = strings.ToLower(w)
				found.qty, found.half, found.from, found.to = n, half, m[0], end
				break
			}
		}
		if found.from < 0 {
			// "the bag of rice": the one of it.
			if m := regexp.MustCompile(`(?i)\b(?:the|that|this)\s+([\p{L}]+)\s+(?:of\s+)?` + name + `\b`).FindStringSubmatchIndex(t); m != nil && !taken(m[0], m[1]) && evIsUnit(t[m[2]:m[3]]) && !strings.HasSuffix(t[m[2]:m[3]], "s") {
				found.qty, found.from, found.to = 1, m[0], m[1]
			}
		}
		if found.from < 0 {
			if m := regexp.MustCompile(`(?i)\b` + name + `(?:s|es)?\b`).FindStringIndex(t); m != nil && !taken(m[0], m[1]) {
				found.from, found.to = m[0], m[1]
			}
		}
		if found.from >= 0 {
			out = append(out, found)
		}
	}
	slices.SortFunc(out, func(a, b evPart) int { return a.from - b.from })
	return out
}

// evCountEnds are words after a number that say no unit of it.
var evCountEnds = regexp.MustCompile(`(?i)^(?:and|cash|transfer|pos|now|left|in|for|on|he|she|they|e|not)$`)

func evHowMany(s string) (int64, bool) {
	s = strings.ToLower(s)
	half := strings.Contains(s, "half") || strings.HasSuffix(s, ".5")
	if strings.HasPrefix(s, "half") {
		return 0, true
	}
	if d := evQty.FindString(s); d != "" {
		n, err := strconv.ParseInt(strings.ReplaceAll(d, ",", ""), 10, 64)
		if err != nil {
			return 0, half
		}
		return n, half
	}
	return 1, half
}

// evSum is an amount in a sentence.
type evSum struct {
	kobo int64
	// each: for one of what was said, not all.
	each bool
	// paid: said to be paid, given or dropped; left: said to remain.
	paid, left bool
	from, to   int
}

var (
	evSumRe  = regexp.MustCompile(`(?i)₦?\b\d[\d,]*(?:\.\d+)?\s?k?\b(?:\s+(?:naira|bucks))?`)
	evEachRe = regexp.MustCompile(`(?i)^\s*(?:each|per\b|apiece|a\s+piece|for\s+(?:one|each)|for\s+1\b|a\s+(?:bag|carton|mudu|crate|pack|piece|tin|bottle)\b|one\s+one)`)
	evPaidRe = regexp.MustCompile(`(?i)\b(?:paid|pay|dropped|drop|gave|give|brought|bring|deposited|deposit|sent|send|transferred|transfer|collected|received|got)(?:\s+(?:me|us|down|only|just|part|cash|like|about))*\s*$`)
	evLeftRe = regexp.MustCompile(`(?i)\b(?:remain(?:s|ing)?|balance(?:\s+(?:is|na|of|remain(?:s|ing)?))?|left|the\s+rest(?:\s+(?:is|na))?|owe|owes|owing|owed)(?:\s+(?:me|us))?\s*$`)
	evLeftAt = regexp.MustCompile(`(?i)^\s*(?:remain(?:s|ing)?|left|balance)\b`)
	evNumber = regexp.MustCompile(`(?i)\b(?:code|pin|number|account|order|room|plate|meter|size|no)\s*$`)
)

// evSums are the amounts in a sentence, the things named in it aside.
func evSums(t string, parts []evPart) []evSum {
	b := []byte(t)
	for _, p := range parts {
		for i := p.from; i < p.to; i++ {
			b[i] = '_'
		}
	}
	t = string(b)
	var out []evSum
	for _, m := range evSumRe.FindAllStringIndex(t, -1) {
		s := strings.TrimSpace(t[m[0]:m[1]])
		low := strings.ToLower(s)
		money := strings.HasPrefix(s, "₦") || strings.Contains(s, ",") || strings.HasSuffix(low, "k") || strings.HasSuffix(low, "naira") || strings.HasSuffix(low, "bucks")
		k := evKobo(strings.TrimSuffix(strings.TrimSuffix(low, "naira"), "bucks"))
		if k == 0 || !money && k < 20000 || evNumber.MatchString(t[:m[0]]) || len(evQty.FindString(s)) > 8 && !strings.Contains(s, ",") {
			continue
		}
		// "20 boys", "500 pieces": how many of something.
		if next := strings.Fields(strings.TrimLeft(t[m[1]:], " ")); !money && len(next) > 0 && evIsUnit(next[0]) {
			continue
		}
		out = append(out, evSum{kobo: k, each: evEachRe.MatchString(t[m[1]:]), paid: evPaidRe.MatchString(t[:m[0]]),
			left: evLeftRe.MatchString(t[:m[0]]) || evLeftAt.MatchString(t[m[1]:]), from: m[0], to: m[1]})
	}
	return out
}

// evUnpaid is a sale said not to have been paid for ("and he has not
// paid", "she never pay"): on credit, in the trade's word.
var evUnpaid = regexp.MustCompile(`(?i)[\s,.;]*(?:\b(?:and|but)\s+)?(?:\b(?:he|she|they|e|dem|him|(?:the\s+)?customer|\p{L}+)\s+)?\b(?:(?:has|have|had|is|still|yet|did)\s+)*(?:not|never|no|hasn't|haven't|hadn't|didn't|hasnt|havent)\s+(?:yet\s+|even\s+)?(?:paid|pay)(?:\s+(?:me|us|for\s+(?:it|them|am)|yet|anything|at\s+all|o))*(?:\s*$|\s*[,.;])|[\s,.;]*\b(?:not|un)\s?paid(?:\s+yet)?\s*$`)

// evSoldFirst is a sale told as done, in which what is unpaid is its own.
var evSoldFirst = regexp.MustCompile(`(?i)\b(?:sold|bought|took|collected|carried)\b`)

var (
	evPOS      = regexp.MustCompile(`(?i)\bp\.?o\.?s\b|\bcard\b`)
	evTransfer = regexp.MustCompile(`(?i)\b(?:transfer(?:s|red)?|trf)\b|\b(?:sent|send)\s+(?:it|am)\s+(?:to|enter)\b|\b(?:to|into|enter)\s+(?:the\s+|my\s+|our\s+)?account\b`)
	evCashRe   = regexp.MustCompile(`(?i)\bcash\b`)
	// evCredit: not paid, or not all of it.
	evCredit = regexp.MustCompile(`(?i)\b(?:on|for)\s+credit\b|\b(?:go|will|she'll|he'll|they'll|to)\s+(?:pay|bring|balance|settle|drop)\b|'ll\s+(?:pay|bring|balance|settle)\b|\bpay\s+(?:me\s+|us\s+)?(?:on\s+)?(?:friday|saturday|sunday|monday|tuesday|wednesday|thursday|later|tomorrow|next\s+week|month\s+end)\b|` +
		`\bbalance\s+(?:na|is|on|go|will|she|he|they|next|later|tomorrow)\b|\b(?:remain(?:s|ing)?|the\s+rest)\b|\bother\s+half\b|\bout\s+of\b`)
	evOnCredit = regexp.MustCompile(`(?i)\b(?:on|for)\s+credit\b`)
	evHalfPaid = regexp.MustCompile(`(?i)\b(?:paid|pay|dropped|gave|brought)\s+(?:me\s+)?half\b`)
	evOutOf    = regexp.MustCompile(`(?i)₦?(\d[\d,.]*\s?k?)\s+out\s+of\s+(?:the\s+)?₦?(\d[\d,.]*\s?k?)`)

	// evStop is a sentence no part of which is read: what was only wished,
	// asked of someone, planned, nearly done, or taken back. Said of what
	// was sold, "she'll bring the rest tomorrow" is no plan of a sale's.
	evStop = regexp.MustCompile(`(?i)\b(?:if|unless|almost|nearly|nobody|no\s+one|wanted|thinking|plan(?:ning|ned)?|hop(?:e|ing)|should|would|could|might|maybe|perhaps|suppose[d]?|until|instead|cancel(?:led)?|return(?:ed)?|refund(?:ed)?|gonna|make\s+(?:nobody|i|we)|let\s+(?:me|us)|god\s+willing|about\s+to|expect(?:ing)?|promised?|trying|tried|refused?|failed|forgot)\b`)
	// evNotYet is the business's own plan, or a no said of the deed.
	evNotYet = regexp.MustCompile(`(?i)\b(?:every|is\s+due|dreamed|dreamt|remember|usually|normally|always)\b|\b(?:i|we)\s+(?:will|wan|want|go|am\s+going|are\s+going|need|no|never|didn't|did\s+not|don't|haven't|have\s+not|couldn't)\b|\b(?:i|we)'(?:ll|d)\b|\bdid(?:n't|\s+not)\s+(?:sell|buy|pay|take|collect|spend)\b|\bno\s+(?:buy|sell|pay|take|collect)\b|\bnever\s+(?:buy|sell|sold|pay|paid|take|collect|come|reach)\b|\b(?:he|she|they)\s+(?:no|never|didn't|did\s+not|hasn't|haven't)\s+(?:pay|paid|buy|take|bought)\b`)

	evSoldWord = regexp.MustCompile(`(?i)\b(?:sold|sell|bought|buy|took|take|carr(?:y|ied)|collect(?:ed)?|picked\s+up|pick|for\s+credit|on\s+credit|did|don\s+go|discount|customer|record)\b`)
	evWeBought = regexp.MustCompile(`(?i)\b(?:i|we)\s+(?:(?:have|don|just|also)\s+)*(?:bought|buy|received|collect(?:ed)?|picked\s+up)\b|^(?:bought|received)\b`)
	evCameWord = regexp.MustCompile(`(?i)\b(?:received|land(?:ed)?|arrived?|came\s+in|supplied|supply|deliver(?:ed)?|brought|restock(?:ed)?)\b|^add\b|\bnew\s`)
	// evTheySold is one person named as the seller: "how much has Tunde sold".
	evTheySold = regexp.MustCompile(`\b(\p{Lu}\p{Ll}[\p{L}-]*)\s+(?:(?:don|has|have|just)\s+)*(?:sell|sold)\b`)
	evGoneWord = regexp.MustCompile(`(?i)\b(?:spoil(?:t|ed)?|rotten|soaked|wet|damaged?|expired|missing|stole|stolen|steal|broke|broken|burnt|leaked|weevils?|rats?|gave\s+out|(?:i|we)\s+(?:(?:don|have)\s+)?(?:ate|eat|chop|chopped|used)|dash(?:ed)?|no\s+be\s+sale|not\s+(?:a\s+)?sale|free|orphanage|comot\s+(?:am|it)\s+from\s+stock)\b`)
	// evMakeBill starts an invoice to make.
	evMakeBill = regexp.MustCompile(`(?i)^(?:(?:create|make|raise|prepare|write(?:\s+up)?|do|draft|generate|issue)\s+(?:me\s+|us\s+)?(?:an?\s+|the\s+|one\s+)?)(?:new\s+)?invoice\b`)
	// evTailName is a name at the end: who, when it was asked for and
	// answered.
	evTailName  = regexp.MustCompile(`[\s,.]` + evName + `$`)
	evCountWord = regexp.MustCompile(`(?i)\b(?:count(?:ed)?|left|remain(?:s|ing)?|on\s+the\s+shelf|in\s+stock)\b`)
	evNowPrice  = regexp.MustCompile(`(?i)\b(?:now|from\s+(?:today|now)|new\s+price|price)\b`)
	evBill      = regexp.MustCompile(`(?i)\b(?:invoice|bill\s+for|a\s+bill|write\s+(?:up\s+)?something\s+for)\b`)
	evOweWord   = regexp.MustCompile(`(?i)\b(?:owes?|owing|owed)\b|\b(?:for|as)\s+debt\b|\bbalance\s+of\b.*\bto\s+(?:give|pay)\b`)
	evWeOwe     = regexp.MustCompile(`(?i)\b(?:i|we|na\s+(?:me|we|us))\s+(?:(?:am|are|is|dey|still|be)\s+)*(?:owe|owing)\b`)
	evPaidWord  = regexp.MustCompile(`(?i)\b(?:paid|pay|settled?|cleared?|gave|give|sent|send|transferred|dropped|brought)\b`)
	evAllWord   = regexp.MustCompile(`(?i)\b(?:everything|all|in\s+full|finish(?:ed)?|completely|cleared)\b`)
	evTellThem  = regexp.MustCompile(`(?i)^(?:remind|tell|send|message|text|beg|ask)\b|\bsend\s+(?:am|it)\s+again\b|\bresend\b`)
	// evSendThem: "send Bisi wetin she dey owe".
	evSendThem = regexp.MustCompile(`(?i)^send\b.*\b(?:what|wetin)\s+(?:he|she|they|e|dem)\s+(?:(?:is|dey|still)\s+)*(?:owes?|owing)\b|^send\b.*\b(?:balance|statement)\b`)
	evDeed     = regexp.MustCompile(`(?i)\b(?:paid|pay|settled|gave|give|cost|bought|buy|fix(?:ed)?|repair(?:ed)?|collect(?:ed)?|went\s+on|spent|expenses?)\b`)
	evIn       = regexp.MustCompile(`(?i)\b(?:my\s+own\s+(?:money|pocket)|(?:from|out\s+of)\s+my\s+(?:own\s+)?pocket)\b`)
	evTill     = regexp.MustCompile(`(?i)\b(?:till|drawer|cash\s*box|the\s+safe)\b`)
	evTillOut  = regexp.MustCompile(`(?i)\b(?:took|take|comot|removed?|carr(?:y|ied)|withdrew|used?|from\s+(?:the\s+)?(?:till|drawer|cash\s*box|safe))\b`)
	evTillIn   = regexp.MustCompile(`(?i)\b(?:put|add(?:ed)?|drop(?:ped)?)\b`)
	evPeopleN  = regexp.MustCompile(`(?i)\b(\d+|two|three|four|five|six|seven|eight|nine|ten)\s+(?:boys|girls|men|women|people|workers|guys|loaders|labourers)\b`)
	evCostIn   = regexp.MustCompile(`(?i)\b(` + evCost + `|` + evWorker + `)\b`)
	evNotOut   = regexp.MustCompile(`(?i)\b(?:lent|lend|borrow(?:ed)?|loan|supplier|last\s+supply|customer|lady|came\s+in|own\s+money|braids?|hair|braid)\b`)
)

// evCustomerCame is someone who came, not goods.
var evCustomerCame = regexp.MustCompile(`(?i)\b(?:man|woman|lady|guy|customers?|somebody|someone|boy|girl|he|she|they|people|person)\s+(?:(?:just|don|has|have)\s+)*(?:came\s+in|came|brought|arrived)\b`)

func evPayHow(t string) string {
	switch {
	case evPOS.MatchString(t):
		return "pos"
	case evTransfer.MatchString(t):
		return "transfer"
	case evCashRe.MatchString(t):
		return "cash"
	}
	return ""
}

// evBuyer finds who bought: a name before the deed ("Emeka bought"), or
// the one it was for. A buyer with no name ("one woman") is none.
var (
	evBuyerRe = regexp.MustCompile(`(?:^|[.,;]\s*|\b(?:so|and)\s+)([\p{Lu}][\p{L}'-]*(?:\s+[\p{Lu}][\p{L}'-]*){0,2})\s+(?:(?:don|just|has|have|finally)\s+)*(?i:bought|buy|took|take|carr(?:y|ied)|collect(?:ed)?|picked\s+up|came\s+and|paid|pay)\b`)
	evForRe   = regexp.MustCompile(`\b(?i:for|to)\s+([\p{Lu}][\p{L}'-]*(?:\s+[\p{Lu}][\p{L}'-]*){0,2})\b`)
	evFirstRe = regexp.MustCompile(`^([\p{Lu}][\p{L}'-]*(?:\s+[\p{Lu}][\p{L}'-]*){0,2}),`)
	evNobody  = regexp.MustCompile(`(?i)^(?:i|we|he|she|they|them|e|dem|somebody|someone|sold|sell|bought|a|an|the|one|two|this|that|customer|customers|people|half|new|pos|cash|transfer|abeg|na|it|so)\b`)
)

func evBuyer(t string, parts []evPart) string {
	for _, re := range []*regexp.Regexp{evBuyerRe, evForRe, evFirstRe} {
		for _, m := range re.FindAllStringSubmatchIndex(t, -1) {
			name := t[m[2]:m[3]]
			if evNobody.MatchString(name) || slices.ContainsFunc(parts, func(p evPart) bool { return m[2] < p.to && m[3] > p.from }) {
				continue
			}
			return name
		}
	}
	return ""
}

// everydayLoose reads a sentence by its parts; false when they make no
// command, or could make two.
func everydayLoose(text string, w everydayWorld) (everydayRead, bool) {
	t := everydayTidy(text)
	if t == "" || len(t) > 400 || strings.ContainsAny(t, "@/") {
		return everydayRead{}, false
	}
	if evMakeBill.MatchString(t) {
		var parts []evPart
		if w.items != nil {
			parts = evParts(t, w.items())
		}
		return evInvoice(t, parts, evSums(t, parts))
	}
	if everydayAsks(t) {
		return everydayAsk(t, w)
	}
	if r, ok := evPayAsked(t); ok {
		return r, true
	}
	if evWeOwe.MatchString(t) {
		return everydayRead{}, false
	}
	if at := evUnpaid.FindStringIndex(t); at != nil && evSoldFirst.MatchString(t[:at[0]]) {
		t = strings.TrimSpace(t[:at[0]] + " on credit " + t[at[1]:])
	}
	if r, ok := evLent(t); ok {
		return r, true
	}
	if evStop.MatchString(t) {
		return everydayRead{}, false
	}
	if r, ok := evOwes(t); ok {
		return r, true
	}
	if r, ok := evDebtor(t, w); ok {
		return r, true
	}
	var parts []evPart
	if w.items != nil {
		parts = evParts(t, w.items())
	}
	sums := evSums(t, parts)
	if evBill.MatchString(t) {
		return evInvoice(t, parts, sums)
	}
	if evNotYet.MatchString(t) && !evRx(`(?i)\bwe\s+can't\b`).MatchString(t) {
		return everydayRead{}, false
	}
	if r, ok := evStock(t, parts, sums); ok {
		return r, true
	}
	if r, ok := evSale(t, parts, sums); ok {
		return r, true
	}
	return evMoneyMoved(t, parts, sums)
}

// evName is a person's or a business's name, as heard: capitals first.
const evName = `((?:(?:Mr|Mrs|Miss|Ms|Dr|Alhaji|Alhaja|Chief|Mama|Papa|Baba|Iya|Uncle|Aunty|Auntie|Madam|Oga|Pastor)\.?\s+)?[\p{Lu}][\p{L}'-]*(?:\s+[\p{Lu}][\p{L}'-]*){0,3})`

var (
	evPayName  = regexp.MustCompile(`^(?i:pay|settle)\s+` + evName + `[\s,]+(?:his\s+|her\s+|the\s+)?` + `(₦?\d[\d,]*(?:\.\d+)?\s?k?)\b`)
	evSendName = regexp.MustCompile(`^(?i:pay|send|transfer|give)\s+(₦?\d[\d,]*(?:\.\d+)?\s?k?)(?:\s+naira)?\s+(?i:to|give|for)\s+` + evName)
	evPayThem  = regexp.MustCompile(`(?i)\b(?:please\s+|abeg\s+|help\s+me\s+)?pay\s+(?:him|her|them|am)\b`)
	evWantsPay = regexp.MustCompile(`^` + evName + `\s+(?i:is\s+asking|dey\s+ask|is\s+calling|wants|wan|needs|dey\s+find|came)\b`)
	evTellName = regexp.MustCompile(`^(?i:remind|tell|send|message|text)\s+` + evName)
	// evTheyPaidName is who paid what was owed.
	evTheyPaidName = regexp.MustCompile(`(?:^|[.,]\s*)` + evName + `\s+(?i:(?:has|have|don|just|finally)\s+)*(?i:paid|pay|sent|settled|cleared|settle|clear)\b`)
	// evWePaidName is someone the business paid: "I've paid Dangote for the
	// last supply, 300,000".
	evWePaidName = regexp.MustCompile(`(?i:\b(?:i|we)(?:'ve)?\s+(?:(?:have|don|just|also|already)\s+)*(?:paid|settled|gave|sent))\s+` + evName + `(?:\s+(?i:for|to)\s+([^,.;₦\d]{2,60}))?`)
	evSalaries   = regexp.MustCompile(`(?i)\b(?:let's|let\s+us|make\s+we|please|abeg|help\s+me|time\s+to)\s+(?:do|pay|run|process)\s+(?:(?:the|our|my|staff|everybody's)\s+)*(?:salary|salaries|payroll|wages)\b`)

	evOwesA  = regexp.MustCompile(`\b` + evName + `\s+(?i:(?:is|dey|still|also|now|don)\s+)*(?i:owes?|owing|get\s+balance\s+of|has\s+a?\s*balance\s+of|get\s+debt\s+of)\s+(?i:(?:me|us|the\s+shop)\s+)?(₦?\d[\d,]*(?:\.\d+)?\s?k?)\b`)
	evOwesB  = regexp.MustCompile(`^(₦?\d[\d,]*(?:\.\d+)?\s?k?)(?:\s+naira)?[\s,]+(?i:(?:that's|that\s+is|na|is)\s+)?(?i:(?:what|wetin|the\s+money)\s+)?` + evName + `\s+(?i:(?:is|dey|still)\s+)*(?i:owes?|owing)\b`)
	evOwesC  = regexp.MustCompile(`(?i)\b(?:one\s+of\s+my\s+customers|a\s+customer|one\s+customer|somebody|someone|one\s+(?:man|woman|lady|guy))\s+(?:(?:is|dey|still)\s+)*(?:owes?|owing)\s+(?:me\s+|us\s+)?(₦?\d[\d,]*(?:\.\d+)?\s?k?)\b`)
	evLentA  = regexp.MustCompile(`(?i:\b(?:i|we)\s+(?:(?:have|don|just)\s+)*(?:lent|loaned|borrowed))\s+` + evName + `\s+(₦?\d[\d,]*(?:\.\d+)?\s?k?)\b`)
	evNoDeed = regexp.MustCompile(`(?i)\b(?:if|almost|nearly|never|not|no\s+be|will|would|should|want|wan|used\s+to|before)\b|n't\b`)
)

// evPayAsked is money asked to be paid: airtime, a bill, a person, the
// salaries. Nothing is paid by its words: the chat fills it in, and it
// waits for the PIN.
func evPayAsked(t string) (everydayRead, bool) {
	switch mineSaid(t) {
	case "airtime", "light", "tv":
		return everydayRead{Say: t, Kind: "pay", Action: "bills.buy"}, true
	case "pay":
		return everydayRead{Say: t, Kind: "pay", Action: "pay.person"}, true
	}
	if evSalaries.MatchString(t) && !evSumRe.MatchString(t) {
		return everydayRead{Say: "payroll", Kind: "read", Action: "pay.payroll"}, true
	}
	if evNoDeed.MatchString(t) {
		return everydayRead{}, false
	}
	pay := func(who, money string) (everydayRead, bool) {
		k := evKobo(money)
		if k < 5000 {
			return everydayRead{}, false
		}
		return everydayRead{Say: "pay " + strings.Trim(who, " ,.") + " " + evFigure(k), Kind: "pay", Action: "pay.person"}, true
	}
	if m := evPayName.FindStringSubmatch(t); m != nil {
		return pay(m[1], m[2])
	}
	if m := evSendName.FindStringSubmatch(t); m != nil {
		return pay(m[2], m[1])
	}
	if m := evWantsPay.FindStringSubmatch(t); m != nil && evPayThem.MatchString(t) {
		if sums := evSums(t, nil); len(sums) == 1 {
			return pay(m[1], evFigure(sums[0].kobo))
		}
	}
	return everydayRead{}, false
}

// evOwes is what someone owes, said another way round: "20k, that's what
// Uncle Femi owes me".
func evOwes(t string) (everydayRead, bool) {
	if evNoDeed.MatchString(t) || len(evSums(t, nil)) != 1 {
		return everydayRead{}, false
	}
	who, money := "", ""
	if m := evOwesA.FindStringSubmatch(t); m != nil {
		who, money = m[1], m[2]
	} else if m := evOwesB.FindStringSubmatch(t); m != nil {
		who, money = m[2], m[1]
	} else if m := evOwesC.FindStringSubmatch(t); m != nil {
		// Nobody named: who is asked.
		who, money = "someone", m[1]
		if n := evTailName.FindStringSubmatch(t); n != nil && !evNobody.MatchString(n[1]) {
			who = n[1]
		}
		return everydayRead{Say: who + " owes " + evFigure(evKobo(money)), Kind: "at_once", Action: "owe.add", Tap: true}, evKobo(money) >= 5000
	}
	k := evKobo(money)
	if k < 5000 || evNobody.MatchString(who) {
		return everydayRead{}, false
	}
	return everydayRead{Say: who + " owes " + evFigure(k), Kind: "at_once", Action: "owe.add", Tap: true}, true
}

// evLent is money lent: it is owed back.
func evLent(t string) (everydayRead, bool) {
	m := evLentA.FindStringSubmatch(t)
	if m == nil || evKobo(m[2]) < 5000 || evNobody.MatchString(m[1]) {
		return everydayRead{}, false
	}
	return everydayRead{Say: m[1] + " owes " + evFigure(evKobo(m[2])) + " for money lent", Kind: "at_once", Action: "owe.add", Tap: true}, true
}

// evDebtor is what someone who owes did, or what is to be told them.
func evDebtor(t string, w everydayWorld) (everydayRead, bool) {
	if w.owing == nil || !evPaidWord.MatchString(t) && !evTellThem.MatchString(t) {
		return everydayRead{}, false
	}
	who := ""
	for _, n := range w.owing() {
		if n != "" && regexp.MustCompile(`(?i)(?:^|[^\p{L}])`+regexp.QuoteMeta(n)+`(?:$|[^\p{L}])`).MatchString(t) {
			if who != "" {
				return everydayRead{}, false // two of them: whose it is, is not known
			}
			who = n
		}
	}
	about := evOweWord.MatchString(t) || evRx(`(?i)\b(?:invoice|debt|money|balance|overdue|cleared?|settled?)\b`).MatchString(t)
	if who == "" && about {
		// Not one who owes: named, and the chat says so.
		if m := evTellName.FindStringSubmatch(t); m != nil {
			who = m[1]
		} else if m := evTheyPaidName.FindStringSubmatch(t); m != nil {
			who = m[1]
		}
	}
	if who == "" || evNobody.MatchString(who) {
		return everydayRead{}, false
	}
	if m := evSendThem.FindString(t); m != "" {
		return everydayRead{Say: "send " + who + " their balance", Kind: "held", Action: "owe.send", Tap: true}, true
	}
	if evTellThem.MatchString(t) && about {
		if evSumRe.MatchString(t) && !evRx(`(?i)\b(?:remind|tell|again|resend|ow(?:e|ing))\b`).MatchString(t) {
			return everydayRead{}, false
		}
		return everydayRead{Say: "remind " + who + " to pay", Kind: "held", Action: "owe.send", Tap: true}, true
	}
	if evNotYet.MatchString(t) || !evPaidWord.MatchString(t) || evRx(`(?i)\b(?:will|go|'ll|to)\s+(?:pay|give|send|settle|clear)\b|\b(?:i|we)\s+(?:(?:have|don|just)\s+)*(?:paid|pay|gave|give|sent|send)\b`).MatchString(t) {
		return everydayRead{}, false
	}
	if w.items != nil && len(evParts(t, w.items())) > 0 {
		return everydayRead{}, false // bought something: a sale
	}
	if evPaidOther.MatchString(t) {
		return everydayRead{}, false // paid someone else, or for them
	}
	how := evPayHow(t)
	if how == "pos" {
		how = ""
	}
	var got []evSum
	for _, s := range evSums(t, nil) {
		if !s.left {
			got = append(got, s)
		}
	}
	r := everydayRead{Kind: "at_once", Action: "owe.paid", Tap: true}
	switch {
	case len(got) == 1:
		r.Say = who + " paid " + evFigure(got[0].kobo)
	case len(got) == 0 && evRx(`(?i)\bhalf\b`).MatchString(t):
		r.Say = who + " paid half of what they owe"
	case len(got) == 0 && evAllWord.MatchString(t):
		r.Say = who + " paid all they owe"
	default:
		return everydayRead{}, false
	}
	r.Say = strings.TrimSpace(r.Say + " " + how)
	return r, true
}

// evLeftover reports whether words named as what was sold or came in hold
// more than things stocked, how many and their units ("Boss, 6 Indomie
// cartons, everything").
func evLeftover(what string, items []everydayItem) bool {
	parts := evParts(what, items)
	if len(parts) == 0 {
		return true
	}
	b := []byte(what)
	for _, p := range parts {
		for i := p.from; i < p.to; i++ {
			b[i] = ' '
		}
	}
	return slices.ContainsFunc(strings.FieldsFunc(string(b), func(r rune) bool { return !unicode.IsLetter(r) }), func(w string) bool {
		return !evIsUnit(w) && !evBetween.MatchString(w)
	})
}

var evBetween = regexp.MustCompile(`(?i)^(?:and|of|the|plus|with|a|an|last|all|some|only|just|those|these|more)$`)

// evInvoice is an invoice to make: who for, and what or how much.
func evInvoice(t string, parts []evPart, sums []evSum) (everydayRead, bool) {
	who := evBuyer(t, parts)
	if m := evRx(`(?i:\b(?:name\s+na|name\s+is|invoice\s+for|invoice\.|bill\s+for|something\s+for))\s+([\p{Lu}][\p{L}'-]*(?:\s+[\p{Lu}][\p{L}'-]*){0,2})`).FindStringSubmatch(t); m != nil && !evNobody.MatchString(m[1]) {
		who = m[1]
	} else if m := evRx(`^([\p{Lu}][\p{L}'-]*(?:\s+[\p{Lu}][\p{L}'-]*){0,2})\s+(?i:wants?|needs?|wan)\b`).FindStringSubmatch(t); m != nil && !evNobody.MatchString(m[1]) {
		who = m[1]
	}
	if evRx(`(?i)\b(?:paid|settled|void|cancel)\b`).MatchString(t) {
		return everydayRead{}, false
	}
	if who == "" {
		if m := evTailName.FindStringSubmatch(t); m != nil && !evNobody.MatchString(m[1]) && !slices.ContainsFunc(parts, func(p evPart) bool { return strings.EqualFold(p.item.Name, m[1]) }) {
			who = m[1]
		} else if len(sums) == 1 && len(parts) == 0 && evMakeBill.MatchString(t) {
			// Who it is for is asked.
			return everydayRead{Say: "invoice for " + evFigure(sums[0].kobo), Kind: "held", Action: "money.invoice"}, true
		} else {
			return everydayRead{}, false
		}
	}
	r := everydayRead{Kind: "held", Action: "money.invoice", Tap: true}
	var lines []string
	for _, p := range parts {
		if p.qty <= 0 || p.half || !p.usual() {
			return everydayRead{}, false
		}
		price := p.item.PriceKobo
		if len(parts) == 1 && len(sums) > 0 {
			i := slices.IndexFunc(sums, func(s evSum) bool { return s.each })
			switch {
			case i >= 0:
				price = sums[i].kobo
			case sums[0].kobo%p.qty == 0:
				price = sums[0].kobo / p.qty
			default:
				return everydayRead{}, false
			}
		}
		if price <= 0 {
			return everydayRead{}, false
		}
		lines = append(lines, strconv.FormatInt(p.qty, 10)+" "+p.item.Name+" at ₦"+evFigure(price))
	}
	if len(lines) > 0 {
		r.Say = "invoice " + who + " " + strings.Join(lines, " and ")
		return r, true
	}
	if len(sums) != 1 {
		return everydayRead{}, false
	}
	r.Say = "invoice " + who + " " + evFigure(sums[0].kobo)
	if m := evRx(`(?i)\bfor\s+(?:the\s+)?([\p{Ll}][\p{L} ]{2,60})$`).FindStringSubmatch(t); m != nil {
		r.Say += " for " + m[1]
	}
	return r, true
}

// evStock is a thing stocked counted, gone, come in, or priced.
func evStock(t string, parts []evPart, sums []evSum) (everydayRead, bool) {
	if len(parts) == 0 {
		return everydayRead{}, false
	}
	one := parts[0]
	paid := evPayHow(t) != "" || evCredit.MatchString(t)
	switch {
	case len(sums) == 1 && len(parts) == 1 && one.qty <= 1 && !paid && evNowPrice.MatchString(t) && !evSoldWord.MatchString(t) && !evRx(`(?i)\bmarket\b`).MatchString(t):
		return everydayRead{Say: "price " + one.item.Name + " " + strings.ReplaceAll(evFigure(sums[0].kobo), ",", ""), Kind: "waiting", Action: "products.price", Tap: true}, true
	case len(sums) > 0 || paid && !evGoneWord.MatchString(t):
		return everydayRead{}, false
	case evGoneWord.MatchString(t) && len(parts) == 1 && one.qty > 0 && !one.half && one.usual():
		why := strings.ToLower(evGoneWord.FindString(t))
		if evRx(`(?i)gave|dash|sale|free|orphanage|comot`).MatchString(why) {
			why = "given out"
		} else if evRx(`(?i)^(?:i|we)\s`).MatchString(why) {
			why = "used by us"
		} else {
			why = "lost: " + why
		}
		return everydayRead{Say: "adjust " + one.item.Name + " -" + strconv.FormatInt(one.qty, 10) + " " + why, Kind: "at_once", Action: "stock.adjust", Tap: true}, true
	case evCountWord.MatchString(t) && !evSoldWord.MatchString(t):
		var all []string
		for _, p := range parts {
			if p.qty <= 0 || p.half || !p.usual() {
				return everydayRead{}, false
			}
			all = append(all, p.item.Name+" "+strconv.FormatInt(p.qty, 10))
		}
		return everydayRead{Say: "count " + strings.Join(all, ", "), Kind: "at_once", Action: "stock.count", Tap: true}, true
	case evCameWord.MatchString(t) && !evRx(`(?i:\border\b)|\bto\s+\p{Lu}`).MatchString(t) && len(parts) == 1 && one.qty > 0 && !one.half:
		if m := evRx(`\bfrom\s+(\p{Lu}[\p{L}'-]*(?:\s+\p{Lu}[\p{L}'-]*)?)`).FindStringSubmatch(t); m != nil && len(sums) == 0 && !evNobody.MatchString(m[1]) {
			// From whom is kept: it may be of an order to them.
			return everydayRead{Say: "received " + one.words() + " from " + m[1], Kind: "at_once", Action: "stock.add", Tap: true}, true
		}
		return everydayRead{Say: "add " + one.words(), Kind: "at_once", Action: "stock.add", Tap: true}, true
	case evRx(`(?i)\b(?:finish(?:ed)?|nothing\s+dey|sold\s+out)\b`).MatchString(t) && len(parts) == 1 && one.qty == 0 && !evSoldWord.MatchString(t):
		return everydayRead{Say: "count " + one.item.Name + " 0", Kind: "at_once", Action: "stock.count", Tap: true}, true
	}
	return everydayRead{}, false
}

// evSale is something sold: what, for how much, how it was paid, and who
// owes for it.
func evSale(t string, parts []evPart, sums []evSum) (everydayRead, bool) {
	how, credit := evPayHow(t), evCredit.MatchString(t)
	// Only some of it paid, by what was paid or by what is left.
	part := slices.ContainsFunc(sums, func(s evSum) bool { return s.left }) || len(sums) > 1 && slices.ContainsFunc(sums, func(s evSum) bool { return s.paid }) && !slices.ContainsFunc(sums[1:], func(s evSum) bool { return s.paid && s.kobo >= sums[0].kobo })
	if credit && !part && !slices.ContainsFunc(sums, func(s evSum) bool { return s.paid }) && !evHalfPaid.MatchString(t) && !evSoldWord.MatchString(t) && !evOnCredit.MatchString(t) {
		return everydayRead{}, false // "Dangote will bring 20 bags": nothing sold
	}
	credit = credit || part && evSoldWord.MatchString(t)
	if len(parts) == 0 || evWeBought.MatchString(t) || evCameWord.MatchString(evCustomerCame.ReplaceAllString(t, "")) || !evSoldWord.MatchString(t) && how == "" && !credit {
		return everydayRead{}, false
	}
	r := everydayRead{Kind: "at_once", Action: "sales.sell", Tap: true}
	var said []string
	var known int64
	priced := true
	half := false
	for _, p := range parts {
		if p.qty <= 0 && !p.half {
			if len(parts) > 1 {
				continue // named again, or in passing
			}
			// "sold some rice": how many is asked.
			return everydayRead{Say: "sold " + p.item.Name, Action: "sales.sell", Kind: "", Tap: true}, false
		}
		half = half || p.half
		said = append(said, p.words())
		known += p.item.PriceKobo * p.qty
		priced = priced && p.item.PriceKobo > 0 && !p.half && p.usual()
	}
	if len(said) == 0 {
		return everydayRead{}, false
	}
	// The money: what it came to, and what was paid of it.
	var total, paid, left int64
	if m := evOutOf.FindStringSubmatch(t); m != nil {
		paid, total = evKobo(m[1]), evKobo(m[2])
		if total > 0 && total < paid {
			total *= 1000 // "20k out of 45"
		}
		sums, credit = nil, true
	}
	for _, s := range sums {
		switch {
		case s.left:
			left = s.kobo
		case s.each && len(said) == 1 && !half:
			total = s.kobo * parts[slices.IndexFunc(parts, func(p evPart) bool { return p.qty > 0 })].qty
		case s.paid && credit:
			paid += s.kobo
		case total == 0:
			total = s.kobo
		case total != s.kobo:
			// Two amounts, and which it came to is not said.
			return everydayRead{}, false
		}
	}
	if evHalfPaid.MatchString(t) && total == 0 && priced {
		total = known
	}
	if evHalfPaid.MatchString(t) && paid == 0 {
		paid = total / 2
	}
	if total == 0 && !priced {
		return everydayRead{}, false
	}
	if paid > 0 && total == 0 {
		total = known
	}
	if left > 0 && left < 100_000 && paid >= 1_000_000 {
		left *= 1000 // "he dropped sixty thousand, remaining thirty"
	}
	if left > 0 && total == 0 && priced {
		total = known
	}
	if left > 0 && paid == 0 && left < total {
		paid = total - left
	}
	if half {
		// Half of one is not counted off: the money is kept in its words.
		// Of one and a half, the whole ones are.
		if len(parts) != 1 || total == 0 || credit {
			return everydayRead{}, false
		}
		of := strings.TrimSpace(parts[0].item.Unit + " of " + parts[0].item.Name)
		said = []string{"1 half " + of}
		if parts[0].qty > 0 {
			said = []string{parts[0].words(), "1 half " + of}
		}
	}
	r.Say = "sold " + strings.Join(said, ", ")
	if total > 0 {
		r.Say += " " + evFigure(total)
	}
	if !credit {
		r.Say += " " + how
		r.Say = strings.TrimSpace(r.Say)
		return r, true
	}
	who := evBuyer(t, parts)
	part = paid > 0 && paid < total
	if how != "transfer" {
		how = "cash"
	}
	if who == "" {
		// Who owes for it is asked (voiceCreditTo puts them in).
		r.Say += " on credit"
		if part {
			r.Say += ", paid " + evFigure(paid) + " " + how
		}
		return r, true
	}
	if m := evTheyPaidName.FindStringSubmatch(t); m != nil && !strings.EqualFold(m[1], who) && !evNobody.MatchString(m[1]) {
		return everydayRead{}, false // someone else paid: not a part of this
	}
	if paid >= total && total > 0 {
		return everydayRead{}, false
	}
	r.Say += " on credit to " + who
	if paid > 0 {
		r.Say += ", paid " + evFigure(paid) + " " + how
	}
	return r, true
}

// evMoneyMoved is money out or in with nothing stocked in it. Cash said of
// money spent is kept: it is how a supplier was paid.
func evMoneyMoved(t string, parts []evPart, sums []evSum) (everydayRead, bool) {
	r, ok := evMoneyMovedOf(t, parts, sums)
	if ok && r.Action == "money.spent" && evRx(`(?i)\b(?:paid|pay|gave|give|settled)\b.*\bcash\b`).MatchString(t) && !strings.Contains(strings.ToLower(r.Say), "cash") {
		r.Say += " cash"
	}
	return r, ok
}

func evMoneyMovedOf(t string, parts []evPart, sums []evSum) (everydayRead, bool) {
	if evPaidFirst.MatchString(t) || evState.MatchString(t) || evAskedTo.MatchString(t) || evTheyPaid.MatchString(t) && !evWePaid(t) || len(sums) != 1 || slices.ContainsFunc(parts, func(p evPart) bool { return p.qty > 0 }) {
		return everydayRead{}, false
	}
	if evRx(`(?i)(?:^|\b(?:i|we)\s+(?:don\s+|just\s+)?)(?:sold|sell)\b`).MatchString(t) {
		return everydayRead{}, false // sold is money in
	}
	money := evFigure(sums[0].kobo)
	kobo := sums[0].kobo
	if m := evWePaidName.FindStringSubmatch(t); m != nil && !sums[0].each && !evOweWord.MatchString(t) {
		what := m[1]
		if f := evRx(`(?i)\bfor\s+([^,.;₦\d]{2,60}?)\s*$`).FindStringSubmatch(t); m[2] == "" && f != nil {
			m[2] = f[1] // "I paid Ali 5,000 cash for fuel"
		}
		if m[2] != "" {
			what = strings.TrimSpace(evNoWhat.ReplaceAllString(m[2], " ")) + " (" + m[1] + ")"
		}
		return evSpent(money, what, true)
	}
	switch {
	case evTill.MatchString(t) && evTillIn.MatchString(t) && !evRx(`(?i)\b(?:took|comot|removed?|from\s+(?:the\s+)?(?:till|drawer))\b`).MatchString(t):
		why := "till"
		if evIn.MatchString(t) {
			why = "my own money"
		}
		return evCash("in", money, why, true)
	case evTill.MatchString(t) && evTillOut.MatchString(t):
		why := "from the till"
		if m := evRx(`(?i)\b(?:for|to\s+buy|na\s+for)\s+([\p{L}][\p{L}' ]{2,60})$`).FindStringSubmatch(t); m != nil {
			why = "for " + m[1]
		}
		return evCash("out", money, why, true)
	case evIn.MatchString(t) || evRx(`(?i)\bown\s+money\b`).MatchString(t):
		return evCash("in", money, "my own money", true)
	case evTill.MatchString(t) || evNotOut.MatchString(t) || evOweWord.MatchString(t):
		return everydayRead{}, false
	}
	if !evCostIn.MatchString(t) && !evDeed.MatchString(t) {
		return everydayRead{}, false
	}
	// "gave them 2k each": for as many as were said.
	if sums[0].each {
		m := evPeopleN.FindStringSubmatch(t)
		if m == nil {
			return everydayRead{}, false
		}
		n, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil {
			n, _ = strconv.ParseInt(voiceSmallUnits[strings.ToLower(m[1])], 10, 64)
		}
		if n < 1 {
			return everydayRead{}, false
		}
		kobo *= n
	}
	// What for: the words with the money, and how it was paid, taken out.
	what := t[:sums[0].from] + " " + t[sums[0].to:]
	what = evNoWhat.ReplaceAllString(what, " ")
	what = strings.Trim(strings.Join(strings.Fields(evRx(`\s*[,.;]+\s*(?:[,.;]\s*)*`).ReplaceAllString(what, ", ")), " "), " ,.;")
	if r := []rune(what); len(r) > 80 {
		what = strings.TrimSpace(string(r[:80]))
	}
	if m := evTheyBought.FindStringSubmatch(what); m != nil {
		what = m[2] + " (" + m[1] + ")"
	}
	if what == "" {
		return everydayRead{}, false
	}
	return evSpent(invoicing.Naira(kobo), what, true)
}

var (
	// evAskedTo is a request, not what was done: "pay Tunde 50k", "abeg
	// send 5k give Kemi".
	evAskedTo = regexp.MustCompile(`(?i)^(?:pay|send|transfer|load|put|recharge|top\s*-?up|buy|sub|renew|help|let's|give)\b|\b(?:please|pls|abeg|help\s+me|you)\s+(?:pay|send|transfer|buy|load|renew|sub|give)\b`)
	// evTheyPaid is money someone else paid: no spending of the business.
	evTheyPaid = regexp.MustCompile(`(?i:\b(?:my|his|her|their)\s+[a-z]+\s+(?:(?:has|have|don|just)\s+)*(?:paid|sent|gave)\b)|(?:^|[.,]\s*|\band\s+)[\p{Lu}][\p{L}'-]+(?:\s+[\p{Lu}][\p{L}'-]*){0,3}\s+(?i:(?:has|have|had|don|just|finally)\s+)*(?i:paid|pay|sent|gave|settled|cleared)\b`)
	// evPaidOther is money paid to, or for, someone named.
	evPaidOther = regexp.MustCompile(`\b(?i:paid|pay|sent|gave)\s+(?i:for\s+)?[\p{Lu}][\p{Ll}]+`)
	// evTheyBought is something someone of the business bought for it.
	evTheyBought = regexp.MustCompile(`^` + evName + `\s+(?i:(?:has|don|just)\s+)*(?i:bought|buy)\s+(.{2,60})$`)
	// evState is how things are ("fuel is now 5k"), not what was spent.
	evState = regexp.MustCompile(`(?i)\b(?:is|are)\s+(?:now|about|like|₦?\d)|\bgo\s+up\b|\bgone\s+up\b|\bwent\s+up\b`)
	// evPaidFirst is "paid Tunde 5,000": who paid whom is not said.
	evPaidFirst = regexp.MustCompile(`^(?i:paid)\s+\p{Lu}`)
	evWePaidRe  = regexp.MustCompile(`(?i)\b(?:i|we)(?:'ve)?\s+(?:(?:have|don|just|also|already)\s+)*(?:paid|pay|sent|gave|give|settled)\b`)
)

func evWePaid(t string) bool { return evWePaidRe.MatchString(t) }

// evNoWhat are words around a payment that say nothing of what it was for.
var evNoWhat = regexp.MustCompile(`(?i)\b(?:(?:i|we)(?:'ve|\s+have|\s+don)?\s+(?:just\s+)?(?:paid|pay|settled|sent|send|gave|give|spent|bought|buy)(?:\s+(?:it|am|him|her|them))?|(?:the\s+)?(?:man|woman|electrician)\s+(?:has\s+)?(?:collect(?:ed)?)(?:\s+it)?|it\s+cost\s+(?:us|me)|paid|went\s+on|each|naira|by\s+transfer|transfer|in\s+cash|cash|pos|today|this\s+(?:morning|afternoon|evening)|come\s+na|na|again)\b`)

// everydayAsk is a question by what it names: a thing stocked, someone who
// owes, and what is asked of the day's sales or money.
func everydayAsk(t string, w everydayWorld) (everydayRead, bool) {
	low := strings.ToLower(strings.TrimRight(t, "?"))
	has := func(re string) bool { return evRx(`\b(?:` + re + `)\b`).MatchString(low) }
	read := func(say, action string) (everydayRead, bool) {
		return everydayRead{Say: strings.Join(strings.Fields(say), " "), Kind: "read", Action: action}, true
	}
	when := ""
	switch {
	case has(`last\s+month`):
		when = "last month"
	case has(`this\s+month`):
		when = "this month"
	case has(`compare\b.*\blast\s+week`), has(`this\s+week|(?:last|past)\s+(?:7|seven)\s+days|(?:from|since)\s+monday`):
		when = "this week"
	case has(`last\s+week`):
		when = "last week"
	case has(`today|since\s+morning|this\s+(?:morning|afternoon|evening)|tonight`):
		when = "today"
	case has(`yesterday`):
		when = "yesterday"
	}
	who := ""
	if w.owing != nil {
		for _, n := range w.owing() {
			if n != "" && regexp.MustCompile(`(?:^|[^\p{L}])`+regexp.QuoteMeta(strings.ToLower(n))+`(?:$|[^\p{L}])`).MatchString(low) {
				who = n
			}
		}
	}
	switch {
	case has(`running\s+low|run\s+low|low\s+on|finish\s+soon|need\s+to\s+(?:buy|restock|order)|almost\s+finish(?:ed)?`):
		return read("what is running low", "stock.low")
	case who != "" && has(`ow(?:e|es|ing)|paid|pay|invoice|debt|balance`):
		return read("how much does "+who+" owe", "owe.list")
	case has(`invoices?`) && has(`unpaid|not\s+paid|never\s+pay|past|due|overdue|late|pending|open|remain(?:ing)?`):
		return read("unpaid invoices", "money.invoices")
	case !evWeOwe.MatchString(low) && (has(`ow(?:e|es|ing)`) && has(`me|us|shop|customers?|people`) || has(`(?:hold(?:ing)?|with)\s+my\s+money`)):
		return read("who owes me", "owe.list")
	}
	if w.items != nil && !has(`profits?|gain`) {
		if parts := evParts(t, w.items()); len(parts) == 1 {
			name := parts[0].item.Name
			switch {
			case has(`how\s+many|still\s+have|remain(?:s|ing)?|left|dey\s+(?:shop|store|shelf)|in\s+(?:the\s+)?(?:shop|store|stock)`) && !has(`sold|sell`):
				return read("how many "+name, "stock.one")
			case has(`buy|bought|sold|sell`) && when != "":
				return read("what sold "+when, "sales.today")
			case has(`how\s+much|price`) && when == "":
				return read("how much is "+name, "stock.one")
			}
		}
	}
	switch {
	case has(`profits?|gain|vat|visit(?:ed|s|ors?)?|orders?|bookings?|riders?|staff|students?|school|payroll|tasks?|open(?:ed)?`):
		return everydayRead{}, false
	case has(`till|drawer|cash\s*box`) && has(`cash|money|how\s+much`):
		return read("cash in the till", "money.week")
	case has(`(?:my|our)\s+(?:account|wallet|bank)`) && has(`how\s+much|what|balance`):
		return read("my balance", "money.week")
	case has(`who`) && has(`paid|pay`):
		return read("who paid "+when, "money.week")
	case has(`spen[dt]|expenses?|comot|went\s+out|used\s+on`):
		if m := evRx(`\b(?:used|spen[dt])\s+(?:on|for)\s+([\p{L}]+)`).FindStringSubmatch(low); m != nil {
			return read("spent on "+m[1]+": "+when, "money.week")
		}
		return read("what did i spend "+when, "money.week")
	case has(`(?:move|sell|sold|go)(?:ing|s)?\s+(?:\w+\s+)?(?:most|pass|best|fast)|most|best\s+sell(?:er|ers|ing)`) && has(`goods|sell(?:s|ing|er|ers)?|sold|products?|items?|move`):
		return read("best sellers "+when, evSalesPage(strings.TrimSpace("best sellers "+when)))
	case has(`enter|came\s+in|come\s+in|collect(?:ed)?|received?|transfers?`) && has(`money|wetin|what|how\s+much`):
		return read("money in "+when, "money.week")
	case has(`who`) && has(`sold|sells?`):
		return read("who sold: "+when, evSalesPage(when))
	case evTheySold.MatchString(t):
		// Never the whole shop's sales as though one person's.
		r, ok := evSoldBy([]string{"", evTheySold.FindStringSubmatch(t)[1], when}, w)
		if !ok {
			return everydayRead{}, false
		}
		r.Action = evSalesPage(r.Say)
		return r, true
	case when != "" && has(`sales?|sell|sold|made|make|market|business|summary|sweet|dull|compare`):
		if when == "last month" {
			return read("what sold last month", "sales.week")
		}
		action := "sales.today"
		if strings.Contains(when, "week") || strings.Contains(when, "month") {
			action = "sales.week"
		}
		return read("sales "+when, action)
	}
	return everydayRead{}, false
}
