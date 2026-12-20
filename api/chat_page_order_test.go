package api_test

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	sfconn "github.com/israel-duff/taskiem/connectors/storefront"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// pageOrderCards are the page_order cards of the person's Taskiem chat,
// by message id, their text read.
func pageOrderCards(t *testing.T, c *client) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	for _, x := range c.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
		m := x.(map[string]any)
		if m["kind"] != "page_order" {
			continue
		}
		var card map[string]any
		if err := json.Unmarshal([]byte(m["text"].(string)), &card); err != nil {
			t.Fatalf("a card that does not read: %v", m["text"])
		}
		out[m["id"].(string)] = card
	}
	return out
}

// onlyCard is the one card there is.
func onlyCard(t *testing.T, cards map[string]map[string]any) (string, map[string]any) {
	t.Helper()
	if len(cards) != 1 {
		t.Fatalf("cards: %v", cards)
	}
	for id, c := range cards {
		return id, c
	}
	return "", nil
}

// TestPageOrderCard (the Taskiem chat's page order card): an order from the
// page is one card, once, in the Taskiem chat of each person who works the
// orders, read as the order stands each time: Accept and Decline through its
// "Needs your OK" while new, Assign rider once accepted, then the rider's
// taps and the customer's rating; its approval and needs-a-rider alerts are
// not shown beside it, and the live stream sends the card again as the
// order moves.
func TestPageOrderCard(t *testing.T) {
	w, ada := newDispatchWorld(t, "Ada Stores")
	ctx := context.Background()
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE tenants SET chat_tools = true WHERE id = $1`, w.biz); err != nil {
		t.Fatal(err)
	}
	w.srv.ChatHooks()
	// The cards as before the busy day of orders (phase 4 writes none;
	// TestOrderDayChat).
	w.srv.PageOrderCards = true
	// The order workflow's steps record what is decided.
	if err := w.env.Registry.Register(sfconn.New(w.orders)); err != nil {
		t.Fatal(err)
	}
	viewer := addMember(t, w.world, ada, "vic", "viewer")
	cashier := addMember(t, w.world, ada, "cas", "cashier")

	// Musa taps in and is added.
	path := strings.TrimPrefix(ada.must(200, "GET", "/v1/riders", nil)["tap_in_url"].(string), "https://"+reachFormHost)
	loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
	const musa = "+2348031110001"
	w.whatsapp(t, musa, loc.Query().Get("text"))
	ada.must(201, "POST", "/v1/riders", map[string]any{"name": "Musa Bello", "phone": musa, "zones": []string{"Lekki"}, "fee_kobo": 100000})

	// An order from the page: its run starts and asks for an OK.
	ref := w.submit(t, "none")
	w.env.Drain(t)
	id, card := onlyCard(t, pageOrderCards(t, ada))
	if card["reference"] != ref || card["status"] != "received" || card["items"] != "2 Jollof rice" || card["zone"] != "Lekki" ||
		card["fulfilment"] != "delivery" || card["total_kobo"] != float64(650000) || card["delivery_kobo"] != float64(150000) || card["customer"] != "Bola" {
		t.Fatalf("the new order's card: %v", card)
	}
	ap, _ := card["approval"].(map[string]any)
	if ap == nil || ap["step_id"] != "decide" || card["assign"] == true || card["rider"] != nil {
		t.Fatalf("Accept and Decline while new: %v", card)
	}
	// One card a person: the cashier works the orders too; a viewer does not.
	if cs := pageOrderCards(t, cashier); len(cs) != 1 {
		t.Fatalf("the cashier's cards: %v", cs)
	}
	if cs := pageOrderCards(t, viewer); len(cs) != 0 {
		t.Fatalf("a viewer has a card: %v", cs)
	}
	// Its approval is on the card, not also an alert beside it.
	for _, x := range ada.must(200, "GET", "/v1/chat-alerts", nil)["alerts"].([]any) {
		a := x.(map[string]any)
		if a["kind"] == "approval" || a["kind"] == "rider" {
			t.Fatalf("the order shown twice: %v", a)
		}
	}
	// The card read again by itself.
	if got := ada.must(200, "GET", "/v1/taskiem-chat/page-orders/"+id, nil)["message"].(map[string]any); got["kind"] != "page_order" || !strings.Contains(got["text"].(string), `"step_id":"decide"`) {
		t.Fatalf("the card by itself: %v", got)
	}
	viewer.must(403, "GET", "/v1/taskiem-chat/page-orders/"+id, nil)
	cashier.must(404, "GET", "/v1/taskiem-chat/page-orders/"+id, nil) // the owner's card, not theirs

	// A second start of its run writes no second card.
	w.srv.Orders.Started(ctx, w.biz, mustOrder(t, w, ref))
	if cs := pageOrderCards(t, ada); len(cs) != 1 {
		t.Fatalf("written twice: %v", cs)
	}

	// The live stream sends the card again as the order moves.
	events, closeStream := chatStream(t, ada, "")
	defer closeStream()
	next(events, "ready", 3*time.Second, nil)

	// Accept on the card: its approval decided, the order accepted.
	ada.must(200, "POST", "/v1/approvals/"+ap["run_id"].(string)+"/decide", map[string]any{"decision": "approved"})
	w.env.Drain(t)
	_, card = onlyCard(t, pageOrderCards(t, ada))
	if card["status"] != "accepted" || card["approval"] != nil || card["assign"] != true {
		t.Fatalf("accepted, Assign rider: %v", card)
	}
	if e := next(events, "taskiem", 5*time.Second, func(e streamEvent) bool {
		for _, m := range e.Data["messages"].([]any) {
			if mm := m.(map[string]any); mm["id"] == id && strings.Contains(mm["text"].(string), `"status":"accepted"`) {
				return true
			}
		}
		return false
	}); e == nil {
		t.Fatal("the stream did not send the accepted card")
	}
	// The needs-a-rider alert is on the card, not beside it.
	for _, x := range ada.must(200, "GET", "/v1/chat-alerts", nil)["alerts"].([]any) {
		if a := x.(map[string]any); a["kind"] == "rider" {
			t.Fatalf("needs a rider twice: %v", a)
		}
	}

	// Assign rider: offered to Musa, then his taps, each on the card.
	if out := ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/offer", map[string]any{}); out["status"] != "offered" {
		t.Fatalf("offer %v", out)
	}
	rider := func() map[string]any {
		t.Helper()
		_, c := onlyCard(t, pageOrderCards(t, ada))
		r, _ := c["rider"].(map[string]any)
		if r == nil || c["assign"] == true {
			t.Fatalf("no rider on the card: %v", c)
		}
		return r
	}
	if r := rider(); r["name"] != "Musa Bello" || r["status"] != "offered" {
		t.Fatalf("offered: %v", r)
	}
	w.tick(t)
	got := w.press(t, musa, w.graph.Last(t, musa).Buttons[0].ID)
	if r := rider(); r["status"] != "accepted" {
		t.Fatalf("accepted: %v", r)
	}
	got = w.press(t, musa, got[0].Buttons[0].ID)
	if r := rider(); r["status"] != "picked_up" {
		t.Fatalf("picked up: %v", r)
	}
	got = w.press(t, musa, got[0].Buttons[0].ID)
	if r := rider(); r["status"] != "arrived" {
		t.Fatalf("at the door: %v", r)
	}
	w.press(t, musa, got[0].Buttons[0].ID)
	w.env.Drain(t)
	if r := rider(); r["status"] != "delivered" || r["rating"] != nil {
		t.Fatalf("delivered: %v", r)
	}
	// The customer rates the delivery: on the card.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE deliveries SET rating = 5, rated_at = now() WHERE tenant_id = $1`, w.biz); err != nil {
		t.Fatal(err)
	}
	if r := rider(); r["rating"] != float64(5) {
		t.Fatalf("rated: %v", r)
	}
	if e := next(events, "taskiem", 5*time.Second, func(e streamEvent) bool {
		for _, m := range e.Data["messages"].([]any) {
			if mm := m.(map[string]any); mm["id"] == id && strings.Contains(mm["text"].(string), `"rating":5`) {
				return true
			}
		}
		return false
	}); e == nil {
		t.Fatal("the stream did not send the rating")
	}

	// A person who no longer works the orders sees the reference alone.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE memberships SET role = 'viewer' WHERE tenant_id = $1 AND role = 'cashier'`, w.biz); err != nil {
		t.Fatal(err)
	}
	if _, c := onlyCard(t, pageOrderCards(t, cashier)); c["gone"] != true || c["reference"] != ref || c["status"] != nil {
		t.Fatalf("a card for one who no longer works the orders: %v", c)
	}
}

// TestPageOrderCardChatToolsOff: with chat tools off, no card is written
// and the alerts are as before.
func TestPageOrderCardChatToolsOff(t *testing.T) {
	w, ada := newDispatchWorld(t, "Ada Stores")
	w.srv.ChatHooks()
	w.submit(t, "none")
	w.env.Drain(t)
	if cs := pageOrderCards(t, ada); len(cs) != 0 {
		t.Fatalf("a card with chat tools off: %v", cs)
	}
}

// mustOrder is the order as the business has it.
func mustOrder(t *testing.T, w *dispatchWorld, ref string) storefront.Order {
	t.Helper()
	var o storefront.Order
	if err := db.InTenantTx(context.Background(), w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		var err error
		o, err = w.orders.GetOrder(context.Background(), tx, w.biz, ref)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return o
}
