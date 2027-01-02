package api

import (
	"testing"

	"github.com/google/uuid"
)

// Everyone the same: whole naira each, the whole kept to the kobo, and
// nobody more than ₦1 over another (docs/spec/pay-together.md §12).
func TestTogetherSharesAddUp(t *testing.T) {
	people := make([]uuid.UUID, 256)
	for i := range people {
		people[i] = uuid.New()
	}
	for _, x := range []struct {
		n     int
		total int64
	}{{8, 42_000_00}, {7, 42_000_00}, {3, 10_000_00}, {2, 100_00 + 100}, {256, 50_000_00}, {256, 256_00}, {7, 999_999_999_00}} {
		got, err := togetherShares(togetherAsk{TotalKobo: x.total}, people[:x.n])
		if err != nil || len(got) != x.n {
			t.Fatalf("%d of %d: %d shares, %v", x.n, x.total, len(got), err)
		}
		var sum int64
		low, high := got[0].AmountKobo, got[0].AmountKobo
		for _, h := range got {
			sum += h.AmountKobo
			low, high = min(low, h.AmountKobo), max(high, h.AmountKobo)
			if h.AmountKobo%100 != 0 {
				t.Errorf("%d of %d: a share of %d kobo", x.n, x.total, h.AmountKobo)
			}
		}
		if sum != x.total || high-low > 100 {
			t.Errorf("%d of %d: comes to %d, from %d to %d", x.n, x.total, sum, low, high)
		}
	}
	for name, in := range map[string]togetherAsk{
		"one person":          {TotalKobo: 10_000_00, Shares: []togetherAskedFrom{{people[0], 10_000_00}}},
		"less than each":      {TotalKobo: 1_00},
		"kobo":                {TotalKobo: 10_050},
		"twice":               {TotalKobo: 200_00, Shares: []togetherAskedFrom{{people[0], 100_00}, {people[0], 100_00}}},
		"one over, one under": {TotalKobo: 200_00, Shares: []togetherAskedFrom{{people[0], 300_00}, {people[1], -100_00}}},
	} {
		if got, err := togetherShares(in, people[:2]); err == nil {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// A group's name as banks can show it.
func TestTogetherNameFrom(t *testing.T) {
	for in, want := range map[string]string{"Unity House": "Unity House", " Unity  House 🏠 ": "Unity House", "Ọjọ́": "", "12A, Allen Ave.": "12A Allen Ave", "🏠": ""} {
		if got := togetherNameFrom(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
