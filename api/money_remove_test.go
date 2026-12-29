package api_test

import (
	"context"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/matching"
)

// Money a person added by mistake is taken out: an expense with a slip of
// a zero, a line of a statement, or the whole statement; and the right one
// can be added after it. Money that counts for something, or that a person
// did not add on its own, stays.
func TestMoneyTakenOut(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	owner := w.tenant(t, "Ada's Kitchen", "ada@ada.test")
	viewer := addMember(t, w, owner, "vic", "viewer")
	log, tenant, ref, _ := orderToMatch(t, w, owner)
	m := &matching.Matcher{Invoices: w.srv.Invoices, Orders: w.srv.Orders, PII: w.env.Vault}
	now := time.Now()
	from, to := now.AddDate(0, 0, -20).Format("2006-01-02"), now.AddDate(0, 0, 1).Format("2006-01-02")
	money := func() (in, out float64) {
		t.Helper()
		if err := m.Tick(ctx); err != nil {
			t.Fatal(err)
		}
		x := owner.must(200, "GET", "/v1/money/entries?movements=true&from="+from+"&to="+to, nil)["totals"].(map[string]any)
		return x["in_settled_kobo"].(float64), x["out_settled_kobo"].(float64)
	}
	waiting := func() int { return len(owner.must(200, "GET", "/v1/money/unmatched", nil)["payments"].([]any)) }

	// An expense written with a zero too many.
	slip := owner.must(201, "POST", "/v1/money/entries", map[string]any{"kind": "expense", "amount_kobo": 12000000, "description": "Diesel"})["entry_id"].(string)
	if _, out := money(); out != 12000000 {
		t.Fatalf("out %v", out)
	}
	if d := owner.must(200, "GET", "/v1/money/entries/"+slip, nil); d["removable"] != true {
		t.Errorf("an expense written down: %v", d["removable"])
	}
	viewer.must(403, "POST", "/v1/money/entries/"+slip+"/remove", nil)
	owner.must(200, "POST", "/v1/money/entries/"+slip+"/remove", nil)
	if e := owner.must(409, "POST", "/v1/money/entries/"+slip+"/remove", nil); toJSON(e) == "" {
		t.Error("taken out twice")
	}
	if _, out := money(); out != 0 {
		t.Fatalf("taken out, out is %v", out)
	}
	if d := owner.must(200, "GET", "/v1/money/entries/"+slip, nil); d["removable"] != false || d["entry"].(map[string]any)["status"] != "reversed" {
		t.Errorf("after: %v", d)
	}

	// Cash in, said to be a loan: taken out with what was said of it.
	loan := owner.must(201, "POST", "/v1/money/entries", map[string]any{"kind": "cash", "direction": "in", "amount_kobo": 700000, "description": "From my brother"})["entry_id"].(string)
	money()
	if waiting() != 1 {
		t.Fatalf("waiting %d", waiting())
	}
	owner.must(200, "POST", "/v1/money/entries/"+loan+"/explain", map[string]any{"reason": "loan"})
	owner.must(200, "POST", "/v1/money/entries/"+loan+"/remove", nil)
	if in, _ := money(); in != 0 || waiting() != 0 {
		t.Fatalf("in %v, waiting %d", in, waiting())
	}

	// A statement read the wrong way round, then rightly: the lines that
	// were right the first time come back too.
	day := now.AddDate(0, 0, -3).Format("2006-01-02")
	csv := "date,description,amount,side\n" + day + ",TRF FROM ADA,5000,in\n" + day + ",DIESEL,3000,out\n" + day + ",TRF BOLA,3000,in\n"
	wrong := owner.must(200, "POST", "/v1/money/statements", map[string]any{"channel": "gtbank/current", "csv": csv})
	if wrong["added"] != 3.0 || wrong["in_lines"] != 3.0 || wrong["out_lines"] != 0.0 {
		t.Fatalf("uploaded %v", wrong)
	}
	if in, _ := money(); in != 1100000 || waiting() != 3 {
		t.Fatalf("in %v, waiting %d", in, waiting())
	}
	up := owner.must(200, "GET", "/v1/money/statements", nil)["statements"].([]any)
	if len(up) != 1 || up[0].(map[string]any)["id"] != wrong["upload_id"] || up[0].(map[string]any)["lines"] != 3.0 {
		t.Fatalf("uploads %v", up)
	}
	viewer.must(403, "POST", "/v1/money/statements/"+wrong["upload_id"].(string)+"/remove", nil)
	if x := owner.must(200, "POST", "/v1/money/statements/"+wrong["upload_id"].(string)+"/remove", nil); x["taken_out"] != 3.0 || x["kept"] != 0.0 {
		t.Fatalf("taken out %v", x)
	}
	if in, _ := money(); in != 0 || waiting() != 0 {
		t.Fatalf("in %v, waiting %d", in, waiting())
	}
	right := owner.must(200, "POST", "/v1/money/statements", map[string]any{"channel": "gtbank/current",
		"csv": "date,description,amount,side\n" + day + ",TRF FROM ADA,5000,CR\n" + day + ",DIESEL,3000,DR\n" + day + ",TRF BOLA,3000,CR\n"})
	if right["added"] != 3.0 || right["skipped"] != 0.0 || right["in_lines"] != 2.0 || right["out_lines"] != 1.0 {
		t.Fatalf("again, rightly: %v", right)
	}
	if in, out := money(); in != 800000 || out != 300000 || waiting() != 2 {
		t.Fatalf("in %v, out %v, waiting %d", in, out, waiting())
	}
	if x := owner.must(200, "POST", "/v1/money/statements", map[string]any{"channel": "gtbank/current",
		"csv": "date,description,amount,side\n" + day + ",TRF FROM ADA,5000,CR\n"}); x["added"] != 0.0 || x["skipped"] != 1.0 {
		t.Fatalf("the same line once more: %v", x)
	}

	// A line matched to an order stays; the rest of its upload goes.
	var bola string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id::text FROM money_entries WHERE tenant_id = $1 AND upload_id = $2 AND description = 'TRF BOLA'`, tenant, right["upload_id"]).Scan(&bola); err != nil {
		t.Fatal(err)
	}
	owner.must(200, "POST", "/v1/money/entries/"+bola+"/match", map[string]any{"order": ref})
	owner.must(409, "POST", "/v1/money/entries/"+bola+"/remove", nil)
	if x := owner.must(200, "POST", "/v1/money/statements/"+right["upload_id"].(string)+"/remove", nil); x["taken_out"] != 2.0 || x["kept"] != 1.0 {
		t.Fatalf("taken out with one matched: %v", x)
	}
	if in, out := money(); in != 300000 || out != 0 {
		t.Fatalf("in %v, out %v", in, out)
	}

	// Money the payment company reported stays.
	if _, err := log.RecordEvent(ctx, tenant, "prod", "paystack", "main", "virtual_account.credited", map[string]any{"credit_id": "C-9", "reference": "R9", "amount_kobo": int64(400000)}); err != nil {
		t.Fatal(err)
	}
	var paid string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id::text FROM money_entries WHERE tenant_id = $1 AND amount_kobo = 400000`, tenant).Scan(&paid); err != nil {
		t.Fatal(err)
	}
	owner.must(409, "POST", "/v1/money/entries/"+paid+"/remove", nil)
}
