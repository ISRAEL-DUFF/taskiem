package api_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// What is never made a payment, said or typed (voice_pay_words.go): one
// sent already, another country's money, a day to come, two in one.
func TestVoicePayNotMadeReady(t *testing.T) {
	g := newPayVoice(t, true)
	g.save(t, "chidi", "Chidi Okeke", "0123456789")
	g.save(t, "bayo", "Bayo Rice Mills", "0123456788")
	payments := func() int {
		var n int
		if err := g.w.env.DB.Admin.QueryRow(t.Context(), `SELECT count(*) FROM payments`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for _, x := range []struct{ said, state, line string }{
		// Sent already: money spent, only on a tap.
		{"I don send 5k give Bayo", "waiting", "Record ₦5,000 spent on Bayo"},
		{"I sent 5k to Bayo", "waiting", "Record ₦5,000 spent on Bayo"},
		{"I have sent Bayo 5k", "waiting", "Record ₦5,000 spent on Bayo"},
		{"I don send 5k give Bayo and buy 500 MTN airtime for 08031234567", "answered", "sounds sent already"},
		// Not naira.
		{"send 5,000 dollars to Bayo", "answered", "only make payments in naira"},
		{"send $50 to Bayo", "answered", "only make payments in naira"},
		{"pay Bayo 50 pounds", "answered", "only make payments in naira"},
		{"send 20 euros to Bayo", "answered", "only make payments in naira"},
		// A day to come.
		{"I want to send 5k to Bayo tomorrow", "answered", "can't set a payment for later"},
		{"send 5k to Bayo tomorrow", "answered", "can't set a payment for later"},
		{"pay Bayo 5k on Friday", "answered", "can't set a payment for later"},
		{"buy 500 MTN airtime for 08031234567 tomorrow", "answered", "can't set a payment for later"},
		// Two in one, and one not wanted.
		{"send 5k to Bayo and 2k to Chidi", "answered", "two payments in one"},
		{"send 5k to Chidi buy 500 MTN airtime for 08031234567", "answered", "two payments in one"},
		{"I no wan send 5k give Bayo", "note", "No payment was made ready"},
	} {
		v := g.say(t, x.said)
		if line, _ := v["line"].(string); v["state"] != x.state || !strings.Contains(line, x.line) || v["made_id"] != nil {
			t.Errorf("%q: %v, %v", x.said, v["state"], v["line"])
		}
	}
	for said, want := range map[string]string{"I don send 5k give Bayo": "sounds sent already", "send $50 to Bayo": "only make payments in naira", "pay Bayo 5k on Friday": "can't set a payment for later",
		"send 5k to Chidi and buy 500 MTN airtime for 08031234567": "two payments in one"} {
		if got := taskiemSays(t, g.owner, said); !strings.Contains(got, want) {
			t.Errorf("typed %q: %q", said, got)
		}
	}
	if n := payments(); n != 0 {
		t.Fatalf("%d payments made ready", n)
	}

	// Yes records the one sent already, and pays nothing.
	v := g.say(t, "I don send 7k give Bayo")
	v = g.owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": "yes"})
	if v["state"] != "recorded" || v["made_kind"] == "payment" || payments() != 0 {
		t.Fatalf("recorded as spent: %v", v)
	}

	// A transfer and a purchase, each with its own amount, name and number.
	v = g.say(t, "send 5k to Chidi and buy 500 MTN airtime for 08031234567")
	if v["state"] != "ready_to_pay" || v["words"] != "send 5k to Chidi" || !strings.Contains(v["line"].(string), "₦5,000 to Chidi") || v["parts"] != 2.0 {
		t.Fatalf("the transfer alone: %v", v)
	}
	// A day or a money word that is no payment's own is left alone.
	for _, said := range []string{"send 5k to Bayo for Friday delivery", "pay Bayo 5k", "send Bayo 5k for 2 pounds of beef"} {
		if v := g.say(t, said); v["state"] != "ready_to_pay" {
			t.Errorf("%q: %v %v", said, v["state"], v["line"])
		}
	}
}

// Answers to a payment's questions, and what follows it.
func TestVoicePayAnswers(t *testing.T) {
	g := newPayVoice(t, true)
	g.save(t, "bayo", "Bayo Rice Mills", "0123456788")
	for _, a := range []string{"5k", "5,000", "₦5000", "five thousand naira"} {
		v := g.say(t, "pay Bayo")
		if v["state"] != "unsorted" || v["question"] != "How much should I pay Bayo?" {
			t.Fatalf("asks how much: %v", v)
		}
		v = g.owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": a})
		if v["state"] != "ready_to_pay" || !strings.Contains(v["line"].(string), "₦5,000 to Bayo") {
			t.Fatalf("%q: %v %v %v", a, v["state"], v["question"], v["line"])
		}
	}
	// "No, 2,400" is of the payment, not a sale, and changes nothing.
	if v := g.say(t, "no, 2,400"); v["state"] != "answered" || !strings.Contains(v["line"].(string), "can't change a payment by voice") {
		t.Fatalf("no, 2,400: %v %v %v", v["state"], v["line"], v["question"])
	}
	// The same name twice is told apart.
	g.save(t, "mum-1", "Mum", "0123456781")
	g.save(t, "mum-2", "Mum", "0123456782")
	v := g.say(t, "send 5k to Mum")
	var labels []string
	for _, c := range v["choices"].([]any) {
		labels = append(labels, c.(map[string]any)["label"].(string))
	}
	if all := strings.Join(labels, "|"); !strings.Contains(all, "Mum ••6781") || !strings.Contains(all, "Mum ••6782") {
		t.Fatalf("which Mum: %v", v)
	}
	// The account typed as the answer.
	v = g.owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "0123456788 Access Bank"})
	if v["state"] != "ready_to_pay" {
		t.Fatalf("the account typed: %v", v)
	}
}

