package whatsapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/db"
)

// The outbox (docs/whatsapp.md#delivery-and-retries) holds messages to
// people that must arrive even when the Graph API or the network fails for
// a while: approval requests, how runs started from WhatsApp ended, and
// alerts. A row names what to send and to whom (a person, not a number);
// the message is rendered at each attempt, so nothing personal, no
// decision token and no number is stored. Each attempt is claimed once.
// One-time codes and chat replies are sent directly and not retried: the
// person is waiting, and simply asks again.

// Outbox kinds.
const (
	OutboxApproval   = "approval"
	OutboxRunOutcome = "run_outcome"
	OutboxAlert      = "alert"
)

// OutboxMaxAttempts bounds retries; after the last a message is dead.
const OutboxMaxAttempts = 8

// OutboxBackoff is the wait after a failed attempt: 1, 4, 16, 64 minutes,
// then six hours.
func OutboxBackoff(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	if attempt > 5 {
		return 6 * time.Hour
	}
	return min(time.Minute<<(2*(attempt-1)), 6*time.Hour)
}

// ErrNothingToSend says a queued message became moot (the approval was
// decided, the person unlinked their number): it is dropped, not retried.
var ErrNothingToSend = errors.New("whatsapp: nothing to send any more")

// ErrFellBack: the message was sent, but not as its own template (the
// template is not approved in the number's account, or cannot carry the
// link), so the sender did what it did before the template existed; the
// message is marked sent and the reason recorded on it.
var ErrFellBack = errors.New("whatsapp: sent another way")

// OutboxItem is one queued message to one person.
type OutboxItem struct {
	ID     uuid.UUID
	Tenant uuid.UUID
	// Channel is the chat channel it goes out on: "whatsapp" (the default)
	// or "telegram" (decision 0035).
	Channel string
	Kind    string
	// User is the member it is for; for a message to someone outside the
	// business (notify@1 message) it is uuid.Nil, and Contact (a
	// contact's channel) or Reference (a submission's link) says whom.
	User      uuid.UUID
	Contact   *uuid.UUID
	Reference *string
	// Invoice is the invoice a message to a contact carries (kind
	// "invoice", engine/invoicing).
	Invoice *uuid.UUID
	// Entry is the money-in entry a member is asked to match (kind
	// "match", engine/matching).
	Entry *uuid.UUID
	// Digest is the money summary a member is sent (kind "money_daily",
	// engine/moneydigest).
	Digest *uuid.UUID
	// Payment and Batch are the payment, or the batch of payments, whose
	// end its preparer is told of in the chat (kinds "payment" and
	// "payment_batch", api/payments_chat_result.go).
	Payment  *uuid.UUID
	Batch    *uuid.UUID
	Run      *uuid.UUID
	Step     *string
	Level    *int
	Alert    *uuid.UUID
	Attempts int
}

// Enqueue queues an item in tx unless one with the same dedup key exists
// for the tenant; it reports whether it was new.
func Enqueue(ctx context.Context, tx pgx.Tx, it OutboxItem, dedup string) (bool, error) {
	if it.ID == uuid.Nil {
		it.ID = uuid.Must(uuid.NewV7())
	}
	if it.Channel == "" {
		it.Channel = "whatsapp"
	}
	var user *uuid.UUID
	if it.User != uuid.Nil {
		user = &it.User
	}
	tag, err := tx.Exec(ctx, `INSERT INTO whatsapp_outbox (id, tenant_id, channel, kind, user_id, contact_id, reach_reference, run_id, step_id, level, alert_id, dedup_key, invoice_id, entry_id, digest_id, payment_id, batch_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17) ON CONFLICT (tenant_id, dedup_key) DO NOTHING`,
		it.ID, it.Tenant, it.Channel, it.Kind, user, it.Contact, it.Reference, it.Run, it.Step, it.Level, it.Alert, dedup, it.Invoice, it.Entry, it.Digest, it.Payment, it.Batch)
	return err == nil && tag.RowsAffected() == 1, err
}

// OutboxLease is how long a claimed item is its claimer's: no other
// sender takes it meanwhile. A variable for tests.
var OutboxLease = 5 * time.Minute

