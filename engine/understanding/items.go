package understanding

import (
	"strconv"
	"strings"
)

// Items: lines of things in a message ("I sell 3 bag rice and 2 carton
// indomie, 45k cash"; "50 cartons of Indomie came in"; "1 crate of eggs,
// 3 bread"), each with how many, its unit and its name as written. The
// reader needs no catalogue: a line is a thing by its shape, and the
// caller matches its name to the business's own items, keeping a line
// that matches none as written (docs/spec/understanding.md, phase 4).
// Money, names, dates and phones the other readers took are not part of
// a line.

// ItemLine is one line of things.
type ItemLine struct {
	// Quantity is how many; 0 when none was said (one, to a sale).
	Quantity int64 `json:"quantity"`
	// Unit is the unit for one ("bag", "carton"), "" when none.
	Unit string `json:"unit,omitempty"`
	// Name is the thing as written; Text the whole line as written, how
	// many and the unit with it ("2 carton indomie chicken").
	Name string `json:"name"`
	Text string `json:"text"`
	Span Span   `json:"span"`
	// qty is where how many was written, when it was a number: the
	// amount reader may have taken it for money ("3 bread").
	qty Span
}

// String is the line as the stock words read it: "3 bag of rice".
func (l ItemLine) String() string {
	var b []string
	if l.Quantity > 0 {
		b = append(b, strconv.FormatInt(l.Quantity, 10))
	}
	if l.Unit != "" {
		b = append(b, l.Unit, "of")
	}
	return strings.Join(append(b, l.Name), " ")
}

// itemUnits are the units things come in, as people write them, by the
// unit for one.
var itemUnits = map[string]string{
	"ctn": "carton", "ctns": "carton", "pcs": "piece", "pc": "piece", "pkt": "packet", "pkts": "packet", "btl": "bottle", "btls": "bottle",
	"kgs": "kg", "kilos": "kilo", "ltr": "litre", "ltrs": "litre", "liter": "litre", "liters": "litre", "doz": "dozen", "dzn": "dozen",
}

// thingUnits are the units for one (the stock words' own, engine/stock).
var thingUnits = set("bag", "carton", "crate", "piece", "pack", "packet", "tin", "bottle", "box", "sachet", "roll", "dozen", "kg", "kilo",
	"litre", "tuber", "basket", "paint", "mudu", "derica", "keg", "jerrycan", "set", "pair", "ream", "bundle", "tray", "can", "jar",
	"tube", "bucket", "sack", "unit", "plate", "wrap", "loaf", "bar", "cup", "gallon", "yard", "portion", "pot", "bunch", "packs", "rubber")

// itemUnit is a word as a unit for one, or "".
func itemUnit(w string) string {
	if u, ok := itemUnits[w]; ok {
		return u
	}
	if thingUnits[w] {
		return w
	}
	for _, cut := range []string{"es", "s"} {
		if s, ok := strings.CutSuffix(w, cut); ok && thingUnits[s] {
			return s
		}
	}
	if s, ok := strings.CutSuffix(w, "ies"); ok && thingUnits[s+"y"] {
		return s + "y"
	}
	return ""
}

// numberWords are how many, written out.
var numberWords = map[string]int64{"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9,
	"ten": 10, "eleven": 11, "twelve": 12, "fifteen": 15, "twenty": 20, "thirty": 30, "forty": 40, "fifty": 50, "hundred": 100,
	"a": 1, "an": 1, "dozen": 12}

// itemStop are words around things that are not part of them: who, the
// verbs of selling and counting in, how it was paid, when.
var itemStop = set("i", "we", "me", "you", "he", "she", "they", "my", "our", "your", "sold", "sell", "selling", "sale", "sales", "record",
	"write", "add", "put", "say", "said", "just", "today", "yesterday", "this", "morning", "evening", "please", "don", "dey", "have",
	"has", "had", "got", "get", "came", "come", "arrived", "received", "restock", "restocked", "stock", "that", "the", "to", "for", "at",
	"each", "per", "total", "cash", "transfer", "pos", "card", "by", "via", "naira", "worth", "spoilt", "spoiled", "spoil", "damaged",
	"expired", "missing", "stolen", "broken", "broke", "is", "are", "was", "were", "it", "them", "of", "in", "into", "on", "new", "some",
	"also", "too", "only", "am", "na", "so", "e", "dem", "go", "bought", "buy", "brought", "supplied", "delivered", "and", "plus",
	"credit", "deliver", "delivery", "before", "after", "tomorrow", "now", "need", "want", "like", "abeg", "good", "afternoon", "hello",
	"hi", "ma", "sir", "madam", "pls", "kindly", "send", "bring", "order", "ordered", "can", "could", "would", "will", "should", "do",
	"pick", "pickup", "up", "here", "there", "address", "thanks", "thank", "us", "him", "her", "customer", "customers", "again", "more",
	"pay", "paid", "paying", "later", "owe", "owes", "owing", "account", "balance")

