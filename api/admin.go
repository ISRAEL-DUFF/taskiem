package api

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/audit"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/remote"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/schools"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/engine/wd"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

var nameRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,62}$`)

// envParam checks an environment named in a path or query against the
// caller's key scope.
func envParam(r *http.Request, v string) (string, error) {
	return environment(principalFrom(r.Context()), v)
}

// secretEnv is an environment the secrets API may touch: a tenant
// environment in the caller's scope, never a reserved one (_identity, _git,
// _alerts), which hold the platform's own secrets.
func secretEnv(r *http.Request, v string) (string, error) {
	env, err := envParam(r, v)
	if err == nil && !envNameRe.MatchString(env) {
		err = fmt.Errorf("%w: %q is not an environment secrets can be written to", errBadRequest, env)
	}
	return env, err
}

// tenantWide refuses API keys limited to one environment on routes whose
// effect reaches every environment.
func (s *Server) tenantWide(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if p := principalFrom(r.Context()); p.Environment != "" {
			writeErr(w, http.StatusForbidden, "this key is limited to "+p.Environment+"; this reaches every environment")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// --- connections ---

type connectionInfo struct {
	ID          uuid.UUID  `json:"id"`
	Environment string     `json:"environment"`
	Connector   string     `json:"connector"`
	Name        string     `json:"name"`
	AuthType    string     `json:"auth_type"`
	Status      string     `json:"status"`
	ExpiresAt   *time.Time `json:"expires_at"`
	CreatedAt   time.Time  `json:"created_at"`
	LastUsedAt  *time.Time `json:"last_used_at"` // last recorded read of its credentials
	// ProvisionedBy names what made the connection when it was not a
	// person: "taskiem:data_tables" for the data tables project's.
	ProvisionedBy *string `json:"provisioned_by"`
	// Mode is live or test, when the key says which (N2).
	Mode *string `json:"mode"`
	// Platform is "taskiem" for a connection under Taskiem's own client
	// (decision 0052): the business's wallet with Taskiem, no key of its own.
	Platform *string `json:"platform,omitempty"`
	// Remote is the state of the subscriptions Taskiem keeps at the
	// provider through this connection (decision 0021), when there are any.
	Remote *remoteSummary `json:"remote,omitempty" db:"-"`
	// MoneyLogWebhooks are the addresses to set in a rail's dashboard so
	// the money log hears this prod connection's events (decision 0045).
	MoneyLogWebhooks []moneyWebhook `json:"money_log_webhooks,omitempty" db:"-"`
	// Notes are what a prod connection still needs from its service, in
	// plain words: Paystack's Pay with Transfer turned on by its support,
	// until a transfer has been collected (the readiness check says the
	// same for a workflow that collects by transfer).
	Notes []string `json:"notes,omitempty" db:"-"`
}

func (s *Server) listConnections(w http.ResponseWriter, r *http.Request) {
	var out []connectionInfo
	only := principalFrom(r.Context()).Environment // a key limited to one environment sees only it
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT c.id, c.environment, c.connector, c.name, c.auth_type, c.status, c.expires_at, c.created_at,
			(SELECT max(sr.at) FROM secret_reads sr WHERE sr.tenant_id = c.tenant_id AND sr.connection_id = c.id), c.provisioned_by, c.mode, c.platform
			FROM connections c WHERE $1 = '' OR c.environment = $1 ORDER BY c.environment, c.connector, c.name`, only)
		if err != nil {
			return err
		}
		if out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[connectionInfo]); err != nil {
			return err
		}
		for i, c := range out {
			if c.Environment != "prod" || c.Status != "active" || c.Connector != "paystack" {
				continue
			}
			seen, err := transfersSeen(r.Context(), tx, c.Connector, c.Name)
			if err != nil {
				return err
			}
			if !seen {
				out[i].Notes = []string{tr(lang.EN, "ready.paystack_transfer")}
			}
		}
		subs, err := remote.List(r.Context(), tx, `$1 = '' OR environment = $1`, only)
		summarise(out, subs)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	if reg, err := s.Registry.For(r.Context(), p.TenantID.String()); err == nil {
		for i, c := range out {
			if c.Environment == "prod" && c.ProvisionedBy == nil {
				out[i].MoneyLogWebhooks = moneyWebhooks(latestConnector(reg, c.Connector), s.hooksBase(), p.TenantID, c.Name)
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"connections": nonNil(out)})
}

// DefaultConnectionName is what a connection is called when nobody names
// it, and what templates, the AI builder and storefront payments use
// (no-technical-steps N2): one name, so nothing has to match by hand.
const DefaultConnectionName = "main"

// freeConnectionName is main, or main_2, main_3 … when the business
// already has a connection of that name for the service in env.
func freeConnectionName(ctx context.Context, tx pgx.Tx, env, connector string) (string, error) {
	rows, err := tx.Query(ctx, `SELECT name FROM connections WHERE environment = $1 AND connector = $2`, env, connector)
	if err != nil {
		return "", err
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return "", err
	}
	name := DefaultConnectionName
	for i := 2; slices.Contains(names, name); i++ {
		name = fmt.Sprintf("%s_%d", DefaultConnectionName, i)
	}
	return name, nil
}

