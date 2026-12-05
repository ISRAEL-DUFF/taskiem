package api

import (
	"context"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// The Taskiem chat on You (docs/spec/personal-money.md §5, §6; phase 2):
// the person's own conversation with Taskiem, kept in their money space
// (made the first time it is used, with no wallet needed), for their own
// money and saved things. It is the web and app's Taskiem chat, mounted
// under /v1/me/ through asYou: the history, a message and its answer, the
// menus and their actions, and the live stream.
//
//   - Money words: "send 20k to @adeyemi for baby snacks", "transfer 5k
//     to 0123456789 gtbank", "balance", "my account number", airtime and
//     bills, and the Smarto words, on the person's own saved things
//     (Mine): the chat's principal holds money.pay alone, so nothing is
//     saved to, or read from, a business.
//   - Questions and reminders about saved things, as in a business.
//   - A business's command ("record a sale", stock, invoices, staff, a
//     business's orders, payroll) is answered "That is for a business.
//     Start something to have one.", with Start something.
//   - "Where is my order?" points at Orders on You; "help" and a topic's
//     words show the menus, of the actions You has.
//
// Nothing here acts in a business: waCommand hands a You chat to
// waYouCommand before reading anything.

// youStartButton is the Start something button's id.
const youStartButton = "you:start"

func (s *Server) youChatRoutes(r chi.Router) {
	y := func(h http.HandlerFunc) http.HandlerFunc { return s.asYou(true, h) }
	r.Get("/me/taskiem-chat", y(s.taskiemHistory))
	r.Post("/me/taskiem-chat", y(s.taskiemSay))
	r.Get("/me/taskiem-chat/stream", y(s.chatStream))
	r.Post("/me/taskiem-chat/menus/{id}/close", y(s.closeMenu))
	r.Get("/me/chat/actions", y(s.chatActionsList))
	r.Get("/me/chat/actions/{id}/choices", y(s.chatActionChoices))
	r.Post("/me/chat/actions/{id}/run", y(s.chatActionRun))
}

// youChatPrincipal is the person in their Taskiem chat on You: the owner
// of their money space, who may pay from it, and nothing else (their saved
// things are theirs, Mine, which needs no permission).
func youChatPrincipal(p *Principal) *Principal {
	c := *p
	c.Permissions = map[string]bool{PermMoneyPay: true}
	return &c
}

// youActions are the menus' actions on You: paying and the person's own
// saved things.
var youActions = []string{"pay.person", "pay.account", "saved.add", "saved.ask", "saved.remind", "saved.reminders"}

// converseYou handles a message in the person's Taskiem chat on You, in
// their money space (p is its owner, asYou): the language, then what the
// message is.
func (s *Server) converseYou(ctx context.Context, c *chat, p *Principal) error {
	var name string
	if err := s.tenantTx(ctx, p.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, p.TenantID).Scan(&name)
	}); err != nil {
		return err
	}
	c.p = youChatPrincipal(p)
	c.tenant = tenantRef{ID: p.TenantID, Name: name, Kind: "personal"}
	c.tenants = []tenantRef{c.tenant}
	ctx = withChatTenant(ctx, c.tenant.ID)
	s.recordHeard(ctx, c)
	text := ""
	if c.in.Type == "text" {
		text = c.in.Text
	}
	c.lang = s.chooseLang(ctx, c.tenant.ID, c.addr, text)
	if c.lang.Detected {
		c.note = c.t("lang.detected", "language", langName(c.lang.Tag))
	}
	// A key typed into the chat is never acted on or kept.
	if done, err := s.keyGuard(ctx, c, text); done || err != nil {
		return err
	}
	if err := s.loadSession(ctx, c); err != nil {
		return err
	}
	if yes, stale := staleYes(c.in.Reply, c.data.Ask); yes {
		if stale || c.state == stateIdle {
			if c.state == stateIdle {
				return c.say(ctx, s, c.t("wa.yes_stale_none"))
			}
			return c.say(ctx, s, c.t("wa.yes_stale"))
		}
		c.in.Reply = "yes"
	}
	return s.waYouCommand(ctx, c)
}

