package api

import (
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/moneyreport"
)

func TestWeekWords(t *testing.T) {
	d := func(m time.Month, day int) time.Time { return time.Date(2026, m, day, 0, 0, 0, 0, moneyreport.Lagos) }
	if got := weekWords(d(12, 1), d(12, 7)); got != "1 to 7 December" {
		t.Errorf("%q", got)
	}
	if got := weekWords(d(11, 30), d(12, 6)); got != "30 November to 6 December" {
		t.Errorf("%q", got)
	}
}

func TestAccountantEmailWords(t *testing.T) {
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, moneyreport.Lagos)
	subject, body := accountantEmail("Ada Foods", "Ada Obi", "Bola Adeyemi", from, from.AddDate(0, 0, 7), []string{"statement", "journal"})
	if subject != "Ada Foods: money for 1 to 7 December 2026" {
		t.Errorf("subject %q", subject)
	}
	for _, want := range []string{"Hello Bola Adeyemi,", "Ada Obi of Ada Foods sent you", "- Statement (PDF)\n- Accounting journal (CSV)\n", "Customers' names are left out", "Reply to this email to answer Ada Obi."} {
		if !strings.Contains(body, want) {
			t.Errorf("no %q in:\n%s", want, body)
		}
	}
}
