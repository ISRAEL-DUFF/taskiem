package builder

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/israel-duff/taskiem/engine/ai"
)

// draftLoop is what Describe it for pages and for apps share: a draft, the
// checks, and up to three corrections with what the checks said, each model
// call metered and recorded.
type draftLoop struct {
	Provider       ai.Provider
	Meter          Meter
	Recorder       Recorder
	Progress       func(stage string)
	MaxCorrections int
	MaxTokens      int
	Effort         string
}

// drafted is how a loop ended.
type drafted struct {
	Problems      []Problem
	Warnings      []Warning
	Rounds        int
	ValidFirstTry bool
	Usage         ai.Usage
	Model         string
}

func (b draftLoop) progress(s string) {
	if b.Progress != nil {
		b.Progress(s)
	}
}

func (b draftLoop) record(ctx context.Context, it Interaction) error {
	if b.Recorder == nil {
		return nil
	}
	return b.Recorder.Record(ctx, it)
}

// run asks for a draft. take reads an answer, keeping it when it can be
// read; check says what is wrong with the one kept; passes ends the words a
// correction starts with. Nothing drafted at all is an error with no
// result, but a refusal, which has both.
func (b draftLoop) run(ctx context.Context, system []ai.SystemBlock, prompt string, schema map[string]any, passes string,
	take func(*ai.Response) error, check func() []Problem) (*drafted, error) {
	if b.Provider == nil {
		return nil, ai.ErrNotConfigured
	}
	provider := ai.Redacted(b.Provider)
	maxCorr := b.MaxCorrections
	if maxCorr <= 0 {
		maxCorr = 3
	}
	effort := b.Effort
	if effort == "" {
		effort = ai.DefaultEffort
	}
	maxTokens := b.MaxTokens
	if maxTokens <= 0 {
		maxTokens = ai.DefaultMaxTokens
	}
	b.progress("context")
	digest := sha256.Sum256([]byte(system[0].Text))
	sysDigest := hex.EncodeToString(digest[:])
	messages := []ai.Message{{Role: "user", Text: prompt}}
	p := &drafted{Problems: []Problem{}, Warnings: []Warning{}}
	have := false
	release := func() {}
	defer func() { release() }()
	for round := 1; round <= maxCorr+1; round++ {
		release()
		release = func() {}
		kind := "draft"
		if round > 1 {
			kind = "correct"
			b.progress(fmt.Sprintf("correct %d", round-1))
		} else {
			b.progress("draft")
		}
		areq := ai.Request{System: system, Messages: messages, Schema: schema, MaxTokens: maxTokens, Effort: effort}
		if b.Meter != nil {
			rel, err := b.Meter.Reserve(ctx, areq.Estimate())
			if err != nil {
				if round == 1 {
					return nil, err
				}
				p.Warnings = append(p.Warnings, Warning{Kind: "budget", Message: "the monthly AI budget ran out during self-correction; the last draft is shown as it stands"})
				break
			}
			release = rel
		}
		resp, err := provider.Complete(ctx, areq)
		it := Interaction{Round: round, Kind: kind, Request: ai.RedactRequest(areq), Response: resp, SystemDigest: sysDigest}
		if err != nil {
			it.Outcome, it.Err = "error", err.Error()
			if rerr := b.record(ctx, it); rerr != nil {
				return nil, rerr
			}
			if round == 1 || ctx.Err() != nil {
				return nil, err
			}
			p.Warnings = append(p.Warnings, Warning{Kind: "error", Message: "the model could not be reached during self-correction; the last draft is shown as it stands"})
			break
		}
		p.Rounds = round
		p.Usage = p.Usage.Add(resp.Usage)
		p.Model = resp.Model
		if resp.StopReason == ai.StopRefusal || resp.StopReason == ai.StopMaxTokens {
			it.Outcome = map[string]string{ai.StopRefusal: "refused", ai.StopMaxTokens: "truncated"}[resp.StopReason]
			if rerr := b.record(ctx, it); rerr != nil {
				return nil, rerr
			}
			if resp.StopReason == ai.StopRefusal && !have {
				return p, ErrRefused
			}
			p.Warnings = append(p.Warnings, Warning{Kind: it.Outcome, Message: "the model stopped before it finished; the last draft is shown as it stands"})
			break
		}
		perr := take(resp)
		var problems []Problem
		if perr != nil {
			problems = []Problem{{Path: "/", Message: perr.Error()}}
			it.Outcome = "unparseable"
		} else {
			have = true
			b.progress("validate")
			problems = check()
			it.Outcome = "valid"
			if len(problems) > 0 {
				it.Outcome = "problems"
			}
		}
		if err := b.record(ctx, it); err != nil {
			return nil, err
		}
		if round == 1 {
			p.ValidFirstTry = perr == nil && len(problems) == 0
		}
		p.Problems = problems
		if len(problems) == 0 || round == maxCorr+1 {
			break
		}
		messages = append(messages, ai.Message{Role: "assistant", Text: resp.Text},
			ai.Message{Role: "user", Text: strings.Replace(feedback(problems), "every workflow passes before publishing", passes, 1)})
	}
	if !have && len(p.Problems) == 0 {
		p.Problems = []Problem{{Path: "/", Message: "the model returned no usable draft"}}
	}
	if p.Problems == nil {
		p.Problems = []Problem{}
	}
	return p, nil
}
