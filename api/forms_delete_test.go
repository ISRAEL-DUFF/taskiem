package api_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// A form deleted (docs/forms.md, In the web app): its link and its workflow
// stop, it leaves the lists, its answers stay, and publishing again brings
// it back at the same address.
func TestDeleteForm(t *testing.T) {
	w := formsWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	other := w.tenant(t, "Beta", "owner@beta.test")
	wf := publishFlow(t, owner, membersForm)
	forms := func(q string) []any { return owner.must(200, "GET", "/v1/forms"+q, nil)["forms"].([]any) }
	live := map[string]any{}
	for _, f := range forms("") {
		if m := f.(map[string]any); m["environment"] == "prod" {
			live = m
		}
	}
	id := live["id"].(string)
	owner.must(201, "POST", "/v1/forms/"+id+"/submissions", map[string]any{"answers": map[string]any{"days": 3, "reason": "Rest"}})

	other.must(404, "DELETE", "/v1/forms/"+id, nil)
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "view@acme.test", "password": testPassword, "roles": []string{"viewer"}})
	w.login(t, "view@acme.test", testPassword).must(403, "DELETE", "/v1/forms/"+id, nil)

	owner.must(204, "DELETE", "/v1/forms/"+id, nil)
	owner.must(204, "DELETE", "/v1/forms/"+id, nil) // again: nothing to do
	if l := forms(""); len(l) != 0 {
		t.Fatalf("listed once deleted: %v", l)
	}
	gone := forms("?deleted=include")
	if len(gone) == 0 || gone[0].(map[string]any)["deleted_at"] == nil || gone[0].(map[string]any)["status"] != "closed" {
		t.Fatalf("the deleted forms: %v", gone)
	}
	if st, _ := owner.do("POST", "/v1/forms/"+id+"/submissions", map[string]any{"answers": map[string]any{"days": 3, "reason": "Rest"}}); st < 400 {
		t.Fatalf("a deleted form took an answer: %d", st)
	}
	if e := owner.must(409, "PATCH", "/v1/forms/"+id, map[string]any{"status": "live"}); !strings.Contains(e["error"].(string), "deleted") {
		t.Fatalf("reopened: %v", e)
	}
	if l := owner.must(200, "GET", "/v1/form-submissions?form="+id, nil)["submissions"].([]any); len(l) != 1 {
		t.Fatalf("its answers: %v", l)
	}
	var deployed, triggers int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT (SELECT count(*) FROM deployments WHERE workflow_id = $1), (SELECT count(*) FROM triggers WHERE workflow_id = $1)`, wf).
		Scan(&deployed, &triggers); err != nil || deployed+triggers != 0 {
		t.Fatalf("still deployed: %d %d %v", deployed, triggers, err)
	}

	// Brought back: as it was, open, at the same address.
	other.must(404, "POST", "/v1/forms/"+id+"/restore", nil)
	if f := owner.must(200, "POST", "/v1/forms/"+id+"/restore", nil); f["status"] != "live" || f["public_id"] != live["public_id"] || f["deleted_at"] != nil || f["submissions"] != float64(1) {
		t.Fatalf("restored: %v", f)
	}
	owner.must(201, "POST", "/v1/forms/"+id+"/submissions", map[string]any{"answers": map[string]any{"days": 1, "reason": "Rest"}})
	owner.must(204, "DELETE", "/v1/forms/"+id, nil)

	// A new version published: back, open, at the same address.
	owner.must(201, "POST", "/v1/workflows/"+wf+"/versions", map[string]any{"definition": json.RawMessage(strings.Replace(membersForm, "Leave request", "Time off", 1))})
	owner.must(200, "POST", "/v1/workflows/"+wf+"/versions/2/publish", nil)
	back := map[string]any{}
	for _, f := range forms("") {
		if m := f.(map[string]any); m["environment"] == "prod" {
			back = m
		}
	}
	if back["id"] != id || back["public_id"] != live["public_id"] || back["status"] != "live" || back["submissions"] != float64(2) {
		t.Fatalf("published again: %v", back)
	}

	// One never published goes by its workflow; a workflow with no form does not.
	draft := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "CV", "definition": json.RawMessage(filesForm)})["id"].(string)
	owner.must(204, "DELETE", "/v1/forms/"+draft, nil)
	for _, x := range owner.must(200, "GET", "/v1/workflows", nil)["workflows"].([]any) {
		if m := x.(map[string]any); m["id"] == draft && m["form_deleted_at"] == nil {
			t.Fatalf("the draft: %v", m)
		}
	}
	plain := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Plain", "definition": json.RawMessage(`{"schema":"wd/v1","id":"wf_plain","version":1,"name":"Plain","trigger":{"type":"manual"},"steps":[{"id":"n","type":"transform","config":{"output":{"x":1}}}]}`)})["id"].(string)
	owner.must(404, "DELETE", "/v1/forms/"+plain, nil)
}
