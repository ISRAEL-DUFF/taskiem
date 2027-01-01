package api_test

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	payconn "github.com/israel-duff/taskiem/connectors/payments"
	"github.com/israel-duff/taskiem/connectors/paystack"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/webauthn"
)

// The founder's messages (6 December 2026), as typed in the app's
// Taskiem chat: a Moniepoint account number, a name and "Monie point", in
// any order, alone or after "Send 22k to".
const (
	pastedNameLast  = "9128940507\nFolami aliat motunrayo\nMonie point"
	pastedBankFirst = "9128940507\nMonie point\nFolami aliat motunrayo"
	pastedSend      = "Send 22k to 9128940507\nMonie point\nFolami aliat motunrayo"
	pastedSendFor   = "Send 22k to 9128940507\nMonie point\nFolami aliat motunrayo, for Taskiem survey"
	pastedBankAfter = "Send 22k to Monie point\n9128940507\nFolami aliat motunrayo, for Taskiem survey"
)

// chatSay sends text to a Taskiem chat (the business's, or path's) and
// answers Taskiem's messages back: their words, and the kind of each.
func chatSay(t *testing.T, c *client, path, text string) (string, []string) {
	t.Helper()
	var words, kinds []string
	for _, x := range c.must(200, "POST", path, map[string]any{"text": text})["messages"].([]any) {
		if m := x.(map[string]any); m["inbound"] != true {
			words = append(words, fmt.Sprint(m["text"]))
			kinds = append(kinds, fmt.Sprint(m["kind"]))
		}
	}
	return strings.Join(words, "\n"), kinds
}

// Account details sent in the business's Taskiem chat with nothing else
// are an account (payments_pasted.go): its name checked with the bank,
// and how much asked, with keeping it offered; never the model's "a phone
// number with names". "Send 22k to" them is a Ready to pay card whatever
// line the bank is on, its "for Taskiem survey" kept; a payment typed
// whole after the model asked a question is read as itself, not added to
// the question (where the account number was lost).
func TestChatPaysPastedAccount(t *testing.T) {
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
	// A provider's list names it "Moniepoint MFB".
	banks := []map[string]any{{"name": "Access Bank", "code": "044"}, {"name": "Moniepoint MFB", "code": "50515"}}
	w.srv.BillBanks = func(context.Context, uuid.UUID, string) ([]map[string]any, error) { return banks, nil }
	// The model asks about whatever it is given.
	fake := &ai.Fake{Respond: func(ai.Request) (*ai.Response, error) {
		return &ai.Response{Text: `{"kind":"ask","command":"","reply":"What would you like to do?"}`}, nil
	}}
	w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN}, Model: fake}
	owner := w.tenant(t, "Ada Foods", "ada@pasted.test")
	owner.must(201, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "paystack@1", "name": "main", "mode": "test",
		"credentials": map[string]string{"secret_key": "sk_test_good"}})
	const path = "/v1/taskiem-chat"
	// In the business's Taskiem chat, the account card (chat_account_card.go).
	const offer = `{"name":"BAYO RICE MILLS","bank":"Moniepoint","account":"••0507","save_as":"bayo","state":"read"}`

	// The account, in either order: read by the rules, no model asked.
	for _, m := range []string{pastedNameLast, pastedBankFirst} {
		if said, _ := chatSay(t, owner, path, m); !strings.Contains(said, offer) {
			t.Fatalf("%q: %q", m, said)
		}
	}
	if n := len(fake.Requests()); n != 0 {
		t.Fatalf("the model was asked %d times about account details", n)
	}
	// "22k for Taskiem survey" answers both questions; the words kept.
	if said, kinds := chatSay(t, owner, path, "22k for Taskiem survey"); !strings.Contains(said, "Ready to pay ₦22,000 to BAYO RICE MILLS, Moniepoint Microfinance Bank ••0507, for Taskiem survey.") ||
		!strings.Contains(fmt.Sprint(kinds), "pay_ready") {
		t.Fatalf("the answer: %q %v", said, kinds)
	}
	// "Send 22k to" the account: a Ready to pay card, the bank before the
	// number or after it.
	for m, want := range map[string]string{
		pastedSend:      ".",
		pastedSendFor:   ", for Taskiem survey.",
		pastedBankAfter: ", for Taskiem survey.",
		// The details with an amount and no word to pay: made ready too.
		"9128940507 Moniepoint Folami aliat 22k": ".",
	} {
		said, kinds := chatSay(t, owner, path, m)
		if !strings.Contains(said, "Ready to pay ₦22,000 to BAYO RICE MILLS, Moniepoint Microfinance Bank ••0507"+want) || !strings.Contains(fmt.Sprint(kinds), "pay_ready") {
			t.Fatalf("%q: %q %v", m, said, kinds)
		}
	}
	// After the model asked something, a payment typed whole is read as
	// itself: the model is not asked again, with the two run together.
	if said, _ := chatSay(t, owner, path, "the thing for the survey people"); !strings.Contains(said, "What would you like to do?") {
		t.Fatalf("the model's question: %q", said)
	}
	asked := len(fake.Requests())
	if said, _ := chatSay(t, owner, path, pastedSendFor); !strings.Contains(said, "Ready to pay ₦22,000 to BAYO RICE MILLS") {
		t.Fatalf("after the model's question: %q", said)
	}
	if len(fake.Requests()) != asked {
		t.Fatalf("the payment went to the model")
	}
	// So are account details sent alone.
	chatSay(t, owner, path, "the thing for the survey people")
	if said, _ := chatSay(t, owner, path, pastedNameLast); !strings.Contains(said, offer) {
		t.Fatalf("account details after the model's question: %q", said)
	}
	// Kept instead of paid: "save".
	if said, _ := chatSay(t, owner, path, "save"); !strings.Contains(said, "Save this as @bayo?") || strings.Contains(said, "does not list") {
		t.Fatalf("save: %q", said)
	}
	if said, _ := chatSay(t, owner, path, "yes"); !strings.Contains(said, "Saved as @bayo") {
		t.Fatalf("saved: %q", said)
	}
	if got := stringOf(owner.must(200, "GET", "/v1/saved", nil)); !strings.Contains(got, "Moniepoint ••0507") || !strings.Contains(got, "BAYO RICE MILLS") {
		t.Fatalf("kept: %s", got)
	}
	// A phone is still a phone: nothing offered to pay.
	for _, m := range []string{"call me on 9128940507", "his number is 9128940507"} {
		if said, _ := chatSay(t, owner, path, m); strings.Contains(said, "account (") {
			t.Fatalf("%q read as an account: %q", m, said)
		}
	}
}

