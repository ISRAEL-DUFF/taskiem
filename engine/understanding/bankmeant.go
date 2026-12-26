package understanding

import (
	"cmp"
	"slices"
	"strings"
	"sync"
)

// The bank meant by words that stand where a bank is said: after an
// account number, or answering "which bank?". People say a bank's name in
// any spelling, and a speech service writes it as whatever English it
// sounds like, so no list of misspellings is ever whole. Every bank of the
// directory is scored instead, by how near one of its names is to the
// words, in letters and in sound: the one that stands out is meant; when
// none does, the nearest are offered. BankIn, which reads a bank anywhere
// in a message, stays strict: "I dont have access" names none.

// BankGuess is what BankMeant made of the words.
type BankGuess struct {
	// Name is the bank meant, by its full name; "" when it is not clear.
	Name string
	// Near are the banks nearest to the words, the nearest first, at most
	// four, when Name is ""; none when the words are like no bank's name.
	Near []string
}

const (
	bankSure = 0.78 // how near a name must be to be taken
	bankLead = 0.07 // and how much nearer than the next bank's
	bankNear = 0.60 // to be offered
)

// bankAround are words said around a bank's name that are no part of it.
var bankAround = set("it", "its", "is", "na", "the", "a", "my", "our", "his", "her", "their", "at", "in", "with", "to", "on", "of", "from", "by", "and", "this", "that",
	"account", "acct", "acc", "number", "no", "bank", "banks", "please", "pls", "plz", "abeg", "o", "oh", "sir", "ma", "i", "said", "say", "mean", "meant", "think", "use", "uses",
	"name", "be", "dey", "for", "one", "then", "so", "yes", "just", "will", "am", "are", "own", "using", "called", "say", "should", "send", "am")

// bankKinds end a bank's name and say its kind, not which bank.
var bankKinds = set("bank", "plc", "mfb", "microfinance", "limited", "ltd", "nigeria")

// letterSounds are the letters' names as they are heard, for a name said
// letter by letter.
var letterSounds = map[rune]string{
	'a': "e", 'b': "bi", 'c': "si", 'd': "di", 'e': "i", 'f': "ef", 'g': "ji", 'h': "ech", 'i': "ai", 'j': "je", 'k': "ke", 'l': "el", 'm': "em",
	'n': "en", 'o': "o", 'p': "pi", 'q': "kyu", 'r': "a", 's': "es", 't': "ti", 'u': "yu", 'v': "fi", 'w': "dobuliu", 'x': "eks", 'y': "wai", 'z': "sed", '9': "nain",
}

// soundRules turn letters into sounds, the longest first at each place; a
// Nigerian accent's: th is t, v is f, z is s, and vowels near each other
// are one.
var soundRules = []struct{ letters, sound string }{
	{"tion", "shon"}, {"ough", "o"}, {"augh", "a"}, {"eigh", "e"},
	{"sch", "sk"}, {"tch", "ch"}, {"igh", "ai"}, {"eau", "o"}, {"dge", "j"}, {"que", "k"},
	{"ck", "k"}, {"ch", "ch"}, {"sh", "sh"}, {"th", "t"}, {"ph", "f"}, {"wh", "w"}, {"gh", "g"}, {"qu", "kw"}, {"kn", "n"}, {"wr", "r"},
	{"ce", "se"}, {"ci", "si"}, {"cy", "si"}, {"ge", "je"}, {"gy", "ji"},
	{"ee", "i"}, {"ea", "i"}, {"ie", "i"}, {"ey", "e"}, {"ay", "e"}, {"ai", "e"}, {"ei", "e"}, {"oo", "u"}, {"ou", "u"}, {"ow", "o"}, {"oa", "o"}, {"oe", "o"},
	{"au", "o"}, {"aw", "o"}, {"oi", "oi"}, {"oy", "oi"}, {"ew", "u"}, {"ue", "u"}, {"ui", "u"}, {"ah", "a"}, {"oh", "o"}, {"eh", "e"}, {"uh", "a"},
	{"er", "a"}, {"ur", "a"}, {"ir", "a"}, {"or", "o"}, {"ar", "a"},
	{"c", "k"}, {"q", "k"}, {"x", "ks"}, {"v", "f"}, {"z", "s"}, {"y", "i"},
}

