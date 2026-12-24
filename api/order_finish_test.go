package api_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	sfconn "github.com/israel-duff/taskiem/connectors/storefront"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// finishWorld is a shop whose workflow records what is decided, its owner
// on WhatsApp, with chat tools as asked.
func finishWorld(t *testing.T, tools bool) (*dispatchWorld, *client, string) {
	t.Helper()
	w, ada := newDispatchWorld(t, "Ada Stores")
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE tenants SET chat_tools = $2 WHERE id = $1`, w.biz, tools); err != nil {
		t.Fatal(err)
	}
	w.srv.ChatHooks()
	if err := w.env.Registry.Register(sfconn.New(w.orders)); err != nil {
		t.Fatal(err)
	}
	const adaWA = "+2348031110099"
	w.bindWA(t, ada, adaWA)
	w.whatsapp(t, adaWA, "help") // writing first, so buttons may be sent
	return w, ada, adaWA
}

// acceptOne accepts the one order waiting, from the Orders tab.
func (w *dispatchWorld) acceptOne(t *testing.T, c *client, ref string) {
	t.Helper()
	w.env.Drain(t)
	if out := doBatch(c, "accept", ref); out != "" {
		t.Fatalf("accept %s: %s", ref, out)
	}
	w.env.Drain(t)
	if err := w.srv.ApprovalBellTick(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// doBatch takes one action on one order, answering why it did not move.
func doBatch(c *client, action, ref string) string {
	batchKeys++
	res := c.must(200, "POST", "/v1/orders/batch", map[string]any{"action": action, "references": []string{ref}, "key": "finish-" + strings.Repeat("x", batchKeys)})
	if not := res["not_moved"].([]any); len(not) > 0 {
		return not[0].(map[string]any)["why"].(string)
	}
	return ""
}

var batchKeys int

func also(card map[string]any) []string {
	var out []string
	l, _ := card["also"].([]any)
	for _, x := range l {
		out = append(out, x.(string))
	}
	return out
}

// TestFinishADelivery: an accepted order for delivery is one card in the
// chat that asks what comes next, and cannot be delivered, by any way,
// before a rider or the business took it out.
func TestFinishADelivery(t *testing.T) {
	w, ada, adaWA := finishWorld(t, true)
	ctx := context.Background()
	ref := w.submit(t, "none")
	w.acceptOne(t, ada, ref)
	card := func() map[string]any {
		t.Helper()
		_, c := onlyCard(t, pageOrderCards(t, ada))
		return c
	}
	needs := func(what, next string, more ...string) map[string]any {
		t.Helper()
		c := card()
		got, _ := c["next"].(string)
		if got != next || !slices.Equal(also(c), more) {
			t.Fatalf("%s: next %q also %v, want %q %v: %v", what, got, also(c), next, more, c)
		}
		return c
	}

	// No riders: never a dead end. The order's own page says the same.
	needs("no riders", "deliver_self", "add_rider")
	page := func(want string) {
		t.Helper()
		if got := toJSON(ada.must(200, "GET", "/v1/storefront/orders/"+ref, nil)["needs"]); got != want {
			t.Fatalf("the order's page: %s, want %s", got, want)
		}
	}
	page(`{"also":["add_rider"],"next":"deliver_self","self":false}`)
	// Those the bar's "needs a rider" opens.
	waiting := func(want int) {
		t.Helper()
		if got := ada.must(200, "GET", "/v1/orders/queue?needs_rider=true", nil)["orders"].([]any); len(got) != want {
			t.Fatalf("need a rider: %v, want %d", got, want)
		}
		if got := ada.must(200, "GET", "/v1/orders/today", nil)["need_rider"]; got != float64(want) {
			t.Fatalf("need_rider: %v, want %d", got, want)
		}
	}
	waiting(0)
	// The bell names what it needs, and opens the order.
	var title, link string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT title, link FROM notifications WHERE tenant_id = $1 AND title LIKE $2 || '%' ORDER BY created_at DESC LIMIT 1`, w.biz, ref).Scan(&title, &link); err != nil {
		t.Fatal(err)
	}
	if title != ref+" is accepted and is for delivery" || link != "/storefront/orders/"+ref {
		t.Fatalf("the bell: %q %q", title, link)
	}
	// WhatsApp: what to do next, no Approve and Reject.
	w.tick(t)
	msg := w.graph.Last(t, adaWA)
	if !strings.Contains(msg.Text, "Order "+ref+" is for delivery") || len(msg.Buttons) != 1 || msg.Buttons[0].Title != "I'll deliver it" {
		t.Fatalf("on WhatsApp: %+v", msg)
	}
	// Still one card: the message sent there is a line.
	needs("after WhatsApp", "deliver_self", "add_rider")

	// Not delivered, by any way.
	if why := doBatch(ada, "done", ref); why != "Give it to a rider first, or say you will deliver it yourself." {
		t.Fatalf("done, nobody out: %q", why)
	}
	run := mustOrder(t, w, ref).RunID.String()
	if got := ada.must(409, "POST", "/v1/approvals/"+run+"/done", map[string]any{"decision": "approved"}); !strings.Contains(got["error"].(string), "Give it to a rider first") {
		t.Fatalf("approved: %v", got)
	}
	if got := w.whatsapp(t, adaWA, "order "+ref+" delivered"); len(got) != 1 || !strings.Contains(got[0].Text, "has not gone out yet") {
		t.Fatalf("in chat: %+v", got)
	}
	for _, x := range ada.must(200, "GET", "/v1/approvals", nil)["approvals"].([]any) {
		if x.(map[string]any)["step_id"] == "done" {
			t.Fatalf("asked for a yes: %v", x)
		}
	}

	// A rider.
	bayo := ada.must(201, "POST", "/v1/riders", map[string]any{"name": "Bayo", "phone": "08031234567", "zones": []string{"Lekki"}, "fee_kobo": 150000})
	id, _ := bayo["id"].(string)
	if id == "" {
		id = bayo["rider"].(map[string]any)["id"].(string)
	}
	if c := needs("a rider", "give_rider", "deliver_self"); c["assign"] != true {
		t.Fatalf("assign: %v", c)
	}
	page(`{"also":["deliver_self"],"next":"give_rider","self":false}`)
	waiting(1)
	offer := func() {
		t.Helper()
		if got := ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/offer", map[string]any{"rider_id": id}); got["status"] != "offered" {
			t.Fatalf("offer: %v", got)
		}
	}
	offer()
	c := needs("asked", "", "give_other")
	waiting(0)
	if r := c["rider"].(map[string]any); r["name"] != "Bayo" || r["status"] != "offered" || r["expires_at"] == nil || r["phone"] != nil {
		t.Fatalf("asked: %v", r)
	}
	if why := doBatch(ada, "done", ref); why != "Bayo has been asked to take it and has not accepted yet." {
		t.Fatalf("done, asked: %q", why)
	}
	for _, a := range []string{"deliver_self", "on_the_way"} {
		if why := doBatch(ada, a, ref); why != "Bayo has been asked to take it: take it back first." {
			t.Fatalf("%s, asked: %q", a, why)
		}
	}
	if got := w.whatsapp(t, adaWA, "order "+ref+" on the way"); !strings.Contains(got[0].Text, "yourself?") {
		t.Fatalf("confirm: %+v", got)
	}
	if got := w.whatsapp(t, adaWA, "yes"); !strings.Contains(got[0].Text, "is with Bayo") {
		t.Fatalf("with Bayo: %+v", got)
	}
	row := func() map[string]any {
		t.Helper()
		for _, st := range []string{"working", "ready", "on_the_way"} {
			for _, x := range ada.must(200, "GET", "/v1/orders/queue?stage="+st, nil)["orders"].([]any) {
				if m := x.(map[string]any); m["reference"] == ref {
					return m
				}
			}
		}
		t.Fatal("not in the queue")
		return nil
	}
	if r := row(); r["next"] != nil || r["rider"].(map[string]any)["name"] != "Bayo" {
		t.Fatalf("the row, asked: %v", r)
	}

	// Taken back, and delivered by the business itself.
	ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/release", nil)
	needs("taken back", "give_rider", "deliver_self")
	if why := doBatch(ada, "deliver_self", ref); why != "" {
		t.Fatalf("deliver it myself: %q", why)
	}
	if c := needs("with the business", "delivered", "give_rider"); c["self"] != true {
		t.Fatalf("self: %v", c)
	}
	if r := row(); r["self"] != true || r["next"] != "done" {
		t.Fatalf("the row, out: %v", r)
	}
	if got := ada.must(200, "GET", "/v1/orders/today", nil); got["need_rider"] != float64(0) {
		t.Fatalf("out with the business, it needs no rider: %v", got["need_rider"])
	}
	// Given to a rider instead: it waits for them, not delivered.
	offer()
	needs("given instead", "", "give_other")
	ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/release", nil)
	needs("taken back again", "give_rider", "deliver_self")
	if why := doBatch(ada, "deliver_self", ref); why != "" {
		t.Fatalf("deliver it myself again: %q", why)
	}
	if why := doBatch(ada, "done", ref); why != "" {
		t.Fatalf("delivered: %q", why)
	}
	// At once, before its workflow comes to it.
	if o := mustOrder(t, w, ref); o.Status != "completed" {
		t.Fatalf("delivered at once: %s", o.Status)
	}
	w.env.Drain(t)
	if c := needs("delivered", ""); c["status"] != "completed" {
		t.Fatalf("the card: %v", c)
	}
}

