package api

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/orders/read"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/understanding"
	"github.com/israel-duff/taskiem/engine/whatsapp"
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

// learnable reports whether a line's words may name an item learnt for
// them: not only a unit or everyday words ("cartons", "the one"), and not
// a delivery area's key (order_zones.go keeps those as "zone <place>").
func learnable(words string) bool {
	return words != "" && !strings.HasPrefix(words, "zone ") && !understanding.Plain(words)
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

// withOrderWords puts, on each line of an order read that names no
// catalogue item, the item its words were given before ("malt" is Malta
// Guinness here), for read.Match to use only when the catalogue's own
// names fit none of the words or several, and only while that item is on
// sale: a product added since that the words name is still matched, or
// asked about.
func withOrderWords(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, said *read.Said, items []storefront.Item) error {
	var keys []string
	for _, l := range said.Lines {
		if l.Item == "" {
			if k := lineThingWords(l.Words); learnable(k) {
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
	for i, l := range said.Lines {
		if l.Item != "" {
			continue
		}
		if k := lineThingWords(l.Words); learnable(k) {
			said.Lines[i].Learned = known[k]
		}
	}
	return nil
}

// forgetWordsRe reads "forget order words zobo".
var forgetWordsRe = regexp.MustCompile(`(?i)^\s*forget\s+(?:the\s+)?order\s+words?\s+["“']?(.+?)["”']?\s*[.!]?\s*$`)

// waForgetOrderWords answers "forget order words zobo": the item staff
// gave those words is no longer put on orders that say them; they are
// matched by the catalogue's names again. False when the words are not
// that.
func (s *Server) waForgetOrderWords(ctx context.Context, c *chat, text string) (bool, error) {
	// "forget zone Yaba": the delivery area kept for a place.
	if done, err := s.waForgetZone(ctx, c, text); done || err != nil {
		return done, err
	}
	m := forgetWordsRe.FindStringSubmatch(text)
	if m == nil || c.tenant.ID == uuid.Nil || c.p == nil {
		return false, nil
	}
	if !c.p.Can(PermTableEdit) && !c.p.Can(PermStorefrontManage) {
		return true, c.say(ctx, s, c.t("wa.stock.denied", "org", c.tenant.Name))
	}
	said := strings.TrimSpace(m[1])
	var keys []string
	for _, k := range []string{strings.Join(strings.Fields(lang.Fold(said)), " "), lineThingWords(said)} {
		if k != "" && !strings.HasPrefix(k, "zone ") {
			keys = append(keys, k)
		}
	}
	var gone int64
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `DELETE FROM order_words WHERE tenant_id = $1 AND words = ANY($2)`, c.tenant.ID, keys)
		gone = tag.RowsAffected()
		return err
	}); err != nil {
		return true, err
	}
	if gone == 0 {
		return true, c.say(ctx, s, c.t("wa.order_words.none", "words", whatsapp.SafeText(said)))
	}
	return true, c.say(ctx, s, c.t("wa.order_words.forgot", "words", whatsapp.SafeText(said)))
}

// forgetZoneRe reads "forget zone Yaba", "forget the delivery area for
// Lekki".
var forgetZoneRe = regexp.MustCompile(`(?i)^\s*forget\s+(?:the\s+)?(?:delivery\s+)?(?:zone|area)\s+(?:for\s+|of\s+)?["“']?(.+?)["”']?\s*[.!]?\s*$`)

// waForgetZone answers "forget zone Yaba": the delivery area staff gave
// that place (order_zones.go keeps it as "zone <place>") is no longer
// given to its addresses; they get the area their place's name says
// again. The place is read as the address reader reads it ("V.I." is
// Victoria Island), else kept as written. False when the words are not
// that.
func (s *Server) waForgetZone(ctx context.Context, c *chat, text string) (bool, error) {
	m := forgetZoneRe.FindStringSubmatch(text)
	if m == nil || c.tenant.ID == uuid.Nil || c.p == nil {
		return false, nil
	}
	if !c.p.Can(PermTableEdit) && !c.p.Can(PermStorefrontManage) {
		return true, c.say(ctx, s, c.t("wa.stock.denied", "org", c.tenant.Name))
	}
	place := strings.TrimSpace(m[1])
	keys := []string{zoneKey(place)}
	if ad, ok := understanding.ReadAddressCued(place); ok && ad.Area != "" {
		keys = append(keys, zoneKey(ad.Area))
	}
	var gone int64
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `DELETE FROM order_words WHERE tenant_id = $1 AND words = ANY($2)`, c.tenant.ID, keys)
		gone = tag.RowsAffected()
		return err
	}); err != nil {
		return true, err
	}
	if gone == 0 {
		return true, c.say(ctx, s, c.t("wa.order_words.zone_none", "place", whatsapp.SafeText(place)))
	}
	return true, c.say(ctx, s, c.t("wa.order_words.zone_forgot", "place", whatsapp.SafeText(place)))
}

