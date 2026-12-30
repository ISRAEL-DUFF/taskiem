package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Money in that is not for an invoice, in the chat (docs/spec/
// money-in-not-for-an-invoice.md §3.5, phase 3):
//
//   - a payment asked about in chat ("Is this for INV-0104?") has a third
//     button, Not for an invoice, offering the reasons as a list: the
//     five, the business's own words most used first, and Other… (the
//     words in the next message). The choice is recorded at once, as
//     POST /v1/money/entries/{id}/explain records it (invoice.manage),
//     and said back with where to undo it;
//   - a reply quoting a money-in message ("that was my money", "loan",
//     "for POS settlement") says the same, shown first and recorded on
//     yes; "not for an invoice" offers the list;
//   - "cash in 50,000 loan from Ade" records cash in and what it was, in
//     one transaction (whatsapp_money.go).
//
// The buttons carry a payload signed with the chat token key, as the match
// buttons do: what it does, the business, the money and the member it was
// sent to, and for a reason its number (explainReasonNumbers) and, for one
// of the business's own words, the words. A press counts only when the
// signature holds, it comes from that member's chat, and the member holds
// invoice.manage in that business then.

const explainButtonPrefix = "mx1."

// What an explain button does.
const (
	explainAsk    byte = 'a' // offer the reasons
	explainReason byte = 'r' // record a reason (Other with its words)
	explainOther  byte = 'o' // ask for Other's words
)

// maxButtonWords is how many bytes of a business's own words a button can
// carry and stay within WhatsApp's 200 characters for a row's id; longer
// words are not offered as quick choices (they are typed under Other…).
const maxButtonWords = 60

// chatMoneySentTTL is how long a reply to a money-in message is tied to
// its money.
const chatMoneySentTTL = 14 * 24 * time.Hour

// explainReasonNumbers are the reasons as buttons sent carry them, by
// place: a button lives as long as its message, so a new reason goes at
// the end, wherever matching.Reasons lists it.
var explainReasonNumbers = []string{matching.ReasonOwnerMoney, matching.ReasonLoan, matching.ReasonOwnTransfer, matching.ReasonSale, matching.ReasonNotOurs,
	matching.ReasonOther, matching.ReasonSettlement}

type explainButton struct {
	Action byte
	Tenant uuid.UUID
	Entry  uuid.UUID
	User   uuid.UUID
	// Reason is the reason's key (explainReason only); Words Other's.
	Reason string
	Words  string
}

func explainButtonMAC(key, body []byte) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte("taskiem/explain-button/v1\x00"))
	m.Write(body)
	return m.Sum(nil)[:16]
}

func signExplainButton(key []byte, b explainButton) string {
	reason := byte(0xff)
	if i := slices.Index(explainReasonNumbers, b.Reason); i >= 0 && i < 0xff {
		reason = byte(i)
	}
	body := make([]byte, 0, 50+len(b.Words))
	body = append(body, b.Action)
	body = append(body, b.Tenant[:]...)
	body = append(body, b.Entry[:]...)
	body = append(body, b.User[:]...)
	body = append(body, reason)
	body = append(body, b.Words...)
	return explainButtonPrefix + base64.RawURLEncoding.EncodeToString(body) + "." + base64.RawURLEncoding.EncodeToString(explainButtonMAC(key, body))
}

var errBadExplainButton = errors.New("api: not a valid explain button")

// parseExplainButton checks a payload's signature and reads it.
func parseExplainButton(key []byte, payload string) (explainButton, error) {
	var b explainButton
	rest, ok := strings.CutPrefix(payload, explainButtonPrefix)
	if !ok || len(key) < 32 || len(payload) > 200 {
		return b, errBadExplainButton
	}
	b64, m64, ok := strings.Cut(rest, ".")
	if !ok {
		return b, errBadExplainButton
	}
	body, err1 := base64.RawURLEncoding.DecodeString(b64)
	mac, err2 := base64.RawURLEncoding.DecodeString(m64)
	if err1 != nil || err2 != nil || len(body) < 50 || len(mac) != 16 || !hmac.Equal(mac, explainButtonMAC(key, body)) {
		return b, errBadExplainButton
	}
	b.Action = body[0]
	copy(b.Tenant[:], body[1:17])
	copy(b.Entry[:], body[17:33])
	copy(b.User[:], body[33:49])
	if i := int(body[49]); i < len(explainReasonNumbers) {
		b.Reason = explainReasonNumbers[i]
	}
	b.Words = string(body[50:])
	switch {
	case b.Action == explainReason && b.Reason == "":
		return b, errBadExplainButton
	case b.Action != explainReason && b.Action != explainAsk && b.Action != explainOther:
		return b, errBadExplainButton
	}
	return b, nil
}

