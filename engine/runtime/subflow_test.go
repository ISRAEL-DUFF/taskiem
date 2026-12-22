package runtime_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/decide"
	"github.com/israel-duff/taskiem/engine/history"
	"github.com/israel-duff/taskiem/engine/runtime"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
	"github.com/israel-duff/taskiem/engine/wd"
)

const doubleIt = `{"schema":"wd/v1","id":"wf_double","version":1,"name":"Double it","trigger":{"type":"subflow"},
  "inputs":{"schema":{"type":"object","required":["amount_kobo"],"properties":{"amount_kobo":{"type":"integer"}}}},
  "steps":[{"id":"total","type":"transform","config":{"output":{"kobo":"=trigger.body.amount_kobo * 2"}}}],
  "outputs":[{"name":"kobo","type":"integer","title":"Total","description":"Twice","value":"=steps.total.output.kobo"}]}`

func stepOutput(t *testing.T, e *rt.Env, ref runtime.RunRef, step string) map[string]any {
	t.Helper()
	for _, ev := range events(t, e, ref) {
		if ev.Type == history.StepCompleted && ev.StepID == step {
			return payloadOf(t, ev)
		}
	}
	t.Fatalf("no %s completed: %s", step, types(events(t, e, ref)))
	return nil
}

// A subflow step (decision 0049) runs another workflow as a child run in
// the same transaction, with the parent's seed; its report is the step's
// output; a failed child fails the step; a parent that ends cancels the
// children it waits for.
func TestSubflows(t *testing.T) {
	e := rt.New(t)
	child := e.Publish(t, doubleIt)
	parent := e.Publish(t, wfDoc(`{"id":"sub","type":"subflow","config":{"workflow":"`+child.String()+`"},"input":{"amount_kobo":"=trigger.amount"}},
	  {"id":"after","type":"transform","needs":["sub"],"config":{"output":"=steps.sub.output.outputs.kobo"}}`, ""))
	ref := e.Start(t, parent, map[string]any{"amount": 21})
	e.Drain(t)
	if st := e.Status(t, ref); st != "completed" {
		t.Fatalf("parent: %s %s", st, types(events(t, e, ref)))
	}
	if out := stepOutput(t, e, ref, "after")["output"]; out != float64(42) {
		t.Errorf("after: %v", out)
	}
	sub := stepOutput(t, e, ref, "sub")["output"].(map[string]any)
	links, err := e.Store.Forks(ctx, ref)
	if err != nil || len(links.Subflows) != 1 || links.Subflows[0].String() != sub["run_id"] || sub["status"] != "completed" {
		t.Fatalf("lineage %+v, step output %v: %v", links, sub, err)
	}
	childRef := runtime.RunRef{ID: links.Subflows[0], TenantID: e.Tenant}
	back, err := e.Store.Forks(ctx, childRef)
	if err != nil || back.Parent == nil || *back.Parent != ref.ID || back.ParentStep == nil || *back.ParentStep != "sub" || len(back.Children) != 0 {
		t.Errorf("the child's lineage: %+v %v", back, err)
	}
	var seed, by string
	if err := e.DB.Admin.QueryRow(ctx, `SELECT idempotency_seed, started_by FROM runs WHERE id = $1`, childRef.ID).Scan(&seed, &by); err != nil || seed != ref.ID.String()+"/sub" || by != "subflow:"+ref.ID.String()+"/sub" {
		t.Errorf("the child's seed %q, started by %q: %v", seed, by, err)
	}
	if trig := payloadOf(t, events(t, e, childRef)[0])["trigger"].(map[string]any); trig["type"] != "subflow" || trig["parent"].(map[string]any)["step"] != "sub" || trig["body"].(map[string]any)["amount_kobo"] != float64(21) {
		t.Errorf("the child's trigger: %v", trig)
	}

	// A child that fails fails the step.
	broken := e.Publish(t, `{"schema":"wd/v1","id":"wf_b","version":1,"name":"Broken","trigger":{"type":"subflow"},
	  "steps":[{"id":"boom","type":"transform","config":{"output":"=1 / trigger.body.zero"}}]}`)
	failing := e.Publish(t, wfDoc(`{"id":"sub","type":"subflow","config":{"workflow":"`+broken.String()+`"},"input":{"zero":0}}`, ""))
	ref2 := e.Start(t, failing, map[string]any{})
	e.Drain(t)
	if st := e.Status(t, ref2); st != "failed" {
		t.Fatalf("parent of a failing child: %s %s", st, types(events(t, e, ref2)))
	}
	for _, ev := range events(t, e, ref2) {
		if ev.Type == history.StepFailed && ev.StepID == "sub" {
			if e := payloadOf(t, ev)["error"].(map[string]any); e["kind"] != "subflow" || !strings.Contains(e["message"].(string), "the workflow it ran failed: boom") {
				t.Errorf("the step's failure: %v", e)
			}
		}
	}

	// A step that does not wait completes once the child has started.
	nowait := e.Publish(t, wfDoc(`{"id":"sub","type":"subflow","config":{"workflow":"`+child.String()+`","wait":false},"input":{"amount_kobo":1}}`, ""))
	ref3 := e.Start(t, nowait, map[string]any{})
	e.Drain(t)
	if st := e.Status(t, ref3); st != "completed" || stepOutput(t, e, ref3, "sub")["output"].(map[string]any)["status"] != "started" {
		t.Errorf("no wait: %s %v", st, stepOutput(t, e, ref3, "sub"))
	}

	// A parent that is cancelled cancels the child it waits for.
	slow := e.Publish(t, `{"schema":"wd/v1","id":"wf_s","version":1,"name":"Slow","trigger":{"type":"subflow"},
	  "steps":[{"id":"w","type":"signal","config":{"event":"never","correlation":"=run.id"}}]}`)
	waiting := e.Publish(t, wfDoc(`{"id":"sub","type":"subflow","config":{"workflow":"`+slow.String()+`"}}`, ""))
	ref4 := e.Start(t, waiting, map[string]any{})
	links, _ = e.Store.Forks(ctx, ref4)
	if len(links.Subflows) != 1 || e.Status(t, ref4) != "running" && e.Status(t, ref4) != "waiting" {
		t.Fatalf("waiting parent: %+v %s", links, e.Status(t, ref4))
	}
	if err := e.Store.CancelRun(ctx, ref4, "u", true); err != nil {
		t.Fatal(err)
	}
	if st := e.Status(t, runtime.RunRef{ID: links.Subflows[0], TenantID: e.Tenant}); st != "cancelled" {
		t.Errorf("the child after the parent's cancel: %s", st)
	}
	// The child had nothing to reverse, so it ended inside the parent's
	// decision; the parent must still hear it and end, and replay.
	rt.WaitFor(t, 10*time.Second, "cancelled parent", func() bool { e.Drain(t); return e.Status(t, ref4) != "running" })
	if st := e.Status(t, ref4); st != "cancelled" {
		t.Errorf("the parent after its child ended: %s %s", st, types(events(t, e, ref4)))
	}
	if err := decide.Verify(waitingDef(t, e, waiting), events(t, e, ref4)); err != nil {
		t.Errorf("replay: %v", err)
	}

	// A parent cancelled with reversing reverses the child it waits for
	// first: the child's payment is refunded before the parent's own, and
	// before the parent ends (decision 0054).
	paying := e.Publish(t, `{"schema":"wd/v1","id":"wf_p","version":1,"name":"Paying","trigger":{"type":"subflow"},
	  "steps":[{"id":"pay","type":"connector","connector":"fakepay@1","action":"transfer",
	     "input":{"amount":1,"logical_id":"=run.id + ':pay'"},"compensate":{"action":"refund","input":{"logical_id":"=run.id + ':refund'"}}},
	    {"id":"w","type":"signal","needs":["pay"],"config":{"event":"never","correlation":"=run.id"}}]}`)
	outer := e.Publish(t, wfDoc(`{"id":"own","type":"connector","connector":"fakepay@1","action":"transfer",
	     "input":{"amount":1,"logical_id":"=run.id + ':own'"},"compensate":{"action":"refund","input":{"logical_id":"=run.id + ':own_refund'"}}},
	  {"id":"sub","type":"subflow","needs":["own"],"config":{"workflow":"`+paying.String()+`"}}`, ""))
	ref6 := e.Start(t, outer, map[string]any{})
	e.Drain(t)
	links, _ = e.Store.Forks(ctx, ref6)
	if len(links.Subflows) != 1 {
		t.Fatalf("reversing parent: %+v %s", links, types(events(t, e, ref6)))
	}
	kid := runtime.RunRef{ID: links.Subflows[0], TenantID: e.Tenant}
	if e.Provider.Executions(kid.ID.String()+":pay") != 1 {
		t.Fatalf("the child has not paid: %s", types(events(t, e, kid)))
	}
	if err := e.Store.CancelRun(ctx, ref6, "u", true); err != nil {
		t.Fatal(err)
	}
	rt.WaitFor(t, 10*time.Second, "reversed parent", func() bool { e.Drain(t); return e.Status(t, ref6) != "running" })
	if st, kst := e.Status(t, ref6), e.Status(t, kid); st != "cancelled" || kst != "cancelled" {
		t.Fatalf("parent %s, child %s: %s / %s", st, kst, types(events(t, e, ref6)), types(events(t, e, kid)))
	}
	if e.Provider.Executions(kid.ID.String()+":refund") != 1 || e.Provider.Executions(ref6.ID.String()+":own_refund") != 1 {
		t.Errorf("refunds: %v", e.Provider.Snapshot())
	}
	var childDone, parentRefund, parentEnd time.Time
	for _, ev := range events(t, e, kid) {
		if ev.Type == history.StepCompleted && ev.StepID == "compensate:pay" {
			childDone = ev.RecordedAt
		}
	}
	for _, ev := range events(t, e, ref6) {
		switch {
		case ev.Type == history.StepCompleted && ev.StepID == "compensate:own":
			parentRefund = ev.RecordedAt
		case ev.Type == history.RunCancelled:
			parentEnd = ev.RecordedAt
		}
	}
	if childDone.IsZero() || parentRefund.Before(childDone) || parentEnd.Before(parentRefund) {
		t.Errorf("order: child refund %v, parent refund %v, parent end %v", childDone, parentRefund, parentEnd)
	}

	// A child that is cancelled fails the step.
	ref5 := e.Start(t, waiting, map[string]any{})
	links, _ = e.Store.Forks(ctx, ref5)
	if err := e.Store.CancelRun(ctx, runtime.RunRef{ID: links.Subflows[0], TenantID: e.Tenant}, "u", true); err != nil {
		t.Fatal(err)
	}
	if st := e.Status(t, ref5); st != "failed" {
		t.Errorf("parent of a cancelled child: %s %s", st, types(events(t, e, ref5)))
	}

	// A workflow with no published version, or none at all, fails the step
	// rather than the run's decision.
	draft := uuid.Must(uuid.NewV7())
	if _, err := e.DB.Admin.Exec(ctx, `INSERT INTO workflows (id, tenant_id, name, created_by) VALUES ($1, $2, 'Draft', $2)`, draft, e.Tenant); err != nil {
		t.Fatal(err)
	}
	for name, id := range map[string]string{"unpublished": draft.String(), "missing": uuid.Must(uuid.NewV7()).String()} {
		wf := e.Publish(t, wfDoc(`{"id":"sub","type":"subflow","config":{"workflow":"`+id+`"}}`, ""))
		r := e.Start(t, wf, map[string]any{})
		e.Drain(t)
		if st := e.Status(t, r); st != "failed" || !strings.Contains(types(events(t, e, r)), "StepFailed(sub)") {
			t.Errorf("%s: %s %s", name, st, types(events(t, e, r)))
		}
	}

	// A workflow that runs itself stops at the depth limit.
	selfID := uuid.Must(uuid.NewV7())
	loop := `{"schema":"wd/v1","id":"wf_loop","version":1,"name":"Loop","trigger":{"type":"subflow"},
	  "steps":[{"id":"again","type":"subflow","config":{"workflow":"` + selfID.String() + `"}}]}`
	if _, err := e.DB.Admin.Exec(ctx, `INSERT INTO workflows (id, tenant_id, name, created_by, active_version) VALUES ($1, $2, 'Loop', $2, 1)`, selfID, e.Tenant); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(loop))
	if _, err := e.DB.Admin.Exec(ctx, `INSERT INTO workflow_versions (workflow_id, version, tenant_id, definition, digest, state) VALUES ($1, 1, $2, $3, $4, 'published')`, selfID, e.Tenant, loop, sum[:]); err != nil {
		t.Fatal(err)
	}
	if _, err := e.DB.Admin.Exec(ctx, `INSERT INTO deployments (tenant_id, workflow_id, environment, version) VALUES ($1, $2, 'prod', 1)`, e.Tenant, selfID); err != nil {
		t.Fatal(err)
	}
	root := e.Start(t, selfID, map[string]any{})
	e.Drain(t)
	var runs int
	if err := e.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM runs WHERE workflow_id = $1`, selfID).Scan(&runs); err != nil {
		t.Fatal(err)
	}
	if st := e.Status(t, root); st != "failed" || runs != 6 {
		t.Errorf("a loop: root %s, %d runs", st, runs)
	}
}

func payloadOf(t *testing.T, ev history.Event) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(ev.Payload, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func waitingDef(t *testing.T, e *rt.Env, wf uuid.UUID) *wd.Definition {
	t.Helper()
	def, err := e.Store.Definition(ctx, e.Tenant, wf, 1)
	if err != nil {
		t.Fatal(err)
	}
	return def
}

// chain is a workflow of n subflow steps one after another, none waiting
// for its child, after an optional wait.
func chain(child uuid.UUID, n int, wait string) string {
	var steps []string
	prev := ""
	if wait != "" {
		steps = append(steps, `{"id":"w","type":"wait","config":{"duration":"`+wait+`"}}`)
		prev = "w"
	}
	for i := 1; i <= n; i++ {
		id := fmt.Sprintf("s%d", i)
		needs := ""
		if prev != "" {
			needs = `"needs":["` + prev + `"],`
		}
		steps = append(steps, `{"id":"`+id+`","type":"subflow",`+needs+`"config":{"workflow":"`+child.String()+`","wait":false}}`)
		prev = id
	}
	return wfDoc(strings.Join(steps, ","), "")
}

// A decision whose steps complete inline one after another (each subflow
// that does not wait completes in the next round) is not refused when it
// runs past one transaction's rounds: what is decided is kept and the
// sweep carries on, so a long chain starts, and one after a wait does not
// fail its timer every time.
func TestLongInlineChainSettlesAcrossTransactions(t *testing.T) {
	e := rt.New(t)
	child := e.Publish(t, `{"schema":"wd/v1","id":"wf_c","version":1,"name":"Child","trigger":{"type":"subflow"},
	  "steps":[{"id":"t","type":"transform","config":{"output":1}}]}`)
	children := func(ref runtime.RunRef) int {
		var n int
		if err := e.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM runs WHERE parent_run_id = $1`, ref.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	wf := e.Publish(t, chain(child, 40, ""))
	ref, _, err := e.Store.StartRun(ctx, runtime.StartRequest{TenantID: e.Tenant, WorkflowID: wf, Version: 1, Environment: "prod", Trigger: map[string]any{}})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	e.Drain(t)
	if st, n := e.Status(t, ref), children(ref); st != "completed" || n != 40 {
		t.Errorf("chain of 40: %s with %d children", st, n)
	}

	wf = e.Publish(t, chain(child, 20, "200ms"))
	ref = e.Start(t, wf, map[string]any{})
	time.Sleep(300 * time.Millisecond)
	if _, err := e.Scheduler().Tick(ctx); err != nil {
		t.Errorf("tick: %v", err)
	}
	e.Drain(t)
	if st, n := e.Status(t, ref), children(ref); st != "completed" || n != 20 {
		t.Errorf("chain of 20 after a wait: %s with %d children", st, n)
	}
}

