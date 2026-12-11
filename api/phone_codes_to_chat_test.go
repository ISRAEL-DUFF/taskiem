package api_test

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Staging's test mode for phone codes (TASKIEM_PHONE_CODES_TO_CHAT=staging,
// phone_codes_to_chat.go): no code goes by WhatsApp or SMS; a person with
// an account finds it in their Taskiem chat, and a number with no account
// (or an account no device could read the chat of) gets it in the answer.

const testModeNote = "(Test mode: codes come here instead of by SMS.)"

var chatCodeRe = regexp.MustCompile(`is (\d{6})\. It expires in 10 minutes\. Never share it with anyone\. \(Test mode: codes come here instead of by SMS\.\)$`)

// chatCodes are the test mode's codes in a person's Taskiem chat, oldest
// first, with the words before each.
func chatCodes(t *testing.T, c *client) []string {
	t.Helper()
	var out []string
	for _, m := range c.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
		text, _ := m.(map[string]any)["text"].(string)
		if strings.HasSuffix(text, testModeNote) {
			out = append(out, text)
		}
	}
	return out
}

func lastChatCode(t *testing.T, c *client) string {
	t.Helper()
	got := chatCodes(t, c)
	if len(got) == 0 {
		t.Fatal("no code in the Taskiem chat")
	}
	m := chatCodeRe.FindStringSubmatch(got[len(got)-1])
	if m == nil {
		t.Fatalf("not a code's message: %q", got[len(got)-1])
	}
	return m[1]
}

func historyCount(t *testing.T, w *world, user uuid.UUID) int {
	t.Helper()
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM chat_history WHERE user_id = $1`, user).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Off (the default): codes go by SMS as before, and no answer carries one.
func TestPhoneCodesTestModeOff(t *testing.T) {
	w, sms := phoneWorld(t)
	anon := &client{t: t, base: w.base}
	const tolu = "+2348031240201"
	out := anon.must(202, "POST", "/v1/auth/phone/start", map[string]any{"phone": tolu})
	if out["sent_via"] != "sms" || out["test_code"] != nil || sms.count(tolu) != 1 {
		t.Fatalf("off: %v, %d texts", out, sms.count(tolu))
	}
	you, _ := phoneIn(t, w, sms, tolu, nil)
	for _, path := range []string{"/v1/me/pin/code", "/v1/me/delete/start"} { // the pay key is a business session's
		if out := you.must(202, "POST", path, map[string]any{"via": "sms"}); out["sent_via"] != "sms" || out["test_code"] != nil {
			t.Fatalf("%s off: %v", path, out)
		}
	}
	out = you.must(202, "POST", "/v1/me/phone/start", map[string]any{"phone": "+2348031240202", "confirm_old": true})
	if out["sent_via"] != "sms" || out["old_sent_via"] != "sms" || out["test_code"] != nil || out["old_test_code"] != nil {
		t.Fatalf("change off: %v", out)
	}
	if n := sms.count(tolu); n != 5 { // sign-in twice, pin, delete, old number
		t.Fatalf("texts to tolu: %d", n)
	}
}

// Off with WhatsApp: the code goes by WhatsApp; on: nothing goes to WhatsApp.
func TestPhoneCodesTestModeWhatsApp(t *testing.T) {
	w := newWAWorld(t)
	anon := &client{t: t, base: w.base}
	const ada, bola = "+2348031240211", "+2348031240212"
	out := anon.must(202, "POST", "/v1/auth/phone/start", map[string]any{"phone": ada})
	if out["sent_via"] != "whatsapp" || out["test_code"] != nil || len(w.graph.Sent(ada)) != 1 {
		t.Fatalf("off: %v, %d sent", out, len(w.graph.Sent(ada)))
	}
	w.srv.PhoneCodesToChat = true
	out = anon.must(202, "POST", "/v1/auth/phone/start", map[string]any{"phone": bola})
	if out["sent_via"] != "test" || len(fmt.Sprint(out["test_code"])) != 6 || len(w.graph.Sent(bola)) != 0 {
		t.Fatalf("on: %v, %d sent", out, len(w.graph.Sent(bola)))
	}
	out = anon.must(200, "POST", "/v1/auth/phone/verify", map[string]any{"phone": bola, "code": out["test_code"]})
	if out["status"] != "new" {
		t.Fatalf("verified: %v", out)
	}
}

// On, a number with no account: the code in the answer, nothing texted;
// it verifies, once; the limits, the lock and the expiry hold.
func TestPhoneCodesTestModeNewNumber(t *testing.T) {
	ctx := context.Background()
	w, sms := phoneWorld(t)
	w.srv.PhoneCodesToChat = true
	anon := &client{t: t, base: w.base}
	const tolu, bola, chidi = "+2348031240221", "+2348031240222", "+2348031240223"

	out := anon.must(202, "POST", "/v1/auth/phone/start", map[string]any{"phone": tolu, "via": "sms"})
	code, _ := out["test_code"].(string)
	if out["sent_via"] != "test" || len(code) != 6 || out["expires_in"] != float64(600) || sms.count(tolu) != 0 {
		t.Fatalf("start: %v, %d texts", out, sms.count(tolu))
	}
	out = anon.must(200, "POST", "/v1/auth/phone/verify", map[string]any{"phone": tolu, "code": code})
	if out["status"] != "new" {
		t.Fatalf("verify: %v", out)
	}
	if st, _ := anon.do("POST", "/v1/auth/phone/verify", map[string]any{"phone": tolu, "code": code}); st != 401 {
		t.Fatalf("a code twice: %d", st)
	}
	// Five codes an hour.
	for range 4 {
		anon.must(202, "POST", "/v1/auth/phone/start", map[string]any{"phone": tolu})
	}
	if st, out := anon.do("POST", "/v1/auth/phone/start", map[string]any{"phone": tolu}); st != 429 || out["test_code"] != nil {
		t.Fatalf("a sixth code: %d %v", st, out)
	}
	// Five wrong codes lock the number, the right one included.
	right := anon.must(202, "POST", "/v1/auth/phone/start", map[string]any{"phone": bola})["test_code"]
	for i := range 4 {
		anon.must(401, "POST", "/v1/auth/phone/verify", map[string]any{"phone": bola, "code": fmt.Sprintf("00000%d", i)})
	}
	if st, out := anon.do("POST", "/v1/auth/phone/verify", map[string]any{"phone": bola, "code": "000009"}); st != 429 || out["locked"] != true {
		t.Fatalf("the fifth wrong: %d %v", st, out)
	}
	anon.must(429, "POST", "/v1/auth/phone/verify", map[string]any{"phone": bola, "code": right})
	// An expired code is refused.
	code = anon.must(202, "POST", "/v1/auth/phone/start", map[string]any{"phone": chidi})["test_code"].(string)
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE phone_codes SET expires_at = now() - interval '1 second' WHERE number = $1`, chidi); err != nil {
		t.Fatal(err)
	}
	if st, out := anon.do("POST", "/v1/auth/phone/verify", map[string]any{"phone": chidi, "code": code}); st != 401 || out["code_wrong"] != true {
		t.Fatalf("an expired code: %d %v", st, out)
	}
	if n := sms.count(tolu) + sms.count(bola) + sms.count(chidi); n != 0 {
		t.Fatalf("texts in the test mode: %d", n)
	}
}

