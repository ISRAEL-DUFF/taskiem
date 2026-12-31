package api_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// The review of VC3 to VC5: each case here was wrong before its fix.

// "Bisi paid the invoice" with two open invoices records nothing: which
// one is not known; the amount is asked for.
func TestPaidTheInvoiceOfSeveral(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vcr1.test")
	say := func(text string) string {
		t.Helper()
		time.Sleep(200 * time.Millisecond)
		return taskiemSays(t, g.owner, text)
	}
	for i, amt := range []string{"2,000", "3,000"} {
		say("invoice Tolu " + amt + " for buns")
		if i == 0 {
			say("08031234569")
		}
		say("yes")
		say("no")
	}
	if s := say("Tolu paid the invoice by cash"); !strings.Contains(s, "more than one open invoice") {
		t.Fatalf("paid one of two: %q", s)
	}
	var paid int64
	if err := g.w.env.DB.Admin.QueryRow(context.Background(), `SELECT COALESCE(sum(paid_kobo), 0) FROM customer_invoices`).Scan(&paid); err != nil || paid != 0 {
		t.Fatalf("recorded as paid: %d %v", paid, err)
	}
}

// Stock words are only about what the business stocks: money and time
// said with "used" or "left" are not taken for stock, nor a figure with no
// unit for a count.
func TestStockWordsOnlyOfStock(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vcr2.test")
	g.owner.must(200, "POST", "/v1/stock/setup", nil)
	g.owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 20, "unit": "bag", "price_kobo": 4500000}, "Idempotency-Key", "rice")
	for _, said := range []string{"we used 5,000 for fuel", "we have 2 days left", "rice is 45,000 now"} {
		time.Sleep(300 * time.Millisecond)
		s := taskiemSays(t, g.owner, said)
		if strings.Contains(s, "Nothing in your catalogue") || strings.Contains(s, "→") || strings.Contains(s, "Count of") {
			t.Fatalf("%q taken for stock: %q", said, s)
		}
		taskiemSays(t, g.owner, "cancel")
	}
	if v := g.say(t, g.owner, "we used 5,000 for fuel"); v["action"] == "stock.adjust" {
		t.Fatalf("said, taken for stock: %v", v)
	}
}

// A sale said while no stock is kept: "each" is the price of one; on
// credit is no money in.
func TestSaleWithNoStockEachAndCredit(t *testing.T) {
	g := newVoiceRig(t, "Bola's Shop", "bola@vcr3.test")
	if s := taskiemSays(t, g.owner, "sold 2 bags of rice at 45,000 each cash"); !strings.Contains(s, "₦90,000") {
		t.Fatalf("each: %q", s)
	}
	taskiemSays(t, g.owner, "cancel")
	time.Sleep(300 * time.Millisecond)
	if s := taskiemSays(t, g.owner, "sold 2 bags of rice for 90,000 on credit"); strings.Contains(s, "Keep count of your stock") || strings.Contains(strings.ToLower(s), "cash in") {
		t.Fatalf("credit taken as money in: %q", s)
	}
}

// A tap on the chat's menu that only answers is not "recorded" (VC0):
// only the answer to a question the person alone answers is.
func TestVoiceMenuTapNotRecorded(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vcr4.test")
	g.owner.must(200, "POST", "/v1/stock/setup", nil)
	g.owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 20, "unit": "bag", "reorder_level": 5}, "Idempotency-Key", "rice")
	v := g.say(t, g.owner, "do something with stock")
	var low string
	for _, c := range anyList(v["choices"]) {
		if l := c.(map[string]any)["label"].(string); strings.Contains(strings.ToLower(l), "low") {
			low = c.(map[string]any)["value"].(string)
		}
	}
	if low == "" {
		t.Fatalf("no What's low tap: %v", v)
	}
	got := g.owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": low})
	if got["state"] == "recorded" {
		t.Fatalf("an answer called recorded: %v", got)
	}
}

// "did … go out?" of no automation is left to the other words, never "No
// automation is called …".
func TestDidRunOnlyOfAutomations(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vcr5.test")
	out := g.owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Salary reminders", "definition": json.RawMessage(salaryRemindersFlow)})
	g.owner.must(200, "POST", "/v1/workflows/"+out["id"].(string)+"/versions/1/publish", nil)
	if s := taskiemSays(t, g.owner, "did the payment go out?"); strings.Contains(s, "No automation is called") {
		t.Fatalf("taken for an automation: %q", s)
	}
}

// The second review's gaps.

