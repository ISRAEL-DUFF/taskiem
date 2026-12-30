package api_test

import (
	"context"
	"strings"
	"testing"

	sfconn "github.com/israel-duff/taskiem/connectors/storefront"
)

// The queue and batches over real orders from the page, each with its
// order workflow: three to accept, one of them someone else's; accept
// all three at once (two move, the third is Cas's), the approvals
// answered as one by one; the same batch sent again moves nothing; then
// ready and done, the workflow's own "delivered" step answered.
func TestOrderBatchOverWorkflows(t *testing.T) {
	w, ada := newDispatchWorld(t, "Ada Stores")
	ctx := context.Background()
	if err := w.env.Registry.Register(sfconn.New(w.orders)); err != nil {
		t.Fatal(err)
	}
	cas := addMember(t, w.world, ada, "cas", "cashier")
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET name = 'Cas Obi' WHERE email = 'cas@acme.test'`); err != nil {
		t.Fatal(err)
	}
	refs := []string{w.submit(t, "none"), w.submit(t, "none"), w.submit(t, "none")}
	w.env.Drain(t)

	q := ada.must(200, "GET", "/v1/orders/queue", nil)
	rows := q["orders"].([]any)
	if len(rows) != 3 || rows[0].(map[string]any)["reference"] != refs[0] {
		t.Fatalf("to accept, oldest first: %v", rows)
	}
	first := rows[0].(map[string]any)
	if first["stage"] != "to_accept" || first["stage_name"] != "To accept" || first["who"] != "B•••" || !strings.Contains(first["items"].(string), "Jollof") || first["payment"] != "unpaid" {
		t.Errorf("a row: %v", first)
	}
	if tabs := toJSON(q["tabs"]); !strings.Contains(tabs, `"orders":3,"stage":"to_accept"`) {
		t.Errorf("tabs: %s", tabs)
	}
	// Paged.
	page := ada.must(200, "GET", "/v1/orders/queue?limit=2", nil)
	if len(page["orders"].([]any)) != 2 || page["next_cursor"] == nil {
		t.Fatalf("page 1: %v", page)
	}
	rest := ada.must(200, "GET", "/v1/orders/queue?limit=2&cursor="+page["next_cursor"].(string), nil)["orders"].([]any)
	if len(rest) != 1 || rest[0].(map[string]any)["reference"] != refs[2] {
		t.Errorf("page 2: %v", rest)
	}

	// Cas is on the second.
	cas.must(200, "POST", "/v1/orders/"+refs[1]+"/take", nil)
	if q := ada.must(200, "GET", "/v1/orders/queue", nil)["orders"].([]any); q[1].(map[string]any)["taken"].(map[string]any)["name"] != "Cas Obi" {
		t.Errorf("taken: %v", q[1])
	}
	// The order's own page says so, to each as they see it.
	if on := ada.must(200, "GET", "/v1/storefront/orders/"+refs[1], nil)["order"].(map[string]any)["taken"].(map[string]any); on["name"] != "Cas Obi" || on["mine"] != false {
		t.Errorf("the order's page, to Ada: %v", on)
	}
	if on := cas.must(200, "GET", "/v1/storefront/orders/"+refs[1], nil)["order"].(map[string]any)["taken"].(map[string]any); on["mine"] != true {
		t.Errorf("the order's page, to Cas: %v", on)
	}
	if o := ada.must(200, "GET", "/v1/storefront/orders/"+refs[0], nil)["order"].(map[string]any); o["taken"] != nil {
		t.Errorf("nobody on it: %v", o["taken"])
	}

	batch := map[string]any{"action": "accept", "references": refs, "key": "accept-batch-1"}
	res := ada.must(200, "POST", "/v1/orders/batch", batch)
	if toJSON(res["moved"]) != toJSON([]string{refs[0], refs[2]}) || toJSON(res["not_moved"]) != `[{"reference":"`+refs[1]+`","why":"Cas is on it."}]` {
		t.Fatalf("accept 3: %v", res)
	}
	w.env.Drain(t)
	for _, ref := range []string{refs[0], refs[2]} {
		if o := mustOrder(t, w, ref); o.Status != "accepted" || o.Stage != "working" {
			t.Errorf("%s: %s %s", ref, o.Status, o.Stage)
		}
	}
	var open int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM approvals a JOIN storefront_orders o ON o.run_id = a.run_id
		WHERE a.step_id = 'decide' AND a.status = 'open' AND o.reference = ANY ($1)`, refs).Scan(&open); err != nil {
		t.Fatal(err)
	}
	if open != 1 {
		t.Errorf("%d approvals still open to accept, want Cas's one", open)
	}
	// Sent again: the same answer, nothing moved again.
	if again := ada.must(200, "POST", "/v1/orders/batch", batch); toJSON(again) != toJSON(res) {
		t.Errorf("sent again: %v", again)
	}
	// Cas accepts theirs.
	if res := cas.must(200, "POST", "/v1/orders/batch", map[string]any{"action": "accept", "references": []string{refs[1]}, "key": "cas-accept-1"}); len(res["moved"].([]any)) != 1 {
		t.Fatalf("Cas accepting: %v", res)
	}
	w.env.Drain(t)

	// All three ready; one asked twice says so.
	res = ada.must(200, "POST", "/v1/orders/batch", map[string]any{"action": "ready", "references": []string{refs[0], refs[2]}, "key": "ready-batch-1"})
	if len(res["moved"].([]any)) != 2 {
		t.Fatalf("ready: %v", res)
	}
	res = ada.must(200, "POST", "/v1/orders/batch", map[string]any{"action": "ready", "references": []string{refs[0]}, "key": "ready-batch-2"})
	if toJSON(res["not_moved"]) != `[{"reference":"`+refs[0]+`","why":"It is already ready."}]` {
		t.Errorf("ready again: %v", res)
	}
	if q := ada.must(200, "GET", "/v1/orders/queue?stage=ready", nil); len(q["orders"].([]any)) != 2 {
		t.Errorf("the ready tab: %v", q["orders"])
	}

	// Not delivered before somebody took them out; Ada does.
	res = ada.must(200, "POST", "/v1/orders/batch", map[string]any{"action": "done", "references": []string{refs[0]}, "key": "done-batch-0"})
	if toJSON(res["not_moved"]) != `[{"reference":"`+refs[0]+`","why":"Give it to a rider first, or say you will deliver it yourself."}]` {
		t.Fatalf("done, nobody out: %v", res)
	}
	res = ada.must(200, "POST", "/v1/orders/batch", map[string]any{"action": "deliver_self", "references": []string{refs[0], refs[2]}, "key": "self-batch-1"})
	if len(res["moved"].([]any)) != 2 {
		t.Fatalf("deliver them ourselves: %v", res)
	}

	// Delivered: the workflow's own step answered.
	res = ada.must(200, "POST", "/v1/orders/batch", map[string]any{"action": "done", "references": refs, "key": "done-batch-1"})
	if len(res["moved"].([]any)) != 2 || res["not_moved"].([]any)[0].(map[string]any)["why"] != "Cas is on it." {
		t.Fatalf("done: %v", res)
	}
	w.env.Drain(t)
	if o := mustOrder(t, w, refs[0]); o.Status != "completed" || o.Stage != "done" {
		t.Errorf("delivered: %s %s", o.Status, o.Stage)
	}
	if q := ada.must(200, "GET", "/v1/orders/queue?stage=done", nil); len(q["orders"].([]any)) != 2 {
		t.Errorf("done today: %v", q["orders"])
	}

	// A batch that never answered (the server stopped under it) is taken
	// up again after ten minutes; before then its retry waits.
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO order_batches (tenant_id, user_id, key, action, created_at)
		SELECT $1, u.id, 'lost-batch', 'ready', now() FROM users u WHERE u.email = 'ada@ada.test'`, w.biz); err != nil {
		t.Fatal(err)
	}
	lost := map[string]any{"action": "ready", "references": []string{refs[0]}, "key": "lost-batch"}
	ada.must(409, "POST", "/v1/orders/batch", lost)
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE order_batches SET created_at = now() - interval '11 minutes' WHERE key = 'lost-batch'`); err != nil {
		t.Fatal(err)
	}
	if res := ada.must(200, "POST", "/v1/orders/batch", lost); toJSON(res["not_moved"]) != `[{"reference":"`+refs[0]+`","why":"It is done."}]` {
		t.Errorf("a lost batch taken up again: %v", res)
	}

	// What is refused before anything moves.
	ada.must(400, "POST", "/v1/orders/batch", map[string]any{"action": "fly", "references": refs, "key": "k-123456"})
	ada.must(400, "POST", "/v1/orders/batch", map[string]any{"action": "accept", "references": []string{}, "key": "k-123456"})
	ada.must(400, "POST", "/v1/orders/batch", map[string]any{"action": "accept", "references": refs, "key": "short"})
	ada.must(400, "GET", "/v1/orders/queue?stage=flying", nil)
	if res := ada.must(200, "POST", "/v1/orders/batch", map[string]any{"action": "accept", "references": []string{"P-NOPE"}, "key": "nope-batch"}); res["not_moved"].([]any)[0].(map[string]any)["why"] != "There is no such order." {
		t.Errorf("no such order: %v", res)
	}
}

