package plain_test

import (
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/plain"
)

func TestUnmarked(t *testing.T) {
	for from, want := range map[string]string{
		"*Rivers Foods* ordered 3 bags, ₦84,000. Accept it.": "Rivers Foods ordered 3 bags, ₦84,000. Accept it.",
		"Order T1 from *Ada* and *Bola*.":                    "Order T1 from Ada and Bola.",
		"Musa: *_So_ sorry* ~not~ `T0081`":                   "Musa: So sorry not T0081",
		"**Paid** (*₦5,000*)":                                "Paid (₦5,000)",
		"```\nline\n``` done":                                "```\nline\n``` done",
		"```code``` done":                                    "code done",
		"*Rivers Foods and Sons Li…":                         "Rivers Foods and Sons Li…",
		// Not marks: sums, names with a line under, hidden numbers, lone signs.
		"2*3*4 and my_file_name":    "2*3*4 and my_file_name",
		"to ****1234 from ****5678": "to ****1234 from ****5678",
		"0803***4567":               "0803***4567",
		"*Terms apply":              "*Terms apply",
		"5* hotel, 4* hotel":        "5* hotel, 4* hotel",
		"~500 to ~600":              "~500 to ~600",
		"* rice\n* beans":           "* rice\n* beans",
		"*one\ntwo*":                "*one\ntwo*",
		"":                          "",
		"*Ọlá Ńkẹ́* àti *Ọ̀yọ́* wrote": "Ọlá Ńkẹ́ àti Ọ̀yọ́ wrote",
	} {
		if got := plain.Unmarked(from); got != want {
			t.Errorf("Unmarked(%q) = %q, want %q", from, got, want)
		}
	}
	// A text of only signs is quick, and ends.
	plain.Unmarked(strings.Repeat("*a ", 400) + strings.Repeat("*", 50))
}
