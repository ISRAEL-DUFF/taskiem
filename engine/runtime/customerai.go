package runtime

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/wd"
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
//
// The same holds for the ai steps of a run started from the public
// (PublicStart: a customers' tool, a public form, a storefront action, an
// embed app's end user, a webhook with no proof or with a token a web
// page holds, a linked business's event, an invoice its customer paid):
// its starter proved nothing and pays nothing,
// so its model calls come out of the same daily ceiling and the month
// (ReservePublicRunAI). Past either the step fails, saying which.

// PublicStart reports whether a start came from someone who is not one
// of the business's people and proved nothing, by who started it (the
// run's started_by, as each way in writes it) and the workflow's
// trigger:
//
//   - a customer starting a customers' tool on the business's WhatsApp
//     number or in the app;
//   - a form that is not a members' form;
//   - a storefront action;
//   - an embed app's end user (end_user: the partner's customer, with no
//     account of the business's);
//   - a webhook whose trigger asks for no proof (auth none), or asks for
//     a signed token and lets web pages call it (auth jwt with cors
//     origins): the token is then held by whoever uses the page;
//   - a link event the other business causes (PublicLinkEvents).
//
// A signed webhook, a schedule, a member, an API key and a connector's
// event are not: a connector's manifest does not say which of its events
// carry a stranger's message, so those are not told apart here. A way in
// that knows more than started_by says sets StartRequest.Public (an
// invoice its customer paid).
func PublicStart(startedBy string, trigger wd.Trigger) bool {
	who, rest, named := strings.Cut(startedBy, ":")
	if !named {
		return false
	}
	switch who {
	case "whatsapp_public", "customer", "form", "storefront", "end_user":
		return true
	case "webhook":
		if trigger.Type != "webhook" {
			return false
		}
		switch auth, _ := trigger.Config["auth"].(string); auth {
		case "none":
			return true
		case "jwt":
			cors, _ := trigger.Config["cors"].(map[string]any)
			origins, _ := cors["origins"].([]any)
			return len(origins) > 0
		}
	case "link":
		return slices.Contains(PublicLinkEvents, rest)
	}
	return false
}

// PublicLinkEvents are the link trigger's events (engine/links) that the
// other business causes: its invoice reaching us, its order, its
// delivery, its message. Its people are not ours. A bill we paid is our
// own doing, and a link becoming active takes both sides, once.
var PublicLinkEvents = []string{"bill.received", "order.received", "order.delivered", "thread.message"}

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
	err := tx.QueryRow(ctx, `SELECT COALESCE(sum(i.total_tokens), 0)::bigint FROM ai_interactions i
		WHERE i.tenant_id = $1 AND i.created_at >= date_trunc('day', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'
		  AND (i.kind = ANY ($2) OR EXISTS (SELECT 1 FROM runs r WHERE r.id = i.run_id AND r.from_public))`, tenant, CustomerAIKinds).Scan(&n)
	return n, err
}

// customerAIReserved is what the model calls running now on customers'
// words, and in runs started from the public, have reserved.
func customerAIReserved(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (int64, error) {
	var n int64
	err := tx.QueryRow(ctx, `SELECT COALESCE(sum(a.tokens), 0)::bigint FROM ai_reservations a WHERE a.tenant_id = $1 AND a.expires_at > now()
		AND (a.purpose = ANY ($2) OR EXISTS (SELECT 1 FROM runs r WHERE r.id = a.run_id AND r.from_public))`, tenant, CustomerAIKinds).Scan(&n)
	return n, err
}

// customerAIDaily is a business's daily ceiling for its customers: the
// platform default when none is set, so that no value takes it away.
func customerAIDaily(daily int64) int64 {
	if daily <= 0 {
		return DefaultCustomerAIDailyTokens
	}
	return daily
}

// ReserveCustomerAI reserves estimate tokens for one model call made on a
// customer's word in conversation, as ReserveAI does, within the bounds
// above. monthly and daily are the business's budgets (monthly 0: none;
// daily 0: the platform default). held names the bound that refused the
// call ("" when it may be made); nothing is reserved or counted then.
// The call is counted against the conversation when it is reserved,
// whatever it then uses.
func ReserveCustomerAI(ctx context.Context, pool *pgxpool.Pool, logger *slog.Logger, tenant, conversation uuid.UUID, purpose string,
	monthly, daily, estimate int64, ttl time.Duration) (release func(), held string, err error) {
	return reserveCustomerAI(ctx, pool, logger, tenant, &conversation, Reservation{Purpose: purpose}, monthly, daily, estimate, ttl)
}

// ReservePublicRunAI reserves estimate tokens for an ai step of a run
// started from the public (runs.from_public), within the business's
// daily ceiling for its customers and the month's budget. There is no
// conversation to count. held is as ReserveCustomerAI's.
func ReservePublicRunAI(ctx context.Context, pool *pgxpool.Pool, logger *slog.Logger, tenant uuid.UUID, who Reservation,
	monthly, daily, estimate int64, ttl time.Duration) (release func(), held string, err error) {
	return reserveCustomerAI(ctx, pool, logger, tenant, nil, who, monthly, daily, estimate, ttl)
}

func reserveCustomerAI(ctx context.Context, pool *pgxpool.Pool, logger *slog.Logger, tenant uuid.UUID, conversation *uuid.UUID, who Reservation,
	monthly, daily, estimate int64, ttl time.Duration) (release func(), held string, err error) {
	id := uuid.Must(uuid.NewV7())
	daily = customerAIDaily(daily)
	release = func() {}
	err = db.InTenantTx(ctx, pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		held = ""
		// The lock ReserveAI takes: every model call of the business is
		// checked in turn, so calls starting at once see each other.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('taskiem ai budget ' || $1::text, 0))`, tenant); err != nil {
			return err
		}
		if conversation != nil {
			var reads int
			switch err := tx.QueryRow(ctx, `SELECT reads FROM customer_ai_reads WHERE tenant_id = $1 AND conversation_id = $2 AND day = (now() AT TIME ZONE 'UTC')::date`,
				tenant, *conversation).Scan(&reads); {
			case errors.Is(err, pgx.ErrNoRows):
			case err != nil:
				return err
			}
			if reads >= CustomerAIReadsPerDay {
				held = CustomerAIHeldConversation
				return nil
			}
		}
		used, err := CustomerAITokensToday(ctx, tx, tenant)
		if err != nil {
			return err
		}
		reserved, err := customerAIReserved(ctx, tx, tenant)
		if err != nil {
			return err
		}
		if used+reserved >= daily {
			held = CustomerAIHeldDay
			return nil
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
		if conversation != nil {
			// Earlier days' counts are of no more use.
			if _, err := tx.Exec(ctx, `DELETE FROM customer_ai_reads WHERE tenant_id = $1 AND day < (now() AT TIME ZONE 'UTC')::date`, tenant); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO customer_ai_reads (tenant_id, conversation_id, day, reads) VALUES ($1, $2, (now() AT TIME ZONE 'UTC')::date, 1)
				ON CONFLICT (tenant_id, conversation_id, day) DO UPDATE SET reads = customer_ai_reads.reads + 1`, tenant, *conversation); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO ai_reservations (id, tenant_id, run_id, step_id, purpose, tokens, expires_at)
			VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6, now() + make_interval(secs => $7))`,
			id, tenant, who.Run, who.Step, who.Purpose, estimate, ttl.Seconds())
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
			logger.Error("releasing an AI budget reservation", "tenant", tenant, "purpose", who.Purpose, "err", err)
		}
	}, "", nil
}
