package api

// Sales said short, or paid in more than one way (docs/spec/voice.md §52):
// what the second half leaves out is put back ("2 bags in the morning and 3
// in the afternoon"), and what a sale's record can't hold is asked, never
// guessed.

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	voiceSaleTail = `(?:to|for|at|in\s+the|this|on\s+credit|by\s+(?:cash|transfer|pos)|with|cash|transfer|pos)\b`
	// voiceSoldAndMore is one thing sold twice, named once.
	voiceSoldAndMore = regexp.MustCompile(`(?i)^(.*?\b(?:sold|sell)\s+)(\d+|half|an?|one|two|three|four|five|six|seven|eight|nine|ten)\s+(\p{L}+(?:\s+\p{L}+){0,3}?)\s+(` + voiceSaleTail + `.*?),?\s+and\s+(\d+|one|two|three|four|five|six|seven|eight|nine|ten)\s+(` + voiceSaleTail + `.*)$`)
	// voiceSaleTo is who a sale paid for was made to: a sale's record keeps
	// no name but a debtor's.
	voiceSaleTo = regexp.MustCompile(`^((?i:.*?\bsold)\s+.*?\p{L})\s+to\s+(\p{Lu}[\p{L}'’-]*(?:\s+\p{Lu}[\p{L}'’-]*)?)((?:\s+(?i:for|at|cash|transfer|pos|by|in|yesterday|today)\b.*)?)$`)

	// voicePartOfDay is when in the day it was: not in a sale's record.
	voicePartOfDay = regexp.MustCompile(`(?i)^(?:in\s+the|this)\s+(?:morning|afternoon|evening|night)\b`)

	voiceHowSum = `(?:(?:in|by|with|via)\s+)?(cash|(?:bank\s+)?transfer|pos)\s+(?:na\s+|of\s+|was\s+)?₦?(\d[\d,]*(?:\.\d+)?(?:\s?k\b)?)`
	voiceSumHow = `₦?(\d[\d,]*(?:\.\d+)?(?:\s?k\b)?)\s+(?:naira\s+)?(?:(?:in|by|with|via|na)\s+)?(cash|(?:bank\s+)?transfer|pos)`
	// voiceTwoWays is a sale paid part one way and part another.
	voiceTwoWaysA = regexp.MustCompile(`(?i)^(.*?\bsold\s+.*?\p{L})[\s,]+(?:(?:and|for|they|he|she|the\s+customer|(?:he|she|they)?\s*paid|with)\s+)*` + voiceHowSum + `[\s,]+(?:(?:and|the\s+rest|then|plus)\s+)*` + voiceHowSum + `\W*$`)
	voiceTwoWaysB = regexp.MustCompile(`(?i)^(.*?\bsold\s+.*?\p{L})[\s,]+(?:(?:and|for|they|he|she|the\s+customer|(?:he|she|they)?\s*paid|with)\s+)*` + voiceSumHow + `[\s,]+(?:(?:and|the\s+rest|then|plus)\s+)*` + voiceSumHow + `\W*$`)
	// voiceDiscount is what was taken off a sale's price.
	voiceDiscount = regexp.MustCompile(`(?i)^(.*?\bsold\s+.*?\bfor\s+)₦?(\d[\d,]*(?:\.\d+)?(?:\s?k\b)?)(.*?)[\s,]+(?:(?:and|but|i|we|then|with|less|minus|after)\s+)*(?:(?:gave|give|given|removed|took\s+off|did)\s+)?(?:(?:him|her|them|a|an|the)\s+)*(?:₦?(\d[\d,]*(?:\.\d+)?(?:\s?k\b)?)\s+(?:naira\s+)?discount|discount\s+(?:of\s+)?₦?(\d[\d,]*(?:\.\d+)?(?:\s?k\b)?))\W*$`)
)

// voiceTwice are the two sales in words that name the thing once; nil for
// any other words.
func voiceTwice(words string) []string {
	m := voiceSoldAndMore.FindStringSubmatch(strings.TrimRight(strings.TrimSpace(words), " .!"))
	if m == nil {
		return nil
	}
	what := m[3]
	f := strings.Fields(what)
	n := 0
	for i, w := range f {
		if evIsUnit(w) {
			n = i + 1
		}
	}
	if n == 0 && len(f) > 2 || strings.EqualFold(f[0], "thousand") || strings.EqualFold(f[0], "hundred") || strings.EqualFold(f[0], "naira") {
		return nil // no thing counted
	}
	part := func(t string) string { return strings.TrimSpace(voicePartOfDay.ReplaceAllString(t, "")) }
	return []string{strings.TrimSpace(m[1] + m[2] + " " + what + " " + part(m[4])), strings.TrimSpace("sold " + m[5] + " " + what + " " + part(m[6]))}
}

