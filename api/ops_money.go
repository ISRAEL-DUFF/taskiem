package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/moneywatch"
	"github.com/israel-duff/taskiem/engine/ops"
)

// What is wrong with money, in the console
// (docs/operator-console.md#money-alarms): the alarms and jobs of
// engine/moneywatch, and the stuck payments, people's and businesses'
// (stuck_payments.go). Settling one takes two people, and the payment
// company's records decide how it ended, never they.

type opsMoneyAlarm struct {
	ID         uuid.UUID         `json:"id"`
	Kind       string            `json:"kind"`
	Ref        string            `json:"ref"`
	Business   *uuid.UUID        `json:"business"` // never a person's money space
	Name       string            `json:"business_name"`
	AmountKobo *int64            `json:"amount_kobo"`
	Detail     map[string]string `json:"detail"`
	At         time.Time         `json:"at"`
	// Return is the last time two of the staff sent it back; Returning that
	// someone asked to, and it waits in Requests.
	Return    *opsReturn `json:"return"`
	Returning bool       `json:"returning"`
}

func (s *Server) opsMoneyAlarms(w http.ResponseWriter, r *http.Request) {
	list, err := moneywatch.Open(r.Context(), s.Store.Pool)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	returns, err := s.opsReturns(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	asked, err := ops.Requests(r.Context(), s.Store.Pool, true)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	returning := map[string]bool{}
	for _, q := range asked {
		if q.Kind == "money.return" {
			returning[q.Target] = true
		}
	}
	out := []opsMoneyAlarm{}
	for _, a := range list {
		v := opsMoneyAlarm{ID: a.ID, Kind: a.Kind, Ref: a.Ref, AmountKobo: a.AmountKobo, Detail: a.Detail, At: a.At, Returning: returning[a.ID.String()]}
		if x, ok := returns[a.ID]; ok {
			v.Return = &x
		}
		if a.Tenant != nil {
			switch t, err := s.opsTenantRow(r.Context(), *a.Tenant); {
			case err == nil && t.Kind != "personal":
				v.Business, v.Name = a.Tenant, t.Name
			case err != nil && !errors.Is(err, errNotFoundTenant):
				s.fail(w, r, err)
				return
			}
		}
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, map[string]any{"alarms": out})
}

// opsMoneyAlarmClose records how an alarm was dealt with. It moves no money.
func (s *Server) opsMoneyAlarmClose(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "alarm")
	if !ok {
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
	note, err := aNote(req.Note, "how it was dealt with")
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.money.alarm.close", id.String()) {
		return
	}
	if err := s.returnGoing(r.Context(), id); err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	err = moneywatch.Close(r.Context(), s.Store.Pool, id, note, operatorFrom(r.Context()).Actor())
	if errors.Is(err, moneywatch.ErrNoAlarm) {
		writeErr(w, http.StatusNotFound, "someone closed this alarm already")
		return
	}
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) opsMoneyJobs(w http.ResponseWriter, r *http.Request) {
	list, err := moneywatch.States(r.Context(), s.Store.Pool)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := []map[string]any{}
	for _, j := range list {
		out = append(out, map[string]any{"job": j.Name, "what": j.What, "stopped": j.Stopped, "idle_seconds": int64(j.Idle.Seconds()), "error": j.Error})
	}
	writeJSON(w, http.StatusOK, map[string]any{"jobs": out})
}

// opsStuckPayment is a stuck payment as staff see it: what to match what
// someone wrote to. A person's says not whose it is; a business's names the
// business, and never who was paid or what for.
type opsStuckPayment struct {
	Run        uuid.UUID  `json:"run"`
	Kind       string     `json:"kind"`
	State      string     `json:"state"`
	AmountKobo int64      `json:"amount_kobo"`
	To         string     `json:"to"`
	At         time.Time  `json:"at"`
	Business   *uuid.UUID `json:"business,omitempty"`
	Name       string     `json:"business_name,omitempty"`
	// Settling is that someone asked to settle it, and that waits in Requests.
	Settling bool `json:"settling"`
}

