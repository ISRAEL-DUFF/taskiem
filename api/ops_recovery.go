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
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/ops"
	phonenum "github.com/israel-duff/taskiem/engine/phone"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Recovering an account (decision 0089,
// docs/operator-console.md#recover-an-account): someone who lost every way
// in gets theirs back with the number they have now. Support asks, with how
// the person proved who they are, and an Owner agrees; every contact the
// account has is told and can stop it; and it takes recoveryWait, in which
// the new number says yes. What it changes is in migration 02170.

const (
	// recoveryWait is how long a contact has to stop it.
	recoveryWait = 72 * time.Hour
	// recoveryPayAfter is how much longer payments out are on hold.
	recoveryPayAfter = 72 * time.Hour
	// recoveryLapse is how long past its wait one stays whose new number
	// never said yes.
	recoveryLapse = 11 * 24 * time.Hour
)

// recoveryProofs is what can show who someone is. Two are needed, and staff
// keep no copy of any.
var recoveryProofs = []string{
	"id",       // a government ID in the account's name, shown on a video call
	"history",  // what only they would know: when they joined, whom they dealt with
	"email",    // they wrote from the account's confirmed email
	"business", // another owner of their business says it is them
	"number",   // the phone network's paper that the account's number is theirs
	"bank",     // a bank account in their name that the account pays out to
}

func (s *Server) opsRecoveryRoutes(r chi.Router) {
	r.Post("/accounts/{id}/recovery/stop", s.opsRecoveryStop)
	r.Post("/accounts/{id}/recovery/resend", s.opsRecoveryResend)
}

// opsRecovery is a recovery as staff see it.
type opsRecovery struct {
	ID          uuid.UUID  `json:"id"`
	Person      uuid.UUID  `json:"person"`
	Number      string     `json:"number"` // masked
	KeepEmail   bool       `json:"keep_email"`
	EmailOnly   bool       `json:"email_only"`
	Proofs      []string   `json:"proofs"`
	Note        string     `json:"note"`
	AskedBy     string     `json:"asked_by"`
	StartedBy   string     `json:"started_by"`
	StartedAt   time.Time  `json:"started_at"`
	EndsAt      time.Time  `json:"ends_at"`
	ConfirmedAt *time.Time `json:"confirmed_at"`
	StoppedAt   *time.Time `json:"stopped_at"`
	StoppedBy   *string    `json:"stopped_by"`
	StoppedWhy  *string    `json:"stopped_why"`
	DoneAt      *time.Time `json:"done_at"`
	PaysFrom    *time.Time `json:"pays_from"`
	PaidAt      *time.Time `json:"paid_at"`
	Problem     *string    `json:"problem"`
}

func opsRecoveriesTx(ctx context.Context, tx pgx.Tx, person *uuid.UUID) ([]opsRecovery, error) {
	list, err := opsRows[opsRecovery](ctx, tx, `SELECT id, user_id, number, keep_email, email_only, proofs, note, asked_by, started_by, started_at, ends_at, confirmed_at, stopped_at, stopped_by,
		stopped_why, done_at, pays_from, paid_at, problem FROM taskiem_ops_recoveries($1)`, person)
	for i := range list {
		list[i].Number = whatsapp.MaskNumber(list[i].Number)
	}
	return list, err
}

// opsRecoverAsked reports whether recovering someone's account waits in
// Requests.
func (s *Server) opsRecoverAsked(ctx context.Context, person uuid.UUID) (bool, error) {
	reqs, err := ops.Requests(ctx, s.Store.Pool, true)
	return slices.ContainsFunc(reqs, func(q ops.Request) bool { return q.Kind == "person.recover" && q.Target == person.String() }), err
}

// recoverAsk is what a request to recover an account carries.
type recoverAsk struct {
	Number     string      `json:"number"`
	KeepEmail  bool        `json:"keep_email"`
	EmailOnly  bool        `json:"email_only,omitempty"`
	Proofs     []string    `json:"proofs"`
	Businesses []uuid.UUID `json:"businesses,omitempty"`
}

// opsRecover starts a recovery. It is not forGood, so an Owner who is alone
// starts it at once: its own wait is longer than theirs.
var opsRecover = opsRequestKind{title: "Recover an account", ask: ops.PersonHelp, approve: ops.AccountRecover,
	check: func(s *Server, r *http.Request, target string, detail json.RawMessage) (string, string, any, error) {
		id, err := uuid.Parse(target)
		if err != nil {
			return "", "", nil, fmt.Errorf("%w: an account to recover is named by its id", errBadRequest)
		}
		var a recoverAsk
		if err := json.Unmarshal(detail, &a); err != nil {
			return "", "", nil, fmt.Errorf("%w: say the number they have now, and how they proved who they are", errBadRequest)
		}
		if a.Number, err = phonenum.Normalise(a.Number); err != nil {
			return "", "", nil, fmt.Errorf("%w: the number they have now is not a phone number", errBadRequest)
		}
		slices.Sort(a.Proofs)
		a.Proofs = slices.Compact(a.Proofs)
		for _, p := range a.Proofs {
			if !slices.Contains(recoveryProofs, p) {
				return "", "", nil, fmt.Errorf("%w: %q is no way to prove who someone is", errBadRequest, p)
			}
		}
		if len(a.Proofs) < 2 {
			return "", "", nil, fmt.Errorf("%w: it takes two different proofs that it is them", errBadRequest)
		}
		if s.CodeSMS == nil {
			return "", "", nil, refuse("this server cannot send an SMS, so the new number could not say yes")
		}
		var l *opsAccountLock
		if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) error {
			if l, err = opsLockTx(r.Context(), tx, id); errors.Is(err, errNotLocked) {
				return refuse("lock the account first: nobody should use it meanwhile")
			} else if err != nil {
				return err
			}
			list, err := opsRecoveriesTx(r.Context(), tx, &id)
			if err == nil && len(list) > 0 && list[0].StoppedAt == nil && list[0].DoneAt == nil {
				return refuse("it is being recovered already")
			}
			return err
		}); err != nil {
			return "", "", nil, err
		}
		return id.String(), l.who(), a, nil
	},
	logged: func(detail json.RawMessage) any {
		var a recoverAsk
		if json.Unmarshal(detail, &a) != nil {
			return map[string]any{}
		}
		a.Number = whatsapp.MaskNumber(a.Number)
		return a
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
		id, err := uuid.Parse(q.Target)
		if err != nil {
			return nil, err
		}
		var a recoverAsk
		if err := json.Unmarshal(q.Detail, &a); err != nil {
			return nil, err
		}
		p, err := opsPersonBriefTx(ctx, tx, id)
		if err != nil {
			return nil, err
		}
		before, err := opsHoldsTx(ctx, tx, false)
		if err != nil {
			return nil, err
		}
		stop, yes := newToken(), newToken()
		var rec uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_recovery_start($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12::interval)`, id, a.Number, a.KeepEmail, a.EmailOnly, a.Proofs, q.Reason,
			nonNil(a.Businesses), q.AskedBy, actor, hashToken(stop), hashToken(yes), recoveryWait.String()).Scan(&rec); err != nil {
			return nil, asRefusal(err)
		}
		after, err := opsHoldsTx(ctx, tx, false)
		if err != nil {
			return nil, err
		}
		holds := slices.DeleteFunc(after, func(h opsHold) bool {
			return h.Tenant == nil || slices.ContainsFunc(before, func(b opsHold) bool { return b.ID == h.ID })
		})
		if err := lockAudits(r, tx, widen, p, holds, actor, "member.recovery", "payouts.hold", id, nil); err != nil {
			return nil, err
		}
		if err := ops.AuditTx(ctx, tx, actor, "account.recovery", id.String(), map[string]any{"reason": q.Reason, "asked_by": q.AskedBy, "request": q.ID, "recovery": rec,
			"proofs": a.Proofs, "number": whatsapp.MaskNumber(a.Number), "keep_email": a.KeepEmail, "email_only": a.EmailOnly}); err != nil {
			return nil, err
		}
		return func(map[string]any) {
			s.background(ctx, "an account being recovered", func(ctx context.Context) {
				s.tellRecovery(ctx, rec, stop, false)
				s.askNewNumber(ctx, rec, yes)
				for _, h := range holds {
					if h.Name != nil {
						s.tellHold(ctx, h, true)
					}
				}
			})
		}, nil
	}}

// asRefusal is a rule of the database's (55000) as an answer in its words.
func asRefusal(err error) error {
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		switch {
		case pe.Code == "55000":
			return refuse("%s", pe.Message)
		case pe.Code == "23505" && pe.ConstraintName == "account_recoveries_standing":
			return refuse("it is being recovered already")
		}
	}
	return err
}

// recoveryContacts is where someone whose account is recovered is told.
type recoveryContacts struct {
	own       ownContacts
	number    *string
	newNumber string
	endsAt    time.Time
	emailOnly bool
}

func (s *Server) recoveryContacts(ctx context.Context, id uuid.UUID) (c recoveryContacts, err error) {
	var email *string
	err = s.Store.Pool.QueryRow(ctx, `SELECT user_id, number, whatsapp, telegram, email, new_number, ends_at, email_only FROM taskiem_recovery_contacts($1)`, id).
		Scan(&c.own.Person, &c.number, &c.own.WhatsApp, &c.own.Telegram, &email, &c.newNumber, &c.endsAt, &c.emailOnly)
	if email != nil {
		c.own.Email = *email
	}
	return c, err
}

func (s *Server) recoveryLink(token string) string {
	return strings.TrimRight(s.PublicURL, "/") + "/account-recovery#token=" + token
}

// tellRecovery tells every contact the account has that it is being
// recovered, with the link that stops it. The new number is asked instead
// (askNewNumber), so one that is also the old hears once.
func (s *Server) tellRecovery(ctx context.Context, id uuid.UUID, stop string, again bool) {
	c, err := s.recoveryContacts(ctx, id)
	if err != nil {
		s.Logger.Error("an account is being recovered, and its owner was not told", "recovery", id, "err", err)
		return
	}
	day := c.endsAt.In(lagos()).Format("Monday 2 January, 15:04")
	title := "Someone asked to get back into your Taskiem account"
	if again {
		title = "Tomorrow your Taskiem account goes to a new phone number"
	}
	body := fmt.Sprintf("Someone who says they are you told Taskiem they lost their phone. On %s your account opens with the number %s, and everything that signed in before stops working.",
		day, whatsapp.MaskNumber(c.newNumber))
	stopIt := " If it was not you, stop it now: " + s.recoveryLink(stop)
	phones := body + stopIt
	if c.emailOnly {
		phones = body + " If it was not you, write to us" + s.writeTo() + "."
	}
	told := s.tellOwn(ctx, ownContacts{Person: c.own.Person, WhatsApp: c.own.WhatsApp, Telegram: c.own.Telegram}, lang.EN, title, phones)
	told += s.tellOwn(ctx, ownContacts{Person: c.own.Person, Email: c.own.Email}, lang.EN, title, body+"\n\n"+strings.TrimSpace(stopIt))
	if c.number != nil && *c.number != c.newNumber && s.CodeSMS != nil {
		sms := "Taskiem: someone asked to move your account to another number on " + c.endsAt.In(lagos()).Format("2 Jan") + "."
		if c.emailOnly {
			sms += " Not you? Write to us" + s.writeTo() + "."
		} else {
			sms += " Not you? Stop it: " + s.recoveryLink(stop)
		}
		if err := s.CodeSMS.SendCode(ctx, *c.number, sms); err != nil {
			s.Logger.Warn("telling the old number of a recovery", "recovery", id, "err", err)
		} else {
			told++
		}
	}
	if told == 0 {
		s.Logger.Warn("an account is being recovered, and no contact of its owner could be told", "recovery", id)
	}
}

// askNewNumber texts the new number the link that says yes: a number typed
// wrong is some stranger's, who does not.
func (s *Server) askNewNumber(ctx context.Context, id uuid.UUID, yes string) {
	c, err := s.recoveryContacts(ctx, id)
	if err == nil && s.CodeSMS == nil {
		err = errSMSUnavailable
	}
	if err == nil {
		err = s.CodeSMS.SendCode(ctx, c.newNumber, "Taskiem: you asked us to open your account with this number. Say yes here, or it does not happen: "+s.recoveryLink(yes))
	}
	if err != nil {
		s.Logger.Error("the new number of an account being recovered was not asked", "recovery", id, "err", err)
	}
}

// opsRecoveryStop stops a recovery: one person does, since it only makes
// the account safer. It stays locked.
func (s *Server) opsRecoveryStop(w http.ResponseWriter, r *http.Request) {
	id, reason, ok := s.opsRecoveryAsk(w, r, "ops.person.recovery_stop")
	if !ok {
		return
	}
	ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
	err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		var rec *uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_recovery_stop($1, $2, $3)`, id, reason, actor).Scan(&rec); err != nil {
			return err
		}
		if rec == nil {
			return refuse("it is not being recovered")
		}
		return ops.AuditTx(ctx, tx, actor, "account.recovery_stop", id.String(), map[string]any{"reason": reason, "recovery": rec})
	})
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