// ClaimOutbox claims up to limit due items of a tenant (only those in ids,
// when given) for OutboxLease, so no other sender takes them meanwhile.
func ClaimOutbox(ctx context.Context, pool *pgxpool.Pool, tenant uuid.UUID, limit int, ids []uuid.UUID) ([]OutboxItem, error) {
	var out []OutboxItem
	err := db.InTenantTx(ctx, pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `UPDATE whatsapp_outbox o SET attempts = o.attempts + 1, next_attempt_at = now() + $3::interval
			WHERE o.id IN (SELECT id FROM whatsapp_outbox WHERE status = 'pending' AND next_attempt_at <= now()
			  AND ($2::uuid[] IS NULL OR id = ANY ($2)) ORDER BY next_attempt_at LIMIT $1 FOR UPDATE SKIP LOCKED)
			RETURNING o.id, o.tenant_id, o.channel, o.kind, coalesce(o.user_id, '00000000-0000-0000-0000-000000000000'), o.contact_id, o.reach_reference,
			  o.run_id, o.step_id, o.level, o.alert_id, o.attempts, o.invoice_id, o.entry_id, o.digest_id, o.payment_id, o.batch_id`, limit, ids, OutboxLease.String())
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (OutboxItem, error) {
			var it OutboxItem
			return it, r.Scan(&it.ID, &it.Tenant, &it.Channel, &it.Kind, &it.User, &it.Contact, &it.Reference, &it.Run, &it.Step, &it.Level, &it.Alert, &it.Attempts, &it.Invoice, &it.Entry, &it.Digest, &it.Payment, &it.Batch)
		})
		return err
	})
	return out, err
}

// OutboxBatch is how many items a sender claims at a time: few enough
// that even with every send as slow as the Graph API's timeout allows,
// the batch is done well inside OutboxLease.
const OutboxBatch = 10

// HoldOutbox is called before an item is sent: it reports whether the
// item is still its claimer's, and if so takes a fresh lease on it. An
// item claimed again meanwhile (its attempts have moved on), finished, or
// gone is no longer ours: it must not be sent. The lease having run out
// with no one else taking it is still ours.
func HoldOutbox(ctx context.Context, pool *pgxpool.Pool, it OutboxItem) (bool, error) {
	held := false
	err := db.InTenantTx(ctx, pool, []uuid.UUID{it.Tenant}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE whatsapp_outbox SET next_attempt_at = now() + $3::interval
			WHERE id = $1 AND status = 'pending' AND attempts = $2`, it.ID, it.Attempts, OutboxLease.String())
		held = tag.RowsAffected() == 1
		return err
	})
	return held, err
}

// FinishOutbox records how an attempt went (nothing, when the item was
// claimed again since: the later claimer's attempt is the one recorded): sent; dropped when moot; dead
// when the error cannot get better by waiting (a template held back by
// the allowance, a reply with no template outside the window) or after
// the last attempt; otherwise due again after a backoff.
func FinishOutbox(ctx context.Context, pool *pgxpool.Pool, it OutboxItem, sendErr error, now time.Time) error {
	return db.InTenantTx(ctx, pool, []uuid.UUID{it.Tenant}, func(tx pgx.Tx) error {
		var err error
		switch {
		case sendErr == nil:
			_, err = tx.Exec(ctx, `UPDATE whatsapp_outbox SET status = 'sent', finished_at = now(), last_error = NULL WHERE id = $1 AND status = 'pending' AND attempts = $2`, it.ID, it.Attempts)
		case errors.Is(sendErr, ErrFellBack):
			_, err = tx.Exec(ctx, `UPDATE whatsapp_outbox SET status = 'sent', finished_at = now(), last_error = $2 WHERE id = $1 AND status = 'pending' AND attempts = $3`, it.ID, clipErr(sendErr), it.Attempts)
		case errors.Is(sendErr, ErrNothingToSend):
			_, err = tx.Exec(ctx, `UPDATE whatsapp_outbox SET status = 'dropped', finished_at = now(), last_error = $2 WHERE id = $1 AND status = 'pending' AND attempts = $3`, it.ID, clipErr(sendErr), it.Attempts)
		case errors.Is(sendErr, ErrTemplateBlocked), errors.Is(sendErr, ErrWindowClosed), it.Attempts >= OutboxMaxAttempts:
			_, err = tx.Exec(ctx, `UPDATE whatsapp_outbox SET status = 'dead', finished_at = now(), last_error = $2 WHERE id = $1 AND status = 'pending' AND attempts = $3`, it.ID, clipErr(sendErr), it.Attempts)
		default:
			_, err = tx.Exec(ctx, `UPDATE whatsapp_outbox SET last_error = $2, next_attempt_at = $3 WHERE id = $1 AND status = 'pending' AND attempts = $4`, it.ID, clipErr(sendErr), now.Add(OutboxBackoff(it.Attempts)), it.Attempts)
		}
		return err
	})
}

func clipErr(err error) string {
	s := err.Error()
	if len(s) > 500 {
		s = s[:500]
	}
	return s
}

// NumberOf is the number a member of tenant has bound, or ErrNothingToSend.
func (p *Platform) NumberOf(ctx context.Context, tenant, user uuid.UUID) (string, error) {
	var number string
	err := db.InTenantTx(ctx, p.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT number FROM taskiem_wa_numbers($1)`, []uuid.UUID{user}).Scan(&number)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("%w: the person has no linked number", ErrNothingToSend)
	}
	return number, err
}

