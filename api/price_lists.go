package api

// Price lists and item links between linked businesses (business links
// L4, §9; engine/links/prices.go). The seller builds price lists on its
// own stock items and shares them with linked buyers; each buyer sees
// its supplier's prices, links its own items to the seller's, and orders
// from the list at those prices.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
)

func (s *Server) priceListRoutes(r chi.Router) {
	manage := s.need(PermStorefrontManage)
	// The seller's.
	r.With(manage).Get("/price-lists", s.listPriceLists)
	r.With(manage, s.tenantWide).Post("/price-lists", s.createPriceList)
	r.With(manage, s.tenantWide).Patch("/price-lists/{id}", s.renamePriceList)
	r.With(manage, s.tenantWide).Delete("/price-lists/{id}", s.deletePriceList)
	r.With(manage, s.tenantWide).Put("/price-lists/{id}/items", s.putPriceListItems)
	r.With(manage, s.tenantWide).Put("/price-lists/{id}/links", s.sharePriceList)
	r.With(manage).Get("/link-prices/{link}", s.getLinkPrices)
	r.With(manage, s.tenantWide).Put("/link-prices/{link}", s.putLinkPrices)
	// The buyer's.
	r.With(s.need(PermTableRead)).Get("/supplier-prices", s.listSupplierPrices)
	r.With(s.need(PermTableRead)).Get("/item-links/{link}", s.listItemLinks)
	r.With(manage, s.tenantWide).Put("/item-links/{link}", s.putItemLink)
	r.With(manage, s.tenantWide).Delete("/item-links/{link}/{item}", s.deleteItemLink)
	r.With(s.need(PermTableEdit), s.tenantWide).Post("/supplier-prices/{link}/order", s.orderFromPrices)
	r.With(s.need(PermTableRead)).Get("/supplier-prices/{link}/checkout", s.sellerCheckout)
}

func priceListParam(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		return id, pgx.ErrNoRows
	}
	return id, nil
}

type priceListsOut struct {
	Lists []links.PriceList `json:"lists"`
}

// mirrorPrices brings each link's prices to its buyer, one link per
// transaction, after the seller's change was written; what fails stays
// on the link worker's list (kind prices) and is tried again.
func (s *Server) mirrorPrices(ctx context.Context, seller uuid.UUID, ls []uuid.UUID) {
	for _, l := range ls {
		if err := db.InTenantTx(context.WithoutCancel(ctx), s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
			return links.MirrorPricesTx(ctx, tx, seller, l)
		}); err != nil {
			s.Logger.Warn("links: mirroring prices", "tenant", seller, "link", l, "err", err)
		}
	}
}

// listPriceLists is GET /v1/price-lists: the business's price lists, their
// items and the links each is shared with.
func (s *Server) listPriceLists(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var out priceListsOut
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out.Lists, err = links.ListsTx(r.Context(), tx, p.TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// createPriceList is POST /v1/price-lists: an empty list, by name.
func (s *Server) createPriceList(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var l links.PriceList
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if l, err = links.CreateListTx(r.Context(), tx, p.TenantID, in.Name, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "price_list.create", l.ID.String(), map[string]any{"name": l.Name})
	}); err != nil {
		s.fail(w, r, linkMessageErr(err))
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"list": l})
}

// renamePriceList is PATCH /v1/price-lists/{id}: its name.
func (s *Server) renamePriceList(w http.ResponseWriter, r *http.Request) {
	id, err := priceListParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	s.priceChange(w, r, "price_list.rename", id.String(), map[string]any{"name": in.Name}, func(tx pgx.Tx, tenant uuid.UUID) ([]uuid.UUID, error) {
		return links.RenameListTx(r.Context(), tx, tenant, id, in.Name)
	})
}

// deletePriceList is DELETE /v1/price-lists/{id}: withdrawn from every
// buyer it was shared with.
func (s *Server) deletePriceList(w http.ResponseWriter, r *http.Request) {
	id, err := priceListParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.priceChange(w, r, "price_list.delete", id.String(), nil, func(tx pgx.Tx, tenant uuid.UUID) ([]uuid.UUID, error) {
		return links.DeleteListTx(r.Context(), tx, tenant, id)
	})
}

