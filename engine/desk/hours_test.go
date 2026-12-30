package desk

import (
	"testing"
	"time"
)

func TestWorkingTime(t *testing.T) {
	lagos, err := time.LoadLocation("Africa/Lagos")
	if err != nil {
		t.Fatal(err)
	}
	// Friday 18 December 2026, in Lagos.
	at := func(day, h, m int) time.Time { return time.Date(2026, 12, day, h, m, 0, 0, lagos) }
	for _, c := range []struct {
		name     string
		from, to time.Time
		want     time.Duration
	}{
		{"the same morning", at(18, 9, 0), at(18, 9, 25), 25 * time.Minute},
		{"across noon", at(18, 11, 30), at(18, 13, 50), 2*time.Hour + 20*time.Minute},
		{"came before eight, opened after", at(18, 6, 0), at(18, 8, 15), 15 * time.Minute},
		{"came and opened before eight", at(18, 5, 0), at(18, 7, 59), 0},
		{"came after eight in the evening, opened in the night", at(18, 20, 30), at(18, 23, 0), 0},
		{"came in the evening, opened at the end of the day", at(18, 19, 0), at(18, 21, 0), time.Hour},
		{"overnight", at(18, 19, 50), at(19, 8, 10), 20 * time.Minute},
		{"came in the night, opened next morning", at(18, 23, 0), at(19, 9, 0), time.Hour},
		// The desk works every day: a Saturday and Sunday count as days.
		{"over the weekend", at(18, 19, 0), at(21, 9, 0), time.Hour + 12*time.Hour + 12*time.Hour + time.Hour},
		{"a whole day", at(18, 0, 0), at(19, 0, 0), 12 * time.Hour},
		{"nothing", at(18, 10, 0), at(18, 10, 0), 0},
		{"backwards", at(18, 11, 0), at(18, 10, 0), 0},
		// Instants in another zone are the same instants.
		{"given in UTC", at(18, 19, 50).UTC(), at(19, 8, 10).UTC(), 20 * time.Minute},
	} {
		if got := WorkingTime(c.from, c.to, lagos); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
	// Another zone's working day: 07:00 UTC is 08:00 in Lagos.
	if got := WorkingTime(time.Date(2026, 12, 18, 6, 0, 0, 0, time.UTC), time.Date(2026, 12, 18, 7, 30, 0, 0, time.UTC), time.UTC); got != 0 {
		t.Errorf("UTC before eight: %v", got)
	}
	if got := WorkingTime(time.Date(2026, 12, 18, 6, 0, 0, 0, time.UTC), time.Date(2026, 12, 18, 7, 30, 0, 0, time.UTC), lagos); got != 30*time.Minute {
		t.Errorf("Lagos after eight: %v", got)
	}
}

func TestMedian(t *testing.T) {
	m := func(d ...time.Duration) *Median { return median(d) }
	if got := m(); got != nil {
		t.Fatalf("of nothing: %+v", got)
	}
	if got := m(10 * time.Minute); *got != (Median{10, 1}) {
		t.Errorf("one: %+v", got)
	}
	if got := m(30*time.Minute, 5*time.Minute, 90*time.Minute); *got != (Median{30, 3}) {
		t.Errorf("odd: %+v", got)
	}
	// Even: the mean of the two in the middle, to the minute.
	if got := m(40*time.Minute, 10*time.Minute, 21*time.Minute, 5*time.Hour); *got != (Median{31, 4}) {
		t.Errorf("even: %+v", got)
	}
	if got := m(29*time.Second, 31*time.Second); *got != (Median{1, 2}) {
		t.Errorf("seconds round to the minute: %+v", got)
	}
	// The times given are left as they were.
	in := []time.Duration{3, 1, 2}
	median(in)
	if in[0] != 3 {
		t.Error("median sorted what it was given")
	}
}
