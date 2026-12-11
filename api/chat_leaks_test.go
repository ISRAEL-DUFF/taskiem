package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/leaks"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/sender"
)

// leakCards are the leak cards of a person's Taskiem chat, as it reads
// them now.
func leakCards(t *testing.T, c *client) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, m := range c.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
		m := m.(map[string]any)
		if m["kind"] != "leak" {
			continue
		}
		var v map[string]any
		if err := json.Unmarshal([]byte(m["text"].(string)), &v); err != nil {
			t.Fatalf("card %q: %v", m["text"], err)
		}
		out = append(out, v)
	}
	return out
}

// A leak found is a card in the Taskiem chat of those who see leaks
// (invoice.read), in Money's words; closed from the card (Money's close),
// the card reads the close; Undo (reopen) opens it again within 24 hours,
// kept in the leak's history beside the close, with the right to close;
// after 24 hours, or on an open leak, it is refused in plain words.
func TestLeakCardInTaskiemChat(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	log := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test", MoneyLog: log,
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}}
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	owner.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	viewer := addMember(t, w, owner, "vic", "viewer")
	owner.must(201, "PUT", "/v1/roles/shelves", map[string]any{"permissions": []string{"workflow.read"}})
	shelves := addMember(t, w, owner, "sam", "shelves")
	tenant := tenantIDNamed(t, w, "Ada Foods")
	me := owner.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)

	// A fee of ₦450 on ₦30,000 through Paystack, where 1% makes ₦300.
	owner.must(200, "PUT", "/v1/money/fee-rates", map[string]any{"channel": "paystack/main", "percent_bp": 100, "flat_kobo": 0})
	fee, amount := int64(45000), int64(3000000)
	if _, _, err := log.Record(ctx, tenant, moneylog.Entry{Direction: "in", Kind: "payment", Status: "settled", Channel: "paystack/main", Reference: "F-1",
		Event: "payment.received", AmountKobo: &amount, FeeKobo: &fee, Source: "event"}); err != nil {
		t.Fatal(err)
	}
	d := &leaks.Detector{Pool: w.env.DB.App, Now: time.Now, Opened: w.srv.LeakOpened}
	if _, err := d.Tenant(ctx, tenant); err != nil {
		t.Fatal(err)
	}
	cards := leakCards(t, owner)
	if len(cards) != 1 {
		t.Fatalf("owner's cards: %v", cards)
	}
	c := cards[0]
	if c["kind"] != "fee" || c["title"] != "₦150 more in fees than agreed" || c["amount_kobo"] != float64(15000) || c["status"] != "open" ||
		c["detail"] != "a fee of ₦450 on ₦30,000 through paystack/main, where the agreed rate makes ₦300" {
		t.Fatalf("card: %v", c)
	}
	if v := leakCards(t, viewer); len(v) != 1 || v[0]["leak_id"] != c["leak_id"] {
		t.Fatalf("one who sees leaks: %v", v)
	}
	if s := leakCards(t, shelves); len(s) != 0 {
		t.Fatalf("one who does not see leaks: %v", s)
	}
	// A second look opens nothing new: no second card.
	if _, err := d.Tenant(ctx, tenant); err != nil {
		t.Fatal(err)
	}
	if n := len(leakCards(t, owner)); n != 1 {
		t.Fatalf("cards after a second look: %d", n)
	}

	id := c["leak_id"].(string)
	// Closed from the card, as Money closes it: the card reads the close.
	viewer.must(403, "POST", "/v1/money/leaks/"+id+"/close", map[string]any{"status": "recovered", "recovered_kobo": 15000})
	owner.must(200, "POST", "/v1/money/leaks/"+id+"/close", map[string]any{"status": "recovered", "recovered_kobo": 15000, "note": "Paystack refunded the difference"})
	c = leakCards(t, owner)[0]
	if c["status"] != "recovered" || c["recovered_kobo"] != float64(15000) || c["closed_by"] != me["id"] || c["closed_by_name"] == "" || c["closed_at"] == nil {
		t.Fatalf("closed card: %v", c)
	}

	// Undo: only with the right to close; the leak open again, the card too.
	viewer.must(403, "POST", "/v1/money/leaks/"+id+"/reopen", nil)
	l := owner.must(200, "POST", "/v1/money/leaks/"+id+"/reopen", nil)
	if l["status"] != "open" || l["recovered_kobo"] != nil || l["note"] != nil || l["closed_at"] != nil || l["reopened_by"] != me["id"] || l["reopened_at"] == nil {
		t.Fatalf("reopened: %v", l)
	}
	if c = leakCards(t, owner)[0]; c["status"] != "open" || c["closed_at"] != nil || c["recovered_kobo"] != nil {
		t.Fatalf("reopened card: %v", c)
	}
	// Assigned from the card: the card names who has it.
	owner.must(200, "POST", "/v1/money/leaks/"+id+"/assign", map[string]any{"member": me["id"]})
	if c = leakCards(t, owner)[0]; c["assigned_to"] != me["id"] || c["assigned_name"] == "" || c["assigned_name"] == nil {
		t.Fatalf("assigned card: %v", c)
	}
	// Money's list says it was reopened.
	var listed map[string]any
	for _, x := range viewer.must(200, "GET", "/v1/money/leaks", nil)["leaks"].([]any) {
		if x.(map[string]any)["id"] == id {
			listed = x.(map[string]any)
		}
	}
	if listed == nil || listed["reopened_at"] == nil {
		t.Fatalf("listed: %v", listed)
	}
	// An open leak has no close to undo.
	if st, out := owner.do("POST", "/v1/money/leaks/"+id+"/reopen", nil); st != 409 || !strings.Contains(out["error"].(string), "no close to undo") {
		t.Fatalf("reopen of an open leak: %d %v", st, out)
	}
	// The history keeps both: the close and the reopen, then a second close.
	owner.must(200, "POST", "/v1/money/leaks/"+id+"/close", map[string]any{"status": "written_off"})
	rows, err := w.env.DB.Admin.Query(ctx, `SELECT action || ':' || COALESCE(status, '') FROM money_leak_events WHERE leak_id = $1 ORDER BY at, id`, id)
	if err != nil {
		t.Fatal(err)
	}
	var history []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		history = append(history, s)
	}
	rows.Close()
	if strings.Join(history, " ") != "closed:recovered reopened: closed:written_off" {
		t.Fatalf("history: %v", history)
	}
	if c = leakCards(t, owner)[0]; c["status"] != "written_off" {
		t.Fatalf("closed again: %v", c)
	}
	// More than 24 hours after the close: refused, in plain words.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE money_leaks SET closed_at = now() - interval '25 hours' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if st, out := owner.do("POST", "/v1/money/leaks/"+id+"/reopen", nil); st != 409 || !strings.Contains(out["error"].(string), "24 hours") {
		t.Fatalf("reopen after 24 hours: %d %v", st, out)
	}
	owner.must(404, "POST", "/v1/money/leaks/00000000-0000-0000-0000-000000000001/reopen", nil)
}