// soundOf is how a word sounds, in a few letters.
func soundOf(word string) string {
	var b strings.Builder
	for i := 0; i < len(word); {
		rest := word[i:]
		// A vowel after r's vowel keeps its r ("sterling" has none, "mary" has).
		took := false
		for _, r := range soundRules {
			if !strings.HasPrefix(rest, r.letters) {
				continue
			}
			if strings.HasSuffix(r.letters, "r") && len(rest) > len(r.letters) && isVowel(rest[len(r.letters)]) {
				continue
			}
			if r.letters == "y" && i == 0 {
				continue
			}
			b.WriteString(r.sound)
			i += len(r.letters)
			took = true
			break
		}
		if took {
			continue
		}
		if word[i] == 'e' && i == len(word)-1 && i > 1 && !isVowel(word[i-1]) && strings.ContainsAny(word[:i-1], "aeiouy") {
			i++ // "sterlinge", "whale": not said
			continue
		}
		b.WriteByte(word[i])
		i++
	}
	// A sound said twice is one.
	s := b.String()
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if len(out) == 0 || out[len(out)-1] != s[i] {
			out = append(out, s[i])
		}
	}
	return string(out)
}

func isVowel(c byte) bool { return strings.IndexByte("aeiou", c) >= 0 }

// soundPairs are consonants heard for each other.
var soundPairs = func() map[[2]byte]bool {
	m := map[[2]byte]bool{}
	for _, p := range []string{"bp", "dt", "gk", "gj", "lr", "mn", "fb", "sh", "sj", "td", "wu", "iy"} {
		m[[2]byte{p[0], p[1]}], m[[2]byte{p[1], p[0]}] = true, true
	}
	return m
}()

// soundCost is what it costs to take one sound for another; 0 for b is a
// sound added or dropped.
func soundCost(a, b byte) float64 {
	switch {
	case a == b:
		return 0
	case b == 0 && isVowel(a), a == 0 && isVowel(b):
		return 0.5
	case a == 0 || b == 0:
		return 0.8
	case isVowel(a) && isVowel(b):
		return 0.4
	case soundPairs[[2]byte{a, b}]:
		return 0.5
	}
	return 1
}

// soundCosts is soundCost of every two sounds, worked out once.
var soundCosts = func() (t [256][256]float64) {
	for a := range t {
		for b := range t[a] {
			t[a][b] = soundCost(byte(a), byte(b))
		}
	}
	return t
}()

// soundNear is how near two sounds are: 1 the same, 0 nothing alike.
func soundNear(a, b string) float64 {
	if a == "" || b == "" {
		return 0
	}
	prev := make([]float64, len(b)+1)
	cur := make([]float64, len(b)+1)
	for j := 1; j <= len(b); j++ {
		prev[j] = prev[j-1] + soundCosts[0][b[j-1]]
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = prev[0] + soundCosts[a[i-1]][0]
		for j := 1; j <= len(b); j++ {
			cur[j] = min(prev[j]+soundCosts[a[i-1]][0], cur[j-1]+soundCosts[0][b[j-1]], prev[j-1]+soundCosts[a[i-1]][b[j-1]])
		}
		prev, cur = cur, prev
	}
	near := 1 - prev[len(b)]/float64(max(len(a), len(b)))
	if a[0] != b[0] && (!isVowel(a[0]) || !isVowel(b[0])) {
		near -= 0.05 // a word's first sound is the one least often lost
	}
	return max(near, 0)
}

