package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/ops"
)

// What one of Taskiem's staff asks for and another approves (decision
// 0078, docs/operator-console.md#two-people). Every two-person action of
// the console is a kind here; lawful requests keep the flow they have.

// opsRequestKind is one kind of request.
type opsRequestKind struct {
	// title says it to a person: "Suspend a business".
	title string
	// ask is who may ask for it, approve who may decide it.
	ask, approve ops.Permission
	// check reads what is asked for: the target as it is written here (so
	// the same thing waits once), its name, and the detail as it will be
	// done. It refuses what could not be done anyway.
	check func(s *Server, r *http.Request, target string, detail json.RawMessage) (to, name string, clean any, err error)
	// do does it, in the approval's transaction. What it returns, if
	// anything, runs once that is committed, and may add to the answer.
	do func(s *Server, r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, q ops.Request) (after func(out map[string]any), err error)
}

var opsRequestKinds = map[string]opsRequestKind{
	"business.suspend": businessRequest("Suspend a business", "suspend"),
	"business.resume":  businessRequest("Resume a business", "resume"),
	"business.limit":   opsLimitRequest, // ops_plans.go
	"staff.invite":     opsStaffInvite,  // ops_staff.go
	"staff.roles":      opsStaffRoles,
}

// businessRequest suspends or resumes a business: what Moderators and
// Owners do themselves, and Support and Finance ask them for.
func businessRequest(title, action string) opsRequestKind {
	return opsRequestKind{title: title, ask: ops.BusinessSuspendAsk, approve: ops.BusinessSuspend,
		check: func(s *Server, r *http.Request, target string, _ json.RawMessage) (string, string, any, error) {
			id, err := uuid.Parse(target)
			if err != nil {
				return "", "", nil, errNotFoundTenant
			}
			t, err := s.opsTenantRow(r.Context(), id)
			if err != nil {
				return "", "", nil, err
			}
			if (action == "suspend") == (t.Status == "suspended") || t.Status != "active" && t.Status != "suspended" {
				return "", "", nil, fmt.Errorf("%w: the organisation is %s", errConflict, t.Status)
			}
			return id.String(), t.Name, nil, nil
		},
		do: func(_ *Server, r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
			id, err := uuid.Parse(q.Target)
			if err != nil {
				return nil, err
			}
			return nil, opsSuspendTx(r, tx, widen, id, action, map[string]any{"reason": q.Reason, "asked_by": q.AskedBy, "request": q.ID})
		}}
}

// opsMay reports whether the operator's roles include p, and answers and
// records the refusal when they do not: for what a route decides itself.
func (s *Server) opsMay(w http.ResponseWriter, r *http.Request, p ops.Permission) bool {
	o := operatorFrom(r.Context())
	if ops.Can(o.Roles, p) {
		return true
	}
	s.opsRefuse(w, r, p)
	return false
}

// opsRequestView is a request as someone sees it, with what they may do.
type opsRequestView struct {
	ops.Request
	Title   string `json:"title"`
	Mine    bool   `json:"mine"`
	About   bool   `json:"about_you"`
	Decides bool   `json:"decides"`
}

func opsRequestFor(o *Operator, q ops.Request) opsRequestView {
	k := opsRequestKinds[q.Kind]
	v := opsRequestView{Request: q, Title: k.title, Mine: q.AskedByID == o.ID}
	if v.Title == "" {
		v.Title = q.Kind // a kind an older Taskiem had
	}
	v.About = aboutThem(q.Kind, q.Target, o.Email)
	v.Decides = !v.Mine && !v.About && k.approve != "" && ops.Can(o.Roles, k.approve)
	return v
}

// aboutThem reports whether a request is about this member of the staff,
// who then has no part in deciding it (migration 01940 holds that).
func aboutThem(kind, target, email string) bool {
	return strings.HasPrefix(kind, "staff.") && target == email
}

// opsRequests lists what waits for a second person, or what was decided:
// what the operator asked for, and what they may decide.
func (s *Server) opsRequests(w http.ResponseWriter, r *http.Request) {
	list, err := ops.Requests(r.Context(), s.Store.Pool, r.URL.Query().Get("state") != "decided")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	o := operatorFrom(r.Context())
	out := []opsRequestView{}
	for _, q := range list {
		if v := opsRequestFor(o, q); v.Mine || v.Decides || ops.Can(o.Roles, ops.AuditView) {
			out = append(out, v)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"requests": out})
}

