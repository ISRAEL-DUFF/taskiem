package api

// What owners ask of the day (VT3): what sold, what came in, who paid,
// the till, what was spent on one thing; and the few things said every day
// that had no command of their own: remind everyone who owes, "paid all
// they owe", a statement, and a phone, a meter or an amount not said.

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneyreport"
	"github.com/israel-duff/taskiem/engine/sales"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

var typedRun = regexp.MustCompile(`(?i)^run\s`)

const evPeriod = `(?:\s+(today|yesterday|this week|last week|this month|last month))?`

var (
	soldWhatCmd = regexp.MustCompile(`^(what sold|best sellers)` + evPeriod + `$`)
	moneyInCmd  = regexp.MustCompile(`^money in` + evPeriod + `(?:\s+(?:by\s+)?(cash|transfer|pos))?$`)
	soldByCmd   = regexp.MustCompile(`^what sold by ([^:]{2,60}):` + evPeriod + `$`)
	whoSoldCmd  = regexp.MustCompile(`^who sold:` + evPeriod + `$`)
	whoPaidCmd  = regexp.MustCompile(`^who paid` + evPeriod + `$`)
	spentOnCmd  = regexp.MustCompile(`^spent on ([^:]{2,40}):` + evPeriod + `$`)
	// "spent on diesel this week", no amount: a question. "today" and
	// "yesterday" may be a spend half said, whose amount is asked.
	spentOnAsked = regexp.MustCompile(`^spent on ([^:\d]{2,40}?) (this week|last week|this month|last month)$`)
	profitAsked  = regexp.MustCompile(`^(?:please\s+)?(?:(?:how|what|show|tell|calculate|work out|give|wetin)\b.*\b(?:profits?|gain)|(?:my |our )?(?:profits?|gain))\b(.*)$`)
	profitWhen   = regexp.MustCompile(`\b(today|yesterday|this week|last week|this month|last month)\b`)
	statementCmd = regexp.MustCompile(`^my statement for(?:\s+(.{3,20}))?$`)
	paidAllCmd   = regexp.MustCompile(`(?i)^(.{1,60}?) paid (all|half of what) they owe(?:\s+(cash|transfer))?$`)

	// Bought for the one speaking, with no number said.
	mineAirtime = regexp.MustCompile(`(?i)^(?:(?:please\s+)?(?:recharge|top\s*-?up|load|credit)\s+(?:my|me|this)\b.*|(?:buy|get|send|give|put|load|i\s+need|i\s+want|sub)\b.*\b(?:airtime|recharge|recharge\s+card|card|credit|data)\b.*)$`)
	mineBill    = regexp.MustCompile(`(?i)^(?:(?:pay|buy|renew|recharge|top\s*-?up|load|subscribe|sub|get)\b.*|.*\b(?:cut|don\s+finish|finished|expired?)\b.*\b(?:sub|pay|renew|load|recharge)\b.*)$`)
	payNoSum    = regexp.MustCompile(`(?i)^(?:(?:send|transfer|give)\s+(?:some\s+)?money\s+to|pay)\s+((?:my\s+|the\s+)?[\p{L}][\p{L}' ]{1,40})$`)
)

// everydayWorldOf is what the business has, read only if a sentence needs
// it, and once.
func (s *Server) everydayWorldOf(ctx context.Context, c *chat) everydayWorld {
	var items []everydayItem
	var full []stock.Item
	read := false
	load := func() {
		if read || c.p == nil || c.tenant.ID == uuid.Nil {
			return
		}
		read = true
		_, list, err := s.stockItems(s.waTablesCtx(ctx, c), c.tenant.ID)
		if err != nil {
			return // no stock kept, or not read just now: words of stock are none here
		}
		full = list
		for _, it := range list {
			if it.Retired() || it.VariantOf != "" {
				continue
			}
			x := everydayItem{Name: it.Name, Unit: stock.Singular(it.Unit)}
			if it.PriceKobo != nil {
				x.PriceKobo = *it.PriceKobo
			}
			items = append(items, x)
		}
	}
	var names []string
	asked := false
	return everydayWorld{
		items: func() []everydayItem { load(); return items },
		has:   func(name string) bool { load(); return len(matchStock(full, name)) > 0 },
		owing: func() []string {
			if asked || s.Invoices == nil || c.p == nil || c.tenant.ID == uuid.Nil || !c.p.Can(PermInvoiceRead) {
				return names
			}
			asked = true
			list, err := s.whoOwesNow(ctx, c, 200)
			if err != nil {
				s.Logger.Warn("chat: reading who owes", "err", err)
				return nil
			}
			for _, o := range list {
				names = append(names, o.Name)
			}
			return names
		},
	}
}

// owingNow is someone who owes, and what.
type owingNow struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kobo int64  `json:"kobo"`
}