// lettersNear is how near two words are as typed.
func lettersNear(a, b string) float64 {
	n := max(len(a), len(b))
	if n == 0 {
		return 0
	}
	most := n/3 + 1
	d := editDistance(a, b, most)
	if d > most {
		return 0
	}
	return 1 - float64(d)/float64(n)
}

// mostNear is the nearest two words of these lengths can be.
func mostNear(a, b string) float64 {
	return 1 - 0.5*float64(abs(len(a)-len(b)))/float64(max(len(a), len(b), 1))
}

// meantName is one way a bank is said.
type meantName struct {
	bank    int
	joined  string
	sound   string
	letters bool // said letter by letter: GTB, UBA
	listed  bool // of the full list, not the banks people pay most
}

var meantNames = sync.OnceValue(func() []meantName {
	var out []meantName
	for i, b := range baseDirectory.banks {
		seen := map[string]bool{}
		add := func(words []string) {
			joined := strings.Join(words, "")
			if joined == "" || seen[joined] {
				return
			}
			seen[joined] = true
			out = append(out, meantName{bank: i, joined: joined, sound: soundsOf(words), listed: b.Cue})
			if len(words) == 1 && len(joined) <= 4 && !saidAsWord(joined) {
				out = append(out, meantName{bank: i, joined: joined, sound: spelt(joined), letters: true, listed: b.Cue})
			}
		}
		for _, n := range append([]string{bankKey(b.Name)}, b.Names...) {
			words := strings.Fields(strings.ReplaceAll(n, "-", " "))
			for len(words) > 1 && bankKinds[words[len(words)-1]] {
				words = words[:len(words)-1]
			}
			add(words)
		}
	}
	return out
})

// saidAsWord: a short name with a vowel between consonants is a word
// ("kuda", "eco"), one without is its letters ("gtb", "fcmb", "uba").
func saidAsWord(s string) bool {
	if len(s) == 3 && isVowel(s[0]) && isVowel(s[2]) {
		return s == "eco"
	}
	for i := 1; i < len(s); i++ {
		if isVowel(s[i]) {
			return true
		}
	}
	return false
}

func spelt(s string) string {
	var b strings.Builder
	for _, r := range s {
		b.WriteString(letterSounds[r])
	}
	return b.String()
}

// soundsOf is how words sound said together; a letter alone is its name.
func soundsOf(words []string) string {
	var b strings.Builder
	for _, w := range words {
		if len(w) == 1 {
			b.WriteString(letterSounds[rune(w[0])])
			continue
		}
		b.WriteString(soundOf(w))
	}
	return b.String()
}

// sharedStart are the banks whose names begin with what was said, when it
// is one word that is not the whole of a bank's name as people say it: "uni"
// is Union or Unity. Among the little-known ones, a name others' names
// begin with too ("Rima" and "Rima Growth Pathway").
func sharedStart(words []string) []string {
	core, small := "", false
	for _, w := range words {
		switch {
		case w == "mfb" || w == "microfinance":
			small = true
		case bankAround[w] || bankKinds[w]:
		case core != "":
			return nil
		default:
			core = w
		}
	}
	if len(core) < 3 {
		return nil
	}
	var most, listed []string
	for _, b := range baseDirectory.banks {
		if !b.Cue && slices.Contains(b.Names, core) {
			return nil // as people say it, whoever else shares the word
		}
		key := strings.Fields(bankKey(b.Name))
		if len(key) == 0 {
			continue
		}
		if !b.Cue && strings.HasPrefix(key[0], core) {
			most = append(most, b.Name)
		} else if b.Cue && key[0] == core {
			listed = append(listed, b.Name)
		}
	}
	if small || len(most) == 0 {
		return append(listed, most...)
	}
	return most
}

