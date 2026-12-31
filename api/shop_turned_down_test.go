package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/api"
)

// A page turned down at its first check goes live when Taskiem accepts the
// owner's appeal, and the owner is told. Two pages of a shop never have
// the same name.
func TestShopTurnedDownThenLive(t *testing.T) {
	w := opsWorld(t)
	w.srv.PublicHosts = []string{"shops.taskiem.test"}
	w.srv.AI = &api.AISettings{Provider: moderationModel()}
	op, a := enrolOperator(t, w, "reviewer@taskiem.test")
	owner := w.tenant(t, "Bisi Bags", "bisi@bags.test")
	tenant := tenantOf(t, owner)
	owner.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "bisi-bags", "draft": map[string]any{"name": "Bisi Bags", "tagline": "Bags for every day"}})
	verifyPhone(t, w, owner)
	decide := func(kind, decision, note string) {
		t.Helper()
		for _, x := range op.must(200, "GET", "/v1/ops/storefront-reviews", nil)["reviews"].([]any) {
			if r := x.(map[string]any); r["kind"] == kind && r["tenant_id"] == tenant {
				id := r["id"].(string)
				op.must(200, "POST", "/v1/ops/storefront-reviews/"+id+"/"+decision, map[string]any{"note": note, "step_up": op.stepUp(a, "ops.storefront.review", id+"/"+decision)})
				return
			}
		}
		t.Fatalf("no pending %s review", kind)
	}
	status := func() string { return owner.must(200, "GET", "/v1/storefront", nil)["status"].(string) }
	if sf := owner.must(200, "POST", "/v1/storefront/publish", nil); sf["status"] != "in_review" {
		t.Fatalf("first publish: %v", sf)
	}
	decide("first_publish", "reject", "Say what you sell.")
	if got := status(); got != "draft" {
		t.Fatalf("turned down: %s", got)
	}
	// An appeal turned down changes nothing.
	owner.must(202, "POST", "/v1/storefront/appeal", map[string]any{"message": "It says bags."})
	decide("appeal", "reject", "Not yet.")
	if got := status(); got != "draft" {
		t.Fatalf("appeal turned down: %s", got)
	}
	owner.must(202, "POST", "/v1/storefront/appeal", map[string]any{"message": "It does say bags."})
	decide("appeal", "approve", "It does.")
	if got := status(); got != "published" {
		t.Fatalf("appeal accepted: %s", got)
	}
	var told int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND title = 'Your page is live'`, tenant).Scan(&told); err != nil || told != 1 {
		t.Fatalf("told: %d %v", told, err)
	}

	owner.must(201, "POST", "/v1/storefront/fronts", map[string]any{"name": "Catering", "kind": "questions"})
	if r := owner.must(400, "POST", "/v1/storefront/fronts", map[string]any{"name": "catering", "kind": "callbacks"}); !strings.Contains(r["error"].(string), "already") {
		t.Fatalf("a second page of the name: %v", r)
	}
}
