// Package settlements keeps what payment companies pay to a business's
// bank: each payout, the payments in it, and what they still hold
// (docs/spec/reconciliation-plan.md, R1). The company's word is the normal
// answer: no bank statement is needed. The owner can say a payout did not
// arrive.
//
// A payout is a record about sales the money log has already. It adds no
// money: nothing here is money in.
package settlements

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
)

const (
	// Every is how often a connection's payouts are read (the database's
	// taskiem_money_settlement_targets says the same).
	Every = 3 * time.Hour
	// First is how far back the first read goes, Window each one after:
	// a payout listed as pending is listed again as paid.
	First  = 60 * 24 * time.Hour
	Window = 21 * 24 * time.Hour
	// perLook bounds the payouts whose payments one look reads; the rest
	// are read by the next.
	perLook = 40
	// unansweredMost is how many payouts in a row may get no answer before
	// the company is taken not to be answering at all.
	unansweredMost = 3
	// LeftOutAfter is how much older than a payment already paid out a
	// sale must be, itself in no payout, to have been left out: cards of
	// other countries are paid a few days after the rest.
	LeftOutAfter = 5 * 24 * time.Hour
)

// The capabilities read.
const (
	capList     = "list_settlements"
	capPayments = "settlement_payments"
	capSales    = "list_sales"
	capSale     = "get_sale"
)

// Reader reads payouts back from the rails that list them.
type Reader struct {
	Pool  *pgxpool.Pool
	Rails invoicing.CapabilityRails
	// Connectors are the ids of the connectors that map list_settlements,
	// settlement_payments or list_sales.
	Connectors func() []string
	// Log records the sales list_sales finds that no notice brought.
	Log    *moneylog.Log
	Logger *slog.Logger
	Now    func() time.Time
}

func (r *Reader) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}

func (r *Reader) log() *slog.Logger {
	if r.Logger != nil {
		return r.Logger
	}
	return slog.Default()
}

// Tick reads every connection that is due, of the businesses that use
// Money. One's failure is kept on it and does not stop the others.
func (r *Reader) Tick(ctx context.Context) error {
	ids := r.Connectors()
	if len(ids) == 0 {
		return nil
	}
	rows, err := r.Pool.Query(ctx, `SELECT tenant_id, channel FROM taskiem_money_settlement_targets($1)`, ids)
	if err != nil {
		return err
	}
	type target struct {
		Tenant  uuid.UUID
		Channel string
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[target])
	if err != nil || len(list) == 0 {
		return err
	}
	tenants := make([]uuid.UUID, len(list))
	for i, t := range list {
		tenants[i] = t.Tenant
	}
	if tenants, err = areas.Only(ctx, r.Pool, tenants, areas.Money); err != nil {
		return err
	}
	on := map[uuid.UUID]bool{}
	for _, t := range tenants {
		on[t] = true
	}
	for _, t := range list {
		if !on[t.Tenant] || ctx.Err() != nil {
			continue
		}
		if err := r.Look(ctx, t.Tenant, t.Channel); err != nil && ctx.Err() == nil {
			r.log().Warn("settlements", "tenant", t.Tenant, "channel", t.Channel, "err", err)
		}
	}
	return ctx.Err()
}

