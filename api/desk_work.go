package api

import (
	"cmp"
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
	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/desk"
	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/runtime"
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
	// deskFailedWait is how long a failed delivery may wait for an answer
	// before its person is reminded and the managers told.
	deskFailedWait = 24 * time.Hour
	// Orders pass on only in the working day, in Lagos time: nobody is
	// expected to open one at night.
	deskDayStarts, deskDayEnds = desk.DayStarts, desk.DayEnds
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
	// NotTold: confirmed, but the buyer is sent nothing, since they are to
	// pay now and the business has no way to take the money.
	NotTold bool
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
	// Confirmed: the same order sent twice is one order; the other closes.
	if e.State == desk.StateConfirmed {
		var pairs []desk.Entry
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) (err error) {
			pairs, err = desk.ClosePairTx(ctx, tx, p.TenantID, e, p.UserID)
			return err
		}); err != nil {
			return deskSaid{}, err
		}
		for _, other := range pairs {
			if err := s.deskSignal(ctx, p.TenantID, other, who); err != nil {
				return deskSaid{}, err
			}
		}
		if s.Orders != nil {
			if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) (err error) {
				out.NotTold, err = s.Orders.NoWayToPayTx(ctx, tx, p.TenantID, e.Reference)
				return err
			}); err != nil {
				s.Logger.Warn("desk: whether a buyer can be asked to pay", "tenant", p.TenantID, "reference", e.Reference, "err", err)
			}
		}
	}
	if tellBuyer && s.Orders != nil {
		s.background(ctx, "desk: telling a buyer they were called", func(ctx context.Context) { s.deskTriedToCall(ctx, p.TenantID, e.Reference) })
	}
	return out, nil
}

