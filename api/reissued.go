package api

// "Is this a new number for you?" (docs/spec/taskiem-for-everyone.md §5.4,
// migration 01902, docs/runbooks/reissued-numbers.md). Networks give an
// unused number to someone new, whose code to it would open the old
// owner's account. So a personal account (its person in no business)
// unused for 180 days is asked about on a device its person never signed
// in on: phoneVerify answers {status: ask_new, ticket}, which says nothing
// of the account. A business's people are held to second proofs instead
// (second_proof.go), and a chat app silent for 90 days signs in no one
// (chat_dormant.go).
//
//   - "No, it's still mine" (phoneStillMine): a held session, which reaches
//     only the second proofs, let go once the device is proved; with no way
//     to prove, no session at all: its chats and orders stay shut.
//   - "Yes, it's new to me" (phoneCreate, new_to_me): the old account is
//     set aside as the new one is made. Its owner takes it back by signing
//     in another way (a passkey) or with the link sent to their confirmed
//     email (claimSetAside), within 90 days; then it is deleted
//     (setAsideSweep).

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/ops"
	phonenum "github.com/israel-duff/taskiem/engine/phone"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

const (
	// reissuedAfter is how long a personal account goes unused before its
	// number is asked about.
	reissuedAfter = 180 * 24 * time.Hour
	// setAsideFor is how long an account set aside waits for its owner.
	setAsideFor = 90 * 24 * time.Hour
	// heldSession is the auth method of a session waiting for a second
	// proof on such a number.
	heldSession = "phone_held"
)

// heldRoutes are all a held session reaches.
var heldRoutes = regexp.MustCompile(`^(GET /v1/me|POST /v1/auth/second-proof/(email/start|email/verify|password|passkey/options|passkey)|POST /v1/auth/logout)$`)

func heldAllowed(method, path string) bool {
	return heldRoutes.MatchString(method + " " + strings.TrimSuffix(path, "/"))
}

// knownDevice is the device a sign-in comes from as it stands: nil for a
// browser that has no device cookie yet, and for a client that is none.
func knownDevice(r *http.Request, bearer bool) []byte {
	if d := deviceOf(r.Context()); d != nil {
		return deviceHashOf(r, d.ID)
	}
	if bearer {
		return nil
	}
	return deviceHashOf(r, uuid.Nil)
}

