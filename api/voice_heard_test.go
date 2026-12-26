//go:build e2e

package api_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/voice"
)

func saidOf(v map[string]any) string {
	return fmt.Sprint(v["state"], " | ", v["line"], " | ", v["reason"], " | ", v["question"], " | ", choiceLabels(v))
}

func choiceLabels(v map[string]any) []string {
	var out []string
	for _, c := range anyList(v["choices"]) {
		out = append(out, c.(map[string]any)["label"].(string))
	}
	return out
}

func choiceValue(t *testing.T, v map[string]any, label string) string {
	t.Helper()
	for _, c := range anyList(v["choices"]) {
		if c := c.(map[string]any); c["label"] == label {
			return c["value"].(string)
		}
	}
	t.Fatalf("no %q to tap: %s", label, saidOf(v))
	return ""
}

// A name written as it sounds is taken for the business's own, shown
// before anything is recorded, and put back with a tap (VT10 vt-names).
func TestVoiceMisheardNames(t *testing.T) {
	g := saidRig(t, "ada@misheard.test")
	before := g.books(t)

	// A product: before, a sale of a thing not stocked, made at once.
	v := g.say(t, g.owner, "Sold 2 bags of reis for 90,000 cash")
	if v["state"] != "waiting" || !strings.Contains(saidOf(v), "I took “reis” for Rice") || g.books(t) != before {
		t.Fatalf("reis: %s", saidOf(v))
	}
	v = g.answer(t, v, "yes")
	if v["state"] != "recorded" || !strings.Contains(saidOf(v), "2 bags Rice") {
		t.Fatalf("reis, yes: %s", saidOf(v))
	}
	if n := g.count(t, `SELECT count(*) FROM stock_movements WHERE reason = 'sale'`); n == 0 {
		t.Error("the rice did not leave the stock")
	}

	// A person: Bisi's debt, not one of someone called BC.
	v = g.say(t, g.owner, "BC paid me 2,000 cash")
	if v["state"] != "waiting" || !strings.Contains(saidOf(v), "I took “BC” for Bisi") || !strings.Contains(saidOf(v), "₦2,000 from Bisi") {
		t.Fatalf("BC: %s", saidOf(v))
	}
	// Not Bisi: read as it was heard, and Bisi's debt is left alone.
	no := g.answer(t, v, choiceValue(t, v, "No, BC"))
	if no["state"] == "recorded" || strings.Contains(saidOf(no), "Bisi will owe") || strings.Contains(saidOf(no), "I took") {
		t.Fatalf("No, BC: %s", saidOf(no))
	}
	// A question is answered, saying who it was taken for.
	if v = g.say(t, g.owner, "How much is BC owing me?"); v["state"] != "answered" || !strings.Contains(saidOf(v), "I took “BC” for Bisi.") || !strings.Contains(saidOf(v), "₦6,000") {
		t.Errorf("a question: %s", saidOf(v))
	}
	// Who owes is asked as before, with the name that sounds like it.
	if v = g.say(t, g.owner, "BC owes me 5,000"); v["state"] != "unsorted" || !strings.Contains(saidOf(v), "Who is BC?") || choiceLabels(v)[0] != "Bisi" {
		t.Errorf("a debt: %s", saidOf(v))
	}
	// An invoice sent by name, with the pause heard after it; what a thing is
	// counted in; and a no, which is not money spent on "Bissi don't pay".
	for _, x := range []struct{ words, state, has string }{
		{"Send BC an invoice of 20,000", "waiting", "I took “BC” for Bisi"},
		{"Invoice BC, 2 cakes at $5,000 and delivery $1,500.", "waiting", "₦11,500"},
		{"Sold 3 mudoo of garri for 2,400 cash", "waiting", "I took “mudoo” for mudu"},
		{"Bissi don't pay 2K", "note", ""},
	} {
		if v := g.say(t, g.owner, x.words); v["state"] != x.state || !strings.Contains(saidOf(v), x.has) {
			t.Errorf("%q: %s", x.words, saidOf(v))
		}
	}
	// Names as they are, and names like no one's, are left alone.
	for _, x := range []string{"Bisi paid me 1,000 cash", "Bose paid me 1,000 cash", "Sold 3 cartons of biscuit for 9,000 cash"} {
		if v := g.say(t, g.owner, x); strings.Contains(saidOf(v), "I took") {
			t.Errorf("%q: %s", x, saidOf(v))
		}
	}
}

