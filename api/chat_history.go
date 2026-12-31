package api

// The Taskiem conversation's history and the web as a chat channel
// (business links L3, §5.5; migration 00295). What a member says to
// Taskiem and what Taskiem says to them is kept on every channel, so the
// Chat page's Taskiem conversation shows the same history as the phone:
// each message in the business it concerns, only when its person is a
// member there, its words sealed, its buttons by their titles only, its
// links without their queries, and never a message that is only a code;
// each row expires (TASKIEM_CHAT_HISTORY_DAYS). The web is a fourth
// channel on converse: a message typed on the Chat page is read as one
// typed on WhatsApp, and Taskiem's replies are its answer.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/media"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/telegram"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// DefaultChatHistoryDays is how long the Taskiem conversation's history
// is kept when TASKIEM_CHAT_HISTORY_DAYS is not set.
const DefaultChatHistoryDays = 90

const maxHistoryText = 4000

func (s *Server) chatHistoryTTL() time.Duration {
	d := s.ChatHistoryDays
	if d <= 0 {
		d = DefaultChatHistoryDays
	}
	return time.Duration(d) * 24 * time.Hour
}

// chatHooks has every channel tell the history what it sent, and gives
// WhatsApp's alerts their buttons (an account change's Approve).
// Idempotent; called wherever the server starts sending.
func (s *Server) chatHooks() {
	if s.WhatsApp != nil && s.WhatsApp.Sent == nil {
		s.WhatsApp.Sent = s.recordSent
	}
	if s.WhatsApp != nil && s.WhatsApp.AlertButtons == nil {
		s.WhatsApp.AlertButtons = s.waAlertButtons
	}
	if s.Telegram != nil && s.Telegram.Sent == nil {
		s.Telegram.Sent = s.recordSent
	}
	// An order from the page gets its card in the Taskiem chat
	// (chat_page_order.go).
	if s.Orders != nil && s.Orders.Started == nil {
		s.Orders.Started = s.pageOrderStarted
	}
}

type chatTenantKey struct{}

// withChatTenant says which business a conversation's messages concern,
// for those sent without naming one (a reply in the conversation).
func withChatTenant(ctx context.Context, tenant uuid.UUID) context.Context {
	return context.WithValue(ctx, chatTenantKey{}, tenant)
}

func chatTenantOf(ctx context.Context) uuid.UUID {
	t, _ := ctx.Value(chatTenantKey{}).(uuid.UUID)
	return t
}

// looksLikeNumber reports whether a message is mostly digits (twelve or
// more, seven in ten of its characters once spaces and dashes are taken
// out: an account or card number typed in, with or without a word), or
// carries a run of 13 to 19 digits that passes Luhn's check (a card
// number's shape). Neither is kept in the history.
func looksLikeNumber(text string) bool {
	digits, rest := 0, 0
	for _, r := range text {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case r == ' ' || r == '-':
		default:
			rest++
		}
	}
	if digits >= 12 && digits*10 >= (digits+rest)*7 {
		return true
	}
	// Runs of digits, spaces and dashes between them allowed.
	var run []int
	check := func() bool {
		if len(run) < 13 || len(run) > 19 {
			return false
		}
		sum := 0
		for i := len(run) - 1; i >= 0; i-- {
			d := run[i]
			if (len(run)-1-i)%2 == 1 {
				d *= 2
				if d > 9 {
					d -= 9
				}
			}
			sum += d
		}
		return sum%10 == 0
	}
	for _, r := range text {
		switch {
		case r >= '0' && r <= '9':
			run = append(run, int(r-'0'))
		case (r == ' ' || r == '-') && len(run) > 0:
		default:
			if check() {
				return true
			}
			run = run[:0]
		}
	}
	return check()
}

var (
	historyURL  = regexp.MustCompile(`https?://[^\s<>"]+`)
	historyCode = regexp.MustCompile(`^[\s\d-]+$`)
	opaquePart  = regexp.MustCompile(`^[A-Za-z0-9_.~=%+-]{20,}$`)
)

// historyText is what is kept of a message's words: a link keeps its
// host and path, without its query or fragment (where tokens travel) and
// with a long opaque part of its path cut; a message that is only a code
// (a PIN, a sign-in code) is not kept at all.
func historyText(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	if historyCode.MatchString(text) {
		if n := len(strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, text)); n >= 4 && n <= 12 {
			return ""
		}
	}
	if looksLikeNumber(text) {
		return ""
	}
	text = historyURL.ReplaceAllStringFunc(text, func(raw string) string {
		trail := ""
		for strings.HasSuffix(raw, ".") || strings.HasSuffix(raw, ",") || strings.HasSuffix(raw, ")") {
			trail = raw[len(raw)-1:] + trail
			raw = raw[:len(raw)-1]
		}
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" {
			return "…" + trail
		}
		parts := strings.Split(u.EscapedPath(), "/")
		for i, p := range parts {
			if opaquePart.MatchString(p) {
				parts[i] = "…"
			}
		}
		return u.Scheme + "://" + u.Host + strings.Join(parts, "/") + trail
	})
	if utf8.RuneCountInString(text) > maxHistoryText {
		text = string([]rune(text)[:maxHistoryText])
	}
	return text
}

func buttonTitles(bs []whatsapp.Button) []string {
	out := []string{}
	for _, b := range bs {
		if t := strings.TrimSpace(b.Title); t != "" && len(out) < 10 {
			out = append(out, cutRunes(t, 40))
		}
	}
	return out
}

func cutRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}

// keepHistory writes a message of the Taskiem conversation in tenant,
// when user is a member there or the person whose money space it is (a
// money space has no memberships: money_space.go), sealed; it reports the
// row's id (uuid.Nil when nothing was kept). A failure is logged, never returned: the
// message was said either way.
func (s *Server) keepHistory(ctx context.Context, tenant, user uuid.UUID, channel string, inbound bool, kind, text string, buttons []string) uuid.UUID {
	return s.keepHistoryAbout(ctx, tenant, user, channel, inbound, kind, text, buttons, historyAbout{})
}

