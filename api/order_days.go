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
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/jobwatch"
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

// heldOrderRequestsTx marks, of targets, the requests to accept or finish
// a shop order (orderStep) that their person does not get one by one now:
// all, for those who hear only what needs them (quiet: never summarised
// either); while the business is busy, those of who hear summaries when
// busy (told in their next summary). Only the people who work the orders
// choose so (they have the choice); an approver who does not work them
// gets each request as before. One who works only other places than the
// order's is not told of it at all (phase 7).
func heldOrderRequestsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, targets []approvalTarget) error {
	var users []uuid.UUID
	var runs []uuid.UUID
	for _, t := range targets {
		if t.orderStep {
			users = append(users, t.user)
			runs = append(runs, t.run)
		}
	}
	if len(users) == 0 {
		return nil
	}
	handlers, err := orderHandlers(ctx, tx, tenant)
	if err != nil {
		return err
	}
	modes, err := orderNoticeModesTx(ctx, tx, tenant, append(users, handlers...))
	if err != nil {
		return err
	}
	busy, err := busyNowTx(ctx, tx, tenant)
	if err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT run_id, id, place_id FROM storefront_orders WHERE tenant_id = $1 AND run_id = ANY ($2)`, tenant, runs)
	if err != nil {
		return err
	}
	orders := map[uuid.UUID]uuid.UUID{}
	places := map[uuid.UUID]*uuid.UUID{}
	for rows.Next() {
		var run, id uuid.UUID
		var place *uuid.UUID
		if err := rows.Scan(&run, &id, &place); err != nil {
			rows.Close()
			return err
		}
		orders[run], places[run] = id, place
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	// Who works only other places than each order's (phase 7).
	elsewhere := map[uuid.UUID]map[uuid.UUID]bool{}
	for i, t := range targets {
		if !t.orderStep || !slices.Contains(handlers, t.user) {
			continue
		}
		if place := places[t.run]; place != nil {
			away, ok := elsewhere[*place]
			if !ok {
				if away, err = limitedElsewhereTx(ctx, tx, tenant, place); err != nil {
					return err
				}
				elsewhere[*place] = away
			}
			if away[t.user] {
				// Another place's order: never told, nor summarised.
				targets[i].held, targets[i].quiet = true, true
				continue
			}
		}
		targets[i].order = orders[t.run]
		switch modes[t.user] {
		case noticeNeeds:
			targets[i].held, targets[i].quiet = true, true
		case noticeBusy:
			targets[i].held = busy
		}
	}
	return heardByNobodyTx(ctx, tx, tenant, targets, handlers, modes, places, elsewhere)
}

// heardByNobodyTx lets an order to accept through to the owners when
// everyone who works its place hears only what needs them: it then does
// need them, or nobody would know of it and it would be declined in time.
func heardByNobodyTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, targets []approvalTarget, handlers []uuid.UUID, modes map[uuid.UUID]string,
	places map[uuid.UUID]*uuid.UUID, elsewhere map[uuid.UUID]map[uuid.UUID]bool) error {
	var owners []uuid.UUID
	for i, t := range targets {
		if !t.orderStep || t.step != "decide" || !t.quiet || modes[t.user] != noticeNeeds {
			continue
		}
		away := map[uuid.UUID]bool{}
		if p := places[t.run]; p != nil {
			away = elsewhere[*p]
		}
		if away[t.user] || slices.ContainsFunc(handlers, func(u uuid.UUID) bool { return !away[u] && modes[u] != noticeNeeds }) {
			continue
		}
		if owners == nil {
			rows, err := tx.Query(ctx, `SELECT user_id FROM memberships WHERE tenant_id = $1 AND role = 'owner'`, tenant)
			if err != nil {
				return err
			}
			if owners, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID]); err != nil {
				return err
			}
		}
		if slices.Contains(owners, t.user) {
			targets[i].held, targets[i].quiet = false, false
		}
	}
	return nil
}

// runOrderDays writes the day cards, closes the days that ended and sends
// the busy summaries (RunInvoices, the api role).
func (s *Server) runOrderDays(ctx context.Context) {
	s.jobBegan(ctx, jobwatch.OrderDays)
	every(ctx, orderDaysEvery, func() {
		now := time.Now()
		_, days := s.OrderDaysTick(ctx, now)
		if days != nil && ctx.Err() == nil {
			s.Logger.Error("orders: the day cards", "err", days)
		}
		_, busy := s.OrderSummariesTick(ctx, now)
		if busy != nil && ctx.Err() == nil {
			s.Logger.Error("orders: the busy summaries", "err", busy)
		}
		s.jobBeat(ctx, jobwatch.OrderDays, days, busy)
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
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, day FROM taskiem_order_days_due(200, $1)`, now)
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
	records := map[string]*dayRecordFor{}
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		clear(records)
		var carded, closed *time.Time
		err := tx.QueryRow(ctx, `SELECT carded_at, closed_at FROM order_days WHERE tenant_id = $1 AND day = $2 FOR UPDATE`, tenant, day).Scan(&carded, &closed)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if carded != nil && closed != nil {
			return nil // another replica did it
		}
		set, err := orderqueue.SettingsTx(ctx, tx, tenant)
		if err != nil {
			return err
		}
		today := set.Day(now).Format(time.DateOnly)
		if key > today || (carded != nil && key == today) {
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
						if _, err := tx.Exec(ctx, `INSERT INTO order_day_cards (tenant_id, user_id, day) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
							tenant, u, day); err != nil {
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
		// A member limited to places hears of only theirs (phase 7).
		limits, err := orderqueue.MemberPlacesTx(ctx, tx, tenant)
		if err != nil {
			return err
		}
		managers, err := storefrontManagers(ctx, tx, tenant)
		if err != nil {
			return err
		}
		for _, u := range people {
			if modes[u] == noticeNeeds {
				continue
			}
			places := limits[u]
			if slices.Contains(managers, u) {
				places = nil
			}
			k := placesKey(places)
			g, ok := records[k]
			if !ok {
				c := c
				if places != nil {
					if c, err = dayCountsTx(ctx, tx, tenant, set, day, places); err != nil {
						return err
					}
				}
				g = &dayRecordFor{counts: c}
				records[k] = g
			}
			g.people = append(g.people, u)
		}
		record = &c
		return nil
	})
	if err != nil || record == nil {
		return record != nil, err
	}
	for _, g := range records {
		if g.counts.Orders+g.counts.Cancelled == 0 {
			continue // nothing at their places
		}
		rec, tell := g.counts, g.people
		s.tellPeopleSent(ctx, tenant, func(pgx.Tx) ([]uuid.UUID, error) { return tell, nil }, "order:day:"+key, "/orders",
			func(l lang.Tag) (string, string) { return dayRecordWords(l, day, rec) }, nil, nil)
	}
	return true, nil
}

// dayRecordFor is a day's record for the people who work the same places.
type dayRecordFor struct {
	counts dayCounts
	people []uuid.UUID
}

// placesKey names a set of places (every place: "").
func placesKey(places []uuid.UUID) string {
	var b strings.Builder
	for _, p := range places {
		b.WriteString(p.String())
	}
	return b.String()
}

// lateDayCardTx gives today's card to a person who works the orders and
// has none (they started working them after the day's first order), as
// their Taskiem chat is read.
func (s *Server) lateDayCardTx(ctx context.Context, tx pgx.Tx, p *Principal) error {
	if !p.Can(PermOrders) || p.UserID == uuid.Nil {
		return nil
	}
	var day *time.Time
	err := tx.QueryRow(ctx, `SELECT d.day FROM order_days d
		WHERE d.tenant_id = $1 AND d.carded_at IS NOT NULL AND d.closed_at IS NULL
		  AND d.day = taskiem_business_day(now(), COALESCE((SELECT s.day_end FROM order_settings s WHERE s.tenant_id = $1), '22:00'))
		  AND NOT EXISTS (SELECT 1 FROM order_day_cards c WHERE c.tenant_id = $1 AND c.user_id = $2 AND c.day = d.day)`, p.TenantID, p.UserID).Scan(&day)
	if errors.Is(err, pgx.ErrNoRows) || day == nil {
		return nil
	}
	if err != nil {
		return err
	}
	if on, err := chatToolsOn(ctx, tx, p.TenantID); err != nil || !on {
		return err
	}
	tag, err := tx.Exec(ctx, `INSERT INTO order_day_cards (tenant_id, user_id, day) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, p.TenantID, p.UserID, *day)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	b, _ := json.Marshal(orderDayCard{Day: day.Format(time.DateOnly)})
	return s.keepCardTx(ctx, tx, p.TenantID, p.UserID, "order_day", string(b))
}

