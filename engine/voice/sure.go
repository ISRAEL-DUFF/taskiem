package voice

import (
	"math"
	"strings"
	"unicode"
)

// Word is a word heard and how sure the speech service was of it, from 0
// to 1.
type Word struct {
	Text string
	Sure float64
}

// UnsureUnder is how sure a word must be for a record to be made of it at
// once (VT10). A first guess, to be set from recordings of real people:
// tools/voicecompare says, for each service, how many amounts heard wrong
// a figure would have caught and how many heard right it would have
// stopped.
const UnsureUnder = 0.5

// Unsure are the words the service was not sure of, as heard; none when it
// does not say.
func (t Transcript) Unsure() []string {
	var out []string
	for _, w := range t.Words {
		if w.Sure < UnsureUnder {
			out = append(out, w.Text)
		}
	}
	return out
}

// piece is a piece of text as a service gives it, with the log of how
// likely it was.
type piece struct {
	text string
	log  float64
}

// wordsOf joins pieces of words into words: a new one starts at a space.
// A word is as sure as its least sure piece; one that is only a mark says
// nothing.
func wordsOf(pieces []piece) []Word {
	var out []Word
	var text strings.Builder
	low := 0.0
	end := func() {
		if w := strings.TrimSpace(text.String()); strings.ContainsFunc(w, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
			out = append(out, Word{Text: w, Sure: math.Exp(low)})
		}
		text.Reset()
		low = 0
	}
	for _, p := range pieces {
		if strings.TrimLeftFunc(p.text, unicode.IsSpace) != p.text {
			end()
		}
		text.WriteString(p.text)
		if strings.ContainsFunc(p.text, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
			low = min(low, p.log)
		}
		if strings.TrimRightFunc(p.text, unicode.IsSpace) != p.text {
			end()
		}
	}
	end()
	return out
}

// Terms are the names in the prompt one by one, for a service that takes
// them so: each once, on one line, with no mark the services refuse, and
// none longer than most runes or five words.
func (a Audio) Terms(most int) []string {
	var out []string
	seen := map[string]bool{}
	for _, t := range strings.Split(strings.TrimSuffix(strings.TrimSpace(a.Prompt), "."), ", ") {
		t = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
			if strings.ContainsRune("<>{}[]\\", r) || unicode.IsControl(r) {
				return ' '
			}
			return r
		}, t)), " ")
		if k := strings.ToLower(t); t == "" || seen[k] || len([]rune(t)) > most || len(strings.Fields(t)) > 5 {
			continue
		} else {
			seen[k] = true
		}
		out = append(out, t)
	}
	return out
}