// voiceSaleAsks is what is asked of a sale its record can't hold as said:
// paid two ways, or with a discount. Each choice is the sale in words.
func voiceSaleAsks(words string) (voiceQuestion, bool) {
	t := strings.TrimSpace(words)
	kobo := func(x string) int64 { k, _ := parseKobo(strings.ReplaceAll(x, " ", "")); return k }
	fig := func(k int64) string { return strconv.FormatInt(k/100, 10) }
	if m := voiceDiscount.FindStringSubmatch(t); m != nil {
		sum, off := kobo(m[2]), max(kobo(m[4]), kobo(m[5]))
		if sum > off && off > 0 {
			tail := strings.TrimRight(m[3], " ,")
			return voiceQuestion{ask: "pick", text: "What did you collect: " + naira(sum) + ", or " + naira(sum-off) + " after the discount?", choices: []VoiceChoice{
				{Label: naira(sum - off), Value: m[1] + fig(sum-off) + tail},
				{Label: naira(sum), Value: m[1] + fig(sum) + tail},
			}}, true
		}
	}
	var what, how1, how2 string
	var a, b int64
	if m := voiceTwoWaysA.FindStringSubmatch(t); m != nil {
		what, how1, a, how2, b = m[1], m[2], kobo(m[3]), m[4], kobo(m[5])
	} else if m := voiceTwoWaysB.FindStringSubmatch(t); m != nil {
		what, a, how1, b, how2 = m[1], kobo(m[2]), m[3], kobo(m[4]), m[5]
	}
	short := func(h string) string {
		if h = strings.ToLower(h); strings.HasSuffix(h, "transfer") {
			return "transfer"
		}
		return h
	}
	how1, how2 = short(how1), short(how2)
	if a <= 0 || b <= 0 || how1 == how2 {
		return voiceQuestion{}, false
	}
	label := map[string]string{"cash": "All as cash", "transfer": "All as transfer", "pos": "All as POS"}
	return voiceQuestion{ask: "pick", text: "A sale is kept as paid one way. Record the " + naira(a+b) + " as which? (" + naira(a) + " " + how1 + ", " + naira(b) + " " + how2 + ".)", choices: []VoiceChoice{
		{Label: label[how1], Value: what + " for " + fig(a+b) + " " + how1},
		{Label: label[how2], Value: what + " for " + fig(a+b) + " " + how2},
	}}, true
}

// voiceStutter are the small words said twice by mistake ("for for rent");
// never "small small", "now now", which mean something.
var voiceStutter = map[string]bool{"for": true, "to": true, "at": true, "the": true, "of": true, "and": true, "i": true, "on": true, "from": true, "a": true,
	"sold": true, "spent": true, "paid": true, "in": true, "by": true, "is": true, "my": true, "we": true}

// voiceNotThem is who did not pay, told after who did: "Bisi paid 5,000
// cash, not Bola".
var voiceNotThem = regexp.MustCompile(`^(\s*\p{Lu}[\p{L}'’-]*(?:\s+\p{Lu}[\p{L}'’-]*)?\s+(?i:(?:has|have|don|just)\s+)*(?i:paid|pay|brought|gave|sent|owes?|took)\s.*?\d.*?)[\s,]+(?i:(?:and|but|it's|is|na)\s+)?(?i:not|no\s+be)\s+\p{Lu}[\p{L}'’-]*(?:\s+\p{Lu}[\p{L}'’-]*)?[\s.!]*$`)

// voiceOnce says once what was said twice by mistake: a small word, or an
// amount ("45000 45000 cash").
func voiceOnce(words string) string {
	if m := voiceNotThem.FindStringSubmatch(words); m != nil {
		words = m[1]
	}
	f := strings.Split(words, " ")
	out := f[:0:0]
	for i, w := range f {
		if i > 0 && strings.EqualFold(w, f[i-1]) {
			if voiceStutter[strings.ToLower(w)] {
				continue
			}
			if k, ok := parseKobo(w); ok && k >= 50_000 {
				continue
			}
		}
		out = append(out, w)
	}
	return strings.Join(out, " ")
}

