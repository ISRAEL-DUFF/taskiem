package api

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/db"
)

// Device sessions: staying signed in on a phone (docs/spec/mobile-app.md
// §5.2, S2, migration 00424). The phone app signs in with `bearer: true` and
// a `device` naming the phone; its session lasts 30 days without use,
// renewed by use (taskiem_auth_session_touch, at most once an hour) up to
// 180 days from signing in. Signing in again on the same phone ends its
// earlier session. The phones are listed under Your phones
// (GET /v1/me/devices) and signed out from there (DELETE /v1/me/devices/{id}).
// Everything that ends a person's sessions ends these too.

// deviceTTL is how long a device session lasts without use.
const deviceTTL = 30 * 24 * time.Hour

// deviceReq is the phone a sign-in is on, as the app describes it.
type deviceReq struct {
	// ID is the app's install, a random UUID it keeps; a new install is a
	// new phone.
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Platform string    `json:"platform"`
}

type deviceKey struct{}

// askDevice checks a sign-in's device, if it names one, and carries it to
// createSession with the request. A device session is only ever a bearer
// token: a page's cookie session cannot be made to last 180 days. On a bad
// device it answers 400 and reports false.
func askDevice(w http.ResponseWriter, r *http.Request, d *deviceReq, bearer bool) (*http.Request, bool) {
	if d == nil {
		return r, true
	}
	d.Name = strings.TrimSpace(d.Name)
	switch {
	case !bearer:
		writeErr(w, http.StatusBadRequest, "a device session is a bearer token: send bearer: true")
		return r, false
	case d.ID == uuid.Nil:
		writeErr(w, http.StatusBadRequest, "device.id is required")
		return r, false
	case d.Platform != "android" && d.Platform != "ios":
		writeErr(w, http.StatusBadRequest, "device.platform is android or ios")
		return r, false
	case d.Name == "" || utf8.RuneCountInString(d.Name) > 80:
		writeErr(w, http.StatusBadRequest, "device.name is 1 to 80 characters")
		return r, false
	}
	return r.WithContext(context.WithValue(r.Context(), deviceKey{}, d)), true
}

func deviceOf(ctx context.Context) *deviceReq {
	d, _ := ctx.Value(deviceKey{}).(*deviceReq)
	return d
}

// endPhone ends a person's live sessions on one phone, in every business
// they belong to: signing in again on a phone replaces its session wherever
// the earlier one was (a copied token does not outlive a fresh sign-in).
func (s *Server) endPhone(ctx context.Context, user, device uuid.UUID) error {
	// Their own side's session on it too, which no business's scope reaches
	// (taskiem_auth_device_end, 00448).
	_, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_auth_device_end($1, $2)`, user, device)
	return err
}

// errPhoneBusy is two sign-ins on one phone at once: the second loses
// (sessions_one_per_phone) and is asked to try again.
var errPhoneBusy = errors.New("this phone is already signing in: try again")

// insertSession stores a new session in tx: a device session when the
// request carries a device (askDevice), its earlier sessions ended first by
// createSession (endPhone).
func insertSession(ctx context.Context, tx pgx.Tx, r *http.Request, tok string, user, tenant uuid.UUID, method string) error {
	d := deviceOf(ctx)
	if d == nil {
		_, err := tx.Exec(ctx, `INSERT INTO sessions (token_hash, user_id, tenant_id, expires_at, ip, auth_method) VALUES ($1, $2, $3, now() + $4::interval, $5, $6)`,
			hashToken(tok), user, tenant, sessionTTL.String(), clientIP(r), method)
		return err
	}
	_, err := tx.Exec(ctx, `INSERT INTO sessions (token_hash, user_id, tenant_id, expires_at, ip, auth_method, device_id, device_name, device_platform, last_used_at, app_version)
		VALUES ($1, $2, $3, now() + $4::interval, $5, $6, $7, $8, $9, now(), $10)`,
		hashToken(tok), user, tenant, deviceTTL.String(), clientIP(r), method, d.ID, d.Name, d.Platform, appVersionOf(r))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.SQLState() == "23505" {
		return errPhoneBusy
	}
	return err
}

// appVersionHeader is what the phone app says it is ("1.0.0", or "1.0.0+a1b2"
// for a test build), kept with the session's use for App versions in the
// console (ops_app_versions.go).
const appVersionHeader = "X-Taskiem-App"

// appVersionOf is the version a request's app said, or nil.
func appVersionOf(r *http.Request) *string {
	v, _, _ := strings.Cut(r.Header.Get(appVersionHeader), "+")
	if !appVersionLike.MatchString(v) {
		return nil
	}
	return &v
}

var appVersionLike = regexp.MustCompile(`^[0-9]{1,4}\.[0-9]{1,4}\.[0-9]{1,4}$`)

// touchSession writes down that a session found by its token is in use, and
// renews a phone's. Of a person warned that their account will be deleted,
// the next use is written at once (taskiem_ops_data_request_warned).
func (s *Server) touchSession(ctx context.Context, tok string, lastUsed *time.Time, r *http.Request) {
	if lastUsed != nil && time.Since(*lastUsed) < time.Hour {
		return
	}
	if _, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_auth_session_touch($1, $2)`, hashToken(tok), appVersionOf(r)); err != nil {
		s.Logger.Warn("a session's use not written down", "err", err)
	}
}

