package api

// Signing in on the web with the chat (docs/spec/chat-sign-in.md): a
// person whose WhatsApp or Telegram is bound to their account (a business
// that signed up in chat, or anyone who linked one) can sign in with a
// six-digit code sent to that chat from the login page, or with a
// one-time link "sign in" sends in chat. Both prove what signing up in
// chat proved: the person holds that chat. They meet the same rules as a
// password: an organisation's single sign-on, and an administrator's
// passkey where the deployment requires one. A person may turn it off
// for themselves (Account). Every chat sign-in is told to the person's
// chat and, when they have one, their email; "sign out everywhere" ends
// every web session of theirs.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

const (
	chatCodeTTL          = 10 * time.Minute
	chatCodeMaxSends     = 5 // an hour, per person
	chatCodeMaxFailures  = 5
	signinLinkTTL        = 10 * time.Minute
	signinLinkMaxPerHour = 3
)

// chatSigninSent is the start's only answer, known number or not: it says
// why a code may not come, to everybody alike, so it tells nothing of the
// number.
const chatSigninSent = "If a Taskiem account can sign in with this number, a code is on its way to it on WhatsApp or Telegram. " +
	"If none comes in a minute, sign in another way: no code goes to a chat linked less than a day ago, " +
	"or for an account that signs in only with a passkey or a work account."

// chatCodeWrong is a wrong, expired or locked code's only answer.
const chatCodeWrong = "That code is not right, or it has expired. Ask for a new one."

// errChatSigninOff refuses a chat sign-in the person turned off, or whose
// account is not active.
var errChatSigninOff = errors.New("signing in with WhatsApp or Telegram is off for this account")

// chatSigninStart sends a code to the chat of the person a number signs
// in (POST /v1/auth/chat/start, {phone}). The answer is the same whether
// or not the number is on an account, and comes before anything is
// looked up: the look-up and the send happen after it.
func (s *Server) chatSigninStart(w http.ResponseWriter, r *http.Request) {
	if !jsonOnly(w, r) {
		return
	}
	if !s.limiter("chat-signin:"+clientIP(r), time.Hour, 10).Allow() {
		writeErr(w, http.StatusTooManyRequests, "Too many codes asked for. Wait an hour, then ask again.")
		return
	}
	var req struct {
		Phone string `json:"phone"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	number, ok := phoneNumber(w, req.Phone)
	if !ok {
		return
	}
	if !s.limiter("chat-signin-number:"+number, time.Hour, 5).Allow() {
		writeErr(w, http.StatusTooManyRequests, "Too many codes asked for. Wait an hour, then ask again.")
		return
	}
	ip, agent := clientIP(r), r.UserAgent()
	s.background(r.Context(), "chat sign-in code", func(ctx context.Context) {
		if err := s.chatSigninSend(ctx, number, ip, agent); err != nil {
			s.Logger.Warn("chat sign-in: a code not sent", "err", err)
		}
	})
	writeJSON(w, http.StatusAccepted, map[string]any{"status": chatSigninSent, "expires_in": int(chatCodeTTL.Seconds())})
}

// chatSigninSend issues and sends the code, for a number on an account
// that may sign in with its chat; nothing for any other.
func (s *Server) chatSigninSend(ctx context.Context, number, ip, agent string) error {
	var user uuid.UUID
	var status string
	var on, wa bool
	var tg *int64
	err := s.Store.Pool.QueryRow(ctx, `SELECT user_id, status, chat_signin, whatsapp, telegram_id FROM taskiem_auth_chat_user($1)`, number).Scan(&user, &status, &on, &wa, &tg)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if status != "active" || !on {
		s.chatSigninRefused(ctx, user, "", "code", "off", ip, agent)
		return nil
	}
	tenants, err := s.userTenants(ctx, user)
	if err != nil {
		return err
	}
	// Someone in no business signs in to their own side
	// (docs/spec/taskiem-for-everyone.md §5.2): the code is counted
	// against no business.
	home := uuid.Nil
	if len(tenants) > 0 {
		home = tenants[0]
	}
	if ok, err := s.passwordUsable(ctx, user); err != nil || (!ok && len(tenants) > 0) {
		return err // single sign-on everywhere: a code would be no use
	}
	if _, err := s.passwordSigninTenant(ctx, user, uuid.Nil); err != nil {
		if errors.Is(err, errPasskeyRequired) {
			return nil // signs in with their passkey: no code
		}
		return err
	}
	channel := ""
	switch {
	case wa && s.WhatsApp != nil:
		channel = "whatsapp"
	case tg != nil && s.Telegram != nil:
		channel = "telegram"
	default:
		return nil
	}
	// A chat linked from an emailed link signs no one in for its first day
	// (chatLinkCooling).
	if cooling, err := s.chatLinkCooling(ctx, user, channel); err != nil || cooling {
		if cooling {
			s.chatSigninRefused(ctx, user, channel, "code", "newly_linked", ip, agent)
		}
		return err
	}
	code := otpCode()
	var outcome string
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_chat_code_issue($1, $2, $3, $4, $5::interval, $6)`,
		user, number, channel, code, chatCodeTTL.String(), chatCodeMaxSends).Scan(&outcome); err != nil {
		return err
	}
	if outcome != "ok" {
		if outcome == "locked" {
			s.chatSigninRefused(ctx, user, channel, "code", "locked", ip, agent)
		}
		return nil
	}
	// From Taskiem's own number: the code is for the person's account, not a
	// business. An authentication template, whatever the window; on
	// Telegram a message, which is kept in no history.
	switch channel {
	case "whatsapp":
		if _, err := s.WhatsApp.SendTemplate(ctx, home, number, whatsapp.TplOTP, map[string]string{"code": code}, nil); err != nil {
			return err
		}
	case "telegram":
		addr := fmt.Sprintf("tg:%d", *tg)
		l := lang.EN
		if home != uuid.Nil {
			l = s.chooseLang(ctx, home, addr, "").Tag
		}
		_, err := s.Telegram.Client.SendMessage(ctx, *tg, tr(l, "chat.signin.code", "code", code), nil)
		s.Costs.TelegramCode(err)
		if err != nil {
			return err
		}
	}
	if len(tenants) == 0 {
		return nil
	}
	return db.InTenantTx(ctx, s.Store.Pool, tenants, func(tx pgx.Tx) error {
		for _, t := range tenants {
			if _, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', $2, 'auth.chat_signin_code', $3, jsonb_build_object('channel', $4::text, 'number', $5::text, 'ip', $6::text))`,
				t, user.String(), user.String(), channel, whatsapp.MaskNumber(number), ip); err != nil {
				return err
			}
		}
		return nil
	})
}

