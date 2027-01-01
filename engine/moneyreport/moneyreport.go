// Package moneyreport sums up and exports a business's money (decision
// 0045; docs/spec/invoices-and-money-log.md 9.2, 9.3, T7;
// docs/money-reports.md): a period's money in and out, settled and
// pending, by channel, with the fees and the effective fee rate, the
// invoices paid and the leaks; and the period's money log, invoices and
// an accounting journal as CSV.
//
// A movement can have several entries in the log (a payout that settled,
// then was reversed, names the first in corrects): every figure here is
// of each movement's latest entry, as the log's readers are told to take,
// with the first entry's amount when a later one has none (a reversal
// rarely says how much).
package moneyreport

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/csvsafe"
	"github.com/israel-duff/taskiem/engine/invoicing"
)

// Lagos is where days and months begin for a business's reports.
var Lagos = func() *time.Location {
	if l, err := time.LoadLocation("Africa/Lagos"); err == nil {
		return l
	}
	return time.FixedZone("WAT", 3600)
}()

// latest is each movement's latest entry: the rows of the period are the
// movements whose first entry was recorded in it.
const latest = `WITH moves AS (
	SELECT DISTINCT ON (COALESCE(e.corrects, e.id)) e.*, COALESCE(e.corrects, e.id) AS movement
	  FROM money_entries e WHERE e.tenant_id = $1
	 ORDER BY COALESCE(e.corrects, e.id), e.recorded_at DESC, e.id DESC
), firsts AS (
	SELECT id, COALESCE(occurred_at, recorded_at) AS at, amount_kobo FROM money_entries WHERE tenant_id = $1 AND corrects IS NULL
)
SELECT m.*, COALESCE(m.amount_kobo, f.amount_kobo, 0) AS amount, f.at AS first_at,
	CASE WHEN m.direction = 'in' AND m.kind <> 'pos_withdrawal' THEN ` + payoutOfSales + ` + ` + handedIn + ` ELSE 0 END AS payout,
	` + handedIn + ` AS handed,
	` + terminalOf + ` AS serial FROM moves m JOIN firsts f ON f.id = m.movement WHERE f.at >= $2 AND f.at < $3`

// Money that moves without coming in (docs/spec/reconciliation-plan.md, R0).
const (
	// payoutOfSales is what of a movement was said to be a payout of sales
	// already counted (matching.ReasonSettlement): the same money reaching
	// the bank, never money in a second time.
	payoutOfSales = `COALESCE((SELECT sum(y.amount_kobo) FROM money_entry_reasons y WHERE y.entry_id = m.movement AND y.reason = 'settlement' AND y.undoes IS NULL
		AND NOT EXISTS (SELECT 1 FROM money_entry_reasons u WHERE u.undoes = y.id)), 0)::bigint`
	// handedIn is what of a movement was cash a rider took at a door and
	// then handed in or sent: money in when the rider took it (the entry
	// "Cash at the door"), never a second time.
	handedIn = `COALESCE((SELECT sum(r.amount_kobo) FROM rider_remittance_parts r WHERE r.entry_id = m.movement), 0)::bigint`
	// terminalOf is a sale's or a withdrawal's terminal; entries written
	// before it was kept say it in their note.
	terminalOf = `CASE WHEN m.kind IN ('pos_sale', 'pos_withdrawal') THEN COALESCE(m.terminal, substring(m.note FROM '^Terminal (.+)$')) END`
)

// cameIn is what of money in counts as money in: not a payout of sales
// already counted, nor cash a rider took at a door and handed in after
// (payout is the two together), nor what a customer withdrew in cash at a terminal,
// which the shop handed out.
func cameIn(kind string, amount, payout int64) int64 {
	if kind == "pos_withdrawal" {
		return 0
	}
	return max(amount-payout, 0)
}

// Terminal is one POS terminal's period.
type Terminal struct {
	Channel  string `json:"channel"`
	Terminal string `json:"terminal"`
	// Name is what the business calls it ("Counter 1"); "" until it says.
	Name          string `json:"name,omitempty"`
	SalesKobo     int64  `json:"sales_kobo"`
	Sales         int    `json:"sales"`
	WithdrawnKobo int64  `json:"withdrawn_kobo"`
	Withdrawals   int    `json:"withdrawals"`
	FeesKobo      int64  `json:"fees_kobo"`
}

// Channel is one channel's money in a period.
type Channel struct {
	Channel    string `json:"channel"`
	InSettled  int64  `json:"in_settled_kobo"`
	InPending  int64  `json:"in_pending_kobo"`
	OutSettled int64  `json:"out_settled_kobo"`
	OutPending int64  `json:"out_pending_kobo"`
	FeesKobo   int64  `json:"fees_kobo"`
	FeeRateBP  *int   `json:"fee_rate_bp,omitempty"` // fees over the money in they were taken on, in basis points
	Movements  int    `json:"movements"`
	// PayoutsKobo is what payment companies sent here of sales already
	// counted, and WithdrawnKobo what customers withdrew in cash at this
	// channel's terminals: neither is in InSettled.
	PayoutsKobo   int64 `json:"payouts_kobo,omitempty"`
	WithdrawnKobo int64 `json:"withdrawn_kobo,omitempty"`
	FeeBaseKobo   int64 `json:"-"`
}

