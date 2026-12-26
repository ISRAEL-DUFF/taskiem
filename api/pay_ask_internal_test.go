package api

import "testing"

// The amount an answer says: its scale read with it, a count of something
// else never taken for money.
func TestPayAmountIn(t *testing.T) {
	for in, want := range map[string]int64{
		"500": 500, "2k": 2000, "5 k": 5000, "five hundred naira": 500, "make it seven hundred naira": 700,
		"2 million": 2_000_000, "1.5 million": 1_500_000, "5 thousand": 5000, "5 hundred": 500, "5 thousand 5 hundred": 5500,
		"2 hundred and 50 naira": 250, "2 hundred thousand": 200_000, "₦1,000": 1000, "two million": 2_000_000,
		"3 days": 0, "500 or 1000": 0, "08031234567": 0, "the usual": 0, "5 dollars": 0,
	} {
		k, ok := payAmountIn(in)
		if ok != (want > 0) || k != want*100 {
			t.Errorf("%q: %d %v, want ₦%d", in, k, ok, want)
		}
	}
}

// A recharge's number is a phone's, whatever is said after it; one that is
// not whole is still its number, to be asked for again.
func TestAirtimeNumber(t *testing.T) {
	for _, c := range []struct {
		in, to string
		amount int64
	}{
		{"buy MTN airtime for 08031234567 500", "08031234567", 50000},
		{"buy MTN airtime for 0803 123 4567 5 hundred naira", "0803 123 4567", 50000},
		{"buy 5 thousand airtime for 08031234567", "08031234567", 500000},
		{"recharge this 08031234567 with 200 airtime", "08031234567", 20000},
		{"buy MTN airtime for 0803123456", "0803123456", 0},
		{"buy 500 airtime for 080312345678", "080312345678", 50000},
		{"send 1k airtime to @ada", "@ada", 100000},
	} {
		if a, ok := readAirtime(c.in); !ok || a.To != c.to || a.AmountKobo != c.amount {
			t.Errorf("%q: %+v %v", c.in, a, ok)
		}
	}
	if a, ok := readAirtime("buy data for 08031234567 1GB"); !ok || !a.Data || a.Size != "1GB" {
		t.Errorf("data: %+v %v", a, ok)
	}
	if b, ok := readBillWords("buy electricity for meter 45012345678 5000"); !ok || b.To != "45012345678" || b.Kobo != 500000 {
		t.Errorf("meter: %+v %v", b, ok)
	}
	if p, ok := readPayWords("send 3k to 0123456784 9 Payment Service Bank"); !ok || p.AccountNumber != "0123456784" || p.BankName != nineBankName {
		t.Errorf("9PSB: %+v %v", p, ok)
	}
}
