package api

// A busy day of orders, phase 4: the Taskiem chat and notifications
// (docs/spec/busy-day.md). No order has a card of its own in the Taskiem
// chat any more. Orders reach it as:
//
//   - the pinned bar under the chat's head, from GET /v1/orders/today;
//   - one day card (chat_history kind order_day), written with the day's
//     first order to each person who works the orders, given the day's
//     counts each time the chat is read; at the business's day end it
//     closes into the day's record, which is also sent to them (the bell,
//     WhatsApp, Telegram, Slack): "Monday: 188 orders · ₦1,021,500 · 182
//     done · 4 cancelled".
//
// Each person chooses how they hear of orders (order_notice_prefs):
// every order (each request to accept); summaries when busy (the
// default): while the business has more than 5 orders in 5 minutes, the
// requests to accept are held back and one summary goes every 5 minutes
// instead ("12 new orders · ₦184,000", "9 accepted by themselves · 3
// waiting"), and once it calms, one more for the orders since; or only
// what needs them: no requests to accept and no summaries. What only a
// person can answer goes at once, whatever they chose.
//
//	GET /v1/order-notices          the person's choice
//	PUT /v1/order-notices  {mode}  every | busy | needs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/orderqueue"
)

// The ways a person hears of orders.
const (
	noticeEvery = "every"
	noticeBusy  = "busy"
	noticeNeeds = "needs"
)

const (
	// orderDaysEvery is how often the day cards and the summaries are
	// looked at.
	orderDaysEvery = 10 * time.Second
	// busyOrders orders in busyWindow make a business busy.
	busyOrders = 5
	busyWindow = 5 * time.Minute
	// summaryEvery is the least time between two summaries to a person.
	summaryEvery = 5 * time.Minute
	// summaryTail is how long after a summary the orders since are still
	// summarised once the business calms.
	summaryTail = 30 * time.Minute
)

// orderDayCard is an order_day row's body as the history keeps it (Day
// only) and, with the day's counts, as the chat shows it.
type orderDayCard struct {
	Day string `json:"day"`
	// Gone: the person may no longer work the orders.
	Gone bool `json:"gone,omitempty"`
	// Closed: the day has ended; the card is its record.
	Closed bool `json:"closed,omitempty"`
	*dayCounts
}

// getOrderNotices is how the person hears of orders.
func (s *Server) getOrderNotices(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	mode := noticeBusy
	if err := s.tx(r, func(tx pgx.Tx) error {
		m, err := orderNoticeModesTx(r.Context(), tx, p.TenantID, []uuid.UUID{p.UserID})
		mode = m[p.UserID]
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"mode": mode})
}

