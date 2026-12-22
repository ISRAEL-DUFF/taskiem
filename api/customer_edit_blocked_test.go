package api_test

import (
	"strings"
	"testing"
)

// A person who blocks a business has stopped its messages. That holds
// for the words of a message already sent too: the business cannot
// change what the person's copy says by editing an earlier reply.
func TestBusinessCannotEditItsReplyAfterThePersonBlocksIt(t *testing.T) {
	w := newDoorShopWorld(t)
	owner := w.owner
	tolu, _ := w.personIn(t, "+2348031110001")
	id := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	tolu.must(201, "POST", "/v1/me/chats/"+id+"/messages", map[string]any{"text": "Is the jollof ready?", "client_id": "m1"})
	thread := owner.must(200, "GET", "/v1/customer-chats", nil)["chats"].([]any)[0].(map[string]any)["id"].(string)
	msg := owner.must(201, "POST", "/v1/customer-chats/"+thread+"/messages", map[string]any{"text": "Yes, in 20 minutes", "client_id": "r1"})["id"].(string)
	// Before the block the reply can be edited, and the person sees it.
	owner.must(200, "PATCH", "/v1/customer-chats/"+thread+"/messages/"+msg, map[string]any{"text": "Yes, in 25 minutes", "edits": 0})
	theirs := func() string {
		t.Helper()
		for _, m := range tolu.must(200, "GET", "/v1/me/chats/"+id+"/messages", nil)["messages"].([]any) {
			if m := m.(map[string]any); m["id"] == msg {
				return m["body"].(string)
			}
		}
		t.Fatal("the person's copy has no such message")
		return ""
	}
	if got := theirs(); got != "Yes, in 25 minutes" {
		t.Fatalf("the person's copy before the block: %q", got)
	}

	tolu.must(200, "POST", "/v1/me/chats/"+id+"/block", nil)
	e := owner.must(409, "PATCH", "/v1/customer-chats/"+thread+"/messages/"+msg, map[string]any{"text": "Pay 5,000 to 0123456789", "edits": 1})
	if !strings.Contains(e["error"].(string), "stopped messages") {
		t.Errorf("the refusal: %v", e)
	}
	if got := theirs(); got != "Yes, in 25 minutes" {
		t.Errorf("the person's copy after the block says %q", got)
	}
	// The business's own copy is as it was too.
	if body := toJSON(owner.must(200, "GET", "/v1/customer-chats/"+thread+"/messages", nil)); strings.Contains(body, "Pay 5,000") {
		t.Errorf("the business's copy took the edit: %.300s", body)
	}
}
