package api_test

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	payconn "github.com/israel-duff/taskiem/connectors/payments"
	"github.com/israel-duff/taskiem/connectors/paystack"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/webauthn"
)

// payVoice is a business with a payments account (paystack, as
// TestPayOnePerson's), saved accounts, and voice on.
type payVoice struct {
	w     *waWorld
	owner *client
	mu    sync.Mutex
	words map[string]string
	pad   int
}

func newPayVoice(t *testing.T, paying bool) *payVoice {
	t.Helper()
	w := newWAWorld(t)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.LoginBurst = 100
	w.srv.Media = newProjectStorage(t).service()
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	w.srv.AccountRails = payRails{}
	for _, c := range []*connector.Connector{payconn.New(w.srv.PaymentsOps()), paystack.New(paystack.Options{})} {
		if err := w.env.Registry.Register(c); err != nil {
			t.Fatal(err)
		}
	}
	banks := []map[string]any{{"name": "Access Bank", "code": "044"}, {"name": "Wema Bank Plc", "code": "035"}}
	w.srv.BillBanks = func(context.Context, uuid.UUID, string) ([]map[string]any, error) { return banks, nil }
	g := &payVoice{w: w, words: map[string]string{}, pad: 300}
	g.owner = w.tenant(t, "Ada Foods", fmt.Sprintf("ada%d@vpay.test", time.Now().UnixNano()))
	if paying {
		g.owner.must(201, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "paystack@1", "name": "main", "mode": "test",
			"credentials": map[string]string{"secret_key": "sk_test_good"}})
	}
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		g.mu.Lock()
		defer g.mu.Unlock()
		return voice.Transcript{Text: g.words[string(a.Data)]}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	return g
}

func (g *payVoice) say(t *testing.T, said string) map[string]any {
	t.Helper()
	g.mu.Lock()
	g.pad++
	data := voice.TestOgg(2, g.pad)
	g.words[string(data)] = said
	g.mu.Unlock()
	id := uuid.New()
	if code, got := g.owner.voiceSay(t, id, data, time.Now()); code != 202 {
		t.Fatalf("%q: %d %v", said, code, got)
	}
	return g.owner.voiceEnded(t, id)
}

func (g *payVoice) save(t *testing.T, name, title, number string) {
	t.Helper()
	g.owner.must(201, "POST", "/v1/saved", map[string]any{"name": name, "title": title, "kind": "bank_account", "bank_name": "Access Bank", "account_number": number})
}

