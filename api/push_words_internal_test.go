package api

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/chatlinks"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/push"
)

// Every message an order between businesses is told with, drawn: no gap
// left unfilled, no double full stop, and one page to open.
func TestOrderPushWords(t *testing.T) {
	x := orderPush{from: "Rivers Foods", what: "₦84,000 · 3 Basket of tomatoes, 2 Bag of onions", amount: "₦84,000", by: "Friday, 9:00", short: "₦2,000", names: "Ada Obi",
		reference: "T0081", face: uuid.New(), link: "/trade-orders/T0081"}
	for words := range orderPushWords {
		for _, note := range []string{"", "The onions come tomorrow"} {
			x.note = note
			l, ok := orderLook("order.link."+words, x)
			if !ok || l.Title == "" || strings.ContainsAny(l.Title+l.Body, "{}") || strings.Contains(l.Body, "..") || len(l.Buttons) != 1 || l.Buttons[0].Link != x.link {
				t.Errorf("%s: %+v", words, l)
			}
		}
	}
	x.note, x.paysNow = "", true
	if l, _ := orderLook("order.link.ordered", x); l.Title != "New order from Rivers Foods" || l.Body != x.what+". They pay once you accept." ||
		l.Buttons[0].Label != "See order" || l.Who != "Rivers Foods" || l.Sign != push.SignOrder {
		t.Errorf("a new order: %+v", l)
	}
	if l, _ := orderLook("order.link.to_pay", x); l.Buttons[0].Label != "Pay" {
		t.Errorf("to pay: %+v", l)
	}
	if l, _ := orderLook("order.link.paid_seller", x); l.Title != "₦84,000 received" || l.Body != "From Rivers Foods, for order T0081" || l.Who != "Rivers Foods" {
		t.Errorf("paid: %+v", l)
	}
	if _, ok := orderLook("order.link.nothing", x); ok {
		t.Error("words nobody wrote")
	}
}

func TestBillPushWords(t *testing.T) {
	l := billLook(links.Mirror{Reference: "INV-0009", SupplierName: "Dangote Stores", AmountKobo: 12_000_000, DueOn: "2027-01-02", Supplier: uuid.New()})
	if l.Title != "Dangote Stores sent a bill" || l.Body != "₦120,000 · due Saturday, 2 January" || len(l.Buttons) != 2 ||
		l.Buttons[0] != (push.Button{Label: "Pay", Link: "/bills/INV-0009?pay=1"}) || l.Buttons[1] != (push.Button{Label: "See bill", Link: "/bills/INV-0009"}) {
		t.Errorf("a bill: %+v", l)
	}
	for in, want := range map[string]int64{`{"amount_kobo": 35000000}`: 35_000_000, `{"total_kobo": 100}`: 100, `{"amount_naira": 2500.5}`: 250_050, `{"amount": 5000}`: 0, `{"amount_kobo": "x"}`: 0, `[]`: 0} {
		if got := subjectKobo([]byte(in)); got != want {
			t.Errorf("%s: %d, want %d", in, got, want)
		}
	}
}

func TestMoneyPushWords(t *testing.T) {
	for in, want := range map[string]string{"CHIDI OKAFOR": "Chidi Okafor", "Chidi OKAFOR": "Chidi OKAFOR", "ADE'OLA  STORES-LTD": "Ade'Ola Stores-Ltd", "ỌLÁ ÀJÀYÍ": "Ọlá Àjàyí", "": "", "MTN": "Mtn"} {
		if got := namedNormally(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	kobo := int64(31_240_000)
	if p := moneyInWords(moneyInPush{amount: 4_500_000, payer: "CHIDI OKAFOR"}, &kobo); p.Title != "₦45,000 received" || p.Body != "From Chidi Okafor" || p.Look.More != "Balance ₦312,400" {
		t.Errorf("in: %+v", p)
	}
	if p := moneyInWords(moneyInPush{amount: 4_500_000, payer: "CHIDI OKAFOR"}, nil); p.Look.More != "" {
		t.Errorf("a balance nobody asked for: %+v", p)
	}
	why := "the bank is not answering"
	said := func(x payment) string { p := youPayPush(x); return p.Title + ": " + p.Body }
	pay := payment{ID: uuid.New(), Payee: "BOLA IGE", AmountKobo: 800_000, Status: "failed", Reason: &why}
	if got := said(pay); got != "₦8,000 was not sent: To Bola Ige. The bank is not answering. The money is still in your wallet." {
		t.Error(got)
	}
	if p := youPayPush(pay); p.Kind != "" || p.Look.Buttons[0].Label != "Try again" {
		t.Errorf("a payment that failed is always told: %+v", p)
	}
	pay.Status, pay.Reason = "reversed", nil
	if got := said(pay); got != "₦8,000 came back: To Bola Ige. It is in your wallet again." {
		t.Error(got)
	}
	pay.Status = "paid"
	if p := youPayPush(pay); said(pay) != "₦8,000 sent: To Bola Ige" || p.Kind != chatlinks.KindMoney || p.Look.Buttons[0].Label != "See receipt" {
		t.Errorf("sent: %+v", p)
	}
	pay.Status = "unknown"
	if got := said(pay); strings.Contains(got, "wallet") {
		t.Errorf("says where money is that nobody knows: %s", got)
	}
	for _, c := range [][3]string{{"Rivers Foods", "For order T0081", "From Rivers Foods, for order T0081"}, {"", "For order T0081", "For order T0081"}, {"Rivers Foods", "Into your Taskiem wallet", "From Rivers Foods"}} {
		if got := fromPayer(c[0], c[1]); got != c[2] {
			t.Error(got)
		}
	}
}