// opsAsk records a request.
func (s *Server) opsAsk(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Kind   string          `json:"kind"`
		Target string          `json:"target"`
		Detail json.RawMessage `json:"detail"`
		Reason string          `json:"reason"`
		StepUp *opsStepUp      `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	k, ok := opsRequestKinds[req.Kind]
	if !ok {
		s.fail(w, r, fmt.Errorf("%w: there is no request of this kind", errBadRequest))
		return
	}
	if !s.opsMay(w, r, k.ask) {
		return
	}
	req.Reason = strings.TrimSpace(req.Reason)
	if req.Reason == "" || utf8.RuneCountInString(req.Reason) > 500 {
		writeErr(w, http.StatusUnprocessableEntity, "say why (up to 500 characters): the person who approves it reads this")
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.request.ask", req.Kind+"/"+req.Target) {
		return
	}
	target, name, clean, err := k.check(s, r, req.Target, req.Detail)
	if err != nil {
		s.opsRequestFail(w, r, err)
		return
	}
	detail := json.RawMessage(`{}`)
	if clean != nil {
		if detail, err = json.Marshal(clean); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	o := operatorFrom(r.Context())
	approvers, err := s.opsApprovers(r.Context(), o, req.Kind, target)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if len(approvers) == 0 {
		writeErr(w, http.StatusConflict, "nobody else could approve this: it needs one more person with the role for it")
		return
	}
	var id uuid.UUID
	err = s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		var err error
		id, err = ops.AskTx(r.Context(), tx, o.ID, o.Actor(), ops.Request{Kind: req.Kind, Target: target, TargetName: name, Detail: detail, Reason: req.Reason})
		return err
	})
	if err != nil {
		s.opsRequestFail(w, r, err)
		return
	}
	// Who asked, and what kind. Whom it is about is in the console only.
	s.mailStaff(r.Context(), approvers, "Taskiem staff: a request waits for you",
		fmt.Sprintf("%s asks for this: %s.\n\nIt needs a second person, and lapses after 7 days. Read why and decide: %s/ops/requests\n", o.Email, k.title, strings.TrimRight(s.PublicURL, "/")))
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

// opsDecide approves a request, and does it, or refuses it; or takes back
// one's own.
func (s *Server) opsDecide(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	decision := chi.URLParam(r, "decision")
	state := map[string]string{"approve": "approved", "refuse": "refused", "withdraw": "withdrawn"}[decision]
	if err != nil || state == "" {
		writeErr(w, http.StatusNotFound, "no such request")
		return
	}
	var req struct {
		Note   string     `json:"note"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	ctx := r.Context()
	q, err := ops.OneRequest(ctx, s.Store.Pool, id)
	if errors.Is(err, ops.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "no such request")
		return
	}
	if err != nil {
		s.opsRequestFail(w, r, err)
		return
	}
	k := opsRequestKinds[q.Kind]
	if state != "withdrawn" && !s.opsMay(w, r, k.approve) {
		return
	}
	req.Note = strings.TrimSpace(req.Note)
	if utf8.RuneCountInString(req.Note) > 500 {
		writeErr(w, http.StatusUnprocessableEntity, "a note has at most 500 characters")
		return
	}
	if state == "refused" && req.Note == "" {
		writeErr(w, http.StatusUnprocessableEntity, "say why not: the person who asked reads this")
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.request."+decision, id.String()) {
		return
	}
	o := operatorFrom(ctx)
	var after func(map[string]any)
	err = s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		return ops.DecideTx(ctx, tx, o.ID, o.Actor(), q, state, req.Note, func() (err error) {
			switch {
			case state != "approved":
				return nil
			case k.do == nil:
				return fmt.Errorf("%w: this Taskiem cannot do what this asks for", errConflict)
			case !ops.Can(q.AskedByRoles, k.ask):
				return fmt.Errorf("%w: the person who asked may not ask for this any more: refuse it, and ask again if it is still needed", errConflict)
			}
			after, err = k.do(s, r, tx, widen, q)
			return err
		})
	})
	if err != nil {
		s.opsRequestFail(w, r, err)
		return
	}
	out := map[string]any{"id": id, "state": state}
	if after != nil {
		after(out)
	}
	if state != "withdrawn" {
		s.mailStaff(ctx, []string{q.AskedBy}, "Taskiem staff: your request was "+state,
			fmt.Sprintf("%s: %s %s it.\n\nOpen it: %s/ops/requests\n", k.title, o.Email, state, strings.TrimRight(s.PublicURL, "/")))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) opsRequestFail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, errNotFoundTenant):
		writeErr(w, http.StatusNotFound, "no such organisation")
	case errors.Is(err, ops.ErrNotFound):
		writeErr(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ops.ErrRolesChanged):
		writeErr(w, http.StatusConflict, err.Error()+": refuse it, and ask again if it is still needed")
	default:
		s.opsPlanFail(w, r, err)
	}
}

// opsApprovers is the email of everyone who could decide what by asks for.
func (s *Server) opsApprovers(ctx context.Context, by *Operator, kind, target string) ([]string, error) {
	list, err := ops.List(ctx, s.Store.Pool)
	if err != nil {
		return nil, err
	}
	var to []string
	for _, o := range list {
		if o.ID != by.ID && o.Status == "active" && ops.Can(o.Roles, opsRequestKinds[kind].approve) && !aboutThem(kind, target, o.Email) {
			to = append(to, o.Email)
		}
	}
	return to, nil
}

// canMail reports whether Taskiem can send email at all.
func (s *Server) canMail() bool {
	return s.Alerts != nil && s.Alerts.Mailer != nil && s.Alerts.From != ""
}

// mailStaff writes to operators after the answer, each on their own. A
// message that fails is logged: the console shows the same.
func (s *Server) mailStaff(ctx context.Context, to []string, subject, body string) {
	if len(to) == 0 || !s.canMail() {
		return
	}
	s.background(ctx, "staff mail", func(ctx context.Context) {
		for _, addr := range to {
			if err := s.sendMail(ctx, addr, subject, body); err != nil {
				s.Logger.Error("a message to staff was not sent", "err", err)
			}
		}
	})
}
