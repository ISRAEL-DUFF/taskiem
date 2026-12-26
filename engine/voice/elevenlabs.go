package voice

import (
	"context"
	"encoding/json"
	"math"
	"strings"
)

// ElevenLabs' transcription, built from its public API reference
// (elevenlabs.io/docs: "Create transcript" and "Keyterm prompting", read
// 24 December 2026):
//
//	POST {base}/v1/speech-to-text   multipart/form-data, header xi-api-key
//	  file              the recording (100 ms at least)
//	  model_id          scribe_v2
//	  language_code     an ISO 639-1 or 639-3 hint; left out, it is found
//	  keyterms          names to expect, one field each: 1,000 at most, 50
//	                    characters and five words each, at an extra price
//	  tag_audio_events  false: no "(laughter)" among the words
//
// It answers {"language_code", "text", "words": [{"text", "type",
// "logprob"}]}. Recordings are kept by ElevenLabs unless the account is
// one it sells zero retention to: its terms are to be read before a
// business's recordings are sent (docs/needs-people.md L5).

// DefaultElevenLabsModel and DefaultElevenLabsURL are its current model
// and its API.
const (
	DefaultElevenLabsModel = "scribe_v2"
	DefaultElevenLabsURL   = "https://api.elevenlabs.io"
)

// ElevenLabs transcribes through ElevenLabs' API.
type ElevenLabs struct {
	BaseURL string // DefaultElevenLabsURL when empty
	APIKey  string
	Model   string
	HTTP    HTTPClient // nil: http.DefaultClient (tests only)
}

func (e *ElevenLabs) Name() string { return "elevenlabs" }

// Host is the API's host name (the egress allow-list).
func (e *ElevenLabs) Host() string { return hostOf(baseOf(e.BaseURL, DefaultElevenLabsURL)) }

// Transcribe sends the recording and returns its text.
func (e *ElevenLabs) Transcribe(ctx context.Context, a Audio) (Transcript, error) {
	model := e.Model
	if model == "" {
		model = DefaultElevenLabsModel
	}
	fields := [][2]string{{"model_id", model}, {"tag_audio_events", "false"}}
	if a.Language != "" {
		fields = append(fields, [2]string{"language_code", a.Language})
	}
	// Past 100 names each recording is billed as 20 seconds at least.
	terms := a.Terms(50)
	for _, t := range terms[:min(len(terms), 100)] {
		fields = append(fields, [2]string{"keyterms", t})
	}
	raw, err := send(ctx, e.HTTP, baseOf(e.BaseURL, DefaultElevenLabsURL)+"/v1/speech-to-text", "xi-api-key", e.APIKey, "file", a, fields, func(raw []byte) string {
		// A word for the kind of error, where it gives one; else nothing.
		var x struct {
			Detail struct {
				Status string `json:"status"`
			} `json:"detail"`
		}
		_ = json.Unmarshal(raw, &x)
		return x.Detail.Status
	})
	if err != nil {
		return Transcript{}, err
	}
	var out struct {
		Text     string `json:"text"`
		Language string `json:"language_code"`
		Words    []struct {
			Text    string  `json:"text"`
			Type    string  `json:"type"`
			Logprob float64 `json:"logprob"`
		} `json:"words"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return Transcript{}, errNotJSON
	}
	t := Transcript{Text: strings.TrimSpace(out.Text), Language: out.Language}
	for _, w := range out.Words {
		if w.Type == "word" {
			t.Words = append(t.Words, Word{Text: strings.TrimSpace(w.Text), Sure: math.Exp(min(w.Logprob, 0))})
		}
	}
	if t.Text == "" {
		return t, ErrEmpty
	}
	return t, nil
}
