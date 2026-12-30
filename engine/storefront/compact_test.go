package storefront_test

import (
	"testing"

	"github.com/israel-duff/taskiem/engine/storefront"
)

func TestCompactNaira(t *testing.T) {
	for _, c := range []struct {
		kobo int64
		want string
	}{
		{0, "₦0"},
		{95000, "₦950"},
		{350000, "₦3,500"},
		{350049, "₦3,500"},
		{999_999, "₦10k"},
		{1_200_000, "₦12k"},
		{9_500_000, "₦95k"},
		{41_240_000, "₦412k"},
		{99_940_000, "₦999k"},
		{99_950_000, "₦1M"},
		{118_000_000, "₦1.18M"},
		{118_400_000, "₦1.18M"},
		{1_250_000_000, "₦12.5M"},
		{31_000_000_000, "₦310M"},
		{99_960_000_000, "₦1B"},
		{120_000_000_000, "₦1.2B"},
		{-1_200_000, "-₦12k"},
		{-350000, "-₦3,500"},
	} {
		if got := storefront.CompactNaira(c.kobo); got != c.want {
			t.Errorf("CompactNaira(%d) = %q, want %q", c.kobo, got, c.want)
		}
	}
}
