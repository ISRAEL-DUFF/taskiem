package matching

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/invoicing"
)

// A statement line has a day and no time: money of the day an invoice was
// sent is offered for it, never matched by itself. So is a line whose
// description, not its reference, names the invoice.
func TestOfferReadsAStatement(t *testing.T) {
	sent := time.Date(2026, 12, 14, 9, 30, 0, 0, lagos)
	x := invoicing.Invoice{ID: uuid.New(), Number: "INV-0017", DueKobo: 2010000, SentAt: &sent, Customer: invoicing.Customer{Name: "Ada Obi"}}
	offer := func(e entry) (Suggestion, bool) {
		return e.offer(x.Number, func(reference string, when time.Time) (Suggestion, bool) {
			return Score(e.AmountKobo, e.Payer, reference, when, x)
		})
	}
	day := time.Date(2026, 12, 14, 0, 0, 0, 0, lagos)
	for name, when := range map[string]time.Time{"Lagos's midnight": day, "UTC's": time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)} {
		s, ok := offer(entry{Kind: "statement", When: when, AmountKobo: 2010000, Payer: "ADA OBI", Reference: "INV-0017"})
		if !ok || s.Score != Auto-1 {
			t.Errorf("%s: %v %+v", name, ok, s)
		}
	}
	// The day before it was sent, and a payment with a time before it: not.
	for name, e := range map[string]entry{
		"the day before":    {Kind: "statement", When: day.AddDate(0, 0, -1)},
		"with a time":       {Kind: "statement", When: day.Add(2 * time.Hour)},
		"not a statement's": {Kind: "payment", When: day},
	} {
		e.AmountKobo, e.Reference = 2010000, "INV-0017"
		if s, ok := offer(e); ok {
			t.Errorf("%s: %+v", name, s)
		}
	}
	// As before for the day after: strong enough to match by itself.
	if s, ok := offer(entry{Kind: "statement", When: day.AddDate(0, 0, 1), AmountKobo: 2010000, Reference: "INV-0017"}); !ok || s.Score < Auto {
		t.Errorf("the day after: %v %+v", ok, s)
	}
	// The number in the description.
	next := day.AddDate(0, 0, 1)
	s, ok := offer(entry{Kind: "statement", When: next, AmountKobo: 2010000, Reference: "S123", Description: "TRF/INV 0017/ADA OBI"})
	if !ok || s.Score != Auto-1 {
		t.Errorf("named in the description: %v %+v", ok, s)
	}
	plain, _ := offer(entry{Kind: "statement", When: next, AmountKobo: 2010000, Reference: "S123"})
	for _, d := range []string{"TRF INV-00170 ADA", "POS 0017"} {
		if s, _ := offer(entry{Kind: "statement", When: next, AmountKobo: 2010000, Reference: "S123", Description: d}); s.Score != plain.Score {
			t.Errorf("%q counts: %+v", d, s)
		}
	}
}

func TestOwedWords(t *testing.T) {
	if got := OwedWords("It could be for INV-0006 (it takes part payments)."); got != "It could be part of what a customer owes. Check who paid before you match it." {
		t.Error(got)
	}
	if same := "It could be for INV-0006 (the same amount is due)."; OwedWords(same) != same {
		t.Error(OwedWords(same))
	}
}
