package api

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/moneyreport"
)

// The statement's words and pages: the filters said, Taskiem's own keys
// never shown, a long statement over several pages. STATEMENT_PDF=path
// keeps the file to look at.
func TestMoneyStatementPDF(t *testing.T) {
	if w := statementFilterWords(moneyreport.Filter{Direction: "out", Status: "settled", Channel: "paystack/main", Matched: "no", Search: "bisi"}); w != `Money out only · Successful only · Account: Paystack (main) · Not matched only · Search: "bisi"` {
		t.Errorf("filter words %q", w)
	}
	if statementFilterWords(moneyreport.Filter{}) != "" || statementChannel("iswallet/taskiem") != "Taskiem wallet" || statementChannel("cash") != "Cash" {
		t.Error("words")
	}
	if statementRef("entered:abc") != "" || statementRef("P-1") != "P-1" {
		t.Error("references")
	}
	if statementNaira(-450000) != "-₦4,500" {
		t.Errorf("naira %q", statementNaira(-450000))
	}
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, lagosTZ)
	to := from.AddDate(0, 1, 0)
	var rows []moneyreport.Movement
	for i := range 90 {
		k := int64(150000 + i*1000)
		m := moneyreport.Movement{ID: uuid.New(), Kind: "payment", Direction: "in", AmountKobo: &k, Status: "settled", Channel: "iswallet/taskiem",
			Reference: "T" + strings.Repeat("1", 10), When: from.Add(time.Duration(i) * 7 * time.Hour), Towards: "invoice INV-0104"}
		if i%3 == 0 {
			m.Direction, m.Kind, m.Description, m.Vendor, m.Channel, m.Reference, m.Towards = "out", "expense", "Diesel for the generator at the back of the shop, and the oil", "Total", "cash", "entered:x", ""
		}
		if i%7 == 0 {
			m.Status = "pending"
		}
		rows = append(rows, m)
	}
	out, err := renderMoneyStatement("Ada’s Kitchen", nil, from, to, moneyreport.Filter{Channel: "iswallet/taskiem"},
		moneyreport.Totals{Count: 90, InSettled: 9_000_000, OutSettled: 3_000_000, InPending: 150000, FeesKobo: 4500}, rows, from.AddDate(0, 1, 2))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(out, []byte("%PDF-")) || bytes.Count(out, []byte("/Type /Page ")) < 3 {
		t.Errorf("a statement of 90 rows on %d pages", bytes.Count(out, []byte("/Type /Page ")))
	}
	if p := os.Getenv("STATEMENT_PDF"); p != "" {
		if err := os.WriteFile(p, out, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
