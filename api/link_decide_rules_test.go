package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"

	sfconn "github.com/israel-duff/taskiem/connectors/storefront"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// decidesTheOrderNamed is a workflow started by hand that decides the
// order named as its input says, through the storefront's own decision.
const decidesTheOrderNamed = `{"schema":"wd/v1","id":"wf_decideNamed","version":1,"name":"Decide the order named","trigger":{"type":"manual"},
  "steps":[
    {"id":"decide","type":"connector","connector":"storefront@1","action":"decide",
     "input":{"reference":"=trigger.body.reference","decision":"=trigger.body.decision"}}]}`

// waitsForAPerson is a workflow that only waits: a run of it is running
// for as long as a test needs one.
const waitsForAPerson = `{"schema":"wd/v1","id":"wf_waits","version":1,"name":"Wait","trigger":{"type":"manual"},
  "steps":[{"id":"wait","type":"wait","config":{"duration":"1h"}}]}`

// tradeStatus is the seller's order's status, read as it is kept.
func tradeStatus(t *testing.T, x *sellersItemWorld, ref string) string {
	t.Helper()
	var status string
	if err := x.w.env.DB.Admin.QueryRow(context.Background(), `SELECT s.status FROM storefront_orders s JOIN link_orders o ON o.order_id = s.id
		WHERE o.purchase_reference = $1`, ref).Scan(&status); err != nil {
		t.Fatal(err)
	}
	return status
}

// A run outside prod, of a version prod does not run, decides no real
// order: not a member's who writes and publishes workflows and has no
// right over orders, where prod takes versions by promotion.
func TestRunOutsideProdDecidesNoRealOrder(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	if err := x.w.env.Registry.Register(sfconn.New(x.w.srv.Orders)); err != nil {
		t.Fatal(err)
	}
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	x.seller.must(201, "POST", "/v1/environments", map[string]any{"name": "staging"})
	x.seller.must(200, "PUT", "/v1/environments/prod", map[string]any{"promotion_from": "staging"})
	x.seller.must(201, "PUT", "/v1/roles/flow_writer", map[string]any{"permissions": []string{"workflow.read", "workflow.edit", "workflow.publish", "run.start", "run.read"}})
	drainLinked(t, x.w.world)
	writer := addMember(t, x.w.world, x.seller, "wale", "flow_writer")
	wf := writer.must(201, "POST", "/v1/workflows", map[string]any{"name": "decide", "definition": json.RawMessage(decidesTheOrderNamed)})["id"].(string)
	writer.must(200, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil)
	if in := deployedIn(t, x.seller, wf); in["prod"] != 0 {
		t.Fatalf("setup: prod runs version %d", in["prod"])
	}
	ref := x.byHand(t, "a", 3)
	drainLinked(t, x.w.world)
	run := func(env, decision string) {
		t.Helper()
		for _, c := range []*client{writer, keyFor(t, x.seller, "dev", "run.start", "run.read")} {
			c.do("POST", "/v1/workflows/"+wf+"/runs", map[string]any{"environment": env, "input": map[string]any{"reference": ref, "decision": decision}})
		}
		settleRuns(t, x.w)
	}
	run("dev", "accept")
	run("staging", "accept")
	if got := tradeStatus(t, x, ref); got != "received" {
		t.Fatalf("after a run outside prod accepted it: %s", got)
	}
	run("dev", "decline")
	if got := tradeStatus(t, x, ref); got != "received" {
		t.Fatalf("after a run outside prod declined it: %s", got)
	}
	x.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", map[string]any{})
	run("dev", "complete")
	if got := tradeStatus(t, x, ref); got != "accepted" {
		t.Fatalf("after a run outside prod completed it: %s", got)
	}
	x.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/dispatched", map[string]any{})
	drainLinked(t, x.w.world)
	run("dev", "cancel")
	if got := tradeStatus(t, x, ref); got != "dispatched" {
		t.Errorf("after a run outside prod cancelled it: %s", got)
	}
	if p := x.purchase(t, ref); p["status"] == "cancelled" {
		t.Errorf("the buyer's order: %v", p["status"])
	}
}

