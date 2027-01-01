//go:build e2e

package api_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// Faults found while the Voice pages of the help manual were written
// (docs/help/problems.md, 31 December 2026).

// A PIN said in a voice note in the Taskiem chat goes with its recording;
// "note …" said there is kept as a note, as the microphone keeps it.
func TestTaskiemVoiceNotePINAndNote(t *testing.T) {
	w := newWAWorld(t)
	store := newProjectStorage(t)
	w.srv.Media = store.service()
	owner := w.tenant(t, "Ada's Kitchen", "ada@voicepin.test")
	said := ""
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(voice.Audio) (voice.Transcript, error) { return voice.Transcript{Text: said}, nil }},
		Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 30 * time.Second}, Retention: time.Hour}
	owner.must(200, "PUT", "/v1/languages", map[string]any{"voice_notes": true})
	send := func(words string) (map[string]any, string) {
		t.Helper()
		said = words
		code, got := owner.taskiemFile(t, "voice-note.ogg", voice.TestOgg(3, 50), "")
		if code != 200 {
			t.Fatalf("%q: %d %v", words, code, got)
		}
		ms := got["messages"].([]any)
		var all []string
		for _, m := range ms[1:] {
			all = append(all, fmt.Sprint(m.(map[string]any)["text"]))
		}
		return ms[0].(map[string]any), strings.Join(all, "\n")
	}
	files := func() int {
		store.mu.Lock()
		defer store.mu.Unlock()
		return len(store.files)
	}
	note, reply := send("my pin is 4 8 2 1 send it")
	if strings.Contains(fmt.Sprint(note, reply), "4 8 2 1") || strings.Contains(fmt.Sprint(note, reply), "4821") {
		t.Fatalf("the PIN shown: %v %q", note, reply)
	}
	if files() != 0 {
		t.Fatalf("a recording with a PIN in it is kept: %d", files())
	}
	id := fmt.Sprint(note["id"])
	if code, _ := owner.do("GET", "/v1/taskiem-chat/"+id+"/recording", nil); code != 410 && code != 404 {
		t.Fatalf("it plays: %d", code)
	}
	if _, reply = send("note the plate supplier go come on Saturday"); !strings.Contains(reply, "It is in Voice, under Notes.") {
		t.Fatalf("a note said in the chat: %q", reply)
	}
	var n int
	for _, c := range owner.must(200, "GET", "/v1/voice/commands?tab=notes", nil)["commands"].([]any) {
		if strings.Contains(fmt.Sprint(c.(map[string]any)["words"]), "plate supplier") {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("the note in Voice: %d", n)
	}
	if files() != 1 {
		t.Fatalf("a note's own recording is kept: %d", files())
	}
}

