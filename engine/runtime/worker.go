package runtime

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/container"
	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/decide"
	"github.com/israel-duff/taskiem/engine/drift"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/expr"
	"github.com/israel-duff/taskiem/engine/history"
	"github.com/israel-duff/taskiem/engine/payouts"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/sandbox"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/engine/stuckwatch"
	"github.com/israel-duff/taskiem/engine/switches"
	"github.com/israel-duff/taskiem/engine/telemetry"
	"github.com/israel-duff/taskiem/engine/wd"
)

var exprEngine = expr.MustNew()

// Secrets resolves secret values for a tenant and environment at execution
// time. Values never enter history (spec 3.3).
type Secrets interface {
	Get(ctx context.Context, tenant uuid.UUID, environment, name string) (string, error)
}

// ReservedSecret reports whether a secret name belongs to the platform, not
// to workflows: Git sync's credentials and webhook secret (kept in their own
// environment since migration 00028, refused here too), and webhook
// triggers' keys ("webhook_" plus the WD id, so "webhook_wf_..."), which
// tenants set but only deliveries are verified with. A workflow naming one
// fails rather than reading it.
func ReservedSecret(name string) bool {
	return name == "git_credentials" || name == "git_webhook_secret" || strings.HasPrefix(name, "webhook_wf_")
}

// secret reads a secret a workflow names. Each secret is decrypted at most
// once per attempt, so the vault records one read per secret per attempt.
func (w *Worker) secret(ctx context.Context, p *plan, name string) (string, error) {
	if ReservedSecret(name) {
		return "", fmt.Errorf("secret %q is reserved for the platform: %w", name, effects.ErrFatal)
	}
	if v, ok := p.secrets[name]; ok {
		return v, nil
	}
	v, err := w.Secrets.Get(secrets.WithUse(ctx, p.use(secrets.KindSecret)), p.c.tenant, p.env, name)
	if err != nil {
		return "", err
	}
	if p.secrets == nil {
		p.secrets = map[string]string{}
	}
	p.secrets[name] = v
	return v, nil
}

// use describes this attempt's reads to the vault (secret_reads).
func (p *plan) use(kind string) secrets.Use {
	purpose := "step." + p.stepType
	if p.mode == modeReconcile {
		purpose = "step.reconcile"
	}
	return secrets.Use{Kind: kind, Purpose: purpose, RunID: p.c.run, StepID: p.c.step, Attempt: p.c.attempt, Actor: "system"}
}

// MapSecrets is an in-memory Secrets for development and tests.
type MapSecrets map[string]string

func (m MapSecrets) Get(_ context.Context, _ uuid.UUID, _ string, name string) (string, error) {
	v, ok := m[name]
	if !ok {
		return "", fmt.Errorf("secret %q is not set", name)
	}
	return v, nil
}

// Connections resolves connector credentials for a tenant and environment.
type Connections interface {
	Credentials(ctx context.Context, tenant uuid.UUID, environment, connector, name string) (map[string]string, error)
}

// CredentialRotator stores credentials a provider rotates, once across
// workers (connector.Request.Rotate); secrets.Vault implements it.
type CredentialRotator interface {
	RotateCredentials(ctx context.Context, tenant uuid.UUID, environment, connector, name string, fn func(map[string]string) (map[string]string, error)) (map[string]string, error)
}

// Hooks inject faults for the crash-recovery suite. A hook returning an
// error makes the worker abandon the task at that point, as if the process
// died: nothing more is written and the lease is left to expire.
type Hooks struct {
	AfterIntent func(inst string, attempt int) error
	AfterCall   func(inst string, attempt int) error
}

// Worker claims tasks from one queue and executes them.
type Worker struct {
	Store    *Store
	Registry *connector.Registry
	Secrets  Secrets
	// Egress guards every outbound connection (spec 14.2).
	Egress *egress.Guard
	// Connections supplies connector credentials; secrets.Vault implements it.
	Connections Connections
	ID          string
	Queue       string
	// Pool is the worker pool this worker serves (TASKIEM_WORKER_POOL,
	// decision 0024): it claims only tasks of tenants routed there.
	// Default "shared".
	Pool        string
	Concurrency int
	Lease       time.Duration
	// CallTimeout bounds every provider call, measured for writes from when
	// EffectIntent was recorded. A worker never starts a write after that
	// deadline, and reconcile concludes "not found" only once it has
	// passed, so a stalled worker cannot send after another has re-sent.
	CallTimeout time.Duration
	Hooks       *Hooks
	Calls       *stuckwatch.Recorder // counts how the services answer; nil counts nothing
	Switches    *switches.Watch      // what staff switched off for everyone; nil: nothing
	Logger      *slog.Logger
	// Accounts are the bank accounts nothing is paid to.
	Accounts payouts.Accounts
	// Drain is how long in-flight steps may run on after shutdown begins
	// before they are cancelled (spec 15.4); default 30s. Nothing new is
	// claimed once shutdown begins.
	Drain time.Duration
	// Containers runs container steps (the "container" queue, spec 7.5);
	// nil: they fail as not enabled.
	Containers container.Runner
	// Proxy is the egress proxy for container steps with network
	// "egress"; ProxyAddr is its address as the sandbox reaches it
	// (host:port).
	Proxy     *egress.Proxy
	ProxyAddr string
	// CancelPoll is how often a running container step checks whether
	// it was cancelled; default 2s.
	CancelPoll time.Duration
	// AI runs ai steps (the "ai" queue, decision 0050); nil: they fail as
	// not set up.
	AI *AISteps
}

func (w *Worker) defaults() {
	if w.Queue == "" {
		w.Queue = "connector"
	}
	if w.Pool == "" {
		w.Pool = SharedPool
	}
	if w.Concurrency <= 0 {
		w.Concurrency = 16
		if w.Queue == "sandbox" || w.Queue == "container" {
			// Each script may use up to the sandbox memory cap; each
			// container holds a sandbox Pod.
			w.Concurrency = 4
		}
	}
	if w.Lease <= 0 {
		w.Lease = 60 * time.Second
	}
	if w.CallTimeout <= 0 {
		w.CallTimeout = 30 * time.Second
	}
	if w.Egress == nil {
		w.Egress = &egress.Guard{Logger: w.Logger}
	}
	if w.Logger == nil {
		w.Logger = slog.Default()
	}
	if w.ID == "" {
		w.ID = "worker-" + uuid.NewString()[:8]
	}
	if w.Secrets == nil {
		w.Secrets = MapSecrets{}
	}
}

type claim struct {
	task, tenant, run uuid.UUID
	step              string
	attempt           int
	epoch             int64
}

// releaseLeases hands back the leases this worker still holds once its
// executors have stopped (spec 15.4): a step cut off at the end of the
// drain is claimable at once rather than after its lease expires. The
// lease epoch is kept, so nothing this process still tries to write lands.
func (w *Worker) releaseLeases() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var n int
	if err := w.Store.Pool.QueryRow(ctx, `SELECT taskiem_release_leases($1)`, w.ID).Scan(&n); err != nil {
		w.Logger.Warn("could not release leases at shutdown; they expire instead", "worker", w.ID, "err", err)
		return
	}
	if n > 0 {
		telemetry.LeasesReleased.Add(float64(n))
		w.Logger.Info("released leases at shutdown", "worker", w.ID, "tasks", n)
	}
}

// Run claims and executes tasks until ctx ends. One claimer feeds the
// executors and claims only as many tasks as are free (decision 0002).
func (w *Worker) Run(ctx context.Context) error {
	w.defaults()
	if w.Queue == "sandbox" {
		sandbox.Init(0)
		// Compiling CPython takes seconds the first time; do it now, so no
		// step's time limit pays for it.
		go func() {
			if err := sandbox.InitPython(); err != nil {
				w.Logger.Error("python sandbox unavailable", "err", err)
			}
		}()
	}
	// The notification's payload is the new task's queue (00004_execution).
	// A task this process scheduled wakes the worker in memory (wake.go);
	// the notification its notifier then sends for other processes is
	// skipped here.
	local, unhear := w.Store.localWakes(w.Queue)
	defer unhear()
	wake, stop, err := listen(ctx, w.Store, "taskiem_tasks", func(n *pgconn.Notification) bool {
		return (n.Payload == w.Queue || n.Payload == "") && !w.Store.sentHere(n.PID)
	})
	if err != nil {
		if ctx.Err() != nil {
			return nil // told to stop while it was starting: no failure
		}
		return err
	}
	defer stop()
	go w.reportLive(ctx)
	if sw, ok := w.Containers.(container.Sweeper); ok && w.Queue == "container" {
		go w.sweep(ctx, sw)
	}
	// In-flight steps outlive ctx by up to Drain, so a shutdown does not
	// abort provider calls midway and leave outcomes unknown.
	execCtx, cancelExec := context.WithCancel(context.WithoutCancel(ctx))
	defer cancelExec()
	defer w.releaseLeases() // after the executors below have stopped
	drain := w.Drain
	if drain <= 0 {
		drain = 30 * time.Second
	}
	go func() {
		select {
		case <-ctx.Done():
		case <-execCtx.Done():
			return
		}
		t := time.NewTimer(drain)
		defer t.Stop()
		select {
		case <-t.C:
			cancelExec()
		case <-execCtx.Done():
		}
	}()
	work := make(chan claim)
	free := make(chan struct{}, w.Concurrency)
	for i := 0; i < w.Concurrency; i++ {
		free <- struct{}{}
	}
	var wg sync.WaitGroup
	for i := 0; i < w.Concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for c := range work {
				if err := recovered(func() error { return w.execute(execCtx, c) }); err != nil && execCtx.Err() == nil {
					w.Logger.Error("task failed to execute", "run", c.run, "step", c.step, "attempt", c.attempt, "err", err)
				}
				free <- struct{}{}
			}
		}()
	}
	defer func() { close(work); wg.Wait() }()
	for ctx.Err() == nil {
		select {
		case <-free:
		case <-ctx.Done():
			return nil
		}
		slots := 1
	more:
		for slots < w.Concurrency {
			select {
			case <-free:
				slots++
			default:
				break more
			}
		}
		claims, err := w.claim(ctx, slots)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			w.Logger.Error("claim failed", "err", err)
			claims = nil
		}
		for _, c := range claims {
			work <- c
		}
		for i := len(claims); i < slots; i++ {
			free <- struct{}{}
		}
		if len(claims) < slots {
			waitForEither(ctx, wake, local, time.Second)
		}
	}
	return nil
}

