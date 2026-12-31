package api

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/connectors/payrolla"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Payroll cards that update in place (docs/spec/chat-pay-people.md, "As
// built: cards updated in place"):
//
//   - every change of a run is heard once, wherever it was decided:
//     Taskiem's own (the web, the app, a chat) as it is made, and
//     Payrolla's events (run.computed, run.approved, run.rejected,
//     run.locked, run.payment_scheduled, run.cancelled, approval.recorded
//     with any via, and the payment's run.disbursement_started,
//     run.completed and run.partially_completed). payroll_run_changes keeps
//     each run's last status, so Taskiem's own decision and Payrolla's event
//     about it are one change; an event about a step the run has passed is
//     let go; a recalculation (run.computed) is always a change, as its
//     figures may be new;
//   - a change queues an edit of each card sent on Telegram or Slack
//     (payroll_card_sent: where it went, by the address's keyed hash, and
//     the message's id), done by the outbox, never on a webhook's request:
//     the card's words read again at the new status, its stale buttons
//     taken away and the next step's given to whoever may take it, its
//     Open link kept. A message too old or deleted is let go;
//   - the chat's live stream (chat_stream.go) says payroll_run {run_id} to
//     those who may see payroll, and an open card on the web or in the app
//     reads the run again;
//   - WhatsApp stays quiet (a business message can't be changed there):
//     a stale button, pressed, says what happened instead, and offers the
//     next step (payrollStale); Telegram the same, for a card not changed.

// Where a card went is kept 14 days, and a run's last change 60: both
// are swept with the chat history's retention (purgeChatHistory,
// taskiem_payroll_cards_purge), in every business.

// runRank orders a run's statuses: a run moves forward only, except
// between worked out and not (a rejection, a recalculation).
func runRank(st string) int {
	switch st {
	case "DRAFT", "COMPUTED":
		return 0
	case "APPROVED":
		return 1
	case "LOCKED":
		return 2
	case "DISBURSING":
		return 3
	case "COMPLETED", "PARTIALLY_COMPLETED", "FAILED":
		return 4
	case "CANCELLED":
		return 5
	}
	return -1
}

// runOver is a run whose card will not change again: paid in full, or
// cancelled. A run partly paid or failed is not over while its failed
// payments may be sent again (retry_failed puts it back to DISBURSING).
func runOver(st string) bool { return st == "COMPLETED" || st == "CANCELLED" }

// runRetried is a run's failed payments sent again: back to paying from
// partly paid or failed, which its rank alone would take for a late
// event.
func runRetried(prev, st string) bool {
	return st == "DISBURSING" && (prev == "PARTIALLY_COMPLETED" || prev == "FAILED")
}

// runMove is a change of a run, as heard.
type runMove struct {
	Run, Status string
	// Figures: its figures may be new though its status is not (a
	// recalculation, a bonus).
	Figures bool
	// By and Via are who decided it and where ("Taskiem", "Payrolla"),
	// when known.
	By, Via string
	// SentBack is a rejection, with the approver's Note.
	SentBack bool
	Note     string
}

// approvalStatus is the status an approval.recorded leaves a run at, for
// one that carries no run.
func approvalStatus(action string) string {
	switch action {
	case "approved":
		return "APPROVED"
	case "locked":
		return "LOCKED"
	case "rejected":
		return "DRAFT"
	}
	return ""
}

