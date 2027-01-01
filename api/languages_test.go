package api_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

func yo(id string, kv ...string) string { return lang.Default().Text(lang.YO, id, kv...) }

func TestWhatsAppLanguages(t *testing.T) {
	w := newWAWorld(t)
	w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN}}
	owner := w.tenant(t, "Acme", "owner@acme.test")
	w.bind(t, owner, "+2348010000001")

	// Off by default: Yoruba is not understood, and replies are English.
	if got := w.say(t, "+2348010000001", "ìrànlọ́wọ́"); !strings.HasPrefix(got, "[Acme] Sorry, I did not understand that.") {
		t.Fatalf("before: %q", got)
	}
	got := owner.must(200, "GET", "/v1/languages", nil)
	// voice_notes says Settings › Voice (on by default), no setting of its
	// own; sent, it is ignored.
	if toJSON(got["on"]) != `["en"]` || got["voice_notes"] != true || got["voice_available"] != false {
		t.Fatalf("settings: %v", got)
	}
	owner.must(400, "PUT", "/v1/languages", map[string]any{"languages": []string{"fr"}})
	owner.must(400, "PUT", "/v1/languages", map[string]any{"languages": []string{"yo"}, "default_language": "ha"})
	owner.must(200, "PUT", "/v1/languages", map[string]any{"voice_notes": false})
	got = owner.must(200, "PUT", "/v1/languages", map[string]any{"languages": []string{"yo", "pcm"}})
	if toJSON(got["on"]) != `["en","yo","pcm"]` {
		t.Fatalf("on: %v", got)
	}

	// Asking which, then choosing: replies switch, with the draft note.
	if got := w.say(t, "+2348010000001", "language"); !strings.Contains(got, "Yorùbá, Pidgin") {
		t.Fatalf("language: %q", got)
	}
	got2 := w.say(t, "+2348010000001", "language yoruba")
	if !strings.Contains(got2, yo("lang.switched", "language", "Yorùbá")) || !strings.Contains(got2, yo("lang.draft_note")) {
		t.Fatalf("switched: %q", got2)
	}
	if got := w.say(t, "+2348010000001", "help all"); !strings.Contains(got, yo("wa.help.intro")) || !strings.Contains(got, "*language*") {
		t.Fatalf("help in Yoruba: %q", got)
	}
	// Yoruba words work, and English ones still do.
	if got := w.say(t, "+2348010000001", "Fagilé"); got != "[Acme] "+yo("wa.nothing_to_cancel") {
		t.Fatalf("cancel: %q", got)
	}
	if got := w.say(t, "+2348010000001", "status"); !strings.Contains(got, yo("wa.status.none")) {
		t.Fatalf("status: %q", got)
	}
	// A chosen language is not replaced by detection.
	if got := w.say(t, "+2348010000001", "abeg wetin dey happen today"); !strings.HasPrefix(got, "[Acme] "+yo("wa.not_understood")) ||
		!strings.Contains(got, "send *language pidgin*") {
		t.Fatalf("chosen kept: %q", got)
	}

	// But the words for it in a language that is not the chat's change it.
	w.say(t, "+2348010000001", "language english")
	if got := w.say(t, "+2348010000001", "èdè yoruba"); !strings.Contains(got, yo("lang.switched", "language", "Yorùbá")) {
		t.Fatalf("asked in Yoruba once English was chosen: %q", got)
	}

	// Another person: Pidgin detected from the first message.
	bob := w.member(t, owner, "bob@acme.test", "viewer")
	w.bind(t, bob, "+2348010000002")
	pcm := func(id string, kv ...string) string { return lang.Default().Text(lang.PCM, id, kv...) }
	got3 := w.say(t, "+2348010000002", "abeg wetin fail today")
	if !strings.Contains(got3, pcm("lang.detected", "language", "Pidgin")) || !strings.Contains(got3, pcm("wa.status.none")) {
		t.Fatalf("detected: %q", got3)
	}
	if got := w.say(t, "+2348010000002", "language english"); got != "[Acme] From now on I will write to you in English in this chat. Your other chats with Taskiem keep their own language." {
		t.Fatalf("back to English: %q", got)
	}
	// Chosen English sticks.
	if got := w.say(t, "+2348010000002", "abeg wetin fail today"); !strings.HasPrefix(got, "[Acme] Sorry, I did not understand that.") {
		t.Fatalf("english kept: %q", got)
	}
	// A language that is not on cannot be chosen.
	if got := w.say(t, "+2348010000002", "language hausa"); !strings.Contains(got, "Hausa is not available here") {
		t.Fatalf("hausa: %q", got)
	}

	// The tenant turns its languages off: English again, whatever was chosen.
	owner.must(200, "PUT", "/v1/languages", map[string]any{"languages": []string{}})
	if got := w.say(t, "+2348010000001", "help all"); !strings.Contains(got, "You can send:") {
		t.Fatalf("off again: %q", got)
	}
	// Changes are audited.
	if n := countRows(t, w.world, `SELECT count(*) FROM audit_log WHERE action = 'channel.languages.update'`); n != 3 {
		t.Fatalf("audited %d", n)
	}
}