// itemBreak are the words between two lines of things.
var itemBreak = set("and", "plus", "&", "with")

// Items are the lines of things in the words after the first of the
// phrases said (the whole message when none is given or said), skipping
// the words except (an action's own).
func (a *Analysis) Items(except []string, after ...string) []ItemLine {
	toks := a.doc.toks
	start := 0
	if len(after) > 0 {
		if i, n := a.phraseAt(after); i >= 0 {
			start = i + n
		}
	}
	skip := map[string]bool{}
	for _, e := range except {
		for _, w := range phraseWords(e) {
			skip[w] = true
		}
	}
	var out []ItemLine
	var seg []int
	flush := func() {
		if l, ok := a.itemLine(seg, skip); ok {
			out = append(out, l)
		}
		seg = seg[:0]
	}
	for j := start; j < len(toks); j++ {
		t := toks[j]
		switch {
		case len(seg) > 0 && t.line != toks[seg[len(seg)-1]].line:
			flush()
		}
		switch {
		case t.typ == tPunct && (t.text == "," || t.text == ";" || t.text == "+" || t.text == "&" || t.text == "." || t.text == "/"):
			flush()
		case t.typ == tWord && itemBreak[t.canon]:
			flush()
		case t.typ == tNum && a.quantityAt(j):
			// A plain number before a thing's name is how many, though the
			// amount reader took it ("3 bread", "2 chicken"): it starts a
			// line.
			if len(seg) > 0 && a.lineHasName(seg) {
				flush()
			}
			seg = append(seg, j)
		case t.typ == tPunct || t.typ == tEmail || a.taken(j):
			// Money, a name, a date: not part of a thing, but they end
			// one ("2 rice 5k 3 beans").
			if len(seg) > 0 && a.lineHasName(seg) {
				flush()
			}
		default:
			seg = append(seg, j)
		}
	}
	flush()
	return out
}

// lineHasName reports whether a run of tokens has a thing's name in it
// yet (a word that is not a number, a unit or a stop word).
func (a *Analysis) lineHasName(seg []int) bool {
	for _, j := range seg {
		t := a.doc.toks[j]
		if t.typ == tWord && !itemStop[t.canon] && itemUnit(t.canon) == "" && numberWords[t.canon] == 0 {
			return true
		}
	}
	return false
}

// itemLine reads one run of tokens: how many, the unit, the name.
func (a *Analysis) itemLine(seg []int, skip map[string]bool) (ItemLine, bool) {
	toks := a.doc.toks
	var l ItemLine
	first, last, from := -1, -1, -1
	for k, j := range seg {
		t := toks[j]
		w := t.canon
		if first < 0 && from < 0 && (t.typ == tNum || numberWords[w] > 0 && k+1 < len(seg) || itemUnit(w) != "" && k+1 < len(seg)) {
			from = j
		}
		if first < 0 {
			// Before the name: how many, its unit, "of"; stop words.
			switch {
			case t.typ == tNum && l.Quantity == 0:
				n, err := strconv.ParseInt(strings.ReplaceAll(t.text, ",", ""), 10, 64)
				if err != nil || n <= 0 || n > 100000 {
					return ItemLine{}, false
				}
				l.Quantity, l.qty = n, Span{t.start, t.end}
				continue
			case t.typ == tWord && numberWords[w] > 0 && l.Quantity == 0 && k+1 < len(seg):
				l.Quantity = numberWords[w]
				if w == "dozen" {
					l.Unit = "dozen"
				}
				continue
			case t.typ == tWord && itemUnit(w) != "" && l.Unit == "" && k+1 < len(seg):
				l.Unit = itemUnit(w)
				continue
			case w == "of" || itemStop[w] || skip[w]:
				continue
			case t.typ != tWord:
				continue
			}
			first = j
		} else if t.typ == tWord && (itemStop[w] && w != "of" && w != "and" || skip[w]) || t.typ == tNum {
			break
		}
		last = j
	}
	if first < 0 || last < 0 {
		return ItemLine{}, false
	}
	l.Name = strings.TrimSpace(a.Text[toks[first].start:toks[last].end])
	l.Span = Span{toks[first].start, toks[last].end}
	if from < 0 || from > first {
		from = first
	}
	l.Text = strings.TrimSpace(a.Text[toks[from].start:toks[last].end])
	if len([]rune(l.Name)) > 120 {
		return ItemLine{}, false
	}
	// A word alone, with no number or unit, that is an everyday word, a
	// title or a unit: not a thing ("Deliver", "Mama", "per crate").
	if l.Quantity == 0 && l.Unit == "" && first == last && (filler[toks[first].canon] || titles[toks[first].canon] || nameTitles[toks[first].canon] || itemUnit(toks[first].canon) != "") {
		return ItemLine{}, false
	}
	return l, true
}

