package settlements

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ErrNotPaid is a payout said not to have arrived that the company does
// not say it made to the bank.
var ErrNotPaid = errors.New("settlements: the payment company does not say it paid this yet")

// Settlement is one payout to the business's bank.
type Settlement struct {
	ID      uuid.UUID `json:"id"`
	Channel string    `json:"channel"`
	Name    string    `json:"name"`      // the company's: Paystack
	PayID   string    `json:"payout_id"` // its own id for it
	// Status is paid, pending, failed or unknown.
	Status  string `json:"status"`
	NetKobo int64  `json:"net_kobo"`
	// GrossKobo is what customers paid, FeeKobo the charges, TakenKobo
	// what else was taken off (refunds and disputes), where known.
	GrossKobo *int64 `json:"gross_kobo,omitempty"`
	FeeKobo   *int64 `json:"fee_kobo,omitempty"`
	TakenKobo int64  `json:"taken_kobo"`
	Currency  string `json:"currency"`
	// Destination is bank, or balance: the business's balance with the
	// company, not its bank.
	Destination string     `json:"destination"`
	SettledAt   time.Time  `json:"settled_at"`
	Late        bool       `json:"late"`
	MissingAt   *time.Time `json:"missing_at,omitempty"` // the owner said it did not arrive
	MissingBy   *string    `json:"missing_by,omitempty"`
	// Payments are those in it; Unheard those of them the money log does
	// not have, made since Taskiem reads this company.
	Payments int `json:"payments"`
	Unheard  int `json:"unheard"`
	// Listed is whole, or what is missing of its payments: partly, more of
	// them than one read holds; no, the company does not list them when
	// asked.
	Listed string `json:"listed"`
	// SentAgain is a failed payout whose payments are in a later one.
	SentAgain bool `json:"sent_again"`
}

// Held is what a company took for the business and has in no payout yet.
type Held struct {
	Channel  string    `json:"channel"`
	Name     string    `json:"name"`
	Kobo     int64     `json:"kobo"`
	Payments int       `json:"payments"`
	Since    time.Time `json:"since"` // the oldest
}

// Source is a connection whose payouts are read.
type Source struct {
	Channel  string     `json:"channel"`
	Name     string     `json:"name"`
	LastOKAt *time.Time `json:"last_ok_at"`
	Failing  bool       `json:"failing"`
	// Unlisted are the payouts of the last 60 days whose payments are not
	// known whole: a sale that may be in one is not said to be held.
	Unlisted int `json:"unlisted"`
	// Terminals are those whose sales could not all be read lately, as the
	// business calls them (TerminalSources).
	Terminals []string `json:"terminals"`
	// Connected is false once the business disconnected it, or it has to be
	// connected again: what is kept is as of LastOKAt.
	Connected bool `json:"connected"`
}

// Payment is one payment in a payout.
type Payment struct {
	Reference  string     `json:"reference"`
	AmountKobo int64      `json:"amount_kobo"`
	FeeKobo    *int64     `json:"fee_kobo,omitempty"`
	OccurredAt *time.Time `json:"occurred_at,omitempty"`
	EntryID    *uuid.UUID `json:"entry_id,omitempty"` // in the money log
}

// Connected is, in SQL, whether the channel of row is still connected. Of
// one that is not, nothing newer is heard: what it holds, and whether it
// paid what was to come, is not known.
func Connected(row string) string {
	return `EXISTS (SELECT 1 FROM connections k WHERE k.tenant_id = ` + row + `.tenant_id AND k.environment = 'prod' AND k.status = 'active' AND k.connector || '/' || k.name = ` + row + `.channel)`
}

// listedSource is a read r to tell of: connected, or disconnected lately
// and not connected again under another name.
var listedSource = `(` + Connected("r") + ` OR r.last_ok_at > now() - interval '60 days' AND NOT EXISTS (SELECT 1 FROM connections k
	WHERE k.tenant_id = r.tenant_id AND k.environment = 'prod' AND k.status = 'active' AND k.connector = split_part(r.channel, '/', 1)))`

