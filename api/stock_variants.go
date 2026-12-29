package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/productstock"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/variants"
)

// Sizes and colours (docs/spec/chat-categories-and-variants.md, Part B):
// a product's choices make a grid, and each combination sold is a
// catalogue row of its own, pointing at the product's (variant_of), so
// sales and orders work on it as on any item. Each is counted by a stock
// item of its own (docs/spec/what-a-business-buys.md §4.1), made at 0
// with the product's unit, cost and levels when the row is made, grouped
// under the product, and retired with the row, keeping its movements. The
// product keeps no stock of its own.

// variantColumns are the columns a catalogue gets the first time a
// product has sizes and colours.
var variantColumns = []struct {
	field func(*storefront.Columns) *string
	col   datatables.Column
}{
	{func(m *storefront.Columns) *string { return &m.VariantOf }, datatables.Column{Name: "variant_of", Title: "Size or colour of", Type: "text"}},
	{func(m *storefront.Columns) *string { return &m.Variant }, datatables.Column{Name: "variant", Title: "Size and colour", Type: "text"}},
	{func(m *storefront.Columns) *string { return &m.Choices }, datatables.Column{Name: "choices", Title: "Sizes and colours", Type: "text"}},
	// A size or colour taken off sale is kept, hidden: the catalogue needs
	// a column that says so (an empty cell is on sale).
	{func(m *storefront.Columns) *string { return &m.Available }, datatables.Column{Name: "available", Title: "Available", Type: "boolean"}},
}

// errNoVariantColumns: the catalogue cannot take the columns sizes and
// colours need (a table Taskiem may not change, or the plan's limit).
var errNoVariantColumns = errors.New("stock: no room for sizes and colours")

// stockVariantColumns makes the catalogue hold sizes and colours, once:
// columns of those names are mapped if the table has them, else added.
func (s *Server) stockVariantColumns(ctx context.Context, tenant uuid.UUID, actor string, audit stockAudit, sh stockShop) (stockShop, error) {
	if err := sh.products(); err != nil {
		return sh, err
	}
	m := sh.cols()
	if m.VariantOf != "" && m.Variant != "" && m.Choices != "" && m.Available != "" {
		return sh, nil
	}
	t := sh.table
	var missing []datatables.Column
	for _, vc := range variantColumns {
		f := vc.field(&m)
		if *f != "" {
			continue
		}
		for _, c := range t.Columns {
			if c.Name == vc.col.Name && c.Type == vc.col.Type {
				*f = c.Name
			}
		}
		if *f == "" {
			missing = append(missing, vc.col)
		}
	}
	if len(missing) > 0 {
		if datatables.Writable(t) != nil {
			return sh, errNoVariantColumns
		}
		lim, err := s.Store.LimitsFor(ctx, tenant)
		if err != nil {
			return sh, err
		}
		if lim.MaxDataTableColumns > 0 && len(t.Columns)+len(missing) > lim.MaxDataTableColumns {
			return sh, errNoVariantColumns
		}
		for _, c := range missing {
			if err := s.addOwnColumn(ctx, tenant, actor, audit, &t, c); err != nil {
				return sh, err
			}
			for _, vc := range variantColumns {
				if vc.col.Name == c.Name {
					*vc.field(&m) = c.Name
				}
			}
		}
	}
	if err := s.saveMapping(ctx, tenant, actor, sh, t, m); err != nil {
		return sh, err
	}
	return s.stockShopOf(ctx, tenant)
}

// saveMapping saves the catalogue's mapping, checked against its table.
func (s *Server) saveMapping(ctx context.Context, tenant uuid.UUID, actor string, sh stockShop, t datatables.Table, m storefront.Columns) error {
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := m.Check(tableColumns(t)); err != nil {
			return err
		}
		_, err := storefront.Save(ctx, tx, tenant, sh.sf.Slug, sh.sf.Draft, &t.ID, m, actor)
		return err
	})
}

// variantsOf is a product's variant rows, retired ones too.
func variantsOf(items []stock.Item, product string) []stock.Item {
	var out []stock.Item
	for _, it := range items {
		if it.VariantOf == product {
			out = append(out, it)
		}
	}
	return out
}

