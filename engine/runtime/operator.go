package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/capability"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/history"
)

// Resolutions an operator can give a parked step, after checking with the
// provider what actually happened.
const (
	ResolveCompleted = "completed" // the effect happened; record this output
	ResolveFailed    = "failed"    // it did not happen and should not be retried
	ResolveRetry     = "retry"     // it did not happen; send it again
)

// ErrPayoutOutput refuses a parked payout resolved as completed with an
// output that is not the payout's own shape.
var ErrPayoutOutput = errors.New("the output is not a payout's")

// PayoutStep is a step that sends money out: a capability step that
// answers a payout (pay_bank, pay_wallet, pay_bill, ...), or a connector
// step calling the action a rail maps one to.
type PayoutStep struct {
	// Uses is the capability.
	Uses string
	// AmountKobo is what it pays, or 0 when the step does not say in the
	// capability's own words (a connector step written by hand).
	AmountKobo int64
}

// payoutOf says whether a step, as it was last scheduled, sends money
// out. Read from the run's own history, so it holds for a step inside a
// foreach or a template too.
func (s *Store) payoutOf(ctx context.Context, tenant uuid.UUID, hist []history.Event, step string) (*PayoutStep, error) {
	var sched *history.ScheduledPayload
	for _, e := range hist {
		if e.Type == history.StepScheduled && e.StepID == step {
			var p history.ScheduledPayload
			if err := json.Unmarshal(e.Payload, &p); err != nil {
				return nil, err
			}
			sched = &p
		}
	}
	if sched == nil {
		return nil, nil
	}
	if c := sched.Capability; c != nil {
		spec, ok := capability.Get(c.Uses)
		if !ok || !spec.IsPayout() {
			return nil, nil
		}
		out := &PayoutStep{Uses: c.Uses}
		if in, ok := c.Input.(map[string]any); ok {
			switch v := in["amount_kobo"].(type) {
			case float64:
				out.AmountKobo = int64(v)
			case json.Number:
				out.AmountKobo, _ = v.Int64()
			}
		}
		return out, nil
	}
	if sched.Connector == "" || s.Registry == nil {
		return nil, nil
	}
	reg, err := s.Registry.For(ctx, tenant.String())
	if err != nil {
		return nil, err
	}
	conn, ok := reg.Get(sched.Connector)
	if !ok {
		return nil, nil
	}
	for uses, m := range conn.Manifest.Capabilities {
		spec, ok := capability.Get(uses)
		if !ok || !spec.IsPayout() {
			continue
		}
		if m.Action == sched.Action {
			return &PayoutStep{Uses: uses}, nil
		}
		for _, st := range m.Steps {
			if st.Action == sched.Action {
				return &PayoutStep{Uses: uses}, nil
			}
		}
	}
	return nil, nil
}

// ParkedPayout says whether a run's step sends money out (nil: it does
// not), for the API to ask of whoever resolves it what paying asks.
func (s *Store) ParkedPayout(ctx context.Context, ref RunRef, step string) (*PayoutStep, error) {
	var out *PayoutStep
	err := db.InTenantTx(ctx, s.Pool, []uuid.UUID{ref.TenantID}, func(tx pgx.Tx) error {
		hist, err := History(ctx, tx, ref.ID)
		if err != nil {
			return err
		}
		out, err = s.payoutOf(ctx, ref.TenantID, hist, step)
		return err
	})
	return out, err
}

