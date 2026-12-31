package stock

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// A sale in chat (docs/spec/stock.md §5): "sold 3 bags of rice 45,000
// cash", read by a parser, never the model.

// Sold is a sale sentence read: its items (as said; matched to the
// catalogue by the caller), the amount when one was said, and how it was
// paid ("" when not said).
type Sold struct {
	Items      []SoldItem
	AmountKobo *int64
	PaidHow    string
}

// SoldItem is one item of a sale as said: how many, the unit, the name,
// and its own money when each item of the sale was said with its own
// ("2 rice 5k and 3 beans 2k"; 0 when not).
type SoldItem struct {
	Quantity int64
	Unit     string
	Name     string
	LineKobo int64
}

// PayWords are the words that say how a sale was paid, in any language:
// the trade's own words.
var PayWords = map[string]string{
	"cash": Cash, "kash": Cash, "owo": Cash, "kudi": Cash, "ego": Cash,
	"transfer": Transfer, "trf": Transfer, "tf": Transfer, "transferred": Transfer, "bank": Transfer,
	"pos": POS, "card": POS, "terminal": POS, "atm": POS,
}

var segmentSplit = regexp.MustCompile(`(?i)\s*(?:,|;|\s+and\s+|\s+&\s+|\s+plus\s+|\s+with\s+)\s*`)

// thousandsRe is a comma between a number's thousands ("1,000"), which
// does not split a sale's items.
var thousandsRe = regexp.MustCompile(`(\d),(\d{3})\b`)

// nameMark stands for a space inside one thing's own name, while a sale's
// words are split.
const nameMark = "\u2064"

// WholeNames is a sale's words with each thing called with one of the words
// that part a list ("Fried rice and turkey") marked as one thing, for
// ParseSale, whose names are as said. names are the catalogue's.
func WholeNames(text string, names []string) string {
	names = slices.Clone(names)
	slices.SortFunc(names, func(a, b string) int { return len(b) - len(a) }) // the longest first
	for _, n := range names {
		w := strings.Fields(n)
		if len(segmentSplit.Split(n, -1)) < 2 {
			continue
		}
		for i := range w {
			w[i] = regexp.QuoteMeta(w[i])
		}
		re, err := regexp.Compile(`(?i)(^|\s)(` + strings.Join(w, `\s+`) + `)(\s|[,.;!]|$)`)
		if err != nil {
			continue
		}
		text = re.ReplaceAllStringFunc(text, func(s string) string {
			m := re.FindStringSubmatch(s)
			return m[1] + strings.Join(strings.Fields(m[2]), nameMark) + m[3]
		})
	}
	return text
}

// groupMark stands for a thousands comma while a sale's words are split.
const groupMark = "\u2063"

// segments splits a sale's words into its items' ("2 rice, 3 beans"),
// never inside a number ("1,000 sachets").
func segments(text string) []string {
	for {
		t := thousandsRe.ReplaceAllString(text, "$1"+groupMark+"$2")
		if t == text {
			break
		}
		text = t
	}
	out := segmentSplit.Split(text, -1)
	for i := range out {
		out[i] = strings.ReplaceAll(out[i], groupMark, ",")
	}
	return out
}

// moneyLast reads a price at the end of an item's words ("2 rice 5k",
// "3 bread for 1,500", "indomie 500"): the money, and the words before
// it. A plain number after how many and a name is money only from ₦100
// up ("2 iphone 13" is a name's).
func moneyLast(w []string) (int64, []string, bool) {
	n := len(w)
	if n < 2 {
		return 0, w, false
	}
	last := w[n-1]
	_, firstIsCount := wholeNumber(w[0])
	kobo, ok := storefront.ParsePrice(last)
	if !ok || !looksLikeMoney(last) && (n < 3 || kobo < 10000) && firstIsCount {
		return 0, w, false
	}
	w = w[:n-1]
	if m := len(w); m > 0 {
		switch strings.ToLower(w[m-1]) {
		case "for", "at", "@", "=":
			w = w[:m-1]
		}
	}
	return kobo, w, len(w) > 0
}

// eachLast takes "each" off the end of an item's words ("2 rice at 45k
// each"), reporting whether it was there: the money is for one of it.
func eachLast(w []string) ([]string, bool) {
	n := len(w)
	if n < 3 {
		return w, false
	}
	switch strings.ToLower(strings.Trim(w[n-1], ".,")) {
	case "each", "apiece":
		return w[:n-1], true
	}
	return w, false
}

// soldInDay is when in the day a sale was.
var soldInDay = regexp.MustCompile(`(?i)(\S)\s+(?:(?:early\s+)?(?:in\s+the|this)\s+(?:morning|afternoon|evening)|just\s+now)\b([\s,.]|$)`)