// On, an account in a business: sign-in, a new number and the old, the PIN
// and the pay key are each put in the person's Taskiem chat; the answer
// carries no code. Signed in nowhere, the sign-in code comes back too.
func TestPhoneCodesTestModeTaskiemChat(t *testing.T) {
	ctx := context.Background()
	w, sms := phoneWorld(t)
	w.srv.PhoneCodesToChat = true
	owner := w.tenant(t, "Ada Foods", "ada@foods.test")
	ada := userID(t, owner)
	const number, next = "+2348031240231", "+2348031240232"
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO user_phones (user_id, number) VALUES ($1, $2)`, ada, number); err != nil {
		t.Fatal(err)
	}
	anon := &client{t: t, base: w.base}

	// Signing in: to the chat, where the owner's signed-in session reads it.
	out := anon.must(202, "POST", "/v1/auth/phone/start", map[string]any{"phone": number})
	if out["sent_via"] != "taskiem_chat" || out["test_code"] != nil {
		t.Fatalf("sign-in: %v", out)
	}
	got := chatCodes(t, owner)
	if len(got) != 1 || !strings.HasPrefix(got[0], "Your Taskiem code is ") {
		t.Fatalf("in the chat: %q", got)
	}
	out = anon.must(200, "POST", "/v1/auth/phone/verify", map[string]any{"phone": number, "code": lastChatCode(t, owner), "bearer": true})
	if out["status"] != "signed_in" || out["user_id"] != ada.String() {
		t.Fatalf("signed in: %v", out)
	}

	// The PIN and the pay key: to the chat; the PIN's code sets the PIN.
	out = owner.must(202, "POST", "/v1/me/pin/code", nil)
	if out["sent_via"] != "taskiem_chat" || out["test_code"] != nil {
		t.Fatalf("pin: %v", out)
	}
	if got := owner.must(200, "PUT", "/v1/me/pin", map[string]any{"pin": "4829", "code": lastChatCode(t, owner)}); got["set"] != true {
		t.Fatalf("pin set: %v", got)
	}
	before := len(chatCodes(t, owner))
	out = owner.must(202, "POST", "/v1/me/fingerprint/code", map[string]any{"via": "sms"})
	if out["sent_via"] != "taskiem_chat" || out["test_code"] != nil || len(chatCodes(t, owner)) != before+1 {
		t.Fatalf("pay key: %v", out)
	}

	// A new number and the old: both to the chat, each named. The old
	// number's code is what a person with no passkey, authenticator or
	// password gives (AUTH-2); one with a password gives that instead
	// (TestPhoneChangeAsksThePassword).
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET password_hash = NULL WHERE id = $1`, ada); err != nil {
		t.Fatal(err)
	}
	out = owner.must(202, "POST", "/v1/me/phone/start", map[string]any{"phone": next, "confirm_old": true})
	if out["sent_via"] != "taskiem_chat" || out["old_sent_via"] != "taskiem_chat" || out["test_code"] != nil || out["old_test_code"] != nil {
		t.Fatalf("change: %v", out)
	}
	got = chatCodes(t, owner)
	newCode, oldCode := chatCodeRe.FindStringSubmatch(got[len(got)-2]), chatCodeRe.FindStringSubmatch(got[len(got)-1])
	if !strings.Contains(got[len(got)-2], "for your new number") || !strings.Contains(got[len(got)-1], "for your old number") || newCode == nil || oldCode == nil {
		t.Fatalf("change codes: %q", got)
	}
	if out := owner.must(200, "POST", "/v1/me/phone/verify", map[string]any{"code": newCode[1], "old_code": oldCode[1]}); out["phone"] != next {
		t.Fatalf("changed: %v", out)
	}

	// Signed in nowhere: the code is in the chat and in the answer.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE sessions SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`, ada); err != nil {
		t.Fatal(err)
	}
	kept := historyCount(t, w, ada)
	out = anon.must(202, "POST", "/v1/auth/phone/start", map[string]any{"phone": next})
	code, _ := out["test_code"].(string)
	if out["sent_via"] != "test" || len(code) != 6 || historyCount(t, w, ada) != kept+1 {
		t.Fatalf("signed in nowhere: %v", out)
	}
	if out := anon.must(200, "POST", "/v1/auth/phone/verify", map[string]any{"phone": next, "code": code}); out["status"] != "signed_in" {
		t.Fatalf("signed in again: %v", out)
	}
	if n := sms.count(number) + sms.count(next); n != 0 {
		t.Fatalf("texts in the test mode: %d", n)
	}
}

