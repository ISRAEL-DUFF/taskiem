package costs

import (
	"context"
	"time"

	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/voice"
)

// WatchAI is p, counting each call's tokens by the model that answered, and
// asking nothing while AI is off (Recorder.Off).
func WatchAI(p ai.Provider, r *Recorder) ai.Provider {
	if p == nil || r == nil {
		return p
	}
	return watchedAI{p, r}
}

type watchedAI struct {
	ai.Provider
	r *Recorder
}

func (w watchedAI) Complete(ctx context.Context, req ai.Request) (*ai.Response, error) {
	if err := w.r.off(ctx); err != nil {
		return nil, err
	}
	resp, err := w.Provider.Complete(ctx, req)
	model, u := w.Model(), Used{}
	if resp != nil {
		if resp.Model != "" {
			model = resp.Model
		}
		u = Used{Units: resp.Usage.InputTokens, Output: resp.Usage.OutputTokens, CacheWrite: resp.Usage.CacheCreationTokens, CacheRead: resp.Usage.CacheReadTokens}
	}
	w.r.count(AI, w.Name()+"/"+model, "", "", tried(err, u))
	return resp, err
}

// WatchSpeech is p, counting each recording's length.
func WatchSpeech(p voice.Hosted, model string, r *Recorder) voice.Hosted {
	if p == nil || r == nil {
		return p
	}
	return watchedSpeech{p, model, r}
}

type watchedSpeech struct {
	voice.Hosted
	model string
	r     *Recorder
}

func (w watchedSpeech) Transcribe(ctx context.Context, a voice.Audio) (voice.Transcript, error) {
	if err := w.r.off(ctx); err != nil {
		return voice.Transcript{}, err
	}
	got, err := w.Hosted.Transcribe(ctx, a)
	item := w.Name()
	if w.model != "" {
		item += "/" + w.model
	}
	d, _ := voice.Duration(a.Data, a.MimeType)
	w.r.count(Speech, item, "", "", tried(err, Used{Units: int64((d + time.Second - 1) / time.Second)}))
	return got, err
}
