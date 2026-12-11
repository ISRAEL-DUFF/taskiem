package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// The person's one PIN (docs/spec/transaction-pin.md; spec 11.2). A person
// sets a four-digit PIN in the app or on the web (PUT /v1/me/pin), behind
// a passkey, an authenticator code or a code to their phone. It approves
// on WhatsApp under a policy whose step-up is "whatsapp_pin"
// (whatsapp_flows.go) and pays within its limits (payments_pin.go).
// Policies asking for "totp" or "passkey" never take it.
//
// Four digits are ten thousand PINs, so three things stand around it
// (the security audit of 11 December 2026):
//
//   - what is kept is keyed with a secret the database never holds
//     (secrets.Vault.PinMAC, TASKIEM_PIN_KEY). With no key, no PIN is set
//     or checked. The comparison is the database's (taskiem_pin_try):
//     what is kept is never read back;
//   - the lock lengthens: wrong tries are counted since the last right
//     PIN, the fifth locks it for 15 minutes, the tenth for an hour, the
//     fifteenth for a day, and the twentieth switches the PIN off until
//     it is set again. The first lock and the switching off are told to
//     the person on their own channels, not only where the tries came;
//   - a PIN set after only a code to the phone opens nothing for 24 hours
//     (pinHoldAfterCode): a number that changed hands does not pay.

const (
	// pinTriesARound: wrong tries before each lock.
	pinTriesARound = 5
	// pinHoldAfterCode: how long a PIN set after only a code to the phone
	// (or from the chat itself) waits before it pays or approves.
	pinHoldAfterCode = 24 * time.Hour
)

// pinTry is one PIN check. The check and its count are one statement
// under the PIN's row lock (taskiem_pin_try), so guesses sent side by
// side wait for each other and none passes a lock another set; a right
// PIN while locked, off or held is refused (not Right).
type pinTry struct {
	None        bool       // no PIN set
	Off         bool       // switched off, before this try or by it
	LockedUntil *time.Time // locked before this try: nothing checked
	HeldUntil   *time.Time // inside its hold: nothing checked or counted
	Right       bool
	Wrong       bool // checked, wrong and counted
	Failures    int  // wrong tries since the last right one
	NowLocked   bool // this wrong one locked it
	nowUntil    *time.Time
}

// left is the tries left before the next lock, after a wrong one.
func (t pinTry) left() int { return pinTriesARound - t.Failures%pinTriesARound }

// lockWords is how long this wrong try locked the PIN for.
func (t pinTry) lockWords() string {
	switch t.Failures / pinTriesARound {
	case 1:
		return "15 minutes"
	case 2:
		return "an hour"
	}
	return "a day"
}

// refusal is why a try that was not Right opened nothing: its code and
// its words, ending with what to do instead (other, a sentence).
func (t pinTry) refusal(other string) (string, string) {
	switch {
	case t.None:
		return "no_pin", "You have no PIN set. " + other
	case t.Off:
		return "pin_off", "Your PIN is switched off after too many wrong tries. Set a new one under Settings. " + other
	case t.LockedUntil != nil:
		return "pin_locked", "Your PIN is locked after too many wrong tries, until " + pinTime(*t.LockedUntil) + ". " + other
	case t.HeldUntil != nil:
		return "pin_held", "Your new PIN works from " + pinTime(*t.HeldUntil) + ": it was set with a code to your phone, and waits a day. " + other
	case t.NowLocked:
		return "pin_locked", "Too many wrong PINs: your PIN is locked for " + t.lockWords() + ". " + other
	}
	return "pin_wrong", fmt.Sprintf("That PIN is not right. %d tries left.", t.left())
}

// pinTime is a moment as the PIN's words say it, in Lagos's time.
func pinTime(at time.Time) string {
	if time.Until(at) > 12*time.Hour {
		return at.In(lagosTZ).Format("15:04 on 2 January")
	}
	return at.In(lagosTZ).Format("15:04")
}

