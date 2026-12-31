package api

import (
	"crypto/sha256"
	"encoding/hex"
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

	"github.com/israel-duff/taskiem/engine/ops"
)

// What staff look after themselves (docs/operator-console.md#your-account):
// the lock after half an hour without use, a spare passkey, an Owner's
// recovery codes, and signing out everywhere else.

// opsWhileLocked is what a locked session may still ask for.
var opsWhileLocked = map[string]bool{"/auth/unlock/options": true, "/auth/unlock": true, "/auth/lock": true, "/auth/logout": true}

const (
	opsUnlockOp = "ops.session.unlock"
	// opsOwn is the target of what someone does to their own account.
	opsOwn = "self"
	// opsNewPasskey is the scope of a spare passkey's challenge: apart from
	// one from an enrolment link.
	opsNewPasskey = "ops.account.passkey.new"
)

func (s *Server) opsLock(w http.ResponseWriter, r *http.Request) {
	if _, err := s.Store.Pool.Exec(r.Context(), `SELECT taskiem_ops_session_lock($1)`, ops.HashToken(operatorFrom(r.Context()).token)); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) opsUnlockOptions(w http.ResponseWriter, r *http.Request) {
	if s.passkeysOn(w) {
		s.opsAssertOptions(w, r, opsUnlockOp, opsOwn)
	}
}

func (s *Server) opsUnlock(w http.ResponseWriter, r *http.Request) {
	if !s.opsLimit(w, r) {
		return
	}
	var req struct {
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, opsUnlockOp, opsOwn) {
		return
	}
	o := operatorFrom(r.Context())
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		if _, err := tx.Exec(r.Context(), `SELECT taskiem_ops_session_unlock($1)`, ops.HashToken(o.token)); err != nil {
			return err
		}
		return ops.AuditTx(r.Context(), tx, o.Actor(), "operator.sign_in.unlock", o.Email, map[string]any{"ip": clientIP(r)})
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// opsRecover takes an Owner who lost every passkey to the page that makes a
// new one, for one of their recovery codes.
func (s *Server) opsRecover(w http.ResponseWriter, r *http.Request) {
	if !s.passkeysOn(w) || !jsonOnly(w, r) || !s.opsLimit(w, r) {
		return
	}
	var req struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	ctx, ip := r.Context(), clientIP(r)
	tok, err := ops.Recover(ctx, s.Store.Pool, req.Email, req.Code, ip)
	if errors.Is(err, ops.ErrRecovery) {
		s.Logger.Warn("an operator recovery code was refused", "ip", ip)
		writeErr(w, http.StatusUnauthorized, "That email and code do not go together, or the code was used already.")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	base := strings.TrimRight(s.PublicURL, "/")
	s.mailStaff(ctx, []string{email}, "Taskiem staff: a recovery code was used",
		fmt.Sprintf("One of your recovery codes was used to make a new passkey, from %s.\n\nIf it was not you, sign in now, remove passkeys you do not know, make new codes and sign out everywhere: %s/ops/account\n", ip, base))
	if p, err := s.staffMember(ctx, email); err != nil {
		s.Logger.Error("cannot tell Owners a recovery code was used", "err", err)
	} else if p != nil {
		s.mailOwners(ctx, p.ID, "Taskiem staff: a recovery code was used",
			fmt.Sprintf("%s used a recovery code to make a new passkey. If they did not, turn them off now: %s/ops/staff\n", email, base))
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": tok})
}

// passkeyRef is how a page names a passkey: ids are up to a kilobyte.
func passkeyRef(id []byte) string {
	h := sha256.Sum256(id)
	return hex.EncodeToString(h[:16])
}

// opsAccountMine is the signed-in person's own passkeys and ways back in.
func (s *Server) opsAccountMine(w http.ResponseWriter, r *http.Request) {
	o := operatorFrom(r.Context())
	keys, err := ops.Passkeys(r.Context(), s.Store.Pool, o.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	left, made, err := ops.CodesLeft(r.Context(), s.Store.Pool, o.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	type passkey struct {
		ID string `json:"id"`
		ops.Passkey
	}
	out := make([]passkey, len(keys))
	for i, k := range keys {
		out[i] = passkey{passkeyRef(k.ID), k}
	}
	writeJSON(w, http.StatusOK, map[string]any{"passkeys": out, "codes_left": left, "codes_made_at": made})
}

type opsOwnReq struct {
	Name       string          `json:"name,omitempty"`
	Credential *credentialJSON `json:"credential,omitempty"`
	StepUp     *opsStepUp      `json:"step_up,omitempty"`
}

// opsPasskeyOptions proves a passkey they have, then answers what makes a
// new one: the challenge it gives is the only way to opsPasskeyAdd.
func (s *Server) opsPasskeyOptions(w http.ResponseWriter, r *http.Request) {
	if !s.passkeysOn(w) {
		return
	}
	var req opsOwnReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.account.passkey.add", opsOwn) {
		return
	}
	o := operatorFrom(r.Context())
	pk, err := s.opsCreation(r.Context(), o.ID, o.Email, o.Name, opsNewPasskey)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"publicKey": pk})
}

func (s *Server) opsPasskeyAdd(w http.ResponseWriter, r *http.Request) {
	if !s.passkeysOn(w) {
		return
	}
	var req opsOwnReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Credential == nil {
		s.fail(w, r, fmt.Errorf("%w: credential is required", errBadRequest))
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	cred, err := s.opsRegistered(ctx, *req.Credential, o.ID, opsNewPasskey)
	if err != nil {
		if passkeyRefused(err) { // not a 401: the session is good
			writeErr(w, http.StatusForbidden, "that passkey was not accepted; try again")
			return
		}
		s.fail(w, r, err)
		return
	}
	name := passkeyName(req.Name)
	err = s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		if _, err := tx.Exec(ctx, `SELECT taskiem_ops_passkey_add($1, $2, $3, $4, $5, $6, $7, $8)`,
			o.ID, cred.ID, cred.PublicKey, cred.Alg, int64(cred.SignCount), cred.AAGUID, cred.BackupEligible, name); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "operator.passkey.add", o.Email,
			map[string]any{"name": name, "credential": b64.EncodeToString(cred.ID), "synced": cred.BackupEligible, "ip": clientIP(r)})
	})
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "23505" {
		writeErr(w, http.StatusConflict, "this passkey is on an account already")
		return
	}
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	s.mailOwn(r, "a passkey was added", fmt.Sprintf("A passkey named %q can now sign in as you.", name))
	writeJSON(w, http.StatusCreated, map[string]any{"id": passkeyRef(cred.ID), "name": name})
}

