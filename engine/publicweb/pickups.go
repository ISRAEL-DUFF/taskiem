package publicweb

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// A busy day of orders, phase 7 (docs/spec/busy-day.md): a business with
// two or more places customers collect from has its order form ask which;
// with one, the form says where it is.

// PickupPlace is one of a shop's pickup points.
type PickupPlace struct {
	ID      uuid.UUID
	Name    string
	Address string
}

// PickupPlaces reads where a published storefront's orders are collected:
// its pickup points, main first, or its main place (01840).
type PickupPlaces func(ctx context.Context, storefront uuid.UUID) ([]PickupPlace, error)

// DBPickupPlaces reads them with taskiem_public_pickup_places.
func DBPickupPlaces(pool *pgxpool.Pool) PickupPlaces {
	return func(ctx context.Context, storefront uuid.UUID) ([]PickupPlace, error) {
		rows, err := pool.Query(ctx, `SELECT id, name, address FROM taskiem_public_pickup_places($1)`, storefront)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, func(r pgx.CollectableRow) (PickupPlace, error) {
			var p PickupPlace
			return p, r.Scan(&p.ID, &p.Name, &p.Address)
		})
	}
}

// pickupItem is a pickup point as the order form offers it.
type pickupItem struct {
	ID       string
	Name     string
	Address  string
	Selected bool
}

// withPickups gives an order form taking pickups its pickup points to
// choose from, when there are two or more, or says where the one is. A failed read leaves the
// choice out: the order goes to the main place.
func (s *Server) withPickups(ctx context.Context, f *formData, site Site) {
	if s.Pickups == nil || !f.Pickup || site.Kind != "storefront" || site.ID == uuid.Nil {
		return
	}
	list, err := s.Pickups(ctx, site.ID)
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			s.Logger.Warn("public host: pickup places", "storefront", site.ID, "err", err)
		}
		return
	}
	if len(list) == 1 {
		f.PickupAt = &pickupItem{Name: list[0].Name, Address: list[0].Address}
	}
	if len(list) < 2 {
		return
	}
	for _, p := range list {
		f.PickupPlaces = append(f.PickupPlaces, pickupItem{ID: p.ID.String(), Name: p.Name, Address: p.Address})
	}
}

// choosePickup marks the pickup point named chosen; false when it is none
// of them.
func (f *formData) choosePickup(id string) bool {
	ok := false
	f.PickupPlace = ""
	for i := range f.PickupPlaces {
		f.PickupPlaces[i].Selected = id != "" && f.PickupPlaces[i].ID == id
		if f.PickupPlaces[i].Selected {
			ok, f.PickupPlace = true, id
		}
	}
	return ok
}