// tryPin checks user's PIN against pin and counts the try. opens: the try
// would move money or approve, which a PIN inside its hold does not. The
// first lock since the last right PIN, and the switching off, are told to
// the person and recorded in each of their businesses.
func (s *Server) tryPin(ctx context.Context, user uuid.UUID, pin string, opens bool) (pinTry, error) {
	var t pinTry
	var mac []byte
	if validPin(pin) {
		var err error
		if mac, err = s.Vault.PinMAC(user, pin); err != nil {
			return t, err
		}
	} else if _, err := s.Vault.PinMAC(user, ""); err != nil {
		// No key: nothing is counted either.
		return t, err
	}
	var outcome string
	var until, held *time.Time
	err := db.InPersonTx(ctx, s.Store.Pool, user, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT outcome, failures, locked_until, pays_from, off FROM taskiem_pin_try($1, $2, $3)`, user, mac, opens).
			Scan(&outcome, &t.Failures, &until, &held, &t.Off)
	})
	if err != nil {
		return t, err
	}
	switch outcome {
	case "none":
		t.None = true
	case "locked":
		t.LockedUntil = until
	case "held":
		t.HeldUntil = held
	case "right":
		t.Right = true
	case "wrong":
		t.Wrong, t.NowLocked, t.nowUntil = true, until != nil, until
		if t.Failures == pinTriesARound || t.Off {
			s.pinLockTold(ctx, user, t)
		}
	}
	return t, nil
}

// pinLockTold tells the person their PIN was locked for the first time
// since it was last right, or switched off: on their chat apps, by email
// and on their phones, whoever was guessing and wherever. It is recorded
// in each of their businesses (pin.locked, pin.off).
func (s *Server) pinLockTold(ctx context.Context, user uuid.UUID, t pinTry) {
	action, title := "pin.locked", "Your Taskiem PIN is locked"
	words := "Your Taskiem PIN was typed wrong " + fmt.Sprint(t.Failures) + " times and is locked for " + t.lockWords() +
		". If that was not you, sign out everywhere and set a new PIN in the app, under Settings."
	if t.Off {
		action, title = "pin.off", "Your Taskiem PIN is switched off"
		words = "Your Taskiem PIN was typed wrong " + fmt.Sprint(t.Failures) + " times and is switched off. Nothing can be paid or approved with it. " +
			"Set a new one in the app, under Settings: it takes your passkey, your authenticator or a code to your phone."
	}
	if err := s.auditEverywhere(ctx, user, action, map[string]any{"failures": t.Failures}); err != nil {
		s.Logger.Warn("pin: recording a lock", "err", err)
	}
	s.background(ctx, "telling a person their PIN is locked", func(ctx context.Context) {
		s.tellYou(ctx, user, title, words, "/you/settings", "pin-lock:"+user.String())
		tenants, err := s.userTenants(ctx, user)
		if err != nil || len(tenants) == 0 {
			return
		}
		s.tellPerson(ctx, user, tenants[0], func(lang.Tag) string { return words }, title, words)
	})
}

// setPin sets or replaces user's PIN, opening after hold (0: at once).
func (s *Server) setPin(ctx context.Context, user uuid.UUID, pin string, hold time.Duration) error {
	mac, err := s.Vault.PinMAC(user, pin)
	if err != nil {
		return err
	}
	return db.InPersonTx(ctx, s.Store.Pool, user, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `SELECT taskiem_pin_set($1, $2, $3::interval)`, user, mac, hold.String())
		return err
	})
}

// removePin removes user's PIN; true when there was one.
func (s *Server) removePin(ctx context.Context, user uuid.UUID) (bool, error) {
	var had bool
	err := db.InPersonTx(ctx, s.Store.Pool, user, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT taskiem_wa_pin_remove($1)`, user).Scan(&had)
	})
	return had, err
}

type waPinInfo struct {
	Set         bool       `json:"set"`
	SetAt       *time.Time `json:"set_at,omitempty"`
	LockedUntil *time.Time `json:"locked_until,omitempty"`
	// PaysFrom: set after only a code to the phone, it opens nothing
	// until then.
	PaysFrom *time.Time `json:"pays_from,omitempty"`
	// Off: switched off after too many wrong tries, until set again.
	Off bool `json:"switched_off,omitempty"`
}

