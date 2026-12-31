package storefront

import (
	"testing"
	"time"
)

// What an order is for: a hire's things are not multiplied by its days, a
// space says how long, a booking its service and time, and a dish its
// choices.
func TestOrderWhat(t *testing.T) {
	at := time.Date(2027, 2, 13, 0, 0, 0, 0, Lagos)
	till := at.Add(48 * time.Hour)
	noon, two := at.Add(12*time.Hour), at.Add(14*time.Hour)
	for want, ord := range map[string]Order{
		"20 × Plastic chair, 2 days":          {Kind: "hire", StartsAt: &at, EndsAt: &till, Basket: []Line{{Name: "Plastic chair", Quantity: 40}}},
		"Hall, 2 days":                        {Kind: "space", StartsAt: &at, EndsAt: &till, Basket: []Line{{Name: "Hall", Quantity: 2, Unit: "day"}}},
		"Studio, " + When(noon) + " to 14:00": {Kind: "space", StartsAt: &noon, EndsAt: &two, Basket: []Line{{Name: "Studio", Quantity: 2, Unit: "hour"}}},
		"Haircut, " + When(noon):              {Kind: "booking", ServiceName: "Haircut", StartsAt: &noon, EndsAt: &two},
		"1 × Jollof rice (Large)":             {Kind: "order", Basket: []Line{{Name: "Jollof rice", Quantity: 1, Options: []LineOption{{Name: "Size", Choice: "Large"}}}}},
	} {
		if got := ord.What(); got != want {
			t.Errorf("What() = %q, want %q", got, want)
		}
	}
	crossing := Availability{}
	crossing.Days[2] = []Span{{Open: "09:00", Close: "13:00"}, {Open: "12:30", Close: "17:00"}}
	if crossing.Overlap() == "" {
		t.Error("periods that cross pass")
	}
	crossing.Days[2][1].Open = "13:00"
	if d := crossing.Overlap(); d != "" {
		t.Errorf("periods that meet are refused: %s", d)
	}
}
