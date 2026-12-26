package settlements

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lookback"
	"github.com/israel-duff/taskiem/engine/moneylog"
)

// Companies whose terminals pay each sale into the business's own account
// with them (docs/spec/reconciliation-plan.md §3.3, "the provider is the
// bank"): there is no payout. A day of sales, its charges and what reached
// that account are read from the money log.

// Direct is each such company's name, by its connector.
var Direct = map[string]string{"opay_business": "OPay", "moniepoint_pos": "Moniepoint"}

func directIDs() []string {
	ids := make([]string, 0, len(Direct))
	for id := range Direct {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// Day is what a company's terminals took in one day (in Lagos).
type Day struct {
	Day     string `json:"day"` // 2026-12-23
	Channel string `json:"channel"`
	Name    string `json:"name"` // OPay
	// Sales and SalesKobo are what customers paid; Withdrawals and
	// WithdrawnKobo what they withdrew in cash, which is paid into the
	// account too.
	Sales         int   `json:"sales"`
	SalesKobo     int64 `json:"sales_kobo"`
	Withdrawals   int   `json:"withdrawals"`
	WithdrawnKobo int64 `json:"withdrawn_kobo"`
	// FeeKobo are the charges and TakenKobo what else was taken off, where
	// the company says; ReachedKobo what reached the account. Untold are
	// those it gave neither a charge nor an amount for: they are in
	// ReachedKobo whole.
	FeeKobo     int64 `json:"fee_kobo"`
	TakenKobo   int64 `json:"taken_kobo"`
	ReachedKobo int64 `json:"reached_kobo"`
	Untold      int   `json:"untold"`
	// Pending are those not finished; Missing those the business said did
	// not reach it.
	Pending int `json:"pending"`
	Missing int `json:"missing"`
}

// Sale is one sale or withdrawal on a terminal.
type Sale struct {
	EntryID   uuid.UUID `json:"entry_id"`
	Channel   string    `json:"channel"`
	Name      string    `json:"name"`
	Kind      string    `json:"kind"`   // pos_sale or pos_withdrawal
	Status    string    `json:"status"` // settled or pending
	Reference string    `json:"reference"`
	Terminal  *string   `json:"terminal,omitempty"`
	// TerminalName is what the business calls it.
	TerminalName *string    `json:"terminal_name,omitempty"`
	Method       *string    `json:"method,omitempty"`
	AmountKobo   int64      `json:"amount_kobo"`
	FeeKobo      *int64     `json:"fee_kobo,omitempty"`
	ReachedKobo  *int64     `json:"reached_kobo,omitempty"` // where the company says
	OccurredAt   time.Time  `json:"occurred_at"`
	MissingAt    *time.Time `json:"missing_at,omitempty"`
	MissingBy    *string    `json:"missing_by,omitempty"`
}

// terminalSales are the sales and withdrawals on such terminals ($1 the
// tenant) that only, a condition on the entry f, asks for, each once: a
// company reports one as pending and then as settled, each an entry of its
// own, and what the later one says is taken first. One reversed or declined
// is not here; one reversed in part is what is left.
func terminalSales(only string) string {
	return `SELECT m.id, m.channel, m.kind, m.status, m.reference, m.terminal, m.method, m.amount_kobo - b.back AS amount_kobo, m.fee_kobo,
		CASE WHEN COALESCE(m.settled_kobo, m.fee_kobo) IS NOT NULL THEN GREATEST(COALESCE(m.settled_kobo, m.amount_kobo - m.fee_kobo) - b.back, 0) END AS reached_kobo, m.at, x.missing_at, x.missing_by
	FROM (
		SELECT DISTINCT ON (f.channel, f.kind, f.reference) f.id, f.channel, f.kind, e.status, f.reference, COALESCE(e.amount_kobo, f.amount_kobo) AS amount_kobo,
			COALESCE(` + terminalOf("e") + `, ` + terminalOf("f") + `) AS terminal, COALESCE(NULLIF(e.method, 'other'), NULLIF(f.method, 'other'), e.method, f.method) AS method,
			COALESCE(e.fee_kobo, f.fee_kobo) AS fee_kobo, COALESCE(e.settled_kobo, CASE WHEN f.status <> 'pending' THEN f.settled_kobo END) AS settled_kobo,
			` + entryAt + ` AS at
		  FROM money_entries f JOIN LATERAL (
			SELECT c.status, c.amount_kobo, c.fee_kobo, c.settled_kobo, c.terminal, c.note, c.method FROM money_entries c WHERE c.tenant_id = f.tenant_id AND (c.id = f.id OR c.corrects = f.id)
			 ORDER BY c.recorded_at DESC, c.id DESC LIMIT 1) e ON true
		 WHERE ` + onTerminal + ` AND ` + only + `
		 ORDER BY f.channel, f.kind, f.reference, CASE e.status WHEN 'reversed' THEN 0 WHEN 'settled' THEN 1 WHEN 'failed' THEN 2 ELSE 3 END, f.recorded_at
	) m CROSS JOIN LATERAL (SELECT taskiem_money_entry_reversed(m.id) AS back) b
	LEFT JOIN money_sale_missing x ON x.tenant_id = $1 AND x.entry_id = m.id
	WHERE m.status IN ('settled', 'pending') AND m.amount_kobo - b.back > 0`
}

// terminalOf is an entry's terminal: one written before it was kept by
// itself has it in its note.
func terminalOf(e string) string {
	return `COALESCE(` + e + `.terminal, substring(` + e + `.note FROM '^Terminal (.+)$'))`
}

const (
	entryAt   = `COALESCE(f.occurred_at, f.recorded_at)`
	lagosDate = `(s.at AT TIME ZONE 'Africa/Lagos')::date`
	// aroundDays are the entries near the days asked about ($2 to $3):
	// a sale's notices come within days of each other.
	aroundDays = entryAt + ` >= ($2::date - 7) AND ` + entryAt + ` < ($3::date + 8)`
)

// onTerminal is a sale or a withdrawal f on such a terminal.
var onTerminal = `f.tenant_id = $1 AND f.corrects IS NULL AND f.kind IN ('pos_sale', 'pos_withdrawal') AND f.currency = 'NGN'
	AND split_part(f.channel, '/', 1) IN ('` + strings.Join(directIDs(), "', '") + `')`

// heardOf is any notice f of a sale or a withdrawal, not only its first: a
// company may name the terminal in a later one.
const heardOf = `f.kind IN ('pos_sale', 'pos_withdrawal')`

// names gives a channel its company's name, and the connection's own where
// the business has two with one company.
func names(channels []string) map[string]string {
	seen := map[string]int{}
	for _, c := range channels {
		id, _, _ := strings.Cut(c, "/")
		seen[id]++
	}
	out := map[string]string{}
	for _, c := range channels {
		id, conn, _ := strings.Cut(c, "/")
		out[c] = Direct[id]
		if seen[id] > 1 {
			out[c] += " (" + conn + ")"
		}
	}
	return out
}

// channelNames are the business's terminal companies, by channel.
func channelNames(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (map[string]string, error) {
	rows, err := tx.Query(ctx, `SELECT DISTINCT f.channel FROM money_entries f WHERE `+onTerminal, tenant)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowTo[string])
	return names(list), err
}

// Days are the business's days of sales on such terminals, newest first,
// limit days at a time, before the day before when given ("2026-12-23").
// next is what to give as before for the older ones, empty when there are
// none.
func Days(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, before string, limit int) (out []Day, next string, err error) {
	called, err := channelNames(ctx, tx, tenant)
	if err != nil || len(called) == 0 {
		return nil, "", err
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT to_char(`+entryAt+` AT TIME ZONE 'Africa/Lagos', 'YYYY-MM-DD') AS day FROM money_entries f
		WHERE `+onTerminal+` AND f.status IN ('settled', 'pending') AND ($2 = '' OR (`+entryAt+` AT TIME ZONE 'Africa/Lagos')::date < NULLIF($2, '')::date)
		ORDER BY 1 DESC LIMIT $3`, tenant, before, limit+1)
	if err != nil {
		return nil, "", err
	}
	days, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil || len(days) == 0 {
		return nil, "", err
	}
	if len(days) > limit {
		days = days[:limit]
		next = days[limit-1]
	}
	out, err = addUp(ctx, tx, tenant, called, days[len(days)-1], days[0])
	return out, next, err
}

// DayOf is one day of one channel; pgx.ErrNoRows when it had no sale.
func DayOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, channel, day string) (Day, error) {
	called, err := channelNames(ctx, tx, tenant)
	if err != nil {
		return Day{}, err
	}
	list, err := addUp(ctx, tx, tenant, called, day, day)
	for _, d := range list {
		if d.Channel == channel {
			return d, err
		}
	}
	if err == nil {
		err = pgx.ErrNoRows
	}
	return Day{}, err
}

// addUp adds up the days from the first to the last.
func addUp(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, called map[string]string, first, last string) ([]Day, error) {
	rows, err := tx.Query(ctx, `SELECT to_char(`+lagosDate+`, 'YYYY-MM-DD'), s.channel, (count(*) FILTER (WHERE s.status = 'settled' AND s.kind = 'pos_sale'))::int,
			COALESCE(sum(s.amount_kobo) FILTER (WHERE s.status = 'settled' AND s.kind = 'pos_sale'), 0)::bigint,
			(count(*) FILTER (WHERE s.status = 'settled' AND s.kind = 'pos_withdrawal'))::int,
			COALESCE(sum(s.amount_kobo) FILTER (WHERE s.status = 'settled' AND s.kind = 'pos_withdrawal'), 0)::bigint,
			COALESCE(sum(s.fee_kobo) FILTER (WHERE s.status = 'settled'), 0)::bigint,
			COALESCE(sum(GREATEST(s.amount_kobo - COALESCE(s.fee_kobo, 0) - s.reached_kobo, 0)) FILTER (WHERE s.status = 'settled'), 0)::bigint,
			COALESCE(sum(COALESCE(s.reached_kobo, s.amount_kobo)) FILTER (WHERE s.status = 'settled'), 0)::bigint,
			(count(*) FILTER (WHERE s.status = 'settled' AND s.reached_kobo IS NULL))::int,
			(count(*) FILTER (WHERE s.status = 'pending'))::int, (count(s.missing_at) FILTER (WHERE s.status = 'settled'))::int
		FROM (`+terminalSales(aroundDays)+`) s WHERE `+lagosDate+` BETWEEN $2::date AND $3::date
		GROUP BY `+lagosDate+`, s.channel ORDER BY 1 DESC, s.channel`, tenant, first, last)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Day, error) {
		var d Day
		err := r.Scan(&d.Day, &d.Channel, &d.Sales, &d.SalesKobo, &d.Withdrawals, &d.WithdrawnKobo, &d.FeeKobo, &d.TakenKobo, &d.ReachedKobo, &d.Untold, &d.Pending, &d.Missing)
		d.Name = called[d.Channel]
		return d, err
	})
}

// SalesOn are one day's sales on a channel's terminals, newest first, the
// first 500.
func SalesOn(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, channel, day string) ([]Sale, error) {
	return sales(ctx, tx, tenant, aroundDays+` AND f.channel = $4`, lagosDate+` = $2::date`, day, day, channel)
}

// SaleOf is one sale by its entry; pgx.ErrNoRows when the business has no
// such sale on such a terminal, or it did not go through.
func SaleOf(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID) (Sale, error) {
	list, err := sales(ctx, tx, tenant, `(f.channel, f.reference) = (SELECT o.channel, o.reference FROM money_entries o WHERE o.tenant_id = $1 AND o.id = $2)`, `s.id = $2`, entry)
	if err == nil && len(list) == 0 {
		err = pgx.ErrNoRows
	}
	if err != nil {
		return Sale{}, err
	}
	return list[0], nil
}

func sales(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, only, where string, args ...any) ([]Sale, error) {
	called, err := channelNames(ctx, tx, tenant)
	if err != nil || len(called) == 0 {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT s.id, s.channel, s.kind, s.status, s.reference, s.terminal, t.name, s.method, s.amount_kobo, s.fee_kobo, s.reached_kobo, s.at, s.missing_at, s.missing_by
		FROM (`+terminalSales(only)+`) s LEFT JOIN money_terminals t ON t.tenant_id = $1 AND t.channel = s.channel AND t.terminal = s.terminal
		WHERE `+where+` ORDER BY s.at DESC, s.id LIMIT 500`, append([]any{tenant}, args...)...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Sale, error) {
		var s Sale
		err := r.Scan(&s.EntryID, &s.Channel, &s.Kind, &s.Status, &s.Reference, &s.Terminal, &s.TerminalName, &s.Method, &s.AmountKobo, &s.FeeKobo, &s.ReachedKobo,
			&s.OccurredAt, &s.MissingAt, &s.MissingBy)
		s.Name = called[s.Channel]
		return s, err
	})
}

// SaySaleMissing keeps that a sale the company says was paid did not reach
// the business's account with it, or takes it back.
func SaySaleMissing(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID, missing bool, by string, now time.Time) error {
	if !missing {
		_, err := tx.Exec(ctx, `DELETE FROM money_sale_missing WHERE tenant_id = $1 AND entry_id = $2`, tenant, entry)
		return err
	}
	s, err := SaleOf(ctx, tx, tenant, entry)
	if err != nil {
		return err
	}
	if s.Status != "settled" {
		return ErrNotPaid
	}
	_, err = tx.Exec(ctx, `INSERT INTO money_sale_missing (tenant_id, entry_id, missing_at, missing_by) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`, tenant, entry, now, by)
	return err
}

// MissingSQL are the sales ($1 the tenant) said not to have reached the
// account and not reversed since: entry_id, missing_at, name, reference,
// at, kobo.
var MissingSQL = `SELECT s.id AS entry_id, s.missing_at, CASE split_part(s.channel, '/', 1) ` + whenNamed() + ` END AS name, s.reference, s.at, COALESCE(s.reached_kobo, s.amount_kobo) AS kobo
	FROM (` + terminalSales(`f.reference IN (SELECT o.reference FROM money_sale_missing y JOIN money_entries o ON o.id = y.entry_id WHERE y.tenant_id = $1)`) + `) s WHERE s.missing_at IS NOT NULL AND s.status = 'settled'`

func whenNamed() string {
	var b strings.Builder
	for _, id := range directIDs() {
		fmt.Fprintf(&b, "WHEN '%s' THEN '%s' ", id, Direct[id])
	}
	return b.String()
}

// TerminalSources are the terminal companies whose sales are asked for
// again, with when each last answered and the terminals in use it did not
// answer for whole, three times running.
func TerminalSources(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Source, error) {
	called, err := channelNames(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT r.channel, '', r.last_ok_at, r.failures >= 3 AND `+Connected("r")+`, 0, COALESCE((
			SELECT array_agg(COALESCE(t.name, 'Terminal ' || x.terminal) ORDER BY COALESCE(t.name, x.terminal)) FROM money_terminal_reads x
			  LEFT JOIN money_terminals t ON t.tenant_id = x.tenant_id AND t.channel = x.channel AND t.terminal = x.terminal
			 WHERE x.tenant_id = r.tenant_id AND x.channel = r.channel AND x.failures >= 3 AND `+Connected("r")+` AND EXISTS (SELECT 1 FROM money_entries f WHERE `+heardOf+`
			   AND f.tenant_id = x.tenant_id AND f.channel = x.channel AND `+terminalOf("f")+` = x.terminal AND `+entryAt+` > now() - interval '`+hours(inUse)+`')), '{}'), `+Connected("r")+`
		FROM money_settlement_reads r WHERE r.tenant_id = $1 AND split_part(r.channel, '/', 1) = ANY ($2) AND `+listedSource+` ORDER BY r.channel`,
		tenant, directIDs())
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Source])
	out := list[:0]
	for _, s := range list {
		if s.Name = called[s.Channel]; s.Name != "" { // no sale heard yet: nothing to read
			out = append(out, s)
		}
	}
	return out, err
}

const (
	// salesBack is how far back the first look asks for a terminal's
	// sales, never before the business connected the company.
	salesBack = 28 * 24 * time.Hour
	// salesWindow is the most asked for at once: OPay answers seven days.
	salesWindow = 6 * 24 * time.Hour
	// salesAgain is how much of what was read is asked for again: the days
	// in which a sale is looked at once more (askAgain).
	salesAgain = 5 * 24 * time.Hour
	// inUse is how lately a terminal took a sale for one that cannot be
	// read to be a failure: one handed back is not.
	inUse = 14 * 24 * time.Hour
	// perChannel bounds the terminals read, the latest used first.
	perChannel = 100
	// askMost bounds the sales of one terminal asked about by themselves.
	askMost = 200
)

// lookedAt are the ages at which a sale is looked at again, for the
// company to have taken it back without a notice reaching us.
var lookedAt = [2]time.Duration{24 * time.Hour, 4 * 24 * time.Hour}

// readSales asks a company for its terminals' sales and records those the
// money log does not have, as the company's notice would have been: heard
// later too, it is one sale. Only terminals the log has heard of can be
// asked about. Each is read, and fails, by itself: the company is failing
// only when none in use can be read.
func (r *Reader) readSales(ctx context.Context, tenant uuid.UUID, channel string, rail invoicing.Rail, now time.Time) error {
	if r.Log == nil {
		return nil
	}
	type terminal struct {
		Serial string
		Last   time.Time
		OK     *time.Time // until when its sales are read
	}
	var list []terminal
	first := now.Add(-salesBack)
	id, conn, _ := strings.Cut(channel, "/")
	if err := db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var made *time.Time
		if err := tx.QueryRow(ctx, `SELECT min(created_at) FROM connections WHERE tenant_id = $1 AND environment = 'prod' AND connector = $2 AND name = $3`, tenant, id, conn).Scan(&made); err != nil {
			return err
		}
		if made != nil && made.After(first) {
			first = *made
		}
		rows, err := tx.Query(ctx, `SELECT m.terminal, m.last, x.last_ok_at FROM (
				SELECT `+terminalOf("f")+` AS terminal, max(`+entryAt+`) AS last FROM money_entries f WHERE f.tenant_id = $1 AND f.channel = $2
				   AND `+heardOf+` GROUP BY 1) m
			LEFT JOIN money_terminal_reads x ON x.tenant_id = $1 AND x.channel = $2 AND x.terminal = m.terminal
			WHERE length(m.terminal) BETWEEN 1 AND 100 ORDER BY m.last DESC, m.terminal LIMIT $3`, tenant, channel, perChannel)
		if err != nil {
			return err
		}
		list, err = pgx.CollectRows(rows, pgx.RowToStructByPos[terminal])
		return err
	}); err != nil {
		return err
	}
	var missed, takenBack, used, bad int
	var failed error
	for _, t := range list {
		since := first
		if t.OK != nil && t.OK.Add(-salesAgain).After(since) {
			since = t.OK.Add(-salesAgain)
		}
		got, err := r.readTerminal(ctx, tenant, channel, rail, t.Serial, since, now)
		if err == nil && t.OK != nil {
			var n int
			n, err = r.askAgain(ctx, tenant, channel, rail, t.Serial, got.listed, *t.OK, now)
			takenBack += n
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if t.OK != nil { // the first look also finds what came before the notices were set up
			missed += got.missed
		}
		if err := r.readOne(ctx, tenant, channel, t.Serial, now, err, got.full); err != nil {
			return err
		}
		lately := now.Sub(t.Last) < inUse
		if lately {
			used++
		}
		if err == nil && got.full == nil {
			continue
		}
		r.log().Info("settlements: a terminal's sales cannot all be read", "tenant", tenant, "channel", channel, "terminal", t.Serial, "in_use", lately, "err", errors.Join(err, got.full))
		if err != nil && lately {
			bad++
			failed = errors.Join(failed, fmt.Errorf("terminal %s: %w", t.Serial, err))
		}
	}
	if missed+takenBack > 0 {
		if err := r.tellMissed(ctx, tenant, channel, missed, takenBack, now); err != nil {
			return errors.Join(failed, err)
		}
	}
	if bad == 0 || bad < used {
		return nil
	}
	return failed
}

// readOne keeps how a terminal's read went: failed, it is read again from
// where it was; full, some of a day could not be had, and asking again
// brings no more.
func (r *Reader) readOne(ctx context.Context, tenant uuid.UUID, channel, serial string, now time.Time, failed, full error) error {
	ok := &now
	if failed != nil {
		ok = nil
	}
	var why *string
	if err := errors.Join(failed, full); err != nil {
		s := cut(err.Error(), 500)
		why = &s
	}
	return db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO money_terminal_reads AS x (tenant_id, channel, terminal, last_ok_at, failures, last_error) VALUES ($1, $2, $3, $4, CASE WHEN $5::text IS NULL THEN 0 ELSE 1 END, $5)
			ON CONFLICT (tenant_id, channel, terminal) DO UPDATE SET last_ok_at = COALESCE($4, x.last_ok_at), failures = CASE WHEN $5::text IS NULL THEN 0 ELSE x.failures + 1 END, last_error = $5`,
			tenant, channel, serial, ok, why)
		return err
	})
}

