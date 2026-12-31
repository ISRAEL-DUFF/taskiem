package settlements

import (
	"testing"
	"time"
)

// A payout due on a day is late once a whole working day passed after it.
func TestLateBefore(t *testing.T) {
	for now, want := range map[string]string{
		"2026-12-10T09:00:00Z": "2026-12-09", // Thursday: due Wednesday is not late, due Tuesday is
		"2026-12-14T09:00:00Z": "2026-12-11", // Monday: due Friday is not late
		"2026-12-13T09:00:00Z": "2026-12-11",
		"2026-12-29T09:00:00Z": "2026-12-24", // over Christmas
		"2026-12-10T23:30:00Z": "2026-12-10", // Friday already in Lagos
	} {
		at, _ := time.Parse(time.RFC3339, now)
		if got := LateBefore(at).Format(time.DateOnly); got != want {
			t.Errorf("at %s late before %s, want %s", now, got, want)
		}
	}
}