// ResolveStep settles a step parked in needs_reconciliation (spec 4.4). It
// is audited; the decision and its evidence are recorded in the run.
//
// A step that sends money out is held more closely. Recorded as
// completed, its output must be a payout's (a payout_id and a status).
// Retried, it is sent again under the key already in force, never a new
// one: if the payout did go through after all, the provider answers from
// its record and the payee is not paid twice.
func (s *Store) ResolveStep(ctx context.Context, ref RunRef, step, resolution string, output any, note, by string) error {
	return db.InTenantTx(ctx, s.Pool, []uuid.UUID{ref.TenantID}, func(tx pgx.Tx) error {
		run, err := lockRun(ctx, tx, ref.ID)
		if err != nil {
			return err
		}
		// A live run is accepted too, not only one marked as waiting for
		// reconciliation: what matters is that the step is parked. A run
		// resolved before the status was kept for its other parked steps
		// was left running with a step nobody could resolve.
		switch run.status {
		case "needs_reconciliation", "running", "waiting":
		default:
			return fmt.Errorf("run %s is %s, not waiting for reconciliation: %w", ref.ID, run.status, ErrNotFound)
		}
		hist, err := History(ctx, tx, ref.ID)
		if err != nil {
			return err
		}
		attempts, parked := waitingForOperator(hist)
		attempt := attempts[step]
		if !parked[step] {
			return fmt.Errorf("step %q is not parked: %w", step, ErrNotFound)
		}
		payout, err := s.payoutOf(ctx, ref.TenantID, hist, step)
		if err != nil {
			return err
		}
		var typ string
		var payload any
		switch resolution {
		case ResolveCompleted:
			if payout != nil {
				spec, _ := capability.Get(payout.Uses)
				if probs := spec.CheckOutput(output); len(probs) > 0 {
					return fmt.Errorf("%w: %s", ErrPayoutOutput, strings.Join(probs, "; "))
				}
			}
			typ, payload = history.StepCompleted, map[string]any{"output": output, "resolved_by": by, "note": note}
		case ResolveFailed:
			typ, payload = history.StepFailed, history.FailedPayload{Error: history.Error{Kind: history.KindResolved, Message: "operator confirmed it did not happen: " + note, Next: "fail"}}
		case ResolveRetry:
			// "not_sent": the operator confirmed nothing reached the provider, so
			// the worker may send again even for an unsafe write. A person's
			// re-issue gets a new key (decision 0053).
			// A payout is not re-issued: what a person saw at the provider
			// may be behind what the provider did, so it goes again under
			// the same key.
			e := history.Error{Kind: "not_sent", Message: "operator confirmed it did not happen and asked for a retry: " + note, Next: "retry", Reissue: payout == nil, SameKey: payout != nil}
			typ, payload = history.StepFailed, history.FailedPayload{Error: e}
		default:
			return fmt.Errorf("resolution must be completed, failed, or retry")
		}
		if _, err := appendEvent(ctx, tx, ref.ID, typ, step, attempt, payload, history.OriginAPI); err != nil {
			return err
		}
		// The run waits for reconciliation for as long as any step is parked:
		// resolving one of two must leave the other resolvable.
		delete(parked, step)
		if resolution == ResolveFailed && isCompensation(step) {
			parked[step] = true // a compensation that did not happen still blocks the run
		}
		status := "running"
		if len(parked) > 0 {
			status = "needs_reconciliation"
		}
		if _, err := tx.Exec(ctx, `UPDATE runs SET status = $2 WHERE id = $1`, ref.ID, status); err != nil {
			return err
		}
		detail, _ := json.Marshal(map[string]any{"run_id": ref.ID, "step": step, "resolution": resolution, "note": note})
		if _, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', $2, 'run.resolve', $3, $4)`, ref.TenantID, by, ref.ID.String()+"/"+step, detail); err != nil {
			return err
		}
		return s.decideInline(ctx, tx, ref)
	})
}

// waitingForOperator returns each step's last scheduled attempt, and the
// steps whose latest outcome leaves them parked for an operator: a park,
// or a compensation that failed for good.
func waitingForOperator(hist []history.Event) (attempts map[string]int, parked map[string]bool) {
	attempts, parked = map[string]int{}, map[string]bool{}
	for _, e := range hist {
		switch e.Type {
		case history.StepScheduled:
			attempts[e.StepID] = e.Attempt
		case history.StepFailed:
			var p history.FailedPayload
			_ = json.Unmarshal(e.Payload, &p)
			if p.Error.Next == "park" || (p.Error.Next == "fail" && isCompensation(e.StepID)) {
				parked[e.StepID] = true
			} else {
				delete(parked, e.StepID)
			}
		case history.StepCompleted:
			delete(parked, e.StepID)
		}
	}
	return attempts, parked
}
