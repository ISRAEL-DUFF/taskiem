package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/saved"
)

type approvalItem struct {
	RunID  uuid.UUID `json:"run_id"`
	StepID string    `json:"step_id"`
	// StepName is the step's name in the workflow (its id when it has none).
	StepName    string  `json:"step_name"`
	Workflow    string  `json:"workflow"`
	Environment string  `json:"environment"`
	Role        *string `json:"role"`
	Required    int     `json:"required"`
	Approvals   int     `json:"approvals"`
	Level       int     `json:"level"`  // 1-based
	Levels      int     `json:"levels"` // 1 without a policy
	StepUp      *string `json:"step_up"`
	Policy      *string `json:"policy"`
	// OnBehalfOf names whose delegated role makes this approval yours.
	OnBehalfOf *string `json:"on_behalf_of,omitempty"`
	// SoleApprover: nobody else can decide it, so the caller may approve
	// even what they made (a one-person business, N0-1).
	SoleApprover bool       `json:"sole_approver"`
	RequestedAt  time.Time  `json:"requested_at"`
	TimeoutAt    *time.Time `json:"timeout_at"`
	Subject      any        `json:"subject"`
	// FirstPayment: the subject names a bank account this business has not
	// paid before (prod only; docs/money-log.md#accounts-paid).
	FirstPayment bool `json:"first_payment,omitempty"`
	// NotYours says why the caller cannot decide it, though it is listed
	// for their role: they asked for it, or made what it runs. "" when they
	// can.
	NotYours string `json:"not_yours,omitempty"`
	// AskedBy is who started the run, "Obi (operator)"; "" when it started
	// by itself.
	AskedBy string `json:"asked_by,omitempty"`
	// maker: the caller asked for it or made what it runs, so whether they
	// can decide it is asked (CheckVote).
	maker bool
}