// deskSignal tells an order's workflow its answer, once.
func (s *Server) deskSignal(ctx context.Context, tenant uuid.UUID, e desk.Entry, by string) error {
	if _, _, err := s.Store.DeliverSignalOnce(ctx, tenant, "prod", desk.AnsweredSignal, e.Reference, "desk:"+e.OrderID.String(),
		map[string]any{"reference": e.Reference, "status": e.State, "reason": e.Reason, "by": by}); err != nil {
		return err
	}
	// Told: the sweep tells again any answer that is not marked so.
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error { return desk.SignalledTx(ctx, tx, tenant, e.OrderID) })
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
func deskPayWords(e desk.Entry) string {
	switch {
	case e.Paid:
		return "paid"
	case e.Payment == "on_delivery":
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
	if w := deskPayWords(e); w != "" {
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
	if m := strings.TrimSpace(buyer.Message); m != "" {
		lines = append(lines, "They wrote: "+whatsapp.SafeText(m))
	}
	when := "Ordered " + agoWords(now.Sub(e.OrderedAt))
	if e.Source != "" {
		when += ` from "` + e.Source + `"`
	}
	lines = append(lines, when+".")
	if e.Attempts > 0 {
		lines = append(lines, fmt.Sprintf("Not reached %d time%s so far.", e.Attempts, map[bool]string{true: "", false: "s"}[e.Attempts == 1]))
	}
	if w := deskHoldWords(e); w != "" {
		lines = append(lines, w)
	}
	return title, strings.Join(lines, "\n")
}

// deskHoldWords is an order's mark, as its card says it.
func deskHoldWords(e desk.Entry) string {
	switch e.Hold {
	case desk.HoldAgain:
		return "The same order again: see " + e.HoldRef + ". Confirming one closes the other."
	case desk.HoldNotTaken:
		return fmt.Sprintf("%d orders from this number were not taken before.", e.HoldCount)
	case desk.HoldBlocked:
		return "This number is on your blocked list; a manager let this order through."
	}
	return ""
}

// deskFailWords are a rider's reasons, in words.
var deskFailWords = map[string]string{"unreachable": "the buyer could not be reached", "not_home": "nobody was at the address", "no_money": "the buyer had no money",
	"refused": "the buyer refused the goods", "another_day": "the buyer wants it another day", "wrong_address": "the address was wrong"}

// deskSentence is one of the reasons as a sentence of its own.
func deskSentence(w string) string {
	if w == "" {
		return ""
	}
	return strings.ToUpper(w[:1]) + w[1:] + "."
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
			// Their Taskiem chat, unless their session is the desk alone:
			// it cannot open that chat, and sees the order on the desk.
			if s.deskOnly(ctx, tenant, user) {
				return nil
			}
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

// deskOnly reports whether a member's session is the desk and nothing
// else (the Sales person role alone): they cannot open their Taskiem chat.
func (s *Server) deskOnly(ctx context.Context, tenant, user uuid.UUID) bool {
	p, err := s.principalOf(ctx, tenant, user)
	return err == nil && p != nil && access.SalesOnly(p.Permissions)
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
	var lapsed, untold, again, closed, unsignalled, stale, unheld []desk.Entry
	clockedOut := false // someone sells, and all of them are clocked out
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		// Off: nothing moves; it is all there when the area is on again.
		if on, err := areas.Enabled(ctx, tx, tenant, areas.Ecommerce); err != nil || !on {
			return err
		}
		var err error
		// Answers kept whose workflow was not told (the telling failed).
		if unsignalled, err = desk.UnsignalledTx(ctx, tx, tenant); err != nil {
			return err
		}
		if lapsed, err = desk.LapseIdleTx(ctx, tx, tenant, now.Add(-desk.LapseAfter), now.Add(-desk.MaxAge)); err != nil {
			return err
		}
		if again, err = desk.RetryDueTx(ctx, tx, tenant, now); err != nil {
			return err
		}
		// Closed before and still open: the cancel after the close failed.
		if closed, err = desk.ClosedOpenTx(ctx, tx, tenant); err != nil {
			return err
		}
		stale, err = desk.CloseStaleTx(ctx, tx, tenant, now.Add(-desk.CloseAfter))
		if err != nil {
			return err
		}
		closed = append(closed, stale...)
		if _, err = desk.DueTx(ctx, tx, tenant, now); err != nil {
			return err
		}
		// Held by someone who may no longer work the desk: given on.
		left, err := desk.GiveLeftTx(ctx, tx, tenant)
		if err != nil {
			return err
		}
		if len(left) > 0 {
			managers, err := deskManagersTx(ctx, tx, tenant)
			if err != nil {
				return err
			}
			for _, p := range left {
				with := "Nobody on the desk can take it yet; it goes to the next person who can."
				if p.Entry.Holder != nil {
					with = "It is now with " + p.Entry.HolderName + "."
				}
				if err := s.deskNoticeTx(ctx, tx, tenant, managers, notices.Notice{Kind: notices.Setup, Title: "Order " + p.Entry.Reference + " was given on",
					Body: cmp.Or(p.FromName, "The person who had it") + " may no longer work the desk. " + with, Link: "/desk", Group: "desk-left:" + p.Entry.Reference}, "desk-left"); err != nil {
					return err
				}
			}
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
					if err := s.deskNoticeTx(ctx, tx, tenant, managers, notices.Notice{Kind: notices.Setup, Title: "Order " + p.Entry.Reference + " was passed on",
						Body: fmt.Sprintf("%s did not open it in %d minutes. It is now with %s.", p.FromName, int(deskPassAfter.Minutes()), p.Entry.HolderName),
						Link: "/desk", Group: "desk-passed:" + p.Entry.Reference}, "desk-passed"); err != nil {
						return err
					}
				}
			}
		}
		if unheld, err = desk.UnheldUntoldTx(ctx, tx, tenant); err != nil {
			return err
		}
		if len(unheld) > 0 {
			people, err := desk.PeopleTx(ctx, tx, tenant)
			if err != nil {
				return err
			}
			clockedOut = len(people) > 0 && !slices.ContainsFunc(people, func(p desk.Person) bool { return !p.Away })
		}
		// A delivery that failed and that nobody answered for a day: its
		// person is reminded, and the managers told, once for each failure.
		idle, err := desk.FailedIdleTx(ctx, tx, tenant, now.Add(-deskFailedWait))
		if err != nil {
			return err
		}
		if err := s.deskFailedIdleTx(ctx, tx, tenant, idle); err != nil {
			return err
		}
		untold, err = desk.UntoldTx(ctx, tx, tenant)
		return err
	})
	if err != nil {
		return err
	}
	for _, e := range unheld {
		n := notices.Notice{Kind: notices.Setup, Level: notices.Warning, Title: "Order " + e.Reference + " has nobody to call the buyer",
			Body: "No sales person can take it now. Answer it yourself, or give it to somebody.", Link: "/desk", Group: "desk-unheld:" + e.Reference}
		if clockedOut {
			n.Body = "Everyone who works the desk is clocked out. It goes to the first who clocks in; or answer it yourself, or give it to somebody."
		}
		if e.Hold == desk.HoldBlocked && !e.Released {
			n.Title, n.Body = "Order "+e.Reference+" is held", "It came from a number on your blocked list. Let it through or cancel it: after three days it is cancelled by itself."
		}
		s.tellManagers(ctx, tenant, n)
	}
	// Ended by the desk itself, by nobody's hand: said to the managers and
	// to the person who had it.
	for _, e := range lapsed {
		s.deskEnded(ctx, tenant, e, "Order "+e.Reference+" was cancelled: nobody answered it", "It waited three days without an answer. The buyer is told. Call them if you still want the order.")
	}
	for _, e := range stale {
		s.deskEnded(ctx, tenant, e, "Order "+e.Reference+" was closed", fmt.Sprintf("Its delivery failed %d times and nobody sent it out again. The buyer is told.", e.DeliveryTries))
	}
	for _, e := range append(unsignalled, lapsed...) {
		if err := s.deskSignal(ctx, tenant, e, ""); err != nil {
			s.Logger.Warn("desk: telling a lapsed order's workflow", "tenant", tenant, "reference", e.Reference, "err", err)
		}
	}
	for _, e := range untold {
		s.deskTell(ctx, tenant, e)
	}
	for _, e := range again {
		if err := s.deskOfferAgain(ctx, tenant, e, "system:desk"); err != nil {
			// Not out after all: back with its sales person, who is told.
			s.Logger.Warn("desk: sending a delivery out again", "tenant", tenant, "reference", e.Reference, "err", err)
			if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error { return desk.RetryFailedTx(ctx, tx, tenant, e.OrderID) }); err != nil {
				s.Logger.Warn("desk: putting a delivery back", "tenant", tenant, "reference", e.Reference, "err", err)
				continue
			}
			if e.Holder != nil {
				s.deskSend(ctx, tenant, *e.Holder, e.Reference+" could not go out today", "No rider could be offered "+e.Summary+". Try again, or close it.",
					[]whatsapp.Button{{ID: deskBtn + "again:" + e.Reference, Title: "Try again"}, {ID: deskBtn + "close:" + e.Reference, Title: "Close it"}})
			}
		}
	}
	for _, e := range closed {
		s.deskCancelClosed(ctx, tenant, e, "system:desk")
	}
	return nil
}

