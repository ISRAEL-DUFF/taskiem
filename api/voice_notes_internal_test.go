package api

import (
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// A date said in a note is the day it is about, the next one (voice.md
// §25.2); a number that is no date is none.
func TestVoiceNoteDates(t *testing.T) {
	said := time.Date(2026, 12, 10, 14, 0, 0, 0, storefront.Lagos) // a Thursday
	for words, want := range map[string]string{
		"we close early on the 24th":               "2026-12-24",
		"we close early on 24th":                   "2026-12-24",
		"deliver before the 5th":                   "2027-01-05",
		"rent is due on the 31st":                  "2026-12-31",
		"the auditor comes on 24 December":         "2026-12-24",
		"the auditor comes on the 24th of January": "2027-01-24",
		"January 3 is the wedding":                 "2027-01-03",
		"the gas man came on 2 December":           "2026-12-02",
		"she travels on 5 May":                     "2027-05-05",
		"today he asked for it on the 24th":        "2026-12-24",
		"the supplier comes on Friday":             "2026-12-11",
		"the supplier comes tomorrow":              "2026-12-11",
	} {
		if got := voiceAboutOn(words, said); got == nil || got.Format("2006-01-02") != want {
			t.Errorf("%q: %v, want %s", words, got, want)
		}
	}
	for _, words := range []string{"the 2nd freezer is bad", "3 may come late", "bring 24 plates", "it is on 24 plates", "the 40th customer", "30 February"} {
		if got := voiceAboutOn(words, said); got != nil {
			t.Errorf("%q: %v, want no day", words, got)
		}
	}
}