// Summary is a period's money.
type Summary struct {
	From       time.Time `json:"from"`
	To         time.Time `json:"to"`
	InSettled  int64     `json:"in_settled_kobo"`
	InPending  int64     `json:"in_pending_kobo"`
	OutSettled int64     `json:"out_settled_kobo"`
	OutPending int64     `json:"out_pending_kobo"`
	FeesKobo   int64     `json:"fees_kobo"`
	FeeRateBP  *int      `json:"fee_rate_bp,omitempty"`
	Channels   []Channel `json:"channels"`
	// PayoutsKobo is what payment companies paid out to the business's own
	// accounts of sales already counted, and WithdrawnKobo what customers
	// withdrew in cash at its terminals (handed out from the till). Both
	// moved, neither came in: they are in none of the sums of money in.
	PayoutsKobo   int64 `json:"payouts_kobo"`
	WithdrawnKobo int64 `json:"withdrawn_kobo"`
	// Terminals are its POS terminals with sales or withdrawals in the
	// period, the most sales first.
	Terminals []Terminal `json:"terminals"`
	// Invoices paid in the period: how many and what was paid on them.
	InvoicesPaid     int   `json:"invoices_paid"`
	InvoicesPaidKobo int64 `json:"invoices_paid_kobo"`
	// Leaks opened in the period, and those open now with the total
	// recovered so far.
	LeaksOpened     int   `json:"leaks_opened"`
	LeaksOpenedKobo int64 `json:"leaks_opened_kobo"`
	LeaksOpen       int   `json:"leaks_open"`
	LeaksOpenKobo   int64 `json:"leaks_open_kobo"`
	RecoveredKobo   int64 `json:"recovered_kobo"`
	// Money collected for others (pass-through lines, such as an exam
	// body's fee): the share of the period's settled money in that counts
	// towards pass-through lines, by body, and what is left of the money
	// in as the business's own.
	CollectedForOthersKobo int64                  `json:"collected_for_others_kobo"`
	CollectedFor           []invoicing.BodyAmount `json:"collected_for"`
	OwnInSettled           int64                  `json:"own_in_settled_kobo"`
	// The period in stretches, for charts: hours for a period of one day,
	// days for up to 92, none for longer ("" unit). A movement counts in
	// the stretch of its first entry, as it counts in the period.
	Unit    string   `json:"unit"`
	Buckets []Bucket `json:"buckets"`
	// OtherCurrencies is the period's money that is not naira, by
	// currency: in the log, in none of the sums above.
	OtherCurrencies []OtherCurrency `json:"other_currencies,omitempty"`
	// InByKind splits the period's settled naira money in (InSettled) by
	// what it was (docs/spec/money-in-not-for-an-invoice.md 8.3); its
	// parts add up to InSettled. IncomeKobo is money in less the owner's
	// money, loans, transfers from the business's own accounts and money
	// to send back. Payouts of sales already counted and cash withdrawn at
	// terminals are not money in at all (PayoutsKobo, WithdrawnKobo).
	InByKind   InByKind `json:"in_by_kind"`
	IncomeKobo int64    `json:"income_kobo"`
}

// InByKind is a period's money in by what it was. A movement's money is
// shared out in this order, never beyond what it is: invoices and orders,
// counter sales, each reason said of it, then what is
// left (a customer's credit; POS and cash takings as sales; else not
// explained yet).
type InByKind struct {
	InvoicesAndOrdersKobo int64 `json:"invoices_and_orders_kobo"`
	// SalesKobo: POS sales, cash takings, counter sales and sales with no
	// invoice.
	SalesKobo        int64 `json:"sales_kobo"`
	OwnerMoneyKobo   int64 `json:"owner_money_kobo"`
	LoansKobo        int64 `json:"loans_kobo"`
	OwnTransfersKobo int64 `json:"own_transfers_kobo"`
	// OtherKobo is Other, in all; OtherByWords by the business's words,
	// the most first.
	OtherKobo          int64        `json:"other_kobo"`
	OtherByWords       []WordsTotal `json:"other_by_words"`
	ToSendBackKobo     int64        `json:"to_send_back_kobo"`
	CustomerCreditKobo int64        `json:"customer_credit_kobo"`
	NotExplainedKobo   int64        `json:"not_explained_kobo"`
}

// WordsTotal is what came in as Other in one of the business's words.
type WordsTotal struct {
	Words string `json:"words"`
	Kobo  int64  `json:"kobo"`
}

// Sum is the parts added up: the period's settled naira money in.
func (k InByKind) Sum() int64 {
	return k.InvoicesAndOrdersKobo + k.SalesKobo + k.OwnerMoneyKobo + k.LoansKobo + k.OwnTransfersKobo + k.OtherKobo + k.ToSendBackKobo +
		k.CustomerCreditKobo + k.NotExplainedKobo
}