// whoOwesNow are those who owe the business, the most first.
func (s *Server) whoOwesNow(ctx context.Context, c *chat, limit int) ([]owingNow, error) {
	var out []owingNow
	err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT customer_id, sum(total_kobo - paid_kobo)::bigint, (array_agg(id ORDER BY created_at DESC))[1]
			FROM customer_invoices WHERE tenant_id = $1 AND status IN ('recorded', 'sent', 'part_paid', 'overdue')
			GROUP BY customer_id ORDER BY 2 DESC, 1 LIMIT $2`, c.tenant.ID, limit)
		if err != nil {
			return err
		}
		type row struct {
			o   owingNow
			inv uuid.UUID
		}
		list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
			var x row
			return x, r.Scan(&x.o.ID, &x.o.Kobo, &x.inv)
		})
		if err != nil {
			return err
		}
		for _, x := range list {
			inv, err := s.Invoices.Get(ctx, tx, c.tenant.ID, x.inv.String())
			if err != nil {
				return err
			}
			x.o.Name = strings.TrimSpace(inv.Customer.Name)
			out = append(out, x.o)
		}
		return nil
	})
	return out, err
}

// everydayTyped is a message typed in people's own words, as the command
// it is; false when it is none, and is read as it was typed.
func (s *Server) everydayTyped(ctx context.Context, c *chat, loose bool) (string, bool) {
	// Never someone else's words sent on ("I sold 2 bags for 90k").
	if c.said || c.plain || c.in.Forwarded || c.p == nil || c.tenant.ID == uuid.Nil || c.state != stateIdle || c.in.Reply != "" || c.in.Quoted != "" || c.in.Type != "" && c.in.Type != "text" ||
		strings.Contains(strings.TrimSpace(c.in.Text), "\n") {
		return "", false
	}
	if voiceSchoolSays(c.in.Text) && s.chatAreas(ctx, c).On(areas.Schools) {
		return "", false // the school's words are the school's to read
	}
	if _, _, ok, _ := s.schoolRead(ctx, c, c.in.Text, false); ok {
		return "", false
	}
	if typedRun.MatchString(strings.TrimSpace(c.in.Text)) {
		return "", false // "run payroll" typed runs a workflow of that name
	}
	// Said of another day: its day is kept with the command's words.
	rest, day, _ := voiceDay(c.in.Text, time.Now())
	w := s.everydayWorldOf(ctx, c)
	read := everyday
	if loose {
		read = everydayLoose
	}
	r, ok := read(c.in.Text, w)
	if ok && r.Kind == "" {
		return "", false // half of it: what it lacks is asked as before
	}
	if ok && (day == "" || !r.record()) {
		return r.Say, true
	}
	if day == "" {
		return "", false
	}
	r, ok = read(rest, w)
	if _, cmd, good := parseMoneyCommand(rest); !ok && cmd && good {
		return rest + " " + day, true // "yesterday spent 5,000 on fuel"
	}
	if !ok || r.Action != "money.spent" && r.Action != "money.cash" {
		return "", false // recorded under today, and not said so: left as typed
	}
	return r.Say + " " + day, true
}

// plainYes are a yes said in more words, with nothing else in them.
var plainYes = map[string]bool{"yes please": true, "yes pls": true, "yes abeg": true, "yeah": true, "yep": true, "yes o": true}

// saleSmallRe is a sale typed with how many in words: "sold two jollof
// rice cash".
var saleSmallRe = regexp.MustCompile(`(?i)^(\s*(?:(?:i|we)\s+)?(?:(?:just|don)\s+)*(?:sold|sell)\s+)(one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve)\s+([\pL'-]+)`)

// saleInFigures is a typed sale with how many put in figures, as the sale
// is read; the words as they are when they are part of a name ("Seven Up",
// or something stocked by those words).
func (s *Server) saleInFigures(ctx context.Context, c *chat, text string) string {
	m := saleSmallRe.FindStringSubmatchIndex(text)
	if m == nil || c.said || c.state != stateIdle || c.in.Reply != "" || c.p == nil || c.p.you {
		return text
	}
	num, next := text[m[4]:m[5]], text[m[6]:m[7]]
	if strings.EqualFold(next, "up") || !s.Stock.Ready() {
		return text
	}
	if named, err := s.stockHas(ctx, c, num+" "+next); err != nil || named {
		return text
	}
	return text[:m[4]] + voiceSmallUnits[strings.ToLower(num)] + text[m[5]:]
}

// waEverydayAnswers answers those questions and commands; false for any
// other words.
func (s *Server) waEverydayAnswers(ctx context.Context, c *chat, text, cmd string) (bool, error) {
	if c.p == nil || c.tenant.ID == uuid.Nil || c.state != stateIdle || c.in.Reply != "" {
		return false, nil
	}
	if done, err := s.waExpenseCardReply(ctx, c, cmd); done || err != nil {
		return done, err
	}
	if m := soldWhatCmd.FindStringSubmatch(cmd); m != nil {
		if !s.salesFor(c.p).any() {
			return true, c.say(ctx, s, c.t("wa.money.spent_denied", "org", c.tenant.Name))
		}
		return true, s.waSoldWhat(ctx, c, m[1] == "best sellers", m[2])
	}
	by, name := []string(nil), ""
	if by = soldByCmd.FindStringSubmatch(cmd); by != nil {
		name = by[1]
	} else if by = whoSoldCmd.FindStringSubmatch(cmd); by != nil {
		by = append(by, by[1])
	}
	if by != nil {
		// Who sold what is the counter's own record.
		if !s.salesFor(c.p).counter {
			return true, c.say(ctx, s, c.t("wa.money.spent_denied", "org", c.tenant.Name))
		}
		return true, s.waWhoSold(ctx, c, name, by[2])
	}
	money := func(fn func() error) (bool, error) {
		if !c.p.Can(PermInvoiceRead) {
			return true, c.say(ctx, s, c.t("wa.money.spent_denied", "org", c.tenant.Name))
		}
		return true, fn()
	}
	if m := moneyInCmd.FindStringSubmatch(cmd); m != nil && (m[1] != "" || m[2] != "") {
		return money(func() error { return s.waMoneyIn(ctx, c, m[1], m[2]) })
	}
	if m := whoPaidCmd.FindStringSubmatch(cmd); m != nil {
		return money(func() error { return s.waWhoPaid(ctx, c, m[1]) })
	}
	if m := spentOnCmd.FindStringSubmatch(cmd); m != nil {
		return money(func() error { return s.waSpentOn(ctx, c, m[1], m[2]) })
	}
	if m := spentOnAsked.FindStringSubmatch(cmd); m != nil {
		return money(func() error { return s.waSpentOn(ctx, c, m[1], m[2]) })
	}
	if profitAsked.MatchString(cmd) {
		return money(func() error { return s.waProfit(ctx, c, profitWhen.FindString(cmd)) })
	}
	if cmd == "cash in the till" {
		return money(func() error { return s.waTill(ctx, c) })
	}
	if m := statementCmd.FindStringSubmatch(cmd); m != nil {
		return money(func() error {
			when := strings.TrimSpace(m[1])
			if when == "" {
				when = "this month"
			}
			return c.say(ctx, s, c.t("wa.everyday.statement", "when", whatsapp.SafeText(voiceTitle(when)), "link", s.PublicURL+"/money/transactions"))
		})
	}
	if s.Invoices != nil && s.chatAreas(ctx, c).On(areas.Money) {
		if cmd == evRemindAll {
			return true, s.waRemindAll(ctx, c)
		}
		if m := paidAllCmd.FindStringSubmatch(strings.TrimRight(strings.TrimSpace(text), ".!?")); m != nil {
			return true, s.waPaidAll(ctx, c, m[1], strings.EqualFold(m[2], "all"), strings.ToLower(m[3]))
		}
	}
	return s.waMine(ctx, c, text)
}

func periodOr(period, or string) string {
	if period == "" {
		return or
	}
	return period
}

// whenWords is a period starting an answer: "This week".
func whenWords(c *chat, period string) string {
	return c.t("wa.money.when." + strings.ReplaceAll(period, " ", "_"))
}

// soldLine is one thing sold in a period.
type soldLine struct {
	Item, Unit string
	N, Kobo    int64
}

// soldWhat is what sold from from to to, the most money first: at the
// counter, and in the orders accepted.
func soldWhat(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, to time.Time, f salesFrom) ([]soldLine, error) {
	rows, err := tx.Query(ctx, `SELECT max(item), max(unit), sum(n)::bigint, sum(kobo)::bigint FROM (
		SELECT l->>'item' AS item, COALESCE(l->>'unit', '') AS unit, (l->>'quantity')::bigint AS n, (l->>'line_kobo')::bigint AS kobo
		  FROM stock_sales x, jsonb_array_elements(x.lines) l
		 WHERE $4 AND x.tenant_id = $1 AND x.sold_at >= $2 AND x.sold_at < $3 AND x.undone_at IS NULL
		UNION ALL
		SELECT l->>'name', '', (l->>'quantity')::bigint, COALESCE((l->>'price_kobo')::bigint, 0) * (l->>'quantity')::bigint
		  FROM storefront_orders o, jsonb_array_elements(o.basket) l
		 WHERE $5 AND o.tenant_id = $1 AND o.decided_at >= $2 AND o.decided_at < $3 AND `+sales.AcceptedSQL+`
		) s WHERE item IS NOT NULL GROUP BY lower(item) ORDER BY 4 DESC, 3 DESC, 1 LIMIT 6`, tenant, from, to, f.counter, f.orders)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (soldLine, error) {
		var x soldLine
		return x, r.Scan(&x.Item, &x.Unit, &x.N, &x.Kobo)
	})
}

// waSoldWhat answers "what did I sell today?" and "what sold the most this
// week?".
func (s *Server) waSoldWhat(ctx context.Context, c *chat, best bool, period string) error {
	period = periodOr(period, map[bool]string{true: "this week", false: "today"}[best])
	from, to := spendingSpan(period, time.Now())
	f := s.salesFor(c.p)
	var list []soldLine
	var total int64
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		if list, err = soldWhat(ctx, tx, c.tenant.ID, from, to, f); err != nil {
			return err
		}
		days := int(to.Sub(from).Hours()/24 + 0.5)
		bars, err := salesDays(ctx, tx, c.tenant.ID, to.AddDate(0, 0, -1), days, f)
		for _, b := range bars {
			total += b.Kobo
		}
		return err
	}); err != nil {
		return err
	}
	title := c.t("wa.everyday.sales_"+strings.ReplaceAll(period, " ", "_"), "amount", invoicing.Naira(total))
	if len(list) == 0 {
		return c.say(ctx, s, title+"\n"+c.t("wa.everyday.sold_none"))
	}
	lines := []string{title}
	if best {
		lines = []string{c.t("wa.everyday.best", "when", whenWords(c, period), "item", whatsapp.SafeText(list[0].Item))}
	}
	for i, x := range list {
		if i == 5 {
			break
		}
		lines = append(lines, fmt.Sprintf("%d. %s: %s, %s", i+1, whatsapp.SafeText(x.Item), whatsapp.SafeText((stock.Item{Unit: x.Unit}).Quantity(x.N)), invoicing.Naira(x.Kobo)))
	}
	if best {
		lines = append(lines, title)
	}
	return c.say(ctx, s, strings.Join(lines, "\n"))
}

