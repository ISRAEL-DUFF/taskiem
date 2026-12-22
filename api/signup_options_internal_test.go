package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// The way in offers the email form first when this server cannot get a
// code to a phone (docs/onboarding.md): GET /v1/signup says so.
func TestSignupOptionsPhoneCodes(t *testing.T) {
	read := func(s *Server) map[string]any {
		t.Helper()
		rec := httptest.NewRecorder()
		s.signupOptions(rec, httptest.NewRequest(http.MethodGet, "/v1/signup", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d", rec.Code)
		}
		var out map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	if got := read(&Server{}); got["enabled"] != false || got["phone_codes"] != false {
		t.Fatalf("nothing set up: %v", got)
	}
	if got := read(&Server{AllowSignup: true}); got["enabled"] != true || got["phone_codes"] != false {
		t.Fatalf("email only: %v", got)
	}
	if got := read(&Server{AllowSignup: true, PhoneCodesToChat: true}); got["enabled"] != true || got["phone_codes"] != true {
		t.Fatalf("phone codes in test mode: %v", got)
	}
}
