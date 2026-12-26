package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/voice"
)

// A voice note in the Taskiem chat (chat_voice_note.go): its recording is
// kept as a voice command's is, in the business's own storage, until the
// business's keeping time; it plays back to the person who sent it only,
// and they delete it; past its keeping time (or its message's) the sweep
// deletes it, the note saying how long it was. The reply carries what was
// heard as its own part, sealed, the beta line under the answer.
func TestTaskiemVoiceNote(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	store := newProjectStorage(t)
	w.srv.Media = store.service()
	owner := w.tenant(t, "Ada's Kitchen", "ada@voicenote.test")
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Text: "status"}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 30 * time.Second}, Retention: time.Hour}
	owner.must(200, "PUT", "/v1/languages", map[string]any{"voice_notes": true})
	files := func() int {
		t.Helper()
		store.mu.Lock()
		defer store.mu.Unlock()
		return len(store.files)
	}
	send := func() (map[string]any, map[string]any) {
		t.Helper()
		code, said := owner.taskiemFile(t, "voice-note.ogg", voice.TestOgg(3, 50), "")
		if code != 200 {
			t.Fatalf("a voice note: %d %v", code, said)
		}
		ms := said["messages"].([]any)
		return ms[0].(map[string]any), ms[len(ms)-1].(map[string]any)
	}

	// Sent: the note with its length, playable; the reply's quote.
	note, reply := send()
	v, _ := note["voice"].(map[string]any)
	if note["kind"] != "voice" || v["seconds"] != float64(3) || v["playable"] != true {
		t.Fatalf("the note: %v", note)
	}
	heard, _ := reply["heard"].(map[string]any)
	if heard["words"] != "status" || heard["note"] != "Voice notes are in beta, so please check this." {
		t.Fatalf("the reply's quote: %v", reply)
	}
	if text := reply["text"].(string); strings.Contains(text, "Voice notes are in beta") || strings.Contains(text, "I heard") || strings.TrimSpace(text) == "" {
		t.Errorf("the reply's words are the answer alone: %q", text)
	}
	if files() != 1 {
		t.Fatalf("stored: %d", files())
	}
	id := note["id"].(string)
	// As read again.
	hist := owner.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any)
	var gotNote, gotReply map[string]any
	for _, m := range hist {
		m := m.(map[string]any)
		if m["id"] == id {
			gotNote = m
		}
		if m["id"] == reply["id"] {
			gotReply = m
		}
	}
	if gv, _ := gotNote["voice"].(map[string]any); gv["seconds"] != float64(3) || gv["playable"] != true {
		t.Fatalf("the note read again: %v", gotNote)
	}
	if gh, _ := gotReply["heard"].(map[string]any); gh["words"] != "status" || gotReply["text"] != reply["text"] {
		t.Fatalf("the reply read again: %v", gotReply)
	}
	// Sealed, and kept for the business's keeping time (90 days unless chosen).
	var plain, days int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM chat_history WHERE heard::text LIKE '%status%' OR heard::text LIKE '%beta%'`).Scan(&plain); err != nil || plain != 0 {
		t.Errorf("what was heard sealed: %d %v", plain, err)
	}
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT round(extract(epoch FROM voice_until - now()) / 86400)::int FROM chat_history WHERE id = $1`, id).Scan(&days); err != nil || days != 90 {
		t.Errorf("kept for: %d days %v", days, err)
	}
	// The keeping time changed in Settings › Voice: kept that long from
	// when it was sent, as voice commands' recordings are.
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"on": true, "keep_days": 30})
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT round(extract(epoch FROM voice_until - created_at) / 86400)::int FROM chat_history WHERE id = $1`, id).Scan(&days); err != nil || days != 30 {
		t.Errorf("kept for, once changed: %d days %v", days, err)
	}

	// Played back, to the person who sent it only.
	if code, _, body := owner.getRaw(t, "/v1/taskiem-chat/"+id+"/recording"); code != 200 || len(body) == 0 {
		t.Fatalf("play: %d", code)
	}
	viewer := addMember(t, w.world, owner, "vee", "viewer")
	if code, _ := viewer.do("GET", "/v1/taskiem-chat/"+id+"/recording", nil); code != 404 {
		t.Errorf("another member plays it: %d", code)
	}
	other := w.tenant(t, "Bola Builders", "bola@voicenote.test")
	if code, _ := other.do("GET", "/v1/taskiem-chat/"+id+"/recording", nil); code != 404 {
		t.Errorf("another business plays it: %d", code)
	}
	if code, _ := owner.do("GET", "/v1/taskiem-chat/"+reply["id"].(string)+"/recording", nil); code != 404 {
		t.Errorf("a reply is no voice note: %d", code)
	}

	// Deleted: by who sent it only; the note stays, saying how long it was.
	viewer.must(404, "DELETE", "/v1/taskiem-chat/"+id+"/recording", nil)
	if files() != 1 {
		t.Fatalf("deleted by another member: %d", files())
	}
	owner.must(204, "DELETE", "/v1/taskiem-chat/"+id+"/recording", nil)
	if files() != 0 {
		t.Errorf("the file deleted: %d", files())
	}
	if code, _ := owner.do("GET", "/v1/taskiem-chat/"+id+"/recording", nil); code != 410 {
		t.Errorf("played after deleting: %d", code)
	}
	owner.must(204, "DELETE", "/v1/taskiem-chat/"+id+"/recording", nil) // again: nothing to do
	for _, m := range owner.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
		m := m.(map[string]any)
		if m["id"] == id {
			if gv, _ := m["voice"].(map[string]any); gv["seconds"] != float64(3) || gv["playable"] != false {
				t.Errorf("the deleted note: %v", m)
			}
		}
	}
	var audits int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action = 'voice.recording.delete' AND target = $1`, id).Scan(&audits); err != nil || audits != 1 {
		t.Errorf("audited: %d %v", audits, err)
	}

	// Past its keeping time: the sweep deletes it, as a voice command's.
	late, _ := send()
	if files() != 1 {
		t.Fatalf("stored again: %d", files())
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE chat_history SET voice_until = now() - interval '1 minute' WHERE id = $1`, late["id"]); err != nil {
		t.Fatal(err)
	}
	if err := w.srv.WhatsAppTick(ctx); err != nil {
		t.Fatal(err)
	}
	var kept bool
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT voice_path IS NOT NULL FROM chat_history WHERE id = $1`, late["id"]).Scan(&kept); err != nil || kept || files() != 0 {
		t.Errorf("swept: kept %v, files %d, %v", kept, files(), err)
	}
	if code, _ := owner.do("GET", "/v1/taskiem-chat/"+late["id"].(string)+"/recording", nil); code != 410 {
		t.Errorf("played past its keeping time: %d", code)
	}

	// Its message past the history's keeping time: the recording goes
	// first, then the message.
	last, _ := send()
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE chat_history SET expires_at = now() - interval '1 minute' WHERE id = $1`, last["id"]); err != nil {
		t.Fatal(err)
	}
	if err := w.srv.WhatsAppTick(ctx); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM chat_history WHERE id = $1`, last["id"]).Scan(&left); err != nil || left != 0 || files() != 0 {
		t.Errorf("purged with its recording: %d rows, %d files, %v", left, files(), err)
	}
}

