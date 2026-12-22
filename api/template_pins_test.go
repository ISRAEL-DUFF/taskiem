package api_test

import (
	"strings"
	"testing"
)

// doubling is a callable workflow that multiplies an amount by factor.
func doubling(factor string) map[string]any {
	return map[string]any{"schema": "wd/v1", "id": "wf_double", "version": 1, "name": "Double it", "description": "Doubles an amount.",
		"trigger": map[string]any{"type": "manual"},
		"inputs":  map[string]any{"schema": map[string]any{"type": "object", "required": []string{"amount_kobo"}, "properties": map[string]any{"amount_kobo": map[string]any{"type": "integer"}}}},
		"steps":   []any{map[string]any{"id": "total", "type": "transform", "config": map[string]any{"output": map[string]any{"kobo": "=trigger.body.amount_kobo * " + factor}}}},
		"outputs": []any{map[string]any{"name": "kobo", "type": "integer", "title": "Total", "description": "The amount, doubled", "value": "=steps.total.output.kobo"}}}
}

// usesDoubling is a workflow with a template step that runs the callable
// workflow callable; note is its description.
func usesDoubling(callable, note string) map[string]any {
	return map[string]any{"schema": "wd/v1", "id": "wf_use", "version": 1, "name": "Use it", "description": note, "trigger": map[string]any{"type": "manual"},
		"inputs": map[string]any{"schema": map[string]any{"type": "object", "properties": map[string]any{"amount_kobo": map[string]any{"type": "integer"}}}},
		"steps": []any{
			map[string]any{"id": "sub", "type": "template", "workflow": callable, "input": map[string]any{"amount_kobo": "=trigger.body.amount_kobo"}},
			map[string]any{"id": "after", "type": "transform", "needs": []string{"sub"}, "config": map[string]any{"output": map[string]any{"kobo": "=steps.sub.output.kobo"}}}}}
}

// A version saved while the workflow its template step names had no
// published version pins nothing then. Publishing the version pins the
// workflow as it is at that moment, so an environment that takes
// versions by promotion keeps running that copy when the callable
// workflow is published again.
func TestTemplateStepIsPinnedWhenItsVersionIsPublished(t *testing.T) {
	ctx := t.Context()
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	owner.must(201, "POST", "/v1/environments", map[string]any{"name": "staging"})
	owner.must(200, "PUT", "/v1/environments/prod", map[string]any{"promotion_from": "staging"})

	aid := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Double it", "definition": doubling("2")})["id"].(string)
	b := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Use it", "definition": usesDoubling(aid, "")})
	bid := b["id"].(string)
	if probs := toJSON(b["problems"]); !strings.Contains(probs, "no published version") {
		t.Fatalf("saved over an unpublished workflow: %s", probs)
	}
	pins := func() (n, version int) {
		t.Helper()
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*), coalesce(max(source_version), 0) FROM workflow_template_pins WHERE workflow_id = $1 AND version = 1`, bid).Scan(&n, &version); err != nil {
			t.Fatal(err)
		}
		return n, version
	}
	if n, _ := pins(); n != 0 {
		t.Fatalf("pinned at save: %d", n)
	}
	// Not publishable while there is nothing to pin.
	if e := owner.must(422, "POST", "/v1/workflows/"+bid+"/versions/1/publish", nil); !strings.Contains(toJSON(e["problems"]), "no published version") {
		t.Fatalf("published with nothing to pin: %v", e)
	}
	owner.must(200, "POST", "/v1/workflows/"+aid+"/versions/1/publish", nil)
	// The draft's checks read what publishing would pin.
	if probs := owner.must(200, "GET", "/v1/workflows/"+bid+"/versions/1", nil)["problems"]; len(probs.([]any)) != 0 {
		t.Fatalf("the draft, once its callable workflow is published: %v", probs)
	}
	owner.must(200, "POST", "/v1/workflows/"+bid+"/versions/1/publish", nil)
	if n, version := pins(); n != 1 || version != 1 {
		t.Fatalf("pinned at publish: %d pins, version %d", n, version)
	}
	owner.must(200, "POST", "/v1/workflows/"+bid+"/promote", map[string]any{"from": "staging", "to": "prod"})
	runProd := func() string {
		t.Helper()
		run := owner.must(201, "POST", "/v1/workflows/"+bid+"/runs", map[string]any{"environment": "prod", "input": map[string]any{"amount_kobo": 21}})["run_id"].(string)
		w.env.Drain(t)
		return toJSON(owner.must(200, "GET", "/v1/runs/"+run, nil)["events"])
	}
	if got := runProd(); !strings.Contains(got, `"kobo":42`) {
		t.Fatalf("prod before: %s", got)
	}
	owner.must(201, "POST", "/v1/workflows/"+aid+"/versions", map[string]any{"definition": doubling("3")})
	owner.must(200, "POST", "/v1/workflows/"+aid+"/versions/2/publish", nil)
	if got := runProd(); !strings.Contains(got, `"kobo":42`) || strings.Contains(got, `"kobo":63`) {
		t.Errorf("prod ran the callable workflow's newer version, which was never promoted: %.400s", got)
	}
}

// A published version whose template step has no pin is not promoted and
// does not start: nothing reads the callable workflow's newest version in
// its place.
func TestVersionWithoutItsPinNeitherPromotesNorStarts(t *testing.T) {
	ctx := t.Context()
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	owner.must(201, "POST", "/v1/environments", map[string]any{"name": "staging"})
	owner.must(200, "PUT", "/v1/environments/prod", map[string]any{"promotion_from": "staging"})
	aid := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Double it", "definition": doubling("2")})["id"].(string)
	owner.must(200, "POST", "/v1/workflows/"+aid+"/versions/1/publish", nil)
	bid := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Use it", "definition": usesDoubling(aid, "")})["id"].(string)
	owner.must(200, "POST", "/v1/workflows/"+bid+"/versions/1/publish", nil)
	// The pin is lost, as for a version written before pins were kept.
	if _, err := w.env.DB.Admin.Exec(ctx, `DELETE FROM workflow_template_pins WHERE workflow_id = $1`, bid); err != nil {
		t.Fatal(err)
	}
	if e := owner.must(422, "POST", "/v1/workflows/"+bid+"/promote", map[string]any{"from": "staging", "to": "prod"}); !strings.Contains(toJSON(e["problems"]), "not kept with this version") {
		t.Errorf("promoted without its pin: %v", e)
	}
	if st, e := owner.do("POST", "/v1/workflows/"+bid+"/runs", map[string]any{"environment": "staging", "input": map[string]any{"amount_kobo": 21}}); st != 409 || !strings.Contains(toJSON(e), "not kept with this version") {
		t.Errorf("started without its pin: %d %v", st, e)
	}
}
