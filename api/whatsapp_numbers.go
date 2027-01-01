package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// A tenant's own WhatsApp number (spec 11.4). An admin holding
// secret.manage connects the tenant's WhatsApp Business number by hand:
// its phone number id, WhatsApp Business Account id, a system user's
// access token and, for a number on the tenant's own Meta app (an owner
// only), that app's secret and a verify token. The token is checked against the Graph API,
// the credentials go in the tenant's vault, and from then on the
// tenant's people hear from, and write to, that number for this tenant.
// Embedded signup is a hook only (waEmbeddedSignup) until a Business
// Solution Provider is chosen (needs-people W3).

var graphID = regexp.MustCompile(`^[0-9]{5,32}$`)

// errWAStopped: staff switched the business's own number off, or that
// number (ops_channels.go).
var errWAStopped = fmt.Errorf("%w: Taskiem has switched off your own WhatsApp number, so none can be connected. Write to support", errForbidden)

func (s *Server) waNumberStopped(ctx context.Context, q interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}, tenant uuid.UUID, pnid, display string) (stopped bool, err error) {
	err = q.QueryRow(ctx, `SELECT taskiem_wa_number_stopped($1, $2, $3)`, tenant, pnid, display).Scan(&stopped)
	return stopped, err
}

type waNumberView struct {
	Connected     bool   `json:"connected"`
	PhoneNumberID string `json:"phone_number_id,omitempty"`
	WABAID        string `json:"waba_id,omitempty"`
	DisplayNumber string `json:"display_number,omitempty"`
	OwnApp        bool   `json:"own_app"`
	Source        string `json:"source,omitempty"`
	Status        string `json:"status,omitempty"`
	// Where to point the number's Meta app (paths on the edge's URL).
	WebhookPath string `json:"webhook_path,omitempty"`
	FlowsPath   string `json:"flows_endpoint_path,omitempty"`
	// The same as whole addresses, where the edge's own is known (HooksURL).
	WebhookURL string `json:"webhook_url,omitempty"`
	FlowsURL   string `json:"flows_endpoint_url,omitempty"`
	// LastInboundAt: when Meta last brought a message to the number; absent
	// when none ever came, as with a wrong address or verify token.
	LastInboundAt *time.Time `json:"last_inbound_at,omitempty"`
	FlowsEnabled  bool       `json:"flows_enabled"`
	SharedNumber  string     `json:"shared_number,omitempty"`
	CreatedAt     *time.Time `json:"created_at,omitempty"`
	FlowsKeyError string     `json:"flows_key_error,omitempty"`
	// Stopped: Taskiem's staff switched it off, and none can be connected.
	Stopped bool `json:"stopped"`
	// Problem: Meta did not take the number's token, or says that the
	// number does not work, when last asked.
	Problem string `json:"problem,omitempty"`
}

func (s *Server) waNumberView(r *http.Request) (waNumberView, error) {
	p := principalFrom(r.Context())
	v := waNumberView{}
	if s.WhatsApp != nil {
		v.SharedNumber, v.FlowsEnabled = s.WhatsApp.Config.DisplayNumber, s.WhatsApp.Config.FlowKey != nil
	}
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if v.Stopped, err = s.waNumberStopped(r.Context(), tx, p.TenantID, "", ""); err != nil {
			return err
		}
		var at time.Time
		err = tx.QueryRow(r.Context(), `SELECT phone_number_id, waba_id, display_number, own_app, source, status, created_at, COALESCE(check_error, '')
			FROM whatsapp_numbers WHERE tenant_id = $1`, p.TenantID).Scan(&v.PhoneNumberID, &v.WABAID, &v.DisplayNumber, &v.OwnApp, &v.Source, &v.Status, &at, &v.Problem)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err == nil {
			v.Connected, v.CreatedAt = true, &at
			v.WebhookPath, v.FlowsPath = "/channels/whatsapp", "/channels/whatsapp/flows"
			if v.OwnApp {
				v.WebhookPath, v.FlowsPath = "/channels/whatsapp/n/"+v.PhoneNumberID, "/channels/whatsapp/flows/"+v.PhoneNumberID
			}
			if s.HooksURL != "" {
				edge := strings.TrimRight(s.HooksURL, "/")
				v.WebhookURL, v.FlowsURL = edge+v.WebhookPath, edge+v.FlowsPath
			}
			return tx.QueryRow(r.Context(), `SELECT max(last_inbound_at) FROM whatsapp_own_contacts WHERE tenant_id = $1 AND phone_number_id = $2`, p.TenantID, v.PhoneNumberID).Scan(&v.LastInboundAt)
		}
		return nil
	})
	return v, err
}