// chatSigninVerify signs in with the code (POST /v1/auth/chat/verify,
// {phone, code, tenant_id?, bearer?}).
func (s *Server) chatSigninVerify(w http.ResponseWriter, r *http.Request) {
	if !jsonOnly(w, r) {
		return
	}
	if !s.loginLimiter("chat-verify:" + clientIP(r)).Allow() {
		writeErr(w, http.StatusTooManyRequests, "too many login attempts")
		return
	}
	var req struct {
		Phone    string     `json:"phone"`
		Code     string     `json:"code"`
		TenantID uuid.UUID  `json:"tenant_id"`
		Bearer   bool       `json:"bearer"`
		Device   *deviceReq `json:"device"` // the phone app's (devices.go)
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
	if !s.loginLimiter("chat-verify-number:" + number).Allow() {
		writeErr(w, http.StatusTooManyRequests, "too many login attempts")
		return
	}
	var outcome string
	var user *uuid.UUID
	var channel *string
	if err := s.Store.Pool.QueryRow(r.Context(), `SELECT outcome, user_id, channel FROM taskiem_auth_chat_code_check($1, $2, $3)`,
		number, strings.TrimSpace(req.Code), chatCodeMaxFailures).Scan(&outcome, &user, &channel); err != nil {
		s.fail(w, r, err)
		return
	}
	if outcome != "ok" || user == nil {
		// A wrong try, or one while locked, is the person's to know of;
		// the answer is the same for all of them.
		if user != nil {
			s.chatSigninRefused(r.Context(), *user, deref(channel), "code", outcome, clientIP(r), r.UserAgent())
		}
		writeErr(w, http.StatusUnauthorized, chatCodeWrong)
		return
	}
	s.chatSigninFinish(w, r, *user, *channel, "code", req.TenantID, req.Bearer)
}

// chatSigninLinkPeek says whether a sign-in link from chat is still good,
// without using it (POST /v1/auth/chat/link/peek, {token}): 204, or 404.
// It says nothing about whose it is.
func (s *Server) chatSigninLinkPeek(w http.ResponseWriter, r *http.Request) {
	if !jsonOnly(w, r) {
		return
	}
	if !s.loginLimiter("chat-link:" + clientIP(r)).Allow() {
		writeErr(w, http.StatusTooManyRequests, "too many login attempts")
		return
	}
	var req struct {
		Token string `json:"token"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	var ok bool
	if err := s.Store.Pool.QueryRow(r.Context(), `SELECT taskiem_auth_chat_link_peek($1)`, hashToken(strings.TrimSpace(req.Token))).Scan(&ok); err != nil {
		s.fail(w, r, err)
		return
	}
	if !ok {
		writeErr(w, http.StatusNotFound, "this link has been used or has expired; send *sign in* in chat for a new one")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// chatSigninLink signs in with a link from chat (POST /v1/auth/chat/link,
// {token, tenant_id?, bearer?}): only this POST, from the page's button,
// uses the token, so a chat app or browser fetching the link ahead of
// time signs no one in.
func (s *Server) chatSigninLink(w http.ResponseWriter, r *http.Request) {
	if !jsonOnly(w, r) {
		return
	}
	if !s.loginLimiter("chat-link:" + clientIP(r)).Allow() {
		writeErr(w, http.StatusTooManyRequests, "too many login attempts")
		return
	}
	var req struct {
		Token    string     `json:"token"`
		TenantID uuid.UUID  `json:"tenant_id"`
		Bearer   bool       `json:"bearer"`
		Device   *deviceReq `json:"device"` // the phone app's (devices.go)
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	r, ok := askDevice(w, r, req.Device, req.Bearer)
	if !ok {
		return
	}
	var user uuid.UUID
	var channel string
	err := s.Store.Pool.QueryRow(r.Context(), `SELECT user_id, channel FROM taskiem_auth_chat_link_use($1)`, hashToken(strings.TrimSpace(req.Token))).Scan(&user, &channel)
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusUnauthorized, "this link has been used or has expired; send *sign in* in chat for a new one")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.chatSigninFinish(w, r, user, channel, "link", req.TenantID, req.Bearer)
}

// chatSigninFinish starts the session of a person whose chat proved them,
// under the rules a password meets, and tells them of it.
func (s *Server) chatSigninFinish(w http.ResponseWriter, r *http.Request, user uuid.UUID, channel, how string, want uuid.UUID, bearer bool) {
	ctx := r.Context()
	var status string
	var on bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT status, chat_signin FROM taskiem_auth_chat_state($1)`, user).Scan(&status, &on); err != nil {
		s.fail(w, r, err)
		return
	}
	refused := func(reason string) { s.chatSigninRefused(ctx, user, channel, how, reason, clientIP(r), r.UserAgent()) }
	if status != "active" || !on {
		refused("off")
		writeErr(w, http.StatusUnauthorized, errChatSigninOff.Error())
		return
	}
	if cooling, err := s.chatLinkCooling(ctx, user, channel); err != nil {
		s.fail(w, r, err)
		return
	} else if cooling {
		refused("newly_linked")
		writeErr(w, http.StatusUnauthorized, "this chat was linked to the account less than 24 hours ago, so it cannot sign in yet; sign in the way you usually do")
		return
	}
	// A WhatsApp number changed away from signs no one in: the binding may
	// be someone else's number now (docs/spec/taskiem-for-everyone.md §5.5).
	var current bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_chat_number_current($1, $2)`, user, channel).Scan(&current); err != nil {
		s.fail(w, r, err)
		return
	}
	if !current {
		refused("number_changed")
		writeErr(w, http.StatusUnauthorized, "this chat's number is no longer this account's phone: sign in with your phone number")
		return
	}
	want, err := s.passwordSigninTenant(ctx, user, want)
	if errors.Is(err, errPasskeyRequired) {
		refused("passkey_required")
		passkeyRequiredOut(w)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// A code to a chat proves only that someone holds the number today
	// (§5.4): on a device with no second proof, a person in a business who
	// could give one signs in to their own side, proves, then switches.
	// Someone with no way to give one enters as before, recorded.
	tenants, err := s.userTenants(ctx, user)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	noneProof := false
	if len(tenants) > 0 {
		var proved bool
		if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_device_signin($1, $2, false)`, user, s.signinDeviceKey(w, r, bearer)).Scan(&proved); err != nil {
			s.fail(w, r, err)
			return
		}
		if !proved {
			ways, err := s.secondProofsOf(ctx, user)
			if err != nil {
				s.fail(w, r, err)
				return
			}
			if ways.any() {
				s.chatSigninPersonal(w, r, user, channel, how, bearer, ways)
				return
			}
			noneProof = true
		}
	}
	sess, err := s.createSession(r, user, want, "chat")
	switch {
	case errors.Is(err, errSSORequired):
		refused("sso_required")
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": err.Error(), "sso_required": true})
		return
	case errors.Is(err, errPhoneBusy):
		writeErr(w, http.StatusConflict, err.Error())
		return
	case errors.Is(err, errNoMembership):
		// In no business: their own side (docs/spec/taskiem-for-everyone.md §5.2).
		out := map[string]any{}
		if perr := s.startPersonalSession(w, r, user, "chat", bearer, out); errors.Is(perr, errPhoneBusy) {
			writeErr(w, http.StatusConflict, perr.Error())
			return
		} else if perr != nil {
			s.fail(w, r, perr)
			return
		}
		writeJSON(w, http.StatusOK, out)
		return
	case errors.Is(err, errNotMember):
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	case err != nil:
		s.fail(w, r, err)
		return
	}
	detail := map[string]any{"channel": channel, "how": how, "ip": clientIP(r)}
	if noneProof {
		detail["second_proof"] = "none_possible"
	}
	raw, _ := json.Marshal(detail)
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{sess.tenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', $2, 'auth.chat_signin', $3, $4)`, sess.tenant, user.String(), user.String(), raw)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	device := uaSummary(r.UserAgent())
	tenant := sess.tenant
	s.background(ctx, "chat sign-in told", func(ctx context.Context) { s.tellChatSignin(ctx, user, tenant, device) })
	out := map[string]any{"tenant_id": sess.tenant, "tenants": sess.tenants, "user_id": user}
	s.deliverSession(w, bearer, sess.token, out)
	writeJSON(w, http.StatusOK, out)
}