// soldByOne is what one person recorded sold at the counter.
type soldByOne struct {
	Name    string
	N, Kobo int64
}

// waWhoSold answers "who sold the most?" and, with a name, "what did Tunde
// sell today?": the sales each person recorded at the counter. A sale put
// in by an app or an automation is no one's.
func (s *Server) waWhoSold(ctx context.Context, c *chat, name, period string) error {
	period = periodOr(period, "today")
	from, to := spendingSpan(period, time.Now())
	var list []soldByOne
	known := name == ""
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		if !known {
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM memberships m JOIN users u ON u.id = m.user_id
				WHERE m.tenant_id = $1 AND (lower(u.name) = lower($2) OR lower(split_part(u.name, ' ', 1)) = lower($2)))`, c.tenant.ID, name).Scan(&known); err != nil || !known {
				return err
			}
		}
		rows, err := tx.Query(ctx, `SELECT COALESCE(NULLIF(u.name, ''), split_part(u.email, '@', 1)), count(*), sum(x.amount_kobo)::bigint
			FROM stock_sales x JOIN users u ON u.id::text = x.actor
			WHERE x.tenant_id = $1 AND x.sold_at >= $2 AND x.sold_at < $3 AND x.undone_at IS NULL
			  AND ($4 = '' OR lower(u.name) = lower($4) OR lower(split_part(u.name, ' ', 1)) = lower($4))
			GROUP BY u.id, 1 ORDER BY 3 DESC, 1 LIMIT 10`, c.tenant.ID, from, to, name)
		if err != nil {
			return err
		}
		list, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (soldByOne, error) {
			var x soldByOne
			return x, r.Scan(&x.Name, &x.N, &x.Kobo)
		})
		return err
	}); err != nil {
		return err
	}
	when := whenWords(c, period)
	switch {
	case !known:
		return c.say(ctx, s, c.t("wa.everyday.sold_no_member", "name", whatsapp.SafeText(voiceTitle(name))))
	case len(list) == 0 && name != "":
		return c.say(ctx, s, c.t("wa.everyday.sold_by_none", "when", when, "name", whatsapp.SafeText(voiceTitle(name))))
	case len(list) == 0:
		return c.say(ctx, s, c.t("wa.everyday.who_sold_none", "when", when))
	}
	lines := []string{c.t("wa.everyday.who_sold", "when", when)}
	for i, x := range list {
		lines = append(lines, fmt.Sprintf("%d. %s: %s (%d)", i+1, whatsapp.SafeText(x.Name), invoicing.Naira(x.Kobo), x.N))
	}
	return c.say(ctx, s, strings.Join(lines, "\n"))
}

// movedHow is how money of a movement moved.
func movedHow(m moneyreport.Movement) string {
	switch {
	case m.Kind == "cash" || m.Channel == "cash":
		return "cash"
	case m.Kind == "pos_sale":
		return "pos"
	}
	return "transfer"
}

// movedIn is a period's settled naira money, each way it moved.
func (s *Server) movedIn(ctx context.Context, c *chat, f moneyreport.Filter, period string, each func(moneyreport.Movement)) error {
	from, to := spendingSpan(period, time.Now())
	f.From, f.To = &from, &to
	return chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var after *moneyreport.Cursor
		for range 25 { // 5,000 movements: more than a business's month
			list, next, err := moneyreport.Movements(ctx, tx, c.tenant.ID, f, after, 200)
			if err != nil {
				return err
			}
			for _, m := range list {
				if m.Status == "settled" && m.Currency == "" && m.AmountKobo != nil {
					each(m)
				}
			}
			if next == nil {
				return nil
			}
			after = next
		}
		return nil
	})
}

// waMoneyIn answers "how much came in today?", by transfer when asked so.
func (s *Server) waMoneyIn(ctx context.Context, c *chat, period, how string) error {
	period = periodOr(period, "today")
	by := map[string]int64{}
	var total int64
	if err := s.movedIn(ctx, c, moneyreport.Filter{Direction: "in"}, period, func(m moneyreport.Movement) {
		in := m.CameInKobo()
		by[movedHow(m)] += in
		total += in
	}); err != nil {
		return err
	}
	// Sold for a transfer or on POS, its money not seen yet: not in the
	// figure, and said, or it reads as less than was sold.
	var unseen int64
	from, to := spendingSpan(period, time.Now())
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT COALESCE(sum(amount_kobo), 0)::bigint FROM stock_sales WHERE tenant_id = $1 AND sold_at >= $2 AND sold_at < $3
			AND undone_at IS NULL AND status = 'waiting' AND ($4 = '' OR paid_how = $4)`, c.tenant.ID, from, to, how).Scan(&unseen)
	}); err != nil {
		return err
	}
	when := whenWords(c, period)
	var words string
	if how != "" {
		words = c.t("wa.everyday.in_"+how, "when", when, "amount", invoicing.Naira(by[how]))
	} else {
		words = c.t("wa.everyday.in", "when", when, "amount", invoicing.Naira(total))
		if total > 0 {
			words += "\n" + c.t("wa.everyday.in_each", "cash", invoicing.Naira(by["cash"]), "transfer", invoicing.Naira(by["transfer"]), "pos", invoicing.Naira(by["pos"]))
		}
	}
	if unseen > 0 {
		words += "\n" + c.t("wa.everyday.in_unseen", "amount", invoicing.Naira(unseen))
	}
	return c.say(ctx, s, words)
}

