package api

// The phone way in (docs/spec/taskiem-for-everyone.md §5.1, migration
// 00448). A person types their phone number; Taskiem sends a six-digit code
// by WhatsApp from its own number, else by SMS ("Send by SMS instead" asks
// for SMS). A number that belongs to an account signs in to it, to the
// person's own side (a personal session); a new number gets a short-lived
// ticket to make a personal account with a name, agreeing to the terms and
// confirming they are 18 or over. Five codes an hour per number, limits
// per address, and five wrong codes lock the number for an hour.
//
// Changing one's phone (§5.5) is here too: a code to the new number, and
// either a device that has proved itself or a code to the old number.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	phonenum "github.com/israel-duff/taskiem/engine/phone"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

const (
	phoneCodeTTL         = 10 * time.Minute
	phoneCodeMaxSends    = 5 // an hour, per number
	phoneCodeMaxFailures = 5 // then the number is locked for an hour
	phoneTicketTTL       = 15 * time.Minute
)

// phoneCodeWrong is a wrong or expired code's answer.
const phoneCodeWrong = "That code is not right, or it has expired. Ask for a new one."

// codeWrongOut answers a wrong or expired code: 401 {code_wrong: true}, so
// a client tells it from a session that ended.
func codeWrongOut(w http.ResponseWriter) {
	writeJSON(w, http.StatusUnauthorized, map[string]any{"error": phoneCodeWrong, "code_wrong": true})
}

var errSMSUnavailable = errors.New("codes by SMS are not available here")

// phoneCodeText is the SMS a code goes in.
func phoneCodeText(code string) string {
	return "Your Taskiem code is " + code + ". It expires in 10 minutes. Never share it with anyone."
}

// errCodeSendsFull is the hour's ceiling on codes reached (codeSendRoom).
var errCodeSendsFull = errors.New("too many codes are being sent just now")

// sendPhoneCode sends a code by WhatsApp, else (or when asked) by SMS, and
// says how it went. Every code is Taskiem's when it is sent, even one
// asked for through a business's chat link: anyone can ask for codes
// through any link. The business pays only when a new account made with
// such a code starts a chat with it (taskiem-for-everyone §15, migration
// 00457: the door's customer.start charges it once).
func (s *Server) sendPhoneCode(ctx context.Context, number, via, code string) (string, error) {
	if !s.codeSendRoom(ctx, number) {
		return "", errCodeSendsFull
	}
	if via != "sms" && s.WhatsApp != nil {
		// From Taskiem's own number, on Taskiem's account.
		_, err := s.WhatsApp.SendTemplate(ctx, uuid.Nil, number, whatsapp.TplOTP, map[string]string{"code": code}, nil)
		if err == nil {
			return "whatsapp", nil
		}
		if s.CodeSMS == nil {
			return "", err
		}
		s.Logger.Warn("phone code: WhatsApp refused, sending by SMS", "err", err)
	}
	if s.CodeSMS == nil {
		return "", errSMSUnavailable
	}
	if err := s.CodeSMS.SendCode(ctx, number, phoneCodeText(code)); err != nil {
		return "", err
	}
	return "sms", nil
}

// phoneCodeSegments is how many SMS segments a code is, as a business is
// charged for one (§15).
func phoneCodeSegments() int { return sender.Segments(phoneCodeText("000000")) }

// issuePhoneCode issues and sends one code, answering the request itself
// when it cannot: 429 for the hour's limit or a locked number, 503 when no
// way of sending is set up, 502 when sending failed. It reports how the
// code went, not ok() when it answered. In staging's test mode the code
// goes to the Taskiem chat or back in the answer (phone_codes_to_chat.go).
func (s *Server) issuePhoneCode(w http.ResponseWriter, r *http.Request, number, purpose string, user *uuid.UUID, via string) phoneSent {
	return s.issuePhoneCodeFor(w, r, number, purpose, user, via, uuid.Nil)
}

