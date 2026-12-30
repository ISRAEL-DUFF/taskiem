package dispatch

import (
	"testing"
	"time"
)

// Cash is told by how long a rider has held it: under a day, a day to
// three days, over three days.
func TestCashAgeBuckets(t *testing.T) {
	for _, c := range []struct {
		age               time.Duration
		under, days, over int64
	}{
		{0, 1, 0, 0},
		{23*time.Hour + 59*time.Minute, 1, 0, 0},
		{24 * time.Hour, 0, 1, 0},
		{48 * time.Hour, 0, 1, 0},
		{72 * time.Hour, 0, 1, 0},
		{72*time.Hour + time.Minute, 0, 0, 1},
		{30 * 24 * time.Hour, 0, 0, 1},
	} {
		var a CashAges
		a.add(1, c.age)
		if a.UnderDayKobo != c.under || a.DaysKobo != c.days || a.OverDaysKobo != c.over {
			t.Errorf("%v: %+v", c.age, a)
		}
	}
	var a CashAges
	a.add(100, time.Hour)
	a.add(250, time.Hour*30)
	a.add(400, time.Hour*100)
	a.add(50, time.Hour*2)
	if a.UnderDayKobo != 150 || a.DaysKobo != 250 || a.OverDaysKobo != 400 {
		t.Errorf("added up: %+v", a)
	}
}