// chatSigninPersonal signs a person in by their chat to their own side,
// on a device with no second proof: {personal: true, second_proof_required:
// true, ways}, as the phone way in answers. Recorded in each business.
func (s *Server) chatSigninPersonal(w http.ResponseWriter, r *http.Request, user uuid.UUID, channel, how string, bearer bool, ways secondProofWays) {
	ctx := r.Context()
	out := map[string]any{"second_proof_required": true, "ways": ways}
	if err := s.startPersonalSession(w, r, user, "chat", bearer, out); errors.Is(err, errPhoneBusy) {
		writeErr(w, http.StatusConflict, err.Error())
		return
	} else if errors.Is(err, errAccountOff) {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	} else if err != nil {
		s.fail(w, r, err)
		return
	}
	_ = s.auditEverywhere(ctx, user, "auth.chat_signin", map[string]any{"channel": channel, "how": how, "ip": clientIP(r), "personal": true, "second_proof": "required"})
	writeJSON(w, http.StatusOK, out)
}

// chatSigninRefused records a chat sign-in that was refused for a known
// person (auth.chat_signin_refused), in every business of theirs, with
// the address and browser as a password login records them: turned off,
// a wrong or locked code, a chat linked less than a day ago, or a rule
// that asks for another way in. how is "code", "link" or "password".
func (s *Server) chatSigninRefused(ctx context.Context, user uuid.UUID, channel, how, reason, ip, agent string) {
	detail := map[string]any{"how": how, "reason": reason}
	for k, v := range map[string]string{"channel": channel, "ip": ip, "agent": agent} {
		if v != "" {
			detail[k] = v
		}
	}
	if err := s.auditEverywhere(ctx, user, "auth.chat_signin_refused", detail); err != nil {
		s.Logger.Warn("chat sign-in: audit of a refusal", "err", err)
	}
}

