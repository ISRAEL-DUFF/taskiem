package holidays

import (
	"testing"
	"time"
)

func on(t *testing.T, d string) time.Time {
	t.Helper()
	at, err := time.Parse(time.DateOnly, d)
	if err != nil {
		t.Fatal(err)
	}
	return at
}

func TestWorkingDays(t *testing.T) {
	t.Cleanup(func() { Set(nil); SetServer(nil) })
	server, err := Parse("2027-03-10, 2027-03-11")
	if err != nil {
		t.Fatal(err)
	}
	SetServer(server)
	Set([]Day{{on(t, "2027-05-17"), "Eid al-Adha"}})
	for d, want := range map[string]string{
		"2026-12-25": "Christmas Day",
		"2026-12-26": "Boxing Day",
		"2026-12-28": "Day off for Boxing Day",
		"2027-01-01": "New Year’s Day",
		"2027-03-10": "Public holiday",
		"2027-03-26": "Good Friday",
		"2027-03-29": "Easter Monday",
		"2027-05-03": "Day off for Workers’ Day",
		"2027-05-17": "Eid al-Adha",
		"2026-10-01": "Independence Day",
		// Christmas and Boxing Day on a weekend: only the Monday is known.
		"2027-12-27": "Day off for Boxing Day",
	} {
		if got := On(on(t, d)); got != want {
			t.Errorf("%s is %q, want %q", d, got, want)
		}
		if Working(on(t, d)) {
			t.Errorf("%s is a working day", d)
		}
	}
	for d, want := range map[string]bool{"2026-12-24": true, "2026-12-29": true, "2027-01-04": true, "2027-03-12": true, "2027-07-10": false} {
		if got := Working(on(t, d)); got != want {
			t.Errorf("%s working %v", d, got)
		}
	}
	Set(nil)
	if !Working(on(t, "2027-05-17")) {
		t.Error("a day taken off the list is still a holiday")
	}
	if _, err := Parse("10/03/2027"); err == nil {
		t.Error("a day in another form is taken")
	}
}
