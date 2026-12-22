package csvsafe_test

import (
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/csvsafe"
)

func TestTextGuardsEveryFormulaStart(t *testing.T) {
	for _, v := range []string{"=1+1", "+234", "-5", "@SUM(A1)", "\t=1+1", "\r=1+1"} {
		got := csvsafe.Text(v)
		if got != "'"+v {
			t.Errorf("%q is written %q", v, got)
		}
		if back := csvsafe.Unguard(got); back != v {
			t.Errorf("%q reads back as %q", v, back)
		}
	}
	for _, v := range []string{"", "Ada", "'quoted", "1=1", "₦5,000"} {
		if got := csvsafe.Text(v); got != v {
			t.Errorf("%q is written %q", v, got)
		}
		if got := csvsafe.Unguard(v); got != v {
			t.Errorf("%q reads back as %q", v, got)
		}
	}
}

// Whatever a cell holds, an export never writes it starting like a
// formula, and reading the export back gives the cell as it was: also a
// cell that really starts with an apostrophe before a formula character,
// which the guard did not write.
func TestUnguardGivesBackExactlyWhatTextWasGiven(t *testing.T) {
	for _, v := range []string{"'=HYPERLINK(\"https://x.example\",\"Results\")", "'-12/2026", "'+2348030000000", "'@handle", "''=1", "'''-", "'", "''", "'\t", "'a=1"} {
		if back := csvsafe.Unguard(csvsafe.Text(v)); back != v {
			t.Errorf("%q is written %q and read back %q", v, csvsafe.Text(v), back)
		}
	}
	// Every string of up to six of these: the apostrophe, each formula
	// start, and what is neither.
	const letters = "'=+-@\t\ra1 "
	var each func(prefix string, left int)
	n := 0
	each = func(prefix string, left int) {
		n++
		out := csvsafe.Text(prefix)
		if out != "" && strings.ContainsRune(csvsafe.Start, rune(out[0])) {
			t.Fatalf("%q is written %q, which starts like a formula", prefix, out)
		}
		if back := csvsafe.Unguard(out); back != prefix {
			t.Fatalf("%q is written %q and read back %q", prefix, out, back)
		}
		if left == 0 {
			return
		}
		for _, c := range letters {
			each(prefix+string(c), left-1)
		}
	}
	each("", 6)
	if n < 1000000 {
		t.Fatalf("only %d strings were tried", n)
	}
}
