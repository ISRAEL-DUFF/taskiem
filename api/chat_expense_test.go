package api_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// expenseCardOf reads an expense card's JSON.
func expenseCardOf(t *testing.T, m map[string]any) map[string]any {
	t.Helper()
	if m["kind"] != "expense" {
		t.Fatalf("not an expense card: %v", m)
	}
	var v map[string]any
	if err := json.Unmarshal([]byte(m["text"].(string)), &v); err != nil {
		t.Fatalf("card %q: %v", m["text"], err)
	}
	return v
}

// lastTaskiemSaid is the last message of a Taskiem chat answer.
func lastTaskiemSaid(out map[string]any) map[string]any {
	got := out["messages"].([]any)
	return got[len(got)-1].(map[string]any)
}

// In the Taskiem chat on the web and in the app, a spend said in words is
// a card to check, not the Yes/No question: Save records it once with
// what Change set and marks the card saved with its entry; a second Save
// answers that it is saved already; someone else's card is not found; a
// member who cannot record money is refused. WhatsApp keeps its question.
func TestExpenseCardInTaskiemChat(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	owner.must(201, "PUT", "/v1/roles/bookkeeper", map[string]any{"permissions": []string{"invoice.read", "invoice.manage"}})
	keeper := w.member(t, owner, "kemi@adafoods.test", "bookkeeper")
	viewer := w.member(t, owner, "vic@adafoods.test", "viewer")
	entries := func() int {
		t.Helper()
		var n int
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM money_entries`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	// A label the business has already: Fuel.
	fuel := owner.must(201, "POST", "/v1/money/labels", map[string]any{"name": "Fuel"})

	got := owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "spent 12,000 on diesel at Total"})["messages"].([]any)
	msg := got[len(got)-1].(map[string]any)
	card := expenseCardOf(t, msg)
	if card["amount_kobo"] != float64(1200000) || card["what"] != "diesel" || card["vendor"] != "Total" || card["label"] != "Diesel" ||
		card["label_id"] != nil || card["channel"] != "cash" || card["state"] != "draft" || card["entry_id"] != nil {
		t.Fatalf("card: %v", card)
	}
	if at, err := time.Parse(time.RFC3339, card["occurred_at"].(string)); err != nil || time.Since(at) > time.Minute {
		t.Fatalf("when: %v %v", card["occurred_at"], err)
	}
	if entries() != 0 {
		t.Fatal("recorded before Save")
	}
	// A label the business has: its id on the card.
	if c := expenseCardOf(t, lastTaskiemSaid(owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "paid 3,000 fuel"}))); c["label"] != "Fuel" || c["label_id"] != fuel["id"] {
		t.Fatalf("a label kept: %v", c)
	}

	path := "/v1/taskiem-chat/expenses/" + msg["id"].(string) + "/save"
	// Someone else's card: not found, even to one who may record money.
	keeper.must(404, "POST", path, map[string]any{})
	// One who cannot record money: refused.
	if st, _ := viewer.do("POST", path, map[string]any{}, invalidBody("refused for the permission before the body is read")...); st != 403 {
		t.Fatalf("viewer: %d", st)
	}

	// Saved with what Change set: Fuel, paid from GTBank, yesterday.
	day := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	out := owner.must(200, "POST", path, map[string]any{"label_id": fuel["id"], "channel": "gtbank/current", "occurred_at": day})
	saved := out["card"].(map[string]any)
	if saved["state"] != "saved" || saved["entry_id"] != out["entry_id"] || saved["label"] != "Fuel" || saved["channel"] != "gtbank/current" {
		t.Fatalf("saved: %v", out)
	}
	said := out["messages"].([]any)[0].(map[string]any)
	if said["kind"] != "text" || said["text"] != "Recorded. ₦12,000 out, Fuel." {
		t.Fatalf("said: %v", said)
	}
	var kind, dir, cat, vendor, desc, channel, label, occurred string
	var kobo int64
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT kind, direction, amount_kobo, category, vendor, description, channel, l.name, to_char(occurred_at AT TIME ZONE 'UTC', 'YYYY-MM-DD')
		FROM money_entries e JOIN spend_labels l ON l.id = e.label_id`).Scan(&kind, &dir, &kobo, &cat, &vendor, &desc, &channel, &label, &occurred); err != nil {
		t.Fatal(err)
	}
	if kind != "expense" || dir != "out" || kobo != 1200000 || cat != "Fuel" || label != "Fuel" || vendor != "Total" || desc != "diesel" || channel != "gtbank/current" || occurred != day {
		t.Errorf("entry %s %s %d %s %s %s %s %s %s", kind, dir, kobo, cat, vendor, desc, channel, label, occurred)
	}
	// Once: a second Save says so, and records nothing more.
	if st, body := owner.do("POST", path, map[string]any{}); st != 409 || !strings.Contains(body["error"].(string), "saved already") {
		t.Fatalf("second save: %d %v", st, body)
	}
	if n := entries(); n != 1 {
		t.Fatalf("entries: %d", n)
	}
	// The history keeps the saved card, and what the chat said.
	var kept map[string]any
	var recorded bool
	for _, h := range historyTexts(t, owner) {
		if h["id"] == msg["id"] {
			kept = expenseCardOf(t, h)
		}
		recorded = recorded || h["text"] == "Recorded. ₦12,000 out, Fuel."
	}
	if kept == nil || kept["state"] != "saved" || kept["entry_id"] != out["entry_id"] || !recorded {
		t.Fatalf("history: %v, recorded %v", kept, recorded)
	}

	// A new label from the words, made at Save; a wrong account refused.
	got = owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "spent 5,000 on generator repair"})["messages"].([]any)
	second := got[len(got)-1].(map[string]any)
	p2 := "/v1/taskiem-chat/expenses/" + second["id"].(string) + "/save"
	owner.must(400, "POST", p2, map[string]any{"channel": "not an account!"})
	if out := owner.must(200, "POST", p2, map[string]any{}); out["card"].(map[string]any)["label"] != "Generator repair" ||
		out["messages"].([]any)[0].(map[string]any)["text"] != "Recorded. ₦5,000 out, Generator repair." {
		t.Fatalf("new label: %v", out)
	}
	owner.must(404, "POST", "/v1/taskiem-chat/expenses/"+said["id"].(string)+"/save", map[string]any{})

	// A typed yes saves the card, when it is the last thing said; once
	// something else was said, or the card is saved, it does not.
	before := entries()
	got = owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "spent 3,000 on fuel"})["messages"].([]any)
	third := got[len(got)-1].(map[string]any)
	got = owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "Yes"})["messages"].([]any)
	if last := got[len(got)-1].(map[string]any); last["text"] != "Recorded. ₦3,000 out, Fuel." || entries() != before+1 {
		t.Fatalf("typed yes: %v, %d entries", got, entries())
	}
	shown := false
	for _, m := range got {
		if m := m.(map[string]any); m["id"] == third["id"] {
			shown = expenseCardOf(t, m)["state"] == "saved"
		}
	}
	if !shown {
		t.Fatalf("the card is not shown saved: %v", got)
	}
	owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "yes"})
	owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "spent 4,000 on fuel"})
	if got = owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "no"})["messages"].([]any); !strings.Contains(got[len(got)-1].(map[string]any)["text"].(string), "ot recorded") {
		t.Fatalf("typed no: %v", got)
	}
	owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "yes"})
	if n := entries(); n != before+1 {
		t.Fatalf("entries after a no: %d, want %d", n, before+1)
	}

	// WhatsApp keeps the Yes/No question.
	const on = "+2348010000041"
	w.bind(t, owner, on)
	if r := w.say(t, on, "spent 12k on diesel at Total"); !strings.HasSuffix(r, "Record ₦12,000 spent on diesel at Total (Diesel)?") {
		t.Fatalf("whatsapp: %q", r)
	}
}

