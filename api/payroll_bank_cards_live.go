package api

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/connectors/payrolla"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Account change cards that update in place (docs/spec/chat-pay-people.md,
// "As built: cards updated in place"), as a payroll's do
// (payroll_cards_live.go):
//
//   - each decision of a held salary account change is heard once,
//     wherever it was made: Taskiem's own (approved with a code or
//     rejected, on the web, in the app or a chat) as it is made, and
//     Payrolla's events (employee.bank_change_approved and _rejected, and
//     approval.recorded about a bank change, with who and where).
//     payroll_run_changes keeps it (kind bank_change: the status, who and
//     where, the employee's name; never an account), so Taskiem's own
//     decision and Payrolla's events about it are one;
//   - a decision queues an edit of each message that showed the change
//     with buttons on Telegram or Slack (payroll_card_sent, kind
//     bank_change: the alert telling an approver it waits, and the
//     "account changes" list), done by the outbox, never on a webhook's
//     request: the change's line says what happened ("Musa Ali: approved
//     by Ada Obi in Taskiem."), its Approve taken away; the others still
//     waiting keep theirs. A message too old or deleted is let go;
//   - the chat's live stream says payroll_bank_change {change_id} to those
//     who may see account changes, and the web's and the app's Account
//     changes read the list again;
//   - a held change replaced by a newer one asked for the same employee
//     (Payrolla marks it REPLACED and sends no event of its own) is heard
//     from the newer one: employee.bank_change_requested, or Taskiem's own
//     ask (on the web, in the app, the employee's My pay). Each earlier
//     change of theirs that a message showed (payroll_card_sent keeps
//     Payrolla's id of the employee: an id, never an account) is decided
//     REPLACED, with no one, and goes the same way ("Musa Ali: replaced by
//     a newer request.");
//   - WhatsApp stays quiet: a stale Approve (pr:b:<change>), pressed, says
//     what happened before Payrolla is asked for a code (bankStale);
//     Telegram the same, for a message not changed.

// Statuses a held change is decided at.
const (
	bankApproved = "APPROVED"
	bankRejected = "REJECTED"
	// bankReplaced is a held change a newer one for the same employee
	// replaced: decided by no one.
	bankReplaced = "REPLACED"
)

// bankMove is a held account change decided, as heard.
type bankMove struct {
	Change, Status string
	// Employee is the employee's name, when known.
	Employee string
	// By and Via are who decided it and where ("Taskiem", "Payrolla"),
	// when known.
	By, Via string
	// Note is why it was rejected, when typed in Taskiem (Payrolla's
	// events do not carry it).
	Note string
}

// eventBankEdit is the outbox's payroll item for an account change's
// messages changed in place (payrollNews.Run is the change's id).
const eventBankEdit = "bank_edit"

