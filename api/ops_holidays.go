package api

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/holidays"
	"github.com/israel-duff/taskiem/engine/ops"
)

// Public holidays (docs/operator-console.md#public-holidays): most are worked
// out (engine/holidays), and Finance gives the ones the government announces
// only days before, such as Eid. A payout is not late for one, and Taskiem's
// support is closed on it.

func (s *Server) opsHolidayRoutes(r chi.Router) {
	r.Get("/holidays", s.opsHolidays)
	r.Post("/holidays/{day}/add", s.opsHolidaySet(true))
	r.Post("/holidays/{day}/remove", s.opsHolidaySet(false))
}

// holidayBack is how far back a day is still added or taken off: a payout
// due before a holiday announced late is judged again.
const holidayBack = 14

// holidayAhead is how many years ahead: this one and the next two.
const holidayAhead = 2

type opsHoliday struct {
	Day  string `json:"day"`
	Name string `json:"name"`
	// From is known (worked out), staff, or server (its settings).
	From string  `json:"from"`
	By   *string `json:"by"`
}

func opsHolidaysTx(ctx context.Context, tx pgx.Tx) (map[string]opsHoliday, error) {
	type row struct {
		Day  time.Time
		Name string
		By   string
		At   time.Time
	}
	list, err := opsRows[row](ctx, tx, `SELECT day, name, added_by, added_at FROM taskiem_ops_holidays()`)
	out := make(map[string]opsHoliday, len(list))
	for _, h := range list {
		d := h.Day.Format(time.DateOnly)
		out[d] = opsHoliday{Day: d, Name: h.Name, From: "staff", By: &h.By}
	}
	return out, err
}

// opsHolidays is GET /v1/ops/holidays: from two weeks ago to the end of the
// next year, and every later one that staff gave.
func (s *Server) opsHolidays(w http.ResponseWriter, r *http.Request) {
	var given map[string]opsHoliday
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) (err error) {
		given, err = opsHolidaysTx(r.Context(), tx)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	now := dayInLagos(time.Now())
	first, last := now.AddDate(0, 0, -holidayBack), time.Date(now.Year()+1, 12, 31, 0, 0, 0, 0, time.UTC)
	days := map[string]opsHoliday{}
	for _, h := range holidays.Server() {
		days[h.Day.Format(time.DateOnly)] = opsHoliday{Day: h.Day.Format(time.DateOnly), Name: h.Name, From: "server"}
	}
	for d, h := range given {
		days[d] = h
	}
	for d := first; !d.After(last); d = d.AddDate(0, 0, 1) {
		if name := holidays.Known(d); name != "" {
			days[d.Format(time.DateOnly)] = opsHoliday{Day: d.Format(time.DateOnly), Name: name, From: "known"}
		}
	}
	out := []opsHoliday{}
	for d, h := range days {
		if d >= first.Format(time.DateOnly) {
			out = append(out, h)
		}
	}
	slices.SortFunc(out, func(a, b opsHoliday) int { return strings.Compare(a.Day, b.Day) })
	writeJSON(w, http.StatusOK, map[string]any{"holidays": out, "today": now.Format(time.DateOnly),
		"from": first.Format(time.DateOnly), "until": time.Date(now.Year()+holidayAhead, 12, 31, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)})
}

// opsHolidaySet is POST /v1/ops/holidays/{day}/add and …/remove.
func (s *Server) opsHolidaySet(add bool) http.HandlerFunc {
	op := "ops.holiday.remove"
	if add {
		op = "ops.holiday.add"
	}
	return func(w http.ResponseWriter, r *http.Request) {
		day, err := time.Parse(time.DateOnly, chi.URLParam(r, "day"))
		if err != nil {
			writeErr(w, http.StatusNotFound, "no such day")
			return
		}
		d, now := day.Format(time.DateOnly), dayInLagos(time.Now())
		var req struct {
			Name   string     `json:"name"`
			Reason string     `json:"reason"`
			StepUp *opsStepUp `json:"step_up"`
		}
		if err := decodeBody(r, &req); err != nil {
			s.fail(w, r, err)
			return
		}
		req.Name = strings.Join(strings.Fields(req.Name), " ")
		var name *string
		reason := ""
		if add {
			// The day and its name say why.
			if n := utf8.RuneCountInString(req.Name); n < 2 || n > 60 {
				writeErr(w, http.StatusUnprocessableEntity, "say which holiday it is, in 2 to 60 characters")
				return
			}
			name = &req.Name
		} else {
			var ok bool
			if reason, ok = opsReason(w, req.Reason); !ok {
				return
			}
		}
		switch {
		case day.Before(now.AddDate(0, 0, -holidayBack)):
			writeErr(w, http.StatusUnprocessableEntity, fmt.Sprintf("that day is more than %d days ago: it changes nothing now", holidayBack))
			return
		case day.Year() > now.Year()+holidayAhead:
			writeErr(w, http.StatusUnprocessableEntity, fmt.Sprintf("give days up to the end of %d", now.Year()+holidayAhead))
			return
		case add && holidays.Known(day) != "":
			writeErr(w, http.StatusConflict, "Taskiem knows that day already: "+holidays.Known(day))
			return
		}
		if !s.checkOpsStepUp(w, r, req.StepUp, op, d) {
			return
		}
		ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
		if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
			had, err := opsHolidaysTx(ctx, tx)
			if err != nil {
				return err
			}
			var changed bool
			if err := tx.QueryRow(ctx, `SELECT taskiem_ops_holiday_set($1, $2, $3)`, day, name, actor).Scan(&changed); err != nil {
				return err
			}
			if !changed && add {
				return refuse("that day is on the list already")
			}
			if !changed {
				return refuse("that day is not on the list that staff keep")
			}
			detail := map[string]any{"name": had[d].Name, "reason": reason}
			if add {
				detail = map[string]any{"name": req.Name}
			}
			return ops.AuditTx(ctx, tx, actor, op, d, detail)
		}); err != nil {
			s.opsDataFail(w, r, err)
			return
		}
		s.lookAtContent(ctx)
		w.WriteHeader(http.StatusNoContent)
	}
}