// issuePhoneCodeFor is issuePhoneCode for a person who came through a
// business's chat link: the code records the business and how it went
// (phone_codes.came_from, sent_via), so that a new account made with it
// charges the business when it starts a chat with it (§15). A sign-in code
// asked for with no link records none.
func (s *Server) issuePhoneCodeFor(w http.ResponseWriter, r *http.Request, number, purpose string, user *uuid.UUID, via string, business uuid.UUID) phoneSent {
	ctx := r.Context()
	if via == "sms" && s.CodeSMS == nil && !s.PhoneCodesToChat {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": errSMSUnavailable.Error(), "sms_unavailable": true})
		return phoneSent{}
	}
	if !s.canSendPhoneCodes() {
		writeErr(w, http.StatusServiceUnavailable, "this server cannot send codes to phones")
		return phoneSent{}
	}
	planned := "whatsapp"
	if via == "sms" || s.WhatsApp == nil || s.PhoneCodesToChat {
		// The test mode stands in for the SMS (phone_codes_to_chat.go).
		planned = "sms"
	}
	code := otpCode()
	var outcome string
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_phone_code_issue($1, $2, $3, $4, $5, $6::interval, $7)`,
		number, purpose, user, code, planned, phoneCodeTTL.String(), phoneCodeMaxSends).Scan(&outcome); err != nil {
		s.fail(w, r, err)
		return phoneSent{}
	}
	switch outcome {
	case "too_many":
		writeErr(w, http.StatusTooManyRequests, "We have sent this number several codes. Wait an hour, then ask again.")
		return phoneSent{}
	case "locked":
		writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "Too many wrong codes: this number is locked for an hour.", "locked": true})
		return phoneSent{}
	case "busy":
		// Another person's change code for this number is pending: it is
		// theirs, and not replaced.
		writeErr(w, http.StatusTooManyRequests, "A code was sent to this number a moment ago. Try again in 10 minutes.")
		return phoneSent{}
	}
	var sent phoneSent
	var err error
	if s.PhoneCodesToChat {
		sent, err = s.phoneCodeToChat(ctx, number, purpose, user, code)
		if err != nil {
			s.fail(w, r, err)
			return phoneSent{}
		}
	} else {
		sent.Via, err = s.sendPhoneCode(ctx, number, via, code)
	}
	if errors.Is(err, errSMSUnavailable) {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": err.Error(), "sms_unavailable": true})
		return phoneSent{}
	}
	if errors.Is(err, errCodeSendsFull) {
		writeErr(w, http.StatusTooManyRequests, "Too many codes are being sent just now. Try again in a little while.")
		return phoneSent{}
	}
	if err != nil {
		s.Logger.Warn("phone code not sent", "err", err, "number", whatsapp.MaskNumber(number))
		writeErr(w, http.StatusBadGateway, "The code could not be sent just now. Try again in a moment, or ask for it by SMS.")
		return phoneSent{}
	}
	if purpose == "sign_in" {
		var came *uuid.UUID
		if business != uuid.Nil {
			came = &business
		}
		var ok bool
		if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_phone_code_source($1, $2, $3, $4)`, number, purpose, came, sent.Via).Scan(&ok); err != nil {
			s.Logger.Warn("phone code: where it came from was not kept", "err", err)
		}
	}
	return sent
}

// phoneNumber reads a typed number as E.164 by people's one rule
// (phone.Normalise), or answers 400 {phone_invalid: true}.
func phoneNumber(w http.ResponseWriter, typed string) (string, bool) {
	number, err := phonenum.Normalise(typed)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Give your phone number, with its country code if it is not Nigerian.", "phone_invalid": true})
		return "", false
	}
	return number, true
}

