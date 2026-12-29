//go:build e2e

package api_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Said in people's own words, typed or by voice, the day's money, sales
// and debts are kept and asked for (docs/spec/voice.md §42, VT3).
func TestEverydayWordsTyped(t *testing.T) {
	g := saidRig(t, "ada@everyday1.test")
	o := g.owner
	has := func(say string, want ...string) string {
		t.Helper()
		got := taskiemSays(t, o, say)
		for _, x := range want {
			if !strings.Contains(got, x) {
				t.Errorf("%q: no %q in %q", say, x, got)
			}
		}
		return got
	}
	// Typed, it is shown first; said, it is kept at once.
	n := g.count(t, `SELECT count(*) FROM money_entries`)
	has("I buy fuel 5k", `"amount_kobo":500000`, `"what":"fuel"`)
	if g.count(t, `SELECT count(*) FROM money_entries`) != n {
		t.Fatal("recorded before it was agreed")
	}
	if v := g.say(t, o, "I buy fuel 5k"); v["state"] != "recorded" {
		t.Fatalf("said: %v %v", v["state"], v["line"])
	}
	if g.count(t, `SELECT count(*) FROM money_entries WHERE direction = 'out' AND amount_kobo = 500000`) != 1 {
		t.Fatal("fuel not recorded")
	}
	has("Rice, one bag, forty-five thousand, cash", "Sold 1 bag Rice", "₦45,000")
	has("yes")

	has("wetin we sell today", "Sales today: ₦50,000", "Rice: 1 bag, ₦45,000")
	has("how much enter today", "Today, ₦45,000 came in.", "Cash ₦45,000")
	has("who paid me today", "Today, ₦45,000 came in. Payments: 1.")
	has("how much have we spent on fuel this week", "This week you spent ₦5,000 on fuel. Payments: 1.")
	has("how much cash dey inside the till", "₦45,000 in, ₦0 out", "₦5,000 spent today")
	has("what's my balance", "can't see the balance")

	// What it lacks is asked, with how to say it again.
	has("pay my NEPA bill", "meter number", "Say it like")
	has("create an invoice for 60k", "Who is the ₦60,000 invoice for?", "Say it like")

	// Everyone who owes, shown with how much, and reminded on Yes.
	outbox := func() int { return g.count(t, `SELECT count(*) FROM audit_log WHERE action = 'invoice.balance_sent'`) }
	before := outbox()
	has("remind everybody owing me", "Remind everyone who owes you? 1 in all, owing ₦6,000", "Bisi")
	if outbox() != before {
		t.Fatal("reminded before Yes")
	}
	has("yes", "Reminded: 1.")
	if outbox() == before {
		t.Fatal("no reminder sent")
	}

	// A member who may not see the money is not told it.
	o.must(201, "PUT", "/v1/roles/packer", map[string]any{"permissions": []string{"payroll.prepare"}})
	v := addMember(t, g.w.world, o, "vic", "packer")
	for _, q := range []string{"how much enter today", "who paid me today", "how much cash is in the till", "wetin we sell today", "how much Bisi dey owe me"} {
		if got := taskiemSays(t, v, q); strings.Contains(got, "₦") {
			t.Errorf("%q answered to one who may not see money: %q", q, got)
		}
	}
}

