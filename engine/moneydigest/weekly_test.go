package moneydigest

import (
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/moneyreport"
)

func TestWeekDue(t *testing.T) {
	at := func(day, hour int) time.Time { return time.Date(2026, 12, day, hour, 0, 0, 0, moneyreport.Lagos) }
	for _, c := range []struct {
		now  time.Time
		ok   bool
		from string
	}{
		{at(7, 7), false, ""},           // Monday before 08:00
		{at(7, 8), true, "2026-11-30"},  // Monday 08:00: last week, 30 Nov to 6 Dec
		{at(8, 23), true, "2026-11-30"}, // Tuesday: still
		{at(9, 9), false, ""},           // Wednesday: too late
		{at(6, 12), false, ""},          // Sunday
		{at(14, 9), true, "2026-12-07"}, // the next Monday
		{time.Date(2026, 12, 14, 7, 30, 0, 0, time.UTC), true, "2026-12-07"}, // 08:30 Lagos
	} {
		from, to, ok := WeekDue(c.now)
		if ok != c.ok || (ok && (from.Format("2006-01-02") != c.from || to.Sub(from) != 7*24*time.Hour)) {
			t.Errorf("%v: %v %v %v", c.now, from, to, ok)
		}
	}
}

func TestSilent(t *testing.T) {
	if !Silent(moneyreport.Summary{InvoicesPaid: 1}) || Silent(moneyreport.Summary{OutPending: 1}) || Silent(moneyreport.Summary{InSettled: 1}) {
		t.Error("Silent")
	}
}
