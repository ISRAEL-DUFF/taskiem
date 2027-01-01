package desk

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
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
//
// And how the desk is doing (§10.1): rates, and why orders were cancelled
// and deliveries failed. Each figure counts by one date:
//
//   - Orders: the day the order came (created).
//   - Confirmed: the day it was answered Confirmed.
//   - Delivered and all the money: the day it was delivered; Adverts by
//     the days the spending was entered for.
//   - Came (and so every rate) and both lists of reasons: the orders that
//     came in the period, as they stand now. A rate's two counts are of
//     the same orders, so it is never above 100%.
//   - The advert figures: the spending of the period against the orders
//     that came in it (per order) and against those delivered in it (per
//     delivered order, sales and made for each naira).
//
// And the desk's times and the rest of §10.2:
//
//   - First call and time to confirm: of the orders that came in the
//     period, counted in the desk's working hours (WorkingTime).
//   - A rider's delivery time: of the deliveries made in the period, from
//     the rider accepting it to delivered, by the clock.
//   - Average order: the sales of the orders delivered in the period over
//     how many were delivered.
//   - The extra and the codes: of the orders that came in the period.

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
	// Came is what became of the orders that came in the period, by now;
	// Rates are made of it. Ads are the advert figures, where something
	// was spent (nil otherwise, and for one who may not see money).
	Came  Came     `json:"came"`
	Rates Rates    `json:"rates"`
	Ads   *Adverts `json:"ads,omitempty"`
	// Times are the desk's and the riders' times, each absent with nothing
	// to measure.
	Times Times `json:"times"`
	// AverageKobo is the sales of the orders delivered over how many were
	// delivered; absent with none delivered.
	AverageKobo *int64 `json:"average_kobo,omitempty"`
	// DiscountKobo is what codes took off the orders that came in the
	// period.
	DiscountKobo int64 `json:"discount_kobo,omitempty"`
	// Extra is how the form's extra went with a product's orders; absent
	// on other rows, and where none of them took it.
	Extra *Extra `json:"extra,omitempty"`
	// Repeat is how many of the orders delivered in the period came from
	// a phone with an order delivered before (any time before); absent when
	// none delivered had a phone to tell by.
	Repeat *Repeat `json:"repeat,omitempty"`

	firstCall, confirm, deliver []time.Duration
	extra                       Extra
	repeat                      Repeat
}

// Repeat is the orders delivered from a buyer who had one delivered
// before (Buyers), of those delivered whose phone is known (Of). The phone
// is the phone index's keyed hash, never the number.
type Repeat struct {
	Buyers int     `json:"buyers"`
	Of     int     `json:"of"`
	Share  float64 `json:"share"`
}

// Times are medians: how long an order waited for its holder to open or
// answer it (FirstCall) and to be confirmed (Confirm), in the desk's
// working hours, of the orders that came in the period; and how long a
// rider took from accepting a delivery to delivering it (Delivery), by the
// clock, of the deliveries made in the period.
type Times struct {
	FirstCall *Median `json:"first_call,omitempty"`
	Confirm   *Median `json:"confirm,omitempty"`
	Delivery  *Median `json:"delivery,omitempty"`
}

// Extra is how many of the orders that came for a product took the
// form's extra with it (Took of Of), and what the extras came to on them.
type Extra struct {
	Took      int     `json:"took"`
	Of        int     `json:"of"`
	Share     float64 `json:"share"`
	AddedKobo int64   `json:"added_kobo"`
}

// Came is what became of the orders that came in the period, counted now.
// For a rider's row, the orders they took: Confirmed is those confirmed
// they took, Delivered those they delivered.
type Came struct {
	// Answered are no longer waiting on the desk: confirmed or cancelled.
	Answered  int `json:"answered"`
	Confirmed int `json:"confirmed"`
	// Delivered were confirmed and delivered.
	Delivered int `json:"delivered"`
	// SentOut were handed to a rider (taken, and not given back);
	// Refused of those were refused at the door, or closed after a
	// delivery failed.
	SentOut int `json:"sent_out"`
	Refused int `json:"refused"`
	// Failed is how many deliveries of them failed (an order may fail
	// twice).
	Failed int `json:"failed"`
}