var (
	// voiceEachPriced is a list with a price each, said with one verb.
	voiceEachPriced = regexp.MustCompile(`(?i)^\W*((?:please\s+|abeg\s+)?(?:(?:add|put|upload|include)(?:\s+(?:new\s+)?products?)?|(?:change|set|make|increase|reduce|raise|drop)(?:\s+(?:the\s+)?prices?\s+of)?|(?:i|we)\s+(?:(?:now|also)\s+)+sell))[\s:]+(.+?)(\s+(?:to|on|in)\s+(?:my|our|the)\s+(?:online\s+)?(?:shop|store|page|menu|catalogue)(?:\s+page)?)?\W*$`)
	voicePricedOne  = regexp.MustCompile(`(?i)^(?:the\s+)?\p{L}[\p{L}\d' -]*?\s+(?:at|for|to|by|is|now)\s+₦?\d[\d,]*(?:\.\d+)?(?:\s?k)?(?:\s*naira)?(?:\s+each)?$`)
	// voiceEachCame is a list of goods that came, each counted.
	voiceEachCame = regexp.MustCompile(`(?i)^\W*(.*?\b(?:delivered|supplied|brought|received)(?:\s+(?:me|us))?)\s+(\d.+?)(\s+from\s+[^\d]+?)?\W*$`)
	voiceCameOne  = regexp.MustCompile(`(?i)^\d[\d,]*\s+\p{L}[\p{L}' -]*$`)
	// voiceEachPaid is one thing done by several people, each: "Ike and Tolu
	// paid 5,000 each".
	voiceEachPaid = regexp.MustCompile(`^\W*(\p{Lu}[\p{L}'’-]*(?:\s+\p{Lu}[\p{L}'’-]*)?(?:(?:\s*,\s+(?:and\s+)?|\s+and\s+)\p{Lu}[\p{L}'’-]*(?:\s+\p{Lu}[\p{L}'’-]*)?)+)\s+((?i:(?:(?:each|both|all|have|has|don|just|still)\s+)*(?:paid|pay|brought|gave|sent|dropped|transferred|owes?|took|collected)\s+(?:[^,;]|,\d)*?\d(?:[^,;]|,\d)*?))\W*$`)
	voiceEachWord = regexp.MustCompile(`(?i)\b(?:each(?:\s+one)?|apiece|per\s+(?:person|head))\b`)
	voiceListAt   = regexp.MustCompile(`(?i)\s*,\s+(?:and\s+)?|\s+and\s+`)
)

// voiceEach are the commands in words that list things with one verb ("add
// zobo at 500 and chapman at 1,000", "Dangote delivered 10 bags of rice and
// 10 cartons of indomie"); nil for any other words.
func voiceEach(words string) []string {
	t := strings.TrimSpace(voiceToRead(words))
	list := func(m []string, one *regexp.Regexp) []string {
		parts := voiceListAt.Split(m[2], -1)
		if len(parts) < 2 || len(parts) > voiceMaxParts {
			return nil
		}
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if p = strings.TrimSpace(p); !one.MatchString(p) {
				return nil
			}
			out = append(out, m[1]+" "+p+m[3])
		}
		return out
	}
	if m := voiceEachPriced.FindStringSubmatch(t); m != nil {
		if out := list(m, voicePricedOne); out != nil {
			return out
		}
	}
	if m := voiceEachPaid.FindStringSubmatch(t); m != nil {
		names := voiceListAt.Split(m[1], -1)
		what := strings.Join(strings.Fields(voiceEachWord.ReplaceAllString(m[2], " ")), " ")
		if what == strings.Join(strings.Fields(m[2]), " ") || len(names) > voiceMaxParts || slices.ContainsFunc(names, func(n string) bool { return slTitle.MatchString(strings.TrimSpace(n)) }) {
			return nil // nothing said of how much each
		}
		out := make([]string, 0, len(names))
		for _, n := range names {
			w := what
			if strings.HasPrefix(strings.ToLower(w), "owe ") {
				w = "owes" + w[3:]
			}
			out = append(out, strings.TrimSpace(n)+" "+w)
		}
		return out
	}
	if m := voiceEachCame.FindStringSubmatch(t); m != nil && !strings.Contains(m[1], ",") {
		return list(m, voiceCameOne)
	}
	return nil
}
