package saved

import (
	"regexp"
	"strings"
	"unicode"
)

// photoDigits are the letters a phone's text recognition reads in place
// of digits in a printed or handwritten number.
var photoDigits = map[rune]rune{'O': '0', 'o': '0', 'D': '0', 'Q': '0', 'I': '1', 'l': '1', 'i': '1', '|': '1', '!': '1',
	'Z': '2', 'z': '2', 'S': '5', 's': '5', 'B': '8', 'b': '6', 'G': '6', 'g': '9', 'q': '9', 'T': '7'}

// PhotoText is text read from a photo on the phone, made fit for the
// readers: in a word that is mostly digits (three or more, the rest
// letters read in place of digits, at most a third of it), each such
// letter becomes its digit ("O123456789" is 0123456789, "2O3456789l" is
// 2034567891). A word joined with '-' is judged a part at a time, and a
// part of letters alone is a word ("GTB-2034567891" keeps its bank, "ID-
// 12345" its ID). An account number written with its digits apart, as
// people write one by hand, is put together first (photoSpaced). Words,
// names and amounts with their units ("45k", "500g", "5000s") are left as
// they are.
func PhotoText(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	named := photoNames.MatchString(text)
	for i, line := range lines {
		words, changed := photoSpaced(strings.Fields(line), named)
		for j, w := range words {
			if c := photoWord(w); c != w {
				words[j], changed = c, true
			}
		}
		if changed {
			lines[i] = strings.Join(words, " ")
		}
	}
	return strings.Join(lines, "\n")
}

// photoNames are the words that say a photo is of an account's details.
var photoNames = regexp.MustCompile(`(?i)\b(a\s?cc?(oun)?t|a/c|nuban|bank)|bank\b`)

// photoSpaced puts together an account number written with its digits
// apart: "0 7 39 2 4 5186" is 0739245186, "I 2 5 7 9 b 4 2 3 4" is
// 1358762904. The groups side by side make ten digits in all (a phone's
// eleven too), at least two in three of them read as digits; and half the
// groups or more are one digit, or they are the whole line of a photo that
// names a bank or an account (named). So a line of amounts ("12 500 25
// 000") is left as it is. ok is whether any were.
func photoSpaced(words []string, named bool) (out []string, ok bool) {
	for i := 0; i < len(words); {
		j := i
		for j < len(words) && photoGroup(words[j]) != "" {
			j++
		}
		if j == i {
			out, i = append(out, words[i]), i+1
			continue
		}
		run := words[i:j]
		from, to := 0, len(run)
		number := photoTogether(run, named && j-i == len(words))
		// With the line's place in a list before it ("1. 0 2 4 …"), or an
		// amount after it.
		if number == "" && len(run[0]) <= 3 && strings.HasSuffix(strings.TrimRight(run[0], ")"), ".") {
			from, number = 1, photoTogether(run[1:], false)
		}
		for k := len(run) - 1; number == "" && k >= photoGroups && len(run[k]) >= 3; k-- {
			to, number = k, photoTogether(run[:k], false)
		}
		if number == "" {
			out = append(out, run...)
		} else {
			out = append(append(append(out, run[:from]...), number), run[to:]...)
			ok = true
		}
		i = j
	}
	return out, ok
}

// photoGroups is the fewest groups a number written apart is in: one in
// three or fewer is read as it is.
const photoGroups = 4

// photoTogether is the groups as one number, or "" when they are not one;
// whole is whether they are the whole line of an account's details.
func photoTogether(groups []string, whole bool) string {
	if len(groups) < photoGroups {
		return ""
	}
	digits, singles, sure := "", 0, 0
	for _, g := range groups {
		d := photoGroup(g)
		if len(d) == 1 {
			singles++
		}
		digits += d
		for _, r := range g {
			if r >= '0' && r <= '9' {
				sure++
			}
		}
	}
	switch {
	case len(digits) != photoNumberLen && (len(digits) != photoNumberLen+1 || digits[0] != '0'):
		return ""
	case sure*3 < len(digits)*2, singles*2 < len(groups) && !whole:
		return ""
	case strings.Count(digits, digits[:1]) == len(digits):
		return "" // a row of the same mark
	}
	return digits
}

// photoGroup is a word as digits when every letter of it is a digit or is
// read in place of one, else "".
func photoGroup(w string) string {
	var b strings.Builder
	for _, r := range strings.Trim(w, ".,:;-_'()") {
		switch d := photoDigits[r]; {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case d != 0:
			b.WriteRune(d)
		case r == '/':
			b.WriteByte('1')
		default:
			return ""
		}
	}
	return b.String()
}

// PhotoGuessed is whether number, found in a photo's text by way of
// PhotoText, is not there as it was read: its digits were written apart,
// or letters were read in place of some. It is likely, not sure.
func PhotoGuessed(text, number string) bool {
	plain := strings.NewReplacer(" ", "", "-", "")
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(plain.Replace(line), number) {
			_, apart := photoSpaced(strings.Fields(line), true)
			return apart
		}
	}
	return true
}

// photoWord is a word with its look-alike letters as digits, in each part
// of it (between '-') that is mostly digits; else the word itself.
// Punctuation at its ends is kept.
func photoWord(w string) string {
	core := strings.TrimRight(strings.TrimLeft(w, "([:"), ").,;:")
	if core == "" {
		return w
	}
	parts := strings.Split(core, "-")
	for i, p := range parts {
		parts[i] = photoPart(p)
	}
	if out := strings.Join(parts, "-"); out != core {
		return strings.Replace(w, core, out, 1)
	}
	return w
}

// photoNumberLen is the length from which a word is taken for a number
// whatever its last letter: an account number (10 digits) or a phone
// number (11).
const photoNumberLen = 10

// photoPart is one part of a word with its look-alike letters as digits,
// when it is mostly digits; else the part itself. A part of letters alone
// is never changed, nor one look-alike letter at the end of a shorter
// part straight after a digit: a unit or a plural ("500g", "5000s").
func photoPart(p string) string {
	rs := []rune(p)
	if len(rs) == 0 {
		return p
	}
	letters := true
	for _, r := range rs {
		if !unicode.IsLetter(r) {
			letters = false
			break
		}
	}
	if letters {
		return p
	}
	unit := ""
	if n := len(rs); n >= 2 && n < photoNumberLen && photoDigits[rs[n-1]] != 0 && rs[n-2] >= '0' && rs[n-2] <= '9' {
		unit, rs = string(rs[n-1]), rs[:n-1]
	}
	digits, alike := 0, 0
	for _, r := range rs {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case photoDigits[r] != 0:
			alike++
		default:
			return p
		}
	}
	if digits < 3 || alike == 0 || alike*3 > digits+alike {
		return p
	}
	for i, r := range rs {
		if d := photoDigits[r]; d != 0 {
			rs[i] = d
		}
	}
	return string(rs) + unit
}