// payrollBankDecidedTx keeps a held change's decision and, when it is
// news, queues the edits of the messages that showed it on Telegram and
// Slack. It says whether it was news. A change is decided once: a later
// event about it only fills in who, where and the employee's name; except
// that an approval or rejection heard after it was taken for replaced (a
// newer request heard before Payrolla's event about the older one's
// decision) is the decision, and news.
func payrollBankDecidedTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, m bankMove) (bool, error) {
	if m.Change == "" || len(m.Change) > 64 || !slices.Contains([]string{bankApproved, bankRejected, bankReplaced}, m.Status) {
		return false, nil
	}
	m.By, m.Via, m.Employee = cutRunes(strings.TrimSpace(m.By), 120), cutRunes(strings.TrimSpace(m.Via), 60), cutRunes(strings.TrimSpace(m.Employee), 120)
	m.Note = cutRunes(strings.TrimSpace(m.Note), 300)
	var at time.Time
	err := tx.QueryRow(ctx, `INSERT INTO payroll_run_changes (tenant_id, kind, subject_id, status, by_name, via, employee, note) VALUES ($1, 'bank_change', $2, $3, $4, $5, $6, $7)
		ON CONFLICT (tenant_id, kind, subject_id) DO UPDATE SET status = EXCLUDED.status, by_name = EXCLUDED.by_name, via = EXCLUDED.via, note = EXCLUDED.note,
			employee = CASE WHEN payroll_run_changes.employee = '' THEN EXCLUDED.employee ELSE payroll_run_changes.employee END, changed_at = clock_timestamp()
			WHERE payroll_run_changes.status = 'REPLACED' AND EXCLUDED.status <> 'REPLACED'
		RETURNING changed_at`, tenant, m.Change, m.Status, m.By, m.Via, m.Employee, m.Note).Scan(&at)
	if errors.Is(err, pgx.ErrNoRows) {
		// Heard already (Taskiem's own decision, then Payrolla's events
		// about it): who, where and whose are kept once known.
		_, err := tx.Exec(ctx, `UPDATE payroll_run_changes SET
				by_name = CASE WHEN by_name = '' AND status = $3 THEN $4 ELSE by_name END,
				via = CASE WHEN via = '' AND status = $3 THEN $5 ELSE via END,
				employee = CASE WHEN employee = '' THEN $6 ELSE employee END,
				note = CASE WHEN note = '' AND status = $3 THEN $7 ELSE note END
			WHERE tenant_id = $1 AND kind = 'bank_change' AND subject_id = $2 AND ((by_name = '' AND $4 <> '') OR (via = '' AND $5 <> '') OR (employee = '' AND $6 <> '') OR (note = '' AND $7 <> ''))`,
			tenant, m.Change, m.Status, m.By, m.Via, m.Employee, m.Note)
		return false, err
	}
	if err != nil {
		return false, err
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT user_id, channel FROM payroll_card_sent WHERE tenant_id = $1 AND kind = 'bank_change' AND subject_id = $2
		AND sent_at >= now() - interval '14 days'`, tenant, m.Change)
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
	ref := string(mustJSON(payrollNews{Run: m.Change, Event: eventBankEdit}))
	for _, x := range list {
		it := whatsapp.OutboxItem{Tenant: tenant, Channel: x.channel, Kind: outboxPayroll, User: x.user, Reference: &ref}
		if _, err := whatsapp.Enqueue(ctx, tx, it, fmt.Sprintf("payroll:bank_edit:%s:%s:%s:%s", m.Change, m.Status, x.user, x.channel)); err != nil {
			return false, err
		}
	}
	return true, nil
}

// payrollBankDecided keeps a decision Taskiem made itself, after it is
// made; a failure is logged, never the decision's.
func (s *Server) payrollBankDecided(ctx context.Context, tenant uuid.UUID, m bankMove) {
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := payrollBankDecidedTx(ctx, tx, tenant, m)
		return err
	}); err != nil {
		s.Logger.Warn("payroll: keeping an account change's decision", "tenant", tenant, "err", err)
	}
}

// payrollBankReplacedTx decides, as replaced, the earlier held changes of
// employee (Payrolla's id) that a message on Telegram or Slack showed and
// that are not yet known to be decided, other than keep (the newer change,
// and any Payrolla still has waiting). name is the employee's, when known.
// It says how many were news.
func payrollBankReplacedTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, employee string, keep []string, name string) (int, error) {
	if employee == "" || len(employee) > 64 {
		return 0, nil
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT c.subject_id FROM payroll_card_sent c WHERE c.tenant_id = $1 AND c.kind = 'bank_change' AND c.employee_id = $2
		AND NOT (c.subject_id = ANY ($3)) AND NOT EXISTS (SELECT 1 FROM payroll_run_changes r WHERE r.tenant_id = c.tenant_id AND r.kind = 'bank_change' AND r.subject_id = c.subject_id)
		ORDER BY c.subject_id`, tenant, employee, keep)
	if err != nil {
		return 0, err
	}
	earlier, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return 0, err
	}
	n := 0
	for _, id := range earlier {
		news, err := payrollBankDecidedTx(ctx, tx, tenant, bankMove{Change: id, Status: bankReplaced, Employee: name})
		if err != nil {
			return n, err
		}
		if news {
			n++
		}
	}
	return n, nil
}

// payrollBankReplaced is payrollBankReplacedTx for a change Taskiem itself
// just asked for (change): a failure is logged, never the ask's.
func (s *Server) payrollBankReplaced(ctx context.Context, tenant uuid.UUID, employee, change, name string) {
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := payrollBankReplacedTx(ctx, tx, tenant, employee, []string{change}, name)
		return err
	}); err != nil {
		s.Logger.Warn("payroll: an account change replaced by a newer one", "tenant", tenant, "err", err)
	}
}

// ownBankMove is a decision Taskiem made as p: the employee's name read
// from Payrolla when not known (for a stale button's words).
func (s *Server) ownBankMove(ctx context.Context, p *Principal, cl *payrolla.Client, change, status, employee, employeeID string) bankMove {
	if employee == "" && employeeID != "" && cl != nil {
		if e, err := cl.Employee(ctx, employeeID); err == nil {
			employee = e.Name()
		}
	}
	return bankMove{Change: change, Status: status, Employee: employee, By: s.actingName(ctx, p), Via: "Taskiem"}
}

