package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/orders/read"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// customerVoiceWorld is a business with its own WhatsApp number, a
// catalogue, kept files and voice notes on, its customers' voice notes
// heard as the fake says, by the note's media id.
type customerVoiceWorld struct {
	*waTablesWorld
	owner, cashier *client
	biz            uuid.UUID
	heard          map[int]string // seconds of the note → its words
}

func newCustomerVoiceWorld(t *testing.T) *customerVoiceWorld {
	t.Helper()
	w := newWATablesWorld(t)
	w.srv.PublicHosts = []string{shopDomain}
	w.graph.AddNumber(pnA, tokA, "+234 800 000 0001")
	owner := w.tenant(t, "Mama Put Kitchen", "owner@mamaput.test")
	tenant := uuid.MustParse(owner.must(200, "GET", "/v1/me", nil)["tenant_id"].(string))
	verifyPhone(t, w.world, owner, "phone", "business")
	owner.must(200, "PUT", "/v1/whatsapp/number", map[string]any{"phone_number_id": pnA, "waba_id": "300000000000001", "access_token": tokA, "own_app": false})
	cashier := w.member(t, owner, "cashier@mamaput.test", "cashier")
	w.srv.Orders = &storefront.Orders{Pool: w.env.DB.App, Vault: w.env.Vault, PreviewDomain: shopDomain,
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}}
	w.srv.Orders.ChatNotify = w.srv.ChatNotify
	w.srv.OrderReadInline = true
	w.srv.Media = newProjectStorage(t).service()
	w.srv.Media.Scanner = chatScanner{}
	owner.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "mama-put", "draft": map[string]any{"name": "Mama Put Kitchen"}})
	table := owner.must(201, "POST", "/v1/storefront/catalogue/make", map[string]any{"kind": "products"})["table_id"].(string)
	for _, it := range []map[string]any{{"name": "Jollof rice plate", "price": 4500, "available": true}, {"name": "Chapman", "price": 1500, "available": true}} {
		owner.must(201, "POST", "/v1/tables/"+table+"/rows", map[string]any{"row": it})
	}
	owner.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)
	owner.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	// The model reads an order as the fake says.
	w.srv.AI = &api.AISettings{Provider: &ai.Fake{Respond: func(r ai.Request) (*ai.Response, error) {
		if strings.HasSuffix(r.Messages[len(r.Messages)-1].Text, "2 chapman please") {
			raw, _ := json.Marshal(read.Said{Orderable: true, Lines: []read.SaidLine{{Words: "2 chapman", Item: "Chapman", Quantity: 2}}, Fulfilment: "pickup"})
			return &ai.Response{JSON: raw}, nil
		}
		return &ai.Response{JSON: json.RawMessage(`{"orderable":false,"lines":[],"fulfilment":"","address":"","when":"","note":"","answers":[]}`)}, nil
	}}}
	cv := &customerVoiceWorld{waTablesWorld: w, owner: owner, cashier: cashier, biz: tenant, heard: map[int]string{}}
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		d, _ := voice.Duration(a.Data, a.MimeType)
		return voice.Transcript{Text: cv.heard[int(d.Round(time.Second)/time.Second)]}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}, Retention: time.Hour}
	owner.must(200, "PUT", "/v1/languages", map[string]any{"languages": []string{}, "voice_notes": true})
	return cv
}

// note sends a customer's voice note of seconds, heard as words: what
// WhatsApp was sent back.
func (w *customerVoiceWorld) note(t *testing.T, from string, seconds int, words string) []whatsapptest.Sent {
	t.Helper()
	w.heard[seconds] = words
	id := "vn-" + uuid.NewString()
	w.graph.AddMedia(id, "audio/ogg; codecs=opus", voice.TestOgg(seconds, 100), 0)
	return w.sendTo(t, "/channels/whatsapp", pnA, waSecret, from, whatsapptest.Audio(id, "audio/ogg; codecs=opus", true))
}

