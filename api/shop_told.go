package api

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/push"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// A booking nobody was asked about, and a rating, told to the people who
// handle orders (docs/spec/chat-push.md, "What a phone shows"): in the
// bell, which pushes them.

// TellBookings has orders tell a business of each booking its workflow
// confirmed by itself.
func TellBookings(orders *storefront.Orders) {
	if orders != nil {
		orders.BookingConfirmed = bookingConfirmedTx
	}
}

// bookingConfirmedTx tells of one, once: a workflow's step tried again
// confirms it again.
func bookingConfirmedTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, ord storefront.Order) error {
	group, link := "booking:"+ord.Reference, "/storefront/orders/"+ord.Reference
	var told bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM notifications WHERE tenant_id = $1 AND group_key = $2)`, tenant, group).Scan(&told); err != nil || told {
		return err
	}
	users, err := holdersTx(ctx, tx, PermOrders)
	if err != nil {
		return err
	}
	title, when, price := "New booking", "", ""
	if ord.ServiceName != "" {
		title += ": " + ord.ServiceName
	}
	if ord.StartsAt != nil {
		when = ord.StartsAt.In(storefront.Lagos).Format("Monday 2 January, 15:04")
	}
	if ord.TotalKobo > 0 {
		price = storefront.FormatNaira(ord.TotalKobo)
	}
	body := dotted(when, price)
	return notices.AddTx(ctx, tx, tenant, users, notices.Notice{Kind: notices.Setup, Title: title, Body: strings.TrimPrefix(body+". Confirmed by itself.", ". "), Link: link, Group: group,
		Look: &push.Look{Title: title, Body: body, More: "Confirmed by itself", Sign: push.SignCalendar, Buttons: []push.Button{{Label: "See booking", Link: link}}}})
}

// ratingsPage lists a business's ratings.
const ratingsPage = "/ratings"

func starsWords(n int) string {
	if n == 1 {
		return "1 star"
	}
	return strconv.Itoa(n) + " stars"
}

// tellRating tells a business of a rating someone just gave it, joined
// with the ones not read of yet. Who gave stars alone, and for which
// order, is never told (docs/spec/taskiem-for-everyone.md): their name is
// kept only with words of theirs.
func (s *Server) tellRating(ctx context.Context, business, rating uuid.UUID) {
	if err := s.tenantTx(ctx, business, func(tx pgx.Tx) error {
		// One at a time for a business, so two at once both count.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('rating_notice:' || $1::text, 0))`, business); err != nil {
			return err
		}
		const stars = `COALESCE(r.business_stars::float8, (SELECT avg(i.stars)::float8 FROM order_rating_items i WHERE i.rating_id = r.id), 0)`
		var given float64
		var words, name string
		if err := tx.QueryRow(ctx, `SELECT `+stars+`, r.words, r.name FROM order_ratings r WHERE r.tenant_id = $1 AND r.id = $2`, business, rating).Scan(&given, &words, &name); err != nil {
			return ignoreNoRows(err)
		}
		if given == 0 {
			return nil
		}
		from, body := "a customer", "Stars only, no words"
		if words != "" {
			body = "“" + cutWords(words, 160) + "”"
			if name != "" {
				from = name
			}
		}
		users, err := holdersTx(ctx, tx, PermOrders)
		if err != nil {
			return err
		}
		const group = "rating:new"
		for _, u := range users {
			n := notices.Notice{Kind: notices.Setup, Title: starsWords(int(math.Round(given))) + " from " + from, Many: "{n} new ratings", Body: body, Link: ratingsPage, Group: group,
				Look: &push.Look{Sign: push.SignStar, Buttons: []push.Button{{Label: "See rating", Link: ratingsPage}}}}
			var unread int
			if err := tx.QueryRow(ctx, `SELECT count FROM notifications WHERE tenant_id = $1 AND user_id = $2 AND group_key = $3 AND read_at IS NULL`, business, u, group).
				Scan(&unread); ignoreNoRows(err) != nil {
				return err
			}
			if unread > 0 {
				var avg float64
				if err := tx.QueryRow(ctx, `SELECT avg(x.stars)::float8 FROM (SELECT `+stars+` AS stars FROM order_ratings r WHERE r.tenant_id = $1 ORDER BY r.created_at DESC, r.id DESC LIMIT $2) x`,
					business, unread+1).Scan(&avg); err != nil {
					return err
				}
				n.Body = strconv.FormatFloat(math.Round(avg*10)/10, 'f', -1, 64) + " stars on average"
				n.Look.Buttons[0].Label = "See ratings"
			}
			if err := notices.AddTx(ctx, tx, business, []uuid.UUID{u}, n); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		s.Logger.Warn("ratings: telling a business", "tenant", business, "err", err)
	}
}

// cutWords is s, at most n letters of it.
func cutWords(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return strings.TrimSpace(string([]rune(s)[:n-1])) + "…"
}

// payslipNotice is an employee's payslip in their bell: never what it says
// they are paid.
func payslipNotice(id, period string) notices.Notice {
	month := ""
	if f := strings.Fields(period); len(f) > 0 && slices.Contains(monthNames[:], f[0]) {
		month = f[0] + " "
	}
	link := "/payroll/me/payslips/" + id
	return notices.Notice{Kind: notices.Setup, Title: fmt.Sprintf("Your %spayslip is ready", month), Body: "Open it to see your pay", Link: link, Group: "payslip:" + id,
		Look: &push.Look{Sign: push.SignSlip, Buttons: []push.Button{{Label: "See payslip", Link: link}}}}
}
