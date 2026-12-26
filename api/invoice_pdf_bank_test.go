package api_test

import (
	"bytes"
	"compress/zlib"
	"context"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/pdf"
)

// pdfNoRails take no invoice's payments: the business has no payments
// connection.
type pdfNoRails struct{}

func (pdfNoRails) Resolve(context.Context, uuid.UUID, string) (invoicing.Rail, error) {
	return invoicing.Rail{}, invoicing.ErrNoRail
}

func (pdfNoRails) Key(invoicing.Rail, string, effects.KeyInput) (string, error) {
	return "", invoicing.ErrNoRail
}

func (pdfNoRails) Call(context.Context, uuid.UUID, invoicing.Rail, string, map[string]any, effects.KeyInput) (map[string]any, error) {
	return nil, invoicing.ErrNoRail
}

// An invoice's PDF prints the business's own bank account, and the
// invoice's number to put in the transfer's description, while no payments
// connection takes its invoices (docs/spec/invoice-bank-account.md); not
// while one does, nor without an account.
func TestInvoicePDFBankAccount(t *testing.T) {
	w := newPay5World(t)
	inv := w.invoice(t, "+2348031150072", 450_000)
	x := w.owner.must(200, "GET", "/v1/invoices/"+inv, nil)
	number, _ := x["invoice"].(map[string]any)["number"].(string)
	if !strings.HasPrefix(number, "INV-") {
		t.Fatalf("the invoice: %v", x)
	}
	reg, _, err := pdf.Fonts()
	if err != nil {
		t.Fatal(err)
	}
	printed := func(s string) bool {
		t.Helper()
		st, hdr, body := w.owner.rawGet(t, "/v1/invoices/"+inv+"/pdf")
		if st != 200 || hdr.Get("Content-Type") != "application/pdf" {
			t.Fatalf("pdf: %d %s", st, body)
		}
		var hex strings.Builder
		for _, r := range s {
			fmt.Fprintf(&hex, "%04X", reg.Glyph(r))
		}
		return strings.Contains(firstPage(t, []byte(body)), hex.String())
	}
	line := "Pay by bank transfer: GTBank 0123456789"
	w.srv.Invoices.Rails = pdfNoRails{}
	if printed(line) {
		t.Error("printed before the business has an account")
	}
	if _, err := w.env.DB.Admin.Exec(context.Background(), `INSERT INTO business_bank_accounts (tenant_id, bank_name, account_number, account_name, set_by)
		VALUES ($1, 'GTBank', '0123456789', 'Ada Stores Limited', 'user:test')`, w.biz); err != nil {
		t.Fatal(err)
	}
	if !printed(line) || !printed("Put "+number) {
		t.Errorf("the account or %q is not printed", number)
	}
	// A payments connection takes the invoices: its own ways, not the account.
	w.srv.Invoices.Rails = w.rails
	if printed(line) {
		t.Error("printed while a payments connection takes the invoices")
	}
}

// firstPage is a PDF's first page's content stream (object 4), unpacked.
func firstPage(t *testing.T, out []byte) string {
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