// payrollRunMovedTx keeps a run's change and, when it is news, queues the
// edits of its cards on Telegram and Slack. It says whether it was news.
func payrollRunMovedTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, m runMove) (bool, error) {
	if m.Run == "" || runRank(m.Status) < 0 {
		return false, nil
	}
	m.By, m.Via = cutRunes(strings.TrimSpace(m.By), 120), cutRunes(strings.TrimSpace(m.Via), 60)
	m.Note = cutRunes(strings.TrimSpace(m.Note), 300)
	var prev, prevBy, prevVia, prevNote string
	err := tx.QueryRow(ctx, `SELECT status, by_name, via, note FROM payroll_run_changes WHERE tenant_id = $1 AND kind = 'run' AND subject_id = $2 FOR UPDATE`, tenant, m.Run).Scan(&prev, &prevBy, &prevVia, &prevNote)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
	case err != nil:
		return false, err
	case runRank(m.Status) < runRank(prev) && !runRetried(prev, m.Status):
		// An event about a step the run has passed (heard late).
		return false, nil
	case m.Status == prev && !m.Figures:
		// Heard already (Taskiem's own decision, then Payrolla's event
		// about it): who decided and where are kept once known.
		if (m.By != "" && prevBy == "") || (m.Via != "" && prevVia == "") || (m.Note != "" && prevNote == "") {
			_, err := tx.Exec(ctx, `UPDATE payroll_run_changes SET by_name = CASE WHEN by_name = '' THEN $3 ELSE by_name END,
				via = CASE WHEN via = '' THEN $4 ELSE via END, note = CASE WHEN note = '' THEN $5 ELSE note END WHERE tenant_id = $1 AND kind = 'run' AND subject_id = $2`, tenant, m.Run, m.By, m.Via, m.Note)
			return false, err
		}
		return false, nil
	}
	var at time.Time
	if err := tx.QueryRow(ctx, `INSERT INTO payroll_run_changes (tenant_id, kind, subject_id, status, by_name, via, note, sent_back) VALUES ($1, 'run', $2, $3, $4, $5, $6, $7)
		ON CONFLICT (tenant_id, kind, subject_id) DO UPDATE SET
			by_name = CASE WHEN payroll_run_changes.status = EXCLUDED.status AND EXCLUDED.by_name = '' THEN payroll_run_changes.by_name ELSE EXCLUDED.by_name END,
			via = CASE WHEN payroll_run_changes.status = EXCLUDED.status AND EXCLUDED.via = '' THEN payroll_run_changes.via ELSE EXCLUDED.via END,
			note = CASE WHEN payroll_run_changes.status = EXCLUDED.status AND EXCLUDED.note = '' THEN payroll_run_changes.note ELSE EXCLUDED.note END,
			sent_back = payroll_run_changes.sent_back + EXCLUDED.sent_back,
			status = EXCLUDED.status, changed_at = clock_timestamp()
		RETURNING changed_at`, tenant, m.Run, m.Status, m.By, m.Via, m.Note, map[bool]int{true: 1}[m.SentBack]).Scan(&at); err != nil {
		return false, err
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT user_id, channel FROM payroll_card_sent WHERE tenant_id = $1 AND kind = 'run' AND subject_id = $2 AND sent_at >= now() - interval '14 days'`, tenant, m.Run)
	if err != nil {
		return false, err
	}
	type to struct {
		user    uuid.UUID
		channel string
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (to, error) {
		var x to
		return x, r.Scan(&x.user, &x.channel)
	})
	if err != nil {
		return false, err
	}
	ref := string(mustJSON(payrollNews{Run: m.Run, Event: "edit"}))
	for _, x := range list {
		it := whatsapp.OutboxItem{Tenant: tenant, Channel: x.channel, Kind: outboxPayroll, User: x.user, Reference: &ref}
		if _, err := whatsapp.Enqueue(ctx, tx, it, fmt.Sprintf("payroll:edit:%s:%d:%s:%s", m.Run, at.UnixMicro(), x.user, x.channel)); err != nil {
			return false, err
		}
	}
	return true, nil
}

// sentBackTimes is how often a run was sent back, as heard: the card told
// when it is worked out again is new each time.
func sentBackTimes(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, run string) (int, error) {
	var n int
	err := tx.QueryRow(ctx, `SELECT sent_back FROM payroll_run_changes WHERE tenant_id = $1 AND kind = 'run' AND subject_id = $2`, tenant, run).Scan(&n)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return n, err
}

// sentBackWords says who sent a run at DRAFT back, and why; "" when it is
// there because Payrolla could not work it out.
func (s *Server) sentBackWords(ctx context.Context, l lang.Tag, tenant uuid.UUID, run string) string {
	var by, note string
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT by_name, note FROM payroll_run_changes WHERE tenant_id = $1 AND kind = 'run' AND subject_id = $2 AND status = 'DRAFT' AND sent_back > 0 AND (by_name <> '' OR note <> '')`,
			tenant, run).Scan(&by, &note)
	}); err != nil {
		return ""
	}
	if by == "" {
		by = tr(l, "payroll.someone")
	}
	if note == "" {
		return tr(l, "payroll.sent_back_no_note", "by", by)
	}
	return tr(l, "payroll.sent_back", "by", by, "note", strings.TrimRight(note, ". "))
}

