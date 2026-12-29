package api

import (
	"context"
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

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Staff change a business's trial, plan and limits from its page
// (docs/operator-console.md#plans-trials-and-limits), by the code the CLI
// and the business's own Billing page use. Nothing here charges anyone.

// opsPlanSide is what the page needs to offer those changes.
type opsPlanSide struct {
	Billing bool `json:"billing"` // off: nobody has a plan to change
	Given   bool `json:"given"`   // on a plan free until a day
	// TrialDays is how many more days staff may add to its trial; null
	// when it is not on one.
	TrialDays *int           `json:"trial_days"`
	Plans     []opsPlan      `json:"plans"` // those it can be moved to, or given
	Limits    []opsLimit     `json:"limits"`
	Raises    []opsRaise     `json:"raises"`
	Next      *opsNextPlan   `json:"next"`
	Small     map[string]int `json:"small"` // what one person may raise: times as much, for so many days
}

type opsPlan struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	MonthlyKobo int64  `json:"monthly_kobo"`
	AnnualKobo  int64  `json:"annual_kobo"`
	Public      bool   `json:"public"`
}

// opsNextPlan is the plan that follows, and from when.
type opsNextPlan struct {
	Plan string    `json:"plan"` // empty: it ends
	Free bool      `json:"free"` // back to a plan free with no end
	At   time.Time `json:"at"`
}

// opsLimit is a limit in plain words, and what it is without a raise.
type opsLimit struct {
	Key  string  `json:"key"`
	What string  `json:"what"`
	Now  float64 `json:"now"`
	Lift bool    `json:"lift"` // whether it may be raised to 0, no limit
}

type opsRaise struct {
	runtime.Raise
	Was float64 `json:"was"` // what it goes back to
}

