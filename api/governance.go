package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/policy"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/engine/totp"
	"github.com/israel-duff/taskiem/engine/wd"
	"github.com/israel-duff/taskiem/engine/wdtext"
)

// Governance (spec 9.1): approval policies, delegation, step-up, and
// four-eyes on change.

// --- settings ---

type governance struct {
	// FourEyesPublish: publishing to, or promoting into, any environment
	// needs a second person.
	FourEyesPublish bool `json:"four_eyes_publish"`
	// FourEyesPublishEnvironments: when FourEyesPublish is off, the
	// environments that need one (spec 3.4): prod alone, typically.
	FourEyesPublishEnvironments []string `json:"four_eyes_publish_environments"`
	FourEyesPolicies            bool     `json:"four_eyes_policies"`
	// DefaultRetention keeps run payloads this long after a run ends when
	// its workflow sets no settings.retention (spec 9.4); empty is 90 days.
	DefaultRetention string `json:"default_retention"`
	// AISteps lets the business's workflows ask the AI model at run time
	// (decision 0050); on unless an owner turns it off. A request that
	// leaves it out keeps it as it is.
	AISteps   *bool      `json:"ai_steps,omitempty"`
	UpdatedBy string     `json:"updated_by,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

func governanceTx(ctx context.Context, tx pgx.Tx) (governance, error) {
	var g governance
	on := true
	g.AISteps = &on
	err := tx.QueryRow(ctx, `SELECT four_eyes_publish, four_eyes_publish_environments, four_eyes_policies, COALESCE(default_retention, ''), ai_steps, updated_by, updated_at FROM governance_settings`).
		Scan(&g.FourEyesPublish, &g.FourEyesPublishEnvironments, &g.FourEyesPolicies, &g.DefaultRetention, g.AISteps, &g.UpdatedBy, &g.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return governance{AISteps: &on, FourEyesPublishEnvironments: []string{}}, nil
	}
	return g, err
}

// approvalNeeded reports whether deploying to any of envs needs a second
// person.
func (g governance) approvalNeeded(envs ...string) bool {
	if g.FourEyesPublish {
		return true
	}
	for _, e := range envs {
		if slices.Contains(g.FourEyesPublishEnvironments, e) {
			return true
		}
	}
	return false
}

// publishNeedsApproval reports whether publishing a version needs a second
// person: whether any environment the publish deploys to (every ungated
// one, or those in only) does. A publish waits as a whole; an environment
// that takes versions by promotion is not among them, so making prod a
// promotion target lets dev and staging publish freely while prod needs
// its second person at promotion.
func publishNeedsApproval(ctx context.Context, tx pgx.Tx, g governance, only []string) (bool, error) {
	if g.FourEyesPublish {
		return true, nil
	}
	if len(g.FourEyesPublishEnvironments) == 0 {
		return false, nil
	}
	targets, err := deployTargets(ctx, tx, "")
	if err != nil {
		return false, err
	}
	if only != nil {
		targets = slices.DeleteFunc(targets, func(env string) bool { return !slices.Contains(only, env) })
	}
	return g.approvalNeeded(targets...), nil
}

// aiStepsAllowed reports whether the business lets its workflows ask the
// AI model (governance_settings.ai_steps, decision 0050).
func aiStepsAllowed(ctx context.Context, tx pgx.Tx) (bool, error) {
	g, err := governanceTx(ctx, tx)
	return g.AISteps == nil || *g.AISteps, err
}

func (s *Server) getGovernance(w http.ResponseWriter, r *http.Request) {
	var g governance
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		g, err = governanceTx(r.Context(), tx)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

// putGovernance changes the four-eyes settings. Only an owner may, and the
// change is audited with its before and after.
func (s *Server) putGovernance(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if !p.IsOwner() {
		notOwnerOut(w, p, "only an owner changes governance settings")
		return
	}
	var req governance
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.DefaultRetention != "" {
		if d, err := wd.ParseDuration(req.DefaultRetention); err != nil || d < 24*time.Hour {
			s.fail(w, r, fmt.Errorf("%w: default_retention is a duration of at least 1d, such as 30d", errBadRequest))
			return
		}
	}
	err := s.tx(r, func(tx pgx.Tx) error {
		before, err := governanceTx(r.Context(), tx)
		if err != nil {
			return err
		}
		if req.AISteps == nil {
			req.AISteps = before.AISteps
		}
		if req.FourEyesPublishEnvironments == nil {
			req.FourEyesPublishEnvironments = before.FourEyesPublishEnvironments
		}
		envs, err := knownEnvironments(r.Context(), tx, req.FourEyesPublishEnvironments)
		if err != nil {
			return err
		}
		req.FourEyesPublishEnvironments = envs
		if _, err := tx.Exec(r.Context(), `INSERT INTO governance_settings (tenant_id, four_eyes_publish, four_eyes_publish_environments, four_eyes_policies, default_retention, ai_steps, updated_by) VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, $7)
			ON CONFLICT (tenant_id) DO UPDATE SET four_eyes_publish = EXCLUDED.four_eyes_publish, four_eyes_publish_environments = EXCLUDED.four_eyes_publish_environments,
			  four_eyes_policies = EXCLUDED.four_eyes_policies, default_retention = EXCLUDED.default_retention, ai_steps = EXCLUDED.ai_steps, updated_by = EXCLUDED.updated_by, updated_at = now()`,
			p.TenantID, req.FourEyesPublish, req.FourEyesPublishEnvironments, req.FourEyesPolicies, req.DefaultRetention, *req.AISteps, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "governance.change", "", map[string]any{
			"before": map[string]any{"four_eyes_publish": before.FourEyesPublish, "four_eyes_publish_environments": before.FourEyesPublishEnvironments, "four_eyes_policies": before.FourEyesPolicies, "default_retention": before.DefaultRetention, "ai_steps": *before.AISteps},
			"after":  map[string]any{"four_eyes_publish": req.FourEyesPublish, "four_eyes_publish_environments": req.FourEyesPublishEnvironments, "four_eyes_policies": req.FourEyesPolicies, "default_retention": req.DefaultRetention, "ai_steps": *req.AISteps},
		})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, req)
}

// knownEnvironments returns envs sorted and without repeats, refusing a
// name that is not one of the business's environments.
func knownEnvironments(ctx context.Context, tx pgx.Tx, envs []string) ([]string, error) {
	out := slices.Clone(envs)
	slices.Sort(out)
	out = slices.Compact(out)
	for _, e := range out {
		var ok bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM environments WHERE name = $1)`, e).Scan(&ok); err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("%w: four_eyes_publish_environments names %q, which is not one of your environments", errBadRequest, e)
		}
	}
	return out, nil
}

