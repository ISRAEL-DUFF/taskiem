package matching

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
)

// A payout of sales already counted (docs/spec/reconciliation-plan.md §5,
// R0). A terminal's or a payment company's sales are in the money log when
// the customer pays; the sum the company later sends to the bank is the
// same money moving. It comes in as a bank statement's line, and is said
// to be a settlement: it is then no income, no money in and no leak.
//
// It may be said only of money the log has sales for (settlementRoom).
// A business whose terminal is not connected has the payout as its only
// record of what it sold, and marking that as already counted would lose
// the income: it is refused, with what to say instead.

// ReasonSettlement is money in that is a payout of sales already counted.
const ReasonSettlement = "settlement"

// AccountSettlement is the journal account it credits: what the payment
// companies held and paid out.
const AccountSettlement = "Payouts from payment companies"

// salesKinds are the money log's kinds that are the business's sales
// arriving at a payment company, which pays them out later. Cash a
// customer withdrew at a terminal is paid out with them.
var salesKinds = []string{"payment", "account_credit", "pos_sale", "pos_withdrawal"}

// settlementRoom is what the money log knows that a payout landing on
// channel at a time could be of: heard, every sale the payment companies
// took on other channels until the end of the next day (a statement gives
// the day only); and room, what of that no payout until then was said to
// be. Statement lines and cash are never such sales.
func settlementRoom(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, channel string, at time.Time) (heard, room int64, err error) {
	rooms, err := settlementRooms(ctx, tx, tenant, []landed{{channel, at}})
	if err != nil {
		return 0, 0, err
	}
	return rooms[0].heard, rooms[0].room, nil
}

// landed is where and when a payout came in.
type landed struct {
	channel string
	at      time.Time
}

type salesRoom struct{ heard, room int64 }

// settlementRooms is settlementRoom for each of many, reading the log
// once: the sales by channel, and the payouts said, are added up between
// one time asked about and the next.
func settlementRooms(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, list []landed) ([]salesRoom, error) {
	until := make([]time.Time, len(list))
	for i, l := range list {
		until[i] = l.at.Add(24 * time.Hour)
	}
	slices.SortFunc(until, time.Time.Compare)
	until = slices.CompactFunc(until, time.Time.Equal)
	// What came in at or after until[n-1] and before until[n] is in slot n.
	rows, err := tx.Query(ctx, `SELECT m.channel, width_bucket(COALESCE(f.occurred_at, f.recorded_at), $3::timestamptz[]), sum(COALESCE(m.amount_kobo, f.amount_kobo))::bigint FROM (
			SELECT DISTINCT ON (COALESCE(e.corrects, e.id)) COALESCE(e.corrects, e.id) AS movement, e.channel, e.status, e.amount_kobo
			  FROM money_entries e WHERE e.tenant_id = $1 AND e.direction = 'in' AND e.currency = 'NGN' AND e.kind = ANY ($2) AND e.source <> 'upload'
			 ORDER BY COALESCE(e.corrects, e.id), e.recorded_at DESC, e.id DESC) m
		  JOIN money_entries f ON f.id = m.movement
		 WHERE m.status = 'settled' AND COALESCE(f.occurred_at, f.recorded_at) < $4 AND COALESCE(m.amount_kobo, f.amount_kobo) IS NOT NULL GROUP BY 1, 2
		UNION ALL
		SELECT NULL, width_bucket(COALESCE(e.occurred_at, e.recorded_at), $3::timestamptz[]), sum(y.amount_kobo)::bigint FROM money_entry_reasons y JOIN money_entries e ON e.id = y.entry_id
		 WHERE y.tenant_id = $1 AND y.reason = 'settlement' AND y.undoes IS NULL AND NOT EXISTS (SELECT 1 FROM money_entry_reasons u WHERE u.undoes = y.id)
		   AND COALESCE(e.occurred_at, e.recorded_at) < $4 GROUP BY 2`, tenant, salesKinds, until, until[len(until)-1])
	if err != nil {
		return nil, err
	}
	type sum struct {
		Channel *string // nil for payouts said
		Slot    int
		Kobo    int64
	}
	sums, err := pgx.CollectRows(rows, pgx.RowToStructByPos[sum])
	if err != nil {
		return nil, err
	}
	all, paid, by := make([]int64, len(until)), make([]int64, len(until)), map[string][]int64{}
	for _, s := range sums {
		if s.Channel == nil {
			paid[s.Slot] += s.Kobo
			continue
		}
		all[s.Slot] += s.Kobo
		if by[*s.Channel] == nil {
			by[*s.Channel] = make([]int64, len(until))
		}
		by[*s.Channel][s.Slot] += s.Kobo
	}
	run := func(v []int64) {
		for i := 1; i < len(v); i++ {
			v[i] += v[i-1]
		}
	}
	run(all)
	run(paid)
	for _, v := range by {
		run(v)
	}
	out := make([]salesRoom, len(list))
	for i, l := range list {
		n, _ := slices.BinarySearchFunc(until, l.at.Add(24*time.Hour), time.Time.Compare)
		heard := all[n]
		if own := by[l.channel]; own != nil {
			heard -= own[n]
		}
		out[i] = salesRoom{heard, max(heard-paid[n], 0)}
	}
	return out, nil
}

