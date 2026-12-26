package api

import (
	"slices"
	"testing"
)

// With no payments provider's list, the banks offered by name are every
// bank a transfer can go to, small microfinance banks included, each once.
func TestBuiltInBanksAreTheFullList(t *testing.T) {
	list := builtInBanks()
	if len(list) < 500 {
		t.Fatalf("only %d banks offered by name", len(list))
	}
	names := make([]string, len(list))
	for i, b := range list {
		if b.Code != "" {
			t.Fatalf("%s carries a code (%s): a provider's codes are its own", b.Name, b.Code)
		}
		names[i] = b.Name
	}
	for _, want := range []string{"Guaranty Trust Bank", "Kuda Microfinance Bank", "OPay Digital Services Limited", "Flutterwave MFB"} {
		if !slices.Contains(names, want) {
			t.Errorf("%q is not offered", want)
		}
	}
	for _, gone := range []string{"Orokam Microfinance Bank Ltd", "Flutterwave Technology Solutions Limited"} {
		if slices.Contains(names, gone) {
			t.Errorf("%q is still offered", gone)
		}
	}
	seen := map[string]bool{}
	for _, n := range names {
		if seen[n] {
			t.Errorf("%q offered twice", n)
		}
		seen[n] = true
	}
}
