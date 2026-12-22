package runtime_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/runtime"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
	"github.com/israel-duff/taskiem/engine/wd"
)

// The model reads for a business's customers within bounds counted in
// the database: so many of one conversation's messages a day, so many
// tokens a day for all the business's customers (calls still running
// counted by what they reserved), and the month's budget.
func TestCustomerAIBounds(t *testing.T) {
	e := rt.New(t)
	conversation := func(subject string) uuid.UUID {
		t.Helper()
		id := uuid.Must(uuid.NewV7())
		if _, err := e.DB.Admin.Exec(ctx, `INSERT INTO customer_conversations (id, tenant_id, phone_number_id, subject_id, who) VALUES ($1, $2, 'pn1', $3, '{}')`,
			id, e.Tenant, subject); err != nil {
			t.Fatal(err)
		}
		return id
	}
	reserve := func(conv uuid.UUID, monthly, daily, estimate int64) (func(), string) {
		t.Helper()
		release, held, err := runtime.ReserveCustomerAI(ctx, e.DB.App, nil, e.Tenant, conv, "order_read", monthly, daily, estimate, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		return release, held
	}
	spend := func(kind string, tokens int) {
		t.Helper()
		if _, err := e.DB.Admin.Exec(ctx, `INSERT INTO ai_interactions (id, tenant_id, round, kind, actor, provider, model, system_digest, messages, outcome, total_tokens)
			VALUES ($1, $2, 1, $3, 'system:orders', 'fake', 'fake', 'd', '[]', 'valid', $4)`, uuid.Must(uuid.NewV7()), e.Tenant, kind, tokens); err != nil {
			t.Fatal(err)
		}
	}

	// One conversation: so many reads a day, then none, whatever is left
	// of the business's budgets. Another conversation is not held by it.
	a, b := conversation("a"), conversation("b")
	for i := range runtime.CustomerAIReadsPerDay {
		release, held := reserve(a, 0, 0, 10)
		if held != "" {
			t.Fatalf("read %d of a conversation was held by %q", i+1, held)
		}
		release()
	}
	if _, held := reserve(a, 0, 0, 10); held != runtime.CustomerAIHeldConversation {
		t.Errorf("a conversation past its reads for the day: held by %q", held)
	}
	if release, held := reserve(b, 0, 0, 10); held != "" {
		t.Errorf("another conversation: held by %q", held)
	} else {
		release()
	}
	// The count is the day's: yesterday's does not hold today's.
	if _, err := e.DB.Admin.Exec(ctx, `UPDATE customer_ai_reads SET day = day - 1 WHERE conversation_id = $1`, a); err != nil {
		t.Fatal(err)
	}
	if release, held := reserve(a, 0, 0, 10); held != "" {
		t.Errorf("a conversation the day after: held by %q", held)
	} else {
		release()
	}

	// The day's ceiling counts what was spent on customers today and
	// what calls still running have reserved; a call held back reserves
	// nothing and is not counted against its conversation.
	c := conversation("c")
	running, held := reserve(c, 0, 1000, 600)
	if held != "" {
		t.Fatalf("the first call of the day: held by %q", held)
	}
	second, held := reserve(c, 0, 1000, 600) // 600 reserved is under 1,000
	if held != "" {
		t.Fatalf("a second call under the ceiling: held by %q", held)
	}
	if _, held := reserve(c, 0, 1000, 600); held != runtime.CustomerAIHeldDay { // 1,200 reserved
		t.Errorf("calls running at once past the day's ceiling: held by %q", held)
	}
	running()
	second()
	spend("order_read", 400)
	spend("understand", 5000) // the business's own people's: not the customers'
	if release, held := reserve(c, 0, 1000, 600); held != "" {
		t.Errorf("400 of 1,000 spent on customers: held by %q", held)
	} else {
		release()
	}
	spend("order_read", 600)
	if _, held := reserve(c, 0, 1000, 600); held != runtime.CustomerAIHeldDay {
		t.Errorf("the day's ceiling spent: held by %q", held)
	}
	var reads int
	if err := e.DB.Admin.QueryRow(ctx, `SELECT reads FROM customer_ai_reads WHERE conversation_id = $1`, c).Scan(&reads); err != nil || reads != 3 {
		t.Errorf("reads counted against the conversation: %d %v", reads, err)
	}
	// The day's ceiling at the platform default, well above what was
	// spent: the month's budget still holds.
	if _, held := reserve(c, 6000, 0, 600); held != runtime.CustomerAIHeldMonth {
		t.Errorf("the month's budget spent: held by %q", held)
	}
	if release, held := reserve(c, 7000, 0, 600); held != "" {
		t.Errorf("under the month's budget: held by %q", held)
	} else {
		release()
	}
}

// A daily ceiling of 0 is the platform default, never no ceiling: once
// customers have spent the default, the model reads no more for them,
// and a business whose limit was set to 0 has the default.
func TestCustomerAICeilingOfZeroIsTheDefault(t *testing.T) {
	e := rt.New(t)
	conv := uuid.Must(uuid.NewV7())
	if _, err := e.DB.Admin.Exec(ctx, `INSERT INTO customer_conversations (id, tenant_id, phone_number_id, subject_id, who) VALUES ($1, $2, 'pn1', 'a', '{}')`, conv, e.Tenant); err != nil {
		t.Fatal(err)
	}
	if _, err := e.DB.Admin.Exec(ctx, `INSERT INTO ai_interactions (id, tenant_id, round, kind, actor, provider, model, system_digest, messages, outcome, total_tokens)
		VALUES ($1, $2, 1, 'order_read', 'system:orders', 'fake', 'fake', 'd', '[]', 'valid', $3)`, uuid.Must(uuid.NewV7()), e.Tenant, runtime.DefaultCustomerAIDailyTokens); err != nil {
		t.Fatal(err)
	}
	if _, held, err := runtime.ReserveCustomerAI(ctx, e.DB.App, nil, e.Tenant, conv, "order_read", 0, 0, 10, time.Minute); err != nil || held != runtime.CustomerAIHeldDay {
		t.Errorf("with the default spent and a ceiling of 0: held by %q (%v)", held, err)
	}
	if err := e.Store.SetLimits(ctx, e.Tenant, map[string]any{"customer_ai_daily_tokens": int64(0)}, "operator"); err != nil {
		t.Fatal(err)
	}
	e.Store.ForgetLimits(e.Tenant)
	lim, err := e.Store.LimitsFor(ctx, e.Tenant)
	if err != nil || lim.CustomerAIDailyTokens != runtime.DefaultCustomerAIDailyTokens {
		t.Errorf("a limit set to 0 reads as %d, want the default %d (%v)", lim.CustomerAIDailyTokens, runtime.DefaultCustomerAIDailyTokens, err)
	}
}

// Which starts come from the public: someone who is not one of the
// business's people and proved nothing.
func TestPublicStart(t *testing.T) {
	webhook := func(auth string) wd.Trigger {
		return wd.Trigger{Type: "webhook", Config: map[string]any{"path": "/in", "auth": auth}}
	}
	for _, c := range []struct {
		by      string
		trigger wd.Trigger
		want    bool
	}{
		{"whatsapp_public:+2348031110000", wd.Trigger{Type: "manual"}, true},
		{"customer:0193b7a0-0000-7000-8000-000000000001", wd.Trigger{Type: "manual"}, true},
		{"form:FRM-1", wd.Trigger{Type: "form"}, true},
		{"storefront:ORD-1", wd.Trigger{Type: "storefront"}, true},
		{"webhook:/in", webhook("none"), true},
		{"webhook:/in", webhook("hmac"), false},
		{"webhook:/in", webhook("bearer"), false},
		{"webhook:/in", webhook(""), false},
		{"webhook:/in", wd.Trigger{Type: "webhook", Config: map[string]any{"path": "/in", "auth": "jwt"}}, false},
		{"webhook:/in", wd.Trigger{Type: "webhook", Config: map[string]any{"path": "/in", "auth": "jwt", "cors": map[string]any{"origins": []any{"https://app.example.test"}}}}, true},
		{"webhook:/in", wd.Trigger{Type: "webhook", Config: map[string]any{"path": "/in", "auth": "hmac", "cors": map[string]any{"origins": []any{"*"}}}}, false},
		{"end_user:0193b7a0-0000-7000-8000-000000000003/alice", wd.Trigger{Type: "manual"}, true},
		{"link:order.received", wd.Trigger{Type: "link"}, true},
		{"link:bill.received", wd.Trigger{Type: "link"}, true},
		{"link:order.delivered", wd.Trigger{Type: "link"}, true},
		{"link:thread.message", wd.Trigger{Type: "link"}, true},
		{"link:bill.paid", wd.Trigger{Type: "link"}, false},
		{"link:link.accepted", wd.Trigger{Type: "link"}, false},
		{"invoice:INV-0001", wd.Trigger{Type: "invoice"}, false}, // by its number alone: the way in says who paid (StartRequest.Public)
		{"ussd:234803", wd.Trigger{Type: "ussd"}, false},
		{"email:example.test", wd.Trigger{Type: "email"}, false},
		{"0193b7a0-0000-7000-8000-000000000002", wd.Trigger{Type: "form"}, false}, // a member's form, or a member's own start
		{"schedule", wd.Trigger{Type: "schedule"}, false},
		{"connector:paystack", wd.Trigger{Type: "event"}, false},
		{"customer", wd.Trigger{Type: "manual"}, false},
		{"", wd.Trigger{Type: "manual"}, false},
	} {
		if got := runtime.PublicStart(c.by, c.trigger); got != c.want {
			t.Errorf("a %s start by %q: from the public %v, want %v", c.trigger.Type, c.by, got, c.want)
		}
	}
}

// A run a subflow step starts is from the public when its parent is: what
// a stranger's start runs in turn is held to the same ceiling.
func TestSubflowChildTakesItsParentsStart(t *testing.T) {
	e := rt.New(t)
	child := e.Publish(t, doubleIt)
	parent := e.Publish(t, wfDoc(`{"id":"sub","type":"subflow","config":{"workflow":"`+child.String()+`"},"input":{"amount_kobo":"=trigger.amount"}}`, ""))
	for by, want := range map[string]bool{"storefront:ORD-1": true, "schedule": false} {
		st, err := e.Store.Start(ctx, runtime.StartRequest{TenantID: e.Tenant, WorkflowID: parent, Version: 1, Environment: "prod",
			Trigger: map[string]any{"amount": 21}, StartedBy: by})
		if err != nil {
			t.Fatal(err)
		}
		e.Drain(t)
		var mine, childs bool
		if err := e.DB.Admin.QueryRow(ctx, `SELECT p.from_public, c.from_public FROM runs p JOIN runs c ON c.parent_run_id = p.id WHERE p.id = $1`, st.Ref.ID).Scan(&mine, &childs); err != nil {
			t.Fatal(err)
		}
		if mine != want || childs != want {
			t.Errorf("started by %q: the run is from the public %v, its child %v, want %v", by, mine, childs, want)
		}
	}
}

// The ai steps of a run someone outside the business started come out of
// the business's daily ceiling for its customers, whichever way in they
// used: an embed app's end user, a linked business's event, a web page
// holding a webhook's token, an invoice its customer paid. Past the
// ceiling the step fails, saying so. The business's own start of the
// same workflow is held to the month alone.
func TestOutsideStartsDrawOnTheCustomersCeiling(t *testing.T) {
	flow := func(trigger string) string {
		return `{"schema":"wd/v1","id":"wf_ai","version":1,"name":"ai","trigger":` + trigger + `,
		  "steps":[{"id":"ask","type":"ai","config":{"prompt":"Say what this is about.",
		    "output_schema":{"type":"object","required":["greeting","priority"],"properties":{"greeting":{"type":"string"},"priority":{"enum":["low","high"]}}}},
		    "input":{"note":"=trigger.body.note"}}]}`
	}
	for name, c := range map[string]struct {
		trigger string
		by      string
		public  bool // what the way in says (StartRequest.Public)
		held    bool
	}{
		"an embed app's end user":           {`{"type":"manual"}`, "end_user:0193b7a0-0000-7000-8000-000000000003/alice", false, true},
		"a linked business's order":         {`{"type":"link","config":{"event":"order.received"}}`, "link:order.received", false, true},
		"a linked business's message":       {`{"type":"link","config":{"event":"thread.message"}}`, "link:thread.message", false, true},
		"a web page with a webhook's token": {`{"type":"webhook","config":{"path":"/in","auth":"jwt","cors":{"origins":["https://app.example.test"]}}}`, "webhook:/in", false, true},
		"an invoice its customer paid":      {`{"type":"manual"}`, "invoice:INV-0001", true, true},
		"an invoice a member marked paid":   {`{"type":"manual"}`, "invoice:INV-0001", false, false},
		"a bill the business paid":          {`{"type":"link","config":{"event":"bill.paid"}}`, "link:bill.paid", false, false},
		"a server with a webhook's token":   {`{"type":"webhook","config":{"path":"/in","auth":"jwt"}}`, "webhook:/in", false, false},
		"one of the business's people":      {`{"type":"manual"}`, "0193b7a0-0000-7000-8000-000000000002", false, false},
	} {
		t.Run(name, func(t *testing.T) {
			e := rt.New(t)
			wf := e.Publish(t, flow(c.trigger))
			fake := &ai.Fake{Respond: func(ai.Request) (*ai.Response, error) {
				r := aiAnswer(`{"greeting":"Hi","priority":"low"}`)
				r.Usage = ai.Usage{InputTokens: 3000, OutputTokens: 1000}
				return &r, nil
			}}
			e.AI = fake
			if err := e.Store.SetLimits(ctx, e.Tenant, map[string]any{"customer_ai_daily_tokens": int64(3000)}, "test"); err != nil {
				t.Fatal(err)
			}
			e.Store.ForgetLimits(e.Tenant)
			start := func() runtime.RunRef {
				st, err := e.Store.Start(ctx, runtime.StartRequest{TenantID: e.Tenant, WorkflowID: wf, Version: 1, Environment: "prod",
					Trigger: map[string]any{"body": map[string]any{"note": "hello"}}, StartedBy: c.by, Public: c.public})
				if err != nil {
					t.Fatal(err)
				}
				e.Drain(t)
				return st.Ref
			}
			if st := e.Status(t, start()); st != "completed" {
				t.Fatalf("the first run, under the ceiling: %s", st)
			}
			second := start()
			if !c.held {
				if st := e.Status(t, second); st != "completed" || len(fake.Requests()) != 2 {
					t.Errorf("the business's own start was held to the customers' ceiling: %s, %d calls", st, len(fake.Requests()))
				}
				return
			}
			if st := e.Status(t, second); st != "failed" || len(fake.Requests()) != 1 {
				t.Fatalf("past the customers' ceiling: the run is %s and the model was asked %d times, want failed and 1", st, len(fake.Requests()))
			}
			if f := failureOf(t, e, second, "ask"); !strings.Contains(f["message"].(string), "people outside the business") {
				t.Errorf("the step failed with: %v", f)
			}
		})
	}
}
