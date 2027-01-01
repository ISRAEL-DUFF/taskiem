package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/connectors/notify"
	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneydigest"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/plain"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/schools"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Approvals over WhatsApp (spec 11.1, 9.1). When an approval opens, each
// eligible approver with a bound number gets its subject (masked) with
// Approve and Reject buttons, each carrying a signed, single-use decision
// token bound to the run, step, level, approver and decision. A tap is
// checked twice (the token, and that the number it came from is that
// approver's) and then decided by runtime.Store.VoteApproval, the web
// app's path: roles, delegation, separation of duties, distinct approvers
// and step-up all apply. A policy needing step-up gets a short-lived link
// instead, where the approver confirms that exact decision in the web app
// with a passkey or authenticator code.

const waDecisionTTL = 24 * time.Hour

// RunWhatsApp sends approval requests and run outcomes until ctx ends
// (role api). With no WhatsApp, Telegram or Slack set up it runs all the
// same: a tool started in the chat with Taskiem on the web or the phone is
// answered from here too.
func (s *Server) RunWhatsApp(ctx context.Context) error {
	s.chatHooks()
	s.jobBegan(ctx, jobwatch.Chats)
	for {
		err := s.WhatsAppTick(ctx)
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("whatsapp notifier", "err", err)
		}
		s.jobBeat(ctx, jobwatch.Chats, err)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(5 * time.Second):
		}
	}
}