// opsRecoveryResend texts the new number again: the link before stops
// working.
func (s *Server) opsRecoveryResend(w http.ResponseWriter, r *http.Request) {
	id, reason, ok := s.opsRecoveryAsk(w, r, "ops.person.recovery_resend")
	if !ok {
		return
	}
	if !s.limiter("recovery-resend:"+id.String(), 8*time.Hour, 3).Allow() {
		writeErr(w, http.StatusTooManyRequests, "that was sent 3 times today: wait until tomorrow, and check the number with them")
		return
	}
	ctx, actor, yes := r.Context(), operatorFrom(r.Context()).Actor(), newToken()
	var rec *uuid.UUID
	err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_recovery_resend($1, $2)`, id, hashToken(yes)).Scan(&rec); err != nil {
			return err
		}
		if rec == nil {
			return refuse("it is not being recovered, or the new number said yes already")
		}
		return ops.AuditTx(ctx, tx, actor, "account.recovery_resend", id.String(), map[string]any{"reason": reason, "recovery": rec})
	})
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	s.background(ctx, "a new number asked again", func(ctx context.Context) { s.askNewNumber(ctx, *rec, yes) })
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) opsRecoveryAsk(w http.ResponseWriter, r *http.Request, op string) (uuid.UUID, string, bool) {
	var req opsAsk
	id, ok := s.opsAskOf(w, r, &req, "id", "person")
	if !ok {
		return id, "", false
	}
	reason, ok := opsReason(w, req.Reason)
	return id, reason, ok && s.checkOpsStepUp(w, r, req.StepUp, op, id.String())
}

// --- the links ---

// recoveryToken reads the link's token of POST /v1/auth/recovery/*.
func (s *Server) recoveryToken(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	if !jsonOnly(w, r) {
		return nil, false
	}
	if !s.loginLimiter("recovery:" + limitIP(r)).Allow() {
		writeErr(w, http.StatusTooManyRequests, "too many tries; wait a little")
		return nil, false
	}
	var req struct {
		Token string `json:"token"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return nil, false
	}
	return hashToken(strings.TrimSpace(req.Token)), true
}

