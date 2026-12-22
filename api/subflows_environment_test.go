package api_test

import (
	"strings"
	"testing"
)

// A subflow step's child runs the version its parent's environment runs
// (docs/environments.md): in an environment reached by promotion, a
// version of the child that was only published is not run there through
// a parent, by the latest version or by a version the step names; a child
// with nothing deployed there fails the step, said plainly.
func TestSubflowRunsTheVersionItsEnvironmentRuns(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	owner.must(201, "POST", "/v1/environments", map[string]any{"name": "staging"})
	owner.must(200, "PUT", "/v1/environments/prod", map[string]any{"promotion_from": "staging"})

	child := func(factor string) map[string]any {
		return map[string]any{"schema": "wd/v1", "id": "wf_times", "version": 1, "name": "Times",
			"trigger": map[string]any{"type": "subflow"},
			"inputs":  map[string]any{"schema": map[string]any{"type": "object", "required": []string{"amount_kobo"}, "additionalProperties": false, "properties": map[string]any{"amount_kobo": map[string]any{"type": "integer"}}}},
			"steps":   []any{map[string]any{"id": "total", "type": "transform", "config": map[string]any{"output": map[string]any{"kobo": "=trigger.body.amount_kobo * " + factor}}}},
			"outputs": []any{map[string]any{"name": "kobo", "type": "integer", "title": "Total", "description": "The amount, times", "value": "=steps.total.output.kobo"}}}
	}
	parent := func(cfg map[string]any) map[string]any {
		return map[string]any{"schema": "wd/v1", "id": "wf_p", "version": 1, "name": "Parent", "trigger": map[string]any{"type": "manual"},
			"steps": []any{map[string]any{"id": "sub", "type": "subflow", "config": cfg, "input": map[string]any{"amount_kobo": 21}},
				map[string]any{"id": "after", "type": "transform", "needs": []string{"sub"}, "config": map[string]any{"output": "=steps.sub.output.outputs.kobo"}}}}
	}
	publish := func(wf string, version string, promote bool) {
		t.Helper()
		owner.must(200, "POST", "/v1/workflows/"+wf+"/versions/"+version+"/publish", nil)
		if promote {
			owner.must(200, "POST", "/v1/workflows/"+wf+"/promote", map[string]any{"from": "staging", "to": "prod"})
		}
	}
	// runIn runs the parent in env and gives the run with its events.
	runIn := func(wf, env string) (status, events string) {
		t.Helper()
		run := owner.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"environment": env})["run_id"].(string)
		w.env.Drain(t)
		got := owner.must(200, "GET", "/v1/runs/"+run, nil)
		return got["run"].(map[string]any)["status"].(string), toJSON(got["events"])
	}

	// Version 1 of the child (times 2) is promoted to prod; version 2
	// (times 3) is published, so staging runs it, and prod does not.
	cid := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Times", "definition": child("2")})["id"].(string)
	publish(cid, "1", true)
	digest := owner.must(200, "GET", "/v1/workflows/"+cid+"/versions/1", nil)["version"].(map[string]any)["digest"]
	owner.must(201, "POST", "/v1/workflows/"+cid+"/versions", map[string]any{"definition": child("3"), "parent_digest": digest})
	publish(cid, "2", false)
	if got := deployedIn(t, owner, cid); got["staging"] != 2 || got["prod"] != 1 {
		t.Fatalf("the child's deployments: %v", got)
	}

	// A step that names no version runs what the environment runs.
	pid := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Parent", "definition": parent(map[string]any{"workflow": cid})})["id"].(string)
	publish(pid, "1", true)
	if st, evs := runIn(pid, "prod"); st != "completed" || !strings.Contains(evs, `"output":42`) {
		t.Errorf("in prod the child ran a version prod does not run: %s\n%s", st, evs)
	}
	if st, evs := runIn(pid, "staging"); st != "completed" || !strings.Contains(evs, `"output":63`) {
		t.Errorf("in staging: %s\n%s", st, evs)
	}

	// A step that names a version prod does not run fails there, and
	// runs where that version is the one deployed.
	pinned := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Pinned", "definition": parent(map[string]any{"workflow": cid, "version": 2})})["id"].(string)
	publish(pinned, "1", true)
	if st, evs := runIn(pinned, "prod"); st != "failed" || !strings.Contains(evs, "prod runs version 1") || strings.Contains(evs, `"output":63`) {
		t.Errorf("a named version prod does not run: %s\n%s", st, evs)
	}
	if st, evs := runIn(pinned, "staging"); st != "completed" || !strings.Contains(evs, `"output":63`) {
		t.Errorf("the named version in staging: %s\n%s", st, evs)
	}

	// Dev, which takes versions as they are published, runs another
	// published version a step names, as a run started there by hand
	// may; staging, outside dev, runs only its own.
	old := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Old", "definition": parent(map[string]any{"workflow": cid, "version": 1})})["id"].(string)
	publish(old, "1", false)
	if st, evs := runIn(old, "dev"); st != "completed" || !strings.Contains(evs, `"output":42`) {
		t.Errorf("an older version named in dev: %s\n%s", st, evs)
	}
	if st, evs := runIn(old, "staging"); st != "failed" || !strings.Contains(evs, "staging runs version 2") {
		t.Errorf("an older version named in staging: %s\n%s", st, evs)
	}

	// A child with nothing deployed in prod fails the step there.
	fresh := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Fresh", "definition": child("5")})["id"].(string)
	publish(fresh, "1", false)
	orphan := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Orphan", "definition": parent(map[string]any{"workflow": fresh})})["id"].(string)
	publish(orphan, "1", true)
	if st, evs := runIn(orphan, "prod"); st != "failed" || !strings.Contains(evs, "has no version deployed in prod") || strings.Contains(evs, `"output":105`) {
		t.Errorf("a child not deployed in prod: %s\n%s", st, evs)
	}
}