type connectionReq struct {
	Environment string            `json:"environment"`
	Connector   string            `json:"connector"` // "paystack@1"
	Name        string            `json:"name"`
	Credentials map[string]string `json:"credentials"`
	// Mode is the choice the person made (live or test): when the
	// connector's keys say which they are, a key for the other is refused;
	// when its modes are hosts (iswallet, Payrolla), it is where the
	// connection's calls go.
	Mode string `json:"mode,omitempty"`
	// Check asks the provider first (the connector's test action): a key
	// it refuses is not saved.
	Check bool `json:"check,omitempty"`
}

// createConnection stores a connection's credentials, encrypted. They are
// never returned by the API.
func (s *Server) createConnection(w http.ResponseWriter, r *http.Request) {
	var req connectionReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	env, err := envParam(r, req.Environment)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	reg, err := s.Registry.For(r.Context(), principalFrom(r.Context()).TenantID.String())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	c, ok := reg.Get(req.Connector)
	if !ok {
		s.fail(w, r, fmt.Errorf("%w: connector %q is not available", errBadRequest, req.Connector))
		return
	}
	if err := checkCredentials(c, req.Credentials); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Name == secrets.PlatformName {
		s.fail(w, r, fmt.Errorf("%w: %q is kept for the account Taskiem holds for you: choose another name", errBadRequest, req.Name))
		return
	}
	p := principalFrom(r.Context())
	id, name, made, err := s.saveKeyConnection(r.Context(), p, env, c, req.Name, req.Credentials, req.Mode, req.Check)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	req.Name = name
	out := map[string]any{"id": id, "environment": env, "connector": c.Manifest.ID, "name": req.Name}
	if hooks := connectionWebhooks(c, s.hooksBase(), p.TenantID, env, name, made); len(hooks) > 0 {
		out["webhooks"] = hooks // shown this once: they carry the token Taskiem made
	}
	writeJSON(w, http.StatusCreated, out)
}

// saveKeyConnection checks a connection's keys (their starts, the mode
// chosen, and with check the service itself) and saves it as p, within
// the plan's limit: the web's form, a connect link and the WhatsApp key
// form all save this way. An empty name is the first free one (main).
// made are the values Taskiem made for the connection (generate:
// webhook_token), by field, for the caller to show once in the webhook
// addresses that carry them.
func (s *Server) saveKeyConnection(ctx context.Context, p *Principal, env string, c *connector.Connector, name string, creds map[string]string, chosen string, check bool) (id uuid.UUID, saved string, made map[string]string, err error) {
	if err := ownsPayrolla(p, c.Manifest.ID, env, "Only the owner can connect Payrolla."); err != nil {
		return uuid.Nil, "", nil, err
	}
	if err := refuseMadeFields(c, creds); err != nil {
		return uuid.Nil, "", nil, err
	}
	if err := checkCredentials(c, creds); err != nil {
		return uuid.Nil, "", nil, err
	}
	if err := checkKeys(c, creds, chosen); err != nil {
		return uuid.Nil, "", nil, err
	}
	mode, err := connectionMode(c, creds, chosen)
	if err != nil {
		return uuid.Nil, "", nil, err
	}
	if check {
		if err := s.testCredentials(ctx, p.TenantID, c, withMode(creds, mode)); err != nil {
			return uuid.Nil, "", nil, err
		}
	}
	if creds, made, err = withMadeFields(c, creds); err != nil {
		return uuid.Nil, "", nil, err
	}
	inTx := func(fn func(pgx.Tx) error) error {
		return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, fn)
	}
	if err := inTx(func(tx pgx.Tx) error { return s.checkCount(ctx, tx, p.TenantID, "max_connections") }); err != nil {
		return uuid.Nil, "", nil, err
	}
	subscribes := false
	err = inTx(func(tx pgx.Tx) error {
		var err error
		// Counted again where it is made: the lock the count takes holds
		// until this commits, so connections made at once cannot pass the
		// limit together.
		if err := s.checkCount(ctx, tx, p.TenantID, "max_connections"); err != nil {
			return err
		}
		if name == "" {
			if name, err = freeConnectionName(ctx, tx, env, c.Manifest.ID); err != nil {
				return err
			}
		}
		if id, err = s.Vault.CreateConnectionTx(ctx, tx, p.TenantID, env, c.Manifest.ID, name, c.Manifest.Auth.Type, creds, p.Actor(), ""); err != nil {
			return err
		}
		if err := setConnectionMode(ctx, tx, id, mode); err != nil {
			return err
		}
		if subscribes, err = declareConnectionSubscriptions(ctx, tx, p.TenantID, env, c, name, creds); err != nil {
			return err
		}
		return secrets.SetRouteKeysTx(ctx, tx, p.TenantID, id, c.Manifest.RouteKeys(creds))
	})
	if err != nil {
		var pgErr interface{ SQLState() string }
		if errors.As(err, &pgErr) && pgErr.SQLState() == "23505" {
			err = fmt.Errorf("%w: you already have a connection to %s called %q in %s. Give this one another name", errConflict, c.Manifest.Name, name, env)
		}
		return uuid.Nil, "", nil, err
	}
	// Remote subscriptions that waited for a connection in this
	// environment are tried again now (decision 0021).
	if err := inTx(func(tx pgx.Tx) error { return remote.Retry(ctx, tx, env, c.Ref()) }); err != nil {
		s.Logger.Warn("remote subscriptions: retrying after a new connection", "err", err)
	}
	// A provider whose webhooks Taskiem subscribes per connection is
	// subscribed now: nothing to paste.
	if subscribes && s.Remote != nil {
		rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), remoteWait)
		defer cancel()
		if err := s.Remote.ReconcileTenant(rctx, p.TenantID); err != nil {
			s.Logger.Warn("remote subscriptions: applying a connection's", "err", err)
		}
	}
	return id, name, made, nil
}