// A linked business's order through the queue: the seller's own steps
// taken (accept, ready, delivered; a pickup is never on the way), the buyer's purchase
// following, as when each is pressed on the order.
func TestOrderBatchLinked(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	seller, buyer, _, _ := linkedPair(t, w.waWorld)
	letPayLater(t, seller)
	buyer.must(200, "POST", "/v1/stock/setup", nil)
	rice := buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 3, "unit": "bag", "cost_kobo": 4000000},
		"Idempotency-Key", "r")["item"].(map[string]any)["id"].(string)
	sup := buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Dangote", "phone": "0803 123 4500"})["supplier"].(map[string]any)
	link := buyer.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	buyer.must(200, "PUT", "/v1/stock/suppliers/"+sup["id"].(string)+"/link", map[string]any{"link_id": link})
	po := buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": sup["id"], "lines": []map[string]any{{"item_id": rice, "quantity": 10}}},
		"Idempotency-Key", "po-1")["purchase"].(map[string]any)["id"].(string)
	ref := buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	drainLinked(t, w.world)

	row := seller.must(200, "GET", "/v1/orders/queue?kind=linked", nil)["orders"].([]any)
	if len(row) != 1 || row[0].(map[string]any)["who"] != "Ada's Kitchen" || row[0].(map[string]any)["linked"] != true || row[0].(map[string]any)["payment"] != "credit" {
		t.Fatalf("the linked order in the queue: %v", row)
	}
	if got := seller.must(200, "GET", "/v1/orders/queue?kind=customer", nil)["orders"].([]any); len(got) != 0 {
		t.Errorf("customers only: %v", got)
	}
	step := func(action, wantStage, wantSeller string) {
		t.Helper()
		res := seller.must(200, "POST", "/v1/orders/batch", map[string]any{"action": action, "references": []string{ref}, "key": "linked-" + action})
		if len(res["moved"].([]any)) != 1 {
			t.Fatalf("%s: %v", action, res)
		}
		drainLinked(t, w.world)
		var stage string
		if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT stage FROM storefront_orders WHERE reference = $1`, ref).Scan(&stage); err != nil {
			t.Fatal(err)
		}
		if stage != wantStage {
			t.Errorf("after %s: stage %s, want %s", action, stage, wantStage)
		}
		if p := buyer.must(200, "GET", "/v1/stock/purchases/"+po, nil)["purchase"].(map[string]any); p["seller_status"] != wantSeller {
			t.Errorf("after %s the buyer sees %v, want %s", action, p["seller_status"], wantSeller)
		}
	}
	seller.must(200, "POST", "/v1/orders/"+ref+"/take", nil)
	if o := seller.must(200, "GET", "/v1/trade-orders/"+ref, nil)["order"].(map[string]any); o["taken"].(map[string]any)["mine"] != true || o["stage"] != "to_accept" {
		t.Errorf("the linked order's page: %v %v", o["taken"], o["stage"])
	}
	step("accept", "working", "accepted")
	step("ready", "ready", "ready")
	// Collected: no on the way for a pickup.
	if res := seller.must(200, "POST", "/v1/orders/batch", map[string]any{"action": "on_the_way", "references": []string{ref}, "key": "linked-way"}); toJSON(res["not_moved"]) != `[{"reference":"`+ref+`","why":"It is for pickup."}]` {
		t.Errorf("on the way, a pickup: %v", res)
	}
	step("done", "done", "delivered")
}
