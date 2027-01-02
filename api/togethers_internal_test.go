package api

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
)

// Everyone the same: whole naira each, the whole kept to the kobo, and
// nobody more than ₦1 over another (docs/spec/pay-together.md §12).
func TestTogetherSharesAddUp(t *testing.T) {
	units := make([]groupUnitRow, 256)
	for i := range units {
		units[i] = groupUnitRow{ID: uuid.New(), Label: "Flat", People: []uuid.UUID{uuid.New(), uuid.New()}}
	}
	for _, x := range []struct {
		n     int
		total int64
	}{{8, 42_000_00}, {7, 42_000_00}, {3, 10_000_00}, {2, 100_00 + 100}, {256, 50_000_00}, {256, 256_00}, {7, 999_999_999_00}} {
		got, err := togetherShares(nil, x.total, units[:x.n], true)
		if err != nil || len(got) != x.n {
			t.Fatalf("%d of %d: %d shares, %v", x.n, x.total, len(got), err)
		}
		var sum int64
		low, high := got[0].Amount, got[0].Amount
		for _, h := range got {
			sum += h.Amount
			low, high = min(low, h.Amount), max(high, h.Amount)
			if h.Amount%100 != 0 {
				t.Errorf("%d of %d: a share of %d kobo", x.n, x.total, h.Amount)
			}
		}
		if sum != x.total || high-low > 100 {
			t.Errorf("%d of %d: comes to %d, from %d to %d", x.n, x.total, sum, low, high)
		}
	}
	flat := func(i int, kobo int64) togetherAskedFrom {
		return togetherAskedFrom{UnitID: units[i].ID, AmountKobo: kobo}
	}
	// Some of them, and different amounts.
	if got, err := togetherShares([]togetherAskedFrom{flat(0, 0), flat(2, 0)}, 300_00, units[:3], true); err != nil || len(got) != 2 || got[1].Unit != units[2].ID || got[1].Amount != 150_00 {
		t.Errorf("two of three: %v %v", got, err)
	}
	if got, err := togetherShares([]togetherAskedFrom{flat(0, 100_00), flat(1, 200_00)}, 300_00, units[:3], true); err != nil || got[0].Amount != 100_00 || got[1].Amount != 200_00 {
		t.Errorf("different amounts: %v %v", got, err)
	}
	for name, x := range map[string]struct {
		total int64
		from  []togetherAskedFrom
	}{
		"one flat":            {10_000_00, []togetherAskedFrom{flat(0, 10_000_00)}},
		"less than each":      {1_00, nil},
		"twice":               {200_00, []togetherAskedFrom{flat(0, 100_00), flat(0, 100_00)}},
		"one over, one under": {200_00, []togetherAskedFrom{flat(0, 300_00), flat(1, -100_00)}},
		"short of it":         {200_00, []togetherAskedFrom{flat(0, 100_00), flat(1, 99_00)}},
		"kobo":                {200_00, []togetherAskedFrom{flat(0, 100_50), flat(1, 99_50)}},
		"a person":            {200_00, []togetherAskedFrom{{PersonID: units[0].People[0]}, flat(1, 0)}},
		"a flat not there":    {200_00, []togetherAskedFrom{flat(5, 0), flat(1, 0)}},
	} {
		if got, err := togetherShares(x.from, x.total, units[:2], true); err == nil {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// What is left goes back by the size of each share, to the kobo, however
// large.
func TestTogetherPartsAddUp(t *testing.T) {
	for _, x := range []struct {
		left    int64
		amounts []int64
		want    string
	}{
		{89_25, []int64{6_000_00, 6_000_00, 6_000_00}, "[2975 2975 2975]"},
		{1, []int64{5_00, 5_00}, "[1 0]"},
		{100, []int64{1_00, 3_00}, "[25 75]"},
		{0, []int64{1_00}, "[0]"},
		{400, []int64{1_00, 3_00}, "[100 300]"},
		{99_999_999_999, []int64{100_000_000_000, 100_000_000_000}, "[50000000000 49999999999]"},
	} {
		if got := fmt.Sprint(togetherPart(x.left, x.amounts)); got != x.want {
			t.Errorf("%d of %v: %s, want %s", x.left, x.amounts, got, x.want)
		}
	}
}

// Two must agree, of two flats: who asked and another, never who it goes to,
// and two others where it goes to who asked.
func TestTogetherWhoAgrees(t *testing.T) {
	a, b, c, d := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	f1, f2, f3 := uuid.New(), uuid.New(), uuid.New()
	say := func(p ...uuid.UUID) []togetherVote {
		var out []togetherVote
		for _, x := range p {
			out = append(out, togetherVote{Person: x, Yes: true})
		}
		return out
	}
	asker := togetherVoters{asker: &a, units: map[uuid.UUID][]uuid.UUID{b: {f2}, c: {f2}}}
	others := togetherVoters{units: map[uuid.UUID][]uuid.UUID{b: {f1}, c: {f1}, d: {f2}}}
	both := togetherVoters{units: map[uuid.UUID][]uuid.UUID{b: {f1, f3}, c: {f1}}}
	for name, x := range map[string]struct {
		v     togetherVoters
		votes []togetherVote
		want  int
	}{
		"nobody":                    {asker, nil, 2},
		"who asked":                 {asker, say(a), 1},
		"two others, not the asker": {asker, say(b, c), 1},
		"the asker and one":         {asker, say(a, b), 0},
		"a stranger":                {asker, say(a, d), 1},
		"a no":                      {asker, []togetherVote{{Person: a, Yes: true}, {Person: b}}, 1},
		"two of one flat":           {others, say(b, c), 1},
		"two of two flats":          {others, say(b, d), 0},
		"who it goes to":            {others, say(a, b), 1},
		"one with two flats":        {both, say(b, c), 0},
	} {
		if got := x.v.needed(x.votes); got != x.want {
			t.Errorf("%s: %d more, want %d", name, got, x.want)
		}
	}
	units := []groupUnitRow{{ID: f1, People: []uuid.UUID{a}}, {ID: f2, People: []uuid.UUID{b}}, {ID: f3}}
	all := []togetherShare{{Unit: f1}, {Unit: f2}, {Unit: f3}}
	for name, x := range map[string]struct {
		payee  *uuid.UUID
		shares []togetherShare
		ok     bool
	}{
		"to a bank":              {nil, all[:2], true},
		"to who asked, of three": {&a, all, true},
		"to who asked, of two":   {&a, all[:2], false},
		"to the other of two":    {&b, all[:2], false},
		"to another, of three":   {&b, all, true},
	} {
		if err := togetherCanAgree(a, x.payee, units, x.shares); (err == nil) != x.ok {
			t.Errorf("%s: %v", name, err)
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
