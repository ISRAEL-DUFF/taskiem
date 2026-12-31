package api

// One order, one approval card; decided anywhere, closed everywhere
// (docs/spec/mobile-app-look.md, "One card, closed everywhere"; 16 December
// 2026). An approval request goes to every chat app the approver linked
// (whatsapp_approvals.go), and each send is kept in their Taskiem chat; the
// Taskiem chat draws the approval as one card only (attachApprovalCards),
// and each request sent on a chat app is kept here (approval_messages,
// migration 01505) with the platform's id of the message, so that once the
// approval is decided, wherever it was (the app, the web, a button on
// Telegram, WhatsApp or Slack), each message says so:
//
//   - Telegram and Slack: the message is changed in place to its title and
//     "Accepted by Ada, 14:02." (or Declined, Approved, Rejected), its
//     buttons taken away;
//   - WhatsApp, which cannot change a message it sent: a short reply to it,
//     "Accepted by Ada, 14:02.", not kept again in the Taskiem chat (the
//     card there says it).
//
// A message is dealt with once (closed_at), right after a decision made in
// Taskiem, and by the notifier's tick for anything else (a decision made
// elsewhere, an approval that expired or was cancelled). Whoever closes it
// claims it first (closing_until), so that two ticks, or a decision and a
// tick, never both send. closed_at is set once the send or edit went; a
// temporary failure (flood control, a timeout, a 5xx) is tried again on a
// later tick, after a wait, up to closeMaxTries times. One that cannot be
// changed (too old, deleted, the person unlinked) is let go at once.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/telegram"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// closeMaxTries bounds the tries to close one message; after the last
// failure it is let go (closed_at with close_error).
const closeMaxTries = 5

// closeLease is how long a claim to close messages holds: longer than a
// batch of sends takes, so a crash leaves them to a later tick.
const closeLease = 30 * time.Minute

// errCannotClose is a message its chat app cannot change.
var errCannotClose = errors.New("the chat app cannot change a message")

// keepApprovalMessage remembers an approval request sent on a chat app (its
// platform id), to be closed once the approval is decided.
func (s *Server) keepApprovalMessage(ctx context.Context, tenant uuid.UUID, t approvalTarget, id string) {
	if id == "" || len(id) > 200 || (t.channel != "whatsapp" && t.channel != "telegram" && t.channel != "slack") {
		return
	}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO approval_messages (tenant_id, run_id, step_id, level, user_id, channel, message_id) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			tenant, t.run, t.step, t.level, t.user, t.channel, id)
		return err
	}); err != nil {
		s.Logger.Warn("approvals: keeping a request's message", "tenant", tenant, "channel", t.channel, "err", err)
	}
}

// approvalDecided closes, after the answer, the messages of an approval
// just decided in Taskiem (a vote recorded): those it closed.
func (s *Server) approvalDecided(ctx context.Context, tenant, run uuid.UUID, step string) {
	if s.Store == nil || len(s.chatChannelsOn()) == 0 {
		return
	}
	s.background(ctx, "approval closed on the chat apps", func(ctx context.Context) {
		if err := s.closeApprovalMessages(ctx, tenant, &run, step); err != nil {
			s.Logger.Warn("approvals: closing the chat apps' requests", "tenant", tenant, "err", err)
		}
	})
}

// closingMessage is a request's message to close.
type closingMessage struct {
	id                 uuid.UUID
	run                uuid.UUID
	step, channel, msg string
	user               uuid.UUID
	workflow, stepName string
	shop               bool
	decision, by, via  string
	byUser             uuid.UUID
	decidedAt          *time.Time
	// status is the approval's as it stands (open, approved, rejected,
	// expired, cancelled); tries the failed tries to close it so far.
	status string
	tries  int
}

