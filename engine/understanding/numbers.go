package understanding

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	phonenum "github.com/israel-duff/taskiem/engine/phone"
)

// Numbers: emails, phones, account numbers and amounts, each checked
// before it is believed. A phone is a Nigerian number as people group it;
// an account number is ten digits (however spaced or dashed) that no word
// calls a reference, that is not stuck to letters (a code such as
// "FT2611305566"), with the words around it saying it is an account; an
// amount has its currency, its "k" or "m", a label ("Amount:") or a word
// of paying before it.

func (a *Analysis) readEmails() {
	for i, t := range a.doc.toks {
		if t.typ == tEmail {
			a.used[i] = true
			a.add(Entity{Kind: KindEmail, Value: strings.ToLower(t.text), Span: Span{t.start, t.end}, Line: t.line, Confidence: 0.95, How: "pattern"})
		}
	}
}

// phoneRe is a Nigerian phone number as people write it: with or without
// the country code, grouped by spaces, dashes or dots, the prefix maybe in
// brackets.
var phoneRe = regexp.MustCompile(`(?:\+\s?234|\b234)[\s.\-]?(?:\(0\)[\s.\-]?)?[789][01]\d(?:[\s.\-]?\d){7}\b|\(?\b0[789][01]\d\)?(?:[\s.\-]?\d){7}\b`)

func (a *Analysis) readPhones() {
	for _, m := range phoneRe.FindAllStringIndex(a.Text, -1) {
		raw := a.Text[m[0]:m[1]]
		if strings.Contains(raw, "\n") {
			continue
		}
		typed := strings.NewReplacer("(", "", ")", "").Replace(raw)
		if !strings.HasPrefix(strings.TrimSpace(typed), "+") && strings.HasPrefix(digitsIn(typed), phonenum.DefaultCountry) && len(digitsIn(typed)) == 13 {
			// "234 803 123 4567" in a message: the country's code without
			// its plus (sign-in asks for the plus; a message does not).
			typed = "+" + strings.TrimSpace(typed)
		}
		p, err := phonenum.Normalise(typed)
		if err != nil {
			continue
		}
		// A phone is not stuck to more digits: "080312345678" is not one.
		if m[1] < len(a.Text) && a.Text[m[1]] >= '0' && a.Text[m[1]] <= '9' {
			continue
		}
		a.markSpan(m[0], m[1])
		a.add(Entity{Kind: KindPhone, Value: p, Span: Span{m[0], m[1]}, Line: strings.Count(a.Text[:m[0]], "\n"), Confidence: 0.9, How: "pattern"})
	}
}

// markSpan marks the tokens inside a span as explained.
func (a *Analysis) markSpan(start, end int) {
	for i, t := range a.doc.toks {
		if t.start >= start && t.end <= end {
			a.used[i] = true
		}
	}
}

// digitRuns are the runs of digit tokens, spaced or dashed, on one line:
// each run's token indexes.
func (a *Analysis) digitRuns() [][]int {
	toks := a.doc.toks
	var runs [][]int
	var cur []int
	flush := func() {
		if len(cur) > 0 {
			runs = append(runs, cur)
		}
		cur = nil
	}
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if t.text == "-" && len(cur) > 0 && i+1 < len(toks) && toks[i+1].typ == tNum && toks[i+1].line == t.line {
			continue // "0123-456-789": the dash between groups
		}
		if t.typ != tNum || !allDigits(t.text) || a.used[i] {
			flush()
			continue
		}
		if len(cur) > 0 {
			last := toks[cur[len(cur)-1]]
			between := a.Text[last.end:t.start]
			if t.line != last.line || !(strings.TrimSpace(between) == "" || strings.TrimSpace(between) == "-") || len(between) > 3 {
				flush()
			}
		}
		cur = append(cur, i)
	}
	flush()
	return runs
}

