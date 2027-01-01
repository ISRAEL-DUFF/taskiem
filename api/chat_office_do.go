package api

// The commands VT7's sentences come to that the chat had none for
// (docs/spec/voice.md §46): a reminder to oneself, a task done by its
// words, an automation stopped, words to one customer, an entry begun in a
// list, and what is on payroll, paid out or left of the voice minutes.

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

var (
	officeRemindCmd = regexp.MustCompile(`(?is)^\s*remind me (\d{4}-\d{2}-\d{2} \d{2}:\d{2}|every [a-z]+ at \d{2}:\d{2}): (.+)$`)
	taskDoneCmd     = regexp.MustCompile(`(?is)^\s*task done: (.+)$`)
	stopRemindCmd   = regexp.MustCompile(`(?is)^\s*stop reminder: (.+)$`)
	stopAutoCmd     = regexp.MustCompile(`(?is)^\s*stop automation (.+)$`)
	messageCmd      = regexp.MustCompile(`(?is)^\s*message customer (.+?): (.+)$`)
	addRowCmd       = regexp.MustCompile(`(?is)^\s*add to (.+?): (.+)$`)
	changeLangCmd   = regexp.MustCompile(`(?i)^\s*language ([a-z]+)$`)
)

// chatMessage is words to a customer, waiting for Send.
type chatMessage struct {
	To   string `json:"to"`
	Name string `json:"name"`
	Text string `json:"text"`
	// Key is the send's, so that a Yes heard twice sends once.
	Key string `json:"key"`
}

// pageQuery is a page as an answer's see_query has it.
func pageQuery(p chatPage) string {
	return url.Values{"path": {p.path}, "name": {p.title}}.Encode()
}

// waOfficeSaidCommand answers those commands; false for any other.
func (s *Server) waOfficeSaidCommand(ctx context.Context, c *chat, text, cmd string) (bool, error) {
	if c.p == nil || c.tenant.ID == uuid.Nil || c.p.UserID == uuid.Nil {
		return false, nil
	}
	switch cmd {
	case "all my lists":
		return true, s.waTables(ctx, c)
	case "payroll team":
		return true, s.waPayrollTeam(ctx, c)
	case "my payees":
		return true, s.waPayees(ctx, c)
	case "voice minutes":
		return true, s.waVoiceMinutes(ctx, c)
	}
	if m := paidOutCmd.FindStringSubmatch(cmd); m != nil {
		return true, s.waPaidOut(ctx, c, m[1])
	}
	if m := officeRemindCmd.FindStringSubmatch(text); m != nil {
		return true, s.waRemindSelf(ctx, c, m[1], m[2])
	}
	if m := taskDoneCmd.FindStringSubmatch(text); m != nil {
		list, err := s.myOpenTasks(ctx, c)
		if err != nil {
			return true, err
		}
		for _, t := range list {
			if matchKey(t.What) == matchKey(m[1]) {
				return true, s.waTaskDone(ctx, c, &t.ID, false)
			}
		}
		return true, c.say(ctx, s, c.t("wa.office.done_none", "what", whatsapp.SafeText(m[1])))
	}
	if m := stopRemindCmd.FindStringSubmatch(text); m != nil {
		return true, s.waStopSelf(ctx, c, m[1])
	}
	if m := stopAutoCmd.FindStringSubmatch(text); m != nil {
		return true, s.waStopAutomation(ctx, c, m[1])
	}
	if m := messageCmd.FindStringSubmatch(text); m != nil {
		return true, s.waMessageCustomer(ctx, c, m[1], m[2])
	}
	if m := addRowCmd.FindStringSubmatch(text); m != nil {
		return s.waAddRow(ctx, c, m[1], m[2])
	}
	return false, nil
}

// --- reminders to oneself: a task from a person to themselves ---

// selfTask reports whether a task is a person's reminder to themselves.
func (t staffTask) selfTask() bool {
	return t.ToUser != nil && *t.ToUser == t.GivenBy && t.TakenBy == nil
}

