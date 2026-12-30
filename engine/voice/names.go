package voice

import (
	"regexp"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// Names as they sound (VT10, docs/spec/voice.md §49). A speech service
// writes a name it does not know the way it would spell what it heard:
// Bisi comes back "BC", "Bissi" or "Busy", Chinedu "Shinedu", Bola
// "Bowler". Compared letter by letter those are other names; compared by
// sound they are the business's own. Nothing here leaves Taskiem: the
// names are compared after the words come back.

// SoundApart is how different two names sound: 0 the same, 1 or more
// nothing alike; alike, that the one may be the other mis-heard. It is
// always shown or asked before anything is recorded, so it leans to
// finding the name; names people do have, a sound or two apart (Ada and
// Ade, Emeka and Amaka), are kept apart.
func SoundApart(heard, name string) (apart float64, alike bool) {
	apart = 9
	if otherPerson(heard, name) {
		return apart, false
	}
	for _, a := range soundsOf(heard, true) {
		for _, b := range soundsOf(name, false) {
			n := max(len(a), len(b))
			if min(len(a), len(b)) < 3 {
				continue // too short to tell by sound
			}
			d := soundCost(a, b) / float64(n)
			apart = min(apart, d)
			alike = alike || d < 0.2 || n >= 7 && d < 0.22
		}
	}
	return apart, alike
}

// spelledRe is a name written as letters said one by one: "BC", "B.C.",
// "GD".
var spelledRe = regexp.MustCompile(`^(?:[A-Z]\.?){2,4}$`)

var letterNames = map[rune]string{'A': "e", 'B': "bi", 'C': "si", 'D': "di", 'E': "i", 'F': "ef", 'G': "ji", 'H': "ech", 'I': "ai", 'J': "je",
	'K': "ke", 'L': "el", 'M': "em", 'N': "en", 'O': "o", 'P': "pi", 'Q': "kiu", 'R': "a", 'S': "es", 'T': "ti", 'U': "yu", 'V': "vi",
	'W': "dobliu", 'X': "eks", 'Y': "wai", 'Z': "zi"}

// plainLetters is a name in the letters a to z alone. Tone marks and dots
// under letters are written by few and by no speech service: ṣ is sh.
func plainLetters(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(s)) {
		switch {
		case r == '\u0323' && strings.HasSuffix(b.String(), "s"):
			b.WriteByte('h')
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		}
	}
	return b.String()
}

// soundsOf is a name as its sounds: every letter said as Nigerian names
// are, and, where English spelling says otherwise ("rice", "Bowler"), that
// way too. heard: letters said one by one are read as their names.
func soundsOf(s string, heard bool) []string {
	s = strings.TrimSpace(s)
	if heard && spelledRe.MatchString(s) {
		var b strings.Builder
		for _, r := range s {
			b.WriteString(letterNames[r])
		}
		return []string{soundTidy(b.String())}
	}
	w := plainLetters(s)
	plain := soundTidy(w)
	out := []string{plain}
	if e := soundTidy(soundEnglish(w)); e != plain {
		out = append(out, e)
	}
	return out
}

var (
	silentERe = regexp.MustCompile(`([aiou])([bcdfgklmnprstvz])e(s?)$`)
	endErRe   = regexp.MustCompile(`(?:er|or|ar|ah)$`)
	silentE   = map[string]string{"a": "e", "i": "A", "o": "o", "u": "u"}
)

// soundEnglish is letters as English spelling says them: a silent e at
// the end ("rice"), and an end that is only "a" ("Bowler").
func soundEnglish(w string) string {
	w = silentERe.ReplaceAllStringFunc(w, func(m string) string {
		p := silentERe.FindStringSubmatch(m)
		if p[2] == "c" {
			p[2] = "s"
		}
		return silentE[p[1]] + p[2]
	})
	return endErRe.ReplaceAllString(w, "a")
}

// soundPairs are spellings of one sound, the longer first.
var soundPairs = strings.NewReplacer(
	"tch", "J", "sch", "J", "ch", "J", "sh", "J", "ph", "f", "gh", "g", "kh", "k", "dh", "d", "th", "t", "gb", "b", "kp", "p", "ck", "k",
	"ci", "si", "ce", "se", "cy", "si", "ge", "Je", "gi", "Ji", "j", "J", "c", "k", "q", "k", "x", "ks", "z", "s",
	"oo", "u", "ou", "u", "ow", "o", "oa", "o", "au", "o", "aw", "o", "ee", "i", "ea", "i", "ey", "i", "ie", "i", "ei", "e", "ay", "e", "ai", "e",
	"h", "",
)

// soundTidy is letters as sounds, doubled ones said once and a y with no
// vowel after it an i.
func soundTidy(w string) string {
	w = soundPairs.Replace(w)
	var b []byte
	for i := 0; i < len(w); i++ {
		x := w[i]
		if x == 'y' && (i+1 == len(w) || !soundVowel(w[i+1])) {
			x = 'i'
		}
		if len(b) > 0 && b[len(b)-1] == x {
			continue
		}
		b = append(b, x)
	}
	return string(b)
}

func soundVowel(x byte) bool { return strings.IndexByte("aeiouA", x) >= 0 }

// soundNear are consonants a speech service takes for each other.
var soundNear = map[[2]byte]bool{{'s', 'J'}: true, {'b', 'v'}: true, {'b', 'p'}: true, {'d', 't'}: true, {'g', 'k'}: true, {'f', 'v'}: true,
	{'f', 's'}: true, {'f', 'p'}: true, {'l', 'r'}: true, {'m', 'n'}: true, {'g', 'J'}: true, {'d', 'J'}: true, {'t', 'J'}: true}

// soundSwap is what taking a for b costs; last, that both end their name,
// where one vowel for another most often makes it someone else's (Ada and
// Ade, Bola and Bolu).
func soundSwap(a, b byte, last bool) float64 {
	switch {
	case a == b:
		return 0
	case soundVowel(a) && soundVowel(b):
		if last && (a != 'e' || b != 'i') && (a != 'i' || b != 'e') {
			return 1
		}
		return 0.5
	case soundNear[[2]byte{a, b}] || soundNear[[2]byte{b, a}]:
		return 0.5
	}
	return 1
}

// soundCost is the least that turns one name's sounds into another's.
func soundCost(a, b string) float64 {
	prev := make([]float64, len(b)+1)
	for j := range prev {
		prev[j] = float64(j)
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]float64, len(b)+1)
		cur[0] = float64(i)
		for j := 1; j <= len(b); j++ {
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+soundSwap(a[i-1], b[j-1], i == len(a) && j == len(b)))
		}
		prev = cur
	}
	return prev[len(b)]
}