// recovered runs fn, turning a panic into an error: one task that trips
// a bug has its lease expire and is logged, rather than ending the process
// that serves every other tenant's tasks too.
func recovered(fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			telemetry.TaskPanics.Inc()
			err = fmt.Errorf("panic executing task: %v\n%s", r, debug.Stack())
		}
	}()
	return fn()
}

// RunOnce claims and executes every available task once, sequentially.
func (w *Worker) RunOnce(ctx context.Context) (int, error) {
	w.defaults()
	n := 0
	for {
		claims, err := w.claim(ctx, 1)
		if err != nil || len(claims) == 0 {
			return n, err
		}
		if err := w.execute(ctx, claims[0]); err != nil {
			return n, err
		}
		n++
	}
}

func (w *Worker) claim(ctx context.Context, n int) ([]claim, error) {
	tenantCap := w.Store.defaults().WorkerConcurrency
	if w.Queue == "container" {
		tenantCap = w.Store.defaults().ContainerConcurrency
	}
	rows, err := w.Store.Pool.Query(ctx, `SELECT task_id, tenant_id, run_id, step_id, attempt, lease_epoch, ready_seconds FROM taskiem_claim_tasks($1, $2, $3, $4::interval, $5, $6)`,
		w.Queue, w.ID, n, w.Lease.String(), tenantCap, w.Pool)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []claim
	delay := telemetry.DispatchDelay.WithLabelValues(w.Queue)
	for rows.Next() {
		var c claim
		var waited float64
		if err := rows.Scan(&c.task, &c.tenant, &c.run, &c.step, &c.attempt, &c.epoch, &waited); err != nil {
			return nil, err
		}
		delay.Observe(waited)
		out = append(out, c)
	}
	return out, rows.Err()
}