// Rates are shares from 0 to 1, each absent when what it is a share of is
// nothing.
type Rates struct {
	// Confirmation is confirmed of the orders answered.
	Confirmation *float64 `json:"confirmation,omitempty"`
	// Delivery is delivered of the orders confirmed.
	Delivery *float64 `json:"delivery,omitempty"`
	// Success is delivered of every order that came.
	Success *float64 `json:"success,omitempty"`
	// Refusal is refused or closed of the orders sent out.
	Refusal *float64 `json:"refusal,omitempty"`
}

// Adverts are a row's figures against what was spent on adverts, in kobo.
// A figure whose count is nothing is absent.
type Adverts struct {
	// PerOrderKobo is what was spent for each order that came.
	PerOrderKobo *int64 `json:"per_order_kobo,omitempty"`
	// PerDeliveredKobo is what was spent for each order delivered.
	PerDeliveredKobo *int64 `json:"per_delivered_kobo,omitempty"`
	// SalesPerNairaKobo is the sales of the orders delivered for each
	// naira spent; MadePerNairaKobo what was made (below nothing for a
	// loss).
	SalesPerNairaKobo int64 `json:"sales_per_naira_kobo"`
	MadePerNairaKobo  int64 `json:"made_per_naira_kobo"`
}

// Share is one reason and how many it was of all the reasons given.
type Share struct {
	Reason string  `json:"reason"`
	Count  int     `json:"count"`
	Share  float64 `json:"share"`
}

// finish works out what is made of the counts and the money: what was
// made, the rates, and the advert figures.
func (f *Figures) finish() {
	f.MadeKobo = f.SalesKobo - f.GoodsKobo - f.DeliveryKobo - f.AdvertsKobo - f.CommissionKobo
	c := f.Came
	f.Rates = Rates{
		Confirmation: rate(c.Confirmed, c.Answered),
		Delivery:     rate(c.Delivered, c.Confirmed),
		Success:      rate(c.Delivered, f.Orders),
		Refusal:      rate(c.Refused, c.SentOut),
	}
	f.Ads = adverts(*f)
	f.Times = Times{FirstCall: median(f.firstCall), Confirm: median(f.confirm), Delivery: median(f.deliver)}
	f.AverageKobo = nil
	if f.Delivered > 0 {
		v := divRound(f.SalesKobo, int64(f.Delivered))
		f.AverageKobo = &v
	}
	f.Repeat = nil
	if f.repeat.Of > 0 {
		x := f.repeat
		x.Share = float64(x.Buyers) / float64(x.Of)
		f.Repeat = &x
	}
	f.Extra = nil
	if f.extra.Took > 0 && f.extra.Of > 0 {
		x := f.extra
		x.Share = float64(x.Took) / float64(x.Of)
		f.Extra = &x
	}
}

// rate is n of d, nil when d is nothing.
func rate(n, d int) *float64 {
	if d <= 0 {
		return nil
	}
	r := float64(n) / float64(d)
	return &r
}

// adverts are f's figures against its spending; nil with none spent.
func adverts(f Figures) *Adverts {
	if f.AdvertsKobo <= 0 {
		return nil
	}
	a := &Adverts{
		SalesPerNairaKobo: divRound(f.SalesKobo*100, f.AdvertsKobo),
		MadePerNairaKobo:  divRound(f.MadeKobo*100, f.AdvertsKobo),
	}
	if f.Orders > 0 {
		v := divRound(f.AdvertsKobo, int64(f.Orders))
		a.PerOrderKobo = &v
	}
	if f.Delivered > 0 {
		v := divRound(f.AdvertsKobo, int64(f.Delivered))
		a.PerDeliveredKobo = &v
	}
	return a
}

// divRound is a ÷ b to the nearest whole, a half away from nothing.
func divRound(a, b int64) int64 {
	return int64(math.Round(float64(a) / float64(b)))
}

// tally counts reasons.
type tally map[string]int

