package api

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/remote"
	"github.com/israel-duff/taskiem/engine/secrets"
)

// Connections made by OAuth 2.0 authorization code grant with PKCE
// (decision 0034; docs/connector-sdk.md#connecting-by-oauth). A connector
// whose manifest declares auth.oauth2 can be linked instead of having a
// token pasted: start answers the provider's consent URL, the browser goes
// there, the provider sends it back to the callback with a code, and the
// API exchanges the code for a token and saves the connection. The state
// and the PKCE verifier never leave the server; the client secret never
// leaves the process (docs/operations.md: TASKIEM_OAUTH_<CONNECTOR>_*).

// OAuthClient is Taskiem's registration with one provider.
type OAuthClient struct {
	ID     string
	Secret string
}

// oauthCallbackPath is where providers send the browser back; the full
// URL, under PublicURL, is what they must have registered.
const oauthCallbackPath = "/v1/connections/oauth/callback"

// payrollaCallbackPath is where Payrolla sends the browser back
// (registered with Payrolla: payrolla-reference/08-taskiem-answers.md),
// served by the same handler as oauthCallbackPath.
const payrollaCallbackPath = "/v1/payrolla/callback"

// oauthCallbackFor is the callback path a connector's provider has
// registered for Taskiem: Payrolla's own, else the connections callback.
func oauthCallbackFor(c *connector.Connector) string {
	if c != nil && c.Manifest.ID == payrollaID {
		return payrollaCallbackPath
	}
	return oauthCallbackPath
}

// oauthBrowserCookie binds a linking request to the browser that started
// it: the callback is taken only with it, so a consent link sent to
// someone else cannot put their account into this organisation. Sent only
// to the callback; Lax, so it travels on the provider's redirect back.
const oauthBrowserCookie = "taskiem_oauth"

// errOAuthUnavailable: the connector cannot be linked on this platform
// (no client registered, no public URL, no provider server). 503 with
// code oauth_unavailable, and the reason.
var errOAuthUnavailable = errors.New("oauth unavailable")

// oauthProvider is a connector's OAuth endpoints, resolved for this
// platform, with Taskiem's client at it.
type oauthProvider struct {
	authorize, token, revoke string
	server                   string // the provider's server the URLs were resolved from
	client                   OAuthClient
	// redirect is where the provider sends the browser back: the
	// connections callback, or Add to Slack's (slack_install.go).
	redirect string
}

// oauthFor says how connector c is linked here for connections in a mode
// ("" for none), or why it cannot be.
func (s *Server) oauthFor(c *connector.Connector, mode string) (oauthProvider, error) {
	o := c.Manifest.Auth.OAuth2
	if o == nil {
		return oauthProvider{}, fmt.Errorf("%w: %s does not connect by OAuth; add a connection with its credentials", errBadRequest, c.Manifest.Name)
	}
	if !connector.BuiltIn(c.Manifest.ID) {
		// Taskiem's registrations are for its own connectors (F1): a
		// tenant's or a publisher's connector never borrows one, whose
		// secret would go to the token URL that connector names.
		return oauthProvider{}, fmt.Errorf("%w: %s is not one of Taskiem's own connectors, so it cannot be linked with Taskiem's OAuth apps; add a connection with its credentials instead",
			errOAuthUnavailable, c.Manifest.Name)
	}
	name := c.Manifest.ClientFor(mode)
	client, ok := s.OAuthClients[name]
	if !ok || client.ID == "" {
		return oauthProvider{}, fmt.Errorf("%w: Taskiem is not registered as an OAuth client with %s on this platform (TASKIEM_OAUTH_%s_CLIENT_ID); add a connection with its credentials instead",
			errOAuthUnavailable, c.Manifest.Name, strings.ToUpper(name))
	}
	if s.PublicURL == "" {
		return oauthProvider{}, fmt.Errorf("%w: connecting by OAuth needs TASKIEM_PUBLIC_URL, which is not set", errOAuthUnavailable)
	}
	// ${server} is the mode's own address where it has one (Payrolla's
	// token endpoint is on each deployment's API host).
	server := c.Manifest.BaseURL
	if u, ok := c.Manifest.ModeURL(mode); ok {
		server = u
	}
	authorize, token, revoke, err := o.Resolve(server)
	if err != nil {
		return oauthProvider{}, fmt.Errorf("%w: %s cannot be linked on this platform: %w", errOAuthUnavailable, c.Manifest.Name, err)
	}
	// A mode's own consent page (Payrolla's sign-in app per deployment).
	if own, ok := c.Manifest.ModeAuthorizeURL(mode); !ok {
		return oauthProvider{}, fmt.Errorf("%w: Taskiem does not know %s's sign-in page for %s connections on this platform; add a connection with its credentials instead",
			errOAuthUnavailable, c.Manifest.Name, mode)
	} else if own != o.AuthorizeURL {
		authorize = own
	}
	return oauthProvider{authorize: authorize, token: token, revoke: revoke, server: strings.TrimRight(server, "/"), client: client, redirect: s.PublicURL + oauthCallbackFor(c)}, nil
}

// forAccount resolves the endpoints that live where the account does
// (Zoho's accounts server, named on the callback and kept on the
// connection: connector/v1 rule 19) from the connection's fields.
func (p oauthProvider) forAccount(m *connector.Manifest, fields map[string]string) (oauthProvider, error) {
	var err error
	if p.token, err = m.OAuthURL(p.token, fields); err != nil {
		return p, err
	}
	if p.revoke != "" {
		p.revoke, err = m.OAuthURL(p.revoke, fields)
	}
	return p, err
}

// oauthLinkable is listConnectors' answer to whether a connector can be
// linked here, in some mode: nil for a connector without OAuth.
func (s *Server) oauthLinkable(c *connector.Connector) *bool {
	if c.Manifest.Auth.OAuth2 == nil {
		return nil
	}
	_, err := s.oauthFor(c, "")
	ok := err == nil || len(s.oauthModes(c)) > 0
	return &ok
}

// oauthModes are the modes a connector with modes can be linked in here:
// those this platform has an address and an OAuth client for.
func (s *Server) oauthModes(c *connector.Connector) []string {
	var out []string
	for _, h := range c.Manifest.Auth.HostModes {
		if _, ok := c.Manifest.ModeURL(h.Mode); !ok || c.Manifest.Auth.OAuth2 == nil {
			continue
		}
		if _, err := s.oauthFor(c, h.Mode); err == nil {
			out = append(out, h.Mode)
		}
	}
	return out
}

