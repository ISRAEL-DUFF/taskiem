package storefront_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Where a chat order goes (busy day phase 7): a pickup to the pickup
// place chosen (a live one of the business's, else refused), else the
// business's only pickup place; a delivery by its area, whatever pickup
// place is given.
func TestChatOrderPlace(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	newPlace := func(name string, pickup bool, zones ...string) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		w.in(func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `INSERT INTO business_places (tenant_id, name, pickup, zones, position) VALUES ($1, $2, $3, $4, 1) RETURNING id`,
				w.env.Tenant, name, pickup, append([]string{}, zones...)).Scan(&id)
		})
		return id
	}
	var main uuid.UUID
	w.in(func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `INSERT INTO business_places (tenant_id, name, main) VALUES ($1, 'Main', true) RETURNING id`, w.env.Tenant).Scan(&main)
	})
	place := func(fulfilment, zone string, pickup *uuid.UUID) (storefront.Order, error) {
		t.Helper()
		var o storefront.Order
		err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.env.Tenant}, func(tx pgx.Tx) error {
			var err error
			o, err = w.orders.PlaceChatTx(ctx, tx, w.env.Tenant, storefront.ChatOrder{
				Customer:   storefront.Customer{Name: "Bola", Phone: "+2348031234567"},
				Lines:      []storefront.Line{{ID: "1", Name: "Jollof rice", Quantity: 1, PriceKobo: 450000}},
				Fulfilment: fulfilment, Zone: zone, Pay: storefront.ChatPayLater, By: "user:ada", PickupPlace: pickup,
			})
			return err
		})
		return o, err
	}
	must := func(o storefront.Order, err error) storefront.Order {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return o
	}

	// No pickup place: the main place.
	if o := must(place("pickup", "", nil)); o.PlaceID != main {
		t.Fatalf("no pickup place: went to %s, not main %s", o.PlaceID, main)
	}
	// One: there, unasked.
	lekki := newPlace("Lekki", true, "Lekki")
	if o := must(place("pickup", "", nil)); o.PlaceID != lekki {
		t.Fatalf("one pickup place: went to %s, not %s", o.PlaceID, lekki)
	}
	// Two: the one chosen; one that takes no pickups, another business's
	// or taken off is refused.
	yaba := newPlace("Yaba", true)
	if o := must(place("pickup", "", &yaba)); o.PlaceID != yaba {
		t.Fatalf("chosen: went to %s, not %s", o.PlaceID, yaba)
	}
	kitchen := newPlace("Kitchen", false)
	for _, bad := range []uuid.UUID{kitchen, uuid.New()} {
		if _, err := place("pickup", "", &bad); !errors.Is(err, storefront.ErrInvalid) {
			t.Fatalf("a place that takes no pickups: %v", err)
		}
	}
	w.in(func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE business_places SET retired_at = now() WHERE id = $1`, yaba)
		return err
	})
	if _, err := place("pickup", "", &yaba); !errors.Is(err, storefront.ErrInvalid) {
		t.Fatalf("a place taken off: %v", err)
	}
	// A delivery: by its area, the pickup place ignored.
	if o := must(place("delivery", "Lekki", &yaba)); o.PlaceID != lekki {
		t.Fatalf("Lekki delivery: went to %s, not %s", o.PlaceID, lekki)
	}
	if o := must(place("delivery", "Ikeja", nil)); o.PlaceID != main {
		t.Fatalf("Ikeja delivery: went to %s, not main %s", o.PlaceID, main)
	}
}
