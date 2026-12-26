// Package runtime runs workflows: it persists events, runs decide() inline
// in the transaction that appends each event (decision 0002 amendment), and
// hosts the worker and scheduler loops.
package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/decide"
	"github.com/israel-duff/taskiem/engine/expansion"
	"github.com/israel-duff/taskiem/engine/history"
	"github.com/israel-duff/taskiem/engine/lru"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/telemetry"
	"github.com/israel-duff/taskiem/engine/wd"
	"github.com/israel-duff/taskiem/templates"
)

// Store is the engine's view of Postgres. Every method runs in a tenant-scoped
// transaction (spec 5.3).
type Store struct {
	Pool     *pgxpool.Pool
	Registry *connector.Registry
	// PII seals declared personal data before it is written (spec 4.9);
	// nil stores it in plaintext (development without a vault).
	PII pii.Cipher
	// Defaults are the platform's plan limits (TASKIEM_DEFAULT_*), which
	// tenant_limits overrides per tenant; nil uses DefaultLimits.
	Defaults *Limits
	// Billing bases each tenant's limits on its plan (TASKIEM_BILLING=on,
	// spec 16): a subscription's plan limits, overlaid by tenant_limits, and
	// new runs refused while the subscription is degraded or cancelled.
	// Off, every tenant is on the internal plan (the defaults).
	Billing bool
	// Read is the optional read replica for staleness-tolerant reads
	// (ReadTx); nil reads from Pool (decision 0024).
	Read *db.Replica
	// MoneyLog, when set, records a payout a payment step's rail answered
	// settled at once in the money log, with the step's outcome (prod
	// only; docs/money-log.md); nil records nothing.
	MoneyLog *moneylog.Log
	// PayoutSent, when set, hears in the transaction that records a payout
	// step's completion that the rail took the money (the step answered
	// pending or settled), with the run and the rail's payout id: a bill's
	// payment is marked sent (business links §6.2), whatever becomes of the
	// run after. nil hears nothing.
	PayoutSent PayoutSentHook
	// Templates is the template library template steps are expanded from
	// (decision 0047); nil is the embedded library.
	Templates *templates.Library
	// HooksURL is where the outside reaches /hooks (TASKIEM_HOOKS_URL):
	// the base of callback steps' addresses. Empty, a workflow with
	// callback steps cannot start.
	HooksURL string
	// Saved reads the business's saved things a run's workflow names, when
	// it starts (saved.go); nil reads none.
	Saved SavedResolver
	// WakeInterval is the least time between two wake-ups this process
	// sends for one queue (TASKIEM_WAKE_INTERVAL); zero is
	// DefaultWakeInterval. WakeInTx leaves wake-ups to the task trigger,
	// inside the transaction, as before decision 0067
	// (TASKIEM_WAKE_IN_TX): for a comparison under load.
	WakeInterval time.Duration
	WakeInTx     bool

	wake     waker
	defs     lru.Cache[string, *wd.Definition] // "workflow_id/version"; versions are immutable; bounded (S34)
	folds    decideCache
	taints   taintCache
	limits   sync.Map // tenant -> cachedLimits
	hits     sync.Map // "tenant/limit" -> time recorded
	hitCount atomic.Int64
}

// PayoutSentHook hears that a payout step's rail took the money.
type PayoutSentHook interface {
	PayoutSent(ctx context.Context, tx pgx.Tx, tenant, run uuid.UUID, payoutRef string) error
}

// settleStatus, appended to the UPDATE that ends a decision, sets a live
// run's status from the work it has left: running while it has a task
// queued or with a worker, waiting while all it has left are waits (an
// approval, a timer, a signal, a form, a callback, a child run). Queued,
// parked and ended runs keep their status.
// insertReceipt records a delivery's dedup key. A key seen within the
// receipt window is a duplicate (no row affected); one older than that is a
// new delivery and takes the receipt over. taskiem_purge_trigger_receipts
// (migration 00240) deletes receipts past the same 30 days.
const insertReceipt = `INSERT INTO trigger_receipts (tenant_id, trigger_id, dedup_key, run_id) VALUES ($1, $2, $3, $4)
	ON CONFLICT (tenant_id, trigger_id, dedup_key) DO UPDATE SET run_id = EXCLUDED.run_id, received_at = now()
	WHERE trigger_receipts.received_at < now() - interval '30 days'`

const settleStatus = `, status = CASE WHEN runs.status NOT IN ('running', 'waiting') THEN runs.status
	WHEN EXISTS (SELECT 1 FROM tasks t WHERE t.run_id = runs.id) THEN 'running' ELSE 'waiting' END`

// liveStatuses are the statuses of a run that has started and not ended
// or parked: what counts against a tenant's running-runs limit.
const liveStatuses = `status IN ('running', 'waiting')`

// maxInlineRounds bounds decide -> effects -> decide loops in one transaction
// (a buffered signal consumed by a new wait triggers another round). A
// decision that needs more leaves the rest to the sweep (decideInline).
const maxInlineRounds = 16

// maxForkRounds bounds the rounds of a forked run, whose replayed outcomes
// each take one.
const maxForkRounds = 4096

// RunRef identifies a run.
type RunRef struct {
	ID, TenantID uuid.UUID
}

// StartRequest starts a run of a published workflow version.
type StartRequest struct {
	TenantID    uuid.UUID
	WorkflowID  uuid.UUID
	Version     int
	Environment string
	Trigger     any
	Env         map[string]any // nil loads the environment's tenant variables
	StartedBy   string         // user, API key, or trigger that started the run (separation of duties)
	TriggerID   string         // with DedupKey, makes starting idempotent (spec 8.2)
	DedupKey    string
	// Throttled marks a delivery above its tenant's soft ingest rate: the
	// run is recorded but queued, and the scheduler admits it at the
	// tenant's rate (spec 8.3).
	Throttled bool
	// Fork makes the run continue a failed one (fork.go): its trigger and
	// variables are the parent's, and what the parent completed is replayed.
	Fork *Fork
	// Parent makes the run a child of a subflow step (subflows.go): it is
	// started in the parent's transaction with the parent's seed.
	Parent *ParentRun
	// TriggerPII are personal fields of the trigger the workflow's inputs
	// schema does not name, as paths under it (a connector trigger's
	// declared pii: a message's sender and text), sealed with the rest.
	TriggerPII []pii.Path
	// Customer is the person whose message started the run (a customer
	// guard's sender, decision 0078 P2): the run's free text and names are
	// sealed under their subject, so erasing them erases the run's record
	// of what they said. A child or fork run inherits its parent's.
	Customer *Customer
	// Received marks a trigger just received from outside (a provider's
	// event): a value in it of a person erased who has not come back is
	// kept as erased (pii.Received) rather than refusing the start, which
	// a provider would retry for ever. Otherwise a new run's trigger is
	// sealed under each person's current key and an erased person's value
	// is refused (pii.Current).
	Received bool
	// Sandbox makes a test conversation's run (decision 0078 V7, Talk to it
	// here): what its steps would change is simulated, never sent
	// (sandbox.go). A child or fork run of a sandbox run is one too.
	Sandbox bool
	// Conversation is the customer's message the run answers (decision 0078
	// V7): it is tied to the run in the run's own transaction, so a run that
	// answers at once finds its conversation.
	Conversation *ConversationRef
	// DevicesRead: the caller read the trigger body's device inputs (a
	// location, a photo, a signature) as a form step's answers are read,
	// their source from the channel and a photo the file the person sent
	// with it (api: a tool's start, the Run). Otherwise any such input is
	// kept unavailable: nothing but those readers may say a device answered.
	DevicesRead bool
}

// ConversationRef names a customer's message by its channel and the
// delivery's id.
type ConversationRef struct {
	Channel string
	Dedup   string
}

// Customer names a person as erasure does: a category and a value.
type Customer struct {
	Category string
	Value    string
}

// ParentRun is the subflow step a child run was started by.
type ParentRun struct {
	Run   uuid.UUID
	Step  string // the step instance
	Waits bool   // the step waits for the child to end
	Seed  string // the child's idempotency seed: the parent's and the step
	// taint is what the parent's decision holds as personal data: the
	// child's trigger seals it where the parent passed it on.
	taint pii.Taint
}

// ErrNotFound is returned when a run, step, or workflow is not visible.
var ErrNotFound = errors.New("not found")

// ErrTenantSuspended: the tenant is suspended, so it starts no runs
// (docs/governance.md#suspended-tenants).
var ErrTenantSuspended = errors.New("the organisation is suspended")

