package api

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/orders/read"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// Things a business's customers ask for that are not in its catalogue
// (docs/spec/understanding.md, phase 4). A line of a customer's order that
// matched nothing is kept as written; staff pick the item, add it as a
// new product (new_product), or say the business does not sell it
// (not_sold, told to the customer with the order). The words of a line
// whose item staff picked or added are kept (order_words, 00830), so the
// next order that says them is matched at once.

// lineThingWords are the words of a line for the thing alone, folded: "3
// crate malt" is "malt".
func lineThingWords(said string) string {
	w := said
	if ls := understanding.Read(said, understanding.Options{}).Items(nil); len(ls) == 1 {
		w = ls[0].Name
	}
	w = strings.Join(strings.Fields(lang.Fold(w)), " ")
	if w == "" || len([]rune(w)) > 120 {
		return ""
	}
	return w
}

// keepOrderWords keeps a line's words for the item staff gave it.
func keepOrderWords(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, words, itemID, by string) error {
	if words == "" || itemID == "" || len(itemID) > 100 {
		return nil
	}
	_, err := tx.Exec(ctx, `INSERT INTO order_words (tenant_id, words, item_id, made_by) VALUES ($1, $2, $3, $4)
		ON CONFLICT (tenant_id, words) DO UPDATE SET item_id = EXCLUDED.item_id, made_by = EXCLUDED.made_by, updated_at = now()`,
		tenant, words, itemID, clipBy(by))
	return err
}

func clipBy(by string) string {
	if r := []rune(by); len(r) > 200 {
		return string(r[:200])
	}
	if by == "" {
		return "staff"
	}
	return by
}

// withOrderWords names, on each line of an order read that names no
// catalogue item, the item its words were given before ("malt" is
// Malta Guinness here), for read.Match to match as the catalogue's own
// name.
func withOrderWords(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, said *read.Said, items []storefront.Item) error {
	var keys []string
	for _, l := range said.Lines {
		if l.Item == "" {
			if k := lineThingWords(l.Words); k != "" {
				keys = append(keys, k)
			}
		}
	}
	if len(keys) == 0 {
		return nil
	}
	rows, err := tx.Query(ctx, `SELECT words, item_id FROM order_words WHERE tenant_id = $1 AND words = ANY($2)`, tenant, keys)
	if err != nil {
		return err
	}
	known := map[string]string{}
	for rows.Next() {
		var w, id string
		if err := rows.Scan(&w, &id); err != nil {
			rows.Close()
			return err
		}
		known[w] = id
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	names := map[string]string{}
	for _, it := range items {
		names[it.ID] = it.Name
		for _, z := range it.Sizes {
			names[z.ID] = z.Name(it)
		}
	}
	for i, l := range said.Lines {
		if l.Item != "" {
			continue
		}
		if name := names[known[lineThingWords(l.Words)]]; name != "" {
			said.Lines[i].Item = name
		}
	}
	return nil
}

// draftNewProduct adds a thing a customer asked for to the business's
// catalogue, on sale at the price staff give, for the draft's line it
// was asked on (that line named nothing); it answers the new item's id.
// Done once for a line, whatever is sent again (the row's key is the
// draft's and the line's).
func (s *Server) draftNewProduct(ctx context.Context, p *Principal, draftID string, c draftChange) (string, error) {
	if !p.Can(PermStorefrontManage) && !p.Can(PermTableEdit) {
		return "", customerSendErr{http.StatusForbidden, "only someone who looks after your page can add products"}
	}
	name := strings.Join(strings.Fields(c.Name), " ")
	if name == "" || len([]rune(name)) > 120 {
		return "", badDraft("a product's name is 1 to 120 characters")
	}
	if c.PriceKobo < 1 || c.PriceKobo > 1_000_000_000 {
		return "", badDraft("a price is more than ₦0")
	}
	var sf storefront.Storefront
	var lineID string
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		d, err := s.draftTx(ctx, tx, p.TenantID, draftID, false)
		if err != nil {
			return err
		}
		if c.Version != d.version {
			return errDraftChanged
		}
		if c.Line < 0 || c.Line >= len(d.body.Lines) {
			return badDraft("no such line")
		}
		if d.body.Lines[c.Line].ItemID != "" {
			return badDraft("that line has its item already")
		}
		read.EnsureIDs(&d.body.Draft)
		lineID = d.body.Lines[c.Line].ID
		sf, err = storefront.Get(ctx, tx, p.TenantID)
		return err
	})
	if errors.Is(err, storefront.ErrNotFound) {
		return "", badDraft("make your page first: its catalogue holds your products")
	}
	if err != nil {
		return "", err
	}
	if sf.CatalogueTable == nil {
		return "", badDraft("make your catalogue first")
	}
	t, err := s.waGetTable(ctx, p.TenantID, *sf.CatalogueTable)
	if err != nil {
		return "", err
	}
	for _, it := range mustCatalogue(ctx, s, p.TenantID) {
		if matchKey(it.Name) == matchKey(name) {
			return "", badDraft(it.Name + " is in your catalogue already: pick it")
		}
	}
	m := sf.CatalogueColumns
	row := map[string]any{m.Name: name}
	if m.Price != "" {
		row[m.Price] = priceCell(c.PriceKobo, m)
	}
	if m.Available != "" {
		row[m.Available] = true
	}
	checked, err := datatables.CheckRow(t.Columns, row, true, false)
	if err != nil {
		return "", badDraft(strings.TrimPrefix(err.Error(), "invalid: "))
	}
	tr, err := s.tableRowsFor(ctx, p.TenantID, t, tablesChatPurpose)
	if err != nil {
		return "", err
	}
	out, err := tr.call(ctx, s, "insert_rows", map[string]any{"table": t.Name, "rows": []any{checked}}, "draft-product:"+draftID+":"+lineID)
	if err != nil {
		return "", err
	}
	rows := rowsOf(out)
	if len(rows) == 0 {
		return "", errors.New("orders: the new product's row was not returned")
	}
	id := ""
	if m, ok := rows[0].(map[string]any); ok && m["id"] != nil {
		id = cell(m["id"])
	}
	if id == "" {
		return "", errors.New("orders: the new product's row has no id")
	}
	if err := s.SyncStorefront(ctx, p.TenantID); err != nil {
		return "", err
	}
	catalogueSyncMu.Lock()
	delete(catalogueSynced, p.TenantID)
	catalogueSyncMu.Unlock()
	return id, nil
}

// mustCatalogue is the catalogue, or none when it cannot be read.
func mustCatalogue(ctx context.Context, s *Server, tenant uuid.UUID) []storefront.Item {
	items, err := s.catalogueFor(ctx, tenant)
	if err != nil {
		return nil
	}
	return items
}
