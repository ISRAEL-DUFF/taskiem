package support

import (
	"testing"
	"time"
)

// Four support hours: across a night, over Sunday and public holidays, and from outside hours.
func TestDue(t *testing.T) {
	at := func(s string) time.Time {
		v, err := time.ParseInLocation("Mon 2006-01-02 15:04", s, lagos)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	for from, want := range map[string]string{
		"Mon 2027-01-11 09:00": "Mon 2027-01-11 13:00",
		"Mon 2027-01-11 14:00": "Mon 2027-01-11 18:00",
		"Mon 2027-01-11 16:30": "Tue 2027-01-12 10:30",
		"Mon 2027-01-11 03:00": "Mon 2027-01-11 12:00",
		"Mon 2027-01-11 22:00": "Tue 2027-01-12 12:00",
		"Sat 2027-01-09 17:00": "Mon 2027-01-11 11:00",
		"Sun 2027-01-10 12:00": "Mon 2027-01-11 12:00",
		"Sat 2027-01-09 18:00": "Mon 2027-01-11 12:00",
		// Christmas on a Friday, Boxing Day on a Saturday, and the Monday for it.
		"Thu 2026-12-24 16:00": "Tue 2026-12-29 10:00",
		"Fri 2026-12-25 09:00": "Tue 2026-12-29 12:00",
	} {
		if got := Due(at(from).UTC(), FirstReply); !got.Equal(at(want)) {
			t.Errorf("from %s: %s, not %s", from, got.Format("Mon 2006-01-02 15:04"), want)
		}
	}
}

func TestSubject(t *testing.T) {
	for in, want := range map[string]string{
		" My order  never came\nSince Monday":                                                      "My order never came",
		"I sent money to my supplier yesterday evening and the app still says it is being checked": "I sent money to my supplier yesterday evening and the app still says it is…",
	} {
		if got := Subject(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}
