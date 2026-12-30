package api_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/sender"
)

// Today's figures made right, over the API (docs/spec/
// reconciliation-plan.md, R0): a payout of our sales offered only where
// there are sales, money marked "POS settlement" before asked about once,
// a terminal named, and the summary counting the sales once.
func TestMoneySettlementsAPI(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	log := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test", MoneyLog: log,
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	viewer := addMember(t, w, owner, "vic", "viewer")
	tenant := tenantIDNamed(t, w, "Ada Foods")
	m := &matching.Matcher{Invoices: w.srv.Invoices, PII: w.env.Vault}
	line := func(ref string, kobo int64) string {
		t.Helper()
		at := time.Now()
		id, _, err := log.Record(ctx, tenant, moneylog.Entry{Direction: "in", Kind: "statement", Status: "settled", Channel: "statement/GTBank", Reference: ref,
			AmountKobo: &kobo, OccurredAt: &at, Description: "NIP", Source: "upload"})
		if err != nil {
			t.Fatal(err)
		}
		if err := m.Tick(ctx); err != nil {
			t.Fatal(err)
		}
		return id.String()
	}
	offers := func() bool {
		for _, r := range owner.must(200, "GET", "/v1/money/reasons", nil)["reasons"].([]any) {
			if r.(map[string]any)["reason"] == "settlement" {
				return true
			}
		}
		return false
	}

	// No sales in the log: not offered, refused with its code, and the
	// words stay other income.
	e := line("B-1", 4000000)
	if offers() {
		t.Error("a payout of our sales is offered with no sales")
	}
	if got := owner.must(409, "POST", "/v1/money/entries/"+e+"/explain", map[string]any{"reason": "settlement"}); got["code"] != "no_sales" {
		t.Errorf("with no sales: %v", got)
	}
	if got := owner.must(200, "POST", "/v1/money/entries/"+e+"/explain", map[string]any{"reason": "other", "words": "POS settlement"}); got["reason"] != "other" {
		t.Errorf("the only record of the sales: %v", got)
	}

	if _, err := log.RecordEvent(ctx, tenant, "prod", "moniepoint_pos", "shop", "pos.sale", map[string]any{"reference": "S-1", "amount_kobo": int64(5000000),
		"status": "approved", "terminal": "T-1", "method": "card", "occurred_at": time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)}); err != nil {
		t.Fatal(err)
	}
	if !offers() {
		t.Error("a payout of our sales is not offered")
	}
	if got := owner.must(409, "POST", "/v1/money/entries/"+line("B-2", 9000000)+"/explain", map[string]any{"reason": "settlement"}); got["code"] != "more_than_sales" {
		t.Errorf("more than the sales: %v", got)
	}

	// Asked about, answered, and not asked again.
	twice, _ := owner.must(200, "GET", "/v1/money/unmatched", nil)["counted_twice"].(map[string]any)
	if twice["count"] != float64(1) || twice["amount_kobo"] != float64(4000000) {
		t.Fatalf("counted twice: %v", twice)
	}
	viewer.must(403, "POST", "/v1/money/settlements/review", map[string]any{"payouts": true})
	owner.must(400, "POST", "/v1/money/settlements/review", map[string]any{})
	if got := owner.must(200, "POST", "/v1/money/settlements/review", map[string]any{"payouts": true}); got["changed"] != float64(1) {
		t.Errorf("answered: %v", got)
	}
	if got := owner.must(200, "GET", "/v1/money/unmatched", nil); got["counted_twice"] != nil {
		t.Errorf("asked again: %v", got["counted_twice"])
	}

	// The terminal named, its own total, and the sales counted once (with
	// the ₦90,000 nobody explained).
	viewer.must(403, "PUT", "/v1/money/terminals", map[string]any{"channel": "moniepoint_pos/shop", "terminal": "T-1", "name": "Counter 1"})
	owner.must(404, "PUT", "/v1/money/terminals", map[string]any{"channel": "moniepoint_pos/shop", "terminal": "T-9", "name": "Counter 9"})
	owner.must(200, "PUT", "/v1/money/terminals", map[string]any{"channel": "moniepoint_pos/shop", "terminal": "T-1", "name": " Counter  1 "})
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	sum := owner.must(200, "GET", "/v1/money/summary?from="+yesterday+"&to="+time.Now().AddDate(0, 0, 1).Format("2006-01-02"), nil)
	if sum["in_settled_kobo"] != float64(14000000) || sum["payouts_kobo"] != float64(4000000) {
		t.Errorf("summary: in %v, payouts %v", sum["in_settled_kobo"], sum["payouts_kobo"])
	}
	if l, _ := sum["terminals"].([]any); len(l) != 1 || l[0].(map[string]any)["name"] != "Counter 1" || l[0].(map[string]any)["sales_kobo"] != float64(5000000) {
		t.Errorf("terminals: %v", sum["terminals"])
	}
}
