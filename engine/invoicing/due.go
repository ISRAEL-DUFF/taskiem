package invoicing

import (
	"strings"
	"time"
)

// When a debt or an invoice is due: its day (due_on, YYYY-MM-DD) and,
// when one was given, a time of that day (due_time, HH:MM, Lagos time);
// with none it is due by the end of the day. It is overdue from that
// moment. Reminders still count whole days from the day (days_overdue).

// lagosZone is Lagos time.
var lagosZone = func() *time.Location {
	l, err := time.LoadLocation("Africa/Lagos")
	if err != nil {
		return time.FixedZone("WAT", 3600)
	}
	return l
}()

// ValidDueTime is whether a time of day is written HH:MM.
func ValidDueTime(at string) bool {
	t, err := time.Parse("15:04", at)
	return err == nil && t.Format("15:04") == at
}

// ClockWords is a time of day (HH:MM) as people say it: "5:00 pm"; ""
// for none.
func ClockWords(at string) string {
	t, err := time.Parse("15:04", at)
	if err != nil {
		return ""
	}
	return strings.ToLower(t.Format("3:04 PM"))
}

// DueWords is when something is due in words, the day written as layout
// ("2 Jan 2006"): "25 Dec 2026, 5:00 pm", or the day alone with no time;
// "" with no day.
func DueWords(on, at, layout string) string {
	d, err := time.Parse(time.DateOnly, on)
	if err != nil {
		return ""
	}
	if c := ClockWords(at); c != "" {
		return d.Format(layout) + ", " + c
	}
	return d.Format(layout)
}

// DuePast is whether a due day, and time when there is one, is past.
func DuePast(on, at string, now time.Time) bool {
	d, err := time.ParseInLocation(time.DateOnly, on, lagosZone)
	if err != nil {
		return false
	}
	end := d.AddDate(0, 0, 1)
	if t, err := time.Parse("15:04", at); err == nil {
		end = time.Date(d.Year(), d.Month(), d.Day(), t.Hour(), t.Minute(), 0, 0, lagosZone)
	}
	return !now.Before(end)
}
