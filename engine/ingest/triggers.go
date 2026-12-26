// Package ingest turns outside events into runs (spec 8): webhooks,
// connector webhooks (which also deliver signals), and schedules. Every
// path verifies, deduplicates, and records before acknowledging.
package ingest

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	_ "time/tzdata" // schedules name IANA zones; containers may lack zoneinfo

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/robfig/cron/v3"

	"github.com/israel-duff/taskiem/engine/assistant"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/internal/schemacheck"
	"github.com/israel-duff/taskiem/engine/remote"
	"github.com/israel-duff/taskiem/engine/wd"
)

// ErrTriggerTaken means another workflow already holds a trigger's
// address in the environment (a USSD service code).
var ErrTriggerTaken = errors.New("trigger taken")

// ActionTaken is ErrTriggerTaken for a storefront action: the workflow
// that holds it in the environment, so the editor can offer to replace it
// (docs/spec/fronts.md F0).
type ActionTaken struct {
	Action      string
	Workflow    uuid.UUID
	Name        string
	Environment string
}

func (e *ActionTaken) Error() string {
	return fmt.Sprintf("%s: the storefront's %s form already starts workflow %q in %s", ErrTriggerTaken, e.Action, e.Name, e.Environment)
}

func (e *ActionTaken) Unwrap() error { return ErrTriggerTaken }

// StorefrontAction is the action a storefront trigger names (fronts §5.3):
// by action_id, else the built-in action of its kind, when the storefront
// has one (nil otherwise). The kind it reports is the action's.
func StorefrontAction(ctx context.Context, tx pgx.Tx, c map[string]any) (*uuid.UUID, string, error) {
	kind := str(c, "action")
	var id uuid.UUID
	var err error
	if s := str(c, "action_id"); s != "" {
		if id, err = uuid.Parse(s); err != nil {
			return nil, "", fmt.Errorf("%w: %q is not an action's id", ErrNoStorefrontAction, s)
		}
		err = tx.QueryRow(ctx, `SELECT kind FROM storefront_actions WHERE id = $1`, id).Scan(&kind)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, "", ErrNoStorefrontAction
		}
	} else {
		err = tx.QueryRow(ctx, `SELECT id FROM storefront_actions WHERE kind = $1 AND builtin`, kind).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, kind, nil
		}
	}
	if err != nil {
		return nil, "", err
	}
	return &id, kind, nil
}

// ErrNoStorefrontAction refuses a storefront trigger naming an action the
// business does not have.
var ErrNoStorefrontAction = errors.New("ingest: the storefront has no such action")

// StorefrontActionHolder is the workflow other than wf that holds a
// storefront action in env (nil when none does): the action by id when it
// is known, and by the built-in kind for a trigger registered before its
// storefront had one.
func StorefrontActionHolder(ctx context.Context, tx pgx.Tx, env, action string, wf uuid.UUID) (*ActionTaken, error) {
	return StorefrontActionHolderOf(ctx, tx, env, action, nil, wf)
}