// dayRecordWords is a day's record in l: "Monday: 188 orders",
// "₦1,021,500 · 182 done · 4 cancelled".
func dayRecordWords(l lang.Tag, day time.Time, c dayCounts) (string, string) {
	orders := tr(l, "orders.count_many", "n", strconv.FormatInt(c.Orders, 10))
	if c.Orders == 1 {
		orders = tr(l, "orders.count_one")
	}
	title := tr(l, "orders.day_record.title", "day", tr(l, "wd.day."+strings.ToLower(day.Weekday().String())), "orders", orders)
	body := tr(l, "orders.day_record.body", "total", naira(c.TotalKobo), "done", strconv.FormatInt(c.Done, 10))
	if c.Cancelled > 0 {
		body += " · " + tr(l, "orders.day_record.cancelled", "n", strconv.FormatInt(c.Cancelled, 10))
	}
	return title, body
}

// OrderSummariesTick sends the summaries due at now: to each person who
// hears of orders in summaries when busy, of the requests held for them
// (order_held) and not yet told, at most one every summaryEvery. Once the
// business calms, what was held last goes in one more summary, and no
// summary follows until something is held again. It answers how many it
// sent.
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

// orderSummary is what one summary tells: the new orders (to accept, or
// accepted by themselves) and their total, and the orders to finish.
type orderSummary struct {
	Orders, TotalKobo, ByThemselves, Waiting, ToFinish int64
}

