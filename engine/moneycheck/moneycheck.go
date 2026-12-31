// Package moneycheck compares what a payment company says came into and went
// out of a wallet, or was paid, with what Taskiem recorded
// (docs/operator-console.md#records): it moves and changes nothing, and
// only says what one has and the other does not.
//
// The two are paired one to one: first by the company's own id where
// Taskiem kept it, then by amount, the nearest in time. Both sides are read
// a day further each way than the day checked, so a payment one of them puts
// a minute past midnight is no difference; only what was left over on the day
// itself is told.
package moneycheck

import (
	"cmp"
	"context"
	"encoding/json"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/moneylog"
)

// Lagos is where a day is a day.
var Lagos = time.FixedZone("WAT", 60*60)

// Day is the day's start and end.
func Day(day time.Time) (from, to time.Time) {
	from = time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, Lagos)
	return from, from.AddDate(0, 0, 1)
}

// Item is one movement, as one side has it.
type Item struct {
	In   bool
	Kobo int64
	// Also are the other amounts it may be known by, before or after a fee.
	Also []int64
	// Refs are the ids it may be known by.
	Refs []string
	At   time.Time
	// Sure is that it ended well; one on its way counts only when the other
	// side has it.
	Sure bool
	// Back is that the company calls it a payment sent back, and Undone one
	// that was: with the other half of the two, or alone, it is nothing.
	Back, Undone bool
}

func (x Item) amounts() []int64 { return append([]int64{x.Kobo}, x.Also...) }

// Same is that two sides may be speaking of one amount.
func (x Item) same(y Item) bool {
	return slices.ContainsFunc(x.amounts(), func(a int64) bool { return a > 0 && slices.Contains(y.amounts(), a) })
}

// maxFee is the most a bank takes for a payment out, with its duties: a
// company that counts it into the amount without saying so is not off.
const maxFee = 15_000

// fits is that two sides speak of one amount, sure when it is the same to
// the kobo.
func fits(theirs, ours Item) (ok, sure bool) {
	if theirs.same(ours) {
		return true, true
	}
	over := theirs.Kobo - ours.Kobo
	return !theirs.In && over > 0 && over <= maxFee, false
}

// What a difference is.
const (
	NotHere  = "not_here"  // the company has it, Taskiem does not
	NotThere = "not_there" // Taskiem has it, the company does not
	Amount   = "amount"    // both have it, for different amounts
)

// Difference is one thing that does not agree.
type Difference struct {
	What string `json:"what"`
	In   bool   `json:"in"`
	Kobo int64  `json:"kobo"`
	// Ours is Taskiem's amount, where both have one.
	Ours int64     `json:"ours,omitempty"`
	At   time.Time `json:"at"`
	// Ref is the company's id for it, or Taskiem's.
	Ref string `json:"ref,omitempty"`
	// Tenant is the business that paid, where the wallet does not say.
	Tenant *uuid.UUID `json:"tenant,omitempty"`
}

// Sums are what each side has on the day.
type Sums struct {
	TheirIn      int64 `json:"their_in"`
	TheirInKobo  int64 `json:"their_in_kobo"`
	TheirOut     int64 `json:"their_out"`
	TheirOutKobo int64 `json:"their_out_kobo"`
	OurIn        int64 `json:"our_in"`
	OurInKobo    int64 `json:"our_in_kobo"`
	OurOut       int64 `json:"our_out"`
	OurOutKobo   int64 `json:"our_out_kobo"`
}

