package api

// What is said about the last thing said (docs/spec/voice.md §43, VT4):
// the sentences that undo it, put it right, say it again for something
// else, or ask what it was, and how a correction is put into the words of
// the record. Nothing here reads or writes anything: voice_follow.go does.

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/israel-duff/taskiem/engine/stock"
)

var (
	// voiceFixLead starts a correction: "no", "sorry", "I mean".
	voiceFixLead = regexp.MustCompile(`(?i)^(?:no+(?:\s+o)?|nope|nah|sorry|oops|wait|hold\s+on|actually|i\s+mean(?:t)?(?:\s+to\s+say)?|correction|(?:(?:it|that|e)\s+(?:is|was|be|'s)\s+)?(?:a\s+)?(?:my\s+)?mistake|(?:i\s+)?(?:made|make)\s+(?:a\s+)?mistake|that(?:'s|\s+is|\s+was)\s+(?:wrong|not\s+(?:right|correct))|(?:it|e)(?:'s|\s+is|\s+was)\s+(?:wrong|not\s+(?:right|correct))|please|pls|abeg|oga|ah+|oh+|and|so|but|okay|ok)(?:[\s,.;:!-]+|$)`)
	// voiceFixSaid are the leads that say something was wrong.
	voiceFixSaid = regexp.MustCompile(`(?i)\b(?:sorry|oops|mean|meant|correction|mistake|wrong|not\s+(?:right|correct))\b`)
	voiceFixNo   = regexp.MustCompile(`(?i)\b(?:no+|nope|nah)\b`)
	// voiceFixTo says what is to be changed, and to what: "it was", "make
	// it", "change that to".
	voiceFixTo = regexp.MustCompile(`(?i)^(?:(?:change|correct|edit|update|fix|make|turn)\s+(?:that|it|am|this|the\s+(?:last\s+(?:one|sale|record|thing)|amount|price|total|quantity|number|sale|name|customer))(?:\s+(?:to|be|as|into))?|(?:it|that|e|the\s+(?:amount|price|total|quantity|number))\s+(?:was|should\s+(?:be|have\s+been)|suppose(?:d)?\s+(?:to\s+)?be)|na)\s+`)
	// voiceFixOf says which record it changes: "the count was", "change the
	// sale to".
	voiceFixOf = regexp.MustCompile(`(?i)^(?:(?:change|correct|edit|update|fix|make)\s+(?:the|that|my)\s+(?:last\s+)?(count|stock|sale|expense|spending|debt|payment)\s+(?:to|be|into)|(?:the|that|my)\s+(?:last\s+)?(count|stock|sale|expense|spending|debt|payment)\s+(?:was|is|should\s+(?:be|have\s+been)))\s+`)
	// voiceFixToNo are said so only after "no" or "sorry": alone they say
	// something new ("it's 5k", "I sold 3 bags").
	voiceFixToNo = regexp.MustCompile(`(?i)^(?:it's|that's|it\s+is|that\s+is|(?:he|she|they)\s+(?:paid|pay)(?:\s+(?:with|by|in))?|i\s+(?:said|say|meant)|for)\s+`)
	voiceFixPaid = regexp.MustCompile(`(?i)^(?:he|she|they)\s+(?:paid|pay)(?:\s+(?:with|by|in))?\s+(?:by\s+|with\s+|in\s+)?(cash|(?:bank\s+)?transfer|pos)$`)
	// voiceFixAsks asks for a change and does not say what.
	voiceFixAsks = regexp.MustCompile(`(?i)^(?:(?:please|abeg|no|sorry)[\s,.]+)*(?:(?:change|correct|edit|fix)\s+(?:that|it|am|this|the\s+last\s+(?:one|sale|record|thing))|(?:(?:that|it|e)(?:'s|\s+is|\s+was)\s+)?(?:wrong|not\s+(?:right|correct|cash|(?:a\s+)?(?:bank\s+)?transfer|pos)|a\s+mistake)|i\s+(?:made|make)\s+(?:a\s+)?mistake)$`)

	voiceFixNotFirst = regexp.MustCompile(`(?i)^(?:not|no\s+be)\s+(.+?)(?:\s*,\s*(?:but\s+|na\s+|it's\s+|it\s+was\s+)?|\s+(?:but|na)\s+)(.+)$`)
	voiceFixNotLast  = regexp.MustCompile(`(?i)[\s,]+(?:and\s+)?(?:not|no\s+be|instead\s+of|rather\s+than)\s+(.+)$`)
	voiceFixFromTo   = regexp.MustCompile(`(?i)^from\s+(.+?)\s+to\s+(.+)$`)

	voiceFixCredit = regexp.MustCompile(`(?i)\s*\b(?:on\s+)?credit(?:\s+(?:to|for)\s+([\p{L}][\p{L}' .-]*))?\s*$`)
	voiceFixHow    = regexp.MustCompile(`(?i)\s*\b(?:(?:in|by|with|via|through)\s+)?(cash|(?:bank\s+)?transfer|pos)\b\s*`)
	voiceFixMoney  = regexp.MustCompile(`(?i)(?:\b(for|at)\s+)?(₦\s?\d[\d,]*(?:\.\d+)?\s?k?|\d[\d,]*(?:\.\d+)?\s?k\b|\d[\d,]*(?:\.\d+)?(?:\s+naira\b)|\d[\d,]*(?:\.\d+)?)(\s+naira\b)?(\s*(?:each|apiece|per\s+\p{L}+|a\s+piece|one\s+one)\b)?`)
	voiceFixCount  = regexp.MustCompile(`(?i)\b` + evCount + `\s+(\p{L}+)`)
	voiceFixFill   = regexp.MustCompile(`(?i)^(?:(?:of|for|the|to|at|was|it|actually|only|just|in|all|sorry|please|abeg|o|sha|and)[\s,.]+)+|(?:[\s,.]+(?:of|for|actually|sorry|please|abeg|o|oh|sha|jare|in\s+all|altogether|and|but))+$`)
	voiceFixDigits = regexp.MustCompile(`^\d[\d,]*$`)
	voiceFixMeant  = regexp.MustCompile(`(?i)\b(?:mean|meant|correction|mistake|wrong)\b`)
	voiceFixMore   = regexp.MustCompile(`(?i)[.;]\s+\S|\b(?:sold|spent|paid|pay|owes?|bought|received|gave|remind|send|tell)\b`)
	voiceFixTook   = regexp.MustCompile(`(?i)^(\p{L}[\p{L}'-]*(?:\s+\p{L}[\p{L}'-]*)?)\s+(?:took|take|bought|buy|carried|carry|collected|collect|had)\s+(?:it|am|that|them|this)\s+(?:on\s+|for\s+)?credit$`)
)