// draftNewProduct adds a thing a customer asked for to the business's
// catalogue, on sale at the price staff give, for the draft's line it
// was asked on (that line named nothing); it answers the new item's id
// and the line's. Done once for a line, whatever is sent again (the
// row's key is the draft's and the line's): sent again once it is made
// (the line not filled, the order having moved on meanwhile), the
// product of that name is the one put on the line, not refused.
func (s *Server) draftNewProduct(ctx context.Context, p *Principal, draftID string, c draftChange) (string, string, error) {
	if !p.Can(PermStorefrontManage) && !p.Can(PermTableEdit) {
		return "", "", customerSendErr{http.StatusForbidden, "only someone who looks after your page can add products"}
	}
	name := strings.Join(strings.Fields(c.Name), " ")
	if name == "" || len([]rune(name)) > 120 {
		return "", "", badDraft("a product's name is 1 to 120 characters")
	}
	if c.PriceKobo < 1 || c.PriceKobo > maxPriceKobo {
		return "", "", badDraft(priceRange)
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
		if c.Line == ownLine {
			// A line of staff's own, added at the end once the product is
			// made: kept apart from any other line's by its name.
			if len(d.body.Lines) >= read.MaxLines {
				return badDraft(fmt.Sprintf("an order has up to %d lines", read.MaxLines))
			}
			if d.status != "open" && d.status != "asked" {
				return customerSendErr{http.StatusConflict, "this order is " + d.status + "; it cannot be changed"}
			}
		} else {
			if c.Line < 0 || c.Line >= len(d.body.Lines) {
				return badDraft("no such line")
			}
			if d.body.Lines[c.Line].ItemID != "" {
				return badDraft("that line has its item already")
			}
			read.EnsureIDs(&d.body.Draft)
			lineID = d.body.Lines[c.Line].ID
		}
		sf, err = storefront.Get(ctx, tx, p.TenantID)
		return err
	})
	if errors.Is(err, storefront.ErrNotFound) {
		return "", "", badDraft("make your page first: its catalogue holds your products")
	}
	if err != nil {
		return "", "", err
	}
	if sf.CatalogueTable == nil {
		return "", "", badDraft("make your catalogue first")
	}
	t, err := s.waGetTable(ctx, p.TenantID, *sf.CatalogueTable)
	if err != nil {
		return "", "", err
	}
	for _, it := range mustCatalogue(ctx, s, p.TenantID) {
		if matchKey(it.Name) == matchKey(name) {
			// Made already (this sent again), or there all along: the line
			// still names nothing, so it is the one put on it.
			return it.ID, lineID, nil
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
		return "", "", badDraft(strings.TrimPrefix(err.Error(), "invalid: "))
	}
	tr, err := s.tableRowsFor(ctx, p.TenantID, t, tablesChatPurpose)
	if err != nil {
		return "", "", err
	}
	out, err := tr.call(ctx, s, "insert_rows", map[string]any{"table": t.Name, "rows": []any{checked}}, "draft-product:"+draftID+":"+cmp.Or(lineID, "own-"+ownKey(name)))
	if err != nil {
		return "", "", err
	}
	rows := rowsOf(out)
	if len(rows) == 0 {
		return "", "", errors.New("orders: the new product's row was not returned")
	}
	id := ""
	if m, ok := rows[0].(map[string]any); ok && m["id"] != nil {
		id = cell(m["id"])
	}
	if id == "" {
		return "", "", errors.New("orders: the new product's row has no id")
	}
	if err := s.SyncStorefront(ctx, p.TenantID); err != nil {
		return "", "", err
	}
	catalogueSyncMu.Lock()
	delete(catalogueSynced, p.TenantID)
	catalogueSyncMu.Unlock()
	return id, lineID, nil
}

// ownKey names a line of staff's own by its product's name, for the
// table's idempotency key (no spaces or other words there).
func ownKey(name string) string {
	sum := sha256.Sum256([]byte(matchKey(name)))
	return hex.EncodeToString(sum[:8])
}

// mustCatalogue is the catalogue, or none when it cannot be read.
func mustCatalogue(ctx context.Context, s *Server, tenant uuid.UUID) []storefront.Item {
	items, err := s.catalogueFor(ctx, tenant)
	if err != nil {
		return nil
	}
	return items
}
