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

	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/switches"
)

// The emergency switches (decision 0091,
// docs/operator-console.md#emergency-switches): new accounts, publishing and
// AI, which one of the staff switches off at once, and one connected
// service, which two do. Any of them comes back on with two. Payments out
// have holds of their own (ops_holds.go).

func (s *Server) opsSwitchRoutes(r chi.Router) {
	r.Get("/switches", s.opsSwitches)
	r.Post("/switches/off", s.opsSwitchOff)
}

type opsSwitch struct {
	ID    uuid.UUID  `json:"id"`
	What  string     `json:"what"` // signup, publishing, ai or connector
	Name  string     `json:"name"` // the connector's id
	Why   string     `json:"reason"`
	OffBy string     `json:"off_by"`
	OffAt time.Time  `json:"off_at"`
	OnBy  *string    `json:"on_by"`
	OnWhy *string    `json:"on_why"`
	OnAt  *time.Time `json:"on_at"`
	Label string     `json:"label"`
	// Asked is that switching it on waits for a second person in Requests.
	Asked bool `json:"asked"`
}

// opsPausable is a connected service that can be switched off.
type opsPausable struct {
	Connector string `json:"connector"`
	Name      string `json:"name"`
	// Asked is that switching it off waits for a second person.
	Asked bool `json:"asked"`
}

// opsPausables is every connector of Taskiem's that asks a service, by
// name: one that reaches nothing has nothing to pause.
func (s *Server) opsPausables() []opsPausable {
	out := []opsPausable{}
	if s.Registry == nil {
		return out
	}
	for _, c := range s.Registry.List() {
		if len(c.Manifest.Hosts()) > 0 && !slices.ContainsFunc(out, func(x opsPausable) bool { return x.Connector == c.Manifest.ID }) {
			out = append(out, opsPausable{Connector: c.Manifest.ID, Name: c.Manifest.Name})
		}
	}
	slices.SortFunc(out, func(a, b opsPausable) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out
}

func (s *Server) switchLabel(what, name string) string {
	switch what {
	case switches.Signup:
		return "New accounts"
	case switches.Publishing:
		return "Publishing"
	case switches.AI:
		return "AI"
	}
	for _, c := range s.opsPausables() {
		if c.Connector == name {
			return c.Name
		}
	}
	return name
}

func (s *Server) opsSwitchesTx(ctx context.Context, tx pgx.Tx, past bool) ([]opsSwitch, error) {
	list, err := opsRows[opsSwitch](ctx, tx, `SELECT id, what, name, reason, off_by, off_at, on_by, on_why, on_at, '', false FROM taskiem_ops_switches($1)`, past)
	for i := range list {
		list[i].Label = s.switchLabel(list[i].What, list[i].Name)
	}
	return list, err
}

// opsSwitches is GET /v1/ops/switches: what is off, what was, and the
// services that can be.
func (s *Server) opsSwitches(w http.ResponseWriter, r *http.Request) {
	var off, past []opsSwitch
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		if off, err = s.opsSwitchesTx(r.Context(), tx, false); err != nil {
			return err
		}
		past, err = s.opsSwitchesTx(r.Context(), tx, true)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	asked, err := ops.Requests(r.Context(), s.Store.Pool, true)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	services := s.opsPausables()
	for _, q := range asked {
		for i := range off {
			off[i].Asked = off[i].Asked || q.Kind == "switch.on" && q.Target == off[i].ID.String()
		}
		for i := range services {
			services[i].Asked = services[i].Asked || q.Kind == "connector.off" && q.Target == services[i].Connector
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"off": off, "past": past, "services": services})
}

var errSwitchedOff = fmt.Errorf("%w: it is off already", errConflict)

// switchOffTx switches something off and records who did.
func (s *Server) switchOffTx(r *http.Request, tx pgx.Tx, what, name, reason string, more map[string]any) error {
	actor := operatorFrom(r.Context()).Actor()
	var id *uuid.UUID
	if err := tx.QueryRow(r.Context(), `SELECT taskiem_ops_switch_off($1, $2, $3, $4)`, what, name, reason, actor).Scan(&id); err != nil {
		return err
	}
	if id == nil {
		return errSwitchedOff
	}
	detail := map[string]any{"reason": reason, "switch": id}
	for k, v := range more {
		detail[k] = v
	}
	return ops.AuditTx(r.Context(), tx, actor, "ops.switch.off", switchTarget(what, name), detail)
}

func switchTarget(what, name string) string {
	if name == "" {
		return what
	}
	return what + "/" + name
}

// tellSwitch writes to those who may switch it back: what one does to
// everyone, the others hear of at once.
func (s *Server) tellSwitch(r *http.Request, label, by, reason string, off bool) {
	state := "on again"
	if off {
		state = "off"
	}
	s.background(r.Context(), "a switch", func(ctx context.Context) {
		s.mailStaffWho(ctx, ops.HealthManage, label+" is "+state+" for everyone",
			fmt.Sprintf("%s switched it %s: %s\n\nEmergency switches: %s\n", strings.TrimPrefix(by, "operator:"), state, reason, s.PublicURL+"/ops/switches"))
	})
}

// opsSwitchOff is POST /v1/ops/switches/off {what, reason}: at once, by one
// of the staff. A connected service is asked for instead (connector.off).
func (s *Server) opsSwitchOff(w http.ResponseWriter, r *http.Request) {
	var req struct {
		What   string     `json:"what"`
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.What != switches.Signup && req.What != switches.Publishing && req.What != switches.AI {
		writeErr(w, http.StatusUnprocessableEntity, "say what to switch off: signup, publishing or ai")
		return
	}
	reason, ok := opsReason(w, req.Reason)
	if !ok || !s.checkOpsStepUp(w, r, req.StepUp, "ops.switch.off", req.What) {
		return
	}
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		return s.switchOffTx(r, tx, req.What, "", reason, nil)
	}); err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	s.tellSwitch(r, s.switchLabel(req.What, ""), operatorFrom(r.Context()).Actor(), reason, true)
	w.WriteHeader(http.StatusNoContent)
}

