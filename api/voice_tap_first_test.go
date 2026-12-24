//go:build e2e

package api_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

// tapYes taps Yes on what a said command asked, and gives what came of it.
func tapYes(t *testing.T, c *client, v map[string]any) map[string]any {
	t.Helper()
	id := v["id"].(string)
	c.must(200, "POST", "/v1/voice/commands/"+id+"/answer", map[string]any{"value": "yes"})
	return c.voiceEnded(t, uuid.MustParse(id))
}

// A command that acts typed with no question waits for a tap when said:
// it may have been heard wrong (VT2, chat_said.go).
func TestVoiceTapFirstRiders(t *testing.T) {
	t.Parallel()
	w, ada, _, _, _ := linkedRider(t)
	rv := newRiderVoice(w)
	ref := w.order(t, "none")
	offers := func() int {
		return countOf(t, w, `SELECT count(*) FROM deliveries WHERE rider_id IS NOT NULL AND status IN ('offered', 'accepted')`)
	}
	riders := func() int { return countOf(t, w, `SELECT count(*) FROM riders`) }
	for _, x := range []struct {
		say, ask string
		count    func() int
		by       int
	}{
		{"order " + ref + " to Musa", "Offer order " + ref + " to Musa?", offers, 1},
		{"release " + ref, "Take order " + ref + " back from its rider?", offers, -1},
		{"add rider Sule 0803 123 4567 Lekki", "Add Sule as a rider, •••4567?", riders, 1},
	} {
		had := x.count()
		v := ada.riderSay(t, rv, "", x.say)
		if v["state"] != "waiting" || v["question"] != x.ask {
			t.Fatalf("%q: %v %v %v", x.say, v["state"], v["line"], v["question"])
		}
		if n := x.count(); n != had {
			t.Fatalf("%q was done before the tap: %d, had %d", x.say, n, had)
		}
		v = tapYes(t, ada, v)
		if n := x.count(); v["state"] != "answered" || n != had+x.by {
			t.Fatalf("%q, tapped: %d, had %d: %v %v %v", x.say, n, had, v["state"], v["line"], v["question"])
		}
	}
	// Refused after the tap: said as it is, never as done.
	if v := tapYes(t, ada, ada.riderSay(t, rv, "", "add rider Kola 0803 123 4569 Ikeja")); v["state"] != "answered" || !strings.Contains(saidText(v), "could not add that rider") {
		t.Fatalf("refused: %v %q", v["state"], saidText(v))
	}
	// Typed, as ever: done there and then.
	had := offers()
	if s := taskiemSays(t, ada, "order "+ref+" to Musa"); offers() != had+1 {
		t.Fatalf("typed: %s", s)
	}
}

func TestVoiceTapFirstShop(t *testing.T) {
	t.Parallel()
	g := saidRig(t, "ada@tapfirst.test")
	clocked := `SELECT count(*) FROM staff_clock`
	v := g.say(t, g.owner, "clock in")
	if v["state"] != "waiting" || v["question"] != "Clock in?" || g.count(t, clocked) != 0 {
		t.Fatalf("clock in: %v %v", v["state"], v["question"])
	}
	if v = tapYes(t, g.owner, v); v["state"] != "answered" || g.count(t, clocked) != 1 {
		t.Fatalf("clock in, tapped: %v %v", v["state"], v["line"])
	}
	// Each question is its own: never the words of the one before.
	for _, x := range []string{"Weekly report", "Salary run"} {
		if v = g.say(t, g.owner, "publish "+x); !strings.EqualFold(v["question"].(string), "Publish "+x+"?") {
			t.Fatalf("publish %s: %v", x, v["question"])
		}
	}
}

// What is asked for is never kept as though it were done, nor looked for
// among the products; talk still is kept (VT2 vt-no-silence).
func TestVoiceNoSilence(t *testing.T) {
	t.Parallel()
	g := saidRig(t, "ada@nosilence.test")
	withPurchases(g.w.world)
	for _, x := range []struct{ say, state, has string }{
		{"how much profit did I make", "answered", "can't work out profit"},
		{"how many people visited my page today", "answered", "can't tell you who visited"},
		{"how much money came in yesterday", "answered", "Yesterday, ₦0 came in."},
		{"undo that", "unsorted", "tap Undo"},
		{"renew my DStv", "unsorted", "What is the DStv smartcard number?"},
		{"renew my shop licence", "unsorted", "I can't do that by voice yet"},
		{"suppliers", "answered", ""},
		{"how many malt do I have", "answered", "Nothing in your catalogue is called malt"},
		{"received 50,000 from Bisi", "unsorted", "How did Bisi pay?"},
		{"close to twenty customers today", "note", ""},
		{"Mark came late today", "note", ""},
		{"good morning", "nothing", ""},
		{"thank you", "nothing", ""},
	} {
		v := g.say(t, g.owner, x.say)
		if v["state"] != x.state || !strings.Contains(saidText(v), x.has) || x.state != "answered" && strings.Contains(saidText(v), "catalogue") {
			t.Errorf("%q: %v %q", x.say, v["state"], saidText(v))
		}
	}
	if s := taskiemSays(t, g.owner, "how much profit did I make"); !strings.Contains(s, "can't work out profit") {
		t.Errorf("typed: %s", s)
	}
}
