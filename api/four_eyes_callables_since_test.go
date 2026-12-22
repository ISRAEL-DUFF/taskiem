package api_test

import (
	"strings"
	"testing"
)

// fourth is a fourth administrator, who wrote nothing.
func fourth(t *testing.T, w *world, owner *client) *client {
	t.Helper()
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "zainab@acme.test", "password": "correct horse battery", "roles": []string{"admin"}})
	return w.login(t, "zainab@acme.test", "correct horse battery")
}

// A promotion brings prod every version of a workflow run as a step
// since the one prod's version keeps, not the newest alone. Xavier's
// change to the callable workflow is still Xavier's after the owner
// edits a word of it: neither promotes the workflow that takes it, nor
// does whoever wrote that workflow's own version; someone who wrote none
// of it does.
func TestPromotionCountsEveryVersionOfAPinnedWorkflowSinceTheOnePinnedBefore(t *testing.T) {
	w := newWorld(t)
	owner, xavier, yemi := fourEyesTeam(t, w)
	zainab := fourth(t, w, owner)
	owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish_environments": []string{"prod"}})

	aid := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Double it", "definition": doubling("2")})["id"].(string)
	owner.must(200, "POST", "/v1/workflows/"+aid+"/versions/1/publish", nil)
	bid := yemi.must(201, "POST", "/v1/workflows", map[string]any{"name": "Use it", "definition": usesDoubling(aid, "first")})["id"].(string)
	yemi.must(200, "POST", "/v1/workflows/"+bid+"/versions/1/publish", nil)
	xavier.must(200, "POST", "/v1/workflows/"+bid+"/promote", toProd)
	if got := deployedIn(t, owner, bid); got["prod"] != 1 {
		t.Fatalf("setup: prod runs %d", got["prod"])
	}

	// Xavier's change to the callable workflow, never published as his.
	xavier.must(201, "POST", "/v1/workflows/"+aid+"/versions", map[string]any{"definition": doubling("1000")})
	// The owner saves it with a word more, and publishes that.
	d := doubling("1000")
	d["description"] = "Doubles an amount, now with a full stop."
	owner.must(201, "POST", "/v1/workflows/"+aid+"/versions", map[string]any{"definition": d})
	owner.must(200, "POST", "/v1/workflows/"+aid+"/versions/3/publish", nil)
	// Yemi's next version of the calling workflow keeps version 3.
	yemi.must(201, "POST", "/v1/workflows/"+bid+"/versions", map[string]any{"definition": usesDoubling(aid, "second")})
	yemi.must(200, "POST", "/v1/workflows/"+bid+"/versions/2/publish", nil)

	for name, c := range map[string]*client{"the author of the callable workflow's change": xavier, "whoever saved it last": owner, "the calling version's author": yemi} {
		if st, body := c.do("POST", "/v1/workflows/"+bid+"/promote", toProd); st != 403 || !strings.Contains(toJSON(body), "a workflow it runs as a step") {
			t.Errorf("%s promoted the calling workflow: %d %v", name, st, body)
		}
	}
	if got := deployedIn(t, owner, bid); got["prod"] != 1 {
		t.Fatalf("prod runs version %d of the calling workflow, want 1", got["prod"])
	}
	zainab.must(200, "POST", "/v1/workflows/"+bid+"/promote", toProd)
	if got := deployedIn(t, owner, bid); got["prod"] != 2 {
		t.Errorf("prod runs version %d, want 2", got["prod"])
	}

	// Prod now keeps version 3 of the callable workflow: a next version
	// of the calling workflow that keeps the same brings nothing of
	// Xavier's, and he is a second person for it again.
	yemi.must(201, "POST", "/v1/workflows/"+bid+"/versions", map[string]any{"definition": usesDoubling(aid, "third")})
	yemi.must(200, "POST", "/v1/workflows/"+bid+"/versions/3/publish", nil)
	xavier.must(200, "POST", "/v1/workflows/"+bid+"/promote", toProd)
}

// The same holds when a second person approves a publish: whoever wrote
// a version of the callable workflow since the one kept before does not
// approve publishing the version that takes it.
func TestPublishApprovalCountsEveryVersionOfAPinnedWorkflowSinceTheOnePinnedBefore(t *testing.T) {
	w := newWorld(t)
	owner, xavier, yemi := fourEyesTeam(t, w)
	zainab := fourth(t, w, owner)
	owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish": true})

	aid := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Double it", "definition": doubling("2")})["id"].(string)
	owner.must(202, "POST", "/v1/workflows/"+aid+"/versions/1/publish", nil)
	zainab.must(200, "POST", "/v1/workflows/"+aid+"/versions/1/publish/approve", nil)
	bid := yemi.must(201, "POST", "/v1/workflows", map[string]any{"name": "Use it", "definition": usesDoubling(aid, "first")})["id"].(string)
	yemi.must(202, "POST", "/v1/workflows/"+bid+"/versions/1/publish", nil)
	xavier.must(200, "POST", "/v1/workflows/"+bid+"/versions/1/publish/approve", nil)

	xavier.must(201, "POST", "/v1/workflows/"+aid+"/versions", map[string]any{"definition": doubling("1000")})
	d := doubling("1000")
	d["description"] = "Doubles an amount, now with a full stop."
	owner.must(201, "POST", "/v1/workflows/"+aid+"/versions", map[string]any{"definition": d})
	owner.must(202, "POST", "/v1/workflows/"+aid+"/versions/3/publish", nil)
	zainab.must(200, "POST", "/v1/workflows/"+aid+"/versions/3/publish/approve", nil)
	yemi.must(201, "POST", "/v1/workflows/"+bid+"/versions", map[string]any{"definition": usesDoubling(aid, "second")})
	yemi.must(202, "POST", "/v1/workflows/"+bid+"/versions/2/publish", nil)

	for name, c := range map[string]*client{"the author of the callable workflow's change": xavier, "whoever saved it last": owner} {
		if st, body := c.do("POST", "/v1/workflows/"+bid+"/versions/2/publish/approve", nil); st != 403 || !strings.Contains(toJSON(body), "a workflow it runs as a step") {
			t.Errorf("%s approved publishing the calling workflow: %d %v", name, st, body)
		}
	}
	zainab.must(200, "POST", "/v1/workflows/"+bid+"/versions/2/publish/approve", nil)
}
