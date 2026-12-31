package api

// "Pick up from" (docs/spec/busy-day.md, phase 7): a customer who chooses
// pickup always knows where to go. Where a business's orders are collected
// is its pickup places, or with none its main place, called by the
// business's name; with no address of its own, that is where the published
// shop page says the business is (taskiem_places_shown). The checkout, the
// order's card and "your order is ready" all say it. A business that
// offers pickup and has said no address is asked for one: once in the
// Taskiem chat (pickupAddressAlerts), on the card of an order whose
// customer does not know where to go (pageOrderCard.AddressMissing), and
// when it turns pickup on (pickupTurnedOnTx).
//
//	GET /v1/order-pickup-address?place=   {address, from_shop_page, waiting, places}
//	PUT /v1/order-pickup-address          {address, place_id}  {told, places}

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/orderqueue"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// errNoPickupAddress is pickup turned on, or an address saved, with none.
var errNoPickupAddress = fmt.Errorf("%w: Add the address customers collect from.", errBadRequest) //nolint:staticcheck // shown to the person as it is

// pickupAddressKey is the one card asking for the address: closed, it does
// not come back (postChatAlertLater).
const pickupAddressKey = "pickup_address"

// shownPlace is one of the business's places as its customers read it.
type shownPlace struct {
	pickupPlace
	// Collect: orders are collected from it.
	Collect bool
}

// placesShownTx are the business's places as its customers read them, in
// its order (the main place first).
func placesShownTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]shownPlace, error) {
	rows, err := tx.Query(ctx, `SELECT id, name, address, hours, collect FROM taskiem_my_places_shown($1)`, tenant)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (shownPlace, error) {
		var x shownPlace
		var hours []byte
		err := r.Scan(&x.ID, &x.Name, &x.Address, &hours, &x.Collect)
		if len(hours) > 0 {
			x.Hours = hours
		}
		return x, err
	})
}

// shownAt is the place with id among places.
func shownAt(places []shownPlace, id uuid.UUID) (shownPlace, bool) {
	i := slices.IndexFunc(places, func(p shownPlace) bool { return p.ID == id })
	if i < 0 {
		return shownPlace{}, false
	}
	return places[i], true
}

// pickupUnknown reports whether no place orders are collected from has an
// address a customer can read.
func pickupUnknown(places []shownPlace) bool {
	return !slices.ContainsFunc(places, func(p shownPlace) bool { return p.Collect && p.Address != "" })
}

// placeTold is a place in a message: "Lekki shop, 4 Admiralty Way".
func (p pickupPlace) placeTold() string {
	if p.Address == "" {
		return p.Name
	}
	return p.Name + ", " + p.Address
}

// waitingForAddressTx are the accepted orders not collected yet at place:
// their customers do not know where to go while it has no address.
func waitingForAddressTx(ctx context.Context, tx pgx.Tx, tenant, place uuid.UUID) ([]string, error) {
	rows, err := tx.Query(ctx, `SELECT reference FROM storefront_orders WHERE tenant_id = $1 AND place_id = $2 AND fulfilment = 'pickup'
		AND stage NOT IN ('to_accept', 'done', 'cancelled') ORDER BY created_at LIMIT 200`, tenant, place)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// pickupTargetTx is the place whose address is asked for: place when
// given, else the main place.
func pickupTargetTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, place *uuid.UUID) (orderqueue.Place, []shownPlace, error) {
	own, err := orderqueue.PlacesTx(ctx, tx, tenant)
	if err != nil {
		return orderqueue.Place{}, nil, err
	}
	shown, err := placesShownTx(ctx, tx, tenant)
	if err != nil {
		return orderqueue.Place{}, nil, err
	}
	for _, p := range own {
		if place != nil && p.ID == *place || place == nil && p.Main {
			return p, shown, nil
		}
	}
	if place != nil {
		return orderqueue.Place{}, nil, pgx.ErrNoRows
	}
	return orderqueue.Place{}, shown, nil // no main place yet
}

