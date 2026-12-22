package api_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	linkconn "github.com/israel-duff/taskiem/connectors/link"
	sfconn "github.com/israel-duff/taskiem/connectors/storefront"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// purchase is the buyer's purchase order with a reference.
func (x *sellersItemWorld) purchase(t *testing.T, ref string) map[string]any {
	t.Helper()
	for _, p := range x.buyer.must(200, "GET", "/v1/stock/purchases", nil)["purchases"].([]any) {
		if m := p.(map[string]any); m["reference"] == ref {
			return m
		}
	}
	t.Fatalf("no purchase order %s", ref)
	return nil
}

// again sends another order of an item of the buyer's own it has ordered
// by hand before (handOrder made it).
func (x *sellersItemWorld) again(t *testing.T, key, name string, quantity, cost int) string {
	t.Helper()
	var item any
	for _, it := range x.buyer.must(200, "GET", "/v1/stock", nil)["items"].([]any) {
		if m := it.(map[string]any); m["name"] == name {
			item = m["id"]
		}
	}
	po := x.buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": x.sup,
		"lines": []any{map[string]any{"item_id": item, "quantity": quantity, "cost_kobo": cost}}}, "Idempotency-Key", key)["purchase"].(map[string]any)["id"].(string)
	return x.buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
}

// acceptChange is the buyer's accept of the seller's change on an order.
func (x *sellersItemWorld) acceptChange(t *testing.T, ref string) (int, map[string]any) {
	t.Helper()
	return x.buyer.do("POST", "/v1/stock/purchases/"+x.purchase(t, ref)["id"].(string)+"/accept-change", nil)
}

// acceptsLinkedOrders is a seller's workflow that accepts each linked
// order that is new and within the credit limit, as a run: no person.
const acceptsLinkedOrders = `{"schema":"wd/v1","id":"wf_acceptLinked","version":1,"name":"Accept linked orders",
  "trigger":{"type":"link","config":{"event":"order.received"}},
  "steps":[
    {"id":"order","type":"connector","connector":"link@1","action":"get_order","input":{"reference":"=trigger.body.reference"}},
    {"id":"accept","type":"connector","connector":"link@1","action":"order_step","needs":["order"],
     "when":"=steps.order.output.status == 'received' && !steps.order.output.over_limit",
     "input":{"reference":"=trigger.body.reference","step":"accept"}}]}`

// settleRuns does the linked-order work and the runs it starts until
// both are quiet.
func settleRuns(t *testing.T, w *waTablesWorld) {
	t.Helper()
	for range 3 {
		drainLinked(t, w.world)
		w.env.Drain(t)
	}
	drainLinked(t, w.world)
}