// StorefrontActionHolderOf is StorefrontActionHolder for an action known by
// its id too.
func StorefrontActionHolderOf(ctx context.Context, tx pgx.Tx, env, action string, id *uuid.UUID, wf uuid.UUID) (*ActionTaken, error) {
	t := &ActionTaken{Action: action, Environment: env}
	err := tx.QueryRow(ctx, `SELECT w.id, w.name FROM triggers t JOIN workflows w ON w.id = t.workflow_id
		WHERE t.type = 'storefront' AND t.environment = $1 AND t.workflow_id <> $3
		  AND (t.storefront_action_id = $4 OR (t.storefront_action = $2 AND (t.storefront_action_id IS NULL OR $4::uuid IS NULL)))
		LIMIT 1`, env, action, wf, id).Scan(&t.Workflow, &t.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

// DefaultTimezone is where schedules run unless they name another (spec 8.1).
const DefaultTimezone = "Africa/Lagos"

// ScheduleEnvironment is the only environment schedules fire in; other
// environments start scheduled workflows manually.
const ScheduleEnvironment = "prod"

// WebhookSecret is the environment secret holding a webhook trigger's HMAC
// key or bearer token: "webhook_" plus the WD id.
func WebhookSecret(def *wd.Definition) string { return "webhook_" + def.ID }

type webhookConfig struct {
	path, auth, dedup string
	options           webhookOptions
}

type eventConfig struct {
	connector, trigger, connection string
	events                         []string
	options                        map[string]any
	remote                         bool
	// whenUsed: the connection's subscription is held while a workflow
	// deployed with this trigger uses it (connection_when_used), for every
	// event the trigger sends (sends).
	whenUsed bool
	sends    []string
	// guard is the customer guard (decision 0078 V6), on a trigger whose
	// manifest reads its events as customers' messages.
	guard *assistant.Config
}

type scheduleConfig struct {
	sched cron.Schedule
	cron  string
	tz    *time.Location
}

func str(m map[string]any, k string) string {
	v, _ := m[k].(string)
	return v
}

func parseWebhook(c map[string]any) (webhookConfig, error) {
	w := webhookConfig{path: str(c, "path"), auth: str(c, "auth"), dedup: str(c, "dedup")}
	switch {
	case w.auth == "mtls":
		return w, fmt.Errorf("mtls webhooks need the edge proxy, which is not available yet; use hmac, bearer, basic or jwt")
	case strings.HasPrefix(w.path, "/connectors/") || w.path == "/connectors":
		return w, fmt.Errorf("webhook paths under /connectors are reserved for connector events")
	case strings.HasPrefix(w.path, listenPrefix+"/") || w.path == listenPrefix:
		return w, fmt.Errorf("webhook paths under %s are reserved for test calls", listenPrefix)
	}
	var err error
	w.options, err = parseWebhookOptions(c)
	return w, err
}

func parseEvent(c map[string]any, reg connector.Lookup) (eventConfig, error) {
	e := eventConfig{connector: str(c, "connector"), trigger: str(c, "trigger"), connection: str(c, "connection")}
	if evs, ok := c["events"].([]any); ok {
		for _, v := range evs {
			if s, ok := v.(string); ok {
				e.events = append(e.events, s)
			}
		}
	}
	conn, ok := reg.Get(e.connector)
	if !ok {
		return e, fmt.Errorf("connector %q is not available", e.connector)
	}
	spec, ok := conn.Manifest.Triggers[e.trigger]
	if !ok {
		return e, fmt.Errorf("connector %q has no trigger %q", e.connector, e.trigger)
	}
	for _, ev := range e.events {
		if len(spec.Events) > 0 && !slices.Contains(spec.Events, ev) {
			return e, fmt.Errorf("trigger %q does not send %q (it sends %s)", e.trigger, ev, strings.Join(spec.Events, ", "))
		}
	}
	e.remote = spec.Remote()
	e.whenUsed, e.sends = spec.WhenUsed(), spec.Events
	if g, ok := c["guard"]; ok {
		if spec.Conversation == nil {
			return e, fmt.Errorf("trigger %q of %s does not carry customers' messages, so it takes no guard", e.trigger, e.connector)
		}
		cfg, err := assistant.ParseConfig(g)
		if err != nil {
			return e, err
		}
		e.guard = &cfg
	}
	opts, given := c["options"]
	if given {
		if e.options, ok = opts.(map[string]any); !ok {
			return e, fmt.Errorf("trigger options must be an object")
		}
	}
	if len(spec.Options) == 0 {
		if given {
			return e, fmt.Errorf("trigger %q of %s takes no options", e.trigger, e.connector)
		}
		return e, nil
	}
	if e.options == nil {
		e.options = map[string]any{}
	}
	raw, _ := json.Marshal(e.options)
	if msgs := schemacheck.New("https://schemas.taskiem.dev/connectors/"+e.connector+"/triggers/"+e.trigger+"/options.json", spec.Options).Validate(raw); len(msgs) > 0 {
		return e, fmt.Errorf("trigger options: %s", strings.Join(msgs, "; "))
	}
	return e, nil
}

func parseSchedule(c map[string]any) (scheduleConfig, error) {
	s := scheduleConfig{cron: str(c, "cron")}
	tz := str(c, "timezone")
	if tz == "" {
		tz = DefaultTimezone
	}
	var err error
	if s.tz, err = time.LoadLocation(tz); err != nil {
		return s, fmt.Errorf("unknown timezone %q", tz)
	}
	if s.sched, err = cron.ParseStandard(s.cron); err != nil {
		return s, fmt.Errorf("cron %q: %w", s.cron, err)
	}
	// "0 0 30 2 *" parses but never comes round: Next is the zero time.
	if s.Next(time.Now()).IsZero() {
		return s, fmt.Errorf("cron %q never fires", s.cron)
	}
	return s, nil
}

// Next is the first fire time strictly after t, in the schedule's zone.
func (s scheduleConfig) Next(t time.Time) time.Time { return s.sched.Next(t.In(s.tz)).UTC() }

// Check reports why a definition's trigger cannot be registered here.
func Check(def *wd.Definition, reg connector.Lookup) error {
	c := def.Trigger.Config
	switch def.Trigger.Type {
	case "manual":
		return nil
	case "webhook":
		_, err := parseWebhook(c)
		return err
	case "connector_event":
		_, err := parseEvent(c, reg)
		return err
	case "capability_event":
		return checkCapabilityEvent(c, reg)
	case "schedule":
		_, err := parseSchedule(c)
		return err
	case "ussd":
		// The menu itself is checked by wd.Validate (docs/ussd.md).
		if sc := str(c, "service_code"); sc == "" {
			return fmt.Errorf("a ussd trigger needs a service_code")
		}
		return nil
	case "storefront":
		switch str(c, "action") {
		case "order", "enquiry", "callback", "booking", "hire", "space", "tickets", "class", "quote":
			return nil
		}
		return fmt.Errorf("a storefront trigger's action is order, enquiry, callback, booking, hire, space, tickets, class or quote")
	case "invoice":
		if e := str(c, "event"); e != "paid" && e != "payment" {
			return fmt.Errorf("an invoice trigger's event is paid or payment")
		}
		return nil
	case "link":
		// Business links L6: what happens between linked businesses.
		switch str(c, "event") {
		case "bill.received", "bill.paid", "order.received", "order.delivered", "thread.message", "link.accepted":
			return nil
		}
		return fmt.Errorf("a link trigger's event is bill.received, bill.paid, order.received, order.delivered, thread.message or link.accepted")
	case "form":
		// The pages, conditions and fields are checked by wd.Validate.
		_, err := def.FormTriggerConfig()
		return err
	case "email":
		// The senders and attachments are checked by the schema.
		return nil
	case "subflow":
		// Started by another workflow's subflow step (decision 0049).
		return nil
	}
	return fmt.Errorf("%s triggers are not available yet", def.Trigger.Type)
}

// Sync replaces a workflow's registered triggers in every environment with
// those of the version being published, inside the publishing transaction.
// Webhook and connector triggers are registered per environment
// (deliveries name theirs with ?env=, default prod); schedules fire in prod
// only.
func Sync(ctx context.Context, tx pgx.Tx, tenant, wf uuid.UUID, version int, def *wd.Definition, reg connector.Lookup, now time.Time) error {
	rows, err := tx.Query(ctx, `SELECT name FROM environments ORDER BY name`)
	if err != nil {
		return err
	}
	envs, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	return SyncEnvironments(ctx, tx, tenant, wf, envs, version, def, reg, now)
}

// DeleteTriggers removes wf's registered triggers from envs, in the
// transaction that undeploys or redeploys it. The connections'
// subscriptions its connector triggers used are checked afterwards: one
// held only while used (connection_when_used) is released by the
// reconciler once no deployed workflow uses it.
func DeleteTriggers(ctx context.Context, tx pgx.Tx, wf uuid.UUID, envs []string) error {
	rows, err := tx.Query(ctx, `DELETE FROM triggers WHERE workflow_id = $1 AND environment = ANY ($2)
		RETURNING environment, COALESCE(connector, ''), COALESCE(trigger_name, '')`, wf, envs)
	if err != nil {
		return err
	}
	type used struct{ env, connector, trigger string }
	gone, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (used, error) {
		var u used
		return u, r.Scan(&u.env, &u.connector, &u.trigger)
	})
	if err != nil {
		return err
	}
	for _, u := range gone {
		if u.connector == "" || u.trigger == "" {
			continue
		}
		if err := remote.CheckUse(ctx, tx, u.env, u.connector, u.trigger); err != nil {
			return err
		}
	}
	return nil
}

// SyncEnvironments replaces a workflow's triggers in the given environments
// only, with those of the version deployed there.
func SyncEnvironments(ctx context.Context, tx pgx.Tx, tenant, wf uuid.UUID, envs []string, version int, def *wd.Definition, reg connector.Lookup, now time.Time) error {
	if err := DeleteTriggers(ctx, tx, wf, envs); err != nil {
		return err
	}
	if err := Check(def, reg); err != nil {
		return err
	}
	var err error
	c := def.Trigger.Config
	// A remotely registered trigger's subscription is declared here, in the
	// deploying transaction; one this version no longer has is released.
	// The reconciler (engine/remote) calls the provider afterwards.
	var ev eventConfig
	if def.Trigger.Type == "connector_event" {
		ev, _ = parseEvent(c, reg)
	}
	if !ev.remote {
		if err := remote.Release(ctx, tx, wf, envs); err != nil {
			return err
		}
	}
	// A workflow that no longer has a form trigger closes its form, a
	// form that sells too: its address sends buyers to its action on the
	// storefront while the action is there (forms-that-sell §5.1), and
	// says it is closed once the action is gone, never serving the old
	// version's form again.
	if def.Trigger.Type != "form" {
		if _, err := tx.Exec(ctx, `UPDATE form_endpoints SET status = 'closed', updated_at = now()
			WHERE workflow_id = $1 AND environment = ANY ($2) AND status IN ('live', 'paused')`, wf, envs); err != nil {
			return err
		}
	}
	// One that no longer starts from email stops taking mail.
	if def.Trigger.Type != "email" {
		if _, err := tx.Exec(ctx, `UPDATE email_endpoints SET status = 'closed', updated_at = now()
			WHERE workflow_id = $1 AND environment = ANY ($2) AND status = 'live'`, wf, envs); err != nil {
			return err
		}
	}
	for _, env := range envs {
		id := uuid.Must(uuid.NewV7())
		switch def.Trigger.Type {
		case "webhook":
			w, _ := parseWebhook(c)
			_, err = tx.Exec(ctx, `INSERT INTO triggers (id, tenant_id, workflow_id, version, environment, type, path, auth, dedup, secret_name, options)
				VALUES ($1, $2, $3, $4, $5, 'webhook', $6, $7, NULLIF($8, ''), $9, $10)`, id, tenant, wf, version, env, w.path, w.auth, w.dedup, WebhookSecret(def), w.options.stored())
		case "connector_event":
			e := ev
			var opts, guard []byte
			if e.options != nil {
				opts, _ = json.Marshal(e.options)
			}
			if e.guard != nil {
				guard, _ = json.Marshal(e.guard.Map())
				// One assistant per channel: two guarded workflows on one
				// number or bot would each count, notice and answer every
				// customer.
				var other string
				err := tx.QueryRow(ctx, `SELECT w.name FROM triggers t JOIN workflows w ON w.id = t.workflow_id
					WHERE t.tenant_id = $1 AND t.environment = $2 AND t.type = 'connector_event' AND t.connector = $3 AND t.trigger_name = $4
					AND t.guard IS NOT NULL AND t.workflow_id <> $5 AND COALESCE(t.connection, '') = $6 LIMIT 1`,
					tenant, env, e.connector, e.trigger, wf, e.connection).Scan(&other)
				if err == nil {
					return fmt.Errorf("%q already answers customers on this %s connection in %s; a channel has one assistant: unpublish it first", other, e.connector, env)
				}
				if !errors.Is(err, pgx.ErrNoRows) {
					return err
				}
			}
			_, err = tx.Exec(ctx, `INSERT INTO triggers (id, tenant_id, workflow_id, version, environment, type, connector, trigger_name, events, connection, options, guard)
				VALUES ($1, $2, $3, $4, $5, 'connector_event', $6, $7, $8, NULLIF($9, ''), $10, $11)`, id, tenant, wf, version, env, e.connector, e.trigger, e.events, e.connection, opts, guard)
			if err == nil && e.remote {
				_, err = remote.Declare(ctx, tx, tenant, wf, env, version, remote.Declaration{
					Connector: e.connector, Trigger: e.trigger, Connection: e.connection, Events: e.events, Options: e.options})
			}
			// A connection's subscription held while used (a Telegram
			// bot's webhook) is declared, or repaired, by each workflow
			// deployed on it; the workflows on one connection share it.
			if err == nil && e.whenUsed {
				_, err = remote.DeclareInUse(ctx, tx, tenant, env, e.connector, e.trigger, e.connection, e.sends)
			}
		case "capability_event":
			err = registerCapabilityEvent(ctx, tx, tenant, wf, version, env, c, reg)
		case "schedule":
			if env != ScheduleEnvironment {
				continue
			}
			s, _ := parseSchedule(c)
			_, err = tx.Exec(ctx, `INSERT INTO triggers (id, tenant_id, workflow_id, version, environment, type, cron, timezone, next_fire_at)
				VALUES ($1, $2, $3, $4, $5, 'schedule', $6, $7, $8)`, id, tenant, wf, version, env, s.cron, s.tz.String(), s.Next(now))
		case "ussd":
			// One workflow per service code in an environment: the edge
			// routes a USSD session by the code the caller dialled.
			code := str(c, "service_code")
			var other string
			e := tx.QueryRow(ctx, `SELECT w.name FROM triggers t JOIN workflows w ON w.id = t.workflow_id
				WHERE t.type = 'ussd' AND t.environment = $1 AND t.service_code = $2 AND t.workflow_id <> $3`, env, code, wf).Scan(&other)
			if e == nil {
				return fmt.Errorf("%w: USSD service code %s is already used by workflow %q in %s", ErrTriggerTaken, code, other, env)
			}
			if !errors.Is(e, pgx.ErrNoRows) {
				return e
			}
			_, err = tx.Exec(ctx, `INSERT INTO triggers (id, tenant_id, workflow_id, version, environment, type, service_code)
				VALUES ($1, $2, $3, $4, $5, 'ussd', $6)`, id, tenant, wf, version, env, code)
		case "storefront":
			// One workflow per storefront form in an environment: a
			// submission starts the one deployed for its form.
			// One workflow per action in an environment (fronts §5.3): the
			// action by id, or the built-in one of the kind.
			actionID, action, e := StorefrontAction(ctx, tx, c)
			if e != nil {
				return e
			}
			held, e := StorefrontActionHolderOf(ctx, tx, env, action, actionID, wf)
			if e != nil {
				return e
			}
			if held != nil {
				return held
			}
			_, err = tx.Exec(ctx, `INSERT INTO triggers (id, tenant_id, workflow_id, version, environment, type, storefront_action, storefront_action_id)
				VALUES ($1, $2, $3, $4, $5, 'storefront', $6, $7)`, id, tenant, wf, version, env, action, actionID)
		case "invoice":
			// Any number of workflows may start on an invoice being paid.
			// Payments are counted in prod only, so only prod's start; the
			// other environments' rows say what is deployed there.
			_, err = tx.Exec(ctx, `INSERT INTO triggers (id, tenant_id, workflow_id, version, environment, type, events)
				VALUES ($1, $2, $3, $4, $5, 'invoice', $6)`, id, tenant, wf, version, env, []string{str(c, "event")})
		case "link":
			// Any number of workflows may start on a link event; events
			// start runs in prod only, as invoices' do.
			_, err = tx.Exec(ctx, `INSERT INTO triggers (id, tenant_id, workflow_id, version, environment, type, events)
				VALUES ($1, $2, $3, $4, $5, 'link', $6)`, id, tenant, wf, version, env, []string{str(c, "event")})
		case "form":
			// The form is live at its endpoint's public id, which stays
			// the same across versions; a paused or closed form stays so,
			// but for one closed by selling: its form is back, so it opens.
			_, err = tx.Exec(ctx, `INSERT INTO triggers (id, tenant_id, workflow_id, version, environment, type)
				VALUES ($1, $2, $3, $4, $5, 'form')`, id, tenant, wf, version, env)
			if err == nil {
				_, err = tx.Exec(ctx, `INSERT INTO form_endpoints (id, tenant_id, workflow_id, environment, public_id, version, form)
					VALUES ($1, $2, $3, $4, $5, $6, $7)
					ON CONFLICT (workflow_id, environment) DO UPDATE SET version = EXCLUDED.version, form = EXCLUDED.form, action_id = NULL,
						status = CASE WHEN form_endpoints.action_id IS NOT NULL AND form_endpoints.status = 'closed' THEN 'live' ELSE form_endpoints.status END,
						updated_at = now()`,
					uuid.Must(uuid.NewV7()), tenant, wf, env, NewFormID(), version, formCopy(def))
			}
		case "email":
			// Mail is taken at the endpoint's address, which stays the same
			// across versions; a closed one opens again (a suspended one
			// stays so).
			_, err = tx.Exec(ctx, `INSERT INTO triggers (id, tenant_id, workflow_id, version, environment, type)
				VALUES ($1, $2, $3, $4, $5, 'email')`, id, tenant, wf, version, env)
			if err == nil {
				_, err = tx.Exec(ctx, `INSERT INTO email_endpoints (id, tenant_id, workflow_id, environment, public_id, version)
					VALUES ($1, $2, $3, $4, $5, $6)
					ON CONFLICT (workflow_id, environment) DO UPDATE SET version = EXCLUDED.version,
					  status = CASE WHEN email_endpoints.status = 'suspended' THEN 'suspended' ELSE 'live' END, updated_at = now()`,
					uuid.Must(uuid.NewV7()), tenant, wf, env, NewFormID(), version)
			}
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// NewFormID is a form's public id: 12 random lowercase letters and digits
// (60 bits; 32 letters, so unbiased), in the form's address.
func NewFormID() string {
	const alphabet = "abcdefghijkmnpqrstuvwxyz23456789"
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(b)
}

// formCopy is what the form host may read of a form's definition: its
// trigger, inputs schema and the types it uses, never the steps.
func formCopy(def *wd.Definition) []byte {
	out := map[string]json.RawMessage{}
	if t, err := json.Marshal(def.Trigger); err == nil {
		out["trigger"] = t
	}
	if def.RawInputs != nil {
		if in, err := json.Marshal(def.RawInputs); err == nil {
			out["inputs"] = in
		}
	}
	if len(def.RawTypes) > 0 {
		if ty, err := json.Marshal(def.RawTypes); err == nil {
			out["types"] = ty
		}
	}
	if f := ReachFields(def); len(f) > 0 {
		out["reach"], _ = json.Marshal(f)
	}
	raw, _ := json.Marshal(out)
	return raw
}

var (
	bodyFieldRe  = regexp.MustCompile(`trigger\.body\.([A-Za-z_][A-Za-z0-9_]*)`)
	respondentRe = regexp.MustCompile(`trigger\.form\.respondent\.phone`)
)

// ReachFields are the form fields holding phones the workflow messages
// with notify@1 message ("$respondent" for the phone the form verified):
// the form's thank-you page offers to send those updates on WhatsApp or
// Telegram (no-technical-steps N11).
func ReachFields(def *wd.Definition) []string {
	var out []string
	def.Walk(func(st *wd.Step) {
		if st.Type != "connector" || st.Connector != "notify@1" || st.Action != "message" {
			return
		}
		phone, _ := st.Input["phone"].(string)
		for _, m := range bodyFieldRe.FindAllStringSubmatch(phone, -1) {
			if !slices.Contains(out, m[1]) {
				out = append(out, m[1])
			}
		}
		if respondentRe.MatchString(phone) && !slices.Contains(out, "$respondent") {
			out = append(out, "$respondent")
		}
	})
	return out
}
