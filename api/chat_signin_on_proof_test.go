package api_test

import "testing"

// Signing in by a code to the phone or chat, once turned off, is not
// turned on again by a session alone (security review AUTH-9): the person
// closed that door on purpose, and whoever took a session would open it.
// Turning it off stays free.
func TestCodeSigninIsNotTurnedOnWithoutProof(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	owner.must(200, "PUT", "/v1/me/chat-signin", map[string]any{"on": false})
	if st, o := owner.do("PUT", "/v1/me/chat-signin", map[string]any{"on": true}); st != 403 || toJSON(o["reauth"]) != `["password"]` {
		t.Fatalf("turned on with a session alone: %d %v", st, o)
	}
	if st, o := owner.do("PUT", "/v1/me/chat-signin", map[string]any{"on": true, "password": "not the password"}); st != 403 {
		t.Fatalf("a wrong password: %d %v", st, o)
	}
	if u := owner.must(200, "GET", "/v1/me", nil)["user"].(map[string]any); u["chat_signin"] != false {
		t.Fatalf("it is on: %v", u)
	}
	if o := owner.must(200, "PUT", "/v1/me/chat-signin", map[string]any{"on": true, "password": testPassword}); o["chat_signin"] != true {
		t.Fatalf("with the password: %v", o)
	}
}
