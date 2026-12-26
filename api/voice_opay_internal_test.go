package api

import "testing"

func TestVoiceOPay(t *testing.T) {
	for in, want := range map[string]string{
		"send 2000 to 0123456789OP.":              "send 2000 to 0123456789 OPay.",
		"send 2000 to 012 345 6789, O.P":          "send 2000 to 012 345 6789 OPay",
		"send 2000 to 0123456789 oh pay for fuel": "send 2000 to 0123456789 OPay for fuel",
		// Not a bank: someone's name, a word, or no account number.
		"send 2000 to Ope":                    "send 2000 to Ope",
		"send 2000 to 0123456789 Ope Adebayo": "send 2000 to 0123456789 Ope Adebayo",
		"send 2000 to 0123456789. OK.":        "send 2000 to 0123456789. OK.",
		"call 0123456789 Ope":                 "call 0123456789 Ope",
	} {
		if got := voiceOPay(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
