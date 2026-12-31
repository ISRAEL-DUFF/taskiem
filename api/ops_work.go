package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/plain"
)

// A business's automation (docs/operator-console.md#automation-of-a-business):
// its workflows, runs, approvals, triggers and connections by status, time
// and kind of error. Never a workflow's name or what is in it, a step's
// name, what an approval asks, or what a run was given or answered.

func (s *Server) opsWorkRoutes(r chi.Router) {
	r.Get("/tenants/{id}/work", s.opsWork)
	r.Get("/runs/{run}", s.opsRunPage)
	r.Post("/tenants/{id}/approvals/{run}/remind", s.opsApprovalRemind)
	r.Post("/tenants/{id}/connections/{connection}/remind", s.opsConnectionRemind)
}

// opsWorkflow is one workflow: what starts it and how its runs went in 7
// days. The business knows it by its id, in its address.
type opsWorkflow struct {
	ID       uuid.UUID  `json:"id"`
	Live     bool       `json:"live"`
	Tool     bool       `json:"tool"` // people start it by asking the assistant
	MadeAt   time.Time  `json:"made_at"`
	Starts   []string   `json:"starts"`
	Runs     int64      `json:"runs"`
	Failed   int64      `json:"failed"`
	Stuck    int64      `json:"stuck"`
	LastRun  *time.Time `json:"last_run_at"`
	NextFire *time.Time `json:"next_fire_at"`
}

// opsTrouble is a run that failed or stopped for a person, in 30 days.
type opsTrouble struct {
	ID       uuid.UUID     `json:"id"`
	Workflow uuid.UUID     `json:"workflow_id"`
	Status   string        `json:"status"`
	Started  time.Time     `json:"started_at"`
	Fault    *opsFaultKind `json:"fault"`
}

type opsApprovalOpen struct {
	Run       uuid.UUID  `json:"run_id"`
	Workflow  uuid.UUID  `json:"workflow_id"`
	Since     time.Time  `json:"requested_at"`
	Until     *time.Time `json:"timeout_at"`
	Required  int        `json:"required"`
	Yes       int64      `json:"yes"`
	RemindedT *time.Time `json:"asked_at"`
}

// opsPoll is a service Taskiem asks for what is new.
type opsPoll struct {
	Service  string        `json:"service"`
	PolledAt *time.Time    `json:"polled_at"`
	Fault    *opsFaultKind `json:"fault"`
}

type opsLink struct {
	ID          uuid.UUID `json:"id"`
	Service     string    `json:"service"`
	Environment string    `json:"environment"`
	Status      string    `json:"status"`
	Auth        string    `json:"auth"`
	Ours        bool      `json:"ours"` // Taskiem's own account for the business
	MadeAt      time.Time `json:"made_at"`
	// Changed is how many of the service's answers stopped looking as they
	// did, and nobody has said it is fine.
	Changed  int64      `json:"changed"`
	Reminded *time.Time `json:"asked_at"`
}

type opsWorkView struct {
	Workflows []opsWorkflow     `json:"workflows"`
	Total     int64             `json:"workflows_total"`
	Trouble   []opsTrouble      `json:"trouble"`
	Queued    int64             `json:"queued"`
	QueuedT   int64             `json:"queued_plan"` // of them, for the plan's limit
	Approvals []opsApprovalOpen `json:"approvals"`
	Polls     []opsPoll         `json:"polls"`
	Refused   []opsRefusedKind  `json:"refused"`
	Links     []opsLink         `json:"connections"`
}

// opsRefusedKind is calls that started nothing, in 7 days, by what called.
type opsRefusedKind struct {
	Kind   string    `json:"kind"`
	Reason string    `json:"reason"`
	Hits   int64     `json:"hits"`
	LastAt time.Time `json:"last_at"`
}

const (
	opsWorkflowsShown = 100
	opsTroubleShown   = 30
)

