package invoicing

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/pdf"
)

// An invoice's PDF prints who it is to, with their address (build plan
// H6, g-saved-addr), and its total.
func TestInvoicePDF(t *testing.T) {
	x := Invoice{Number: "INV-0042", Status: "sent", Kind: "invoice", TotalKobo: 25_000_000, DueKobo: 25_000_000, CreatedAt: time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC),
		Customer: Customer{Name: "Acme Ltd", Email: "ap@acme.ng", Address: "12 Marina Road, Lagos Island"},
		Lines:    []Line{{Description: "The October job", Quantity: 1, UnitKobo: 25_000_000}}}
	out, err := PDF("Ada Foods", x, time.Date(2026, 11, 24, 10, 0, 0, 0, time.UTC), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(out, []byte("%PDF-")) || !bytes.Contains(out, []byte("/Title (Invoice INV-0042)")) {
		t.Fatalf("not the invoice's PDF: %.80q", out)
	}
	reg, bld, err := pdf.Fonts()
	if err != nil {
		t.Fatal(err)
	}
	content := pageStream(t, out)
	drawn := func(s string, f *pdf.Font) bool {
		var hex strings.Builder
		for _, r := range s {
			fmt.Fprintf(&hex, "%04X", f.Glyph(r))
		}
		return strings.Contains(content, "<"+hex.String()+"> Tj")
	}
	if !drawn("12 Marina Road, Lagos Island", reg) || !drawn("Acme Ltd", bld) || !drawn("INV-0042", bld) {
		t.Errorf("the customer, their address or the number is not drawn")
	}
	// No address: nothing in its place.
	x.Customer.Address = ""
	if _, err := PDF("Ada Foods", x, time.Now(), nil); err != nil {
		t.Fatal(err)
	}
}

// A business with its own bank account and nothing else taking its
// invoices' payments prints the account under the total, and the number
// to put in the transfer's description; not on a paid invoice, nor
// without an account (docs/spec/invoice-bank-account.md).
func TestInvoicePDFBankAccount(t *testing.T) {
	x := Invoice{Number: "INV-0042", Status: "sent", Kind: "invoice", TotalKobo: 25_000_000, DueKobo: 25_000_000, CreatedAt: time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC),
		Customer: Customer{Name: "Acme Ltd"}, Lines: []Line{{Description: "The October job", Quantity: 1, UnitKobo: 25_000_000}}}
	bank := &BankAccount{BankName: "GTBank", AccountNumber: "0123456789", AccountName: "Ada Foods Ltd"}
	want := "Pay by bank transfer: GTBank 0123456789, Ada Foods Ltd. Put INV-0042 in the description."
	if got := bankLine(x, bank); got != want {
		t.Fatalf("bank line = %q, want %q", got, want)
	}
	reg, _, err := pdf.Fonts()
	if err != nil {
		t.Fatal(err)
	}
	drawn := func(out []byte, s string) bool {
		var hex strings.Builder
		for _, r := range s {
			fmt.Fprintf(&hex, "%04X", reg.Glyph(r))
		}
		return strings.Contains(pageStream(t, out), hex.String())
	}
	out, err := PDF("Ada Foods", x, time.Now(), bank)
	if err != nil {
		t.Fatal(err)
	}
	if !drawn(out, "Pay by bank transfer: GTBank 0123456789") || !drawn(out, "Put INV-0042") {
		t.Errorf("the bank account is not printed")
	}
	if out, err = PDF("Ada Foods", x, time.Now(), nil); err != nil {
		t.Fatal(err)
	} else if drawn(out, "Pay by bank transfer:") {
		t.Errorf("printed without an account")
	}
	x.Status, x.PaidKobo, x.DueKobo = "paid", x.TotalKobo, 0
	if bankLine(x, bank) != "" {
		t.Errorf("a paid invoice says to pay")
	}
}

// pageStream is the first page's content stream (object 4), unpacked.
func pageStream(t *testing.T, out []byte) string {
	t.Helper()
	start := bytes.Index(out, []byte("\n4 0 obj\n"))
	if start < 0 {
		t.Fatal("no page content")
	}
	rest := out[start:]
	i, j := bytes.Index(rest, []byte("stream\n")), bytes.Index(rest, []byte("\nendstream"))
	r, err := zlib.NewReader(bytes.NewReader(rest[i+len("stream\n") : j]))
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