// putOrderNotices changes how the person hears of orders.
func (s *Server) putOrderNotices(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var in struct {
		Mode string `json:"mode"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Mode != noticeEvery && in.Mode != noticeBusy && in.Mode != noticeNeeds {
		s.fail(w, r, fmt.Errorf("%w: mode is every, busy or needs", errBadRequest))
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `INSERT INTO order_notice_prefs (tenant_id, user_id, mode) VALUES ($1, $2, $3)
			ON CONFLICT (tenant_id, user_id) DO UPDATE SET mode = EXCLUDED.mode, updated_at = now()`, p.TenantID, p.UserID, in.Mode)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"mode": in.Mode})
}

// orderNoticeModesTx is how each of users hears of orders (busy when they
// never chose).
func orderNoticeModesTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, users []uuid.UUID) (map[uuid.UUID]string, error) {
	out := make(map[uuid.UUID]string, len(users))
	for _, u := range users {
		out[u] = noticeBusy
	}
	rows, err := tx.Query(ctx, `SELECT user_id, mode FROM order_notice_prefs WHERE tenant_id = $1 AND user_id = ANY ($2)`, tenant, users)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var u uuid.UUID
		var m string
		if err := rows.Scan(&u, &m); err != nil {
			return nil, err
		}
		out[u] = m
	}
	return out, rows.Err()
}

// busyNowTx reports whether the business has more than busyOrders orders
// in the last busyWindow.
func busyNowTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (bool, error) {
	var busy bool
	err := tx.QueryRow(ctx, `SELECT count(*) > $2 FROM storefront_orders
		WHERE tenant_id = $1 AND created_at > now() - $3::interval AND kind NOT IN ('enquiry', 'callback')`,
		tenant, busyOrders, busyWindow.String()).Scan(&busy)
	return busy, err
}

// heldOrderRequestsTx marks, of targets, the requests to accept a shop
// order (orderStep) that their person does not get one by one now: all,
// for those who hear only what needs them; while the business is busy,
// those of who hear summaries when busy.
func heldOrderRequestsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, targets []approvalTarget) error {
	var users []uuid.UUID
	for _, t := range targets {
		if t.orderStep {
			users = append(users, t.user)
		}
	}
	if len(users) == 0 {
		return nil
	}
	modes, err := orderNoticeModesTx(ctx, tx, tenant, users)
	if err != nil {
		return err
	}
	busy, err := busyNowTx(ctx, tx, tenant)
	if err != nil {
		return err
	}
	for i, t := range targets {
		if !t.orderStep {
			continue
		}
		switch modes[t.user] {
		case noticeNeeds:
			targets[i].held = true
		case noticeBusy:
			targets[i].held = busy
		}
	}
	return nil
}

// runOrderDays writes the day cards, closes the days that ended and sends
// the busy summaries (RunInvoices, the api role).
func (s *Server) runOrderDays(ctx context.Context) {
	every(ctx, orderDaysEvery, func() {
		now := time.Now()
		if _, err := s.OrderDaysTick(ctx, now); err != nil && ctx.Err() == nil {
			s.Logger.Error("orders: the day cards", "err", err)
		}
		if _, err := s.OrderSummariesTick(ctx, now); err != nil && ctx.Err() == nil {
			s.Logger.Error("orders: the busy summaries", "err", err)
		}
	})
}

// OrderDaysTick writes, for every business, the card of a day that has
// had its first order (today's), and closes each day that has ended,
// sending its record. It answers how many days it closed.
func (s *Server) OrderDaysTick(ctx context.Context, now time.Time) (int, error) {
	type due struct {
		tenant uuid.UUID
		day    time.Time
	}
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, day FROM taskiem_order_days_due(200)`)
	if err != nil {
		return 0, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (due, error) {
		var d due
		return d, r.Scan(&d.tenant, &d.day)
	})
	if err != nil {
		return 0, err
	}
	closed := 0
	var errs []error
	for _, d := range list {
		ok, err := s.orderDayFor(ctx, d.tenant, d.day, now)
		if err != nil {
			if ctx.Err() != nil {
				return closed, nil //nolint:nilerr // stopping
			}
			errs = append(errs, fmt.Errorf("tenant %s: %w", d.tenant, err))
			continue
		}
		if ok {
			closed++
		}
	}
	return closed, errors.Join(errs...)
}

