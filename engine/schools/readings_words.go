package schools

import (
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// Reading scores aloud (docs/spec/voice.md §29): the words a speech
// service heard ("Amina Yusuf eight, Bola Ade nine, Kelechi absent") read
// as pairs of a name and a score, in the order said. Names are matched
// here, to the class's own register, never sent to the speech service:
// the full name, first and last in either order, a first name or surname
// alone when it is the only one in the class, one letter off as typed
// search allows. Scores are read as said: "eight", "seven and a half",
// "7.5", "ten over ten", "nine out of ten"; "absent", "not there", "no
// show", "didn't write" and "ABS" are absent.

// heardScore is one name and the score said after it.
type heardScore struct {
	Name   string   // the name as heard
	Words  string   // the score as heard ("seven and a half")
	Value  *float64 // nil when absent
	Absent bool
	// Clear: "clear Tunde" takes Tunde's score out; Scored says a score
	// was said after the name words all the same ("clear Tunde Bola
	// eight"), the names parted against the class (hear).
	Clear, Scored bool
	// Open: a clear said last in a part, its words to part against the
	// class in hear, what is left the tail ("clear Tunde, Bola" then
	// "eight" in the next part).
	Open bool
	// Again: a score said after a correction alone ("Bola seven, no,
	// eight"): the name heard last, scored again.
	Again bool
}

// readingTok is one word or figure of what was heard.
type readingTok struct {
	raw, fold string
}

var readingTokRe = regexp.MustCompile(`\p{L}+\d+\b|\d+(?:[.,]\d+)?(?:/\d+(?:[.,]\d+)?)?|½|[\p{L}\p{M}]+(?:['’][\p{L}\p{M}]+)*`)

func readingToks(text string) []readingTok {
	var out []readingTok
	for _, raw := range readingTokRe.FindAllString(text, -1) {
		f := strings.ReplaceAll(lang.Fold(raw), "’", "'")
		out = append(out, readingTok{raw: raw, fold: f})
	}
	return out
}

var (
	readingUnits = map[string]float64{"zero": 0, "nought": 0, "nil": 0, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7,
		"eight": 8, "nine": 9, "ten": 10, "eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15, "sixteen": 16,
		"seventeen": 17, "eighteen": 18, "nineteen": 19}
	//nolint:misspell // "fourty" is how speech is often written down
	readingTens = map[string]float64{"twenty": 20, "thirty": 30, "forty": 40, "fourty": 40, "fifty": 50, "sixty": 60, "seventy": 70,
		"eighty": 80, "ninety": 90}
	// readingAbsent are the ways of saying a student missed it.
	readingAbsent = [][]string{{"absent"}, {"abs"}, {"a", "b", "s"}, {"not", "there"}, {"no", "show"}, {"noshow"}, {"didn't", "write"},
		{"didnt", "write"}, {"did", "not", "write"}, {"not", "present"}, {"wasn't", "there"}, {"was", "not", "there"}}
	// readingFillers are words said around a name that are not part of it.
	readingFillers = map[string]bool{"and": true, "next": true, "then": true, "um": true, "umm": true, "uh": true, "er": true, "erm": true,
		"ehm": true, "okay": true, "ok": true, "so": true, "now": true, "has": true, "had": true, "got": true, "gets": true, "get": true,
		"scored": true, "scores": true, "score": true, "is": true, "was": true, "the": true, "mark": true, "marks": true, "for": true,
		"with": true, "also": true, "alright": true, "right": true, "yes": true, "sorry": true, "comma": true, "period": true, "full": true,
		"stop": true, "a": true, "an": true, "student": true,
		// A correction said before the name ("no, Bola eight", "I mean
		// Bola eight"): the later score is kept, as for a name said twice.
		"no": true, "i": true, "mean": true, "meant": true, "actually": true, "rather": true, "change": true, "make": true, "it": true,
		"correction": true,
		// The column read, said before the names ("CA 2", "the exam").
		"ca": true, "test": true, "exam": true, "assessment": true}
)

// readingCorrection are the words that say a score said just now was
// wrong ("no", "I mean", "sorry").
var readingCorrection = map[string]bool{"no": true, "mean": true, "meant": true, "actually": true, "rather": true, "correction": true,
	"sorry": true, "make": true}

// readingClear are the words that take a student's score out ("clear
// Tunde", "remove Bola").
var readingClear = map[string]bool{"clear": true, "remove": true, "delete": true, "erase": true, "cancel": true, "scratch": true}

// readingWords reads what was heard as pairs, and the name words said at
// the end with no score after them yet (the next part may carry it). A
// clear word starts a name to take out: up to the next clear word or the
// end, or with a score after it, marked Scored for hear to part.
func readingWords(text string) ([]heardScore, string) {
	toks := readingToks(text)
	var out []heardScore
	var name []readingTok
	clear := false
	flush := func() {
		if nm := readingName(name); clear && nm != "" {
			out = append(out, heardScore{Name: nm, Clear: true})
		}
		name, clear = nil, false
	}
	for i := 0; i < len(toks); {
		if v, absent, n, ok := readingScoreAt(toks, i); ok {
			words := make([]string, 0, n)
			for _, t := range toks[i : i+n] {
				words = append(words, t.raw)
			}
			if nm := readingName(name); nm != "" {
				out = append(out, heardScore{Name: nm, Words: strings.Join(words, " "), Value: v, Absent: absent, Clear: clear, Scored: clear})
			} else if !clear && slices.ContainsFunc(name, func(t readingTok) bool { return readingCorrection[t.fold] }) {
				out = append(out, heardScore{Words: strings.Join(words, " "), Value: v, Absent: absent, Again: true})
			}
			name, clear = nil, false
			i += n
			continue
		}
		if readingClear[toks[i].fold] {
			flush()
			clear = true
			i++
			continue
		}
		name = append(name, toks[i])
		i++
	}
	if clear {
		if nm := readingName(name); nm != "" {
			out = append(out, heardScore{Name: nm, Clear: true, Open: true})
		}
		return out, ""
	}
	return out, readingName(name)
}

// readingName is a name as heard, without the words said around it.
func readingName(toks []readingTok) string {
	// A word with a figure in it ("CA2") is a column, never a name.
	toks = slices.DeleteFunc(slices.Clone(toks), func(t readingTok) bool { return strings.ContainsAny(t.fold, "0123456789") })
	for len(toks) > 0 && readingFillers[toks[0].fold] {
		toks = toks[1:]
	}
	for len(toks) > 0 && readingFillers[toks[len(toks)-1].fold] {
		toks = toks[:len(toks)-1]
	}
	words := make([]string, len(toks))
	for i, t := range toks {
		words[i] = t.raw
	}
	return strings.Join(words, " ")
}

// readingScoreAt reads a score at word i: its value (nil when absent),
// and how many words it took.
func readingScoreAt(toks []readingTok, i int) (*float64, bool, int, bool) {
	for _, p := range readingAbsent {
		if i+len(p) <= len(toks) {
			hit := true
			for k, w := range p {
				hit = hit && toks[i+k].fold == w
			}
			if hit {
				return nil, true, len(p), true
			}
		}
	}
	v, n, ok := readingNumberAt(toks, i)
	if !ok {
		return nil, false, 0, false
	}
	j := i + n
	at := func(k int, w ...string) bool {
		if j+k+len(w) > len(toks) {
			return false
		}
		for x, s := range w {
			if toks[j+k+x].fold != s {
				return false
			}
		}
		return true
	}
	// A part of one: "and a half", "point five", "½".
	switch {
	case at(0, "and", "a", "half"):
		v, j = v+0.5, j+3
	case at(0, "and", "half"):
		v, j = v+0.5, j+2
	case at(0, "and", "a", "quarter"):
		v, j = v+0.25, j+3
	case at(0, "½"):
		v, j = v+0.5, j+1
	case at(0, "point") && j+1 < len(toks) && v == math.Trunc(v):
		digits := ""
		k := j + 1
		for k < len(toks) && len(digits) < 2 {
			t := toks[k].fold
			if d, ok := readingUnits[t]; ok && d < 10 && t != "nil" && t != "nought" {
				digits += strconv.Itoa(int(d))
			} else if isDigits(t) && len(digits) == 0 && len(t) <= 2 {
				digits = t
			} else {
				break
			}
			k++
		}
		if digits != "" {
			f, _ := strconv.ParseFloat("0."+digits, 64)
			v, j = v+f, k
		}
	}
	// Out of what: "ten over ten", "nine out of ten" (the top is the
	// column's, so it is only taken in).
	switch {
	case at(0, "over"), at(0, "upon"):
		if _, n, ok := readingNumberAt(toks, j+1); ok {
			j += 1 + n
		}
	case at(0, "out", "of"):
		if _, n, ok := readingNumberAt(toks, j+2); ok {
			j += 2 + n
		}
	}
	return &v, false, j - i, true
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// readingNumberAt reads a whole number or figure at word i: "7.5", "10/10"
// (the figure before the stroke), "eight", "twenty five", "twenty-five",
// "a hundred", "half".
func readingNumberAt(toks []readingTok, i int) (float64, int, bool) {
	if i >= len(toks) {
		return 0, 0, false
	}
	t := toks[i].fold
	if t != "" && t[0] >= '0' && t[0] <= '9' {
		t, _, _ = strings.Cut(t, "/")
		f, err := strconv.ParseFloat(strings.ReplaceAll(t, ",", "."), 64)
		return f, 1, err == nil && !math.IsInf(f, 0) && !math.IsNaN(f)
	}
	if t == "half" {
		return 0.5, 1, true
	}
	if t == "hundred" || (t == "a" || t == "one") && i+1 < len(toks) && toks[i+1].fold == "hundred" {
		if t == "hundred" {
			return 100, 1, true
		}
		return 100, 2, true
	}
	// "twenty-five", "twenty five": the speech service's own figures for
	// numbers said in words are read as the rest of Taskiem reads them.
	if tens, unit, ok := strings.Cut(t, "-"); ok {
		if tv, ok := readingTens[tens]; ok {
			if u, ok := readingUnits[unit]; ok && u > 0 && u < 10 {
				return tv + u, 1, true
			}
		}
	}
	if tv, ok := readingTens[t]; ok {
		if i+1 < len(toks) {
			if u, ok := readingUnits[toks[i+1].fold]; ok && u > 0 && u < 10 {
				if n, err := strconv.ParseFloat(understanding.SpokenNumbers(t+" "+toks[i+1].fold), 64); err == nil {
					return n, 2, true
				}
				return tv + u, 2, true
			}
		}
		return tv, 1, true
	}
	if u, ok := readingUnits[t]; ok {
		return u, 1, true
	}
	return 0, 0, false
}

// --- names ---

// nameToks are a name's words as compared: folded, hyphens apart.
func nameToks(s string) []string {
	return strings.FieldsFunc(lang.Fold(s), func(r rune) bool {
		return r == ' ' || r == '-' || r == '.' || r == ',' || r == '\''
	})
}

// tokensIn reports whether each of heard's words is one of name's, each
// a different one, by eq.
func tokensIn(heard, name []string, eq func(a, b string) bool) bool {
	if len(heard) == 0 || len(heard) > len(name) {
		return false
	}
	used := make([]bool, len(name))
	for _, h := range heard {
		found := false
		for k, n := range name {
			if !used[k] && eq(h, n) {
				used[k], found = true, true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func sameWord(a, b string) bool { return a == b }

// nearWord is the same word, or one letter off in a word of four letters
// or more (as typed search allows).
func nearWord(a, b string) bool {
	return a == b || editDistance(a, b) == 1 && len([]rune(a)) >= 4 && len([]rune(b)) >= 4
}

// matchStudent finds the student a heard name is: the one student it fits
// (ok), or, when several fit, those. Only filler words said before the
// name ("okay next") are let go; a name that fits a student only once a
// word of it is let go ("Halima Yusuf" for Amina Yusuf) is someone not in
// the class: never that student, who is offered as a choice instead.
func matchStudent(heard string, students []enrolledStudent) (uuid.UUID, bool, []uuid.UUID) {
	h := nameToks(heard)
	names := make([][]string, len(students))
	for i, st := range students {
		names[i] = nameToks(st.Name)
	}
	// The whole of it first, then without words said before the name.
	for k := 0; k < len(h); k++ {
		sub := h[k:]
		// Every word let go so far a filler: a fit is the student.
		sure := !slices.ContainsFunc(h[:k], func(w string) bool { return !readingFillers[w] })
		for _, eq := range []func(a, b string) bool{sameWord, nearWord} {
			var fits []uuid.UUID
			for i, n := range names {
				if tokensIn(sub, n, eq) {
					fits = append(fits, students[i].ID)
				}
			}
			switch {
			case len(fits) == 1 && sure:
				return fits[0], true, nil
			case len(fits) > 0:
				return uuid.Nil, false, fits
			}
		}
	}
	return uuid.Nil, false, nil
}

// closest orders students by how near their names are to what was heard.
func closest(heard string, students []enrolledStudent) []enrolledStudent {
	h := nameToks(heard)
	type scored struct {
		st enrolledStudent
		d  int
		i  int
	}
	list := make([]scored, len(students))
	for i, st := range students {
		n := nameToks(st.Name)
		d := 0
		for _, w := range h {
			best := len(w)
			for _, x := range n {
				best = min(best, editDistance(w, x))
			}
			d += best
		}
		list[i] = scored{st, d, i}
	}
	sort.SliceStable(list, func(a, b int) bool { return list[a].d < list[b].d })
	out := make([]enrolledStudent, len(list))
	for i, x := range list {
		out[i] = x.st
	}
	return out
}

// editDistance is the letters added, missing or changed between two
// words.
func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(rb)]
}

// --- a reading's draft, as heard ---

// readingBody is a reading's draft: what each student has, the names not
// placed, each part's words; sealed in the row (it says children's
// names).
type readingBody struct {
	Rows   map[string]readingRowIn `json:"rows"`
	Doubts []nameDoubt             `json:"doubts"`
	Parts  map[string]string       `json:"parts"`
	// Tail: name words said at the end of the last part with no score yet.
	Tail string `json:"tail,omitempty"`
	// Count orders what was heard; Next numbers the name doubts.
	Count int `json:"count"`
	Next  int `json:"next"`
	// Before: each student's score in that assessment before submitting,
	// to undo it (nil value with Had: absent).
	Before map[string]scoreBefore `json:"before,omitempty"`
}

type readingRowIn struct {
	Value  *float64 `json:"value"`
	Absent bool     `json:"absent"`
	Heard  string   `json:"heard"`
	// Order is when it was heard (0: typed).
	Order int `json:"order"`
}

// nameDoubt is a name heard that is not one student of the class.
type nameDoubt struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Value  *float64 `json:"value"`
	Absent bool     `json:"absent"`
	Heard  string   `json:"heard"`
	Order  int      `json:"order"`
	// After: who was heard just before it ("" first); Fits: the students
	// it could be, when several are.
	After string   `json:"after"`
	Fits  []string `json:"fits,omitempty"`
}

type scoreBefore struct {
	Had   bool     `json:"had"`
	Value *float64 `json:"value"`
}

func newReadingBody() readingBody {
	return readingBody{Rows: map[string]readingRowIn{}, Doubts: []nameDoubt{}, Parts: map[string]string{}}
}

// hear merges one part's words into the draft: each name matched to the
// class, a student said twice keeps the later score, a name not placed is
// a doubt.
func (b *readingBody) hear(seq int, words string, students []enrolledStudent) {
	b.Parts[strconv.Itoa(seq)] = words
	text := words
	if b.Tail != "" {
		text = b.Tail + " " + words
	}
	pairs, tail := readingWords(text)
	b.Tail = tail
	if len([]rune(b.Tail)) > 80 {
		b.Tail = ""
	}
	names := namesOf(students)
	for _, p := range readingParted(pairs, students) {
		if p.Again {
			b.again(p)
			continue
		}
		if p.Open {
			// Said last in the part: the student it names first is taken
			// out, the words after them carried to the next part.
			p.Name = b.clearOpen(p.Name, students)
			if p.Name == "" {
				continue
			}
		}
		if p.Clear {
			// Taken out: the student's score, or a name not placed.
			if id, ok, _ := matchStudent(p.Name, students); ok {
				delete(b.Rows, id.String())
			} else {
				b.Doubts = slices.DeleteFunc(b.Doubts, func(d nameDoubt) bool { return strings.EqualFold(d.Name, p.Name) })
			}
			continue
		}
		b.Count++
		after := b.lastHeard(names)
		id, ok, fits := matchStudent(p.Name, students)
		if ok {
			b.Rows[id.String()] = readingRowIn{Value: round2(p.Value), Absent: p.Absent, Heard: p.Words, Order: b.Count}
			continue
		}
		b.Next++
		d := nameDoubt{ID: "n" + strconv.Itoa(b.Next), Name: p.Name, Value: round2(p.Value), Absent: p.Absent, Heard: p.Words, Order: b.Count, After: after}
		for _, f := range fits {
			d.Fits = append(d.Fits, f.String())
		}
		b.Doubts = append(b.Doubts, d)
	}
}

// readingParted parts a clear said with a score after it ("clear Tunde
// Bola eight"): the first words that are one student of the class are
// taken out, the rest scored. When no parting fits, the score is the
// whole name's, as if the clear word was not said.
func readingParted(pairs []heardScore, students []enrolledStudent) []heardScore {
	var out []heardScore
	for _, p := range pairs {
		if !p.Scored {
			out = append(out, p)
			continue
		}
		scored := p
		scored.Clear, scored.Scored = false, false
		words := strings.Fields(p.Name)
		// The longest name first ("clear Tunde Bakare Bola eight": Tunde
		// Bakare out, Bola eight), never a surname left on the next name.
		for k := len(words) - 1; k >= 1; k-- {
			first, rest := strings.Join(words[:k], " "), strings.Join(words[k:], " ")
			if _, ok, _ := matchStudent(first, students); !ok {
				continue
			}
			if nm := readingName(readingToks(rest)); nm != "" {
				scored.Name = nm
				out = append(out, heardScore{Name: first, Clear: true})
				break
			}
		}
		out = append(out, scored)
	}
	return out
}

// again scores the name heard last once more: a correction with no name
// ("Bola seven, no, eight").
func (b *readingBody) again(p heardScore) {
	best, row, doubt := 0, "", -1
	for id, r := range b.Rows {
		if r.Order > best {
			best, row = r.Order, id
		}
	}
	for i, d := range b.Doubts {
		if d.Order > best {
			best, row, doubt = d.Order, "", i
		}
	}
	if best == 0 {
		return
	}
	b.Count++
	if doubt >= 0 {
		d := &b.Doubts[doubt]
		d.Value, d.Absent, d.Heard, d.Order = round2(p.Value), p.Absent, p.Words, b.Count
		return
	}
	b.Rows[row] = readingRowIn{Value: round2(p.Value), Absent: p.Absent, Heard: p.Words, Order: b.Count}
}

// clearOpen parts the words of a clear said last in a part: the whole a
// student, or the first words one and the rest kept as the tail. The
// name to clear, "" when the student was taken out here.
func (b *readingBody) clearOpen(words string, students []enrolledStudent) string {
	if id, ok, _ := matchStudent(words, students); ok {
		delete(b.Rows, id.String())
		return ""
	}
	f := strings.Fields(words)
	// The longest name first, as readingParted.
	for k := len(f) - 1; k >= 1; k-- {
		if id, ok, _ := matchStudent(strings.Join(f[:k], " "), students); ok {
			delete(b.Rows, id.String())
			if b.Tail == "" {
				b.Tail = strings.Join(f[k:], " ")
			}
			return ""
		}
	}
	return words
}

// lastHeard is the name heard last: a student's, or a name not placed.
func (b *readingBody) lastHeard(names map[uuid.UUID]string) string {
	best, name := 0, ""
	for id, r := range b.Rows {
		if r.Order > best {
			u, _ := uuid.Parse(id)
			best, name = r.Order, names[u]
		}
	}
	for _, d := range b.Doubts {
		if d.Order > best {
			best, name = d.Order, d.Name
		}
	}
	return name
}

func round2(v *float64) *float64 {
	if v == nil {
		return nil
	}
	r := math.Round(*v*100) / 100
	return &r
}

// fmtScore writes a score as it is said back: 8, 7.5, 1.25.
func fmtScore(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
}

// overChoices are the likely scores for one over the top mark: the
// figure tenfold too big when that fits, then the top mark.
func overChoices(v float64, max int) []ReadingChoice {
	var out []ReadingChoice
	if t := math.Round(v*10) / 100; t <= float64(max) && t != float64(max) {
		out = append(out, ReadingChoice{Label: fmtScore(t), Value: fmtScore(t)})
	}
	return append(out, ReadingChoice{Label: strconv.Itoa(max), Value: strconv.Itoa(max)})
}

// nameChoices are who a name not placed could be: those it fits, else the
// students with no score yet, nearest first, at most three.
func nameChoices(d nameDoubt, students []enrolledStudent, scored map[uuid.UUID]bool) []ReadingChoice {
	var pool []enrolledStudent
	for _, st := range students {
		if len(d.Fits) > 0 {
			if slices.Contains(d.Fits, st.ID.String()) {
				pool = append(pool, st)
			}
		} else if !scored[st.ID] {
			pool = append(pool, st)
		}
	}
	out := []ReadingChoice{}
	for _, st := range closest(d.Name, pool) {
		if len(out) == 3 {
			break
		}
		out = append(out, ReadingChoice{Label: st.Name, Value: st.ID.String()})
	}
	return append(out, ReadingChoice{Label: "Not in this class", Value: "none"})
}