// Look reads one connection's payouts, when it is due (claimed in the
// database, so two servers do not both read it).
func (r *Reader) Look(ctx context.Context, tenant uuid.UUID, channel string) error {
	now := r.now()
	var claimed bool
	var covers, pending *time.Time
	err := db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `INSERT INTO money_settlement_reads AS x (tenant_id, channel, last_run_at) VALUES ($1, $2, $3)
			ON CONFLICT (tenant_id, channel) DO UPDATE SET last_run_at = $3 WHERE x.last_run_at IS NULL OR x.last_run_at <= $3::timestamptz - $4::interval
			RETURNING x.covers_from`, tenant, channel, now, fmt.Sprintf("%d seconds", int(Every.Seconds())-5)).Scan(&covers)
		if errors.Is(err, pgx.ErrNoRows) {
			claimed = false
			return nil
		}
		if err != nil {
			return err
		}
		claimed = true
		// The oldest payout not made yet is asked about again, so its end
		// is heard however long it takes (within the first read's reach).
		return tx.QueryRow(ctx, `SELECT min(settled_at) FROM money_settlements WHERE tenant_id = $1 AND channel = $2 AND status IN ('pending', 'unknown') AND settled_at > $3`,
			tenant, channel, now.Add(-First)).Scan(&pending)
	})
	if err != nil || !claimed {
		return err
	}
	rail, err := r.Rails.ResolveChannel(ctx, tenant, channel, capList)
	if errors.Is(err, invoicing.ErrNoRail) {
		// A rail that lists none but says each as it pays it (Heard):
		// only the payments in those heard are read.
		if rail, err = r.Rails.ResolveChannel(ctx, tenant, channel, capPayments); err == nil {
			if err := r.payments(ctx, tenant, channel, rail, now, false); err != nil {
				return r.failed(ctx, tenant, channel, err)
			}
			return r.read(ctx, tenant, channel, rail, now, nil)
		}
		if errors.Is(err, invoicing.ErrNoRail) {
			// One that pays each sale by itself: its sales are read back.
			if rail, err = r.Rails.ResolveChannel(ctx, tenant, channel, capSales); err == nil {
				if err := r.readSales(ctx, tenant, channel, rail, now); err != nil {
					return r.failed(ctx, tenant, channel, err)
				}
				return r.read(ctx, tenant, channel, rail, now, nil)
			}
		}
		if errors.Is(err, invoicing.ErrNoRail) {
			return nil // disconnected since, or a rail that says nothing
		}
	}
	if err != nil {
		return r.failed(ctx, tenant, channel, err)
	}
	since := now.Add(-Window)
	if covers == nil {
		since = now.Add(-First)
	} else if pending != nil && pending.Add(-48*time.Hour).Before(since) {
		since = pending.Add(-48 * time.Hour)
	}
	out, err := r.Rails.Call(ctx, tenant, rail, capList, map[string]any{"since": since.UTC().Format(time.RFC3339), "until": now.UTC().Format(time.RFC3339)},
		effects.KeyInput{TenantID: tenant.String(), Seed: "settlements", StepID: channel})
	if err != nil {
		return r.failed(ctx, tenant, channel, err)
	}
	list := items(out["settlements"])
	truncated, _ := out["truncated"].(bool)
	if err := db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		for _, s := range list {
			if err := keep(ctx, tx, tenant, channel, s, now); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	if truncated {
		return r.failed(ctx, tenant, channel, fmt.Errorf("%s listed more payouts than one read holds", rail.Name))
	}
	if rail.Maps(capPayments) {
		if err := r.payments(ctx, tenant, channel, rail, now, true); err != nil {
			return r.failed(ctx, tenant, channel, err)
		}
	} else if err := r.neverListed(ctx, tenant, channel); err != nil {
		return err
	}
	return r.read(ctx, tenant, channel, rail, now, &since)
}

// Event is the normalised event of a rail that says each payout as it
// makes it.
const Event = "settlement.paid"

// Heard keeps a payout an event said was made (Monnify's SETTLEMENT); the
// payments in it are read at the next look. Heard again it changes nothing.
func Heard(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, channel, name string, fields map[string]any, now time.Time) error {
	s := map[string]any{"status": "paid"}
	maps.Copy(s, fields)
	if err := keep(ctx, tx, tenant, channel, s, now); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `INSERT INTO money_settlement_reads (tenant_id, channel, name, last_ok_at) VALUES ($1, $2, $3, $4)
		ON CONFLICT (tenant_id, channel) DO UPDATE SET last_ok_at = $4`, tenant, channel, cut(name, 200), now)
	return err
}

