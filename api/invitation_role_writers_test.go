package api_test

import (
	"testing"
)

// An invitation is a grant that waits, and each of its roles is its own
// writer's grant. A later invitation to the same person adds its roles and
// does not take the earlier writer's as its own: when that writer is
// removed, their role gives nothing, whichever invitation came last.
func TestInvitationRoleLapsesWithItsOwnWriter(t *testing.T) {
	for _, tc := range []struct {
		name string
		// removeFirst: the admin is removed before the owner invites.
		removeFirst bool
	}{{"the writer is removed, then the owner invites", true}, {"the owner invites, then the writer is removed", false}} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			beta := w.tenant(t, "Beta", "owner@beta.test")
			acme := w.tenant(t, "Acme", "owner@acme.test") // the invited person, with an account of their own
			betaID := tenantOf(t, beta)
			bob := addMember(t, w, beta, "bob", "admin")
			bob.must(201, "POST", "/v1/members", map[string]any{"email": "owner@acme.test", "roles": []string{"admin"}})
			remove := func() { beta.must(204, "POST", "/v1/staff/"+memberID(t, beta, "bob@acme.test")+"/remove", nil) }
			if tc.removeFirst {
				remove()
			}
			// The owner, who never gave admin to this person, invites them to look.
			beta.must(201, "POST", "/v1/members", map[string]any{"email": "owner@acme.test", "roles": []string{"viewer"}})
			if !tc.removeFirst {
				remove()
			}
			acme.must(200, "POST", "/v1/me/invitations/"+betaID+"/accept", nil)
			if got := rolesOf(t, beta, "owner@acme.test"); got != "viewer" {
				t.Fatalf("roles after accepting: %q, want viewer: the removed admin's role was taken up", got)
			}
		})
	}
}

// While both writers stand, both invitations' roles are taken up.
func TestInvitationKeepsEachStandingWritersRoles(t *testing.T) {
	w := newWorld(t)
	beta := w.tenant(t, "Beta", "owner@beta.test")
	acme := w.tenant(t, "Acme", "owner@acme.test")
	bob := addMember(t, w, beta, "bob", "admin")
	bob.must(201, "POST", "/v1/members", map[string]any{"email": "owner@acme.test", "roles": []string{"admin"}})
	beta.must(201, "POST", "/v1/members", map[string]any{"email": "owner@acme.test", "roles": []string{"viewer"}})
	acme.must(200, "POST", "/v1/me/invitations/"+tenantOf(t, beta)+"/accept", nil)
	if got := rolesOf(t, beta, "owner@acme.test"); got != "admin,viewer" {
		t.Fatalf("roles after accepting: %q, want admin,viewer", got)
	}
}

// The re-check runs whatever the invitation's source. Provisioning the
// same address by SCIM marks the invitation as SCIM's and keeps its roles:
// they are still their writer's, and give nothing once he is removed. What
// SCIM itself gives is given.
func TestInvitationRolesAreRecheckedBehindSCIM(t *testing.T) {
	w := ssoWorld(t)
	beta := w.tenant(t, "Beta", "owner@beta.test")
	acme := w.tenant(t, "Acme", "owner@acme.test")
	betaID := tenantOf(t, beta)
	beta.must(200, "PUT", "/v1/scim", map[string]any{"default_roles": []string{"viewer"}, "group_roles": map[string]any{}})
	bob := addMember(t, w, beta, "bob", "admin")
	bob.must(201, "POST", "/v1/members", map[string]any{"email": "owner@acme.test", "roles": []string{"admin"}})
	key := &client{t: t, base: w.base, token: bob.must(201, "POST", "/v1/api-keys", map[string]any{"password": pw, "name": "idp", "permissions": []string{"scim.provision"}})["key"].(string)}
	key.must(201, "POST", "/scim/v2/Users", map[string]any{"schemas": []string{"urn:ietf:params:scim:schemas:core:2.0:User"},
		"userName": "owner@acme.test", "emails": []map[string]any{{"value": "owner@acme.test", "primary": true}}})
	// Bob is removed, and his key with him.
	beta.must(204, "POST", "/v1/staff/"+memberID(t, beta, "bob@acme.test")+"/remove", nil)
	acme.must(200, "POST", "/v1/me/invitations/"+betaID+"/accept", nil)
	if got := rolesOf(t, beta, "owner@acme.test"); got != "viewer" {
		t.Fatalf("roles after accepting: %q, want viewer (SCIM's default): the removed admin's role was taken up behind SCIM", got)
	}
}