// waWhoPaid answers "who paid me today?": each payment in, the newest
// first.
func (s *Server) waWhoPaid(ctx context.Context, c *chat, period string) error {
	period = periodOr(period, "today")
	var lines []string
	var total int64
	n := 0
	if err := s.movedIn(ctx, c, moneyreport.Filter{Direction: "in"}, period, func(m moneyreport.Movement) {
		in := m.CameInKobo()
		if in <= 0 {
			return // sales paid out, or cash handed out: nobody paid
		}
		n++
		total += in
		if len(lines) == 8 {
			return
		}
		what := m.Description
		if what == "" {
			what = m.Towards
		}
		if what == "" {
			what = c.t("wa.everyday.no_name")
		}
		lines = append(lines, "• "+invoicing.Naira(in)+": "+whatsapp.SafeText(what))
	}); err != nil {
		return err
	}
	when := whenWords(c, period)
	if n == 0 {
		return c.say(ctx, s, c.t("wa.everyday.paid_none", "when", when))
	}
	out := c.t("wa.everyday.paid", "when", when, "amount", invoicing.Naira(total), "count", strconv.Itoa(n)) + "\n" + strings.Join(lines, "\n")
	if n > len(lines) {
		out += "\n" + c.t("wa.debt.who_more", "count", strconv.Itoa(n-len(lines)))
	}
	return c.say(ctx, s, out)
}

