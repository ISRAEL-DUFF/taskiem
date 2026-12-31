package api

import "testing"

// A PIN or code said aloud is left out of the words; a sum, a gate's code
// and goods called pins are not.
func TestVoiceNoPin(t *testing.T) {
	for said, want := range map[string]string{
		"my PIN is 4829": "my PIN is ••••",
		"Remember that my card pin na 4 8 2 9 abeg": "Remember that my card pin na •••• abeg",
		"my pin 4829":                                 "my pin ••••",
		"pay Bayo 5,000, my PIN is 4-8-2-9":           "pay Bayo 5,000, my PIN is ••••",
		"my pin is four eight two nine":               "my pin is ••••",
		"4829 is my PIN":                              "•••• is my PIN",
		"the OTP is 123456 and my BVN is 22345678901": "the OTP is •••• and my BVN is ••••",
		"change my PIN to 4829":                       "change my PIN to ••••",
		"my PIN is ••••":                              "my PIN is ••••",
	} {
		if got, hid := voiceNoPin(said); got != want || !hid {
			t.Errorf("%q: %q %v, want %q", said, got, hid, want)
		}
	}
	for _, said := range []string{"sold 4 recharge pins for 2000", "NIN slip 1500 paid", "sold BVN printing 2,500", "NIN printing is 2500 naira", "the gate PIN is 4829",
		"I forgot my PIN", "NIN is 2,500", "sold 3 bags of rice 4829", "airtime pin 5000", "bought pin for 2000"} {
		if got, hid := voiceNoPin(said); got != said || hid {
			t.Errorf("%q: %q %v, want it as said", said, got, hid)
		}
	}
}
