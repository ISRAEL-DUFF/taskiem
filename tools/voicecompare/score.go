package main

import (
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/understanding"
	"github.com/israel-duff/taskiem/engine/voice"
)

var httpClient = &http.Client{Timeout: 2 * time.Minute}

// perMinute is what each service publishes for a minute of sound, in
// dollars, read 24 December 2026 (developers.openai.com pricing;
// elevenlabs.io/pricing/api: $0.20 an hour and $0.05 more with names).
// Intron publishes none.
var perMinute = map[string]float64{
	"openai:gpt-transcribe": 0.0045, "openai:gpt-4o-transcribe": 0.006, "openai:gpt-4o-mini-transcribe": 0.003, "openai:whisper-1": 0.006,
	"elevenlabs:scribe_v2": 0.25 / 60,
}

var (
	smallWords = map[string]string{"one": "1", "two": "2", "three": "3", "four": "4", "five": "5", "six": "6", "seven": "7", "eight": "8", "nine": "9", "ten": "10",
		"eleven": "11", "twelve": "12", "thirteen": "13", "fourteen": "14", "fifteen": "15", "sixteen": "16", "seventeen": "17", "eighteen": "18", "nineteen": "19",
		"twenty": "20", "thirty": "30", "forty": "40", "fifty": "50", "sixty": "60", "seventy": "70", "eighty": "80", "ninety": "90"}
	commaRe    = regexp.MustCompile(`(\d),(\d{3})\b`)
	kRe        = regexp.MustCompile(`(?i)\b(\d+(?:\.\d+)?)\s?k\b`)
	thousandRe = regexp.MustCompile(`(?i)\b(\d+(?:\.\d+)?)\s+(thousand|million)\b`)
	noughtRe   = regexp.MustCompile(`(\d)[:.]00\b`)
	tokenRe    = regexp.MustCompile(`[\p{L}\p{M}'’]+|\d+(?:\.\d+)?`)
)

// tokens are what was said as words to compare: numbers as figures however
// they were written ("fifty K", "50,000", "₦50k"), no marks, no capitals.
func tokens(s string) []string {
	s = understanding.SpokenNumbers(strings.ReplaceAll(s, "₦", " "))
	for commaRe.MatchString(s) {
		s = commaRe.ReplaceAllString(s, "$1$2")
	}
	s = noughtRe.ReplaceAllString(s, "$1")
	times := func(re *regexp.Regexp, by func(m []string) float64) {
		s = re.ReplaceAllStringFunc(s, func(x string) string {
			m := re.FindStringSubmatch(x)
			n, err := strconv.ParseFloat(m[1], 64)
			if err != nil {
				return x
			}
			return strconv.FormatFloat(n*by(m), 'f', -1, 64)
		})
	}
	times(kRe, func([]string) float64 { return 1000 })
	times(thousandRe, func(m []string) float64 {
		if strings.EqualFold(m[2], "million") {
			return 1e6
		}
		return 1000
	})
	var out []string
	for _, t := range tokenRe.FindAllString(lang.Fold(s), -1) {
		if n, ok := smallWords[t]; ok {
			t = n
		}
		if t == "naira" {
			continue
		}
		out = append(out, strings.Trim(t, "'’"))
	}
	return out
}

// numbers are the figures in what was said, in order of size: amounts are
// those of a hundred or more, counts the rest (a lone one is as often "a").
func numbers(ts []string) (amounts, counts []string) {
	for _, t := range ts {
		n, err := strconv.ParseFloat(t, 64)
		switch {
		case err != nil || n == 1:
		case n >= 100:
			amounts = append(amounts, t)
		default:
			counts = append(counts, t)
		}
	}
	slices.Sort(amounts)
	slices.Sort(counts)
	return amounts, counts
}