// --- secrets (names only; values are write-only) ---

func (s *Server) listSecrets(w http.ResponseWriter, r *http.Request) {
	type secret struct {
		Environment string     `json:"environment"`
		Name        string     `json:"name"`
		CreatedBy   string     `json:"created_by"`
		UpdatedAt   time.Time  `json:"updated_at"`
		LastUsedAt  *time.Time `json:"last_used_at"` // last recorded read for use
		UsedBy      []string   `json:"used_by" db:"-"`
	}
	var out []secret
	only := principalFrom(r.Context()).Environment
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT s.environment, s.name, s.created_by, s.updated_at,
			(SELECT max(sr.at) FROM secret_reads sr WHERE sr.tenant_id = s.tenant_id AND sr.connection_id IS NULL AND sr.environment = s.environment AND sr.name = s.name)
			FROM secrets s WHERE s.name IS NOT NULL AND s.environment NOT LIKE '\_%'
			AND ($1 = '' OR s.environment = $1) ORDER BY s.environment, s.name`, only)
		if err != nil {
			return err
		}
		if out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[secret]); err != nil {
			return err
		}
		used, err := secretsUsed(r.Context(), tx)
		for i := range out {
			out[i].UsedBy = nonNil(used[out[i].Environment+"/"+out[i].Name])
		}
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"secrets": nonNil(out)})
}

var secretRe = regexp.MustCompile(`\bsecrets\.([A-Za-z_][A-Za-z0-9_]*)`)

// secretsUsed are the names of the workflows live in each environment that
// read each secret there ("prod/name"), so that who deletes one knows what
// stops. One read by a worked-out name cannot be told.
func secretsUsed(ctx context.Context, tx pgx.Tx) (map[string][]string, error) {
	out := map[string][]string{}
	rows, err := tx.Query(ctx, `SELECT d.environment, w.name, v.definition::text FROM deployments d JOIN workflows w ON w.id = d.workflow_id
		JOIN workflow_versions v ON v.workflow_id = d.workflow_id AND v.version = d.version
		WHERE v.definition::text LIKE '%secrets.%' ORDER BY w.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var env, name, def string
		if err := rows.Scan(&env, &name, &def); err != nil {
			return nil, err
		}
		for _, m := range secretRe.FindAllStringSubmatch(def, -1) {
			if k := env + "/" + m[1]; !slices.Contains(out[k], name) {
				out[k] = append(out[k], name)
			}
		}
	}
	return out, rows.Err()
}

