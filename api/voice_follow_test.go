//go:build e2e

package api_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// tapFor is the value of the tap whose label has.
func tapFor(t *testing.T, v map[string]any, has string) string {
	t.Helper()
	choices, _ := v["choices"].([]any)
	for _, c := range choices {
		if m := c.(map[string]any); strings.Contains(m["label"].(string), has) {
			return m["value"].(string)
		}
	}
	t.Fatalf("no tap %q: %q", has, saidText(v))
	return ""
}

func wantCame(t *testing.T, v map[string]any, state string, has ...string) {
	t.Helper()
	for _, h := range has {
		if !strings.Contains(saidText(v), h) {
			t.Fatalf("%q: %v %q, without %q", v["words"], v["state"], saidText(v), h)
		}
	}
	if v["state"] != state {
		t.Fatalf("%q: %v %q, want %s", v["words"], v["state"], saidText(v), state)
	}
}

func (g *voiceRig) ofRice(t *testing.T) int {
	t.Helper()
	return g.count(t, `SELECT count::int FROM stock_items WHERE name = 'Rice'`)
}

func (g *voiceRig) takings(t *testing.T) int {
	t.Helper()
	return g.count(t, `SELECT coalesce(sum(CASE WHEN direction = 'in' THEN amount_kobo ELSE -amount_kobo END), 0)::bigint / 100 FROM money_entries e
		WHERE e.corrects IS NULL AND NOT EXISTS (SELECT 1 FROM money_entries c WHERE c.corrects = e.id)`)
}

// "Undo that" undoes the last record, shown first, done on a tap (VT4
// vt-undo): its stock back, its money out; the first record is what is
// undone, whatever else is said before the tap.
func TestVoiceFollowUndo(t *testing.T) {
	t.Parallel()
	g := saidRig(t, "ada@follow1.test")
	stood, money := g.ofRice(t), g.takings(t)
	sale := g.say(t, g.owner, "sold 2 bags of rice for 90,000 cash")
	wantCame(t, sale, "recorded")
	v := g.say(t, g.owner, "undo that")
	wantCame(t, v, "waiting", "Undo “2 bags Rice, ₦90,000 in cash”?")
	if g.ofRice(t) != stood-2 || g.takings(t) != money+90000 {
		t.Fatal("undone before the tap")
	}
	// Another sale said before the tap: the tap is still of the first.
	other := g.say(t, g.owner, "sold 1 bag of rice for 45,000 cash")
	wantCame(t, other, "recorded")
	wantCame(t, g.answer(t, v, "yes"), "answered", "Undone: 2 bags Rice, ₦90,000 in cash.")
	if g.ofRice(t) != stood-1 || g.takings(t) != money+45000 {
		t.Fatalf("after: %d bags, ₦%d", g.ofRice(t), g.takings(t))
	}
	if was := g.owner.voiceEnded(t, uuid.MustParse(sale["id"].(string))); was["state"] != "undone" {
		t.Fatalf("the sale: %v", was["state"])
	}
	if n := g.count(t, `SELECT count(*) FROM audit_log WHERE action = 'voice.undo'`); n != 1 {
		t.Fatalf("audited %d times", n)
	}
	// By its kind, past what was said since; twice is once.
	wantCame(t, g.say(t, g.owner, "spent 5,000 on fuel"), "recorded")
	a, b := g.say(t, g.owner, "cancel that sale"), g.say(t, g.owner, "delete the last sale")
	wantCame(t, a, "waiting", "1 bag Rice, ₦45,000")
	wantCame(t, g.answer(t, b, "yes"), "answered", "Undone")
	wantCame(t, g.answer(t, a, "yes"), "answered", "undone or changed already")
	if g.ofRice(t) != stood || g.takings(t) != money-5000 {
		t.Fatalf("at the end: %d bags, ₦%d", g.ofRice(t), g.takings(t))
	}
	// A debt, and a stock change.
	debts := g.count(t, `SELECT count(*) FROM customer_invoices WHERE status <> 'void'`)
	wantCame(t, g.say(t, g.owner, "Bisi owes me 7,000"), "recorded")
	wantCame(t, g.answer(t, g.say(t, g.owner, "abeg cancel that debt"), "yes"), "answered", "Undone", "₦7,000")
	if n := g.count(t, `SELECT count(*) FROM customer_invoices WHERE status <> 'void'`); n != debts {
		t.Fatalf("debts: %d, were %d", n, debts)
	}
	wantCame(t, g.answer(t, g.say(t, g.owner, "add 5 bags of rice"), "yes"), "recorded")
	wantCame(t, g.answer(t, g.say(t, g.owner, "undo that"), "yes"), "answered", "Undone", "5 bags")
	if g.ofRice(t) != stood {
		t.Fatalf("rice: %d, was %d", g.ofRice(t), stood)
	}
}

