package api_test

import (
	"fmt"
	"strings"
	"testing"
)

// On You a person has only a PIN: with none, or with it locked, what they
// are told is what works (set one, wait until then, change it with a code),
// never a passkey or an Account page they do not have. Nothing is paid or
// withdrawn by any of it.
func TestYouPinWords(t *testing.T) {
	w := newYouPayWorld(t)
	tolu, id, _, _ := w.person(t, "+2348031119091")
	number := fitting(t, "058", "012345691")
	w.sv.Names[number] = "BOLA ADE"
	x := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"account_number": number, "bank_name": "GTBank", "amount_kobo": 100_000, "purpose": "other"})["payment"].(map[string]any)["id"].(string)
	says := func(what string, e map[string]any, want string) {
		t.Helper()
		if m := fmt.Sprint(e["error"]); !strings.Contains(m, want) || strings.Contains(strings.ToLower(m), "passkey") || strings.Contains(m, "Account") {
			t.Errorf("%s: %q", what, m)
		}
	}
	confirm := "/v1/me/payments/" + x + "/confirm"
	e := tolu.must(403, "POST", confirm, map[string]any{})
	says("paying with no PIN", e, "Set a PIN first")
	if e["pin_why"] != "no_pin" || e["step_up"] == nil {
		t.Errorf("paying with no PIN: %v", e)
	}
	tolu.must(200, "PUT", "/v1/me/pay-limit", map[string]any{"daily_limit_kobo": 4_000_000})
	says("the limit with no PIN", tolu.must(403, "PUT", "/v1/me/pay-limit", map[string]any{"daily_limit_kobo": nil}), "Set a PIN first")

	w.pin(t, id)
	for i := range 4 {
		says("a wrong PIN", tolu.must(403, "POST", confirm, map[string]any{"pin": "0000"}), []string{"4 tries left.", "3 tries left.", "2 tries left.", "1 try left."}[i])
	}
	const way = "change your PIN with a code to your phone"
	says("the fifth", tolu.must(403, "POST", confirm, map[string]any{"pin": "0000"}), way)
	says("the right PIN while locked", tolu.must(403, "POST", confirm, map[string]any{"pin": fpPin}), way)
	says("asked while locked", tolu.must(403, "POST", confirm, map[string]any{}), "locked after too many wrong tries, until ")
	says("the limit while locked", tolu.must(403, "PUT", "/v1/me/pay-limit", map[string]any{"daily_limit_kobo": nil}), way)
	if p := tolu.must(200, "GET", "/v1/me/payments/"+x, nil)["payment"].(map[string]any); p["status"] != "prepared" {
		t.Fatalf("the payment: %v", p)
	}
}
