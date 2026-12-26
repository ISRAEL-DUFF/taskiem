package api

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/orders/read"
)

// What the customer receives with an order to confirm (docs/spec/
// mobile-app-look.md, "New order"): pickup, or delivery with where and its
// fee ("free" when none), the note; past WhatsApp's 24 hours, one line of
// at most customerTemplateMax, a long order short: its count and total.
func TestCustomerToConfirm(t *testing.T) {
	s := &Server{}
	b := draftBody{Draft: read.Draft{Lines: []read.Line{{ItemID: "a", Name: "Chapman", Quantity: 2, PriceKobo: 150000}, {Name: "Crate", Quantity: 1, PriceKobo: 50000, Own: true}},
		Fulfilment: "pickup", Note: "Friday"}}
	got := s.customerToConfirm(lang.EN, b, false)
	want := "Here is your order:\n2 × Chapman  ₦3,000\n1 × Crate  ₦500\nYou pick it up\nNote: Friday\nTotal  ₦3,500\n\nReply YES to confirm it, or tell us what to change."
	if got != want {
		t.Fatalf("pickup:\n%s", got)
	}
	b.Fulfilment, b.Address, b.Note = "delivery", "Bodija", ""
	if got := s.customerToConfirm(lang.EN, b, true); !strings.Contains(got, "\nDelivery to Bodija  free\n") {
		t.Fatalf("free delivery:\n%s", got)
	}
	b.DeliveryKobo = 250000
	if got := s.customerToConfirm(lang.EN, b, false); !strings.Contains(got, "\nDelivery to Bodija  ₦2,500\nTotal  ₦6,000") {
		t.Fatalf("delivery:\n%s", got)
	}
	// Thirty long lines: whole in the 24 hours, short past them.
	b.Lines = nil
	for range read.MaxLines {
		b.Lines = append(b.Lines, read.Line{ItemID: "a", Name: "Jollof rice cooler with extra chicken and plantain", Quantity: 1, PriceKobo: 3800000})
	}
	if got := s.customerToConfirm(lang.EN, b, false); !strings.Contains(got, "plantain") {
		t.Fatalf("in the 24 hours: %s", got)
	}
	short := s.customerToConfirm(lang.EN, b, true)
	if short != "Your order: 30 items, ₦1,142,500 in all.\n\nReply YES to confirm it, or tell us what to change." || utf8.RuneCountInString(templateLine(short)) > customerTemplateMax {
		t.Fatalf("short: %q", short)
	}
	b.Lines = b.Lines[:1]
	b.Lines[0].Name = strings.Repeat("Jollof ", 140)
	if got := s.customerToConfirm(lang.EN, b, true); !strings.HasPrefix(got, "Your order: 1 item, ₦40,500.") {
		t.Fatalf("one: %q", got)
	}
}

func TestCustomerNamed(t *testing.T) {
	v := customerChatView{Name: "Ngozi Bakery", Phone: "+2348035556666"}
	for q, want := range map[string]bool{"ngozi": true, "NGOZI bak": true, "bakery ngo": true, "5556666": true, "555": false, "tunde": false, "ngozi tunde": false} {
		if customerNamed(v, q) != want {
			t.Errorf("%q: %v", q, !want)
		}
	}
}
