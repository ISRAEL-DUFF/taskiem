package api_test

import (
	"encoding/base64"
	"testing"
)

// Resetting a member's passkeys is a factor change, so it asks what one
// asks: a fresh proof that the caller is the person, not only a holder of
// their session. And it is for someone else's lost passkeys: one's own are
// removed under Account, each behind its own proof. Otherwise a taken
// session of an owner deletes the owner's passkeys with no assertion, and
// the owner's password then enrols another's.
func TestPasskeyResetAsksProofAndIsNeverOnesOwn(t *testing.T) {
	w := passkeyWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	key := addPasskey(t, owner, "Laptop")
	taken := w.passkeyLogin(t, key, 200) // the session someone took
	self := userID(t, taken).String()

	// One's own id is refused, with a proof or without.
	id := base64.RawURLEncoding.EncodeToString(key.CredID)
	if st, body := taken.do("DELETE", "/v1/me/passkeys/"+id, nil); st != 403 || toJSON(body["reauth"]) != `["passkey"]` {
		t.Fatalf("DELETE /v1/me/passkeys with no proof: %d %v", st, body)
	}
	if st, body := taken.do("DELETE", "/v1/members/"+self+"/passkeys", nil); st != 403 {
		t.Fatalf("resetting one's own passkeys with no proof: %d %v, want 403", st, body)
	}
	if st, body := taken.do("DELETE", "/v1/members/"+self+"/passkeys", map[string]any{"passkey": reauth(t, taken, key, "passkey.reset/"+self)}); st != 403 {
		t.Fatalf("resetting one's own passkeys with a proof: %d %v, want 403", st, body)
	}
	w.passkeyLogin(t, key, 200) // the owner's passkey stands

	// Another member's: the session alone is not enough.
	taken.must(201, "POST", "/v1/members", map[string]any{"email": "ada@acme.test", "password": testPassword, "roles": []string{"approver"}})
	ada := memberID(t, taken, "ada@acme.test")
	adaKey := addPasskey(t, w.login(t, "ada@acme.test", testPassword), "Phone")
	if st, body := taken.do("DELETE", "/v1/members/"+ada+"/passkeys", nil); st != 403 || toJSON(body["reauth"]) != `["passkey"]` {
		t.Fatalf("resetting a member's passkeys with no proof: %d %v, want 403 reauth", st, body)
	}
	// A proof asked for another change does not pass.
	if st, body := taken.do("DELETE", "/v1/members/"+ada+"/passkeys", map[string]any{"passkey": reauth(t, taken, key, "passkey.add")}); st != 403 {
		t.Fatalf("resetting a member's passkeys with a proof for something else: %d %v", st, body)
	}
	w.passkeyLogin(t, adaKey, 200)
	// An API key is not a person and has no proof to give.
	apiKey := keyForPasskey(t, taken, key, "", "member.manage")
	if st, body := apiKey.do("DELETE", "/v1/members/"+ada+"/passkeys", nil); st != 403 {
		t.Fatalf("an API key reset a member's passkeys: %d %v", st, body)
	}
	w.passkeyLogin(t, adaKey, 200)
	// With the owner's own fresh proof it is done.
	taken.must(204, "DELETE", "/v1/members/"+ada+"/passkeys", map[string]any{"passkey": reauth(t, taken, key, "passkey.reset/"+ada)})
	w.passkeyLogin(t, adaKey, 401)
}