// orderDayFor writes a business's day card, or closes its day, as due at
// now; it answers whether it closed the day.
func (s *Server) orderDayFor(ctx context.Context, tenant uuid.UUID, day, now time.Time) (bool, error) {
	key := day.Format(time.DateOnly)
	var record *dayCounts
	var tell []uuid.UUID
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var carded, closed *time.Time
		err := tx.QueryRow(ctx, `SELECT carded_at, closed_at FROM order_days WHERE tenant_id = $1 AND day = $2 FOR UPDATE`, tenant, day).Scan(&carded, &closed)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		set, err := orderqueue.SettingsTx(ctx, tx, tenant)
		if err != nil {
			return err
		}
		today := set.Day(now).Format(time.DateOnly)
		if key > today {
			return nil // a day still to come: an order after the day end counts on it
		}
		people, err := orderHandlers(ctx, tx, tenant)
		if err != nil {
			return err
		}
		if carded == nil {
			if key == today {
				on, err := chatToolsOn(ctx, tx, tenant)
				if err != nil {
					return err
				}
				if on {
					b, _ := json.Marshal(orderDayCard{Day: key})
					for _, u := range people {
						if err := s.keepCardTx(ctx, tx, tenant, u, "order_day", string(b)); err != nil {
							return err
						}
					}
				}
			}
			if _, err := tx.Exec(ctx, `UPDATE order_days SET carded_at = now() WHERE tenant_id = $1 AND day = $2`, tenant, day); err != nil {
				return err
			}
		}
		if closed != nil || key == today {
			return nil
		}
		c, err := dayCountsTx(ctx, tx, tenant, set, day, nil)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE order_days SET closed_at = now() WHERE tenant_id = $1 AND day = $2`, tenant, day); err != nil {
			return err
		}
		// A day closed late (the API was down) is not told a week on.
		if c.Orders+c.Cancelled == 0 || now.Sub(day) > 3*24*time.Hour {
			return nil
		}
		modes, err := orderNoticeModesTx(ctx, tx, tenant, people)
		if err != nil {
			return err
		}
		for _, u := range people {
			if modes[u] != noticeNeeds {
				tell = append(tell, u)
			}
		}
		record = &c
		return nil
	})
	if err != nil || record == nil {
		return record != nil, err
	}
	if len(tell) > 0 {
		title, body := dayRecordWords(day, *record)
		s.tellPeopleSent(ctx, tenant, func(pgx.Tx) ([]uuid.UUID, error) { return tell, nil }, "order:day:"+key, "/orders",
			func(lang.Tag) (string, string) { return title, body }, nil, nil)
	}
	return true, nil
}

// dayRecordWords is a day's record: "Monday: 188 orders", "₦1,021,500 ·
// 182 done · 4 cancelled".
func dayRecordWords(day time.Time, c dayCounts) (string, string) {
	title := fmt.Sprintf("%s: %s", day.Format("Monday"), plural(int(c.Orders), "order"))
	body := fmt.Sprintf("%s · %d done", naira(c.TotalKobo), c.Done)
	if c.Cancelled > 0 {
		body += fmt.Sprintf(" · %d cancelled", c.Cancelled)
	}
	return title, body
}

// OrderSummariesTick sends the busy summaries due at now: to each person
// who hears summaries when busy, at a business busy now or summarised
// lately with orders since, at most one every summaryEvery. It answers
// how many it sent.
func (s *Server) OrderSummariesTick(ctx context.Context, now time.Time) (int, error) {
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id FROM taskiem_order_summaries_due()`)
	if err != nil {
		return 0, err
	}
	tenants, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return 0, err
	}
	sent := 0
	var errs []error
	for _, t := range tenants {
		n, err := s.orderSummariesFor(ctx, t, now)
		sent += n
		if err != nil {
			if ctx.Err() != nil {
				return sent, nil //nolint:nilerr // stopping
			}
			errs = append(errs, fmt.Errorf("tenant %s: %w", t, err))
		}
	}
	return sent, errors.Join(errs...)
}

// orderSummary is what one summary tells.
type orderSummary struct {
	Orders, TotalKobo, ByThemselves, Waiting int64
}

// summaryWords is a summary: "12 new orders · ₦184,000", "9 accepted by
// themselves · 3 waiting".
func summaryWords(m orderSummary) (string, string) {
	title := plural(int(m.Orders), "new order") + " · " + naira(m.TotalKobo)
	var parts []string
	if m.ByThemselves > 0 {
		parts = append(parts, fmt.Sprintf("%d accepted by themselves", m.ByThemselves))
	}
	if m.Waiting > 0 {
		parts = append(parts, fmt.Sprintf("%d waiting", m.Waiting))
	}
	return title, strings.Join(parts, " · ")
}

