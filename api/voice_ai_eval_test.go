//go:build e2e

package api_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/ai"
)

// The measuring of the AI reader (docs/spec/voice.md §48, VT9): every
// voice sentence said twice, with no model and with one, and what the
// model changed. It costs money, so it runs only when asked for:
//
//	TASKIEM_VOICE_EVAL=claude-opus-5-5,claude-haiku-5-5 ANTHROPIC_API_KEY=… \
//	  go test -tags e2e ./api -run TestVoiceAIEval -v -timeout 60m
//
// "none" in place of a model is one that reads nothing: what would be
// asked, and how much is sent, for nothing. TASKIEM_VOICE_EVAL_OUT is a
// file for the report (Markdown). Of the unseen sentences only counts are
// given, never the words.

// voiceEvalPrices are dollars for a million tokens in, out, and read from
// the provider's cache (tools/aieval/pricing.go; writes to it are 1.25 of
// in).
var voiceEvalPrices = map[string][3]float64{
	"claude-opus-5-6":   {4, 20, 0.20},
	"claude-opus-5-5":   {4, 20, 0.20},
	"claude-sonnet-5-6": {2, 10, 0.10},
	"claude-sonnet-5-5": {2, 10, 0.20},
	"claude-haiku-5-5":  {0.10, 0.50, 0.01},
}

// evalModel passes a model's calls on, counting them.
type evalModel struct {
	ai.Provider
	mu    *sync.Mutex
	sum   *evalSum
	calls int // of this area's business: a person's own hourly limit is on it
}

type evalSum struct {
	calls, failed, others int
	usage                 ai.Usage
	took                  []time.Duration
	chars                 int
	firstFailure          string
}

func (m *evalModel) Complete(ctx context.Context, req ai.Request) (*ai.Response, error) {
	from := time.Now()
	resp, err := m.Provider.Complete(ctx, req)
	m.mu.Lock()
	defer m.mu.Unlock()
	if !strings.HasPrefix(req.Messages[0].Text, "<said>") {
		m.sum.others++ // the builder, or a question over the tables
		return resp, err
	}
	m.calls++
	m.sum.calls++
	m.sum.took = append(m.sum.took, time.Since(from))
	m.sum.chars += len(ai.PromptText(req))
	if err != nil {
		m.sum.failed++
		if m.sum.firstFailure == "" {
			m.sum.firstFailure = err.Error()
		}
		return resp, err
	}
	m.sum.usage = m.sum.usage.Add(resp.Usage)
	return resp, nil
}

func evalProvider(t *testing.T, model string) ai.Provider {
	t.Helper()
	if model == "none" {
		return &ai.Fake{Respond: func(ai.Request) (*ai.Response, error) {
			return &ai.Response{Text: `{"id":"","values":[]}`}, nil
		}}
	}
	key := os.Getenv("ANTHROPIC_API_KEY")
	if key == "" {
		t.Fatal("no ANTHROPIC_API_KEY: nothing can be measured")
	}
	if _, ok := voiceEvalPrices[model]; !ok {
		t.Fatalf("no price for %q (voiceEvalPrices)", model)
	}
	return ai.NewAnthropic(ai.AnthropicOptions{APIKey: key, Model: model})
}

// saidRef is an order's reference, new for each business.
var saidRef = regexp.MustCompile(`\bAD-[A-Z0-9]{6}\b`)

// came is how one sentence came out.
type came struct {
	right, wrongRecord, read, made bool
	what                           string
}

// rightRead is right, or right but for being shown for a Yes first, which
// all the model read is, or an automation being drafted, not refused.
func (c saidCase) rightRead(v map[string]any) bool {
	if c.miss(v) == "" {
		return true
	}
	if v["state"] == "unsorted" && v["action"] == "auto.build" && slices.Contains(c.Want.Action, "auto.build") {
		return true // with a model there, its steps are being drafted
	}
	if v["state"] == "waiting" && v["reason"] == "Check it was read right" && slices.ContainsFunc(c.Want.State, func(s string) bool { return s == "recorded" || s == "held" }) {
		c.Want.State = []string{"waiting"}
		return c.miss(v) == ""
	}
	return false
}

