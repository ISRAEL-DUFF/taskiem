package api_test

import (
	"context"
	"strings"
	"testing"
)

// A business not yet verified may take fifty orders and bookings a day,
// and its plan so many a month. What counts is what the business took:
// an order someone there accepted, or one that was paid. Orders a
// stranger sent and nobody took up do not pause the page's forms.
func TestOrdersNobodyTookUpDoNotPauseAnUnverifiedPage(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	w.srv.PublicHosts = []string{"shops.taskiem.test"}
	owner := w.tenant(t, "Bisi Bags", "bisi@bags.test")
	tenant := tenantOf(t, owner)
	owner.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "bisi-bags",
		"draft": map[string]any{"name": "Bisi Bags", "tagline": "Bags for every day", "phone": "0803 123 4567", "template": "bold", "accent": "orange"}})
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefronts SET status = 'published' WHERE tenant_id = $1`, tenant); err != nil {
		t.Fatal(err)
	}
	orders := func(tag string, n int, set string) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO storefront_orders (id, tenant_id, storefront_id, kind, reference, status_hash, status, customer, subject_id, payment)
			SELECT gen_random_uuid(), s.tenant_id, s.id, 'order', $2 || i, sha256(($2 || i)::bytea), 'received', '{}', 'nobody', 'none'
			FROM storefronts s, generate_series(1, $3::int) i WHERE s.tenant_id = $1`, tenant, tag, n); err != nil {
			t.Fatal(err)
		}
		if set != "" {
			if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET `+set+` WHERE tenant_id = $1 AND reference LIKE $2 || '%'`, tenant, tag); err != nil {
				t.Fatal(err)
			}
		}
	}
	paused := func() string {
		t.Helper()
		if err := w.srv.TrustTick(ctx); err != nil {
			t.Fatal(err)
		}
		why, _ := owner.must(200, "GET", "/v1/storefront/trust", nil)["orders_paused"].(string)
		return why
	}
	// A stranger's sixty orders, none taken up; some declined, some lapsed.
	orders("S-", 40, "")
	orders("D-", 10, "status = 'declined', decided_by = 'user:x', decided_at = now()")
	orders("E-", 10, "status = 'expired', decided_by = 'system:storefront', decided_at = now()")
	if why := paused(); why != "" {
		t.Errorf("sixty orders nobody at the business took up paused its forms: %q", why)
	}
	// What the business took counts: accepted, and paid.
	orders("A-", 30, "status = 'accepted', decided_by = 'user:x', decided_at = now()")
	orders("P-", 19, "status = 'paid', paid_at = now()")
	if why := paused(); why != "" {
		t.Errorf("forty-nine orders taken paused the forms: %q", why)
	}
	orders("C-", 1, "status = 'completed', decided_by = 'user:x', decided_at = now()")
	if why := paused(); !strings.Contains(why, "today's 50 orders") {
		t.Errorf("fifty orders taken today, the forms are not paused: %q", why)
	}
}