// waSpentOn answers "what have we used on fuel this week?".
func (s *Server) waSpentOn(ctx context.Context, c *chat, what, period string) error {
	period = periodOr(period, "this month")
	var total int64
	n := 0
	if err := s.movedIn(ctx, c, moneyreport.Filter{Direction: "out", Search: what}, period, func(m moneyreport.Movement) {
		n++
		total += *m.AmountKobo
	}); err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.everyday.spent_on", "when", whenWords(c, period), "what", whatsapp.SafeText(what), "amount", invoicing.Naira(total), "count", strconv.Itoa(n)))
}

// waTill answers how much should be in the till: today's cash in less cash
// out. What it held this morning is not known, and is said so.
func (s *Server) waTill(ctx context.Context, c *chat) error {
	var in, out, spent int64
	if err := s.movedIn(ctx, c, moneyreport.Filter{}, "today", func(m moneyreport.Movement) {
		switch {
		case m.Direction == "in" && movedHow(m) == "cash":
			in += *m.AmountKobo
		case m.Direction == "out" && m.Kind == "cash":
			out += *m.AmountKobo
		case m.Direction == "out" && m.Kind == "expense":
			spent += *m.AmountKobo
		}
	}); err != nil {
		return err
	}
	words := c.t("wa.everyday.till", "in", invoicing.Naira(in), "out", invoicing.Naira(out), "left", nairaSigned(in-out))
	if spent > 0 {
		words += "\n" + c.t("wa.everyday.till_spent", "amount", invoicing.Naira(spent))
	}
	return c.say(ctx, s, words)
}