// A leak that closed by itself (its cause went away) has no close to undo.
func TestLeakResolvedIsNotReopened(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	log := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	tenant := tenantIDNamed(t, w, "Ada Foods")
	owner.must(200, "PUT", "/v1/money/fee-rates", map[string]any{"channel": "paystack/main", "percent_bp": 100, "flat_kobo": 0})
	fee, amount := int64(45000), int64(3000000)
	if _, _, err := log.Record(ctx, tenant, moneylog.Entry{Direction: "in", Kind: "payment", Status: "settled", Channel: "paystack/main", Reference: "F-1",
		Event: "payment.received", AmountKobo: &amount, FeeKobo: &fee, Source: "event"}); err != nil {
		t.Fatal(err)
	}
	d := &leaks.Detector{Pool: w.env.DB.App, Now: time.Now}
	if _, err := d.Tenant(ctx, tenant); err != nil {
		t.Fatal(err)
	}
	// The agreed rate raised: the fee is no longer above it.
	owner.must(200, "PUT", "/v1/money/fee-rates", map[string]any{"channel": "paystack/main", "percent_bp": 200, "flat_kobo": 0})
	if _, err := d.Tenant(ctx, tenant); err != nil {
		t.Fatal(err)
	}
	list := owner.must(200, "GET", "/v1/money/leaks?status=closed", nil)["leaks"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["status"] != "resolved" {
		t.Fatalf("resolved: %v", list)
	}
	id := list[0].(map[string]any)["id"].(string)
	if st, out := owner.do("POST", "/v1/money/leaks/"+id+"/reopen", nil); st != 409 || !strings.Contains(out["error"].(string), "closed by itself") {
		t.Fatalf("reopen of a resolved leak: %d %v", st, out)
	}
}