// historyAbout is what a kept message is about (migration 01490): the
// order a diary line's step is of, the approval a request sent on a chat
// app asks for, or orders to other businesses.
type historyAbout struct {
	OrderRef, OrderStep string
	ApprovalRun         uuid.UUID
	ApprovalStep        string
	// The orders to other businesses a slip is of, and what it asks
	// (migration 01900; chat_order_slip.go).
	PurchaseIDs  []uuid.UUID
	PurchaseKind string
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// keepHistoryAbout is keepHistory, with what the message is about.
func (s *Server) keepHistoryAbout(ctx context.Context, tenant, user uuid.UUID, channel string, inbound bool, kind, text string, buttons []string, about historyAbout) uuid.UUID {
	// A payroll, payslip or Add someone card is Taskiem's own (ids, a
	// period, a name), not words to clean: its id is mostly digits
	// (payroll_runs_chat.go, payroll_add.go); so is a Sale card (stock_sale_card.go)
	// a stock card (chat_stock_cards.go) and an expense or spending card
	// (chat_expense.go, chat_spending.go), the weekly money card
	// (chat_money_week.go), a leak card (chat_leaks.go), a money-in or
	// matched card (chat_money_in_card.go), whose amounts and times are digits,
	// an account card (chat_account_card.go), its number sealed inside, and a
	// page order card (chat_page_order.go), whose reference is, and a Who
	// owes you card (chat_debtors.go), its amounts; a Smarto's card is an
	// id (saved_smarto_chat.go); a business app's card is what a company
	// answered, checked as it came (person_apps_chat.go).
	if kind != "payroll_run" && kind != "payslip" && kind != "payroll_add" && kind != "sale" && !stockCardKind(kind) &&
		kind != "expense" && kind != "spending" && kind != "account_read" && kind != "money_week" && kind != "leak" && !moneyCardKind(kind) &&
		kind != "page_order" && kind != "order_day" && !debtCardKind(kind) && kind != "smarto" && kind != "app" {
		text = historyText(text)
	}
	if tenant == uuid.Nil || user == uuid.Nil || text == "" {
		return uuid.Nil
	}
	ctx = context.WithoutCancel(ctx)
	id := uuid.Must(uuid.NewV7())
	kept := false
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var member bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM memberships WHERE tenant_id = $1 AND user_id = $2)
			OR EXISTS (SELECT 1 FROM money_spaces WHERE tenant_id = $1 AND user_id = $2)`, tenant, user).Scan(&member); err != nil || !member {
			return err
		}
		if channel != "web" && !inbound && strings.HasPrefix(text, "[") {
			// A chat app's "[Business] " before a message says which business
			// on a shared number; in that business's own Taskiem chat it is
			// said already.
			var name string
			if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&name); err != nil {
				return err
			}
			if rest, ok := strings.CutPrefix(text, "["+name+"] "); ok && strings.TrimSpace(rest) != "" {
				text = rest
			}
		}
		env, err := s.sealMemberText(ctx, tx, tenant, user, text)
		if err != nil {
			return err
		}
		if buttons == nil {
			buttons = []string{}
		}
		var run any
		if about.ApprovalRun != uuid.Nil && about.ApprovalStep != "" {
			run = about.ApprovalRun
		} else {
			about.ApprovalStep = ""
		}
		if about.OrderRef == "" {
			about.OrderStep = ""
		}
		_, err = tx.Exec(ctx, `INSERT INTO chat_history (id, tenant_id, user_id, channel, inbound, kind, body, buttons, expires_at, order_ref, order_step, approval_run, approval_step, purchase_ids, purchase_kind)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, now() + $9::interval, $10, $11, $12, $13, $14, $15)`,
			id, tenant, user, channel, inbound, kind, env, buttons, s.chatHistoryTTL().String(),
			nilIfEmpty(cutRunes(about.OrderRef, 100)), nilIfEmpty(cutRunes(about.OrderStep, 40)), run, nilIfEmpty(cutRunes(about.ApprovalStep, 200)), about.PurchaseIDs, nilIfEmpty(about.PurchaseKind))
		kept = err == nil
		return err
	})
	if err != nil {
		s.Logger.Warn("chat history: a message not kept", "tenant", tenant, "channel", channel, "err", err)
	}
	if !kept {
		return uuid.Nil
	}
	return id
}

// sealMemberText seals what a member wrote under the member's own subject
// (one key per member, not one per message), and under anyone it names
// that can be found (pii.SealText): erased with the member, or with them.
// It is an envelope, or pii.Erased when someone it names was erased.
func (s *Server) sealMemberText(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID, text string) (any, error) {
	owner, err := s.Store.PII.SealTx(ctx, tx, tenant, "member", user.String())
	if err != nil {
		return nil, err
	}
	subject, _ := owner["subject"].(string)
	return pii.SealText(ctx, s.Store.PII, tx, tenant, subject, "other", text)
}

// openText opens a kept message: sealed under its member and under each
// person it names, one envelope inside another (pii.SealText).
func openText(ctx context.Context, c pii.Cipher, tx pgx.Tx, tenant uuid.UUID, env map[string]any) (any, error) {
	var v any = env
	for range 16 {
		e, ok := v.(map[string]any)
		if !ok || !pii.IsEnvelope(e) {
			return v, nil
		}
		var err error
		if v, err = c.OpenTx(ctx, tx, tenant, e); err != nil {
			return nil, err
		}
	}
	return nil, errors.New("chat history: a message sealed too deep")
}

// unkept marks a send that is already in the history in another form (a
// diary line told on the phone): recordSent leaves it out.
type unkeptKey struct{}

func unkept(ctx context.Context) context.Context { return context.WithValue(ctx, unkeptKey{}, true) }

// approvalSentKey marks a send that is an approval request
// (waSendApproval): recordSent keeps it with the approval it asks for, so
// the Taskiem chat draws it as the approval's card.
type approvalSentKey struct{}

func approvalSent(ctx context.Context, run uuid.UUID, step string) context.Context {
	return context.WithValue(ctx, approvalSentKey{}, historyAbout{ApprovalRun: run, ApprovalStep: step})
}

// recordSent keeps a message a channel sent to a member: in the business
// it names, or the one the conversation is with.
func (s *Server) recordSent(ctx context.Context, channel, addr string, m whatsapp.Message) {
	if ctx.Value(unkeptKey{}) != nil {
		return
	}
	tenant := m.Tenant
	if tenant == uuid.Nil {
		tenant = chatTenantOf(ctx)
	}
	if tenant == uuid.Nil || historyText(m.Text) == "" {
		return
	}
	user, err := s.chatUserOf(ctx, channel, addr, tenant)
	if err != nil {
		s.Logger.Warn("chat history: whose address", "channel", channel, "err", err)
		return
	}
	s.keepHistoryAbout(ctx, tenant, user, channel, false, "text", m.Text, buttonTitles(m.Buttons), sentAbout(ctx))
}

// chatUserOf is the member an address on a channel belongs to, uuid.Nil
// for someone who is not a member (a customer, a rider).
func (s *Server) chatUserOf(ctx context.Context, channel, addr string, tenant uuid.UUID) (uuid.UUID, error) {
	switch channel {
	case "whatsapp":
		if s.WhatsApp == nil {
			return uuid.Nil, nil
		}
		return s.WhatsApp.UserOf(ctx, addr)
	case "telegram":
		id, ok := telegram.ParseAddress(addr)
		if !ok || s.Telegram == nil {
			return uuid.Nil, nil
		}
		return s.Telegram.UserOf(ctx, id)
	case "slack":
		team, su, ok := parseSlackAddr(addr)
		if !ok {
			return uuid.Nil, nil
		}
		rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, user_id FROM taskiem_slack_user_of($1, $2)`, team, su)
		if err != nil {
			return uuid.Nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var t, u uuid.UUID
			if err := rows.Scan(&t, &u); err != nil {
				return uuid.Nil, err
			}
			if t == tenant {
				return u, nil
			}
		}
		return uuid.Nil, rows.Err()
	case "web":
		u, _ := webUser(addr)
		return u, nil
	}
	return uuid.Nil, nil
}