// setStockVariants is PUT /v1/stock/items/{id}/variants, with an
// Idempotency-Key: a product's choices and the grid of what it sells.
// Rows are made, renamed, brought back and retired as the grid says
// (engine/variants); a kept one's count is a count. A new one's count is
// stock moved from the product while the product still holds some (the
// first time it is set up), else goods received. What the product held
// beyond what its sizes and colours took is counted off it, so its own
// count ends at 0. One without its own price takes the product's, and
// follows it. No choices takes them all off sale. Everything asked is
// checked before anything is written, and one save of a product's sizes
// and colours runs at a time.
func (s *Server) setStockVariants(w http.ResponseWriter, r *http.Request) {
	key, err := requiredKey(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Choices []variants.Choice `json:"choices"`
		Cells   []variants.Cell   `json:"cells"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	choices, err := variants.Check(in.Choices)
	if err != nil {
		s.fail(w, r, fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(err.Error(), "variants: invalid: ")))
		return
	}
	if len(choices) == 0 && len(in.Cells) > 0 {
		s.fail(w, r, fmt.Errorf("%w: sizes and colours need at least one choice", errBadRequest))
		return
	}
	for _, c := range in.Cells {
		if c.Count != nil && (*c.Count < 0 || *c.Count > stock.MaxDelta) {
			s.fail(w, r, fmt.Errorf("%w: a count is from 0 to %d", errBadRequest, stock.MaxDelta))
			return
		}
		if c.PriceKobo != nil && (*c.PriceKobo < 0 || *c.PriceKobo > maxVariantPriceKobo) {
			s.fail(w, r, fmt.Errorf("%w: a price is from ₦0 to %s", errBadRequest, storefront.FormatNaira(maxVariantPriceKobo)))
			return
		}
	}
	if !principalFrom(r.Context()).Can(PermStorefrontManage) {
		changed, err := s.sizePricesChange(r.Context(), principalFrom(r.Context()).TenantID, chi.URLParam(r, "id"), in.Cells)
		if err != nil {
			s.stockFail(w, r, err)
			return
		}
		if changed {
			s.fail(w, r, errPricesNotYours)
			return
		}
	}
	audit := func(tx pgx.Tx, action, target string, detail map[string]any) error {
		return auditTx(r, tx, action, target, detail)
	}
	prod, vs, err := s.applySizes(r.Context(), principalFrom(r.Context()), audit, chi.URLParam(r, "id"), choices, in.Cells, key)
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"item": prod, "variants": vs})
}

// errPricesNotYours: selling prices are set by who manages the storefront,
// as in chat (price, hide and show).
var errPricesNotYours = fmt.Errorf("%w: your role here does not include changing what things sell for. Ask an owner or an admin", errForbidden)

// sizePricesChange reports whether a grid gives a size or colour a price
// of its own that it does not have now.
func (s *Server) sizePricesChange(ctx context.Context, tenant uuid.UUID, id string, cells []variants.Cell) (bool, error) {
	_, items, err := s.stockItems(ctx, tenant)
	if err != nil {
		return false, err
	}
	own := map[string]int64{}
	for _, it := range items {
		if it.ID == id {
			for _, v := range variantsOf(items, id) {
				if v.PriceKobo != nil && slices.Contains(it.OwnPrice, variants.Key(v.Variant)) {
					own[variants.Key(v.Variant)] = *v.PriceKobo
				}
			}
		}
	}
	for _, c := range cells {
		if c.PriceKobo == nil {
			continue
		}
		if was, ok := own[variants.Key(c.Variant)]; !ok || was != *c.PriceKobo {
			return true, nil
		}
	}
	return false, nil
}

// applySizes sets a product's sizes and colours (setStockVariants), for
// the API and for Taskiem itself (a buyer's product given the sizes an
// order brings), each auditing in its own way. It answers the product and
// its sizes and colours.
func (s *Server) applySizes(ctx context.Context, p *Principal, audit stockAudit, id string, choices []variants.Choice, cells []variants.Cell, key string) (stock.Item, []stock.Item, error) {
	return s.applySizesWith(ctx, p, audit, id, func(stock.Item, []stock.Item) ([]variants.Choice, []variants.Cell, error) {
		return choices, cells, nil
	}, key)
}

// errNoSizesChange: a grid built under the lock has nothing to change.
var errNoSizesChange = errors.New("no change to the sizes and colours")

// applySizesWith is applySizes with the choices and grid built from the
// product and catalogue as they are once the product's lock is held, so
// two saves at once cannot undo each other (an order adding size 43 while
// another adds 44). errNoSizesChange from build: nothing is written.
func (s *Server) applySizesWith(ctx context.Context, p *Principal, audit stockAudit, id string, build func(product stock.Item, items []stock.Item) ([]variants.Choice, []variants.Cell, error), key string) (stock.Item, []stock.Item, error) {
	unlock, err := s.lockSizes(ctx, p.TenantID, id)
	if err != nil {
		return stock.Item{}, nil, err
	}
	defer unlock()
	sh, items, err := s.stockItems(ctx, p.TenantID)
	if err != nil {
		return stock.Item{}, nil, err
	}
	var product *stock.Item
	for i := range items {
		if items[i].ID == id {
			product = &items[i]
		}
	}
	switch {
	case product == nil:
		return stock.Item{}, nil, errNoItem
	case product.VariantOf != "":
		return stock.Item{}, nil, fmt.Errorf("%w: this is a size or colour of another product: open that product", errBadRequest)
	}
	choices, cells, err := build(*product, items)
	if errors.Is(err, errNoSizesChange) {
		return *product, items, nil
	}
	if err != nil {
		return stock.Item{}, nil, err
	}
	before := variantsOf(items, id)
	// What a new size's stock item starts with: the product's unit, cost,
	// levels and supplier; for a product with no stock item of its own (one
	// made of grouped items), a size's.
	tmpl := *product
	if tmpl.StockItemID == "" {
		for _, v := range before {
			if v.StockItemID != "" {
				tmpl.Unit, tmpl.CostKobo, tmpl.Reorder, tmpl.Target, tmpl.SupplierID = v.Unit, v.CostKobo, v.Reorder, v.Target, v.SupplierID
				break
			}
		}
	}
	have := make([]variants.Existing, len(before))
	onSale := 0
	for i, v := range before {
		have[i] = variants.Existing{ID: v.ID, Variant: v.Variant, Available: v.Available}
		if v.Available {
			onSale++
		}
	}
	plan, err := variants.MakePlan(product.Name, choices, cells, have)
	if err != nil {
		return stock.Item{}, nil, fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(err.Error(), "variants: invalid: "))
	}
	// The catalogue holds at most MaxItems rows, sizes and colours too.
	if len(items)+len(plan.Create) > storefront.MaxItems {
		return stock.Item{}, nil, fmt.Errorf("%w: the catalogue holds at most %d items, each size and colour counted", errConflict, storefront.MaxItems)
	}
	if sh, err = s.stockVariantColumns(ctx, p.TenantID, p.Actor(), audit, sh); err != nil {
		return stock.Item{}, nil, err
	}
	m := sh.cols()
	// The rows to make, checked by the table before any is written.
	price := func(c variants.Cell) any {
		if c.PriceKobo != nil {
			return priceCell(*c.PriceKobo, m)
		}
		if product.PriceKobo != nil {
			return priceCell(*product.PriceKobo, m)
		}
		return nil
	}
	rows := make([]any, 0, len(plan.Create))
	for _, c := range plan.Create {
		row := map[string]any{m.Name: variants.Name(product.Name, c.Variant, choices)}
		row[m.VariantOf] = id
		row[m.Variant] = variants.JSON(c.Variant)
		row[m.Available] = true
		if v := price(c); v != nil && m.Price != "" {
			row[m.Price] = v
		}
		if m.Category != "" && product.Category != "" {
			row[m.Category] = product.Category
		}
		checked, err := datatables.CheckRow(sh.table.Columns, row, true, false)
		if err != nil {
			return stock.Item{}, nil, fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(err.Error(), "invalid: "))
		}
		rows = append(rows, checked)
	}
	tr, err := s.tableRowsFor(ctx, p.TenantID, sh.table, storefrontPurpose)
	if err != nil {
		return stock.Item{}, nil, err
	}
	// The product: its choices, and which have a price of their own.
	setup := variants.Setup{Choices: choices}
	for _, c := range cells {
		if v, ok := variants.Fit(c.Variant, choices); ok && c.PriceKobo != nil {
			setup.OwnPrice = append(setup.OwnPrice, variants.Key(v))
		}
	}
	if err := s.stockSetCells(ctx, p.TenantID, sh, id, "api-"+key+"-product", map[string]any{m.Choices: setupCell(setup)}); err != nil {
		return stock.Item{}, nil, err
	}
	// What the product holds is shared out to the new rows, as far as it
	// goes; the rest of their counts came in.
	share := int64(0)
	if len(choices) > 0 && product.Stock != nil && *product.Stock > 0 {
		share = *product.Stock
	}
	moved := int64(0)
	if len(plan.Create) > 0 {
		out, err := tr.call(ctx, s, "insert_rows", map[string]any{"table": sh.table.Name, "rows": rows}, "api-"+key+"-rows")
		if err != nil {
			return stock.Item{}, nil, err
		}
		made := rowsOf(out)
		// Each new size's or colour's stock item, at 0, before its count.
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
			for i, c := range plan.Create {
				if i >= len(made) {
					break
				}
				mr, _ := made[i].(map[string]any)
				if rid := cell(mr["id"]); rid != "" {
					if err := sizeStockTx(ctx, tx, p.TenantID, tmpl, rid, variants.Name(product.Name, c.Variant, choices), p.Actor()); err != nil {
						return err
					}
				}
			}
			return nil
		}); err != nil {
			return stock.Item{}, nil, err
		}
		for i, c := range plan.Create {
			if i >= len(made) {
				break
			}
			mr, _ := made[i].(map[string]any)
			rid := cell(mr["id"])
			if rid == "" || c.Count == nil || *c.Count <= 0 {
				continue
			}
			name := variants.Name(product.Name, c.Variant, choices)
			from := min(*c.Count, share-moved)
			if from > 0 {
				if _, err := s.stockMove(ctx, p.TenantID, stock.Move{ItemID: rid, Item: name, Reason: stock.Moved, Delta: &from,
					Note: "From " + product.Name, Actor: p.Actor(), Key: "api-" + key + "-from-" + strconv.Itoa(i), CostKobo: tmpl.CostKobo}, audit); err != nil {
					return stock.Item{}, nil, err
				}
				moved += from
			}
			if rest := *c.Count - from; rest > 0 {
				if _, err := s.stockMove(ctx, p.TenantID, stock.Move{ItemID: rid, Item: name, Reason: stock.Received,
					Delta: &rest, Note: "Sizes and colours set up", Actor: p.Actor(), Key: "api-" + key + "-in-" + strconv.Itoa(i), CostKobo: tmpl.CostKobo}, audit); err != nil {
					return stock.Item{}, nil, err
				}
			}
		}
	}
	if moved > 0 {
		out := -moved
		if _, err := s.stockMove(ctx, p.TenantID, stock.Move{ItemID: id, Item: product.Name, Reason: stock.Moved, Delta: &out,
			Note: "Into its sizes and colours", Actor: p.Actor(), Key: "api-" + key + "-product-out", CostKobo: product.CostKobo}, audit); err != nil {
			return stock.Item{}, nil, err
		}
	}
	if share > moved {
		// Not among its sizes and colours: what the owner did not count
		// into them is off the shelf, and the count says so.
		zero := int64(0)
		if _, err := s.stockMove(ctx, p.TenantID, stock.Move{ItemID: id, Item: product.Name, Reason: stock.Count, SetTo: &zero,
			Note: "Not among its sizes and colours", Actor: p.Actor(), Key: "api-" + key + "-product-stock", CostKobo: product.CostKobo}, audit); err != nil {
			return stock.Item{}, nil, err
		}
	}
	if err := s.productOwnStock(ctx, p.TenantID, *product, len(choices) > 0); err != nil {
		return stock.Item{}, nil, err
	}
	// Rows kept: their names, values and prices as the grid has them; a
	// count where it is given and differs.
	was := map[string]stock.Item{}
	for _, v := range before {
		was[v.ID] = v
	}
	for _, k := range plan.Keep {
		set := map[string]any{m.Name: k.Name, m.Variant: variants.JSON(k.Variant)}
		if v := price(k.Cell); v != nil && m.Price != "" {
			set[m.Price] = v
		}
		if k.Revive {
			set[m.Available] = true
		}
		if err := s.stockSetCells(ctx, p.TenantID, sh, k.ID, "api-"+key+"-keep-"+k.ID, set); err != nil {
			return stock.Item{}, nil, err
		}
		old := was[k.ID]
		// Its stock item: brought back with it, renamed with it; made at 0
		// for a size kept from before it had one.
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
			if old.StockItemID == "" {
				return sizeStockTx(ctx, tx, p.TenantID, tmpl, k.ID, k.Name, p.Actor())
			}
			sid := uuid.MustParse(old.StockItemID)
			if k.Revive {
				if err := stock.RetireItemTx(ctx, tx, p.TenantID, sid, true); err != nil {
					return err
				}
			}
			_, err := stock.SetItemTx(ctx, tx, p.TenantID, sid, stock.ItemSet{Name: &k.Name, GroupOf: &id})
			return err
		}); err != nil {
			return stock.Item{}, nil, err
		}
		if k.Cell.Count != nil && (old.Stock == nil || *old.Stock != *k.Cell.Count) {
			if _, err := s.stockMove(ctx, p.TenantID, stock.Move{ItemID: k.ID, Item: k.Name, Reason: stock.Count, SetTo: k.Cell.Count,
				Note: "Counted in its sizes and colours", Actor: p.Actor(), Key: "api-" + key + "-count-" + k.ID, CostKobo: old.CostKobo}, audit); err != nil {
				return stock.Item{}, nil, err
			}
		}
	}
	// No longer sold in sizes: what is left of them is counted together,
	// as the product, so its page never offers more than there is.
	if len(choices) == 0 && len(plan.Retire) > 0 {
		if err := s.sizesIntoProduct(ctx, p, *product, tmpl, before, plan.Retire, key, audit); err != nil {
			return stock.Item{}, nil, err
		}
	}
	// Rows the grid no longer has: off sale, and their stock items
	// retired, each kept with its movements for its history.
	for _, rid := range plan.Retire {
		if err := s.stockSetCells(ctx, p.TenantID, sh, rid, "api-"+key+"-retire-"+rid, map[string]any{m.Available: false}); err != nil {
			return stock.Item{}, nil, err
		}
		if sid := was[rid].StockItemID; sid != "" {
			if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
				return stock.RetireItemTx(ctx, tx, p.TenantID, uuid.MustParse(sid), false)
			}); err != nil {
				return stock.Item{}, nil, err
			}
		}
	}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		return audit(tx, "stock.variants", product.Name, map[string]any{"item_id": id, "choices": choices,
			"made": len(plan.Create), "kept": len(plan.Keep), "retired": len(plan.Retire), "moved": moved})
	}); err != nil {
		return stock.Item{}, nil, err
	}
	if err := s.SyncStorefront(ctx, p.TenantID); err != nil {
		s.Logger.Warn("stock: refreshing the catalogue", "tenant", p.TenantID, "err", err)
	}
	// The price lists that hold the product list its sizes on sale.
	s.refreshListSizes(ctx, p.TenantID, id)
	_, after, err := s.stockItems(ctx, p.TenantID)
	if err != nil {
		return stock.Item{}, nil, err
	}
	var prod stock.Item
	for _, it := range after {
		if it.ID == id {
			prod = it
		}
	}
	vs := variantsOf(after, id)
	n := 0
	for _, v := range vs {
		if v.Available {
			n++
		}
	}
	switch {
	case quietSized(ctx):
	case n == 0:
		if onSale > 0 {
			s.diaryChange(ctx, p, product.Name+" no longer comes in sizes and colours")
		}
	default:
		s.diaryChange(ctx, p, fmt.Sprintf("%s now comes in %d %s", product.Name, n, sizesWord(n)))
	}
	return prod, vs, nil
}

// productOwnStock settles the stock item a product was counted by before
// it had sizes and colours (what-a-business-buys §4.1: a product in sizes
// keeps no stock of its own). Given sizes, with its count already moved
// into them or counted off, it is retired, keeping its movements and its
// link, so the Stock page and the low list no longer show it at 0; one
// that counts other products too is theirs still and is left as it is.
// Its sizes cleared, it is brought back and counts the product again.
func (s *Server) productOwnStock(ctx context.Context, tenant uuid.UUID, product stock.Item, sized bool) error {
	if product.StockItemID == "" || (!sized && !product.HasSizes()) {
		return nil
	}
	sid := uuid.MustParse(product.StockItemID)
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if !sized {
			return stock.RetireItemTx(ctx, tx, tenant, sid, true)
		}
		products, err := productstock.ProductsOfTx(ctx, tx, tenant, sid)
		if err != nil || len(products) > 1 {
			return err
		}
		return stock.RetireItemTx(ctx, tx, tenant, sid, false)
	})
}

// sizesIntoProduct counts what is left of a product's sizes and colours,
// taken off sale (gone), as the product again: its own stock item, made
// when it never had one, with their counts moved into it.
func (s *Server) sizesIntoProduct(ctx context.Context, p *Principal, product, tmpl stock.Item, sizes []stock.Item, gone []string, key string, audit stockAudit) error {
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		x, ok, err := productstock.ItemOfTx(ctx, tx, p.TenantID, product.ID)
		if err != nil {
			return err
		}
		if ok {
			return stock.RetireItemTx(ctx, tx, p.TenantID, x.StockItemID, true)
		}
		made, err := stock.CreateItemTx(ctx, tx, p.TenantID, stock.NewItem{Name: product.Name, Unit: tmpl.Unit, CostKobo: tmpl.CostKobo, Low: tmpl.Reorder,
			Target: tmpl.Target, SupplierID: tmpl.SupplierID, Actor: p.Actor()})
		if err != nil {
			return err
		}
		return productstock.LinkTx(ctx, tx, p.TenantID, product.ID, made.ID, 1)
	}); err != nil {
		return err
	}
	left := int64(0)
	for _, v := range sizes {
		if !v.Available || v.Stock == nil || *v.Stock <= 0 || !slices.Contains(gone, v.ID) {
			continue
		}
		out := -*v.Stock
		if _, err := s.stockMove(ctx, p.TenantID, stock.Move{ItemID: v.ID, Item: v.Name, Reason: stock.Moved, Delta: &out,
			Note: "Into " + product.Name, Actor: p.Actor(), Key: "api-" + key + "-out-" + v.ID, CostKobo: v.CostKobo}, audit); err != nil {
			return err
		}
		left += *v.Stock
	}
	if left == 0 {
		return nil
	}
	_, err := s.stockMove(ctx, p.TenantID, stock.Move{ItemID: product.ID, Item: product.Name, Reason: stock.Moved, Delta: &left,
		Note: "From its sizes and colours", Actor: p.Actor(), Key: "api-" + key + "-together", CostKobo: tmpl.CostKobo}, audit)
	return err
}

type quietSizesKey struct{}

// quietSizes: the caller writes the diary's line itself (a grouping says
// it made one product of its items).
func quietSizes(ctx context.Context) context.Context {
	return context.WithValue(ctx, quietSizesKey{}, true)
}

func quietSized(ctx context.Context) bool {
	q, _ := ctx.Value(quietSizesKey{}).(bool)
	return q
}

// sizeStockTx makes the stock item a size or colour of product is
// counted by (row, its catalogue row), at 0, with the product's unit,
// cost, levels and supplier, grouped under it; one counted already is
// left as it is.
func sizeStockTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, product stock.Item, row, name, actor string) error {
	if _, ok, err := productstock.ItemOfTx(ctx, tx, tenant, row); err != nil || ok {
		return err
	}
	x, err := stock.CreateItemTx(ctx, tx, tenant, stock.NewItem{Name: name, Unit: product.Unit, CostKobo: product.CostKobo, Low: product.Reorder,
		Target: product.Target, SupplierID: product.SupplierID, GroupOf: product.ID, Actor: actor})
	if err != nil {
		return err
	}
	return productstock.LinkTx(ctx, tx, tenant, row, x.ID, 1)
}

// maxVariantPriceKobo bounds a size's or colour's own price: ₦10m.
const maxVariantPriceKobo = int64(stock.MaxDelta) * 1000

// errSizesBusy: another save of the same product's sizes and colours is
// running.
var errSizesBusy = fmt.Errorf("%w: its sizes and colours are being saved by someone else: try again in a moment", errConflict)

// lockSizes holds the product's sizes and colours for this save alone, on
// a connection of its own (the save calls the table between its
// transactions), and gives the unlock; errSizesBusy when another holds
// them.
func (s *Server) lockSizes(ctx context.Context, tenant uuid.UUID, product string) (func(), error) {
	conn, err := s.Store.Pool.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	lock := "taskiem sizes " + tenant.String() + " " + product
	var got bool
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock(hashtextextended($1, 0))`, lock).Scan(&got); err != nil {
		conn.Release()
		return nil, err
	}
	if !got {
		conn.Release()
		return nil, errSizesBusy
	}
	return func() {
		// The request's own context may be over: unlock regardless.
		if _, err := conn.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock(hashtextextended($1, 0))`, lock); err != nil {
			conn.Conn().Close(context.WithoutCancel(ctx)) //nolint:errcheck // closing the connection ends its locks
		}
		conn.Release()
	}, nil
}

// setupCell is a product's choices as its column holds them; nil when it
// has none.
func setupCell(st variants.Setup) any {
	if len(st.Choices) == 0 {
		return nil
	}
	return variants.JSON(st)
}

// sizesWord says how many sizes and colours: "1 size or colour", "30
// sizes and colours".
func sizesWord(n int) string {
	if n == 1 {
		return "size or colour"
	}
	return "sizes and colours"
}

// moveStockGrid is POST /v1/stock/movements/grid, with an
// Idempotency-Key: goods received, or a count, for several of a product's
// sizes and colours at once, told as one diary line ("Stock in: Air Max
// 90, 7 sizes and colours, +36") rather than a line each.
func (s *Server) moveStockGrid(w http.ResponseWriter, r *http.Request) {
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
		Reason string `json:"reason"`
		Note   string `json:"note"`
		Lines  []struct {
			ItemID string `json:"item_id"`
			Change *int64 `json:"change"`
			Count  *int64 `json:"count"`
		} `json:"lines"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Reason != stock.Received && in.Reason != stock.Count {
		writeErr(w, http.StatusBadRequest, "reason is received or count")
		return
	}
	if len(in.Lines) == 0 || len(in.Lines) > variants.MaxVariants {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("1 to %d lines", variants.MaxVariants))
		return
	}
	p := principalFrom(r.Context())
	_, items, err := s.stockItems(r.Context(), p.TenantID)
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	byID := map[string]stock.Item{}
	for _, it := range items {
		byID[it.ID] = it
	}
	product := ""
	seen := map[string]bool{}
	for _, l := range in.Lines {
		it, ok := byID[l.ItemID]
		switch {
		case !ok:
			s.stockFail(w, r, errNoItem)
			return
		case seen[l.ItemID]:
			writeErr(w, http.StatusBadRequest, "each size or colour once")
			return
		case it.VariantOf == "" || (product != "" && it.VariantOf != product):
			writeErr(w, http.StatusBadRequest, "the lines are sizes and colours of one product")
			return
		case it.Retired():
			writeErr(w, http.StatusBadRequest, it.Name+" is no longer sold: bring it back in the product's sizes and colours first")
			return
		case in.Reason == stock.Received && (l.Change == nil || *l.Change <= 0 || *l.Change > stock.MaxDelta):
			writeErr(w, http.StatusBadRequest, "goods received are more than 0")
			return
		case in.Reason == stock.Count && (l.Count == nil || *l.Count < 0 || *l.Count > stock.MaxDelta):
			writeErr(w, http.StatusBadRequest, "a count is 0 or more")
			return
		}
		seen[l.ItemID] = true
		product = it.VariantOf
	}
	audit := func(tx pgx.Tx, action, target string, detail map[string]any) error {
		return auditTx(r, tx, action, target, detail)
	}
	moved := []stock.Movement{}
	var total int64
	for _, l := range in.Lines {
		it := byID[l.ItemID]
		note := strings.TrimSpace(in.Note)
		mv := stock.Move{ItemID: it.ID, Item: it.Name, Reason: in.Reason, Delta: l.Change, SetTo: l.Count, Note: note, Actor: p.Actor(),
			Key: "api-" + key + "-" + it.ID, CostKobo: it.CostKobo}
		m, err := s.stockMove(r.Context(), p.TenantID, mv, audit)
		if err != nil {
			s.stockFail(w, r, err)
			return
		}
		moved = append(moved, m)
		if l.Change != nil {
			total += *l.Change
		}
	}
	name := byID[product].Name
	n := len(in.Lines)
	if in.Reason == stock.Received {
		s.diaryChange(r.Context(), p, fmt.Sprintf("Stock in: %s, %d %s, +%d", name, n, sizesWord(n), total))
	} else {
		s.diaryChange(r.Context(), p, fmt.Sprintf("Stock of %s counted: %d %s", name, n, sizesWord(n)))
	}
	writeJSON(w, http.StatusOK, map[string]any{"movements": moved})
}

