package understanding

import "testing"

// A figure inside a code is never money: an order's reference holding "N"
// then digits ("AD-C7N2NE") said no ₦2, so "give AD-C7N2NE to Musa" was
// read as about money and not understood.
func TestNoMoneyInCodes(t *testing.T) {
	for _, text := range []string{"pls give AD-C7N2NE to Musa", "give TK-PC49N9 to Musa", "mark AD-C2N869 delivered"} {
		for _, e := range Read(text, Options{}).All(KindAmount) {
			if e.Confidence >= 0.5 {
				t.Errorf("%q: amount %q", text, e.Text)
			}
		}
	}
	// Money is still money.
	for _, text := range []string{"send N45000 to Bayo", "pay ₦45,000", "send 20k to bayo", "N2,500 for transport"} {
		n := 0
		for _, e := range Read(text, Options{}).All(KindAmount) {
			if e.Confidence >= 0.5 {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%q: %d amounts", text, n)
		}
	}
}
