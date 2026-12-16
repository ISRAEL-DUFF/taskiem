package sales

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestAmountOf(t *testing.T) {
	for q, want := range map[string]int64{"24000": 2400000, "₦24,000": 2400000, "24,000.5": 2400050, "24000.05": 2400005, "n700": 70000} {
		if got, ok := amountOf(q); !ok || got != want {
			t.Errorf("%q: %d %v, want %d", q, got, ok, want)
		}
	}
	for _, q := range []string{"", "inv-0007", "12.345", "rice"} {
		if _, ok := amountOf(q); ok {
			t.Errorf("%q read as an amount", q)
		}
	}
}

// A sale's figures: an order invoiced after part of it was paid is both;
// a cancelled order leaves nothing owed; a voided invoice of no order is
// cancelled; the list's filter, search and pages.
func TestFigures(t *testing.T) {
	at := time.Date(2026, 12, 10, 21, 2, 0, 0, time.UTC)
	o := &Order{ID: uuid.New(), Reference: "P-F8N6E3", Status: "accepted", Lines: []Line{{Text: "1 × Phone case, black", AmountKobo: 120000}},
		TotalKobo: 140000, PaidKobo: 40000, DeliveryKobo: 20000, CreatedAt: at}
	inv := &Invoice{ID: uuid.New(), Number: "INV-0008", Status: "part_paid", TotalKobo: 100000, PaidKobo: 30000, CreatedAt: at.Add(time.Hour), OrderID: &o.ID,
		PaidBefore: 40000}
	gone := &Invoice{ID: uuid.New(), Number: "INV-0009", Status: "void", TotalKobo: 50000, CreatedAt: at.Add(2 * time.Hour)}
	off := &Order{ID: uuid.New(), Reference: "P-Z1R4D6", Status: "cancelled", Cancelled: true, TotalKobo: 45000, CreatedAt: at.Add(-time.Hour), Lines: []Line{{Text: "Cables 1m × 100"}}}
	voided := at
	gone.VoidedAt = &voided
	b := assemble([]*Order{o, off}, []*Invoice{inv, gone}, []Receipt{{ID: uuid.New(), Number: "RCT-2026-0042", InvoiceID: &inv.ID, AmountKobo: 30000}}, nil, nil)
	if len(b.Sales) != 3 {
		t.Fatalf("sales: %+v", b.Sales)
	}
	s := b.Sales[1]
	if s.ID != o.ID || s.AmountKobo != 140000 || s.PaidKobo != 70000 || s.LeftKobo != 70000 || s.State != PartPaid || s.Receipts != 1 ||
		strings.Join(s.References, " ") != "P-F8N6E3 INV-0008" || s.What != "1 × Phone case, black · delivery" {
		t.Fatalf("the invoiced order: %+v", s)
	}
	if b.Sales[0].State != Cancelled || b.Sales[2].State != Cancelled || b.Sales[2].LeftKobo != 0 {
		t.Fatalf("cancelled: %+v %+v", b.Sales[0], b.Sales[2])
	}
	if b.Totals.Sales != 1 || b.Totals.SoldKobo != 140000 || b.Totals.OwedKobo != 70000 || b.Totals.Receipts != 1 {
		t.Fatalf("totals: %+v", b.Totals)
	}
	for q, n := range map[string]int{"rct-2026-0042": 1, "cables": 1, "₦700": 1, "INV-0009": 1, "nothing": 0} {
		if got, _ := Find(b.Sales, "", q); len(got) != n {
			t.Errorf("q %q: %d, want %d", q, len(got), n)
		}
	}
	if got, _ := Find(b.Sales, FilterCancelled, ""); len(got) != 2 {
		t.Errorf("cancelled: %d", len(got))
	}
	if _, err := Find(b.Sales, "owing", ""); err == nil {
		t.Error("an unknown filter")
	}
	p1, next, err := Page(b.Sales, "", 2)
	if err != nil || len(p1) != 2 || next == "" {
		t.Fatalf("page 1: %d %q %v", len(p1), next, err)
	}
	p2, next, err := Page(b.Sales, next, 2)
	if err != nil || len(p2) != 1 || next != "" || p2[0].ID != b.Sales[2].ID {
		t.Fatalf("page 2: %d %q %v", len(p2), next, err)
	}
	if _, _, err := Page(b.Sales, "x", 2); err == nil {
		t.Error("a bad cursor")
	}
}