var recoveryLinkGone = "This link does not work any more."

// recoveryLook is POST /v1/auth/recovery/look ({token}): what a link does,
// without doing it. It says nothing of whose account it is.
func (s *Server) recoveryLook(w http.ResponseWriter, r *http.Request) {
	hash, ok := s.recoveryToken(w, r)
	if !ok {
		return
	}
	var out struct {
		Confirms  bool      `json:"confirms"`
		Confirmed bool      `json:"confirmed"`
		State     string    `json:"state"`
		EndsAt    time.Time `json:"ends_at"`
	}
	err := s.Store.Pool.QueryRow(r.Context(), `SELECT confirms, confirmed, state, ends_at FROM taskiem_auth_recovery_look($1)`, hash).Scan(&out.Confirms, &out.Confirmed, &out.State, &out.EndsAt)
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, recoveryLinkGone)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// recoveryConfirm is POST /v1/auth/recovery/confirm ({token}): the new
// number says yes.
func (s *Server) recoveryConfirm(w http.ResponseWriter, r *http.Request) {
	hash, ok := s.recoveryToken(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	var user *uuid.UUID
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_recovery_confirm($1)`, hash).Scan(&user); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		s.fail(w, r, err)
		return
	}
	if user == nil {
		writeErr(w, http.StatusNotFound, recoveryLinkGone)
		return
	}
	if err := ops.Audit(ctx, s.Store.Pool, "recovery", "account.recovery_confirmed", user.String(), map[string]any{"ip": clientIP(r)}); err != nil {
		s.Logger.Error("a new number said yes to a recovery: not recorded", "err", err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"confirmed": true})
}

// recoveryStop is POST /v1/auth/recovery/stop ({token}): a contact of the
// account's says it was not them.
func (s *Server) recoveryStop(w http.ResponseWriter, r *http.Request) {
	hash, ok := s.recoveryToken(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	var rec, user uuid.UUID
	err := s.Store.Pool.QueryRow(ctx, `SELECT id, user_id FROM taskiem_auth_recovery_stop($1)`, hash).Scan(&rec, &user)
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, recoveryLinkGone)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := ops.Audit(ctx, s.Store.Pool, "recovery", "account.recovery_stop", user.String(), map[string]any{"ip": clientIP(r), "recovery": rec}); err != nil {
		s.Logger.Error("a recovery was stopped: not recorded", "err", err)
	}
	s.background(ctx, "a recovery stopped", func(ctx context.Context) {
		s.mailStaffWho(ctx, ops.AccountRecover, "an account's recovery was stopped", "Someone with a contact of the account said it was not them. The account stays locked.\n\n"+
			strings.TrimRight(s.PublicURL, "/")+"/ops/accounts/"+user.String()+"\n")
	})
	writeJSON(w, http.StatusOK, map[string]any{"stopped": true})
}

// mailStaffWho writes to every member of the staff who has a permission.
func (s *Server) mailStaffWho(ctx context.Context, p ops.Permission, subject, body string) {
	list, err := ops.List(ctx, s.Store.Pool)
	if err != nil {
		s.Logger.Error("a message to staff was not sent", "err", err)
		return
	}
	var to []string
	for _, o := range list {
		if o.Status == "active" && ops.Can(o.Roles, p) {
			to = append(to, o.Email)
		}
	}
	s.mailStaff(ctx, to, "Taskiem staff: "+subject, body)
}

// --- the job ---

// RecoverySweep does what is due of the accounts being recovered.
func (s *Server) RecoverySweep(ctx context.Context) error {
	rows, err := s.Store.Pool.Query(ctx, `SELECT id, what FROM taskiem_recoveries_due($1::interval)`, recoveryLapse.String())
	if err != nil {
		return err
	}
	type due struct {
		ID   uuid.UUID
		What string
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[due])
	if err != nil {
		return err
	}
	var errs []error
	for _, d := range list {
		var err error
		switch d.What {
		case "remind":
			err = s.recoveryRemind(ctx, d.ID)
		case "lapse":
			var user *uuid.UUID
			if err = s.Store.Pool.QueryRow(ctx, `SELECT taskiem_recovery_lapse($1)`, d.ID).Scan(&user); err == nil && user != nil {
				err = ops.Audit(ctx, s.Store.Pool, "recovery", "account.recovery_stop", user.String(), map[string]any{"recovery": d.ID, "reason": "the new number never answered"})
			}
		case "finish":
			err = s.recoveryFinish(ctx, d.ID)
		case "pay":
			err = s.recoveryPay(ctx, d.ID)
		}
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			errs = append(errs, fmt.Errorf("recovering an account (%s): %w", d.What, err))
		}
	}
	return errors.Join(errs...)
}

func (s *Server) recoveryRemind(ctx context.Context, id uuid.UUID) error {
	stop := newToken()
	var ok *bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_recovery_remind($1, $2)`, id, hashToken(stop)).Scan(&ok); err != nil {
		return err
	}
	if ok != nil {
		s.tellRecovery(ctx, id, stop, true)
	}
	return nil
}

