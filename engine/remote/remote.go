// Package remote keeps providers' subscriptions in step with deployed
// workflows, for connector triggers registered remotely (decision 0021,
// connector/v1 registration: remote): a Xenibase webhook pointed at
// Taskiem's ingest URL, for example.
//
// The lifecycle has two halves. Deploying records intent: the deploying
// transaction (ingest.SyncEnvironments) declares what the provider should
// hold, or that a subscription should go, in remote_subscriptions, before
// anything is sent. The Reconciler then makes the provider agree: it
// creates the subscription (keeping the secret the provider returns in the
// vault), updates and repairs it on a redeploy, deletes it when the
// workflow leaves the environment, and checks its health. Every call is
// retried until it succeeds, so a crash anywhere leaves a row that the
// next pass finishes. A subscription is named after its row
// ("taskiem-<id>"), so one created just before a crash is found and
// adopted rather than left behind, and the row is deleted only once the
// provider's subscription is gone.
package remote

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/secrets"
)

// SecretEnv is the vault environment holding subscriptions' signing
// secrets: a platform environment, never listed to the tenant.
const SecretEnv = "_remote"

// SecretName is the vault name of a subscription's signing secret.
func SecretName(id uuid.UUID) string { return "sub_" + strings.ReplaceAll(id.String(), "-", "") }

// Name is the provider-side name of a subscription: Taskiem's tag, by
// which it is found again.
func Name(id uuid.UUID) string { return "taskiem-" + id.String() }

// Declaration is a remote trigger a deployment wants.
type Declaration struct {
	Connector  string // "xenibase@1"
	Trigger    string
	Connection string // "" for the only active connection
	Events     []string
	Options    map[string]any
}

// Declare records, in the deploying transaction, that wf's version in env
// wants d at the provider. A live subscription for the same connector,
// trigger and connection is kept and marked to be applied again (which
// also repairs it); any other is marked to be removed and a new one is
// recorded. Nothing is sent here.
func Declare(ctx context.Context, tx pgx.Tx, tenant, wf uuid.UUID, env string, version int, d Declaration) (uuid.UUID, error) {
	opts, err := json.Marshal(nonNilMap(d.Options))
	if err != nil {
		return uuid.Nil, err
	}
	events := d.Events
	if events == nil {
		events = []string{}
	}
	var id uuid.UUID
	var conn, trig string
	var connection *string
	err = tx.QueryRow(ctx, `SELECT id, connector, trigger_name, connection FROM remote_subscriptions
		WHERE workflow_id = $1 AND environment = $2 AND desired = 'present' FOR UPDATE`, wf, env).Scan(&id, &conn, &trig, &connection)
	switch {
	case err == nil && conn == d.Connector && trig == d.Trigger && deref(connection) == d.Connection:
		_, err = tx.Exec(ctx, `UPDATE remote_subscriptions SET version = $2, events = $3, options = $4, applied_hash = NULL,
			next_attempt_at = now(), attempts = 0, updated_at = now() WHERE id = $1`, id, version, events, opts)
		return id, err
	case err == nil:
		if err := release(ctx, tx, `id = $1`, id); err != nil {
			return uuid.Nil, err
		}
	case !errors.Is(err, pgx.ErrNoRows):
		return uuid.Nil, err
	}
	id = uuid.Must(uuid.NewV7())
	_, err = tx.Exec(ctx, `INSERT INTO remote_subscriptions (id, tenant_id, workflow_id, environment, connector, trigger_name, connection, version, events, options, desired, next_attempt_at)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), $8, $9, $10, 'present', now())`, id, tenant, wf, env, d.Connector, d.Trigger, d.Connection, version, events, opts)
	return id, err
}

// Release records, in the transaction that removes wf's triggers from envs
// (a redeploy without a remote trigger, an undeploy), that their
// subscriptions should be deleted at the provider.
func Release(ctx context.Context, tx pgx.Tx, wf uuid.UUID, envs []string) error {
	return release(ctx, tx, `workflow_id = $1 AND environment = ANY ($2)`, wf, envs)
}

func release(ctx context.Context, tx pgx.Tx, where string, args ...any) error {
	_, err := tx.Exec(ctx, `UPDATE remote_subscriptions SET desired = 'absent', next_attempt_at = now(), attempts = 0, updated_at = now()
		WHERE desired = 'present' AND `+where, args...)
	return err
}

