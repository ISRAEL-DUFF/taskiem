package runtime_test

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
	"github.com/israel-duff/taskiem/engine/stuckwatch"
)

const lookupManifest = `
manifest: connector/v1
id: %s
version: 1.0.0
name: Asker
category: other
kind: tool
auth: { type: none }
%s
actions:
  ask:
    title: Ask
    class: read
    input: { type: object, properties: { q: { type: string } } }
    output: { type: object, properties: { a: { type: string } } }
`

// How a connected service answers steps is counted, by the kind of answer;
// a connector that calls nobody is not.
func TestCallsToServicesAreCounted(t *testing.T) {
	e := rt.New(t)
	var n atomic.Int64
	for id, base := range map[string]string{"asker": "base_url: https://api.asker.example", "inside": ""} {
		m, probs := connector.Parse([]byte(fmt.Sprintf(lookupManifest, id, base)))
		if len(probs) > 0 {
			t.Fatal(probs)
		}
		if err := e.Registry.Register(&connector.Connector{Manifest: m, Actions: map[string]connector.Action{"ask": connector.ActionFunc(func(context.Context, connector.Request) (connector.Response, error) {
			if id == "asker" {
				switch n.Add(1) {
				case 1, 2:
					return connector.Response{}, fmt.Errorf("asker: http 503 for ada@example.com: %w", effects.ErrRetryable)
				case 4:
					return connector.Response{}, errors.Join(errors.New("http 401"), effects.ErrFatal)
				}
			}
			return connector.Response{Output: map[string]any{"a": "yes"}}, nil
		})}}); err != nil {
			t.Fatal(err)
		}
		connect(t, e, id, id+"@1")
	}
	wf := e.Publish(t, `{"schema":"wd/v1","id":"wf_ask","version":1,"name":"Ask","trigger":{"type":"manual"},"steps":[
		{"id":"a","type":"connector","connector":"asker@1","action":"ask","connection":"asker","input":{"q":"x"},"retry":{"max":4,"initial":"10ms","backoff":"fixed"}},
		{"id":"b","type":"connector","connector":"inside@1","action":"ask","connection":"inside","input":{"q":"x"}},
		{"id":"c","type":"connector","connector":"asker@1","action":"ask","connection":"asker","needs":["a"],"input":{"q":"x"}}]}`)
	calls := &stuckwatch.Recorder{Pool: e.DB.App}
	ref := e.Start(t, wf, map[string]any{})
	w, sched := e.Worker("w1"), e.Scheduler()
	w.Calls = calls
	for range 300 {
		_, _ = sched.Tick(ctx)
		_, _ = w.RunOnce(ctx)
		if s := e.Status(t, ref); s == "failed" || s == "succeeded" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	calls.Flush()
	all, err := stuckwatch.Services(ctx, e.DB.App)
	if err != nil || len(all) != 1 {
		t.Fatalf("%+v %v", all, err)
	}
	if s := all[0]; s.Connector != "asker" || s.Failed != 2 || s.OK != 1 || s.Refused != 1 || s.Fault == nil || *s.Fault != "http 503" {
		t.Errorf("counted: %+v", s)
	}
}
