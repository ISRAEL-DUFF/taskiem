package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/schools"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/templates"
)

// Business areas (docs/spec/business-areas.md): which parts of Taskiem a
// business uses. An area that is off is refused here, centrally, for every
// route under its paths, so a route added later cannot be forgotten; the
// web app also hides it. Nothing is deleted when an area goes off.

// areaPaths say which area each route family belongs to. The longest
// matching prefix wins, so /v1/storefront/orders is Orders although
// /v1/storefront is the shop. The Schools area is refused by the schools
// package itself, and everything not listed is always on.
var areaPaths = []struct {
	prefix string
	area   areas.Area
}{
	{"/v1/storefront/orders", areas.Orders},
	{"/v1/trade-orders", areas.Orders},
	{"/v1/customer-chats", areas.Orders},
	{"/v1/customer-sales", areas.Orders}, // a customer's sales with no thread, as their thread's (sales.go)
	{"/v1/customers", areas.Orders},      // the chat link customers start conversations from (customer_links.go)
	{"/v1/order-drafts", areas.Orders},
	{"/v1/orders", areas.Orders}, // the day of orders: the queue, batches, taking (order_queue.go, order_batch.go)
	{"/v1/order-settings", areas.Orders},
	{"/v1/order-items", areas.Orders},
	{"/v1/order-places", areas.Orders},
	{"/v1/order-pickup-address", areas.Orders}, // pickup_from.go
	{"/v1/order-notices", areas.Orders},
	{"/v1/order-staff", areas.Orders},             // who works where (order_places.go)
	{"/v1/storefront/part-refunds", areas.Orders}, // items taken off paid orders (order_made_daily.go)

	{"/v1/storefront", areas.Storefront},
	{"/v1/riders", areas.Storefront},
	{"/v1/deliveries", areas.Storefront},
	{"/v1/dispatch", areas.Storefront},

	// The business's own stock, and what it sells as a supplier: its price
	// lists, a linked buyer's own prices and its lowest prices for deals.
	{"/v1/stock", areas.Stock},
	{"/v1/stock/purchases/low", areas.Stock}, // orders drafted from what is low in stock
	{"/v1/price-lists", areas.Stock},
	{"/v1/link-prices", areas.Stock},
	{"/v1/trade-floors", areas.Stock}, // a product's lowest price for deals, beside its price lists

	// Buying from a linked supplier is Linked businesses', not Stock's: a
	// business that keeps no stock here still opens a linked supplier's
	// shop, remembers how it treats their items, and says where they
	// deliver. Its purchase orders and suppliers are buyingPaths.
	{"/v1/supplier-prices", areas.Links},
	{"/v1/item-links", areas.Links},
	{"/v1/stock/deliver-to", areas.Links},

	{"/v1/invoices", areas.Money},
	{"/v1/invoice-settings", areas.Money},
	{"/v1/money", areas.Money},
	{"/v1/customer-accounts", areas.Money},
	{"/v1/bills", areas.Money},
	// The Taskiem chat's money-in cards: matched, answered and undone there
	// (chat_money_in_card.go).
	{"/v1/taskiem-chat/money-match", areas.Money},
	{"/v1/taskiem-chat/money-in", areas.Money},
	{"/v1/taskiem-chat/matched", areas.Money},

	{"/v1/links", areas.Links},
	{"/v1/link-settings", areas.Links},
	{"/v1/link-chats", areas.Links},
	{"/v1/business-profile", areas.Links},
	{"/v1/explore", areas.Links},

	{"/v1/desk", areas.Ecommerce},
}

// areaOfPath names the area a request path belongs to, if any.
func areaOfPath(path string) (areas.Area, bool) {
	path = strings.TrimSuffix(path, "/")
	best, found := "", areas.Area("")
	for _, x := range areaPaths {
		if (path == x.prefix || strings.HasPrefix(path, x.prefix+"/")) && len(x.prefix) > len(best) {
			best, found = x.prefix, x.area
		}
	}
	return found, best != ""
}

// buyingPaths are Stock's purchase orders and suppliers, which buying from
// a linked supplier uses too (its supplier, its order, the order's page,
// changes, cancel, receiving). With Stock on they are all open, as they
// always were. With Stock off and Linked businesses on, those of a linked
// supplier stay open and the rest are refused: a purchase order or a
// supplier by its id follows its link (refused with Stock's sentence when
// it has none), and the lists and new ones keep to linked suppliers
// (linkedBuyingOnly, in the handlers).
var buyingPaths = []string{"/v1/stock/purchases", "/v1/stock/suppliers"}

