package links

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// A leave that no door made is for no order.
func TestALeaveNoDoorMadeIsForNoOrder(t *testing.T) {
	id := uuid.New()
	if (Leave{}).LeaveFor(nil, id) || (Leave{}).LeaveFor(nil, uuid.Nil) {
		t.Error("the zero leave accepts an order")
	}
	if (Leave{order: id}).LeaveFor(nil, id) {
		t.Error("a leave with no transaction accepts an order")
	}
}

// A refusal to accept with no person is a refusal for the order's state
// too, so every caller that answers those answers it in plain words.
func TestARefusalToAcceptAloneIsAStateRefusal(t *testing.T) {
	var err error = waits(Order{Reference: "P-7QX4KD"}, uuid.New(), WaitsOffer, "%s is an offer at the buyer's price", "P-7QX4KD")
	if !errors.Is(err, ErrWaits) || !errors.Is(err, ErrState) {
		t.Errorf("%v is not both", err)
	}
	if got, want := err.Error(), ErrState.Error()+": P-7QX4KD is an offer at the buyer's price; it waits for a person on the order's page"; got != want {
		t.Errorf("words: %q", got)
	}
}

// The change Taskiem makes is the order's own lines at the seller's
// prices; who made a change is kept, and told by its note before it was.
func TestWhoMadeAChange(t *testing.T) {
	for _, c := range []struct {
		by, note string
		system   bool
	}{{"system:link-orders", "Our prices", true}, {"user:" + uuid.NewString(), "Our prices", false}, {"", "Our prices", true}, {"", "We have 5 only", false}} {
		if got := (Order{ChangeBy: c.by, SellerNote: c.note}).ChangeBySystem(); got != c.system {
			t.Errorf("by %q, note %q: %v", c.by, c.note, got)
		}
	}
	lines := []OrderLine{{Quantity: 3, PriceKobo: 2000}}
	if !sameLines(lines, []OrderLine{{Quantity: 3, PriceKobo: 2000}}) || sameLines(lines, []OrderLine{{Quantity: 3, PriceKobo: 2500}}) || sameLines(lines, nil) {
		t.Error("sameLines")
	}
}
