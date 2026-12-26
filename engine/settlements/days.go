package settlements

import (
	"fmt"
	"strings"
	"time"
)

var lagos = func() *time.Location {
	loc, err := time.LoadLocation("Africa/Lagos")
	if err != nil {
		return time.FixedZone("WAT", 3600)
	}
	return loc
}()

// Calendar knows which days banks and payment companies pay on: Monday to
// Friday but Nigeria's public holidays. Those with a fixed date and Easter
// are worked out; the rest (Eid, and any day the government declares) are
// the deployment's to give (TASKIEM_PUBLIC_HOLIDAYS), as they are
// announced only days before.
type Calendar struct {
	extra map[string]bool
}

// ParseCalendar reads the extra holidays: days as 2027-03-10, with commas
// or spaces between.
func ParseCalendar(list string) (*Calendar, error) {
	c := &Calendar{extra: map[string]bool{}}
	for _, f := range strings.FieldsFunc(list, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\t' }) {
		if _, err := time.Parse(time.DateOnly, f); err != nil {
			return nil, fmt.Errorf("a public holiday is a day like 2027-03-10, not %q", f)
		}
		c.extra[f] = true
	}
	return c, nil
}

// fixed are the public holidays with a date of their own, month and day.
var fixed = map[string]bool{"01-01": true, "05-01": true, "06-12": true, "10-01": true, "12-25": true, "12-26": true}

// easter is Easter Sunday of a year (the Gregorian computus).
func easter(y int) time.Time {
	a, b, c := y%19, y/100, y%100
	d, e := b/4, b%4
	g := (b - (b+8)/25 + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	n := h + l - 7*m + 114
	return time.Date(y, time.Month(n/31), n%31+1, 0, 0, 0, 0, time.UTC)
}

// working reports whether payouts are made on a day.
func (c *Calendar) working(d time.Time) bool {
	if w := d.Weekday(); w == time.Saturday || w == time.Sunday || fixed[d.Format("01-02")] {
		return false
	}
	if e := easter(d.Year()); d.Equal(e.AddDate(0, 0, -2)) || d.Equal(e.AddDate(0, 0, 1)) {
		return false
	}
	// A holiday on a weekend is usually given on the next working day.
	for back := 1; back <= 3; back++ {
		h := d.AddDate(0, 0, -back)
		if w := h.Weekday(); w != time.Saturday && w != time.Sunday && !fixed[h.Format("01-02")] {
			break
		}
		if w := h.Weekday(); fixed[h.Format("01-02")] && (w == time.Saturday || w == time.Sunday) {
			return false
		}
	}
	return c == nil || !c.extra[d.Format(time.DateOnly)]
}

// day is a time's day in Lagos, as midnight UTC.
func day(t time.Time) time.Time {
	y, m, d := t.In(lagos).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// LateBefore is the day such that a payout due before it, not made yet,
// is late now: a whole working day passed after the day it was due.
func (c *Calendar) LateBefore(now time.Time) time.Time {
	d := day(now)
	for { // the last working day before today: the grace
		if d = d.AddDate(0, 0, -1); c.working(d) {
			return d
		}
	}
}
