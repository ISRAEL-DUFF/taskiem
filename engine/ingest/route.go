package ingest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/capability"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/settlements"
)

// subscriber is a workflow subscribed to a connector trigger.
type subscriber struct {
	workflow   uuid.UUID
	version    int
	events     []string
	connection *string
	options    map[string]any
}

// loadSubscribers reads the workflows subscribed to a connector trigger in
// the tenant tx is scoped to; owner, when set, keeps only that workflow (a
// remotely registered trigger).
func loadSubscribers(ctx context.Context, tx pgx.Tx, env, ref, name string, owner uuid.UUID) ([]subscriber, error) {
	rows, err := tx.Query(ctx, `SELECT workflow_id, version, COALESCE(events, '{}'), connection, options FROM triggers
		WHERE type = 'connector_event' AND environment = $1 AND connector = $2 AND trigger_name = $3 AND ($4::uuid IS NULL OR workflow_id = $4)`,
		env, ref, name, nullUUID(owner))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var subs []subscriber
	for rows.Next() {
		var s subscriber
		var opts []byte
		if err := rows.Scan(&s.workflow, &s.version, &s.events, &s.connection, &opts); err != nil {
			return nil, err
		}
		if len(opts) > 0 {
			_ = json.Unmarshal(opts, &s.options)
		}
		subs = append(subs, s)
	}
	return subs, rows.Err()
}

// target is a tenant an event is delivered into: the one whose URL it
// came to, or a sub-tenant it was routed to.
type target struct {
	tenant     uuid.UUID
	connection string // the connection subscribers' filters compare with
	throttled  bool
	subs       []subscriber
}

// eventItem is one verified event of a delivery.
type eventItem struct {
	conn                      *connector.Connector
	ref, name, env            string
	event, dedup, correlation string
	body, item                any
	split, test               bool
}

// deliverInto delivers an event into one tenant: the signal to runs
// waiting on its correlation, then a run of every subscribed workflow, each
// deduplicated on the event's dedup key. On failure it has answered the
// delivery (503 so the provider retries, 429, 423) and returns false.
func (h *Handler) deliverInto(ctx context.Context, w http.ResponseWriter, r *http.Request, t target, ev eventItem) (map[string]any, bool) {
	// A connector that reads the event's own key (OPay's is encrypted to
	// this tenant's connection) keys it here: a retry the provider signed
	// again is still the same event.
	if keyer := keyerOf(ev); keyer != nil && !ev.test {
		key, err := h.key(ctx, keyer, t.tenant, ev.env, ev.conn, t.connection, ev.body)
		if err != nil {
			h.unavailable(w, r, fmt.Errorf("keying the event: %w", err))
			return nil, false
		}
		if key != "" {
			ev.dedup = key
		}
	}
	out := map[string]any{"event": ev.event}
	payload := map[string]any{"event": ev.event, "body": ev.body}
	trig := map[string]any{"type": "connector_event", "connector": ev.ref, "trigger": ev.name, "event": ev.event, "body": ev.body}
	if ev.split {
		payload["item"], trig["item"] = ev.item, ev.item
	}
	if ev.test {
		out["test"], trig["test"] = true, true
	}
	if ev.correlation != "" {
		woke, fresh, err := h.Store.DeliverSignalOnce(ctx, t.tenant, ev.env, ev.ref+":"+ev.name, ev.correlation, ev.dedup, payload)
		if err != nil {
			h.unavailable(w, r, err)
			return nil, false
		}
		out["signalled"], out["duplicate"] = len(woke), !fresh
	}
	normal, n, started, ok := h.deliverNormalised(ctx, w, r, t, ev)
	if !ok {
		return nil, false
	}
	if n > 0 {
		out["normalised"] = n
	}
	runs := append([]uuid.UUID{}, started...)
	for _, s := range t.subs {
		if capabilitySub(s) || (len(s.events) > 0 || ev.test) && !slices.Contains(s.events, ev.event) {
			continue
		}
		if s.connection != nil && *s.connection != t.connection {
			continue
		}
		runTrig := trig
		if enrich := ev.conn.Enrichers[ev.name]; enrich != nil {
			body, err := h.enrich(ctx, enrich, t.tenant, ev.env, ev.conn, t.connection, s.options, ev.body)
			if err != nil {
				h.unavailable(w, r, fmt.Errorf("completing the event: %w", err))
				return nil, false
			}
			runTrig = maps.Clone(trig)
			runTrig["body"] = body
		}
		// Signals above were delivered whatever the tenant's limits; a
		// refused start fails the delivery so the provider retries, and
		// the retry's signal is recognised as a duplicate.
		run, _, err := h.Store.StartRun(ctx, runtime.StartRequest{
			TenantID: t.tenant, WorkflowID: s.workflow, Version: s.version, Environment: ev.env,
			Trigger: runTrig, StartedBy: "connector:" + ev.ref, TriggerID: "event/" + s.workflow.String() + "/" + ev.env, DedupKey: ev.dedup,
			Throttled: t.throttled, TriggerPII: triggerPII(ev), WhenUnpaid: eventUnpaid(normal),
		})
		if le, ok := runtime.IsLimit(err); ok {
			limited(w, le)
			return nil, false
		}
		if errors.Is(err, runtime.ErrTenantSuspended) {
			h.suspended(w, r, t.tenant)
			return nil, false
		}
		if ce := (*runtime.CapabilityError)(nil); errors.As(err, &ce) {
			// A capability step this environment's connections cannot
			// run: a retry would not help, so the provider is not asked
			// for one.
			h.Logger.Warn("event not started: capability", "tenant", t.tenant, "workflow", s.workflow, "env", ev.env, "err", ce.Error())
			out["refused"] = append(asList(out["refused"]), ce.Error())
			continue
		}
		if err != nil {
			h.unavailable(w, r, err)
			return nil, false
		}
		runs = append(runs, run.ID)
	}
	out["runs"] = runs
	return out, true
}

