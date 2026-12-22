package api_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/connectors/xenibase/xenibasetest"
	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// writeUnseen changes the price of the seller's water in the catalogue's
// table by a write Taskiem makes no note of, as the business's own
// access to its table, or a function in its database, would.
func (x *sellersItemWorld) writeUnseen(t *testing.T, kobo int) {
	t.Helper()
	ctx := context.Background()
	col := x.seller.must(200, "GET", "/v1/storefront", nil)["catalogue_columns"].(map[string]any)["price"].(string)
	var table string
	if err := x.w.env.DB.Admin.QueryRow(ctx, `SELECT d.name FROM storefronts s JOIN data_tables d ON d.id = s.catalogue_table WHERE s.tenant_id = $1`,
		tenantOf(t, x.seller)).Scan(&table); err != nil {
		t.Fatal(err)
	}
	wrote := false
	for _, p := range x.w.pg.Projects() {
		if x.w.pg.Table(p, table) == nil {
			continue
		}
		for _, r := range x.w.pg.Rows(p, table) {
			if fmt.Sprint(r["id"]) != x.water {
				continue
			}
			var now any = fmt.Sprint(kobo / 100)
			if _, text := r[col].(string); !text {
				now = kobo / 100
			}
			x.w.pg.Begin(p).Update(table, map[string]any{"id": r["id"]}, map[string]any{col: now}).Commit()
			wrote = true
		}
	}
	if !wrote {
		t.Fatalf("no row %s in table %s", x.water, table)
	}
}

// The price an order is accepted at by itself is the one the seller's
// table gives now, read when it is accepted: a price moved by a write
// Taskiem made no note of is not missed, though the copy of the
// catalogue still says the old one.
func TestOrderIsAcceptedAloneOnlyAtTheTablesPriceNow(t *testing.T) {
	x, _ := offeredWorld(t, false)
	x.writeUnseen(t, 900000) // ₦9,000; the copy says ₦20
	ref := x.handOrder(t, "a", "Sachet water", 3, 2000)
	drainLinked(t, x.w.world)
	o := x.order(t, ref)
	if o["status"] == "accepted" {
		t.Fatalf("accepted by itself at ₦20 while the table says ₦9,000 (decided by %v)", o["decided_by"])
	}
	// Back at the copy's price: the same order is accepted when the
	// credit work looks again, and a new one as it arrives.
	x.writeUnseen(t, 2000)
	again := x.again(t, "b", "Sachet water", 3, 2000)
	drainLinked(t, x.w.world)
	if o := x.order(t, again); o["status"] != "accepted" {
		t.Errorf("at the table's price: %v", o["status"])
	}
}

// When the table cannot be read, nothing is accepted by itself at the
// copy's price: the order waits for a person.
func TestOrderWaitsWhenTheTableCannotBeRead(t *testing.T) {
	x, _ := offeredWorld(t, false)
	// The buyer's order is written first: the buyer's own tables are
	// read for that.
	item := x.buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Sachet water", "quantity": 0, "unit": "unit"},
		"Idempotency-Key", "it")["item"].(map[string]any)["id"].(string)
	po := x.buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": x.sup,
		"lines": []any{map[string]any{"item_id": item, "quantity": 3, "cost_kobo": 2000}}}, "Idempotency-Key", "po")["purchase"].(map[string]any)["id"].(string)
	drainLinked(t, x.w.world)
	for range 40 {
		x.w.pg.Fail(xenibasetest.Failure{Method: http.MethodGet, PathPrefix: "/edge/", Status: 503})
		x.w.pg.Fail(xenibasetest.Failure{Method: http.MethodPost, PathPrefix: "/edge/", Status: 503})
	}
	ref := x.buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	drainLinked(t, x.w.world)
	var status string
	if err := x.w.env.DB.Admin.QueryRow(context.Background(), `SELECT s.status FROM storefront_orders s JOIN link_orders o ON o.order_id = s.id
		WHERE o.purchase_reference = $1`, ref).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "received" {
		t.Errorf("with the table not answering: %s", status)
	}
}

// tableSays is a reader of the catalogue's table that answers what a
// test tells it, or fails.
type tableSays struct {
	items map[string]storefront.Item
	err   error
	asked int
}

func (s *tableSays) Items(context.Context, uuid.UUID, storefront.Source, []string) (map[string]storefront.Item, error) {
	s.asked++
	return s.items, s.err
}

