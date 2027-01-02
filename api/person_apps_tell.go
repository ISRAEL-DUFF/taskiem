package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
)

// Messages a company starts (docs/contracts/app-v1.md, "Messages you
// start"; spec §12.4), and workflows that answered after the person left.

// appTellOut is what a message's card says beside its answer.
type appTellOut struct {
	// Kind is due, done, changed, ask, security or offer.
	Kind string `json:"kind"`
	// Yes and No are the buttons of an ask; Said is which was pressed.
	Yes  string `json:"yes,omitempty"`
	No   string `json:"no,omitempty"`
	Said *bool  `json:"said,omitempty"`
}

// tellAppPerson is POST /v1/app/tell, from the company's own system: a
// message to one person who added its app. The same id twice is once.
func (s *Server) tellAppPerson(w http.ResponseWriter, r *http.Request) {
	ctx, tenant := r.Context(), principalFrom(r.Context()).TenantID
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, bizapps.MaxResponse))
	if err != nil {
		writeErr(w, http.StatusRequestEntityTooLarge, "A message is at most 64 KB.")
		return
	}
	var who appWho
	var card appCard
	var a *personApp
	var after time.Time
	fresh, soon := false, false
	// Whose it is, for the version they have; the rest is read whole below.
	var whose struct {
		Customer string `json:"customer"`
	}
	_ = json.Unmarshal(raw, &whose)
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		if a, err = liveAppTx(ctx, tx, tenant, whose.Customer); err != nil {
			return err
		}
		if a.Status != "live" {
			return customerSendErr{http.StatusConflict, "Your app is not live, so it writes to nobody."}
		}
		t, err := bizapps.ReadTell(raw, a.Doc, a.Links)
		if err != nil {
			return customerSendErr{http.StatusUnprocessableEntity, strings.TrimPrefix(err.Error(), "bizapps: ")}
		}
		// One at a time to each person, so that what is counted is so.
		var one int
		if err := tx.QueryRow(ctx, `SELECT 1 FROM app_customers WHERE tenant_id = $1 AND customer_id = $2 FOR UPDATE`, tenant, t.Customer).Scan(&one); err != nil {
			return err
		}
		var messages, offers bool
		if err := tx.QueryRow(ctx, `SELECT person_id, space_id, messages, offers FROM taskiem_app_tell_to($1, $2)`, tenant, t.Customer).Scan(&who.person, &who.space, &messages, &offers); err != nil {
			return err
		}
		body, _ := json.Marshal([]any{t.Kind, t.Shown, t.Yes, t.No, t.For})
		sum := sha256.Sum256(body)
		digest := hex.EncodeToString(sum[:])
		reply := bizapps.Reply{Answer: t.Shown}
		draw := func(id uuid.UUID, state string, until *time.Time) {
			card = newAppCard(a)
			card.Request = &id
			card.reply(reply)
			card.View, card.Tell = "told", &appTellOut{Kind: t.Kind, Yes: t.Yes, No: t.No}
			if t.Kind == bizapps.TellAsk {
				card.State, card.Until = state, until
			}
		}
		var was, wasState string
		var wasID uuid.UUID
		var wasUntil *time.Time
		var lost, being bool
		err = tx.QueryRow(ctx, `SELECT digest, id, state, wait_until, `+appNotShown+`, `+appBeingShown+` FROM app_requests WHERE tenant_id = $1 AND customer_id = $2 AND ref = $3`, tenant, t.Customer, t.ID).
			Scan(&was, &wasID, &wasState, &wasUntil, &lost, &being)
		switch {
		case err == nil && was == digest:
			if soon = lost && being; lost && !being {
				draw(wasID, wasState, wasUntil) // kept, and never put in their chat
				fresh = true
			}
			return nil
		case err == nil:
			return customerSendErr{http.StatusConflict, "You sent them another message with this id. Give each its own."}
		case !errors.Is(err, pgx.ErrNoRows):
			return err
		case !messages:
			return customerSendErr{http.StatusConflict, "They muted your messages."}
		case t.Kind == bizapps.TellOffer && !offers:
			return customerSendErr{http.StatusConflict, "They have not turned your offers on."}
		}
		rows, err := tx.Query(ctx, `SELECT command, created_at FROM app_requests WHERE tenant_id = $1 AND person_id = $2 AND kind = 'tell' AND created_at > now() - interval '8 days' ORDER BY created_at DESC LIMIT 100`, tenant, who.person)
		if err != nil {
			return err
		}
		told, err := pgx.CollectRows(rows, pgx.RowToStructByPos[bizapps.Told])
		if err != nil {
			return err
		}
		now := s.appNow()
		if at, why := bizapps.TellAfter(t.Kind, now, lagos(), told); why != "" {
			after = at
			return customerSendErr{http.StatusTooManyRequests, why + " Send it again after " + at.In(lagos()).Format("15:04 on Monday 2 January") + " (Nigerian time)."}
		}
		id := uuid.Must(uuid.NewV7())
		env, err := s.sealAppBody(ctx, tx, tenant, t.Customer, reply)
		if err != nil {
			return err
		}
		state, until := "done", (*time.Time)(nil)
		if t.Kind == bizapps.TellAsk {
			end := t.Until(now)
			state, until = "asking", &end
		}
		draw(id, state, until)
		_, err = tx.Exec(ctx, `INSERT INTO app_requests (id, tenant_id, person_id, customer_id, version, kind, command, state, reads, answer, ref, digest, wait_until, created_at, ended_at)
			VALUES ($1, $2, $3, $4, $5, 'tell', $6, $7, true, $8, $9, $10, $11, $12, CASE WHEN $7 = 'done' THEN $12::timestamptz END)`,
			id, tenant, who.person, t.Customer, a.Version, t.Kind, state, env, t.ID, digest, until, now)
		fresh = err == nil
		return err
	})
	var said customerSendErr
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		writeErr(w, http.StatusNotFound, "Nobody with that id has your app.")
		return
	case errors.As(err, &said):
		if said.code == http.StatusTooManyRequests {
			w.Header().Set("Retry-After", strconv.Itoa(int(max(time.Until(after), time.Second).Seconds())+1))
		}
		writeErr(w, said.code, said.msg)
		return
	case err != nil:
		s.fail(w, r, err)
		return
	}
	if soon {
		notShownYet(w)
		return
	}
	if fresh {
		m, ok := s.showAppCard(ctx, tenant, who, card)
		if !ok {
			notShownYet(w)
			return
		}
		// Other people see phones: never what it is about.
		s.background(ctx, "app told", func(ctx context.Context) {
			s.tellAppReaders(ctx, tenant, who, a.Doc.Name+" has a message for you", a.Handle)
			if !who.inside() {
				s.chatLater(ctx, who, tenant, m, "tg.app.message")
			}
		})
	}
	w.WriteHeader(http.StatusNoContent)
}