func (s *Server) putSecret(w http.ResponseWriter, r *http.Request) {
	env, err := secretEnv(r, chi.URLParam(r, "env"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	name := chi.URLParam(r, "name")
	if !nameRe.MatchString(name) {
		s.fail(w, r, fmt.Errorf("%w: secret names are letters, digits and _", errBadRequest))
		return
	}
	var req struct {
		Value string `json:"value"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	// A new secret is counted and written in one transaction, under the
	// count's lock, so secrets made at once cannot pass the limit together.
	if err := s.tx(r, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM secrets WHERE environment = $1 AND name = $2)`, env, name).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			if err := s.checkCount(r.Context(), tx, p.TenantID, "max_secrets"); err != nil {
				return err
			}
		}
		_, err := s.Vault.PutTx(r.Context(), tx, p.TenantID, env, name, []byte(req.Value), p.Actor())
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) deleteSecret(w http.ResponseWriter, r *http.Request) {
	env, err := secretEnv(r, chi.URLParam(r, "env"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	name := chi.URLParam(r, "name")
	if !nameRe.MatchString(name) {
		s.fail(w, r, fmt.Errorf("%w: secret names are letters, digits and _", errBadRequest))
		return
	}
	p := principalFrom(r.Context())
	if err := s.Vault.Delete(r.Context(), p.TenantID, env, name, p.Actor()); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- variables ---

func (s *Server) listVariables(w http.ResponseWriter, r *http.Request) {
	type variable struct {
		Environment string          `json:"environment"`
		Name        string          `json:"name"`
		Value       json.RawMessage `json:"value"`
		UpdatedAt   time.Time       `json:"updated_at"`
	}
	var out []variable
	only := principalFrom(r.Context()).Environment
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT environment, name, value, updated_at FROM variables WHERE $1 = '' OR environment = $1 ORDER BY environment, name`, only)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[variable])
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"variables": nonNil(out)})
}

func (s *Server) putVariable(w http.ResponseWriter, r *http.Request) {
	env, err := envParam(r, chi.URLParam(r, "env"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var req struct {
		Value json.RawMessage `json:"value"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if len(req.Value) == 0 {
		s.fail(w, r, fmt.Errorf("%w: value is required", errBadRequest))
		return
	}
	name := chi.URLParam(r, "name")
	err = s.tx(r, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `INSERT INTO variables (tenant_id, environment, name, value) VALUES ($1, $2, $3, $4)
			ON CONFLICT (tenant_id, environment, name) DO UPDATE SET value = EXCLUDED.value, updated_at = now()`,
			principalFrom(r.Context()).TenantID, env, name, []byte(req.Value)); err != nil {
			var pgErr interface{ SQLState() string }
			if errors.As(err, &pgErr) && pgErr.SQLState() == "23514" {
				return fmt.Errorf("%w: variable names are lower-case letters, digits and _", errBadRequest)
			}
			return err
		}
		return auditTx(r, tx, "variable.write", env+"/"+name, nil)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- egress allow-list ---

var hostRe = regexp.MustCompile(`^(\*\.)?[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)

func (s *Server) listEgress(w http.ResponseWriter, r *http.Request) {
	env, err := envParam(r, r.URL.Query().Get("environment"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	hosts, err := s.Store.EgressHosts(r.Context(), principalFrom(r.Context()).TenantID, env)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var used map[string][]string
	if err := s.tx(r, func(tx pgx.Tx) error {
		used, err = hostsUsed(r.Context(), tx, hosts)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"environment": env, "hosts": nonNil(hosts), "used_by": used})
}

// hostsUsed are the names of the published workflows whose steps name each
// of hosts in an address, so that who takes one off knows what stops. An
// address worked out by a formula, or called from code, cannot be read.
func hostsUsed(ctx context.Context, tx pgx.Tx, hosts []string) (map[string][]string, error) {
	out := map[string][]string{}
	if len(hosts) == 0 {
		return out, nil
	}
	rows, err := tx.Query(ctx, `SELECT w.name, v.definition FROM workflows w JOIN workflow_versions v ON v.workflow_id = w.id AND v.version = w.active_version
		WHERE v.definition::text LIKE '%"http"%' ORDER BY w.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		var doc []byte
		if err := rows.Scan(&name, &doc); err != nil {
			return nil, err
		}
		def, err := wd.Load(doc)
		if err != nil {
			continue //nolint:nilerr // one that no longer loads runs nothing
		}
		def.Walk(func(st *wd.Step) {
			if st.HTTP == nil {
				return
			}
			at := writtenHost(st.HTTP.URL)
			for _, h := range hosts {
				if at != "" && (egress.Policy{Hosts: []string{h}}).Allows(at) && !slices.Contains(out[h], name) {
					out[h] = append(out[h], name)
				}
			}
		})
	}
	return out, rows.Err()
}

// removeEgress answers DELETE /v1/egress/{env}/{host}: the business's
// workflows may not reach the host any more.
func (s *Server) removeEgress(w http.ResponseWriter, r *http.Request) {
	env, err := envParam(r, chi.URLParam(r, "env"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	host, err := url.PathUnescape(chi.URLParam(r, "host"))
	if err != nil || !hostRe.MatchString(host) {
		s.fail(w, r, fmt.Errorf("%w: host must be a lower-case DNS name, optionally starting with \"*.\"", errBadRequest))
		return
	}
	p := principalFrom(r.Context())
	was, err := s.Store.RemoveEgress(r.Context(), p.TenantID, env, host, p.Actor())
	if err == nil && !was {
		err = pgx.ErrNoRows
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) allowEgress(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Environment string `json:"environment"`
		Host        string `json:"host"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	env, err := envParam(r, req.Environment)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !hostRe.MatchString(req.Host) {
		s.fail(w, r, fmt.Errorf("%w: host must be a lower-case DNS name, optionally starting with \"*.\"", errBadRequest))
		return
	}
	p := principalFrom(r.Context())
	if err := s.Store.AllowEgress(r.Context(), p.TenantID, env, req.Host, p.Actor()); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- audit ---

func (s *Server) listAudit(w http.ResponseWriter, r *http.Request) {
	type entry struct {
		Seq       int64           `json:"seq"`
		ActorType string          `json:"actor_type"`
		ActorID   string          `json:"actor_id"`
		ActorName string          `json:"actor_name,omitempty"`
		Action    string          `json:"action"`
		Target    string          `json:"target"`
		Detail    json.RawMessage `json:"detail"`
		At        time.Time       `json:"at"`
	}
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	before, _ := strconv.ParseInt(q.Get("before"), 10, 64)
	if before <= 0 {
		before = 1 << 62
	}
	var out []entry
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT a.chain_seq, a.actor_type, a.actor_id, COALESCE(u.name, ''), a.action, a.target, a.detail, a.at FROM audit_log a
			LEFT JOIN users u ON a.actor_type = 'user' AND u.id::text = a.actor_id
			WHERE a.chain_seq < $1 AND ($2 = '' OR position(lower($2) in a.action) > 0) ORDER BY a.chain_seq DESC LIMIT $3`, before, strings.TrimSpace(q.Get("action")), limit)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[entry])
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": nonNil(out)})
}

// verifyAudit checks the tenant's hash chain end to end.
func (s *Server) verifyAudit(w http.ResponseWriter, r *http.Request) {
	var broken *int64
	err := s.tx(r, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT taskiem_audit_verify($1)`, principalFrom(r.Context()).TenantID).Scan(&broken)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"intact": broken == nil, "first_broken_seq": broken})
}

// exportAudit streams the tenant's chain as JSON lines for the offline
// verifier (`taskiem audit verify FILE`).
func (s *Server) exportAudit(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Content-Disposition", `attachment; filename="audit-`+p.TenantID.String()+`.jsonl"`)
	err := s.tx(r, func(tx pgx.Tx) error {
		if err := auditTx(r, tx, "audit.export", p.TenantID.String(), nil); err != nil {
			return err
		}
		return audit.Export(r.Context(), tx, p.TenantID.String(), w)
	})
	if err != nil {
		s.Logger.Error("audit export failed", "err", err)
	}
}

// --- erasure ---

type eraseReq struct {
	Subject  string `json:"subject,omitempty"`
	Category string `json:"category,omitempty"`
	Value    any    `json:"value,omitempty"`
	// CancelRuns cancels the runs in flight that hold the subject, then
	// erases; without it such runs refuse the erasure (spec 9.4).
	CancelRuns bool `json:"cancel_runs,omitempty"`
	stepUpProof
}

// tellErased tells the people who chat with the business in the app that it
// erased what it kept of them, on their devices: their chat with it is
// closed and their orders with it leave their list, which nothing else says.
func (s *Server) tellErased(ctx context.Context, tenant uuid.UUID, subjects []string) {
	if len(subjects) == 0 {
		return
	}
	var name string
	var people []uuid.UUID
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&name); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT DISTINCT person_id FROM customer_conversations WHERE tenant_id = $1 AND line = 'app' AND subject_id = ANY ($2) AND person_id IS NOT NULL`, tenant, subjects)
		if err != nil {
			return err
		}
		people, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		return err
	})
	if err != nil {
		s.Logger.Warn("erasure: telling the customer", "tenant", tenant, "err", err)
		return
	}
	for _, person := range people {
		s.tellYou(ctx, person, whatsapp.SafeText(name)+" erased your details", "Your chat with it is closed, and its orders are no longer in your list. If it still owes you an order, call it.", "/you/settings/privacy", "erased:"+tenant.String())
	}
}

// runsHolding lists up to 50 of the tenant's runs in flight whose history
// holds an envelope of one of the subjects (subject ids are long and
// distinct, so finding the id in an event's payload is finding the
// envelope). An event kept out of line (payload_ref, a content hash in
// object storage, spec 4.9) cannot be searched here, so a run with one
// counts as holding the subject: erasing waits for it or cancels it.
func (s *Server) runsHolding(r *http.Request, subjects []string) ([]uuid.UUID, error) {
	quoted := make([]string, len(subjects))
	for i, x := range subjects {
		quoted[i] = `"` + x + `"`
	}
	var ids []uuid.UUID
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT r.id FROM runs r
			WHERE r.tenant_id = $1 AND r.status NOT IN ('completed', 'failed', 'cancelled')
			  AND EXISTS (SELECT 1 FROM run_events e WHERE e.run_id = r.id
			    AND (e.payload_ref IS NOT NULL OR EXISTS (SELECT 1 FROM unnest($2::text[]) q WHERE strpos(e.payload::text, q) > 0)))
			ORDER BY r.started_at LIMIT 50`, principalFrom(r.Context()).TenantID, quoted)
		if err != nil {
			return err
		}
		ids, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		return err
	})
	return ids, err
}

// erase destroys a data subject's key (NDPA erasure, spec 9.4), named
// either by subject id or by the identifying value and its category.
// Every sealed copy of their data becomes unreadable. It cannot be undone.
func (s *Server) erase(w http.ResponseWriter, r *http.Request) {
	var req eraseReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	subject := req.Subject
	subjects := []string{subject}
	// Free text ("other") is no one's: it is sealed under one subject for
	// the whole organisation (pii.Unattributed), and under the people it
	// names. Erasing that subject would erase every such text.
	if req.Category == "other" {
		s.fail(w, r, fmt.Errorf("%w: free text is not a person: erase the people it names", errBadRequest))
		return
	}
	if subject != "" {
		shared, err := s.Vault.SubjectFor(r.Context(), p.TenantID, "other", "")
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if subject == shared {
			s.fail(w, r, fmt.Errorf("%w: this subject holds the organisation's free text, not a person: erase the people it names", errBadRequest))
			return
		}
	}
	if subject == "" {
		if req.Category == "" || req.Value == nil {
			s.fail(w, r, fmt.Errorf("%w: give subject, or category and value", errBadRequest))
			return
		}
		// The person as they are sealed now, and under the ways the value
		// was written before subject ids were canonical.
		var err error
		if subjects, err = s.Vault.SubjectsFor(r.Context(), p.TenantID, req.Category, req.Value); err != nil {
			s.fail(w, r, err)
			return
		}
		subject = subjects[0]
	}
	// Never under a running workflow (spec 9.4): runs in flight holding the
	// subject finish first, or are cancelled with the erasure.
	active, err := s.runsHolding(r, subjects)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if len(active) > 0 && !req.CancelRuns {
		writeJSON(w, http.StatusConflict, map[string]any{"error": "runs in flight hold this person's data: let them finish, or erase with cancel_runs to cancel them",
			"code": "runs_in_flight", "runs": active})
		return
	}
	// Erasure cannot be undone: a person confirms it, for this subject, with
	// a passkey or authenticator code (Atlas part D findings).
	if _, ok := s.personStepUp(w, r, req.stepUpProof, "pii.erase", subject, "erasures", "erasing personal data"); !ok {
		return
	}
	for _, id := range active {
		ref := runtime.RunRef{ID: id, TenantID: p.TenantID}
		// Ended now, not reversed: a reversal would keep the run going
		// on the data being erased.
		if err := s.Store.CancelRun(r.Context(), ref, p.Actor(), false); err != nil {
			s.fail(w, r, err)
			return
		}
		if err := s.tx(r, func(tx pgx.Tx) error {
			return auditTx(r, tx, "run.cancel", "run:"+id.String(), map[string]any{"reverse": false, "for": "pii.erase"})
		}); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	if len(active) > 0 {
		// One started since, or more than were listed: not yet.
		if still, err := s.runsHolding(r, subjects); err != nil || len(still) > 0 {
			if err == nil {
				writeJSON(w, http.StatusConflict, map[string]any{"error": "more runs in flight hold this person's data: try again",
					"code": "runs_in_flight", "runs": still})
				return
			}
			s.fail(w, r, err)
			return
		}
	}
	erased := []string{}
	for _, x := range subjects {
		err := s.Vault.Erase(r.Context(), p.TenantID, x, p.Actor())
		if errors.Is(err, secrets.ErrNotFound) {
			continue // that form of the value was never sealed, or is erased already
		}
		if err != nil {
			s.fail(w, r, err)
			return
		}
		erased = append(erased, x)
	}
	// The business's saved things holding the phone or email (saved
	// objects: a person, a place, a field of its own kind), which are kept
	// plain, not sealed under the subject: let go with what they held.
	scrubbed, err := s.eraseSavedContacts(r, req.Category, req.Value)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// A customer's answers waiting to go back to their WhatsApp number
	// (made tools T5) hold the number plain: they go too.
	watched, err := s.eraseCustomerToolWatches(r, req.Category, req.Value)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	scrubbed += watched
	// A student's report cards keep their public check's view, which the
	// code on the paper card opens, and a family copy: they go too.
	var cards int
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		cards, err = schools.ForgetCards(r.Context(), tx, subjects)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	scrubbed += cards
	if len(erased) == 0 && scrubbed == 0 {
		s.fail(w, r, fmt.Errorf("%w: no such subject, or already erased", secrets.ErrNotFound))
		return
	}
	// The business's copies of the files they sent or were sent in the
	// app, which are not sealed but kept in its storage, go with them.
	if err := s.eraseChatFiles(r.Context(), p.TenantID, erased); err != nil {
		s.Logger.Warn("erasure: the customer's chat files", "tenant", p.TenantID, "err", err)
	}
	// A customer's app and WhatsApp lines are parted: each keeps its own
	// erasure, and nothing more crosses between them (§11).
	if err := s.partErasedLines(r.Context(), p.TenantID, erased); err != nil {
		s.Logger.Warn("erasure: the customer's lines", "tenant", p.TenantID, "err", err)
	}
	s.background(r.Context(), "an erased customer told", func(ctx context.Context) { s.tellErased(ctx, p.TenantID, erased) })

	writeJSON(w, http.StatusOK, map[string]any{"subject": subject, "erased": true, "subjects": erased, "saved": scrubbed})
}

// listAnchors returns the tenant's signed audit-chain anchors and the key
// they verify with. With an export, they let an auditor show the chain was
// not rewritten after each anchor: taskiem audit verify --anchors.
func (s *Server) listAnchors(w http.ResponseWriter, r *http.Request) {
	var out []audit.Anchor
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, err = audit.ListAnchors(r.Context(), tx)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	resp := map[string]any{"anchors": nonNil(out)}
	if s.AnchorKey != nil {
		resp["public_key"] = base64.StdEncoding.EncodeToString(s.AnchorKey)
		resp["key_id"] = audit.KeyID(s.AnchorKey)
	}
	// Every key an anchor may be signed with: the current one first, then
	// the retired ones.
	if keys := s.anchorKeys(); len(keys) > 0 {
		all := make([]string, len(keys))
		for i, k := range keys {
			all[i] = base64.StdEncoding.EncodeToString(k)
		}
		resp["public_keys"] = all
	}
	writeJSON(w, http.StatusOK, resp)
}

// checkKeys checks pasted values against the manifest's prefixes, for the
// mode chosen, in plain words (no-technical-steps N2).
func checkKeys(c *connector.Connector, creds map[string]string, mode string) error {
	for _, f := range c.Manifest.Auth.Fields {
		if err := f.CheckValue(creds[f.Key], mode); err != nil {
			return fmt.Errorf("%w: %w", errBadRequest, err)
		}
	}
	return nil
}

// connectionMode is the mode a new connection is in. Where the
// connector's keys say it (sk_test_), the keys decide. Where its modes are
// hosts (iswallet, Payrolla: connector/v1 rule 17), it is the mode chosen,
// one this deployment has an address for; left out, the connection is
// made as before modes, and its calls go to the connector's base URL.
func connectionMode(c *connector.Connector, creds map[string]string, chosen string) (string, error) {
	if len(c.Manifest.Auth.HostModes) == 0 {
		return c.Manifest.Auth.ModeOf(creds), nil
	}
	if chosen == "" {
		return "", nil
	}
	for _, h := range c.Manifest.Auth.HostModes {
		if h.Mode != chosen {
			continue
		}
		if _, ok := c.Manifest.ModeURL(chosen); !ok {
			return "", fmt.Errorf("%w: %s %s is not set up on this Taskiem yet: whoever runs it gives it the address first", errBadRequest, c.Manifest.Name, strings.ToLower(h.Label))
		}
		return chosen, nil
	}
	return "", fmt.Errorf("%w: %s has no mode %q", errBadRequest, c.Manifest.Name, chosen)
}

// withMode is credentials with the mode a connection would have, as the
// vault hands them out, so a check before saving reaches that mode's host.
func withMode(creds map[string]string, mode string) map[string]string {
	if mode == "" {
		return creds
	}
	out := make(map[string]string, len(creds)+1)
	for k, v := range creds {
		out[k] = v
	}
	out[connector.ModeKey] = mode
	return out
}

func setConnectionMode(ctx context.Context, tx pgx.Tx, id uuid.UUID, mode string) error {
	if mode == "" {
		return nil
	}
	_, err := tx.Exec(ctx, `UPDATE connections SET mode = $2 WHERE id = $1`, id, mode)
	return err
}

// testCredentials runs the connector's test action with credentials not
// saved yet, through the egress guard: a key the provider refuses is
// answered in plain words.
func (s *Server) testCredentials(ctx context.Context, tenant uuid.UUID, c *connector.Connector, creds map[string]string) error {
	if c.Manifest.Auth.Test == nil {
		return nil
	}
	action, ok := c.Actions[c.Manifest.Auth.Test.Action]
	if !ok {
		return nil
	}
	g := s.Egress
	if g == nil {
		g = &egress.Guard{Logger: s.Logger}
	}
	hc := g.Client(egress.Policy{Tenant: tenant.String(), Hosts: c.Manifest.HostsFor(creds), Purpose: "connector:" + c.Manifest.ID}, 20*time.Second)
	tctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	if _, err := action.Execute(tctx, connector.Request{Input: map[string]any{}, Credentials: creds, HTTP: hc, Logger: s.Logger, Attempt: 1}); err != nil {
		if msg := err.Error(); strings.Contains(msg, "host_key") && strings.Contains(msg, "The server presented") {
			// SFTP, before the server is trusted: nothing was sent, and the
			// key it showed is what the person checks and puts in the box.
			return fmt.Errorf("%w: %s", errBadRequest, strings.NewReplacer("sftp: the connection has no host_key", "The Server host key box is empty", "set host_key to", "put this in the Server host key box", "sftp: ", "").Replace(msg))
		}
		return fmt.Errorf("%w: %s did not accept these details. Check you copied the whole value from the right page, then try again", errBadRequest, c.Manifest.Name)
	}
	return nil
}

// checkConnection answers POST /v1/connections/check: the same checks as
// saving, without saving, as a key is pasted.
func (s *Server) checkConnection(w http.ResponseWriter, r *http.Request) {
	var req connectionReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	reg, err := s.Registry.For(r.Context(), p.TenantID.String())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	c, ok := reg.Get(req.Connector)
	if !ok {
		s.fail(w, r, fmt.Errorf("%w: connector %q is not available", errBadRequest, req.Connector))
		return
	}
	if err := checkCredentials(c, req.Credentials); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := checkKeys(c, req.Credentials, req.Mode); err != nil {
		s.fail(w, r, err)
		return
	}
	mode, err := connectionMode(c, req.Credentials, req.Mode)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.testCredentials(r.Context(), p.TenantID, c, withMode(req.Credentials, mode)); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// checkSavedConnection answers POST /v1/connections/{id}/check: the
// connector's own check with the saved credentials, in plain words, and,
// for a rail that lists the partners issuing account numbers (iswallet's
// list_providers), those that can issue permanent ones in naira.
func (s *Server) checkSavedConnection(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, fmt.Errorf("%w: not a connection id", errBadRequest))
		return
	}
	p := principalFrom(r.Context())
	reg, err := s.Registry.For(r.Context(), p.TenantID.String())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	ctx := secrets.WithUse(r.Context(), secrets.Use{Kind: secrets.KindConnection, Purpose: "connection.check", Actor: p.Actor()})
	var c *connector.Connector
	var creds map[string]string
	subscribes := false
	err = s.tx(r, func(tx pgx.Tx) error {
		var connID, env string
		err := tx.QueryRow(ctx, `SELECT connector, environment FROM connections WHERE id = $1`, id).Scan(&connID, &env)
		if errors.Is(err, pgx.ErrNoRows) {
			return secrets.ErrNotFound
		}
		if err != nil {
			return err
		}
		if _, err := envParam(r, env); err != nil {
			return err
		}
		var ok bool
		if c, ok = connectorByID(reg, connID); !ok {
			return fmt.Errorf("%w: connector %s is no longer available", errConflict, connID)
		}
		if creds, err = s.Vault.ConnectionCredentialsTx(ctx, tx, p.TenantID, id); err != nil {
			return err
		}
		// Checking also repairs the connection's own subscriptions (and
		// makes them for a connection made before Taskiem subscribed).
		// Not under Taskiem's own client, whose one subscription carries
		// every business's events (decision 0052).
		var name string
		var platform *string
		if err := tx.QueryRow(ctx, `SELECT name, platform FROM connections WHERE id = $1`, id).Scan(&name, &platform); err != nil {
			return err
		}
		if platform != nil {
			return nil
		}
		subscribes, err = declareConnectionSubscriptions(ctx, tx, p.TenantID, env, c, name, creds)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if subscribes {
		s.applyConnectionSubscriptions(r)
	}
	out := map[string]any{"ok": true}
	if c.Manifest.Auth.Test == nil {
		out["message"] = c.Manifest.Name + " has no check of its own: a step that uses it is the test."
		writeJSON(w, http.StatusOK, out)
		return
	}
	action, ok := c.Actions[c.Manifest.Auth.Test.Action]
	if !ok {
		writeJSON(w, http.StatusOK, out)
		return
	}
	g := s.Egress
	if g == nil {
		g = &egress.Guard{Logger: s.Logger}
	}
	hc := g.Client(egress.Policy{Tenant: p.TenantID.String(), Hosts: c.Manifest.HostsFor(creds), Purpose: "connector:" + c.Manifest.ID}, 20*time.Second)
	tctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	res, err := action.Execute(tctx, connector.Request{Input: map[string]any{}, Credentials: creds, HTTP: hc, Logger: s.Logger, Attempt: 1})
	if err != nil {
		out["ok"] = false
		out["message"] = c.Manifest.Name + " did not accept this connection's details: " + plainConnectorError(err)
		writeJSON(w, http.StatusOK, out)
		return
	}
	out["message"] = c.Manifest.Name + " accepts this connection's details."
	if partners := issuingPartners(res.Output); partners != nil {
		out["partners"] = partners
	}
	writeJSON(w, http.StatusOK, out)
}

// issuingPartners are the partners a providers listing says can issue
// permanent account numbers in naira; nil when the output is not one.
func issuingPartners(output any) []string {
	m, _ := output.(map[string]any)
	list, ok := m["providers"].([]any)
	if !ok {
		return nil
	}
	out := []string{}
	for _, x := range list {
		p, _ := x.(map[string]any)
		code, _ := p["code"].(string)
		permanent, _ := p["permanent"].(bool)
		curs, _ := p["currencies"].([]any)
		if code != "" && permanent && slices.Contains(curs, any("NGN")) {
			out = append(out, code)
		}
	}
	return out
}

// plainConnectorError is a connector's error without the engine's
// classification at its end.
func plainConnectorError(err error) string {
	m := err.Error()
	for _, k := range []error{effects.ErrFatal, effects.ErrRetryable, effects.ErrUnknownOutcome, effects.ErrIndeterminate, effects.ErrNotSent} {
		m = strings.ReplaceAll(m, ": "+k.Error(), "")
	}
	if len(m) > 300 {
		m = m[:300]
	}
	return m
}

// listConnectionNames answers GET /v1/connection-names: the business's
// connections by service, name, environment and status only, for the
// pickers wherever a step or template names a connection (workflow.read;
// the Connections page itself needs connection.manage).
func (s *Server) listConnectionNames(w http.ResponseWriter, r *http.Request) {
	type conn struct {
		Connector   string `json:"connector"`
		Name        string `json:"name"`
		Environment string `json:"environment"`
		Status      string `json:"status"`
		// Mode is live or test, when the key says.
		Mode *string `json:"mode"`
	}
	var out []conn
	connector := r.URL.Query().Get("connector")
	if i := strings.IndexByte(connector, '@'); i > 0 {
		connector = connector[:i]
	}
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT connector, name, environment, status, mode FROM connections
			WHERE ($1 = '' OR connector = $1) AND environment NOT LIKE '\_%' ORDER BY connector, environment DESC, name LIMIT 500`, connector)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[conn])
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"connections": nonNil(out)})
}

// anchorKeys are the keys an anchor may be signed with: the current one,
// then the retired ones.
func (s *Server) anchorKeys() []ed25519.PublicKey {
	var keys []ed25519.PublicKey
	if s.AnchorKey != nil {
		keys = append(keys, s.AnchorKey)
	}
	return append(keys, s.RetiredAnchorKeys...)
}
