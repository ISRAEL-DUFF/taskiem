package api

// A busy day of orders, phase 7: places, for businesses with several
// (docs/spec/busy-day.md). Every business has its main place, never shown
// while it is the only one; a business adds a branch or pickup point with
// its name, address, opening hours, whether customers may collect there,
// and the delivery areas it serves. A pickup order goes to the place its
// customer picks, a delivery order to the first place (in the business's
// order) serving its area, anything else to the main place
// (taskiem_route_place). A member can be limited to places: the queue,
// the pinned bar, notifications and To make today follow.
//
//	POST   /v1/order-places               {name, address, pickup, zones, hours}
//	PUT    /v1/order-places/{id}          the same, and auto_accept, show_wait
//	DELETE /v1/order-places/{id}          taken off: its open orders go to the main place
//	PUT    /v1/order-places               {order: [ids]}  the first serves an area first
//	GET    /v1/order-staff                who works the orders, and where
//	PUT    /v1/order-staff/{user}         {place_ids}  none: every place

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/orderqueue"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// placeBody is a place as a request sets it; fields left out stay.
type placeBody struct {
	Name    *string     `json:"name"`
	Address *string     `json:"address"`
	Pickup  *bool       `json:"pickup"`
	Zones   []string    `json:"zones"`
	Hours   presentJSON `json:"hours"`
}

// presentJSON is a field that may be left out, or sent as null (to clear
// it): encoding/json gives a pointer nil for both.
type presentJSON struct {
	Set bool
	Raw json.RawMessage
}

func (p *presentJSON) UnmarshalJSON(b []byte) error {
	p.Set, p.Raw = true, append(json.RawMessage(nil), b...)
	return nil
}

// changes reports whether the body changes the place itself.
func (b placeBody) changes() bool {
	return b.Name != nil || b.Address != nil || b.Pickup != nil || b.Zones != nil || b.Hours.Set
}

// placeIn is the body over the place as it is (cur), checked: its areas
// the shop's own, its hours as the shop card's.
func placeIn(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, b placeBody, cur orderqueue.Place) (orderqueue.PlaceIn, error) {
	in := orderqueue.PlaceIn{Name: cur.Name, Address: cur.Address, Pickup: cur.Pickup, Zones: cur.Zones, Hours: cur.Hours}
	if b.Name != nil {
		in.Name = *b.Name
	}
	if b.Address != nil {
		in.Address = *b.Address
	}
	if b.Pickup != nil {
		in.Pickup = *b.Pickup
	}
	if b.Zones != nil {
		zones, err := storefront.Zones(ctx, tx, tenant)
		if err != nil {
			return in, err
		}
		in.Zones = []string{}
		for _, z := range b.Zones {
			if !slices.ContainsFunc(zones, func(x storefront.Zone) bool { return x.Name == z }) {
				return in, fmt.Errorf("%w: %q is not one of your shop's delivery areas", errBadRequest, z)
			}
			if !slices.Contains(in.Zones, z) {
				in.Zones = append(in.Zones, z)
			}
		}
	}
	if b.Hours.Set {
		// null: the shop's hours again.
		in.Hours = nil
		if raw := b.Hours.Raw; len(raw) > 0 && string(raw) != "null" {
			var h storefront.Hours
			if err := json.Unmarshal(raw, &h); err != nil {
				return in, fmt.Errorf("%w: hours are seven days of openings", errBadRequest)
			}
			if err := h.Check(); err != nil {
				return in, fmt.Errorf("%w: %w", errBadRequest, err)
			}
			in.Hours, _ = json.Marshal(h)
		}
	}
	return in, nil
}

// changePlaceTx changes a place's own fields.
func (s *Server) changePlaceTx(r *http.Request, tx pgx.Tx, id uuid.UUID, b placeBody) error {
	p := principalFrom(r.Context())
	places, err := orderqueue.PlacesTx(r.Context(), tx, p.TenantID)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(places, func(x orderqueue.Place) bool { return x.ID == id })
	if i < 0 {
		return orderqueue.ErrNoPlace
	}
	in, err := placeIn(r.Context(), tx, p.TenantID, b, places[i])
	if err != nil {
		return err
	}
	if err := orderqueue.UpdatePlaceTx(r.Context(), tx, p.TenantID, id, in); err != nil {
		return err
	}
	return auditTx(r, tx, "orders.place_change", id.String(), map[string]any{"name": in.Name, "pickup": in.Pickup, "zones": in.Zones})
}

// placesAnswer writes the business's places (or the failure, a place it
// does not have as not found).
func (s *Server) placesAnswer(w http.ResponseWriter, r *http.Request, status int, err error, places []orderqueue.Place) {
	if errors.Is(err, orderqueue.ErrNoPlace) {
		err = pgx.ErrNoRows
	}
	if err != nil {
		s.fail(w, r, queueErr(err))
		return
	}
	if places == nil {
		places = []orderqueue.Place{}
	}
	writeJSON(w, status, map[string]any{"places": places})
}

