package ingest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/capability"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/expr"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/engine/stuckwatch"
	"github.com/israel-duff/taskiem/engine/switches"
)

// Poller asks providers for the events a connector trigger's webhook would
// carry, for businesses that never set the webhook up in the provider's
// dashboard (no-technical-steps N4; a trigger's poll in its manifest). It
// runs in the scheduler role. Each record it finds becomes the delivery
// the provider would have sent, signed with the connection's own secret,
// and goes through Hooks like any other: the same checks, subscribers,
// signals and dedup, so an event the webhook also delivered is taken once.
type Poller struct {
	Store       *runtime.Store
	Registry    *connector.Registry
	Connections Connections
	// Hooks is the webhook handler (mounted at /hooks, without the prefix).
	Hooks  http.Handler
	Egress *egress.Guard
	Logger *slog.Logger
	// MoneyLog: also poll every active prod connection's triggers that
	// carry money events, workflow or not, so the money log hears them
	// (decision 0045; spec 7.3).
	MoneyLog bool
	// CallTimeout bounds one target's poll action, so a connector that
	// never answers holds up neither the tick nor the other tenants'
	// targets. Default 30s.
	CallTimeout time.Duration
	// Calls counts how the services answer; nil counts nothing.
	Calls *stuckwatch.Recorder
	// Switches is what staff switched off for everyone; nil: nothing.
	Switches *switches.Watch
	// Now is the clock (tests).
	Now func() time.Time
}

// overlap is how far back each poll looks before where the last one got
// to, for records the provider lists a little late; dedup drops repeats.
const overlap = 10 * time.Minute

var pollExprs = expr.MustNewWithRoots("output", "item")

func (p *Poller) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

// Run polls until ctx ends.
func (p *Poller) Run(ctx context.Context) error {
	jobwatch.Began(ctx, p.Store.Pool, p.log(), jobwatch.Poller)
	for {
		_, err := p.Tick(ctx)
		if err != nil && ctx.Err() == nil {
			p.log().Error("poller", "err", err)
		}
		jobwatch.Beat(ctx, p.Store.Pool, p.log(), jobwatch.Poller, err)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(time.Minute):
		}
	}
}

// callTimeout is CallTimeout or its default.
func (p *Poller) callTimeout() time.Duration {
	if p.CallTimeout > 0 {
		return p.CallTimeout
	}
	return 30 * time.Second
}

func (p *Poller) log() *slog.Logger {
	if p.Logger != nil {
		return p.Logger
	}
	return slog.Default()
}

type pollTarget struct {
	tenant                         uuid.UUID
	connector, trigger, connection string
}

// Tick polls every target that is due and returns how many events it
// delivered. One target's failure is recorded on it and does not stop
// the others.
func (p *Poller) Tick(ctx context.Context) (int, error) {
	rows, err := p.Store.Pool.Query(ctx, `SELECT tenant_id, connector, trigger_name, connection FROM taskiem_poll_targets()`)
	if err != nil {
		return 0, err
	}
	targets, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (pollTarget, error) {
		var t pollTarget
		return t, r.Scan(&t.tenant, &t.connector, &t.trigger, &t.connection)
	})
	if err != nil {
		return 0, err
	}
	if p.MoneyLog {
		if targets, err = p.moneyTargets(ctx, targets); err != nil {
			return 0, err
		}
	}
	n := 0
	for _, t := range targets {
		reg, err := p.Registry.For(ctx, t.tenant.String())
		if err != nil {
			return n, err
		}
		conn, ok := reg.Get(t.connector)
		if !ok {
			continue
		}
		spec, ok := conn.Manifest.Triggers[t.trigger]
		if !ok || spec.Poll == nil {
			continue
		}
		if p.Switches.Check(ctx, switches.Switch{What: switches.Connector, Name: conn.Manifest.ID}) != nil {
			continue // paused: it goes on from where it was, once it is back on
		}
		got, err := p.poll(ctx, t, conn, spec)
		n += got
		if err != nil {
			if ctx.Err() != nil {
				return n, err
			}
			p.log().Warn("poller: target failed", "tenant", t.tenant, "connector", t.connector, "trigger", t.trigger, "err", err)
		}
	}
	return n, nil
}

