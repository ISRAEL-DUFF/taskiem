// Package tongues reads what an owner says in Yoruba, Hausa or Igbo, by
// rules and word lists, and writes it as one of Taskiem's own commands
// (docs/spec/voice.md §51): "Mo ta àpò ìrẹsì méjì, ẹgbẹ̀rún lọ́nà àádọ́rùn-ún"
// is "sold 2 bags of rice for 90,000".
//
// The word lists are drafts, written without a native speaker. So a
// sentence is read only when every word of it is accounted for: one word
// not known, which may be the "not" of it, and the sentence is Unsure,
// never a guess. Whoever uses it shows the command for a yes first.
package tongues

import (
	"embed"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/unicode/norm"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/understanding"
)

//go:embed words/*.json
var files embed.FS

// list is one language's words, as in its file.
type list struct {
	Language  string   `json:"language"`
	Reviewed  bool     `json:"reviewed"`
	Reviewers []string `json:"reviewers"`
	Status    string   `json:"status"`
	Numbers   struct {
		Words map[string]int64 `json:"words"`
		// Parts are the words numbers are built with: and, hundred,
		// thousand, million, half, teen, times, naira.
		Parts map[string][]string `json:"parts"`
		// TensBy: ten times what follows ("iri abụọ", two tens).
		TensBy bool `json:"tens_by"`
		// Tens and Units build Yoruba's numbers (yorubaNumbers).
		Units map[string]int64 `json:"units"`
		Tens  map[string]int64 `json:"tens"`
		// Also are other words when no money or count is by them ("igba",
		// 200, is time too).
		Also []string `json:"also"`
	} `json:"numbers"`
	Units  map[string][]string `json:"units"`
	Things map[string][]string `json:"things"`
	Words  map[string][]string `json:"words"`

	// English (common.json) are words of English and Pidgin, so that one
	// spelt like them ("in", "bin", "fun") does not say which language this
	// is.
	English []string `json:"english"`

	phrases map[string][]phrase // by first word
	english map[string]bool
}

// phrase is words of a list. One written with "=" before it is matched as
// spelt, marks and all: "=ò" is Yoruba's not, and "=ó" its he or she.
type phrase struct {
	words   []string
	exact   []string // "" for one matched folded
	tag, en string
	own     bool // of the language's own list, not the English one
}

func (p *phrase) marked() int {
	n := 0
	for _, x := range p.exact {
		if x != "" {
			n++
		}
	}
	return n
}

// Tags a file's words may have; a test holds the files to them.
var tags = []string{
	// What was done. The i_ ones say it was the speaker.
	"sold", "i_bought", "bought", "spent", "i_paid", "paid", "i_got", "got", "sent_me", "owes_me", "i_owe", "took",
	"spoilt", "left", "counted", "restocked",
	// What stops it being done.
	"not", "will", "if", "nearly", "not_paid",
	// A verb with nothing to say it was done, or by whom.
	"does",
	// Asked.
	"how_much", "how_many", "who", "asks", "price", "who_owes_me", "whom_i_owe", "money_in",
	// How, when, whom.
	"each", "in_all", "cash", "transfer", "pos", "credit", "naira", "money", "sales", "spending", "debt", "fees",
	"doubt", "to", "for", "from", "and", "someone", "parent", "he", "today", "yesterday", "this_week", "this_month",
	"undo", "hello", "filler",
	// What makes it another thing than the rest of it reads as: sent to
	// someone, half of one. Never let by.
	"other",
	// Given back: money is paid so, goods sold are no longer. Said by
	// someone: what stands after it is only what they say.
	"back", "said",
	// Half of what is counted, or of anything else.
	"half",
	// A day it was, not today or yesterday: Sunday may be a person.
	"day",
}

var lists = func() map[lang.Tag]*list {
	open := func(name string) *list {
		b, err := files.ReadFile("words/" + name + ".json")
		if err != nil {
			panic(err)
		}
		l := &list{}
		if err := json.Unmarshal(b, l); err != nil {
			panic(fmt.Errorf("words/%s.json: %w", name, err))
		}
		return l
	}
	common := open("common")
	out := map[lang.Tag]*list{}
	for _, t := range Languages {
		out[t] = open(string(t))
		out[t].load(common)
	}
	return out
}()