// One whose role may not pay is told so, and nothing is offered as spent.
func TestVoicePayRoleCannot(t *testing.T) {
	g := newPayVoice(t, true)
	g.save(t, "bayo", "Bayo Rice Mills", "0123456788")
	g.owner.must(201, "POST", "/v1/members", map[string]any{"email": "sam@vpay.test", "password": pw, "roles": []string{"cashier"}})
	owner := g.owner
	g.owner = g.w.login(t, "sam@vpay.test", pw)
	defer func() { g.owner = owner }()
	for _, said := range []string{"buy 500 MTN airtime for 08031234567", "send 5k to Bayo", "pay Bayo 5k", "recharge 08031234567 with 500"} {
		v := g.say(t, said)
		if line, _ := v["line"].(string); v["state"] != "answered" || !strings.Contains(line, "Your role here can't") || !strings.Contains(line, "ask ") {
			t.Errorf("%q: %v %v %v", said, v["state"], v["line"], v["question"])
		}
	}
}

// A PIN said aloud (voice_pin.go): the words are kept without it, the
// recording is not, it is no note, and the person is told.
func TestVoicePinSaidAloud(t *testing.T) {
	g := newPayVoice(t, true)
	for _, x := range []struct{ said, words, state string }{
		{"Note my PIN is 4829", "Note my PIN is ••••", "answered"},
		{"my card pin na 4 8 2 9", "my card pin na ••••", "answered"},
	} {
		v := g.say(t, x.said)
		if v["words"] != x.words || v["state"] != x.state || !strings.Contains(fmt.Sprint(v["line"]), "Never say a PIN") || v["has_recording"] == true {
			t.Errorf("%q: %v", x.said, v)
		}
	}
	v := g.say(t, "sold 4 recharge pins for 2,000")
	if strings.Contains(fmt.Sprint(v["words"], v["line"]), "••••") || v["has_recording"] != true {
		t.Errorf("goods called pins: %v", v)
	}
}

// On WhatsApp a payment said by voice carries what a typed one warns of,
// and until when it waits.
func TestVoicePayChatWarnings(t *testing.T) {
	g := newPayVoice(t, true)
	g.save(t, "bayo", "Bayo Rice Mills", "0123456788")
	const num = "+2348010000079"
	g.w.bind(t, g.owner, num)
	g.owner.must(200, "PUT", "/v1/languages", map[string]any{"voice_notes": true})
	data := voice.TestOgg(2, 290)
	g.mu.Lock()
	g.words[string(data)] = "send 5k to Bayo"
	g.mu.Unlock()
	g.w.graph.AddMedia("m-warn", "audio/ogg; codecs=opus", data, 0)
	before := len(g.w.graph.Sent(num))
	g.w.send(t, num, whatsapptest.Audio("m-warn", "audio/ogg; codecs=opus", true))
	for range 200 {
		if len(g.w.graph.Sent(num)) > before {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	got := g.w.graph.Sent(num)[before:]
	if len(got) != 1 || !strings.Contains(got[0].Text, "This is the first payment to this account.") || !strings.Contains(got[0].Text, ", then it runs out.") || !strings.Contains(got[0].Text, "/payments/") {
		t.Fatalf("no warning: %+v", got)
	}
}

// Airtime for someone with no number said is asked for the number, never
// offered as money spent nor bought for the speaker's own phone; the
// number given, it is made ready as any airtime is.
func TestVoicePayAirtimeForSomeone(t *testing.T) {
	g := newPayVoice(t, true)
	line := func(v map[string]any) string { return fmt.Sprint(v["line"], " ", v["question"]) }
	for _, said := range []string{"buy 1,000 MTN airtime for Mum", "abeg buy 1k airtime for my mum", "send 1,000 airtime to Mum", "buy Mum 1,000 MTN airtime"} {
		v := g.say(t, said)
		if v["state"] != "unsorted" || !strings.Contains(line(v), "Which phone number is the ₦1,000 airtime for?") || v["made_id"] != nil {
			t.Errorf("%q: %v %v %q", said, v["state"], v["action"], line(v))
			continue
		}
		v = g.owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "08031234567"})
		if v["action"] != "bills.buy" || v["state"] == "waiting" || v["state"] == "recorded" || strings.Contains(line(v), "Which phone number") {
			t.Errorf("%q, the number given: %v %v %q", said, v["state"], v["action"], line(v))
		}
	}
	if got := taskiemSays(t, g.owner, "buy 1,000 MTN airtime for Mum"); !strings.Contains(got, "Which phone number is the ₦1,000 airtime for?") {
		t.Errorf("typed: %q", got)
	}
	// Money sent to someone for airtime is still a payment to them.
	g.save(t, "bayo", "Bayo Rice Mills", "0123456788")
	if v := g.say(t, "send 5k to Bayo for airtime"); v["state"] != "ready_to_pay" || !strings.Contains(v["line"].(string), "to Bayo") {
		t.Errorf("money for airtime: %v %v", v["state"], v["line"])
	}
}
