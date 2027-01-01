package plain

import (
	"slices"
	"strings"
	"unicode"
)

// marks are the signs WhatsApp and Telegram read as bold, italic, struck
// out and code. Anywhere else (a phone's notification, the bell) they are
// only stray signs.
var marks = []rune{'*', '_', '~', '`'}

// Unmarked is s without the signs that make its words bold, italic, struck
// out or code in a chat app ("*Rivers Foods* ordered" is "Rivers Foods
// ordered"). Only a pair around words is taken off, by WhatsApp's own rule,
// so "2*3*4", "my_file_name" and "****1234" stay as they are. An opening
// sign whose end was cut off with the text ("*Rivers Foo…") goes too.
func Unmarked(s string) string {
	if !strings.ContainsAny(s, "*_~`") {
		return s
	}
	r := []rune(s)
	// One sign can stand inside another (*_so_*): again until none is left.
	for again := true; again; {
		again = false
		for _, m := range marks {
			for off := true; off; {
				if r, off = unmark(r, m); off {
					again = true
				}
			}
		}
	}
	return string(r)
}

// unmark takes one sign's first pair off, and says if it did.
func unmark(r []rune, m rune) ([]rune, bool) {
	word := func(i int) bool { return i >= 0 && i < len(r) && (unicode.IsLetter(r[i]) || unicode.IsNumber(r[i])) }
	space := func(i int) bool { return i < 0 || i >= len(r) || unicode.IsSpace(r[i]) }
	run := func(i int) int {
		n := 0
		for i+n < len(r) && r[i+n] == m {
			n++
		}
		return n
	}
	out := make([]rune, 0, len(r))
	for i := 0; i < len(r); {
		n := run(i)
		if n == 0 {
			out = append(out, r[i])
			i++
			continue
		}
		// One or two signs (two in Markdown), three only for code.
		if (n <= 2 || m == '`' && n == 3) && !word(i-1) && !space(i+n) {
			end := -1
			for j := i + n; j < len(r) && (r[j] != '\n' || n == 3); {
				k := run(j)
				if k == n && !space(j-1) && !word(j+k) {
					end = j
					break
				}
				j += max(k, 1)
			}
			if end >= 0 {
				return append(append(out, r[i+n:end]...), r[end+n:]...), true
			}
			if r[len(r)-1] == '…' && !slices.Contains(r[i+n:], m) && !slices.Contains(r[i+n:], '\n') {
				return append(out, r[i+n:]...), true
			}
		}
		out = append(out, r[i:i+n]...)
		i += n
	}
	return out, false
}