// A seller's workflow run is no person. It accepts an order the seller's
// side priced; an offer at the buyer's price, and a line only the buyer
// priced, wait for a person, and the step says why.
func TestSellersRunAcceptsOnlyWhatTheSellerPriced(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	if err := x.w.env.Registry.Register(linkconn.New(x.w.srv)); err != nil {
		t.Fatal(err)
	}
	// The run alone accepts here: the link does not accept by itself.
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	x.seller.must(200, "PUT", "/v1/trade-floors", map[string]any{"item_id": x.water, "floor_kobo": 1900})
	drainLinked(t, x.w.world)
	publishFlow(t, x.seller, acceptsLinkedOrders)

	// From the list, at the list's price: the run accepts it.
	listed := x.byHand(t, "listed", 3)
	settleRuns(t, x.w)
	if o := x.order(t, listed); o["status"] != "accepted" || !strings.HasPrefix(o["decided_by"].(string), "workflow:") {
		t.Fatalf("an order at the seller's list price: status %v, decided by %v", o["status"], o["decided_by"])
	}

	// An offer: ₦1 for 20 sachets listed at ₦400, under the floor.
	po := x.buyer.must(201, "POST", "/v1/supplier-prices/"+x.link+"/order", map[string]any{"lines": []any{map[string]any{"seller_item_id": x.water, "quantity": 20, "item_id": x.gen}},
		"offer": true, "total_kobo": 100}, "Idempotency-Key", "low")["purchase"].(map[string]any)["id"].(string)
	offer := x.buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	settleRuns(t, x.w)
	// By hand: an item the seller does not keep, at the buyer's ₦1.
	hand := x.handOrder(t, "cement", "Cement 50kg", 100, 100)
	settleRuns(t, x.w)

	for name, ref := range map[string]string{"an offer under the floor": offer, "a line only the buyer priced": hand} {
		o := x.order(t, ref)
		if o["status"] != "received" {
			t.Errorf("%s was %v with no person at the seller (decided by %v): %v", name, o["status"], o["decided_by"], o["lines"])
		}
	}
	// The step says why, in plain words, for whoever reads the run.
	var why string
	if err := x.w.env.DB.Admin.QueryRow(context.Background(), `SELECT COALESCE(string_agg(payload::text, ' '), '') FROM run_events
		WHERE type = 'StepFailed' AND payload::text LIKE '%waits for a person%'`).Scan(&why); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(why, "is an offer at the buyer's price") || !strings.Contains(why, "has a line your prices did not price") {
		t.Errorf("the refused steps do not say why: %q", why)
	}
}

// The credit limit holds when the buyer accepts the changes the system
// made ("Our prices"): two orders, each within the limit, are not both
// accepted past it with no person at the seller.
func TestAcceptingTheSystemsChangesKeepsToTheCreditLimit(t *testing.T) {
	x, _ := offeredWorld(t, false)
	// A limit of ₦100; each order is 3 at ₦20, ₦60.
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": true, "credit_limit_kobo": 10000})
	a := x.handOrder(t, "a", "Sachet water", 3, 1500)
	drainLinked(t, x.w.world)
	b := x.again(t, "b", "Sachet water", 3, 1500)
	drainLinked(t, x.w.world)
	for _, ref := range []string{a, b} {
		if o := x.order(t, ref); o["status"] != "changed" || o["over_limit_at"] != nil {
			t.Fatalf("%s should be the system's change, within the limit: status %v, over %v", ref, o["status"], o["over_limit_at"])
		}
	}
	if st, body := x.acceptChange(t, a); st != 200 {
		t.Fatalf("the first change, within the limit: %d %v", st, body)
	}
	st, body := x.acceptChange(t, b)
	if st != 409 || !strings.Contains(toJSON(body), "credit limit") {
		t.Errorf("the second change takes the buyer past the limit: %d %v", st, body)
	}
	drainLinked(t, x.w.world)
	var owed float64
	for _, ref := range []string{a, b} {
		if o := x.order(t, ref); o["status"] == "accepted" {
			owed += o["total_kobo"].(float64)
		}
	}
	if owed > 10000 {
		t.Errorf("₦%v owed against a limit of ₦100, with no person at the seller", owed/100)
	}
	// The second order waits for a person at the seller, flagged, and the
	// buyer's order says so.
	if o := x.order(t, b); o["status"] != "received" || o["over_limit_at"] == nil || o["change"] != nil {
		t.Errorf("the order past the limit: status %v, over %v, change %v", o["status"], o["over_limit_at"], o["change"])
	}
	if p := x.purchase(t, b); p["seller_status"] != "received" || p["change"] != nil || p["seller_note"] == nil {
		t.Errorf("the buyer's order past the limit: %v, change %v, note %v", p["seller_status"], p["change"], p["seller_note"])
	}
}