// --- approval policies ---

type policyVersion struct {
	Name      string          `json:"name"`
	Version   int             `json:"version"`
	Document  json.RawMessage `json:"document"`
	State     string          `json:"state"`
	CreatedBy string          `json:"created_by"`
	CreatedAt time.Time       `json:"created_at"`
	DecidedBy *string         `json:"decided_by"`
	DecidedAt *time.Time      `json:"decided_at"`
}

const policyColumns = `name, version, document, state, created_by, created_at, decided_by, decided_at`

func (s *Server) listPolicies(w http.ResponseWriter, r *http.Request) {
	var out []policyVersion
	err := s.tx(r, func(tx pgx.Tx) error {
		// The active version of each policy, and versions waiting for approval.
		rows, err := tx.Query(r.Context(), `SELECT `+policyColumns+` FROM approval_policies WHERE state IN ('active', 'pending') ORDER BY name, version`)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[policyVersion])
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"policies": nonNil(out)})
}

func (s *Server) getPolicy(w http.ResponseWriter, r *http.Request) {
	var out []policyVersion
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT `+policyColumns+` FROM approval_policies WHERE name = $1 ORDER BY version DESC`, chi.URLParam(r, "name"))
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[policyVersion])
		if err == nil && len(out) == 0 {
			return pgx.ErrNoRows
		}
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"versions": out})
}

// taskiemPolicy reports whether name is an approval rule Taskiem keeps
// for a business (taskiem_payments, taskiem_withdrawals): who approves a
// payment or a withdrawal. Only Taskiem's own settings write one (security
// audit, finding AUTHZ-2): the policy routes and Git sync do not. A
// version Taskiem wrote that waits for a second person is still approved
// through decidePolicy.
func taskiemPolicy(name string) bool { return strings.HasPrefix(name, "taskiem_") }

// putPolicy saves a new version of a policy. With four-eyes on policy
// edits it waits for a second person; otherwise it is active at once. Runs
// already started keep the version they started with.
func (s *Server) putPolicy(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if !policy.ValidName(name) {
		s.fail(w, r, fmt.Errorf("%w: policy names are lower-case letters, digits and _", errBadRequest))
		return
	}
	if taskiemPolicy(name) {
		s.fail(w, r, fmt.Errorf("%w: Taskiem keeps the approval rules named taskiem_ (who approves payments and withdrawals): change them under Payments and Receive money", errForbidden))
		return
	}
	var req struct {
		Document json.RawMessage `json:"document"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if _, err := policy.Parse(req.Document); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": err.Error()})
		return
	}
	doc, err := canonical(req.Document)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var v int
	var state string
	err = s.tx(r, func(tx pgx.Tx) error {
		ctx := r.Context()
		g, err := governanceTx(ctx, tx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('policy:' || $1))`, name); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT COALESCE(max(version), 0) + 1 FROM approval_policies WHERE name = $1`, name).Scan(&v); err != nil {
			return err
		}
		state = "active"
		if g.FourEyesPolicies {
			state = "pending"
		} else if _, err := tx.Exec(ctx, `UPDATE approval_policies SET state = 'superseded' WHERE name = $1 AND state = 'active'`, name); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO approval_policies (tenant_id, name, version, document, state, created_by) VALUES ($1, $2, $3, $4, $5, $6)`,
			p.TenantID, name, v, doc, state, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "policy.write", fmt.Sprintf("%s/%d", name, v), map[string]any{"state": state})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"name": name, "version": v, "state": state})
}

// decidePolicy approves or rejects a pending policy version. The person who
// wrote it cannot approve it.
func (s *Server) decidePolicy(approve bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := chi.URLParam(r, "name")
		v, err := strconv.Atoi(chi.URLParam(r, "v"))
		if err != nil {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		p := principalFrom(r.Context())
		if p.UserID == uuid.Nil {
			writeErr(w, http.StatusForbidden, "policy changes are approved by people, not API keys")
			return
		}
		err = s.tx(r, func(tx pgx.Tx) error {
			ctx := r.Context()
			var state, author string
			if err := tx.QueryRow(ctx, `SELECT state, taskiem_actor_human(created_by) FROM approval_policies WHERE name = $1 AND version = $2 FOR UPDATE`, name, v).Scan(&state, &author); err != nil {
				return err
			}
			if state != "pending" {
				return fmt.Errorf("%w: version %d is %s", errConflict, v, state)
			}
			// The author is the person behind it, through any API key.
			if author == p.UserID.String() {
				return fmt.Errorf("%w: a policy change needs someone other than its author to approve it", errForbidden)
			}
			next := "rejected"
			if approve {
				next = "active"
				if _, err := tx.Exec(ctx, `UPDATE approval_policies SET state = 'superseded' WHERE name = $1 AND state = 'active'`, name); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(ctx, `UPDATE approval_policies SET state = $3, decided_by = $4, decided_at = now() WHERE name = $1 AND version = $2`, name, v, next, p.Actor()); err != nil {
				return err
			}
			return auditTx(r, tx, "policy."+map[bool]string{true: "approve", false: "reject"}[approve], fmt.Sprintf("%s/%d", name, v), nil)
		})
		if err != nil {
			s.fail(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"name": name, "version": v, "state": map[bool]string{true: "active", false: "rejected"}[approve]})
	}
}

// missingPolicies lists the approval policies a definition names that have
// no active version: publishing such a workflow would route nothing.
func missingPolicies(ctx context.Context, tx pgx.Tx, doc []byte) ([]problem, error) {
	def, err := wd.Load(doc)
	if err != nil {
		return nil, nil //nolint:nilerr // an invalid definition is reported by the definition checks
	}
	var out []problem
	var walk func([]*wd.Step) error
	walk = func(steps []*wd.Step) error {
		for _, st := range steps {
			if st.Approval != nil && st.Approval.Policy != "" {
				var ok bool
				if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM approval_policies WHERE name = $1 AND state = 'active')`, st.Approval.Policy).Scan(&ok); err != nil {
					return err
				}
				if !ok {
					out = append(out, problem{Path: "/steps/" + st.ID + "/config/policy", Message: fmt.Sprintf("approval policy %q has no active version", st.Approval.Policy)})
				}
			}
			for _, sub := range st.Children() {
				if err := walk(sub); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return out, walk(def.Steps)
}

