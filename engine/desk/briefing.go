package desk

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// The morning briefing and the weekly report (docs/spec/ecommerce.md
// §10.3): a few lines at the top of the morning's message, each left out
// when it has nothing to say.
//
//	*Orders yesterday:* 48 orders · 31 confirmed (65%) · 27 delivered · ₦1.18M sales · ₦412k made
//	*Adverts:* ₦95k spent · ₦3,500 per delivered order · Instagram lost ₦12k
//	*Desk:* 6 still to call · slowest first call: Tunde (2h 10m)
//	*Riders:* ₦310k cash out · Musa holding ₦84k for 4 days
//	*Stock:* Hair Growth Oil runs out in 3 days · Shea Butter runs out in 4 days
//
// The figures are ProfitTx's for the day (or the week) and the cash with
// riders now (dispatch.CashTx); the caller reads them and fills Briefing.
// On a Monday the same lines are for the week Monday to Sunday, each
// figure with its change from the week before, and two more lines: the
// best and lowest sales person, and the best and worst source.

// SlowestCallsAtLeast is how many first calls a sales person must have
// had in the period for their middle time to be named the slowest: fewer
// mean too little.
const SlowestCallsAtLeast = 3

// RankOrdersAtLeast is how many orders a sales person must have been given
// in the week to be named best or lowest: by how many of them were
// delivered (the success rate), which means little of a handful.
const RankOrdersAtLeast = 10

// Briefing is what the lines are made of.
type Briefing struct {
	// Weekly: the period is last week (Monday to Sunday) and Before is the
	// week before it; otherwise the period is yesterday and Before nil.
	Weekly bool
	Now    Profit
	Before *Profit
	// ToCall is the orders waiting to be called now: on the desk, not put
	// aside for later, not held from a blocked number.
	ToCall int
	// CashOutKobo is the cash riders collected at the door and have not
	// sent back, now; Late the rider past the business's limit who has
	// held theirs the longest (nil when none is).
	CashOutKobo int64
	Late        *HeldCash
	// RunningOut are the products whose stock lasts fewer days than the
	// business's number now, at the pace they were delivered over the last
	// 14 days (riderstock.LastsTx), the soonest out first.
	RunningOut []RunningOut
}

// RunningOut is a product running out: how many whole days its stock
// lasts, and how many are left (none: it has run out).
type RunningOut struct {
	Name  string
	Days  int
	Count int64
}

// StockLineAtMost is how many products the stock line names; the rest are
// "and N more".
const StockLineAtMost = 2

// HeldCash is a rider holding cash past the business's limit: all they
// hold, and for how many whole days they have held the oldest of it.
type HeldCash struct {
	Name string
	Kobo int64
	Days int
}

// Audience is what a person may see of the briefing.
type Audience struct {
	// Manage: the whole desk (desk.manage). Money: the business's money
	// (invoice.read): sales, made, adverts and cash. Work: orders of
	// their own (desk.work); Me is who they are. Stock: the business's
	// stock (storefront.manage, as the Stock page's settings), what is
	// running out.
	Manage, Money, Work, Stock bool
	Me                         uuid.UUID
}

// Lines are the briefing for one person in l, those with nothing to say
// left out; none for a person it has nothing for.
func (b Briefing) Lines(l lang.Tag, a Audience) []string {
	w := words{l: l}
	var out []string
	add := func(s string) {
		if s != "" {
			out = append(out, s)
		}
	}
	if a.Manage || a.Money {
		add(b.periodLine(w, a.Money))
	}
	if a.Manage && a.Money {
		add(b.advertsLine(w))
	}
	if a.Manage {
		add(b.deskLine(w))
	}
	if a.Manage && a.Money {
		add(b.ridersLine(w))
	}
	if a.Stock {
		add(b.stockLine(w))
	}
	if b.Weekly && a.Manage {
		add(b.peopleLine(w))
	}
	if b.Weekly && a.Manage && a.Money {
		add(b.sourcesLine(w))
	}
	if a.Work && !a.Manage {
		add(b.ownLine(w, a.Me))
	}
	return out
}