// youBusinessWords are a business's commands in English, said on You.
var youBusinessWords = regexp.MustCompile(`^(record (a )?sales?|sold|sell|stock|restock|invoices?|send (an? )?invoice|payroll|pay (the )?staff|staff|my team|team|invite|riders?|customers?|suppliers?|` +
	`cash (in|out)|expenses?|spent|how did (we|i) do|clock (in|out)|handover|hand over|my tasks|approvals?|open (my )?shop|close (my )?shop|my shop|storefront|` +
	`who owes( me)?|add \S+ .* as \S+|count|received|deliver order|order \S+ (ready|delivered)|new table|tables)\b`)

// youOrderWords ask where the person's own order is.
var youOrderWords = regexp.MustCompile(`\b(my orders?|where is my order|where's my order|track (my )?order|order status)\b`)

// youMoneyWords answers "balance" and "my account number" on You: the
// wallet's, or how to open it.
func (s *Server) youMoneyWords(ctx context.Context, c *chat, cmd string) (bool, error) {
	var balance bool
	switch cmd {
	case "my account number", "account number", "my account", "my bank account", "pay me", "my number for payments", "my wallet account number":
	case "balance", "my balance", "wallet balance", "my wallet", "how much do i have":
		balance = true
	default:
		return false, nil
	}
	var m *receiveMoney
	if err := s.tenantTx(ctx, c.tenant.ID, func(tx pgx.Tx) error {
		var err error
		m, err = loadReceiveMoney(ctx, tx, c.tenant.ID)
		return err
	}); err != nil {
		return true, err
	}
	if m == nil {
		return true, c.say(ctx, s, c.t("you.chat.no_wallet"))
	}
	if !balance {
		if m.AccountNumber == nil {
			return true, c.say(ctx, s, c.t("you.chat.no_number"))
		}
		return true, c.say(ctx, s, c.t("you.chat.account", "account", *m.AccountNumber, "bank", deref(m.BankName), "name", deref(m.AccountName)))
	}
	available, ok := s.receiveBalance(ctx, c.tenant.ID)
	if !ok {
		return true, c.say(ctx, s, c.t("wa.receive.balance_unknown"))
	}
	return true, c.say(ctx, s, c.t("wa.receive.balance", "amount", invoicing.Naira(available)))
}

// youIsBusiness says whether a message is a business's command.
func youIsBusiness(cmd string, m lang.Match, matched bool) bool {
	if matched && !slices.Contains([]lang.Intent{lang.IntentNone, lang.IntentHelp, lang.IntentCancel, lang.IntentYes, lang.IntentNo, lang.IntentLanguage}, m.Intent) {
		return true
	}
	return youBusinessWords.MatchString(cmd)
}

