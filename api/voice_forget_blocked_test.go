package api_test

import (
	"context"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/voice"
)

// A person the business has blocked can still delete the recording of a
// voice note they sent it: the business's copy goes, and their own. The
// block stops their messages, not their say over their own recording.
func TestBlockedPersonDeletesTheirOwnVoiceRecording(t *testing.T) {
	ctx := context.Background()
	w := newDoorShopWorld(t)
	owner := w.owner
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(voice.Audio) (voice.Transcript, error) {
		return voice.Transcript{Text: "Can I come at 5?"}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}, Retention: time.Hour}
	w.srv.OrderReadInline = true
	owner.must(200, "PUT", "/v1/languages", map[string]any{"languages": []string{}, "voice_notes": true})
	tolu, _ := w.personIn(t, "+2348031110001")
	id := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	thread := owner.must(200, "GET", "/v1/customer-chats", nil)["chats"].([]any)[0].(map[string]any)["id"].(string)
	code, sent := tolu.postFile(t, "/v1/me/chats/"+id+"/files", "note.ogg", voice.TestOgg(3, 100), nil)
	if code != 201 {
		t.Fatalf("sent: %d %v", code, sent)
	}
	msg := sent["id"].(string)
	if code, _, _ := owner.rawGet(t, "/v1/customer-chats/"+thread+"/messages/"+msg+"/voice"); code != 200 {
		t.Fatalf("the business plays it: %d", code)
	}

	owner.must(204, "POST", "/v1/customer-chats/"+thread+"/block", nil)
	// Blocked: no new message.
	if st, _ := tolu.do("POST", "/v1/me/chats/"+id+"/messages", map[string]any{"text": "Hello?", "client_id": "m2"}); st == 201 {
		t.Fatal("a blocked person's message went through")
	}
	tolu.must(204, "DELETE", "/v1/me/chats/"+id+"/messages/"+msg+"/voice", nil)
	var kept int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM customer_said WHERE tenant_id = $1 AND message_id = $2 AND audio_path IS NOT NULL`, w.biz, msg).Scan(&kept); err != nil || kept != 0 {
		t.Errorf("the business still keeps the recording (%d, %v)", kept, err)
	}
	if code, _, _ := owner.rawGet(t, "/v1/customer-chats/"+thread+"/messages/"+msg+"/voice"); code == 200 {
		t.Error("the business still plays the recording")
	}
	if code, _, _ := tolu.rawGet(t, "/v1/me/chats/"+id+"/messages/"+msg+"/voice"); code == 200 {
		t.Error("the person's own copy is still there")
	}
	if n := w.audits(t, "customer.voice.forget", personID(t, tolu)); n != 1 {
		t.Errorf("%d entries in the business's audit for the delete, want 1", n)
	}
}