// late is a payout past its day: $2 is the calendar's LateBefore. One the
// company stopped listing, or in words not known, is not said to be late.
var late = `(s.status = 'pending' AND s.net_kobo > 0 AND (s.settled_at AT TIME ZONE 'Africa/Lagos')::date < $2::date AND s.read_at > now() - interval '3 days' AND ` + Connected("s") + `)`

var columns = `s.id, s.channel, COALESCE(NULLIF(r.name, ''), split_part(s.channel, '/', 1)), s.settlement_id,
	CASE WHEN s.status = 'pending' AND NOT ` + Connected("s") + ` THEN 'unknown' ELSE s.status END, s.net_kobo, s.gross_kobo, s.fee_kobo,
	GREATEST(COALESCE(s.gross_kobo - COALESCE(s.fee_kobo, 0) - s.net_kobo, 0), 0), s.currency, s.destination, s.settled_at, ` + late + `, s.missing_at, s.missing_by,
	n.payments, n.unheard, CASE WHEN s.payments_read_at IS NULL AND ` + unlisted + ` THEN 'no' WHEN s.payments_truncated THEN 'partly' ELSE 'whole' END, ` + SentAgain + `
	FROM money_settlements s LEFT JOIN money_settlement_reads r ON r.tenant_id = s.tenant_id AND r.channel = s.channel
	CROSS JOIN LATERAL (SELECT count(*)::int AS payments, (count(*) FILTER (WHERE p.occurred_at >= r.created_at AND ` + EntryOf + ` IS NULL))::int AS unheard
		FROM money_settlement_payments p WHERE p.settlement = s.id) n`

// SentAgain is, in SQL, a failed payout s the company sent again: half its
// payments or more are in a later one now (one refunded since is in none;
// any other left behind is told of by itself, UnpaidSQL). Where the company
// lists none for it, a payout of the same amount in the two weeks after,
// with no payment made since it failed.
const SentAgain = `(s.status = 'failed' AND CASE WHEN s.payments_listed > 0
	THEN (SELECT count(*) FROM money_settlement_payments a WHERE a.settlement = s.id) * 2 <= s.payments_listed
	ELSE EXISTS (SELECT 1 FROM money_settlements l WHERE l.tenant_id = s.tenant_id AND l.channel = s.channel AND l.id <> s.id AND l.status <> 'failed'
	       AND l.currency = s.currency AND l.net_kobo = s.net_kobo AND l.settled_at >= s.settled_at AND l.settled_at < s.settled_at + interval '14 days'
	       AND NOT EXISTS (SELECT 1 FROM money_settlement_payments a WHERE a.settlement = l.id AND a.occurred_at >= s.settled_at)) END)`

// NotSentAgain is, in SQL, a failed payout s known not to be sent again
// yet: its payments, and those of the payouts after it, were asked for.
const NotSentAgain = `(s.status = 'failed' AND (s.payments_read_at IS NOT NULL OR s.payments_failures >= 3) AND NOT ` + SentAgain + `
	AND NOT EXISTS (SELECT 1 FROM money_settlements l WHERE l.tenant_id = s.tenant_id AND l.channel = s.channel AND l.status <> 'failed'
	       AND l.settled_at >= s.settled_at AND l.payments_read_at IS NULL AND l.payments_failures = 0))`

// unlisted is a payout s whose payments are not known whole: more than one
// read holds, or asked for and not given.
const unlisted = `(s.payments_truncated OR s.payments_read_at IS NULL AND s.payments_failures >= 3)`

// EntryOf is, in SQL, the money log's movement for a payment p of a payout: known
// by its reference, or by the credit's own id for one into a customer's
// account number.
const EntryOf = `(SELECT COALESCE(e.corrects, e.id) FROM money_entries e WHERE e.tenant_id = p.tenant_id AND e.channel = p.channel AND e.direction = 'in'
	AND (e.reference = p.reference OR e.credit_id = p.reference) ORDER BY e.recorded_at LIMIT 1)`