// ownMove is a change Taskiem made, as p (wr's name), to run, which
// Payrolla answered at status: figures when its figures may be new.
func ownMove(run, status string, figures bool, wr payrolla.Write) runMove {
	m := runMove{Run: run, Status: status, Figures: figures}
	if !figures {
		m.By, m.Via = wr.Name, "Taskiem"
	}
	return m
}

// payrollRunMoved keeps a change Taskiem made itself (the run as Payrolla
// answered it), after it is made; a failure is logged, never the
// change's.
func (s *Server) payrollRunMoved(ctx context.Context, tenant uuid.UUID, m runMove) {
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := payrollRunMovedTx(ctx, tx, tenant, m)
		return err
	}); err != nil {
		s.Logger.Warn("payroll: keeping a run's change", "tenant", tenant, "err", err)
	}
}

// keepPayrollCard remembers where a run's card was sent on Telegram or
// Slack (the address by its keyed hash, the message's id), to be changed
// in place.
func (s *Server) keepPayrollCard(ctx context.Context, tenant, user uuid.UUID, channel, addr, id string, r payrolla.Run) {
	if (channel != "telegram" && channel != "slack") || id == "" || len(id) > 64 || user == uuid.Nil || r.ID == "" {
		return
	}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO payroll_card_sent (tenant_id, user_id, channel, address_hash, message_id, kind, subject_id, status_shown) VALUES ($1, $2, $3, $4, $5, 'run', $6, $7)
			ON CONFLICT DO NOTHING`, tenant, user, channel, s.chatAddrHash(tenant, channel, addr), id, r.ID, cutRunes(r.Status, 32))
		return err
	}); err != nil {
		s.Logger.Warn("payroll: keeping where a card went", "tenant", tenant, "channel", channel, "err", err)
	}
}

// payrollCardMessage is a run's card as sent on Telegram or Slack: its
// words for p at the run's status, the buttons p may press there, and the
// link to its page (a button on Telegram, a line on Slack).
func (s *Server) payrollCardMessage(ctx context.Context, l lang.Tag, p *Principal, cl *payrolla.Client, r payrolla.Run, ch chatChannel, business, note string) whatsapp.Message {
	text, buttons, link := s.payrollCardWords(ctx, l, p, cl, r, ch.Name())
	if note != "" {
		text = note + "\n\n" + text
	}
	if ch.Name() == "telegram" {
		return whatsapp.Message{Text: ch.Prefix(business) + text, Buttons: buttons, Link: &whatsapp.LinkButton{Title: tr(l, "payroll.button.open"), URL: link}}
	}
	return whatsapp.Message{Text: ch.Prefix(business) + text + "\n\n" + tr(l, "payroll.card.open", "url", link), Buttons: buttons}
}

// editPayrollCards changes, in place, the cards of r sent to the outbox
// item's person on its channel, at the address they have now: the words
// at its status, the buttons they may press now. A card that can't be
// changed (too old, deleted) is let go; once the run is over its cards
// are forgotten.
func (s *Server) editPayrollCards(ctx context.Context, it whatsapp.OutboxItem, p *Principal, ch chatChannel, addr string, l lang.Tag, business string, cl *payrolla.Client, r payrolla.Run) error {
	ed, ok := ch.(chatEditor)
	if !ok {
		return fmt.Errorf("%w: %s can't change a message", whatsapp.ErrNothingToSend, it.Channel)
	}
	hash := s.chatAddrHash(it.Tenant, it.Channel, addr)
	var ids []string
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{it.Tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT message_id FROM payroll_card_sent WHERE tenant_id = $1 AND user_id = $2 AND channel = $3 AND kind = 'run' AND subject_id = $4 AND address_hash = $5
			ORDER BY sent_at`, it.Tenant, it.User, it.Channel, r.ID, hash)
		if err != nil {
			return err
		}
		ids, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	}); err != nil {
		return err
	}
	if len(ids) == 0 {
		return fmt.Errorf("%w: no card to change", whatsapp.ErrNothingToSend)
	}
	m := s.payrollCardMessage(ctx, l, p, cl, r, ch, business, "")
	m.Tenant = it.Tenant
	for _, id := range ids {
		if err := ed.Edit(ctx, addr, id, m); err != nil {
			s.Logger.Info("payroll: a card not changed in place", "tenant", it.Tenant, "channel", it.Channel, "err", err)
		}
	}
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{it.Tenant}, func(tx pgx.Tx) error {
		if runOver(r.Status) {
			_, err := tx.Exec(ctx, `DELETE FROM payroll_card_sent WHERE tenant_id = $1 AND kind = 'run' AND subject_id = $2`, it.Tenant, r.ID)
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE payroll_card_sent SET status_shown = $5 WHERE tenant_id = $1 AND user_id = $2 AND channel = $3 AND kind = 'run' AND subject_id = $4`,
			it.Tenant, it.User, it.Channel, r.ID, cutRunes(r.Status, 32))
		return err
	})
}

// payrollDecidedBy is who decided a run's last change and where, as
// heard ("", "" when not known).
func (s *Server) payrollDecidedBy(ctx context.Context, tenant uuid.UUID, run, status string) (by, via string) {
	_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT by_name, via FROM payroll_run_changes WHERE tenant_id = $1 AND kind = 'run' AND subject_id = $2 AND status = $3`, tenant, run, status).Scan(&by, &via)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	})
	return by, via
}