// Two names that sound the same: asked which, and the tap is read.
func TestVoiceMisheardWhich(t *testing.T) {
	g := saidRig(t, "ada@misheardwhich.test")
	g.owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Fanta", "quantity": 20, "unit": "crate", "price_kobo": 500000}, "Idempotency-Key", "fa")
	g.owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Fanter", "quantity": 20, "unit": "crate", "price_kobo": 700000}, "Idempotency-Key", "fb")
	before := g.books(t)
	v := g.say(t, g.owner, "Sold 2 crates of Phanta for 10,000 cash")
	if v["state"] != "unsorted" || !strings.Contains(saidOf(v), "I heard “Phanta”") || g.books(t) != before {
		t.Fatalf("which: %s", saidOf(v))
	}
	// Not one that was offered: refused.
	if code, _ := g.owner.do("POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": "name:Rice"}); code != 400 {
		t.Errorf("a name not offered: %d", code)
	}
	v = g.answer(t, v, choiceValue(t, v, "Fanta"))
	if v["state"] != "waiting" && v["state"] != "recorded" || !strings.Contains(saidOf(v), "2 crates Fanta") {
		t.Fatalf("Fanta picked: %s", saidOf(v))
	}
}

// A student's name is matched here, for those who may record school fees.
func TestVoiceMisheardStudent(t *testing.T) {
	say, _ := saidWorld(t, "school", "ada@misheardschool.test")
	v := say("Toulou Okafour paid 50,000 cash for school fees")
	if v["state"] != "waiting" || !strings.Contains(saidOf(v), "I took “Toulou Okafour” for Tolu Okafor") {
		t.Errorf("a student: %s", saidOf(v))
	}
}

// An amount or a name the speech service was not sure of waits for a tap;
// another word it was not sure of does not (VT10 vt-unsure).
func TestVoiceUnsure(t *testing.T) {
	g := saidRig(t, "ada@unsure.test")
	low := ""
	g.w.srv.Voice.Provider = &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		g.mu.Lock()
		defer g.mu.Unlock()
		out := voice.Transcript{Text: g.words[string(a.Data)]}
		for _, w := range strings.Fields(out.Text) {
			sure := 0.98
			if strings.Trim(w, ".,") == low {
				sure = voice.UnsureUnder - 0.1
			}
			out.Words = append(out.Words, voice.Word{Text: w, Sure: sure})
		}
		return out, nil
	}}
	for _, x := range []struct{ words, low, state string }{
		{"Sold 2 bags of rice for 90,000 cash", "", "recorded"},
		{"Sold 2 bags of rice for 90,000 cash", "90,000", "waiting"},
		{"Sold 2 bags of rice for 90,000 cash", "2", "waiting"},
		{"Sold 2 bags of rice for 90,000 cash", "of", "recorded"},
		{"Bisi paid me 1,000 cash", "1,000", "waiting"},
		{"Sold 1 bag of rice for 45,000 cash. Bisi paid me 1,000 cash.", "1,000", ""},
	} {
		low = x.low
		before := g.books(t)
		v := g.say(t, g.owner, x.words)
		switch {
		case x.state == "":
			// Said with another thing: its part waits too.
			time.Sleep(time.Second)
			if g.count(t, `SELECT count(*) FROM voice_commands WHERE state = 'waiting' AND part > 1`) == 0 {
				t.Errorf("%q, unsure of %q: nothing waits", x.words, x.low)
			}
		case v["state"] != x.state:
			t.Errorf("%q, unsure of %q: %s", x.words, x.low, saidOf(v))
		case x.state == "waiting" && (!strings.Contains(saidOf(v), "Not sure I heard “"+x.low) || g.books(t) != before):
			t.Errorf("%q, unsure of %q: %s", x.words, x.low, saidOf(v))
		}
	}
}