// phoneStart is POST /v1/auth/phone/start ({phone, via?}): a code to the
// number, whoever it belongs to.
func (s *Server) phoneStart(w http.ResponseWriter, r *http.Request) {
	if !jsonOnly(w, r) {
		return
	}
	if !s.attempt(r.Context(), "phone-start:"+limitIP(r), time.Hour, 20) {
		writeErr(w, http.StatusTooManyRequests, "too many codes asked for; try again later")
		return
	}
	var req struct {
		Phone string `json:"phone"`
		Via   string `json:"via"`
		// ChatCode is the chat link the person came through, when they did
		// (§8.2): the code is then the business's to pay for (§15).
		ChatCode string `json:"chat_code"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Via != "" && req.Via != "whatsapp" && req.Via != "sms" {
		s.fail(w, r, fmt.Errorf("%w: via is whatsapp or sms", errBadRequest))
		return
	}
	number, ok := phoneNumber(w, req.Phone)
	if !ok {
		return
	}
	var business uuid.UUID
	if req.ChatCode != "" && s.ChatLinks.Ready() {
		// A link that no longer works counts against no one.
		if b, err := s.ChatLinks.Resolve(r.Context(), req.ChatCode); err == nil {
			business = b
		}
	}
	sent := s.issuePhoneCodeFor(w, r, number, "sign_in", nil, req.Via, business)
	if !sent.ok() {
		return
	}
	out := map[string]any{"expires_in": int(phoneCodeTTL.Seconds())}
	sent.put(out, "")
	writeJSON(w, http.StatusAccepted, out)
}

// checkPhoneCode checks a code, answering 401 or 429 itself when it is not
// right. ticket, when given, is kept for a new account.
func (s *Server) checkPhoneCode(w http.ResponseWriter, r *http.Request, number, purpose string, user *uuid.UUID, code string, ticket []byte) bool {
	var outcome string
	if err := s.Store.Pool.QueryRow(r.Context(), `SELECT taskiem_auth_phone_code_check($1, $2, $3, $4, $5, $6)`,
		number, purpose, user, strings.TrimSpace(code), phoneCodeMaxFailures, ticket).Scan(&outcome); err != nil {
		s.fail(w, r, err)
		return false
	}
	switch outcome {
	case "ok":
		return true
	case "locked":
		writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "Too many wrong codes: this number is locked for an hour.", "locked": true})
	default:
		codeWrongOut(w)
	}
	return false
}

// phoneVerify is POST /v1/auth/phone/verify ({phone, code, bearer?,
// device?}): signed in to the account the number belongs to, on the
// person's own side ({status: signed_in}), or a ticket to make one
// ({status: new, ticket}).
func (s *Server) phoneVerify(w http.ResponseWriter, r *http.Request) {
	if !jsonOnly(w, r) {
		return
	}
	if !s.loginAttempt(r.Context(), "phone-verify:"+limitIP(r)) {
		writeErr(w, http.StatusTooManyRequests, "too many login attempts")
		return
	}
	var req struct {
		Phone  string     `json:"phone"`
		Code   string     `json:"code"`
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
	number, ok := phoneNumber(w, req.Phone)
	if !ok {
		return
	}
	if !s.loginAttempt(r.Context(), "phone-verify-number:"+number) {
		writeErr(w, http.StatusTooManyRequests, "too many login attempts")
		return
	}
	ticket := newToken()
	if !s.checkPhoneCode(w, r, number, "sign_in", nil, req.Code, hashToken(ticket)) {
		return
	}
	ctx := r.Context()
	var user uuid.UUID
	var status string
	var on, hasPhone bool
	err := s.Store.Pool.QueryRow(ctx, `SELECT user_id, status, chat_signin, has_phone FROM taskiem_auth_phone_user($1)`, number).Scan(&user, &status, &on, &hasPhone)
	if errors.Is(err, pgx.ErrNoRows) {
		writeJSON(w, http.StatusOK, map[string]any{"status": "new", "ticket": ticket, "expires_in": int(phoneTicketTTL.Seconds())})
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if status != "active" {
		writeErr(w, http.StatusUnauthorized, errAccountOff.Error())
		return
	}
	if !on {
		// The person closed the doors a number someone else may now hold
		// opens (chat_signin.go): sign-in by code included.
		s.chatSigninRefused(ctx, user, "phone", "code", "off", clientIP(r), r.UserAgent())
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "signing in with a code to your phone is off for this account: sign in with your email",
			"phone_signin_off": true})
		return
	}
	if !hasPhone {
		// Found by their WhatsApp or Telegram: that number is now their phone.
		var claimed string
		if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_phone_claim($1, $2)`, user, number).Scan(&claimed); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	s.phoneSignedIn(w, r, user, req.Bearer, map[string]any{"status": "signed_in"})
	_ = s.auditEverywhere(ctx, user, "auth.phone_signin", map[string]any{"number": whatsapp.MaskNumber(number), "ip": clientIP(r)})
}