// readAccounts finds account numbers, and the numbers a word says are
// references.
func (a *Analysis) readAccounts() {
	toks := a.doc.toks
	banks := a.All(KindBank)
	action := false
	words := 0
	for i, t := range toks {
		if t.typ == tWord {
			if actionWords[t.canon] {
				action = true
			}
			if !a.used[i] && !filler[t.canon] {
				words++
			}
		}
	}
	for _, run := range a.digitRuns() {
		for s := 0; s < len(run); {
			n, e := 0, s
			for ; e < len(run) && n < 10; e++ {
				n += len(toks[run[e]].text)
			}
			if n != 10 {
				s++
				continue
			}
			first, last := run[s], run[e-1]
			s = e
			digits := ""
			for _, k := range run[slices.Index(run, first) : slices.Index(run, last)+1] {
				digits += toks[k].text
			}
			span := Span{toks[first].start, toks[last].end}
			line := toks[first].line
			// Stuck to letters, a plus or a currency: a code, a phone or money.
			if first > 0 && toks[first].glued {
				p := toks[first-1]
				if p.typ == tWord || p.text == "+" || p.text == "₦" || p.text == "#" && !refBefore(a.doc, first) {
					continue
				}
			}
			if last+1 < len(toks) && toks[last+1].glued && (toks[last+1].typ == tWord || toks[last+1].typ == tNum) {
				continue
			}
			if refBefore(a.doc, first) || refAfter(a.doc, last) {
				for k := first; k <= last; k++ {
					a.used[k] = true
				}
				a.add(Entity{Kind: KindRef, Value: digits, Span: span, Line: line, Confidence: 0.9, How: "label"})
				continue
			}
			conf, how := 0.45, "context"
			if accountNear(a.doc, first, line) || accountAfter(a.doc, last) {
				conf += 0.25
				how = "label"
			}
			near, anywhere := false, len(banks) > 0
			for _, b := range banks {
				if abs(b.Line-line) <= 2 {
					near = true
				}
			}
			switch {
			case near:
				conf += 0.2
			case anywhere:
				conf += 0.1
			}
			if action {
				conf += 0.1
			}
			if words == 0 {
				conf += 0.15
				how = "alone"
			}
			if a.opt.Paying {
				conf += 0.2
			}
			for _, b := range banks {
				if fits, known := NUBANFits(b.Code, digits); known && fits && b.Value != "" {
					conf += 0.05
					if how == "context" {
						how = "nuban"
					}
					break
				}
			}
			for k := first; k <= last; k++ {
				a.used[k] = true
			}
			a.add(Entity{Kind: KindAccount, Value: digits, Span: span, Line: line, Confidence: conf, How: how})
		}
	}
}

// refBefore reports whether a word just before token i says the number is
// a reference ("Order ref", "tracking number is", "Invoice No:").
func refBefore(d *doc, i int) bool {
	for j := i - 1; j >= 0 && i-j <= 6; j-- {
		t := d.toks[j]
		if t.line != d.toks[i].line {
			return false
		}
		if refWords[t.canon] || refWords[t.fold] {
			return true
		}
		if !refJoins[t.canon] && !refJoins[t.fold] && !refJoins[t.text] {
			return false
		}
	}
	return false
}

// accountNear reports whether a word on the number's line before it, or
// the line above, says it is an account.
func accountNear(d *doc, i, line int) bool {
	for j := i - 1; j >= 0; j-- {
		t := d.toks[j]
		if t.line < line-1 {
			break
		}
		if t.line == line-1 {
			// The line above counts when it is a label alone ("Account
			// Number" over the number, in a receipt).
			if accountWords[t.canon] && d.lineIsLabel(t.line) {
				return true
			}
			continue
		}
		if accountWords[t.canon] {
			return true
		}
	}
	return false
}

// afterJoins may come between a number and a word after it that says what
// it is: "1234567890 is my order number", "0123456789 na my account".
var afterJoins = set("is", "na", "be", "the", "my", "your", "our", "his", "her", "its", "this", "a", ",", "-", ":", "(")

// wordAfter reports whether one of words comes within four tokens after
// token i on its line, with only afterJoins between.
func wordAfter(d *doc, i int, words map[string]bool) bool {
	for j := i + 1; j < len(d.toks) && j-i <= 4; j++ {
		t := d.toks[j]
		if t.line != d.toks[i].line {
			return false
		}
		if words[t.canon] {
			return true
		}
		if !afterJoins[t.canon] && !afterJoins[t.text] {
			return false
		}
	}
	return false
}

