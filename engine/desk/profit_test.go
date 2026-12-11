package desk

import (
	"testing"
	"time"
)

func TestMonthShare(t *testing.T) {
	d := func(m time.Month, day int) time.Time { return time.Date(2026, m, day, 0, 0, 0, 0, time.UTC) }
	for _, c := range []struct {
		name        string
		month       time.Time
		first, last time.Time
		kobo, want  int64
	}{
		{"the whole month", d(12, 1), d(12, 1), d(12, 31), 3100000, 3100000},
		{"a week of it", d(12, 1), d(12, 2), d(12, 8), 3100000, 700000},
		{"a period across two months", d(11, 1), d(11, 25), d(12, 8), 3000000, 600000},
		{"a month before the period", d(10, 1), d(11, 25), d(12, 8), 3000000, 0},
		{"a month after the period", d(12, 1), d(11, 1), d(11, 30), 3100000, 0},
		{"one day", d(2, 1), d(2, 28), d(2, 28), 2800000, 100000},
	} {
		if got := monthShare(c.month, c.first, c.last, c.kobo); got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
}

func TestSourceWord(t *testing.T) {
	for name, want := range map[string]string{"Facebook Dec": "facebook-dec", "  Tunde!! ": "tunde", "TikTok / Lagos": "tiktok-lagos", "???": "", "a_b": "a_b"} {
		if got := SourceWord(name); got != want {
			t.Errorf("%q: %q, want %q", name, got, want)
		}
	}
}

func TestRuleEarns(t *testing.T) {
	if got := (Rule{Kind: RulePercent, Value: 500}).earns(650000); got != 32500 {
		t.Errorf("five percent: %d", got)
	}
	if got := (Rule{Kind: RuleAmount, Value: 50000}).earns(650000); got != 50000 {
		t.Errorf("an amount: %d", got)
	}
	// Nothing for an order the buyer did not pay for.
	if got := (Rule{Kind: RuleAmount, Value: 50000}).earns(0); got != 0 {
		t.Errorf("not paid: %d", got)
	}
}