// connectorByID finds a tenant's connector by its manifest id (what the
// connections table stores), as a connection names it.
func connectorByID(reg connector.Lookup, id string) (*connector.Connector, bool) {
	for _, c := range reg.List() {
		if c.Manifest.ID == id {
			return c, true
		}
	}
	return nil, false
}

type oauthStartReq struct {
	Connector   string `json:"connector"` // "xenibase@1"
	Environment string `json:"environment"`
	Name        string `json:"name"`
	// Mode is live or test, for a connector whose modes are hosts
	// (QuickBooks' sandbox companies): the connection is made in it.
	Mode string `json:"mode,omitempty"`
	// Connection is a saved connection to connect again: it keeps its id,
	// name, environment and mode, and moves onto the new grant.
	Connection string `json:"connection,omitempty"`
}

// startOAuthConnection records the request and answers the provider's
// consent URL with the state and the PKCE challenge (S256).
func (s *Server) startOAuthConnection(w http.ResponseWriter, r *http.Request) {
	var req oauthStartReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	env, err := envParam(r, req.Environment)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	reg, err := s.Registry.For(r.Context(), p.TenantID.String())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var c *connector.Connector
	var link, browser string
	if req.Connection != "" {
		c, link, browser, err = s.beginOAuthAgain(r, p, reg, req.Connection)
	} else {
		var ok bool
		if c, ok = reg.Get(req.Connector); !ok {
			s.fail(w, r, fmt.Errorf("%w: connector %q is not available", errBadRequest, req.Connector))
			return
		}
		link, browser, _, err = s.beginOAuthConnection(r.Context(), p, c, env, req.Name, req.Mode)
	}
	if err != nil {
		s.failOAuth(w, r, err)
		return
	}
	s.setOAuthBrowser(w, browser, c)
	writeJSON(w, http.StatusOK, map[string]any{"url": link, "expires_in": int(secrets.OAuthRequestTTL.Seconds())})
}

// beginOAuthAgain starts connecting a saved connection again (its sign-in
// ended, or its access changed): the same connection moves onto the new
// grant when the callback comes back, and nothing changes before that.
func (s *Server) beginOAuthAgain(r *http.Request, p *Principal, reg connector.Lookup, connection string) (*connector.Connector, string, string, error) {
	id, err := uuid.Parse(connection)
	if err != nil {
		return nil, "", "", fmt.Errorf("%w: not a connection id", errBadRequest)
	}
	var connID, env, name, authType string
	var mode, managed, platform *string
	if err := s.tx(r, func(tx pgx.Tx) error {
		err := tx.QueryRow(r.Context(), `SELECT connector, environment, name, auth_type, mode, provisioned_by, platform FROM connections WHERE id = $1`, id).
			Scan(&connID, &env, &name, &authType, &mode, &managed, &platform)
		if errors.Is(err, pgx.ErrNoRows) {
			return secrets.ErrNotFound
		}
		if err != nil {
			return err
		}
		_, err = envParam(r, env)
		return err
	}); err != nil {
		return nil, "", "", err
	}
	c, ok := connectorByID(reg, connID)
	if !ok {
		return nil, "", "", fmt.Errorf("%w: connector %s is no longer available", errConflict, connID)
	}
	if managed != nil || platform != nil {
		return nil, "", "", fmt.Errorf("%w: this connection is kept by Taskiem and cannot be connected again", errConflict)
	}
	if authType != "oauth2" || c.Manifest.Auth.OAuth2 == nil {
		return nil, "", "", fmt.Errorf("%w: %s was connected with a key, not by signing in: change its key instead", errConflict, name)
	}
	if err := ownsPayrolla(p, connID, env, "Only the owner can connect Payrolla."); err != nil {
		return nil, "", "", err
	}
	chosen := ""
	if mode != nil {
		chosen = *mode
	}
	link, browser, _, err := s.beginOAuth(r.Context(), p, c, env, name, chosen, oauthBegin{replaces: &id})
	return c, link, browser, err
}

// beginOAuthConnection records a linking request for p (a connection
// named name, or the first free name) and answers the provider's consent
// URL, with the state and the PKCE challenge (S256), the browser binding
// to set as a cookie, and the name.
func (s *Server) beginOAuthConnection(ctx context.Context, p *Principal, c *connector.Connector, env, name, chosen string) (consent, browser, _ string, err error) {
	if err := ownsPayrolla(p, c.Manifest.ID, env, "Only the owner can connect Payrolla."); err != nil {
		return "", "", "", err
	}
	var o oauthBegin
	if c.Manifest.ID == payrollaID && env == "prod" {
		// A business has one Payrolla: connected again from Connections or a
		// chat, the same connection moves onto the new tokens, as Reconnect
		// Payrolla does.
		conn, err := s.payrollaConnection(ctx, p.TenantID)
		if err != nil {
			return "", "", "", err
		}
		if conn != nil && (name == "" || name == conn.Name) {
			o.replaces, name = &conn.ID, conn.Name
			if chosen == "" && conn.Mode != nil {
				chosen = *conn.Mode
			}
		}
	}
	return s.beginOAuth(ctx, p, c, env, name, chosen, o)
}

// oauthBegin is what a linking request adds to the plain one: parameters
// for the consent page (Payrolla's sign-up fields) and the connection the
// callback moves onto the new tokens (reconnecting).
type oauthBegin struct {
	extra    url.Values
	replaces *uuid.UUID
}

