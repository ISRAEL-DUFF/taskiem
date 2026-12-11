package understanding

import (
	"slices"
	"strings"
	"unicode"
)

// Names: a person's or a business's name is read three ways, surest first:
//
//   - by a label: "Account Name: Ada Obi", "Beneficiary: …", "in the name
//     of …", or a label alone on its line with the name on the next (a
//     receipt read from a photo);
//   - by layout: a line that is only a name, beside the account;
//   - by elimination: what is left of a line once the number, the bank,
//     the amount, what it is for and the filler words ("pls", "send", "to",
//     "abeg") are taken out, when it looks like a name.
//
// Looking like a name: one to four words of letters (six for a business:
// "Bright Stores Ltd"), with no everyday word among them, written as names
// are (capitalised, or in capitals), or among the common Nigerian first
// names and surnames below. The list is a signal, not a gate: a name it
// does not hold ("Francise", a typo) is read by how it is written.

// names are common Nigerian first names and surnames, folded.
var names = set(
	// Yoruba
	"ade", "adeola", "adewale", "adebayo", "adeyemi", "adekunle", "ademola", "adesina", "adeleke", "aderemi", "adebisi", "ajayi", "akin",
	"akinola", "akinwale", "alabi", "babatunde", "bamidele", "bankole", "bisi", "bisola", "bola", "bolaji", "bukola", "damilola", "dayo",
	"femi", "folake", "funmi", "funmilayo", "gbenga", "ibukun", "idowu", "ife", "jide", "kayode", "kehinde", "kemi", "kunle", "lanre",
	"lola", "lateef", "mojisola", "niyi", "ola", "olamide", "olaleye", "olawale", "olu", "olumide", "oluwaseun", "oluwatobi", "omolara",
	"segun", "seun", "shola", "simi", "taiwo", "temitope", "tobi", "tolu", "tope", "toyin", "tunde", "wale", "wunmi", "yemi", "yetunde",
	"afolabi", "ogunleye", "ogundipe", "oyebanji", "fashola", "bakare", "salami", "ojo", "oyelaran", "olaniyan", "okonkwo", "ogunbiyi",
	"fadeyi", "bamgbose", "oyewole", "ogundele", "adio", "oladipo", "hassan", "fasanya", "oyedepo", "obasanjo", "awolowo", "adeniyi",
	"rukayat", "rasheedat", "abiodun", "iyabo", "titi", "yinka", "sade", "tayo", "lekan", "deji", "kola", "biodun", "seyi", "tola",
	// Igbo
	"ada", "adaeze", "adanna", "amaka", "amarachi", "chidi", "chidinma", "chika", "chinedu", "chinonso", "chioma", "chiamaka", "chukwu",
	"chukwudi", "chukwuemeka", "ebere", "ebuka", "emeka", "ifeanyi", "ifeoma", "ifunanya", "ijeoma", "ikechukwu", "ikenna", "kelechi",
	"nkechi", "nnamdi", "nneka", "obinna", "onyeka", "uche", "uchechi", "uchenna", "ugochi", "chinwe", "obiageli", "eze", "okafor",
	"okeke", "okoro", "nwosu", "nwankwo", "obi", "nwachukwu", "okonjo", "udeh", "mbah", "ibe", "ani", "obiora", "nnaji", "ezeh", "ugwu",
	"iroha", "amadi", "okorie", "uzor", "nwafor", "udoh", "ogbonna", "chukwuma", "nwachukwu", "onyekachi", "chibuike", "somto", "ezinne",
	"nwabueze", "okolie", "anyanwu", "onuoha", "kalu", "iwu", "agu", "ude", "onu", "orji", "nnadi", "ekwueme", "mba", "uba",
	// Hausa and the north
	"abdullahi", "abubakar", "abdulrahman", "aisha", "aminu", "bello", "danjuma", "danladi", "fatima", "garba", "habiba", "halima",
	"haruna", "hauwa", "ibrahim", "idris", "isa", "jamila", "kabiru", "lawal", "maryam", "muhammad", "mohammed", "musa", "nafisa",
	"sadiq", "sani", "shehu", "suleiman", "umar", "usman", "yakubu", "yusuf", "zainab", "adamu", "ali", "aliyu", "bashir", "hadiza",
	"ladi", "salisu", "tijani", "umaru", "zubairu", "dauda", "sadiya", "binta", "rabiu", "nasiru", "jibril", "auwal", "hamza", "khadija",
	// South-south and others
	"akpan", "bassey", "edet", "effiong", "ekanem", "etim", "okon", "udo", "mfon", "udeme", "ekpo", "essien", "efosa", "osagie", "ese",
	"omoregie", "ighodaro", "osaze", "tamuno", "briggs", "ebi", "tari", "preye", "ebiere", "oghenekaro", "ejiro", "ufuoma", "onome",
	"okpara", "ikpe", "inyang", "asuquo",
	// Names from English and the Bible, common in Nigeria
	"john", "francis", "peter", "paul", "james", "joseph", "daniel", "david", "samuel", "michael", "emmanuel", "victor", "victoria",
	"mary", "grace", "joy", "blessing", "patience", "precious", "esther", "ruth", "sarah", "deborah", "faith", "hope", "mercy", "favour",
	"godwin", "sunday", "monday", "friday", "gift", "goodness", "comfort", "charity", "peace", "praise", "success", "promise", "felix",
	"christopher", "stephen", "anthony", "benjamin", "isaac", "jacob", "moses", "elizabeth", "janet", "juliet", "gloria", "helen", "rose",
	"stella", "tina", "vivian", "jennifer", "lucy", "agnes", "bright", "kingsley", "wisdom", "innocent", "prosper", "godfrey", "chris",
	"henry", "philip", "simon", "thomas", "matthew", "mark", "luke", "andrew", "timothy", "johnson", "williams", "thompson", "george",
	"richard", "jude", "augustine", "cyril", "rita", "florence", "dorcas", "lydia", "martha", "naomi", "rebecca", "rachel", "tunde",
)

