package api_test

import (
	"context"
	"testing"
)

// The owner's switch holds back what a member does for a role of the
// business until they add a second way to sign in. A form step put to
// that role is answered for the role, so it is held back too; a step put
// to the member by name is theirs still.
func TestHeldMemberDoesNotAnswerFormStepsForARole(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	acme := tenantOf(t, owner)
	fin := addMember(t, w, owner, "fin", "finance")
	id := memberID(t, owner, "fin@acme.test")
	var forRole, byName string
	if err := w.env.DB.Admin.QueryRow(ctx, `INSERT INTO form_requests (id, tenant_id, run_id, step_id, environment, recipient, title, schema, expires_at)
		VALUES (gen_random_uuid(), $1, gen_random_uuid(), 'ask', 'prod', '{"role": "finance"}', 'For finance', '{}', now() + interval '1 day') RETURNING id::text`, acme).Scan(&forRole); err != nil {
		t.Fatal(err)
	}
	if err := w.env.DB.Admin.QueryRow(ctx, `INSERT INTO form_requests (id, tenant_id, run_id, step_id, environment, recipient, title, schema, expires_at)
		VALUES (gen_random_uuid(), $1, gen_random_uuid(), 'ask', 'prod', jsonb_build_object('member', $2::text), 'For Fin', '{}', now() + interval '1 day') RETURNING id::text`, acme, id).Scan(&byName); err != nil {
		t.Fatal(err)
	}
	waiting := func() int {
		t.Helper()
		return len(fin.must(200, "GET", "/v1/form-requests", nil)["requests"].([]any))
	}
	// The switch off: both are hers to answer.
	if n := waiting(); n != 2 {
		t.Fatalf("with the switch off she sees %d", n)
	}
	fin.must(200, "GET", "/v1/form-requests/"+forRole, nil)

	// On, and past its grace: she has no passkey or authenticator.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE tenants SET require_second_way = 'privileged', require_second_way_at = now() - interval '8 days' WHERE id = $1`, acme); err != nil {
		t.Fatal(err)
	}
	if me := fin.must(200, "GET", "/v1/me", nil); me["second_way"].(map[string]any)["held"] != true {
		t.Fatalf("she should be held: %v", toJSON(me["second_way"]))
	}
	if st, out := fin.do("GET", "/v1/form-requests/"+forRole, nil); st != 403 {
		t.Fatalf("a held member read the role's form step: %d %v", st, out)
	}
	if n := waiting(); n != 1 {
		t.Fatalf("held, she is offered %d steps, want only the one put to her by name", n)
	}
	fin.must(200, "GET", "/v1/form-requests/"+byName, nil)

	// With a second way, the role's steps are hers again.
	enrol(t, fin)
	fin.must(200, "GET", "/v1/form-requests/"+forRole, nil)
	if n := waiting(); n != 2 {
		t.Fatalf("with a second way she sees %d", n)
	}
}