func (s *Server) opsPlanSideTx(ctx context.Context, tx pgx.Tx, id uuid.UUID, roles []ops.Role) (*opsPlanSide, error) {
	out := &opsPlanSide{Billing: s.Billing.On(), Plans: []opsPlan{}, Raises: []opsRaise{}, Small: map[string]int{"times": 2, "days": runtime.SmallRaiseDays}}
	limits, raises, err := s.Store.UnraisedTx(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	for _, k := range runtime.LimitKeys {
		out.Limits = append(out.Limits, opsLimit{Key: k.Key, What: k.Help, Now: limits[k.Key], Lift: runtime.CanLift(k.Key)})
	}
	for _, r := range raises {
		out.Raises = append(out.Raises, opsRaise{Raise: r, Was: limits[r.Key]})
	}
	if !out.Billing {
		return out, nil
	}
	var parent *uuid.UUID
	var status, pending *string
	var periodEnd, comp *time.Time
	var extended *int
	var paid, thenFree, ends bool
	if err := tx.QueryRow(ctx, `SELECT t.parent_id, s.status, s.pending_plan_id, s.period_end, s.comp_until, s.trial_extended_days,
		COALESCE(s.comp_then_free, false), COALESCE(s.cancel_at_period_end, false),
		EXISTS (SELECT 1 FROM invoices i WHERE i.tenant_id = t.id AND i.status = 'paid')
		FROM tenants t LEFT JOIN subscriptions s ON s.tenant_id = t.id WHERE t.id = $1`, id).Scan(&parent, &status, &pending, &periodEnd, &comp, &extended, &thenFree, &ends, &paid); err != nil {
		return nil, err
	}
	if parent != nil {
		out.Billing = false // it runs on its partner's plan
		return out, nil
	}
	if status != nil && (*status == billing.StatusTrial || !paid && (*status == billing.StatusPastDue || *status == billing.StatusDegraded)) {
		left := billing.MaxTrialExtension - *extended
		out.TrialDays = &left
	}
	out.Given = comp != nil
	switch {
	case ends && periodEnd != nil:
		out.Next = &opsNextPlan{At: *periodEnd}
	case pending != nil && periodEnd != nil && (*status != billing.StatusComped || comp != nil):
		out.Next = &opsNextPlan{Plan: *pending, Free: thenFree, At: *periodEnd}
	}
	if ops.Can(roles, ops.PlanChange) {
		plans, err := billing.Catalogue(ctx, tx)
		if err != nil {
			return nil, err
		}
		for _, p := range plans {
			if p.Active && p.ID != billing.InternalPlanID {
				out.Plans = append(out.Plans, opsPlan{ID: p.ID, Name: p.Name, MonthlyKobo: p.MonthlyKobo, AnnualKobo: p.AnnualKobo, Public: p.Public})
			}
		}
	}
	return out, nil
}

// opsPlanBusiness is the business a change is for: not a person's own money
// space, nor one that is closed.
func (s *Server) opsPlanBusiness(ctx context.Context, target string) (opsTenantRow, error) {
	id, err := uuid.Parse(target)
	if err != nil {
		return opsTenantRow{}, errNotFoundTenant
	}
	t, err := s.opsTenantRow(ctx, id)
	if err == nil && t.Kind == areas.TenantPersonal {
		err = errNotFoundTenant
	}
	if err == nil && t.Status == "deleted" {
		err = fmt.Errorf("%w: the business is closed", errConflict)
	}
	return t, err
}

// opsUntil reads an end date: the whole of that day in Lagos is included.
func opsUntil(day string) (time.Time, error) {
	d, err := time.ParseInLocation("2006-01-02", day, storefront.Lagos)
	if err != nil {
		return d, fmt.Errorf("%w: give the last day as a date (2026-01-31)", errBadRequest)
	}
	return d.AddDate(0, 0, 1), nil
}

// lastDay is the day opsUntil read, in words.
func lastDay(until time.Time) string {
	return until.In(storefront.Lagos).AddDate(0, 0, -1).Format("2 January 2006")
}

// opsPlanFail answers a change that was refused.
func (s *Server) opsPlanFail(w http.ResponseWriter, r *http.Request, err error) {
	var down *billing.DowngradeError
	switch {
	case errors.Is(err, errNotFoundTenant), errors.Is(err, billing.ErrNotFound):
		writeErr(w, http.StatusNotFound, "no such business")
	case errors.Is(err, runtime.ErrNotFound):
		writeErr(w, http.StatusNotFound, "that raise has ended already")
	case errors.Is(err, billing.ErrInvalid), errors.Is(err, runtime.ErrRaise):
		writeErr(w, http.StatusUnprocessableEntity, strings.TrimPrefix(err.Error(), "invalid: "))
	case errors.Is(err, billing.ErrConflict), errors.As(err, &down):
		writeErr(w, http.StatusConflict, strings.TrimPrefix(err.Error(), "conflict: "))
	default:
		s.opsDBFail(w, r, err)
	}
}

// opsPlanChange runs one change to a business: its reason and passkey
// checked, in the platform chain's transaction with the business in scope,
// and recorded there; do records it in the business's own chain.
func (s *Server) opsPlanChange(w http.ResponseWriter, r *http.Request, reason string, step *opsStepUp, op, target string,
	do func(tx pgx.Tx, id uuid.UUID, detail map[string]any) error) bool {
	reason, ok := opsReason(w, reason)
	if !ok || !s.checkOpsStepUp(w, r, step, op, target) {
		return false
	}
	t, err := s.opsPlanBusiness(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		s.opsPlanFail(w, r, err)
		return false
	}
	detail := map[string]any{"reason": reason}
	err = s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		if err := widen(t.ID); err != nil {
			return err
		}
		if err := do(tx, t.ID, detail); err != nil {
			return err
		}
		return ops.AuditTx(r.Context(), tx, operatorFrom(r.Context()).Actor(), op, t.ID.String(), detail)
	})
	if err != nil {
		s.opsPlanFail(w, r, err)
		return false
	}
	s.Store.ForgetLimits(t.ID)
	return true
}

// opsBillingOn refuses a change of plan where there are none.
func (s *Server) opsBillingOn(w http.ResponseWriter) bool {
	if s.Billing.On() {
		return true
	}
	writeErr(w, http.StatusConflict, "billing is off on this Taskiem: no business has a plan")
	return false
}

// tellPlan emails a business's owners what changed about its plan.
func (s *Server) tellPlan(r *http.Request, id, subject, body string) {
	tenant, err := uuid.Parse(id)
	if err != nil {
		return
	}
	s.background(r.Context(), "plan notice", func(ctx context.Context) {
		s.Billing.Tell(ctx, tenant, "staff_change", uuid.NewString(), subject, body)
	})
}

// opsTrialExtend gives a business's trial more days.
func (s *Server) opsTrialExtend(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Days   int        `json:"days"`
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	id := chi.URLParam(r, "id")
	var end time.Time
	if !s.opsBillingOn(w) || !s.opsPlanChange(w, r, req.Reason, req.StepUp, "ops.plan.trial", id+"/"+strconv.Itoa(req.Days), func(tx pgx.Tx, tenant uuid.UUID, detail map[string]any) (err error) {
		end, err = s.Billing.ExtendTrialTx(r.Context(), tx, tenant, req.Days, operatorFrom(r.Context()).Actor(), detail)
		return err
	}) {
		return
	}
	s.tellPlan(r, id, "Your Taskiem trial is longer", fmt.Sprintf("Taskiem gave your trial %d more days. It now ends on %s.", req.Days, end.In(storefront.Lagos).Format("2 January 2006")))
	writeJSON(w, http.StatusOK, map[string]any{"trial_end": end})
}