// recordHeard keeps what the person said, once the conversation knows
// whom it is with: their words, the button they pressed, or what they
// sent (a voice note, a photo, a form, a place).
func (s *Server) recordHeard(ctx context.Context, c *chat) {
	if isVoice(c) {
		return // a voice command keeps its own words (voice_commands.go)
	}
	in := c.in
	kind, text := "text", in.Text
	switch {
	case in.Flow != "":
		kind, text = "form", "Sent the form"
	case in.Media != nil:
		kind, text = "voice", "Voice note"
	case in.Image != nil:
		kind, text = "photo", strings.TrimSpace("Photo "+in.Text)
	case in.Location != "":
		kind, text = "location", "Shared a location"
	case in.Reply != "":
		kind = "button"
		if strings.TrimSpace(text) == "" {
			text = "Pressed a button"
		}
	}
	if c.slip != uuid.Nil {
		// An answer on a slip shows on the slip (chat_order_slip.go).
		s.clearLiveButtons(ctx, c.tenant.ID, c.p.UserID)
		return
	}
	id := s.keepHistory(ctx, c.tenant.ID, c.p.UserID, c.ch.Name(), true, kind, text, nil)
	c.heardID = id
	if c.ch.Name() == "web" {
		// Whatever the person says on the web, the step has moved on: the
		// buttons of the answer before are no longer to be pressed.
		s.clearLiveButtons(ctx, c.tenant.ID, c.p.UserID)
	}
	if live := liveOf(ctx); live != nil {
		live.add(TaskiemMessage{ID: id, Channel: "web", Inbound: true, Kind: kind, Text: text, CreatedAt: time.Now().UTC()})
	}
}

// purgeChatHistory deletes the history past its retention, in every
// business, through a definer that reads only the expiry.
func (s *Server) purgeChatHistory(ctx context.Context) error {
	// Voice notes' recordings past their keeping time, or whose message is
	// past its own, first: the purge leaves a row whose recording is kept
	// (chat_voice_note.go).
	if err := s.chatVoiceSweep(ctx); err != nil {
		s.Logger.Warn("chat history: voice notes' recordings not all deleted", "err", err)
	}
	if _, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_chat_history_purge()`); err != nil {
		return err
	}
	// Add someone forms left unfinished on WhatsApp, and what they held
	// sealed (payroll_add_flow.go).
	if _, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_payroll_add_flows_purge()`); err != nil {
		return err
	}
	// And business apps' forms left open there (whatsapp_app_form.go).
	if _, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_app_flows_purge()`); err != nil {
		return err
	}
	// Where payroll cards went past their 14 days, and runs' last changes
	// past their 60 (payroll_cards_live.go).
	if _, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_payroll_cards_purge()`); err != nil {
		return err
	}
	// What business apps were sent and answered, past its 7 days
	// (person_apps.go).
	if _, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_app_sealed_purge()`); err != nil {
		return err
	}
	// Customers' messages past their year (customer_chat.go), and the
	// files of app conversations they held, in each business's storage.
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, path FROM taskiem_customer_messages_purge()`)
	if err != nil {
		return err
	}
	type gone struct {
		tenant uuid.UUID
		path   string
	}
	files, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (gone, error) {
		var g gone
		return g, r.Scan(&g.tenant, &g.path)
	})
	if err != nil {
		return err
	}
	byTenant := map[uuid.UUID][]string{}
	for _, f := range files {
		byTenant[f.tenant] = append(byTenant[f.tenant], f.path)
	}
	for tenant, paths := range byTenant {
		s.dropChatFiles(ctx, tenant, paths)
	}
	// "At most once per ..." notices past their periods, sign-up offers past
	// a day, chat-link sign-up codes that led to no chat (migration 00459).
	_, err = s.Store.Pool.Exec(ctx, `SELECT taskiem_customer_chat_notices_purge()`)
	return err
}