// getPickupAddress is GET /v1/order-pickup-address: the address as it is,
// or the shop page's to start from, and how many customers wait to be told.
func (s *Server) getPickupAddress(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var place *uuid.UUID
	if q := r.URL.Query().Get("place"); q != "" {
		id, err := uuid.Parse(q)
		if err != nil {
			s.fail(w, r, pgx.ErrNoRows)
			return
		}
		place = &id
	}
	out := struct {
		Address string `json:"address"`
		// FromShopPage: it is the shop page's address, none is set for
		// collecting.
		FromShopPage bool `json:"from_shop_page"`
		// Waiting: customers with an order to collect who were given no
		// address; saving one tells them.
		Waiting int `json:"waiting"`
		// Places orders are collected from.
		Places int `json:"places"`
	}{}
	if err := s.tx(r, func(tx pgx.Tx) error {
		own, shown, err := pickupTargetTx(r.Context(), tx, p.TenantID, place)
		if err != nil {
			return err
		}
		for _, x := range shown {
			if x.Collect {
				out.Places++
			}
		}
		out.Address = own.Address
		if at, _ := shownAt(shown, own.ID); at.Address == "" {
			refs, err := waitingForAddressTx(r.Context(), tx, p.TenantID, own.ID)
			if err != nil {
				return err
			}
			out.Waiting = len(refs)
		}
		if out.Address != "" || own.ID != uuid.Nil && !own.Main {
			return nil
		}
		sf, err := storefront.Get(r.Context(), tx, p.TenantID)
		if errors.Is(err, storefront.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		out.Address, out.FromShopPage = sf.Draft.Address, sf.Draft.Address != ""
		return nil
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// setPickupAddressTx makes address where orders are collected from place
// (the main place when nil), and answers the orders whose customers did
// not know where to go until now. The address customers already read is
// left as it is: the shop page's stays the shop page's.
func setPickupAddressTx(r *http.Request, tx pgx.Tx, tenant uuid.UUID, place *uuid.UUID, address string) ([]string, error) {
	ctx := r.Context()
	if address = strings.TrimSpace(address); address == "" {
		return nil, errNoPickupAddress
	}
	if utf8.RuneCountInString(address) > 300 {
		return nil, fmt.Errorf("%w: an address is at most 300 characters", errBadRequest)
	}
	if place == nil {
		if err := orderqueue.EnsureMainPlaceTx(ctx, tx, tenant); err != nil {
			return nil, err
		}
	}
	own, shown, err := pickupTargetTx(ctx, tx, tenant, place)
	if err != nil {
		return nil, err
	}
	at, _ := shownAt(shown, own.ID)
	if at.Collect && at.Address == address {
		return nil, nil
	}
	var refs []string
	if at.Address == "" {
		if refs, err = waitingForAddressTx(ctx, tx, tenant, own.ID); err != nil {
			return nil, err
		}
	}
	// With no place that takes pickups, this one is it from now on.
	pickup := own.Pickup || at.Collect
	if err := orderqueue.UpdatePlaceTx(ctx, tx, tenant, own.ID, orderqueue.PlaceIn{Name: own.Name, Address: address, Pickup: pickup, Zones: own.Zones, Hours: own.Hours}); err != nil {
		return nil, err
	}
	return refs, auditTx(r, tx, "orders.place_change", own.ID.String(), map[string]any{"name": own.Name, "pickup": pickup, "address": true})
}

// putPickupAddress is PUT /v1/order-pickup-address: it is saved, and the
// customers who did not know where to go are told.
func (s *Server) putPickupAddress(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var in struct {
		Address string     `json:"address"`
		PlaceID *uuid.UUID `json:"place_id"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var refs []string
	var places []orderqueue.Place
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if refs, err = setPickupAddressTx(r, tx, p.TenantID, in.PlaceID, in.Address); err != nil {
			return err
		}
		places, err = orderqueue.PlacesTx(r.Context(), tx, p.TenantID)
		return err
	}); err != nil {
		if errors.Is(err, orderqueue.ErrNoPlace) {
			err = pgx.ErrNoRows
		}
		s.fail(w, r, queueErr(err))
		return
	}
	s.tellWhere(r.Context(), p.TenantID, refs)
	writeJSON(w, http.StatusOK, map[string]any{"told": len(refs), "places": places})
}

// tellWhere tells the customers of refs where to collect their order, once
// each.
func (s *Server) tellWhere(ctx context.Context, tenant uuid.UUID, refs []string) {
	s.tellCollectFrom(ctx, tenant, refs, "where:")
}

// tellCollectFrom is tellWhere under a key of its own: told again when
// where they collect has changed.
func (s *Server) tellCollectFrom(ctx context.Context, tenant uuid.UUID, refs []string, key string) {
	if len(refs) == 0 || s.Orders == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	l := s.Orders.CustomerLanguage(ctx, tenant)
	for _, ref := range refs {
		at, _, err := s.collectedAt(ctx, tenant, ref)
		if err == nil && at.Address != "" {
			_, err = s.Orders.NotifyCustomer(ctx, tenant, ref, tr(l, "customer.order_collect_at", "reference", ref, "place", at.placeTold()), "", key+ref)
		}
		if err != nil {
			s.Logger.Warn("orders: telling a customer where to collect", "tenant", tenant, "reference", ref, "err", err)
		}
	}
}

// collectedAt is where a pickup order is collected as its customer reads
// it, and the order's kind; no place when it is not a pickup.
func (s *Server) collectedAt(ctx context.Context, tenant uuid.UUID, ref string) (at pickupPlace, kind string, err error) {
	err = s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		var place *uuid.UUID
		var how string
		if err := tx.QueryRow(ctx, `SELECT place_id, COALESCE(fulfilment, ''), kind FROM storefront_orders WHERE tenant_id = $1 AND reference = $2`, tenant, ref).
			Scan(&place, &how, &kind); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		}
		if place == nil || how != "pickup" {
			return nil
		}
		places, err := placesShownTx(ctx, tx, tenant)
		if err != nil {
			return err
		}
		x, _ := shownAt(places, *place)
		at = x.pickupPlace
		return nil
	})
	return at, kind, err
}

// pickupTurnedOnTx refuses an order form that starts offering pickup while
// customers could not be told where to go. A form that offered it already
// is saved as before, and so is one that says neither pickup nor delivery
// (SaveAction makes it pickup): the business is asked in the chat instead.
func pickupTurnedOnTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, a storefront.Action) error {
	if !a.Enabled || a.ID == nil && a.Kind != "order" || !a.Options.Pickup {
		return nil
	}
	var kind string
	var had bool
	err := tx.QueryRow(ctx, `SELECT a.kind, a.enabled AND COALESCE((a.options->>'pickup')::boolean, false) FROM storefront_actions a
		JOIN storefronts s ON s.id = a.storefront_id
		WHERE s.tenant_id = $1 AND CASE WHEN $2::uuid IS NULL THEN a.builtin AND a.kind = 'order' ELSE a.id = $2 END`, tenant, a.ID).Scan(&kind, &had)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		if a.ID != nil {
			return nil // SaveAction says there is no such form
		}
	case err != nil:
		return err
	case had || kind != "order":
		return nil
	}
	places, err := placesShownTx(ctx, tx, tenant)
	if err != nil || !pickupUnknown(places) {
		return err
	}
	// Said on the shop page and not published yet: shown once it is.
	sf, err := storefront.Get(ctx, tx, tenant)
	if err != nil {
		return storefrontErr(err)
	}
	if sf.Draft.Address != "" {
		return nil
	}
	return errNoPickupAddress
}

// pickupAddressAlerts asks a business whose shop takes pickups, with no
// address its customers can read, for one: one card, closed for good.
func (s *Server) pickupAddressAlerts(ctx context.Context, p *Principal) ([]chatAlert, error) {
	if !p.Can(PermStorefrontManage) || s.Store == nil {
		return nil, nil
	}
	var ask bool
	if err := db0(ctx, s, p.TenantID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM storefront_actions a JOIN storefronts s ON s.id = a.storefront_id
			WHERE s.tenant_id = $1 AND s.status = 'published' AND a.kind = 'order' AND a.enabled AND COALESCE((a.options->>'pickup')::boolean, false))`, p.TenantID).Scan(&ask); err != nil || !ask {
			return err
		}
		places, err := placesShownTx(ctx, tx, p.TenantID)
		ask = pickupUnknown(places)
		return err
	}); err != nil || !ask {
		return nil, err
	}
	return []chatAlert{{Key: pickupAddressKey, Kind: "pickup_address", At: time.Now(), Title: "Where do customers collect?",
		Line: "You offer pickup, but customers can’t see an address."}}, nil
}