// reportLive records every 30 seconds that this worker serves its pool
// and queue, so operators never route work to a pool nobody serves.
func (w *Worker) reportLive(ctx context.Context) {
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for {
		if _, err := w.Store.Pool.Exec(ctx, `SELECT taskiem_worker_seen($1, $2, $3)`, w.ID, w.Queue, w.Pool); err != nil && ctx.Err() == nil {
			w.Logger.Debug("worker report failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// errFenced means this worker no longer holds the task's lease.
var errFenced = errors.New("fenced: lease lost")

// errAbandoned is a simulated crash from a hook.
var errAbandoned = errors.New("abandoned")

// errPostpone asks for the task to be requeued until p.intentAt + CallTimeout.
var errPostpone = errors.New("postpone")

// rateLimited asks for the task to be requeued until the connection's rate
// limit has a token for it: nothing was sent, and no retry is spent.
type rateLimited struct{ wait time.Duration }

func (e *rateLimited) Error() string { return fmt.Sprintf("rate limited for %s", e.wait) }

// takeRate draws one call from the connector's rate limit (spec 6.2), a
// token bucket in the database shared by every worker, inside prepare's
// transaction: committed only with the rest of prepare. Without a token it
// returns how long until one is due, and the task waits that long.
func takeRate(ctx context.Context, tx pgx.Tx, p *plan) error {
	if p.conn == nil || p.conn.Manifest.RateLimit == nil {
		return nil
	}
	rl := p.conn.Manifest.RateLimit
	rate, burst := rl.PerSecond(), float64(rl.Requests)
	if rate <= 0 {
		return nil
	}
	bucket := p.conn.Manifest.ID
	if rl.Scope != "tenant" {
		bucket += "/" + p.env + "/" + p.sched.Connection
	}
	if _, err := tx.Exec(ctx, `INSERT INTO connector_rate_buckets (tenant_id, bucket, tokens, updated_at) VALUES ($1, $2, $3, clock_timestamp())
		ON CONFLICT DO NOTHING`, p.c.tenant, bucket, burst); err != nil {
		return err
	}
	var tokens, elapsed float64
	if err := tx.QueryRow(ctx, `SELECT tokens, GREATEST(0, EXTRACT(EPOCH FROM clock_timestamp() - updated_at)) FROM connector_rate_buckets
		WHERE tenant_id = $1 AND bucket = $2 FOR UPDATE`, p.c.tenant, bucket).Scan(&tokens, &elapsed); err != nil {
		return err
	}
	tokens = min(burst, tokens+elapsed*rate)
	if tokens < 1 {
		return &rateLimited{wait: time.Duration((1 - tokens) / rate * float64(time.Second))}
	}
	_, err := tx.Exec(ctx, `UPDATE connector_rate_buckets SET tokens = $3, updated_at = clock_timestamp() WHERE tenant_id = $1 AND bucket = $2`,
		p.c.tenant, bucket, tokens-1)
	return err
}

// errCancelled: the step was cancelled (a losing parallel branch, a
// cancelled run), or its run ended, before its write could start. Nothing
// is sent. The task is dropped without an outcome, unless decide is
// waiting to hear from this attempt (plan.owes).
var errCancelled = errors.New("cancelled")

// ended reports whether a run's status is one it never leaves.
func ended(status string) bool {
	return status == "completed" || status == "failed" || status == "cancelled"
}

// notApplied is the outcome of an attempt that found no earlier attempt
// took effect and may not send: the step failed, and nothing is owed.
func notApplied(c claim, msg string) history.Event {
	return failed(c, history.KindNotApplied, msg, "fail")
}

type mode int

const (
	modeSend mode = iota
	modeReconcile
	modePark
	modeDone // an outcome is already recorded; just release the task
)

type plan struct {
	c        claim
	env      string
	sched    history.ScheduledPayload
	pins     map[string]string // connector versions the run started with
	stepType string
	schedAt  time.Time // when this attempt was scheduled
	class    effects.Class
	conn     *connector.Connector
	action   string
	spec     *effects.Spec
	field    string // input field (or header) that carries the key
	mode     mode
	group    int
	key      string
	keyIn    effects.KeyInput
	intentAt time.Time // when the EffectIntent in force was recorded (database clock)
	keyFirst time.Time // when this attempt group's key was first about to be sent
	step     *wd.Step
	taint    pii.Taint         // personal values in this run; outputs repeating them are sealed
	drift    []drift.Finding   // how a successful output departed from its schema
	scrub    []string          // secret values used by this attempt; never written to history
	secrets  map[string]string // secrets read by this attempt, by name
	creds    map[string]string // the connection's credentials, once read

	// settle: the step starts nothing new (it was cancelled, its run has
	// ended, or decide scheduled the attempt only to settle an earlier
	// one). The attempt finds out what earlier attempts did and no more.
	settle bool
	// owes: decide is waiting to hear from this attempt, because it
	// recorded an intent or was scheduled to settle. It is never dropped
	// without an outcome.
	owes bool
	// resend: the key in force was already sent by an earlier attempt.
	resend bool
}

// execute runs one claimed task: prepare (and record intent), call, record
// the outcome, decide inline.
func (w *Worker) execute(ctx context.Context, c claim) error {
	start := time.Now()
	ctx, span := telemetry.Tracer().Start(ctx, "step "+c.step, trace.WithAttributes(
		telemetry.TenantID.String(c.tenant.String()), telemetry.RunID.String(c.run.String()), telemetry.StepID.String(c.step)))
	defer span.End()
	target, outcome := "unknown", "error"
	defer func() {
		telemetry.Steps.WithLabelValues(w.Queue, target, outcome).Inc()
		telemetry.StepSeconds.WithLabelValues(w.Queue, target).Observe(time.Since(start).Seconds())
		span.SetAttributes(attribute.String("outcome", outcome))
	}()
	err := w.run(ctx, c, &target, &outcome)
	if err != nil {
		span.RecordError(err)
	}
	return err
}

// run is execute's body; it reports the step's target and outcome.
func (w *Worker) run(ctx context.Context, c claim, target, outcome *string) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stopBeat := w.heartbeat(ctx, c, cancel)
	defer stopBeat()

	p, err := w.prepare(ctx, c)
	if err != nil {
		if errors.Is(err, errFenced) {
			*outcome = "fenced"
			return nil
		}
		if rl := (*rateLimited)(nil); errors.As(err, &rl) {
			*outcome = "rate_limited"
			return w.postpone(ctx, p, time.Now().Add(rl.wait))
		}
		if errors.Is(err, errCancelled) {
			*outcome = "cancelled"
			return w.finish(ctx, p, stopped(p))
		}
		return err
	}
	*target = p.stepType
	if p.conn != nil {
		*target = p.conn.Ref()
	}
	*outcome = "abandoned"
	if p.mode == modeSend && p.class.IsWrite() && w.Hooks != nil && w.Hooks.AfterIntent != nil {
		if err := w.Hooks.AfterIntent(c.step, c.attempt); err != nil {
			return nil
		}
	}

	var result history.Event
	switch p.mode {
	case modeDone:
		*outcome = "already_recorded"
		return w.finish(ctx, p, nil)
	case modePark:
		result = failed(c, "unknown_outcome", "an earlier attempt may have reached the provider and the action cannot be safely retried", "park")
	case modeReconcile:
		result, err = w.reconcile(ctx, p)
		if errors.Is(err, errPostpone) {
			*outcome = "postponed"
			return w.postpone(ctx, p, p.intentAt.Add(w.CallTimeout))
		}
		if errors.Is(err, errAbandoned) || errors.Is(err, errFenced) {
			return nil
		}
		if errors.Is(err, errCancelled) {
			*outcome = "cancelled"
			return w.finish(ctx, p, stopped(p))
		}
		if err != nil {
			return err
		}
	}
	if p.mode == modeSend {
		result = w.send(ctx, p)
	}
	result = capOutput(p, result)
	if w.Hooks != nil && w.Hooks.AfterCall != nil {
		if err := w.Hooks.AfterCall(c.step, c.attempt); err != nil {
			return nil
		}
	}
	*outcome = "completed"
	var fp history.FailedPayload
	if result.Type == history.StepFailed {
		_ = json.Unmarshal(result.Payload, &fp)
		*outcome = "failed_" + fp.Error.Next
	}
	w.countCall(p, result, fp.Error)
	return w.finish(ctx, p, &result)
}

// countCall counts what a call to a service that comes with Taskiem came to
// (Connected services in the staff console). A business's own connector is
// its own affair, and a step that asked nobody says nothing.
func (w *Worker) countCall(p *plan, result history.Event, e history.Error) {
	if w.Calls == nil || p.conn == nil || len(p.conn.Manifest.Hosts()) == 0 || p.mode != modeSend && p.mode != modeReconcile {
		return
	}
	if _, ours := w.Registry.Get(p.conn.Ref()); !ours {
		return
	}
	res := stuckwatch.Answered
	if result.Type == history.StepFailed {
		switch e.Kind {
		case effects.KindRetryable.String(), effects.KindNotSent.String(), effects.KindUnknownOutcome.String():
			res = stuckwatch.Failed
		case effects.KindFatal.String():
			res = stuckwatch.Refused
		case effects.KindIndeterminate.String():
			// It answered, and does not know yet.
		default:
			return // a key of the business's own, and other things asked before
		}
	}
	w.Calls.Called(p.c.tenant, p.conn.Ref(), res, e.Message)
}

// stopped is what an attempt records when it was refused leave to send
// (errCancelled). Most record nothing: the step never started, and the
// task is dropped. An attempt decide is waiting to hear from had a write
// whose outcome is unknown and can no longer be found out by sending
// again, so it parks for an operator rather than be forgotten.
func stopped(p *plan) *history.Event {
	if !p.owes {
		return nil
	}
	raw, _ := json.Marshal(history.FailedPayload{Error: history.Error{Kind: "unknown_outcome", Next: "park", MaybeApplied: true,
		Message: "an earlier attempt may have reached the provider, and the step was stopped before it could be sent again to find out: check with the provider"}})
	return &history.Event{Type: history.StepFailed, StepID: p.c.step, Attempt: p.c.attempt, Payload: raw}
}

// observeRunStart reports how long the run waited for its first worker
// step: once per run, when the first step it ever scheduled is claimed for
// the first time, from the run's first event, both on the database clock.
func observeRunStart(hist []history.Event, c claim, now time.Time) {
	if c.attempt != 1 || len(hist) == 0 {
		return
	}
	for _, e := range hist {
		if e.Type != history.StepScheduled {
			continue
		}
		if e.StepID != c.step || e.Attempt != 1 {
			return
		}
		for _, later := range hist {
			// Claimed before (a crash, a lease that expired): counted then.
			if later.StepID == c.step && (later.Type == history.EffectIntent || later.Type == history.StepCompleted || later.Type == history.StepFailed) {
				return
			}
		}
		if d := now.Sub(hist[0].RecordedAt).Seconds(); d >= 0 {
			telemetry.RunStart.Observe(d)
		}
		return
	}
}

func failed(c claim, kind, msg, next string) history.Event {
	raw, _ := json.Marshal(history.FailedPayload{Error: history.Error{Kind: kind, Message: msg, Next: next}})
	return history.Event{Type: history.StepFailed, StepID: c.step, Attempt: c.attempt, Payload: raw}
}

// maxStepOutput bounds a step's output kept in its history (spec 4.9:
// 256 KB inline). A larger one would be copied into the decision cache and
// every replay of the run; until outputs over it move to object storage, a
// step that returns one fails. http steps refuse a response body over the
// same size in doHTTP (maxHTTPBody; a write's parks as maybe applied, as
// here), and container steps keep to their own limits.output_bytes.
const maxStepOutput = 256 << 10

// capOutput turns a completion whose output is over maxStepOutput into a
// failure that says so. A write has already happened, so it parks for an
// operator, who records it as completed with a smaller output, rather than
// failing in a way someone could take for "not paid".
func capOutput(p *plan, ev history.Event) history.Event {
	if ev.Type != history.StepCompleted || p.stepType == "http" || p.stepType == "container" {
		return ev
	}
	var cp struct {
		Output json.RawMessage `json:"output"`
	}
	if err := json.Unmarshal(ev.Payload, &cp); err != nil || len(cp.Output) <= maxStepOutput {
		return ev
	}
	return tooLarge(p, fmt.Sprintf("step output is %d KB, over the %d KB limit; return only the fields later steps need", (len(cp.Output)+1023)>>10, maxStepOutput>>10))
}

// tooLarge is the failure of a step whose output cannot be kept: a read
// fails, a write parks (capOutput).
func tooLarge(p *plan, msg string) history.Event {
	if !p.class.IsWrite() {
		return failed(p.c, "output_too_large", msg, "fail")
	}
	raw, _ := json.Marshal(history.FailedPayload{Error: history.Error{Kind: "output_too_large", Next: "park", MaybeApplied: true,
		Message: msg + ". The provider accepted the call: record the step as completed with the output later steps need"}})
	return history.Event{Type: history.StepFailed, StepID: p.c.step, Attempt: p.c.attempt, Payload: raw}
}

func completedEvent(c claim, out any, reconciled bool) history.Event {
	raw, _ := json.Marshal(history.CompletedPayload{Output: out, Reconciled: reconciled})
	return history.Event{Type: history.StepCompleted, StepID: c.step, Attempt: c.attempt, Payload: raw}
}

// prepare reads what the task needs and, for a write that will be sent,
// records EffectIntent under the fencing check, all before any external call.
func (w *Worker) prepare(ctx context.Context, c claim) (*plan, error) {
	p := &plan{c: c}
	err := db.InTenantTx(ctx, w.Store.Pool, []uuid.UUID{c.tenant}, func(tx pgx.Tx) error {
		var wfID uuid.UUID
		var version int
		var runSeed string // a fork's inherited seed (fork.go)
		var dbNow time.Time
		var digest []byte
		var status string
		if err := tx.QueryRow(ctx, `SELECT workflow_id, version, environment, COALESCE(idempotency_seed, ''), clock_timestamp(), expansion, status FROM runs WHERE id = $1`, c.run).Scan(&wfID, &version, &p.env, &runSeed, &dbNow, &digest, &status); err != nil {
			return err
		}
		def, err := w.Store.runDefinition(ctx, tx, wfID, version, digest)
		if err != nil {
			return err
		}
		// The run's personal values, read once as the run goes (runTaint),
		// and only this step's events opened: a task does not reopen the
		// whole history (a foreach would cost n squared).
		taint, err := w.Store.runTaint(ctx, tx, c.tenant, c.run)
		if err != nil {
			return err
		}
		raw, err := stepHistory(ctx, tx, c.run, c.step)
		if err != nil {
			return err
		}
		hist, taint, err := w.Store.openHistoryInto(ctx, tx, c.tenant, raw, taint)
		if err != nil {
			return err
		}
		p.taint = taint
		observeRunStart(hist, c, dbNow)
		found, cancelled, reissued := false, false, false
		var intents []history.IntentPayload
		var intentAttempts []int
		var intentTimes []time.Time
		outcomes := map[int]history.Error{}
		for _, e := range hist {
			if e.Type == history.RunStarted {
				var rs history.RunStartedPayload
				if err := json.Unmarshal(e.Payload, &rs); err != nil {
					return err
				}
				p.pins = rs.Connectors
			}
			if e.StepID != c.step {
				continue
			}
			switch e.Type {
			case history.StepScheduled:
				if e.Attempt == c.attempt {
					if err := json.Unmarshal(e.Payload, &p.sched); err != nil {
						return err
					}
					found = true
					p.schedAt = e.RecordedAt
				}
			case history.StepCompleted:
				p.mode = modeDone
			case history.StepCancelled:
				cancelled = true
			case history.StepFailed:
				var fp history.FailedPayload
				_ = json.Unmarshal(e.Payload, &fp)
				outcomes[e.Attempt] = fp.Error
				reissued = reissued || fp.Error.Reissue
				if e.Attempt == c.attempt {
					p.mode = modeDone
				}
			case history.EffectIntent:
				var ip history.IntentPayload
				if err := json.Unmarshal(e.Payload, &ip); err != nil {
					return err
				}
				intents = append(intents, ip)
				reissued = false // an operator's re-issue moves only the key sent after it
				intentAttempts = append(intentAttempts, e.Attempt)
				intentTimes = append(intentTimes, e.RecordedAt)
				p.owes = p.owes || e.Attempt == c.attempt
			}
		}
		if !found {
			return fmt.Errorf("no StepScheduled for %s attempt %d", c.step, c.attempt)
		}
		// A step that was cancelled, or whose run has ended (a cancel that
		// reverses nothing, a plan limit), starts nothing: a task a worker
		// held, or claims late, is dropped. Only an attempt decide is
		// waiting to hear from carries on, to settle what was sent.
		p.owes = p.owes || p.sched.Settle
		halted := cancelled || ended(status)
		p.settle = halted || p.sched.Settle
		if halted && !p.owes {
			p.mode = modeDone // nothing of this attempt reached a provider; never start it now
		}
		if p.mode == modeDone {
			return nil
		}
		_, id := history.SplitInstance(c.step)
		if s := def.Step(id); s != nil {
			p.stepType = s.Type
			p.step = s
		}
		// A step of a part of Taskiem the business turned off does not run
		// (docs/spec/business-areas.md): it fails, in plain words, before
		// anything is sent. A step that already recorded its intent may have
		// been sent: it carries on to its outcome (and is reconciled), never
		// failed here as if nothing had left.
		if area, ok := areas.ConnectorArea(p.sched.Connector); ok && len(intents) == 0 {
			on, err := areas.Enabled(ctx, tx, c.tenant, area)
			if err != nil {
				return err
			}
			if !on {
				p.mode = modeDone
				return w.recordFailure(ctx, tx, p, "fatal", areas.OffSentence(area))
			}
		}
		if err := w.resolveExecutor(ctx, p); err != nil {
			if errors.Is(err, errLookup) {
				return err // the database, not the step: try the task again
			}
			p.mode = modeDone
			return w.recordFailure(ctx, tx, p, "fatal", err.Error())
		}
		// What it asks is switched off for everyone
		// (docs/operator-console.md#emergency-switches): it waits until it
		// is on again, a day at most, and nothing is sent meanwhile. A
		// payment is not kept for later (decision 0085).
		off, err := w.switchedOff(ctx, p)
		if err != nil {
			return err
		}
		if off != nil && len(intents) == 0 {
			if pays := p.conn != nil && payouts.Sends(p.conn.Manifest, p.action); pays || dbNow.Sub(p.schedAt) > offWait {
				p.mode = modeDone
				return w.recordFailure(ctx, tx, p, "fatal", off.Error())
			}
			return &rateLimited{wait: heldRetry}
		}
		if !p.class.IsWrite() {
			return takeRate(ctx, tx, p)
		}
		// Payments out on hold (docs/operator-console.md#payouts-on-hold):
		// money nothing was sent for yet is not sent. A payment sent before
		// the hold, maybe, is only asked after; sending it again, which its
		// key makes the same payment, waits until the hold is off.
		held, err := w.payoutHeld(ctx, tx, p)
		if err != nil {
			return err
		}
		if held != nil && len(intents) == 0 {
			p.mode = modeDone
			return w.recordFailure(ctx, tx, p, "fatal", held.Error())
		}

		// Choose how to proceed from what earlier attempts left behind.
		seed := p.sched.Seed
		if seed == "" {
			seed = c.run.String()
			if runSeed != "" {
				seed = runSeed
			}
		}
		p.keyIn = effects.KeyInput{TenantID: c.tenant.String(), Seed: seed, StepID: p.sched.KeyStep}
		if len(intents) == 0 && runSeed != "" {
			// A step the parent attempted and failed for good starts a new
			// attempt group: a new key, not the parent's cached failure.
			if p.group, err = forkKeyGroup(ctx, tx, c.run, c.step); err != nil {
				return err
			}
		}
		if n := len(intents); n > 0 {
			last, lastAttempt := intents[n-1], intentAttempts[n-1]
			p.group = last.AttemptGroup
			if reissued {
				p.group++
			}
			p.intentAt = intentTimes[n-1]
			var next effects.Next
			if prev, ok := outcomes[lastAttempt]; ok && lastAttempt != c.attempt {
				next = effects.AfterError(p.class, kindOf(prev.Kind))
			} else {
				next = effects.OnOpenIntent(p.class) // the attempt that wrote it never reported back
			}
			switch next {
			case effects.Reconcile:
				p.mode = modeReconcile
			case effects.Park:
				p.mode = modePark
			}
		}
		p.keyIn.AttemptGroup = p.group
		for i, ip := range intents {
			if ip.AttemptGroup == p.group && (p.keyFirst.IsZero() || intentTimes[i].Before(p.keyFirst)) {
				p.keyFirst = intentTimes[i]
			}
		}
		p.resend = !p.keyFirst.IsZero()
		if p.keyFirst.IsZero() {
			p.keyFirst = time.Now()
		}
		if p.key, err = p.spec.Key(p.keyIn); err != nil {
			return err
		}
		if p.settle {
			// The attempt only settles what was sent under the key in force.
			// Was any send of it left open, or did one fail in a way that may
			// have taken effect? If not there is nothing to find out, and
			// nothing new is sent: the step failed. If so the class decides
			// as usual (reconcile, park, or the same key again), except that
			// a reconcile that finds nothing is the end of it (reconcile).
			exposed := false
			for i, ip := range intents {
				if ip.AttemptGroup != p.group {
					continue
				}
				prev, reported := outcomes[intentAttempts[i]]
				if !reported || prev.MaybeApplied || p.class.MayHaveApplied(kindOf(prev.Kind)) {
					exposed = true
				}
			}
			if !exposed {
				p.mode = modeDone
				return w.recordFailure(ctx, tx, p, history.KindNotApplied, "no attempt reached the provider under the key in force, and the step is not sent again: it was stopped")
			}
		}
		if off != nil && p.mode != modePark {
			return &rateLimited{wait: heldRetry} // to ask after it, too, is a call
		}
		if p.mode != modeSend {
			return nil
		}
		if held != nil {
			return &rateLimited{wait: heldRetry}
		}
		// A token before the intent: a write that must wait is not open.
		if err := takeRate(ctx, tx, p); err != nil {
			return err
		}
		return w.recordIntent(ctx, tx, p)
	})
	return p, err
}

func kindOf(k string) effects.ErrorKind {
	switch k {
	case "retryable":
		return effects.KindRetryable
	case "fatal":
		return effects.KindFatal
	case "not_sent":
		return effects.KindNotSent
	case "indeterminate":
		return effects.KindIndeterminate
	case KindKeyRestored:
		return effects.KindNotSent // parked before anything was sent
	}
	return effects.KindUnknownOutcome
}

// errLookup is a failure to load a tenant's connectors.
var errLookup = errors.New("connector lookup")

// defaultHTTPKey is how an http step's idempotency key is encoded.
var defaultHTTPKey = effects.Spec{Encoding: effects.Base32Lower, Length: 32, Prefix: "tsk_"}

func (w *Worker) resolveExecutor(ctx context.Context, p *plan) error {
	switch {
	case p.sched.Connector != "":
		if w.Registry == nil {
			return fmt.Errorf("no connector registry")
		}
		// The version the run started with (spec 6.4), not the newest.
		conn, repinned, err := w.Registry.Pinned(ctx, p.c.tenant.String(), p.sched.Connector, p.pins[p.sched.Connector])
		if err != nil {
			return fmt.Errorf("%w: %w", errLookup, err)
		}
		if conn == nil {
			return fmt.Errorf("connector %s is not installed", p.sched.Connector)
		}
		if repinned && w.Logger != nil {
			w.Logger.Warn("the connector version the run started with is not available; using the newest", "run", p.c.run, "connector", p.sched.Connector,
				"pinned", p.pins[p.sched.Connector], "using", conn.Manifest.Version)
		}
		spec, ok := conn.Manifest.Actions[p.sched.Action]
		if !ok {
			return fmt.Errorf("connector %s has no action %q", p.sched.Connector, p.sched.Action)
		}
		p.conn, p.action, p.class = conn, p.sched.Action, spec.Class
		if spec.Idempotency != nil {
			p.spec, p.field = spec.Idempotency, spec.Idempotency.Field
		} else {
			p.spec = &defaultHTTPKey
		}
	case p.stepType == "code":
		// Code has no external effects of its own: host.fetch goes through
		// the egress guard and refuses every method but GET and HEAD, so a
		// re-run after a crash cannot repeat a write. A read for retries.
		p.class = effects.Read
	case p.stepType == "ai":
		// Asking a model changes nothing: a read, retried freely.
		p.class = effects.Read
	case p.stepType == "container":
		// A container step is an unsafe_write unless it declares a class:
		// what an arbitrary program did cannot be assumed undone.
		if p.step == nil || p.step.Container == nil {
			return fmt.Errorf("container step has no config")
		}
		c, err := effects.ParseClass(p.step.Container.ContainerClass())
		if err != nil {
			return err
		}
		p.class, p.spec = c, &defaultHTTPKey
	case p.stepType == "http":
		in, _ := p.sched.Input.(map[string]any)
		method, _ := in["method"].(string)
		cls, _ := in["class"].(string)
		if cls == "" {
			if method != "GET" && method != "HEAD" {
				return fmt.Errorf("http %s step has no action class", method)
			}
			cls = "read"
		}
		c, err := effects.ParseClass(cls)
		if err != nil {
			return err
		}
		p.class, p.spec = c, &defaultHTTPKey
		if h, _ := in["idempotency_header"].(string); h != "" {
			p.field = "header:" + h
		}
	default:
		return fmt.Errorf("step type %q has no executor in this engine version", p.stepType)
	}
	return nil
}

// heldRetry is how often a payment that may have been sent already, and
// would be sent again, looks whether the hold on payments out is off.
const heldRetry = time.Minute

// offWait is how long a step waits for what staff switched off, before it
// fails: what it is about has passed by then.
const offWait = 24 * time.Hour

// switchedOff is that the step's service, or AI for one that asks a model,
// is switched off for everyone; nil when it is on.
func (w *Worker) switchedOff(ctx context.Context, p *plan) (*switches.OffError, error) {
	var s switches.Switch
	switch {
	case p.conn != nil:
		s = switches.Switch{What: switches.Connector, Name: p.conn.Manifest.ID}
	case p.stepType == "ai":
		s = switches.Switch{What: switches.AI}
	default:
		return nil, nil
	}
	err := w.Switches.Check(ctx, s)
	off := (*switches.OffError)(nil)
	if errors.As(err, &off) {
		if p.conn != nil {
			off.Label = p.conn.Manifest.Name
		}
		return off, nil
	}
	return nil, err
}

// payoutHeld is the hold that stops what the step sends, nil when nothing
// does or it sends no money.
func (w *Worker) payoutHeld(ctx context.Context, tx pgx.Tx, p *plan) (*payouts.Held, error) {
	if p.conn == nil || !payouts.Sends(p.conn.Manifest, p.action) {
		return nil, nil
	}
	held, err := payouts.Check(ctx, tx, p.c.tenant, walletStep(p.sched.Connector, p.sched.Connection))
	if held != nil || err != nil || !w.Accounts.Ready() {
		return held, err
	}
	to, err := payouts.To(p.sched.Input, func(v any) (any, error) {
		if !pii.IsEnvelope(v) || w.Store.PII == nil {
			return v, nil
		}
		return w.Store.PII.OpenTx(ctx, tx, p.c.tenant, v.(map[string]any))
	})
	if err != nil {
		return nil, err
	}
	return w.Accounts.Check(ctx, tx, to)
}

// walletStep is that a step acts on a Taskiem wallet: iswallet on Taskiem's
// own client. A step that names no connection may.
func walletStep(ref, connection string) bool {
	return strings.HasPrefix(ref, "iswallet@") && (connection == "" || connection == secrets.PlatformName)
}

func (w *Worker) fence(ctx context.Context, tx pgx.Tx, c claim) error {
	var ok bool
	if err := tx.QueryRow(ctx, `SELECT taskiem_task_heartbeat($1, $2, $3, $4::interval)`, c.task, w.ID, c.epoch, w.Lease.String()).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return errFenced
	}
	return nil
}

func (w *Worker) recordIntent(ctx context.Context, tx pgx.Tx, p *plan) error {
	if err := w.fence(ctx, tx, p.c); err != nil {
		return err
	}
	// Under the run lock, so a cancellation decided since prepare read the
	// history, or the end of the run, cannot slip in between the check and
	// the intent.
	run, err := lockRun(ctx, tx, p.c.run)
	if err != nil {
		return err
	}
	// Once a run has ended nothing is sent for it: nothing would reverse
	// what the send did.
	if ended(run.status) {
		return errCancelled
	}
	var cancelled bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM run_events WHERE run_id = $1 AND step_id = $2 AND type = $3)`,
		p.c.run, p.c.step, history.StepCancelled).Scan(&cancelled); err != nil {
		return err
	}
	// A cancelled step sends nothing new. The attempt decide is waiting for
	// may send again under a key already sent, which is how an idempotent
	// write's outcome is found out (contract: action-classes.md); what it
	// completes, the run then reverses.
	if cancelled && (!p.owes || !p.resend) {
		return errCancelled
	}
	digest := sha256.New()
	_ = json.NewEncoder(digest).Encode(p.sched.Input)
	payload := history.IntentPayload{Key: p.key, Seed: p.keyIn.Seed, KeyStep: p.keyIn.StepID, AttemptGroup: p.group,
		Class: string(p.class), Digest: hex.EncodeToString(digest.Sum(nil))}
	if _, err := appendEvent(ctx, tx, p.c.run, history.StepStarted, p.c.step, p.c.attempt, map[string]any{"worker": w.ID}, history.OriginWorker); err != nil {
		return err
	}
	if _, err := appendEvent(ctx, tx, p.c.run, history.EffectIntent, p.c.step, p.c.attempt, payload, history.OriginWorker); err != nil {
		return err
	}
	return tx.QueryRow(ctx, `SELECT now()`).Scan(&p.intentAt) // equals the intent's recorded_at
}

func (w *Worker) recordFailure(ctx context.Context, tx pgx.Tx, p *plan, kind, msg string) error {
	ok, err := w.finishTask(ctx, tx, p.c)
	if err != nil || !ok {
		return err
	}
	if _, err := appendEvent(ctx, tx, p.c.run, history.StepFailed, p.c.step, p.c.attempt,
		history.FailedPayload{Error: history.Error{Kind: kind, Message: msg, Next: "fail"}}, history.OriginWorker); err != nil {
		return err
	}
	return w.Store.decideInline(ctx, tx, RunRef{ID: p.c.run, TenantID: p.c.tenant})
}

func (w *Worker) finishTask(ctx context.Context, tx pgx.Tx, c claim) (bool, error) {
	var ok bool
	err := tx.QueryRow(ctx, `SELECT taskiem_task_finish($1, $2, $3)`, c.task, w.ID, c.epoch).Scan(&ok)
	return ok, err
}

// recordDrift notes how an output departed from its declared schema. The
// step still completes: the output is what the provider said.
func (w *Worker) recordDrift(ctx context.Context, tx pgx.Tx, p *plan) error {
	for _, f := range p.drift {
		var first bool
		err := tx.QueryRow(ctx, `INSERT INTO connector_drift (tenant_id, connector, version, action, path, kind, expected, observed, last_run_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (tenant_id, connector, version, action, path, kind) DO UPDATE
			SET observed = EXCLUDED.observed, last_seen = now(), occurrences = connector_drift.occurrences + 1, last_run_id = EXCLUDED.last_run_id
			RETURNING occurrences = 1`, p.c.tenant, p.conn.Ref(), p.conn.Manifest.Version, p.action, f.Path, f.Kind, f.Expected, f.Observed, p.c.run).Scan(&first)
		if err != nil {
			return err
		}
		telemetry.ConnectorDrift.WithLabelValues(p.conn.Ref(), p.action, f.Kind).Inc()
		if first && w.Logger != nil {
			w.Logger.Warn("connector output departs from its schema", "connector", p.conn.Ref(), "version", p.conn.Manifest.Version,
				"action", p.action, "path", f.Path, "kind", f.Kind, "expected", f.Expected, "observed", f.Observed, "tenant", p.c.tenant)
		}
	}
	return nil
}

// postpone releases the task back to the queue, available at a later time,
// without recording an outcome.
func (w *Worker) postpone(ctx context.Context, p *plan, at time.Time) error {
	// Fenced: repeating it after an unknown COMMIT changes nothing.
	return db.InTenantTxRetry(ctx, w.Store.Pool, []uuid.UUID{p.c.tenant}, true, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE tasks SET lease_owner = NULL, lease_until = NULL, available_at = $4
			WHERE id = $1 AND lease_owner = $2 AND lease_epoch = $3`, p.c.task, w.ID, p.c.epoch, at)
		return err
	})
}

