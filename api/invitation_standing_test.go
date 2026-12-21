package api_test

import (
	"testing"
)

// memberOf adds a member with a password and signs them in.
func memberOf(t *testing.T, w *world, owner *client, email string, roles ...string) *client {
	t.Helper()
	owner.must(201, "POST", "/v1/members", map[string]any{"email": email, "password": testPassword, "roles": roles})
	return w.login(t, email, testPassword)
}

// An invitation is a grant that waits (security review AUTHZ-4): it is
// taken up only if the person who wrote it could still give its roles. An
// admin who invites a second identity of their own and is then removed
// gets nothing back through it.
func TestInvitationLapsesWithItsWriter(t *testing.T) {
	w := newWorld(t)
	beta := w.tenant(t, "Beta", "owner@beta.test")
	acme := w.tenant(t, "Acme", "owner@acme.test")
	betaID := tenantOf(t, beta)
	bob := addMember(t, w, beta, "bob", "admin")
	bob.must(201, "POST", "/v1/members", map[string]any{"email": "owner@acme.test", "roles": []string{"admin"}})
	if mine := acme.must(200, "GET", "/v1/me/invitations", nil)["invitations"].([]any); len(mine) != 1 {
		t.Fatalf("invited: %v", mine)
	}
	// Bob is removed; what he invited does not stand.
	beta.must(204, "POST", "/v1/staff/"+memberID(t, beta, "bob@acme.test")+"/remove", nil)
	if st, out := acme.do("POST", "/v1/me/invitations/"+betaID+"/accept", nil); st != 410 {
		t.Fatalf("an invitation written by someone since removed was accepted: %d %v", st, out)
	}
	for _, m := range beta.must(200, "GET", "/v1/members", nil)["members"].([]any) {
		if m.(map[string]any)["email"] == "owner@acme.test" {
			t.Fatalf("joined: %v", m)
		}
	}
	if mine := acme.must(200, "GET", "/v1/me/invitations", nil)["invitations"].([]any); len(mine) != 0 {
		t.Fatalf("the lapsed invitation is still offered: %v", mine)
	}
	if n := auditCount(t, w, betaID, "member.invitation.lapsed"); n != 1 {
		t.Errorf("lapse audited %d times", n)
	}

	// One whose writer still stands is taken up as before.
	beta.must(201, "POST", "/v1/members", map[string]any{"email": "owner@acme.test", "roles": []string{"viewer"}})
	acme.must(200, "POST", "/v1/me/invitations/"+betaID+"/accept", nil)

	// A writer who keeps a seat but loses the standing: the same.
	gamma := w.tenant(t, "Gamma", "owner@gamma.test")
	gammaID := tenantOf(t, gamma)
	cee := memberOf(t, w, gamma, "cee@gamma.test", "admin", "viewer")
	cee.must(201, "POST", "/v1/members", map[string]any{"email": "owner@acme.test", "roles": []string{"operator"}})
	gamma.must(204, "DELETE", "/v1/members/"+memberID(t, gamma, "cee@gamma.test")+"/roles/admin", nil)
	if st, out := acme.do("POST", "/v1/me/invitations/"+gammaID+"/accept", nil); st != 410 {
		t.Fatalf("an invitation whose writer lost the standing was accepted: %d %v", st, out)
	}
}

// A role an invitation carries has a holder in waiting (AUTHZ-4): it is
// not widened by someone who could not widen it for a member, nor removed
// to come back under the same name.
func TestRolesCountPendingInvitations(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	w.tenant(t, "Other", "ada@other.test")
	owner.must(201, "PUT", "/v1/roles/clerk", map[string]any{"permissions": []string{"workflow.read"}})
	owner.must(201, "PUT", "/v1/roles/keeper", map[string]any{"permissions": []string{"role.manage", "workflow.read", "run.read"}})
	keeper := memberOf(t, w, owner, "kay@acme.test", "keeper")

	// Nobody holds clerk, and nothing waits with it: the keeper may widen it.
	keeper.must(200, "PUT", "/v1/roles/clerk", map[string]any{"permissions": []string{"workflow.read", "run.read"}})
	owner.must(200, "PUT", "/v1/roles/clerk", map[string]any{"permissions": []string{"workflow.read"}})

	// An invitation waits with it.
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "ada@other.test", "roles": []string{"clerk"}})
	if st, out := keeper.do("PUT", "/v1/roles/clerk", map[string]any{"permissions": []string{"workflow.read", "run.read"}}); st != 403 {
		t.Fatalf("a role an invitation carries was widened without member.manage: %d %v", st, out)
	}
	if st, out := owner.do("DELETE", "/v1/roles/clerk", nil); st != 409 {
		t.Fatalf("a role an invitation carries was deleted: %d %v", st, out)
	}
}

// An API key's invitation stands on the key itself, as the key stands
// now: one revoked since gives nothing, and a role that has grown past
// what the key may do is not given on the strength of its owner.
func TestKeyInvitationStandsOnTheKeyItself(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	acme := tenantOf(t, owner)
	ada := w.tenant(t, "Other", "ada@other.test")
	owner.must(201, "PUT", "/v1/roles/clerk", map[string]any{"permissions": []string{"workflow.read"}})
	newKey := func(name string) (*client, string) {
		t.Helper()
		made := owner.must(201, "POST", "/v1/api-keys", map[string]any{"password": testPassword, "name": name, "permissions": []string{"member.manage", "workflow.read"}, "expires_days": 2})
		return &client{t: t, base: w.base, token: made["key"].(string)}, made["id"].(string)
	}
	refused := func(why string) {
		t.Helper()
		if st, out := ada.do("POST", "/v1/me/invitations/"+acme+"/accept", nil); st != 410 {
			t.Fatalf("%s: accepted, %d %v", why, st, out)
		}
	}

	// A key invites, and is revoked: its invitation goes with it.
	key, id := newKey("first")
	key.must(201, "POST", "/v1/members", map[string]any{"email": "ada@other.test", "roles": []string{"clerk"}})
	owner.must(204, "DELETE", "/v1/api-keys/"+id, nil)
	refused("an invitation written by a key since revoked")

	// A key invites with a role it may give; the role then grows past the
	// key, though not past its owner.
	key, _ = newKey("second")
	key.must(201, "POST", "/v1/members", map[string]any{"email": "ada@other.test", "roles": []string{"clerk"}})
	owner.must(200, "PUT", "/v1/roles/clerk", map[string]any{"permissions": []string{"workflow.read", "run.read"}})
	refused("an invitation whose role grew past its key")

	// A live key's invitation, within what the key may give, is taken up.
	key, _ = newKey("third")
	owner.must(200, "PUT", "/v1/roles/clerk", map[string]any{"permissions": []string{"workflow.read"}})
	key.must(201, "POST", "/v1/members", map[string]any{"email": "ada@other.test", "roles": []string{"clerk"}})
	ada.must(200, "POST", "/v1/me/invitations/"+acme+"/accept", nil)
}
