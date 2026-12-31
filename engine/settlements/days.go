package settlements

import (
	"time"

	"github.com/israel-duff/taskiem/engine/holidays"
)

var lagos = func() *time.Location {
	loc, err := time.LoadLocation("Africa/Lagos")
	if err != nil {
		return time.FixedZone("WAT", 3600)
	}
	return loc
}()

// day is a time's day in Lagos, as midnight UTC.
func day(t time.Time) time.Time {
	y, m, d := t.In(lagos).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// LateBefore is the day such that a payout due before it, not made yet,
// is late now: a whole working day passed after the day it was due.
func LateBefore(now time.Time) time.Time {
	d := day(now)
	for { // the last working day before today: the grace
		if d = d.AddDate(0, 0, -1); holidays.Working(d) {
			return d
		}
	}
}