// putPriceListItems is PUT /v1/price-lists/{id}/items: the list's items,
// each one of the business's own stock items, with the price a linked
// buyer pays, a minimum quantity and whether it is available.
func (s *Server) putPriceListItems(w http.ResponseWriter, r *http.Request) {
	id, err := priceListParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Items []struct {
			ItemID      string `json:"item_id"`
			PriceKobo   int64  `json:"price_kobo"`
			MinQuantity int    `json:"min_quantity"`
			Available   *bool  `json:"available"`
			// Quantity breaks: lower prices from larger quantities.
			Breaks []links.Break `json:"breaks"`
			// A product sold in sizes and colours: its sizes go on the list
			// with it; these are those with their own price, or off it.
			Sizes []struct {
				ItemID    string `json:"item_id"`
				PriceKobo int64  `json:"price_kobo"`
				Available *bool  `json:"available"`
			} `json:"sizes"`
		} `json:"items"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var own map[string]stock.Item
	var all []stock.Item
	if len(in.Items) > 0 {
		if !s.Stock.Ready() {
			s.stockFail(w, r, errStockOff)
			return
		}
		_, items, err := s.stockItems(r.Context(), p.TenantID)
		if err != nil {
			s.stockFail(w, r, err)
			return
		}
		own, all = map[string]stock.Item{}, items
		for _, it := range items {
			own[it.ID] = it
		}
	}
	// What it held: for what is gone since, and the diary line
	// (chat_changes.go).
	var before links.PriceList
	held := map[string]bool{}
	_ = s.tx(r, func(tx pgx.Tx) error {
		lists, err := links.ListsTx(r.Context(), tx, p.TenantID)
		for _, l := range lists {
			if l.ID == id {
				before = l
			}
		}
		return err
	})
	for _, it := range before.Items {
		held[it.ItemID] = true
	}
	list := make([]links.PriceItem, 0, len(in.Items))
	for _, x := range in.Items {
		it, ok := own[x.ItemID]
		switch {
		case !ok && held[x.ItemID]:
			continue // on the list, and removed from the catalogue since: off it now
		case !ok:
			s.fail(w, r, fmt.Errorf("%w: %q is not one of your items", errBadRequest, x.ItemID))
			return
		case it.Material:
			s.fail(w, r, fmt.Errorf("%w: %s is not sold: only products go on a price list", errBadRequest, it.Name))
			return
		case it.VariantOf != "":
			s.fail(w, r, fmt.Errorf("%w: %s is a size or colour: put its product on the list, and its sizes and colours come with it", errBadRequest, it.Name))
			return
		}
		pi := links.PriceItem{ItemID: it.ID, Name: it.Name, Unit: it.Unit, Category: it.Category, Description: it.Description, PriceKobo: x.PriceKobo, MinQuantity: max(1, x.MinQuantity), Available: true, Breaks: x.Breaks, Hidden: !onLists(it)}
		if x.Available != nil {
			pi.Available = *x.Available
		}
		if it.HasSizes() {
			pi.Choices, pi.Sizes = listSizesOf(it, all)
			// A product with sizes keeps no stock item of its own, so no
			// unit: its sizes' unit is the list's.
			for _, z := range all {
				if pi.Unit == "" && z.VariantOf == it.ID && z.Unit != "" {
					pi.Unit = z.Unit
				}
			}
			at := map[string]int{}
			for i, z := range pi.Sizes {
				at[z.ItemID] = i
			}
			for _, z := range x.Sizes {
				i, ok := at[z.ItemID]
				if !ok {
					s.fail(w, r, fmt.Errorf("%w: %q is not one of %s's sizes and colours on sale", errBadRequest, z.ItemID, it.Name))
					return
				}
				if z.PriceKobo < 0 {
					s.fail(w, r, fmt.Errorf("%w: a price is 0 or more", errBadRequest))
					return
				}
				pi.Sizes[i].PriceKobo = z.PriceKobo
				if z.Available != nil {
					pi.Sizes[i].Available = *z.Available
				}
			}
		} else if len(x.Sizes) > 0 {
			s.fail(w, r, fmt.Errorf("%w: %s is not sold in sizes and colours", errBadRequest, it.Name))
			return
		}
		list = append(list, pi)
	}
	if s.priceChange(w, r, "price_list.items", id.String(), map[string]any{"items": len(list)}, func(tx pgx.Tx, tenant uuid.UUID) ([]uuid.UUID, error) {
		return links.SetListItemsTx(r.Context(), tx, tenant, id, list)
	}) {
		s.diaryChange(r.Context(), p, priceListWords(before, list))
	}
}

// priceListWords is a price list's change as a diary line: its first
// changed price and how many more, else how many items it holds.
func priceListWords(before links.PriceList, after []links.PriceItem) string {
	was := map[string]int64{}
	for _, it := range before.Items {
		was[it.ItemID] = it.PriceKobo
	}
	var changes []string
	for _, it := range after {
		if old, ok := was[it.ItemID]; ok && old != it.PriceKobo {
			changes = append(changes, fmt.Sprintf("%s %s → %s", it.Name, naira(old), naira(it.PriceKobo)))
		}
	}
	name := before.Name
	if name == "" {
		name = "saved"
	}
	switch {
	case len(changes) == 1:
		return fmt.Sprintf("Price list %s: %s", name, changes[0])
	case len(changes) > 1:
		return fmt.Sprintf("Price list %s: %s, and %d more", name, changes[0], len(changes)-1)
	case len(after) != len(before.Items):
		if len(after) == 1 {
			return fmt.Sprintf("Price list %s now holds 1 item", name)
		}
		return fmt.Sprintf("Price list %s now holds %d items", name, len(after))
	}
	return ""
}

// sharePriceList is PUT /v1/price-lists/{id}/links: the linked buyers it
// is shared with, exactly (a link has one list: one shared with another
// moves here; one not named is withdrawn).
func (s *Server) sharePriceList(w http.ResponseWriter, r *http.Request) {
	id, err := priceListParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Links []uuid.UUID `json:"links"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Links == nil {
		in.Links = []uuid.UUID{}
	}
	p := principalFrom(r.Context())
	s.priceChange(w, r, "price_list.share", id.String(), map[string]any{"links": in.Links}, func(tx pgx.Tx, tenant uuid.UUID) ([]uuid.UUID, error) {
		return links.ShareListTx(r.Context(), tx, tenant, id, in.Links, p.Actor())
	})
}

