package api

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/ai/builder"
	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/policy"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/engine/wdmerge"
	"github.com/israel-duff/taskiem/engine/wdtext"
	"github.com/israel-duff/taskiem/templates"
)

// AI workflow building (spec 12.1, docs/ai.md).
//
// The model proposes and people dispose. A build runs in the background
// with no principal at all: it reads the tenant's context through the
// queries below (names and summaries, never a secret or a variable's
// value), asks the model through engine/ai (which cannot reach the vault,
// the database or a provider), and stores the proposal. Saving it is a
// separate request by a person with workflow.edit, and creates a draft
// version only. Nothing under /v1/ai publishes, approves, starts a run or
// reads a secret; TestAIRoutes holds the route list to that.

// AISettings configure AI building; a nil Server.AI turns it off.
type AISettings struct {
	Provider  ai.Provider
	Effort    string // default high
	MaxTokens int    // default ai.DefaultMaxTokens
	// Moderation is the model storefront moderation uses, when it is not
	// Provider (TASKIEM_AI_MODERATION_MODEL).
	Moderation ai.Provider
	// Config is the deployment's AI configuration: the models ai steps may
	// name and what the provider retains (decision 0050).
	Config ai.Config
}

// aiRoutes is every route under /v1/ai, with the one permission each
// needs. TestAIRoutes compares the router against it.
func (s *Server) aiRoutes(r chi.Router) {
	r.With(s.need(PermWorkflowRead)).Get("/status", s.aiStatus)
	r.With(s.need(PermWorkflowEdit)).Post("/build", s.aiBuild)
	r.With(s.need(PermWorkflowEdit)).Get("/builds/{id}", s.aiGetBuild)
	r.With(s.need(PermWorkflowEdit)).Post("/builds/{id}/save", s.aiSave)
	r.With(s.need(PermAuditRead)).Get("/builds/{id}/interactions", s.aiInteractions)
}

const aiGoalMax = 4000

func (s *Server) aiDisabled(w http.ResponseWriter) {
	writeJSON(w, http.StatusServiceUnavailable, map[string]string{"code": "ai_disabled",
		"error": "AI building is not configured on this deployment; build the workflow on the canvas instead"})
}

// aiBudget returns the tenant's monthly token budget (0: none) and use:
// the tokens recorded and those the model calls running now have reserved
// (runtime.ReserveAI), so a check sees calls in flight (finding F49).
func (s *Server) aiBudget(ctx context.Context, tenant uuid.UUID) (limit, used int64, err error) {
	lim, err := s.Store.LimitsFor(ctx, tenant)
	if err != nil {
		return 0, 0, err
	}
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if used, err = runtime.AITokensThisMonth(ctx, tx, tenant); err != nil {
			return err
		}
		reserved, err := runtime.AIReserved(ctx, tx, tenant)
		used += reserved
		return err
	})
	if err != nil {
		return 0, 0, err
	}
	// A plan with AI overage bills tokens beyond the budget instead of
	// refusing them (docs/billing.md).
	if rate, err := s.Billing.AIOverage(ctx, tenant); err != nil {
		return 0, 0, err
	} else if rate > 0 {
		return 0, used, nil
	}
	return lim.AIMonthlyTokens, used, nil
}

func budgetExhausted(w http.ResponseWriter) {
	writeJSON(w, http.StatusTooManyRequests, map[string]string{"code": "ai_budget_exhausted", "limit": "ai_monthly_tokens",
		"error": "this month's AI budget is used up; build the workflow on the canvas instead (runs are not affected)"})
}

func (s *Server) aiStatus(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{"enabled": s.AI != nil && s.AI.Provider != nil}
	if s.AI != nil && s.AI.Provider != nil {
		limit, used, err := s.aiBudget(r.Context(), principalFrom(r.Context()).TenantID)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		out["provider"], out["model"] = s.AI.Provider.Name(), s.AI.Provider.Model()
		out["budget"] = map[string]int64{"monthly_tokens": limit, "used_tokens": used}
		// AI steps spend their own allowance (decision 0078 D7).
		tenant := principalFrom(r.Context()).TenantID
		lim, err := s.Store.LimitsFor(r.Context(), tenant)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		var steps int64
		if err := db.InTenantTx(r.Context(), s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			var err error
			steps, err = runtime.AIStepTokensThisMonth(r.Context(), tx, tenant)
			return err
		}); err != nil {
			s.fail(w, r, err)
			return
		}
		out["step_budget"] = map[string]int64{"monthly_tokens": lim.AIStepMonthlyTokens, "used_tokens": steps}
		// AI steps (decision 0050): the models they may name, what the
		// provider keeps, and whether the business allows them.
		out["step_models"] = nonNil(s.AI.Config.OfferedStepModels())
		out["retention"] = s.AI.Config.Retention
	}
	var allowed bool
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		allowed, err = aiStepsAllowed(r.Context(), tx)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	out["steps_allowed"] = allowed
	out["steps_plan"] = s.aiStepsInPlan(r.Context(), principalFrom(r.Context()).TenantID)
	writeJSON(w, http.StatusOK, out)
}

type aiBuildReq struct {
	Goal        string     `json:"goal"`
	Workflow    *uuid.UUID `json:"workflow,omitempty"`
	Environment string     `json:"environment,omitempty"`
	// language names the language the goal is written in, when not
	// English (WhatsApp builds; decision 0029).
	language string
}

