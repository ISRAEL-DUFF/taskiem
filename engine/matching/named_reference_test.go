package matching

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/storefront"
)

func shopOrder(ref, customer string, kobo int64, placed time.Time) storefront.Order {
	o := storefront.Order{ID: uuid.New(), Reference: ref, Kind: "order", Status: "accepted", Payment: "none", TotalKobo: kobo, CreatedAt: placed}
	o.Customer.Name = customer
	return o
}

// A payment whose narration names another document's reference is not
// matched to this one by itself, however well the amount, the name and
// the day fit: it is suggested, below Auto, and says which reference the
// narration names. One that names this order, or no reference, scores as
// before.
func TestNarrationNamingAnotherReferenceIsHeldForAPerson(t *testing.T) {
	now := time.Now()
	other := shopOrder("AK-7QX4KD", "Ada", 6000000, now.Add(-2*time.Hour))
	if !other.Matchable() {
		t.Skip("the order is not matchable as built here")
	}
	s, ok := ScoreOrder(6000000, "ADA'S KITCHEN LTD", "P-9ZZ2MM order from Bayo Rice Mills", now, other)
	if !ok || s.Score >= Auto || !strings.Contains(strings.Join(s.Reasons, "; "), "P-9ZZ2MM") {
		t.Errorf("a narration naming P-9ZZ2MM, for AK-7QX4KD: suggested %v at %d (Auto is %d), %v", ok, s.Score, Auto, s.Reasons)
	}
	for name, narration := range map[string]string{"names this order": "payment for ak-7qx4kd", "names no reference": "ADA PAYMENT FT-23456789 NIP TRANSFER"} {
		if s, ok := ScoreOrder(6000000, "ADA'S KITCHEN LTD", narration, now, other); !ok || s.Score < Auto {
			t.Errorf("%s: suggested %v at %d, %v", name, ok, s.Score, s.Reasons)
		}
	}
}

// The same holds for a reference the business itself knows, whatever
// its shape: an invoice's number named in the narration holds every
// other candidate, and not the invoice or order it names.
func TestKnownReferenceNamedHoldsTheOthers(t *testing.T) {
	found := []Suggestion{{Number: "AK-7QX4KD", Score: 100}, {Number: "INV-0104", Score: 90}}
	holdOthers(found, namedOf("Payment inv/0104 thanks", []string{"INV-0104", "INV-0200", "AK-7QX4KD"}))
	if found[0].Score >= Auto || !strings.Contains(strings.Join(found[0].Reasons, "; "), "INV-0104") {
		t.Errorf("another order, with the narration naming INV-0104: %d %v", found[0].Score, found[0].Reasons)
	}
	if found[1].Score != 90 {
		t.Errorf("the invoice the narration names: %d", found[1].Score)
	}
}
