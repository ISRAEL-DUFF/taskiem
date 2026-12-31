package costs_test

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/costs"
	"github.com/israel-duff/taskiem/engine/db/dbtest"
	"github.com/israel-duff/taskiem/engine/voice"
)

func day(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestCallingCode(t *testing.T) {
	for n, want := range map[string]string{"+2348012345678": "234", "2348012345678": "234", "+14155550100": "1", "+447700900123": "44", "+77012345678": "7", "+35312345678": "353", "08012345678": "", "tg:42": "", "": ""} {
		if got := costs.CallingCode(n); got != want {
			t.Errorf("%q: %q, want %q", n, got, want)
		}
	}
}

// A day costs what the newest price that had begun says: the country's own
// before any country's, and dollars at that day's rate.
func TestCost(t *testing.T) {
	ps := costs.Prices{
		{Kind: "rate", Item: "USD", Part: "unit", From: day("2026-11-01"), Currency: "NGN", Price: 1500},
		{Kind: "rate", Item: "USD", Part: "unit", From: day("2026-12-10"), Currency: "NGN", Price: 1600},
		{Kind: "sms", Item: "termii", Part: "unit", From: day("2026-11-01"), Currency: "NGN", Price: 5},
		{Kind: "sms", Item: "termii", Country: "44", Part: "unit", From: day("2026-12-01"), Currency: "USD", Price: 0.05},
		{Kind: "speech", Item: "openai/x", Part: "unit", From: day("2026-11-01"), Currency: "USD", Price: 0.006},
		{Kind: "ai", Item: "a/m", Part: "input", From: day("2026-10-01"), Currency: "USD", Price: 3},
		{Kind: "ai", Item: "a/m", Part: "output", From: day("2026-10-01"), Currency: "USD", Price: 15},
	}
	for _, c := range []struct {
		name, kind, item, country, day string
		used                           costs.Used
		naira                          float64
		whole                          bool
	}{
		{"any country", "sms", "termii", "234", "2026-12-15", costs.Used{Units: 4}, 20, true},
		{"its own country, at that day's rate", "sms", "termii", "44", "2026-12-15", costs.Used{Units: 2}, 160, true},
		{"before its own price", "sms", "termii", "44", "2026-11-15", costs.Used{Units: 2}, 10, true},
		{"before any price", "sms", "termii", "234", "2026-10-15", costs.Used{Units: 2}, 0, false},
		{"by the minute", "speech", "openai/x", "", "2026-12-09", costs.Used{Units: 90}, 0.006 * 1.5 * 1500, true},
		{"a million tokens", "ai", "a/m", "", "2026-12-15", costs.Used{Units: 2e6, Output: 1e6}, 21 * 1600, true},
		{"a part with no price", "ai", "a/m", "", "2026-12-15", costs.Used{Units: 1e6, CacheRead: 5}, 3 * 1600, false},
		{"no rate yet", "ai", "a/m", "", "2026-10-15", costs.Used{Units: 1e6}, 0, false},
		{"only failed", "ai", "a/other", "", "2026-12-15", costs.Used{Failed: 3}, 0, true},
		{"free", "telegram", "message", "", "2026-12-15", costs.Used{Units: 3}, 0, true},
	} {
		naira, whole := ps.Cost(c.kind, c.item, c.country, day(c.day), c.used)
		if math.Abs(naira-c.naira) > 1e-9 || whole != c.whole {
			t.Errorf("%s: %v %v, want %v %v", c.name, naira, whole, c.naira, c.whole)
		}
	}
	if got := ps.Changes(day("2026-12-01"), day("2027-01-01")); len(got) != 1 || !got[0].Equal(day("2026-12-10")) {
		t.Errorf("changes: %v", got)
	}
}

type hosted struct{ *voice.Fake }

func (hosted) Host() string { return "speech.test" }

// Each call is counted where it leaves, added to the day's, and never whose.
func TestWhatIsUsedIsCounted(t *testing.T) {
	d := dbtest.New(t)
	ctx := context.Background()
	r := &costs.Recorder{Pool: d.App}
	fail := false
	model := &ai.Fake{Respond: func(ai.Request) (*ai.Response, error) {
		if fail {
			return nil, errors.New("down")
		}
		return &ai.Response{Model: "other", Usage: ai.Usage{InputTokens: 10, OutputTokens: 3, CacheCreationTokens: 2, CacheReadTokens: 1}}, nil
	}}
	p := costs.WatchAI(model, r)
	for range 2 {
		if _, err := p.Complete(ctx, ai.Request{}); err != nil {
			t.Fatal(err)
		}
	}
	fail = true
	if _, err := p.Complete(ctx, ai.Request{}); err == nil {
		t.Fatal("the failure is hidden")
	}
	if _, err := costs.WatchSpeech(hosted{&voice.Fake{Text: "hi"}}, "m", r).Transcribe(ctx, voice.Audio{Data: voice.TestWebM(7, 0), MimeType: "audio/webm"}); err != nil {
		t.Fatal(err)
	}
	r.Text(costs.ForCode(ctx), "termii", "+2348012345678", 1, nil)
	r.Text(ctx, "termii", "+2348012345678", 3, nil)
	r.Text(ctx, "termii", "+2348012345678", 3, errors.New("refused"))
	r.Template("authentication", "+447700900123", true, nil)
	r.TelegramCode(nil)
	r.Flush()
	r.Text(ctx, "termii", "+2348012345678", 2, nil)
	r.Flush()
	var got []string
	rows, err := d.Admin.Query(ctx, `SELECT concat_ws(' ', kind, item, '[' || use || ']', '[' || country || ']', done, failed, units, output, cache_write, cache_read) FROM platform_usage ORDER BY kind, item, use`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		got = append(got, s)
	}
	want := []string{
		"ai fake/fake [] [] 0 1 0 0 0 0", "ai fake/other [] [] 2 0 20 6 4 2",
		"sms termii [] [234] 2 1 5 0 0 0", "sms termii [code] [234] 1 0 1 0 0 0",
		"speech fake/m [] [] 1 0 7 0 0 0", "telegram message [code] [] 1 0 1 0 0 0",
		"whatsapp authentication [code] [44] 1 0 1 0 0 0",
	}
	if len(got) != len(want) {
		t.Fatalf("got %q", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got %q, want %q", got[i], want[i])
		}
	}
	// With nowhere to count, everything still works.
	var none *costs.Recorder
	none.Text(ctx, "termii", "+2348012345678", 1, nil)
	none.TelegramCode(nil)
	none.Flush()
	if costs.WatchAI(nil, r) != nil {
		t.Error("no model became one")
	}
}