// deskHas is an order as the desk has it while it waits for its answer
// there; nil when it does not.
func (s *Server) deskHas(ctx context.Context, tenant uuid.UUID, reference string) (*desk.Entry, error) {
	var out *desk.Entry
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		e, err := desk.ForTx(ctx, tx, tenant, reference, uuid.Nil, true)
		if errors.Is(err, desk.ErrNoOrder) {
			return nil
		}
		if err == nil && e.State == desk.StateNew {
			out = &e
		}
		return err
	})
	return out, err
}

// deskEnded tells the managers, and the person who had it, of an order the
// desk ended by itself.
func (s *Server) deskEnded(ctx context.Context, tenant uuid.UUID, e desk.Entry, title, body string) {
	ctx = context.WithoutCancel(ctx)
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		who, err := deskManagersTx(ctx, tx, tenant)
		if err != nil {
			return err
		}
		if e.Holder != nil {
			who = append(who, *e.Holder)
		}
		return s.deskNoticeTx(ctx, tx, tenant, who, notices.Notice{Kind: notices.Setup, Level: notices.Warning, Title: title, Body: body, Link: "/desk", Group: "desk-ended:" + e.Reference}, "desk-ended:"+e.Reference)
	}); err != nil {
		s.Logger.Warn("desk: telling of an order that ended", "tenant", tenant, "reference", e.Reference, "err", err)
	}
}