// sizesFollow passes a change of a product (set: its cells as written;
// d: its stock item's details) on to its sizes and colours: a new name
// into theirs ("Air Max 95 – 42, Black"); its category; its price to
// those without one of their own; its unit, cost, levels and supplier to
// their stock items. It returns the ones whose category changed, for the
// price lists. key, when given, keys each write.
func (s *Server) sizesFollow(ctx context.Context, tenant uuid.UUID, sh stockShop, product stock.Item, name, key string, set map[string]any, d stockDetails) []string {
	if !product.HasSizes() {
		return nil
	}
	m := sh.cols()
	_, items, err := s.stockItems(ctx, tenant)
	if err != nil {
		s.Logger.Warn("stock: its sizes and colours", "tenant", tenant, "item", product.ID, "err", err)
		return nil
	}
	own := variants.Setup{Choices: product.Choices, OwnPrice: product.OwnPrice}
	var recategorised []string
	for _, v := range variantsOf(items, product.ID) {
		vset := map[string]any{}
		if x, ok := set[m.Category]; ok && m.Category != "" {
			vset[m.Category] = x
		}
		vd := stockDetails{Unit: d.Unit, CostKobo: d.CostKobo, Reorder: d.Reorder, Target: d.Target, Supplier: d.Supplier, Clear: d.Clear}
		if name != "" && name != product.Name && v.Variant != nil {
			n := variants.Name(name, v.Variant, product.Choices)
			vd.Name = &n
		}
		if v.StockItemID != "" && vd.any() {
			if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
				_, err := stockSetDetailsTx(ctx, tx, tenant, v, vd, "taskiem")
				return err
			}); err != nil {
				s.Logger.Warn("stock: a size or colour following its product", "tenant", tenant, "item", v.ID, "err", err)
			}
		}
		if x, ok := set[m.Price]; ok && m.Price != "" && !own.Owns(variants.Key(v.Variant)) {
			vset[m.Price] = x
		}
		if name != "" && name != product.Name && v.Variant != nil {
			vset[m.Name] = variants.Name(name, v.Variant, product.Choices)
		}
		if len(vset) == 0 {
			continue
		}
		k := ""
		if key != "" {
			k = key + "-size-" + v.ID
		}
		if err := s.stockSetCells(ctx, tenant, sh, v.ID, k, vset); err != nil {
			s.Logger.Warn("stock: a size or colour following its product", "tenant", tenant, "item", v.ID, "err", err)
			continue
		}
		if x, ok := vset[m.Category]; ok && x != v.Category {
			recategorised = append(recategorised, v.ID)
		}
	}
	return recategorised
}

