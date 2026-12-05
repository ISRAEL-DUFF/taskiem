package api_test

import (
	"bytes"
	"context"
	"mime/multipart"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/voice"
)

// voiceSay sends one recording as the app does: the file, its own id,
// when it was said and where.
func (c *client) voiceSay(t *testing.T, id uuid.UUID, data []byte, saidAt time.Time) (int, map[string]any) {
	t.Helper()
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	fw, _ := mw.CreateFormFile("file", "voice.ogg")
	_, _ = fw.Write(data)
	_ = mw.WriteField("id", id.String())
	_ = mw.WriteField("said_at", saidAt.UTC().Format(time.RFC3339Nano))
	_ = mw.WriteField("where", "today")
	_ = mw.Close()
	return c.rawPost(t, "/v1/voice/commands", mw.FormDataContentType(), b.Bytes())
}

// voiceEnded waits until the command is read, and answers it.
func (c *client) voiceEnded(t *testing.T, id uuid.UUID) map[string]any {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for {
		got := c.must(200, "GET", "/v1/voice/commands?ids="+id.String(), nil)["commands"].([]any)
		if len(got) == 1 {
			v := got[0].(map[string]any)
			if s := v["state"]; s != "received" && s != "heard" {
				return v
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("command %s not read: %v", id, got)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// Voice commands (docs/spec/voice.md, V1): stored first and answered at
// once; read in the background in the order said; a record made at once,
// a big figure held for a tap, not understood kept to sort; the same one
// sent twice stored once; played back, its words sealed, its recording
// deleted after its keeping time.
func TestVoiceCommands(t *testing.T) {
	ctx := context.Background()
	w := newWATablesWorld(t)
	w.srv.Media = newProjectStorage(t).service()
	withStock(w.world)
	owner := w.tenant(t, "Ada's Kitchen", "ada@voice.test")

	// Each recording says what the test makes it say.
	var mu sync.Mutex
	words := map[string]string{}
	recording := func(n int, said string) []byte {
		data := voice.TestOgg(2, 40+n)
		mu.Lock()
		words[string(data)] = said
		mu.Unlock()
		return data
	}
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		mu.Lock()
		defer mu.Unlock()
		return voice.Transcript{Text: words[string(a.Data)]}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	entries := func() int {
		t.Helper()
		var n int
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM money_entries`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// Money spent: recorded at once, no Yes asked of the person.
	spent := uuid.New()
	code, got := owner.voiceSay(t, spent, recording(1, "spent 12k on diesel at Total"), time.Now())
	if code != 202 || got["state"] != "received" {
		t.Fatalf("sent: %d %v", code, got)
	}
	v := owner.voiceEnded(t, spent)
	if v["state"] != "recorded" || !strings.Contains(v["line"].(string), "Recorded") || v["words"] != "spent 12k on diesel at Total" || v["has_recording"] != true {
		t.Fatalf("spent: %v", v)
	}
	if n := entries(); n != 1 {
		t.Fatalf("entries: %d", n)
	}
	// Sent again (the phone did not hear the answer): the same, nothing twice.
	if code, again := owner.voiceSay(t, spent, recording(1, "spent 12k on diesel at Total"), time.Now()); code != 202 || again["state"] != "recorded" {
		t.Fatalf("again: %d %v", code, again)
	}
	time.Sleep(200 * time.Millisecond)
	if n := entries(); n != 1 {
		t.Fatalf("entries after sending twice: %d", n)
	}
	// The words are sealed in the row.
	var plain int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM voice_commands WHERE words::text LIKE '%diesel%'`).Scan(&plain); err != nil || plain != 0 {
		t.Errorf("sealed: %d %v", plain, err)
	}
	// Played back.
	if code, _ := owner.do("GET", "/v1/voice/commands/"+spent.String()+"/recording", nil); code != 200 {
		t.Errorf("play: %d", code)
	}

	// A big figure (over ₦100,000 for a new business) waits for a tap.
	big := uuid.New()
	owner.voiceSay(t, big, recording(2, "spent 2,500,000 on a generator"), time.Now())
	if v := owner.voiceEnded(t, big); v["state"] != "waiting" || !strings.Contains(v["reason"].(string), "big amount") {
		t.Fatalf("big: %v", v)
	}
	if n := entries(); n != 1 {
		t.Fatalf("a big figure recorded: %d", n)
	}
	list := owner.must(200, "GET", "/v1/voice/commands?tab=to_sort", nil)
	if list["to_sort"].(float64) != 1 || len(list["commands"].([]any)) != 1 {
		t.Fatalf("to sort: %v", list)
	}
	// Send: made as said.
	if v := owner.must(200, "POST", "/v1/voice/commands/"+big.String()+"/send", nil); v["state"] != "recorded" {
		t.Fatalf("sent big: %v", v)
	}
	if n := entries(); n != 2 {
		t.Fatalf("entries after Send: %d", n)
	}

	// Not understood: kept to sort, nothing made; the words put right by
	// hand are read again.
	odd := uuid.New()
	owner.voiceSay(t, odd, recording(3, "zzkq blorp wibble"), time.Now())
	if v := owner.voiceEnded(t, odd); v["state"] != "unsorted" {
		t.Fatalf("odd: %v", v)
	}
	if v := owner.must(200, "POST", "/v1/voice/commands/"+odd.String()+"/text", map[string]any{"words": "spent 3k on water"}); v["state"] != "recorded" || v["words"] != "spent 3k on water" {
		t.Fatalf("changed: %v", v)
	}
	if n := entries(); n != 3 {
		t.Fatalf("entries after the words were changed: %d", n)
	}
	// Nothing heard: kept to sort; Nothing to do ends it.
	empty := uuid.New()
	owner.voiceSay(t, empty, recording(4, ""), time.Now())
	if v := owner.voiceEnded(t, empty); v["state"] != "unsorted" || v["reason"] != "Nothing was heard" {
		t.Fatalf("empty: %v", v)
	}
	if v := owner.must(200, "POST", "/v1/voice/commands/"+empty.String()+"/nothing", nil); v["state"] != "nothing" {
		t.Fatalf("nothing: %v", v)
	}
	owner.must(409, "POST", "/v1/voice/commands/"+empty.String()+"/nothing", nil)

	// In a rush: several said one after another, read in the order said;
	// the same sale twice within a minute is recorded twice and marked.
	start := time.Now()
	var rush []uuid.UUID
	for i := range 3 {
		id := uuid.New()
		rush = append(rush, id)
		said := "spent 1k on pure water"
		if i == 1 {
			said = "spent 2k on bread"
		}
		owner.voiceSay(t, id, recording(10+i, said), start.Add(time.Duration(i)*time.Second))
	}
	for _, id := range rush {
		if v := owner.voiceEnded(t, id); v["state"] != "recorded" {
			t.Fatalf("rush %s: %v", id, v)
		}
	}
	if n := entries(); n != 6 {
		t.Fatalf("entries after the rush: %d", n)
	}
	if v := owner.voiceEnded(t, rush[2]); v["twice"] != true {
		t.Errorf("said twice not marked: %v", v)
	}
	owner.must(200, "POST", "/v1/voice/commands/"+rush[2].String()+"/seen", nil)

	// A sale by voice: its record knows its command, and Today counts it.
	owner.must(200, "POST", "/v1/stock/setup", nil)
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Bread", "quantity": 40, "unit": "piece", "price_kobo": 150000}, "Idempotency-Key", "bread")
	sale := uuid.New()
	owner.voiceSay(t, sale, recording(30, "sold 2 bread 3000 cash"), time.Now())
	sv := owner.voiceEnded(t, sale)
	if sv["state"] != "recorded" || sv["made_kind"] != "sale" || sv["made_id"] == nil {
		t.Fatalf("sale by voice: %v", sv)
	}
	byRecord := owner.must(200, "GET", "/v1/voice/commands?made="+sv["made_id"].(string), nil)
	if got := byRecord["commands"].([]any); len(got) != 1 || got[0].(map[string]any)["id"] != sale.String() {
		t.Fatalf("the sale's command: %v", byRecord)
	}
	if byRecord["sales_by_voice_today"].(float64) != 1 || owner.must(200, "GET", "/v1/stock/sales", nil)["by_voice"].(map[string]any)[sv["made_id"].(string)] != sale.String() {
		t.Errorf("sales by voice today: %v", byRecord["sales_by_voice_today"])
	}

	// Record at once off: a sale waits for a tap; To sort says what waits.
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"on": true, "at_once": false, "keep_days": 90})
	tap := uuid.New()
	owner.voiceSay(t, tap, recording(31, "spent 2k on fuel"), time.Now())
	if v := owner.voiceEnded(t, tap); v["state"] != "waiting" || !strings.Contains(v["reason"].(string), "at once is off") {
		t.Fatalf("at once off: %v", v)
	}
	if by := owner.must(200, "GET", "/v1/voice/commands?tab=to_sort", nil)["to_sort_by"].(map[string]any); by["waiting"].(float64) != 1 || by["twice"] != nil {
		t.Errorf("to sort by: %v", by)
	}
	owner.must(200, "POST", "/v1/voice/commands/"+tap.String()+"/nothing", nil)
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"on": true, "keep_days": 90})

	// Each person sees their own; another business nothing.
	viewer := addMember(t, w.world, owner, "vee", "viewer")
	if got := viewer.must(200, "GET", "/v1/voice/commands", nil)["commands"].([]any); len(got) != 0 {
		t.Errorf("another member's commands: %v", got)
	}
	viewer.must(404, "GET", "/v1/voice/commands/"+spent.String()+"/recording", nil)
	other := w.tenant(t, "Bola Builders", "bola@voice.test")
	if got := other.must(200, "GET", "/v1/voice/commands", nil)["commands"].([]any); len(got) != 0 {
		t.Errorf("another business: %v", got)
	}

	// Settings: kept 30 days; off refuses new ones.
	if s := owner.must(200, "GET", "/v1/voice/settings", nil); s["on"] != true || s["at_once"] != true || s["keep_days"].(float64) != 90 ||
		s["big_figure_learnt_kobo"].(float64) != 10_000_000 || s["month"].(map[string]any)["commands"].(float64) != 9 || s["month"].(map[string]any)["people"].(float64) != 1 {
		t.Fatalf("settings: %v", s)
	}
	owner.must(400, "PUT", "/v1/voice/settings", map[string]any{"on": true, "keep_days": 45})
	viewer.must(403, "PUT", "/v1/voice/settings", map[string]any{"on": false, "keep_days": 30})
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"on": false, "keep_days": 30})
	if code, _ := owner.voiceSay(t, uuid.New(), recording(20, "spent 1k on soap"), time.Now()); code != 409 {
		t.Errorf("voice off: %d", code)
	}
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"on": true, "keep_days": 30})
	// Not audio: refused.
	if code, _ := owner.voiceSay(t, uuid.New(), []byte("#!/bin/sh\necho\n"), time.Now()); code != 400 {
		t.Errorf("a script: %d", code)
	}

	// Past its keeping time, the recording is deleted; the words stay.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET audio_until = now() - interval '1 minute' WHERE id = $1`, spent); err != nil {
		t.Fatal(err)
	}
	if err := w.srv.WhatsAppTick(ctx); err != nil {
		t.Fatal(err)
	}
	if v := owner.voiceEnded(t, spent); v["has_recording"] != false || v["words"] != "spent 12k on diesel at Total" {
		t.Errorf("kept past its time: %v", v)
	}
	owner.must(410, "GET", "/v1/voice/commands/"+spent.String()+"/recording", nil)
	// The speaker deletes a recording whenever they like.
	owner.must(204, "DELETE", "/v1/voice/commands/"+big.String()+"/recording", nil)
	if v := owner.voiceEnded(t, big); v["has_recording"] != false {
		t.Errorf("deleted: %v", v)
	}
}
