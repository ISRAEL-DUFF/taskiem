package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/gitprovider/gitfake"
)

// gitStaging is a business whose staging deploys from Git and whose prod,
// behind four-eyes, takes versions by promotion from staging.
func gitStaging(t *testing.T) (w *world, owner *client, gh *gitfake.Server, hook, secret, base string) {
	t.Helper()
	w = newWorld(t)
	owner = w.tenant(t, "Acme", "owner@acme.test")
	owner.must(201, "POST", "/v1/environments", map[string]any{"name": "staging"})
	owner.must(200, "PUT", "/v1/environments/prod", map[string]any{"promotion_from": "staging"})
	gh = gitfake.GitHub(t, "acme/flows", "ghtok")
	base = gh.Repo.Commit("main", map[string]string{"README.md": "x"})
	conn := owner.must(200, "PUT", "/v1/git/staging", map[string]any{"provider": "github", "api_url": gh.URL, "repo": "acme/flows", "branch": "main",
		"mode": "git_led", "auth": map[string]any{"type": "token", "token": "ghtok"}})
	hook, secret = conn["webhook_url"].(string), conn["webhook_secret"].(string)
	owner.must(202, "POST", "/v1/git/staging/sync", nil)
	syncGit(t, w)
	owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish_environments": []string{"prod"}})
	return w, owner, gh, hook, secret, base
}

var toProd = map[string]any{"from": "staging", "to": "prod"}

// A promotion brings prod every version since the one it runs, not the
// newest alone. Xavier's change is still Xavier's after Yemi edits a
// word of it: neither promotes the result, and someone who wrote none of
// it does.
func TestPromotionCountsTheAuthorsOfEveryVersionSinceWhatTheTargetRuns(t *testing.T) {
	w := newWorld(t)
	owner, xavier, yemi := fourEyesTeam(t, w)
	owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish_environments": []string{"prod"}})
	wf := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Double it", "definition": doubling("2")})["id"].(string)
	owner.must(200, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil)
	xavier.must(200, "POST", "/v1/workflows/"+wf+"/promote", toProd)

	xavier.must(201, "POST", "/v1/workflows/"+wf+"/versions", map[string]any{"definition": doubling("1000")})
	xavier.must(200, "POST", "/v1/workflows/"+wf+"/versions/2/publish", nil)
	xavier.must(403, "POST", "/v1/workflows/"+wf+"/promote", toProd)
	d := doubling("1000")
	d["description"] = "Doubles an amount, now with a full stop."
	yemi.must(201, "POST", "/v1/workflows/"+wf+"/versions", map[string]any{"definition": d})
	yemi.must(200, "POST", "/v1/workflows/"+wf+"/versions/3/publish", nil)

	for name, c := range map[string]*client{"the author of version 2": xavier, "the author of version 3": yemi} {
		st, body := c.do("POST", "/v1/workflows/"+wf+"/promote", toProd)
		if st != 403 || !strings.Contains(toJSON(body), "second person") {
			t.Errorf("%s promoted version 3: %d %v", name, st, body)
		}
	}
	if got := deployedIn(t, owner, wf); got["prod"] != 1 {
		t.Fatalf("prod runs version %d, want 1", got["prod"])
	}
	// The owner wrote version 1, which prod already runs: nothing of
	// theirs is new to it.
	owner.must(200, "POST", "/v1/workflows/"+wf+"/promote", toProd)
	if got := deployedIn(t, owner, wf); got["prod"] != 3 {
		t.Fatalf("prod runs version %d, want 3", got["prod"])
	}
}

