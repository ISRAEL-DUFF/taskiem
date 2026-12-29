package moneyreport

import "testing"

func TestPayeeWords(t *testing.T) {
	for in, want := range map[string]string{
		"ISRAEL DUFF SATURDAY":       "Israel Duff Saturday",
		"  MTN  NIGERIA LTD":         "MTN Nigeria Ltd",
		"ADEBAYO-WILLIAMS OLUWASEUN": "Adebayo-Williams Oluwaseun",
		"MAMA'S KITCHEN":             "Mama's Kitchen",
		"SEAN O'NEIL":                "Sean O'Neil",
		"ADA":                        "Ada",
		"Bayo Rice Mills":            "Bayo Rice Mills",
		"":                           "",
	} {
		if got := payeeWords(in, true); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	if got := payeeWords("DSTV", false); got != "DSTV" {
		t.Errorf("not a bank's name: %q", got)
	}
}