// inByKind shares out the period's settled naira money in (InByKind).
func inByKind(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, to time.Time) (InByKind, error) {
	k := InByKind{OtherByWords: []WordsTotal{}}
	rows, err := tx.Query(ctx, `SELECT m.kind, m.amount, m.payout, `+invoicedKobo+` + `+orderedKobo+`, `+soldKobo+`, `+explainedJSON+`, `+customersMoney+`
		FROM (`+latest+`) m WHERE m.currency = 'NGN' AND m.direction = 'in' AND m.status = 'settled'`, tenant, from, to)
	if err != nil {
		return k, err
	}
	defer rows.Close()
	words := map[string]int{}
	for rows.Next() {
		var kind string
		var amount, payout, matched, sold int64
		var raw []byte
		var customers bool
		if err := rows.Scan(&kind, &amount, &payout, &matched, &sold, &raw, &customers); err != nil {
			return k, err
		}
		var explained []explainedPart
		if err := json.Unmarshal(raw, &explained); err != nil {
			return k, err
		}
		left := cameIn(kind, amount, payout)
		take := func(v int64) int64 {
			v = max(min(v, left), 0)
			left -= v
			return v
		}
		k.InvoicesAndOrdersKobo += take(matched)
		k.SalesKobo += take(sold)
		for _, x := range explained {
			if x.Reason == "settlement" {
				continue // counted when the sales were made
			}
			v := take(x.Kobo)
			switch x.Reason {
			case "owner_money":
				k.OwnerMoneyKobo += v
			case "loan":
				k.LoansKobo += v
			case "own_transfer":
				k.OwnTransfersKobo += v
			case "sale":
				k.SalesKobo += v
			case "not_ours":
				k.ToSendBackKobo += v
			default:
				k.OtherKobo += v
				i, ok := words[x.Words]
				if !ok {
					i = len(k.OtherByWords)
					words[x.Words] = i
					k.OtherByWords = append(k.OtherByWords, WordsTotal{Words: x.Words})
				}
				k.OtherByWords[i].Kobo += v
			}
		}
		switch {
		case customers:
			k.CustomerCreditKobo += take(left)
		case kind == "pos_sale" || kind == "cash":
			k.SalesKobo += take(left)
		default:
			k.NotExplainedKobo += take(left)
		}
	}
	sort.SliceStable(k.OtherByWords, func(i, j int) bool { return k.OtherByWords[i].Kobo > k.OtherByWords[j].Kobo })
	return k, rows.Err()
}

// OtherCurrency counts a period's movements in a currency other than
// naira. Their amounts are not added up with naira's.
type OtherCurrency struct {
	Currency  string `json:"currency"`
	Movements int    `json:"movements"`
}

// Bucket is one stretch of a period: its settled money in and out, and how
// many payments came in.
type Bucket struct {
	From       time.Time `json:"from"`
	InSettled  int64     `json:"in_settled_kobo"`
	OutSettled int64     `json:"out_settled_kobo"`
	Payments   int       `json:"payments"`
}

// buckets are the stretches of [from, to): hours for one day or less,
// Lagos days for up to 92 days, none beyond.
func buckets(from, to time.Time) (string, []Bucket) {
	var unit string
	var step func(time.Time) time.Time
	switch {
	case to.Sub(from) <= 25*time.Hour:
		unit, step = "hour", func(t time.Time) time.Time { return t.Add(time.Hour) }
	case to.Sub(from) <= 92*24*time.Hour:
		unit, step = "day", func(t time.Time) time.Time { return t.In(Lagos).AddDate(0, 0, 1) }
	default:
		return "", []Bucket{}
	}
	out := []Bucket{}
	for t := from; t.Before(to); t = step(t) {
		out = append(out, Bucket{From: t})
	}
	return unit, out
}

// bucketOf is the index of the stretch holding at, or -1.
func bucketOf(bs []Bucket, at time.Time) int {
	i := sort.Search(len(bs), func(i int) bool { return bs[i].From.After(at) }) - 1
	return i
}

// Day is the Lagos day holding d, as [from, to).
func Day(d time.Time) (time.Time, time.Time) {
	d = d.In(Lagos)
	from := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, Lagos)
	return from, from.AddDate(0, 0, 1)
}

// Month is the Lagos month holding d.
func Month(d time.Time) (time.Time, time.Time) {
	d = d.In(Lagos)
	from := time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, Lagos)
	return from, from.AddDate(0, 1, 0)
}

