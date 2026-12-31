package api_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/voice"
)

// Paying by voice (docs/spec/voice.md §38): the payment carries what was
// heard, waits one hour for its proof and no longer, whatever the proof;
// prepared again it is a new payment the command follows; paid, the
// command waits for no one.
func TestVoicePaymentWaitsAnHour(t *testing.T) {
	ctx := context.Background()
	g := newPayVoice(t, true)
	g.save(t, "mum", "Mum", "0123456789")
	if _, err := g.w.env.DB.Admin.Exec(ctx, `SELECT taskiem_wa_pin_set($1, $2)`, userID(t, g.owner), pinHash("4829")); err != nil {
		t.Fatal(err)
	}
	pinAge(t, g.w, g.owner, "2 days")
	key := addPasskey(t, g.owner, "Phone")
	payment := func(id string) map[string]any {
		t.Helper()
		return g.owner.must(200, "GET", "/v1/payments/"+id, nil)["payment"].(map[string]any)
	}
	toSort := func() float64 {
		t.Helper()
		l := g.owner.must(200, "GET", "/v1/voice/commands?tab=to_sort", nil)
		if n := l["to_sort"].(float64); int(n) != len(anyList(l["commands"])) {
			t.Fatalf("counted and listed apart: %v", l)
		}
		return l["to_sort"].(float64)
	}
	command := func(id string) map[string]any {
		t.Helper()
		return anyList(g.owner.must(200, "GET", "/v1/voice/commands?ids="+id, nil)["commands"])[0].(map[string]any)
	}

	v := g.say(t, "send 2k to @mum")
	if v["state"] != "ready_to_pay" {
		t.Fatalf("ready: %v", v)
	}
	id := v["made_id"].(string)
	x := payment(id)
	said, _ := x["voice"].(map[string]any)
	if said["heard"] != "send 2k to @mum" || said["command"] != v["id"] || said["check"] != nil || x["ran_out"] != nil {
		t.Fatalf("what was heard: %v", x)
	}
	until, err := time.Parse(time.RFC3339Nano, x["expires_at"].(string))
	if left := time.Until(until); err != nil || left < 58*time.Minute || left > 61*time.Minute {
		t.Fatalf("one hour: %v %v", x["expires_at"], err)
	}
	if p := command(v["id"].(string))["payment"].(map[string]any); p["status"] != "prepared" || p["amount_kobo"] != float64(200000) || p["ran_out"] != false {
		t.Fatalf("the command's payment: %v", p)
	}
	if n := toSort(); n != 1 {
		t.Fatalf("to sort: %v", n)
	}
	// One not said by voice waits as before.
	typed := g.owner.must(201, "POST", "/v1/payments", map[string]any{"payee": "mum", "amount_kobo": 300000, "purpose": "other"})["payment"].(map[string]any)
	if typed["expires_at"] != nil || typed["voice"] != nil {
		t.Fatalf("typed: %v", typed)
	}
	g.owner.must(409, "POST", "/v1/payments/"+id+"/again", nil)

	// Its hour gone: no way to confirm it, whatever the proof.
	if _, err := g.w.env.DB.Admin.Exec(ctx, `UPDATE payments SET expires_at = now() - interval '1 second' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	for _, body := range []map[string]any{{}, {"pin": "4829"}, {"passkey": stepUp(t, g.owner, key, "money.pay", "payment:"+id)}} {
		if e := g.owner.must(409, "POST", "/v1/payments/"+id+"/confirm", body); e["code"] != "ran_out" {
			t.Fatalf("ran out, %v: %v", body, e)
		}
	}
	if x = payment(id); x["ran_out"] != true || x["status"] != "prepared" {
		t.Fatalf("ran out: %v", x)
	}
	if n := toSort(); n != 0 {
		t.Fatalf("one that ran out still waits: %v", n)
	}
	if p := command(v["id"].(string))["payment"].(map[string]any); p["ran_out"] != true {
		t.Fatalf("the command says so: %v", p)
	}

	// Tidied: told in the bell once, and it can still be prepared again.
	for range 2 {
		if err := g.w.srv.WhatsAppTick(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if c := command(v["id"].(string)); c["state"] != "ready_to_pay" {
		t.Fatalf("one that ran out is closed at once: %v", c)
	}
	var told, count int
	if err := g.w.env.DB.Admin.QueryRow(ctx, `SELECT count(*), coalesce(max(count), 0) FROM notifications WHERE kind = 'voice_pay_ran_out' AND link = $1`, "/payments/"+id).Scan(&told, &count); err != nil || told != 1 || count != 1 {
		t.Fatalf("told once that it ran out: %d, %d times, %v", told, count, err)
	}

	// Prepared again: a new payment with an hour of its own, once only.
	next := g.owner.must(201, "POST", "/v1/payments/"+id+"/again", nil)["payment"].(map[string]any)
	if next["id"] == id || next["expires_at"] == nil || next["ran_out"] != nil || next["amount_kobo"] != float64(200000) || next["voice"].(map[string]any)["heard"] != "send 2k to @mum" {
		t.Fatalf("prepared again: %v", next)
	}
	g.owner.must(409, "POST", "/v1/payments/"+id+"/again", nil)
	if x = payment(id); x["status"] != "cancelled" {
		t.Fatalf("the old one let go: %v", x)
	}
	id = next["id"].(string)
	if c := command(v["id"].(string)); c["made_id"] != id || c["state"] != "ready_to_pay" || toSort() != 1 {
		t.Fatalf("the command follows it: %v", c)
	}
	g.owner.must(202, "POST", "/v1/payments/"+id+"/confirm", map[string]any{"pin": "4829"})
	if n := toSort(); n != 0 {
		t.Fatalf("paid and still to sort: %v", n)
	}

	// Cancelled: the same, and the sweep closes the command.
	v = g.say(t, "send 3k to @mum")
	g.owner.must(200, "POST", "/v1/payments/"+v["made_id"].(string)+"/cancel", nil)
	if n := toSort(); n != 0 {
		t.Fatalf("cancelled and still to sort: %v", n)
	}
	if err := g.w.srv.WhatsAppTick(ctx); err != nil {
		t.Fatal(err)
	}
	if c := command(v["id"].(string)); c["state"] != "nothing" {
		t.Fatalf("closed: %v", c)
	}
}

// An amount far over the usual is said so on the sheet: a nought misheard
// is the likeliest mistake.
func TestVoicePaymentAmountChecked(t *testing.T) {
	ctx := context.Background()
	g := newPayVoice(t, true)
	g.save(t, "mum", "Mum", "0123456789")
	check := func(said string) string {
		t.Helper()
		v := g.say(t, said)
		if v["state"] != "ready_to_pay" {
			t.Fatalf("%q: %v", said, v)
		}
		x := g.owner.must(200, "GET", "/v1/payments/"+v["made_id"].(string), nil)["payment"].(map[string]any)
		w, _ := x["voice"].(map[string]any)["check"].(string)
		return w
	}
	// Too few payments to know the usual: over the big figure (D21).
	if got := check("send 20k to @mum"); got != "" {
		t.Fatalf("an everyday amount: %q", got)
	}
	if got := check("send 200k to @mum"); !strings.HasPrefix(got, "A big amount") {
		t.Fatalf("a big amount: %q", got)
	}
	// Five of ₦2,000 paid: ₦20,000 is much more, ₦4,000 is not.
	if _, err := g.w.env.DB.Admin.Exec(ctx, `INSERT INTO payments (id, tenant_id, payee_title, bank_name, bank_code, account_sealed, last4, amount_kobo, purpose, prepared_by, status, confirmed_by, confirmed_at, finished_at)
		SELECT gen_random_uuid(), tenant_id, payee_title, bank_name, bank_code, account_sealed, last4, 200000, purpose, prepared_by, 'paid', prepared_by, now(), now()
		FROM (SELECT * FROM payments LIMIT 1) p, generate_series(1, 5)`); err != nil {
		t.Fatal(err)
	}
	if got := check("send 20k to @mum"); !strings.HasPrefix(got, "Much more than you usually send") {
		t.Fatalf("ten times the usual: %q", got)
	}
	if got := check("send 4k to @mum"); got != "" {
		t.Fatalf("twice the usual: %q", got)
	}
}

// Two accounts and none said: asked which, a tap each, before anything is
// prepared; the tap prepares it.
func TestVoicePaymentWhichAccount(t *testing.T) {
	g := newPayVoice(t, true)
	g.owner.must(201, "POST", "/v1/saved", map[string]any{"name": "mum", "title": "Mum", "bank_name": "Access Bank", "account_number": "0123456789"})
	g.owner.must(201, "POST", "/v1/saved/group", map[string]any{"name": "mum", "saved": map[string]any{"title": "Mum", "bank_name": "Wema Bank Plc", "account_number": "2222225485"}})
	v := g.say(t, "send 2k to @mum")
	if v["state"] != "unsorted" || v["ask"] != "chat" || v["made_id"] != nil || v["question"] != "Which account for @mum?" || v["amount_kobo"] != float64(200000) || !strings.HasPrefix(v["action"].(string), "pay.") {
		t.Fatalf("asked which: %v", v)
	}
	tap := ""
	for _, c := range anyList(v["choices"]) {
		if c := c.(map[string]any); strings.Contains(c["label"].(string), "5485") {
			tap = c["value"].(string)
		}
	}
	if tap == "" {
		t.Fatalf("a tap for each: %v", v["choices"])
	}
	got := g.owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": tap})
	if got["state"] != "ready_to_pay" {
		t.Fatalf("tapped: %v", got)
	}
	x := g.owner.must(200, "GET", "/v1/payments/"+got["made_id"].(string), nil)["payment"].(map[string]any)
	if !strings.HasSuffix(x["account"].(string), "5485") || x["voice"].(map[string]any)["heard"] != "send 2k to @mum" {
		t.Fatalf("to the one tapped: %v", x)
	}
	// Changed to the other: the same hour, and the command follows.
	var other string
	for _, s := range anyList(g.owner.must(200, "GET", "/v1/payments/"+x["id"].(string)+"/choices", nil)["choices"]) {
		if s := s.(map[string]any); s["taken"] == false {
			other = s["part"].(map[string]any)["id"].(string)
		}
	}
	next := g.owner.must(200, "POST", "/v1/payments/"+x["id"].(string)+"/change", map[string]any{"saved_id": other})["payment"].(map[string]any)
	if next["expires_at"] == nil || next["expires_at"] != x["expires_at"] {
		t.Fatalf("the hour kept: %v %v", next["expires_at"], x["expires_at"])
	}
	if c := anyList(g.owner.must(200, "GET", "/v1/voice/commands?ids="+v["id"].(string), nil)["commands"])[0].(map[string]any); c["made_id"] != next["id"] {
		t.Fatalf("the command follows: %v", c)
	}
}

// Words only the model reads as a purchase: the payment it prepares waits
// for its proof as one the words say outright, with its hour; a reading
// that asks how much, answered, the same.
func TestVoicePaymentTheModelRead(t *testing.T) {
	w := newBillsWorld(t, "Ada Stores")
	w.srv.Media = newProjectStorage(t).service()
	w.sv.SetBalance(w.wallet(t), 50_000_000)
	const heard = "recharge this MTN phone number 08031234567 with 500 naira"
	w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN}, Model: &ai.Fake{Respond: func(ai.Request) (*ai.Response, error) {
		return &ai.Response{Text: `{"kind":"command","id":"","pick":"","values":[],"command":"recharge N500 MTN airtime to [PHONE_1]","reply":""}`}, nil
	}}}
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(voice.Audio) (voice.Transcript, error) {
		return voice.Transcript{Text: heard}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	id := uuid.New()
	if code, got := w.owner.voiceSay(t, id, voice.TestOgg(2, 300), time.Now()); code != 202 {
		t.Fatalf("said: %d %v", code, got)
	}
	v := w.owner.voiceEnded(t, id)
	if v["state"] != "ready_to_pay" || v["made_kind"] != "payment" || v["action"] != "bills.buy" || v["amount_kobo"] != float64(50000) || !strings.Contains(v["line"].(string), "₦500 MTN airtime") {
		t.Fatalf("ready: %v", v)
	}
	x := w.owner.must(200, "GET", "/v1/payments/"+v["made_id"].(string), nil)["payment"].(map[string]any)
	if x["status"] != "prepared" || x["expires_at"] == nil || x["voice"].(map[string]any)["heard"] != heard {
		t.Fatalf("its hour and its words: %v", x)
	}
	if n := w.owner.must(200, "GET", "/v1/voice/commands?tab=to_sort", nil)["to_sort"]; n != float64(1) {
		t.Fatalf("waits: %v", n)
	}
}

// Prepare it again tapped twice at once: one new payment waits, not two.
func TestVoicePaymentPreparedAgainOnce(t *testing.T) {
	ctx := context.Background()
	g := newPayVoice(t, true)
	g.save(t, "mum", "Mum", "0123456789")
	id := g.say(t, "send 2k to @mum")["made_id"].(string)
	if _, err := g.w.env.DB.Admin.Exec(ctx, `UPDATE payments SET expires_at = now() - interval '1 second' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	codes := make([]int, 4)
	for i := range codes {
		wg.Go(func() { codes[i], _ = g.owner.do("POST", "/v1/payments/"+id+"/again", nil) })
	}
	wg.Wait()
	made := 0
	for _, c := range codes {
		if c == 201 {
			made++
		} else if c != 409 {
			t.Fatalf("codes: %v", codes)
		}
	}
	var waiting int
	if err := g.w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM payments WHERE status = 'prepared'`).Scan(&waiting); err != nil || made != 1 || waiting != 1 {
		t.Fatalf("one waits: %v, %d prepared, %v", codes, waiting, err)
	}
}
