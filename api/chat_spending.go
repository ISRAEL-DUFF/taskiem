package api

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneyreport"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// "What did I spend this month?" (and "how much did we spend last week",
// "spending this month", Pidgin's "wetin I spend this month"): the
// spending report Money shows (GET /v1/money/spending,
// engine/moneyreport), in words on every channel ("This month you spent
// ₦X: Rice and grains ₦…, Salaries ₦…"), and in the Taskiem conversation
// a spending card: the total, a bar for each of the five biggest labels
// and the rest as Other, and what it bought (to sell or make with, to
// keep, running). invoice.read, as Money's.

// spendingAsk is a question about spending: the period it asks about in
// group 2 (this month when none).
var spendingAsk = regexp.MustCompile(`^(?:@taskiem\s+)?((?:what|how much) (?:did|have) (?:i|we) (?:spend|spent)|what (?:i|we) (?:don )?spend|(?:my |our )?spending|wetin (?:i|we) (?:don )?spend|how much (?:i|we) (?:don )?spend|spent|expenses)(?:\s+(today|yesterday|this week|last week|this month|last month))?$`)

// spendingPeriod is the period a spending question asks about, "" when
// the words are not one.
func spendingPeriod(cmd string) string {
	m := spendingAsk.FindStringSubmatch(cmd)
	if m == nil {
		return ""
	}
	if m[2] == "" {
		if m[1] == "spent" || m[1] == "expenses" {
			return "" // "spent" alone is the expense words' (whatsapp_money.go)
		}
		return "this month"
	}
	return m[2]
}

// spendingBar is one bar of the spending card: a label's spending, or
// Other's (the labels after the fifth).
type spendingBar struct {
	Name        string `json:"name"`
	Kobo        int64  `json:"kobo"`
	ToSellKobo  int64  `json:"bought_to_sell_kobo"`
	ToKeepKobo  int64  `json:"bought_to_keep_kobo"`
	RunningKobo int64  `json:"running_costs_kobo"`
	Other       bool   `json:"other,omitempty"`
}

// spendingCard is the spending card's data, kept in the Taskiem
// conversation as a message of kind spending.
type spendingCard struct {
	Title       string        `json:"title"`  // Spent this month
	Period      string        `json:"period"` // this month, last week …
	From        string        `json:"from"`   // the first day, 2026-12-01
	To          string        `json:"to"`     // the last day
	TotalKobo   int64         `json:"total_kobo"`
	ToSellKobo  int64         `json:"bought_to_sell_kobo"`
	ToKeepKobo  int64         `json:"bought_to_keep_kobo"`
	RunningKobo int64         `json:"running_costs_kobo"`
	Labels      []spendingBar `json:"labels"`
}

// spendingTop is how many labels have a bar of their own.
const spendingTop = 5

// spendingSpan is a period's [from, to) in Lagos days, ending on today:
// a week starts on Monday.
func spendingSpan(period string, now time.Time) (time.Time, time.Time) {
	day, next := moneyreport.Day(now)
	switch period {
	case "today":
		return day, next
	case "yesterday":
		return day.AddDate(0, 0, -1), day
	case "this week", "last week":
		monday := day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))
		if period == "last week" {
			return monday.AddDate(0, 0, -7), monday
		}
		return monday, next
	case "last month":
		first := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, moneyreport.Lagos)
		return first.AddDate(0, -1, 0), first
	}
	return time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, moneyreport.Lagos), next
}

// spendingCardOf is the card for a period's spending report.
func spendingCardOf(period string, sp moneyreport.Spending) spendingCard {
	c := spendingCard{Title: "Spent " + period, Period: period, From: sp.From.In(moneyreport.Lagos).Format("2006-01-02"),
		To: sp.To.In(moneyreport.Lagos).AddDate(0, 0, -1).Format("2006-01-02"), TotalKobo: sp.TotalKobo,
		ToSellKobo: sp.ToSellKobo, ToKeepKobo: sp.ToKeepKobo, RunningKobo: sp.RunningKobo, Labels: []spendingBar{}}
	var other spendingBar
	for _, l := range sp.Labels { // biggest first (moneyreport)
		if l.Kobo <= 0 {
			continue
		}
		name := l.Name
		if l.LabelID == nil || name == "" {
			name = "Not labelled"
		}
		if len(c.Labels) < spendingTop {
			c.Labels = append(c.Labels, spendingBar{Name: name, Kobo: l.Kobo, ToSellKobo: l.ToSellKobo, ToKeepKobo: l.ToKeepKobo, RunningKobo: l.RunningKobo})
			continue
		}
		other.Kobo += l.Kobo
		other.ToSellKobo += l.ToSellKobo
		other.ToKeepKobo += l.ToKeepKobo
		other.RunningKobo += l.RunningKobo
	}
	if other.Kobo > 0 {
		other.Name, other.Other = "Other", true
		c.Labels = append(c.Labels, other)
	}
	return c
}

// spendingWords is the card in words, for every channel: "This month
// you spent ₦X: Rice and grains ₦…, Salaries ₦…, Other ₦…".
func spendingWords(c *chat, card spendingCard) string {
	when := c.t("wa.money.when." + strings.ReplaceAll(card.Period, " ", "_"))
	if card.TotalKobo <= 0 {
		return c.t("wa.money.spent_none", "when", when)
	}
	parts := make([]string, 0, len(card.Labels))
	for _, b := range card.Labels {
		parts = append(parts, whatsapp.SafeText(b.Name)+" "+invoicing.Naira(b.Kobo))
	}
	return c.t("wa.money.spent", "when", when, "amount", invoicing.Naira(card.TotalKobo), "labels", strings.Join(parts, ", "))
}

// waSpending answers a spending question: the words on every channel,
// and with chat tools (as "how did we do?"'s chart) a spending card in
// the Taskiem conversation.
func (s *Server) waSpending(ctx context.Context, c *chat, cmd string) (bool, error) {
	period := spendingPeriod(cmd)
	if period == "" || c.p == nil || c.state != stateIdle {
		return false, nil
	}
	if !c.p.Can(PermInvoiceRead) {
		return true, c.say(ctx, s, c.t("wa.money.spent_denied", "org", c.tenant.Name))
	}
	from, to := spendingSpan(period, time.Now())
	var sp moneyreport.Spending
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		sp, err = moneyreport.SpendingOf(ctx, tx, c.tenant.ID, from, to)
		return err
	}); err != nil {
		return true, err
	}
	card := spendingCardOf(period, sp)
	if err := c.say(ctx, s, spendingWords(c, card)); err != nil {
		return true, err
	}
	if c.tools || c.cards() {
		b, _ := json.Marshal(card)
		id := s.keepHistory(ctx, c.tenant.ID, c.p.UserID, "web", false, "spending", string(b), nil)
		if live := liveOf(ctx); live != nil && live.user == c.p.UserID && id != uuid.Nil {
			live.add(TaskiemMessage{ID: id, Channel: "web", Kind: "spending", Text: string(b), CreatedAt: time.Now().UTC()})
		}
	}
	return true, nil
}
