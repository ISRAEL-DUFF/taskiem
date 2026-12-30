package understanding

import (
	"regexp"
	"strconv"
	"strings"
)

// Spoken numbers (docs/spec/voice.md §9.1, §27): the words a speech service
// writes for a number said aloud, written as the figures people type, so
// the rest of the engine reads them as it reads typed ones. "forty-five
// thousand" is 45000, "six thousand five hundred" 6500, "one point two
// million" 1.2 million, "five k" 5k, "double five" 55, and digits said one
// by one ("zero eight zero three…") one run of digits.
//
// A lone small number ("two rice", "one beans") is left in words: the
// engine reads those as how many, and "one" is often not a number ("the
// big one"). Nothing is guessed: words that do not make one number are
// left as they were.

var (
	spokenUnits = map[string]int64{"zero": 0, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8,
		"nine": 9, "ten": 10, "eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15, "sixteen": 16,
		"seventeen": 17, "eighteen": 18, "nineteen": 19}
	//nolint:misspell // "fourty" is how speech is often written down
	spokenTens = map[string]int64{"twenty": 20, "thirty": 30, "forty": 40, "fourty": 40, "fifty": 50, "sixty": 60, "seventy": 70,
		"eighty": 80, "ninety": 90}
	spokenScales = map[string]int64{"thousand": 1e3, "million": 1e6, "billion": 1e9}
	// spokenDigits are the words for one digit, said one by one ("oh" as
	// people say 0 in a phone number).
	spokenDigits = map[string]byte{"zero": '0', "oh": '0', "o": '0', "one": '1', "two": '2', "three": '3', "four": '4', "five": '5',
		"six": '6', "seven": '7', "eight": '8', "nine": '9'}
	spokenRepeat = map[string]int{"double": 2, "triple": 3}
	// spokenWordRe is a word, a hyphen inside it kept ("forty-five").
	spokenWordRe = regexp.MustCompile(`[A-Za-z]+(?:-[A-Za-z]+)*`)
)

// spokenRep is one number said in words: where it is in the text, and
// its figure.
type spokenRep struct {
	start, end int
	with       string
}

// SpokenNumbers writes the numbers said in words as figures.
func SpokenNumbers(text string) string {
	reps := spokenReps(text)
	if len(reps) == 0 {
		return text
	}
	var b strings.Builder
	last := 0
	for _, r := range reps {
		b.WriteString(text[last:r.start])
		b.WriteString(r.with)
		last = r.end
	}
	b.WriteString(text[last:])
	return b.String()
}

// SpokenSpans are where the numbers said in words are in the text, start
// and end, so nothing cuts one in two ("two hundred and fifty thousand"
// is one number, not two things).
func SpokenSpans(text string) [][2]int {
	var out [][2]int
	for _, r := range spokenReps(text) {
		out = append(out, [2]int{r.start, r.end})
	}
	return out
}

func spokenReps(text string) []spokenRep {
	words := spokenWordRe.FindAllStringIndex(text, -1)
	if len(words) == 0 {
		return nil
	}
	type rep = spokenRep
	var reps []rep
	lower := func(i int) string { return strings.ToLower(text[words[i][0]:words[i][1]]) }
	// between reports whether only spaces (or a comma, for digits said
	// one by one) lie between word i and the next.
	between := func(i int, comma bool) bool {
		gap := text[words[i][1]:words[i+1][0]]
		if comma {
			gap = strings.ReplaceAll(gap, ",", "")
		}
		return strings.TrimSpace(gap) == "" && !strings.Contains(gap, "\n")
	}
	for i := 0; i < len(words); {
		if n, end, ok := spokenDigitRun(lower, between, i, len(words)); ok {
			reps = append(reps, rep{words[i][0], words[end][1], n})
			i = end + 1
			continue
		}
		bare := spokenBare(text[:words[i][0]])
		if n, end, ok := spokenAmount(lower, between, i, len(words), bare); ok {
			// "eleven thousand eleven thousand" is one number said twice,
			// and "five thousand six thousand" two: no number has a second
			// "thousand" once more has been said.
			first := -1
			for j := i; j <= end; j++ {
				if _, scale := spokenScales[lower(j)]; !scale || lower(j) != "thousand" {
					continue
				}
				if first >= 0 && j > first+1 {
					if n1, end1, ok := spokenAmount(lower, between, i, first+1, bare); ok {
						n, end = n1, end1
					}
					break
				}
				first = j
			}
			e := words[end][1]
			// "five k", "fifty k": the k glued on, as typed.
			if end+1 < len(words) && between(end, false) && lower(end+1) == "k" {
				n, e = n+"k", words[end+1][1]
				end++
			}
			reps = append(reps, rep{words[i][0], e, n})
			i = end + 1
			continue
		}
		// "five k" alone: a unit before k.
		if u, ok := spokenUnits[lower(i)]; ok && u > 0 && i+1 < len(words) && between(i, false) && lower(i+1) == "k" {
			reps = append(reps, rep{words[i][0], words[i+1][1], strconv.FormatInt(u, 10) + "k"})
			i += 2
			continue
		}
		i++
	}
	return reps
}

