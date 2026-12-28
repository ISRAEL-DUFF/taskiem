package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/ops"
)

// Taskiem's own staff, for Owners (decision 0078,
// docs/operator-console.md#staff): who they are and what they may do.
// Inviting someone and changing their roles are asked for and approved
// (ops_requests.go); turning someone off takes one Owner and is at once.

// staffDetail is what a request about someone's roles asks for.
type staffDetail struct {
	Name  string     `json:"name,omitempty"`
	Roles []ops.Role `json:"roles"`
	Was   []ops.Role `json:"was,omitempty"`
}

func readStaffDetail(raw json.RawMessage) (staffDetail, error) {
	var d staffDetail
	if len(raw) == 0 || json.Unmarshal(raw, &d) != nil || len(d.Roles) == 0 {
		return d, fmt.Errorf("%w: choose at least one role", errBadRequest)
	}
	names := make([]string, len(d.Roles))
	for i, r := range d.Roles {
		names[i] = string(r)
	}
	var err error
	if d.Roles, err = ops.ParseRoles(strings.Join(names, ",")); err != nil {
		return d, fmt.Errorf("%w: %w", errBadRequest, err)
	}
	return d, nil
}

// staffMember is the operator with this email, or nil.
func (s *Server) staffMember(ctx context.Context, email string) (*ops.Operator, error) {
	list, err := ops.List(ctx, s.Store.Pool)
	if err != nil {
		return nil, err
	}
	if i := slices.IndexFunc(list, func(o ops.Operator) bool { return o.Email == email }); i >= 0 {
		return &list[i], nil
	}
	return nil, nil
}

var opsStaffInvite = opsRequestKind{title: "Invite someone to the staff", ask: ops.Staff, approve: ops.Staff,
	check: func(s *Server, r *http.Request, target string, raw json.RawMessage) (string, string, any, error) {
		email, err := ops.CleanEmail(target)
		if err != nil {
			return "", "", nil, fmt.Errorf("%w: %w", errBadRequest, err)
		}
		d, err := readStaffDetail(raw)
		if err != nil {
			return "", "", nil, err
		}
		if d.Name = strings.TrimSpace(d.Name); d.Name == "" || utf8.RuneCountInString(d.Name) > 100 {
			return "", "", nil, fmt.Errorf("%w: give their name (up to 100 characters)", errBadRequest)
		}
		d.Was = nil
		o, err := s.staffMember(r.Context(), email)
		if err != nil {
			return "", "", nil, err
		}
		if o != nil && o.Status == "active" {
			return "", "", nil, fmt.Errorf("%w: %s is on the staff already: change their roles instead", errConflict, email)
		}
		return email, d.Name, d, nil
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, _ func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		d, err := readStaffDetail(q.Detail)
		if err != nil {
			return nil, err
		}
		tok, err := ops.InviteTx(r.Context(), tx, q.Target, d.Name, d.Roles, operatorFrom(r.Context()).Actor(), map[string]any{"asked_by": q.AskedBy, "request": q.ID})
		if err != nil {
			return nil, err
		}
		return func(out map[string]any) { out["link"] = s.sendEnrolLink(r.Context(), q.Target, tok) }, nil
	}}

var opsStaffRoles = opsRequestKind{title: "Change someone's roles", ask: ops.Staff, approve: ops.Staff,
	check: func(s *Server, r *http.Request, target string, raw json.RawMessage) (string, string, any, error) {
		d, err := readStaffDetail(raw)
		if err != nil {
			return "", "", nil, err
		}
		o, err := s.staffMember(r.Context(), strings.ToLower(strings.TrimSpace(target)))
		if err != nil {
			return "", "", nil, err
		}
		if o == nil || o.Status != "active" {
			return "", "", nil, ops.ErrNotFound
		}
		if o.ID == operatorFrom(r.Context()).ID {
			return "", "", nil, fmt.Errorf("%w: nobody changes their own role: another Owner asks", errForbidden)
		}
		if slices.Equal(d.Roles, o.Roles) {
			return "", "", nil, fmt.Errorf("%w: those are their roles already", errConflict)
		}
		return o.Email, o.Name, staffDetail{Roles: d.Roles, Was: o.Roles}, nil
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, _ func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		d, err := readStaffDetail(q.Detail)
		if err != nil {
			return nil, err
		}
		if d.Was == nil {
			d.Was = []ops.Role{} // they had none: hold them to that too
		}
		if err := ops.SetRolesTx(r.Context(), tx, q.Target, d.Was, d.Roles, operatorFrom(r.Context()).Actor(), map[string]any{"asked_by": q.AskedBy, "request": q.ID}); err != nil {
			return nil, err
		}
		return func(map[string]any) {
			s.mailStaff(r.Context(), []string{q.Target}, "Taskiem staff: your role has changed",
				fmt.Sprintf("You are now: %s.\n\nThe console shows what that includes: %s/ops\n", roleNames(d.Roles), strings.TrimRight(s.PublicURL, "/")))
		}, nil
	}}