// lockSettlements lets one payout at a time be said for a business, so
// two said at once cannot both take the same sales.
func lockSettlements(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('taskiem settlements ' || $1::text, 0))`, tenant)
	return err
}

// settlementFits refuses a payout of more sales than the log has.
func settlementFits(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, channel string, at time.Time, amount int64) error {
	if err := lockSettlements(ctx, tx, tenant); err != nil {
		return err
	}
	heard, room, err := settlementRoom(ctx, tx, tenant, channel, at)
	switch {
	case err != nil:
		return err
	case heard == 0:
		return refuse("no_sales", "Taskiem has no sales from a POS terminal or payment company that this could be a payout of, so this money is your only record of them. Say it was a sale with no invoice instead, so it is counted")
	case room == 0:
		return refuse("more_than_sales", "Taskiem has counted payouts for all the sales it heard of, so this is money it has not counted yet. Say it was a sale with no invoice instead")
	case amount > room:
		return refuse("more_than_sales", "Taskiem heard of only "+invoicing.Naira(room)+" of sales this could be a payout of. Say "+invoicing.Naira(room)+" of it is a payout, then what the rest was")
	}
	return nil
}

// HasSales says whether the log has any sales a payout could be of: with
// none, a payout of sales is not among the reasons offered.
func HasSales(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (bool, error) {
	var has bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM money_entries WHERE tenant_id = $1 AND direction = 'in' AND status = 'settled'
		AND currency = 'NGN' AND kind = ANY ($2) AND source <> 'upload')`, tenant, salesKinds).Scan(&has)
	return has, err
}

// ReasonsFor are the reasons a business is offered, in the order the pages
// list them.
func ReasonsFor(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Reason, error) {
	has, err := HasSales(ctx, tx, tenant)
	if err != nil || has {
		return Reasons, err
	}
	return withoutSettlement(), nil
}

// ReasonsOf are the reasons money in is offered: a payout of our sales
// only when sales it could be of came in elsewhere.
func ReasonsOf(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID) ([]Reason, error) {
	var kind, channel string
	var at time.Time
	if err := tx.QueryRow(ctx, `SELECT kind, channel, COALESCE(occurred_at, recorded_at) FROM money_entries WHERE tenant_id = $1 AND id = $2`, tenant, entry).
		Scan(&kind, &channel, &at); err != nil {
		return nil, err
	}
	if kind != "pos_sale" {
		if _, room, err := settlementRoom(ctx, tx, tenant, channel, at); err != nil || room > 0 {
			return Reasons, err
		}
	}
	return withoutSettlement(), nil
}

func withoutSettlement() []Reason {
	return slices.DeleteFunc(slices.Clone(Reasons), func(r Reason) bool { return r.Reason == ReasonSettlement })
}