// spokenDigitRun reads digits said one by one from word i: at least four
// digits (with "double" and "triple"), so "one two" stays words. It gives
// the digits and the last word used.
func spokenDigitRun(lower func(int) string, between func(int, bool) bool, i, n int) (string, int, bool) {
	var d []byte
	end := i - 1
	for j := i; j < n; j++ {
		w := lower(j)
		if r, ok := spokenRepeat[w]; ok && j+1 < n && between(j, true) {
			if c, ok := spokenDigits[lower(j+1)]; ok {
				for range r {
					d = append(d, c)
				}
				end = j + 1
				j++
				if j+1 < n && !between(j, true) {
					break
				}
				continue
			}
		}
		c, ok := spokenDigits[w]
		if !ok {
			break
		}
		// "o" and "oh" only among other digits.
		if (w == "o" || w == "oh") && len(d) == 0 {
			break
		}
		d = append(d, c)
		end = j
		if j+1 < n && !between(j, true) {
			break
		}
	}
	// "one, two, three, four bags" is a list said, each with its comma,
	// not digits: a run whose every gap has a comma.
	gaps, commas := 0, 0
	for k := i; k < end; k++ {
		if spokenRepeat[lower(k)] > 0 {
			continue
		}
		gaps++
		if !between(k, false) {
			commas++
		}
	}
	// A repeat makes it digits however short ("double five" is 55); else
	// four or more, so a phone, an account or a code, not "one two".
	repeated := end > i && spokenRepeat[lower(i)] > 0
	if !repeated && gaps > 0 && commas == gaps {
		return "", 0, false
	}
	if len(d) >= 4 || repeated && len(d) >= 2 {
		// Only when no tens or scale word follows ("one two thousand" is
		// not digits).
		if end+1 < n && between(end, false) {
			nx := lower(end + 1)
			if _, ok := spokenScales[nx]; ok || nx == "hundred" {
				return "", 0, false
			}
		}
		return string(d), end, true
	}
	return "", 0, false
}