// opsWork is GET /tenants/{id}/work.
func (s *Server) opsWork(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	t, err := s.opsPlanBusiness(ctx, chi.URLParam(r, "id"))
	if err != nil {
		s.opsPlanFail(w, r, err)
		return
	}
	var x opsWorkView
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t.ID}, func(tx pgx.Tx) (err error) {
		x, err = opsWorkTx(ctx, tx, t.ID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	asked, err := s.opsNudges(ctx, t.ID)
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	for i := range x.Approvals {
		x.Approvals[i].RemindedT = asked["approval:"+x.Approvals[i].Run.String()]
	}
	for i := range x.Links {
		x.Links[i].Reminded = asked["connection:"+x.Links[i].ID.String()]
	}
	writeJSON(w, http.StatusOK, map[string]any{"tenant": t, "work": x, "at": time.Now()})
}

// opsNudges is when staff last asked a business each thing.
func (s *Server) opsNudges(ctx context.Context, tenant uuid.UUID) (map[string]*time.Time, error) {
	out := map[string]*time.Time{}
	return out, platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT what, at FROM taskiem_ops_nudges($1)`, tenant)
		if err != nil {
			return err
		}
		var what string
		var at time.Time
		_, err = pgx.ForEachRow(rows, []any{&what, &at}, func() error {
			when := at
			out[what] = &when
			return nil
		})
		return err
	})
}

func opsWorkTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (x opsWorkView, err error) {
	if x.Workflows, err = opsRows[opsWorkflow](ctx, tx, `SELECT w.id, w.active_version IS NOT NULL, EXISTS (SELECT 1 FROM workflow_tools o WHERE o.workflow_id = w.id), w.created_at,
			ARRAY(SELECT DISTINCT t.type FROM triggers t WHERE t.workflow_id = w.id ORDER BY 1), COALESCE(r.runs, 0), COALESCE(r.failed, 0), COALESCE(r.stuck, 0), r.last,
			(SELECT min(t.next_fire_at) FROM triggers t WHERE t.workflow_id = w.id AND t.type = 'schedule')
		FROM workflows w LEFT JOIN (
			SELECT workflow_id, count(*) AS runs, count(*) FILTER (WHERE status = 'failed') AS failed, count(*) FILTER (WHERE status = 'needs_reconciliation') AS stuck, max(started_at) AS last
			  FROM runs WHERE tenant_id = $1 AND started_at >= now() - interval '7 days' GROUP BY 1) r ON r.workflow_id = w.id
		WHERE w.tenant_id = $1 ORDER BY COALESCE(r.failed, 0) + COALESCE(r.stuck, 0) DESC, r.last DESC NULLS LAST, w.created_at DESC LIMIT $2`, id, opsWorkflowsShown); err != nil {
		return x, err
	}
	if err = tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM workflows WHERE tenant_id = $1), count(*), count(*) FILTER (WHERE queue_reason = 'tenant')
		FROM runs WHERE tenant_id = $1 AND status = 'queued'`, id).Scan(&x.Total, &x.Queued, &x.QueuedT); err != nil {
		return x, err
	}
	// Those that stopped for a person stay until one answers; failed ones
	// for 30 days.
	rows, err := tx.Query(ctx, `(SELECT id, workflow_id, status, started_at FROM runs WHERE tenant_id = $1 AND status NOT IN ('completed', 'failed', 'cancelled') AND status = 'needs_reconciliation' ORDER BY started_at DESC LIMIT $2)
		UNION ALL (SELECT id, workflow_id, status, started_at FROM runs WHERE tenant_id = $1 AND status = 'failed' AND started_at >= now() - interval '30 days' ORDER BY started_at DESC LIMIT $2)
		ORDER BY 4 DESC LIMIT $2`, id, opsTroubleShown)
	if err != nil {
		return x, err
	}
	x.Trouble, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (t opsTrouble, err error) {
		return t, row.Scan(&t.ID, &t.Workflow, &t.Status, &t.Started)
	})
	if err != nil {
		return x, err
	}
	x.Trouble = nonNil(x.Trouble)
	for i := range x.Trouble {
		t := &x.Trouble[i]
		if t.Fault, err = opsFaultTx(ctx, tx, t.ID, t.Started, t.Status); err != nil {
			return x, err
		}
	}
	if x.Approvals, err = opsRows[opsApprovalOpen](ctx, tx, opsApprovalsSQL+` AND a.tenant_id = $1 ORDER BY a.requested_at LIMIT 50`, id); err != nil {
		return x, err
	}
	rows, err = tx.Query(ctx, `SELECT p.connector, p.polled_at, COALESCE(p.last_error, '') FROM trigger_polls p
		WHERE p.tenant_id = $1 AND EXISTS (SELECT 1 FROM triggers t WHERE t.tenant_id = p.tenant_id AND split_part(t.connector, '@', 1) = split_part(p.connector, '@', 1) AND t.trigger_name = p.trigger_name)
		ORDER BY p.last_error IS NULL OR p.last_error = '', p.connector LIMIT 50`, id)
	if err != nil {
		return x, err
	}
	x.Polls, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (p opsPoll, err error) {
		var said string
		err = row.Scan(&p.Service, &p.PolledAt, &said)
		p.Fault = opsTextFault(said)
		return p, err
	})
	if err != nil {
		return x, err
	}
	x.Polls = nonNil(x.Polls)
	if x.Refused, err = opsRows[opsRefusedKind](ctx, tx, `SELECT kind, reason, sum(hits)::bigint, max(last_at) FROM ingest_refusals
		WHERE tenant_id = $1 AND day >= (now() AT TIME ZONE 'UTC')::date - 7 GROUP BY 1, 2 ORDER BY 3 DESC`, id); err != nil {
		return x, err
	}
	x.Links, err = opsRows[opsLink](ctx, tx, `SELECT c.id, c.connector, c.environment, c.status, c.auth_type, c.platform IS NOT NULL, c.created_at,
			(SELECT count(*) FROM connector_drift d WHERE d.tenant_id = c.tenant_id AND d.connector = c.connector AND d.acknowledged_at IS NULL AND d.last_seen >= now() - interval '7 days'), NULL::timestamptz
		FROM connections c WHERE c.tenant_id = $1 ORDER BY c.status = 'active', c.connector, c.created_at LIMIT 200`, id)
	return x, err
}

