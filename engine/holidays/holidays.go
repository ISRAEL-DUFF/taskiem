// Package holidays knows Nigeria's public holidays: those with a fixed date
// and Easter's are worked out, and the rest (Eid, and any day the government
// declares) are given, as they are announced only days before: by staff in the
// console (docs/operator-console.md#public-holidays), or with the server's
// settings (TASKIEM_PUBLIC_HOLIDAYS). Payment companies pay nothing out on
// one, and Taskiem's support is closed.
package holidays

import (
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

// Day is a public holiday: Day is its date at midnight UTC.
type Day struct {
	Day  time.Time
	Name string
}

// fixed are those with a date of their own, month and day.
var fixed = map[string]string{"01-01": "New Year’s Day", "05-01": "Workers’ Day", "06-12": "Democracy Day", "10-01": "Independence Day", "12-25": "Christmas Day", "12-26": "Boxing Day"}

// given are the days staff gave, and the server's settings did.
var given, settings atomic.Pointer[map[string]string]

func keep(at *atomic.Pointer[map[string]string], list []Day) {
	m := make(map[string]string, len(list))
	for _, d := range list {
		m[d.Day.Format(time.DateOnly)] = d.Name
	}
	at.Store(&m)
}

// Set is the days staff gave, in place of those given before.
func Set(list []Day) { keep(&given, list) }

// SetServer is the days the server's settings give.
func SetServer(list []Day) { keep(&settings, list) }

// Server is the days the server's settings give, in order.
func Server() []Day {
	out := []Day{}
	if m := settings.Load(); m != nil {
		for d, name := range *m {
			at, _ := time.Parse(time.DateOnly, d)
			out = append(out, Day{at, name})
		}
	}
	slices.SortFunc(out, func(a, b Day) int { return a.Day.Compare(b.Day) })
	return out
}

// Parse reads days as 2027-03-10, with commas or spaces between.
func Parse(list string) ([]Day, error) {
	var out []Day
	for _, f := range strings.FieldsFunc(list, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\t' }) {
		at, err := time.Parse(time.DateOnly, f)
		if err != nil {
			return nil, fmt.Errorf("a public holiday is a day like 2027-03-10, not %q", f)
		}
		out = append(out, Day{at, "Public holiday"})
	}
	return out, nil
}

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

func weekend(d time.Time) bool { return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday }

// Known is the holiday worked out for a date, or "": one with its own date,
// Easter's two, or the working day given for one that fell on a weekend.
func Known(d time.Time) string {
	if name := fixed[d.Format("01-02")]; name != "" {
		return name
	}
	switch e := easter(d.Year()); {
	case d.Equal(e.AddDate(0, 0, -2)):
		return "Good Friday"
	case d.Equal(e.AddDate(0, 0, 1)):
		return "Easter Monday"
	}
	if weekend(d) {
		return ""
	}
	for back := 1; back <= 3; back++ {
		h := d.AddDate(0, 0, -back)
		name := fixed[h.Format("01-02")]
		if name != "" && weekend(h) {
			return "Day off for " + name
		}
		if name == "" && !weekend(h) {
			break
		}
	}
	return ""
}

// On is the holiday on a date (midnight UTC), or "".
func On(d time.Time) string {
	if name := Known(d); name != "" {
		return name
	}
	for _, at := range []*atomic.Pointer[map[string]string]{&given, &settings} {
		if m := at.Load(); m != nil && (*m)[d.Format(time.DateOnly)] != "" {
			return (*m)[d.Format(time.DateOnly)]
		}
	}
	return ""
}

// Working reports whether banks and payment companies pay out on a date.
func Working(d time.Time) bool { return !weekend(d) && On(d) == "" }