// tenantActive reports whether the tx's tenant may do new work.
func tenantActive(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (bool, error) {
	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM tenants WHERE id = $1`, tenant).Scan(&status); err != nil {
		return false, err
	}
	return status == "active", nil
}

// Started is the outcome of a start.
type Started struct {
	Ref     RunRef
	Created bool // false: a repeated (TriggerID, DedupKey) returned the original run
	Queued  bool // the new run waits for admission
	// HeldBy names the tenant limit that queued it, if one did.
	HeldBy string
}

// StartRun records RunStarted and the first decision in one transaction.
// A repeated (TriggerID, DedupKey) returns the original run.
func (s *Store) StartRun(ctx context.Context, req StartRequest) (RunRef, bool, error) {
	st, err := s.Start(ctx, req)
	return st.Ref, st.Created, err
}

// Start is StartRun reporting whether the run was queued. A start beyond
// the tenant's quota or backlog fails with a *LimitError and records
// nothing; a duplicate is recognised before any limit applies.
func (s *Store) Start(ctx context.Context, req StartRequest) (Started, error) {
	ref := RunRef{ID: uuid.Must(uuid.NewV7()), TenantID: req.TenantID}
	var out Started
	err := db.InTenantTx(ctx, s.Pool, []uuid.UUID{req.TenantID}, func(tx pgx.Tx) error {
		var err error
		out, err = s.startIn(ctx, tx, req, &ref)
		return err
	})
	out.Ref = ref
	if le, ok := IsLimit(err); ok {
		s.LimitHit(ctx, req.TenantID, le.Limit)
	} else if err == nil && out.HeldBy != "" && out.HeldBy != "backlog" {
		s.LimitHit(ctx, req.TenantID, out.HeldBy)
	}
	return out, err
}

// startIn is Start inside a transaction: a subflow step starts its child
// run in the transaction that records the step (subflows.go). ref is the
// run's id, replaced by an earlier run's when the start is a duplicate.
func (s *Store) startIn(ctx context.Context, tx pgx.Tx, req StartRequest, ref *RunRef) (Started, error) {
	out := Started{Created: true}
	err := func() error {
		if ok, err := tenantActive(ctx, tx, req.TenantID); err != nil {
			return err
		} else if !ok {
			return ErrTenantSuspended
		}
		def, err := s.definition(ctx, tx, req.WorkflowID, req.Version)
		if err != nil {
			return err
		}
		var fork *forkPlan
		if req.Fork != nil {
			if fork, err = s.planFork(ctx, tx, req.TenantID, req.Fork.Parent); err != nil {
				return err
			}
			req.Trigger, req.Env = fork.trigger, fork.env
			if req.Env == nil {
				req.Env = map[string]any{}
			}
		}
		if fork == nil {
			// A member's start is their user id; anything else (an API key,
			// a run, a schedule) is no person's device.
			_, perr := uuid.Parse(req.StartedBy)
			req.Trigger = withScanRead(def, req.Trigger, req.DevicesRead, perr == nil)
		}
		// Capability steps run as the rails the environment's connections
		// are, pinned now so the run never changes rail; a fork keeps the
		// failed run's.
		var digest []byte
		switch {
		case fork != nil && len(fork.expansion) > 0:
			digest = fork.expansion
			if def, err = s.runDefinition(ctx, tx, req.WorkflowID, req.Version, digest); err != nil {
				return err
			}
		case fork == nil && expansion.Has(def):
			if digest, def, _, err = s.Expand(ctx, tx, req.TenantID, req.WorkflowID, req.Version, req.Environment); err != nil {
				return err
			}
		}
		if req.DedupKey != "" {
			tag, err := tx.Exec(ctx, insertReceipt,
				req.TenantID, req.TriggerID, req.DedupKey, ref.ID)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				out.Created = false
				return tx.QueryRow(ctx, `SELECT run_id FROM trigger_receipts WHERE tenant_id = $1 AND trigger_id = $2 AND dedup_key = $3`,
					req.TenantID, req.TriggerID, req.DedupKey).Scan(&ref.ID)
			}
		}
		if fork != nil && fork.resumedBy != nil {
			return &NotResumableError{Reason: fmt.Sprintf("run %s was already resumed as run %s; resume that run if it failed", fork.parent, *fork.resumedBy)}
		}
		lim, err := s.limitsTx(ctx, tx, req.TenantID)
		if err != nil {
			return err
		}
		if req.Fork == nil && lim.BillingRefusesRuns() {
			// Unpaid past the grace period, or cancelled: no new runs. Forks
			// finish work already started, and running runs continue.
			return &LimitError{Limit: "billing", Code: "billing_degraded",
				Message: "this tenant's subscription is unpaid or cancelled, so new runs are refused; running runs, approvals and reconciliation continue. Pay the open invoice on the Billing page to resume"}
		}
		if err := checkQuota(ctx, tx, req.TenantID, lim); err != nil {
			return err
		}
		// A child its parent's step waits for runs in the parent's slot:
		// holding it would leave the parent waiting on a run that cannot
		// start while the parent counts against the same limit (decision
		// 0049). Chains are at most wd.MaxSubflowDepth deep, which bounds the
		// overshoot.
		if req.Parent == nil || !req.Parent.Waits {
			if out.HeldBy, err = tenantHold(ctx, tx, req, lim); err != nil {
				return err
			}
		}
		if out.HeldBy != "" {
			if err := checkBacklog(ctx, tx, req.TenantID, lim); err != nil {
				return err
			}
		}
		var startedAt time.Time
		if err := tx.QueryRow(ctx, `INSERT INTO runs (id, tenant_id, workflow_id, version, environment, started_at, started_by, expansion) VALUES ($1, $2, $3, $4, $5, now(), NULLIF($6, ''), $7) RETURNING started_at`,
			ref.ID, req.TenantID, req.WorkflowID, req.Version, req.Environment, req.StartedBy, digest).Scan(&startedAt); err != nil {
			return err
		}
		if p := req.Parent; p != nil {
			if _, err := tx.Exec(ctx, `UPDATE runs SET parent_run_id = $2, parent_step = $3, parent_waits = $4, idempotency_seed = $5 WHERE id = $1`,
				ref.ID, p.Run, p.Step, p.Waits, p.Seed); err != nil {
				return err
			}
		}
		if fork != nil {
			if err := recordFork(ctx, tx, req.TenantID, ref.ID, fork); err != nil {
				return err
			}
		}
		if err := setSandbox(ctx, tx, req, ref.ID); err != nil {
			return err
		}
		if c := req.Conversation; c != nil && c.Dedup != "" {
			if _, err := tx.Exec(ctx, `UPDATE assistant_turns SET run_id = $4 WHERE tenant_id = $1 AND channel = $2 AND dedup = $3 AND run_id IS NULL`,
				req.TenantID, c.Channel, c.Dedup, ref.ID); err != nil {
				return err
			}
		}
		if err := s.setCustomer(ctx, tx, req, ref.ID); err != nil {
			return err
		}
		if req.Env == nil {
			if req.Env, err = variables(ctx, tx, req.TenantID, req.Environment); err != nil {
				return err
			}
		}
		pins := map[string]string{}
		if s.Registry != nil {
			reg, err := s.Registry.For(ctx, req.TenantID.String())
			if err != nil {
				return err
			}
			pins = reg.Pins()
		}
		policies, err := policySnapshots(ctx, tx, def)
		if err != nil {
			return err
		}
		payload := history.RunStartedPayload{
			Run: history.RunInfo{ID: ref.ID.String(), TenantID: req.TenantID.String(), WorkflowID: req.WorkflowID.String(),
				Version: req.Version, Environment: req.Environment, StartedAt: history.FormatTime(startedAt)},
			Trigger: req.Trigger, Env: req.Env, Connectors: pins, Policies: policies,
		}
		paths := triggerPaths(def)
		if who, err := uuid.Parse(req.StartedBy); err == nil && fork == nil {
			// A tool's location input is the member who started it, and
			// sealed under them (device fields §5): its own device inputs
			// only, never another location the trigger carries (a
			// customer's address stays the customer's).
			paths = deviceLocationsOwned(def, paths, &pii.Owner{Category: "member", Value: who.String()})
		}
		var saved map[string]any
		var savedPaths []pii.Path
		if fork != nil && fork.saved != nil {
			saved, savedPaths, err = s.forkSaved(ctx, tx, req.TenantID, def, fork.saved)
		} else {
			saved, savedPaths, err = s.savedInputs(ctx, tx, req.TenantID, def, SavedRead{Run: ref.ID, Workflow: req.WorkflowID, Version: req.Version})
		}
		if err != nil {
			return err
		}
		payload.Saved = saved
		paths = append(paths, savedPaths...)
		for _, p := range req.TriggerPII {
			paths = append(paths, pii.Path{Segments: append([]string{"trigger"}, p.Segments...), Category: p.Category})
		}
		if def.HasCallbacks() {
			// Callback steps' addresses: their key is sealed in history
			// like personal data, so run.read never shows it.
			if s.HooksURL == "" {
				return errors.New("callback steps need TASKIEM_HOOKS_URL: where the outside reaches this Taskiem")
			}
			payload.Run.CallbacksAt = strings.TrimRight(s.HooksURL, "/") + "/" + req.TenantID.String() + "/callbacks/" + ref.ID.String()
			payload.Run.CallbackKey = newCallbackKey()
			paths = append(paths, callbackKeyPath)
		}
		cipher, err := s.runCipher(ctx, tx, ref.ID)
		if err != nil {
			return err
		}
		if pii.CustomerOf(cipher) == "" && req.Fork == nil && req.Parent == nil {
			// New input, not values read from an earlier run: a person
			// who came back after an erasure is sealed under the key they
			// were given (a customer's run does so itself, pii.Under).
			if req.Received {
				cipher = pii.Received(cipher)
			} else {
				cipher = pii.Current(cipher)
			}
		}
		taint := pii.Taint{}
		if p := req.Parent; p != nil {
			// A child run seals what its parent held as personal data
			// wherever the parent passed it on; in a customer's run, every
			// text it was given, under the customer.
			for k, c := range p.taint {
				taint[k] = c
			}
			if pii.CustomerOf(cipher) != "" {
				if t, ok := req.Trigger.(map[string]any); ok {
					paths = append(paths, stringPaths(t["body"], []string{"trigger", "body"}, "other")...)
				}
			}
		}
		sealed, err := s.sealPayload(ctx, tx, cipher, req.TenantID, payload, paths, taint, nil)
		if err != nil {
			return err
		}
		if _, err := appendEvent(ctx, tx, ref.ID, history.RunStarted, "", 0, sealed, history.OriginIngest); err != nil {
			return err
		}
		if out.HeldBy != "" {
			// Waits for the scheduler to admit it at the tenant's rate; its
			// workflow's concurrency is checked then.
			key, err := s.storedConcurrencyKey(ctx, tx, req.TenantID, def, payload)
			if err != nil {
				return err
			}
			out.Queued = true
			if _, err := tx.Exec(ctx, `UPDATE runs SET status = 'queued', queue_reason = 'tenant', concurrency_key = NULLIF($2, '') WHERE id = $1`, ref.ID, key); err != nil {
				return err
			}
			return countStart(ctx, tx, req.TenantID)
		}
		admitted, err := s.admit(ctx, tx, *ref, req.WorkflowID, def, payload, lim)
		if err != nil {
			return err
		}
		if admitted {
			if err := s.start(ctx, tx, *ref, def, startedAt); err != nil {
				return err
			}
		}
		out.Queued = !admitted
		return countStart(ctx, tx, req.TenantID)
	}()
	return out, err
}

// usageShards is how many rows a tenant's daily run count is spread over
// (migration 00161), so concurrent starts rarely wait on each other's row.
const usageShards = 16

// countStart counts an accepted run toward the tenant's quotas. It is the
// transaction's last write, but its row stays locked until the commit (the
// WAL flush included), so starts add to a random shard of the day's count
// rather than queueing on one row. Readers sum the shards.
func countStart(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) error {
	_, err := tx.Exec(ctx, `INSERT INTO tenant_usage (tenant_id, day, shard, runs_started) VALUES ($1, (now() AT TIME ZONE 'UTC')::date, $2, 1)
		ON CONFLICT (tenant_id, day, shard) DO UPDATE SET runs_started = tenant_usage.runs_started + 1`, tenant, rand.IntN(usageShards)) //nolint:gosec // spreading writes, not a secret
	return err
}

// tenantHold says which tenant limit, if any, holds a new run back: the
// soft ingest rate, runs already waiting (they keep their order), or the
// cap on running runs.
func tenantHold(ctx context.Context, tx pgx.Tx, req StartRequest, l Limits) (string, error) {
	if req.Throttled {
		return "ingest_rate", nil
	}
	var waiting bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM runs WHERE tenant_id = $1 AND status = 'queued' AND queue_reason = 'tenant')`, req.TenantID).Scan(&waiting); err != nil {
		return "", err
	}
	if waiting {
		return "backlog", nil
	}
	n, err := countUpTo(ctx, tx, `runs WHERE tenant_id = $1 AND `+liveStatuses, l.MaxRunningRuns, req.TenantID)
	if err != nil {
		return "", err
	}
	if l.MaxRunningRuns > 0 && n >= l.MaxRunningRuns {
		return "max_running_runs", nil
	}
	return "", nil
}

