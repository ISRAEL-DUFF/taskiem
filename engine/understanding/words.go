package understanding

import "strings"

// Words a feature looks for in a message, read as the readers read it:
// folded, with shorthand spelt out ("pls" is please, "acct" account), as
// words next to each other. The chat's actions say what they are by them
// ("owes", "cash in", "invoice"); what follows a word is free words a
// field takes ("spent 12k on diesel": on what, diesel).

// phraseWords are a phrase's words as the readers cut them.
func phraseWords(p string) []string {
	var out []string
	for _, t := range tokenise(clean(p)).toks {
		if t.typ != tPunct {
			out = append(out, t.canon)
		}
	}
	return out
}

// Where is where the first of the phrases is said, as written; ok is
// false when none is.
func (a *Analysis) Where(phrases ...string) (Span, bool) {
	i, n := a.phraseAt(phrases)
	if i < 0 {
		return Span{}, false
	}
	return Span{a.doc.toks[i].start, a.doc.toks[i+n-1].end}, true
}

// Says reports whether the message says one of the phrases.
func (a *Analysis) Says(phrases ...string) bool {
	i, _ := a.phraseAt(phrases)
	return i >= 0
}

// phraseAt is the first token of the earliest phrase said, and how many
// tokens it takes; -1 when none.
func (a *Analysis) phraseAt(phrases []string) (int, int) { return a.phraseFrom(phrases, 0) }

// phraseFrom is phraseAt from token from on.
func (a *Analysis) phraseFrom(phrases []string, from int) (int, int) {
	toks := a.doc.toks
	var words [][]string
	for _, p := range phrases {
		if w := phraseWords(p); len(w) > 0 {
			words = append(words, w)
		}
	}
	for i := from; i < len(toks); i++ {
		for _, w := range words {
			if i+len(w) > len(toks) {
				continue
			}
			ok := true
			for k, x := range w {
				t := toks[i+k]
				if t.typ == tPunct || t.line != toks[i].line || t.canon != x && t.fold != x {
					ok = false
					break
				}
			}
			if ok {
				return i, len(w)
			}
		}
	}
	return -1, 0
}

// After are up to max words after one of the phrases said, on its line:
// up to punctuation, a word a reader took (an amount, a name, a bank) or
// the end; the first time a phrase is said with words after it ("an
// invoice for Bola Ahmed 40k for catering": catering). "" when none.
func (a *Analysis) After(max int, phrases ...string) string {
	toks := a.doc.toks
	from := 0
	for {
		i, n := a.phraseFrom(phrases, from)
		if i < 0 {
			return ""
		}
		start, end := -1, -1
		for j := i + n; j < len(toks) && toks[j].line == toks[i].line && j-(i+n) < max; j++ {
			t := toks[j]
			if t.typ == tPunct && t.text != "'" && t.text != "-" || a.taken(j) {
				break
			}
			if start < 0 {
				start = j
			}
			end = j
		}
		if start >= 0 {
			return strings.TrimSpace(a.Text[toks[start].start:toks[end].end])
		}
		from = i + 1
	}
}

// taken reports whether token j is inside an entity a reader found.
func (a *Analysis) taken(j int) bool {
	t := a.doc.toks[j]
	for _, e := range a.Entities {
		if e.Kind != KindPurpose && t.start >= e.Span.Start && t.end <= e.Span.End {
			return true
		}
	}
	return false
}

// NameRuns are runs of words written as a person's name that no reader
// took ("remind Ngozi of what she owes": Ngozi): capitalised, or a
// common Nigerian name, never an everyday or a filler word, with a title
// before kept ("Mama Tunde"), and never one of the words except (the
// action's own: "Remind"). A feature that knows a name is there (an
// action whose words say who) reads one from them.
func (a *Analysis) NameRuns(except ...string) []string {
	toks := a.doc.toks
	skip := map[string]bool{}
	for _, e := range except {
		for _, w := range phraseWords(e) {
			skip[w] = true
		}
	}
	var out []string
	for i := 0; i < len(toks); i++ {
		if !a.runWord(i) || skip[toks[i].canon] {
			continue
		}
		start := i
		for start > 0 && toks[start-1].line == toks[i].line && toks[start-1].typ == tWord && (titles[toks[start-1].canon] || nameTitles[toks[start-1].canon]) {
			start--
		}
		end := i
		for end+1 < len(toks) && end-start < 3 && toks[end+1].line == toks[i].line && a.runWord(end+1) && !skip[toks[end+1].canon] {
			end++
		}
		out = append(out, a.Text[toks[start].start:toks[end].end])
		i = end
	}
	return out
}

// nameTitles are words before a name that are part of how people call
// someone ("Mama Tunde", "Iya Bisi", "Aunty Ngozi").
var nameTitles = set("mama", "baba", "iya", "aunty", "auntie", "uncle", "oga", "madam", "bros", "sister", "brother", "mummy", "daddy")

// IsTitle reports whether a word is a title or a word people call someone
// by before their name ("Mr", "Alhaji", "Mama", "Oga"): never a first
// name of its own.
func IsTitle(w string) bool {
	w = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(w)), ".")
	return titles[w] || nameTitles[w]
}

// TitleBefore is name with the title before it in the message kept
// ("Tunde" written "Mama Tunde"), as people call someone.
func (a *Analysis) TitleBefore(name string, at Span) string {
	toks := a.doc.toks
	for i, t := range toks {
		if t.start != at.Start {
			continue
		}
		if i > 0 && toks[i-1].typ == tWord && toks[i-1].line == t.line && nameTitles[toks[i-1].canon] {
			return a.Text[toks[i-1].start:at.End]
		}
		break
	}
	return name
}

