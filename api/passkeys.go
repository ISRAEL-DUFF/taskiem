package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/webauthn"
)

// Passkeys (spec 13.2): sign-in and step-up with WebAuthn. Who is held to
// them is passkey_rule.go: no one, unless the deployment's switch, the
// business's setting or the person's own says so; then a session that did
// not sign in with a passkey can only enrol one, and once they have one,
// their password no longer signs them in there.

// adminPerms are the permissions that make a member an administrator for
// the passkey rule.
var adminPerms = []string{PermMemberManage, PermRoleManage, PermSecretManage, PermPolicyManage, PermGitManage, PermConnectorManage, PermPIIReveal, PermPIIErase}

func isAdmin(perms map[string]bool) bool {
	for _, p := range adminPerms {
		if perms[p] {
			return true
		}
	}
	return false
}

// enrolOnly are the requests a password session held to the passkey rule
// may make.
var enrolOnly = map[string]bool{
	"GET /v1/me": true, "GET /v1/me/passkeys": true, "POST /v1/me/passkeys/options": true, "POST /v1/me/passkeys": true, "POST /v1/me/step-up/options": true, "POST /v1/auth/logout": true,
	// An unconfirmed email holds enrolment back (proveFactor).
	"POST /v1/me/email/verify": true, "POST /v1/me/email/verify/resend": true,
}

const challengeTTL = 5 * time.Minute

var b64 = base64.RawURLEncoding

// credentialJSON is PublicKeyCredential.toJSON() from the browser.
type credentialJSON struct {
	ID       string `json:"id"`
	RawID    string `json:"rawId"`
	Type     string `json:"type"`
	Response struct {
		ClientDataJSON    string   `json:"clientDataJSON"`
		AttestationObject string   `json:"attestationObject"`
		AuthenticatorData string   `json:"authenticatorData"`
		Signature         string   `json:"signature"`
		UserHandle        string   `json:"userHandle"`
		Transports        []string `json:"transports"`
	} `json:"response"`
}

func (c credentialJSON) decode() (id, clientData []byte, err error) {
	if c.Type != "public-key" {
		return nil, nil, fmt.Errorf("%w: not a public-key credential", errBadRequest)
	}
	if id, err = b64.DecodeString(c.RawID); err != nil || len(id) == 0 {
		return nil, nil, fmt.Errorf("%w: bad credential id", errBadRequest)
	}
	if clientData, err = b64.DecodeString(c.Response.ClientDataJSON); err != nil {
		return nil, nil, fmt.Errorf("%w: bad clientDataJSON", errBadRequest)
	}
	return id, clientData, nil
}

// challengeOf reads the challenge the browser signed, to look it up.
func challengeOf(clientData []byte) ([]byte, error) {
	var cd struct {
		Challenge string `json:"challenge"`
	}
	if err := json.Unmarshal(clientData, &cd); err != nil {
		return nil, fmt.Errorf("%w: bad clientDataJSON", errBadRequest)
	}
	ch, err := b64.DecodeString(cd.Challenge)
	if err != nil || len(ch) != 32 {
		return nil, fmt.Errorf("%w: bad challenge", errBadRequest)
	}
	return ch, nil
}

func (s *Server) passkeysOn(w http.ResponseWriter) bool {
	if s.WebAuthn.RPID == "" || len(s.WebAuthn.Origins) == 0 {
		writeErr(w, http.StatusNotImplemented, "passkeys are not configured on this deployment (TASKIEM_PUBLIC_URL)")
		return false
	}
	return true
}