// The system's change stands only while what made it stands. Once its
// 48 hours are gone, the seller's price has moved and the link no longer
// accepts by itself, the buyer's accept is refused, the change is
// withdrawn and the order waits for a person.
func TestSystemsChangeIsWithdrawnOnceItNoLongerStands(t *testing.T) {
	for name, c := range map[string]func(t *testing.T, x *sellersItemWorld){
		"lapsed": func(t *testing.T, x *sellersItemWorld) {
			if _, err := x.w.env.DB.Admin.Exec(context.Background(), `UPDATE link_orders SET deal_until = now() - interval '1 day'`); err != nil {
				t.Fatal(err)
			}
		},
		"the price moved": func(t *testing.T, x *sellersItemWorld) {
			x.seller.must(200, "PATCH", "/v1/stock/items/"+x.water, map[string]any{"price_kobo": 900000}, "Idempotency-Key", "up")
		},
		"no longer accepted by itself": func(t *testing.T, x *sellersItemWorld) {
			x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
		},
	} {
		t.Run(name, func(t *testing.T) {
			x, _ := offeredWorld(t, false)
			ref := x.handOrder(t, "a", "Sachet water", 3, 1500)
			drainLinked(t, x.w.world)
			if o := x.order(t, ref); o["status"] != "changed" {
				t.Fatalf("setup: status %v", o["status"])
			}
			c(t, x)
			drainLinked(t, x.w.world)
			st, body := x.acceptChange(t, ref)
			if st != 409 {
				t.Errorf("accepting the system's change: %d %v", st, body)
			}
			drainLinked(t, x.w.world)
			if o := x.order(t, ref); o["status"] != "received" || o["change"] != nil {
				t.Errorf("the order should wait for a person, its change withdrawn: status %v, change %v, decided by %v", o["status"], o["change"], o["decided_by"])
			}
			if p := x.purchase(t, ref); p["seller_status"] != "received" || p["change"] != nil || p["status"] != "sent" {
				t.Errorf("the buyer's order: %v (%v), change %v", p["seller_status"], p["status"], p["change"])
			}
		})
	}
}

// A change a person at the seller made is the seller's standing offer
// for its 48 hours: the buyer accepts it though the link does not accept
// by itself; once lapsed it is refused, and stays for the seller to
// answer again.
func TestPersonsChangeStandsUntilItLapses(t *testing.T) {
	x, _ := offeredWorld(t, false)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	change := func(ref string) {
		t.Helper()
		x.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/change", map[string]any{"lines": []any{map[string]any{"item": "Sachet water", "quantity": 3, "price_kobo": 2500}}})
		drainLinked(t, x.w.world)
	}
	a := x.handOrder(t, "a", "Sachet water", 3, 1500)
	drainLinked(t, x.w.world)
	change(a)
	if st, body := x.acceptChange(t, a); st != 200 {
		t.Fatalf("a person's change, in time: %d %v", st, body)
	}
	if o := x.order(t, a); o["status"] != "accepted" {
		t.Errorf("status %v", o["status"])
	}
	b := x.again(t, "b", "Sachet water", 3, 1500)
	drainLinked(t, x.w.world)
	change(b)
	if _, err := x.w.env.DB.Admin.Exec(context.Background(), `UPDATE link_orders SET deal_until = now() - interval '1 day' WHERE purchase_reference = $1`, b); err != nil {
		t.Fatal(err)
	}
	if st, body := x.acceptChange(t, b); st != 409 || !strings.Contains(toJSON(body), "lapsed") {
		t.Errorf("a person's change, lapsed: %d %v", st, body)
	}
	if o := x.order(t, b); o["status"] != "changed" {
		t.Errorf("a lapsed change stays for the seller to answer again: status %v", o["status"])
	}
}

