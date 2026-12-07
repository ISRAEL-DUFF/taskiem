package understanding

import (
	"regexp"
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
	// Unsure: how many was said as less than one or a part of one ("1
	// and half carton", "1.5 kg"): counts are whole, so it is not read
	// (Quantity 0), and the message is not one to act on unasked.
	Unsure bool `json:"unsure,omitempty"`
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
	"kgs": "kg", "kilos": "kilo", "ltr": "litre", "ltrs": "litre", "liter": "litre", "liters": "litre", "doz": "dozen", "dzn": "dozen", //nolint:misspell // as people write it
	"crt": "crate", "crts": "crate", "bx": "box", "pk": "pack", "pks": "pack", "loaves": "loaf",
}

// thingUnits are the units for one (the stock words' own, engine/stock).
var thingUnits = set("bag", "carton", "crate", "piece", "pack", "packet", "tin", "bottle", "box", "sachet", "roll", "dozen", "kg", "kilo",
	"litre", "tuber", "basket", "paint", "mudu", "derica", "keg", "jerrycan", "set", "pair", "ream", "bundle", "tray", "can", "jar",
	"tube", "bucket", "sack", "unit", "plate", "wrap", "loaf", "bar", "cup", "gallon", "yard", "portion", "pot", "bunch", "rubber")

// packUnits hold several of a thing: how many is in one is the business's
// to say, never guessed (a carton of Indomie is 40 here, 20 there).
var packUnits = set("carton", "crate", "bag", "pack", "packet", "dozen", "box", "tray", "bundle", "sack", "basket", "ream")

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

// UnitOne is a unit as written ("ctns", "Pcs", "cartons") as the unit
// for one ("carton", "piece"); "" when it is no unit the reader knows.
func UnitOne(w string) string { return itemUnit(strings.ToLower(strings.TrimSpace(w))) }

// PackUnit reports whether a unit holds several of a thing (a carton, a
// crate, a bag, a dozen): its size is asked for, not guessed.
func PackUnit(w string) bool { return packUnits[UnitOne(w)] }

// DozenOf is how many one of a unit is whatever the business: a dozen is
// 12. 0 for every other unit.
func DozenOf(w string) int64 {
	if UnitOne(w) == "dozen" {
		return 12
	}
	return 0
}

// streetEnds are the words that end a street's name (places.go's), and
// placeWords those of them no thing is named by: a line named so is an
// address read as a thing.
var (
	streetEnds = set(strings.Split(streetWords, "|")...)
	placeWords = set("street", "str", "road", "rd", "avenue", "ave", "crescent", "cres", "lane", "estate", "highway", "expressway",
		"boulevard", "blvd", "junction", "bypass", "layout")
)

// Place reports whether the line's name is a place's (a word of it is
// a street's: "Allen avenue"), not a thing's.
func (l ItemLine) Place() bool {
	for _, w := range strings.Fields(strings.ToLower(l.Name)) {
		if placeWords[strings.Trim(w, ".,")] {
			return true
		}
	}
	return false
}

// itemAddressCues say the rest of the sentence is where it goes, not
// more things ("deliver to 15 Allen avenue").
var itemAddressCues = []string{"deliver to", "deliver am to", "deliver it to", "delivered to", "delivery to", "delivery address", "address",
	"addr", "send to", "send it to", "send am to", "bring it to", "bring am to", "drop at", "drop it at", "drop off at", "drop am for",
	"drop am at", "located at", "i live at", "i'm at", "i am at", "location", "pick up at", "my place at", "my house at", "my shop at"}

// houseWords come before a house's number ("No 3", "Plot 12").
var houseWords = set("no", "number", "plot", "block", "blk", "flat", "house", "shop", "suite")

// ordinalEnds make a number a place in a list: "2nd", "1st".
var ordinalEnds = set("st", "nd", "rd", "th")

// ordinalWords point at a line by its place ("the second one").
var ordinalWords = set("first", "second", "third", "fourth", "fifth", "last")

// itemRefWords say a number beside them is a reference, not money or how
// many ("receipt 12345", "order no 7").
var itemRefWords = set("receipt", "ref", "reference", "invoice", "inv", "txn", "transaction", "trx", "tracking", "waybill", "ticket", "awb",
	"rrr", "teller", "slip")