// addOrderPlace adds a branch or pickup point.
func (s *Server) addOrderPlace(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var b placeBody
	if err := decodeBody(r, &b); err != nil {
		s.fail(w, r, err)
		return
	}
	if b.Name == nil {
		s.fail(w, r, fmt.Errorf("%w: a place needs a name", errBadRequest))
		return
	}
	var places []orderqueue.Place
	err := s.tx(r, func(tx pgx.Tx) error {
		in, err := placeIn(r.Context(), tx, p.TenantID, b, orderqueue.Place{})
		if err != nil {
			return err
		}
		id, err := orderqueue.AddPlaceTx(r.Context(), tx, p.TenantID, in)
		if err != nil {
			return err
		}
		if err := auditTx(r, tx, "orders.place_add", id.String(), map[string]any{"name": in.Name, "pickup": in.Pickup, "zones": in.Zones}); err != nil {
			return err
		}
		places, err = orderqueue.PlacesTx(r.Context(), tx, p.TenantID)
		return err
	})
	s.placesAnswer(w, r, http.StatusCreated, err, places)
}

// retireOrderPlace takes a place off; its open orders go to the main place,
// and customers with one to collect are told where to collect it now.
func (s *Server) retireOrderPlace(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var places []orderqueue.Place
	var collecting []string
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		if collecting, err = waitingForAddressTx(r.Context(), tx, p.TenantID, id); err != nil {
			return err
		}
		moved, err := orderqueue.RetirePlaceTx(r.Context(), tx, p.TenantID, id)
		if err != nil {
			return err
		}
		if err := links.AcceptWaitingTx(r.Context(), tx, p.TenantID); err != nil {
			return err
		}
		if err := auditTx(r, tx, "orders.place_retire", id.String(), map[string]any{"orders_moved": moved}); err != nil {
			return err
		}
		places, err = orderqueue.PlacesTx(r.Context(), tx, p.TenantID)
		return err
	})
	if err == nil {
		s.tellCollectFrom(r.Context(), p.TenantID, collecting, "moved:"+id.String()+":")
	}
	s.placesAnswer(w, r, http.StatusOK, err, places)
}

// orderOrderPlaces puts the places in order: an area two serve goes to the
// first.
func (s *Server) orderOrderPlaces(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var in struct {
		Order []uuid.UUID `json:"order"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if len(in.Order) == 0 || len(in.Order) > 50 {
		s.fail(w, r, fmt.Errorf("%w: order is the places' ids, first first", errBadRequest))
		return
	}
	var places []orderqueue.Place
	err := s.tx(r, func(tx pgx.Tx) error {
		if err := orderqueue.OrderPlacesTx(r.Context(), tx, p.TenantID, in.Order); err != nil {
			return err
		}
		if err := auditTx(r, tx, "orders.place_order", "", map[string]any{"order": in.Order}); err != nil {
			return err
		}
		var err error
		places, err = orderqueue.PlacesTx(r.Context(), tx, p.TenantID)
		return err
	})
	s.placesAnswer(w, r, http.StatusOK, err, places)
}

// orderStaffRow is one member who works the orders, and where.
type orderStaffRow struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`
	// Role is their role in the business (owner, manager, staff, or one
	// of the business's own).
	Role string `json:"role"`
	// Places are the places they work; empty, every place.
	Places []uuid.UUID `json:"places"`
	// EveryPlace: they run the storefront, so always work every place and
	// cannot be limited.
	EveryPlace bool `json:"every_place"`
}

// staffRowTx fills a staff row's name, role and whether they run the
// storefront.
func staffRowTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x *orderStaffRow, managers []uuid.UUID) error {
	x.EveryPlace = slices.Contains(managers, x.UserID)
	if x.EveryPlace || x.Places == nil {
		x.Places = []uuid.UUID{}
	}
	return tx.QueryRow(ctx, `SELECT COALESCE(u.name, ''), COALESCE(ms.role, '') FROM users u
		LEFT JOIN memberships ms ON ms.user_id = u.id AND ms.tenant_id = $2 WHERE u.id = $1`, x.UserID, tenant).Scan(&x.Name, &x.Role)
}