// Definition returns a stored workflow version's parsed definition.
func (s *Store) Definition(ctx context.Context, tenant, workflowID uuid.UUID, version int) (*wd.Definition, error) {
	var d *wd.Definition
	err := dbTx(ctx, s, tenant, func(tx pgx.Tx) error {
		var err error
		d, err = s.definition(ctx, tx, workflowID, version)
		return err
	})
	return d, err
}

func (s *Store) definition(ctx context.Context, tx pgx.Tx, workflowID uuid.UUID, version int) (*wd.Definition, error) {
	key := workflowID.String() + "/" + strconv.Itoa(version)
	if d, ok := s.defs.Get(key); ok {
		return d, nil
	}
	var raw []byte
	err := tx.QueryRow(ctx, `SELECT definition FROM workflow_versions WHERE workflow_id = $1 AND version = $2`, workflowID, version).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("workflow %s version %d: %w", workflowID, version, ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	d, err := wd.Load(raw)
	if err != nil {
		return nil, err
	}
	s.defs.Put(key, d)
	return d, nil
}

// start arms the run timeout and makes the first decision.
func (s *Store) start(ctx context.Context, tx pgx.Tx, ref RunRef, def *wd.Definition, from time.Time) error {
	if def.Settings.Timeout != "" {
		d, err := wd.ParseDuration(def.Settings.Timeout)
		if err != nil {
			return err
		}
		if err := insertTimer(ctx, tx, ref.TenantID, ref.ID, "", "run_timeout", from.Add(d)); err != nil {
			return err
		}
	}
	return s.decideInline(ctx, tx, ref)
}

// runRow is the part of a run the engine needs.
type runRow struct {
	ref        RunRef
	workflowID uuid.UUID
	version    int
	status     string
	env        string
	forked     bool   // continues a failed run (fork.go)
	expansion  []byte // the expansion it runs, for a version with capability steps
	sandbox    bool   // a test run: nothing it does reaches anyone (sandbox.go)
}

func lockRun(ctx context.Context, tx pgx.Tx, id uuid.UUID) (runRow, error) {
	r := runRow{ref: RunRef{ID: id}}
	err := tx.QueryRow(ctx, `SELECT tenant_id, workflow_id, version, status, environment, forked_from_seq IS NOT NULL, expansion, sandbox FROM runs WHERE id = $1 FOR UPDATE`, id).
		Scan(&r.ref.TenantID, &r.workflowID, &r.version, &r.status, &r.env, &r.forked, &r.expansion, &r.sandbox)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, fmt.Errorf("run %s: %w", id, ErrNotFound)
	}
	return r, err
}

// stepHistory loads what a task needs of its run's history, in order: the
// run's start, its first scheduled step (for the run-start latency) and
// the events of one step instance.
func stepHistory(ctx context.Context, tx pgx.Tx, runID uuid.UUID, step string) ([]history.Event, error) {
	return queryHistory(ctx, tx, `SELECT seq, type, COALESCE(step_id, ''), COALESCE(attempt, 0), payload, recorded_at, origin
		FROM run_events WHERE run_id = $1 AND (step_id = $2 OR type = 'RunStarted'
			OR seq = (SELECT f.seq FROM run_events f WHERE f.run_id = $1 AND f.type = 'StepScheduled' ORDER BY f.seq LIMIT 1))
		ORDER BY seq`, runID, step)
}

// History loads a run's events in order.
func History(ctx context.Context, tx pgx.Tx, runID uuid.UUID) ([]history.Event, error) {
	return queryHistory(ctx, tx, `SELECT seq, type, COALESCE(step_id, ''), COALESCE(attempt, 0), payload, recorded_at, origin
		FROM run_events WHERE run_id = $1 ORDER BY seq`, runID)
}

func queryHistory(ctx context.Context, tx pgx.Tx, sql string, args ...any) ([]history.Event, error) {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []history.Event
	for rows.Next() {
		var e history.Event
		var payload []byte
		if err := rows.Scan(&e.Seq, &e.Type, &e.StepID, &e.Attempt, &payload, &e.RecordedAt, &e.Origin); err != nil {
			return nil, err
		}
		e.Payload = payload
		out = append(out, e)
	}
	return out, rows.Err()
}

func appendEvent(ctx context.Context, tx pgx.Tx, run uuid.UUID, typ, step string, attempt int, payload any, origin string) (int64, error) {
	var raw []byte
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return 0, err
		}
		raw = b
	}
	var stepArg, attemptArg any
	if step != "" {
		stepArg = step
	}
	if attempt != 0 {
		attemptArg = attempt
	}
	var seq int64
	err := tx.QueryRow(ctx, `SELECT taskiem_append_event($1, $2, $3, $4, $5, $6)`, run, typ, stepArg, attemptArg, raw, origin).Scan(&seq)
	return seq, err
}

