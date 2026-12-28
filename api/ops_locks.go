package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Locking someone's account (decision 0088,
// docs/operator-console.md#lock-an-account), when it may be in someone
// else's hands. One of the staff locks it, at once; unlocking takes two.
// What a lock stops is in the database (migration 02160), so that no way of
// signing in can miss it.

func (s *Server) opsLockRoutes(r chi.Router) {
	r.Get("/accounts/locked", s.opsLockedAccounts)
	r.Post("/accounts/{id}/lock", s.opsLockAccount)
	r.Post("/accounts/{id}/pay-ways/remove", s.opsPayWaysRemove)
}

// isAccountLocked reports whether err is the database refusing to sign
// someone in, or change how they do, because their account is locked.
func isAccountLocked(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "TL001"
}

// lockedWords tells someone their account is locked, and whom to write to.
func (s *Server) lockedWords(l lang.Tag) string {
	if s.SupportEmail != "" {
		return tr(l, "account.locked") + " " + tr(l, "account.locked.write", "email", s.SupportEmail)
	}
	return tr(l, "account.locked")
}

// lockedChat answers someone whose account is locked, on any chat app, and
// reports whether it is: nothing else they write is read.
func (s *Server) lockedChat(ctx context.Context, ch chatChannel, addr string, user uuid.UUID) (bool, error) {
	if user == uuid.Nil {
		return false, nil
	}
	var locked bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_account_locked($1)`, user).Scan(&locked); err != nil || !locked {
		return err != nil, err
	}
	if !s.limiter("locked:"+addr, 10*time.Minute, 3).Allow() {
		return true, nil
	}
	return true, s.waSay(ctx, ch, addr, "", s.lockedWords(s.chooseLang(ctx, uuid.Nil, addr, "").Tag))
}

// opsAccountLock is a lock as staff see it.
type opsAccountLock struct {
	ID       uuid.UUID  `json:"id"`
	Person   uuid.UUID  `json:"person"`
	Number   *string    `json:"number"` // masked in the list
	Email    string     `json:"email"`
	Reason   string     `json:"reason"`
	LockedBy string     `json:"locked_by"`
	LockedAt time.Time  `json:"locked_at"`
	EndedBy  *string    `json:"ended_by"`
	EndedWhy *string    `json:"ended_why"`
	EndedAt  *time.Time `json:"ended_at"`
	// Businesses are theirs whose payments out came on hold with it.
	Businesses json.RawMessage `json:"businesses"`
	// Asked is that unlocking it waits for a second person in Requests.
	Asked bool `json:"asked"`
}

// opsLocksTx is one person's locks, the one that stands first; or, with a
// nil person, everyone's that stand.
func opsLocksTx(ctx context.Context, tx pgx.Tx, person *uuid.UUID) ([]opsAccountLock, error) {
	list, err := opsRows[opsAccountLock](ctx, tx, `SELECT id, user_id, number, email, reason, locked_by, locked_at, ended_by, ended_why, ended_at, businesses, false FROM taskiem_ops_account_locks($1)`, person)
	for i := range list {
		if list[i].Number != nil {
			*list[i].Number = whatsapp.MaskNumber(*list[i].Number)
		}
		list[i].Email = maskedIf(realEmail(list[i].Email))
	}
	return list, err
}

// asked marks the locks whose end waits in Requests.
func (s *Server) opsLocksAsked(ctx context.Context, list []opsAccountLock) error {
	if len(list) == 0 {
		return nil
	}
	reqs, err := ops.Requests(ctx, s.Store.Pool, true)
	for _, q := range reqs {
		for i := range list {
			if q.Kind == "person.unlock" && list[i].EndedAt == nil && q.Target == list[i].Person.String() {
				list[i].Asked = true
			}
		}
	}
	return err
}

// opsLockedAccounts is GET /accounts/locked: the accounts locked now, the longest
// first, so that none is forgotten.
func (s *Server) opsLockedAccounts(w http.ResponseWriter, r *http.Request) {
	var list []opsAccountLock
	var recoveries []opsRecovery
	err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		if list, err = opsLocksTx(r.Context(), tx, nil); err == nil {
			recoveries, err = opsRecoveriesTx(r.Context(), tx, nil)
		}
		return err
	})
	if err == nil {
		err = s.opsLocksAsked(r.Context(), list)
	}
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"locks": nonNil(list), "recoveries": nonNil(recoveries)})
}

// opsLockAccount locks an account, at once. The person is told where they can be
// reached, before nothing more goes there.
func (s *Server) opsLockAccount(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "person")
	if !ok {
		return
	}
	var req struct {
		// Businesses are those of theirs whose payments out stop too.
		Businesses []uuid.UUID `json:"businesses"`
		Reason     string      `json:"reason"`
		StepUp     *opsStepUp  `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	reason, ok := opsReason(w, req.Reason)
	if !ok || !s.checkOpsStepUp(w, r, req.StepUp, "ops.person.lock", id.String()) {
		return
	}
	ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
	var lock uuid.UUID
	var ended int
	var held []uuid.UUID
	var to ownContacts
	var holds []opsHold
	err := s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		p, err := opsPersonBriefTx(ctx, tx, id)
		if err != nil {
			return err
		}
		if to, err = ownContactsTx(ctx, tx, id, p); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT id, sessions, held FROM taskiem_ops_account_lock($1, $2, $3, $4)`, id, nonNil(req.Businesses), reason, actor).Scan(&lock, &ended, &held); err != nil {
			return err
		}
		list, err := opsHoldsTx(ctx, tx, false)
		if err != nil {
			return err
		}
		for _, h := range list {
			for _, t := range held {
				if h.Tenant != nil && *h.Tenant == t {
					holds = append(holds, h)
				}
			}
		}
		if err := lockAudits(r, tx, widen, p, holds, actor, "member.lock", "payouts.hold", id, nil); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, actor, "account.lock", id.String(), map[string]any{"reason": reason, "lock": lock, "sessions": ended, "held": held})
	})
	if pe := (*pgconn.PgError)(nil); errors.As(err, &pe) && (pe.Code == "23505" || pe.Code == "55000") {
		said := pe.Message
		if pe.Code == "23505" {
			said = "this account is locked already"
		}
		writeErr(w, http.StatusConflict, said)
		return
	}
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	s.background(ctx, "an account locked", func(ctx context.Context) {
		s.tellOwn(ctx, to, lang.EN, "Your Taskiem account is locked", s.lockedWords(lang.EN))
		for _, h := range holds {
			if h.Name != nil { // their own wallet is in what they are told
				s.tellHold(ctx, h, true)
			}
		}
	})
	writeJSON(w, http.StatusCreated, map[string]any{"id": lock, "signed_out": ended})
}

// lockAudits writes a lock, or its end, to the log of each business the
// person is in, and the holds that came or went with it to those they are
// on. It says who, and not why: the reason is about a person.
func lockAudits(r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, p opsPersonBrief, holds []opsHold, actor, action, holdAction string, person uuid.UUID, more map[string]any) error {
	for _, b := range p.Businesses {
		if b.Status != "active" {
			continue
		}
		if err := widen(b.ID); err != nil {
			return err
		}
		if err := tenantAudit(r, tx, b.ID, actor, action, person.String(), more); err != nil {
			return err
		}
	}
	for _, h := range holds {
		if err := widen(*h.Tenant); err != nil {
			return err
		}
		if err := tenantAudit(r, tx, *h.Tenant, actor, holdAction, h.ID.String(), map[string]any{"scope": h.Scope, "hold": h.ID, "reason": h.Reason}); err != nil {
			return err
		}
	}
	return nil
}

// ownContacts is where a person can be reached, read before a lock closes
// it: while one stands, nothing goes to their chats.
type ownContacts struct {
	Person   uuid.UUID
	Email    string
	WhatsApp *string
	Telegram *int64
}

func ownContactsTx(ctx context.Context, tx pgx.Tx, id uuid.UUID, p opsPersonBrief) (c ownContacts, err error) {
	c.Person = id
	if p.EmailConfirmed {
		c.Email = p.Email
	}
	if err = tx.QueryRow(ctx, `SELECT number FROM taskiem_wa_binding($1)`, id).Scan(&c.WhatsApp); err != nil {
		return c, err
	}
	return c, tx.QueryRow(ctx, `SELECT telegram_id FROM taskiem_tg_binding($1)`, id).Scan(&c.Telegram)
}

// tellOwn writes to a person everywhere they can be reached.
func (s *Server) tellOwn(ctx context.Context, c ownContacts, l lang.Tag, title, body string) (told int) {
	msg := linkPhoneMessage(uuid.Nil, "", whatsapp.SafeText(title), whatsapp.SafeText(body), nil)
	if c.WhatsApp != nil && s.WhatsApp != nil {
		if _, err := s.WhatsApp.Send(ctx, *c.WhatsApp, msg); err != nil {
			s.Logger.Warn("telling a person about their account on WhatsApp", "err", err)
		} else {
			told++
		}
	}
	if c.Telegram != nil && s.Telegram != nil {
		if _, err := s.Telegram.Send(ctx, "tg:"+strconv.FormatInt(*c.Telegram, 10), msg); err != nil {
			s.Logger.Warn("telling a person about their account on Telegram", "err", err)
		} else {
			told++
		}
	}
	if c.Email != "" && s.mailOn() {
		if err := s.sendMail(ctx, c.Email, title, body+"\n"); err != nil {
			s.Logger.Error("telling a person about their account by email", "err", err)
		} else {
			told++
		}
	}
	return told
}

// opsAccountUnlock ends a lock, with a second person's yes.
var opsAccountUnlock = opsRequestKind{title: "Unlock an account", ask: ops.AccountLock, approve: ops.AccountRecover,
	check: func(s *Server, r *http.Request, target string, _ json.RawMessage) (string, string, any, error) {
		id, err := uuid.Parse(target)
		if err != nil {
			return "", "", nil, fmt.Errorf("%w: an account to unlock is named by its id", errBadRequest)
		}
		var l *opsAccountLock
		if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
			l, err = opsLockTx(r.Context(), tx, id)
			return err
		}); err != nil {
			return "", "", nil, err
		}
		return id.String(), l.who(), map[string]any{"locked_for": l.Reason, "locked_by": l.LockedBy, "locked_at": l.LockedAt}, nil
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
		id, err := uuid.Parse(q.Target)
		if err != nil {
			return nil, err
		}
		if _, err := opsLockTx(ctx, tx, id); err != nil {
			return nil, err
		}
		p, holds, err := opsUnlockTx(r, tx, widen, id, q.Reason, actor)
		if err != nil {
			return nil, err
		}
		if err := ops.AuditTx(ctx, tx, actor, "account.unlock", id.String(), map[string]any{"reason": q.Reason, "asked_by": q.AskedBy, "request": q.ID}); err != nil {
			return nil, err
		}
		to, err := ownContactsTx(ctx, tx, id, p)
		if err != nil {
			return nil, err
		}
		return func(map[string]any) {
			s.background(ctx, "an account unlocked", func(ctx context.Context) {
				s.tellOwn(ctx, to, lang.EN, "Your Taskiem account is unlocked", "You can sign in again. If you did not ask for this, tell us at once"+s.writeTo()+".")
				for _, h := range holds {
					if h.Name != nil {
						s.tellHold(ctx, h, false)
					}
				}
			})
		}, nil
	}}

// writeTo is " at support@…", or nothing where there is no address.
func (s *Server) writeTo() string {
	if s.SupportEmail == "" {
		return ""
	}
	return " at " + s.SupportEmail
}

var errNotLocked = fmt.Errorf("%w: this account is not locked", errConflict)

func (l *opsAccountLock) who() string {
	switch {
	case l.Number != nil:
		return *l.Number
	case l.Email != "":
		return l.Email
	}
	return "an account with no phone or email"
}

// opsLockTx is the lock that stands on someone's account.
func opsLockTx(ctx context.Context, tx pgx.Tx, person uuid.UUID) (*opsAccountLock, error) {
	list, err := opsLocksTx(ctx, tx, &person)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 || list[0].EndedAt != nil {
		return nil, errNotLocked
	}
	return &list[0], nil
}

// opsUnlockTx ends a lock and the holds that came with it, and writes both
// to the logs of the businesses. It gives those holds.
func opsUnlockTx(r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, id uuid.UUID, reason, actor string) (p opsPersonBrief, holds []opsHold, err error) {
	ctx := r.Context()
	if p, err = opsPersonBriefTx(ctx, tx, id); err != nil {
		return p, nil, err
	}
	before, err := opsHoldsTx(ctx, tx, false)
	if err != nil {
		return p, nil, err
	}
	var lifted []uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT taskiem_ops_account_unlock($1, $2, $3)`, id, reason, actor).Scan(&lifted); err != nil {
		return p, nil, err
	}
	after, err := opsHoldsTx(ctx, tx, false)
	if err != nil {
		return p, nil, err
	}
	still := map[uuid.UUID]bool{}
	for _, h := range after {
		still[h.ID] = true
	}
	for _, h := range before {
		if !still[h.ID] {
			holds = append(holds, h)
		}
	}
	return p, holds, lockAudits(r, tx, widen, p, holds, actor, "member.unlock", "payouts.lift", id, nil)
}