func (s *Server) opsStuckPayments(w http.ResponseWriter, r *http.Request) {
	list, err := s.StuckPayments(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	asked, err := ops.Requests(r.Context(), s.Store.Pool, true)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	settling := map[string]bool{}
	for _, q := range asked {
		if q.Kind == "payment.settle" {
			settling[q.Target] = true
		}
	}
	out := []opsStuckPayment{}
	for _, x := range list {
		p := opsStuckPayment{Run: x.Run, Kind: x.Kind, State: x.State, AmountKobo: x.AmountKobo, To: x.To, At: x.At, Name: x.Business, Settling: settling[x.Run.String()]}
		if x.Business != "" {
			p.Business = &x.Tenant
		}
		out = append(out, p)
	}
	writeJSON(w, http.StatusOK, map[string]any{"payments": out})
}

// opsStuckCheck asks the payment company what became of one. It changes nothing.
func (s *Server) opsStuckCheck(w http.ResponseWriter, r *http.Request) {
	run, ok := opsID(w, r, "run", "stuck payment")
	if !ok {
		return
	}
	c, err := s.CheckStuckPayment(r.Context(), run)
	if err != nil {
		s.opsDataFail(w, r, stuckSaid(err))
		return
	}
	if err := ops.Audit(r.Context(), s.Store.Pool, operatorFrom(r.Context()).Actor(), "payment.check", c.Tenant.String(), map[string]any{"run_id": run, "provider": c.Provider, "records": c.Verdict}); err != nil {
		s.fail(w, r, err)
		return
	}
	// Whether it can be settled now, and whether that needs iswallet's word.
	_, err = c.mayBeSettled("")
	writeJSON(w, http.StatusOK, map[string]any{"verdict": c.Verdict, "says": c.Says, "provider": c.Provider, "settles": err == nil,
		"needs_told": err != nil && c.Verdict == StuckOnItsWay && c.wallet()})
}

// stuckSaid gives the refusals of stuck_payments.go as the console says
// them.
func stuckSaid(err error) error {
	if errors.Is(err, ErrStuckPayment) {
		return refuse("%s", err.Error())
	}
	return err
}

// paymentSettle is what a request to settle a payment says besides which.
type paymentSettle struct {
	// Told is what someone at iswallet said, when its records do not say.
	Told string `json:"told,omitempty"`
	// Says is the payment company's answer when it was asked for, for
	// whoever approves.
	Says     string `json:"says"`
	Provider string `json:"provider,omitempty"`
	Business string `json:"business,omitempty"`
}

// opsPaymentSettle settles a stuck payment with the company's answer at the
// moment it is done, whatever it was before. The settlement has
// transactions of its own, before the request's: were the request's to
// fail, the payment is settled, recorded, and not found stuck again.
var opsPaymentSettle = opsRequestKind{title: "Settle a stuck payment", ask: ops.MoneyAlarms, approve: ops.MoneyAlarms, forGood: true,
	check: func(s *Server, r *http.Request, target string, detail json.RawMessage) (string, string, any, error) {
		run, err := uuid.Parse(target)
		if err != nil {
			return "", "", nil, fmt.Errorf("%w: a stuck payment is named by its run", errBadRequest)
		}
		var p paymentSettle
		if len(detail) > 0 {
			if err := json.Unmarshal(detail, &p); err != nil {
				return "", "", nil, fmt.Errorf("%w: the detail cannot be read", errBadRequest)
			}
		}
		c, err := s.CheckStuckPayment(r.Context(), run)
		if err != nil {
			return "", "", nil, stuckSaid(err)
		}
		if p.Told, err = c.mayBeSettled(p.Told); err != nil {
			return "", "", nil, stuckSaid(err)
		}
		p.Says, p.Provider, p.Business = c.Says, c.Provider, c.Business
		return run.String(), c.Name(), p, nil
	},
	do: func(s *Server, r *http.Request, _ pgx.Tx, _ func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		run, err := uuid.Parse(q.Target)
		if err != nil {
			return nil, err
		}
		var p paymentSettle
		if err := json.Unmarshal(q.Detail, &p); err != nil {
			return nil, err
		}
		c, err := s.SettleStuckPayment(r.Context(), run, q.Reason, operatorFrom(r.Context()).Actor(), p.Told)
		if err != nil {
			return nil, stuckSaid(err)
		}
		return func(out map[string]any) {
			out["settled"] = c.Verdict
			if c.Business != "" {
				out["settled_for"] = c.Business
			}
		}, nil
	}}
