package api

import (
	"testing"
	"time"
)

// TestReadTermsAndDue: credit terms and when one debt is due, as said.
func TestReadTermsAndDue(t *testing.T) {
	for said, want := range map[string]creditTerms{
		"5 days": {Days: 5}, "credit terms 1 day by 5pm": {Days: 1, At: "17:00"}, "2 weeks, 5.30 pm": {Days: 14, At: "17:30"}, "same day": {},
		"credit terms the same day at 9:05 am.": {At: "09:05"}, "today 17:00": {At: "17:00"}, "0 days": {}, "a month before noon": {Days: 30, At: "12:00"}, "none": {None: true},
	} {
		if got, ok := readTerms(said); !ok || got != want {
			t.Errorf("%q: %+v %v, want %+v", said, got, ok, want)
		}
	}
	for _, said := range []string{"0", "366 days", "a", "1 by 5pm", "15pm", "5pm", "1 day by 25:00", "1 day by 13pm", "1 day by 5", "soon"} {
		if got, ok := readTerms(said); ok {
			t.Errorf("%q read as %+v", said, got)
		}
	}
	now := time.Date(2026, 12, 24, 12, 30, 0, 0, lagosTZ) // a Thursday
	for said, want := range map[string][3]string{
		"by 5pm today": {"", "2026-12-24", "17:00"}, "rice by 5pm tomorrow": {"rice", "2026-12-25", "17:00"}, "rice, due Friday": {"rice", "2026-12-25", ""},
		"rice by the bag by 30 Dec 9am.": {"rice by the bag", "2026-12-30", "09:00"}, "to pay in 3 days": {"", "2026-12-27", ""},
		"by midnight today": {"", "2026-12-24", ""}, "by midnight": {"", "2026-12-24", ""}, "due by noon": {"", "2026-12-25", "12:00"},
		"by 5pm":       {"", "2026-12-24", "17:00"},
		"rice by hand": {"rice by hand", "", ""}, "rice for Friday": {"rice for Friday", "", ""}, "": {},
	} {
		rest, on, at, ok := dueSaid(said, now)
		if got := [3]string{rest, on, at}; got != want || ok != (want[1] != "") {
			t.Errorf("%q: %v %v, want %v", said, got, ok, want)
		}
	}
	a, _ := chatActionByID("owe.add")
	for _, cmd := range []string{"Musa owes 12,000 by 5pm today", "Musa owes 12,000 for rice by 5pm today", "Musa owes 12,000 for rice", "Musa owes 12,000"} {
		if v := typedValues(a, cmd); v["who"] != "Musa" || a.Make(v) != cmd {
			t.Errorf("%q back as %v", cmd, v)
		}
	}
}
