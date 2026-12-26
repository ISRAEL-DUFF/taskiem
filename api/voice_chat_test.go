package api_test

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// Voice on WhatsApp (docs/spec/voice.md §12, §25.3; B4): a voice note is
// a voice command, said back when read; a question comes with buttons,
// and a tap or a reply to it answers it.
func TestVoiceOnWhatsApp(t *testing.T) {
	ctx := context.Background()
	w := newWATablesWorld(t)
	w.srv.Media = newProjectStorage(t).service()
	withStock(w.world)
	owner := w.tenant(t, "Ada's Kitchen", "ada@wavoice.test")
	const num = "+2348010000077"
	w.bind(t, owner, num)

	var mu sync.Mutex
	words := map[string]string{}
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		mu.Lock()
		defer mu.Unlock()
		return voice.Transcript{Text: words[string(a.Data)]}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	owner.must(200, "PUT", "/v1/languages", map[string]any{"voice_notes": true})
	media := func(n int, said string) string {
		data := voice.TestOgg(2, 60+n)
		mu.Lock()
		words[string(data)] = said
		mu.Unlock()
		id := fmt.Sprintf("m-voice-%d", n)
		w.graph.AddMedia(id, "audio/ogg; codecs=opus", data, 0)
		return id
	}
	// The reply that comes once the voice note is read.
	next := func(before int) whatsapptest.Sent {
		t.Helper()
		for range 200 {
			if got := w.graph.Sent(num); len(got) > before {
				return got[before]
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatal("nothing said back")
		return whatsapptest.Sent{}
	}
	say := func(n int, said string) whatsapptest.Sent {
		t.Helper()
		before := len(w.graph.Sent(num))
		if got := w.send(t, num, whatsapptest.Audio(media(n, said), "audio/ogg; codecs=opus", true)); len(got) != 0 {
			t.Fatalf("%q answered before it was read: %+v", said, got)
		}
		return next(before)
	}
	state := func(said string) (string, string) {
		t.Helper()
		var st string
		var asked *string
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT v.state, v.asked_msg FROM voice_commands v WHERE v.channel = 'whatsapp' AND v.chat_addr = $1 ORDER BY v.said_at DESC LIMIT 1`, num).Scan(&st, &asked); err != nil {
			t.Fatalf("%s: %v", said, err)
		}
		if asked == nil {
			return st, ""
		}
		return st, *asked
	}
	// The question's message, kept just after it is sent.
	askedOf := func(said string) string {
		t.Helper()
		for range 200 {
			if _, a := state(said); a != "" {
				return a
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("%s: the question's message not kept", said)
		return ""
	}
	commands := func() int {
		var n int
		_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM voice_commands`).Scan(&n)
		return n
	}

	// Recorded at once, said back with Undo; Undo undoes it.
	got := say(1, "spent 12k on diesel at Total")
	if !strings.HasPrefix(got.Text, "[Ada's Kitchen] ") || !strings.Contains(got.Text, "12,000") || len(got.Buttons) != 1 || got.Buttons[0].Title != "Undo" || !strings.HasPrefix(got.Buttons[0].ID, "vc:u:") {
		t.Fatalf("recorded: %+v", got)
	}
	if st, _ := state("diesel"); st != "recorded" {
		t.Fatalf("diesel: %s", st)
	}
	undo := w.send(t, num, whatsapptest.ButtonReply(got.Buttons[0].ID, "Undo"))
	if st, _ := state("diesel"); len(undo) != 1 || st != "undone" {
		t.Fatalf("undo: %s %+v", st, undo)
	}
	// Tapped again: already sorted.
	if again := w.send(t, num, whatsapptest.ButtonReply(got.Buttons[0].ID, "Undo")); len(again) != 1 || !strings.Contains(again[0].Text, "already sorted") {
		t.Fatalf("undo twice: %+v", again)
	}

	// A big figure: a question, its likely answers and Just keep it as
	// buttons; a tap answers it.
	got = say(2, "spent 2,500,000 on a generator")
	if !strings.Contains(got.Text, "is that right?") || !strings.Contains(got.Text, "Reply to this message to answer") || len(got.Buttons) != 3 ||
		got.Buttons[1].Title != "It was ₦250,000" || got.Buttons[2].Title != "Just keep it" {
		t.Fatalf("big figure asked: %+v", got)
	}
	if st, _ := state("generator"); st != "waiting" || askedOf("generator") == "" {
		t.Fatalf("waiting: %s", st)
	}
	tap := w.send(t, num, whatsapptest.ButtonReply(got.Buttons[1].ID, got.Buttons[1].Title))
	if st, _ := state("generator"); len(tap) != 1 || st != "recorded" || !strings.Contains(tap[0].Text, "250,000") {
		t.Fatalf("tapped: %s %+v", st, tap)
	}

	// Half said: the question; a reply to it, in words, answers it.
	got = say(3, "spent on diesel")
	asked := askedOf("half")
	if st, _ := state("half"); st != "unsorted" || got.Buttons[len(got.Buttons)-1].Title != "Just keep it" {
		t.Fatalf("half said: %s %+v", st, got)
	}
	reply := whatsapptest.Text("5k")
	reply["context"] = map[string]any{"from": "15550001111", "id": asked}
	if out := w.send(t, num, reply); len(out) != 1 {
		t.Fatalf("answered in words: %+v", out)
	}
	if st, _ := state("half"); st != "recorded" {
		t.Fatalf("answered in words: %s", st)
	}

	// Answered by voice: a voice note replying to the question is its
	// answer, never a new command.
	say(4, "spent on gas")
	asked = askedOf("gas")
	n := commands()
	vn := whatsapptest.Audio(media(5, "3,000 naira"), "audio/ogg; codecs=opus", true)
	vn["context"] = map[string]any{"from": "15550001111", "id": asked}
	if out := w.send(t, num, vn); len(out) != 1 {
		t.Fatalf("answered by voice: %+v", out)
	}
	if st, _ := state("gas"); st != "recorded" || commands() != n {
		t.Fatalf("answered by voice: %s, %d → %d commands", st, n, commands())
	}

	// Nothing heard: asked again; Just keep it keeps it.
	got = say(6, "")
	if !strings.Contains(got.Text, "I didn't catch that one") {
		t.Fatalf("nothing heard: %+v", got)
	}
	keep := got.Buttons[len(got.Buttons)-1]
	if out := w.send(t, num, whatsapptest.ButtonReply(keep.ID, keep.Title)); len(out) != 1 {
		t.Fatalf("kept: %+v", out)
	}
	if st, _ := state("kept"); st != "note" && st != "nothing" {
		t.Fatalf("kept: %s", st)
	}

	// A note: kept, said back.
	got = say(7, "note Ada said she will pay on Friday")
	if !strings.Contains(got.Text, "Kept as a note") || len(got.Buttons) != 0 {
		t.Fatalf("note: %+v", got)
	}

	// Several things in one voice note (§27, V3): one reply, a line each,
	// each one's Undo in its list; one that asks is asked after, alone.
	before := len(w.graph.Sent(num))
	w.send(t, num, whatsapptest.Audio(media(9, "spent 3k on water, and spent 2,500,000 on a new oven, and spent 1k on soap"), "audio/ogg; codecs=opus", true))
	all := next(before)
	if !strings.Contains(all.Text, "3 things in your voice note") || !strings.Contains(all.Text, "1. ") || !strings.Contains(all.Text, "3. ") ||
		!strings.Contains(all.Text, "asked below") || len(all.List) != 2 || all.List[0].Title != "Undo 1" || all.List[1].Title != "Undo 3" {
		t.Fatalf("one reply: %+v", all)
	}
	askedOne := next(before + 1)
	if !strings.HasPrefix(strings.TrimPrefix(askedOne.Text, "[Ada's Kitchen] "), "2 of 3: ") || !strings.Contains(askedOne.Text, "is that right?") {
		t.Fatalf("its question: %+v", askedOne)
	}
	if out := w.send(t, num, whatsapptest.ListReply(all.List[0].ID, all.List[0].Title)); len(out) != 1 || !strings.Contains(out[0].Text, "1 of 3") {
		t.Fatalf("undo one: %+v", out)
	}
	time.Sleep(100 * time.Millisecond)
	if extra := w.graph.Sent(num); len(extra) != before+3 {
		t.Fatalf("one message each, no more: %+v", extra[before:])
	}

	// Another's button does nothing for them.
	bob := w.member(t, owner, "bob@wavoice.test", "viewer")
	const bobNum = "+2348010000078"
	w.bind(t, bob, bobNum)
	if out := w.send(t, bobNum, whatsapptest.ButtonReply(keep.ID, keep.Title)); len(out) != 1 || !strings.Contains(out[0].Text, "not here") {
		t.Fatalf("someone else's button: %+v", out)
	}

	// Voice off in Settings › Voice, the one switch for voice notes too:
	// asked to type, nothing kept or read.
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"on": false, "keep_days": 90})
	n = commands()
	if out := w.send(t, num, whatsapptest.Audio(media(8, "status"), "audio/ogg; codecs=opus", true)); len(out) != 1 || !strings.Contains(out[0].Text, "Voice notes are not available here yet") || commands() != n {
		t.Fatalf("voice off: %+v", out)
	}
}

