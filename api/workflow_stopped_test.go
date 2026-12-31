package api_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
)

const reminderFlow = `{"schema":"wd/v1","id":"wf_reminder","version":1,"name":"Closing reminder",
  "trigger":{"type":"schedule","config":{"cron":"0 18 * * *","timezone":"Africa/Lagos"}},
  "steps":[{"id":"x","type":"transform","config":{"output":"lock up"}}]}`

// A workflow stopped in chat is put back to work by publishing it again,
// in chat or on the web, with a publish's checks and permission; the list
// and its page say it is stopped meanwhile.
func TestStoppedWorkflowIsPublishedAgain(t *testing.T) {
	w := newWAWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	w.bind(t, owner, "+2348031110001")
	wf := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Closing reminder", "definition": json.RawMessage(reminderFlow)})["id"].(string)
	prod := func() (string, string) {
		t.Helper()
		one := owner.must(200, "GET", "/v1/workflows/"+wf, nil)["workflow"].(map[string]any)["prod"]
		for _, x := range owner.must(200, "GET", "/v1/workflows", nil)["workflows"].([]any) {
			if m := x.(map[string]any); m["id"] == wf {
				a, _ := one.(string)
				b, _ := m["prod"].(string)
				return a, b
			}
		}
		t.Fatal("not listed")
		return "", ""
	}
	want := func(state string) {
		t.Helper()
		if a, b := prod(); a != state || b != state {
			t.Fatalf("the page says %q and the list %q, want %q", a, b, state)
		}
		n := w.one(t, `SELECT count(*) FROM triggers WHERE workflow_id = $1 AND environment = 'prod' AND next_fire_at > now()`, uuid.MustParse(wf))
		if on := n == 1; on != (state == "running") {
			t.Fatalf("%s, with %d schedules", state, n)
		}
	}
	stop := func() {
		t.Helper()
		if r := w.say(t, "+2348031110001", "stop automation Closing reminder"); !strings.Contains(r, "until you publish it again") {
			t.Fatalf("stop: %q", r)
		}
		if r := w.say(t, "+2348031110001", "yes"); !strings.Contains(r, "is stopped") {
			t.Fatalf("yes: %q", r)
		}
		want("stopped")
	}
	want("")
	owner.must(200, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil)
	want("running")

	stop()
	if r := w.say(t, "+2348031110001", "publish Closing reminder"); !strings.Contains(r, "works from now on") {
		t.Fatalf("publish: %q", r)
	}
	want("running")

	stop()
	builder := w.member(t, owner, "builder@acme.test", "builder")
	builder.must(403, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil)
	want("stopped")
	owner.must(200, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil)
	want("running")

	// Where publishing needs a second person, so does putting it back.
	stop()
	owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish": true})
	if r := owner.must(202, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil); r["state"] != "pending_approval" {
		t.Fatalf("four-eyes: %v", r)
	}
	want("stopped")
	second := w.member(t, owner, "second@acme.test", "owner")
	second.must(200, "POST", "/v1/workflows/"+wf+"/versions/1/publish/approve", nil)
	want("running")

	// What an owner turned off on its own page is not turned on from here.
	owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish": false})
	stop()
	w.raw(t, `INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status) SELECT gen_random_uuid(), tenant_id, 'prod', 'iswallet', 'main', 'none', 'active' FROM workflows WHERE id = $1`, uuid.MustParse(wf))
	w.raw(t, `INSERT INTO receive_money (tenant_id, environment, connection_id, mode, wallet_id, owner_type, account_reference, sweep_workflow_id, created_by)
		SELECT f.tenant_id, 'prod', c.id, 'test', 'w1', 'client_end_business', 'ref1', f.id, 'x' FROM workflows f JOIN connections c ON c.tenant_id = f.tenant_id WHERE f.id = $1 LIMIT 1`, uuid.MustParse(wf))
	if r := owner.must(409, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil); !strings.Contains(r["error"].(string), "Payments") {
		t.Fatalf("the sweep: %v", r)
	}
	want("stopped")
	if r := w.say(t, "+2348031110001", "publish Closing reminder"); strings.Contains(r, "works from now on") || !strings.Contains(r, "turned off") {
		t.Fatalf("the sweep in chat: %q", r)
	}
}
