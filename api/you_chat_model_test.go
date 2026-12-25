package api_test

import (
	"bytes"
	"mime/multipart"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/voice"
)

// The Taskiem chat on You reads with the model too (the founder, 22
// December 2026: "Recharge @israel 100 airtime MTN." was not understood
// there): told what You can do and nothing of a business's, a command it
// gives is done at once as its card, never "I think you mean".
func TestYouChatModel(t *testing.T) {
	w := newYouPayWorld(t)
	var prompts []string
	fake := &ai.Fake{Respond: func(req ai.Request) (*ai.Response, error) {
		p := ai.PromptText(req)
		prompts = append(prompts, p)
		if strings.Contains(p, "na for baby snacks") {
			return &ai.Response{Text: `{"kind":"command","id":"","pick":"","values":[],"command":"send 20k to @adeyemi gtbank for baby snacks","reply":""}`}, nil
		}
		return &ai.Response{Text: `{"kind":"cannot","id":"","pick":"","values":[],"command":"","reply":"Selling is done in a business's chat, not here."}`}, nil
	}}
	w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN}, Model: fake}
	tolu, toluID, _, _ := w.person(t, "+2348031119051")
	w.pin(t, toluID)
	tolu.must(201, "POST", "/v1/me/saved", map[string]any{"name": "adeyemi", "title": "Adeyemi", "bank_name": "GTBank", "account_number": fitting(t, "058", "012345670")})
	tolu.must(201, "POST", "/v1/me/saved/group", map[string]any{"name": "adeyemi", "saved": map[string]any{"title": "Adeyemi", "bank_name": "OPay", "account_number": "2222225485"}})

	// Everyday words: the model's command, its card at once.
	got, id, _ := youSays(t, tolu, "abeg help me send 20k give adeyemi gtb, na for baby snacks")
	if id == "" || !strings.Contains(got, "₦20,000") || strings.Contains(got, "I think you mean") {
		t.Fatalf("paid from everyday words: %q (%s)", got, id)
	}
	if len(prompts) != 1 {
		t.Fatalf("asked the model %d times", len(prompts))
	}
	p := prompts[0]
	for _, want := range []string{"own money on Taskiem (You)", "*recharge 500 MTN airtime to @mum*", "*balance*", "*pay my share*", "@adeyemi (group of", "pay.person"} {
		if !strings.Contains(p, want) {
			t.Fatalf("You's list lacks %q: %s", want, p)
		}
	}
	for _, not := range []string{"sales.sell", "money.invoice", "Record a sale", "This business is"} {
		if strings.Contains(p, not) {
			t.Fatalf("You's list has a business's %q: %s", not, p)
		}
	}

	// A command in its own shape is read without the model.
	if got, id, _ := youSays(t, tolu, "send 5k to @adeyemi gtbank for transport"); id == "" || !strings.Contains(got, "₦5,000") || len(prompts) != 1 {
		t.Fatalf("a command in its shape: %q, %d prompts", got, len(prompts))
	}

	// A business's work: the model's answer that it is not here.
	if got, _, _ := youSays(t, tolu, "I sold two bags of rice today"); !strings.Contains(got, "Selling is done in a business's chat") {
		t.Fatalf("a business's work: %q", got)
	}
}

