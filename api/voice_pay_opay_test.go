package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/voice"
)

// The founder's test (26 December 2026): "send ₦2,000 to this account
// number … OPay" came back as "…OP." and "… OK.", and the bank was asked
// for with OPay nowhere among the answers.
func TestVoicePaysOPay(t *testing.T) {
	g := newPayVoice(t, true)
	g.w.srv.BillBanks = func(context.Context, uuid.UUID, string) ([]map[string]any, error) {
		return []map[string]any{{"name": "Access Bank", "code": "044"}, {"name": "OPay", "code": "999992"},
			{"name": "OPay Digital Services Limited", "code": "305"}, {"name": "PalmPay", "code": "999991"}}, nil
	}
	for _, said := range []string{
		"Send 2,000 Naira to this account number: 8012345678OP.",
		"Send 2,000 Naira to this account number: 801-234-5678 O.P.",
		"Send 2K to this account number 8012345678. Ope.",
		"Send 2K to this account number 8012345678 OPay.",
	} {
		v := g.say(t, said)
		q, _ := v["question"].(string)
		if v["state"] != "ready_to_pay" || !strings.HasPrefix(q, "Pay ₦2,000 to ") || !strings.Contains(q, "OPay") || !strings.Contains(q, "••5678") {
			t.Errorf("%q: ready to pay at OPay, checked first: %v", said, v)
		}
	}

	// "OK" is a word people say: the bank is asked, the phone wallets first,
	// each once.
	v := g.say(t, "Send 2K to this account number: 801-234-5678. OK.")
	var offered []string
	for _, c := range anyList(v["choices"]) {
		if l, _ := c.(map[string]any)["label"].(string); l != "Continue in chat" {
			offered = append(offered, l)
		}
	}
	if v["state"] != "unsorted" || len(offered) < 2 || !strings.HasPrefix(offered[0], "OPay") || offered[1] != "PalmPay" {
		t.Fatalf("OPay then PalmPay offered: %q %v", offered, v)
	}
	// Said again as the answer, and misheard again.
	got := g.owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "OP."})
	if q, _ := got["question"].(string); got["state"] != "ready_to_pay" || !strings.Contains(q, "OPay") {
		t.Fatalf("OP, as the bank: %v", got)
	}
}

// The speech service is told of the banks when the person may pay.
func TestVoiceListensForBanks(t *testing.T) {
	g := newPayVoice(t, true)
	prompt := ""
	g.w.srv.Voice.Provider = &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		prompt = a.Prompt
		return voice.Transcript{Text: "how much did I sell today"}, nil
	}}
	id := uuid.New()
	if code, got := g.owner.voiceSay(t, id, voice.TestOgg(2, 9000), time.Now()); code != 202 {
		t.Fatal(code, got)
	}
	g.owner.voiceEnded(t, id)
	if !strings.HasPrefix(prompt, "OPay, PalmPay, Moniepoint") || !strings.HasSuffix(prompt, ".") {
		t.Fatalf("prompt: %q", prompt)
	}
}