// Compare pairs the two sides and says what is left of the time between
// from and to. byRef is that an id is always kept: an amount alone then
// pairs nothing (two businesses pay the same price for a plan).
func Compare(theirs, ours []Item, from, to time.Time, byRef bool) (Sums, []Difference) {
	var s Sums
	on := func(x Item) bool { return !x.At.Before(from) && x.At.Before(to) }
	for _, x := range theirs {
		if x.Sure && !x.Undone && on(x) {
			if x.In {
				s.TheirIn, s.TheirInKobo = s.TheirIn+1, s.TheirInKobo+x.Kobo
			} else {
				s.TheirOut, s.TheirOutKobo = s.TheirOut+1, s.TheirOutKobo+x.Kobo
			}
		}
	}
	for _, x := range ours {
		if x.Sure && on(x) {
			if x.In {
				s.OurIn, s.OurInKobo = s.OurIn+1, s.OurInKobo+x.Kobo
			} else {
				s.OurOut, s.OurOutKobo = s.OurOut+1, s.OurOutKobo+x.Kobo
			}
		}
	}

	found := []Difference{}
	usedT, usedO := make([]bool, len(theirs)), make([]bool, len(ours))
	pair := func(t, o int) { usedT[t], usedO[o] = true, true }
	known := map[string]int{}
	for o, x := range ours {
		for _, r := range x.Refs {
			if r != "" {
				known[r] = o
			}
		}
	}
	for t, x := range theirs {
		for _, r := range x.Refs {
			o, ok := known[r]
			if r == "" || !ok || usedO[o] || ours[o].In != x.In {
				continue
			}
			pair(t, o)
			if ok, _ := fits(x, ours[o]); !ok && x.Sure && ours[o].Sure && on(x) {
				found = append(found, Difference{What: Amount, In: x.In, Kobo: x.Kobo, Ours: ours[o].Kobo, At: x.At, Ref: r})
			}
			break
		}
	}
	// By amount, the same to the kobo before one with a fee in it, and the
	// nearest in time of all pairs first.
	type near struct {
		t, o int
		sure bool
		by   time.Duration
	}
	var pairs []near
	for t, x := range theirs {
		if usedT[t] || byRef {
			continue
		}
		for o, y := range ours {
			if ok, sure := fits(x, y); ok && !usedO[o] && x.In == y.In {
				pairs = append(pairs, near{t, o, sure, x.At.Sub(y.At).Abs()})
			}
		}
	}
	slices.SortStableFunc(pairs, func(a, b near) int {
		if a.sure != b.sure {
			if a.sure {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.by, b.by)
	})
	for _, p := range pairs {
		if !usedT[p.t] && !usedO[p.o] {
			pair(p.t, p.o)
		}
	}
	// What went and came back at the company (a payout that failed, a credit
	// taken back) is nothing, when Taskiem has neither. Only where the
	// company says so, or gives both one id: two payments of one amount that
	// Taskiem missed are two differences.
	shares := func(x, y Item) bool {
		return slices.ContainsFunc(x.Refs, func(r string) bool { return r != "" && slices.Contains(y.Refs, r) })
	}
	for t, x := range theirs {
		if usedT[t] || !x.Sure {
			continue
		}
		for b, y := range theirs {
			if !usedT[b] && b != t && y.Sure && y.In != x.In && x.same(y) && (x.Back || y.Back || x.Undone || y.Undone || shares(x, y)) {
				usedT[t], usedT[b] = true, true
				break
			}
		}
	}
	first := func(refs []string) string {
		for _, r := range refs {
			if r != "" {
				return r
			}
		}
		return ""
	}
	for t, x := range theirs {
		if !usedT[t] && x.Sure && !x.Undone && on(x) {
			found = append(found, Difference{What: NotHere, In: x.In, Kobo: x.Kobo, At: x.At, Ref: first(x.Refs)})
		}
	}
	for o, x := range ours {
		if !usedO[o] && x.Sure && on(x) {
			found = append(found, Difference{What: NotThere, In: x.In, Kobo: x.Kobo, At: x.At, Ref: first(x.Refs)})
		}
	}
	slices.SortStableFunc(found, func(a, b Difference) int { return a.At.Compare(b.At) })
	return s, found
}

// Off is what differences add up to: money, not a balance.
func Off(found []Difference) (kobo int64) {
	for _, d := range found {
		if d.What == Amount {
			kobo += max(d.Kobo-d.Ours, d.Ours-d.Kobo)
		} else {
			kobo += d.Kobo
		}
	}
	return kobo
}

// Wallet are the movements iswallet lists for a wallet (list_transactions):
// amounts whole kobo, times RFC 3339. One without an amount or a time, or
// that failed, is none; a fee listed by itself is not a movement either.
func Wallet(list []any) []Item {
	out := []Item{}
	for _, raw := range list {
		m, _ := raw.(map[string]any)
		str := func(k string) string { s, _ := m[k].(string); return strings.ToLower(strings.TrimSpace(s)) }
		amount := kobo(m["amount"])
		at, err := time.Parse(time.RFC3339, stringOf(m["occurred_at"]))
		if err != nil {
			at, err = time.Parse(time.RFC3339, stringOf(m["created_at"]))
		}
		if c := str("currency"); err != nil || amount == 0 || c != "" && c != "ngn" {
			continue
		}
		x := Item{Kobo: max(amount, -amount), At: at}
		switch d, k := str("direction"), str("type"); {
		case d == "in" || d == "credit":
			x.In = true
		case d == "out" || d == "debit":
		case k == "credit":
			x.In = true
		case k == "debit":
		default:
			continue
		}
		if strings.Contains(str("type"), "fee") {
			continue
		}
		switch str("status") {
		case "confirmed", "completed", "settled", "success", "successful", "posted", "":
			x.Sure = true
		case "reversed":
			x.Sure, x.Undone = true, true
		case "failed", "rejected", "cancelled":
			continue
		}
		for _, k := range []string{"type", "source_type"} {
			x.Back = x.Back || strings.Contains(str(k), "revers") || strings.Contains(str(k), "refund")
		}
		fee, charged, landed := kobo(m["fee"]), kobo(m["fee_charged"]), kobo(m["amount_credited"])
		if x.In {
			if landed > 0 {
				x.Kobo = landed
			}
			x.Also = []int64{amount, x.Kobo + charged, x.Kobo + fee}
		} else if fee > 0 {
			x.Also = []int64{x.Kobo + fee, x.Kobo - fee}
		}
		for _, k := range []string{"provider_reference", "txn_id", "outflow_id", "transfer_id", "bill_payment_id", "reference", "operation_id"} {
			if v := stringOf(m[k]); v != "" {
				x.Refs = append(x.Refs, v)
			}
		}
		out = append(out, x)
	}
	return out
}

func kobo(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int:
		return int64(x)
	case float64:
		return int64(math.Round(x))
	case json.Number:
		n, _ := x.Int64()
		return n
	}
	return 0
}

func stringOf(v any) string { s, _ := v.(string); return s }

// ReadOurs are what the wallet's own money log has between two times: a
// movement at its latest state, and none that failed or was taken back.
func ReadOurs(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, to time.Time) ([]Item, error) {
	rows, err := tx.Query(ctx, `SELECT m.direction = 'in', m.amount_kobo, COALESCE(m.fee_kobo, 0), COALESCE(m.reference, ''), COALESCE(m.credit_id, ''), m.at, m.status = 'settled'
		FROM (`+moneylog.WalletMovementsSQL+`) m WHERE m.amount_kobo > 0 AND m.at >= $3 AND m.at < $4`, tenant, moneylog.WalletChannel, from, to)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Item, error) {
		var x Item
		var fee int64
		var ref, credit string
		err := r.Scan(&x.In, &x.Kobo, &fee, &ref, &credit, &x.At, &x.Sure)
		x.Refs = []string{credit, strings.TrimPrefix(ref, "transfer:")}
		if fee > 0 {
			if x.In {
				x.Also = []int64{x.Kobo - fee, x.Kobo + fee}
			} else {
				x.Also = []int64{x.Kobo + fee}
			}
		}
		return x, err
	})
}
