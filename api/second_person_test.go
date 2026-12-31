package api_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// bell is a person's unread notifications, "title: body" each.
func bell(c *client) string {
	c.t.Helper()
	var out []string
	for _, n := range c.must(200, "GET", "/v1/notifications", nil)["notifications"].([]any) {
		m := n.(map[string]any)
		out = append(out, m["title"].(string)+": "+m["body"].(string))
	}
	return strings.Join(out, "\n")
}

// What waits for a second person rings the bell of those who may give the
// yes, and the answer, with its reason, reaches who asked.
func TestTheSecondPersonIsTold(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	pat := addMember(t, w, owner, "pat", "admin")
	ben := addMember(t, w, owner, "ben", "builder")
	view := addMember(t, w, owner, "vera", "viewer")
	owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish": true, "four_eyes_policies": true})

	// A policy: Pat hears, the owner who saved it does not; the answer
	// comes back with the reason.
	owner.must(201, "PUT", "/v1/policies/basic", map[string]any{"document": json.RawMessage(`{"rules":[{"levels":[{"role":"approver"}]}]}`)})
	if b := bell(pat); !strings.Contains(b, "Approval policy basic waits for a second person") {
		t.Errorf("pat's bell: %s", b)
	}
	for who, c := range map[string]*client{"owner": owner, "vera": view} {
		if b := bell(c); strings.Contains(b, "waits for a second person") {
			t.Errorf("%s was told: %s", who, b)
		}
	}
	pat.must(200, "POST", "/v1/policies/basic/versions/1/reject", map[string]any{"comment": "two people for big ones"})
	if b := bell(owner); !strings.Contains(b, "Approval policy basic was rejected") || !strings.Contains(b, "The reason: two people for big ones") {
		t.Errorf("owner's bell: %s", b)
	}

	// A version: whoever may publish hears, and the asker is told.
	wf := ben.must(201, "POST", "/v1/workflows", map[string]any{"name": "Rent reminder", "definition": json.RawMessage(flowDoc("wf_x", "x", "=1"))})["id"].(string)
	at := "/v1/workflows/" + wf + "/versions/1/publish"
	pat.must(202, "POST", at, nil)
	if b := bell(owner); !strings.Contains(b, "Rent reminder waits for you to publish it") {
		t.Errorf("owner's bell: %s", b)
	}
	if b := bell(pat); strings.Contains(b, "Rent reminder waits") {
		t.Errorf("the asker was told: %s", b)
	}
	mine := pat.must(200, "GET", "/v1/publish-requests", nil)["requests"].([]any)[0].(map[string]any)
	theirs := owner.must(200, "GET", "/v1/publish-requests", nil)["requests"].([]any)[0].(map[string]any)
	if mine["asked"] != true || theirs["asked"] != nil || theirs["requested_by_name"] == "" {
		t.Errorf("asked: %v, %v", mine, theirs)
	}
	owner.must(200, "POST", at+"/reject", map[string]any{"comment": "the amount is wrong"})
	if b := bell(pat); !strings.Contains(b, "Rent reminder was not published") || !strings.Contains(b, "The reason: the amount is wrong") {
		t.Errorf("pat's bell: %s", b)
	}

	// Asked again, and taken back by who asked: nothing waits.
	pat.must(202, "POST", at, nil)
	pat.must(403, "POST", at+"/approve", nil)
	pat.must(200, "POST", at+"/reject", nil)
	if reqs := owner.must(200, "GET", "/v1/publish-requests", nil)["requests"].([]any); len(reqs) != 0 {
		t.Errorf("taken back, it still waits: %v", reqs)
	}
	if st, _ := owner.do("POST", at+"/approve", nil); st != 409 {
		t.Errorf("approving a request taken back: %d", st)
	}

	// Asked again, and published another way: the request closes, and who
	// asked hears.
	pat.must(202, "POST", at, nil)
	owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish": false, "four_eyes_policies": false})
	owner.must(200, "POST", at, nil)
	if reqs := owner.must(200, "GET", "/v1/publish-requests", nil)["requests"].([]any); len(reqs) != 0 {
		t.Errorf("published, it still waits: %v", reqs)
	}
	if b := bell(pat); !strings.Contains(b, "Rent reminder is published") {
		t.Errorf("pat's bell: %s", b)
	}
}

// Saving a policy again as it is makes no version; what it would trip on is
// said; who saved it is named.
func TestSavingAPolicyTwiceAndItsWarnings(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	save := func(want int, doc string) map[string]any {
		t.Helper()
		return owner.must(want, "PUT", "/v1/policies/big", map[string]any{"document": json.RawMessage(doc)})
	}
	out := save(201, `{"rules":[{"when":"=subject.amount > 5","levels":[{"role":"finanse"}]}],"timeout":"24h","on_timeout":"escalate:owner"}`)
	said := toJSON(out["warnings"])
	if !strings.Contains(said, "Nobody has the role finanse") || !strings.Contains(said, "Every rule has a condition") || strings.Contains(said, "role owner") {
		t.Errorf("warnings: %s", said)
	}
	good := `{"rules":[{"levels":[{"role":"owner"}]}]}`
	if out := save(201, good); out["warnings"] != nil || out["version"] != float64(2) {
		t.Errorf("a sound policy: %v", out)
	}
	if out := save(200, `{ "rules": [ {"levels": [ {"role": "owner"} ]} ] }`); out["unchanged"] != true || out["version"] != float64(2) {
		t.Errorf("saved again: %v", out)
	}
	p := owner.must(200, "GET", "/v1/policies", nil)["policies"].([]any)[0].(map[string]any)
	if name, _ := p["created_by_name"].(string); name == "" || p["yours"] != true {
		t.Errorf("who saved it: %v", p)
	}
}

// Approvals are handed only to somebody who can answer them, who is told.
func TestHandingOverReachesSomebodyWhoCanAnswer(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	carol := addMember(t, w, owner, "carol", "approver", "credit_officer")
	addMember(t, w, owner, "vera", "viewer")
	dave := addMember(t, w, owner, "dave", "approver")
	ask := func(to string) map[string]any {
		return map[string]any{"to": to, "roles": []string{"credit_officer"}, "ends_at": time.Now().Add(24 * time.Hour), "reason": "leave"}
	}
	if st, body := carol.do("POST", "/v1/delegations", ask("vera@acme.test")); st != 400 || !strings.Contains(body["error"].(string), "cannot answer approvals") {
		t.Errorf("to a viewer: %d %v", st, body)
	}
	id := carol.must(201, "POST", "/v1/delegations", ask("dave@acme.test"))["id"].(string)
	if b := bell(dave); !strings.Contains(b, "handed you their approvals") || !strings.Contains(b, "credit officer") {
		t.Errorf("dave's bell: %s", b)
	}
	owner.must(204, "DELETE", "/v1/delegations/"+id, nil)
}
