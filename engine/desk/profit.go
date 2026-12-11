package desk

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// What the desk made (docs/spec/ecommerce.md §10, §11): for a period, the
// orders that came, were confirmed and were delivered, and for those
// delivered what the buyer paid less the goods at cost, the delivery fee,
// what was spent on adverts and the sales people's commission; in total
// and by product, sales person, state, agent and source.

// Figures is one row of the page: the counts that explain the money, then
// the money.
type Figures struct {
	// Orders came to the desk in the period, Confirmed were answered
	// Confirmed in it, Delivered were delivered in it. Units is how many of
	// a product the delivered orders took (a product's row only).
	Orders    int   `json:"orders"`
	Confirmed int   `json:"confirmed"`
	Delivered int   `json:"delivered"`
	Units     int64 `json:"units,omitempty"`
	// Of the orders delivered in the period. Sales is what the buyer paid:
	// nothing for an order delivered and not paid.
	SalesKobo      int64 `json:"sales_kobo"`
	GoodsKobo      int64 `json:"goods_kobo"`
	DeliveryKobo   int64 `json:"delivery_kobo"`
	AdvertsKobo    int64 `json:"adverts_kobo"`
	CommissionKobo int64 `json:"commission_kobo"`
	MadeKobo       int64 `json:"made_kobo"`
}

func (f *Figures) made() {
	f.MadeKobo = f.SalesKobo - f.GoodsKobo - f.DeliveryKobo - f.AdvertsKobo - f.CommissionKobo
}

// Row is the figures of one product, person, state, agent or source. Key
// is its id or word ("" for orders with none); Name is filled by the
// caller where the desk does not know it (a person, a rider).
type Row struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Figures
}

// Profit is the page.
type Profit struct {
	From     time.Time `json:"from"`
	To       time.Time `json:"to"`
	Total    Figures   `json:"total"`
	Products []Row     `json:"products"`
	People   []Row     `json:"people"`
	States   []Row     `json:"states"`
	Agents   []Row     `json:"agents"`
	Sources  []Row     `json:"sources"`
	// NoCost is how many delivered orders took goods whose cost price
	// stock did not know: their goods count as nothing, so Made is high.
	NoCost int `json:"no_cost"`
}

// Rule is what a sales person earns for an order delivered and paid.
// User nil is everyone without a rule of their own. Value is kobo for
// "amount", hundredths of a percent of what the buyer paid for "percent".
type Rule struct {
	User  *uuid.UUID `json:"user_id"`
	Kind  string     `json:"kind"`
	Value int64      `json:"value"`
}

const (
	RuleAmount  = "amount"
	RulePercent = "percent"
)

// earns is r's commission on an order the buyer paid sales for.
func (r Rule) earns(sales int64) int64 {
	if sales <= 0 {
		return 0
	}
	if r.Kind == RulePercent {
		return sales * r.Value / 10000
	}
	return r.Value
}

// CommissionTx are the business's commission rules, everyone's first.
func CommissionTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Rule, error) {
	rows, err := tx.Query(ctx, `SELECT user_id, kind, value FROM desk_commission WHERE tenant_id = $1 ORDER BY user_id NULLS FIRST`, tenant)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Rule, error) {
		var x Rule
		return x, r.Scan(&x.User, &x.Kind, &x.Value)
	})
}