// purposeEnds are the words that end what a payment is for.
var purposeEnds = set("to", "into", "from", "via", "through", "and", "abeg", "please", "pls")

// readPurposes finds what a payment is for: "for rent", "for the goods",
// and a receipt's "Narration" with its words on the next line.
func (a *Analysis) readPurposes() {
	toks := a.doc.toks
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		var start int
		switch {
		case t.canon == "for" && !a.used[i]:
			start = i + 1
		case (t.canon == "narration" || t.canon == "purpose" || t.canon == "remark" || t.canon == "description" || t.canon == "reason") && a.doc.lineIsLabel(t.line):
			// The words after the label, or on the next line.
			start = i + 1
			for start < len(toks) && toks[start].typ == tPunct {
				start++
			}
		default:
			continue
		}
		var run []int
		for j := start; j < len(toks) && len(run) < 6; j++ {
			u := toks[j]
			if u.line != toks[start-1].line && (len(run) > 0 || u.line > toks[start-1].line+1) {
				break
			}
			// "for light bill to 0123…": what it is for ends where whom
			// it goes to begins.
			if a.used[j] || u.typ != tWord || len(run) > 0 && purposeEnds[u.canon] {
				break
			}
			run = append(run, j)
		}
		// "for 0123456789", "for Ada": not what it is for ("for" is "to"
		// in Pidgin; a name after it is the person).
		if len(run) == 0 || t.canon == "for" && (a.nameScore(run, -1) >= 0.7 || names[toks[run[0]].canon] && capitalised(toks[run[0]].text)) {
			continue
		}
		meaningful := false
		for _, j := range run {
			if !filler[toks[j].canon] || notNameWords[toks[j].canon] {
				meaningful = true
			}
		}
		if !meaningful {
			continue
		}
		// "the goods": the article is not kept.
		for len(run) > 1 && (toks[run[0]].canon == "the" || toks[run[0]].canon == "my" || toks[run[0]].canon == "our") {
			run = run[1:]
		}
		a.used[i] = true
		for _, j := range run {
			a.used[j] = true
		}
		a.add(Entity{Kind: KindPurpose, Value: a.Text[toks[run[0]].start:toks[run[len(run)-1]].end], Span: Span{toks[run[0]].start, toks[run[len(run)-1]].end},
			Line: toks[run[0]].line, Confidence: 0.7, How: "for"})
		i = run[len(run)-1]
	}
}