// Review of VC0: Continue in chat on a WhatsApp voice note goes on in that
// chat while its 24 hours last; after them, in the Taskiem chat, where it
// arrives.
func TestVoiceContinueFromWhatsApp(t *testing.T) {
	ctx := context.Background()
	w := newWATablesWorld(t)
	w.srv.Media = newProjectStorage(t).service()
	owner := w.tenant(t, "Ada's Kitchen", "ada@wacont.test")
	const num = "+2348010000078"
	w.bind(t, owner, num)
	var mu sync.Mutex
	words := map[string]string{}
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		mu.Lock()
		defer mu.Unlock()
		return voice.Transcript{Text: words[string(a.Data)]}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	owner.must(200, "PUT", "/v1/languages", map[string]any{"voice_notes": true})
	say := func(n int, said string) string {
		t.Helper()
		data := voice.TestOgg(2, 90+n)
		mu.Lock()
		words[string(data)] = said
		mu.Unlock()
		id := fmt.Sprintf("m-cont-%d", n)
		w.graph.AddMedia(id, "audio/ogg; codecs=opus", data, 0)
		w.send(t, num, whatsapptest.Audio(id, "audio/ogg; codecs=opus", true))
		var cmd string
		for range 200 {
			var st string
			if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id::text, state FROM voice_commands WHERE channel = 'whatsapp' AND chat_addr = $1 ORDER BY said_at DESC LIMIT 1`, num).Scan(&cmd, &st); err == nil && st != "heard" && st != "received" {
				return cmd
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatalf("%q not read", said)
		return ""
	}
	// Within the day: in the WhatsApp chat.
	id := say(1, "invoice Bisi 5,000 for cake")
	got := owner.must(200, "POST", "/v1/voice/commands/"+id+"/answer", map[string]any{"value": "continue"})
	if got["continued"] != "whatsapp" {
		t.Fatalf("within the day: %v", got)
	}
	owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "cancel"})
	w.send(t, num, whatsapptest.Text("cancel"))
	// Past WhatsApp's 24 hours: in the Taskiem chat.
	id = say(2, "invoice Tunde 6,000 for chairs")
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET said_at = now() - interval '30 hours' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	got = owner.must(200, "POST", "/v1/voice/commands/"+id+"/answer", map[string]any{"value": "continue"})
	if got["continued"] != "web" || got["line"] != "Continued in your Taskiem chat" {
		t.Fatalf("past the day: %v", got)
	}
}