func TestWhatsAppModelRoutesOtherLanguages(t *testing.T) {
	w := newWAWorld(t)
	answer := `{"intent":"status","argument":""}`
	fake := &ai.Fake{Respond: func(req ai.Request) (*ai.Response, error) { return &ai.Response{Text: answer}, nil }}
	w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN, lang.YO}, Model: fake}
	owner := w.tenant(t, "Acme", "owner@acme.test")
	w.bind(t, owner, "+2348010000003")

	// English is never routed by the model: what nothing recognised goes
	// to it only for help with the person's own commands (chat_understand.go).
	w.say(t, "+2348010000003", "what is going on with my stuff")
	for _, req := range fake.Requests() {
		if !strings.Contains(ai.PromptText(req), "<commands>") {
			t.Fatalf("English routed by the model: %s", ai.PromptText(req))
		}
	}
	before := len(fake.Requests())
	w.say(t, "+2348010000003", "language yo")
	got := w.say(t, "+2348010000003", "Ṣé nǹkan kan bàjẹ́? Pe mi lórí 08031234567")
	if !strings.Contains(got, yo("wa.status.none")) {
		t.Fatalf("routed: %q", got)
	}
	// The model reads the person's own words first, in their language too;
	// this answer is not one of its kinds, so the routing reads it after.
	reqs := fake.Requests()[before:]
	if len(reqs) != 2 || !strings.Contains(ai.PromptText(reqs[0]), "<commands>") || !strings.Contains(ai.PromptText(reqs[1]), "Yoruba (yo)") {
		t.Fatalf("requests: %d %v", len(reqs), reqs)
	}
	for _, r := range reqs {
		if strings.Contains(ai.PromptText(r), "08031234567") {
			t.Fatalf("a phone number sent to the model: %s", ai.PromptText(r))
		}
	}
	if n := countRows(t, w.world, `SELECT count(*) FROM ai_interactions WHERE kind = 'intent' AND outcome = 'valid' AND build_id IS NULL AND messages::text NOT LIKE '%08031234567%'`); n != 1 {
		t.Fatalf("recorded %d", n)
	}
	// The model cannot confirm anything.
	answer = `{"intent":"yes","argument":""}`
	if got := w.say(t, "+2348010000003", "Mo gba"); !strings.HasPrefix(got, "[Acme] "+yo("wa.not_understood")) {
		t.Fatalf("yes from the model: %q", got)
	}
	// A provider failure leaves the message unrecognised.
	fake.Respond = func(ai.Request) (*ai.Response, error) { return nil, errors.New("down") }
	if got := w.say(t, "+2348010000003", "Mo fẹ́ mọ̀"); !strings.HasPrefix(got, "[Acme] "+yo("wa.not_understood")) {
		t.Fatalf("provider down: %q", got)
	}
}

