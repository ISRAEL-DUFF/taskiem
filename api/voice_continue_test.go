package api_test

import (
	"strings"
	"testing"
)

// VC0 (docs/spec/build-plan-voice-more.md, option B): what the chat asks
// back is asked by the command in its own words, its choices as taps, an
// answer its reply; anything else goes on in the person's chat with
// Taskiem (Continue in chat). Words that say what to do are never notes.
func TestVoiceAsksWhatTheChatAsks(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vc0.test")
	owner := g.owner
	cont := func(v map[string]any) bool {
		for _, c := range anyList(v["choices"]) {
			if c.(map[string]any)["value"] == "continue" {
				return true
			}
		}
		return false
	}

	// The chat's question, in its words; the answer typed is its reply.
	v := g.say(t, owner, "invoice Bisi 5,000 for cake")
	if v["ask"] != "chat" || v["question"] != "What is Bisi's phone number or email? The invoice goes there." || !cont(v) {
		t.Fatalf("the chat's question: %v", v)
	}
	got := owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "08031234567"})
	if got["state"] != "held" || got["made_kind"] != "invoice" {
		t.Fatalf("answered with the phone: %v", got)
	}

	// The chat's own choices, as taps; a tap is pressed as its button is.
	v = g.say(t, owner, "we counted 18 bags of rice")
	var count string
	for _, c := range anyList(v["choices"]) {
		if c.(map[string]any)["label"] == "Count the shelf" {
			count = c.(map[string]any)["value"].(string)
		}
	}
	if v["ask"] != "chat" || count == "" || !cont(v) {
		t.Fatalf("the stock menu as taps: %v", v)
	}
	got = owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": count})
	if got["question"] == v["question"] {
		t.Fatalf("the tap pressed nothing: %v", got)
	}

	// Continue in chat: the words in the Taskiem chat, its question
	// waiting there; the command says where it went on.
	v = g.say(t, owner, "invoice Tunde 7,000 for chairs")
	other := addMember(t, g.w.world, owner, "vc0mgr", "manager")
	if code, _ := other.do("POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": "continue"}); code != 403 && code != 404 {
		t.Fatalf("another went on with it in their chat: %d", code)
	}
	got = owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": "continue"})
	if got["state"] != "answered" || got["continued"] != "web" || got["line"] != "Continued in your Taskiem chat" {
		t.Fatalf("continued: %v", got)
	}
	msgs := owner.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any)
	var said, asked bool
	for _, m := range msgs {
		m := m.(map[string]any)
		text, _ := m["text"].(string)
		if m["inbound"] == true && text == "invoice Tunde 7,000 for chairs" {
			said = true
		}
		if m["inbound"] == false && strings.Contains(text, "What is Tunde's phone number or email?") {
			asked = true
		}
	}
	if !said || !asked {
		t.Fatalf("in the Taskiem chat: said %v, asked %v: %v", said, asked, msgs)
	}
	// Answered there, as typed.
	out := owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "08031234568"})["messages"].([]any)
	if last := out[len(out)-1].(map[string]any)["text"].(string); !strings.Contains(last, "Tunde") {
		t.Fatalf("answered in the chat: %v", out)
	}
	// While the chat waits on another question, Continue waits.
	owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "invoice Kemi 2,000 for bread"})
	v = g.say(t, owner, "invoice Femi 3,000 for eggs")
	owner.must(409, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": "continue"})

	// Never a note: what to do is read, and said why when it is not done.
	for _, said := range []string{"build every Friday text my customers who owe me", "run Salary reminders"} {
		if v := g.say(t, owner, said); v["state"] == "note" {
			t.Fatalf("%q kept as a note: %v", said, v)
		}
	}
}

// Review of VC0: an answer presses only a button its question offered.
func TestVoiceChatAnswerOnlyOffered(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vc0b.test")
	v := g.say(t, g.owner, "we counted 18 bags of rice")
	if v["ask"] != "chat" {
		t.Fatalf("asked: %v", v)
	}
	for _, bad := range []string{"r:act:pay.person", "r:yes", "r:anything"} {
		g.owner.must(400, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": bad})
	}
}
