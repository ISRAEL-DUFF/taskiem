package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/productstock"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/wd"
)

// Stock (docs/spec/stock.md, docs/spec/what-a-business-buys.md §4;
// decisions 0057 and 0070), the web's and the API's door: the Stock page's
// items, the catalogue's products each with the stock item it is counted
// by, and the materials; movements; adding items, changing their details,
// and moving their stock. Counts are kept on stock items in Taskiem's
// database, never in the catalogue table. Chat (whatsapp_stock.go) goes
// through the same functions.

var (
	// errStockOff: the business has no catalogue yet.
	errStockOff = errors.New("stock: no catalogue yet")
	// errItemExists: an item of that name is there already.
	errItemExists = errors.New("stock: an item of that name is there already")
	// errNoItem: no item has that id.
	errNoItem = errors.New("stock: no such item")
)

// maxCategory is how long a category may be, in characters.
const maxCategory = 60

// categoryColumn is the column a catalogue gets the first time a category
// is set on one of its items (docs/spec/chat-categories-and-variants.md).
var categoryColumn = datatables.Column{Name: "category", Title: "Category", Type: "text"}

// optionsColumn holds a product's groups of choices (a size, extras that
// take several or none; shopping plan P7), as the shop reads them.
var optionsColumn = datatables.Column{Name: "options", Title: "Options", Type: "json"}

// errNoCategoryColumn: the catalogue is a table Taskiem may not change, so
// it cannot add the column itself; errCategoryColumnLimit: the table has as
// many columns as the plan allows.
var (
	errNoCategoryColumn    = errors.New("stock: add a category column to use categories")
	errCategoryColumnLimit = errors.New("stock: no room for a category column")
	errNoOptionsColumn     = errors.New("stock: add an options column to give products choices")
	errOptionsColumnLimit  = errors.New("stock: no room for an options column")
	errOptionsColumnType   = errors.New("stock: the options column is not json or text")
)

// stockOptions makes the catalogue hold products' choices, once, as
// stockCategories does categories: a column named options (json, or text
// as some tables have it) is taken, else a json one is added.
func (s *Server) stockOptions(ctx context.Context, tenant uuid.UUID, actor string, audit stockAudit, sh stockShop) (stockShop, error) {
	if err := sh.products(); err != nil {
		return sh, err
	}
	if sh.cols().Options != "" {
		return sh, nil
	}
	t := sh.table
	m := sh.cols()
	for _, c := range t.Columns {
		if c.Name != optionsColumn.Name {
			continue
		}
		// A column of that name that holds something else (a number, a
		// yes or no): never a second one beside it.
		if c.Type != "json" && c.Type != "text" {
			return sh, errOptionsColumnType
		}
		m.Options = c.Name
	}
	if m.Options == "" {
		if datatables.Writable(t) != nil {
			return sh, errNoOptionsColumn
		}
		lim, err := s.Store.LimitsFor(ctx, tenant)
		if err != nil {
			return sh, err
		}
		if lim.MaxDataTableColumns > 0 && len(t.Columns) >= lim.MaxDataTableColumns {
			return sh, errOptionsColumnLimit
		}
		if err := s.addOwnColumn(ctx, tenant, actor, audit, &t, optionsColumn); err != nil {
			// Two first saves at once: the other one added it. Read again
			// and take it; anything else is the error it was.
			again, aerr := s.stockShopOf(ctx, tenant)
			if aerr != nil || !hasColumn(again.table, optionsColumn.Name, "json", "text") {
				return sh, err
			}
			t = again.table
		}
		m.Options = optionsColumn.Name
	}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := m.Check(tableColumns(t)); err != nil {
			return err
		}
		_, err := storefront.Save(ctx, tx, tenant, sh.sf.Slug, sh.sf.Draft, &t.ID, m, actor)
		return err
	}); err != nil {
		return sh, err
	}
	return s.stockShopOf(ctx, tenant)
}

// hasColumn reports whether a table has a column of that name, of one of
// those types.
func hasColumn(t datatables.Table, name string, types ...string) bool {
	for _, c := range t.Columns {
		if c.Name == name && slices.Contains(types, c.Type) {
			return true
		}
	}
	return false
}

// stockCategories makes the catalogue hold categories, once: a text column
// named category is mapped if the table has one, else added (the plan's
// column limit allowing). The shop is answered as it now is.
func (s *Server) stockCategories(ctx context.Context, tenant uuid.UUID, actor string, audit stockAudit, sh stockShop) (stockShop, error) {
	if err := sh.products(); err != nil {
		return sh, err
	}
	if sh.cols().Category != "" {
		return sh, nil
	}
	t := sh.table
	m := sh.cols()
	for _, c := range t.Columns {
		if c.Name == categoryColumn.Name && c.Type == "text" {
			m.Category = c.Name
		}
	}
	if m.Category == "" {
		if datatables.Writable(t) != nil {
			return sh, errNoCategoryColumn
		}
		lim, err := s.Store.LimitsFor(ctx, tenant)
		if err != nil {
			return sh, err
		}
		if lim.MaxDataTableColumns > 0 && len(t.Columns) >= lim.MaxDataTableColumns {
			return sh, errCategoryColumnLimit
		}
		if err := s.addOwnColumn(ctx, tenant, actor, audit, &t, categoryColumn); err != nil {
			// Two first categories at once: the other one added it.
			again, aerr := s.stockShopOf(ctx, tenant)
			if aerr != nil || !hasColumn(again.table, categoryColumn.Name, "text") {
				return sh, err
			}
			t = again.table
		}
		m.Category = categoryColumn.Name
	}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := m.Check(tableColumns(t)); err != nil {
			return err
		}
		_, err := storefront.Save(ctx, tx, tenant, sh.sf.Slug, sh.sf.Draft, &t.ID, m, actor)
		return err
	}); err != nil {
		return sh, err
	}
	return s.stockShopOf(ctx, tenant)
}

// checkCategory trims a category and checks its length.
func checkCategory(c string) (string, error) {
	c = strings.Join(strings.Fields(c), " ")
	if len([]rune(c)) > maxCategory {
		return c, fmt.Errorf("%w: a category is up to %d characters", errBadRequest, maxCategory)
	}
	return c, nil
}

// stockShop is a business's catalogue: its storefront (a draft, when the
// shop has no page) and the table.
type stockShop struct {
	sf    storefront.Storefront
	table datatables.Table
}

func (sh stockShop) cols() storefront.Columns { return sh.sf.CatalogueColumns }

// products is errStockOff for a business keeping stock items with no
// catalogue table (materials only, what a business buys §4.5: the
// tailor): what needs products (adding one, its cells, sizes, categories,
// what counts it) is off; its stock items are counted all the same.
func (sh stockShop) products() error {
	if sh.noCatalogue() {
		return errStockOff
	}
	return nil
}

// noCatalogue: the business keeps stock items with no catalogue table.
func (sh stockShop) noCatalogue() bool { return sh.table.ID == uuid.Nil }

