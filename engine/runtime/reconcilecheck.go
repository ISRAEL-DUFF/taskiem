package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/history"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/pii"
)

// ReconcileReport is what a parked write's reconcile action reports now.
// Asking changes nothing: the step stays parked until a person resolves
// it (ResolveStep), with this as evidence.
type ReconcileReport struct {
	Step      string `json:"step"`
	Connector string `json:"connector"`
	Action    string `json:"action"`
	Reconcile string `json:"reconcile_action"`
	// Found: the provider has the effect (Output is its record, with
	// personal data masked); false: the provider reports no such effect.
	Found  bool   `json:"found"`
	Output any    `json:"output,omitempty"`
	Error  string `json:"error,omitempty"`
}

// ErrNoReconcile means the parked step has no read-only reconcile action.
var ErrNoReconcile = errors.New("the step's action has no read-only reconcile action")

// CheckReconcile runs the reconcile action of a write parked in
// needs_reconciliation, with the key of its last attempt, and returns what
// the provider says. Only a reconcile action of class read is run. Nothing
// is written to the run.
func (w *Worker) CheckReconcile(ctx context.Context, ref RunRef, step string) (*ReconcileReport, error) {
	a, err := w.AskProvider(ctx, ref, step)
	if err != nil {
		return nil, err
	}
	if a.RunStatus != "needs_reconciliation" {
		return nil, fmt.Errorf("run %s is %s, not waiting for reconciliation: %w", ref.ID, a.RunStatus, ErrNotFound)
	}
	return &a.ReconcileReport, nil
}

// ProviderAnswer is what the provider says now of a write a run sent.
type ProviderAnswer struct {
	ReconcileReport
	// Provider is the provider's name: Paystack.
	Provider string
	// Channel is the connection it was sent on, as the money log names it.
	Channel string
	// RunStatus is the run's status when it was asked about.
	RunStatus string
	// Payout is the payment's output (payout_id, status and the rest), for
	// a payment step the provider has: as the step itself would record it.
	Payout map[string]any
	// SentAt is when the write was last sent.
	SentAt time.Time

	raw any
	p   *plan
}

