package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// orderCardOf is the order card of ref in a person's chat (its order as
// it is now), and how many messages the chat holds.
func orderCardOf(t *testing.T, c *client, path, ref string) (map[string]any, int) {
	t.Helper()
	msgs := c.must(200, "GET", path, nil)["messages"].([]any)
	for _, x := range msgs {
		card, _ := x.(map[string]any)["card"].(map[string]any)
		if card != nil && card["type"] == "order" && card["reference"] == ref {
			live, _ := card["order"].(map[string]any)
			return live, len(msgs)
		}
	}
	t.Fatalf("no order card for %s", ref)
	return nil, 0
}

// cardStepsOf is an order card's steps by stage: done, now.
func cardStepsOf(live map[string]any) map[string][2]bool {
	out := map[string][2]bool{}
	for _, x := range live["steps"].([]any) {
		s := x.(map[string]any)
		now, _ := s["now"].(bool)
		out[s["name"].(string)] = [2]bool{s["done"].(bool), now}
	}
	return out
}

// TestOrderCard (phase 6): an order placed in the app is one card that
// moves through the business's stages, never a message per step (but a
// pickup's ready): its
// steps by the business's names and when each was reached, where it is
// in words, an item taken off it, how long the place's orders usually
// take where it shows that, and Rate your order once it is collected; the
// business sees the same card.
func TestOrderCard(t *testing.T) {
	ctx := context.Background()
	w := newRatingWorld(t)
	tolu, _ := w.personIn(t, "+2348031110091")
	chat := w.chatOf(t, tolu)
	path := "/v1/me/chats/" + chat + "/messages"
	ref := w.order(t, tolu, chat, "c1", "Jollof rice", "Chapman")

	live, _ := orderCardOf(t, tolu, path, ref)
	if live["stage"] != "to_accept" || live["name"] != "Waiting for them to accept" || cardStepsOf(live)["Accepted"][0] {
		t.Fatalf("sent: %v", live)
	}
	w.sql(t, `UPDATE storefront_orders SET status = 'accepted', decided_at = now() WHERE reference = $1`, ref)
	live, _ = orderCardOf(t, tolu, path, ref)
	if s := cardStepsOf(live); live["stage"] != "working" || !s["Accepted"][0] || !s["Preparing"][1] || s["Ready"][0] || s["Collected"][0] {
		t.Fatalf("accepted: %v", live)
	}
	if _, ok := live["steps"].([]any)[0].(map[string]any)["at"]; !ok {
		t.Fatalf("when it was accepted: %v", live)
	}

	// Out of jollof: taken off, and the card says so.
	w.owner.must(200, "POST", "/v1/order-items/"+w.items["Jollof rice"]+"/out", map[string]any{"orders": "remove"})
	live, before := orderCardOf(t, tolu, path, ref)
	if rm := live["removed"].([]any); len(rm) != 1 || rm[0].(map[string]any)["name"] != "Jollof rice" || rm[0].(map[string]any)["quantity"] != float64(2) {
		t.Fatalf("taken off: %v", live["removed"])
	}

	// Moved on by the business: the card moves.
	w.owner.must(200, "POST", "/v1/orders/"+ref+"/move", map[string]any{"stage": "ready"})
	live, n := orderCardOf(t, tolu, path, ref)
	if s := cardStepsOf(live); live["stage"] != "ready" || live["line"] != "Ready for pickup" || !s["Ready"][1] || s["Preparing"][1] {
		t.Fatalf("ready: %v", live)
	}
	// Ready to collect is the one step told, with where to go.
	if n != before+1 {
		t.Fatalf("messages for ready: %d, then %d", before, n)
	}
	before = n
	// The business sees the same card.
	var person uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT person_id FROM storefront_orders WHERE reference = $1`, ref).Scan(&person); err != nil {
		t.Fatal(err)
	}
	if biz, _ := orderCardOf(t, w.owner, "/v1/customer-chats/"+w.threadOf(t, person)+"/messages", ref); biz["stage"] != "ready" || biz["can_rate"] != nil {
		t.Fatalf("the business's card: %v", biz)
	}

	// Collected: Rate your order, on the card.
	if _, err := w.srv.Orders.Decide(ctx, w.biz, ref, "complete", "", "user:owner"); err != nil {
		t.Fatal(err)
	}
	live, n = orderCardOf(t, tolu, path, ref)
	if live["stage"] != "done" || live["name"] != "Collected" || live["can_rate"] != true || !cardStepsOf(live)["Collected"][1] {
		t.Fatalf("collected: %v", live)
	}
	if n != before {
		t.Fatalf("a message for collected: %d, then %d", before, n)
	}
	tolu.must(201, "POST", "/v1/me/chats/"+chat+"/ratings/"+ref, rateBody(4, "", w.items["Chapman"], 4))
	if live, _ = orderCardOf(t, tolu, path, ref); live["can_rate"] != nil || live["rated"] != true || live["stars"] != float64(4) {
		t.Fatalf("rated: %v", live)
	}

	// How long orders usually take: shown only where the place turns it on.
	var place string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM business_places WHERE tenant_id = $1 AND main`, w.biz).Scan(&place); err != nil {
		t.Fatal(err)
	}
	for i := range 5 {
		r := w.order(t, tolu, chat, "u"+string(rune('a'+i)), "Chapman")
		w.sql(t, `UPDATE storefront_orders SET status = 'accepted' WHERE reference = $1`, r)
		w.sql(t, `UPDATE storefront_orders SET stage = 'ready' WHERE reference = $1`, r)
		w.sql(t, `UPDATE storefront_order_stages SET at = at + interval '38 minutes' WHERE stage = 'ready' AND order_id = (SELECT id FROM storefront_orders WHERE reference = $1)`, r)
	}
	next := w.order(t, tolu, chat, "u-next", "Chapman")
	w.sql(t, `UPDATE storefront_orders SET status = 'accepted' WHERE reference = $1`, next)
	if live, _ = orderCardOf(t, tolu, path, next); live["usual_minutes"] != nil {
		t.Fatalf("off unless turned on: %v", live)
	}
	got := w.owner.must(200, "PUT", "/v1/order-places/"+place, map[string]any{"show_wait": true})["places"].([]any)
	if got[0].(map[string]any)["show_wait"] != true {
		t.Fatalf("turned on: %v", got)
	}
	if live, _ = orderCardOf(t, tolu, path, next); live["usual_minutes"] != float64(40) {
		t.Fatalf("usually ready in: %v", live)
	}
}