// A subflow step runs only a workflow that starts on demand: one that
// starts on its own (a webhook, an event, a schedule) takes what its
// trigger sends, and is not started by another workflow with a body
// written in, whatever it was when the parent was saved.
func TestSubflowDoesNotStartAWorkflowThatStartsOnItsOwn(t *testing.T) {
	e := rt.New(t)
	hook := e.Publish(t, `{"schema":"wd/v1","id":"wf_hook","version":1,"name":"Daily","trigger":{"type":"schedule","config":{"cron":"0 9 * * *"}},
	  "steps":[{"id":"total","type":"transform","config":{"output":{"kobo":"=trigger.body.amount_kobo"}}}]}`)
	parent := e.Publish(t, wfDoc(`{"id":"sub","type":"subflow","config":{"workflow":"`+hook.String()+`"},"input":{"amount_kobo":5}}`, ""))
	ref := e.Start(t, parent, map[string]any{})
	e.Drain(t)
	if st := e.Status(t, ref); st != "failed" {
		t.Fatalf("the parent: %s %s", st, types(events(t, e, ref)))
	}
	var said string
	for _, ev := range events(t, e, ref) {
		if ev.Type == history.StepFailed && ev.StepID == "sub" {
			said = payloadOf(t, ev)["error"].(map[string]any)["message"].(string)
		}
	}
	if !strings.Contains(said, "starts on its own (schedule)") {
		t.Errorf("the step's failure: %q", said)
	}
	var runs int
	if err := e.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM runs WHERE workflow_id = $1`, hook).Scan(&runs); err != nil || runs != 0 {
		t.Errorf("runs of the workflow that starts on its own: %d %v", runs, err)
	}
}
