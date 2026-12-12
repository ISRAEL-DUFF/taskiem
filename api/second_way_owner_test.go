package api_test

import (
	"context"
	"testing"
)

// The owner's switch holds a member with no second way back from their
// powers. An owner is no exception: while held, they pass no owner-only
// check, whether or not the route also asks for a permission. Otherwise
// whoever holds a co-owner's password or number turns the business's
// four-eyes rules off, which is who the switch is there to stop.
func TestHeldOwnerPassesNoOwnerOnlyCheck(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	acme := tenantOf(t, owner)
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "cee@acme.test", "password": testPassword, "roles": []string{"owner"}})
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET email_verified_at = now() WHERE email = 'cee@acme.test'`); err != nil {
		t.Fatal(err)
	}
	cee := w.login(t, "cee@acme.test", testPassword)

	// The first owner has a second way, turns four-eyes on, and asks
	// everyone for a second way.
	secret := enrol(t, owner)
	owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish": true, "four_eyes_policies": true})
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE member_mfa SET totp_last_step = 0 WHERE user_id = (SELECT id FROM users WHERE email = 'owner@acme.test')`); err != nil {
		t.Fatal(err)
	}
	owner.must(200, "PUT", "/v1/settings/security", map[string]any{"require_second_way": "everyone", "totp": codeAfter(secret, 1)})

	// Inside the grace Cee is an owner still.
	cee.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish": true, "four_eyes_policies": true})

	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE tenants SET require_second_way_at = now() - interval '8 days' WHERE id = $1`, acme); err != nil {
		t.Fatal(err)
	}
	if sw, _ := cee.must(200, "GET", "/v1/me", nil)["second_way"].(map[string]any); sw == nil || sw["held"] != true {
		t.Fatalf("cee is not held: %v", sw)
	}
	for _, route := range []struct {
		method, path string
		body         any
	}{
		{"PUT", "/v1/governance", map[string]any{"four_eyes_publish": false, "four_eyes_policies": false}},
		{"PUT", "/v1/settings/areas", map[string]any{"areas": map[string]any{"stock": false}}},
		{"PUT", "/v1/settings/schools", map[string]any{"enabled": true}},
		{"POST", "/v1/settings/schools/wallet", map[string]any{"connection": "iswallet", "business_email": "school@acme.test", "bvn": "22222222222"}},
		{"POST", "/v1/settings/receive-money", map[string]any{}},
		{"PUT", "/v1/settings/receive-money/withdrawals", map[string]any{"bank_code": "058", "account_number": "0123456789"}},
		{"PUT", "/v1/settings/receive-money/sweep", map[string]any{"mode": "off"}},
		{"POST", "/v1/payroll/connect", map[string]any{"mode": "test"}},
	} {
		if st, out := cee.do(route.method, route.path, route.body); st != 403 || out["second_way_required"] != true {
			t.Errorf("%s %s by a held owner: %d %v, want 403 second_way_required", route.method, route.path, st, out)
		}
	}
	g := owner.must(200, "GET", "/v1/governance", nil)
	if g["four_eyes_publish"] != true || g["four_eyes_policies"] != true {
		t.Fatalf("governance after: %v", g)
	}

	// With an authenticator of her own she is an owner again.
	enrol(t, cee)
	cee.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish": true, "four_eyes_policies": false})
}
