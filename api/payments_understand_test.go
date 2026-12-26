package api_test

import (
	"context"
	"encoding/json"
	"regexp"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	payconn "github.com/israel-duff/taskiem/connectors/payments"
	"github.com/israel-duff/taskiem/connectors/paystack"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/connector"
)

// Paying from a message, read by the understanding engine
// (docs/spec/understanding.md): the founder's four messages give their
// number, bank (with the payments account's code) and name; amounts and
// what it is for come with them; a misspelt bank is found, one as close to
// two is said to be in doubt; and a message the rules are unsure of is
// read by the model, masked, its answer checked again, the call recorded
// without the words.
func TestPayReadUnderstood(t *testing.T) {
	ctx := context.Background()
	w := newReachWorld(t)
	var asked []ai.Request
	w.srv.AI = &api.AISettings{Provider: &ai.Fake{Respond: func(r ai.Request) (*ai.Response, error) {
		asked = append(asked, r)
		b, _ := json.Marshal(map[string]any{"fits": true, "values": map[string]string{
			"account_number": "[NUMBER_1 (10 digits)]", "bank": "Zenith Bank", "name": "Usman Adamu", "amount": "", "purpose": ""}})
		return &ai.Response{Text: string(b), StopReason: "end_turn", Usage: ai.Usage{InputTokens: 300, OutputTokens: 40}}, nil
	}}}
	w.srv.AccountRails = payRails{}
	for _, c := range []*connector.Connector{payconn.New(w.srv.PaymentsOps()), paystack.New(paystack.Options{})} {
		if err := w.env.Registry.Register(c); err != nil {
			t.Fatal(err)
		}
	}
	banks := []map[string]any{{"name": "Access Bank", "code": "044"}, {"name": "Guaranty Trust Bank", "code": "058"}, {"name": "Accion Microfinance Bank", "code": "090134"}}
	w.srv.BillBanks = func(context.Context, uuid.UUID, string) ([]map[string]any, error) { return banks, nil }
	owner := w.tenant(t, "Ada Foods", "ada@understood.test")
	owner.must(201, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "paystack@1", "name": "main", "mode": "test",
		"credentials": map[string]string{"secret_key": "sk_test_good"}})

	for _, text := range []string{
		"0123456789 Access, Francise John",
		"Francis John, 0123456789 Access Bank",
		"Access Bank: 0123456789\nName: Francis John",
		"Bank: Access Bank\nAccount Number: 0123456789\nAccount Name: Francis John",
	} {
		got := owner.must(200, "POST", "/v1/payments/read", map[string]any{"text": text})
		if got["found"] != true || got["account_number"] != "0123456789" || got["bank_name"] != "Access Bank" || got["bank_code"] != "044" ||
			(got["name"] != "Francis John" && got["name"] != "Francise John") || got["read_by"] != "rules" || got["confidence"].(float64) < 0.6 {
			t.Errorf("%q: %v", text, got)
		}
	}
	got := owner.must(200, "POST", "/v1/payments/read", map[string]any{"text": "pls send 45k to 0123456789 gtb chidi okeke for stock"})
	if got["amount_kobo"] != float64(4500000) || got["name"] != "chidi okeke" || got["purpose"] != "stock" || got["pay_for"] != "stock bought" || got["bank_code"] != "058" {
		t.Errorf("one line: %v", got)
	}
	// Misspelt, and a bank only the payments account lists.
	if got := owner.must(200, "POST", "/v1/payments/read", map[string]any{"text": "0123456789 Acess bank Tolu Adebayo"}); got["bank_code"] != "044" || got["name"] != "Tolu Adebayo" {
		t.Errorf("misspelt: %v", got)
	}
	if got := owner.must(200, "POST", "/v1/payments/read", map[string]any{"text": "0123456789 accion mfb Tolu Adebayo"}); got["bank_code"] != "090134" || got["bank_name"] != "Accion Microfinance Bank" {
		t.Errorf("listed only: %v", got)
	}
	// As close to two banks: neither picked, the doubt said.
	if got := owner.must(200, "POST", "/v1/payments/read", map[string]any{"text": "0123456789 unitn"}); got["bank_name"] != nil || !slices.Contains(got["unsure"].([]any), any("bank")) {
		t.Errorf("in doubt: %v", got)
	}
	// Not an account: no reading, and the model is not asked.
	n := len(asked)
	if got := owner.must(200, "POST", "/v1/payments/read", map[string]any{"text": "Order ref 1234567890"}); got["found"] != false || len(asked) != n {
		t.Errorf("a reference: %v", got)
	}
	// The rules unsure (no bank, words they could not place): the model is
	// asked, sees no number, and its invented bank is refused; the name it
	// points at, in the message, is kept.
	got = owner.must(200, "POST", "/v1/payments/read", map[string]any{"text": "pay 0123456789 Usman Adamu, he banks with Paragon"})
	if len(asked) != n+1 {
		t.Fatalf("the model was not asked: %v", got)
	}
	if prompt := ai.PromptText(asked[n]); regexp.MustCompile(`\d{6}`).MatchString(prompt) {
		t.Errorf("a number reached the model: %s", prompt)
	}
	if got["account_number"] != "0123456789" || got["bank_name"] != nil || got["name"] != "Usman Adamu" {
		t.Errorf("grounded: %v", got)
	}
	var calls int
	var msgs string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*), COALESCE(max(messages::text), '') FROM ai_interactions WHERE kind = 'understanding' AND outcome = 'refused' AND total_tokens > 0`).Scan(&calls, &msgs); err != nil || calls != len(asked) || msgs != "[]" {
		t.Errorf("recorded: %d %q %v", calls, msgs, err)
	}
}
