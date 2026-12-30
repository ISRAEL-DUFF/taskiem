package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/connectors/iswallet/iswallettest"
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

// billsVoice is a bills world whose owner says things.
func billsVoice(t *testing.T) (*billsWorld, func(string) map[string]any, func(map[string]any, map[string]any) map[string]any) {
	t.Helper()
	w := newBillsWorld(t, "Ada Stores")
	w.srv.Media = newProjectStorage(t).service()
	w.sv.SetBalance(w.wallet(t), 1_000_000)
	heard, pad := "", 300
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(voice.Audio) (voice.Transcript, error) {
		return voice.Transcript{Text: heard}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	say := func(text string) map[string]any {
		t.Helper()
		heard, pad = text, pad+1
		id := uuid.New()
		if code, got := w.owner.voiceSay(t, id, voice.TestOgg(2, pad), time.Now()); code != 202 {
			t.Fatalf("said: %d %v", code, got)
		}
		return w.owner.voiceEnded(t, id)
	}
	answer := func(v, body map[string]any) map[string]any {
		t.Helper()
		return w.owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", body)
	}
	return w, say, answer
}

// Never bought for a number no phone has; the amount said after the number
// is the amount; the number is shown in full before it is paid (review of
// §39, findings 1 and 3).
func TestVoiceBuyNumbers(t *testing.T) {
	w, say, answer := billsVoice(t)
	ready := func(v map[string]any, kobo float64, number string) {
		t.Helper()
		if v["state"] != "ready_to_pay" {
			t.Fatalf("ready: %v", v)
		}
		x := w.payment(t, w.owner, v["made_id"].(string))
		if said := x["voice"].(map[string]any); x["amount_kobo"] != kobo || said["account"] != number || said["save_as"] != nil {
			t.Fatalf("the purchase: %v", x)
		}
	}
	ready(say("buy MTN airtime for 08031234567 500"), 50_000, "08031234567")

	// A digit lost: asked for the phone number, then only how much.
	v := say("buy MTN airtime for 0803123456")
	if a := askOf(v); a["need"] != "number" || a["category"] != "airtime" || a["number"] != "0803123456" || !strings.Contains(a["problem"].(string), "11 digits") {
		t.Fatalf("ten digits: %v", v)
	}
	if v = answer(v, map[string]any{"words": "080312345678"}); askOf(v)["need"] != "number" {
		t.Fatalf("twelve digits: %v", v)
	}
	v = answer(v, map[string]any{"words": "zero eight zero three one two three four five six seven"})
	if a := askOf(v); a["need"] != "amount" || a["number"] != "08031234567" || v["words"] != "buy MTN airtime for 0803123456" {
		t.Fatalf("how much: %v", v)
	}
	// Under what is sold, not whole naira, more than there is: asked again,
	// with why.
	for words, why := range map[string]string{"100.50": "whole naira", "50 thousand": "₦"} {
		if v = answer(v, map[string]any{"words": words}); v["state"] != "unsorted" || askOf(v)["need"] != "amount" || !strings.Contains(askOf(v)["problem"].(string), why) {
			t.Fatalf("%s: %v", words, v)
		}
	}
	ready(answer(v, map[string]any{"value": "500"}), 50_000, "08031234567")

	// Electricity: the company, the amount and the meter each kept as the
	// others are answered.
	v = say("buy electricity for meter " + iswallettest.KnownMeter)
	for range 4 {
		a := askOf(v)
		switch {
		case v["state"] == "ready_to_pay":
		case a != nil && a["need"] == "amount":
			v = answer(v, map[string]any{"value": "2000"})
		case v["ask"] == "pick" && a == nil:
			// Which company, or which side of the meter.
			said := "Ikeja"
			if c := toJSON(v["choices"]); !strings.Contains(c, "Ikeja Electric\"") || strings.Contains(strings.ToLower(c), "prepaid") {
				said = v["choices"].([]any)[0].(map[string]any)["value"].(string)
			}
			v = answer(v, map[string]any{"words": said})
		}
	}
	ready(v, 200_000, iswallettest.KnownMeter)
}

// Answers as people give them: a bank with another's name in its own, 9
// Payment Service Bank, words that only have a bank's name in passing, a
// number saved at two banks (findings 4, 5, 8 and 10).
func TestVoicePayBanks(t *testing.T) {
	g := newPayVoice(t, true)
	banks := []map[string]any{{"name": "Access Bank", "code": "044"}, {"name": "Sterling Bank", "code": "232"}, {"name": "Sterling Mobile", "code": "999"},
		{"name": "Fidelity Bank", "code": "070"}, {"name": "9 Payment Service Bank", "code": "120001"}}
	g.w.srv.BillBanks = func(context.Context, uuid.UUID, string) ([]map[string]any, error) { return banks, nil }
	bankOf := func(v map[string]any) any {
		t.Helper()
		if v["state"] != "ready_to_pay" {
			t.Fatalf("ready: %v", v)
		}
		return g.owner.must(200, "GET", "/v1/payments/"+v["made_id"].(string), nil)["payment"].(map[string]any)["bank_name"]
	}
	for _, c := range [][2]string{{"Sterling Mobile", "Sterling Mobile"}, {"it is sterling mobile", "Sterling Mobile"}, {"sterling", "Sterling Bank"}, {"9 Payment Service Bank", "9 Payment Service Bank"}, {"9PSB", "9 Payment Service Bank"}} {
		v := g.say(t, "send 3k to 0123456784")
		if got := bankOf(g.answer(t, v["id"], map[string]any{"words": c[0]})); got != c[1] {
			t.Fatalf("%q: %v", c[0], got)
		}
	}
	for said, want := range map[string]string{"send 3k to 0123456784 Sterling Mobile": "Sterling Mobile", "send 3k to 0123456784 9PSB": "9 Payment Service Bank"} {
		if got := bankOf(g.say(t, said)); got != want {
			t.Fatalf("%q: %v", said, got)
		}
	}
	v := g.say(t, "send 3k to 0123456784")
	for _, not := range []string{"I don't have access to it", "is it fidelity or access"} {
		if code, e := g.owner.do("POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": not}); code != 400 {
			t.Fatalf("%q: %d %v", not, code, e)
		}
	}
	// Saved at two banks: which, the two of them; never the first found.
	g.save(t, "bayo", "Bayo Rice Mills", theAccount)
	g.owner.must(201, "POST", "/v1/saved", map[string]any{"name": "bayo-two", "title": "Bayo", "kind": "bank_account", "bank_name": "Fidelity Bank", "account_number": theAccount})
	v = g.say(t, "send 3k to 0123456784")
	if a := askOf(v); a["need"] != "bank" || len(v["choices"].([]any)) != 3 {
		t.Fatalf("saved twice: %v", v)
	}
	v = g.answer(t, v["id"], map[string]any{"value": "Fidelity Bank"})
	if got := bankOf(v); got != "Fidelity Bank" {
		t.Fatalf("the one chosen: %v", got)
	}
	if x := g.owner.must(200, "GET", "/v1/payments/"+v["made_id"].(string), nil)["payment"].(map[string]any); x["saved_id"] == nil {
		t.Fatalf("paid as saved: %v", x)
	}
	// A bank said that nobody knows: asked, not the saved one's.
	if v = g.say(t, "send 3k to 0123456784 Zedzed Microfinance Bank"); askOf(v)["need"] != "bank" {
		t.Fatalf("an unknown bank: %v", v)
	}
}