// --- delegation ---

type delegation struct {
	ID        uuid.UUID  `json:"id"`
	FromUser  uuid.UUID  `json:"from_user"`
	FromEmail string     `json:"from_email"`
	ToUser    uuid.UUID  `json:"to_user"`
	ToEmail   string     `json:"to_email"`
	Roles     []string   `json:"roles"`
	StartsAt  time.Time  `json:"starts_at"`
	EndsAt    time.Time  `json:"ends_at"`
	Reason    string     `json:"reason"`
	CreatedAt time.Time  `json:"created_at"`
	RevokedAt *time.Time `json:"revoked_at"`
}

// listDelegations shows delegations from or to the caller; member admins
// see all of them.
func (s *Server) listDelegations(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var out []delegation
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT d.id, d.from_user, fu.email, d.to_user, tu.email, d.roles, d.starts_at, d.ends_at, d.reason, d.created_at, d.revoked_at
			FROM delegations d JOIN users fu ON fu.id = d.from_user JOIN users tu ON tu.id = d.to_user
			WHERE $1 OR d.from_user = $2 OR d.to_user = $2 ORDER BY d.created_at DESC LIMIT 200`, p.Can(PermMemberManage), p.UserID)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[delegation])
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"delegations": nonNil(out)})
}

// maxDelegation bounds how long a delegation can last (spec 9.1:
// delegation is explicit and time-boxed).
const maxDelegation = 90 * 24 * time.Hour

// createDelegation lets a member hand some of their approval roles to
// another member for a period, for leave or cover.
func (s *Server) createDelegation(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil {
		writeErr(w, http.StatusForbidden, "only people delegate")
		return
	}
	var req struct {
		To       string     `json:"to"` // email
		Roles    []string   `json:"roles"`
		StartsAt *time.Time `json:"starts_at"`
		EndsAt   time.Time  `json:"ends_at"`
		Reason   string     `json:"reason"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	start := time.Now()
	if req.StartsAt != nil {
		start = *req.StartsAt
	}
	switch {
	case len(req.Roles) == 0 || req.Reason == "":
		s.fail(w, r, fmt.Errorf("%w: roles and a reason are required", errBadRequest))
		return
	case !req.EndsAt.After(start) || req.EndsAt.Sub(start) > maxDelegation:
		s.fail(w, r, fmt.Errorf("%w: a delegation ends after it starts and lasts at most 90 days", errBadRequest))
		return
	}
	for _, role := range req.Roles {
		if !slices.Contains(p.Roles, role) {
			s.fail(w, r, fmt.Errorf("%w: you can only delegate roles you hold (%s)", errForbidden, role))
			return
		}
		if role == "owner" || role == "admin" {
			s.fail(w, r, fmt.Errorf("%w: delegation is for approval roles, not %s", errBadRequest, role))
			return
		}
	}
	id := uuid.Must(uuid.NewV7())
	err := s.tx(r, func(tx pgx.Tx) error {
		ctx := r.Context()
		var to uuid.UUID
		err := tx.QueryRow(ctx, `SELECT u.id FROM users u JOIN memberships m ON m.user_id = u.id WHERE lower(u.email) = lower($1) LIMIT 1`, req.To).Scan(&to)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w: %s is not a member", errBadRequest, req.To)
		}
		if err != nil {
			return err
		}
		if to == p.UserID {
			return fmt.Errorf("%w: delegate to someone else", errBadRequest)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO delegations (id, tenant_id, from_user, to_user, roles, starts_at, ends_at, reason, created_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`, id, p.TenantID, p.UserID, to, req.Roles, start, req.EndsAt, req.Reason, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "delegation.create", id.String(), map[string]any{"to": to, "roles": req.Roles, "starts_at": start, "ends_at": req.EndsAt, "reason": req.Reason})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (s *Server) revokeDelegation(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	err = s.tx(r, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `UPDATE delegations SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL AND ($2 OR from_user = $3)`,
			id, p.Can(PermMemberManage), p.UserID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return auditTx(r, tx, "delegation.revoke", id.String(), nil)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- TOTP step-up ---

// The TOTP secret is an encrypted secret of the tenant in a reserved
// environment, so it is protected like every other secret.
const identityEnv = "_identity"

func totpName(user uuid.UUID, pending bool) string {
	if pending {
		return "totp_pending_" + user.String()
	}
	return "totp_" + user.String()
}

// beginTOTP issues a new secret to enrol an authenticator app; it is used
// only once confirmed with a code from the app. It needs proof beyond the
// session (proveFactor), and does not replace an enrolled authenticator:
// that is removed first, with a current code.
func (s *Server) beginTOTP(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil {
		writeErr(w, http.StatusForbidden, "only people enrol")
		return
	}
	var proof factorProof
	if err := decodeOptional(r, &proof); err != nil {
		s.fail(w, r, err)
		return
	}
	if s.hasTOTP(r) {
		s.fail(w, r, errTOTPEnrolled)
		return
	}
	if !s.proveFactor(w, r, proof, "totp.setup") {
		return
	}
	secret, err := totp.NewSecret()
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if _, err := s.Vault.Put(r.Context(), p.TenantID, identityEnv, totpName(p.UserID, true), []byte(secret), p.Actor()); err != nil {
		s.fail(w, r, err)
		return
	}
	var email string
	_ = s.tx(r, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT email FROM users WHERE id = $1`, p.UserID).Scan(&email)
	})
	writeJSON(w, http.StatusOK, map[string]any{"secret": secret, "uri": totp.URI(secret, "Taskiem", email)})
}

