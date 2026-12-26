package api

import (
	"context"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// What was said, before anything is recorded from it (VT1,
// docs/spec/build-plan-voice-top-notch.md): the words as people type them,
// whether it happened, the day it was, and an amount far from the price.

// voiceToRead is a command's words to read, as people type them. A speech
// service ends its sentences with a full stop, writes small numbers in
// words ("four mudu"), thousands with no comma and naira with whatever
// sign it knows; the readers of typed words take none of those. What is
// kept and shown is as it was heard.
func voiceToRead(words string) string {
	words = voiceNameComma.ReplaceAllString(words, "$1 $2")
	return voiceStops(voiceOnce(voiceNaira(voiceCommas(voiceSmall(voiceOPay(understanding.SpokenNumbers(voiceShort(voiceSoldMe(voiceAnother(voiceTidy(words)))))))))))
}

// opayHeard are the ways a speech service writes "OPay" when it does not
// know it (the founder's test, 26 December 2026: "OP."). Not "OK", which
// people do say: the bank is then asked, OPay among the first.
const opayHeard = `(?:o[\s.'’-]{0,2}p(?:[\s.'’-]{0,2}(?:e|ay|ey))?|oh\s+pay|obey)`

var (
	// voiceOPayAfter is one right after an account number: never a name
	// (Ope is someone's).
	voiceOPayAfter = regexp.MustCompile(`(?i)(\d(?:[ -]?\d){9})[\s.,;:-]*` + opayHeard + `(\s*(?:$|[.,;!?])|\s+(?:for|bank)\b)`)
	voicePaysTo    = regexp.MustCompile(`(?i)\b(?:send|pay|transfer|account)\b`)
	// opayAlone is the whole answer to "which bank?".
	opayAlone = regexp.MustCompile(`(?i)^\s*` + opayHeard + `[\s.!?]*$`)
)

// voiceOPay writes OPay as it is written, where it was heard after an
// account number.
func voiceOPay(words string) string {
	if !voicePaysTo.MatchString(words) {
		return words
	}
	return voiceOPayAfter.ReplaceAllString(words, "$1 OPay$2")
}

// voiceNameComma is the pause heard after who an invoice is for ("Invoice
// Bisi, 2 cakes at 5,000").
var voiceNameComma = regexp.MustCompile(`(?i)^(\W*(?:please\s+)?(?:invoice|bill)\s+[\p{L}\p{M}'’-]+(?:\s+[\p{L}\p{M}'’-]+){0,2}),\s+([₦$£€]?\d|(?:an?|one|two|three|four|five|six|seven|eight|nine|ten|half)\s)`)

var (
	voiceUnitsWord = `(one|two|three|four|five|six|seven|eight|nine)`
	// voiceShortEnd is what follows an amount, never a thing counted.
	voiceShortEnd = `(\s*(?:$|[,.;!?])|\s+(?:naira|bucks|for|cash|transfer|pos|by|each|on|to|from|only|and)\b)`
	// voiceThousandFive: "one thousand five" is ₦1,500, as people say it.
	voiceThousandFive = regexp.MustCompile(`(?i)\b((?:[a-z]+[\s-])?[a-z]+)\s+thousand\s+` + voiceUnitsWord + voiceShortEnd)
	// voiceNineFive: "for nine five" is ₦9,500.
	voiceNineFive = regexp.MustCompile(`(?i)\b(for|at|cost|costs|paid|na|was)\s+(one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|thirteen|fourteen|fifteen|sixteen|seventeen|eighteen|nineteen)\s+` + voiceUnitsWord + voiceShortEnd)
	// voiceFigureThousand is a figure and a word: "250 thousand".
	voiceFigureThousand = regexp.MustCompile(`(?i)(^|[\s₦])(\d{1,3}(?:\.\d{1,2})?)\s+(hundred\s+thousand|thousand|million)\b`)
)

var (
	// voiceMillionsOf is "1 million 500 thousand", and voiceThousandsOf "5
	// thousand 500": one amount, half in figures.
	voiceMillionsOf  = regexp.MustCompile(`(?i)(^|[\s₦])(\d{1,3}(?:\.\d{1,3})?)\s+million\s+(?:and\s+)?(\d{1,3})\s+thousand\b`)
	voiceThousandsOf = regexp.MustCompile(`(?i)(^|[\s₦])(\d{1,3})\s+thousand\s+(?:and\s+)?(\d{3})\b`)
	// voiceMillionM is an amount written "1.2m": never a length ("2m of
	// lace"), so only where money stands.
	voiceMillionM = regexp.MustCompile(`(?i)(₦\s?|\b(?:for|at|spent|paid|owes?|is|cost|na|me|us)\s+)(\d{1,3}(?:\.\d{1,3})?)\s?m\b`)
)

// voiceShort writes amounts said short, or half in figures, in full.
func voiceShort(words string) string {
	two := func(re *regexp.Regexp, a, b float64) {
		words = re.ReplaceAllStringFunc(words, func(s string) string {
			m := re.FindStringSubmatch(s)
			x, errX := strconv.ParseFloat(m[2], 64)
			y, errY := strconv.ParseFloat(m[3], 64)
			if errX != nil || errY != nil {
				return s
			}
			return m[1] + strconv.FormatInt(int64(math.Round(x*a+y*b)), 10)
		})
	}
	two(voiceMillionsOf, 1_000_000, 1000)
	two(voiceThousandsOf, 1000, 1)
	words = voiceMillionM.ReplaceAllString(words, "$1$2 million")
	words = voiceThousandFive.ReplaceAllString(words, "$1 thousand $2 hundred$3")
	words = voiceNineFive.ReplaceAllString(words, "$1 $2 thousand $3 hundred$4")
	return voiceFigureThousand.ReplaceAllStringFunc(words, func(s string) string {
		m := voiceFigureThousand.FindStringSubmatch(s)
		n, err := strconv.ParseFloat(m[2], 64)
		if err != nil {
			return s
		}
		by := map[string]float64{"hundred": 100_000, "thousand": 1000, "million": 1_000_000}[strings.Fields(strings.ToLower(m[3]))[0]]
		return m[1] + strconv.FormatInt(int64(math.Round(n*by)), 10)
	})
}

// voiceSaidShort reports whether an amount was said short, so which it is
// was made out, not heard.
func voiceSaidShort(words string) bool {
	return voiceThousandFive.MatchString(words) || voiceNineFive.MatchString(words)
}

var (
	// voicePaidTail is how it was paid said as a sentence of its own
	// ("…at 45k each. Transfer.").
	voicePaidTail = regexp.MustCompile(`(?i)\.\s+((?:by\s+|in\s+)?(?:cash|transfer|pos|credit))([.\s]*)$`)
	// voiceInitials end in a full stop that is theirs ("B.C.", "8 a.m.").
	voiceInitials = regexp.MustCompile(`(?i)(?:^|\s)(?:[a-z]\.){2,}$`)
)

// voiceStops is words without the stops at their end; a question keeps
// its mark.
func voiceStops(words string) string {
	out := strings.TrimSpace(voicePaidTail.ReplaceAllString(words, ", $1"))
	if voiceInitials.MatchString(out) {
		return out
	}
	if cut := strings.TrimRight(out, " \t\r\n.,;:!"); cut != "" {
		return cut
	}
	return words
}

// voiceSmallUnits are the numbers SpokenNumbers leaves in words.
var voiceSmallUnits = map[string]string{"one": "1", "two": "2", "three": "3", "four": "4", "five": "5", "six": "6", "seven": "7",
	"eight": "8", "nine": "9", "ten": "10", "eleven": "11", "twelve": "12"}

var (
	voiceSmallRe = regexp.MustCompile(`(?i)\b(one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve)(\s+)([a-z]+)`)
	// voiceCounts come just before how many.
	voiceCounts = regexp.MustCompile(`(?i)\b(?:sold|sell|add|added|bought|buy|received|counted|used|lost|damaged|carry|carried|took|supplied|delivered|have|got|plus)\s+$`)
)

var (
	// voiceHeardTwo is "two" or "four" heard as the word that sounds like
	// it, where only how many can stand: "sold too bags of rice".
	voiceHeardTwo = regexp.MustCompile(`(?i)\b((?:sold|sell|bought|buy|add|added|received|counted)\s+)(too|to|for)\s+([a-z]+)`)
	// voiceBareHundred is "hundred mudu", said without its one.
	voiceBareHundred = regexp.MustCompile(`(?i)\b((?:sold|sell|bought|buy|add|added|received|counted)\s+(?:a\s+|one\s+|like\s+|about\s+)?)(hundred|thousand)\s+([a-z]+)`)
	// voiceSoldMeRe is something bought, told as the one who sold it: "they
	// sold me 2 bags for 80,000"; voiceWasSold, as the one it was sold to.
	voiceSoldMeRe = regexp.MustCompile(`(?i)^(\W*(?:(?:so|and|today|yesterday),?\s+)*)(?:(?:they|he|she|dem|e|the\s+(?:man|woman|supplier))|([\p{L}'’-]+(?:\s+[\p{L}'’-]+)?))\s+(?:(?:have|has|had|just|don)\s+)*(?:sold|sell)\s+(?:me|us)\s+(\S.*)$`)
	voiceWasSold  = regexp.MustCompile(`(?i)^(\W*)(?:i|we)\s+(?:was|were)\s+(?:just\s+)?sold\s+(\d|a\s|an\s|one\s|two\s|three\s|four\s|five\s|six\s|seven\s|eight\s|nine\s|ten\s)`)
)

// voiceSoldMe puts what was sold to the business as what it bought.
func voiceSoldMe(words string) string {
	if m := voiceSoldMeRe.FindStringSubmatch(words); m != nil {
		out := m[1] + "I bought " + m[3]
		if m[2] != "" {
			out = strings.TrimRight(out, " .,!") + " from " + m[2]
		}
		return out
	}
	return voiceWasSold.ReplaceAllString(words, "${1}I bought $2")
}

// voiceBilled is an invoice's words, whose small numbers are how many of
// each line ("invoice Bisi two cakes at 5,000").
var voiceBilled = regexp.MustCompile(`(?i)\b(?:invoice|bill)\s`)

// voiceSmall writes a small number as a figure where it says how many: a
// unit after it ("four mudu"), a word of selling or counting before it
// ("sold three wigs"), or an invoice's line. Any other stays a word ("the big one", "Seven Up").
func voiceSmall(words string) string {
	words = voiceHeardTwo.ReplaceAllStringFunc(words, func(s string) string {
		m := voiceHeardTwo.FindStringSubmatch(s)
		if understanding.UnitOne(m[3]) == "" {
			return s
		}
		n := "2"
		if strings.EqualFold(m[2], "for") {
			n = "4"
		}
		return m[1] + n + " " + m[3]
	})
	words = voiceBareHundred.ReplaceAllStringFunc(words, func(s string) string {
		m := voiceBareHundred.FindStringSubmatch(s)
		if understanding.UnitOne(m[3]) == "" {
			return s
		}
		n := "100"
		if strings.EqualFold(m[2], "thousand") {
			n = "1,000"
		}
		return m[1] + n + " " + m[3]
	})
	var b strings.Builder
	lines := voiceBilled.MatchString(words)
	for at := 0; ; {
		m := voiceSmallRe.FindStringSubmatchIndex(words[at:])
		if m == nil {
			b.WriteString(words[at:])
			return b.String()
		}
		num, next := strings.ToLower(words[at+m[2]:at+m[3]]), strings.ToLower(words[at+m[6]:at+m[7]])
		b.WriteString(words[at : at+m[2]])
		counts := num != "one" && next != "up" && (lines || voiceCounts.MatchString(words[:at+m[2]]))
		if understanding.UnitOne(next) != "" || counts {
			b.WriteString(voiceSmallUnits[num])
		} else {
			b.WriteString(words[at+m[2] : at+m[3]])
		}
		at += m[3]
	}
}

var (
	voiceBareFigure = regexp.MustCompile(`\d[\d,.]*`)
	// voiceNumbered come before a figure that names something, never how
	// much.
	voiceNumbered = regexp.MustCompile(`(?i)(?:\b(?:code|pin|otp|number|account|acct|order|room|plate|meter|invoice|no|id)\s*|[\w/#-]|\d\s+)$`)
	voiceDigitsOn = regexp.MustCompile(`^(?:\s+\d|[\w/-])`)
)

// voiceCommas writes a bare figure of thousands with its comma ("15000 for
// rice"), which the readers take for money. Phones, accounts, codes and
// years are left as they are, and so is one of two figures: which is the
// amount is still asked (VF9).
func voiceCommas(words string) string {
	if len(voiceBareFigure.FindAllStringIndex(words, 2)) > 1 {
		return words
	}
	var b strings.Builder
	last := 0
	for _, m := range voiceBareFigure.FindAllStringIndex(words, -1) {
		f := strings.TrimRight(words[m[0]:m[1]], ".,")
		end := m[0] + len(f)
		after := words[end:]
		n, err := strconv.ParseInt(f, 10, 64)
		year := n > 2000 && n < 2040 && n%100 != 0
		if err != nil || len(f) < 4 || len(f) > 7 || f[0] == '0' || year || voiceNumbered.MatchString(words[:m[0]]) ||
			voiceDigitsOn.MatchString(after) {
			continue
		}
		b.WriteString(words[last:m[0]])
		b.WriteString(strings.TrimPrefix(invoicing.Naira(n*100), "₦"))
		last = end
	}
	b.WriteString(words[last:])
	return b.String()
}

// voiceSigns are the signs a speech service writes for naira: a naira
// said is often heard as dollars.
var voiceSigns = regexp.MustCompile(`[$£€₤₱]\s*([1-9])`)

// voiceNaira writes money in naira, whatever sign it was heard with; one
// people do use here ($, £, €) is asked about (voiceOtherMoney).
// "90,000 naira cash" is ₦90,000 cash.
func voiceNaira(words string) string {
	return voiceSaidNaira.ReplaceAllString(voiceSigns.ReplaceAllString(words, "₦$1"), " ₦$1 $2")
}

var voiceSaidNaira = regexp.MustCompile(`(?i)\s₦?(\d[\d,.]*\s?k?)\s+naira[\s,]+((?:in\s+|by\s+)?(?:cash|transfer|pos|card)\b)`)

var voiceOtherSign = regexp.MustCompile(`[$£€]\s*[1-9]|(?i:\b(?:dollars?|pounds?\s+sterling|euros?)\b)`)

// voiceOtherMoney reports whether the words, as heard, give an amount in
// another country's money: it may be naira heard wrong, or may not.
func voiceOtherMoney(words string) bool { return voiceOtherSign.MatchString(words) }

// --- did it happen? ---

// voiceVerbs are the words that say each record made at once was done.
var voiceVerbs = map[string]string{
	"sales.sell":   `sell|sells|sold|selling`,
	"money.spent":  `spend|spends|spent|spending`,
	"money.cash":   `cash\s+(?:in|out)|put|take|took|remove|removed`,
	"owe.add":      `owe|owes|owed|owing`,
	"owe.paid":     `pay|pays|paid|paying|settle|settled`,
	"stock.add":    `receive|received|receiving|come|came|coming|arrive|arrived|arriving|restock|restocked|supply|supplied|buy|bought`,
	"stock.adjust": `spoil|spoils|spoilt|spoiled|damage|damaged|expire|expired|miss|missing|steal|stolen|break|broken|lose|lost|use|used|waste|wasted|throw|threw|consume|consumed|finish|finished`,
	"stock.count":  `count|counted|counting|have|has|is|are|remain|remains|remaining|left`,
	"buying.got":   `receive|received|deliver|delivered|get|got|come|came|arrive|arrived|bring|brought|supply|supplied`,
	"school.pay":   `pay|pays|paid|paying|bring|brings|brought|send|sent`,
}

const (
	// voiceBetween are the words that may stand between a word that says it
	// did not happen and the verb ("will probably also sell").
	voiceBetween = `(?:\s+(?:be|have|has|had|been|don|also|just|only|later|soon|still|even|probably|maybe|then|now|first|not|never|actually|really|quickly|go|come|to|get)){0,4}\s+`
	// voiceAhead: a plan, a wish, what is needed, and what was meant.
	voiceAhead = `(?:will|shall|would|could|should|might|may|must|can|gonna|wanna|wan|go|(?:want|wants|need|needs|plan|hope)(?:\s+to)?|` +
		`(?:about|used|yet|wanted|needed|plans|planned|planning|hopes|hoped|hoping|going|have|has|intend|intends|intended|like|love|expect|expects|expected|try|trying|tried|` +
		`supposed|promise|promises|promised|agree|agreed|ready|decide|decided|refuse|refused|fail|failed|forgot)\s+to|(?:i|we|you|he|she|e|they|dem|una)\s+for|let\s+(?:me|us|him|her|them)|let's|lemme|make\s+(?:i|we))`
	// voiceNever: it did not.
	voiceNever = `(?:no|not|never|cannot|can't|don't|didn't|doesn't|won't|wouldn't|couldn't|shouldn't|haven't|hasn't|hadn't|isn't|aren't|wasn't|weren't|didnt|dont|couldnt|cant|wont)`
	// voiceNear: it nearly did.
	voiceNear = `(?:almost|nearly|small\s+remain|remain\s+small)`
)

var (
	// voiceUndone: a word that says it did not happen, then the verb, for
	// each record made at once.
	voiceUndone = map[string]*regexp.Regexp{}
	// voiceVerbAt finds the verb, and voiceNotYetForm its forms that are
	// not of what is done.
	voiceVerbAt = map[string]*regexp.Regexp{}
	// voiceSuppose, in the verb's own clause: only if, or only imagined.
	voiceSuppose = regexp.MustCompile(`(?i)\b(?:if|unless|suppose|supposing|assuming|imagine|pretend|wish|dreamt|dreamed|in\s+case|as\s+soon\s+as|(?:until|before|once)\s+(?:i|we|he|she|they))\b`)
	// voiceWhenOpen starts a condition whose other half comes after a
	// comma ("If Bisi comes, I sell 2 bags").
	voiceWhenOpen = regexp.MustCompile(`(?i)^\s*(?:and\s+|but\s+|so\s+)?(?:if|when|whenever|once|unless|as\s+soon\s+as)\b`)
	voiceLater    = regexp.MustCompile(`(?i)\b(?:tomorrow|next\s+(?:week|month|year|time)|later\s+today|soon)\b`)
	// voiceDoneForm are the forms of a verb said of what is done.
	voiceDoneForm = regexp.MustCompile(`(?i)^(?:sold|spent|cash\s+(?:in|out)|took|removed|owe|owes|owed|owing|paid|settled|received|came|arrived|restocked|supplied|bought|added|spoilt|spoiled|damaged|expired|missing|stolen|broken|lost|used|wasted|threw|consumed|finished|counted|delivered|got|brought|sent|have|has|is|are|remain|remains|remaining|left)$`)
	// voiceClause ends one clause; "and" and "so" carry a plan on ("I will
	// go to market and sell 2 bags"), unless what follows is done.
	voiceClause  = regexp.MustCompile(`(?i)[,;:.!?]\s|\b(?:that|but|and|so|because|cos)\b`)
	voiceStop    = regexp.MustCompile(`(?i)[,;:.!?]\s|\b(?:that|but)\b`)
	voicePlanned = regexp.MustCompile(`(?i)(?:^|[^a-z'])` + voiceAhead + `\s|'(?:ll|d)\s`)
	voiceCurly   = strings.NewReplacer("’", "'", "‘", "'", "`", "'")
)

func init() {
	for id, verbs := range voiceVerbs {
		voiceUndone[id] = regexp.MustCompile(`(?i)(?:(?:^|[^a-z'])(?:` + voiceAhead + `|` + voiceNever + `|` + voiceNear + `)|'(?:ll|d))` + voiceBetween + `(?:` + verbs + `)\b`)
		voiceVerbAt[id] = regexp.MustCompile(`(?i)\b(?:` + verbs + `)\b`)
	}
}

// voicePlanOn starts with a verb of its own and no one doing it: after a
// plan and "and", the plan's too ("I will sell 2 bags and spend 5,000").
var voicePlanOn = regexp.MustCompile(`(?i)^(?:sell|spend|pay|receive|collect|count|buy|cash|put|take|remove|add|restock|use|settle|send|invoice)\b`)

// voiceOnePlan reports whether next goes on with the plan before it.
func voiceOnePlan(cur, next string) bool {
	return voicePlanOn.MatchString(strings.TrimSpace(next)) && voicePlanned.MatchString(voiceCurly.Replace(" "+cur))
}

var (
	// voiceBeforeSold is a story told before the sale ("I went to the bank
	// and sold 2 bags"): none of it was sold.
	voiceBeforeSold = regexp.MustCompile(`(?i)^.*\S\s+(?:i|we|he|she|they|and|then|but)\s+(?:(?:just|have|don|also|now|later|then|finally)\s+)*(sold\s+(?:the\s+|my\s+|our\s+|about\s+|only\s+)*(?:\d|[a-z]+\s).*)$`)
	// voiceTheLast says which of them, not another thing sold.
	voiceTheLast = regexp.MustCompile(`(?i)\b(sold\s+)(?:(?:the|my|our|her|his|their|last|remaining|other|first|final|about|like|only|another|exactly)\s+)+(\d)`)
)

// voiceSale is a sale's words from where it was sold, with nothing told
// around it taken for a thing sold ("1 went", "1 last").
func voiceSale(words string) string {
	if m := voiceBeforeSold.FindStringSubmatch(words); m != nil {
		words = "I " + m[1]
	}
	words = voiceTheLast.ReplaceAllString(words, "$1$2")
	if m := voiceSaleTo.FindStringSubmatch(words); m != nil && !strings.Contains(strings.ToLower(words), "credit") {
		words = m[1] + m[3] // told on the card, as a word not in the record
	}
	return words
}

// voiceInTheDay is when in the day a sale was, which its record does not
// keep and no product is named by ("3 bags of rice this morning for 135,000").
var voiceInTheDay = regexp.MustCompile(`(?i)(\S)\s+(?:(?:early\s+)?(?:in\s+the|this)\s+(?:morning|afternoon|evening)|just\s+now|not\s+long\s+ago)\b([\s,.]|$)`)

// voiceAnotherOf is one more of something: "another bag", "one more carton".
var voiceAnotherOf = regexp.MustCompile(`(?i)\b(?:another|(?:one|1)\s+more)\s+(\p{L}+)(\s+of\b|\s+\p{L})`)

// voiceAnother says "another bag of rice" as one bag of it.
func voiceAnother(words string) string {
	return voiceAnotherOf.ReplaceAllStringFunc(words, func(s string) string {
		if m := voiceAnotherOf.FindStringSubmatch(s); evIsUnit(m[1]) {
			return "1 " + m[1] + m[2]
		}
		return s
	})
}

// voiceNoThing is a name that is no thing's: words of the sentence, or
// money, left over from it.
var voiceNoThing = regexp.MustCompile(`(?i)\d[\d,]{2,}|₦|\b(?:for|cash|transfer|not|no|but|instead|each)\b`)

// voiceMuddled reports whether a sale names a thing that is no thing's
// name ("90,000 cash, not 80"): shown first, never recorded at once.
func voiceMuddled(sale *saleChat) bool {
	return sale != nil && slices.ContainsFunc(sale.Unlisted, voiceNoThing.MatchString)
}

const (
	voiceNotRecorded = " · Not recorded: it has not happened"
	// Given back, not come in (voiceGaveBack).
	voiceNotCameIn = " · Not recorded: that is money given back, not money in"
	voiceNotOwed   = " · Not added to your books: Taskiem keeps who owes you, and what you owe suppliers only from the goods you received"
)

// voiceRecords reports whether a reading, whole or lacking a value, is of
// a record made at once.
func voiceRecords(kind, action string, rd voiceReading) bool {
	return (kind == "at_once" || kind == "unsure") && voiceAtOnce[action] || kind == "" && rd.ok && voiceAtOnce[rd.a.ID]
}

// voiceTin is a can of something, not what someone can do ("1 can sold for
// 500").
var voiceTin = regexp.MustCompile(`(?i)\b(\d+|a|one|the|per|each)\s+can\b`)

var voiceCounting = regexp.MustCompile(`(?i)\b(?:count|counted|counting)\b`)

// voiceAskedFor is money someone asks for, not spent: "the maths teacher is
// asking for salary advance, 30k".
var voiceAskedFor = regexp.MustCompile(`(?i)\b(?:is|are|was|dey|keeps?|kept)\s+(?:still\s+)?(?:asking|begging|requesting)\s+(?:me\s+|us\s+)?for\b`)

// voiceGaveBack is money given back to who had paid, which is not come in:
// "Ngozi paid us twice so I returned her five thousand".
var voiceGaveBack = regexp.MustCompile(`(?i)\b(?:i|we)\s+(?:(?:have|just|don|also|had\s+to)\s+)*(?:return(?:ed)?|refund(?:ed)?|g[ai]ve\s+(?:back|\S+\s+back)|sent\s+(?:back|\S+\s+back))\b`)

// voiceNobody is an order that nobody do it ("make nobody sell on credit").
var voiceNobody = regexp.MustCompile(`(?i)^\W*(?:abeg\s+|please\s+)?(?:make\s+(?:nobody|no\s+one|dem\s+no|una\s+no)|nobody\s+should|don't\s+let|no\s+let)\b`)

// voiceNotDone reports whether words that would be recorded at once as
// action say something that has not happened: a plan ("I will sell"), a
// condition ("if I sell"), a near miss ("almost sold"), or a no ("couldn't
// sell"). Only what is said of the record's own verb counts: "sold 2 bags,
// Bisi will pay tomorrow" is a sale, and "I want to record that I sold 2
// bags" too.
func voiceNotDone(words, action string) bool {
	at, ok := voiceVerbAt[action]
	if !ok {
		return false
	}
	if voiceNobody.MatchString(words) || action == "money.spent" && voiceAskedFor.MatchString(words) ||
		(action == "owe.paid" || action == "money.cash" || action == "school.pay") && voiceGaveBack.MatchString(words) {
		return true
	}
	w := voiceTin.ReplaceAllString(voiceCurly.Replace(words), "$1 tin")
	var m []int
	if action == "stock.count" {
		// "I have to count 18 bags": counting, not having.
		m = voiceCounting.FindStringIndex(w)
	}
	if m == nil {
		if m = at.FindStringIndex(w); m == nil {
			return false
		}
	}
	done := voiceDoneForm.MatchString(w[m[0]:m[1]])
	// The verb's clause, up to the verb.
	from, ends := 0, voiceClause
	if !done {
		ends = voiceStop
	}
	for _, c := range ends.FindAllStringIndex(w[:m[0]], -1) {
		from = c[1]
	}
	if voiceUndone[action].MatchString(w[from:m[1]]) || voiceSuppose.MatchString(w[from:m[0]]) {
		return true
	}
	// "sell", "pay": people also say what they did so ("I sell 2 bags"),
	// unless it is planned, for later, or hangs on something.
	return !done && (voicePlanned.MatchString(w[from:m[0]]) || voiceLater.MatchString(w) || voiceWhenOpen.MatchString(w))
}

// --- the day ---

var (
	voiceDayAgo = regexp.MustCompile(`(?i)[\s,]*\b(the\s+day\s+before\s+yesterday|day\s+before\s+yesterday|yesterday(?:\s+(?:morning|afternoon|evening|night))?|last\s+night|(?:on|last)\s+(monday|tuesday|wednesday|thursday|friday|saturday|sunday)|(\d{1,2}|a|one|two|three|four|five|six|seven|eight|nine|ten)\s+days?\s+ago)\b[\s,]*`)
	// voiceDayLoose is a time past that names no one day.
	voiceDayLoose = regexp.MustCompile(`(?i)[\s,]*\b(last\s+(?:week|month|year)|(?:some|a\s+few)\s+(?:days?|weeks?)\s+ago|a\s+week\s+ago|\d{1,2}\s+(?:weeks?|months?)\s+ago|the\s+other\s+day|on\s+the\s+\d{1,2}(?:st|nd|rd|th)|(?:on\s+)?(?:the\s+)?\d{1,2}(?:st|nd|rd|th)?\s+(?:of\s+)?(?:january|february|march|april|may|june|july|august|september|october|november|december))\b[\s,]*`)
)

// voiceDaysOwn follows a day a thing is of ("yesterday's delivery"): not
// the day the record is.
var voiceDaysOwn = regexp.MustCompile(`^['’]s\b`)

// voicePayDay is what the weekday after it is for: when the rest will be
// paid ("she will pay the balance on Friday"), not when it was sold.
var voicePayDay = regexp.MustCompile(`(?i)(?:\b(?:will|go|going\s+to|to|must|should|promised)|'ll)\s+(?:come\s+(?:and\s+)?)?(?:pay|bring|balance|settle|drop|give|send|return|collect|clear)\b[^.;]*$|\b(?:balance|the\s+rest|remaining)\s+(?:is\s+|na\s+|by\s+)?$`)

// voiceDay is the day a record was said to be of ("yesterday", "on
// Monday", "3 days ago"), at the time of day it was said, and the words
// without it; phrase is the day as said, "" for today. A time that names
// no one day ("last week") gives a phrase and no day.
func voiceDay(words string, said time.Time) (rest, phrase string, on time.Time) {
	if said.IsZero() {
		said = time.Now()
	}
	cut := func(m []int) string {
		a, b := strings.TrimSpace(words[:m[0]]), strings.TrimSpace(words[m[1]:])
		return strings.TrimSpace(a + " " + b)
	}
	if m := voiceDayAgo.FindStringSubmatchIndex(words); m != nil && !voiceDaysOwn.MatchString(words[m[1]:]) && (m[4] < 0 || !voicePayDay.MatchString(words[:m[0]])) {
		phrase = strings.ToLower(words[m[2]:m[3]])
		back := 1
		switch {
		case strings.Contains(phrase, "day before"):
			back = 2
		case m[4] >= 0:
			day := strings.ToLower(words[m[4]:m[5]])
			now := said.In(storefront.Lagos).Weekday()
			back = 0
			for d := range 7 {
				if strings.EqualFold(time.Weekday((int(now)-d+7)%7).String(), day) {
					back = d
				}
			}
			if back == 0 && strings.HasPrefix(phrase, "last") {
				back = 7
			}
		case m[6] >= 0:
			n := strings.ToLower(words[m[6]:m[7]])
			if w := voiceSmallUnits[n]; w != "" {
				n = w
			}
			if back, _ = strconv.Atoi(n); n == "a" {
				back = 1
			}
		}
		if back == 0 {
			// "on Thursday", said on a Thursday: today.
			return cut(m), "", time.Time{}
		}
		return cut(m), phrase, said.AddDate(0, 0, -back)
	}
	if m := voiceDayLoose.FindStringSubmatchIndex(words); m != nil {
		return cut(m), strings.ToLower(words[m[2]:m[3]]), time.Time{}
	}
	return words, "", time.Time{}
}

// voiceDated are the records kept under the day they were of; any other
// said of another day is asked about, as it would go under today.
var voiceDated = map[string]bool{"sales.sell": true, "money.spent": true, "money.cash": true}

// --- a price far from the item's ---

// voicePrices are the prices of the things in the sale the chat is asking
// about, by their ids.
func (s *Server) voicePrices(ctx context.Context, c *chat) map[string]int64 {
	out := map[string]int64{}
	_, items, err := s.stockItems(s.waTablesCtx(ctx, c), c.tenant.ID)
	if err != nil {
		return out
	}
	for _, it := range items {
		if it.PriceKobo != nil {
			out[it.ID] = *it.PriceKobo
		}
	}
	return out
}

// voiceOddPrice reports whether a sale's total is far from its things'
// own prices (under a fifth, or over five times), and the total most
// likely meant: thousands left unsaid ("for 45"), or noughts too many. 0
// when none fits. A sale of anything with no price is not judged.
func voiceOddPrice(sale *saleChat, prices map[string]int64) (odd bool, meant int64) {
	if sale == nil || sale.AmountKobo == nil || *sale.AmountKobo <= 0 || len(sale.Lines) == 0 {
		return false, 0
	}
	var list int64
	for _, l := range sale.Lines {
		p := prices[l.ItemID]
		if p <= 0 || l.Quantity <= 0 {
			return false, 0
		}
		list += p * l.Quantity
	}
	got := *sale.AmountKobo
	if len(sale.Lines) == 1 && sale.Lines[0].Quantity >= 2 {
		// "Sold 4 bags for 45k", at ₦45,000 a bag: the price of one.
		if one := prices[sale.Lines[0].ItemID]; got*4 >= one*3 && got*3 <= one*4 {
			return true, got * sale.Lines[0].Quantity
		}
	}
	if got*5 >= list && got <= list*5 {
		return false, 0
	}
	near := func(k int64) bool { return k*2 >= list && k <= list*2 }
	tries := []int64{got * 1000, got * 100, got * 10}
	if len(sale.Lines) == 1 {
		// "Sold 6 bags for 45,000": the price of one.
		tries = append([]int64{got * sale.Lines[0].Quantity}, tries...)
	}
	if got > list {
		tries = []int64{got / 10, got / 100, got / 1000}
	}
	if i := slices.IndexFunc(tries, near); i >= 0 {
		return true, tries[i]
	}
	return true, 0
}
