package api

import "testing"

// Review of VC1: a number said last is the phone, and the figure before it
// the amount ("recharge airtime 500 08031234567").
func TestAirtimeNumberSaidLast(t *testing.T) {
	for _, c := range []struct {
		in     string
		to     string
		amount int64
	}{
		{"recharge airtime 500 08031234567", "08031234567", 50000},
		{"buy MTN airtime 1000 08031234567", "08031234567", 100000},
		{"recharge 1k airtime 08031234567", "08031234567", 100000},
		{"recharge 2k airtime 0803 123 4567", "0803 123 4567", 200000},
		{"buy airtime 500 +2348031234567", "+2348031234567", 50000},
	} {
		a, ok := readAirtime(c.in)
		if !ok || a.To != c.to || a.AmountKobo != c.amount {
			t.Errorf("%q: %+v %v, want to %q, %d", c.in, a, ok, c.to, c.amount)
		}
	}
}