// notForInvoiceButton is the third button under a payment asked about:
// the reasons, for user.
func (s *Server) notForInvoiceButton(l lang.Tag, tenant, entry, user uuid.UUID) whatsapp.Button {
	return whatsapp.Button{ID: signExplainButton(s.chatSigner().Key, explainButton{Action: explainAsk, Tenant: tenant, Entry: entry, User: user}),
		Title: tr(l, "button.not_for_invoice")}
}

// notForInvoiceReply is what the Taskiem chat sends (POST
// /v1/taskiem-chat, reply) for a payment's Not for an invoice: "" when the
// chat cannot sign one.
func (s *Server) notForInvoiceReply(tenant, entry, user uuid.UUID) string {
	key := s.chatSigner().Key
	if len(key) < 32 {
		return ""
	}
	return signExplainButton(key, explainButton{Action: explainAsk, Tenant: tenant, Entry: entry, User: user})
}

// moneyInFacts are what a question about money in says of it: what is
// left of it to say, and when it came.
type moneyInFacts struct {
	Left int64
	When time.Time
}

func (s *Server) moneyInFactsOf(ctx context.Context, tenant, entry uuid.UUID) (moneyInFacts, error) {
	var f moneyInFacts
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT COALESCE(taskiem_money_entry_left(id), 0), COALESCE(occurred_at, recorded_at) FROM money_entries
			WHERE tenant_id = $1 AND id = $2 AND direction = 'in'`, tenant, entry).Scan(&f.Left, &f.When)
	})
	return f, err
}

// saidWords is what money in was, after "as" or "was": "the owner's
// money", "other income: POS settlement".
func saidWords(l lang.Tag, reason, words string) string {
	return tr(l, "wa.explain.said."+reason, "words", whatsapp.SafeText(words))
}

// explainChoices are the reasons as buttons, signed for user: the five,
// the business's own words (most used first, as many as fit a WhatsApp
// list of ten), then Other….
func (s *Server) explainChoices(ctx context.Context, l lang.Tag, tenant, entry, user uuid.UUID) ([]whatsapp.Button, error) {
	key := s.chatSigner().Key
	b := explainButton{Action: explainReason, Tenant: tenant, Entry: entry, User: user}
	var out []whatsapp.Button
	var reasons []matching.Reason
	var words []matching.Words
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		if reasons, err = matching.ReasonsOf(ctx, tx, tenant, entry); err != nil {
			return err
		}
		words, err = matching.QuickWords(ctx, tx, tenant, 20)
		return err
	}); err != nil {
		return nil, err
	}
	for _, r := range reasons {
		if r.Reason == matching.ReasonOther {
			continue
		}
		b.Reason = r.Reason
		out = append(out, whatsapp.Button{ID: signExplainButton(key, b), Title: tr(l, "wa.explain.reason."+r.Reason)})
	}
	b.Reason = matching.ReasonOther
	for _, w := range words {
		if len(out) == 9 {
			break
		}
		if len(w.Words) > maxButtonWords {
			continue
		}
		b.Words = w.Words
		out = append(out, whatsapp.Button{ID: signExplainButton(key, b), Title: whatsapp.SafeText(w.Words)})
	}
	other := explainButton{Action: explainOther, Tenant: tenant, Entry: entry, User: user}
	return append(out, whatsapp.Button{ID: signExplainButton(key, other), Title: tr(l, "wa.explain.other")}), nil
}

// sayExplainChoices asks what money in was, with the reasons: a list on
// WhatsApp, buttons elsewhere.
func (s *Server) sayExplainChoices(ctx context.Context, c *chat, tenant tenantRef, entry uuid.UUID) error {
	f, err := s.moneyInFactsOf(ctx, tenant.ID, entry)
	if errors.Is(err, pgx.ErrNoRows) {
		return s.waSay(ctx, c.ch, c.addr, tenant.Name, c.t("wa.button_invalid"))
	}
	if err != nil {
		return err
	}
	if f.Left <= 0 {
		return s.waSay(ctx, c.ch, c.addr, tenant.Name, c.t("wa.explain.refused", "reason", "nothing is left of this payment to explain: it is matched or explained already"))
	}
	choices, err := s.explainChoices(ctx, c.lang.Tag, tenant.ID, entry, c.p.UserID)
	if err != nil {
		return err
	}
	text := c.t("wa.explain.ask", "amount", invoicing.Naira(f.Left), "when", f.When.In(lagos()).Format("2 Jan 15:04"))
	if c.note != "" {
		text, c.note = c.note+"\n\n"+text, ""
	}
	m := whatsapp.Message{Text: c.ch.Prefix(tenant.Name) + text, Tenant: tenant.ID}
	if c.ch.Name() == "whatsapp" {
		l := &whatsapp.List{Button: c.t("menu.choose"), Sections: []whatsapp.ListSection{{}}}
		for _, b := range choices {
			l.Sections[0].Rows = append(l.Sections[0].Rows, whatsapp.ListRow{ID: b.ID, Title: clipRow(b.Title)})
		}
		m.List = l
	} else {
		for _, b := range choices {
			m.Buttons = append(m.Buttons, whatsapp.Button{ID: b.ID, Title: clipTitle(b.Title)})
		}
	}
	_, err = c.ch.Send(ctx, c.addr, m)
	return err
}

// pressTenant is the business a signed button names, which the person
// must belong to, and who they are there; ok is false (and the person
// told) when they do not.
func (s *Server) pressTenant(ctx context.Context, c *chat, id uuid.UUID) (tenantRef, *Principal, bool, error) {
	if id == c.tenant.ID {
		return c.tenant, c.p, true, nil
	}
	for _, t := range c.tenants {
		if t.ID == id {
			p, err := s.principalOf(ctx, t.ID, c.p.UserID)
			if err != nil {
				return t, nil, false, s.waSay(ctx, c.ch, c.addr, t.Name, c.t("wa.cannot_act", "org", t.Name))
			}
			return t, p, true, nil
		}
	}
	return c.tenant, nil, false, c.say(ctx, s, c.t("wa.button_invalid"))
}

// explainPress handles a tapped Not for an invoice, a reason, or Other….
func (s *Server) explainPress(ctx context.Context, c *chat, payload string) error {
	b, err := parseExplainButton(s.chatSigner().Key, payload)
	if err != nil || s.Invoices == nil {
		return c.say(ctx, s, c.t("wa.button_invalid"))
	}
	tenant, p, ok, err := s.pressTenant(ctx, c, b.Tenant)
	if !ok || err != nil {
		return err
	}
	say := func(text string, buttons ...whatsapp.Button) error {
		return s.waSay(ctx, c.ch, c.addr, tenant.Name, text, buttons...)
	}
	if b.User != p.UserID {
		return say(c.t("wa.match.other_person"))
	}
	if !p.Can(PermInvoiceManage) {
		return say(c.t("wa.match.denied", "org", tenant.Name))
	}
	switch b.Action {
	case explainAsk:
		cp := *c
		cp.p = p
		return s.sayExplainChoices(ctx, &cp, tenant, b.Entry)
	case explainOther:
		// The words come in the next message, in the business it is
		// about.
		if tenant.ID != c.tenant.ID {
			if err := c.ch.Touch(ctx, c.addr, false, true, &tenant.ID); err != nil {
				return err
			}
			c.tenant, c.p = tenant, p
		}
		entry := b.Entry
		if err := s.saveSession(ctx, c, stateCollecting, chatData{Money: &chatMoney{Kind: "explain", Entry: &entry, AskWords: true}}, waPendingTTL); err != nil {
			return err
		}
		return say(c.t("wa.explain.words_ask"))
	}
	text, err := s.explainInChat(ctx, c, tenant, p, b.Entry, matching.Explain{Reason: b.Reason, Words: b.Words})
	if err != nil {
		return err
	}
	return say(text)
}

// explainInChat records what money in was, as the API's explain does
// (the same engine path, audited as money.explain), and answers what to
// say back: where to undo it, or why it was refused.
func (s *Server) explainInChat(ctx context.Context, c *chat, tenant tenantRef, p *Principal, entry uuid.UUID, x matching.Explain) (string, error) {
	if !p.Can(PermInvoiceManage) {
		return c.t("wa.match.denied", "org", tenant.Name), nil
	}
	var out matching.Explanation
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant.ID}, func(tx pgx.Tx) error {
		var err error
		if out, err = matching.ExplainTx(ctx, tx, tenant.ID, entry, x, p.Actor(), time.Now()); err != nil {
			return err
		}
		return auditChatExplained(ctx, tx, p, c.ch.Name(), out)
	})
	var ref *matching.Refusal
	switch {
	case errors.As(err, &ref):
		return c.t("wa.explain.refused", "reason", ref.Message), nil
	case errors.Is(err, invoicing.ErrNotFound):
		return c.t("wa.button_invalid"), nil
	case errors.Is(err, invoicing.ErrInvalid):
		return c.t("wa.explain.refused", "reason", strings.TrimPrefix(err.Error(), invoicing.ErrInvalid.Error()+": ")), nil
	case err != nil:
		return "", err
	}
	what := saidWords(c.lang.Tag, out.Reason, out.Words)
	if s.PublicURL == "" {
		return c.t("wa.explain.done", "what", what), nil
	}
	return c.t("wa.explain.done_link", "what", what, "link", s.PublicURL+"/money/transactions/"+entry.String()), nil
}

// auditChatExplained records an explanation said in chat, as the API
// does: the reason and amount, never the words or note.
func auditChatExplained(ctx context.Context, tx pgx.Tx, p *Principal, channel string, x matching.Explanation) error {
	raw, _ := json.Marshal(map[string]any{"entry": x.EntryID.String(), "reason": x.Reason, "amount_kobo": x.AmountKobo, "how": "person", "channel": channel})
	_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, $2, $3, $4, $5, $6)`, p.TenantID, p.ActorType(), p.Actor(), "money.explain", x.ID.String(), raw)
	return err
}

