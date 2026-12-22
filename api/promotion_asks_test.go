package api_test

import (
	"context"
	"testing"
)

// unknownInStaging is gitStaging with a version of unknown maker in
// staging, and two admins.
func unknownInStaging(t *testing.T) (w *world, owner, bob, carol *client, wf string) {
	t.Helper()
	w, owner, gh, hook, secret, base := gitStaging(t)
	bob = addMember(t, w, owner, "bob", "admin")
	carol = addMember(t, w, owner, "carol", "admin")
	pushAs(t, w, gh, hook, secret, base, "someone@elsewhere.test", "someone@elsewhere.test", map[string]string{"flows/payout.wd.json": payoutFlow})
	return w, owner, bob, carol, gitWorkflow(t, w, "flows/payout.wd.json")
}

func waitingAsks(t *testing.T, c *client, wf string) []any {
	t.Helper()
	asks, _ := c.must(200, "GET", "/v1/workflows/"+wf, nil)["promotion_asks"].([]any)
	return asks
}

// A first person's promotion counts while they could still promote. Bob
// asks and then loses his role: Carol alone does not deploy on it.
func TestAPromotionAskStopsCountingWhenItsAskerLosesTheRole(t *testing.T) {
	w, owner, bob, carol, wf := unknownInStaging(t)
	bob.must(403, "POST", "/v1/workflows/"+wf+"/promote", toProd)
	if asks := waitingAsks(t, owner, wf); len(asks) != 1 {
		t.Fatalf("waiting asks: %v", asks)
	}
	var bobID string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT id::text FROM users WHERE email = 'bob@acme.test'`).Scan(&bobID); err != nil {
		t.Fatal(err)
	}
	owner.must(204, "DELETE", "/v1/members/"+bobID+"/roles/admin", nil)
	if asks := waitingAsks(t, owner, wf); len(asks) != 0 {
		t.Errorf("the ask of someone with no role is still listed: %v", asks)
	}
	st, body := carol.do("POST", "/v1/workflows/"+wf+"/promote", toProd)
	if got := deployedIn(t, owner, wf); st != 403 || got["prod"] != 0 {
		t.Fatalf("one person deployed on the ask of someone who no longer holds a role: %d %v, prod runs %d", st, body, got["prod"])
	}
	// Carol's own ask is kept, and a second person who can promote deploys.
	owner.must(200, "POST", "/v1/workflows/"+wf+"/promote", toProd)
	if got := deployedIn(t, owner, wf); got["prod"] != 1 {
		t.Fatalf("prod runs version %d, want 1", got["prod"])
	}
	if asks := waitingAsks(t, owner, wf); len(asks) != 0 {
		t.Errorf("asks left after the version deployed: %v", asks)
	}
}

// An ask counts for seven days. Asking again after that starts it anew.
func TestAPromotionAskLapsesAfterSevenDays(t *testing.T) {
	w, owner, bob, carol, wf := unknownInStaging(t)
	bob.must(403, "POST", "/v1/workflows/"+wf+"/promote", toProd)
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE promotion_asks SET asked_at = now() - interval '7 days 1 minute' WHERE workflow_id = $1`, wf); err != nil {
		t.Fatal(err)
	}
	if asks := waitingAsks(t, owner, wf); len(asks) != 0 {
		t.Errorf("an ask past seven days is still listed: %v", asks)
	}
	st, body := carol.do("POST", "/v1/workflows/"+wf+"/promote", toProd)
	if got := deployedIn(t, owner, wf); st != 403 || got["prod"] != 0 {
		t.Fatalf("one person deployed on an ask eight days old: %d %v, prod runs %d", st, body, got["prod"])
	}
	// Bob asks again: Carol's ask, a minute old, is his second person.
	bob.must(200, "POST", "/v1/workflows/"+wf+"/promote", toProd)
	if got := deployedIn(t, owner, wf); got["prod"] != 1 {
		t.Fatalf("prod runs version %d, want 1", got["prod"])
	}
}

// Whoever asked can take their ask back.
func TestAPromotionAskCanBeWithdrawn(t *testing.T) {
	_, owner, bob, carol, wf := unknownInStaging(t)
	bob.must(403, "POST", "/v1/workflows/"+wf+"/promote", toProd)
	asks := waitingAsks(t, owner, wf)
	if len(asks) != 1 || asks[0].(map[string]any)["environment"] != "prod" || asks[0].(map[string]any)["version"] != float64(1) {
		t.Fatalf("waiting asks: %v", asks)
	}
	// Nobody withdraws another person's ask.
	carol.must(404, "DELETE", "/v1/workflows/"+wf+"/promote/prod", nil)
	bob.must(204, "DELETE", "/v1/workflows/"+wf+"/promote/prod", nil)
	bob.must(404, "DELETE", "/v1/workflows/"+wf+"/promote/prod", nil)
	st, body := carol.do("POST", "/v1/workflows/"+wf+"/promote", toProd)
	if got := deployedIn(t, owner, wf); st != 403 || got["prod"] != 0 {
		t.Fatalf("one person deployed on a withdrawn ask: %d %v, prod runs %d", st, body, got["prod"])
	}
}
