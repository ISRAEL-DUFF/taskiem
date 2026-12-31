package runtime_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/history"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
	"github.com/israel-duff/taskiem/engine/switches"
)

func switchOff(t *testing.T, e *rt.Env, what, name string) (on func()) {
	t.Helper()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := e.DB.Admin.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
		if e.Switches == nil {
			e.Switches = &switches.Watch{Pool: e.DB.App}
		}
		e.Switches.Forget()
	}
	exec(`INSERT INTO platform_switches (what, name, reason, off_by) VALUES ($1, $2, 'a test', 'operator:x')`, what, name)
	return func() {
		t.Helper()
		exec(`UPDATE platform_switches SET on_by = 'x', on_why = 'over', on_at = now() WHERE what = $1 AND name = $2`, what, name)
		exec(`UPDATE tasks SET available_at = now()`)
	}
}

func drainAWhile(t *testing.T, e *rt.Env) {
	t.Helper()
	for range 5 { // over the wait before a try again
		e.Drain(t)
		time.Sleep(20 * time.Millisecond)
	}
}

const lookWD = `{"schema":"wd/v1","id":"wf_look","version":1,"name":"look","trigger":{"type":"manual"},
  "steps":[{"id":"look","type":"connector","connector":"looker@1","action":"look","input":{}},
           {"id":"tell","type":"connector","needs":["look"],"connector":"looker@1","action":"tell","input":{}}]}`

// A step of a service that is switched off waits, with nothing sent and no
// try spent, and goes on once it is on again; after a day it fails, in words.
func TestStepsWaitForAServiceThatIsOff(t *testing.T) {
	e := rt.New(t)
	asked := 0
	act := connector.ActionFunc(func(_ context.Context, req connector.Request) (connector.Response, error) {
		asked++
		return connector.Response{Output: map[string]any{}}, nil
	})
	if err := e.Registry.Register(&connector.Connector{Manifest: &connector.Manifest{ID: "looker", Name: "Looker", Version: "1.0.0",
		Actions: map[string]connector.ActionSpec{"look": {Class: effects.Read}, "tell": {Class: effects.IdempotentWrite}}},
		Actions: map[string]connector.Action{"look": act, "tell": act}}); err != nil {
		t.Fatal(err)
	}
	connect(t, e, "eye", "looker")
	wf := e.Publish(t, lookWD)
	on := switchOff(t, e, switches.Connector, "looker")
	ref := e.Start(t, wf, map[string]any{})
	e.Drain(t)
	if st := e.Status(t, ref); asked != 0 || st == "failed" || st == "completed" {
		t.Fatalf("off: asked %d times, the run %s", asked, st)
	}
	on()
	e.Drain(t)
	if st := e.Status(t, ref); asked != 2 || st != "completed" {
		t.Fatalf("on: asked %d times, the run %s: %v", asked, st, failureOf(t, e, ref, "look"))
	}

	defer switchOff(t, e, switches.Connector, "looker")()
	late := e.Start(t, wf, map[string]any{})
	e.Drain(t)
	e.NoReplay = true // its events are dated back below
	if _, err := e.DB.Admin.Exec(ctx, `SET session_replication_role = replica; UPDATE run_events SET recorded_at = recorded_at - interval '25 hours' WHERE run_id = '`+late.ID.String()+`'; UPDATE tasks SET available_at = now(); SET session_replication_role = DEFAULT`); err != nil {
		t.Fatal(err)
	}
	e.Drain(t)
	if msg, _ := failureOf(t, e, late, "look")["message"].(string); asked != 2 || e.Status(t, late) != "failed" || !strings.Contains(msg, "paused Looker") {
		t.Errorf("after a day: asked %d times, the run %s: %s", asked, e.Status(t, late), msg)
	}
}

// A payment through a service that is off fails at once: it is not kept, to
// be sent when nobody expects it.
func TestAPaymentIsNotKeptForAServiceThatIsOff(t *testing.T) {
	e := rt.New(t)
	r := newRail(t, e, "testrail", "Test Rail")
	connect(t, e, "rail", "testrail")
	wf := e.Publish(t, payrollWD)
	defer switchOff(t, e, switches.Connector, "testrail")()
	ref := e.Start(t, wf, people)
	e.Drain(t)
	if r.sent() != 0 || e.Status(t, ref) != "failed" {
		t.Fatalf("%d sent, the run %s", r.sent(), e.Status(t, ref))
	}
	for _, ev := range events(t, e, ref) {
		if ev.Type == history.EffectIntent {
			t.Error("it meant to send one")
		}
	}
}

// What may have been sent before the service went off is asked after once it
// is on again, and is neither failed nor sent again before.
func TestWhatWasSentBeforeTheSwitchWaits(t *testing.T) {
	e := rt.New(t)
	r := newRail(t, e, "testrail", "Test Rail")
	connect(t, e, "rail", "testrail")
	c, _ := e.Registry.Get("testrail@1")
	send := c.Actions["send"]
	tries := 0
	e.Switches = &switches.Watch{Pool: e.DB.App}
	var on func()
	c.Actions["send"] = connector.ActionFunc(func(ctx context.Context, req connector.Request) (connector.Response, error) {
		if tries++; tries == 1 {
			on = switchOff(t, e, switches.Connector, "testrail") // while it is on its way
			return connector.Response{}, effects.ErrRetryable
		}
		return send.Execute(ctx, req)
	})
	wf := e.Publish(t, payrollWD)
	ref := e.Start(t, wf, map[string]any{"people": people["people"].([]any)[:1]})
	drainAWhile(t, e)
	if tries != 1 || e.Status(t, ref) == "failed" {
		t.Fatalf("while off: tried %d times, the run %s", tries, e.Status(t, ref))
	}
	on()
	e.Drain(t)
	if tries != 2 || r.sent() != 1 {
		t.Errorf("once on: tried %d times, %d sent", tries, r.sent())
	}
}

// A step that asks AI waits while AI is off.
func TestAIStepsWaitWhileAIIsOff(t *testing.T) {
	e := rt.New(t)
	fake := &ai.Fake{Script: []ai.Response{aiAnswer(`{"greeting":"Hello","priority":"high"}`)}}
	e.AI = fake
	wf := e.Publish(t, aiFlow)
	on := switchOff(t, e, switches.AI, "")
	ref := e.Start(t, wf, map[string]any{"body": map[string]any{"name": "Ada Obi", "phone": "+2348031234567", "note": "now"}})
	drainAWhile(t, e)
	if len(fake.Requests()) != 0 || e.Status(t, ref) == "failed" {
		t.Fatalf("off: asked %d times, the run %s", len(fake.Requests()), e.Status(t, ref))
	}
	on()
	e.Drain(t)
	if e.Status(t, ref) != "completed" {
		t.Errorf("on: %s", e.Status(t, ref))
	}
}