// decideInline runs decide() over the run's history and applies the result,
// repeating while applying effects appends further events.
func (s *Store) decideInline(ctx context.Context, tx pgx.Tx, ref RunRef) error {
	ctx = withDeciding(ctx, ref.ID)
	run, err := lockRun(ctx, tx, ref.ID)
	if err != nil {
		return err
	}
	def, err := s.runDefinition(ctx, tx, run.workflowID, run.version, run.expansion)
	if err != nil {
		return err
	}
	if run.status == "queued" {
		// Not admitted yet: nothing is decided until it gets its slot.
		_, err := tx.Exec(ctx, `UPDATE runs SET decided_seq = last_seq, orch_lease_owner = NULL, orch_lease_until = NULL WHERE id = $1`, ref.ID)
		return err
	}
	// The history folded so far: from the cache, then only what each round
	// appends is read and folded in.
	st, taint, err := s.foldRun(ctx, tx, run)
	if err != nil {
		return err
	}
	scheduled := 0 // steps this decision scheduled, for max_steps_per_run
	rounds := maxInlineRounds
	if run.forked {
		rounds = maxForkRounds // each replayed outcome takes a round
	}
	for round := 0; round < rounds; round++ {
		if round > 0 {
			raw, err := HistoryAfter(ctx, tx, ref.ID, st.Seq())
			if err != nil {
				return err
			}
			hist, _, err := s.openHistoryInto(ctx, tx, ref.TenantID, raw, taint)
			if err != nil {
				return err
			}
			if err := st.Extend(hist); err != nil {
				s.folds.drop(ref.ID)
				return err
			}
		}
		evs, err := st.Decide()
		if err != nil {
			s.folds.drop(ref.ID)
			return err
		}
		// Events that effects cause (a buffered signal delivered to a new
		// wait) are appended after decide's batch, so the batch stays
		// contiguous and replayable.
		cipher, err := s.runCipher(ctx, tx, ref.ID)
		if err != nil {
			return err
		}
		var deferred []func() error
		var asks string // a test run reaching a step that asks a person
		for _, ev := range evs {
			if ev.Type == history.StepScheduled {
				scheduled++
			}
			var paths []pii.Path
			var rows *tableStep
			if p, ok := ev.Payload.(history.ScheduledPayload); ok {
				if paths, err = s.connectorPIIPaths(ctx, ref.TenantID, p); err != nil {
					return err
				}
				fp, err := tableFilterPaths(ctx, tx, ref.TenantID, p)
				if err != nil {
					return err
				}
				paths = append(paths, fp...)
				paths = append(paths, aiTextPaths(p, taint)...)
				rows = tableRows(p, run.env, false) // a data table's rows, column by column
			}
			sealed, err := s.sealPayload(ctx, tx, cipher, ref.TenantID, ev.Payload, paths, taint, rows)
			if err != nil {
				return err
			}
			if _, err := appendEvent(ctx, tx, ref.ID, ev.Type, ev.StepID, ev.Attempt, sealed, history.OriginDecide); err != nil {
				return err
			}
			if run.sandbox && asks == "" {
				if asks = asksAPerson(ev); asks != "" {
					continue // never delivered: the run ends below
				}
			}
			if asks != "" {
				continue
			}
			then, err := s.applyEffects(ctx, tx, run, def, ev, sealed, taint)
			if err != nil {
				return fmt.Errorf("apply %s(%s): %w", ev.Type, ev.StepID, err)
			}
			if then != nil {
				deferred = append(deferred, then)
			}
		}
		if asks != "" {
			return s.failSandbox(ctx, tx, run, def, asks)
		}
		for _, f := range deferred {
			if err := f(); err != nil {
				return err
			}
		}
		if len(deferred) == 0 {
			return s.settle(ctx, tx, run, def, scheduled, true)
		}
	}
	// Not settled within this transaction's rounds (a long chain of steps
	// that each complete in the next round): keep what is decided, and
	// leave what the last round appended undecided for the scheduler's
	// sweep, which carries on in a transaction of its own. Each
	// transaction stays bounded, and the run is not refused.
	telemetry.DecisionsContinued.Inc()
	return s.settle(ctx, tx, run, def, scheduled, false)
}

// settle ends a decision: it records the steps it scheduled (countSteps)
// and releases the run. A decision that ran out of rounds (settled false)
// leaves the run undecided (decided_seq < last_seq), so the sweep claims
// it; deciding a run with nothing new is a no-op.
func (s *Store) settle(ctx context.Context, tx pgx.Tx, run runRow, def *wd.Definition, scheduled int, settled bool) error {
	if scheduled > 0 {
		return s.countSteps(ctx, tx, run, def, scheduled, settled)
	}
	_, err := tx.Exec(ctx, `UPDATE runs SET `+decidedThrough+`, orch_lease_owner = NULL, orch_lease_until = NULL`+settleStatus+` WHERE id = $1`, run.ref.ID, settled)
	return err
}

// decidedThrough sets decided_seq for a decision ($2: whether it settled).
const decidedThrough = `decided_seq = CASE WHEN $2::boolean THEN last_seq ELSE last_seq - 1 END`