// nameWord reports whether token i may be part of a name.
func (a *Analysis) nameWord(i int) bool {
	t := a.doc.toks[i]
	if t.typ != tWord || a.used[i] || !isNameWord(t.text) {
		return false
	}
	c := t.canon
	if refWords[c] || bankTails[c] && c != "nigeria" && c != "nig" {
		return false
	}
	if businessWords[c] && capitalised(t.text) && i > 0 && a.nameWordBefore(i) {
		return true // "Chop Life Kitchen", "Bright Stores"
	}
	if filler[c] || notNameWords[c] {
		// "Sunday Etim", "Hope Okon": a common name that is also a word,
		// when written as a name beside another name.
		if !names[c] || !capitalised(t.text) {
			return false
		}
		for _, j := range []int{i - 1, i + 1} {
			if j >= 0 && j < len(a.doc.toks) && a.doc.toks[j].line == t.line && a.doc.toks[j].typ == tWord && !a.used[j] &&
				capitalised(a.doc.toks[j].text) && !filler[a.doc.toks[j].canon] && !notNameWords[a.doc.toks[j].canon] {
				return true
			}
		}
		return false
	}
	return true
}

// isNameWord: letters, maybe with an apostrophe, a dash or a full stop
// (an initial: "A.").
func isNameWord(s string) bool {
	letters := 0
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.Is(unicode.Mn, r):
			letters++
		case r == '\'' || r == '-' || r == '.':
		default:
			return false
		}
	}
	return letters > 0
}

func capitalised(s string) bool {
	for _, r := range s {
		return unicode.IsUpper(r)
	}
	return false
}

func allCaps(s string) bool {
	has := false
	for _, r := range s {
		if unicode.IsLower(r) {
			return false
		}
		if unicode.IsLetter(r) {
			has = true
		}
	}
	return has
}

// nameScore is how much a run of tokens looks like a name (0 when it
// cannot be one); acct is the account's line, or -1.
func (a *Analysis) nameScore(run []int, acct int) float64 {
	toks := a.doc.toks
	titled := len(a.dropTitles(run)) < len(run)
	run = a.dropTitles(run)
	n := len(run)
	if n == 0 {
		return 0
	}
	business, hits, caps, upper := false, 0, true, true
	for _, j := range run {
		t := toks[j]
		if businessWords[t.canon] {
			business = true
		}
		if names[t.canon] {
			hits++
		}
		if !capitalised(t.text) {
			caps = false
		}
		if !allCaps(t.text) {
			upper = false
		}
	}
	var s float64
	switch {
	case business && n >= 2 && n <= 6:
		s = 0.55
	case n == 1:
		s = 0.25
	case n <= 3:
		s = 0.5
	case n == 4:
		s = 0.45
	default:
		return 0
	}
	if business && hits == 0 && !caps {
		return 0
	}
	s += 0.15 * float64(min(hits, 2))
	near := acct >= 0 && abs(toks[run[0]].line-acct) <= 1
	// A line in lower case but for its first letter, as a phone's keyboard
	// writes it ("Folami aliat motunrayo"), says as little as one all in
	// lower case: beside the account's number or its bank, it may be the
	// name.
	keyboard := a.keyboardCase(run) && (near || acct >= 0 && abs(toks[run[0]].line-acct) <= 2 && a.bankNear(toks[run[0]].line))
	switch {
	case caps || upper:
		s += 0.1
	case keyboard:
	case hits == 0 && (!a.lowerOnly() || !near):
		// Words in lower case no list knows: not a name, unless the whole
		// message is in lower case and they are beside the account.
		s -= 0.25
	}
	if titled && n == 1 {
		// "Mr Okoli", "Mama Nkem": a title says a person follows.
		s += 0.2
	}
	if acct >= 0 {
		line := toks[run[0]].line
		switch d := abs(line - acct); {
		case d == 0:
			s += 0.1
		case d <= 2:
			s += 0.05
		case d > 3:
			s -= 0.1
		}
	}
	return s
}

