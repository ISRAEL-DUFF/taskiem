//go:build e2e

package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// saidRig is a shop with rice (₦45,000 a bag), Indomie and beans kept,
// and Bisi, who owes ₦6,000.
func saidRig(t *testing.T, email string) *voiceRig {
	t.Helper()
	g := newVoiceRig(t, "Ada Stores", email)
	// Orders and bookings are read by every server there is.
	g.w.srv.Orders = &storefront.Orders{Pool: g.w.env.DB.App, Vault: g.w.env.Vault}
	o := g.owner
	o.must(200, "POST", "/v1/stock/setup", nil)
	for n, it := range []struct {
		name, unit string
		price      int
	}{{"Rice", "bag", 4500000}, {"Indomie", "carton", 900000}, {"Garri", "mudu", 80000}} {
		o.must(201, "POST", "/v1/stock/items", map[string]any{"name": it.name, "quantity": 100, "unit": it.unit, "price_kobo": it.price}, "Idempotency-Key", fmt.Sprintf("it%d", n))
	}
	for _, x := range []string{"invoice Bisi 5,000 for cake", "08031234567", "yes", "no", "Bisi owes 1,000", "1", "yes"} {
		taskiemSays(t, o, x)
	}
	if n := g.count(t, `SELECT count(*) FROM customer_invoices`); n != 2 {
		t.Fatalf("Bisi's debts to start with: %d", n)
	}
	return g
}

// books is every record a voice command can make at once, counted.
func (g *voiceRig) books(t *testing.T) string {
	t.Helper()
	return fmt.Sprint(g.count(t, `SELECT count(*) FROM stock_sales`), g.count(t, `SELECT count(*) FROM money_entries`),
		g.count(t, `SELECT count(*) FROM customer_invoices`), g.count(t, `SELECT count(*) FROM stock_movements`))
}

func (g *voiceRig) answer(t *testing.T, v map[string]any, value string) map[string]any {
	t.Helper()
	id := v["id"].(string)
	g.owner.must(200, "POST", "/v1/voice/commands/"+id+"/answer", map[string]any{"value": value})
	return g.owner.voiceEnded(t, uuid.MustParse(id))
}

// What has not happened is never put in the books, in any language, nor
// is what the business owes put down as the other's debt (VT1
// vt-happened, vt-direction).
func TestVoiceSaidNotDone(t *testing.T) {
	g := saidRig(t, "ada@voicesaid1.test")
	o := g.owner
	g.w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN, lang.YO, lang.HA, lang.IG, lang.PCM}}
	before := g.books(t)
	for _, said := range []string{
		"I will sell 2 bags of rice tomorrow for 90,000 cash", "I want to sell 2 bags of rice for 90,000 cash", "I'm going to sell 2 bags of rice for 90,000 cash",
		"If I sell 2 bags of rice for 90,000 cash", "I almost sold 1 bag of rice for 45,000 cash", "I should have sold 1 bag of rice for 45,000 cash",
		"I need to spend 5,000 on fuel", "I plan to spend 5,000 on fuel", "I almost spent 5,000 on fuel",
		"If Bisi paid me 2,000 cash", "Bisi almost paid me 2,000 cash", "Bisi will owe me 5,000", "I want to cash in 50k",
		"We almost received 20 cartons of Indomie", "2 bags of rice almost spoilt", "I need to count 18 bags of rice",
		"I will spend 5,000 on fuel and pay Bisi 2k",
	} {
		if v := g.say(t, o, said); v["state"] != "note" {
			t.Errorf("%q: %v %v", said, v["state"], v["line"])
		}
	}
	for _, said := range []string{"We owe Bisi 40,000", "I dey owe Bisi 2k", "I'm owing Bisi 3,000 for rice", "We owe Bisi 400000."} {
		if v := g.say(t, o, said); v["state"] != "note" || !strings.Contains(fmt.Sprint(v["line"]), "Not added to your books") {
			t.Errorf("%q: %v %v", said, v["state"], v["line"])
		}
	}
	for l, says := range map[string][]string{
		"hausa":  {"Zan sayar da rice 2 90,000 cash", "Idan na sayar da rice 2 90,000 cash", "Bisi zai biya 2,000 cash", "Ina so in kashe 5,000 fuel"},
		"yoruba": {"Mo fẹ́ ta rice 2 90,000 cash", "Mo máa ta rice 2 90,000 cash", "Bisi máa san 2,000 cash", "Mo fẹ́ ná 5,000 fuel"},
		"igbo":   {"Aga m ere rice 2 90,000 cash", "Ọ bụrụ na erere m rice 2 90,000 cash", "Bisi ga-akwụ 2,000 cash", "Aga m emefu 5,000 fuel"},
		"pidgin": {"I wan sell 2 bags of rice 90,000 cash", "I go sell 2 bags of rice 90,000 cash", "I for sell 2 bags of rice 90,000 cash", "I for don sell 2 bags of rice 90,000 cash", "I go spend 5,000 for fuel"},
	} {
		taskiemSays(t, o, "language "+l)
		for _, said := range says {
			if v := g.say(t, o, said); v["state"] == "recorded" {
				t.Errorf("%s %q: %v", l, said, v["line"])
			}
		}
	}
	taskiemSays(t, o, "language english")
	if after := g.books(t); after != before {
		t.Fatalf("the books changed: %s, then %s", before, after)
	}
	// Typed, the same: said why, never Bisi's debt.
	if r := taskiemSays(t, o, "We owe Bisi 40,000"); !strings.Contains(r, "what you owe") {
		t.Errorf("typed: %q", r)
	}
	// Two things in one breath, one done and one not: the one done kept.
	g.say(t, o, "I will sell 2 bags of rice for 90,000 cash and I spent 5,000 on fuel")
	for end := time.Now().Add(20 * time.Second); g.count(t, `SELECT count(*) FROM money_entries WHERE amount_kobo = 500000`) == 0; time.Sleep(50 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the fuel was not recorded")
		}
	}
	if n := g.count(t, `SELECT count(*) FROM stock_sales`); n != 0 {
		t.Errorf("sales: %d", n)
	}
}