func (s *Server) opsPasskeyRemove(w http.ResponseWriter, r *http.Request) {
	ref := chi.URLParam(r, "id")
	var req opsOwnReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.account.passkey.remove", ref) {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	keys, err := ops.Passkeys(ctx, s.Store.Pool, o.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	i := slices.IndexFunc(keys, func(k ops.Passkey) bool { return passkeyRef(k.ID) == ref })
	if i < 0 {
		writeErr(w, http.StatusNotFound, "no such passkey")
		return
	}
	var name string
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_passkey_remove($1, $2)`, o.ID, keys[i].ID).Scan(&name); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "operator.passkey.remove", o.Email,
			map[string]any{"name": name, "credential": b64.EncodeToString(keys[i].ID), "ip": clientIP(r)})
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	s.mailOwn(r, "a passkey was removed", fmt.Sprintf("The passkey named %q no longer signs in as you.", name))
	writeJSON(w, http.StatusOK, map[string]any{"id": ref})
}

// opsCodes gives an Owner new recovery codes, this once.
func (s *Server) opsCodes(w http.ResponseWriter, r *http.Request) {
	var req opsOwnReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.account.codes", opsOwn) {
		return
	}
	o := operatorFrom(r.Context())
	var codes []string
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) (err error) {
		codes, err = ops.MakeCodesTx(r.Context(), tx, o.ID, o.Email)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	s.mailOwn(r, "new recovery codes", "New recovery codes were made for your account. Any you had before no longer work.")
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, map[string]any{"codes": codes})
}

// opsSessionsEnd signs the person out of everywhere but here.
func (s *Server) opsSessionsEnd(w http.ResponseWriter, r *http.Request) {
	var req opsOwnReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.account.sessions.end", opsOwn) {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	var n int64
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_sessions_end($1, $2)`, o.ID, ops.HashToken(o.token)).Scan(&n); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "operator.sign_out.others", o.Email, map[string]any{"ended": n})
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ended": n})
}

// mailOwn tells someone what was done to their own account, so that they
// hear of it when it was not them.
func (s *Server) mailOwn(r *http.Request, subject, what string) {
	s.mailStaff(r.Context(), []string{operatorFrom(r.Context()).Email}, "Taskiem staff: "+subject,
		fmt.Sprintf("%s\n\nIt was done at %s, from %s. If it was not you, sign out everywhere and remove passkeys you do not know: %s/ops/account\n",
			what, time.Now().UTC().Format("15:04 UTC on 2 January"), clientIP(r), strings.TrimRight(s.PublicURL, "/")))
}