// markOwnPrice records that a size or colour, priced on its own, keeps
// its price when its product's changes.
func (s *Server) markOwnPrice(ctx context.Context, tenant uuid.UUID, sh stockShop, size stock.Item) {
	if size.VariantOf == "" || size.Variant == nil {
		return
	}
	_, items, err := s.stockItems(ctx, tenant)
	if err != nil {
		s.Logger.Warn("stock: a size's own price", "tenant", tenant, "item", size.ID, "err", err)
		return
	}
	for _, it := range items {
		if it.ID != size.VariantOf {
			continue
		}
		st := variants.Setup{Choices: it.Choices, OwnPrice: it.OwnPrice}
		k := variants.Key(size.Variant)
		if st.Owns(k) || len(st.Choices) == 0 {
			return
		}
		st.OwnPrice = append(st.OwnPrice, k)
		if err := s.stockSetCells(ctx, tenant, sh, it.ID, "", map[string]any{sh.cols().Choices: setupCell(st)}); err != nil {
			s.Logger.Warn("stock: a size's own price", "tenant", tenant, "item", size.ID, "err", err)
		}
		return
	}
}

// choicePhoto is a colour's photo asked for: the product, the choice and
// value as the product names them, and its sizes' rows.
type choicePhoto struct {
	table         datatables.Table
	col           string
	product       stock.Item
	choice, value string
	rows          []any
}