// Theirs only, there only, for ten minutes only (VT4 vt-last).
func TestVoiceFollowWhose(t *testing.T) {
	t.Parallel()
	g := saidRig(t, "ada@follow2.test")
	o := g.owner
	wantCame(t, g.say(t, o, "sold 2 bags of rice for 90,000 cash"), "recorded")
	kemi := addMember(t, g.w.world, o, "kemif2", "owner")
	for _, said := range []string{"undo that", "what did I just record"} {
		if v := g.say(t, kemi, said); v["state"] != "answered" || strings.Contains(saidText(v), "Rice") {
			t.Errorf("another person, %q: %v %q", said, v["state"], saidText(v))
		}
	}
	wantCame(t, g.say(t, kemi, "no, it was 3 bags"), "unsorted", "nothing by voice")
	wantCame(t, g.say(t, o, "what did I just record"), "answered", "2 bags Rice, ₦90,000 in cash")
	before := g.books(t)
	if _, err := g.w.env.DB.Admin.Exec(t.Context(), `UPDATE voice_commands SET said_at = said_at - interval '11 minutes', sorted_at = sorted_at - interval '11 minutes'`); err != nil {
		t.Fatal(err)
	}
	wantCame(t, g.say(t, o, "undo that"), "answered", "last ten minutes")
	wantCame(t, g.say(t, o, "no, it was 3 bags"), "unsorted", "nothing by voice")
	wantCame(t, g.say(t, o, "same for Indomie, 2 cartons"), "unsorted", "The same as what?")
	wantCame(t, g.say(t, o, "what did I just record"), "answered", "Nothing was recorded")
	if g.books(t) != before {
		t.Fatalf("books: %s, were %s", g.books(t), before)
	}
}