func (s *Server) beginOAuth(ctx context.Context, p *Principal, c *connector.Connector, env, name, chosen string, o oauthBegin) (consent, browser, _ string, err error) {
	mode, err := connectionMode(c, nil, chosen)
	if err != nil {
		return "", "", "", err
	}
	prov, err := s.oauthFor(c, mode)
	if err != nil {
		return "", "", "", err
	}
	var state, verifier string
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		// Only active connections count: one that is active and connected
		// again adds none.
		again := false
		if o.replaces != nil {
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM connections WHERE id = $1 AND status = 'active')`, *o.replaces).Scan(&again); err != nil {
				return err
			}
		}
		if !again {
			if err := s.checkCount(ctx, tx, p.TenantID, "max_connections"); err != nil {
				return err
			}
		}
		if name == "" {
			var err error
			if name, err = freeConnectionName(ctx, tx, env, c.Manifest.ID); err != nil {
				return err
			}
		}
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM connections WHERE environment = $1 AND connector = $2 AND name = $3)`, env, c.Manifest.ID, name).Scan(&exists); err != nil {
			return err
		}
		if exists != (o.replaces != nil) {
			if exists {
				return fmt.Errorf("%w: you already have a connection to %s called %q in %s. Give this one another name", errConflict, c.Manifest.Name, name, env)
			}
			return secrets.ErrNotFound
		}
		state, browser, verifier, err = s.Vault.BeginOAuthReconnectTx(ctx, tx, p.TenantID, c.Ref(), env, name, mode, p.Actor(), o.replaces)
		return err
	})
	if err != nil {
		return "", "", "", err
	}
	sum := sha256.Sum256([]byte(verifier))
	q := url.Values{
		"client_id":             {prov.client.ID},
		"redirect_uri":          {prov.redirect},
		"state":                 {state},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(sum[:])},
		"code_challenge_method": {"S256"},
	}
	// A provider without scopes (Mailchimp) takes none.
	if sc := c.Manifest.Auth.OAuth2.Scopes; len(sc) > 0 {
		q.Set("scope", strings.Join(sc, c.Manifest.Auth.OAuth2.ScopeSeparator()))
	}
	for k, v := range c.Manifest.Auth.OAuth2.AuthorizeParams {
		q.Set(k, v)
	}
	for k, v := range o.extra {
		if q.Get(k) == "" && len(v) > 0 && v[0] != "" {
			q.Set(k, v[0])
		}
	}
	return prov.authorize + "?" + q.Encode(), browser, name, nil
}

// setOAuthBrowser binds a linking request to this browser.
func (s *Server) setOAuthBrowser(w http.ResponseWriter, browser string, c *connector.Connector) {
	http.SetCookie(w, &http.Cookie{Name: oauthBrowserCookie, Value: browser, Path: oauthCallbackFor(c), MaxAge: int(secrets.OAuthRequestTTL.Seconds()), //nolint:gosec // Secure is TASKIEM_SECURE_COOKIES (on by default), as for the session cookie
		HttpOnly: true, Secure: s.SecureCookies, SameSite: http.SameSiteLaxMode})
}

// failOAuth answers a linking refusal: 503 oauth_unavailable for a
// platform that cannot link this connector, otherwise as fail does.
func (s *Server) failOAuth(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, errOAuthUnavailable) {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": strings.TrimPrefix(err.Error(), "oauth unavailable: "), "code": "oauth_unavailable"})
		return
	}
	s.fail(w, r, err)
}

