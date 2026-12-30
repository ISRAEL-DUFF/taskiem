package api

import "testing"

// A bank read in the chat under one name and code is found in a payment
// provider's list under its own: "Send 3k to Opay 9037583643" reads OPay
// Digital Services Limited (100004), which iswallet lists as "OPay",
// 999992, and was refused as a bank the wallet does not pay to.
func TestListedCode(t *testing.T) {
	iswallet := []bankItem{{Code: "035", Name: "Wema Bank"}, {Code: "999992", Name: "OPay"}, {Code: "999991", Name: "PalmPay"}, {Code: "50515", Name: "Moniepoint MFB"}}
	paystack := []bankItem{{Code: "058", Name: "Guaranty Trust Bank"}, {Code: "999992", Name: "OPay Digital Services Limited (OPay)"}}
	twice := []bankItem{{Code: "100004", Name: "Paycom"}, {Code: "999992", Name: "OPay"}}
	// Twice under the bank's own codes, neither the providers' 999992: its
	// first code, never refused.
	nip := []bankItem{{Code: "305", Name: "Paycom"}, {Code: "100004", Name: "OPay"}}
	for _, c := range []struct {
		name  string
		items []bankItem
		bank  string
		want  string
		found bool
	}{
		{"iswallet's OPay", iswallet, "OPay Digital Services Limited", "999992", true},
		{"as typed", iswallet, "Opay", "999992", true},
		{"iswallet's PalmPay", iswallet, "PalmPay Limited", "999991", true},
		{"iswallet's Moniepoint", iswallet, "Moniepoint Microfinance Bank", "50515", true},
		{"Paystack's OPay", paystack, "OPay Digital Services Limited", "999992", true},
		{"listed twice: the providers' code", twice, "OPay Digital Services Limited", "999992", true},
		{"listed twice by its own codes", nip, "OPay Digital Services Limited", "100004", true},
		{"not in the list", paystack, "PalmPay Limited", "", false},
		{"not a bank", iswallet, "Mama Bisi", "", false},
	} {
		got, ok := listedCode(c.items, c.bank)
		if got != c.want || ok != c.found {
			t.Errorf("%s: listedCode(%q) = %q, %v; want %q, %v", c.name, c.bank, got, ok, c.want, c.found)
		}
	}
}