func (s *Server) aiBuild(w http.ResponseWriter, r *http.Request) {
	if s.AI == nil || s.AI.Provider == nil {
		s.aiDisabled(w)
		return
	}
	p := principalFrom(r.Context())
	if !s.limiter("ai-build:"+p.TenantID.String(), 20*time.Second, 5).Allow() {
		w.Header().Set("Retry-After", "20")
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"code": "rate_limited", "error": "too many AI builds at once; try again shortly"})
		return
	}
	var req aiBuildReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	req.Goal = strings.TrimSpace(req.Goal)
	if req.Goal == "" || len(req.Goal) > aiGoalMax {
		s.fail(w, r, fmt.Errorf("%w: goal is required, at most %d characters", errBadRequest, aiGoalMax))
		return
	}
	ctx := r.Context()
	limit, used, err := s.aiBudget(ctx, p.TenantID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if limit > 0 && used >= limit {
		s.Store.LimitHit(ctx, p.TenantID, "ai_monthly_tokens")
		budgetExhausted(w)
		return
	}
	who := aiActor{tenant: p.TenantID, actor: p.Actor(), actorType: p.ActorType(), ip: clientIP(r)}
	id, err := s.startAIBuild(ctx, who, req, "web", nil)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"id": id, "status": "running"})
}