// opsPayWaysRemove takes away someone's payment PIN and the phones they pay
// with by fingerprint. They set them again themselves: staff never can.
func (s *Server) opsPayWaysRemove(w http.ResponseWriter, r *http.Request) {
	var req opsAsk
	id, ok := s.opsAskOf(w, r, &req, "id", "person")
	if !ok {
		return
	}
	var pin bool
	var keys int
	var to ownContacts
	if !s.opsPersonChange(w, r, id, req, "ops.person.pay_ways", "account.pay_ways", func(tx pgx.Tx, p opsPersonBrief, detail map[string]any) (err error) {
		if err := tx.QueryRow(r.Context(), `SELECT pin, fingerprints FROM taskiem_ops_pay_ways_remove($1)`, id).Scan(&pin, &keys); err != nil {
			return err
		}
		if !pin && keys == 0 {
			return refuse("they have no payment PIN and pay with no fingerprint")
		}
		detail["pin"], detail["fingerprints"] = pin, keys
		to, err = ownContactsTx(r.Context(), tx, id, p)
		return err
	}) {
		return
	}
	s.background(r.Context(), "ways to pay removed", func(ctx context.Context) {
		s.tellOwn(ctx, to, lang.EN, "Your payment PIN is removed",
			"Taskiem support removed your payment PIN and the phones you pay with by fingerprint, because someone asked for you. You choose a new PIN in the app. We never ask for a PIN. If it was not you, tell us at once"+s.writeTo()+".")
	})
	writeJSON(w, http.StatusOK, map[string]any{"pin": pin, "fingerprints": keys})
}
