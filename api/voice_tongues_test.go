//go:build e2e

package api_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/voice"
)

// tongueRig is a shop that records what it is told at once, with the
// languages on.
func tongueRig(t *testing.T, email string, on ...lang.Tag) *voiceRig {
	t.Helper()
	g := saidRig(t, email)
	g.w.srv.Languages = &api.LanguageSettings{Enabled: append([]lang.Tag{lang.EN}, on...)}
	g.owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"at_once": true})
	return g
}

// Said in Yoruba, Hausa or Igbo, a sale is shown as what it was read as and
// waits for a Yes, though the business records at once (VT12, D22).
func TestVoiceTongueWaits(t *testing.T) {
	g := tongueRig(t, "ada@tongue.test", lang.YO, lang.HA, lang.IG)
	for _, x := range []struct{ said, name string }{
		{"Mo ta àpò ìrẹsì méjì, ẹgbẹ̀rún lọ́nà àádọ́rùn-ún, cash", "Yoruba"},
		{"Na sayar da buhu biyu na shinkafa dubu casa'in, cash", "Hausa"},
		{"E rere m akpa osikapa abụọ puku iri itoolu, cash", "Igbo"},
	} {
		before, rice := g.books(t), g.ofRice(t)
		v := g.say(t, g.owner, x.said)
		if v["state"] != "waiting" || g.books(t) != before {
			t.Fatalf("%s: not held for a yes: %s", x.name, saidOf(v))
		}
		all := saidOf(v)
		if !strings.Contains(all, "I took that as “sold 2 bags of rice for ₦90,000 cash”") || !strings.Contains(all, "Read from "+x.name+", which I am still learning") {
			t.Fatalf("%s: what it was read as is not shown: %s", x.name, all)
		}
		if v = g.answer(t, v, "yes"); v["state"] != "recorded" || g.ofRice(t) != rice-2 {
			t.Fatalf("%s: yes: %s, %d rice, was %d", x.name, saidOf(v), g.ofRice(t), rice)
		}
	}
	// "fagi lé e": the last one, undone as in English.
	rice := g.ofRice(t)
	v := g.say(t, g.owner, "fagi lé e")
	if v["state"] == "waiting" {
		v = g.answer(t, v, "yes")
	}
	if g.ofRice(t) != rice+2 {
		t.Errorf("undo: %s, %d rice, was %d", saidOf(v), g.ofRice(t), rice)
	}
}

// What did not happen, and what the business itself owes, are never
// records; nor is what is not all known.
func TestVoiceTongueNotRecorded(t *testing.T) {
	g := tongueRig(t, "ada@tonguenot.test", lang.YO, lang.HA, lang.IG)
	before := g.books(t)
	for _, x := range []struct{ said, state, has string }{
		{"Gobe zan sayar da buhun shinkafa biyu", "note", ""},
		{"M ga-ere akpa osikapa abụọ echi", "note", ""},
		{"Bisi tana bina dubu uku", "note", ""}, // I owe Bisi: not Bisi owes me
		{"Mo jẹ Bisi ní ẹgbẹ̀rún méjì náírà", "note", ""},
		{"Na sayar da buhu biyu na shinkafa zumbuli a kan dubu casa'in kwarto sosai", "unsorted", "I did not get all of that in Hausa"},
	} {
		v := g.say(t, g.owner, x.said)
		if v["state"] != x.state || !strings.Contains(saidOf(v), x.has) || g.books(t) != before {
			t.Errorf("%q: %s", x.said, saidOf(v))
		}
	}
	// A question is answered.
	if v := g.say(t, g.owner, "Nawa nake bin Bisi?"); v["state"] != "answered" || !strings.Contains(saidOf(v), "₦6,000") {
		t.Errorf("what Bisi owes: %s", saidOf(v))
	}
}

// A language that is not on is not read.
func TestVoiceTongueOff(t *testing.T) {
	g := tongueRig(t, "ada@tongueoff.test", lang.YO)
	before := g.books(t)
	v := g.say(t, g.owner, "Na sayar da buhu biyu na shinkafa dubu casa'in, cash")
	if strings.Contains(saidOf(v), "Hausa") || strings.Contains(saidOf(v), "sold 2 bags") || g.books(t) != before {
		t.Errorf("Hausa is off: %s", saidOf(v))
	}
}

// A voice note in the chat is read the same way, says what it was read as
// in the person's language, and asks.
func TestVoiceNoteTongue(t *testing.T) {
	g := tongueRig(t, "ada@tonguenote.test", lang.HA)
	said := ""
	g.w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(voice.Audio) (voice.Transcript, error) {
		return voice.Transcript{Text: said}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 30 * time.Second}}
	g.owner.must(200, "PUT", "/v1/languages", map[string]any{"voice_notes": true})
	before := g.books(t)
	for _, x := range []struct{ said, has string }{
		{"ban sayar da shinkafa ba yau", "so I recorded nothing"},
		{"Na sayar da buhu biyu na shinkafa dubu casa'in, cash", "sold 2 bags of rice for ₦90,000 cash"},
	} {
		said = x.said
		code, out := g.owner.taskiemFile(t, "voice-note.ogg", voice.TestOgg(3, 50), "")
		if all := fmt.Sprint(out); code != 200 || !strings.Contains(all, x.has) {
			t.Errorf("%q: %d %s", x.said, code, all)
		}
		if g.books(t) != before {
			t.Errorf("%q: recorded before a yes", x.said)
		}
	}
}

// Whom a sale was to is no part of what was sold: "indomie to Chidi" went
// down as a product of its own, and no indomie left the stock.
func TestVoiceSoldToSomeone(t *testing.T) {
	g := saidRig(t, "ada@soldto.test")
	left := func() int { return g.count(t, `SELECT count::int FROM stock_items WHERE name = 'Indomie'`) }
	for _, said := range []string{
		"sold 2 cartons of indomie to Chidi for 18,000 transfer",
		"sold Chidi 2 cartons of indomie for 18,000 cash",
		"sold 2 cartons of indomie for 18,000 cash to Mama Ngozi",
	} {
		had := left()
		v := g.say(t, g.owner, said)
		if v["state"] == "waiting" {
			v = g.answer(t, v, "yes")
		}
		if v["state"] != "recorded" || strings.Contains(strings.ToLower(fmt.Sprint(v["line"])), "indomie to") || left() != had-2 {
			t.Errorf("%q: %s; %d left, was %d", said, saidOf(v), left(), had)
		}
	}
}
