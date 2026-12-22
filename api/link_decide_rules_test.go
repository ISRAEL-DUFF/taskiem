package api_test

import (
	"context"
	"encoding/json"
	"errors"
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