// What a speech service writes is read as people type it: full stops,
// numbers in words, no commas, other signs.
func TestVoiceSaidAsHeard(t *testing.T) {
	g := saidRig(t, "ada@voicesaid2.test")
	for said, line := range map[string]string{
		"Sold 2 bags of rice for 90,000 naira cash.": "2 bags Rice, ₦90,000 in cash",
		"Cash in 50k.": "₦50,000 in",
		"Sold four mudu of garri for three thousand two hundred cash.":        "4 mudus Garri, ₦3,200",
		"Two bags of rice spoilt.":                                            "bags now",
		"Bisi is owing me 15000 for rice":                                     "₦15,000",
		"Bisi owes me ₤5,000.":                                                "₦5,000",
		"Sold one bag of rice on credit to Bisi.":                             "₦45,000 on credit",
		"Sold two bags of rice at forty-five K each. Transfer.":               "₦90,000 by transfer",
		"I went to the bank and sold the last 2 bags of rice for 90,000 cash": ": 2 bags Rice, ₦90,000",
	} {
		if v := g.say(t, g.owner, said); v["state"] != "recorded" || !strings.Contains(fmt.Sprint(v["line"]), line) {
			t.Errorf("%q: %v %v %v", said, v["state"], v["line"], v["question"])
		}
	}
	// An invoice's lines, each times how many: made, not sent.
	if v := g.say(t, g.owner, "Invoice Bisi two cakes at 5,000 and delivery 1,500."); v["state"] != "held" || !strings.Contains(fmt.Sprint(v["line"]), "₦11,500") {
		t.Errorf("invoice lines: %v %v", v["state"], v["line"])
	}
	// $ may be naira heard wrong, or may not: asked.
	before := g.books(t)
	v := g.say(t, g.owner, "Spent $5,000 on fuel")
	if v["state"] != "waiting" || g.books(t) != before {
		t.Fatalf("dollars: %v %v", v["state"], v["line"])
	}
	if v = g.answer(t, v, "yes"); v["state"] != "recorded" {
		t.Errorf("yes, naira: %v %v", v["state"], v["line"])
	}
	// What is left of a sentence is no thing sold.
	if v := g.say(t, g.owner, "Sold 2 bags of rice for 90,000 cash, not 80"); v["state"] == "recorded" {
		t.Errorf("muddled: %v", v["line"])
	}
}

// Money that came from someone is money, for what they owe, asked first;
// goods are goods (VT1 vt-received).
func TestVoiceSaidReceived(t *testing.T) {
	g := saidRig(t, "ada@voicesaid3.test")
	before := g.books(t)
	v := g.say(t, g.owner, "Received 2,000 from Bisi cash")
	if v["state"] != "waiting" || v["action"] != "owe.paid" || g.books(t) != before {
		t.Fatalf("money: %v %v %v", v["state"], v["action"], v["line"])
	}
	if v = g.answer(t, v, "yes"); v["state"] != "recorded" || !strings.Contains(fmt.Sprint(v["line"]), "Bisi owes ₦4,000") {
		t.Fatalf("yes: %v %v", v["state"], v["line"])
	}
	if v = g.say(t, g.owner, "Received 50,000 from Bisi."); v["state"] != "unsorted" || !strings.Contains(fmt.Sprint(v["question"]), "How did Bisi pay") {
		t.Errorf("how not said: %v %v", v["state"], v["question"])
	}
	if v = g.say(t, g.owner, "Received 20 cartons of Indomie"); v["state"] != "recorded" || !strings.Contains(fmt.Sprint(v["line"]), "120 cartons") {
		t.Errorf("goods: %v %v", v["state"], v["line"])
	}
	if r := taskiemSays(t, g.owner, "received 1,000 from Bisi cash"); !strings.Contains(r, "₦1,000 from Bisi") {
		t.Errorf("typed: %q", r)
	}
}