// voiceFix is a correction as said: what it says it should be.
type voiceFix struct {
	// sure: said to be a correction ("no", "sorry", "change that to"), not
	// only shaped like one.
	sure bool
	// wrong: said to put something wrong right ("sorry", "I mean", "no").
	wrong bool
	count string // "3", "half a"
	unit  string
	kobo  int64
	each  bool
	bare  int64 // a number that may be how many or how much
	how   string
	who   string // on credit to them
	day   string
	rest  string // the words left: a thing, a name
	not   string // what it was not
	// named: said to be what it was ("it was diesel", "I mean Tunde"), so
	// a name not known yet is taken too.
	named bool
	// kind is what it is said to be of ("the count was 25"): a record's.
	kind string
	// again: one more of the last thing sold ("another one").
	again bool
	whole string // all of it after the lead, as said
}

// value reports whether anything is said that it should be.
func (f voiceFix) value() bool {
	return f.count != "" || f.kobo > 0 || f.bare > 0 || f.how != "" || f.day != "" || f.rest != ""
}

// readVoiceFix reads words as a correction. False when they are none.
func readVoiceFix(words string) (voiceFix, bool) {
	t := strings.Trim(voiceToRead(strings.Join(strings.Fields(voiceCurly.Replace(words)), " ")), " .,!;:")
	if t == "" || strings.HasSuffix(t, "?") {
		return voiceFix{}, false
	}
	var f voiceFix
	no, comma, to, meant := false, false, false, false
	for {
		m := voiceFixLead.FindString(t)
		if m == "" || len(m) >= len(t) {
			break
		}
		no = no || voiceFixNo.MatchString(m)
		f.wrong = f.wrong || voiceFixSaid.MatchString(m)
		comma = comma || strings.ContainsAny(m, ",.;:!")
		meant = meant || voiceFixMeant.MatchString(m)
		t = t[len(m):]
	}
	f.wrong = f.wrong || no
	f.whole = t
	if m := voiceFixTook.FindStringSubmatch(t); f.wrong && m != nil {
		// "No, Bisi took it on credit."
		t = "on credit"
		if !voicePronoun[strings.ToLower(m[1])] {
			t += " to " + m[1]
		}
	}
	if m := voiceFixOf.FindStringSubmatch(t); m != nil && len(m[0]) < len(t) {
		f.kind = map[string]string{"count": "stock", "stock": "stock", "sale": "sale", "expense": "money", "spending": "money", "debt": "debt", "payment": "payment"}[strings.ToLower(m[1]+m[2])]
		t, to = t[len(m[0]):], true
	} else if m := voiceFixTo.FindString(t); m != "" && len(m) < len(t) {
		t, to = t[len(m):], true
	} else if m := voiceFixPaid.FindStringSubmatch(t); m != nil {
		t, to = m[1], true
	} else if m := voiceFixToNo.FindString(t); f.wrong && m != "" && len(m) < len(t) {
		t, to = t[len(m):], true
	}
	if !f.wrong && !to {
		return voiceFix{}, false
	}
	t = " " + strings.Trim(t, " ,.")
	if m := voiceFixNotFirst.FindStringSubmatch(strings.TrimSpace(t)); m != nil {
		f.not, t = m[1], m[2]
	} else if m := voiceFixFromTo.FindStringSubmatch(strings.TrimSpace(t)); m != nil {
		f.not, t = m[1], m[2]
	} else if m := voiceFixNotLast.FindStringSubmatchIndex(t); m != nil {
		f.not, t = t[m[2]:m[3]], t[:m[0]]
	}
	f.not = strings.Trim(voiceFixFill.ReplaceAllString(f.not, ""), " ,.")
	f.sure = f.wrong || to
	// With more said after it, that is another thing of its own.
	f.named = f.wrong && (to || meant) && !voiceFixMore.MatchString(t)
	if rest, day := voiceFixDay(t); day != "" {
		t, f.day = rest, day
	}
	f.values(t)
	if !f.value() {
		return f, false
	}
	// "no cash", "no rice": there is none, not what it was.
	if no && !comma && !to && f.not == "" && f.count == "" && f.kobo == 0 && f.bare == 0 {
		return f, false
	}
	return f, true
}