func nairaSigned(kobo int64) string {
	if kobo < 0 {
		return "-" + invoicing.Naira(-kobo)
	}
	return invoicing.Naira(kobo)
}

// chatRemindAll is everyone who owes, to be reminded once Yes is said.
type chatRemindAll struct {
	Who   []owingNow `json:"who"`
	Nonce string     `json:"nonce"`
}

// remindAllMax is how many one command reminds.
const remindAllMax = 50

// waRemindAll shows who would be reminded, of how much, and asks Yes;
// those with no phone or email are named, and not reminded.
func (s *Server) waRemindAll(ctx context.Context, c *chat) error {
	if !c.p.Can(PermInvoiceManage) {
		return c.say(ctx, s, c.t("wa.debt.denied", "org", c.tenant.Name))
	}
	list, err := s.whoOwesNow(ctx, c, remindAllMax)
	if err != nil {
		return err
	}
	var who []owingNow
	var none []string
	var total int64
	for _, o := range list {
		reach := false
		if err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
			open, err := s.Invoices.OpenInvoicesOf(ctx, tx, c.tenant.ID, o.ID)
			if n := len(open); n > 0 {
				reach = open[n-1].Customer.Phone != "" || open[n-1].Customer.Email != ""
			}
			return err
		}); err != nil {
			return err
		}
		if !reach {
			none = append(none, whatsapp.SafeText(o.Name))
			continue
		}
		who = append(who, o)
		total += o.Kobo
	}
	if len(who) == 0 {
		if len(none) > 0 {
			return c.say(ctx, s, c.t("wa.everyday.remind_no_phone", "names", strings.Join(none, ", ")))
		}
		return c.say(ctx, s, c.t("wa.debt.nobody"))
	}
	lines := []string{c.t("wa.everyday.remind_all", "count", strconv.Itoa(len(who)), "amount", invoicing.Naira(total))}
	for i, o := range who {
		if i == 10 {
			lines = append(lines, c.t("wa.debt.who_more", "count", strconv.Itoa(len(who)-i)))
			break
		}
		lines = append(lines, "• "+whatsapp.SafeText(o.Name)+": "+invoicing.Naira(o.Kobo))
	}
	if len(none) > 0 {
		lines = append(lines, c.t("wa.everyday.remind_no_phone", "names", strings.Join(none, ", ")))
	}
	if err := s.saveSession(ctx, c, stateConfirming, chatData{RemindAll: &chatRemindAll{Who: who, Nonce: uuid.NewString()}, Nonce: uuid.NewString()}, waPendingTTL); err != nil {
		return err
	}
	return c.say(ctx, s, strings.Join(lines, "\n"), confirmButtons(c)...)
}

// waRemindAllReply takes Yes or No. Each is reminded in a transaction of
// their own, once for the read-back: one refused stops no other.
func (s *Server) waRemindAllReply(ctx context.Context, c *chat, cmd string) error {
	d := c.data.RemindAll
	switch cmd {
	case "yes", "y", "confirm":
	case "no", "n":
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.cancelled"))
	default:
		return c.say(ctx, s, c.t("wa.invoice.confirm_reminder"), confirmButtons(c)...)
	}
	if !c.p.Can(PermInvoiceManage) {
		return c.say(ctx, s, c.t("wa.debt.denied", "org", c.tenant.Name))
	}
	sent := 0
	var not []string
	for _, o := range d.Who {
		queued := false
		err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
			out, err := s.Invoices.SendBalance(ctx, tx, c.tenant.ID, o.ID, c.p.Actor(), "chat:"+d.Nonce+":"+o.ID)
			queued = len(out.Queued) > 0
			return err
		})
		switch {
		case err == nil && queued:
			sent++
		case err == nil, errors.Is(err, invoicing.ErrInvalid), errors.Is(err, invoicing.ErrState):
			// Paid meanwhile, or no way to reach them: named, not reminded.
			not = append(not, whatsapp.SafeText(o.Name))
		default:
			return err
		}
	}
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	c.notSent = sent == 0
	words := c.t("wa.everyday.reminded", "count", strconv.Itoa(sent))
	if len(not) > 0 {
		words += "\n" + c.t("wa.everyday.reminded_not", "names", strings.Join(not, ", "))
	}
	return c.say(ctx, s, words)
}

// waPaidAll records that someone paid all they owe, or half of it.
func (s *Server) waPaidAll(ctx context.Context, c *chat, name string, all bool, how string) error {
	found, best, err := s.waFindDebtor(ctx, c, debtWho(name))
	if err != nil {
		return err
	}
	if !takeOne(found, best, true) {
		return s.waStatement(ctx, c, name)
	}
	var due int64
	if err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
		var err error
		due, _, err = owedBy(ctx, tx, c.tenant.ID, found[0].CustomerID)
		return err
	}); err != nil {
		return err
	}
	if due <= 0 {
		return c.say(ctx, s, c.t("wa.debt.owes_nothing", "name", whatsapp.SafeText(found[0].Name)))
	}
	if !all {
		due /= 2
	}
	return s.waCustomerPaid(ctx, c, found[0].Name, due, how)
}