func (s *Server) recoveryFinish(ctx context.Context, id uuid.UUID) error {
	before, err := s.recoveryContacts(ctx, id)
	if err != nil {
		return err
	}
	var outcome string
	var user uuid.UUID
	var businesses []uuid.UUID
	var keys int
	err = platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT outcome, user_id, businesses, keys FROM taskiem_recovery_finish($1, $2::interval)`, id, recoveryPayAfter.String()).Scan(&outcome, &user, &businesses, &keys); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, "recovery", "account.recovery_"+outcome, user.String(), map[string]any{"recovery": id, "keys_revoked": keys})
	})
	if err != nil {
		return err
	}
	if outcome != "done" {
		s.mailStaffWho(ctx, ops.AccountRecover, "an account's recovery waits for you", "The number it goes to is on another account now. Release it there, and the recovery goes on by itself.\n\n"+
			strings.TrimRight(s.PublicURL, "/")+"/ops/accounts/"+user.String()+"\n")
		return nil
	}
	var errs []error
	for _, t := range businesses {
		if err := s.tenantTx(ctx, t, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', 'recovery', 'member.recovered', $2, '{}')`, t, user.String())
			return err
		}); err != nil {
			errs = append(errs, err)
		}
	}
	if err := s.CodeSMS.SendCode(ctx, before.newNumber, "Taskiem: your account is open again. Sign in with this number, then add an email and a new PIN. Payments out start again in 72 hours."); err != nil {
		s.Logger.Warn("someone whose account was recovered was not told", "err", err)
	}
	if before.own.Email != "" {
		s.tellOwn(ctx, ownContacts{Person: user, Email: before.own.Email}, lang.EN, "Your Taskiem account is open again",
			"It opens with the number "+whatsapp.MaskNumber(before.newNumber)+" now, and nothing that signed in before works. If this was not you, tell us at once"+s.writeTo()+": no money leaves for 72 hours.")
	}
	return errors.Join(errs...)
}