// bankShown is a held change a message shows: its id and Payrolla's id of
// its employee ("" when not known).
type bankShown struct {
	Change, Employee string
}

// keepBankCards remembers where a message showing held changes (in this
// order) with their buttons was sent on Telegram or Slack, to be changed
// in place once each is decided (or replaced by a newer one).
func (s *Server) keepBankCards(ctx context.Context, tenant, user uuid.UUID, channel, addr, id string, changes []bankShown) {
	if (channel != "telegram" && channel != "slack") || id == "" || len(id) > 64 || user == uuid.Nil || len(changes) == 0 {
		return
	}
	hash := s.chatAddrHash(tenant, channel, addr)
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		for i, c := range changes {
			if c.Change == "" || len(c.Change) > 64 || i > 100 {
				continue
			}
			var emp *string
			if c.Employee != "" && len(c.Employee) <= 64 {
				emp = &c.Employee
			}
			if _, err := tx.Exec(ctx, `INSERT INTO payroll_card_sent (tenant_id, user_id, channel, address_hash, message_id, kind, subject_id, pos, status_shown, employee_id)
				VALUES ($1, $2, $3, $4, $5, 'bank_change', $6, $7, 'PENDING', $8) ON CONFLICT DO NOTHING`, tenant, user, channel, hash, id, c.Change, i, emp); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		s.Logger.Warn("payroll: keeping where an account change went", "tenant", tenant, "channel", channel, "err", err)
	}
}

// bankAlertButtons are the Approve of an alert telling user an account
// change waits (payroll_team_heard.go: kind payroll_bank_change, its dedup
// the change's id, its detail the employee's name and Payrolla's id of
// them), on Telegram or WhatsApp at addr: "Approve Musa" for whoever may
// approve, nothing for anyone else or another alert. change is what the
// alert shows, "" for another alert.
func (s *Server) bankAlertButtons(ctx context.Context, tenant, user uuid.UUID, addr, kind, dedup string, detail map[string]any) (bankShown, []whatsapp.Button) {
	if kind != "payroll_bank_change" {
		return bankShown{}, nil
	}
	if _, err := uuid.Parse(dedup); err != nil {
		return bankShown{}, nil
	}
	name, _ := detail["employee"].(string)
	emp, _ := detail["employee_id"].(string)
	change := bankShown{Change: dedup, Employee: emp}
	p, err := s.principalOf(ctx, tenant, user)
	if err != nil || !p.Can(PermPayrollApprove) {
		return change, nil
	}
	l := s.chooseLang(ctx, tenant, addr, "").Tag
	title := tr(l, "payroll.button.approve")
	if name = strings.TrimSpace(name); name != "" {
		title = approveTitles([]string{name}, func(n string) string { return tr(l, "payroll.button.approve_who", "name", n) })[0]
	}
	return change, []whatsapp.Button{{ID: payrollPrefix + "b:" + dedup, Title: title}}
}

// waAlertButtons is the WhatsApp platform's AlertButtons: an account
// change's Approve (bankAlertButtons). WhatsApp's message is not changed
// in place later: a stale press answers from the decision (bankStale).
func (s *Server) waAlertButtons(ctx context.Context, it whatsapp.OutboxItem, number, kind, dedup string, detail map[string]any) []whatsapp.Button {
	_, b := s.bankAlertButtons(ctx, it.Tenant, it.User, number, kind, dedup, detail)
	return b
}

// bankDecision is a held change's decision as heard.
type bankDecision struct {
	Status, By, Via, Employee string
}

// bankDecisionsTx are the decisions heard of changes, by id.
func bankDecisionsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, ids []string) (map[string]bankDecision, error) {
	out := map[string]bankDecision{}
	rows, err := tx.Query(ctx, `SELECT subject_id, status, by_name, via, employee FROM payroll_run_changes WHERE tenant_id = $1 AND kind = 'bank_change' AND subject_id = ANY ($2)`,
		tenant, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var d bankDecision
		if err := rows.Scan(&id, &d.Status, &d.By, &d.Via, &d.Employee); err != nil {
			return nil, err
		}
		out[id] = d
	}
	return out, rows.Err()
}

// bankDecided is a change's decision, if one was heard.
func (s *Server) bankDecided(ctx context.Context, tenant uuid.UUID, change string) (bankDecision, bool) {
	var got map[string]bankDecision
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) (err error) {
		got, err = bankDecisionsTx(ctx, tx, tenant, []string{change})
		return err
	}); err != nil {
		return bankDecision{}, false
	}
	d, ok := got[change]
	return d, ok
}