// waMine reads what is bought for the one speaking, or paid with no amount
// said: airtime and data to their own phone; a meter or a TV card asked
// for; how much. False when it is none of them.
func (s *Server) waMine(ctx context.Context, c *chat, text string) (bool, error) {
	if c.p.UserID == uuid.Nil || strings.ContainsAny(text, "@") {
		return false, nil
	}
	t := strings.TrimRight(everydayTidy(text), "?")
	if m := someoneOwesCmd.FindStringSubmatch(t); m != nil {
		return true, s.askMore(ctx, c, voiceQuestion{ask: "words", text: c.t("wa.everyday.who_owes", "amount", "₦"+m[1])}, "Bisi owes "+m[1])
	}
	if m := invoiceNoOne.FindStringSubmatch(t); m != nil {
		return true, s.askMore(ctx, c, voiceQuestion{ask: "words", text: c.t("wa.everyday.who_for", "amount", "₦"+m[1])}, "invoice Bisi "+m[1])
	}
	kind := mineSaid(t)
	if kind == "" || !c.p.Can(PermMoneyPay) {
		return false, nil // the chat says what it needs
	}
	what, much := "", ""
	if sums := evSums(t, nil); len(sums) == 1 {
		much = invoicing.Naira(sums[0].kobo) + " "
	}
	switch kind {
	case "airtime":
		phone := ""
		if !airtimeForOther(t) {
			// Never the speaker's own phone for someone else's airtime.
			phone, _ = s.phoneOf(ctx, c.p.UserID).(string)
		}
		if phone == "" {
			if what = strings.ToUpper(mineSize.FindString(t)); what != "" {
				what += " data"
			} else if what = much + "airtime"; mineData.MatchString(t) {
				what = much + "data"
			}
			return true, s.askMore(ctx, c, voiceQuestion{ask: "words", text: c.t("wa.everyday.which_phone", "what", what)}, "buy 1,000 airtime to 08031234567")
		}
		say := t
		if !airtimeWords.MatchString(say) {
			say = "recharge " + say
		}
		say = "buy " + mineAirtimeLead.ReplaceAllString(say, "") + " to " + phone
		return s.waAirtimeCommand(ctx, c, say)
	case "light", "tv":
		if kind == "tv" {
			tv := "TV"
			if m := billTVName.FindString(t); m != "" {
				tv = m
			}
			return true, s.askMore(ctx, c, voiceQuestion{ask: "words", text: c.t("wa.everyday.which_card", "tv", tv)}, "renew dstv 7012345678")
		}
		return true, s.askMore(ctx, c, voiceQuestion{ask: "words", text: c.t("wa.everyday.which_meter", "what", much+c.t("wa.everyday.light"))}, "buy light 5,000 for meter 45012345678")
	case "pay":
		who := payNoSum.FindStringSubmatch(t)[1]
		return true, s.askMore(ctx, c, voiceQuestion{ask: "amount", text: c.t("wa.everyday.pay_how_much", "name", whatsapp.SafeText(who))}, "pay "+whatsapp.SafeText(who)+" 5,000")
	}
	return false, nil
}

// askMore asks for what a command lacks. Said by voice, the answer is put
// with what was said; typed, the whole is typed again, as the example.
func (s *Server) askMore(ctx context.Context, c *chat, q voiceQuestion, example string) error {
	if voiceAsk(c, q) {
		return c.say(ctx, s, q.text)
	}
	return c.say(ctx, s, q.text+" "+c.t("wa.everyday.say_like", "example", example))
}

var (
	someoneOwesCmd = regexp.MustCompile(`(?i)^someone owes ([\d,]+)$`)
	invoiceNoOne   = regexp.MustCompile(`(?i)^invoice for ([\d,]+)$`)
	mineSize       = regexp.MustCompile(`(?i)\b\d+(?:\.\d+)?\s?[gm]b\b`)
	mineData       = regexp.MustCompile(`(?i)\bdata\b`)
)

var mineAirtimeLead = regexp.MustCompile(`(?i)^(?:recharge\s+)?(?:buy|get|send|give|put|i\s+need|i\s+want|sub|load|recharge|top\s*-?up|credit)\s+(?:me\s+|my\s+)?`)