// opsPlanGive puts a business on a plan without payment until a day.
func (s *Server) opsPlanGive(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Plan   string     `json:"plan"`
		Until  string     `json:"until"`
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	until, err := opsUntil(req.Until)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if time.Until(until) > runtime.MaxRaiseDays*24*time.Hour {
		writeErr(w, http.StatusUnprocessableEntity, "a plan is given for at most a year")
		return
	}
	if !s.opsBillingOn(w) {
		return
	}
	id, name := chi.URLParam(r, "id"), ""
	if !s.opsPlanChange(w, r, req.Reason, req.StepUp, "ops.plan.give", id+"/"+req.Plan+"/"+req.Until, func(tx pgx.Tx, tenant uuid.UUID, detail map[string]any) error {
		p, err := billing.PlanByID(r.Context(), tx, req.Plan)
		if errors.Is(err, billing.ErrNotFound) || err == nil && (!p.Active || p.ID == billing.InternalPlanID) {
			return fmt.Errorf("%w: there is no plan %q", billing.ErrInvalid, req.Plan)
		}
		if err != nil {
			return err
		}
		name = p.Name
		return s.Billing.GrantTx(r.Context(), tx, tenant, p.ID, &until, operatorFrom(r.Context()).Actor(), detail)
	}) {
		return
	}
	s.tellPlan(r, id, "Your Taskiem plan is free until "+lastDay(until),
		fmt.Sprintf("Taskiem gave you the %s plan, free until the end of %s. You pay nothing for the plan before then. The Billing page says what comes after. If you did not ask for this, write to us.", name, lastDay(until)))
	writeJSON(w, http.StatusOK, map[string]any{"plan": req.Plan, "until": until})
}

// opsPlanNext moves a business to another plan: at once on a trial, else
// from its next invoice.
func (s *Server) opsPlanNext(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Plan   string     `json:"plan"`
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	id, name := chi.URLParam(r, "id"), ""
	var when *time.Time
	if !s.opsBillingOn(w) || !s.opsPlanChange(w, r, req.Reason, req.StepUp, "ops.plan.change", id+"/"+req.Plan, func(tx pgx.Tx, tenant uuid.UUID, detail map[string]any) (err error) {
		if when, err = s.Billing.SetNextPlanTx(r.Context(), tx, tenant, req.Plan, operatorFrom(r.Context()).Actor(), detail); err != nil {
			return err
		}
		p, err := billing.PlanByID(r.Context(), tx, req.Plan)
		name = p.Name
		return err
	}) {
		return
	}
	from := "now"
	if when != nil {
		from = "from " + when.In(storefront.Lagos).Format("2 January 2006")
	}
	s.tellPlan(r, id, "Your Taskiem plan is changing", fmt.Sprintf("Taskiem moved you to the %s plan, %s. The Billing page has its price. If you did not ask for this, write to us.", name, from))
	writeJSON(w, http.StatusOK, map[string]any{"plan": req.Plan, "at": when})
}

// --- limits ---

// opsRaiseWant is a raise as it is asked for.
type opsRaiseWant struct {
	Key   string  `json:"key"`
	Value float64 `json:"value"` // 0: no limit
	Until string  `json:"until"` // the last day of it
}

// read checks it as `taskiem tenants limits` would.
func (q opsRaiseWant) read() (until time.Time, err error) {
	if _, err := runtime.ParseLimit(q.Key, strconv.FormatFloat(q.Value, 'f', -1, 64)); err != nil {
		return until, fmt.Errorf("%w: %w", errBadRequest, err)
	}
	return opsUntil(q.Until)
}

// opsLimitRaise raises a limit until a day. One person may raise it a
// little; more takes two (business.limit in opsRequestKinds).
func (s *Server) opsLimitRaise(w http.ResponseWriter, r *http.Request) {
	var req struct {
		opsRaiseWant
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	until, err := req.read()
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.opsPlanChange(w, r, req.Reason, req.StepUp, "ops.limit.raise", chi.URLParam(r, "id")+"/"+req.Key+"/"+strconv.FormatFloat(req.Value, 'f', -1, 64)+"/"+req.Until,
		func(tx pgx.Tx, tenant uuid.UUID, detail map[string]any) error {
			return s.opsRaiseTx(r, tx, tenant, req.opsRaiseWant, until, false, detail)
		}) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"key": req.Key, "value": req.Value, "until": until})
}

