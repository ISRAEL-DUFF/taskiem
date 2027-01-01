package api_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/gitprovider/gitfake"
)

const gitApp = `{"app":"app/v1","handle":"bakery","name":"Bakery","about":"Order bread","commands":[{"name":"order","about":"Order bread","workflow":"wf_order"}],"help":{"phone":"+2348030000000"}}`

const gitAppFlow = `{"schema":"wd/v1","id":"wf_order","version":1,"name":"Order","trigger":{"type":"manual"},"inputs":{"schema":{"type":"object","properties":{}}},
	"outputs":[{"name":"said","type":"string","title":"Said","description":"Said","public":true,"value":"=steps.a.output.said"}],
	"tool":{"name":"Order","command":"order-bread","about":"Order bread","for":"customers","answer":{"type":"text","text":"=outputs.said"}},
	"steps":[{"id":"a","type":"transform","config":{"output":{"said":"Ordered"}}}]}`

// The app is one file beside the workflows: a push writes the draft, its
// commands' workflows found by their own ids, and it is not changed here
// any more. A file that is wrong deploys nothing.
func TestAppInGit(t *testing.T) {
	w, owner, gh, hook, secret, base := gitWorld(t)
	at := pushAs(t, w, gh, hook, secret, base, "owner@acme.test", "owner@acme.test", map[string]string{"flows/app.json": gitApp})
	if s := toJSON(owner.must(200, "GET", "/v1/git/prod/syncs", nil)); !strings.Contains(s, "no workflow has the id wf_order") {
		t.Fatalf("a workflow nobody has: %s", s)
	}
	if s := owner.must(200, "GET", "/v1/app", nil)["status"]; s != "none" {
		t.Fatalf("a file that is wrong was kept: %v", s)
	}
	at = pushAs(t, w, gh, hook, secret, at, "owner@acme.test", "owner@acme.test", map[string]string{"flows/app.json": gitApp, "flows/order.wd.json": gitAppFlow})
	got := owner.must(200, "GET", "/v1/app", nil)
	if got["document"] == nil {
		t.Fatalf("no draft: %s", toJSON(owner.must(200, "GET", "/v1/git/prod/syncs", nil)))
	}
	doc := got["document"].(map[string]any)
	if got["status"] != "draft" || doc["handle"] != "bakery" || doc["commands"].([]any)[0].(map[string]any)["workflow"] != gitWorkflow(t, w, "flows/order.wd.json") || got["git"].(map[string]any)["path"] != "flows/app.json" {
		t.Fatalf("the draft: %v", got)
	}
	if p := got["problems"].([]any); len(p) > 0 {
		t.Fatalf("problems: %v", p)
	}
	if _, body := owner.do("PUT", "/v1/app", map[string]any{"document": doc, "rev": got["rev"]}); !strings.Contains(toJSON(body), "change flows/app.json in acme/flows and push") {
		t.Fatalf("changed here: %v", body)
	}
	at = pushAs(t, w, gh, hook, secret, at, "owner@acme.test", "owner@acme.test", map[string]string{"flows/app.json": strings.Replace(gitApp, "Order bread", "Order cakes", 1)})
	if s := toJSON(owner.must(200, "GET", "/v1/app", nil)["document"]); !strings.Contains(s, "Order cakes") {
		t.Fatalf("the next push: %s", s)
	}
	// Closed, the file is left alone and what is pushed beside it still goes.
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE business_apps SET status = 'closed'`); err != nil {
		t.Fatal(err)
	}
	pushAs(t, w, gh, hook, secret, at, "owner@acme.test", "owner@acme.test", map[string]string{"flows/app.json": gitApp, "flows/order.wd.json": strings.Replace(gitAppFlow, `"said":"Ordered"`, `"said":"Ordered now"`, 1)})
	syncs := owner.must(200, "GET", "/v1/git/prod/syncs", nil)["syncs"].([]any)
	if s := toJSON(syncs[0]); !strings.Contains(s, `"published"`) || !strings.Contains(s, `"status":"deployed"`) {
		t.Fatalf("a push after it closed: %s", s)
	}
}

// Where Taskiem leads, a published version opens a request with app.json.
func TestAppProposedToGit(t *testing.T) {
	w := newAppWorld(t)
	gl := gitfake.GitLab(t, "gorro/flows", "gltok")
	gl.Repo.Commit("main", map[string]string{"README.md": "x"})
	w.owner.must(200, "PUT", "/v1/git/prod", map[string]any{"provider": "gitlab", "api_url": gl.URL + "/api/v4", "repo": "gorro/flows", "branch": "main",
		"mode": "platform_led", "auth": map[string]any{"type": "token", "token": "gltok"}})
	w.owner.must(200, "POST", "/v1/app/publish", nil)
	w.srv.WaitBackground()
	if len(gl.Repo.Requests) != 0 {
		t.Fatalf("proposed while it waits for Taskiem: %+v", gl.Repo.Requests)
	}
	w.approve(t)
	w.srv.WaitBackground()
	if len(gl.Repo.Requests) != 1 || gl.Repo.Requests[0].Head != "taskiem/app-v1" {
		t.Fatalf("requests: %+v", gl.Repo.Requests)
	}
	var d map[string]any
	if err := json.Unmarshal([]byte(gl.Repo.Requests[0].Files["flows/app.json"]), &d); err != nil || d["handle"] != "gorro" {
		t.Fatalf("app.json: %v %v", d, err)
	}
	// For some people first: what is in Git is what everyone has.
	doc := w.gorro.Document()
	doc["about"] = "Second"
	w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": doc, "rev": w.owner.must(200, "GET", "/v1/app", nil)["rev"]})
	w.owner.must(200, "POST", "/v1/app/publish", map[string]any{"to": "half"})
	w.srv.WaitBackground()
	if len(gl.Repo.Requests) != 1 {
		t.Fatalf("for half: %+v", gl.Repo.Requests)
	}
	w.owner.must(200, "POST", "/v1/app/rollout", map[string]any{"to": "everyone"})
	w.srv.WaitBackground()
	if len(gl.Repo.Requests) != 2 || gl.Repo.Requests[1].Head != "taskiem/app-v2" || !strings.Contains(gl.Repo.Requests[1].Files["flows/app.json"], "Second") {
		t.Fatalf("for everyone: %+v", gl.Repo.Requests)
	}
}