// countSteps records a decision's scheduled steps and fails the run when
// they take it past its tenant's max_steps_per_run (a runaway foreach or
// retry loop). The failure is appended after decide's batch, as a
// cancellation is, and ends the run in the same transaction, so no step
// beyond the cap ever reaches a worker.
func (s *Store) countSteps(ctx context.Context, tx pgx.Tx, run runRow, def *wd.Definition, scheduled int, settled bool) error {
	var total int
	if err := tx.QueryRow(ctx, `UPDATE runs SET `+decidedThrough+`, orch_lease_owner = NULL, orch_lease_until = NULL, steps_scheduled = steps_scheduled + $3`+settleStatus+`
		WHERE id = $1 RETURNING steps_scheduled`, run.ref.ID, settled, scheduled).Scan(&total); err != nil {
		return err
	}
	lim, err := s.limitsTx(ctx, tx, run.ref.TenantID)
	if err != nil || lim.MaxStepsPerRun <= 0 || total <= lim.MaxStepsPerRun {
		return err
	}
	s.folds.drop(run.ref.ID)
	msg := fmt.Sprintf("the run scheduled %d steps, more than its plan allows one run (max_steps_per_run %d)", total, lim.MaxStepsPerRun)
	if _, err := appendEvent(ctx, tx, run.ref.ID, history.RunFailed, "", 0,
		history.RunFailedPayload{Error: history.Error{Kind: "limit", Message: msg, Next: "fail"}}, history.OriginScheduler); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE runs SET decided_seq = last_seq WHERE id = $1`, run.ref.ID); err != nil {
		return err
	}
	telemetry.LimitHits.WithLabelValues("max_steps_per_run").Inc()
	if _, err := tx.Exec(ctx, `INSERT INTO tenant_limit_hits (tenant_id, limit_name, day) VALUES ($1, 'max_steps_per_run', (now() AT TIME ZONE 'UTC')::date)
		ON CONFLICT (tenant_id, limit_name, day) DO UPDATE SET hits = tenant_limit_hits.hits + 1, last_at = now()`, run.ref.TenantID); err != nil {
		return err
	}
	return s.endRun(ctx, tx, run, def, "failed")
}

// applyEffects performs the side effects an event implies: tasks, timers,
// signal waits, run status. It may return a follow-up that appends further
// events once decide's batch is written.
func (s *Store) applyEffects(ctx context.Context, tx pgx.Tx, run runRow, def *wd.Definition, ev decide.NewEvent, sealed any, taint pii.Taint) (func() error, error) {
	tenant := run.ref.TenantID
	switch ev.Type {
	case history.StepScheduled:
		p := ev.Payload.(history.ScheduledPayload)
		switch p.Kind {
		case history.KindTask:
			if run.forked {
				if then, ok, err := s.replayTask(ctx, tx, run, ev, p); err != nil || ok {
					return then, err
				}
			}
			at, err := history.ParseTime(p.AvailableAt)
			if err != nil {
				return nil, err
			}
			// The wake-up is sent after the commit, not by the task trigger
			// in it (wake.go): the trigger reads app.task_wake, set here in
			// the insert's own round trip.
			b := &pgx.Batch{}
			b.Queue(`SELECT set_config('app.task_wake', $1, true)`, s.wakeAfterCommit(tx, p.Queue, at))
			b.Queue(`INSERT INTO tasks (id, tenant_id, run_id, step_id, attempt, queue, available_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				uuid.Must(uuid.NewV7()), tenant, run.ref.ID, ev.StepID, ev.Attempt, p.Queue, at)
			return nil, tx.SendBatch(ctx, b).Close()
		case history.KindTimer:
			at, err := history.ParseTime(p.FireAt)
			if err != nil {
				return nil, err
			}
			if run.forked {
				done, err := s.replayTimer(ctx, tx, run, ev)
				if err != nil {
					return nil, err
				}
				if done {
					at = time.Now() // the parent already waited
				}
			}
			return nil, insertTimer(ctx, tx, tenant, run.ref.ID, ev.StepID, "wait", at)
		case history.KindSignal:
			if run.forked {
				if then, ok, err := s.replaySignal(ctx, tx, run, ev); err != nil || ok {
					return then, err
				}
			}
			if p.TimeoutAt != "" {
				at, err := history.ParseTime(p.TimeoutAt)
				if err != nil {
					return nil, err
				}
				if err := insertTimer(ctx, tx, tenant, run.ref.ID, ev.StepID, "signal_timeout", at); err != nil {
					return nil, err
				}
			}
			if p.Form != nil {
				if err := insertFormRequest(ctx, tx, run, ev.StepID, p, sealed); err != nil {
					return nil, err
				}
			}
			return s.registerWait(ctx, tx, run.ref, run.env, ev.StepID, p.Event, p.Correlation)
		case history.KindSubflow:
			if run.forked {
				if then, ok, err := s.replaySignal(ctx, tx, run, ev); err != nil || ok {
					return then, err
				}
			}
			return s.startSubflow(ctx, tx, run, ev, p, taint)
		}
	case history.ApprovalRequested:
		p := ev.Payload.(history.ApprovalRequestedPayload)
		var subject any
		if m, ok := sealed.(map[string]any); ok {
			subject = m["subject"]
		}
		subj, _ := json.Marshal(subject)
		required := p.Count
		if required <= 0 {
			required = 1
		}
		var timeoutAt *time.Time
		if p.TimeoutAt != "" {
			t, err := history.ParseTime(p.TimeoutAt)
			if err != nil {
				return nil, err
			}
			timeoutAt = &t
		}
		var levels, constraints []byte
		if len(p.Levels) > 0 {
			levels, _ = json.Marshal(p.Levels)
		}
		if p.Constraints != nil {
			constraints, _ = json.Marshal(p.Constraints)
		}
		// An escalation re-opens the step at its first level with new approvers.
		if _, err := tx.Exec(ctx, `INSERT INTO approvals (tenant_id, run_id, step_id, role, policy, required, subject, timeout_at, levels, level, step_up, constraints, policy_version)
			VALUES ($1, $2, $3, NULLIF($4, ''), NULLIF($5, ''), $6, $7, $8, $9, 0, NULLIF($10, ''), $11, NULLIF($12, 0))
			ON CONFLICT (run_id, step_id) DO UPDATE SET role = EXCLUDED.role, required = EXCLUDED.required, timeout_at = EXCLUDED.timeout_at,
			  levels = EXCLUDED.levels, level = 0, status = 'open', requested_at = now()`,
			tenant, run.ref.ID, ev.StepID, p.Role, p.Policy, required, subj, timeoutAt, levels, p.StepUp, constraints, p.PolicyVersion); err != nil {
			return nil, err
		}
		if p.TimeoutAt != "" {
			at, err := history.ParseTime(p.TimeoutAt)
			if err != nil {
				return nil, err
			}
			return nil, insertTimer(ctx, tx, tenant, run.ref.ID, ev.StepID, "approval_timeout", at)
		}
	case history.StepCompleted:
		if err := dropWait(ctx, tx, run.ref.ID, def, ev.StepID); err != nil {
			return nil, err
		}
		// Closes an approval, if this step was one (decision or timeout).
		if out, ok := ev.Payload.(history.CompletedPayload).Output.(map[string]any); ok {
			if d, _ := out["decision"].(string); d != "" {
				st := d
				if out["reason"] == "timeout" {
					st = "expired"
				}
				if _, err := tx.Exec(ctx, `UPDATE approvals SET status = $3, closed_at = now() WHERE run_id = $1 AND step_id = $2 AND status = 'open'`,
					run.ref.ID, ev.StepID, st); err != nil {
					return nil, err
				}
			}
		}
	case history.StepFailed:
		// A step that timed out waits no longer: a signal that comes now
		// is buffered for whoever waits next, not handed to this step.
		if err := dropWait(ctx, tx, run.ref.ID, def, ev.StepID); err != nil {
			return nil, err
		}
		p := ev.Payload.(history.FailedPayload)
		if p.Error.Next == "park" || (p.Error.Next == "fail" && isCompensation(ev.StepID)) {
			if _, err := tx.Exec(ctx, `UPDATE runs SET status = 'needs_reconciliation' WHERE id = $1`, run.ref.ID); err != nil {
				return nil, err
			}
			return nil, QueueOutcome(ctx, tx, run.ref.ID, "needs_reconciliation")
		}
	case history.StepCancelled:
		// A task a worker already holds is left to it: the worker checks for
		// cancellation before recording intent, and decide waits for a write
		// already under way.
		for _, q := range []string{
			`DELETE FROM tasks WHERE run_id = $1 AND step_id = $2 AND ` + unstartedTask,
			`DELETE FROM timers WHERE run_id = $1 AND step_id = $2 AND fired_at IS NULL`,
			`UPDATE approvals SET status = 'cancelled', closed_at = now() WHERE run_id = $1 AND step_id = $2 AND status = 'open'`,
			`UPDATE form_requests SET status = 'cancelled' WHERE run_id = $1 AND step_id = $2 AND status = 'pending'`,
			// What a chat held towards it (a sealed location) goes with it.
			`DELETE FROM form_chat_answers c USING form_requests r WHERE r.id = c.request_id AND r.run_id = $1 AND r.step_id = $2`,
		} {
			if _, err := tx.Exec(ctx, q, run.ref.ID, ev.StepID); err != nil {
				return nil, err
			}
		}
		// A withdrawn subflow step's child run is cancelled with reversing
		// (decision 0054), whatever withdrew the step. In a run cancelled
		// with reversing the step keeps its wait, so it hears when each
		// child has ended, and decide waits for that. A step withdrawn for
		// another reason (a branch that lost, a scope that failed) is not
		// waited for: its wait goes, and the child reverses on its own.
		children, waited, err := s.childrenToReverse(ctx, tx, run, ev.StepID)
		if err != nil {
			return nil, err
		}
		if len(children) == 0 || !waited {
			if _, err := tx.Exec(ctx, `DELETE FROM signal_waits WHERE run_id = $1 AND step_id = $2`, run.ref.ID, ev.StepID); err != nil {
				return nil, err
			}
		}
		if len(children) == 0 {
			break
		}
		if !waited {
			// Now, before a later event of this batch ends the run and
			// cancels the children it finds outright (cancelChildren).
			// Nothing comes back to this run: the step's wait is gone.
			return nil, s.reverseChildren(ctx, tx, run.ref.TenantID, children)
		}
		// After decide's batch: a child with nothing to reverse ends at
		// once and tells this step so, and that event must follow the
		// batch and be decided in the next round.
		return func() error { return s.reverseChildren(ctx, tx, run.ref.TenantID, children) }, nil
	case history.RunCompleted:
		return nil, s.endRun(ctx, tx, run, def, "completed")
	case history.RunFailed:
		return nil, s.endRun(ctx, tx, run, def, "failed")
	case history.RunCancelled:
		return nil, s.endRun(ctx, tx, run, def, "cancelled") // a reversed cancel, once its compensations ran
	}
	return nil, nil
}

// dropWait removes the signal wait of a step that has completed or failed.
// Only steps that wait have one (a signal, form, callback or subflow step,
// whatever a capability step expanded to); other steps cost no statement.
func dropWait(ctx context.Context, tx pgx.Tx, run uuid.UUID, def *wd.Definition, inst string) error {
	if _, id := history.SplitInstance(inst); def != nil {
		if st := def.Step(id); st != nil {
			switch st.Type {
			case "signal", "form", "callback", "subflow":
			default:
				return nil
			}
		}
	}
	_, err := tx.Exec(ctx, `DELETE FROM signal_waits WHERE run_id = $1 AND step_id = $2`, run, inst)
	return err
}

// waitSettled reports whether the step a wait row belongs to has already
// completed or failed, so that the row is stale (an older engine left a
// timed-out step's wait behind). A cancelled step is not settled here: a
// subflow step withdrawn by a cancel keeps its wait to hear from its child.
func waitSettled(ctx context.Context, tx pgx.Tx, run uuid.UUID, step string) (bool, error) {
	var last string
	err := tx.QueryRow(ctx, `SELECT type FROM run_events WHERE run_id = $1 AND step_id = $2 AND type IN ($3, $4, $5) ORDER BY seq DESC LIMIT 1`,
		run, step, history.StepScheduled, history.StepCompleted, history.StepFailed).Scan(&last)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return last != history.StepScheduled, err
}

func isCompensation(inst string) bool {
	return len(inst) > len(history.CompensationPrefix) && inst[:len(history.CompensationPrefix)] == history.CompensationPrefix
}

func insertTimer(ctx context.Context, tx pgx.Tx, tenant, run uuid.UUID, step, kind string, at time.Time) error {
	var stepArg any
	if step != "" {
		stepArg = step
	}
	_, err := tx.Exec(ctx, `INSERT INTO timers (id, tenant_id, run_id, step_id, kind, fire_at) VALUES ($1, $2, $3, $4, $5, $6)`,
		uuid.Must(uuid.NewV7()), tenant, run, stepArg, kind, at)
	return err
}

// policySnapshots loads the active versions of the approval policies a
// definition names. A missing one is left out: the approval step fails with
// the reason when it is reached.
func policySnapshots(ctx context.Context, tx pgx.Tx, def *wd.Definition) (map[string]history.PolicySnapshot, error) {
	var names []string
	var walk func([]*wd.Step)
	walk = func(steps []*wd.Step) {
		for _, st := range steps {
			if st.Approval != nil && st.Approval.Policy != "" {
				names = append(names, st.Approval.Policy)
			}
			for _, sub := range st.Children() {
				walk(sub)
			}
		}
	}
	walk(def.Steps)
	if len(names) == 0 {
		return nil, nil
	}
	rows, err := tx.Query(ctx, `SELECT name, version, document FROM approval_policies WHERE state = 'active' AND name = ANY ($1)`, names)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]history.PolicySnapshot{}
	for rows.Next() {
		var name string
		var ps history.PolicySnapshot
		if err := rows.Scan(&name, &ps.Version, &ps.Document); err != nil {
			return nil, err
		}
		out[name] = ps
	}
	return out, rows.Err()
}