// phone is one of a person's phones, as Your phones lists it.
type phone struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	Platform   string    `json:"platform"`
	SignedInAt time.Time `json:"signed_in_at"`
	LastUsedAt time.Time `json:"last_used_at"`
	// This is the phone asking.
	This bool `json:"this,omitempty"`
}

// listDevices is GET /v1/me/devices: the person's signed-in phones, in
// every business they belong to, the most recently used first.
func (s *Server) listDevices(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil {
		writeErr(w, http.StatusForbidden, "only a person has phones")
		return
	}
	ctx := r.Context()
	this := uuid.Nil
	if tok := sessionToken(r); tok != "" {
		_ = s.inPersonsTenants(ctx, p.UserID, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT device_id FROM sessions WHERE token_hash = $1 AND device_id IS NOT NULL`, hashToken(tok)).Scan(&this)
		})
	}
	out := []phone{}
	err := s.inPersonsTenants(ctx, p.UserID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT DISTINCT ON (device_id) device_id, device_name, device_platform, created_at, coalesce(last_used_at, created_at)
			  FROM sessions
			 WHERE user_id = $1 AND device_id IS NOT NULL AND revoked_at IS NULL AND expires_at > now()
			 ORDER BY device_id, coalesce(last_used_at, created_at) DESC`, p.UserID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var ph phone
			if err := rows.Scan(&ph.ID, &ph.Name, &ph.Platform, &ph.SignedInAt, &ph.LastUsedAt); err != nil {
				return err
			}
			ph.This = ph.ID == this
			// Listed by a stand-in, never the app's own id: that id is
			// chosen by the app and is not a secret, and a person who learnt
			// it could present it when signing in (taskiem-for-everyone
			// §5.4). Removing a phone takes the stand-in.
			ph.ID = deviceListID(p.UserID, ph.ID)
			out = append(out, ph)
		}
		return rows.Err()
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	slices.SortFunc(out, func(a, b phone) int { return b.LastUsedAt.Compare(a.LastUsedAt) })
	writeJSON(w, http.StatusOK, map[string]any{"devices": out})
}

// removeDevice is DELETE /v1/me/devices/{id}: that phone is signed out,
// in every business, and told so on its next request. Audited.
func (s *Server) removeDevice(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil {
		writeErr(w, http.StatusForbidden, "only a person has phones")
		return
	}
	listed, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "no such phone")
		return
	}
	ctx := r.Context()
	id := uuid.Nil
	if err := s.inPersonsTenants(ctx, p.UserID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT DISTINCT device_id FROM sessions WHERE user_id = $1 AND device_id IS NOT NULL`, p.UserID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var d uuid.UUID
			if err := rows.Scan(&d); err != nil {
				return err
			}
			if deviceListID(p.UserID, d) == listed {
				id = d
			}
		}
		return rows.Err()
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if id == uuid.Nil {
		writeErr(w, http.StatusNotFound, "no such phone")
		return
	}
	var ended int64
	err = s.inPersonsTenants(ctx, p.UserID, func(tx pgx.Tx) error {
		// In every business and on their own side (taskiem_auth_device_end).
		if err := tx.QueryRow(ctx, `SELECT taskiem_auth_device_end($1, $2)`, p.UserID, id).Scan(&ended); err != nil {
			return err
		}
		if ended == 0 {
			return errNoPhone
		}
		_, err = tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', $2, 'auth.device_removed', $3, jsonb_build_object('device', $4::text))`,
			p.TenantID, p.UserID.String(), p.UserID.String(), id.String())
		return err
	})
	if errors.Is(err, errNoPhone) {
		writeErr(w, http.StatusNotFound, "no such phone")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

var errNoPhone = errors.New("no such phone")

// inPersonsTenants runs fn in a transaction scoped to every business the
// person belongs to: their phones' sessions may be in any of them.
func (s *Server) inPersonsTenants(ctx context.Context, user uuid.UUID, fn func(pgx.Tx) error) error {
	var tenants []uuid.UUID
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_tenant_scope($1, false)`, user).Scan(&tenants); err != nil {
		return err
	}
	if len(tenants) == 0 {
		return errNoMembership
	}
	return db.InTenantTx(ctx, s.Store.Pool, tenants, fn)
}

// deviceListID is how Your phones names a phone: a stand-in made from the
// person and the app's device id, the same each time, from which the
// device id cannot be read back.
func deviceListID(user, device uuid.UUID) uuid.UUID {
	h := sha256.Sum256([]byte("taskiem-device-list:" + user.String() + ":" + device.String()))
	id, _ := uuid.FromBytes(h[:16])
	id[6] = (id[6] & 0x0f) | 0x40 // a version 4 uuid, as a client expects
	id[8] = (id[8] & 0x3f) | 0x80
	return id
}