// wordsOff is how many words were added, missed or changed.
func wordsOff(said, got []string) int {
	prev := make([]int, len(got)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(said); i++ {
		cur := make([]int, len(got)+1)
		cur[0] = i
		for j := 1; j <= len(got); j++ {
			cost := 1
			if said[i-1] == got[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(got)]
}

// has reports whether a name was heard as it is spelled; near, that what
// was heard in its place Taskiem would take for it (voice.SoundApart).
func has(name, got string) (spelled, near bool) {
	n, g := tokens(name), tokens(got)
	if len(n) == 0 {
		return true, true
	}
	for i := 0; i+len(n) <= len(g); i++ {
		if slices.Equal(g[i:i+len(n)], n) {
			return true, true
		}
	}
	f := strings.Fields(got)
	for size := 1; size <= len(n)+1; size++ {
		for i := 0; i+size <= len(f); i++ {
			if _, ok := voice.SoundApart(strings.Trim(strings.Join(f[i:i+size], " "), ",.!?"), name); ok {
				return false, true
			}
		}
	}
	return false, false
}

// tally is how a service did over some recordings.
type tally struct {
	clips, failed        int
	words, off           int
	names, spelled, near int
	amounts, amountsOK   int
	counts, countsOK     int
	took                 []float64
	seconds              float64
	unmeasured           int
	formats              map[string][2]int // heard, sent
	// sure: at each bar, of the recordings with an amount heard wrong, how
	// many had an unsure number; and of those heard right.
	sure                   bool
	caught, stopped        map[float64]int
	wrongHeard, rightHeard int
}

var bars = []float64{0.3, 0.5, 0.7, 0.9}

func (t *tally) add(c clip, h heard) {
	t.clips++
	f := t.formats[c.mime]
	f[1]++
	defer func() { t.formats[c.mime] = f }()
	t.seconds += c.seconds
	if c.seconds == 0 {
		t.unmeasured++
	}
	if h.Error != "" {
		t.failed++
		return
	}
	f[0]++
	t.took = append(t.took, h.Took)
	said, got := tokens(c.Said), tokens(h.Heard)
	t.words += len(said)
	t.off += min(wordsOff(said, got), len(said))
	for _, n := range c.Names {
		spelled, near := has(n, h.Heard)
		t.names++
		if spelled {
			t.spelled++
		}
		if near {
			t.near++
		}
	}
	a, n := numbers(said)
	ga, gn := numbers(got)
	if len(a) > 0 {
		t.amounts++
		if slices.Equal(a, ga) {
			t.amountsOK++
		}
	}
	if len(n) > 0 {
		t.counts++
		if slices.Equal(n, gn) {
			t.countsOK++
		}
	}
	if len(a) == 0 && len(ga) == 0 || len(h.Words) == 0 {
		return
	}
	t.sure = true
	right := slices.Equal(a, ga)
	if right {
		t.rightHeard++
	} else {
		t.wrongHeard++
	}
	low := 1.0
	for _, w := range h.Words {
		if ts := tokens(w.Text); slices.ContainsFunc(ts, func(x string) bool { return x[0] >= '0' && x[0] <= '9' }) || slices.Contains([]string{"hundred", "thousand", "million", "k"}, strings.Join(ts, "")) {
			low = min(low, w.Sure)
		}
	}
	for _, b := range bars {
		switch {
		case low < b && right:
			t.stopped[b]++
		case low < b:
			t.caught[b]++
		}
	}
}

func of(n, all int) string {
	if all == 0 {
		return "—"
	}
	return fmt.Sprintf("%d of %d (%d%%)", n, all, (100*n+all/2)/all)
}

// reportOf is what was found, as a page to read.
func reportOf(services []service, clips []clip, own names, had map[string]heard) string {
	var b strings.Builder
	people := slices.DeleteFunc(slices.Clone(clips), func(c clip) bool { return c.Made })
	made := slices.DeleteFunc(slices.Clone(clips), func(c clip) bool { return !c.Made })
	b.WriteString("# What each speech service heard\n\n")
	if len(people) > 0 {
		speakers := map[string]bool{}
		for _, c := range people {
			speakers[c.Speaker] = true
		}
		fmt.Fprintf(&b, "%d recordings of %d people, on %s.\n\n", len(people), len(speakers), time.Now().Format("2 January 2006"))
		section(&b, services, people, had)
		for _, by := range []struct {
			title string
			of    func(clip) string
		}{{"language", func(c clip) string { return c.Language }}, {"place", func(c clip) string { return c.Place }}} {
			groups := map[string][]clip{}
			for _, c := range people {
				groups[by.of(c)] = append(groups[by.of(c)], c)
			}
			if len(groups) < 2 {
				continue
			}
			var keys []string
			for k := range groups {
				keys = append(keys, k)
			}
			slices.Sort(keys)
			fmt.Fprintf(&b, "## Amounts right by %s\n\n| Service |", by.title)
			for _, k := range keys {
				fmt.Fprintf(&b, " %s |", k)
			}
			b.WriteString("\n| --- |" + strings.Repeat(" --- |", len(keys)) + "\n")
			for _, s := range services {
				fmt.Fprintf(&b, "| %s |", s.name)
				for _, k := range keys {
					t := tallyOf(s, groups[k], had)
					fmt.Fprintf(&b, " %s |", of(t.amountsOK, t.amounts))
				}
				b.WriteString("\n")
			}
			b.WriteString("\n")
		}
	}
	if len(made) > 0 {
		fmt.Fprintf(&b, "# Made voices: a guide only\n\n%d recordings no person spoke. They do not choose a service.\n\n", len(made))
		section(&b, services, made, had)
	}
	if len(own.Products)+len(own.Staff) == 0 {
		b.WriteString("No names.json: no names were sent, which Taskiem always does.\n")
	}
	return b.String()
}

func tallyOf(s service, clips []clip, had map[string]heard) *tally {
	t := &tally{formats: map[string][2]int{}, caught: map[float64]int{}, stopped: map[float64]int{}}
	for _, c := range clips {
		if h, ok := had[s.name+"\n"+c.File]; ok {
			t.add(c, h)
		}
	}
	slices.Sort(t.took)
	return t
}

func section(b *strings.Builder, services []service, clips []clip, had map[string]heard) {
	b.WriteString("| Service | Amounts right | Counts right | Names spelled right | Names right or taken by sound | Words right | Half took under | 9 in 10 under | Cost for 1,000 of 10 seconds | No answer |\n| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |\n")
	all := map[string]*tally{}
	for _, s := range services {
		t := tallyOf(s, clips, had)
		all[s.name] = t
		half, most := "—", "—"
		if n := len(t.took); n > 0 {
			half, most = fmt.Sprintf("%.1f s", t.took[n/2]), fmt.Sprintf("%.1f s", t.took[(n*9)/10])
		}
		cost := "not published"
		if s.priced {
			cost = fmt.Sprintf("$%.2f", s.perMinute*1000/6)
		}
		fmt.Fprintf(b, "| %s | %s | %s | %s | %s | %s | %s | %s | %s | %d of %d |\n", s.name, of(t.amountsOK, t.amounts), of(t.countsOK, t.counts), of(t.spelled, t.names), of(t.near, t.names),
			of(t.words-t.off, t.words), half, most, cost, t.failed, t.clips)
	}
	b.WriteString("\n## Formats taken\n\n")
	for _, s := range services {
		var each []string
		for m, f := range all[s.name].formats {
			each = append(each, fmt.Sprintf("%s %d of %d", m, f[0], f[1]))
		}
		slices.Sort(each)
		fmt.Fprintf(b, "- %s: %s\n", s.name, strings.Join(each, ", "))
	}
	fmt.Fprintf(b, "\n## If an unsure number waited for a tap\n\nTaskiem's bar today is %g (voice.UnsureUnder).\n\n| Service |", voice.UnsureUnder)
	for _, x := range bars {
		fmt.Fprintf(b, " Wrong amounts caught at %g | Right ones stopped |", x)
	}
	b.WriteString("\n| --- |" + strings.Repeat(" --- | --- |", len(bars)) + "\n")
	for _, s := range services {
		t := all[s.name]
		fmt.Fprintf(b, "| %s |", s.name)
		for _, x := range bars {
			if !t.sure {
				b.WriteString(" does not say | |")
				continue
			}
			fmt.Fprintf(b, " %s | %s |", of(t.caught[x], t.wrongHeard), of(t.stopped[x], t.rightHeard))
		}
		b.WriteString("\n")
	}
	b.WriteString("\n")
}