// voiceFixDay takes the day out of a correction.
func voiceFixDay(t string) (rest, day string) {
	m := voiceDayAgo.FindStringSubmatchIndex(t)
	if m == nil {
		return t, ""
	}
	return strings.TrimSpace(t[:m[0]] + " " + t[m[1]:]), strings.ToLower(t[m[2]:m[3]])
}

// values reads what is said it should be: how it was paid, how much, how
// many; the words left are kept as they are.
func (f *voiceFix) values(t string) {
	t = strings.TrimSpace(t)
	if m := voiceFixCredit.FindStringSubmatchIndex(t); m != nil {
		f.how = "credit"
		if m[2] >= 0 {
			f.who = strings.TrimSpace(t[m[2]:m[3]])
		}
		t = t[:m[0]]
	} else if m := voiceFixHow.FindStringSubmatchIndex(t); m != nil {
		how := strings.ToLower(t[m[2]:m[3]])
		if strings.HasSuffix(how, "transfer") {
			how = "transfer"
		}
		f.how, t = how, strings.TrimSpace(t[:m[0]]+" "+t[m[1]:])
	}
	// How many: a number and what it counts, never money ("5000 naira").
	if m := voiceFixCount.FindStringSubmatchIndex(t); m != nil {
		n, w := t[m[2]:m[3]], t[m[4]:m[5]]
		lw := strings.ToLower(w)
		money := lw == "naira" || lw == "k" || lw == "each" || lw == "per" || lw == "apiece" || lw == "a" || lw == "thousand" ||
			m[0] > 0 && strings.HasSuffix(t[:m[0]], "₦") || lw == "for" || lw == "at" || lw == "in" || lw == "and"
		letter := !strings.ContainsAny(n, "0123456789")
		if !money && (evIsUnit(w) || !letter && lw != "o") {
			f.count = n
			end := m[5]
			if evIsUnit(w) {
				f.unit = lw
			} else {
				end = m[4]
			}
			t = strings.TrimSpace(t[:m[0]] + " " + strings.TrimPrefix(strings.TrimSpace(t[end:]), "of "))
		}
	}
	if m := voiceFixMoney.FindStringSubmatchIndex(t); m != nil {
		raw := strings.ReplaceAll(t[m[4]:m[5]], " ", "")
		raw = strings.TrimSuffix(strings.ToLower(raw), "naira")
		if k, ok := parseKobo(raw); ok {
			f.each = m[8] >= 0
			marked := m[2] >= 0 || m[6] >= 0 || f.each || !voiceFixDigits.MatchString(raw) || strings.HasSuffix(strings.ToLower(t[m[4]:m[5]]), "naira")
			if n := k / 100; !marked && f.count == "" && k%100 == 0 {
				f.bare = n
			} else {
				f.kobo = k
			}
			t = strings.TrimSpace(t[:m[0]] + " " + t[m[1]:])
		}
	}
	f.rest = strings.Trim(voiceFixFill.ReplaceAllString(strings.Trim(t, " ,."), ""), " ,.")
	if voiceFixFill.MatchString(f.rest + " x") {
		f.rest = ""
	}
	if n, ok := voiceSmallNumbers[strings.ToLower(f.rest)]; ok && f.count == "" && f.kobo == 0 && f.bare == 0 {
		f.bare, f.rest = n, "" // "make it two"
	}
}

// voiceFacts are what a record's words say, as the reader read them.
type voiceFacts struct {
	action string
	kobo   int64
	who    string
	// thing reports whether a name is of a thing stocked; person, whether
	// it is a customer's.
	thing, person func(string) bool
}

// voiceNum is a number in a record's words: how many of something, or how
// much.
type voiceNum struct {
	from, to int
	n        int64
	kobo     int64 // when it is money
	each     bool
	eachTo   int
	unit     string // when it counts
	unitTo   int
	after    string // the words after it
}

var (
	voiceNumAt   = regexp.MustCompile(`(?i)₦?\s?\d[\d,]*(?:\.\d+)?(?:\s?k\b)?`)
	voiceNumEach = regexp.MustCompile(`(?i)^\s*(?:naira\s+)?(?:each|apiece|per\s+\p{L}+|a\s+piece)\b`)
	voiceNumWord = regexp.MustCompile(`^\s+(\p{L}+)`)
	voiceNumA    = regexp.MustCompile(`(?i)\b(half(?:\s+of)?(?:\s+an?)?|an?|one)\s+(\p{L}+)`)
	voicePartOf  = regexp.MustCompile(`(?i),\s*paid\s+$`)
	voiceAtEnd   = regexp.MustCompile(`(?i)\b(?:for|at|₦)\s*$`)
)

