package api_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// orderWaitWorld is a shop whose orders are not paid ahead and wait to be
// accepted, with the chat tools on.
func orderWaitWorld(t *testing.T) *sellWorld {
	t.Helper()
	w := newSellWorld(t)
	ctx := context.Background()
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		_, err := storefront.SaveAction(ctx, tx, w.biz, storefront.Action{Kind: "order", Enabled: true, Payment: "none",
			Options: storefront.ActionOptions{Delivery: true, Zones: []storefront.Zone{{Name: "Lekki", FeeKobo: 150000}}}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE tenants SET chat_tools = true WHERE id = $1`, w.biz); err != nil {
		t.Fatal(err)
	}
	return w
}

// dayCards are the order_day cards of the person's Taskiem chat, read.
func dayCards(t *testing.T, c *client) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, x := range c.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
		m := x.(map[string]any)
		if m["kind"] != "order_day" {
			continue
		}
		var card map[string]any
		if err := json.Unmarshal([]byte(m["text"].(string)), &card); err != nil {
			t.Fatalf("a card that does not read: %v", m["text"])
		}
		out = append(out, card)
	}
	return out
}

// TestOrderDayChat (phase 4): an order has no card or alert of its own in
// the Taskiem chat; the day has one card, written with its first order,
// read with the day's counts, and at the day's end closed into its record,
// which is sent once to those who work the orders.
func TestOrderDayChat(t *testing.T) {
	w := orderWaitWorld(t)
	ctx := context.Background()
	w.srv.ChatHooks()
	ref := w.submit(t, "none")
	w.env.Drain(t)
	w.srv.WaitBackground()

	for _, x := range w.ada.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
		if k := x.(map[string]any)["kind"]; k == "page_order" {
			t.Fatalf("an order's own card: %v", x)
		}
	}
	for _, x := range w.ada.must(200, "GET", "/v1/chat-alerts", nil)["alerts"].([]any) {
		a := x.(map[string]any)
		if a["kind"] == "approval" || a["reference"] == ref {
			t.Fatalf("an order's own alert: %v", a)
		}
	}

	now := time.Now()
	var day string
	for range 3 { // three times over: one card
		if _, err := w.srv.OrderDaysTick(ctx, now); err != nil {
			t.Fatal(err)
		}
	}
	cards := dayCards(t, w.ada)
	if len(cards) != 1 {
		t.Fatalf("one day card: %v", cards)
	}
	c := cards[0]
	day, _ = c["day"].(string)
	if c["orders"] != float64(1) || c["need_you"] != float64(1) || c["total_kobo"] != float64(650000) || c["closed"] != nil {
		t.Fatalf("today's card: %v", c)
	}
	today := w.ada.must(200, "GET", "/v1/orders/today", nil)
	if today["day"] != day || today["closed"] != false || today["orders"] != float64(1) || today["need_rider"] != float64(0) || today["to_make"] != false {
		t.Fatalf("today: %v", today)
	}
	// One who starts working the orders later in the day gets today's
	// card too, once.
	cashier := addMember(t, w.world, w.ada, "cas", "cashier")
	for range 2 {
		if cards := dayCards(t, cashier); len(cards) != 1 || cards[0]["day"] != day || cards[0]["orders"] != float64(1) {
			t.Fatalf("a later member's card: %v", cards)
		}
	}
	viewer := addMember(t, w.world, w.ada, "vic", "viewer")
	if cards := dayCards(t, viewer); len(cards) != 0 {
		t.Fatalf("one who does not work the orders: %v", cards)
	}
	w.ada.must(400, "GET", "/v1/orders/today?day=monday", nil)
	if got := w.ada.must(200, "GET", "/v1/orders/today?day=2026-01-05", nil); got["orders"] != float64(0) || got["closed"] != true {
		t.Fatalf("a past day: %v", got)
	}

	// The day ends: the card is the day's record, and the record is sent.
	later := now.Add(26 * time.Hour)
	for i := 0; ; i++ {
		if _, err := w.srv.OrderDaysTick(ctx, later); err != nil {
			t.Fatal(err)
		}
		var closed bool
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT closed_at IS NOT NULL FROM order_days WHERE tenant_id = $1 AND day = $2`, w.biz, day).Scan(&closed); err != nil {
			t.Fatal(err)
		}
		if closed {
			break
		}
		if i > 20 {
			t.Fatal("the day never closed")
		}
	}
	if _, err := w.srv.OrderDaysTick(ctx, later); err != nil {
		t.Fatal(err)
	}
	cards = dayCards(t, w.ada)
	if len(cards) != 1 || cards[0]["closed"] != true || cards[0]["orders"] != float64(1) {
		t.Fatalf("the closed card: %v", cards)
	}
	d, _ := time.Parse(time.DateOnly, day)
	var titles []string
	rows, err := w.env.DB.Admin.Query(ctx, `SELECT title || ' / ' || body FROM notifications WHERE tenant_id = $1 AND group_key = $2 ORDER BY user_id`, w.biz, "order:day:"+day)
	if err != nil {
		t.Fatal(err)
	}
	if titles, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
		t.Fatal(err)
	}
	// Once to each who works the orders (Ada and the cashier).
	if want := d.Format("Monday") + ": 1 order / ₦6,500 · 0 done"; len(titles) != 2 || titles[0] != want || titles[1] != want {
		t.Fatalf("the day's record: %v, want %q to each", titles, want)
	}
}

