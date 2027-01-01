package api

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Keeping a chat binding its owner's (docs/spec/chat-way-in.md 6.3, 12).
// A chat-born account's number is its only credential until it adds an
// email, and operators reissue numbers that fall silent. So every binding
// silent for BindingDormantDays is dormant: it is sent nothing that
// carries a business's data (taskiem_wa_numbers and taskiem_tg_accounts
// leave it out) and its messages act on nothing until it is proven again,
// with the chat PIN, or by linking it again from the web. Dormant as long
// again, it is removed and the address is a stranger. The chat PIN is set
// from the chat by a person with no other credential, in the PIN form
// (encrypted to Taskiem), never as a message. And the terms: an account
// from before them is asked once, in chat as on the web.

// bindingGate records a bound person's message on their binding; a
// dormant one gets only the way to prove it (true: answered).
func (s *Server) bindingGate(ctx context.Context, c *chat, user uuid.UUID) (bool, error) {
	channel := c.ch.Name()
	if s.BindingDormantDays <= 0 || channel != "whatsapp" && channel != "telegram" {
		return false, nil
	}
	var state string
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_binding_touch($1, $2, $3)`, channel, user, s.BindingDormantDays).Scan(&state); err != nil {
		return true, err
	}
	if state != "dormant" {
		return false, nil
	}
	// The code of a link just started from their account (Link again): what
	// the web's page asks them to send. It links the number anew.
	if channel == "whatsapp" && c.in.Type == "text" {
		if m := sixDigits.FindStringSubmatch(c.in.Text); m != nil {
			var linking *uuid.UUID
			if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_wa_otp_user_for($1, $2)`, c.addr, m[1]).Scan(&linking); err != nil {
				return true, err
			}
			if linking != nil {
				if _, err := s.waVerifyCode(ctx, *linking, m[1], "whatsapp", ""); err != nil {
					return true, c.say(ctx, s, c.t("wa.code_failed", "reason", err.Error()))
				}
				return true, c.say(ctx, s, c.t("wa.linked"))
			}
		}
	}
	if !s.limiter("dormant:"+c.addr, 10*time.Minute, 3).Allow() {
		return true, nil
	}
	days := strconv.Itoa(s.BindingDormantDays)
	if c.wa != nil && c.wa.Config.FlowKey != nil && len(c.tenants) > 0 {
		pin, err := s.waPinInfo(ctx, user)
		if err != nil {
			return true, err
		}
		if pin.Set && pin.LockedUntil == nil {
			c.tenant = c.tenants[0]
			sent, err := s.waSendChatPinFlow(ctx, c, user, "pin_wake", c.t("dormant.form_title"), c.t("dormant.prove", "days", days))
			if sent || err != nil {
				return true, err
			}
		}
	}
	return true, s.waSay(ctx, c.ch, c.addr, "", c.t("dormant.relink", "days", days, "where", s.accountWhere()))
}

// waChatPin answers "pin": the PIN form, for a person whose chat is their
// only credential; anyone with a passkey, an authenticator or a password
// sets it in the web app, behind those.
func (s *Server) waChatPin(ctx context.Context, c *chat) error {
	f, _, err := s.factorsOf(ctx, c.tenant.ID, c.p.UserID)
	if err != nil {
		return err
	}
	if f.Passkey || f.TOTP || f.Password {
		return c.say(ctx, s, c.t("chatpin.web", "where", s.accountWhere()))
	}
	// A PIN is set from the chat only when none is set: holding the chat
	// is not enough to replace it (nor to undo its lock); changing it
	// takes the app or the web, behind a code to the phone or a passkey.
	if pin, err := s.waPinInfo(ctx, c.p.UserID); err != nil {
		return err
	} else if pin.Set {
		return c.say(ctx, s, c.t("chatpin.set_already", "where", s.accountWhere()))
	}
	if c.wa == nil || c.wa.Config.FlowKey == nil {
		return c.say(ctx, s, c.t("chatpin.not_here"))
	}
	sent, err := s.waSendChatPinFlow(ctx, c, c.p.UserID, "pin_set", c.t("chatpin.form_title"), c.t("chatpin.form"))
	if err != nil || sent {
		return err
	}
	return c.say(ctx, s, c.t("chatpin.not_here"))
}

