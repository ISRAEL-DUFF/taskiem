package api_test

import (
	"context"
	"strings"
	"testing"
)

// "forget zone Yaba": the delivery area staff gave a place is forgotten,
// on staff's word; a place none was kept for says so.
func TestZoneForgetByChat(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	owner := w.tenant(t, "Zone Stores", "zone@stores.test")
	const on = "+2348010000072"
	w.bind(t, owner, on)
	owner.must(200, "POST", "/v1/stock/setup", nil)
	ctx := context.Background()
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO order_words (tenant_id, words, item_id, made_by)
		SELECT id, 'zone yaba', 'Mainland', 'test' FROM tenants WHERE name = 'Zone Stores'`); err != nil {
		t.Fatal(err)
	}
	if r := w.say(t, on, "forget zone Yaba"); !strings.Contains(r, "addresses in *Yaba* get their delivery area") {
		t.Fatalf("forget: %q", r)
	}
	var n int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM order_words w JOIN tenants t ON t.id = w.tenant_id
		WHERE t.name = 'Zone Stores'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("still kept: %d %v", n, err)
	}
	if r := w.say(t, on, "forget zone Yaba"); !strings.Contains(r, "No delivery area was kept for *Yaba*") {
		t.Fatalf("none: %q", r)
	}
}