// recoveryPay ends the hold on payments out.
func (s *Server) recoveryPay(ctx context.Context, id uuid.UUID) error {
	var user uuid.UUID
	var lifted []uuid.UUID
	var holds []opsHold
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		before, err := opsHoldsTx(ctx, tx, false)
		if err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT user_id, lifted FROM taskiem_recovery_pay($1)`, id).Scan(&user, &lifted); err != nil {
			return err
		}
		after, err := opsHoldsTx(ctx, tx, false)
		if err != nil {
			return err
		}
		for _, h := range before {
			if !slices.ContainsFunc(after, func(a opsHold) bool { return a.ID == h.ID }) {
				holds = append(holds, h)
			}
		}
		return ops.AuditTx(ctx, tx, "recovery", "account.recovery_pays", user.String(), map[string]any{"recovery": id, "lifted": lifted})
	}); err != nil {
		return err
	}
	var errs []error
	for _, h := range holds {
		if err := s.tenantTx(ctx, *h.Tenant, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', 'recovery', 'payouts.lift', $2, jsonb_build_object('scope', $3::text))`, *h.Tenant, h.ID.String(), h.Scope)
			return err
		}); err != nil {
			errs = append(errs, err)
		}
		s.tellHold(ctx, h, false)
	}
	return errors.Join(errs...)
}