// A price changed on the Tables page is the price the next order is
// priced at: the storefront's copy follows the row at once.
func TestPriceChangedOnTheTablesPageIsTheNextOrdersPrice(t *testing.T) {
	x, _ := offeredWorld(t, false)
	sf := x.seller.must(200, "GET", "/v1/storefront", nil)
	table := sf["catalogue_table"].(string)
	col := sf["catalogue_columns"].(map[string]any)["price"].(string)
	x.seller.must(200, "PATCH", "/v1/tables/"+table+"/rows/"+x.water, map[string]any{"set": map[string]any{col: "9000"}}, "Idempotency-Key", "p1")
	var price float64
	for _, it := range x.seller.must(200, "GET", "/v1/stock", nil)["items"].([]any) {
		if m := it.(map[string]any); m["id"] == x.water {
			price = m["price_kobo"].(float64)
		}
	}
	if price == 2000 {
		t.Fatal("setup: the table edit did not change the price")
	}
	ref := x.handOrder(t, "a", "Sachet water", 3, 2000)
	drainLinked(t, x.w.world)
	o := x.order(t, ref)
	l := o["lines"].([]any)[0].(map[string]any)
	if o["status"] == "accepted" || l["price_kobo"] != price {
		t.Errorf("status %v at %v (priced by %v) when the seller's price is %v", o["status"], l["price_kobo"], l["priced_by"], price)
	}
}

