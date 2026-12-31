package api_test

import (
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/access"
)

// The Desk manager role comes with E-commerce on every plan, though a
// business's own custom roles need a plan that has them.
func TestDeskManagerRoleOnEveryPlan(t *testing.T) {
	w := billingWorld(t)
	role := func(c *client) map[string]any {
		t.Helper()
		for _, x := range c.must(200, "GET", "/v1/roles", nil)["roles"].([]any) {
			if r := x.(map[string]any); r["name"] == access.DeskManager {
				return r
			}
		}
		return nil
	}

	// The trial is on Growing Business, which has no custom roles.
	owner := w.tenant(t, "Glow", "owner@glow.test")
	owner.must(402, "PUT", "/v1/roles/clerk", map[string]any{"permissions": []string{"run.read"}})
	// Asked for with E-commerce off, there is nothing to add it for.
	owner.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"stock": true}, "desk_manager_role": true})
	if r := role(owner); r != nil {
		t.Fatalf("added with E-commerce off: %v", r)
	}
	owner.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"ecommerce": true}, "desk_manager_role": true})
	r := role(owner)
	if r == nil {
		t.Fatal("no Desk manager role on a plan without custom roles")
	}
	for _, p := range access.DeskManagerPermissions {
		if !strings.Contains(toJSON(r["permissions"]), `"`+p+`"`) {
			t.Fatalf("permissions: %v", r)
		}
	}
	// It can be given, and does what it says.
	lead := addMember(t, w, owner, "lead", access.DeskManager)
	lead.must(200, "GET", "/v1/desk/agents", nil)
	// Changing what it holds is making a custom role: the plan's to allow.
	owner.must(402, "PUT", "/v1/roles/"+access.DeskManager, map[string]any{"permissions": []string{"run.read"}})

	// Left out when the area was turned on, it is added later, once.
	late := w.tenant(t, "Late", "owner@late.test")
	late.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"ecommerce": true}})
	if r := role(late); r != nil {
		t.Fatalf("added unasked: %v", r)
	}
	for range 2 {
		late.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"ecommerce": true}, "desk_manager_role": true})
		if role(late) == nil {
			t.Fatal("not added with the area already on")
		}
	}
}