// voiceNums are the numbers in a record's words, in order; what was paid
// of a sale on credit apart from the rest.
func voiceNums(as string, kobo int64) (counts, sums []voiceNum, part *voiceNum) {
	for _, m := range voiceNumAt.FindAllStringIndex(as, -1) {
		raw := strings.TrimSpace(as[m[0]:m[1]])
		from := m[0] + strings.Index(as[m[0]:m[1]], raw)
		if from > 0 && as[from-1] != ' ' && as[from-1] != '-' && as[from-1] != ',' && as[from-1] != '(' {
			continue // a code or a size ("50kg" is one too, below)
		}
		x := voiceNum{from: from, to: m[1], after: as[m[1]:]}
		if x.after != "" && regexp.MustCompile(`^\p{L}`).MatchString(x.after) {
			continue
		}
		k, _ := parseKobo(strings.ReplaceAll(raw, " ", ""))
		x.n = k / 100
		if w := voiceNumWord.FindStringSubmatchIndex(x.after); w != nil && evIsUnit(x.after[w[2]:w[3]]) {
			x.unit, x.unitTo = strings.ToLower(x.after[w[2]:w[3]]), x.to+w[3]
		}
		if e := voiceNumEach.FindStringIndex(x.after); e != nil {
			x.each, x.eachTo = true, x.to+e[1]
		}
		marked := strings.ContainsAny(strings.ToLower(raw), "₦k") || voiceAtEnd.MatchString(as[:from]) || x.each
		if x.unit == "" && k > 0 && (marked || k == kobo) {
			x.kobo = k
		}
		switch {
		case voicePartOf.MatchString(as[:from]):
			x.kobo = k
			part = &x
		case x.kobo > 0:
			sums = append(sums, x)
		default:
			counts = append(counts, x)
		}
	}
	if len(counts) == 0 {
		for _, m := range voiceNumA.FindAllStringSubmatchIndex(as, -1) {
			if evIsUnit(as[m[4]:m[5]]) {
				counts = append(counts, voiceNum{from: m[2], to: m[3], n: 1, unit: strings.ToLower(as[m[4]:m[5]]), unitTo: m[5], after: as[m[3]:]})
			}
		}
	}
	return counts, sums, part
}

// voiceNearer reports whether n is nearer a than b, as figures are: by how
// many times one is of the other.
func voiceNearer(n, a, b int64) bool {
	far := func(x int64) float64 {
		if x <= 0 {
			return math.Inf(1)
		}
		return math.Abs(math.Log(float64(n) / float64(x)))
	}
	return far(a) <= far(b)
}

// voiceFixed is a record's words with a correction in them.
type voiceFixed struct {
	words string
	// alt is what the total comes to at the price each was sold for, when
	// only how many was put right: asked, as either may be meant.
	alt int64
	// same: it was so already.
	same bool
}

// voiceHowKept are the records that keep how they were paid.
var voiceHowKept = map[string]bool{"sales.sell": true, "owe.paid": true}

