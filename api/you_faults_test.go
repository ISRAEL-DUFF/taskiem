package api_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/webauthn"
)

// Taking the PIN off, or a phone that pays by fingerprint, asks for no
// proof, so the person is told: somebody who holds their open phone could
// have done it. "pin" typed in the Taskiem chat on You says where it is set.
func TestYouPinRemovedIsTold(t *testing.T) {
	w := newYouPayWorld(t)
	const number = "+2348031119483"
	tolu, _, _, _ := w.person(t, number)
	tolu.must(202, "POST", "/v1/me/pin/code", map[string]any{"via": "sms"})
	tolu.must(200, "PUT", "/v1/me/pin", map[string]any{"pin": "4829", "code": w.sms.code(t, number)})
	tolu.must(201, "POST", "/v1/me/fingerprint", newPhoneKey(t).body(t, map[string]any{"pin": "4829"}))
	phone := tolu.must(200, "GET", "/v1/me/fingerprint", nil)["devices"].([]any)[0].(map[string]any)["id"].(string)
	w.srv.WaitBackground()
	pushed := pushesOn(t, w.world, tolu, "/tolu")
	tolu.must(204, "DELETE", "/v1/me/fingerprint/"+phone, nil)
	if p := pushed(); len(p) != 1 || !strings.Contains(p[0], "fingerprint") || !strings.Contains(p[0], `If it was not you, type "sign out everywhere"`) {
		t.Fatalf("a phone taken off: %q", p)
	}
	tolu.must(204, "DELETE", "/v1/me/pin", nil)
	if p := pushed(); len(p) != 2 || !strings.Contains(p[1], "The PIN of your Taskiem account was removed.") {
		t.Fatalf("the PIN taken off: %q", p)
	}
	for _, words := range []string{"pin", "change my pin", "I forgot my PIN"} {
		if r := fmt.Sprint(tolu.must(200, "POST", "/v1/me/taskiem-chat", map[string]any{"text": words})["messages"]); !strings.Contains(r, "PIN") || strings.Contains(r, "did not understand") {
			t.Errorf("%q: %s", words, r)
		}
	}
}

// Somebody with no notifications, no email and no linked chat is told by SMS
// that a copy of their data was asked for.
func TestDataCopyToldBySMS(t *testing.T) {
	w := newDoorShopWorld(t)
	const number = "+2348031119484"
	tolu, _ := w.personIn(t, number)
	proofCopy(t, tolu, w.sms, number)
	w.srv.WaitBackground()
	if m := w.sms.last(number); !strings.Contains(m, "A copy of your Taskiem data was asked for") {
		t.Fatalf("the last SMS: %q", m)
	}
}

// A person's own statement as a CSV says who the money came from, as the
// PDF does.
func TestYouStatementCSVSaysWho(t *testing.T) {
	w := newYouWorld(t)
	tolu, toluID := w.person(t, "+2348031119485", "dev-tolu")
	open := tolu.must(201, "POST", "/v1/me/wallet", map[string]any{"email": "tolu@ade.test", "bvn": "22212345678"})
	_, wallet, ref := w.space(t, toluID)
	w.credit(t, wallet, ref, open["wallet"].(map[string]any)["account_number"].(string), "s1", 2_000_000, "CHIDI OKEKE")
	day := time.Now().In(time.FixedZone("WAT", 3600)).Format("2006-01-02")
	if st, _, csv := tolu.rawGet(t, "/v1/me/statement?from="+day+"&to="+day); st != 200 || !strings.Contains(csv, "Money in from Chidi Okeke") {
		t.Fatalf("the CSV: %d %s", st, csv)
	}
}

// Workflows left without a name are told apart, and what Start refuses is a
// sentence.
func TestStartNamesAndWords(t *testing.T) {
	w, sms := phoneWorld(t)
	you, _ := phoneIn(t, w, sms, "+2348031119486", appDevice(uuid.NewString()))
	first := you.must(201, "POST", "/v1/me/start", map[string]any{"kind": "workflows"})
	in := &client{t: t, base: w.base, token: first["token"].(string)}
	second := in.must(201, "POST", "/v1/me/start", map[string]any{"kind": "workflows"})
	if second["name"] != first["name"].(string)+" 2" {
		t.Fatalf("two workspaces: %v, %v", first["name"], second["name"])
	}
	again := &client{t: t, base: w.base, token: second["token"].(string)}
	if e := again.must(400, "POST", "/v1/me/start", map[string]any{"kind": "business", "name": "x"}); !strings.HasPrefix(e["error"].(string), "The business name needs") {
		t.Fatalf("too short: %v", e)
	}
}

// Somebody in no business cannot add a passkey, so they are not told to: a
// saved account is put right by removing it and saving it again.
func TestSavedAccountWithNoBusiness(t *testing.T) {
	w := newDoorShopWorld(t)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	tolu, _ := w.personIn(t, "+2348031119488")
	id := tolu.must(201, "POST", "/v1/me/saved", map[string]any{"name": "mum", "title": "Mum", "bank_name": "Zenith Bank", "account_number": "2222222222"})["saved"].(map[string]any)["id"].(string)
	e := tolu.must(409, "POST", "/v1/me/saved/step-up/options", map[string]any{"operation": "saved.reveal", "target": id})
	if e["no_passkey"] != true || e["no_business"] != true || !strings.Contains(e["error"].(string), "remove it and save it again") {
		t.Fatalf("%v", e)
	}
}

// The limit on a business's tools is said before the yes, with how long.
func TestCustomerToolWaitSaid(t *testing.T) {
	w := newDoorShopWorld(t)
	publishFlow(t, w.owner, custStatusDef)
	tolu, _ := w.personIn(t, "+2348031119487")
	path := "/v1/me/chats/" + tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string) + "/tools/order-status/"
	in := map[string]any{"ref": "A-1"}
	for range 3 {
		st := tolu.must(200, "POST", path+"start", map[string]any{"input": in})
		tolu.must(201, "POST", path+"confirm", map[string]any{"confirm": st["confirm"], "input": in})
	}
	if e := tolu.must(429, "POST", path+"start", map[string]any{"input": in}); !strings.Contains(e["error"].(string), "You can use one again in 20 minutes.") {
		t.Fatalf("the fourth: %v", e)
	}
}