// oauthConnectionCallback is where the provider sends the browser back.
// It is unauthenticated: the state and the browser's binding cookie name
// the request, which works once and lasts ten minutes. Whatever happens,
// the browser ends up on the Connections page, with the new connection or
// with what went wrong.
func (s *Server) oauthConnectionCallback(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	ctx := r.Context()
	cookie, _ := r.Cookie(oauthBrowserCookie)
	http.SetCookie(w, &http.Cookie{Name: oauthBrowserCookie, Value: "", Path: r.URL.Path, MaxAge: -1, HttpOnly: true, Secure: s.SecureCookies, SameSite: http.SameSiteLaxMode}) //nolint:gosec // as when it is set
	if cookie == nil {
		s.oauthDone(w, r, "", fmt.Errorf("%w: finish linking in the browser where you started it (start again from Connections)", errOAuthGrant))
		return
	}
	req, err := s.Vault.TakeOAuthRequest(ctx, q.Get("state"), cookie.Value)
	if err != nil {
		s.oauthDone(w, r, "", err)
		return
	}
	reg, err := s.Registry.For(ctx, req.Tenant.String())
	if err != nil {
		s.oauthDone(w, r, "", err)
		return
	}
	c, ok := reg.Get(req.Connector)
	if !ok {
		s.oauthDone(w, r, "", fmt.Errorf("%w: connector %s is no longer available", errBadRequest, req.Connector))
		return
	}
	// Started from a connect link sent in chat (connect_links.go): the
	// browser ends on the connect page, and the chat is told.
	link := s.oauthLinkOf(ctx, req, c, q.Get("state"))
	done := func(id string, err error) {
		if link == nil {
			s.oauthDoneAt(w, r, oauthReturnFor(c), id, err)
			return
		}
		if err == nil {
			if p, perr := s.principalOf(ctx, req.Tenant, link.User); perr == nil {
				s.connectMade(ctx, link, p, c, uuid.MustParse(id), req.Name, "connect_link")
			}
		}
		s.connectDone(w, r, link, c.Manifest.Name, err)
	}

	if e := q.Get("error"); e != "" {
		switch {
		case e == "access_denied" && c.Manifest.ID == payrollaID:
			done("", fmt.Errorf("%w: you didn't allow Taskiem in Payrolla. Nothing changed", errOAuthGrant))
		case e == "access_denied":
			done("", fmt.Errorf("%w: you did not approve the connection in %s", errOAuthGrant, c.Manifest.Name))
		default:
			// A connect screen's error (Payrolla's INVALID_REDIRECT_URI and
			// the rest) is Taskiem's registration being wrong: logged.
			s.Logger.Error("oauth: the provider refused Taskiem's request", "connector", c.Manifest.ID, "error", e, "description", q.Get("error_description"))
			done("", fmt.Errorf("%w: %s refused the request (%s: %s)", errOAuthProvider, c.Manifest.Name, e, q.Get("error_description")))
		}
		return
	}
	code := q.Get("code")
	if code == "" {
		done("", fmt.Errorf("%w: %s sent the browser back without a code", errOAuthProvider, c.Manifest.Name))
		return
	}
	prov, err := s.oauthFor(c, req.Mode)
	if err != nil {
		done("", err)
		return
	}
	fromCallback := map[string]string{}
	applyCallbackFields(c.Manifest, fromCallback, q)
	if prov, err = prov.forAccount(c.Manifest, fromCallback); err != nil {
		done("", fmt.Errorf("%w: %s sent the browser back naming a server Taskiem does not use: %w", errOAuthProvider, c.Manifest.Name, err))
		return
	}
	var verifier string
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{req.Tenant}, func(tx pgx.Tx) error {
		verifier, err = s.Vault.OAuthVerifierTx(ctx, tx, req)
		return err
	}); err != nil {
		done("", err)
		return
	}
	answer, err := s.oauthExchange(ctx, req.Tenant, c, prov, code, verifier)
	if err != nil {
		done("", err)
		return
	}
	// A token that makes no connection is given back to the provider.
	token := asString(answer["access_token"])
	creds, expiresAt, err := oauthCredentials(c.Manifest, answer, prov.server)
	applyPlatformClient(c.Manifest, creds, prov.client)
	applyCallbackFields(c.Manifest, creds, q)
	if err != nil {
		s.oauthRevoke(ctx, req.Tenant, c, prov, token)
		done("", err)
		return
	}
	if err == nil && c.Link != nil {
		// The grant made into the account (Meta: the one Page, its own
		// token, subscribed to Taskiem's app: rule 21).
		// In the connection's mode, so the connector reaches the right deployment.
		if creds, err = s.oauthLink(ctx, req.Tenant, c, prov, withMode(creds, req.Mode), token); err == nil {
			delete(creds, connector.ModeKey)
		}
		// What it made lasts as the connector says, not as the granted
		// token did (a Page token does not expire).
		expiresAt = nil
	}
	if err != nil {
		s.oauthRevoke(ctx, req.Tenant, c, prov, token)
		done("", err)
		return
	}
	if err := checkCredentials(c, creds); err != nil {
		s.oauthRevoke(ctx, req.Tenant, c, prov, token)
		done("", err)
		return
	}
	// A field from the callback (QuickBooks' realmId) came through the
	// person's browser, which can change it, and it can name the account
	// the platform app's events route here (decision 0051). The provider
	// is asked, with the new token, before anything is saved.
	if len(c.Manifest.Auth.OAuth2.FieldsFromCallback) > 0 {
		if err := s.testCredentials(ctx, req.Tenant, c, withMode(withGrantedToken(c.Manifest, creds, answer), req.Mode)); err != nil {
			s.oauthRevoke(ctx, req.Tenant, c, prov, token)
			done("", err)
			return
		}
	}
	var id uuid.UUID
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{req.Tenant}, func(tx pgx.Tx) error {
		var err error
		if req.Replaces != nil {
			// Reconnecting: the same connection moves onto the new tokens.
			id = *req.Replaces
			if err := s.reconnectOAuthTx(ctx, tx, req, c, creds, expiresAt); err != nil {
				return err
			}
		} else if id, err = s.Vault.CreateOAuthConnectionTx(ctx, tx, req.Tenant, req.Environment, c.Manifest.ID, req.Name, creds, expiresAt, req.Person); err != nil {
			return err
		}
		if err := setConnectionMode(ctx, tx, id, req.Mode); err != nil {
			return err
		}
		// Made through Taskiem's app: its events for this account come here
		// (decision 0051).
		if f := c.Manifest.Auth.OAuth2.AccountField; f != "" {
			if err := secrets.SetAppAccountTx(ctx, tx, req.Tenant, id, c.Manifest.ClientFor(req.Mode), creds[f]); err != nil {
				return err
			}
		}
		if err := secrets.SetRouteKeysTx(ctx, tx, req.Tenant, id, c.Manifest.RouteKeys(creds)); err != nil {
			return err
		}
		// The connection's own subscriptions (registration: connection),
		// made again on the new tokens when reconnecting, and the
		// workflows' subscriptions applied again with them.
		if _, err := declareConnectionSubscriptions(ctx, tx, req.Tenant, req.Environment, c, req.Name, creds); err != nil {
			return err
		}
		if req.Replaces != nil {
			return remote.RepairConnection(ctx, tx, req.Environment, c.Ref(), req.Name)
		}
		return nil
	})
	if err != nil {
		var pgErr interface{ SQLState() string }
		if errors.As(err, &pgErr) && pgErr.SQLState() == "23505" {
			err = fmt.Errorf("%w: you already have a connection to %s called %q in %s. Give this one another name", errConflict, c.Manifest.Name, req.Name, req.Environment)
		}
		s.oauthRevoke(ctx, req.Tenant, c, prov, token)
		done("", err)
		return
	}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{req.Tenant}, func(tx pgx.Tx) error { return remote.Retry(ctx, tx, req.Environment, c.Ref()) }); err != nil {
		s.Logger.Warn("remote subscriptions: retrying after a new connection", "err", err)
	}
	if s.Remote != nil {
		rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), remoteWait)
		if err := s.Remote.ReconcileTenant(rctx, req.Tenant); err != nil {
			s.Logger.Warn("remote subscriptions: applying a new connection's", "err", err)
		}
		cancel()
	}
	done(id.String(), nil)
}

// oauthDone sends the browser to the Connections page: ?linked=<id>, or
// ?error=<what went wrong>, in words meant for the person.
func (s *Server) oauthDone(w http.ResponseWriter, r *http.Request, linked string, err error) {
	s.oauthDoneAt(w, r, "/connections", linked, err)
}

// oauthReturnFor is the page a linking ends on: Payroll's settings for
// Payrolla (connected or reconnected from there), else Connections.
func oauthReturnFor(c *connector.Connector) string {
	if c.Manifest.ID == payrollaID {
		return "/payroll/settings"
	}
	return "/connections"
}

// oauthDoneAt is oauthDone ending on page.
func (s *Server) oauthDoneAt(w http.ResponseWriter, r *http.Request, page, linked string, err error) {
	q := url.Values{}
	if err != nil {
		s.Logger.Warn("oauth connection refused", "err", err, "ip", clientIP(r))
		// Refusals are shown as they are; anything else (the database,
		// the vault) is not the person's to read.
		msg := "the connection could not be saved; try again"
		for _, known := range []error{secrets.ErrOAuthRequest, errBadRequest, errConflict, errOAuthUnavailable, errOAuthProvider, errOAuthGrant} {
			if errors.Is(err, known) {
				msg = err.Error()
			}
		}
		for _, p := range []string{"bad request: ", "conflict: ", "oauth unavailable: ", "provider: ", "grant: "} {
			msg = strings.TrimPrefix(msg, p)
		}
		q.Set("error", strings.ToUpper(msg[:1])+msg[1:])
	} else {
		q.Set("linked", linked)
	}
	http.Redirect(w, r, s.PublicURL+page+"?"+q.Encode(), http.StatusFound)
}

var (
	// errOAuthProvider: the provider did not answer, or not as published.
	errOAuthProvider = errors.New("provider")
	// errOAuthGrant: what the provider granted does not make a connection.
	errOAuthGrant = errors.New("grant")
)