// WhatsAppTick sends what is due: approval requests to approvers with a
// bound number who have not had them, and how runs started from WhatsApp
// ended.
func (s *Server) WhatsAppTick(ctx context.Context) error {
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id FROM taskiem_wa_tenants() UNION SELECT tenant_id FROM taskiem_tg_tenants() UNION SELECT tenant_id FROM taskiem_slack_tenants() UNION SELECT tenant_id FROM taskiem_web_watch_tenants() UNION SELECT tenant_id FROM taskiem_customer_tool_tenants()`)
	if err != nil {
		return err
	}
	tenants, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	var errs []error
	// Orders at places that accept by themselves first: their requests to
	// accept are not sent to anyone (order_auto_accept.go).
	if _, err := s.AutoAcceptTick(ctx); err != nil {
		errs = append(errs, fmt.Errorf("auto-accept: %w", err))
	}
	// Voice-note transcripts past their retention (whatsapp_voice.go),
	// whether or not transcription is still on.
	if err := s.purgeTranscripts(ctx); err != nil {
		errs = append(errs, fmt.Errorf("transcripts: %w", err))
	}
	// Voice commands left unread, and recordings past their keeping time
	// (voice_commands.go).
	if err := s.voiceSweep(ctx); err != nil {
		errs = append(errs, fmt.Errorf("voice commands: %w", err))
	}
	// A rider's delivered said by voice waiting for a photo on an order no
	// longer theirs (voice_riders.go).
	if err := s.riderPhotoSweep(ctx); err != nil {
		errs = append(errs, fmt.Errorf("riders' photos: %w", err))
	}
	// The Taskiem conversation's history past its retention (chat_history.go).
	if err := s.purgeChatHistory(ctx); err != nil {
		errs = append(errs, fmt.Errorf("chat history: %w", err))
	}
	// Chat bindings silent too long (chat_dormant.go).
	if err := s.dormantSweep(ctx); err != nil {
		errs = append(errs, fmt.Errorf("dormant bindings: %w", err))
	}
	// Saved uploads never claimed, a day on (saved_files.go).
	if err := s.purgeSavedUploads(ctx); err != nil {
		errs = append(errs, fmt.Errorf("saved uploads: %w", err))
	}
	// Slack installs no business took (slack_install.go).
	if err := s.slackInstallSweep(ctx); err != nil {
		errs = append(errs, fmt.Errorf("slack installs: %w", err))
	}
	for _, t := range tenants {
		if err := s.waNotifyApprovals(ctx, t); err != nil {
			errs = append(errs, fmt.Errorf("tenant %s: approvals: %w", t, err))
		}
		if err := s.waNotifySchoolApprovals(ctx, t); err != nil {
			errs = append(errs, fmt.Errorf("tenant %s: school approvals: %w", t, err))
		}
		if err := s.waNotifyRuns(ctx, t); err != nil {
			errs = append(errs, fmt.Errorf("tenant %s: runs: %w", t, err))
		}
		// Customers' answers on the business's own number (made tools T5).
		if err := s.customerToolsNotify(ctx, t); err != nil {
			errs = append(errs, fmt.Errorf("tenant %s: customers' answers: %w", t, err))
		}
		if err := s.waDrainOutbox(ctx, t); err != nil {
			errs = append(errs, fmt.Errorf("tenant %s: outbox: %w", t, err))
		}
		// Requests decided, expired or cancelled since: closed on the chat
		// apps (approval_closed.go).
		if err := s.closeApprovalMessages(ctx, t, nil, ""); err != nil {
			errs = append(errs, fmt.Errorf("tenant %s: closing approvals: %w", t, err))
		}
	}
	return errors.Join(errs...)
}

type approvalTarget struct {
	run   uuid.UUID
	step  string
	level int
	user  uuid.UUID
	role  *string
	// channel is where the request goes ("whatsapp" or "telegram"), addr
	// the person's number or account there.
	channel string
	addr    string
	// orderStep: a request to accept or to finish a shop order (its
	// workflow's decide, done or done_paid step); held: not sent to its
	// person one by one now (order_days.go, heldOrderRequestsTx), but told
	// in a summary (order_held), or not at all (only what needs them).
	orderStep bool
	held      bool
	quiet     bool
	order     uuid.UUID
}

// waNotifyApprovals finds open approvals (requested in the last week) and
// the approvers who could decide them now: holders of the level's role or
// those it is delegated to, who have not voted, are not its makers, hold
// approval.decide and have a bound number.
func (s *Server) waNotifyApprovals(ctx context.Context, tenant uuid.UUID) error {
	var errs []error
	for _, channel := range s.chatChannelsOn() {
		if err := s.notifyApprovalsOn(ctx, tenant, channel); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", channel, err))
		}
	}
	return errors.Join(errs...)
}

// approversSQL finds who could decide open approvals now: %[1]s says which
// (a), and %[2]s for whom (c). $2 is the roles that work the orders. Whether
// each really may is their principal's to say (mayDecide).
const approversSQL = `WITH open AS (
	  SELECT a.run_id, a.step_id, a.level, a.role,
	         COALESCE((a.constraints->>'forbid_self_approval')::boolean, true) AS forbid_self,
	         COALESCE((a.constraints->>'distinct_approvers')::boolean, true) AS distinct_ap,
	         COALESCE((a.constraints->>'forbid_sole_approver')::boolean, false) AS forbid_sole
	    FROM approvals a WHERE a.status = 'open' AND %[1]s),
	cand AS (
	  SELECT o.run_id, o.step_id, o.level, o.role, o.forbid_self, o.distinct_ap, o.forbid_sole, m.user_id FROM open o
	    JOIN memberships m ON o.role IS NULL OR m.role IN (o.role, 'owner')
	  UNION
	  -- The shop's own order steps go to those who work the orders
	  -- too (order.handle: a cashier), by a built-in or own role.
	  SELECT o.run_id, o.step_id, o.level, o.role, o.forbid_self, o.distinct_ap, o.forbid_sole, m.user_id FROM open o
	    JOIN runs ro ON ro.id = o.run_id
	    JOIN memberships m ON true LEFT JOIN roles rr ON rr.tenant_id = m.tenant_id AND rr.name = m.role
	   WHERE ro.workflow_id IN (SELECT t.workflow_id FROM triggers t WHERE t.type = 'storefront' AND t.storefront_action = 'order') AND o.step_id IN ('decide', 'done', 'done_paid')
	     AND ((rr.name IS NULL AND m.role = ANY ($2)) OR rr.permissions && ARRAY['order.handle', 'storefront.manage'])
	  UNION
	  SELECT o.run_id, o.step_id, o.level, o.role, o.forbid_self, o.distinct_ap, o.forbid_sole, g.to_user FROM open o JOIN delegations g ON o.role = ANY (g.roles)
	     AND g.revoked_at IS NULL AND g.starts_at <= now() AND g.ends_at > now()
	     AND EXISTS (SELECT 1 FROM memberships m WHERE m.user_id = g.from_user AND m.role IN (o.role, 'owner')))
	SELECT DISTINCT c.run_id, c.step_id, c.level, c.user_id, c.role,
	       c.step_id IN ('decide', 'done', 'done_paid') AND r.workflow_id IN (SELECT t.workflow_id FROM triggers t WHERE t.type = 'storefront' AND t.storefront_action = 'order') FROM cand c
	  JOIN runs r ON r.id = c.run_id JOIN workflow_versions wv ON wv.workflow_id = r.workflow_id AND wv.version = r.version
	 WHERE %[2]s
	   AND NOT EXISTS (SELECT 1 FROM approval_decisions d WHERE d.run_id = c.run_id AND d.step_id = c.step_id
	                     AND (d.level = c.level OR c.distinct_ap) AND (d.user_id = c.user_id OR d.on_behalf_of = c.user_id))
	   AND NOT (c.forbid_self AND c.user_id::text IN (COALESCE(taskiem_actor_human(r.started_by), ''),
	                CASE WHEN wv.kept THEN '' ELSE COALESCE(taskiem_actor_human(wv.created_by), '') END,
	                CASE WHEN wv.kept THEN '' ELSE COALESCE(taskiem_actor_human(wv.published_by::text), '') END)
	            AND (c.forbid_sole OR NOT taskiem_sole_approver(c.role, c.user_id))
	            -- One of the two owners a withdrawal takes (vote).
	            AND NOT (wv.kept AND c.distinct_ap AND taskiem_approvers_short(c.role, c.user_id,
	                (SELECT CASE WHEN jsonb_typeof(a.levels) = 'array' THEN jsonb_array_length(a.levels) ELSE 0 END FROM approvals a WHERE a.run_id = c.run_id AND a.step_id = c.step_id))))
	 LIMIT 200`

// notifyApprovalsOn queues requests to the approvers linked on one channel
// who have not had them there.
func (s *Server) notifyApprovalsOn(ctx context.Context, tenant uuid.UUID, channel string) error {
	var targets []approvalTarget
	var name string
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&name); err != nil {
			return err
		}
		_, _ = tx.Exec(ctx, `DELETE FROM whatsapp_tokens WHERE expires_at < now() - interval '7 days'`)
		rows, err := tx.Query(ctx, fmt.Sprintf(approversSQL, "a.requested_at > now() - interval '7 days'", `NOT EXISTS (SELECT 1 FROM whatsapp_notices n WHERE n.run_id = c.run_id AND n.step_id = c.step_id AND n.level = c.level AND n.user_id = c.user_id
			                     AND n.channel = $1
			                     -- Set aside as not able to decide it: looked at again
			                     -- after an hour (a role given since).
			                     AND (n.error IS DISTINCT FROM 'may_not_decide' OR n.sent_at > now() - interval '1 hour'))`), channel, holdingAll(PermOrders))
		if err != nil {
			return err
		}
		targets, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (approvalTarget, error) {
			var t approvalTarget
			return t, r.Scan(&t.run, &t.step, &t.level, &t.user, &t.role, &t.orderStep)
		})
		if err != nil || len(targets) == 0 {
			return err
		}
		if err := heldOrderRequestsTx(ctx, tx, tenant, targets); err != nil {
			return err
		}
		users := make([]uuid.UUID, 0, len(targets))
		for _, t := range targets {
			users = append(users, t.user)
		}
		// The bell: every approver has one.
		if channel == "bell" {
			for i := range targets {
				targets[i].channel = channel
			}
			return nil
		}
		addrs, err := chatAddrsTx(ctx, tx, channel, users)
		if err != nil {
			return err
		}
		kept := targets[:0]
		for _, t := range targets {
			if a, ok := addrs[t.user]; ok {
				t.channel, t.addr = channel, a
				kept = append(kept, t)
			}
		}
		targets = kept
		return nil
	})
	if err != nil {
		return err
	}
	allowed := map[uuid.UUID]*Principal{}
	var errs []error
	var held []approvalTarget
	for _, t := range targets {
		p, seen := allowed[t.user]
		if !seen {
			p, _ = s.principalOf(ctx, tenant, t.user)
			allowed[t.user] = p
		}
		if p == nil || !p.mayDecide(t.role) && !(t.orderStep && t.role != nil && p.Can(PermOrders)) {
			// In the bell, one who may not decide it is set aside once, so
			// the same candidates do not fill every look (and crowd out
			// those after them).
			if t.channel == "bell" {
				if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
					_, err := tx.Exec(ctx, `INSERT INTO whatsapp_notices (tenant_id, run_id, step_id, level, user_id, channel, error) VALUES ($1, $2, $3, $4, $5, 'bell', 'may_not_decide')
						ON CONFLICT (run_id, step_id, level, user_id, channel) DO UPDATE SET sent_at = now() WHERE whatsapp_notices.error = 'may_not_decide'`,
						tenant, t.run, t.step, t.level, t.user)
					return err
				}); err != nil {
					errs = append(errs, err)
				}
			}
			continue
		}
		if t.held {
			held = append(held, t)
			continue
		}
		if err := s.waQueueApproval(ctx, tenant, t); err != nil {
			errs = append(errs, err)
		}
	}
	if len(held) > 0 {
		// Not sent one by one: set aside for good on this channel, and kept
		// for the person's next summary (once, whatever the channel), or
		// told nowhere for one who hears only what needs them. One write
		// for them all, so a burst's thousands do not crowd the sweep.
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			for _, t := range held {
				if _, err := tx.Exec(ctx, `INSERT INTO whatsapp_notices (tenant_id, run_id, step_id, level, user_id, channel, error) VALUES ($1, $2, $3, $4, $5, $6, 'summarised')
					ON CONFLICT (run_id, step_id, level, user_id, channel) DO NOTHING`, tenant, t.run, t.step, t.level, t.user, t.channel); err != nil {
					return err
				}
				if t.order == uuid.Nil {
					continue
				}
				var told *time.Time
				if t.quiet {
					now := time.Now()
					told = &now
				}
				if _, err := tx.Exec(ctx, `INSERT INTO order_held (tenant_id, user_id, run_id, step_id, order_id, told_at) VALUES ($1, $2, $3, $4, $5, $6)
					ON CONFLICT DO NOTHING`, tenant, t.user, t.run, t.step, t.order, told); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// approvalBellEvery is how often the bell looks for approvals waiting.
const approvalBellEvery = 15 * time.Second

// RunApprovalBell tells approvers in the bell of an approval waiting for them
// (once each, per level), whether or not a chat app is set up: the bell item
// is what pushes it to their phone and browser (docs/spec/mobile-app-m4.md N2).
func (s *Server) RunApprovalBell(ctx context.Context) {
	tick := time.NewTicker(approvalBellEvery)
	defer tick.Stop()
	s.jobBegan(ctx, jobwatch.Bell)
	for {
		err := s.ApprovalBellTick(ctx)
		if err != nil && ctx.Err() == nil {
			s.Logger.Warn("approvals: the bell", "err", err)
		}
		s.jobBeat(ctx, jobwatch.Bell, err)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// ApprovalBellTick tells, in the bell, each approver who has not been told of
// an approval waiting for them.
func (s *Server) ApprovalBellTick(ctx context.Context) error {
	rows, err := s.Store.Pool.Query(ctx, `SELECT taskiem_approval_tenants()`)
	if err != nil {
		return err
	}
	tenants, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	var errs []error
	for _, t := range tenants {
		if err := s.notifyApprovalsOn(ctx, t, "bell"); err != nil {
			errs = append(errs, fmt.Errorf("tenant %s: %w", t, err))
		}
	}
	return errors.Join(errs...)
}

// waQueueApproval queues an approval request for an approver once: the
// outbox sends it, and retries it if sending fails.
func (s *Server) waQueueApproval(ctx context.Context, tenant uuid.UUID, t approvalTarget) error {
	// An order to finish has its card in the Taskiem chat first.
	if err := s.finishCard(ctx, tenant, t); err != nil {
		s.Logger.Warn("chat: an order's card", "tenant", tenant, "run", t.run, "err", err)
	}
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		// A row that only set this person aside (they may decide it now) is
		// taken over; any other means another notifier has it.
		tag, err := tx.Exec(ctx, `INSERT INTO whatsapp_notices (tenant_id, run_id, step_id, level, user_id, channel) VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (run_id, step_id, level, user_id, channel) DO UPDATE SET error = NULL, sent_at = now() WHERE whatsapp_notices.error = 'may_not_decide'`,
			tenant, t.run, t.step, t.level, t.user, t.channel)
		if err != nil || tag.RowsAffected() == 0 {
			return err // another notifier has it
		}
		if t.channel == "bell" {
			// In the bell, which also pushes it (migration 00446).
			var name string
			if err := tx.QueryRow(ctx, `SELECT w.name FROM runs r JOIN workflows w ON w.id = r.workflow_id WHERE r.id = $1`, t.run).Scan(&name); err != nil {
				return err
			}
			title, body, link, err := s.finishNotice(ctx, tx, tenant, t)
			if err == nil && title == "" && t.orderStep {
				title, body, link, err = s.newOrderNotice(ctx, tx, tenant, t)
			}
			if err != nil {
				return err
			}
			if title == "" {
				title, body, link, err = paymentNotice(ctx, tx, tenant, t.run)
				if err != nil {
					return err
				}
			}
			if title == "" {
				title, body, link = "Approval waiting: "+name, "Open it to approve or decline.", "/approvals"
			}
			return notices.AddTx(ctx, tx, tenant, []uuid.UUID{t.user}, notices.Notice{Kind: notices.Setup, Level: notices.Warning,
				Title: title, Body: body, Link: link,
				Group: fmt.Sprintf("approval:%s:%s:%d", t.run, t.step, t.level)})
		}
		run, step, level := t.run, t.step, t.level
		_, err = whatsapp.Enqueue(ctx, tx, whatsapp.OutboxItem{Tenant: tenant, Channel: t.channel, Kind: whatsapp.OutboxApproval, User: t.user, Run: &run, Step: &step, Level: &level},
			outboxKey(t.channel, fmt.Sprintf("approval:%s:%s:%d:%s", t.run, t.step, t.level, t.user)))
		return err
	})
}

// paymentNotice is the bell's words for a payment waiting for an OK: who is
// paid, how much, and who asked; "" for any other run.
func paymentNotice(ctx context.Context, tx pgx.Tx, tenant, run uuid.UUID) (title, body, link string, err error) {
	var payee, needs string
	var kobo int64
	err = tx.QueryRow(ctx, `SELECT payee_title, amount_kobo, needs_ok FROM payments WHERE tenant_id = $1 AND run_id = $2 AND batch_id IS NULL`, tenant, run).Scan(&payee, &kobo, &needs)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", "", nil
	}
	if err != nil {
		return "", "", "", err
	}
	by, err := runAsker(ctx, tx, tenant, run)
	if err != nil {
		return "", "", "", err
	}
	body = "Open it to approve or decline."
	if by != "" {
		body = by + " asks. " + body
	}
	return "Approval waiting: pay " + payee + " " + invoicing.Naira(kobo), body, "/approvals", nil
}

// waDrainOutbox sends a tenant's due outbox messages (approval requests,
// run outcomes, alerts), each claimed once. A failure is recorded on its
// message and retried with backoff (whatsapp.FinishOutbox), never
// returned: only database errors are.
func (s *Server) waDrainOutbox(ctx context.Context, tenant uuid.UUID) error {
	// Small batches, so one is done well inside its lease, and a few of
	// them a tick.
	var errs []error
	for range 5 {
		items, err := whatsapp.ClaimOutbox(ctx, s.Store.Pool, tenant, whatsapp.OutboxBatch, nil)
		if err != nil {
			return errors.Join(append(errs, err)...)
		}
		errs = append(errs, s.waSendOutbox(ctx, tenant, items)...)
		if len(items) < whatsapp.OutboxBatch {
			break
		}
	}
	return errors.Join(errs...)
}

// waSendOutbox sends claimed items one after another, each only while it
// is still this sender's: the lease is checked and taken afresh before
// every send, so an item another notifier claimed meanwhile (a slow batch
// outlasting its lease) is left to it and never sent twice.
func (s *Server) waSendOutbox(ctx context.Context, tenant uuid.UUID, items []whatsapp.OutboxItem) []error {
	var errs []error
	for _, it := range items {
		held, err := whatsapp.HoldOutbox(ctx, s.Store.Pool, it)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if !held {
			continue
		}
		var sendErr error
		switch it.Kind {
		case whatsapp.OutboxApproval:
			sendErr = s.waSendApprovalItem(ctx, it)
		case outboxSchoolApproval:
			sendErr = s.sendSchoolApprovalItem(ctx, it)
		case schools.OutboxFamily:
			sendErr = s.sendSchoolFamilyItem(ctx, it)
		case whatsapp.OutboxRunOutcome:
			sendErr = s.waSendRunOutcome(ctx, it)
		case whatsapp.OutboxAlert:
			sendErr = s.sendAlertItem(ctx, it)
		case notify.OutboxNotice:
			sendErr = s.sendNoticeItem(ctx, it)
		case notify.OutboxMessage:
			sendErr = s.sendReachItem(ctx, it)
		case invoicing.OutboxInvoice:
			sendErr = s.sendInvoiceItem(ctx, it)
		case invoicing.OutboxBalance:
			sendErr = s.sendBalanceItem(ctx, it)
		case outboxReceipt:
			sendErr = s.sendReceiptItem(ctx, it)
		case dispatch.OutboxRider:
			sendErr = s.sendRiderItem(ctx, it)
		case matching.OutboxMatch:
			sendErr = s.sendMatchItem(ctx, it)
		case moneydigest.OutboxDaily:
			sendErr = s.sendMoneyDailyItem(ctx, it)
		case stock.OutboxEvening:
			sendErr = s.sendSalesEveningItem(ctx, it)
		case stock.OutboxSupplier:
			sendErr = s.sendSupplierItem(ctx, it)
		case outboxPayment, outboxPaymentBatch:
			sendErr = s.sendPayResultItem(ctx, it)
		case outboxPayroll:
			sendErr = s.sendPayrollItem(ctx, it)
		case outboxPayee:
			sendErr = s.sendPayeeItem(ctx, it)
		default:
			sendErr = fmt.Errorf("%w: unknown kind %q", whatsapp.ErrNothingToSend, it.Kind)
		}
		if sendErr != nil && !errors.Is(sendErr, whatsapp.ErrNothingToSend) && !errors.Is(sendErr, whatsapp.ErrFellBack) {
			s.Logger.Warn("whatsapp: send failed", "tenant", tenant, "kind", it.Kind, "message", it.ID, "attempt", it.Attempts, "err", sendErr)
		}
		if err := whatsapp.FinishOutbox(ctx, s.Store.Pool, it, sendErr, time.Now()); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

// waSendApprovalItem sends a queued approval request, with fresh decision
// tokens, if it is still open and the person may still decide it.
func (s *Server) waSendApprovalItem(ctx context.Context, it whatsapp.OutboxItem) error {
	if it.Run == nil || it.Step == nil || it.Level == nil {
		return fmt.Errorf("%w: incomplete", whatsapp.ErrNothingToSend)
	}
	var name string
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{it.Tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, it.Tenant).Scan(&name)
	}); err != nil {
		return err
	}
	var role *string
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{it.Tenant}, func(tx pgx.Tx) error {
		var err error
		role, err = currentApprovalRole(ctx, tx, *it.Run, *it.Step)
		return err
	}); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if p, _ := s.principalOf(ctx, it.Tenant, it.User); p == nil || !s.mayDecideStep(ctx, p, *it.Run, *it.Step, role) {
		return fmt.Errorf("%w: the person no longer decides approvals", whatsapp.ErrNothingToSend)
	}
	_, addr, err := s.chatAddrOf(ctx, it.Channel, it.Tenant, it.User)
	if err != nil {
		return err
	}
	t := approvalTarget{run: *it.Run, step: *it.Step, level: *it.Level, user: it.User, channel: it.Channel, addr: addr}
	return s.waSendApproval(ctx, tenantRef{ID: it.Tenant, Name: name}, t, false)
}

// waSendRunOutcome tells the person who started a run from WhatsApp how it
// ended.
func (s *Server) waSendRunOutcome(ctx context.Context, it whatsapp.OutboxItem) error {
	if it.Run == nil {
		return fmt.Errorf("%w: no run", whatsapp.ErrNothingToSend)
	}
	var name, status, wf, env, refused, why string
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{it.Tenant}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, it.Tenant).Scan(&name); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT r.status, w.name, r.environment FROM runs r JOIN workflows w ON w.id = r.workflow_id WHERE r.id = $1`, *it.Run).Scan(&status, &wf, &env); err != nil {
			return err
		}
		var err error
		refused, why, err = alerts.Refused(ctx, tx, *it.Run)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: the run is gone", whatsapp.ErrNothingToSend)
	}
	if err != nil {
		return err
	}
	ch, number, err := s.chatAddrOf(ctx, it.Channel, it.Tenant, it.User)
	if err != nil {
		return err
	}
	link := ""
	if s.PublicURL != "" {
		link = s.PublicURL + "/runs/" + it.Run.String()
	}
	// Inside the window the text is in the person's language; outside it,
	// the template Meta approved (TASKIEM_WHATSAPP_TEMPLATE_LANGUAGE).
	l := s.chooseLang(ctx, it.Tenant, number, "").Tag
	kind, outcome := "run_completed", "wa.outcome.completed"
	switch status {
	case "failed":
		kind, outcome = "run_failed", "wa.outcome.failed"
	case "needs_reconciliation":
		kind, outcome = "needs_reconciliation", "wa.outcome.needs_reconciliation"
	case "cancelled":
		kind, outcome = "run_cancelled", "wa.outcome.cancelled"
	}
	// Refused by its approver: said so, with who and why, not "completed".
	if status == "completed" && refused != "" {
		outcome = "wa.outcome.refused"
	}
	title := tr(l, outcome, "workflow", wf, "env", env)
	body := tr(l, "wa.outcome.body")
	if status == "completed" && refused != "" {
		body = why
	}
	// A tool's run answers with its answer (tools_answer.go): the person
	// who started it is the one it goes to.
	var buttons []whatsapp.Button
	var list *whatsapp.List
	if status == "completed" {
		if a, err := s.answerOf(ctx, it.Tenant, *it.Run, func(string, string) bool { return true }, chatRows); err == nil && a.Type != "outcome" {
			if words := toolAnswerWords(l, a); words != "" {
				title, body = words, ""
			}
			// A card's buttons as the chat's reply buttons (tools_buttons.go).
			buttons = chatButtons(a.Buttons)
			// A list's rows with their buttons (tools_rows.go): on WhatsApp a
			// list message, a row chosen offers its buttons; elsewhere a
			// button for each row's action.
			if rowsPressable(a) {
				if ch.Name() == "whatsapp" {
					title, list = answerListHead(l, a), answerList(l, *it.Run, a)
					if title == "" {
						title = wf // a list message has words over it
					}
				} else {
					buttons = rowButtons(a)
				}
			}
		}
	}
	// Why, in plain words: the step that failed (N5).
	if status == "failed" {
		if why := s.runFailureText(ctx, it.Tenant, *it.Run); why != "" {
			body = why + "\n" + body
		}
	}
	m := whatsapp.AlertMessage(name, kind, title, body, link, map[string]any{"workflow": wf, "environment": env})
	m.Tenant = it.Tenant
	m.Buttons, m.List = buttons, list
	if ch.OwnTenant() != uuid.Nil {
		m.Text = strings.TrimPrefix(m.Text, "["+name+"] ")
	}
	if _, err := ch.Send(ctx, number, m); err != nil {
		return fmt.Errorf("to %s: %w", whatsapp.MaskNumber(number), err)
	}
	return nil
}

