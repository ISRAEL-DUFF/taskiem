//go:build e2e

package api_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// What a command shows is what became of it: Send that reached no one is
// not "Sent" and can be tapped again, for a message and for an invoice.
func TestVoiceSendNothingWent(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vtruth1.test")
	owner := g.owner
	q := g.w.srv.Invoices.Messages
	bisi := map[string]any{"customer": map[string]any{"name": "Bisi", "phone": "08031234567"}, "lines": []map[string]any{{"description": "Cake", "quantity": 1, "unit_kobo": 500000}}}
	x := owner.must(201, "POST", "/v1/invoices", bisi, "Idempotency-Key", "truth1")
	owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil)
	msgs := func() int { return g.count(t, `SELECT count(*) FROM platform_messages`) }
	v := g.say(t, owner, "send Bisi what she owes")
	if v["state"] != "held" {
		t.Fatalf("held: %v", v)
	}
	send := "/v1/voice/commands/" + v["id"].(string) + "/send"
	was := q.PerHour
	owner.must(200, "POST", send, nil) // one to them this hour
	if n := msgs(); n != 2 {
		t.Fatalf("sent: %d", n)
	}
	q.PerHour = 1
	v = g.say(t, owner, "send Bisi what she owes")
	line := v["line"]
	send = "/v1/voice/commands/" + v["id"].(string) + "/send"
	got := owner.must(200, "POST", send, nil)
	if got["state"] != "held" || got["line"] != line || !strings.Contains(got["question"].(string), "Nothing went to Bisi") {
		t.Fatalf("nothing went: %v", got)
	}
	all := owner.must(200, "POST", "/v1/voice/commands/send", map[string]any{"ids": []string{v["id"].(string)}})
	if r := all["results"].([]any)[0].(map[string]any); all["sent"].(float64) != 0 || r["sent"] != false || !strings.Contains(r["error"].(string), "Nothing went to Bisi") {
		t.Fatalf("Send all, nothing went: %v", all)
	}
	inv := g.say(t, owner, "invoice Bisi 7,000 for bread")
	got = owner.must(200, "POST", "/v1/voice/commands/"+inv["id"].(string)+"/send", nil)
	if inv["made_kind"] != "invoice" || got["state"] != "held" || !strings.Contains(got["question"].(string), "Nothing went to Bisi") {
		t.Fatalf("an invoice, nothing went: %v", got)
	}
	q.PerHour = was
	for _, id := range []any{v["id"], inv["id"]} {
		if got := owner.must(200, "POST", "/v1/voice/commands/"+id.(string)+"/send", nil); got["state"] != "sent" {
			t.Fatalf("sent again: %v", got)
		}
	}
	if n := msgs(); n != 4 {
		t.Fatalf("messages: %d", n)
	}
}

