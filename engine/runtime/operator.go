package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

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

// ResolveStep settles a step parked in needs_reconciliation (spec 4.4). It
// is audited; the decision and its evidence are recorded in the run.
func (s *Store) ResolveStep(ctx context.Context, ref RunRef, step, resolution string, output any, note, by string) error {
	return db.InTenantTx(ctx, s.Pool, []uuid.UUID{ref.TenantID}, func(tx pgx.Tx) error {
		attempt, err := unpark(ctx, tx, ref, step, resolution == ResolveFailed && isCompensation(step))
		if err != nil {
			return err
		}
		var typ string
		var payload any
		switch resolution {
		case ResolveCompleted:
			typ, payload = history.StepCompleted, map[string]any{"output": output, "resolved_by": by, "note": note}
		case ResolveFailed:
			typ, payload = history.StepFailed, history.FailedPayload{Error: history.Error{Kind: history.KindResolved, Message: "operator confirmed it did not happen: " + note, Next: "fail"}}
		case ResolveRetry:
			// "not_sent": the operator confirmed nothing reached the provider, so
			// the worker may send again even for an unsafe write. A person's
			// re-issue gets a new key (decision 0053).
			typ, payload = history.StepFailed, history.FailedPayload{Error: history.Error{Kind: "not_sent", Message: "operator confirmed it did not happen and asked for a retry: " + note, Next: "retry", Reissue: true}}
		default:
			return fmt.Errorf("resolution must be completed, failed, or retry")
		}
		if _, err := appendEvent(ctx, tx, ref.ID, typ, step, attempt, payload, history.OriginAPI); err != nil {
			return err
		}
		if err := auditResolve(ctx, tx, ref, step, resolution, note, by); err != nil {
			return err
		}
		return s.decideInline(ctx, tx, ref)
	})
}

// unpark locks a run and takes a step out of its parked ones: the run goes
// on, or waits for the others still parked (still says this one is, too:
// a compensation that did not happen still blocks the run). It answers the
// step's last attempt, whose outcome the caller records next.
func unpark(ctx context.Context, tx pgx.Tx, ref RunRef, step string, still bool) (int, error) {
	run, err := lockRun(ctx, tx, ref.ID)
	if err != nil {
		return 0, err
	}
	// A live run is accepted too, not only one marked as waiting for
	// reconciliation: what matters is that the step is parked. A run
	// resolved before the status was kept for its other parked steps
	// was left running with a step nobody could resolve.
	switch run.status {
	case "needs_reconciliation", "running", "waiting":
	default:
		return 0, fmt.Errorf("run %s is %s, not waiting for reconciliation: %w", ref.ID, run.status, ErrNotFound)
	}
	hist, err := History(ctx, tx, ref.ID)
	if err != nil {
		return 0, err
	}
	attempts, parked := waitingForOperator(hist)
	if !parked[step] {
		return 0, fmt.Errorf("step %q is not parked: %w", step, ErrNotFound)
	}
	// The run waits for reconciliation for as long as any step is parked:
	// resolving one of two must leave the other resolvable.
	if !still {
		delete(parked, step)
	}
	status := "running"
	if len(parked) > 0 {
		status = "needs_reconciliation"
	}
	_, err = tx.Exec(ctx, `UPDATE runs SET status = $2 WHERE id = $1`, ref.ID, status)
	return attempts[step], err
}

// auditResolve records, in the business's chain, how a parked step was
// settled, by whom and why.
func auditResolve(ctx context.Context, tx pgx.Tx, ref RunRef, step, resolution, note, by string) error {
	detail, err := json.Marshal(map[string]any{"run_id": ref.ID, "step": step, "resolution": resolution, "note": note})
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', $2, 'run.resolve', $3, $4)`, ref.TenantID, by, ref.ID.String()+"/"+step, detail)
	return err
}

// SentStep is a step of a run that sent a write, and whether it is parked
// for a person.
type SentStep struct {
	Step   string
	Parked bool
}

// SentPayments are the payment steps (pay_bank, pay_wallet, pay_bill and
// the like) of a run that were sent, in order.
func (s *Store) SentPayments(ctx context.Context, ref RunRef) ([]SentStep, error) {
	var out []SentStep
	err := db.InTenantTx(ctx, s.Pool, []uuid.UUID{ref.TenantID}, func(tx pgx.Tx) error {
		out = nil
		var wf uuid.UUID
		var version int
		var digest []byte
		if err := tx.QueryRow(ctx, `SELECT workflow_id, version, expansion FROM runs WHERE id = $1`, ref.ID).Scan(&wf, &version, &digest); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		def, err := s.runDefinition(ctx, tx, wf, version, digest)
		if err != nil {
			return err
		}
		hist, err := History(ctx, tx, ref.ID)
		if err != nil {
			return err
		}
		_, parked := waitingForOperator(hist)
		seen := map[string]bool{}
		for _, e := range hist {
			if e.Type != history.EffectIntent || seen[e.StepID] {
				continue
			}
			_, id := history.SplitInstance(e.StepID)
			st := def.Step(id)
			if st == nil || st.Capability == nil {
				continue
			}
			if spec, ok := capability.Get(st.Capability.Uses); ok && spec.IsPayout() {
				seen[e.StepID] = true
				out = append(out, SentStep{Step: e.StepID, Parked: parked[e.StepID]})
			}
		}
		return nil
	})
	return out, err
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