func keyerOf(ev eventItem) connector.Keyer {
	if ev.conn == nil {
		return nil
	}
	return ev.conn.Keyers[ev.name]
}

// routeEvent delivers an event a partner received into each of its
// sub-tenants whose connection lists the event's key (decision 0031), as
// if it had arrived at that sub-tenant's own URL: same signal, same dedup
// key, the sub-tenant's own subscribers, limits and suspension. Which
// sub-tenants hold the key, the record of where the event went and its
// audit in both chains come from taskiem_partner_route_event, the only
// step that crosses tenants; it routes nothing for a tenant that is not a
// partner. An event that matches no sub-tenant is recorded for the partner
// and alerted once a day per key. It returns how many sub-tenants the
// event reached; false when it has answered the delivery with an error.
func (h *Handler) routeEvent(ctx context.Context, w http.ResponseWriter, r *http.Request, partner uuid.UUID, field, key string, ev eventItem) (int, bool) {
	type routed struct {
		sub        *uuid.UUID
		connection *string
		fresh      bool
	}
	var targets []routed
	err := db.InTenantTx(ctx, h.Store.Pool, []uuid.UUID{partner}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT sub_tenant, connection, fresh FROM taskiem_partner_route_event($1, $2, $3, $4, $5, $6, $7)`,
			ev.env, ev.ref, ev.name, field, key, ev.event, ev.dedup)
		if err != nil {
			return err
		}
		targets, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (routed, error) {
			var t routed
			return t, row.Scan(&t.sub, &t.connection, &t.fresh)
		})
		if err != nil {
			return err
		}
		for _, t := range targets {
			if t.sub != nil || !t.fresh {
				continue
			}
			day := time.Now().UTC().Format(time.DateOnly)
			_, err := alerts.Notify(ctx, tx, partner, alerts.Alert{
				Kind:  alerts.EventUnrouted,
				Dedup: ev.ref + ":" + ev.name + ":" + ev.env + ":" + key + ":" + day,
				Title: fmt.Sprintf("A %s event matched none of your sub-tenants", ev.ref),
				Body: fmt.Sprintf("A verified %s %s event (%s) in %s names %s %q, which no sub-tenant's %s connection lists, nor one of your own. "+
					"It was delivered to your organisation only. If it belongs to a customer, add the value to that sub-tenant's connection "+
					"(PUT /v1/partner/sub-tenants/{sub}/connections/{id}/credentials); GET /v1/partner/event-routes?status=unrouted lists such events. "+
					"Alerted once a day per value.",
					ev.ref, ev.name, ev.event, ev.env, field, key, ev.conn.Manifest.ID),
				Detail: map[string]any{"connector": ev.ref, "trigger": ev.name, "event": ev.event, "environment": ev.env, "field": field, "route_key": key, "dedup": ev.dedup},
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		h.unavailable(w, r, fmt.Errorf("routing to sub-tenants: %w", err))
		return 0, false
	}
	n := 0
	for _, t := range targets {
		if t.sub == nil {
			continue
		}
		// The sub-tenant's own gate, as at its own URL.
		conn := ""
		if t.connection != nil {
			conn = *t.connection
		}
		throttled, exists, ok := h.admit(ctx, w, r, target{tenant: *t.sub, connection: conn}, ev)
		if !ok {
			return 0, false
		}
		if !exists {
			continue // deleted since it was routed
		}
		var subs []subscriber
		if err := db.InTenantTx(ctx, h.Store.Pool, []uuid.UUID{*t.sub}, func(tx pgx.Tx) error {
			var err error
			subs, err = loadSubscribers(ctx, tx, ev.env, ev.ref, ev.name, uuid.Nil)
			return err
		}); err != nil {
			h.unavailable(w, r, err)
			return 0, false
		}
		if _, ok := h.deliverInto(ctx, w, r, target{tenant: *t.sub, connection: conn, throttled: throttled, subs: subs}, ev); !ok {
			return 0, false
		}
		n++
	}
	return n, true
}

// admit applies a tenant's own ingest gate to an event delivered into it
// from elsewhere (a partner's subscription, Taskiem's platform app), as
// at its own URL: its ceiling (429), its suspension (423) and its soft
// rate (throttled: the runs it starts wait as queued). exists is false for
// a tenant that no longer exists; ok false means the delivery has been
// answered with an error. A suspended tenant's money is recorded first.
func (h *Handler) admit(ctx context.Context, w http.ResponseWriter, r *http.Request, t target, ev eventItem) (throttled, exists, ok bool) {
	tenant := t.tenant
	g, err := h.gate(ctx, tenant)
	switch {
	case errors.Is(err, errBusy):
		w.Header().Set("Retry-After", "1")
		replyErr(w, http.StatusTooManyRequests, "ingest rate exceeded")
		return false, false, false
	case err != nil:
		h.unavailable(w, r, err)
		return false, false, false
	case g.hard == nil:
		return false, false, true
	case g.suspended:
		h.refuseSuspended(ctx, w, r, t, ev)
		return false, false, false
	}
	if !g.hard.Allow() {
		h.Store.LimitHit(ctx, tenant, "ingest_ceiling")
		w.Header().Set("Retry-After", "1")
		reply(w, http.StatusTooManyRequests, map[string]string{"error": "ingest rate exceeded", "code": "rate_limited"})
		return false, false, false
	}
	return !g.soft.Allow(), true, true
}

// eventUnpaid is what a run the normalised event starts does on an unpaid
// plan: a customer's payment is still acted on until orders stop.
func eventUnpaid(event string) runtime.WhenUnpaid {
	switch event {
	case "payment.received", "virtual_account.credited", "pos.sale":
		// Paid online, into an account number, or on the card machine.
		return runtime.UnpaidUntilOrdersStop
	}
	return runtime.UnpaidRefused
}

// normalEvent is a rail's normalised event read out of a delivery.
type normalEvent struct {
	name   string
	spec   *capability.Event
	fields map[string]any
	body   any // the delivery as the rail meant it
}

// normalised reads the rail's normalised event out of a delivery
// (connector/v1 rule 16); nil when it is none.
func (h *Handler) normalised(ctx context.Context, t target, ev eventItem) (*normalEvent, error) {
	if ev.conn == nil || len(ev.conn.Manifest.Events) == 0 || ev.test {
		return nil, nil
	}
	body := ev.body
	if enrich := ev.conn.Enrichers[ev.name]; enrich != nil {
		// The delivery as the rail meant it (OPay's is encrypted): the
		// mapping reads that, not the envelope.
		b, err := h.enrich(ctx, enrich, t.tenant, ev.env, ev.conn, t.connection, nil, ev.body)
		if err != nil {
			return nil, fmt.Errorf("completing the event: %w", err)
		}
		body = b
	}
	act := map[string]any{"body": body, "headers": map[string]any{}, "query": map[string]any{}, "item": ev.item}
	name, fields, err := ev.conn.Manifest.EventOf(ev.name, act)
	if err != nil {
		return nil, nil //nolint:nilerr // none, or a delivery its mapping cannot read
	}
	spec, ok := capability.GetEvent(name)
	if !ok {
		return nil, nil
	}
	return &normalEvent{name: name, spec: spec, fields: fields, body: body}, nil
}

// recordMoney keeps a rail's normalised event in the money log. The log
// hears every movement in prod, whether or not a workflow listens (decision
// 0045); the books' events are records of money, not movements of it. A
// failed write is answered 503 so the rail delivers again; the log keeps
// it once.
func (h *Handler) recordMoney(ctx context.Context, t target, ev eventItem, n *normalEvent) error {
	if h.MoneyLog == nil || ev.env != "prod" || n.spec.Kind != "rail" {
		return nil
	}
	if _, err := h.MoneyLog.RecordEvent(ctx, t.tenant, ev.env, ev.conn.Manifest.ID, t.connection, n.name, n.fields); err != nil {
		return err
	}
	if n.name != settlements.Event {
		return nil
	}
	// What the rail paid to the business's bank is not a movement of its
	// own: it is kept as a payout of sales the log has.
	return db.InTenantTx(ctx, h.MoneyLog.Pool, []uuid.UUID{t.tenant}, func(tx pgx.Tx) error {
		channel, err := h.MoneyLog.Channel(ctx, tx, t.tenant, ev.env, ev.conn.Manifest.ID, t.connection)
		if err != nil {
			return err
		}
		return settlements.Heard(ctx, tx, t.tenant, channel, ev.conn.Manifest.Name, n.fields, time.Now())
	})
}

// refuseSuspended refuses verified events for a suspended tenant with 423,
// as suspended does, once the money they tell of is in its money log: its
// wallet or its rail took the money whatever Taskiem does, and a rail that
// stops retrying before the resume would not tell of it again. Nothing
// else is done with them: no run starts and none is woken. Delivered again
// after the resume, each is the same entry.
func (h *Handler) refuseSuspended(ctx context.Context, w http.ResponseWriter, r *http.Request, t target, evs ...eventItem) {
	for _, ev := range evs {
		n, err := h.normalised(ctx, t, ev)
		if err == nil && n != nil {
			err = h.recordMoney(ctx, t, ev, n)
		}
		if err != nil {
			h.unavailable(w, r, err)
			return
		}
	}
	h.suspended(w, r, t.tenant)
}

// deliverNormalised delivers the rail's normalised event for a delivery
// (connector/v1 rule 16), if it is one: to runs waiting on it (an
// await_settlement waits on paystack@1:payout.settled correlated on the
// payout_id, whichever rail it is), and as a new run of every workflow
// whose capability_event trigger lists it. It reports the runs it woke and
// started; on failure it has answered the delivery. The name is the
// normalised event's, "" for none.
func (h *Handler) deliverNormalised(ctx context.Context, w http.ResponseWriter, r *http.Request, t target, ev eventItem) (string, int, []uuid.UUID, bool) {
	n, err := h.normalised(ctx, t, ev)
	if err == nil && n != nil {
		err = h.recordMoney(ctx, t, ev, n)
	}
	if err != nil {
		h.unavailable(w, r, err)
		return "", 0, nil, false
	}
	if n == nil {
		return "", 0, nil, true // the trigger's own signal went out
	}
	name, spec, fields, body := n.name, n.spec, n.fields, n.body
	woken := 0
	corr := fmt.Sprint(fields[spec.Correlation])
	if fields[spec.Correlation] != nil && corr != "" {
		woke, _, err := h.Store.DeliverSignalOnce(ctx, t.tenant, ev.env, capability.SignalName(ev.ref, name), corr, ev.dedup+":"+name,
			map[string]any{"event": name, "fields": fields})
		if err != nil {
			h.unavailable(w, r, err)
			return "", 0, nil, false
		}
		woken = len(woke)
	}
	var runs []uuid.UUID
	for _, s := range t.subs {
		if !capabilitySub(s) || !slices.Contains(s.events, name) || (s.connection != nil && *s.connection != t.connection) {
			continue
		}
		trig := map[string]any{"type": "capability_event", "event": name, "fields": fields, "connector": ev.ref, "trigger": ev.name, "body": body}
		if s.connection != nil {
			trig["connection"] = *s.connection
		}
		run, _, err := h.Store.StartRun(ctx, runtime.StartRequest{
			TenantID: t.tenant, WorkflowID: s.workflow, Version: s.version, Environment: ev.env,
			Trigger: trig, StartedBy: "connector:" + ev.ref, TriggerID: "event/" + s.workflow.String() + "/" + ev.env, DedupKey: ev.dedup + ":" + name,
			Throttled: t.throttled, WhenUnpaid: eventUnpaid(name),
		})
		if le, ok := runtime.IsLimit(err); ok {
			limited(w, le)
			return "", 0, nil, false
		}
		if errors.Is(err, runtime.ErrTenantSuspended) {
			h.suspended(w, r, t.tenant)
			return "", 0, nil, false
		}
		if ce := (*runtime.CapabilityError)(nil); errors.As(err, &ce) {
			h.Logger.Warn("event not started: capability", "tenant", t.tenant, "workflow", s.workflow, "env", ev.env, "err", ce.Error())
			continue
		}
		if err != nil {
			h.unavailable(w, r, err)
			return "", 0, nil, false
		}
		runs = append(runs, run.ID)
	}
	return name, woken, runs, true
}

func asList(v any) []string {
	l, _ := v.([]string)
	return l
}

// triggerPII is the trigger's declared personal data (connector/v1 rule
// 21) as paths under the run's trigger.
func triggerPII(ev eventItem) []pii.Path {
	if ev.conn == nil {
		return nil
	}
	spec := ev.conn.Manifest.Triggers[ev.name]
	out := make([]pii.Path, 0, len(spec.PII))
	for _, p := range spec.PII {
		out = append(out, pii.Path{Segments: strings.Split(p.Field, "."), Category: p.Category})
	}
	return out
}
