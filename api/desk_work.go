package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/desk"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// The order desk at work (docs/spec/ecommerce.md §5, phase E1): the four
// answers, from the web, the app and a sales person's own chat; the order
// card sent to its holder; and the sweep that brings back call-backs,
// passes on an order nobody opened, gives orders nobody holds once
// someone can take them, and lapses what nobody answers.

const (
	// deskPassAfter is how long an order may sit unopened with its holder
	// before it passes to the next person.
	deskPassAfter = 30 * time.Minute
	// Orders pass on only in the working day, in Lagos time: nobody is
	// expected to open one at night.
	deskDayStarts, deskDayEnds = 8, 20
	// deskBtn starts the id of every button on an order's card:
	// dsk:<verb>[:<arg>]:<reference>.
	deskBtn = "dsk:"
)

// deskAnswers are the four answers.
var deskAnswers = []string{desk.StateConfirmed, desk.StateCancelled, desk.WhyNotReached, desk.WhyNotNow}

// deskSaid is what an answer came to, for the reply.
type deskSaid struct {
	Entry desk.Entry
	// Lapsed: Not reached once too often.
	Lapsed bool
}

// deskNow is the desk's clock (the staff clock, which tests set).
func (s *Server) deskNow() time.Time { return s.staffNow() }

// deskAnswer keeps a person's answer to an order they hold (any, for a
// manager), audits it, tells the order's workflow when the answer ends
// its wait, and sends the buyer the one message after a first call that
// did not reach them. via is where it was said: web, app or chat.
func (s *Server) deskAnswer(ctx context.Context, p *Principal, reference, answer, reason string, day *time.Time, via, ip string) (deskSaid, error) {
	if p.UserID == uuid.Nil {
		return deskSaid{}, fmt.Errorf("%w: an order is answered by a person, not a key", errForbidden)
	}
	manages := p.Can(PermDeskManage)
	var out deskSaid
	var tellBuyer bool
	var who string
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		detail := map[string]any{"answer": answer, "via": via}
		if ip != "" {
			detail["ip"] = ip
		}
		who = personName(ctx, tx, p)
		switch answer {
		case desk.StateConfirmed, desk.StateCancelled:
			e, err := desk.AnswerTx(ctx, tx, p.TenantID, reference, p.UserID, manages, answer, reason)
			if errors.Is(err, desk.ErrAnswered) {
				// Said again: fine when it is the answer it has.
				if had, herr := desk.ForTx(ctx, tx, p.TenantID, reference, p.UserID, manages); herr == nil && had.State == answer {
					out.Entry = had
					return nil
				}
			}
			if err != nil {
				return err
			}
			out.Entry, detail["reason"] = e, e.Reason
		case desk.WhyNotReached, desk.WhyNotNow:
			l, err := desk.LaterTx(ctx, tx, p.TenantID, reference, p.UserID, manages, answer, day, s.deskNow(), lagosTZ)
			if err != nil {
				return err
			}
			out.Entry, out.Lapsed, tellBuyer = l.Entry, l.Lapsed, l.TellBuyer
			detail["call_at"], detail["attempts"] = l.Entry.CallAt, l.Entry.Attempts
		default:
			return fmt.Errorf("%w: an answer is one of %s", errBadRequest, strings.Join(deskAnswers, ", "))
		}
		return auditAsTx(ctx, tx, p, "desk.answered", "storefront_order:"+out.Entry.Reference, detail)
	})
	if err != nil {
		return deskSaid{}, deskErr(err)
	}
	e := out.Entry
	if e.State != desk.StateNew {
		if err := s.deskSignal(ctx, p.TenantID, e, who); err != nil {
			return deskSaid{}, err
		}
	}
	if tellBuyer && s.Orders != nil {
		s.background(ctx, "desk: telling a buyer they were called", func(ctx context.Context) { s.deskTriedToCall(ctx, p.TenantID, e.Reference) })
	}
	return out, nil
}

