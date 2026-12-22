package runtime

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/db"
)

// Customers' messages and the business's AI budget. A customer has no
// account: anyone who can write to a business's number can have their
// words read by the model, and the business pays for the reading. So the
// model reads for customers within three bounds, all counted in the
// database, where every server sees the same count:
//
//   - a conversation (one customer at one of the business's numbers, so
//     one address) has CustomerAIReadsPerDay of its messages read by the
//     model per UTC day;
//   - a business has customer_ai_daily_tokens for all its customers per
//     UTC day (Limits.CustomerAIDailyTokens);
//   - the month's budget, as every model call (ReserveAI).
//
// Past any of them the message is read without the model. The business's
// own people's AI is held to the month's budget alone.

// CustomerAIKinds are the kinds of model call (ai_interactions.kind, and
// a reservation's purpose) made on a customer's word.
var CustomerAIKinds = []string{"order_read"}

// CustomerAIReadsPerDay is how many of one conversation's messages the
// model reads per UTC day.
const CustomerAIReadsPerDay = 15

// DefaultCustomerAIDailyTokens is the platform's default for the tokens a
// business's customers may have the model spend per UTC day.
const DefaultCustomerAIDailyTokens = 50_000

// What held a customer's model call back (CustomerAIHold).
const (
	CustomerAIHeldConversation = "conversation"
	CustomerAIHeldDay          = "customer_ai_daily_tokens"
	CustomerAIHeldMonth        = "ai_monthly_tokens"
)

// CustomerAITokensToday is what the model spent on a business's
// customers' words this UTC day.
func CustomerAITokensToday(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (int64, error) {
	var n int64
	err := tx.QueryRow(ctx, `SELECT COALESCE(sum(total_tokens), 0)::bigint FROM ai_interactions
		WHERE tenant_id = $1 AND kind = ANY ($2) AND created_at >= date_trunc('day', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'`, tenant, CustomerAIKinds).Scan(&n)
	return n, err
}

// ReserveCustomerAI reserves estimate tokens for one model call made on a
// customer's word in conversation, as ReserveAI does, within the bounds
// above. monthly and daily are the business's budgets (0: none). held
// names the bound that refused the call ("" when it may be made); nothing
// is reserved or counted then. The call is counted against the
// conversation when it is reserved, whatever it then uses.
func ReserveCustomerAI(ctx context.Context, pool *pgxpool.Pool, logger *slog.Logger, tenant, conversation uuid.UUID, purpose string,
	monthly, daily, estimate int64, ttl time.Duration) (release func(), held string, err error) {
	id := uuid.Must(uuid.NewV7())
	release = func() {}
	err = db.InTenantTx(ctx, pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		held = ""
		// The lock ReserveAI takes: every model call of the business is
		// checked in turn, so calls starting at once see each other.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('taskiem ai budget ' || $1::text, 0))`, tenant); err != nil {
			return err
		}
		var reads int
		switch err := tx.QueryRow(ctx, `SELECT reads FROM customer_ai_reads WHERE tenant_id = $1 AND conversation_id = $2 AND day = (now() AT TIME ZONE 'UTC')::date`,
			tenant, conversation).Scan(&reads); {
		case errors.Is(err, pgx.ErrNoRows):
		case err != nil:
			return err
		}
		if reads >= CustomerAIReadsPerDay {
			held = CustomerAIHeldConversation
			return nil
		}
		if daily > 0 {
			used, err := CustomerAITokensToday(ctx, tx, tenant)
			if err != nil {
				return err
			}
			var reserved int64
			if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(tokens), 0)::bigint FROM ai_reservations WHERE tenant_id = $1 AND purpose = ANY ($2) AND expires_at > now()`,
				tenant, CustomerAIKinds).Scan(&reserved); err != nil {
				return err
			}
			if used+reserved >= daily {
				held = CustomerAIHeldDay
				return nil
			}
		}
		if monthly > 0 {
			used, err := AITokensThisMonth(ctx, tx, tenant)
			if err != nil {
				return err
			}
			reserved, err := AIReserved(ctx, tx, tenant)
			if err != nil {
				return err
			}
			if used+reserved >= monthly {
				held = CustomerAIHeldMonth
				return nil
			}
		}
		// Earlier days' counts are of no more use.
		if _, err := tx.Exec(ctx, `DELETE FROM customer_ai_reads WHERE tenant_id = $1 AND day < (now() AT TIME ZONE 'UTC')::date`, tenant); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO customer_ai_reads (tenant_id, conversation_id, day, reads) VALUES ($1, $2, (now() AT TIME ZONE 'UTC')::date, 1)
			ON CONFLICT (tenant_id, conversation_id, day) DO UPDATE SET reads = customer_ai_reads.reads + 1`, tenant, conversation); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO ai_reservations (id, tenant_id, purpose, tokens, expires_at) VALUES ($1, $2, $3, $4, now() + make_interval(secs => $5))`,
			id, tenant, purpose, estimate, ttl.Seconds())
		return err
	})
	if err != nil || held != "" {
		return release, held, err
	}
	return func() {
		ctx := context.WithoutCancel(ctx)
		if err := db.InTenantTx(ctx, pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `DELETE FROM ai_reservations WHERE id = $1 OR (tenant_id = $2 AND expires_at <= now())`, id, tenant)
			return err
		}); err != nil && logger != nil {
			logger.Error("releasing an AI budget reservation", "tenant", tenant, "purpose", purpose, "err", err)
		}
	}, "", nil
}
