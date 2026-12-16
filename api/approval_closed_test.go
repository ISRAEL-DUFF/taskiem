package api_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// closingFlow is an approval in two levels (credit officer, then head of
// credit) that expires after an hour.
const closingFlow = `{"schema":"wd/v1","id":"wf_close","version":1,"name":"loan","trigger":{"type":"manual"},
  "steps":[{"id":"ok","type":"approval","config":{"policy":"two_levels","timeout":"1h","subject":{"amount":"=trigger.body.amount"}}},
           {"id":"done","type":"transform","needs":["ok"],"config":{"output":"=steps.ok.output.decision"}}]}`

// closingWorld is a business whose head of credit (Carol) has Telegram
// linked, and whose credit officer (Bob) has not, with a run of
// closingFlow waiting on levels.
func closingWorld(t *testing.T, levels string) (w *tgWorld, bob, carol *client, run string, carolAcct int64) {
	t.Helper()
	w = newTGWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	bob = w.member(t, owner, "bob@acme.test", "credit_officer")
	carol = w.member(t, owner, "carol@acme.test", "head_of_credit")
	carolAcct = 7301
	w.link(t, carol, carolAcct, "carol")
	owner.must(201, "PUT", "/v1/policies/two_levels", map[string]any{"document": json.RawMessage(`{"rules":[{"levels":` + levels + `}]}`)})
	wf := publishFlow(t, owner, closingFlow)
	run = owner.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"input": map[string]any{"amount": 5000}})["run_id"].(string)
	w.env.Drain(t)
	return w, bob, carol, run, carolAcct
}

// edits are the Telegram edits of one message.
func edits(w *tgWorld, acct, msg int64) []string {
	var out []string
	for _, c := range w.bot.Calls("editMessageText") {
		if c.ChatID == acct && c.MessageID == msg {
			out = append(out, c.Text)
		}
	}
	return out
}

// A two-level approval that expires after its level 1 vote: the level 2
// request is closed as expired, not as "Approved by Bob" (the vote did not
// end it).
func TestApprovalClosedExpiredAfterALevelOneVote(t *testing.T) {
	w, bob, _, run, carolAcct := closingWorld(t, `[{"role":"credit_officer"},{"role":"head_of_credit"}]`)
	ctx := context.Background()
	if res := bob.must(200, "POST", "/v1/approvals/"+run+"/ok", map[string]any{"decision": "approved"}); res["status"] != "open" || res["level"] != float64(2) {
		t.Fatalf("after level 1: %v", res)
	}
	w.srv.WaitBackground()
	w.tick(t)
	req := w.bot.Last(t, carolAcct)
	if len(req.Keyboard) != 2 || !strings.Contains(req.Text, "Approval needed") {
		t.Fatalf("carol's level 2 request: %+v", req)
	}

	// The hour passes: the approval expires.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE timers SET fire_at = now() - interval '1 second' WHERE run_id = $1 AND kind = 'approval_timeout'`, run); err != nil {
		t.Fatal(err)
	}
	w.env.Drain(t)
	var status string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status FROM approvals WHERE run_id = $1 AND step_id = 'ok'`, run).Scan(&status); err != nil || status != "expired" {
		t.Fatalf("the approval: %q %v", status, err)
	}
	w.tick(t)
	got := edits(w, carolAcct, req.MessageID)
	if len(got) != 1 || !strings.Contains(got[0], "This request expired.") || strings.Contains(got[0], "Approved by") {
		t.Fatalf("carol's request closed as: %q", got)
	}
}

// A Telegram edit refused for a while (flood control) is tried again on a
// later tick, once its wait is over, and goes then; a message claimed by
// another closer is left to it; an edit Telegram refuses for good is let
// go after one try.
func TestApprovalClosedRetriedAfterATemporaryFailure(t *testing.T) {
	w, _, carol, run, carolAcct := closingWorld(t, `[{"role":"head_of_credit"}]`)
	ctx := context.Background()
	w.tick(t)
	req := w.bot.Last(t, carolAcct)
	if len(req.Keyboard) != 2 {
		t.Fatalf("carol's request: %+v", req)
	}
	row := func() (closed bool, tries int, next *time.Time, why string) {
		t.Helper()
		var e *string
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT closed_at IS NOT NULL, close_tries, close_next_at, close_error FROM approval_messages WHERE run_id = $1`,
			run).Scan(&closed, &tries, &next, &e); err != nil {
			t.Fatal(err)
		}
		if e != nil {
			why = *e
		}
		return closed, tries, next, why
	}

	// Decided in the app while Telegram holds back: nothing changed, the
	// message open still, to be tried again in a minute or more.
	w.bot.FailNextEdit(429, 30)
	carol.must(200, "POST", "/v1/approvals/"+run+"/ok", map[string]any{"decision": "approved"})
	w.srv.WaitBackground()
	if got := edits(w, carolAcct, req.MessageID); len(got) != 0 {
		t.Fatalf("edited despite the 429: %q", got)
	}
	closed, tries, next, why := row()
	if closed || tries != 1 || next == nil || time.Until(*next) < 30*time.Second || !strings.Contains(why, "retry after") {
		t.Fatalf("after the 429: closed %v, tries %d, next %v, %q", closed, tries, next, why)
	}
	// Not before its wait is over.
	w.tick(t)
	if got := edits(w, carolAcct, req.MessageID); len(got) != 0 {
		t.Fatalf("tried again too soon: %q", got)
	}
	// The wait over, but another closer holds it: left to them.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE approval_messages SET close_next_at = now() - interval '1 second', closing_until = now() + interval '1 minute' WHERE run_id = $1`, run); err != nil {
		t.Fatal(err)
	}
	w.tick(t)
	if got := edits(w, carolAcct, req.MessageID); len(got) != 0 {
		t.Fatalf("sent while claimed elsewhere: %q", got)
	}
	// Free again: the next tick closes it, once.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE approval_messages SET closing_until = NULL WHERE run_id = $1`, run); err != nil {
		t.Fatal(err)
	}
	w.tick(t)
	w.tick(t)
	got := edits(w, carolAcct, req.MessageID)
	if len(got) != 1 || !strings.Contains(got[0], "Approved by ") {
		t.Fatalf("after the retry: %q", got)
	}
	if closed, _, _, why := row(); !closed || why != "" {
		t.Fatalf("not closed after the retry: %v %q", closed, why)
	}

	// Refused for good (the message can no longer be edited): let go after
	// one try.
	w2, _, carol2, run2, _ := closingWorld(t, `[{"role":"head_of_credit"}]`)
	w2.tick(t)
	w2.bot.FailEdits(true)
	carol2.must(200, "POST", "/v1/approvals/"+run2+"/ok", map[string]any{"decision": "approved"})
	w2.srv.WaitBackground()
	var closed2 bool
	var tries2 int
	if err := w2.env.DB.Admin.QueryRow(ctx, `SELECT closed_at IS NOT NULL, close_tries FROM approval_messages WHERE run_id = $1`, run2).Scan(&closed2, &tries2); err != nil {
		t.Fatal(err)
	}
	if !closed2 || tries2 != 1 {
		t.Fatalf("refused for good: closed %v, tries %d", closed2, tries2)
	}
}
