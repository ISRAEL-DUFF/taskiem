package api_test

import (
	"encoding/json"
	"strings"
	"testing"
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