// AskProvider runs the reconcile action of a write a run sent, whatever
// became of the run since, with the key of its last send. Only a reconcile
// action of class read is run, and nothing is written. A provider that
// could not answer is said in Error, not returned as one.
func (w *Worker) AskProvider(ctx context.Context, ref RunRef, step string) (*ProviderAnswer, error) {
	w.defaults()
	a := &ProviderAnswer{}
	p := &plan{c: claim{tenant: ref.TenantID, run: ref.ID, step: step}, mode: modeReconcile}
	a.p = p
	var key string
	err := db.InTenantTx(ctx, w.Store.Pool, []uuid.UUID{ref.TenantID}, func(tx pgx.Tx) error {
		var wf uuid.UUID
		var version int
		var digest []byte
		if err := tx.QueryRow(ctx, `SELECT environment, status, workflow_id, version, expansion FROM runs WHERE id = $1`, ref.ID).
			Scan(&p.env, &a.RunStatus, &wf, &version, &digest); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		raw, err := History(ctx, tx, ref.ID)
		if err != nil {
			return err
		}
		hist, taint, err := w.Store.openHistory(ctx, tx, ref.TenantID, raw)
		p.taint = taint // the run's personal values, masked in error text (S22)
		if err != nil {
			return err
		}
		for _, e := range hist {
			if e.StepID != step {
				continue
			}
			switch e.Type {
			case history.StepScheduled:
				if err := json.Unmarshal(e.Payload, &p.sched); err != nil {
					return err
				}
				p.c.attempt = e.Attempt
			case history.EffectIntent:
				var ip history.IntentPayload
				if err := json.Unmarshal(e.Payload, &ip); err != nil {
					return err
				}
				key, a.SentAt = ip.Key, e.RecordedAt
			}
		}
		def, err := w.Store.runDefinition(ctx, tx, wf, version, digest)
		if err != nil {
			return err
		}
		_, id := history.SplitInstance(step)
		p.step = def.Step(id)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if p.sched.Connector == "" || key == "" {
		return nil, ErrNoReconcile
	}
	if w.Registry == nil {
		return nil, errors.New("no connector registry")
	}
	reg, err := w.Registry.For(ctx, ref.TenantID.String())
	if err != nil {
		return nil, err
	}
	conn, ok := reg.Get(p.sched.Connector)
	if !ok {
		return nil, fmt.Errorf("connector %s is not installed", p.sched.Connector)
	}
	spec, ok := conn.Manifest.Actions[p.sched.Action]
	if !ok || spec.Reconcile == "" {
		return nil, ErrNoReconcile
	}
	rspec, ok := conn.Manifest.Actions[spec.Reconcile]
	if !ok || rspec.Class != effects.Read || conn.Actions[spec.Reconcile] == nil {
		return nil, ErrNoReconcile
	}
	p.conn, p.action, p.class, p.stepType = conn, p.sched.Action, spec.Class, "connector"
	if spec.Idempotency != nil {
		p.field = spec.Idempotency.Field
	}
	a.Provider, a.Channel = conn.Manifest.Name, conn.Manifest.ID+"/"+p.sched.Connection
	rep := &a.ReconcileReport
	*rep = ReconcileReport{Step: step, Connector: conn.Ref(), Action: p.sched.Action, Reconcile: spec.Reconcile}
	creds, err := w.credentials(ctx, p)
	if err != nil {
		rep.Error = pii.Redact(p.taint.RedactText(err.Error()))
		return a, nil
	}
	hc, err := w.client(ctx, p, w.CallTimeout)
	if err != nil {
		return nil, err
	}
	input, err := w.reconcileInput(ctx, p, key)
	if err != nil {
		rep.Error = pii.Redact(p.taint.RedactText(scrubText(err.Error(), p.scrub)))
		return a, nil
	}
	rctx, cancel := context.WithTimeout(ctx, w.CallTimeout)
	defer cancel()
	resp, err := conn.Actions[spec.Reconcile].Execute(rctx, connector.Request{Input: input, Credentials: creds, IdempotencyKey: key, Reconciling: true,
		Attempt: p.c.attempt, Secrets: p.scrub, Logger: w.stepLogger(p), HTTP: hc, Rotate: w.rotate(p)})
	switch {
	case err == nil:
		rep.Found, rep.Output, a.raw = true, MaskPersonal(resp.Output), resp.Output
		if projected(p) {
			ev := project(p, completedEvent(p.c, resp.Output, true))
			if ev.Type != history.StepCompleted {
				rep.Found, rep.Error = false, "the provider's answer could not be read as this payment"
				return a, nil
			}
			var done history.CompletedPayload
			if err := json.Unmarshal(ev.Payload, &done); err != nil {
				return nil, err
			}
			a.Payout, _ = done.Output.(map[string]any)
		}
	case errors.Is(err, connector.ErrNotFound):
		rep.Found = false
	default:
		rep.Error = pii.Redact(p.taint.RedactText(scrubText(err.Error(), p.scrub)))
	}
	return a, nil
}

// SettleFound settles a parked step with what the provider says of it: the
// step completes with the provider's record, and all that follows from it
// is done as if the step had just answered (a payout's money log entry,
// the wallet paid), which ResolveStep, given an output by hand, cannot do.
// It is audited in the business's chain, with the note and who settled it.
func (w *Worker) SettleFound(ctx context.Context, ref RunRef, a *ProviderAnswer, note, by string) error {
	if a == nil || a.p == nil || !a.Found || a.Error != "" {
		return errors.New("the provider has not said the step happened")
	}
	step := a.Step
	return db.InTenantTx(ctx, w.Store.Pool, []uuid.UUID{ref.TenantID}, func(tx pgx.Tx) error {
		attempt, err := unpark(ctx, tx, ref, step, false)
		if err != nil {
			return err
		}
		if attempt != a.p.c.attempt {
			return fmt.Errorf("step %q was sent again since the provider was asked: ask again", step)
		}
		if err := auditResolve(ctx, tx, ref, step, ResolveCompleted, note, by); err != nil {
			return err
		}
		ev := completedEvent(a.p.c, a.raw, true)
		return w.recordOutcome(ctx, tx, a.p, &ev)
	})
}

// RecordFoundPayoutTx writes the money log entry of a payout the provider
// now says settled, for one whose run ended before anyone knew. The entry
// is the one the provider's own event makes, so heard twice it is one.
func (w *Worker) RecordFoundPayoutTx(ctx context.Context, tx pgx.Tx, a *ProviderAnswer) error {
	if a == nil || a.p == nil || !a.Found {
		return nil
	}
	ev := project(a.p, completedEvent(a.p.c, a.raw, true))
	if err := w.recordPayout(ctx, tx, a.p, ev); err != nil {
		return err
	}
	return w.keepWalletTransfer(ctx, tx, a.p, ev)
}

// RecordEndedPayoutTx writes the money log entry of a payout whose run
// ended before anyone knew: that it was paid, or that it came back. It is
// what the provider's own event would have written, so that event, if it
// ever comes, is the same entry.
func (w *Worker) RecordEndedPayoutTx(ctx context.Context, tx pgx.Tx, a *ProviderAnswer, paid bool) error {
	if a == nil || a.p == nil || !a.Found || a.Payout == nil || a.p.sched.Capability == nil {
		return errors.New("the provider has no record of the payout")
	}
	if w.Store.MoneyLog == nil {
		return errors.New("no money log")
	}
	channel, err := w.Store.MoneyLog.Channel(ctx, tx, a.p.c.tenant, a.p.env, a.p.conn.Manifest.ID, a.p.sched.Connection)
	if err != nil {
		return err
	}
	in, _ := a.p.sched.Capability.Input.(map[string]any)
	out := maps.Clone(a.Payout)
	out["status"] = "settled"
	e, ok := moneylog.FromPayout(channel, in, out)
	if !ok {
		return errors.New("the provider's record names no payout")
	}
	if !paid {
		e.Status, e.Event, e.FeeKobo = "failed", "payout.failed", nil
	}
	_, _, err = w.Store.MoneyLog.RecordTx(ctx, tx, a.p.c.tenant, e)
	return err
}

// MaskPersonal returns a copy of v with the personal values the detectors
// recognise replaced by their category, and free text redacted.
func MaskPersonal(v any) any {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	var c any
	if json.Unmarshal(raw, &c) != nil {
		return nil
	}
	found := map[string]string{}
	for _, d := range pii.Detect(c) {
		found[d.Path] = d.Category
	}
	return maskAt(c, "", found)
}

func maskAt(v any, path string, found map[string]string) any {
	if cat, ok := found[path]; ok && path != "" {
		return "[" + cat + "]"
	}
	switch t := v.(type) {
	case map[string]any:
		for k, x := range t {
			t[k] = maskAt(x, path+"/"+k, found)
		}
		return t
	case []any:
		for i, x := range t {
			t[i] = maskAt(x, fmt.Sprintf("%s/%d", path, i), found)
		}
		return t
	case string:
		return pii.Redact(t)
	}
	return v
}

func scrubText(s string, secrets []string) string {
	for _, v := range secrets {
		if len(v) >= 4 {
			s = strings.ReplaceAll(s, v, "[secret]")
		}
	}
	return s
}