// load folds a file's words, and the English ones said in all three, as
// what is said is.
func (l *list) load(common *list) {
	nums := map[string]int64{}
	l.english = map[string]bool{}
	for _, w := range common.English {
		l.english[l.fold(w)] = true
	}
	for w, n := range common.Numbers.Words {
		l.english[l.fold(w)] = true
		nums[l.fold(w)] = n
	}
	for w, n := range l.Numbers.Words {
		nums[l.fold(w)] = n
	}
	if len(l.Numbers.Units) > 0 {
		units, tens := map[string]int64{}, map[string]int64{}
		for w, n := range l.Numbers.Units {
			units[l.fold(w)] = n
		}
		for w, n := range l.Numbers.Tens {
			tens[l.fold(w)] = n
		}
		for w, n := range yorubaNumbers(units, tens) {
			if _, ok := nums[l.fold(w)]; !ok {
				nums[l.fold(w)] = n
			}
		}
	}
	l.Numbers.Words = nums
	for k, ws := range l.Numbers.Parts {
		for i := range ws {
			ws[i] = l.fold(ws[i])
		}
		l.Numbers.Parts[k] = ws
	}
	for i, w := range l.Numbers.Also {
		l.Numbers.Also[i] = l.fold(w)
	}
	l.phrases = map[string][]phrase{}
	add := func(said, tag, en string, own bool) {
		p := phrase{tag: tag, en: en, own: own}
		for _, x := range strings.Fields(said) {
			spelt, is := strings.CutPrefix(x, "=")
			if !is {
				p.exact = append(p.exact, "")
			} else {
				p.exact = append(p.exact, norm.NFC.String(spelt))
			}
			p.words = append(p.words, l.fold(spelt))
		}
		if len(p.words) > 0 {
			l.phrases[p.words[0]] = append(l.phrases[p.words[0]], p)
		}
	}
	for _, from := range []*list{l, common} {
		for tag, ws := range from.Words {
			for _, w := range ws {
				add(w, tag, "", from == l)
			}
		}
		for en, ws := range from.Units {
			for _, w := range ws {
				add(w, "unit", en, from == l)
			}
		}
		for en, ws := range from.Things {
			for _, w := range ws {
				add(w, "thing", en, from == l)
			}
		}
	}
	for k := range l.phrases {
		// The longest first; of two as long, the one that means more.
		slices.SortFunc(l.phrases[k], func(a, b phrase) int {
			if d := len(b.words) - len(a.words); d != 0 {
				return d
			}
			if d := b.marked() - a.marked(); d != 0 {
				return d
			}
			if d := slices.Index(tags, a.tag) - slices.Index(tags, b.tag); d != 0 {
				return d
			}
			return strings.Compare(a.en, b.en)
		})
	}
}

var (
	foldMarks = strings.NewReplacer("'", "", "-", "", "ʼ", "", "’", "", "‘", "")
	vowelRuns = regexp.MustCompile(`a{2,}|e{2,}|i{2,}|o{2,}|u{2,}`)
)

// fold is a word as it is compared: no case, accents, dots, tone marks,
// hyphens or apostrophes, and in a long Yoruba word no vowel written twice,
// which spelling differs on. A short one keeps them: "tii" (yet) is not
// "ti" (has).
func (l *list) fold(s string) string {
	s = foldMarks.Replace(lang.Fold(s))
	if l.Language == "yo" && len(s) > 4 {
		s = vowelRuns.ReplaceAllStringFunc(s, func(v string) string { return v[:1] })
	}
	return s
}

// word is one word said: as written, as compared, where it is, and whether
// a stop or a comma follows.
type word struct {
	text, fold, spelt string
	from, to          int
	stop              bool
}

var wordRe = regexp.MustCompile(`₦?\s?\d[\d,]*(?:\.\d+)?\s?[kKmM]?\b|[\p{L}\p{M}]+(?:['’‘ʼ-][\p{L}\p{M}]+)*['’‘ʼ]?`)

func (l *list) split(text string) []word {
	var out []word
	// Numbers said in English are mixed in everywhere.
	english := understanding.SpokenSpans(text)
	at := wordRe.FindAllStringIndex(text, -1)
	for _, sp := range english {
		at = slices.DeleteFunc(at, func(m []int) bool { return m[0] < sp[1] && m[1] > sp[0] })
		at = append(at, []int{sp[0], sp[1]})
	}
	// "huɗu-huɗu": a word said twice is two.
	for _, m := range at {
		if a, b, ok := strings.Cut(text[m[0]:m[1]], "-"); ok && a != "" && l.fold(a) == l.fold(b) {
			at = append(at, []int{m[0] + len(a) + 1, m[1]})
			m[1] = m[0] + len(a)
		}
	}
	slices.SortFunc(at, func(a, b []int) int { return a[0] - b[0] })
	for i, m := range at {
		t := strings.ReplaceAll(understanding.SpokenNumbers(text[m[0]:m[1]]), " ", "")
		end := len(text)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		trimmed := strings.TrimRight(t, ",")
		w := word{text: trimmed, fold: l.fold(trimmed), spelt: norm.NFC.String(strings.ToLower(trimmed)), from: m[0], to: m[1], stop: strings.ContainsAny(text[m[1]:end], ",.;:!?\n") || trimmed != t}
		if n, ok := figure(trimmed); ok {
			w.fold = strconv.FormatInt(n, 10)
			if strings.HasPrefix(t, "₦") {
				w.fold = "₦" + w.fold
			}
		}
		out = append(out, w)
	}
	return out
}