func (in staffTaskIn) self(by uuid.UUID) bool { return in.ToUser != nil && *in.ToUser == by }

func (s *Server) waRemindSelf(ctx context.Context, c *chat, when, what string) error {
	now := s.staffNow()
	_, w, ok := takeWhen(when, now, remindDayAt)
	if !ok || !w.said() {
		return c.say(ctx, s, c.t("wa.office.remind_past", "what", whatsapp.SafeText(what)))
	}
	in := staffTaskIn{What: what, ToUser: &c.p.UserID, DueAt: w.Due, Repeat: w.Repeat}
	if err := in.check(); err != nil {
		msg, _ := taskRefusal(err)
		return c.say(ctx, s, msg)
	}
	line := w.words(now) + ": " + whatsapp.SafeText(in.What)
	d := chatData{Task: &chatTask{In: in, Line: line}}
	if err := s.saveSession(ctx, c, stateConfirming, d, 15*time.Minute); err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.office.remind_ask", "line", line),
		whatsapp.Button{ID: "yes", Title: c.t("button.yes")}, whatsapp.Button{ID: "no", Title: c.t("button.no")})
}

// selfOne is a reminder one keeps for oneself.
type selfOne struct {
	What   string
	Due    *time.Time
	Every  *string
	Day    *string
	At     *string
	Repeat bool
}

func (o selfOne) when(now time.Time) string {
	if o.Repeat {
		day := ""
		if o.Day != nil {
			day = *o.Day
		}
		return saidWhen{Repeat: &taskRepeatIn{Every: *o.Every, Day: day, At: *o.At}}.words(now)
	}
	return saidWhen{Due: o.Due}.words(now)
}

