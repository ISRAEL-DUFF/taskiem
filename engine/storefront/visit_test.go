package storefront

import "testing"

// A visit's services are priced together before its run (shopping plan
// F17): a price moved changes the total; one gone, the visit cannot go
// ahead.
func TestVisitRepriced(t *testing.T) {
	k := func(n int64) *int64 { return &n }
	sub := Submission{TotalKobo: 500000, Booking: &Booked{ServiceID: "7+8", ServiceName: "Haircut, then Braids",
		Parts: []BookedPart{{ServiceID: "7", ServiceName: "Haircut"}, {ServiceID: "8", ServiceName: "Braids"}}}}
	live := map[string]Item{"7": {ID: "7", PriceKobo: k(300000), Available: true}, "8": {ID: "8", PriceKobo: k(200000), Available: true}}
	if pc, changed := reprice(sub, live, ActionOptions{}, PackagesField{}); changed || pc.TotalKobo != 500000 {
		t.Fatalf("as sent: %+v %v", pc, changed)
	}
	live["8"] = Item{ID: "8", PriceKobo: k(250000), Available: true}
	if pc, changed := reprice(sub, live, ActionOptions{}, PackagesField{}); !changed || pc.TotalKobo != 550000 {
		t.Fatalf("a price moved: %+v %v", pc, changed)
	}
	delete(live, "8")
	if pc, changed := reprice(sub, live, ActionOptions{}, PackagesField{}); !changed || len(pc.Gone) != 1 || pc.Gone[0] != "Braids" {
		t.Fatalf("one gone: %+v %v", pc, changed)
	}
}
