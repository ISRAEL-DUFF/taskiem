package understanding

import (
	"os"
	"strings"
	"testing"
)

// The payments corpus (evals/understanding/payments.jsonl): every message
// read by the rules alone, scored per field. The test fails below the
// agreed bar, and on any account read from a message that holds none (an
// order's reference, a phone, a code).
func TestPaymentsCorpus(t *testing.T) {
	cases, err := LoadCases("../../evals/understanding/payments.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) < 200 {
		t.Fatalf("the corpus has %d messages; it must have at least 200", len(cases))
	}
	sc := Score(cases, func(c Case) Reading { return ReadPayment(c.Text, Options{}) })
	verbose := os.Getenv("UNDERSTANDING_CORPUS_VERBOSE") != ""
	for _, m := range sc.Misses {
		if verbose {
			t.Logf("%s %s: got %q, want %q (%q)", m.ID, m.Field, m.Got, m.Want, strings.ReplaceAll(m.Text, "\n", " / "))
		}
	}
	t.Logf("%d messages, %d false accounts", sc.Cases, sc.FalseAccounts)
	for _, f := range Fields {
		s := sc.Fields[f]
		t.Logf("%-14s precision %5.1f%%  recall %5.1f%%", f, 100*s.Precision(), 100*s.Recall())
	}
	for f, bar := range Thresholds {
		s := sc.Fields[f]
		if s.Precision() < bar.Precision || s.Recall() < bar.Recall {
			t.Errorf("%s: precision %.3f (bar %.3f), recall %.3f (bar %.3f)", f, s.Precision(), bar.Precision, s.Recall(), bar.Recall)
		}
	}
	if sc.FalseAccounts > 0 {
		t.Errorf("%d messages with no account were read as one", sc.FalseAccounts)
	}
}