// Repair marks wf's live subscriptions to be applied again, in every
// environment: republishing a version puts back a webhook someone paused,
// broke or deleted at the provider. So are the connections' subscriptions
// its deployed connector triggers use (a Telegram bot's webhook).
func Repair(ctx context.Context, tx pgx.Tx, wf uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE remote_subscriptions SET applied_hash = NULL, next_attempt_at = now(), attempts = 0, updated_at = now()
		WHERE desired = 'present' AND (workflow_id = $1 OR workflow_id IS NULL AND EXISTS (SELECT 1 FROM triggers t
			WHERE t.workflow_id = $1 AND t.type = 'connector_event' AND t.environment = remote_subscriptions.environment
			  AND t.connector = remote_subscriptions.connector AND t.trigger_name = remote_subscriptions.trigger_name
			  AND (t.connection IS NULL OR t.connection = remote_subscriptions.connection)))`, wf)
	return err
}

// DeclareConnection records, in the transaction that makes or checks a
// connection, that the connection holds trigger's subscription at the
// provider in env, for every event the trigger sends (connector/v1
// registration: connection). One live already is kept, marked to be
// applied again (which also repairs it). Nothing is sent here.
func DeclareConnection(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, env, connector, trigger, connection string, events []string) (uuid.UUID, error) {
	if events == nil {
		events = []string{}
	}
	var id uuid.UUID
	err := tx.QueryRow(ctx, `UPDATE remote_subscriptions SET events = $6, applied_hash = NULL, next_attempt_at = now(), attempts = 0, updated_at = now()
		WHERE tenant_id = $1 AND environment = $2 AND connector = $3 AND trigger_name = $4 AND COALESCE(connection, '') = $5
		  AND workflow_id IS NULL AND desired = 'present' RETURNING id`, tenant, env, connector, trigger, connection, events).Scan(&id)
	if err == nil || !errors.Is(err, pgx.ErrNoRows) {
		return id, err
	}
	id = uuid.Must(uuid.NewV7())
	_, err = tx.Exec(ctx, `INSERT INTO remote_subscriptions (id, tenant_id, workflow_id, environment, connector, trigger_name, connection, version, events, options, desired, next_attempt_at)
		VALUES ($1, $2, NULL, $3, $4, $5, NULLIF($6, ''), 0, $7, '{}', 'present', now())`, id, tenant, env, connector, trigger, connection, events)
	return id, err
}

// DeclareInUse records, in the transaction that deploys a workflow whose
// trigger is registered per connection while used (connector/v1
// registration: connection_when_used), that the connection holds the
// trigger's subscription in env. connection is the trigger's; when it
// names none, the environment's only active connection of the connector
// is meant. With none or several, the subscription names no connection
// and fails as an unnamed step does ("no active connection", "several
// connections") until a deploy finds exactly one or the connection is
// made. A subscription naming no connection is released once one naming
// the only connection is declared, so a bot never holds two. One live is
// kept and applied again (which repairs it). Nothing is sent here.
func DeclareInUse(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, env, ref, trigger, connection string, events []string) (uuid.UUID, error) {
	id, _, _ := strings.Cut(ref, "@")
	rows, err := tx.Query(ctx, `SELECT name FROM connections WHERE tenant_id = $1 AND environment = $2 AND connector = $3 AND status = 'active' ORDER BY name`, tenant, env, id)
	if err != nil {
		return uuid.Nil, err
	}
	active, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return uuid.Nil, err
	}
	if connection == "" && len(active) == 1 {
		connection = active[0]
	}
	if connection != "" && len(active) == 1 && active[0] == connection {
		if err := release(ctx, tx, `workflow_id IS NULL AND environment = $1 AND connector = $2 AND trigger_name = $3 AND connection IS NULL`, env, ref, trigger); err != nil {
			return uuid.Nil, err
		}
	}
	return DeclareConnection(ctx, tx, tenant, env, ref, trigger, connection, events)
}

// CheckUse records, in the transaction that takes a workflow's
// connector_event trigger out of env (an undeploy, a redeploy), that the
// connections' subscriptions to that trigger are to be checked now: the
// reconciler releases a connection_when_used one that no deployed
// workflow uses any more. Nothing else changes.
func CheckUse(ctx context.Context, tx pgx.Tx, env, connector, trigger string) error {
	_, err := tx.Exec(ctx, `UPDATE remote_subscriptions SET checked_at = NULL,
		next_attempt_at = CASE WHEN remote_id IS NULL THEN now() ELSE next_attempt_at END
		WHERE workflow_id IS NULL AND desired = 'present' AND environment = $1 AND connector = $2 AND trigger_name = $3`, env, connector, trigger)
	return err
}

// inUse holds when a deployed workflow in a connection subscription's
// environment starts on its trigger with its connection, or with none
// named (which may mean it).
const inUse = `EXISTS (SELECT 1 FROM triggers t WHERE t.type = 'connector_event' AND t.environment = remote_subscriptions.environment
	AND t.connector = remote_subscriptions.connector AND t.trigger_name = remote_subscriptions.trigger_name
	AND (t.connection IS NULL OR t.connection = remote_subscriptions.connection))`

// RepairConnectionTrigger marks the live subscriptions a connection holds to a
// connection_when_used trigger in env to be applied again, when checking
// or saving it: it never declares one, since only a deployment does. A
// subscription declared naming no connection is tried again too: this may
// be the connection it waited for. It reports whether there was one.
func RepairConnectionTrigger(ctx context.Context, tx pgx.Tx, env, connector, trigger, connection string) (bool, error) {
	tag, err := tx.Exec(ctx, `UPDATE remote_subscriptions SET applied_hash = NULL, next_attempt_at = now(), attempts = 0, updated_at = now()
		WHERE workflow_id IS NULL AND desired = 'present' AND environment = $1 AND connector = $2 AND trigger_name = $3
		  AND (connection = $4 OR connection IS NULL)`, env, connector, trigger, connection)
	return tag.RowsAffected() > 0, err
}

// ReleaseUnnamed records, in the transaction that removes connection,
// that a connection_when_used subscription declared naming no connection
// goes too when it could only have meant this one (no other active
// connection of the connector in env).
func ReleaseUnnamed(ctx context.Context, tx pgx.Tx, env, ref, trigger, connection string) error {
	id, _, _ := strings.Cut(ref, "@")
	return release(ctx, tx, `workflow_id IS NULL AND environment = $1 AND connector = $2 AND trigger_name = $3 AND connection IS NULL
		AND NOT EXISTS (SELECT 1 FROM connections c WHERE c.environment = $1 AND c.connector = $4 AND c.status = 'active' AND c.name <> $5)`,
		env, ref, trigger, id, connection)
}

// ReleaseConnection records, in the transaction that removes a
// connection, that its subscriptions should be deleted at the provider.
func ReleaseConnection(ctx context.Context, tx pgx.Tx, env, connector, connection string) error {
	return release(ctx, tx, `workflow_id IS NULL AND environment = $1 AND connector = $2 AND COALESCE(connection, '') = $3`, env, connector, connection)
}

// RepairConnection marks every live subscription made through a
// connection (its own, and the workflows' that name it or name none) to be
// applied again: the connection now holds other credentials (Payrolla,
// reconnected from a key to OAuth tokens: subscriptions belong to the key
// that made them, so they are made again with the new tokens).
func RepairConnection(ctx context.Context, tx pgx.Tx, env, connector, connection string) error {
	_, err := tx.Exec(ctx, `UPDATE remote_subscriptions SET applied_hash = NULL, next_attempt_at = now(), attempts = 0, updated_at = now()
		WHERE environment = $1 AND connector = $2 AND (connection IS NULL OR connection = $3) AND desired = 'present'`, env, connector, connection)
	return err
}

// Retry makes a connector's failed subscriptions in env due now (a
// connection was just added, so the refusal may be gone).
func Retry(ctx context.Context, tx pgx.Tx, env, connector string) error {
	_, err := tx.Exec(ctx, `UPDATE remote_subscriptions SET next_attempt_at = now(), attempts = 0
		WHERE environment = $1 AND connector = $2 AND state = 'failed'`, env, connector)
	return err
}

// Status is a subscription as people see it (no secret, no provider token).
type Status struct {
	ID uuid.UUID `json:"id"`
	// WorkflowID is nil for a connection's own subscription.
	WorkflowID   *uuid.UUID `json:"workflow_id"`
	Environment  string     `json:"environment"`
	Connector    string     `json:"connector"`
	Trigger      string     `json:"trigger"`
	Connection   *string    `json:"connection"`
	Desired      string     `json:"desired"`
	State        string     `json:"state"`
	RemoteID     *string    `json:"remote_id"`
	RemoteStatus *string    `json:"remote_status"`
	StatusReason *string    `json:"status_reason"`
	LastError    *string    `json:"last_error"`
	Attempts     int        `json:"attempts"`
	NextAttempt  *time.Time `json:"next_attempt_at"`
	CheckedAt    *time.Time `json:"checked_at"`
	LastTestAt   *time.Time `json:"last_test_at"`
	// Health sums it up: ok, pending, removing, failed, or the provider's
	// failing, paused, broken or missing.
	Health string `json:"health"`
}

func (s *Status) summarise() {
	switch {
	case s.Desired == "absent":
		s.Health = "removing"
	case s.State == "failed":
		s.Health = "failed"
	case s.RemoteStatus != nil && *s.RemoteStatus != connector.RemoteHealthy:
		s.Health = *s.RemoteStatus
	case s.State == "pending":
		s.Health = "pending"
	default:
		s.Health = "ok"
	}
}

const statusCols = `id, workflow_id, environment, connector, trigger_name, connection, desired, state, remote_id, remote_status,
	status_reason, last_error, attempts, next_attempt_at, checked_at, last_test_at`

// List returns the tenant's subscriptions matching where (on
// remote_subscriptions), in a transaction scoped to the tenant.
func List(ctx context.Context, tx pgx.Tx, where string, args ...any) ([]Status, error) {
	q := `SELECT ` + statusCols + ` FROM remote_subscriptions`
	if where != "" {
		q += ` WHERE ` + where
	}
	rows, err := tx.Query(ctx, q+` ORDER BY environment, created_at`, args...)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Status, error) {
		var s Status
		err := r.Scan(&s.ID, &s.WorkflowID, &s.Environment, &s.Connector, &s.Trigger, &s.Connection, &s.Desired, &s.State, &s.RemoteID,
			&s.RemoteStatus, &s.StatusReason, &s.LastError, &s.Attempts, &s.NextAttempt, &s.CheckedAt, &s.LastTestAt)
		s.summarise()
		return s, err
	})
	if out == nil {
		out = []Status{}
	}
	return out, err
}

// Subscription is what ingest needs to verify and route a delivery.
type Subscription struct {
	ID uuid.UUID
	// WorkflowID is the workflow it starts; uuid.Nil for a connection's
	// own, whose events reach every workflow subscribed.
	WorkflowID  uuid.UUID
	Environment string
	Connector   string
	Trigger     string
	Connection  string
	Present     bool
}

// Lookup reads a subscription for ingest (nil when there is none).
func Lookup(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*Subscription, error) {
	var s Subscription
	var conn *string
	var desired string
	err := tx.QueryRow(ctx, `SELECT id, COALESCE(workflow_id, '00000000-0000-0000-0000-000000000000'), environment, connector, trigger_name, connection, desired
		FROM remote_subscriptions WHERE id = $1`, id).
		Scan(&s.ID, &s.WorkflowID, &s.Environment, &s.Connector, &s.Trigger, &conn, &desired)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	s.Connection, s.Present = deref(conn), desired == "present"
	return &s, err
}

// TestReceived records that the provider's test event reached the subscription.
func TestReceived(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE remote_subscriptions SET last_test_at = now() WHERE id = $1`, id)
	return err
}

