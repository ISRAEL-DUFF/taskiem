package api_test

import (
	"bytes"
	"context"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	sfconn "github.com/israel-duff/taskiem/connectors/storefront"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/telegram"
	"github.com/israel-duff/taskiem/engine/telegram/telegramtest"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// One order, one approval card (docs/spec/mobile-app-look.md, "One card, closed
// everywhere"): an order's approval sent on WhatsApp and on Telegram is
// one card in the Taskiem chat, the other send a plain line; a resend adds
// no card; deciding it on Telegram closes it everywhere: the card says so,
// both Telegram messages are changed in place with no buttons, and
// WhatsApp gets a short reply to its request.
func TestApprovalOneCardClosedEverywhere(t *testing.T) {
	w := newWAWorld(t)
	ctx := context.Background()
	bot := telegramtest.New(t, tgToken)
	bot.Username = tgBot
	w.srv.Telegram = telegram.New(w.env.Store.Pool, telegram.Config{BotToken: tgToken, WebhookSecret: tgSecret, BotUsername: tgBot, APIURL: bot.URL},
		w.env.Egress, slog.New(slog.DiscardHandler))
	w.srv.ChatHooks()
	tgs := httptest.NewServer(w.srv.TelegramHooks())
	t.Cleanup(tgs.Close)
	tw := &tgWorld{world: w.world, bot: bot, tg: w.srv.Telegram, hook: tgs.URL}

	key, _ := storefront.InboxKey(bytes.Repeat([]byte{3}, 32))
	w.srv.PublicHosts = []string{shopDomain}
	w.srv.Orders = &storefront.Orders{Pool: w.env.DB.App, Vault: w.env.Vault, InboxKey: key, PreviewDomain: shopDomain,
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)},
		Start:    w.env.Store.Start, Signal: w.env.Store.DeliverSignalOnce, Cancel: w.env.Store.CancelRun}
	if err := w.env.Registry.Register(sfconn.New(w.srv.Orders)); err != nil {
		t.Fatal(err)
	}
	owner := w.tenant(t, "Ada's Kitchen", "ada@ada.test")
	verifyPhone(t, w.world, owner, "phone", "business")
	const on = "+2348010000051"
	const tgAcct = int64(9051)
	w.bind(t, owner, on)
	tw.link(t, owner, tgAcct, "ada")
	owner.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "ada-kitchen", "draft": map[string]any{"name": "Ada's Kitchen"}})
	wf := owner.must(201, "POST", "/v1/templates/storefront-order/instantiate", map[string]any{"params": map[string]any{}, "name": "Orders"})["id"].(string)
	owner.must(200, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil)
	owner.must(200, "PUT", "/v1/storefront/actions/order", map[string]any{"enabled": true, "payment": "none"})
	sfID := uuid.MustParse(owner.must(200, "POST", "/v1/storefront/publish", nil)["id"].(string))

	ref := storefront.NewReference("ada-kitchen")
	_, hash := storefront.NewStatusKey()
	ct, _ := storefront.SealSubmission(key, sfID, ref, storefront.Submission{Kind: "order", Payment: "none", Channel: "direct", Submitted: time.Now(),
		Basket: []storefront.Line{{ID: "1", Name: "Jollof rice", Quantity: 1, PriceKobo: 150000, LineKobo: 150000}}, TotalKobo: 150000, Fulfilment: "pickup",
		Customer: storefront.Customer{Name: "Bola Ade", Phone: "+2348031234567"}})
	var got *string
	if err := w.env.DB.PublicPool(t, 1).QueryRow(ctx, `SELECT taskiem_public_submit($1, 'order', $2, $3, $4, $5)`,
		sfID, ref, bytes.Repeat([]byte{7}, 32), hash, ct).Scan(&got); err != nil || got == nil {
		t.Fatalf("submit: %v %v", got, err)
	}
	if err := w.srv.Orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	w.env.Drain(t)
	var run string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT run_id::text FROM storefront_orders WHERE reference = $1`, ref).Scan(&run); err != nil {
		t.Fatal(err)
	}
	w.tick(t)

	waReq := w.graph.Last(t, on)
	tgReq := bot.Last(t, tgAcct)
	if !strings.Contains(waReq.Text, "Approval needed") || len(tgReq.Keyboard) != 2 || !strings.Contains(tgReq.Text, "Approval needed") {
		t.Fatalf("the requests: %q / %+v", waReq.Text, tgReq)
	}

	// cards are the approval cards of this order in the Taskiem chat, and
	// lines the plain lines its other sends read as.
	chat := func() (cards []map[string]any, lines []string) {
		t.Helper()
		for _, x := range owner.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
			m := x.(map[string]any)
			if a, _ := m["approval"].(map[string]any); a != nil && a["run_id"] == run && a["step_id"] == "decide" {
				cards = append(cards, a)
			}
			if s, _ := m["text"].(string); strings.HasPrefix(s, "Sent to ") {
				lines = append(lines, s)
			}
		}
		return cards, lines
	}
	cards, lines := chat()
	if len(cards) != 1 || cards[0]["state"] != "open" || len(lines) != 1 {
		t.Fatalf("one card: %d cards, lines %v", len(cards), lines)
	}

	// A resend ("approvals") adds no card.
	before := len(bot.Sent(tgAcct))
	tw.update(t, tgAcct, func(id int64) []byte { return telegramtest.Message(id, tgAcct, "", "approvals") })
	sent := bot.Sent(tgAcct)[before:]
	var tgReq2 telegramtest.Call
	for _, c := range sent {
		if len(c.Keyboard) == 2 {
			tgReq2 = c
		}
	}
	if len(tgReq2.Keyboard) != 2 {
		t.Fatalf("the resend: %+v", sent)
	}
	if cards, lines = chat(); len(cards) != 1 || len(lines) != 2 {
		t.Fatalf("after the resend: %d cards, lines %v", len(cards), lines)
	}

	// Accepted on Telegram: closed everywhere.
	waBefore := len(w.graph.Sent(on))
	tw.update(t, tgAcct, func(id int64) []byte {
		return telegramtest.Callback(id, tgAcct, tgReq.MessageID, "q1", tgReq.Keyboard[0][0].Data)
	})
	w.srv.WaitBackground()
	w.env.Drain(t)
	w.tick(t)
	if cards, _ = chat(); len(cards) != 1 || cards[0]["state"] != "approved" {
		t.Fatalf("the decided card: %v", cards)
	}
	edited := map[int64]telegramtest.Call{}
	for _, c := range bot.Calls("editMessageText") {
		if c.ChatID == tgAcct {
			edited[c.MessageID] = c
		}
	}
	for _, id := range []int64{tgReq.MessageID, tgReq2.MessageID} {
		e, ok := edited[id]
		if !ok || !strings.Contains(e.Text, "Accepted by ") || len(e.Keyboard) != 0 {
			t.Errorf("telegram message %d not closed: %+v", id, e)
		}
	}
	var reply *whatsapptest.Sent
	for _, m := range w.graph.Sent(on)[waBefore:] {
		if strings.Contains(m.Text, "Accepted by ") {
			reply = &m
		}
	}
	if reply == nil {
		t.Fatalf("no WhatsApp reply: %+v", w.graph.Sent(on)[waBefore:])
	}
	// Dealt with once.
	n := len(bot.Calls("editMessageText"))
	w.tick(t)
	if len(bot.Calls("editMessageText")) != n {
		t.Error("closed twice")
	}
	if cards, _ = chat(); len(cards) != 1 {
		t.Errorf("after closing: %d cards", len(cards))
	}
}
