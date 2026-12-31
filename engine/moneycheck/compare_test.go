package moneycheck_test

import (
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/moneycheck"
)

func TestCompare(t *testing.T) {
	day := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	from, to := moneycheck.Day(day)
	noon := from.Add(12 * time.Hour)
	tx := func(dir string, kobo int64, at time.Time, more ...string) map[string]any {
		m := map[string]any{"direction": dir, "status": "confirmed", "amount": float64(kobo), "currency": "NGN", "occurred_at": at.Format(time.RFC3339)}
		for i := 0; i+1 < len(more); i += 2 {
			m[more[i]] = more[i+1]
		}
		return m
	}
	ours := func(in bool, kobo int64, at time.Time, refs ...string) moneycheck.Item {
		return moneycheck.Item{In: in, Kobo: kobo, At: at, Refs: refs, Sure: true}
	}
	fee := tx("in", 4_930_000, noon, "provider_reference", "r1")
	fee["fee_charged"], fee["amount_credited"] = float64(70_000), float64(4_930_000)
	pending := ours(false, 700, noon)
	pending.Sure = false
	for name, c := range map[string]struct {
		theirs []any
		ours   []moneycheck.Item
		want   []moneycheck.Difference
		byRef  bool
	}{
		"nothing":                       {nil, nil, nil, false},
		"by id, before the fee":         {[]any{fee}, []moneycheck.Item{ours(true, 5_000_000, noon, "r1")}, nil, false},
		"by amount":                     {[]any{tx("out", 500, noon)}, []moneycheck.Item{ours(false, 500, noon.Add(time.Minute))}, nil, false},
		"a fee nobody told":             {[]any{tx("out", 505_000, noon, "outflow_id", "o"), tx("out", 502_500, noon)}, []moneycheck.Item{ours(false, 500_000, noon, "o"), ours(false, 500_000, noon)}, nil, false},
		"too much for a fee":            {[]any{tx("out", 600_000, noon, "outflow_id", "o")}, []moneycheck.Item{ours(false, 500_000, noon, "o")}, []moneycheck.Difference{{What: "amount", Kobo: 600_000, Ours: 500_000, Ref: "o"}}, false},
		"over midnight":                 {[]any{tx("debit", 500, to.Add(-time.Minute))}, []moneycheck.Item{ours(false, 500, to.Add(time.Minute))}, nil, false},
		"not here":                      {[]any{tx("in", 500, noon, "provider_reference", "x")}, nil, []moneycheck.Difference{{What: "not_here", In: true, Kobo: 500, Ref: "x"}}, false},
		"not there":                     {nil, []moneycheck.Item{ours(false, 500, noon, "", "y")}, []moneycheck.Difference{{What: "not_there", Kobo: 500, Ref: "y"}}, false},
		"other amount":                  {[]any{tx("in", 600, noon, "provider_reference", "x")}, []moneycheck.Item{ours(true, 500, noon, "x")}, []moneycheck.Difference{{What: "amount", In: true, Kobo: 600, Ours: 500, Ref: "x"}}, false},
		"twice there, once here":        {[]any{tx("out", 500, noon), tx("out", 500, noon)}, []moneycheck.Item{ours(false, 500, noon)}, []moneycheck.Difference{{What: "not_here", Kobo: 500}}, false},
		"the day before":                {[]any{tx("in", 500, from.Add(-time.Hour))}, nil, nil, false},
		"failed, or a fee by itself":    {[]any{tx("out", 500, noon, "status", "failed"), tx("out", 50, noon, "type", "fee")}, nil, nil, false},
		"on its way at both":            {[]any{tx("out", 700, noon, "status", "pending")}, []moneycheck.Item{pending}, nil, false},
		"on its way at one":             {nil, []moneycheck.Item{pending}, nil, false},
		"went and came back":            {[]any{tx("out", 500, noon), tx("in", 500, noon.Add(time.Hour), "type", "reversal")}, nil, nil, false},
		"came back, and ours says gone": {[]any{tx("out", 500, noon), tx("in", 500, noon.Add(time.Hour), "type", "reversal", "txn_id", "z")}, []moneycheck.Item{ours(false, 500, noon)}, []moneycheck.Difference{{What: "not_here", In: true, Kobo: 500, Ref: "z"}}, false},
		"two missed are not one undone": {[]any{tx("out", 500, noon, "txn_id", "a"), tx("in", 500, noon.Add(time.Hour), "txn_id", "b")}, nil, []moneycheck.Difference{{What: "not_here", Kobo: 500, Ref: "a"}, {What: "not_here", In: true, Kobo: 500, Ref: "b"}}, false},
		"an amount alone pairs no plan": {[]any{tx("in", 500, noon, "reference", "a")}, []moneycheck.Item{ours(true, 500, noon.Add(time.Hour), "b")}, []moneycheck.Difference{{What: "not_here", In: true, Kobo: 500, Ref: "a"}, {What: "not_there", In: true, Kobo: 500, Ref: "b"}}, true},
	} {
		_, got := moneycheck.Compare(moneycheck.Wallet(c.theirs), c.ours, from, to, c.byRef)
		if len(got) != len(c.want) {
			t.Errorf("%s: %+v", name, got)
			continue
		}
		for i := range got {
			got[i].At = time.Time{}
			if got[i] != c.want[i] {
				t.Errorf("%s: %+v, want %+v", name, got[i], c.want[i])
			}
		}
	}
	sums, found := moneycheck.Compare(moneycheck.Wallet([]any{tx("in", 600, noon, "provider_reference", "x"), tx("out", 40, noon)}), []moneycheck.Item{ours(true, 500, noon, "x")}, from, to, false)
	if sums.TheirInKobo != 600 || sums.OurInKobo != 500 || sums.TheirOut != 1 || moneycheck.Off(found) != 140 {
		t.Errorf("sums %+v, off by %d", sums, moneycheck.Off(found))
	}
}