// Questions about the money: profit as Money shows it, spending on one
// thing with no "how much", tax, and where the statement is.
func TestEverydayMoneyAsked(t *testing.T) {
	g := saidRig(t, "ada@asked.test")
	o := g.owner
	has := func(say string, want ...string) {
		t.Helper()
		got := taskiemSays(t, o, say)
		for _, x := range want {
			if !strings.Contains(got, x) {
				t.Errorf("%q: no %q in %q", say, x, got)
			}
		}
	}
	o.must(201, "POST", "/v1/money/entries", map[string]any{"kind": "expense", "amount_kobo": 500000, "description": "fuel"}, "Idempotency-Key", "f1")
	o.must(201, "POST", "/v1/money/entries", map[string]any{"kind": "cash", "direction": "in", "amount_kobo": 4500000, "description": "sales"}, "Idempotency-Key", "c1")
	has("spent on fuel this week", "This week you spent ₦5,000 on fuel. Payments: 1.")
	has("how much profit did we make this month", "This month you made a profit of ₦40,000: ₦45,000 came in, less ₦5,000", "₦0 in fees")
	has("my profit last month", "Last month no money came in or went out")
	has("how much tax should I pay", "can't work out tax yet")
	has("my statement for this month", "Transactions page", "/money/transactions")

	o.must(201, "PUT", "/v1/roles/packer", map[string]any{"permissions": []string{"payroll.prepare"}})
	if got := taskiemSays(t, addMember(t, g.w.world, o, "vic", "packer"), "how much profit did we make"); strings.Contains(got, "₦") {
		t.Errorf("profit told to one who may not see money: %q", got)
	}
}

// Sold, some of it paid at once and the rest owed: the debt is the rest,
// the cash is in, and Undo takes all of it back.
func TestEverydayPartPaidSale(t *testing.T) {
	g := saidRig(t, "ada@everyday2.test")
	o := g.owner
	start := g.books(t)
	v := g.say(t, o, "Bisi bought 2 bags of rice, she paid 50k and will pay the balance on Friday")
	if v["state"] != "waiting" || g.books(t) != start {
		t.Fatalf("not shown first: %v %v", v["state"], v["line"])
	}
	v = g.answer(t, v, "yes")
	if v["state"] != "recorded" || v["can_undo"] != true {
		t.Fatalf("after Yes: %v %v %v", v["state"], v["reason"], v["can_undo"])
	}
	owed := func() int {
		return g.count(t, `SELECT COALESCE(sum(total_kobo - paid_kobo), 0)::int FROM customer_invoices WHERE status IN ('recorded', 'sent', 'part_paid', 'overdue')`)
	}
	cash := func() int {
		return g.count(t, `SELECT count(*) FROM money_entries e WHERE direction = 'in' AND amount_kobo = 5000000 AND corrects IS NULL AND NOT EXISTS (SELECT 1 FROM money_entries c WHERE c.corrects = e.id)`)
	}
	if owed() != 600000+4000000 || cash() != 1 {
		t.Fatalf("owed %d, cash entries %d", owed(), cash())
	}
	// Today's, not last Friday's.
	if g.count(t, `SELECT count(*) FROM stock_sales WHERE sold_at > now() - interval '1 hour'`) != 1 {
		t.Fatal("kept under another day")
	}
	id := uuid.MustParse(v["id"].(string))
	if u := o.must(200, "POST", "/v1/voice/commands/"+id.String()+"/undo", nil); u["state"] != "undone" {
		t.Fatalf("undo: %v", u)
	}
	if owed() != 600000 || cash() != 0 {
		t.Fatalf("after Undo: owed %d, cash entries %d", owed(), cash())
	}

	// By transfer the money is not seen yet: the whole is owed, and said.
	v = g.say(t, o, "Bisi took 1 bag of rice, she transferred 20k, she will bring the balance tomorrow")
	if v["state"] != "waiting" || !strings.Contains(saidText(v), "₦45,000 on credit to Bisi? The ₦20,000 by transfer is not taken off yet") {
		t.Errorf("part by transfer: %v %q", v["state"], saidText(v))
	}

	// Paid more since: the sale is no longer undone as one.
	v = g.answer(t, g.say(t, o, "Bisi bought 2 bags of rice, she paid 50k cash and will pay the balance on Friday"), "yes")
	taskiemSays(t, o, "Bisi paid 46,000 cash")
	taskiemSays(t, o, "yes")
	if got := o.voiceEnded(t, uuid.MustParse(v["id"].(string))); got["can_undo"] != false {
		t.Errorf("undoable after more was paid: %v", got["can_undo"])
	}
}

