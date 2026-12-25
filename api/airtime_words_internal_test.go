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

// The one recharged said first ("recharge @ade N500 MTN airtime"), as
// people write it; a payment, a light bill and a TV plan stay theirs.
func TestAirtimePersonSaidFirst(t *testing.T) {
	for _, c := range []struct {
		in      string
		to      string
		amount  int64
		network string
		size    string
	}{
		{"recharge @ade N500 MTN airtime", "@ade", 50000, "MTN", ""},
		{"Recharge @ade 1k", "@ade", 100000, "", ""},
		{"recharge @ade with 500 airtel", "@ade", 50000, "Airtel", ""},
		{"top up @ade 1k mtn", "@ade", 100000, "MTN", ""},
		{"please recharge @ade's MTN line N500", "@ade", 50000, "MTN", ""},
		{"send @ade 500 airtime", "@ade", 50000, "", ""},
		{"buy @ade 1GB MTN data", "@ade", 0, "MTN", "1GB"},
		{"recharge 08031234567 500", "08031234567", 50000, "", ""},
		{"recharge 0803 123 4567 with 1,500 airtime", "0803 123 4567", 150000, "", ""},
		{"recharge @ade", "@ade", 0, "", ""},
		// As before: the one after "to" or "for" is the one recharged.
		{"recharge N500 MTN airtime to @ade", "@ade", 50000, "MTN", ""},
	} {
		a, ok := readAirtime(c.in)
		if !ok || a.To != c.to || a.AmountKobo != c.amount || a.Network != c.network || a.Size != c.size || a.Data != (c.size != "") {
			t.Errorf("%q: %+v %v, want %+v", c.in, a, ok, c)
		}
	}
	for _, in := range []string{
		"send @ade 5k for data", "send @ade 5k", "pay @ade 500 airtime", "recharge @shop light 5k", "recharge @home dstv 5k",
		"recharge 5k light for @shop", "buy @Dangote 20 bags of cement", "send @ade the airtime receipt", "recharge",
	} {
		if a, ok := readAirtime(in); ok {
			t.Errorf("%q read as airtime: %+v", in, a)
		}
	}
}