// appNotShown: a message, or an answer that came later, that was kept and is
// not in the person's chat; appBeingShown: kept so lately that it is being
// put there.
const (
	appNotShown   = `(shown_at IS NULL)`
	appBeingShown = `(COALESCE(ended_at, created_at) > now() - interval '20 seconds')`
)

// showAppCard puts a company's card in the person's chat and keeps that it
// is there; false when it could not, and the company sends it again.
func (s *Server) showAppCard(ctx context.Context, tenant uuid.UUID, who appWho, card appCard) (TaskiemMessage, bool) {
	ctx = context.WithoutCancel(ctx)
	m, err := s.keepAppCard(ctx, who, card)
	if err == nil && !m.kept {
		err = errors.New("the chat did not keep it")
	}
	if err == nil {
		err = s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE app_requests SET shown_at = now() WHERE id = $1`, card.Request)
			return err
		})
	}
	if err != nil {
		s.Logger.Error("apps: a company's card was kept, but not put in the chat", "request", card.Request, "err", err)
	}
	return m, err == nil || m.kept
}

// notShownYet asks a company to send the same again.
func notShownYet(w http.ResponseWriter) {
	w.Header().Set("Retry-After", "30")
	writeErr(w, http.StatusServiceUnavailable, "We have this, and could not show it yet. Send the same again in half a minute.")
}

// appNow is the time a message's limits go by; tests set it.
func (s *Server) appNow() time.Time {
	if s.AppNow != nil {
		return s.AppNow()
	}
	return time.Now()
}

// sayAppRequest is POST /v1/me/app-requests/{id}/say {yes}: the yes or no
// to a message of kind ask, told to the company.
func (s *Server) sayAppRequest(w http.ResponseWriter, r *http.Request) {
	who := s.appWhoOf(r)
	var req struct {
		Yes *bool `json:"yes"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Yes == nil {
		s.personFail(w, r, customerSendErr{http.StatusUnprocessableEntity, "Say yes or no."})
		return
	}
	card, err := s.sayAppAsk(r.Context(), who, chi.URLParam(r, "id"), *req.Yes)
	s.saidApp(w, r, who, card, err)
}

func (s *Server) sayAppAsk(ctx context.Context, who appWho, id string, yes bool) (appCard, error) {
	req, a, err := s.myAppRequest(ctx, who.person, id)
	if err != nil {
		return appCard{}, err
	}
	card := newAppCard(a)
	switch {
	case a.Status != "live":
		return s.offApp(ctx, who.person, a, card), nil
	case !s.appUseAllowed(who, a):
		return card, errAppBusy
	}
	account, err := s.appOwnOf(ctx, who, a)
	if err != nil {
		return card, err
	}
	j := &appJob{id: req, reads: true}
	var ref string
	err = s.appDoorTx(ctx, who.person, a.Tenant, "app.use", nil, func(tx pgx.Tx) error {
		var state string
		var said *bool
		if err := tx.QueryRow(ctx, `SELECT `+appStateNow+`, COALESCE(ref, ''), said, tries FROM app_requests WHERE id = $1 AND person_id = $2 AND kind = 'tell' AND command = 'ask' FOR UPDATE`, req, who.person).Scan(&state, &ref, &said, &j.tries); err != nil {
			return err
		}
		switch {
		case state == "expired":
			return customerSendErr{http.StatusConflict, "That waited too long to be answered."}
		case state == "unknown" && said != nil && *said != yes:
			return customerSendErr{http.StatusConflict, a.Doc.Name + " may have your other answer already. Ask " + a.Doc.Name + " itself to change it."}
		case state == "working":
			return customerSendErr{http.StatusConflict, "That is on its way."}
		case state != "asking" && state != "unknown":
			return customerSendErr{http.StatusConflict, "That was answered already."}
		}
		j.unsure = state == "unknown"
		var err error
		if j.cust, err = s.appCustomerTx(ctx, tx, who, a, account); err != nil {
			return err
		}
		if j.conn, err = loadAppConn(ctx, tx, a.Tenant); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE app_requests SET state = 'working', said = $2, tries = tries + 1, ended_at = now(), asked_by = COALESCE($3, asked_by) WHERE id = $1`, req, yes, uuidOrNil(who.by))
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return card, errAppRequestGone
	}
	if err != nil {
		return card, err
	}
	// The same number each time: the company counts it once.
	res, t, err := s.sendApp(ctx, a, j.conn, bizapps.Call{ID: bizapps.RequestID(req, false), Timeout: bizapps.CommandTimeout,
		Request: bizapps.Request{Kind: bizapps.KindEvent, Customer: j.cust, Channel: "app", Mode: bizapps.ModeLive, Event: &bizapps.Event{ID: ref, Yes: yes}}}, true)
	if err != nil {
		return card, err
	}
	ctx = context.WithoutCancel(ctx)
	if t != nil && t.Kind != bizapps.Nonsense {
		// Asked still; or, when it may have arrived, only the same again.
		state := "asking"
		if t.Maybe || j.unsure {
			state = "unknown"
		}
		if err := s.tenantTx(ctx, a.Tenant, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE app_requests SET state = $2, said = CASE WHEN $2 = 'unknown' THEN said END, trouble = $3, why = $4, ended_at = CASE WHEN $2 = 'unknown' THEN now() END WHERE id = $1`, req, state, t.Kind, cutRunes(t.Why, 500))
			return err
		}); err != nil {
			return card, err
		}
		return card, customerSendErr{http.StatusConflict, a.Doc.Name + " is not answering now. Try again in a while."}
	}
	// What came may not be one that can be shown; their answer arrived.
	reply := res.Reply
	if t != nil || !reply.Ends() || reply.Empty() {
		reply = bizapps.Reply{Answer: &bizapps.Answer{Type: bizapps.TypeText, Text: a.Doc.Name + " has your answer."}}
	}
	state := "done"
	if reply.Sorry != nil {
		state = "sorry"
	}
	if err := s.tenantTx(ctx, a.Tenant, func(tx pgx.Tx) error {
		return s.keepAppAnswer(ctx, tx, a.Tenant, j, state, reply, t, res.Took)
	}); err != nil {
		return card, err
	}
	card.Request = &req
	card.reply(reply)
	return card, nil
}