// tellChatSignin tells the person a chat sign-in happened, on their chat
// apps and by email (tellPerson).
func (s *Server) tellChatSignin(ctx context.Context, user, tenant uuid.UUID, device string) {
	body := fmt.Sprintf("You signed in to Taskiem on the web with WhatsApp or Telegram, on %s, at %s.", device, time.Now().UTC().Format("2 January 2006, 15:04 UTC"))
	s.tellPerson(ctx, user, tenant, func(l lang.Tag) string { return tr(l, "chat.signin.told", "device", device) }, "New sign-in to Taskiem", body)
}

// uaSummary names a browser and its system from a User-Agent, for telling
// a person where they signed in: "Chrome on Windows".
func uaSummary(ua string) string {
	browser := ""
	for _, b := range []struct{ token, name string }{{"Edg/", "Edge"}, {"OPR/", "Opera"}, {"Firefox/", "Firefox"}, {"CriOS/", "Chrome"}, {"Chrome/", "Chrome"}, {"Safari/", "Safari"}} {
		if strings.Contains(ua, b.token) {
			browser = b.name
			break
		}
	}
	system := ""
	for _, o := range []struct{ token, name string }{{"Android", "Android"}, {"iPhone", "an iPhone"}, {"iPad", "an iPad"}, {"Windows", "Windows"}, {"Mac OS X", "a Mac"}, {"CrOS", "a Chromebook"}, {"Linux", "Linux"}} {
		if strings.Contains(ua, o.token) {
			system = o.name
			break
		}
	}
	switch {
	case browser != "" && system != "":
		return browser + " on " + system
	case browser != "":
		return browser
	case system != "":
		return system
	}
	return "a browser"
}

