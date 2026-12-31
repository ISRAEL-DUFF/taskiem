package api

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/ops"
)

// The phone app's versions (docs/operator-console.md#app-versions): how many
// phones use each, and the lowest one served, below which the app asks to be
// updated and does nothing else (GET /v1/app/config). Raising it shuts people
// out until they update, so two agree; lowering it lets them back in, so one
// does it at once.

func (s *Server) opsAppVersionRoutes(r chi.Router) {
	r.Get("/app-versions", s.opsAppVersions)
	r.Post("/app-versions/lower", s.opsAppLower)
}

type opsAppVersion struct {
	// Version is nil for an app from before it said which it is.
	Version *string   `json:"version"`
	Android int64     `json:"android"`
	IOS     int64     `json:"ios"`
	Latest  time.Time `json:"latest"`
	// Old is that it is below the lowest served now.
	Old bool `json:"old" db:"-"`
}

type opsAppMinimum struct {
	Version  string    `json:"version"`
	Was      string    `json:"was"`
	Reason   string    `json:"reason"`
	AskedBy  string    `json:"asked_by"`
	Approved string    `json:"approved_by"`
	At       time.Time `json:"at"`
}

// compareVersions orders "1.2.0" and "1.10.0" as the app does.
func compareVersions(a, b string) int {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range 3 {
		var p, q int
		if i < len(x) {
			p, _ = strconv.Atoi(x[i])
		}
		if i < len(y) {
			q, _ = strconv.Atoi(y[i])
		}
		if c := cmp.Compare(p, q); c != 0 {
			return c
		}
	}
	return 0
}

// opsApp is what App versions shows: phones used in the last 30 days, newest
// version first, and the lowest served.
type opsApp struct {
	Versions []opsAppVersion `json:"versions"`
	Minimum  string          `json:"minimum"`
	Past     []opsAppMinimum `json:"past"`
	// last is the one staff set last; nil when none was.
	last *string
}

