package api_test

import (
	"encoding/json"
	"testing"
)

// Whoever accepts a repair chose to put it in: with four-eyes on prod
// they are one of its authors, and stay so after someone else edits a
// word of it. They do not promote the result; someone who wrote and
// accepted none of it does.
func TestWhoeverAcceptsARepairIsOneOfItsAuthors(t *testing.T) {
	rw := newRepairWorld(t, patcher{class: "data", replace: [2]string{missingCustomer, defaulted}}.respond)
	alice := addMember(t, rw.world, rw.owner, "alice", "admin")
	bob := addMember(t, rw.world, rw.owner, "bob", "admin")
	carol := addMember(t, rw.world, rw.owner, "carol", "admin")
	rw.owner.must(204, "PUT", "/v1/secrets/prod/charge_memo", map[string]any{"value": "m"})
	// Prod takes versions by promotion from staging, with a second
	// person. It runs version 1, where a run fails.
	rw.owner.must(201, "POST", "/v1/environments", map[string]any{"name": "staging"})
	rw.owner.must(200, "PUT", "/v1/environments/prod", map[string]any{"promotion_from": "staging"})
	rw.owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish_environments": []string{"prod"}})
	for _, env := range []string{"dev", "staging"} {
		rw.owner.must(204, "PUT", "/v1/secrets/"+env+"/charge_memo", map[string]any{"value": "m"})
	}
	wf := rw.publish(t, stepCharge+","+stepVerify+","+stepNotify)
	carol.must(200, "POST", "/v1/workflows/"+wf+"/promote", toProd)
	run := rw.failRun(t, wf, map[string]any{"amount": 500, "id": "o-21"}, "failed")
	p := rw.only(t, run)

	// Alice accepts the repair: version 2, written by the repair system.
	acc := alice.must(200, "POST", "/v1/repairs/"+p["id"].(string)+"/accept", nil)
	if acc["draft_version"] != float64(2) {
		t.Fatalf("accept: %v", acc)
	}
	// Bob saves it with a word more, and publishes that: version 3.
	var def map[string]any
	raw, _ := json.Marshal(bob.must(200, "GET", "/v1/workflows/"+wf+"/versions/2", nil)["definition"])
	if err := json.Unmarshal(raw, &def); err != nil {
		t.Fatal(err)
	}
	def["description"] = "Orders, with a full stop."
	bob.must(201, "POST", "/v1/workflows/"+wf+"/versions", map[string]any{"definition": def})
	bob.must(200, "POST", "/v1/workflows/"+wf+"/versions/3/publish", nil)
	if got := deployedIn(t, rw.owner, wf); got["staging"] != 3 || got["prod"] != 1 {
		t.Fatalf("setup: %v", got)
	}

	if st, body := alice.do("POST", "/v1/workflows/"+wf+"/promote", toProd); st != 403 {
		t.Errorf("whoever accepted the repair promoted it: %d %v", st, body)
	}
	bob.must(403, "POST", "/v1/workflows/"+wf+"/promote", toProd)
	if got := deployedIn(t, rw.owner, wf); got["prod"] != 1 {
		t.Fatalf("prod runs %d", got["prod"])
	}
	carol.must(200, "POST", "/v1/workflows/"+wf+"/promote", toProd)
}
