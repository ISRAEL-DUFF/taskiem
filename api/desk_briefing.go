package api

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/desk"
	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/moneydigest"
	"github.com/israel-duff/taskiem/engine/riderstock"
)

// The morning briefing and the weekly report (docs/spec/ecommerce.md
// §10.3): the lines at the top of the morning's summary of a business
// with E-commerce on, which the Digester queues at 07:00 Lagos to its
// owners, desk managers and sales people as well as to those who get the
// money summary. The figures are read when the message is sent; the lines
// are engine/desk's (desk.Briefing.Lines).

// deskBriefingTx reads the briefing's figures for day (a Lagos day): that
// day's, or, when day is a Sunday, the week Monday to Sunday's with the
// week before's (the weekly report, which takes Monday's briefing's
// place). now is when the cash with riders and the orders to call are
// counted. False with the area off.
func (s *Server) deskBriefingTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, day, now time.Time) (desk.Briefing, bool, error) {
	var b desk.Briefing
	on, err := areas.Enabled(ctx, tx, tenant, areas.Ecommerce)
	if err != nil || !on {
		return b, false, err
	}
	from := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, lagosTZ)
	to := from.AddDate(0, 0, 1)
	if from.Weekday() == time.Sunday {
		b.Weekly = true
		from = to.AddDate(0, 0, -7)
		before, err := desk.ProfitTx(ctx, tx, tenant, from.AddDate(0, 0, -7), from, lagosTZ)
		if err != nil {
			return b, false, err
		}
		b.Before = &before
	}
	if b.Now, err = desk.ProfitTx(ctx, tx, tenant, from, to, lagosTZ); err != nil {
		return b, false, err
	}
	if err := s.deskNamesTx(ctx, tx, tenant, &b.Now); err != nil {
		return b, false, err
	}
	if b.ToCall, err = desk.ToCallTx(ctx, tx, tenant); err != nil {
		return b, false, err
	}
	cash, err := dispatch.CashTx(ctx, tx, tenant, now, lagosTZ)
	if err != nil {
		return b, false, err
	}
	for _, c := range cash.Riders {
		held := c.UnderDayKobo + c.DaysKobo + c.OverDaysKobo
		b.CashOutKobo += held
		// The riders come oldest cash first: the first late one has held
		// theirs longest.
		if c.Late && b.Late == nil && s.Riders != nil {
			r, err := s.Riders.GetTx(ctx, tx, tenant, c.RiderID)
			if err != nil {
				return b, false, err
			}
			b.Late = &desk.HeldCash{Name: r.Name, Kobo: held, Days: int(now.Sub(c.Oldest) / (24 * time.Hour))}
		}
	}
	// What runs out soonest, under the business's number (ecommerce §10.4).
	lasts, err := riderstock.LastsTx(ctx, tx, tenant, now, lagosTZ)
	if err != nil {
		return b, false, err
	}
	for _, x := range lasts.RunningOut() {
		b.RunningOut = append(b.RunningOut, desk.RunningOut{Name: x.Item, Days: *x.Days, Count: x.Count})
	}
	return b, true, nil
}

// deskBriefingLines are the briefing's lines for one person in l, as they
// may see them now: the whole of it for those who manage the desk (its
// money only with invoice.read), their own line for a sales person, and
// the day's line for one who gets the money summary (money) and does not
// work the desk; and what runs out soonest for one who manages stock
// (storefront.manage, ecommerce §10.4). None with the area off, for one who turned the daily
// summary off, or with nothing to say.
func (s *Server) deskBriefingLines(ctx context.Context, tx pgx.Tx, l lang.Tag, tenant, user uuid.UUID, day, now time.Time, money bool) ([]string, error) {
	p, err := s.principalOf(ctx, tenant, user)
	if errors.Is(err, errNotMember) {
		return nil, nil // no longer a member: nothing of the desk
	}
	if err != nil {
		return nil, err
	}
	a := desk.Audience{Manage: p.Can(access.DeskManage), Work: p.Can(access.DeskWork), Money: p.Can(PermInvoiceRead), Stock: p.Can(PermStorefrontManage), Me: user}
	if a.Manage || a.Work {
		off, err := moneydigest.TurnedOff(ctx, tx, user)
		if err != nil {
			return nil, err
		}
		if off {
			return nil, nil
		}
	} else if !money {
		return nil, nil
	}
	b, on, err := s.deskBriefingTx(ctx, tx, tenant, day, now)
	if errors.Is(err, desk.ErrInvalid) {
		// More orders than Profit reads at once: the money summary goes
		// without the briefing rather than not at all.
		s.Logger.Warn("desk: the morning briefing", "tenant", tenant, "err", err)
		return nil, nil
	}
	if err != nil || !on {
		return nil, err
	}
	return b.Lines(l, a), nil
}
