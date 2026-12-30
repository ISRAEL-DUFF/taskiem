package understanding

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// The ways people say and type banks' names, written by someone who had not
// seen the matcher: banks_said.tsv to work from, banks_said_unseen.tsv
// only to be counted. Do not read the second, nor add a rule for one of its
// names: it says how names nobody thought of are read.
func TestBankMeant(t *testing.T) {
	for file, least := range map[string]map[string]int{
		// Of every hundred: the bank meant, named or offered; for words that
		// are no bank or could be two, none picked.
		"banks_said.tsv":        {"typed": 100, "heard": 100, "sentence": 100, "none": 100, "unclear": 75},
		"banks_said_unseen.tsv": {"typed": 95, "heard": 97, "sentence": 100, "none": 90, "unclear": 60},
	} {
		raw, err := os.ReadFile("testdata/" + file)
		if err != nil {
			t.Fatal(err)
		}
		all, named, good, wrong := map[string]int{}, map[string]int{}, map[string]int{}, map[string]int{}
		for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
			f := strings.Split(l, "\t")
			if len(f) != 3 {
				t.Fatalf("%s: a line of %d fields", file, len(f))
			}
			g, kind := BankMeant(f[0]), f[2]
			all[kind]++
			switch {
			case kind == "none" || kind == "unclear":
				if g.Name == "" {
					good[kind]++
				} else {
					wrong[kind]++
				}
			case g.Name == f[1]:
				named[kind]++
				good[kind]++
			case g.Name != "":
				wrong[kind]++
			case slices.Contains(g.Near, f[1]):
				good[kind]++
			}
		}
		for kind, n := range all {
			t.Logf("%s, %s: %d, right %d (named %d), wrong bank %d", file, kind, n, good[kind], named[kind], wrong[kind])
			if good[kind]*100 < least[kind]*n {
				t.Errorf("%s, %s: %d of %d, want %d in a hundred", file, kind, good[kind], n, least[kind])
			}
		}
	}
}

func BenchmarkBankMeant(b *testing.B) {
	for b.Loop() {
		BankMeant("it's money point bank please")
	}
}