// bankDoneWords say a decision: in a changed message ("Musa Ali: approved
// by Ada Obi in Taskiem.", "Musa Ali: replaced by a newer request."), or
// to a stale button ("Musa Ali's new account was already approved, by Ada
// Obi in Taskiem.", "Musa Ali's earlier request was replaced by a newer
// one.").
func bankDoneWords(l lang.Tag, d bankDecision, stale bool) string {
	what := "approved"
	switch d.Status {
	case bankRejected:
		what = "rejected"
	case bankReplaced:
		what = "replaced"
	}
	id := "payroll.change.done." + what
	if stale {
		id = "payroll.change.stale." + what
	}
	name := whatsapp.SafeText(d.Employee)
	if name == "" {
		name = tr(l, "payroll.change.this_person")
	}
	if d.Status == bankReplaced {
		// No one decided it.
		return tr(l, id, "name", name)
	}
	by := whatsapp.SafeText(d.By)
	switch {
	case by != "" && d.Via != "":
		return tr(l, id+"_by_in", "name", name, "by", by, "where", whatsapp.SafeText(d.Via))
	case by != "":
		return tr(l, id+"_by", "name", name, "by", by)
	}
	return tr(l, id, "name", name)
}

// changeAskedWords say who asked for a held change, and how.
func changeAskedWords(l lang.Tag, x payrolla.BankChange, asked map[string]payrollStaffRef) string {
	switch {
	case x.RequestedVia == "EMPLOYEE":
		return tr(l, "payroll.change.asked_employee")
	case asked[x.ID].Name != "":
		return tr(l, "payroll.change.asked_taskiem", "who", whatsapp.SafeText(asked[x.ID].Name))
	case x.RequestedVia == "CONNECT":
		return tr(l, "payroll.change.asked_taskiem_someone")
	}
	return tr(l, "payroll.change.asked_payrolla")
}

// bankCardWords are a message showing held changes (in its order) as it
// reads now, for p on channel: each decided one's line says what
// happened; those still waiting are read from Payrolla, with Approve for
// whoever may approve them where codes are typed (Telegram).
func (s *Server) bankCardWords(ctx context.Context, l lang.Tag, p *Principal, cl *payrolla.Client, channel string, tenant uuid.UUID, subjects []string) (string, []whatsapp.Button, error) {
	var decided map[string]bankDecision
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) (err error) {
		decided, err = bankDecisionsTx(ctx, tx, tenant, subjects)
		return err
	}); err != nil {
		return "", nil, err
	}
	pending := map[string]payrolla.BankChange{}
	var names map[string]string
	asked := map[string]payrollStaffRef{}
	if slices.ContainsFunc(subjects, func(id string) bool { _, ok := decided[id]; return !ok }) {
		list, n, _, err := s.pendingChanges(ctx, cl)
		if err != nil {
			return "", nil, err
		}
		names = n
		var ids []string
		for _, x := range list {
			if slices.Contains(subjects, x.ID) {
				pending[x.ID] = x
				ids = append(ids, x.ID)
			}
		}
		if asked, err = s.askedBy(ctx, tenant, ids); err != nil {
			return "", nil, err
		}
	}
	var lines []string
	var waiting []payrolla.BankChange
	for _, id := range subjects {
		if d, ok := decided[id]; ok {
			lines = append(lines, bankDoneWords(l, d, false))
			continue
		}
		x, ok := pending[id]
		if !ok {
			lines = append(lines, tr(l, "payroll.change.done.gone"))
			continue
		}
		waiting = append(waiting, x)
		lines = append(lines, tr(l, "payroll.change.line", "name", whatsapp.SafeText(names[x.EmployeeID]), "account", changeLine(x), "asked", changeAskedWords(l, x, asked)))
	}
	title := tr(l, "payroll.change.title")
	if len(waiting) == 0 {
		title = tr(l, "payroll.change.title_done")
	}
	var buttons []whatsapp.Button
	if channel == "telegram" && p.Can(PermPayrollApprove) && len(waiting) > 0 {
		shown := make([]string, 0, 3)
		for _, x := range waiting[:min(3, len(waiting))] {
			shown = append(shown, names[x.EmployeeID])
		}
		titles := approveTitles(shown, func(name string) string { return tr(l, "payroll.button.approve_who", "name", name) })
		for i, t := range titles {
			buttons = append(buttons, whatsapp.Button{ID: payrollPrefix + "b:" + waiting[i].ID, Title: t})
		}
	}
	text := title + "\n" + strings.Join(lines, "\n") + "\n" + tr(l, "payroll.change.open", "url", s.payrollURL("/payroll/account-changes"))
	return text, buttons, nil
}

