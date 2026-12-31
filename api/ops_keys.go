package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/ops"
)

// A leaked API key (docs/operator-console.md#a-leaked-api-key): staff find
// whose it is from the key itself or its first characters, and turn it off
// at once. What was pasted is kept nowhere, logged nowhere and answered to
// nobody.

// keyShown is how many characters of a key are kept in the clear, to tell
// keys apart: the prefix and six more.
const keyShown = len(apiKeyPrefix) + 6

type opsKey struct {
	ID          uuid.UUID  `json:"id"`
	TenantID    uuid.UUID  `json:"tenant_id"`
	Business    string     `json:"business"`
	Name        string     `json:"name"`
	Prefix      string     `json:"prefix"`
	Permissions []string   `json:"permissions"`
	Environment *string    `json:"environment"`
	CreatedAt   time.Time  `json:"created_at"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
	RevokedAt   *time.Time `json:"revoked_at"`
}

const opsKeysSQL = `SELECT id, tenant_id, business, name, prefix, permissions, environment, created_at, last_used_at, expires_at, revoked_at FROM taskiem_ops_keys($1, $2, $3)`

// opsFindKey is POST /v1/ops/keys/find {key}: the key pasted whole is one;
// its first characters may be a few. A POST, so that no address has it.
func (s *Server) opsFindKey(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Key string `json:"key"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	key := strings.TrimSpace(req.Key)
	switch {
	case strings.HasPrefix(key, "tsk_eut_"):
		writeErr(w, http.StatusUnprocessableEntity, "This is a pass for one visitor of a business's own site. It stops working by itself within the hour.")
		return
	case strings.HasPrefix(key, "tsk_in_"):
		writeErr(w, http.StatusUnprocessableEntity, "This is the secret a business gave another program to send it orders. Only the business can change it: ask it to delete that connection and make a new one.")
		return
	case !strings.HasPrefix(key, apiKeyPrefix) || len(key) < keyShown || len(key) > 200:
		writeErr(w, http.StatusUnprocessableEntity, "Paste the key, or at least its first 14 characters. It starts with "+apiKeyPrefix)
		return
	}
	// Whole, or cut short: a whole key names one business, and one that
	// only begins like another's does not.
	var hash []byte
	var start *string
	if len(key) > keyShown {
		hash = hashToken(key)
	} else {
		start = &key
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	var out []opsKey
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) (err error) {
		if out, err = opsRows[opsKey](ctx, tx, opsKeysSQL, nil, hash, start); err != nil {
			return err
		}
		if len(out) == 0 && start == nil {
			// A key with some letters missing or lost: those that begin so.
			cut := key[:keyShown]
			if out, err = opsRows[opsKey](ctx, tx, opsKeysSQL, nil, nil, &cut); err != nil {
				return err
			}
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.key.find", "a key", map[string]any{"found": len(out)})
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"keys": out})
}

// opsRevokeKey is POST /v1/ops/keys/{id}/revoke {reason}: off from the next
// request on. The business's owners are told, and make a new one.
func (s *Server) opsRevokeKey(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "key")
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
	reason, ok := opsReason(w, req.Reason)
	if !ok || !s.checkOpsStepUp(w, r, req.StepUp, "ops.key.revoke", id.String()) {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	var key opsKey
	err := s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		got, err := opsRows[opsKey](ctx, tx, opsKeysSQL, id, nil, nil)
		if err != nil {
			return err
		}
		if len(got) == 0 {
			return errOpsNotFound
		}
		key = got[0]
		var did bool
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_key_revoke($1)`, id).Scan(&did); err != nil {
			return err
		}
		if !did {
			return refuse("this key is off already")
		}
		if err := widen(key.TenantID); err != nil {
			return err
		}
		if err := tenantAudit(r, tx, key.TenantID, o.Actor(), "api_key.revoke", id.String(), map[string]any{"reason": reason}); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.key.revoke", id.String(), map[string]any{"tenant": key.TenantID, "reason": reason})
	})
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	s.tellOwnersAt(ctx, key.TenantID, "Taskiem turned off one of your API keys",
		`The key "`+key.Name+`" (it starts with `+key.Prefix+`) no longer works. Why: `+reason+` If one of your programs uses it, make a new key in Settings and put it there. Look at what was done lately, in case someone else had the key.`+s.writeToSupport(), "/settings/keys")
	w.WriteHeader(http.StatusNoContent)
}