// An order held over the buyer's credit limit is not accepted by itself
// once the seller has ended the link, though the buyer is within the
// limit again: it waits for a person, and the hourly work lets it be.
func TestHeldOrderIsNotAcceptedByItselfAfterTheLinkEnded(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": true, "credit_limit_kobo": 100})
	ref := x.byHand(t, "hand", 3)
	drainLinked(t, x.w.world)
	if o := x.order(t, ref); o["status"] != "received" || o["over_limit_at"] == nil {
		t.Fatalf("setup: over the limit, the order waits: %v", o)
	}
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": true, "credit_limit_kobo": 100000000})
	x.seller.must(200, "POST", "/v1/links/"+x.sellerLink+"/end", nil)
	ctx := context.Background()
	if _, err := x.w.env.DB.Admin.Exec(ctx, `UPDATE link_orders_due SET due_at = now() WHERE kind = 'credit'`); err != nil {
		t.Fatal(err)
	}
	drainLinked(t, x.w.world)
	if o := x.order(t, ref); o["status"] != "received" {
		t.Errorf("status %v, decided by %v, after the seller ended the link", o["status"], o["decided_by"])
	}
	var left float64
	for _, it := range x.seller.must(200, "GET", "/v1/stock", nil)["items"].([]any) {
		if m := it.(map[string]any); m["id"] == x.water {
			left = m["stock"].(float64)
		}
	}
	if left != x.sellerItemQuantityAtTheOutset {
		t.Errorf("the seller's stock moved: %v", left)
	}
	var due int
	if err := x.w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM link_orders_due WHERE kind = 'credit'`).Scan(&due); err != nil {
		t.Fatal(err)
	}
	if due != 0 {
		t.Errorf("the hourly credit work still has %d of the ended link's orders", due)
	}
}

// An order for more than the seller has left of an item it counts is not
// accepted by itself: it waits for a person, and the count is untouched.
func TestOrderForMoreThanIsLeftWaitsForAPerson(t *testing.T) {
	x, reserve := offeredWorld(t, false)
	left := func() float64 {
		for _, it := range x.seller.must(200, "GET", "/v1/stock", nil)["items"].([]any) {
			if m := it.(map[string]any); m["id"] == reserve {
				return m["stock"].(float64)
			}
		}
		return -1
	}
	big := x.handOrder(t, "big", "Reserve stock", 5000, 2000) // 50 crates in stock
	drainLinked(t, x.w.world)
	if o := x.order(t, big); o["status"] != "received" || left() != 50 {
		t.Errorf("5000 crates with 50 in stock: status %v, %v left", o["status"], left())
	}
	// What there is enough of is accepted as before.
	small := x.again(t, "small", "Reserve stock", 20, 2000)
	drainLinked(t, x.w.world)
	if o := x.order(t, small); o["status"] != "accepted" || left() != 30 {
		t.Errorf("20 crates with 50 in stock: status %v, %v left", o["status"], left())
	}
	// And what is left counts the order accepted a moment ago.
	next := x.again(t, "next", "Reserve stock", 40, 2000)
	drainLinked(t, x.w.world)
	if o := x.order(t, next); o["status"] != "received" || left() != 30 {
		t.Errorf("40 crates with 30 left: status %v, %v left", o["status"], left())
	}
}

// acceptsEveryOrder is a seller's order workflow that accepts whatever
// its storefront takes, with no approval: a run, no person.
const acceptsEveryOrder = `{"schema":"wd/v1","id":"wf_acceptEvery","version":1,"name":"Accept every order",
  "trigger":{"type":"storefront","config":{"action":"order"}},
  "steps":[
    {"id":"accept","type":"connector","connector":"storefront@1","action":"decide",
     "input":{"reference":"=trigger.body.reference","decision":"accept"}}]}`

// A linked order starts the seller's own order workflow, as any order
// does. Where that workflow accepts with no approval, its accept is
// checked as any acceptance with no person is: an order at the seller's
// list price is accepted, an offer under the floor waits for a person.
func TestOrderWorkflowAcceptsALinkedOrderOnlyAsARunMay(t *testing.T) {
	ctx := context.Background()
	x := newSellersItemWorld(t, 1, true)
	if err := x.w.env.Registry.Register(sfconn.New(x.w.srv.Orders)); err != nil {
		t.Fatal(err)
	}
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	x.seller.must(200, "PUT", "/v1/trade-floors", map[string]any{"item_id": x.water, "floor_kobo": 1900})
	drainLinked(t, x.w.world)
	seller := uuid.MustParse(tenantOf(t, x.seller))
	wf := x.w.env.PublishIn(t, seller, acceptsEveryOrder)
	if err := db.InTenantTx(ctx, x.w.env.DB.App, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO triggers (id, tenant_id, workflow_id, version, environment, type, storefront_action) VALUES ($1, $2, $3, 1, 'prod', 'storefront', 'order')`,
			uuid.New(), seller, wf)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	listed := x.byHand(t, "listed", 3)
	settleRuns(t, x.w)
	if o := x.order(t, listed); o["status"] != "accepted" || !strings.HasPrefix(o["decided_by"].(string), "workflow:") {
		t.Fatalf("an order at the seller's list price: status %v, decided by %v", o["status"], o["decided_by"])
	}
	po := x.buyer.must(201, "POST", "/v1/supplier-prices/"+x.link+"/order", map[string]any{"lines": []any{map[string]any{"seller_item_id": x.water, "quantity": 20, "item_id": x.gen}},
		"offer": true, "total_kobo": 100}, "Idempotency-Key", "low")["purchase"].(map[string]any)["id"].(string)
	offer := x.buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	settleRuns(t, x.w)
	if o := x.order(t, offer); o["status"] != "received" {
		t.Errorf("an offer under the floor was %v with no person at the seller (decided by %v)", o["status"], o["decided_by"])
	}
	// Nor is a new order delivered without being accepted.
	if _, err := x.w.srv.Orders.Decide(ctx, seller, offer, "complete", "", "workflow:"+uuid.NewString()); err == nil {
		t.Error("a new linked order was completed without being accepted")
	}
	if o := x.order(t, offer); o["status"] != "received" {
		t.Errorf("status %v", o["status"])
	}
}