// issueChallenge stores a single-use challenge for purpose and person. A
// step-up challenge also names its scope, the operation and target it is
// for (S35): its last 16 bytes are the scope's SHA-256 prefix, so what the
// authenticator signed says what it was for, and the row holds the scope
// the challenge can be taken for. Sign-in and registration have no scope.
func (s *Server) issueChallenge(ctx context.Context, purpose string, user *uuid.UUID, scope string) ([]byte, error) {
	ch := webauthn.NewChallenge()
	var sc *string
	if scope != "" {
		sum := sha256.Sum256([]byte(scope))
		copy(ch[16:], sum[:16])
		sc = &scope
	}
	_, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_auth_challenge_issue($1, $2, $3, $4::interval, $5)`, ch, purpose, user, challengeTTL.String(), sc)
	return ch, err
}

// takeChallenge consumes the challenge a response was made for. It works
// once, within five minutes, for the purpose, person and scope it was
// issued for.
func (s *Server) takeChallenge(ctx context.Context, clientData []byte, purpose string, user *uuid.UUID, scope string) ([]byte, error) {
	ch, err := challengeOf(clientData)
	if err != nil {
		return nil, err
	}
	var sc *string
	if scope != "" {
		if sum := sha256.Sum256([]byte(scope)); !bytes.Equal(ch[16:], sum[:16]) {
			return nil, errPasskey // asked for another operation
		}
		sc = &scope
	}
	var owner *uuid.UUID
	err = s.Store.Pool.QueryRow(ctx, `SELECT user_id FROM taskiem_auth_challenge_take($1, $2, $3)`, ch, purpose, sc).Scan(&owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errPasskey
	}
	if err != nil {
		return nil, err
	}
	if user != nil && (owner == nil || *owner != *user) {
		return nil, errPasskey
	}
	return ch, nil
}

var errPasskey = errors.New("that passkey response is not valid here; try again")

// --- sign-in ---

func (s *Server) passkeyLoginOptions(w http.ResponseWriter, r *http.Request) {
	if !s.passkeysOn(w) {
		return
	}
	// Issuing a challenge is cheap but stores a row: its own, looser limit.
	if !s.limiter("challenge:"+limitIP(r), time.Second, 30).Allow() {
		writeErr(w, http.StatusTooManyRequests, "too many requests")
		return
	}
	ch, err := s.issueChallenge(r.Context(), "login", nil, "")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// Discoverable credentials: the browser offers the person's passkeys
	// for this site, so no email is asked for or revealed.
	writeJSON(w, http.StatusOK, map[string]any{"publicKey": map[string]any{
		"challenge": b64.EncodeToString(ch), "rpId": s.WebAuthn.RPID, "userVerification": "required", "timeout": 60000}})
}

func (s *Server) passkeyLogin(w http.ResponseWriter, r *http.Request) {
	if !s.passkeysOn(w) || !jsonOnly(w, r) {
		return
	}
	if !s.loginAttempt(r.Context(), "login:"+limitIP(r)) {
		writeErr(w, http.StatusTooManyRequests, "too many login attempts")
		return
	}
	var req struct {
		Credential credentialJSON `json:"credential"`
		TenantID   uuid.UUID      `json:"tenant_id,omitempty"`
		Bearer     bool           `json:"bearer,omitempty"` // the token in the answer, no cookie (S35)
		Device     *deviceReq     `json:"device,omitempty"` // the phone app's (devices.go)
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	r, ok := askDevice(w, r, req.Device, req.Bearer)
	if !ok {
		return
	}
	user, err := s.verifyPasskey(r.Context(), req.Credential, "login", nil, "")
	if err != nil {
		s.passkeyFail(w, r, err)
		return
	}
	s.startSession(w, r, user, req.TenantID, "passkey", req.Bearer)
}

// verifyPasskey checks an assertion against the stored credential and
// records its use. With user set, the credential must be theirs; with
// scope set, the challenge must have been asked for it.
func (s *Server) verifyPasskey(ctx context.Context, c credentialJSON, purpose string, user *uuid.UUID, scope string) (uuid.UUID, error) {
	id, clientData, err := c.decode()
	if err != nil {
		return uuid.Nil, err
	}
	authData, err1 := b64.DecodeString(c.Response.AuthenticatorData)
	sig, err2 := b64.DecodeString(c.Response.Signature)
	if err1 != nil || err2 != nil {
		return uuid.Nil, fmt.Errorf("%w: bad assertion", errBadRequest)
	}
	ch, err := s.takeChallenge(ctx, clientData, purpose, user, scope)
	if err != nil {
		return uuid.Nil, err
	}
	var owner uuid.UUID
	var cred webauthn.Credential
	var count int64
	var status string
	err = s.Store.Pool.QueryRow(ctx, `SELECT user_id, public_key, alg, sign_count, status FROM taskiem_auth_find_passkey($1)`, id).
		Scan(&owner, &cred.PublicKey, &cred.Alg, &count, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, errPasskey
	}
	if err != nil {
		return uuid.Nil, err
	}
	if status != "active" || (user != nil && owner != *user) {
		return uuid.Nil, errPasskey
	}
	cred.ID, cred.SignCount = id, uint32(count) //nolint:gosec // stored from a uint32
	n, err := s.WebAuthn.VerifyAssertion(ch, cred, clientData, authData, sig)
	if err != nil {
		return uuid.Nil, err
	}
	var ok bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_passkey_used($1, $2, $3)`, id, count, int64(n)).Scan(&ok); err != nil {
		return uuid.Nil, err
	}
	if !ok {
		return uuid.Nil, webauthn.ErrCloned // another sign-in used this counter first
	}
	return owner, nil
}

func (s *Server) passkeyFail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, webauthn.ErrCloned):
		s.Logger.Warn("passkey counter did not advance", "ip", clientIP(r))
		writeErr(w, http.StatusUnauthorized, "this passkey may have been copied; sign in another way and remove it")
	case errors.Is(err, errPasskey), errors.Is(err, webauthn.ErrInvalid):
		writeErr(w, http.StatusUnauthorized, errPasskey.Error())
	default:
		s.fail(w, r, err)
	}
}