// terminalRead is what a read of one terminal found: the sales no notice
// brought, the references of all it listed, and the days it had too many
// sales on for one read, when there were any.
type terminalRead struct {
	missed int
	listed map[string]bool
	full   error
}

// readTerminal records one terminal's sales. A stretch with more sales
// than one read holds is asked for again a day (in Lagos) at a time.
func (r *Reader) readTerminal(ctx context.Context, tenant uuid.UUID, channel string, rail invoicing.Rail, serial string, since, now time.Time) (got terminalRead, err error) {
	got.listed = map[string]bool{}
	daily := false
	for from := since; from.Before(now); {
		to := from.Add(salesWindow)
		if daily {
			y, m, d := from.In(lagos).Date()
			to = time.Date(y, m, d+1, 0, 0, 0, 0, lagos).Add(-time.Second)
		}
		if to.After(now) {
			to = now
		}
		n, truncated, err := r.readWindow(ctx, tenant, channel, rail, serial, since, from, to, now, got.listed)
		got.missed += n
		if err != nil {
			return got, err
		}
		if truncated && !daily {
			daily = true
			continue
		}
		if truncated {
			got.full = errors.Join(got.full, fmt.Errorf("%s had more sales on %s than one read holds", rail.Name, from.In(lagos).Format(time.DateOnly)))
		}
		from = to.Add(time.Second)
	}
	return got, nil
}