// Put right (VT4 vt-correct): shown before and after, the old record
// undone and the new one made only on the tap.
func TestVoiceFollowCorrect(t *testing.T) {
	t.Parallel()
	g := saidRig(t, "ada@follow3.test")
	stood, money := g.ofRice(t), g.takings(t)
	at := func(bags, naira int) {
		t.Helper()
		if g.ofRice(t) != stood-bags || g.takings(t) != money+naira {
			t.Fatalf("%d bags out and ₦%d in, want %d and ₦%d", stood-g.ofRice(t), g.takings(t)-money, bags, naira)
		}
	}
	wantCame(t, g.say(t, g.owner, "sold 2 bags of rice for 90,000 cash"), "recorded")
	v := g.say(t, g.owner, "no, it was 3")
	wantCame(t, v, "waiting", "2 bags Rice, ₦90,000 in cash", "3 bags of rice", "₦135,000")
	at(2, 90000)
	// Its total at the same price each.
	wantCame(t, g.answer(t, v, tapFor(t, v, "₦135,000")), "recorded", "3 bags Rice, ₦135,000", "Before: 2 bags Rice, ₦90,000 in cash")
	at(3, 135000)
	// What was changed is changed again, from what it is now.
	v = g.say(t, g.owner, "sorry, make it 130k")
	wantCame(t, v, "waiting", "₦135,000", "₦130,000")
	wantCame(t, g.answer(t, v, "yes"), "recorded", "3 bags Rice, ₦130,000", "Before: 3 bags Rice, ₦135,000")
	at(3, 130000)
	// The same total as said.
	v = g.say(t, g.owner, "it was 4 bags, not 3")
	wantCame(t, g.answer(t, v, tapFor(t, v, "Yes")), "recorded", "4 bags Rice, ₦130,000")
	at(4, 130000)
	// A change to a change that waits: of the same record, the first let go.
	first := g.say(t, g.owner, "no, 125k")
	v = g.say(t, g.owner, "no, 5 bags")
	wantCame(t, v, "waiting", "Change “4 bags Rice, ₦130,000 in cash”", "5 bags", "₦125,000")
	if was := g.owner.voiceEnded(t, uuid.MustParse(first["id"].(string))); was["state"] != "nothing" {
		t.Fatalf("the first change: %v", was["state"])
	}
	wantCame(t, g.answer(t, v, "yes"), "recorded", "5 bags Rice, ₦125,000")
	at(5, 125000)
	// Then undone: neither is left.
	wantCame(t, g.answer(t, g.say(t, g.owner, "undo that"), "yes"), "answered", "5 bags Rice")
	at(0, 0)
	// Money spent.
	wantCame(t, g.say(t, g.owner, "spent 5,000 on fuel"), "recorded")
	v = g.say(t, g.owner, "change that to 6,000")
	wantCame(t, v, "waiting", "₦5,000", "₦6,000")
	wantCame(t, g.answer(t, v, "yes"), "recorded", "₦6,000 out")
	at(0, -6000)
	// Left as it is.
	v = g.say(t, g.owner, "no, it was 7k")
	wantCame(t, v, "waiting", "₦7,000")
	wantCame(t, g.say(t, g.owner, "cancel that"), "answered", "Left as it was", "₦6,000")
	at(0, -6000)
	// All of it said again.
	wantCame(t, g.say(t, g.owner, "sold 1 bag of rice for 45,000 cash"), "recorded")
	v = g.say(t, g.owner, "sorry, I sold 2 bags of rice for 88k transfer")
	wantCame(t, v, "waiting", "1 bag Rice, ₦45,000", "₦88,000")
	at(1, 39000)
}

// Cash to transfer, to credit, and to someone new, asked who first.
func TestVoiceFollowPaidHow(t *testing.T) {
	t.Parallel()
	g := saidRig(t, "ada@follow4.test")
	stood, money := g.ofRice(t), g.takings(t)
	wantCame(t, g.say(t, g.owner, "sold 2 bags of rice for 90,000 cash"), "recorded")
	v := g.say(t, g.owner, "it was on credit to Bisi, not cash")
	wantCame(t, v, "waiting", "2 bags Rice, ₦90,000 in cash", "credit to Bisi")
	wantCame(t, g.answer(t, v, "yes"), "recorded", "on credit", "Before: 2 bags Rice, ₦90,000 in cash")
	if g.ofRice(t) != stood-2 || g.takings(t) != money {
		t.Fatalf("on credit: %d bags, ₦%d", g.ofRice(t), g.takings(t)-money)
	}
	owes := g.count(t, `SELECT coalesce(sum(total_kobo), 0)::bigint / 100 FROM customer_invoices WHERE status <> 'void'`)
	v = g.say(t, g.owner, "no, she paid cash")
	wantCame(t, g.answer(t, v, "yes"), "recorded", "₦90,000 in cash")
	if n := g.count(t, `SELECT coalesce(sum(total_kobo), 0)::bigint / 100 FROM customer_invoices WHERE status <> 'void'`); n != owes-90000 || g.takings(t) != money+90000 {
		t.Fatalf("back to cash: %d owed, was %d; ₦%d", n, owes, g.takings(t)-money)
	}
	// To someone not in the book: who is asked, the old sale still there.
	v = g.say(t, g.owner, "sorry, it was on credit to Zainab")
	wantCame(t, v, "waiting", "Change", "Zainab")
	v = g.answer(t, v, "yes")
	wantCame(t, v, "unsorted", "Zainab", "Changing")
	for _, c := range v["choices"].([]any) {
		if strings.Contains(c.(map[string]any)["label"].(string), "Continue") {
			t.Fatal("a change is offered in the chat, where the old record would stay")
		}
	}
	if g.takings(t) != money+90000 {
		t.Fatal("undone before who it is was answered")
	}
	wantCame(t, g.answer(t, v, tapFor(t, v, "Someone new")), "recorded", "on credit")
	if n := g.count(t, `SELECT count(*) FROM customer_invoices WHERE status <> 'void' AND total_kobo = 9000000`); n != 1 {
		t.Fatalf("Zainab's debts: %d", n)
	}
	if g.ofRice(t) != stood-2 || g.takings(t) != money {
		t.Fatalf("to Zainab: %d bags, ₦%d", stood-g.ofRice(t), g.takings(t)-money)
	}
}

