package voice_test

import (
	"context"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/voice"
)

// sent is a recording as a service's stand-in got it.
type sent struct {
	path string
	head http.Header
	form map[string][]string
	file string // the field it came in
	name string
}

func standIn(t *testing.T, status int, answer string) (*httptest.Server, *sent) {
	t.Helper()
	got := &sent{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
		}
		*got = sent{path: r.URL.Path, head: r.Header, form: r.MultipartForm.Value}
		for k, f := range r.MultipartForm.File {
			got.file, got.name = k, f[0].Filename
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, answer)
	}))
	t.Cleanup(srv.Close)
	return srv, got
}

var ogg = voice.Audio{MimeType: "audio/ogg", Language: "yo", Prompt: "Rice, Indomie, Tunde, rice, <b>."}

func sureOf(tr voice.Transcript, word string) float64 {
	for _, w := range tr.Words {
		if w.Text == word {
			return math.Round(w.Sure*100) / 100
		}
	}
	return -1
}

// gpt-transcribe takes the names one by one and says how sure it is;
// whisper-1 is sent only what it takes.
func TestOpenAIModels(t *testing.T) {
	ogg := ogg
	ogg.Data = voice.TestOgg(3, 0)
	srv, got := standIn(t, 200, `{"text":"Sold rice 90,000.","logprobs":[{"token":"Sold","logprob":0},{"token":" ri","logprob":-0.1},{"token":"ce","logprob":-0.05},{"token":" 90","logprob":-0.02},{"token":",000","logprob":-1.2},{"token":".","logprob":-3}]}`)
	tr, err := (&voice.OpenAI{BaseURL: srv.URL, APIKey: "k", Model: "gpt-transcribe", HTTP: srv.Client()}).Transcribe(context.Background(), ogg)
	if err != nil || tr.Text != "Sold rice 90,000." {
		t.Fatalf("%+v %v", tr, err)
	}
	if !slices.Equal(got.form["keywords[]"], []string{"Rice", "Indomie", "Tunde", "b"}) || !slices.Equal(got.form["languages[]"], []string{"yo"}) ||
		!slices.Equal(got.form["include[]"], []string{"logprobs"}) || got.form["prompt"] != nil || got.form["language"] != nil {
		t.Errorf("sent: %v", got.form)
	}
	// A word is as sure as its least sure piece; a mark says nothing.
	if sureOf(tr, "90,000.") != 0.3 || sureOf(tr, "rice") != 0.9 || !slices.Equal(tr.Unsure(), []string{"90,000."}) {
		t.Errorf("sure: %+v", tr.Words)
	}
	for _, m := range []string{"", "gpt-4o-transcribe"} {
		if _, err := (&voice.OpenAI{BaseURL: srv.URL, APIKey: "k", Model: m, HTTP: srv.Client()}).Transcribe(context.Background(), ogg); err != nil {
			t.Fatal(err)
		}
		if got.form["keywords[]"] != nil || got.form["language"][0] != "yo" || got.form["prompt"][0] != ogg.Prompt || (got.form["include[]"] != nil) != (m != "") {
			t.Errorf("%q sent: %v", m, got.form)
		}
	}
	if !voice.OpenAIEnds("whisper-1") || !voice.OpenAIEnds("gpt-4o-mini-transcribe") || voice.OpenAIEnds("gpt-transcribe") {
		t.Error("which models end")
	}
}

// With no model set, OpenAI itself is asked for the one it keeps, not for
// one it turns off on 26 February 2027; another server for the name such
// servers use.
func TestOpenAIDefaultModel(t *testing.T) {
	for base, want := range map[string]string{"": "gpt-transcribe", "https://api.openai.com": "gpt-transcribe", "https://api.openai.com/": "gpt-transcribe",
		"https://speech.example.test": "whisper-1", "https://openrouter.ai/api": "whisper-1"} {
		c, err := voice.ConfigFromEnv(func(k string) (string, bool) {
			v, ok := map[string]string{"TASKIEM_TRANSCRIBE_PROVIDER": "openai", "TASKIEM_TRANSCRIBE_API_KEY": "k", "TASKIEM_TRANSCRIBE_BASE_URL": base}[k]
			return v, ok
		})
		if err != nil || c.Model != want {
			t.Errorf("%q: %q %v, want %q", base, c.Model, err, want)
		}
		if voice.AtOpenAI(base) && voice.OpenAIEnds(c.Model) {
			t.Errorf("%q: the default ends", base)
		}
	}
}

