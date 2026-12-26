package desk

import (
	"sort"
	"time"
)

// The desk's working day, in the business's time: orders pass on only in
// it (nobody is expected to open one at night), and the desk's times
// (ecommerce §10.2) count only it.
const (
	DayStarts = 8
	DayEnds   = 20
)

// WorkingTime is how much of the time from one instant to another falls
// in the desk's working day (DayStarts to DayEnds in loc, every day of the
// week): an order that came at 19:50 and was opened at 08:10 the next
// morning waited 20 minutes. Nothing when to is not after from.
func WorkingTime(from, to time.Time, loc *time.Location) time.Duration {
	if loc == nil {
		loc = time.UTC
	}
	if !to.After(from) {
		return 0
	}
	var in time.Duration
	y, m, d := from.In(loc).Date()
	for day := time.Date(y, m, d, 0, 0, 0, 0, loc); day.Before(to); day = time.Date(day.Year(), day.Month(), day.Day()+1, 0, 0, 0, 0, loc) {
		start := time.Date(day.Year(), day.Month(), day.Day(), DayStarts, 0, 0, 0, loc)
		end := time.Date(day.Year(), day.Month(), day.Day(), DayEnds, 0, 0, 0, loc)
		if start.Before(from) {
			start = from
		}
		if end.After(to) {
			end = to
		}
		if end.After(start) {
			in += end.Sub(start)
		}
	}
	return in
}

// Median is the middle of some times, in whole minutes, and how many
// times it is the middle of.
type Median struct {
	Minutes int `json:"minutes"`
	Of      int `json:"of"`
}

// median is the middle of the times (the mean of the two middle ones when
// there is an even number), to the nearest minute; nil with none.
func median(times []time.Duration) *Median {
	if len(times) == 0 {
		return nil
	}
	s := append([]time.Duration(nil), times...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	mid := s[len(s)/2]
	if len(s)%2 == 0 {
		mid = (s[len(s)/2-1] + mid) / 2
	}
	return &Median{Minutes: int(mid.Round(time.Minute) / time.Minute), Of: len(s)}
}