// startAIBuild records a build and runs it in the background; after, when
// set, is called with its outcome once it is stored (the WhatsApp build
// command answers from it). The caller has checked the permission, the
// rate limit and the budget.
func (s *Server) startAIBuild(ctx context.Context, who aiActor, req aiBuildReq, channel string, after func(uuid.UUID, *builder.Proposal, error)) (uuid.UUID, error) {
	breq := builder.Request{Goal: req.Goal, Environment: req.Environment, Language: req.language}
	id := uuid.Must(uuid.NewV7())
	reg, err := s.Registry.For(ctx, who.tenant.String())
	if err != nil {
		return uuid.Nil, err
	}
	// The version a change starts from: saving merges onto what was
	// saved since (saveAIBuildTx).
	var baseDigest []byte
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{who.tenant}, func(tx pgx.Tx) error {
		if req.Workflow != nil {
			if err := tx.QueryRow(ctx, `SELECT definition, digest FROM workflow_versions WHERE workflow_id = $1 ORDER BY version DESC LIMIT 1`, *req.Workflow).
				Scan(&breq.Base, &baseDigest); err != nil {
				return err
			}
		}
		var err error
		if breq.Context, err = aiContext(ctx, tx, reg, req.Environment, req.Workflow); err != nil {
			return err
		}
		// A plan without AI, or without an allowance for AI steps, gets none
		// proposed.
		breq.Context.AISteps = breq.Context.AISteps && s.Billing.Require(ctx, who.tenant, billing.FeatureAI) == nil && s.aiStepsInPlan(ctx, who.tenant)
		// A goal typed in chat is the member's words, as their chat history
		// is: sealed under them, with no clear copy (F50b).
		goal := pii.Redact(req.Goal)
		var sealed any
		if who.user != uuid.Nil && s.Store.PII != nil {
			goal = ""
			if sealed, err = s.sealMemberText(ctx, tx, who.tenant, who.user, req.Goal); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO ai_builds (id, tenant_id, actor, goal, goal_sealed, workflow_id, environment, provider, model, channel, base_digest)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`, id, who.tenant, who.actor, goal, sealed, req.Workflow, req.Environment,
			s.AI.Provider.Name(), s.AI.Provider.Model(), channel, baseDigest)
		return err
	})
	if err != nil {
		return uuid.Nil, err
	}
	// Which templates the business is offered: a sheet template's twin
	// where it has no Google Sheets (decision 0060).
	breq.Context.Holds = s.templateHolds(ctx, who.tenant)
	s.bg.Add(1)
	go func() {
		defer s.bg.Done()
		prop, err := s.runBuild(id, who, breq)
		if after != nil {
			after(id, prop, err)
		}
	}()
	return id, nil
}

// aiActor is who asked for a build, carried into the background.
type aiActor struct {
	tenant           uuid.UUID
	actor, actorType string
	ip               string
	// user is the member who typed the goal in chat (uuid.Nil from the
	// web): the build keeps it sealed under them, and its model calls keep
	// no words (F50b).
	user uuid.UUID
}

// aiBuildTimeout bounds a build: drafting and up to three corrections.
const aiBuildTimeout = 15 * time.Minute

func (s *Server) runBuild(id uuid.UUID, who aiActor, req builder.Request) (*builder.Proposal, error) {
	ctx, cancel := context.WithTimeout(context.Background(), aiBuildTimeout)
	defer cancel()
	if s.Done != nil {
		go func() {
			select {
			case <-s.Done:
				cancel()
			case <-ctx.Done():
			}
		}()
	}
	inTx := func(fn func(pgx.Tx) error) error {
		return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{who.tenant}, fn)
	}
	reg, err := s.Registry.For(ctx, who.tenant.String())
	if err != nil {
		s.finishBuild(ctx, id, who, nil, err)
		return nil, err
	}
	b := &builder.Builder{
		Provider:   s.AI.Provider,
		Connectors: reg,
		// A table the draft proposes is checked as the Tables page checks one.
		CheckTable: func(t builder.TableSpec) error {
			lim, err := s.Store.LimitsFor(ctx, who.tenant)
			if err != nil {
				return err
			}
			if err := datatables.CheckTableName(t.Name); err != nil {
				return err
			}
			return datatables.CheckColumns(tableReqOf(t).columns(), lim.MaxDataTableColumns)
		},
		Validate: func(doc []byte) []builder.Problem {
			var out []builder.Problem
			for _, p := range s.check(ctx, who.tenant, doc) {
				out = append(out, builder.Problem{Path: p.Path, Message: p.Message})
			}
			return out
		},
		Templates: templates.Default(),
		Find:      s.callables(ctx, who.tenant),
		Meter:     aiMeter{s: s, tenant: who.tenant, purpose: "build", ttl: aiBuildTimeout + time.Minute},
		Recorder:  aiRecorder{s: s, build: id, who: who, provider: s.AI.Provider.Name()},
		Effort:    s.AI.Effort,
		MaxTokens: s.AI.MaxTokens,
		Progress: func(stage string) {
			_ = inTx(func(tx pgx.Tx) error {
				_, err := tx.Exec(ctx, `UPDATE ai_builds SET stage = $2 WHERE id = $1`, id, stage)
				return err
			})
		},
	}
	prop, err := b.Build(ctx, req)
	// What the draft needs before it can run, for the review to fix.
	if err == nil && prop != nil && len(prop.Definition) > 0 {
		if rerr := inTx(func(tx pgx.Tx) error {
			envs, blocking, err := readyEnvs(ctx, tx)
			if err != nil {
				return err
			}
			needs, err := s.readiness(ctx, tx, who.tenant, prop.Definition, envs, blocking, lang.EN)
			if needs != nil {
				prop.Needs = needs
			}
			return err
		}); rerr != nil {
			s.Logger.Warn("ai build: readiness", "build", id, "err", rerr)
		}
	}
	s.finishBuild(ctx, id, who, prop, err)
	return prop, err
}

// finishBuild stores the outcome and audits the proposal.
func (s *Server) finishBuild(ctx context.Context, id uuid.UUID, who aiActor, prop *builder.Proposal, buildErr error) {
	ctx = context.WithoutCancel(ctx)
	status, msg := "proposed", ""
	switch {
	case errors.Is(buildErr, ai.ErrBudgetExhausted):
		status, msg = "failed", "this month's AI budget is used up; build the workflow on the canvas instead"
		s.Store.LimitHit(ctx, who.tenant, "ai_monthly_tokens")
	case errors.Is(buildErr, builder.ErrRefused):
		status, msg = "failed", "the model declined this request; rephrase the goal or build the workflow on the canvas"
	case buildErr != nil:
		status, msg = "failed", "the AI build failed; try again or build the workflow on the canvas"
		s.Logger.Error("ai build failed", "build", id, "err", buildErr)
	}
	var raw []byte
	detail := map[string]any{"build": id.String(), "status": status, "ip": who.ip, "provider": s.AI.Provider.Name()}
	rounds, total := 0, int64(0)
	var valid *bool
	var templateID *string
	if prop != nil {
		raw, _ = json.Marshal(prop)
		rounds, total = prop.Rounds, prop.Usage.Total()
		v := prop.Valid()
		valid = &v
		detail["model"] = prop.Model
		detail["co_author"] = "ai:" + prop.Model
		detail["rounds"] = prop.Rounds
		detail["valid"] = v
		detail["valid_first_try"] = prop.ValidFirstTry
		detail["tokens"] = total
		detail["policy_violations"] = prop.PolicyViolations()
		detail["tests_passed"] = prop.TestsPassed()
		detail["connectors"] = prop.Connectors
		if prop.Template != nil {
			templateID = &prop.Template.ID
			detail["template"] = prop.Template.ID
		}
	}
	audit, _ := json.Marshal(detail)
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{who.tenant}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE ai_builds SET status = $2, stage = 'done', error = NULLIF($3, ''), proposal = $4, rounds = $5, valid = $6,
			total_tokens = $7, model = COALESCE(NULLIF($8, ''), model), template_id = $9, finished_at = now() WHERE id = $1`,
			id, status, msg, raw, rounds, valid, total, modelOf(prop), templateID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, $2, $3, $4, $5, $6)`, who.tenant, who.actorType, who.actor, "ai.propose", id.String(), audit)
		return err
	})
	if err != nil {
		s.Logger.Error("recording an ai build", "build", id, "err", err)
	}
}

func modelOf(p *builder.Proposal) string {
	if p == nil {
		return ""
	}
	return p.Model
}

// aiMeter refuses a model call once the tenant's monthly budget is spent,
// and reserves what a call may use until it is recorded.
type aiMeter struct {
	s       *Server
	tenant  uuid.UUID
	purpose string
	ttl     time.Duration
}

func (m aiMeter) Reserve(ctx context.Context, estimate int64) (func(), error) {
	return m.s.reserveAI(ctx, m.tenant, m.purpose, estimate, m.ttl)
}

// reserveAI reserves estimate tokens of the tenant's monthly AI budget for
// one model call until release is called, after the call is recorded, or
// until ttl passes if this process dies first. It returns
// ai.ErrBudgetExhausted when the tokens recorded and reserved already
// reach the budget. A plan without a budget, or one billing overage,
// reserves nothing (finding F49).
func (s *Server) reserveAI(ctx context.Context, tenant uuid.UUID, purpose string, estimate int64, ttl time.Duration) (release func(), err error) {
	lim, err := s.Store.LimitsFor(ctx, tenant)
	if err != nil {
		return func() {}, err
	}
	if lim.AIMonthlyTokens <= 0 {
		return func() {}, nil
	}
	if rate, err := s.Billing.AIOverage(ctx, tenant); err != nil {
		return func() {}, err
	} else if rate > 0 {
		return func() {}, nil
	}
	release, over, err := runtime.ReserveAI(ctx, s.Store.Pool, s.Logger, tenant, runtime.Reservation{Purpose: purpose}, lim.AIMonthlyTokens, estimate, ttl)
	if err == nil && over {
		err = ai.ErrBudgetExhausted
	}
	return release, err
}

// aiRecorder writes each model call to ai_interactions.
type aiRecorder struct {
	s        *Server
	build    uuid.UUID
	who      aiActor
	provider string
}

func (rec aiRecorder) Record(ctx context.Context, it builder.Interaction) error {
	ctx = context.WithoutCancel(ctx) // a cancelled build still records what it sent
	msgs, err := json.Marshal(it.Request.Messages)
	if err != nil {
		return err
	}
	var resp *string
	var stop, model string
	var u ai.Usage
	if it.Response != nil {
		r := pii.Redact(it.Response.Text)
		resp, stop, model, u = &r, it.Response.StopReason, it.Response.Model, it.Response.Usage
	}
	errText := it.Err
	if rec.who.user != uuid.Nil {
		// A goal typed in chat: the prompt carries it and the answer may
		// repeat it, so the call keeps its tokens and what happened, as a
		// chat's own model calls do (F50). The build keeps the goal sealed
		// and its proposal; only a provider's error is kept.
		msgs, resp = []byte("[]"), nil
		if it.Outcome != "error" {
			errText = ""
		}
	}
	if model == "" {
		model = rec.s.AI.Provider.Model()
	}
	return db.InTenantTx(ctx, rec.s.Store.Pool, []uuid.UUID{rec.who.tenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO ai_interactions (id, tenant_id, build_id, round, kind, actor, provider, model, system_digest, messages,
			response, stop_reason, outcome, error, input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens, total_tokens)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NULLIF($12, ''), $13, NULLIF($14, ''), $15, $16, $17, $18, $19)`,
			uuid.Must(uuid.NewV7()), rec.who.tenant, rec.build, it.Round, it.Kind, rec.who.actor, rec.provider, model, it.SystemDigest, msgs,
			resp, stop, it.Outcome, pii.Redact(errText), u.InputTokens, u.OutputTokens, u.CacheCreationTokens, u.CacheReadTokens, u.Total())
		return err
	})
}