// TestOrderStepMessages (phase 6): a customer told by SMS (an order from
// the shop page) hears only the steps that matter: accepted, on its way
// (not ready: an order for delivery hears "on its way" next), delivered;
// three messages for a delivered order.
func TestOrderStepMessages(t *testing.T) {
	w := orderWaitWorld(t)
	ctx := context.Background()
	ref := w.submit(t, "none")
	w.env.Drain(t)
	o := mustOrder(t, w.dispatchWorld, ref)
	w.ada.must(200, "POST", "/v1/approvals/"+o.RunID.String()+"/decide", map[string]any{"decision": "approved"})
	w.env.Drain(t)
	for _, st := range []string{"ready", "on_the_way"} {
		w.ada.must(200, "POST", "/v1/orders/"+ref+"/move", map[string]any{"stage": st})
	}
	if _, err := w.orders.Decide(ctx, w.biz, ref, "complete", "", "user:ada"); err != nil {
		t.Fatal(err)
	}
	w.env.Drain(t)
	var bodies []string
	if err := db.InTenantTx(ctx, w.env.DB.Admin, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		// The business's only order: every text it sent is about it.
		rows, err := tx.Query(ctx, `SELECT dedup_key FROM platform_messages WHERE tenant_id = $1 AND channel = 'sms' ORDER BY created_at`, w.biz)
		if err != nil {
			return err
		}
		bodies, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	}); err != nil {
		t.Fatal(err)
	}
	// Sealed: told apart by their keys (the workflow's accepted step, then
	// the steps on its way and delivered).
	if len(bodies) != 3 || strings.HasPrefix(bodies[0], "step:") || !strings.HasPrefix(bodies[1], "step:on_the_way:") || !strings.HasPrefix(bodies[2], "step:delivered:") {
		t.Fatalf("three messages, accepted, on its way, delivered: %q", bodies)
	}
	if o := mustOrder(t, w.dispatchWorld, ref); o.Status != "completed" {
		t.Fatalf("completed: %s", o.Status)
	}
	_ = storefront.StepTold
}