// Money that reached an order after it was invoiced counts as paid once,
// and never makes the sale more than it is; an order's invoice not sent
// yet leaves the order's own figures.
func TestFiguresAfterInvoicing(t *testing.T) {
	at := time.Date(2026, 12, 10, 21, 2, 0, 0, time.UTC)
	// ₦1,400, ₦400 paid on the order before its invoice (₦1,000), then
	// ₦200 more into the order's old number, and ₦300 on the invoice.
	o := &Order{ID: uuid.New(), Reference: "P-F8N6E3", Status: "accepted", TotalKobo: 140000, PaidKobo: 60000, CreatedAt: at}
	inv := &Invoice{ID: uuid.New(), Number: "INV-0008", Status: "part_paid", TotalKobo: 100000, PaidKobo: 30000, CreatedAt: at.Add(time.Hour), OrderID: &o.ID,
		PaidBefore: 40000}
	b := assemble([]*Order{o}, []*Invoice{inv}, nil, nil, nil)
	if s := b.Sales[0]; s.AmountKobo != 140000 || s.PaidKobo != 90000 || s.LeftKobo != 50000 || s.State != PartPaid {
		t.Fatalf("paid after invoicing: %+v", s)
	}
	// Invoiced with nothing paid before; the whole invoice and more came
	// (into the order too): paid, never more than it is.
	o2 := &Order{ID: uuid.New(), Reference: "P-K2", Status: "accepted", TotalKobo: 50000, PaidKobo: 10000, CreatedAt: at}
	inv2 := &Invoice{ID: uuid.New(), Number: "INV-0010", Status: "paid", TotalKobo: 50000, PaidKobo: 50000, CreatedAt: at.Add(time.Hour), OrderID: &o2.ID}
	b = assemble([]*Order{o2}, []*Invoice{inv2}, nil, nil, nil)
	if s := b.Sales[0]; s.AmountKobo != 50000 || s.LeftKobo != 0 || s.State != Paid {
		t.Fatalf("paid twice: %+v", s)
	}
	// Made and not sent: the order's figures, the invoice its own.
	o3 := &Order{ID: uuid.New(), Reference: "P-K3", Status: "accepted", TotalKobo: 50000, PaidKobo: 10000, CreatedAt: at}
	draft := &Invoice{ID: uuid.New(), Number: "INV-0011", Status: "draft", Draft: true, TotalKobo: 40000, CreatedAt: at.Add(time.Hour), OrderID: &o3.ID,
		PaidBefore: 10000}
	b = assemble([]*Order{o3}, []*Invoice{draft}, nil, nil, nil)
	if s := b.Sales[0]; s.Invoice == nil || !s.Invoice.Draft || s.AmountKobo != 50000 || s.PaidKobo != 10000 || s.LeftKobo != 40000 {
		t.Fatalf("not sent: %+v", s)
	}
}

func TestOrderPDF(t *testing.T) {
	out, err := OrderPDF(OrderPaper{Business: "Kola Supplies", For: "Vedhub", Reference: "P-H2K9W1", Status: "on_the_way", At: time.Now(),
		Lines: []Line{{Text: "20 × Phone case, black", AmountKobo: 2400000}}, TotalKobo: 2400000, PaidKobo: 1000000,
		Progress: []Progress{{Status: "received", At: time.Now()}, {Status: "accepted", At: time.Now()}}})
	if err != nil || !strings.HasPrefix(string(out), "%PDF") || strings.Count(string(out), "/Type /Page /Parent") != 1 {
		t.Fatalf("the order's PDF: %v %.20q", err, out)
	}
}

// A sale's steps are titled from the side reading it; the public orders
// page (no party) keeps the documents' names.
func TestWords(t *testing.T) {
	buyer := words{Where{Link: uuid.New(), Buyer: true, Party: "ismarty"}}
	seller := words{Where{Link: uuid.New(), Party: "Ada's Kitchen"}}
	person := words{Where{Person: uuid.New(), PersonChat: uuid.New(), Party: "Mama Put"}}
	plain := words{Where{}}
	for _, c := range [][2]string{
		{buyer.order("PO-0012"), "You ordered"},
		{buyer.invoice("INV-0001", false), "ismarty billed you"},
		{buyer.paid("RCT-2026-0031", 800000), "You paid ₦8,000"},
		{buyer.credit("CRN-0001", 50000), "ismarty credited you ₦500"},
		{buyer.invoiceVoided("INV-0001"), "ismarty voided their bill"},
		{buyer.receiptVoided("RCT-1"), "ismarty voided their receipt"},
		{buyer.label("bill"), "Their invoice"},
		{buyer.label("receipt"), "Their receipt"},
		{buyer.label("purchase"), "Purchase order"},
		{seller.order("P-H2K9W1"), "Ada's Kitchen ordered"},
		{seller.invoice("INV-0007", false), "You invoiced Ada's Kitchen"},
		{seller.invoice("INV-0007", true), "Invoice for Ada's Kitchen"},
		{seller.paid("RCT-1", 150000), "Ada's Kitchen paid ₦1,500"},
		{seller.paid("", 150000), "Ada's Kitchen paid ₦1,500"},
		{seller.credit("CRN-1", 20000), "You credited Ada's Kitchen ₦200"},
		{seller.invoiceVoided("INV-0007"), "You voided the invoice"},
		{seller.label("receipt"), "Receipt"},
		{person.order("P-1"), "You ordered"},
		{person.invoice("INV-1", false), "Mama Put invoiced you"},
		{person.paid("RCT-1", 100000), "You paid ₦1,000"},
		{plain.order("P-1"), "Order P-1"},
		{plain.invoice("INV-1", false), "Invoice INV-1"},
		{plain.paid("RCT-1", 1), "Paid · receipt RCT-1"},
		{plain.paid("", 1), "Paid"},
		{plain.credit("CRN-1", 1), "Credit note CRN-1"},
	} {
		if c[0] != c[1] {
			t.Errorf("got %q, want %q", c[0], c[1])
		}
	}
}
