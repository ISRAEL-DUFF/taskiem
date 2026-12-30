package api

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/riderstock"
)

// How long stock lasts (docs/spec/ecommerce.md §10.4): each product's days
// left at the pace it was delivered over the last 14 whole Lagos days, on
// the Stock page, with the number of days under which the owner is told;
// each rider's on Agents (desk_agents.go); and the soonest in the morning
// briefing (desk_briefing.go). The sweep tells the owner
// (engine/dispatch/lowstock.go).

// getStockDaysLeft is GET /v1/stock/days-left: every counted item with its
// days left (absent with nothing delivered), the soonest out first, and
// the business's number.
func (s *Server) getStockDaysLeft(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var out riderstock.Lasts
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, err = riderstock.LastsTx(r.Context(), tx, p.TenantID, s.deskNow(), lagosTZ)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out.Items, "low_days": out.LowDays, "from": out.From, "to": out.To, "window_days": riderstock.DaysWindow})
}

// putStockLowDays is PUT /v1/stock/days-left {"days"}: under how many days
// of stock left the owner is told (1 to 60; 5 until it is set).
func (s *Server) putStockLowDays(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var in struct {
		Days *int `json:"days"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Days == nil {
		s.fail(w, r, fmt.Errorf("%w: say days", errBadRequest))
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := riderstock.SetLowDaysTx(r.Context(), tx, p.TenantID, *in.Days, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "stock.low_days", "", map[string]any{"days": *in.Days})
	}); err != nil {
		s.fail(w, r, riderStockErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"low_days": *in.Days})
}

// agentLost is what was lost against a rider in a period: units, and their
// value at cost for one who may see the business's money.
type agentLost struct {
	OnWay    int64 `json:"on_way"`
	AtCounts int64 `json:"at_counts"`
	Units    int64 `json:"units"`
	// ValueKobo is absent for one who may not see money; NoCost is how many
	// of the units had no cost price, and count nothing in it.
	ValueKobo *int64 `json:"value_kobo,omitempty"`
	NoCost    int64  `json:"no_cost,omitempty"`
}

func lostOf(l riderstock.Lost, money bool) *agentLost {
	if l.Units == 0 {
		return nil
	}
	out := &agentLost{OnWay: l.OnWay, AtCounts: l.AtCounts, Units: l.Units}
	if money {
		v := l.ValueKobo
		out.ValueKobo, out.NoCost = &v, l.NoCost
	}
	return out
}

// heldDaysOf are a rider's holdings' days left, from all of them.
func heldDaysOf(all []riderstock.HeldDays, rider uuid.UUID) []riderstock.HeldDays {
	out := []riderstock.HeldDays{}
	for _, x := range all {
		if x.RiderID == rider {
			out = append(out, x)
		}
	}
	return out
}
