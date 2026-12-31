package voice

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"time"
)

// The OpenAI-compatible transcription endpoint, built from OpenAI's public
// speech-to-text guide and API reference (developers.openai.com: "Speech to
// text" and "Create transcription", read 8 October 2026):
//
//	POST {base}/v1/audio/transcriptions   multipart/form-data
//	  file             the recording (up to 25 MB)
//	  model            e.g. gpt-transcribe
//	  language         an ISO 639-1 hint, for models that take one
//	  languages[]      hints for gpt-transcribe, which replaces language
//	  response_format  json -> {"text": "...", "languages": [{"code": "fr"}]}
//
// Self-hosted speech servers commonly speak the same API, so BaseURL may
// point at one inside the operator's network.

// The model used when none is set: OpenAI's own current one at OpenAI
// itself, and whisper-1 elsewhere, the name compatible self-hosted servers
// widely serve. At OpenAI whisper-1 ends on 26 February 2027 (OpenAIEnds).
const (
	DefaultOpenAIModel     = "gpt-transcribe"
	DefaultCompatibleModel = "whisper-1"
)

// AtOpenAI reports whether a base URL is OpenAI's own API, not a server or
// gateway that speaks the same.
func AtOpenAI(baseURL string) bool {
	return hostOf(baseOf(baseURL, DefaultOpenAIURL)) == hostOf(DefaultOpenAIURL)
}

// OpenAIModelAt is the model used at a base URL when none is set.
func OpenAIModelAt(baseURL string) string {
	if AtOpenAI(baseURL) {
		return DefaultOpenAIModel
	}
	return DefaultCompatibleModel
}

// OpenAIEndsOn is the day it turns them off.
var OpenAIEndsOn = time.Date(2027, 2, 26, 0, 0, 0, 0, time.UTC)

// OpenAIEnds reports whether OpenAI turns a model off on 26 February 2027
// (its deprecations page, read 24 December 2026).
func OpenAIEnds(model string) bool {
	return model == "whisper-1" || strings.HasPrefix(model, "gpt-4o-transcribe") || strings.HasPrefix(model, "gpt-4o-mini-transcribe")
}

// DefaultOpenAIURL is OpenAI's API.
const DefaultOpenAIURL = "https://api.openai.com"

// HTTPClient sends requests (the egress guard's client in production).
type HTTPClient interface {
	Do(*http.Request) (*http.Response, error)
}

// OpenAI transcribes through an OpenAI-compatible endpoint.
type OpenAI struct {
	BaseURL string // DefaultOpenAIURL when empty
	APIKey  string
	Model   string     // OpenAIModelAt(BaseURL) when empty
	HTTP    HTTPClient // nil: http.DefaultClient (tests only)
}

func (o *OpenAI) Name() string { return "openai" }

// Host is the endpoint's host name (the egress allow-list).
func (o *OpenAI) Host() string {
	return hostOf(o.base())
}

func (o *OpenAI) base() string {
	return baseOf(o.BaseURL, DefaultOpenAIURL)
}

// saysHowSure reports whether the model is one of OpenAI's that say how
// sure they are of each piece of a word (include[]=logprobs); whisper-1 and
// the servers that copy it do not.
func saysHowSure(model string) bool {
	return strings.HasPrefix(model, "gpt-") && strings.Contains(model, "transcribe") && !strings.Contains(model, "diarize")
}

// Transcribe sends the recording and returns its text.
func (o *OpenAI) Transcribe(ctx context.Context, a Audio) (Transcript, error) {
	model := o.Model
	if model == "" {
		model = OpenAIModelAt(o.BaseURL)
	}
	fields := [][2]string{{"model", model}, {"response_format", "json"}}
	latest := strings.HasPrefix(model, "gpt-transcribe")
	if a.Language != "" {
		if latest {
			fields = append(fields, [2]string{"languages[]", a.Language})
		} else {
			fields = append(fields, [2]string{"language", a.Language})
		}
	}
	switch {
	case a.Prompt != "" && latest:
		// Names one by one, which this model takes as they are.
		for _, t := range a.Terms(100) {
			fields = append(fields, [2]string{"keywords[]", t})
		}
	case a.Prompt != "":
		fields = append(fields, [2]string{"prompt", a.Prompt})
	}
	if saysHowSure(model) {
		fields = append(fields, [2]string{"include[]", "logprobs"})
	}
	raw, err := send(ctx, o.HTTP, o.base()+"/v1/audio/transcriptions", "Authorization", "Bearer "+o.APIKey, "file", a, fields, func(raw []byte) string {
		var e struct {
			Error struct {
				Type string `json:"type"`
				Code any    `json:"code"`
			} `json:"error"`
		}
		_ = json.Unmarshal(raw, &e)
		return fmt.Sprintf("%s %v", e.Error.Type, e.Error.Code)
	})
	if err != nil {
		return Transcript{}, err
	}
	var out struct {
		Text      string `json:"text"`
		Language  string `json:"language"`
		Languages []struct {
			Code string `json:"code"`
		} `json:"languages"`
		Logprobs []struct {
			Token   string  `json:"token"`
			Logprob float64 `json:"logprob"`
		} `json:"logprobs"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return Transcript{}, errNotJSON
	}
	t := Transcript{Text: strings.TrimSpace(out.Text), Language: out.Language}
	if len(out.Languages) > 0 {
		t.Language = out.Languages[0].Code
	}
	pieces := make([]piece, len(out.Logprobs))
	for i, p := range out.Logprobs {
		pieces[i] = piece{p.Token, p.Logprob}
	}
	t.Words = wordsOf(pieces)
	if t.Text == "" {
		return t, ErrEmpty
	}
	return t, nil
}

var errNotJSON = errors.New("voice: the transcription service answered with something other than JSON")

// sendMax is the most read of an answer: five minutes of words, each with
// how sure it is.
const sendMax = 4 << 20

// send posts a recording and its fields as a form and returns the answer.
// kind says what kind of error a refusal is: the service's own message may
// quote the request, and is not kept.
func send(ctx context.Context, hc HTTPClient, to, header, key, file string, a Audio, fields [][2]string, kind func([]byte) string) ([]byte, error) {
	ext := Extension(a.MimeType)
	if ext == "" {
		return nil, ErrUnsupported
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	h := textproto.MIMEHeader{}
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="voice.%s"`, file, ext))
	base, _, _ := strings.Cut(a.MimeType, ";")
	h.Set("Content-Type", strings.TrimSpace(base))
	fw, err := mw.CreatePart(h)
	if err != nil {
		return nil, err
	}
	if _, err := fw.Write(a.Data); err != nil {
		return nil, err
	}
	for _, f := range fields {
		_ = mw.WriteField(f[0], f[1])
	}
	if err := mw.Close(); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, to, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set(header, key)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return nil, fmt.Errorf("voice: transcribing: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, sendMax))
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("voice: the transcription service answered %s (%s)", resp.Status, kind(raw))
	}
	if err != nil {
		return nil, fmt.Errorf("voice: reading the transcription: %w", err)
	}
	return raw, nil
}

// hostOf is the host of an address, "" when it is none.
func hostOf(base string) string {
	u, err := url.Parse(base)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

// baseOf is where a service is: base, or its own address when "".
func baseOf(base, own string) string {
	if base == "" {
		return own
	}
	return strings.TrimRight(base, "/")
}