// dropTitles takes a title off the front of a person's name ("Mrs Bisi
// Adeyemi" is "Bisi Adeyemi"); a business's name keeps it ("Mama Put
// Ventures").
func (a *Analysis) dropTitles(run []int) []int {
	for _, j := range run {
		if businessWords[a.doc.toks[j].canon] {
			return run
		}
	}
	for len(run) > 1 && titles[strings.TrimSuffix(a.doc.toks[run[0]].canon, ".")] {
		run = run[1:]
	}
	return run
}

// readNames finds names: by labels, then layout and elimination.
func (a *Analysis) readNames() {
	toks := a.doc.toks
	acct := -1
	if e, ok := a.Best(KindAccount); ok {
		acct = e.Line
	}
	type cand struct {
		run   []int
		score float64
		how   string
	}
	var found []cand
	// By labels.
	for i := 0; i < len(toks); i++ {
		n, ok := a.labelAt(i)
		if !ok {
			continue
		}
		j := i + n
		for j < len(toks) && toks[j].line == toks[i].line && (toks[j].text == ":" || toks[j].text == "-" || toks[j].text == "=") {
			j++
		}
		// The name on the next line, when the label is alone on its line.
		if j >= len(toks) || toks[j].line != toks[i].line {
			if j < len(toks) && toks[j].line == toks[i].line+1 && !a.startsLabel(j) {
				// ok: the next line
			} else {
				continue
			}
		}
		var run []int
		for k := j; k < len(toks) && toks[k].line == toks[j].line && len(run) < 7; k++ {
			if toks[k].typ == tPunct && (toks[k].text == "&" || toks[k].text == "." && len(run) > 0 && len(toks[run[len(run)-1]].text) == 1) {
				continue
			}
			if toks[k].typ != tWord || a.used[k] || !isNameWord(toks[k].text) || refWords[toks[k].canon] {
				break
			}
			if filler[toks[k].canon] && !names[toks[k].canon] && !businessWords[toks[k].canon] {
				break
			}
			run = append(run, k)
		}
		run = a.dropTitles(run)
		if len(run) == 0 || len(run) > 6 {
			continue
		}
		bad := false
		for _, k := range run {
			if notNameWords[toks[k].canon] && !businessWords[toks[k].canon] && !names[toks[k].canon] {
				bad = true
			}
		}
		if bad {
			continue
		}
		for k := i; k < j; k++ {
			a.used[k] = true
		}
		found = append(found, cand{run, 0.95, "label"})
		for _, k := range run {
			a.used[k] = true
		}
		i = run[len(run)-1]
	}
	// By layout and elimination: runs of name words on each line.
	for i := 0; i < len(toks); i++ {
		if !a.nameWord(i) && !a.initialAt(i) {
			continue
		}
		run := []int{i}
		j := i + 1
		if a.initialAt(i) {
			j++ // the initial's full stop
		}
		for j < len(toks) && toks[j].line == toks[i].line {
			if a.initialAt(j) {
				run = append(run, j)
				j += 2
				continue
			}
			if !a.nameWord(j) {
				break
			}
			run = append(run, j)
			j++
		}
		i = run[len(run)-1]
		// A business's name may hold everyday words: "Chop Life Kitchen".
		if businessWords[toks[i].canon] {
			for k := run[0] - 1; k >= 0 && toks[k].line == toks[i].line && toks[k].typ == tWord && !a.used[k] && capitalised(toks[k].text) &&
				!refWords[toks[k].canon] && len(run) < 6; k-- {
				run = append([]int{k}, run...)
			}
		}
		for _, sub := range a.splitCase(run) {
			if len(sub) == 1 && a.initialAt(sub[0]) {
				continue
			}
			s := a.nameScore(sub, acct)
			how := "elimination"
			if a.onlyOnLine(sub) {
				how = "layout"
				s += 0.05
			}
			kept := a.dropTitles(sub)
			if len(kept) == 1 {
				// One word after "to", "give" or "pay": "send 20k to Tunde".
				if p := a.doc.prevWords(sub[0], 1); len(p) == 1 && (toks[p[0]].canon == "to" || toks[p[0]].canon == "give" || toks[p[0]].canon == "pay") &&
					(capitalised(toks[sub[0]].text) || names[toks[sub[0]].canon]) {
					s += 0.25
				}
				// One word ending the account's line, after its number or
				// bank: "0123456789 GTB Chidi".
				if a.endsAccountLine(kept[0]) {
					s += 0.25
				}
			}
			if s >= 0.5 {
				found = append(found, cand{kept, s, how})
			}
		}
	}
	for _, c := range found {
		run := c.run
		v := a.Text[toks[run[0]].start:toks[run[len(run)-1]].end]
		v = strings.TrimRight(strings.Join(strings.Fields(v), " "), ".,;:-")
		a.add(Entity{Kind: KindName, Value: v, Span: Span{toks[run[0]].start, toks[run[len(run)-1]].end}, Line: toks[run[0]].line,
			Confidence: c.score, How: c.how})
	}
}

