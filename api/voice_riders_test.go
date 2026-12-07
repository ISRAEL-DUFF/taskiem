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

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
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
	if strings.Join(steps, " ") != "accept on_my_way picked_up arrived not_home delivered" {
		t.Fatalf("the business's said lines: %v", said)
	}
	if last := said[len(said)-1].(map[string]any); last["words"] != "delivered" || last["wrong_at"] == nil {
		t.Fatalf("the last said line: %v", last)
	}
	if ds := ada.must(200, "GET", "/v1/storefront/orders/"+ref+"/deliveries", nil)["deliveries"].([]any); len(ds[0].(map[string]any)["said"].([]any)) != 6 {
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
	if n := countOf(t, w, `SELECT count(*) FROM delivery_said WHERE tenant_id = $1 AND seconds > 0`, w.biz); n != 6 {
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