func (s *Server) egressGuard() *egress.Guard {
	if s.Egress != nil {
		return s.Egress
	}
	return &egress.Guard{Logger: s.Logger}
}

// oauthHTTP is an egress-guarded client for one provider URL.
func (s *Server) oauthHTTP(tenant uuid.UUID, c *connector.Connector, target string) (*http.Client, error) {
	u, err := url.Parse(target)
	if err != nil || u.Hostname() == "" {
		return nil, fmt.Errorf("%w: %s's OAuth URL %q is not a URL", errOAuthProvider, c.Manifest.Name, target)
	}
	return s.egressGuard().Client(egress.Policy{Tenant: tenant.String(), Hosts: []string{u.Hostname()}, Purpose: "oauth:" + c.Manifest.ID}, 30*time.Second), nil
}

// oauthExchange trades the code for a token at the provider (RFC 6749
// section 4.1.3, form-encoded, the client secret in the body or, where
// the manifest says client_auth: basic, in HTTP Basic) and returns the
// answer's fields.
func (s *Server) oauthExchange(ctx context.Context, tenant uuid.UUID, c *connector.Connector, prov oauthProvider, code, verifier string) (map[string]any, error) {
	hc, err := s.oauthHTTP(tenant, c, prov.token)
	if err != nil {
		return nil, err
	}
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {prov.redirect},
		"client_id":     {prov.client.ID},
		"client_secret": {prov.client.Secret},
		"code_verifier": {verifier},
	}
	basic := c.Manifest.Auth.OAuth2.ClientAuth == "basic"
	if basic {
		form.Del("client_id")
		form.Del("client_secret")
	}
	var req *http.Request
	if c.Manifest.Auth.OAuth2.TokenMethod == "get" {
		// Meta's Graph API takes the exchange as a GET (rule 21).
		u, perr := url.Parse(prov.token)
		if perr != nil {
			return nil, perr
		}
		q := u.Query()
		for k, vs := range form {
			q[k] = vs
		}
		u.RawQuery = q.Encode()
		req, err = http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	} else {
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, prov.token, strings.NewReader(form.Encode()))
		if err == nil {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
	}
	if err != nil {
		return nil, err
	}
	if basic {
		req.SetBasicAuth(prov.client.ID, prov.client.Secret)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := hc.Do(req)
	if err != nil {
		// The URL carries the client secret and the code where the
		// exchange is a GET (Meta's): the error names only where it went,
		// since it is logged and shown to the person (F11).
		return nil, fmt.Errorf("%w: %s did not answer the token exchange: %w", errOAuthProvider, c.Manifest.Name, connector.RedactURLError(err))
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("%w: reading %s's token answer: %w", errOAuthProvider, c.Manifest.Name, err)
	}
	if resp.StatusCode != http.StatusOK {
		var e struct {
			Error       string `json:"error"`
			Description string `json:"error_description"`
		}
		_ = json.Unmarshal(body, &e)
		if e.Error == "" {
			e.Error = fmt.Sprintf("http %d", resp.StatusCode)
		}
		return nil, fmt.Errorf("%w: %s refused the token exchange: %s", errOAuthProvider, c.Manifest.Name, strings.TrimSpace(e.Error+" "+e.Description))
	}
	var answer map[string]any
	if err := json.Unmarshal(body, &answer); err != nil {
		return nil, fmt.Errorf("%w: %s's token answer is not the published shape", errOAuthProvider, c.Manifest.Name)
	}
	// Slack answers a refused exchange with 200 and {"ok": false, "error": …}.
	if ok, said := answer["ok"].(bool); said && !ok {
		return nil, fmt.Errorf("%w: %s refused the token exchange: %s", errOAuthProvider, c.Manifest.Name, asString(answer["error"]))
	}
	if answer["access_token"] == nil {
		return nil, fmt.Errorf("%w: %s's token answer is not the published shape", errOAuthProvider, c.Manifest.Name)
	}
	return answer, nil
}

// oauthLink runs the connector's Link on a new connection's fields: its
// refusals are the person's to read; anything else is the provider not
// answering as published.
func (s *Server) oauthLink(ctx context.Context, tenant uuid.UUID, c *connector.Connector, prov oauthProvider, creds map[string]string, token string) (map[string]string, error) {
	hc := s.egressGuard().Client(egress.Policy{Tenant: tenant.String(), Hosts: c.Manifest.HostsFor(creds), Purpose: "oauth:" + c.Manifest.ID}, 30*time.Second)
	out, err := c.Link(ctx, connector.LinkCall{Credentials: creds, Token: token, ClientID: prov.client.ID, ClientSecret: prov.client.Secret, HTTP: hc})
	switch {
	case errors.Is(err, connector.ErrLinkRefused):
		return nil, fmt.Errorf("%w: %s", errOAuthGrant, strings.TrimSuffix(strings.TrimSuffix(err.Error(), connector.ErrLinkRefused.Error()), ": "))
	case err != nil:
		return nil, fmt.Errorf("%w: %s did not complete the connection: %w", errOAuthProvider, c.Manifest.Name, err)
	}
	return out, nil
}

// oauthCredentials builds a connection's fields from the token answer as
// the manifest's fields_from_token says, and reads expires_in.
func oauthCredentials(m *connector.Manifest, answer map[string]any, server string) (map[string]string, *time.Time, error) {
	creds := map[string]string{}
	for field, from := range m.Auth.OAuth2.FieldsFromToken {
		if from == connector.ServerPlaceholder {
			creds[field] = server
			continue
		}
		name, one := connector.TokenField(from)
		v := tokenValue(answer, name)
		if !one {
			if s := asString(v); s != "" {
				creds[field] = s
			}
			continue
		}
		list, _ := v.([]any)
		what := strings.TrimSuffix(name, "_ids")
		switch {
		case v == nil || len(list) == 0:
			return nil, nil, fmt.Errorf("%w: %s granted access to every %s; a connection is one %s: connect again and choose exactly one", errOAuthGrant, m.Name, what, what)
		case len(list) > 1:
			return nil, nil, fmt.Errorf("%w: %s granted %d %ss; a connection is one %s: connect again and choose exactly one", errOAuthGrant, m.Name, len(list), what, what)
		}
		creds[field] = asString(list[0])
	}
	// A connection that keeps a refresh token does not expire with its
	// access token: the connector refreshes it.
	keepsRefresh := slices.Contains(slices.Collect(maps.Values(m.Auth.OAuth2.FieldsFromToken)), "refresh_token")
	var expiresAt *time.Time
	if n, ok := answer["expires_in"].(float64); ok && n > 0 && !keepsRefresh {
		t := time.Now().Add(time.Duration(n) * time.Second).UTC()
		expiresAt = &t
	}
	return creds, expiresAt, nil
}