// The same on You (/v1/me/taskiem-chat): the person's own Taskiem chat,
// paid from their wallet, with its balance after; "save aliat" keeps the
// account among their own saved things.
func TestYouChatPaysPastedAccount(t *testing.T) {
	w := newYouPayWorld(t)
	tolu, toluID, _, _ := w.person(t, "+2348031119072")
	w.pin(t, toluID)
	w.sv.Names["9128940507"] = "ALIAT MOTUNRAYO FOLAMI"
	const path = "/v1/me/taskiem-chat"
	const offer = "That is ALIAT MOTUNRAYO FOLAMI's account (Moniepoint Microfinance Bank ••0507). To pay, send how much, like 5k."
	for _, m := range []string{pastedNameLast, pastedBankFirst} {
		if said, _ := chatSay(t, tolu, path, m); !strings.Contains(said, offer) || !strings.Contains(said, "send save aliat") {
			t.Fatalf("%q: %q", m, said)
		}
	}
	if said, kinds := chatSay(t, tolu, path, "22k for Taskiem survey"); !strings.Contains(said, "Ready to pay ₦22,000 to ALIAT MOTUNRAYO FOLAMI, Moniepoint Microfinance Bank ••0507, for Taskiem survey.") ||
		!strings.Contains(said, "Balance after") || !strings.Contains(fmt.Sprint(kinds), "pay_ready") {
		t.Fatalf("the answer: %q %v", said, kinds)
	}
	for m, want := range map[string]string{
		pastedSend:      ".",
		pastedSendFor:   ", for Taskiem survey.",
		pastedBankAfter: ", for Taskiem survey.",
	} {
		said, kinds := chatSay(t, tolu, path, m)
		if !strings.Contains(said, "Ready to pay ₦22,000 to ALIAT MOTUNRAYO FOLAMI, Moniepoint Microfinance Bank ••0507"+want) || !strings.Contains(fmt.Sprint(kinds), "pay_ready") {
			t.Fatalf("%q: %q %v", m, said, kinds)
		}
	}
	chatSay(t, tolu, path, pastedNameLast)
	if said, _ := chatSay(t, tolu, path, "save aliat"); !strings.Contains(said, "@aliat") {
		t.Fatalf("save: %q", said)
	}
	if said, _ := chatSay(t, tolu, path, "yes"); !strings.Contains(said, "Saved as @aliat") {
		t.Fatalf("saved: %q", said)
	}
}