// phoneSignedIn remembers the device and starts the personal session.
func (s *Server) phoneSignedIn(w http.ResponseWriter, r *http.Request, user uuid.UUID, bearer bool, out map[string]any) {
	key := s.signinDeviceKey(w, r, bearer)
	var proved bool
	if err := s.Store.Pool.QueryRow(r.Context(), `SELECT taskiem_auth_device_signin($1, $2, true)`, user, key).Scan(&proved); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.startPersonalSession(w, r, user, "phone", bearer, out); errors.Is(err, errPhoneBusy) {
		writeErr(w, http.StatusConflict, err.Error())
		return
	} else if errors.Is(err, errAccountOff) {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	} else if err != nil {
		s.fail(w, r, err)
		return
	}
	code := http.StatusOK
	if out["status"] == "created" {
		code = http.StatusCreated
	}
	writeJSON(w, code, out)
}

// personPlaceholderEmail is the sign-in name of an account made by phone:
// users.email is required, so it has one that receives no mail (.invalid),
// as chat-born owners have (ownerPlaceholderEmail), until the person adds
// a real one. It names the account, not the number, so a number changed or
// reissued never matches it.
func personPlaceholderEmail(user uuid.UUID) string {
	h := sha256.Sum256([]byte("taskiem-person:" + user.String()))
	return "person+" + hex.EncodeToString(h[:8]) + "@phone.taskiem.invalid"
}