// shares are the reasons by how often each was given, the most first,
// then in the order known lists them.
func (t tally) shares(known []string) []Share {
	all := 0
	for _, n := range t {
		all += n
	}
	out := []Share{}
	for r, n := range t {
		if n > 0 {
			out = append(out, Share{Reason: r, Count: n, Share: float64(n) / float64(all)})
		}
	}
	at := func(r string) int {
		for i, k := range known {
			if k == r {
				return i
			}
		}
		return len(known)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Count != b.Count {
			return a.Count > b.Count
		}
		if at(a.Reason) != at(b.Reason) {
			return at(a.Reason) < at(b.Reason)
		}
		return a.Reason < b.Reason
	})
	return out
}

// CancelReasons are every reason an order is cancelled with: the desk's
// own after a person's.
var CancelReasons = append(append([]string{}, Reasons...), ReasonNeverReached, ReasonUnanswered, ReasonDuplicate)

// FailReasons are why a delivery could not be made, as the rider says
// (dispatch.FailReasons, which this package cannot import).
var FailReasons = []string{"unreachable", "not_home", "no_money", "refused", "another_day", "wrong_address"}

// attempt is a rider's delivery of an order: one they took and did not
// give back.
type attempt struct {
	Rider  string `json:"rider"`
	Status string `json:"status"`
	Reason string `json:"reason"`
}

// outcome is what became of an order that came in the period, by now.
type outcome struct {
	state, reason string
	// delivered: a delivery of it was made. closed: it was closed on the
	// desk after a delivery failed.
	delivered, closed bool
	tries             []attempt
}

// sentOut: a rider took it.
func (o outcome) sentOut() bool { return len(o.tries) > 0 }

// refused: refused at the door by a rider, or closed after a failed
// delivery.
func (o outcome) refused() bool {
	if !o.sentOut() {
		return false
	}
	if o.closed {
		return true
	}
	for _, a := range o.tries {
		if a.Status == "failed" && a.Reason == "refused" {
			return true
		}
	}
	return false
}

// came adds an order that came in the period to f.
func (c *Came) came(o outcome) {
	if o.state != StateNew {
		c.Answered++
	}
	if o.state == StateConfirmed {
		c.Confirmed++
		if o.delivered {
			c.Delivered++
		}
	}
	if o.sentOut() {
		c.SentOut++
	}
	if o.refused() {
		c.Refused++
	}
	for _, a := range o.tries {
		if a.Status == "failed" {
			c.Failed++
		}
	}
}

// took adds to a rider's figures an order that came in the period, which
// they took: confirmed and delivered by them, refused at the door by
// them, or closed after their delivery failed last.
func (c *Came) took(o outcome, rider string) {
	var mine []attempt
	last := ""
	for _, a := range o.tries {
		if a.Status == "failed" {
			last = a.Rider
		}
		if a.Rider == rider {
			mine = append(mine, a)
		}
	}
	if len(mine) == 0 {
		return
	}
	c.SentOut++
	delivered, refused := false, o.closed && last == rider
	for _, a := range mine {
		switch a.Status {
		case "delivered":
			delivered = true
		case "failed":
			c.Failed++
			if a.Reason == "refused" {
				refused = true
			}
		}
	}
	if refused {
		c.Refused++
	}
	if o.state == StateConfirmed {
		c.Confirmed++
		if delivered {
			c.Delivered++
		}
	}
}

// riders are the riders who took an order, each once.
func (o outcome) riders() []string {
	var out []string
	for _, a := range o.tries {
		if !slices.Contains(out, a.Rider) {
			out = append(out, a.Rider)
		}
	}
	return out
}