// opsRaiseTx raises it and records it in the business's own chain; detail
// has the reason, and is what the platform's records too. big is whether a
// second person agreed.
func (s *Server) opsRaiseTx(r *http.Request, tx pgx.Tx, tenant uuid.UUID, q opsRaiseWant, until time.Time, big bool, detail map[string]any) error {
	o := operatorFrom(r.Context())
	reason, _ := detail["reason"].(string)
	was, err := s.Store.RaiseLimitTx(r.Context(), tx, tenant, q.Key, q.Value, until, reason, o.Actor())
	if err != nil {
		return err
	}
	if !big && !runtime.SmallRaise(was, q.Value, time.Until(until)) {
		return fmt.Errorf("%w: more than twice as much, no limit, or longer than %d days takes two people: ask for it", errConflict, runtime.SmallRaiseDays)
	}
	detail["limit"], detail["from"], detail["to"], detail["until"] = q.Key, was, q.Value, until
	return tenantAudit(r, tx, tenant, o.Actor(), "limits.raise", q.Key, detail)
}

// opsLimitRequest is a large raise: asked for by who may raise a little,
// and approved by an Engineer or an Owner.
var opsLimitRequest = opsRequestKind{title: "Raise a limit a lot", ask: ops.LimitRaise, approve: ops.LimitApprove,
	check: func(s *Server, r *http.Request, target string, raw json.RawMessage) (string, string, any, error) {
		var q opsRaiseWant
		if err := json.Unmarshal(raw, &q); err != nil {
			return "", "", nil, fmt.Errorf("%w: say which limit, to what and until when", errBadRequest)
		}
		until, err := q.read()
		if err != nil {
			return "", "", nil, err
		}
		// One waits for each limit: the target is the business and the limit.
		id, _, _ := strings.Cut(target, "/")
		t, err := s.opsPlanBusiness(r.Context(), id)
		if err != nil {
			return "", "", nil, err
		}
		var was float64
		err = db.InTenantTx(r.Context(), s.Store.Pool, []uuid.UUID{t.ID}, func(tx pgx.Tx) error {
			was, err = s.Store.CheckRaiseTx(r.Context(), tx, t.ID, q.Key, q.Value, until)
			return err
		})
		return t.ID.String() + "/" + q.Key, t.Name, map[string]any{"key": q.Key, "value": q.Value, "until": q.Until, "was": was}, err
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		var want opsRaiseWant
		if err := json.Unmarshal(q.Detail, &want); err != nil {
			return nil, err
		}
		until, err := want.read()
		if err != nil {
			return nil, err
		}
		id, _, _ := strings.Cut(q.Target, "/")
		t, err := s.opsPlanBusiness(r.Context(), id)
		if err != nil {
			return nil, err
		}
		if err := widen(t.ID); err != nil {
			return nil, err
		}
		detail := map[string]any{"reason": q.Reason, "asked_by": q.AskedBy, "request": q.ID}
		if err := s.opsRaiseTx(r, tx, t.ID, want, until, true, detail); err != nil {
			return nil, err
		}
		return func(map[string]any) { s.Store.ForgetLimits(t.ID) }, ops.AuditTx(r.Context(), tx, operatorFrom(r.Context()).Actor(), "ops.limit.raise", t.ID.String(), detail)
	}}

// opsLimitEnd ends a raise before its day: lowering it takes one person.
func (s *Server) opsLimitEnd(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	raise, err := uuid.Parse(chi.URLParam(r, "raise"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "no such raise")
		return
	}
	if !s.opsPlanChange(w, r, req.Reason, req.StepUp, "ops.limit.end", raise.String(), func(tx pgx.Tx, tenant uuid.UUID, detail map[string]any) error {
		o := operatorFrom(r.Context())
		was, err := s.Store.EndRaiseTx(r.Context(), tx, tenant, raise, "stopped", o.Actor())
		if err != nil {
			return err
		}
		limits, _, err := s.Store.UnraisedTx(r.Context(), tx, tenant)
		if err != nil {
			return err
		}
		detail["limit"], detail["from"], detail["to"] = was.Key, was.Value, limits[was.Key]
		return tenantAudit(r, tx, tenant, o.Actor(), "limits.raise.end", was.Key, detail)
	}) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ended": raise})
}