// Never undone this way: what was sent, paid out, paid on or counted since
// (VT4 vt-undo).
func TestVoiceFollowNever(t *testing.T) {
	t.Parallel()
	g := saidRig(t, "ada@follow5.test")
	o := g.owner
	wantCame(t, g.say(t, o, "sold 2 bags of rice for 90,000 cash"), "recorded")
	wantCame(t, g.say(t, o, "there are 90 bags of rice left"), "recorded")
	for _, said := range []string{"cancel that sale", "no, the sale was wrong, cancel that sale"} {
		v := g.say(t, o, said)
		if v["state"] == "waiting" || g.ofRice(t) != 90 {
			t.Fatalf("%q: %v %q, %d bags", said, v["state"], saidText(v), g.ofRice(t))
		}
	}
	wantCame(t, g.say(t, o, "cancel that sale"), "answered", "Rice was counted after that", "Stock")
	// The Undo button says the same.
	var sale string
	if err := g.w.env.DB.Admin.QueryRow(t.Context(), `SELECT id::text FROM voice_commands WHERE made_kind = 'sale'`).Scan(&sale); err != nil {
		t.Fatal(err)
	}
	o.must(409, "POST", "/v1/voice/commands/"+sale+"/undo", nil)
	// The count itself is undone, and then the sale can be.
	v := g.say(t, o, "undo that")
	wantCame(t, v, "waiting", "90")
	wantCame(t, g.answer(t, v, "yes"), "answered", "Undone")
	if g.ofRice(t) != 98 {
		t.Fatalf("the count undone: %d bags", g.ofRice(t))
	}
	v = g.say(t, o, "cancel that sale")
	wantCame(t, v, "waiting")
	wantCame(t, g.answer(t, v, "yes"), "answered", "Undone")
	if g.ofRice(t) != 100 {
		t.Fatalf("%d bags", g.ofRice(t))
	}
	// A debt paid on since.
	wantCame(t, g.say(t, o, "sold 1 bag of rice for 45,000 on credit to Bisi"), "recorded")
	wantCame(t, g.say(t, o, "Bisi paid 51,000 cash"), "recorded")
	wantCame(t, g.say(t, o, "cancel that sale"), "answered", "paid or changed since")
	// What was made nothing of here: said so, never the one before it.
	v = g.say(t, o, "change the price of rice to 50,000")
	wantCame(t, v, "waiting")
	wantCame(t, g.answer(t, v, "yes"), "recorded")
	wantCame(t, g.say(t, o, "undo that"), "answered", "can't undo that one by voice")
}