// The check itself: an order the catalogue priced is accepted with no
// person only when the seller's table, read for this accept, gives each
// item the price the order carries, on sale. With no reading, the
// refusal names the items to read. A table that did not answer, no
// reader at all, a reading of other items or of another business's
// table is not a pass.
func TestTheTableDecidesTheCataloguesPrice(t *testing.T) {
	ctx := context.Background()
	x, _ := offeredWorld(t, false)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	ref := x.handOrder(t, "a", "Sachet water", 3, 2000)
	drainLinked(t, x.w.world)
	seller := uuid.MustParse(tenantOf(t, x.seller))
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": true})
	price := func(kobo int64) *int64 { return &kobo }
	ask := func(table *links.TablePrices) error {
		return db.InTenantTx(ctx, x.w.env.DB.App, []uuid.UUID{seller}, func(tx pgx.Tx) error {
			_, err := links.UnattendedTx(ctx, tx, seller, ref, links.Ask{Way: links.BySystem, Table: table})
			return err
		})
	}
	why := func(err error) (string, []string) {
		var w *links.WaitsError
		if errors.As(err, &w) {
			return w.Why, w.Table
		}
		return fmt.Sprint(err), nil
	}
	// Not read yet: the refusal says what to read.
	if got, need := why(ask(nil)); got != links.WaitsCatalogue || len(need) != 1 || need[0] != x.water {
		t.Fatalf("with the table not read: %s, to read %v", got, need)
	}
	says := func(items map[string]storefront.Item) *tableSays { return &tableSays{items: items} }
	water := []string{x.water}
	for name, c := range map[string]struct {
		table *links.TablePrices
		want  string
		again bool
	}{
		"no reader":             {links.ReadTablePrices(ctx, nil, seller, water), links.WaitsCatalogue, false},
		"the table not reading": {links.ReadTablePrices(ctx, &tableSays{err: errors.New("timeout")}, seller, water), links.WaitsCatalogue, false},
		"other items read": {links.ReadTablePrices(ctx, says(map[string]storefront.Item{"other": {ID: "other", Available: true, PriceKobo: price(2000)}}), seller, []string{"other"}),
			links.WaitsCatalogue, true},
		"another business's table": {links.ReadTablePrices(ctx, says(map[string]storefront.Item{x.water: {ID: x.water, Available: true, PriceKobo: price(2000)}}), uuid.New(), water),
			links.WaitsCatalogue, true},
		"another price": {links.ReadTablePrices(ctx, says(map[string]storefront.Item{x.water: {ID: x.water, Available: true, PriceKobo: price(900000)}}), seller, water), links.WaitsPrices, false},
		"off sale":      {links.ReadTablePrices(ctx, says(map[string]storefront.Item{x.water: {ID: x.water, Available: false, PriceKobo: price(2000)}}), seller, water), links.WaitsPrices, false},
		"no price":      {links.ReadTablePrices(ctx, says(map[string]storefront.Item{x.water: {ID: x.water, Available: true}}), seller, water), links.WaitsPrices, false},
		"gone":          {links.ReadTablePrices(ctx, says(map[string]storefront.Item{}), seller, water), links.WaitsPrices, false},
	} {
		got, need := why(ask(c.table))
		if got != c.want || (len(need) > 0) != c.again {
			t.Errorf("%s: %s (to read %v), want %s", name, got, need, c.want)
		}
	}
	same := says(map[string]storefront.Item{x.water: {ID: x.water, Available: true, PriceKobo: price(2000)}})
	if err := ask(links.ReadTablePrices(ctx, same, seller, water)); err != nil {
		t.Errorf("the table at the order's price: %v", err)
	}
	if same.asked != 1 {
		t.Errorf("the table was read %d times for one reading", same.asked)
	}
}

// behind reports whether the seller's copy of its catalogue is known to
// be behind the catalogue's table.
func (x *sellersItemWorld) behind(t *testing.T) bool {
	t.Helper()
	seller := uuid.MustParse(tenantOf(t, x.seller))
	var behind bool
	if err := db.InTenantTx(context.Background(), x.w.env.DB.App, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		behind, err = storefront.CatalogueBehindTx(context.Background(), tx, seller)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return behind
}

// A workflow's step that calls a function in the business's database
// names no table and can write any: every table is marked, so the copy
// of the catalogue is known behind. A step that only reads marks none.
func TestAFunctionCallMarksEveryTable(t *testing.T) {
	ctx := context.Background()
	x, _ := offeredWorld(t, false)
	drainLinked(t, x.w.world)
	seller := uuid.MustParse(tenantOf(t, x.seller))
	x.seller.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)
	if x.behind(t) {
		t.Fatal("setup: the copy is behind after it was read again")
	}
	if err := datatables.MarkStepRowsChanged(ctx, x.w.env.DB.App, seller, "read_rows", map[string]any{"table": "anything"}); err != nil || x.behind(t) {
		t.Fatalf("a read marked the table: %v", err)
	}
	if err := datatables.MarkStepRowsChanged(ctx, x.w.env.DB.App, seller, "call_function", map[string]any{"function": "reprice"}); err != nil {
		t.Fatal(err)
	}
	if !x.behind(t) {
		t.Error("a function was called in the database and the copy of the catalogue is not known behind")
	}
}

// A write to a table's rows is marked before it is sent: when the write
// then fails, or its answer is lost, the table is marked all the same.
func TestATablesWriteIsMarkedBeforeItIsSent(t *testing.T) {
	ctx := context.Background()
	x, _ := offeredWorld(t, false)
	drainLinked(t, x.w.world)
	x.seller.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)
	if x.behind(t) {
		t.Fatal("setup: the copy is behind after it was read again")
	}
	var table string
	if err := x.w.env.DB.Admin.QueryRow(ctx, `SELECT d.id::text FROM storefronts s JOIN data_tables d ON d.id = s.catalogue_table WHERE s.tenant_id = $1`,
		tenantOf(t, x.seller)).Scan(&table); err != nil {
		t.Fatal(err)
	}
	col := x.seller.must(200, "GET", "/v1/storefront", nil)["catalogue_columns"].(map[string]any)["price"].(string)
	for _, m := range []string{http.MethodPatch, http.MethodPost, http.MethodPut} {
		x.w.pg.Fail(xenibasetest.Failure{Method: m, PathPrefix: "/edge/", LoseAnswer: true})
	}
	st, body := x.seller.do("PATCH", "/v1/tables/"+table+"/rows/"+x.water, map[string]any{"set": map[string]any{col: 9000}}, "Idempotency-Key", "lost")
	if st < 400 {
		t.Skipf("the write's answer was not lost: %d %v", st, body)
	}
	if !x.behind(t) {
		t.Errorf("a write whose answer was lost (%d) left the copy of the catalogue not known behind", st)
	}
}