// ParseSale reads what follows the sale word ("3 bags of rice 45,000
// cash", "2 cartons indomie, 1 bag rice 60,000 transfer", "indomie 500").
// Each item starts with how many (1 when none is said); the amount is a
// price at the end (after "for" or "at", or alone); the payment word may
// come last. ok is false when no item can be read.
func ParseSale(text string) (Sold, bool) {
	// When in the day it was names no product: "3 bags of rice this morning".
	text = soldInDay.ReplaceAllString(text, "$1$2")
	var out Sold
	f := strings.Fields(strings.Trim(strings.TrimSpace(text), " .!"))
	// How it was paid: the last word, or "in cash", "by transfer", "on pos".
	if n := len(f); n > 0 {
		if how, ok := PayWords[strings.ToLower(strings.Trim(f[n-1], ".,"))]; ok {
			out.PaidHow = how
			f = f[:n-1]
			if m := len(f); m > 0 {
				switch strings.ToLower(f[m-1]) {
				case "in", "by", "on", "with", "via", "through":
					f = f[:m-1]
				}
			}
			// "45,000, transfer": the comma is not the price's.
			if m := len(f); m > 0 {
				f = append(f[:m-1:m-1], strings.TrimRight(f[m-1], ",;"))
			}
		}
	}
	// Each item with its own money ("2 rice 5k and 3 beans 2k"): the sale
	// is all of it. Some with money and some not, the money is not
	// whose it seems: not read.
	if segs := segments(strings.Join(f, " ")); len(segs) > 1 {
		var each [][]string
		var money []int64
		var one []bool  // the money is for one of the item
		before := false // money said with an item before the last
		for i, seg := range segs {
			w, apiece := eachLast(strings.Fields(strings.Trim(seg, " -:")))
			kobo, w, ok := moneyLast(w)
			if ok {
				each, money, one = append(each, w), append(money, kobo), append(one, apiece)
				before = before || i < len(segs)-1
			}
		}
		switch {
		case len(money) == len(segs):
			var sum int64
			for i, w := range each {
				it, ok := soldItem(strings.Join(w, " "))
				if !ok {
					return Sold{}, false
				}
				it.LineKobo = money[i]
				if one[i] {
					it.LineKobo *= it.Quantity
				}
				sum += it.LineKobo
				out.Items = append(out.Items, it)
			}
			if len(out.Items) > MaxSaleLines {
				return Sold{}, false
			}
			out.AmountKobo = &sum
			return out, true
		case len(money) > 1 || before:
			// "2 rice 5k and 3 beans": whose the money is, or what the
			// rest came to, is not said.
			return Sold{}, false
		}
	}
	f, apiece := eachLast(f)
	// The amount: a price at the end, after the item's name ("indomie
	// 500"), or written as money ("45,000", "2k"), or after two words or
	// more ("3 rice 1500"); "3 rice" is three of rice.
	if n := len(f); n >= 2 {
		last := f[n-1]
		_, firstIsCount := wholeNumber(f[0])
		if kobo, ok := storefront.ParsePrice(last); ok && (looksLikeMoney(last) || n >= 3 || !firstIsCount) {
			out.AmountKobo, f = &kobo, f[:n-1]
			if m := len(f); m > 0 {
				switch strings.ToLower(f[m-1]) {
				case "for", "at", "@", "total", "=":
					f = f[:m-1]
				}
			}
		}
	}
	rest := strings.Join(f, " ")
	if rest == "" {
		return Sold{}, false
	}
	for _, seg := range segments(rest) {
		seg = strings.Trim(seg, " -:")
		if seg == "" {
			continue
		}
		it, ok := soldItem(seg)
		if !ok {
			return Sold{}, false
		}
		out.Items = append(out.Items, it)
	}
	if len(out.Items) == 0 || len(out.Items) > MaxSaleLines {
		return Sold{}, false
	}
	if apiece {
		// "2 rice at 45k each": 90,000. Of several things, whose price it
		// is is not said.
		if out.AmountKobo == nil || len(out.Items) != 1 {
			return Sold{}, false
		}
		sum := *out.AmountKobo * out.Items[0].Quantity
		out.AmountKobo, out.Items[0].LineKobo = &sum, sum
	}
	return out, true
}

// soldItem reads one item's words: how many (1 when none is said), the
// unit, the name ("3 bags of rice", "1,000 sachets of pure water").
func soldItem(seg string) (SoldItem, bool) {
	it := SoldItem{Quantity: 1}
	w := strings.Fields(strings.ReplaceAll(seg, nameMark, " "))
	if len(w) == 0 {
		return SoldItem{}, false
	}
	if n, ok := wholeNumber(strings.TrimSuffix(strings.ToLower(w[0]), "x")); ok && len(w) > 1 {
		it.Quantity, w = n, w[1:]
	}
	if it.Quantity <= 0 || it.Quantity > MaxDelta {
		return SoldItem{}, false
	}
	it.Unit, it.Name = unitAndName(strings.Join(w, " "))
	it.Name = strings.Trim(it.Name, " -:,.")
	if !hasLetter(it.Name) || len([]rune(it.Name)) > 120 {
		return SoldItem{}, false
	}
	return it, true
}

// looksLikeMoney says a word is written as money rather than a count:
// "45,000", "45k", "N45000", "₦500".
func looksLikeMoney(w string) bool {
	l := strings.ToLower(w)
	return strings.Contains(l, ",") || strings.HasPrefix(l, "₦") || strings.HasPrefix(l, "n") || strings.HasPrefix(l, "#") ||
		strings.HasSuffix(l, "k") || strings.HasSuffix(l, "m") || strings.Contains(l, ".")
}

func hasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}