// A price read from a copy of the catalogue that is behind the
// catalogue's table, or that could not be refreshed, is not one to accept
// an order at with no person: the order waits until the copy is whole.
func TestOrderWaitsWhileTheCatalogueCopyIsBehind(t *testing.T) {
	ctx := context.Background()
	x, _ := offeredWorld(t, false)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	ref := x.handOrder(t, "a", "Sachet water", 3, 2000)
	drainLinked(t, x.w.world)
	if o := x.order(t, ref); o["status"] != "received" || o["lines"].([]any)[0].(map[string]any)["priced_by"] != "catalogue" {
		t.Fatalf("setup: %v", o)
	}
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": true})
	seller := uuid.MustParse(tenantOf(t, x.seller))
	ask := func() error {
		// The seller's table read for the accept, as the server reads it.
		table := links.ReadTablePrices(ctx, x.w.srv.Orders.Live, seller, []string{x.water})
		return db.InTenantTx(ctx, x.w.env.DB.App, []uuid.UUID{seller}, func(tx pgx.Tx) error {
			_, err := links.UnattendedTx(ctx, tx, seller, ref, links.Ask{Way: links.BySystem, Table: table})
			return err
		})
	}
	admin := func(q string) {
		t.Helper()
		if _, err := x.w.env.DB.Admin.Exec(ctx, q, seller); err != nil {
			t.Fatal(err)
		}
	}
	waitsFor := func(err error) string {
		var w *links.WaitsError
		if errors.As(err, &w) {
			return w.Why
		}
		return fmt.Sprint(err)
	}
	if err := ask(); err != nil {
		t.Fatalf("with the copy whole: %v", err)
	}
	// The last refresh failed: the old copy was kept.
	admin(`UPDATE storefronts SET catalogue_error = 'the catalogue has more than 500 rows' WHERE tenant_id = $1`)
	if err := ask(); waitsFor(err) != links.WaitsCatalogue {
		t.Errorf("with a copy that could not be refreshed: %v", err)
	}
	// A row of the catalogue's table written after the copy was read.
	admin(`UPDATE storefronts SET catalogue_error = NULL WHERE tenant_id = $1`)
	admin(`INSERT INTO table_row_changes (tenant_id, table_name, changed_at)
		SELECT s.tenant_id, d.name, now() + interval '1 minute' FROM storefronts s JOIN data_tables d ON d.id = s.catalogue_table WHERE s.tenant_id = $1
		ON CONFLICT (tenant_id, table_name) DO UPDATE SET changed_at = EXCLUDED.changed_at`)
	if err := ask(); waitsFor(err) != links.WaitsCatalogue {
		t.Errorf("with a row written since the copy was read: %v", err)
	}
	// Read again since: whole.
	admin(`UPDATE storefronts SET catalogue_read_at = now() + interval '2 minutes' WHERE tenant_id = $1`)
	if err := ask(); err != nil {
		t.Errorf("with the copy read again: %v", err)
	}
}