// userTenants is the businesses a person signs in to.
func (s *Server) userTenants(ctx context.Context, user uuid.UUID) ([]uuid.UUID, error) {
	var tenants []uuid.UUID
	err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_tenant_scope($1, false)`, user).Scan(&tenants)
	return tenants, err
}

// setChatSignin turns chat sign-in on or off for the person
// (PUT /v1/me/chat-signin, {on}).
func (s *Server) setChatSignin(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil {
		writeErr(w, http.StatusForbidden, "chat sign-in belongs to a person, not an API key")
		return
	}
	var req struct {
		On *bool `json:"on"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.On == nil {
		s.fail(w, r, fmt.Errorf("%w: on is true or false", errBadRequest))
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `UPDATE users SET chat_signin = $2 WHERE id = $1`, p.UserID, *req.On); err != nil {
			return err
		}
		return auditTx(r, tx, "auth.chat_signin_setting", p.UserID.String(), map[string]any{"on": *req.On})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"chat_signin": *req.On})
}

// --- in chat ---

// waSignInLink answers "sign in" in chat: a one-time link, good for ten
// minutes, that opens the web app signed in. The chat is already bound to
// the person, so the link goes only where they are. Who signs in another
// way is told that way: single sign-on, an administrator's passkey, or the
// web's own sign-in when they turned chat sign-in off or the chat was
// linked from an emailed link less than a day ago.
func (s *Server) waSignInLink(ctx context.Context, c *chat) error {
	// Taskiem's chat in the app and on the web: they are signed in, and a
	// link's secret is never kept in the chat's record (historyText).
	if c.ch.Name() == "web" {
		return c.say(ctx, s, c.t("wa.signin.here"))
	}
	if s.PublicURL == "" {
		return c.say(ctx, s, c.t("wa.signin.unavailable"))
	}
	if ok, err := s.passwordUsable(ctx, c.p.UserID); err != nil || !ok {
		if err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.signin.sso", "link", strings.TrimRight(s.PublicURL, "/")+"/login"))
	}
	var status string
	var on bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT status, chat_signin FROM taskiem_auth_chat_state($1)`, c.p.UserID).Scan(&status, &on); err != nil {
		return err
	}
	login := strings.TrimRight(s.PublicURL, "/") + "/login"
	if !on {
		s.chatSigninRefused(ctx, c.p.UserID, c.ch.Name(), "link", "off", "", "")
		return c.say(ctx, s, c.t("wa.signin.off", "link", login))
	}
	if cooling, err := s.chatLinkCooling(ctx, c.p.UserID, c.ch.Name()); err != nil {
		return err
	} else if cooling {
		s.chatSigninRefused(ctx, c.p.UserID, c.ch.Name(), "link", "newly_linked", "", "")
		return c.say(ctx, s, c.t("door.cooling", "link", login))
	}
	if ok, err := s.chatNumberCurrent(ctx, c, "link"); err != nil || !ok {
		return err
	}
	if _, err := s.passwordSigninTenant(ctx, c.p.UserID, uuid.Nil); errors.Is(err, errPasskeyRequired) {
		return c.say(ctx, s, c.t("wa.signin.passkey", "link", strings.TrimRight(s.PublicURL, "/")+"/login"))
	} else if err != nil {
		return err
	}
	if !s.limiter("wa-signin:"+c.p.UserID.String(), 10*time.Minute, 3).Allow() {
		return c.say(ctx, s, c.t("wa.signin.too_many", "link", login))
	}
	token := newToken()
	var issued bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_chat_link_issue($1, $2, $3, $4::interval, $5)`,
		c.p.UserID, hashToken(token), c.ch.Name(), signinLinkTTL.String(), signinLinkMaxPerHour).Scan(&issued); err != nil {
		return err
	}
	if !issued {
		return c.say(ctx, s, c.t("wa.signin.too_many", "link", login))
	}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		return waAudit(ctx, tx, c.ch.Name(), c.p, "auth.signin_link", c.p.UserID.String(), nil)
	}); err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.signin.chat_link", "link", strings.TrimRight(s.PublicURL, "/")+"/signin#token="+token))
}

