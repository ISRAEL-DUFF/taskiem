package support

import (
	"testing"
	"time"
)

// Four support hours: across a night, over Sunday, and from outside hours.
func TestDue(t *testing.T) {
	at := func(s string) time.Time {
		v, err := time.ParseInLocation("Mon 2006-01-02 15:04", s, lagos)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	for from, want := range map[string]string{
		"Mon 2026-12-28 09:00": "Mon 2026-12-28 13:00",
		"Mon 2026-12-28 14:00": "Mon 2026-12-28 18:00",
		"Mon 2026-12-28 16:30": "Tue 2026-12-29 10:30",
		"Mon 2026-12-28 03:00": "Mon 2026-12-28 12:00",
		"Mon 2026-12-28 22:00": "Tue 2026-12-29 12:00",
		"Sat 2026-12-26 17:00": "Mon 2026-12-28 11:00",
		"Sun 2026-12-27 12:00": "Mon 2026-12-28 12:00",
		"Sat 2026-12-26 18:00": "Mon 2026-12-28 12:00",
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
