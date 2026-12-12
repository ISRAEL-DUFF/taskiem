package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/forms"
	"github.com/israel-duff/taskiem/engine/history"
	"github.com/israel-duff/taskiem/engine/plain"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/wd"
)

type startReq struct {
	Input       json.RawMessage `json:"input"`
	Version     int             `json:"version,omitempty"`
	Environment string          `json:"environment,omitempty"`
}

// environment picks the environment for a request: an environment-scoped
// API key fixes it; otherwise the request names it, defaulting to prod.
func environment(p *Principal, requested string) (string, error) {
	switch {
	case p.Environment != "" && requested != "" && requested != p.Environment:
		return "", fmt.Errorf("%w: this key is limited to %s", errForbidden, p.Environment)
	case p.Environment != "":
		return p.Environment, nil
	case requested != "":
		return requested, nil
	}
	return "prod", nil
}

// startRun starts a run of a workflow's published version (the one deployed
// in the environment unless the request pins another). An Idempotency-Key header makes the
// request safe to retry: the same key returns the same run.
func (s *Server) startRun(w http.ResponseWriter, r *http.Request) {
	wf, err := uuid.Parse(chi.URLParam(r, "wf"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var req startReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	env, err := environment(p, req.Environment)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	key := r.Header.Get("Idempotency-Key")
	if len(key) > 255 {
		s.fail(w, r, fmt.Errorf("%w: Idempotency-Key is longer than 255 characters", errBadRequest))
		return
	}
	if len(req.Input) == 0 {
		req.Input = json.RawMessage("{}")
	}
	version := req.Version
	var def []byte
	err = s.tx(r, func(tx pgx.Tx) error {
		ctx := r.Context()
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM environments WHERE name = $1)`, env).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("%w: no environment %q", errBadRequest, env)
		}
		if version == 0 {
			if err := tx.QueryRow(ctx, `SELECT 1 FROM workflows WHERE id = $1`, wf).Scan(new(int)); err != nil {
				return err
			}
			deployed, err := deployedVersion(ctx, tx, wf, env)
			if err != nil {
				return err
			}
			if deployed == 0 {
				return fmt.Errorf("%w: workflow has no version deployed in %s", errConflict, env)
			}
			version = deployed
		} else {
			// A gated environment runs only what was promoted to it.
			var gated bool
			if err := tx.QueryRow(ctx, `SELECT promotion_from IS NOT NULL FROM environments WHERE name = $1`, env).Scan(&gated); err != nil {
				return err
			}
			if deployed, err := deployedVersion(ctx, tx, wf, env); err != nil {
				return err
			} else if gated && deployed != version {
				return fmt.Errorf("%w: %s runs only the version promoted to it (%d)", errConflict, env, deployed)
			} else if deployed != version && env != "dev" && !p.Can(PermWorkflowPublish) {
				// Pinning another version outside dev is a deploy of sorts.
				return fmt.Errorf("%w: %s runs version %d; running another takes %s", errForbidden, env, deployed, PermWorkflowPublish)
			}
		}
		var state string
		if err := tx.QueryRow(ctx, `SELECT state, definition FROM workflow_versions WHERE workflow_id = $1 AND version = $2`, wf, version).Scan(&state, &def); err != nil {
			return err
		}
		if state != "published" && state != "deprecated" {
			return fmt.Errorf("%w: version %d is %s", errConflict, version, state)
		}
		// What is not started by hand: a workflow Taskiem keeps, one that
		// starts on a webhook or an event, a tool that asks (moneyguard.go).
		var body any
		_ = json.Unmarshal(req.Input, &body)
		return s.handStartRefusal(ctx, tx, p, wf, version, env, def, body)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if roles, name := startRolesOf(def); !mayStart(p, roles) {
		// Decision 0070: the workflow's roles hold on the API and the
		// web's and the app's Run.
		if err := s.tx(r, func(tx pgx.Tx) error {
			return auditTx(r, tx, "run.start.refused", wf.String(), map[string]any{"why": "roles", "roles": roles, "version": version})
		}); err != nil {
			s.fail(w, r, err)
			return
		}
		s.fail(w, r, errNotYours(name, roles))
		return
	}
	if msgs := s.inputProblems(wf, version, def, req.Input); len(msgs) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "input does not match the workflow's inputs schema", "problems": msgs})
		return
	}
	var input any
	if err := json.Unmarshal(req.Input, &input); err != nil {
		s.fail(w, r, errors.Join(errBadRequest, err))
		return
	}
	// A location input read as the device gave it, from the app or the
	// web (build-plan-gaps H3); a photo or a signature is sent with a
	// tool's start, so here it is unavailable.
	if d, err := s.definitionFor(wf, version, def); err == nil && len(wd.DeviceInputs(d)) > 0 {
		if body, ok := input.(map[string]any); ok {
			if why := forms.ReadToolInputs(toolInputsSchema(d), body, deviceChannel(p, ""), nil, time.Now()); why != "" {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "input does not match the workflow's inputs schema", "problems": []string{why}})
				return
			}
		}
	}
	ref, created, err := s.Store.StartRun(r.Context(), runtime.StartRequest{
		TenantID: p.TenantID, WorkflowID: wf, Version: version, Environment: env,
		Trigger:   map[string]any{"type": "manual", "body": input},
		StartedBy: p.Actor(), TriggerID: "api/" + wf.String(), DedupKey: key, DevicesRead: true,
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	status := http.StatusCreated
	if !created {
		status = http.StatusOK
	}
	st, _ := s.Store.RunStatus(r.Context(), ref)
	writeJSON(w, status, map[string]any{"run_id": ref.ID, "workflow_id": wf, "version": version, "environment": env, "status": st, "created": created})
}

// inputProblems validates a run's input against the version's inputs schema.
func (s *Server) inputProblems(wf uuid.UUID, version int, def, input []byte) []string {
	d, err := s.definitionFor(wf, version, def)
	if err != nil {
		return []string{err.Error()}
	}
	return d.ValidateInputs(input)
}

// definitionFor parses a version's definition once; versions are immutable.
func (s *Server) definitionFor(wf uuid.UUID, version int, doc []byte) (*wd.Definition, error) {
	key := wf.String() + "/" + strconv.Itoa(version)
	if d, ok := s.defs.Get(key); ok {
		return d, nil
	}
	d, err := wd.Load(doc)
	if err != nil {
		return nil, err
	}
	s.defs.Put(key, d)
	return d, nil
}

type runSummary struct {
	ID          uuid.UUID  `json:"id"`
	WorkflowID  uuid.UUID  `json:"workflow_id"`
	Workflow    string     `json:"workflow"`
	Version     int        `json:"version"`
	Environment string     `json:"environment"`
	Status      string     `json:"status"`
	StartedBy   *string    `json:"started_by"`
	StartedAt   time.Time  `json:"started_at"`
	EndedAt     *time.Time `json:"ended_at"`
}

const runColumns = `r.id, r.workflow_id, w.name, r.version, r.environment, r.status, r.started_by, r.started_at, r.ended_at`

// listRuns lists runs, newest first. Filters: workflow, status, environment,
// correlation_key (exact); paging with before (a started_at timestamp) and
// limit.
func (s *Server) listRuns(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	q := r.URL.Query()
	env, err := environment(p, q.Get("environment"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if p.Environment == "" && q.Get("environment") == "" {
		env = ""
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	before := time.Now().Add(time.Hour)
	if b := q.Get("before"); b != "" {
		if before, err = time.Parse(time.RFC3339Nano, b); err != nil {
			s.fail(w, r, fmt.Errorf("%w: before must be an RFC 3339 time", errBadRequest))
			return
		}
	}
	var wf *uuid.UUID
	if v := q.Get("workflow"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			s.fail(w, r, fmt.Errorf("%w: bad workflow id", errBadRequest))
			return
		}
		wf = &id
	}
	// The tenant is named, not only left to row-level security, so the
	// list reads runs (tenant_id, started_at) in order and stops at the
	// limit; a correlation key is looked up in its own index.
	query := `SELECT ` + runColumns + ` FROM runs r JOIN workflows w ON w.id = r.workflow_id
		WHERE r.tenant_id = $6 AND r.started_at < $1 AND ($2::uuid IS NULL OR r.workflow_id = $2) AND ($3 = '' OR r.status = $3) AND ($4 = '' OR r.environment = $4)`
	args := []any{before, wf, q.Get("status"), env, limit, p.TenantID}
	if key := q.Get("correlation_key"); key != "" {
		// Runs keep the key's keyed hash, not the key (runtime.CorrelationCategory).
		if s.Vault == nil {
			writeJSON(w, http.StatusOK, map[string]any{"runs": []runSummary{}})
			return
		}
		digest, err := s.Vault.SubjectFor(r.Context(), p.TenantID, runtime.CorrelationCategory, key)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		query += ` AND r.correlation_key = $7`
		args = append(args, digest)
	}
	query += ` ORDER BY r.started_at DESC LIMIT $5`
	var out []runSummary
	err = s.readTx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), query, args...)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[runSummary])
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"runs": nonNil(out)})
}

func (s *Server) runRef(r *http.Request) (runtime.RunRef, runSummary, error) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "run"))
	if err != nil {
		return runtime.RunRef{}, runSummary{}, pgx.ErrNoRows
	}
	var sum runSummary
	err = s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT `+runColumns+` FROM runs r JOIN workflows w ON w.id = r.workflow_id WHERE r.id = $1`, id)
		if err != nil {
			return err
		}
		sum, err = pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[runSummary])
		return err
	})
	if err == nil && p.Environment != "" && sum.Environment != p.Environment {
		err = pgx.ErrNoRows
	}
	return runtime.RunRef{ID: id, TenantID: p.TenantID}, sum, err
}