// listApprovals is the caller's inbox: open approvals for a role they hold
// (or naming no role, or delegated to them by someone who still holds it)
// that they have not decided yet. Approvers see the
// subject opened: it is what they are deciding on, and what is recorded
// with their decision.
func (s *Server) listApprovals(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil || !p.mayDecideAny() {
		writeJSON(w, http.StatusOK, map[string]any{"approvals": []approvalItem{}})
		return
	}
	var out []approvalItem
	err := s.tx(r, func(tx pgx.Tx) error {
		ctx := r.Context()
		var raws [][]byte
		var err error
		if out, raws, err = s.openApprovalsTx(ctx, tx, p); err != nil {
			return err
		}
		for i, raw := range raws {
			var v any
			if len(raw) > 0 {
				if err := json.Unmarshal(raw, &v); err != nil {
					return err
				}
			}
			opened, err := pii.Open(ctx, s.Store.PII, tx, p.TenantID, v, pii.Taint{})
			if err != nil {
				return err
			}
			out[i].Subject = opened
			if out[i].FirstPayment, err = s.firstPayment(ctx, tx, p.TenantID, out[i].Environment, opened); err != nil {
				return err
			}
			out[i].Subject = maskSubjectAccounts(opened)
			if out[i].AskedBy, err = runAsker(ctx, tx, p.TenantID, out[i].RunID); err != nil {
				return err
			}
			if out[i].NotYours, err = s.notYoursTx(ctx, tx, p, out[i]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"approvals": nonNil(out)})
}

// notYoursTx is why p may not decide a, listed for their role though they
// asked for it or made what it runs; "" when they may. Every place that
// offers Approve asks first, so nobody is offered what is then refused.
func (s *Server) notYoursTx(ctx context.Context, tx pgx.Tx, p *Principal, a approvalItem) (string, error) {
	if !a.maker {
		return "", nil
	}
	return s.voteRefusedTx(ctx, tx, p, a.RunID, a.StepID)
}

// voteRefusedTx is why an approval of p's would be refused; "" when it
// would not be for who they are.
func (s *Server) voteRefusedTx(ctx context.Context, tx pgx.Tx, p *Principal, run uuid.UUID, step string) (string, error) {
	roles, err := orderVoteRolesTx(ctx, tx, p, run, step)
	if err != nil {
		return "", err
	}
	err = s.Store.CheckVoteTx(ctx, tx, runtime.RunRef{ID: run, TenantID: p.TenantID}, step,
		runtime.Vote{UserID: p.UserID, Roles: roles, Decision: "approved", Channel: "web"})
	switch {
	case errors.Is(err, runtime.ErrNotAllowed):
		return upperFirst(strings.TrimSuffix(err.Error(), ": "+runtime.ErrNotAllowed.Error())), nil
	case err == nil || errors.Is(err, runtime.ErrApprovalClosed) || errors.Is(err, runtime.ErrNotFound):
		return "", nil
	}
	return "", err
}

// firstPayment reports whether an approval's subject names a bank account
// the business has never paid: only in prod, where payouts are remembered.
func (s *Server) firstPayment(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, env string, subject any) (bool, error) {
	subjects, ok := s.Store.PII.(moneylog.Subjects)
	if !ok || env != "prod" {
		return false, nil
	}
	// One account (a supplier's payment), or a list's (riders' weekly pay,
	// pay a list): a first payment when any of them is.
	type acct struct{ number, bank string }
	var list []acct
	if a, b := moneylog.SubjectAccount(subject); a != "" {
		list = append(list, acct{a, b})
	}
	if m, ok := subject.(map[string]any); ok {
		if xs, ok := m["accounts"].([]any); ok {
			for _, x := range xs {
				if a, b := moneylog.SubjectAccount(x); a != "" && len(list) < 200 {
					list = append(list, acct{a, b})
				}
			}
		}
	}
	for _, a := range list {
		paid, known, err := moneylog.PaidBefore(ctx, tx, subjects, tenant, a.number, a.bank)
		if err != nil {
			return false, err
		}
		if known && !paid {
			return true, nil
		}
	}
	return false, nil
}

// maskSubjectAccounts shows an approval's subject with its account
// numbers masked to their last four digits, as payments show them; a
// list of accounts as how many there are.
func maskSubjectAccounts(subject any) any {
	m, ok := subject.(map[string]any)
	if !ok {
		return subject
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	if a, _ := moneylog.SubjectAccount(m); a != "" {
		for _, k := range []string{"account_number", "nuban"} {
			if _, ok := out[k]; ok {
				out[k] = saved.Masked(moneylog.AccountDigits(fmt.Sprint(out[k])))
			}
		}
	}
	if xs, ok := out["accounts"].([]any); ok {
		out["accounts"] = len(xs)
	}
	return out
}

// openApprovalsTx are the approvals waiting for p to decide (the
// Approvals page, and the bell's Waiting for you), with their sealed
// subjects.
func (s *Server) openApprovalsTx(ctx context.Context, tx pgx.Tx, p *Principal) ([]approvalItem, [][]byte, error) {
	return s.openApprovalsExceptTx(ctx, tx, p, false)
}

// openApprovalsExceptTx is openApprovalsTx, leaving out the shop's own
// order steps when noShopOrders (the Taskiem chat's alerts on a busy day
// of orders: those are worked in the Orders tab, and read here only to be
// left out they would cost a read each).
func (s *Server) openApprovalsExceptTx(ctx context.Context, tx pgx.Tx, p *Principal, noShopOrders bool) ([]approvalItem, [][]byte, error) {
	var out []approvalItem
	// One limited to places is asked about their places' orders only.
	mine, err := myPlacesTx(ctx, tx, p)
	if err != nil {
		return nil, nil, err
	}
	// The caller's roles, and roles delegated to them now.
	rows, err := tx.Query(ctx, `SELECT a.run_id, a.step_id, taskiem_step_name(wv.definition, a.step_id), w.name, r.environment, a.role, a.required,
			(SELECT count(*) FROM approval_decisions d WHERE d.run_id = a.run_id AND d.step_id = a.step_id AND d.level = a.level AND d.decision = 'approved')::int,
			a.level + 1, COALESCE(jsonb_array_length(a.levels), 1), a.step_up, a.policy,
			CASE WHEN a.role IS NULL OR a.role = ANY ($1) OR 'owner' = ANY ($1) THEN NULL ELSE
			  (SELECT u.email FROM delegations g JOIN users u ON u.id = g.from_user WHERE g.to_user = $2 AND a.role = ANY (g.roles)
			     AND g.revoked_at IS NULL AND g.starts_at <= now() AND g.ends_at > now()
			     AND EXISTS (SELECT 1 FROM memberships m WHERE m.user_id = g.from_user AND m.role IN (a.role, 'owner')) ORDER BY g.created_at LIMIT 1) END,
			COALESCE((a.constraints->>'forbid_sole_approver')::boolean, false) = false AND taskiem_sole_approver(a.role, $2),
			a.requested_at, a.timeout_at, a.subject, ($3 AND `+fmt.Sprintf(shopOrderStep, "r", "a")+`),
			COALESCE($2::text IN (taskiem_actor_human(r.started_by), taskiem_actor_human(wv.created_by), taskiem_actor_human(wv.published_by::text))
			  OR $2::text = ANY (wv.makers::text[]), false)
		FROM approvals a JOIN runs r ON r.id = a.run_id JOIN workflows w ON w.id = r.workflow_id
		JOIN workflow_versions wv ON wv.workflow_id = r.workflow_id AND wv.version = r.version
		WHERE a.status = 'open' AND (a.role IS NULL OR a.role = ANY ($1) OR 'owner' = ANY ($1) OR ($3 AND `+fmt.Sprintf(shopOrderStep, "r", "a")+`) OR EXISTS (SELECT 1 FROM delegations g WHERE g.to_user = $2 AND a.role = ANY (g.roles)
		    AND g.revoked_at IS NULL AND g.starts_at <= now() AND g.ends_at > now()
		    AND EXISTS (SELECT 1 FROM memberships m WHERE m.user_id = g.from_user AND m.role IN (a.role, 'owner'))))
		  AND NOT EXISTS (SELECT 1 FROM approval_decisions d WHERE d.run_id = a.run_id AND d.step_id = a.step_id AND d.level = a.level AND d.user_id = $2)
		  AND NOT ($4 AND `+fmt.Sprintf(shopOrderStep, "r", "a")+`)
		  AND NOT ($5::uuid[] IS NOT NULL AND EXISTS (SELECT 1 FROM storefront_orders o WHERE o.run_id = a.run_id
		                                                AND o.place_id IS NOT NULL AND NOT o.place_id = ANY ($5)))
		  -- An order for delivery nobody took out, or finished already, is
		  -- not waiting for a yes (order_finish.go).
		  AND NOT (a.step_id IN ('done', 'done_paid') AND `+fmt.Sprintf(shopOrderStep, "r", "a")+`
		           AND EXISTS (SELECT 1 FROM storefront_orders o WHERE o.tenant_id = a.tenant_id AND o.run_id = a.run_id AND (o.status = 'completed' OR `+notOutSQL+`)))
		ORDER BY a.requested_at`, p.Roles, p.UserID, p.Can(PermOrders) && !p.Can(PermApprovalDecide), noShopOrders, mine)
	if err != nil {
		return nil, nil, err
	}
	var raws [][]byte
	for rows.Next() {
		var it approvalItem
		var subj []byte
		var shop bool
		if err := rows.Scan(&it.RunID, &it.StepID, &it.StepName, &it.Workflow, &it.Environment, &it.Role, &it.Required, &it.Approvals,
			&it.Level, &it.Levels, &it.StepUp, &it.Policy, &it.OnBehalfOf, &it.SoleApprover, &it.RequestedAt, &it.TimeoutAt, &subj, &shop, &it.maker); err != nil {
			return nil, nil, err
		}
		// A delegation needs approval.decide; a business role decides
		// only the approvals naming it; working the orders, the shop's
		// order steps.
		if !p.Can(PermApprovalDecide) && (it.OnBehalfOf != nil || !p.mayDecide(it.Role)) && !shop {
			continue
		}
		out = append(out, it)
		raws = append(raws, subj)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return out, raws, nil
}

type decideReq struct {
	Decision string `json:"decision"` // approved | rejected
	Comment  string `json:"comment,omitempty"`
	// TOTP is a code from the approver's authenticator app, for approvals
	// whose policy needs step-up.
	TOTP string `json:"totp,omitempty"`
	// Passkey is a passkey assertion for a challenge from
	// POST /v1/me/step-up/options for "approval.decide" and
	// "<run>/<step>/<decision>".
	Passkey *credentialJSON `json:"passkey,omitempty"`
}

// decide records the caller's decision on an approval step. Only users
// decide (an API key is not a person), and the policy checks in
// runtime.Store.VoteApproval apply.
func (s *Server) decide(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil {
		writeErr(w, http.StatusForbidden, "approvals are decided by people, not API keys")
		return
	}
	run, err := uuid.Parse(chi.URLParam(r, "run"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var req decideReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	step := chi.URLParam(r, "step")
	if !p.Can(PermApprovalDecide) {
		var role *string
		if err := s.tx(r, func(tx pgx.Tx) error {
			var err error
			role, err = currentApprovalRole(r.Context(), tx, run, step)
			return err
		}); err != nil {
			s.fail(w, r, err)
			return
		}
		if !p.mayDecide(role) && len(s.orderVoteRoles(r.Context(), p, run, step)) == len(p.Roles) {
			s.fail(w, r, fmt.Errorf("%w: deciding this approval needs %s or its role", errForbidden, PermApprovalDecide))
			return
		}
	}
	// A member limited to places decides only their places' orders (phase 7).
	if err := s.tx(r, func(tx pgx.Tx) error {
		var place *uuid.UUID
		err := tx.QueryRow(r.Context(), `SELECT place_id FROM storefront_orders WHERE tenant_id = $1 AND run_id = $2`, p.TenantID, run).Scan(&place)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		return orderInMyPlacesTx(r.Context(), tx, p, place)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	// An order is delivered only once a rider or the business took it out.
	if err := s.mayFinish(r.Context(), p.TenantID, run, step, req.Decision); err != nil {
		s.finishRefused(w, r, err)
		return
	}
	ref := runtime.RunRef{ID: run, TenantID: p.TenantID}
	vote := runtime.Vote{UserID: p.UserID, Roles: s.orderVoteRoles(r.Context(), p, run, step), Decision: req.Decision, Channel: "web", IP: clientIP(r), Comment: req.Comment}
	// Eligibility first: a vote that would be refused anyway does not use
	// up the approver's authenticator code or passkey challenge.
	if req.TOTP != "" || req.Passkey != nil {
		if err := s.Store.CheckVote(r.Context(), ref, step, vote); err != nil {
			s.voteRefused(w, r, err)
			return
		}
	}
	// A passkey must have been asked for this decision on this approval.
	method, ok := s.checkStepUp(w, r, stepUpProof{TOTP: req.TOTP, Passkey: req.Passkey}, approvalScope(run, step, req.Decision))
	if !ok {
		return
	}
	vote.StepUp = method
	// The audit entry commits with the vote, never after it.
	vote.Audit = func(tx pgx.Tx, result runtime.VoteResult) error {
		detail := map[string]any{"decision": req.Decision, "result": result.Status, "level": result.Level + 1, "levels": result.Levels, "step_up": vote.StepUp}
		if result.SelfApproved {
			detail["self_approved"] = true
		}
		if req.Comment != "" {
			detail["comment"] = req.Comment
		}
		return auditTx(r, tx, "approval.decide", run.String()+"/"+step, detail)
	}
	result, err := s.Store.VoteApproval(r.Context(), ref, step, vote)
	if err != nil {
		s.voteRefused(w, r, err)
		return
	}
	s.approvalDecided(r.Context(), p.TenantID, run, step)
	status := result.Status
	words, about := s.decisionWords(r, run, step, req.Decision)
	s.diaryAbout(r.Context(), p, about, words)
	writeJSON(w, http.StatusOK, map[string]any{"run_id": run, "step_id": step, "status": status, "level": result.Level + 1, "levels": result.Levels, "self_approved": result.SelfApproved})
}

// voteRefused answers a vote the engine did not take.
func (s *Server) voteRefused(w http.ResponseWriter, r *http.Request, err error) {
	var stepUp *runtime.StepUpError
	switch {
	case errors.As(err, &stepUp):
		writeJSON(w, http.StatusForbidden, map[string]any{"error": stepUp.Error(), "step_up": stepUp.Method})
	case errors.Is(err, runtime.ErrNotAllowed):
		s.fail(w, r, fmt.Errorf("%w: %w", errForbidden, err))
	case errors.Is(err, runtime.ErrAlreadyDecided), errors.Is(err, runtime.ErrApprovalClosed):
		s.fail(w, r, fmt.Errorf("%w: %w", errConflict, err))
	default:
		s.fail(w, r, err)
	}
}

// decisionWords is a decision's diary line and what it is about. On the
// storefront's order workflow it is the order's step: "You accepted order
// P-F8N6E3", "You declined order P-F8N6E3", "You delivered order
// P-F8N6E3"; any other "You approved Pay Bayo Rice Mills", the workflow
// named only for a step with no name of its own ("You approved ok (Loans)").
func (s *Server) decisionWords(r *http.Request, run uuid.UUID, step, decision string) (string, historyAbout) {
	name, flow, ref := step, "", ""
	var named, shop bool
	_ = s.tx(r, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT COALESCE(NULLIF(taskiem_step_name(wv.definition, $2), ''), $2), COALESCE(taskiem_step_name(wv.definition, $2), '') <> '', w.name,
				x.workflow_id IN (SELECT t.workflow_id FROM triggers t WHERE t.type = 'storefront' AND t.storefront_action = 'order'),
				COALESCE((SELECT o.reference FROM storefront_orders o WHERE o.run_id = x.id LIMIT 1), '')
			FROM runs x
			JOIN workflows w ON w.id = x.workflow_id JOIN workflow_versions wv ON wv.workflow_id = x.workflow_id AND wv.version = x.version
			WHERE x.id = $1`, run, step).Scan(&name, &named, &flow, &shop, &ref)
	})
	approved := decision == "approved"
	if shop && ref != "" {
		switch {
		case step == "decide" && approved:
			return orderStepWords("accept", ref, ""), historyAbout{OrderRef: ref, OrderStep: "accept"}
		case step == "decide":
			return orderStepWords("decline", ref, ""), historyAbout{OrderRef: ref, OrderStep: "decline"}
		case (step == "done" || step == "done_paid") && approved:
			return orderStepWords("delivered", ref, ""), historyAbout{OrderRef: ref, OrderStep: "delivered"}
		}
	}
	verb := "You approved"
	if !approved {
		verb = "You rejected"
	}
	if named || flow == "" {
		return verb + " " + name, historyAbout{}
	}
	return fmt.Sprintf("%s %s (%s)", verb, name, flow), historyAbout{}
}

// shopOrderStep is the SQL condition for an approval (alias a) of the
// storefront's own order workflow that working the orders decides (chat
// tools phase 5): accepting or declining an order and marking it delivered
// or collected, never a refund. run is the run's alias.
const shopOrderStep = `%[1]s.workflow_id IN (SELECT t.workflow_id FROM triggers t WHERE t.type = 'storefront' AND t.storefront_action = 'order')
	AND %[2]s.step_id IN ('decide', 'done', 'done_paid')`

// orderVoteRoles are the roles a vote is cast with: the person's own, and
// the step's role when they work the orders (order.handle) and the step is
// one of the storefront order's they decide (shopOrderStep).
func (s *Server) orderVoteRoles(ctx context.Context, p *Principal, run uuid.UUID, step string) []string {
	if p.Can(PermApprovalDecide) || !p.Can(PermOrders) {
		return p.Roles
	}
	roles := p.Roles
	_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) (err error) {
		roles, err = orderVoteRolesTx(ctx, tx, p, run, step)
		return err
	})
	return roles
}

// orderVoteRolesTx is orderVoteRoles in the caller's own transaction.
func orderVoteRolesTx(ctx context.Context, tx pgx.Tx, p *Principal, run uuid.UUID, step string) ([]string, error) {
	if p.Can(PermApprovalDecide) || !p.Can(PermOrders) {
		return p.Roles, nil
	}
	var role *string
	var ok bool
	err := tx.QueryRow(ctx, `SELECT a.role, `+fmt.Sprintf(shopOrderStep, "r", "a")+` FROM approvals a JOIN runs r ON r.id = a.run_id
		WHERE a.run_id = $1 AND a.step_id = $2 AND a.status = 'open'`, run, step).Scan(&role, &ok)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (!ok || role == nil)) {
		return p.Roles, nil
	}
	if err != nil {
		return p.Roles, err
	}
	return append(slices.Clone(p.Roles), *role), nil
}