// waYouCommand reads a message in the person's Taskiem chat on You. Only
// what You has is read: a pending step of its own, the person's saved
// things and Smartos, paying, bills, the wallet's words, help; anything a
// business does is answered as such.
func (s *Server) waYouCommand(ctx context.Context, c *chat) (err error) {
	text := c.in.Text
	if c.in.Reply != "" {
		text = c.in.Reply
	}
	cmd := normalizeCommand(text)
	if c.in.Reply == youStartButton {
		link := ""
		if s.PublicURL != "" {
			link = strings.TrimRight(s.PublicURL, "/") + "/start-something"
		}
		return c.say(ctx, s, c.t("you.chat.start", "link", link))
	}
	// A part of a Smarto offered as its main one: its buttons.
	if done, err := s.waSmartMainReply(ctx, c, c.in.Reply); done || err != nil {
		return err
	}
	defer func() {
		if err == nil && c.mainOffer != nil {
			m := c.mainOffer
			c.mainOffer = nil
			err = s.sayMainOffer(ctx, c, m)
		}
	}()
	m, matched := lang.MatchIntent(text, c.lang.Match())
	if matched {
		switch m.Intent {
		case lang.IntentCancel:
			cmd = "cancel"
		case lang.IntentYes:
			cmd = "yes"
		case lang.IntentNo:
			cmd = "no"
		}
	}
	if cmd == "cancel" || cmd == "stop" {
		if c.state == stateIdle {
			return c.say(ctx, s, c.t("wa.nothing_to_cancel"))
		}
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.cancelled"))
	}
	// A save offered after an action: words that answer none of it let it go.
	if c.data.Save != nil && c.data.Save.Offer && c.state != stateIdle {
		switch {
		case c.in.Reply == offerSave:
			cmd = "yes"
		case c.in.Reply == offerMine:
			cmd = "mine"
		case c.in.Reply != "":
			cmd = ""
		}
		if !saveOfferWord(cmd) {
			if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
				return err
			}
			c.state, c.data = stateIdle, chatData{}
		}
	}
	// A forwarded message with account details: the name checked and
	// "how much, and for what?".
	if done, err := s.waPayForward(ctx, c); done || err != nil {
		return err
	}
	// The menus: a row pressed, a number, a step's answer, help.
	if done, err := s.waMenuWords(ctx, c, text, cmd); done || err != nil {
		return err
	}
	if c.state == stateIdle && c.in.Reply == "" {
		// "what's @adeyemi's Opay number?"
		if done, err := s.waSavedQuestion(ctx, c, c.in.Text); done || err != nil {
			return err
		}
	}
	if c.data.SmartPick != nil && c.state != stateIdle {
		if done, err := s.waSmartPickReply(ctx, c, cmd); done || err != nil {
			return err
		}
	}
	if c.data.SavedPick != nil && c.state != stateIdle {
		if done, err := s.waSavedPickReply(ctx, c, cmd); done || err != nil {
			return err
		}
	}
	if c.state == stateConfirming {
		switch {
		case c.data.Save != nil:
			return s.waSaveReply(ctx, c, cmd)
		case c.data.NameBack != nil:
			return s.waNameBackReply(ctx, c, cmd)
		}
	}
	if c.state != stateIdle && (cmd == "yes" || cmd == "no") {
		// Something of a business's left waiting: let go.
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.yes_stale_none"))
	}
	if c.state != stateIdle {
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
	}
	// The person's saved things and Smartos.
	for _, h := range []func(context.Context, *chat, string) (bool, error){
		s.waSmartWords, s.waSavedName, s.waSaveWords, s.waSavedReminders,
		// Paying and buying, from the wallet.
		s.waPayCommand, s.waAirtimeCommand, s.waBuyBillCommand,
	} {
		if done, err := h(ctx, c, text); done || err != nil {
			return err
		}
	}
	if done, err := s.youMoneyWords(ctx, c, cmd); done || err != nil {
		return err
	}
	if youOrderWords.MatchString(cmd) {
		return c.say(ctx, s, c.t("you.chat.orders"))
	}
	if youIsBusiness(cmd, m, matched) {
		return c.say(ctx, s, c.t("you.chat.business"), whatsapp.Button{ID: youStartButton, Title: c.t("button.start_something")})
	}
	if matched && m.Intent == lang.IntentHelp {
		return s.sayMenu(ctx, c, chatMenuMsg{Line: c.t("menu.pick_topic")})
	}
	if matched && m.Intent == lang.IntentLanguage {
		return s.waLanguage(ctx, c, strings.TrimSpace(m.Arg))
	}
	c.unread = true
	// A topic its words point to ("how do I pay?"), as its menu.
	if t, ok := s.topicByWords(ctx, c, text); ok && len(s.actionsOf(ctx, c, t.ID)) > 0 {
		return s.sayMenu(ctx, c, chatMenuMsg{Topic: t.ID, Line: c.t("menu.about", "topic", word(c.lang.Tag, topicWordID(t), t.Name))})
	}
	if err := c.say(ctx, s, c.t("wa.not_understood")); err != nil {
		return err
	}
	return s.sayMenu(ctx, c, chatMenuMsg{Line: c.t("menu.say_another")})
}
