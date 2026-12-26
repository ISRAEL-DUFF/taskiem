package api

import (
	"testing"

	"github.com/israel-duff/taskiem/engine/invoicing"
)

// An invoice in another currency than naira is never offered or paid from
// a wallet (customer invoices are in naira only today, 00197: a guard).
func TestYouPaysCurrency(t *testing.T) {
	x := invoicing.Invoice{Status: "sent", DueKobo: 100_000, Currency: "NGN"}
	if !invoiceWalletPayable(x) {
		t.Fatal("naira not offered")
	}
	x.Currency = "USD"
	if invoiceWalletPayable(x) {
		t.Fatal("dollars offered")
	}
	x.Currency, x.Status = "NGN", "paid"
	if invoiceWalletPayable(x) {
		t.Fatal("a paid invoice offered")
	}
	if !nameHas("Ada Obi", "ada") || !nameHas("Ada Obi", "ada obi") || nameHas("Ada Obi", "bola") || nameHas("Ada Obi", "a") {
		t.Fatal("names")
	}
	if (youPaysReq{}).given() != 0 || (youPaysReq{Order: &youPaysOrder{}, Share: &youPaysShare{}}).given() != 2 {
		t.Fatal("given")
	}
}