func (s *Server) opsAppTx(ctx context.Context, tx pgx.Tx) (a opsApp, err error) {
	if a.Versions, err = opsRows[opsAppVersion](ctx, tx, `SELECT version, android, ios, latest FROM taskiem_ops_app_versions()`); err != nil {
		return a, err
	}
	if a.Past, err = opsRows[opsAppMinimum](ctx, tx, `SELECT version, was, reason, asked_by, approved_by, set_at FROM taskiem_ops_app_minimums()`); err != nil {
		return a, err
	}
	if len(a.Past) > 0 {
		a.last = &a.Past[0].Version
		a.Minimum = a.Past[0].Version
	} else {
		a.Minimum = s.appMinimum()
	}
	slices.SortFunc(a.Versions, func(x, y opsAppVersion) int {
		if x.Version == nil || y.Version == nil {
			return cmp.Compare(btoi(x.Version == nil), btoi(y.Version == nil))
		}
		return compareVersions(*y.Version, *x.Version)
	})
	for i, v := range a.Versions {
		a.Versions[i].Old = v.Version != nil && compareVersions(*v.Version, a.Minimum) < 0
	}
	return a, nil
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// raise says how many phones a new lowest version would shut out until they
// update, of how many. It refuses one that some kind of phone cannot reach:
// nobody there uses it yet, so it may not be in the store.
func (a opsApp) raise(version string) (older, phones int64, err error) {
	if compareVersions(version, a.Minimum) <= 0 {
		return 0, 0, refuse("version %s is the lowest served already: to serve older ones, one person lowers it at once on App versions", a.Minimum)
	}
	for _, os := range []struct {
		name string
		of   func(opsAppVersion) int64
	}{{"Android phone", func(v opsAppVersion) int64 { return v.Android }}, {"iPhone", func(v opsAppVersion) int64 { return v.IOS }}} {
		var all, there int64
		for _, v := range a.Versions {
			n := os.of(v)
			all += n
			if v.Version != nil && compareVersions(*v.Version, version) >= 0 {
				there += n
			}
		}
		if all > 0 && there == 0 {
			return 0, 0, refuse("no %s uses version %s or newer yet, so everyone on one would be shut out: wait until it is in the store and someone has it", os.name, version)
		}
		phones += all
		older += all - there
	}
	if phones == 0 {
		return 0, 0, refuse("no phone used the app in the last 30 days, so nothing shows that version %s is in the stores", version)
	}
	return older, phones, nil
}

// opsAppVersions is GET /v1/ops/app-versions.
func (s *Server) opsAppVersions(w http.ResponseWriter, r *http.Request) {
	var a opsApp
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) (err error) {
		a, err = s.opsAppTx(r.Context(), tx)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	waiting, err := ops.Requests(r.Context(), s.Store.Pool, true)
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	asked := ""
	for _, q := range waiting {
		if q.Kind == "app.minimum" {
			asked = q.TargetName
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"versions": a.Versions, "minimum": a.Minimum, "past": a.Past, "asked": asked})
}

// opsAppLower is POST /v1/ops/app-versions/lower: older apps are served again.
func (s *Server) opsAppLower(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Version string     `json:"version"`
		Reason  string     `json:"reason"`
		StepUp  *opsStepUp `json:"step_up"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if !appVersionLike.MatchString(req.Version) {
		writeErr(w, http.StatusUnprocessableEntity, "write the version as 1.2.0")
		return
	}
	reason, ok := opsReason(w, req.Reason)
	if !ok || !s.checkOpsStepUp(w, r, req.StepUp, "ops.app.lower", req.Version) {
		return
	}
	ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		a, err := s.opsAppTx(ctx, tx)
		if err != nil {
			return err
		}
		if compareVersions(req.Version, a.Minimum) >= 0 {
			return refuse("version %s is the lowest served now: raising it takes two people", a.Minimum)
		}
		if err := setAppMinimumTx(ctx, tx, req.Version, a.Minimum, a.last, reason, actor, actor); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, actor, "ops.app.lower", req.Version, map[string]any{"reason": reason, "was": a.Minimum})
	}); err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	s.lookAtContent(ctx)
	w.WriteHeader(http.StatusNoContent)
}

func setAppMinimumTx(ctx context.Context, tx pgx.Tx, version, was string, last *string, reason, asked, by string) error {
	var set bool
	if err := tx.QueryRow(ctx, `SELECT taskiem_ops_app_minimum_set($1, $2, $3, $4, $5, $6)`, version, was, last, reason, asked, by).Scan(&set); err != nil {
		return err
	}
	if !set {
		return refuse("someone else has just changed the lowest version: open the page again")
	}
	return nil
}

// appMinimumAsk is what a second person reads: Was the lowest served then,
// and how many Phones of those in use would have to update.
type appMinimumAsk struct {
	Version string `json:"version"`
	Was     string `json:"was"`
	Older   int64  `json:"older"`
	Phones  int64  `json:"phones"`
}

// opsAppRaise raises the lowest version of the app served. It can be
// lowered again, so an Owner alone does it at once.
var opsAppRaise = opsRequestKind{title: "Ask everyone to update the app", ask: ops.AppVersions, approve: ops.AppVersions,
	check: func(s *Server, r *http.Request, _ string, detail json.RawMessage) (string, string, any, error) {
		var q appMinimumAsk
		if err := json.Unmarshal(detail, &q); err != nil || !appVersionLike.MatchString(q.Version) {
			return "", "", nil, fmt.Errorf("%w: write the version as 1.2.0", errBadRequest)
		}
		err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) error {
			a, err := s.opsAppTx(r.Context(), tx)
			if err != nil {
				return err
			}
			q.Was = a.Minimum
			q.Older, q.Phones, err = a.raise(q.Version)
			return err
		})
		return "app", "Version " + q.Version, q, err
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, _ func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
		var d appMinimumAsk
		if err := json.Unmarshal(q.Detail, &d); err != nil {
			return nil, err
		}
		a, err := s.opsAppTx(ctx, tx)
		if err != nil {
			return nil, err
		}
		if a.Minimum != d.Was {
			return nil, refuse("the lowest version was %s when this was asked, and is %s now: refuse this one, and ask again", d.Was, a.Minimum)
		}
		older, _, err := a.raise(d.Version)
		if err != nil {
			return nil, err
		}
		if err := setAppMinimumTx(ctx, tx, d.Version, d.Was, a.last, q.Reason, "operator:"+q.AskedBy, actor); err != nil {
			return nil, err
		}
		return func(map[string]any) { s.lookAtContent(ctx) }, ops.AuditTx(ctx, tx, actor, "ops.app.minimum", d.Version,
			map[string]any{"reason": q.Reason, "was": d.Was, "older": older, "asked_by": q.AskedBy, "request": q.ID})
	}}
