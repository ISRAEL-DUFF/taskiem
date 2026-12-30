package api

import (
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// The day and time are taken out of the words, and what is left is what is
// to be done.
func TestWhenSaid(t *testing.T) {
	now := time.Date(2026, 12, 24, 10, 30, 0, 0, storefront.Lagos) // a Thursday
	for _, c := range []struct{ say, rest, when string }{
		{"to call Bisi tomorrow at 10", "to call Bisi", "2026-12-25 10:00"},
		{"tomorrow at 10 to call Bisi", "to call Bisi", "2026-12-25 10:00"},
		{"tomorrow to ask Ada what happened today", "to ask Ada what happened today", "2026-12-25 09:00"},
		{"on 30 December that my shop rent is due", "that my shop rent is due", "2026-12-30 09:00"},
		{"to pay the rent on the 3rd of January", "to pay the rent", "2027-01-03 09:00"},
		{"to pay the rent on the 2nd", "to pay the rent", "2027-01-02 09:00"},
		{"every morning to check stock", "to check stock", "every day at 08:00"},
		{"to check stock every Friday at 4", "to check stock", "every friday at 16:00"},
		{"every Monday morning to bank the cash", "to bank the cash", "every monday at 08:00"},
		{"in two hours to turn off the oven", "to turn off the oven", "2026-12-24 12:30"},
		{"in 30 minutes to turn off the oven", "to turn off the oven", "2026-12-24 11:00"},
		{"in half an hour to turn off the oven", "to turn off the oven", "2026-12-24 11:00"},
		{"to lock up tonight", "to lock up", "2026-12-24 20:00"},
		{"to sweep tomorrow by 8", "to sweep", "2026-12-25 08:00"},
		{"to open up on Friday morning by 7", "to open up", "2026-12-25 07:00"},
		{"to turn off the pump tomorrow night by 2", "to turn off the pump", "2026-12-26 02:00"},
		{"to turn off the pump tomorrow night by 9", "to turn off the pump", "2026-12-25 21:00"},
		{"next Saturday to pay the rent", "to pay the rent", "2027-01-02 09:00"},
		{"on Saturday to pay the rent", "to pay the rent", "2026-12-26 09:00"},
		{"to call her this evening", "to call her", "2026-12-24 18:00"},
		{"to call her at 8", "to call her", "2026-12-24 20:00"}, // eight is past
		{"to call her at 8 am", "to call her", "2026-12-25 08:00"},
		{"to call her at 3", "to call her", "2026-12-24 15:00"},
		{"to call her tomorrow evening at 7", "to call her", "2026-12-25 19:00"},
		{"to call her on Thursday", "to call her", "2026-12-31 09:00"},
		{"to call her on Thursday at 4pm", "to call her", "2026-12-24 16:00"},
		{"to call her next week", "to call her", "2026-12-28 09:00"},
		{"to call her at half past 4", "to call her", "2026-12-24 16:30"},
		{"sweep the shop before 8am", "sweep the shop", "2026-12-25 08:00"},
		{"sweep the shop by 2026-12-29 08:00", "sweep the shop", "2026-12-29 08:00"},
		{"sweep the shop by 2026-12-29 01:15", "sweep the shop", "2026-12-29 01:15"},
		// No time, and nothing taken.
		{"order 10 bags by 2", "order 10 bags by 2", ""},
		{"dry the garri in the sun", "dry the garri in the sun", ""},
		{"buy 5", "buy 5", ""},
		{"ask what may happen", "ask what may happen", ""},
	} {
		rest, w, ok := takeWhen(c.say, now, 9)
		if !ok || rest != c.rest || w.cmd() != c.when {
			t.Errorf("%q: %q, %q (%v)", c.say, rest, w.cmd(), ok)
		}
		// As a command has it, it is read as the same time.
		if c.when == "" {
			continue
		}
		if back, again, ok := takeWhen(c.when+" do it", now, 9); !ok || back != "do it" || again.cmd() != c.when {
			t.Errorf("%q read again: %q %q", c.when, back, again.cmd())
		}
	}
	if _, _, ok := takeWhen("to call her today at 9am", now, 9); ok {
		t.Error("a time that is over was taken")
	}
}