// The linked orders' side counts a run only while it runs in prod, of the
// version prod runs now: a run in dev, a run that ended, and a run that
// is none are refused whatever starts the decision.
func TestOnlyALiveProdRunOfTheDeployedVersionCounts(t *testing.T) {
	ctx := context.Background()
	x := newSellersItemWorld(t, 1, true)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	seller := uuid.MustParse(tenantOf(t, x.seller))
	wf := publishFlow(t, x.seller, waitsForAPerson)
	start := func(env string) string {
		t.Helper()
		return x.seller.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"environment": env})["run_id"].(string)
	}
	dev, prod, ended := start("dev"), start("prod"), start("prod")
	x.w.env.Drain(t)
	x.seller.must(200, "POST", "/v1/runs/"+ended+"/cancel", nil)
	x.w.env.Drain(t)
	// A second version, published: prod runs it now, not the first.
	stale := start("prod")
	x.w.env.Drain(t)
	x.seller.must(201, "POST", "/v1/workflows/"+wf+"/versions", map[string]any{"definition": json.RawMessage(waitsForAPerson)})
	x.seller.must(200, "POST", "/v1/workflows/"+wf+"/versions/2/publish", nil)
	ref := x.byHand(t, "a", 3)
	drainLinked(t, x.w.world)
	for name, run := range map[string]string{"a run in dev": dev, "a run that ended": ended, "a run that is none": uuid.NewString(), "a run of a version prod no longer runs": stale} {
		if _, err := x.w.srv.Orders.Decide(ctx, seller, ref, "accept", "", "workflow:"+run); !errors.Is(err, storefront.ErrDecision) {
			t.Errorf("%s accepted: %v", name, err)
		}
		if got := tradeStatus(t, x, ref); got != "received" {
			t.Fatalf("after %s: %s", name, got)
		}
	}
	_ = prod
	live := start("prod")
	x.w.env.Drain(t)
	if _, err := x.w.srv.Orders.Decide(ctx, seller, ref, "accept", "", "workflow:"+live); err != nil {
		t.Errorf("a run in prod of the version prod runs: %v", err)
	}
	if got := tradeStatus(t, x, ref); got != "accepted" {
		t.Errorf("after a live prod run: %s", got)
	}
}

// Every decision on a linked business's order by the storefront's own
// decision asks the linked orders' side: a run that is none, and an
// actor that is no run, decline, cancel and complete nothing.
func TestStorefrontDecisionOnALinkedOrderAsksTheLinkedSide(t *testing.T) {
	ctx := context.Background()
	x := newSellersItemWorld(t, 1, true)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": true, "credit_limit_kobo": 10000})
	seller := uuid.MustParse(tenantOf(t, x.seller))
	a := x.byHand(t, "a", 3) // ₦60 of ₦100
	drainLinked(t, x.w.world)
	if got := tradeStatus(t, x, a); got != "accepted" {
		t.Fatalf("setup: %s", got)
	}
	nobody := []string{"workflow:" + uuid.NewString(), "workflow:", "user:" + uuid.NewString(), "system:link-orders", ""}
	try := func(status string, decisions ...string) {
		t.Helper()
		for _, decision := range decisions {
			for _, actor := range nobody {
				if _, err := x.w.srv.Orders.Decide(ctx, seller, a, decision, "", actor); !errors.Is(err, storefront.ErrDecision) {
					t.Errorf("%s of an order that is %s by %q: %v", decision, status, actor, err)
				}
				if got := tradeStatus(t, x, a); got != status {
					t.Fatalf("after %s by %q: %s", decision, actor, got)
				}
			}
		}
	}
	try("accepted", "complete", "cancel", "decline")
	x.seller.must(200, "POST", "/v1/trade-orders/"+a+"/dispatched", map[string]any{})
	drainLinked(t, x.w.world)
	try("dispatched", "complete", "cancel", "decline")
	// The credit it uses is still counted: the next order waits.
	b := x.byHand(t, "b", 4) // ₦80 more
	drainLinked(t, x.w.world)
	if o := x.order(t, b); o["status"] != "received" || o["over_limit_at"] == nil {
		t.Errorf("the next order: %v, over the limit at %v", o["status"], o["over_limit_at"])
	}
	if p := x.purchase(t, a); fmt.Sprint(p["status"]) == "cancelled" || p["delivered_at"] != nil {
		t.Errorf("the buyer's order: %v, delivered at %v", p["status"], p["delivered_at"])
	}
}