// chatNumberCurrent refuses, in the chat, a sign-in or password link to a
// WhatsApp number that is not the phone of the account: it may be somebody
// else's now (docs/spec/taskiem-for-everyone.md §5.5).
func (s *Server) chatNumberCurrent(ctx context.Context, c *chat, how string) (bool, error) {
	var current bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_chat_number_current($1, $2)`, c.p.UserID, c.ch.Name()).Scan(&current); err != nil || current {
		return current, err
	}
	s.chatSigninRefused(ctx, c.p.UserID, c.ch.Name(), how, "number_changed", "", "")
	return false, c.say(ctx, s, c.t("door.number_changed", "link", strings.TrimRight(s.PublicURL, "/")+"/login"))
}

// waPasswordLink answers "password" in chat: a one-time link, good for an
// hour, to choose a password, naming the email to sign in with. Without
// an email there is nothing to sign in with, so it asks for one first.
// It is a way in by the chat, so it is refused where "sign in" is: when
// the person turned chat sign-in off (which closes both doors against a
// number someone else now holds), and for a chat linked from an emailed
// link in the last day. An email no one confirmed gets no link either
// (docs/spec/chat-sign-in.md 3): it is confirmed first, where email can
// be sent. The link is kept as one delivered in chat, so using it proves
// the chat and not the mailbox (resetPassword).
func (s *Server) waPasswordLink(ctx context.Context, c *chat) error {
	if c.ch.Name() == "web" {
		return c.say(ctx, s, c.t("wa.password.here", "where", s.accountWhere()))
	}
	if s.PublicURL == "" {
		return c.say(ctx, s, c.t("wa.signin.unavailable"))
	}
	if ok, err := s.passwordUsable(ctx, c.p.UserID); err != nil || !ok {
		if err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.signin.sso", "link", strings.TrimRight(s.PublicURL, "/")+"/login"))
	}
	login := strings.TrimRight(s.PublicURL, "/") + "/login"
	var status string
	var on bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT status, chat_signin FROM taskiem_auth_chat_state($1)`, c.p.UserID).Scan(&status, &on); err != nil {
		return err
	}
	if !on {
		s.chatSigninRefused(ctx, c.p.UserID, c.ch.Name(), "password", "off", "", "")
		return c.say(ctx, s, c.t("wa.password.off", "link", login))
	}
	if cooling, err := s.chatLinkCooling(ctx, c.p.UserID, c.ch.Name()); err != nil {
		return err
	} else if cooling {
		s.chatSigninRefused(ctx, c.p.UserID, c.ch.Name(), "password", "newly_linked", "", "")
		return c.say(ctx, s, c.t("door.cooling", "link", login))
	}
	if ok, err := s.chatNumberCurrent(ctx, c, "password"); err != nil || !ok {
		return err
	}
	var email string
	var verified bool
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT email, email_verified_at IS NOT NULL FROM users WHERE id = $1`, c.p.UserID).Scan(&email, &verified)
	}); err != nil {
		return err
	}
	if emailPlaceholder(email) {
		return c.say(ctx, s, c.t("door.signin_email"))
	}
	// As proveFactor: where email cannot be sent, none can be confirmed.
	if !verified && s.mailOn() {
		return c.say(ctx, s, c.t("wa.password.unconfirmed"))
	}
	if !s.limiter("wa-password:"+c.p.UserID.String(), 10*time.Minute, 3).Allow() {
		return c.say(ctx, s, c.t("wa.too_fast"))
	}
	token, selector, secretHash := newResetToken()
	if _, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_auth_password_reset_issue($1, $2, $3, $4::interval, $5, 'chat')`, c.p.UserID, selector, secretHash, time.Hour.String(), c.ch.Name()); err != nil {
		return err
	}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		return waAudit(ctx, tx, c.ch.Name(), c.p, "auth.password_link", c.p.UserID.String(), nil)
	}); err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.signin.link", "domain", emailDomain(email), "link", strings.TrimRight(s.PublicURL, "/")+"/reset-password#token="+token))
}