func TestWhatsAppVoiceNotes(t *testing.T) {
	w := newWAWorld(t)
	tr := &voice.Fake{Text: "status"}
	w.srv.Voice = &api.VoiceSettings{Provider: tr, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 30 * time.Second}, Retention: time.Hour}
	owner := w.tenant(t, "Acme", "owner@acme.test")
	const num = "+2348010000004"
	w.bind(t, owner, num)
	audio := func(id string) string {
		t.Helper()
		got := w.send(t, num, whatsapptest.Audio(id, "audio/ogg; codecs=opus", true))
		if len(got) != 1 {
			t.Fatalf("%s: %d replies: %+v", id, len(got), got)
		}
		return got[0].Text
	}
	w.graph.AddMedia("m-ok", "audio/ogg; codecs=opus", voice.TestOgg(5, 100), 0)

	// Voice off for the business (Settings › Voice, the one switch): asked
	// to type, nothing fetched or sent.
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"on": false, "keep_days": 90})
	if got := audio("m-ok"); got != "[Acme] Voice is off for this business, so nothing was recorded. Turn it on in Settings › Voice." {
		t.Fatalf("off: %q", got)
	}
	if len(tr.Calls()) != 0 || w.graph.Downloads() != 0 {
		t.Fatal("transcribed while off")
	}
	// Voice on: the voice note is a voice command (voice_chat_test.go). Its
	// reading as typed, its limits, transcripts and retention are the Taskiem
	// chat's now (taskiem_chat_test.go): one switch, no WhatsApp reading of
	// its own (the founder, 23 December 2026).
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"on": true, "keep_days": 90})
	var kept int
	before := countRows(t, w.world, `SELECT count(*) FROM voice_commands`)
	w.send(t, num, whatsapptest.Audio("m-ok", "audio/ogg; codecs=opus", true))
	if kept = countRows(t, w.world, `SELECT count(*) FROM voice_commands`); kept != before+1 {
		t.Fatalf("voice on, kept as a voice command: %d -> %d", before, kept)
	}

	// Read after the reply: ended before the transcripts are counted.
	for i := 0; countRows(t, w.world, `SELECT count(*) FROM voice_commands WHERE state IN ('received', 'heard')`) > 0; i++ {
		if i > 100 {
			t.Fatal("the voice command was never read")
		}
		time.Sleep(50 * time.Millisecond)
	}
	heard := len(tr.Calls())

	// An unbound number's voice note is never transcribed.
	if got := w.send(t, "+2348019999999", whatsapptest.Audio("m-ok", "audio/ogg", true)); len(got) != 1 || !strings.Contains(got[0].Text, "not linked") || len(tr.Calls()) != heard {
		t.Fatalf("unbound: %+v", got)
	}
}

func TestUSSDTextsInTheTenantLanguage(t *testing.T) {
	r := newUSSDRig(t, 1)
	r.edges[0].Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN, lang.YO}}
	// English until the tenant picks a default.
	if _, body := r.dial(t, 0, "s-en", ussdPhone, "*999#", ""); body != "END This service is not available." {
		t.Fatalf("english: %q", body)
	}
	r.owner.must(200, "PUT", "/v1/languages", map[string]any{"default_language": "yo"})
	_, body := r.dial(t, 0, "s-yo", ussdPhone, "*999#", "")
	if body != "END "+lang.ASCII(yo("ussd.gone")) || body != "END Ise yii ko si." {
		t.Fatalf("yoruba: %q", body)
	}
}

func countRows(t *testing.T, w *world, q string) int {
	t.Helper()
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), q).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// A chat's words do not stay in ai_interactions (finding F50): a message
// routed through the model, and the model's answer, named people and
// amounts that pattern redaction leaves, kept in plain text for good. The
// record keeps the tokens and what happened, for the budget and billing.
func TestChatModelCallsKeepNoText(t *testing.T) {
	w := newWAWorld(t)
	fake := &ai.Fake{Respond: func(req ai.Request) (*ai.Response, error) {
		return &ai.Response{Text: `{"intent":"owes","argument":"Chinedu Okafor owes 15000 for rice"}`, StopReason: "end_turn", Model: "fake-model",
			Usage: ai.Usage{InputTokens: 300, OutputTokens: 20}}, nil
	}}
	w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN, lang.PCM}, Model: fake}
	owner := w.tenant(t, "Acme", "owner@acme.test")
	w.bind(t, owner, "+2348010000004")
	w.say(t, "+2348010000004", "language pcm")
	w.say(t, "+2348010000004", "Chinedu Okafor for Ikeja owe me 15k for rice")
	if n := len(fake.Requests()); n < 1 {
		t.Fatalf("%d model requests", n)
	}
	// Nor does the model's help with a message nothing recognised.
	var words int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM ai_interactions WHERE messages::text || ' ' || COALESCE(response, '') ~ '(Chinedu|rice)'`).Scan(&words); err != nil || words != 0 {
		t.Fatalf("words kept: %d %v", words, err)
	}
	var kept string
	var tokens int64
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT messages::text || ' ' || COALESCE(response, ''), total_tokens FROM ai_interactions
		WHERE kind = 'intent' AND outcome = 'valid' AND build_id IS NULL`).Scan(&kept, &tokens); err != nil {
		t.Fatal(err)
	}
	if tokens != 320 || strings.Contains(kept, "Chinedu") || strings.Contains(kept, "15") || strings.Contains(kept, "rice") {
		t.Fatalf("recorded %q, %d tokens", kept, tokens)
	}
}
