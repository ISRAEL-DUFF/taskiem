package tongues

import (
	"strconv"
	"strings"
)

// number reads the number that starts at word i, said in the language's
// own words, in figures, or in both ("dubu 45", "puku naira iri abụọ"). It
// gives its value, the word after it, and whether it was said to be money
// (naira inside it). A number that could be two is not read.
func (l *list) number(w []word, i int) (n int64, next int, money, ok bool) {
	p := &numbers{l: l, w: w}
	if l.Language == "yo" {
		n, next, ok = p.yoruba(i)
	} else {
		n, next, ok = p.scaled(i)
	}
	for j := i; ok && j < next; j++ {
		money = money || p.is(j, "naira")
	}
	return n, next, money, ok
}

// unclear reports a number that may be two: "iri puku anọ", four tens of
// thousands, or ten of something and four thousand; and "dubu goma da
// biyar", 10,005 or 15,000 said short.
func (l *list) unclear(w []word, i int) bool {
	p := &numbers{l: l, w: w}
	if l.Language == "ig" {
		tens, _ := p.plain(i)
		if (tens == 10 || p.is(i, "hundred")) && !w[i].stop && p.is(i+1, "thousand") && !w[i+1].stop {
			_, _, more := p.under(p.skip(i + 2))
			return more
		}
	}
	if l.Language != "yo" && p.is(i, "thousand") && !w[i].stop {
		if x, k, ok := p.under(p.skip(i + 1)); ok && x < 1000 {
			if j, ok := p.and(k); ok {
				y, _, ok := p.under(j)
				return ok && y < 10 && x%10 == 0 && !p.is(j+1, "hundred")
			}
		}
	}
	return false
}

type numbers struct {
	l *list
	w []word
}

// skip passes the word for naira inside a number ("puku naira ise").
func (p *numbers) skip(i int) int {
	if i < len(p.w) && i > 0 && !p.w[i-1].stop && p.is(i, "naira") {
		return i + 1
	}
	return i
}

func (p *numbers) is(i int, part string) bool {
	if i >= len(p.w) {
		return false
	}
	for _, x := range p.l.Numbers.Parts[part] {
		if x == p.w[i].fold {
			return true
		}
	}
	return false
}

// and is the word after "and" inside a number, i itself when there is
// none and nothing parts the two.
func (p *numbers) and(i int) (int, bool) {
	if i > 0 && i <= len(p.w) && p.w[i-1].stop {
		return i, false
	}
	if j := p.skip(i); p.is(j, "and") && !p.w[j].stop {
		return j + 1, true
	}
	return i, false
}

// plain is one number said as one word, or in figures.
func (p *numbers) plain(i int) (int64, bool) {
	if i >= len(p.w) {
		return 0, false
	}
	if n, ok := p.l.Numbers.Words[p.w[i].fold]; ok {
		return n, true
	}
	n, ok := figure(p.w[i].fold)
	return n, ok
}