// closeApprovalMessages closes the tenant's requests' messages whose
// approval is no longer waiting for their person: decided (by anyone), at
// a later level, expired or cancelled, or voted on by them. run (and step)
// narrow it to one approval; nil looks at all (the tick).
func (s *Server) closeApprovalMessages(ctx context.Context, tenant uuid.UUID, run *uuid.UUID, step string) error {
	var due []closingMessage
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		// The vote told: the one that ended it (its decision is the
		// approval's), else their own, else the latest.
		rows, err := tx.Query(ctx, `SELECT m.id, m.run_id, m.step_id, m.channel, m.message_id, m.user_id, w.name,
				COALESCE(NULLIF(taskiem_step_name(wv.definition, m.step_id), ''), m.step_id),
				r.workflow_id IN (SELECT t.workflow_id FROM triggers t WHERE t.type = 'storefront' AND t.storefront_action = 'order') AND m.step_id = 'decide',
				d.decision, COALESCE(NULLIF(u.name, ''), split_part(u.email, '@', 1), ''), COALESCE(d.channel, ''), d.user_id, d.decided_at, a.status, m.close_tries
			FROM approval_messages m
			JOIN approvals a ON a.run_id = m.run_id AND a.step_id = m.step_id
			JOIN runs r ON r.id = m.run_id JOIN workflows w ON w.id = r.workflow_id
			JOIN workflow_versions wv ON wv.workflow_id = r.workflow_id AND wv.version = r.version
			LEFT JOIN LATERAL (SELECT x.decision, x.channel, x.user_id, x.decided_at FROM approval_decisions x
				WHERE x.run_id = m.run_id AND x.step_id = m.step_id
				ORDER BY (x.decision = a.status) DESC, (x.user_id = m.user_id) DESC, x.decided_at DESC LIMIT 1) d ON true
			LEFT JOIN users u ON u.id = d.user_id
			WHERE m.tenant_id = $1 AND m.closed_at IS NULL AND ($2::uuid IS NULL OR (m.run_id = $2 AND m.step_id = $3))
			  AND (m.close_next_at IS NULL OR m.close_next_at <= now())
			  AND (m.closing_until IS NULL OR m.closing_until < now())
			  AND (a.status <> 'open' OR a.level > m.level
			       OR EXISTS (SELECT 1 FROM approval_decisions x WHERE x.run_id = m.run_id AND x.step_id = m.step_id AND x.user_id = m.user_id))
			ORDER BY m.sent_at LIMIT 100
			FOR UPDATE OF m SKIP LOCKED`, tenant, run, step)
		if err != nil {
			return err
		}
		due, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (closingMessage, error) {
			var c closingMessage
			var decision *string
			err := r.Scan(&c.id, &c.run, &c.step, &c.channel, &c.msg, &c.user, &c.workflow, &c.stepName, &c.shop, &decision, &c.by, &c.via, &c.byUser, &c.decidedAt, &c.status, &c.tries)
			if decision != nil {
				c.decision = *decision
			}
			return c, err
		})
		if err != nil || len(due) == 0 {
			return err
		}
		ids := make([]uuid.UUID, len(due))
		for i, c := range due {
			ids[i] = c.id
		}
		// Claimed: no other tick or decision sends these while they go.
		_, err = tx.Exec(ctx, `UPDATE approval_messages SET closing_until = now() + make_interval(secs => $3) WHERE tenant_id = $1 AND id = ANY ($2)`,
			tenant, ids, closeLease.Seconds())
		return err
	})
	if err != nil || len(due) == 0 {
		return err
	}
	var name string
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&name)
	}); err != nil {
		return err
	}
	// What the chat app says is not kept again in the Taskiem chat: its
	// card says it.
	ctx = unkept(ctx)
	var errs []error
	for _, c := range due {
		err := s.closeApprovalMessage(ctx, tenant, name, c)
		if dbErr := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			var err2 error
			switch tries := c.tries + 1; {
			case err == nil:
				_, err2 = tx.Exec(ctx, `UPDATE approval_messages SET closed_at = now(), close_error = NULL, closing_until = NULL WHERE tenant_id = $1 AND id = $2`,
					tenant, c.id)
			case closeFailedForGood(err) || tries >= closeMaxTries:
				_, err2 = tx.Exec(ctx, `UPDATE approval_messages SET closed_at = now(), close_error = $3, close_tries = $4, closing_until = NULL
					WHERE tenant_id = $1 AND id = $2`, tenant, c.id, truncateErr(err), tries)
			default:
				_, err2 = tx.Exec(ctx, `UPDATE approval_messages SET close_error = $3, close_tries = $4, closing_until = NULL,
						close_next_at = now() + make_interval(secs => $5)
					WHERE tenant_id = $1 AND id = $2`, tenant, c.id, truncateErr(err), tries, closeRetryAfter(err, tries).Seconds())
			}
			return err2
		}); dbErr != nil {
			errs = append(errs, dbErr)
		}
	}
	return errors.Join(errs...)
}