// waSendApproval sends one approval request with fresh decision tokens.
// resend sends it again when the approver asks ("approvals").
func (s *Server) waSendApproval(ctx context.Context, tenant tenantRef, t approvalTarget, resend bool) error {
	var msg whatsapp.Message
	sent, finish := false, false
	// On WhatsApp, from the tenant's own number when it has one.
	wa, err := s.chatChannelFor(ctx, t.channel, tenant.ID)
	if err != nil {
		return err
	}
	l := s.chooseLang(ctx, tenant.ID, t.addr, "").Tag
	// Asked again by hand, a request the person made themselves is listed
	// too: said to be somebody else's to decide, with no buttons.
	var who *Principal
	if resend {
		if who, err = s.principalOf(ctx, tenant.ID, t.user); err != nil {
			return err
		}
	}
	notYours := false
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant.ID}, func(tx pgx.Tx) error {
		// The queued path recorded the notice when it queued the request;
		// a resend (the approver asked) records it now.
		if resend {
			if _, err := tx.Exec(ctx, `INSERT INTO whatsapp_notices (tenant_id, run_id, step_id, level, user_id, channel) VALUES ($1, $2, $3, $4, $5, $6)
				ON CONFLICT (run_id, step_id, level, user_id, channel) DO UPDATE SET sent_at = now(), error = NULL`, tenant.ID, t.run, t.step, t.level, t.user, t.channel); err != nil {
				return err
			}
		}
		var wf, env, stepName string
		var levels int
		var subject []byte
		var timeout *time.Time
		var sole bool
		err = tx.QueryRow(ctx, `SELECT w.name, r.environment, COALESCE(jsonb_array_length(a.levels), 1), a.subject, a.timeout_at, taskiem_step_name(wv.definition, a.step_id),
				COALESCE((a.constraints->>'forbid_sole_approver')::boolean, false) = false AND taskiem_sole_approver(a.role, $4)
			FROM approvals a JOIN runs r ON r.id = a.run_id JOIN workflows w ON w.id = r.workflow_id
			JOIN workflow_versions wv ON wv.workflow_id = r.workflow_id AND wv.version = r.version
			WHERE a.run_id = $1 AND a.step_id = $2 AND a.status = 'open' AND a.level = $3`, t.run, t.step, t.level, t.user).Scan(&wf, &env, &levels, &subject, &timeout, &stepName, &sole)
		if errors.Is(err, pgx.ErrNoRows) {
			return errApprovalClosed // decided meanwhile
		}
		if err != nil {
			return err
		}
		// An order to finish: what it needs next, not Approve and Reject.
		if m, ok, err := s.finishMessage(ctx, tx, tenant, t, l, wa.Prefix(tenant.Name)); err != nil || ok {
			msg, sent, finish = m, ok, ok
			return err
		}
		exp := time.Now().Add(waDecisionTTL)
		if timeout != nil && timeout.Before(exp) {
			exp = *timeout
		}
		exp = time.Unix(exp.Unix(), 0)
		if !exp.After(time.Now()) {
			return errApprovalClosed
		}
		var v any
		if len(subject) > 0 {
			if err := json.Unmarshal(subject, &v); err != nil {
				return err
			}
		}
		reorder := reorderOf(v)
		if m, ok := v.(map[string]any); ok && reorder != nil {
			delete(m, reordersField) // said beside them as words (chat_approval_reorder.go)
		}
		// Said before the buttons, as on the Approvals page: an account
		// the business has never paid, and who asks.
		var notes []string
		opened, err := pii.Open(ctx, s.Store.PII, tx, tenant.ID, v, pii.Taint{})
		if err != nil && !errors.Is(err, pii.ErrErased) {
			return err
		}
		if err == nil {
			first, err := s.firstPayment(ctx, tx, tenant.ID, env, opened)
			if err != nil {
				return err
			}
			if first {
				notes = append(notes, tr(l, "wa.approval.first_payment"))
			}
		}
		asker, err := runAsker(ctx, tx, tenant.ID, t.run)
		if err != nil {
			return err
		}
		if asker != "" {
			notes = append(notes, tr(l, "wa.approval.asked_by", "who", whatsapp.SafeText(asker)))
		}
		refused := ""
		if who != nil {
			if refused, err = s.voteRefusedTx(ctx, tx, who, t.run, t.step); err != nil {
				return err
			}
		}
		lines := whatsapp.SummaryLines(v, func(env map[string]any) (any, error) { return s.Store.PII.OpenTx(ctx, tx, tenant.ID, env) }, 10)
		notice := uuid.New()
		tokens := map[string]string{}
		for _, d := range []string{"approved", "rejected"} {
			if refused != "" {
				break
			}
			c := whatsapp.Claims{Tenant: tenant.ID, Nonce: whatsapp.NewNonce(), Purpose: whatsapp.PurposeDecide, Decision: d, Expires: exp,
				Run: t.run, Step: t.step, Level: t.level, User: t.user}
			if _, err := tx.Exec(ctx, `INSERT INTO whatsapp_tokens (nonce, tenant_id, purpose, run_id, step_id, level, user_id, decision, notice, expires_at, channel)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`, c.Nonce[:], tenant.ID, c.Purpose, t.run, t.step, t.level, t.user, d, notice, exp, t.channel); err != nil {
				return err
			}
			tokens[d] = s.chatSigner().Sign(c)
		}
		title := whatsapp.SafeText(wf) + " · " + whatsapp.SafeText(stepName)
		where := env
		if levels > 1 {
			where = fmt.Sprintf("%s, level %d of %d", env, t.level+1, levels)
		}
		shown := env
		if levels > 1 {
			shown = tr(l, "wa.approval.level", "env", env, "level", strconv.Itoa(t.level+1), "levels", strconv.Itoa(levels))
		}
		needed := tr(l, "wa.approval.needed", "title", title, "where", shown)
		// Real work is not said to be "prod", a word of ours.
		if env == "prod" {
			if needed = tr(l, "wa.approval.needed_live", "title", title); levels > 1 {
				needed = tr(l, "wa.approval.needed", "title", title, "where", tr(l, "wa.approval.level_live", "level", strconv.Itoa(t.level+1), "levels", strconv.Itoa(levels)))
			}
		}
		text := wa.Prefix(tenant.Name) + needed
		if len(lines) > 0 {
			text += "\n\n" + strings.Join(lines, "\n")
		}
		if sole {
			text += "\n\n" + tr(l, "wa.approval.sole")
		}
		if len(notes) > 0 {
			text += "\n\n" + strings.Join(notes, "\n")
		}
		if refused != "" {
			text += "\n\n" + refused + "."
			msg, sent, notYours = whatsapp.Message{Text: text, Tenant: tenant.ID}, true, true
			return nil
		}
		text += "\n\n" + approvalEndsWords(l, exp, timeout)
		if reorder != nil {
			text = wa.Prefix(tenant.Name) + reorderText(l, reorder, sole, exp)
			if timeout == nil || timeout.After(exp.Add(time.Minute)) {
				text = strings.TrimSuffix(text, tr(l, "wa.reorder.expires", "time", soonWords(l, exp))) + approvalEndsWords(l, exp, timeout)
			}
		}
		summary := strings.Join(lines, "; ")
		if summary == "" {
			summary = "No details."
		}
		if sole {
			summary = tr(l, "wa.approval.sole") + " " + summary
		}
		if len(notes) > 0 {
			summary = strings.Join(notes, " ") + " " + summary
		}
		tpl := whatsapp.TplApprovalRequest
		msg = whatsapp.Message{Text: text, Buttons: []whatsapp.Button{{ID: tokens["approved"], Title: tr(l, "button.approve")}, {ID: tokens["rejected"], Title: tr(l, "button.reject")}},
			Template: &tpl, Vars: map[string]string{"tenant": tenant.Name, "title": title, "summary": summary, "environment": where},
			Payloads: []string{tokens["approved"], tokens["rejected"]}, Tenant: tenant.ID}
		sent = true
		return nil
	})
	if errors.Is(err, errApprovalClosed) {
		if resend {
			return nil
		}
		return fmt.Errorf("%w: %w", whatsapp.ErrNothingToSend, err)
	}
	if err != nil || !sent {
		return err
	}
	id, sendErr := wa.Send(approvalSent(ctx, t.run, t.step), t.addr, msg)
	if sendErr == nil && !finish && !notYours {
		// Closed there once decided anywhere (approval_closed.go).
		s.keepApprovalMessage(ctx, tenant.ID, t, id)
	}
	if sendErr != nil {
		_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant.ID}, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE whatsapp_notices SET error = $5 WHERE run_id = $1 AND step_id = $2 AND level = $3 AND user_id = $4 AND channel = $6`,
				t.run, t.step, t.level, t.user, truncateErr(sendErr), t.channel)
			return err
		})
		return fmt.Errorf("to %s: %w", whatsapp.MaskNumber(t.addr), sendErr)
	}
	return nil
}

// approvalEndsWords say when a request ends, when it ends with its buttons
// (its own time limit); else that only the buttons stop, and the request
// waits on: a day after they were sent, "approvals" brings new ones.
func approvalEndsWords(l lang.Tag, buttons time.Time, timeout *time.Time) string {
	const at = "2 Jan 15:04"
	b := buttons.In(lagos()).Format(at)
	switch {
	case timeout == nil:
		return tr(l, "wa.approval.buttons_until", "time", b)
	case timeout.After(buttons.Add(time.Minute)):
		return tr(l, "wa.approval.buttons_until", "time", b) + " " + tr(l, "wa.approval.waits_until", "time", timeout.In(lagos()).Format(at))
	}
	return tr(l, "wa.approval.expires", "time", b)
}

// stepWords is a run's step by its name in the workflow, else its id.
func (s *Server) stepWords(ctx context.Context, tenant, run uuid.UUID, step string) string {
	name := ""
	_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT COALESCE(taskiem_step_name(wv.definition, $2), '') FROM runs r
			JOIN workflow_versions wv ON wv.workflow_id = r.workflow_id AND wv.version = r.version WHERE r.id = $1`, run, step).Scan(&name)
	})
	if name == "" {
		return step
	}
	return name
}

