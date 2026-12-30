//go:build e2e

package api_test

import (
	"strings"
	"testing"
	"time"
)

// flow says each thing in turn, "=label" being a tap, and checks how each
// came: its state, and what it shows.
func (g *voiceRig) flow(t *testing.T, steps ...[]string) {
	t.Helper()
	var last map[string]any
	for _, s := range steps {
		said, state, has := s[0], s[1], s[2:]
		if label, tap := strings.CutPrefix(said, "="); tap {
			last = g.answer(t, last, tapFor(t, last, label))
		} else {
			last = g.say(t, g.owner, said)
		}
		wantCame(t, last, state, has...)
	}
}

// What is said alone answers what waits (VT4): a yes, a no, a figure, a
// name, how it was paid.
func TestVoiceReplySaid(t *testing.T) {
	t.Parallel()
	g := saidRig(t, "ada@reply1.test")
	stood, money := g.ofRice(t), g.takings(t)
	g.flow(t, []string{"sold 2 bags of rice for 90,000 cash", "recorded", "₦90,000"},
		[]string{"undo that", "waiting", "Rice"},
		[]string{"no", "answered"})
	if g.ofRice(t) != stood-2 || g.takings(t) != money+90000 {
		t.Fatalf("a no undid it: %d bags, ₦%d", stood-g.ofRice(t), g.takings(t)-money)
	}
	g.flow(t, []string{"undo that", "waiting", "Rice"}, []string{"yes", "answered", "Undone"})
	if g.ofRice(t) != stood || g.takings(t) != money {
		t.Fatalf("a yes undid nothing: %d bags, ₦%d", stood-g.ofRice(t), g.takings(t)-money)
	}
	g.flow(t, []string{"spent money on fuel", "unsorted", "How much"},
		[]string{"5,000", "answered", "₦5,000", "Fuel"})
	if g.takings(t) != money-5000 {
		t.Fatalf("the fuel: ₦%d", g.takings(t)-money)
	}
	g.flow(t, []string{"I sold 2 bags of rice for 90,000 and gave 5k discount", "unsorted", "₦85,000"},
		[]string{"85,000", "answered", "₦85,000 in cash"},
		[]string{"sold 2 bags of rice, cash 50k transfer 40k", "unsorted", "paid one way"},
		[]string{"=All as transfer", "recorded", "₦90,000", "transfer"})
}

// A short correction is of the record it speaks of (VT4).
func TestVoiceReplyFix(t *testing.T) {
	t.Parallel()
	g := saidRig(t, "ada@reply2.test")
	stood := g.ofRice(t)
	g.flow(t, []string{"spent 5,000 on fuel", "recorded", "Fuel"},
		[]string{"no it was diesel", "waiting", "diesel"},
		[]string{"yes", "answered", "Diesel"},
		[]string{"sold 1 bag of rice for 45,000 cash", "recorded", "₦45,000"},
		[]string{"make it two", "waiting", "2 bags"},
		[]string{"=₦90,000", "recorded", "2 bags"})
	if g.ofRice(t) != stood-2 {
		t.Fatalf("made two: %d bags", stood-g.ofRice(t))
	}
	g.flow(t, []string{"wrong", "unsorted", "change"})
}

// A count put right after a sale keeps the sale (VT4).
func TestVoiceReplyCount(t *testing.T) {
	t.Parallel()
	g := saidRig(t, "ada@reply3.test")
	g.flow(t, []string{"we counted 20 bags of rice", "recorded", "20 bags"},
		[]string{"sold 2 bags of rice for 90,000 cash", "recorded", "₦90,000"},
		[]string{"no, the count was 25 bags", "waiting", "25 then, 2 less since: 23 now"},
		[]string{"yes", "answered", "23 bags"})
	if n := g.ofRice(t); n != 23 {
		t.Fatalf("%d bags, want 23", n)
	}
	// The thing named, not the newest record.
	g.flow(t, []string{"sold 2 cartons of indomie for 18,000 cash", "recorded", "₦18,000"},
		[]string{"sold 1 bag of rice for 45,000 cash", "recorded", "₦45,000"},
		[]string{"no it was 25 cartons of indomie", "waiting", "Change “2 cartons Indomie"})
}

// A sale on credit to someone new is recorded once the person is made, and
// what spoiled once its Yes is tapped: neither asks the same again.
func TestVoiceReplyLoop(t *testing.T) {
	t.Parallel()
	g := saidRig(t, "ada@reply4.test")
	stood := g.ofRice(t)
	v := g.say(t, g.owner, "2 bags of rice got spoiled")
	if v["state"] == "waiting" {
		v = g.answer(t, v, "yes")
	}
	if wantCame(t, v, "recorded"); g.ofRice(t) != stood-2 {
		t.Fatalf("spoiled: %d bags", stood-g.ofRice(t))
	}
	v = g.say(t, g.owner, "sold 1 bag of rice to Musa on credit for 45,000")
	for i := 0; i < 3 && v["state"] != "recorded"; i++ {
		to := "yes"
		for _, c := range anyList(v["choices"]) {
			if m := c.(map[string]any); strings.HasPrefix(m["label"].(string), "Someone new") {
				to = m["value"].(string)
			}
		}
		v = g.answer(t, v, to)
	}
	wantCame(t, v, "recorded", "₦45,000")
	if g.ofRice(t) != stood-3 {
		t.Fatalf("to Musa: %d bags", stood-g.ofRice(t))
	}
}

// Both of two sales in one sentence are recorded.
func TestVoiceTwoOfOne(t *testing.T) {
	t.Parallel()
	g := saidRig(t, "ada@reply5.test")
	of := func() int { return g.count(t, `SELECT count::int FROM stock_items WHERE name = 'Indomie'`) }
	stood := of()
	g.flow(t, []string{"I sold 2 cartons of indomie in the morning and 3 in the afternoon", "recorded", "2 cartons"})
	for end := time.Now().Add(10 * time.Second); of() != stood-5 && time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
	}
	if of() != stood-5 {
		t.Fatalf("%d cartons sold, want 5", stood-of())
	}
}
