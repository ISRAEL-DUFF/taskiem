package api

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/push"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// What is due, told in the morning (docs/spec/chat-push.md, "What a phone
// shows"): a bill the day before, then once when it is late; an invoice a
// customer has not paid, once, the day after it was due. Several of a kind
// are one notice. due_told keeps what was told, by its due day: one whose
// day is moved is told for the new day.

// dueHour is when the reminders go in Lagos, and dueUntil when they are
// left for tomorrow: a bill that comes in the afternoon says its day itself.
const (
	dueHour  = 9
	dueUntil = 12
)

// runDue sends the morning's reminders (role api).
func (s *Server) runDue(ctx context.Context) {
	s.jobBegan(ctx, jobwatch.Due)
	every(ctx, 2*time.Minute, func() {
		_, err := s.DueTick(ctx, time.Now())
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("due: the morning's reminders", "err", err)
		}
		s.jobBeat(ctx, jobwatch.Due, err)
	})
}

// DueTick tells each business what is due, when it is time at now; it
// answers how many were told. One that fails is logged and tried again at
// the next look, and holds up no other.
func (s *Server) DueTick(ctx context.Context, now time.Time) (int, error) {
	now = now.In(storefront.Lagos)
	if now.Hour() < dueHour || now.Hour() >= dueUntil {
		return 0, nil
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	rows, err := s.Store.Pool.Query(ctx, `SELECT taskiem_due_tenants($1::date)`, today)
	if err != nil {
		return 0, err
	}
	tenants, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return 0, err
	}
	if tenants, err = areas.Only(ctx, s.Store.Pool, tenants, areas.Money); err != nil {
		return 0, err
	}
	n := 0
	var errs []error
	for _, t := range tenants {
		told, err := s.tellDue(ctx, t, today)
		if err != nil {
			s.Logger.Warn("due: telling a business", "tenant", t, "err", err)
			errs = append(errs, err)
		}
		if told {
			n++
		}
	}
	return n, errors.Join(errs...)
}

// dueThing is a bill or an invoice that is due, or late.
type dueThing struct {
	who, face string
	// customer is whose invoice it is.
	customer string
	left     int64
	link     string
	due      time.Time
}