func (s *Server) confirmTOTP(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var req struct {
		Code string `json:"code"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	ctx := r.Context()
	// An enrolled authenticator is never replaced here: only removed, with
	// a current code from it.
	if s.hasTOTP(r) {
		s.fail(w, r, errTOTPEnrolled)
		return
	}
	secret, err := s.Vault.Get(secrets.WithUse(ctx, secrets.Use{Kind: secrets.KindIdentity, Purpose: "totp.enrol", Actor: p.Actor()}), p.TenantID, identityEnv, totpName(p.UserID, true))
	if err != nil {
		s.fail(w, r, fmt.Errorf("%w: start enrolment first", errConflict))
		return
	}
	// Guesses at the pending secret are limited as guesses at an enrolled
	// one are (verifyTOTP): five, then one every three minutes.
	if !s.attempt(r.Context(), "totp-confirm:"+p.UserID.String(), totpWindow/totpMaxFailures, totpMaxFailures) {
		writeErr(w, http.StatusTooManyRequests, "too many wrong codes; wait a few minutes, or start again")
		return
	}
	step, ok := totp.Verify(secret, req.Code, time.Now(), 0)
	if !ok {
		writeErr(w, http.StatusUnprocessableEntity, "that code is not right; check the time on your device")
		return
	}
	if _, err := s.Vault.Put(ctx, p.TenantID, identityEnv, totpName(p.UserID, false), []byte(secret), p.Actor()); err != nil {
		s.fail(w, r, err)
		return
	}
	_ = s.Vault.Delete(ctx, p.TenantID, identityEnv, totpName(p.UserID, true), p.Actor())
	err = s.tx(r, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO member_mfa (tenant_id, user_id, totp_confirmed_at, totp_last_step) VALUES ($1, $2, now(), $3)
			ON CONFLICT (tenant_id, user_id) DO UPDATE SET totp_confirmed_at = now(), totp_last_step = EXCLUDED.totp_last_step`, p.TenantID, p.UserID, step); err != nil {
			return err
		}
		return auditTx(r, tx, "mfa.totp.enrol", p.UserID.String(), nil)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// TOTP guessing: after totpMaxFailures wrong codes within totpWindow, codes
// are refused for totpWindow. Six digits are a million codes, and three are
// valid at any moment, so without a limit they fall to patience.
const (
	totpMaxFailures = 5
	totpWindow      = 15 * time.Minute
)

var errTOTPLocked = errors.New("too many wrong authenticator codes; try again in 15 minutes")

// verifyTOTP checks a member's code, once: the time step is recorded so the
// same code cannot be replayed. Wrong codes are counted and audited; past
// the limit it returns errTOTPLocked without looking at the code.
func (s *Server) verifyTOTP(ctx context.Context, tenant, user uuid.UUID, code string) (bool, error) {
	secret, err := s.Vault.Get(secrets.WithUse(ctx, secrets.Use{Kind: secrets.KindIdentity, Purpose: "totp.verify", Actor: user.String()}), tenant, identityEnv, totpName(user, false))
	if errors.Is(err, secrets.ErrNotFound) {
		return false, nil // not enrolled
	}
	if err != nil {
		return false, err
	}
	ok, locked := false, false
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var last int64
		err := tx.QueryRow(ctx, `SELECT totp_last_step, (totp_locked_until > now()) IS TRUE FROM member_mfa
			WHERE user_id = $1 AND totp_confirmed_at IS NOT NULL FOR UPDATE`, user).Scan(&last, &locked)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil || locked {
			return err
		}
		step, good := totp.Verify(secret, code, time.Now(), last)
		if good {
			ok = true
			_, err = tx.Exec(ctx, `UPDATE member_mfa SET totp_last_step = $2, totp_failures = 0, totp_failed_since = NULL WHERE user_id = $1`, user, step)
			return err
		}
		// Count the failure in the current window, and lock at the limit.
		var failures int
		if err := tx.QueryRow(ctx, `UPDATE member_mfa SET
			totp_failures = CASE WHEN totp_failed_since > now() - $2::interval THEN totp_failures + 1 ELSE 1 END,
			totp_failed_since = CASE WHEN totp_failed_since > now() - $2::interval THEN totp_failed_since ELSE now() END
			WHERE user_id = $1 RETURNING totp_failures`, user, totpWindow.String()).Scan(&failures); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', $2, 'mfa.totp.fail', $2, jsonb_build_object('failures', $3::int))`,
			tenant, user.String(), failures); err != nil {
			return err
		}
		if failures < totpMaxFailures {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE member_mfa SET totp_locked_until = now() + $2::interval, totp_failures = 0, totp_failed_since = NULL WHERE user_id = $1`,
			user, totpWindow.String()); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', $2, 'mfa.totp.locked', $2, jsonb_build_object('minutes', $3::int))`,
			tenant, user.String(), int(totpWindow.Minutes()))
		return err
	})
	if err == nil && locked {
		err = errTOTPLocked
	}
	return ok, err
}

