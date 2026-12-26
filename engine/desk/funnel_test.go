package desk

import "testing"

// A step's counts and rates (ecommerce §10.5): orders of the visits, then
// §10.1's confirmation (of the answered) and success (of all that came).
// More orders than visits gives no "of visits, ordered".
func TestStepRates(t *testing.T) {
	s := Step{Visits: 40}
	for _, o := range []struct {
		state     string
		delivered bool
	}{{StateNew, false}, {StateCancelled, false}, {StateConfirmed, false}, {StateConfirmed, true}, {StateConfirmed, true}} {
		s.came(o.state, o.delivered)
	}
	s.finish()
	if s.Orders != 5 || s.Answered != 4 || s.Confirmed != 3 || s.Delivered != 2 || s.Over {
		t.Fatalf("counts %+v", s)
	}
	if *s.Rates.Ordered != 5.0/40 || *s.Rates.Confirmation != 0.75 || *s.Rates.Success != 0.4 {
		t.Fatalf("rates %v %v %v", *s.Rates.Ordered, *s.Rates.Confirmation, *s.Rates.Success)
	}

	over := Step{Visits: 2}
	for i := 0; i < 3; i++ {
		over.came(StateConfirmed, false)
	}
	over.finish()
	if !over.Over || over.Rates.Ordered != nil || *over.Rates.Confirmation != 1 {
		t.Fatalf("more orders than visits: %+v", over)
	}

	// Nothing to divide by: no rate, never 0%.
	none := Step{}
	none.finish()
	if none.Over || none.Rates.Ordered != nil || none.Rates.Confirmation != nil || none.Rates.Success != nil {
		t.Fatalf("nothing: %+v", none)
	}
	seen := Step{Visits: 9}
	seen.finish()
	if seen.Rates.Ordered == nil || *seen.Rates.Ordered != 0 || seen.Rates.Success != nil {
		t.Fatalf("visits and no order: %+v", seen.Rates)
	}
}
