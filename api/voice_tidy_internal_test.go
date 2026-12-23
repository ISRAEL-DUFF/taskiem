package api

import "testing"

func TestVoiceTidy(t *testing.T) {
	for in, want := range map[string]string{
		"um so I sold 2 bags of rice":   "I sold 2 bags of rice",
		"sold 2, uh, 3 bags of rice":    "sold 2, 3 bags of rice",
		"Um, uh, spent 5,000 on fuel":   "spent 5,000 on fuel",
		"sold rice, erm 2 bags":         "sold rice, 2 bags",
		"send 5k to Umma":               "send 5k to Umma",
		"sold 2 umbrellas and a hummer": "sold 2 umbrellas and a hummer",
		"spent 1.5 on soap":             "spent 1.5 on soap",
		"um":                            "um",
	} {
		if got := voiceTidy(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
