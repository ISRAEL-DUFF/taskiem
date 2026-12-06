package api_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/voice"
)

// typeByVoice sends a recording to type by voice, as the long boxes do.
func (c *client) typeByVoice(t *testing.T, data []byte, ctype, query string) (int, map[string]any) {
	t.Helper()
	return c.rawPost(t, "/v1/voice/type"+query, ctype, data)
}

// Typing by voice (docs/spec/voice.md §11, §31, V5): the words heard come
// back with the marks said made marks; nothing is kept but the seconds,
// counted in the voice allowance; refused when voice is off, when no
// speech service is set up, over the person's day or the business's
// month, when too long, too big or not sound; nothing heard says so.
func TestVoiceType(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	owner := w.tenant(t, "Greenfield", "head@type.test")
	teacher := addMember(t, w, owner, "tunde", "viewer")
	tenant := tenantID(t, owner)

	var mu sync.Mutex
	said := map[string]string{}
	failing := map[string]bool{}
	recording := func(gen func(int, int) []byte, seconds, n int, words string) []byte {
		data := gen(seconds, 50+n)
		mu.Lock()
		said[string(data)] = words
		mu.Unlock()
		return data
	}
	fake := &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		mu.Lock()
		defer mu.Unlock()
		if failing[string(a.Data)] {
			return voice.Transcript{}, errors.New("the service is down")
		}
		return voice.Transcript{Text: said[string(a.Data)]}, nil
	}}
	w.srv.Voice = &api.VoiceSettings{Provider: fake, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	counted := func() (rows, seconds int) {
		t.Helper()
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*), coalesce(sum(seconds), 0) FROM voice_answers_heard WHERE tenant_id = $1 AND command_id IS NULL`, tenant).
			Scan(&rows, &seconds); err != nil {
			t.Fatal(err)
		}
		return rows, seconds
	}
	month := func() float64 {
		t.Helper()
		return owner.must(200, "GET", "/v1/voice/settings", nil)["month"].(map[string]any)["seconds"].(float64)
	}
	before := month()

	// The words back, the marks said made marks: 21 seconds, longer than
	// a command may be (the command's limits are not this call's).
	comment := recording(voice.TestOgg, 21, 1, "Amina did well this term full stop she reads with care comma and helps others new line keep it up exclamation mark")
	code, got := teacher.typeByVoice(t, comment, "audio/ogg", "")
	if code != 200 || got["text"] != "Amina did well this term. She reads with care, and helps others\nKeep it up!" || got["seconds"] != float64(21) {
		t.Fatalf("typed: %d %v", code, got)
	}
	// Nothing kept but the seconds: no command, no recording.
	var commands int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM voice_commands WHERE tenant_id = $1`, tenant).Scan(&commands); err != nil || commands != 0 {
		t.Fatalf("a voice command made: %d %v", commands, err)
	}
	if rows, secs := counted(); rows != 1 || secs != 21 {
		t.Fatalf("counted: %d rows, %d seconds", rows, secs)
	}
	// Counted in the month's use in Settings › Voice.
	if m := month(); m != before+21 {
		t.Fatalf("month's seconds: %v, before %v", m, before)
	}

	// A WebM from the web, ninety seconds; lang is a hint to the service.
	web := recording(voice.TestWebM, 90, 2, "Ebube is quiet in class")
	if code, got := owner.typeByVoice(t, web, "audio/webm;codecs=opus", "?lang=yo"); code != 200 || got["text"] != "Ebube is quiet in class" || got["seconds"] != float64(90) {
		t.Fatalf("webm: %d %v", code, got)
	}
	calls := fake.Calls()
	if last := calls[len(calls)-1]; last.Language != "yo" {
		t.Errorf("lang hint: %q", last.Language)
	}
	pidgin := recording(voice.TestOgg, 4, 3, "im dey try full stop")
	if code, got := owner.typeByVoice(t, pidgin, "audio/ogg", "?lang=pcm"); code != 200 || got["text"] != "im dey try." {
		t.Fatalf("pidgin: %d %v", code, got)
	}
	if code, got := owner.typeByVoice(t, pidgin, "audio/ogg", "?lang=klingon"); code != 400 || got["error"] != "bad_lang" {
		t.Fatalf("bad lang: %d %v", code, got)
	}

	// Nothing heard: said so, its seconds still counted.
	silence := recording(voice.TestOgg, 3, 4, "  ")
	rows, secs := counted()
	if code, got := owner.typeByVoice(t, silence, "audio/ogg", ""); code != 422 || got["error"] != "nothing_heard" || got["message"] == "" {
		t.Fatalf("nothing heard: %d %v", code, got)
	}
	if r2, s2 := counted(); r2 != rows+1 || s2 != secs+3 {
		t.Fatalf("nothing heard not counted: %d %d", r2, s2)
	}
	// The service did not answer: not counted.
	down := recording(voice.TestOgg, 5, 5, "lost")
	mu.Lock()
	failing[string(down)] = true
	mu.Unlock()
	rows, secs = counted()
	if code, got := owner.typeByVoice(t, down, "audio/ogg", ""); code != 502 || got["error"] != "no_answer" {
		t.Fatalf("service down: %d %v", code, got)
	}
	if r2, s2 := counted(); r2 != rows || s2 != secs {
		t.Fatalf("not heard but counted: %d %d", r2, s2)
	}

	// Too long, too big, not sound: refused, nothing sent to the service.
	n := len(fake.Calls())
	if code, got := owner.typeByVoice(t, voice.TestOgg(302, 1), "audio/ogg", ""); code != 400 || got["error"] != "too_long" {
		t.Fatalf("too long: %d %v", code, got)
	}
	if code, got := owner.typeByVoice(t, voice.TestOgg(300, 2), "audio/ogg", ""); code != 422 || got["error"] != "nothing_heard" {
		t.Fatalf("five minutes is taken: %d %v", code, got)
	}
	n++
	if code, got := owner.typeByVoice(t, voice.TestOgg(20, 9<<20), "audio/ogg", ""); code != 413 || got["error"] != "too_large" {
		t.Fatalf("too big: %d %v", code, got)
	}
	if code, got := owner.typeByVoice(t, []byte("not a recording at all"), "audio/ogg", ""); code != 415 || got["error"] != "not_audio" {
		t.Fatalf("not sound: %d %v", code, got)
	}
	if len(fake.Calls()) != n {
		t.Fatalf("refused recordings sent to the service: %d, want %d", len(fake.Calls()), n)
	}

	// Over the person's day (an hour of speech): nothing put in words.
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO voice_answers_heard (tenant_id, user_id, seconds) SELECT $1, $2, 600 FROM generate_series(1, 6)`,
		tenant, userID(t, teacher)); err != nil {
		t.Fatal(err)
	}
	n = len(fake.Calls())
	if code, got := teacher.typeByVoice(t, comment, "audio/ogg", ""); code != 429 || got["error"] != "over_day" || got["message"] == "" {
		t.Fatalf("over the day: %d %v", code, got)
	}
	if len(fake.Calls()) != n {
		t.Fatal("over the day, but put in words")
	}
	// Another person's day is their own.
	if code, _ := owner.typeByVoice(t, comment, "audio/ogg", ""); code != 200 {
		t.Fatalf("the owner's day: %d", code)
	}
	// Over the business's month (the plan's minutes).
	if err := w.env.Store.SetLimits(ctx, tenant, map[string]any{"voice_minutes_monthly": 1}, "test"); err != nil {
		t.Fatal(err)
	}
	w.env.Store.ForgetLimits(tenant)
	if code, got := owner.typeByVoice(t, comment, "audio/ogg", ""); code != 429 || got["error"] != "over_month" {
		t.Fatalf("over the month: %d %v", code, got)
	}
	if err := w.env.Store.SetLimits(ctx, tenant, map[string]any{"voice_minutes_monthly": nil}, "test"); err != nil {
		t.Fatal(err)
	}
	w.env.Store.ForgetLimits(tenant)

	// Voice off for the business (D13): refused.
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"on": false, "keep_days": 90})
	if code, got := owner.typeByVoice(t, comment, "audio/ogg", ""); code != 409 || got["error"] != "voice_off" {
		t.Fatalf("voice off: %d %v", code, got)
	}
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"on": true, "keep_days": 90})

	// No speech service here.
	w.srv.Voice = nil
	if code, got := owner.typeByVoice(t, comment, "audio/ogg", ""); code != 503 || got["error"] != "unavailable" {
		t.Fatalf("unavailable: %d %v", code, got)
	}
}