// sizesPhotoRows are the rows of a product's sizes and colours that have
// value for choice (a colour's: "Colour", "Black"), those off sale too so
// they come back with it, with the catalogue's table and photo column,
// for setPhotoOfChoice and clearPhotoOfChoice. The choice must be one of
// the product's and the value one of its values. ok is false when the
// answer has been written.
func (s *Server) sizesPhotoRows(w http.ResponseWriter, r *http.Request) (cp choicePhoto, ok bool) {
	tenant := principalFrom(r.Context()).TenantID
	choice, value := strings.TrimSpace(r.URL.Query().Get("choice")), strings.TrimSpace(r.URL.Query().Get("value"))
	sh, items, err := s.stockItems(r.Context(), tenant)
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	id := chi.URLParam(r, "id")
	found := false
	for _, it := range items {
		if it.ID == id {
			cp.product, found = it, true
		}
	}
	if !found {
		s.stockFail(w, r, errNoItem)
		return
	}
	if !cp.product.HasSizes() {
		s.fail(w, r, fmt.Errorf("%w: it is not sold in sizes and colours", errBadRequest))
		return
	}
	cp.col = sh.cols().Photo
	if cp.col == "" {
		s.fail(w, r, fmt.Errorf("%w: the catalogue has no photo column", errBadRequest))
		return
	}
	if value == "" {
		s.fail(w, r, fmt.Errorf("%w: say which %s the photo is for", errBadRequest, strings.ToLower(choice)))
		return
	}
	var values []string
	for _, c := range cp.product.Choices {
		if strings.EqualFold(c.Name, choice) {
			cp.choice, values = c.Name, c.Values
		}
	}
	if cp.choice == "" {
		s.fail(w, r, fmt.Errorf("%w: %s is not sold by %q", errBadRequest, cp.product.Name, choice))
		return
	}
	for _, v := range values {
		if strings.EqualFold(v, value) {
			cp.value = v
		}
	}
	if cp.value == "" {
		s.fail(w, r, fmt.Errorf("%w: %s has no %s %q", errBadRequest, cp.product.Name, strings.ToLower(cp.choice), value))
		return
	}
	for _, v := range variantsOf(items, id) {
		if strings.EqualFold(v.Variant[cp.choice], cp.value) {
			k, err := strconv.ParseInt(v.ID, 10, 64)
			if err != nil {
				s.fail(w, r, fmt.Errorf("%w: a size of %s has no row number", errBadRequest, cp.product.Name))
				return
			}
			cp.rows = append(cp.rows, k)
		}
	}
	if len(cp.rows) == 0 {
		s.fail(w, r, fmt.Errorf("%w: %s has no size in %s %q", errBadRequest, cp.product.Name, strings.ToLower(cp.choice), cp.value))
		return
	}
	cp.table = sh.table
	return cp, true
}