// quantityAt reports whether token j is a plain whole number (no naira,
// no "k", no comma) right before a word on its line that is no unit of
// time or money: how many of a thing.
func (a *Analysis) quantityAt(j int) bool {
	toks := a.doc.toks
	t := toks[j]
	if t.typ != tNum || strings.ContainsAny(t.text, ".,") || len(t.text) > 5 || j+1 >= len(toks) {
		return false
	}
	if j > 0 && toks[j-1].line == t.line && (toks[j-1].text == "₦" || toks[j-1].text == "#" || currencyWords[toks[j-1].canon]) {
		return false
	}
	n := toks[j+1]
	if n.line != t.line || n.typ != tWord || n.glued && (gluedMultipliers[n.canon] > 0) || spacedMultipliers[n.canon] > 0 || currencyWords[n.canon] {
		return false
	}
	if itemStop[n.canon] && numberWords[n.canon] == 0 {
		return false // "14500 pos", "3 for 1500"
	}
	switch n.canon {
	case "am", "pm", "days", "day", "hours", "hour", "mins", "minutes", "weeks", "months", "years", "percent", "times", "people", "naira", "kobo":
		return false
	}
	return true
}

// MoneyBesides is the money a message says that is not how many of a
// thing in lines ("3 bread … 12k": 12k), the surest, the last written
// between equals; ok is false when there is none.
func (a *Analysis) MoneyBesides(lines []ItemLine) (Entity, bool) {
	var best Entity
	found := false
	for _, e := range a.All(KindAmount) {
		used := false
		for _, l := range lines {
			if l.Quantity > 0 && e.Span.Start <= l.qty.Start && e.Span.End >= l.qty.End && l.qty.End > 0 {
				used = true
			}
		}
		if used || e.Confidence < minField {
			continue
		}
		if !found || e.Confidence >= best.Confidence {
			best, found = e, true
		}
	}
	if found {
		return best, true
	}
	// A plain number after the things that is no thing's count: the money
	// ("sold 3 rice 1500", "2 chicken 14500 pos").
	toks := a.doc.toks
	for j := len(toks) - 1; j >= 0; j-- {
		t := toks[j]
		if t.typ != tNum || a.quantityAt(j) {
			continue
		}
		used := false
		for _, l := range lines {
			if l.qty.Start == t.start && l.qty.End == t.end {
				used = true
			}
		}
		n, err := strconv.ParseInt(strings.ReplaceAll(t.text, ",", ""), 10, 64)
		if kobo := n * 100; err == nil && !used && kobo >= 5000 && kobo <= 1e11 && !a.takenBesidesMoney(j) {
			return Entity{Kind: KindAmount, Value: strconv.FormatInt(kobo, 10), Kobo: kobo, Text: t.text, Span: Span{t.start, t.end}, Line: t.line,
				Confidence: 0.5, How: "after-items"}, true
		}
		break
	}
	return Entity{}, false
}

// takenBesidesMoney reports whether token j is in an entity that is not
// money (a phone, an account, a date).
func (a *Analysis) takenBesidesMoney(j int) bool {
	t := a.doc.toks[j]
	for _, e := range a.Entities {
		if e.Kind != KindAmount && e.Kind != KindPurpose && t.start >= e.Span.Start && t.end <= e.Span.End {
			return true
		}
	}
	return false
}