// words are the briefing's messages in one language.
type words struct{ l lang.Tag }

func (w words) t(id string, args ...string) string { return lang.Default().Text(w.l, id, args...) }

// line is a labelled line of figures, "" with none.
func (w words) line(label string, parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	return w.t(label, "figures", strings.Join(parts, " · "))
}

// before is the week before's figures, nil on a day's briefing.
func (b Briefing) before() *Figures {
	if b.Before == nil {
		return nil
	}
	return &b.Before.Total
}

// Change is how a week's figure moved on the week before's, in whole
// percent; ok is false when the week before had nothing (or less) to
// measure a share of.
func Change(now, before int64) (pct int, ok bool) {
	if before <= 0 {
		return 0, false
	}
	return int(math.Round(float64(now-before) * 100 / float64(before))), true
}

// change is what follows a weekly figure: "+12%", "-8%", or what it was
// when the week before had nothing ("was 0"); "" on a day's briefing, or
// when both weeks had nothing. show writes the week before's figure.
func (w words) change(weekly bool, now, before int64, show func(int64) string) string {
	if !weekly || (now == 0 && before == 0) {
		return ""
	}
	if pct, ok := Change(now, before); ok {
		return fmt.Sprintf("%+d%%", pct)
	}
	if now == before {
		return ""
	}
	return w.t("brief.was", "value", show(before))
}

// with puts a change after a figure: "48 orders (+12%)".
func with(figure, change string) string {
	if change == "" {
		return figure
	}
	return figure + " (" + change + ")"
}

func count(n int64) string { return strconv.FormatInt(n, 10) }

// periodLine: the orders that came, were confirmed (with the confirmation
// rate) and were delivered, and, for one who may see money, the sales and
// what was made.
func (b Briefing) periodLine(w words, money bool) string {
	t, was := b.Now.Total, b.before()
	if was == nil {
		was = &Figures{}
	}
	if t.Orders == 0 && t.Confirmed == 0 && t.Delivered == 0 && was.Orders == 0 && was.Confirmed == 0 && was.Delivered == 0 {
		return ""
	}
	orders := w.t("brief.orders", "n", strconv.Itoa(t.Orders))
	if t.Orders == 1 {
		orders = w.t("brief.orders_one")
	}
	parts := []string{with(orders, w.change(b.Weekly, int64(t.Orders), int64(was.Orders), count))}
	chg := w.change(b.Weekly, int64(t.Confirmed), int64(was.Confirmed), count)
	confirmed := with(w.t("brief.confirmed", "n", strconv.Itoa(t.Confirmed)), chg)
	if r := t.Rates.Confirmation; r != nil && chg != "" {
		confirmed = w.t("brief.confirmed_rate_change", "n", strconv.Itoa(t.Confirmed), "rate", strconv.Itoa(percent(*r)), "change", chg)
	} else if r != nil {
		confirmed = w.t("brief.confirmed_rate", "n", strconv.Itoa(t.Confirmed), "rate", strconv.Itoa(percent(*r)))
	}
	parts = append(parts, confirmed)
	parts = append(parts, with(w.t("brief.delivered", "n", strconv.Itoa(t.Delivered)), w.change(b.Weekly, int64(t.Delivered), int64(was.Delivered), count)))
	if money && (t.Delivered > 0 || was.Delivered > 0) {
		parts = append(parts, with(w.t("brief.sales", "amount", storefront.CompactNaira(t.SalesKobo)), w.change(b.Weekly, t.SalesKobo, was.SalesKobo, storefront.CompactNaira)))
		parts = append(parts, with(w.t("brief.made", "amount", storefront.CompactNaira(t.MadeKobo)), w.change(b.Weekly, t.MadeKobo, was.MadeKobo, storefront.CompactNaira)))
	}
	label := "brief.yesterday"
	if b.Weekly {
		label = "brief.last_week"
	}
	return w.line(label, parts)
}