// figure is a number written in figures ("45,000", "₦5k").
func figure(s string) (int64, bool) {
	s = strings.TrimPrefix(strings.TrimPrefix(strings.ToLower(s), "₦"), "n")
	by := int64(1)
	switch {
	case strings.HasSuffix(s, "k"):
		s, by = s[:len(s)-1], 1000
	case strings.HasSuffix(s, "m"):
		s, by = s[:len(s)-1], 1_000_000
	}
	s = strings.ReplaceAll(s, ",", "")
	if s == "" || s[0] < '0' || s[0] > '9' {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	n := f * float64(by)
	if err != nil || n > 1e12 || n != float64(int64(n)) || len(s) > 1 && s[0] == '0' {
		return 0, false
	}
	return int64(n), true
}

// under is a number under a thousand, as Hausa and Igbo build it: hundreds,
// then tens, then units.
func (p *numbers) under(i int) (int64, int, bool) {
	at := i
	var n int64
	seen := false
	i = p.skip(i)
	if one, k := p.plainUnit(i); k && p.is(i+1, "hundred") && !p.w[i].stop {
		n, i, seen = one*100, i+2, true // "otu nari"
	} else if p.is(i, "hundred") {
		i++
		n, seen = 100, true
		if !p.w[i-1].stop {
			j := p.skip(i)
			if x, k := p.plainUnit(j); k {
				n, i = x*100, j+1
			}
		}
	}
	if seen {
		if j, ok := p.and(i); ok {
			if x, k, ok := p.tens(j); ok {
				return n + x, k, true
			}
		}
		return n, i, true
	}
	if x, k, ok := p.tens(i); ok {
		return x, k, true
	}
	return 0, at, false
}

func (p *numbers) plainUnit(i int) (int64, bool) {
	n, ok := p.plain(i)
	return n, ok && n >= 1 && n <= 9
}

// tens is a number under a hundred, or one in figures.
func (p *numbers) tens(i int) (int64, int, bool) {
	i = p.skip(i)
	n, ok := p.plain(i)
	if !ok {
		// Hausa's "sha biyar", its ten left out.
		if p.is(i, "teen") {
			if u, k := p.plainUnit(i + 1); k {
				return 10 + u, i + 2, true
			}
		}
		return 0, i, false
	}
	if n >= 100 || n%10 != 0 || n == 0 || p.w[i].stop {
		return n, i + 1, true
	}
	if n == 10 {
		if p.is(i+1, "teen") {
			if u, k := p.plainUnit(i + 2); k {
				return 10 + u, i + 3, true
			}
		}
		// Igbo's "iri abụọ", two tens.
		if p.l.Numbers.TensBy {
			if u, k := p.plainUnit(p.skip(i + 1)); k && u > 1 {
				n, i = u*10, p.skip(i+1)
			}
		} else {
			return n, i + 1, true
		}
	}
	if j, ok := p.and(i + 1); ok {
		if u, k := p.plainUnit(j); k {
			return n + u, j + 1, true
		}
	}
	return n, i + 1, true
}

// scaled is a number as Hausa and Igbo say it: "miliyan biyu", "dubu
// ashirin da biyar", "puku abụọ na nari ise".
func (p *numbers) scaled(i int) (int64, int, bool) {
	var total int64
	seen := false
	for _, s := range []struct {
		part string
		by   int64
	}{{"million", 1_000_000}, {"thousand", 1000}} {
		j := i
		if seen {
			var ok bool
			if j, ok = p.and(i); !ok {
				break
			}
		}
		// "otu puku": how many, said first.
		if u, k := p.plainUnit(j); k && !p.w[j].stop && p.is(j+1, s.part) {
			if _, _, more := p.under(p.skip(j + 2)); !more || p.w[j+1].stop {
				total, i, seen = total+u*s.by, j+2, true
				// "otu nde na ọkara": one and a half.
				if k, ok := p.and(i); ok && p.is(k, "half") {
					return total + s.by/2, k + 1, true
				}
				continue
			}
		}
		if !p.is(j, s.part) {
			continue
		}
		n, next := int64(1), j+1
		if !p.w[j].stop {
			if x, k, ok := p.under(p.skip(j + 1)); ok && x < 1000 {
				n, next = x, k
			}
		}
		total, i, seen = total+n*s.by, next, true
		if k, ok := p.and(i); ok && p.is(k, "half") {
			return total + s.by/2, k + 1, true
		}
	}
	if !seen {
		x, k, ok := p.under(i)
		// "narị puku", "iri puku": so many thousands.
		if ok && x >= 10 && x < 1000 && !p.w[k-1].stop && p.is(k, "thousand") {
			if _, _, more := p.under(p.skip(k + 1)); !more || p.w[k].stop {
				return x * 1000, p.skip(k + 1), true
			}
		}
		return x, k, ok
	}
	if j, ok := p.and(i); ok {
		if x, k, ok := p.under(j); ok && x < 1000 {
			return total + x, k, true
		}
	}
	return total, i, true
}

// yoruba is a number as Yoruba says it: a word of its own for most
// ("ẹ̀ẹ́dẹ́gbẹ̀ta"), and "ẹgbẹ̀rún" times what follows for thousands, with
// "ọ̀nà" before the bigger ones ("ẹgbẹ̀rún lọ́nà ogún").
func (p *numbers) yoruba(i int) (int64, int, bool) {
	var total int64
	seen := false
	for _, s := range []struct {
		part string
		by   int64
	}{{"million", 1_000_000}, {"twenty thousand", 20_000}, {"two thousand", 2000}, {"thousand", 1000}} {
		j := i
		if seen {
			var ok bool
			if j, ok = p.and(i); !ok {
				break
			}
		}
		if !p.is(j, s.part) {
			continue
		}
		n, next := int64(1), j+1
		if !p.w[j].stop {
			k := p.skip(j + 1)
			if p.is(k, "times") {
				k++
			}
			if x, ok := p.plain(k); ok && x < 1000 {
				n, next = x, k+1
			}
		}
		total, i, seen = total+n*s.by, next, true
		// "ẹgbẹ̀rún méjì ààbọ̀", with "and" or without: 2,500.
		if k, ok := p.and(i); ok && p.is(k, "half") {
			return total + s.by/2, k + 1, true
		} else if !p.w[i-1].stop && p.is(i, "half") {
			return total + s.by/2, i + 1, true
		}
	}
	if !seen {
		i = p.skip(i)
		n, ok := p.plain(i)
		if !ok {
			return 0, i, false
		}
		// "ogún ẹgbẹ̀rún": twenty thousand, unless what follows is how many.
		if n >= 10 && n < 1000 && !p.w[i].stop && p.is(i+1, "thousand") {
			_, more := p.plain(p.skip(i + 2))
			if !more && !p.is(i+2, "times") || p.w[i+1].stop {
				return n * 1000, i + 2, true
			}
		}
		// "ọgọ́rùn-ún mẹ́ta": three hundreds.
		if n == 100 && !p.w[i].stop {
			if u, ok := p.plain(i + 1); ok && u > 1 && u < 10 {
				return u * 100, i + 2, true
			}
		}
		// "igba ati aadota": 250.
		if n >= 100 && n%100 == 0 {
			if j, ok := p.and(i + 1); ok {
				if x, ok := p.plain(j); ok && x < 100 && x >= 10 {
					return n + x, j + 1, true
				}
			}
		}
		return n, i + 1, true
	}
	if j, ok := p.and(i); ok {
		if x, ok := p.plain(j); ok && x < 1000 && x >= 100 {
			return total + x, j + 1, true
		}
	}
	return total, i, true
}

// yorubaNumbers are the numbers Yoruba makes of others, one to 199: one to
// four over a ten are added to it, five to one under the next are taken
// from it ("márùndínlógún" is five from twenty).
func yorubaNumbers(units map[string]int64, tens map[string]int64) map[string]int64 {
	out := map[string]int64{}
	for u, a := range units {
		for t, b := range tens {
			if a <= 4 {
				out[u+"le"+t] = b + a
			}
			if a <= 5 && b > 10 {
				out[u+"din"+t] = b - a
			}
		}
	}
	return out
}