// setRowsPhoto sets the photo column of every one of the colour's sizes
// to media ("" for none) in one write: all of them change, or none. A
// size taken away since they were read is said, not passed over.
func (s *Server) setRowsPhoto(ctx context.Context, tenant uuid.UUID, cp choicePhoto, media string) error {
	tr, err := s.tableRowsFor(ctx, tenant, cp.table, storefrontPurpose)
	if err != nil {
		return err
	}
	var value any
	if media != "" {
		value = media
	}
	out, err := tr.call(ctx, s, "update_rows", map[string]any{"table": cp.table.Name, "set": map[string]any{cp.col: value}, "max_affected": len(cp.rows),
		"return": "minimal", "filters": []any{map[string]any{"column": "id", "op": "in", "values": cp.rows}}}, "choice-photo:"+uuid.NewString())
	if err != nil {
		return err
	}
	if n := affectedOf(out); n != int64(len(cp.rows)) {
		return fmt.Errorf("%w: %d of the %d sizes in %s changed: one was taken away meanwhile; look again and try again", errConflict, n, len(cp.rows), cp.value)
	}
	return nil
}

// setPhotoOfChoice is POST /v1/stock/items/{id}/variants/photo?choice=Colour&value=Black:
// a picture (a file, or {"url"} as for a product's photo) stored once and
// made the photo of each of the product's sizes of that colour, those off
// sale too, which the page shows when a customer picks it. The product's
// photos stay its own.
func (s *Server) setPhotoOfChoice(w http.ResponseWriter, r *http.Request) {
	cp, ok := s.sizesPhotoRows(w, r)
	if !ok {
		return
	}
	tenant := principalFrom(r.Context()).TenantID
	m, err := s.storeStorefrontImage(r)
	if err != nil {
		s.failImage(w, r, err)
		return
	}
	if err := s.setRowsPhoto(r.Context(), tenant, cp, m.ID.String()); err != nil {
		s.failPhotos(w, r, err)
		return
	}
	s.choicePhotoChanged(r, cp, "New photo for "+cp.value+" of "+cp.product.Name)
	writeJSON(w, http.StatusOK, map[string]any{"photo": m, "sizes": len(cp.rows)})
}