// totpRefused answers a refused code: locked out, or simply wrong.
func (s *Server) totpRefused(w http.ResponseWriter, r *http.Request, err error, wrong map[string]any) {
	switch {
	case errors.Is(err, errTOTPLocked):
		writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": err.Error(), "step_up": "totp"})
	case err != nil:
		s.fail(w, r, err)
	default:
		writeJSON(w, http.StatusForbidden, wrong)
	}
}

func (s *Server) removeTOTP(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var req struct {
		Code string `json:"code"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	ok, err := s.verifyTOTP(r.Context(), p.TenantID, p.UserID, req.Code)
	if err != nil || !ok {
		s.totpRefused(w, r, err, map[string]any{"error": "a current code is needed to remove the authenticator"})
		return
	}
	_ = s.Vault.Delete(r.Context(), p.TenantID, identityEnv, totpName(p.UserID, false), p.Actor())
	err = s.tx(r, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `UPDATE member_mfa SET totp_confirmed_at = NULL WHERE user_id = $1`, p.UserID); err != nil {
			return err
		}
		return auditTx(r, tx, "mfa.totp.remove", p.UserID.String(), nil)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

var errTOTPEnrolled = fmt.Errorf("%w: an authenticator is already enrolled; remove it with a current code first", errConflict)

// hasTOTP reports whether the caller has an authenticator enrolled.
func (s *Server) hasTOTP(r *http.Request) bool {
	p := principalFrom(r.Context())
	var ok bool
	_ = s.tx(r, func(tx pgx.Tx) error {
		ok = s.totpEnrolled(r.Context(), tx, p.UserID)
		return nil
	})
	return ok
}

func (s *Server) totpEnrolled(ctx context.Context, tx pgx.Tx, user uuid.UUID) bool {
	var ok bool
	_ = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM member_mfa WHERE user_id = $1 AND totp_confirmed_at IS NOT NULL)`, user).Scan(&ok)
	return ok
}

