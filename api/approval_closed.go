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
// elsewhere, an approval that expired or was cancelled). One that cannot be
// changed (too old, deleted, the person unlinked) is let go.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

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
}

// closeApprovalMessages closes the tenant's requests' messages whose
// approval is no longer waiting for their person: decided (by anyone), at
// a later level, expired or cancelled, or voted on by them. run (and step)
// narrow it to one approval; nil looks at all (the tick).
func (s *Server) closeApprovalMessages(ctx context.Context, tenant uuid.UUID, run *uuid.UUID, step string) error {
	var due []closingMessage
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT m.id, m.run_id, m.step_id, m.channel, m.message_id, m.user_id, w.name,
				COALESCE(NULLIF(taskiem_step_name(wv.definition, m.step_id), ''), m.step_id),
				r.workflow_id IN (SELECT t.workflow_id FROM triggers t WHERE t.type = 'storefront' AND t.storefront_action = 'order') AND m.step_id = 'decide',
				d.decision, COALESCE(u.name, ''), COALESCE(d.channel, ''), d.user_id, d.decided_at
			FROM approval_messages m
			JOIN approvals a ON a.run_id = m.run_id AND a.step_id = m.step_id
			JOIN runs r ON r.id = m.run_id JOIN workflows w ON w.id = r.workflow_id
			JOIN workflow_versions wv ON wv.workflow_id = r.workflow_id AND wv.version = r.version
			LEFT JOIN LATERAL (SELECT x.decision, x.channel, x.user_id, x.decided_at FROM approval_decisions x
				WHERE x.run_id = m.run_id AND x.step_id = m.step_id
				ORDER BY (x.user_id = m.user_id) DESC, x.decided_at DESC LIMIT 1) d ON true
			LEFT JOIN users u ON u.id = d.user_id
			WHERE m.tenant_id = $1 AND m.closed_at IS NULL AND ($2::uuid IS NULL OR (m.run_id = $2 AND m.step_id = $3))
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
			err := r.Scan(&c.id, &c.run, &c.step, &c.channel, &c.msg, &c.user, &c.workflow, &c.stepName, &c.shop, &decision, &c.by, &c.via, &c.byUser, &c.decidedAt)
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
		_, err = tx.Exec(ctx, `UPDATE approval_messages SET closed_at = now() WHERE tenant_id = $1 AND id = ANY ($2)`, tenant, ids)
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
		if err := s.closeApprovalMessage(ctx, tenant, name, c); err != nil {
			why := truncateErr(err)
			if dbErr := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
				_, err := tx.Exec(ctx, `UPDATE approval_messages SET close_error = $3 WHERE tenant_id = $1 AND id = $2`, tenant, c.id, why)
				return err
			}); dbErr != nil {
				errs = append(errs, dbErr)
			}
		}
	}
	return errors.Join(errs...)
}

// closeApprovalMessage says, on its chat app, how one request ended.
func (s *Server) closeApprovalMessage(ctx context.Context, tenant uuid.UUID, tenantName string, c closingMessage) error {
	ch, addr, err := s.chatAddrOf(ctx, c.channel, tenant, c.user)
	if err != nil {
		return err
	}
	l := s.chooseLang(ctx, tenant, addr, "").Tag
	words := approvalClosedWords(l, c)
	if c.channel == "whatsapp" {
		if c.byUser == c.user && c.via == "whatsapp" {
			return nil // they pressed it there: the chat answered them already
		}
		tpl := whatsapp.TplAlert
		link := strings.TrimRight(s.PublicURL, "/") + "/approvals"
		_, err := ch.Send(ctx, addr, whatsapp.Message{Tenant: tenant, Text: ch.Prefix(tenantName) + words, ReplyTo: c.msg, Template: &tpl,
			Vars: map[string]string{"tenant": tenantName, "title": words, "link": link}})
		return err
	}
	ed, ok := ch.(chatEditor)
	if !ok {
		return fmt.Errorf("%s cannot change a message", c.channel)
	}
	title := whatsapp.SafeText(c.workflow) + " · " + whatsapp.SafeText(c.stepName)
	return ed.Edit(ctx, addr, c.msg, whatsapp.Message{Tenant: tenant, Text: ch.Prefix(tenantName) + title + "\n\n" + words})
}

// approvalClosedWords say how a request ended: "Accepted by Ada, 14:02."
// on a shop's order, "Approved by Ada, 14:02." on anything else, or that
// it is closed (expired, cancelled).
func approvalClosedWords(l lang.Tag, c closingMessage) string {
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