// A button tapped under an earlier question never answers a later one; the
// chat a voice payment goes on in keeps what was answered (findings 9, 12).
func TestPayAskButtons(t *testing.T) {
	w, say, answer := billsVoice(t)
	ask := func(text string) string {
		t.Helper()
		for _, m := range taskiemAll(t, w.owner, map[string]any{"text": text}) {
			for _, b := range asSlice(m["buttons"]) {
				if x := b.(map[string]any); x["title"] == "₦500" {
					return x["id"].(string)
				}
			}
		}
		t.Fatalf("no buttons for %q", text)
		return ""
	}
	tap := func(id string) string {
		return textOf(taskiemAll(t, w.owner, map[string]any{"text": "₦500", "reply": id}))
	}
	first := ask("recharge 08031234567 airtime")
	second := ask("recharge 08051234567 airtime")
	if got := tap(first); !strings.Contains(got, "How much airtime?") || strings.Contains(got, "Ready") {
		t.Fatalf("an old button: %q", got)
	}
	if got := tap(second); strings.Contains(got, "Ready") {
		t.Fatalf("asked again since: %q", got)
	}
	taskiemSays(t, w.owner, "cancel")
	if got := tap(second); !strings.Contains(got, "Nothing is waiting") {
		t.Fatalf("nothing waits: %q", got)
	}

	v := say("buy MTN airtime for 0803123456")
	v = answer(v, map[string]any{"words": "08031234567"})
	answer(v, map[string]any{"value": "continue"})
	if got, id := w.say(t, w.owner, "500"); id == "" || !strings.Contains(got, "₦500 MTN airtime") {
		t.Fatalf("goes on with the number answered: %q", got)
	}
}

// On You the same questions are answered (finding 2).
func TestYouPayAsks(t *testing.T) {
	w := newYouPayWorld(t)
	tolu, toluID, _, _ := w.person(t, "+2348031119071")
	w.pin(t, toluID)
	if got, id, _ := youSays(t, tolu, "recharge this MTN phone number 08031234567"); id != "" || !strings.Contains(got, "How much airtime?") {
		t.Fatalf("how much: %q", got)
	}
	if got, id, _ := youSays(t, tolu, "500"); id == "" || !strings.Contains(got, "₦500") {
		t.Fatalf("the amount: %q", got)
	}
	number := fitting(t, "058", "012345670")
	if got, id, _ := youSays(t, tolu, "send 2k to "+number); id != "" || !strings.Contains(got, "Which bank") {
		t.Fatalf("which bank: %q", got)
	}
	if got, id, _ := youSays(t, tolu, "GTBank"); id == "" || !strings.Contains(got, "₦2,000") {
		t.Fatalf("the bank: %q", got)
	}
	// More than there is: how much instead, with why, the account kept.
	youSays(t, tolu, "send 90000000 to "+number)
	if got, id, _ := youSays(t, tolu, "GTBank"); id != "" || !strings.Contains(got, "₦90,000,000") || strings.Contains(got, "Not prepared") || !strings.Contains(got, "How much") {
		t.Fatalf("too much: %q", got)
	}
	if got, id, _ := youSays(t, tolu, "3k"); id == "" || !strings.Contains(got, "₦3,000") {
		t.Fatalf("how much instead: %q", got)
	}
	youSays(t, tolu, "send 2k to Chinwe")
	if got, _, _ := youSays(t, tolu, "balance"); strings.Contains(got, "Who is") || !strings.Contains(got, "I left what I asked you before") {
		t.Fatalf("a new request while who is asked: %q", got)
	}
	if got, _, _ := youSays(t, tolu, "send 2k to Chinwe"); !strings.Contains(got, "Who is") {
		t.Fatalf("who: %q", got)
	}
	if got, id, _ := youSays(t, tolu, number+" GTBank"); id == "" || !strings.Contains(got, "₦2,000") {
		t.Fatalf("their account: %q", got)
	}
}