// An invoice made and held is changed, and still held; one sent is not.
func TestVoiceFollowInvoice(t *testing.T) {
	t.Parallel()
	g := saidRig(t, "ada@follow6.test")
	o := g.owner
	n := g.count(t, `SELECT count(*) FROM customer_invoices WHERE status <> 'void'`)
	v := g.say(t, o, "invoice Bisi 20,000 for cake")
	wantCame(t, v, "held", "₦20,000")
	c := g.say(t, o, "no, it was 25,000")
	wantCame(t, c, "waiting", "₦20,000", "₦25,000")
	c = g.answer(t, c, "yes")
	wantCame(t, c, "held", "₦25,000", "Before")
	if m := g.count(t, `SELECT count(*) FROM customer_invoices WHERE status <> 'void'`); m != n+1 {
		t.Fatalf("%d invoices, want %d", m, n+1)
	}
	if m := g.count(t, `SELECT count(*) FROM customer_invoices WHERE status = 'draft' AND total_kobo = 2500000`); m != 1 {
		t.Fatalf("not held as made: %d", m)
	}
	if _, err := g.w.env.DB.Admin.Exec(t.Context(), `UPDATE customer_invoices SET sent_at = now(), status = 'sent' WHERE total_kobo = 2500000`); err != nil {
		t.Fatal(err)
	}
	wantCame(t, g.say(t, o, "undo that"), "answered", "was sent already")
	wantCame(t, g.say(t, o, "no, it was 30,000"), "answered", "was sent already")
}

// Two things in one recording: which is asked; one of them by its kind,
// what it says, or both.
func TestVoiceFollowTwo(t *testing.T) {
	t.Parallel()
	g := saidRig(t, "ada@follow7.test")
	stood, money := g.ofRice(t), g.takings(t)
	say := func() {
		t.Helper()
		g.say(t, g.owner, "sold 2 bags of rice for 90,000 cash and spent 5,000 on fuel")
		// The second thing is read just after the first.
		for end := time.Now().Add(10 * time.Second); g.takings(t) != money+85000 && time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		}
		if g.takings(t) != money+85000 {
			t.Fatalf("both: ₦%d", g.takings(t)-money)
		}
	}
	say()
	v := g.say(t, g.owner, "undo that")
	wantCame(t, v, "unsorted", "Which one", "₦90,000", "₦5,000", "Both")
	wantCame(t, g.answer(t, v, tapFor(t, v, "₦5,000")), "answered", "Undone: ₦5,000 out, Fuel.")
	if g.takings(t) != money+90000 {
		t.Fatalf("the fuel: ₦%d", g.takings(t)-money)
	}
	// A change goes to the one it fits.
	wantCame(t, g.answer(t, g.say(t, g.owner, "undo that"), "yes"), "answered", "Rice")
	say()
	v = g.say(t, g.owner, "no, 3 bags")
	wantCame(t, v, "waiting", "3 bags of rice")
	v = g.say(t, g.owner, "undo both")
	wantCame(t, v, "waiting", "Rice", "Fuel")
	wantCame(t, g.answer(t, v, "yes"), "answered", "Rice", "Fuel")
	if g.takings(t) != money || g.ofRice(t) != stood {
		t.Fatalf("both undone: ₦%d, %d bags", g.takings(t)-money, stood-g.ofRice(t))
	}
}

// Again, for something else (VT4 vt-again): shown first, nothing undone.
func TestVoiceFollowAgain(t *testing.T) {
	t.Parallel()
	g := saidRig(t, "ada@follow8.test")
	money := g.takings(t)
	wantCame(t, g.say(t, g.owner, "sold 2 bags of rice for 90,000 cash"), "recorded")
	v := g.say(t, g.owner, "same thing for Indomie, 2 cartons")
	wantCame(t, v, "waiting", "2 cartons Indomie", "₦18,000")
	wantCame(t, g.answer(t, v, "yes"), "recorded", "2 cartons Indomie, ₦18,000 in cash")
	if g.takings(t) != money+108000 {
		t.Fatalf("₦%d", g.takings(t)-money)
	}
	wantCame(t, g.say(t, g.owner, "what did I just record"), "answered", "Indomie", "Rice")
	wantCame(t, g.say(t, g.owner, "spent 5,000 on fuel"), "recorded")
	v = g.say(t, g.owner, "same for diesel, 7k")
	wantCame(t, v, "waiting", "₦7,000", "iesel")
}