// last is the thread's last message from the customer.
func (w *customerVoiceWorld) last(t *testing.T, c *client, chat string) map[string]any {
	t.Helper()
	msgs := c.must(200, "GET", "/v1/customer-chats/"+chat+"/messages", nil)["messages"].([]any)
	for i := len(msgs) - 1; i >= 0; i-- {
		if m := msgs[i].(map[string]any); m["mine"] != true {
			return m
		}
	}
	t.Fatalf("no message from the customer: %s", toJSON(msgs))
	return nil
}

// Customers' voice notes (docs/spec/voice.md D24, §36): kept to play for
// the business's customers' keeping time, put in words, the notice said
// once; their own questions answered at once from their own records
// only; an order in their words a card staff make with a tap; over the
// month's voice, kept and not put in words; deleted on asking.
func TestCustomerVoiceNotes(t *testing.T) {
	ctx := context.Background()
	w := newCustomerVoiceWorld(t)
	owner, cashier := w.owner, w.cashier
	other := w.tenant(t, "Other Shop", "owner@other.test")
	const customer = "+2348031112222"

	// The settings: answered at once, kept 30 days, unless chosen.
	if s := owner.must(200, "GET", "/v1/voice/settings", nil)["customers"].(map[string]any); s["answer_at_once"] != true || s["keep_days"] != float64(30) {
		t.Fatalf("customers' settings: %v", s)
	}
	owner.must(400, "PUT", "/v1/voice/settings", map[string]any{"customers": map[string]any{"keep_days": 45}})

	// An order in their words: kept, put in words, the notice said once, and
	// nothing else said; a card for staff.
	got := w.note(t, customer, 4, "2 chapman please")
	if len(got) != 1 || !strings.Contains(got[0].Text, "Voice notes you send are kept 30 days so Mama Put Kitchen can play them back.") {
		t.Fatalf("the notice: %+v", got)
	}
	chat := cashier.must(200, "GET", "/v1/customer-chats", nil)["chats"].([]any)[0].(map[string]any)["id"].(string)
	if c := cashier.must(200, "GET", "/v1/customer-chats/"+chat, nil); c["voice_notice_at"] == nil {
		t.Fatalf("the notice is not marked: %v", c)
	}
	m := w.last(t, cashier, chat)
	v := m["voice"].(map[string]any)
	if m["body"] != "Voice note: 2 chapman please" || v["words"] != "2 chapman please" || v["playable"] != true || v["kept_until"] == nil ||
		v["seconds"] != float64(4) || v["state"] != "to_business" || v["answered"] != "" {
		t.Fatalf("the voice note: %s", toJSON(m))
	}
	until, _ := time.Parse(time.RFC3339Nano, v["kept_until"].(string))
	if d := time.Until(until); d < 29*24*time.Hour || d > 31*24*time.Hour {
		t.Fatalf("kept until %v", until)
	}
	so, ok := m["suggested_order"].(map[string]any)
	if !ok || so["total_kobo"] != float64(300000) || so["ready"] != true || so["version"] != float64(1) {
		t.Fatalf("the order in their words: %s", toJSON(m))
	}
	if l := so["lines"].([]any)[0].(map[string]any); l["name"] != "Chapman" || l["qty"] != float64(2) || l["price_kobo"] != float64(150000) || l["product_id"] == "" {
		t.Fatalf("its line: %v", l)
	}
	msg := m["id"].(string)

	// Played by staff of the business; not by another business.
	code, hdr, body := cashier.rawGet(t, "/v1/customer-chats/"+chat+"/messages/"+msg+"/voice")
	if code != 200 || !strings.HasPrefix(hdr.Get("Content-Type"), "audio/") || len(body) == 0 {
		t.Fatalf("play: %d %v", code, hdr)
	}
	other.must(404, "GET", "/v1/customer-chats/"+chat+"/messages/"+msg+"/voice", nil)
	other.must(404, "POST", "/v1/customer-chats/"+chat+"/messages/"+msg+"/make_order", nil)

	// A second voice note: no second notice.
	if got := w.note(t, customer, 5, "thank you"); len(got) != 0 {
		t.Fatalf("a second notice: %+v", got)
	}
	if m := w.last(t, cashier, chat); m["voice"].(map[string]any)["state"] != "to_business" || m["suggested_order"] != nil {
		t.Fatalf("thank you: %s", toJSON(m))
	}

	// Make the order: at the version shown (a changed draft is not made),
	// through Confirm; once.
	if e := cashier.must(409, "POST", "/v1/customer-chats/"+chat+"/messages/"+msg+"/make_order", map[string]any{"version": 7}); e["error"] != "draft_changed" || e["message"] == "" {
		t.Fatalf("a changed draft: %v", e)
	}
	made := cashier.must(200, "POST", "/v1/customer-chats/"+chat+"/messages/"+msg+"/make_order", map[string]any{"version": so["version"]})
	ref, _ := made["order"].(map[string]any)["reference"].(string)
	if ref == "" || made["order"].(map[string]any)["status"] != "confirmed" {
		t.Fatalf("made: %s", toJSON(made))
	}
	if again := cashier.must(200, "POST", "/v1/customer-chats/"+chat+"/messages/"+msg+"/make_order", nil); again["order"].(map[string]any)["reference"] != ref {
		t.Fatalf("made again: %s", toJSON(again))
	}
	msgs := cashier.must(200, "GET", "/v1/customer-chats/"+chat+"/messages", nil)["messages"].([]any)
	for _, x := range msgs {
		if x := x.(map[string]any); x["id"] == msg && x["suggested_order"].(map[string]any)["made"].(map[string]any)["reference"] != ref {
			t.Fatalf("made on the card: %s", toJSON(x))
		}
	}
	cashier.must(404, "POST", "/v1/customer-chats/"+chat+"/messages/"+uuid.NewString()+"/make_order", nil)

	// Their own question, answered at once from their own order.
	before := len(w.graph.Sent(customer))
	got = w.note(t, customer, 6, "Is my order ready?")
	if len(got) != 1 || !strings.Contains(got[0].Text, "Your order "+ref+" with Mama Put Kitchen") || !strings.Contains(got[0].Text, "Total ₦3,000") {
		t.Fatalf("answered: %+v", w.graph.Sent(customer)[before:])
	}
	if m := w.last(t, cashier, chat); m["voice"].(map[string]any)["state"] != "answered" || !strings.Contains(m["voice"].(map[string]any)["answered"].(string), ref) {
		t.Fatalf("answered on the message: %s", toJSON(m))
	}
	// In Pidgin, what they owe: no invoice, and the order not paid yet.
	if got := w.note(t, customer, 7, "how much I owe una?"); len(got) != 1 || strings.Contains(got[0].Text, "You no owe") || !strings.Contains(got[0].Text, "Order "+ref+": ₦3,000 never pay.") {
		t.Fatalf("owe: %+v", got)
	}
	// Done with no payment recorded: not told nothing, nor that they owe.
	set := func(q string) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET `+q+` WHERE reference = $1`, ref); err != nil {
			t.Fatal(err)
		}
	}
	set(`status = 'completed'`)
	if got := w.note(t, customer, 8, "how much do I owe you?"); len(got) != 0 {
		t.Fatalf("owe, done and not paid: %+v", got)
	}
	// Paid: nothing.
	set(`paid_kobo = due_kobo, paid_at = now()`)
	if got := w.note(t, customer, 9, "how much do I owe you?"); len(got) != 1 || !strings.Contains(got[0].Text, "You owe Mama Put Kitchen nothing now.") {
		t.Fatalf("owe, paid: %+v", got)
	}
	set(`status = 'accepted', paid_kobo = 0, paid_at = NULL`)
	// Typed, the same.
	if got := w.sendTo(t, "/channels/whatsapp", pnA, waSecret, customer, whatsapptest.Text("where is my order")); len(got) != 1 || !strings.Contains(got[0].Text, ref) {
		t.Fatalf("typed: %+v", got)
	}
	if m := w.last(t, cashier, chat); m["voice"] != nil || !strings.Contains(m["answered"].(string), ref) {
		t.Fatalf("typed, answered: %s", toJSON(m))
	}

	// Another customer asking about "my order" never hears theirs.
	const stranger = "+2348039990000"
	if got := w.note(t, stranger, 8, "where is my order?"); len(got) != 1 || strings.Contains(got[0].Text, ref) || !strings.Contains(got[0].Text, "kept 30 days") {
		t.Fatalf("another customer: %+v", got)
	}

	// Words that ask and also order: the order read first, a card for
	// staff, and not answered.
	if got := w.sendTo(t, "/channels/whatsapp", pnA, waSecret, customer, whatsapptest.Text("Is my order ready? 2 chapman please")); len(got) != 0 {
		t.Fatalf("answered an order: %+v", got)
	}
	if m := w.last(t, cashier, chat); m["suggested_order"] == nil || m["answered"] != nil && m["answered"] != "" {
		t.Fatalf("an order with a question: %s", toJSON(m))
	}

	// Answering off: it comes to the business.
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"customers": map[string]any{"answer_at_once": false}})
	if got := w.note(t, customer, 9, "is my order ready"); len(got) != 0 {
		t.Fatalf("answered with answering off: %+v", got)
	}
	if m := w.last(t, cashier, chat); m["voice"].(map[string]any)["state"] != "to_business" {
		t.Fatalf("off: %s", toJSON(m))
	}
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"customers": map[string]any{"answer_at_once": true}})

	// Counted in the month.
	var heard int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM voice_answers_heard WHERE tenant_id = $1 AND user_id IS NULL`, w.biz).Scan(&heard); err != nil || heard < 6 {
		t.Fatalf("counted: %d %v", heard, err)
	}
	// Over a minute long: kept, not put in words, and says that is why.
	if got := w.note(t, customer, 75, "a long one"); len(got) != 1 || !strings.Contains(got[0].Text, "over a minute long, so it was not put in words. Mama Put Kitchen can play it.") {
		t.Fatalf("one too long: %+v", got)
	}
	if v := w.last(t, cashier, chat)["voice"].(map[string]any); v["state"] != "to_business" && v["state"] != "not_worded" || v["too_long"] != true {
		t.Fatalf("too long: %s", toJSON(v))
	}
	// The customer is asked once, not each time.
	if got := w.note(t, customer, 80, "another long one"); len(got) != 0 {
		t.Fatalf("asked to say it shorter twice: %+v", got)
	}
	// The speech service failed: it comes to the business to be played,
	// never said to have nothing in it.
	was := w.srv.Voice.Provider
	w.srv.Voice.Provider = &voice.Fake{Respond: func(voice.Audio) (voice.Transcript, error) { return voice.Transcript{}, errors.New("no answer") }}
	if got := w.note(t, customer, 13, "is my order ready"); len(got) != 0 {
		t.Fatalf("not put in words, answered: %+v", got)
	}
	if v := w.last(t, cashier, chat)["voice"].(map[string]any); v["state"] != "to_business" || v["words"] != "" || v["playable"] != true || v["too_long"] == true {
		t.Fatalf("not put in words: %s", toJSON(v))
	}
	w.srv.Voice.Provider = was
	// Voice off: it reaches the business as a message, and the customer is
	// asked to type it, once.
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"on": false})
	if got := w.note(t, customer, 11, "is my order ready"); len(got) != 1 || !strings.Contains(got[0].Text, "Mama Put Kitchen can't play voice notes here. Please type your message.") {
		t.Fatalf("voice off: %+v", got)
	}
	found := false
	for _, x := range cashier.must(200, "GET", "/v1/customer-chats/"+chat+"/messages", nil)["messages"].([]any) {
		found = found || strings.Contains(toJSON(x), "Sent a voice note.")
	}
	if !found {
		t.Fatal("the business is not told a voice note was sent")
	}
	if got := w.note(t, customer, 12, "is my order ready"); len(got) != 0 {
		t.Fatalf("asked to type it twice: %+v", got)
	}
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"on": true})
	// Over the month's minutes: kept, not put in words.
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO voice_answers_heard (tenant_id, seconds) SELECT $1, 600 FROM generate_series(1, 2000)`, w.biz); err != nil {
		t.Fatal(err)
	}
	if got := w.note(t, customer, 10, "is my order ready"); len(got) != 0 {
		t.Fatalf("answered over the month: %+v", got)
	}
	m = w.last(t, cashier, chat)
	if v := m["voice"].(map[string]any); v["state"] != "not_worded" || v["words"] != "" || v["playable"] != true || m["body"] == "Voice note: is my order ready" {
		t.Fatalf("over: %s", toJSON(m))
	}

	// DELETE from the customer on WhatsApp: their latest kept voice note's
	// recording goes, the words stay, the thread says who deleted it.
	got = w.sendTo(t, "/channels/whatsapp", pnA, waSecret, customer, whatsapptest.Text("DELETE"))
	if len(got) != 1 || !strings.HasPrefix(got[0].Text, "Deleted: your voice note of ") || !strings.HasSuffix(got[0].Text, " is gone. Its words stay as a message.") {
		t.Fatalf("DELETE: %+v", got)
	}
	if m := w.last(t, cashier, chat); m["voice"].(map[string]any)["deleted_by"] != "customer" || m["voice"].(map[string]any)["playable"] != false || m["voice"].(map[string]any)["kept_until"] != nil {
		t.Fatalf("deleted by the customer: %s", toJSON(m))
	}
	// Someone with no kept voice note: DELETE is a message as any other.
	if got := w.sendTo(t, "/channels/whatsapp", pnA, waSecret, "+2348039990001", whatsapptest.Text("DELETE")); len(got) != 0 {
		t.Fatalf("DELETE with nothing kept: %+v", got)
	}

	// Deleted when they ask: the words stay, the recording goes.
	cashier.must(204, "DELETE", "/v1/customer-chats/"+chat+"/messages/"+msg+"/voice", nil)
	cashier.must(404, "DELETE", "/v1/customer-chats/"+chat+"/messages/"+msg+"/voice", nil)
	if code, _, _ := cashier.rawGet(t, "/v1/customer-chats/"+chat+"/messages/"+msg+"/voice"); code != 410 {
		t.Fatalf("played after deleting: %d", code)
	}
	for _, x := range cashier.must(200, "GET", "/v1/customer-chats/"+chat+"/messages", nil)["messages"].([]any) {
		if x := x.(map[string]any); x["id"] == msg {
			if v := x["voice"].(map[string]any); v["playable"] != false || v["kept_until"] != nil || v["words"] != "2 chapman please" || v["deleted_by"] != "staff" {
				t.Fatalf("deleted: %s", toJSON(x))
			}
		}
	}

	// Past its keeping time, the sweep deletes the rest.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE customer_said SET audio_until = now() - interval '1 minute' WHERE tenant_id = $1 AND audio_path IS NOT NULL`, w.biz); err != nil {
		t.Fatal(err)
	}
	if err := w.srv.WhatsAppTick(ctx); err != nil {
		t.Fatal(err)
	}
	var kept int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM customer_said WHERE tenant_id = $1 AND audio_path IS NOT NULL`, w.biz).Scan(&kept); err != nil || kept != 0 {
		t.Fatalf("kept after the sweep: %d %v", kept, err)
	}
}

// A voice note in the customer's own app (the customer door): the
// business's copy kept to play, their own copy theirs; the notice once;
// a question answered as a card; the quiet line when it comes to the
// business; deleted by the customer.
func TestCustomerVoiceInTheApp(t *testing.T) {
	ctx := context.Background()
	w := newDoorShopWorld(t)
	owner := w.owner
	heard := map[int]string{}
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		d, _ := voice.Duration(a.Data, a.MimeType)
		return voice.Transcript{Text: heard[int(d.Round(time.Second)/time.Second)]}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}, Retention: time.Hour}
	w.srv.OrderReadInline = true
	owner.must(200, "PUT", "/v1/languages", map[string]any{"languages": []string{}, "voice_notes": true})
	tolu, _ := w.personIn(t, "+2348031110001")
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})
	id := chat["id"].(string)
	if !strings.Contains(chat["notice"].(string), "Voice notes you send are kept 30 days so Mama's Kitchen can play them back.") {
		t.Fatalf("the start notice: %v", chat["notice"])
	}
	thread := owner.must(200, "GET", "/v1/customer-chats", nil)["chats"].([]any)[0].(map[string]any)["id"].(string)

	// Something for the business: the quiet line, the notice once.
	heard[3] = "Can I come at 5?"
	code, sent := tolu.postFile(t, "/v1/me/chats/"+id+"/files", "note.ogg", voice.TestOgg(3, 100), nil)
	if code != 201 {
		t.Fatalf("sent: %d %v", code, sent)
	}
	msg := sent["id"].(string)
	if c := tolu.must(200, "GET", "/v1/me/chats/"+id, nil); c["voice_notice"] != "Voice notes you send are kept 30 days so Mama's Kitchen can play them back." {
		t.Fatalf("the notice: %v", c["voice_notice"])
	}
	mine := tolu.must(200, "GET", "/v1/me/chats/"+id+"/messages", nil)["messages"].([]any)
	pv := mine[len(mine)-1].(map[string]any)["voice"].(map[string]any)
	if pv["words"] != "Can I come at 5?" || pv["state"] != "to_business" || pv["quiet"] != "Sent to Mama's Kitchen: they answer this one themselves." || pv["playable"] != true {
		t.Fatalf("their copy: %v", pv)
	}
	bm := owner.must(200, "GET", "/v1/customer-chats/"+thread+"/messages", nil)["messages"].([]any)
	if v := bm[len(bm)-1].(map[string]any)["voice"].(map[string]any); v["words"] != "Can I come at 5?" || v["playable"] != true {
		t.Fatalf("the business's copy: %v", v)
	}
	if code, _, _ := owner.rawGet(t, "/v1/customer-chats/"+thread+"/messages/"+msg+"/voice"); code != 200 {
		t.Fatalf("the business plays it: %d", code)
	}
	if code, _, _ := tolu.rawGet(t, "/v1/me/chats/"+id+"/messages/"+msg+"/voice"); code != 200 {
		t.Fatalf("they play it: %d", code)
	}
	// The business keeps customers' notes longer: not this one, whose
	// sender was told 30 days.
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"customers": map[string]any{"keep_days": 90}})
	mine = tolu.must(200, "GET", "/v1/me/chats/"+id+"/messages", nil)["messages"].([]any)
	until, _ := time.Parse(time.RFC3339Nano, mine[len(mine)-1].(map[string]any)["voice"].(map[string]any)["kept_until"].(string))
	if d := time.Until(until); d < 29*24*time.Hour || d > 31*24*time.Hour {
		t.Fatalf("kept longer than they were told: until %v", until)
	}
	// Told the new time with their next one.
	heard[2] = "thank you"
	if code, _ := tolu.postFile(t, "/v1/me/chats/"+id+"/files", "note.ogg", voice.TestOgg(2, 101), nil); code != 201 {
		t.Fatalf("sent: %d", code)
	}
	if v := tolu.must(200, "GET", "/v1/me/chats/"+id, nil); !strings.Contains(toJSON(v), "are kept 90 days") {
		t.Fatalf("not told the longer time: %s", toJSON(v))
	}

	// An order of theirs, asked about by voice: answered as a card.
	order := map[string]any{"lines": []any{map[string]any{"item_id": doorItem(t, owner, "Jollof rice"), "quantity": 2}}, "fulfilment": "pickup"}
	ref := tolu.must(201, "POST", "/v1/me/chats/"+id+"/orders", order, "Idempotency-Key", "o1")["order"].(map[string]any)["reference"].(string)
	if err := w.srv.Orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	heard[4] = "Is my order ready?"
	if code, _ := tolu.postFile(t, "/v1/me/chats/"+id+"/files", "note.ogg", voice.TestOgg(4, 100), nil); code != 201 {
		t.Fatalf("sent: %d", code)
	}
	mine = tolu.must(200, "GET", "/v1/me/chats/"+id+"/messages", nil)["messages"].([]any)
	ans := mine[len(mine)-1].(map[string]any)
	asked := mine[len(mine)-2].(map[string]any)["id"].(string)
	card, _ := ans["card"].(map[string]any)
	if ans["mine"] != false || card == nil || card["type"] != "answer" || card["reference"] != ref || !strings.HasPrefix(card["title"].(string), "Order "+ref) {
		t.Fatalf("the answer: %s", toJSON(ans))
	}
	if q := mine[len(mine)-2].(map[string]any)["voice"].(map[string]any); q["state"] != "answered" || q["quiet"] != nil {
		t.Fatalf("their question: %v", q)
	}

	// Deleted by them: both copies of the recording.
	tolu.must(204, "DELETE", "/v1/me/chats/"+id+"/messages/"+msg+"/voice", nil)
	if code, _, _ := owner.rawGet(t, "/v1/customer-chats/"+thread+"/messages/"+msg+"/voice"); code != 410 && code != 404 {
		t.Fatalf("the business plays a deleted one: %d", code)
	}
	if code, _, _ := tolu.rawGet(t, "/v1/me/chats/"+id+"/messages/"+msg+"/voice"); code != 404 {
		t.Fatalf("they play a deleted one: %d", code)
	}
	mine = tolu.must(200, "GET", "/v1/me/chats/"+id+"/messages", nil)["messages"].([]any)
	for _, x := range mine {
		if x := x.(map[string]any); x["id"] == msg {
			if v := x["voice"].(map[string]any); v["playable"] != false || v["kept_until"] != nil || v["deleted_by"] != "customer" {
				t.Fatalf("deleted: %v", v)
			}
		}
	}
	for _, x := range owner.must(200, "GET", "/v1/customer-chats/"+thread+"/messages", nil)["messages"].([]any) {
		if x := x.(map[string]any); x["id"] == msg && x["voice"].(map[string]any)["deleted_by"] != "customer" {
			t.Fatalf("the business's copy: %s", toJSON(x))
		}
	}
	// Another person cannot.
	ade, _ := w.personIn(t, "+2348031110002")
	ade.must(404, "DELETE", "/v1/me/chats/"+id+"/messages/"+msg+"/voice", nil)

	// Deleted by staff: their copy says so too.
	heard[5] = "See you soon"
	code, sent = tolu.postFile(t, "/v1/me/chats/"+id+"/files", "note.ogg", voice.TestOgg(5, 100), nil)
	if code != 201 {
		t.Fatalf("sent: %d %v", code, sent)
	}
	third := sent["id"].(string)
	owner.must(204, "DELETE", "/v1/customer-chats/"+thread+"/messages/"+third+"/voice", nil)
	for _, x := range tolu.must(200, "GET", "/v1/me/chats/"+id+"/messages", nil)["messages"].([]any) {
		if x := x.(map[string]any); x["id"] == third {
			if v := x["voice"].(map[string]any); v["playable"] != false || v["kept_until"] != nil || v["deleted_by"] != "staff" {
				t.Fatalf("deleted by staff, their copy: %v", v)
			}
		}
	}
	for _, x := range owner.must(200, "GET", "/v1/customer-chats/"+thread+"/messages", nil)["messages"].([]any) {
		if x := x.(map[string]any); x["id"] == third && x["voice"].(map[string]any)["deleted_by"] != "staff" {
			t.Fatalf("deleted by staff, the business's copy: %s", toJSON(x))
		}
	}

	// Past its keeping time, the sweep deletes the business's copy, which
	// their copy plays: it says it is no longer kept.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE customer_said SET audio_until = now() - interval '1 minute' WHERE tenant_id = $1 AND audio_path IS NOT NULL`, w.biz); err != nil {
		t.Fatal(err)
	}
	if err := w.srv.WhatsAppTick(ctx); err != nil {
		t.Fatal(err)
	}
	for _, x := range tolu.must(200, "GET", "/v1/me/chats/"+id+"/messages", nil)["messages"].([]any) {
		if x := x.(map[string]any); x["id"] == asked {
			if v := x["voice"].(map[string]any); v["playable"] != false || v["kept_until"] != nil || v["deleted_by"] != "" {
				t.Fatalf("swept, their copy: %v", v)
			}
		}
	}
}