var errApprovalClosed = errors.New("the approval was decided or has expired")

// voteDetail is a vote's audit detail, marking a maker's approval allowed
// as the only person who could decide it.
func voteDetail(d map[string]any, res runtime.VoteResult) map[string]any {
	if res.SelfApproved {
		d["self_approved"] = true
	}
	return d
}

func truncateErr(err error) string {
	s := err.Error()
	if len(s) > 500 {
		s = s[:500]
	}
	return s
}

// waResendApprovals answers "approvals": what is waiting for the person,
// sent again with fresh buttons (at most three).
func (s *Server) waResendApprovals(ctx context.Context, c *chat) error {
	if !c.p.mayDecideAny() && !c.p.Can(PermSchoolApprove) {
		return c.say(ctx, s, c.t("wa.approvals.denied", "org", c.tenant.Name))
	}
	var targets []approvalTarget
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		// Those who work the orders decide the shop's order steps too, at
		// the places they work.
		mine, err := myPlacesTx(ctx, tx, c.p)
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT a.run_id, a.step_id, a.level FROM approvals a JOIN runs r ON r.id = a.run_id WHERE a.status = 'open'
			AND (($3 OR a.role = ANY ($1))
			  AND (a.role IS NULL OR a.role = ANY ($1) OR 'owner' = ANY ($1) OR EXISTS (SELECT 1 FROM delegations g WHERE g.to_user = $2 AND a.role = ANY (g.roles)
			    AND g.revoked_at IS NULL AND g.starts_at <= now() AND g.ends_at > now()
			    AND EXISTS (SELECT 1 FROM memberships m WHERE m.user_id = g.from_user AND m.role IN (a.role, 'owner'))))
			  OR $4 AND a.role IS NOT NULL AND `+fmt.Sprintf(shopOrderStep, "r", "a")+`)
			AND ($5::uuid[] IS NULL OR NOT EXISTS (SELECT 1 FROM storefront_orders o WHERE o.run_id = a.run_id AND o.place_id IS NOT NULL AND NOT o.place_id = ANY ($5)))
			AND NOT EXISTS (SELECT 1 FROM approval_decisions d WHERE d.run_id = a.run_id AND d.step_id = a.step_id AND d.level = a.level AND d.user_id = $2)
			ORDER BY a.requested_at LIMIT 3`, c.p.Roles, c.p.UserID, c.p.Can(PermApprovalDecide), c.p.Can(PermOrders), mine)
		if err != nil {
			return err
		}
		targets, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (approvalTarget, error) {
			t := approvalTarget{user: c.p.UserID, channel: c.ch.Name(), addr: c.addr}
			return t, r.Scan(&t.run, &t.step, &t.level)
		})
		return err
	})
	if err != nil {
		return err
	}
	// A school's requests waiting for this person (whatsapp_school_approvals.go).
	school, err := s.pendingSchoolRequestsFor(ctx, c)
	if err != nil {
		return err
	}
	if len(targets) == 0 && len(school) == 0 {
		return c.say(ctx, s, c.t("wa.approvals.none"))
	}
	for _, t := range targets {
		if c.said {
			// Asked by voice: the approvals, with their buttons, go to the
			// person's Taskiem chat, where they can be pressed.
			t.addr = webAddr(c.p.UserID)
		}
		if err := s.waSendApproval(ctx, c.tenant, t, true); err != nil {
			return err
		}
	}
	for _, id := range school {
		req := id
		if err := s.sendSchoolApprovalItem(ctx, whatsapp.OutboxItem{Tenant: c.tenant.ID, Channel: c.ch.Name(), Kind: outboxSchoolApproval, User: c.p.UserID, Run: &req}); err != nil && !errors.Is(err, whatsapp.ErrNothingToSend) {
			return err
		}
	}
	if c.said {
		return c.say(ctx, s, fmt.Sprintf("%d waiting for you: in your Taskiem chat, to approve or decline there.", len(targets)+len(school)))
	}
	return nil
}

// tokenRow is a decision token's stored claims.
type tokenRow struct {
	claims  whatsapp.Claims
	notice  uuid.UUID
	used    bool
	channel string // the chat channel it was sent on
}

var errTokenRefused = errors.New("this button or link is not valid any more")

// loadToken reads and verifies a token in its tenant: the MAC under the
// platform key over the header and the stored claims, and the expiry.
func (s *Server) loadToken(ctx context.Context, tx pgx.Tx, tok string, purpose string) (tokenRow, error) {
	var row tokenRow
	c, mac, err := whatsapp.ParseToken(tok)
	if err != nil {
		return row, errTokenRefused
	}
	var p string
	err = tx.QueryRow(ctx, `SELECT purpose, run_id, step_id, level, user_id, notice, used_at IS NOT NULL, channel FROM whatsapp_tokens WHERE nonce = $1 AND tenant_id = $2`,
		c.Nonce[:], c.Tenant).Scan(&p, &c.Run, &c.Step, &c.Level, &c.User, &row.notice, &row.used, &row.channel)
	if errors.Is(err, pgx.ErrNoRows) {
		return row, errTokenRefused
	}
	if err != nil {
		return row, err
	}
	if p != c.Purpose || p != purpose || s.chatSigner().Verify(c, mac, time.Now()) != nil {
		return row, errTokenRefused
	}
	row.claims = c
	return row, nil
}

// waDecide handles a tapped Approve or Reject button.
func (s *Server) waDecide(ctx context.Context, c *chat, tok string) error {
	h, _, err := whatsapp.ParseToken(tok)
	if err != nil {
		return c.say(ctx, s, c.t("wa.button_invalid"))
	}
	// The decision is in the tenant the token names, which may not be the
	// one the number is working in now; the person must belong to it.
	tenant := c.tenant
	p := c.p
	if h.Tenant != c.tenant.ID {
		i := -1
		for j, t := range c.tenants {
			if t.ID == h.Tenant {
				i = j
			}
		}
		if i < 0 {
			return c.say(ctx, s, c.t("wa.button_invalid"))
		}
		tenant = c.tenants[i]
		if p, err = s.principalOf(ctx, tenant.ID, c.p.UserID); err != nil {
			return s.waSay(ctx, c.ch, c.addr, tenant.Name, c.t("wa.cannot_act", "org", tenant.Name))
		}
	}
	say := func(text string) error { return s.waSay(ctx, c.ch, c.addr, tenant.Name, text) }
	var row tokenRow
	refusal := ""
	var level int
	var status string
	var role *string
	school, link := false, false
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant.ID}, func(tx pgx.Tx) error {
		var err error
		row, err = s.loadToken(ctx, tx, tok, whatsapp.PurposeDecide)
		switch {
		case errors.Is(err, errTokenRefused):
			refusal = "invalid"
			return nil
		case err != nil:
			return err
		case row.claims.User != p.UserID:
			// Sent to one approver, tapped from another's number.
			refusal = "wrong_sender"
			return nil
		case row.used:
			refusal = "used"
			return nil
		}
		// A school's request (whatsapp_school_approvals.go) has no run;
		// nor has a link request (chat_links.go), whose run is the link.
		link = strings.HasPrefix(row.claims.Step, linkStepPrefix)
		if school = row.claims.Step == schoolStep; !school && !link {
			if err := tx.QueryRow(ctx, `SELECT status, level, role FROM approvals WHERE run_id = $1 AND step_id = $2 FOR UPDATE`, row.claims.Run, row.claims.Step).Scan(&status, &level, &role); err != nil {
				return err
			}
		}
		// Single use: spending one button spends its pair.
		_, err = tx.Exec(ctx, `UPDATE whatsapp_tokens SET used_at = now() WHERE notice = $1 AND used_at IS NULL`, row.notice)
		return err
	})
	if err != nil {
		return err
	}
	if school && refusal == "" {
		return s.waSchoolDecide(ctx, c, tenant, p, row.claims)
	}
	if link {
		if refusal != "" {
			// A button not this person's, spent, or past the request: the
			// same words as for a request answered already.
			return say(c.t("link.gone"))
		}
		return s.waLinkDecide(ctx, c, tenant, p, row.claims)
	}
	if refusal != "" {
		if refusal != "invalid" {
			_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant.ID}, func(tx pgx.Tx) error {
				return waAudit(ctx, tx, c.ch.Name(), p, "approval.token.refused", row.claims.Run.String()+"/"+row.claims.Step, map[string]any{"reason": refusal})
			})
		}
		switch refusal {
		case "wrong_sender":
			return say(c.t("wa.approval.other_person"))
		case "used":
			return say(c.t("wa.approval.answered"))
		}
		return say(c.t("wa.approval.stale"))
	}
	switch {
	case status != "open":
		return say(c.t("wa.approval.already", "status", c.t("approval.status."+status)))
	case level != row.claims.Level:
		return say(c.t("wa.approval.next_level"))
	case !s.mayDecideStep(ctx, p, row.claims.Run, row.claims.Step, role):
		return say(c.t("wa.approval.denied", "org", tenant.Name))
	}
	return s.waVote(ctx, c, tenant, p, row.claims, "", "button")
}

// waVote records a decision made over WhatsApp, or hands it off for
// step-up.
func (s *Server) waVote(ctx context.Context, c *chat, tenant tenantRef, p *Principal, cl whatsapp.Claims, stepUp, via string) error {
	say := func(text string) error { return s.waSay(ctx, c.ch, c.addr, tenant.Name, text) }
	// One limited to places decides their places' orders only (phase 7).
	if err := s.runInMyPlaces(ctx, tenant.ID, p, cl.Run); err != nil {
		if errors.Is(err, errNotYourPlace) {
			return say(c.t("wa.approval.denied", "org", tenant.Name))
		}
		return err
	}
	ref := runtime.RunRef{ID: cl.Run, TenantID: tenant.ID}
	if err := s.mayFinish(ctx, tenant.ID, cl.Run, cl.Step, cl.Decision); err != nil {
		var no *storefront.NotOutError
		if errors.As(err, &no) {
			return say(notOutSay(c.lang.Tag, no))
		}
		return err
	}
	res, err := s.Store.VoteApproval(ctx, ref, cl.Step, runtime.Vote{UserID: p.UserID, Roles: s.orderVoteRoles(ctx, p, ref.ID, cl.Step), Decision: cl.Decision, Channel: c.ch.Name(), StepUp: stepUp,
		Audit: func(tx pgx.Tx, res runtime.VoteResult) error {
			return waAudit(ctx, tx, c.ch.Name(), p, "approval.decide", cl.Run.String()+"/"+cl.Step, voteDetail(map[string]any{"decision": cl.Decision, "result": res.Status,
				"level": res.Level + 1, "levels": res.Levels, "step_up": stepUp, "via": via}, res))
		}})
	var su *runtime.StepUpError
	switch {
	case errors.As(err, &su):
		// A policy that takes the WhatsApp PIN gets a PIN form bound to
		// this decision; anything stronger, or no PIN set, the web link.
		if su.Method == runtime.StepUpWhatsAppPIN {
			if sent, err := s.waSendPinFlow(ctx, c, tenant, p, cl); err != nil || sent {
				return err
			}
		}
		return s.waHandoff(ctx, c, tenant, cl)
	case errors.Is(err, runtime.ErrNotAllowed):
		_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant.ID}, func(tx pgx.Tx) error {
			return waAudit(ctx, tx, c.ch.Name(), p, "approval.decide.refused", cl.Run.String()+"/"+cl.Step, map[string]any{"decision": cl.Decision, "reason": err.Error(), "via": via})
		})
		reason := err.Error()
		if i := strings.LastIndex(reason, ": not allowed"); i > 0 {
			reason = reason[:i]
		}
		return say(c.t("wa.approval.not_recorded", "reason", reason))
	case errors.Is(err, runtime.ErrAlreadyDecided):
		return say(c.t("wa.approval.already_decided"))
	case errors.Is(err, runtime.ErrApprovalClosed):
		return say(c.t("wa.approval.closed"))
	case err != nil:
		return err
	}
	s.approvalDecided(ctx, tenant.ID, cl.Run, cl.Step)
	step := s.stepWords(ctx, tenant.ID, cl.Run, cl.Step)
	msg := c.t("wa.approval.recorded_approved", "step", step)
	if cl.Decision == "rejected" {
		msg = c.t("wa.approval.recorded_rejected", "step", step)
	}
	switch res.Status {
	case "approved":
		msg += " " + c.t("wa.approval.result_approved")
	case "rejected":
		msg += " " + c.t("wa.approval.result_rejected")
	default:
		msg += " " + c.t("wa.approval.result_waiting")
	}
	return say(msg)
}

// waHandoff sends a short-lived link to confirm the decision in the web
// app with a passkey or authenticator code (step-up; spec 11.2).
func (s *Server) waHandoff(ctx context.Context, c *chat, tenant tenantRef, cl whatsapp.Claims) error {
	if s.PublicURL == "" {
		return s.waSay(ctx, c.ch, c.addr, tenant.Name, c.t("wa.handoff.no_link"))
	}
	h := cl
	h.Purpose, h.Nonce = whatsapp.PurposeHandoff, whatsapp.NewNonce()
	h.Expires = time.Unix(time.Now().Add(waHandoffTTL).Unix(), 0)
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant.ID}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO whatsapp_tokens (nonce, tenant_id, purpose, run_id, step_id, level, user_id, decision, notice, expires_at, channel)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`, h.Nonce[:], tenant.ID, h.Purpose, h.Run, h.Step, h.Level, h.User, h.Decision, uuid.New(), h.Expires, c.ch.Name())
		return err
	})
	if err != nil {
		return err
	}
	if tenant.ID == c.tenant.ID {
		if err := s.saveSession(ctx, c, stateStepUp, chatData{Run: h.Run, Step: h.Step, Decision: h.Decision}, waHandoffTTL); err != nil {
			return err
		}
	}
	// The token travels in the fragment: browsers do not send it to
	// servers, so it stays out of access logs and Referer headers.
	link := s.PublicURL + "/handoff#" + s.chatSigner().Sign(h)
	verb := "approve"
	if h.Decision == "rejected" {
		verb = "reject"
	}
	step := whatsapp.SafeText(s.stepWords(ctx, tenant.ID, h.Run, h.Step))
	what := verb + " " + step
	tpl := whatsapp.TplStepUpLink
	_, err = c.ch.Send(ctx, c.addr, whatsapp.Message{
		Text:     c.ch.Prefix(tenant.Name) + c.t("wa.handoff."+verb, "step", step, "link", link),
		Template: &tpl, Vars: map[string]string{"tenant": tenant.Name, "what": what, "link": link}, Tenant: tenant.ID})
	return err
}

