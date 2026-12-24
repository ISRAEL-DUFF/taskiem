package settlements

import (
	"context"
	"errors"
	"fmt"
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
// own. One reversed or declined is not here; one reversed in part is what
// is left.
func terminalSales(only string) string {
	return `SELECT m.id, m.channel, m.kind, m.status, m.reference, m.terminal, m.method, m.amount_kobo - b.back AS amount_kobo, m.fee_kobo,
		CASE WHEN COALESCE(m.settled_kobo, m.fee_kobo) IS NOT NULL THEN GREATEST(COALESCE(m.settled_kobo, m.amount_kobo - m.fee_kobo) - b.back, 0) END AS reached_kobo, m.at, x.missing_at, x.missing_by
	FROM (
		SELECT DISTINCT ON (f.channel, f.kind, f.reference) f.id, f.channel, f.kind, e.status, f.reference, COALESCE(e.amount_kobo, f.amount_kobo) AS amount_kobo,
			COALESCE(f.terminal, substring(f.note FROM '^Terminal (.+)$')) AS terminal, f.method, COALESCE(e.fee_kobo, f.fee_kobo) AS fee_kobo, f.settled_kobo,
			` + entryAt + ` AS at
		  FROM money_entries f JOIN LATERAL (
			SELECT c.status, c.amount_kobo, c.fee_kobo FROM money_entries c WHERE c.tenant_id = f.tenant_id AND (c.id = f.id OR c.corrects = f.id)
			 ORDER BY c.recorded_at DESC, c.id DESC LIMIT 1) e ON true
		 WHERE ` + onTerminal + ` AND ` + only + `
		 ORDER BY f.channel, f.kind, f.reference, CASE e.status WHEN 'reversed' THEN 0 WHEN 'settled' THEN 1 WHEN 'failed' THEN 2 ELSE 3 END, f.recorded_at
	) m CROSS JOIN LATERAL (SELECT taskiem_money_entry_reversed(m.id) AS back) b
	LEFT JOIN money_sale_missing x ON x.tenant_id = $1 AND x.entry_id = m.id
	WHERE m.status IN ('settled', 'pending') AND m.amount_kobo - b.back > 0`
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
// again, with when each last answered.
func TerminalSources(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Source, error) {
	called, err := channelNames(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT channel, '', last_ok_at, failures >= 3 FROM money_settlement_reads WHERE tenant_id = $1 AND split_part(channel, '/', 1) = ANY ($2) ORDER BY channel`,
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
	// salesAgain is how much of what was read is asked for again.
	salesAgain = 48 * time.Hour
	// inUse is how lately a terminal took a sale for one that cannot be
	// read to be a failure: one handed back is not.
	inUse = 14 * 24 * time.Hour
	// perChannel bounds the terminals read, the latest used first.
	perChannel = 100
)

// readSales asks a company for its terminals' sales and records those the
// money log does not have, as the company's notice would have been: heard
// later too, it is one sale. Only terminals the log has heard of can be
// asked about.
func (r *Reader) readSales(ctx context.Context, tenant uuid.UUID, channel string, rail invoicing.Rail, now time.Time) error {
	if r.Log == nil {
		return nil
	}
	type terminal struct {
		Serial string
		Last   time.Time
	}
	var list []terminal
	var ok *time.Time
	since := now.Add(-salesBack)
	id, conn, _ := strings.Cut(channel, "/")
	if err := db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT last_ok_at FROM money_settlement_reads WHERE tenant_id = $1 AND channel = $2`, tenant, channel).Scan(&ok); err != nil {
			return err
		}
		var made *time.Time
		if err := tx.QueryRow(ctx, `SELECT min(created_at) FROM connections WHERE tenant_id = $1 AND environment = 'prod' AND connector = $2 AND name = $3`, tenant, id, conn).Scan(&made); err != nil {
			return err
		}
		if made != nil && made.After(since) {
			since = *made
		}
		rows, err := tx.Query(ctx, `SELECT terminal, max(COALESCE(occurred_at, recorded_at)) FROM money_entries WHERE tenant_id = $1 AND channel = $2
			AND kind IN ('pos_sale', 'pos_withdrawal') AND terminal IS NOT NULL GROUP BY terminal ORDER BY 2 DESC LIMIT $3`, tenant, channel, perChannel)
		if err != nil {
			return err
		}
		list, err = pgx.CollectRows(rows, pgx.RowToStructByPos[terminal])
		return err
	}); err != nil {
		return err
	}
	if ok != nil && ok.Add(-salesAgain).After(since) {
		since = ok.Add(-salesAgain)
	}
	missed := 0
	var failed error
	for _, t := range list {
		n, err := r.readTerminal(ctx, tenant, channel, rail, t.Serial, since, now)
		missed += n
		if err == nil {
			continue
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if now.Sub(t.Last) < inUse {
			failed = errors.Join(failed, fmt.Errorf("terminal %s: %w", t.Serial, err))
		} else {
			r.log().Info("settlements: a terminal not used lately cannot be read", "tenant", tenant, "channel", channel, "terminal", t.Serial, "err", err)
		}
	}
	// The first look also finds what came before the notices were set up.
	if missed > 0 && ok != nil {
		if err := r.tellMissed(ctx, tenant, channel, missed, now); err != nil {
			return errors.Join(failed, err)
		}
	}
	return failed
}

// readTerminal records one terminal's sales; missed are those its notices
// should have brought. A stretch with more sales than one read holds is
// asked for again a day (in Lagos) at a time.
func (r *Reader) readTerminal(ctx context.Context, tenant uuid.UUID, channel string, rail invoicing.Rail, serial string, since, now time.Time) (missed int, err error) {
	var full error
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
		n, truncated, err := r.readWindow(ctx, tenant, channel, rail, serial, since, from, to, now)
		missed += n
		if err != nil {
			return missed, errors.Join(full, err)
		}
		if truncated && !daily {
			daily = true
			continue
		}
		if truncated {
			full = errors.Join(full, fmt.Errorf("%s had more sales on %s than one read holds", rail.Name, from.In(lagos).Format(time.DateOnly)))
		}
		from = to.Add(time.Second)
	}
	return missed, full
}

// readWindow asks for a terminal's sales from from to to, and records them.
func (r *Reader) readWindow(ctx context.Context, tenant uuid.UUID, channel string, rail invoicing.Rail, serial string, since, from, to, now time.Time) (missed int, truncated bool, err error) {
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
			if !ok || e.OccurredAt != nil && e.OccurredAt.Before(since) {
				continue // its day is asked for whole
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

// tellMissed tells the owners, once a day, of sales no notice brought.
func (r *Reader) tellMissed(ctx context.Context, tenant uuid.UUID, channel string, n int, now time.Time) error {
	id, _, _ := strings.Cut(channel, "/")
	name := Direct[id]
	if name == "" {
		name = id
	}
	sales, them := fmt.Sprintf("%d sales", n), "them"
	if n == 1 {
		sales, them = "1 sale", "it"
	}
	return db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := alerts.TellOwners(ctx, tx, tenant, alerts.Alert{Kind: lookback.AlertWebhookMissed, Dedup: channel + ":" + now.In(lagos).Format(time.DateOnly),
			Title: name + " did not tell Taskiem of some sales",
			Body: fmt.Sprintf("Taskiem asked %s for your terminals' sales and found %s it was never told about. It has added %s to your records. "+
				"If this keeps happening, check the address for sales in %s's settings (Connections, then the connection's page).", name, sales, them, name),
			Link: "/money/payouts", Detail: map[string]any{"channel": channel, "missed": n}})
		return err
	})
}