// labelAt reads a name's label at token i: n is how many tokens it takes.
// A label of one word ("Name", "Beneficiary") counts at the start of a line
// or before a colon or a dash; a longer one anywhere.
func (a *Analysis) labelAt(i int) (int, bool) {
	toks := a.doc.toks
	best := 0
	for _, l := range nameLabels {
		if i+len(l) > len(toks) {
			continue
		}
		ok := true
		for k, w := range l {
			t := toks[i+k]
			if t.typ != tWord || t.line != toks[i].line || t.canon != w {
				ok = false
				break
			}
		}
		if ok && len(l) > best {
			best = len(l)
		}
	}
	if best == 0 {
		return 0, false
	}
	// An account label ("Account Number", "Beneficiary Account") is not a
	// name's.
	if e := i + best; e < len(toks) && toks[e].line == toks[i].line && toks[e].typ == tWord {
		if c := toks[e].canon; c == "account" || c == "number" || c == "bank" {
			return 0, false
		}
	}
	if best == 1 {
		atStart := a.lineStart(i)
		next := i + 1
		colon := next < len(toks) && toks[next].line == toks[i].line && (toks[next].text == ":" || toks[next].text == "-")
		afterComma := i > 0 && toks[i-1].line == toks[i].line && toks[i-1].text == ","
		if !atStart && !colon && !afterComma {
			return 0, false
		}
		// "Name" alone is a label only when a name follows it on the line,
		// or it is alone on its line.
	}
	return best, true
}

// lineStart reports whether token i is the first word of its line.
func (a *Analysis) lineStart(i int) bool {
	for j := i - 1; j >= 0 && a.doc.toks[j].line == a.doc.toks[i].line; j-- {
		if a.doc.toks[j].typ != tPunct {
			return false
		}
	}
	return true
}

// startsLabel reports whether token i starts a label of any kind.
func (a *Analysis) startsLabel(i int) bool {
	toks := a.doc.toks
	for _, ls := range [][][]string{nameLabels, accountLabels, bankLabels, amountLabels} {
		for _, l := range ls {
			if i+len(l) > len(toks) {
				continue
			}
			ok := true
			for k, w := range l {
				if toks[i+k].canon != w || toks[i+k].line != toks[i].line {
					ok = false
					break
				}
			}
			if ok {
				return true
			}
		}
	}
	return false
}

