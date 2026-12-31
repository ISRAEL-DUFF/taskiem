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

	"github.com/israel-duff/taskiem/engine/ops"
	phonenum "github.com/israel-duff/taskiem/engine/phone"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// What people asked about their data, in the console
// (docs/operator-console.md#data-requests, docs/runbooks/data-requests.md):
// the log of data_requests.go, writing to an account's owner, and deleting
// an account for its person, which takes two people.

// opsDataRequest is a request as the console shows it.
type opsDataRequest struct {
	ID          int64      `json:"id"`
	Kind        string     `json:"kind"`
	Contact     string     `json:"contact"` // masked once closed
	Note        string     `json:"note"`
	ReceivedOn  string     `json:"received_on"`
	DueOn       string     `json:"due_on"`
	Late        bool       `json:"late"`
	Person      *uuid.UUID `json:"person"` // the account whose owner was written to
	WarnedAt    *time.Time `json:"warned_at"`
	DeleteFrom  *time.Time `json:"delete_from"` // when the wait after it ends
	ClosedAt    *time.Time `json:"closed_at"`
	ClosedBy    *string    `json:"closed_by"`
	Outcome     *string    `json:"outcome"`
	ClosingNote *string    `json:"closing_note"`
	// Deleting is that someone asked to delete the account for it, and that
	// waits in Requests.
	Deleting bool `json:"deleting"`
}

// opsDataRequestsShown is how many closed requests a page has, the last
// closed first.
const opsDataRequestsShown = 200

func (s *Server) opsDataRequests(w http.ResponseWriter, r *http.Request) {
	closed := r.URL.Query().Get("state") == "closed"
	list, err := DataRequests(r.Context(), s.Store.Pool, closed)
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	asked, err := ops.Requests(r.Context(), s.Store.Pool, true)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	deleting := map[int64]bool{}
	for _, q := range asked {
		var d personDelete
		if q.Kind == "person.delete" && json.Unmarshal(q.Detail, &d) == nil {
			deleting[d.DataRequest] = true
		}
	}
	today, out := dayInLagos(time.Now()), []opsDataRequest{}
	for _, d := range list {
		if (d.ClosedAt != nil) != closed || len(out) == opsDataRequestsShown && closed {
			continue
		}
		v := opsDataRequest{ID: d.ID, Kind: d.Kind, Contact: d.Contact, Note: d.Note, ReceivedOn: d.ReceivedOn.Format(time.DateOnly), DueOn: d.DueOn.Format(time.DateOnly),
			Late: !closed && d.DueOn.Before(today), Person: d.Person, WarnedAt: d.WarnedAt, ClosedAt: d.ClosedAt, ClosedBy: d.ClosedBy, Outcome: d.Outcome, ClosingNote: d.ClosingNote, Deleting: deleting[d.ID]}
		if d.WarnedAt != nil {
			from := d.WarnedAt.Add(deleteWait)
			v.DeleteFrom = &from
		}
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, map[string]any{"requests": out, "today": today.Format(time.DateOnly)})
}

// opsDataFail answers what was refused in its words, and logs what else
// went wrong with it (an SMS that did not go).
func (s *Server) opsDataFail(w http.ResponseWriter, r *http.Request, err error) {
	var said refusal
	switch {
	case errors.Is(err, ErrNoDataRequest):
		writeErr(w, http.StatusNotFound, ErrNoDataRequest.Error())
	case errors.Is(err, errOpsNotFound):
		writeErr(w, http.StatusNotFound, errOpsNotFound.Error())
	case errors.As(err, &said):
		if err.Error() != said.Error() {
			s.Logger.Warn("data requests", "err", err)
		}
		writeErr(w, http.StatusConflict, said.Error())
	default:
		s.opsDBFail(w, r, err)
	}
}

func (s *Server) opsDataRequestAdd(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Kind     string     `json:"kind"`
		From     string     `json:"from"`
		Note     string     `json:"note"`
		Received string     `json:"received"` // a day, today without
		StepUp   *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	var day time.Time
	if req.Received != "" {
		var err error
		if day, err = time.Parse(time.DateOnly, req.Received); err != nil {
			writeErr(w, http.StatusUnprocessableEntity, "say the day they wrote")
			return
		}
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.data.add", req.Kind) {
		return
	}
	id, due, err := AddDataRequest(r.Context(), s.Store.Pool, req.Kind, req.From, req.Note, day, operatorFrom(r.Context()).Actor())
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "due_on": due.Format(time.DateOnly)})
}

// opsDataRequestID is the request's number in the address.
func opsDataRequestID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeErr(w, http.StatusNotFound, ErrNoDataRequest.Error())
		return 0, false
	}
	return id, true
}