// saidParts are the things one recording was taken apart into, in the
// order said, once each is read.
func saidParts(t *testing.T, o *client, v map[string]any) []map[string]any {
	t.Helper()
	n := int(v["parts"].(float64))
	out := make([]map[string]any, n)
	for try := 0; ; try++ {
		done := 0
		for _, x := range o.must(200, "GET", "/v1/voice/commands?limit=50", nil)["commands"].([]any) {
			c := x.(map[string]any)
			if c["id"] != v["id"] && c["part_of"] != v["id"] {
				continue
			}
			out[int(c["part"].(float64))-1] = c
			if c["state"] != "heard" && c["state"] != "received" {
				done++
			}
		}
		if done == n {
			return out
		}
		if try > 200 {
			t.Fatalf("not all read: %v", out)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// A note, or something to do, said beside something done is a thing of its
// own; and after ten things the rest is asked for again, not muddled.
func TestVoicePartsApart(t *testing.T) {
	g := saidRig(t, "ada@vtruth2.test")
	for _, x := range []struct {
		say    string
		states []string
	}{
		{"note the generator needs oil. sold 2 bags of rice, 90,000", []string{"note", "recorded"}},
		{"note the generator needs oil, the big one, and call Musa", []string{"note"}},
		{"spent 2,000 on fuel. note, the freezer man is coming tomorrow", []string{"recorded", "note"}},
		{"Spent 1,500 on ice. Call the fridge man on Friday.", []string{"recorded", "note"}},
		{"Spent 1,500 on ice. The fridge man is coming on Friday.", []string{"recorded"}},
	} {
		parts := saidParts(t, g.owner, g.say(t, g.owner, x.say))
		var got []string
		for _, p := range parts {
			got = append(got, p["state"].(string))
			if p["state"] == "recorded" && strings.Contains(p["line"].(string), "Kept under") {
				t.Errorf("%q: under another day: %v", x.say, p["line"])
			}
		}
		if !slices.Equal(got, x.states) {
			t.Errorf("%q: %v, want %v: %v", x.say, got, x.states, parts)
		}
	}
	var many []string
	for n := 1; n <= 12; n++ {
		many = append(many, fmt.Sprintf("sold %d mudu of garri", n+1))
	}
	before := g.count(t, `SELECT count(*) FROM stock_sales`)
	parts := saidParts(t, g.owner, g.say(t, g.owner, strings.Join(many, ", ")))
	last := parts[len(parts)-1]
	if len(parts) != 11 || last["state"] != "unsorted" || !strings.Contains(last["question"].(string), "only the first 10") || last["words"] != "sold 12 mudu of garri, sold 13 mudu of garri" {
		t.Fatalf("twelve things: %d, %v", len(parts), last)
	}
	if n := g.count(t, `SELECT count(*) FROM stock_sales`) - before; n != 10 {
		t.Fatalf("sales of the first ten: %d: %v", n, parts)
	}
}

// What was bought names no supplier unless one was said: "ice" is not in
// "Bayo Rice Mills", nor is the rice bought a payment to them.
func TestVoiceBoughtNamesNoOne(t *testing.T) {
	g := saidShop(t, "ada@vtruth3.test")
	sup := g.owner.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Bayo Rice Mills", "phone": "0803 123 4777"})
	supplied(t, g.owner, sup["supplier"].(map[string]any)["id"].(string), "Indomie", 10, 400000)
	g.wants(t, []saidWants{
		{"I bought ice 1,500", "recorded", "money.spent", []string{"₦1,500 out, Ice"}},
		{"spent 1,500 on rice", "recorded", "money.spent", []string{"₦1,500 out, Rice"}},
		{"spent 1,500 on ice at Bayo", "waiting", "buying.pay", []string{"Paid Bayo Rice Mills ₦1,500"}},
	})
}

// chatSays is a person's WhatsApp chat: voice notes put in words, and
// typed ones. Each gives what Taskiem said back, once read.
type chatSays struct {
	*voiceRig
	t   *testing.T
	num string
	n   int
}

func newChatSays(t *testing.T, email, num string) *chatSays {
	t.Helper()
	x := &chatSays{t: t, voiceRig: newVoiceRig(t, "Ada's Kitchen", email), num: num}
	x.w.bind(t, x.owner, num)
	x.owner.must(200, "PUT", "/v1/languages", map[string]any{"voice_notes": true})
	return x
}

// voice says it in a voice note.
func (x *chatSays) voice(said string) whatsapptest.Sent {
	x.t.Helper()
	x.n++
	data := voice.TestOgg(2, 60+x.n)
	x.mu.Lock()
	x.words[string(data)] = said
	x.mu.Unlock()
	id := fmt.Sprintf("m-says-%d", x.n)
	x.w.graph.AddMedia(id, "audio/ogg; codecs=opus", data, 0)
	before := len(x.w.graph.Sent(x.num))
	x.w.send(x.t, x.num, whatsapptest.Audio(id, "audio/ogg; codecs=opus", true))
	for range 200 {
		if got := x.w.graph.Sent(x.num); len(got) > before {
			time.Sleep(60 * time.Millisecond) // its question's message kept
			return got[before]
		}
		time.Sleep(25 * time.Millisecond)
	}
	x.t.Fatalf("%q: nothing said back", said)
	return whatsapptest.Sent{}
}

func (x *chatSays) types(words string) string {
	x.t.Helper()
	var out []string
	for _, m := range x.w.send(x.t, x.num, whatsapptest.Text(words)) {
		out = append(out, m.Text)
	}
	return strings.Join(out, "\n")
}

func (x *chatSays) taps(m whatsapptest.Sent, title string) string {
	x.t.Helper()
	for _, b := range m.Buttons {
		if b.Title == title {
			out := x.w.send(x.t, x.num, whatsapptest.ButtonReply(b.ID, b.Title))
			return out[len(out)-1].Text
		}
	}
	x.t.Fatalf("no button %q: %+v", title, m)
	return ""
}

func (x *chatSays) state() string {
	x.t.Helper()
	var st string
	if err := x.w.env.DB.Admin.QueryRow(context.Background(), `SELECT state FROM voice_commands ORDER BY said_at DESC LIMIT 1`).Scan(&st); err != nil {
		x.t.Fatal(err)
	}
	return st
}

// In a chat, the next words after a voice note's question are its answer,
// typed or said, with nothing quoted; a command, thanks, or words after
// Taskiem said something else are not. Undo says it was undone, and Send
// says whom to and how much.
func TestVoiceChatNextWords(t *testing.T) {
	x := newChatSays(t, "ada@vtruth4.test", "+2348010000177")
	x.voice("spent on diesel")
	if out := x.types("thanks"); x.state() != "unsorted" {
		t.Fatalf("thanks answered it: %s", out)
	}
	if out := x.types("5k"); x.state() != "unsorted" {
		t.Fatalf("answered after something else was said: %s", out)
	}
	x.voice("spent on gas")
	if out := x.types("sales today"); x.state() != "unsorted" {
		t.Fatalf("a command answered it: %s", out)
	}
	m := x.voice("spent on gas")
	if out := x.types("3,000"); x.state() != "recorded" || !strings.Contains(out, "₦3,000") {
		t.Fatalf("answered: %s %s after %q", x.state(), out, m.Text)
	}
	x.voice("spent 2,500,000 on a generator")
	if out := x.types("yes"); x.state() != "recorded" || !strings.Contains(out, "₦2,500,000") {
		t.Fatalf("yes: %s %s", x.state(), out)
	}
	x.voice("spent 2,600,000 on a generator")
	if out := x.types("no"); x.state() != "nothing" {
		t.Fatalf("no: %s %s", x.state(), out)
	}
	x.voice("spent on soap")
	if m := x.voice("2k"); !strings.Contains(m.Text, "₦2,000") {
		t.Fatalf("said: %s", m.Text)
	}
	m = x.voice("spent 1,000 on soap")
	if out := x.taps(m, "Undo"); !strings.Contains(out, "Undone: ₦1,000 out") || strings.Contains(out, "Recorded") {
		t.Fatalf("undo: %s", out)
	}
	inv := x.owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Bisi", "phone": "08031234567"}, "lines": []map[string]any{{"description": "Cake", "quantity": 1, "unit_kobo": 500000}}}, "Idempotency-Key", "truth4")
	x.owner.must(200, "POST", "/v1/invoices/"+inv["id"].(string)+"/send", nil)
	if m = x.voice("send Bisi what she owes"); !strings.Contains(m.Text, "Bisi") || !strings.Contains(m.Text, "₦5,000") || strings.Contains(m.Text, "Reply") {
		t.Fatalf("send: %s", m.Text)
	}
}

// The same sale said twice within a minute says so, whatever its
// reference; and one undone says it was.
func TestVoiceSaleSaidTwice(t *testing.T) {
	g := saidRig(t, "ada@vtruth5.test")
	if v := g.say(t, g.owner, "sold 2 bags of rice for 90,000 cash"); v["twice"] != false {
		t.Fatalf("first: %v", v)
	}
	v := g.say(t, g.owner, "sold 2 bags of rice for 90,000 cash")
	if v["twice"] != true {
		t.Fatalf("second: %v", v)
	}
	if v := g.say(t, g.owner, "sold 1 bag of rice for 45,000 cash"); v["twice"] != false {
		t.Fatalf("another: %v", v)
	}
	got := g.owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/undo", nil)
	if got["line"] != "Undone: 2 bags Rice, ₦90,000 in cash." {
		t.Fatalf("undone: %v", got["line"])
	}
}

// A new customer's first debt is finished on the buttons: Someone new,
// then how long they have to pay, never asked who they are again.
func TestVoiceFirstDebtOfNew(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vtruth6.test")
	v := g.say(t, g.owner, "Chidi Okafor owes 20,000")
	if v["state"] != "unsorted" {
		t.Fatalf("who: %v", v)
	}
	v = g.answer(t, v, tapFor(t, v, "Someone new"))
	if v["state"] != "unsorted" || strings.Contains(v["question"].(string), "Who is") {
		t.Fatalf("how long: %v", v)
	}
	for _, c := range v["choices"].([]any) {
		if x := c.(map[string]any); strings.Contains(x["label"].(string), "14") {
			v = g.answer(t, v, x["value"].(string))
			break
		}
	}
	if v["state"] != "recorded" || !strings.Contains(v["line"].(string), "Chidi Okafor") || g.count(t, `SELECT count(*) FROM customer_invoices`) != 1 {
		t.Fatalf("recorded: %v", v)
	}
}

// What a role may not do is told at once, with nobody asked who or how
// much, no note, and no name of a right.
func TestVoiceRoleCannot(t *testing.T) {
	g := saidShop(t, "ada@vtruth7.test")
	cashier, viewer := g.staffNamed(t, "tunde", "Tunde Bello", "cashier"), g.staffNamed(t, "kemi", "Kemi Ojo", "viewer")
	before := g.books(t)
	for _, x := range []struct {
		who       *client
		say, cant string
	}{
		{cashier, "Bisi paid me 5,000", "record a customer's payment"},
		{cashier, "send Kemi an invoice for 5,000", "make invoices"},
		{cashier, "invoice Kemi 5,000 for cake", "make invoices"},
		{cashier, "Bisi owes me 3,000", "record what someone owes"},
		{cashier, "sold 1 bag of rice to Bisi on credit", "record a sale on credit"},
		{cashier, "sold 1 bag of rice on credit", "record a sale on credit"},
		{cashier, "send Bisi what she owes", "send customers what they owe"},
		{cashier, "I bought fuel 5k", "record money spent"},
		{cashier, "paid 5,000 for transport", "record money spent"},
		{viewer, "sold 1 bag of rice 45,000", "record sales"},
		{viewer, "add 5 bags of rice", "change the stock"},
	} {
		v := g.say(t, x.who, x.say)
		if line, _ := v["line"].(string); v["state"] != "answered" || !strings.Contains(line, "Your role here can't "+x.cant+": ask ") || !strings.Contains(line, "Nothing was recorded") || strings.Contains(saidText(v), "manage") {
			t.Errorf("%q: %v %s", x.say, v["state"], saidText(v))
		}
	}
	if after := g.books(t); after != before {
		t.Fatalf("recorded: %s, was %s", after, before)
	}
	if v := g.say(t, viewer, "Bisi will owe me 5,000"); v["state"] != "note" {
		t.Errorf("a plan: %v", v)
	}
	if v := g.say(t, cashier, "sold 1 bag of rice 45,000"); v["state"] != "recorded" {
		t.Errorf("a cashier's sale: %v", v)
	}
}

// What could not be done is never "Answered" nor "Recorded": it still
// waits, and says why.
func TestVoiceNotDoneSaysSo(t *testing.T) {
	g := saidRig(t, "ada@vtruth8.test")
	g.owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Coke", "quantity": 40, "unit": "bottle", "price_kobo": 50000}, "Idempotency-Key", "coke")
	g.wants(t, []saidWants{
		{"add 5 cartons of Coke", "unsorted", "stock.add", []string{"How many bottles is 1 carton?"}},
		{"add 5 cartons of Coke at 6,000", "unsorted", "", []string{"How many bottles is 1 carton?"}},
	})
	w, ada, _, _, _ := linkedRider(t)
	rv := newRiderVoice(w)
	ref := w.submit(t, "none")
	v := ada.riderSay(t, rv, "", "accept order "+ref)
	if v["state"] != "waiting" {
		t.Fatalf("accept: %v", v)
	}
	if _, err := w.orders.Decide(context.Background(), w.biz, ref, "decline", "", "user:ada"); err != nil {
		t.Fatal(err)
	}
	got := ada.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": "yes"})
	if got["state"] != "unsorted" || !strings.Contains(got["question"].(string), ref) {
		t.Fatalf("declined meanwhile: %v", got)
	}
}

// "I don sell" is a sale, and a product called "Fried rice and turkey" is
// one thing.
func TestVoiceSoldAsCalled(t *testing.T) {
	g := saidRig(t, "ada@vtruth9.test")
	g.owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Fried rice and turkey", "quantity": 40, "unit": "plate", "price_kobo": 350000}, "Idempotency-Key", "frt")
	g.wants(t, []saidWants{
		{"abeg I don sell 3 garri 2,400", "recorded", "sales.sell", []string{"3 mudus Garri, ₦2,400"}},
		{"sold 2 fried rice and turkey 7,000", "recorded", "sales.sell", []string{": 2 plates Fried rice and turkey, ₦7,000"}},
		{"sold 2 plates of fried rice and turkey and 3 garri", "recorded", "sales.sell", []string{": 2 plates Fried rice and turkey, 3 mudus Garri, ₦9,400"}},
		{"we don start to sell zobo at 500", "waiting", "products.add", []string{"zobo"}},
	})
}

// oneOf is a command as c sees it in the list.
func oneOf(c *client, v map[string]any) map[string]any {
	return c.must(200, "GET", "/v1/voice/commands?ids="+v["id"].(string), nil)["commands"].([]any)[0].(map[string]any)
}

// Continue in chat is offered only where the chat can go on, and only to
// who said it.
func TestVoiceContinueWhereItGoesOn(t *testing.T) {
	g := saidRig(t, "ada@vtruth10.test")
	cont := func(v map[string]any) bool {
		return slices.ContainsFunc(anyList(v["choices"]), func(c any) bool { return c.(map[string]any)["value"] == "continue" })
	}
	v := g.say(t, g.owner, "sold 2 Mirinda")
	if v["state"] != "unsorted" || cont(v) {
		t.Fatalf("no price: %v", v)
	}
	tola := g.staffNamed(t, "tola@vtruth10.test", "Tola", "admin")
	v = g.say(t, tola, "invoice Kemi 5,000 for cake")
	if v["state"] != "unsorted" || !cont(v) {
		t.Fatalf("who said it: %v", v)
	}
	if v = oneOf(g.owner, v); cont(v) || v["question"] == nil {
		t.Fatalf("another's: %v", v)
	}
}

// An answer that holds no amount is not put with what was said, and
// "for" is said once.
func TestVoiceAnswerDoesNotStick(t *testing.T) {
	g := saidRig(t, "ada@vtruth11.test")
	v := g.say(t, g.owner, "sold 2 Mirinda")
	at := "/v1/voice/commands/" + v["id"].(string)
	g.owner.must(400, "POST", at+"/answer", map[string]any{"words": "how much"})
	if now := oneOf(g.owner, v); now["state"] != "unsorted" || now["words"] != v["words"] || now["question"] != v["question"] {
		t.Fatalf("changed by it: %v", now)
	}
	got := g.owner.must(200, "POST", at+"/answer", map[string]any{"words": "one thousand naira"})
	if q := saidText(got); !strings.Contains(q, "₦1,000") || strings.Contains(q, "how much") {
		t.Fatalf("then answered: %v", got)
	}
	v = g.say(t, g.owner, "paid 1,500 for transport")
	if v["state"] != "waiting" || v["question"] != "₦1,500 for transport: is that right?" {
		t.Fatalf("transport: %v", v)
	}
}

// leftOf is how many of a thing the stock says there are.
func leftOf(t *testing.T, c *client, name string) float64 {
	t.Helper()
	for _, x := range c.must(200, "GET", "/v1/stock", nil)["items"].([]any) {
		if it := x.(map[string]any); it["name"] == name {
			return it["stock"].(float64)
		}
	}
	t.Fatalf("no %s", name)
	return 0
}

// "4 crates" of a thing kept in bottles is asked about, typed or said, and
// never counted as 4; once the size is told it is converted.
func TestVoicePackWordCounts(t *testing.T) {
	g := saidRig(t, "ada@vtruth11.test")
	g.owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Coke", "quantity": 40, "unit": "bottle", "price_kobo": 50000}, "Idempotency-Key", "coke")
	how := "How many bottles is 1 crate?"
	g.wants(t, []saidWants{
		{"counted 4 crates of coke", "unsorted", "stock.count", []string{how}},
		{"we have 3 crates of coke left", "unsorted", "stock.count", []string{how}},
		{"coke is 5 crates now", "unsorted", "stock.count", []string{how}},
		{"coke don finish, only one crate remain", "unsorted", "stock.count", []string{how}},
		{"2 crates of coke spoilt", "unsorted", "stock.adjust", []string{how}},
		{"used 2 crates of coke", "unsorted", "stock.adjust", []string{how}},
	})
	if v := g.say(t, g.owner, "remove 2 crates of coke"); v["state"] != "unsorted" {
		t.Errorf("remove: %v", v)
	}
	for _, typed := range []string{"count 4 crates of coke", "count coke 4 crates"} {
		if s := taskiemSays(t, g.owner, typed); !strings.Contains(s, how) {
			t.Errorf("%q: %s", typed, s)
		}
	}
	if n := leftOf(t, g.owner, "Coke"); n != 40 {
		t.Fatalf("Coke is %v, was 40", n)
	}
	taskiemSays(t, g.owner, "1 crate of coke is 24 bottles")
	if s := taskiemSays(t, g.owner, "counted 2 crates of coke"); !strings.Contains(s, "48 bottles") || !strings.Contains(s, "2 crates = 48 bottles") {
		t.Fatalf("converted: %s", s)
	}
	// Its own unit, as ever.
	g.wants(t, []saidWants{{"counted 30 bottles of coke", "recorded", "stock.count", []string{"30 bottles"}}})
	if n := leftOf(t, g.owner, "Coke"); n != 30 {
		t.Fatalf("Coke is %v, want 30", n)
	}
}

// A sale of a thing in the stock that is not sold as a product is recorded,
// and says its stock was not lowered and what to say for that; by voice
// nothing to type is given.
func TestVoiceSaleStockNotLowered(t *testing.T) {
	g := saidRig(t, "ada@vtruth12.test")
	g.owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Fanta", "quantity": 40, "unit": "bottle", "material": true}, "Idempotency-Key", "fanta")
	for _, x := range []struct{ say, off string }{
		{"sold 2 cartons of Fanta for 12,000", "used 2 cartons of Fanta"},
		{"sold 2 Fanta for 1,200", "used 2 Fanta"},
	} {
		v := g.say(t, g.owner, x.say)
		if s := saidText(v); v["state"] != "recorded" || !strings.Contains(s, "Your stock of Fanta was not lowered") || !strings.Contains(s, x.off) || strings.Contains(s, "add product") {
			t.Errorf("%q: %v %s", x.say, v["state"], s)
		}
	}
	if n := leftOf(t, g.owner, "Fanta"); n != 40 {
		t.Fatalf("Fanta is %v, was 40", n)
	}
	// What it says to say works, and asks what a carton holds.
	g.wants(t, []saidWants{
		{"used 2 cartons of Fanta", "unsorted", "stock.adjust", []string{"How many bottles is 1 carton?"}},
		{"used 2 Fanta", "recorded", "stock.adjust", []string{"38 bottles"}},
	})
	// Not in the stock at all: no stock is spoken of, nor words to type.
	if v := g.say(t, g.owner, "sold 2 zobo for 1,000"); v["state"] != "recorded" || strings.Contains(saidText(v), "add product") || strings.Contains(saidText(v), "lowered") {
		t.Errorf("zobo: %v", v)
	}
	// Typed, the same line is there with how to add it.
	taskiemSays(t, g.owner, "sold 2 Fanta for 1200")
	if s := taskiemSays(t, g.owner, "yes"); !strings.Contains(s, "was not lowered") || !strings.Contains(s, "add product") {
		t.Errorf("typed: %s", s)
	}
}

// A sale said after a note with only a comma between is not lost in it:
// recorded after something to do, asked about when it may be the note's.
func TestVoiceNoteCommaSale(t *testing.T) {
	g := saidRig(t, "ada@vtruth13.test")
	for _, x := range []struct{ say, state string }{
		{"note buy oil, sold 2 rice 90,000", "recorded"},
		{"note the driver came, sold 2 garri 1600", "waiting"},
	} {
		parts := saidParts(t, g.owner, g.say(t, g.owner, x.say))
		if len(parts) != 2 || parts[0]["state"] != "note" || parts[1]["state"] != x.state || parts[1]["action"] != "sales.sell" {
			t.Errorf("%q: %v", x.say, parts)
		}
	}
	for _, say := range []string{"note buy oil, rice and 3 beans", "note that Musa sold 2 rice 7000"} {
		if v := g.say(t, g.owner, say); v["state"] != "note" || v["parts"] != 1.0 {
			t.Errorf("%q: %v", say, v)
		}
	}
}

// An order not accepted yet is given to no rider: said at once, in whole
// words, typed or said, by its number or by whose it is.
func TestVoiceOfferNotAccepted(t *testing.T) {
	w, ada, _, _, _ := linkedRider(t)
	rv := newRiderVoice(w)
	ref := w.submit(t, "none")
	want := "Accept order " + ref + " first"
	for _, say := range []string{"order " + ref + " to Musa", "give Bola's order to Musa", "give order " + ref + " to Musa"} {
		v := ada.riderSay(t, rv, "", say)
		if v["state"] != "unsorted" || !strings.Contains(saidText(v), want) {
			t.Errorf("%q: %v %s", say, v["state"], saidText(v))
		}
	}
	if s := taskiemSays(t, ada, "order "+ref+" to Musa"); !strings.Contains(s, want) {
		t.Errorf("typed: %s", s)
	}
	if n := countOf(t, w, `SELECT count(*) FROM deliveries`); n != 0 {
		t.Fatalf("offered: %d", n)
	}
}