// keepMoneySent ties a money-in message sent to a member to its money, so
// a reply quoting it says what the money was.
func (s *Server) keepMoneySent(ctx context.Context, tenant, user uuid.UUID, channel, id string, entry uuid.UUID) {
	if id == "" || len(id) > 200 || (channel != "whatsapp" && channel != "telegram" && channel != "slack") {
		return
	}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM chat_money_sent WHERE tenant_id = $1 AND user_id = $2 AND expires_at <= now()`, tenant, user); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO chat_money_sent (tenant_id, user_id, channel, message_id, entry_id, expires_at) VALUES ($1, $2, $3, $4, $5, now() + $6::interval)
			ON CONFLICT (tenant_id, user_id, channel, message_id) DO UPDATE SET entry_id = $5, expires_at = now() + $6::interval`,
			tenant, user, channel, id, entry, chatMoneySentTTL.String())
		return err
	}); err != nil {
		s.Logger.Warn("matching: keeping a money-in message", "tenant", tenant, "err", err)
	}
}

// moneySentOf is the money a quoted message was about, in tenant, for
// the person; false when it was none.
func (s *Server) moneySentOf(ctx context.Context, tenant, user uuid.UUID, channel, id string) (uuid.UUID, bool, error) {
	var entry uuid.UUID
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT entry_id FROM chat_money_sent WHERE tenant_id = $1 AND user_id = $2 AND channel = $3 AND message_id = $4 AND expires_at > now()`,
			tenant, user, channel, id).Scan(&entry)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return entry, false, nil
	}
	return entry, err == nil, err
}

// moneyInAnswer reads what money in was from words: a reason (with what
// follows as its note), "for <words>" (Other in those words), or that it
// was not for an invoice (ask true). ok is false for words that say none.
func moneyInAnswer(text string, tags []lang.Tag) (x matching.Explain, ask, ok bool) {
	text = strings.TrimSpace(text)
	a, rest, found := lang.MatchMoneyIn(text, tags)
	if found {
		if a == lang.MoneyNotForInvoice {
			return x, true, true
		}
		x.Reason = string(a)
		if utf8.RuneCountInString(rest) <= matching.MaxNote {
			x.Note = rest
		}
		return x, false, true
	}
	f := strings.Fields(text)
	var forWords []string
	for _, t := range tags {
		forWords = append(forWords, lang.ForWords(t)...)
	}
	if len(f) > 1 && (strings.EqualFold(f[0], "for") || isForWord(f[0], forWords)) {
		words := strings.Join(f[1:], " ")
		if r := []rune(words); len(r) > matching.MaxWords {
			words = strings.TrimSpace(string(r[:matching.MaxWords]))
		}
		return matching.Explain{Reason: matching.ReasonOther, Words: words}, false, true
	}
	return x, false, false
}

// waMoneyInReply reads a reply quoting a money-in message: what the money
// was, shown first and recorded on yes; "not for an invoice" offers the
// reasons. done is false when the quoted message is none of them, or the
// words say nothing of what the money was. The Taskiem chat on the web
// and in the app quotes no message, so it never gets here.
func (s *Server) waMoneyInReply(ctx context.Context, c *chat) (bool, error) {
	text := strings.TrimSpace(c.in.Text)
	if c.in.Quoted == "" || c.in.Reply != "" || text == "" || s.Invoices == nil || c.p == nil {
		return false, nil
	}
	x, ask, ok := moneyInAnswer(text, c.lang.Match())
	if !ok {
		return false, nil
	}
	tenants := append([]tenantRef{c.tenant}, c.tenants...)
	for _, t := range tenants {
		if t.ID == uuid.Nil {
			continue
		}
		entry, found, err := s.moneySentOf(ctx, t.ID, c.p.UserID, c.ch.Name(), c.in.Quoted)
		if err != nil {
			return true, err
		}
		if !found {
			continue
		}
		tenant, p, ok, err := s.pressTenant(ctx, c, t.ID)
		if !ok || err != nil {
			return true, err
		}
		if !p.Can(PermInvoiceManage) {
			return true, s.waSay(ctx, c.ch, c.addr, tenant.Name, c.t("wa.match.denied", "org", tenant.Name))
		}
		if tenant.ID != c.tenant.ID {
			if err := c.ch.Touch(ctx, c.addr, false, true, &tenant.ID); err != nil {
				return true, err
			}
			c.tenant, c.p = tenant, p
		}
		if ask {
			return true, s.sayExplainChoices(ctx, c, tenant, entry)
		}
		f, err := s.moneyInFactsOf(ctx, tenant.ID, entry)
		if err != nil {
			return true, err
		}
		if f.Left <= 0 {
			return true, c.say(ctx, s, c.t("wa.explain.refused", "reason", "nothing is left of this payment to explain: it is matched or explained already"))
		}
		// Shown as it will be recorded: "for POS settlement" is a payout
		// of the sales in the log.
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant.ID}, func(tx pgx.Tx) error {
			var channel string
			if err := tx.QueryRow(ctx, `SELECT channel FROM money_entries WHERE tenant_id = $1 AND id = $2`, tenant.ID, entry).Scan(&channel); err != nil {
				return err
			}
			var err error
			x, err = matching.Meant(ctx, tx, tenant.ID, channel, f.When, f.Left, x)
			return err
		}); err != nil {
			return true, err
		}
		m := &chatMoney{Kind: "explain", Entry: &entry, Reason: x.Reason, Words: x.Words, Note: x.Note, AmountKobo: f.Left,
			When: f.When.In(lagos()).Format("2 Jan 15:04")}
		data := chatData{Money: m, Nonce: uuid.NewString()}
		if err := s.saveSession(ctx, c, stateConfirming, data, waPendingTTL); err != nil {
			return true, err
		}
		return true, c.say(ctx, s, explainConfirmText(c, m), moneyButtons(c)...)
	}
	return false, nil
}

func explainConfirmText(c *chat, m *chatMoney) string {
	return c.t("wa.explain.confirm", "amount", invoicing.Naira(m.AmountKobo), "when", m.When, "what", saidWords(c.lang.Tag, m.Reason, m.Words))
}

// waExplainReply answers what waits about money in: Other's words, or yes
// or no to what a reply said it was.
func (s *Server) waExplainReply(ctx context.Context, c *chat, text, cmd string) error {
	m := c.data.Money
	if m.Entry == nil {
		_ = s.saveSession(ctx, c, stateIdle, chatData{}, 0)
		return c.say(ctx, s, c.t("wa.money.not_recorded"))
	}
	if m.AskWords {
		if c.in.Reply != "" {
			// Another button: the words are let go, and it is read.
			if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
				return err
			}
			c.state, c.data = stateIdle, chatData{}
			return s.waCommand(ctx, c)
		}
		words := strings.Join(strings.Fields(text), " ")
		if words == "" {
			return c.say(ctx, s, c.t("wa.explain.words_ask"))
		}
		if utf8.RuneCountInString(words) > matching.MaxWords {
			return c.say(ctx, s, c.t("wa.explain.words_long"))
		}
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		out, err := s.explainInChat(ctx, c, c.tenant, c.p, *m.Entry, matching.Explain{Reason: matching.ReasonOther, Words: words})
		if err != nil {
			return err
		}
		return c.say(ctx, s, out)
	}
	switch cmd {
	case "yes", "y", "confirm":
	case "no", "n":
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.explain.left"))
	default:
		return c.say(ctx, s, c.t("wa.explain.reminder"), moneyButtons(c)...)
	}
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	out, err := s.explainInChat(ctx, c, c.tenant, c.p, *m.Entry, matching.Explain{Reason: m.Reason, Words: m.Words, Note: m.Note})
	if err != nil {
		return err
	}
	return c.say(ctx, s, out)
}

// notExplainedDailyLine is the morning summary's money nobody said
// anything of (§5.2, Q7): "2 payments, ₦85,000, not explained yet", with
// To match's link. "" when there is none.
func (s *Server) notExplainedDailyLine(ctx context.Context, tx pgx.Tx, l lang.Tag, tenant uuid.UUID) (string, error) {
	n, kobo, err := matching.NotExplained(ctx, tx, tenant)
	if err != nil || n == 0 {
		return "", err
	}
	line := tr(l, "money.daily.not_explained", "n", fmt.Sprint(n), "amount", invoicing.Naira(kobo))
	if n == 1 {
		line = tr(l, "money.daily.not_explained_one", "amount", invoicing.Naira(kobo))
	}
	if s.PublicURL != "" {
		line += "\n" + tr(l, "money.daily.to_match", "link", s.PublicURL+"/invoices/match")
	}
	return line, nil
}

// explainedDailyLines are, for an owner, what someone other than an
// owner said money in was since the business's last summary (Q4): each
// once, as summaries cover what came after the one before. "" for anyone
// else, or when there is none.
func explainedDailyLines(ctx context.Context, tx pgx.Tx, l lang.Tag, tenant, user, digest uuid.UUID) (string, error) {
	var owner bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM memberships WHERE tenant_id = $1 AND user_id = $2 AND role = 'owner')`, tenant, user).Scan(&owner); err != nil || !owner {
		return "", err
	}
	var from, to time.Time
	if err := tx.QueryRow(ctx, `SELECT COALESCE((SELECT max(p.sent_at) FROM money_digests p WHERE p.tenant_id = d.tenant_id AND p.kind = 'daily' AND p.outcome = 'sent' AND p.period < d.period),
			(d.period::timestamp AT TIME ZONE 'Africa/Lagos')), d.sent_at FROM money_digests d WHERE d.id = $1`, digest).Scan(&from, &to); err != nil {
		return "", err
	}
	said, err := matching.ExplainedByOthers(ctx, tx, tenant, from, to, 20)
	if err != nil || len(said) == 0 {
		return "", err
	}
	lines := []string{tr(l, "money.daily.explained_head")}
	for _, x := range said {
		lines = append(lines, tr(l, "money.daily.explained", "name", whatsapp.SafeText(x.ByName), "amount", invoicing.Naira(x.AmountKobo),
			"what", saidWords(l, x.Reason, x.Words)))
	}
	return strings.Join(lines, "\n"), nil
}