// --- registration ---

func (s *Server) passkeyRegisterOptions(w http.ResponseWriter, r *http.Request) {
	if !s.passkeysOn(w) {
		return
	}
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil {
		writeErr(w, http.StatusForbidden, "passkeys belong to people, not API keys")
		return
	}
	// The registration challenge is issued only with proof, so registering
	// needs it too.
	var proof factorProof
	if err := decodeOptional(r, &proof); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.proveFactor(w, r, proof, "passkey.add") {
		return
	}
	var email, name string
	var existing [][]byte
	err := s.tx(r, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `SELECT email, name FROM users WHERE id = $1`, p.UserID).Scan(&email, &name); err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `SELECT id FROM webauthn_credentials WHERE user_id = $1`, p.UserID)
		if err != nil {
			return err
		}
		existing, err = pgx.CollectRows(rows, pgx.RowTo[[]byte])
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	ch, err := s.issueChallenge(r.Context(), "register", &p.UserID, "")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	exclude := make([]any, len(existing))
	for i, id := range existing {
		exclude[i] = map[string]any{"type": "public-key", "id": b64.EncodeToString(id)}
	}
	params := make([]any, len(webauthn.Algorithms))
	for i, alg := range webauthn.Algorithms {
		params[i] = map[string]any{"type": "public-key", "alg": alg}
	}
	if name == "" {
		name = email
	}
	writeJSON(w, http.StatusOK, map[string]any{"publicKey": map[string]any{
		"challenge":              b64.EncodeToString(ch),
		"rp":                     map[string]any{"id": s.WebAuthn.RPID, "name": s.WebAuthn.RPName},
		"user":                   map[string]any{"id": b64.EncodeToString(p.UserID[:]), "name": email, "displayName": name},
		"pubKeyCredParams":       params,
		"authenticatorSelection": map[string]any{"residentKey": "required", "userVerification": "required"},
		"attestation":            "none",
		"excludeCredentials":     exclude,
		"timeout":                60000,
	}})
}

func (s *Server) passkeyRegister(w http.ResponseWriter, r *http.Request) {
	if !s.passkeysOn(w) {
		return
	}
	p := principalFrom(r.Context())
	var req struct {
		Name       string         `json:"name"`
		Credential credentialJSON `json:"credential"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	_, clientData, err := req.Credential.decode()
	if err != nil {
		s.fail(w, r, err)
		return
	}
	att, err := b64.DecodeString(req.Credential.Response.AttestationObject)
	if err != nil {
		s.fail(w, r, fmt.Errorf("%w: bad attestationObject", errBadRequest))
		return
	}
	ch, err := s.takeChallenge(r.Context(), clientData, "register", &p.UserID, "")
	if err != nil {
		s.passkeyFail(w, r, err)
		return
	}
	cred, err := s.WebAuthn.VerifyRegistration(ch, clientData, att)
	if err != nil {
		s.passkeyFail(w, r, err)
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = "Passkey"
	}
	if len(name) > 64 {
		name = name[:64]
	}
	first := s.firstWayDevice(r)
	err = s.tx(r, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `INSERT INTO webauthn_credentials (id, user_id, public_key, alg, sign_count, aaguid, backup_eligible, name)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, cred.ID, p.UserID, cred.PublicKey, cred.Alg, int64(cred.SignCount), cred.AAGUID, cred.BackupEligible, name); err != nil {
			var pgErr interface{ SQLState() string }
			if errors.As(err, &pgErr) && pgErr.SQLState() == "23505" {
				return fmt.Errorf("%w: this passkey is already registered", errConflict)
			}
			return err
		}
		return auditTx(r, tx, "passkey.add", p.UserID.String(), map[string]any{"name": name, "credential": b64.EncodeToString(cred.ID), "synced": cred.BackupEligible})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.proveFirstWay(r.Context(), r, p.UserID, first, "passkey")
	writeJSON(w, http.StatusCreated, map[string]any{"id": b64.EncodeToString(cred.ID), "name": name, "synced": cred.BackupEligible})
}

type passkeyInfo struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Synced     bool       `json:"synced"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

func (s *Server) listPasskeys(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var out []passkeyInfo
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, name, backup_eligible, created_at, last_used_at FROM webauthn_credentials WHERE user_id = $1 ORDER BY created_at`, p.UserID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id []byte
			var k passkeyInfo
			if err := rows.Scan(&id, &k.Name, &k.Synced, &k.CreatedAt, &k.LastUsedAt); err != nil {
				return err
			}
			k.ID = b64.EncodeToString(id)
			out = append(out, k)
		}
		return rows.Err()
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"passkeys": nonNil(out)})
}