// eraseChatFiles deletes from the business's storage the files of the app
// conversations of erased customers (their subjects), and forgets where
// they were and their names.
func (s *Server) eraseChatFiles(ctx context.Context, tenant uuid.UUID, subjects []string) error {
	var paths []string
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		const theirs = `FROM customer_conversations c WHERE m.tenant_id = $1 AND c.tenant_id = $1 AND c.id = m.conversation_id
			AND c.subject_id = ANY ($2) AND m.attachment ? 'path'`
		// The file, and the picture of a PDF's first page beside it.
		rows, err := tx.Query(ctx, `SELECT p FROM customer_messages m, customer_conversations c,
			LATERAL (VALUES (m.attachment ->> 'path'), (m.attachment ->> 'preview_path')) AS v(p)
			WHERE m.tenant_id = $1 AND c.tenant_id = $1 AND c.id = m.conversation_id AND c.subject_id = ANY ($2) AND m.attachment ? 'path' AND p IS NOT NULL`, tenant, subjects)
		if err != nil {
			return err
		}
		if paths, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `UPDATE customer_messages m SET attachment = (m.attachment - 'path' - 'name' - 'preview_path' - 'preview') || '{"erased": true}'::jsonb `+theirs, tenant, subjects); err != nil {
			return err
		}
		// The pictures of their messages' link previews go too, and the
		// previews with them.
		rows, err = tx.Query(ctx, `SELECT DISTINCT p FROM customer_messages m, customer_conversations c,
			LATERAL (VALUES (m.preview -> 'image' ->> 'path'), (m.preview -> 'image' ->> 'small')) AS v(p)
			WHERE m.tenant_id = $1 AND c.tenant_id = $1 AND c.id = m.conversation_id AND c.subject_id = ANY ($2) AND m.preview IS NOT NULL AND p IS NOT NULL AND p <> ''`, tenant, subjects)
		if err != nil {
			return err
		}
		pics, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		paths = append(paths, pics...)
		_, err = tx.Exec(ctx, `UPDATE customer_messages m SET preview = NULL FROM customer_conversations c
			WHERE m.tenant_id = $1 AND c.tenant_id = $1 AND c.id = m.conversation_id AND c.subject_id = ANY ($2) AND m.preview IS NOT NULL`, tenant, subjects)
		return err
	})
	if err != nil {
		return err
	}
	s.dropChatFiles(ctx, tenant, paths)
	return nil
}

// dropChatFiles deletes files of app conversations from the business's
// storage, a hundred at a time; one that cannot be deleted is logged.
func (s *Server) dropChatFiles(ctx context.Context, tenant uuid.UUID, paths []string) {
	if s.Media == nil || len(paths) == 0 {
		return
	}
	for len(paths) > 0 {
		n := min(100, len(paths))
		if err := s.Media.Delete(context.WithoutCancel(ctx), tenant, media.PrivateBucket, paths[:n]); err != nil {
			s.Logger.Warn("customer chats: files not deleted from storage", "tenant", tenant, "files", n, "err", err)
		}
		paths = paths[n:]
	}
}

// --- the web as a channel ---

// TaskiemButton is a button of Taskiem's: pressable (with its id) while
// the answer it came with is on the page; by its title only in the
// history.
type TaskiemButton struct {
	ID    string `json:"id,omitempty"`
	Title string `json:"title"`
}

// TaskiemMessage is a message of the Taskiem conversation.
type TaskiemMessage struct {
	ID      uuid.UUID       `json:"id"`
	Channel string          `json:"channel"`
	Inbound bool            `json:"inbound"`
	Kind    string          `json:"kind"`
	Text    string          `json:"text"`
	kept    bool            // of one just written: it is in the history
	Buttons []TaskiemButton `json:"buttons,omitempty"`
	// Link is a page Taskiem's answer opens (Telegram's link button).
	Link *whatsapp.LinkButton `json:"-"`
	// Payment and Batch: the payment (or batch) a diary line, a receipt
	// or a "paid you" card is about, shown as it stands now (paid, failed
	// with Try again); docs/spec/chat-pay-people.md "After".
	Payment *uuid.UUID `json:"payment,omitempty"`
	Batch   *uuid.UUID `json:"batch,omitempty"`
	// PaymentStatus: on a "paid you" card, how the payment stands now, so
	// one the bank sent back says so (paying people H7, Settled 6) to a
	// person who may not read payments; on a "ready to pay" card, whether
	// it is still to pay (prepared) or done.
	PaymentStatus string `json:"payment_status,omitempty"`
	// PaymentKind: what that payment is, transfer or bill (airtime, data,
	// electricity, TV), so a card says "Bought" and shows a token without
	// reading the payment first.
	PaymentKind string `json:"payment_kind,omitempty"`
	// Voice: on the person's own voice note, its recording as kept now
	// (chat_voice_note.go); none on a note whose recording was never kept.
	Voice *TaskiemVoice `json:"voice,omitempty"`
	// Heard: on Taskiem's reply to a voice note, what was heard, drawn as
	// a quote at the top of the reply (chat_voice_note.go).
	Heard *TaskiemHeard `json:"heard,omitempty"`
	// OrderRef and OrderStep: on a diary line about an order's step, the
	// order's reference and the step (accept, decline, ready, dispatched,
	// delivered, cancel, offered), so the chat folds one order's lines into
	// one that opens to show each step.
	OrderRef  string `json:"order_ref,omitempty"`
	OrderStep string `json:"order_step,omitempty"`
	// Approval: on an approval request sent on a chat app, the approval as
	// it stands now, drawn as its card (chat_approval_card.go).
	Approval     *TaskiemApproval `json:"approval,omitempty"`
	approvalRun  *uuid.UUID
	approvalStep *string
	// Purchase: on a message about orders to other businesses, the slip it
	// is drawn as (chat_order_slip.go).
	Purchase     *TaskiemPurchase `json:"purchase,omitempty"`
	purchaseIDs  []uuid.UUID
	purchaseKind *string
	CreatedAt    time.Time `json:"created_at"`
}

