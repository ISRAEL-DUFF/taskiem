package main

import (
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/costs"
	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/voice"
)

// LanguagesConfig is languages and voice notes on WhatsApp, USSD and SMS
// (docs/languages.md, decision 0029): TASKIEM_LANGUAGES and
// TASKIEM_TRANSCRIBE_*. Both default off: English only, voice notes
// answered with a request to type.
type LanguagesConfig struct {
	Enabled []lang.Tag
	Voice   voice.Config
}

func languagesConfig() (LanguagesConfig, error) {
	var c LanguagesConfig
	var err error
	if c.Enabled, err = lang.ParseList(os.Getenv("TASKIEM_LANGUAGES")); err != nil {
		return c, fmt.Errorf("TASKIEM_LANGUAGES: %w", err)
	}
	if c.Voice, err = voice.ConfigFromEnv(os.LookupEnv); err != nil {
		return c, err
	}
	if c.Voice.Provider == "fake" {
		return c, fmt.Errorf("TASKIEM_TRANSCRIBE_PROVIDER=fake is for tests only")
	}
	if c.Voice.Provider != "" && c.Voice.BaseURL != "" {
		if u, err := url.Parse(c.Voice.BaseURL); err != nil || u.Scheme != "https" || u.Hostname() == "" {
			return c, fmt.Errorf("TASKIEM_TRANSCRIBE_BASE_URL must be an https URL")
		}
	}
	return c, nil
}

// channelLanguages builds the API's language and voice settings. The model
// that routes messages in other languages is the AI builder's provider,
// when one is configured.
func channelLanguages(c LanguagesConfig, model ai.Config, used *costs.Recorder, log *slog.Logger) (*api.LanguageSettings, *api.VoiceSettings, error) {
	ls := &api.LanguageSettings{Enabled: c.Enabled}
	if len(c.Enabled) > 1 {
		prov, err := ai.New(model)
		if err != nil {
			return nil, nil, err
		}
		ls.Model = costs.WatchAI(prov, used)
		names := make([]string, len(c.Enabled))
		for i, t := range c.Enabled {
			names[i] = string(t)
		}
		log.Info("languages on (drafts until reviewed by native speakers)", "languages", strings.Join(names, ","), "model_routing", prov != nil)
	}
	if p := lang.Default().Check(); len(p) > 0 {
		log.Warn("language catalogues: messages missing or wrong; they fall back to English", "problems", len(p), "first", p[0].String())
	}
	lang.Default().SetOnMissing(func(t lang.Tag, id string) {
		log.Warn("language catalogue: message missing, sent in English", "language", t, "id", id)
	})
	if c.Voice.Provider == "" {
		return ls, nil, nil
	}
	o, err := speechProvider(c.Voice, used, log)
	if err != nil {
		return nil, nil, err
	}
	var ends *time.Time
	if c.Voice.Provider == "openai" && voice.AtOpenAI(c.Voice.BaseURL) && voice.OpenAIEnds(c.Voice.Model) {
		log.Warn("OpenAI turns this transcription model off on 26 February 2027: choose another (TASKIEM_TRANSCRIBE_MODEL)", "model", c.Voice.Model)
		ends = &voice.OpenAIEndsOn
	}
	log.Info("voice-note transcription on (beta)", "provider", o.Name(), "host", o.Host(), "model", c.Voice.Model,
		"max_seconds", int(c.Voice.Limits.MaxDuration/time.Second), "retention", c.Voice.Retention.String())
	return ls, &api.VoiceSettings{Provider: o, Limits: c.Voice.Limits, Retention: c.Voice.Retention, Model: c.Voice.Model, Ends: ends}, nil
}

// speechProvider is the speech service of c, through the egress guard to
// the one host configured: the API's, and the public host's for the
// family page's Ask by voice (docs/spec/voice.md §36).
func speechProvider(c voice.Config, used *costs.Recorder, log *slog.Logger) (voice.Hosted, error) {
	host := ""
	if p, err := voice.New(c, nil); err != nil {
		return nil, err
	} else if h, ok := p.(voice.Hosted); ok {
		host = h.Host()
	}
	p, err := voice.New(c, (&egress.Guard{Logger: log}).Client(egress.Policy{Tenant: "platform", Hosts: []string{host}, Purpose: "voice_transcription"}, 60*time.Second))
	if err != nil {
		return nil, err
	}
	h, ok := p.(voice.Hosted)
	if !ok {
		return nil, fmt.Errorf("TASKIEM_TRANSCRIBE_PROVIDER=%s has no host to reach", c.Provider)
	}
	return costs.WatchSpeech(h, c.Model, used), nil
}