// orderSummariesFor sends a business's summaries due at now.
func (s *Server) orderSummariesFor(ctx context.Context, tenant uuid.UUID, now time.Time) (int, error) {
	type told struct {
		user uuid.UUID
		sum  orderSummary
	}
	var out []told
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		busy, err := busyNowTx(ctx, tx, tenant)
		if err != nil {
			return err
		}
		people, err := orderHandlers(ctx, tx, tenant)
		if err != nil {
			return err
		}
		modes, err := orderNoticeModesTx(ctx, tx, tenant, people)
		if err != nil {
			return err
		}
		for _, u := range people {
			if modes[u] != noticeBusy {
				continue
			}
			var toldTo, sentAt time.Time
			err := tx.QueryRow(ctx, `SELECT told_to, sent_at FROM order_summaries WHERE tenant_id = $1 AND user_id = $2 FOR UPDATE`, tenant, u).Scan(&toldTo, &sentAt)
			had := err == nil
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			if had && now.Sub(sentAt) < summaryEvery {
				continue
			}
			// The orders since the last summary, or, the first time, those
			// that made the business busy.
			from := now.Add(-busyWindow)
			if had && now.Sub(sentAt) < summaryTail {
				from = toldTo
			} else if !busy {
				continue
			}
			var m orderSummary
			if err := tx.QueryRow(ctx, `SELECT count(*), COALESCE(sum(total_kobo), 0)::bigint,
				count(*) FILTER (WHERE accepted_by_itself), count(*) FILTER (WHERE stage = $4)
				FROM storefront_orders WHERE tenant_id = $1 AND created_at > $2 AND created_at <= $3 AND kind NOT IN ('enquiry', 'callback')`,
				tenant, from, now, orderqueue.ToAccept).Scan(&m.Orders, &m.TotalKobo, &m.ByThemselves, &m.Waiting); err != nil {
				return err
			}
			if m.Orders == 0 {
				continue
			}
			if _, err := tx.Exec(ctx, `INSERT INTO order_summaries (tenant_id, user_id, told_to, sent_at) VALUES ($1, $2, $3, $3)
				ON CONFLICT (tenant_id, user_id) DO UPDATE SET told_to = EXCLUDED.told_to, sent_at = EXCLUDED.sent_at`, tenant, u, now); err != nil {
				return err
			}
			out = append(out, told{user: u, sum: m})
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	for _, t := range out {
		title, body := summaryWords(t.sum)
		user := t.user
		s.tellPeopleSent(ctx, tenant, func(pgx.Tx) ([]uuid.UUID, error) { return []uuid.UUID{user}, nil },
			"order:busy:"+now.UTC().Format(time.RFC3339), "/orders", func(lang.Tag) (string, string) { return title, body }, nil, nil)
	}
	return len(out), nil
}

// attachOrderDayState gives each day card the day's counts as they stand
// now, and whether the day has closed (its record taken).
func attachOrderDayState(ctx context.Context, tx pgx.Tx, p *Principal, msgs []TaskiemMessage) error {
	var set *orderqueue.Settings
	for i, m := range msgs {
		if m.Kind != "order_day" {
			continue
		}
		var c orderDayCard
		if json.Unmarshal([]byte(m.Text), &c) != nil || c.Day == "" {
			continue
		}
		day, err := time.Parse(time.DateOnly, c.Day)
		if err != nil {
			continue
		}
		out := orderDayCard{Day: c.Day}
		if !p.Can(PermOrders) {
			out.Gone = true
		} else {
			if set == nil {
				x, err := orderqueue.SettingsTx(ctx, tx, p.TenantID)
				if err != nil {
					return err
				}
				set = &x
			}
			counts, err := dayCountsTx(ctx, tx, p.TenantID, *set, day, nil)
			if err != nil {
				return err
			}
			// Closed once its record is taken (OrderDaysTick).
			var closed bool
			if err := tx.QueryRow(ctx, `SELECT closed_at IS NOT NULL FROM order_days WHERE tenant_id = $1 AND day = $2`, p.TenantID, day).Scan(&closed); err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			out.dayCounts, out.Closed = &counts, closed
		}
		b, _ := json.Marshal(out)
		msgs[i].Text = string(b)
	}
	return nil
}