// ₦45 for a ₦45,000 bag waits, either tap recording its own figure (VT1
// vt-odd-price).
func TestVoiceSaidOddPrice(t *testing.T) {
	g := saidRig(t, "ada@voicesaid4.test")
	for i, tap := range []struct {
		label string
		kobo  int
	}{{"₦45", 4500}, {"₦45,000", 4500000}} {
		v := g.say(t, g.owner, "Yesterday I sold 1 bag of rice for 45 cash")
		choices, _ := v["choices"].([]any)
		if v["state"] != "waiting" || v["question"] != "₦45, or ₦45,000?" || len(choices) != 2 || g.count(t, `SELECT count(*) FROM stock_sales`) != i {
			t.Fatalf("asked: %v %v %v", v["state"], v["question"], choices)
		}
		c := choices[i].(map[string]any)
		if c["label"] != tap.label {
			t.Fatalf("tap %d: %v", i, c)
		}
		if v = g.answer(t, v, c["value"].(string)); v["state"] != "recorded" {
			t.Fatalf("%s: %v %v %v", tap.label, v["state"], v["line"], v["question"])
		}
		// Its own figure, and still yesterday's.
		if n := g.count(t, `SELECT count(*) FROM stock_sales WHERE amount_kobo = $1 AND sold_at < now() - interval '23 hours'`, tap.kobo); n != 1 {
			t.Errorf("%s: not in the books as said", tap.label)
		}
	}
	// A discount is the shop's own business.
	if v := g.say(t, g.owner, "Sold 2 bags of rice for 80,000 cash"); v["state"] != "recorded" {
		t.Errorf("a discount: %v %v", v["state"], v["question"])
	}
}

// "Yesterday" puts a sale, money spent and cash under yesterday; what
// cannot be put there is asked about first (VT1 vt-day).
func TestVoiceSaidDay(t *testing.T) {
	g := saidRig(t, "ada@voicesaid5.test")
	yesterday := time.Now().In(storefront.Lagos).AddDate(0, 0, -1).Format("2006-01-02")
	for _, c := range []struct{ said, q string }{
		{"Yesterday I sold 1 bag of rice for 45,000 cash", `SELECT to_char(sold_at AT TIME ZONE 'Africa/Lagos', 'YYYY-MM-DD') FROM stock_sales ORDER BY created_at DESC LIMIT 1`},
		{"Spent 5,000 on fuel yesterday", `SELECT to_char(occurred_at AT TIME ZONE 'Africa/Lagos', 'YYYY-MM-DD') FROM money_entries WHERE amount_kobo = 500000`},
		{"Cash in 50k yesterday.", `SELECT to_char(occurred_at AT TIME ZONE 'Africa/Lagos', 'YYYY-MM-DD') FROM money_entries WHERE amount_kobo = 5000000`},
	} {
		v := g.say(t, g.owner, c.said)
		if v["state"] != "recorded" || !strings.Contains(fmt.Sprint(v["line"]), "Kept under") {
			t.Errorf("%q: %v %v", c.said, v["state"], v["line"])
			continue
		}
		var day string
		if err := g.w.env.DB.Admin.QueryRow(context.Background(), c.q).Scan(&day); err != nil || day != yesterday {
			t.Errorf("%q: kept under %s (%v), not %s", c.said, day, err, yesterday)
		}
	}
	before := g.books(t)
	for _, said := range []string{"Bisi paid me 2,000 cash yesterday", "Last week I sold 1 bag of rice for 45,000 cash"} {
		v := g.say(t, g.owner, said)
		if v["state"] != "waiting" || !strings.Contains(fmt.Sprint(v["question"]), "under today") {
			t.Errorf("%q: %v %v", said, v["state"], v["question"])
		}
	}
	if g.books(t) != before {
		t.Error("recorded under today, not asked")
	}
}