// aiContext reads what a prompt may carry: connections by name and
// connector, data tables by name with their columns' names and types
// (never rows), variables by name, active policies by name and summary,
// and workflows' latest definitions (the builder keeps only their
// structure). It never selects secrets, credentials (secret_ref) or
// variable values.
func aiContext(ctx context.Context, tx pgx.Tx, reg connector.Lookup, env string, skip *uuid.UUID) (builder.Context, error) {
	var c builder.Context
	rows, err := tx.Query(ctx, `SELECT environment, connector, name, status FROM connections
		WHERE ($1 = '' OR environment = $1) ORDER BY environment, connector, name LIMIT 200`, env)
	if err != nil {
		return c, err
	}
	c.Connections, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (builder.Connection, error) {
		var x builder.Connection
		return x, r.Scan(&x.Environment, &x.Connector, &x.Name, &x.Status)
	})
	if err != nil {
		return c, err
	}
	rows, err = tx.Query(ctx, `SELECT t.id, t.name, t.title, t.kept_by IS NOT NULL, c.name, c.type, c.required FROM data_tables t
		JOIN data_table_columns c ON c.table_id = t.id ORDER BY t.name, c.position LIMIT 2000`)
	if err != nil {
		return c, err
	}
	var last uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		var name, title string
		var kept bool
		var col builder.DataTableColumn
		if err := rows.Scan(&id, &name, &title, &kept, &col.Name, &col.Type, &col.Required); err != nil {
			rows.Close()
			return c, err
		}
		if id != last {
			c.Tables = append(c.Tables, builder.DataTable{Name: name, Title: title, Kept: kept})
			last = id
		}
		c.Tables[len(c.Tables)-1].Columns = append(c.Tables[len(c.Tables)-1].Columns, col)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return c, err
	}
	// Saved things by name and kind, never what they hold (saved objects
	// S3; build plan M6: not a title either, a saved person's being their
	// name).
	rows, err = tx.Query(ctx, `SELECT o.name, o.kind, COALESCE(k.name, ''), COALESCE(k.fields, '[]'::jsonb) FROM saved_objects o
		LEFT JOIN saved_kinds k ON k.id = o.kind_id
		WHERE o.person_id IS NULL AND o.archived_at IS NULL ORDER BY o.updated_at DESC LIMIT 200`)
	if err != nil {
		return c, err
	}
	for rows.Next() {
		var x builder.SavedThing
		var fields []saved.Field
		if err := rows.Scan(&x.Name, &x.Kind, &x.KindName, &fields); err != nil {
			rows.Close()
			return c, err
		}
		// The fields a run reads (saved_runs.go): never a sensitive one.
		for _, f := range fields {
			if f.NeverShare || f.Sensitive || f.Type == "file" || f.Type == "bank_account" {
				continue
			}
			key := f.Key
			if savedRunOwnField[key] {
				key = "field_" + key
			}
			x.Fields = append(x.Fields, key)
		}
		c.Saved = append(c.Saved, x)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return c, err
	}
	// Roles by how many hold them, never who.
	if err := tx.QueryRow(ctx, `SELECT count(DISTINCT m.user_id) FROM memberships m JOIN users u ON u.id = m.user_id WHERE u.status = 'active'`).Scan(&c.Members); err != nil {
		return c, err
	}
	rows, err = tx.Query(ctx, `SELECT m.role, count(DISTINCT m.user_id)::int FROM memberships m JOIN users u ON u.id = m.user_id
		WHERE u.status = 'active' GROUP BY m.role ORDER BY m.role LIMIT 100`)
	if err != nil {
		return c, err
	}
	c.Roles, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (builder.Role, error) {
		var x builder.Role
		return x, r.Scan(&x.Name, &x.Holders)
	})
	if err != nil {
		return c, err
	}
	rows, err = tx.Query(ctx, `SELECT environment, name FROM variables WHERE ($1 = '' OR environment = $1) ORDER BY environment, name LIMIT 500`, env)
	if err != nil {
		return c, err
	}
	c.Variables, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (builder.Variable, error) {
		var x builder.Variable
		return x, r.Scan(&x.Environment, &x.Name)
	})
	if err != nil {
		return c, err
	}
	// AI steps (decision 0050), when the business may use them: the
	// builder proposes one only then.
	if allowed, err := aiStepsAllowed(ctx, tx); err != nil {
		return c, err
	} else {
		c.AISteps = allowed
	}
	// The Schools area (decision 0046): on, the builder knows the record
	// and schools@1 are the business's.
	if err := tx.QueryRow(ctx, `SELECT COALESCE(bool_or(enabled), false) FROM school_settings`).Scan(&c.Schools); err != nil {
		return c, err
	}
	// The businesses linked to this one on Taskiem (business links L6):
	// names and roles only, for link@1 and the link trigger.
	rows, err = tx.Query(ctx, `SELECT name, role FROM taskiem_links_of() WHERE state = 'active' ORDER BY name LIMIT 200`)
	if err != nil {
		return c, err
	}
	c.Linked, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (builder.LinkedBusiness, error) {
		var x builder.LinkedBusiness
		return x, r.Scan(&x.Name, &x.Role)
	})
	if err != nil {
		return c, err
	}
	// The business's own workflows a template step may use (decision
	// 0048), with their interface.
	callable, err := runtime.CallableWorkflows(ctx, tx, reg)
	if err != nil {
		return c, err
	}
	for _, x := range callable {
		if skip != nil && x.ID == *skip {
			continue
		}
		c.CallableWorkflows = append(c.CallableWorkflows, builder.CallableWorkflow{ID: x.ID.String(), Name: x.Name, Inputs: x.Inputs, Outputs: x.Outputs, Effect: x.Effect.Words()})
	}
	// The business's published workflows a subflow step may run as a
	// child run (decision 0049): those started by hand or by another run,
	// with their inputs.
	rows, err = tx.Query(ctx, `SELECT w.id, w.name, v.definition->'inputs'->'schema' FROM workflows w
		JOIN workflow_versions v ON v.workflow_id = w.id AND v.version = w.active_version
		WHERE v.definition->'trigger'->>'type' IN ('manual', 'subflow') AND ($1::uuid IS NULL OR w.id <> $1) ORDER BY w.name LIMIT 100`, skip)
	if err != nil {
		return c, err
	}
	c.Startable, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (builder.StartableWorkflow, error) {
		var x builder.StartableWorkflow
		var id uuid.UUID
		var inputs []byte
		err := r.Scan(&id, &x.Name, &inputs)
		x.ID, x.Inputs = id.String(), inputs
		return x, err
	})
	if err != nil {
		return c, err
	}
	rows, err = tx.Query(ctx, `SELECT name, document FROM approval_policies WHERE state = 'active' ORDER BY name LIMIT 100`)
	if err != nil {
		return c, err
	}
	c.Policies, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (builder.Policy, error) {
		var x builder.Policy
		err := r.Scan(&x.Name, &x.Document)
		x.Summary = policySummary(x.Document)
		return x, err
	})
	if err != nil {
		return c, err
	}
	rows, err = tx.Query(ctx, `SELECT w.name, v.definition FROM workflows w
		JOIN LATERAL (SELECT definition FROM workflow_versions WHERE workflow_id = w.id ORDER BY version DESC LIMIT 1) v ON true
		WHERE $1::uuid IS NULL OR w.id <> $1 ORDER BY w.created_at DESC LIMIT 100`, skip)
	if err != nil {
		return c, err
	}
	c.Workflows, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (builder.ExistingWorkflow, error) {
		var x builder.ExistingWorkflow
		return x, r.Scan(&x.Name, &x.Definition)
	})
	return c, err
}

