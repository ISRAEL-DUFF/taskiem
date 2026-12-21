package api

import "testing"

// The one it is for may come right after the first word ("Recharge @israel
// 100 airtime MTN", the founder's); a payment in words is never airtime.
func TestReadAirtimeWhoFirst(t *testing.T) {
	for _, c := range []struct {
		text, to, network string
		kobo              int64
		data, ok          bool
	}{
		{"Recharge @israel 100 airtime MTN.", "@israel", "MTN", 10_000, false, true},
		{"recharge @israel 100 MTN airtime", "@israel", "MTN", 10_000, false, true},
		{"recharge 100 MTN to @israel", "@israel", "MTN", 10_000, false, true},
		{"top up @mum 500", "@mum", "", 50_000, false, true},
		{"buy @mum 1GB data", "@mum", "", 0, true, true},
		{"recharge 08031234567 200 airtime", "08031234567", "", 20_000, false, true},
		{"send @mum 5k", "", "", 0, false, false},
		{"send 2k to @israel", "", "", 0, false, false},
	} {
		a, ok := readAirtime(c.text)
		if ok != c.ok || ok && (a.To != c.to || a.Network != c.network || a.AmountKobo != c.kobo || a.Data != c.data) {
			t.Errorf("%q: %+v %v", c.text, a, ok)
		}
	}
}
