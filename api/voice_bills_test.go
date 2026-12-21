package api_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/voice"
)

// VC1-0 vf-bill-check (docs/spec/build-plan-voice-more.md): nothing said by
// voice buys anything. Airtime, data and electricity said to the
// microphone, with a bills provider on, and every tap and answer the
// command offers tried (Yes, each choice, words, digits as if a PIN):
// no payment ever leaves "prepared", and the provider is never asked to
// buy.
func TestVoiceNeverBuysABill(t *testing.T) {
	ctx := context.Background()
	w := newBillsWorld(t, "Ada Stores")
	w.srv.Media = newProjectStorage(t).service()
	wallet := w.wallet(t)
	w.sv.SetBalance(wallet, 50_000_000)
	var mu sync.Mutex
	words := map[string]string{}
	pad := 300
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		mu.Lock()
		defer mu.Unlock()
		return voice.Transcript{Text: words[string(a.Data)]}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	say := func(said string) map[string]any {
		t.Helper()
		mu.Lock()
		pad++
		data := voice.TestOgg(2, pad)
		words[string(data)] = said
		mu.Unlock()
		id := uuid.New()
		if code, got := w.owner.voiceSay(t, id, data, time.Now()); code != 202 {
			t.Fatalf("%q: %d %v", said, code, got)
		}
		return w.owner.voiceEnded(t, id)
	}
	sent := func() int {
		t.Helper()
		var n int
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM payments WHERE status NOT IN ('prepared', 'cancelled', 'expired')`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for _, said := range []string{
		"buy 500 naira MTN airtime for 08031234567",
		"buy 1GB MTN data for 08031234567",
		"buy 5,000 naira electricity for meter 45012345678",
		"recharge 1k airtime 08031234567",
	} {
		v := say(said)
		if sent() != 0 {
			t.Fatalf("%q: a payment left prepared: %v", said, v)
		}
		id := v["id"].(string)
		var tries []map[string]any
		for _, c := range anyList(v["choices"]) {
			tries = append(tries, map[string]any{"value": c.(map[string]any)["value"]})
		}
		tries = append(tries, map[string]any{"value": "yes"}, map[string]any{"words": "yes"}, map[string]any{"words": "1234"}, map[string]any{"words": "123456"})
		for _, in := range tries {
			_, got := w.owner.do("POST", "/v1/voice/commands/"+id+"/answer", in)
			w.env.Drain(t)
			if sent() != 0 {
				t.Fatalf("%q, answered %v: a payment left prepared: %v", said, in, got)
			}
		}
		for _, act := range []string{"send", "undo"} {
			w.owner.do("POST", "/v1/voice/commands/"+id+"/"+act, nil)
		}
		w.env.Drain(t)
		if sent() != 0 {
			t.Fatalf("%q: a payment left prepared after Send", said)
		}
	}
	if b := w.sv.Balance(wallet); b != 50_000_000 {
		t.Fatalf("the wallet was spent from: %d", b)
	}
}

func anyList(v any) []any {
	l, _ := v.([]any)
	return l
}