// TellAppRuns tells each person whose request a workflow finished after
// they left the chat, and answers how many were told. The card there fills
// itself in when it is opened (fillApps).
func (s *Server) TellAppRuns(ctx context.Context) (int, error) {
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, request_id, run_id, person_id, customer_id, reads FROM taskiem_app_runs_over(50)`)
	if err != nil {
		return 0, err
	}
	type over struct {
		Tenant, Request, Run, Person uuid.UUID
		Customer                     string
		Reads                        bool
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[over])
	if err != nil {
		return 0, err
	}
	n := 0
	var errs []error
	for _, o := range list {
		told, err := s.tellAppRun(ctx, o.Tenant, o.Request, o.Run, o.Person, o.Customer, o.Reads)
		if err != nil {
			s.Logger.Warn("apps: telling a person a workflow is done", "request", o.Request, "err", err)
			errs = append(errs, err)
		}
		if told {
			n++
		}
	}
	return n, errors.Join(errs...)
}

func (s *Server) tellAppRun(ctx context.Context, tenant, req, run, person uuid.UUID, customer string, reads bool) (bool, error) {
	reply, t, ended, err := s.appToolReply(ctx, tenant, customer, run, reads, false)
	if err != nil || !ended {
		return false, err
	}
	var a *personApp
	var failed *appPayRow
	var who appWho
	err = s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		var state string
		if err := tx.QueryRow(ctx, `SELECT state FROM app_requests WHERE id = $1 FOR UPDATE SKIP LOCKED`, req).Scan(&state); errors.Is(err, pgx.ErrNoRows) || err == nil && state != "working" {
			return nil // seen meanwhile, or another server's
		} else if err != nil {
			return err
		}
		var err error
		if a, err = liveAppTx(ctx, tx, tenant, customer); err != nil {
			return err
		}
		end := "done"
		if t != nil {
			end = "trouble"
			if failed, err = failedPaidTx(ctx, tx, req); err != nil {
				return err
			}
		}
		var space *uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT taskiem_app_request_space($1, $2)`, tenant, req).Scan(&space); err != nil {
			return err
		}
		if who.person = person; space != nil {
			if who, err = s.appWhoAsked(ctx, tx, tenant, req, person, *space); err != nil {
				return err
			}
		}
		return s.keepAppAnswer(ctx, tx, tenant, &appJob{id: req, cust: bizapps.Customer{ID: customer}}, end, reply, t, 0)
	})
	if err != nil || a == nil {
		return false, err
	}
	s.alarmPaidRun(ctx, failed, a.Doc.Name)
	s.tellAppReaders(ctx, tenant, who, a.Doc.Name+" answered you", a.Handle)
	if !who.inside() {
		s.chatRequestLater(ctx, person, tenant, req, "tg.app.answered")
	}
	return true, nil
}