// runWord reports whether token i may be in a run of a name's words.
func (a *Analysis) runWord(i int) bool {
	t := a.doc.toks[i]
	if t.typ != tWord || a.taken(i) || filler[t.canon] || notNameWords[t.canon] || actionWords[t.canon] || titles[t.canon] || nameTitles[t.canon] || !isNameWord(t.text) {
		return false
	}
	return capitalised(t.text) || names[t.canon]
}

// Rest is the rest of the line after the first of the phrases said, as
// written (an address: "deliver to 12 Herbert Macaulay, Yaba"), up to the
// end of its sentence; "" when none is said or nothing follows. Of
// phrases said one inside another, the one that ends last ("my address
// is": after "is"); a dot after a short form ("No.", "St.", "Ave.") or
// before a place's name ("Allen Avenue. Ikeja") ends no sentence.
func (a *Analysis) Rest(phrases ...string) string {
	i, n := a.phraseAt(phrases)
	if i < 0 {
		return ""
	}
	toks := a.doc.toks
	for j := i; j < i+n; j++ {
		for _, p := range phrases {
			if w := phraseWords(p); len(w) > 0 && j+len(w) > i+n && a.phraseIs(j, w, toks[i].line) {
				n = j + len(w) - i
			}
		}
	}
	if i+n >= len(toks) {
		return ""
	}
	start := toks[i+n]
	if start.line != toks[i].line {
		return ""
	}
	end := start.end
	for j := i + n; j < len(toks) && toks[j].line == toks[i].line; j++ {
		t := toks[j]
		if t.typ == tPunct && (t.text == "." || t.text == "!" || t.text == "?") && (j+1 >= len(toks) || toks[j+1].start > t.end) &&
			(t.text != "." || j <= i+n || (!shortForms[toks[j-1].fold] || toks[j-1].end != t.start) && (j+1 >= len(toks) || !a.placeAt(j+1))) {
			break
		}
		end = t.end
	}
	out := strings.Trim(strings.TrimSpace(a.Text[start.start:end]), " ,;:")
	if len([]rune(out)) > 200 {
		return ""
	}
	return out
}

// phraseIs reports whether the words w are said from token j, on line.
func (a *Analysis) phraseIs(j int, w []string, line int) bool {
	toks := a.doc.toks
	if j+len(w) > len(toks) {
		return false
	}
	for k, x := range w {
		t := toks[j+k]
		if t.typ == tPunct || t.line != line || t.canon != x && t.fold != x {
			return false
		}
	}
	return true
}

// shortForms are words written short with a dot after them in addresses
// ("No. 5", "Allen Ave.", "Opp. the bank").
var shortForms = set("no", "st", "str", "ave", "av", "rd", "cres", "cl", "blk", "opp", "adj", "est", "ln", "dr", "jnc", "hwy", "blvd",
	"ext", "qtrs", "sq", "ct", "mr", "mrs", "engr", "plt", "nr", "rm", "apt", "bldg", "junc", "mkt")

// placeAt reports whether token i starts a place's name written with a
// capital ("Ikeja").
func (a *Analysis) placeAt(i int) bool {
	t := a.doc.toks[i]
	if t.typ != tWord || !capitalised(t.text) {
		return false
	}
	for _, k := range places.byWord[t.canon] {
		if a.wordsAt(i, places.names[k].words) {
			return true
		}
	}
	return false
}

// Word is a word of the message near others, as written and folded (a
// sign such as "@" is a word here too).
type Word struct {
	Text, Fold string
	Span       Span
}

// Said is one time a phrase is said, or one entity, with the words just
// before it (nearest first) and just after it, in its clause: on its line
// and never past a comma, a full stop, "!", "?", ";" or ":".
type Said struct {
	Span          Span
	Before, After []Word
}

// clauseEnds are the signs that end a clause.
var clauseEnds = set(",", ".", "!", "?", ";", ":")

// Saying are the times one of the phrases is said, each with up to n
// words either side in its clause ("don't pay chidi": before pay, don't).
func (a *Analysis) Saying(n int, phrases ...string) []Said {
	var out []Said
	toks := a.doc.toks
	for from := 0; ; {
		i, k := a.phraseFrom(phrases, from)
		if i < 0 {
			return out
		}
		out = append(out, a.Beside(Span{toks[i].start, toks[i+k-1].end}, n))
		from = i + 1
	}
}

// Beside is a span of the message (an amount read) with up to n words
// either side of it in its clause ("45,000 each": after it, each).
func (a *Analysis) Beside(sp Span, n int) Said {
	out := Said{Span: sp}
	toks := a.doc.toks
	first, last := -1, -1
	for i, t := range toks {
		if t.start >= sp.Start && t.end <= sp.End {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	if first < 0 {
		return out
	}
	word := func(t token) Word { return Word{Text: t.text, Fold: t.canon, Span: Span{t.start, t.end}} }
	for j := first - 1; j >= 0 && len(out.Before) < n; j-- {
		t := toks[j]
		if t.line != toks[first].line || t.typ == tPunct && clauseEnds[t.text] {
			break
		}
		out.Before = append(out.Before, word(t))
	}
	for j := last + 1; j < len(toks) && len(out.After) < n; j++ {
		t := toks[j]
		if t.line != toks[last].line || t.typ == tPunct && clauseEnds[t.text] {
			break
		}
		out.After = append(out.After, word(t))
	}
	return out
}