// TestFinishForTheRider: once a rider picked it up, the business may mark
// it delivered for them; before, it may not. Then their fee is to pay.
func TestFinishForTheRider(t *testing.T) {
	w, ada, _ := finishWorld(t, true)
	ctx := context.Background()
	bayo := ada.must(201, "POST", "/v1/riders", map[string]any{"name": "Bayo", "phone": "08031234567", "zones": []string{"Lekki"}, "fee_kobo": 150000})
	id, _ := bayo["id"].(string)
	if id == "" {
		id = bayo["rider"].(map[string]any)["id"].(string)
	}
	ref := w.submit(t, "none")
	w.acceptOne(t, ada, ref)
	ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/offer", map[string]any{"rider_id": id})
	set := func(delivery, order string) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE deliveries SET status = $2, accepted_at = now(), picked_up_at = CASE WHEN $2 = 'picked_up' THEN now() END WHERE tenant_id = $1`, w.biz, delivery); err != nil {
			t.Fatal(err)
		}
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET status = $2 WHERE reference = $1`, ref, order); err != nil {
			t.Fatal(err)
		}
	}
	set("accepted", "dispatched")
	if why := doBatch(ada, "done", ref); why != "Bayo has not picked it up yet." {
		t.Fatalf("not picked up: %q", why)
	}
	_, c := onlyCard(t, pageOrderCards(t, ada))
	if !slices.Equal(also(c), []string{"give_other"}) || c["rider"].(map[string]any)["phone"] == nil {
		t.Fatalf("accepted: %v", c)
	}
	set("picked_up", "on_the_way")
	_, c = onlyCard(t, pageOrderCards(t, ada))
	if c["next"] != nil || !slices.Equal(also(c), []string{"delivered_for_rider"}) {
		t.Fatalf("picked up: %v", c)
	}
	if why := doBatch(ada, "done", ref); why != "" {
		t.Fatalf("delivered for Bayo: %q", why)
	}
	_, c = onlyCard(t, pageOrderCards(t, ada))
	if r := c["rider"].(map[string]any); c["status"] != "completed" || r["status"] != "delivered" || r["delivered_at"] == nil || !slices.Equal(also(c), []string{"pay_fee"}) {
		t.Fatalf("delivered: %v", c)
	}
}