// getWhatsAppNumber shows the tenant's own number, if any (never its
// credentials).
func (s *Server) getWhatsAppNumber(w http.ResponseWriter, r *http.Request) {
	v, err := s.waNumberView(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// putWhatsAppNumber connects (or replaces) the tenant's own number.
func (s *Server) putWhatsAppNumber(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if s.WhatsApp == nil {
		s.fail(w, r, errWhatsAppOff)
		return
	}
	var req struct {
		PhoneNumberID string `json:"phone_number_id"`
		WABAID        string `json:"waba_id"`
		DisplayNumber string `json:"display_number"`
		AccessToken   string `json:"access_token"`
		AppSecret     string `json:"app_secret"`
		VerifyToken   string `json:"verify_token"`
		OwnApp        *bool  `json:"own_app"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	ownApp := req.OwnApp == nil || *req.OwnApp
	// A number on the tenant's own Meta app is verified with a secret the
	// tenant chose: whoever holds it can sign a delivery from any member's
	// number, so only an owner, who already holds every right, connects one
	// (F2).
	if ownApp && !slices.Contains(p.Roles, "owner") {
		s.fail(w, r, fmt.Errorf("%w: only an owner can connect a number on your own Meta app", errForbidden))
		return
	}
	req.AccessToken, req.AppSecret, req.VerifyToken = strings.TrimSpace(req.AccessToken), strings.TrimSpace(req.AppSecret), strings.TrimSpace(req.VerifyToken)
	switch {
	case !graphID.MatchString(req.PhoneNumberID):
		s.fail(w, r, fmt.Errorf("%w: the Phone number id is only digits: copy it from API Setup in your Meta app. It is not the phone number", errBadRequest))
		return
	case !graphID.MatchString(req.WABAID):
		s.fail(w, r, fmt.Errorf("%w: the WhatsApp Business Account id is only digits: copy it from API Setup in your Meta app", errBadRequest))
		return
	case req.AccessToken == "" || len(req.AccessToken) > 1024:
		s.fail(w, r, fmt.Errorf("%w: the System user access token is missing or too long: make one in your Meta business settings, with whatsapp_business_messaging ticked, and copy it whole", errBadRequest))
		return
	case ownApp && (len(req.AppSecret) < 16 || len(req.VerifyToken) < 16 || len(req.AppSecret) > 256 || len(req.VerifyToken) > 256):
		s.fail(w, r, fmt.Errorf("%w: a number on your own Meta app needs its App secret, copied from the app's Settings, Basic, and a Verify token of 16 characters or more", errBadRequest))
		return
	case req.PhoneNumberID == s.WhatsApp.Config.PhoneNumberID:
		s.fail(w, r, fmt.Errorf("%w: that is Taskiem's own shared number: use a number of your business", errConflict))
		return
	case s.WhatsApp.WABA != "" && req.WABAID == s.WhatsApp.WABA:
		// Template statuses are kept per account: the shared number's
		// account is the platform's (F36).
		s.fail(w, r, fmt.Errorf("%w: that WhatsApp Business Account is Taskiem's own: use your business's", errConflict))
		return
	}
	// One number, one organisation.
	var owner uuid.UUID
	err := s.Store.Pool.QueryRow(r.Context(), `SELECT tenant_id FROM taskiem_wa_number_route($1)`, req.PhoneNumberID).Scan(&owner)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		s.fail(w, r, err)
		return
	}
	if err == nil && owner != p.TenantID {
		s.fail(w, r, fmt.Errorf("%w: that number is connected to another business", errConflict))
		return
	}
	if stopped, err := s.waNumberStopped(r.Context(), s.Store.Pool, p.TenantID, req.PhoneNumberID, ""); err != nil || stopped {
		if err == nil {
			err = errWAStopped
		}
		s.fail(w, r, err)
		return
	}
	// The token must reach that number.
	c := &whatsapp.Client{BaseURL: s.WhatsApp.Client.BaseURL, PhoneNumberID: req.PhoneNumberID, Token: req.AccessToken,
		Egress: s.WhatsApp.Client.Egress, HTTP: s.WhatsApp.Client.HTTP}
	info, err := c.PhoneNumberInfo(r.Context())
	if err != nil {
		s.Logger.Warn("whatsapp: checking an own number", "err", err)
		s.fail(w, r, fmt.Errorf("%w: Meta did not accept the access token for that Phone number id. Copy both again, and check that the token has not expired", errBadRequest))
		return
	}
	display := req.DisplayNumber
	if display == "" {
		display = info.DisplayPhoneNumber
	}
	display, err = whatsapp.Normalise(display, s.WhatsApp.Config.DefaultCountry)
	if err != nil {
		s.fail(w, r, fmt.Errorf("%w: the phone number Meta shows for it cannot be used: %w", errBadRequest, err))
		return
	}
	// The Flows key goes to the number so its forms can reach the endpoint.
	keyErr := ""
	if k := s.WhatsApp.Config.FlowKey; k != nil {
		if err := c.SetFlowsPublicKey(r.Context(), k.PublicPEM()); err != nil {
			s.Logger.Warn("whatsapp: uploading the Flows key", "err", err)
			keyErr = "The number is connected, but WhatsApp forms do not open from it yet. Disconnect it and connect it again to put that right"
		}
	}
	creds := map[string]string{whatsapp.OwnAccessToken: req.AccessToken}
	if ownApp {
		creds[whatsapp.OwnAppSecret], creds[whatsapp.OwnVerifyToken] = req.AppSecret, req.VerifyToken
	}
	for name, v := range creds {
		if _, err := s.Vault.Put(r.Context(), p.TenantID, whatsapp.OwnEnv, name, []byte(v), p.Actor()); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	if !ownApp {
		for _, name := range []string{whatsapp.OwnAppSecret, whatsapp.OwnVerifyToken} {
			if err := s.Vault.Delete(r.Context(), p.TenantID, whatsapp.OwnEnv, name, p.Actor()); err != nil && !errors.Is(err, secrets.ErrNotFound) {
				s.fail(w, r, err)
				return
			}
		}
	}
	err = s.tx(r, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `DELETE FROM whatsapp_numbers WHERE tenant_id = $1 AND phone_number_id <> $2`, p.TenantID, req.PhoneNumberID); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `INSERT INTO whatsapp_numbers (phone_number_id, tenant_id, waba_id, display_number, own_app, created_by)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (phone_number_id) DO UPDATE SET waba_id = EXCLUDED.waba_id, display_number = EXCLUDED.display_number, own_app = EXCLUDED.own_app,
			  status = 'active', updated_at = now(), checked_at = NULL, check_ok_at = NULL, check_error = NULL, quality = NULL, meta_status = NULL`, req.PhoneNumberID, p.TenantID, req.WABAID, display, ownApp, p.Actor()); err != nil {
			return err
		}
		// Asked again now that the row is ours: staff may have switched it off
		// meanwhile, and the display number is known.
		if stopped, err := s.waNumberStopped(r.Context(), tx, p.TenantID, req.PhoneNumberID, display); err != nil || stopped {
			if err == nil {
				err = errWAStopped
			}
			return err
		}
		return auditTx(r, tx, "whatsapp.number.connect", req.PhoneNumberID, map[string]any{"waba_id": req.WABAID, "display_number": whatsapp.MaskNumber(display),
			"own_app": ownApp, "source": "manual"})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.WhatsApp.Forget()
	// What Meta knows of the templates in the number's account, so the
	// Channels page shows it at once (then hourly, and on Check now).
	if own, err := s.WhatsApp.ForTenant(r.Context(), p.TenantID); err == nil && own.Own() {
		if _, err := own.CheckTemplates(r.Context()); err != nil {
			s.Logger.Warn("whatsapp: checking a new number's templates", "err", err)
		}
	}
	v, err := s.waNumberView(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	v.FlowsKeyError = keyErr
	writeJSON(w, http.StatusOK, v)
}

// deleteWhatsAppNumber disconnects the tenant's own number: its people
// hear from the shared number again.
func (s *Server) deleteWhatsAppNumber(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var pnid string
	err := s.tx(r, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `DELETE FROM whatsapp_numbers WHERE tenant_id = $1 RETURNING phone_number_id`, p.TenantID).Scan(&pnid); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `DELETE FROM whatsapp_public_sessions WHERE tenant_id = $1`, p.TenantID); err != nil {
			return err
		}
		return auditTx(r, tx, "whatsapp.number.disconnect", pnid, nil)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	for _, name := range []string{whatsapp.OwnAccessToken, whatsapp.OwnAppSecret, whatsapp.OwnVerifyToken} {
		if err := s.Vault.Delete(r.Context(), p.TenantID, whatsapp.OwnEnv, name, p.Actor()); err != nil && !errors.Is(err, secrets.ErrNotFound) {
			s.fail(w, r, err)
			return
		}
	}
	if s.WhatsApp != nil {
		s.WhatsApp.Forget()
	}
	w.WriteHeader(http.StatusNoContent)
}