// Queue queues an alert for those of members who have bound a number (the
// WhatsApp alert channel), one message each, and tries them at once. Each
// member's message is then retried on its own, so one member's failure
// never sends the alert again to the others. It fails only when no member
// has a number.
func (p *Platform) Queue(ctx context.Context, tenant, alert uuid.UUID, members []uuid.UUID) error {
	var ids []uuid.UUID
	err := db.InTenantTx(ctx, p.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT user_id FROM taskiem_wa_numbers($1)`, members)
		if err != nil {
			return err
		}
		bound, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return err
		}
		if len(bound) == 0 {
			return errors.New("none of the channel's members has bound a WhatsApp number")
		}
		for _, u := range bound {
			it := OutboxItem{ID: uuid.Must(uuid.NewV7()), Tenant: tenant, Kind: OutboxAlert, User: u, Alert: &alert}
			fresh, err := Enqueue(ctx, tx, it, "alert:"+alert.String()+":"+u.String())
			if err != nil {
				return err
			}
			if fresh {
				ids = append(ids, it.ID)
			}
		}
		return nil
	})
	if err != nil || len(ids) == 0 {
		return err
	}
	items, err := ClaimOutbox(ctx, p.Pool, tenant, len(ids), ids)
	if err != nil {
		// Queued all the same: the notifier sends them.
		if p.Logger != nil {
			p.Logger.Warn("whatsapp: claiming queued alerts", "err", err)
		}
		items = nil
	}
	for _, it := range items {
		// Only what is still ours: a slow send before this one may have
		// outlasted the lease, and the notifier taken the rest.
		if held, err := HoldOutbox(ctx, p.Pool, it); err != nil || !held {
			continue
		}
		sendErr := p.SendAlertItem(ctx, it)
		if ferr := FinishOutbox(ctx, p.Pool, it, sendErr, p.now()); ferr != nil && p.Logger != nil {
			p.Logger.Error("whatsapp: outbox", "err", ferr)
		}
	}
	return nil
}

// SendAlertItem sends a queued alert to its person, rendered from the
// alert as recorded.
func (p *Platform) SendAlertItem(ctx context.Context, it OutboxItem) error {
	if it.Alert == nil {
		return fmt.Errorf("%w: no alert", ErrNothingToSend)
	}
	var name, kind, title, body string
	var link, dedup *string
	var raw []byte
	err := db.InTenantTx(ctx, p.Pool, []uuid.UUID{it.Tenant}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, it.Tenant).Scan(&name); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT kind, title, body, link, detail, dedup_key FROM alerts WHERE id = $1`, *it.Alert).Scan(&kind, &title, &body, &link, &raw, &dedup)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: the alert is gone", ErrNothingToSend)
	}
	if err != nil {
		return err
	}
	number, err := p.NumberOf(ctx, it.Tenant, it.User)
	if err != nil {
		return err
	}
	var detail map[string]any
	_ = json.Unmarshal(raw, &detail)
	l := ""
	if link != nil {
		l = *link
	}
	l = AppLink(p.AppURL, l)
	q, err := p.ForTenant(ctx, it.Tenant)
	if err != nil {
		return err
	}
	m := AlertMessage(name, kind, title, body, l, detail)
	m.Tenant = it.Tenant
	if p.AlertButtons != nil {
		d := ""
		if dedup != nil {
			d = *dedup
		}
		m.Buttons = p.AlertButtons(ctx, it, number, kind, d, detail)
	}
	if q.Own() {
		m.Text = strings.TrimPrefix(m.Text, "["+name+"] ")
	}
	if _, err := q.Send(ctx, number, m); err != nil {
		return fmt.Errorf("to %s: %w", MaskNumber(number), err)
	}
	return nil
}
