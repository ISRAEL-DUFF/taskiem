package api_test

import (
	"context"
	"testing"
)

// A business removes the passkeys only of someone wholly its own. A
// member with a side of their own (a wallet on You, an account by phone)
// keeps theirs: the business lifts its own passkey rule for them for a
// while, and deletes nothing (security audit AUTHZ-3).
func TestBusinessCannotDeleteAPasskeyThatGuardsAPersonalWallet(t *testing.T) {
	ctx := context.Background()
	w := newYouWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "ada@acme.test", "name": "Ada Obi", "password": testPassword, "roles": []string{"admin"}})
	ada := w.login(t, "ada@acme.test", testPassword)
	adaID := userID(t, ada)
	// Ada has her own side: a phone she signs in with, and a wallet.
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO user_phones (user_id, number) VALUES ($1, '+2348030000401')`, adaID); err != nil {
		t.Fatal(err)
	}
	key := addPasskey(t, ada, "Phone")
	ada.must(201, "POST", "/v1/me/wallet", map[string]any{"email": "ada@acme.test", "bvn": "22212345678"})
	// The business requires passkeys of its administrators.
	ownerKey := addPasskey(t, owner, "Owner's")
	owner = w.passkeyLogin(t, ownerKey, 200)
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE tenants SET require_admin_passkeys = true WHERE id = $1`, tenantOf(t, owner)); err != nil {
		t.Fatal(err)
	}
	if st, _ := (&client{t: t, base: w.base}).do("POST", "/v1/auth/login", map[string]any{"email": "ada@acme.test", "password": testPassword, "bearer": true}); st != 401 {
		t.Fatalf("an administrator held to her passkey signed in with a password: %d", st)
	}

	out := owner.must(200, "DELETE", "/v1/members/"+adaID.String()+"/passkeys", map[string]any{"passkey": reauth(t, owner, ownerKey, "passkey.reset/"+adaID.String())})
	if out["passkeys_removed"] != false || out["hold_lifted_until"] == nil {
		t.Fatalf("the reset of someone with a side of their own: %v", out)
	}
	// Her passkey and her sessions stand; her wallet is still behind it.
	if n := len(ada.must(200, "GET", "/v1/me/passkeys", nil)["passkeys"].([]any)); n != 1 {
		t.Fatalf("%d passkeys after a business reset them", n)
	}
	w.passkeyLogin(t, key, 200)
	// The business's own rule lets her in another way, for now.
	w.login(t, "ada@acme.test", testPassword).must(200, "GET", "/v1/workflows", nil)
	if got := auditActions(t, owner, "passkey.hold.lift"); len(got) != 1 {
		t.Errorf("lifting the hold audited %d times", len(got))
	}
	// When the while is over the rule holds again.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE passkey_hold_waivers SET until = now() - interval '1 minute' WHERE user_id = $1`, adaID); err != nil {
		t.Fatal(err)
	}
	if st, _ := (&client{t: t, base: w.base}).do("POST", "/v1/auth/login", map[string]any{"email": "ada@acme.test", "password": testPassword, "bearer": true}); st != 401 {
		t.Fatalf("the hold did not come back: %d", st)
	}
}