// usable: set, and neither locked nor switched off.
func (i waPinInfo) usable() bool { return i.Set && i.LockedUntil == nil && !i.Off }

func (s *Server) waPinInfo(ctx context.Context, user uuid.UUID) (waPinInfo, error) {
	var out waPinInfo
	err := db.InPersonTx(ctx, s.Store.Pool, user, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT set_at, locked_until, pays_from, off FROM taskiem_pin_info($1)`, user).Scan(&out.SetAt, &out.LockedUntil, &out.PaysFrom, &out.Off)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	out.Set = err == nil
	return out, err
}

// validPin: four digits.
func validPin(pin string) bool {
	return len(pin) == whatsapp.PinLength && strings.Trim(pin, "0123456789") == ""
}

// pinWeakWords says why a weak PIN is refused.
const pinWeakWords = "choose a PIN that is not one digit repeated or a run like 1234"

// weakPin: one digit repeated, or a run up or down.
func weakPin(pin string) bool {
	same, up, down := true, true, true
	for i := 1; i < len(pin); i++ {
		d := int(pin[i]) - int(pin[i-1])
		same = same && d == 0
		up = up && (d == 1 || d == -9)
		down = down && (d == -1 || d == 9)
	}
	return same || up || down
}

// setWhatsAppPin sets or replaces the caller's PIN. It needs a bound
// number and a fresh passkey assertion or authenticator code: the PIN
// stands in for those factors in WhatsApp, so it is never easier to get
// than they are.
func (s *Server) setWhatsAppPin(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil || p.EndUser != nil {
		writeErr(w, http.StatusForbidden, "a WhatsApp PIN belongs to a person, not an API key")
		return
	}
	if s.WhatsApp == nil {
		s.fail(w, r, errWhatsAppOff)
		return
	}
	var req struct {
		Pin string `json:"pin"`
		factorProof
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if !validPin(req.Pin) {
		s.fail(w, r, fmt.Errorf("%w: the PIN is %d digits", errBadRequest, whatsapp.PinLength))
		return
	}
	if weakPin(req.Pin) {
		s.fail(w, r, fmt.Errorf("%w: %s", errBadRequest, pinWeakWords))
		return
	}
	var number *string
	if err := s.Store.Pool.QueryRow(r.Context(), `SELECT number FROM taskiem_wa_binding($1)`, p.UserID).Scan(&number); err != nil {
		s.fail(w, r, err)
		return
	}
	if number == nil {
		s.fail(w, r, fmt.Errorf("%w: link your WhatsApp number first", errConflict))
		return
	}
	f, _, err := s.factorsOf(r.Context(), p.TenantID, p.UserID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !f.Passkey && !f.TOTP {
		s.fail(w, r, fmt.Errorf("%w: add a passkey or an authenticator first; the PIN stands in for them on WhatsApp", errConflict))
		return
	}
	if !s.proveFactor(w, r, req.factorProof, "whatsapp.pin") {
		return
	}
	// Behind a passkey or an authenticator: it pays at once (pin_me.go).
	if err := s.setPin(r.Context(), p.UserID, req.Pin, 0); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.auditEverywhere(r.Context(), p.UserID, "whatsapp.pin.set", map[string]any{"channel": "web", "ip": clientIP(r)}); err != nil {
		s.fail(w, r, err)
		return
	}
	info, err := s.waPinInfo(r.Context(), p.UserID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, info)
}

// removeWhatsAppPin removes the caller's PIN (no proof: it only takes a
// way to approve away).
func (s *Server) removeWhatsAppPin(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil || p.EndUser != nil {
		writeErr(w, http.StatusForbidden, "a WhatsApp PIN belongs to a person, not an API key")
		return
	}
	had, err := s.removePin(r.Context(), p.UserID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !had {
		writeErr(w, http.StatusNotFound, "no PIN is set")
		return
	}
	if err := s.auditEverywhere(r.Context(), p.UserID, "whatsapp.pin.remove", map[string]any{"channel": "web", "ip": clientIP(r)}); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