// spokenAmount reads one number said in words from word i ("six thousand
// five hundred and fifty", "a hundred", "one point two million"). A lone
// unit is not read. It gives the figure and the last word used.
//
// bare: a hundred or a thousand said with no number before it is one of
// them ("the hundred and fifty thousand" is 150,000, never "the hundred
// and" 50,000).
func spokenAmount(lower func(int) string, between func(int, bool) bool, i, n int, bare bool) (string, int, bool) {
	var total, group int64
	seen, big := false, false
	// scaled: the last word read was a scale ("five thousand thousand" is
	// five million, never six thousand).
	scaled := false
	end := i - 1
	frac := ""
	for j := i; j < n; j++ {
		w := lower(j)
		if j > i && !between(j-1, false) {
			break
		}
		switch {
		case bare && j == i && (w == "hundred" || w == "thousand") && spokenGoesOn(lower, between, j, n):
			if w == "hundred" {
				group = 100
			} else {
				total = 1000
			}
			seen, big, scaled = true, true, w == "thousand"
			end = j
			continue
		case (w == "a" || w == "an") && !seen && j+1 < n:
			// "a hundred", "a thousand", "a million".
			nx := lower(j + 1)
			if _, ok := spokenScales[nx]; !ok && nx != "hundred" {
				return "", 0, false
			}
			group, seen = 1, true
			end = j
			continue
		case w == "and" && seen && j+1 < n:
			// "five hundred and fifty": only after a hundred or a scale,
			// and before more of the number.
			nx := lower(j + 1)
			_, u := spokenUnits[nx]
			_, t := spokenTens[strings.SplitN(nx, "-", 2)[0]]
			if !big || !u && !t {
				goto done
			}
			continue
		case w == "point" && seen && frac == "" && j+1 < n:
			// "one point two million": one digit or two after the point,
			// then a scale.
			k := j + 1
			for k < n && len(frac) < 2 && between(k-1, false) {
				c, ok := spokenDigits[lower(k)]
				if !ok || lower(k) == "o" || lower(k) == "oh" {
					break
				}
				frac += string(c)
				k++
			}
			if frac == "" || k >= n || !between(k-1, false) {
				return "", 0, false
			}
			s, ok := spokenScales[lower(k)]
			if lower(k) == "k" {
				// "one point five k": a thousand and a half.
				s, ok = 1000, true
			}
			if !ok {
				return "", 0, false
			}
			whole := total + group
			f, _ := strconv.ParseFloat(strconv.FormatInt(whole, 10)+"."+frac, 64)
			return strconv.FormatInt(int64(f*float64(s)+0.5), 10), k, true
		case w == "hundred" && seen:
			if group == 0 {
				group = 1
			}
			group *= 100
			big, scaled = true, false
			end = j
			continue
		}
		if s, ok := spokenScales[w]; ok && seen {
			switch {
			case group == 0 && scaled:
				// A scale said again ("five thousand thousand").
				total *= s
			case group == 0:
				total += s
			default:
				total += group * s
			}
			group = 0
			big, scaled = true, true
			end = j
			continue
		}
		v, ok := spokenValue(w)
		if !ok {
			break
		}
		// "two fifty k", "two fifty thousand": the hundreds left unsaid, as
		// people say a price (250k), only before k or thousand.
		if seen && j == i+1 && total == 0 && group >= 1 && group <= 9 && v >= 20 && j+1 < n && between(j, false) {
			if nx := lower(j + 1); nx == "k" || nx == "thousand" {
				group = group*100 + v
				big, scaled = true, false
				end = j
				continue
			}
		}
		// Two numbers side by side ("two five") are not one.
		if seen && group%100 != 0 && (group%10 != 0 || v >= 10 || group%100 < 20) {
			break
		}
		if v >= 20 && seen && group%100 != 0 {
			break
		}
		group += v
		seen, scaled = true, false
		end = j
		// Thirteen and over, or a ten and a unit ("forty-five"): a number
		// to write, as the engine reads some of these words as how many
		// ("fifteen") but not all ("thirteen"); twelve and under stay
		// words, which it reads.
		if strings.Contains(w, "-") || v >= 13 {
			big = true
		}
	}
done:
	if !seen || !big || end < i {
		return "", 0, false
	}
	return strconv.FormatInt(total+group, 10), end, true
}

// spokenValue is a unit, a ten, or a ten and a unit ("forty-five").
func spokenValue(w string) (int64, bool) {
	if v, ok := spokenUnits[w]; ok {
		return v, true
	}
	if v, ok := spokenTens[w]; ok {
		return v, true
	}
	if t, u, ok := strings.Cut(w, "-"); ok {
		tv, ok1 := spokenTens[t]
		uv, ok2 := spokenUnits[u]
		if ok1 && ok2 && uv > 0 && uv < 10 {
			return tv + uv, true
		}
	}
	return 0, false
}

var spokenSome = regexp.MustCompile(`(?i)(?:\d|\b(?:few|some|several|couple(?:\s+of)?|many|per|every|by|in)|%)[\s,-]*$`)

// spokenBare reports whether a hundred after these words may be one
// hundred: not after a figure ("5 hundred") or "a few".
func spokenBare(before string) bool { return !spokenSome.MatchString(before) }

// spokenGoesOn reports whether a bare hundred or thousand at j is part of a
// longer number: "hundred and fifty", "hundred thousand", "thousand five
// hundred".
func spokenGoesOn(lower func(int) string, between func(int, bool) bool, j, n int) bool {
	if j+1 >= n || !between(j, false) {
		return false
	}
	nx := lower(j + 1)
	if lower(j) == "thousand" {
		_, unit := spokenUnits[nx]
		return unit && j+2 < n && between(j+1, false) && lower(j+2) == "hundred"
	}
	if _, ok := spokenScales[nx]; ok || nx == "k" {
		return true
	}
	if nx != "and" || j+2 >= n || !between(j+1, false) {
		return false
	}
	nx = lower(j + 2)
	_, u := spokenUnits[nx]
	_, t := spokenTens[strings.SplitN(nx, "-", 2)[0]]
	return u || t
}
