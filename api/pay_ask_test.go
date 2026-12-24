package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/voice"
)

// oneAccountRails is a payments account whose banks have one account.
type oneAccountRails struct{ payRails }

const theAccount = "0123456784"

func (oneAccountRails) Call(ctx context.Context, tenant uuid.UUID, rl invoicing.Rail, capability string, in map[string]any, k effects.KeyInput) (map[string]any, error) {
	if capability == "resolve_account" && in["account_number"] != theAccount {
		return nil, effects.ErrFatal
	}
	return payRails{}.Call(ctx, tenant, rl, capability, in, k)
}

func (g *payVoice) answer(t *testing.T, id any, body map[string]any) map[string]any {
	t.Helper()
	return g.owner.must(200, "POST", "/v1/voice/commands/"+id.(string)+"/answer", body)
}

func askOf(v map[string]any) map[string]any { a, _ := v["pay_ask"].(map[string]any); return a }

// A payment said to an account number with something missing or misheard:
// only that is asked, the rest kept; then it waits for the PIN with the
// number in full, and the account is offered to be kept.
func TestVoicePayAsks(t *testing.T) {
	g := newPayVoice(t, true)
	g.w.srv.AccountRails = oneAccountRails{}
	ready := func(v map[string]any) {
		t.Helper()
		if v["state"] != "ready_to_pay" || v["amount_kobo"] != float64(300_000) || v["pay_ask"] != nil {
			t.Fatalf("ready: %v", v)
		}
		x := g.owner.must(200, "GET", "/v1/payments/"+v["made_id"].(string), nil)["payment"].(map[string]any)
		if said := x["voice"].(map[string]any); x["account_name"] != "BAYO RICE MILLS" || x["bank_name"] != "Access Bank" || x["account"] == theAccount || said["account"] != theAccount || said["save_as"] != "bayo" {
			t.Fatalf("the payment: %v", x)
		}
	}
	// No bank said: the banks it can be at, first those it fits.
	v := g.say(t, "send 3k to this account number 0123456784")
	if a := askOf(v); v["state"] != "unsorted" || v["ask"] != "pick" || v["action"] != "pay.account" || a["need"] != "bank" || a["number"] != theAccount || a["amount_kobo"] != float64(300_000) {
		t.Fatalf("which bank: %v", v)
	}
	if c := v["choices"].([]any)[0].(map[string]any); c["label"] != "Access Bank" || c["value"] != "Access Bank" {
		t.Fatalf("the banks it fits: %v", v["choices"])
	}
	if code, e := g.owner.do("POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "the usual one"}); code != 400 {
		t.Fatalf("not a bank: %d %v", code, e)
	}
	ready(g.answer(t, v["id"], map[string]any{"value": "Access Bank"}))

	// The bank said in words.
	v = g.say(t, "send 3k to 0123456784")
	ready(g.answer(t, v["id"], map[string]any{"words": "it is access bank"}))

	// A digit lost, and lost again, then the whole number.
	v = g.say(t, "send 3k to 012345678 Access Bank")
	if a := askOf(v); a["need"] != "number" || a["why"] != "digits" || a["number"] != "012345678" || a["bank"] != "Access Bank" {
		t.Fatalf("nine digits: %v", v)
	}
	if v = g.answer(t, v["id"], map[string]any{"words": "zero one two three four five six seven"}); askOf(v)["number"] != "01234567" || !strings.HasPrefix(v["words"].(string), "send 3k") {
		t.Fatalf("eight digits: %v", v)
	}
	ready(g.answer(t, v["id"], map[string]any{"words": "0123 456 784"}))

	// A digit misheard: the bank has no such account, and its check digit
	// says why.
	v = g.say(t, "send 3k to 0123456789 Access Bank")
	if a := askOf(v); a["need"] != "number" || a["why"] != "bank" || a["number"] != "0123456789" {
		t.Fatalf("not the bank's: %v", v)
	}
	ready(g.answer(t, v["id"], map[string]any{"words": "0123456784"}))

	// Nothing was paid, and nothing kept, by any of it.
	if saved := g.owner.must(200, "GET", "/v1/saved", nil)["saved"].([]any); len(saved) != 0 {
		t.Fatalf("saved: %v", saved)
	}
	// Kept by name, it is not offered again, and its number finds it.
	g.save(t, "bayo", "Bayo Rice Mills", theAccount)
	v = g.say(t, "send 3k to 0123456784")
	if v["state"] != "ready_to_pay" {
		t.Fatalf("a saved account's number: %v", v)
	}
	x := g.owner.must(200, "GET", "/v1/payments/"+v["made_id"].(string), nil)["payment"].(map[string]any)
	if said := x["voice"].(map[string]any); x["saved_id"] == nil || said["account"] != nil || said["save_as"] != nil {
		t.Fatalf("paid as saved: %v", x)
	}
}

