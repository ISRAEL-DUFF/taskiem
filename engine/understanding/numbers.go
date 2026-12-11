package understanding

import (
	"math"
	"regexp"
	"slices"
	"sort"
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
	toks := a.doc.toks
	for _, m := range phoneRe.FindAllStringIndex(a.Text, -1) {
		raw := a.Text[m[0]:m[1]]
		i := a.tokenAt(m[0])
		if strings.Contains(raw, "\n") || i < 0 {
			continue
		}
		// A phone is not stuck to more digits: "080312345678" is not one.
		if m[1] < len(a.Text) && a.Text[m[1]] >= '0' && a.Text[m[1]] <= '9' {
			continue
		}
		typed := strings.NewReplacer("(", "", ")", "").Replace(raw)
		if !strings.HasPrefix(strings.TrimSpace(typed), "+") && strings.HasPrefix(digitsIn(typed), phonenum.DefaultCountry) && len(digitsIn(typed)) == 13 {
			// "234 803 123 4567" in a message: the country's code without
			// its plus (sign-in asks for the plus; a message does not).
			// Not after a word that says reference ("ref 2347012345678",
			// "session id 234…"): such numbers can start as a phone does.
			if refBefore(a.doc, i) {
				a.markSpan(m[0], m[1])
				a.add(Entity{Kind: KindRef, Value: digitsIn(raw), Span: Span{m[0], m[1]}, Line: toks[i].line, Confidence: 0.9, How: "label"})
				continue
			}
			// "pay 234 7012345678 opay": ten digits written whole after
			// "234" are an account's (a wallet's account is the phone
			// without its 0); the "234" is set aside, not read as money.
			if toks[i].text == phonenum.DefaultCountry && i+1 < len(toks) && toks[i+1].typ == tNum && len(toks[i+1].text) == 10 && !toks[i+1].glued {
				a.used[i] = true
				continue
			}
			typed = "+" + strings.TrimSpace(typed)
		}
		p, err := phonenum.Normalise(typed)
		if err != nil {
			continue
		}
		a.markSpan(m[0], m[1])
		a.add(Entity{Kind: KindPhone, Value: p, Span: Span{m[0], m[1]}, Line: toks[i].line, Confidence: 0.9, How: "pattern"})
	}
}

// phoneShaped reports whether ten digits are a Nigerian mobile number
// written without its 0 ("8031234567").
func phoneShaped(digits string) bool {
	return len(digits) == 10 && allDigits(digits) && (digits[0] >= '7' && digits[0] <= '9') && (digits[1] == '0' || digits[1] == '1')
}

// phoneWords say a number is a phone: "call me on 8031234567", "his
// number is …", "WhatsApp: …".
var phoneWords = set("call", "phone", "tel", "telephone", "whatsapp", "line", "mobile", "cell", "contact", "sms", "text", "ring", "dial", "fone")

// phoneBefore reports whether a word among the four before token i on its
// line says the number is a phone. "Number" says so too, unless a word
// before it says what number ("account number", "order number").
func phoneBefore(d *doc, i int) bool {
	seen := 0
	for j := i - 1; j >= 0 && d.toks[j].line == d.toks[i].line; j-- {
		t := d.toks[j]
		if t.typ == tPunct {
			continue
		}
		if seen++; seen > 4 || t.typ != tWord {
			return false
		}
		if phoneWords[t.canon] {
			return true
		}
		if t.canon == "number" {
			if j > 0 && d.toks[j-1].line == t.line && (accountWords[d.toks[j-1].canon] || refWords[d.toks[j-1].canon] || bankTails[d.toks[j-1].canon]) {
				return false
			}
			return true
		}
		if accountWords[t.canon] {
			return false
		}
	}
	return false
}

// phoneSaid reports whether a word that only a phone has ("call",
// "phone", "WhatsApp", not "number") is said beside the digits from
// token first to token last.
func phoneSaid(d *doc, first, last int) bool {
	seen := 0
	for j := first - 1; j >= 0 && d.toks[j].line == d.toks[first].line; j-- {
		t := d.toks[j]
		if t.typ == tPunct {
			continue
		}
		if seen++; seen > 4 || t.typ != tWord {
			break
		}
		if phoneWords[t.canon] {
			return true
		}
	}
	return wordAfter(d, last, phoneWords)
}