func (s *Server) tellDue(ctx context.Context, tenant uuid.UUID, today time.Time) (bool, error) {
	told := false
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		told = false
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('due_notice:' || $1::text, 0))`, tenant); err != nil {
			return err
		}
		day := today.Format(time.DateOnly)
		tell := func(perms []string, n notices.Notice) error {
			users, err := holdersTx(ctx, tx, perms...)
			if err != nil {
				return err
			}
			n.Kind, n.Many = notices.Setup, n.Title
			told = told || len(users) > 0
			return notices.AddTx(ctx, tx, tenant, users, n)
		}
		bills := []string{PermInvoiceManage, PermLinkManage}
		soon, err := dueBillsTx(ctx, tx, tenant, "bill_tomorrow", today.AddDate(0, 0, 1), today.AddDate(0, 0, 1))
		if err != nil {
			return err
		}
		if len(soon) > 0 {
			if err := tell(bills, billsDueNotice(soon, "due:soon:"+day, " is due tomorrow", "%d bills are due tomorrow", notices.Info, today)); err != nil {
				return err
			}
		}
		late, err := dueBillsTx(ctx, tx, tenant, "bill_late", today.AddDate(0, 0, -3), today.AddDate(0, 0, -1))
		if err != nil {
			return err
		}
		if len(late) > 0 {
			if err := tell(bills, billsDueNotice(late, "due:late:"+day, " is late", "%d bills are late", notices.Warning, today)); err != nil {
				return err
			}
		}
		owed, err := s.dueInvoicesTx(ctx, tx, tenant, today.AddDate(0, 0, -3), today.AddDate(0, 0, -1))
		if err != nil {
			return err
		}
		if len(owed) > 0 {
			return tell([]string{PermInvoiceManage}, invoicesLateNotice(owed, "due:owed:"+day, today))
		}
		return nil
	})
	return told && err == nil, err
}

// markDueTx records what is told, and answers whether it was not before.
func markDueTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, what string, ref uuid.UUID, due time.Time) (bool, error) {
	tag, err := tx.Exec(ctx, `INSERT INTO due_told (tenant_id, what, ref, due_on) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`, tenant, what, ref, due)
	return err == nil && tag.RowsAffected() > 0, err
}

type dueRef struct {
	ID  uuid.UUID
	Due time.Time
}

// dueBillsTx takes the bills due between from and to not told of yet: not
// one asked about, nor one a payment is on its way for.
func dueBillsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, what string, from, to time.Time) ([]dueThing, error) {
	rows, err := tx.Query(ctx, `SELECT b.id, b.due_on FROM bills b WHERE b.tenant_id = $1 AND b.status NOT IN ('paid', 'void') AND NOT b.voided AND NOT b.disputed AND b.pay_by IS NULL
		AND b.due_on BETWEEN $3 AND $4 AND NOT EXISTS (SELECT 1 FROM due_told d WHERE d.tenant_id = b.tenant_id AND d.what = $2 AND d.ref = b.id AND d.due_on = b.due_on)
		ORDER BY b.due_on, b.created_at`, tenant, what, from, to)
	if err != nil {
		return nil, err
	}
	refs, err := pgx.CollectRows(rows, pgx.RowToStructByPos[dueRef])
	if err != nil {
		return nil, err
	}
	var out []dueThing
	for _, r := range refs {
		b, err := links.GetBillTx(ctx, tx, r.ID.String())
		if err != nil {
			return nil, err
		}
		left := b.DueKobo - b.PayingKobo
		if left <= 0 {
			continue
		}
		if ok, err := markDueTx(ctx, tx, tenant, what, r.ID, r.Due); err != nil {
			return nil, err
		} else if ok {
			out = append(out, dueThing{who: b.SupplierName, face: businessFace(b.Supplier), left: left, link: "/bills/" + r.ID.String(), due: r.Due})
		}
	}
	return out, nil
}

// dueInvoicesTx takes the invoices that fell due between from and to, not
// paid and not told of yet.
func (s *Server) dueInvoicesTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, to time.Time) ([]dueThing, error) {
	const what = "invoice_late"
	rows, err := tx.Query(ctx, `SELECT i.id, i.due_on, i.number, i.customer, COALESCE(i.customer_id, ''), i.total_kobo - i.paid_kobo FROM customer_invoices i WHERE i.tenant_id = $1
		AND i.status IN ('sent', 'part_paid', 'overdue') AND i.kind = 'invoice' AND NOT i.disputed AND i.pay_by IS NULL AND i.due_on BETWEEN $3 AND $4 AND i.total_kobo > i.paid_kobo
		AND NOT EXISTS (SELECT 1 FROM due_told d WHERE d.tenant_id = i.tenant_id AND d.what = $2 AND d.ref = i.id AND d.due_on = i.due_on) ORDER BY i.due_on, i.created_at`, tenant, what, from, to)
	if err != nil {
		return nil, err
	}
	type row struct {
		id           uuid.UUID
		due          time.Time
		number, cust string
		sealed       map[string]any
		left         int64
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		return x, r.Scan(&x.id, &x.due, &x.number, &x.sealed, &x.cust, &x.left)
	})
	if err != nil {
		return nil, err
	}
	customers := map[string]bool{}
	for _, x := range list {
		customers[x.cust] = true
	}
	var out []dueThing
	for _, x := range list {
		ok, err := markDueTx(ctx, tx, tenant, what, x.id, x.due)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		d := dueThing{who: "A customer", customer: x.cust, left: x.left, link: "/invoices/" + url.PathEscape(x.number), due: x.due}
		if len(customers) == 1 && s.Store.PII != nil {
			// Only one is named. One whose details were erased has no name.
			if v, err := s.Store.PII.OpenTx(ctx, tx, tenant, x.sealed); err == nil {
				if m, ok := v.(map[string]any); ok {
					if name, _ := m["name"].(string); strings.TrimSpace(name) != "" {
						d.who = strings.TrimSpace(name)
					}
				}
			}
		}
		if buyer, ok := links.BuyerOf(strings.TrimPrefix(x.cust, "key:")); ok {
			d.face = businessFace(buyer)
		}
		out = append(out, d)
	}
	return out, nil
}

// wasDue says when something late was due: "yesterday", "on Monday".
func wasDue(due, today time.Time) string {
	if due.Equal(today.AddDate(0, 0, -1)) {
		return "yesterday"
	}
	return "on " + due.Format("Monday")
}

// sumDue is what is left on all of list, and the day they were due when it
// is one.
func sumDue(list []dueThing, today time.Time) (total int64, when string) {
	when = wasDue(list[0].due, today)
	for _, x := range list {
		total += x.left
		if !x.due.Equal(list[0].due) {
			when = ""
		}
	}
	return total, when
}

func billsDueNotice(list []dueThing, group, one, many, level string, today time.Time) notices.Notice {
	total, when := sumDue(list, today)
	if len(list) == 1 {
		b := list[0]
		body := "To " + b.who
		if b.due.Before(today) {
			body += ". It was due " + when + "."
		}
		return notices.Notice{Level: level, Title: invoicing.Naira(b.left) + one, Body: body, Link: b.link, Group: group,
			Look: &push.Look{Who: b.who, Face: b.face, Sign: push.SignBill, Buttons: billButtons(b.link)}}
	}
	return notices.Notice{Level: level, Title: fmt.Sprintf(many, len(list)), Body: invoicing.Naira(total) + " in all", Link: "/bills", Group: group,
		Look: &push.Look{Sign: push.SignBill, Buttons: []push.Button{{Label: "See bills", Link: "/bills"}}}}
}

func invoicesLateNotice(list []dueThing, group string, today time.Time) notices.Notice {
	total, when := sumDue(list, today)
	customers := map[string]bool{}
	for _, x := range list {
		customers[x.customer] = true
	}
	if x := list[0]; len(customers) == 1 {
		n := notices.Notice{Level: notices.Warning, Title: x.who + " has not paid " + invoicing.Naira(total), Body: strings.TrimSpace("It was due " + when), Link: x.link, Group: group,
			Look: &push.Look{Who: x.who, Face: x.face, Sign: push.SignClock, Buttons: []push.Button{{Label: "Remind them", Link: x.link}, {Label: "See invoice", Link: x.link}}}}
		if len(list) > 1 {
			n.Body = strings.TrimSuffix(fmt.Sprintf("%d invoices, due %s", len(list), when), ", due ")
			n.Link, n.Look.Buttons = owedPage, []push.Button{{Label: "See who", Link: owedPage}}
		}
		return n
	}
	body := invoicing.Naira(total) + " in all"
	if when != "" {
		body += ", due " + when
	}
	return notices.Notice{Level: notices.Warning, Title: fmt.Sprintf("%d customers have not paid", len(customers)), Body: body, Link: owedPage, Group: group,
		Look: &push.Look{Sign: push.SignClock, Buttons: []push.Button{{Label: "See who", Link: owedPage}}}}
}

// owedPage lists who owes the business.
const owedPage = "/money/owed"
