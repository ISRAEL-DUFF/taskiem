package understanding

import (
	"regexp"
	"strings"

	"github.com/israel-duff/taskiem/engine/lang"
)

// Cleaning and tokens: the first layer every message goes through. The
// words are kept as written (spans point at them); each token also has a
// folded form (lower case, without accents or tone marks) and a canonical
// one, where people's shorthand is spelt out ("acct", "a/c", "acc" are
// "account"; "pls", "abeg", "biko" are "please"; "bnk" is "bank").

// cleaner straightens what chat apps and photos put in the words.
var cleaner = strings.NewReplacer(
	"\r\n", "\n", "\r", "\n",
	"\u2018", "'", "\u2019", "'", "\u201a", "'", "\u201b", "'", "\u2032", "'",
	"\u201c", `"`, "\u201d", `"`, "\u201e", `"`,
	"\u2013", "-", "\u2014", "-", "\u2212", "-", "\u2010", "-", "\u2011", "-",
	"\u00a0", " ", "\u2007", " ", "\u2009", " ", "\u202f", " ", "\t", " ",
	"\u200b", "", "\u200c", "", "\u200d", "", "\ufeff", "",
	// WhatsApp's bold, italics, strike-through and code marks.
	"*", " ", "_", " ", "~", " ", "`", " ",
	// Bullets and bars from lists and photos.
	"\u2022", " ", "\u00b7", " ", "|", " ",
	// Digits written in other scripts ("\uff10\uff11\uff12\uff13\u2026" from a phone's wide
	// keyboard, Arabic-Indic digits): the digits they are, so an account
	// number in them is read, and hidden from a model, as any other.
	"\uff10", "0", "\uff11", "1", "\uff12", "2", "\uff13", "3", "\uff14", "4", "\uff15", "5", "\uff16", "6", "\uff17", "7", "\uff18", "8", "\uff19", "9",
	"\u0660", "0", "\u0661", "1", "\u0662", "2", "\u0663", "3", "\u0664", "4", "\u0665", "5", "\u0666", "6", "\u0667", "7", "\u0668", "8", "\u0669", "9",
	"\u06f0", "0", "\u06f1", "1", "\u06f2", "2", "\u06f3", "3", "\u06f4", "4", "\u06f5", "5", "\u06f6", "6", "\u06f7", "7", "\u06f8", "8", "\u06f9", "9",
	// Full-width punctuation between a number's groups.
	"\uff0c", ",", "\uff0e", ".", "\uff0d", "-", "\uff08", "(", "\uff09", ")", "\uff0f", "/",
)

func clean(s string) string { return strings.TrimSpace(cleaner.Replace(s)) }

type tokType int

const (
	tWord tokType = iota
	tNum
	tEmail
	tPunct
)

type token struct {
	text       string
	start, end int
	typ        tokType
	line       int
	fold       string // lower case, no accents or tone marks
	canon      string // fold with shorthand spelt out
	glued      bool   // no space before it
}

type doc struct {
	text  string
	toks  []token
	lines int
}

// tokenRe cuts the words. An email's parts are bounded (64 letters before
// the @, as an address may have): unbounded, each token of a long run of
// digits and dashes ("1-1-1-…") was read to its end in search of an @.
var tokenRe = regexp.MustCompile(`[A-Za-z0-9._%+\-]{1,64}@[A-Za-z0-9.\-]{1,190}\.[A-Za-z]{2,24}|\d+(?:[.,]\d+)*|[\p{L}\p{M}]+(?:['/\-][\p{L}\p{M}]+)*|\S`)

// tokenNoEmailRe is tokenRe for words with no @ in them.
var tokenNoEmailRe = regexp.MustCompile(`\d+(?:[.,]\d+)*|[\p{L}\p{M}]+(?:['/\-][\p{L}\p{M}]+)*|\S`)

func tokenise(text string) *doc {
	d := &doc{text: text}
	prevEnd := -1
	// Lines are counted as the tokens go, from the token before, so a
	// long message is not counted again for each token.
	line, counted := 0, 0
	re := tokenRe
	if !strings.Contains(text, "@") {
		re = tokenNoEmailRe
	}
	for _, m := range re.FindAllStringIndex(text, -1) {
		t := token{text: text[m[0]:m[1]], start: m[0], end: m[1]}
		line += strings.Count(text[counted:m[0]], "\n")
		counted = m[0]
		t.line = line
		switch c := t.text[0]; {
		case strings.Contains(t.text, "@") && len(t.text) > 3:
			t.typ = tEmail
		case c >= '0' && c <= '9':
			t.typ = tNum
		case isLetterStart(t.text):
			t.typ = tWord
		default:
			t.typ = tPunct
		}
		t.glued = m[0] == prevEnd
		prevEnd = m[1]
		t.fold = fold(t.text)
		t.canon = canonical(t.fold)
		d.toks = append(d.toks, t)
	}
	d.lines = strings.Count(text, "\n") + 1
	return d
}

func isLetterStart(s string) bool {
	for _, r := range s {
		return r != '₦' && r != '#' && (r > 127 || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z')
	}
	return false
}

// fold is a word in lower case without accents or tone marks ("Ẹ jọ̀ọ́" is
// "e joo"), as engine/lang compares words.
func fold(s string) string {
	if isASCII(s) {
		return strings.ToLower(s)
	}
	f := lang.Fold(s)
	if f == "" {
		return strings.ToLower(s)
	}
	return f
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// canonical spells out a folded word's shorthand.
func canonical(f string) string {
	if c, ok := shorthand[f]; ok {
		return c
	}
	return f
}

// shorthand is what people write for the words the readers look for.
var shorthand = map[string]string{
	"acct": "account", "acc": "account", "a/c": "account", "ac": "account", "acount": "account", "accnt": "account", "accout": "account",
	"acct.": "account", "accts": "account", "acn": "account", "accno": "account", "acctno": "account",
	"bnk": "bank", "bk": "bank",
	"pls": "please", "plz": "please", "plss": "please", "plis": "please", "pleas": "please", "abeg": "please", "biko": "please",
	"jowo": "please", "joo": "please", "ejo": "please", "ejoo": "please", "kindly": "please",
	"amt": "amount", "amnt": "amount",
	"bene": "beneficiary", "benef": "beneficiary", "beneficiaries": "beneficiary",
	"nr": "number", "num": "number", "nos": "number",
	"tnx": "thanks", "thx": "thanks", "thnks": "thanks", "tanks": "thanks", "tnks": "thanks",
	"trf": "transfer", "trsf": "transfer", "xfer": "transfer",
	"tmrw": "tomorrow", "tmr": "tomorrow", "tomoro": "tomorrow", "tommorow": "tomorrow", "tomorow": "tomorrow", "2moro": "tomorrow", //nolint:misspell // as people write it
	"ref": "reference", "refno": "reference",
}

// line is the tokens of line n, as indexes.
func (d *doc) line(n int) []int {
	var out []int
	for i, t := range d.toks {
		if t.line == n {
			out = append(out, i)
		}
	}
	return out
}

// prevWords are up to n word tokens before i on its line, nearest first,
// stepping over punctuation.
func (d *doc) prevWords(i, n int) []int {
	var out []int
	for j := i - 1; j >= 0 && len(out) < n; j-- {
		if d.toks[j].line != d.toks[i].line {
			break
		}
		if d.toks[j].typ == tPunct {
			continue
		}
		out = append(out, j)
	}
	return out
}