func TestVoiceAIEval(t *testing.T) {
	models := strings.FieldsFunc(os.Getenv("TASKIEM_VOICE_EVAL"), func(r rune) bool { return r == ',' || r == ' ' })
	if len(models) == 0 {
		t.Skip("measured only when asked for: set TASKIEM_VOICE_EVAL")
	}
	files := []string{"said", "everyday", "office", "school", "holdout"}
	corpora := map[string][]saidCase{}
	for _, f := range files {
		corpora[f] = loadSaid(t, "../evals/voice/"+f+".jsonl")
	}
	// run says every sentence, with the model or none.
	run := func(t *testing.T, name string, provider func() ai.Provider) (map[string]map[string]came, *evalSum) {
		var mu sync.Mutex
		sum := &evalSum{}
		out := map[string]map[string]came{}
		for _, f := range files {
			got := map[string]came{}
			t.Run(name+"-"+f, func(t *testing.T) {
				var ms []*evalModel
				saidScoreRead(t, corpora[f], func(string) ai.Provider {
					p := provider()
					if p == nil {
						return nil
					}
					m := &evalModel{Provider: p, mu: &mu, sum: sum}
					mu.Lock()
					ms = append(ms, m)
					mu.Unlock()
					return m
				}, func(_ *testing.T, c saidCase, v map[string]any) {
					mu.Lock()
					defer mu.Unlock()
					got[c.ID] = came{right: c.rightRead(v), wrongRecord: c.wrongRecord(v), read: v["reason"] == "Check it was read right", made: v["made_id"] != nil,
						what: fmt.Sprintf("%v/%v %q", v["state"], v["action"], saidText(v))}
				})
				for _, m := range ms {
					if m.calls >= 40 { // voiceAIPerHour
						t.Errorf("%s: a business reached the hourly limit, so some were not read: the count is short", f)
					}
				}
			})
			out[f] = got
		}
		return out, sum
	}

	off, _ := run(t, "off", func() ai.Provider { return nil })
	var md strings.Builder
	md.WriteString("## The AI reader on the voice sentences\n\n")
	for _, model := range models {
		p := evalProvider(t, model)
		on, sum := run(t, model, func() ai.Provider { return p })
		fmt.Fprintf(&md, "### %s\n\n| Sentences | Said | Right without AI | Right with it | Put right | Made worse | Read wrong, and shown | Wrong in the books |\n|---|---|---|---|---|---|---|---|\n", model)
		var detail []string
		for _, f := range files {
			var said, was, now, fixed, worse, shown, books int
			for _, c := range corpora[f] {
				a, b := off[f][c.ID], on[f][c.ID]
				said++
				was, now = was+oneIf(a.right), now+oneIf(b.right)
				changed := saidRef.ReplaceAllString(a.what, "") != saidRef.ReplaceAllString(b.what, "")
				switch {
				case b.right && !a.right:
					fixed++
				case a.right && !b.right:
					worse++
				}
				shown += oneIf(changed && !b.right && b.read)
				books += oneIf(b.wrongRecord)
				if f != "holdout" && (b.right != a.right || changed && !b.right) {
					word := map[bool]string{true: "right", false: "WRONG"}[b.right]
					detail = append(detail, fmt.Sprintf("%s %s: %q\n    was %s\n    now %s", word, c.ID, c.Say, a.what, b.what))
				}
				if b.wrongRecord && !a.wrongRecord {
					t.Errorf("%s: %s: in the books and should not be, because of the model", model, c.ID)
				}
			}
			label := f
			if f == "holdout" {
				label = "unseen"
			}
			fmt.Fprintf(&md, "| %s | %d | %d | %d | %d | %d | %d | %d |\n", label, said, was, now, fixed, worse, shown, books)
		}
		md.WriteString("\n" + sum.String(model) + "\n")
		slices.Sort(detail)
		for _, d := range detail {
			t.Logf("%s: %s", model, d)
		}
		if sum.failed > 0 {
			t.Errorf("%s: %d of %d calls failed, the first: %s", model, sum.failed, sum.calls, sum.firstFailure)
		}
	}
	t.Log("\n" + md.String())
	if out := os.Getenv("TASKIEM_VOICE_EVAL_OUT"); out != "" {
		if err := os.WriteFile(out, []byte(md.String()), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func oneIf(b bool) int {
	if b {
		return 1
	}
	return 0
}

// String is what the calls came to: how many, their tokens, cost and time.
func (s *evalSum) String(model string) string {
	if s.calls == 0 {
		return "The model was not asked.\n"
	}
	slices.Sort(s.took)
	at := func(q float64) string {
		return s.took[int(q*float64(len(s.took)-1))].Round(10 * time.Millisecond).String()
	}
	out := fmt.Sprintf("Asked %d times (%d failed); half were answered within %s, nine in ten within %s. About %d characters sent each time. %d more calls were for questions over the business's tables and automations to draft.\n",
		s.calls, s.failed, at(0.5), at(0.9), s.chars/s.calls, s.others)
	p, ok := voiceEvalPrices[model]
	if !ok {
		return out
	}
	u, n := s.usage, float64(s.calls)
	cost := (float64(u.InputTokens)*p[0] + float64(u.OutputTokens)*p[1] + float64(u.CacheReadTokens)*p[2] + float64(u.CacheCreationTokens)*1.25*p[0]) / 1e6
	// Alone, with nothing kept from the sentence before it.
	alone := (float64(u.InputTokens+u.CacheReadTokens+u.CacheCreationTokens)*1.25*p[0] + float64(u.OutputTokens)*p[1]) / 1e6
	return out + fmt.Sprintf("Tokens each: %.0f in, %.0f kept from before, %.0f kept for the next, %.0f out. Cost: $%.4f in all, $%.5f each; $%.5f each at most, when none is kept.\n",
		float64(u.InputTokens)/n, float64(u.CacheReadTokens)/n, float64(u.CacheCreationTokens)/n, float64(u.OutputTokens)/n, cost, cost/n, alone/n)
}