func roleNames(roles []ops.Role) string {
	names := make([]string, len(roles))
	for i, r := range roles {
		n := strings.ReplaceAll(string(r), "_", "-")
		names[i] = strings.ToUpper(n[:1]) + n[1:]
	}
	return strings.Join(names, ", ")
}

// sendEnrolLink emails a one-time link to the person it is for, and says
// how that went: "sent", "failed", or "no_mail" when Taskiem cannot send
// email. The link itself is never shown to whoever approved or asked: with
// it, one Owner alone could be a second person.
func (s *Server) sendEnrolLink(ctx context.Context, email, tok string) string {
	if !s.canMail() {
		return "no_mail"
	}
	// They are on the staff now, whether or not the page still waits.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
	defer cancel()
	body := fmt.Sprintf("You have been added to Taskiem's staff.\n\nOpen this on the phone or computer you will work from, to make the passkey that signs you in:\n%s\n\n"+
		"It works once, for %d hours. Do not forward it: whoever opens it signs in as you. If you did not expect this, ignore it and tell someone at Taskiem.\n",
		ops.EnrolURL(s.PublicURL, tok), int(ops.EnrolTTL.Hours()))
	if err := s.sendMail(ctx, email, "Your Taskiem staff account", body); err != nil {
		s.Logger.Error("an enrolment link was not sent", "err", err)
		return "failed"
	}
	return "sent"
}

// opsStaff lists everyone who has or had a staff account.
func (s *Server) opsStaff(w http.ResponseWriter, r *http.Request) {
	list, err := ops.List(r.Context(), s.Store.Pool)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	st, err := ops.StandingOf(r.Context(), s.Store.Pool, operatorFrom(r.Context()).ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"staff": nonNil(list), "can_mail": s.canMail(), "alone": st.Alone})
}

// opsStaffOff turns someone off: their sessions end now.
func (s *Server) opsStaffOff(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "no such person")
		return
	}
	var req struct {
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	req.Reason = strings.TrimSpace(req.Reason)
	if req.Reason == "" || utf8.RuneCountInString(req.Reason) > 500 {
		writeErr(w, http.StatusUnprocessableEntity, "give a reason (up to 500 characters)")
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.staff.off", id.String()) {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	var email string
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) (err error) {
		email, err = ops.OffTx(ctx, tx, id, o.ID, o.Actor(), req.Reason)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	// The other Owners hear of it, and the one turned off when they were an
	// Owner too: one person did this alone.
	if list, err := ops.List(ctx, s.Store.Pool); err != nil {
		s.Logger.Error("cannot tell Owners someone was turned off", "err", err)
	} else {
		var to []string
		for _, x := range list {
			if x.ID != o.ID && slices.Contains(x.Roles, ops.Owner) && (x.Status == "active" || x.ID == id) {
				to = append(to, x.Email)
			}
		}
		s.mailStaff(ctx, to, "Taskiem staff: someone was turned off",
			fmt.Sprintf("%s turned off %s. They are signed out.\n\nWhy is in the platform audit: %s/ops/audit?action=operator.disable&about=%s\n", o.Email, email, strings.TrimRight(s.PublicURL, "/"), url.QueryEscape(email)))
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "status": "disabled"})
}

// opsStaffLink emails someone who has never signed in a new enrolment
// link: the first was lost, or lapsed. One who has a passkey, or signs in
// with single sign-on, gets another way in from the CLI only.
func (s *Server) opsStaffLink(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "no such person")
		return
	}
	var req struct {
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.staff.link", id.String()) {
		return
	}
	ctx := r.Context()
	list, err := ops.List(ctx, s.Store.Pool)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	i := slices.IndexFunc(list, func(o ops.Operator) bool { return o.ID == id && o.Status == "active" })
	switch {
	case i < 0:
		writeErr(w, http.StatusNotFound, "no such person")
		return
	case list[i].Passkeys > 0 || list[i].SSO:
		writeErr(w, http.StatusConflict, "they can sign in already; a lost passkey is replaced from the command line (taskiem operators reset, then enrol)")
		return
	case !s.canMail():
		writeErr(w, http.StatusConflict, "Taskiem cannot send email yet: make the link from the command line (taskiem operators enrol)")
		return
	}
	var tok string
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) (err error) {
		tok, err = ops.EnrolTx(ctx, tx, list[i].Email, ops.EnrolTTL, operatorFrom(ctx).Actor())
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	if s.sendEnrolLink(ctx, list[i].Email, tok) != "sent" {
		writeErr(w, http.StatusBadGateway, "the email was not sent: try again")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}