// --- step-up hand-off in the web app ---

// handoffFor loads a hand-off link's decision for the signed-in person.
func (s *Server) handoffFor(r *http.Request) (tokenRow, error) {
	p := principalFrom(r.Context())
	var row tokenRow
	if len(s.chatChannelsOn()) == 0 {
		return row, errWhatsAppOff
	}
	if p.UserID == uuid.Nil {
		return row, fmt.Errorf("%w: approvals are decided by people, not API keys", errForbidden)
	}
	tok := chi.URLParam(r, "token")
	h, _, err := whatsapp.ParseToken(tok)
	if err != nil {
		return row, fmt.Errorf("%w: %w", errBadRequest, errTokenRefused)
	}
	if h.Tenant != p.TenantID {
		return row, fmt.Errorf("%w: this link is for another organisation: sign in to it (switch organisation) and open the link again", errConflict)
	}
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		row, err = s.loadToken(r.Context(), tx, tok, whatsapp.PurposeHandoff)
		return err
	})
	switch {
	case errors.Is(err, errTokenRefused):
		return row, fmt.Errorf("%w: this link is not valid any more; tap the button in WhatsApp again", errBadRequest)
	case err != nil:
		return row, err
	case row.claims.User != p.UserID:
		return row, fmt.Errorf("%w: this link was sent to someone else", errForbidden)
	case row.used:
		return row, fmt.Errorf("%w: this link was already used", errConflict)
	}
	return row, nil
}