// VF2 vf-chat-voice: a voice note in the Taskiem chat keeps the rules a
// voice command's recording does: one heard counts in the month; over the
// business's month, and a WebM over the length, are each refused before
// the speech service hears anything.
func TestTaskiemVoiceNoteKeepsTheRules(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.Media = newProjectStorage(t).service()
	owner := w.tenant(t, "Ada's Kitchen", "ada@voicerules.test")
	fake := &voice.Fake{Text: "status"}
	w.srv.Voice = &api.VoiceSettings{Provider: fake, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 30 * time.Second}, Retention: time.Hour}
	owner.must(200, "PUT", "/v1/languages", map[string]any{"voice_notes": true})
	said := func(name string, data []byte) string {
		t.Helper()
		code, out := owner.taskiemFile(t, name, data, "")
		if code != 200 {
			t.Fatalf("a voice note: %d %v", code, out)
		}
		ms := out["messages"].([]any)
		return ms[len(ms)-1].(map[string]any)["text"].(string)
	}
	// Heard: counted in the month.
	said("voice-note.ogg", voice.TestOgg(3, 61))
	if n := len(fake.Calls()); n != 1 {
		t.Fatalf("heard: %d calls", n)
	}
	if m := owner.must(200, "GET", "/v1/voice/settings", nil)["month"].(map[string]any); m["seconds"].(float64) < 3 {
		t.Fatalf("the month after a chat voice note: %v", m)
	}
	// A WebM over the length: refused, not heard.
	if text := said("voice-note.webm", voice.TestWebM(90, 0)); !strings.Contains(text, "30") {
		t.Errorf("a 90 s WebM: %q", text)
	}
	// Over the business's month.
	tenant := tenantID(t, owner)
	if err := w.env.Store.SetLimits(ctx, tenant, map[string]any{"voice_minutes_monthly": 1}, "test"); err != nil {
		t.Fatal(err)
	}
	w.env.Store.ForgetLimits(tenant)
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO voice_answers_heard (tenant_id, user_id, seconds) VALUES ($1, NULL, 56)`, tenant); err != nil {
		t.Fatal(err)
	}
	if text := said("voice-note.ogg", voice.TestOgg(3, 62)); !strings.Contains(text, "voice minutes for the month") {
		t.Errorf("over the month: %q", text)
	}
	if n := len(fake.Calls()); n != 1 {
		t.Errorf("the speech service heard %d notes; want only the first", n)
	}
}

// Review of VF2: a chat voice note's count is given back even when what
// failed was its request's time running out.
func TestChatVoiceGivenBackAfterTimeout(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	owner := w.tenant(t, "Ada's Kitchen", "ada@voicegive.test")
	tenant, user := tenantID(t, owner), userID(t, owner)
	var heard uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `INSERT INTO voice_answers_heard (tenant_id, user_id, command_id, seconds) VALUES ($1, $2, NULL, 40) RETURNING id`,
		tenant, user).Scan(&heard); err != nil {
		t.Fatal(err)
	}
	gone, cancel := context.WithCancel(ctx)
	cancel()
	w.srv.ChatVoiceGiveBack(gone, tenant, heard)
	var n int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM voice_answers_heard WHERE id = $1`, heard).Scan(&n); err != nil || n != 0 {
		t.Fatalf("still counted: %d %v", n, err)
	}
}