// payrollWant is the status a card's button is for.
func payrollWant(action string) string {
	switch action {
	case payrolla.ActionApprove, "reject":
		return "COMPUTED"
	case payrolla.ActionLock:
		return "APPROVED"
	}
	return ""
}

// payrollStale answers a card's button pressed after the run moved on
// (decided on the web, in the app, another chat or Payrolla), from the
// run's status now and before anything is asked of Payrolla: what
// happened, and the next step where this person may take it. False when
// the run is still at the button's step.
func (s *Server) payrollStale(ctx context.Context, c *chat, r payrolla.Run, action string) (bool, error) {
	want := payrollWant(action)
	if want == "" || r.Status == want {
		return false, nil
	}
	period := periodWords(r.PeriodStart, r.PeriodEnd)
	by, via := s.payrollDecidedBy(ctx, c.tenant.ID, r.ID, r.Status)
	by = whatsapp.SafeText(by)
	may := c.p.Can(PermPayrollApprove) && codeThread(c)
	var buttons []whatsapp.Button
	var words string
	switch r.Status {
	case "APPROVED":
		switch {
		case by != "" && via != "":
			words = c.t("payroll.stale.approved_by_in", "period", period, "by", by, "where", via)
		case by != "":
			words = c.t("payroll.stale.approved_by", "period", period, "by", by)
		default:
			words = c.t("payroll.stale.approved", "period", period)
		}
		if may {
			words += " " + c.t("payroll.stale.lock_ask")
			buttons = []whatsapp.Button{{ID: payrollButton("l", r), Title: c.t("payroll.button.lock")}}
		}
	case "LOCKED":
		words = c.t("payroll.stale.locked", "period", period, "date", dayWords(r.PayDate))
	case "CANCELLED":
		words = c.t("payroll.stale.cancelled", "period", period)
	case "DRAFT":
		if by != "" {
			words = c.t("payroll.stale.sent_back_by", "period", period, "by", by)
		} else {
			words = c.t("payroll.stale.draft", "period", period)
		}
	case "COMPUTED":
		words = c.t("payroll.stale.waiting", "period", period)
		if may {
			buttons = []whatsapp.Button{{ID: payrollButton("a", r), Title: c.t("payroll.button.approve")}, {ID: payrollPrefix + "r:" + r.ID, Title: c.t("payroll.button.reject")}}
		}
	default:
		words = c.t("payroll.stale.now", "period", period, "state", runStateWords(c.lang.Tag, r.Status))
	}
	return true, c.say(ctx, s, words, buttons...)
}

// payrollChangedSince are the runs that changed after since, for the
// chat's live stream (ids only, never figures), oldest first.
func payrollChangedSince(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, since time.Time, limit int) ([]payrollChanged, error) {
	rows, err := tx.Query(ctx, `SELECT subject_id, changed_at FROM payroll_run_changes WHERE tenant_id = $1 AND kind = 'run' AND changed_at > $2 ORDER BY changed_at LIMIT $3`, tenant, since, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (payrollChanged, error) {
		var x payrollChanged
		return x, r.Scan(&x.Run, &x.At)
	})
}

// payrollChanged is one run's change, as the stream says it.
type payrollChanged struct {
	Run string    `json:"run_id"`
	At  time.Time `json:"-"`
}