// deskSignal tells an order's workflow its answer, once.
func (s *Server) deskSignal(ctx context.Context, tenant uuid.UUID, e desk.Entry, by string) error {
	_, _, err := s.Store.DeliverSignalOnce(ctx, tenant, "prod", desk.AnsweredSignal, e.Reference, "desk:"+e.OrderID.String(),
		map[string]any{"reference": e.Reference, "status": e.State, "reason": e.Reason, "by": by})
	return err
}

// deskTriedToCall sends the buyer one message after the first call that
// did not reach them.
func (s *Server) deskTriedToCall(ctx context.Context, tenant uuid.UUID, reference string) {
	var business string
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&business)
	}); err != nil {
		s.Logger.Warn("desk: telling a buyer", "tenant", tenant, "err", err)
		return
	}
	text := fmt.Sprintf("%s tried to call you about your order %s and could not reach you. We will call again. Your order: {link}", business, reference)
	_, err := s.Orders.NotifyCustomer(ctx, tenant, reference, text, "", "desk-called:"+reference)
	if err != nil && !errors.Is(err, sender.ErrInvalid) && !errors.Is(err, sender.ErrAllowance) && !errors.Is(err, sender.ErrRecipientLimit) {
		s.Logger.Warn("desk: telling a buyer", "tenant", tenant, "err", err)
	}
}

// auditAsTx appends to the tenant's audit chain as a principal, where
// there is no request to take the principal from (a chat, a job).
func auditAsTx(ctx context.Context, tx pgx.Tx, p *Principal, action, target string, detail map[string]any) error {
	if detail == nil {
		detail = map[string]any{}
	}
	raw, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `SELECT taskiem_audit_append($1, $2, $3, $4, $5, $6)`, p.TenantID, p.ActorType(), p.Actor(), action, target, raw)
	return err
}

// deskLaterWords says when an order put aside comes back.
func deskLaterWords(e desk.Entry, now time.Time) string {
	if e.CallAt == nil {
		return ""
	}
	at, today := e.CallAt.In(lagosTZ), now.In(lagosTZ)
	switch {
	case at.YearDay() == today.YearDay() && at.Year() == today.Year():
		return "at " + at.Format("3:04 pm")
	case at.Sub(today) < 48*time.Hour && at.YearDay() == today.AddDate(0, 0, 1).YearDay():
		return "tomorrow morning"
	}
	return "on " + at.Format("Monday 2 January")
}

// --- The card ---

// deskPayWords says how an order is paid, where the sales person should
// know before they call.
func deskPayWords(payment string) string {
	if payment == "on_delivery" {
		return "pay on delivery"
	}
	return ""
}

// deskCard is the message an order's holder gets: what was ordered, the
// buyer's name and number, and where they came from.
func deskCard(e desk.Entry, buyer storefront.Customer, now time.Time) (title, body string) {
	title = "New order " + e.Reference
	if e.Attempts > 0 || e.CallWhy != "" {
		title = "Call again: " + e.Reference
	}
	parts := []string{e.Summary, storefront.FormatNaira(e.TotalKobo)}
	if w := deskPayWords(e.Payment); w != "" {
		parts = append(parts, w)
	}
	switch {
	case e.Zone != "":
		parts = append(parts, e.Zone)
	case e.Fulfilment == "pickup":
		parts = append(parts, "pickup")
	}
	lines := []string{strings.Join(slices.DeleteFunc(parts, func(x string) bool { return x == "" }), ", ") + "."}
	who := strings.TrimSpace(buyer.Name)
	if buyer.Phone != "" {
		who = strings.TrimSpace(who + ", " + buyer.Phone)
		if digits := strings.TrimPrefix(buyer.Phone, "+"); digits != "" {
			lines = append(lines, who+".", "WhatsApp them: https://wa.me/"+digits)
		}
	} else if who != "" {
		lines = append(lines, who+".")
	}
	when := "Ordered " + agoWords(now.Sub(e.OrderedAt))
	if e.Source != "" {
		when += ` from "` + e.Source + `"`
	}
	lines = append(lines, when+".")
	if e.Attempts > 0 {
		lines = append(lines, fmt.Sprintf("Not reached %d time%s so far.", e.Attempts, map[bool]string{true: "", false: "s"}[e.Attempts == 1]))
	}
	return title, strings.Join(lines, "\n")
}