// closeFailedForGood reports whether a failure to close a message will not
// mend by trying again: the message deleted or no longer changeable, the
// person unlinked or blocked the bot, a refusal that is not about load. A
// timeout, flood control (429) or the platform's 5xx is temporary.
func closeFailedForGood(err error) bool {
	if errors.Is(err, whatsapp.ErrNothingToSend) || errors.Is(err, telegram.ErrBlocked) || errors.Is(err, errCannotClose) ||
		errors.Is(err, effects.ErrFatal) || errors.Is(err, connector.ErrCredentialsRejected) {
		return true
	}
	refused := func(status int) bool {
		return status >= 400 && status < 500 && status != 408 && status != 429
	}
	var te *telegram.APIError
	if errors.As(err, &te) {
		return refused(te.Status)
	}
	var ge *whatsapp.GraphError
	if errors.As(err, &ge) {
		return refused(ge.Status)
	}
	var he *connector.HTTPError
	if errors.As(err, &he) {
		return refused(he.Status)
	}
	return false
}

// closeRetryAfter is the wait before the next try to close a message
// after tries failures: the outbox's backoff (1, 4, 16, 64 minutes), or
// longer when the platform asked for it.
func closeRetryAfter(err error, tries int) time.Duration {
	wait := whatsapp.OutboxBackoff(tries)
	var ra interface{ RetryAfterDelay() time.Duration }
	if errors.As(err, &ra) && ra.RetryAfterDelay() > wait {
		wait = ra.RetryAfterDelay()
	}
	return wait
}

// closeApprovalMessage says, on its chat app, how one request ended.
func (s *Server) closeApprovalMessage(ctx context.Context, tenant uuid.UUID, tenantName string, c closingMessage) error {
	ch, addr, err := s.chatAddrOf(ctx, c.channel, tenant, c.user)
	if err != nil {
		return err
	}
	l := s.chooseLang(ctx, tenant, addr, "").Tag
	words := approvalClosedWords(l, c)
	title := whatsapp.SafeText(c.workflow) + " · " + whatsapp.SafeText(c.stepName)
	if c.channel == "whatsapp" {
		if c.byUser == c.user && c.via == "whatsapp" {
			return nil // they pressed it there: the chat answered them already
		}
		// Which request, by name: a reply's quote is not always shown, and a
		// template quotes nothing.
		words = title + ": " + words
		tpl := whatsapp.TplAlert
		link := strings.TrimRight(s.PublicURL, "/") + "/approvals"
		_, err := ch.Send(ctx, addr, whatsapp.Message{Tenant: tenant, Text: ch.Prefix(tenantName) + words, ReplyTo: c.msg, Template: &tpl,
			Vars: map[string]string{"tenant": tenantName, "title": words, "link": link}})
		return err
	}
	ed, ok := ch.(chatEditor)
	if !ok {
		return fmt.Errorf("%s: %w", c.channel, errCannotClose)
	}
	return ed.Edit(ctx, addr, c.msg, whatsapp.Message{Tenant: tenant, Text: ch.Prefix(tenantName) + title + "\n\n" + words})
}

// approvalClosedWords say how a request ended: "Accepted by Ada, 14:02."
// on a shop's order, "Approved by Ada, 14:02." on anything else, or that
// it expired, was cancelled or is closed. A vote is told only where the
// approval ended with it, or is still open (a later level, their own vote):
// one that expired after a level 1 vote says it expired.
func approvalClosedWords(l lang.Tag, c closingMessage) string {
	switch c.status {
	case "expired", "cancelled":
		return tr(l, "wa.approval.closed_"+c.status)
	case "approved", "rejected":
		if c.decision != c.status {
			return tr(l, "wa.approval.closed_now")
		}
	}
	if c.decision == "" || c.decidedAt == nil {
		return tr(l, "wa.approval.closed_now")
	}
	what := "approved"
	switch {
	case c.shop && c.decision == "approved":
		what = "accepted"
	case c.shop:
		what = "declined"
	case c.decision == "rejected":
		what = "rejected"
	}
	who := whatsapp.SafeText(strings.TrimSpace(c.by))
	if first, _, ok := strings.Cut(who, " "); ok && first != "" {
		who = first
	}
	if who == "" {
		who = tr(l, "wa.approval.someone")
	}
	return tr(l, "wa.approval.closed_"+what, "who", who, "time", c.decidedAt.In(lagos()).Format("15:04"))
}
