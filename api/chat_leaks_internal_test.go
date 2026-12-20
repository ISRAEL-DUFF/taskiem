package api

import (
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/leaks"
)

// One look's leaks: the three largest as cards, the rest one card with
// how many and their total; three or fewer, no such card.
func TestLeakCardsOf(t *testing.T) {
	var opened []leaks.Leak
	for _, k := range []int64{500, 9000, 100, 7000, 300, 2000} {
		opened = append(opened, leaks.Leak{ID: uuid.New(), Kind: "fee", AmountKobo: k, Status: "open"})
	}
	cards, more := leakCardsOf(opened)
	if len(cards) != 3 || cards[0].AmountKobo != 9000 || cards[1].AmountKobo != 7000 || cards[2].AmountKobo != 2000 {
		t.Fatalf("cards: %+v", cards)
	}
	if cards[0].Title != "₦90 more in fees than agreed" || cards[0].Status != "open" {
		t.Fatalf("card: %+v", cards[0])
	}
	if more == nil || more.More != 3 || more.AmountKobo != 900 || more.LeakID != uuid.Nil {
		t.Fatalf("more: %+v", more)
	}
	if cards, more := leakCardsOf(opened[:3]); len(cards) != 3 || more != nil {
		t.Fatalf("three: %+v %+v", cards, more)
	}
}

func TestLeakTitle(t *testing.T) {
	for kind, want := range map[string]string{
		"unmatched":  "₦25,000 came in with no invoice",
		"overdue":    "₦25,000 overdue",
		"duplicate":  "₦25,000 recorded twice",
		"overpaid":   "₦25,000 paid too much",
		"void_paid":  "₦25,000 paid for a void invoice",
		"fee":        "₦25,000 more in fees than agreed",
		"rider_owes": "₦25,000 a rider owes",
	} {
		if got := leakTitle(kind, 2500000); got != want {
			t.Errorf("%s: %q, want %q", kind, got, want)
		}
	}
}
