package storefront

import (
	"math"
	"strconv"
)

// CompactNaira writes kobo short, for a line that has many figures (the
// morning briefing): ₦950 and ₦3,500 in full under ₦10,000, then ₦12k,
// ₦412k, ₦1.18M, ₦12.5M, ₦310M and ₦1.2B, to three figures at most.
// Below nothing it starts with a minus: -₦12k.
func CompactNaira(kobo int64) string {
	sign := ""
	if kobo < 0 {
		sign = "-"
		kobo = -kobo
	}
	n := math.Round(float64(kobo) / 100)
	switch {
	case n < 10_000:
		return sign + FormatNaira(int64(n)*100)
	case n < 999_500:
		return sign + "₦" + strconv.FormatInt(int64(math.Round(n/1e3)), 10) + "k"
	case n < 999_500_000:
		return sign + "₦" + threeFigures(n/1e6) + "M"
	default:
		return sign + "₦" + threeFigures(n/1e9) + "B"
	}
}

// threeFigures writes f (1 or more) to three figures, without trailing
// noughts: 1.18, 12.5, 310.
func threeFigures(f float64) string {
	places := 0
	switch {
	case f < 10:
		places = 2
	case f < 100:
		places = 1
	}
	return strconv.FormatFloat(math.Round(f*math.Pow(10, float64(places)))/math.Pow(10, float64(places)), 'f', -1, 64)
}