// policySummary describes who approves under a policy, without its
// conditions' constants.
func policySummary(doc []byte) string {
	pol, err := policy.Parse(doc)
	if err != nil {
		return "unreadable policy"
	}
	if pol.Description != "" {
		return pii.Redact(pol.Description)
	}
	var parts []string
	for i, r := range pol.Rules {
		var lv []string
		for _, l := range r.Levels {
			n := max(l.Count, 1)
			lv = append(lv, fmt.Sprintf("%d %s", n, l.Role))
		}
		s := fmt.Sprintf("rule %d: %s", i+1, strings.Join(lv, " then "))
		if r.When != "" {
			s += " (conditional)"
		}
		if r.StepUp != "" {
			s += ", step-up " + r.StepUp
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, "; ")
}

type aiBuildView struct {
	ID              uuid.UUID       `json:"id"`
	Status          string          `json:"status"`
	Stage           string          `json:"stage"`
	Error           *string         `json:"error"`
	Goal            string          `json:"goal"`
	Workflow        *uuid.UUID      `json:"workflow"`
	Environment     string          `json:"environment"`
	Provider        string          `json:"provider"`
	Model           string          `json:"model"`
	Proposal        json.RawMessage `json:"proposal"`
	CreatedBy       string          `json:"created_by"`
	CreatedAt       time.Time       `json:"created_at"`
	FinishedAt      *time.Time      `json:"finished_at"`
	SavedWorkflowID *uuid.UUID      `json:"saved_workflow_id"`
	SavedVersion    *int            `json:"saved_version"`
	TemplateID      *string         `json:"template_id"`
	Channel         string          `json:"channel"`
	// ReadBack is the proposal's workflow in plain steps, its tool after
	// them (the command, who may use it, what it asks and says back), as
	// the chat reads it back (Describe it, build plan M6).
	ReadBack []wdtext.Line `json:"read_back"`
}

func (s *Server) aiGetBuild(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var v aiBuildView
	var prop []byte
	err = s.tx(r, func(tx pgx.Tx) error {
		var sealed any
		if err := tx.QueryRow(r.Context(), `SELECT id, status, stage, error, goal, goal_sealed, workflow_id, environment, provider, model, proposal, actor, created_at,
			finished_at, saved_workflow_id, saved_version, template_id, channel FROM ai_builds WHERE id = $1 AND kind = 'workflow'`, id).
			Scan(&v.ID, &v.Status, &v.Stage, &v.Error, &v.Goal, &sealed, &v.Workflow, &v.Environment, &v.Provider, &v.Model, &prop, &v.CreatedBy,
				&v.CreatedAt, &v.FinishedAt, &v.SavedWorkflowID, &v.SavedVersion, &v.TemplateID, &v.Channel); err != nil {
			return err
		}
		env, ok := sealed.(map[string]any)
		if !ok || s.Store.PII == nil {
			if str, ok := sealed.(string); ok {
				v.Goal = str // [erased] already when it was sealed
			}
			return nil
		}
		// A goal typed in chat, sealed under its member: [erased] once
		// they are.
		goal, err := openText(r.Context(), s.Store.PII, tx, principalFrom(r.Context()).TenantID, env)
		if errors.Is(err, pii.ErrErased) {
			goal, err = pii.Erased, nil
		}
		if err != nil {
			return err
		}
		v.Goal, _ = goal.(string)
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if v.Status == "running" && time.Since(v.CreatedAt) > aiBuildTimeout+time.Minute {
		// The process running it stopped (a deploy, a crash) before it
		// finished: report it rather than leave the person waiting.
		msg := "the build was interrupted; start it again"
		v.Status, v.Error = "failed", &msg
	}
	v.ReadBack = []wdtext.Line{}
	if prop != nil {
		v.Proposal = prop
		except := uuid.Nil
		if v.Workflow != nil {
			except = *v.Workflow
		}
		// The tool with the command it would be given, and the companion
		// a recipe brings (review M6, 2).
		v.ReadBack = s.readBackOf(r.Context(), principalFrom(r.Context()).TenantID, prop, except, lang.EN)
	} else {
		v.Proposal = json.RawMessage("null")
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) aiInteractions(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	type row struct {
		Round        int             `json:"round"`
		Kind         string          `json:"kind"`
		Actor        string          `json:"actor"`
		Provider     string          `json:"provider"`
		Model        string          `json:"model"`
		SystemDigest string          `json:"system_digest"`
		Messages     json.RawMessage `json:"messages"`
		Response     *string         `json:"response"`
		StopReason   *string         `json:"stop_reason"`
		Outcome      string          `json:"outcome"`
		Error        *string         `json:"error"`
		Usage        ai.Usage        `json:"usage"`
		CreatedAt    time.Time       `json:"created_at"`
	}
	var out []row
	err = s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT round, kind, actor, provider, model, system_digest, messages, response, stop_reason, outcome, error,
			input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens, created_at FROM ai_interactions WHERE build_id = $1 ORDER BY created_at`, id)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
			var x row
			return x, r.Scan(&x.Round, &x.Kind, &x.Actor, &x.Provider, &x.Model, &x.SystemDigest, &x.Messages, &x.Response, &x.StopReason, &x.Outcome,
				&x.Error, &x.Usage.InputTokens, &x.Usage.OutputTokens, &x.Usage.CacheCreationTokens, &x.Usage.CacheReadTokens, &x.CreatedAt)
		})
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"interactions": nonNil(out)})
}

// aiSave saves a proposal as a draft version, by the person asking: a new
// workflow, or a new version of the workflow the build modified. It never
// publishes; publishing goes through the normal flow and its four-eyes
// rules, where the person who saved counts as the author.
func (s *Server) aiSave(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var req struct {
		Name string `json:"name,omitempty"`
		// Tables are the new data tables to make with the draft: the
		// proposal's, as the person reviewed them (changed or left out).
		Tables []tableReq `json:"tables,omitempty"`
		// Resolutions settle the conflicts a previous save reported, as
		// a canvas save's do.
		Resolutions map[string]wdmerge.Resolution `json:"resolutions,omitempty"`
	}
	if r.ContentLength != 0 {
		if err := decodeBody(r, &req); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	p := principalFrom(r.Context())
	var wf uuid.UUID
	var version int
	var doc []byte
	var rec *recipeInstall
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		wf, version, doc, rec, err = s.saveAIBuildTx(r.Context(), tx, p, id, req.Name, req.Resolutions, func(action, target string, detail map[string]any) error {
			return auditTx(r, tx, action, target, detail)
		})
		return err
	})
	var mc *mergeConflict
	if errors.As(err, &mc) {
		writeJSON(w, http.StatusConflict, map[string]any{"error": mc.Error(), "conflicts": mc.conflicts, "latest_version": mc.latest, "latest_digest": mc.digest})
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// The tables, after the draft: making one may provision the data
	// project, which no transaction can hold. One that fails is reported,
	// and the draft is saved either way.
	tables := make([]aiTableResult, 0, len(req.Tables))
	for _, t := range req.Tables {
		res := aiTableResult{Name: t.Name, Status: "created"}
		if !p.Can(PermTableEdit) {
			res.Status, res.Error = "skipped", "making tables needs table.edit: ask an owner or admin to create it on the Tables page"
		} else if _, err := s.newDataTable(r, p, t); err != nil {
			res.Status, res.Error = "failed", errorText(s, r, err)
			if errors.Is(err, errConflict) && strings.Contains(err.Error(), "already exists") {
				res.Status = "exists"
				res.Missing = s.tableMissing(r.Context(), p.TenantID, t.Name, t.Columns)
			}
		}
		tables = append(tables, res)
	}
	out := map[string]any{"id": wf, "version": version, "state": "draft", "ai_assisted": true,
		"problems": nonNil(s.checkFor(r, doc)), "tables": tables}
	if rec != nil {
		out["tool"] = rec
	}
	writeJSON(w, http.StatusCreated, out)
}

// aiTableResult is what became of a table saved with an AI draft.
type aiTableResult struct {
	Name   string `json:"name"`
	Status string `json:"status"` // created, exists, skipped or failed
	Error  string `json:"error,omitempty"`
	// Missing are the columns a table that exists already lacks.
	Missing []string `json:"missing,omitempty"`
}

// tableReqOf is a proposed table as the Tables page would send it.
func tableReqOf(t builder.TableSpec) tableReq {
	out := tableReq{Name: t.Name, Title: t.Title}
	for _, c := range t.Columns {
		out.Columns = append(out.Columns, columnReq{Name: c.Name, Title: c.Title, Type: c.Type, Required: c.Required, Personal: c.Personal})
	}
	return out
}

// errorText is the message the API would answer err with: the tables
// service's, or the general one.
func errorText(s *Server, r *http.Request, err error) string {
	rec := &bodyRecorder{header: http.Header{}}
	s.failTables(rec, r, err)
	var body struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(rec.body.Bytes(), &body) == nil && body.Error != "" {
		return body.Error
	}
	return "the table could not be made"
}

// bodyRecorder keeps an answer written for errorText.
type bodyRecorder struct {
	header http.Header
	body   bytes.Buffer
}

func (b *bodyRecorder) Header() http.Header         { return b.header }
func (b *bodyRecorder) Write(p []byte) (int, error) { return b.body.Write(p) }
func (b *bodyRecorder) WriteHeader(int)             {}

// saveAIBuildTx saves build id's proposal as a draft version by p: a new
// workflow (named name, or the definition's name), or the next version of
// the workflow the build modified. A version saved since the build read
// its base is kept: the proposal is merged onto it three ways, as a canvas
// save naming its parent_digest is (createVersion), and conflicts not
// settled by resolutions are a *mergeConflict. It never publishes. audit
// records in the caller's channel (the web app or WhatsApp).
func (s *Server) saveAIBuildTx(ctx context.Context, tx pgx.Tx, p *Principal, id uuid.UUID, name string, resolutions map[string]wdmerge.Resolution,
	audit func(action, target string, detail map[string]any) error) (uuid.UUID, int, []byte, *recipeInstall, error) {
	var rec *recipeInstall
	var wf uuid.UUID
	var version int
	var status, model, provider string
	var target *uuid.UUID
	var templateID *string
	var prop, base []byte
	if err := tx.QueryRow(ctx, `SELECT status, workflow_id, proposal, model, provider, template_id, base_digest FROM ai_builds WHERE id = $1 AND kind = 'workflow' FOR UPDATE`, id).
		Scan(&status, &target, &prop, &model, &provider, &templateID, &base); err != nil {
		return wf, 0, nil, nil, err
	}
	if status != "proposed" {
		return wf, 0, nil, nil, fmt.Errorf("%w: build is %s, not a proposal to save", errConflict, status)
	}
	var pr struct {
		Definition json.RawMessage `json:"definition"`
	}
	if err := json.Unmarshal(prop, &pr); err != nil || len(pr.Definition) == 0 {
		return wf, 0, nil, nil, fmt.Errorf("%w: the proposal has no definition to save", errConflict)
	}
	doc, err := canonical(pr.Definition)
	if err != nil {
		return wf, 0, nil, nil, err
	}
	if target != nil {
		wf = *target
		if err := tx.QueryRow(ctx, `SELECT 1 FROM workflows WHERE id = $1 FOR UPDATE`, wf).Scan(new(int)); err != nil {
			return wf, 0, nil, nil, err
		}
		if err := s.refuseGitManaged(ctx, tx, wf); err != nil {
			return wf, 0, nil, nil, err
		}
		var latest int
		var latestDigest []byte
		var latestDef []byte
		err := tx.QueryRow(ctx, `SELECT version, digest, definition FROM workflow_versions WHERE workflow_id = $1 ORDER BY version DESC LIMIT 1`, wf).
			Scan(&latest, &latestDigest, &latestDef)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return wf, 0, nil, nil, err
		}
		version = latest + 1
		if base != nil && latestDigest != nil && !bytes.Equal(base, latestDigest) {
			var baseDef []byte
			if err := tx.QueryRow(ctx, `SELECT definition FROM workflow_versions WHERE workflow_id = $1 AND digest = $2 ORDER BY version DESC LIMIT 1`, wf, base).
				Scan(&baseDef); err != nil {
				return wf, 0, nil, nil, err
			}
			out, conflicts, err := wdmerge.Merge(baseDef, doc, latestDef, resolutions)
			if err != nil {
				return wf, 0, nil, nil, fmt.Errorf("%w: %w", errBadRequest, err)
			}
			if len(conflicts) > 0 {
				return wf, 0, nil, nil, &mergeConflict{conflicts: conflicts, latest: latest, digest: hex.EncodeToString(latestDigest)}
			}
			if doc, err = canonical(out); err != nil {
				return wf, 0, nil, nil, err
			}
		}
	} else {
		name = strings.TrimSpace(name)
		if name == "" {
			var d struct {
				Name string `json:"name"`
			}
			_ = json.Unmarshal(doc, &d)
			name = d.Name
		}
		if name == "" {
			return wf, 0, nil, nil, fmt.Errorf("%w: name is required", errBadRequest)
		}
		if wf, err = s.createWorkflowTx(ctx, tx, p, name); err != nil {
			return wf, 0, nil, nil, err
		}
		version = 1
		if err := audit("workflow.create", wf.String(), map[string]any{"name": name, "ai_build": id.String()}); err != nil {
			return wf, 0, nil, nil, err
		}
	}
	// A tool drafted gets a free command, as a recipe installed does; its
	// own workflow's versions keep their word (review M6, 2).
	if doc, rec, err = s.freeDraftCommandTx(ctx, tx, p.TenantID, doc, wf); err != nil {
		return wf, 0, nil, nil, err
	}
	if err := insertVersionTx(ctx, tx, p.TenantID, wf, version, doc, nil, p.Actor(), ""); err != nil {
		return wf, 0, nil, nil, err
	}
	// A draft started from a recipe brings its companion, as installing
	// the recipe does.
	if rec != nil {
		if tpl, vals := draftRecipe(prop, rec.Command); tpl != nil {
			if rec.Companion, err = s.installCompanionTx(ctx, tx, p, tpl, vals, audit); err != nil {
				return wf, 0, nil, nil, err
			}
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE workflow_versions SET ai_build_id = $3, template_id = $4 WHERE workflow_id = $1 AND version = $2`, wf, version, id, templateID); err != nil {
		return wf, 0, nil, nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE ai_builds SET status = 'saved', saved_workflow_id = $2, saved_version = $3, saved_at = now() WHERE id = $1`, id, wf, version); err != nil {
		return wf, 0, nil, nil, err
	}
	detail := map[string]any{"build": id.String(), "ai_assisted": true, "co_author": "ai:" + model, "state": "draft"}
	if provider == "template" {
		// A template picked in chat, filled in without the model
		// (chatTemplateBuild).
		detail = map[string]any{"build": id.String(), "ai_assisted": false, "state": "draft"}
	}
	if templateID != nil {
		detail["template"] = *templateID
	}
	return wf, version, doc, rec, audit("ai.save", fmt.Sprintf("%s/%d", wf, version), detail)
}

// createWorkflowTx creates an empty workflow named name in p's tenant,
// within the plan's workflow limit.
func (s *Server) createWorkflowTx(ctx context.Context, tx pgx.Tx, p *Principal, name string) (uuid.UUID, error) {
	if err := s.checkCount(ctx, tx, p.TenantID, "max_workflows"); err != nil {
		return uuid.Nil, err
	}
	wf := uuid.Must(uuid.NewV7())
	_, err := tx.Exec(ctx, `INSERT INTO workflows (id, tenant_id, name, created_by, workspace_id)
		VALUES ($1, $2, $3, $4, (SELECT id FROM workspaces WHERE tenant_id = $2 ORDER BY created_at LIMIT 1))`, wf, p.TenantID, name, p.id())
	return wf, err
}