// buyingRecord names the buying path a request is under and the id of
// the purchase order or supplier it is about, if it is about one.
func buyingRecord(path string) (prefix string, id uuid.UUID, ok bool) {
	path = strings.TrimSuffix(path, "/")
	for _, b := range buyingPaths {
		if path != b && !strings.HasPrefix(path, b+"/") {
			continue
		}
		rest, _, _ := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(path, b), "/"), "/")
		if rest == "" {
			return b, uuid.Nil, true
		}
		// Anything else under it (orders drafted from what is low) is
		// Stock's alone.
		id, err := uuid.Parse(rest)
		return b, id, err == nil
	}
	return "", uuid.Nil, false
}

type linkedBuyingKey struct{}

// linkedBuyingOnly reports whether the request was let through for buying
// from linked suppliers alone (Stock off, Linked businesses on): lists
// show linked suppliers and their orders only, and anything new is for a
// linked supplier.
func linkedBuyingOnly(ctx context.Context) bool {
	v, _ := ctx.Value(linkedBuyingKey{}).(bool)
	return v
}

// areaGate refuses a request to a route of an area the business has turned
// off, with 404 (as for a part that is not there) and a plain sentence. It
// reports whether the request may go on, and the request to go on with.
func (s *Server) areaGate(w http.ResponseWriter, r *http.Request, p *Principal) (*http.Request, bool) {
	area, ok := areaOfPath(r.URL.Path)
	if !ok || p.TenantID == uuid.Nil {
		return r, true
	}
	buying, id, isBuying := "", uuid.Nil, false
	if area == areas.Stock {
		buying, id, isBuying = buyingRecord(r.URL.Path)
	}
	var on, linksOn, linked bool
	if err := db.InTenantTx(r.Context(), s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) (err error) {
		if on, err = areas.Enabled(r.Context(), tx, p.TenantID, area); err != nil || on || !isBuying {
			return err
		}
		if linksOn, err = areas.Enabled(r.Context(), tx, p.TenantID, areas.Links); err != nil || id == uuid.Nil {
			return err
		}
		// An order is a linked supplier's once sent through the link, or
		// drafted to a supplier on one.
		q := `SELECT EXISTS (SELECT 1 FROM suppliers WHERE tenant_id = $1 AND id = $2 AND link_id IS NOT NULL)`
		if buying == "/v1/stock/purchases" {
			q = `SELECT EXISTS (SELECT 1 FROM purchase_orders o JOIN suppliers s ON s.tenant_id = o.tenant_id AND s.id = o.supplier_id
				WHERE o.tenant_id = $1 AND o.id = $2 AND (o.link_id IS NOT NULL OR s.link_id IS NOT NULL))`
		}
		return tx.QueryRow(r.Context(), q, p.TenantID, id).Scan(&linked)
	}); err != nil {
		s.fail(w, r, err)
		return r, false
	}
	switch {
	case on:
		return r, true
	case isBuying && id == uuid.Nil && linksOn:
		// A list, or a new supplier or order: linked suppliers only.
		return r.WithContext(context.WithValue(r.Context(), linkedBuyingKey{}, true)), true
	case isBuying && linked && linksOn:
		return r, true
	case isBuying && linked:
		// A linked supplier's, refused because Linked businesses is off.
		area = areas.Links
	}
	writeAreaOff(w, area)
	return r, false
}

func writeAreaOff(w http.ResponseWriter, area areas.Area) {
	writeJSON(w, http.StatusNotFound, map[string]any{
		"error":    areaOffSentence(area),
		"area_off": string(area),
	})
}

func areaOffSentence(a areas.Area) string {
	for _, i := range areas.Catalogue() {
		if i.Area == a {
			return i.Name + " is not turned on for this business. An owner turns it on in Settings."
		}
	}
	return "This part of Taskiem is not turned on for this business."
}

type areaRow struct {
	areas.Info
	Enabled bool `json:"enabled"`
}

func areaRows(st areas.State) []areaRow {
	out := []areaRow{}
	for _, i := range areas.Catalogue() {
		out = append(out, areaRow{Info: i, Enabled: st.On(i.Area)})
	}
	return out
}