// Stock, questions and goods in the words people used.
func TestVoiceManualShopWords(t *testing.T) {
	g := saidShop(t, "ada@manualshop.test")
	g.staffNamed(t, "samuel", "Sam Obi", "cashier")
	had := g.ofRice(t)
	// Taken off, or counted, on a tap only.
	v := g.say(t, g.owner, "remove 2 bags of rice")
	wantCame(t, v, "waiting", "Change Rice by -2")
	if g.ofRice(t) != had {
		t.Fatalf("taken off before the tap: %d", g.ofRice(t))
	}
	if g.answer(t, v, "yes"); g.ofRice(t) != had-2 {
		t.Fatalf("taken off: %d of %d", g.ofRice(t), had)
	}
	v = g.say(t, g.owner, "Rice remain 5 bags")
	wantCame(t, v, "waiting", "Rice: ", "→ 5 bags")
	if g.ofRice(t) != had-2 {
		t.Fatalf("counted before the tap: %d", g.ofRice(t))
	}
	if g.answer(t, v, "yes"); g.ofRice(t) != 5 {
		t.Fatalf("counted: %d", g.ofRice(t))
	}
	wantCame(t, g.say(t, g.owner, "what is low in stock"), "answered", "items keep stock")
	wantCame(t, g.say(t, g.owner, "what did you record last"), "answered", "Rice")
	// What came, not "onions from Mama Risi"; "for" is what all came to.
	v = g.say(t, g.owner, "received 3 bags of onions from Mama Risi for 90,000")
	if s := saidText(v); v["state"] == "recorded" || !strings.Contains(s, "₦30,000") || strings.Contains(s, "onions from") {
		t.Fatalf("goods from someone who is no supplier: %v %q", v["state"], s)
	}
	v = g.say(t, g.owner, "received 3 bags of rice from Mama Risi at 30,000")
	wantCame(t, v, "waiting", "₦30,000 each")
	// Asked for the phone it lacks, not "How much?".
	v = g.say(t, g.owner, "invoice Femi 2 cakes at 5,000 and delivery 1,500")
	wantCame(t, v, "unsorted", "What is Femi's phone number or email?")
	if v["question"] == "How much?" {
		t.Fatalf("asked how much, though it was said: %v", v)
	}
	got := g.owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "08031234567"})
	if got["state"] != "held" || got["made_kind"] != "invoice" || !strings.Contains(saidText(got), "11,500") {
		t.Fatalf("the invoice, once answered: %v", got)
	}
	// "Someone", then who.
	v = g.say(t, g.owner, "Tell someone to call the caterer")
	wantCame(t, v, "unsorted", "Who is it for?")
	got = g.owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "Sam"})
	if got["state"] == "note" || !strings.Contains(saidText(got), "Sam") || !strings.Contains(saidText(got), "call the caterer") {
		t.Fatalf("a task for Sam: %v", got)
	}
	// The day of the week goes with its date.
	day := time.Now().AddDate(0, 0, 20)
	v = g.say(t, g.owner, "remind me on "+day.Format("Monday 2 January")+" to call the bank")
	if s := saidText(v); strings.Contains(s, ": "+day.Format("Monday")) || strings.Contains(s, ": "+day.Format("2 January")) || !strings.Contains(s, "call the bank") {
		t.Fatalf("a reminder with its date in its words: %q", s)
	}
}

// Payments in the words people used: each still waits for the PIN, and
// nothing is sent.
func TestVoiceManualPayWords(t *testing.T) {
	g := newPayVoice(t, true)
	g.save(t, "bayo", "Bayo Rice Mills", theAccount)
	for said, much := range map[string]string{"give Bayo 5k": "₦5,000", "send 15 hundred to Bayo": "₦1,500", "transfer 5000 to Bayo's account": "₦5,000"} {
		v := g.say(t, said)
		wantCame(t, v, "ready_to_pay", much, "Bayo Rice Mills")
	}
	// Two in one sentence: neither made ready.
	v := g.say(t, "pay Bayo 5k and Mum 2k")
	wantCame(t, v, "answered", "two payments in one")
	// Not payments.
	for _, said := range []string{"give me 5k", "give Bayo 2 bags", "I gave Bayo 5k"} {
		if v := g.say(t, said); v["state"] == "ready_to_pay" {
			t.Fatalf("%q made a payment ready: %v", said, v)
		}
	}
	// Let go: its line no longer waits, and nothing went.
	v = g.say(t, "give Bayo 2k")
	if got := g.owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/nothing", nil); got["state"] != "nothing" {
		t.Fatalf("let go: %v", got)
	}
}

// "run Orders" never answers about another automation: one of that very
// name not published yet is said to be so, and nothing runs.
func TestVoiceRunNotPublished(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@manualrun.test")
	out := g.owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Orders", "definition": json.RawMessage(salaryRemindersFlow)})
	other := g.owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Orders from the desk", "definition": json.RawMessage(salaryRemindersFlow)})
	g.owner.must(200, "POST", "/v1/workflows/"+other["id"].(string)+"/versions/1/publish", nil)
	if s := taskiemSays(t, g.owner, "run Orders"); !strings.Contains(s, "Orders") || strings.Contains(s, "from the desk") || !strings.Contains(s, "published") {
		t.Fatalf("typed: %q", s)
	}
	v := g.say(t, g.owner, "run Orders")
	if s := saidText(v); v["state"] == "held" || strings.Contains(s, "from the desk") {
		t.Fatalf("said: %v %q", v["state"], s)
	}
	g.owner.must(200, "POST", "/v1/workflows/"+out["id"].(string)+"/versions/1/publish", nil)
	v = g.say(t, g.owner, "run Orders")
	wantCame(t, v, "held")
	if s := saidText(v); strings.Contains(s, "Reply") || v["question"] != "Run this?" {
		t.Fatalf("held for Run: %q", s)
	}
	if n := g.count(t, `SELECT count(*) FROM runs`); n != 0 {
		t.Fatalf("run by the words: %d", n)
	}
}