// applyPlatformClient fills the fields a connector that refreshes its own
// tokens takes from the client they were granted to: Taskiem's.
func applyPlatformClient(m *connector.Manifest, creds map[string]string, client OAuthClient) {
	if creds == nil || m.Auth.OAuth2 == nil {
		return
	}
	for field, which := range m.Auth.OAuth2.PlatformClientFields {
		switch which {
		case "id":
			creds[field] = client.ID
		case "secret":
			creds[field] = client.Secret
		}
	}
}

// tokenValue is a field of the token answer, or of an object in it by a
// dotted path (Slack's team.id).
func tokenValue(answer map[string]any, path string) any {
	var v any = answer
	for _, part := range strings.Split(path, ".") {
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[part]
	}
	return v
}

// applyCallbackFields fills the fields a provider names in the query it
// sends the browser back with (QuickBooks' realmId, Zoho's location).
// withGrantedToken lends the test the access token just granted, where the
// connector keeps only the refresh token and would otherwise refresh
// (QuickBooks): a copy, so nothing more is stored.
func withGrantedToken(m *connector.Manifest, creds map[string]string, answer map[string]any) map[string]string {
	out := maps.Clone(creds)
	tok := asString(answer["access_token"])
	has := func(k string) bool {
		return slices.ContainsFunc(m.Auth.Fields, func(f connector.AuthField) bool { return f.Key == k })
	}
	if tok == "" || out["access_token"] != "" || !has("access_token") {
		return out
	}
	out["access_token"] = tok
	if n, ok := answer["expires_in"].(float64); ok && n > 0 && has("access_expires_at") {
		out["access_expires_at"] = time.Now().Add(time.Duration(n) * time.Second).UTC().Format(time.RFC3339)
	}
	return out
}

func applyCallbackFields(m *connector.Manifest, creds map[string]string, q url.Values) {
	if creds == nil || m.Auth.OAuth2 == nil {
		return
	}
	for field, param := range m.Auth.OAuth2.FieldsFromCallback {
		if v := strings.TrimSpace(q.Get(param)); v != "" {
			creds[field] = v
		}
	}
}

func asString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strings.TrimSuffix(fmt.Sprintf("%f", t), ".000000")
	case bool:
		return fmt.Sprint(t)
	}
	return ""
}

// oauthToken is the token to give back among a connection's credentials:
// the field the manifest fills from refresh_token (revoking it ends the
// grant), else from access_token.
func oauthToken(c *connector.Connector, creds map[string]string) string {
	access := ""
	for field, from := range c.Manifest.Auth.OAuth2.FieldsFromToken {
		switch from {
		case "refresh_token":
			return creds[field]
		case "access_token":
			access = creds[field]
		}
	}
	return access
}

