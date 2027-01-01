package bizapps_test

import (
	"testing"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

func TestLends(t *testing.T) {
	for _, w := range []string{"Repay loan", "Borrow ₦50,000", "repay-loan", "You owe a debt of ₦2,000", "Credit limit", "Salary advance", "Overdraft"} {
		if !bizapps.Lends(w) {
			t.Errorf("%q is of lending", w)
		}
	}
	// Savings earn interest, and calendars are not lenders.
	for _, w := range []string{"Interest earned", "Save for rent", "Calendar", "Blend coffee", "Withdraw", "Repair my phone", "Pay in advance"} {
		if bizapps.Lends(w) {
			t.Errorf("%q is not of lending", w)
		}
	}
	if !(bizapps.Command{Name: "cash", About: "Money today, repay on Friday"}).Lends() || (bizapps.Command{Name: "ajo", About: "Save together"}).Lends() {
		t.Error("a command is told by all of its words")
	}
	owes := &bizapps.Answer{Type: "card", Title: "Your account", Pairs: []bizapps.Pair{{Label: "Loan", Value: "₦20,000"}}}
	if !owes.Lends() || (&bizapps.Answer{Type: "card", Title: "Saved", Buttons: []bizapps.Button{{Label: "Take a loan", Command: "loan"}}}).Lends() {
		t.Error("an answer is told by its own words, not by its buttons'")
	}
	if !(&bizapps.Answer{Type: "terms", Title: "Terms", Terms: &bizapps.Terms{Loan: &bizapps.Loan{}}}).Lends() {
		t.Error("a loan's terms")
	}
}

func TestHideNumbers(t *testing.T) {
	for in, want := range map[string]string{
		"GTBank 0123456789":            "GTBank ••6789",
		"Account 0123 456 789, Tolu":   "Account ••6789, Tolu",
		"Card 5399 8300 1234 5678":     "Card ••5678",
		"BVN 22212345678":              "BVN ••5678",
		"Call 08031234567":             "Call 08031234567",
		"Call +234 803 123 4567":       "Call +234 803 123 4567",
		"₦5,000,000,000 saved":         "₦5,000,000,000 saved",
		"₦5000000000 saved":            "₦5000000000 saved",
		"Order 20271":                  "Order 20271",
		"2027-01-31, 0123456789 again": "2027-01-31, ••6789 again",
	} {
		if got := bizapps.HideNumbers(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	a := &bizapps.Answer{Type: "card", Pairs: []bizapps.Pair{{Label: "To", Value: "0123456789"}}, State: &bizapps.State{Text: "0123456789"}, Rows: []bizapps.Row{{Title: "x", State: &bizapps.State{Text: "0123456789"}}}}
	b, ok := a.ForWhatsApp()
	if !ok || b.Pairs[0].Value != "••6789" || b.State.Text != "••6789" || b.Rows[0].State.Text != "••6789" {
		t.Errorf("hidden: %+v", b)
	}
	if a.Pairs[0].Value != "0123456789" || a.State.Text != "0123456789" || a.Rows[0].State.Text != "0123456789" {
		t.Error("the answer itself was changed")
	}
}

// A card with a loan beside other things keeps the others.
func TestForWhatsAppLeavesLoansOut(t *testing.T) {
	home := &bizapps.Answer{Type: "tiles", Title: "Gorro", Tiles: []bizapps.Tile{{Label: "Saved", Value: "₦45,000"}, {Label: "Loan", Value: "₦20,000"}}}
	if b, ok := home.ForWhatsApp(); !ok || len(b.Tiles) != 1 || b.Tiles[0].Label != "Saved" || len(home.Tiles) != 2 {
		t.Errorf("home: %v %+v", ok, b)
	}
	for _, a := range []*bizapps.Answer{{Type: "card", Title: "Your loan", Pairs: []bizapps.Pair{{Label: "Left", Value: "₦1"}}}, {Type: "card", Title: "Yours", Pairs: []bizapps.Pair{{Label: "Loan", Value: "₦1"}}}, {Type: "text", Text: "Repay by Friday"}} {
		if _, ok := a.ForWhatsApp(); ok {
			t.Errorf("%+v is a loan's", a)
		}
	}
}

func TestAsksNumber(t *testing.T) {
	if bizapps.AsksNumber([]whatsapp.Field{{Name: "amount", Title: "How much"}, {Name: "phone", Title: "Phone number"}}) != "" {
		t.Error("an amount and a phone number may be asked")
	}
	if bizapps.AsksNumber([]whatsapp.Field{{Name: "account_number", Title: "Your account"}}) == "" || bizapps.AsksNumber([]whatsapp.Field{{Name: "to", Title: "To", Description: "The NUBAN"}}) == "" {
		t.Error("an account number")
	}
}