// attachPaymentStatus says, on each "paid you" card, how its payment
// stands now.
func attachPaymentStatus(ctx context.Context, tx pgx.Tx, msgs []TaskiemMessage) error {
	var ids []uuid.UUID
	for _, m := range msgs {
		if (m.Kind == "paid_you" || m.Kind == "pay_ready") && m.Payment != nil {
			ids = append(ids, *m.Payment)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := tx.Query(ctx, `SELECT id, status, kind FROM payments WHERE id = ANY ($1)`, ids)
	if err != nil {
		return err
	}
	status, kind := map[uuid.UUID]string{}, map[uuid.UUID]string{}
	for rows.Next() {
		var id uuid.UUID
		var st, k string
		if err := rows.Scan(&id, &st, &k); err != nil {
			rows.Close()
			return err
		}
		status[id], kind[id] = st, k
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range msgs {
		if (msgs[i].Kind == "paid_you" || msgs[i].Kind == "pay_ready") && msgs[i].Payment != nil {
			msgs[i].PaymentStatus = status[*msgs[i].Payment]
			msgs[i].PaymentKind = kind[*msgs[i].Payment]
		}
	}
	return nil
}

// webLive collects what Taskiem says to the person while their message
// on the web is answered: the answer, with its buttons live.
type webLive struct {
	user uuid.UUID
	mu   sync.Mutex
	msgs []TaskiemMessage
}

func (l *webLive) add(m TaskiemMessage) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.msgs = append(l.msgs, m)
}

type webLiveKey struct{}

func liveOf(ctx context.Context) *webLive {
	l, _ := ctx.Value(webLiveKey{}).(*webLive)
	return l
}

func webAddr(user uuid.UUID) string { return "web:" + user.String() }

func webUser(addr string) (uuid.UUID, bool) {
	s, ok := strings.CutPrefix(addr, "web:")
	if !ok {
		return uuid.Nil, false
	}
	u, err := uuid.Parse(s)
	return u, err == nil
}

// webChannel is the Chat page's Taskiem conversation in one business:
// what is sent there is kept in the history, and, while the person's
// message is answered, is the answer.
type webChannel struct {
	s      *Server
	tenant uuid.UUID
	// heard is what a voice note said, waiting for the reply it goes at
	// the top of (chat_voice_note.go).
	heard heardWait
}

var _ chatChannel = (*webChannel)(nil)

func (w *webChannel) Name() string               { return "web" }
func (w *webChannel) OwnTenant() uuid.UUID       { return w.tenant }
func (w *webChannel) Prefix(string) string       { return "" }
func (w *webChannel) linkedTenants() []uuid.UUID { return []uuid.UUID{w.tenant} }

func (w *webChannel) Contact(context.Context, string) (whatsapp.Contact, error) {
	t := w.tenant
	now := time.Now()
	return whatsapp.Contact{Tenant: &t, LastInbound: &now}, nil
}

func (w *webChannel) Touch(context.Context, string, bool, bool, *uuid.UUID) error { return nil }

func (w *webChannel) Send(ctx context.Context, addr string, m whatsapp.Message) (string, error) {
	user, ok := webUser(addr)
	if !ok {
		return "", errors.New("web: not a web address")
	}
	if strings.TrimSpace(m.Text) == "" {
		return "", whatsapp.ErrNothingToSend
	}
	tenant := m.Tenant
	if tenant == uuid.Nil {
		tenant = w.tenant
	}
	// The reply to a voice note: what was heard is kept beside its words,
	// not in them (chat_voice_note.go).
	heard := w.heard.take(&m)
	about := sentAbout(ctx)
	id := w.s.keepHistoryAbout(ctx, tenant, user, "web", false, "text", m.Text, buttonTitles(m.Buttons), about)
	if id != uuid.Nil && heard != nil {
		w.s.keepHeard(ctx, tenant, user, id, *heard)
	}
	if id != uuid.Nil {
		// The ids of this answer's buttons are kept for a step's life (the
		// history keeps titles only), so they press after a reload.
		w.s.keepLiveButtons(ctx, tenant, user, id, m.Buttons)
	}
	if live := liveOf(ctx); live != nil && live.user == user && tenant == w.tenant {
		msg := TaskiemMessage{ID: id, Channel: "web", Kind: "text", Text: strings.TrimSpace(m.Text), Heard: heard, CreatedAt: time.Now().UTC()}
		if about.PurchaseKind != "" {
			msg.purchaseIDs, msg.purchaseKind = about.PurchaseIDs, &about.PurchaseKind
		}
		for _, b := range m.Buttons {
			msg.Buttons = append(msg.Buttons, TaskiemButton{ID: b.ID, Title: b.Title})
		}
		if m.Link != nil {
			msg.Text += "\n" + m.Link.Title + ": " + m.Link.URL
		}
		live.add(msg)
	}
	if id == uuid.Nil {
		id = uuid.Must(uuid.NewV7())
	}
	return id.String(), nil
}

// --- the API ---

func (s *Server) taskiemChatRoutes(r chi.Router) {
	r.Get("/taskiem-chat", s.taskiemHistory)
	r.Get("/chat-refs", s.chatRefs)
	r.Get("/chat/actions", s.chatActionsList)
	r.Get("/chat/actions/{id}/choices", s.chatActionChoices)
	r.Post("/chat/actions/{id}/run", s.chatActionRun)
	r.Get("/chat-card", s.chatCardGet)
	r.Post("/taskiem-chat", s.taskiemSay)
	r.Post("/taskiem-chat/files", s.taskiemSend)
	r.Post("/taskiem-chat/menus/{id}/close", s.closeMenu)
	// A voice note's recording, played back and deleted by who sent it
	// (chat_voice_note.go).
	r.Get("/taskiem-chat/{id}/recording", s.taskiemRecording)
	r.Delete("/taskiem-chat/{id}/recording", s.taskiemForgetRecording)
	r.With(s.need(PermInvoiceManage), s.tenantWide).Post("/taskiem-chat/expenses/{id}/save", s.saveExpenseCard) // chat_expense.go
	// The money-in and matched cards (chat_money_in_card.go).
	r.With(s.need(PermInvoiceManage), s.tenantWide).Post("/taskiem-chat/money-match", s.postMoneyMatch)
	r.With(s.need(PermInvoiceManage), s.tenantWide).Post("/taskiem-chat/money-in/{id}/answer", s.postMoneyInAnswer)
	r.With(s.need(PermInvoiceManage), s.tenantWide).Post("/taskiem-chat/matched/{id}/undo", s.postMatchedUndo)
	// The account card (chat_account_card.go): Pay fills the Pay sheet; Save as keeps it in Saved.
	r.With(s.need(PermMoneyPay)).Get("/taskiem-chat/accounts/{id}", s.getAccountCard)
	r.With(s.need(PermSavedManage), s.tenantWide).Post("/taskiem-chat/accounts/{id}/save", s.saveAccountCard)
	// The page order card, read again after an action (chat_page_order.go).
	r.With(s.need(PermOrders)).Get("/taskiem-chat/page-orders/{id}", s.getPageOrderCard)
}

// webMediaID names a file that came with a web message (chat.upload).
const webMediaID = "web"

type taskiemChatOut struct {
	Messages []TaskiemMessage `json:"messages"`
}

// taskiemSay is POST /v1/taskiem-chat: the person's message to Taskiem
// on the web (text, or reply, a button's id, with its title as text),
// read as one typed on WhatsApp; the answer is what Taskiem said, with
// its buttons live.
func (s *Server) taskiemSay(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil {
		s.fail(w, r, errForbidden)
		return
	}
	var in struct {
		Text  string `json:"text"`
		Reply string `json:"reply"`
		// On is the slip the reply answers (chat_order_slip.go).
		On uuid.UUID `json:"on"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Text = strings.TrimSpace(in.Text)
	if (in.Text == "" && in.Reply == "") || utf8.RuneCountInString(in.Text) > maxHistoryText || len(in.Reply) > 2048 || in.On != uuid.Nil && in.Reply == "" {
		s.fail(w, r, errBadRequest)
		return
	}
	msg := whatsapp.Inbound{Type: "text", Text: in.Text, Reply: in.Reply}
	if in.Reply != "" {
		msg.Type = "interactive"
	}
	s.taskiemAnswer(w, r, p, msg, nil, in.On)
}

// taskiemAnswer reads a message on the web as one typed on WhatsApp, and
// answers what Taskiem said.
func (s *Server) taskiemAnswer(w http.ResponseWriter, r *http.Request, p *Principal, msg whatsapp.Inbound, upload []byte, on uuid.UUID) {
	if !s.limiter("web-chat:"+p.UserID.String(), 3*time.Second, 20).Allow() {
		writeErr(w, http.StatusTooManyRequests, "slow down: a moment between messages")
		return
	}
	out, err := s.taskiemRun(r.Context(), p, msg, upload, on)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, taskiemChatOut{Messages: out})
}

// taskiemRun reads a message on the web as one typed on WhatsApp, and
// gives what Taskiem said, with the slip it answered (on) as it stands now.
func (s *Server) taskiemRun(ctx context.Context, p *Principal, msg whatsapp.Inbound, upload []byte, on uuid.UUID) ([]TaskiemMessage, error) {
	s.chatHooks()
	live := &webLive{user: p.UserID}
	ctx = context.WithValue(ctx, webLiveKey{}, live)
	s.settleMenus(ctx, p, msg)
	c := &chat{ch: &webChannel{s: s, tenant: p.TenantID}, addr: webAddr(p.UserID), in: msg, upload: upload, slip: on}
	var err error
	if p.you {
		// The Taskiem chat on You, in the person's money space (you_chat.go).
		err = s.converseYou(ctx, c, p)
	} else {
		err = s.converse(ctx, c, p.UserID)
	}
	clear(upload) // the file is not kept
	if err != nil {
		return nil, err
	}
	live.mu.Lock()
	out := slices.Clone(live.msgs)
	live.mu.Unlock()
	if slices.ContainsFunc(out, func(m TaskiemMessage) bool { return m.purchaseKind != nil }) {
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error { return s.attachPurchaseSlips(ctx, tx, p, out) }); err != nil {
			return nil, err
		}
	}
	if on != uuid.Nil {
		slip, err := s.slipAgain(ctx, p, on)
		if err != nil {
			return nil, err
		}
		out = append(slip, out...)
	}
	return out, nil
}

// taskiemSend is POST /v1/taskiem-chat/files: a voice note or a photo
// sent to Taskiem on the web, as a multipart form (file; text, a photo's
// caption); on You (/v1/me/taskiem-chat/files) a voice note only. Read as
// one sent on WhatsApp: a voice note is transcribed (when voice is on,
// Settings › Voice) and read as typed; a photo with
// a caption adds a product, or is the logo the set-up asked for. The file
// is held in memory only.
func (s *Server) taskiemSend(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil {
		s.fail(w, r, errForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, media.MaxVoiceBytes+(1<<20))
	if err := r.ParseMultipartForm(1 << 20); err != nil { //nolint:gosec // the body is bounded by MaxBytesReader above
		s.fail(w, r, fmt.Errorf("%w: send the file as a multipart form with a file field", errBadRequest))
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	f, _, err := r.FormFile("file")
	if err != nil {
		s.fail(w, r, fmt.Errorf("%w: the form has no file", errBadRequest))
		return
	}
	data, err := io.ReadAll(f)
	_ = f.Close()
	if err != nil || len(data) == 0 {
		s.fail(w, r, fmt.Errorf("%w: the file could not be read", errBadRequest))
		return
	}
	caption := strings.TrimSpace(r.FormValue("text"))
	if utf8.RuneCountInString(caption) > maxHistoryText {
		s.fail(w, r, errBadRequest)
		return
	}
	msg := whatsapp.Inbound{}
	switch ctype := http.DetectContentType(data); {
	case media.AudioType(data) != "":
		msg.Type, msg.Media = "audio", &whatsapp.Media{ID: webMediaID, MimeType: media.AudioType(data), Voice: true}
	case p.you:
		// The Taskiem chat on You takes voice notes only.
		s.fail(w, r, fmt.Errorf("%w: send a voice note", errBadRequest))
		return
	case ctype == "image/jpeg" || ctype == "image/png" || ctype == "image/webp":
		msg.Type, msg.Image, msg.Text = "image", &whatsapp.Media{ID: webMediaID, MimeType: ctype}, caption
	default:
		s.fail(w, r, fmt.Errorf("%w: send a voice note or a photo (JPEG, PNG or WebP)", errBadRequest))
		return
	}
	s.taskiemAnswer(w, r, p, msg, data, uuid.Nil)
}

// taskiemHistory is GET /v1/taskiem-chat: the person's own conversation
// with Taskiem in this business, on every channel, oldest first: the
// newest page, before (older) or after (newer, to follow it).
func (s *Server) taskiemHistory(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	out := taskiemChatOut{Messages: []TaskiemMessage{}}
	if p.UserID == uuid.Nil {
		writeJSON(w, http.StatusOK, out)
		return
	}
	q := r.URL.Query()
	var before, after *time.Time
	for k, dst := range map[string]**time.Time{"before": &before, "after": &after} {
		if v := q.Get(k); v != "" {
			t, err := time.Parse(time.RFC3339Nano, v)
			if err != nil {
				s.fail(w, r, errBadRequest)
				return
			}
			*dst = &t
		}
	}
	err := s.tx(r, func(tx pgx.Tx) error {
		if before == nil {
			// Today's order card for one who began working the orders
			// after it was written to the others (order_days.go).
			if err := s.lateDayCardTx(r.Context(), tx, p); err != nil {
				return err
			}
		}
		sql := `SELECT ` + taskiemCols + ` FROM chat_history
			WHERE tenant_id = $1 AND user_id = $2 AND expires_at > now()`
		args := []any{p.TenantID, p.UserID}
		order := ` ORDER BY created_at DESC, id DESC LIMIT 50`
		switch {
		case after != nil:
			sql += ` AND created_at > $3`
			args = append(args, *after)
			order = ` ORDER BY created_at, id LIMIT 200`
		case before != nil:
			sql += ` AND created_at < $3`
			args = append(args, *before)
		}
		rows, err := tx.Query(r.Context(), sql+order, args...)
		if err != nil {
			return err
		}
		out.Messages, err = s.taskiemRowsTx(r.Context(), tx, p, rows)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// A Smarto's card holds what it holds now (saved_smarto_chat.go): read
	// apart, a person's own things being under their own scope.
	if err := s.fillSmartos(r.Context(), p, out.Messages); err != nil {
		s.fail(w, r, err)
		return
	}
	// How a yes given to an app, or its workflow, stands (person_apps_chat.go).
	if err := s.fillApps(r.Context(), p, out.Messages); err != nil {
		s.fail(w, r, err)
		return
	}
	if after == nil {
		slices.Reverse(out.Messages)
	}
	writeJSON(w, http.StatusOK, out)
}

// taskiemCols are the columns a message of the conversation is read from
// (taskiemRowsTx).
const taskiemCols = `id, channel, inbound, kind, body, buttons, created_at, menu_done, payment_id, batch_id,
			voice_path IS NOT NULL, voice_seconds, heard, order_ref, order_step, approval_run, approval_step,
			purchase_ids, purchase_kind`

// taskiemSince is the person's own conversation with Taskiem, every channel,
// after a time, oldest first (the live stream's look): the same rows and
// words as GET /v1/taskiem-chat.
func (s *Server) taskiemSince(ctx context.Context, tx pgx.Tx, p *Principal, since time.Time, limit int) ([]TaskiemMessage, error) {
	rows, err := tx.Query(ctx, `SELECT `+taskiemCols+` FROM chat_history
		WHERE tenant_id = $1 AND user_id = $2 AND expires_at > now() AND created_at > $3 ORDER BY created_at, id LIMIT $4`, p.TenantID, p.UserID, since, limit)
	if err != nil {
		return nil, err
	}
	return s.taskiemRowsTx(ctx, tx, p, rows)
}

// taskiemRowsTx reads messages of the person's conversation (taskiemCols),
// each with what it is about as it stands now.
func (s *Server) taskiemRowsTx(ctx context.Context, tx pgx.Tx, p *Principal, rows pgx.Rows) ([]TaskiemMessage, error) {
	type row struct {
		m                   TaskiemMessage
		env                 map[string]any
		buttons             []string
		done                *string
		kept                bool
		seconds             *int
		heard               map[string]any
		orderRef, orderStep *string
	}
	got, err := pgx.CollectRows(rows, func(rr pgx.CollectableRow) (row, error) {
		var x row
		err := rr.Scan(&x.m.ID, &x.m.Channel, &x.m.Inbound, &x.m.Kind, &x.env, &x.buttons, &x.m.CreatedAt, &x.done, &x.m.Payment, &x.m.Batch, &x.kept, &x.seconds, &x.heard, &x.orderRef, &x.orderStep, &x.m.approvalRun, &x.m.approvalStep,
			&x.m.purchaseIDs, &x.m.purchaseKind)
		return x, err
	})
	if err != nil {
		return nil, err
	}
	out := make([]TaskiemMessage, 0, len(got))
	for _, x := range got {
		v, err := openText(ctx, s.Store.PII, tx, p.TenantID, x.env)
		switch {
		case errors.Is(err, pii.ErrErased):
			x.m.Text = pii.Erased
		case err != nil:
			return nil, err
		default:
			x.m.Text, _ = v.(string)
		}
		x.m.Text = menuWithDone(x.m.Kind, x.m.Text, x.done)
		x.m.Text = accountCardShown(x.m.Kind, x.m.Text) // chat_account_card.go
		x.m.Voice = voiceOfRow(x.m.Kind, x.kept, x.seconds)
		x.m.Heard = s.openHeard(ctx, tx, p.TenantID, x.heard)
		x.m.OrderRef, x.m.OrderStep = deref(x.orderRef), deref(x.orderStep)
		for _, b := range x.buttons {
			x.m.Buttons = append(x.m.Buttons, TaskiemButton{Title: b})
		}
		out = append(out, x.m)
	}
	if err := attachPaymentStatus(ctx, tx, out); err != nil {
		return nil, err
	}
	if err := attachDebtUndone(ctx, tx, p, out); err != nil { // chat_debtors.go
		return nil, err
	}
	if err := attachLeakState(ctx, tx, p, out); err != nil { // chat_leaks.go
		return nil, err
	}
	if err := attachOrderDayState(ctx, tx, p, out); err != nil { // order_days.go
		return nil, err
	}
	if err := s.finishRequestCards(ctx, tx, p, out); err != nil { // order_finish.go
		return nil, err
	}
	if err := s.attachPageOrderState(ctx, tx, p, out); err != nil { // chat_page_order.go
		return nil, err
	}
	if err := s.attachMoneyInHeld(ctx, tx, p, out); err != nil { // chat_money_in_card.go
		return nil, err
	}
	if err := s.attachApprovalCards(ctx, tx, p, out); err != nil { // chat_approval_card.go
		return nil, err
	}
	if err := s.attachLiveButtons(ctx, tx, p, out); err != nil {
		return nil, err
	}
	return out, s.attachPurchaseSlips(ctx, tx, p, out) // chat_order_slip.go
}

// liveButtonsTTL is how long the buttons of an unanswered answer stay
// pressable: as long as the step they belong to (waPendingTTL).
const liveButtonsTTL = waPendingTTL

// keepLiveButtons keeps the ids of the buttons an answer on the web came
// with (replacing the answer's before), or, an answer with none, forgets
// them: the question is over.
func (s *Server) keepLiveButtons(ctx context.Context, tenant, user, message uuid.UUID, buttons []whatsapp.Button) {
	var kept []TaskiemButton
	for _, b := range buttons {
		if b.ID != "" && strings.TrimSpace(b.Title) != "" && len(kept) < 10 {
			kept = append(kept, TaskiemButton{ID: b.ID, Title: cutRunes(strings.TrimSpace(b.Title), 40)})
		}
	}
	if len(kept) == 0 {
		s.clearLiveButtons(ctx, tenant, user)
		return
	}
	raw, err := json.Marshal(kept)
	if err != nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		// Sealed: the ids carry decision tokens.
		env, err := s.Store.PII.SealTx(ctx, tx, tenant, "other", string(raw))
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO chat_live_buttons (tenant_id, user_id, message_id, buttons, expires_at)
			VALUES ($1, $2, $3, $4, now() + $5::interval)
			ON CONFLICT (tenant_id, user_id) DO UPDATE SET message_id = EXCLUDED.message_id, buttons = EXCLUDED.buttons, expires_at = EXCLUDED.expires_at`,
			tenant, user, message, env, liveButtonsTTL.String())
		return err
	})
	if err != nil {
		s.Logger.Warn("chat history: live buttons not kept", "tenant", tenant, "err", err)
	}
}