// --- a number that is not theirs any more, and a lost chat app ---

// opsNumberRelease takes the number off an account, for whoever has it now,
// and signs out everyone a code to it let in. One signed in another way, or
// in a business, stays as it is; any other waits 90 days for its owner
// (reissued.go).
var opsNumberRelease = opsRequestKind{title: "Release a phone number", ask: ops.PersonHelp, approve: ops.AccountRecover,
	check: func(s *Server, r *http.Request, target string, _ json.RawMessage) (string, string, any, error) {
		id, number, err := s.numberOf(r.Context(), target)
		if err != nil {
			return "", "", nil, err
		}
		return id.String(), whatsapp.MaskNumber(number), nil, nil
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, _ func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
		id, err := uuid.Parse(q.Target)
		if err != nil {
			return nil, err
		}
		a := setAside{person: id, token: newToken()}
		var number string
		var email *string
		var aside bool
		var ended int
		if err := tx.QueryRow(ctx, `SELECT number, email, aside, ended FROM taskiem_ops_number_release($1, $2)`, id, hashToken(a.token)).Scan(&number, &email, &aside, &ended); err != nil {
			return nil, asRefusal(err)
		}
		if whatsapp.MaskNumber(number) != q.TargetName {
			return nil, refuse("the account has another number since this was asked")
		}
		if email != nil {
			a.email = *email
		}
		if err := ops.AuditTx(ctx, tx, actor, "person.number_release", id.String(), map[string]any{"reason": q.Reason, "asked_by": q.AskedBy, "request": q.ID,
			"number": whatsapp.MaskNumber(number), "set_aside": aside, "sessions_ended": ended, "link_sent": aside && email != nil}); err != nil {
			return nil, err
		}
		return func(map[string]any) {
			switch {
			case aside:
				s.tellSetAside(ctx, a)
			default:
				title, body := "Your phone number was taken off your Taskiem account", "Someone else has it now. Add the number you use now in Settings, so you can sign in with it."
				s.tellYou(ctx, id, title, body, "/you/settings", "number:"+id.String())
				if a.email == "" {
					return
				}
				s.background(ctx, "a number released", func(ctx context.Context) {
					s.tellOwn(ctx, ownContacts{Person: id, Email: a.email}, lang.EN, "Your phone number was taken off your Taskiem account",
						"Someone else has the number "+whatsapp.MaskNumber(number)+" now, so it does not sign in to your account any more. Sign in with your email or passkey and add the number you use now. If the number is still yours, tell us at once"+s.writeTo()+".")
				})
			}
		}, nil
	}}

