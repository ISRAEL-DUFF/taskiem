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
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/runtime"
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
	// forGood is that it cannot be undone: an Owner who is alone waits a day
	// for it, and does any other at once (decision 0082).
	forGood bool
	// check reads what is asked for: the target as it is written here (so
	// the same thing waits once), its name, and the detail as it will be
	// done. It refuses what could not be done anyway.
	check func(s *Server, r *http.Request, target string, detail json.RawMessage) (to, name string, clean any, err error)
	// logged is the detail as the audit chain keeps it, which is for good.
	// Nil keeps it whole.
	logged func(detail json.RawMessage) any
	// look, if set, looks again just before an approval is carried out at
	// what only another service can say, and refuses it. It comes before the
	// transaction, which holds the audit chain that all staff write to.
	look func(ctx context.Context, s *Server, q ops.Request) error
	// do does it, in the approval's transaction. What it returns, if
	// anything, runs once that is committed, and may add to the answer.
	do func(s *Server, r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, q ops.Request) (after func(out map[string]any), err error)
}

var opsRequestKinds = map[string]opsRequestKind{
	"business.suspend":  businessRequest("Suspend a business", "suspend"),
	"business.resume":   businessRequest("Resume a business", "resume"),
	"business.limit":    opsLimitRequest,   // ops_plans.go
	"business.close":    opsCloseBusiness,  // ops_closing.go
	"business.reopen":   opsReopenBusiness, // ops_closing.go
	"business.owner":    opsOwnerReplace,   // ops_owners.go
	"staff.invite":      opsStaffInvite,    // ops_staff.go
	"staff.roles":       opsStaffRoles,
	"person.delete":     opsPersonDelete,  // ops_data.go
	"person.close":      opsPersonClose,   // ops_people.go
	"person.unlock":     opsAccountUnlock, // ops_locks.go
	"person.recover":    opsRecover,       // ops_recovery.go
	"number.release":    opsNumberRelease,
	"chat.unlink":       opsChatUnlink,
	"payment.settle":    opsPaymentSettle, // ops_money.go
	"payouts.lift":      opsHoldLift,      // ops_holds.go
	"whatsapp.start":    opsWhatsAppStart, // ops_channels.go
	"connector.off":     opsConnectorOff,  // ops_switches.go
	"switch.on":         opsSwitchOn,
	"announcement.post": opsAnnouncementPost, // announcements.go
	"legal.publish":     opsLegalPublish,     // legal.go
	"app.minimum":       opsAppRaise,         // ops_app_versions.go
	"partner.set":       opsPartnerSet,       // ops_partners.go
	"partner.app.on":    opsEmbedAppOn,
	"account.unfreeze":  opsUnfreeze,    // ops_frozen.go
	"money.return":      opsMoneyReturn, // ops_returns.go
	"money.returned":    opsMoneyReturned,
	"billing.refund":    opsRefund,     // ops_refunds.go
	"billing.note":      opsCreditNote, // ops_credits.go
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
			same := (action == "suspend") == (t.Status == "suspended")
			if same && action == "suspend" {
				// One its partner suspended may be taken over (opsSuspendTx).
				if err := db.InTenantTx(r.Context(), s.Store.Pool, []uuid.UUID{id}, func(tx pgx.Tx) error {
					return tx.QueryRow(r.Context(), `SELECT suspended_by IS NOT DISTINCT FROM 'operator' FROM tenants WHERE id = $1`, id).Scan(&same)
				}); err != nil {
					return "", "", nil, err
				}
			}
			if same || t.Status != "active" && t.Status != "suspended" {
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
	// Alone is one that went through with nobody else's approval.
	Alone bool `json:"alone"`
	// ApprovesFrom is set for one they decide, while they are too new to
	// approve it: they may refuse it.
	ApprovesFrom *time.Time `json:"approves_from,omitempty"`
}

func opsRequestFor(o *Operator, st ops.Standing, q ops.Request) opsRequestView {
	k := opsRequestKinds[q.Kind]
	v := opsRequestView{Request: q, Title: k.title, Mine: q.AskedByID == o.ID, Alone: q.Alone()}
	if v.Title == "" {
		v.Title = q.Kind // a kind an older Taskiem had
	}
	v.About = aboutStaff(q.Kind, q.Target, o.Email)
	v.Decides = !v.Mine && !v.About && k.approve != "" && ops.Can(o.Roles, k.approve)
	if v.Decides && st.ApprovesFrom.After(time.Now()) {
		v.ApprovesFrom = &st.ApprovesFrom
	}
	return v
}

// aboutStaff reports whether a request is about this member of the staff,
// who then has no part in deciding it (migration 01940 holds that).
func aboutStaff(kind, target, email string) bool {
	return strings.HasPrefix(kind, "staff.") && target == email
}

// opsRequests lists what waits for a second person, or what was decided:
// what the operator asked for, and what they may decide.
func (s *Server) opsRequests(w http.ResponseWriter, r *http.Request) {
	o, waiting := operatorFrom(r.Context()), r.URL.Query().Get("state") != "decided"
	var list []ops.Request
	var err error
	if ops.Can(o.Roles, ops.AuditView) {
		list, err = ops.Requests(r.Context(), s.Store.Pool, waiting)
	} else { // of theirs alone, or others' would fill the 300
		kinds := []string{}
		for name, k := range opsRequestKinds {
			if k.approve != "" && ops.Can(o.Roles, k.approve) {
				kinds = append(kinds, name)
			}
		}
		list, err = ops.RequestsFor(r.Context(), s.Store.Pool, waiting, o.ID, kinds)
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	st, err := ops.StandingOf(r.Context(), s.Store.Pool, o.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := []opsRequestView{}
	for _, q := range list {
		if v := opsRequestFor(o, st, q); v.Mine || v.Decides || ops.Can(o.Roles, ops.AuditView) {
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
	ctx, o := r.Context(), operatorFrom(r.Context())
	approvers, err := s.opsApprovers(ctx, o, req.Kind, target)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	st, err := ops.StandingOf(ctx, s.Store.Pool, o.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var goes *time.Duration
	if st.Alone {
		goes = new(time.Duration)
		if k.forGood {
			*goes = ops.AloneWait
		}
	} else if len(approvers) == 0 {
		writeErr(w, http.StatusConflict, "nobody else could approve this: it needs one more person with the role for it")
		return
	}
	var q ops.Request
	var after func(map[string]any)
	now := goes != nil && *goes == 0
	// What look would ask, check has just asked.
	err = s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		ask := ops.Request{Kind: req.Kind, Target: target, TargetName: name, Detail: detail, Reason: req.Reason}
		if k.logged != nil {
			ask.Logged = k.logged(detail)
		}
		id, err := ops.AskTx(ctx, tx, o.ID, o.Actor(), ask, goes)
		if err != nil {
			return err
		}
		if q, err = ops.OneRequest(ctx, tx, id); err != nil || !now {
			return err
		}
		after, err = s.opsDoTx(r, tx, widen, q, o, "")
		return err
	})
	if err != nil {
		s.opsRequestFail(w, r, err)
		return
	}
	out := map[string]any{"id": q.ID, "state": q.State, "goes_at": q.GoesAt}
	link := strings.TrimRight(s.PublicURL, "/") + "/ops/requests"
	switch {
	case now:
		out["state"] = "approved"
		if after != nil {
			after(out)
		}
		s.mailStaff(ctx, []string{o.Email}, "Taskiem staff: you did this alone",
			fmt.Sprintf("You are the only Owner who could approve it, so this was done at once: %s.\n\nIf it was not you, someone can sign in as you: sign out everywhere and remove passkeys you do not know at %s/ops/account\n\nRead it: %s\n", k.title, strings.TrimRight(s.PublicURL, "/"), link))
	case goes != nil:
		s.mailStaff(ctx, append(approvers, o.Email), "Taskiem staff: this goes through in 24 hours",
			fmt.Sprintf("%s asked for this alone: %s.\n\nIt cannot be undone, so it waits until %s. Stop it before then, or it goes through by itself: %s\n",
				o.Email, k.title, q.GoesAt.Add(time.Minute).In(lagos()).Format("2 January, 3:04 PM (Lagos time)"), link))
	default:
		// Who asked, and what kind. Whom it is about is in the console only.
		s.mailStaff(ctx, approvers, "Taskiem staff: a request waits for you",
			fmt.Sprintf("%s asks for this: %s.\n\nIt needs a second person, and lapses after 7 days. Read why and decide: %s\n", o.Email, k.title, link))
	}
	writeJSON(w, http.StatusCreated, out)
}

// opsDoTx approves a request and does what it asks for, as o: all of it or
// none.
func (s *Server) opsDoTx(r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, q ops.Request, o *Operator, note string) (after func(map[string]any), err error) {
	k := opsRequestKinds[q.Kind]
	err = ops.DecideTx(r.Context(), tx, o.ID, o.Actor(), q, "approved", note, func() (err error) {
		switch {
		case k.do == nil:
			return fmt.Errorf("%w: this Taskiem cannot do what this asks for", errConflict)
		case !ops.Can(q.AskedByRoles, k.ask):
			return fmt.Errorf("%w: the person who asked may not ask for this any more: refuse it, and ask again if it is still needed", errConflict)
		}
		after, err = k.do(s, r, tx, widen, q)
		return err
	})
	return after, err
}

// RunStaffRequests carries out what an Owner alone asked for, once its day
// has passed, until ctx ends.
func (s *Server) RunStaffRequests(ctx context.Context) error {
	s.jobBegan(ctx, jobwatch.StaffRequests)
	for {
		err := s.StaffRequestsTick(ctx)
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("staff requests", "err", err)
		}
		s.jobBeat(ctx, jobwatch.StaffRequests, err)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(time.Minute):
		}
	}
}

// StaffRequestsTick does what is due now (decision 0082).
func (s *Server) StaffRequestsTick(ctx context.Context) error {
	due, err := ops.Due(ctx, s.Store.Pool)
	if err != nil {
		return err
	}
	var errs []error
	for _, id := range due {
		if err := s.opsGoes(ctx, id); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(append(errs, s.lawfulGoes(ctx))...)
}

// opsGoes does one request as the Owner who asked for it. One that cannot
// be done says why on its page, and to them, once.
func (s *Server) opsGoes(ctx context.Context, id uuid.UUID) error {
	q, err := ops.OneRequest(ctx, s.Store.Pool, id)
	if err != nil {
		return err
	}
	o := &Operator{ID: q.AskedByID, Email: q.AskedBy, Roles: q.AskedByRoles}
	// What a kind does reads who does it from the request it is done in.
	r, err := http.NewRequestWithContext(context.WithValue(ctx, operatorCtxKey{}, o), http.MethodPost, "/", http.NoBody)
	if err != nil {
		return err
	}
	k, link := opsRequestKinds[q.Kind], strings.TrimRight(s.PublicURL, "/")+"/ops/requests"
	var after func(map[string]any)
	if k.look != nil {
		err = k.look(ctx, s, q)
	}
	if err == nil {
		err = s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) (err error) {
			after, err = s.opsDoTx(r, tx, widen, q, o, "")
			return err
		})
	}
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err() // stopping: the next one does it
		}
		var news bool
		if ferr := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_ops_request_fault($1, $2)`, id, strings.ToValidUTF8(strings.ReplaceAll(opsFault(err), "\x00", ""), "")).Scan(&news); ferr != nil {
			return errors.Join(err, ferr)
		}
		if news {
			s.mailStaff(ctx, []string{q.AskedBy}, "Taskiem staff: this could not be done",
				fmt.Sprintf("%s: its 24 hours have passed, and it could not be done. Taskiem tries again every ten minutes until it lapses.\n\nWhy: %s\n", k.title, link))
		}
		return fmt.Errorf("request %s (%s): %w", id, q.Kind, err)
	}
	if after != nil {
		after(map[string]any{})
	}
	s.mailStaff(ctx, []string{q.AskedBy}, "Taskiem staff: your request went through",
		fmt.Sprintf("%s: its 24 hours have passed and nobody stopped it, so it is done.\n\nOpen it: %s\n", k.title, link))
	return nil
}

// opsFault is what a failure says to staff: a refusal in its own words, and
// nothing of any other.
func opsFault(err error) string {
	var pe *pgconn.PgError
	var down *billing.DowngradeError
	switch {
	case errors.As(err, &down):
		return down.Error()
	case errors.Is(err, billing.ErrInvalid), errors.Is(err, billing.ErrConflict), errors.Is(err, billing.ErrNotFound), errors.Is(err, runtime.ErrRaise), errors.Is(err, runtime.ErrNotFound):
		return strings.TrimPrefix(strings.TrimPrefix(err.Error(), "conflict: "), "invalid: ")
	case errors.As(err, &pe) && slices.Contains([]string{"42501", "22023", "P0002", "55000"}, pe.Code):
		return pe.Message
	case errors.Is(err, errOpsNotFound), errors.Is(err, errConflict), errors.Is(err, errBadRequest), errors.Is(err, errNotFoundTenant), errors.Is(err, ops.ErrNotFound), errors.Is(err, ops.ErrRolesChanged):
		return strings.TrimPrefix(strings.TrimPrefix(err.Error(), "conflict: "), "bad request: ")
	}
	return "something went wrong on our side"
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
	if state == "approved" && q.State == "waiting" && k.look != nil {
		if err := k.look(ctx, s, q); err != nil {
			s.opsRequestFail(w, r, err)
			return
		}
	}
	o := operatorFrom(ctx)
	var after func(map[string]any)
	err = s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) (err error) {
		if state != "approved" {
			return ops.DecideTx(ctx, tx, o.ID, o.Actor(), q, state, req.Note, nil)
		}
		after, err = s.opsDoTx(r, tx, widen, q, o, req.Note)
		return err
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
	case errors.Is(err, errOpsNotFound):
		writeErr(w, http.StatusNotFound, errOpsNotFound.Error())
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
		if o.ID != by.ID && o.Status == "active" && ops.Can(o.Roles, opsRequestKinds[kind].approve) && !aboutStaff(kind, target, o.Email) {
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