// phoneCreate is POST /v1/auth/phone/create ({ticket, name, adult, terms,
// bearer?, device?}): a personal account on the number the ticket proved,
// signed in to its own side.
func (s *Server) phoneCreate(w http.ResponseWriter, r *http.Request) {
	if !jsonOnly(w, r) {
		return
	}
	if !s.attempt(r.Context(), "phone-create:"+limitIP(r), time.Hour, 10) {
		writeErr(w, http.StatusTooManyRequests, "too many accounts made from here; try again later")
		return
	}
	var req struct {
		Ticket string     `json:"ticket"`
		Name   string     `json:"name"`
		Adult  bool       `json:"adult"`
		Terms  bool       `json:"terms"`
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
	name := strings.TrimSpace(req.Name)
	switch {
	case name == "" || utf8.RuneCountInString(name) > 80:
		s.fail(w, r, fmt.Errorf("%w: your name is 1 to 80 characters", errBadRequest))
		return
	case !req.Adult:
		s.fail(w, r, fmt.Errorf("%w: Taskiem accounts are for people 18 or over", errBadRequest))
		return
	case !req.Terms:
		s.fail(w, r, fmt.Errorf("%w: agree to the terms and privacy notice to make an account", errBadRequest))
		return
	}
	ctx := r.Context()
	user := uuid.Must(uuid.NewV7())
	channel := "web"
	if req.Device != nil {
		channel = "app"
	}
	var number string
	err := db.InPersonTx(ctx, s.Store.Pool, user, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT taskiem_auth_phone_ticket_use($1)`, hashToken(strings.TrimSpace(req.Ticket))).Scan(&number); err != nil {
			return errTicket
		}
		if _, err := tx.Exec(ctx, `INSERT INTO users (id, email, name, adult_confirmed_at) VALUES ($1, $2, $3, now())`,
			user, personPlaceholderEmail(user), name); err != nil {
			return err
		}
		var claimed string
		if err := tx.QueryRow(ctx, `SELECT taskiem_auth_phone_claim($1, $2)`, user, number).Scan(&claimed); err != nil {
			return err
		}
		if claimed != "ok" {
			return errNumberTaken
		}
		// Made with a code asked for through a business's chat link: the
		// business is charged for it if this account starts a chat with it
		// (§15, migration 00457).
		var kept bool
		if err := tx.QueryRow(ctx, `SELECT taskiem_auth_phone_signup_source($1, $2, $3)`, user, number, phoneCodeSegments()).Scan(&kept); err != nil {
			return err
		}
		if s.Terms.On() {
			if _, err := tx.Exec(ctx, `SELECT taskiem_terms_accept($1, $2, $3, $4)`, user, s.Terms.Version, s.Terms.PrivacyVersion, channel); err != nil {
				return err
			}
		}
		return nil
	})
	switch {
	case errors.Is(err, errTicket):
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "This sign-up has expired. Ask for a new code.", "ticket_expired": true})
		return
	case errors.Is(err, errNumberTaken):
		writeErr(w, http.StatusConflict, "This number belongs to an account now: sign in with it.")
		return
	case err != nil:
		s.fail(w, r, err)
		return
	}
	s.phoneSignedIn(w, r, user, req.Bearer, map[string]any{"status": "created"})
}

var (
	errTicket      = errors.New("no such ticket")
	errNumberTaken = errors.New("that number belongs to another account")
)

// --- changing one's phone (§5.5) ---

// phoneChangeNeeds is what a phone change asks besides the new number's
// code (§5.5, security review AUTH-2). A session alone never moves the
// account's phone, however it was made: whoever took one would make the
// number theirs, sign in by its code from then on and set the PIN with it.
//
//   - A person with a passkey, an authenticator or a usable password gives
//     one, fresh (proveFactor, "phone.change").
//   - A person with none of those, and a phone, gives a code sent to the
//     old number.
//   - A person with neither (adding a first phone) signed in moments ago
//     (proveFactor's last case).
type phoneChangeNeeds struct {
	old     string   // the person's phone now, "" when they have none
	factor  bool     // a fresh passkey, authenticator code or password
	oldCode bool     // a code to the old number
	methods []string // which of passkey, totp, password they could give
}

func (s *Server) phoneChangeNeedsOf(r *http.Request, p *Principal) (phoneChangeNeeds, error) {
	var n phoneChangeNeeds
	var old *string
	if err := s.Store.Pool.QueryRow(r.Context(), `SELECT taskiem_auth_phone_of($1)`, p.UserID).Scan(&old); err != nil {
		return n, err
	}
	if old != nil {
		n.old = *old
	}
	f, _, err := s.factorsOf(r.Context(), p.TenantID, p.UserID)
	if err != nil {
		return n, err
	}
	switch {
	case f.Passkey || f.TOTP:
		if f.Passkey {
			n.methods = append(n.methods, "passkey")
		}
		if f.TOTP {
			n.methods = append(n.methods, "totp")
		}
	case f.Password && (f.EmailVerified || !s.mailOn()):
		// A password on an email no one confirmed proves nothing yet
		// (proveFactor): such a person is asked as one with no factor is.
		n.methods = []string{"password"}
	case f.TOTPElsewhere:
		// An authenticator in another business of theirs: asked for there
		// (proveFactor), never a code to the old number in its place.
		n.methods = []string{"totp"}
	}
	n.factor = len(n.methods) > 0
	n.oldCode = !n.factor && n.old != ""
	return n, nil
}

// phoneChangePasskeyOptions is POST /v1/me/phone/passkey/options: a
// challenge for one of the person's passkeys, good only for changing
// their phone (a personal session has no /v1/me/step-up/options).
func (s *Server) phoneChangePasskeyOptions(w http.ResponseWriter, r *http.Request) {
	if !s.passkeysOn(w) {
		return
	}
	ctx := r.Context()
	p := principalFrom(ctx)
	if p.UserID == uuid.Nil || p.KeyID != uuid.Nil || p.Agent != nil {
		writeErr(w, http.StatusForbidden, "a phone belongs to a person, not an API key")
		return
	}
	if !s.limiter("challenge:"+limitIP(r), time.Second, 30).Allow() {
		writeErr(w, http.StatusTooManyRequests, "too many requests")
		return
	}
	var ids [][]byte
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_passkey_ids($1)`, p.UserID).Scan(&ids); err != nil {
		s.fail(w, r, err)
		return
	}
	if len(ids) == 0 {
		writeJSON(w, http.StatusConflict, map[string]any{"error": "You have no passkey.", "no_passkey": true})
		return
	}
	user := p.UserID
	ch, err := s.issueChallenge(ctx, "step_up", &user, stepUpScope("account.reauth", phoneChangeAction))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	allow := make([]any, len(ids))
	for i, id := range ids {
		allow[i] = map[string]any{"type": "public-key", "id": b64.EncodeToString(id)}
	}
	writeJSON(w, http.StatusOK, map[string]any{"publicKey": map[string]any{
		"challenge": b64.EncodeToString(ch), "rpId": s.WebAuthn.RPID, "allowCredentials": allow, "userVerification": "required", "timeout": 60000}})
}

// phoneChangeAction is what a fresh proof for a phone change is bound to.
const phoneChangeAction = "phone.change"

// phoneChangeStart is POST /v1/me/phone/start ({phone, via?, confirm_old?}):
// a code to the new number and, with confirm_old, one to the old. It says
// what the change will ask for besides: needs_old_code, or reauth (the
// fresh proofs the person could give: passkey, totp, password).
func (s *Server) phoneChangeStart(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil || p.KeyID != uuid.Nil || p.Agent != nil {
		writeErr(w, http.StatusForbidden, "a phone belongs to a person, not an API key")
		return
	}
	if !s.attempt(r.Context(), "phone-change:"+p.UserID.String(), time.Hour, 10) {
		writeErr(w, http.StatusTooManyRequests, "too many codes asked for; try again later")
		return
	}
	var req struct {
		Phone      string `json:"phone"`
		Via        string `json:"via"`
		ConfirmOld bool   `json:"confirm_old"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Via != "" && req.Via != "whatsapp" && req.Via != "sms" {
		s.fail(w, r, fmt.Errorf("%w: via is whatsapp or sms", errBadRequest))
		return
	}
	number, ok := phoneNumber(w, req.Phone)
	if !ok {
		return
	}
	needs, err := s.phoneChangeNeedsOf(r, p)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	old := needs.old
	if number == old {
		s.fail(w, r, fmt.Errorf("%w: that is your phone number already", errConflict))
		return
	}
	// Whether the number belongs to another account is not said here: the
	// code goes to it anyway, and the change is refused (409) only once its
	// code is entered, so no one learns whose a number is by asking.
	user := p.UserID
	sent := s.issuePhoneCode(w, r, number, "change_new", &user, req.Via)
	if !sent.ok() {
		return
	}
	out := map[string]any{"expires_in": int(phoneCodeTTL.Seconds()), "needs_old_code": needs.oldCode, "reauth": nonNil(needs.methods)}
	sent.put(out, "")
	if req.ConfirmOld && needs.oldCode {
		oldSent := s.issuePhoneCode(w, r, old, "change_old", &user, req.Via)
		if !oldSent.ok() {
			return
		}
		oldSent.put(out, "old_")
	}
	writeJSON(w, http.StatusAccepted, out)
}

// phoneChangeVerify is POST /v1/me/phone/verify ({code, old_code?, phone?,
// password? | totp? | passkey?}): the new number becomes the person's
// phone. A person with a passkey, an authenticator or a password gives one
// with it, fresh (403 reauth; the passkey for a challenge from POST
// /v1/me/phone/passkey/options); anyone else with a phone gives old_code,
// a code to the old number (phoneChangeNeeds).
func (s *Server) phoneChangeVerify(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p := principalFrom(ctx)
	if p.UserID == uuid.Nil || p.KeyID != uuid.Nil || p.Agent != nil {
		writeErr(w, http.StatusForbidden, "a phone belongs to a person, not an API key")
		return
	}
	if !s.loginAttempt(r.Context(), "phone-change-verify:"+p.UserID.String()) {
		writeErr(w, http.StatusTooManyRequests, "too many tries; wait a little")
		return
	}
	var req struct {
		Phone   string `json:"phone"`
		Code    string `json:"code"`
		OldCode string `json:"old_code"`
		factorProof
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	var number string
	if req.Phone != "" {
		n, ok := phoneNumber(w, req.Phone)
		if !ok {
			return
		}
		number = n
	} else {
		var pending *string
		if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_phone_change_pending($1)`, p.UserID).Scan(&pending); err != nil {
			s.fail(w, r, err)
			return
		}
		if pending == nil {
			codeWrongOut(w)
			return
		}
		number = *pending
	}
	needs, err := s.phoneChangeNeedsOf(r, p)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	needsOld, old := needs.oldCode, needs.old
	user := p.UserID
	if needsOld {
		if strings.TrimSpace(req.OldCode) == "" {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "confirm with a code to your old number (ask with confirm_old)",
				"old_code_required": true})
			return
		}
		if !s.checkPhoneCode(w, r, old, "change_old", &user, req.OldCode, nil) {
			return
		}
	} else if !s.proveFactor(w, r, req.factorProof, phoneChangeAction) {
		return
	}
	if !s.checkPhoneCode(w, r, number, "change_new", &user, req.Code, nil) {
		return
	}
	if needsOld {
		var used bool
		if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_phone_old_proven($1)`, p.UserID).Scan(&used); err != nil || !used {
			codeWrongOut(w)
			return
		}
	}
	var outcome string
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_phone_change($1, $2)`, p.UserID, number).Scan(&outcome); err != nil {
		s.fail(w, r, err)
		return
	}
	switch outcome {
	case "taken":
		s.fail(w, r, fmt.Errorf("%w: that number belongs to another account", errConflict))
		return
	case "unproven":
		codeWrongOut(w)
		return
	}
	// Whoever held the old number may hold sessions or a proved device:
	// every other session ends and every other device proves itself again.
	var ended int64
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_phone_change_fence($1, $2, $3)`, p.UserID, hashToken(s.sessionToken(r)), s.sessionDeviceKey(r, p)).
		Scan(&ended); err != nil {
		s.fail(w, r, err)
		return
	}
	// A change proved by a code to the old number is a person's with no
	// factor: whoever held that number could have signed in by its code
	// and made an API key on that alone (createAPIKey), which would outlive
	// the sessions. So the keys end too. Someone with a factor gave it to
	// make each key, and theirs stay.
	if needsOld {
		if err := s.endKeysEverywhere(ctx, p.UserID, "phone_change", clientIP(r)); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	detail := map[string]any{"number": whatsapp.MaskNumber(number), "ip": clientIP(r), "sessions_ended": ended}
	if old != "" {
		detail["old"] = whatsapp.MaskNumber(old)
	}
	_ = s.auditEverywhere(ctx, p.UserID, "auth.phone_change", detail)
	// Businesses' threads on their own WhatsApp numbers stay under the old
	// number; the app line follows the new one (§5.5 item 4).
	s.phoneChangedLines(ctx, p.UserID, number)
	writeJSON(w, http.StatusOK, map[string]any{"phone": number})

}