// "What did I spend this month?": the words on every channel, and in the
// Taskiem chat a spending card with the five biggest labels and Other.
func TestSpendingInChat(t *testing.T) {
	w := newWAWorld(t)
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	owner.must(201, "PUT", "/v1/roles/packer", map[string]any{"permissions": []string{"payroll.prepare"}})
	viewer := w.member(t, owner, "vic@adafoods.test", "packer")
	const on, vn = "+2348010000043", "+2348010000045"
	w.bind(t, owner, on)
	w.bind(t, viewer, vn)

	if r := w.say(t, on, "what did I spend this month?"); r != "[Ada Foods] This month you spent nothing." && !strings.HasSuffix(r, "This month you spent nothing.") {
		t.Fatalf("nothing: %q", r)
	}
	for i, l := range []struct {
		label string
		kobo  int
	}{{"Rice and grains", 70200000}, {"Salaries", 32000000}, {"Fuel", 9600000}, {"Rent", 9000000}, {"Gas", 7600000}, {"Soap", 100000}, {"Water", 50000}} {
		owner.must(201, "POST", "/v1/money/entries", map[string]any{"kind": "expense", "amount_kobo": l.kobo, "description": l.label, "label": l.label},
			"Idempotency-Key", "spend-"+string(rune('a'+i)))
	}
	if r := w.say(t, on, "how much did we spend this month"); !strings.HasSuffix(r, "This month you spent ₦1,285,500: Rice and grains ₦702,000, Salaries ₦320,000, Fuel ₦96,000, Rent ₦90,000, Gas ₦76,000, Other ₦1,500") {
		t.Fatalf("words: %q", r)
	}
	if r := w.say(t, vn, "spending this month"); !strings.Contains(r, "You cannot see money in Ada Foods.") {
		t.Fatalf("viewer: %q", r)
	}

	got := owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "What did I spend this month?"})["messages"].([]any)
	if len(got) != 3 {
		t.Fatalf("answer: %v", got)
	}
	words, card := got[1].(map[string]any), got[2].(map[string]any)
	if words["kind"] != "text" || !strings.HasPrefix(words["text"].(string), "This month you spent ₦1,285,500") || card["kind"] != "spending" {
		t.Fatalf("answer: %v", got)
	}
	var c struct {
		Title     string `json:"title"`
		Period    string `json:"period"`
		From, To  string
		TotalKobo int64 `json:"total_kobo"`
		Running   int64 `json:"running_costs_kobo"`
		Labels    []struct {
			Name  string `json:"name"`
			Kobo  int64  `json:"kobo"`
			Other bool   `json:"other"`
		} `json:"labels"`
	}
	if err := json.Unmarshal([]byte(card["text"].(string)), &c); err != nil {
		t.Fatal(err)
	}
	if c.Title != "Spent this month" || c.Period != "this month" || c.TotalKobo != 128550000 || c.Running != 128550000 || len(c.Labels) != 6 ||
		c.Labels[0].Name != "Rice and grains" || c.Labels[5].Name != "Other" || !c.Labels[5].Other || c.Labels[5].Kobo != 150000 || !strings.HasSuffix(c.From, "-01") {
		t.Fatalf("card: %+v", c)
	}
	// Last month: nothing, said so.
	if r := owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "how much did I spend last month"})["messages"].([]any); r[1].(map[string]any)["text"] != "Last month you spent nothing." {
		t.Fatalf("last month: %v", r)
	}
}
