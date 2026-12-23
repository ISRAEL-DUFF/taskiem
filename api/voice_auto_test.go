package api_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

const salaryRemindersFlow = `{"schema":"wd/v1","id":"wf_salaryreminders","version":1,"name":"Salary reminders","trigger":{"type":"manual"},
  "steps":[{"id":"done","type":"transform","config":{"output":{"ok":true}}}]}`

// VC5 (docs/spec/build-plan-voice-more.md): "run Salary reminders" said is
// held for Run (VD4), never run by the words alone, nor taken for paying
// salaries; "did Salary reminders run?" and "what ran today?" answered.
func TestAutomationWords(t *testing.T) {
	g := newVoiceRig(t, "Ada's Kitchen", "ada@vc5.test")
	owner := g.owner
	out := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Salary reminders", "definition": json.RawMessage(salaryRemindersFlow)})
	owner.must(200, "POST", "/v1/workflows/"+out["id"].(string)+"/versions/1/publish", nil)
	runs := func() int {
		t.Helper()
		var n int
		if err := g.w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM runs WHERE workflow_id = $1`, out["id"]).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	// Typed: never ran yet.
	if s := taskiemSays(t, owner, "did Salary reminders run?"); !strings.Contains(s, "Salary reminders* has not run yet") {
		t.Fatalf("did it run, before: %q", s)
	}
	// Said: held for Run, not run, not payroll.
	v := g.say(t, owner, "run Salary reminders")
	if v["state"] != "held" || v["action"] != "auto.run" || !strings.Contains(v["reason"].(string), "Run, or Don't run") {
		t.Fatalf("held for Run: %v", v)
	}
	if n := runs(); n != 0 {
		t.Fatalf("ran by the words alone: %d", n)
	}
	sent := owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/send", nil)
	if sent["state"] != "sent" {
		t.Fatalf("Run tapped: %v", sent)
	}
	if n := runs(); n != 1 {
		t.Fatalf("run on the tap: %d", n)
	}
	g.w.env.Drain(t)
	time.Sleep(200 * time.Millisecond)
	// Answered: typed and said.
	if s := taskiemSays(t, owner, "did Salary reminders run?"); !strings.Contains(s, "Salary reminders* last ran at") {
		t.Fatalf("did it run: %q", s)
	}
	if s := taskiemSays(t, owner, "what ran today?"); !strings.Contains(s, "1") {
		t.Fatalf("what ran: %q", s)
	}
	if v := g.say(t, owner, "did salary reminders run"); v["state"] != "answered" || !strings.Contains(v["line"].(string), "last ran at") {
		t.Fatalf("said, did it run: %v", v)
	}
	// Send all: a held run is never sent with the messages.
	v = g.say(t, owner, "run Salary reminders")
	all := owner.must(200, "POST", "/v1/voice/commands/send", map[string]any{"ids": []string{v["id"].(string)}})
	if all["sent"].(float64) != 0 || runs() != 1 {
		t.Fatalf("Send all ran it: %v", all)
	}
	// Run, or Don't run: let go, nothing run.
	owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/dont-send", nil)
	if n := runs(); n != 1 {
		t.Fatalf("ran after Don't run: %d", n)
	}
}