// opsConnectorOff switches one connected service off for every business:
// two people, since it stops their work (the plan's decision 5).
var opsConnectorOff = opsRequestKind{title: "Switch a connected service off for everyone", ask: ops.HealthManage, approve: ops.HealthManage,
	check: func(s *Server, r *http.Request, target string, _ json.RawMessage) (string, string, any, error) {
		if !slices.ContainsFunc(s.opsPausables(), func(c opsPausable) bool { return c.Connector == target }) {
			return "", "", nil, fmt.Errorf("%w: no connected service has that name", errBadRequest)
		}
		err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
			off, err := switches.Off(r.Context(), tx)
			if err == nil && off[switches.Switch{What: switches.Connector, Name: target}] {
				return errSwitchedOff
			}
			return err
		})
		return target, s.switchLabel(switches.Connector, target), nil, err
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, _ func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		if err := s.switchOffTx(r, tx, switches.Connector, q.Target, q.Reason, map[string]any{"asked_by": q.AskedBy, "request": q.ID}); err != nil {
			return nil, err
		}
		return func(map[string]any) {
			s.tellSwitch(r, s.switchLabel(switches.Connector, q.Target), q.AskedBy, q.Reason, true)
		}, nil
	}}

var errSwitchedOn = fmt.Errorf("%w: it is on again already", errConflict)

func (s *Server) opsSwitchTx(ctx context.Context, tx pgx.Tx, id string) (*opsSwitch, error) {
	list, err := s.opsSwitchesTx(ctx, tx, false)
	if err != nil {
		return nil, err
	}
	for _, x := range list {
		if x.ID.String() == id {
			return &x, nil
		}
	}
	return nil, errSwitchedOn
}

// opsSwitchOn puts back on what was switched off, with a second person's yes.
var opsSwitchOn = opsRequestKind{title: "Switch something back on for everyone", ask: ops.HealthManage, approve: ops.HealthManage,
	check: func(s *Server, r *http.Request, target string, _ json.RawMessage) (string, string, any, error) {
		var x *opsSwitch
		if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
			x, err = s.opsSwitchTx(r.Context(), tx, target)
			return err
		}); err != nil {
			return "", "", nil, err
		}
		return x.ID.String(), x.Label, map[string]any{"what": x.What, "name": x.Name, "off_for": x.Why, "off_by": x.OffBy, "off_at": x.OffAt}, nil
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, _ func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		x, err := s.opsSwitchTx(r.Context(), tx, q.Target)
		if err != nil {
			return nil, err
		}
		actor := operatorFrom(r.Context()).Actor()
		var was bool
		if err := tx.QueryRow(r.Context(), `SELECT taskiem_ops_switch_on($1, $2, $3)`, x.ID, q.Reason, actor).Scan(&was); err != nil {
			return nil, err
		}
		if !was {
			return nil, errSwitchedOn
		}
		if err := ops.AuditTx(r.Context(), tx, actor, "ops.switch.on", switchTarget(x.What, x.Name),
			map[string]any{"reason": q.Reason, "switch": x.ID, "asked_by": q.AskedBy, "request": q.ID}); err != nil {
			return nil, err
		}
		return func(map[string]any) { s.tellSwitch(r, x.Label, q.AskedBy, q.Reason, false) }, nil
	}}

// publishingOn refuses, with an *OffError, while publishing is switched off.
func publishingOn(ctx context.Context, tx pgx.Tx) error {
	return switches.Check(ctx, tx, switches.Switch{What: switches.Publishing})
}

// switchedOff answers a request for what is switched off for everyone, and
// reports whether it did.
func switchedOff(w http.ResponseWriter, err error) bool {
	off := (*switches.OffError)(nil)
	if !errors.As(err, &off) {
		return false
	}
	writeJSON(w, http.StatusLocked, map[string]string{"error": off.Error(), "code": switches.Code})
	return true
}