// --- the reconciler ---

// Reconciler makes providers hold what remote_subscriptions says (role
// "scheduler", and right after a publish in the API).
type Reconciler struct {
	Pool     *pgxpool.Pool
	Vault    *secrets.Vault
	Registry *connector.Registry
	Egress   *egress.Guard
	// HooksURL is where providers reach Taskiem's /hooks (TASKIEM_HOOKS_URL,
	// default TASKIEM_PUBLIC_URL + "/hooks"). Without it nothing is created.
	HooksURL string
	Logger   *slog.Logger
	// Interval between passes (default 5s); Check between health checks
	// of a subscription (default 10m).
	Interval, Check time.Duration
	// Timeout of one provider call (default 20s).
	Timeout time.Duration
}

func (r *Reconciler) logger() *slog.Logger {
	if r.Logger == nil {
		return slog.Default()
	}
	return r.Logger
}

// Run reconciles until ctx ends.
func (r *Reconciler) Run(ctx context.Context) error {
	if r.Interval == 0 {
		r.Interval = 5 * time.Second
	}
	t := time.NewTicker(r.Interval)
	defer t.Stop()
	for {
		if _, err := r.Tick(ctx); err != nil && ctx.Err() == nil {
			r.logger().Error("remote subscriptions: pass failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

const (
	tenantsPerTick = 50
	rowsPerTenant  = 20
	lease          = 2 * time.Minute
)

// errLeaseLost: another pass took a row over after this pass's lease on it
// ran out. This pass records nothing for it; the other pass's record
// stands (its Find adopts whatever this pass made at the provider).
var errLeaseLost = errors.New("another pass took this subscription over")

// rowLease is how long a pass holds one row while it calls the provider:
// the lease, or room for four calls when calls may take longer.
func (r *Reconciler) rowLease() time.Duration {
	return max(lease, 4*r.timeout())
}

func (r *Reconciler) timeout() time.Duration {
	if r.Timeout == 0 {
		return 20 * time.Second
	}
	return r.Timeout
}

func (r *Reconciler) check() time.Duration {
	if r.Check == 0 {
		return 10 * time.Minute
	}
	return r.Check
}

// Tick reconciles every subscription due now and returns how many it handled.
func (r *Reconciler) Tick(ctx context.Context) (int, error) {
	rows, err := r.Pool.Query(ctx, `SELECT tenant_id FROM taskiem_remote_tenants($1, $2)`, time.Now().Add(-r.check()), tenantsPerTick)
	if err != nil {
		return 0, err
	}
	tenants, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return 0, err
	}
	n := 0
	for _, t := range tenants {
		m, err := r.reconcileTenant(ctx, t, uuid.Nil)
		n += m
		if err != nil {
			if ctx.Err() != nil {
				return n, err
			}
			r.logger().Error("remote subscriptions: tenant pass failed", "tenant", t, "err", err)
		}
	}
	return n, nil
}

// ReconcileTenant applies the tenant's pending subscriptions now (after a
// connection was made, checked or removed). What it does not finish, the
// next Tick does.
func (r *Reconciler) ReconcileTenant(ctx context.Context, tenant uuid.UUID) error {
	_, err := r.reconcileTenant(ctx, tenant, uuid.Nil)
	return err
}

// ReconcileWorkflow applies wf's pending subscriptions now (after a
// publish or undeploy), so the answer can show their state, with the
// connections' subscriptions due (a deployment declares a
// connection_when_used one, and an undeploy has it checked). What it does
// not finish, the next Tick does.
func (r *Reconciler) ReconcileWorkflow(ctx context.Context, tenant, wf uuid.UUID) error {
	_, err := r.reconcileTenant(ctx, tenant, wf)
	return err
}

type row struct {
	id, wf       uuid.UUID
	env, ref     string
	trigger      string
	connection   string
	events       []string
	options      map[string]any
	desired      string
	remoteID     string
	appliedHash  string
	attempts     int
	healthCheck  bool // nothing to apply: check the provider's view
	remoteStatus string
	updatedAt    time.Time // the intent this pass works on
	owner        uuid.UUID // this pass's lease token
}

// claim leases a tenant's due rows (of one workflow, when wf is set) to
// the pass owner.
func (r *Reconciler) claim(ctx context.Context, tenant, wf, owner uuid.UUID) ([]row, error) {
	var out []row
	err := db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `UPDATE remote_subscriptions SET lease_until = now() + $3::interval, lease_owner = $5 WHERE id IN (
			SELECT id FROM remote_subscriptions
			 WHERE ((next_attempt_at IS NOT NULL AND next_attempt_at <= now())
			    OR (desired = 'present' AND remote_id IS NOT NULL AND (checked_at IS NULL OR checked_at < $4)))
			   AND (lease_until IS NULL OR lease_until < now())
			   AND ($1::uuid IS NULL OR workflow_id = $1
			        OR workflow_id IS NULL AND (next_attempt_at <= now() OR checked_at IS NULL))
			 ORDER BY next_attempt_at NULLS LAST LIMIT $2 FOR UPDATE SKIP LOCKED)
			RETURNING id, COALESCE(workflow_id, '00000000-0000-0000-0000-000000000000'), environment, connector, trigger_name, COALESCE(connection, ''), events, options, desired,
			  COALESCE(remote_id, ''), COALESCE(applied_hash, ''), attempts, next_attempt_at IS NULL OR next_attempt_at > now(), COALESCE(remote_status, ''), updated_at`,
			nullUUID(wf), rowsPerTenant, lease.String(), time.Now().Add(-r.check()), owner)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, func(cr pgx.CollectableRow) (row, error) {
			x := row{owner: owner}
			var opts []byte
			err := cr.Scan(&x.id, &x.wf, &x.env, &x.ref, &x.trigger, &x.connection, &x.events, &opts, &x.desired,
				&x.remoteID, &x.appliedHash, &x.attempts, &x.healthCheck, &x.remoteStatus, &x.updatedAt)
			if err == nil {
				err = json.Unmarshal(opts, &x.options)
			}
			return x, err
		})
		return err
	})
	return out, err
}

