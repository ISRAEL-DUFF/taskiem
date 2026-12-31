package api_test

import (
	"fmt"
	"strings"
	"testing"
)

// Paying a saved account the bank never named (a person's own is not
// checked as it is saved): the bank is asked as the payment is prepared,
// so its name shows before it is confirmed, with a warning in the chat
// when it shares no word with the name it was saved under; the saved
// account keeps the name. One the bank cannot name is prepared all the
// same, and said.
func TestYouSavedAccountNamed(t *testing.T) {
	w := newYouPayWorld(t)
	tolu, _, _, _ := w.person(t, "+2348031119071")
	number := fitting(t, "058", "012345671")
	w.sv.Names[number] = "ADA OBI STORES"
	id := tolu.must(201, "POST", "/v1/me/saved", map[string]any{"name": "bola", "title": "Bola", "bank_name": "GTBank", "account_number": number})["id"]
	x := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"payee": "bola", "amount_kobo": 100_000, "purpose": "other"})["payment"].(map[string]any)
	if x["account_name"] != "ADA OBI STORES" || x["payee"] != "Bola" || x["first_payment"] != true {
		t.Fatalf("prepared: %v", x)
	}
	said := fmt.Sprint(tolu.must(200, "POST", "/v1/me/taskiem-chat", map[string]any{"text": "send 1k to @bola"}))
	if !strings.Contains(said, "You saved this as Bola; the bank says ADA OBI STORES.") {
		t.Fatalf("the chat's card: %v", said)
	}
	kept := false
	for _, s := range tolu.must(200, "GET", "/v1/me/saved", nil)["saved"].([]any) {
		m := s.(map[string]any)
		if c, _ := m["check"].(map[string]any); m["name"] == "bola" {
			kept = c["state"] == "checked" && c["account_name"] == "ADA OBI STORES"
		}
	}
	if !kept {
		t.Fatalf("the saved account %v did not keep its name", id)
	}
	// No such account at the bank: prepared as before, with no name.
	tolu.must(201, "POST", "/v1/me/saved", map[string]any{"name": "gone", "title": "Gone", "bank_name": "GTBank", "account_number": "0000000000"})
	y := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"payee": "gone", "amount_kobo": 100_000, "purpose": "other"})["payment"].(map[string]any)
	if y["account_name"] != nil {
		t.Fatalf("no such account: %v", y)
	}
	if said := fmt.Sprint(tolu.must(200, "POST", "/v1/me/taskiem-chat", map[string]any{"text": "send 1k to @gone"})); !strings.Contains(said, "The bank could not name this account.") {
		t.Fatalf("the chat's card: %v", said)
	}
}