// voiceApplyFix puts a correction into the words of a record. False when
// it is not clear what it changes there.
func voiceApplyFix(as string, x voiceFacts, f voiceFix) (voiceFixed, bool) {
	was := as
	counts, sums, part := voiceNums(as, x.kobo)
	// A number alone: how many, or how much, whichever it is nearer; what
	// it was not says which.
	if f.bare > 0 {
		var old, sum int64
		if len(counts) > 0 {
			old = counts[0].n
		}
		if len(sums) > 0 {
			sum = sums[0].kobo / 100
		}
		not, _ := strconv.ParseInt(strings.ReplaceAll(f.not, ",", ""), 10, 64)
		many := old > 0 && voiceNearer(f.bare, old, sum)
		if not > 0 && not == old {
			many = true
		} else if not > 0 && not == sum {
			many = false
		}
		if many {
			f.count = strconv.FormatInt(f.bare, 10)
		} else {
			// "change that to 6", of ₦5,000: six thousand.
			if sum >= 1000 && f.bare < 1000 && voiceNearer(sum, f.bare*1000, f.bare) {
				f.bare *= 1000
			}
			f.kobo = f.bare * 100
		}
		f.bare = 0
	}
	type edit struct {
		from, to int
		with     string
	}
	var edits []edit
	notKobo, _ := parseKobo(strings.ReplaceAll(f.not, " ", ""))
	var alt int64

	if f.count != "" {
		at := -1
		switch {
		case len(counts) == 1:
			at = 0
		case len(counts) > 1:
			var fit []int
			for i, c := range counts {
				unit := f.unit != "" && stock.Singular(f.unit) == stock.Singular(c.unit)
				thing := f.rest != "" && voiceWordIn(voiceUpTo(c.after), f.rest)
				if n, _ := voiceQuantity(f.not); f.not != "" && regexp.MustCompile(`^\d`).MatchString(f.not) && n != c.n {
					continue
				}
				if thing || f.rest == "" && (unit || f.unit == "" && f.not != "") {
					fit = append(fit, i)
				}
			}
			if len(fit) != 1 {
				return voiceFixed{}, false
			}
			at = fit[0]
		case x.action == "sales.sell" || x.action == "stock.add":
			// Said with no number: put before what it was.
			m := regexp.MustCompile(`(?i)^(.*?\b(?:sold|sell|add|got|received|bought)\s+)(?:the\s+|some\s+)?`).FindStringSubmatchIndex(as)
			if m == nil {
				return voiceFixed{}, false
			}
			with := f.count + " "
			if f.unit != "" {
				with += f.unit + " of "
			}
			edits = append(edits, edit{m[3], m[1], with})
		default:
			return voiceFixed{}, false
		}
		if at >= 0 {
			c := counts[at]
			to, with := c.to, f.count
			if f.unit != "" && c.unit != "" {
				to, with = c.unitTo, f.count+" "+f.unit
			} else if f.unit != "" {
				with += " " + f.unit + " of"
			}
			edits = append(edits, edit{c.from, to, with})
			n, half := evHowMany(f.count)
			if len(counts) == 1 && len(sums) == 1 && !sums[0].each && part == nil && !half && c.n > 0 && f.kobo == 0 && x.action == "sales.sell" &&
				sums[0].kobo%c.n == 0 && (f.unit == "" || c.unit == "" || stock.Singular(f.unit) == stock.Singular(c.unit)) {
				alt = sums[0].kobo / c.n * n
			}
			// "3 bags of beans", of rice: the thing is put right too.
			if f.rest != "" && voiceWordIn(voiceUpTo(c.after), f.rest) {
				f.rest = ""
			} else if f.rest != "" {
				alt = 0
			}
		}
	}

	if f.kobo > 0 {
		with := strconv.FormatInt(f.kobo/100, 10)
		if f.kobo%100 != 0 {
			with = nairaWords(f.kobo)
		}
		var on *voiceNum
		switch {
		case part != nil && notKobo > 0 && notKobo == part.kobo:
			on = part
		case len(sums) == 1:
			on = &sums[0]
		case len(sums) > 1 && notKobo > 0:
			for i := range sums {
				if sums[i].kobo == notKobo {
					if on != nil {
						return voiceFixed{}, false
					}
					on = &sums[i]
				}
			}
		}
		switch {
		case on == nil && len(sums) == 0 && x.kobo == 0 && x.action == "sales.sell":
			at := len(as)
			if m := voiceFixHow.FindStringIndex(as); m != nil {
				at = m[0]
			}
			if m := regexp.MustCompile(`(?i)\s+on\s+credit\b`).FindStringIndex(as); m != nil {
				at = min(at, m[0])
			}
			if f.each {
				with += " each"
			}
			edits = append(edits, edit{at, at, " for " + with})
		case on == nil && len(sums) == 0 && x.kobo == 0 && x.action == "money.spent":
			// Half said ("spent on diesel"): how much, where it goes.
			m := regexp.MustCompile(`(?i)\bspent\b`).FindStringIndex(as)
			if m == nil {
				return voiceFixed{}, false
			}
			edits = append(edits, edit{m[1], m[1], " " + with})
		case on == nil:
			return voiceFixed{}, false
		default:
			from, to := on.from, on.to
			// Each, or in all: as said now; not said, as it was, unless the
			// figure is plainly the other.
			var many int64 = 1
			if len(counts) == 1 && counts[0].n > 0 {
				many = counts[0].n
			}
			switch {
			case on.each && !f.each && many > 1 && !voiceNearer(f.kobo, on.kobo, on.kobo*many):
				to = on.eachTo
				if m := regexp.MustCompile(`(?i)\bat\s*$`).FindStringIndex(as[:from]); m != nil {
					from, with = m[0], "for "+with
				}
			case !on.each && f.each:
				with += " each"
				if m := regexp.MustCompile(`(?i)\bfor\s*$`).FindStringIndex(as[:from]); m != nil {
					from, with = m[0], "at "+with
				}
			}
			edits = append(edits, edit{from, to, with})
		}
	}

	slices.SortFunc(edits, func(a, b edit) int { return b.from - a.from })
	for i, e := range edits {
		if i > 0 && e.to > edits[i-1].from {
			return voiceFixed{}, false
		}
		as = as[:e.from] + e.with + as[e.to:]
	}

	if f.rest != "" {
		out, ok := voiceFixRest(as, x, f)
		if !ok {
			return voiceFixed{}, false
		}
		as = out
	}
	if f.how != "" {
		out, ok := voiceFixPay(as, x, f)
		if !ok {
			return voiceFixed{}, false
		}
		as = out
	}
	if f.day != "" {
		if !voiceDated[x.action] {
			return voiceFixed{}, false
		}
		if m := voiceDayAgo.FindStringIndex(as); m != nil {
			as = strings.TrimSpace(as[:m[0]] + " " + as[m[1]:])
		}
		as += " " + f.day
	}
	as = strings.Join(strings.Fields(as), " ")
	return voiceFixed{words: as, alt: alt, same: strings.EqualFold(as, strings.Join(strings.Fields(was), " "))}, true
}

// voiceUpTo is a thing's own words: up to the next thing or its price.
func voiceUpTo(s string) string {
	if m := regexp.MustCompile(`(?i)\s*(?:,|\band\b|\bfor\b|\bat\b|₦|\d)`).FindStringIndex(s); m != nil {
		return s[:m[0]]
	}
	return s
}

// voiceWordIn reports whether a name is among words, one or many of it.
func voiceWordIn(words, name string) bool {
	one := func(s string) []string {
		t := voiceTokens(s)
		for i := range t {
			t[i] = stock.Singular(t[i])
		}
		return t
	}
	in, of := one(words), one(name)
	if len(of) == 0 {
		return false
	}
	for i := 0; i+len(of) <= len(in); i++ {
		if slices.Equal(in[i:i+len(of)], of) {
			return true
		}
	}
	return false
}