// askAgain finds the sales a company took back without a notice reaching
// us. Its list has only sales that stand, so one the log has as paid that
// the list does not is asked about by itself, a day and four days after it
// was made (lookedAt), where the company answers for one (get_sale). One it
// no longer says was paid is recorded as taken back, as its notice would
// have been; an answer that does not say so changes nothing.
func (r *Reader) askAgain(ctx context.Context, tenant uuid.UUID, channel string, rail invoicing.Rail, serial string, listed map[string]bool, last, now time.Time) (takenBack int, err error) {
	if !rail.Maps(capSale) {
		return 0, nil
	}
	type sale struct {
		Kind, Reference string
		Kobo            int64
		At              time.Time
	}
	var list []sale
	if err := db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT s.kind, s.reference, s.amount_kobo, s.at FROM (`+terminalSales(`f.channel = $2 AND `+entryAt+` > $4::timestamptz - interval '7 days'`)+`) s
			WHERE s.status = 'settled' AND s.terminal = $3 AND (s.at > $4 AND s.at <= $5 OR s.at > $6 AND s.at <= $7) AND s.reference <> ALL ($8)
			ORDER BY s.at LIMIT $9`, tenant, channel, serial, last.Add(-lookedAt[1]), now.Add(-lookedAt[1]), last.Add(-lookedAt[0]), now.Add(-lookedAt[0]),
			slices.AppendSeq([]string{}, maps.Keys(listed)), askMost)
		if err != nil {
			return err
		}
		list, err = pgx.CollectRows(rows, pgx.RowToStructByPos[sale])
		return err
	}); err != nil {
		return 0, err
	}
	unanswered := 0
	for _, s := range list {
		out, err := r.Rails.Call(ctx, tenant, rail, capSale, map[string]any{"reference": s.Reference},
			effects.KeyInput{TenantID: tenant.String(), Seed: "settlements", StepID: channel + "/" + s.Reference})
		if ctx.Err() != nil {
			return takenBack, ctx.Err()
		}
		if err != nil {
			// One sale it cannot say anything of does not hold up the rest.
			r.log().Info("settlements: a sale cannot be asked about", "tenant", tenant, "channel", channel, "reference", s.Reference, "err", err)
			if unanswered++; effects.Classify(err) != effects.KindFatal && unanswered >= unansweredMost {
				return takenBack, err
			}
			continue
		}
		unanswered = 0
		one, _ := out["sale"].(map[string]any)
		status, _ := one["status"].(string)
		if ref, _ := one["reference"].(string); ref != s.Reference || status != "reversed" && status != "declined" {
			continue
		}
		event := "pos.sale"
		if s.Kind == "pos_withdrawal" {
			event = "pos.withdrawal"
		}
		e, ok := moneylog.FromEvent(channel, event, map[string]any{"reference": s.Reference, "amount_kobo": s.Kobo, "status": "reversed", "terminal": serial,
			"occurred_at": s.At.UTC().Format(time.RFC3339)})
		if !ok {
			continue
		}
		e.Source = "lookup"
		if err := db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			_, fresh, err := r.Log.RecordTx(ctx, tx, tenant, e)
			if err == nil && fresh {
				takenBack++
			}
			return err
		}); err != nil {
			return takenBack, err
		}
	}
	return takenBack, nil
}

// readWindow asks for a terminal's sales from from to to, and records them.
func (r *Reader) readWindow(ctx context.Context, tenant uuid.UUID, channel string, rail invoicing.Rail, serial string, since, from, to, now time.Time, listed map[string]bool) (missed int, truncated bool, err error) {
	out, err := r.Rails.Call(ctx, tenant, rail, capSales, map[string]any{"terminal": serial, "since": from.UTC().Format(time.RFC3339), "until": to.UTC().Format(time.RFC3339)},
		effects.KeyInput{TenantID: tenant.String(), Seed: "settlements", StepID: channel + "/" + serial})
	if err != nil {
		return 0, false, err
	}
	err = db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		missed = 0
		for _, s := range items(out["sales"]) {
			if t, _ := s["terminal"].(string); t == "" {
				s["terminal"] = serial
			}
			e, ok := moneylog.FromEvent(channel, "pos.sale", s)
			listed[e.Reference] = true
			if !ok || e.Status == "pending" || e.OccurredAt != nil && e.OccurredAt.Before(since) {
				continue // not finished, or its day is asked for whole
			}
			e.Source = "lookup"
			_, fresh, err := r.Log.RecordTx(ctx, tx, tenant, e)
			if err != nil {
				return err
			}
			if fresh && e.Status == "settled" && (e.OccurredAt == nil || now.Sub(*e.OccurredAt) >= lookback.Late) {
				missed++
			}
		}
		return nil
	})
	truncated, _ = out["truncated"].(bool)
	return missed, truncated, err
}

// tellMissed tells the owners, once a day, of what no notice brought: n
// sales, and sales the company took back.
func (r *Reader) tellMissed(ctx context.Context, tenant uuid.UUID, channel string, n, takenBack int, now time.Time) error {
	id, _, _ := strings.Cut(channel, "/")
	name := Direct[id]
	if name == "" {
		name = id
	}
	sales := func(n int) string {
		if n == 1 {
			return "1 sale"
		}
		return fmt.Sprintf("%d sales", n)
	}
	title, what := name+" did not tell Taskiem of some sales", fmt.Sprintf("Taskiem asked %s for your terminals' sales and found %s it was never told about, now in your records.", name, sales(n))
	if takenBack > 0 {
		back := fmt.Sprintf("%s says %s no longer went through, though it was never told so, and your records now say it too.", name, sales(takenBack))
		if n == 0 {
			title, what = name+" took back "+sales(takenBack), back
		} else {
			what += " " + back
		}
	}
	return db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := alerts.TellOwners(ctx, tx, tenant, alerts.Alert{Kind: lookback.AlertWebhookMissed, Dedup: channel + ":" + now.In(lagos).Format(time.DateOnly),
			Title: title,
			Body:  what + fmt.Sprintf(" If this keeps happening, check the address for sales in %s's settings (Connections, then the connection's page).", name),
			Link:  "/money/payouts", Detail: map[string]any{"channel": channel, "missed": n, "taken_back": takenBack}})
		return err
	})
}