// summaryWords is a summary in l: "12 new orders · ₦184,000", "9
// accepted by themselves · 3 waiting"; "2 orders to finish" for orders
// asked to be marked done.
func summaryWords(l lang.Tag, m orderSummary) (string, string) {
	n := func(v int64) string { return strconv.FormatInt(v, 10) }
	var parts []string
	if m.ByThemselves > 0 {
		parts = append(parts, tr(l, "orders.summary.by_itself", "n", n(m.ByThemselves)))
	}
	if m.Waiting > 0 {
		parts = append(parts, tr(l, "orders.summary.waiting", "n", n(m.Waiting)))
	}
	if m.Orders == 0 {
		title := tr(l, "orders.summary.finish_many", "n", n(m.ToFinish))
		if m.ToFinish == 1 {
			title = tr(l, "orders.summary.finish_one")
		}
		return title, strings.Join(parts, " · ")
	}
	if m.ToFinish > 0 {
		parts = append(parts, tr(l, "orders.summary.to_finish", "n", n(m.ToFinish)))
	}
	title := tr(l, "orders.summary.new_many", "n", n(m.Orders))
	if m.Orders == 1 {
		title = tr(l, "orders.summary.new_one")
	}
	return title + " · " + naira(m.TotalKobo), strings.Join(parts, " · ")
}