// poll asks about one target when it is due, delivers what it found, and
// records where it got to.
func (p *Poller) poll(ctx context.Context, t pollTarget, conn *connector.Connector, spec connector.TriggerSpec) (int, error) {
	now := p.now()
	var since time.Time
	var polled *time.Time
	first := false
	err := db.InTenantTx(ctx, p.Store.Pool, []uuid.UUID{t.tenant}, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT since, polled_at FROM trigger_polls WHERE connector = $1 AND trigger_name = $2 AND connection = $3`,
			t.connector, t.trigger, t.connection).Scan(&since, &polled)
		if errors.Is(err, pgx.ErrNoRows) {
			// The first look starts now: nothing from before the workflow
			// was deployed is replayed.
			first = true
			_, err = tx.Exec(ctx, `INSERT INTO trigger_polls (tenant_id, connector, trigger_name, connection, since, polled_at) VALUES ($1, $2, $3, $4, $5, $5)
				ON CONFLICT DO NOTHING`, t.tenant, t.connector, t.trigger, t.connection, now)
		}
		return err
	})
	if err != nil || first {
		return 0, err
	}
	if polled != nil && now.Sub(*polled) < spec.Poll.Interval() {
		return 0, nil
	}
	n, through, pollErr := p.fetchAndDeliver(ctx, t, conn, spec, since.Add(-overlap))
	err = db.InTenantTx(ctx, p.Store.Pool, []uuid.UUID{t.tenant}, func(tx pgx.Tx) error {
		if pollErr != nil {
			_, err := tx.Exec(ctx, `UPDATE trigger_polls SET polled_at = $4, last_error = $5, failing_since = COALESCE(failing_since, now()) WHERE connector = $1 AND trigger_name = $2 AND connection = $3`,
				t.connector, t.trigger, t.connection, now, clip(pollErr.Error()))
			return err
		}
		if !through.IsZero() && through.Before(now) {
			// The provider had more than one poll reads: only what was
			// delivered is behind us. The next tick carries on from
			// exactly there (since is stored ahead by the overlap the next
			// poll takes off, so that a backlog thicker than the overlap
			// still moves), and is due at once (polled_at stays).
			_, err := tx.Exec(ctx, `UPDATE trigger_polls SET since = $4, last_error = NULL, failing_since = NULL WHERE connector = $1 AND trigger_name = $2 AND connection = $3`,
				t.connector, t.trigger, t.connection, through.Add(overlap))
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE trigger_polls SET since = $4, polled_at = $4, last_error = NULL, failing_since = NULL WHERE connector = $1 AND trigger_name = $2 AND connection = $3`,
			t.connector, t.trigger, t.connection, now)
		return err
	})
	if pollErr != nil {
		return n, pollErr
	}
	return n, err
}

func clip(s string) string {
	if len(s) > 500 {
		return s[:500]
	}
	return s
}

// fetchAndDeliver runs the poll action from since and delivers each
// record as the provider's webhook would. through is the time up to which
// the action listed everything, when it says it could not list it all
// (the trigger's poll.through); zero otherwise.
func (p *Poller) fetchAndDeliver(ctx context.Context, t pollTarget, conn *connector.Connector, spec connector.TriggerSpec, since time.Time) (n int, through time.Time, err error) {
	n, through, err = p.fetchAndDeliverAll(ctx, t, conn, spec, since)
	if err != nil {
		// Not all of it was delivered: stay where the poll was.
		return n, time.Time{}, err
	}
	return n, through, nil
}

