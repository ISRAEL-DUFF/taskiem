package riderstock

import (
	"testing"
	"time"
)

// Days left is the count over the pace of the last 14 days, rounded down;
// none without a pace.
func TestDaysLeft(t *testing.T) {
	for _, c := range []struct {
		count, delivered int64
		want             int // -1: absent
	}{
		{10, 0, -1},  // nothing delivered: no pace
		{10, 14, 10}, // one a day
		{10, 4, 35},  // 4 in 14 days: 35 days
		{5, 15, 4},   // 4.67 days: 4, never more than are left
		{1, 30, 0},   // under a day
		{0, 3, 0},    // none left
		{-2, 3, 0},   // a count gone below nothing is none
	} {
		got := DaysLeft(c.count, c.delivered)
		switch {
		case c.want < 0 && got != nil:
			t.Errorf("DaysLeft(%d, %d) = %d, want none", c.count, c.delivered, *got)
		case c.want >= 0 && (got == nil || *got != c.want):
			t.Errorf("DaysLeft(%d, %d) = %v, want %d", c.count, c.delivered, got, c.want)
		}
	}
}

// The window is the 14 whole Lagos days before today.
func TestWindow(t *testing.T) {
	lagos, _ := time.LoadLocation("Africa/Lagos")
	// 23:30 UTC on the 21st is 00:30 on the 22nd in Lagos.
	from, to := Window(time.Date(2026, 12, 21, 23, 30, 0, 0, time.UTC), lagos)
	if !to.Equal(time.Date(2026, 12, 22, 0, 0, 0, 0, lagos)) || !from.Equal(time.Date(2026, 12, 8, 0, 0, 0, 0, lagos)) {
		t.Fatalf("window %s to %s", from, to)
	}
}

func TestSortDays(t *testing.T) {
	d := func(n int) *int { return &n }
	list := []ItemDays{{Item: "C"}, {Item: "B", Days: d(9)}, {Item: "A"}, {Item: "D", Days: d(2)}, {Item: "A2", Days: d(9)}}
	sortDays(list, func(x ItemDays) (*int, string) { return x.Days, x.Item })
	var got string
	for _, x := range list {
		got += x.Item + " "
	}
	if got != "D A2 B A C " {
		t.Fatalf("order: %s", got)
	}
}