// stockShopOf is the business's catalogue, or errStockOff. A business
// with stock items and no catalogue table keeps stock of them alone: a
// shop with no products (stockShop.products).
func (s *Server) stockShopOf(ctx context.Context, tenant uuid.UUID) (stockShop, error) {
	var sh stockShop
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		if sh.sf, err = storefront.Get(ctx, tx, tenant); err != nil {
			return err
		}
		if sh.sf.CatalogueTable == nil {
			return errStockOff
		}
		sh.table, err = datatables.GetTable(ctx, tx, *sh.sf.CatalogueTable)
		return err
	})
	if errors.Is(err, storefront.ErrNotFound) || errors.Is(err, datatables.ErrNotFound) {
		err = errStockOff
	}
	if errors.Is(err, errStockOff) {
		sh.table = datatables.Table{}
		var has bool
		if qerr := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM stock_items WHERE tenant_id = $1)`, tenant).Scan(&has)
		}); qerr != nil {
			return sh, qerr
		}
		if has {
			return sh, nil
		}
	}
	return sh, err
}

// stockCatalogueRows reads the catalogue's rows whole; none for a shop with no
// products.
func (s *Server) stockCatalogueRows(ctx context.Context, tenant uuid.UUID, sh stockShop) ([]map[string]any, error) {
	if sh.noCatalogue() {
		return nil, nil
	}
	return s.readAllRows(ctx, tenant, sh.table, storefront.MaxItems+1)
}

// stockItems reads the business's items: the catalogue table's products,
// each with the stock item it is counted by, and the materials.
func (s *Server) stockItems(ctx context.Context, tenant uuid.UUID) (stockShop, []stock.Item, error) {
	sh, err := s.stockShopOf(ctx, tenant)
	if err != nil {
		return sh, nil, err
	}
	rows, err := s.stockCatalogueRows(ctx, tenant, sh)
	if err != nil {
		return sh, nil, err
	}
	var items []stock.Item
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		items, err = stock.ItemsTx(ctx, tx, tenant, rows, sh.cols())
		return err
	})
	return sh, items, err
}

// stockItem reads one item by its id: a product's row id, or a stock
// item's (a material; the product it counts, for one that counts one).
func (s *Server) stockItem(ctx context.Context, tenant uuid.UUID, sh stockShop, id string) (stock.Item, error) {
	row := id
	if sid, err := uuid.Parse(id); err == nil {
		var x stock.StockItem
		var product string
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			var err error
			if x, err = stock.StockItemTx(ctx, tx, tenant, sid); err != nil {
				return err
			}
			err = tx.QueryRow(ctx, `SELECT product_id FROM product_stock WHERE tenant_id = $1 AND stock_item_id = $2 ORDER BY created_at LIMIT 1`, tenant, sid).Scan(&product)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		}); errors.Is(err, stock.ErrNoItem) {
			return stock.Item{}, errNoItem
		} else if err != nil {
			return stock.Item{}, err
		}
		// With no catalogue, a stock item is listed on its own, as
		// stock.Items lists it.
		if product == "" || sh.noCatalogue() {
			return stock.FromStockItem(x), nil
		}
		row = product
	}
	if sh.noCatalogue() {
		return stock.Item{}, errNoItem
	}
	tr, err := s.tableRowsFor(ctx, tenant, sh.table, storefrontPurpose)
	if err != nil {
		return stock.Item{}, err
	}
	page, err := tr.call(ctx, s, "read_rows", map[string]any{"table": sh.table.Name, "limit": 1,
		"filters": []any{map[string]any{"column": "id", "op": "eq", "value": row}}}, "")
	if err != nil {
		return stock.Item{}, err
	}
	var rows []map[string]any
	for _, r := range rowsOf(page) {
		if m, ok := r.(map[string]any); ok {
			rows = append(rows, m)
		}
	}
	var items []stock.Item
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		items, err = stock.ItemsTx(ctx, tx, tenant, rows, sh.cols())
		return err
	}); err != nil {
		return stock.Item{}, err
	}
	for _, it := range items {
		if it.ID == row {
			return it, nil
		}
	}
	return stock.Item{}, errNoItem
}

// stockAudit records what a person did, in the transaction given.
type stockAudit func(tx pgx.Tx, action, target string, detail map[string]any) error

// stockSetup readies a business to keep stock (Keep my stock): a draft
// storefront under the business's name when there is none, and a
// products table when there is no catalogue. Counts are kept on stock
// items, so an existing catalogue needs nothing more.
func (s *Server) stockSetup(ctx context.Context, tenant uuid.UUID, actor string, audit stockAudit) (stockShop, error) {
	inTx := func(fn func(pgx.Tx) error) error { return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, fn) }
	var sf storefront.Storefront
	var business string
	err := inTx(func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&business); err != nil {
			return err
		}
		var err error
		sf, err = storefront.Get(ctx, tx, tenant)
		if errors.Is(err, storefront.ErrNotFound) {
			if sf, err = saveBareDraft(ctx, tx, tenant, storefront.Card{Name: business}, nil, storefront.Columns{}, actor); err != nil {
				return err
			}
			return audit(tx, "storefront.save", sf.Slug, map[string]any{"for": "stock"})
		}
		return err
	})
	if err != nil {
		return stockShop{}, err
	}
	if sf.CatalogueTable != nil {
		return s.stockShopOf(ctx, tenant)
	}
	t := datatables.Table{Name: "products", Title: "Products", Description: "The shop's products", Columns: productColumns}
	if err := s.makeOwnTable(ctx, tenant, actor, audit, &t, "products", "shop_products", "products_2", "products_3"); err != nil {
		return stockShop{}, err
	}
	m := productMapping
	if err := inTx(func(tx pgx.Tx) error {
		if err := m.Check(tableColumns(t)); err != nil {
			return err
		}
		var err error
		if sf, err = storefront.Save(ctx, tx, tenant, sf.Slug, sf.Draft, &t.ID, m, actor); err != nil {
			return err
		}
		return audit(tx, "stock.setup", t.Name, map[string]any{"table_id": t.ID, "made": true})
	}); err != nil {
		return stockShop{}, err
	}
	if err := s.SyncStorefront(ctx, tenant); err != nil {
		s.Logger.Warn("stock: refreshing the catalogue", "tenant", tenant, "err", err)
	}
	return s.stockShopOf(ctx, tenant)
}

// saveBareDraft saves a storefront draft at the first free address its
// name gives (a taken one tried inside a savepoint, so the next can be
// tried in the same transaction).
func saveBareDraft(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, card storefront.Card, table *uuid.UUID, cols storefront.Columns, actor string) (storefront.Storefront, error) {
	for _, slug := range storefront.SlugCandidates(card.Name, card.Area) {
		if _, err := storefront.CheckSlug(slug); err != nil {
			continue
		}
		sp, err := tx.Begin(ctx)
		if err != nil {
			return storefront.Storefront{}, err
		}
		sf, err := storefront.Save(ctx, sp, tenant, slug, card, table, cols, actor)
		if errors.Is(err, storefront.ErrSlugTaken) {
			_ = sp.Rollback(ctx)
			continue
		}
		if err != nil {
			_ = sp.Rollback(ctx)
			return storefront.Storefront{}, err
		}
		return sf, sp.Commit(ctx)
	}
	return storefront.Storefront{}, fmt.Errorf("%w: no free address for %q", storefront.ErrSlugTaken, card.Name)
}

// addOwnColumn adds a column to one of the business's own tables, as the
// API's addTableColumn does: in Xenibase, then the record.
func (s *Server) addOwnColumn(ctx context.Context, tenant uuid.UUID, actor string, audit stockAudit, t *datatables.Table, c datatables.Column) error {
	svc, err := s.tables()
	if err != nil {
		return err
	}
	if err := datatables.CheckColumn(&c); err != nil {
		return err
	}
	if err := svc.Apply(ctx, tenant, actor, datatables.AddColumnChange(t.Name, c)); err != nil {
		return err
	}
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := datatables.InsertColumn(ctx, tx, tenant, t.ID, c); err != nil {
			return err
		}
		if err := audit(tx, "table.column.add", t.Name+"."+c.Name, map[string]any{"table_id": t.ID, "type": c.Type, "for": "stock"}); err != nil {
			return err
		}
		var err error
		*t, err = datatables.GetTable(ctx, tx, t.ID)
		return err
	})
}

// stockMove records a movement, its count and its audit entry, in one
// transaction.
func (s *Server) stockMove(ctx context.Context, tenant uuid.UUID, mv stock.Move, audit stockAudit) (stock.Movement, error) {
	var m stock.Movement
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		if m, err = stock.RecordTx(ctx, tx, tenant, mv); err != nil {
			return err
		}
		detail := map[string]any{"item_id": mv.ItemID, "stock_item_id": m.ItemID, "reason": mv.Reason, "movement_id": m.ID}
		if mv.Delta != nil {
			detail["change"] = *mv.Delta
		}
		if mv.SetTo != nil {
			detail["count"] = *mv.SetTo
		}
		return audit(tx, "stock.move", mv.Item, detail)
	})
	return m, err
}

// supplierOfTx is the current supplier of a name, for a stock item's
// usual supplier: nil for "" (none). A name that is none of the business's
// suppliers is refused: they are added first, with how to reach them.
func supplierOfTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, name string) (*uuid.UUID, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil
	}
	var id uuid.UUID
	err := tx.QueryRow(ctx, `SELECT id FROM suppliers WHERE tenant_id = $1 AND retired_at IS NULL AND lower(name) = lower($2)`, tenant, name).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("%w: %s is not one of your suppliers yet: add them on the Suppliers page first", errBadRequest, name)
	}
	return &id, err
}

// stockDetails is what to change of an item's stock item: its unit, cost,
// levels and supplier (by name: "" for none). nil leaves each as it is.
type stockDetails struct {
	Unit     *string
	CostKobo *int64
	Reorder  *int64
	Target   *int64
	Supplier *string
	// Name and Category, for a material (a product's are its catalogue
	// row's), or to follow a product renamed.
	Name     *string
	Category *string
	// Clear names what it has none of now: cost_kobo, reorder_level,
	// target_level.
	Clear []string
}

// stockClears are the details Clear may name.
var stockClears = []string{"cost_kobo", "reorder_level", "target_level"}

// maxStockLevel is the most a stock item's cost or level may be (the
// table's bound).
const maxStockLevel = 1_000_000_000_000

func (d stockDetails) any() bool {
	return d.Unit != nil || d.CostKobo != nil || d.Reorder != nil || d.Target != nil || d.Supplier != nil || d.Name != nil || d.Category != nil || len(d.Clear) > 0
}

// stockSetDetailsTx changes an item's stock item, in tx: a product not
// counted yet starts being counted by one of its name.
func stockSetDetailsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, it stock.Item, d stockDetails, actor string) (uuid.UUID, error) {
	var sid uuid.UUID
	if it.StockItemID != "" {
		sid = uuid.MustParse(it.StockItemID)
	} else {
		var err error
		if sid, err = stock.StartCountingTx(ctx, tx, tenant, it.ID, it.Name, "", actor); err != nil {
			return sid, err
		}
	}
	set := stock.ItemSet{Name: d.Name, Unit: d.Unit, Category: d.Category, CostKobo: d.CostKobo, Low: d.Reorder, Target: d.Target,
		ClearCost: slices.Contains(d.Clear, "cost_kobo"), ClearLow: slices.Contains(d.Clear, "reorder_level"), ClearTarget: slices.Contains(d.Clear, "target_level")}
	if d.Supplier != nil {
		id, err := supplierOfTx(ctx, tx, tenant, *d.Supplier)
		if err != nil {
			return sid, err
		}
		set.SupplierID, set.ClearSupplier = id, id == nil
	}
	_, err := stock.SetItemTx(ctx, tx, tenant, sid, set)
	return sid, err
}

// stockNew is an item to add: its name, how many there are, its unit,
// the price paid and sold at (kobo), its levels and supplier.
type stockNew struct {
	Name      string `json:"name"`
	Quantity  int64  `json:"quantity"`
	Unit      string `json:"unit"`
	CostKobo  *int64 `json:"cost_kobo"`
	PriceKobo *int64 `json:"price_kobo"`
	Reorder   *int64 `json:"reorder_level"`
	Target    *int64 `json:"target_level"`
	Supplier  string `json:"supplier"`
	Category  string `json:"category"`
	// Material: something counted and not sold (what-a-business-buys
	// §4.5, "Do you sell it?" No): a stock item with no product, nothing
	// added to the catalogue.
	Material bool `json:"material"`
	// GroupOf is, for a size's or colour's stock item, its product.
	GroupOf string `json:"-"`
	// NoStock: a product made to be sold in sizes and colours (make one
	// product) keeps no stock of its own: no stock item is made for it,
	// and it takes no quantity.
	NoStock bool `json:"-"`
}

func (in *stockNew) check() error {
	var err error
	if in.Category, err = checkCategory(in.Category); err != nil {
		return err
	}
	in.Name, in.Unit, in.Supplier = strings.TrimSpace(in.Name), strings.TrimSpace(in.Unit), strings.TrimSpace(in.Supplier)
	switch {
	case in.Name == "" || len([]rune(in.Name)) > 120:
		return fmt.Errorf("%w: an item's name is 1 to 120 characters", errBadRequest)
	case in.Quantity < 0 || in.Quantity > stock.MaxDelta:
		return fmt.Errorf("%w: the quantity is 0 to %d", errBadRequest, stock.MaxDelta)
	case len([]rune(in.Unit)) > 30 || len([]rune(in.Supplier)) > 120:
		return fmt.Errorf("%w: the unit is up to 30 characters, the supplier up to 120", errBadRequest)
	}
	if in.Material && in.PriceKobo != nil {
		return fmt.Errorf("%w: something not sold has no selling price", errBadRequest)
	}
	for _, v := range []*int64{in.CostKobo, in.PriceKobo, in.Reorder, in.Target} {
		if v != nil && (*v < 0 || *v > 1e12) {
			return fmt.Errorf("%w: prices and levels are 0 or more", errBadRequest)
		}
	}
	return nil
}

// stockAdd adds a product to the catalogue, counted by a stock item of
// its own at 0, then records its quantity as received, so the count is
// explained from the start. A product not priced for sale is not shown on
// the page until it is.
func (s *Server) stockAdd(ctx context.Context, tenant uuid.UUID, actor, key string, in stockNew, audit stockAudit) (stock.Item, stock.Movement, error) {
	sh, items, err := s.stockItems(ctx, tenant)
	if err != nil {
		return stock.Item{}, stock.Movement{}, err
	}
	products := 0
	for _, it := range items {
		if !it.Material {
			products++
		}
		if matchKey(it.Name) == matchKey(in.Name) && in.Material {
			// This key made it (a retry): the same answer.
			if out, mv, err := s.stockAddMaterial(ctx, tenant, actor, key, in, audit, true); !errors.Is(err, errItemExists) {
				return out, mv, err
			}
			return it, stock.Movement{}, fmt.Errorf("%w: %s", errItemExists, it.Name)
		}
		if matchKey(it.Name) == matchKey(in.Name) {
			// This key was adding it (a retry after a failure part way):
			// finish, rather than refuse the item it made.
			mine, err := s.stockAdding(ctx, tenant, key, in.Name)
			if err != nil {
				return it, stock.Movement{}, err
			}
			if !mine || it.Material {
				return it, stock.Movement{}, fmt.Errorf("%w: %s", errItemExists, it.Name)
			}
			return s.stockAdded(ctx, tenant, actor, key, in, sh, it.ID, audit)
		}
	}
	if in.Material {
		return s.stockAddMaterial(ctx, tenant, actor, key, in, audit, false)
	}
	if err := sh.products(); err != nil {
		return stock.Item{}, stock.Movement{}, err
	}
	if products >= storefront.MaxItems {
		return stock.Item{}, stock.Movement{}, fmt.Errorf("%w: the catalogue holds at most %d items", errConflict, storefront.MaxItems)
	}
	if in.Category != "" {
		if sh, err = s.stockCategories(ctx, tenant, actor, audit, sh); err != nil {
			return stock.Item{}, stock.Movement{}, err
		}
	}
	m := sh.cols()
	row := map[string]any{m.Name: in.Name}
	if in.Category != "" {
		row[m.Category] = in.Category
	}
	if m.Price != "" && in.PriceKobo != nil {
		row[m.Price] = priceCell(*in.PriceKobo, m)
	}
	if m.Available != "" {
		row[m.Available] = in.PriceKobo != nil
	}
	checked, err := datatables.CheckRow(sh.table.Columns, row, true, false)
	if err != nil {
		return stock.Item{}, stock.Movement{}, fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(err.Error(), "invalid: "))
	}
	// The supplier is one of the business's before the row is made.
	if in.Supplier != "" {
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			_, err := supplierOfTx(ctx, tx, tenant, in.Supplier)
			return err
		}); err != nil {
			return stock.Item{}, stock.Movement{}, err
		}
	}
	tr, err := s.tableRowsFor(ctx, tenant, sh.table, storefrontPurpose)
	if err != nil {
		return stock.Item{}, stock.Movement{}, err
	}
	// What this key is adding, before the row is: a retry finds it.
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return audit(tx, "stock.item_adding", sh.table.Name, map[string]any{"key": key, "name": matchKey(in.Name)})
	}); err != nil {
		return stock.Item{}, stock.Movement{}, err
	}
	out, err := tr.call(ctx, s, "insert_rows", map[string]any{"table": sh.table.Name, "rows": []any{checked}}, key+"-row")
	if err != nil {
		return stock.Item{}, stock.Movement{}, err
	}
	id := ""
	if rows := rowsOf(out); len(rows) > 0 {
		if r, ok := rows[0].(map[string]any); ok && r["id"] != nil {
			id = cell(r["id"])
		}
	}
	if id == "" {
		return stock.Item{}, stock.Movement{}, errors.New("stock: the table gave no id for the new item")
	}
	return s.stockAdded(ctx, tenant, actor, key, in, sh, id, audit)
}

// stockAddMaterial makes a material: a stock item no product is counted
// by, with its details and its quantity as received, in one transaction;
// the same key again answers the one it made (replay: only that, else
// errItemExists). Nothing reaches the
// catalogue.
func (s *Server) stockAddMaterial(ctx context.Context, tenant uuid.UUID, actor, key string, in stockNew, audit stockAudit, replay bool) (stock.Item, stock.Movement, error) {
	var x stock.StockItem
	var mv stock.Movement
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var made string
		err := tx.QueryRow(ctx, `SELECT detail->>'stock_item_id' FROM audit_log WHERE tenant_id = $1 AND action = 'stock.material_add' AND detail->>'key' = $2`,
			tenant, key).Scan(&made)
		switch {
		case err == nil:
			if x, err = stock.StockItemTx(ctx, tx, tenant, uuid.MustParse(made)); err != nil {
				return err
			}
		case errors.Is(err, pgx.ErrNoRows) && replay:
			return errItemExists
		case errors.Is(err, pgx.ErrNoRows):
			supplier, err := supplierOfTx(ctx, tx, tenant, in.Supplier)
			if err != nil {
				return err
			}
			if x, err = stock.CreateItemTx(ctx, tx, tenant, stock.NewItem{Name: in.Name, Unit: in.Unit, Category: in.Category, CostKobo: in.CostKobo,
				Low: in.Reorder, Target: in.Target, SupplierID: supplier, Actor: actor}); err != nil {
				return err
			}
			if err := audit(tx, "stock.material_add", x.Name, map[string]any{"key": key, "stock_item_id": x.ID}); err != nil {
				return err
			}
		default:
			return err
		}
		if in.Quantity <= 0 {
			return nil
		}
		q := in.Quantity
		mv, err = stock.RecordTx(ctx, tx, tenant, stock.Move{ItemID: x.ID.String(), Item: x.Name, Reason: stock.Received, Delta: &q, Actor: actor,
			Key: key + "-received", CostKobo: in.CostKobo})
		if err != nil {
			return err
		}
		x, err = stock.StockItemTx(ctx, tx, tenant, x.ID)
		return err
	})
	return stock.FromStockItem(x), mv, err
}

// stockAdding says key was adding an item named name (stockAdd's record
// before its row).
func (s *Server) stockAdding(ctx context.Context, tenant uuid.UUID, key, name string) (bool, error) {
	var mine bool
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM audit_log WHERE tenant_id = $1 AND action = 'stock.item_adding'
			AND detail->>'key' = $2 AND detail->>'name' = $3)`, tenant, key, matchKey(name)).Scan(&mine)
	})
	return mine, err
}