// What was read as another record, or a new one, before VT3.
func TestEverydayRightRecord(t *testing.T) {
	g := saidRig(t, "ada@everyday3.test")
	o := g.owner
	for _, x := range []struct{ say, action string }{
		{"Bisi just give me two thousand from the money wey she dey owe, na cash.", "owe.paid"},
		{"She finally cleared it, Bisi, all six thousand, cash in my hand.", "owe.paid"},
		{"That one thousand naira invoice, Bisi has settled it, cash.", "owe.paid"},
	} {
		start := g.books(t)
		v := g.say(t, o, x.say)
		if v["action"] != x.action || v["state"] != "waiting" || g.books(t) != start {
			t.Errorf("%q: %v %v %q", x.say, v["state"], v["action"], v["line"])
		}
	}
	// A list of what was spent is each its own.
	v := g.say(t, o, "today's expenses, transport 3k, lunch for the girls 4,500")
	if v["parts"] != float64(2) {
		t.Errorf("two things spent, read as %v: %v", v["parts"], v["line"])
	}
	// Something new to count asks whether it is sold; eaten is taken off.
	v = g.say(t, o, "I want to start counting Milo, 20 tins")
	if v["state"] != "unsorted" || !strings.Contains(saidText(v), "Milo is new: 20 tins. Do you sell it?") {
		t.Errorf("new: %v %q", v["state"], saidText(v))
	}
	v = g.say(t, o, "we ate 1 carton of indomie")
	if v["state"] != "waiting" || v["action"] != "stock.adjust" || !strings.Contains(saidText(v), "by -1 carton") {
		t.Errorf("eaten: %v %v %q", v["state"], v["action"], saidText(v))
	}
	// Only one who owes is reminded to pay.
	if v = g.say(t, o, "remind Bisi"); v["state"] != "held" || v["action"] != "owe.send" {
		t.Errorf("remind one: %v %v", v["state"], v["action"])
	}
	if v = g.say(t, o, "remind Chuks"); v["state"] == "held" {
		t.Errorf("reminded one who owes nothing: %q", saidText(v))
	}
	// A number asked for is put with what was said.
	v = g.say(t, o, "recharge my phone with 1000")
	if v["state"] != "unsorted" || !strings.Contains(saidText(v), "Which phone number is the ₦1,000 airtime for?") {
		t.Fatalf("whose phone: %v %q", v["state"], saidText(v))
	}
	v = g.answer(t, v, "08031234567")
	if v["action"] != "bills.buy" || strings.Contains(saidText(v), "Which phone number") {
		t.Errorf("answered: %v %v %q", v["state"], v["action"], saidText(v))
	}
}

// Who sold what is each person's own sales, never the whole shop's as
// though one person's.
func TestEverydayWhoSold(t *testing.T) {
	g := saidRig(t, "ada@everyday4.test")
	o := g.owner
	g.say(t, o, "sold 1 bag of rice for 45,000 cash")
	g.say(t, o, "spent 5,000 on fuel")
	for _, x := range []struct{ say, has string }{
		{"who sold the most today", "1. Owner: ₦45,000 (1)"},
		{"what did Owner sell today", "1. Owner: ₦45,000 (1)"},
		{"what did Owner sell yesterday", "Yesterday, Owner recorded no sale."},
		{"how much did Tunde sell this week", "No one called Tunde is on your team here"},
		{"biggest spending this month", "Fuel"},
	} {
		if got := taskiemSays(t, o, x.say); !strings.Contains(got, x.has) || strings.Contains(x.has, "No one") && strings.Contains(got, "₦") {
			t.Errorf("%q: %q", x.say, got)
		}
	}
	o.must(201, "PUT", "/v1/roles/packer", map[string]any{"permissions": []string{"payroll.prepare"}})
	v := addMember(t, g.w.world, o, "vic", "packer")
	if got := taskiemSays(t, v, "who sold the most today"); strings.Contains(got, "₦") {
		t.Errorf("told to one who may not see sales: %q", got)
	}
}
