package desk

import (
	"context"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// From a visit to delivered (docs/spec/ecommerce.md §10.5): for each order
// form on the desk, and for each link's source word, how many visited the
// form, how many orders came, and how many of those are confirmed and
// delivered now. Each counts by one date:
//
//   - Visits: the Lagos day the form's page was served (form_visits).
//   - Orders: the day the order came; Confirmed and Delivered are of those
//     orders, as they stand now (as §10.1's rates are).
//
// Orders from other tools (WooCommerce, a webhook, a file: an
// outside_source) never visited a form, and are left out. The period
// starts no earlier than the day visits began to be counted
// (taskiem_form_visits_began), so orders are never set against days when
// nobody counted visits.

// OtherLinks is the source word that stands for the words past the most a
// form keeps in a day.
const OtherLinks = "~"

// Funnel is the page's section.
type Funnel struct {
	// From is the period's start: the period's own, or the day visits
	// began to be counted when that is later. Began is that day.
	From  time.Time `json:"from"`
	To    time.Time `json:"to"`
	Began string    `json:"began"`
	// Total is every form on the desk together.
	Total   Step   `json:"total"`
	Forms   []Step `json:"forms"`
	Sources []Step `json:"sources"`
}

// Step is one form's or one source's way from a visit to delivered.
type Step struct {
	// Key is the form's id (the action) or the source word ("" for none,
	// OtherLinks for other links). Name is a source's name, where the
	// business gave it one; Front and Label name a form, Front "" for the
	// shop's own page.
	Key      string `json:"key"`
	Name     string `json:"name,omitempty"`
	Front    string `json:"front,omitempty"`
	Label    string `json:"label,omitempty"`
	Marketer bool   `json:"marketer,omitempty"`
	Visits   int    `json:"visits"`
	Orders   int    `json:"orders"`
	// Answered, Confirmed and Delivered are of the Orders, now.
	Answered  int `json:"answered"`
	Confirmed int `json:"confirmed"`
	Delivered int `json:"delivered"`
	// Over: more orders came than visits were counted (orders sent with no
	// visit counted: a robot's view skipped, a link opened before visits
	// were counted, a page kept open past midnight); Ordered is then not
	// given.
	Over  bool      `json:"over,omitempty"`
	Rates StepRates `json:"rates"`
}

// StepRates are shares from 0 to 1, each absent when what it is a share
// of is nothing. Ordered is the orders of the visits (absent too when
// Over); Confirmation and Success are §10.1's.
type StepRates struct {
	Ordered      *float64 `json:"ordered,omitempty"`
	Confirmation *float64 `json:"confirmation,omitempty"`
	Success      *float64 `json:"success,omitempty"`
}

func (s *Step) finish() {
	s.Over = s.Orders > s.Visits
	s.Rates = StepRates{Confirmation: rate(s.Confirmed, s.Answered), Success: rate(s.Delivered, s.Orders)}
	if !s.Over {
		s.Rates.Ordered = rate(s.Orders, s.Visits)
	}
}

// came adds an order that came, as it stands now.
func (s *Step) came(state string, delivered bool) {
	s.Orders++
	if state != StateNew {
		s.Answered++
	}
	if state == StateConfirmed {
		s.Confirmed++
		if delivered {
			s.Delivered++
		}
	}
}

// FunnelTx is the funnel of a period, for the forms on the desk (onDesk,
// their actions' ids) and any other form an order of the period came
// from. loc is the business's time zone, for the visits' days.
func FunnelTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, to time.Time, loc *time.Location, onDesk []uuid.UUID) (Funnel, error) {
	out := Funnel{From: from, To: to, Forms: []Step{}, Sources: []Step{}}
	var began time.Time
	if err := tx.QueryRow(ctx, `SELECT taskiem_form_visits_began()`).Scan(&began); err != nil {
		return out, err
	}
	out.Began = began.Format(time.DateOnly)
	if start := time.Date(began.Year(), began.Month(), began.Day(), 0, 0, 0, 0, loc); start.After(out.From) {
		out.From = start
	}
	if !out.From.Before(to) {
		return out, nil
	}
	forms := map[uuid.UUID]*Step{}
	sources := map[string]*Step{}
	form := func(id uuid.UUID) *Step {
		s := forms[id]
		if s == nil {
			s = &Step{Key: id.String()}
			forms[id] = s
		}
		return s
	}
	source := func(word string) *Step {
		s := sources[word]
		if s == nil {
			s = &Step{Key: word}
			sources[word] = s
		}
		return s
	}
	for _, id := range onDesk {
		form(id)
	}
	rows, err := tx.Query(ctx, `SELECT o.action_id, COALESCE(o.source, ''), d.state,
			(o.status = 'completed' OR EXISTS (SELECT 1 FROM deliveries x WHERE x.tenant_id = d.tenant_id AND x.order_id = d.order_id AND x.status = 'delivered'))
		FROM desk_orders d JOIN storefront_orders o ON o.id = d.order_id AND o.tenant_id = d.tenant_id
		WHERE d.tenant_id = $1 AND d.created_at >= $2 AND d.created_at < $3 AND o.outside_source IS NULL AND o.action_id IS NOT NULL
		LIMIT $4`, tenant, out.From, to, profitMax+1)
	if err != nil {
		return out, err
	}
	type came struct {
		action        uuid.UUID
		source, state string
		delivered     bool
	}
	orders, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (came, error) {
		var c came
		return c, r.Scan(&c.action, &c.source, &c.state, &c.delivered)
	})
	if err != nil {
		return out, err
	}
	for _, c := range orders {
		out.Total.came(c.state, c.delivered)
		form(c.action).came(c.state, c.delivered)
		source(c.source).came(c.state, c.delivered)
	}

	ids := make([]uuid.UUID, 0, len(forms))
	for id := range forms {
		ids = append(ids, id)
	}
	if len(ids) > 0 {
		last := to.Add(-time.Nanosecond)
		rows, err := tx.Query(ctx, `SELECT action_id, source, sum(visits)::bigint FROM form_visits
			WHERE tenant_id = $1 AND action_id = ANY ($2) AND day >= $3::date AND day <= $4::date GROUP BY 1, 2`,
			tenant, ids, dayOf(out.From, loc).Format(time.DateOnly), dayOf(last, loc).Format(time.DateOnly))
		if err != nil {
			return out, err
		}
		type seen struct {
			action uuid.UUID
			source string
			n      int64
		}
		visits, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (seen, error) {
			var v seen
			return v, r.Scan(&v.action, &v.source, &v.n)
		})
		if err != nil {
			return out, err
		}
		for _, v := range visits {
			out.Total.Visits += int(v.n)
			form(v.action).Visits += int(v.n)
			source(v.source).Visits += int(v.n)
		}
		// The forms' names: the front's, none for the shop's own form.
		rows, err = tx.Query(ctx, `SELECT a.id, a.label, CASE WHEN a.builtin THEN '' ELSE COALESCE(f.name, '') END
			FROM storefront_actions a LEFT JOIN storefront_fronts f ON f.id = a.front_id WHERE a.tenant_id = $1 AND a.id = ANY ($2)`, tenant, ids)
		if err != nil {
			return out, err
		}
		defer rows.Close()
		for rows.Next() {
			var id uuid.UUID
			var label, front string
			if err := rows.Scan(&id, &label, &front); err != nil {
				return out, err
			}
			forms[id].Label, forms[id].Front = label, front
		}
		if err := rows.Err(); err != nil {
			return out, err
		}
		rows.Close()
	}
	if len(sources) > 0 {
		names, _, err := SourcesTx(ctx, tx, tenant, to)
		if err != nil {
			return out, err
		}
		for _, s := range names {
			if r := sources[s.Word]; r != nil {
				r.Name, r.Marketer = s.Name, s.Marketer
			}
		}
	}

	out.Total.finish()
	list := func(m map[string]*Step) []Step {
		rows := make([]Step, 0, len(m))
		for _, s := range m {
			s.finish()
			rows = append(rows, *s)
		}
		sort.Slice(rows, func(i, j int) bool {
			a, b := rows[i], rows[j]
			if a.Visits != b.Visits {
				return a.Visits > b.Visits
			}
			if a.Orders != b.Orders {
				return a.Orders > b.Orders
			}
			return a.Key < b.Key
		})
		return rows
	}
	byKey := map[string]*Step{}
	for _, s := range forms {
		byKey[s.Key] = s
	}
	out.Forms, out.Sources = list(byKey), list(sources)
	return out, nil
}