// stockAdded finishes adding product id, whose row is in the table: its
// audit entry, the stock item it is counted by with its details, and its
// quantity as received, in one transaction, once; then reads the item.
func (s *Server) stockAdded(ctx context.Context, tenant uuid.UUID, actor, key string, in stockNew, sh stockShop, id string, audit stockAudit) (stock.Item, stock.Movement, error) {
	var mv stock.Movement
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var done bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM audit_log WHERE tenant_id = $1 AND action = 'storefront.item_add'
			AND detail->>'key' = $2 AND detail->>'row_id' = $3)`, tenant, key, id).Scan(&done); err != nil {
			return err
		}
		if !done {
			if err := audit(tx, "storefront.item_add", sh.table.Name, map[string]any{"table_id": sh.table.ID, "row_id": id, "for": "stock", "key": key}); err != nil {
				return err
			}
			if in.NoStock {
				return nil
			}
			d := stockDetails{Unit: &in.Unit, CostKobo: in.CostKobo, Reorder: in.Reorder, Target: in.Target, Supplier: &in.Supplier}
			sid, err := stockSetDetailsTx(ctx, tx, tenant, stock.Item{ID: id, Name: in.Name}, d, actor)
			if err != nil {
				return err
			}
			if in.GroupOf != "" {
				if _, err := tx.Exec(ctx, `UPDATE stock_items SET group_of = $3 WHERE tenant_id = $1 AND id = $2`, tenant, sid, in.GroupOf); err != nil {
					return err
				}
			}
		}
		if in.Quantity <= 0 || in.NoStock {
			return nil
		}
		q := in.Quantity
		var err error
		if mv, err = stock.RecordTx(ctx, tx, tenant, stock.Move{ItemID: id, Item: in.Name, Reason: stock.Received, Delta: &q, Actor: actor,
			Key: key + "-received", CostKobo: in.CostKobo}); err != nil || done {
			return err
		}
		return audit(tx, "stock.move", in.Name, map[string]any{"item_id": id, "reason": stock.Received, "movement_id": mv.ID, "change": q})
	}); err != nil {
		return stock.Item{}, mv, err
	}
	if err := s.SyncStorefront(ctx, tenant); err != nil {
		s.Logger.Warn("stock: refreshing the catalogue", "tenant", tenant, "err", err)
	}
	it, err := s.stockItem(ctx, tenant, sh, id)
	return it, mv, err
}

// stockSetCells writes a product's columns of the catalogue (its name,
// price, whether it is shown, its category, its sizes).
func (s *Server) stockSetCells(ctx context.Context, tenant uuid.UUID, sh stockShop, id, key string, set map[string]any) error {
	if len(set) == 0 {
		return nil
	}
	if err := sh.products(); err != nil {
		return err
	}
	checked, err := datatables.CheckRow(sh.table.Columns, set, false, false)
	if err != nil {
		return fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(err.Error(), "invalid: "))
	}
	rowID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return errNoItem
	}
	tr, err := s.tableRowsFor(ctx, tenant, sh.table, storefrontPurpose)
	if err != nil {
		return err
	}
	out, err := tr.call(ctx, s, "update_rows", map[string]any{"table": sh.table.Name, "key": rowID, "set": checked, "max_affected": 1}, key)
	if err != nil {
		return err
	}
	if len(rowsOf(out)) == 0 && countValue(out["affected"]) == 0 {
		return errNoItem
	}
	return nil
}

// --- the HTTP door ---

type stockItemView struct {
	stock.Item
	Low     bool  `json:"low"`
	Suggest int64 `json:"suggest,omitempty"`
	// Photo is, on a size or colour, its own photo (a colour's), read
	// from the table, so the owner sees it on a product not on the page.
	Photo storefront.Image `json:"photo,omitempty"`
	// CountedAt and CountedBy are when its stock was last counted or
	// corrected by hand (a count or an adjustment), and by whom, by name.
	CountedAt *time.Time `json:"counted_at,omitempty"`
	CountedBy string     `json:"counted_by,omitempty"`
}

type stockCounted struct {
	at time.Time
	by string
}

// lastCounted reads, for each stock item, its last count or correction by
// hand; each person's name is looked up once.
func lastCounted(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (map[string]stockCounted, error) {
	rows, err := tx.Query(ctx, `SELECT DISTINCT ON (stock_item_id) stock_item_id::text, created_at, actor
		FROM stock_movements WHERE tenant_id = $1 AND reason IN ('count', 'adjustment')
		ORDER BY stock_item_id, created_at DESC`, tenant)
	if err != nil {
		return nil, err
	}
	type row struct {
		id, actor string
		at        time.Time
	}
	var list []row
	for rows.Next() {
		var x row
		if err := rows.Scan(&x.id, &x.at, &x.actor); err != nil {
			rows.Close()
			return nil, err
		}
		list = append(list, x)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	names := map[string]string{}
	out := make(map[string]stockCounted, len(list))
	for _, x := range list {
		n, ok := names[x.actor]
		if !ok {
			n = matching.ActorName(ctx, tx, tenant, x.actor)
			names[x.actor] = n
		}
		out[x.id] = stockCounted{at: x.at, by: n}
	}
	return out, nil
}

// getStock is GET /v1/stock: whether the business keeps stock (has a
// catalogue), and its items with their stock (products and materials),
// with how many are low and what the stock is worth at cost.
func (s *Server) getStock(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	sh, items, err := s.stockItems(r.Context(), p.TenantID)
	if errors.Is(err, errStockOff) {
		out := map[string]any{"keeps_stock": false, "catalogue": nil, "items": []any{}}
		if sh.table.Name != "" {
			out["catalogue"] = sh.table.Name
		}
		writeJSON(w, http.StatusOK, out)
		return
	}
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	photos := map[string]storefront.Image{}
	var counted map[string]stockCounted
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if counted, err = lastCounted(r.Context(), tx, p.TenantID); err != nil {
			return err
		}
		for _, it := range items {
			if it.VariantOf == "" || it.PhotoID == "" {
				continue
			}
			img, err := storefront.MediaImage(r.Context(), tx, p.TenantID, it.PhotoID)
			if errors.Is(err, storefront.ErrInvalid) {
				continue
			}
			if err != nil {
				return err
			}
			photos[it.ID] = img
		}
		return nil
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	views := make([]stockItemView, len(items))
	low := 0
	for i, it := range items {
		views[i] = stockItemView{Item: it, Low: it.Low(), Suggest: it.Suggest(), Photo: photos[it.ID]}
		if c, ok := counted[it.StockItemID]; ok && it.StockItemID != "" {
			at := c.at
			views[i].CountedAt, views[i].CountedBy = &at, c.by
		}
		if it.Low() {
			low++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"keeps_stock": true, "catalogue": sh.table.Name, "columns": sh.cols(), "items": views,
		"low": low, "value_kobo": stock.ValueKobo(items), "published": sh.sf.PublishedVersion > 0})
}

// listStockMovements is GET /v1/stock/movements?item=&reason=&since=&until=&limit=.
func (s *Server) listStockMovements(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := stock.Filter{ItemID: q.Get("item"), Reason: q.Get("reason")}
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 500 {
			writeErr(w, http.StatusBadRequest, "limit is 1 to 500")
			return
		}
		f.Limit = n
	}
	for _, x := range []struct {
		name string
		to   **time.Time
	}{{"since", &f.Since}, {"until", &f.Until}} {
		if v := q.Get(x.name); v != "" {
			t, err := time.Parse(time.RFC3339, v)
			if err != nil {
				writeErr(w, http.StatusBadRequest, x.name+" is a time like 2026-10-29T00:00:00Z")
				return
			}
			*x.to = &t
		}
	}
	if f.Reason != "" && !validReason(f.Reason) {
		writeErr(w, http.StatusBadRequest, "reason is order, sale, received, adjustment, count or moved")
		return
	}
	var list []stock.Movement
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		tenant := principalFrom(r.Context()).TenantID
		if list, err = stock.ListTx(r.Context(), tx, tenant, f); err != nil {
			return err
		}
		names := map[string]string{} // each person looked up once
		for i, m := range list {
			if _, ok := names[m.Actor]; !ok {
				names[m.Actor] = matching.ActorName(r.Context(), tx, tenant, m.Actor)
			}
			list[i].ByName = names[m.Actor]
		}
		return nil
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if list == nil {
		list = []stock.Movement{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"movements": list})
}

func validReason(r string) bool {
	switch r {
	case stock.Order, stock.Sale, stock.Received, stock.Adjustment, stock.Count, stock.Moved:
		return true
	}
	return false
}

// setupStock is POST /v1/stock/setup: Keep my stock.
func (s *Server) setupStock(w http.ResponseWriter, r *http.Request) {
	if !s.Stock.Ready() {
		writeErr(w, http.StatusServiceUnavailable, "stock is not available on this platform")
		return
	}
	p := principalFrom(r.Context())
	sh, err := s.stockSetup(r.Context(), p.TenantID, p.Actor(), func(tx pgx.Tx, action, target string, detail map[string]any) error {
		return auditTx(r, tx, action, target, detail)
	})
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"keeps_stock": true, "catalogue": sh.table.Name, "columns": sh.cols()})
}

// addStockItem is POST /v1/stock/items, with an Idempotency-Key: an item
// and how many there are.
func (s *Server) addStockItem(w http.ResponseWriter, r *http.Request) {
	if !s.Stock.Ready() {
		writeErr(w, http.StatusServiceUnavailable, "stock is not available on this platform")
		return
	}
	key, err := requiredKey(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in stockNew
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := in.check(); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	// What it sells for is for who manages the storefront, as changing it
	// is (editStockItem): with a price it would be on the page at once.
	if in.PriceKobo != nil && !p.Can(PermStorefrontManage) {
		s.fail(w, r, errPricesNotYours)
		return
	}
	it, mv, err := s.stockAdd(r.Context(), p.TenantID, p.Actor(), "api-"+key, in, func(tx pgx.Tx, action, target string, detail map[string]any) error {
		return auditTx(r, tx, action, target, detail)
	})
	if errors.Is(err, errItemExists) {
		writeJSON(w, http.StatusConflict, map[string]any{"error": "an item named " + it.Name + " is there already: record goods received on it instead",
			"code": "item_exists", "item_id": it.ID})
		return
	}
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	out := map[string]any{"item": it}
	if mv.ID != uuid.Nil {
		out["movement"] = mv
	}
	line := "New product: " + it.Name
	if it.Material {
		line = "Now counting: " + it.Name
	}
	if it.PriceKobo != nil {
		line += ", " + naira(*it.PriceKobo)
		if it.Unit != "" {
			line += " a " + it.Unit
		}
	}
	s.diaryChange(r.Context(), principalFrom(r.Context()), line)
	writeJSON(w, http.StatusCreated, out)
}

// patchStockItem is PATCH /v1/stock/items/{id}: an item's name, prices,
// unit, levels, supplier, barcode, or whether it is shown. Its stock
// changes by movements only.
func (s *Server) patchStockItem(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name      *string `json:"name"`
		Unit      *string `json:"unit"`
		CostKobo  *int64  `json:"cost_kobo"`
		PriceKobo *int64  `json:"price_kobo"`
		Reorder   *int64  `json:"reorder_level"`
		Target    *int64  `json:"target_level"`
		Supplier  *string `json:"supplier"`
		// Category is the kind of thing it is ("Sneakers"; "" for none):
		// the catalogue gets a category column the first time one is set.
		Category *string `json:"category"`
		// Available shows or hides it on the storefront and the price
		// lists it is on (chat tools' product form).
		Available *bool `json:"available"`
		// Code is its stock item's barcode, for Scan to count (device
		// fields D2); "" clears it.
		Code *string `json:"code"`
		// Options are its groups of choices (shopping plan P7), each
		// choice's price in kobo; [] clears them. The catalogue gets an
		// options column the first time any are set.
		Options *[]storefront.ItemOption `json:"options"`
		// Clear names the numbers it has none of now (cost_kobo,
		// reorder_level, target_level): one left out is as it is.
		Clear []string `json:"clear"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	for _, c := range in.Clear {
		if !slices.Contains(stockClears, c) {
			s.fail(w, r, fmt.Errorf("%w: %q cannot be cleared", errBadRequest, c))
			return
		}
	}
	key := ""
	if strings.TrimSpace(r.Header.Get("Idempotency-Key")) != "" {
		k, err := idempotencyKey(r)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		key = "api-" + k
	}
	p := principalFrom(r.Context())
	sh, err := s.stockShopOf(r.Context(), p.TenantID)
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	id := chi.URLParam(r, "id")
	// What it was: for which record each change goes to, and the diary
	// line (chat_changes.go).
	before, err := s.stockItem(r.Context(), p.TenantID, sh, id)
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	id = before.ID
	if before.Material && (in.PriceKobo != nil || in.Available != nil) {
		s.fail(w, r, fmt.Errorf("%w: %s is not sold, so it has no price and is not on your storefront", errBadRequest, before.Name))
		return
	}
	// A name another item has is refused, as adding one is: two of one name
	// cannot be told apart in chat or on a count.
	if in.Name != nil && !strings.EqualFold(strings.TrimSpace(*in.Name), before.Name) {
		_, items, err := s.stockItems(r.Context(), p.TenantID)
		if err != nil {
			s.stockFail(w, r, err)
			return
		}
		for _, it := range items {
			if it.ID != before.ID && !it.Retired() && strings.EqualFold(it.Name, strings.TrimSpace(*in.Name)) {
				writeJSON(w, http.StatusConflict, map[string]any{"error": "Another item is named " + it.Name + " already. Give this one a different name.",
					"code": "item_exists", "item_id": it.ID})
				return
			}
		}
	}
	// Its barcode is its stock item's: checked here, set first below.
	var codeItem uuid.UUID
	if in.Code != nil {
		c := strings.TrimSpace(*in.Code)
		if c != "" {
			if why := wd.ScanTextProblem(c); why != "" {
				s.fail(w, r, fmt.Errorf("%w: %s", errBadRequest, why))
				return
			}
			if strings.ContainsRune(c, '\t') || len([]rune(c)) > stock.MaxCode {
				s.fail(w, r, fmt.Errorf("%w: a barcode is at most %d characters, on one line", errBadRequest, stock.MaxCode))
				return
			}
		}
		in.Code = &c
		sid := before.StockItemID
		if before.Material {
			sid = before.ID
		}
		switch {
		case before.HasSizes():
			s.fail(w, r, fmt.Errorf("%w: %s is counted by its sizes and colours: give each of them its barcode", errBadRequest, before.Name))
			return
		case sid == "":
			s.fail(w, r, fmt.Errorf("%w: %s is not counted, so it has no barcode to scan", errBadRequest, before.Name))
			return
		}
		codeItem = uuid.MustParse(sid)
	}
	if in.Category != nil {
		c, err := checkCategory(*in.Category)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		in.Category = &c
		if before.Material {
			// A material's category is its stock item's.
		} else if c != "" {
			audit := func(tx pgx.Tx, action, target string, detail map[string]any) error {
				return auditTx(r, tx, action, target, detail)
			}
			if sh, err = s.stockCategories(r.Context(), p.TenantID, p.Actor(), audit, sh); err != nil {
				s.stockFail(w, r, err)
				return
			}
		} else if sh.cols().Category == "" {
			in.Category = nil // none to clear
		}
	}
	var optionsCell []any
	if in.Options != nil {
		switch {
		case before.Material:
			s.fail(w, r, fmt.Errorf("%w: something not sold has no choices", errBadRequest))
			return
		case before.VariantOf != "":
			// A size or colour takes its product's choices (the shop asks
			// them of every size): set them on the product.
			s.fail(w, r, fmt.Errorf("%w: a size or colour has its product's choices: change them on the product", errBadRequest))
			return
		}
		cell, err := storefront.OptionsCell(*in.Options)
		if err != nil {
			s.fail(w, r, fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(err.Error(), "storefront: invalid: ")))
			return
		}
		optionsCell = cell
		if len(cell) == 0 && sh.cols().Options == "" {
			in.Options = nil // none to clear
		}
	}
	// What it sells for, and whether it shows, are for who manages the
	// storefront, as in chat: staff who count stock change the rest.
	if !p.Can(PermStorefrontManage) && (in.PriceKobo != nil && (before.PriceKobo == nil || *before.PriceKobo != *in.PriceKobo) ||
		in.Available != nil && *in.Available != before.Available || in.Options != nil) {
		s.fail(w, r, errPricesNotYours)
		return
	}
	// Added with no price, it was not shown: with one it is, as adding it
	// said ("It shows on your page once it has a price").
	if firstPrice(before.PriceKobo, in.PriceKobo) && !before.Available && in.Available == nil && sh.cols().Available != "" {
		on := true
		in.Available = &on
	}
	m := sh.cols()
	// A product's own columns go to its catalogue row; what is counted
	// (unit, cost, levels, supplier), and a material's name and category,
	// to its stock item.
	set := map[string]any{}
	var d stockDetails
	put := func(col, what string, v any) error {
		if col == "" {
			return fmt.Errorf("%w: the catalogue has no %s column", errConflict, what)
		}
		set[col] = v
		return nil
	}
	var perr error
	for _, f := range []func() error{
		func() error {
			if in.Name == nil {
				return nil
			}
			n := strings.TrimSpace(*in.Name)
			if n == "" || len([]rune(n)) > 120 {
				return fmt.Errorf("%w: an item's name is 1 to 120 characters", errBadRequest)
			}
			if before.StockItemID != "" {
				d.Name = &n // its stock item follows its name
			}
			if before.Material {
				return nil
			}
			return put(m.Name, "name", n)
		},
		func() error {
			if in.Unit == nil {
				return nil
			}
			u := strings.TrimSpace(*in.Unit)
			if len([]rune(u)) > 30 {
				return fmt.Errorf("%w: the unit is up to 30 characters", errBadRequest)
			}
			d.Unit = &u
			return nil
		},
		func() error {
			if in.Supplier != nil {
				v := strings.TrimSpace(*in.Supplier)
				d.Supplier = &v
			}
			return nil
		},
		func() error {
			d.CostKobo, d.Reorder, d.Target, d.Clear = in.CostKobo, in.Reorder, in.Target, in.Clear
			return nil
		},
		func() error {
			if in.PriceKobo == nil {
				return nil
			}
			return put(m.Price, "price", priceCell(*in.PriceKobo, m))
		},
		func() error {
			if in.Available == nil {
				return nil
			}
			return put(m.Available, "available", *in.Available)
		},
		func() error {
			if in.Category == nil {
				return nil
			}
			if before.Material {
				d.Category = in.Category
				return nil
			}
			return put(m.Category, "category", *in.Category)
		},
	} {
		if perr = f(); perr != nil {
			break
		}
	}
	for _, v := range []*int64{in.CostKobo, in.PriceKobo, in.Reorder, in.Target} {
		if v != nil && *v < 0 {
			perr = fmt.Errorf("%w: prices and levels are 0 or more", errBadRequest)
		}
	}
	for _, v := range []*int64{in.CostKobo, in.Reorder, in.Target} {
		if v != nil && *v > maxStockLevel {
			perr = fmt.Errorf("%w: a cost or level is at most %d", errBadRequest, int64(maxStockLevel))
		}
	}
	if perr != nil {
		s.fail(w, r, perr)
		return
	}
	// Its choices, once everything else is known to be right: the column
	// is added only then (the first time), never for a change refused.
	if in.Options != nil {
		if len(optionsCell) > 0 {
			audit := func(tx pgx.Tx, action, target string, detail map[string]any) error {
				return auditTx(r, tx, action, target, detail)
			}
			var err error
			if sh, err = s.stockOptions(r.Context(), p.TenantID, p.Actor(), audit, sh); err != nil {
				s.stockFail(w, r, err)
				return
			}
		}
		col := sh.cols().Options
		v, err := optionsValue(sh.table, col, optionsCell)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		set[col] = v
	}
	// What its own stock item gets (pd): a product in sizes and colours
	// keeps no stock of its own, so its unit, cost, levels and supplier go
	// to its sizes' stock items (sizesFollow below), never to one made for
	// it.
	pd := d
	if before.HasSizes() {
		pd = stockDetails{Name: d.Name}
		if before.StockItemID == "" {
			// One made in sizes (make one product) has none to rename,
			// and renaming it makes none.
			pd = stockDetails{}
		}
	}
	// Everything that can be refused is checked before anything is
	// written: the cells as the table takes them, the supplier.
	if !before.Material && len(set) > 0 {
		if _, err := datatables.CheckRow(sh.table.Columns, set, false, false); err != nil {
			s.fail(w, r, fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(err.Error(), "invalid: ")))
			return
		}
	}
	if d.Supplier != nil {
		if err := s.tx(r, func(tx pgx.Tx) error {
			_, err := supplierOfTx(r.Context(), tx, p.TenantID, *d.Supplier)
			return err
		}); err != nil {
			s.stockFail(w, r, err)
			return
		}
	}
	// Its barcode, before anything else: a code another item has is
	// refused with nothing changed.
	if in.Code != nil && *in.Code != before.Code {
		var taken *stock.CodeTaken
		err := s.tx(r, func(tx pgx.Tx) error {
			x, err := stock.SetCodeTx(r.Context(), tx, p.TenantID, codeItem, *in.Code)
			if err != nil {
				return err
			}
			return auditTx(r, tx, "stock.item_change", before.Name, map[string]any{"stock_item_id": x.ID, "columns": []string{"code"}})
		})
		if errors.As(err, &taken) {
			out := map[string]any{"error": "That barcode is " + taken.Name + "’s already. Clear it there first, or scan another.", "code": "code_taken"}
			if taken.ID != uuid.Nil {
				out["stock_item_id"] = taken.ID
			}
			writeJSON(w, http.StatusConflict, out)
			return
		}
		if err != nil {
			s.stockFail(w, r, err)
			return
		}
	}
	// Its stock item first (where the database may still refuse, as at
	// too many stock items), then its catalogue row.
	if pd.any() {
		if err := s.tx(r, func(tx pgx.Tx) error {
			if !before.Material && before.StockItemID != "" && pd.Name != nil {
				// A stock item that counts other products too ("Coke"
				// counting "Coke bottle" and "Coke pack of 6") keeps its
				// name: the product's new name is its own. Its unit, cost,
				// levels and supplier are the stock item's (a product has
				// none of its own), and the Stock page changes them
				// through any product it is sold as.
				products, err := productstock.ProductsOfTx(r.Context(), tx, p.TenantID, uuid.MustParse(before.StockItemID))
				if err != nil {
					return err
				}
				if len(products) > 1 {
					pd.Name = nil
				}
			}
			if !pd.any() {
				return nil
			}
			sid, err := stockSetDetailsTx(r.Context(), tx, p.TenantID, before, pd, p.Actor())
			if err != nil {
				return err
			}
			return auditTx(r, tx, "stock.item_change", before.Name, map[string]any{"stock_item_id": sid})
		}); err != nil {
			s.stockFail(w, r, err)
			return
		}
	}
	if !before.Material && len(set) > 0 {
		if err := s.stockSetCells(r.Context(), p.TenantID, sh, id, key, set); err != nil {
			s.stockFail(w, r, err)
			return
		}
		cols := make([]string, 0, len(set))
		for c := range set {
			cols = append(cols, c)
		}
		if err := s.tx(r, func(tx pgx.Tx) error {
			return auditTx(r, tx, "storefront.item_change", sh.table.Name, map[string]any{"table_id": sh.table.ID, "row_id": id, "columns": cols})
		}); err != nil {
			s.stockFail(w, r, err)
			return
		}
	}
	// Its sizes and colours follow it: name, details, and the price of
	// those without their own.
	newName := ""
	if n, ok := set[m.Name].(string); ok {
		newName = n
	}
	recategorised := s.sizesFollow(r.Context(), p.TenantID, sh, before, newName, key, set, d)
	if before.HasSizes() && newName != "" && newName != before.Name {
		s.refreshListSizes(r.Context(), p.TenantID, id)
	}
	if in.PriceKobo != nil && before.VariantOf != "" {
		s.markOwnPrice(r.Context(), p.TenantID, sh, before)
	}
	// Buyers see it under its new category too.
	if in.Category != nil && (*in.Category != before.Category || len(recategorised) > 0) {
		var due []uuid.UUID
		if err := s.tx(r, func(tx pgx.Tx) error {
			for _, item := range append([]string{id}, recategorised...) {
				d, err := links.SetItemCategoryTx(r.Context(), tx, p.TenantID, item, *in.Category)
				if err != nil {
					return err
				}
				due = append(due, d...)
			}
			return nil
		}); err != nil {
			s.Logger.Warn("stock: a category on the price lists", "tenant", p.TenantID, "err", err)
		}
		s.mirrorPrices(r.Context(), p.TenantID, due)
	}
	// The shop's copy last, its sizes following it already: a price
	// reaches the shop and its orders at once, or the owner is told it
	// did not (docs/spec/storefronts.md, "Prices at once").
	shopNote := ""
	if in.PriceKobo != nil {
		shopNote = s.syncShopPrices(r.Context(), p.TenantID)
	} else if err := s.SyncStorefront(r.Context(), p.TenantID); err != nil {
		s.Logger.Warn("stock: refreshing the catalogue", "tenant", p.TenantID, "err", err)
	}
	it, err := s.stockItem(r.Context(), p.TenantID, sh, id)
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	var lines []string
	if in.Name != nil && before.Name != "" && before.Name != it.Name {
		lines = append(lines, fmt.Sprintf("Renamed %s to %s", before.Name, it.Name))
	}
	if in.PriceKobo != nil && (before.PriceKobo == nil || *before.PriceKobo != *in.PriceKobo) {
		lines = append(lines, priceChangeWords(it.Name, before.PriceKobo, *in.PriceKobo))
	}
	if in.Category != nil && before.Category != it.Category {
		if it.Category == "" {
			lines = append(lines, it.Name+" is no longer in a category")
		} else {
			lines = append(lines, "Category of "+it.Name+": "+it.Category)
		}
	}
	if in.Available != nil && before.Available != *in.Available {
		if *in.Available {
			lines = append(lines, it.Name+" is shown on your storefront again")
		} else {
			lines = append(lines, it.Name+" is hidden from your storefront")
		}
	}
	s.diaryChange(r.Context(), p, lines...)
	out := map[string]any{"item": it}
	if shopNote != "" {
		out["shop_note"] = shopNote
	}
	writeJSON(w, http.StatusOK, out)
}