// orderSummariesFor sends a business's summaries due at now: each in its
// person's own transaction, which takes what was held for them (so two
// replicas never tell the same twice) and sends after it is kept.
func (s *Server) orderSummariesFor(ctx context.Context, tenant uuid.UUID, now time.Time) (int, error) {
	var people []uuid.UUID
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT DISTINCT user_id FROM order_held WHERE tenant_id = $1 AND told_at IS NULL`, tenant)
		if err != nil {
			return err
		}
		people, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		return err
	}); err != nil {
		return 0, err
	}
	sent := 0
	var errs []error
	for _, u := range people {
		var sum orderSummary
		tell := false
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			// The person's summary row, made to be locked: the first summary
			// as every later one.
			if _, err := tx.Exec(ctx, `INSERT INTO order_summaries (tenant_id, user_id, told_to, sent_at) VALUES ($1, $2, '1970-01-01', '1970-01-01')
				ON CONFLICT DO NOTHING`, tenant, u); err != nil {
				return err
			}
			var sentAt time.Time
			if err := tx.QueryRow(ctx, `SELECT sent_at FROM order_summaries WHERE tenant_id = $1 AND user_id = $2 FOR UPDATE`, tenant, u).Scan(&sentAt); err != nil {
				return err
			}
			if now.Sub(sentAt) < summaryEvery {
				return nil // the next look, once five minutes are up
			}
			modes, err := orderNoticeModesTx(ctx, tx, tenant, []uuid.UUID{u})
			if err != nil {
				return err
			}
			rows, err := tx.Query(ctx, `UPDATE order_held SET told_at = $3 WHERE tenant_id = $1 AND user_id = $2 AND told_at IS NULL
				RETURNING order_id, step_id`, tenant, u, now)
			if err != nil {
				return err
			}
			type heldRow struct {
				order uuid.UUID
				step  string
			}
			held, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (heldRow, error) {
				var h heldRow
				return h, r.Scan(&h.order, &h.step)
			})
			if err != nil || len(held) == 0 {
				return err
			}
			if modes[u] == noticeNeeds {
				return nil // chose quiet since: told nowhere
			}
			fresh, finish := map[uuid.UUID]bool{}, map[uuid.UUID]bool{}
			var ids []uuid.UUID
			for _, h := range held {
				if !fresh[h.order] && !finish[h.order] {
					ids = append(ids, h.order)
				}
				if h.step == "decide" {
					fresh[h.order] = true
				} else {
					finish[h.order] = true
				}
			}
			orders, err := tx.Query(ctx, `SELECT id, total_kobo, accepted_by_itself, stage FROM storefront_orders WHERE tenant_id = $1 AND id = ANY ($2)`, tenant, ids)
			if err != nil {
				return err
			}
			defer orders.Close()
			for orders.Next() {
				var id uuid.UUID
				var total int64
				var byItself bool
				var stage string
				if err := orders.Scan(&id, &total, &byItself, &stage); err != nil {
					return err
				}
				// New: asked to be accepted, or accepted by itself (its
				// request is to finish it, the one it has).
				if fresh[id] || byItself {
					sum.Orders++
					sum.TotalKobo += total
					switch {
					case byItself:
						sum.ByThemselves++
					case stage == orderqueue.ToAccept:
						sum.Waiting++
					}
					continue
				}
				if finish[id] && orderqueue.Open(stage) {
					sum.ToFinish++
				}
			}
			if err := orders.Err(); err != nil {
				return err
			}
			if sum.Orders == 0 && sum.ToFinish == 0 {
				return nil // dealt with already: nothing to tell
			}
			tell = true
			_, err = tx.Exec(ctx, `UPDATE order_summaries SET told_to = $3, sent_at = $3 WHERE tenant_id = $1 AND user_id = $2`, tenant, u, now)
			return err
		})
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if !tell {
			continue
		}
		user, m := u, sum
		s.tellPeopleSent(ctx, tenant, func(pgx.Tx) ([]uuid.UUID, error) { return []uuid.UUID{user}, nil },
			"order:busy:"+user.String()+":"+now.UTC().Format(time.RFC3339), "/orders", func(l lang.Tag) (string, string) { return summaryWords(l, m) }, nil, nil)
		sent++
	}
	return sent, errors.Join(errs...)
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
			// A member limited to places counts only theirs (phase 7).
			mine, err := myPlacesTx(ctx, tx, p)
			if err != nil {
				return err
			}
			counts, err := dayCountsTx(ctx, tx, p.TenantID, *set, day, mine)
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
