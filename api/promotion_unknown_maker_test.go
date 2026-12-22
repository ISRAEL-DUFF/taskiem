package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/gitprovider/gitfake"
)

// With four-eyes publishing on prod, a version that came from Git under
// an email that is no member's has a maker Taskiem cannot tell. No one
// person is then shown not to be its author, so two different people
// promote it: the first person's promotion is kept, the second person's
// deploys.
func TestPromotingAVersionOfUnknownMakerTakesTwoPeople(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	bob := addMember(t, w, owner, "bob", "admin")
	owner.must(201, "POST", "/v1/environments", map[string]any{"name": "staging"})
	owner.must(200, "PUT", "/v1/environments/prod", map[string]any{"promotion_from": "staging"})
	gh := gitfake.GitHub(t, "acme/flows", "ghtok")
	base := gh.Repo.Commit("main", map[string]string{"README.md": "x"})
	conn := owner.must(200, "PUT", "/v1/git/staging", map[string]any{"provider": "github", "api_url": gh.URL, "repo": "acme/flows", "branch": "main",
		"mode": "git_led", "auth": map[string]any{"type": "token", "token": "ghtok"}})
	hook, secret := conn["webhook_url"].(string), conn["webhook_secret"].(string)
	owner.must(202, "POST", "/v1/git/staging/sync", nil)
	syncGit(t, w)
	owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish_environments": []string{"prod"}})

	pushAs(t, w, gh, hook, secret, base, "someone@elsewhere.test", "someone@elsewhere.test", map[string]string{"flows/payout.wd.json": payoutFlow})
	wf := gitWorkflow(t, w, "flows/payout.wd.json")
	var v int
	var unknown bool
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT version, maker_unknown FROM workflow_versions WHERE workflow_id = $1 ORDER BY version DESC LIMIT 1`, wf).Scan(&v, &unknown); err != nil || !unknown {
		t.Fatalf("version %d maker_unknown=%v err=%v", v, unknown, err)
	}

	// One person, however often they ask, is one person.
	for i := 0; i < 2; i++ {
		st, body := bob.do("POST", "/v1/workflows/"+wf+"/promote", map[string]any{"from": "staging", "to": "prod"})
		if st != 403 || !strings.Contains(body["error"].(string), "two different people") {
			t.Fatalf("one person promoted a version of unknown maker: %d %v", st, body)
		}
		if got := deployedIn(t, owner, wf); got["prod"] != 0 {
			t.Fatalf("prod runs %d after one person's promotion", got["prod"])
		}
	}
	// A second person's promotion deploys it.
	owner.must(200, "POST", "/v1/workflows/"+wf+"/promote", map[string]any{"from": "staging", "to": "prod"})
	if got := deployedIn(t, owner, wf); got["prod"] != v {
		t.Fatalf("prod runs %d, want %d", got["prod"], v)
	}
}

// A version that runs, as a step, a workflow version whose maker Taskiem
// cannot tell is itself of unknown making: whoever made that step's
// workflow may be the one promoting. It takes two people too.
func TestPromotingAVersionThatRunsAWorkflowOfUnknownMakerTakesTwoPeople(t *testing.T) {
	w := newWorld(t)
	owner, xavier, yemi := fourEyesTeam(t, w)
	zainab := addMember(t, w, owner, "zainab", "admin")
	owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish_environments": []string{"prod"}})
	aid := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Double it", "definition": doubling("2")})["id"].(string)
	owner.must(200, "POST", "/v1/workflows/"+aid+"/versions/1/publish", nil)
	bid := yemi.must(201, "POST", "/v1/workflows", map[string]any{"name": "Use it", "definition": usesDoubling(aid, "first")})["id"].(string)
	yemi.must(200, "POST", "/v1/workflows/"+bid+"/versions/1/publish", nil)
	// The workflow it runs as a step is marked as Git marks a version
	// pushed under an email that is no member's.
	// A version never changes once saved, so the test writes past that.
	ctx := context.Background()
	tx, err := w.env.DB.Admin.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SET LOCAL session_replication_role = replica`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `UPDATE workflow_versions SET maker_unknown = true WHERE workflow_id = $1 AND version = 1`, aid); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	promote := map[string]any{"from": "staging", "to": "prod"}
	if e := xavier.must(403, "POST", "/v1/workflows/"+bid+"/promote", promote); !strings.Contains(e["error"].(string), "two different people") {
		t.Fatalf("the first person: %v", e)
	}
	if got := deployedIn(t, owner, bid); got["prod"] != 0 {
		t.Fatalf("prod runs %d after one person's promotion", got["prod"])
	}
	// A known author is still no second person.
	yemi.must(403, "POST", "/v1/workflows/"+bid+"/promote", promote)
	if got := deployedIn(t, owner, bid); got["prod"] != 0 {
		t.Fatalf("prod runs %d after an author's promotion", got["prod"])
	}
	zainab.must(200, "POST", "/v1/workflows/"+bid+"/promote", promote)
	if got := deployedIn(t, owner, bid); got["prod"] != 1 {
		t.Fatalf("prod runs %d after the second person's promotion", got["prod"])
	}
}