// priceChange writes a seller's change and its audit, answers the lists,
// and brings the changed links' prices to their buyers.
func (s *Server) priceChange(w http.ResponseWriter, r *http.Request, action, target string, detail map[string]any, fn func(pgx.Tx, uuid.UUID) ([]uuid.UUID, error)) bool {
	p := principalFrom(r.Context())
	var changed []uuid.UUID
	var out priceListsOut
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if changed, err = fn(tx, p.TenantID); err != nil {
			return err
		}
		if err := auditTx(r, tx, action, target, detail); err != nil {
			return err
		}
		out.Lists, err = links.ListsTx(r.Context(), tx, p.TenantID)
		return err
	}); err != nil {
		s.fail(w, r, linkMessageErr(err))
		return false
	}
	s.mirrorPrices(r.Context(), p.TenantID, changed)
	writeJSON(w, http.StatusOK, out)
	return true
}

type linkPricesOut struct {
	Link  uuid.UUID         `json:"link"`
	List  string            `json:"list,omitempty"`
	Items []links.PriceItem `json:"items"`
}

// getLinkPrices is GET /v1/link-prices/{link}: what one linked buyer sees,
// its own prices marked.
func (s *Server) getLinkPrices(w http.ResponseWriter, r *http.Request) {
	link, err := linkParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	out := linkPricesOut{Link: link, Items: []links.PriceItem{}}
	if err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := links.GetTx(r.Context(), tx, link); err != nil {
			return err
		}
		name, items, ok, err := links.LinkPricesTx(r.Context(), tx, p.TenantID, link)
		if ok {
			out.List, out.Items = name, items
			err = links.ListPricesTx(r.Context(), tx, p.TenantID, link, items)
		}
		return err
	}); err != nil {
		s.fail(w, r, linkMessageErr(err))
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// putLinkPrices is PUT /v1/link-prices/{link}: one linked buyer's own
// prices ({prices: {item: kobo}}; none for the list's).
func (s *Server) putLinkPrices(w http.ResponseWriter, r *http.Request) {
	link, err := linkParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Prices map[string]int64 `json:"prices"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	out := linkPricesOut{Link: link, Items: []links.PriceItem{}}
	// What the prices were, and who the buyer is, for the diary line: read
	// on their own, so a failure here never touches the save.
	var before []links.PriceItem
	var buyer string
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if _, before, _, err = links.LinkPricesTx(r.Context(), tx, p.TenantID, link); err != nil {
			return err
		}
		l, err := links.GetTx(r.Context(), tx, link)
		buyer = l.Name
		return err
	}); err != nil {
		before, buyer = nil, ""
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := links.SetOverridesTx(r.Context(), tx, p.TenantID, link, in.Prices, p.Actor()); err != nil {
			return err
		}
		if err := auditTx(r, tx, "price_list.link_prices", link.String(), map[string]any{"prices": len(in.Prices)}); err != nil {
			return err
		}
		name, items, ok, err := links.LinkPricesTx(r.Context(), tx, p.TenantID, link)
		if ok {
			out.List, out.Items = name, items
			err = links.ListPricesTx(r.Context(), tx, p.TenantID, link, items)
		}
		return err
	}); err != nil {
		s.fail(w, r, linkMessageErr(err))
		return
	}
	s.mirrorPrices(r.Context(), p.TenantID, []uuid.UUID{link})
	if buyer != "" {
		s.diaryChange(r.Context(), p, linkPriceWords(before, out.Items, buyer)...)
	}
	writeJSON(w, http.StatusOK, out)
}

// linkPriceWords are the diary lines for a buyer's own prices changed:
// "Price of Rice for Ada's Kitchen: ₦76,000 → ₦78,000".
func linkPriceWords(before, after []links.PriceItem, buyer string) []string {
	was := map[string]int64{}
	for _, it := range before {
		was[it.ItemID] = it.PriceKobo
	}
	var out []string
	for _, it := range after {
		if old, ok := was[it.ItemID]; ok && old != it.PriceKobo {
			out = append(out, fmt.Sprintf("Price of %s for %s: %s → %s", it.Name, buyer, naira(old), naira(it.PriceKobo)))
		}
	}
	return out
}

type supplierPricesOut struct {
	Suppliers []links.SupplierPrices `json:"suppliers"`
	// Of one link asked for (?link=): whether we are connected with it, at
	// our own prices; and Closed, that it takes no orders of ours now.
	Connected *bool `json:"connected,omitempty"`
	Closed    bool  `json:"closed,omitempty"`
}

// listSupplierPrices is GET /v1/supplier-prices: the prices linked
// suppliers share with the business (?link= for one).
func (s *Server) listSupplierPrices(w http.ResponseWriter, r *http.Request) {
	var link uuid.UUID
	if v := r.URL.Query().Get("link"); v != "" {
		var err error
		if link, err = uuid.Parse(v); err != nil {
			s.fail(w, r, fmt.Errorf("%w: link is a link's id", errBadRequest))
			return
		}
	}
	p := principalFrom(r.Context())
	var out supplierPricesOut
	if link != uuid.Nil {
		l, open, err := s.freshShop(r.Context(), p, link)
		if err != nil && !errors.Is(err, links.ErrNotFound) {
			s.fail(w, r, linkErr(err))
			return
		}
		if err == nil {
			// Said both ways: left out, it reads as connected.
			connected := l.State == links.Active && l.Connected
			out.Connected, out.Closed = &connected, !open
		}
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out.Suppliers, err = links.SupplierPricesTx(r.Context(), tx, p.TenantID, link)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// listItemLinks is GET /v1/item-links/{link}: what the business
// remembers of each of a linked supplier's items (what a business buys
// §6): how it is treated, its stock item and uses, its label.
func (s *Server) listItemLinks(w http.ResponseWriter, r *http.Request) {
	link, err := linkParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var out []stock.Remembered
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, err = stock.ItemLinksTx(r.Context(), tx, p.TenantID, link)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"item_links": out})
}

// putItemLink is PUT /v1/item-links/{link}: {seller_item_id, treatment,
// stock_item_id, uses, label_id}: how to treat a linked supplier's item
// from now on (on its price list, or seller_item naming it); item_id, one
// of the business's own items (a product or a material), says: added to
// its stock item. Orders drafted after it are filled from it; nothing
// drafted or received before changes.
func (s *Server) putItemLink(w http.ResponseWriter, r *http.Request) {
	link, err := linkParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		SellerItemID string `json:"seller_item_id"`
		SellerItem   string `json:"seller_item"`
		ItemID       string `json:"item_id"`
		stock.LineChoice
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var own stock.Item
	if in.ItemID != "" && in.Treatment == "" {
		var err error
		if own, err = s.ownItem(r.Context(), p.TenantID, in.ItemID); err != nil {
			s.stockFail(w, r, err)
			return
		}
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := links.GetTx(r.Context(), tx, link); err != nil {
			return err
		}
		if own.ID != "" {
			l, err := stock.LineOf(r.Context(), tx, p.TenantID, own, 1, nil, p.Actor())
			if err != nil {
				return err
			}
			in.Treatment, in.StockItemID, in.Uses = l.Treatment, l.StockItemID, l.Uses
		}
		name := in.SellerItem
		if theirs, err := sellerItemOn(r.Context(), tx, p.TenantID, link, in.SellerItemID); err == nil {
			name = theirs.Name
		} else if strings.TrimSpace(name) == "" {
			return err
		}
		if err := stock.SetItemLinkTx(r.Context(), tx, p.TenantID, link, in.SellerItemID, name, in.LineChoice, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "item_link.set", link.String(), map[string]any{"seller_item": in.SellerItemID, "treatment": in.Treatment})
	}); err != nil {
		s.purchaseFail(w, r, linkMessageErr(err))
		return
	}
	s.listItemLinks(w, r)
}

// deleteItemLink is DELETE /v1/item-links/{link}/{item}: forgets a linked
// supplier's item (by its id); its next order asks again.
func (s *Server) deleteItemLink(w http.ResponseWriter, r *http.Request) {
	link, err := linkParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	item := chi.URLParam(r, "item")
	p := principalFrom(r.Context())
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := stock.ClearItemLinkTx(r.Context(), tx, p.TenantID, link, item, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "item_link.remove", link.String(), map[string]any{"seller_item": item})
	}); err != nil {
		s.purchaseFail(w, r, linkMessageErr(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ownItem is one of the business's own stock items.
func (s *Server) ownItem(ctx context.Context, tenant uuid.UUID, id string) (stock.Item, error) {
	if !s.Stock.Ready() {
		return stock.Item{}, errStockOff
	}
	_, items, err := s.stockItems(ctx, tenant)
	if err != nil {
		return stock.Item{}, err
	}
	for _, it := range items {
		if it.ID == id {
			return it, nil
		}
	}
	return stock.Item{}, errNoItem
}

// sellerItemOn is an item on the price list a linked supplier shares with
// the business in scope.
func sellerItemOn(ctx context.Context, tx pgx.Tx, tenant, link uuid.UUID, id string) (links.PriceItem, error) {
	got, err := links.SupplierPricesTx(ctx, tx, tenant, link)
	if err != nil {
		return links.PriceItem{}, err
	}
	for _, p := range got {
		for _, it := range p.Items {
			if it.ItemID == id {
				return it, nil
			}
		}
	}
	return links.PriceItem{}, fmt.Errorf("%w: that is not on their price list", links.ErrInvalid)
}

// orderLineIn is a line ordered from a supplier's price list: its item,
// how many, and how the business treats it (what a business buys §6):
// as said (treatment, with a stock item and uses for stock, a label, and
// track_many to put more than 50 on Things we have), or added to the
// stock of one of its own items (item_id: a product, or a material),
// else as remembered, else as suggested.
type orderLineIn struct {
	SellerItemID string `json:"seller_item_id"`
	Quantity     int64  `json:"quantity"`
	ItemID       string `json:"item_id"`
	// PriceKobo is the buyer's offered price for the line (an offer,
	// chat tools phase 7); none: the supplier's.
	PriceKobo int64 `json:"price_kobo"`
	// SeenPriceKobo is the supplier's price the buyer was shown for one
	// (docs/spec/storefronts.md, "Prices at once"): charged when it was
	// the supplier's price within the last two hours, unless the price now
	// is lower.
	SeenPriceKobo *int64 `json:"seen_price_kobo,omitempty"`
	stock.LineChoice
	// suggest is one of the business's own items the line is guessed to
	// add to (an item of the same name), used when it has no memory of
	// the supplier's item, and not remembered.
	suggest string
}

// sameNamed is the one own item of a name (a product or a material), or
// "" when none or several are.
func sameNamed(items []stock.Item, name string) string {
	var same []string
	for _, o := range items {
		if !o.HasSizes() && strings.EqualFold(strings.TrimSpace(o.Name), strings.TrimSpace(name)) {
			same = append(same, o.ID)
		}
	}
	if len(same) == 1 {
		return same[0]
	}
	return ""
}

// dealIn is an offer on an order from a price list (chat tools phase 7):
// the lines' own prices, or a total spread over them.
type dealIn struct {
	Offer     bool  `json:"offer"`
	TotalKobo int64 `json:"total_kobo"`
}

// errUnlinkedItem names a price-list item no own item is linked to yet.
type errUnlinkedItem struct{ Item links.PriceItem }

func (e errUnlinkedItem) Error() string {
	return fmt.Sprintf("say which of your items %s is", e.Item.Name)
}

// draftFromPricesTx drafts a purchase order to a linked supplier from its
// price list, in the business in scope: each line at the list's price, at
// least its minimum, while available; each line's own item from the item
// link, or the one named (then linked). It answers the order, drafted.
func (s *Server) draftFromPricesTx(ctx context.Context, tx pgx.Tx, p *Principal, link uuid.UUID, in []orderLineIn, own map[string]stock.Item, note, key string, deal ...dealIn) (stock.Purchase, error) {
	if len(deal) > 0 && deal[0].Offer {
		if _, err := links.ConnectedTx(ctx, tx, link); err != nil {
			return stock.Purchase{}, err
		}
	}
	got, err := links.SupplierPricesTx(ctx, tx, p.TenantID, link)
	if err != nil {
		return stock.Purchase{}, err
	}
	if len(got) == 0 {
		return stock.Purchase{}, fmt.Errorf("%w: they share no price list with you", links.ErrState)
	}
	// A product sold in sizes and colours is ordered by its sizes: each a
	// line of its own, its minimum and its quantity prices counted on the
	// product's sizes together.
	listed := links.Flat(got[0].Items)
	products := map[string]links.PriceItem{}
	for _, it := range got[0].Items {
		products[it.ItemID] = it
	}
	together := map[string]int64{}
	for _, l := range in {
		if it, ok := listed[l.SellerItemID]; ok {
			together[links.ProductOf(it)] += l.Quantity
		}
	}
	var supplier uuid.UUID
	err = tx.QueryRow(ctx, `SELECT id FROM suppliers WHERE tenant_id = $1 AND link_id = $2 AND retired_at IS NULL ORDER BY created_at LIMIT 1`, p.TenantID, link).Scan(&supplier)
	if errors.Is(err, pgx.ErrNoRows) {
		return stock.Purchase{}, fmt.Errorf("%w: mark %s as a supplier on Taskiem on the Suppliers page first", links.ErrState, got[0].Business)
	}
	if err != nil {
		return stock.Purchase{}, err
	}
	if err := checkPriceLines(got[0].Items, in); err != nil {
		return stock.Purchase{}, err
	}
	lines := make([]stock.PurchaseLine, 0, len(in))
	var notes []string
	for _, l := range in {
		it := listed[l.SellerItemID]
		// The quantity's price: a quantity break once reached (phase 7);
		// the price the buyer was shown, kept when it was the supplier's
		// in the last two hours (a lower one now wins).
		cost := links.PriceAt(it, together[links.ProductOf(it)])
		was := false
		if l.SeenPriceKobo != nil && *l.SeenPriceKobo > 0 && *l.SeenPriceKobo < cost {
			if was, err = storefront.PriceWas(ctx, tx, p.TenantID, links.MirrorPriceKeyAt(link, it, together[links.ProductOf(it)]), *l.SeenPriceKobo, storefront.SeenPriceKept); err != nil {
				return stock.Purchase{}, err
			}
		}
		cost, changed := storefront.SeenPrice(l.SeenPriceKobo, cost, was)
		if changed {
			notes = append(notes, it.Name+" is now "+storefront.FormatNaira(cost))
		}
		line := stock.PurchaseLine{Item: it.Name, Unit: it.Unit, Quantity: l.Quantity, CostKobo: cost,
			SellerItemID: it.ItemID, TrackMany: l.TrackMany}
		switch {
		case l.Treatment != "":
			line.Treatment, line.StockItemID, line.Uses, line.LabelID = l.Treatment, l.StockItemID, l.Uses, l.LabelID
		case l.ItemID != "":
			o, ok := own[l.ItemID]
			if !ok {
				return stock.Purchase{}, fmt.Errorf("%w: %q is not one of your items", links.ErrInvalid, l.ItemID)
			}
			to, err := stock.LineOf(ctx, tx, p.TenantID, o, l.Quantity, &line.CostKobo, p.Actor())
			if err != nil {
				return stock.Purchase{}, err
			}
			line.Treatment, line.StockItemID, line.Uses, line.LabelID = to.Treatment, to.StockItemID, to.Uses, l.LabelID
		case l.suggest != "":
			if o, ok := own[l.suggest]; ok && o.StockItemID != "" {
				sid := uuid.MustParse(o.StockItemID)
				line.Treatment, line.StockItemID, line.Uses, line.Suggested = stock.AddToStock, &sid, max(o.Uses, 1), true
			}
		}
		lines = append(lines, line)
	}
	offer := len(deal) > 0 && deal[0].Offer
	if offer {
		// An offer: the buyer's own prices for the lines, or its total
		// spread over them; the supplier's prices are what it is against.
		if deal[0].TotalKobo > 0 {
			prices, qs := make([]int64, len(lines)), make([]int64, len(lines))
			for i, l := range lines {
				prices[i], qs[i] = l.CostKobo, l.Quantity
			}
			spread, err := links.SpreadTotal(prices, qs, deal[0].TotalKobo)
			if err != nil {
				return stock.Purchase{}, err
			}
			for i := range lines {
				lines[i].CostKobo = spread[i]
			}
		} else {
			for i, l := range in {
				if l.PriceKobo > 0 {
					lines[i].CostKobo = l.PriceKobo
				}
			}
		}
		for _, l := range lines {
			if l.CostKobo < 1 || l.CostKobo > 100000000000 {
				return stock.Purchase{}, fmt.Errorf("%w: %s needs a price", links.ErrInvalid, l.Item)
			}
		}
	}
	if len(notes) > 0 {
		// A note on the order: what it is priced at other than shown.
		note = strings.TrimSpace(note + "\n" + strings.Join(notes, ". ") + ".")
	}
	x, err := stock.DraftTx(ctx, tx, p.TenantID, stock.DraftIn{Supplier: supplier, Lines: lines, Note: note, Actor: p.Actor(), Key: key})
	if err != nil || !offer {
		return x, err
	}
	// Sent, it reaches the supplier at these prices (links.WriteOrderTx).
	_, err = tx.Exec(ctx, `UPDATE purchase_orders SET offer = true WHERE id = $1`, x.ID)
	x.Offer = true
	return x, err
}

// checkPriceLines is what an order's lines from a price list are short
// of, before anything is written: each on the list and available now, a
// whole number, and at least its minimum (a product's sizes counted
// together).
func checkPriceLines(items []links.PriceItem, in []orderLineIn) error {
	if len(in) == 0 {
		return fmt.Errorf("%w: an order has at least one line", links.ErrInvalid)
	}
	listed := links.Flat(items)
	products := map[string]links.PriceItem{}
	for _, it := range items {
		products[it.ItemID] = it
	}
	together := map[string]int64{}
	for _, l := range in {
		if it, ok := listed[l.SellerItemID]; ok {
			together[links.ProductOf(it)] += l.Quantity
		}
	}
	for _, l := range in {
		it, ok := listed[l.SellerItemID]
		switch {
		case !ok:
			if p, ok := products[l.SellerItemID]; ok && len(p.Choices) > 0 {
				return fmt.Errorf("%w: %s comes in sizes and colours: choose them in your chat with them on Taskiem, where each size has its box", links.ErrInvalid, p.Name)
			}
			return fmt.Errorf("%w: that is not on their price list", links.ErrInvalid)
		case l.Quantity < 1:
			return fmt.Errorf("%w: order a whole number of %s", links.ErrInvalid, it.Name)
		case !it.Available:
			return fmt.Errorf("%w: %s is not available now", links.ErrInvalid, it.Name)
		case it.VariantOf == "" && l.Quantity < int64(it.MinQuantity):
			return fmt.Errorf("%w: order at least %d of %s", links.ErrInvalid, it.MinQuantity, it.Name)
		case it.VariantOf != "" && together[it.VariantOf] < int64(products[it.VariantOf].MinQuantity):
			return fmt.Errorf("%w: order at least %d of %s, its sizes and colours together", links.ErrInvalid,
				products[it.VariantOf].MinQuantity, products[it.VariantOf].Name)
		}
	}
	return nil
}

// buyerItems are the business's own items, for the lines of an order to a
// linked supplier: none for a business that keeps no stock here, which
// buys all the same (its lines recorded, or put on Things we have).
func (s *Server) buyerItems(ctx context.Context, tenant uuid.UUID) ([]stock.Item, error) {
	_, items, err := s.stockItems(ctx, tenant)
	if errors.Is(err, errStockOff) {
		return nil, nil
	}
	return items, err
}

// orderFromPrices is POST /v1/supplier-prices/{link}/order, with an
// Idempotency-Key: a purchase order drafted from a linked supplier's
// price list ({lines: [{seller_item_id, quantity, item_id}], note}), at
// its prices; sent as any order is (POST /v1/stock/purchases/{id}/send).
// A line whose item is not linked to one of the business's own names it
// (422, item: the supplier's item) unless item_id says which, which then
// links it.
func (s *Server) orderFromPrices(w http.ResponseWriter, r *http.Request) {
	if !s.purchasesReady(w) {
		return
	}
	link, err := linkParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	key, err := requiredKey(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Lines []orderLineIn `json:"lines"`
		Note  string        `json:"note"`
		dealIn
		// How it is had, from what the seller offers (orderChoiceIn).
		orderChoiceIn
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.cleanChoice(&in.orderChoiceIn); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	// Not connected, their shop must take orders of ours now, at its prices
	// as they are now.
	if l, open, err := s.freshShop(r.Context(), p, link); err == nil && !l.Connected && !open {
		s.fail(w, r, linkErr(links.ErrClosed))
		return
	}
	items, err := s.buyerItems(r.Context(), p.TenantID)
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	// A supplier's size: the buyer's own size of the same values, added
	// to the buyer's product when it lacks it (trade_sizes.go).
	audit := func(tx pgx.Tx, action, target string, detail map[string]any) error {
		return auditTx(r, tx, action, target, detail)
	}
	lines, err := s.resolveSizeLines(r.Context(), p, audit, link, in.Lines, "prices-"+key)
	var differ errSizesDiffer
	var first errSizesFirst
	switch {
	case errors.As(err, &differ):
		writeJSON(w, http.StatusConflict, map[string]any{"error": differ.Error(), "code": "sizes_differ"})
		return
	case errors.As(err, &first):
		writeJSON(w, http.StatusConflict, map[string]any{"error": first.Error(), "code": "sizes_first"})
		return
	}
	if err == nil && len(lines) > 0 {
		if items, err = s.buyerItems(r.Context(), p.TenantID); err != nil {
			s.stockFail(w, r, err)
			return
		}
	}
	own := map[string]stock.Item{}
	for _, it := range items {
		own[it.ID] = it
	}
	var x stock.Purchase
	if err == nil {
		err = s.tx(r, func(tx pgx.Tx) error {
			var err error
			x, err = s.draftFromPricesTx(r.Context(), tx, p, link, lines, own, strings.TrimSpace(in.Note), "prices-"+key, in.dealIn)
			if err != nil {
				return err
			}
			return s.applyChoiceTx(r, tx, p.TenantID, link, &x, in.orderChoiceIn)
		})
	}
	var unlinked errUnlinkedItem
	switch {
	case errors.As(err, &unlinked):
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": unlinked.Error(), "code": "item_unlinked", "item": unlinked.Item})
		return
	case errors.Is(err, stock.ErrPurchase), errors.Is(err, stock.ErrNoSupplier), errors.Is(err, stock.ErrTrackAsk), errors.Is(err, stock.ErrTrackTooMany):
		s.purchaseFail(w, r, err)
		return
	case errors.Is(err, links.ErrInvalid), errors.Is(err, links.ErrState):
		s.fail(w, r, orderErr(err))
		return
	case err != nil:
		s.fail(w, r, linkMessageErr(err))
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"purchase": x})
}
