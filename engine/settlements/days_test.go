package settlements

import (
	"testing"
	"time"
)

func TestWorkingDays(t *testing.T) {
	c, err := ParseCalendar("2027-03-10, 2027-03-11")
	if err != nil {
		t.Fatal(err)
	}
	for d, want := range map[string]bool{
		"2026-12-24": true,
		"2026-12-25": false, // Christmas, a Friday
		"2026-12-26": false, // Boxing Day, a Saturday
		"2026-12-28": false, // given for it
		"2026-12-29": true,
		"2027-01-01": false,
		"2027-01-04": true,  // New Year was a Friday: nothing to give
		"2027-03-10": false, // Eid, as the deployment says
		"2027-03-12": true,
		"2027-03-26": false, // Good Friday
		"2027-03-29": false, // Easter Monday
		"2027-05-03": false, // for Workers' Day, a Saturday
		"2026-10-01": false,
		"2027-07-10": false, // a Saturday
	} {
		day, _ := time.Parse(time.DateOnly, d)
		if got := c.working(day); got != want {
			t.Errorf("%s working %v", d, got)
		}
	}
	if _, err := ParseCalendar("10/03/2027"); err == nil {
		t.Error("a day in another form is taken")
	}
}

// A payout due on a day is late once a whole working day passed after it.
func TestLateBefore(t *testing.T) {
	var none *Calendar
	for now, want := range map[string]string{
		"2026-12-10T09:00:00Z": "2026-12-09", // Thursday: due Wednesday is not late, due Tuesday is
		"2026-12-14T09:00:00Z": "2026-12-11", // Monday: due Friday is not late
		"2026-12-13T09:00:00Z": "2026-12-11",
		"2026-12-29T09:00:00Z": "2026-12-24", // over Christmas
		"2026-12-10T23:30:00Z": "2026-12-10", // Friday already in Lagos
	} {
		at, _ := time.Parse(time.RFC3339, now)
		if got := none.LateBefore(at).Format(time.DateOnly); got != want {
			t.Errorf("at %s late before %s, want %s", now, got, want)
		}
	}
}
