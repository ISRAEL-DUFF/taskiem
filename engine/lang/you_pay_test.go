package lang

import "testing"

// The polite words of any language are let go before a payment's words, as a
// person writes them whatever language their chat is in.
func TestMatchYouPayPolite(t *testing.T) {
	for _, s := range []string{"pay order P3ZTYL", "abeg pay order P3ZTYL", "please pay order P3ZTYL"} {
		if _, arg, ok := MatchYouPay(s, []Tag{EN}); !ok || arg != "p3ztyl" {
			t.Errorf("%q: %q %v", s, arg, ok)
		}
	}
	if _, _, ok := MatchYouPay("abeg", []Tag{EN}); ok {
		t.Error("abeg alone pays")
	}
}