// moveStock is POST /v1/stock/movements, with an Idempotency-Key: goods
// received, an adjustment (with a note), or a count.
func (s *Server) moveStock(w http.ResponseWriter, r *http.Request) {
	if !s.Stock.Ready() {
		writeErr(w, http.StatusServiceUnavailable, "stock is not available on this platform")
		return
	}
	key, err := requiredKey(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		ItemID    string `json:"item_id"`
		Reason    string `json:"reason"`
		Change    *int64 `json:"change"`
		Count     *int64 `json:"count"`
		Note      string `json:"note"`
		Reference string `json:"reference"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	switch in.Reason {
	case stock.Received, stock.Adjustment, stock.Count:
	default:
		writeErr(w, http.StatusBadRequest, "reason is received, adjustment or count (sales and orders move stock themselves)")
		return
	}
	if in.Reason == stock.Received && in.Change != nil && *in.Change <= 0 {
		writeErr(w, http.StatusBadRequest, "goods received are more than 0")
		return
	}
	p := principalFrom(r.Context())
	sh, err := s.stockShopOf(r.Context(), p.TenantID)
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	it, err := s.stockItem(r.Context(), p.TenantID, sh, in.ItemID)
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	mv := stock.Move{ItemID: it.ID, Item: it.Name, Reason: in.Reason, Delta: in.Change, SetTo: in.Count, Note: in.Note, Reference: in.Reference,
		Actor: p.Actor(), Key: "api-" + key, CostKobo: it.CostKobo}
	m, err := s.stockMove(r.Context(), p.TenantID, mv, func(tx pgx.Tx, action, target string, detail map[string]any) error {
		return auditTx(r, tx, action, target, detail)
	})
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	s.diaryChange(r.Context(), p, moveWords(it, in.Reason, in.Change, in.Count))
	writeJSON(w, http.StatusOK, map[string]any{"movement": m})
}

// requiredKey is the request's Idempotency-Key, which a stock change must
// carry.
func requiredKey(r *http.Request) (string, error) {
	if strings.TrimSpace(r.Header.Get("Idempotency-Key")) == "" {
		return "", fmt.Errorf("%w: an Idempotency-Key header is required", errBadRequest)
	}
	return idempotencyKey(r)
}

// stockFail answers stock's refusals in plain words.
func (s *Server) stockFail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, errStockOff):
		writeJSON(w, http.StatusConflict, map[string]any{"error": "Your stock is not kept on Taskiem yet. Turn it on with Keep my stock: Storefront, then Stock.", "code": "stock_off"})
	case errors.Is(err, errNoItem):
		writeErr(w, http.StatusNotFound, "no such item")
	case errors.Is(err, errNoVariantColumns):
		writeJSON(w, http.StatusConflict, map[string]any{"error": "Your products table has no room for sizes and colours. Remove a column you do not use on the Tables page, then try again.",
			"code": "no_variant_columns"})
	case errors.Is(err, errCategoryColumnLimit):
		writeJSON(w, http.StatusConflict, map[string]any{"error": "Your products table has as many columns as your plan allows: remove one you do not use on the Tables page, then set the category again.",
			"code": "no_category_column"})
	case errors.Is(err, errOptionsColumnLimit):
		writeJSON(w, http.StatusConflict, map[string]any{"error": "Your products table has as many columns as your plan allows: remove one you do not use on the Tables page, then add the choices again.",
			"code": "no_options_column"})
	case errors.Is(err, errOptionsColumnType):
		writeJSON(w, http.StatusConflict, map[string]any{"error": "Your products table has a column called options that holds something else: rename it on the Tables page, then add the choices again.",
			"code": "no_options_column"})
	case errors.Is(err, errNoOptionsColumn):
		writeJSON(w, http.StatusConflict, map[string]any{"error": "Add an options column to give products choices: on the Tables page, open your products table and add a JSON column called options.", "code": "no_options_column"})
	case errors.Is(err, errNoCategoryColumn):
		writeJSON(w, http.StatusConflict, map[string]any{"error": "Add a category column to use categories: on the Tables page, open your products table and add a text column called category.", "code": "no_category_column"})
	case errors.Is(err, stock.ErrInvalid):
		s.fail(w, r, fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(err.Error(), "stock: invalid: ")))
	case errors.Is(err, stock.ErrSaleInvalid):
		s.fail(w, r, fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(err.Error(), "stock: invalid sale: ")))
	case errors.Is(err, stock.ErrEntryTaken):
		s.fail(w, r, fmt.Errorf("%w: that terminal sale counts for something else already, or is not of that amount", errConflict))
	case errors.Is(err, storefront.ErrInvalid), errors.Is(err, storefront.ErrSlugTaken):
		s.fail(w, r, fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(strings.TrimPrefix(err.Error(), "storefront: "), "invalid: ")))
	case errors.Is(err, datatables.ErrKept), errors.Is(err, datatables.ErrUnavailable), errors.Is(err, datatables.ErrProvisioning),
		errors.Is(err, datatables.ErrProjectFailed), errors.Is(err, datatables.ErrInvalid), errors.Is(err, datatables.ErrConflict):
		s.failTables(w, r, err)
	default:
		s.fail(w, r, err)
	}
}

// moveWords is a stock movement as a diary line: "Stock in: Rice +20 bags
// (now 24 bags)", "Stock of Rice counted: 4 bags → 6 bags".
func moveWords(it stock.Item, reason string, change, count *int64) string {
	switch {
	case reason == stock.Received && change != nil:
		line := fmt.Sprintf("Stock in: %s +%s", it.Name, qty(*change, it.Unit))
		if it.Stock != nil {
			line += fmt.Sprintf(" (now %s)", qty(*it.Stock+*change, it.Unit))
		}
		return line
	case reason == stock.Count && count != nil:
		was := "no count"
		if it.Stock != nil {
			was = qty(*it.Stock, it.Unit)
		}
		return fmt.Sprintf("Stock of %s counted: %s → %s", it.Name, was, qty(*count, it.Unit))
	case change != nil:
		sign := "+"
		if *change < 0 {
			sign = ""
		}
		return fmt.Sprintf("Stock of %s: %s%s", it.Name, sign, qty(*change, it.Unit))
	}
	return ""
}