// part is a piece of what was said, as it is understood; tag "x" for one
// that is not.
type part struct {
	tag, en, text string
	n             int64
	money         bool // a number said to be naira
	from, to      int
	stop, used    bool
	own           bool // in the language's own words, not English ones
}

// parts reads words: the longest phrase first, then numbers.
func (l *list) parts(w []word) []*part {
	var out []*part
	for i := 0; i < len(w); {
		p := l.phraseAt(w, i)
		if p == nil || len(p.words) == 1 {
			if l.unclear(w, i) {
				out = append(out, &part{tag: "doubt", text: w[i].text, from: w[i].from, to: w[i].to, stop: w[i].stop})
				i++
				continue
			}
			if n, next, money, ok := l.number(w, i); ok && (next != i+1 || !slices.Contains(l.Numbers.Also, w[i].fold) || l.byMoney(w, i)) {
				out = append(out, &part{tag: "n", n: n, money: money || strings.HasPrefix(w[i].fold, "₦"), from: w[i].from, to: w[next-1].to, stop: w[next-1].stop, text: strconv.FormatInt(n, 10), own: l.said(w[i].fold)})
				i = next
				continue
			}
		}
		if tag := l.built(w[i]); tag != "" && p == nil {
			out = append(out, &part{tag: tag, text: w[i].text, from: w[i].from, to: w[i].to, stop: w[i].stop, own: true})
			i++
			continue
		}
		if p != nil {
			end := i + len(p.words)
			var said []string
			for _, x := range w[i:end] {
				said = append(said, x.text)
			}
			out = append(out, &part{tag: p.tag, en: p.en, text: strings.Join(said, " "), from: w[i].from, to: w[end-1].to, stop: w[end-1].stop, own: p.own})
			i = end
			continue
		}
		// "One and a half bags": a half that is in no number.
		if slices.Contains(l.Numbers.Parts["half"], w[i].fold) && len(out) > 0 && slices.Contains([]string{"and", "n", "unit"}, out[len(out)-1].tag) {
			out = append(out, &part{tag: "other", text: w[i].text, from: w[i].from, to: w[i].to, stop: w[i].stop, own: true})
			i++
			continue
		}
		out = append(out, &part{tag: "x", text: w[i].text, from: w[i].from, to: w[i].to, stop: w[i].stop})
		i++
	}
	return out
}

// said reports whether a number was said in the language: not in figures,
// and not in English.
func (l *list) said(w string) bool {
	_, figures := figure(w)
	return !figures && !l.english[w]
}

func (l *list) allEnglish(s string) bool {
	return !slices.ContainsFunc(strings.Fields(s), func(w string) bool { return !l.english[l.fold(w)] })
}

// sure is how many words of a sentence can only be the language's own, less
// those that can only be English; 0 for a sentence that is not in it.
func (l *list) sure(ps []*part) int {
	own, english, all := 0, 0, 0
	for _, p := range ps {
		for _, w := range strings.Fields(p.text) {
			f := l.fold(w)
			all++
			switch {
			case p.own && (!l.english[f] || strings.Contains(p.text, " ") && !l.allEnglish(p.text)):
				own++
			case !p.own && l.english[f]:
				english++
			}
		}
	}
	if own < 2 && all > 2 || own <= english {
		return 0
	}
	return own - english
}

// built is what Igbo says with a verb's own ending or start: "-ghị" is not
// done, "ga-" is yet to be.
func (l *list) built(w word) string {
	if l.Language != "ig" {
		return ""
	}
	switch {
	case strings.HasSuffix(w.fold, "ghi") && len(w.fold) > 5:
		return "not"
	case strings.HasPrefix(w.spelt, "ga-"), strings.HasPrefix(w.spelt, "ga’"), strings.HasPrefix(w.spelt, "ga'"):
		return "will"
	}
	return ""
}

// byMoney reports whether naira is said right by word i.
func (l *list) byMoney(w []word, i int) bool {
	naira := func(j int) bool { return j >= 0 && j < len(w) && slices.Contains(l.Numbers.Parts["naira"], w[j].fold) }
	return naira(i-1) || naira(i+1)
}

