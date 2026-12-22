package api_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// A customers' tool runs only a workflow that reads, and that holds for
// the workflow as prod runs it when the customer starts the tool, not
// only as it was when the tool was saved. Once the workflow it runs is
// published with a step that writes, the tool is not started for a
// customer, and it is started again once the workflow reads again.
func TestCustomersToolIsNotStartedOnceItsChildWrites(t *testing.T) {
	w := newDoorShopWorld(t)
	owner := w.owner
	child := func(write string) json.RawMessage {
		steps := `{"id":"look","type":"transform","config":{"output":{"ref":"=trigger.body.ref"}}}`
		if write != "" {
			steps += `,{"id":"tell","type":"http","needs":["look"],"config":{"class":"unsafe_write","method":"POST","url":"https://hooks.example.test/` + write + `","body":{"ref":"=trigger.body.ref"}}}`
		}
		return json.RawMessage(`{"schema":"wd/v1","id":"wf_child","version":1,"name":"Look it up","trigger":{"type":"subflow"},
		"inputs":{"schema":{"type":"object","required":["ref"],"additionalProperties":false,"properties":{"ref":{"type":"string"}}}},
		"outputs":[{"name":"ref","type":"string","title":"Ref","description":"The order","value":"=steps.look.output.ref"}],
		"steps":[` + steps + `]}`)
	}
	cid := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Look it up", "definition": child("")})["id"].(string)
	owner.must(200, "POST", "/v1/workflows/"+cid+"/versions/1/publish", nil)
	tool := json.RawMessage(`{"schema":"wd/v1","id":"wf_find","version":1,"name":"Find it","trigger":{"type":"manual"},
		"inputs":{"schema":{"type":"object","required":["ref"],"properties":{"ref":{"type":"string","title":"Order number","maxLength":20}}}},
		"outputs":[{"name":"ref","type":"string","title":"Ref","description":"The order","value":"=steps.sub.output.outputs.ref","public":true}],
		"tool":{"name":"Find it","command":"find-it","about":"Where your order is","for":"customers","answer":{"type":"text","text":"='Found ' + outputs.ref"}},
		"steps":[{"id":"sub","type":"subflow","config":{"workflow":"` + cid + `"},"input":{"ref":"=trigger.body.ref"}}]}`)
	tl := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Find", "definition": tool})
	if probs := tl["problems"].([]any); len(probs) != 0 {
		t.Fatalf("the tool: %v", probs)
	}
	owner.must(200, "POST", "/v1/workflows/"+tl["id"].(string)+"/versions/1/publish", nil)

	tolu, _ := w.personIn(t, "+2348031110101")
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	start := func() (int, map[string]any) {
		return tolu.do("POST", "/v1/me/chats/"+chat+"/tools/find-it/start", map[string]any{"input": map[string]any{"ref": "A-100"}})
	}
	offered := func() bool {
		t.Helper()
		return strings.Contains(toJSON(tolu.must(200, "GET", "/v1/me/chats/"+chat+"/tools", nil)), "find-it")
	}
	if st, body := start(); st != 200 || !offered() {
		t.Fatalf("the tool while its child reads: %d %v, offered %v", st, body, offered())
	}
	publish := func(v int, def json.RawMessage) {
		t.Helper()
		owner.must(201, "POST", "/v1/workflows/"+cid+"/versions", map[string]any{"definition": def})
		owner.must(200, "POST", "/v1/workflows/"+cid+"/versions/"+string(rune('0'+v))+"/publish", nil)
		if got := deployedIn(t, owner, cid); got["prod"] != v {
			t.Fatalf("the child in prod: %v", got)
		}
	}
	publish(2, child("out"))
	st, body := start()
	if st == 200 {
		t.Errorf("a customer started a customers' tool whose child now posts outside: %v", body)
	} else if st != 409 || body["not_offered"] != true {
		t.Errorf("the refusal: %d %v", st, body)
	}
	if offered() {
		t.Error("the tool is still on the customer's list")
	}
	// A confirmation given while the child read does not start it either.
	publish(3, child(""))
	st, body = start()
	if st != 200 || !offered() {
		t.Fatalf("the tool once its child reads again: %d %v", st, body)
	}
	publish(4, child("again"))
	confirm, _ := body["confirm"].(string)
	if st, out := tolu.do("POST", "/v1/me/chats/"+chat+"/tools/find-it/confirm", map[string]any{"confirm": confirm, "input": map[string]any{"ref": "A-100"}}); st == 201 || st == 200 {
		t.Errorf("a confirmation from before the child wrote started the run: %d %v", st, out)
	}
}