// clearPhotoOfChoice is DELETE /v1/stock/items/{id}/variants/photo?choice=Colour&value=Black:
// that colour's sizes show the product's photos again.
func (s *Server) clearPhotoOfChoice(w http.ResponseWriter, r *http.Request) {
	cp, ok := s.sizesPhotoRows(w, r)
	if !ok {
		return
	}
	tenant := principalFrom(r.Context()).TenantID
	if err := s.setRowsPhoto(r.Context(), tenant, cp, ""); err != nil {
		s.failPhotos(w, r, err)
		return
	}
	s.choicePhotoChanged(r, cp, "The photo for "+cp.value+" of "+cp.product.Name+" taken out")
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) choicePhotoChanged(r *http.Request, cp choicePhoto, line string) {
	p := principalFrom(r.Context())
	if err := s.tx(r, func(tx pgx.Tx) error {
		return auditTx(r, tx, "stock.variants_photo", cp.product.Name, map[string]any{"item_id": cp.product.ID,
			"choice": cp.choice, "value": cp.value, "sizes": len(cp.rows)})
	}); err != nil {
		s.Logger.Warn("stock: auditing a colour's photo", "tenant", p.TenantID, "err", err)
	}
	if err := s.SyncStorefront(r.Context(), p.TenantID); err != nil {
		s.Logger.Warn("stock: refreshing the catalogue", "tenant", p.TenantID, "err", err)
	}
	s.diaryChange(r.Context(), p, line)
}