// deskFailedIdleTx tells the managers, and the person who has each, of
// orders whose delivery failed and that nobody has sent out again or closed:
// once for each failure (the notice they were given says so).
func (s *Server) deskFailedIdleTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, idle []desk.Entry) error {
	for _, e := range idle {
		group := fmt.Sprintf("desk-failed-idle:%s:%d", e.Reference, e.DeliveryTries)
		var told bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM alerts WHERE tenant_id = $1 AND kind = 'desk_failed_idle' AND dedup_key = $2)`, tenant, group).Scan(&told); err != nil {
			return err
		}
		if told {
			continue
		}
		who, err := deskManagersTx(ctx, tx, tenant)
		if err != nil {
			return err
		}
		has := "Nobody has it."
		if e.Holder != nil {
			has = "It is with " + cmp.Or(e.HolderName, "a sales person") + "."
			who = append(who, *e.Holder)
		}
		n := notices.Notice{Kind: notices.Setup, Level: notices.Warning, Title: "Order " + e.Reference + " still waits after a failed delivery",
			Body: "Nobody has sent it out again or closed it since yesterday. " + has + " Open the desk and say what happens to it.", Link: "/desk", Group: group}
		if err := notices.AddTx(ctx, tx, tenant, who, n); err != nil {
			return err
		}
		if err := alerts.TellBeyond(ctx, tx, tenant, who, alerts.Alert{Kind: "desk_failed_idle", Dedup: group, Title: n.Title, Body: n.Body, Link: n.Link}); err != nil {
			return err
		}
	}
	return nil
}

// --- Deliveries that could not be made (ecommerce §6.1) ---

// DeskCouldNot is told by dispatch that an order's delivery could not be
// made: the order's sales person is told, to try again or close it.
func (s *Server) DeskCouldNot(ctx context.Context, tenant uuid.UUID, ord storefront.Order, x dispatch.Delivery, reason string) {
	var e desk.Entry
	var on bool
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) (err error) {
		e, on, err = desk.CouldNotTx(ctx, tx, tenant, ord.ID, reason)
		return err
	}); err != nil {
		s.Logger.Warn("desk: a delivery that failed", "tenant", tenant, "reference", ord.Reference, "err", err)
		return
	}
	if !on {
		// Not on the desk: it waits for the business, whose managers say
		// who takes it next.
		s.tellManagers(ctx, tenant, notices.Notice{Kind: notices.Setup, Level: notices.Warning, Title: "Order " + ord.Reference + " could not be delivered",
			Body: deskSentence(deskFailWords[reason]) + " Offer it to a rider again, or cancel it.", Link: "/storefront/orders/" + ord.Reference,
			Group: "delivery-failed:" + x.ID.String()})
		return
	}
	ref := e.Reference
	// The second failure, or an order nobody holds, is the managers' to
	// decide: they are told too.
	if e.DeliveryTries >= desk.MaxTries || e.Holder == nil {
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			managers, err := deskManagersTx(ctx, tx, tenant)
			if err != nil {
				return err
			}
			group := fmt.Sprintf("desk-failed:%s:%d", ref, e.DeliveryTries)
			return s.deskNoticeTx(ctx, tx, tenant, managers, notices.Notice{Kind: notices.Setup, Title: "Order " + ref + " could not be delivered",
				Body: fmt.Sprintf("It has failed %d time%s: %s. It closes in a day unless you send it out again.", e.DeliveryTries, map[bool]string{true: "", false: "s"}[e.DeliveryTries == 1], deskFailWords[reason]),
				Link: "/desk", Group: group}, group)
		}); err != nil {
			s.Logger.Warn("desk: telling the managers of a failed delivery", "tenant", tenant, "reference", ref, "err", err)
		}
	}
	if e.Holder == nil {
		return
	}
	body := fmt.Sprintf("%s could not be delivered: %s.", e.Summary, deskFailWords[reason])
	buttons := []whatsapp.Button{{ID: deskBtn + "again:" + ref, Title: "Try again"}, {ID: deskBtn + "again1:" + ref, Title: "Try tomorrow"}, {ID: deskBtn + "close:" + ref, Title: "Close it"}}
	if e.DeliveryTries >= desk.MaxTries {
		body += fmt.Sprintf(" That is %d times. It closes in a day unless a manager sends it out again.", e.DeliveryTries)
		buttons = buttons[2:]
	}
	s.deskSend(ctx, tenant, *e.Holder, "Could not deliver "+ref, body, buttons)
}

// deskSend tells a member something of the desk: a notice in the app and
// a message on each chat they use (their Taskiem chat when none).
func (s *Server) deskSend(ctx context.Context, tenant, user uuid.UUID, title, body string, buttons []whatsapp.Button) {
	type told struct{ channel, addr string }
	var to []told
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := notices.AddTx(ctx, tx, tenant, []uuid.UUID{user}, notices.Notice{Kind: notices.Setup, Title: title, Body: body, Link: "/desk", Group: "desk:" + title}); err != nil {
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
		if len(to) == 0 && !s.deskOnly(ctx, tenant, user) {
			to = append(to, told{"web", webAddr(user)})
		}
		return nil
	})
	if err != nil {
		s.Logger.Warn("desk: telling a member", "tenant", tenant, "err", err)
		return
	}
	for _, t := range to {
		ch, err := s.chatChannelFor(ctx, t.channel, tenant)
		if err != nil {
			continue
		}
		if _, err := ch.Send(ctx, t.addr, linkPhoneMessage(tenant, ch.Prefix(""), title, body, buttons)); err != nil {
			s.Logger.Warn("desk: a chat message", "tenant", tenant, "err", err)
		}
	}
}

// deskOfferAgain offers an order for delivery again, to the rider whose
// delivery failed last where there is one (rotation leaves out everyone
// who had it before).
func (s *Server) deskOfferAgain(ctx context.Context, tenant uuid.UUID, e desk.Entry, by string) error {
	if s.Dispatch == nil {
		return fmt.Errorf("%w: deliveries are not set up here", errConflict)
	}
	var rider *uuid.UUID
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var id uuid.UUID
		// One retired since is offered nothing: any rider who is free is.
		err := tx.QueryRow(ctx, `SELECT x.rider_id FROM deliveries x JOIN riders r ON r.id = x.rider_id AND r.tenant_id = x.tenant_id
			WHERE x.tenant_id = $1 AND x.order_id = $2 AND x.status = 'failed' AND r.retired_at IS NULL ORDER BY x.failed_at DESC LIMIT 1`, tenant, e.OrderID).Scan(&id)
		if err == nil {
			rider = &id
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	_, err := s.Dispatch.Offer(ctx, tenant, e.Reference, dispatch.OfferIn{Rider: rider, By: by, Again: true})
	return err
}

// deskCancelClosed cancels an order closed after its delivery failed, and
// ends its run's wait for the delivery. A cancel that fails is tried again
// by the sweep, which finds the order closed and still open.
func (s *Server) deskCancelClosed(ctx context.Context, tenant uuid.UUID, e desk.Entry, by string) {
	if s.Orders == nil {
		return
	}
	note := "Could not deliver: " + deskFailWords[e.DeliveryReason]
	get := func() (ord storefront.Order, err error) {
		err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) (err error) {
			ord, err = s.Orders.GetOrder(ctx, tx, tenant, e.Reference)
			return err
		})
		return ord, err
	}
	ord, err := get()
	if err != nil {
		s.Logger.Warn("desk: cancelling a closed order", "tenant", tenant, "reference", e.Reference, "err", err)
		return
	}
	// Paid in full when ordered: a cancel does not move a paid order, a
	// decline does, to refund due, so the business sends the money back
	// (ecommerce decision 9). Anything else is cancelled; part paid (a
	// commitment fee) the cancel itself makes refund due.
	decision := "cancel"
	if ord.Status == "paid" {
		decision = "decline"
	}
	if _, err := s.Orders.Decide(ctx, tenant, e.Reference, decision, note, by); err != nil && !errors.Is(err, storefront.ErrDecision) {
		s.Logger.Warn("desk: cancelling a closed order", "tenant", tenant, "reference", e.Reference, "err", err)
		return
	}
	if ord, err = get(); err != nil {
		return
	}
	// Told once however often the sweep comes back to it.
	l := s.Orders.CustomerLanguage(ctx, tenant)
	text := tr(l, "customer.order_not_delivered", "reference", ord.Reference)
	if ord.Status == "refund_due" {
		text = tr(l, "customer.order_not_delivered_refund", "reference", ord.Reference, "total", storefront.FormatNaira(ord.RefundKobo()))
	}
	if _, err := s.Orders.NotifyCustomer(ctx, tenant, ord.Reference, text, "", "desk-closed:"+ord.Reference); err != nil {
		s.Logger.Warn("desk: telling a buyer their order is closed", "tenant", tenant, "reference", ord.Reference, "err", err)
	}
	if ord.RunID == nil {
		return
	}
	for _, step := range []string{"done", "done_paid"} {
		if err := s.Store.DecideApproval(ctx, runtime.RunRef{ID: *ord.RunID, TenantID: tenant}, step, "rejected", "desk:closed", "desk"); err != nil && !errors.Is(err, runtime.ErrNotFound) {
			s.Logger.Warn("desk: ending a closed order's run", "tenant", tenant, "reference", e.Reference, "err", err)
		}
	}
}

// deskDelivery is Try again (now, or on a day) or Close it, for an order
// whose delivery could not be made: by its sales person or a manager.
func (s *Server) deskDelivery(ctx context.Context, p *Principal, reference, action string, day *time.Time, via, ip string) (desk.Entry, error) {
	if p.UserID == uuid.Nil {
		return desk.Entry{}, fmt.Errorf("%w: a person decides this, not a key", errForbidden)
	}
	manages := p.Can(PermDeskManage)
	var at *time.Time
	if day != nil {
		m := desk.Morning(*day, lagosTZ)
		if !m.After(s.deskNow()) || m.After(desk.Morning(s.deskNow().In(lagosTZ).AddDate(0, 0, 10), lagosTZ)) {
			return desk.Entry{}, fmt.Errorf("%w: the day is from tomorrow, and within 10 days", errBadRequest)
		}
		at = &m
	}
	var e desk.Entry
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		var err error
		switch action {
		case "try_again":
			e, err = desk.TryAgainTx(ctx, tx, p.TenantID, reference, p.UserID, manages, at)
		case "close":
			e, err = desk.CloseTx(ctx, tx, p.TenantID, reference, &p.UserID, manages)
		default:
			err = fmt.Errorf("%w: try_again or close", errBadRequest)
		}
		if err != nil {
			return err
		}
		detail := map[string]any{"via": via, "at": at}
		if ip != "" {
			detail["ip"] = ip
		}
		return auditAsTx(ctx, tx, p, "desk."+action, "storefront_order:"+e.Reference, detail)
	})
	if err != nil {
		return desk.Entry{}, deskErr(err)
	}
	switch {
	case action == "close":
		s.deskCancelClosed(ctx, p.TenantID, e, p.Actor())
	case at == nil:
		if err := s.deskOfferAgain(ctx, p.TenantID, e, p.Actor()); err != nil {
			// Not out after all: it is back to be tried again or closed.
			_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
				_, err := tx.Exec(ctx, `UPDATE desk_orders SET delivery = 'failed' WHERE tenant_id = $1 AND order_id = $2 AND delivery = ''`, p.TenantID, e.OrderID)
				return err
			})
			if errors.Is(err, dispatch.ErrNotReady) || errors.Is(err, dispatch.ErrMove) || errors.Is(err, dispatch.ErrInvalid) {
				return desk.Entry{}, fmt.Errorf("%w: %s", errConflict, dispatchWords(err))
			}
			return desk.Entry{}, err
		}
	default:
		s.background(ctx, "desk: telling a buyer the new day", func(ctx context.Context) { s.deskTellRetry(ctx, p.TenantID, e, *at) })
	}
	return e, nil
}

// deskTellRetry tells a buyer whose delivery could not be made that it is
// tried again, and on which day; the day changed, they are told again.
func (s *Server) deskTellRetry(ctx context.Context, tenant uuid.UUID, e desk.Entry, at time.Time) {
	if s.Orders == nil || s.Orders.Messages == nil {
		return
	}
	day := at.In(lagosTZ).Format("Mon 2 Jan")
	if _, err := s.Orders.NotifyCustomer(ctx, tenant, e.Reference, tr(s.Orders.CustomerLanguage(ctx, tenant), "customer.order_retry", "reference", e.Reference, "day", day), "",
		fmt.Sprintf("desk-retry:%s:%d:%s", e.Reference, e.DeliveryTries, at.In(lagosTZ).Format("20060102"))); err != nil {
		s.Logger.Warn("desk: telling a buyer the new day", "tenant", tenant, "reference", e.Reference, "err", err)
	}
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
		case e.State == desk.StateConfirmed && said.NotTold:
			return c.say(ctx, s, "Confirmed "+ref+". The customer was sent nothing: they pay before delivery, and this business has no way to take the money yet. Call them to say how to pay, and tell your manager.")
		case e.State == desk.StateConfirmed:
			return c.say(ctx, s, "Confirmed "+ref+". The customer is told.")
		case e.State == desk.StateCancelled:
			return c.say(ctx, s, "Cancelled "+ref+". The customer is told.")
		}
		return c.say(ctx, s, "Kept. "+ref+" comes back to you "+deskLaterWords(e, s.deskNow())+".")
	}
	delivery := func(action string, day *time.Time) error {
		e, err := s.deskDelivery(ctx, c.p, ref, action, day, "chat", "")
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return c.say(ctx, s, gone)
		case errors.Is(err, errBadRequest), errors.Is(err, errForbidden), errors.Is(err, errConflict):
			return c.say(ctx, s, "That did not work for "+ref+". Open the desk to decide it.")
		case err != nil:
			return c.say(ctx, s, ref+" could not be offered to a rider now. Open the desk to try again.")
		}
		switch {
		case action == "close":
			return c.say(ctx, s, "Closed "+ref+". The order is cancelled.")
		case e.RetryAt != nil:
			return c.say(ctx, s, ref+" goes out again "+deskLaterWords(desk.Entry{CallAt: e.RetryAt}, s.deskNow())+".")
		}
		return c.say(ctx, s, ref+" is offered to a rider again.")
	}
	switch verb {
	case "again":
		return delivery("try_again", nil)
	case "again1":
		day := s.deskNow().In(lagosTZ).AddDate(0, 0, 1)
		return delivery("try_again", &day)
	case "close":
		return delivery("close", nil)
	case "ok":
		return answer(desk.StateConfirmed, "", nil)
	case "nr":
		// Once more ends the order: said first.
		var e desk.Entry
		if err := chatTx(ctx, s, c, func(tx pgx.Tx) (err error) {
			e, err = desk.ForTx(ctx, tx, c.tenant.ID, ref, c.p.UserID, c.p.Can(PermDeskManage))
			return err
		}); err == nil && e.State == desk.StateNew && e.Attempts >= desk.MaxAttempts {
			return c.say(ctx, s, fmt.Sprintf("%s was not reached %d times already. Not reached again cancels it, and the customer is told you cannot take it.", ref, e.Attempts),
				btn("nrx", "Cancel it"), btn("later", "Call another day"))
		}
		return answer(desk.WhyNotReached, "", nil)
	case "nrx":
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