func (s *Server) removePasskey(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := b64.DecodeString(chi.URLParam(r, "id"))
	if err != nil || p.UserID == uuid.Nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var proof factorProof
	if err := decodeOptional(r, &proof); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.proveFactor(w, r, proof, "passkey.remove/"+chi.URLParam(r, "id")) {
		return
	}
	err = s.tx(r, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `DELETE FROM webauthn_credentials WHERE id = $1 AND user_id = $2`, id, p.UserID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		// The last one gone: "Only sign in with my passkey" off, so no one
		// is locked out (passkey_rule.go).
		if err := passkeysGone(r.Context(), tx, p.UserID); err != nil {
			return err
		}
		return auditTx(r, tx, "passkey.remove", p.UserID.String(), map[string]any{"credential": chi.URLParam(r, "id")})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// passkeyWaiver is how long a business's own passkey rule lets in a
// member whose passkeys it may not remove (resetPasskeys).
const passkeyWaiver = 7 * 24 * time.Hour

// resetPasskeys helps a member who lost their passkeys. The caller needs
// the standing to grant all of the member's roles. Passkeys are the
// person's, in every tenant and on their own side, so a tenant removes
// only those of people who belong to it alone: no other business, no
// money space (their You wallet), no account by phone of their own
// (taskiem_auth_member_elsewhere). For anyone else it removes only its
// own hold (security audit AUTHZ-3): for seven days its "passkeys for
// administrators" rule lets them sign in to this business another way,
// their passkeys and their sessions untouched; they remove their own, or
// an operator resets them (taskiem passkeys reset).
//
// It is a factor change, so it asks a fresh proof of the caller's own
// (proveFactor, action passkey.reset/<user>; 403 reauth), and it is never
// for the caller's own id.
func (s *Server) resetPasskeys(w http.ResponseWriter, r *http.Request) {
	user, err := uuid.Parse(chi.URLParam(r, "user"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	p := principalFrom(r.Context())
	// A reset is a factor change: it is made by a person, for someone
	// else, with a fresh proof of the caller's own. One's own passkeys
	// are removed under Account, each behind its proof (removePasskey):
	// taken through here, a session alone would delete them all, and the
	// password would then enrol another's.
	if p.UserID == uuid.Nil || p.KeyID != uuid.Nil || p.Agent != nil {
		writeErr(w, http.StatusForbidden, "a member's passkeys are reset by a person who confirms it is them, not with an API key")
		return
	}
	if user == p.UserID {
		writeErr(w, http.StatusForbidden, "these are your own passkeys: remove them under Account, or ask another owner to reset them")
		return
	}
	var proof factorProof
	if err := decodeOptional(r, &proof); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.proveFactor(w, r, proof, "passkey.reset/"+user.String()) {
		return
	}
	var lifted *time.Time
	err = s.tx(r, func(tx pgx.Tx) error {
		lifted = nil
		rows, err := tx.Query(r.Context(), `SELECT role FROM memberships WHERE user_id = $1`, user)
		if err != nil {
			return err
		}
		roles, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		if len(roles) == 0 {
			return pgx.ErrNoRows
		}
		if err := canGrant(r.Context(), tx, p, roles); err != nil {
			return err
		}
		var elsewhere bool
		if err := s.Store.Pool.QueryRow(r.Context(), `SELECT taskiem_auth_member_elsewhere($1, $2)`, user, p.TenantID).Scan(&elsewhere); err != nil {
			return err
		}
		if elsewhere {
			until := time.Now().Add(passkeyWaiver)
			if _, err := tx.Exec(r.Context(), `INSERT INTO passkey_hold_waivers (tenant_id, user_id, until, granted_by) VALUES ($1, $2, $3, $4)
				ON CONFLICT (tenant_id, user_id) DO UPDATE SET until = EXCLUDED.until, granted_by = EXCLUDED.granted_by, created_at = now()`,
				p.TenantID, user, until, p.Actor()); err != nil {
				return err
			}
			lifted = &until
			return auditTx(r, tx, "passkey.hold.lift", user.String(), map[string]any{"until": until.UTC(), "reason": "belongs elsewhere"})
		}
		tag, err := tx.Exec(r.Context(), `DELETE FROM webauthn_credentials WHERE user_id = $1`, user)
		if err != nil {
			return err
		}
		if err := passkeysGone(r.Context(), tx, user); err != nil {
			return err
		}
		// Every session, their own side's included (no business scope
		// reaches it).
		if _, err := tx.Exec(r.Context(), `SELECT taskiem_auth_revoke_sessions($1, NULL)`, user); err != nil {
			return err
		}
		// And every API key they made, which acts as them: all are in
		// this business, the only one they belong to.
		if err := endKeysTx(r.Context(), tx, user, []uuid.UUID{p.TenantID}, "passkey_reset", clientIP(r)); err != nil {
			return err
		}
		return auditTx(r, tx, "passkey.reset", user.String(), map[string]any{"removed": tag.RowsAffected()})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if lifted != nil {
		writeJSON(w, http.StatusOK, map[string]any{"passkeys_removed": false, "hold_lifted_until": lifted.UTC(),
			"status": "This person also uses Taskiem outside this business (another business, or their own side), so their passkeys are theirs to remove, not this business's. For 7 days this business's passkey rule lets them sign in another way. They can remove their own passkeys, or a Taskiem operator can reset them."})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- step-up ---

// stepUpOps are the operations a step-up challenge is asked for, each with
// its target (S35):
//
//	approval.decide       <run>/<step>/<approved|rejected>
//	account.reauth        passkey.add, passkey.remove/<id>, totp.setup,
//	                      password.change, whatsapp.link, whatsapp.pin
//	workflow.publish      <workflow>/<version>/<digest>, for one that pays
//	                      or sends a key to an outside service
//	connector.no_money    <tenant id>/<connector>/<digest>/<mark|unmark>
//	key.rotate, key.byok.enable, key.byok.credentials, key.byok.disable
//	                      <tenant id>
//	receive_money.account, receive_money.sweep
//	                      <tenant id>/<bank code>/<account number>
//	receive_money.withdraw
//	                      <tenant id>
//
// An assertion for one operation and target passes no other.
var stepUpOps = map[string]bool{
	"approval.decide": true, "account.reauth": true,
	keyOpRotate: true, keyOpEnable: true, keyOpCredentials: true, keyOpDisable: true,
	riderOpBank:  true,
	"pii.erase":  true,
	payOpConfirm: true, payOpApprove: true, payOpBatch: true, staffOpAccount: true,
	payrollOpReveal:     true,
	payoutAccountStepUp: true, sweepStepUp: true, withdrawStepUp: true,
	stepUpOpPublish: true,
	runOpResolve:    true,
	stepUpOpNoMoney: true,
}

// stepUpScope is what a step-up challenge is bound to.
func stepUpScope(op, target string) string { return op + " " + target }

// approvalScope binds a step-up to one decision on one approval.
func approvalScope(run uuid.UUID, step, decision string) string {
	return stepUpScope("approval.decide", run.String()+"/"+step+"/"+decision)
}

func validTarget(t string) bool {
	if t == "" || len(t) > 200 {
		return false
	}
	for _, c := range t {
		if c <= ' ' || c == 0x7f {
			return false
		}
	}
	return true
}

// stepUpOptions issues a passkey challenge for one operation on one target:
// {"operation", "target"}.
func (s *Server) stepUpOptions(w http.ResponseWriter, r *http.Request) {
	if !s.passkeysOn(w) {
		return
	}
	p := principalFrom(r.Context())
	var req struct {
		Operation string `json:"operation"`
		Target    string `json:"target"`
	}
	if err := decodeOptional(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if !stepUpOps[req.Operation] || !validTarget(req.Target) {
		s.fail(w, r, fmt.Errorf("%w: name the operation and its target this passkey confirms (operation, target)", errBadRequest))
		return
	}
	var ids [][]byte
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id FROM webauthn_credentials WHERE user_id = $1`, p.UserID)
		if err != nil {
			return err
		}
		ids, err = pgx.CollectRows(rows, pgx.RowTo[[]byte])
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if len(ids) == 0 {
		s.fail(w, r, fmt.Errorf("%w: you have no passkey; add one under Account", errBadRequest))
		return
	}
	ch, err := s.issueChallenge(r.Context(), "step_up", &p.UserID, stepUpScope(req.Operation, req.Target))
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

// --- proof before changing factors ---

// factorProof is what a member gives, besides their session, to add or
// remove a passkey or authenticator: otherwise whoever steals a session
// could enrol their own and pass step-up as the member.
type factorProof struct {
	Password string          `json:"password,omitempty"`
	TOTP     string          `json:"totp,omitempty"`
	Passkey  *credentialJSON `json:"passkey,omitempty"` // for a challenge from POST /v1/me/step-up/options
}

type factorSet struct {
	Passkey  bool `json:"passkey"`
	TOTP     bool `json:"totp"`
	Password bool `json:"password"`
	// EmailVerified: the person proved they read their email. Until then
	// a password may be one someone else chose (POST /v1/members).
	EmailVerified bool `json:"-"`
	// TOTPElsewhere: no authenticator in this tenant, but one in another
	// business of theirs. They are not a person with no factor: a sign-in
	// moments ago proves nothing for them (proveFactor).
	TOTPElsewhere bool `json:"-"`
}

// factorsOf is what a member can prove themselves with in a tenant.
// Passkeys are the person's, in every tenant; an authenticator is per
// tenant, and one in another business of theirs is told apart
// (TOTPElsewhere): it cannot be given here, yet the person has a factor.
func (s *Server) factorsOf(ctx context.Context, tenant, user uuid.UUID) (factorSet, string, error) {
	var f factorSet
	var hash *string
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_has_passkey($1)`, user).Scan(&f.Passkey); err != nil {
		return f, "", err
	}
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		f.TOTP = s.totpEnrolled(ctx, tx, user)
		// The person's own row in a money space too, which has no members
		// (money_space.go).
		if _, err := tx.Exec(ctx, `SELECT set_config('app.person_scope', $1, true)`, user.String()); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT password_hash, email_verified_at IS NOT NULL FROM users WHERE id = $1`, user).Scan(&hash, &f.EmailVerified)
	})
	if err != nil {
		return f, "", err
	}
	if !f.TOTP {
		if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_has_totp_anywhere($1)`, user).Scan(&f.TOTPElsewhere); err != nil {
			return f, "", err
		}
	}
	if hash == nil {
		return f, "", nil
	}
	f.Password = true
	return f, *hash, nil
}

// totpElsewhereOut is the 403 for a person whose only factor is an
// authenticator app in another business of theirs: what they ask is done
// from that business, with its code. A sign-in moments ago is not taken
// instead, or whoever holds their number would start a workspace and add
// a passkey of their own from it. The authenticator counts for 180 days
// after the person leaves its business too (01613), or the same holder
// would take them out of it first.
func totpElsewhereOut(w http.ResponseWriter) {
	writeJSON(w, http.StatusForbidden, map[string]any{
		"error":          "you have an authenticator app in another of your businesses, or had one in a business you left less than 180 days ago: switch to that business and do this there, with a code from the app",
		"reauth":         []string{"totp"},
		"totp_elsewhere": true})
}

// proveFactor checks the proof and answers the request when it falls
// short. A member with a passkey or authenticator proves themselves with a
// fresh assertion or code; one with neither, with their password once
// their email is confirmed (where email can be sent); one with none of these proves by a sign-in of their own moments ago (never one by single sign-on, which is a business's word). A
// passkey assertion must be for a challenge asked for "account.reauth"
// and action (passkey.add, totp.setup, ...). "None of these" counts every
// business of theirs: someone whose authenticator is in another business
// is sent there (403 reauth totp, totp_elsewhere).
//
// A session made by a code to the person's phone or chat on a device with
// no second proof, of someone who could give one, changes no factor at all
// (401 second_proof_required, refuseUnproved): the code proves only that
// someone holds the number today (docs/spec/taskiem-for-everyone.md §5.4).
func (s *Server) proveFactor(w http.ResponseWriter, r *http.Request, proof factorProof, action string) bool {
	ctx := r.Context()
	p := principalFrom(ctx)
	if s.refuseUnproved(w, r) {
		return false
	}
	f, hash, err := s.factorsOf(ctx, p.TenantID, p.UserID)
	if err != nil {
		s.fail(w, r, err)
		return false
	}
	need := func(msg string, methods ...string) bool {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": msg, "reauth": methods})
		return false
	}
	switch {
	case f.Passkey || f.TOTP:
		var methods []string
		if f.Passkey {
			methods = append(methods, "passkey")
		}
		if f.TOTP {
			methods = append(methods, "totp")
		}
		switch {
		case proof.Passkey != nil && f.Passkey:
			if _, err := s.verifyPasskey(ctx, *proof.Passkey, "step_up", &p.UserID, stepUpScope("account.reauth", action)); err != nil {
				if passkeyRefused(err) {
					return need("that passkey response is not valid; try again", methods...)
				}
				s.fail(w, r, err)
				return false
			}
			return true
		case proof.TOTP != "" && f.TOTP:
			ok, err := s.verifyTOTP(ctx, p.TenantID, p.UserID, proof.TOTP)
			if err != nil || !ok {
				s.totpRefused(w, r, err, map[string]any{"error": "that authenticator code is not right, or was already used", "reauth": methods})
				return false
			}
			return true
		}
		return need("confirm it is you with your passkey or authenticator code first", methods...)
	case f.Password:
		// A password on an email no one has confirmed may have been chosen
		// by whoever added the person (POST /v1/members), so it proves
		// nothing yet: the person confirms their email first. Deployments
		// that cannot send email cannot confirm one (needVerified).
		if !f.EmailVerified && s.mailOn() {
			return need("confirm your email first, with the link we sent you (or ask for a new one), then try again", "verify_email")
		}
		if !s.loginAttempt(r.Context(), "reauth:"+p.UserID.String()) {
			writeErr(w, http.StatusTooManyRequests, "too many attempts")
			return false
		}
		if proof.Password == "" || !checkPassword(hash, proof.Password) {
			return need("enter your password to confirm it is you", "password")
		}
	case f.TOTPElsewhere:
		// Their authenticator is in another business of theirs. It is
		// asked for there; a sign-in moments ago (which a code to their
		// number gives) is not taken in its place.
		totpElsewhereOut(w)
		return false
	default:
		// No factor of their own (signed up through SSO): the proof is a
		// sign-in moments ago, so a session someone took cannot enrol a
		// passkey that outlives it (Atlas part D findings). A sign-in by
		// single sign-on is the business's word, not the person's: it adds
		// or changes no factor of the account, which opens every business
		// of theirs and their own side (security audit AUTH-10).
		if p.AuthMethod == "sso" {
			return need("you signed in with your organisation's single sign-on, which cannot add or change how you sign in: sign in yourself first (with a code to your phone, or a password you chose from a link to your email)", "sign_in")
		}
		if time.Since(p.SignedInAt) > recentSignIn {
			return need("sign in again to confirm it is you, then try again", "sign_in")
		}
	}
	return true
}

// recentSignIn is how lately a person with no factor of their own must
// have signed in to change their sign-in factors.
const recentSignIn = 10 * time.Minute

// passkeyRefused reports whether err refuses the assertion (rather than
// failing to check it).
func passkeyRefused(err error) bool {
	return errors.Is(err, errPasskey) || errors.Is(err, webauthn.ErrInvalid) || errors.Is(err, webauthn.ErrCloned)
}

// stepUpProof is a second factor given with a request that needs step-up:
// a passkey assertion for a challenge asked for this operation and target
// (POST /v1/me/step-up/options), or a current authenticator code.
type stepUpProof struct {
	TOTP    string          `json:"totp,omitempty"`
	Passkey *credentialJSON `json:"passkey,omitempty"`
}

// checkStepUp verifies a step-up proof for scope. It returns the method
// that passed ("passkey", "totp"), or "" when none was given. On a proof
// that does not pass it answers 403 (429 when codes are locked out) and
// returns false.
func (s *Server) checkStepUp(w http.ResponseWriter, r *http.Request, proof stepUpProof, scope string) (string, bool) {
	p := principalFrom(r.Context())
	switch {
	case proof.Passkey != nil:
		if _, err := s.verifyPasskey(r.Context(), *proof.Passkey, "step_up", &p.UserID, scope); err != nil {
			if passkeyRefused(err) {
				writeJSON(w, http.StatusForbidden, map[string]any{"error": "that passkey response is not valid for this; try again", "step_up": "passkey"})
				return "", false
			}
			s.fail(w, r, err)
			return "", false
		}
		return "passkey", true
	case proof.TOTP != "":
		ok, err := s.verifyTOTP(r.Context(), p.TenantID, p.UserID, proof.TOTP)
		if err != nil || !ok {
			s.totpRefused(w, r, err, map[string]any{"error": "that authenticator code is not right, or was already used", "step_up": "totp"})
			return "", false
		}
		return "totp", true
	}
	return "", true
}

// decodeOptional reads a JSON body that may be absent.
func decodeOptional(r *http.Request, v any) error {
	if err := decodeBody(r, v); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

// --- sessions shared by password, passkey and SSO sign-in ---

var (
	errNoMembership = errors.New("no active membership")
	errNotMember    = errors.New("not a member of that tenant")
	errSSORequired  = errors.New("this organisation signs in with single sign-on")
)

type session struct {
	token   string
	tenant  uuid.UUID
	tenants []uuid.UUID
}

// createSession signs user in to tenant (or their first), by method.
func (s *Server) createSession(r *http.Request, user, want uuid.UUID, method string) (session, error) {
	ctx := r.Context()
	var tenants []uuid.UUID
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_tenant_scope($1, false)`, user).Scan(&tenants); err != nil || len(tenants) == 0 {
		return session{}, errNoMembership
	}
	tenant := tenants[0]
	if want != uuid.Nil {
		if !slices.Contains(tenants, want) {
			return session{}, errNotMember
		}
		tenant = want
	}
	if method != "sso" {
		var enforced bool
		if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_sso_enforced($1, $2)`, user, tenant).Scan(&enforced); err != nil {
			return session{}, err
		}
		if enforced {
			return session{}, errSSORequired
		}
	}
	tok := newToken()
	if d := deviceOf(ctx); d != nil {
		if err := s.endPhone(ctx, user, d.ID); err != nil {
			return session{}, err
		}
	}
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := insertSession(ctx, tx, r, tok, user, tenant, method); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', $2, 'auth.login', $3, jsonb_build_object('ip', $4::text, 'method', $5::text))`,
			tenant, user.String(), user.String(), clientIP(r), method)
		return err
	})
	return session{token: tok, tenant: tenant, tenants: tenants}, err
}

// setSessionCookie sets the session. SameSite=Lax, not Strict: after
// single sign-on the browser arrives through a redirect chain that began at
// the identity provider, on which a Strict cookie is not sent. Cross-site
// POSTs still carry no cookie, and every mutation needs the CSRF header.
func (s *Server) setSessionCookie(w http.ResponseWriter, tok string) {
	//nolint:gosec // Secure is configuration: off only for plain-HTTP local development.
	http.SetCookie(w, &http.Cookie{Name: s.sessionCookie(), Value: tok, Path: "/", HttpOnly: true, Secure: s.SecureCookies,
		SameSite: http.SameSiteLaxMode, MaxAge: int(sessionTTL.Seconds())})
}

// deliverSession hands a new session to the client (S35): as an HttpOnly
// cookie, which the page's scripts cannot read, or, to a client that asked
// for a bearer token (API, CLI), as "token" in the answer and no cookie.
// Never both.
func (s *Server) deliverSession(w http.ResponseWriter, bearer bool, tok string, out map[string]any) {
	if bearer {
		out["token"] = tok
		return
	}
	s.setSessionCookie(w, tok)
}

// startSession signs user in and answers with the session as JSON.
func (s *Server) startSession(w http.ResponseWriter, r *http.Request, user, want uuid.UUID, method string, bearer bool) {
	sess, err := s.createSession(r, user, want, method)
	switch {
	case errors.Is(err, errSSORequired):
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": err.Error(), "sso_required": true})
		return
	case errors.Is(err, errNoMembership) && method != "sso":
		// No membership anywhere: the person's own side
		// (docs/spec/taskiem-for-everyone.md §5.2), where their invitations
		// wait too.
		out := map[string]any{}
		if perr := s.startPersonalSession(w, r, user, method, bearer, out); errors.Is(perr, errPhoneBusy) {
			writeErr(w, http.StatusConflict, perr.Error())
			return
		} else if errors.Is(perr, errAccountOff) {
			writeErr(w, http.StatusUnauthorized, err.Error())
			return
		} else if perr != nil {
			s.fail(w, r, perr)
			return
		}
		if method == "passkey" {
			s.provedByPasskey(w, r, user, bearer)
		}
		writeJSON(w, http.StatusOK, out)
		return
	case errors.Is(err, errNoMembership), errors.Is(err, errNotMember):
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	case errors.Is(err, errPhoneBusy):
		writeErr(w, http.StatusConflict, err.Error())
		return
	case err != nil:
		s.fail(w, r, err)
		return
	}
	if method == "passkey" {
		s.provedByPasskey(w, r, user, bearer)
	}
	out := map[string]any{"tenant_id": sess.tenant, "tenants": sess.tenants, "user_id": user, "personal": false}
	s.deliverSession(w, bearer, sess.token, out)
	writeJSON(w, http.StatusOK, out)
}

// provedByPasskey records a passkey sign-in as the device's second proof
// (docs/spec/taskiem-for-everyone.md §5.4). A failure to record it costs the
// person a proof later, not this sign-in.
func (s *Server) provedByPasskey(w http.ResponseWriter, r *http.Request, user uuid.UUID, bearer bool) {
	key := s.signinDeviceKey(w, r, bearer)
	if key == nil {
		return
	}
	if _, err := s.Store.Pool.Exec(r.Context(), `SELECT taskiem_auth_device_prove($1, $2, 'passkey')`, user, key); err != nil {
		s.Logger.Warn("a passkey sign-in not recorded as a second proof", "err", err)
	}
}

// ResetPasskeys removes every passkey of the person with email and ends
// their sessions, for an operator recovering the last owner of a tenant
// (taskiem passkeys reset). It is audited in each of their tenants.
func ResetPasskeys(ctx context.Context, pool *pgxpool.Pool, email, operator string) (int64, error) {
	var user uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT user_id FROM taskiem_auth_find_user($1)`, email).Scan(&user); err != nil {
		return 0, fmt.Errorf("no user %s: %w", email, err)
	}
	var tenants []uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT taskiem_auth_tenant_scope($1, false)`, user).Scan(&tenants); err != nil || len(tenants) == 0 {
		return 0, fmt.Errorf("%s belongs to no active tenant", email)
	}
	var removed int64
	err := db.InTenantTx(ctx, pool, tenants, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `DELETE FROM webauthn_credentials WHERE user_id = $1`, user)
		if err != nil {
			return err
		}
		removed = tag.RowsAffected()
		if err := passkeysGone(ctx, tx, user); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT taskiem_auth_revoke_sessions($1, NULL)`, user); err != nil {
			return err
		}
		for _, t := range tenants {
			if _, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', $2, 'passkey.reset', $3, jsonb_build_object('removed', $4::bigint, 'via', 'cli'))`,
				t, operator, user.String(), removed); err != nil {
				return err
			}
		}
		return nil
	})
	return removed, err
}
