package runtime_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/history"
	"github.com/israel-duff/taskiem/engine/payouts"
	"github.com/israel-duff/taskiem/engine/runtime"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
)

func hold(t *testing.T, e *rt.Env, tenant *uuid.UUID, scope string) (lift func()) {
	t.Helper()
	var id uuid.UUID
	if err := e.DB.Admin.QueryRow(ctx, `INSERT INTO payout_holds (tenant_id, scope, reason, held_by) VALUES ($1, $2, 'a test', 'operator:x') RETURNING id`, tenant, scope).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return func() {
		t.Helper()
		if _, err := e.DB.Admin.Exec(ctx, `UPDATE payout_holds SET lifted_by = 'x', lifted_why = 'over', lifted_at = now() WHERE id = $1`, id); err != nil {
			t.Fatal(err)
		}
	}
}

func (r *rail) sent() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.asked)
}

// While payments out are on hold nothing is sent, whatever started the run;
// the step fails in words the payer can read. Another's hold, and one on
// Taskiem wallets alone, stop nothing here.
func TestHeldPaymentsAreNotSent(t *testing.T) {
	e := rt.New(t)
	r := newRail(t, e, "testrail", "Test Rail")
	connect(t, e, "rail", "testrail")
	wf := e.Publish(t, payrollWD)
	other := uuid.Must(uuid.NewV7())
	if _, err := e.DB.Admin.Exec(ctx, `INSERT INTO tenants (id, name, plan_id) SELECT $1, 'Another', plan_id FROM tenants WHERE id = $2`, other, e.Tenant); err != nil {
		t.Fatal(err)
	}
	hold(t, e, &other, "all")
	hold(t, e, nil, "wallets")
	e.Start(t, wf, people)
	e.Drain(t)
	if r.sent() != 2 {
		t.Fatalf("holds that are not on it: %d sent", r.sent())
	}
	for _, who := range []*uuid.UUID{nil, &e.Tenant} {
		lift := hold(t, e, who, "all")
		ref := e.Start(t, wf, people)
		e.Drain(t)
		if r.sent() != 2 || e.Status(t, ref) != "failed" {
			t.Fatalf("held: %d sent, the run %s", r.sent(), e.Status(t, ref))
		}
		said := false
		for _, ev := range events(t, e, ref) {
			if ev.Type == history.EffectIntent {
				t.Error("it meant to send one")
			}
			said = said || ev.Type == history.StepFailed && strings.Contains(string(ev.Payload), (&payouts.Held{Everyone: who == nil}).Error()[:40])
		}
		if !said {
			t.Errorf("the run does not say why: %s", types(events(t, e, ref)))
		}
		// One started to send money does not start.
		_, _, err := e.Store.StartRun(ctx, runtime.StartRequest{TenantID: e.Tenant, WorkflowID: wf, Version: 1, Environment: "prod", Trigger: people, Pays: true})
		if h := (*payouts.Held)(nil); !errors.As(err, &h) || h.Everyone != (who == nil) {
			t.Errorf("started: %v", err)
		}
		lift()
	}
	e.Start(t, wf, people)
	e.Drain(t)
	if r.sent() != 4 {
		t.Errorf("once off: %d sent", r.sent())
	}
}

// A payment that may have left before the hold is neither failed nor sent
// again while it stands: it goes on once it is off, under its own key.
func TestAPaymentSentBeforeTheHoldWaits(t *testing.T) {
	e := rt.New(t)
	r := newRail(t, e, "testrail", "Test Rail")
	connect(t, e, "rail", "testrail")
	c, _ := e.Registry.Get("testrail@1")
	send := c.Actions["send"]
	tries := 0
	var lift func()
	c.Actions["send"] = connector.ActionFunc(func(ctx context.Context, req connector.Request) (connector.Response, error) {
		if tries++; tries == 1 {
			lift = hold(t, e, &e.Tenant, "all") // while it is on its way
			return connector.Response{}, effects.ErrRetryable
		}
		return send.Execute(ctx, req)
	})
	wf := e.Publish(t, payrollWD)
	ref := e.Start(t, wf, map[string]any{"people": people["people"].([]any)[:1]})
	for range 5 {
		e.Drain(t)
		time.Sleep(20 * time.Millisecond)
	}
	if tries != 1 || e.Status(t, ref) == "failed" {
		t.Fatalf("while held: tried %d times, the run %s", tries, e.Status(t, ref))
	}
	lift()
	if _, err := e.DB.Admin.Exec(ctx, `UPDATE tasks SET available_at = now()`); err != nil {
		t.Fatal(err)
	}
	e.Drain(t)
	if tries != 2 || r.sent() != 1 {
		t.Errorf("once off: tried %d times, %d sent", tries, r.sent())
	}
}