func TestElevenLabs(t *testing.T) {
	ogg := ogg
	ogg.Data = voice.TestOgg(3, 0)
	srv, got := standIn(t, 200, `{"language_code":"yor","text":"Sold rice 90,000","words":[{"text":"Sold","type":"word","logprob":0},{"text":" ","type":"spacing","logprob":0},{"text":"rice","type":"word","logprob":-0.1},{"text":"90,000","type":"word","logprob":-1.2}]}`)
	tr, err := (&voice.ElevenLabs{BaseURL: srv.URL, APIKey: "k", HTTP: srv.Client()}).Transcribe(context.Background(), ogg)
	if err != nil || tr.Text != "Sold rice 90,000" || !slices.Equal(tr.Unsure(), []string{"90,000"}) || len(tr.Words) != 3 {
		t.Fatalf("%+v %v", tr, err)
	}
	if got.path != "/v1/speech-to-text" || got.head.Get("xi-api-key") != "k" || got.head.Get("Authorization") != "" || got.file != "file" || got.name != "voice.ogg" ||
		got.form["model_id"][0] != "scribe_v2" || got.form["language_code"][0] != "yo" || got.form["tag_audio_events"][0] != "false" ||
		!slices.Equal(got.form["keyterms"], []string{"Rice", "Indomie", "Tunde", "b"}) {
		t.Errorf("sent: %+v", got)
	}
	srv, _ = standIn(t, 401, `{"detail":{"status":"invalid_api_key","message":"secret details"}}`)
	if _, err := (&voice.ElevenLabs{BaseURL: srv.URL, APIKey: "k", HTTP: srv.Client()}).Transcribe(context.Background(), ogg); err == nil || strings.Contains(err.Error(), "secret") || !strings.Contains(err.Error(), "invalid_api_key") {
		t.Errorf("refused: %v", err)
	}
	srv, _ = standIn(t, 200, `{"text":" ","words":[]}`)
	if _, err := (&voice.ElevenLabs{BaseURL: srv.URL, APIKey: "k", HTTP: srv.Client()}).Transcribe(context.Background(), ogg); !errors.Is(err, voice.ErrEmpty) {
		t.Errorf("silence: %v", err)
	}
}

func TestIntron(t *testing.T) {
	ogg := ogg
	ogg.Data = voice.TestOgg(3, 0)
	srv, got := standIn(t, 200, `{"status":"Ok","message":"x","data":{"processing_status":"FILE_TRANSCRIBED","audio_transcript":" Sold rice "}}`)
	tr, err := (&voice.Intron{BaseURL: srv.URL, APIKey: "k", HTTP: srv.Client()}).Transcribe(context.Background(), ogg)
	if err != nil || tr.Text != "Sold rice" || tr.Words != nil || tr.Unsure() != nil {
		t.Fatalf("%+v %v", tr, err)
	}
	if got.path != "/file/v1/upload/sync" || got.head.Get("Authorization") != "Bearer k" || got.file != "audio_file_blob" || got.form["use_language_asr_input"][0] != "yo" ||
		got.form["use_disable_llm_corrections"][0] != "TRUE" || got.form["use_category"][0] != "file_category_general" || strings.Contains(strings.Join(got.form["audio_file_name"], ""), "Rice") {
		t.Errorf("sent: %+v", got)
	}
	srv, _ = standIn(t, 200, `{"data":{"processing_status":"FILE_PROCESSING_FAILED"}}`)
	if _, err := (&voice.Intron{BaseURL: srv.URL, APIKey: "k", HTTP: srv.Client()}).Transcribe(context.Background(), ogg); err == nil || !strings.Contains(err.Error(), "FILE_PROCESSING_FAILED") {
		t.Errorf("failed: %v", err)
	}
}

// Each service is chosen by its name, needs its key, and says its host.
func TestServicesConfig(t *testing.T) {
	env := func(kv ...string) func(string) (string, bool) {
		return func(k string) (string, bool) {
			for i := 0; i < len(kv); i += 2 {
				if kv[i] == k {
					return kv[i+1], true
				}
			}
			return "", false
		}
	}
	for name, host := range map[string]string{"openai": "api.openai.com", "elevenlabs": "api.elevenlabs.io", "intron": "infer.voice.intron.io"} {
		if _, err := voice.ConfigFromEnv(env("TASKIEM_TRANSCRIBE_PROVIDER", name)); err == nil {
			t.Errorf("%s with no key", name)
		}
		c, err := voice.ConfigFromEnv(env("TASKIEM_TRANSCRIBE_PROVIDER", name, "TASKIEM_TRANSCRIBE_API_KEY", "k"))
		if err != nil {
			t.Fatal(err)
		}
		p, err := voice.New(c, nil)
		if h, ok := p.(voice.Hosted); err != nil || !ok || h.Host() != host || h.Name() != name {
			t.Errorf("%s: %T %v", name, p, err)
		}
	}
	if _, err := voice.ConfigFromEnv(env("TASKIEM_TRANSCRIBE_PROVIDER", "intron", "TASKIEM_TRANSCRIBE_API_KEY", "k", "TASKIEM_TRANSCRIBE_MODEL", "x")); err == nil {
		t.Error("a model for a service with none")
	}
}