// read keeps that a connection was read; since is from when its payouts
// are known whole, nil for a rail that does not list them.
func (r *Reader) read(ctx context.Context, tenant uuid.UUID, channel string, rail invoicing.Rail, now time.Time, since *time.Time) error {
	return db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE money_settlement_reads SET last_ok_at = $3, failures = 0, last_error = NULL, name = $4, covers_from = COALESCE(covers_from, $5)
			WHERE tenant_id = $1 AND channel = $2`, tenant, channel, now, cut(rail.Name, 200), since)
		return err
	})
}

// keep writes a payout as the rail lists it now. One that changed has its
// payments read again. One the rail no longer says it paid is not one the
// owner is still said to be missing: the rail says so itself. One that
// failed has those after it read again: its payments may be in them, where
// a payment already in a payout was passed over.
func keep(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, channel string, s map[string]any, now time.Time) error {
	id, _ := s["settlement_id"].(string)
	net, ok := whole(s["net_kobo"])
	if id == "" || len(id) > 200 || !ok {
		return nil
	}
	status, _ := s["status"].(string)
	if status != "paid" && status != "pending" && status != "failed" {
		status = "unknown"
	}
	currency, _ := s["currency"].(string)
	if currency == "" || len(currency) > 10 {
		currency = "NGN"
	}
	destination, _ := s["destination"].(string)
	if destination != "balance" {
		destination = "bank"
	}
	var was string
	if err := tx.QueryRow(ctx, `SELECT status FROM money_settlements WHERE tenant_id = $1 AND channel = $2 AND settlement_id = $3`, tenant, channel, id).Scan(&was); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	const same = `x.status = $5 AND x.net_kobo = $6 AND x.gross_kobo IS NOT DISTINCT FROM $7`
	if _, err := tx.Exec(ctx, `INSERT INTO money_settlements AS x (id, tenant_id, channel, settlement_id, status, net_kobo, gross_kobo, fee_kobo, currency, settled_at, read_at, destination)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, COALESCE($10::timestamptz, $11), $11, $12)
		ON CONFLICT (tenant_id, channel, settlement_id) DO UPDATE SET status = $5, net_kobo = $6, gross_kobo = $7, fee_kobo = $8, currency = $9,
			settled_at = COALESCE($10::timestamptz, x.settled_at), read_at = $11, destination = $12,
			missing_at = CASE WHEN $5 NOT IN ('failed', 'pending') THEN x.missing_at END, missing_by = CASE WHEN $5 NOT IN ('failed', 'pending') THEN x.missing_by END,
			payments_read_at = CASE WHEN `+same+` THEN x.payments_read_at END, payments_failures = CASE WHEN `+same+` THEN x.payments_failures ELSE 0 END,
			payments_error = CASE WHEN `+same+` THEN x.payments_error END`,
		uuid.New(), tenant, channel, id, status, net, positive(s["gross_kobo"]), positive(s["fee_kobo"]), currency, at(s["settled_at"]), now, destination); err != nil {
		return err
	}
	if status != "failed" || was == "" || was == "failed" {
		return nil
	}
	_, err := tx.Exec(ctx, `UPDATE money_settlements s SET payments_read_at = NULL, payments_failures = 0, payments_error = NULL FROM money_settlements f
		WHERE f.tenant_id = $1 AND f.channel = $2 AND f.settlement_id = $3 AND s.tenant_id = $1 AND s.channel = $2 AND s.id <> f.id AND s.settled_at >= f.settled_at`, tenant, channel, id)
	return err
}

// payments reads what each payout not read yet is made of. One that cannot
// be read keeps why, and does not hold up the others: it is asked about
// after them. It is the company that failed, not a payout, only when it
// answers for none; listed says it has just listed its payouts, so it is
// answering.
func (r *Reader) payments(ctx context.Context, tenant uuid.UUID, channel string, rail invoicing.Rail, now time.Time, listed bool) error {
	type todo struct {
		ID  uuid.UUID
		Ref string
		// Holds: the company says it paid something in it, so it has
		// payments.
		Holds bool
	}
	var list []todo
	if err := db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		// One that failed goes first, for its first tries: whether it was
		// sent again is known by its payments.
		rows, err := tx.Query(ctx, `SELECT id, settlement_id, status IN ('paid', 'unknown') AND (net_kobo > 0 OR gross_kobo > 0) IS TRUE
			FROM money_settlements WHERE tenant_id = $1 AND channel = $2 AND payments_read_at IS NULL
			ORDER BY NOT (status = 'failed' AND payments_failures < 3), payments_failures, settled_at DESC, id LIMIT $3`, tenant, channel, perLook)
		if err != nil {
			return err
		}
		list, err = pgx.CollectRows(rows, pgx.RowToStructByPos[todo])
		return err
	}); err != nil {
		return err
	}
	answered, unanswered := false, 0
	var failed error
	for _, s := range list {
		out, err := r.Rails.Call(ctx, tenant, rail, capPayments, map[string]any{"settlement_id": s.Ref},
			effects.KeyInput{TenantID: tenant.String(), Seed: "settlements", StepID: channel + "/" + s.Ref})
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			if err := r.unread(ctx, tenant, s.ID, err); err != nil {
				return err
			}
			r.log().Info("settlements: a payout's payments cannot be read", "tenant", tenant, "channel", channel, "payout", s.Ref, "err", err)
			failed = errors.Join(failed, fmt.Errorf("payout %s: %w", s.Ref, err))
			if unanswered++; effects.Classify(err) != effects.KindFatal && unanswered >= unansweredMost {
				break
			}
			continue
		}
		answered, unanswered = true, 0
		truncated, _ := out["truncated"].(bool)
		if s.Holds && len(items(out["payments"])) == 0 {
			// Listed before its payments are: asked again, not taken as a
			// payout of nothing.
			if err := r.unread(ctx, tenant, s.ID, errors.New("the company listed no payments in it")); err != nil {
				return err
			}
			continue
		}
		if err := db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			b, in := &pgx.Batch{}, map[string]bool{}
			for _, p := range items(out["payments"]) {
				ref, _ := p["reference"].(string)
				amount := positive(p["amount_kobo"])
				if ref == "" || len(ref) > 300 || amount == nil {
					continue
				}
				in[ref] = true
				// A payment is in one payout: a later one takes it only
				// from one that failed, or its own row again.
				b.Queue(`INSERT INTO money_settlement_payments AS x (tenant_id, channel, reference, settlement, amount_kobo, fee_kobo, occurred_at)
					VALUES ($1, $2, $3, $4, $5, $6, $7)
					ON CONFLICT (tenant_id, channel, reference) DO UPDATE SET settlement = $4, amount_kobo = $5, fee_kobo = $6, occurred_at = $7
					WHERE x.settlement = $4 OR EXISTS (SELECT 1 FROM money_settlements s WHERE s.id = x.settlement AND s.status = 'failed')`,
					tenant, channel, ref, s.ID, *amount, positive(p["fee_kobo"]), at(p["occurred_at"]))
			}
			b.Queue(`UPDATE money_settlements SET payments_read_at = $3, payments_truncated = $4, payments_listed = $5, payments_failures = 0, payments_error = NULL
				WHERE tenant_id = $1 AND id = $2`, tenant, s.ID, now, truncated, len(in))
			return tx.SendBatch(ctx, b).Close()
		}); err != nil {
			return err
		}
	}
	if !listed && !answered && unanswered >= unansweredMost {
		return failed
	}
	return nil
}

// neverListed keeps that a company which lists its payouts does not list
// the payments in them.
func (r *Reader) neverListed(ctx context.Context, tenant uuid.UUID, channel string) error {
	return db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE money_settlements SET payments_failures = 3 WHERE tenant_id = $1 AND channel = $2 AND payments_read_at IS NULL AND payments_failures < 3`, tenant, channel)
		return err
	})
}

