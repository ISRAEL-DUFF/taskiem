package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	payconn "github.com/israel-duff/taskiem/connectors/payments"
	"github.com/israel-duff/taskiem/connectors/paystack"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/webauthn"
)

// accountCardIn is the account card among a Taskiem chat answer, with its
// message.
func accountCardIn(t *testing.T, out map[string]any) (map[string]any, map[string]any) {
	t.Helper()
	for _, x := range out["messages"].([]any) {
		m := x.(map[string]any)
		if m["kind"] != "account_read" {
			continue
		}
		var v map[string]any
		if err := json.Unmarshal([]byte(m["text"].(string)), &v); err != nil {
			t.Fatalf("card %q: %v", m["text"], err)
		}
		return m, v
	}
	t.Fatalf("no account card: %v", out["messages"])
	return nil, nil
}

// Account details sent alone in the business's Taskiem chat on the web and
// in the app are a card: the bank's name for the account, the bank, the
// number masked and the name offered for Save as, never the number (not
// in the answer, not in the history); WhatsApp keeps the words. Pay reads
// the account for the person's own card only; Save as keeps it in Saved
// once, the card then saved with its name; a name taken is refused with
// the server's words, and the next card offers the surname's initial.
func TestAccountCardInTaskiemChat(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	w.srv.AccountRails = payRails{}
	for _, c := range []*connector.Connector{payconn.New(w.srv.PaymentsOps()), paystack.New(paystack.Options{})} {
		if err := w.env.Registry.Register(c); err != nil {
			t.Fatal(err)
		}
	}
	banks := []map[string]any{{"name": "Access Bank", "code": "044"}, {"name": "Moniepoint MFB", "code": "50515"}}
	w.srv.BillBanks = func(context.Context, uuid.UUID, string) ([]map[string]any, error) { return banks, nil }
	owner := w.tenant(t, "Ada Foods", "ada@acctcard.test")
	owner.must(201, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "paystack@1", "name": "main", "mode": "test",
		"credentials": map[string]string{"secret_key": "sk_test_good"}})
	owner.must(201, "PUT", "/v1/roles/payer", map[string]any{"permissions": []string{"money.pay", "saved.manage"}})
	payer := w.member(t, owner, "pat@acctcard.test", "payer")
	viewer := w.member(t, owner, "vic@acctcard.test", "viewer")

	out := owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": pastedNameLast})
	msg, card := accountCardIn(t, out)
	if card["name"] != "BAYO RICE MILLS" || card["bank"] != "Moniepoint" || card["account"] != "••0507" || card["save_as"] != "bayo" || card["state"] != "read" || len(card) != 5 {
		t.Fatalf("card: %v", card)
	}
	// Not the words as well, and never the number.
	for _, x := range out["messages"].([]any) {
		if m := x.(map[string]any); m["inbound"] != true && (strings.Contains(m["text"].(string), "To pay, send how much") || strings.Contains(m["text"].(string), "28940507")) {
			t.Fatalf("answer: %v", m)
		}
	}
	for _, h := range historyTexts(t, owner) {
		if h["inbound"] != true && strings.Contains(fmt.Sprint(h["text"]), "28940507") || strings.Contains(fmt.Sprint(h["text"]), "sealed") {
			t.Fatalf("history holds the number: %v", h)
		}
		if h["id"] == msg["id"] && h["text"] != msg["text"] {
			t.Fatalf("history's card %q, answer's %q", h["text"], msg["text"])
		}
	}
	// Kept sealed: the row's body holds no digits of it in clear.
	var body string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT body::text FROM chat_history WHERE id = $1`, msg["id"]).Scan(&body); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(body, "9128940507") || strings.Contains(body, "BAYO") {
		t.Fatalf("kept in clear: %s", body)
	}
	// "How much and what for" may still be typed after the card.
	if said, kinds := chatSay(t, owner, "/v1/taskiem-chat", "22k for Taskiem survey"); !strings.Contains(said, "Ready to pay ₦22,000 to BAYO RICE MILLS") || !strings.Contains(fmt.Sprint(kinds), "pay_ready") {
		t.Fatalf("typed after the card: %q %v", said, kinds)
	}

	// Pay: the account for the Pay sheet, the person's own card only.
	path := "/v1/taskiem-chat/accounts/" + msg["id"].(string)
	acct := owner.must(200, "GET", path, nil)
	if acct["account_number"] != "9128940507" || acct["name"] != "BAYO RICE MILLS" || !strings.Contains(fmt.Sprint(acct["bank_name"]), "Moniepoint") || acct["found"] != true {
		t.Fatalf("pay: %v", acct)
	}
	payer.must(404, "GET", path, nil)
	if st, _ := viewer.do("GET", path, nil); st != 403 {
		t.Fatalf("viewer: %d", st)
	}
	owner.must(404, "GET", "/v1/taskiem-chat/accounts/"+uuid.NewString(), nil)

	// Save as: kept once, the card saved with its name.
	payer.must(404, "POST", path+"/save", map[string]any{"name": "bayo"})
	if st, _ := viewer.do("POST", path+"/save", map[string]any{"name": "bayo"}, invalidBody("refused for the permission before the body is read")...); st != 403 {
		t.Fatalf("viewer save: %d", st)
	}
	if st, body := owner.do("POST", path+"/save", map[string]any{"name": "B"}); st != 400 || !strings.Contains(fmt.Sprint(body["error"]), "2 to 32") {
		t.Fatalf("a short name: %d %v", st, body)
	}
	saved := owner.must(200, "POST", path+"/save", map[string]any{"name": "@bayo"})
	if c := saved["card"].(map[string]any); c["state"] != "saved" || c["saved_name"] != "bayo" || c["account"] != "••0507" {
		t.Fatalf("saved: %v", saved)
	}
	if s := saved["saved"].(map[string]any); s["name"] != "bayo" || s["title"] != "BAYO RICE MILLS" {
		t.Fatalf("saved thing: %v", s)
	}
	if st, body := owner.do("POST", path+"/save", map[string]any{"name": "bayo2"}); st != 409 || !strings.Contains(fmt.Sprint(body["error"]), "saved already") {
		t.Fatalf("second save: %d %v", st, body)
	}
	if got := stringOf(owner.must(200, "GET", "/v1/saved", nil)); !strings.Contains(got, "Moniepoint MFB ••0507") || strings.Contains(got, "bayo2") {
		t.Fatalf("kept: %s", got)
	}
	for _, h := range historyTexts(t, owner) {
		if h["id"] == msg["id"] && !strings.Contains(fmt.Sprint(h["text"]), `"saved_name":"bayo"`) {
			t.Fatalf("history's card: %v", h["text"])
		}
	}
	if acct := owner.must(200, "GET", path, nil); acct["payee"] != "bayo" {
		t.Fatalf("pay once saved: %v", acct)
	}

	// Another account by the same name: @bayo is taken, so bayo-m is
	// offered; saving it as bayo is refused with the server's words.
	out = owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "0123456789\nAccess Bank"})
	msg2, card2 := accountCardIn(t, out)
	if card2["save_as"] != "bayo-m" || card2["bank"] != "Access" && card2["bank"] != "Access Bank" {
		t.Fatalf("second card: %v", card2)
	}
	if st, body := owner.do("POST", "/v1/taskiem-chat/accounts/"+msg2["id"].(string)+"/save", map[string]any{"name": "bayo"}); st != 409 || body["error"] != "That name is taken: choose another." {
		t.Fatalf("taken: %d %v", st, body)
	}
	// WhatsApp keeps the words, with the name free in Saved.
	const on = "+2348010000047"
	w.bind(t, owner, on)
	if r := w.say(t, on, "0123456789 Access Bank"); !strings.Contains(r, "That is BAYO RICE MILLS's account") || !strings.Contains(r, "send save bayo-m") {
		t.Fatalf("whatsapp: %q", r)
	}
	// Refused, the card may be saved again; two Saves at once keep it once
	// (a double tap, or a name changed between taps).
	type res struct {
		st   int
		body map[string]any
	}
	got := make(chan res, 2)
	for _, name := range []string{"bayo-m", "access-b"} {
		go func() {
			st, body := owner.do("POST", "/v1/taskiem-chat/accounts/"+msg2["id"].(string)+"/save", map[string]any{"name": name})
			got <- res{st, body}
		}()
	}
	a, b := <-got, <-got
	if a.st+b.st != 200+409 {
		t.Fatalf("two saves at once: %d %v; %d %v", a.st, a.body, b.st, b.body)
	}
	if list := stringOf(owner.must(200, "GET", "/v1/saved", nil)); strings.Contains(list, "bayo-m") == strings.Contains(list, "access-b") {
		t.Fatalf("kept twice, or not at all: %s", list)
	}

}
