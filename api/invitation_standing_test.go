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