// editBankCards changes, in place, the messages that showed change to the
// outbox item's person on its channel, at the address they have now. A
// message that can't be changed (too old, deleted) is let go; once every
// change a message showed is decided, it is forgotten.
func (s *Server) editBankCards(ctx context.Context, it whatsapp.OutboxItem, p *Principal, ch chatChannel, addr string, l lang.Tag, business string, cl *payrolla.Client, change string) error {
	ed, ok := ch.(chatEditor)
	if !ok {
		return fmt.Errorf("%w: %s can't change a message", whatsapp.ErrNothingToSend, it.Channel)
	}
	hash := s.chatAddrHash(it.Tenant, it.Channel, addr)
	type msg struct {
		id       string
		subjects []string
	}
	var msgs []msg
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{it.Tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT c.message_id, array_agg(c.subject_id ORDER BY c.pos, c.subject_id) FROM payroll_card_sent c
			WHERE c.tenant_id = $1 AND c.user_id = $2 AND c.channel = $3 AND c.kind = 'bank_change' AND c.address_hash = $5
			AND c.message_id IN (SELECT message_id FROM payroll_card_sent WHERE tenant_id = $1 AND user_id = $2 AND channel = $3 AND kind = 'bank_change' AND subject_id = $4)
			GROUP BY c.message_id ORDER BY min(c.sent_at)`, it.Tenant, it.User, it.Channel, change, hash)
		if err != nil {
			return err
		}
		msgs, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (msg, error) {
			var m msg
			return m, r.Scan(&m.id, &m.subjects)
		})
		return err
	}); err != nil {
		return err
	}
	if len(msgs) == 0 {
		return fmt.Errorf("%w: no message to change", whatsapp.ErrNothingToSend)
	}
	for _, m := range msgs {
		text, buttons, err := s.bankCardWords(ctx, l, p, cl, it.Channel, it.Tenant, m.subjects)
		if err != nil {
			return err
		}
		if err := ed.Edit(ctx, addr, m.id, whatsapp.Message{Text: ch.Prefix(business) + text, Buttons: buttons, Tenant: it.Tenant}); err != nil {
			s.Logger.Info("payroll: an account change's message not changed in place", "tenant", it.Tenant, "channel", it.Channel, "err", err)
		}
	}
	// What is decided is shown so; a message whose changes are all decided
	// is forgotten.
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{it.Tenant}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE payroll_card_sent c SET status_shown = r.status FROM payroll_run_changes r
			WHERE c.tenant_id = $1 AND c.user_id = $2 AND c.channel = $3 AND c.kind = 'bank_change'
			AND r.tenant_id = c.tenant_id AND r.kind = 'bank_change' AND r.subject_id = c.subject_id`, it.Tenant, it.User, it.Channel); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM payroll_card_sent c WHERE c.tenant_id = $1 AND c.user_id = $2 AND c.channel = $3 AND c.kind = 'bank_change'
			AND NOT EXISTS (SELECT 1 FROM payroll_card_sent o WHERE o.tenant_id = c.tenant_id AND o.user_id = c.user_id AND o.channel = c.channel
				AND o.message_id = c.message_id AND o.kind = 'bank_change' AND o.status_shown = 'PENDING')`, it.Tenant, it.User, it.Channel)
		return err
	})
}

// bankStale answers an account change's Approve pressed after it was
// decided (on the web, in the app, another chat or Payrolla), from the
// decision heard and before anything is asked of Payrolla. False when no
// decision was heard.
func (s *Server) bankStale(ctx context.Context, c *chat, change string) (bool, error) {
	d, ok := s.bankDecided(ctx, c.tenant.ID, change)
	if !ok {
		return false, nil
	}
	return true, c.say(ctx, s, bankDoneWords(c.lang.Tag, d, true))
}

// bankChangesDecidedSince are the account changes decided after since,
// for the chat's live stream (ids only, never an account), oldest first.
func bankChangesDecidedSince(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, since time.Time, limit int) ([]bankChanged, error) {
	rows, err := tx.Query(ctx, `SELECT subject_id, changed_at FROM payroll_run_changes WHERE tenant_id = $1 AND kind = 'bank_change' AND changed_at > $2 ORDER BY changed_at LIMIT $3`,
		tenant, since, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (bankChanged, error) {
		var x bankChanged
		return x, r.Scan(&x.Change, &x.At)
	})
}

// bankChanged is one account change decided, as the stream says it.
type bankChanged struct {
	Change string    `json:"change_id"`
	At     time.Time `json:"-"`
}