// DefaultRetention applies when a workflow sets no settings.retention.
const DefaultRetention = 90 * 24 * time.Hour

// Retention is how long an ended run of def is kept in tenant (spec 9.4):
// the workflow's settings.retention, else the tenant's governance default,
// else DefaultRetention, capped by the plan (spec 16.2). def may be nil
// (no workflow known): the tenant's default then applies. A form
// submission that starts no run is kept as long (forms.Service.Retention).
func (s *Store) Retention(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, def *wd.Definition) (time.Duration, error) {
	retention := DefaultRetention
	var tenantDefault string
	if err := tx.QueryRow(ctx, `SELECT COALESCE(default_retention, '') FROM governance_settings WHERE tenant_id = $1`, tenant).Scan(&tenantDefault); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	if d, err := wd.ParseDuration(tenantDefault); err == nil && d > 0 {
		retention = d
	}
	if def != nil {
		if def.Settings.Retention == wd.RetentionConversations {
			// As long as the business keeps its conversations (decision 0078
			// V5): the run goes with the conversation's rows.
			days := 30
			if err := tx.QueryRow(ctx, `SELECT conversation_days FROM tenant_channel_settings WHERE tenant_id = $1`, tenant).Scan(&days); err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return 0, err
			}
			retention = time.Duration(days) * 24 * time.Hour
		} else if d, err := wd.ParseDuration(def.Settings.Retention); err == nil && d > 0 {
			retention = d
		}
	}
	lim, err := s.limitsTx(ctx, tx, tenant)
	if err != nil {
		return 0, err
	}
	if c := time.Duration(lim.MaxRetentionDays) * 24 * time.Hour; c > 0 && retention > c {
		retention = c
	}
	return retention, nil
}

// unstartedTask picks, in a DELETE FROM tasks, the tasks that can be
// withdrawn: no worker holds them and their attempt recorded no intent. A
// task between leases whose attempt did record one (its worker died, or it
// is waiting to reconcile) is kept: a worker must still settle that write.
const unstartedTask = `lease_owner IS NULL AND NOT EXISTS (SELECT 1 FROM run_events e
	WHERE e.run_id = tasks.run_id AND e.step_id = tasks.step_id AND e.attempt = tasks.attempt AND e.type = 'EffectIntent')`

// endRun marks a run terminal, starts its retention clock (spec 9.4), clears
// what it no longer needs, and admits queued runs its slot was holding back.
// Tasks a worker holds are left alone: its result is still recorded, but
// one that has sent nothing yet sends nothing now (Worker.recordIntent).
func (s *Store) endRun(ctx context.Context, tx pgx.Tx, r runRow, def *wd.Definition, status string) error {
	run := r.ref.ID
	retention, err := s.Retention(ctx, tx, r.ref.TenantID, def)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE runs SET status = $2, ended_at = now(), retain_until = now() + $3::interval WHERE id = $1`,
		run, status, fmt.Sprintf("%d seconds", int64(retention.Seconds()))); err != nil {
		return err
	}
	// The run's files go no later than the run itself; a conversation's
	// files go with it exactly (decision 0078 V5).
	fileExpiry := `least(expires_at, now() + $2::interval)`
	if def != nil && def.Settings.Retention == wd.RetentionConversations {
		fileExpiry = `now() + $2::interval`
	}
	if _, err := tx.Exec(ctx, `UPDATE run_files SET expires_at = `+fileExpiry+` WHERE tenant_id = $3 AND run_id = $1`, run, fmt.Sprintf("%d seconds", int64(retention.Seconds())), r.ref.TenantID); err != nil {
		return err
	}
	if status == "completed" {
		if err := recordFirstRun(ctx, tx, r.ref.TenantID, run); err != nil {
			return err
		}
	}
	if err := QueueOutcome(ctx, tx, run, status); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM concurrency_slots WHERE run_id = $1`, run); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE approvals SET status = 'cancelled', closed_at = now() WHERE run_id = $1 AND status = 'open'`, run); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM tasks WHERE run_id = $1 AND `+unstartedTask, run); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM timers WHERE run_id = $1 AND fired_at IS NULL`, run); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM signal_waits WHERE run_id = $1`, run); err != nil {
		return err
	}
	// A form step's link is withdrawn with its run (forms 6.7).
	if _, err := tx.Exec(ctx, `UPDATE form_requests SET status = 'cancelled' WHERE run_id = $1 AND status = 'pending'`, run); err != nil {
		return err
	}
	// And what a chat held towards one of them (device fields D1).
	if _, err := tx.Exec(ctx, `DELETE FROM form_chat_answers c USING form_requests r WHERE r.id = c.request_id AND r.run_id = $1`, run); err != nil {
		return err
	}
	// Subflows (subflows.go): the step that started this run hears how it
	// ended, and the children this run was waiting for are cancelled.
	if err := s.cancelChildren(ctx, tx, r); err != nil {
		return err
	}
	if err := s.notifyParent(ctx, tx, r, status); err != nil {
		return err
	}
	return s.promote(ctx, tx, r.ref.TenantID, r.workflowID)
}

// QueueOutcome tells the notifier how a run ended, in tx (no-technical-
// steps N12): a failure, a wait for reconciliation, or the end of a run a
// person started (started_by is their user id). Anything else, nothing.
func QueueOutcome(ctx context.Context, tx pgx.Tx, run uuid.UUID, status string) error {
	_, err := tx.Exec(ctx, `INSERT INTO run_outcomes (run_id, tenant_id, status)
		SELECT r.id, r.tenant_id, $2 FROM runs r
		 WHERE r.id = $1 AND NOT r.sandbox AND ($2 IN ('failed', 'needs_reconciliation')
		   OR ($2 = 'completed' AND r.started_by ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$'))
		ON CONFLICT DO NOTHING`, run, status)
	return err
}

// recordFirstRun stamps a self-serve tenant's first successful run (gate
// G4: signup to first successful run in under 15 minutes) and observes the
// time it took. Tenants that did not sign themselves up have no row, and
// later runs find the stamp set: either way nothing is written.
func recordFirstRun(ctx context.Context, tx pgx.Tx, tenant, run uuid.UUID) error {
	var secs float64
	err := tx.QueryRow(ctx, `UPDATE tenant_onboarding SET first_run_at = now(), first_run_id = $2
		WHERE tenant_id = $1 AND first_run_at IS NULL AND source = 'signup'
		RETURNING extract(epoch FROM first_run_at - signed_up_at)::float8`, tenant, run).Scan(&secs)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	telemetry.FirstRunSeconds.Observe(max(secs, 0))
	return nil
}

// signalLock serialises waiting and delivery for one (tenant, environment,
// event, correlation), so a signal can never slip between the two.
func signalLock(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, env, event, correlation string) error {
	h := fnv.New64a()
	_, _ = h.Write([]byte(tenant.String() + "\x00" + env + "\x00" + event + "\x00" + correlation))
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, int64(h.Sum64())) //nolint:gosec // bit-for-bit reinterpretation as a lock key
	return err
}

// CorrelationCategory is the pseudonym category runs.correlation_key is
// kept under: a keyed hash of the correlation under the tenant's
// pseudonymisation key, never the value. A correlation is often built from
// personal data (a phone number, an account number), which the run's
// history seals; the column must not keep it in the clear, past erasure,
// for the run's whole retention. It is found only by someone who already
// knows the value, which is what an exact search needs.
const CorrelationCategory = "correlation"

// registerWait records that a step waits for a signal, or delivers a
// buffered one immediately. Only signals delivered to the run's own
// environment match. The run keeps the correlation it last waited on, as
// its keyed hash, which GET /v1/runs?correlation_key= finds it by (spec
// 15.1).
func (s *Store) registerWait(ctx context.Context, tx pgx.Tx, ref RunRef, env, step, event, correlation string) (func() error, error) {
	if err := signalLock(ctx, tx, ref.TenantID, env, event, correlation); err != nil {
		return nil, err
	}
	if ss, ok := s.PII.(pii.SubjectSealer); ok {
		key, err := ss.SubjectForTx(ctx, tx, ref.TenantID, CorrelationCategory, correlation)
		if err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `UPDATE runs SET correlation_key = $2 WHERE id = $1 AND correlation_key IS DISTINCT FROM $2`, ref.ID, key); err != nil {
			return nil, err
		}
	}
	var id uuid.UUID
	var payload []byte
	err := tx.QueryRow(ctx, `DELETE FROM signals WHERE id = (
		SELECT id FROM signals WHERE tenant_id = $1 AND environment = $2 AND event = $3 AND correlation = $4 AND expires_at > now()
		 ORDER BY received_at LIMIT 1) RETURNING id, payload`, ref.TenantID, env, event, correlation).Scan(&id, &payload)
	if errors.Is(err, pgx.ErrNoRows) {
		_, err := tx.Exec(ctx, `INSERT INTO signal_waits (tenant_id, run_id, step_id, environment, event, correlation) VALUES ($1, $2, $3, $4, $5, $6)`,
			ref.TenantID, ref.ID, step, env, event, correlation)
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return func() error {
		sealed, err := s.resealSignal(ctx, tx, ref, event, payload)
		if err != nil {
			return err
		}
		_, err = appendEvent(ctx, tx, ref.ID, history.SignalReceived, step, 0, sealed, history.OriginSignal)
		return err
	}, nil
}