// settlementTokens are a text's words, lower case, without punctuation.
func settlementTokens(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// payingOut are the words that say money was paid out to a business.
var payingOut = []string{"settlement", "settlements", "settled", "settle", "payout", "payouts"}

// companies are the words that name who takes a business's payments.
var companies = []string{"pos", "terminal", "terminals", "paystack", "flutterwave", "flw", "monnify", "moniepoint", "opay", "palmpay", "nomba", "interswitch", "remita", "squad"}

// SaysSettlement says whether words a person typed under Other mean a
// payout of sales: "POS settlement", "Opay payout".
func SaysSettlement(words string) bool {
	f := settlementTokens(words)
	has := func(list []string) bool {
		return slices.ContainsFunc(f, func(w string) bool { return slices.Contains(list, w) })
	}
	return has(payingOut) && (has(companies) || len(f) == 1)
}

// Meant is what a person means by an explanation of money that landed on
// channel at a time: Other in words like "POS settlement" is a payout of
// sales already counted when the log has the sales, its words then a
// note; else it stays Other, counted as income, for it may be the only
// record of those sales. amount is what is explained.
func Meant(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, channel string, at time.Time, amount int64, x Explain) (Explain, error) {
	if x.Reason != ReasonOther || !SaysSettlement(x.Words) || amount <= 0 {
		return x, nil
	}
	_, room, err := settlementRoom(ctx, tx, tenant, channel, at)
	if err != nil || amount > room {
		return x, err
	}
	note := tidy(x.Words)
	if n := tidy(x.Note); n != "" && len([]rune(note+": "+n)) <= MaxNote {
		note += ": " + n
	}
	return Explain{Reason: ReasonSettlement, Note: note, AmountKobo: x.AmountKobo}, nil
}

// gateway is a payment company as a bank's statement names it.
type gateway struct {
	words []string
	// bank: people hold accounts there too, so its name on a line may be a
	// customer paying from one; such a line is only ever offered.
	bank bool
}

// gateways are the payment companies whose sales reach the log, by
// connector.
var gateways = map[string]gateway{
	"paystack":       {words: []string{"paystack"}},
	"flutterwave":    {words: []string{"flutterwave", "flw"}},
	"moniepoint":     {words: []string{"monnify"}},
	"moniepoint_pos": {words: []string{"moniepoint", "pos"}, bank: true},
	"opay":           {words: []string{"opay"}, bank: true},
	"opay_business":  {words: []string{"opay", "pos"}, bank: true},
}

// recognisedSettlement is a statement's line that reads as a payout of the
// business's own sales: the line names a payment company the log has
// sales of, and says it is a payout, and those sales cover it. It is
// certain for a payment company nobody holds an account with; a line that
// only names the company, or names one that is also people's bank, is
// offered. nil for any other line.
func recognisedSettlement(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, entry uuid.UUID, amount int64, at time.Time) (*Recognised, error) {
	var description, channel string
	err := tx.QueryRow(ctx, `SELECT COALESCE(description, ''), channel FROM money_entries WHERE tenant_id = $1 AND id = $2 AND kind = 'statement'`, tenant, entry).
		Scan(&description, &channel)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	f := settlementTokens(description)
	has := func(list []string) bool {
		return slices.ContainsFunc(f, func(w string) bool { return slices.Contains(list, w) })
	}
	if !has(companies) {
		return nil, nil // most lines name none: nothing more is read
	}
	paysOut := has(payingOut)
	rows, err := tx.Query(ctx, `SELECT split_part(channel, '/', 1), sum(amount_kobo)::bigint FROM money_entries WHERE tenant_id = $1 AND direction = 'in'
		AND status = 'settled' AND currency = 'NGN' AND amount_kobo IS NOT NULL AND kind = ANY ($2) AND source <> 'upload' AND channel <> $3
		AND COALESCE(occurred_at, recorded_at) < $4::timestamptz + interval '1 day' GROUP BY 1`, tenant, salesKinds, channel, at)
	if err != nil {
		return nil, err
	}
	type heard struct {
		Connector string
		Kobo      int64
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[heard])
	if err != nil {
		return nil, err
	}
	var offered, certain bool
	for _, h := range list {
		g, ok := gateways[h.Connector]
		if !ok || !has(g.words) || h.Kobo < amount {
			continue
		}
		// "TRF FROM ADA OPAY" is a customer's own bank: only a line that
		// says it is a payout is offered as one.
		offered = offered || paysOut || !g.bank
		certain = certain || paysOut && !g.bank
	}
	if !offered {
		return nil, nil
	}
	_, room, err := settlementRoom(ctx, tx, tenant, channel, at)
	if err != nil || amount > room {
		return nil, err
	}
	r := recognised(ReasonSettlement, "", "", "The bank's line names a payment company whose sales are already counted")
	r.Certain = certain
	return r, nil
}

// CountedTwice is money said to be Other in words that mean a payout of
// sales, while the log has those sales: income counted a second time.
type CountedTwice struct {
	Count      int   `json:"count"`
	AmountKobo int64 `json:"amount_kobo"`
	// Words are the business's own words for it, each once.
	Words []string `json:"words"`
}

type twice struct {
	id      uuid.UUID
	entry   uuid.UUID
	channel string
	words   string
	note    string
	amount  int64
	at      time.Time
}

// countedTwice are the explanations CountedTwiceTx tells of, oldest money
// first, no more of them than the sales cover. A sale on a terminal, and
// money not in naira, are never a payout of sales (ExplainTx).
func countedTwice(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]twice, error) {
	rows, err := tx.Query(ctx, `SELECT y.id, y.entry_id, e.channel, y.words, y.note, y.amount_kobo, COALESCE(e.occurred_at, e.recorded_at)
		FROM money_entry_reasons y JOIN money_entries e ON e.id = y.entry_id
		WHERE y.tenant_id = $1 AND y.reason = 'other' AND y.undoes IS NULL AND NOT EXISTS (SELECT 1 FROM money_entry_reasons u WHERE u.undoes = y.id)
		  AND e.kind <> 'pos_sale' AND e.currency = 'NGN'
		  AND y.created_at > COALESCE((SELECT s.settlements_reviewed_at FROM money_in_settings s WHERE s.tenant_id = $1), '-infinity')
		ORDER BY COALESCE(e.occurred_at, e.recorded_at), y.id LIMIT 1000`, tenant)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (twice, error) {
		var x twice
		return x, r.Scan(&x.id, &x.entry, &x.channel, &x.words, &x.note, &x.amount, &x.at)
	})
	if err != nil {
		return nil, err
	}
	list = slices.DeleteFunc(list, func(x twice) bool { return !SaysSettlement(x.words) })
	if len(list) == 0 {
		return nil, nil
	}
	in := make([]landed, len(list))
	for i, x := range list {
		in[i] = landed{x.channel, x.at}
	}
	rooms, err := settlementRooms(ctx, tx, tenant, in)
	if err != nil {
		return nil, err
	}
	var out []twice
	var taken int64
	for i, x := range list {
		if x.amount > rooms[i].room-taken {
			continue
		}
		taken += x.amount
		out = append(out, x)
	}
	return out, nil
}