// voiceFixRest puts another thing or person in a record's words: what it
// was not, said, is what it replaces; else the one thing sold, for a thing
// stocked, or the one person, for a customer.
func voiceFixRest(as string, x voiceFacts, f voiceFix) (string, bool) {
	put := func(old string) (string, bool) {
		m := regexp.MustCompile(`(?i)(^|[^\p{L}\d])` + regexp.QuoteMeta(old) + `($|[^\p{L}\d])`).FindStringSubmatchIndex(as)
		if old == "" || m == nil {
			return "", false
		}
		return as[:m[3]] + f.rest + as[m[4]:], true
	}
	if f.not != "" {
		return put(f.not)
	}
	person := x.person != nil && x.person(f.rest)
	thing := x.thing != nil && x.thing(f.rest)
	if person && !thing {
		return put(x.who)
	}
	if f.named && !thing && len(strings.Fields(f.rest)) <= 3 {
		// Said to be it, and not known yet: shown before it is changed.
		name := unicode.IsUpper([]rune(f.rest)[0])
		switch {
		case x.action == "money.spent":
			if m := voiceSpentOn.FindStringSubmatchIndex(as); m != nil {
				return as[:m[2]] + f.rest + as[m[3]:], true
			}
			return "", false
		case strings.HasPrefix(x.action, "owe.") || name && x.action == "sales.sell" && x.who != "":
			return put(x.who)
		case x.action == "sales.sell" && x.who == "" && !regexp.MustCompile(`(?i)\bthe\s+`+regexp.QuoteMeta(f.rest)).MatchString(f.whole):
			thing = true // never "it was the driver"
		}
	}
	if thing && (x.action == "sales.sell" || strings.HasPrefix(x.action, "stock.")) {
		counts, sums, _ := voiceNums(as, x.kobo)
		if len(counts) != 1 {
			return "", false
		}
		c := counts[0]
		from := c.to
		if c.unit != "" {
			from = c.unitTo
		}
		if m := regexp.MustCompile(`(?i)^\s+of\b`).FindStringIndex(as[from:]); m != nil {
			from += m[1]
		}
		name := strings.TrimSpace(voiceUpTo(as[from:]))
		if name == "" || len(sums) > 1 {
			return "", false
		}
		at := from + strings.Index(as[from:], name)
		if m := voiceFixHow.FindStringIndex(name); m != nil {
			name = strings.TrimSpace(name[:m[0]])
		}
		if name == "" {
			return "", false
		}
		return as[:at] + f.rest + as[at+len(name):], true
	}
	return "", false
}

var voiceOnCreditTo = regexp.MustCompile(`(?i)\s*\b(?:on\s+)?credit\b(?:\s+(?:to|for)\s+[^,]+)?`)

// voiceSpentOn finds what money was spent on, up to its day or how it was
// paid.
var voiceSpentOn = regexp.MustCompile(`(?i)\b(?:on|for)\s+(\p{L}.*?)(?:\s+(?:at|from|by|in|with|cash|transfer|pos|yesterday|today|last\s+\p{L}+|on\s+\p{L}+day|\d+\s+days?\s+ago)\b.*)?$`)

// voicePronoun are the words for someone named before.
var voicePronoun = map[string]bool{"he": true, "she": true, "they": true, "e": true, "it": true, "i": true, "we": true}

// voiceFixPay puts how it was paid in a record's words.
func voiceFixPay(as string, x voiceFacts, f voiceFix) (string, bool) {
	if !voiceHowKept[x.action] || f.how == "credit" && x.action != "sales.sell" {
		return "", false
	}
	how := f.how
	if f.how == "credit" {
		who := f.who
		if who == "" {
			who = x.who
		}
		if how = "on credit"; who != "" {
			how += " to " + who
		}
	}
	day := ""
	if m := voiceDayAgo.FindStringSubmatchIndex(as); m != nil {
		as, day = strings.TrimSpace(as[:m[0]]+" "+as[m[1]:]), " "+as[m[2]:m[3]]
	}
	if voiceOnCreditTo.MatchString(as) {
		// What was paid of it goes with the debt.
		as = regexp.MustCompile(`(?i),\s*paid\s+\S+.*$`).ReplaceAllString(as, "")
		as = voiceOnCreditTo.ReplaceAllString(as, " ")
	} else if locs := voiceFixHow.FindAllStringIndex(as, -1); len(locs) > 0 {
		l := locs[len(locs)-1]
		as = as[:l[0]] + " " + as[l[1]:]
	}
	return strings.TrimSpace(as) + " " + how + day, true
}

// --- undo, again, what was it ---

const voiceKindWords = `sales?|spending|expenses?|cost|debts?|credit|payments?|invoices?|stock|count|money|cash|records?|entry|one|thing`