// doorItem is the id of the business's item named.
func doorItem(t *testing.T, owner *client, name string) string {
	t.Helper()
	for _, it := range owner.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)["items"].([]any) {
		if it := it.(map[string]any); it["name"] == name {
			return it["id"].(string)
		}
	}
	t.Fatalf("no %s", name)
	return ""
}

// To cancel, to complain, or that they paid: a customer's words are never
// answered as if only a question, said or typed; they wait for the
// business's people. A plain question still is, in Pidgin too.
func TestCustomerVoiceForStaff(t *testing.T) {
	w := newCustomerVoiceWorld(t)
	const customer = "+2348031112222"
	w.note(t, customer, 4, "2 chapman please")
	chat := w.cashier.must(200, "GET", "/v1/customer-chats", nil)["chats"].([]any)[0].(map[string]any)["id"].(string)
	msg := w.last(t, w.cashier, chat)["id"].(string)
	ref := w.cashier.must(200, "POST", "/v1/customer-chats/"+chat+"/messages/"+msg+"/make_order", map[string]any{"version": 1})["order"].(map[string]any)["reference"].(string)
	for i, words := range []string{"please cancel my order, it is not coming on time", "I have paid you, how much remain?", "I do not owe you anything"} {
		if got := w.note(t, customer, 40+i, words); len(got) != 0 {
			t.Fatalf("%q answered: %+v", words, got)
		}
		if v := w.last(t, w.cashier, chat)["voice"].(map[string]any); v["state"] != "to_business" || v["answered"] != "" {
			t.Fatalf("%q: %s", words, toJSON(v))
		}
		if got := w.sendTo(t, "/channels/whatsapp", pnA, waSecret, customer, whatsapptest.Text(words)); len(got) != 0 {
			t.Fatalf("%q typed, answered: %+v", words, got)
		}
		if m := w.last(t, w.cashier, chat); m["answered"] != nil && m["answered"] != "" {
			t.Fatalf("%q typed: %s", words, toJSON(m))
		}
	}
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE storefront_orders SET status = 'arrived' WHERE reference = $1`, ref); err != nil {
		t.Fatal(err)
	}
	if got := w.note(t, customer, 9, "abeg my food dey come?"); len(got) != 1 || !strings.Contains(got[0].Text, "Your order "+ref+" for Mama Put Kitchen: e don reach your door.") {
		t.Fatalf("in Pidgin: %+v", got)
	}
}
