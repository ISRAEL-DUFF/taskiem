package api_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/sender"
)

// Money in recognised on its own, over the API (docs/spec/
// money-in-not-for-an-invoice.md §4, phase 4): the switch, our own
// accounts and payers' rules are an owner's (Q5), anyone with invoice.read
// sees them; money from an account marked as ours is recognised, said why
// and undone; Always makes a rule that marks the payer's next money,
// listed with its count and stopped; To match offers what it recognises;
// words hidden from the quick choices; the audit log.
func TestMoneyRecogniseAPI(t *testing.T) {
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
	paid := func(ref string, kobo int64, name, account string) string {
		t.Helper()
		id, _, err := log.Record(ctx, tenant, moneylog.Entry{Direction: "in", Kind: "payment", Status: "settled", Channel: "paystack/main", Reference: ref,
			AmountKobo: &kobo, Source: "event", Event: "payment.received", PayerName: name, PayerAccount: account})
		if err != nil {
			t.Fatal(err)
		}
		if err := m.Tick(ctx); err != nil {
			t.Fatal(err)
		}
		return id.String()
	}
	payment := func(entry string) map[string]any {
		t.Helper()
		for _, p := range viewer.must(200, "GET", "/v1/money/unmatched", nil)["payments"].([]any) {
			if p.(map[string]any)["entry_id"] == entry {
				return p.(map[string]any)
			}
		}
		return nil
	}
	explanations := func(entry string) []any {
		t.Helper()
		x, _ := viewer.must(200, "GET", "/v1/money/entries/"+entry, nil)["explanations"].([]any)
		return x
	}

	// The switch: on by default; an owner's.
	if got := viewer.must(200, "GET", "/v1/money/settings", nil); got["recognise"] != true {
		t.Fatalf("settings: %v", got)
	}
	staff.must(403, "PUT", "/v1/money/settings", map[string]any{"recognise": false})
	viewer.must(403, "PUT", "/v1/money/settings", map[string]any{"recognise": false})
	owner.must(400, "PUT", "/v1/money/settings", map[string]any{})
	if got := owner.must(200, "PUT", "/v1/money/settings", map[string]any{"recognise": false}); got["recognise"] != false {
		t.Fatalf("off: %v", got)
	}
	// Off: money from an account that is ours later is not marked.
	saved := uuid.New()
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		env, err := w.env.Vault.SealTx(ctx, tx, tenant, "account_number", "0123456789")
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO saved_objects (id, tenant_id, name, title, kind, details, sealed, hint)
			VALUES ($1, $2, 'our-gtbank', 'Our GTBank', 'bank_account', '{"bank_name": "Guaranty Trust Bank"}', $3, 'GTBank ••6789')`, saved, tenant, env)
		return err
	}); err != nil {
		t.Fatal(err)
	}

	// Our own accounts: the saved bank accounts, none ours yet.
	own := viewer.must(200, "GET", "/v1/money/own-accounts", nil)
	if a := own["accounts"].([]any); own["withdrawal"] != nil || len(a) != 1 || a[0].(map[string]any)["ours"] != false || a[0].(map[string]any)["account"] != "••6789" {
		t.Fatalf("own accounts: %v", own)
	}
	staff.must(403, "PUT", "/v1/money/own-accounts/"+saved.String(), map[string]any{"ours": true})
	owner.must(404, "PUT", "/v1/money/own-accounts/"+uuid.NewString(), map[string]any{"ours": true})
	owner.must(400, "PUT", "/v1/money/own-accounts/"+saved.String(), map[string]any{})
	marked := owner.must(200, "PUT", "/v1/money/own-accounts/"+saved.String(), map[string]any{"ours": true})
	if marked["ours"] != true || marked["marked_by_name"] != "Owner" || marked["bank_name"] != "Guaranty Trust Bank" {
		t.Fatalf("marked: %v", marked)
	}
	// Listed with who marked it (the name read after the rows, not while).
	own = viewer.must(200, "GET", "/v1/money/own-accounts", nil)
	if a := own["accounts"].([]any); len(a) != 1 || a[0].(map[string]any)["ours"] != true || a[0].(map[string]any)["marked_by_name"] != "Owner" {
		t.Fatalf("own accounts once marked: %v", own)
	}

	off := paid("OWN-OFF", 300000, "ADA FOODS LTD", "0123456789")
	if x := explanations(off); len(x) != 0 {
		t.Fatalf("marked with the switch off: %v", x)
	}
	if p := payment(off); p == nil || p["recognised"] != nil {
		t.Fatalf("offered with the switch off: %v", p)
	}
	owner.must(200, "PUT", "/v1/money/settings", map[string]any{"recognise": true})
	// On again: the money already in To match is offered, not marked (Q6).
	if p := payment(off); p == nil || p["recognised"].(map[string]any)["reason"] != "own_transfer" ||
		p["recognised"].(map[string]any)["why"] != "From an account you saved as yours" {
		t.Fatalf("offered: %v", p)
	}

	// New money from our own account: marked, said why, undone by anyone
	// who may explain.
	in := paid("OWN-1", 500000, "ADA FOODS LTD", "0123456789")
	x := explanations(in)
	if len(x) != 1 {
		t.Fatalf("recognised: %v", x)
	}
	r := x[0].(map[string]any)
	if r["how"] != "recognised" || r["reason"] != "own_transfer" || r["by_name"] != "Taskiem" || r["why"] != "From an account you saved as yours" {
		t.Fatalf("recognised: %v", r)
	}
	viewer.must(403, "POST", "/v1/money/explanations/"+r["id"].(string)+"/undo", nil)
	if u := staff.must(200, "POST", "/v1/money/explanations/"+r["id"].(string)+"/undo", nil); u["undone_at"] == nil {
		t.Fatalf("undone: %v", u)
	}
	if err := m.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if p := payment(in); p == nil || p["recognised"] == nil {
		t.Fatalf("after undo: %v", p)
	}
	// Unmarked: new money is not.
	if got := owner.must(200, "PUT", "/v1/money/own-accounts/"+saved.String(), map[string]any{"ours": false}); got["ours"] != false || got["marked_by"] != nil {
		t.Fatalf("unmarked: %v", got)
	}
	if x := explanations(paid("OWN-2", 600000, "ADA FOODS LTD", "0123456789")); len(x) != 0 {
		t.Fatalf("marked after unmarking: %v", x)
	}

	// Always: an owner's; a rule by the paying account.
	first := paid("RULE-1", 1000000, "MAMA BISI", "2223334445")
	staff.must(403, "POST", "/v1/money/entries/"+first+"/explain", map[string]any{"reason": "loan", "always": true})
	said := owner.must(200, "POST", "/v1/money/entries/"+first+"/explain", map[string]any{"reason": "loan", "note": "From Mama Bisi", "always": true})
	rule, _ := said["rule"].(map[string]any)
	if said["how"] != "person" || rule == nil || rule["by"] != "account" || rule["payer"] != "M•••" || rule["payer_account"] != "••4445" || rule["times"] != float64(0) {
		t.Fatalf("always: %v", said)
	}
	next := paid("RULE-2", 400000, "MAMA BISI", "2223334445")
	x = explanations(next)
	if len(x) != 1 || x[0].(map[string]any)["how"] != "rule" || x[0].(map[string]any)["rule_id"] != rule["id"] || x[0].(map[string]any)["rule_open"] != true ||
		x[0].(map[string]any)["what_it_was"] != "A loan: From Mama Bisi" {
		t.Fatalf("by the rule: %v", x)
	}
	rules := viewer.must(200, "GET", "/v1/money/in-rules", nil)["rules"].([]any)
	if len(rules) != 1 || rules[0].(map[string]any)["times"] != float64(1) || rules[0].(map[string]any)["created_by_name"] != "Owner" {
		t.Fatalf("rules: %v", rules)
	}
	viewer.must(403, "GET", "/v1/money/in-rules?reveal=true", nil)
	if got := owner.must(200, "GET", "/v1/money/in-rules?reveal=true", nil)["rules"].([]any); got[0].(map[string]any)["payer"] != "MAMA BISI" {
		t.Errorf("revealed: %v", got)
	}
	staff.must(403, "DELETE", "/v1/money/in-rules/"+rule["id"].(string), nil)
	if got := owner.must(200, "DELETE", "/v1/money/in-rules/"+rule["id"].(string), nil); got["stopped_at"] == nil || got["stopped_by_name"] != "Owner" {
		t.Fatalf("stopped: %v", got)
	}
	if got := owner.must(409, "DELETE", "/v1/money/in-rules/"+rule["id"].(string), nil); got["code"] != "stopped" {
		t.Errorf("stopped twice: %v", got)
	}
	owner.must(404, "DELETE", "/v1/money/in-rules/"+uuid.NewString(), nil)
	if len(viewer.must(200, "GET", "/v1/money/in-rules", nil)["rules"].([]any)) != 0 || len(viewer.must(200, "GET", "/v1/money/in-rules?stopped=true", nil)["rules"].([]any)) != 1 {
		t.Error("stopped rules listed")
	}
	if x := explanations(paid("RULE-3", 100000, "MAMA BISI", "2223334445")); len(x) != 0 {
		t.Fatalf("marked after stopping: %v", x)
	}

	// Words typed before for a payer: offered on To match; hidden from the
	// quick choices.
	acme := paid("ACME-1", 80000, "ACME SUPPLIES", "4445556667")
	staff.must(200, "POST", "/v1/money/entries/"+acme+"/explain", map[string]any{"reason": "other", "words": "Money back from a supplier"})
	again := paid("ACME-2", 90000, "ACME SUPPLIES", "4445556667")
	if p := payment(again); p == nil || p["recognised"].(map[string]any)["words"] != "Money back from a supplier" || p["recognised"].(map[string]any)["reason"] != "other" {
		t.Fatalf("words before: %v", p)
	}
	viewer.must(403, "PUT", "/v1/money/words", map[string]any{"words": "Money back from a supplier", "hidden": true})
	staff.must(404, "PUT", "/v1/money/words", map[string]any{"words": "never said", "hidden": true})
	staff.must(400, "PUT", "/v1/money/words", map[string]any{"words": "Money back from a supplier"})
	if got := staff.must(200, "PUT", "/v1/money/words", map[string]any{"words": "money back FROM a supplier", "hidden": true}); got["hidden"] != true {
		t.Fatalf("hidden: %v", got)
	}
	if words := viewer.must(200, "GET", "/v1/money/reasons", nil)["words"].([]any); len(words) != 0 {
		t.Errorf("quick choices with the words hidden: %v", words)
	}
	if words := viewer.must(200, "GET", "/v1/money/words", nil)["words"].([]any); len(words) != 1 || words[0].(map[string]any)["hidden"] != true {
		t.Errorf("all words: %v", words)
	}

	// The audit log.
	where := "tenant_id = '" + tenant.String() + "'"
	for action, want := range map[string]int{"money.recognise": 2, "money.own_account": 2, "money.in_rule": 2, "money.words": 1} {
		if n := accessAudited(t, w, action, where); n != want {
			t.Errorf("%s audited %d times, want %d", action, n, want)
		}
	}
	if n := accessAudited(t, w, "money.explain", where+" AND actor_id = 'system:recognised' AND detail->>'how' = 'recognised'"); n != 1 {
		t.Errorf("recognised audited %d times", n)
	}
	if n := accessAudited(t, w, "money.explain", where+" AND actor_id = 'system:rule' AND detail->>'how' = 'rule'"); n != 1 {
		t.Errorf("by a rule audited %d times", n)
	}
}

// Always, on money said to be Other in words like "POS settlement", makes a
// rule of what was recorded: with the sales in the log, a payout of them.
func TestAlwaysKeepsWhatWasRecorded(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	log := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test", MoneyLog: log,
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	tenant := tenantIDNamed(t, w, "Ada Foods")
	at := time.Now().Add(-time.Hour)
	record := func(e moneylog.Entry, kobo int64) string {
		t.Helper()
		e.Direction, e.Status, e.Source, e.AmountKobo, e.OccurredAt = "in", "settled", "event", &kobo, &at
		id, _, err := log.Record(ctx, tenant, e)
		if err != nil {
			t.Fatal(err)
		}
		return id.String()
	}
	record(moneylog.Entry{Kind: "pos_sale", Channel: "moniepoint_pos/shop", Reference: "S-1", Event: "pos.sale.approved"}, 5000000)
	at = at.Add(30 * time.Minute)
	in := record(moneylog.Entry{Kind: "payment", Channel: "paystack/main", Reference: "R-1", Event: "payment.received", PayerName: "MONIEPOINT MFB", PayerAccount: "2223334445"}, 1000000)
	said := owner.must(200, "POST", "/v1/money/entries/"+in+"/explain", map[string]any{"reason": "other", "words": "POS settlement", "always": true})
	rule, _ := said["rule"].(map[string]any)
	if said["reason"] != "settlement" || rule == nil || rule["reason"] != "settlement" || rule["words"] != nil || rule["note"] != "POS settlement" {
		t.Errorf("always: %v", said)
	}
}