func scan(r pgx.CollectableRow) (Settlement, error) {
	var s Settlement
	return s, r.Scan(&s.ID, &s.Channel, &s.Name, &s.PayID, &s.Status, &s.NetKobo, &s.GrossKobo, &s.FeeKobo, &s.TakenKobo, &s.Currency, &s.Destination, &s.SettledAt, &s.Late,
		&s.MissingAt, &s.MissingBy, &s.Payments, &s.Unheard, &s.Listed, &s.SentAgain)
}

// List is the business's payouts, newest first, after the one with id
// before when given; more says there are others.
func List(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, lateBefore time.Time, before *uuid.UUID, limit int) (out []Settlement, more bool, err error) {
	rows, err := tx.Query(ctx, `SELECT `+columns+` WHERE s.tenant_id = $1
		AND ($3::uuid IS NULL OR (s.settled_at, s.id) < (SELECT b.settled_at, b.id FROM money_settlements b WHERE b.tenant_id = $1 AND b.id = $3))
		ORDER BY s.settled_at DESC, s.id DESC LIMIT $4`, tenant, lateBefore, before, limit+1)
	if err != nil {
		return nil, false, err
	}
	if out, err = pgx.CollectRows(rows, scan); err != nil {
		return nil, false, err
	}
	if len(out) > limit {
		return out[:limit], true, nil
	}
	return out, false, nil
}

// Get is one payout with its payments, the first 500; pgx.ErrNoRows when
// the business has no such payout.
func Get(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, lateBefore time.Time) (Settlement, []Payment, error) {
	rows, err := tx.Query(ctx, `SELECT `+columns+` WHERE s.tenant_id = $1 AND s.id = $3`, tenant, lateBefore, id)
	if err != nil {
		return Settlement{}, nil, err
	}
	s, err := pgx.CollectExactlyOneRow(rows, scan)
	if err != nil {
		return s, nil, err
	}
	if rows, err = tx.Query(ctx, `SELECT p.reference, p.amount_kobo, p.fee_kobo, p.occurred_at, `+EntryOf+` FROM money_settlement_payments p
		WHERE p.tenant_id = $1 AND p.settlement = $2 ORDER BY p.occurred_at DESC NULLS LAST, p.reference LIMIT 500`, tenant, id); err != nil {
		return s, nil, err
	}
	pays, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Payment])
	return s, pays, err
}