// finish releases the task and records the outcome, if any, under the fence.
//
// It rides out a database failover (decision 0024): the outcome of a call
// already made is kept and recorded once the new primary answers, as long
// as the lease still holds. Repeating it after an unknown COMMIT is safe:
// a committed finish released the task, so the repeat is fenced out.
func (w *Worker) finish(ctx context.Context, p *plan, outcome *history.Event) error {
	err := w.record(ctx, p, outcome)
	if err == nil || outcome == nil || !refused(err) {
		return err
	}
	// The database refused the outcome itself, and would refuse it again
	// however often the task were delivered. An output too large for the
	// history is said so at once, as capOutput says it.
	if outcome.Type == history.StepCompleted && payloadTooLarge(err) {
		ev := tooLarge(p, fmt.Sprintf("step output is too large to keep (over %d MB as stored); return only the fields later steps need", maxStoredPayload>>20))
		if w.record(ctx, p, &ev) == nil {
			return nil
		}
	}
	// Anything else is counted on the task. The lease expires and the task
	// comes back; at the last try the step is settled with a failure that
	// can be recorded, so the task is not delivered for ever: a read fails,
	// and a write, which may have been applied, parks for an operator.
	n, cerr := w.countUnrecorded(ctx, p.c)
	if cerr != nil || n < maxUnrecorded {
		return err
	}
	ev := unrecordable(p, err)
	if rerr := w.record(ctx, p, &ev); rerr != nil {
		return errors.Join(err, rerr)
	}
	w.Logger.Error("a step's outcome could not be recorded; the step was settled with a failure instead", "run", p.c.run, "step", p.c.step,
		"attempt", p.c.attempt, "deliveries", n, "err", err)
	return nil
}