func (l *list) phraseAt(w []word, i int) *phrase {
next:
	for k, p := range l.phrases[w[i].fold] {
		if i+len(p.words) > len(w) {
			continue
		}
		for j, x := range p.words {
			if w[i+j].fold != x || j > 0 && w[i+j-1].stop || p.exact[j] != "" && p.exact[j] != w[i+j].spelt {
				continue next
			}
		}
		return &l.phrases[w[i].fold][k]
	}
	return nil
}

// Kind is what a sentence came to.
type Kind int

const (
	// Unsure: in the language, and of a record or a question, but not every
	// word of it is known.
	Unsure Kind = iota
	// Record is something that happened, to be kept.
	Record
	// Ask is a question, or a word that records nothing.
	Ask
	// NotDone is something that has not happened: a plan, a no, an if.
	NotDone
	// Mine is a debt of the business's own, which its books of who owes it
	// do not keep.
	Mine
	// Undo takes back the last thing said.
	Undo
	// Talk is a greeting or thanks, and nothing else.
	Talk
)

// Said is one thing said in a language: the words, and Taskiem's own
// command for them.
type Said struct {
	Language lang.Tag
	Text     string
	Say      string
	Kind     Kind
	// Unknown is the one word of it no list has, "" for none: to be said
	// with what it was read as.
	Unknown string
}

// Read reads what was said, in the one of the languages that knows most of
// its words: one thing, or several said together. Nil when it is in none of
// them.
func Read(text string, langs []lang.Tag) []Said {
	var best *list
	var ps []*part
	most := 0
	for _, t := range langs {
		l := lists[t]
		if l == nil {
			continue
		}
		got := l.parts(l.split(text))
		if n := l.sure(got); n > most {
			best, ps, most = l, got, n
		}
	}
	if best == nil {
		return nil
	}
	return best.read(text, ps)
}

// verbs are the tags that say something was done, or how things stand.
var verbs = []string{"sold", "i_bought", "bought", "spent", "i_paid", "paid", "i_got", "got", "sent_me", "owes_me", "i_owe", "took",
	"spoilt", "left", "counted", "restocked", "who_owes_me", "whom_i_owe", "money_in", "undo"}

func (l *list) read(text string, ps []*part) []Said {
	if !slices.ContainsFunc(ps, func(p *part) bool { return p.tag != "x" && p.tag != "n" && p.tag != "filler" }) {
		return nil
	}
	c := clause{l: l, ps: ps, ends: strings.TrimSpace(text)}
	say, kind, ok := c.read()
	if ok {
		if say == "" && kind == Ask {
			return nil
		}
		return []Said{{lang.Tag(l.Language), text, say, kind, c.unknown}}
	}
	if !c.own() {
		return nil
	}
	// Several things said together: cut where one ends and the next has a
	// verb of its own. Each must be read, or none is.
	var out []Said
	from := 0
	isVerb := func(p *part) bool { return slices.Contains(verbs, p.tag) }
	for i := 0; i+1 < len(ps); i++ {
		if !ps[i].stop && ps[i].tag != "and" || !slices.ContainsFunc(ps[from:i+1], isVerb) || !slices.ContainsFunc(ps[i+1:], isVerb) {
			continue
		}
		for _, p := range ps {
			p.used = false
		}
		seg := clause{l: l, ps: ps[from : i+1], ends: text[ps[from].from:ps[i].to]}
		if ps[i].tag == "and" {
			seg.ps = ps[from:i]
		}
		say, kind, ok := seg.read()
		if !ok || say == "" && kind == Ask {
			continue
		}
		out = append(out, Said{lang.Tag(l.Language), strings.TrimSpace(text[ps[from].from:seg.ps[len(seg.ps)-1].to]), say, kind, seg.unknown})
		from = i + 1
	}
	if len(out) > 0 {
		for _, p := range ps {
			p.used = false
		}
		last := clause{l: l, ps: ps[from:], ends: text[ps[from].from:]}
		if say, kind, ok := last.read(); ok && (say != "" || kind != Ask) {
			return append(out, Said{lang.Tag(l.Language), strings.TrimSpace(last.ends), say, kind, last.unknown})
		}
	}
	return []Said{{Language: lang.Tag(l.Language), Text: text, Kind: Unsure}}
}

// Languages are those with a word list.
var Languages = []lang.Tag{lang.YO, lang.HA, lang.IG}

// Apart reports whether each of several things said is read the same by
// itself, so that each may be taken as said alone.
func Apart(said []Said, langs []lang.Tag) bool {
	return !slices.ContainsFunc(said, func(s Said) bool {
		got := Read(s.Text, langs)
		return len(got) != 1 || got[0].Kind != s.Kind || got[0].Say != s.Say || s.Kind == Unsure
	})
}