// On, an account in no business has no Taskiem chat: its codes come back
// in the answer, for sign-in, a change, the PIN and deleting the account.
func TestPhoneCodesTestModeNoBusiness(t *testing.T) {
	w, sms := phoneWorld(t)
	const tolu, next = "+2348031240241", "+2348031240242"
	you, _ := phoneIn(t, w, sms, tolu, nil) // made with the switch off
	w.srv.PhoneCodesToChat = true
	anon := &client{t: t, base: w.base}
	out := anon.must(202, "POST", "/v1/auth/phone/start", map[string]any{"phone": tolu})
	if out["sent_via"] != "test" || out["test_code"] == nil {
		t.Fatalf("sign-in: %v", out)
	}
	out = you.must(202, "POST", "/v1/me/phone/start", map[string]any{"phone": next, "confirm_old": true})
	if out["sent_via"] != "test" || out["old_sent_via"] != "test" || out["test_code"] == nil || out["old_test_code"] == nil || out["test_code"] == out["old_test_code"] {
		t.Fatalf("change: %v", out)
	}
	out = you.must(202, "POST", "/v1/me/pin/code", nil)
	if out["sent_via"] != "test" || out["test_code"] == nil {
		t.Fatalf("pin: %v", out)
	}
	if got := you.must(200, "PUT", "/v1/me/pin", map[string]any{"pin": "4829", "code": out["test_code"]}); got["set"] != true {
		t.Fatalf("pin set: %v", got)
	}
	out = you.must(202, "POST", "/v1/me/delete/start", nil)
	if out["sent_via"] != "test" || out["test_code"] == nil {
		t.Fatalf("delete: %v", out)
	}
	if got := you.must(200, "POST", "/v1/me/delete", map[string]any{"confirm": true, "code": out["test_code"]}); got["deleted"] != true {
		t.Fatalf("deleted: %v", got)
	}
	if n := sms.count(tolu); n != 1 { // the sign-up's, before the switch
		t.Fatalf("texts: %d", n)
	}
}
