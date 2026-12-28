package api

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/ai/repair"
	"github.com/israel-duff/taskiem/engine/history"
	"github.com/israel-duff/taskiem/engine/payouts"
)

// What staff see of a run (docs/operator-console.md#find-an-order): its
// status, the step it is at by its service and action, and the kind of
// error. Never what an error said, a step's input or its output: those
// quote customers, keys and money.

// opsFaultKind is a failure's kind.
type opsFaultKind struct {
	// Class is one of repair.Classes: transient, credential, data,
	// schema_drift, logic or unknown_outcome; or held, for a payment not
	// sent because payments out are on hold.
	Class string `json:"class"`
	// HTTP is the status a service answered with; 0 when it did not.
	HTTP      int        `json:"http"`
	Connector string     `json:"connector"`
	Action    string     `json:"action"`
	At        *time.Time `json:"at"`
}

// opsRun is where a run stands.
type opsRun struct {
	ID          uuid.UUID     `json:"id"`
	Status      string        `json:"status"`
	Environment string        `json:"environment"`
	StartedAt   time.Time     `json:"started_at"`
	EndedAt     *time.Time    `json:"ended_at"`
	Queue       string        `json:"queue"` // while queued: workflow or tenant, whose limit it waits for
	LastAt      *time.Time    `json:"last_at"`
	Fault       *opsFaultKind `json:"fault"`
	// Approval is since when it waits for someone's yes.
	Approval *time.Time `json:"approval"`
}

var opsHTTPStatus = regexp.MustCompile(`\bhttp (\d{3})\b`)

// opsRunTx reads a run in its business's scope; nil when it is gone (runs
// are kept as long as the plan keeps them).
func opsRunTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*opsRun, error) {
	x := opsRun{ID: id}
	err := tx.QueryRow(ctx, `SELECT r.status, r.environment, r.started_at, r.ended_at, COALESCE(r.queue_reason, ''),
			(SELECT max(e.recorded_at) FROM run_events e WHERE e.run_id = r.id AND e.run_started_at = r.started_at),
			(SELECT min(a.requested_at) FROM approvals a WHERE a.run_id = r.id AND a.status = 'open')
		FROM runs r WHERE r.id = $1`, id).Scan(&x.Status, &x.Environment, &x.StartedAt, &x.EndedAt, &x.Queue, &x.LastAt, &x.Approval)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if x.Status == "failed" || x.Status == "needs_reconciliation" {
		if x.Fault, err = opsFaultTx(ctx, tx, id, x.StartedAt, x.Status); err != nil {
			return nil, err
		}
	}
	return &x, nil
}

// opsFaultTx is the kind of a run's last failure.
func opsFaultTx(ctx context.Context, tx pgx.Tx, run uuid.UUID, started time.Time, status string) (*opsFaultKind, error) {
	var raw, scheduled []byte
	var at time.Time
	err := tx.QueryRow(ctx, `SELECT e.payload, e.recorded_at, b.payload
		FROM run_events e LEFT JOIN LATERAL (
			SELECT s.payload - 'input' - 'capability' - 'form' AS payload FROM run_events s WHERE s.run_id = e.run_id AND s.run_started_at = e.run_started_at
			  AND s.type = 'StepScheduled' AND s.step_id = e.step_id AND s.seq < e.seq ORDER BY s.seq DESC LIMIT 1) b ON true
		WHERE e.run_id = $1 AND e.run_started_at = $2 AND e.type IN ('StepFailed', 'RunFailed')
		-- The step that failed says more than the run that failed with it, and
		-- more than one after it that could not tell anyone.
		ORDER BY e.type = 'StepFailed' DESC, COALESCE(b.payload->>'connector', '') LIKE 'notify@%', e.seq DESC LIMIT 1`, run, started).Scan(&raw, &at, &scheduled)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	f := opsFaultOf(raw, scheduled, status)
	f.At = &at
	return f, nil
}

// opsFaultOf reads a failure's kind from its event, and the step's from
// the event that began it.
func opsFaultOf(failed, scheduled []byte, status string) *opsFaultKind {
	var p history.FailedPayload
	var s history.ScheduledPayload
	_ = json.Unmarshal(failed, &p) // one that cannot be read has no kind: logic
	_ = json.Unmarshal(scheduled, &s)
	f := &opsFaultKind{Connector: s.Connector, Action: s.Action,
		Class: string(repair.Classify(repair.Failure{RunStatus: status, Error: &p.Error}, nil).Class)}
	if payouts.Of(p.Error.Message) != nil {
		f.Class = "held"
	}
	if m := opsHTTPStatus.FindStringSubmatch(p.Error.Message); m != nil {
		f.HTTP, _ = strconv.Atoi(m[1])
	}
	return f
}

// opsTextFault is the kind of an error kept as text alone.
func opsTextFault(text string) *opsFaultKind {
	if text == "" {
		return nil
	}
	raw, _ := json.Marshal(history.FailedPayload{Error: history.Error{Kind: "fatal", Message: text}})
	return opsFaultOf(raw, nil, "")
}