// onlyOnLine reports whether a run is everything on its line but
// punctuation and filler words.
func (a *Analysis) onlyOnLine(run []int) bool {
	for _, i := range a.doc.line(a.doc.toks[run[0]].line) {
		if slices.Contains(run, i) {
			continue
		}
		t := a.doc.toks[i]
		if t.typ == tPunct || t.typ == tWord && filler[t.canon] {
			continue
		}
		return false
	}
	return true
}

// initialAt reports whether token i is an initial: one capital letter and
// its full stop ("A. Bello").
func (a *Analysis) initialAt(i int) bool {
	toks := a.doc.toks
	t := toks[i]
	if t.typ != tWord || a.used[i] || len([]rune(t.text)) != 1 || !capitalised(t.text) || i+2 >= len(toks) {
		return false
	}
	return toks[i+1].text == "." && toks[i+1].glued && toks[i+2].line == t.line && toks[i+2].typ == tWord
}

// splitCase splits a run where its writing changes, between words written
// as names (capitalised or in capitals) and words in lower case: "bnak
// Rotimi Alakija" is "bnak" and "Rotimi Alakija". A run in one case is
// itself.
func (a *Analysis) splitCase(run []int) [][]int {
	if a.keyboardCase(run) {
		return [][]int{run}
	}
	var out [][]int
	var cur []int
	prev := false
	for k, i := range run {
		c := capitalised(a.doc.toks[i].text)
		if k > 0 && c != prev {
			out = append(out, cur)
			cur = nil
		}
		cur = append(cur, i)
		prev = c
	}
	return append(out, cur)
}

// endsAccountLine reports whether token i is the last word of the account's
// line (filler and punctuation aside) and comes straight after the account
// number or the bank.
func (a *Analysis) endsAccountLine(i int) bool {
	toks := a.doc.toks
	acct, ok := a.Best(KindAccount)
	if !ok || toks[i].line != acct.Line || i == 0 {
		return false
	}
	for j := i + 1; j < len(toks) && toks[j].line == toks[i].line; j++ {
		if toks[j].typ != tPunct && (toks[j].typ != tWord || !filler[toks[j].canon]) {
			return false
		}
	}
	at := toks[i-1].start
	for _, e := range a.Entities {
		if (e.Kind == KindAccount || e.Kind == KindBank) && at >= e.Span.Start && at < e.Span.End {
			return true
		}
	}
	return false
}

// keyboardCase reports whether a run of two or more words starts its line
// with a capital, as a phone's keyboard writes it, and the rest are in
// lower case: "Folami aliat motunrayo".
func (a *Analysis) keyboardCase(run []int) bool {
	toks := a.doc.toks
	if len(run) < 2 || !a.lineStart(run[0]) || !capitalised(toks[run[0]].text) || allCaps(toks[run[0]].text) {
		return false
	}
	for _, i := range run[1:] {
		if strings.ToLower(toks[i].text) != toks[i].text {
			return false
		}
	}
	return true
}

// bankNear reports whether a bank is named on the line or a line beside it.
func (a *Analysis) bankNear(line int) bool {
	for _, e := range a.Entities {
		if e.Kind == KindBank && abs(e.Line-line) <= 1 {
			return true
		}
	}
	return false
}

// lowerOnly reports whether the message has no capital letter at all: its
// writing then says nothing about which words are names.
func (a *Analysis) lowerOnly() bool {
	for _, r := range a.Text {
		if unicode.IsUpper(r) {
			return false
		}
	}
	return true
}

// nameWordBefore reports whether the token before i, on its line, is a
// capitalised word no reader took.
func (a *Analysis) nameWordBefore(i int) bool {
	p := a.doc.toks[i-1]
	return p.line == a.doc.toks[i].line && p.typ == tWord && !a.used[i-1] && capitalised(p.text)
}
