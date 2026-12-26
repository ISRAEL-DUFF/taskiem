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
// number … OPay" came back as "…OP." and the bank was asked for. People
// say a bank's name in every way there is: the one it is nearest to, in
// letters and in sound, is taken (understanding.BankMeant), and shown with
// the account's name before the PIN.
func TestVoicePaysBankAsSaid(t *testing.T) {
	g := newPayVoice(t, true)
	g.w.srv.BillBanks = func(context.Context, uuid.UUID, string) ([]map[string]any, error) {
		return []map[string]any{{"name": "Access Bank", "code": "044"}, {"name": "OPay", "code": "999992"}, {"name": "OPay Digital Services Limited", "code": "305"},
			{"name": "PalmPay", "code": "999991"}, {"name": "Kuda Bank", "code": "50211"}, {"name": "Moniepoint MFB", "code": "50515"},
			{"name": "Guaranty Trust Bank", "code": "058"}, {"name": "Zenith Bank", "code": "057"}, {"name": "United Bank For Africa", "code": "033"}}, nil
	}
	for said, bank := range map[string]string{
		"Send 2,000 Naira to this account number: 8012345678OP.":      "OPay",
		"Send 2,000 Naira to this account number: 801-234-5678 O.P.":  "OPay",
		"Send 2K to this account number 8012345678. O pay.":           "OPay",
		"Send 2K to 8012345678 pam pay for fuel":                      "PalmPay",
		"Transfer 2,000 naira to 0123456789, money point.":            "Moniepoint",
		"Send 2k to this account number 0123456789 cooda bank":        "Kuda",
		"Pay 2,000 naira into 0123456789 Senate Bank.":                "Zenith",
		"Send 2,000 naira to this account number 0123456789 G T Bank": "Guaranty",
		"Send 2,000 to 0123456789 you be a":                           "United Bank",
	} {
		v := g.say(t, said)
		q, _ := v["question"].(string)
		if v["state"] != "ready_to_pay" || !strings.HasPrefix(q, "Pay ₦2,000 to ") || !strings.Contains(q, bank) {
			t.Errorf("%q: ready to pay at %s, checked first: %v %q %v", said, bank, v["state"], q, v["line"])
		}
	}

	offered := func(v map[string]any) []string {
		var out []string
		for _, c := range anyList(v["choices"]) {
			if l, _ := c.(map[string]any)["label"].(string); l != "Continue in chat" {
				out = append(out, l)
			}
		}
		return out
	}
	// Two it could be: asked, with those two.
	v := g.say(t, "Send 2K to this account number 0123456789 uni bank")
	if got := strings.Join(offered(v), ","); v["state"] != "unsorted" || !strings.Contains(got, "Union Bank") || !strings.Contains(got, "Unity Bank") {
		t.Fatalf("Union or Unity: %q %v", got, v)
	}
	// No bank in the words ("OK" is a word people say): asked, never
	// guessed, and the answer is read the same way.
	v = g.say(t, "Send 2K to this account number: 801-234-5678. OK.")
	if got := strings.Join(offered(v), ","); v["state"] != "unsorted" || !strings.Contains(got, "OPay,PalmPay") {
		t.Fatalf("which bank: %q %v", got, v)
	}
	got := g.owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "It's OP."})
	if q, _ := got["question"].(string); got["state"] != "ready_to_pay" || !strings.Contains(q, "OPay") {
		t.Fatalf("OP, as the bank: %v", got)
	}
	// Someone's name is not a bank.
	if v := g.say(t, "Send 2K to 0123456789 Ope Adebayo"); v["state"] == "ready_to_pay" {
		t.Fatalf("Ope Adebayo is no bank: %v", v)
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