// agoWords says how long ago, roughly.
func agoWords(d time.Duration) string {
	switch {
	case d < 2*time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%d minutes ago", int(d.Minutes()))
	case d < 2*time.Hour:
		return "an hour ago"
	case d < 24*time.Hour:
		return fmt.Sprintf("%d hours ago", int(d.Hours()))
	case d < 48*time.Hour:
		return "yesterday"
	}
	return fmt.Sprintf("%d days ago", int(d.Hours()/24))
}

// deskButtons are the card's three: WhatsApp takes no more, so the other
// two answers are behind More.
func deskButtons(ref string) []whatsapp.Button {
	return []whatsapp.Button{{ID: deskBtn + "ok:" + ref, Title: "Confirmed"}, {ID: deskBtn + "nr:" + ref, Title: "Not reached"}, {ID: deskBtn + "more:" + ref, Title: "More"}}
}

// deskReasonPages are the reasons for Cancelled, three buttons at a time.
var deskReasonPages = [][]whatsapp.Button{
	{{ID: "why:changed_mind", Title: "Changed their mind"}, {ID: "why:price", Title: "The price"}, {ID: "no:1", Title: "Another reason"}},
	{{ID: "why:wrong_number", Title: "Wrong number"}, {ID: "why:fake", Title: "Not a real order"}, {ID: "no:2", Title: "Another reason"}},
	{{ID: "why:mistake", Title: "Ordered by mistake"}, {ID: "why:already_bought", Title: "Bought elsewhere"}},
}

// deskTell sends an order's card to its holder: a notice in the app with
// no buyer's details, and the card with them on each chat the person
// uses. Sending the buyer's details is audited as opening them is.
func (s *Server) deskTell(ctx context.Context, tenant uuid.UUID, e desk.Entry) {
	if e.Holder == nil || s.Orders == nil {
		return
	}
	user := *e.Holder
	type told struct{ channel, addr string }
	var to []told
	var buyer storefront.Customer
	title := "New order " + e.Reference
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if first, err := desk.ToldTx(ctx, tx, tenant, e.OrderID); err != nil || !first {
			return err
		}
		o, err := s.Orders.GetOrder(ctx, tx, tenant, e.Reference)
		if err != nil {
			return err
		}
		buyer = o.Customer
		if err := notices.AddTx(ctx, tx, tenant, []uuid.UUID{user}, notices.Notice{Kind: notices.Setup, Title: title, Body: e.Summary + ", " + storefront.FormatNaira(e.TotalKobo),
			Link: "/desk", Group: "desk:" + e.Reference}); err != nil {
			return err
		}
		for _, channel := range []string{"whatsapp", "telegram", "slack"} {
			addrs, err := chatAddrsTx(ctx, tx, channel, []uuid.UUID{user})
			if err != nil {
				return err
			}
			if a, ok := addrs[user]; ok {
				to = append(to, told{channel, a})
			}
		}
		if len(to) == 0 {
			to = append(to, told{"web", webAddr(user)})
		}
		// The card carries the buyer's name and number: recorded as their
		// details being opened by this person, once.
		first, err := desk.ShownTx(ctx, tx, tenant, e.OrderID, user)
		if err != nil || !first {
			return err
		}
		raw, _ := json.Marshal(map[string]any{"via": "chat"})
		_, err = tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', $2, 'desk.details', $3, $4)`, tenant, "user:"+user.String(), "storefront_order:"+e.Reference, raw)
		return err
	})
	if err != nil {
		s.Logger.Warn("desk: telling a holder", "tenant", tenant, "err", err)
		return
	}
	title, body := deskCard(e, buyer, s.deskNow())
	for _, t := range to {
		ch, err := s.chatChannelFor(ctx, t.channel, tenant)
		if err != nil {
			continue
		}
		if _, err := ch.Send(ctx, t.addr, linkPhoneMessage(tenant, ch.Prefix(""), title, body, deskButtons(e.Reference))); err != nil {
			s.Logger.Warn("desk: a chat message", "tenant", tenant, "err", err)
		}
	}
}