// clearLiveButtons forgets the buttons still to be pressed.
func (s *Server) clearLiveButtons(ctx context.Context, tenant, user uuid.UUID) {
	if tenant == uuid.Nil || user == uuid.Nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `DELETE FROM chat_live_buttons WHERE tenant_id = $1 AND user_id = $2`, tenant, user)
		return err
	})
	if err != nil {
		s.Logger.Warn("chat history: live buttons not cleared", "tenant", tenant, "err", err)
	}
}

// attachLiveButtons gives the answer the live buttons belong to its buttons'
// ids, when it is among these messages and they have not expired. Every
// other message has its buttons by title only.
func (s *Server) attachLiveButtons(ctx context.Context, tx pgx.Tx, p *Principal, msgs []TaskiemMessage) error {
	if len(msgs) == 0 {
		return nil
	}
	var message uuid.UUID
	var env map[string]any
	err := tx.QueryRow(ctx, `SELECT message_id, buttons FROM chat_live_buttons
		WHERE tenant_id = $1 AND user_id = $2 AND expires_at > now()`, p.TenantID, p.UserID).Scan(&message, &env)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	v, err := s.Store.PII.OpenTx(ctx, tx, p.TenantID, env)
	if err != nil {
		if errors.Is(err, pii.ErrErased) {
			return nil
		}
		return err
	}
	text, _ := v.(string)
	var live []TaskiemButton
	if err := json.Unmarshal([]byte(text), &live); err != nil {
		s.Logger.Warn("chat history: live buttons unreadable", "tenant", p.TenantID, "err", err)
		return nil
	}
	if len(live) == 0 {
		return nil
	}
	for i := range msgs {
		if msgs[i].ID == message {
			msgs[i].Buttons = live
		}
	}
	return nil
}