// opsDataRequestLook finds the account a request is about, and what stops
// it from being deleted. A POST, and counted with the searches for people,
// as opsFindPerson is.
func (s *Server) opsDataRequestLook(w http.ResponseWriter, r *http.Request) {
	id, ok := opsDataRequestID(w, r)
	if !ok {
		return
	}
	var req struct {
		Who string `json:"who"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	if _, err := openDataRequest(ctx, s.Store.Pool, id); err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	busy := false
	err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) (err error) {
		if busy, err = opsFindsBusyTx(ctx, tx, o); err != nil || busy {
			return err
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "account.find", "data request "+strconv.FormatInt(id, 10), nil)
	})
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	if busy {
		writeErr(w, http.StatusTooManyRequests, opsFindsBusyWords)
		return
	}
	a, err := s.FindAccount(ctx, req.Who, o.Actor())
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"account": map[string]any{
		"id": a.Person, "status": a.Status, "name": a.masked(), "phone": a.maskedNumber(), "email": maskedIf(a.Email), "email_confirmed": a.EmailConfirmed,
		"created_at": a.CreatedAt, "last_used_at": a.LastUsedAt, "businesses": nonNil(a.Businesses), "stops": nonNil(a.Stops)}})
}

func maskedIf(email string) string {
	if email == "" {
		return ""
	}
	return maskEmail(email)
}

func (a *Account) maskedNumber() string {
	if a.Number == nil {
		return ""
	}
	return whatsapp.MaskNumber(*a.Number)
}

// masked names an account to staff: its number or its email, masked.
func (a *Account) masked() string {
	if n := a.maskedNumber(); n != "" {
		return n
	}
	if e := maskedIf(a.Email); e != "" {
		return e
	}
	return "an account with no phone or email"
}

func (s *Server) opsDataRequestWarn(w http.ResponseWriter, r *http.Request) {
	id, ok := opsDataRequestID(w, r)
	if !ok {
		return
	}
	var req struct {
		Person uuid.UUID  `json:"person"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.data.warn", fmt.Sprintf("%d/%s", id, req.Person)) {
		return
	}
	sent, from, err := s.WarnDeletion(r.Context(), req.Person.String(), id, operatorFrom(r.Context()).Actor())
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sent_to": sent, "delete_from": from})
}

// dataAnswers is what Taskiem writes to someone who asked for a copy of
// their data, or to correct it: where they do it themselves, signed in. It
// says nothing of any account, or that there is one, so it can go to
// whoever wrote, before anyone knows who they are.
var dataAnswers = map[string]struct{ subject, body, sms, note string }{
	"copy": {"A copy of your Taskiem data",
		"You asked us for a copy of your data. You can download it yourself: sign in to Taskiem and open Settings, Privacy, Get a copy of your data.\n\n%s\n\n" +
			"It has your account, chats, orders, payments and what you saved. What a business keeps about you is that business's: ask them for it.",
		"Taskiem: download a copy of your data yourself. Sign in and open Settings, Privacy, Get a copy of your data: %s", "Taskiem wrote to them how to download their copy."},
	"correct": {"Correcting your Taskiem details",
		"You asked us to correct your details. You can change your name, phone, email, photo and addresses yourself: sign in to Taskiem and open Settings.\n\n%s\n\n" +
			"What a business has wrong about you is that business's: ask them to correct it.",
		"Taskiem: change your name, phone, email and addresses yourself. Sign in and open Settings: %s", "Taskiem wrote to them how to correct their details."},
}

var dataAnswerPages = map[string]string{"copy": "/you/settings/copy", "correct": "/you/settings"}

// opsDataRequestAnswer writes to who asked for a copy or a correction where
// they do it, and closes the request. It is closed only once the message
// went.
func (s *Server) opsDataRequestAnswer(w http.ResponseWriter, r *http.Request) {
	id, ok := opsDataRequestID(w, r)
	if !ok {
		return
	}
	var req struct {
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.data.answer", strconv.FormatInt(id, 10)) {
		return
	}
	ctx := r.Context()
	d, err := openDataRequest(ctx, s.Store.Pool, id)
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	a, ok := dataAnswers[d.Kind]
	if !ok {
		s.opsDataFail(w, r, refuse("only a copy or a correction is answered this way: write to them yourself"))
		return
	}
	link := strings.TrimRight(s.PublicURL, "/") + dataAnswerPages[d.Kind]
	number, numErr := phonenum.Normalise(d.Contact)
	switch {
	case strings.Contains(d.Contact, "@") && s.mailOn():
		body := fmt.Sprintf(a.body, link) + "\n\nIf you cannot sign in, or cannot find something there, write to us again" + s.writeTo() + "."
		err = s.sendMail(ctx, d.Contact, a.subject, body)
	case !strings.Contains(d.Contact, "@") && numErr == nil && s.CodeSMS != nil:
		err = s.CodeSMS.SendCode(ctx, number, fmt.Sprintf(a.sms, link))
	default:
		err = refuse("Taskiem cannot send to where they wrote from: write to them yourself, then close it")
	}
	if err != nil {
		var said refusal
		if !errors.As(err, &said) {
			s.Logger.Error("a data request's answer did not go", "err", err)
			err = refuse("it could not be sent, so it is still open: try again, or write to them yourself")
		}
		s.opsDataFail(w, r, err)
		return
	}
	if err := CloseDataRequest(ctx, s.Store.Pool, id, "done", a.note, operatorFrom(ctx).Actor()); err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "outcome": "done"})
}

