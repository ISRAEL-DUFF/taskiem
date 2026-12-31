package api_test

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/telegram/telegramtest"
	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
	"github.com/israel-duff/taskiem/templates"
)

// riderVoice is the speech stand-in for the riders' tests: each
// recording says what the test makes it say.
type riderVoice struct {
	mu    sync.Mutex
	words map[string]string
	n     int
}

func newRiderVoice(w *dispatchWorld) *riderVoice {
	rv := &riderVoice{words: map[string]string{}}
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		rv.mu.Lock()
		defer rv.mu.Unlock()
		return voice.Transcript{Text: rv.words[string(a.Data)]}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	return rv
}

func (rv *riderVoice) recording(said string) []byte {
	rv.mu.Lock()
	defer rv.mu.Unlock()
	rv.n++
	data := voice.TestOgg(2, 100+rv.n)
	rv.words[string(data)] = said
	return data
}

// riderSay sends one recording from the app, said where, and waits for it
// to be read.
func (c *client) riderSay(t *testing.T, rv *riderVoice, where, said string) map[string]any {
	t.Helper()
	id := uuid.New()
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	fw, _ := mw.CreateFormFile("file", "voice.ogg")
	_, _ = fw.Write(rv.recording(said))
	_ = mw.WriteField("id", id.String())
	_ = mw.WriteField("said_at", time.Now().UTC().Format(time.RFC3339Nano))
	_ = mw.WriteField("where", where)
	_ = mw.Close()
	if code, got := c.rawPost(t, "/v1/voice/commands", mw.FormDataContentType(), b.Bytes()); code != 202 {
		t.Fatalf("%q: %d %v", said, code, got)
	}
	return c.voiceEnded(t, id)
}

// linkedRider is Ada's world with Musa's rider business linked and named
// as her rider.
func linkedRider(t *testing.T) (*dispatchWorld, *client, *client, string, string) {
	t.Helper()
	w, ada := newDispatchWorld(t, "Ada Stores")
	w.srv.Media = newProjectStorage(t).service()
	musaBiz := w.tenant(t, "Musa Rides", "musa@rides.test")
	musaID := tenantOf(t, musaBiz)
	musaBiz.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": true})
	ada.must(201, "POST", "/v1/links", map[string]any{"business": musaID, "role": "supplier"})
	l := musaBiz.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)
	musaBiz.must(200, "POST", "/v1/links/"+l["id"].(string)+"/accept", nil)
	w.srv.WaitBackground()
	link := l["id"].(string)
	const musa = "+2348031110071"
	path := strings.TrimPrefix(ada.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
	loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
	w.whatsapp(t, musa, loc.Query().Get("text"))
	m := ada.must(201, "POST", "/v1/riders", map[string]any{"name": "Musa Bello", "phone": musa, "zones": []string{"Lekki"}, "fee_kobo": 100000})["rider"].(map[string]any)
	ada.must(200, "PATCH", "/v1/riders/"+m["id"].(string), map[string]any{"link_id": link})
	return w, ada, musaBiz, musaID, link
}

// riderOrderOf is the rider business's order for the business's reference.
func riderOrderOf(t *testing.T, c *client, ref string) string {
	t.Helper()
	for _, x := range c.must(200, "GET", "/v1/trade-orders", nil)["orders"].([]any) {
		if o := x.(map[string]any); o["reference"] == ref {
			return o["id"].(string)
		}
	}
	t.Fatalf("no order %s", ref)
	return ""
}

// deliveryOf is the business's delivery of an order.
func deliveryOf(t *testing.T, c *client, ref string) map[string]any {
	t.Helper()
	ds := c.must(200, "GET", "/v1/storefront/orders/"+ref+"/deliveries", nil)["deliveries"].([]any)
	return ds[len(ds)-1].(map[string]any)
}

