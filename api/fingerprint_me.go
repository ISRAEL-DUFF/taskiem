package api

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
)

// The fingerprint as its own way to confirm a payment (docs/spec/
// fingerprint-key.md, migration 00740): a key pair made in the phone's
// secure hardware (Android Keystore, the iPhone's Secure Enclave), usable
// only after the phone's fingerprint or face check. The phone keeps the
// private key; its public key is kept here, for that person and that phone
// (one key a phone; turning it on again replaces it). Paying with it is
// payments_fingerprint.go. The web has no fingerprint: it lists and
// removes the phones only.
//
// Turning it on takes a passkey and nothing else (the security audit of
// 11 December 2026, PAY-6). The key pays five times what the PIN pays, so
// nothing weaker than it may make one: not the PIN, not a code to the
// phone, not an authenticator code. Where the phone's secure hardware
// says what the key is (its attestation), that is kept beside the key
// (MOB-11); it is recorded, not yet required.

// Attestation formats a phone may send with its key.
const (
	attestAndroidKey = "android-key"     // Android Key Attestation: the key's certificate chain, DER, leaf first
	attestApple      = "apple-appattest" // App Attest: the attestation object
	attestMaxBytes   = 32 * 1024
)

// payKeyAttestation is what the phone's secure hardware says of the key.
type payKeyAttestation struct {
	Format string `json:"format"`
	// Statement, base64: for android-key the certificate chain (DER
	// certificates one after another, the key's own first); for
	// apple-appattest the attestation object.
	Statement string `json:"statement"`
}

// parse reads an attestation sent with the public key der. An Android
// chain must be of that very key: its first certificate carries it.
func (a *payKeyAttestation) parse(der []byte) (string, []byte, error) {
	if a == nil {
		return "", nil, nil
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(a.Statement))
	if err != nil || len(raw) == 0 || len(raw) > attestMaxBytes {
		return "", nil, errors.New("attestation.statement is base64, at most 32 KB")
	}
	switch a.Format {
	case attestAndroidKey:
		certs, err := x509.ParseCertificates(raw)
		if err != nil || len(certs) == 0 {
			return "", nil, errors.New("attestation.statement is the key's certificate chain")
		}
		leaf, err := x509.MarshalPKIXPublicKey(certs[0].PublicKey)
		if err != nil || !bytes.Equal(leaf, der) {
			return "", nil, errors.New("attestation.statement is not of this public key")
		}
	case attestApple:
	default:
		return "", nil, errors.New("attestation.format is android-key or apple-appattest")
	}
	return a.Format, raw, nil
}

// fingerprintDevice is one phone a person pays with by fingerprint.
type fingerprintDevice struct {
	ID         uuid.UUID  `json:"id"`
	DeviceID   uuid.UUID  `json:"device_id"`
	Name       string     `json:"name"`
	Platform   string     `json:"platform"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

// fingerprintPerson refuses what is not a person: a key, an end user, an
// agent, a run.
func fingerprintPerson(w http.ResponseWriter, p *Principal) bool {
	if p == nil || p.UserID == uuid.Nil || p.KeyID != uuid.Nil || p.EndUser != nil || p.Agent != nil || p.Run != uuid.Nil {
		writeErr(w, http.StatusForbidden, "a fingerprint belongs to a person, not an API key")
		return false
	}
	return true
}

// personRow reads one row of a function that answers only its own
// person (taskiem_person_only): the PIN's, the pay keys', the bindings'.
func (s *Server) personRow(ctx context.Context, user uuid.UUID, sql string, args []any, dest ...any) error {
	return db.InPersonTx(ctx, s.Store.Pool, user, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, sql, args...).Scan(dest...)
	})
}

func (s *Server) fingerprintDevices(r *http.Request, user uuid.UUID) ([]fingerprintDevice, error) {
	var out []fingerprintDevice
	err := db.InPersonTx(r.Context(), s.Store.Pool, user, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, device_id, device_name, platform, created_at, last_used_at FROM taskiem_pay_keys($1)`, user)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (fingerprintDevice, error) {
			var d fingerprintDevice
			err := row.Scan(&d.ID, &d.DeviceID, &d.Name, &d.Platform, &d.CreatedAt, &d.LastUsedAt)
			return d, err
		})
		return err
	})
	if out == nil {
		out = []fingerprintDevice{}
	}
	return out, err
}

// fingerprintProofs are the ways p may prove turning it on: "passkey",
// when they have one.
func (s *Server) fingerprintProofs(r *http.Request, p *Principal) ([]string, error) {
	var passkey bool
	if err := s.Store.Pool.QueryRow(r.Context(), `SELECT taskiem_auth_has_passkey($1)`, p.UserID).Scan(&passkey); err != nil {
		return nil, err
	}
	if passkey {
		return []string{"passkey"}, nil
	}
	return []string{}, nil
}

// getMeFingerprint is GET /v1/me/fingerprint: the person's phones that pay
// by fingerprint, its limits and what is left today, and the ways to prove
// turning it on.
func (s *Server) getMeFingerprint(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if !fingerprintPerson(w, p) {
		return
	}
	devices, err := s.fingerprintDevices(r, p.UserID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	ways, err := s.fingerprintProofs(r, p)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var today int64
	if err := s.Store.Pool.QueryRow(r.Context(), `SELECT taskiem_fingerprint_paid_today($1)`, p.UserID).Scan(&today); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"devices": devices, "one_kobo": int64(fpPayOneKobo), "day_kobo": int64(fpPayDayKobo),
		"left_today_kobo": max(int64(fpPayDayKobo)-today, 0), "proofs": ways})
}