// emailDomain is the part of an address chat may show: chat never
// carries an address, so the reply names where it is ("salon.test").
func emailDomain(email string) string {
	at := strings.LastIndex(email, "@")
	if at < 0 {
		return ""
	}
	return whatsapp.SafeText(email[at+1:])
}

// signOutWords end every session of the person's.
var signOutWords = []string{"sign out everywhere", "log out everywhere", "sign out all", "sign out of the web"}

// waSignOutEverywhere answers "sign out everywhere": every web session of
// the person's ends, in every business; chat is not a session and goes on.
// Asked first: it cannot be undone, and the person signs in again on each.
// In the Taskiem chat on You too (you_chat.go), where the person may have
// no business: their own sessions are counted there.
func (s *Server) waSignOutEverywhere(ctx context.Context, c *chat) error {
	if !c.understood && !c.tapped {
		if err := s.saveSession(ctx, c, stateConfirming, chatData{Understand: &chatUnderstand{Command: "sign out everywhere"}, Nonce: uuid.NewString()}, waPendingTTL); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("chat.signout.ask"), understoodButtons(c)...)
	}
	tenants, err := s.userTenants(ctx, c.p.UserID)
	if err != nil {
		return err
	}
	you := c.tenant.Kind == "personal"
	if you && !slices.Contains(tenants, c.tenant.ID) {
		tenants = append(tenants, c.tenant.ID)
	}
	var n int64
	if err := db.InTenantTx(ctx, s.Store.Pool, tenants, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE sessions SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL AND expires_at > now()`, c.p.UserID)
		if err != nil {
			return err
		}
		n = tag.RowsAffected()
		// Every conversation's window, in every business (chat_window.go).
		for _, t := range tenants {
			if err := clearWindowsTx(ctx, tx, t, c.p.UserID); err != nil {
				return err
			}
		}
		// Their own side's sessions too, which no business scope reaches
		// (not counted in a business: the count is of their businesses').
		var own int64
		if err := tx.QueryRow(ctx, `SELECT taskiem_auth_revoke_sessions($1, NULL)`, c.p.UserID).Scan(&own); err != nil {
			return err
		}
		if you {
			n += own
		}
		return waAudit(ctx, tx, c.ch.Name(), c.p, "auth.signout_everywhere", c.p.UserID.String(), map[string]any{"sessions": n})
	}); err != nil {
		return err
	}
	if n == 0 {
		return c.say(ctx, s, c.t("chat.signout.none"))
	}
	return c.say(ctx, s, c.t("chat.signout.done", "count", fmt.Sprint(n)))
}
