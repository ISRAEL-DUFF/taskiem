package publicweb_test

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
	"github.com/israel-duff/taskiem/engine/publicweb"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// TestPublicSubmit: taskiem_public_submit takes a submission only for a
// published storefront's enabled form, and a repeated idempotency key
// answers with the first reference.
func TestPublicSubmit(t *testing.T) {
	d := dbtest.New(t)
	ctx := context.Background()
	tn := d.SeedTenant(t, nil)
	sf := uuid.New()
	if _, err := d.Admin.Exec(ctx, `INSERT INTO storefronts (id, tenant_id, slug, status, created_by) VALUES ($1, $2, 'ada-kitchen', 'draft', 'user:ada')`, sf, tn.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Admin.Exec(ctx, `INSERT INTO storefront_actions (storefront_id, kind, tenant_id, enabled, label) VALUES
		($1, 'order', $2, true, 'Order now'), ($1, 'enquiry', $2, false, 'Ask a question')`, sf, tn.ID); err != nil {
		t.Fatal(err)
	}
	pool := d.PublicPool(t, 2)
	submit, status := publicweb.DBSubmit(pool), publicweb.DBOrderStatus(pool)
	idem := func(b byte) []byte { return bytes.Repeat([]byte{b}, 32) }
	hash := storefront.StatusHash("the key")
	payload := []byte("sealed")

	if _, ok, err := submit(ctx, sf, nil, "order", "AD-AAAAAA", idem(1), hash, payload); err != nil || ok {
		t.Fatalf("a draft storefront took an order: %v %v", ok, err)
	}
	if _, err := d.Admin.Exec(ctx, `UPDATE storefronts SET status = 'published' WHERE id = $1`, sf); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := submit(ctx, sf, nil, "enquiry", "AD-AAAAAB", idem(2), hash, payload); err != nil || ok {
		t.Fatalf("a disabled form took a submission: %v %v", ok, err)
	}
	if _, ok, err := submit(ctx, uuid.New(), nil, "order", "AD-AAAAAC", idem(3), hash, payload); err != nil || ok {
		t.Fatalf("an unknown storefront took an order: %v %v", ok, err)
	}
	ref, ok, err := submit(ctx, sf, nil, "order", "AD-AAAAAD", idem(4), hash, payload)
	if err != nil || !ok || ref != "AD-AAAAAD" {
		t.Fatalf("an enabled form: %q %v %v", ref, ok, err)
	}
	ref, ok, err = submit(ctx, sf, nil, "order", "AD-AAAAAE", idem(4), hash, payload)
	if err != nil || !ok || ref != "AD-AAAAAD" {
		t.Fatalf("a repeat must answer with the first reference: %q %v %v", ref, ok, err)
	}
	if _, _, err := submit(ctx, sf, nil, "order", "AD-AAAAAD", idem(5), hash, payload); !errors.Is(err, publicweb.ErrReferenceTaken) {
		t.Fatalf("a taken reference: %v", err)
	}
	var n int
	if err := d.Admin.QueryRow(ctx, `SELECT count(*) FROM storefront_inbox WHERE storefront_id = $1`, sf).Scan(&n); err != nil || n != 1 {
		t.Fatalf("inbox rows %d %v", n, err)
	}

	// The status page's read: by the reference and its key's hash only.
	o, ok, err := status(ctx, "AD-AAAAAD", hash)
	if err != nil || !ok || o.Status != "processing" || o.Kind != "order" || o.Storefront != sf {
		t.Fatalf("status: %+v %v %v", o, ok, err)
	}
	if _, ok, err := status(ctx, "AD-AAAAAD", storefront.StatusHash("another key")); err != nil || ok {
		t.Fatalf("a wrong key: %v %v", ok, err)
	}
}

// TestPublicOrderReceipt: an order's status page reads its lines, how it
// is had and its pickup place, by the reference and its key's hash only;
// nothing of the customer (shopping plan P5).
func TestPublicOrderReceipt(t *testing.T) {
	d := dbtest.New(t)
	ctx := context.Background()
	tn := d.SeedTenant(t, nil)
	sf, place := uuid.New(), uuid.New()
	hash := storefront.StatusHash("the key")
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO storefronts (id, tenant_id, slug, status, created_by) VALUES ($2, $1, 'ada-kitchen', 'published', 'user:ada')`, []any{tn.ID, sf}},
		{`INSERT INTO business_places (id, tenant_id, name, address, pickup) VALUES ($2, $1, 'Lekki shop', '14 Admiralty Way', true)`, []any{tn.ID, place}},
		{`INSERT INTO storefront_orders (id, tenant_id, storefront_id, kind, reference, status_hash, status, customer, subject_id, total_kobo, payment, basket, fulfilment, place_id)
			VALUES (gen_random_uuid(), $1, $2, 'order', 'AD-RCPT01', $4, 'received', '{"name":"sealed"}', 'x', 700000, 'none',
			'[{"id":"2","name":"Puff-puff","quantity":2,"price_kobo":350000,"line_kobo":700000}]', 'pickup', $3)`, []any{tn.ID, sf, place, hash}},
	} {
		if _, err := d.Admin.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatal(err)
		}
	}
	read := publicweb.DBOrderReceipt(d.PublicPool(t, 2))
	r, ok, err := read(ctx, "AD-RCPT01", hash)
	if err != nil || !ok || len(r.Basket) != 1 || r.Basket[0].Name != "Puff-puff" || r.Basket[0].Quantity != 2 || r.Fulfilment != "pickup" ||
		r.PlaceName != "Lekki shop" || r.PlaceAddress != "14 Admiralty Way" || r.DeliveryKobo != nil || r.FrontSlug != "" {
		t.Fatalf("receipt: %+v %v %v", r, ok, err)
	}
	if _, ok, err := read(ctx, "AD-RCPT01", storefront.StatusHash("another key")); err != nil || ok {
		t.Fatalf("a wrong key: %v %v", ok, err)
	}
	if r.Starts != nil || r.Tickets != nil {
		t.Fatalf("an order holds no time: %+v", r)
	}

	// A paid ticket order: its start and its codes, a seat each, with the
	// line's event and whether it was let in (shopping plan P6d).
	starts := time.Date(2027, 1, 9, 18, 0, 0, 0, time.UTC)
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO storefront_orders (id, tenant_id, storefront_id, kind, reference, status_hash, status, customer, subject_id, total_kobo, payment, basket, starts_at, paid_at)
			VALUES (gen_random_uuid(), $1, $2, 'tickets', 'AD-TICK01', $3, 'received', '{"name":"sealed"}', 'x', 1000000, 'at_order',
			'[{"id":"1","name":"Concert","quantity":2,"price_kobo":500000,"line_kobo":1000000}]', $4, now())`, []any{tn.ID, sf, hash, starts}},
		{`INSERT INTO storefront_tickets (id, tenant_id, storefront_id, reference, seat, code, item_id, checked_in_at) VALUES
			(gen_random_uuid(), $1, $2, 'AD-TICK01', 1, 'AD-TICK01-1', '1', now()), (gen_random_uuid(), $1, $2, 'AD-TICK01', 2, 'AD-TICK01-2', '1', NULL)`, []any{tn.ID, sf}},
	} {
		if _, err := d.Admin.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatal(err)
		}
	}
	r, ok, err = read(ctx, "AD-TICK01", hash)
	if err != nil || !ok || r.Starts == nil || !r.Starts.Equal(starts) || len(r.Tickets) != 2 || r.Tickets[0].Code != "AD-TICK01-1" || !r.Tickets[0].In ||
		r.Tickets[1].In || r.Tickets[1].ItemID != "1" {
		t.Fatalf("tickets: %+v %v %v", r, ok, err)
	}
	// Refunded, its codes are not shown.
	if _, err := d.Admin.Exec(ctx, `UPDATE storefront_orders SET status = 'refunded' WHERE reference = 'AD-TICK01'`); err != nil {
		t.Fatal(err)
	}
	if r, _, err = read(ctx, "AD-TICK01", hash); err != nil || r.Tickets != nil {
		t.Fatalf("a refunded order's codes: %+v %v", r, err)
	}
}