func (r *Reconciler) reconcileTenant(ctx context.Context, tenant, wf uuid.UUID) (int, error) {
	rows, err := r.claim(ctx, tenant, wf, uuid.New())
	if err != nil {
		return 0, err
	}
	for _, x := range rows {
		// The batch was leased at once; a row reached late may have been
		// taken over meanwhile. Renew its lease for this row's calls.
		if ok, err := r.renew(ctx, tenant, x); err != nil || !ok {
			if err != nil {
				r.logger().Warn("remote subscription not reconciled", "tenant", tenant, "subscription", x.id, "err", err)
			}
			continue
		}
		if err := r.reconcile(ctx, tenant, x); err != nil {
			r.logger().Warn("remote subscription not reconciled", "tenant", tenant, "subscription", x.id, "err", err)
		}
	}
	return len(rows), nil
}

// renew extends this pass's lease on x before it calls the provider. False:
// another pass holds the row now.
func (r *Reconciler) renew(ctx context.Context, tenant uuid.UUID, x row) (bool, error) {
	var n int64
	err := db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE remote_subscriptions SET lease_until = now() + $3::interval WHERE id = $1 AND lease_owner = $2`, x.id, x.owner, r.rowLease().String())
		n = tag.RowsAffected()
		return err
	})
	return n == 1, err
}

// outcome is what one reconcile learned, written back in one transaction.
type outcome struct {
	remoteID     *string // nil: unchanged
	appliedHash  string
	remoteStatus string // "" leaves it unknown
	reason       string
	secret       string    // a new signing secret to keep
	deleted      bool      // the provider's subscription is gone and so is the row
	audit        string    // the audit action, if the provider changed
	expiresAt    time.Time // when the provider lets it lapse; zero: never
}

// url is the ingest URL of a subscription.
func (r *Reconciler) url(tenant uuid.UUID, x row) (string, error) {
	if r.HooksURL == "" {
		return "", fmt.Errorf("this deployment has no public hooks URL (TASKIEM_HOOKS_URL or TASKIEM_PUBLIC_URL): %w", effects.ErrFatal)
	}
	q := url.Values{"env": {x.env}, "subscription": {x.id.String()}}
	if x.connection != "" {
		q.Set("connection", x.connection)
	}
	return strings.TrimRight(r.HooksURL, "/") + "/" + tenant.String() + "/connectors/" + url.PathEscape(x.ref) + "/" + url.PathEscape(x.trigger) + "?" + q.Encode(), nil
}

func hash(spec connector.RemoteSpec) string {
	ev := slices.Clone(spec.Events)
	slices.Sort(ev)
	raw, _ := json.Marshal([]any{spec.Name, spec.URL, ev, spec.Options})
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func (r *Reconciler) reconcile(ctx context.Context, tenant uuid.UUID, x row) error {
	if x.wf == uuid.Nil && x.desired == "present" {
		if err := r.releaseUnused(ctx, tenant, &x); err != nil {
			return err
		}
	}
	out, err := r.apply(ctx, tenant, x)
	return r.record(ctx, tenant, x, out, err)
}

// releaseUnused releases a connection_when_used subscription that no
// deployed workflow in its environment uses any more, in one statement,
// so a deployment declaring it at the same moment finds it gone and
// declares another. x then goes on to be deleted at the provider.
func (r *Reconciler) releaseUnused(ctx context.Context, tenant uuid.UUID, x *row) error {
	reg, err := r.Registry.For(connector.ManifestsOnly(ctx), tenant.String())
	if err != nil {
		return err
	}
	conn, ok := reg.Get(x.ref)
	if !ok || !conn.Manifest.Triggers[x.trigger].WhenUsed() {
		return nil
	}
	return db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `UPDATE remote_subscriptions SET desired = 'absent', next_attempt_at = now(), attempts = 0, updated_at = now()
			WHERE id = $1 AND desired = 'present' AND NOT `+inUse+` RETURNING updated_at`, x.id).Scan(&x.updatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err == nil {
			x.desired = "absent"
		}
		return err
	})
}

// claimed answers RemoteCall.Claimed for x: the environment of the
// tenant's other live subscription that u, one of Taskiem's ingest URLs,
// names.
func (r *Reconciler) claimed(ctx context.Context, tenant uuid.UUID, x row, u string) (string, error) {
	prefix := strings.TrimRight(r.HooksURL, "/") + "/" + tenant.String() + "/connectors/"
	if r.HooksURL == "" || !strings.HasPrefix(u, prefix) {
		return "", nil
	}
	p, err := url.Parse(u)
	if err != nil {
		return "", nil //nolint:nilerr // not an address of ours: no subscription claims it
	}
	id, err := uuid.Parse(p.Query().Get("subscription"))
	if err != nil || id == x.id {
		return "", nil //nolint:nilerr // names no other subscription
	}
	var sub *Subscription
	err = db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		sub, err = Lookup(ctx, tx, id)
		return err
	})
	if err != nil || sub == nil || !sub.Present {
		return "", err
	}
	return sub.Environment, nil
}

func (r *Reconciler) apply(ctx context.Context, tenant uuid.UUID, x row) (outcome, error) {
	var out outcome
	reg, err := r.Registry.For(ctx, tenant.String())
	if err != nil {
		return out, err
	}
	conn, ok := reg.Get(x.ref)
	var registrar connector.Registrar
	if ok {
		registrar = conn.Registrars[x.trigger]
	}
	if registrar == nil {
		return out, fmt.Errorf("connector %s has no remotely registered trigger %q: %w", x.ref, x.trigger, effects.ErrFatal)
	}
	use := secrets.WithUse(ctx, secrets.Use{Kind: secrets.KindConnection, Purpose: secrets.PurposeRemoteRegister})
	creds, err := r.Vault.Credentials(use, tenant, x.env, conn.Manifest.ID, x.connection)
	if x.desired == "absent" && x.wf == uuid.Nil && errors.Is(err, secrets.ErrNotFound) {
		// A connection's subscription whose connection is gone: nothing
		// can reach the provider any more. The row goes; deliveries to it
		// are refused, and the provider gives up on them.
		out.deleted, out.audit = true, "remote_subscription.abandon"
		return out, nil
	}
	if errors.Is(err, secrets.ErrNotFound) || errors.Is(err, secrets.ErrAmbiguous) {
		return out, fmt.Errorf("%w: %w", err, effects.ErrFatal)
	}
	if err != nil {
		return out, err
	}
	timeout := r.timeout()
	call := connector.RemoteCall{Credentials: creds,
		HTTP: r.Egress.Client(egress.Policy{Tenant: tenant.String(), Hosts: conn.Manifest.HostsFor(creds), Purpose: "connector:" + conn.Manifest.ID + ":registration"}, timeout),
		Rotate: func(ctx context.Context, fn connector.RotateFunc) (map[string]string, error) {
			return r.Vault.RotateCredentials(use, tenant, x.env, conn.Manifest.ID, x.connection, fn)
		},
		Claimed: func(ctx context.Context, u string) (string, error) { return r.claimed(ctx, tenant, x, u) }}
	name := Name(x.id)

	if x.desired == "absent" {
		id := x.remoteID
		if id == "" {
			// Never recorded (a crash right after creating it, or never
			// created): find it by name so nothing is left behind.
			st, found, err := registrar.Find(ctx, call, name)
			if err != nil || !found {
				out.deleted = err == nil
				return out, err
			}
			id = st.ID
		}
		if err := registrar.Delete(ctx, call, id); err != nil {
			return out, err
		}
		out.deleted, out.audit = true, "remote_subscription.delete"
		return out, nil
	}

	ingest, err := r.url(tenant, x)
	if err != nil {
		return out, err
	}
	spec := connector.RemoteSpec{Name: name, URL: ingest, Events: x.events, Options: x.options}
	h := hash(spec)
	if x.healthCheck && x.remoteID != "" && x.appliedHash == h {
		st, err := registrar.Get(ctx, call, x.remoteID)
		if errors.Is(err, connector.ErrNotFound) {
			out.remoteStatus, out.reason, out.appliedHash = connector.RemoteMissing, "the provider no longer has this subscription; republish to create it again", h
			if x.wf == uuid.Nil {
				out.reason = "the provider no longer has this subscription; check the connection to create it again"
			}
			return out, nil
		}
		out.remoteStatus, out.reason, out.appliedHash, out.expiresAt = st.Status, st.Reason, h, st.ExpiresAt
		return out, err
	}
	var st connector.RemoteState
	if x.remoteID != "" {
		st, err = registrar.Update(ctx, call, x.remoteID, spec)
		if errors.Is(err, connector.ErrNotFound) {
			x.remoteID = "" // gone at the provider: create it again
		} else if err != nil {
			return out, err
		} else {
			out.audit = "remote_subscription.update"
		}
	}
	if x.remoteID == "" {
		found, ok, err := registrar.Find(ctx, call, name)
		if err != nil {
			return out, err
		}
		if ok {
			// Created before a crash: adopt it. Its secret was never kept,
			// so replace it, and make it match.
			if st.Secret, err = registrar.RotateSecret(ctx, call, found.ID); err != nil {
				return out, err
			}
			secret := st.Secret
			if st, err = registrar.Update(ctx, call, found.ID, spec); err != nil {
				return out, err
			}
			st.Secret = secret
			out.audit = "remote_subscription.adopt"
		} else {
			if st, err = registrar.Create(ctx, call, spec); err != nil {
				return out, err
			}
			out.audit = "remote_subscription.create"
		}
		if st.ID == "" || st.Secret == "" {
			return out, fmt.Errorf("the provider returned no id or secret: %w", effects.ErrUnknownOutcome)
		}
		out.secret = st.Secret
	}
	out.remoteID, out.appliedHash, out.remoteStatus, out.reason, out.expiresAt = &st.ID, h, st.Status, st.Reason, st.ExpiresAt
	return out, nil
}

// backoff is the wait before attempt n+1 of a reconcile that failed.
func backoff(attempts int, fatal bool) time.Duration {
	if fatal {
		// A refusal people must fix (a token, a permission): try now and then.
		return min(time.Hour*time.Duration(1<<min(attempts, 4)), 24*time.Hour)
	}
	return min(10*time.Second*time.Duration(1<<min(attempts, 10)), time.Hour)
}

// record writes what a reconcile learned, only while this pass still holds
// the row: one that another pass took over is left to it (errLeaseLost).
// The secret and the subscription's id are written in one transaction: a
// crash before it commits leaves a row without an id, and the next pass
// adopts the subscription by its name.
func (r *Reconciler) record(ctx context.Context, tenant uuid.UUID, x row, out outcome, callErr error) error {
	return db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var held bool
		err := tx.QueryRow(ctx, `SELECT lease_owner IS NOT DISTINCT FROM $2 FROM remote_subscriptions WHERE id = $1 FOR UPDATE`, x.id, x.owner).Scan(&held)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && !held {
			return errLeaseLost
		}
		if err != nil {
			return err
		}
		if out.secret != "" {
			if _, err := r.Vault.PutTx(ctx, tx, tenant, SecretEnv, SecretName(x.id), []byte(out.secret), "system"); err != nil {
				return err
			}
		}
		if callErr != nil {
			fatal := effects.Classify(callErr) == effects.KindFatal
			state := "pending"
			if fatal {
				state = "failed"
			}
			msg := callErr.Error()
			if len(msg) > 500 {
				msg = msg[:500]
			}
			// A health check that failed changes nothing but the error: it
			// is retried at the next check, and never turns into a repair.
			if check := x.healthCheck && x.desired == "present" && x.appliedHash != ""; check {
				_, err := tx.Exec(ctx, `UPDATE remote_subscriptions SET last_error = $2, checked_at = now(), lease_until = NULL WHERE id = $1`, x.id, msg)
				return err
			}
			// An intent changed while this pass ran (a redeploy) is due at
			// once; checked_at moves too, so the health check does not
			// retry before the backoff ends.
			_, err := tx.Exec(ctx, `UPDATE remote_subscriptions SET state = $2, last_error = $3, attempts = attempts + 1,
				next_attempt_at = CASE WHEN updated_at = $5 THEN now() + $4::interval ELSE next_attempt_at END,
				checked_at = now(), lease_until = NULL WHERE id = $1`,
				x.id, state, msg, backoff(x.attempts, fatal).String(), x.updatedAt)
			if err == nil {
				err = audit(ctx, tx, tenant, "remote_subscription.error", x, map[string]any{"error": msg, "fatal": fatal})
			}
			return err
		}
		if out.deleted {
			if _, err := tx.Exec(ctx, `DELETE FROM secrets WHERE tenant_id = $1 AND environment = $2 AND name = $3`, tenant, SecretEnv, SecretName(x.id)); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `DELETE FROM remote_subscriptions WHERE id = $1 AND desired = 'absent'`, x.id); err != nil {
				return err
			}
			// A connection's subscription refused because this one held
			// the provider's (one bot in two environments) may take it now.
			if x.wf == uuid.Nil {
				if _, err := tx.Exec(ctx, `UPDATE remote_subscriptions SET next_attempt_at = now(), attempts = 0
					WHERE workflow_id IS NULL AND connector = $1 AND trigger_name = $2 AND desired = 'present' AND state = 'failed'`, x.ref, x.trigger); err != nil {
					return err
				}
			}
			if out.audit == "" {
				return nil
			}
			return audit(ctx, tx, tenant, out.audit, x, map[string]any{"remote_id": x.remoteID})
		}
		var status, reason *string
		if out.remoteStatus != "" {
			status = &out.remoteStatus
		}
		if out.reason != "" {
			reason = &out.reason
		}
		// A row redeclared while this pass ran keeps its new intent, due at
		// once. One that expires is due again before it lapses (a day
		// before, or halfway for one lasting under two days): applying it
		// then renews it.
		var expires *time.Time
		if !out.expiresAt.IsZero() {
			expires = &out.expiresAt
		}
		// A check that reads no expiry keeps the one last applied.
		_, err = tx.Exec(ctx, `UPDATE remote_subscriptions SET remote_id = COALESCE($2, remote_id), state = 'active', remote_status = $3, status_reason = $4,
			last_error = NULL, attempts = 0, checked_at = now(), lease_until = NULL, expires_at = COALESCE($7, expires_at),
			applied_hash = CASE WHEN updated_at = $6 THEN $5 ELSE applied_hash END,
			next_attempt_at = CASE WHEN updated_at <> $6 THEN next_attempt_at
				WHEN COALESCE($7, expires_at) IS NULL THEN NULL
				ELSE greatest(now(), COALESCE($7, expires_at) - least(interval '1 day', (COALESCE($7, expires_at) - now()) / 2)) END
			WHERE id = $1`, x.id, out.remoteID, status, reason, out.appliedHash, x.updatedAt, expires)
		if err != nil || out.audit == "" {
			return err
		}
		detail := map[string]any{}
		if out.remoteID != nil {
			detail["remote_id"] = *out.remoteID
		}
		return audit(ctx, tx, tenant, out.audit, x, detail)
	})
}

func audit(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, action string, x row, detail map[string]any) error {
	detail["subscription"] = x.id
	detail["workflow_id"] = x.wf
	detail["environment"] = x.env
	raw, _ := json.Marshal(detail)
	_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', 'system', $2, $3, $4)`, tenant, action, x.ref+"/"+x.trigger, raw)
	return err
}

func nullUUID(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}
	return &id
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func nonNilMap(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}