// SetCommissionTx replaces the business's rules with these: at most one
// for everyone and one for each person.
func SetCommissionTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, rules []Rule, by string) error {
	seen := map[uuid.UUID]bool{}
	for _, r := range rules {
		id := uuid.Nil
		if r.User != nil {
			id = *r.User
		}
		switch {
		case seen[id]:
			return fmt.Errorf("%w: two rules for one person", ErrInvalid)
		case r.Kind != RuleAmount && r.Kind != RulePercent:
			return fmt.Errorf("%w: a rule is an amount or a percent", ErrInvalid)
		case r.Value < 0 || r.Kind == RulePercent && r.Value > 10000 || r.Kind == RuleAmount && r.Value > 100000000:
			return fmt.Errorf("%w: that is not an amount a rule can pay", ErrInvalid)
		}
		seen[id] = true
	}
	if len(rules) > 200 {
		return fmt.Errorf("%w: too many rules", ErrInvalid)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM desk_commission WHERE tenant_id = $1`, tenant); err != nil {
		return err
	}
	for _, r := range rules {
		if _, err := tx.Exec(ctx, `INSERT INTO desk_commission (tenant_id, user_id, kind, value, set_by) VALUES ($1, $2, $3, $4, $5)`,
			tenant, r.User, r.Kind, r.Value, by); err != nil {
			var pg *pgconn.PgError
			if errors.As(err, &pg) && pg.Code == "23503" {
				return fmt.Errorf("%w: no such person", ErrInvalid)
			}
			return err
		}
	}
	return nil
}

// Source is a word a business's own links carry, with its name.
type Source struct {
	Word     string    `json:"word"`
	Name     string    `json:"name"`
	Marketer bool      `json:"marketer"`
	At       time.Time `json:"created_at"`
}

// Spend is what the business says it spent on a source: on a day, or
// (WholeMonth) over the month Day begins.
type Spend struct {
	ID         uuid.UUID `json:"id"`
	Word       string    `json:"word"`
	Day        string    `json:"day"`
	WholeMonth bool      `json:"whole_month"`
	AmountKobo int64     `json:"amount_kobo"`
	By         string    `json:"entered_by"`
}

var sourceWord = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,39}$`)

// SourceWord is a name as the word a link carries: "Facebook Dec" is
// "facebook-dec". "" when nothing of it can be one.
func SourceWord(name string) string {
	var b strings.Builder
	for _, c := range strings.ToLower(strings.TrimSpace(name)) {
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9', c == '_':
			b.WriteRune(c)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "-"):
			b.WriteByte('-')
		}
	}
	w := strings.Trim(b.String(), "-")
	if len(w) > 40 {
		w = strings.Trim(w[:40], "-")
	}
	if !sourceWord.MatchString(w) {
		return ""
	}
	return w
}

// SourcesTx are the business's sources by name, and what it entered as
// spent on them since a day.
func SourcesTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, since time.Time) ([]Source, []Spend, error) {
	rows, err := tx.Query(ctx, `SELECT word, name, marketer, created_at FROM desk_sources WHERE tenant_id = $1 ORDER BY lower(name), word`, tenant)
	if err != nil {
		return nil, nil, err
	}
	sources, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Source, error) {
		var s Source
		return s, r.Scan(&s.Word, &s.Name, &s.Marketer, &s.At)
	})
	if err != nil {
		return nil, nil, err
	}
	rows, err = tx.Query(ctx, `SELECT id, word, to_char(day, 'YYYY-MM-DD'), whole_month, amount_kobo, entered_by FROM desk_source_spend
		WHERE tenant_id = $1 AND day >= $2::date ORDER BY day DESC, word LIMIT 500`, tenant, since.Format("2006-01-02"))
	if err != nil {
		return nil, nil, err
	}
	spend, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Spend, error) {
		var s Spend
		return s, r.Scan(&s.ID, &s.Word, &s.Day, &s.WholeMonth, &s.AmountKobo, &s.By)
	})
	return sources, spend, err
}

// SetSourceTx names a source, making it when it is new. The word is made
// from the name when none is given.
func SetSourceTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, word, name string, marketer bool, by string) (Source, error) {
	name = strings.TrimSpace(name)
	if word == "" {
		word = SourceWord(name)
	}
	if !sourceWord.MatchString(word) {
		return Source{}, fmt.Errorf("%w: a source's word is small letters, numbers and dashes, up to 40", ErrInvalid)
	}
	if name == "" || len(name) > 80 {
		return Source{}, fmt.Errorf("%w: a source needs a name of up to 80 letters", ErrInvalid)
	}
	var n int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM desk_sources WHERE tenant_id = $1 AND word <> $2`, tenant, word).Scan(&n); err != nil {
		return Source{}, err
	}
	if n >= 200 {
		return Source{}, fmt.Errorf("%w: a business keeps up to 200 sources", ErrInvalid)
	}
	s := Source{Word: word}
	err := tx.QueryRow(ctx, `INSERT INTO desk_sources (tenant_id, word, name, marketer, created_by) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (tenant_id, word) DO UPDATE SET name = EXCLUDED.name, marketer = EXCLUDED.marketer
		RETURNING name, marketer, created_at`, tenant, word, name, marketer, by).Scan(&s.Name, &s.Marketer, &s.At)
	return s, err
}

// RemoveSourceTx forgets a source's name and what was entered as spent on
// it. Orders keep the word they came with.
func RemoveSourceTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, word string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM desk_source_spend WHERE tenant_id = $1 AND word = $2`, tenant, word); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `DELETE FROM desk_sources WHERE tenant_id = $1 AND word = $2`, tenant, word)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNoOrder
	}
	return err
}