// VC2: paying by voice. A saved account by its name ("pay Chidi 5k") is
// made ready, read back as the bank holds it; a name not saved is asked
// about, the saved accounts closest as taps, or an account number and bank
// as the answer; nothing is paid but with the PIN.
func TestVoicePaysByName(t *testing.T) {
	g := newPayVoice(t, true)
	g.save(t, "chidi", "Chidi Okeke", "0123456789")
	g.save(t, "bayo", "Bayo Rice Mills", "0123456788")
	ready := func(said string, v map[string]any, who string) {
		t.Helper()
		q, _ := v["question"].(string)
		if v["state"] != "ready_to_pay" || v["made_kind"] != "payment" || !strings.HasPrefix(q, "Pay ₦") || !strings.Contains(q, who) || !strings.Contains(q, "••") {
			t.Fatalf("%q: ready to pay, read back: %v", said, v)
		}
	}
	// By the name as said: a word of its title, or the whole of it.
	ready("send 5,000 to Chidi for delivery", g.say(t, "send 5,000 to Chidi for delivery"), "Chidi Okeke")
	ready("send 5k to Chidi Okeke for delivery", g.say(t, "send 5k to Chidi Okeke for delivery"), "Chidi Okeke")
	ready("pay Chidi 5k", g.say(t, "pay Chidi 5k"), "Chidi Okeke")
	if v := g.say(t, "pay Chidi 5k"); strings.Contains(v["question"].(string), "The fee") || !strings.HasSuffix(v["question"].(string), "for other?") {
		t.Fatalf("the read-back is the payment, no more: %v", v["question"])
	}

	// Not saved: who they are, asked.
	v := g.say(t, "pay Tunde 5k for transport")
	var tap string
	for _, c := range anyList(v["choices"]) {
		if c.(map[string]any)["label"] == "Bayo Rice Mills" || c.(map[string]any)["label"] == "Chidi Okeke" {
			tap = c.(map[string]any)["value"].(string)
		}
	}
	if v["state"] != "unsorted" || v["ask"] != "chat" || !strings.HasPrefix(v["question"].(string), "Who is Tunde?") {
		t.Fatalf("who is Tunde: %v", v)
	}
	// An account number and bank answered: checked with the bank, ready.
	got := g.owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "0123456787 access"})
	ready("Tunde, by account number", got, "BAYO RICE MILLS")
	// Or one of the saved accounts, tapped.
	v = g.say(t, "pay Tunde 5k")
	if tap == "" {
		for _, c := range anyList(v["choices"]) {
			if s, _ := c.(map[string]any)["value"].(string); strings.HasPrefix(s, "r:pw:") {
				tap = s
			}
		}
	}
	if tap == "" {
		t.Fatalf("no saved account offered: %v", v)
	}
	got = g.owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": tap})
	if got["state"] != "ready_to_pay" {
		t.Fatalf("a saved account tapped: %v", got)
	}

	// Typed in the Taskiem chat, the same: asked, then answered there.
	if said := taskiemSays(t, g.owner, "pay Femi 2k"); !strings.Contains(said, "Who is Femi?") {
		t.Fatalf("typed: %q", said)
	}
	if said := taskiemSays(t, g.owner, "0123456786 access"); !strings.Contains(said, "₦2,000") {
		t.Fatalf("answered in the chat: %q", said)
	}
	if said := taskiemSays(t, g.owner, "pay Femi 2k"); !strings.Contains(said, "Who is Femi?") {
		t.Fatalf("typed again: %q", said)
	}
	if said := taskiemSays(t, g.owner, "cancel"); !strings.Contains(said, "Cancelled") {
		t.Fatalf("let go: %q", said)
	}
	// Nothing was paid: only prepared.
	var sent int
	if err := g.w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM payments WHERE status NOT IN ('prepared', 'cancelled', 'expired')`).Scan(&sent); err != nil || sent != 0 {
		t.Fatalf("paid without the PIN: %d %v", sent, err)
	}
}

// VC2: no payments account says where to set one up; salaries are asked
// as payroll, never a payment said to no one.
func TestVoicePayNoAccountAndPayroll(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vpay2.test")
	if v := g.say(t, g.owner, "send 5,000 to 0123456789 gtbank for diesel"); !strings.Contains(fmt.Sprint(v["line"]), "Settings › Payments") {
		t.Fatalf("no payments account: %v", v)
	}
	if v := g.say(t, g.owner, "pay salaries"); v["state"] == "note" || strings.Contains(fmt.Sprint(v["question"]), "About Pay") || !strings.Contains(fmt.Sprint(v["line"], v["reason"]), "Payrolla") {
		t.Fatalf("pay salaries: %v", v)
	}
}

// Review of VC2: only a name said exactly is taken; one letter off is
// asked about; words for a thing or another action are never "Who is …?".
func TestPayByNameReviewed(t *testing.T) {
	g := newPayVoice(t, true)
	g.save(t, "olu", "Olu Ade", "0123456781")
	g.save(t, "chidi", "Chidi Okeke", "0123456782")
	g.save(t, "chidu", "Chidu Obi", "0123456783")
	// Ola is not Olu.
	if said := taskiemSays(t, g.owner, "pay Ola 5k"); !strings.Contains(said, "Who is Ola?") {
		t.Fatalf("one letter off taken: %q", said)
	}
	taskiemSays(t, g.owner, "cancel")
	// Chidi, exactly, with Chidu near: Chidi.
	if said := taskiemSays(t, g.owner, "pay Chidi 5k"); !strings.Contains(said, "Chidi Okeke") || strings.Contains(said, "Who is") {
		t.Fatalf("an exact name with a near one: %q", said)
	}
	for _, typed := range []string{"pay supplier Dangote 50k", "pay invoice 5000", "send 5k to the shop", "transfer 50k to savings"} {
		if said := taskiemSays(t, g.owner, typed); strings.Contains(said, "Who is") {
			t.Fatalf("%q asked who: %q", typed, said)
		}
	}
}
