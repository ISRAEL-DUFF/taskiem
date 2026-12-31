package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/stuckwatch"
	"github.com/israel-duff/taskiem/engine/voice"
)

// Work that waits and should not (docs/operator-console.md#stuck-work), and
// how the connected services and the server's own keys are
// (docs/operator-console.md#connected-services).

// opsStuckShown is how many businesses of one kind are listed.
const opsStuckShown = 50

type opsStuckBusiness struct {
	Tenant uuid.UUID `json:"tenant_id"`
	// Business is null for a person's own space, which staff never open.
	Business *string    `json:"business"`
	Count    int64      `json:"count"`
	Oldest   *time.Time `json:"oldest_at"`
	// Services are the connected services, or the kinds of thing, it is.
	Services []string `json:"services"`
	// Fault is the kind of what was said last, never the words.
	Fault *opsFaultKind `json:"fault"`
}

type opsStuckKind struct {
	Kind       string             `json:"kind"`
	One        string             `json:"one"`
	More       string             `json:"more"`
	Alarm      string             `json:"alarm"`
	Again      bool               `json:"again"`
	Count      int64              `json:"count"`
	Oldest     *time.Time         `json:"oldest_at"`
	Businesses int                `json:"businesses"`
	List       []opsStuckBusiness `json:"list"`
}

func (s *Server) opsStuckRoutes(r chi.Router) {
	r.Get("/health/stuck", s.opsStuck)
	r.Post("/health/stuck/{kind}/{id}/again", s.opsStuckAgain)
	r.Get("/health/services", s.opsServices)
}

// opsStuck is GET /v1/ops/health/stuck.
func (s *Server) opsStuck(w http.ResponseWriter, r *http.Request) {
	var items []stuckwatch.Item
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		items, err = stuckwatch.List(r.Context(), tx, "")
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	kinds := make([]opsStuckKind, len(stuckwatch.Kinds))
	at := map[string]*opsStuckKind{}
	for i, k := range stuckwatch.Kinds {
		kinds[i] = opsStuckKind{Kind: k.Name, One: k.One, More: k.More, Alarm: k.Alarm, Again: k.Again, List: []opsStuckBusiness{}}
		at[k.Name] = &kinds[i]
	}
	for _, x := range items { // the oldest first
		k := at[x.Kind]
		if k == nil {
			continue
		}
		k.Count += x.N
		k.Businesses++
		if k.Oldest == nil {
			k.Oldest = x.Oldest
		}
		if len(k.List) < opsStuckShown {
			b := opsStuckBusiness{Tenant: x.Tenant, Business: x.Business, Count: x.N, Oldest: x.Oldest, Services: nonNil(x.Whats)}
			if x.Error != nil {
				b.Fault = opsTextFault(*x.Error)
			}
			k.List = append(k.List, b)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"kinds": kinds})
}

// opsStuckAgain is POST /v1/ops/health/stuck/{kind}/{id}/again {reason}: what
// waits in one business is tried again now, as it would be by itself later.
// Nothing of it is changed.
func (s *Server) opsStuckAgain(w http.ResponseWriter, r *http.Request) {
	k, ok := stuckwatch.Find(chi.URLParam(r, "kind"))
	if !ok || !k.Again {
		writeErr(w, http.StatusNotFound, "nothing of that kind can be tried again")
		return
	}
	id, ok := opsID(w, r, "id", "organisation")
	if !ok {
		return
	}
	reason, ok := s.opsReasonFor(w, r, "ops.stuck.again", k.Name+"/"+id.String())
	if !ok {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	if (k.Name == stuckwatch.Tables || k.Name == stuckwatch.TableKeys) && !s.Tables.Available() {
		s.opsDataFail(w, r, refuse("data tables are not set up on this Taskiem"))
		return
	}
	if err := s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		list, err := stuckwatch.List(ctx, tx, k.Name)
		if err != nil {
			return err
		}
		n := int64(0)
		for _, x := range list {
			if x.Tenant == id {
				n = x.N
			}
		}
		if n == 0 {
			return refuse("nothing waits here any more")
		}
		if k.Queue {
			if err := tx.QueryRow(ctx, `SELECT taskiem_ops_stuck_again($1, $2)`, k.Name, id).Scan(&n); err != nil {
				return err
			}
		}
		if err := widen(id); err != nil {
			return err
		}
		if k.Name == stuckwatch.Webhooks {
			// Applied again, which puts back one that was lost.
			if _, err := tx.Exec(ctx, `UPDATE remote_subscriptions SET applied_hash = NULL, next_attempt_at = now(), attempts = 0, updated_at = now()
				WHERE tenant_id = $1 AND desired = 'present' AND (failing_since IS NOT NULL OR expires_at < now())`, id); err != nil {
				return err
			}
		}
		detail := map[string]any{"reason": reason, "kind": k.Name, "count": n}
		if err := tenantAudit(r, tx, id, o.Actor(), "stuck.again", id.String(), detail); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.stuck.again", id.String(), detail)
	}); err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	// These ask another service, which takes its time.
	var ask func(ctx context.Context) error
	switch k.Name {
	case stuckwatch.Tables:
		ask = func(ctx context.Context) error {
			_, err := s.Tables.EnsureProject(ctx, id)
			if errors.Is(err, datatables.ErrProvisioning) {
				return nil // someone else is at it
			}
			return err
		}
	case stuckwatch.TableKeys:
		ask = func(ctx context.Context) error { return s.Tables.Renew(ctx, id) }
	case stuckwatch.OwnKeys:
		// What waited for the key goes on within a minute of its answering.
		ask = func(ctx context.Context) error { _, err := s.Vault.CheckKey(ctx, id, o.Actor()); return err }
	}
	if ask != nil {
		s.background(ctx, "stuck work tried again", func(ctx context.Context) {
			if err := ask(ctx); err != nil {
				s.Logger.Warn("stuck work tried again, and it failed again", "kind", k.Name, "tenant", id, "err", stuckwatch.Words(err))
			}
		})
	}
	w.WriteHeader(http.StatusNoContent)
}

