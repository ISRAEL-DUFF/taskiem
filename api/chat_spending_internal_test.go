package api

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/moneyreport"
)

func TestSpendingPeriod(t *testing.T) {
	for in, want := range map[string]string{
		"what did i spend this month":       "this month",
		"what did i spend":                  "this month",
		"what did we spend last month":      "last month",
		"how much did i spend this week":    "this week",
		"how much did we spend last week":   "last week",
		"how much have i spent today":       "today",
		"what have we spent yesterday":      "yesterday",
		"spending this month":               "this month",
		"my spending":                       "this month",
		"spending":                          "this month",
		"spent this month":                  "this month",
		"expenses last month":               "last month",
		"@taskiem what did i spend":         "this month",
		"wetin i spend this month":          "this month",
		"wetin we don spend last month":     "last month",
		"how much i don spend this week":    "this week",
		"spent":                             "",
		"expenses":                          "",
		"spent 12,000 on diesel":            "",
		"what did i spend on diesel":        "",
		"how did we do this month":          "",
		"how much did i spend this year":    "",
		"spending this month on generators": "",
	} {
		if got := spendingPeriod(normalizeCommand(in)); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func TestSpendingSpan(t *testing.T) {
	// Thursday 10 December 2026, 10:00 in Lagos.
	now := time.Date(2026, 12, 10, 10, 0, 0, 0, moneyreport.Lagos)
	day := func(s string) time.Time {
		d, _ := time.ParseInLocation("2006-01-02", s, moneyreport.Lagos)
		return d
	}
	for period, want := range map[string][2]string{
		"today":      {"2026-12-10", "2026-12-11"},
		"yesterday":  {"2026-12-09", "2026-12-10"},
		"this week":  {"2026-12-07", "2026-12-11"},
		"last week":  {"2026-11-30", "2026-12-07"},
		"this month": {"2026-12-01", "2026-12-11"},
		"last month": {"2026-11-01", "2026-12-01"},
	} {
		from, to := spendingSpan(period, now)
		if !from.Equal(day(want[0])) || !to.Equal(day(want[1])) {
			t.Errorf("%s: %v to %v", period, from, to)
		}
	}
}

func TestSpendingCardOf(t *testing.T) {
	id := uuid.New()
	sp := moneyreport.Spending{From: time.Date(2026, 11, 30, 23, 0, 0, 0, time.UTC), To: time.Date(2026, 12, 10, 23, 0, 0, 0, time.UTC),
		TotalKobo: 1000, ToSellKobo: 600, RunningKobo: 400}
	for i, k := range []int64{500, 200, 100, 80, 50, 40, 30} {
		l := moneyreport.LabelSpend{LabelID: &id, Name: string(rune('A' + i)), Kobo: k, RunningKobo: k}
		if i == 0 {
			l.ToSellKobo, l.RunningKobo = k, 0
		}
		if i == 6 {
			l.LabelID = nil
		}
		sp.Labels = append(sp.Labels, l)
	}
	c := spendingCardOf("this month", sp)
	if c.Title != "Spent this month" || c.From != "2026-12-01" || c.To != "2026-12-10" || len(c.Labels) != 6 {
		t.Fatalf("card: %+v", c)
	}
	if o := c.Labels[5]; o.Name != "Other" || !o.Other || o.Kobo != 70 || o.RunningKobo != 70 {
		t.Errorf("other: %+v", o)
	}
	if a := c.Labels[0]; a.Name != "A" || a.ToSellKobo != 500 {
		t.Errorf("first: %+v", a)
	}
	// Five labels or fewer: no Other.
	sp.Labels = sp.Labels[:5]
	if c := spendingCardOf("today", sp); len(c.Labels) != 5 || c.Labels[4].Other {
		t.Errorf("five: %+v", c.Labels)
	}
}