// waSendChatPinFlow sends the PIN form to set the chat PIN (pin_set) or
// to wake a dormant binding with it (pin_wake), in c.tenant's records.
func (s *Server) waSendChatPinFlow(ctx context.Context, c *chat, user uuid.UUID, kind, title, body string) (bool, error) {
	tok, hash := whatsapp.NewFlowToken(c.tenant.ID)
	summary := c.t("chatpin.summary")
	meta, _ := json.Marshal(map[string]any{"title": title, "summary": summary})
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO whatsapp_flows (token_hash, tenant_id, kind, number, phone_number_id, user_id, data, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, now() + $8::interval)`, hash, c.tenant.ID, kind, c.addr, c.wa.Config.PhoneNumberID, user,
			meta, waHandoffTTL.String())
		return err
	})
	if err != nil {
		return false, err
	}
	_, err = c.wa.Client.SendFlow(ctx, c.addr, whatsapp.FlowMessage{Flow: whatsapp.FlowPin, Token: tok, CTA: c.t("button.enter_pin"), Screen: whatsapp.ScreenPin,
		Data: whatsapp.PinForm(title, summary, ""), Body: body})
	if err != nil {
		s.Logger.Warn("whatsapp: sending a chat PIN form", "err", err)
		s.waDropFlow(ctx, c.tenant.ID, hex.EncodeToString(hash))
		return false, nil
	}
	return true, nil
}

// waFlowChatPin answers the PIN form sent by waSendChatPinFlow: on
// submission it sets the PIN, or checks it (wrong ones counted toward the
// lock) and wakes the binding.
func (s *Server) waFlowChatPin(ctx context.Context, row flowRow, req whatsapp.FlowRequest) any {
	title, _ := row.data["title"].(string)
	summary, _ := row.data["summary"].(string)
	screen := func(problem string) any {
		return flowScreen(whatsapp.ScreenPin, whatsapp.PinForm(title, summary, problem))
	}
	if req.Action != "data_exchange" || row.user == nil {
		return screen("")
	}
	user := *row.user
	finish := func(status, outcome string) any {
		if err := s.setFlow(ctx, row, status, map[string]any{"title": title, "summary": summary, "outcome": outcome}); err != nil {
			s.Logger.Error("whatsapp: closing a chat PIN form", "err", err)
		}
		if status == "done" {
			return flowDone(req.FlowToken)
		}
		return screen(outcome)
	}
	audit := func(action string, detail map[string]any) {
		p, err := s.principalOf(ctx, row.tenant, user)
		if err != nil {
			return
		}
		_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{row.tenant}, func(tx pgx.Tx) error {
			return waAudit(ctx, tx, "whatsapp", p, action, user.String(), detail)
		})
	}
	const wrong = "Something went wrong; try again."
	pin, _ := req.Data["pin"].(string)
	if row.kind == "pin_set" {
		switch {
		case !validPin(pin):
			return screen(fmt.Sprintf("The PIN is %d digits.", whatsapp.PinLength))
		case weakPin(pin):
			return screen("Choose a PIN that is not one digit repeated or a run like 1234.")
		}
		// Still a person with no other credential.
		if f, _, err := s.factorsOf(ctx, row.tenant, user); err != nil {
			s.Logger.Error("whatsapp: a chat PIN", "err", err)
			return screen(wrong)
		} else if f.Passkey || f.TOTP || f.Password {
			const m = "Set your PIN in the Taskiem app or the web app, under Settings › PIN."
			return finish("refused", m)
		}
		// Only when none is set: one set meanwhile is not replaced from
		// here. The form reached the chat's own number, as a code to the
		// phone would: the PIN pays at once (docs/spec/transaction-pin.md).
		if pinNow, err := s.waPinInfo(ctx, user); err != nil {
			s.Logger.Error("whatsapp: a chat PIN", "err", err)
			return screen(wrong)
		} else if pinNow.Set {
			const m = "You have a PIN already. To change it, open Settings › PIN in the Taskiem app or the web app: we send a code to this number first."
			return finish("refused", m)
		}
		if _, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_pin_set_hold($1, $2, '0'::interval)`, user, hashPassword(pin)); err != nil {
			s.Logger.Error("whatsapp: setting a chat PIN", "err", err)
			return screen(wrong)
		}
		audit("whatsapp.pin.set", map[string]any{"via": "chat"})
		return finish("done", "Your chat PIN is set. Keep it to yourself: it proves this chat is yours.")
	}
	t, err := s.tryPin(ctx, user, pin)
	switch {
	case err != nil:
		s.Logger.Error("whatsapp: checking a PIN", "err", err)
		return screen(wrong)
	case t.None:
		const m = "You have no chat PIN. Link this number again from the web app."
		return finish("refused", m)
	case t.LockedUntil != nil:
		m := "Your PIN is locked after too many wrong tries, until " + t.LockedUntil.UTC().Format("15:04") + " UTC."
		return finish("refused", m)
	}
	ok, failures, nowLocked := t.Right, t.Failures, t.NowLocked
	if !ok {
		audit("whatsapp.pin.fail", map[string]any{"failures": failures, "via": "wake"})
		if nowLocked {
			return finish("refused", "Too many wrong PINs: your PIN is locked for 15 minutes.")
		}
		return screen(pinWrongWords(waPinMaxFailures - failures))
	}
	if _, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_binding_wake('whatsapp', $1)`, user); err != nil {
		s.Logger.Error("whatsapp: waking a binding", "err", err)
		return screen(wrong)
	}
	audit("binding.wake", map[string]any{"via": "chat_pin"})
	return finish("done", "This chat is yours again. Send *help* to carry on.")
}

// termsAgreePrefix starts the id of the I agree button; the mark of the
// versions it was sent with follows.
const termsAgreePrefix = "terms:agree"

// termsInChat asks an account from before the current terms to agree, once
// (as a message of its own, then the person's message goes on), and takes
// their agreement: the button, or "I agree". Typed, it is to the versions
// they were last asked about, as is a button from before it carried them;
// when those are no longer the ones in force, nothing is recorded and they
// are asked again. true: answered.
func (s *Server) termsInChat(ctx context.Context, c *chat, text string) (bool, error) {
	t := s.terms()
	if !t.On() {
		return false, nil
	}
	state := func() (accepted, asked bool, err error) {
		err = s.Store.Pool.QueryRow(ctx, `SELECT accepted, asked FROM taskiem_terms_state($1, $2, $3)`, c.p.UserID, t.Version, t.PrivacyVersion).Scan(&accepted, &asked)
		return
	}
	// ask records that they were asked; true the first time.
	ask := func() (first bool, err error) {
		err = s.Store.Pool.QueryRow(ctx, `SELECT taskiem_terms_asked($1, $2, $3, $4)`, c.p.UserID, t.Version, t.PrivacyVersion, c.ch.Name()).Scan(&first)
		return
	}
	button := whatsapp.Button{ID: termsAgreePrefix + ":" + t.mark(), Title: c.t("terms.button")}
	mark, tapped := strings.CutPrefix(c.in.Reply, termsAgreePrefix)
	if tapped || normalizeCommand(text) == "i agree" {
		if mark = strings.TrimPrefix(mark, ":"); mark == "" {
			_, asked, err := state()
			if err != nil {
				return true, err
			}
			if asked {
				mark = t.mark()
			}
		}
		if mark != t.mark() {
			if _, err := ask(); err != nil {
				return true, err
			}
			return true, s.waSay(ctx, c.ch, c.addr, "", c.t("terms.changed")+"\n\n"+c.t("terms.ask", "link", s.termsLink()), button)
		}
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
			return s.termsAcceptTx(ctx, tx, t, c.tenant.ID, c.p.UserID, c.ch.Name(), nil)
		})
		if err != nil {
			return true, err
		}
		return true, c.say(ctx, s, c.t("terms.thanks"))
	}
	key := c.p.UserID.String() + "|" + t.Version + "|" + t.PrivacyVersion
	if _, seen := s.termsAsked.Load(key); seen {
		return false, nil
	}
	accepted, asked, err := state()
	if err != nil {
		return true, err
	}
	if !accepted && !asked {
		first, err := ask()
		if err != nil {
			return true, err
		}
		if first {
			if err := s.waSay(ctx, c.ch, c.addr, "", c.t("terms.ask", "link", s.termsLink()), button); err != nil {
				return true, err
			}
		}
	}
	s.termsAsked.Store(key, true)
	return false, nil
}

// termsLink is where the terms and privacy notice are read.
func (s *Server) termsLink() string {
	if s.terms().URL != "" {
		return s.terms().URL
	}
	if s.PublicURL != "" {
		return s.PublicURL + "/terms"
	}
	return "Taskiem's website"
}

// restingWarn is how many days before a silent chat rests its person is told.
const restingWarn = 7

// tellResting tells people who only read Taskiem's messages that their chat
// is about to rest, once per silence, while it still can: on the chat, and
// in the bell. Any message they send starts the days again.
func (s *Server) tellResting(ctx context.Context) error {
	rows, err := s.Store.Pool.Query(ctx, `SELECT channel, user_id, tenant_id, last_active_at, dedup FROM taskiem_bindings_resting_soon($1, $2, 200)`, s.BindingDormantDays, restingWarn)
	if err != nil {
		return err
	}
	type quiet struct {
		Channel      string
		User, Tenant uuid.UUID
		Last         time.Time
		Dedup        string
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[quiet])
	if err != nil {
		return err
	}
	var errs []error
	for _, q := range list {
		app := "WhatsApp"
		if q.Channel == "telegram" {
			app = "Telegram"
		}
		day := q.Last.AddDate(0, 0, s.BindingDormantDays).In(storefront.Lagos).Format("2 January")
		al := alerts.Alert{Kind: "chat_resting", Dedup: q.Dedup, Group: q.Channel, Link: "/account",
			Title: "Write to Taskiem on " + app + " by " + day,
			Body: fmt.Sprintf("You have not written to Taskiem on %s for %d days. Write anything there, such as menu, by %s. If you do not, Taskiem stops sending you messages there, and you must link it again.",
				app, int(time.Since(q.Last).Hours()/24), day)}
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{q.Tenant}, func(tx pgx.Tx) error {
			_, _, err := alerts.TellPeople(ctx, tx, q.Tenant, []uuid.UUID{q.User}, al)
			return err
		}); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// dormantSweep marks silent bindings dormant and removes those dormant a
// further span, at most once an hour per replica (WhatsAppTick).
func (s *Server) dormantSweep(ctx context.Context) error {
	if s.BindingDormantDays <= 0 || !s.limiter("dormant-sweep", time.Hour, 1).Allow() {
		return nil
	}
	if err := s.tellResting(ctx); err != nil {
		s.Logger.Warn("chat bindings: telling whose chat is about to rest", "err", err)
	}
	var dormant, removed int
	if err := s.Store.Pool.QueryRow(ctx, `SELECT dormant, removed FROM taskiem_bindings_dormant_sweep($1)`, s.BindingDormantDays).Scan(&dormant, &removed); err != nil {
		return err
	}
	if dormant > 0 || removed > 0 {
		s.Logger.Info("chat bindings: dormant sweep", "dormant", dormant, "removed", removed)
	}
	return nil
}