// fractionWords are less than one of a thing ("half carton").
var fractionWords = set("half", "quarter", "½", "¼", "¾")

// sizeUnits are a thing's own size, glued to its number ("25kg bag").
var sizeUnits = set("kg", "kgs", "g", "gram", "grams", "l", "ltr", "litre", "litres", "liter", "ml", "cl", "cm", "mm", "inch", "w") //nolint:misspell // as people write it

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
	"pay", "paid", "paying", "later", "owe", "owes", "owing", "account", "balance", "or")

// itemBreak are the words between two lines of things.
var itemBreak = set("and", "plus", "&", "with")

// Items are the lines of things in the words after the first of the
// phrases said (the whole message when none is given or said), skipping
// the words except (an action's own). None when the reading is not sure
// (see ItemsAll): nothing is done on half a reading.
func (a *Analysis) Items(except []string, after ...string) []ItemLine {
	lines, unsure := a.ItemsAll(except, after...)
	if unsure {
		return nil
	}
	return lines
}

// ItemsAll are the lines of things as Items reads them, every one kept,
// and whether the reading is not sure: a line said in part of one ("1 and
// half carton"), one that points at another by its place ("the 2nd one
// should be ofada"), or one named as a place ("Allen avenue"). Where it
// goes ("deliver to 15 Allen avenue"), a house's number ("No 3") and a
// reference's ("receipt 12345") are never lines.
func (a *Analysis) ItemsAll(except []string, after ...string) ([]ItemLine, bool) {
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
	aside, pointed := a.itemsAside()
	unsure := pointed
	var out []ItemLine
	var seg []int
	// inName are the numbers read as part of a thing's name ("iPhone 13
	// pro", "size 42").
	inName := map[int]bool{}
	flush := func() {
		if l, ok := a.itemLine(seg, skip, inName); ok {
			out = append(out, l)
			if l.Unsure || l.Place() {
				unsure = true
			}
		}
		seg = seg[:0]
	}
	for j := start; j < len(toks); j++ {
		t := toks[j]
		if len(seg) > 0 && t.line != toks[seg[len(seg)-1]].line {
			flush()
		}
		switch {
		case aside[j]:
			flush()
		case fractionWords[t.text]:
			seg = append(seg, j)
		case t.typ == tPunct && (t.text == "," || t.text == ";" || t.text == "+" || t.text == "&" || t.text == "." || t.text == "/"):
			flush()
		case t.typ == tWord && itemBreak[t.canon]:
			// "1 and half carton": one line, said in part.
			if len(seg) > 0 && toks[seg[len(seg)-1]].typ == tNum && j+1 < len(toks) && (fractionWords[toks[j+1].canon] ||
				toks[j+1].canon == "a" && j+2 < len(toks) && fractionWords[toks[j+2].canon]) {
				seg = append(seg, j)
				continue
			}
			flush()
		case t.typ == tNum && a.nameGoesOn(seg, j):
			// After a name that has how many, a size glued to its measure
			// ("Hennessy VS 70cl"), a number after "size" ("size 42") or
			// one followed only by more of the name ("2 iPhone 13 pro",
			// "2 HP 15 laptops"): the name's.
			inName[j] = true
			seg = append(seg, j)
		case t.typ == tNum && a.quantityAt(j):
			// A plain number before a thing's name is how many, though the
			// amount reader took it ("3 bread", "2 chicken"): it starts a
			// line, unless it is the count of the name before it ("rice 3
			// bags").
			if len(seg) > 0 && a.lineHasName(seg) && !a.countAfter(j) {
				flush()
			} else if len(seg) > 0 && !a.lineHasName(seg) && !a.segCounted(seg) {
				// Only small words before it ("record a sale of 2 bags"):
				// the number says how many, never the "a" before it; "a
				// crate of 30 eggs" keeps its crate.
				seg = seg[:0]
			}
			seg = append(seg, j)
		case t.typ == tNum && (a.partAt(j) || j+2 < len(toks) && toks[j+1].canon == "and" && (fractionWords[toks[j+2].canon] || toks[j+2].canon == "a")):
			// "1.5 kg": how many, said in part.
			seg = append(seg, j)
		case t.typ == tWord && a.thingWordAt(seg, j):
			// Written as a person's name, right after how many or the
			// name before it ("4 Indomie Chicken", "1 Air Max 90"): the
			// thing's.
			seg = append(seg, j)
		case t.typ == tPunct || t.typ == tEmail || a.taken(j) && !a.nameNumberAt(j):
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
	return out, unsure
}

// itemsAside are the tokens that are never part of a thing: where it
// goes, after a word that says so, to the end of its sentence ("deliver
// to 15 Allen avenue"); a house's number and its street ("No 3 Bode
// Thomas street"); a line pointed at by its place ("2nd one should be
// ofada"), to the end of its clause; a reference and its number
// ("receipt 12345"). pointed: a line was pointed at so.
func (a *Analysis) itemsAside() (map[int]bool, bool) {
	toks := a.doc.toks
	aside := map[int]bool{}
	pointed := false
	// Where it goes.
	for from := 0; from < len(toks); {
		i, n := a.phraseFrom(itemAddressCues, from)
		if i < 0 {
			break
		}
		j := i
		for ; j < len(toks) && toks[j].line == toks[i].line; j++ {
			t := toks[j]
			if j >= i+n && t.typ == tPunct && (t.text == "." || t.text == "!" || t.text == "?") && (j+1 >= len(toks) || toks[j+1].start > t.end) {
				break
			}
			aside[j] = true
		}
		from = j + 1
	}
	clause := func(j int) {
		for k := j; k < len(toks) && toks[k].line == toks[j].line; k++ {
			if t := toks[k]; t.typ == tPunct && (t.text == "," || t.text == ";" || t.text == "." || t.text == "!" || t.text == "?") {
				break
			}
			aside[k] = true
		}
	}
	for j, t := range toks {
		if aside[j] {
			continue
		}
		switch {
		case t.typ == tNum && j+1 < len(toks) && toks[j+1].glued && ordinalEnds[toks[j+1].canon]:
			// "2nd one", "the 1st one": a place in a list.
			pointed = true
			clause(j)
		case t.typ == tWord && ordinalWords[t.canon] && j+1 < len(toks) && toks[j+1].line == t.line && (toks[j+1].canon == "one" || toks[j+1].canon == "ones"):
			pointed = true
			clause(j)
		case t.typ == tNum:
			if end, ok := a.houseAt(j); ok {
				for k := j; k <= end; k++ {
					aside[k] = true
				}
				if j > 0 && houseWords[toks[j-1].canon] && toks[j-1].line == t.line {
					aside[j-1] = true
				}
			} else if ref := a.refBefore(j); ref >= 0 {
				for k := ref; k <= j; k++ {
					aside[k] = true
				}
			}
		}
	}
	return aside, pointed
}

// houseAt reports whether number j is a house's: after "No", "Plot" and
// the like, or before a street's name and the word that ends it ("15
// Allen avenue"), with no unit or thing's word between. end is the last
// token of the address read so.
func (a *Analysis) houseAt(j int) (int, bool) {
	toks := a.doc.toks
	t := toks[j]
	if strings.ContainsAny(t.text, ".,") || len(t.text) > 5 {
		return 0, false
	}
	after := j
	if j+1 < len(toks) && toks[j+1].glued && toks[j+1].typ == tWord && len(toks[j+1].text) == 1 {
		after = j + 1 // "12b"
	}
	for k := after + 1; k < len(toks) && k <= after+6 && toks[k].line == t.line; k++ {
		w := toks[k]
		if w.typ != tWord {
			break
		}
		if streetEnds[w.canon] || streetEnds[w.fold] {
			if k > after+1 {
				return a.sentenceEnd(k), true
			}
			break
		}
		if itemUnit(w.canon) != "" || numberWords[w.canon] > 0 || itemStop[w.canon] || fractionWords[w.canon] {
			break
		}
	}
	if j > 0 && toks[j-1].line == t.line && houseWords[toks[j-1].canon] && (toks[j-1].canon != "no" || capitalised(toks[j-1].text)) {
		return a.sentenceEnd(j), true // "No 3", "Plot 12"
	}
	return 0, false
}

// sentenceEnd is the last token of the sentence token j is in, on its
// line: an address goes on to its area ("15 Allen avenue, Ikeja").
func (a *Analysis) sentenceEnd(j int) int {
	toks := a.doc.toks
	end := j
	for k := j + 1; k < len(toks) && toks[k].line == toks[j].line; k++ {
		if w := toks[k]; w.typ == tPunct && (w.text == "." || w.text == "!" || w.text == "?") && (k+1 >= len(toks) || toks[k+1].start > w.end) {
			break
		}
		end = k
	}
	return end
}

// refBefore is the first token of a reference's words before number j
// ("receipt 12345", "ref no: 778", "order no 7"); -1 when none.
func (a *Analysis) refBefore(j int) int {
	toks := a.doc.toks
	k, joined := j-1, false
	for k >= 0 && toks[k].line == toks[j].line && refJoins[toks[k].canon] && !itemRefWords[toks[k].canon] && j-k <= 3 {
		k, joined = k-1, true
	}
	if k < 0 || toks[k].line != toks[j].line || toks[k].typ != tWord {
		return -1
	}
	if itemRefWords[toks[k].canon] || joined && (toks[k].canon == "order" || toks[k].canon == "orders") {
		return k
	}
	return -1
}

// lineCounted reports whether a run of tokens says how many or a unit
// before its name ("2 iPhone", "a crate of", "cartons of").
func (a *Analysis) lineCounted(seg []int) bool {
	for _, j := range seg {
		t := a.doc.toks[j]
		if t.typ == tNum || t.typ == tWord && (numberWords[t.canon] > 0 || itemUnit(t.canon) != "") {
			return true
		}
		if t.typ == tWord && !itemStop[t.canon] && !fractionWords[t.canon] {
			return false
		}
	}
	return false
}

// nameWordAt reports whether token j is a word of a thing's name: no
// unit, how many, or a word around things.
func (a *Analysis) nameWordAt(j int) bool {
	t := a.doc.toks[j]
	return t.typ == tWord && !itemStop[t.canon] && itemUnit(t.canon) == "" && numberWords[t.canon] == 0 && !fractionWords[t.canon] &&
		!itemBreak[t.canon]
}

// nameGoesOn reports whether number j, right after the name of a line
// that says how many, is part of that name: a size glued to its measure
// ("Hennessy VS 70cl", "Peak milk 400g tin"), the number after "size"
// ("Air Max 90 size 42"), or a model's number followed only by more of
// the name, with no unit, money or new line after it ("iPhone 13 pro",
// "HP 15 laptops"). "rice 3 bags" is how many of rice, not this.
func (a *Analysis) nameGoesOn(seg []int, j int) bool {
	toks := a.doc.toks
	if len(seg) == 0 || seg[len(seg)-1] != j-1 || toks[j-1].line != toks[j].line || !a.lineHasName(seg) || !a.lineCounted(seg) {
		return false
	}
	t := toks[j]
	if strings.ContainsAny(t.text, ".,") || len(t.text) > 6 {
		return false
	}
	if a.sizeAt(j) {
		return true
	}
	if toks[j-1].canon == "size" || toks[j-1].canon == "sz" {
		return j+1 >= len(toks) || !toks[j+1].glued || toks[j+1].line != t.line
	}
	if !a.nameWordAt(j-1) || len(t.text) > 3 || j+1 >= len(toks) || toks[j+1].glued || a.countAfter(j) {
		return false
	}
	// Only more of the name after it, to the end of the line's words.
	named := false
	for k := j + 1; k < len(toks) && toks[k].line == t.line; k++ {
		w := toks[k]
		if w.typ != tWord || a.taken(k) && !a.takenAsName(k) || itemBreak[w.canon] {
			break
		}
		if itemUnit(w.canon) != "" || spacedMultipliers[w.canon] > 0 || currencyWords[w.canon] || w.canon == "or" {
			return false
		}
		if itemStop[w.canon] {
			break
		}
		named = true
	}
	return named
}

// takenAsName reports whether token j is taken only as a person's or a
// business's name: written so, it may be a thing's ("Indomie Chicken").
func (a *Analysis) takenAsName(j int) bool {
	t := a.doc.toks[j]
	found := false
	for _, e := range a.Entities {
		if e.Kind != KindPurpose && t.start >= e.Span.Start && t.end <= e.Span.End {
			if e.Kind != KindName {
				return false
			}
			found = true
		}
	}
	return found
}

// thingWordAt reports whether word j, read as a name, goes on a line of
// things: right after its last token, in a line that says how many or a
// unit ("4 Indomie Chicken", "2 cartons of Peak Milk").
func (a *Analysis) thingWordAt(seg []int, j int) bool {
	toks := a.doc.toks
	return len(seg) > 0 && seg[len(seg)-1] == j-1 && toks[j-1].line == toks[j].line && a.takenAsName(j) && a.lineCounted(seg) &&
		(toks[j-1].typ != tWord || !itemStop[toks[j-1].canon] || toks[j-1].canon == "of")
}

// countAfter reports whether number j is how many of the name before it:
// a unit after it and nothing of a thing after that ("rice 3 bags 45k").
func (a *Analysis) countAfter(j int) bool {
	toks := a.doc.toks
	if j+1 >= len(toks) || toks[j+1].line != toks[j].line || itemUnit(toks[j+1].canon) == "" {
		return false
	}
	for k := j + 2; k < len(toks) && toks[k].line == toks[j].line; k++ {
		t := toks[k]
		switch {
		case t.typ == tPunct || a.taken(k) || t.typ == tWord && itemBreak[t.canon]:
			return true
		case t.typ == tWord && !itemStop[t.canon]:
			return false
		case t.typ == tNum && a.quantityAt(k):
			return true
		}
	}
	return true
}

// nameNumberAt reports whether number j is part of a thing's name: glued
// to a word that is no unit, measure or money ("7up", "3in1").
func (a *Analysis) nameNumberAt(j int) bool {
	toks := a.doc.toks
	if j+1 >= len(toks) || toks[j].typ != tNum || strings.ContainsAny(toks[j].text, ".,") {
		return false
	}
	n := toks[j+1]
	return n.glued && n.line == toks[j].line && n.typ == tWord && itemUnit(n.canon) == "" && !sizeUnits[n.canon] && !ordinalEnds[n.canon] &&
		gluedMultipliers[n.canon] == 0 && !currencyWords[n.canon] && n.canon != "x"
}

// sizeAt reports whether number j is a thing's size, glued to its
// measure ("25kg", "50cl").
func (a *Analysis) sizeAt(j int) bool {
	toks := a.doc.toks
	return j+1 < len(toks) && toks[j].typ == tNum && toks[j+1].glued && toks[j+1].typ == tWord && sizeUnits[toks[j+1].canon]
}

// partAt reports whether number j is how many said in part: a number
// with a point before a unit ("1.5 kg").
func (a *Analysis) partAt(j int) bool {
	toks := a.doc.toks
	t := toks[j]
	if t.typ != tNum || !strings.Contains(t.text, ".") || strings.Contains(t.text, ",") || j+1 >= len(toks) {
		return false
	}
	n := toks[j+1]
	return n.line == t.line && n.typ == tWord && (itemUnit(n.canon) != "" || sizeUnits[n.canon])
}

// lineHasName reports whether a run of tokens has a thing's name in it
// yet (a word that is not a number, a unit or a stop word).
func (a *Analysis) lineHasName(seg []int) bool {
	for _, j := range seg {
		t := a.doc.toks[j]
		if t.typ == tWord && !itemStop[t.canon] && itemUnit(t.canon) == "" && numberWords[t.canon] == 0 && !fractionWords[t.canon] {
			return true
		}
		if t.typ == tNum && a.nameNumberAt(j) {
			return true
		}
	}
	return false
}

// segCounted reports whether a run of tokens has a number or a unit in it.
func (a *Analysis) segCounted(seg []int) bool {
	for _, j := range seg {
		if t := a.doc.toks[j]; t.typ == tNum || t.typ == tWord && itemUnit(t.canon) != "" {
			return true
		}
	}
	return false
}

// itemLine reads one run of tokens: how many, the unit, the name. After
// how many and the unit, a number is the name's ("3 crates of 33
// export"), as one glued to a word is ("7up"); a size before the unit
// stays with the name ("2 25kg bags of rice" is 2 bags of 25kg rice);
// how many and its unit after the name are the line's ("rice 3 bags").
func (a *Analysis) itemLine(seg []int, skip map[string]bool, inName map[int]bool) (ItemLine, bool) {
	toks := a.doc.toks
	var l ItemLine
	first, last, from, end := -1, -1, -1, -1
	counted := false // how many was said, in whole or in part
	size := ""
	in := func(k int) bool { return k < len(seg) }
	for k, j := range seg {
		t := toks[j]
		w := t.canon
		if first < 0 && from < 0 && (t.typ == tNum || numberWords[w] > 0 && in(k+1) || itemUnit(w) != "" && in(k+1) || fractionWords[t.text]) {
			from = j
		}
		if first < 0 {
			// Before the name: how many, its unit, "of"; stop words.
			switch {
			case t.typ == tNum && !counted && a.nameNumberAt(j):
				// "7up": the name.
			case t.typ == tNum && !counted && strings.Contains(t.text, "."):
				counted, l.Unsure = true, true
				continue
			case t.typ == tNum && !counted && !a.sizeAt(j):
				n, err := strconv.ParseInt(strings.ReplaceAll(t.text, ",", ""), 10, 64)
				if err != nil || n <= 0 || n > maxCount {
					return ItemLine{}, false
				}
				counted, l.Quantity, l.qty = true, n, Span{t.start, t.end}
				continue
			case t.typ == tNum && a.sizeAt(j) && in(k+1) && seg[k+1] == j+1:
				// "25kg": the thing's size, kept with its name.
				size = a.Text[t.start:toks[j+1].end]
				continue
			case size != "" && k > 0 && seg[k-1] == j-1 && sizeUnits[w] && t.glued:
				continue // the size's measure
			case t.typ == tNum && (a.nameNumberAt(j) || l.Unit != "" || k > 0 && toks[seg[k-1]].canon == "of" ||
				counted && k > 0 && seg[k-1] == j-1 && toks[j-1].typ == tNum):
				// "3 crates of 33 export", "2 33 export": the name.
			case fractionWords[t.text] || fractionWords[w]:
				counted, l.Unsure, l.Quantity = true, true, 0
				continue
			case w == "a" && in(k+1) && fractionWords[toks[seg[k+1]].canon]:
				continue
			case t.typ == tWord && w == "dozen" && l.Unit == "" && in(k+1):
				// "a dozen eggs", "2 dozen eggs", "dozen eggs": by the dozen.
				if !counted {
					counted, l.Quantity = true, 1
				}
				l.Unit = "dozen"
				continue
			case t.typ == tWord && numberWords[w] > 0 && !counted && in(k+1):
				counted, l.Quantity = true, numberWords[w]
				continue
			case t.typ == tWord && itemUnit(w) != "" && l.Unit == "" && in(k+1):
				l.Unit = itemUnit(w)
				continue
			case w == "of" || itemStop[w] || skip[w]:
				continue
			case t.typ != tWord:
				continue
			}
			first = j
		} else if t.glued && k > 0 && seg[k-1] == j-1 && last == j-1 {
			// Glued to the name: part of it ("3in1", "coca-cola", "70cl").
		} else if t.typ == tNum && inName[j] && last == j-1 {
			// "iPhone 13 pro", "size 42", "70cl": the name's.
		} else if t.typ == tNum && !counted && in(k+1) && itemUnit(toks[seg[k+1]].canon) != "" {
			// "rice 3 bags": how many and the unit, after the name.
			n, err := strconv.ParseInt(strings.ReplaceAll(t.text, ",", ""), 10, 64)
			if err == nil && n > 0 && n <= maxCount {
				counted, l.Quantity, l.qty = true, n, Span{t.start, t.end}
				if l.Unit == "" {
					l.Unit = itemUnit(toks[seg[k+1]].canon)
				}
				end = seg[k+1]
			}
			break
		} else if t.typ == tWord && (itemStop[w] && w != "of" && w != "and" || skip[w]) || t.typ == tNum {
			break
		}
		last = j
	}
	if first < 0 || last < 0 {
		return ItemLine{}, false
	}
	l.Name = strings.TrimSpace(a.Text[toks[first].start:toks[last].end])
	if size != "" {
		l.Name = size + " " + l.Name
	}
	l.Span = Span{toks[first].start, toks[last].end}
	if from < 0 || from > first {
		from = first
	}
	if end < last {
		end = last
	}
	l.Text = strings.TrimSpace(a.Text[toks[from].start:toks[end].end])
	if len([]rune(l.Name)) > 120 {
		return ItemLine{}, false
	}
	// A word alone, with no number or unit, that is an everyday word, a
	// title or a unit: not a thing ("Deliver", "Mama", "per crate").
	if !counted && l.Unit == "" && first == last && size == "" && (filler[toks[first].canon] || titles[toks[first].canon] ||
		nameTitles[toks[first].canon] || itemUnit(toks[first].canon) != "" || itemStop[toks[first].canon]) {
		return ItemLine{}, false
	}
	return l, true
}

// quantityAt reports whether token j is a plain whole number (no naira,
// no "k", no comma) right before a word on its line that is no unit of
// time or money: how many of a thing. A number glued to a word that is
// no unit is part of a name ("7up"), and one glued to "st", "nd", "rd"
// or "th" is a place in a list ("2nd").
func (a *Analysis) quantityAt(j int) bool {
	toks := a.doc.toks
	t := toks[j]
	if t.typ != tNum || strings.Contains(t.text, ".") || j+1 >= len(toks) {
		return false
	}
	// A big number ("100000", "1,000", grouped by thousands) is how many
	// only before a unit or a thing's name, up to a million.
	big := strings.Contains(t.text, ",") || len(t.text) > 5
	if big {
		n, err := strconv.ParseInt(strings.ReplaceAll(t.text, ",", ""), 10, 64)
		if !groupedRe.MatchString(t.text) || err != nil || n < 1 || n > maxCount {
			return false
		}
		if a.taken(j+1) && !a.takenAsName(j+1) {
			return false
		}
	}
	if j > 0 && toks[j-1].line == t.line && (toks[j-1].text == "₦" || toks[j-1].text == "#" || currencyWords[toks[j-1].canon]) {
		return false
	}
	if j > 0 && t.glued && toks[j-1].typ == tWord {
		return false // "3in1", "x2": part of the word before
	}
	n := toks[j+1]
	if n.line == t.line && a.sizeAt(j+1) {
		return true // "2 25kg bags"
	}
	// Two plain numbers in a row before a name, starting the words of a
	// line: the first is how many, the second starts the name ("2 33
	// export").
	if !big && n.typ == tNum && n.line == t.line && !n.glued && !strings.ContainsAny(n.text, ".,") && len(n.text) <= 4 &&
		j+2 < len(toks) && toks[j+2].line == t.line && !toks[j+2].glued && a.nameWordAt(j+2) && !a.taken(j+2) &&
		(j == 0 || toks[j-1].line != t.line || toks[j-1].typ == tPunct || toks[j-1].typ == tWord && (itemStop[toks[j-1].canon] || itemBreak[toks[j-1].canon])) {
		return true
	}
	if n.line != t.line || n.typ != tWord || n.glued && (gluedMultipliers[n.canon] > 0) || spacedMultipliers[n.canon] > 0 || currencyWords[n.canon] {
		return false
	}
	if n.glued && (ordinalEnds[n.canon] || a.nameNumberAt(j)) {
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

// maxCount is the most of a thing a line reads: a million.
const maxCount = 1_000_000

// groupedRe is a whole number, its thousands grouped by commas or not:
// "1,000", "100000"; "1,5" and "10,00" are not.
var groupedRe = regexp.MustCompile(`^(?:\d{1,3}(?:,\d{3})+|\d{1,7})$`)

// MoneyBesides is the money a message says that is not how many of a
// thing in lines ("3 bread … 12k": 12k), the surest, the last written
// between equals; ok is false when there is none.
func (a *Analysis) MoneyBesides(lines []ItemLine) (Entity, bool) {
	var best Entity
	found := false
	notMoney := a.notMoney(lines)
	for _, e := range a.moneyOf(lines, notMoney, minField) {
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
		if t.typ != tNum || a.quantityAt(j) || notMoney(Span{t.start, t.end}) || a.nameNumberAt(j) || a.sizeAt(j) {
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

// notMoney reports whether a span is no money besides the lines: a
// reference's or a house's number, or one in a thing's name ("33
// export", "7up").
func (a *Analysis) notMoney(lines []ItemLine) func(Span) bool {
	aside, _ := a.itemsAside()
	return func(sp Span) bool {
		for j, t := range a.doc.toks {
			if t.start >= sp.Start && t.end <= sp.End && aside[j] {
				return true
			}
		}
		for _, l := range lines {
			if sp.Start >= l.Span.Start && sp.End <= l.Span.End {
				return true
			}
		}
		return false
	}
}

// moneyOf are the amounts of money a message says besides the lines,
// as written: none is how many of a line, in a name, or a reference.
func (a *Analysis) moneyOf(lines []ItemLine, notMoney func(Span) bool, least float64) []Entity {
	var out []Entity
	for _, e := range a.All(KindAmount) {
		used := notMoney(e.Span)
		for _, l := range lines {
			if l.Quantity > 0 && e.Span.Start <= l.qty.Start && e.Span.End >= l.qty.End && l.qty.End > 0 {
				used = true
			}
		}
		if !used && (e.Confidence >= minField || e.Confidence >= least && e.Kobo >= 5000) {
			out = append(out, e)
		}
	}
	return out
}

// MoneyByLine reads several amounts said with several lines: each, when
// every line has its own written after it, before the next line ("2 rice
// 5k and 3 beans 2k": 5k and 2k, in the lines' order); unsure when
// there are several amounts that do not pair with the lines so ("2 rice
// and 3 beans 5k 2k"), or one amount said between them ("2 rice 5k and 3
// beans"). Neither with one line, or one amount after the lines or none:
// MoneyBesides reads it.
func (a *Analysis) MoneyByLine(lines []ItemLine) (each []Entity, unsure bool) {
	// A plain number no reader was sure of is money here too, when it
	// pairs with a line ("12 rice 1800 and 1 beans 1200").
	money := a.moneyOf(lines, a.notMoney(lines), 0.2)
	if len(money) == 0 || len(lines) < 2 {
		return nil, false
	}
	starts := make([]int, len(lines))
	for i, l := range lines {
		starts[i] = l.Span.Start
		if l.qty.End > 0 && l.qty.Start < starts[i] {
			starts[i] = l.qty.Start
		}
	}
	if len(money) == 1 {
		// One amount between two lines ("2 rice 5k and 3 beans"): the
		// first line's, or all of it, is not said.
		m := money[0]
		return nil, m.Span.Start >= lines[0].Span.End && m.Span.End <= starts[len(starts)-1]
	}
	each = make([]Entity, len(lines))
	for _, m := range money {
		at := -1
		for i, l := range lines {
			if m.Span.Start >= l.Span.End && (i+1 == len(lines) || m.Span.End <= starts[i+1]) {
				at = i
			}
		}
		if at < 0 || each[at].Kobo > 0 {
			return nil, true
		}
		each[at] = m
	}
	for _, e := range each {
		if e.Kobo <= 0 {
			return nil, true
		}
	}
	return each, false
}

// Plain reports whether words are only units, how many and everyday
// words ("cartons", "the one", "please send"): they name no thing, so no
// item is learnt for them.
func Plain(words string) bool {
	for _, w := range strings.Fields(strings.ToLower(words)) {
		c := canonical(fold(w))
		if itemUnit(c) == "" && numberWords[c] == 0 && !itemStop[c] && !filler[c] && !fractionWords[c] {
			return false
		}
	}
	return true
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