// asksNewNumber is whether a code to the person's phone is asked about
// before it signs in.
func (s *Server) asksNewNumber(ctx context.Context, user uuid.UUID, device []byte) (bool, error) {
	var ask bool
	err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_phone_unused($1, $2, $3::interval)`, user, device, reissuedAfter.String()).Scan(&ask)
	return ask, err
}

// phoneStillMine is POST /v1/auth/phone/mine ({ticket, bearer?, device?}):
// "No, it's still mine". With a way to prove it ({status: prove, ways}),
// a held session for the second proofs; without one ({status: no_way,
// support_email?}), nothing is opened. The ticket is not used up: the
// person may still say the number is new to them.
func (s *Server) phoneStillMine(w http.ResponseWriter, r *http.Request) {
	if !jsonOnly(w, r) {
		return
	}
	if !s.loginLimiter("phone-mine:" + limitIP(r)).Allow() {
		writeErr(w, http.StatusTooManyRequests, "too many login attempts")
		return
	}
	var req struct {
		Ticket string     `json:"ticket"`
		Bearer bool       `json:"bearer"`
		Device *deviceReq `json:"device"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	r, ok := askDevice(w, r, req.Device, req.Bearer)
	if !ok {
		return
	}
	ctx := r.Context()
	var number *string
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_phone_ticket_peek($1)`, hashToken(strings.TrimSpace(req.Ticket))).Scan(&number); err != nil {
		s.fail(w, r, err)
		return
	}
	expired := func() {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "This sign-in has expired. Ask for a new code.", "ticket_expired": true})
	}
	if number == nil {
		expired()
		return
	}
	var user uuid.UUID
	var status string
	var on, hasPhone bool
	err := s.Store.Pool.QueryRow(ctx, `SELECT user_id, status, chat_signin, has_phone FROM taskiem_auth_phone_user($1)`, *number).Scan(&user, &status, &on, &hasPhone)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		s.fail(w, r, err)
		return
	}
	// Only the account the question was asked of: a ticket of a new number
	// is no way into an account that has it since.
	ask := false
	if err == nil {
		if ask, err = s.asksNewNumber(ctx, user, knownDevice(r, req.Bearer)); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	if !ask {
		expired()
		return
	}
	if !on {
		s.phoneSigninOffOut(w)
		return
	}
	ways, err := s.secondProofsOf(ctx, user)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// A client that is no device cannot be proved.
	if !ways.any() || (req.Bearer && req.Device == nil) {
		out := map[string]any{"status": "no_way"}
		if s.SupportEmail != "" {
			out["support_email"] = s.SupportEmail
		}
		writeJSON(w, http.StatusOK, out)
		return
	}
	s.signinDeviceKey(w, r, req.Bearer) // a browser's device cookie, to prove
	out := map[string]any{"status": "prove", "ways": ways}
	if err := s.startPersonalSession(w, r, user, heldSession, req.Bearer, out); errors.Is(err, errPhoneBusy) {
		writeErr(w, http.StatusConflict, err.Error())
		return
	} else if errors.Is(err, errAccountOff) {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	} else if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// phoneSigninOffOut is the 401 of an account whose person closed signing
// in by code.
func (s *Server) phoneSigninOffOut(w http.ResponseWriter) {
	writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "signing in with a code to your phone is off for this account: sign in with your email",
		"phone_signin_off": true})
}

// heldMe is GET /v1/me for a held session: which proofs it waits for, and
// nothing of whose account it is.
func (s *Server) heldMe(w http.ResponseWriter, r *http.Request, p *Principal) {
	proof, err := s.proofStateOf(r, p)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tenant_id": nil, "personal": true, "held": true, "roles": []string{}, "permissions": []string{},
		"auth_method": p.AuthMethod, "businesses": []any{},
		"user":         map[string]any{"id": p.UserID, "email": "", "name": "", "email_verified": false, "email_placeholder": true},
		"second_proof": map[string]any{"required": true, "device_proved": false, "ways": proof.ways}})
}

// unhold lets go the request's session, when it is held, once its device
// is proved: it is then signed in as by any code.
func (s *Server) unhold(r *http.Request, p *Principal, key []byte) error {
	if p.AuthMethod != heldSession {
		return nil
	}
	var ok bool
	return s.Store.Pool.QueryRow(r.Context(), `SELECT taskiem_auth_session_unhold($1, $2, $3)`, hashToken(sessionToken(r)), p.UserID, key).Scan(&ok)
}

// setAside is an account set aside: whose it was, their confirmed email
// (empty without one), and the token of the link that gives it back.
type setAside struct {
	person uuid.UUID
	email  string
	token  string
}

// setAsideTx sets aside the account that has number, where its person
// would be asked; none otherwise (the number is then refused as taken).
func setAsideTx(ctx context.Context, tx pgx.Tx, number string, device []byte) (setAside, error) {
	a := setAside{token: newToken()}
	var email *string
	err := tx.QueryRow(ctx, `SELECT user_id, email FROM taskiem_auth_phone_set_aside($1, $2, $3::interval, $4)`,
		number, device, reissuedAfter.String(), hashToken(a.token)).Scan(&a.person, &email)
	if errors.Is(err, pgx.ErrNoRows) {
		return setAside{}, nil
	}
	if email != nil {
		a.email = *email
	}
	return a, err
}

// auditTx records it on the platform's chain (its person is in no
// business), last in tx: it changes what is in scope.
func (a setAside) auditTx(ctx context.Context, tx pgx.Tx, number, ip string) error {
	if a.person == uuid.Nil {
		return nil
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_scope', $1, true)`, db.Scope(ops.PlatformChain)); err != nil {
		return err
	}
	return ops.AuditTx(ctx, tx, "phone-signin", "person.set_aside", a.person.String(),
		map[string]any{"number": whatsapp.MaskNumber(number), "ip": ip, "link_sent": a.email != ""})
}

// tellSetAside writes to the owner's confirmed email with the link that
// gives the account back.
func (s *Server) tellSetAside(ctx context.Context, a setAside) {
	if a.person == uuid.Nil || a.email == "" {
		return
	}
	if !s.mailOn() {
		s.Logger.Warn("an account was set aside, but this server cannot send email: its owner was not told", "person", a.person)
		return
	}
	s.background(ctx, "account set aside", func(ctx context.Context) {
		link := strings.TrimRight(s.PublicURL, "/") + "/account-back#token=" + a.token
		until := time.Now().Add(setAsideFor).In(lagos()).Format("2 January 2006")
		body := fmt.Sprintf("Someone signed in to Taskiem with the phone number on your account and told us the number is new to them. "+
			"Phone networks give numbers that are not used to new people.\n\n"+
			"Your account no longer has that number, and nobody can open it with a code to that number. "+
			"We are keeping it for you until %s.\n\n"+
			"To take it back, open this link and then add the phone number you use now:\n\n%s\n\n"+
			"If you do nothing, the account and its chats are deleted after that day.", until, link)
		if err := s.sendMail(ctx, a.email, "Your Taskiem account and its phone number", body); err != nil {
			s.Logger.Error("an account was set aside, and its owner's email was not sent", "person", a.person, "err", err)
		}
	})
}