func signalPayload(event string, payload []byte) map[string]any {
	var v any
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &v)
	}
	return map[string]any{"event": event, "payload": v}
}

// SignalTTL is how long an unmatched signal stays buffered.
const SignalTTL = 7 * 24 * time.Hour

// DeliverSignal hands an external event to every run in the environment
// waiting for it, or buffers it there. It returns the runs it woke. The
// personal values the detectors recognise in payload are sealed wherever
// it is kept (sealSignal).
func (s *Store) DeliverSignal(ctx context.Context, tenant uuid.UUID, env, event, correlation string, payload any) ([]uuid.UUID, error) {
	woke, _, err := s.deliverSignal(ctx, tenant, env, event, correlation, "", payload, nil)
	return woke, err
}

// DeliverSignalOnce is DeliverSignal for provider deliveries that may
// repeat: a dedupKey already received for this event in this environment
// is ignored, in the same transaction that delivers it. It reports whether
// it was new.
func (s *Store) DeliverSignalOnce(ctx context.Context, tenant uuid.UUID, env, event, correlation, dedupKey string, payload any) ([]uuid.UUID, bool, error) {
	return s.deliverSignal(ctx, tenant, env, event, correlation, dedupKey, payload, nil)
}

// DeliverSignalPII is DeliverSignalOnce for a payload whose personal
// fields are known (a connector trigger's declared pii: a message's sender
// and text): paths are places in payload, as StartRequest.TriggerPII are
// in a trigger, sealed with what the detectors recognise.
func (s *Store) DeliverSignalPII(ctx context.Context, tenant uuid.UUID, env, event, correlation, dedupKey string, payload any, paths []pii.Path) ([]uuid.UUID, bool, error) {
	return s.deliverSignal(ctx, tenant, env, event, correlation, dedupKey, payload, paths)
}

// DeliverSignalToRun hands a signal to one run, waiting for it at step (a
// page's button, docs/spec/pages.md §7): never to another run waiting
// under the same correlation, and never buffered for later. It reports
// whether the run took it (false: it was not waiting there any more).
func (s *Store) DeliverSignalToRun(ctx context.Context, tenant, run uuid.UUID, step, event string, payload any) (bool, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return false, err
	}
	var took bool
	err = db.InTenantTxRetry(ctx, s.Pool, []uuid.UUID{tenant}, false, func(tx pgx.Tx) error {
		took = false
		var env, correlation string
		err := tx.QueryRow(ctx, `SELECT environment, correlation FROM signal_waits WHERE tenant_id = $1 AND run_id = $2 AND step_id = $3 AND event = $4`,
			tenant, run, step, event).Scan(&env, &correlation)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := signalLock(ctx, tx, tenant, env, event, correlation); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM signal_waits WHERE tenant_id = $1 AND run_id = $2 AND step_id = $3 AND event = $4`, tenant, run, step, event)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		if _, err := lockRun(ctx, tx, run); err != nil {
			return err
		}
		stale, err := waitSettled(ctx, tx, run, step)
		if err != nil || stale {
			return err
		}
		if _, err := appendEvent(ctx, tx, run, history.SignalReceived, step, 0, signalPayload(event, raw), history.OriginSignal); err != nil {
			return err
		}
		if !deciding(ctx, run) {
			if err := s.decideInline(ctx, tx, RunRef{ID: run, TenantID: tenant}); err != nil {
				return err
			}
		}
		took = true
		return nil
	})
	return took, err
}

func (s *Store) deliverSignal(ctx context.Context, tenant uuid.UUID, env, event, correlation, dedupKey string, payload any, paths []pii.Path) ([]uuid.UUID, bool, error) {
	if env == "" {
		return nil, false, errors.New("signal: no environment")
	}
	fresh := true
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, false, err
	}
	var woke []uuid.UUID
	// Run again when the database ended it to break a deadlock (the run
	// it wakes is ending): it rolled back, and the signal is not lost.
	err = db.InTenantTxRetry(ctx, s.Pool, []uuid.UUID{tenant}, false, func(tx pgx.Tx) error {
		woke, fresh = woke[:0], true
		if dedupKey != "" {
			// The receipt marks the delivery as seen; no run is started (uuid.Nil).
			tag, err := tx.Exec(ctx, insertReceipt,
				tenant, "signal/"+env+"/"+event, dedupKey, uuid.Nil)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				fresh = false
				return nil
			}
		}
		var err error
		woke, err = s.deliverSignalTx(ctx, tx, tenant, env, event, correlation, raw, paths, true)
		return err
	})
	return woke, fresh, err
}

// deliverSignalTx hands a signal to the runs waiting for it in tx, and
// buffers it when none is (buffer), or drops it (a subflow's report to a
// parent that no longer waits). A run being decided in this very call
// (a child that ended inside its parent's decision) is not decided
// again here: the decision under way reads the event in its next round.
// paths are the payload's personal places (DeliverSignalPII); it is
// sealed with each run's cipher, or, buffered, as received (sealSignal).
func (s *Store) deliverSignalTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, env, event, correlation string, raw []byte, paths []pii.Path, buffer bool) ([]uuid.UUID, error) {
	if err := signalLock(ctx, tx, tenant, env, event, correlation); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `DELETE FROM signal_waits WHERE tenant_id = $1 AND environment = $2 AND event = $3 AND correlation = $4 RETURNING run_id, step_id`,
		tenant, env, event, correlation)
	if err != nil {
		return nil, err
	}
	type wait struct {
		run  uuid.UUID
		step string
	}
	var waits []wait
	for rows.Next() {
		var w wait
		if err := rows.Scan(&w.run, &w.step); err != nil {
			return nil, err
		}
		waits = append(waits, w)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var woke []uuid.UUID
	for _, w := range waits {
		if _, err := lockRun(ctx, tx, w.run); err != nil {
			return nil, err
		}
		// Under the run's lock: a step that settled since its wait was
		// written (or whose wait an older engine left) is passed over.
		stale, err := waitSettled(ctx, tx, w.run, w.step)
		if err != nil {
			return nil, err
		}
		if stale {
			continue
		}
		cipher, err := s.signalCipher(ctx, tx, w.run)
		if err != nil {
			return nil, err
		}
		sealed, err := s.sealSignal(ctx, tx, cipher, tenant, raw, paths)
		if err != nil {
			return nil, err
		}
		if _, err := appendEvent(ctx, tx, w.run, history.SignalReceived, w.step, 0, signalPayload(event, sealed), history.OriginSignal); err != nil {
			return nil, err
		}
		if !deciding(ctx, w.run) {
			if err := s.decideInline(ctx, tx, RunRef{ID: w.run, TenantID: tenant}); err != nil {
				return nil, err
			}
		}
		woke = append(woke, w.run)
	}
	if len(woke) == 0 && buffer {
		kept, err := s.sealSignal(ctx, tx, pii.Received(s.PII), tenant, raw, paths)
		if err != nil {
			return nil, err
		}
		_, err = tx.Exec(ctx, `INSERT INTO signals (id, tenant_id, environment, event, correlation, payload, expires_at) VALUES ($1, $2, $3, $4, $5, $6, now() + $7::interval)`,
			uuid.Must(uuid.NewV7()), tenant, env, event, correlation, kept, SignalTTL.String())
		return nil, err
	}
	return woke, nil
}

// DecideApproval records a decision on an open approval step. Policy checks
// (role, separation of duties, step-up) belong to the API layer.
func (s *Store) DecideApproval(ctx context.Context, ref RunRef, step, decision, decidedBy, channel string) error {
	if decision != "approved" && decision != "rejected" {
		return fmt.Errorf("decision must be approved or rejected, got %q", decision)
	}
	return db.InTenantTx(ctx, s.Pool, []uuid.UUID{ref.TenantID}, func(tx pgx.Tx) error {
		if _, err := lockRun(ctx, tx, ref.ID); err != nil {
			return err
		}
		hist, err := History(ctx, tx, ref.ID)
		if err != nil {
			return err
		}
		open := false
		for _, e := range hist {
			if e.StepID != step {
				continue
			}
			switch e.Type {
			case history.ApprovalRequested:
				open = true
			case history.ApprovalDecided, history.StepCompleted, history.StepFailed:
				open = false
			}
		}
		if !open {
			return fmt.Errorf("no open approval %q on run %s: %w", step, ref.ID, ErrNotFound)
		}
		if _, err := appendEvent(ctx, tx, ref.ID, history.ApprovalDecided, step, 0,
			history.ApprovalDecidedPayload{Decision: decision, DecidedBy: decidedBy, Channel: channel}, history.OriginAPI); err != nil {
			return err
		}
		return s.decideInline(ctx, tx, ref)
	})
}

// CancelRun cancels a run; nothing new starts (spec 4.10). With reverse
// (decision 0054), decide withdraws its unfinished steps, waits for writes
// already under way, runs its completed steps' compensations newest first
// and then ends it, so the run may still be running when this returns.
// Without, it ends now: steps a worker is executing still record their
// results, and completed steps stay as they are.
func (s *Store) CancelRun(ctx context.Context, ref RunRef, by string, reverse bool) error {
	// Run again when the database ended it to break a deadlock (a child
	// run reporting to this one as it is cancelled): it rolled back.
	return db.InTenantTxRetry(ctx, s.Pool, []uuid.UUID{ref.TenantID}, false, func(tx pgx.Tx) error {
		return s.cancelTx(ctx, tx, ref, by, reverse, history.OriginAPI)
	})
}

func (s *Store) cancelTx(ctx context.Context, tx pgx.Tx, ref RunRef, by string, reverse bool, origin string) error {
	run, err := lockRun(ctx, tx, ref.ID)
	if err != nil {
		return err
	}
	switch run.status {
	case "completed", "failed", "cancelled":
		return nil
	}
	if reverse && run.status != "queued" {
		// Decide ends the run once its writes under way have settled and
		// its compensations have run (decision 0054); asked twice, the
		// first request stands. Asking again does look at the run again,
		// which moves on one an older engine left waiting (requeueOpenIntents).
		asked, err := cancelRequested(ctx, tx, ref.ID)
		if err != nil {
			return err
		}
		if asked {
			if err := requeueOpenIntents(ctx, tx, run); err != nil {
				return err
			}
			return s.decideInline(ctx, tx, ref)
		}
		if _, err := appendEvent(ctx, tx, ref.ID, history.CancelRequested, "", 0, history.CancelPayload{By: by}, origin); err != nil {
			return err
		}
		return s.decideInline(ctx, tx, ref)
	}
	if _, err := appendEvent(ctx, tx, ref.ID, history.RunCancelled, "", 0, map[string]any{"by": by}, origin); err != nil {
		return err
	}
	def, err := s.runDefinition(ctx, tx, run.workflowID, run.version, run.expansion)
	if err != nil {
		return err
	}
	return s.endRun(ctx, tx, run, def, "cancelled")
}

// requeueOpenIntents gives back its task to a write whose last attempt
// recorded an intent and no outcome, and has no task. Every such attempt
// should have one: a worker must settle it. Before a cancelled step with
// an open intent was settled, its task was dropped instead, and the run
// waited for ever for an outcome; this lets a second cancel request move
// such a run on. The worker that claims the task only settles the write.
func requeueOpenIntents(ctx context.Context, tx pgx.Tx, run runRow) error {
	hist, err := History(ctx, tx, run.ref.ID)
	if err != nil {
		return err
	}
	type last struct {
		attempt      int
		queue        string
		intent, done bool
	}
	steps := map[string]*last{}
	var order []string
	for _, e := range hist {
		st := steps[e.StepID]
		switch e.Type {
		case history.StepScheduled:
			var p struct {
				Kind  string `json:"kind"`
				Queue string `json:"queue"`
			}
			if err := json.Unmarshal(e.Payload, &p); err != nil {
				return err
			}
			if p.Kind != history.KindTask {
				continue
			}
			if st == nil {
				order = append(order, e.StepID)
			}
			steps[e.StepID] = &last{attempt: e.Attempt, queue: p.Queue}
		case history.EffectIntent:
			if st != nil && e.Attempt == st.attempt {
				st.intent = true
			}
		case history.StepCompleted:
			if st != nil {
				st.done = true
			}
		case history.StepFailed:
			if st != nil && e.Attempt == st.attempt {
				st.done = true
			}
		}
	}
	for _, step := range order {
		st := steps[step]
		if !st.intent || st.done {
			continue
		}
		if _, err := tx.Exec(ctx, `INSERT INTO tasks (id, tenant_id, run_id, step_id, attempt, queue) VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (run_id, step_id, attempt) DO NOTHING`, uuid.Must(uuid.NewV7()), run.ref.TenantID, run.ref.ID, step, st.attempt, st.queue); err != nil {
			return err
		}
	}
	return nil
}

func cancelRequested(ctx context.Context, tx pgx.Tx, run uuid.UUID) (bool, error) {
	var asked bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM run_events WHERE run_id = $1 AND type = $2)`, run, history.CancelRequested).Scan(&asked)
	return asked, err
}

