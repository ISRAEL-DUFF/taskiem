package api

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/totals"
)

// Growth in the operator console (docs/operator-console.md#growth): how many
// trials went on to pay, which parts of Taskiem are used, and which
// businesses go quiet. It reads what the totals job saved, never a
// business's own tables.

// opsTrialMonth is the trials that began in a month (Lagos). Paid is every
// one that paid since; the others are still on trial, have their plan free,
// or did not pay.
type opsTrialMonth struct {
	Month   string `json:"month"`
	Started int64  `json:"started"`
	Paid    int64  `json:"paid"`
	OnTrial int64  `json:"on_trial"`
	Free    int64  `json:"free"`
}

func (s *Server) opsGrowth(w http.ResponseWriter, r *http.Request) {
	ctx, now := r.Context(), time.Now()
	rep, err := totals.ReadReport(ctx, s.Store.Pool, 30, now)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var trials []opsTrialMonth
	var quiet int64
	err = s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		var err error
		if trials, err = opsRows[opsTrialMonth](ctx, tx, `SELECT month, started, paid, on_trial, free FROM taskiem_ops_trials()`); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT COALESCE(max(total), 0) FROM taskiem_ops_quiet(1, 0)`).Scan(&quiet)
	})
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"trials": trials, "areas": rep.Uses(), "quiet": quiet, "counted_at": rep.CountedAt,
		"late": rep.CountedAt != nil && now.Sub(*rep.CountedAt) > totalsLate,
	})
}

type opsQuietRow struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Plan         *string   `json:"plan"`
	Subscription *string   `json:"subscription_status"`
	LastDay      string    `json:"last_day"`
	ActiveDays   int       `json:"active_days"` // of 62
	Used         []string  `json:"used"`
	CaseOpen     bool      `json:"case_open"`
}

func (s *Server) opsQuiet(w http.ResponseWriter, r *http.Request) {
	var out []opsQuietRow
	err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) (err error) {
		out, err = opsRows[opsQuietRow](r.Context(), tx, `SELECT id, name, plan_id, subscription_status, last_day::text, active_days, used, case_open FROM taskiem_ops_quiet($1, $2)`, opsPage+1, opsOffset(r))
		return err
	})
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"businesses": out[:min(len(out), opsPage)], "has_more": len(out) > opsPage})
}