// TestFinishAPickup: an order to collect never asks for a rider, though
// the business has some: ready, then collected, one at a time.
func TestFinishAPickup(t *testing.T) {
	w, ada, adaWA := finishWorld(t, true)
	ada.must(201, "POST", "/v1/riders", map[string]any{"name": "Bayo", "phone": "08031234567"})
	ref := w.submitWith(t, func(s *storefront.Submission) {
		s.Fulfilment, s.Zone, s.DeliveryKobo, s.TotalKobo, s.Payment = "pickup", "", 0, 500000, "none"
	})
	w.acceptOne(t, ada, ref)
	step := func(next string) {
		t.Helper()
		_, c := onlyCard(t, pageOrderCards(t, ada))
		got, _ := c["next"].(string)
		if got != next || c["also"] != nil || c["assign"] != nil {
			t.Fatalf("next %q, want %q: %v", got, next, c)
		}
	}
	step("ready")
	w.tick(t)
	if m := w.graph.Last(t, adaWA); !strings.Contains(m.Text, "is to be collected") || len(m.Buttons) != 1 || m.Buttons[0].Title != "It's ready" {
		t.Fatalf("on WhatsApp: %+v", m)
	}
	if why := doBatch(ada, "deliver_self", ref); why != "It is for pickup." {
		t.Fatalf("a pickup taken out: %q", why)
	}
	if why := doBatch(ada, "ready", ref); why != "" {
		t.Fatalf("ready: %q", why)
	}
	step("collected")
	if why := doBatch(ada, "done", ref); why != "" {
		t.Fatalf("collected: %q", why)
	}
	step("")
}

// TestFinishRequestKept: the request to finish an order kept in the chat
// from a chat app, with no card written (as those sent before), reads as
// the order's card, by itself and in the chat.
func TestFinishRequestKept(t *testing.T) {
	w, ada, adaWA := finishWorld(t, false)
	ref := w.submit(t, "none")
	w.acceptOne(t, ada, ref)
	w.tick(t)
	if m := w.graph.Last(t, adaWA); !strings.Contains(m.Text, ref) {
		t.Fatalf("on WhatsApp: %+v", m)
	}
	id, c := onlyCard(t, pageOrderCards(t, ada))
	if c["reference"] != ref || c["next"] != "deliver_self" {
		t.Fatalf("the card: %v", c)
	}
	if got := ada.must(200, "GET", "/v1/taskiem-chat/page-orders/"+id, nil)["message"].(map[string]any); got["kind"] != "page_order" || !strings.Contains(got["text"].(string), `"next":"deliver_self"`) {
		t.Fatalf("the card by itself: %v", got)
	}
	// In WhatsApp, start to finish.
	if got := w.press(t, adaWA, "order "+strings.ToLower(ref)+" on the way"); !strings.Contains(got[0].Text, "yourself?") {
		t.Fatalf("confirm: %+v", got)
	}
	if got := w.whatsapp(t, adaWA, "yes"); !strings.Contains(got[0].Text, "is on the way, with you") {
		t.Fatalf("out: %+v", got)
	}
	w.whatsapp(t, adaWA, "order "+ref+" delivered")
	if got := w.whatsapp(t, adaWA, "yes"); !strings.Contains(got[0].Text, "is completed") {
		t.Fatalf("delivered: %+v", got)
	}
	w.env.Drain(t)
	var open int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM approvals WHERE status = 'open' AND tenant_id = $1`, w.biz).Scan(&open); err != nil || open != 0 {
		t.Fatalf("approvals left open: %d %v", open, err)
	}
}