// getAreas answers GET /v1/settings/areas: every area, in plain words,
// with whether it is on and what it needs. Any member may read it.
func (s *Server) getAreas(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var st areas.State
	if err := s.tx(r, func(tx pgx.Tx) (err error) {
		st, err = areas.Load(r.Context(), tx, p.TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"areas": areaRows(st)})
}

// putAreas answers PUT /v1/settings/areas with {"areas": {"stock": true,
// "money": false}, "confirm": false}. Only an owner changes areas. Turning
// an area on turns on what it needs; turning one off is refused while
// another area that needs it stays on (409). When published workflows use
// an area being turned off, the answer is 409 with "affected" and nothing
// changes until the request is sent again with confirm. Off hides and
// refuses; nothing is deleted. Audited.
func (s *Server) putAreas(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if !slices.Contains(p.Roles, "owner") {
		writeErr(w, http.StatusForbidden, "only an owner turns parts of Taskiem on or off")
		return
	}
	var req struct {
		Areas   map[string]bool `json:"areas"`
		Confirm bool            `json:"confirm"`
		// DeskManagerRole adds the Desk manager role when E-commerce is
		// turned on, where the plan has custom roles (desk.go).
		DeskManagerRole bool `json:"desk_manager_role"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	want := map[areas.Area]bool{}
	for name, on := range req.Areas {
		a, ok := areas.Valid(name)
		if !ok {
			s.fail(w, r, fmt.Errorf("%w: %q is not one of storefront, orders, stock, money, links, schools, ecommerce", errBadRequest, name))
			return
		}
		want[a] = on
	}
	if len(want) == 0 {
		s.fail(w, r, fmt.Errorf("%w: say which areas to turn on or off", errBadRequest))
		return
	}
	var affected []areas.UsedBy
	var before, after areas.State
	err := s.tx(r, func(tx pgx.Tx) error {
		ctx := r.Context()
		if err := lockAreas(ctx, tx, p.TenantID); err != nil {
			return err
		}
		var err error
		before, err = areas.Load(ctx, tx, p.TenantID)
		if err != nil {
			return err
		}
		if after, err = areas.Apply(before, want); err != nil {
			if errors.As(err, new(*areas.BlockedError)) {
				return fmt.Errorf("%w: %s", errConflict, err.Error())
			}
			return err
		}
		changes := map[string]bool{}
		for _, a := range areas.All {
			if before.On(a) == after.On(a) {
				continue
			}
			changes[string(a)] = after.On(a)
			if after.On(a) {
				continue
			}
			used, err := areas.Affected(ctx, tx, p.TenantID, a)
			if err != nil {
				return err
			}
			affected = append(affected, used...)
		}
		if len(affected) > 0 && !req.Confirm {
			return nil
		}
		if len(changes) == 0 {
			return nil
		}
		if _, err := areas.Save(ctx, tx, p.TenantID, before, after, p.Actor()); err != nil {
			return err
		}
		// The public page follows the shop: closed while it is off, open
		// again when it comes back (if the area was what closed it).
		if before.On(areas.Storefront) != after.On(areas.Storefront) {
			var err error
			if after.On(areas.Storefront) {
				err = storefront.ReopenForArea(ctx, tx, p.TenantID)
			} else {
				err = storefront.CloseForArea(ctx, tx, p.TenantID)
			}
			if err != nil {
				return err
			}
		}
		if before.On(areas.Schools) != after.On(areas.Schools) {
			if _, err := schools.SetEnabled(ctx, tx, p.TenantID, after.On(areas.Schools), p.Actor()); err != nil {
				return err
			}
			if err := auditTx(r, tx, "settings.schools", p.TenantID.String(), map[string]any{"enabled": after.On(areas.Schools)}); err != nil {
				return err
			}
		}
		if err := auditTx(r, tx, "settings.areas", p.TenantID.String(), map[string]any{"changes": changes}); err != nil {
			return err
		}
		if req.DeskManagerRole && !before.On(areas.Ecommerce) && after.On(areas.Ecommerce) {
			if err := s.deskManagerOffered(r, tx, p); err != nil {
				return err
			}
		}
		return followKindTx(r, tx, p.TenantID, after)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if len(affected) > 0 && !req.Confirm {
		writeJSON(w, http.StatusConflict, map[string]any{
			"error":    "Workflows of yours use a part you are turning off. Send the request again with confirm to turn it off anyway.",
			"affected": affected,
		})
		return
	}
	// Customer chats are part of Orders: the shop's Chat with us follows it
	// (taskiem-for-everyone §8.2), published again from the page as it is.
	if before.On(areas.Orders) != after.On(areas.Orders) {
		s.republishForChat(r)
	}
	writeJSON(w, http.StatusOK, map[string]any{"areas": areaRows(after)})
}

// lockAreas serialises changes to one business's areas, so two requests
// cannot each pass the dependency check and together leave an area on
// without what it needs.
func lockAreas(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('business_areas:' || $1::text, 0))`, tenant.String())
	return err
}

// schoolsNeedMoney keeps the rule that Schools needs Money when the Schools
// switch is turned on through its own endpoint (PUT /v1/settings/schools)
// rather than through the areas API: Money is turned on with it.
func schoolsNeedMoney(r *http.Request, tx pgx.Tx, p *Principal) error {
	ctx := r.Context()
	if err := lockAreas(ctx, tx, p.TenantID); err != nil {
		return err
	}
	before, err := areas.Load(ctx, tx, p.TenantID)
	if err != nil {
		return err
	}
	after, err := areas.Apply(before, map[areas.Area]bool{areas.Schools: true})
	if err != nil {
		return err
	}
	changed, err := areas.Save(ctx, tx, p.TenantID, before, after, p.Actor())
	if err != nil || len(changed) == 0 {
		return err
	}
	return auditTx(r, tx, "settings.areas", p.TenantID.String(), map[string]any{"changes": map[string]bool{string(areas.Money): true}, "because": "schools"})
}

// chatAreas says which parts of Taskiem the business behind a chat uses,
// read once for a message. A read that fails shows nothing: the chat's
// handlers act on the business's stock, shop and money themselves, with
// no gate behind them, so what cannot be known to be on is treated as
// off for this message, and the failure is logged. The next message reads
// again. A chat with no business yet has nothing turned off.
func (s *Server) chatAreas(ctx context.Context, c *chat) areas.State {
	if c.areaState != nil {
		return c.areaState
	}
	st := areas.State{}
	if c.tenant.ID == uuid.Nil {
		for _, a := range areas.All {
			st[a] = true
		}
	} else if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) (err error) {
		st, err = areas.Load(ctx, tx, c.tenant.ID)
		return err
	}); err != nil {
		s.Logger.Warn("chat: reading what the business uses; its parts are taken as off for this message", "tenant", c.tenant.ID, "err", err)
		st = areas.State{}
	}
	c.areaState = st
	return st
}