var (
	voiceUndoWhole = regexp.MustCompile(`(?i)^(?:(?:please|pls|abeg|oga|no+|sorry|wait|okay|ok|oh|ah|taskiem|(?:that|it)\s+was\s+(?:a\s+)?mistake|i\s+made\s+a\s+mistake)[\s,.!]+)*(?:(?:can|could|will)\s+you\s+|(?:i|we)\s+(?:want|need)\s+to\s+|help\s+me\s+(?:to\s+)?)?(?:please\s+)?` +
		`(?:undo|reverse|delete|remove|cancel|void|scrap|erase|comot|commot|forget|ignore|(?:don't|do\s+not|no)\s+(?:record|save|keep))` +
		`(?:\s+(that|it|am|this|(?:that|the|this|my)\s+(?:last\s+|other\s+)?(?:` + voiceKindWords + `)|(?:the|my)\s+last(?:\s+(?:thing|one))?|last\s+(?:` + voiceKindWords + `)|(?:both|all)(?:\s+of)?(?:\s+(?:them|that|it))?|(?:what|everything|all)\s+(?:that\s+)?i\s+(?:just\s+)?(?:said|recorded|talk(?:ed)?)))?` +
		`(?:\s+(?:record|entry))?(?:\s+(?:of|for|to|from)\s+(.+?))?` +
		`(?:[\s,]+(?:for\s+me|please|abeg|o+|sha|jare|off|out|now|i\s+(?:just\s+)?(?:said|recorded|made|entered|put)|you\s+(?:just\s+)?recorded|from\s+(?:the\s+)?(?:books?|records?)))*$`)
	// voiceUndoThen undoes and says what it was: "cancel that, it was 3
	// bags", "undo that and record 3 bags of rice 135k".
	voiceUndoThen = regexp.MustCompile(`(?i)^(?:(?:please|abeg|no+|sorry|wait|oh)[\s,.!]+)*(?:undo|reverse|delete|remove|cancel)\s+(?:that|it|am|this|(?:that|the)\s+(?:last\s+)?(?:sale|one|record|thing))(?:\s*[,.;]\s*(?:and\s+|then\s+)?|\s+(?:and|then)\s+)(?:(?:record|put|write|save)\s+(?:that\s+)?)?(.+)$`)
	voiceAgainRe  = regexp.MustCompile(`(?i)^(?:(?:please|abeg|and|also|okay|ok|then)[\s,]+)*(?:(?:do|record|put|add)\s+)?(?:the\s+)?same(?:\s+(?:thing|sale|one|again|record))?\s+(?:for|with|to|but(?:\s+(?:for|with))?)\s+(.+)$`)
	// voiceAnotherRe is one more of what was just sold.
	voiceAnotherRe = regexp.MustCompile(`(?i)^(?:(?:please|abeg|and|also|okay|ok|then)[\s,]+)*(?:(?:sold|i\s+sold|record|add)\s+)?(?:another\s+one|one\s+more|another\s+1|1\s+more)(?:\s+(?:again|like\s+that|the\s+same))?$`)
	voiceRecallRe  = regexp.MustCompile(`(?i)^(?:(?:please|abeg|okay|ok|sorry|taskiem)[\s,]+)*(?:` +
		`(?:what|wetin)\s+(?:(?:did|have|do)\s+)?(?:i|we)\s+(?:(?:just|don|last)\s+)*(?:record(?:ed)?|say|said|entered?|put|talk(?:ed)?|sell|sold)(?:\s+(?:in|down))?(?:\s+(?:just\s+now|now\s+now|last|for\s+you))?` +
		`|(?:what|wetin)\s+(?:did|do)\s+you\s+(?:(?:just|last)\s+)?(?:record|save|write|put)(?:\s+(?:down|just\s+now|now|last))*` +
		`|(?:what|wetin)\s+(?:was|is|be)\s+(?:the|my)\s+last\s+(?:one|thing|record|entry|sale)(?:\s+(?:i|you|we)\s+recorded)?` +
		`|(?:read|say|repeat|tell\s+me)\s+(?:that|it|am|the\s+last\s+(?:one|thing|record))(?:\s+(?:back|again|to\s+me))*)$`)
	// voiceRecallNow: "what did I sell" is of the day; "just", of the last.
	voiceRecallNow = regexp.MustCompile(`(?i)\b(?:just|last|now|back|again|repeat|you|say|said|talk(?:ed)?)\b`)
)

// voiceUndoSaid is an undo as said: of the last thing, of the last of a
// kind, or of all said in the last recording.
type voiceUndoWords struct {
	kind string // "", or a record's kind
	of   string // "of rice": which
	all  bool
	last bool // "the last one"
	nth  int  // "the second one": of the last recording's
}

var (
	voiceUndoNth   = regexp.MustCompile(`(?i)^((?:(?:please|pls|abeg|no+|sorry)[\s,.!]+)*(?:undo|reverse|delete|remove|cancel))\s+(?:the\s+)?(first|second|third|fourth|1st|2nd|3rd|4th)(?:\s+(?:one|thing|sale|record))?$`)
	voiceUndoNamed = regexp.MustCompile(`(?i)^((?:(?:please|pls|abeg|no+|sorry)[\s,.!]+)*(?:undo|reverse|delete|remove|cancel))\s+(?:that|the|this|my)\s+(?:last\s+)?(\p{L}[\p{L}' -]*?)(?:'s)?\s+(sale|expense|spending|debt|payment)$`)
	voiceNths      = map[string]int{"first": 1, "1st": 1, "second": 2, "2nd": 2, "third": 3, "3rd": 3, "fourth": 4, "4th": 4}
)

// readVoiceUndo reads words that undo.
func readVoiceUndo(words string) (voiceUndoWords, bool) {
	t := strings.Trim(strings.Join(strings.Fields(voiceCurly.Replace(words)), " "), " .,!?")
	if m := voiceUndoNth.FindStringSubmatch(t); m != nil {
		return voiceUndoWords{nth: voiceNths[strings.ToLower(m[2])]}, true
	}
	if m := voiceUndoNamed.FindStringSubmatch(t); m != nil && !regexp.MustCompile(`(?i)^(?:last|other|cash|credit|whole|same)$`).MatchString(m[2]) {
		t = m[1] + " the " + m[3] + " of " + m[2] // "undo the rice sale"
	}
	m := voiceUndoWhole.FindStringSubmatch(t)
	if m == nil {
		return voiceUndoWords{}, false
	}
	what := strings.ToLower(m[1])
	if what == "" && !regexp.MustCompile(`(?i)\bundo\s*$`).MatchString(t) {
		return voiceUndoWords{}, false // "cancel" is the chat's; "delete" alone, nothing
	}
	u := voiceUndoWords{of: strings.TrimSpace(m[2])}
	f := strings.Fields(what)
	u.last = slices.Contains(f, "last")
	u.all = len(f) > 0 && (f[0] == "both" || f[0] == "all" || f[0] == "everything")
	if len(f) > 1 {
		switch strings.TrimSuffix(f[len(f)-1], "s") {
		case "sale":
			u.kind = "sale"
		case "spending", "expense", "cost", "money", "cash":
			u.kind = "money"
		case "debt", "credit":
			u.kind = "debt"
		case "payment":
			u.kind = "payment"
		case "invoice":
			u.kind = "invoice"
		case "stock", "count":
			u.kind = "stock"
		}
	}
	return u, true
}