func countOf(t *testing.T, w *dispatchWorld, q string, args ...any) int {
	t.Helper()
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// shouldBe checks a rider's command: state, step, the delivery and line.
func shouldBe(t *testing.T, v map[string]any, state, step, ref, line string) map[string]any {
	t.Helper()
	d, _ := v["delivery"].(map[string]any)
	if v["state"] != state || d == nil || d["step"] != step || ref != "" && d["ref"] != ref || line != "" && !strings.Contains(fmt.Sprint(v["line"]), line) {
		t.Fatalf("%q: want %s %s %s %q, got %v", v["words"], state, step, ref, line, v)
	}
	return d
}

// Riders by voice from the app (docs/spec/voice.md §9.3, §33; V6): a
// rider business's microphone moves the deliveries it holds as its taps
// do, through the same path, with "said by voice" on the business's
// card and the words on its order; on my way before and after pickup,
// customer not home, Wrong one?, the which-one question, a reference
// said, the page's delivery, proof waits for the photo, cash equal and
// different, nothing held; never another's delivery.
func TestVoiceRidersApp(t *testing.T) {
	ctx := context.Background()
	w, ada, musaBiz, musaID, link := linkedRider(t)
	rv := newRiderVoice(w)
	say := func(where, said string) map[string]any { t.Helper(); return musaBiz.riderSay(t, rv, where, said) }

	// Offered: taken by voice. No Undo: the business was told.
	ref := w.order(t, "none")
	ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/offer", map[string]any{})
	oid := riderOrderOf(t, musaBiz, ref)
	v := say("deliveries", "I'll take it")
	shouldBe(t, v, "recorded", "accept", ref, ref+" is yours · Ada Stores told")
	if v["made_kind"] != "delivery_step" || v["made_id"] != oid || v["can_undo"] != false || v["wrong"] != true {
		t.Fatalf("taken: %v", v)
	}
	if a := v["answer"].(map[string]any); a["see"] != "delivery" || a["see_query"] != "ref="+ref {
		t.Fatalf("see: %v", a)
	}
	if d := deliveryOf(t, ada, ref); d["status"] != "accepted" {
		t.Fatalf("accepted: %v", d)
	}

	// On my way, before pickup: the business told, no step.
	v = say("deliveries", "I dey come")
	shouldBe(t, v, "recorded", "on_my_way", ref, "Ada Stores told you're on the way to pick it up")
	if d := deliveryOf(t, ada, ref); d["status"] != "accepted" {
		t.Fatalf("on the way to pick up moved it: %v", d)
	}

	// Picked up, in Pidgin; then on my way again: nothing new sent.
	v = say("deliveries", "I don pick am")
	if d := shouldBe(t, v, "recorded", "picked_up", ref, ref+" picked up · Bola told"); d["told"] != "Bola" {
		t.Fatalf("told: %v", d)
	}
	if d := deliveryOf(t, ada, ref); d["status"] != "picked_up" {
		t.Fatalf("picked up: %v", d)
	}
	v = say("deliveries", "on my way")
	if v["state"] != "answered" || !strings.HasPrefix(fmt.Sprint(v["line"]), "Already on its way · Bola was told at ") {
		t.Fatalf("on my way after pickup: %v", v)
	}

	// At the door; customer not home tells the customer and the business,
	// and it stays at the door.
	shouldBe(t, say("deliveries", "I'm at the door"), "recorded", "arrived", ref, "at the door · Bola told")
	shouldBe(t, say("deliveries", "customer no dey, nobody is answering"), "recorded", "not_home", ref, "customer not home · Bola and Ada Stores told")
	if d := deliveryOf(t, ada, ref); d["status"] != "arrived" {
		t.Fatalf("not home moved it: %v", d)
	}
	if n := countOf(t, w, `SELECT count(*) FROM platform_messages WHERE tenant_id = $1 AND dedup_key LIKE 'delivery:not-home-%'`, w.biz); n != 1 {
		t.Fatalf("the customer told not home: %d", n)
	}
	if n := countOf(t, w, `SELECT count(*) FROM alerts WHERE tenant_id = $1 AND kind = 'dispatch.not_home'`, w.biz); n != 1 {
		t.Fatalf("the business told not home: %d", n)
	}
	// Said again: they were told already, and it says that nothing went.
	if v := say("deliveries", "customer not home"); v["state"] != "recorded" || !strings.Contains(fmt.Sprint(v["line"]), "customer not home · Bola and Ada Stores were told a few minutes ago. No new message was sent.") {
		if countOf(t, w, `SELECT count(*) FROM alerts WHERE tenant_id = $1 AND kind = 'dispatch.not_home'`, w.biz) == 1 {
			t.Fatalf("not home said again: %v", v)
		}
	}

	// Delivered: Wrong one? tells the business, once; nothing undone.
	v = say("deliveries", "delivered")
	shouldBe(t, v, "recorded", "delivered", ref, ref+" delivered · Bola told")
	if v["wrong"] != true || v["can_undo"] != false {
		t.Fatalf("delivered: %v", v)
	}
	if d := deliveryOf(t, ada, ref); d["status"] != "delivered" {
		t.Fatalf("delivered: %v", d)
	}
	wrong := musaBiz.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/wrong", nil)
	if wrong["wrong"] != false || wrong["line"] != "Ada Stores was told" || wrong["delivery"].(map[string]any)["wrong_at"] == nil {
		t.Fatalf("wrong one: %v", wrong)
	}
	musaBiz.must(409, "POST", "/v1/voice/commands/"+v["id"].(string)+"/wrong", nil)
	if n := countOf(t, w, `SELECT count(*) FROM alerts WHERE tenant_id = $1 AND kind = 'dispatch.said_wrong'`, w.biz); n != 1 {
		t.Fatalf("the business told it was wrong: %d", n)
	}
	if d := deliveryOf(t, ada, ref); d["status"] != "delivered" {
		t.Fatalf("wrong one undid it: %v", d)
	}
	// Ada's cannot be said wrong by anyone else, nor a command not a step.
	ada.must(404, "POST", "/v1/voice/commands/"+v["id"].(string)+"/wrong", nil)

	// The business's order: said by voice, the words, no recording to play.
	order := ada.must(200, "GET", "/v1/storefront/orders/"+ref, nil)
	said, _ := order["said"].([]any)
	var steps []string
	for _, x := range said {
		s := x.(map[string]any)
		steps = append(steps, s["step"].(string))
		if s["by"] != "Musa Bello" || s["playable"] != false || s["channel"] != "app" || s["command_id"] != nil {
			t.Fatalf("a said line: %v", s)
		}
	}
	if strings.Join(steps, " ") != "accept on_my_way picked_up arrived not_home not_home delivered" {
		t.Fatalf("the business's said lines: %v", said)
	}
	if last := said[len(said)-1].(map[string]any); last["words"] != "delivered" || last["wrong_at"] == nil {
		t.Fatalf("the last said line: %v", last)
	}
	if ds := ada.must(200, "GET", "/v1/storefront/orders/"+ref+"/deliveries", nil)["deliveries"].([]any); len(ds[0].(map[string]any)["said"].([]any)) != 7 {
		t.Fatalf("the delivery's said lines: %v", ds)
	}
	// The words are sealed at rest.
	if n := countOf(t, w, `SELECT count(*) FROM delivery_said WHERE words::text LIKE '%pick am%'`); n != 0 {
		t.Fatalf("words in the clear: %d", n)
	}
	// The cards the same as a tap's, "said by voice" on the business's.
	msgs := fmt.Sprint(ada.must(200, "GET", "/v1/link-chats/"+link+"/messages", nil)["messages"])
	if !strings.Contains(msgs, "said by voice") {
		t.Fatalf("Ada's cards: %s", msgs)
	}
	// The rider's own order: its lines with the command to play.
	mine := musaBiz.must(200, "GET", "/v1/trade-orders/"+oid, nil)
	if ms, _ := mine["said"].([]any); len(ms) < 5 || ms[0].(map[string]any)["command_id"] == nil {
		t.Fatalf("the rider's said lines: %v", mine["said"])
	}

	// Nothing held at the door.
	if v := say("deliveries", "delivered"); v["state"] != "answered" || v["line"] != "You have no delivery at the door" {
		t.Fatalf("nothing held: %v", v)
	}

	// Two held: which one? A tap each and Neither; a tap answers it.
	ref2, ref3 := w.order(t, "none"), w.order(t, "none")
	for _, r := range []string{ref2, ref3} {
		ada.must(200, "POST", "/v1/storefront/orders/"+r+"/offer", map[string]any{})
		musaBiz.must(200, "POST", "/v1/trade-orders/"+riderOrderOf(t, musaBiz, r)+"/accept", nil)
	}
	v = say("deliveries", "picked up")
	ch, _ := v["choices"].([]any)
	if v["state"] != "unsorted" || v["ask"] != "delivery" || v["question"] == "" || len(ch) != 3 ||
		ch[2].(map[string]any)["value"] != "neither" || !strings.HasSuffix(ch[0].(map[string]any)["label"].(string), " · Lekki") || v["made_kind"] != "delivery_step" {
		t.Fatalf("which one: %v", v)
	}
	if d := deliveryOf(t, ada, ref2); d["status"] != "accepted" {
		t.Fatalf("asked, moved: %v", d)
	}
	got := musaBiz.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": ref2})
	shouldBe(t, got, "recorded", "picked_up", ref2, "")
	// Neither: nothing done.
	v = say("deliveries", "I'm outside")
	shouldBe(t, v, "recorded", "arrived", ref2, "")
	// A reference said (spelled), the other skipped.
	_, tail, _ := strings.Cut(ref3, "-")
	shouldBe(t, say("deliveries", "picked up "+strings.Join(strings.Split(tail, ""), " ")), "recorded", "picked_up", ref3, "")
	// Two on the way: the page's delivery is the one.
	shouldBe(t, say("delivery "+ref3, "I'm at the door"), "recorded", "arrived", ref3, "")
	v = say("deliveries", "delivered")
	if v["ask"] != "delivery" {
		t.Fatalf("two at the door: %v", v)
	}
	if got := musaBiz.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": "neither"}); got["state"] != "nothing" {
		t.Fatalf("neither: %v", got)
	}
	for _, r := range []string{ref2, ref3} {
		if d := deliveryOf(t, ada, r); d["status"] != "arrived" {
			t.Fatalf("neither moved %s: %v", r, d)
		}
	}

	// Proof required: delivered waits for the photo; the photo sent, it is
	// delivered as said.
	set := ada.must(200, "GET", "/v1/dispatch/settings", nil)
	set["proof"] = true
	ada.must(200, "PUT", "/v1/dispatch/settings", set)
	ref4 := w.order(t, "none")
	ada.must(200, "POST", "/v1/storefront/orders/"+ref4+"/offer", map[string]any{})
	oid4 := riderOrderOf(t, musaBiz, ref4)
	for _, step := range []string{"accept", "picked_up", "arrived"} {
		musaBiz.must(200, "POST", "/v1/trade-orders/"+oid4+"/"+step, nil)
	}
	v = say("delivery "+ref4, "delivered")
	shouldBe(t, v, "needs_photo", "delivered", ref4, "")
	if v["delivery_ref"] != ref4 || !strings.Contains(fmt.Sprint(v["question"]), "needs a photo") || v["wrong"] != false {
		t.Fatalf("proof: %v", v)
	}
	if d := deliveryOf(t, ada, ref4); d["status"] != "arrived" {
		t.Fatalf("delivered without its photo: %v", d)
	}
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	fw, _ := mw.CreateFormFile("photo", "door.jpg")
	_, _ = fw.Write([]byte("\xff\xd8\xff photo"))
	_ = mw.Close()
	if code, res := musaBiz.rawPost(t, "/v1/trade-orders/"+oid4+"/delivered", mw.FormDataContentType(), b.Bytes()); code != 200 {
		t.Fatalf("the photo: %d %v", code, res)
	}
	if d := deliveryOf(t, ada, ref4); d["status"] != "delivered" || d["proof"] != true {
		t.Fatalf("delivered with its photo: %v", d)
	}
	if v := musaBiz.voiceEnded(t, uuid.MustParse(v["id"].(string))); v["state"] != "recorded" || v["wrong"] != true {
		t.Fatalf("the waiting command: %v", v)
	}
	set["proof"] = false
	ada.must(200, "PUT", "/v1/dispatch/settings", set)

	// Cash at the door: a different figure is asked, nothing recorded until
	// answered; the figure due is recorded at once.
	cashAt := func() (string, string) {
		r := w.order(t, "on_delivery")
		ada.must(200, "POST", "/v1/storefront/orders/"+r+"/offer", map[string]any{})
		o := riderOrderOf(t, musaBiz, r)
		// On offer: the rider is told the cash before they accept.
		one := musaBiz.must(200, "GET", "/v1/trade-orders/"+o, nil)["order"].(map[string]any)
		if one["status"] != "received" || one["delivery"].(map[string]any)["cash_kobo"] != float64(650000) || one["delivery"].(map[string]any)["customer"] != nil {
			t.Fatalf("on offer, the cash: %v", one)
		}
		for _, step := range []string{"accept", "picked_up", "arrived"} {
			musaBiz.must(200, "POST", "/v1/trade-orders/"+o+"/"+step, nil)
		}
		return r, o
	}
	ref5, _ := cashAt()
	v = say("delivery "+ref5, "delivered, collected 5,000")
	ch, _ = v["choices"].([]any)
	if v["state"] != "unsorted" || v["ask"] != "cash" || len(ch) != 3 || ch[0].(map[string]any)["label"] != "₦6,500, all of it" || ch[1].(map[string]any)["label"] != "₦5,000, short" ||
		ch[2].(map[string]any)["value"] != "type" {
		t.Fatalf("cash different: %v", v)
	}
	if d := deliveryOf(t, ada, ref5); d["status"] != "arrived" {
		t.Fatalf("cash asked, recorded: %v", d)
	}
	got = musaBiz.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": ch[0].(map[string]any)["value"]})
	shouldBe(t, got, "recorded", "delivered", ref5, "₦6,500 cash recorded")
	if d := deliveryOf(t, ada, ref5); d["status"] != "delivered" || d["paid_how"] != "cash" {
		t.Fatalf("cash recorded: %v", d)
	}
	ref6, _ := cashAt()
	shouldBe(t, say("delivery "+ref6, "I don deliver am, collected six thousand five hundred cash"), "recorded", "delivered", ref6, "₦6,500 cash recorded")
	if d := deliveryOf(t, ada, ref6); d["status"] != "delivered" {
		t.Fatalf("cash equal: %v", d)
	}

	// Typed: the amount as words.
	ref8, oid8 := cashAt()
	v = say("delivery "+ref8, "delivered")
	if v["ask"] != "cash" || !strings.Contains(fmt.Sprint(v["question"]), "How much cash") {
		t.Fatalf("cash not said: %v", v)
	}
	shouldBe(t, musaBiz.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "6500"}), "recorded", "delivered", ref8, "₦6,500 cash recorded")
	_ = oid8

	// Customer not home as a tap: told as by voice; the rider's order
	// shows when, and the cash to collect.
	ref9, oid9 := cashAt()
	musaBiz.must(200, "POST", "/v1/trade-orders/"+oid9+"/not_home", nil)
	o9 := musaBiz.must(200, "GET", "/v1/trade-orders/"+oid9, nil)["order"].(map[string]any)
	if dl := o9["delivery"].(map[string]any); dl["not_home_at"] == nil || dl["cash_kobo"] != float64(650000) || o9["status"] != "arrived" {
		t.Fatalf("not home by tap: %v", o9)
	}
	if n := countOf(t, w, `SELECT count(*) FROM alerts WHERE tenant_id = $1 AND kind = 'dispatch.not_home'`, w.biz); n != 2 {
		t.Fatalf("the business told not home by tap: %d", n)
	}
	if d := deliveryOf(t, ada, ref9); d["status"] != "arrived" {
		t.Fatalf("not home by tap moved it: %v", d)
	}

	// Never another's delivery: a delivery another rider holds, said by
	// its reference, is not Musa's to move.
	const tunde = "+2348031110072"
	path := strings.TrimPrefix(ada.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
	loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
	w.whatsapp(t, tunde, loc.Query().Get("text"))
	tm := ada.must(201, "POST", "/v1/riders", map[string]any{"name": "Tunde Ojo", "phone": tunde, "zones": []string{"Lekki"}, "fee_kobo": 100000})["rider"].(map[string]any)
	ref7 := w.order(t, "none")
	ada.must(200, "POST", "/v1/storefront/orders/"+ref7+"/offer", map[string]any{"rider_id": tm["id"]})
	d7 := deliveryOf(t, ada, ref7)
	if _, err := w.srv.Dispatch.Press(ctx, w.biz, uuid.MustParse(d7["id"].(string)), "accept"); err != nil {
		t.Fatal(err)
	}
	v = say("deliveries", "picked up "+ref7)
	if v["made_id"] != nil || deliveryOf(t, ada, ref7)["status"] != "accepted" {
		t.Fatalf("another's delivery: %v", v)
	}
	// Nor is Musa's command Ada's to see or say wrong.
	if n := countOf(t, w, `SELECT count(*) FROM voice_commands WHERE tenant_id = $1`, w.biz); n != 0 {
		t.Fatalf("Ada's commands: %d", n)
	}
	_ = musaID
}