const opsApprovalsSQL = `SELECT a.run_id, r.workflow_id, a.requested_at, a.timeout_at, a.required,
		(SELECT count(*) FROM approval_decisions d WHERE d.run_id = a.run_id AND d.step_id = a.step_id AND d.level = a.level AND d.decision = 'approved'), NULL::timestamptz
	FROM approvals a JOIN runs r ON r.id = a.run_id WHERE a.status = 'open'`

// opsRunStep is one step of a run, by its place in it: its name is the
// business's.
type opsRunStep struct {
	Kind      string     `json:"kind"`
	Connector string     `json:"connector"`
	Action    string     `json:"action"`
	Tries     int64      `json:"tries"`
	State     string     `json:"state"`
	At        time.Time  `json:"at"`
	Due       *time.Time `json:"due_at"` // when a wait ends
}

const opsStepsShown = 200

// opsRunPage is GET /runs/{run}: a run by its id, which is in its address
// in Taskiem.
func (s *Server) opsRunPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	none := func() { writeErr(w, http.StatusNotFound, "no run has that id: it may be too old to be kept") }
	run, err := uuid.Parse(chi.URLParam(r, "run"))
	if err != nil {
		none()
		return
	}
	var of *uuid.UUID
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error { return tx.QueryRow(ctx, `SELECT taskiem_ops_run_of($1)`, run).Scan(&of) }); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	if of == nil {
		none()
		return
	}
	t, err := s.opsPlanBusiness(ctx, of.String())
	if errors.Is(err, errNotFoundTenant) { // or a person's own, which staff never open
		none()
		return
	}
	if err != nil {
		s.opsPlanFail(w, r, err)
		return
	}
	var x *opsRun
	var flow uuid.UUID
	var person bool
	var order *string
	var parent *uuid.UUID
	var steps []opsRunStep
	var waits []opsApprovalOpen
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t.ID}, func(tx pgx.Tx) (err error) {
		if x, err = opsRunTx(ctx, tx, run); err != nil || x == nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT r.workflow_id, taskiem_actor_human(r.started_by) IS NOT NULL, (SELECT max(o.reference) FROM storefront_orders o WHERE o.tenant_id = r.tenant_id AND o.run_id = r.id), r.parent_run_id
			FROM runs r WHERE r.id = $1`, run).Scan(&flow, &person, &order, &parent); err != nil {
			return err
		}
		if waits, err = opsRows[opsApprovalOpen](ctx, tx, opsApprovalsSQL+` AND a.run_id = $1 ORDER BY a.requested_at`, run); err != nil {
			return err
		}
		steps, err = opsRows[opsRunStep](ctx, tx, `SELECT COALESCE((array_agg(e.payload->>'kind' ORDER BY e.seq DESC) FILTER (WHERE e.type = 'StepScheduled'))[1], ''),
				COALESCE((array_agg(e.payload->>'connector' ORDER BY e.seq DESC) FILTER (WHERE e.type = 'StepScheduled'))[1], ''),
				COALESCE((array_agg(e.payload->>'action' ORDER BY e.seq DESC) FILTER (WHERE e.type = 'StepScheduled'))[1], ''),
				count(*) FILTER (WHERE e.type = 'StepScheduled'), (array_agg(e.type ORDER BY e.seq DESC))[1], max(e.recorded_at),
				CASE WHEN (array_agg(e.type ORDER BY e.seq DESC))[1] IN ('StepScheduled', 'StepStarted') THEN
				  (array_agg(COALESCE(e.payload->>'fire_at', e.payload->>'timeout_at', e.payload->>'available_at') ORDER BY e.seq DESC) FILTER (WHERE e.type = 'StepScheduled'))[1]::timestamptz END
			FROM run_events e WHERE e.run_id = $1 AND e.run_started_at = $2 AND e.step_id IS NOT NULL GROUP BY e.step_id ORDER BY min(e.seq) LIMIT $3`, run, x.StartedAt, opsStepsShown)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if x == nil {
		none()
		return
	}
	asked, err := s.opsNudges(ctx, t.ID)
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	if err := ops.Audit(ctx, s.Store.Pool, operatorFrom(ctx).Actor(), "run.view", run.String(), map[string]any{"tenant": t.ID}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tenant": t, "run": x, "workflow_id": flow, "by_person": person, "order": order, "parent_id": parent,
		"steps": steps, "approvals": waits, "asked_at": asked["approval:"+run.String()], "at": time.Now()})
}

type opsAsk struct {
	Reason string     `json:"reason"`
	StepUp *opsStepUp `json:"step_up,omitempty"`
}

// opsApprovalRemind tells those who may decide a run's approval that it
// waits. Staff never decide one.
func (s *Server) opsApprovalRemind(w http.ResponseWriter, r *http.Request) {
	var req opsAsk
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	run, err := uuid.Parse(chi.URLParam(r, "run"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "no such run")
		return
	}
	business, err := s.opsPlanBusiness(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		s.opsPlanFail(w, r, err)
		return
	}
	who, err := s.approversOf(r.Context(), business.ID, run)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.opsPlanChange(w, r, req.Reason, req.StepUp, "ops.approval.remind", run.String(), func(tx pgx.Tx, tenant uuid.UUID, detail map[string]any) error {
		var open int64
		if err := tx.QueryRow(r.Context(), `SELECT count(*) FROM approvals WHERE tenant_id = $1 AND run_id = $2 AND status = 'open'`, tenant, run).Scan(&open); err != nil {
			return err
		}
		if open == 0 {
			return fmt.Errorf("%w: nothing waits for a yes on that run now", errConflict)
		}
		if len(who) == 0 {
			return fmt.Errorf("%w: nobody in the business may approve it: its owner gives someone the role for it, or stops the run", errConflict)
		}
		if err := opsNudgeTx(r.Context(), tx, tenant, "approval:"+run.String(), operatorFrom(r.Context()).Actor()); err != nil {
			return err
		}
		detail["run"], detail["told"] = run, len(who)
		return tenantAudit(r, tx, tenant, operatorFrom(r.Context()).Actor(), "staff.approval_reminder", run.String(), map[string]any{"reason": detail["reason"], "told": len(who)})
	}) {
		return
	}
	s.background(r.Context(), "approval reminder", func(ctx context.Context) {
		s.tellPeopleSent(ctx, business.ID, func(pgx.Tx) ([]uuid.UUID, error) { return who, nil }, "approval:reminder:"+run.String(), "/approvals", func(l lang.Tag) (string, string) {
			return tr(l, "approval.remind.title"), tr(l, "approval.remind.body")
		}, nil, nil)
	})
	writeJSON(w, http.StatusOK, map[string]any{"told": len(who)})
}

// approversOf is who may decide a run's open approvals now.
func (s *Server) approversOf(ctx context.Context, tenant, run uuid.UUID) ([]uuid.UUID, error) {
	var targets []approvalTarget
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, fmt.Sprintf(approversSQL, "a.run_id = $1", "true"), run, holdingAll(PermOrders))
		if err != nil {
			return err
		}
		targets, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (t approvalTarget, err error) {
			return t, r.Scan(&t.run, &t.step, &t.level, &t.user, &t.role, &t.orderStep)
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	seen := map[uuid.UUID]bool{}
	var who []uuid.UUID
	for _, t := range targets {
		if seen[t.user] {
			continue
		}
		p, err := s.principalOf(ctx, tenant, t.user)
		if err != nil || p == nil {
			continue
		}
		if !p.mayDecide(t.role) && (!t.orderStep || !p.Can(PermOrders)) {
			continue
		}
		seen[t.user] = true
		who = append(who, t.user)
	}
	return who, nil
}

// opsConnectionRemind sends the people who look after a business's
// connections the page that connects a service again. Taskiem's staff
// never see or type a key.
func (s *Server) opsConnectionRemind(w http.ResponseWriter, r *http.Request) {
	var req opsAsk
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	conn, err := uuid.Parse(chi.URLParam(r, "connection"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "no such connection")
		return
	}
	var service string
	var business uuid.UUID
	if !s.opsPlanChange(w, r, req.Reason, req.StepUp, "ops.connection.remind", conn.String(), func(tx pgx.Tx, tenant uuid.UUID, detail map[string]any) error {
		business = tenant
		var ours bool
		err := tx.QueryRow(r.Context(), `SELECT connector, platform IS NOT NULL FROM connections WHERE tenant_id = $1 AND id = $2`, tenant, conn).Scan(&service, &ours)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w: the business has removed that connection", errConflict)
		}
		if err != nil {
			return err
		}
		if ours {
			return fmt.Errorf("%w: it is Taskiem's own account for the business: its owner cannot connect it", errConflict)
		}
		if err := opsNudgeTx(r.Context(), tx, tenant, "connection:"+conn.String(), operatorFrom(r.Context()).Actor()); err != nil {
			return err
		}
		detail["connection"], detail["service"] = conn, service
		return tenantAudit(r, tx, tenant, operatorFrom(r.Context()).Actor(), "staff.connection_reminder", conn.String(), map[string]any{"reason": detail["reason"], "service": service})
	}) {
		return
	}
	s.background(r.Context(), "connection reminder", func(ctx context.Context) {
		name := plain.ServiceName(service)
		s.tellHolders(ctx, business, []string{PermConnectionManage}, "connection:reminder:"+conn.String(), "/connections?connect="+service, func(l lang.Tag) (string, string) {
			return tr(l, "connection.remind.title", "service", name), tr(l, "connection.remind.body", "service", name)
		})
	})
	writeJSON(w, http.StatusOK, map[string]any{"service": service})
}