// percent is a share as a whole percent.
func percent(share float64) int { return int(math.Round(share * 100)) }

// advertsLine: what was spent, for each order delivered, and the source
// that lost the most (made below nothing) of those something was spent on.
func (b Briefing) advertsLine(w words) string {
	t, was := b.Now.Total, b.before()
	if was == nil {
		was = &Figures{}
	}
	var parts []string
	if t.AdvertsKobo > 0 || was.AdvertsKobo > 0 {
		parts = append(parts, with(w.t("brief.spent", "amount", storefront.CompactNaira(t.AdvertsKobo)), w.change(b.Weekly, t.AdvertsKobo, was.AdvertsKobo, storefront.CompactNaira)))
	}
	if t.Ads != nil && t.Ads.PerDeliveredKobo != nil {
		// Its change only against a week that had one: a week with nothing
		// delivered or spent had no cost per order to be compared with.
		chg := ""
		if was.Ads != nil && was.Ads.PerDeliveredKobo != nil {
			chg = w.change(b.Weekly, *t.Ads.PerDeliveredKobo, *was.Ads.PerDeliveredKobo, storefront.CompactNaira)
		}
		parts = append(parts, with(w.t("brief.per_delivered", "amount", storefront.CompactNaira(*t.Ads.PerDeliveredKobo)), chg))
	}
	var lost *Row
	for i, r := range b.Now.Sources {
		if r.Key == "" || r.AdvertsKobo <= 0 || r.MadeKobo >= 0 {
			continue
		}
		if lost == nil || r.MadeKobo < lost.MadeKobo || (r.MadeKobo == lost.MadeKobo && r.Key < lost.Key) {
			lost = &b.Now.Sources[i]
		}
	}
	if lost != nil {
		parts = append(parts, w.t("brief.source_lost", "source", rowName(*lost), "amount", storefront.CompactNaira(-lost.MadeKobo)))
	}
	return w.line("brief.adverts", parts)
}

// rowName is a row's name, else its key (a source's word).
func rowName(r Row) string {
	if r.Name != "" {
		return r.Name
	}
	return r.Key
}

// Slowest is the sales person whose middle first call was the slowest of
// those with at least SlowestCallsAtLeast first calls in the period; nil
// when nobody had that many.
func Slowest(people []Row) *Row {
	var out *Row
	for i, r := range people {
		fc := r.Times.FirstCall
		if r.Key == "" || r.Name == "" || fc == nil || fc.Of < SlowestCallsAtLeast {
			continue
		}
		if out == nil || fc.Minutes > out.Times.FirstCall.Minutes || (fc.Minutes == out.Times.FirstCall.Minutes && r.Name < out.Name) {
			out = &people[i]
		}
	}
	return out
}

// deskLine: the orders still to call now, and the slowest first call of
// the period.
func (b Briefing) deskLine(w words) string {
	var parts []string
	if b.ToCall > 0 {
		parts = append(parts, w.t("brief.to_call", "n", strconv.Itoa(b.ToCall)))
	}
	if s := Slowest(b.Now.People); s != nil {
		parts = append(parts, w.t("brief.slowest", "name", s.Name, "time", TimeWords(s.Times.FirstCall.Minutes)))
	}
	return w.line("brief.desk", parts)
}

// TimeWords writes minutes as the desk's pages do: 25m, 1h 20m, 2h, 1d 3h.
func TimeWords(minutes int) string {
	switch {
	case minutes < 60:
		return fmt.Sprintf("%dm", minutes)
	case minutes < 24*60:
		if minutes%60 == 0 {
			return fmt.Sprintf("%dh", minutes/60)
		}
		return fmt.Sprintf("%dh %dm", minutes/60, minutes%60)
	default:
		d, h := minutes/(24*60), minutes%(24*60)/60
		if h == 0 {
			return fmt.Sprintf("%dd", d)
		}
		return fmt.Sprintf("%dd %dh", d, h)
	}
}

