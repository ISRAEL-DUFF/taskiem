package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/forms"
)

// stepModel answers every ai step with 4,000 tokens spent.
func stepModel(w *world) *ai.Fake {
	fake := &ai.Fake{Models: "claude-haiku-5-5", Respond: func(ai.Request) (*ai.Response, error) {
		return &ai.Response{Text: `{"answer":"soon"}`, JSON: json.RawMessage(`{"answer":"soon"}`), Usage: ai.Usage{InputTokens: 3000, OutputTokens: 1000}}, nil
	}}
	if w.srv.AI == nil {
		w.srv.AI = &api.AISettings{Provider: fake}
	}
	w.srv.AI.Config = ai.Config{Provider: "fake", Model: "claude-opus-5-5", StepModels: []string{"claude-haiku-5-5"}}
	w.env.AI, w.env.AIModels = fake, []string{"claude-haiku-5-5"}
	return fake
}

// aiStepFailure is why a run's ai step failed, "" when it did not.
func aiStepFailure(t *testing.T, owner *client, run string) string {
	t.Helper()
	got := owner.must(200, "GET", "/v1/runs/"+run, nil)
	if got["run"].(map[string]any)["status"] == "completed" {
		return ""
	}
	return toJSON(got["events"])
}

// A customers' tool with an ai step is started by anyone who writes to
// the business. Its model calls come out of the business's daily ceiling
// for its customers, as a customer's message read by the model does:
// past it the step fails, saying so, and the owner sees the ceiling was
// reached. The business's own people starting the same workflow are held
// to the month alone.
func TestCustomersToolAIStepIsHeldToTheCustomersCeiling(t *testing.T) {
	ctx := context.Background()
	w := newDoorShopWorld(t)
	owner := w.owner
	fake := stepModel(w.world)
	if err := w.env.Store.SetLimits(ctx, w.biz, map[string]any{"customer_ai_daily_tokens": int64(6000)}, "operator"); err != nil {
		t.Fatal(err)
	}
	w.env.Store.ForgetLimits(w.biz)
	tool := json.RawMessage(`{"schema":"wd/v1","id":"wf_ask","version":1,"name":"Ask us","trigger":{"type":"manual"},
		"inputs":{"schema":{"type":"object","required":["q"],"properties":{"q":{"type":"string","title":"Your question","maxLength":200}}}},
		"outputs":[{"name":"answer","type":"string","title":"Answer","description":"What we say","value":"=steps.read.output.answer","public":true}],
		"tool":{"name":"Ask us","command":"ask-us","about":"Ask about your order","for":"customers","answer":{"type":"text","text":"=outputs.answer"}},
		"steps":[{"id":"read","type":"ai","config":{"model":"claude-haiku-5-5","prompt":"Answer the customer's question in a few words.",
			"output_schema":{"type":"object","required":["answer"],"properties":{"answer":{"type":"string"}}}},"input":{"q":"=trigger.body.q"}}]}`)
	made := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Ask us", "definition": tool})
	if probs := made["problems"].([]any); len(probs) != 0 {
		t.Fatalf("the tool: %v", probs)
	}
	wf := made["id"].(string)
	owner.must(200, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil)

	tolu, _ := w.personIn(t, "+2348031110101")
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	ask := func(q string) string {
		t.Helper()
		in := map[string]any{"q": q}
		confirm := tolu.must(200, "POST", "/v1/me/chats/"+chat+"/tools/ask-us/start", map[string]any{"input": in})["confirm"].(string)
		run := tolu.must(201, "POST", "/v1/me/chats/"+chat+"/tools/ask-us/confirm", map[string]any{"confirm": confirm, "input": in})["run_id"].(string)
		w.env.Drain(t)
		return run
	}
	// 0 and 4,000 tokens spent are under 6,000: two are read.
	for i := range 2 {
		if why := aiStepFailure(t, owner, ask(fmt.Sprintf("Where is order %d?", i))); why != "" {
			t.Fatalf("question %d under the ceiling: %s", i, why)
		}
	}
	why := aiStepFailure(t, owner, ask("And this one?"))
	if n := len(fake.Requests()); n != 2 {
		t.Errorf("the model was asked %d times on a customer's word, want 2: the third is past the day's ceiling", n)
	}
	if !strings.Contains(why, "people outside the business") {
		t.Errorf("the third question's step: %.300s", why)
	}
	lim := owner.must(200, "GET", "/v1/limits", nil)
	if used := lim["usage"].(map[string]any)["customer_ai_tokens_today"]; used != float64(8000) {
		t.Errorf("the owner sees %v tokens spent for customers today, want 8000", used)
	}
	if hits := toJSON(lim["recent_hits"]); !strings.Contains(hits, "customer_ai_daily_tokens") {
		t.Errorf("the owner is not told the ceiling was reached: %s", hits)
	}
	// The business's own people are held to the month alone.
	mine := publishFlow(t, owner, `{"schema":"wd/v1","id":"wf_mine","version":1,"name":"Mine","trigger":{"type":"manual"},
		"steps":[{"id":"read","type":"ai","config":{"model":"claude-haiku-5-5","prompt":"Sort this.",
			"output_schema":{"type":"object","required":["answer"],"properties":{"answer":{"type":"string"}}}},"input":{"q":"=trigger.body.q"}}]}`)
	run := owner.must(201, "POST", "/v1/workflows/"+mine+"/runs", map[string]any{"input": map[string]any{"q": "Mine"}})["run_id"].(string)
	w.env.Drain(t)
	if why := aiStepFailure(t, owner, run); why != "" || len(fake.Requests()) != 3 {
		t.Errorf("the owner's own run was held to the customers' ceiling: %d calls, %.300s", len(fake.Requests()), why)
	}
}

