package api_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/leaks"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/sender"
)

// Money in that is not for an invoice, over the API (docs/spec/
// money-in-not-for-an-invoice.md, phase 1): the reasons; explaining by
// anyone who may match money, standing rules an owner's; refusals with
// their codes; undo; money to send back, sent back; a match with the rest
// explained; a leak closed as Not a leak with a reason; the summary; the
// audit log.
func TestMoneyExplainAPI(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	log := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test", MoneyLog: log,
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	staff := addMember(t, w, owner, "ope", "operator")
	viewer := addMember(t, w, owner, "vic", "viewer")
	tenant := tenantIDNamed(t, w, "Ada Foods")
	m := &matching.Matcher{Invoices: w.srv.Invoices, PII: w.env.Vault}
	heard := func(ref string, kobo int64) string {
		t.Helper()
		if _, err := log.RecordEvent(ctx, tenant, "prod", "paystack", "main", "payment.received", map[string]any{"payment_id": ref, "amount_kobo": kobo}); err != nil {
			t.Fatal(err)
		}
		if err := m.Tick(ctx); err != nil {
			t.Fatal(err)
		}
		for _, p := range owner.must(200, "GET", "/v1/money/unmatched", nil)["payments"].([]any) {
			if p.(map[string]any)["reference"] == ref {
				return p.(map[string]any)["entry_id"].(string)
			}
		}
		for _, s := range owner.must(200, "GET", "/v1/money/suggestions", nil)["suggestions"].([]any) {
			if s.(map[string]any)["reference"] == ref {
				return s.(map[string]any)["entry_id"].(string)
			}
		}
		t.Fatalf("%s is not waiting", ref)
		return ""
	}

	reasons := viewer.must(200, "GET", "/v1/money/reasons", nil)
	if len(reasons["reasons"].([]any)) != 6 || len(reasons["words"].([]any)) != 0 {
		t.Fatalf("reasons %v", reasons)
	}

	e := heard("OWN-1", 10000000)
	viewer.must(403, "POST", "/v1/money/entries/"+e+"/explain", map[string]any{"reason": "loan"})
	// Standing rules are an owner's, and need a payer the rail named
	// (money_recognise_test.go); refused, nothing is explained.
	staff.must(403, "POST", "/v1/money/entries/"+e+"/explain", map[string]any{"reason": "loan", "always": true})
	if got := owner.must(409, "POST", "/v1/money/entries/"+e+"/explain", map[string]any{"reason": "loan", "always": true}); got["code"] != "no_payer" {
		t.Errorf("always: %v", got)
	}
	owner.must(400, "POST", "/v1/money/entries/"+e+"/explain", map[string]any{"reason": "other"})
	if got := staff.must(409, "POST", "/v1/money/entries/"+e+"/explain", map[string]any{"reason": "loan", "amount_kobo": 10000001}); got["code"] != "too_much" {
		t.Errorf("too much: %v", got)
	}
	loan := staff.must(200, "POST", "/v1/money/entries/"+e+"/explain", map[string]any{"reason": "loan", "amount_kobo": 4000000, "note": "From Mama Bisi"})
	if loan["what_it_was"] != "A loan: From Mama Bisi" || loan["amount_kobo"] != float64(4000000) {
		t.Fatalf("loan %v", loan)
	}
	u := owner.must(200, "GET", "/v1/money/unmatched", nil)
	if p := u["payments"].([]any); len(p) != 1 || p[0].(map[string]any)["left_kobo"] != float64(6000000) || p[0].(map[string]any)["could_be_owed"] != false {
		t.Fatalf("unmatched %v", u)
	}
	mistake := staff.must(200, "POST", "/v1/money/entries/"+e+"/explain", map[string]any{"reason": "not_ours"})
	u = owner.must(200, "GET", "/v1/money/unmatched", nil)
	if len(u["payments"].([]any)) != 0 || len(u["to_send_back"].([]any)) != 1 {
		t.Fatalf("after: %v", u)
	}
	if got := owner.must(409, "POST", "/v1/money/entries/"+e+"/explain", map[string]any{"reason": "sale"}); got["code"] != "nothing_left" {
		t.Errorf("nothing left: %v", got)
	}
	viewer.must(403, "POST", "/v1/money/explanations/"+mistake["id"].(string)+"/sent-back", map[string]any{"note": "sent from my bank"})
	if got := staff.must(409, "POST", "/v1/money/explanations/"+loan["id"].(string)+"/sent-back", map[string]any{"note": "sent"}); got["code"] != "not_to_send_back" {
		t.Errorf("a loan sent back: %v", got)
	}
	back := staff.must(200, "POST", "/v1/money/explanations/"+mistake["id"].(string)+"/sent-back", map[string]any{"note": "sent from my bank"})
	if back["sent_back"] == nil {
		t.Errorf("sent back %v", back)
	}
	detail := viewer.must(200, "GET", "/v1/money/entries/"+e, nil)
	if x := detail["explanations"].([]any); len(x) != 2 || detail["entry"].(map[string]any)["what_it_was"] != "A loan: From Mama Bisi; Not ours: to send back" {
		t.Errorf("the transaction's page: %v", detail)
	}
	// Transactions filters by it.
	if l := viewer.must(200, "GET", "/v1/money/entries?movements=true&reason=loan", nil)["entries"].([]any); len(l) != 1 {
		t.Errorf("reason filter: %v", l)
	}
	// Undo, by anyone who may explain; once.
	staff.must(200, "POST", "/v1/money/explanations/"+loan["id"].(string)+"/undo", nil)
	if got := owner.must(409, "POST", "/v1/money/explanations/"+loan["id"].(string)+"/undo", nil); got["code"] != "undone" {
		t.Errorf("undone twice: %v", got)
	}
	if p := owner.must(200, "GET", "/v1/money/unmatched", nil)["payments"].([]any); len(p) != 1 || p[0].(map[string]any)["left_kobo"] != float64(4000000) {
		t.Errorf("after undo: %v", p)
	}

	// A match with the rest explained.
	x := owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Bola Ade", "phone": "+2348031234567"}, "amount_kobo": 6000000})
	owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", "send-bola")
	split := heard("SPLIT-1", 10000000)
	owner.must(400, "POST", "/v1/money/entries/"+split+"/match", map[string]any{"invoice": x["number"], "rest": map[string]any{"reason": "owner_money"}})
	sp := staff.must(200, "POST", "/v1/money/entries/"+split+"/match", map[string]any{"parts": []any{map[string]any{"invoice": x["number"], "amount_kobo": 6000000}},
		"rest": map[string]any{"reason": "owner_money"}})
	if r, ok := sp["rest"].(map[string]any); !ok || r["amount_kobo"] != float64(4000000) || sp["left_kobo"] != float64(0) {
		t.Errorf("split %v", sp)
	}

	// A leak about money that could be owed, closed as Not a leak with
	// what the money was.
	y := owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Chidi Eze", "phone": "+2348031234569"}, "amount_kobo": 250000})
	owner.must(200, "POST", "/v1/invoices/"+y["id"].(string)+"/send", nil, "Idempotency-Key", "send-chidi")
	owed := heard("OWED-1", 250000)
	if _, err := (&leaks.Detector{Pool: w.env.DB.App, Now: func() time.Time { return time.Now().Add(25 * time.Hour) }}).Tenant(ctx, tenant); err != nil {
		t.Fatal(err)
	}
	var leak map[string]any
	for _, l := range owner.must(200, "GET", "/v1/money/leaks", nil)["leaks"].([]any) {
		if l.(map[string]any)["entry_id"] == owed {
			leak = l.(map[string]any)
		}
	}
	if leak == nil {
		t.Fatal("no leak for money that could be owed")
	}
	owner.must(400, "POST", "/v1/money/leaks/"+leak["id"].(string)+"/close", map[string]any{"status": "written_off", "explain": map[string]any{"reason": "sale"}})
	closed := staff.must(200, "POST", "/v1/money/leaks/"+leak["id"].(string)+"/close", map[string]any{"status": "not_a_leak", "explain": map[string]any{"reason": "sale"}})
	if closed["status"] != "not_a_leak" || closed["explanation"] == nil {
		t.Errorf("closed %v", closed)
	}
	for _, s := range owner.must(200, "GET", "/v1/money/suggestions", nil)["suggestions"].([]any) {
		if s.(map[string]any)["entry_id"] == owed {
			t.Errorf("still suggested: %v", s)
		}
	}

	// The summary: money in by kind adds up to money in; what is not
	// explained yet.
	sum := viewer.must(200, "GET", "/v1/money/summary", nil)
	k := sum["in_by_kind"].(map[string]any)
	var total float64
	for _, v := range k {
		if f, ok := v.(float64); ok {
			total += f
		}
	}
	if total != sum["in_settled_kobo"] || sum["not_explained"] != float64(1) || sum["not_explained_kobo"] != float64(4000000) {
		t.Errorf("summary: %v", sum)
	}
	// The log export's column.
	if got := owner.must(400, "GET", "/v1/money/exports/journal?reason=loan", nil); got == nil {
		t.Error("reason on the journal")
	}

	// The audit log: who said what, and its undoing.
	if n := accessAudited(t, w, "money.explain", "tenant_id = '"+tenant.String()+"'"); n != 4 {
		t.Errorf("money.explain audited %d times", n)
	}
	for _, a := range []string{"money.explain.undo", "money.explain.sent_back"} {
		if n := accessAudited(t, w, a, "tenant_id = '"+tenant.String()+"'"); n != 1 {
			t.Errorf("%s audited %d times", a, n)
		}
	}
}