// chatIntentOn reports whether the part of Taskiem a command in the
// person's language belongs to is on.
func chatIntentOn(on areas.State, in lang.Intent) bool {
	switch in {
	case lang.IntentInvoice, lang.IntentExpense, lang.IntentCashIn, lang.IntentCashOut, lang.IntentOwes, lang.IntentPaid:
		return on.On(areas.Money)
	case lang.IntentMakePage, lang.IntentMyPage, lang.IntentOpenShop, lang.IntentCloseShop, lang.IntentQR, lang.IntentReady, lang.IntentDelivered,
		lang.IntentFronts, lang.IntentAddFront, lang.IntentFrontOn, lang.IntentFrontOff, lang.IntentSellOnPage:
		return on.On(areas.Storefront)
	case lang.IntentOrders:
		return on.On(areas.Orders)
	case lang.IntentSold, lang.IntentCount, lang.IntentStock, lang.IntentTakeOff, lang.IntentReceived:
		return on.On(areas.Stock)
	}
	return true
}

// templatesOfAreasOn keeps the templates whose connectors and trigger belong
// only to parts of Taskiem the business has on. A read that fails offers all.
func (s *Server) templatesOfAreasOn(ctx context.Context, tenant uuid.UUID, list []*templates.Template) []*templates.Template {
	var on areas.State
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) (err error) {
		on, err = areas.Load(ctx, tx, tenant)
		return err
	}); err != nil {
		return list
	}
	kept := make([]*templates.Template, 0, len(list))
	for _, t := range list {
		ok := true
		for _, c := range t.Connectors {
			if a, has := areas.ConnectorArea(c); has && !on.On(a) {
				ok = false
			}
		}
		var head struct {
			Trigger struct {
				Type string `json:"type"`
			} `json:"trigger"`
		}
		if json.Unmarshal(t.Definition, &head) == nil {
			if a, has := areas.TriggerArea(head.Trigger.Type); has && !on.On(a) {
				ok = false
			}
		}
		if ok {
			kept = append(kept, t)
		}
	}
	return kept
}

// followKindTx keeps what the tenant is in step with its areas
// (taskiem-for-everyone §18.2): any area on makes a workflows workspace a
// business; every area off makes a business a workflows workspace. Nothing
// else changes, and the change is audited. A person's money space stays
// personal whatever its areas.
func followKindTx(r *http.Request, tx pgx.Tx, tenant uuid.UUID, st areas.State) error {
	kind := areas.TenantKind(st)
	var was string
	err := tx.QueryRow(r.Context(), `UPDATE tenants t SET kind = $2 FROM (SELECT kind FROM tenants WHERE id = $1 FOR UPDATE) old
		WHERE t.id = $1 AND t.kind <> $2 AND t.kind <> 'personal' RETURNING old.kind`, tenant, kind).Scan(&was)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return auditTx(r, tx, "tenant.kind", tenant.String(), map[string]any{"from": was, "to": kind})
}
