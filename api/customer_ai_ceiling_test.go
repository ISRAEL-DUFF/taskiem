package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// People with no account, writing to a business's number, have their
// words read by the model only up to the business's daily ceiling for its
// customers (customer_ai_daily_tokens). Past it their messages are read
// without the model, the owner sees the ceiling was reached, and the
// business's own people's AI goes on. A message too long for the model
// is never sent to it.
func TestCustomersSpendOnlyTheirShareOfTheAIBudget(t *testing.T) {
	w := newWATablesWorld(t)
	w.srv.PublicHosts = []string{shopDomain}
	ctx := context.Background()
	w.graph.AddNumber(pnA, tokA, "+234 800 000 0001")
	alpha := w.tenant(t, "Mama Put Kitchen", "owner@mamaput.test")
	alphaID := uuid.MustParse(alpha.must(200, "GET", "/v1/me", nil)["tenant_id"].(string))
	verifyPhone(t, w.world, alpha, "phone", "business")
	alpha.must(200, "PUT", "/v1/whatsapp/number", map[string]any{"phone_number_id": pnA, "waba_id": "300000000000001", "access_token": tokA, "own_app": false})
	alpha.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	cashier := w.member(t, alpha, "cashier@mamaput.test", "cashier")
	w.srv.Orders = &storefront.Orders{Pool: w.env.DB.App, Vault: w.env.Vault, PreviewDomain: shopDomain,
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}}
	w.srv.Orders.ChatNotify = w.srv.ChatNotify
	w.srv.OrderReadInline = true
	w.srv.OrderTransfers = func(context.Context, uuid.UUID) bool { return true }
	alpha.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "mama-put", "draft": map[string]any{"name": "Mama Put Kitchen"}})
	table := alpha.must(201, "POST", "/v1/storefront/catalogue/make", map[string]any{"kind": "products"})["table_id"].(string)
	for _, it := range []map[string]any{{"name": "Jollof rice plate", "price": 4500, "available": true}, {"name": "Jollof rice cooler", "price": 38000, "available": true},
		{"name": "Chapman", "price": 1500, "available": true}} {
		alpha.must(201, "POST", "/v1/tables/"+table+"/rows", map[string]any{"row": it})
	}
	alpha.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)

	// Every model call costs the business 4,000 tokens. A customer's
	// first message below is read by the engine into a draft order, with
	// no model; every message after it is read by the model against that
	// draft, and the model finds nothing in it.
	model := &ai.Fake{Models: "claude-opus-5-5", Respond: func(ai.Request) (*ai.Response, error) {
		return &ai.Response{JSON: json.RawMessage(`{"orderable":false,"lines":[],"fulfilment":"","address":"","when":"","note":"","answers":[]}`),
			Usage: ai.Usage{InputTokens: 3000, OutputTokens: 1000}}, nil
	}}
	w.srv.AI = &api.AISettings{Provider: model}
	const daily = 10000
	if err := w.env.Store.SetLimits(ctx, alphaID, map[string]any{"customer_ai_daily_tokens": int64(daily)}, "operator"); err != nil {
		t.Fatal(err)
	}
	say := func(from, text string) {
		t.Helper()
		w.sendTo(t, "/channels/whatsapp", pnA, waSecret, from, whatsapptest.Text(text))
	}
	const unclear = "2 jolof and 1 chapman, deliver to 12 Herbert Macaulay Yaba"

	// A message too long for the model is not sent to it.
	say("+2348031110000", unclear)
	say("+2348031110000", "and add this"+strings.Repeat(" thank you very much my people", 80))
	if n := len(model.Requests()); n != 0 {
		t.Fatalf("the model was asked about a message of over 2,000 characters: %d", n)
	}

	// Five strangers, four messages each, fifteen of them for the model:
	// it reads until the day's ceiling is reached (three calls: 0, 4,000
	// and 8,000 tokens used are under 10,000), and no more.
	for i := range 5 {
		for range 4 {
			say(fmt.Sprintf("+23480311100%02d", i+1), unclear)
		}
	}
	if n := len(model.Requests()); n != 3 {
		t.Fatalf("the model was asked %d times on strangers' words; the day's ceiling of %d tokens allows 3", n, daily)
	}

	// The owner sees the ceiling, what was spent of it, and that it was
	// reached.
	lim := alpha.must(200, "GET", "/v1/limits", nil)
	if got := lim["limits"].(map[string]any)["customer_ai_daily_tokens"]; got != float64(daily) {
		t.Errorf("the ceiling as the owner sees it: %v", got)
	}
	if got := lim["usage"].(map[string]any)["customer_ai_tokens_today"]; got != float64(12000) {
		t.Errorf("spent on customers today: %v", got)
	}
	if hits := toJSON(lim["recent_hits"]); !strings.Contains(hits, `"limit":"customer_ai_daily_tokens"`) {
		t.Errorf("the ceiling reached is not among the limits hit: %s", hits)
	}

	// Past the ceiling a customer's plain order is still read, without
	// the model.
	say("+2348031110099", "I need 2 chapman, I'll come and pick it up")
	if n := len(model.Requests()); n != 3 {
		t.Fatalf("the model was asked past the ceiling: %d", n)
	}
	var chat string
	for _, c := range cashier.must(200, "GET", "/v1/customer-chats", nil)["chats"].([]any) {
		if c := c.(map[string]any); c["phone"] == "+2348031110099" {
			chat = c["id"].(string)
		}
	}
	if os := cashier.must(200, "GET", "/v1/customer-chats/"+chat+"/orders", nil)["orders"].([]any); len(os) != 1 {
		t.Fatalf("a plain order past the ceiling: %s", toJSON(os))
	}

	// The business's own people's AI goes on: a build still calls the
	// model.
	alpha.must(202, "POST", "/v1/ai/build", map[string]any{"goal": "pay approved loans with paystack"})
	w.srv.WaitBackground()
	if n := len(model.Requests()); n <= 3 {
		t.Fatalf("the business's own AI was stopped with its customers': %d model calls", n)
	}
}
