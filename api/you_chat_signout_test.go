package api_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// "sign out everywhere" in the Taskiem chat on You, by a person with no
// business: asked first, left at No; at Yes every session of theirs ends,
// this one too. Its other forms are the same.
func TestYouSignOutEverywhere(t *testing.T) {
	w := newYouPayWorld(t)
	tolu, _ := phoneIn(t, w.world, w.sms, "+2348031119081", appDevice(uuid.NewString()))
	other, _ := phoneIn(t, w.world, w.sms, "+2348031119081", appDevice(uuid.NewString()))
	bola, _ := phoneIn(t, w.world, w.sms, "+2348031119082", appDevice(uuid.NewString()))
	say := func(body map[string]any) string {
		return fmt.Sprint(tolu.must(200, "POST", "/v1/me/taskiem-chat", body)["messages"])
	}
	for _, words := range []string{"sign out everywhere", "Log out everywhere.", "sign out all", "sign out of the web"} {
		if r := say(map[string]any{"text": words}); !strings.Contains(r, "Shall I do it?") {
			t.Fatalf("%s, asked: %q", words, r)
		}
		if r := say(map[string]any{"text": "no"}); strings.Contains(r, "Signed out") {
			t.Fatalf("%s, no: %q", words, r)
		}
	}
	other.must(200, "GET", "/v1/me", nil)
	say(map[string]any{"text": "sign out everywhere"})
	if r := say(map[string]any{"text": "yes"}); !strings.Contains(r, "2 session(s) ended") {
		t.Fatalf("yes: %q", r)
	}
	other.must(401, "GET", "/v1/me", nil)
	tolu.must(401, "GET", "/v1/me", nil)
	bola.must(200, "GET", "/v1/me", nil)
}