// getHandoff shows what the hand-off link decides.
func (s *Server) getHandoff(w http.ResponseWriter, r *http.Request) {
	row, err := s.handoffFor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	cl := row.claims
	out := map[string]any{"run_id": cl.Run, "step_id": cl.Step, "decision": cl.Decision, "level": cl.Level + 1, "expires_at": cl.Expires.UTC(), "tenant_id": p.TenantID}
	err = s.tx(r, func(tx pgx.Tx) error {
		var wf, env, status, name string
		var stepUp *string
		var subject []byte
		var levels int
		if err := tx.QueryRow(r.Context(), `SELECT w.name, r.environment, a.status, a.step_up, a.subject, COALESCE(jsonb_array_length(a.levels), 1),
				COALESCE(NULLIF(taskiem_step_name(wv.definition, a.step_id), ''), a.step_id)
			FROM approvals a JOIN runs r ON r.id = a.run_id JOIN workflows w ON w.id = r.workflow_id
			JOIN workflow_versions wv ON wv.workflow_id = r.workflow_id AND wv.version = r.version WHERE a.run_id = $1 AND a.step_id = $2`, cl.Run, cl.Step).
			Scan(&wf, &env, &status, &stepUp, &subject, &levels, &name); err != nil {
			return err
		}
		var v any
		if len(subject) > 0 {
			if err := json.Unmarshal(subject, &v); err != nil {
				return err
			}
		}
		// The approver sees what they decide on, as in their inbox.
		opened, err := pii.Open(r.Context(), s.Store.PII, tx, p.TenantID, v, pii.Taint{})
		if err != nil {
			return err
		}
		first, err := s.firstPayment(r.Context(), tx, p.TenantID, env, opened)
		if err != nil {
			return err
		}
		if first {
			out["first_payment"] = true
		}
		out["workflow"], out["environment"], out["status"], out["step_up"], out["subject"], out["levels"], out["step_name"] = wf, env, status, stepUp, maskSubjectAccounts(opened), levels, name
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// completeHandoff records the hand-off's decision with the step-up the
// approver just passed, through the same path as every decision.
func (s *Server) completeHandoff(w http.ResponseWriter, r *http.Request) {
	row, err := s.handoffFor(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var req struct {
		TOTP    string          `json:"totp,omitempty"`
		Passkey *credentialJSON `json:"passkey,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	cl := row.claims
	// One limited to places decides their places' orders only (phase 7).
	if err := s.runInMyPlaces(r.Context(), p.TenantID, p, cl.Run); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.mayFinish(r.Context(), p.TenantID, cl.Run, cl.Step, cl.Decision); err != nil {
		s.finishRefused(w, r, err)
		return
	}
	// Eligibility first: a refused vote does not use up the code or challenge.
	if req.TOTP != "" || req.Passkey != nil {
		if err := s.Store.CheckVote(r.Context(), runtime.RunRef{ID: cl.Run, TenantID: p.TenantID}, cl.Step,
			runtime.Vote{UserID: p.UserID, Roles: s.orderVoteRoles(r.Context(), p, cl.Run, cl.Step), Decision: cl.Decision, Channel: row.channel}); err != nil {
			s.voteRefused(w, r, err)
			return
		}
	}
	// A passkey must have been asked for this decision on this approval.
	stepUp, ok := s.checkStepUp(w, r, stepUpProof{TOTP: req.TOTP, Passkey: req.Passkey}, approvalScope(cl.Run, cl.Step, cl.Decision))
	if !ok {
		return
	}
	if stepUp == "" {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "confirm with your passkey or authenticator code", "step_up": "required"})
		return
	}
	res, err := s.Store.VoteApproval(r.Context(), runtime.RunRef{ID: cl.Run, TenantID: p.TenantID}, cl.Step,
		runtime.Vote{UserID: p.UserID, Roles: s.orderVoteRoles(r.Context(), p, cl.Run, cl.Step), Decision: cl.Decision, Channel: row.channel, IP: clientIP(r), StepUp: stepUp,
			Audit: func(tx pgx.Tx, res runtime.VoteResult) error {
				return auditTx(r, tx, "approval.decide", cl.Run.String()+"/"+cl.Step, voteDetail(map[string]any{"decision": cl.Decision, "result": res.Status,
					"level": res.Level + 1, "levels": res.Levels, "step_up": stepUp, "channel": row.channel, "via": "handoff"}, res))
			}})
	var su *runtime.StepUpError
	switch {
	case errors.As(err, &su):
		writeJSON(w, http.StatusForbidden, map[string]any{"error": su.Error(), "step_up": su.Method})
		return
	case errors.Is(err, runtime.ErrNotAllowed):
		s.fail(w, r, fmt.Errorf("%w: %w", errForbidden, err))
		return
	case errors.Is(err, runtime.ErrAlreadyDecided), errors.Is(err, runtime.ErrApprovalClosed):
		s.fail(w, r, fmt.Errorf("%w: %w", errConflict, err))
		return
	case err != nil:
		s.fail(w, r, err)
		return
	}
	var addr string
	err = s.tx(r, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `UPDATE whatsapp_tokens SET used_at = now() WHERE nonce = $1`, cl.Nonce[:]); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `DELETE FROM chat_sessions WHERE tenant_id = $1 AND user_id = $2 AND state = $3`, p.TenantID, p.UserID, stateStepUp); err != nil {
			return err
		}
		addrs, err := chatAddrsTx(r.Context(), tx, row.channel, []uuid.UUID{p.UserID})
		if err != nil {
			return err
		}
		addr = addrs[p.UserID]
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if addr != "" {
		var name string
		_ = s.tx(r, func(tx pgx.Tx) error {
			return tx.QueryRow(r.Context(), `SELECT name FROM tenants WHERE id = $1`, p.TenantID).Scan(&name)
		})
		// On WhatsApp inside the window only: a confirmation is not worth a
		// template.
		if ch, err := s.chatChannelFor(r.Context(), row.channel, p.TenantID); err == nil {
			l := s.chooseLang(r.Context(), p.TenantID, addr, "").Tag
			_, _ = ch.Send(r.Context(), addr, whatsapp.Message{Text: ch.Prefix(name) + tr(l, "wa.handoff.recorded", "step", whatsapp.SafeText(s.stepWords(r.Context(), p.TenantID, cl.Run, cl.Step)), "status", tr(l, "approval.status."+res.Status))})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"run_id": cl.Run, "step_id": cl.Step, "decision": cl.Decision, "status": res.Status, "level": res.Level + 1, "levels": res.Levels})
}

// --- how runs started from WhatsApp ended ---

func (s *Server) waNotifyRuns(ctx context.Context, tenant uuid.UUID) error {
	// Each ended run is marked and its message queued in one transaction:
	// the outbox sends it and retries it if sending fails.
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `UPDATE whatsapp_run_watches w SET notified_at = now() FROM runs r
			WHERE r.id = w.run_id AND w.notified_at IS NULL AND r.status IN ('completed', 'failed', 'cancelled', 'needs_reconciliation')
			RETURNING w.run_id, w.user_id, w.channel`)
		if err != nil {
			return err
		}
		type ended struct {
			run, user uuid.UUID
			channel   string
		}
		done, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (ended, error) {
			var e ended
			return e, r.Scan(&e.run, &e.user, &e.channel)
		})
		if err != nil {
			return err
		}
		for _, e := range done {
			run := e.run
			if _, err := whatsapp.Enqueue(ctx, tx, whatsapp.OutboxItem{Tenant: tenant, Channel: e.channel, Kind: whatsapp.OutboxRunOutcome, User: e.user, Run: &run},
				outboxKey(e.channel, "run:"+e.run.String()+":"+e.user.String())); err != nil {
				return err
			}
		}
		return nil
	})
}

// runFailureText is why a run failed, in plain words: its last failed
// step's error, naming the step by its name ("" when there is none).
func (s *Server) runFailureText(ctx context.Context, tenant, run uuid.UUID) string {
	var step string
	var payload, def []byte
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT step_id, payload FROM run_events WHERE run_id = $1 AND type = 'StepFailed' ORDER BY seq DESC LIMIT 1`, run).Scan(&step, &payload); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT wv.definition FROM runs r JOIN workflow_versions wv ON wv.workflow_id = r.workflow_id AND wv.version = r.version WHERE r.id = $1`, run).Scan(&def)
	})
	if err != nil {
		return ""
	}
	var p struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(payload, &p) != nil || p.Error.Message == "" {
		return ""
	}
	base, _, _ := strings.Cut(step, "[")
	name := plain.StepsOf(def).Name(base)
	if name == "" {
		name = strings.ReplaceAll(base, "_", " ")
	}
	return plain.RunError(name, p.Error.Message)
}