// maxUnrecorded is how many deliveries of a task may fail to record its
// outcome before the step is settled with a failure (tasks.unrecorded).
const maxUnrecorded = 3

// maxStoredPayload is what run_events.payload takes, as stored (migration
// 00438): room for a container step's 1 MB and for what storing adds.
const maxStoredPayload = 4 << 20

// refused reports whether err is the database refusing the data it was
// given (a value it cannot store, a constraint, a size limit) rather than
// being away or busy: the same data would be refused again.
func refused(err error) bool {
	var pe *pgconn.PgError
	if !errors.As(err, &pe) || len(pe.Code) != 5 {
		return false
	}
	switch pe.Code[:2] {
	case "22", "23", "54": // data exception, integrity constraint violation, program limit exceeded
		return true
	}
	return false
}

// payloadTooLarge reports whether err is the history refusing a payload
// for its size.
func payloadTooLarge(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && ((pe.Code == "23514" && pe.ConstraintName == "run_events_payload_check") || pe.Code == "54000")
}

// countUnrecorded notes on the task that a delivery could not record its
// outcome, and returns how many have not. Fenced: 0 once the lease is lost.
func (w *Worker) countUnrecorded(ctx context.Context, c claim) (int, error) {
	n := 0
	err := db.InTenantTxRetry(ctx, w.Store.Pool, []uuid.UUID{c.tenant}, false, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `UPDATE tasks SET unrecorded = unrecorded + 1 WHERE id = $1 AND lease_owner = $2 AND lease_epoch = $3 RETURNING unrecorded`,
			c.task, w.ID, c.epoch).Scan(&n)
		if errors.Is(err, pgx.ErrNoRows) {
			n, err = 0, nil
		}
		return err
	})
	return n, err
}