// Two orders of one name with the same things: each choice says when it
// came and how much; open orders show no figure that looks like a total;
// "who is free among my riders" is answered.
func TestVoiceManualOrders(t *testing.T) {
	g := newNamedRig(t)
	g.new(t, "Kunle", "Parfait")
	g.new(t, "Kunle", "Parfait")
	v := g.say(t, "accept Kunle's order")
	labels := choiceLabels(v)
	n := 0
	for _, l := range labels {
		if strings.Contains(l, "Kunle") && strings.Contains(l, "₦6,500") && strings.Contains(l, ":") {
			n++
		}
	}
	if v["state"] != "unsorted" || n != 2 {
		t.Fatalf("two Kunles: %v %q", v["state"], labels)
	}
	v = g.say(t, "open orders")
	if a, _ := v["answer"].(map[string]any); a["figure"] != nil && a["figure"] != "" {
		t.Fatalf("open orders with one order's price: %v", a)
	}
	wantCame(t, g.say(t, "who is free among my riders"), "answered", "Musa")
}

// A rider in the app: not picking the phone tells the customer they are at
// the door; could not deliver is asked for its reason, never marked by the
// words; "can't take it" once taken says to call the business; the words
// shown are those said; a question no longer asked goes.
func TestRiderManualApp(t *testing.T) {
	w, ada, musaBiz, _, _ := linkedRider(t)
	rv := newRiderVoice(w)
	say := func(said string) map[string]any { t.Helper(); return musaBiz.riderSay(t, rv, "deliveries", said) }
	take := func() string {
		t.Helper()
		ref := w.order(t, "none")
		ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/offer", map[string]any{})
		musaBiz.must(200, "POST", "/v1/trade-orders/"+riderOrderOf(t, musaBiz, ref)+"/accept", nil)
		return ref
	}
	a := take()
	v := say("I can't take it")
	if s := saidText(v); !strings.Contains(s, "call the business") || strings.Contains(s, "has passed") || deliveryOf(t, ada, a)["status"] != "accepted" {
		t.Fatalf("can't, once taken: %v %q", v["state"], s)
	}
	b := take()
	ask := say("picked up")
	if ask["state"] != "unsorted" || ask["ask"] != "delivery" {
		t.Fatalf("which one: %v", ask)
	}
	got := musaBiz.must(200, "POST", "/v1/voice/commands/"+ask["id"].(string)+"/answer", map[string]any{"value": b})
	if got["state"] == "heard" {
		got = musaBiz.voiceEnded(t, uuid.MustParse(ask["id"].(string)))
	}
	shouldBe(t, got, "recorded", "picked_up", b, "")
	// The business sees what was said, not the words read again.
	order := ada.must(200, "GET", "/v1/storefront/orders/"+b, nil)
	lines := order["said"].([]any)
	if last := lines[len(lines)-1].(map[string]any); last["words"] != "picked up" || got["words"] != "picked up" {
		t.Fatalf("the words said: %v / %v", last["words"], got["words"])
	}
	// Asked again, then done by taps: the question goes.
	c := take()
	ask = say("picked up")
	if ask["state"] != "unsorted" {
		t.Fatalf("which one, again: %v", ask)
	}
	for _, ref := range []string{a, c} {
		musaBiz.must(200, "POST", "/v1/trade-orders/"+riderOrderOf(t, musaBiz, ref)+"/picked_up", nil)
	}
	w.srv.WaitBackground()
	if x := musaBiz.must(200, "GET", "/v1/voice/commands?ids="+ask["id"].(string), nil)["commands"].([]any)[0].(map[string]any); x["state"] != "nothing" {
		t.Fatalf("a question about deliveries picked up since: %v", x["state"])
	}
	// At the door of one: not picking, and could not deliver.
	shouldBe(t, say("I'm at the door with "+a), "recorded", "arrived", a, "")
	shouldBe(t, say("customer is not picking the phone "+a), "recorded", "not_home", a, "")
	v = say("could not deliver " + a + ", customer has no money")
	if v["state"] != "answered" || !strings.Contains(saidText(v), "Could not deliver") || deliveryOf(t, ada, a)["status"] != "arrived" {
		t.Fatalf("could not deliver: %v %q, %v", v["state"], saidText(v), deliveryOf(t, ada, a)["status"])
	}
	// The customer's message refused (too many to them): said, not "told".
	w.srv.Messages.PerHour = 1
	v = say("delivered " + b)
	if v["state"] == "unsorted" {
		say("I'm at the door with " + b)
		v = say("delivered " + b)
	}
	if s := saidText(v); deliveryOf(t, ada, b)["status"] != "delivered" || strings.Contains(s, "Bola told") || !strings.Contains(s, "Bola") {
		t.Fatalf("told, though refused: %q", s)
	}
}

