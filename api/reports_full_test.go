package api_test

import (
	"context"
	"crypto/sha256"
	"testing"
)

// A page holds thirty open reports and takes no more. The ones it did
// not take are counted, and the operators' Reports say the page is full
// and how many were left out, so a queue filled on purpose is seen. The
// count starts again once the page has room and takes a report.
func TestAFullReportsQueueIsShownToOperators(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	op, a := enrolOperator(t, w, "operator@taskiem.test")
	owner := w.tenant(t, "Bisi Bags", "bisi@bags.test")
	owner.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "bisi-bags", "draft": map[string]any{"name": "Bisi Bags", "phone": "0803 123 4567"}})
	var sfID string
	if err := w.env.DB.Admin.QueryRow(ctx, `UPDATE storefronts SET status = 'published' WHERE slug = 'bisi-bags' RETURNING id::text`).Scan(&sfID); err != nil {
		t.Fatal(err)
	}
	pub := w.env.DB.PublicPool(t, 1)
	report := func(who int) bool {
		t.Helper()
		h := sha256.Sum256([]byte{byte(who), byte(who >> 8)})
		var ok bool
		if err := pub.QueryRow(ctx, `SELECT taskiem_public_report('storefront', $1, 'scam', '', NULL, $2)`, sfID, h[:]).Scan(&ok); err != nil {
			t.Fatalf("report from %d: %v", who, err)
		}
		return ok
	}
	for i := range 29 {
		if !report(i) {
			t.Fatalf("report %d was not taken", i)
		}
	}
	// Not full yet: nothing is said.
	got := op.must(200, "GET", "/v1/ops/reports", nil)
	if full := got["pages_at_cap"].([]any); len(full) != 0 {
		t.Fatalf("a page with 29 open reports: %v", full)
	}
	if !report(29) {
		t.Fatal("the thirtieth report was not taken")
	}
	for i := 100; i < 103; i++ {
		if report(i) {
			t.Fatalf("report %d was taken by a full page", i)
		}
	}
	got = op.must(200, "GET", "/v1/ops/reports", nil)
	full := got["pages_at_cap"].([]any)
	if len(full) != 1 {
		t.Fatalf("pages at their cap: %v", full)
	}
	page := full[0].(map[string]any)
	if page["site_id"] != sfID || page["business"] != "Bisi Bags" || page["slug"] != "bisi-bags" || page["open"] != float64(30) ||
		page["at_cap"] != true || page["dropped"] != float64(3) || page["last_dropped_at"] == nil {
		t.Fatalf("the full page: %v", page)
	}
	reports := got["reports"].([]any)
	first := reports[0].(map[string]any)
	if len(reports) != 30 || first["site_at_cap"] != true || first["dropped_on_site"] != float64(3) {
		t.Fatalf("a report of a full page: %v", first)
	}
	// The business does not read the count.
	var n int
	if err := w.env.DB.App.QueryRow(ctx, `SELECT count(*) FROM page_report_drops`).Scan(&n); err == nil && n != 0 {
		t.Errorf("with no business in scope the app role reads %d rows of the count", n)
	}
	// A person handles one; the next report is taken, and the count starts again.
	rid := first["id"].(string)
	op.must(200, "POST", "/v1/ops/reports/"+rid+"/dismiss", map[string]any{"step_up": op.stepUp(a, "ops.report.dismiss", rid)})
	page = op.must(200, "GET", "/v1/ops/reports", nil)["pages_at_cap"].([]any)[0].(map[string]any)
	if page["at_cap"] != false || page["open"] != float64(29) || page["dropped"] != float64(3) {
		t.Fatalf("after one was handled: %v; want it shown until a report is taken again", page)
	}
	if !report(200) {
		t.Fatal("a report was not taken by a page with room")
	}
	page = op.must(200, "GET", "/v1/ops/reports", nil)["pages_at_cap"].([]any)[0].(map[string]any)
	if page["at_cap"] != true || page["dropped"] != float64(0) {
		t.Fatalf("full again: %v", page)
	}
}
