package api_test

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// streamClosed reports whether a stream ends within d (events until then
// pass).
func streamClosed(events <-chan streamEvent, d time.Duration) bool {
	timeout := time.After(d)
	for {
		select {
		case _, open := <-events:
			if !open {
				return true
			}
		case <-timeout:
			return false
		}
	}
}

// A stream opened before its session was ended closes at the next
// re-check, not half an hour later (security review CHAN-10, CUST-3): the
// business's chat stream, a run's stream and the person's own live
// connection each sign their viewer in again every so often.
func TestRevokedSessionsStreamsClose(t *testing.T) {
	ctx := context.Background()
	w, sms := phoneWorld(t)
	w.srv.PageLiveRecheck = 500 * time.Millisecond
	owner := w.tenant(t, "Acme", "owner@acme.test")
	wf := publishFlow(t, owner, loanFlow)
	run := owner.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"input": map[string]any{"bvn": "22212345678", "amount": 5000}})["run_id"].(string)

	// A second session of the owner's holds the streams; the first stays.
	held := w.login(t, "owner@acme.test", testPassword)
	chat, stopChat := openStream(t, held, "/v1/chat/stream")
	defer stopChat()
	runs, stopRuns := openStream(t, held, "/v1/runs/"+run+"/stream")
	defer stopRuns()
	if ev := next(chat, "ready", 5*time.Second, nil); ev == nil {
		t.Fatal("the chat stream did not open")
	}
	// Open, they stay open across re-checks.
	if streamClosed(chat, 1500*time.Millisecond) {
		t.Fatal("the chat stream of a live session closed")
	}
	held.must(204, "POST", "/v1/auth/logout", nil)
	if !streamClosed(chat, 5*time.Second) {
		t.Error("the chat stream outlived its session")
	}
	if !streamClosed(runs, 5*time.Second) {
		t.Error("the run stream outlived its session")
	}

	// The person's own live connection, on a phone then signed out.
	const tolu = "+2348031231801"
	phone, _ := phoneIn(t, w, sms, tolu, appDevice("0192f000-0000-7000-8000-00000000a801"))
	live, stopLive := openStream(t, phone, "/v1/me/live")
	defer stopLive()
	if ev := next(live, "ready", 5*time.Second, nil); ev == nil {
		t.Fatal("the live connection did not open")
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE sessions s SET revoked_at = now() FROM user_phones p WHERE p.number = $1 AND s.user_id = p.user_id`, tolu); err != nil {
		t.Fatal(err)
	}
	if !streamClosed(live, 5*time.Second) {
		t.Error("the live connection outlived its session")
	}
}

// A member who loses the right to read runs loses the open stream too.
func TestRunStreamEndsWithThePermission(t *testing.T) {
	w := newWorld(t)
	w.srv.PageLiveRecheck = 500 * time.Millisecond
	owner := w.tenant(t, "Acme", "owner@acme.test")
	wf := publishFlow(t, owner, loanFlow)
	run := owner.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"input": map[string]any{"bvn": "22212345678", "amount": 5000}})["run_id"].(string)
	bob := addMember(t, w, owner, "bob", "viewer")
	runs, stop := openStream(t, bob, "/v1/runs/"+run+"/stream")
	defer stop()
	if streamClosed(runs, 1500*time.Millisecond) {
		t.Fatal("a member's run stream closed")
	}
	owner.must(204, "POST", "/v1/staff/"+memberID(t, owner, "bob@acme.test")+"/remove", nil)
	if !streamClosed(runs, 5*time.Second) {
		t.Error("the run stream outlived the membership")
	}
}

// One person holds eight run streams; the ninth is told to wait.
func TestRunStreamsAreCappedPerPerson(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	wf := publishFlow(t, owner, loanFlow)
	run := owner.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"input": map[string]any{"bvn": "22212345678", "amount": 5000}})["run_id"].(string)
	for i := 0; i < 8; i++ {
		_, stop := openStream(t, owner, "/v1/runs/"+run+"/stream")
		defer stop()
	}
	req, _ := http.NewRequest("GET", w.base+"/v1/runs/"+run+"/stream", nil)
	req.Header.Set("Authorization", "Bearer "+owner.token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != 429 || resp.Header.Get("Retry-After") == "" {
		t.Errorf("the ninth: %d", resp.StatusCode)
	}
	// Another person's are their own.
	bob := addMember(t, w, owner, "bob", "viewer")
	_, stop := openStream(t, bob, "/v1/runs/"+run+"/stream")
	stop()
}