// SayMissing keeps that a payout did not arrive, or takes it back.
func SayMissing(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, missing bool, by string, now time.Time) error {
	var status, destination string
	if err := tx.QueryRow(ctx, `SELECT status, destination FROM money_settlements WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id).Scan(&status, &destination); err != nil {
		return err
	}
	if !missing {
		_, err := tx.Exec(ctx, `UPDATE money_settlements SET missing_at = NULL, missing_by = NULL WHERE tenant_id = $1 AND id = $2`, tenant, id)
		return err
	}
	if status != "paid" || destination != "bank" {
		return ErrNotPaid
	}
	_, err := tx.Exec(ctx, `UPDATE money_settlements SET missing_at = $3, missing_by = $4 WHERE tenant_id = $1 AND id = $2 AND missing_at IS NULL`, tenant, id, now, by)
	return err
}

// Sources are the connections whose payouts were read at least once; those
// of terminals paid sale by sale are TerminalSources.
func Sources(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Source, error) {
	rows, err := tx.Query(ctx, `SELECT r.channel, COALESCE(NULLIF(r.name, ''), split_part(r.channel, '/', 1)), r.last_ok_at, r.failures >= 3 AND `+Connected("r")+`,
			(SELECT count(*) FROM money_settlements s WHERE s.tenant_id = r.tenant_id AND s.channel = r.channel AND s.status <> 'failed'
			  AND s.settled_at > now() - interval '60 days' AND `+unlisted+` AND `+Connected("r")+`)::int, '{}'::text[], `+Connected("r")+`
		FROM money_settlement_reads r WHERE r.tenant_id = $1 AND split_part(r.channel, '/', 1) <> ALL ($2) AND `+listedSource+` ORDER BY r.channel`, tenant, directIDs())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Source])
}

// UnpaidSQL are the sales ($1 the tenant) a company took since its payouts
// are known, less what went back, that are in no payout but a failed one.
// Nothing is said of a sale that could be in a payout not read whole, or of
// a company no longer connected.
// entry_id, channel, name, reference, at, kobo.
var UnpaidSQL = unpaid(Connected("r") + ` AND NOT COALESCE(m.at <@ z.unseen, false)`)

// MaybeUnpaidSQL are those and the ones that could be in a payout not read
// whole, or that a company held when it was disconnected: the sales no
// payout is known to have.
var MaybeUnpaidSQL = unpaid(`true`)

// unpaid is both. A payout not read whole can have a sale made until the
// day after it, and since the one read whole before it: five days
// (LeftOutAfter) before that one's newest payment, since a sale older than
// those is left out, not waiting. unseen is all such times.
func unpaid(seen string) string {
	return `SELECT m.id AS entry_id, m.channel, COALESCE(NULLIF(r.name, ''), split_part(r.channel, '/', 1)) AS name, m.reference, m.at, m.kobo
	FROM money_settlement_reads r
	LEFT JOIN LATERAL (
		SELECT range_agg(tstzrange(CASE WHEN o.newest IS NOT NULL THEN LEAST(o.newest - interval '` + hours(LeftOutAfter) + `', s.settled_at) END, s.settled_at + interval '1 day')) AS unseen
		  FROM money_settlements s LEFT JOIN LATERAL (
			SELECT (SELECT max(p.occurred_at) FROM money_settlement_payments p WHERE p.settlement = b.id) AS newest FROM money_settlements b
			 WHERE b.tenant_id = s.tenant_id AND b.channel = s.channel AND b.status = 'paid' AND b.settled_at < s.settled_at AND b.payments_read_at IS NOT NULL AND NOT b.payments_truncated
			   AND EXISTS (SELECT 1 FROM money_settlement_payments p WHERE p.settlement = b.id AND p.occurred_at IS NOT NULL)
			 ORDER BY b.settled_at DESC LIMIT 1) o ON true
		 WHERE s.tenant_id = r.tenant_id AND s.channel = r.channel AND s.status <> 'failed' AND (s.payments_read_at IS NULL OR s.payments_truncated)) z ON true
	JOIN LATERAL (
		SELECT DISTINCT ON (COALESCE(e.corrects, e.id)) COALESCE(e.corrects, e.id) AS id, e.channel, f.reference, f.credit_id, e.status, e.currency,
			COALESCE(f.occurred_at, f.recorded_at) AS at, COALESCE(e.amount_kobo, f.amount_kobo) - taskiem_money_entry_reversed(f.id) AS kobo
		  FROM money_entries e JOIN money_entries f ON f.id = COALESCE(e.corrects, e.id)
		 WHERE e.tenant_id = r.tenant_id AND e.channel = r.channel AND e.direction = 'in' AND e.kind IN ('payment', 'account_credit') AND e.recorded_at >= r.covers_from
		 ORDER BY COALESCE(e.corrects, e.id), e.recorded_at DESC, e.id DESC) m ON true
	WHERE r.tenant_id = $1 AND r.last_ok_at IS NOT NULL AND m.status = 'settled' AND m.currency = 'NGN' AND m.kobo > 0 AND m.at >= r.covers_from
	  AND ` + seen + `
	  AND NOT EXISTS (SELECT 1 FROM money_settlement_payments p JOIN money_settlements s ON s.id = p.settlement AND s.status <> 'failed'
	                   WHERE p.tenant_id = r.tenant_id AND p.channel = r.channel AND p.reference IN (m.reference, m.credit_id))`
}

func hours(d time.Duration) string { return fmt.Sprintf("%d hours", int(d.Hours())) }

// HeldNow is what each company holds.
func HeldNow(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Held, error) {
	rows, err := tx.Query(ctx, `SELECT channel, name, sum(kobo)::bigint, count(*)::int, min(at) FROM (`+UnpaidSQL+`) u GROUP BY channel, name ORDER BY channel`, tenant)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Held])
}
