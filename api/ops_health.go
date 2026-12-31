package api

import (
	"net/http"
	"slices"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/ops"
)

// How Taskiem itself runs (docs/operator-console.md#background-jobs): its
// background jobs, the queues its workers take steps from, the clean-up of
// old runs and the server's backups. Nothing of any business.

func (s *Server) opsHealthRoutes(r chi.Router) {
	r.Get("/health/jobs", s.opsJobs)
	r.Post("/health/jobs/{job}/off", s.opsJobOff)
}

type opsJob struct {
	Job   string `json:"job"`
	Group string `json:"group"`
	What  string `json:"what"`
	Money bool   `json:"money"`
	// State is running, stopped or off.
	State       string    `json:"state"`
	LastOK      time.Time `json:"last_ok_at"`
	IdleSeconds int64     `json:"idle_seconds"`
	LateSeconds int64     `json:"late_seconds"`
	// SomeFailed is for how many businesses it failed in the last round in
	// which it did, within a day.
	SomeFailed int        `json:"some_failed"`
	SomeAt     *time.Time `json:"some_at"`
	OffAt      *time.Time `json:"off_at"`
	// Why it cannot finish, why it failed for some, and who switched it off
	// and why: for those who put it right.
	Error     string  `json:"error,omitempty"`
	SomeError string  `json:"some_error,omitempty"`
	OffBy     *string `json:"off_by,omitempty"`
	OffWhy    *string `json:"off_why,omitempty"`
}

type opsQueue struct {
	Pool    string `json:"pool"`
	Queue   string `json:"queue"`
	Workers int    `json:"workers"`
	Waiting int64  `json:"waiting"`
	Working int64  `json:"working"`
	// OldestSeconds is how long the first of those waiting has.
	OldestSeconds int64 `json:"oldest_seconds"`
	// State is ok, behind (they have waited too long) or nobody (and no
	// worker takes them).
	State string `json:"state"`
}

type opsCleanUp struct {
	// On is that old runs are archived and deleted at all.
	On            bool  `json:"on"`
	Runs          int64 `json:"runs"`
	Failing       int64 `json:"failing"`
	OldestSeconds int64 `json:"oldest_seconds"`
	Behind        bool  `json:"behind"`
}

// opsJobs is GET /v1/ops/health/jobs.
func (s *Server) opsJobs(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	states, err := jobwatch.States(ctx, s.Store.Pool)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	queues, err := jobwatch.Queues(ctx, s.Store.Pool)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	old, err := jobwatch.OldRuns(ctx, s.Store.Pool)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	on := slices.ContainsFunc(states, func(j jobwatch.State) bool { return j.Name == jobwatch.RunCleanUp && j.Off == nil })
	clean := opsCleanUp{On: on, Runs: old.Runs, Failing: old.Failing, OldestSeconds: int64(old.Oldest.Seconds()), Behind: on && old.Behind()}
	why := ops.Can(operatorFrom(ctx).Roles, ops.HealthManage)
	jobs := []opsJob{}
	for _, j := range states {
		o := opsJob{Job: j.Name, Group: j.Group, What: j.What, Money: j.Money, State: "running", LastOK: j.LastOK,
			IdleSeconds: int64(j.Idle.Seconds()), LateSeconds: int64(j.Late.Seconds()), SomeFailed: j.Some, SomeAt: j.SomeAt, OffAt: j.Off}
		switch {
		case j.Off != nil:
			o.State = "off"
		case j.Stopped:
			o.State = "stopped"
		}
		if why {
			o.Error, o.SomeError, o.OffBy, o.OffWhy = j.Error, j.SomeError, j.OffBy, j.OffWhy
		}
		jobs = append(jobs, o)
	}
	qs := []opsQueue{}
	for _, q := range queues {
		o := opsQueue{Pool: q.Pool, Queue: q.Queue, Workers: q.Workers, Waiting: q.Ready, Working: q.Leased, OldestSeconds: int64(q.Oldest.Seconds()), State: "ok"}
		switch {
		case q.Behind() && q.Nobody():
			o.State = "nobody"
		case q.Behind():
			o.State = "behind"
		}
		qs = append(qs, o)
	}
	writeJSON(w, http.StatusOK, map[string]any{"jobs": jobs, "queues": qs, "clean_up": clean, "grafana_url": s.Ops.GrafanaURL})
}

// opsJobOff is POST /v1/ops/health/jobs/{job}/off {reason}: a job that
// stopped because someone switched it off is no alarm. One that runs again
// is watched again by itself.
func (s *Server) opsJobOff(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	j, ok := jobwatch.Find(chi.URLParam(r, "job"))
	if !ok {
		writeErr(w, http.StatusNotFound, "there is no such job")
		return
	}
	reason, ok := opsReason(w, req.Reason)
	if !ok || !s.checkOpsStepUp(w, r, req.StepUp, "ops.job.off", j.Name) {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		off, err := jobwatch.SwitchedOff(ctx, tx, j, o.Actor(), reason)
		if err != nil {
			return err
		}
		if !off {
			return refuse("only a job that has stopped can be marked as switched off, and this one has not")
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.job.off", j.Name, map[string]any{"reason": reason})
	}); err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