// deskManagersTx are the members who manage the desk.
func deskManagersTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]uuid.UUID, error) {
	var builtin []string
	for name, perms := range access.Roles {
		if slices.Contains(perms, access.DeskManage) {
			builtin = append(builtin, name)
		}
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT m.user_id FROM memberships m JOIN users u ON u.id = m.user_id AND u.status = 'active'
		LEFT JOIN roles r ON r.tenant_id = m.tenant_id AND r.name = m.role
		WHERE m.tenant_id = $1 AND ((r.name IS NULL AND m.role = ANY ($2)) OR (r.name IS NOT NULL AND $3 = ANY (r.permissions)))`, tenant, builtin, access.DeskManage)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
}

// --- The sweep ---

// DeskTick visits each business with an order waiting on its desk.
func (s *Server) DeskTick(ctx context.Context) error {
	rows, err := s.Store.Pool.Query(ctx, `SELECT taskiem_desk_waiting_tenants()`)
	if err != nil {
		return err
	}
	tenants, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	for _, t := range tenants {
		if err := s.deskTickTenant(ctx, t); err != nil && ctx.Err() == nil {
			s.Logger.Warn("desk: the sweep", "tenant", t, "err", err)
		}
	}
	return ctx.Err()
}

func (s *Server) deskTickTenant(ctx context.Context, tenant uuid.UUID) error {
	now := s.deskNow()
	var lapsed, untold []desk.Entry
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		// Off: nothing moves; it is all there when the area is on again.
		if on, err := areas.Enabled(ctx, tx, tenant, areas.Ecommerce); err != nil || !on {
			return err
		}
		var err error
		if lapsed, err = desk.LapseIdleTx(ctx, tx, tenant, now.Add(-desk.LapseAfter)); err != nil {
			return err
		}
		if _, err = desk.DueTx(ctx, tx, tenant, now); err != nil {
			return err
		}
		if _, err = desk.GiveUnheldTx(ctx, tx, tenant); err != nil {
			return err
		}
		if h := now.In(lagosTZ).Hour(); h >= deskDayStarts && h < deskDayEnds {
			passed, err := desk.PassUnopenedTx(ctx, tx, tenant, now.Add(-deskPassAfter))
			if err != nil {
				return err
			}
			if len(passed) > 0 {
				managers, err := deskManagersTx(ctx, tx, tenant)
				if err != nil {
					return err
				}
				for _, p := range passed {
					if err := notices.AddTx(ctx, tx, tenant, managers, notices.Notice{Kind: notices.Setup, Title: "Order " + p.Entry.Reference + " was passed on",
						Body: fmt.Sprintf("%s did not open it in %d minutes. It is now with %s.", p.FromName, int(deskPassAfter.Minutes()), p.Entry.HolderName),
						Link: "/desk", Group: "desk-passed:" + p.Entry.Reference}); err != nil {
						return err
					}
				}
			}
		}
		untold, err = desk.UntoldTx(ctx, tx, tenant)
		return err
	})
	if err != nil {
		return err
	}
	for _, e := range lapsed {
		if err := s.deskSignal(ctx, tenant, e, ""); err != nil {
			s.Logger.Warn("desk: telling a lapsed order's workflow", "tenant", tenant, "reference", e.Reference, "err", err)
		}
	}
	for _, e := range untold {
		s.deskTell(ctx, tenant, e)
	}
	return nil
}

// --- The card's buttons, in a member's chat ---

// deskHome moves the chat to the business whose desk holds the order,
// when the person is in more than one.
func (s *Server) deskHome(ctx context.Context, c *chat, ref string) error {
	in := func(tenant uuid.UUID) (bool, error) {
		var ok bool
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM desk_orders WHERE tenant_id = $1 AND reference = $2)`, tenant, ref).Scan(&ok)
		})
		return ok, err
	}
	if ok, err := in(c.tenant.ID); ok || err != nil {
		return err
	}
	for _, t := range c.tenants {
		if t.ID == c.tenant.ID {
			continue
		}
		ok, err := in(t.ID)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		p, err := s.principalOf(ctx, t.ID, c.p.UserID)
		if err != nil {
			return err
		}
		c.tenant, c.p = t, p
		return nil
	}
	return nil
}