// unread keeps that a payout's payments could not be read.
func (r *Reader) unread(ctx context.Context, tenant, id uuid.UUID, cause error) error {
	return db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE money_settlements SET payments_failures = payments_failures + 1, payments_error = $3 WHERE tenant_id = $1 AND id = $2`, tenant, id, cut(cause.Error(), 500))
		return err
	})
}

func (r *Reader) failed(ctx context.Context, tenant uuid.UUID, channel string, cause error) error {
	err := db.InTenantTx(ctx, r.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE money_settlement_reads SET failures = failures + 1, last_error = $3 WHERE tenant_id = $1 AND channel = $2`, tenant, channel, cut(cause.Error(), 500))
		return err
	})
	return errors.Join(cause, err)
}

func items(v any) []map[string]any {
	raw, _ := v.([]any)
	out := make([]map[string]any, 0, len(raw))
	for _, x := range raw {
		if m, ok := x.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

// whole is a number of kobo as a mapping answers it.
func whole(v any) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case int:
		return int64(n), true
	case float64:
		return int64(n), n == float64(int64(n))
	}
	return 0, false
}

func positive(v any) *int64 {
	if n, ok := whole(v); ok && n >= 0 {
		return &n
	}
	return nil
}

func at(v any) *time.Time {
	s, _ := v.(string)
	for _, f := range []string{time.RFC3339, time.DateOnly} {
		if t, err := time.Parse(f, s); err == nil {
			return &t
		}
	}
	return nil
}

func cut(s string, n int) string {
	if len(s) > n {
		return strings.ToValidUTF8(s[:n], "")
	}
	return s
}