// TestOrderNotices (phase 4): each person chooses how they hear of
// orders. Summaries when busy (the default): while the business has more
// than 5 orders in 5 minutes, the requests to accept are not sent one by
// one, and one summary goes instead, at most every 5 minutes; every
// order: each request is sent; only what needs them: no requests and no
// summaries.
func TestOrderNotices(t *testing.T) {
	w := orderWaitWorld(t)
	ctx := context.Background()
	if got := w.ada.must(200, "GET", "/v1/order-notices", nil); got["mode"] != "busy" {
		t.Fatalf("the default: %v", got)
	}
	w.ada.must(400, "PUT", "/v1/order-notices", map[string]any{"mode": "loud"})

	var refs []string
	for range 6 {
		refs = append(refs, w.submit(t, "none"))
	}
	w.env.Drain(t)
	if err := w.srv.ApprovalBellTick(ctx); err != nil {
		t.Fatal(err)
	}
	held := func() (held, sent int) {
		t.Helper()
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FILTER (WHERE n.error = 'summarised'), count(*) FILTER (WHERE n.error IS NULL)
			FROM whatsapp_notices n JOIN storefront_orders o ON o.run_id = n.run_id WHERE o.tenant_id = $1 AND n.channel = 'bell' AND n.step_id = 'decide'`, w.biz).Scan(&held, &sent); err != nil {
			t.Fatal(err)
		}
		return held, sent
	}
	if h, s := held(); h != 6 || s != 0 {
		t.Fatalf("busy: %d held, %d sent", h, s)
	}
	summaries := func() []string {
		t.Helper()
		rows, err := w.env.DB.Admin.Query(ctx, `SELECT title || ' / ' || body FROM notifications WHERE tenant_id = $1 AND group_key LIKE 'order:busy:%' ORDER BY created_at`, w.biz)
		if err != nil {
			t.Fatal(err)
		}
		got, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	now := time.Now()
	for range 2 {
		if _, err := w.srv.OrderSummariesTick(ctx, now); err != nil {
			t.Fatal(err)
		}
	}
	if got := summaries(); len(got) != 1 || got[0] != "6 new orders · ₦39,000 / 6 waiting" {
		t.Fatalf("one summary: %v", got)
	}

	// Every order: the next request is sent, busy or not.
	w.ada.must(200, "PUT", "/v1/order-notices", map[string]any{"mode": "every"})
	refs = append(refs, w.submit(t, "none"))
	w.env.Drain(t)
	if err := w.srv.ApprovalBellTick(ctx); err != nil {
		t.Fatal(err)
	}
	if h, s := held(); h != 6 || s != 1 {
		t.Fatalf("every order: %d held, %d sent", h, s)
	}
	if _, err := w.srv.OrderSummariesTick(ctx, now.Add(6*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if got := summaries(); len(got) != 1 {
		t.Fatalf("every order, no summary: %v", got)
	}

	// Only what needs them: nothing in a summary. Nobody else here would
	// hear of the order, so its request still comes.
	if got := w.ada.must(200, "PUT", "/v1/order-notices", map[string]any{"mode": "needs"}); got["mode"] != "needs" {
		t.Fatalf("needs: %v", got)
	}
	refs = append(refs, w.submit(t, "none"))
	w.env.Drain(t)
	if err := w.srv.ApprovalBellTick(ctx); err != nil {
		t.Fatal(err)
	}
	if h, s := held(); h != 6 || s != 2 {
		t.Fatalf("only what needs them: %d held, %d sent", h, s)
	}
	if _, err := w.srv.OrderSummariesTick(ctx, now.Add(12*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if got := summaries(); len(got) != 1 {
		t.Fatalf("only what needs them, no summary: %v", got)
	}

	// Back to summaries while still busy: what is held from now on is told
	// in the next summary, once its five minutes are up.
	w.ada.must(200, "PUT", "/v1/order-notices", map[string]any{"mode": "busy"})
	if _, err := w.srv.OrderSummariesTick(ctx, now.Add(18*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if got := summaries(); len(got) != 1 {
		t.Fatalf("nothing held, nothing told: %v", got)
	}
	refs = append(refs, w.submit(t, "none"))
	w.env.Drain(t)
	if err := w.srv.ApprovalBellTick(ctx); err != nil {
		t.Fatal(err)
	}
	if h, s := held(); h != 7 || s != 2 {
		t.Fatalf("busy again: %d held, %d sent", h, s)
	}
	if _, err := w.srv.OrderSummariesTick(ctx, now.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if got := summaries(); len(got) != 1 {
		t.Fatalf("within five minutes of the last: %v", got)
	}
	later := time.Now().Add(6 * time.Minute)
	if _, err := w.srv.OrderSummariesTick(ctx, later); err != nil {
		t.Fatal(err)
	}
	if got := summaries(); len(got) != 2 || got[1] != "1 new order · ₦6,500 / 1 waiting" {
		t.Fatalf("what was held since, once: %v (%d orders)", got, len(refs))
	}

	// The request to finish an order (mark it delivered) is held too, and
	// told as one to finish.
	o := mustOrder(t, w.dispatchWorld, refs[0])
	w.ada.must(200, "POST", "/v1/approvals/"+o.RunID.String()+"/decide", map[string]any{"decision": "approved"})
	w.env.Drain(t)
	if err := w.srv.ApprovalBellTick(ctx); err != nil {
		t.Fatal(err)
	}
	var doneHeld int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM order_held h JOIN storefront_orders o ON o.id = h.order_id
		WHERE o.reference = $1 AND h.step_id IN ('done', 'done_paid')`, refs[0]).Scan(&doneHeld); err != nil {
		t.Fatal(err)
	}
	if doneHeld != 1 {
		t.Fatalf("the request to finish it, held: %d", doneHeld)
	}
	if _, err := w.srv.OrderSummariesTick(ctx, later.Add(6*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if got := summaries(); len(got) != 3 || got[2] != "1 order to finish / " {
		t.Fatalf("one to finish: %v", got)
	}

	// Calm and nothing held: no more summaries, however long.
	for _, at := range []time.Duration{20 * time.Minute, 40 * time.Minute} {
		if _, err := w.srv.OrderSummariesTick(ctx, later.Add(at)); err != nil {
			t.Fatal(err)
		}
	}
	if got := summaries(); len(got) != 3 {
		t.Fatalf("summaries go on: %v", got)
	}
}