// claimSetAside is POST /v1/auth/set-aside/claim ({token, bearer?,
// device?}): the owner of an account set aside takes it back with the link
// sent to their email, which proves the device too. Signed in to their own
// side, with no phone until they add one.
func (s *Server) claimSetAside(w http.ResponseWriter, r *http.Request) {
	if !jsonOnly(w, r) {
		return
	}
	if !s.loginLimiter("set-aside-claim:" + limitIP(r)).Allow() {
		writeErr(w, http.StatusTooManyRequests, "too many login attempts")
		return
	}
	var req struct {
		Token  string     `json:"token"`
		Bearer bool       `json:"bearer"`
		Device *deviceReq `json:"device"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	r, ok := askDevice(w, r, req.Device, req.Bearer)
	if !ok {
		return
	}
	ctx := r.Context()
	var user *uuid.UUID
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_set_aside_claim($1, $2::interval)`, hashToken(strings.TrimSpace(req.Token)), setAsideFor.String()).Scan(&user); err != nil {
		s.fail(w, r, err)
		return
	}
	if user == nil {
		writeErr(w, http.StatusUnauthorized, "This link has been used or has expired. If you took your account back already, sign in to it.")
		return
	}
	key := s.signinDeviceKey(w, r, req.Bearer)
	var proved bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_device_signin($1, $2, false)`, *user, key).Scan(&proved); err != nil {
		s.fail(w, r, err)
		return
	}
	if key != nil {
		if _, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_auth_device_prove($1, $2, 'email')`, *user, key); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	out := map[string]any{"status": "signed_in"}
	if err := s.startPersonalSession(w, r, *user, "phone", req.Bearer, out); err != nil {
		s.fail(w, r, err)
		return
	}
	s.tellNewSignin(w, r, *user, req.Bearer)
	if err := ops.Audit(ctx, s.Store.Pool, "phone-signin", "person.set_aside_claimed", user.String(), map[string]any{"ip": clientIP(r)}); err != nil {
		s.Logger.Error("an account set aside was taken back: not recorded", "err", err)
	}
	writeJSON(w, http.StatusOK, out)
}

// setAsideSweep deletes accounts set aside and unclaimed for 90 days, at
// most once an hour per replica. One whose wallet still holds money (or
// cannot say) is kept, and said to operators, once a day.
func (s *Server) setAsideSweep(ctx context.Context) error {
	if !s.limiter("set-aside-sweep", time.Hour, 1).Allow() {
		return nil
	}
	return s.SweepSetAside(ctx)
}

// SweepSetAside is one pass of setAsideSweep.
func (s *Server) SweepSetAside(ctx context.Context) error {
	rows, err := s.Store.Pool.Query(ctx, `SELECT taskiem_accounts_set_aside_due($1::interval, 200)`, setAsideFor.String())
	if err != nil {
		return err
	}
	due, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	var errs []error
	for _, person := range due {
		code, _, err := s.walletHolds(ctx, person)
		if err == nil && code != "" {
			s.Logger.Error("an account set aside for 90 days was not deleted: its Taskiem wallet may hold money", "person", person, "why", code)
			continue
		}
		if err == nil {
			_, err = s.deletePerson(ctx, person, "set_aside", "")
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("deleting an account set aside: %w", err))
		}
	}
	return errors.Join(errs...)
}

// KeepNumber is staff's word, after they made sure of the person, that a number is still its owner's: they are not asked about it for
// another 180 days, and sign in with a code (taskiem people keep-number).
func KeepNumber(ctx context.Context, pool *pgxpool.Pool, typed, note, by string) error {
	number, err := phonenum.Normalise(typed)
	if err != nil {
		return fmt.Errorf("%q is not a phone number", typed)
	}
	return db.InTenantTx(ctx, pool, []uuid.UUID{ops.PlatformChain}, func(tx pgx.Tx) error {
		var person *uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_phone_confirm($1)`, number).Scan(&person); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if person == nil {
			return fmt.Errorf("%s is on no account", number)
		}
		return ops.AuditTx(ctx, tx, by, "person.keep_number", person.String(), map[string]any{"number": whatsapp.MaskNumber(number), "note": note})
	})
}