func (p *Poller) fetchAndDeliverAll(ctx context.Context, t pollTarget, conn *connector.Connector, spec connector.TriggerSpec, since time.Time) (int, time.Time, error) {
	var through time.Time
	action, ok := conn.Actions[spec.Poll.Action]
	if !ok {
		return 0, through, fmt.Errorf("no action %s", spec.Poll.Action)
	}
	use := secrets.WithUse(ctx, secrets.Use{Kind: secrets.KindConnection, Purpose: "ingest.poll"})
	creds, err := p.Connections.Credentials(use, t.tenant, ScheduleEnvironment, conn.Manifest.ID, t.connection)
	if errors.Is(err, secrets.ErrNotFound) || errors.Is(err, secrets.ErrAmbiguous) {
		return 0, through, nil // nothing to ask with: readiness says so to the business
	}
	if err != nil {
		return 0, through, err
	}
	secret := creds[spec.Verify.SecretField]
	g := p.Egress
	if g == nil {
		g = &egress.Guard{Logger: p.Logger}
	}
	hc := g.Client(egress.Policy{Tenant: t.tenant.String(), Hosts: conn.Manifest.HostsFor(creds), Purpose: "connector:" + conn.Manifest.ID}, 30*time.Second)
	req := connector.Request{Input: map[string]any{spec.Poll.Since: since.UTC().Format(time.RFC3339)}, Credentials: creds, HTTP: hc, Logger: p.Logger, Attempt: 1}
	// A connector that refreshes its own tokens (Zoho Books) stores them.
	if r, ok := p.Connections.(interface {
		RotateCredentials(ctx context.Context, tenant uuid.UUID, env, connector, name string, fn func(map[string]string) (map[string]string, error)) (map[string]string, error)
	}); ok {
		req.Rotate = func(ctx context.Context, fn connector.RotateFunc) (map[string]string, error) {
			return r.RotateCredentials(use, t.tenant, ScheduleEnvironment, conn.Manifest.ID, t.connection, fn)
		}
	}
	actx, cancel := context.WithTimeout(ctx, p.callTimeout())
	resp, err := action.Execute(actx, req)
	cancel()
	if ctx.Err() == nil { // and the server is not stopping
		p.Calls.Error(t.tenant, t.connector, err)
	}
	if err != nil {
		return 0, through, err
	}
	v, err := pollExprs.Eval(spec.Poll.Items, map[string]any{"output": resp.Output})
	if err != nil {
		return 0, through, fmt.Errorf("items: %w", err)
	}
	items, _ := v.([]any)
	if spec.Poll.Through != "" {
		tv, err := pollExprs.Eval(spec.Poll.Through, map[string]any{"output": resp.Output})
		if err != nil {
			return 0, through, fmt.Errorf("through: %w", err)
		}
		if s, _ := tv.(string); s != "" {
			if through, err = time.Parse(time.RFC3339, s); err != nil {
				return 0, through, fmt.Errorf("through: %w", err)
			}
		}
	}
	n := 0
	for _, item := range items {
		ev, err := pollExprs.Eval(spec.Poll.Event, map[string]any{"item": item})
		event, _ := ev.(string)
		if err != nil || event == "" {
			continue
		}
		body, err := json.Marshal(map[string]any{"event": event, "data": item})
		if err != nil {
			return n, through, err
		}
		header, sig, err := connector.SignBody(spec.Verify, secret, body)
		if err != nil {
			return n, through, err
		}
		path := "/" + t.tenant.String() + "/connectors/" + t.connector + "/" + t.trigger + "?env=" + ScheduleEnvironment
		if t.connection != "" {
			path += "&connection=" + t.connection
		}
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, path, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(header, sig)
		rec := httptest.NewRecorder()
		p.Hooks.ServeHTTP(rec, req)
		if rec.Code >= 300 {
			return n, through, fmt.Errorf("delivering a polled %s: %d %s", event, rec.Code, clip(rec.Body.String()))
		}
		n++
	}
	return n, through, nil
}

// moneyTargets adds to targets each active prod connection's polled
// triggers that map to a normalised event, where no workflow already has
// them polled.
func (p *Poller) moneyTargets(ctx context.Context, targets []pollTarget) ([]pollTarget, error) {
	rows, err := p.Store.Pool.Query(ctx, `SELECT tenant_id, connector, connection FROM taskiem_money_connections()`)
	if err != nil {
		return nil, err
	}
	type conn struct {
		tenant         uuid.UUID
		id, connection string
	}
	conns, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (conn, error) {
		var c conn
		return c, r.Scan(&c.tenant, &c.id, &c.connection)
	})
	if err != nil {
		return nil, err
	}
	have := map[pollTarget]bool{}
	for _, t := range targets {
		have[t] = true
	}
	for _, c := range conns {
		reg, err := p.Registry.For(ctx, c.tenant.String())
		if err != nil {
			return nil, err
		}
		var best *connector.Connector
		for _, x := range reg.List() {
			if x.Manifest.ID == c.id && (best == nil || x.Ref() > best.Ref()) {
				best = x
			}
		}
		if best == nil {
			continue
		}
		for name, ev := range best.Manifest.Events {
			// Money events only: the books' events are records of money,
			// which the money log does not hear, and polling them would
			// spend the business's API quota (Zoho Books: 1,000 a day free).
			if c, ok := capability.GetEvent(name); !ok || c.Kind != "rail" {
				continue
			}
			spec, ok := best.Manifest.Triggers[ev.Trigger]
			if !ok || spec.Poll == nil {
				continue
			}
			t := pollTarget{tenant: c.tenant, connector: best.Ref(), trigger: ev.Trigger, connection: c.connection}
			blank := t
			blank.connection = ""
			if have[t] || have[blank] {
				continue
			}
			have[t] = true
			targets = append(targets, t)
		}
	}
	return targets, nil
}