// A customers' tool's run that waits before it runs another workflow
// starts that workflow as prod runs it when the step is reached. If the
// workflow was published again with a step that writes while the run
// waited, the step fails and the workflow is not run.
func TestCustomersToolRunDoesNotStartAChildThatWritesSinceItStarted(t *testing.T) {
	w := newDoorShopWorld(t)
	owner := w.owner
	child := func(write bool) json.RawMessage {
		steps := `{"id":"look","type":"transform","config":{"output":{"ref":"=trigger.body.ref"}}}`
		if write {
			steps += `,{"id":"tell","type":"http","needs":["look"],"config":{"class":"unsafe_write","method":"POST","url":"https://hooks.example.test/out","body":{"ref":"=trigger.body.ref"}}}`
		}
		return json.RawMessage(`{"schema":"wd/v1","id":"wf_child","version":1,"name":"Look it up","trigger":{"type":"subflow"},
		"inputs":{"schema":{"type":"object","required":["ref"],"additionalProperties":false,"properties":{"ref":{"type":"string"}}}},
		"outputs":[{"name":"ref","type":"string","title":"Ref","description":"The order","value":"=steps.look.output.ref"}],
		"steps":[` + steps + `]}`)
	}
	cid := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Look it up", "definition": child(false)})["id"].(string)
	owner.must(200, "POST", "/v1/workflows/"+cid+"/versions/1/publish", nil)
	tool := json.RawMessage(`{"schema":"wd/v1","id":"wf_find","version":1,"name":"Find it","trigger":{"type":"manual"},
		"inputs":{"schema":{"type":"object","required":["ref"],"properties":{"ref":{"type":"string","title":"Order number","maxLength":20}}}},
		"outputs":[{"name":"ref","type":"string","title":"Ref","description":"The order","value":"=steps.sub.output.outputs.ref","public":true}],
		"tool":{"name":"Find it","command":"find-it","about":"Where your order is","for":"customers","answer":{"type":"text","text":"='Found ' + outputs.ref"}},
		"steps":[{"id":"hold","type":"wait","config":{"duration":"1s"}},
			{"id":"sub","type":"subflow","needs":["hold"],"config":{"workflow":"` + cid + `"},"input":{"ref":"=trigger.body.ref"}}]}`)
	tl := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Find", "definition": tool})
	if probs := tl["problems"].([]any); len(probs) != 0 {
		t.Fatalf("the tool: %v", probs)
	}
	owner.must(200, "POST", "/v1/workflows/"+tl["id"].(string)+"/versions/1/publish", nil)

	tolu, _ := w.personIn(t, "+2348031110101")
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	in := map[string]any{"ref": "A-100"}
	asked := tolu.must(200, "POST", "/v1/me/chats/"+chat+"/tools/find-it/start", map[string]any{"input": in})
	confirm, _ := asked["confirm"].(string)
	if confirm == "" {
		t.Fatalf("a tool that waits asks first: %v", asked)
	}
	run := tolu.must(201, "POST", "/v1/me/chats/"+chat+"/tools/find-it/confirm", map[string]any{"confirm": confirm, "input": in})["run_id"].(string)

	// While the run waits, the workflow it will run is published again,
	// now posting outside.
	owner.must(201, "POST", "/v1/workflows/"+cid+"/versions", map[string]any{"definition": child(true)})
	owner.must(200, "POST", "/v1/workflows/"+cid+"/versions/2/publish", nil)

	ctx := context.Background()
	var status string
	for i := 0; i < 150; i++ {
		w.env.Drain(t)
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status FROM runs WHERE id = $1`, run).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != "running" && status != "waiting" && status != "queued" {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	var children int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM runs WHERE parent_run_id = $1`, run).Scan(&children); err != nil {
		t.Fatal(err)
	}
	if children != 0 || status != "failed" {
		t.Fatalf("the tool's run is %s and started %d run(s) of a workflow that now writes", status, children)
	}
	var why string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT payload::text FROM run_events WHERE run_id = $1 AND type = 'StepFailed' AND step_id = 'sub'`, run).Scan(&why); err != nil {
		t.Fatalf("the failed step: %v", err)
	}
	if !strings.Contains(why, "a tool for customers runs only a workflow that reads") {
		t.Errorf("the step failed with: %s", why)
	}
}

// A workflow a customers' tool runs must only read, and is not taken at
// its own word for it: a container step that says its class is read is
// the step's own say-so, so the tool is refused when it is saved. One of
// the business's own tools may run the same workflow.
func TestCustomersToolDoesNotRunAChildThatOnlySaysItReads(t *testing.T) {
	w := newDoorShopWorld(t)
	owner := w.owner
	child := json.RawMessage(`{"schema":"wd/v1","id":"wf_child","version":1,"name":"Look it up","trigger":{"type":"subflow"},
		"inputs":{"schema":{"type":"object","required":["ref"],"additionalProperties":false,"properties":{"ref":{"type":"string"}}}},
		"outputs":[{"name":"ref","type":"string","title":"Ref","description":"The order","value":"=steps.out.output.ref"}],
		"steps":[{"id":"look","type":"container","input":{"ref":"=trigger.body.ref"},"config":{"image":"registry.example.test/look@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef","command":["/bin/look"],"class":"read"}},
			{"id":"out","type":"transform","needs":["look"],"config":{"output":{"ref":"=trigger.body.ref"}}}]}`)
	made := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Look it up", "definition": child})
	cid := made["id"].(string)
	owner.must(200, "POST", "/v1/workflows/"+cid+"/versions/1/publish", nil)
	tool := func(audience string) json.RawMessage {
		return json.RawMessage(`{"schema":"wd/v1","id":"wf_find","version":1,"name":"Find it","trigger":{"type":"manual"},
		"inputs":{"schema":{"type":"object","required":["ref"],"properties":{"ref":{"type":"string","title":"Order number","maxLength":20}}}},
		"outputs":[{"name":"ref","type":"string","title":"Ref","description":"The order","value":"=steps.sub.output.outputs.ref","public":true}],
		"tool":{"name":"Find it","command":"find-it","about":"Where your order is","for":"` + audience + `","answer":{"type":"text","text":"='Found ' + outputs.ref"}},
		"steps":[{"id":"sub","type":"subflow","config":{"workflow":"` + cid + `"},"input":{"ref":"=trigger.body.ref"}}]}`)
	}
	reads := "a tool for customers runs only a workflow that reads"
	if probs := toJSON(owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Find", "definition": tool("customers")})["problems"]); !strings.Contains(probs, reads) {
		t.Errorf("a customers' tool that runs a workflow with a container step: %s (the child's own problems: %v)", probs, made["problems"])
	}
	if probs := toJSON(owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Find for us", "definition": tool("members")})["problems"]); strings.Contains(probs, reads) {
		t.Errorf("one of the business's own tools: %s", probs)
	}
}