// Row is the figures of one product, person, state, agent or source. Key
// is its id or word ("" for orders with none); Name is filled by the
// caller where the desk does not know it (a person, a rider).
type Row struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Marketer: a source that is a person paid by what they bring.
	Marketer bool `json:"marketer,omitempty"`
	Figures
	// FailReasons are why the deliveries of a rider's or a state's orders
	// that came in the period failed.
	FailReasons []Share `json:"fail_reasons,omitempty"`
	fails       tally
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
	// Codes are the discount codes the orders that came in the period
	// used, each with what it took off them.
	Codes []Row `json:"codes"`
	// NoCost is how many delivered orders took goods whose cost price
	// stock did not know: their goods count as nothing, so Made is high.
	NoCost int `json:"no_cost"`
	// Why the orders that came in the period were cancelled, and why their
	// deliveries failed, the most given first.
	CancelReasons []Share `json:"cancel_reasons"`
	FailReasons   []Share `json:"fail_reasons"`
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
// from the name when none is given; a word made so that another name has
// already (two long names that begin alike) gets a number after it, so the
// new source never takes the other's place.
func SetSourceTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, word, name string, marketer bool, by string) (Source, error) {
	name = strings.TrimSpace(name)
	if word == "" {
		word = SourceWord(name)
		first := word
		for n := 2; word != ""; n++ {
			var had string
			err := tx.QueryRow(ctx, `SELECT name FROM desk_sources WHERE tenant_id = $1 AND word = $2`, tenant, word).Scan(&had)
			if errors.Is(err, pgx.ErrNoRows) || err == nil && strings.EqualFold(had, name) {
				break
			}
			if err != nil {
				return Source{}, err
			}
			end := "-" + strconv.Itoa(n)
			word = strings.TrimRight(first[:min(len(first), 40-len(end))], "-") + end
		}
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
	// Extra: the form's extra (ecommerce §9.1).
	Extra bool `json:"extra"`
}

// ProfitTx is what the desk made from a time to another. loc is the
// business's time zone, for the days spending was entered for.
func ProfitTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, to time.Time, loc *time.Location) (Profit, error) {
	out := Profit{From: from, To: to, Products: []Row{}, People: []Row{}, States: []Row{}, Agents: []Row{}, Sources: []Row{}, Codes: []Row{},
		CancelReasons: []Share{}, FailReasons: []Share{}}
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
		reason, delivery    string
		tries               []byte
		created             time.Time
		answered, delivered *time.Time
		opened, accepted    *time.Time
		total, fee          int64
		paid                bool
		rider               *uuid.UUID
		basket              []byte
		code                string
		discount            int64
		// known: delivered, and its phone is in the phone index; again: that
		// phone had another order delivered before this one.
		known, again bool
	}
	// An order's tries are the deliveries riders took and did not give
	// back, the first first.
	rows, err := tx.Query(ctx, `SELECT d.order_id, d.holder, d.answered_by, d.state, COALESCE(o.zone, ''), COALESCE(o.source, ''), d.created_at, d.answered_at,
			done.at, o.total_kobo, COALESCE(dl.fee_kobo, 0), (o.paid_at IS NOT NULL OR dl.paid_how IS NOT NULL), dl.rider_id, o.basket,
			d.reason, d.delivery, tr.tries, d.opened_at, dl.accepted_at, COALESCE(o.discount_code, ''), o.discount_kobo,
			(done.at IS NOT NULL AND ph.phone_hash IS NOT NULL), COALESCE(rep.again, false)
		FROM desk_orders d JOIN storefront_orders o ON o.id = d.order_id AND o.tenant_id = d.tenant_id
		LEFT JOIN LATERAL (SELECT x.delivered_at, x.fee_kobo, x.paid_how, x.rider_id, x.accepted_at FROM deliveries x
			WHERE x.tenant_id = d.tenant_id AND x.order_id = d.order_id AND x.status = 'delivered' ORDER BY x.delivered_at DESC LIMIT 1) dl ON true
		-- An order nobody carried (the business took it itself, or the buyer
		-- came for it) reached its buyer when it was completed.
		CROSS JOIN LATERAL (SELECT COALESCE(dl.delivered_at, CASE WHEN o.status = 'completed' THEN o.completed_at END) AS at) done
		LEFT JOIN LATERAL (SELECT json_agg(json_build_object('rider', x.rider_id, 'status', x.status, 'reason', x.failed_reason) ORDER BY x.offered_at, x.id) AS tries
			FROM deliveries x WHERE x.tenant_id = d.tenant_id AND x.order_id = d.order_id
			  AND x.status IN ('accepted', 'picked_up', 'arrived', 'delivered', 'failed')) tr ON true
		-- A repeat buyer: the same phone (the phone index's keyed hash) had
		-- another order of the business delivered before this one was.
		LEFT JOIN customer_phone_index ph ON ph.tenant_id = d.tenant_id AND ph.order_id = d.order_id
		LEFT JOIN LATERAL (SELECT true AS again FROM customer_phone_index j
			WHERE j.tenant_id = d.tenant_id AND j.phone_hash = ph.phone_hash AND j.order_id <> d.order_id
			  AND (EXISTS (SELECT 1 FROM deliveries x WHERE x.tenant_id = j.tenant_id AND x.order_id = j.order_id AND x.status = 'delivered' AND x.delivered_at < done.at)
			    OR EXISTS (SELECT 1 FROM storefront_orders y WHERE y.tenant_id = j.tenant_id AND y.id = j.order_id AND y.status = 'completed' AND y.completed_at < done.at))
			LIMIT 1) rep ON done.at IS NOT NULL
		WHERE d.tenant_id = $1 AND ((d.created_at >= $2 AND d.created_at < $3) OR (d.answered_at >= $2 AND d.answered_at < $3)
			OR (done.at >= $2 AND done.at < $3))
		ORDER BY d.created_at LIMIT $4`, tenant, from, to, profitMax+1)
	if err != nil {
		return out, err
	}
	orders, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (order, error) {
		var o order
		return o, r.Scan(&o.id, &o.holder, &o.answeredBy, &o.state, &o.zone, &o.source, &o.created, &o.answered, &o.delivered, &o.total, &o.fee, &o.paid, &o.rider, &o.basket,
			&o.reason, &o.delivery, &o.tries, &o.opened, &o.accepted, &o.code, &o.discount, &o.known, &o.again)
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
	moved, unknown := map[costKey]bool{}, map[string]bool{}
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
			moved[k] = true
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
	// Goods that took nothing from Stock (an order from another tool or a
	// file, a product not counted there) have no cost to show either.
	for _, o := range orders {
		if !in(o.delivered) {
			continue
		}
		var lines []profitLine
		_ = json.Unmarshal(o.basket, &lines)
		for _, l := range productsOf(lines) {
			if !moved[costKey{o.id.String(), l.ID}] {
				unknown[o.id.String()] = true
			}
		}
	}
	out.NoCost = len(unknown)

	dims := map[string]map[string]*Row{"product": {}, "person": {}, "state": {}, "agent": {}, "source": {}, "code": {}}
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
	cancelled, failed := tally{}, tally{}
	for _, o := range orders {
		// The same order sent again, closed when the other was confirmed:
		// one order, counted once.
		if o.state == StateCancelled && o.reason == ReasonDuplicate {
			continue
		}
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
			// What became of it, by now: under the person who holds it, as
			// Orders is, so a person's rates are of their own orders.
			x := outcome{state: o.state, reason: o.reason, delivered: o.delivered != nil, closed: o.delivery == "closed"}
			if len(o.tries) > 0 {
				_ = json.Unmarshal(o.tries, &x.tries)
			}
			out.Total.Came.came(x)
			row("person", person(o.holder), "").Came.came(x)
			zone := row("state", o.zone, o.zone)
			zone.Came.came(x)
			row("source", o.source, o.source).Came.came(x)
			for _, id := range productsOf(lines) {
				row("product", id.ID, id.Name).Came.came(x)
			}
			for _, r := range x.riders() {
				row("agent", r, "").Came.took(x, r)
			}
			out.Total.DiscountKobo += o.discount
			if o.code != "" {
				c := row("code", o.code, o.code)
				c.Orders++
				c.Came.came(x)
				c.DiscountKobo += o.discount
			}
			// The desk's times, in its working hours, under the person who
			// holds the order.
			holder := row("person", person(o.holder), "")
			if at := firstTouch(o.opened, o.answered, o.answeredBy); at != nil {
				w := WorkingTime(o.created, *at, loc)
				out.Total.firstCall = append(out.Total.firstCall, w)
				holder.firstCall = append(holder.firstCall, w)
			}
			if o.state == StateConfirmed && o.answered != nil {
				w := WorkingTime(o.created, *o.answered, loc)
				out.Total.confirm = append(out.Total.confirm, w)
				holder.confirm = append(holder.confirm, w)
			}
			// The form's extra, on the rows of the products ordered with it.
			took, added, main := extraOf(lines)
			for _, l := range main {
				p := row("product", l.ID, l.Name)
				p.extra.Of++
				if took {
					p.extra.Took++
					p.extra.AddedKobo += added
				}
			}
			if x.state == StateCancelled {
				cancelled[x.reason]++
			}
			for _, a := range x.tries {
				if a.Status == "failed" {
					failed[a.Reason]++
					zone.count(a.Reason)
					row("agent", a.Rider, "").count(a.Reason)
				}
			}
		}
		if o.state == StateConfirmed && in(o.answered) {
			out.Total.Confirmed++
			row("person", person(o.answeredBy), "").Confirmed++
			row("state", o.zone, o.zone).Confirmed++
			row("source", o.source, o.source).Confirmed++
			if o.code != "" {
				row("code", o.code, o.code).Confirmed++
			}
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
			if o.known {
				f.repeat.Of++
				if o.again {
					f.repeat.Buyers++
				}
			}
		}
		add(&out.Total)
		add(&row("person", person(who), "").Figures)
		add(&row("state", o.zone, o.zone).Figures)
		add(&row("source", o.source, o.source).Figures)
		add(&row("agent", person(o.rider), "").Figures)
		if o.code != "" {
			add(&row("code", o.code, o.code).Figures)
		}
		// The rider's time, from accepting the delivery to delivering it.
		if o.accepted != nil && o.delivered.After(*o.accepted) {
			d := o.delivered.Sub(*o.accepted)
			out.Total.deliver = append(out.Total.deliver, d)
			r := row("agent", person(o.rider), "")
			r.deliver = append(r.deliver, d)
		}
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
		for word, name := range OutsideSources {
			if r := dims["source"][word]; r != nil {
				r.Name = name
			}
		}
		names, _, err := SourcesTx(ctx, tx, tenant, to)
		if err != nil {
			return out, err
		}
		for _, s := range names {
			if r := dims["source"][s.Word]; r != nil {
				r.Name, r.Marketer = s.Name, s.Marketer
			}
		}
	}

	out.Total.finish()
	out.CancelReasons, out.FailReasons = cancelled.shares(CancelReasons), failed.shares(FailReasons)
	list := func(dim string) []Row {
		rows := make([]Row, 0, len(dims[dim]))
		for _, r := range dims[dim] {
			r.finish()
			if len(r.fails) > 0 {
				r.FailReasons = r.fails.shares(FailReasons)
			}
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
	out.Codes = list("code")
	return out, nil
}

// count adds a failed delivery's reason to a row.
func (r *Row) count(reason string) {
	if r.fails == nil {
		r.fails = tally{}
	}
	r.fails[reason]++
}

// firstTouch is when an order's holder first opened or answered it: the
// first of its opening (opening it, pressing a button of its card, Not
// reached, Not now) and a person's answer. An answer of the desk's own
// (lapsed for nobody answering) is nobody's touch. nil when neither.
func firstTouch(opened, answered *time.Time, by *uuid.UUID) *time.Time {
	if answered == nil || by == nil {
		return opened
	}
	if opened == nil || answered.Before(*opened) {
		return answered
	}
	return opened
}

// extraOf is whether a basket took the form's extra, what its extra lines
// came to, and the rest of it by product.
func extraOf(lines []profitLine) (took bool, added int64, main []profitLine) {
	var rest []profitLine
	for _, l := range lines {
		if l.Extra && l.Quantity > 0 {
			took = true
			added += l.LineKobo
			continue
		}
		rest = append(rest, l)
	}
	return took, added, productsOf(rest)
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