// RunStatus reports a run's status.
func (s *Store) RunStatus(ctx context.Context, ref RunRef) (string, error) {
	var st string
	err := db.InTenantTx(ctx, s.Pool, []uuid.UUID{ref.TenantID}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT status FROM runs WHERE id = $1`, ref.ID).Scan(&st)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return st, err
}

// RunHistory returns a run's events.
func (s *Store) RunHistory(ctx context.Context, ref RunRef) ([]history.Event, error) {
	var h []history.Event
	err := db.InTenantTx(ctx, s.Pool, []uuid.UUID{ref.TenantID}, func(tx pgx.Tx) error {
		var err error
		h, err = History(ctx, tx, ref.ID)
		return err
	})
	return h, err
}

// HistoryAfter returns up to limit events after seq, sealed as RunHistory
// returns them, for streaming a run as it goes.
func (s *Store) HistoryAfter(ctx context.Context, ref RunRef, after int64, limit int) ([]history.Event, error) {
	var out []history.Event
	err := db.InTenantTx(ctx, s.Pool, []uuid.UUID{ref.TenantID}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT seq, type, COALESCE(step_id, ''), COALESCE(attempt, 0), payload, recorded_at, origin
			FROM run_events WHERE run_id = $1 AND seq > $2 ORDER BY seq LIMIT $3`, ref.ID, after, limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var e history.Event
			var payload []byte
			if err := rows.Scan(&e.Seq, &e.Type, &e.StepID, &e.Attempt, &payload, &e.RecordedAt, &e.Origin); err != nil {
				return err
			}
			e.Payload = payload
			out = append(out, e)
		}
		return rows.Err()
	})
	return out, err
}

func dbTx(ctx context.Context, s *Store, tenant uuid.UUID, fn func(pgx.Tx) error) error {
	return db.InTenantTx(ctx, s.Pool, []uuid.UUID{tenant}, fn)
}

// SubjectRenewer gives a person who writes again after their erasure a
// new key (secrets.Vault.RenewSubjectTx): only a run their message starts
// asks for it.
type SubjectRenewer interface {
	RenewSubjectTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, category string, value any) (string, error)
}

// setCustomer records whose message started the run (Customer), or
// inherits it from the run it is a child or fork of. The customer's key
// is made (or made again, for a person erased who came back) before
// anything is sealed under it.
func (s *Store) setCustomer(ctx context.Context, tx pgx.Tx, req StartRequest, run uuid.UUID) error {
	var from uuid.UUID
	switch {
	case req.Customer != nil && req.Customer.Value != "":
		r, ok := s.PII.(SubjectRenewer)
		if !ok {
			return nil
		}
		subject, err := r.RenewSubjectTx(ctx, tx, req.TenantID, req.Customer.Category, req.Customer.Value)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE runs SET customer_subject = $2 WHERE id = $1`, run, subject)
		return err
	case req.Parent != nil:
		from = req.Parent.Run
	case req.Fork != nil:
		from = req.Fork.Parent
	default:
		return nil
	}
	_, err := tx.Exec(ctx, `UPDATE runs SET customer_subject = (SELECT customer_subject FROM runs WHERE id = $2) WHERE id = $1`, run, from)
	return err
}

// setSandbox marks a test conversation's run, or one started by such a run
// (a child, a fork): nothing it would change is sent.
func setSandbox(ctx context.Context, tx pgx.Tx, req StartRequest, run uuid.UUID) error {
	var err error
	switch {
	case req.Sandbox:
		_, err = tx.Exec(ctx, `UPDATE runs SET sandbox = true WHERE id = $1`, run)
	case req.Parent != nil:
		_, err = tx.Exec(ctx, `UPDATE runs SET sandbox = (SELECT sandbox FROM runs WHERE id = $2) WHERE id = $1`, run, req.Parent.Run)
	case req.Fork != nil:
		_, err = tx.Exec(ctx, `UPDATE runs SET sandbox = (SELECT sandbox FROM runs WHERE id = $2) WHERE id = $1`, run, req.Fork.Parent)
	}
	return err
}

// withScanRead is a manual start's trigger with its scan input as the run
// keeps it (device fields §7, D2): {state, source, text, format}, its
// source set here from whether the phone gave a format, never from the
// body. The caller's maps are left as they were.
func withScanRead(def *wd.Definition, raw any, devicesRead, person bool) any {
	trigger, ok := raw.(map[string]any)
	if !ok {
		return raw
	}
	if t, _ := trigger["type"].(string); t != "manual" {
		return trigger
	}
	body, ok := trigger["body"].(map[string]any)
	if !ok {
		return trigger
	}
	b := make(map[string]any, len(body))
	for k, v := range body {
		b[k] = v
	}
	changed := def.ReadScanInputBy(b, person)
	if !devicesRead {
		for name, kind := range wd.DeviceInputs(def) {
			if _, ok := b[name]; ok && kind != wd.DeviceScan {
				b[name] = map[string]any{"state": "unavailable", "reason": "it was not answered on a device"}
				changed = true
			}
		}
	}
	if !changed {
		return trigger
	}
	out := make(map[string]any, len(trigger))
	for k, v := range trigger {
		out[k] = v
	}
	out["body"] = b
	return out
}