// unrecordable is the failure recorded for a step whose own outcome the
// database refused maxUnrecorded times. It carries nothing of that
// outcome but the database's short reason.
func unrecordable(p *plan, cause error) history.Event {
	why := cause.Error()
	var pe *pgconn.PgError
	if errors.As(cause, &pe) {
		why = pe.Message + " (" + pe.Code + ")"
	}
	if len(why) > 300 {
		why = why[:300]
	}
	msg := fmt.Sprintf("the step ran, but its outcome could not be recorded after %d tries: %s", maxUnrecorded, strings.ToValidUTF8(why, ""))
	if !p.class.IsWrite() {
		return failed(p.c, KindUnrecordable, msg, "fail")
	}
	raw, _ := json.Marshal(history.FailedPayload{Error: history.Error{Kind: KindUnrecordable, Next: "park", MaybeApplied: true,
		Message: msg + ". The write may have been applied: check with the provider"}})
	return history.Event{Type: history.StepFailed, StepID: p.c.step, Attempt: p.c.attempt, Payload: raw}
}

// KindUnrecordable is the error kind of a step settled because its own
// outcome could not be recorded.
const KindUnrecordable = "unrecordable"

// record is finish's transaction.
func (w *Worker) record(ctx context.Context, p *plan, outcome *history.Event) error {
	return db.InTenantTxRetry(ctx, w.Store.Pool, []uuid.UUID{p.c.tenant}, true, func(tx pgx.Tx) error {
		ok, err := w.finishTask(ctx, tx, p.c)
		if err != nil {
			return err
		}
		if !ok {
			return nil // fenced out: the task belongs to someone else now
		}
		if outcome == nil {
			return nil
		}
		return w.recordOutcome(ctx, tx, p, outcome)
	})
}

// recordOutcome appends how a step's attempt ended to the run and does
// all that follows from it (a payout's money log entry, the wallet paid,
// the accounts paid, the next decision), in the caller's transaction.
func (w *Worker) recordOutcome(ctx context.Context, tx pgx.Tx, p *plan, outcome *history.Event) error {
	// A copy: record's transaction can run more than once (a failover), and
	// each pass must start from what the call returned, not from what
	// the pass before made of it.
	ev := *outcome
	result := &ev
	// The history cannot hold a NUL character (jsonb refuses it): one
	// in what a provider or a script returned is replaced.
	raw, err := dropNUL(result.Payload)
	if err != nil {
		return err
	}
	result.Payload = raw
	if len(p.scrub) > 0 {
		// A provider error or a script may repeat a secret (an API key in
		// a URL, a token echoed back): it is replaced before it is written.
		raw, err := scrubSecrets(result.Payload, p.scrub)
		if err != nil {
			return err
		}
		result.Payload = raw
	}
	if len(p.drift) > 0 && result.Type == history.StepCompleted {
		if err := w.recordDrift(ctx, tx, p); err != nil {
			return err
		}
	}
	proj := result.Type == history.StepCompleted && projected(p)
	*result = project(p, *result)
	// The payout told first: a payment it pays then knows its payout,
	// so the money log's entry for it says what it was for.
	if err := w.tellPayoutSent(ctx, tx, p, *result); err != nil {
		return err
	}
	if err := w.recordPayout(ctx, tx, p, *result); err != nil {
		return err
	}
	if err := w.keepWalletTransfer(ctx, tx, p, *result); err != nil {
		return err
	}
	if err := w.rememberPaidAccounts(ctx, tx, p, *result); err != nil {
		return err
	}
	var payload any = result.Payload
	if w.Store.PII != nil {
		// Personal data in what the provider returned is sealed before it
		// is written: values seen earlier in the run, and values the
		// detectors recognise (spec 9.3). Free text is masked.
		v, err := expr.DecodeJSON(result.Payload)
		if err != nil {
			return err
		}
		redactText(v, p.taint)
		var paths []pii.Path
		switch {
		case result.Type == history.StepCompleted && proj:
			paths = capabilityOutputPaths(p)
		case result.Type == history.StepCompleted:
			paths = outputPIIPaths(p.conn, p.action) // what the manifest declares personal
			// A data table's rows: only its personal columns
			// (datatables.StepRows), by its definition now.
			if v, paths, err = sealTableRows(ctx, w.Store.PII, tx, p.c.tenant, v, tableRows(p.sched, p.env, true), paths, p.taint); err != nil {
				return err
			}
		}
		if v, err = pii.Seal(ctx, w.Store.PII, tx, p.c.tenant, v, paths, p.taint); err != nil {
			return err
		}
		if payload, err = pii.SealDetected(ctx, w.Store.PII, tx, p.c.tenant, v, p.taint); err != nil {
			return err
		}
	}
	if _, err := appendEvent(ctx, tx, p.c.run, result.Type, result.StepID, result.Attempt, payload, history.OriginWorker); err != nil {
		return err
	}
	if result.Type == history.StepFailed {
		var fp history.FailedPayload
		_ = json.Unmarshal(result.Payload, &fp)
		if fp.Error.Next == "park" {
			tag, err := tx.Exec(ctx, `UPDATE runs SET status = 'needs_reconciliation' WHERE id = $1 AND status NOT IN ('completed', 'failed', 'cancelled')`, p.c.run)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 1 {
				if err := QueueOutcome(ctx, tx, p.c.run, "needs_reconciliation"); err != nil {
					return err
				}
			}
		}
		if fp.Error.Kind == KindKeyUnavailable {
			mode := "send"
			if p.mode == modeReconcile {
				mode = "reconcile"
			}
			if _, err := tx.Exec(ctx, `INSERT INTO key_parked_steps (tenant_id, run_id, step_id, attempt, mode) VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT DO NOTHING`, p.c.tenant, p.c.run, p.c.step, p.c.attempt, mode); err != nil {
				return err
			}
		}
	}
	return w.Store.decideInline(ctx, tx, RunRef{ID: p.c.run, TenantID: p.c.tenant})
}

// reconcile asks the provider whether an earlier attempt's effect happened.
func (w *Worker) reconcile(ctx context.Context, p *plan) (history.Event, error) {
	if p.conn == nil {
		// An http step has no reconcile action, whatever class it declares
		// (publishing refuses reconcilable_write on one; older versions
		// may have it): a person checks with the partner and resolves it.
		return failed(p.c, "unknown_outcome", "no reconcile action", "park"), nil
	}
	spec := p.conn.Manifest.Actions[p.action]
	action := p.conn.Actions[spec.Reconcile]
	if action == nil {
		return failed(p.c, "unknown_outcome", "no reconcile action", "park"), nil
	}
	if time.Now().Before(p.intentAt.Add(w.CallTimeout)) {
		// The attempt that wrote the intent may still be talking to the
		// provider; "not found" now would not be trustworthy. Requeue the
		// task for after the deadline without spending a retry.
		return history.Event{}, errPostpone
	}
	input, err := w.reconcileInput(ctx, p, p.key)
	if err != nil {
		return w.secretFailure(p, err), nil
	}
	creds, err := w.credentials(ctx, p)
	if err != nil {
		return w.secretFailure(p, err), nil
	}
	rctx, cancel := context.WithTimeout(ctx, w.CallTimeout)
	defer cancel()
	hc, err := w.client(ctx, p, w.CallTimeout)
	if ev, ok := keyParked(p, err); ok {
		return ev, nil
	}
	if err != nil {
		return history.Event{}, err
	}
	resp, err := action.Execute(rctx, connector.Request{Input: input, Credentials: creds, IdempotencyKey: p.key, Reconciling: true, Attempt: p.c.attempt, Secrets: p.scrub, Logger: w.stepLogger(p), HTTP: hc, Rotate: w.rotate(p)})
	switch {
	case err == nil:
		return completedEvent(p.c, resp.Output, true), nil
	case errors.Is(err, connector.ErrNotFound):
		const gone = "the provider has no record of it, and it is not sent again: the step was stopped"
		if p.settle {
			return notApplied(p.c, gone), nil
		}
		// Safe to send again, under a new key (contract: idempotency.md).
		p.group++
		p.keyIn.AttemptGroup = p.group
		p.keyFirst, p.resend = time.Now(), false // a new key
		if p.key, err = p.spec.Key(p.keyIn); err != nil {
			return history.Event{}, err
		}
		// Retried only when it certainly did not commit: a second
		// EffectIntent must never be appended.
		var held *payouts.Held
		err := db.InTenantTxRetry(ctx, w.Store.Pool, []uuid.UUID{p.c.tenant}, false, func(tx pgx.Tx) (err error) {
			if held, err = w.payoutHeld(ctx, tx, p); err != nil || held != nil {
				return err
			}
			return w.recordIntent(ctx, tx, p)
		})
		if held != nil && err == nil {
			return notApplied(p.c, held.Error()), nil
		}
		if errors.Is(err, errCancelled) && p.owes {
			// Stopped while it was asking: the answer still stands.
			return notApplied(p.c, gone), nil
		}
		if err != nil {
			return history.Event{}, err
		}
		if w.Hooks != nil && w.Hooks.AfterIntent != nil {
			if err := w.Hooks.AfterIntent(p.c.step, p.c.attempt); err != nil {
				return history.Event{}, errAbandoned
			}
		}
		p.mode = modeSend
		return history.Event{}, nil
	case effects.Classify(err) == effects.KindRetryable || effects.Classify(err) == effects.KindNotSent:
		return failed(p.c, "retryable", "reconcile: "+err.Error(), "reconcile"), nil
	}
	return failed(p.c, "unknown_outcome", "reconcile: "+err.Error(), "park"), nil
}