// refAfter: "1234567890 is the order number".
func refAfter(d *doc, i int) bool { return wordAfter(d, i, refWords) }

// accountAfter: "0123456789 is my account", "0123456789, the purple bank".
func accountAfter(d *doc, i int) bool { return wordAfter(d, i, accountWords) }

// lineIsLabel reports whether a line holds only words (a label read from a
// receipt: "Beneficiary Account").
func (d *doc) lineIsLabel(n int) bool {
	words := 0
	for _, i := range d.line(n) {
		switch d.toks[i].typ {
		case tWord:
			words++
		case tPunct:
		default:
			return false
		}
	}
	return words > 0 && words <= 4
}

// Multipliers after a number: "45k", "1.2m", "45 thousand".
var (
	gluedMultipliers  = map[string]float64{"k": 1e3, "m": 1e6, "b": 1e9, "bn": 1e9, "mil": 1e6, "million": 1e6, "thousand": 1e3, "billion": 1e9}
	spacedMultipliers = map[string]float64{"k": 1e3, "thousand": 1e3, "million": 1e6, "mil": 1e6, "billion": 1e9, "bn": 1e9}
	currencyWords     = set("n", "ngn", "naira")
	unitWords         = set("bags", "bag", "pieces", "piece", "pcs", "pc", "kg", "g", "kilo", "kilos", "cartons", "carton", "units", "unit",
		"items", "item", "days", "day", "hours", "hour", "hrs", "mins", "minutes", "years", "yrs", "months", "weeks", "litres", "liters",
		"l", "ml", "x", "times", "people", "persons", "pairs", "dozen", "crates", "crate", "tins", "tin", "packs", "pack", "plates", "plate",
		"am", "pm", "percent", "st", "nd", "rd", "th")
	thousandsRe = regexp.MustCompile(`^\d{1,3}(,\d{3})+(\.\d{1,2})?$|^\d+(\.\d{1,2})?$`)
)

// readAmounts finds money. Each is kept with how sure it is: a bare number
// with nothing saying it is money is kept at 0.25, for a model's answer to
// be checked against, never read as an amount by itself.
func (a *Analysis) readAmounts() {
	toks := a.doc.toks
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if t.typ != tNum || a.used[i] || !thousandsRe.MatchString(t.text) {
			continue
		}
		v, err := strconv.ParseFloat(strings.ReplaceAll(t.text, ",", ""), 64)
		if err != nil || v <= 0 {
			continue
		}
		start, end := i, i
		conf, how := 0.25, "bare"
		// A code: stuck to a word or a dash after a word ("INV-2291").
		if i > 0 && t.glued && toks[i-1].typ == tWord && !currencyWords[toks[i-1].fold] {
			continue
		}
		if i > 1 && t.glued && toks[i-1].text == "-" && toks[i-1].glued && toks[i-2].typ == tWord {
			continue
		}
		// A currency before it: "₦45,000", "N45000", "NGN 5,000", "#8000".
		if i > 0 && toks[i-1].line == t.line && !a.used[i-1] {
			p := toks[i-1]
			if p.text == "₦" || p.typ == tWord && currencyWords[p.fold] || p.text == "#" && !refBefore(a.doc, i-1) {
				start, conf, how = i-1, 0.9, "currency"
			}
		}
		// A multiplier after it: "45k", "1.2m", "45 thousand".
		if i+1 < len(toks) && toks[i+1].line == t.line && toks[i+1].typ == tWord {
			n := toks[i+1]
			if m, ok := gluedMultipliers[n.fold]; ok && n.glued || !n.glued && spacedMultipliers[n.fold] > 0 {
				if !ok {
					m = spacedMultipliers[n.fold]
				}
				v *= m
				end = i + 1
				conf = math.Max(conf, 0.85)
				if how == "bare" {
					how = "shorthand"
				}
			} else if unitWords[n.fold] {
				continue
			}
		}
		// The currency after it: "250,000 naira", "5000 NGN", "5,000/=".
		if end+1 < len(toks) && toks[end+1].line == t.line {
			n := toks[end+1]
			if n.typ == tWord && (n.fold == "naira" || n.fold == "ngn") {
				end, conf = end+1, math.Max(conf, 0.9)
				if how == "bare" {
					how = "currency"
				}
			} else if n.text == "/" && end+2 < len(toks) && toks[end+2].text == "=" {
				end, conf = end+2, math.Max(conf, 0.9)
				if how == "bare" {
					how = "currency"
				}
			}
		}
		if how == "bare" {
			switch {
			case labelBefore(a.doc, i, amountLabels):
				conf, how = 0.85, "label"
			case actionBefore(a.doc, i) && (len(strings.ReplaceAll(t.text, ",", "")) >= 3 || strings.Contains(t.text, ",")):
				conf, how = 0.6, "context"
			case strings.Contains(t.text, ","):
				conf = 0.5
			}
		} else if labelBefore(a.doc, start, amountLabels) {
			how = "label"
		}
		kobo := int64(math.Round(v * 100))
		if kobo <= 0 || kobo > 1e15 {
			continue
		}
		if conf >= 0.5 {
			for k := start; k <= end; k++ {
				a.used[k] = true
			}
		}
		a.add(Entity{Kind: KindAmount, Value: strconv.FormatInt(kobo, 10), Kobo: kobo, Span: Span{toks[start].start, toks[end].end}, Line: t.line, Confidence: conf, How: how})
		i = end
	}
}

