package whatsapp

import "testing"

// A question of money says so where its box cannot show ₦, and once.
func TestInNaira(t *testing.T) {
	for label, want := range map[string]string{
		"How much":        "How much (₦)",
		"Amount (₦)":      "Amount (₦)",
		"Amount in naira": "Amount in naira",
		"Amount, NGN":     "Amount, NGN",
	} {
		if got := (Field{Naira: true}).InNaira(label); got != want {
			t.Errorf("%q is asked as %q, want %q", label, got, want)
		}
	}
	if got := (Field{}).InNaira("How many"); got != "How many" {
		t.Errorf("a number is asked as %q", got)
	}
}