// On WhatsApp the cash question says how to give another amount, and takes
// it; could not deliver is asked why; several steps in a row are heard.
func TestRiderManualWhatsApp(t *testing.T) {
	w, ada := newDispatchWorld(t, "Ada Stores")
	rv := newRiderVoice(w)
	ada.must(200, "PUT", "/v1/languages", map[string]any{"voice_notes": true})
	const musa = "+2348031110095"
	path := strings.TrimPrefix(ada.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
	loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
	w.whatsapp(t, musa, loc.Query().Get("text"))
	rider := ada.must(201, "POST", "/v1/riders", map[string]any{"name": "Musa Bello", "phone": musa, "zones": []string{"Lekki"}, "fee_kobo": 100000})["rider"].(map[string]any)["id"].(string)
	n := 0
	note := func(said string) whatsapptest.Sent {
		t.Helper()
		n++
		id := fmt.Sprintf("m-man-%d", n)
		w.graph.AddMedia(id, "audio/ogg; codecs=opus", rv.recording(said), 0)
		got := w.waSend(t, musa, whatsapptest.Audio(id, "audio/ogg; codecs=opus", true))
		if len(got) == 0 {
			t.Fatalf("%q: nothing said back", said)
		}
		return got[0]
	}
	offer := func(payment string) string {
		t.Helper()
		ref := w.order(t, payment)
		ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/offer", map[string]any{"rider_id": rider})
		w.tick(t)
		w.press(t, musa, w.graph.Last(t, musa).Buttons[0].ID)
		return ref
	}
	c := offer("on_delivery")
	note("picked up " + c)
	note("I don reach " + c)
	cash := note("delivered " + c + " collected 5,000")
	if len(cash.Buttons) != 2 || !strings.Contains(cash.Text, c+" collected 5,000") {
		t.Fatalf("the cash question: %+v", cash)
	}
	if d := deliveryOf(t, ada, c); d["status"] != "arrived" {
		t.Fatalf("asked, nothing recorded: %v", d["status"])
	}
	all := regexp.MustCompile(`[\d,]{4,}`).FindString(cash.Buttons[0].Title)
	note(c + " collected " + all)
	if d := deliveryOf(t, ada, c); d["status"] != "delivered" || d["paid_how"] != "cash" {
		t.Fatalf("the amount said after: %v", d)
	}
	d := offer("none")
	note("picked up " + d)
	note("I don reach " + d)
	why := note("could not deliver " + d + ", the customer refused it")
	if deliveryOf(t, ada, d)["status"] != "arrived" || len(why.Buttons) == 0 && why.List == nil && !strings.Contains(strings.ToLower(why.Text), "why") {
		t.Fatalf("could not deliver, asked why: %+v, %v", why, deliveryOf(t, ada, d)["status"])
	}
	// More than ten notes in a few minutes.
	for range 8 {
		if got := note("on my way " + d); strings.Contains(got.Text, "several voice notes") {
			t.Fatalf("a rider's step refused as too many: %q", got.Text)
		}
	}
}

// An order beside a question in one voice note makes its card, though no
// AI reads it.
func TestCustomerVoiceOrderAndQuestion(t *testing.T) {
	w := newCustomerVoiceWorld(t)
	w.srv.AI = nil
	w.note(t, "+2348031112233", 7, "Is my order ready? I want 2 chapman")
	chats := w.cashier.must(200, "GET", "/v1/customer-chats", nil)
	list, _ := chats["chats"].([]any)
	if list == nil {
		list, _ = chats["conversations"].([]any)
	}
	if len(list) == 0 {
		t.Fatalf("no thread: %v", chats)
	}
	m := w.last(t, w.cashier, list[0].(map[string]any)["id"].(string))
	if so, _ := m["suggested_order"].(map[string]any); so == nil || !strings.Contains(fmt.Sprint(so), "Chapman") {
		t.Fatalf("no order card: %v", m)
	}
}