// listSizesOf is a product's sizes and colours on sale as a price list
// carries them, and its choices with only the values they have.
func listSizesOf(product stock.Item, items []stock.Item) ([]variants.Choice, []links.PriceSize) {
	var sizes []links.PriceSize
	for _, v := range variantsOf(items, product.ID) {
		if v.Available && v.Variant != nil {
			sizes = append(sizes, links.PriceSize{ItemID: v.ID, Name: v.Name, Variant: v.Variant, Available: true})
		}
	}
	if len(sizes) == 0 && !product.HasSizes() {
		return nil, nil
	}
	// With none on sale the list still says it is sold in sizes, so it is
	// not ordered as an item of its own (links.Flat).
	choices := make([]variants.Choice, 0, len(product.Choices))
	for _, c := range product.Choices {
		vals := []string{}
		for _, x := range c.Values {
			for _, z := range sizes {
				if z.Variant[c.Name] == x {
					vals = append(vals, x)
					break
				}
			}
		}
		choices = append(choices, variants.Choice{Name: c.Name, Values: vals})
	}
	return choices, sizes
}

// refreshListSizes gives the price lists that hold a product its sizes
// and colours on sale now, and tells the buyers they are shared with.
func (s *Server) refreshListSizes(ctx context.Context, tenant uuid.UUID, product string) {
	_, items, err := s.stockItems(ctx, tenant)
	if err != nil {
		s.Logger.Warn("stock: a product's sizes on the price lists", "tenant", tenant, "err", err)
		return
	}
	s.setListSizes(ctx, tenant, items, product)
}