// --- four-eyes publishing ---

type publishRequest struct {
	WorkflowID  uuid.UUID `json:"workflow_id"`
	Workflow    string    `json:"workflow"`
	Version     int       `json:"version"`
	RequestedBy uuid.UUID `json:"requested_by"`
	RequestedAt time.Time `json:"requested_at"`
	Status      string    `json:"status"`
	// Changes is what publishing it changes, in plain words: from the
	// version live in prod, else the one before it (wdtext.Changes).
	Changes []string `json:"changes,omitempty" db:"-"`
}

func (s *Server) listPublishRequests(w http.ResponseWriter, r *http.Request) {
	var out []publishRequest
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT q.workflow_id, w.name, q.version, q.requested_by, q.requested_at, q.status
			FROM publish_requests q JOIN workflows w ON w.id = q.workflow_id WHERE q.status = 'pending' ORDER BY q.requested_at`)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[publishRequest])
		if err != nil {
			return err
		}
		reg := s.changesRegistry(r.Context())
		for i, q := range out {
			var def, was []byte
			if err := tx.QueryRow(r.Context(), `SELECT v.definition, COALESCE(
				  (SELECT p.definition FROM deployments d JOIN workflow_versions p ON p.workflow_id = d.workflow_id AND p.version = d.version
				    WHERE d.workflow_id = v.workflow_id AND d.environment = 'prod'),
				  (SELECT p.definition FROM workflow_versions p WHERE p.workflow_id = v.workflow_id AND p.version = v.version - 1))
				FROM workflow_versions v WHERE v.workflow_id = $1 AND v.version = $2`, q.WorkflowID, q.Version).Scan(&def, &was); err != nil {
				return err
			}
			out[i].Changes = wdtext.Changes(was, def, reg, lang.EN)
		}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"requests": nonNil(out)})
}

// decidePublish approves or rejects a pending publish. The person who asked
// to publish, or who wrote the version, cannot approve it.
func (s *Server) decidePublish(approve bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		wf, v, err := versionParams(r)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		p := principalFrom(r.Context())
		if p.UserID == uuid.Nil {
			writeErr(w, http.StatusForbidden, "publishing is approved by people, not API keys")
			return
		}
		var req struct {
			Comment string `json:"comment"`
			// Passkey confirms approving a version that sends money out:
			// an owner's (moneyguard.go).
			stepUpProof
		}
		_ = decodeBody(r, &req)
		if approve {
			var ok bool
			if r, ok = s.ownerPublishProof(w, r, req.stepUpProof, wf, v, false); !ok {
				return
			}
		}
		var d publishDecision
		err = s.tx(r, func(tx pgx.Tx) error {
			var err error
			d, err = s.decidePublishTx(r, tx, p.TenantID, wf, v, p.UserID, approve, req.Comment, func(action string, detail map[string]any) error {
				return auditTx(r, tx, action, fmt.Sprintf("%s/%d", wf, v), detail)
			})
			return err
		})
		if errors.Is(err, errOwnerPublishes) {
			s.refuseOwnerPublish(w, r, wf, v)
			return
		}
		s.answerPublishDecision(w, r, p.TenantID, wf, v, approve, d, err)
	}
}

// publishDecision is what deciding a publish request came to.
type publishDecision struct {
	probs     []problem
	published bool
}

// changeFloor is the version env already has, for four-eyes: deploying
// version v of wf there brings every version above the floor, up to and
// including v, and a second person is second to all of them. A later
// small edit by someone else does not make an earlier change theirs.
//
// The floor is the version env runs now, when that is below v. An
// environment that runs nothing has no floor: every version up to v is
// new to it. Going back (env runs a higher version) to a version env
// has run before brings that version alone; to one it has never run, it
// brings everything since the highest version below v it has run
// (deployment_versions).
func changeFloor(ctx context.Context, tx pgx.Tx, wf uuid.UUID, env string, v int) (int, error) {
	cur, err := deployedVersion(ctx, tx, wf, env)
	if err != nil || cur == 0 {
		return 0, err
	}
	if cur < v {
		return cur, nil
	}
	var floor int
	err = tx.QueryRow(ctx, `SELECT CASE WHEN EXISTS (SELECT 1 FROM deployment_versions WHERE workflow_id = $1 AND environment = $2 AND version = $3) THEN $3 - 1
		ELSE COALESCE((SELECT max(version) FROM deployment_versions WHERE workflow_id = $1 AND environment = $2 AND version < $3), 0) END`, wf, env, v).Scan(&floor)
	return floor, err
}

// changeSpans is, in SQL, every version a deploy of wf's versions above
// floor ($2), up to and including v ($3), brings to an environment:
// those versions of wf ($1) itself, and for each of the business's own
// workflows one of them runs as a step (workflow_template_pins, which
// name every such workflow at any depth), every version of that workflow
// above the one wf's floor version kept, up to and including the one
// kept now. With no floor, or where the floor version kept none of it,
// that is every version of it up to the one kept now. The version kept
// now always counts, though the floor kept the same.
//
// A later small edit by someone else does not make an earlier change
// theirs, in the workflow or in one it runs as a step: prod has neither
// until this deploy.
const changeSpans = `WITH kept AS (
	  SELECT DISTINCT CASE WHEN p.source_version IS NOT NULL THEN p.template_id::uuid END AS workflow_id, p.source_version AS upto
	    FROM workflow_template_pins p
	   WHERE p.workflow_id = $1 AND p.version > $2 AND p.version <= $3 AND p.source_version IS NOT NULL
	     AND p.template_id ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$'
	), spans AS (
	  SELECT $1::uuid AS workflow_id, $2::int AS above, $3::int AS upto
	  UNION ALL
	  SELECT k.workflow_id, LEAST(COALESCE((SELECT b.source_version FROM workflow_template_pins b
	            WHERE b.workflow_id = $1 AND b.version = $2 AND b.template_id = k.workflow_id::text), 0), k.upto - 1), k.upto
	    FROM kept k
	), parts AS (
	  SELECT c.workflow_id, c.version, c.created_by, c.makers, c.maker_unknown
	    FROM spans s JOIN workflow_versions c ON c.workflow_id = s.workflow_id AND c.version > s.above AND c.version <= s.upto
	) `

// versionAuthors are the people behind the versions a deploy of wf's
// versions above floor, up to and including v, brings (changeSpans), for
// four-eyes: whoever wrote each and the members behind its Git commits,
// in wf itself and in each of the business's own workflows it runs as a
// step. What a version runs as a step is part of what it does, so
// whoever wrote any of that step's workflow since the environment last
// took it is no second person. An author is the person behind any API
// key.
func versionAuthors(ctx context.Context, tx pgx.Tx, wf uuid.UUID, floor, v int) ([]string, error) {
	rows, err := tx.Query(ctx, changeSpans+`SELECT taskiem_actor_human(created_by)::text FROM parts WHERE taskiem_actor_human(created_by) IS NOT NULL
		UNION
		SELECT m::text FROM parts, unnest(makers) AS m`, wf, floor, v)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// versionMakerUnknown reports whether Taskiem cannot tell everyone who
// made the versions a deploy of wf's versions above floor, up to and
// including v, brings (changeSpans): one of them came from Git with a
// maker who is no member (maker_unknown); or a version of wf keeps one of
// the business's workflows as a copy with no version (a pin written
// before pins named versions), or as a version that is gone, whose
// authors are not recorded. Naming no author is not having none: one
// person alone is then no second person (promote). A publish request
// already takes two different people, whoever asked and whoever
// approves.
func versionMakerUnknown(ctx context.Context, tx pgx.Tx, wf uuid.UUID, floor, v int) (bool, error) {
	var unknown bool
	err := tx.QueryRow(ctx, changeSpans+`SELECT EXISTS (SELECT 1 FROM parts WHERE maker_unknown)
		OR EXISTS (SELECT 1 FROM kept k WHERE NOT EXISTS (SELECT 1 FROM workflow_versions c WHERE c.workflow_id = k.workflow_id AND c.version = k.upto))
		OR EXISTS (SELECT 1 FROM workflow_template_pins p
		   WHERE p.workflow_id = $1 AND p.version > $2 AND p.version <= $3 AND p.source_version IS NULL
		     AND p.template_id ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$')`, wf, floor, v).Scan(&unknown)
	return unknown, err
}

// publishFloor is changeFloor for a publish, which deploys to every
// ungated environment at once: the lowest floor among those that need a
// second person.
func publishFloor(ctx context.Context, tx pgx.Tx, g governance, wf uuid.UUID, v int) (int, error) {
	targets, err := deployTargets(ctx, tx, "")
	if err != nil {
		return 0, err
	}
	floor := v - 1
	for _, env := range targets {
		if !g.approvalNeeded(env) {
			continue
		}
		f, err := changeFloor(ctx, tx, wf, env, v)
		if err != nil {
			return 0, err
		}
		floor = min(floor, f)
	}
	return floor, nil
}

// decidePublishTx decides the pending request to publish version v of wf
// in tenant (in scope in tx) as approver, a person; audit records each
// step in the tenant's chain.
func (s *Server) decidePublishTx(r *http.Request, tx pgx.Tx, tenant, wf uuid.UUID, v int, approver uuid.UUID, approve bool, comment string,
	audit func(action string, detail map[string]any) error) (publishDecision, error) {
	ctx := r.Context()
	var d publishDecision
	var requester uuid.UUID
	var status string
	var def []byte
	if err := tx.QueryRow(ctx, `SELECT q.requested_by, q.status, v.definition FROM publish_requests q
		JOIN workflow_versions v ON v.workflow_id = q.workflow_id AND v.version = q.version
		WHERE q.workflow_id = $1 AND q.version = $2 FOR UPDATE OF q`, wf, v).Scan(&requester, &status, &def); err != nil {
		return d, err
	}
	if status != "pending" {
		return d, fmt.Errorf("%w: the request is %s", errConflict, status)
	}
	if approve {
		// What publishing would keep of the business's workflows is kept
		// now, so their authors are counted below.
		if err := pinForPublish(ctx, tx, tenant, wf, v, def); err != nil {
			return d, err
		}
	}
	// Every version since the one running comes with this one.
	g, err := governanceTx(ctx, tx)
	if err != nil {
		return d, err
	}
	floor, err := publishFloor(ctx, tx, g, wf, v)
	if err != nil {
		return d, err
	}
	authors, err := versionAuthors(ctx, tx, wf, floor, v)
	if err != nil {
		return d, err
	}
	if requester == approver || slices.Contains(authors, approver.String()) {
		return d, fmt.Errorf("%w: publishing needs a second person: not whoever asked, nor an author of the version, of a version since the one running, or of a workflow it runs as a step", errForbidden)
	}
	next := "rejected"
	if approve {
		next = "approved"
		by := approver
		var digest string
		var err error
		if d.probs, digest, d.published, err = s.publishTx(ctx, tx, tenant, wf, v, &by, ""); err != nil {
			return d, err
		}
		if err := audit("workflow.publish", map[string]any{"digest": digest, "requested_by": requester}); err != nil {
			return d, err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE publish_requests SET status = $3, decided_by = $4, decided_at = now(), comment = NULLIF($5, '') WHERE workflow_id = $1 AND version = $2`,
		wf, v, next, approver, comment); err != nil {
		return d, err
	}
	return d, audit("publish_request."+map[bool]string{true: "approve", false: "reject"}[approve], map[string]any{"comment": comment})
}

// answerPublishDecision answers a publish decision and does what follows
// it outside the transaction.
func (s *Server) answerPublishDecision(w http.ResponseWriter, r *http.Request, tenant, wf uuid.UUID, v int, approve bool, d publishDecision, err error) {
	if errors.Is(err, errInvalid) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "definition is not valid", "problems": d.probs})
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.repairsAfterDeploy(r.Context(), tenant, wf) // an accepted repair waiting for this decision
	out := map[string]any{"id": wf, "version": v, "state": map[bool]string{true: "published", false: "draft"}[approve]}
	if d.published {
		if g := s.proposeToGit(r, wf, v); g != nil {
			out["git"] = g
		}
	}
	writeJSON(w, http.StatusOK, out)
}