// CountedTwiceTx is what to ask the business about; nil for nothing.
func CountedTwiceTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (*CountedTwice, error) {
	list, err := countedTwice(ctx, tx, tenant)
	if err != nil || len(list) == 0 {
		return nil, err
	}
	out := &CountedTwice{Count: len(list), Words: []string{}}
	seen := map[string]bool{}
	for _, x := range list {
		out.AmountKobo += x.amount
		if k := foldWords(x.words); !seen[k] {
			seen[k] = true
			out.Words = append(out.Words, x.words)
		}
	}
	return out, nil
}

// ReviewCountedTwiceTx answers it. payouts: each was a payout of sales
// already counted, so what was said is undone and said again as that, one
// at a time in the record. One that cannot be (its money went back since)
// stays as it was and does not stop the others. Not payouts: they stay
// income. Either way they are not asked about again.
func ReviewCountedTwiceTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, payouts bool, by string, now time.Time) (CountedTwice, error) {
	out := CountedTwice{Words: []string{}}
	if err := lockSettlements(ctx, tx, tenant); err != nil {
		return out, err
	}
	if payouts {
		list, err := countedTwice(ctx, tx, tenant)
		if err != nil {
			return out, err
		}
		for _, x := range list {
			note := x.words
			if x.note != "" && len([]rune(note+": "+x.note)) <= MaxNote {
				note += ": " + x.note
			}
			err := pgx.BeginFunc(ctx, tx, func(tx pgx.Tx) error {
				if _, err := UndoExplanationTx(ctx, tx, tenant, x.id, by, now); err != nil {
					return err
				}
				_, err := ExplainTx(ctx, tx, tenant, x.entry, Explain{Reason: ReasonSettlement, Note: note, AmountKobo: x.amount, fits: true}, by, now)
				return err
			})
			var no *Refusal
			if errors.As(err, &no) {
				continue
			}
			if err != nil {
				return out, err
			}
			out.Count++
			out.AmountKobo += x.amount
		}
	}
	_, err := tx.Exec(ctx, `INSERT INTO money_in_settings (tenant_id, settlements_reviewed_at, updated_by, updated_at) VALUES ($1, $2, $3, $2)
		ON CONFLICT (tenant_id) DO UPDATE SET settlements_reviewed_at = $2`, tenant, now, by)
	return out, err
}
