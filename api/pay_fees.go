package api

import "strings"

// payFeeRange is a payments account's published transfer fee, lowest and
// highest, in kobo (the phone cleanup's P2, the founder's D3, 5 December
// 2026): when the account quotes no fee before paying, Confirm says
// "Fee: ₦10–₦50" from it, never that the fee shows after paying. The
// receipt shows the exact fee (fee_kobo).
type payFeeRange struct {
	Low, High int64
}

// payFees are the connectors' published bank-transfer fees, by connector.
// Check them against each provider's pricing page before a release that
// changes them; a connector not here gives no range (Confirm then says the
// fee is on the receipt).
//
//   - Paystack: ₦10 up to ₦5,000, ₦25 up to ₦50,000, ₦50 above.
//   - Flutterwave: ₦10.75, ₦26.88 and ₦53.75 at the same steps (VAT in).
var payFees = map[string]payFeeRange{
	"paystack":    {Low: 1000, High: 5000},
	"flutterwave": {Low: 1075, High: 5375},
}

// feeRangeOf is the fee range of the payments account on channel
// ("connector/connection"); nil when its connector publishes none.
func feeRangeOf(channel string) *payFeeRange {
	connector, _, _ := strings.Cut(channel, "/")
	if f, ok := payFees[connector]; ok {
		return &f
	}
	return nil
}
