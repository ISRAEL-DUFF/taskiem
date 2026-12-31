// Package support is what people ask Taskiem for help with: a case, what is
// said in it, and when a first reply is due
// (docs/operator-console.md#support-cases).
package support

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/israel-duff/taskiem/engine/holidays"
)

// Taskiem's support hours: Monday to Saturday but public holidays, 8am to
// 6pm in Lagos, and a first reply within four of those hours.
const (
	opens      = 8
	closes     = 18
	FirstReply = 4 * time.Hour
)

// lagos is UTC+1 all year round: Nigeria keeps no summer time.
var lagos = time.FixedZone("Africa/Lagos", 3600)

// Due is when d of support hours have passed since t.
func Due(t time.Time, d time.Duration) time.Time {
	t = t.In(lagos)
	for {
		y, m, day := t.Date()
		from, to := time.Date(y, m, day, opens, 0, 0, 0, lagos), time.Date(y, m, day, closes, 0, 0, 0, lagos)
		if t.Before(from) {
			t = from
		}
		if left := to.Sub(t); t.Weekday() != time.Sunday && left > 0 && holidays.On(time.Date(y, m, day, 0, 0, 0, 0, time.UTC)) == "" {
			if d <= left {
				return t.Add(d)
			}
			d -= left
		}
		t = time.Date(y, m, day+1, 0, 0, 0, 0, lagos)
	}
}

// About is what a case can be about, as migration 02030 has it.
var About = []string{"orders", "money", "account", "messages", "workflows", "billing", "other"}

// Text is what someone wrote, tidied; an error when it is empty or longer
// than most.
func Text(s, what string, most int) (string, error) {
	s = strings.TrimSpace(strings.ToValidUTF8(strings.ReplaceAll(s, "\x00", ""), ""))
	if s == "" || utf8.RuneCountInString(s) > most {
		return "", fmt.Errorf("write %s, in at most %d characters", what, most)
	}
	return s, nil
}

// Subject is a case's name when nobody gave one: how its first message
// begins.
func Subject(body string) string {
	s, _, _ := strings.Cut(strings.TrimSpace(body), "\n")
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) <= 80 {
		return string(r)
	}
	cut := string(r[:80])
	if i := strings.LastIndexByte(cut, ' '); i > 40 {
		cut = cut[:i]
	}
	return cut + "…"
}