type opsService struct {
	Connector string `json:"connector"`
	Name      string `json:"name"`
	// State is ok, look (some calls got no answer), failing or quiet (none
	// was made in the last hour).
	State      string     `json:"state"`
	OK         int64      `json:"ok"`
	Refused    int64      `json:"refused"`
	Failed     int64      `json:"failed"`
	Businesses int        `json:"businesses"`
	DayOK      int64      `json:"day_ok"`
	DayRefused int64      `json:"day_refused"`
	DayFailed  int64      `json:"day_failed"`
	LastOK     *time.Time `json:"last_ok_at"`
	LastFailed *time.Time `json:"last_failed_at"`
	Since      *time.Time `json:"failing_since"`
	Fault      *string    `json:"fault"`
}

type opsPlatformKey struct {
	Key       string     `json:"key"`
	Label     string     `json:"label"`
	Down      bool       `json:"down"`
	Bad       bool       `json:"bad"`
	Warns     bool       `json:"warns"`
	Note      string     `json:"note,omitempty"`
	CheckedAt time.Time  `json:"checked_at"`
	OKAt      *time.Time `json:"ok_at"`
	Since     *time.Time `json:"bad_since"`
	EndsAt    *time.Time `json:"ends_at"`
	// Error is what it answered: for those who put it right.
	Error string `json:"error,omitempty"`
}

// opsServices is GET /v1/ops/health/services: how the services businesses
// connect answer, and the server's own keys, never a value.
func (s *Server) opsServices(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	list, err := stuckwatch.Services(ctx, s.Store.Pool)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	keys, err := stuckwatch.Keys(ctx, s.Store.Pool)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	names := map[string]string{}
	if s.Registry != nil {
		for _, c := range s.Registry.List() {
			names[c.Manifest.ID] = c.Manifest.Name
		}
	}
	services := []opsService{}
	for _, x := range list {
		o := opsService{Connector: x.Connector, Name: names[x.Connector], State: "ok", OK: x.OK, Refused: x.Refused, Failed: x.Failed, Businesses: x.Businesses,
			DayOK: x.DayOK, DayRefused: x.DayRefused, DayFailed: x.DayFailed, LastOK: x.LastOK, LastFailed: x.LastFailed, Fault: x.Fault}
		if o.Name == "" {
			o.Name = x.Connector
		}
		switch {
		case x.Failing():
			o.State, o.Since = "failing", x.FailingFrom
		case x.Look():
			o.State = "look"
		case x.OK+x.Refused+x.Failed == 0:
			o.State = "quiet"
		}
		services = append(services, o)
	}
	why := ops.Can(operatorFrom(ctx).Roles, ops.HealthManage)
	ks := []opsPlatformKey{}
	for _, k := range keys {
		o := opsPlatformKey{Key: k.Name, Label: k.Label, Down: k.Down, Bad: k.Bad, Warns: k.Warns, Note: k.Note, CheckedAt: k.CheckedAt, OKAt: k.OKAt, Since: k.BadSince, EndsAt: k.EndsAt}
		if why {
			o.Error = k.Error
		}
		ks = append(ks, o)
	}
	writeJSON(w, http.StatusOK, map[string]any{"services": services, "keys": ks})
}

// opsSpeech is what of languages and voice notes is on, on this server.
type opsSpeech struct {
	Languages []string `json:"languages"`
	// Reads is that a model reads messages in them which no word list knows.
	Reads    bool   `json:"reads"`
	Provider string `json:"provider"` // "": voice notes are not heard
	Host     string `json:"host"`
	Model    string `json:"model"`
	// EndsAt is when the provider turns the model off, when that is known.
	EndsAt *time.Time `json:"ends_at"`
}

func (s *Server) opsSpeechNow() opsSpeech {
	o := opsSpeech{Languages: []string{"English"}}
	if l := s.Languages; l != nil {
		for _, t := range l.Enabled {
			if x, ok := lang.Lookup(t); ok && x.English != "English" {
				o.Languages = append(o.Languages, x.English)
			}
		}
		o.Reads = l.Model != nil && len(o.Languages) > 1
	}
	if v := s.Voice; v != nil && v.Provider != nil {
		o.Provider, o.Model, o.EndsAt = v.Provider.Name(), v.Model, v.Ends
		if h, ok := v.Provider.(voice.Hosted); ok {
			o.Host = strings.ToLower(h.Host())
		}
	}
	return o
}