// A two-word customer the book has is the invoice's, its line what
// follows: "invoice Ade Bello cake 5,000 and delivery 1,500".
func TestInvoiceLinesTwoWordName(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vcr6.test")
	say := func(text string) string {
		t.Helper()
		time.Sleep(200 * time.Millisecond)
		return taskiemSays(t, g.owner, text)
	}
	say("invoice Ade Bello 5,000 for cake")
	say("08031234570")
	say("yes")
	say("no")
	s := say("invoice Ade Bello cake 5,000 and delivery 1,500")
	if !strings.Contains(s, "Ade Bello") || !strings.Contains(s, "Cake ₦5,000, Delivery ₦1,500") {
		t.Fatalf("the name and lines: %q", s)
	}
}

// An invoice already void is said so, never asked Yes again; the status
// of runs says its times in Lagos time; a held run is counted to run, not
// as a message.
func TestVoidAgainLagosTimeToRun(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vcr7.test")
	say := func(text string) string {
		t.Helper()
		time.Sleep(200 * time.Millisecond)
		return taskiemSays(t, g.owner, text)
	}
	say("invoice Bisi 5,000 for cake")
	say("08031234567")
	say("yes")
	say("no")
	say("void INV-0001")
	say("yes")
	if s := say("void INV-0001"); !strings.Contains(s, "INV-0001 is already void") {
		t.Fatalf("void again: %q", s)
	}

	out := g.owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Salary reminders", "definition": json.RawMessage(salaryRemindersFlow)})
	g.owner.must(200, "POST", "/v1/workflows/"+out["id"].(string)+"/versions/1/publish", nil)
	v := g.say(t, g.owner, "run Salary reminders")
	list := g.owner.must(200, "GET", "/v1/voice/commands", nil)
	by, _ := list["to_sort_by"].(map[string]any)
	if by["to_run"] != float64(1) || by["held"] != nil {
		t.Fatalf("a held run counted: %v", by)
	}
	g.owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/send", nil)
	g.w.env.Drain(t)
	ctx := context.Background()
	var ended time.Time
	if err := g.w.env.DB.Admin.QueryRow(ctx, `UPDATE runs SET status = 'failed', ended_at = date_trunc('minute', now()) - interval '30 minutes'
		WHERE workflow_id = $1 RETURNING ended_at`, out["id"]).Scan(&ended); err != nil {
		t.Fatal(err)
	}
	lagos, err := time.LoadLocation("Africa/Lagos")
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Second)
	if s := say("what ran today?"); !strings.Contains(s, "at "+ended.In(lagos).Format("15:04")) || strings.Contains(s, "UTC") {
		t.Fatalf("times in Lagos: %q (ended %s)", s, ended.In(lagos).Format("15:04"))
	}
}

// "rice is now 48,000 naira" is its price, changed on a tap: it was
// recorded at once as a count of 48,000 bags. "um" is no product.
func TestVoicePriceIsNoCountAndUmIsNoItem(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vcr8.test")
	o := g.owner
	o.must(200, "POST", "/v1/stock/setup", nil)
	o.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 20, "unit": "bag", "price_kobo": 4500000}, "Idempotency-Key", "rice")
	v := g.say(t, o, "rice is now 48,000 naira")
	if v["state"] != "waiting" || v["action"] != "products.price" || !strings.Contains(v["line"].(string), "₦48,000") {
		t.Fatalf("a price: %v", v)
	}
	if v := g.say(t, o, "how many bags of rice do I have"); !strings.Contains(v["line"].(string), "20 bags") {
		t.Fatalf("the count was changed: %v", v)
	}
	// A word that counts nothing is no count; the shop's own unit is.
	o.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Cloth", "quantity": 20, "unit": "wrapper", "price_kobo": 100000}, "Idempotency-Key", "cloth")
	if v := g.say(t, o, "rice is 2 days old"); v["state"] == "recorded" {
		t.Fatalf("days counted as stock: %v", v)
	}
	if v := g.say(t, o, "cloth is 6 wrappers now"); v["state"] != "recorded" || v["action"] != "stock.count" {
		t.Fatalf("the shop's own unit: %v", v)
	}
	v = g.say(t, o, "um so I sold like 2 bags of rice this morning for 90 thousand")
	// What was sold, after "Recorded S-…: " (a reference may spell UM itself).
	_, sold, _ := strings.Cut(v["line"].(string), ": ")
	if v["state"] != "recorded" || strings.Contains(strings.ToLower(sold), "um") || !strings.Contains(v["line"].(string), "2 bags Rice, ₦90,000") {
		t.Fatalf("um sold: %v", v)
	}
	if v["words"] != "um so I sold like 2 bags of rice this morning for 90 thousand" {
		t.Fatalf("the words kept as said: %v", v["words"])
	}
}