// A public form is filled in by anyone. The ai steps of the runs it
// starts are held to the customers' daily ceiling too.
func TestPublicFormAIStepIsHeldToTheCustomersCeiling(t *testing.T) {
	ctx := context.Background()
	w := formsWorld(t)
	fake := stepModel(w)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	tenant := uuid.MustParse(owner.must(200, "GET", "/v1/me", nil)["tenant_id"].(string))
	if err := w.env.Store.SetLimits(ctx, tenant, map[string]any{"customer_ai_daily_tokens": int64(6000)}, "operator"); err != nil {
		t.Fatal(err)
	}
	w.env.Store.ForgetLimits(tenant)
	publishFlow(t, owner, `{"schema":"wd/v1","id":"wf_contact","version":1,"name":"Contact us",
		"trigger":{"type":"form","config":{"title":"Contact us","access":"public"}},
		"inputs":{"schema":{"type":"object","required":["message"],"properties":{"message":{"type":"string","maxLength":500}}}},
		"steps":[{"id":"read","type":"ai","config":{"model":"claude-haiku-5-5","prompt":"What is this message about?",
			"output_schema":{"type":"object","required":["answer"],"properties":{"answer":{"type":"string"}}}},"input":{"message":"=trigger.body.message"}}]}`)
	var form uuid.UUID
	for _, x := range owner.must(200, "GET", "/v1/forms", nil)["forms"].([]any) {
		if m := x.(map[string]any); m["environment"] == "prod" {
			form = uuid.MustParse(m["id"].(string))
		}
	}
	fill := func(n int) string {
		t.Helper()
		ref := fmt.Sprintf("FRM-PUBLIC-%d", n)
		if err := w.srv.Forms.Process(ctx, forms.Incoming{Tenant: tenant, Endpoint: &form, Reference: ref, StatusHash: forms.TokenHash(ref), Submission: forms.Submission{
			Answers: map[string]any{"message": fmt.Sprintf("Hello %d", n)}, Respondent: forms.Respondent{Kind: "anonymous"}, Channel: "direct", Submitted: time.Now()}}); err != nil {
			t.Fatal(err)
		}
		w.env.Drain(t)
		var run string
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id::text FROM runs WHERE tenant_id = $1 AND started_by = $2`, tenant, "form:"+ref).Scan(&run); err != nil {
			t.Fatalf("the run of submission %d: %v", n, err)
		}
		return run
	}
	for n := range 2 {
		if why := aiStepFailure(t, owner, fill(n)); why != "" {
			t.Fatalf("submission %d under the ceiling: %s", n, why)
		}
	}
	why := aiStepFailure(t, owner, fill(2))
	if n := len(fake.Requests()); n != 2 {
		t.Errorf("the model was asked %d times on a stranger's word, want 2", n)
	}
	if !strings.Contains(why, "people outside the business") {
		t.Errorf("the third submission's step: %.300s", why)
	}
}