// A voice note in the chat: the name is taken the same way and said under
// the answer, and so is a figure not heard for sure.
func TestVoiceNoteMisheard(t *testing.T) {
	g := saidRig(t, "ada@misheardnote.test")
	g.w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(voice.Audio) (voice.Transcript, error) {
		return voice.Transcript{Text: "BC paid me 2,000 cash", Words: []voice.Word{{Text: "BC", Sure: 0.9}, {Text: "2,000", Sure: 0.2}}}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 30 * time.Second}}
	g.owner.must(200, "PUT", "/v1/languages", map[string]any{"voice_notes": true})
	before := g.books(t)
	code, out := g.owner.taskiemFile(t, "voice-note.ogg", voice.TestOgg(3, 50), "")
	all := fmt.Sprint(out)
	if code != 200 || !strings.Contains(all, "I took “BC” for Bisi.") || !strings.Contains(all, "I am not sure I heard “2,000” right.") || !strings.Contains(all, "from Bisi") {
		t.Fatalf("%d %s", code, all)
	}
	if g.books(t) != before {
		t.Error("recorded before a yes")
	}
}

// Money spent and another thing done, told in one breath, are two records:
// the second was put down as what the money was spent on.
func TestVoiceSpentAndAnother(t *testing.T) {
	g := saidRig(t, "ada@spentand.test")
	for _, x := range []struct{ words, made string }{
		{"I spent 5,000 on fuel and I sold 1 bag of rice for 45,000 cash", `SELECT count(*) FROM stock_sales`},
		{"I spent 5,000 on fuel and Bisi paid me 1,000 cash", `SELECT count(*) FROM voice_commands WHERE action = 'owe.paid' AND state = 'recorded'`},
		{"Bought fuel 5,000 and Bisi paid me 1,000 cash", `SELECT count(*) FROM voice_commands WHERE action = 'owe.paid' AND state = 'recorded'`},
		{"I spent 5,000 on fuel. Bisi paid me 1,000 cash.", `SELECT count(*) FROM voice_commands WHERE action = 'owe.paid' AND state = 'recorded'`},
	} {
		had := g.count(t, x.made)
		v := g.say(t, g.owner, x.words)
		if !strings.Contains(saidOf(v), "₦5,000") || strings.Contains(saidOf(v), "Bisi") || strings.Contains(saidOf(v), "sold") {
			t.Errorf("%q: %s", x.words, saidOf(v))
		}
		for end := time.Now().Add(10 * time.Second); g.count(t, x.made) != had+1; time.Sleep(50 * time.Millisecond) {
			if time.Now().After(end) {
				t.Errorf("%q: the second is not recorded", x.words)
				break
			}
		}
	}
	// What it was spent on, with an "and" of its own.
	if v := g.say(t, g.owner, "I spent 5,000 on fuel and transport"); v["state"] != "recorded" || !strings.Contains(strings.ToLower(saidOf(v)), "fuel and transport") {
		t.Errorf("fuel and transport: %s", saidOf(v))
	}
}

// unsureRig is a business whose speech service is not sure of low.
func unsureRig(t *testing.T, email string, low *string) *voiceRig {
	t.Helper()
	g := saidRig(t, email)
	g.w.srv.Voice.Provider = &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		g.mu.Lock()
		defer g.mu.Unlock()
		out := voice.Transcript{Text: g.words[string(a.Data)]}
		for _, w := range strings.Fields(out.Text) {
			sure := 0.98
			if strings.Trim(w, ".,") == *low {
				sure = voice.UnsureUnder - 0.1
			}
			out.Words = append(out.Words, voice.Word{Text: w, Sure: sure})
		}
		return out, nil
	}}
	return g
}