// Summarise sums up the tenant's money in [from, to).
func Summarise(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, to time.Time) (Summary, error) {
	s := Summary{From: from, To: to, Channels: []Channel{}, Terminals: []Terminal{}, CollectedFor: []invoicing.BodyAmount{}}
	s.Unit, s.Buckets = buckets(from, to)
	shares, err := passThroughByEntry(ctx, tx, tenant)
	if err != nil {
		return s, err
	}
	// Naira only: money in another currency is counted apart, not summed.
	other, err := tx.Query(ctx, `SELECT m.currency, count(*)::int FROM (`+latest+`) m WHERE m.currency <> 'NGN' GROUP BY m.currency ORDER BY m.currency`, tenant, from, to)
	if err != nil {
		return s, err
	}
	if s.OtherCurrencies, err = pgx.CollectRows(other, pgx.RowToStructByPos[OtherCurrency]); err != nil {
		return s, err
	}
	rows, err := tx.Query(ctx, `SELECT m.movement, m.channel, m.direction, m.status, m.amount, COALESCE(m.fee_kobo, 0), m.fee_kobo IS NOT NULL, m.first_at,
			m.kind, m.payout, m.handed, COALESCE(m.serial, '')
		FROM (`+latest+`) m WHERE m.currency = 'NGN'`, tenant, from, to)
	if err != nil {
		return s, err
	}
	by := map[string]*Channel{}
	bodies := map[string]int{}
	terminals := map[[2]string]*Terminal{}
	for rows.Next() {
		var movement uuid.UUID
		var channel, dir, status, kind, serial string
		var amount, fee, payout, handed int64
		var hasFee bool
		var at time.Time
		if err := rows.Scan(&movement, &channel, &dir, &status, &amount, &fee, &hasFee, &at, &kind, &payout, &handed, &serial); err != nil {
			rows.Close()
			return s, err
		}
		// What the movement is, whole, and what of it is money in.
		whole := amount
		if dir == "in" {
			amount = cameIn(kind, whole, payout)
		}
		if b := bucketOf(s.Buckets, at); b >= 0 && status == "settled" {
			switch dir {
			case "in":
				s.Buckets[b].InSettled += amount
				if amount > 0 || whole == 0 {
					s.Buckets[b].Payments++
				}
			case "out":
				s.Buckets[b].OutSettled += amount
			}
		}
		if dir == "in" && status == "settled" {
			for _, b := range shares[movement] {
				i, ok := bodies[b.Body]
				if !ok {
					i = len(s.CollectedFor)
					bodies[b.Body] = i
					s.CollectedFor = append(s.CollectedFor, invoicing.BodyAmount{Body: b.Body})
				}
				s.CollectedFor[i].Kobo += b.Kobo
				s.CollectedForOthersKobo += b.Kobo
			}
		}
		c := by[channel]
		if c == nil {
			c = &Channel{Channel: channel}
			by[channel] = c
		}
		if status != "failed" {
			c.Movements++ // one that failed moved nothing
		}
		switch {
		case dir == "in" && status == "settled":
			c.InSettled += amount
			if hasFee {
				c.FeeBaseKobo += whole
			}
			if kind == "pos_withdrawal" {
				c.WithdrawnKobo += whole
			} else {
				c.PayoutsKobo += max(whole-amount-handed, 0)
			}
			if serial != "" {
				k := [2]string{channel, serial}
				t := terminals[k]
				if t == nil {
					t = &Terminal{Channel: channel, Terminal: serial}
					terminals[k] = t
				}
				if kind == "pos_withdrawal" {
					t.WithdrawnKobo += whole
					t.Withdrawals++
				} else {
					t.SalesKobo += whole
					t.Sales++
				}
				t.FeesKobo += fee
			}
		case dir == "in" && status == "pending":
			c.InPending += amount
		case dir == "out" && status == "settled":
			c.OutSettled += amount
		case dir == "out" && status == "pending":
			c.OutPending += amount
		}
		if status == "settled" {
			c.FeesKobo += fee
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return s, err
	}
	var feeBase int64
	for _, c := range by {
		c.FeeRateBP = rate(c.FeesKobo, c.FeeBaseKobo)
		s.InSettled += c.InSettled
		s.InPending += c.InPending
		s.OutSettled += c.OutSettled
		s.OutPending += c.OutPending
		s.FeesKobo += c.FeesKobo
		s.PayoutsKobo += c.PayoutsKobo
		s.WithdrawnKobo += c.WithdrawnKobo
		feeBase += c.FeeBaseKobo
		s.Channels = append(s.Channels, *c)
	}
	sort.Slice(s.Channels, func(i, j int) bool {
		a, b := s.Channels[i], s.Channels[j]
		if a.InSettled != b.InSettled {
			return a.InSettled > b.InSettled
		}
		return a.Channel < b.Channel
	})
	s.FeeRateBP = rate(s.FeesKobo, feeBase)
	if s.Terminals, err = namedTerminals(ctx, tx, tenant, terminals); err != nil {
		return s, err
	}
	s.OwnInSettled = s.InSettled - s.CollectedForOthersKobo
	if s.InByKind, err = inByKind(ctx, tx, tenant, from, to); err != nil {
		return s, err
	}
	s.IncomeKobo = s.InSettled - s.InByKind.OwnerMoneyKobo - s.InByKind.LoansKobo - s.InByKind.OwnTransfersKobo - s.InByKind.ToSendBackKobo
	if err := tx.QueryRow(ctx, `SELECT count(*), COALESCE(sum(paid_kobo), 0) FROM customer_invoices WHERE tenant_id = $1 AND status = 'paid' AND paid_at >= $2 AND paid_at < $3`,
		tenant, from, to).Scan(&s.InvoicesPaid, &s.InvoicesPaidKobo); err != nil {
		return s, err
	}
	err = tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE opened_at >= $2 AND opened_at < $3), COALESCE(sum(amount_kobo) FILTER (WHERE opened_at >= $2 AND opened_at < $3), 0),
		count(*) FILTER (WHERE status = 'open'), COALESCE(sum(amount_kobo) FILTER (WHERE status = 'open'), 0),
		COALESCE(sum(recovered_kobo) FILTER (WHERE status = 'recovered'), 0) FROM money_leaks WHERE tenant_id = $1`, tenant, from, to).
		Scan(&s.LeaksOpened, &s.LeaksOpenedKobo, &s.LeaksOpen, &s.LeaksOpenKobo, &s.RecoveredKobo)
	return s, err
}

// namedTerminals are the terminals with what the business calls each, the
// most sales first.
func namedTerminals(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, by map[[2]string]*Terminal) ([]Terminal, error) {
	out := make([]Terminal, 0, len(by))
	if len(by) == 0 {
		return out, nil
	}
	rows, err := tx.Query(ctx, `SELECT channel, terminal, name FROM money_terminals WHERE tenant_id = $1`, tenant)
	if err != nil {
		return nil, err
	}
	var channel, terminal, name string
	if _, err := pgx.ForEachRow(rows, []any{&channel, &terminal, &name}, func() error {
		if t := by[[2]string{channel, terminal}]; t != nil {
			t.Name = name
		}
		return nil
	}); err != nil {
		return nil, err
	}
	for _, t := range by {
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.SalesKobo != b.SalesKobo {
			return a.SalesKobo > b.SalesKobo
		}
		return a.Channel+a.Terminal < b.Channel+b.Terminal
	})
	return out, nil
}

func rate(fees, base int64) *int {
	if base <= 0 {
		return nil
	}
	bp := int((fees*10000 + base/2) / base)
	return &bp
}

// Naira writes kobo for a CSV: 25000.50, -1200.00.
func Naira(kobo int64) string {
	neg := kobo < 0
	if neg {
		kobo = -kobo
	}
	s := fmt.Sprintf("%d.%02d", kobo/100, kobo%100)
	if neg {
		s = "-" + s
	}
	return s
}

func day(t time.Time) string { return t.In(Lagos).Format("2006-01-02") }

// text guards a text cell against formula injection with the guard every
// export shares (engine/csvsafe). Statement lines and rails' references
// are not Taskiem's words. Amounts are written by Naira and stay numbers.
func text(v string) string { return csvsafe.Text(v) }

// The invoices and storefront orders a movement is counted towards, each
// as its numbers joined by spaces (matches not undone).
const (
	matchedInvoices = `COALESCE((SELECT string_agg(i.number, ' ' ORDER BY i.number) FROM customer_invoice_payments p JOIN customer_invoices i ON i.id = p.invoice_id
			          WHERE p.entry_id = m.movement AND p.undoes IS NULL AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id)), '')`
	matchedOrders = `COALESCE((SELECT string_agg(o.reference, ' ' ORDER BY o.reference) FROM storefront_order_payments p JOIN storefront_orders o ON o.id = p.order_id
			          WHERE p.entry_id = m.movement AND p.undoes IS NULL AND NOT EXISTS (SELECT 1 FROM storefront_order_payments u WHERE u.undoes = p.id)), '')`
	// What of a movement counts towards invoices, and towards orders: the
	// sums of its parts (a split counts towards several).
	invoicedKobo = `COALESCE((SELECT sum(p.amount_kobo) FROM customer_invoice_payments p
			          WHERE p.entry_id = m.movement AND p.undoes IS NULL AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id)), 0)::bigint`
	orderedKobo = `COALESCE((SELECT sum(p.amount_kobo) FROM storefront_order_payments p
			          WHERE p.entry_id = m.movement AND p.undoes IS NULL AND NOT EXISTS (SELECT 1 FROM storefront_order_payments u WHERE u.undoes = p.id)), 0)::bigint`
	// Whether a movement is a customer's money (paid into their account,
	// or left as their credit): what no invoice counts is their credit.
	customersMoney = `EXISTS (SELECT 1 FROM money_entry_customers c WHERE c.entry_id = m.movement)`
	// What a movement's money in was said to be, when not for an invoice
	// (docs/spec/money-in-not-for-an-invoice.md): in words, joined by
	// "; ", and as [{reason, words, kobo}] by reason and words.
	activeReasons = `money_entry_reasons y WHERE y.entry_id = m.movement AND y.undoes IS NULL AND NOT EXISTS (SELECT 1 FROM money_entry_reasons u WHERE u.undoes = y.id)`
	whatItWas     = `COALESCE((SELECT string_agg(%s, '; ' ORDER BY y.created_at, y.id) FROM ` + activeReasons + `), '')`
	explainedJSON = `COALESCE((SELECT jsonb_agg(jsonb_build_object('reason', g.reason, 'words', g.words, 'kobo', g.kobo) ORDER BY g.reason, g.words) FROM (
			SELECT y.reason, y.words, sum(y.amount_kobo)::bigint AS kobo FROM ` + activeReasons + ` GROUP BY y.reason, y.words) g), '[]'::jsonb)`
	// What of a movement counter sales count.
	soldKobo = `COALESCE((SELECT sum(x.amount_kobo) FROM stock_sales x WHERE x.entry_id = m.movement), 0)::bigint`
)

// explainedPart is what of a movement was said to be one reason (Other in
// each of its words).
type explainedPart struct {
	Reason string `json:"reason"`
	Words  string `json:"words"`
	Kobo   int64  `json:"kobo"`
}

// riderHanded is, in the journal, cash a rider took at a door and handed
// in or sent: a sale when taken (debit cash), it now leaves that cash.
const riderHanded = "rider_handed"

// AccountToSendBack is money sent to the business by mistake: owed back,
// credited when it came, debited again by the payout that sent it back.
const AccountToSendBack = "Money to send back"

// ReasonAccounts are the journal accounts money in said not to be for an
// invoice credits, by reason (docs/spec/money-in-not-for-an-invoice.md
// 3.3; matching.Reasons names the same).
var ReasonAccounts = map[string]string{
	"owner_money":  "Owner's money put in",
	"loan":         "Loans received",
	"own_transfer": "Transfers between own accounts",
	"settlement":   "Payouts from payment companies",
	"sale":         AccountSales,
	"other":        "Other income",
	"not_ours":     AccountToSendBack,
}

// passThroughByEntry is, for each money entry counted towards invoices
// with pass-through lines, each body's share of it: an invoice's payments
// in the order they were counted (undone ones left out), each paying the
// business's own lines first and the bodies' last
// (invoicing.PassThroughShare). Payments with no entry (a one-time
// account's) count towards the order but have no share here.
func passThroughByEntry(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (map[uuid.UUID][]invoicing.BodyAmount, error) {
	rows, err := tx.Query(ctx, `SELECT p.invoice_id, i.lines, p.entry_id, p.amount_kobo FROM customer_invoice_payments p JOIN customer_invoices i ON i.id = p.invoice_id
		WHERE p.tenant_id = $1 AND p.undoes IS NULL AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id)
		  AND jsonb_path_exists(i.lines, '$[*].pass_through_for')
		ORDER BY p.invoice_id, p.created_at, p.id`, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[uuid.UUID][]invoicing.BodyAmount{}
	var invoice uuid.UUID
	var lines []invoicing.Line
	var paid int64
	for rows.Next() {
		var inv uuid.UUID
		var raw []byte
		var entry *uuid.UUID
		var amount int64
		if err := rows.Scan(&inv, &raw, &entry, &amount); err != nil {
			return nil, err
		}
		if inv != invoice {
			invoice, paid, lines = inv, 0, nil
			if err := json.Unmarshal(raw, &lines); err != nil {
				return nil, err
			}
		}
		share := invoicing.PassThroughShare(lines, paid, amount)
		paid += amount
		if entry == nil {
			continue
		}
		for _, b := range share {
			out[*entry] = addBody(out[*entry], b)
		}
	}
	return out, rows.Err()
}

func addBody(list []invoicing.BodyAmount, b invoicing.BodyAmount) []invoicing.BodyAmount {
	for i := range list {
		if list[i].Body == b.Body {
			list[i].Kobo += b.Kobo
			return list
		}
	}
	return append(list, b)
}

// ExportLog writes the period's money log as CSV: one line per movement,
// its latest status, money in positive and out negative.
func ExportLog(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, to time.Time, w io.Writer) error {
	return ExportLogOf(ctx, tx, tenant, from, to, Filter{}, w)
}

// ExportLogOf is ExportLog of only the movements the filter finds (the
// Transactions page's filters: in or out, an account, a status, matched
// or not, a search); its dates are from and to.
func ExportLogOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, to time.Time, f Filter, w io.Writer) error {
	return ExportLogSaying(ctx, tx, tenant, from, to, f, nil, w)
}

// ExportLogSaying is ExportLogOf with the words of some movements given (a
// person's own statement says who paid them and where each payment went).
func ExportLogSaying(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, to time.Time, f Filter, words map[uuid.UUID]string, w io.Writer) error {
	args := []any{tenant, from, to}
	only := ""
	if f.Narrowed() {
		f.From, f.To, f.Movement = &from, &to, nil
		ids, err := MovementIDs(ctx, tx, tenant, f)
		if err != nil {
			return err
		}
		args = append(args, ids)
		only = " AND m.movement = ANY($4)"
	}
	rows, err := tx.Query(ctx, `SELECT m.movement, COALESCE(m.occurred_at, m.recorded_at), m.recorded_at, m.direction, m.kind, m.status, m.amount,
			COALESCE(m.fee_kobo, 0), m.currency, m.channel, m.reference, `+f.Payees.feeWords("m", "COALESCE(m.description, m.note, '')")+`, COALESCE(m.vendor, ''), COALESCE(m.category, ''), m.source,
			`+matchedInvoices+`, `+matchedOrders+`, `+fmt.Sprintf(whatItWas, WhatItWasSQL("y"))+`
		FROM (`+latest+only+`) m ORDER BY COALESCE(m.occurred_at, m.recorded_at), m.movement`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"date", "entry_id", "direction", "kind", "status", "amount", "fee", "currency", "channel", "reference", "description", "vendor", "category", "source", "invoice", "order", "what_it_was"})
	for rows.Next() {
		var id uuid.UUID
		var at, recorded time.Time
		var dir, kind, status, currency, channel, ref, desc, vendor, category, source, invoice, order, what string
		var amount, fee int64
		if err := rows.Scan(&id, &at, &recorded, &dir, &kind, &status, &amount, &fee, &currency, &channel, &ref, &desc, &vendor, &category, &source, &invoice, &order, &what); err != nil {
			return err
		}
		if dir == "out" {
			amount = -amount
		}
		if said := words[id]; said != "" {
			desc = said
		}
		_ = cw.Write([]string{day(at), id.String(), dir, kind, status, Naira(amount), Naira(fee), currency, text(channel), text(ref), text(desc), text(vendor), text(category), source, text(invoice), text(order), text(what)})
	}
	if err := rows.Err(); err != nil {
		return err
	}
	cw.Flush()
	return cw.Error()
}

// ExportInvoices writes the invoices sent in the period as CSV. The
// customer's name is included only when names says so (a person allowed
// to see personal data); their phone and email never are.
func ExportInvoices(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, to time.Time, name func(id uuid.UUID) string, w io.Writer) error {
	rows, err := tx.Query(ctx, `SELECT i.id, i.number, i.status, i.sent_at, i.due_on, i.total_kobo, i.paid_kobo, i.paid_at, i.voided_at, i.lines,
			COALESCE((SELECT sum(a.amount_kobo) FROM customer_invoice_amendments a WHERE a.invoice_id = i.id), 0)::bigint,
			COALESCE(s.admission_number, ''), COALESCE(c.name || CASE WHEN c.arm <> '' THEN ' ' || c.arm ELSE '' END, ''),
			COALESCE(t.name || ' ' || ss.label, '')
		FROM customer_invoices i
		LEFT JOIN school_term_invoices ti ON ti.invoice_id = i.id
		LEFT JOIN school_students s ON s.id = ti.student_id
		LEFT JOIN school_classes c ON c.id = ti.class_id
		LEFT JOIN school_terms t ON t.id = ti.term_id
		LEFT JOIN school_sessions ss ON ss.id = t.session_id
		WHERE i.tenant_id = $1 AND i.sent_at >= $2 AND i.sent_at < $3 ORDER BY i.sent_at, i.number`, tenant, from, to)
	if err != nil {
		return err
	}
	type row struct {
		id                   uuid.UUID
		number, status       string
		sent                 time.Time
		due                  *time.Time
		total, paid, amended int64
		paidAt, voided       *time.Time
		lines                []invoicing.Line
		student, class, term string
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		var raw []byte
		err := r.Scan(&x.id, &x.number, &x.status, &x.sent, &x.due, &x.total, &x.paid, &x.paidAt, &x.voided, &raw, &x.amended, &x.student, &x.class, &x.term)
		if err == nil {
			err = json.Unmarshal(raw, &x.lines)
		}
		return x, err
	})
	if err != nil {
		return err
	}
	opt := func(t *time.Time) string {
		if t == nil {
			return ""
		}
		return day(*t)
	}
	cw := csv.NewWriter(w)
	// The pass-through columns: what of the total is collected for others,
	// for whom, and how much of it was paid (own lines first); amended is
	// the net of the amendments made after it was sent; student, class and
	// term are a school's term invoice's.
	_ = cw.Write([]string{"number", "status", "customer", "sent", "due", "total", "paid", "still_due", "paid_on", "voided_on",
		"pass_through", "pass_through_for", "pass_through_paid", "amended", "student", "class", "term"})
	for _, x := range list {
		dueOn := ""
		if x.due != nil {
			dueOn = x.due.Format("2006-01-02")
		}
		still := x.total - x.paid
		if still < 0 || x.status == "void" || x.status == "awaiting_payment" { // an order to be paid now is never owed
			still = 0
		}
		cust := ""
		if name != nil {
			// The rows are read: the transaction is free for the lookup.
			cust = name(x.id)
		}
		_, bodies := invoicing.PassThrough(x.lines)
		var pt, ptPaid int64
		names := make([]string, 0, len(bodies))
		for _, b := range bodies {
			pt += b.Kobo
			names = append(names, b.Body)
		}
		for _, b := range invoicing.PassThroughCollected(x.lines, x.paid) {
			ptPaid += b.Kobo
		}
		_ = cw.Write([]string{text(x.number), x.status, text(cust), day(x.sent), dueOn, Naira(x.total), Naira(x.paid), Naira(still), opt(x.paidAt), opt(x.voided),
			Naira(pt), text(strings.Join(names, "; ")), Naira(ptPaid), Naira(x.amended), text(x.student), text(x.class), text(x.term)})
	}
	cw.Flush()
	return cw.Error()
}

// Journal account names, as a bookkeeping tool takes them.
const (
	AccountReceivable = "Accounts receivable"
	AccountSales      = "Sales"
	AccountUnmatched  = "Money in to identify"
	AccountFees       = "Bank and payment fees"
	AccountPayouts    = "Payouts"
	AccountRefunds    = "Refunds"
	AccountOwner      = "Owner's cash movements"
	// AccountCredit is what customers paid that no invoice counts yet:
	// owed back to them, or counted towards their next invoice.
	AccountCredit = "Customer credit"
	// AccountCollectedFor is money collected on someone else's behalf (a
	// pass-through line), followed by whom: "Collected for WAEC", owed to
	// them, never sales.
	AccountCollectedFor = "Collected for "
)

// Bank is a channel as a journal account: "Bank: paystack/main", "Cash".
func Bank(channel string) string {
	if channel == "cash" {
		return "Cash"
	}
	return "Bank: " + channel
}

// Expense is an expense category as a journal account.
func Expense(category string) string {
	if category == "" {
		category = "other"
	}
	return "Expenses: " + strings.ToUpper(category[:1]) + category[1:]
}

// ExportJournal writes the period's settled movements as a double-entry
// journal: every movement two lines (or four with a fee) whose debits and
// credits balance. Money in matched to invoices settles receivables, each
// part of a split for what it counts; POS sales and money for storefront
// orders are sales; a cash withdrawal at a terminal moves the till's cash
// into the account, and a payout of sales moves what the payment company
// held; cash a rider took at a door is a sale then, and handed in or sent
// it leaves that cash; what is left of a customer's money is their credit;
// other money in waits to be identified. The share of money for invoices
// that their pass-through lines count (own lines paid first) is credited
// to Collected for <body>, not to the receivable or sales. Money a rail
// settled net of its
// fee counts for what the payer sent: the bank gets what landed and the
// fee is a cost. Payouts and expenses leave the bank they went through.
func ExportJournal(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, to time.Time, w io.Writer) error {
	shares, err := passThroughByEntry(ctx, tx, tenant)
	if err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT m.movement, COALESCE(m.occurred_at, m.recorded_at), m.direction, m.kind, m.amount, COALESCE(m.fee_kobo, 0),
			m.channel, m.reference, `+FeeWordsSQL("m", "COALESCE(m.description, m.note, '')")+`, COALESCE(m.category, ''),
			`+matchedInvoices+`, `+matchedOrders+`, `+invoicedKobo+`, `+orderedKobo+`, m.net, `+customersMoney+`, `+explainedJSON+`,
			EXISTS (SELECT 1 FROM money_entry_reasons y WHERE y.tenant_id = $1 AND y.sent_back_entry = m.movement),
			EXISTS (SELECT 1 FROM money_entry_reasons y WHERE y.tenant_id = $1 AND y.paired_entry = m.movement AND y.undoes IS NULL
			          AND NOT EXISTS (SELECT 1 FROM money_entry_reasons u WHERE u.undoes = y.id)), m.handed
		FROM (`+latest+`) m WHERE m.status = 'settled' AND m.amount > 0 AND m.currency = 'NGN'
		ORDER BY COALESCE(m.occurred_at, m.recorded_at), m.movement`, tenant, from, to)
	if err != nil {
		return err
	}
	defer rows.Close()
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"date", "journal_id", "account", "debit", "credit", "description", "reference"})
	line := func(at time.Time, id uuid.UUID, account string, debit, credit int64, desc, ref string) {
		if debit <= 0 && credit <= 0 {
			return // a part of nothing (a split with no rest)
		}
		d, c := "", ""
		if debit > 0 {
			d = Naira(debit)
		}
		if credit > 0 {
			c = Naira(credit)
		}
		_ = cw.Write([]string{day(at), id.String(), text(account), d, c, text(desc), text(ref)})
	}
	for rows.Next() {
		var id uuid.UUID
		var at time.Time
		var dir, kind, channel, ref, desc, category, invoice, order string
		var amount, fee, invoiced, ordered, handed int64
		var net, customers, sentBack, paired bool
		var rawExplained []byte
		if err := rows.Scan(&id, &at, &dir, &kind, &amount, &fee, &channel, &ref, &desc, &category, &invoice, &order, &invoiced, &ordered, &net, &customers,
			&rawExplained, &sentBack, &paired, &handed); err != nil {
			return err
		}
		var explained []explainedPart
		if err := json.Unmarshal(rawExplained, &explained); err != nil {
			return err
		}
		if dir == "in" && handed > 0 {
			explained = append(explained, explainedPart{Reason: riderHanded, Kobo: handed})
		}
		bank := Bank(channel)
		if desc == "" {
			desc = strings.ReplaceAll(kind, "_", " ")
		}
		switch {
		case invoice != "":
			desc = "Invoice " + invoice
		case order != "":
			desc = "Order " + order
		}
		if dir == "in" {
			gross := amount
			if net {
				gross += fee
			}
			line(at, id, bank, amount, 0, desc, ref)
			if net && fee > 0 {
				line(at, id, AccountFees, fee, 0, "Fee: "+desc, ref)
			}
			if len(explained) > 0 {
				// Said not to be for an invoice: each reason's account
				// (Other's words kept on the line), after what invoices and
				// orders count; what is left is the customer's credit or
				// waits to be identified.
				left := gross
				receivable := min(invoiced, left)
				left -= receivable
				for _, b := range shares[id] {
					k := min(b.Kobo, receivable)
					receivable -= k
					line(at, id, AccountCollectedFor+b.Body, 0, k, desc, ref)
				}
				line(at, id, AccountReceivable, 0, receivable, desc, ref)
				sales := min(ordered, left)
				line(at, id, AccountSales, 0, sales, desc, ref)
				left -= sales
				for _, x := range explained {
					k := min(x.Kobo, left)
					left -= k
					d := desc
					if x.Words != "" {
						d = x.Words
					}
					account := ReasonAccounts[x.Reason]
					if x.Reason == riderHanded {
						account = Bank("cash")
					}
					line(at, id, account, 0, k, d, ref)
				}
				if customers {
					line(at, id, AccountCredit, 0, left, desc, ref)
				} else {
					line(at, id, AccountUnmatched, 0, left, desc, ref)
				}
			} else if invoiced+ordered == 0 {
				other := AccountUnmatched
				switch {
				case customers:
					other = AccountCredit
				case kind == "pos_sale":
					other = AccountSales
				case kind == "pos_withdrawal":
					// The shop handed out what the terminal took.
					other = Bank("cash")
				case kind == "cash":
					other = AccountOwner
				}
				line(at, id, other, 0, gross, desc, ref)
			} else {
				// Each kind of part for what it counts; the rest is the
				// customer's credit, or waits to be identified.
				rest := gross - min(invoiced+ordered, gross)
				// What of it was collected for others is theirs, never
				// the business's: credited to Collected for <body>.
				receivable := min(invoiced, gross)
				for _, b := range shares[id] {
					k := min(b.Kobo, receivable)
					receivable -= k
					line(at, id, AccountCollectedFor+b.Body, 0, k, desc, ref)
				}
				line(at, id, AccountReceivable, 0, receivable, desc, ref)
				line(at, id, AccountSales, 0, min(ordered, gross-min(invoiced, gross)), desc, ref)
				if customers {
					line(at, id, AccountCredit, 0, rest, desc, ref)
				} else {
					line(at, id, AccountUnmatched, 0, rest, desc, ref)
				}
			}
			if !net && fee > 0 {
				line(at, id, AccountFees, fee, 0, "Fee: "+desc, ref)
				line(at, id, bank, 0, fee, "Fee: "+desc, ref)
			}
			continue
		}
		other := AccountPayouts
		switch kind {
		case "expense":
			other = Expense(category)
		case "refund":
			other = AccountRefunds
		case "fee":
			// A payout's fee as its own line (bank charges).
			other = AccountFees
		case "payout":
			// A payment to a person, by what it was for (paying people).
			if category != "" {
				other = AccountPayouts + ": " + strings.ToUpper(category[:1]) + category[1:]
			}
		case "cash":
			other = AccountOwner
		case "statement":
			other = AccountUnmatched
		}
		if sentBack {
			// It sent back money that was not ours: owed, now paid.
			other = AccountToSendBack
		}
		if paired {
			// It sent money to one of our own accounts, where it came in
			// as money from our own account: the two cancel (docs/spec/
			// money-in-not-for-an-invoice.md 3.3, 4.2).
			other = ReasonAccounts["own_transfer"]
		}
		line(at, id, other, amount, 0, desc, ref)
		line(at, id, bank, 0, amount, desc, ref)
		if fee > 0 {
			line(at, id, AccountFees, fee, 0, "Fee: "+desc, ref)
			line(at, id, bank, 0, fee, "Fee: "+desc, ref)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	cw.Flush()
	return cw.Error()
}

// Kinds of export.
var Exports = []string{"log", "invoices", "journal"}

// ParseDay reads a report date: 2026-10-23.
func ParseDay(s string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02", s, Lagos)
}
