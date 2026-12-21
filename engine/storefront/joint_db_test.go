package storefront_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// sourceLive is each list's rows as they are now, by the table a Source
// reads ("" for the catalogue).
type sourceLive map[string]map[string]storefront.Item

func (s sourceLive) Items(_ context.Context, _ uuid.UUID, from storefront.Source, ids []string) (map[string]storefront.Item, error) {
	table := ""
	if from.Table != nil {
		table = from.Table.String()
	}
	out := map[string]storefront.Item{}
	for _, id := range ids {
		if it, ok := s[table][id]; ok {
			out[id] = it
		}
	}
	return out, nil
}

// One order across the shop and its Food front (shopping plan P6c): a
// line from the front is priced from the front's own list, though it
// shares its id with a catalogue product; a front no longer open takes
// its lines with it.
func TestOneOrderAcrossFronts(t *testing.T) {
	w := bookingWorld(t, false, "none")
	ctx := context.Background()
	menu, front := uuid.New(), uuid.New()
	cfg, _ := json.Marshal(map[string]any{"table": menu.String(), "table_name": "menu"})
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO storefront_fronts (id, tenant_id, storefront_id, slug, kind, name, enabled) VALUES ($1, $2, $3, 'snacks', 'food', 'Snacks', true)`, []any{front, w.env.Tenant, w.sf.ID}},
		{`INSERT INTO storefront_blocks (id, tenant_id, front_id, kind, config) VALUES ($1, $2, $3, 'list', $4)`, []any{uuid.New(), w.env.Tenant, front, cfg}},
		// Its own order form, a bag of every row: its items go in the
		// shop's one order.
		{`INSERT INTO storefront_actions (id, storefront_id, kind, tenant_id, enabled, label, payment, front_id, slug, builtin) VALUES ($1, $2, 'order', $3, true, 'Order', 'after_accept', $4, 'order', false)`,
			[]any{uuid.New(), w.sf.ID, w.env.Tenant, front}},
	} {
		if _, err := w.env.DB.Admin.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatal(err)
		}
	}
	republish := func() {
		t.Helper()
		w.in(func(tx pgx.Tx) error {
			var err error
			w.sf, err = storefront.Publish(ctx, tx, w.env.Tenant, "shops.test", "user:ada", false)
			return err
		})
	}
	republish()
	w.orders.Live = sourceLive{
		"":            {"1": {ID: "1", Name: "Jollof rice", PriceKobo: kobo(150000), Available: true}},
		menu.String(): {"1": {ID: "1", Name: "Puff puff", PriceKobo: kobo(60000), Available: true}},
	}
	send := func() string {
		t.Helper()
		ref := storefront.NewReference("ada-kitchen")
		key, hash := storefront.NewStatusKey()
		w.keys[ref] = key
		return w.send(ref, hash, storefront.Submission{Kind: "order", Customer: storefront.Customer{Name: "Bola", Phone: "+2348031234567"},
			Basket: []storefront.Line{{ID: "1", Name: "Jollof rice", Quantity: 2, PriceKobo: 150000, LineKobo: 300000},
				{Front: "snacks", ID: "1", Name: "Puff puff", Quantity: 3, PriceKobo: 50000, LineKobo: 150000}},
			TotalKobo: 450000, Fulfilment: "pickup", Payment: "after_accept", Channel: "direct", Submitted: time.Now(), StatusKey: key})
	}

	// The puff puff is ₦600 now on the front's list; the rice, which shares
	// its id, is as it was on the catalogue.
	ref := send()
	w.drain()
	o := w.order(ref)
	if o.Status != "price_changed" || o.PriceChange == nil || o.PriceChange.TotalKobo != 300000+180000 || len(o.PriceChange.Basket) != 2 ||
		o.PriceChange.Basket[1].Front != "snacks" || o.PriceChange.Basket[1].PriceKobo != 60000 || o.PriceChange.Basket[0].PriceKobo != 150000 {
		t.Fatalf("priced: %+v %+v", o, o.PriceChange)
	}
	if o.Basket[1].Front != "snacks" || o.Basket[1].Key() != "snacks:1" {
		t.Fatalf("the line's front: %+v", o.Basket)
	}
	// Its stock: the front lists a table of its own, so only the shop's
	// line is a product.
	moves := &lineMoves{}
	w.orders.Moves = moves
	if _, err := w.orders.LowerStock(ctx, w.env.Tenant, ref); err != nil {
		t.Fatal(err)
	}
	if len(moves.lines) != 1 || moves.lines[0].Name != "Jollof rice" {
		t.Fatalf("lowered: %+v", moves.lines)
	}
	// A front listing the catalogue's own table counts its line too.
	var catalogue *uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT catalogue_table FROM storefronts WHERE id = $1`, w.sf.ID).Scan(&catalogue); err != nil {
		t.Fatal(err)
	}
	if catalogue == nil {
		c := uuid.New()
		catalogue = &c
		if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO data_tables (id, tenant_id, name, created_by) VALUES ($1, $2, 'products', 'test')`, c, w.env.Tenant); err != nil {
			t.Fatal(err)
		}
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefronts SET catalogue_table = $2 WHERE id = $1`, w.sf.ID, c); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_blocks SET config = jsonb_set(config, '{table}', to_jsonb($2::text)) WHERE front_id = $1`, front, catalogue.String()); err != nil {
		t.Fatal(err)
	}
	moves.lines = nil
	if _, err := w.orders.LowerStock(ctx, w.env.Tenant, ref); err != nil {
		t.Fatal(err)
	}
	if len(moves.lines) != 2 {
		t.Fatalf("lowered from the catalogue's table: %+v", moves.lines)
	}
	// Taken off the order, its stock goes back under the row's own id,
	// as it was lowered.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET status = 'received', price_change = NULL, stage = 'to_accept' WHERE reference = $1`, ref); err != nil {
		t.Fatal(err)
	}
	if _, err := w.orders.RemoveItem(ctx, w.env.Tenant, ref, "snacks:1", "", "user:ada"); err != nil {
		t.Fatal(err)
	}
	if len(moves.back) != 1 || moves.back[0] != "1" {
		t.Fatalf("stock back: %v", moves.back)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_blocks SET config = $2 WHERE front_id = $1`, front, cfg); err != nil {
		t.Fatal(err)
	}
	w.orders.Moves = nil

	// Its order form turned off (review fix: a stale cart's line was still
	// priced): its line is gone, the shop's stays.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_actions SET enabled = false WHERE front_id = $1`, front); err != nil {
		t.Fatal(err)
	}
	republish()
	ref = send()
	w.drain()
	if o := w.order(ref); o.PriceChange == nil || len(o.PriceChange.Gone) != 1 || o.PriceChange.Gone[0] != "Puff puff" {
		t.Fatalf("a front no longer ordered from: %+v", o.PriceChange)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_actions SET enabled = true WHERE front_id = $1`, front); err != nil {
		t.Fatal(err)
	}
	republish()

	// The front closed: its line is gone, the shop's stays.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_fronts SET enabled = false WHERE id = $1`, front); err != nil {
		t.Fatal(err)
	}
	ref = send()
	w.drain()
	if o := w.order(ref); o.PriceChange == nil || len(o.PriceChange.Gone) != 1 || o.PriceChange.Gone[0] != "Puff puff" || o.PriceChange.TotalKobo != 300000 {
		t.Fatalf("a closed front's line: %+v %+v", o, o.PriceChange)
	}
}

// lineMoves records the lines an order's stock is lowered by.
type lineMoves struct {
	lines []storefront.Line
	back  []string
}

func (m *lineMoves) ReturnProductTx(_ context.Context, _ pgx.Tx, _, _ uuid.UUID, product, _ string) error {
	m.back = append(m.back, product)
	return nil
}

func (m *lineMoves) OrderLines(_ context.Context, _, _ uuid.UUID, _ string, lines []storefront.Line) ([]string, error) {
	m.lines = append(m.lines, lines...)
	return nil, nil
}