// SpendTx records what was spent on a source on a day, or over a month
// (day is then any day of it): said again, the amount is replaced.
func SpendTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, word string, day time.Time, wholeMonth bool, kobo int64, by string, now time.Time) (Spend, error) {
	if kobo <= 0 || kobo > 1000000000000 {
		return Spend{}, fmt.Errorf("%w: what was spent is an amount above nothing", ErrInvalid)
	}
	if wholeMonth {
		day = time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
	}
	if day.After(now.AddDate(0, 0, 1)) || day.Before(now.AddDate(-2, 0, 0)) {
		return Spend{}, fmt.Errorf("%w: that day is not one spending can be entered for", ErrInvalid)
	}
	var known bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM desk_sources WHERE tenant_id = $1 AND word = $2)`, tenant, word).Scan(&known); err != nil {
		return Spend{}, err
	}
	if !known {
		return Spend{}, ErrNoOrder
	}
	s := Spend{Word: word, WholeMonth: wholeMonth, AmountKobo: kobo, By: by}
	err := tx.QueryRow(ctx, `INSERT INTO desk_source_spend (tenant_id, word, day, whole_month, amount_kobo, entered_by) VALUES ($1, $2, $3::date, $4, $5, $6)
		ON CONFLICT (tenant_id, word, day, whole_month) DO UPDATE SET amount_kobo = EXCLUDED.amount_kobo, entered_by = EXCLUDED.entered_by, entered_at = now()
		RETURNING id, to_char(day, 'YYYY-MM-DD')`, tenant, word, day.Format("2006-01-02"), wholeMonth, kobo, by).Scan(&s.ID, &s.Day)
	return s, err
}

// RemoveSpendTx takes back an entry of spending.
func RemoveSpendTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) error {
	tag, err := tx.Exec(ctx, `DELETE FROM desk_source_spend WHERE tenant_id = $1 AND id = $2`, tenant, id)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNoOrder
	}
	return err
}

// spentTx is what was spent on each source from a time to another, by the
// days of loc: a day's spending whole when the day is in the period, a
// month's by the share of its days that are.
func spentTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, to time.Time, loc *time.Location) (map[string]int64, error) {
	first, last := dayOf(from, loc), dayOf(to.Add(-time.Nanosecond), loc)
	rows, err := tx.Query(ctx, `SELECT word, to_char(day, 'YYYY-MM-DD'), whole_month, amount_kobo FROM desk_source_spend
		WHERE tenant_id = $1 AND day <= $3::date AND day >= ($2::date - interval '31 days')`, tenant, first.Format("2006-01-02"), last.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var word, d string
		var month bool
		var kobo int64
		if err := rows.Scan(&word, &d, &month, &kobo); err != nil {
			return nil, err
		}
		day, err := time.Parse("2006-01-02", d)
		if err != nil {
			return nil, err
		}
		if !month {
			if !day.Before(first) && !day.After(last) {
				out[word] += kobo
			}
			continue
		}
		out[word] += monthShare(day, first, last, kobo)
	}
	return out, rows.Err()
}

// monthShare is the part of a month's spending that falls on the days
// first to last: the amount by the share of the month's days among them.
// month is the month's first day.
func monthShare(month, first, last time.Time, kobo int64) int64 {
	end := month.AddDate(0, 1, -1)
	a, b := month, end
	if a.Before(first) {
		a = first
	}
	if b.After(last) {
		b = last
	}
	if b.Before(a) {
		return 0
	}
	in, of := int64(b.Sub(a).Hours()/24)+1, int64(end.Sub(month).Hours()/24)+1
	return kobo * in / of
}

// dayOf is t's day in loc, as a date at midnight UTC.
func dayOf(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// profitMax is the most orders one page reads: a business past it is told
// to choose a shorter period.
const profitMax = 20000

type profitLine struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Quantity int64  `json:"quantity"`
	LineKobo int64  `json:"line_kobo"`
}

// ProfitTx is what the desk made from a time to another. loc is the
// business's time zone, for the days spending was entered for.
func ProfitTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, to time.Time, loc *time.Location) (Profit, error) {
	out := Profit{From: from, To: to, Products: []Row{}, People: []Row{}, States: []Row{}, Agents: []Row{}, Sources: []Row{}}
	rules, err := CommissionTx(ctx, tx, tenant)
	if err != nil {
		return out, err
	}
	var forAll *Rule
	own := map[uuid.UUID]Rule{}
	for i, r := range rules {
		if r.User == nil {
			forAll = &rules[i]
		} else {
			own[*r.User] = r
		}
	}
	commission := func(user *uuid.UUID, sales int64) int64 {
		if user == nil {
			return 0
		}
		if r, ok := own[*user]; ok {
			return r.earns(sales)
		}
		if forAll != nil {
			return forAll.earns(sales)
		}
		return 0
	}

	type order struct {
		id                  uuid.UUID
		holder, answeredBy  *uuid.UUID
		state, zone, source string
		created             time.Time
		answered, delivered *time.Time
		total, fee          int64
		paid                bool
		rider               *uuid.UUID
		basket              []byte
	}
	rows, err := tx.Query(ctx, `SELECT d.order_id, d.holder, d.answered_by, d.state, COALESCE(o.zone, ''), COALESCE(o.source, ''), d.created_at, d.answered_at,
			dl.delivered_at, o.total_kobo, COALESCE(dl.fee_kobo, 0), (o.paid_at IS NOT NULL OR dl.paid_how IS NOT NULL), dl.rider_id, o.basket
		FROM desk_orders d JOIN storefront_orders o ON o.id = d.order_id AND o.tenant_id = d.tenant_id
		LEFT JOIN LATERAL (SELECT x.delivered_at, x.fee_kobo, x.paid_how, x.rider_id FROM deliveries x
			WHERE x.tenant_id = d.tenant_id AND x.order_id = d.order_id AND x.status = 'delivered' ORDER BY x.delivered_at DESC LIMIT 1) dl ON true
		WHERE d.tenant_id = $1 AND ((d.created_at >= $2 AND d.created_at < $3) OR (d.answered_at >= $2 AND d.answered_at < $3)
			OR (dl.delivered_at >= $2 AND dl.delivered_at < $3))
		ORDER BY d.created_at LIMIT $4`, tenant, from, to, profitMax+1)
	if err != nil {
		return out, err
	}
	orders, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (order, error) {
		var o order
		return o, r.Scan(&o.id, &o.holder, &o.answeredBy, &o.state, &o.zone, &o.source, &o.created, &o.answered, &o.delivered, &o.total, &o.fee, &o.paid, &o.rider, &o.basket)
	})
	if err != nil {
		return out, err
	}
	if len(orders) > profitMax {
		return out, fmt.Errorf("%w: too many orders for one page, choose a shorter period", ErrInvalid)
	}
	in := func(t *time.Time) bool { return t != nil && !t.Before(from) && t.Before(to) }

	// What each delivered order's goods cost, by the order and the product
	// it was taken for: an order's stock movements are keyed on it.
	var delivered []string
	for _, o := range orders {
		if in(o.delivered) {
			delivered = append(delivered, o.id.String())
		}
	}
	type costKey struct{ order, product string }
	cost := map[costKey]int64{}
	unknown := map[string]bool{}
	if len(delivered) > 0 {
		// A movement's cost when it moved, else the item's cost price, else
		// the last cost a movement of the item kept (stock.CostSQL).
		rows, err := tx.Query(ctx, `SELECT split_part(m.key, ':', 2), split_part(m.key, ':', 3), COALESCE(sum(-m.change * COALESCE(c.kobo, 0)), 0)::bigint,
				bool_or(c.kobo IS NULL AND m.change < 0)
			FROM stock_movements m JOIN stock_items si ON si.tenant_id = m.tenant_id AND si.id = m.stock_item_id
			CROSS JOIN LATERAL (SELECT COALESCE(m.cost_kobo, si.cost_kobo, (SELECT x.cost_kobo FROM stock_movements x WHERE x.tenant_id = m.tenant_id
				AND x.stock_item_id = m.stock_item_id AND x.cost_kobo IS NOT NULL ORDER BY x.created_at DESC LIMIT 1)) AS kobo) c
			WHERE m.tenant_id = $1 AND m.reason = 'order' AND (m.key LIKE 'order:%' OR m.key LIKE 'order-back:%')
			  AND split_part(m.key, ':', 2) = ANY ($2) GROUP BY 1, 2`, tenant, delivered)
		if err != nil {
			return out, err
		}
		defer rows.Close()
		for rows.Next() {
			var k costKey
			var kobo int64
			var none bool
			if err := rows.Scan(&k.order, &k.product, &kobo, &none); err != nil {
				return out, err
			}
			if kobo > 0 {
				cost[k] = kobo
			}
			if none {
				unknown[k.order] = true
			}
		}
		if err := rows.Err(); err != nil {
			return out, err
		}
		rows.Close()
	}
	out.NoCost = len(unknown)

	dims := map[string]map[string]*Row{"product": {}, "person": {}, "state": {}, "agent": {}, "source": {}}
	row := func(dim, key, name string) *Row {
		r := dims[dim][key]
		if r == nil {
			r = &Row{Key: key, Name: name}
			dims[dim][key] = r
		}
		return r
	}
	person := func(u *uuid.UUID) string {
		if u == nil {
			return ""
		}
		return u.String()
	}
	for _, o := range orders {
		var lines []profitLine
		_ = json.Unmarshal(o.basket, &lines)
		if in(&o.created) {
			out.Total.Orders++
			row("person", person(o.holder), "").Orders++
			row("state", o.zone, o.zone).Orders++
			row("source", o.source, o.source).Orders++
			for _, id := range productsOf(lines) {
				row("product", id.ID, id.Name).Orders++
			}
		}
		if o.state == StateConfirmed && in(o.answered) {
			out.Total.Confirmed++
			row("person", person(o.answeredBy), "").Confirmed++
			row("state", o.zone, o.zone).Confirmed++
			row("source", o.source, o.source).Confirmed++
			for _, id := range productsOf(lines) {
				row("product", id.ID, id.Name).Confirmed++
			}
		}
		if !in(o.delivered) {
			continue
		}
		who := o.answeredBy
		if who == nil {
			who = o.holder
		}
		var sales, goods int64
		if o.paid {
			sales = o.total
		}
		for _, l := range productsOf(lines) {
			c := cost[costKey{o.id.String(), l.ID}]
			goods += c
			p := row("product", l.ID, l.Name)
			p.Delivered++
			p.Units += l.Quantity
			p.GoodsKobo += c
			if o.paid {
				p.SalesKobo += l.LineKobo
			}
		}
		earned := commission(who, sales)
		add := func(f *Figures) {
			f.Delivered++
			f.SalesKobo += sales
			f.GoodsKobo += goods
			f.DeliveryKobo += o.fee
			f.CommissionKobo += earned
		}
		add(&out.Total)
		add(&row("person", person(who), "").Figures)
		add(&row("state", o.zone, o.zone).Figures)
		add(&row("source", o.source, o.source).Figures)
		add(&row("agent", person(o.rider), "").Figures)
	}

	spent, err := spentTx(ctx, tx, tenant, from, to, loc)
	if err != nil {
		return out, err
	}
	for word, kobo := range spent {
		if kobo > 0 {
			row("source", word, word).AdvertsKobo += kobo
			out.Total.AdvertsKobo += kobo
		}
	}
	// A source's name, where the business gave it one.
	if len(dims["source"]) > 0 {
		names, _, err := SourcesTx(ctx, tx, tenant, to)
		if err != nil {
			return out, err
		}
		for _, s := range names {
			if r := dims["source"][s.Word]; r != nil {
				r.Name = s.Name
			}
		}
	}

	out.Total.made()
	list := func(dim string) []Row {
		rows := make([]Row, 0, len(dims[dim]))
		for _, r := range dims[dim] {
			r.made()
			rows = append(rows, *r)
		}
		sort.Slice(rows, func(i, j int) bool {
			a, b := rows[i], rows[j]
			if a.MadeKobo != b.MadeKobo {
				return a.MadeKobo > b.MadeKobo
			}
			if a.Orders != b.Orders {
				return a.Orders > b.Orders
			}
			return a.Key < b.Key
		})
		return rows
	}
	out.Products, out.People, out.States, out.Agents, out.Sources = list("product"), list("person"), list("state"), list("agent"), list("source")
	return out, nil
}

// productsOf is a basket's lines by product, a product on two lines once.
func productsOf(lines []profitLine) []profitLine {
	var out []profitLine
	at := map[string]int{}
	for _, l := range lines {
		if l.Quantity <= 0 {
			continue
		}
		// A line that names no product (an order from another tool) is
		// counted under its name.
		if l.ID == "" {
			if l.Name == "" {
				continue
			}
			l.ID = "~" + l.Name
		}
		if i, ok := at[l.ID]; ok {
			out[i].Quantity += l.Quantity
			out[i].LineKobo += l.LineKobo
			continue
		}
		at[l.ID] = len(out)
		out = append(out, l)
	}
	return out
}
