package api

import (
	"context"
	"crypto/sha256"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/telemetry"
)

// Sign-ups (docs/operator-console.md#sign-ups): how many by each way in,
// and why one person's did not work, found by the whole of their number or
// email. Only a digest of either is kept, for 30 days.

// signupWho is the digest a sign-up is kept under: who is a number as
// whatsapp.Normalise gives it, or an email.
func signupWho(who string) []byte {
	if who == "" {
		return nil
	}
	h := sha256.Sum256([]byte("signup-try:" + strings.ToLower(strings.TrimSpace(who))))
	return h[:]
}

// signupTried keeps what came of a sign-up, for the staff who help someone
// it did not work for, and counts it. way is where it was: signup (the
// email form), phone (an account by a code to a phone), app, whatsapp,
// telegram, slack or agent. who is their number or email, or empty.
func (s *Server) signupTried(ctx context.Context, way, outcome, who string) {
	telemetry.Signups.WithLabelValues(way, outcome).Inc()
	// Kept although the person has gone.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if _, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_signup_tried($1, $2, $3)`, way, outcome, signupWho(who)); err != nil {
		s.Logger.Warn("sign-up: what came of it was not kept", "way", way, "outcome", outcome, "err", err)
	}
}

type opsSignupCount struct {
	Way     string `json:"way"`
	Outcome string `json:"outcome"`
	Week    int64  `json:"week"`
	Month   int64  `json:"month"`
}

// opsSignups serves GET /v1/ops/signups: how many by each way in.
func (s *Server) opsSignups(w http.ResponseWriter, r *http.Request) {
	var counts []opsSignupCount
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) (err error) {
		counts, err = opsRows[opsSignupCount](r.Context(), tx, `SELECT way, outcome, week, month FROM taskiem_ops_signups()`)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"signups": counts})
}

type opsSignupTry struct {
	Way     string    `json:"way"`
	Outcome string    `json:"outcome"`
	Tries   int       `json:"tries"`
	LastAt  time.Time `json:"last_at"`
}

// opsSignupCode is the sign-in code last sent to a number, never the code.
type opsSignupCode struct {
	Via         string     `json:"via"`
	At          time.Time  `json:"at"`
	ExpiresAt   time.Time  `json:"expires_at"`
	Sends       int        `json:"sends"`
	Failures    int        `json:"failures"`
	LockedUntil *time.Time `json:"locked_until"`
	Proven      bool       `json:"proven"`
	Went        *bool      `json:"went"`
}

// opsFindSignup serves POST /v1/ops/signups/find {who}: what came of one
// person's tries. It counts as looking for a person, and is recorded as
// one; a POST, so that what was typed is in no address.
func (s *Server) opsFindSignup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Who string `json:"who"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	who, number := strings.TrimSpace(req.Who), ""
	if !strings.Contains(who, "@") {
		_, number = opsTyped(who)
		who = number
	}
	if who == "" || len(who) > 254 || strings.ContainsRune(who, 0) {
		writeErr(w, http.StatusUnprocessableEntity, "type the whole phone number or email")
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	tries, codes, busy := []opsSignupTry{}, []opsSignupCode{}, false
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) (err error) {
		if busy, err = opsFindsBusyTx(ctx, tx, o); err != nil || busy {
			return err
		}
		if tries, err = opsRows[opsSignupTry](ctx, tx, `SELECT way, outcome, tries, last_at FROM taskiem_ops_signup_tries($1)`, signupWho(who)); err != nil {
			return err
		}
		if number != "" {
			if codes, err = opsRows[opsSignupCode](ctx, tx, `SELECT via, at, expires_at, sends, failures, locked_until, proven, went FROM taskiem_ops_signup_code($1)`, number); err != nil {
				return err
			}
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "account.find", "nobody", map[string]any{"signups": len(tries)})
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	if busy {
		writeErr(w, http.StatusTooManyRequests, opsFindsBusyWords)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tries": tries, "codes": codes})
}

// opsTerms is a document of Taskiem's someone was asked to agree to.
type opsTerms struct {
	Document   string     `json:"document"` // terms, privacy
	Version    string     `json:"version"`
	Channel    string     `json:"channel"`
	AskedAt    time.Time  `json:"asked_at"`
	AcceptedAt *time.Time `json:"accepted_at"`
	Current    bool       `json:"current"`
}

func (s *Server) opsTermsTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) ([]opsTerms, error) {
	return opsRows[opsTerms](ctx, tx, `SELECT document, version, channel, asked_at, accepted_at,
		version = CASE document WHEN 'terms' THEN $2 ELSE $3 END FROM taskiem_ops_terms($1)`, id, s.terms().Version, s.terms().PrivacyVersion)
}
