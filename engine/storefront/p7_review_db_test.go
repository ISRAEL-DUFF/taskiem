package storefront_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// P7 review fix: a Food and a Shop front's own settings are read back as
// saved (its hours, Notes on items), and reach the published page.
func TestFoodAndShopSettingsReadBack(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	table := uuid.New()
	var food, shop storefront.Front
	w.in(func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO data_tables (id, tenant_id, name, created_by) VALUES ($1, $2, 'products', 'test')`, table, w.env.Tenant); err != nil {
			return err
		}
		if _, err := storefront.Save(ctx, tx, w.env.Tenant, "ada-kitchen", storefront.Card{Name: "Ada Kitchen"}, &table, storefront.Columns{Name: "name"}, "user:ada"); err != nil {
			return err
		}
		var err error
		if food, err = storefront.CreateFront(ctx, tx, w.env.Tenant, storefront.NewFront{Name: "Kitchen", Kind: "food", Table: &table, TableName: "products"}); err != nil {
			return err
		}
		if shop, err = storefront.CreateFront(ctx, tx, w.env.Tenant, storefront.NewFront{Name: "Gifts", Kind: "shop", Table: &table, TableName: "products"}); err != nil {
			return err
		}
		on := true
		hours := `{"hours": {"days": [[{"open": "11:00", "close": "20:00"}], [], [], [], [], [], []]}, "notes": false}`
		if _, err := storefront.UpdateFront(ctx, tx, w.env.Tenant, food.ID, storefront.FrontPatch{Enabled: &on, Settings: json.RawMessage(hours)}); err != nil {
			return err
		}
		if _, err := storefront.UpdateFront(ctx, tx, w.env.Tenant, shop.ID, storefront.FrontPatch{Enabled: &on, Settings: json.RawMessage(`{"notes": true}`)}); err != nil {
			return err
		}
		_, err = storefront.Publish(ctx, tx, w.env.Tenant, "shops.test", "user:ada", false)
		return err
	})
	w.in(func(tx pgx.Tx) error {
		fronts, err := storefront.Fronts(ctx, tx, w.env.Tenant)
		if err != nil {
			return err
		}
		for _, f := range fronts {
			switch f.ID {
			case food.ID:
				if got := storefront.ReadFood(f.Settings); got.Notes == nil || *got.Notes || got.Hours == nil {
					t.Errorf("the Food front's settings read back: %s", f.Settings)
				}
			case shop.ID:
				if !storefront.LineNotes(f.Kind, f.Settings) {
					t.Errorf("the Shop front's settings read back: %s", f.Settings)
				}
			}
		}
		m, err := storefront.PublishedModel(ctx, tx, w.env.Tenant)
		if err != nil {
			return err
		}
		seen := 0
		for _, f := range m.Fronts {
			switch f.Slug {
			case food.Slug:
				seen++
				if f.Notes || f.Hours == nil {
					t.Errorf("the published Food front: notes %v, hours %v", f.Notes, f.Hours)
				}
			case shop.Slug:
				seen++
				if !f.Notes {
					t.Errorf("the published Shop front takes no notes")
				}
			}
		}
		if seen != 2 {
			t.Errorf("published fronts: %+v", m.Fronts)
		}
		return nil
	})
}