// selfReminders are one's reminders to oneself still to come, and those
// that come again.
func (s *Server) selfReminders(ctx context.Context, c *chat) ([]selfOne, error) {
	var out []selfOne
	if c.tenant.ID == uuid.Nil {
		return nil, nil
	}
	err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT what, NULL::timestamptz, every, weekday, at, true FROM staff_task_repeats
				WHERE tenant_id = $1 AND given_by = $2 AND to_user = $2 AND stopped_at IS NULL
			UNION ALL
			SELECT what, due_at, NULL, NULL, NULL, false FROM staff_tasks
				WHERE tenant_id = $1 AND given_by = $2 AND to_user = $2 AND state = 'open' AND repeat_id IS NULL AND due_at > $3
			ORDER BY 6 DESC, 2`, c.tenant.ID, c.p.UserID, s.staffNow())
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[selfOne])
		return err
	})
	return out, err
}

func (s *Server) waStopSelf(ctx context.Context, c *chat, what string) error {
	var n int64
	err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		rep, err := tx.Exec(ctx, `UPDATE staff_task_repeats SET stopped_at = now()
			WHERE tenant_id = $1 AND given_by = $2 AND to_user = $2 AND stopped_at IS NULL AND lower(what) = lower($3)`, c.tenant.ID, c.p.UserID, strings.TrimSpace(what))
		if err != nil {
			return err
		}
		one, err := tx.Exec(ctx, `UPDATE staff_tasks SET state = 'cancelled', photo_asked = NULL, updated_at = now()
			WHERE tenant_id = $1 AND given_by = $2 AND to_user = $2 AND state = 'open' AND lower(what) = lower($3)`, c.tenant.ID, c.p.UserID, strings.TrimSpace(what))
		if n = rep.RowsAffected() + one.RowsAffected(); err != nil || n == 0 {
			return err
		}
		return waAudit(ctx, tx, c.ch.Name(), c.p, "staff.remind_stop", c.tenant.ID.String(), nil)
	})
	if err != nil {
		return err
	}
	if n == 0 {
		return c.say(ctx, s, c.t("wa.office.stop_none", "what", whatsapp.SafeText(what)))
	}
	return c.say(ctx, s, c.t("wa.office.stopped", "what", whatsapp.SafeText(what)))
}

// --- an automation stopped ---

// stopAutoSay is the command that stops an automation, as its button says
// it.
const stopAutoSay = "stop automation "

// waStopAutoReply answers "Stop it?": yes stops it, no leaves it on, and
// anything else lets the question go and is read as a new message.
func (s *Server) waStopAutoReply(ctx context.Context, c *chat, cmd string) (bool, error) {
	name := c.data.StopAuto
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return true, err
	}
	c.state, c.data = stateIdle, chatData{}
	switch cmd {
	case "yes", "y", "confirm":
		return true, s.waStopAutomation(ctx, c, name)
	case "no", "n":
		return true, c.say(ctx, s, c.t("wa.office.end_kept", "name", whatsapp.SafeText(name)))
	}
	return false, nil
}

func (s *Server) waStopAutomation(ctx context.Context, c *chat, name string) error {
	if !c.p.Can(PermWorkflowPublish) || c.p.Environment != "" && c.p.Environment != "prod" {
		return c.say(ctx, s, c.t("wa.office.end_denied", "org", c.tenant.Name))
	}
	list, err := s.autosOf(ctx, c)
	if err != nil {
		return err
	}
	var hit []autoOne
	for _, a := range list {
		if strings.EqualFold(strings.TrimSpace(a.Name), strings.TrimSpace(name)) {
			hit = append(hit, a)
		}
	}
	shown := whatsapp.SafeText(name)
	on := 0
	for _, a := range hit {
		if a.Deployed {
			on++
		}
	}
	switch {
	case on == 0:
		return c.say(ctx, s, c.t("wa.office.end_none", "name", shown)+s.linkLine(c, "/workflows"))
	case on > 1:
		// Two of one name: which is told apart on the page.
		return c.say(ctx, s, c.t("wa.office.end_two", "name", shown)+s.linkLine(c, "/workflows"))
	}
	var a autoOne
	for _, x := range hit {
		if x.Deployed {
			a = x
		}
	}
	if form, err := s.formOn(ctx, c, a.ID); err != nil {
		return err
	} else if form != "" {
		return c.say(ctx, s, c.t("wa.office.end_form", "name", whatsapp.SafeText(a.Name), "form", whatsapp.SafeText(form))+s.linkLine(c, "/storefront"))
	}
	inApp := false
	err = chatTx(ctx, s, c, func(tx pgx.Tx) error {
		if err := s.refuseGitManaged(ctx, tx, a.ID); err != nil {
			return err
		}
		// A business that reviews its changes in Git makes them in the app.
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM git_connections WHERE mode = 'platform_led')`).Scan(&inApp); err != nil || inApp {
			return err
		}
		v, err := deployedVersion(ctx, tx, a.ID, "prod")
		if err != nil || v == 0 {
			return err
		}
		if err := undeployTx(ctx, tx, a.ID, "prod"); err != nil {
			return err
		}
		return waAudit(ctx, tx, c.ch.Name(), c.p, "workflow.undeploy", a.ID.String(), map[string]any{"environment": "prod", "version": v})
	})
	if inApp || errors.Is(err, errConflict) {
		return c.say(ctx, s, c.t("wa.office.end_in_app", "name", shown)+s.linkLine(c, "/workflows/"+a.ID.String()))
	}
	if err != nil {
		return err
	}
	if s.Remote != nil {
		if err := s.Remote.ReconcileWorkflow(context.WithoutCancel(ctx), c.tenant.ID, a.ID); err != nil {
			s.Logger.Warn("remote subscriptions: applying after a chat stop", "workflow", a.ID, "err", err)
		}
	}
	return c.say(ctx, s, c.t("wa.office.ended", "name", whatsapp.SafeText(a.Name)))
}

// --- words to one customer ---