// getRun returns a run and its history. Personal data stays sealed unless
// the caller holds pii.reveal and asks with ?reveal=true; revealing is
// audited (spec 9.4).
func (s *Server) getRun(w http.ResponseWriter, r *http.Request) {
	ref, sum, err := s.runRef(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	reveal := r.URL.Query().Get("reveal") == "true"
	var events []history.Event
	if reveal {
		if !principalFrom(r.Context()).Can(PermPIIReveal) {
			writeErr(w, http.StatusForbidden, "requires "+PermPIIReveal)
			return
		}
		if err := s.tx(r, func(tx pgx.Tx) error { return auditRevealOnce(r, tx, "run:"+ref.ID.String()) }); err != nil {
			s.fail(w, r, err)
			return
		}
		events, err = s.Store.OpenedHistory(r.Context(), ref)
	} else {
		events, err = s.Store.RunHistory(r.Context(), ref)
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// What this run resumed (a fork from a failed run's step) and the runs
	// that resumed it (docs/ai.md#repairing-failed-runs).
	forks, err := s.Store.Forks(r.Context(), ref)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	forks.Children, forks.Subflows = nonNil(forks.Children), nonNil(forks.Subflows)
	// The business's saved things it read at its start (saved_uses.go).
	var saved []runSavedRead
	if err := s.tx(r, func(tx pgx.Tx) error {
		saved, err = runSavedReads(r.Context(), tx, ref.ID, reveal)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"run": sum, "events": nonNil(events), "revealed": reveal, "forks": forks,
		"plain_errors": s.plainRunErrors(r, ref.ID, events), "saved": saved})
}

// revealWindow is how long one audited reveal covers the same person
// revealing the same thing again: a page that refreshes a revealed run
// must not write an entry per fetch.
const revealWindow = 10 * time.Minute

// auditRevealOnce audits a pii.reveal of target unless the same actor's
// reveal of it is already in the chain within revealWindow.
func auditRevealOnce(r *http.Request, tx pgx.Tx, target string) error {
	p := principalFrom(r.Context())
	var seen bool
	if err := tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM audit_log WHERE tenant_id = $1 AND action = 'pii.reveal' AND target = $2
		AND actor_id = $3 AND actor_type = $4 AND at > now() - make_interval(secs => $5))`,
		p.TenantID, target, p.Actor(), p.ActorType(), revealWindow.Seconds()).Scan(&seen); err != nil {
		return err
	}
	if seen {
		return nil
	}
	return auditTx(r, tx, "pii.reveal", target, nil)
}

type cancelRunReq struct {
	// Reverse runs the compensations of the run's completed steps, newest
	// first, before it ends (decision 0054). Omitted: true.
	Reverse *bool `json:"reverse,omitempty"`
}

func (s *Server) cancelRun(w http.ResponseWriter, r *http.Request) {
	ref, _, err := s.runRef(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var req cancelRunReq
	if err := decodeOptional(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	reverse := req.Reverse == nil || *req.Reverse
	if err := s.Store.CancelRun(r.Context(), ref, principalFrom(r.Context()).Actor(), reverse); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		return auditTx(r, tx, "run.cancel", "run:"+ref.ID.String(), map[string]any{"reverse": reverse})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	st, _ := s.Store.RunStatus(r.Context(), ref)
	writeJSON(w, http.StatusOK, map[string]any{"run_id": ref.ID, "status": st})
}

// runOpResolve is the step-up operation for resolving a parked step that
// pays money out, on target "<run id>/<step>".
const runOpResolve = "run.resolve"

type resolveReq struct {
	Resolution string `json:"resolution"` // completed | failed | retry
	Output     any    `json:"output,omitempty"`
	Note       string `json:"note"`
	// A payout step recorded as completed, or sent again, is confirmed
	// with a passkey.
	stepUpProof
}

// resolveStep settles a step parked in needs_reconciliation after the
// operator has checked with the provider (spec 4.4). A note is required.
func (s *Server) resolveStep(w http.ResponseWriter, r *http.Request) {
	ref, _, err := s.runRef(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var req resolveReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	switch req.Resolution {
	case runtime.ResolveCompleted, runtime.ResolveFailed, runtime.ResolveRetry:
	default:
		s.fail(w, r, fmt.Errorf("%w: resolution must be completed, failed or retry", errBadRequest))
		return
	}
	if req.Note == "" {
		s.fail(w, r, fmt.Errorf("%w: a note recording what the provider shows is required", errBadRequest))
		return
	}
	step := chi.URLParam(r, "step")
	// A step that sends money out: saying it was paid, or sending it
	// again, is paying. It asks what paying asks: the right to pay, within
	// the person's limit (an owner has none), and their passkey. Saying it
	// did not happen moves no money and records none.
	payout, err := s.Store.ParkedPayout(r.Context(), ref, step)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if payout != nil && req.Resolution != runtime.ResolveFailed {
		p := principalFrom(r.Context())
		if !p.Can(PermMoneyPay) {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "This step pays money out. Only someone who may pay can record it as paid or send it again; you can still record that it did not happen.", "code": "money_pay"})
			return
		}
		if !isOwnerOf(p) {
			var one int64
			if err := s.tx(r, func(tx pgx.Tx) error {
				var err error
				one, _, err = payLimitOf(r.Context(), tx, p.TenantID, p.Roles)
				return err
			}); err != nil {
				s.fail(w, r, err)
				return
			}
			if payout.AmountKobo <= 0 || payout.AmountKobo > one {
				writeJSON(w, http.StatusForbidden, map[string]any{"error": "This payment is over what you may pay without the owner. The owner records it as paid or sends it again.", "code": "over_limit"})
				return
			}
		}
		if _, ok := s.payPasskey(w, r, req.stepUpProof, runOpResolve, ref.ID.String()+"/"+step, "payout steps", "resolving a step that pays", nil); !ok {
			return
		}
	}
	if err := s.Store.ResolveStep(r.Context(), ref, step, req.Resolution, req.Output, req.Note, principalFrom(r.Context()).Actor()); err != nil {
		if errors.Is(err, runtime.ErrPayoutOutput) {
			err = fmt.Errorf("%w: %s. Record what the provider shows: the payout's id and status", errBadRequest, err)
		}
		s.fail(w, r, err)
		return
	}
	st, _ := s.Store.RunStatus(r.Context(), ref)
	writeJSON(w, http.StatusOK, map[string]any{"run_id": ref.ID, "step": step, "status": st})
}

// runDefinitionSQL is the definition a run runs (from runs r and
// workflow_versions wv): its pinned expansion when its version has
// capability steps, whose provider steps its history names.
const runDefinitionSQL = `COALESCE((SELECT e.definition FROM workflow_expansions e WHERE e.workflow_id = r.workflow_id AND e.version = r.version AND e.digest = r.expansion), wv.definition)`

// plainRunErrors says each failed step's last error in plain words, by
// step instance, naming the step by its name (no-technical-steps N5).
func (s *Server) plainRunErrors(r *http.Request, run uuid.UUID, events []history.Event) map[string]string {
	out := map[string]string{}
	var def []byte
	_ = s.tx(r, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT `+runDefinitionSQL+` FROM runs r JOIN workflow_versions wv ON wv.workflow_id = r.workflow_id AND wv.version = r.version WHERE r.id = $1`, run).Scan(&def)
	})
	steps := plain.StepsOf(def)
	for _, e := range events {
		if e.Type != history.StepFailed {
			continue
		}
		var p struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(e.Payload, &p) != nil || p.Error.Message == "" {
			continue
		}
		base, _, _ := strings.Cut(e.StepID, "[")
		name := steps.Name(base)
		if name == "" {
			name = strings.ReplaceAll(base, "_", " ")
		}
		out[e.StepID] = plain.RunError(name, p.Error.Message)
	}
	return out
}