// A sale on credit to a name that is not quite a customer's is asked
// about, as a debt is: no debt for a name heard wrong, nor on whoever is
// closest. Each answer records it once, on who was meant.
func TestVoiceSaidCreditWho(t *testing.T) {
	g := saidRig(t, "ada@voicesaid6.test")
	sales := func() int { t.Helper(); return g.count(t, `SELECT count(*) FROM stock_sales`) }
	labels := func(v map[string]any) string {
		var out []string
		for _, c := range v["choices"].([]any) {
			out = append(out, c.(map[string]any)["label"].(string))
		}
		return strings.Join(out, "|")
	}
	asked := func(said, question, taps string) map[string]any {
		t.Helper()
		before := g.books(t)
		v := g.say(t, g.owner, said)
		if v["state"] != "unsorted" || v["ask"] != "customer" || !strings.HasPrefix(fmt.Sprint(v["question"]), question) || labels(v) != taps {
			t.Fatalf("%q: %v %v %v %v", said, v["state"], v["ask"], v["question"], v["choices"])
		}
		if g.books(t) != before {
			t.Fatalf("%q: in the books before it was answered", said)
		}
		return v
	}
	// Not in the book, but it sounds like Bisi (VT10): offered, and here
	// typed; then someone new.
	v := asked("Sold one bag of rice on credit to BC", "Who is BC?", "Bisi|Someone new|Continue in chat")
	g.owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "Bisi"})
	if v = g.owner.voiceEnded(t, uuid.MustParse(v["id"].(string))); v["state"] != "recorded" || !strings.Contains(fmt.Sprint(v["line"]), "Bisi owes it") || sales() != 1 {
		t.Fatalf("typed Bisi: %v %v", v["state"], v["line"])
	}
	v = g.answer(t, asked("Sold 1 bag of rice on credit to Chidinma", "Who is Chidinma?", "Someone new|Continue in chat"), "new")
	if v["state"] != "recorded" || !strings.Contains(fmt.Sprint(v["line"]), "Chidinma owes it") || sales() != 2 {
		t.Fatalf("someone new: %v %v", v["state"], v["line"])
	}
	// Close to Bisi: Bisi tapped, or someone new after all.
	v = g.answer(t, asked("Sold 1 bag of rice on credit to Bissi", "Who is Bissi?", "Bisi|Someone new|Continue in chat"), "Bisi")
	if v["state"] != "recorded" || !strings.Contains(fmt.Sprint(v["line"]), "Bisi owes it") || sales() != 3 {
		t.Fatalf("Bisi tapped: %v %v", v["state"], v["line"])
	}
	v = g.answer(t, asked("Sold 1 bag of rice on credit to Bissi", "Who is Bissi?", "Bisi|Someone new|Continue in chat"), "new")
	if v["state"] != "recorded" || !strings.Contains(fmt.Sprint(v["line"]), "Bissi owes it") || sales() != 4 {
		t.Fatalf("Bissi, new: %v %v", v["state"], v["line"])
	}
	// The name itself is not asked about; an odd price is asked first, then
	// who, and neither again.
	if v = g.say(t, g.owner, "Sold 1 bag of rice on credit to Bisi"); v["state"] != "recorded" || !strings.Contains(fmt.Sprint(v["line"]), "Bisi owes it") {
		t.Fatalf("Bisi: %v %v", v["state"], v["question"])
	}
	v = g.say(t, g.owner, "Yesterday I sold 1 bag of rice for 45 on credit to Bisy")
	if v["state"] != "waiting" || v["question"] != "₦45, or ₦45,000?" {
		t.Fatalf("the price: %v %v", v["state"], v["question"])
	}
	if v = g.answer(t, v, fmt.Sprint(v["choices"].([]any)[1].(map[string]any)["value"])); v["ask"] != "customer" || !strings.HasPrefix(fmt.Sprint(v["question"]), "Who is Bisy?") {
		t.Fatalf("then who: %v %v %v", v["state"], v["question"], v["line"])
	}
	if v = g.answer(t, v, "new"); v["state"] != "recorded" || !strings.Contains(fmt.Sprint(v["line"]), "₦45,000 on credit") || !strings.Contains(fmt.Sprint(v["line"]), "Bisy owes it") || !strings.Contains(fmt.Sprint(v["line"]), "Kept under") {
		t.Fatalf("then recorded: %v %v %v", v["state"], v["question"], v["line"])
	}
	// Two that fit: which.
	for _, x := range []string{"invoice Ngozi Ade 5,000 for cake", "08031234511", "yes", "no", "invoice Ngozi Bello 5,000 for cake", "08031234522", "yes", "no"} {
		taskiemSays(t, g.owner, x)
	}
	v = g.answer(t, asked("Sold 1 bag of rice on credit to Ngozi", "Who is Ngozi?", "Ngozi Ade|Ngozi Bello|Someone new|Continue in chat"), "Ngozi Bello")
	if v["state"] != "recorded" || !strings.Contains(fmt.Sprint(v["line"]), "Ngozi Bello owes it") {
		t.Fatalf("Ngozi Bello: %v %v", v["state"], v["line"])
	}
}