// labelBefore reports whether one of labels is just before token i, on its
// line or alone on the line above ("Amount:" then the figure).
func labelBefore(d *doc, i int, labels [][]string) bool {
	var words []string
	for j := i - 1; j >= 0 && len(words) < 5; j-- {
		t := d.toks[j]
		if t.line < d.toks[i].line-1 {
			break
		}
		if t.line == d.toks[i].line-1 && len(words) == 0 && !d.lineIsLabel(t.line) {
			break
		}
		if t.typ == tPunct {
			if t.text == ":" || t.text == "-" || t.text == "=" {
				continue
			}
			break
		}
		if t.typ != tWord {
			break
		}
		words = append([]string{t.canon}, words...)
		for _, l := range labels {
			if slices.Equal(words, l) {
				return true
			}
		}
	}
	return false
}

// actionBefore reports whether a word of paying is among the three words
// before token i on its line ("send 45000 to …").
func actionBefore(d *doc, i int) bool {
	for _, j := range d.prevWords(i, 3) {
		if actionWords[d.toks[j].canon] {
			return true
		}
	}
	return false
}

// AmountIn is the amount words say to pay, in kobo: the one amount said
// as money, or the one after a word of paying; 0 when none, or when it is
// not clear which. Numbers in skip (an account number) are set aside.
func AmountIn(text string, skip ...string) int64 {
	a := Read(text, Options{})
	e, ok := a.payAmount(skip...)
	if !ok {
		return 0
	}
	return e.Kobo
}

// payAmount is the amount to pay among those read: the only one said as
// money, or of several, the only one after a word of paying.
func (a *Analysis) payAmount(skip ...string) (Entity, bool) {
	var all []Entity
	for _, e := range a.All(KindAmount) {
		if e.Confidence >= 0.5 && !slices.Contains(skip, strings.Trim(e.Text, " ")) {
			all = append(all, e)
		}
	}
	switch len(all) {
	case 0:
		return Entity{}, false
	case 1:
		return all[0], true
	}
	var near []Entity
	for _, e := range all {
		if i := a.tokenAt(e.Span.Start); i >= 0 && actionBefore(a.doc, i) {
			near = append(near, e)
		}
	}
	if len(near) == 1 {
		return near[0], true
	}
	var labelled []Entity
	for _, e := range all {
		if e.How == "label" {
			labelled = append(labelled, e)
		}
	}
	if len(labelled) == 1 {
		return labelled[0], true
	}
	return Entity{}, false
}

// tokenAt is the token starting at byte off, or -1.
func (a *Analysis) tokenAt(off int) int {
	for i, t := range a.doc.toks {
		if t.start == off {
			return i
		}
	}
	return -1
}