// bankBeside reports whether a bank is named on the line, or a line
// either side of it.
func bankBeside(banks []Entity, line int) bool {
	return slices.ContainsFunc(banks, func(b Entity) bool { return abs(b.Line-line) <= 1 })
}

// phoneAfter: "8031234567 is my number", "8031234567 (WhatsApp)".
func phoneAfter(d *doc, i int) bool {
	return wordAfter(d, i, phoneWords) || wordAfter(d, i, numberWord)
}

var numberWord = set("number")

// markSpan marks the tokens inside a span as explained.
func (a *Analysis) markSpan(start, end int) {
	toks := a.doc.toks
	for i := sort.Search(len(toks), func(k int) bool { return toks[k].start >= start }); i < len(toks) && toks[i].start < end; i++ {
		if toks[i].end <= end {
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
			if t.line != last.line || strings.TrimSpace(between) != "" && strings.TrimSpace(between) != "-" || len(between) > 3 {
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
			group := run[s:e]
			// Ten digits in many groups are an account only as people
			// group one, in twos and more ("01 23 45 67 89"), or in three
			// groups at most: "1 1 1 1 1 1 1 1 1 1" is not one.
			if len(group) > 3 && slices.ContainsFunc(group, func(k int) bool { return len(toks[k].text) < 2 }) {
				s++
				continue
			}
			first, last := group[0], group[len(group)-1]
			s = e
			digits := ""
			for _, k := range group {
				digits += toks[k].text
			}
			span := Span{toks[first].start, toks[last].end}
			line := toks[first].line
			// Stuck to letters, a plus or a currency: a code, a phone or
			// money. Not stuck to a word for an account or a bank's name
			// ("acct0123456789", "a/c0123456789", "gtb0123456789").
			if first > 0 && toks[first].glued {
				p := toks[first-1]
				labelled := p.canon == "account" || p.canon == "nuban" || bankEndsAt(banks, p.end)
				if p.typ == tWord && !labelled || p.text == "+" || p.text == "₦" || p.text == "#" && !refBefore(a.doc, first) {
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
			// "call me on 8031234567", "his number is 8031234567": a phone
			// written without its 0, not an account. "Number" alone beside a
			// bank ("Number: 9128940507 / Bank: Moniepoint") is the
			// account's: a wallet's account is often its phone without the 0.
			if phoneShaped(digits) && (phoneBefore(a.doc, first) || phoneAfter(a.doc, last)) &&
				(phoneSaid(a.doc, first, last) || !bankBeside(banks, line)) {
				if p, err := phonenum.Normalise("0" + digits); err == nil {
					for k := first; k <= last; k++ {
						a.used[k] = true
					}
					a.add(Entity{Kind: KindPhone, Value: p, Span: span, Line: line, Confidence: 0.8, How: "label"})
					continue
				}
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
	a.twoAccounts()
	a.readWalletAccount(banks)
}

// bankEndsAt reports whether a bank read ends at byte off.
func bankEndsAt(banks []Entity, off int) bool {
	return slices.ContainsFunc(banks, func(b Entity) bool { return b.Span.End == off && b.Confidence >= minField })
}

// twoAccounts puts two account numbers in doubt when the words do not
// tell them apart ("send 5k to 0123456789 or 0987654321 gtb"): neither is
// picked as surer for being first or nearer the word of paying; the frame
// then says the account is unsure. Only a label ("Account Number:") on
// one alone tells them apart. A list to pay (Options.Paying) has an
// account a line.
func (a *Analysis) twoAccounts() {
	if a.opt.Paying {
		return
	}
	var idx []int
	values := map[string]bool{}
	for k, e := range a.Entities {
		if e.Kind == KindAccount && e.Confidence >= minField {
			idx = append(idx, k)
			values[e.Value] = true
		}
	}
	if len(values) < 2 {
		return
	}
	labelled, top := 0, 0.0
	for _, k := range idx {
		e := a.Entities[k]
		if i := a.tokenAt(e.Span.Start); i >= 0 && labelBefore(a.doc, i, accountLabels) {
			labelled++
		}
		top = max(top, e.Confidence)
	}
	if labelled == 1 {
		return
	}
	for _, k := range idx {
		a.Entities[k].Confidence = top
	}
}

// readWalletAccount reads a wallet's account written as its holder's
// phone ("Palmpay 08031234567 Chidi Okeke"): such wallets (phoneWallets)
// number an account by the phone without its 0. When one is named, on the
// phone's line or next to it, and no account was read, the one phone
// there is read as the account, in doubt (How "wallet"); never a phone a
// word says is one ("call me on 0803…").
func (a *Analysis) readWalletAccount(banks []Entity) {
	for _, e := range a.Entities {
		if e.Kind == KindAccount && e.Confidence >= minField {
			return
		}
	}
	var found []Entity
	for _, p := range a.All(KindPhone) {
		if !strings.HasPrefix(p.Value, "+234") || len(p.Value) != 14 {
			continue
		}
		if i := a.tokenAt(p.Span.Start); i >= 0 && (phoneBefore(a.doc, i) || refBefore(a.doc, i)) {
			continue
		}
		if slices.ContainsFunc(banks, func(b Entity) bool { return phoneWallets[b.Value] && abs(b.Line-p.Line) <= 1 }) {
			found = append(found, p)
		}
	}
	if len(found) != 1 {
		return
	}
	p := found[0]
	a.add(Entity{Kind: KindAccount, Value: p.Value[4:], Text: p.Text, Span: p.Span, Line: p.Line, Confidence: 0.6, How: "wallet"})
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

// accountNear reports whether a word among the few before the number on
// its line, or the line above, says it is an account. Only a few: a word
// far back on a long line is about something else ("pay Chidi 20k, and
// call me on 8031234567").
func accountNear(d *doc, i, line int) bool {
	seen := 0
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
		if t.typ == tPunct {
			continue
		}
		if seen++; seen > 4 {
			return false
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
		"items", "item", "days", "day", "hours", "hour", "hrs", "mins", "minutes", "years", "yrs", "months", "weeks", "litres", "liters", //nolint:misspell // as people write it
		"l", "ml", "x", "times", "people", "persons", "pairs", "dozen", "crates", "crate", "tins", "tin", "packs", "pack", "plates", "plate",
		"am", "pm", "percent", "st", "nd", "rd", "th")
	thousandsRe = regexp.MustCompile(`^\d{1,3}(,\d{3})+(\.\d{1,2})?$|^\d+(\.\d{1,2})?$`)
	// commaPointRe is a figure with a comma for its decimal point ("1,5m",
	// "2,5k"): read so only before k or m, where it cannot be thousands.
	commaPointRe = regexp.MustCompile(`^\d{1,3},\d{1,2}$`)
	// thousandsGroupRe is a group of thousands written apart ("000"), the
	// last maybe with its kobo ("000.50").
	thousandsGroupRe = regexp.MustCompile(`^\d{3}(\.\d{1,2})?$`)
)

// readAmounts finds money. Each is kept with how sure it is: a bare number
// with nothing saying it is money is kept at 0.25, for a model's answer to
// be checked against, never read as an amount by itself. In a list to pay
// (Options.Paying), the one figure of a line that is not its account is
// its amount ("Chidi Okeke GTB 0123456789 5000").
func (a *Analysis) readAmounts() {
	toks := a.doc.toks
	type bareFigure struct{ entity, start, end int }
	var bare []bareFigure
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if t.typ != tNum || a.used[i] {
			continue
		}
		figure := t.text
		if commaPointRe.MatchString(figure) && i+1 < len(toks) && toks[i+1].glued && (toks[i+1].fold == "k" || toks[i+1].fold == "m") {
			figure = strings.Replace(figure, ",", ".", 1)
		}
		// Inside a code, a letter stuck to what comes before it: an order's
		// reference "AD-C7N2NE" holds no ₦2.
		if i > 1 && t.glued && toks[i-1].glued && (toks[i-2].typ == tWord || toks[i-2].typ == tNum) {
			continue
		}
		// A currency before it: "₦45,000", "N45000", "NGN 5,000", "#8000".
		currency := false
		if i > 0 && toks[i-1].line == t.line && !a.used[i-1] {
			p := toks[i-1]
			currency = p.text == "₦" || p.typ == tWord && currencyWords[p.fold] || p.text == "#" && !refBefore(a.doc, i-1)
		}
		if !thousandsRe.MatchString(figure) {
			// "N45,000.555" is not money Taskiem can pay, but its "N" is a
			// currency all the same: never a name.
			if currency && t.glued {
				a.used[i-1] = true
			}
			continue
		}
		// "₦ 45 000", "45 000 naira": the thousands written apart, read
		// as one figure after a currency or before one, on its line, or
		// on a line of a list to pay ("Chidi GTB 0123456789 45 000"). The
		// last group may carry kobo ("₦45 000.50").
		last := i
		if allDigits(figure) && len(figure) <= 3 {
			j := i
			for j+1 < len(toks) && toks[j+1].line == t.line && toks[j+1].typ == tNum && thousandsGroupRe.MatchString(toks[j+1].text) &&
				!a.used[j+1] && a.Text[toks[j].end:toks[j+1].start] == " " {
				j++
				if !allDigits(toks[j].text) {
					break
				}
			}
			if j > i {
				n := j + 1
				after := n < len(toks) && toks[n].line == t.line && (toks[n].typ == tWord && (toks[n].fold == "naira" || toks[n].fold == "ngn") || toks[n].text == "/")
				if currency || after || a.opt.Paying {
					for k := i + 1; k <= j; k++ {
						figure += toks[k].text
					}
					last = j
				}
			}
		}
		v, err := strconv.ParseFloat(strings.ReplaceAll(figure, ",", ""), 64)
		if err != nil || v <= 0 {
			continue
		}
		start, end := i, last
		conf, how := 0.25, "bare"
		// A code: stuck to a word or a dash after a word ("INV-2291").
		if i > 0 && t.glued && toks[i-1].typ == tWord && !currencyWords[toks[i-1].fold] {
			continue
		}
		if i > 1 && t.glued && toks[i-1].text == "-" && toks[i-1].glued && toks[i-2].typ == tWord {
			continue
		}
		if currency {
			start, conf, how = i-1, 0.9, "currency"
		}
		// A multiplier after it: "45k", "1.2m", "45 thousand".
		if last+1 < len(toks) && toks[last+1].line == t.line && toks[last+1].typ == tWord {
			n := toks[last+1]
			if m, ok := gluedMultipliers[n.fold]; ok && n.glued || !n.glued && spacedMultipliers[n.fold] > 0 {
				if !ok {
					m = spacedMultipliers[n.fold]
				}
				v *= m
				end = last + 1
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
			case actionBefore(a.doc, i) && (len(strings.ReplaceAll(figure, ",", "")) >= 3 || strings.Contains(figure, ",")):
				conf, how = 0.6, "context"
			case strings.Contains(figure, ","):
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
		if how == "bare" && len(digitsIn(figure)) >= 3 {
			bare = append(bare, bareFigure{len(a.Entities) - 1, start, end})
		}
		i = end
	}
	if !a.opt.Paying {
		return
	}
	// A list to pay: of a line's figures, the one bare figure of three
	// digits or more is its amount, when nothing else on the line is.
	figures := map[int]int{} // per line, its money and its bare figures
	for _, x := range a.Entities {
		if x.Kind == KindAmount && (x.Confidence >= minField || x.How == "bare" && len(digitsIn(x.Text)) >= 3) {
			figures[x.Line]++
		}
	}
	for _, f := range bare {
		if figures[a.Entities[f.entity].Line] != 1 {
			continue
		}
		a.Entities[f.entity].Confidence, a.Entities[f.entity].How = 0.6, "list"
		for k := f.start; k <= f.end; k++ {
			a.used[k] = true
		}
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
	toks := a.doc.toks
	i := sort.Search(len(toks), func(k int) bool { return toks[k].start >= off })
	if i < len(toks) && toks[i].start == off {
		return i
	}
	return -1
}