// stepLogger is the logger a connector action is handed: the worker's,
// with the step's secret values (the connection's secret fields, the
// secrets its input used) taken out of every message and attribute. A
// step's result is scrubbed of them before it is recorded; what a
// connector logs goes to the platform's log and must be too.
func (w *Worker) stepLogger(p *plan) *slog.Logger {
	if w.Logger == nil {
		return nil
	}
	return slog.New(&scrubHandler{inner: w.Logger.Handler(), secrets: func() []string { return p.scrub }})
}

// scrubHandler replaces secret values in a record's message and
// attributes before passing it on.
type scrubHandler struct {
	inner   slog.Handler
	secrets func() []string
}

func (h *scrubHandler) Enabled(ctx context.Context, l slog.Level) bool {
	return h.inner.Enabled(ctx, l)
}

func (h *scrubHandler) Handle(ctx context.Context, r slog.Record) error {
	secrets := h.secrets()
	out := slog.NewRecord(r.Time, r.Level, scrubText(r.Message, secrets), r.PC)
	r.Attrs(func(a slog.Attr) bool {
		out.AddAttrs(scrubAttr(a, secrets))
		return true
	})
	return h.inner.Handle(ctx, out)
}

func (h *scrubHandler) WithAttrs(as []slog.Attr) slog.Handler {
	secrets := h.secrets()
	clean := make([]slog.Attr, len(as))
	for i, a := range as {
		clean[i] = scrubAttr(a, secrets)
	}
	return &scrubHandler{inner: h.inner.WithAttrs(clean), secrets: h.secrets}
}

func (h *scrubHandler) WithGroup(name string) slog.Handler {
	return &scrubHandler{inner: h.inner.WithGroup(name), secrets: h.secrets}
}

// scrubAttr is a with the secret values taken out of its value: a group's
// members each, anything else as the text it would be logged as.
func scrubAttr(a slog.Attr, secrets []string) slog.Attr {
	v := a.Value.Resolve()
	switch v.Kind() {
	case slog.KindGroup:
		g := v.Group()
		clean := make([]slog.Attr, len(g))
		for i, m := range g {
			clean[i] = scrubAttr(m, secrets)
		}
		return slog.Attr{Key: a.Key, Value: slog.GroupValue(clean...)}
	case slog.KindBool, slog.KindDuration, slog.KindFloat64, slog.KindInt64, slog.KindTime, slog.KindUint64:
		return slog.Attr{Key: a.Key, Value: v}
	}
	s := v.String()
	if err, ok := v.Any().(error); ok && err != nil {
		s = err.Error()
	}
	if clean := scrubText(s, secrets); clean != s {
		return slog.String(a.Key, clean)
	}
	return slog.Attr{Key: a.Key, Value: v}
}

// reconcileInput is what a reconcile action is given (contract:
// action-classes.md, "Reconcile results"). Where the action puts the
// engine's key in its body (idempotency.field), that field with the key:
// the provider is asked for the record under it. Where it does not (no
// idempotency block, or a header), the key names nothing the provider
// can be asked for, so the reconcile is given the step's own input (the
// payment a refund was for), with the key as "reference" unless the
// input has a reference of its own, and in Request.IdempotencyKey.
func (w *Worker) reconcileInput(ctx context.Context, p *plan, key string) (map[string]any, error) {
	if p.field != "" && !strings.HasPrefix(p.field, "header:") {
		return map[string]any{p.field: key}, nil
	}
	in, err := w.resolveSecrets(ctx, p)
	if err != nil {
		return nil, err
	}
	input := map[string]any{}
	if m, ok := in.(map[string]any); ok {
		maps.Copy(input, m)
	}
	if _, has := input["reference"]; !has {
		input["reference"] = key
	}
	return input, nil
}

// send performs the effect and classifies the result.
func (w *Worker) send(ctx context.Context, p *plan) history.Event {
	in, err := w.resolveSecrets(ctx, p)
	if err != nil {
		return w.secretFailure(p, err)
	}
	if p.stepType == "code" {
		w.scrubCodeSecrets(ctx, p)
		// The sandbox enforces the step's own time limit.
		res, err := w.runCode(ctx, p, in)
		if err != nil {
			return w.classify(p, err)
		}
		raw, _ := json.Marshal(history.CompletedPayload{Output: res.Output, Logs: res.Logs})
		return history.Event{Type: history.StepCompleted, StepID: p.c.step, Attempt: p.c.attempt, Payload: raw}
	}
	if p.stepType == "container" {
		// The runner enforces the step's own time limit, however long; the
		// heartbeat keeps the lease meanwhile.
		return w.containerEvent(ctx, p, in)
	}
	if p.stepType == "ai" {
		// Its own timeout per call; the heartbeat keeps the lease.
		return w.aiEvent(ctx, p, in)
	}
	deadline := time.Now().Add(w.CallTimeout)
	if p.class.IsWrite() {
		deadline = p.intentAt.Add(w.CallTimeout)
		if !time.Now().Before(deadline) {
			return w.classify(p, fmt.Errorf("call deadline passed before sending: %w", effects.ErrNotSent))
		}
	}
	ctx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	var out any
	switch {
	case p.conn != nil:
		input, _ := in.(map[string]any)
		if input == nil {
			input = map[string]any{}
		}
		if p.class.IsWrite() && p.field != "" && !strings.HasPrefix(p.field, "header:") {
			input[p.field] = p.key
		}
		creds, err := w.credentials(ctx, p)
		if err != nil {
			return w.secretFailure(p, err)
		}
		hc, err := w.client(ctx, p, w.CallTimeout)
		if err != nil {
			return w.secretFailure(p, err)
		}
		dial, err := w.dialer(ctx, p, creds)
		if err != nil {
			return w.secretFailure(p, err)
		}
		if ev, refused := w.guardKept(ctx, p, creds, input); refused {
			return ev
		}
		var resp connector.Response
		actx := connector.WithCaller(ctx, connector.Caller{Tenant: p.c.tenant, Run: p.c.run, Step: p.c.step, Environment: p.env})
		resp, err = p.conn.Actions[p.action].Execute(actx, connector.Request{Input: input, Credentials: creds, IdempotencyKey: p.key, KeyFirstSent: p.keyFirst, Attempt: p.c.attempt, Secrets: p.scrub, Logger: w.stepLogger(p), HTTP: hc, Dial: dial, Rotate: w.rotate(p)})
		if err != nil {
			w.expireRejected(ctx, p, err)
			return w.classify(p, err)
		}
		out = resp.Output
		p.drift = drift.Check(p.conn.Manifest, p.action, out)
		if p.conn.Manifest.ID == datatables.Connector {
			// An open page over the table is told (pages §9); a failure
			// here only leaves it to be pulled to refresh.
			if err := datatables.MarkStepRowsChanged(ctx, w.Store.Pool, p.c.tenant, p.action, input); err != nil {
				w.stepLogger(p).Warn("marking the table's rows changed", "err", err)
			}
		}
	default:
		out, err = w.doHTTP(ctx, p, in)
		if err != nil {
			return w.classify(p, err)
		}
	}
	return completedEvent(p.c, out, false)
}

// guardKept refuses a xenibase@1 step that would change the rows of a
// table Taskiem keeps (datatables.GuardStep), before anything is sent:
// the step fails for good, saying why. Checked here, with the input
// resolved, rather than when the definition is published, so a table
// named by an expression, or kept after the workflow was published, is
// refused too; the editor's checks warn about a table named outright.
func (w *Worker) guardKept(ctx context.Context, p *plan, creds map[string]string, input map[string]any) (history.Event, bool) {
	if p.conn.Manifest.ID != datatables.Connector || !datatables.WritesRows(p.action) {
		return history.Event{}, false
	}
	var refusal error
	err := db.InTenantTx(ctx, w.Store.Pool, []uuid.UUID{p.c.tenant}, func(tx pgx.Tx) error {
		refusal = datatables.GuardStep(ctx, tx, p.c.tenant, p.sched.Connection, p.env, creds, p.action, input)
		if errors.Is(refusal, datatables.ErrKept) {
			return nil
		}
		return refusal
	})
	if err != nil {
		return w.classify(p, fmt.Errorf("checking for kept tables: %w: %w", err, effects.ErrNotSent)), true
	}
	if refusal != nil {
		return failed(p.c, "fatal", refusal.Error(), "fail"), true
	}
	return history.Event{}, false
}