// fingerprintProof checks what proves turning the fingerprint on: a fresh
// passkey assertion asked for account.reauth on fingerprint.add. It
// answers "passkey", or "" when it answered the request.
func (s *Server) fingerprintProof(w http.ResponseWriter, r *http.Request, proof *credentialJSON) string {
	ctx := r.Context()
	p := principalFrom(ctx)
	if s.refuseUnproved(w, r) {
		return ""
	}
	ways, err := s.fingerprintProofs(r, p)
	if err != nil {
		s.fail(w, r, err)
		return ""
	}
	refused := func(msg string) string {
		writeJSON(w, http.StatusForbidden, map[string]any{"code": "proof_needed", "reauth": ways, "error": msg})
		return ""
	}
	if len(ways) == 0 {
		return refused("Paying by fingerprint is turned on with your passkey. Add a passkey first, under Settings.")
	}
	if proof == nil {
		return refused("To turn on paying by fingerprint, confirm it is you with your passkey.")
	}
	if _, err := s.verifyPasskey(ctx, *proof, "step_up", &p.UserID, stepUpScope("account.reauth", "fingerprint.add")); err != nil {
		if passkeyRefused(err) {
			return refused("That passkey response is not valid; try again.")
		}
		s.fail(w, r, err)
		return ""
	}
	return "passkey"
}

// parsePayKey reads a phone's public key: base64 DER SubjectPublicKeyInfo
// of an ECDSA P-256 key, as the phone's secure hardware makes it.
func parsePayKey(s string) ([]byte, *ecdsa.PublicKey, error) {
	der, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil || len(der) < 64 || len(der) > 200 {
		return nil, nil, errors.New("public_key is a base64 P-256 public key")
	}
	k, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, nil, errors.New("public_key is a base64 P-256 public key")
	}
	ec, ok := k.(*ecdsa.PublicKey)
	if !ok || ec.Curve != elliptic.P256() {
		return nil, nil, errors.New("public_key is an ECDSA P-256 key")
	}
	return der, ec, nil
}

// putMeFingerprint is POST /v1/me/fingerprint {public_key, device: {id,
// name, platform}, passkey, attestation?}: this phone pays by
// fingerprint, replacing its earlier key. 403 proof_needed with the ways
// to prove (the passkey, for a person who has one) without it.
func (s *Server) putMeFingerprint(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if !fingerprintPerson(w, p) {
		return
	}
	var req struct {
		PublicKey   string             `json:"public_key"`
		Device      *deviceReq         `json:"device"`
		Passkey     *credentialJSON    `json:"passkey"`
		Attestation *payKeyAttestation `json:"attestation"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	der, _, err := parsePayKey(req.PublicKey)
	if err != nil {
		s.fail(w, r, fmt.Errorf("%w: %w", errBadRequest, err))
		return
	}
	d := req.Device
	if d == nil {
		s.fail(w, r, fmt.Errorf("%w: device is required", errBadRequest))
		return
	}
	d.Name = strings.TrimSpace(d.Name)
	switch {
	case d.ID == uuid.Nil:
		s.fail(w, r, fmt.Errorf("%w: device.id is required", errBadRequest))
		return
	case d.Platform != "android" && d.Platform != "ios":
		s.fail(w, r, fmt.Errorf("%w: device.platform is android or ios", errBadRequest))
		return
	case d.Name == "" || utf8.RuneCountInString(d.Name) > 80:
		s.fail(w, r, fmt.Errorf("%w: device.name is 1 to 80 characters", errBadRequest))
		return
	}
	format, statement, err := req.Attestation.parse(der)
	if err != nil {
		s.fail(w, r, fmt.Errorf("%w: %w", errBadRequest, err))
		return
	}
	via := s.fingerprintProof(w, r, req.Passkey)
	if via == "" {
		return
	}
	var id uuid.UUID
	var formatArg *string
	if format != "" {
		formatArg = &format
	}
	if err := db.InPersonTx(r.Context(), s.Store.Pool, p.UserID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT taskiem_pay_key_put($1, $2, $3, $4, $5, $6, $7)`, p.UserID, d.ID, d.Name, d.Platform, der, formatArg, statement).Scan(&id)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.auditEverywhere(r.Context(), p.UserID, "fingerprint.add", map[string]any{"key": id, "device": d.Name, "platform": d.Platform, "via": via,
		"attestation": format, "ip": clientIP(r)}); err != nil {
		s.fail(w, r, err)
		return
	}
	devices, err := s.fingerprintDevices(r, p.UserID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	for _, x := range devices {
		if x.ID == id {
			writeJSON(w, http.StatusCreated, map[string]any{"device": x})
			return
		}
	}
	s.fail(w, r, pgx.ErrNoRows)
}

// removeMeFingerprint is DELETE /v1/me/fingerprint/{id}: that phone no
// longer pays by fingerprint. No proof: removing only takes a way away.
func (s *Server) removeMeFingerprint(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if !fingerprintPerson(w, p) {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var name *string
	if err := db.InPersonTx(r.Context(), s.Store.Pool, p.UserID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT taskiem_pay_key_remove($1, $2)`, p.UserID, id).Scan(&name)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if name == nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	if err := s.auditEverywhere(r.Context(), p.UserID, "fingerprint.remove", map[string]any{"key": id, "device": *name, "ip": clientIP(r)}); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