// oauthRevoke gives a token back to the provider (RFC 7009) when it will
// not be kept, or when its connection is deleted. Best effort: the
// provider answers 200 whether or not the token was still valid, and a
// failure is logged, not answered.
func (s *Server) oauthRevoke(ctx context.Context, tenant uuid.UUID, c *connector.Connector, prov oauthProvider, token string) {
	if prov.revoke == "" || token == "" {
		return
	}
	hc, err := s.oauthHTTP(tenant, c, prov.revoke)
	if err != nil {
		s.Logger.Warn("oauth: token not revoked", "connector", c.Manifest.ID, "err", err)
		return
	}
	body, ct := url.Values{"token": {token}}.Encode(), "application/x-www-form-urlencoded"
	if c.Manifest.Auth.OAuth2.RevokeEncoding == "json" {
		raw, _ := json.Marshal(map[string]string{"token": token})
		body, ct = string(raw), "application/json"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, prov.revoke, strings.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", ct)
	req.Header.Set("Accept", "application/json")
	req.SetBasicAuth(prov.client.ID, prov.client.Secret)
	resp, err := hc.Do(req)
	if err != nil {
		s.Logger.Warn("oauth: token not revoked", "connector", c.Manifest.ID, "err", connector.RedactURLError(err))
		return
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		s.Logger.Warn("oauth: token not revoked", "connector", c.Manifest.ID, "status", resp.StatusCode)
	}
}

// --- adding fields, and removing a connection ---

// sameMode refuses new details that would turn a test connection live, or
// a live one into a test one: the workflows and pages using it were tried
// with what it is.
func sameMode(c *connector.Connector, name string, creds map[string]string, was string) error {
	if len(c.Manifest.Auth.HostModes) > 0 || was == "" {
		return checkKeys(c, creds, was)
	}
	for _, f := range c.Manifest.Auth.Fields {
		if err := f.CheckValue(creds[f.Key], ""); err != nil {
			return fmt.Errorf("%w: %w", errBadRequest, err)
		}
	}
	if now := c.Manifest.Auth.ModeOf(creds); now != "" && now != was {
		return fmt.Errorf("%w: %s is a %s connection and this is a %s key. Make a new connection for it, then choose that one where you want it", errConflict, name, was, now)
	}
	return nil
}

// mergeConnectionCredentials adds or replaces some of a connection's
// fields, keeping the rest: the secret key and data API URL a linked
// Xenibase connection gets afterwards. An empty value clears a field. The
// result must still satisfy the connector's auth (every required field
// present, no unknown one). With check (Change the key), the service is
// asked about the new details before the old ones are replaced, a key for
// the other mode is refused, and the connection's own subscriptions are
// made again on them.
func (s *Server) mergeConnectionCredentials(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, fmt.Errorf("%w: not a connection id", errBadRequest))
		return
	}
	var req struct {
		Credentials map[string]string `json:"credentials"`
		Check       bool              `json:"check,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if len(req.Credentials) == 0 {
		s.fail(w, r, fmt.Errorf("%w: name at least one credential field", errBadRequest))
		return
	}
	p := principalFrom(r.Context())
	reg, err := s.Registry.For(r.Context(), p.TenantID.String())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	ctx := secrets.WithUse(r.Context(), secrets.Use{Kind: secrets.KindConnection, Purpose: "connection.credentials_merge", Actor: p.Actor()})
	var c *connector.Connector
	var env, name string
	var mode *string
	// merge is the connection's details with the given ones put in,
	// checked as when it is made.
	merge := func(tx pgx.Tx) (map[string]string, error) {
		var connID, status string
		var managed *string
		err := tx.QueryRow(ctx, `SELECT connector, environment, name, status, mode, provisioned_by FROM connections WHERE id = $1`, id).Scan(&connID, &env, &name, &status, &mode, &managed)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, secrets.ErrNotFound
		}
		if err != nil {
			return nil, err
		}
		if _, err := envParam(r, env); err != nil {
			return nil, err
		}
		if managed != nil {
			return nil, fmt.Errorf("%w: this connection is kept by Taskiem (%s); its credentials cannot be changed", errConflict, *managed)
		}
		if err := ownsPayrolla(p, connID, env, "Only the owner can change Payrolla's key."); err != nil {
			return nil, err
		}
		if status == "expired" {
			return nil, fmt.Errorf("%w: the connection has expired; connect again rather than adding to it", errConflict)
		}
		var ok bool
		if c, ok = connectorByID(reg, connID); !ok {
			return nil, fmt.Errorf("%w: connector %s is no longer available", errConflict, connID)
		}
		if err := refuseMadeFields(c, req.Credentials); err != nil {
			return nil, err
		}
		existing, err := s.Vault.ConnectionCredentialsTx(ctx, tx, p.TenantID, id)
		if err != nil {
			return nil, err
		}
		merged := map[string]string{}
		for k, v := range existing {
			if k != connector.ModeKey {
				merged[k] = v
			}
		}
		for k, v := range req.Credentials {
			if v == "" {
				delete(merged, k)
			} else {
				merged[k] = v
			}
		}
		if err := checkCredentials(c, merged); err != nil {
			return nil, err
		}
		if req.Check {
			was := ""
			if mode != nil {
				was = *mode
			}
			if err := sameMode(c, name, merged, was); err != nil {
				return nil, err
			}
		}
		return merged, nil
	}
	if req.Check {
		var creds map[string]string
		if err := s.tx(r, func(tx pgx.Tx) error {
			creds, err = merge(tx)
			return err
		}); err != nil {
			s.fail(w, r, err)
			return
		}
		m := ""
		if mode != nil {
			m = *mode
		}
		if err := s.testCredentials(ctx, p.TenantID, c, withMode(creds, m)); err != nil {
			s.fail(w, r, fmt.Errorf("%w. Nothing was changed", err))
			return
		}
	}
	subscribes := false
	err = s.tx(r, func(tx pgx.Tx) error {
		merged, err := merge(tx)
		if err != nil {
			return err
		}
		if err := s.Vault.ReplaceCredentialsTx(ctx, tx, p.TenantID, id, merged, p.Actor()); err != nil {
			return err
		}
		if req.Check {
			if subscribes, err = declareConnectionSubscriptions(ctx, tx, p.TenantID, env, c, name, merged); err != nil {
				return err
			}
			if err := remote.RepairConnection(ctx, tx, env, c.Ref(), name); err != nil {
				return err
			}
		}
		return secrets.SetRouteKeysTx(ctx, tx, p.TenantID, id, c.Manifest.RouteKeys(merged))
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if subscribes {
		s.applyConnectionSubscriptions(r)
	}
	w.WriteHeader(http.StatusNoContent)
}

// connectionUse is a deployed workflow whose steps name a connection.
type connectionUse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Environment string    `json:"environment"`
}

// connectionUses lists the deployed workflows in the connection's
// environment with a step or trigger on its connector that names it, or
// names no connection (which the only connection of that connector
// serves). For a payments account (rail) a step on whichever account the
// business has (payments@1, a capability) counts too.
func connectionUses(ctx context.Context, tx pgx.Tx, env, connectorID, name string, rail bool) ([]connectionUse, error) {
	rows, err := tx.Query(ctx, `SELECT w.id, w.name, d.environment FROM deployments d
		JOIN workflows w ON w.id = d.workflow_id
		JOIN workflow_versions wv ON wv.workflow_id = d.workflow_id AND wv.version = d.version
		WHERE d.environment = $1 AND (jsonb_path_exists(wv.definition, '$.** ? (@.connector starts with $c && (@.connection == $n || !exists(@.connection)))', jsonb_build_object('c', $2::text, 'n', $3::text))
			OR $4 AND jsonb_path_exists(wv.definition, '$.** ? ((@.connector starts with "payments@" || exists(@.uses)) && (@.connection == $n || !exists(@.connection)))', jsonb_build_object('n', $3::text)))
		ORDER BY w.name`, env, connectorID+"@", name, rail)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[connectionUse])
}

// connectorUses lists the live workflows with a step on a connector (ref is
// its id and major, "x_acme_ledger@1"): what stops when it is disabled or
// uninstalled.
func connectorUses(ctx context.Context, tx pgx.Tx, ref string) ([]connectionUse, error) {
	rows, err := tx.Query(ctx, `SELECT w.id, w.name, d.environment FROM deployments d
		JOIN workflows w ON w.id = d.workflow_id
		JOIN workflow_versions wv ON wv.workflow_id = d.workflow_id AND wv.version = d.version
		WHERE jsonb_path_exists(wv.definition, '$.** ? (@.connector == $c)', jsonb_build_object('c', $1::text))
		ORDER BY w.name, d.environment`, ref)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[connectionUse])
}

// connectionPays says, in plain words, what of the business takes its
// customers' money through a connection besides its workflows: the live
// forms of its shop, invoices still to be paid, and students' account
// numbers. Only prod's payments accounts have any.
func connectionPays(ctx context.Context, tx pgx.Tx, env, connectorID, name string, rail bool) ([]string, error) {
	out := []string{}
	if env != "prod" || !rail {
		return out, nil
	}
	var forms []string
	var invoices, students int
	// A bare name is Paystack's in a shop's form (storefront.checkoutChannel);
	// an invoice's is whichever payments account has that name.
	if err := tx.QueryRow(ctx, `SELECT
		ARRAY(SELECT a.label FROM storefront_actions a JOIN storefronts s ON s.id = a.storefront_id
			WHERE a.enabled AND a.payment <> 'none' AND s.status = 'published'
			AND CASE WHEN COALESCE(a.options->>'connection', '') LIKE '%/%' THEN a.options->>'connection'
				ELSE 'paystack/' || COALESCE(NULLIF(a.options->>'connection', ''), 'main') END = $1 || '/' || $2
			ORDER BY a.position, a.label),
		(SELECT count(*) FROM customer_invoices i WHERE i.kind = 'invoice' AND i.status <> 'draft' AND i.paid_at IS NULL AND i.voided_at IS NULL
			AND (i.connection = $1 || '/' || $2 OR i.connection = $2 AND ($1 = 'paystack' OR NOT EXISTS (
				SELECT 1 FROM connections c WHERE c.environment = 'prod' AND c.connector = 'paystack' AND c.name = $2 AND c.status = 'active')))),
		(SELECT count(*) FROM school_student_accounts a JOIN school_settings t ON t.tenant_id = a.tenant_id AND t.enabled WHERE a.channel = $1 || '/' || $2 AND a.details IS NOT NULL)`,
		connectorID, name).Scan(&forms, &invoices, &students); err != nil {
		return nil, err
	}
	if len(forms) > 0 {
		out = append(out, "Your shop takes customers' payments through it: "+strings.Join(forms, ", ")+". They stop taking payment online.")
	}
	switch {
	case invoices == 1:
		out = append(out, "1 invoice is still to be paid. The customer can no longer pay it through this.")
	case invoices > 1:
		out = append(out, fmt.Sprintf("%d invoices are still to be paid. Customers can no longer pay them through this.", invoices))
	}
	switch {
	case students == 1:
		out = append(out, "1 student has an account number on it for school fees. Taskiem will not hear of money paid into it.")
	case students > 1:
		out = append(out, fmt.Sprintf("%d students have account numbers on it for school fees. Taskiem will not hear of money paid into them.", students))
	}
	return out, nil
}

// deleteConnection removes a connection. One that a deployed workflow
// names is refused (409 in_use, with the workflows) unless ?force=true;
// one Taskiem keeps (data tables) is refused. An OAuth connection's token
// is also revoked at the provider, best effort, so it stops working there
// too (decision 0034).
func (s *Server) deleteConnection(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, fmt.Errorf("%w: not a connection id", errBadRequest))
		return
	}
	force := r.URL.Query().Get("force") == "true"
	p := principalFrom(r.Context())
	reg, err := s.Registry.For(r.Context(), p.TenantID.String())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	ctx := secrets.WithUse(r.Context(), secrets.Use{Kind: secrets.KindConnection, Purpose: "connection.revoke", Actor: p.Actor()})
	var which string
	payrollOff := false
	// Whether it may be deleted at all comes first: a key limited to
	// another environment, or a connection Taskiem keeps, releases nothing.
	if err := s.tx(r, func(tx pgx.Tx) error {
		var env string
		var managed *string
		err := tx.QueryRow(ctx, `SELECT connector, environment, provisioned_by FROM connections WHERE id = $1`, id).Scan(&which, &env, &managed)
		if errors.Is(err, pgx.ErrNoRows) {
			return secrets.ErrNotFound
		}
		if err != nil {
			return err
		}
		if _, err := envParam(r, env); err != nil {
			return err
		}
		if managed != nil {
			return fmt.Errorf("%w: this connection is kept by Taskiem (%s) and cannot be deleted", errConflict, *managed)
		}
		payrollOff = which == payrollaID && env == "prod"
		return ownsPayrolla(p, which, env, "Only the owner can disconnect Payrolla.")
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	// The connection's own subscriptions go first, while its credentials
	// can still reach the provider (connector/v1 registration: connection).
	if err := s.releaseConnectionSubscriptions(r, reg, id, force); err != nil {
		s.fail(w, r, err)
		return
	}
	var uses []connectionUse
	var pays []string
	var revoke func()
	err = s.tx(r, func(tx pgx.Tx) error {
		var connID, name, env, authType string
		var managed *string
		err := tx.QueryRow(ctx, `SELECT connector, name, environment, auth_type, provisioned_by FROM connections WHERE id = $1`, id).Scan(&connID, &name, &env, &authType, &managed)
		if errors.Is(err, pgx.ErrNoRows) {
			return secrets.ErrNotFound
		}
		if err != nil {
			return err
		}
		if _, err := envParam(r, env); err != nil {
			return err
		}
		if managed != nil {
			return fmt.Errorf("%w: this connection is kept by Taskiem (%s) and cannot be deleted", errConflict, *managed)
		}
		c, _ := connectorByID(reg, connID)
		rail := c != nil && c.Manifest.KindOf() == "rail"
		if uses, err = connectionUses(ctx, tx, env, connID, name, rail); err != nil {
			return err
		}
		if pays, err = connectionPays(ctx, tx, env, connID, name, rail); err != nil {
			return err
		}
		if (len(uses) > 0 || len(pays) > 0) && !force {
			return errConnectionInUse
		}
		if authType == "oauth2" {
			if c, ok := connectorByID(reg, connID); ok && c.Manifest.Auth.OAuth2 != nil && c.Manifest.Auth.OAuth2.RevokeURL != "" {
				creds, err := s.Vault.ConnectionCredentialsTx(ctx, tx, p.TenantID, id)
				if err != nil {
					return err
				}
				if prov, err := s.oauthFor(c, creds[connector.ModeKey]); err == nil && prov.revoke != "" {
					if prov, err := prov.forAccount(c.Manifest, creds); err == nil {
						tenant := p.TenantID
						revoke = func() { s.oauthRevoke(context.WithoutCancel(ctx), tenant, c, prov, oauthToken(c, creds)) }
					}
				}
			}
		}
		return s.Vault.DeleteConnectionTx(ctx, tx, p.TenantID, id, p.Actor(), map[string]any{"force": force, "workflows": len(uses), "ip": clientIP(r)})
	})
	switch {
	case errors.Is(err, errConnectionInUse):
		writeJSON(w, http.StatusConflict, map[string]any{"error": "live workflows or payments use this connection; disconnect with force=true to delete it anyway", "code": "in_use", "workflows": uses, "payments": pays})
		return
	case err != nil:
		s.fail(w, r, err)
		return
	}
	if revoke != nil {
		revoke()
	}
	if payrollOff {
		s.payrollaDisconnectedBy(context.WithoutCancel(ctx), p)
	}
	w.WriteHeader(http.StatusNoContent)
}

var errConnectionInUse = errors.New("connection in use")