func (s *Server) numberOf(ctx context.Context, target string) (uuid.UUID, string, error) {
	id, err := uuid.Parse(target)
	if err != nil {
		return id, "", fmt.Errorf("%w: an account is named by its id", errBadRequest)
	}
	a, err := s.accountFor(ctx, id.String())
	if err != nil {
		return id, "", err
	}
	if a.Number == nil {
		return id, "", refuse("the account has no number")
	}
	return id, *a.Number, nil
}

// opsChatUnlink parts an account from a chat app its person lost: whoever
// holds the phone reads what Taskiem writes there.
var opsChatUnlink = opsRequestKind{title: "Disconnect a chat app", ask: ops.PersonHelp, approve: ops.AccountRecover,
	check: func(s *Server, r *http.Request, target string, _ json.RawMessage) (string, string, any, error) {
		id, app, ok := strings.Cut(target, "/")
		who, err := uuid.Parse(id)
		name := chatAppName[app]
		if !ok || err != nil || name == "" {
			return "", "", nil, fmt.Errorf("%w: say whose, and WhatsApp or Telegram", errBadRequest)
		}
		a, err := s.accountFor(r.Context(), who.String())
		if err != nil {
			return "", "", nil, err
		}
		whose := "an account with no phone or email"
		if a.Number != nil {
			whose = whatsapp.MaskNumber(*a.Number)
		} else if e := realEmail(a.Email); e != "" {
			whose = maskEmail(e)
		}
		return who.String() + "/" + app, name + " of " + whose, nil, nil
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, _ func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
		id, app, _ := strings.Cut(q.Target, "/")
		who, err := uuid.Parse(id)
		if err != nil {
			return nil, err
		}
		p, err := opsPersonBriefTx(ctx, tx, who)
		if err != nil {
			return nil, err
		}
		var was bool
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_chat_unlink($1, $2)`, who, app).Scan(&was); err != nil {
			return nil, err
		}
		if !was {
			return nil, refuse("%s is not connected any more", chatAppName[app])
		}
		if err := ops.AuditTx(ctx, tx, actor, "person.chat_unlink", who.String(), map[string]any{"reason": q.Reason, "asked_by": q.AskedBy, "request": q.ID, "app": app}); err != nil {
			return nil, err
		}
		to, err := ownContactsTx(ctx, tx, who, p) // what is left
		if err != nil {
			return nil, err
		}
		return func(map[string]any) {
			s.background(ctx, "a chat app disconnected", func(ctx context.Context) {
				s.tellOwn(ctx, to, lang.EN, chatAppName[app]+" is disconnected from Taskiem", "Taskiem support disconnected it because someone asked for you. You can connect it again in the app. If it was not you, tell us at once"+s.writeTo()+".")
			})
		}, nil
	}}

var chatAppName = map[string]string{"whatsapp": "WhatsApp", "telegram": "Telegram"}