// ridersLine: the cash with riders now, and the rider held past the limit
// longest.
func (b Briefing) ridersLine(w words) string {
	if b.CashOutKobo <= 0 {
		return ""
	}
	parts := []string{w.t("brief.cash_out", "amount", storefront.CompactNaira(b.CashOutKobo))}
	if x := b.Late; x != nil && x.Kobo > 0 {
		days := w.t("brief.days", "n", strconv.Itoa(x.Days))
		if x.Days == 1 {
			days = w.t("brief.days_one")
		}
		parts = append(parts, w.t("brief.cash_late", "name", x.Name, "amount", storefront.CompactNaira(x.Kobo), "days", days))
	}
	return w.line("brief.riders", parts)
}

// stockLine: the products running out soonest, "Hair Growth Oil runs out
// in 3 days", at most StockLineAtMost of them and "and N more". The same
// on a Monday: days left are of now, with nothing to change on.
func (b Briefing) stockLine(w words) string {
	var parts []string
	for i, x := range b.RunningOut {
		if i == StockLineAtMost {
			parts = append(parts, w.t("brief.stock_more", "n", strconv.Itoa(len(b.RunningOut)-i)))
			break
		}
		switch {
		case x.Count <= 0:
			parts = append(parts, w.t("brief.run_out", "name", x.Name))
		case x.Days <= 0:
			parts = append(parts, w.t("brief.runs_out_today", "name", x.Name))
		default:
			days := w.t("brief.days", "n", strconv.Itoa(x.Days))
			if x.Days == 1 {
				days = w.t("brief.days_one")
			}
			parts = append(parts, w.t("brief.runs_out", "name", x.Name, "days", days))
		}
	}
	return w.line("brief.stock", parts)
}

// Ranked are the best and the lowest of some rows by a measure, those that
// do not qualify left out; both nil with fewer than two.
func ranked(rows []Row, qualifies func(Row) bool, better func(a, b Row) bool) (best, worst *Row) {
	var list []Row
	for _, r := range rows {
		if qualifies(r) {
			list = append(list, r)
		}
	}
	if len(list) < 2 {
		return nil, nil
	}
	sort.SliceStable(list, func(i, j int) bool { return better(list[i], list[j]) })
	return &list[0], &list[len(list)-1]
}

// BestPeople are the best and lowest sales people of the week by their
// success rate (delivered of the orders given to them), of those given at
// least RankOrdersAtLeast; more delivered first on a tie, then by name.
// Both nil with fewer than two such people.
func BestPeople(people []Row) (best, worst *Row) {
	return ranked(people, func(r Row) bool {
		return r.Key != "" && r.Name != "" && r.Orders >= RankOrdersAtLeast && r.Rates.Success != nil
	}, func(a, b Row) bool {
		if *a.Rates.Success != *b.Rates.Success {
			return *a.Rates.Success > *b.Rates.Success
		}
		if a.Came.Delivered != b.Came.Delivered {
			return a.Came.Delivered > b.Came.Delivered
		}
		return a.Name < b.Name
	})
}

// BestSources are the best and worst sources of the week by what they
// made for each naira of adverts, of those something was spent on; both
// nil with fewer than two.
func BestSources(sources []Row) (best, worst *Row) {
	return ranked(sources, func(r Row) bool {
		return r.Key != "" && r.AdvertsKobo > 0 && r.Ads != nil
	}, func(a, b Row) bool {
		if a.Ads.MadePerNairaKobo != b.Ads.MadePerNairaKobo {
			return a.Ads.MadePerNairaKobo > b.Ads.MadePerNairaKobo
		}
		return a.Key < b.Key
	})
}

func (b Briefing) peopleLine(w words) string {
	best, worst := BestPeople(b.Now.People)
	if best == nil {
		return ""
	}
	return w.line("brief.people", []string{
		w.t("brief.person_best", "name", best.Name, "rate", strconv.Itoa(percent(*best.Rates.Success)), "n", strconv.Itoa(best.Orders)),
		w.t("brief.person_worst", "name", worst.Name, "rate", strconv.Itoa(percent(*worst.Rates.Success)), "n", strconv.Itoa(worst.Orders)),
	})
}