func (s *Server) opsDataRequestClose(w http.ResponseWriter, r *http.Request) {
	id, ok := opsDataRequestID(w, r)
	if !ok {
		return
	}
	var req struct {
		Outcome string     `json:"outcome"`
		Note    string     `json:"note"`
		StepUp  *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.data.close", fmt.Sprintf("%d/%s", id, req.Outcome)) {
		return
	}
	if err := CloseDataRequest(r.Context(), s.Store.Pool, id, req.Outcome, req.Note, operatorFrom(r.Context()).Actor()); err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "outcome": req.Outcome})
}

// personDelete is what a request to delete an account says besides whose
// it is.
type personDelete struct {
	DataRequest int64 `json:"data_request"`
	// ThoughUsed deletes one used since its owner was written to: they
	// proved it is theirs, and someone else uses it.
	ThoughUsed bool `json:"though_used,omitempty"`
}

// opsPersonDelete deletes an account for its person. Its reason is how
// staff made sure of them, and closes the data request with it; where they
// wrote from is told it is done, as nobody can read that any more.
var opsPersonDelete = opsRequestKind{title: "Delete an account", ask: ops.DataRequests, approve: ops.DataRequests, forGood: true,
	check: func(s *Server, r *http.Request, target string, detail json.RawMessage) (string, string, any, error) {
		ctx := r.Context()
		person, err := uuid.Parse(target)
		if err != nil {
			return "", "", nil, fmt.Errorf("%w: an account to delete is named by its id", errBadRequest)
		}
		var p personDelete
		if err := json.Unmarshal(detail, &p); err != nil || p.DataRequest <= 0 {
			return "", "", nil, fmt.Errorf("%w: say which data request it is for", errBadRequest)
		}
		a, err := s.accountFor(ctx, person.String())
		if err != nil {
			return "", "", nil, err
		}
		if err := a.stopped(); err != nil {
			return "", "", nil, err
		}
		return person.String(), a.masked(), p, platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
			return deletionHeldTx(ctx, tx, p.DataRequest, person, p.ThoughUsed)
		})
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, _ func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		ctx := r.Context()
		var p personDelete
		if err := json.Unmarshal(q.Detail, &p); err != nil {
			return nil, err
		}
		d, err := openDataRequest(ctx, s.Store.Pool, p.DataRequest)
		if err != nil {
			return nil, err
		}
		a, err := s.accountFor(ctx, q.Target)
		if err != nil {
			return nil, err
		}
		if err := a.stopped(); err != nil {
			return nil, err
		}
		if err := s.deleteAccountForTx(ctx, tx, a, d, q.Reason, operatorFrom(ctx).Actor(), p.ThoughUsed); err != nil {
			return nil, err
		}
		return func(out map[string]any) {
			// Where they wrote from is hidden now, so whoever approves it
			// tells them when Taskiem cannot.
			if out["told"] = s.sayDeleted(ctx, d.Contact); out["told"] == false {
				out["tell"] = d.Contact
			}
		}, nil
	}}

// sayDeleted answers who asked for an account to be deleted, where they
// wrote from, and reports whether it could try.
func (s *Server) sayDeleted(ctx context.Context, contact string) bool {
	number, err := phonenum.Normalise(contact)
	byEmail := strings.Contains(contact, "@")
	if byEmail && !s.mailOn() || !byEmail && (err != nil || s.CodeSMS == nil) {
		return false
	}
	s.background(ctx, "account deleted, answered", func(ctx context.Context) {
		var err error
		if byEmail {
			err = s.sendMail(ctx, contact, "Your Taskiem account is deleted", "You asked us to delete your Taskiem account. It is done, and cannot be undone.\n\n"+
				"What a business you dealt with keeps about you, such as your orders, is that business's: ask them about it.")
		} else {
			err = s.CodeSMS.SendCode(ctx, number, "Taskiem: your account is deleted, as you asked.")
		}
		if err != nil {
			s.Logger.Error("the person whose account was deleted was not told", "err", err)
		}
	})
	return true
}

// opsKeepNumber is KeepNumber from the person's page: their number is
// still theirs, so a code signs them in.
func (s *Server) opsKeepNumber(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "person")
	if !ok {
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
	why, err := aNote(req.Reason, "how you made sure it is them")
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.person.keep_number", id.String()) {
		return
	}
	ctx := r.Context()
	asked, err := s.asksNewNumber(ctx, id, nil)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	a, err := s.accountFor(ctx, id.String())
	if err == nil && (!asked || a.Number == nil) {
		err = refuse("they are not asked whether the number is new to them: a code to it signs them in, or the account has no number any more")
	}
	if err == nil {
		err = KeepNumber(ctx, s.Store.Pool, *a.Number, why, operatorFrom(ctx).Actor())
	}
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}