// Riders by voice on WhatsApp (§33): a voice note from a rider reached by
// phone to the business's number is read as their step words, in English
// or Pidgin, replied as the typed words are with Wrong one?, and counted
// in the business's voice; WRONG within the half hour tells the business.
func TestVoiceRidersWhatsApp(t *testing.T) {
	w, ada := newDispatchWorld(t, "Ada Stores")
	rv := newRiderVoice(w)
	ada.must(200, "PUT", "/v1/languages", map[string]any{"voice_notes": true})
	const musa, tunde = "+2348031110081", "+2348031110082"
	riders := map[string]string{}
	for name, phone := range map[string]string{"Musa Bello": musa, "Tunde Ojo": tunde} {
		path := strings.TrimPrefix(ada.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
		loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
		w.whatsapp(t, phone, loc.Query().Get("text"))
		riders[name] = ada.must(201, "POST", "/v1/riders", map[string]any{"name": name, "phone": phone, "zones": []string{"Lekki"}, "fee_kobo": 100000})["rider"].(map[string]any)["id"].(string)
	}
	n := 0
	note := func(from, said string) string {
		t.Helper()
		n++
		data := rv.recording(said)
		id := fmt.Sprintf("m-rider-%d", n)
		w.graph.AddMedia(id, "audio/ogg; codecs=opus", data, 0)
		got := w.waSend(t, from, whatsapptest.Audio(id, "audio/ogg; codecs=opus", true))
		if len(got) == 0 {
			t.Fatalf("%q: nothing said back", said)
		}
		return got[0].Text
	}

	ref := w.order(t, "none")
	ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/offer", map[string]any{"rider_id": riders["Musa Bello"]})
	w.tick(t)
	w.press(t, musa, w.graph.Last(t, musa).Buttons[0].ID)
	if d := deliveryOf(t, ada, ref); d["status"] != "accepted" {
		t.Fatalf("accepted: %v", d)
	}

	hint := "Wrong one? Reply WRONG and Ada Stores is told."
	// Not happened: nothing moves, nobody is told.
	if got := note(musa, "I have not picked it up yet"); !strings.Contains(got, "Nothing was changed, and nobody was told") || deliveryOf(t, ada, ref)["status"] != "accepted" {
		t.Fatalf("not picked up: %q", got)
	}
	if got := note(musa, "I don pick am"); !strings.Contains(got, ref+" picked up · Bola told") || !strings.HasSuffix(got, hint) {
		t.Fatalf("picked up: %q", got)
	}
	if got := note(musa, "on my way"); !strings.Contains(got, "Already on its way · Bola was told at ") {
		t.Fatalf("on my way after pickup: %q", got)
	}
	if got := note(musa, "I don reach"); !strings.Contains(got, ref+" at the door · Bola told") {
		t.Fatalf("arrived: %q", got)
	}
	if got := note(musa, "customer no dey house"); !strings.Contains(got, "customer not home · Bola and Ada Stores told") || deliveryOf(t, ada, ref)["status"] != "arrived" {
		t.Fatalf("not home: %q", got)
	}
	if n := countOf(t, w, `SELECT count(*) FROM alerts WHERE tenant_id = $1 AND kind = 'dispatch.not_home'`, w.biz); n != 1 {
		t.Fatalf("the business told not home: %d", n)
	}
	if got := note(musa, "zzkq blorp"); !strings.Contains(got, "I didn't catch a step") {
		t.Fatalf("no step: %q", got)
	}
	if got := note(musa, "I don deliver am"); !strings.Contains(got, ref+" delivered · Bola told") || deliveryOf(t, ada, ref)["status"] != "delivered" {
		t.Fatalf("delivered: %q", got)
	}
	// WRONG: the business told, nothing undone.
	if got := w.whatsapp(t, musa, "WRONG"); len(got) != 1 || got[0].Text != "Ada Stores was told" {
		t.Fatalf("wrong: %+v", got)
	}
	if n := countOf(t, w, `SELECT count(*) FROM alerts WHERE tenant_id = $1 AND kind = 'dispatch.said_wrong'`, w.biz); n != 1 || deliveryOf(t, ada, ref)["status"] != "delivered" {
		t.Fatalf("the business told it was wrong: %d", n)
	}
	// Counted in the business's voice, every note.
	if n := countOf(t, w, `SELECT count(*) FROM delivery_said WHERE tenant_id = $1 AND seconds > 0`, w.biz); n != 7 {
		t.Fatalf("voice notes counted: %d", n)
	}
	// The business's order: the rider's lines, said on WhatsApp.
	said, _ := ada.must(200, "GET", "/v1/storefront/orders/"+ref, nil)["said"].([]any)
	if len(said) != 4 || said[0].(map[string]any)["channel"] != "whatsapp" || said[3].(map[string]any)["wrong_at"] == nil {
		t.Fatalf("said: %v", said)
	}

	// Never another's delivery: Tunde's, said by Musa by its reference.
	ref2 := w.order(t, "none")
	ada.must(200, "POST", "/v1/storefront/orders/"+ref2+"/offer", map[string]any{"rider_id": riders["Tunde Ojo"]})
	w.tick(t)
	w.press(t, tunde, w.graph.Last(t, tunde).Buttons[0].ID)
	if got := note(musa, "picked up "+ref2); deliveryOf(t, ada, ref2)["status"] != "accepted" || strings.Contains(got, "picked up · ") {
		t.Fatalf("another's delivery: %q", got)
	}
	// Tunde's own note moves it.
	if got := note(tunde, "picked up"); !strings.Contains(got, ref2+" picked up") || deliveryOf(t, ada, ref2)["status"] != "picked_up" {
		t.Fatalf("Tunde's: %q", got)
	}
}

// Riders by voice at a paid door on WhatsApp: an offer taken by its number,
// the cash asked when it is not said, short told, and WRONG after it.
func TestVoiceRidersDoorWhatsApp(t *testing.T) {
	w, ada := newDispatchWorld(t, "Ada Stores")
	rv := newRiderVoice(w)
	ada.must(200, "PUT", "/v1/languages", map[string]any{"voice_notes": true})
	const musa = "+2348031110087"
	path := strings.TrimPrefix(ada.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
	loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
	w.whatsapp(t, musa, loc.Query().Get("text"))
	riders := map[string]string{"Musa Bello": ada.must(201, "POST", "/v1/riders", map[string]any{"name": "Musa Bello", "phone": musa, "zones": []string{"Lekki"}, "fee_kobo": 100000})["rider"].(map[string]any)["id"].(string)}
	note := func(from, said string) string { t.Helper(); return riderNote(t, w, rv, from, said) }
	// Paid at the door: delivered with no cash said asks how much; short is
	// what WRONG after it is of.
	refC := w.order(t, "on_delivery")
	ada.must(200, "POST", "/v1/storefront/orders/"+refC+"/offer", map[string]any{"rider_id": riders["Musa Bello"]})
	w.tick(t)
	if got := note(musa, "I'll take "+refC); !strings.Contains(got, refC+" is yours") {
		t.Fatalf("I'll take it, by its number: %q", got)
	}
	note(musa, "picked up")
	note(musa, "I'm at the door")
	if got := note(musa, "delivered"); !strings.Contains(got, "How much cash did you collect for "+refC+"? ₦6,500 is due") {
		t.Fatalf("delivered at the door: %q", got)
	}
	if got := note(musa, "delivered, collected 5,000 short"); !strings.Contains(got, "₦5,000 collected, ₦6,500 is due") {
		t.Fatalf("short: %q", got)
	}
	w.whatsapp(t, musa, "WRONG")
	if n := countOf(t, w, `SELECT count(*) FROM delivery_said WHERE tenant_id = $1 AND step = 'short' AND wrong_at IS NOT NULL`, w.biz); n != 1 {
		t.Fatalf("WRONG after short is of the short: %d", n)
	}
}

// photoTo sends the rider's Delivered with its photo: the status code.
func photoTo(t *testing.T, c *client, order string) (int, map[string]any) {
	t.Helper()
	return photoStep(t, c, order, "delivered")
}

// photoStep sends a step with a photo.
func photoStep(t *testing.T, c *client, order, step string) (int, map[string]any) {
	t.Helper()
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	fw, _ := mw.CreateFormFile("photo", "door.jpg")
	_, _ = fw.Write([]byte("\xff\xd8\xff photo"))
	_ = mw.Close()
	return c.rawPost(t, "/v1/trade-orders/"+order+"/"+step, mw.FormDataContentType(), b.Bytes())
}

// tradeOrderIn is the rider business's order in its list.
func tradeOrderIn(t *testing.T, c *client, id string) map[string]any {
	t.Helper()
	for _, x := range c.must(200, "GET", "/v1/trade-orders", nil)["orders"].([]any) {
		if o := x.(map[string]any); o["id"] == id {
			return o
		}
	}
	t.Fatalf("no order %s in the list", id)
	return nil
}

// Riders by voice, put right (V6 review): words no delivery fits, off the
// deliveries' pages, are read as any other (money); a Which one? answer
// keeps the cash said; short said where a photo is asked is told at once
// and the photo then delivers; cash said on an order paid already (or
// paid since) does not stop the photo; a waiting photo on an order taken
// back is closed by the sweep and its recording no longer kept for it;
// the list carries the cash and the photo waited for; said lines say who
// was told.
func TestVoiceRidersFixes(t *testing.T) {
	ctx := context.Background()
	w, ada, musaBiz, _, _ := linkedRider(t)
	rv := newRiderVoice(w)
	say := func(where, said string) map[string]any { t.Helper(); return musaBiz.riderSay(t, rv, where, said) }
	cashAt := func() (string, string) {
		t.Helper()
		r := w.order(t, "on_delivery")
		ada.must(200, "POST", "/v1/storefront/orders/"+r+"/offer", map[string]any{})
		o := riderOrderOf(t, musaBiz, r)
		for _, step := range []string{"accept", "picked_up", "arrived"} {
			musaBiz.must(200, "POST", "/v1/trade-orders/"+o+"/"+step, nil)
		}
		return r, o
	}
	paid := func(ref string) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET paid_at = now() WHERE tenant_id = $1 AND reference = $2`, w.biz, ref); err != nil {
			t.Fatal(err)
		}
	}

	// V6-7: Which one? answered keeps the cash said with it.
	ref1, _ := cashAt()
	ref2, _ := cashAt()
	v := say("deliveries", "delivered, collected 6,500")
	if v["ask"] != "delivery" {
		t.Fatalf("two at the door: %v", v)
	}
	got := musaBiz.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": ref1})
	shouldBe(t, got, "recorded", "delivered", ref1, "₦6,500 cash recorded")
	if d := deliveryOf(t, ada, ref1); d["status"] != "delivered" || d["paid_how"] != "cash" {
		t.Fatalf("the cash said with Which one?: %v", d)
	}
	// V6-12: the business's said lines say who was told.
	said, _ := ada.must(200, "GET", "/v1/storefront/orders/"+ref1, nil)["said"].([]any)
	if len(said) != 1 || said[0].(map[string]any)["told"] != "Bola" {
		t.Fatalf("told on the said line: %v", said)
	}

	// V6-1: money said off the deliveries' pages that no delivery fits is
	// money, not a rider's: from someone no delivery goes to, with one at
	// the door...
	notRider := func(v map[string]any) {
		t.Helper()
		if v["made_kind"] == "delivery_step" || strings.HasPrefix(fmt.Sprint(v["action"]), "delivery.") || v["line"] == "You have no delivery at the door" {
			t.Fatalf("money read as a rider's: %v", v)
		}
	}
	notRider(say("", "received 20,000 from Chidi"))
	if d := deliveryOf(t, ada, ref2); d["status"] != "arrived" {
		t.Fatalf("money moved a delivery: %v", d)
	}
	// ...or with none held; on the deliveries' page the same are a rider's.
	shouldBe(t, say("delivery "+ref2, "delivered, collected 6,500"), "recorded", "delivered", ref2, "₦6,500 cash recorded")
	notRider(say("", "received 20,000"))
	if v := say("deliveries", "received 20,000"); v["line"] != "You have no delivery at the door" {
		t.Fatalf("on the deliveries' page: %v", v)
	}

	set := ada.must(200, "GET", "/v1/dispatch/settings", nil)
	set["proof"] = true
	ada.must(200, "PUT", "/v1/dispatch/settings", set)

	// The list (V6 gap): the cash to collect and the photo waited for.
	ref3, oid3 := cashAt()
	v = say("delivery "+ref3, "delivered, collected 6,500")
	shouldBe(t, v, "needs_photo", "delivered", ref3, "")
	if o := tradeOrderIn(t, musaBiz, oid3); o["needs_photo"] != true || o["needs_photo_command"] != v["id"] || o["delivery"].(map[string]any)["cash_kobo"] != float64(650000) {
		t.Fatalf("the list: %v", o)
	}
	if o := musaBiz.must(200, "GET", "/v1/trade-orders/"+oid3, nil)["order"].(map[string]any); o["needs_photo"] != true || o["needs_photo_command"] != v["id"] {
		t.Fatalf("the one: %v", o)
	}
	// V6-5: paid since (a transfer at the door): the photo still delivers.
	paid(ref3)
	if code, res := photoTo(t, musaBiz, oid3); code != 200 {
		t.Fatalf("the photo once paid since: %d %v", code, res)
	}
	if d := deliveryOf(t, ada, ref3); d["status"] != "delivered" {
		t.Fatalf("delivered once paid since: %v", d)
	}
	if o := tradeOrderIn(t, musaBiz, oid3); o["needs_photo"] != nil {
		t.Fatalf("no photo waited for once delivered: %v", o)
	}
	// V6-5: cash said on an order paid already is dropped.
	ref4, oid4 := cashAt()
	paid(ref4)
	shouldBe(t, say("delivery "+ref4, "delivered, collected 6,500"), "needs_photo", "delivered", ref4, "")
	if code, res := photoTo(t, musaBiz, oid4); code != 200 {
		t.Fatalf("the photo on one paid already: %d %v", code, res)
	}

	// V6-4: short where a photo is asked: the business told at once,
	// nothing recorded; the photo then delivers (the cash recorded by the
	// business meanwhile).
	ref5, oid5 := cashAt()
	v = say("delivery "+ref5, "delivered, collected 5,000 short")
	shouldBe(t, v, "needs_photo", "delivered", ref5, "")
	if n := countOf(t, w, `SELECT count(*) FROM alerts WHERE tenant_id = $1 AND kind = 'dispatch.cash_short'`, w.biz); n != 1 {
		t.Fatalf("the business told short: %d", n)
	}
	said, _ = ada.must(200, "GET", "/v1/storefront/orders/"+ref5, nil)["said"].([]any)
	if len(said) != 1 || said[0].(map[string]any)["step"] != "short" || said[0].(map[string]any)["told"] != "Ada Stores" {
		t.Fatalf("short on the business's order: %v", said)
	}
	if d := deliveryOf(t, ada, ref5); d["status"] != "arrived" {
		t.Fatalf("short recorded something: %v", d)
	}
	// Nor does the photo, tapped as delivered or as cash received: the whole
	// of it is never recorded for what was said to be short.
	shortNow := func(ref, oid string) {
		t.Helper()
		if code, res := photoTo(t, musaBiz, oid); code != 409 || !strings.Contains(fmt.Sprint(res), "₦5,000 of the ₦6,500 due") {
			t.Fatalf("the photo after short: %d %v", code, res)
		}
		if e := musaBiz.must(409, "POST", "/v1/trade-orders/"+oid+"/cash", nil); !strings.Contains(fmt.Sprint(e), "short") {
			t.Fatalf("cash received after short: %v", e)
		}
		if d := deliveryOf(t, ada, ref); d["status"] != "arrived" || d["paid_how"] == "cash" {
			t.Fatalf("short recorded in full: %v", d)
		}
	}
	shortNow(ref5, oid5)
	if d := tradeOrderIn(t, musaBiz, oid5)["delivery"].(map[string]any); d["short_kobo"] != 500000.0 || d["cash_kobo"] != 650000.0 {
		t.Fatalf("the list says it was short: %v", d)
	}
	// All of it after all, said so: the photo records it.
	refA, oidA := cashAt()
	say("delivery "+refA, "delivered, collected 5,000 short")
	shortNow(refA, oidA)
	full := say("delivery "+refA, "delivered, collected 6,500")
	shouldBe(t, full, "needs_photo", "delivered", refA, "")
	if code, res := photoStep(t, musaBiz, oidA, "cash"); code != 200 || deliveryOf(t, ada, refA)["paid_how"] != "cash" {
		t.Fatalf("all of it said after short: %d %v", code, res)
	}
	if v := anyList(musaBiz.must(200, "GET", "/v1/voice/commands?ids="+full["id"].(string), nil)["commands"])[0].(map[string]any); v["state"] != "recorded" || v["wrong"] != true {
		t.Fatalf("the cash said, recorded with its photo: %v", v)
	}
	// Short said wrong: Wrong one? is of it, and Cash received is theirs again.
	refB, oidB := cashAt()
	v = say("delivery "+refB, "delivered, collected 5,000 short")
	if v["wrong"] != true || !strings.Contains(fmt.Sprint(v["question"]), "₦5,000 of the ₦6,500 due") {
		t.Fatalf("short may be said wrong: %v", v)
	}
	musaBiz.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/wrong", nil)
	musaBiz.must(200, "POST", "/v1/trade-orders/"+oidB+"/cash", nil)
	if d := deliveryOf(t, ada, refB); d["status"] != "delivered" || d["paid_how"] != "cash" {
		t.Fatalf("cash received once short was wrong: %v", d)
	}
	// Said again of one finished: never money spent.
	if v := say("", "delivered, collected 6,500 from Kemi"); v["state"] != "answered" || !strings.HasPrefix(fmt.Sprint(v["action"]), "delivery.") {
		t.Fatalf("a finished delivery's cash: %v", v)
	}
	// The page sends the rider's own number of it.
	if v := say("delivery "+ref5+"-D", "I'm not at the door yet"); v["state"] != "answered" || !strings.Contains(fmt.Sprint(v["line"]), "Nothing was changed") {
		t.Fatalf("not yet: %v", v)
	}
	paid(ref5)
	if code, res := photoTo(t, musaBiz, oid5); code != 200 {
		t.Fatalf("the photo after short: %d %v", code, res)
	}
	if d := deliveryOf(t, ada, ref5); d["status"] != "delivered" {
		t.Fatalf("delivered after short: %v", d)
	}

	// V6-6: a photo waited for on an order taken back: its recording no
	// longer kept for it, and the sweep closes it.
	ref6, oid6 := cashAt()
	paid(ref6)
	v = say("delivery "+ref6, "delivered")
	shouldBe(t, v, "needs_photo", "delivered", ref6, "")
	ada.must(200, "POST", "/v1/storefront/orders/"+ref6+"/release", nil)
	if o := musaBiz.must(200, "GET", "/v1/trade-orders/"+oid6, nil)["order"].(map[string]any); o["needs_photo"] != nil {
		t.Fatalf("taken back, still a photo waited for: %v", o)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET audio_until = now() - interval '1 hour' WHERE id = $1`, v["id"]); err != nil {
		t.Fatal(err)
	}
	if n := countOf(t, w, `SELECT count(*) FROM taskiem_voice_recordings_due() WHERE id = $1`, v["id"]); n != 1 {
		t.Fatalf("the recording kept for a photo no longer waited for: %d", n)
	}
	w.tick(t)
	if v := musaBiz.voiceEnded(t, uuid.MustParse(v["id"].(string))); v["state"] != "nothing" || v["question"] != nil {
		t.Fatalf("the waiting photo once taken back: %v", v)
	}
}

// riderNote sends a rider's voice note on WhatsApp and answers what was
// said back.
func riderNote(t *testing.T, w *dispatchWorld, rv *riderVoice, from, said string) string {
	t.Helper()
	data := rv.recording(said)
	id := fmt.Sprintf("m-rider-%s-%d", strings.TrimPrefix(from, "+"), len(rv.words))
	w.graph.AddMedia(id, "audio/ogg; codecs=opus", data, 0)
	got := w.waSend(t, from, whatsapptest.Audio(id, "audio/ogg; codecs=opus", true))
	if len(got) == 0 {
		return ""
	}
	return got[0].Text
}

// V6-11: a dispatch company's own rider's words with no step (on my way
// before pickup, customer not home) are carried to the business's
// delivery behind the company's, as their taps are: the business told, its
// customer told, its order showing what was said and who was told.
func TestVoiceRidersCompany(t *testing.T) {
	w, ada := newDispatchWorld(t, "Ada Stores")
	w.srv.Messages.PerHour, w.srv.Messages.PerDay = 200, 500
	rv := newRiderVoice(w)
	swift := w.tenant(t, "Swift Dispatch", "swift@dispatch.test")
	swiftID := tenantOf(t, swift)
	swift.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": true})
	swift.must(200, "PUT", "/v1/languages", map[string]any{"voice_notes": true})
	ada.must(201, "POST", "/v1/links", map[string]any{"business": swiftID, "role": "supplier"})
	l := swift.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)
	swift.must(200, "POST", "/v1/links/"+l["id"].(string)+"/accept", nil)
	w.srv.WaitBackground()
	m := ada.must(201, "POST", "/v1/riders", map[string]any{"name": "Swift Dispatch", "phone": "+2348031110091", "zones": []string{"Lekki"}, "fee_kobo": 150000})["rider"].(map[string]any)
	ada.must(200, "PATCH", "/v1/riders/"+m["id"].(string), map[string]any{"link_id": l["id"]})
	const musa = "+2348031110092"
	path := strings.TrimPrefix(swift.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
	loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
	w.whatsapp(t, musa, loc.Query().Get("text"))
	swift.must(201, "POST", "/v1/riders", map[string]any{"name": "Musa Bello", "phone": musa, "fee_kobo": 80000})

	ref := w.order(t, "none")
	ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/offer", map[string]any{"rider_id": m["id"]})
	w.tick(t)
	w.press(t, musa, w.graph.Last(t, musa).Buttons[0].ID)
	w.tick(t)
	if d := deliveryOf(t, ada, ref); d["status"] != "accepted" {
		t.Fatalf("Ada's delivery accepted: %v", d)
	}
	// On my way, before pickup: Ada is told too.
	if got := riderNote(t, w, rv, musa, "I dey come"); !strings.Contains(got, "on the way to pick it up") {
		t.Fatalf("on my way: %q", got)
	}
	button := func(title string) {
		t.Helper()
		sent := w.graph.Sent(musa)
		for i := len(sent) - 1; i >= 0; i-- {
			for _, b := range sent[i].Buttons {
				if b.Title == title {
					w.press(t, musa, b.ID)
					w.tick(t)
					return
				}
			}
		}
		t.Fatalf("no %s button: %+v", title, w.graph.Last(t, musa))
	}
	button("Picked up")
	button("Arrived")
	if d := deliveryOf(t, ada, ref); d["status"] != "arrived" {
		t.Fatalf("Ada's delivery at the door: %v", d)
	}
	// Customer not home: Ada and her customer told, as a tap would.
	if got := riderNote(t, w, rv, musa, "customer no dey house"); !strings.Contains(got, "customer not home") {
		t.Fatalf("not home: %q", got)
	}
	if n := countOf(t, w, `SELECT count(*) FROM alerts WHERE tenant_id = $1 AND kind = 'dispatch.not_home'`, w.biz); n != 1 {
		t.Fatalf("Ada told not home: %d", n)
	}
	if n := countOf(t, w, `SELECT count(*) FROM platform_messages WHERE tenant_id = $1 AND dedup_key LIKE 'delivery:not-home-%'`, w.biz); n != 1 {
		t.Fatalf("Ada's customer told not home: %d", n)
	}
	said, _ := ada.must(200, "GET", "/v1/storefront/orders/"+ref, nil)["said"].([]any)
	var steps []string
	for _, x := range said {
		s := x.(map[string]any)
		steps = append(steps, fmt.Sprint(s["step"], ":", s["by"], ":", s["told"]))
	}
	if strings.Join(steps, " | ") != "on_my_way:Musa Bello:Ada Stores | not_home:Musa Bello:Bola and Ada Stores" {
		t.Fatalf("Ada's said lines: %v", steps)
	}
	if d := deliveryOf(t, ada, ref); d["status"] != "arrived" {
		t.Fatalf("not home moved Ada's: %v", d)
	}
}

// otherShop is a second business in the dispatch world taking orders for
// delivery to Lekki: its owner, and a maker of accepted orders.
func otherShop(t *testing.T, w *dispatchWorld, name, email, slug string) (*client, uuid.UUID, func() string) {
	t.Helper()
	ctx := context.Background()
	c := w.tenant(t, name, email)
	biz := uuid.MustParse(tenantOf(t, c))
	tpl, _ := templates.Default().Get("storefront-order")
	def, err := tpl.Instantiate(map[string]any{}, "Storefront order")
	if err != nil {
		t.Fatal(err)
	}
	wf := w.env.PublishIn(t, biz, string(def))
	var sf storefront.Storefront
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{biz}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO triggers (id, tenant_id, workflow_id, version, environment, type, storefront_action) VALUES ($1, $2, $3, 1, 'prod', 'storefront', 'order')`,
			uuid.New(), biz, wf); err != nil {
			return err
		}
		if _, err := storefront.Save(ctx, tx, biz, slug, storefront.Card{Name: name, Address: "1 Market Road, Yaba"}, nil, storefront.Columns{}, "user:owner"); err != nil {
			return err
		}
		if _, err := storefront.SaveAction(ctx, tx, biz, storefront.Action{Kind: "order", Enabled: true, Payment: "after_accept",
			Options: storefront.ActionOptions{Delivery: true, Zones: []storefront.Zone{{Name: "Lekki", FeeKobo: 150000}}}}); err != nil {
			return err
		}
		sf, err = storefront.Publish(ctx, tx, biz, "shops.test", "user:owner", false)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	order := func() string {
		t.Helper()
		ref := storefront.NewReference(slug)
		key, hash := storefront.NewStatusKey()
		sub := storefront.Submission{Kind: "order", Customer: storefront.Customer{Name: "Kemi Obi", Phone: fmt.Sprintf("+2348038%06d", time.Now().UnixNano()%1000000), Address: "3 Admiralty Way"},
			Basket: []storefront.Line{{ID: "1", Name: "Suya", Quantity: 1, PriceKobo: 300000, LineKobo: 300000}}, TotalKobo: 450000, Zone: "Lekki", DeliveryKobo: 150000,
			Fulfilment: "delivery", Payment: "none", Channel: "direct", Submitted: time.Now(), StatusKey: key}
		ct, err := storefront.SealSubmission(w.key, sf.ID, ref, sub)
		if err != nil {
			t.Fatal(err)
		}
		idem := make([]byte, 32)
		copy(idem, ref)
		var got *string
		if err := w.env.DB.PublicPool(t, 1).QueryRow(ctx, `SELECT taskiem_public_submit($1, 'order', $2, $3, $4, $5)`, sf.ID, ref, idem, hash, ct).Scan(&got); err != nil || got == nil {
			t.Fatalf("submit: %v %v", got, err)
		}
		if err := w.orders.Drain(ctx); err != nil {
			t.Fatal(err)
		}
		if _, err := w.orders.Decide(ctx, biz, ref, "accept", "", "user:owner"); err != nil {
			t.Fatal(err)
		}
		return ref
	}
	return c, biz, order
}

// V6-8: a rider's voice note on Taskiem's own number, for a delivery of a
// business other than the one first checked, is that business's: its
// voice must be on, and the note counts there. Off there, nothing moves.
func TestVoiceRidersTwoBusinesses(t *testing.T) {
	w, ada := newDispatchWorld(t, "Ada Stores")
	rv := newRiderVoice(w)
	ada.must(200, "PUT", "/v1/languages", map[string]any{"voice_notes": true})
	bisi, bisiID, bisiOrder := otherShop(t, w, "Bisi Foods", "bisi@bisi.test", "bisi-foods")
	// Voice off at Bisi's (Settings › Voice: on by default).
	bisi.must(200, "PUT", "/v1/voice/settings", map[string]any{"on": false, "keep_days": 90})
	const musa = "+2348031110101"
	riderIn := func(c *client) string {
		t.Helper()
		path := strings.TrimPrefix(c.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
		loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
		w.whatsapp(t, musa, loc.Query().Get("text"))
		return c.must(201, "POST", "/v1/riders", map[string]any{"name": "Musa Bello", "phone": musa, "zones": []string{"Lekki"}, "fee_kobo": 100000})["rider"].(map[string]any)["id"].(string)
	}
	adaRider, bisiRider := riderIn(ada), riderIn(bisi)
	// Bisi's (voice off there) picked up first; Ada's (voice on) accepted
	// since, the newest.
	bref := bisiOrder()
	bisi.must(200, "POST", "/v1/storefront/orders/"+bref+"/offer", map[string]any{"rider_id": bisiRider})
	bd := deliveryOf(t, bisi, bref)
	for _, step := range []string{"accept", "picked_up"} {
		if _, err := w.srv.Dispatch.Press(context.Background(), bisiID, uuid.MustParse(bd["id"].(string)), step); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(10 * time.Millisecond)
	aref := w.order(t, "none")
	ada.must(200, "POST", "/v1/storefront/orders/"+aref+"/offer", map[string]any{"rider_id": adaRider})
	ad := deliveryOf(t, ada, aref)
	if _, err := w.srv.Dispatch.Press(context.Background(), w.biz, uuid.MustParse(ad["id"].(string)), "accept"); err != nil {
		t.Fatal(err)
	}
	// At the door: only Bisi's is on its way. Voice is off at Bisi's, so the
	// note is not read as a step, nor counted there.
	if got := riderNote(t, w, rv, musa, "I don reach"); !strings.Contains(got, "does not take voice notes, so nothing was changed. Please type your step") {
		t.Fatalf("voice off, not told to type it: %q", got)
	}
	if d := deliveryOf(t, bisi, bref); d["status"] != "picked_up" {
		t.Fatalf("Bisi's moved by voice with voice off there: %v", d)
	}
	if n := countOf(t, w, `SELECT count(*) FROM delivery_said WHERE tenant_id = $1`, bisiID); n != 0 {
		t.Fatalf("said at Bisi's: %d", n)
	}
	// Voice on at Bisi's: the note moves it, counted there.
	bisi.must(200, "PUT", "/v1/voice/settings", map[string]any{"on": true, "keep_days": 90})
	if got := riderNote(t, w, rv, musa, "I don reach"); !strings.Contains(got, bref+" at the door") {
		t.Fatalf("at the door at Bisi's: %q", got)
	}
	if n := countOf(t, w, `SELECT count(*) FROM delivery_said WHERE tenant_id = $1 AND seconds > 0`, bisiID); n != 1 {
		t.Fatalf("counted at Bisi's: %d", n)
	}
}

// VF8 vf-wa-rider-ask: on WhatsApp, Which one? and the cash question come
// with a button for each answer, and a tap answers them as the app's do:
// the words read again with the one chosen, or the cash put right.
func TestVoiceRidersWhatsAppAnswers(t *testing.T) {
	w, ada := newDispatchWorld(t, "Ada Stores")
	rv := newRiderVoice(w)
	ada.must(200, "PUT", "/v1/languages", map[string]any{"voice_notes": true})
	const musa, tunde = "+2348031110091", "+2348031110092"
	path := strings.TrimPrefix(ada.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
	loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
	w.whatsapp(t, musa, loc.Query().Get("text"))
	rider := ada.must(201, "POST", "/v1/riders", map[string]any{"name": "Musa Bello", "phone": musa, "zones": []string{"Lekki"}, "fee_kobo": 100000})["rider"].(map[string]any)["id"].(string)
	n := 0
	note := func(said string) whatsapptest.Sent {
		t.Helper()
		n++
		id := fmt.Sprintf("m-ask-%d", n)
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
	// Which one? Two accepted: a button for each, and a tap picks that one up.
	a, b := offer("none"), offer("none")
	ask := note("picked up")
	if !strings.Contains(ask.Text, "Which one did you pick up?") || len(ask.Buttons) != 2 || ask.Buttons[0].Title != a && ask.Buttons[1].Title != a {
		t.Fatalf("which one: %+v", ask)
	}
	pick := ask.Buttons[0]
	if pick.Title != b {
		pick = ask.Buttons[1]
	}
	w.press(t, musa, pick.ID)
	if deliveryOf(t, ada, b)["status"] != "picked_up" || deliveryOf(t, ada, a)["status"] != "accepted" {
		t.Fatalf("the one tapped: %v / %v", deliveryOf(t, ada, b)["status"], deliveryOf(t, ada, a)["status"])
	}
	// Another's tap of Musa's button does nothing.
	if got := w.waSend(t, tunde, whatsapptest.ButtonReply(ask.Buttons[0].ID, ask.Buttons[0].Title)); len(got) != 1 || deliveryOf(t, ada, a)["status"] != "accepted" {
		t.Fatalf("another's tap: %+v", got)
	}
	// The cash question: all of it, tapped, is recorded.
	c := offer("on_delivery")
	note("picked up " + c)
	note("I don reach " + c)
	cash := note("delivered " + c + " collected 5,000")
	if len(cash.Buttons) != 2 || !strings.Contains(cash.Buttons[0].Title, "all of it") || !strings.Contains(cash.Buttons[1].Title, "short") {
		t.Fatalf("the cash question: %+v", cash)
	}
	if d := deliveryOf(t, ada, c); d["status"] != "arrived" {
		t.Fatalf("asked, nothing recorded: %v", d)
	}
	w.press(t, musa, cash.Buttons[0].ID)
	if d := deliveryOf(t, ada, c); d["status"] != "delivered" || d["paid_how"] != "cash" {
		t.Fatalf("all of it: %v", d)
	}
}

// VF9 vf-gap-tg-rider: a rider tapped in on Telegram says a step in a voice
// note, as on WhatsApp: read as their words, the delivery moved, replied
// with Wrong one?, counted in the business's voice.
func TestVoiceRidersTelegram(t *testing.T) {
	w, ada := newDispatchWorld(t, "Ada Stores")
	rv := newRiderVoice(w)
	ada.must(200, "PUT", "/v1/languages", map[string]any{"voice_notes": true})
	const tunde = int64(7191)
	path := strings.TrimPrefix(ada.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
	loc, _ := url.Parse(w.page(t, path+"/telegram", nil).Header().Get("Location"))
	w.telegram(t, tunde, func(id int64) []byte { return telegramtest.Start(id, tunde, "", loc.Query().Get("start")) })
	w.telegram(t, tunde, func(id int64) []byte { return telegramtest.ContactMessage(id, tunde, "+2348031110093", tunde) })
	if r := ada.must(201, "POST", "/v1/riders", map[string]any{"name": "Tunde Ade", "phone": "+2348031110093", "zones": []string{"Lekki"}})["rider"].(map[string]any); r["reached"] != "telegram" {
		t.Fatalf("tunde %v", r)
	}
	ref := w.order(t, "none")
	ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/offer", map[string]any{})
	w.tick(t)
	offer := w.bot.Last(t, tunde)
	w.telegram(t, tunde, func(id int64) []byte {
		return telegramtest.Callback(id, tunde, offer.MessageID, fmt.Sprintf("q%d", id), offer.Keyboard[0][0].Data)
	})
	if d := deliveryOf(t, ada, ref); d["status"] != "accepted" {
		t.Fatalf("accepted: %v", d)
	}
	w.bot.SetFile("v-tg-1", "voice/v-tg-1.oga", rv.recording("I don pick am"), 0)
	got := w.telegram(t, tunde, func(id int64) []byte { return telegramtest.VoiceMessage(id, tunde, "v-tg-1", 3) })
	var said string
	for _, c := range got {
		if c.Method == "sendMessage" && strings.Contains(c.Text, "picked up") {
			said = c.Text
		}
	}
	if !strings.Contains(said, ref+" picked up") || deliveryOf(t, ada, ref)["status"] != "picked_up" {
		t.Fatalf("picked up by voice on Telegram: %q, %v", said, deliveryOf(t, ada, ref)["status"])
	}
	if n := countOf(t, w, `SELECT count(*) FROM delivery_said WHERE tenant_id = $1 AND seconds > 0 AND channel = 'telegram'`, w.biz); n != 1 {
		t.Fatalf("counted in the business's voice: %d", n)
	}
}

// A rider who took a delivery says they can't after all (VF9
// vf-gap-release): given back before the pickup, the business told; after
// the pickup, refused with what to do.
func TestVoiceRiderGivesBack(t *testing.T) {
	w, ada := newDispatchWorld(t, "Ada Stores")
	rv := newRiderVoice(w)
	ada.must(200, "PUT", "/v1/languages", map[string]any{"voice_notes": true})
	const musa = "+2348031110071"
	path := strings.TrimPrefix(ada.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
	loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
	w.whatsapp(t, musa, loc.Query().Get("text"))
	rider := ada.must(201, "POST", "/v1/riders", map[string]any{"name": "Musa Bello", "phone": musa, "zones": []string{"Lekki"}})["rider"].(map[string]any)["id"].(string)
	n := 0
	note := func(said string) string {
		t.Helper()
		n++
		id := fmt.Sprintf("m-back-%d", n)
		w.graph.AddMedia(id, "audio/ogg; codecs=opus", rv.recording(said), 0)
		got := w.waSend(t, musa, whatsapptest.Audio(id, "audio/ogg; codecs=opus", true))
		var all []string
		for _, m := range got {
			all = append(all, m.Text)
		}
		return strings.Join(all, "\n")
	}
	take := func() string {
		t.Helper()
		ref := w.order(t, "none")
		ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/offer", map[string]any{"rider_id": rider})
		w.tick(t)
		w.press(t, musa, w.graph.Last(t, musa).Buttons[0].ID)
		if d := deliveryOf(t, ada, ref); d["status"] != "accepted" {
			t.Fatalf("accepted: %v", d)
		}
		return ref
	}
	ref := take()
	got := note("I can't do it")
	if d := deliveryOf(t, ada, ref); d["status"] != "released" {
		t.Fatalf("given back by voice: %q, %v", got, d["status"])
	}
	if n := countOf(t, w, `SELECT count(*) FROM alerts WHERE tenant_id = $1 AND kind = 'dispatch.rider_released'`, w.biz); n != 1 {
		t.Fatalf("the business told: %d", n)
	}
	// Picked up: refused, and told what to do.
	ref = take()
	note("I don pick am")
	got = note("I can't do it")
	if d := deliveryOf(t, ada, ref); d["status"] != "picked_up" || !strings.Contains(got, "call them") {
		t.Fatalf("after the pickup: %q, %v", got, d["status"])
	}
}

// A typed Can't with two deliveries held asks which one, a button each,
// and gives back only the one chosen; "can't TK-…" names it.
func TestRiderTypedCantAsksWhich(t *testing.T) {
	w, ada := newDispatchWorld(t, "Ada Stores")
	const musa = "+2348031110072"
	path := strings.TrimPrefix(ada.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
	loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
	w.whatsapp(t, musa, loc.Query().Get("text"))
	rider := ada.must(201, "POST", "/v1/riders", map[string]any{"name": "Musa Bello", "phone": musa, "zones": []string{"Lekki"}})["rider"].(map[string]any)["id"].(string)
	take := func() string {
		t.Helper()
		ref := w.order(t, "none")
		ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/offer", map[string]any{"rider_id": rider})
		w.tick(t)
		w.press(t, musa, w.graph.Last(t, musa).Buttons[0].ID)
		return ref
	}
	a, b, c := take(), take(), take()
	got := w.whatsapp(t, musa, "can't")
	if len(got) == 0 || !strings.Contains(got[len(got)-1].Text, "Which one can't you do?") || len(got[len(got)-1].Buttons) != 3 {
		t.Fatalf("asked which: %+v", got)
	}
	for _, ref := range []string{a, b, c} {
		if d := deliveryOf(t, ada, ref); d["status"] != "accepted" {
			t.Fatalf("%s moved before a choice: %v", ref, d["status"])
		}
	}
	var pick string
	for _, bt := range got[len(got)-1].Buttons {
		if bt.Title == b {
			pick = bt.ID
		}
	}
	w.press(t, musa, pick)
	if deliveryOf(t, ada, b)["status"] != "released" || deliveryOf(t, ada, a)["status"] != "accepted" || deliveryOf(t, ada, c)["status"] != "accepted" {
		t.Fatalf("only %s given back: %v %v %v", b, deliveryOf(t, ada, a)["status"], deliveryOf(t, ada, b)["status"], deliveryOf(t, ada, c)["status"])
	}
	w.whatsapp(t, musa, "can't "+strings.ToLower(c))
	if deliveryOf(t, ada, c)["status"] != "released" || deliveryOf(t, ada, a)["status"] != "accepted" {
		t.Fatalf("named: %v %v", deliveryOf(t, ada, a)["status"], deliveryOf(t, ada, c)["status"])
	}
}
