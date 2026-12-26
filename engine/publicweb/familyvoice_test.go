package publicweb

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/schools"
	"github.com/israel-duff/taskiem/engine/voice"
)

// fakeVoices counts a link's questions as the database function does: 20
// a day, voice off or over the month as set.
type fakeVoices struct {
	f         *fakeFamilies
	asked     int
	seconds   int
	off, over bool
}

func (v *fakeVoices) Question(_ context.Context, h []byte, kind string, seconds int, record bool) (string, error) {
	if !bytes.Equal(h, schools.FamilyTokenHash(familyToken)) {
		return "", nil
	}
	if v.f.link.ExpiresAt.Before(time.Now()) {
		return "expired", nil
	}
	if kind == "voice" && v.off {
		return "off", nil
	}
	if kind == "voice" && v.over {
		return "over", nil
	}
	if v.asked >= 20 {
		return "limited", nil
	}
	if record {
		v.asked++
		v.seconds += seconds
	}
	return "ok", nil
}

func askVoice(h http.Handler, audio []byte) (*httptest.ResponseRecorder, map[string]any) {
	req := httptest.NewRequest(http.MethodPost, "http://"+formHost+"/s/"+familyToken+"/ask?voice=1", bytes.NewReader(audio))
	req.Header.Set("Content-Type", "audio/ogg")
	req.RemoteAddr = "203.0.113.9:4000"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w, out
}

// TestFamilyAsk: the family page's questions (docs/spec/voice.md §36).
// Typed with no script, by voice with it; answered from the link's own
// children only; another child's name answered with whom it can answer
// about; 20 a day a link; an expired link asks nothing; with no speech
// service, or the school's voice off, Ask by voice is not offered, and
// without script its bar stays hidden.
func TestFamilyAsk(t *testing.T) {
	f, s := familyWorld(t, false)
	h := s.Handler()

	// No speech service: the typed box only.
	body := get(h, "GET", formHost, "/s/"+familyToken).Body.String()
	if !strings.Contains(body, `action="/s/`+familyToken+`/ask"`) || !strings.Contains(body, "Ask a question") || strings.Contains(body, "data-ask-voice") {
		t.Fatalf("no speech: %s", body)
	}

	heard := "How much do I still owe for Chidi?"
	s.Speech = &voice.Fake{Respond: func(voice.Audio) (voice.Transcript, error) { return voice.Transcript{Text: heard}, nil }}
	fv := &fakeVoices{f: f}
	s.FamilyVoice = fv

	// With voice: the bar, hidden until its script shows it, and the
	// microphone allowed on this page alone.
	res := get(h, "GET", formHost, "/s/"+familyToken)
	body = res.Body.String()
	if !strings.Contains(body, `hidden data-ask-voice="/s/`+familyToken+`/ask?voice=1"`) || !strings.Contains(body, "family-ask") || !strings.Contains(body, "not kept") {
		t.Fatalf("the voice bar: %s", body)
	}
	if p := res.Header().Get("Permissions-Policy"); !strings.Contains(p, "microphone=(self)") {
		t.Fatalf("permissions: %q", p)
	}
	fv.off = true
	if body := get(h, "GET", formHost, "/s/"+familyToken).Body.String(); strings.Contains(body, "data-ask-voice") || !strings.Contains(body, "Type a question") {
		t.Fatal("voice off: the bar shows")
	}
	if res, out := askVoice(h, voice.TestOgg(3, 100)); res.Code != http.StatusTooManyRequests || out["error"] != familyQuestionWords["off"] {
		t.Fatalf("voice off: %d %v", res.Code, out)
	}
	fv.off = false

	// Typed, with no script: the page again with the answer, the child's
	// own figures only.
	res = postForm(h, formHost, "/s/"+familyToken+"/ask", url.Values{"q": {"How much do I owe for Ebube?"}})
	body = res.Body.String()
	if res.Code != 200 || !strings.Contains(body, "You asked: “How much do I owe for Ebube?”") || !strings.Contains(body, "₦92,999.50 still to pay for Ebube") ||
		strings.Contains(body, "still to pay for Chidi") || !strings.Contains(body, "Pay into Ebube&#39;s account") {
		t.Fatalf("typed: %d %s", res.Code, body)
	}
	// Another child's name: never answered about.
	body = postForm(h, formHost, "/s/"+familyToken+"/ask", url.Values{"q": {"How much does Tunde owe?"}}).Body.String()
	if !strings.Contains(body, "I can answer about Ebube and Chidi. For anything else, ask the school.") || strings.Contains(body, "₦92,999.50 still") {
		t.Fatalf("another child: %s", body)
	}

	// By voice: JSON, the seconds counted.
	res, out := askVoice(h, voice.TestOgg(3, 100))
	if res.Code != 200 || out["asked"] != heard || out["kind"] != "owe" || !strings.Contains(toJSONText(out["lines"]), "Chidi") || strings.Contains(toJSONText(out["lines"]), "Ebube") {
		t.Fatalf("by voice: %d %v", res.Code, out)
	}
	if link, _ := out["link"].(map[string]any); link == nil || link["label"] != "Pay Chidi's fees" {
		t.Fatalf("its button: %v", out["link"])
	}
	if fv.seconds != 3 {
		t.Fatalf("seconds counted: %d", fv.seconds)
	}
	if res, _ := askVoice(h, voice.TestOgg(70, 100)); res.Code != http.StatusBadRequest {
		t.Fatalf("too long: %d", res.Code)
	}
	fv.over = true
	if res, out := askVoice(h, voice.TestOgg(3, 100)); res.Code != http.StatusTooManyRequests || out["error"] != familyQuestionWords["over"] {
		t.Fatalf("over: %d %v", res.Code, out)
	}
	fv.over = false

	// 20 a day.
	for fv.asked < 20 {
		postForm(h, formHost, "/s/"+familyToken+"/ask", url.Values{"q": {"When do I pay?"}})
	}
	res = postForm(h, formHost, "/s/"+familyToken+"/ask", url.Values{"q": {"When do I pay?"}})
	if res.Code != http.StatusTooManyRequests || !strings.Contains(res.Body.String(), "20 questions") {
		t.Fatalf("the 21st: %d", res.Code)
	}
	if res, out := askVoice(h, voice.TestOgg(3, 100)); res.Code != http.StatusTooManyRequests || out["error"] != familyQuestionWords["limited"] {
		t.Fatalf("the 21st by voice: %d %v", res.Code, out)
	}

	// An expired link asks nothing.
	f.link.ExpiresAt = time.Now().Add(-time.Hour)
	fv.asked = 0
	if res, _ := askVoice(h, voice.TestOgg(3, 100)); res.Code != http.StatusGone {
		t.Fatalf("expired, by voice: %d", res.Code)
	}
	if res := postForm(h, formHost, "/s/"+familyToken+"/ask", url.Values{"q": {"When do I pay?"}}); res.Code == 200 || strings.Contains(res.Body.String(), "still to pay") {
		t.Fatalf("expired, typed: %d", res.Code)
	}
	if fv.asked != 0 {
		t.Fatalf("counted on an expired link: %d", fv.asked)
	}
}

func toJSONText(v any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}