// A word not heard for sure is still not sure once something else of it is
// asked and answered; what the answer settles is (the review of VT10).
func TestVoiceUnsureKept(t *testing.T) {
	low := ""
	g := unsureRig(t, "ada@unsurekept.test", &low)
	o := g.owner
	answer := func(v map[string]any, words string) map[string]any {
		t.Helper()
		o.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": words})
		return o.voiceEnded(t, voiceID(v))
	}
	low = "Bola"
	v := g.say(t, o, "Bola owes me")
	if v["state"] != "unsorted" {
		t.Fatalf("no amount: %s", saidOf(v))
	}
	before := g.books(t)
	if v = answer(v, "5,000"); v["state"] == "recorded" || g.books(t) != before {
		t.Errorf("a name not sure, once the amount was given: %s", saidOf(v))
	}
	// An invoice waits for a tap anyway, and says what was not sure.
	low = "20,000"
	if v = g.say(t, o, "Send Bisi an invoice of 20,000"); v["state"] != "held" || !strings.Contains(saidOf(v), "Not sure I heard “20,000”") {
		t.Errorf("an invoice: %s", saidOf(v))
	}
}

// What a name was taken for is still said, with its way back, after another
// question; "No" is shown before it is recorded (the review of VT10).
func TestVoiceTookKept(t *testing.T) {
	g := saidRig(t, "ada@tookkept.test")
	v := g.say(t, g.owner, "Sold 2 bags of reis for 45 cash")
	before := g.books(t)
	if !strings.Contains(saidOf(v), "I took “reis” for Rice") {
		t.Fatalf("reis: %s", saidOf(v))
	}
	no := g.answer(t, v, choiceValue(t, v, "No, reis"))
	if no["state"] == "recorded" || strings.Contains(saidOf(no), "I took") || g.books(t) != before {
		t.Errorf("No, reis: %s", saidOf(no))
	}
	// On credit to someone new: the price is settled, the name taken said,
	// before a debt is made of it.
	v = g.say(t, g.owner, "Sold 10 bags of reis for 4,500,000 on credit to Musa")
	for range 4 {
		if v["state"] == "recorded" {
			break
		}
		if !strings.Contains(saidOf(v), "I took “reis” for Rice") {
			t.Errorf("what it was taken for is not said: %s", saidOf(v))
		}
		if i := slices.Index(choiceLabels(v), "Someone new"); i >= 0 {
			if g.books(t) != before {
				t.Fatalf("made before who: %s", saidOf(v))
			}
			shown := saidOf(v)
			if v = g.answer(t, v, choiceValue(t, v, "Someone new")); v["state"] == "recorded" && !strings.Contains(shown, "4,500,000") {
				t.Errorf("recorded with its amount never shown: %s, after %s", saidOf(v), shown)
			}
			continue
		}
		if v["state"] == "waiting" {
			if !strings.Contains(saidOf(v), "4,500,000") {
				t.Errorf("waits with no amount shown: %s", saidOf(v))
			}
			break
		}
		t.Fatalf("asked: %s", saidOf(v))
	}
}

// "Who or what is that?" is answered with a name, however it is said, and
// by nothing that names no one (the review of VT10).
func TestVoiceMisheardNameSaid(t *testing.T) {
	g := saidRig(t, "ada@namesaid.test")
	g.owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Fanta", "quantity": 20, "unit": "crate", "price_kobo": 500000}, "Idempotency-Key", "fa")
	g.owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Fanter", "quantity": 20, "unit": "crate", "price_kobo": 700000}, "Idempotency-Key", "fb")
	before := g.books(t)
	v := g.say(t, g.owner, "Sold 2 crates of Phanta for 10,000 cash")
	path := "/v1/voice/commands/" + v["id"].(string) + "/answer"
	for _, x := range []string{"neither", "No", "I don't know", "both of them", "Phanta"} {
		if code, _ := g.owner.do("POST", path, map[string]any{"words": x}); code != 400 {
			t.Errorf("%q taken for a name: %d", x, code)
		}
	}
	if g.books(t) != before {
		t.Fatal("recorded by an answer that names nothing")
	}
	g.owner.must(200, "POST", path, map[string]any{"words": "It is Fanta."})
	if v = g.owner.voiceEnded(t, voiceID(v)); !strings.Contains(saidOf(v), "2 crates Fanta") || strings.Contains(saidOf(v), "It is") {
		t.Errorf("it is Fanta: %s", saidOf(v))
	}
	// Spoilt goods, misheard.
	if v = g.say(t, g.owner, "3 bags of reis spoilt"); !strings.Contains(saidOf(v), "I took “reis” for Rice") {
		t.Errorf("spoilt: %s", saidOf(v))
	}
}
