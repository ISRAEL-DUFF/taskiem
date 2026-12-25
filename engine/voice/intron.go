package voice

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// Intron's transcription, made for African speech, built from its public
// documentation (docs.voice.intron.io: "Synchronous file upload" and
// "Supported languages", read 24 December 2026):
//
//	POST {base}/file/v1/upload/sync   multipart/form-data, Bearer key
//	  audio_file_blob               the recording, 120 seconds at most
//	  audio_file_name               any name
//	  use_language_asr_input        en, pcm, yo, ha, ig…; required
//	  use_category                  file_category_general (else it expects a clinic)
//	  use_disable_llm_corrections   TRUE: what was said, with no model tidying it
//
// It answers {"data": {"processing_status", "audio_transcript"}}. It takes
// no names to expect and does not say how sure it is; it publishes no
// price. 30 recordings a minute at most.

// DefaultIntronURL is Intron's API.
const DefaultIntronURL = "https://infer.voice.intron.io"

// Intron transcribes through Intron's API.
type Intron struct {
	BaseURL string // DefaultIntronURL when empty
	APIKey  string
	HTTP    HTTPClient // nil: http.DefaultClient (tests only)
}

func (i *Intron) Name() string { return "intron" }

// Host is the API's host name (the egress allow-list).
func (i *Intron) Host() string { return hostOf(baseOf(i.BaseURL, DefaultIntronURL)) }

// Transcribe sends the recording and returns its text.
func (i *Intron) Transcribe(ctx context.Context, a Audio) (Transcript, error) {
	l := a.Language
	if l == "" {
		l = "en"
	}
	raw, err := send(ctx, i.HTTP, baseOf(i.BaseURL, DefaultIntronURL)+"/file/v1/upload/sync", "Authorization", "Bearer "+i.APIKey, "audio_file_blob", a, [][2]string{
		{"audio_file_name", "voice"}, {"use_language_asr_input", l}, {"use_category", "file_category_general"}, {"use_disable_llm_corrections", "TRUE"},
	}, func([]byte) string { return "intron" })
	if err != nil {
		return Transcript{}, err
	}
	var out struct {
		Data struct {
			Status string `json:"processing_status"`
			Text   string `json:"audio_transcript"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return Transcript{}, errNotJSON
	}
	if out.Data.Status != "FILE_TRANSCRIBED" {
		return Transcript{}, fmt.Errorf("voice: the transcription service did not finish (%s)", intronStatus(out.Data.Status))
	}
	t := Transcript{Text: strings.TrimSpace(out.Data.Text), Language: l}
	if t.Text == "" {
		return t, ErrEmpty
	}
	return t, nil
}

// intronStatus is one of the statuses its documentation names, and nothing
// else it may answer with.
func intronStatus(s string) string {
	switch s {
	case "FILE_QUEUED", "FILE_PENDING", "FILE_PROCESSING", "FILE_PROCESSING_FAILED":
		return s
	}
	return "status unknown"
}
