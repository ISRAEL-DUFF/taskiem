package api

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneydigest"
	"github.com/israel-duff/taskiem/engine/moneyreport"
)

// The weekly money card (the Taskiem chat's money cards, decided with the
// founder on 10 December 2026): each Monday from 08:00 Lagos, last week's
// money, Monday to Sunday, as a card (chat_history kind money_week) in the
// Taskiem chat of each person who gets the daily money summary: those who
// may read invoices (Money's own permission) and want the money summaries
// on chat (Settings > Notifications). Its figures are the Money page's
// (GET /v1/money/summary, engine/moneyreport): money in and out, invoices
// paid, fees, money not explained (now) and leaks found that week. A week
// with no money in or out at all sends nothing. The week is taken once per
// business (moneydigest.TakeWeek) in the transaction that writes the
// cards, so a second run, or another replica, sends none again.
//
// Its buttons: Get the statement (PDF), the week's money log as the
// statement GET /v1/money/exports/log?format=pdf makes; and Send to my
// accountant, which emails the files chosen in Money's settings
// (money_accountant.go).

// moneyWeekCard is the card as the history keeps it.
type moneyWeekCard struct {
	From             string `json:"from"` // the Monday, 2026-12-01
	To               string `json:"to"`   // the Sunday, 2026-12-07
	InKobo           int64  `json:"in_kobo"`
	OutKobo          int64  `json:"out_kobo"`
	InvoicesPaid     int    `json:"invoices_paid"`
	InvoicesPaidKobo int64  `json:"invoices_paid_kobo"`
	FeesKobo         int64  `json:"fees_kobo"`
	NotExplained     int    `json:"not_explained"`
	NotExplainedKobo int64  `json:"not_explained_kobo"`
	Leaks            int    `json:"leaks"`
	LeaksKobo        int64  `json:"leaks_kobo"`
}

// moneyWeekOf is the card of a week's summary.
func moneyWeekOf(from, to time.Time, sum moneyreport.Summary, notExplained int, notExplainedKobo int64) moneyWeekCard {
	return moneyWeekCard{
		From: from.In(moneyreport.Lagos).Format("2006-01-02"), To: to.In(moneyreport.Lagos).AddDate(0, 0, -1).Format("2006-01-02"),
		InKobo: sum.InSettled, OutKobo: sum.OutSettled, InvoicesPaid: sum.InvoicesPaid, InvoicesPaidKobo: sum.InvoicesPaidKobo,
		FeesKobo: sum.FeesKobo, NotExplained: notExplained, NotExplainedKobo: notExplainedKobo, Leaks: sum.LeaksOpened, LeaksKobo: sum.LeaksOpenedKobo,
	}
}

// weekWords is a week in words: "1 to 7 December", or "29 December to 4
// January" across a month.
func weekWords(from, to time.Time) string {
	if from.Month() == to.Month() {
		return fmt.Sprintf("%d to %d %s", from.Day(), to.Day(), to.Format("January"))
	}
	return fmt.Sprintf("%d %s to %d %s", from.Day(), from.Format("January"), to.Day(), to.Format("January"))
}

// runMoneyWeek sends the weekly cards when they are due (role api).
func (s *Server) runMoneyWeek(ctx context.Context) {
	s.jobBegan(ctx, jobwatch.MoneyWeek)
	every(ctx, 5*time.Minute, func() {
		_, err := s.MoneyWeekTick(ctx, time.Now())
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("money: the weekly card", "err", err)
		}
		s.jobBeat(ctx, jobwatch.MoneyWeek, err)
	})
}

// MoneyWeekTick writes last week's card to each business's people, when it
// is due at now (moneydigest.WeekDue); it answers how many businesses got
// theirs. One business's failure is logged and tried again at the next
// look; it never holds up the others.
func (s *Server) MoneyWeekTick(ctx context.Context, now time.Time) (int, error) {
	from, to, ok := moneydigest.WeekDue(now)
	if !ok {
		return 0, nil
	}
	tenants, err := moneydigest.MoneyTenants(ctx, s.Store.Pool)
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, t := range tenants {
		n, err := s.moneyWeekFor(ctx, t, from, to)
		if err != nil {
			if ctx.Err() != nil {
				return sent, nil //nolint:nilerr // stopping
			}
			s.Logger.Warn("money: the weekly card", "tenant", t, "err", err)
			continue
		}
		if n > 0 {
			sent++
		}
	}
	return sent, nil
}

// moneyWeekFor takes a business's week and writes its card to each of its
// people, in one transaction; it answers how many cards it wrote.
func (s *Server) moneyWeekFor(ctx context.Context, tenant uuid.UUID, from, to time.Time) (int, error) {
	n := 0
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		name, err := moneydigest.ActiveName(ctx, tx, tenant)
		if err != nil || name == "" {
			return err
		}
		if done, err := moneydigest.WeekTaken(ctx, tx, tenant, from); err != nil || done {
			return err
		}
		sum, err := moneyreport.Summarise(ctx, tx, tenant, from, to)
		if err != nil {
			return err
		}
		if moneydigest.Silent(sum) {
			_, _, err = moneydigest.TakeWeek(ctx, tx, tenant, from, "quiet")
			return err
		}
		us, err := moneydigest.Recipients(ctx, tx, tenant, moneydigest.Daily)
		if err != nil {
			return err
		}
		outcome := "sent"
		if len(us) == 0 {
			outcome = "no_one"
		}
		if _, fresh, err := moneydigest.TakeWeek(ctx, tx, tenant, from, outcome); err != nil || !fresh {
			return err
		}
		count, kobo, err := matching.NotExplained(ctx, tx, tenant)
		if err != nil {
			return err
		}
		b, _ := json.Marshal(moneyWeekOf(from, to, sum, count, kobo))
		for _, u := range us {
			if err := s.keepCardTx(ctx, tx, tenant, u, "money_week", string(b)); err != nil {
				return err
			}
			n++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return n, nil
}

// keepCardTx keeps a card Taskiem writes on its own in tx (not in answer
// to anything said), in the person's Taskiem conversation, sealed under
// them as keepHistory seals every message.
func (s *Server) keepCardTx(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID, kind, text string) error {
	env, err := s.sealMemberText(ctx, tx, tenant, user, text)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO chat_history (id, tenant_id, user_id, channel, inbound, kind, body, buttons, expires_at)
		VALUES ($1, $2, $3, 'web', false, $4, $5, '{}', now() + $6::interval)`,
		uuid.Must(uuid.NewV7()), tenant, user, kind, env, s.chatHistoryTTL().String())
	return err
}
