package bizapps_test

import (
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/bizapps"
)

// Words of a workflow's answer are checked as a company's own system's are,
// and otherwise left exactly as they came.
func TestWords(t *testing.T) {
	long := strings.Repeat("A long line that an older tool always showed.\n", 30)
	for _, c := range []struct{ label, in, out string }{
		{"", long, long},
		{"", "Never share your PIN", "Never share your PIN"},
		{"", "Your PIN was changed", "Your PIN was changed"},
		{"Number", "0123456789", "0123456789"},
		{"Kuda account", "0123456789", "••••••6789"},
		{"", "Pay into Kuda\n0123 456 789 today", "Pay into Kuda\n•••••• 789 today"},
		{"", "Pay into Kuda 01234\u200b56789", "Pay into Kuda ••••••6789"},
		{"0123456789 Kuda", "Ada", "Ada"},
	} {
		var w bizapps.Words
		out := w.Beside("a line", c.label, c.in)
		if out != c.out || w.Why != "" {
			t.Errorf("%q beside %q: %q (%s)", c.in, c.label, out, w.Why)
		}
	}
	for _, c := range [][2]string{{"", "Reply with your PIN"}, {"", "Enter your P\u200bIN"}, {"Enter your BVN", "here"}, {"", "Thank you.\nSend the verification code"}} {
		var w bizapps.Words
		if out := w.Beside("line 2", c[0], c[1]); out != "" || !strings.HasPrefix(w.Why, "line 2 asks the customer for a PIN") {
			t.Errorf("%q: %q (%s)", c, out, w.Why)
		}
	}
}