// waDeskPress answers a button of an order's card:
// dsk:<verb>[:<arg>]:<reference>.
func (s *Server) waDeskPress(ctx context.Context, c *chat, text string) error {
	rest := strings.TrimPrefix(text, deskBtn)
	verb, rest, _ := strings.Cut(rest, ":")
	arg := ""
	switch verb {
	case "day", "no", "why":
		arg, rest, _ = strings.Cut(rest, ":")
	}
	ref := strings.TrimSpace(rest)
	gone := "That order is not with you any more."
	if ref == "" || c.p == nil || c.tenant.ID == uuid.Nil {
		return c.say(ctx, s, gone)
	}
	if err := s.deskHome(ctx, c, ref); err != nil {
		return err
	}
	if !c.p.Can(PermDesk) {
		return c.say(ctx, s, gone)
	}
	// A button pressed is the order opened: it is not passed on unopened.
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error { return desk.TouchTx(ctx, tx, c.tenant.ID, ref, c.p.UserID) }); err != nil {
		return err
	}
	btn := func(id, title string) whatsapp.Button {
		return whatsapp.Button{ID: deskBtn + id + ":" + ref, Title: title}
	}
	answer := func(a, reason string, day *time.Time) error {
		said, err := s.deskAnswer(ctx, c.p, ref, a, reason, day, "chat", "")
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return c.say(ctx, s, gone)
		case errors.Is(err, errConflict):
			return c.say(ctx, s, "That order was answered already.")
		case errors.Is(err, errBadRequest), errors.Is(err, errForbidden):
			return c.say(ctx, s, "That did not work for "+ref+". Open the desk to answer it.")
		case err != nil:
			return err
		}
		e := said.Entry
		switch {
		case said.Lapsed:
			return c.say(ctx, s, fmt.Sprintf("%s was not reached %d times. It has lapsed as never reached, and the customer is told.", ref, e.Attempts))
		case e.State == desk.StateConfirmed:
			return c.say(ctx, s, "Confirmed "+ref+". The customer is told.")
		case e.State == desk.StateCancelled:
			return c.say(ctx, s, "Cancelled "+ref+". The customer is told.")
		}
		return c.say(ctx, s, "Kept. "+ref+" comes back to you "+deskLaterWords(e, s.deskNow())+".")
	}
	switch verb {
	case "ok":
		return answer(desk.StateConfirmed, "", nil)
	case "nr":
		return answer(desk.WhyNotReached, "", nil)
	case "more":
		return c.say(ctx, s, ref+": what happened?", btn("later", "Not now"), btn("no:0", "Cancelled"))
	case "later":
		return c.say(ctx, s, ref+": when do they want it?", btn("day:1", "Tomorrow"), btn("day:3", "In 3 days"), btn("day:7", "In a week"))
	case "day":
		n, err := strconv.Atoi(arg)
		if err != nil || n < 1 || n > 10 {
			return c.say(ctx, s, gone)
		}
		day := s.deskNow().In(lagosTZ).AddDate(0, 0, n)
		return answer(desk.WhyNotNow, "", &day)
	case "no":
		n, err := strconv.Atoi(arg)
		if err != nil || n < 0 || n >= len(deskReasonPages) {
			n = 0
		}
		var bs []whatsapp.Button
		for _, b := range deskReasonPages[n] {
			bs = append(bs, btn(b.ID, b.Title))
		}
		return c.say(ctx, s, ref+": why was it cancelled?", bs...)
	case "why":
		return answer(desk.StateCancelled, arg, nil)
	}
	return c.say(ctx, s, gone)
}