// The same with the real model (TASKIEM_REAL_MODEL, as the real-message
// suite): everyday words on You, the founder's own first.
func TestYouChatRealModel(t *testing.T) {
	w := newYouPayWorld(t)
	prov := realModelProvider(t)
	if prov == nil {
		t.Skip("TASKIEM_REAL_MODEL is not set")
	}
	w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN}, Model: prov}
	tolu, toluID, _, _ := w.person(t, "+2348031119052")
	w.pin(t, toluID)
	tolu.must(201, "POST", "/v1/me/saved", map[string]any{"kind": "person", "name": "israel", "title": "Israel", "details": map[string]any{"phone": "08035550123"}})
	tolu.must(201, "POST", "/v1/me/saved/group", map[string]any{"name": "israel",
		"saved": map[string]any{"kind": "place", "title": "Israel's shop", "details": map[string]any{"line": "4 Allen Avenue", "area": "Ikeja"}}})
	tolu.must(201, "POST", "/v1/me/saved", map[string]any{"name": "adeyemi", "title": "Adeyemi", "bank_name": "GTBank", "account_number": fitting(t, "058", "012345670")})
	tolu.must(201, "POST", "/v1/me/saved/group", map[string]any{"name": "adeyemi", "saved": map[string]any{"title": "Adeyemi", "bank_name": "OPay", "account_number": "2222225485"}})
	for _, c := range []struct {
		say       string
		has, lack []string
	}{
		{"Recharge @israel 100 airtime MTN.", []string{"₦100", "MTN"}, []string{"Pay someone", "Which", "did not understand"}},
		{"top up israel's line with 500", []string{"₦500", "MTN"}, []string{"Pay someone", "did not understand"}},
		{"abeg load 200 credit for 08051234567", []string{"₦200", "Glo"}, []string{"Pay someone", "did not understand"}},
		{"buy 1GB data for israel", []string{"1GB"}, []string{"Pay someone", "did not understand"}},
		{"send 5k to adeyemi", []string{"Which account for @adeyemi?"}, []string{"did not understand"}},
		{"send 5k to adeyemi's opay for transport", []string{"₦5,000", "opay"}, []string{"Which account", "What is it for?", "did not understand"}},
		{"how much is left in my wallet?", []string{"₦"}, []string{"did not understand"}},
		{"renew my dstv compact, smartcard 7027123456", []string{"DStv Compact", "ADA OBI"}, []string{"Which DStv bouquet", "Pay someone", "did not understand"}},
		{"record a sale of 2 bags of rice", nil, []string{"did not understand", "Ready to"}},
	} {
		got, _, _ := youSays(t, tolu, c.say)
		var wrong []string
		for _, h := range c.has {
			if !strings.Contains(strings.ToLower(got), strings.ToLower(h)) {
				wrong = append(wrong, "lacks "+h)
			}
		}
		for _, l := range c.lack {
			if strings.Contains(strings.ToLower(got), strings.ToLower(l)) {
				wrong = append(wrong, "has "+l)
			}
		}
		if len(wrong) > 0 {
			t.Errorf("%q: %s; got %q", c.say, strings.Join(wrong, ", "), got)
		} else {
			t.Logf("%q: %q", c.say, got)
		}
		youSays(t, tolu, "cancel")
	}
}

// A voice note in the Taskiem chat on You (the founder, 23 December
// 2026): put in words and read as typed, by You's own reading; a photo
// is refused there.
func TestYouChatVoiceNote(t *testing.T) {
	w := newYouPayWorld(t)
	w.srv.Media = newProjectStorage(t).service()
	tr := &voice.Fake{Text: "balance"}
	w.srv.Voice = &api.VoiceSettings{Provider: tr, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 30 * time.Second}, Retention: time.Hour}
	tolu, toluID, _, _ := w.person(t, "+2348031119053")
	w.pin(t, toluID)
	send := func(name string, data []byte) (int, map[string]any) {
		t.Helper()
		var b bytes.Buffer
		mw := multipart.NewWriter(&b)
		fw, _ := mw.CreateFormFile("file", name)
		_, _ = fw.Write(data)
		_ = mw.Close()
		return tolu.rawPost(t, "/v1/me/taskiem-chat/files", mw.FormDataContentType(), b.Bytes())
	}
	code, said := send("voice-note.ogg", voice.TestOgg(3, 50))
	if code != 200 || !strings.Contains(jsonText(said), "Your Taskiem wallet holds") || len(tr.Calls()) != 1 {
		t.Fatalf("a voice note on You: %d %v (%d calls)", code, said, len(tr.Calls()))
	}
	// What was heard is the reply's quote, as in a business's chat.
	vm := said["messages"].([]any)
	if heard, _ := vm[len(vm)-1].(map[string]any)["heard"].(map[string]any); vm[0].(map[string]any)["kind"] != "voice" || heard["words"] != "balance" {
		t.Fatalf("heard on You: %v", vm)
	}
	// Its recording kept (where the deployment keeps files), played and
	// deleted at You's own address.
	note := vm[0].(map[string]any)["id"].(string)
	if v, _ := vm[0].(map[string]any)["voice"].(map[string]any); v["playable"] != true {
		t.Fatalf("the recording not kept on You: %v", vm[0])
	}
	{
		if code, _, _ := tolu.rawGet(t, "/v1/me/taskiem-chat/"+note+"/recording"); code != 200 {
			t.Fatalf("played on You: %d", code)
		}
		tolu.must(204, "DELETE", "/v1/me/taskiem-chat/"+note+"/recording", nil)
		if code, _, _ := tolu.rawGet(t, "/v1/me/taskiem-chat/"+note+"/recording"); code != 410 {
			t.Fatalf("deleted on You: %d", code)
		}
	}
	if code, _ := send("cake.jpg", photo(t)); code != 400 {
		t.Fatalf("a photo on You: %d", code)
	}
}