// mineSaid is what words buy or pay with who it is for, or how much, left
// out: airtime, light, tv or pay; "" for none.
func mineSaid(t string) string {
	t = strings.TrimRight(strings.TrimSpace(t), "?!.")
	if _, ok := readAirtime(t); ok || everydayAsks(t) && !strings.HasPrefix(strings.ToLower(t), "give ") {
		return ""
	}
	if _, ok := readBillWords(t); ok {
		return ""
	}
	switch {
	case evNotYet.MatchString(t) && !mineAirtime.MatchString(t), evStop.MatchString(t), billLongDigits.MatchString(t):
		return ""
	case billTVWords.MatchString(t) && mineBill.MatchString(t):
		return "tv"
	case (billLightWords.MatchString(t) || evLight.MatchString(t)) && mineBill.MatchString(t):
		return "light"
	case mineAirtime.MatchString(t) && evToSomeone.FindString(t) == "" && (airtimeWords.MatchString(t) || evOwnPhone.MatchString(t)), airtimeForOther(t):
		return "airtime"
	}
	if m := payNoSum.FindStringSubmatch(t); m != nil && !payNotNames[strings.ToLower(strings.TrimPrefix(m[1], "my "))] && !evMoneyThings.MatchString(m[1]) {
		return "pay"
	}
	return ""
}

var (
	// airtimeOtherAt is who airtime is bought for, after it ("buy 1,000 MTN
	// airtime for Mum") or before how much ("buy Mum 1,000 airtime").
	airtimeOtherAt  = regexp.MustCompile(`(?i)\b(?:airtime|data|recharge\s+card)(?:\s+(?:of\s+)?₦?\d[\d,.]*\s?k?(?:\s+naira)?)?\s+(?:to|for)\s+(.+)$`)
	airtimeOtherOne = regexp.MustCompile(`(?i)^(?:buy|get|send|give|load)\s+((?:my\s+)?\p{L}[\p{L}'’-]*)\s+₦?\d[\d,.]*\s?(?:k|gb|mb)?\b.*\b(?:airtime|data|recharge\s+card)\b`)
	// airtimeNoOne are the words there that are no one else.
	airtimeNoOne = regexp.MustCompile(`(?i)[\d,.₦]+\s?(?:k|gb|mb)?|\b(?:my|me|myself|our|us|the|this|that|own|phone|line|number|sim|please|abeg|now|today|naira|worth|of|some|for|to|airtime|data|mtn|airtel|glo|9mobile|etisalat|a|an|one|two|three|days?|weeks?|months?|hours?)\b`)
)

// airtimeForOther reports whether the words buy airtime or data for
// someone else and give no number: it is asked for, never guessed.
func airtimeForOther(t string) bool {
	t = strings.TrimSpace(airtimePlease.ReplaceAllString(strings.TrimRight(strings.TrimSpace(t), "?!."), ""))
	if !mineAirtime.MatchString(t) || !strings.ContainsAny(t, "0123456789") && !strings.Contains(strings.ToLower(t), "airtime") {
		return false
	}
	m := airtimeOtherAt.FindStringSubmatch(t)
	if m == nil {
		m = airtimeOtherOne.FindStringSubmatch(t)
	}
	return m != nil && strings.ContainsFunc(airtimeNoOne.ReplaceAllString(m[1], " "), unicode.IsLetter)
}

var (
	evLight    = regexp.MustCompile(`(?i)\blight\b|\bmeter\b|\bunits?\b`)
	evOwnPhone = regexp.MustCompile(`(?i)\b(?:my|this)\s+(?:mtn|airtel|glo|9mobile|etisalat)?\s*(?:phone|line|number|sim)\b`)
	// evToSomeone is a purchase for someone else, with no number said.
	evToSomeone = regexp.MustCompile(`(?i)\b(?:to|for)\s+(?:him|her|them|[\p{L}]+(?:'s)?\s*(?:phone|line|number)?\s*$)`)
	// evMoneyThings are things paid, not people: what to pay is another
	// command's, or not known.
	evMoneyThings = regexp.MustCompile(`(?i)\b(?:salar(?:y|ies)|wages|payroll|bills?|rent|tax(?:es)?|levy|dues|fees?|staff|workers|everybody|everyone|suppliers?|invoices?|debts?|loan|bank|school|light|water|list|these|them|him|her|it|payees?|for)\b`)
)

// waProfit answers "how much profit did I make this month?": the Money
// page's own figure (moneyreport.Profit), and what it is made of.
func (s *Server) waProfit(ctx context.Context, c *chat, period string) error {
	period = periodOr(period, "this month")
	from, to := spendingSpan(period, time.Now())
	var sp moneyreport.Spending
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		sp, err = moneyreport.SpendingOf(ctx, tx, c.tenant.ID, from, to)
		return err
	}); err != nil {
		return err
	}
	p, when := sp.Profit, whenWords(c, period)
	if p.InKobo == 0 && p.FeesKobo == 0 && p.CostsKobo == 0 {
		return c.say(ctx, s, c.t("wa.money.profit_none", "when", when))
	}
	id, made := "wa.money.profit", p.ProfitKobo
	if made < 0 {
		id, made = "wa.money.loss", -made
	}
	return c.say(ctx, s, c.t(id, "when", when, "amount", invoicing.Naira(made), "in", invoicing.Naira(p.InKobo), "costs", invoicing.Naira(p.CostsKobo), "fees", invoicing.Naira(p.FeesKobo)))
}