// BankMeant is the bank the words mean, said where a bank is.
func BankMeant(text string) BankGuess {
	words := strings.FieldsFunc(strings.NewReplacer("'s", "", "’s", "", "'", "", "’", "").Replace(fold(text)), func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9')
	})
	if len(words) == 0 || len(words) > 12 {
		return BankGuess{}
	}
	// Written as it is: nothing to work out.
	read := Read(text, Options{})
	var said []string
	for _, e := range read.Entities {
		if e.Kind == KindBank && e.How == "alias" && e.Confidence >= 0.75 && !slices.Contains(said, e.Value) {
			said = append(said, e.Value)
		}
	}
	if len(said) > 1 {
		return BankGuess{Near: said[:min(len(said), 4)]} // "opay or palmpay"
	}
	if many := sharedStart(words); len(many) > 1 {
		return BankGuess{Near: many[:min(len(many), 4)]}
	}
	if e, ok := read.Best(KindBank); ok && e.How == "alias" && e.Confidence >= 0.75 {
		return BankGuess{Name: e.Value}
	}
	best := map[int]float64{}
	names := meantNames()
	for from := range words {
		for to := from + 1; to <= min(len(words), from+5); to++ {
			part := words[from:to]
			core := part
			for len(core) > 1 && bankKinds[core[len(core)-1]] {
				core = core[:len(core)-1]
			}
			if c, ok := strings.CutSuffix(core[len(core)-1], "bank"); ok && len(c) >= 2 {
				core = append(slices.Clone(core[:len(core)-1]), c) // "kudabank"
			}
			// A word said around a name, taken into it ("for fuel").
			around := 0
			if len(core) > 1 {
				for _, w := range []string{core[0], core[len(core)-1]} {
					if bankAround[w] && len(w) > 1 {
						around++
					}
				}
			}
			if len(core) == 1 && (bankAround[core[0]] || bankKinds[core[0]]) {
				continue
			}
			// What is left unread: a word that is neither a bank's nor said
			// around one makes it less sure ("Ope Adebayo").
			left := 0
			for i, w := range words {
				if (i < from || i >= to) && !bankAround[w] && !bankKinds[w] {
					left++
				}
			}
			small := slices.ContainsFunc(words[from:min(to+1, len(words))], func(w string) bool { return w == "mfb" || w == "microfinance" })
			if 1-0.12*float64(left+around) < bankNear {
				continue // too much said around it
			}
			joined, sound := strings.Join(core, ""), soundsOf(core)
			for _, n := range names {
				if n.listed && len(n.joined) < 5 && n.joined != joined {
					continue // too short to know a little-known bank by
				}
				if near := best[n.bank]; mostNear(joined, n.joined) <= near && mostNear(sound, n.sound) <= near ||
					mostNear(joined, n.joined) < bankNear && mostNear(sound, n.sound) < bankNear {
					continue // by their lengths alone, no nearer
				}
				near := lettersNear(joined, n.joined)
				if n.letters {
					near = 0 // its letters are scored with the name itself
				}
				near = max(near, soundNear(sound, n.sound)-0.02)
				if n.listed && !small {
					// One of hundreds few people pay: a bank most people pay
					// is meant, unless its own name is said clearly.
					near -= 0.15
				} else if n.listed {
					near -= 0.02
				}
				near -= 0.12*float64(left) + 0.12*float64(around)
				if near > best[n.bank] {
					best[n.bank] = near
				}
			}
		}
	}
	type scored struct {
		name string
		near float64
	}
	var all []scored
	for i, near := range best {
		if near >= bankNear {
			all = append(all, scored{baseDirectory.banks[i].Name, near})
		}
	}
	slices.SortFunc(all, func(a, b scored) int {
		return cmp.Or(cmp.Compare(b.near, a.near), cmp.Compare(a.name, b.name))
	})
	if len(all) == 0 {
		return BankGuess{}
	}
	if all[0].near >= bankSure && (len(all) == 1 || all[0].near-all[1].near >= bankLead) {
		return BankGuess{Name: all[0].name}
	}
	var out BankGuess
	for _, x := range all[:min(len(all), 4)] {
		out.Near = append(out.Near, x.name)
	}
	return out
}