func (s *Server) waMessageCustomer(ctx context.Context, c *chat, who, text string) error {
	if !c.p.Can(PermOrders) || c.p.Environment != "" {
		return c.say(ctx, s, c.t("wa.office.message_denied", "org", c.tenant.Name))
	}
	text = strings.TrimSpace(text)
	if len([]rune(text)) > customerReplyMax {
		return c.say(ctx, s, c.t("wa.office.message_long"))
	}
	to, names, err := s.customersNamed(ctx, c, who)
	if err != nil {
		return err
	}
	if to == nil {
		id := "wa.office.message_nobody"
		if len(names) > 0 {
			id = "wa.office.message_which"
		}
		return c.say(ctx, s, c.t(id, "name", whatsapp.SafeText(who), "text", whatsapp.SafeText(text)))
	}
	d := chatData{Message: &chatMessage{To: to.ID.String(), Name: to.Name, Text: text, Key: "chat-" + uuid.NewString()}}
	if err := s.saveSession(ctx, c, stateConfirming, d, waPendingTTL); err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.office.message_ask", "name", whatsapp.SafeText(to.Name), "text", whatsapp.SafeText(text)),
		whatsapp.Button{ID: "yes", Title: c.t("wa.own.send")}, whatsapp.Button{ID: "cancel", Title: c.t("button.cancel")})
}

func (s *Server) waMessageReply(ctx context.Context, c *chat, cmd string) error {
	m := c.data.Message
	switch cmd {
	case "yes", "y", "ok", "send", "confirm":
	case "no", "n":
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.office.message_left"))
	default:
		// Anything else lets it go, and is read as a new message.
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		return s.waCommand(ctx, c)
	}
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	if !c.p.Can(PermOrders) || c.p.Environment != "" {
		return c.say(ctx, s, c.t("wa.office.message_denied", "org", c.tenant.Name))
	}
	sender := ""
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, c.p.UserID).Scan(&sender)
	}); err != nil {
		return err
	}
	_, _, err := s.sendCustomer(ctx, c.tenant.ID, m.To, customerSend{Text: m.Text, ClientID: m.Key, SenderID: c.p.Actor(), SenderName: firstWord(sender), Default: true})
	var no customerSendErr
	if errors.As(err, &no) {
		return c.say(ctx, s, c.t("wa.office.message_not", "name", whatsapp.SafeText(m.Name), "reason", no.msg))
	}
	if err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.office.message_sent", "name", whatsapp.SafeText(m.Name)))
}

// --- an entry begun ---

// waAddRow begins an entry of a list with its first column said; the rest
// is asked, and the whole read back before it is kept.
func (s *Server) waAddRow(ctx context.Context, c *chat, name, first string) (bool, error) {
	if !c.p.Can(PermTableEdit) {
		return true, c.say(ctx, s, c.t("wa.table.denied_edit", "org", c.tenant.Name))
	}
	if _, err := s.tables(); err != nil {
		return false, nil //nolint:nilerr // no lists here
	}
	tables, err := s.waListTables(ctx, c.tenant.ID)
	if err != nil {
		return true, err
	}
	hit := matchTables(tables, name)
	if len(hit) != 1 || hit[0].Kept() {
		return true, s.waTableAdd(ctx, c, name)
	}
	t := hit[0]
	fields, cols, err := waTableFields(t, c.lang.Tag)
	if err != nil {
		return true, err
	}
	if len(cols) == 0 || cols[0].Type != "text" {
		return true, s.waTableStart(ctx, c, t) // it is no name that comes first
	}
	if _, err := fields[0].ParseIn(first, c.lang.Tag); err != nil {
		return true, s.waTableStart(ctx, c, t) //nolint:nilerr // asked as it always is
	}
	if err := s.saveSession(ctx, c, stateCollecting, chatData{Table: t.ID, Name: tableTitle(t), Row: map[string]any{}}, waPendingTTL); err != nil {
		return true, err
	}
	return true, s.waTableCollect(ctx, c, first)
}

// --- the staff job, for reminders to oneself ---

// tellReminder tells someone what they asked to be told, when they asked.
func (s *Server) tellReminder(ctx context.Context, tenant uuid.UUID, t staffTask) {
	s.tellAbout(ctx, tenant, []uuid.UUID{t.GivenBy}, "task:"+t.ID.String(), "Reminder: "+t.What, "You asked for this at "+t.DueAt.In(storefront.Lagos).Format("15:04")+". Reply DONE when it is done.", doButtons(t)[:1], nil)
}