// What waits for an amount is finished by the next thing said.
func TestVoiceFollowAnswers(t *testing.T) {
	t.Parallel()
	g := saidRig(t, "ada@follow9.test")
	money := g.takings(t)
	v := g.say(t, g.owner, "I spent money on fuel")
	if v["state"] == "recorded" {
		t.Fatalf("%q", saidText(v))
	}
	half := g.say(t, g.owner, "spent on diesel")
	wantCame(t, half, "unsorted")
	wantCame(t, g.say(t, g.owner, "it was 5,000"), "answered", "₦5,000", "iesel")
	if g.takings(t) != money-5000 {
		t.Fatalf("₦%d", g.takings(t)-money)
	}
	if was := g.owner.voiceEnded(t, uuid.MustParse(half["id"].(string))); was["state"] != "recorded" {
		t.Fatalf("the half said: %v", was["state"])
	}
	// Something wrong, not said what: asked, then changed.
	v = g.say(t, g.owner, "that was wrong")
	wantCame(t, v, "unsorted", "What should change", "₦5,000")
	g.owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "6,000"})
	v = g.owner.voiceEnded(t, uuid.MustParse(v["id"].(string)))
	wantCame(t, v, "waiting", "₦6,000")
}

// One who may not undo it is refused, whoever tapped.
func TestVoiceFollowRights(t *testing.T) {
	t.Parallel()
	g := saidRig(t, "ada@follow10.test")
	o := g.owner
	kemi := addMember(t, g.w.world, o, "kemif10", "owner")
	wantCame(t, g.say(t, kemi, "sold 2 bags of rice for 90,000 cash"), "recorded")
	v := g.say(t, kemi, "undo that")
	wantCame(t, v, "waiting")
	before := g.books(t)
	o.must(201, "PUT", "/v1/roles/looker", map[string]any{"permissions": []string{"payroll.prepare"}})
	var id string
	if err := g.w.env.DB.Admin.QueryRow(t.Context(), `SELECT id::text FROM users WHERE email = 'kemif10@acme.test'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	o.must(201, "POST", "/v1/members", map[string]any{"email": "kemif10@acme.test", "roles": []string{"looker"}})
	o.must(204, "DELETE", "/v1/members/"+id+"/roles/owner", nil)
	wantCame(t, g.answer(t, v, "yes"), "answered", "can't undo that one")
	if g.books(t) != before {
		t.Fatalf("books: %s, were %s", g.books(t), before)
	}
}

// A count is put right by the right count, and undone when it is of one
// thing: what it was before it is back.
func TestVoiceFollowCount(t *testing.T) {
	t.Parallel()
	g := saidRig(t, "ada@follow11.test")
	wantCame(t, g.say(t, g.owner, "there are 90 bags of rice left"), "recorded")
	v := g.say(t, g.owner, "no, it was 95")
	wantCame(t, v, "waiting", "90", "95")
	wantCame(t, g.answer(t, v, "yes"), "recorded", "95")
	if g.ofRice(t) != 95 {
		t.Fatalf("%d bags", g.ofRice(t))
	}
	wantCame(t, g.answer(t, g.say(t, g.owner, "undo that"), "yes"), "answered", "Undone")
	if g.ofRice(t) != 100 {
		t.Fatalf("undone: %d bags", g.ofRice(t))
	}
	// The same as there was: nothing to undo, and never said undone.
	wantCame(t, g.say(t, g.owner, "there are 100 bags of rice left"), "recorded")
	wantCame(t, g.say(t, g.owner, "undo that"), "answered", "can't undo that count")
}

// Said with something else, of another day, on credit with a part paid.
func TestVoiceFollowKeeps(t *testing.T) {
	t.Parallel()
	g := saidRig(t, "ada@follow12.test")
	stood, money := g.ofRice(t), g.takings(t)
	// The day it was said to be of stays.
	wantCame(t, g.say(t, g.owner, "yesterday I sold 2 bags of rice for 90,000 cash"), "recorded", "Kept under")
	v := g.say(t, g.owner, "sorry, 80,000")
	wantCame(t, v, "waiting", "₦80,000", "yesterday")
	wantCame(t, g.answer(t, v, "yes"), "recorded", "₦80,000")
	if n := g.count(t, `SELECT count(*) FROM money_entries e WHERE amount_kobo = 8000000 AND occurred_at < now() - interval '20 hours'`); n != 1 {
		t.Fatalf("not under yesterday: %d", n)
	}
	wantCame(t, g.answer(t, g.say(t, g.owner, "undo that"), "yes"), "answered", "Undone")
	// Undone and said again, in one go.
	wantCame(t, g.say(t, g.owner, "sold 2 bags of rice for 90,000 cash"), "recorded")
	v = g.say(t, g.owner, "cancel that sale and record 3 bags of rice for 135k transfer")
	if v["state"] == "recorded" || g.ofRice(t) != stood-2 {
		t.Fatalf("%v %q", v["state"], saidText(v))
	}
	wantCame(t, v, "waiting", "2 bags Rice", "₦135,000")
	// What waits is never said to be so already; left, the sale stands.
	wantCame(t, g.say(t, g.owner, "no, it was 3 bags"), "answered", "waits for your yes", "not recorded yet")
	wantCame(t, g.say(t, g.owner, "cancel that"), "answered", "Left as it was")
	if g.ofRice(t) != stood-2 {
		t.Fatalf("left: %d bags", stood-g.ofRice(t))
	}
	// With another record after it: each is read.
	v = g.say(t, g.owner, "No, it was 3 bags. Spent 5,000 on fuel.")
	wantCame(t, v, "waiting", "3 bags of rice")
	for end := time.Now().Add(10 * time.Second); g.takings(t) != money+85000 && time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
	}
	if g.takings(t) != money+85000 {
		t.Fatalf("the fuel said with it: ₦%d", g.takings(t)-money)
	}
	wantCame(t, g.answer(t, v, "yes"), "recorded", "3 bags Rice")
	// A sale on credit, some of it paid: the part stays.
	wantCame(t, g.say(t, g.owner, "sold 1 bag of rice for 45,000 on credit to Bisi, paid 20,000 cash"), "recorded")
	paid := func() int {
		return g.count(t, `SELECT coalesce(sum(p.amount_kobo), 0)::bigint / 100 FROM customer_invoice_payments p WHERE p.undoes IS NULL AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id)`)
	}
	was := paid()
	v = g.say(t, g.owner, "no, it was 50,000")
	wantCame(t, v, "waiting", "₦50,000", "₦20,000")
	wantCame(t, g.answer(t, v, "yes"), "recorded", "Before")
	if paid() != was {
		t.Fatalf("paid ₦%d, was ₦%d", paid(), was)
	}
}

// Words only shaped like these are read as they always were.
func TestVoiceFollowNotThese(t *testing.T) {
	t.Parallel()
	g := saidRig(t, "ada@follow13.test")
	wantCame(t, g.say(t, g.owner, "sold 2 bags of rice for 90,000 cash"), "recorded")
	before := g.books(t)
	for _, said := range []string{"it was a good day", "no sale today", "sorry I am late", "na so", "no light since morning", "it was nice to see 3 people", "cancel the meeting"} {
		v := g.say(t, g.owner, said)
		if s := saidText(v); strings.Contains(s, "Change “") || strings.Contains(s, "Undo “") || strings.Contains(s, "2 bags") {
			t.Errorf("%q: %v %q", said, v["state"], s)
		}
	}
	if g.books(t) != before {
		t.Fatalf("books: %s, were %s", g.books(t), before)
	}
	// The same said again after "no" is a change; without it, another sale.
	wantCame(t, g.say(t, g.owner, "I sold 1 bag of rice for 45,000 cash"), "recorded")
	wantCame(t, g.say(t, g.owner, "no, I sold 4 bags of rice for 180,000 cash"), "waiting", "1 bag Rice", "4 bags")
}
