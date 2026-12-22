package api_test

import (
	"strings"
	"testing"
)

// fourEyesTeam is a business with staging in front of prod and two
// administrators beside the owner.
func fourEyesTeam(t *testing.T, w *world) (owner, xavier, yemi *client) {
	t.Helper()
	owner = w.tenant(t, "Acme", "owner@acme.test")
	owner.must(201, "POST", "/v1/environments", map[string]any{"name": "staging"})
	owner.must(200, "PUT", "/v1/environments/prod", map[string]any{"promotion_from": "staging"})
	for _, email := range []string{"xavier@acme.test", "yemi@acme.test"} {
		owner.must(201, "POST", "/v1/members", map[string]any{"email": email, "password": "correct horse battery", "roles": []string{"admin"}})
	}
	return owner, w.login(t, "xavier@acme.test", "correct horse battery"), w.login(t, "yemi@acme.test", "correct horse battery")
}

// With four-eyes on prod, whoever wrote a workflow that a version runs as
// a step is one of the version's authors: they do not promote it.
func TestFourEyesPromotionCountsTheAuthorsOfPinnedWorkflows(t *testing.T) {
	w := newWorld(t)
	owner, xavier, yemi := fourEyesTeam(t, w)
	owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish_environments": []string{"prod"}})

	aid := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Double it", "definition": doubling("2")})["id"].(string)
	owner.must(200, "POST", "/v1/workflows/"+aid+"/versions/1/publish", nil)
	bid := yemi.must(201, "POST", "/v1/workflows", map[string]any{"name": "Use it", "definition": usesDoubling(aid, "first")})["id"].(string)
	yemi.must(200, "POST", "/v1/workflows/"+bid+"/versions/1/publish", nil)
	// Xavier wrote neither the workflow nor the one it runs: he promotes.
	xavier.must(200, "POST", "/v1/workflows/"+bid+"/promote", map[string]any{"from": "staging", "to": "prod"})

	// Xavier writes the callable workflow's next version. Yemi's next
	// version takes it.
	xavier.must(201, "POST", "/v1/workflows/"+aid+"/versions", map[string]any{"definition": doubling("3")})
	xavier.must(200, "POST", "/v1/workflows/"+aid+"/versions/2/publish", nil)
	xavier.must(403, "POST", "/v1/workflows/"+aid+"/promote", map[string]any{"from": "staging", "to": "prod"})
	yemi.must(201, "POST", "/v1/workflows/"+bid+"/versions", map[string]any{"definition": usesDoubling(aid, "second")})
	yemi.must(200, "POST", "/v1/workflows/"+bid+"/versions/2/publish", nil)

	if e := xavier.must(403, "POST", "/v1/workflows/"+bid+"/promote", map[string]any{"from": "staging", "to": "prod"}); !strings.Contains(e["error"].(string), "a workflow it runs as a step") {
		t.Errorf("the refusal: %v", e)
	}
	if got := deployedIn(t, owner, bid); got["prod"] != 1 {
		t.Errorf("prod runs version %d of the calling workflow, want 1", got["prod"])
	}
	yemi.must(403, "POST", "/v1/workflows/"+bid+"/promote", map[string]any{"from": "staging", "to": "prod"})
	owner.must(200, "POST", "/v1/workflows/"+bid+"/promote", map[string]any{"from": "staging", "to": "prod"})
}

// With four-eyes on every publish, whoever wrote a workflow that a
// version runs as a step does not approve publishing that version.
func TestFourEyesPublishCountsTheAuthorsOfPinnedWorkflows(t *testing.T) {
	w := newWorld(t)
	owner, xavier, yemi := fourEyesTeam(t, w)
	owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish": true})

	aid := xavier.must(201, "POST", "/v1/workflows", map[string]any{"name": "Double it", "definition": doubling("2")})["id"].(string)
	xavier.must(202, "POST", "/v1/workflows/"+aid+"/versions/1/publish", nil)
	owner.must(200, "POST", "/v1/workflows/"+aid+"/versions/1/publish/approve", nil)
	bid := yemi.must(201, "POST", "/v1/workflows", map[string]any{"name": "Use it", "definition": usesDoubling(aid, "")})["id"].(string)
	yemi.must(202, "POST", "/v1/workflows/"+bid+"/versions/1/publish", nil)

	if e := xavier.must(403, "POST", "/v1/workflows/"+bid+"/versions/1/publish/approve", nil); !strings.Contains(e["error"].(string), "a workflow it runs as a step") {
		t.Errorf("the refusal: %v", e)
	}
	owner.must(200, "POST", "/v1/workflows/"+bid+"/versions/1/publish/approve", nil)
}