// The same in the Taskiem chat: a question, its answers as buttons, typed
// or tapped; another command lets it go.
func TestChatPayAsks(t *testing.T) {
	g := newPayVoice(t, true)
	g.w.srv.AccountRails = oneAccountRails{}
	say := func(text string) string { t.Helper(); return taskiemSays(t, g.owner, text) }
	expect := func(text string, want ...string) {
		t.Helper()
		got := say(text)
		for _, w := range want {
			if !strings.Contains(got, w) {
				t.Fatalf("%q: %q, want %q", text, got, w)
			}
		}
		if strings.Contains(got, "What is it for") {
			t.Fatalf("%q asked what for: %q", text, got)
		}
	}
	expect("send 3k to 0123456784", "Which bank is 0123 456 784 with?")
	expect("access", "Ready to pay ₦3,000 to BAYO RICE MILLS")
	expect("send 3k to 012345678 access bank", "That is 9 digits")
	expect("0123456784", "Ready to pay ₦3,000")
	expect("send 3k to 0123456789 access bank", "not a number of Access Bank")
	expect("0123456784 access", "Ready to pay ₦3,000")
	// Let go by another command, and by cancel.
	expect("send 3k to 0123456784", "Which bank")
	expect("send 4k to 0123456784 access bank", "Ready to pay ₦4,000")
	expect("send 3k to 0123456784", "Which bank")
	expect("cancel", "")
	if got := say("access bank"); strings.Contains(got, "Ready to pay") {
		t.Fatalf("after cancel: %q", got)
	}
}

// Airtime with no amount: asked with the usual ones, by voice and in the
// chat; nothing but the amount is asked.
func TestAirtimeHowMuch(t *testing.T) {
	w := newBillsWorld(t, "Ada Stores")
	w.srv.Media = newProjectStorage(t).service()
	w.sv.SetBalance(w.wallet(t), 50_000_000)
	heard := "recharge this MTN phone number 08031234567"
	calls := 0
	w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN}, Model: &ai.Fake{Respond: func(r ai.Request) (*ai.Response, error) {
		calls++
		if strings.Contains(heard, "abeg") {
			return &ai.Response{Text: `{"kind":"command","id":"","pick":"","values":[],"command":"recharge N500 MTN airtime to [PHONE_1]","reply":""}`}, nil
		}
		return &ai.Response{Text: `{"kind":"cannot","id":"","pick":"","values":[],"command":"","reply":"I can't help with that."}`}, nil
	}}}
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(voice.Audio) (voice.Transcript, error) {
		return voice.Transcript{Text: heard}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	pad := 300
	say := func(text string) map[string]any {
		t.Helper()
		heard, pad = text, pad+1
		id := uuid.New()
		if code, got := w.owner.voiceSay(t, id, voice.TestOgg(2, pad), time.Now()); code != 202 {
			t.Fatalf("said: %d %v", code, got)
		}
		return w.owner.voiceEnded(t, id)
	}
	v := say(heard)
	a := askOf(v)
	if v["ask"] != "pick" || v["action"] != "bills.buy" || a["need"] != "amount" || a["category"] != "airtime" || a["number"] != "08031234567" || a["network"] != "MTN" || calls != 0 {
		t.Fatalf("how much: %v (%d model calls)", v, calls)
	}
	var labels []string
	for _, c := range v["choices"].([]any) {
		labels = append(labels, c.(map[string]any)["label"].(string))
	}
	if got := strings.Join(labels, " "); got != "₦100 ₦200 ₦500 ₦1,000 ₦2,000 Continue in chat" {
		t.Fatalf("the usual amounts: %q", got)
	}
	answer := func(body map[string]any, kobo float64) {
		t.Helper()
		if got := w.owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", body); got["state"] != "ready_to_pay" || got["payment"].(map[string]any)["amount_kobo"] != kobo {
			t.Fatalf("%v: %v", body, got)
		}
	}
	answer(map[string]any{"value": "500"}, 50_000)
	v = say("recharge this MTN phone number 08031234567")
	answer(map[string]any{"words": "make it seven hundred naira"}, 70_000)

	// Said in one's own words, which no command reads: the model reads
	// them before they are kept as a note, and it waits for its proof.
	if v = say("abeg run 500 MTN card for 08031234567"); v["state"] != "ready_to_pay" || v["action"] != "bills.buy" {
		t.Fatalf("the model read it: %v", v)
	}
	// Talk stays a note.
	if v = say("Bisi said the generator man will come on Friday"); v["state"] != "note" {
		t.Fatalf("talk: %v", v)
	}

	// In the chat: the amounts as buttons, or typed.
	if got, id := w.say(t, w.owner, "recharge this MTN phone number 08031234567"); id != "" || !strings.Contains(got, "How much airtime?") {
		t.Fatalf("asked: %q", got)
	}
	if got, id := w.say(t, w.owner, "1k"); id == "" || !strings.Contains(got, "₦1,000 MTN airtime") {
		t.Fatalf("typed: %q", got)
	}
}
