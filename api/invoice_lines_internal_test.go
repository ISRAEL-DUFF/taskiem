package api

import (
	"reflect"
	"testing"

	"github.com/israel-duff/taskiem/engine/invoicing"
)

// VC3: lines said or typed in one invoice.
func TestParseInvoiceLines(t *testing.T) {
	for _, c := range []struct {
		in    string
		name  string
		lines []invoicing.Line
	}{
		{"invoice Bisi 2 cakes at 5,000 and delivery 1,500", "Bisi", []invoicing.Line{{Description: "Cakes", Quantity: 2, UnitKobo: 500000}, {Description: "Delivery", Quantity: 1, UnitKobo: 150000}}},
		{"invoice Bisi Ade 3 chairs 4,500 each, 1 table 20k", "Bisi Ade", []invoicing.Line{{Description: "Chairs", Quantity: 3, UnitKobo: 450000}, {Description: "Table", Quantity: 1, UnitKobo: 2000000}}},
		{"invoice Bisi 2 cakes at 5,000", "Bisi", []invoicing.Line{{Description: "Cakes", Quantity: 2, UnitKobo: 500000}}},
		{"invoice Bisi cake 5,000 and delivery 1,500", "Bisi", []invoicing.Line{{Description: "Cake", Quantity: 1, UnitKobo: 500000}, {Description: "Delivery", Quantity: 1, UnitKobo: 150000}}},
		{"invoice Bisi 2 cakes 10,000 and delivery 1,500", "Bisi", []invoicing.Line{{Description: "Cakes", Quantity: 2, UnitKobo: 500000}, {Description: "Delivery", Quantity: 1, UnitKobo: 150000}}},
	} {
		name, lines, ok := parseInvoiceLines(c.in)
		if !ok || name != c.name || !reflect.DeepEqual(lines, c.lines) {
			t.Errorf("%q: %q %+v %v", c.in, name, lines, ok)
		}
	}
	// One amount is not lines: parseInvoiceCommand's, as before.
	for _, in := range []string{"invoice Bisi 5,000 for cake", "invoice Bisi 5000", "invoice Ada 25,000 for 5 bags of rice", "invoices"} {
		if name, lines, ok := parseInvoiceLines(in); ok {
			t.Errorf("%q read as lines: %q %+v", in, name, lines)
		}
	}
}

func TestInvoiceLineNameKeepsLetters(t *testing.T) {
	for in, want := range map[string]string{"ẹ̀wà": "Ẹ̀wà", "cakes": "Cakes", "ọ̀gẹ̀dẹ̀": "Ọ̀gẹ̀dẹ̀"} {
		if got := invoiceLineName(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