func (b Briefing) sourcesLine(w words) string {
	best, worst := BestSources(b.Now.Sources)
	if best == nil {
		return ""
	}
	return w.line("brief.sources", []string{
		w.t("brief.source_best", "name", rowName(*best), "amount", signedNaira(best.Ads.MadePerNairaKobo)),
		w.t("brief.source_worst", "name", rowName(*worst), "amount", signedNaira(worst.Ads.MadePerNairaKobo)),
	})
}

// signedNaira writes kobo in full, a loss with its minus first: -₦1.20.
func signedNaira(kobo int64) string {
	if kobo < 0 {
		return "-" + storefront.FormatNaira(-kobo)
	}
	return storefront.FormatNaira(kobo)
}

// ownLine is a sales person's own: the orders given to them, confirmed and
// delivered, and the commission they earned.
func (b Briefing) ownLine(w words, me uuid.UUID) string {
	find := func(p *Profit) Figures {
		if p != nil {
			for _, r := range p.People {
				if r.Key == me.String() {
					return r.Figures
				}
			}
		}
		return Figures{}
	}
	t, was := find(&b.Now), find(b.Before)
	if t.Orders == 0 && t.Confirmed == 0 && t.Delivered == 0 && t.CommissionKobo == 0 &&
		was.Orders == 0 && was.Confirmed == 0 && was.Delivered == 0 && was.CommissionKobo == 0 {
		return ""
	}
	given := w.t("brief.given", "n", strconv.Itoa(t.Orders))
	if t.Orders == 1 {
		given = w.t("brief.given_one")
	}
	parts := []string{
		with(given, w.change(b.Weekly, int64(t.Orders), int64(was.Orders), count)),
		with(w.t("brief.confirmed", "n", strconv.Itoa(t.Confirmed)), w.change(b.Weekly, int64(t.Confirmed), int64(was.Confirmed), count)),
		with(w.t("brief.delivered", "n", strconv.Itoa(t.Delivered)), w.change(b.Weekly, int64(t.Delivered), int64(was.Delivered), count)),
	}
	if t.CommissionKobo > 0 || was.CommissionKobo > 0 {
		parts = append(parts, with(w.t("brief.commission", "amount", storefront.CompactNaira(t.CommissionKobo)), w.change(b.Weekly, t.CommissionKobo, was.CommissionKobo, storefront.CompactNaira)))
	}
	label := "brief.mine"
	if b.Weekly {
		label = "brief.mine_week"
	}
	return w.line(label, parts)
}

// ToCallTx is how many orders wait to be called now: new on the desk, not
// put aside to call back later, not held from a blocked number.
func ToCallTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (int, error) {
	var n int
	err := tx.QueryRow(ctx, `SELECT count(*) FROM desk_orders WHERE tenant_id = $1 AND state = 'new' AND call_at IS NULL
		AND NOT (hold = 'blocked' AND released_at IS NULL)`, tenant).Scan(&n)
	return n, err
}

// BriefingKeys are the messages the briefing uses, which every language
// has (a test checks).
var BriefingKeys = []string{"brief.yesterday", "brief.last_week", "brief.orders", "brief.orders_one", "brief.confirmed", "brief.confirmed_rate", "brief.confirmed_rate_change",
	"brief.delivered", "brief.sales", "brief.made", "brief.was", "brief.adverts", "brief.spent", "brief.per_delivered", "brief.source_lost",
	"brief.desk", "brief.to_call", "brief.slowest", "brief.riders", "brief.cash_out", "brief.cash_late", "brief.days", "brief.days_one",
	"brief.people", "brief.person_best", "brief.person_worst", "brief.sources", "brief.source_best", "brief.source_worst",
	"brief.mine", "brief.mine_week", "brief.given", "brief.given_one", "brief.commission", "brief.link",
	"brief.stock", "brief.runs_out", "brief.runs_out_today", "brief.run_out", "brief.stock_more"}
