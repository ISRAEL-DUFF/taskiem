package api

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/sales"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// An order's lines as an invoice's are cut by letters, never inside one:
// a name of many-byte letters stays valid text.
func TestOrderInvoiceLinesCutByLetters(t *testing.T) {
	name := strings.Repeat("Ọ̀", 150) // two runes, four bytes, each
	o := storefront.Order{Reference: "P-1", TotalKobo: 1000, Basket: []storefront.Line{{Name: name, Quantity: 1, LineKobo: 1000}}}
	lines := orderInvoiceLines(o)
	if len(lines) != 1 {
		t.Fatalf("lines: %+v", lines)
	}
	d := lines[0].Description
	if !utf8.ValidString(d) || utf8.RuneCountInString(d) != 200 {
		t.Fatalf("cut: valid %v, %d letters", utf8.ValidString(d), utf8.RuneCountInString(d))
	}
	if w := sales.StatusWords("ọ̀n_the_way"); !utf8.ValidString(w) {
		t.Fatalf("a status's words cut inside a letter: %q", w)
	}
}

// The approval's rules refusing the payer's vote leave it to them; any
// other failure is tried again (payNowVote).
func TestVoteRefused(t *testing.T) {
	for _, err := range []error{runtime.ErrNotAllowed, runtime.ErrAlreadyDecided, runtime.ErrApprovalClosed, runtime.ErrStepUpRequired,
		fmt.Errorf("approval %q needs role %q: %w", "approve_payment", "owner", runtime.ErrNotAllowed)} {
		if !voteRefused(err) {
			t.Errorf("%v: not a refusal", err)
		}
	}
	for _, err := range []error{errors.New("conn reset"), runtime.ErrNotFound, runtime.ErrTenantSuspended} {
		if voteRefused(err) {
			t.Errorf("%v: a refusal", err)
		}
	}
}

// A bill's bank fee quoted is kept ten minutes for its amount: the bill's
// page shows it without asking the provider again; another amount, or
// later, none.
func TestBillFeeKept(t *testing.T) {
	s := &Server{}
	tenant := uuid.New()
	b := links.Bill{ID: uuid.New(), DueKobo: 140000}
	if s.billFeeKept(tenant, b) != nil {
		t.Fatal("a fee kept before any was quoted")
	}
	s.billFees.Store(billFeeKey(tenant, b), billFeeQuote{kobo: 5375, at: time.Now()})
	if f := s.billFeeKept(tenant, b); f == nil || *f != 5375 {
		t.Fatalf("kept: %v", f)
	}
	if s.billFeeKept(tenant, links.Bill{ID: b.ID, DueKobo: 100000}) != nil {
		t.Fatal("kept for another amount")
	}
	s.billFees.Store(billFeeKey(tenant, b), billFeeQuote{kobo: 5375, at: time.Now().Add(-11 * time.Minute)})
	if s.billFeeKept(tenant, b) != nil {
		t.Fatal("kept past ten minutes")
	}
}