// KindKeyUnavailable is the failure kind of a step parked because the
// tenant's key could not be unwrapped (decision 0019, docs/byok.md). The
// key job resumes it once the key works: as KindKeyRestored (nothing was
// sent: retry) or KindKeyRestoredReconcile (an earlier attempt may have
// been: reconcile first). Neither spends the step's retry budget.
const (
	KindKeyUnavailable       = history.KindKeyUnavailable
	KindKeyRestored          = history.KindKeyRestored
	KindKeyRestoredReconcile = history.KindKeyRestoredReconcile
)

// keyParked is the failure for a step that could not get its tenant key:
// it parks rather than failing the run, and nothing is lost.
func keyParked(p *plan, err error) (history.Event, bool) {
	if err == nil || !errors.Is(err, secrets.ErrKeyUnavailable) {
		return history.Event{}, false
	}
	return failed(p.c, KindKeyUnavailable, "the tenant's encryption key is unavailable (a customer key revoked, disabled or unreachable, or the KMS down); "+
		"the step waits and resumes when it works again: "+err.Error(), "park"), true
}

// secretFailure is the failure for a step whose secrets or credentials
// could not be read before anything was sent.
func (w *Worker) secretFailure(p *plan, err error) history.Event {
	if ev, ok := keyParked(p, err); ok {
		return ev
	}
	return failed(p.c, "fatal", err.Error(), "fail")
}

func (w *Worker) classify(p *plan, err error) history.Event {
	if ev, ok := keyParked(p, err); ok {
		return ev // code and container steps read their secrets before running
	}
	kind := effects.Classify(err)
	next := map[effects.Next]string{effects.Retry: "retry", effects.Reconcile: "reconcile", effects.Park: "park", effects.Fail: "fail"}[effects.AfterError(p.class, kind)]
	e := history.Error{Kind: kind.String(), Message: err.Error(), Next: next, MaybeApplied: p.class.MayHaveApplied(kind)}
	// A provider that said when to come back (Retry-After) is not asked sooner.
	var ra interface{ RetryAfterDelay() time.Duration }
	if errors.As(err, &ra) && kind == effects.KindRetryable {
		e.RetryAfterMS = ra.RetryAfterDelay().Milliseconds()
	}
	raw, _ := json.Marshal(history.FailedPayload{Error: e})
	return history.Event{Type: history.StepFailed, StepID: p.c.step, Attempt: p.c.attempt, Payload: raw}
}

// resolveSecrets evaluates the secret-only expressions decide left in the
// input, at the places decide recorded and nowhere else. Every other
// string is data and is sent as it is, whatever it starts with: a value
// from a trigger or an earlier step may read "=secrets.name", and it must
// never be looked up.
func (w *Worker) resolveSecrets(ctx context.Context, p *plan) (any, error) {
	places := secretPlaces(p)
	if len(places) == 0 {
		return p.sched.Input, nil
	}
	names := map[string]bool{}
	for _, at := range places {
		v, _ := expr.At(p.sched.Input, at)
		s, _ := v.(string)
		r, err := exprEngine.References(s)
		if !expr.IsExpr(s) || err != nil || !r.Roots["secrets"] {
			return nil, fmt.Errorf("the step's input has no secret expression at %q", at)
		}
		for n := range r.Secrets {
			names[n] = true
		}
	}
	vals := map[string]any{}
	for _, n := range slices.Sorted(maps.Keys(names)) {
		v, err := w.secret(ctx, p, n)
		if err != nil {
			return nil, err
		}
		vals[n] = v
		p.scrub = append(p.scrub, v)
	}
	return exprEngine.ResolveAt(p.sched.Input, places, map[string]any{"secrets": vals})
}

// secretPlaces is where the scheduled input holds its author's secret
// expressions: the list decide recorded, or, for a task scheduled before
// decide recorded one, the places of the step as authored that the input
// still holds unchanged. The input is never searched for expressions.
func secretPlaces(p *plan) []string {
	if p.sched.SecretPaths != nil {
		return p.sched.SecretPaths
	}
	return decide.AuthoredSecretPaths(p.step, p.sched)
}

// ConnectionExpirer marks a connection expired when its provider refused
// its token; secrets.Vault implements it.
type ConnectionExpirer interface {
	ExpireConnection(ctx context.Context, tenant uuid.UUID, environment, connector, name string) error
}

// expireRejected marks the step's connection expired when the provider
// refused its credentials as revoked or expired (the connector wrapped
// connector.ErrCredentialsRejected): the single place every connector
// call's error passes, so an OAuth token revoked at the provider shows as
// an expired connection at the next use (decision 0034). Only OAuth
// connections are expired; the vault leaves pasted credentials alone.
func (w *Worker) expireRejected(ctx context.Context, p *plan, err error) {
	if !errors.Is(err, connector.ErrCredentialsRejected) || p.conn == nil {
		return
	}
	ex, ok := w.Connections.(ConnectionExpirer)
	if !ok {
		return
	}
	if err := ex.ExpireConnection(ctx, p.c.tenant, p.env, p.conn.Manifest.ID, p.sched.Connection); err != nil && w.Logger != nil {
		w.Logger.Warn("connection: could not mark expired after the provider refused its token", "connector", p.conn.Manifest.ID, "err", err)
	}
}

// credentials loads the step's connection credentials and checks the
// manifest's required fields are present.
func (w *Worker) credentials(ctx context.Context, p *plan) (map[string]string, error) {
	if p.conn == nil || p.conn.Manifest.Auth.Type == "none" {
		return map[string]string{}, nil
	}
	if p.creds != nil {
		return p.creds, nil // read once per attempt: one recorded read
	}
	if w.Connections == nil {
		return nil, fmt.Errorf("no connection store configured")
	}
	creds, err := w.Connections.Credentials(secrets.WithUse(ctx, p.use(secrets.KindConnection)), p.c.tenant, p.env, p.conn.Manifest.ID, p.sched.Connection)
	if err != nil {
		return nil, err
	}
	for _, f := range p.conn.Manifest.Auth.Fields {
		if creds[f.Key] == "" && (f.Required == nil || *f.Required) {
			return nil, fmt.Errorf("connection is missing %q", f.Key)
		}
	}
	addScrub(p, creds)
	p.creds = creds
	return creds, nil
}

// addScrub keeps a connection's secret values out of what the step
// records: its secret fields, and tokens the manifest does not list.
func addScrub(p *plan, creds map[string]string) {
	declared := map[string]bool{connector.ModeKey: true} // live or test: not a secret
	for _, f := range p.conn.Manifest.Auth.Fields {
		declared[f.Key] = !f.Secret
	}
	for k, v := range creds {
		if public, ok := declared[k]; (!ok || !public) && v != "" && !slices.Contains(p.scrub, v) {
			p.scrub = append(p.scrub, v)
		}
	}
}

// rotate is the step's connector.Request.Rotate: credentials the provider
// rotates are refreshed once across workers and stored before use, and
// their new secret values are scrubbed like the old ones.
func (w *Worker) rotate(p *plan) func(context.Context, connector.RotateFunc) (map[string]string, error) {
	r, ok := w.Connections.(CredentialRotator)
	if !ok || p.conn == nil {
		return nil
	}
	return func(ctx context.Context, fn connector.RotateFunc) (map[string]string, error) {
		creds, err := r.RotateCredentials(secrets.WithUse(ctx, p.use(secrets.KindConnection)), p.c.tenant, p.env, p.conn.Manifest.ID, p.sched.Connection, fn)
		if err != nil {
			return nil, err
		}
		addScrub(p, creds)
		p.creds = creds
		return creds, nil
	}
}

// policy is the egress policy for this task: a connector may reach only its
// manifest's hosts; an http step or sandbox fetch only the tenant's
// allow-list for the environment.
func (w *Worker) policy(ctx context.Context, p *plan, creds map[string]string) (egress.Policy, error) {
	pol := egress.Policy{Tenant: p.c.tenant.String()}
	if p.conn != nil {
		pol.Purpose = "connector:" + p.conn.Manifest.ID
		pol.Hosts = p.conn.Manifest.HostsFor(creds)
		return pol, nil
	}
	hosts, err := w.Store.EgressHosts(ctx, p.c.tenant, p.env)
	if err != nil {
		return pol, err
	}
	pol.Hosts, pol.Purpose = hosts, p.stepType+"_step"
	return pol, nil
}

// client returns an egress-guarded HTTP client for this task.
func (w *Worker) client(ctx context.Context, p *plan, timeout time.Duration) (*http.Client, error) {
	creds := map[string]string{}
	if p.conn != nil {
		var err error
		if creds, err = w.credentials(ctx, p); err != nil {
			return nil, err
		}
	}
	pol, err := w.policy(ctx, p, creds)
	if err != nil {
		return nil, err
	}
	return w.Egress.Client(pol, timeout), nil
}

// dialer returns an egress-guarded dial function for this task.
func (w *Worker) dialer(ctx context.Context, p *plan, creds map[string]string) (func(context.Context, string, string) (net.Conn, error), error) {
	pol, err := w.policy(ctx, p, creds)
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		return w.Egress.DialContext(ctx, pol, network, addr)
	}, nil
}

// heartbeat extends the lease while the task runs and cancels the task's
// context if the lease is lost.
func (w *Worker) heartbeat(ctx context.Context, c claim, lost context.CancelFunc) func() {
	done := make(chan struct{})
	go func() {
		t := time.NewTicker(w.Lease / 3)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-ctx.Done():
				return
			case <-t.C:
				err := db.InTenantTx(ctx, w.Store.Pool, []uuid.UUID{c.tenant}, func(tx pgx.Tx) error { return w.fence(ctx, tx, c) })
				if errors.Is(err, errFenced) {
					lost()
					return
				}
			}
		}
	}()
	return func() { close(done) }
}