// orderStaff lists who works the orders, and the places each works.
func (s *Server) orderStaff(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var out []orderStaffRow
	if err := s.tx(r, func(tx pgx.Tx) error {
		users, err := orderHandlers(r.Context(), tx, p.TenantID)
		if err != nil {
			return err
		}
		limits, err := orderqueue.MemberPlacesTx(r.Context(), tx, p.TenantID)
		if err != nil {
			return err
		}
		managers, err := storefrontManagers(r.Context(), tx, p.TenantID)
		if err != nil {
			return err
		}
		for _, u := range users {
			x := orderStaffRow{UserID: u, Places: limits[u]}
			if err := staffRowTx(r.Context(), tx, p.TenantID, &x, managers); err != nil {
				return err
			}
			out = append(out, x)
		}
		return nil
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if out == nil {
		out = []orderStaffRow{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"staff": out})
}

// putOrderStaff limits a member to places (none: every place).
func (s *Server) putOrderStaff(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	user, err := uuid.Parse(chi.URLParam(r, "user"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var in struct {
		PlaceIDs []uuid.UUID `json:"place_ids"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var row orderStaffRow
	if err := s.tx(r, func(tx pgx.Tx) error {
		users, err := orderHandlers(r.Context(), tx, p.TenantID)
		if err != nil {
			return err
		}
		if !slices.Contains(users, user) {
			return pgx.ErrNoRows
		}
		managers, err := storefrontManagers(r.Context(), tx, p.TenantID)
		if err != nil {
			return err
		}
		if slices.Contains(managers, user) && len(in.PlaceIDs) > 0 {
			return fmt.Errorf("%w: those who run the shop always work every place", errBadRequest)
		}
		if err := orderqueue.SetMemberPlacesTx(r.Context(), tx, p.TenantID, user, in.PlaceIDs); err != nil {
			return err
		}
		if err := auditTx(r, tx, "orders.member_places", user.String(), map[string]any{"places": in.PlaceIDs}); err != nil {
			return err
		}
		row = orderStaffRow{UserID: user}
		if row.Places, err = orderqueue.PlacesOfTx(r.Context(), tx, p.TenantID, user); err != nil {
			return err
		}
		return staffRowTx(r.Context(), tx, p.TenantID, &row, managers)
	}); err != nil {
		if errors.Is(err, orderqueue.ErrNoPlace) {
			err = fmt.Errorf("%w: one of those is not one of your places", errBadRequest)
		}
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, row)
}

// errNotYourPlace is a place whose orders the member does not work.
var errNotYourPlace = fmt.Errorf("%w: that place's orders are not yours to work", errForbidden)

// myPlacesTx is the places the principal works: nil for every place.
// Those who run the storefront (and field agents) always work every place.
func myPlacesTx(ctx context.Context, tx pgx.Tx, p *Principal) ([]uuid.UUID, error) {
	if p.Can(PermStorefrontManage) || p.Agent != nil {
		return nil, nil
	}
	return orderqueue.PlacesOfTx(ctx, tx, p.TenantID, p.UserID)
}

// placeScopeTx is the places a request reads: the one it asks for (one the
// principal works), else every place the principal works (nil: all).
func placeScopeTx(ctx context.Context, tx pgx.Tx, p *Principal, asked *uuid.UUID) ([]uuid.UUID, error) {
	mine, err := myPlacesTx(ctx, tx, p)
	if err != nil || asked == nil {
		return mine, err
	}
	if mine != nil && !slices.Contains(mine, *asked) {
		return nil, errNotYourPlace
	}
	return []uuid.UUID{*asked}, nil
}

// orderInMyPlacesTx refuses an order at a place the principal does not work.
func orderInMyPlacesTx(ctx context.Context, tx pgx.Tx, p *Principal, place *uuid.UUID) error {
	mine, err := myPlacesTx(ctx, tx, p)
	// An order at no place (a booking) is everyone's.
	if err != nil || mine == nil || place == nil || *place == uuid.Nil {
		return err
	}
	if !slices.Contains(mine, *place) {
		return errNotYourPlace
	}
	return nil
}

// limitedElsewhereTx is the handlers who work only other places than
// place: those not to be told of its orders. Those who run the storefront
// are never limited.
func limitedElsewhereTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, place *uuid.UUID) (map[uuid.UUID]bool, error) {
	out := map[uuid.UUID]bool{}
	if place == nil {
		return out, nil
	}
	limits, err := orderqueue.MemberPlacesTx(ctx, tx, tenant)
	if err != nil || len(limits) == 0 {
		return out, err
	}
	managers, err := storefrontManagers(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	for u, places := range limits {
		if !slices.Contains(managers, u) && !slices.Contains(places, *place) {
			out[u] = true
		}
	}
	return out, nil
}

// myPlaceListTx is the business's places the principal works, main first.
func myPlaceListTx(ctx context.Context, tx pgx.Tx, p *Principal) ([]orderqueue.Place, error) {
	all, err := orderqueue.PlacesTx(ctx, tx, p.TenantID)
	if err != nil {
		return nil, err
	}
	mine, err := myPlacesTx(ctx, tx, p)
	if err != nil || mine == nil {
		return all, err
	}
	return slices.DeleteFunc(all, func(x orderqueue.Place) bool { return !slices.Contains(mine, x.ID) }), nil
}

// refInMyPlacesTx refuses the order ref (its reference or its id) when it
// is at a place the principal does not work (an order not found is left to
// what follows).
func refInMyPlacesTx(ctx context.Context, tx pgx.Tx, p *Principal, ref string) error {
	mine, err := myPlacesTx(ctx, tx, p)
	if err != nil || mine == nil || ref == "" {
		return err
	}
	var place *uuid.UUID
	if id, perr := uuid.Parse(ref); perr == nil {
		err = tx.QueryRow(ctx, `SELECT place_id FROM storefront_orders WHERE tenant_id = $1 AND id = $2`, p.TenantID, id).Scan(&place)
	} else {
		err = tx.QueryRow(ctx, `SELECT place_id FROM storefront_orders WHERE tenant_id = $1 AND reference = upper(trim($2))`, p.TenantID, ref).Scan(&place)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return orderInMyPlacesTx(ctx, tx, p, place)
}

// inMyPlaces refuses a request naming an order (by the route's param) at a
// place the caller does not work (phase 7): those limited to places open,
// change and act on their places' orders only.
func (s *Server) inMyPlaces(param string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p := principalFrom(r.Context())
			if p == nil || p.Can(PermStorefrontManage) || p.Agent != nil {
				next.ServeHTTP(w, r)
				return
			}
			if err := s.tx(r, func(tx pgx.Tx) error {
				return refInMyPlacesTx(r.Context(), tx, p, chi.URLParam(r, param))
			}); err != nil {
				s.fail(w, r, err)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// pickupPlace is one of a shop's pickup points, as its customers choose.
type pickupPlace struct {
	ID      uuid.UUID       `json:"id"`
	Name    string          `json:"name"`
	Address string          `json:"address,omitempty"`
	Hours   json.RawMessage `json:"hours,omitempty"`
}

// pickupPlacesTx is where a published shop's orders are collected: two or
// more to choose from, or the one place (its main place, by the business's
// name, when no place takes pickups), with no address when the business
// has said none (its customers are then told in the chat).
func pickupPlacesTx(ctx context.Context, tx pgx.Tx, storefront uuid.UUID) ([]pickupPlace, error) {
	rows, err := tx.Query(ctx, `SELECT id, name, address, hours FROM taskiem_public_pickup_places($1)`, storefront)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (pickupPlace, error) {
		var x pickupPlace
		var hours []byte
		err := r.Scan(&x.ID, &x.Name, &x.Address, &hours)
		if len(hours) > 0 {
			x.Hours = hours
		}
		return x, err
	})
}

// runInMyPlaces refuses a decision on an order's request (its run) for one
// who does not work the order's place: an approval from a WhatsApp claim
// link or flow, as from the web (phase 7).
func (s *Server) runInMyPlaces(ctx context.Context, tenant uuid.UUID, p *Principal, run uuid.UUID) error {
	if p == nil || p.Can(PermStorefrontManage) || p.Agent != nil {
		return nil
	}
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var place *uuid.UUID
		err := tx.QueryRow(ctx, `SELECT place_id FROM storefront_orders WHERE tenant_id = $1 AND run_id = $2`, tenant, run).Scan(&place)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		return orderInMyPlacesTx(ctx, tx, p, place)
	})
}

// orderToPlace is POST /v1/orders/{reference}/place {place_id}: an open
// order handed to another place (the wrong branch got it, or the customer
// will collect elsewhere). Its counts go with it; those who work the new
// place are told of its requests as if it had come in there.
func (s *Server) orderToPlace(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var in struct {
		PlaceID uuid.UUID `json:"place_id"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	ref := chi.URLParam(r, "reference")
	var was uuid.UUID
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if was, err = orderqueue.ToPlaceTx(r.Context(), tx, p.TenantID, ref, in.PlaceID); err != nil || was == in.PlaceID {
			return err
		}
		// Those set aside for its requests at the place it was at are
		// looked at again (heldOrderRequestsTx): who works the new place
		// hears of them as of any order there.
		if _, err := tx.Exec(r.Context(), `DELETE FROM whatsapp_notices n USING storefront_orders o
			WHERE o.tenant_id = $1 AND o.reference = $2 AND n.run_id = o.run_id AND n.error = 'summarised'`, p.TenantID, ref); err != nil {
			return err
		}
		// One to be paid now is accepted there by itself, where all are.
		if err := links.AcceptWaitingTx(r.Context(), tx, p.TenantID); err != nil {
			return err
		}
		return auditTx(r, tx, "orders.to_place", ref, map[string]any{"from": was, "to": in.PlaceID})
	})
	if errors.Is(err, orderqueue.ErrNoPlace) {
		err = fmt.Errorf("%w: that is not one of your places", errBadRequest)
	}
	if err != nil {
		s.fail(w, r, queueErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reference": ref, "place_id": in.PlaceID})
}