// An order is accepted only with the leave to, made for that order in
// that transaction by the person's door or by the checks for an order
// accepted with no person. Nothing else accepts.
func TestNoOrderIsAcceptedWithoutTheLeaveTo(t *testing.T) {
	ctx := context.Background()
	x := newSellersItemWorld(t, 1, true)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	a := x.byHand(t, "a", 3)
	b := x.byHand(t, "b", 3)
	drainLinked(t, x.w.world)
	seller := uuid.MustParse(tenantOf(t, x.seller))
	person := links.Actor{Type: "user", ID: uuid.NewString()}
	in := func(f func(tx pgx.Tx) error) error { return db.InTenantTx(ctx, x.w.env.DB.App, []uuid.UUID{seller}, f) }

	// No leave at all.
	if err := in(func(tx pgx.Tx) error {
		_, _, err := links.AcceptTx(ctx, tx, seller, links.Leave{}, person)
		return err
	}); !errors.Is(err, links.ErrState) {
		t.Errorf("accepted with no leave: %v", err)
	}
	if err := in(func(tx pgx.Tx) error {
		_, _, err := links.DecideTx(ctx, tx, seller, a, links.StepAccept, links.StepIn{}, person)
		return err
	}); !errors.Is(err, links.ErrState) {
		t.Errorf("accepted as any other step: %v", err)
	}
	// Taskiem and a run do not come in by the person's door.
	for _, by := range []links.Actor{{Type: "system", ID: "link-orders"}, {Type: "system", ID: "workflow:" + uuid.NewString()}, {}} {
		if err := in(func(tx pgx.Tx) error {
			_, err := links.PersonTx(ctx, tx, a, by)
			return err
		}); !errors.Is(err, links.ErrState) {
			t.Errorf("%v took the person's door: %v", by, err)
		}
	}
	// A leave made in one transaction accepts nothing in another.
	var stale links.Leave
	if err := in(func(tx pgx.Tx) error {
		var err error
		stale, err = links.PersonTx(ctx, tx, a, person)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := in(func(tx pgx.Tx) error {
		_, _, err := links.AcceptTx(ctx, tx, seller, stale, person)
		return err
	}); !errors.Is(err, links.ErrState) {
		t.Errorf("accepted with a leave from another transaction: %v", err)
	}
	// A leave for one order does not accept another, by the storefront's
	// own decision either; nor does that decision accept with none.
	if err := in(func(tx pgx.Tx) error {
		leave, err := links.PersonTx(ctx, tx, a, person)
		if err != nil {
			return err
		}
		_, moves, err := links.AcceptTx(ctx, tx, seller, leave, person)
		if err != nil {
			return err
		}
		_, _, err = x.w.srv.Orders.DecideTradeTx(ctx, tx, seller, b, "accept", "", "user:"+person.ID, moves.Trade())
		return err
	}); !errors.Is(err, storefront.ErrDecision) {
		t.Errorf("accepted with another order's leave: %v", err)
	}
	if _, err := x.w.srv.Orders.Decide(ctx, seller, a, "accept", "", "user:"+person.ID); !errors.Is(err, storefront.ErrDecision) {
		t.Errorf("the storefront's own decision accepted it with no leave: %v", err)
	}
	gate := x.w.srv.Orders.TradeGate
	x.w.srv.Orders.TradeGate = nil
	_, err := x.w.srv.Orders.Decide(ctx, seller, a, "accept", "", "workflow:"+uuid.NewString())
	x.w.srv.Orders.TradeGate = gate
	if !errors.Is(err, storefront.ErrDecision) {
		t.Errorf("accepted where nothing checks a run's accept: %v", err)
	}
	for _, ref := range []string{a, b} {
		if o := x.order(t, ref); o["status"] != "received" {
			t.Errorf("%s is %v", ref, o["status"])
		}
	}
	// With its own leave, in its own transaction, it is accepted.
	x.seller.must(200, "POST", "/v1/trade-orders/"+a+"/accept", nil)
	if o := x.order(t, a); o["status"] != "accepted" {
		t.Errorf("a person's accept: %v", o["status"])
	}
}

// A copy that is only behind is read again before the buyer's accept is
// refused: a row a workflow wrote a moment ago does not withdraw an
// answer that still stands.
func TestBuyersAcceptReadsTheCatalogueAgainWhenItsCopyIsBehind(t *testing.T) {
	ctx := context.Background()
	x, _ := offeredWorld(t, false)
	ref := x.handOrder(t, "a", "Sachet water", 3, 1500)
	drainLinked(t, x.w.world)
	if o := x.order(t, ref); o["status"] != "changed" {
		t.Fatalf("setup: status %v", o["status"])
	}
	if _, err := x.w.env.DB.Admin.Exec(ctx, `INSERT INTO table_row_changes (tenant_id, table_name, changed_at)
		SELECT s.tenant_id, d.name, clock_timestamp() FROM storefronts s JOIN data_tables d ON d.id = s.catalogue_table WHERE s.tenant_id = $1
		ON CONFLICT (tenant_id, table_name) DO UPDATE SET changed_at = EXCLUDED.changed_at`, tenantOf(t, x.seller)); err != nil {
		t.Fatal(err)
	}
	if st, body := x.acceptChange(t, ref); st != 200 {
		t.Fatalf("the price still stands once the copy is read again: %d %v", st, body)
	}
	if o := x.order(t, ref); o["status"] != "accepted" {
		t.Errorf("status %v", o["status"])
	}
}