// readVoiceAgain reads "same for Indomie, 2 cartons": what is to be put in
// the last record's place.
func readVoiceAgain(words string) (voiceFix, bool) {
	t := strings.Trim(voiceToRead(strings.Join(strings.Fields(voiceCurly.Replace(words)), " ")), " .,!")
	m := voiceAgainRe.FindStringSubmatch(t)
	if m == nil && voiceAnotherRe.MatchString(t) {
		return voiceFix{sure: true, count: "1", again: true}, true
	}
	if m == nil {
		return voiceFix{}, false
	}
	f := voiceFix{sure: true, whole: m[1]}
	rest := m[1]
	if r, day := voiceFixDay(rest); day != "" {
		rest, f.day = r, day
	}
	f.values(rest)
	return f, f.value()
}

// voiceApplyAgain is the last record's words for something else: what was
// sold, for whom, on what. A sale of another thing is not at the same
// price: its amount is asked, or its own.
func voiceApplyAgain(as string, x voiceFacts, f voiceFix) (string, bool) {
	if m := voiceDayAgo.FindStringIndex(as); m != nil && f.day != "" {
		as = strings.TrimSpace(as[:m[0]] + " " + as[m[1]:])
	}
	thing := f.rest != "" && x.thing != nil && x.thing(f.rest)
	if x.action == "sales.sell" || x.action == "stock.add" {
		if f.rest != "" && !thing {
			if x.who == "" || f.count != "" || f.kobo > 0 || f.bare > 0 {
				return "", false
			}
			out, ok := voiceFixRest(as, voiceFacts{action: x.action, kobo: x.kobo, who: x.who, person: func(string) bool { return true }}, f)
			return out, ok
		}
		if f.rest == "" {
			y, ok := voiceApplyFix(as, x, f)
			if ok && f.again && y.alt > 0 && !y.same {
				// One more of several, at what each was sold for.
				y, ok = voiceApplyFix(y.words, x, voiceFix{sure: true, kobo: y.alt})
			}
			return y.words, ok
		}
		counts, _, _ := voiceNums(as, x.kobo)
		n, unit := f.count, f.unit
		if n == "" && f.bare > 0 && f.bare < 1000 {
			n = strconv.FormatInt(f.bare, 10)
			f.bare = 0
		}
		if n == "" {
			if len(counts) != 1 {
				return "", false
			}
			n = strings.TrimSpace(as[counts[0].from:counts[0].to])
		}
		what := n + " " + f.rest
		if unit != "" {
			what = n + " " + unit + " of " + f.rest
		}
		if k := max(f.kobo, f.bare*100); k > 0 {
			if f.each {
				what += " at " + nairaWords(k) + " each"
			} else if x.action == "sales.sell" {
				what += " for " + nairaWords(k)
			} else {
				what += " at " + nairaWords(k)
			}
		}
		if x.action == "stock.add" {
			return "add " + what, true
		}
		how := f.how
		switch {
		case how == "credit" && f.who != "":
			how = "on credit to " + f.who
		case how == "credit" || how == "" && voiceOnCreditTo.MatchString(as):
			if how = "on credit"; x.who != "" {
				how += " to " + x.who
			}
		case how == "":
			if ms := voiceFixHow.FindAllStringSubmatch(as, -1); len(ms) > 0 {
				how = strings.ToLower(ms[len(ms)-1][1])
			}
		}
		out := strings.TrimSpace("sold " + what + " " + how)
		if f.day != "" {
			out += " " + f.day
		}
		return out, true
	}
	if f.rest != "" {
		// Spent on, owed by, paid by, sent to someone or something else.
		old := x.who
		if x.action == "money.spent" {
			m := regexp.MustCompile(`(?i)\bon\s+(.+)$`).FindStringSubmatch(as)
			if m == nil {
				return "", false
			}
			old = m[1]
		}
		if old == "" {
			return "", false
		}
		i := strings.LastIndex(strings.ToLower(as), strings.ToLower(old))
		if i < 0 {
			return "", false
		}
		as = as[:i] + f.rest + as[i+len(old):]
		if x.action != "money.spent" {
			x.who = f.rest
		}
		f.rest = ""
	}
	if !f.value() {
		return as, true
	}
	y, ok := voiceApplyFix(as, x, f)
	return y.words, ok
}

// voiceSaysLast reports whether words are of the last thing said and
// whole by themselves: "undo that", "no, it was 3 bags".
func voiceSaysLast(words string) bool {
	if _, ok := readVoiceUndo(words); ok {
		return true
	}
	f, ok := readVoiceFix(words)
	return ok && f.wrong && f.rest == "" && (f.count != "" || f.kobo > 0 || f.bare > 0 || f.how != "")
}

// voiceRecalls reports whether words ask what was just recorded.
func voiceRecalls(words string) bool {
	t := strings.Trim(strings.Join(strings.Fields(voiceCurly.Replace(words)), " "), " .,!?")
	return voiceRecallRe.MatchString(t) && voiceRecallNow.MatchString(t)
}