// Prod runs version 3 and is asked to take version 2, a draft published
// after it, which prod has never run. That brings prod version 2 and
// nothing of version 3: whoever wrote version 2 is no second person,
// and whoever wrote version 3 is.
func TestPromotingALowerVersionTheTargetNeverRanCountsItsAuthors(t *testing.T) {
	w := newWorld(t)
	owner, xavier, yemi := fourEyesTeam(t, w)
	owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish_environments": []string{"prod"}})
	wf := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Double it", "definition": doubling("2")})["id"].(string)
	owner.must(200, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil)
	xavier.must(200, "POST", "/v1/workflows/"+wf+"/promote", toProd)
	xavier.must(201, "POST", "/v1/workflows/"+wf+"/versions", map[string]any{"definition": doubling("3")})
	yemi.must(201, "POST", "/v1/workflows/"+wf+"/versions", map[string]any{"definition": doubling("4")})
	yemi.must(200, "POST", "/v1/workflows/"+wf+"/versions/3/publish", nil)
	owner.must(200, "POST", "/v1/workflows/"+wf+"/promote", toProd)

	// The draft is published after all: staging runs version 2.
	owner.must(200, "POST", "/v1/workflows/"+wf+"/versions/2/publish", nil)
	if got := deployedIn(t, owner, wf); got["staging"] != 2 || got["prod"] != 3 {
		t.Fatalf("setup: %v", got)
	}
	xavier.must(403, "POST", "/v1/workflows/"+wf+"/promote", toProd)
	yemi.must(200, "POST", "/v1/workflows/"+wf+"/promote", toProd)
	if got := deployedIn(t, owner, wf); got["prod"] != 2 {
		t.Fatalf("prod runs version %d, want 2", got["prod"])
	}
	// Version 3 again: prod has run it, so it brings nothing of
	// version 2, and Xavier is a second person for it.
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM deployment_versions WHERE workflow_id = $1 AND environment = 'prod'`, wf).Scan(&n); err != nil || n != 3 {
		t.Fatalf("prod has run %d versions, want 3: %v", n, err)
	}
}

// A version of unknown maker is not made known by a member's later
// commit on top of it: what prod would take still holds steps nobody can
// name the maker of, so it takes two people.
func TestPromotionAfterAVersionOfUnknownMakerStillTakesTwoPeople(t *testing.T) {
	w, owner, gh, hook, secret, base := gitStaging(t)
	addMember(t, w, owner, "bob", "admin")
	carol := addMember(t, w, owner, "carol", "admin")
	c1 := pushAs(t, w, gh, hook, secret, base, "someone@elsewhere.test", "someone@elsewhere.test", map[string]string{"flows/payout.wd.json": payoutFlow})
	wf := gitWorkflow(t, w, "flows/payout.wd.json")
	pushAs(t, w, gh, hook, secret, c1, "bob@acme.test", "bob@acme.test", map[string]string{"flows/payout.wd.json": strings.Replace(payoutFlow, `"name":"Payout"`, `"name":"Payouts"`, 1)})
	var v int
	var unknown bool
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT version, maker_unknown FROM workflow_versions WHERE workflow_id = $1 ORDER BY version DESC LIMIT 1`, wf).Scan(&v, &unknown); err != nil || v != 2 || unknown {
		t.Fatalf("setup: version %d unknown=%v %v", v, unknown, err)
	}
	st, body := carol.do("POST", "/v1/workflows/"+wf+"/promote", toProd)
	if st != 403 || !strings.Contains(toJSON(body), "two different people") {
		t.Fatalf("one person promoted steps of unknown maker: %d %v", st, body)
	}
	if got := deployedIn(t, owner, wf); got["prod"] != 0 {
		t.Fatalf("prod runs version %d after one person's promotion", got["prod"])
	}
	owner.must(200, "POST", "/v1/workflows/"+wf+"/promote", toProd)
	if got := deployedIn(t, owner, wf); got["prod"] != 2 {
		t.Fatalf("prod runs version %d, want 2", got["prod"])
	}
}

// Approving a publish is the same question: whoever wrote a version
// since the one running is no second person for a later version that
// carries their change.
func TestPublishApprovalCountsTheAuthorsOfEveryVersionSinceTheOneRunning(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	xavier := addMember(t, w, owner, "xavier", "admin")
	yemi := addMember(t, w, owner, "yemi", "admin")
	wf := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Double it", "definition": doubling("2")})["id"].(string)
	owner.must(200, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil)
	owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish": true})

	xavier.must(201, "POST", "/v1/workflows/"+wf+"/versions", map[string]any{"definition": doubling("1000")})
	d := doubling("1000")
	d["description"] = "Doubles an amount, now with a full stop."
	yemi.must(201, "POST", "/v1/workflows/"+wf+"/versions", map[string]any{"definition": d})
	yemi.do("POST", "/v1/workflows/"+wf+"/versions/3/publish", nil)
	st, body := xavier.do("POST", "/v1/workflows/"+wf+"/versions/3/publish/approve", nil)
	if st != 403 {
		t.Errorf("the author of version 2 approved version 3: %d %v", st, body)
	}
	if got := deployedIn(t, owner, wf); got["prod"] != 1 {
		t.Fatalf("prod runs version %d, want 1", got["prod"])
	}
	owner.must(200, "POST", "/v1/workflows/"+wf+"/versions/3/publish/approve", nil)
	if got := deployedIn(t, owner, wf); got["prod"] != 3 {
		t.Fatalf("prod runs version %d, want 3", got["prod"])
	}
}
