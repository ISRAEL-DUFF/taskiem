package costs

import (
	"slices"
	"time"
)

// Row is what platform_usage holds of one thing on one day.
type Row struct {
	Day                      time.Time
	Kind, Item, Use, Country string
	Used
}

// Price is what a part of one thing costs from a day on.
type Price struct {
	Kind, Item, Country, Part string
	From                      time.Time
	Currency                  string
	Price                     float64
	By                        string
	At                        time.Time
}

// The parts a price can have: an AI model's four, and one for the rest.
var (
	AIParts   = []string{"input", "output", "cache_write", "cache_read"}
	OtherPart = []string{"unit"}
)

// Prices are every price ever given.
type Prices []Price

// On is the price of a part on a day: the newest that had begun, for its
// country, or else for any.
func (ps Prices) On(kind, item, country, part string, day time.Time) (Price, bool) {
	var best Price
	found := false
	for _, p := range ps {
		if p.Kind != kind || p.Item != item || p.Part != part || p.Country != country && p.Country != "" || p.From.After(day) {
			continue
		}
		own, bestOwn := p.Country == country, best.Country == country
		if !found || own && !bestOwn || own == bestOwn && p.From.After(best.From) {
			best, found = p, true
		}
	}
	return best, found
}

// naira is a price in naira on a day; false when it is in dollars and there
// is no rate for that day.
func (ps Prices) naira(p Price, day time.Time) (float64, bool) {
	if p.Currency == "NGN" || p.Price == 0 {
		return p.Price, true
	}
	r, ok := ps.On("rate", "USD", "", "unit", day)
	return p.Price * r.Price, ok
}

// Cost is what u of a thing came to on a day, in naira, as far as there
// are prices; whole is that there was one for all of it.
func (ps Prices) Cost(kind, item, country string, day time.Time, u Used) (naira float64, whole bool) {
	if kind == Telegram {
		return 0, true
	}
	parts, amounts, per := OtherPart, []int64{u.Units}, 1.0
	switch kind {
	case AI:
		parts, amounts, per = AIParts, []int64{u.Units, u.Output, u.CacheWrite, u.CacheRead}, 1e6
	case Speech:
		per = 60
	}
	whole = true
	for i, part := range parts {
		if amounts[i] == 0 {
			continue
		}
		p, ok := ps.On(kind, item, country, part, day)
		if ok {
			var each float64
			each, ok = ps.naira(p, day)
			naira += float64(amounts[i]) / per * each
		}
		whole = whole && ok
	}
	return naira, whole
}

// Changes are the days after from and before to on which a price of an AI
// model, or the rate, begins: between two of them, a day costs as any other.
func (ps Prices) Changes(from, to time.Time) []time.Time {
	var out []time.Time
	for _, p := range ps {
		if (p.Kind == AI || p.Kind == "rate") && p.From.After(from) && p.From.Before(to) && !slices.ContainsFunc(out, p.From.Equal) {
			out = append(out, p.From)
		}
	}
	slices.SortFunc(out, time.Time.Compare)
	return out
}
