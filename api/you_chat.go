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
//   - "sign out everywhere", asked first, as in a linked chat.
//   - "Where is my order?" points at Orders on You; "help" and a topic's
//     words show the menus, of the actions You has.
//
// Nothing here acts in a business: waCommand hands a You chat to
// waYouCommand before reading anything.

// youStartButton is the Start something button's id.
const youStartButton = "you:start"

func (s *Server) youChatRoutes(r chi.Router) {
	// The chat needs no wallet: reached on a money space on hold or closed
	// too, its money answered with how the wallet stands.
	y := func(h http.HandlerFunc) http.HandlerFunc { return s.asYouHeld(true, true, h) }
	r.Get("/me/taskiem-chat", y(s.taskiemHistory))
	r.Post("/me/taskiem-chat", y(s.taskiemSay))
	// A voice note (voice notes only: You has no photo to take).
	r.Post("/me/taskiem-chat/files", y(s.taskiemSend))
	// Its recording played, or deleted sooner (chat_voice_note.go).
	r.Get("/me/taskiem-chat/{id}/recording", y(s.taskiemRecording))
	r.Delete("/me/taskiem-chat/{id}/recording", y(s.taskiemForgetRecording))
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
var youActions = []string{"pay.person", "pay.account", "smarto.list", "smarto.new", "smarto.open", "saved.add", "saved.ask", "saved.remind", "saved.reminders", "account.person"}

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
	if yes, _, stale := staleYes(c.in.Reply, c.data.Ask); yes {
		if stale || c.state == stateIdle {
			if c.state == stateIdle {
				return c.say(ctx, s, c.t("wa.yes_stale_none"))
			}
			return c.say(ctx, s, c.t("wa.yes_stale"))
		}
		c.in.Reply = "yes"
	}
	// A voice note: put in words as in a business's Taskiem chat (Settings
	// › Voice, on by default; whatsapp_voice.go), then read as typed by
	// You's own reading (waCommand → waYouCommand).
	if c.in.Media != nil {
		if c.data.Support != nil && c.state != stateIdle {
			return c.say(ctx, s, c.t("support.words_only"))
		}
		return s.waVoice(ctx, c)
	}
	return s.waYouCommand(ctx, c)
}

// youBusinessWords are a business's commands in English, said on You.
var youBusinessWords = regexp.MustCompile(`^(record (a )?sales?|sold|sell|stock|restock|invoices?|send (an? )?invoice|payroll|pay (the )?staff|staff|my team|team|invite|riders?|customers?|suppliers?|` +
	`cash (in|out)|expenses?|spent|how did (we|i) do|clock (in|out)|handover|hand over|my tasks|approvals?|open (my )?shop|close (my )?shop|my shop|storefront|` +
	`who owes( me)?|add \S+ .* as \S+|count|received|deliver order|order \S+ (ready|delivered)|new table|tables)\b`)

// youPayWords start a payment or a purchase in English, for a wallet on
// hold or closed (the word lists' own are read by the pay commands).
var youPayWords = regexp.MustCompile(`^(send|pay|transfer|buy|airtime|data|recharge|electricity|light|tv|dstv|gotv|startimes)\b`)

// youOrderWords ask where the person's own order is.
var youOrderWords = regexp.MustCompile(`\b(my orders?|where is my order|where's my order|track (my )?order|order status)\b`)

// youPinWords ask for the person's PIN, which is set in Settings and never
// typed in a chat.
var youPinWords = regexp.MustCompile(`^(please )?((set|change|reset|forgot|i forgot|remove) )?((my|a|the) )?pin( code)?$`)

// youMoneyWords answers "balance" and "my account number" on You, in any
// language the person writes (lang.MatchYou: the word lists' You words):
// the wallet's, or how to open it.
func (s *Server) youMoneyWords(ctx context.Context, c *chat, text string) (bool, error) {
	ask, ok := lang.MatchYou(text, c.lang.Match())
	if !ok {
		return false, nil
	}
	balance := ask == lang.YouBalance
	m, err := s.youWalletRow(ctx, c)
	if err != nil {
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

// youWalletRow is the wallet of the person whose You chat this is, nil
// before they open it.
func (s *Server) youWalletRow(ctx context.Context, c *chat) (m *receiveMoney, err error) {
	err = s.tenantTx(ctx, c.tenant.ID, func(tx pgx.Tx) error {
		m, err = loadReceiveMoney(ctx, tx, c.tenant.ID)
		return err
	})
	return m, err
}

// sayNoRail answers a payment or a purchase that nothing can carry: on You,
// before the person's wallet is open, how to open it; else words.
func (s *Server) sayNoRail(ctx context.Context, c *chat, words string) error {
	if c.p != nil && c.p.you {
		m, err := s.youWalletRow(ctx, c)
		if err != nil {
			return err
		}
		if m == nil {
			words = c.t("you.chat.no_wallet")
		}
	}
	return c.say(ctx, s, words)
}

// youBusinessIntents are the word lists' commands only a business has:
// on You, in any language, they are answered "That is for a business".
// The others are the person's own (help, the language, their orders, a
// question) or nothing of a business's (status).
var youBusinessIntents = []lang.Intent{lang.IntentApprovals, lang.IntentSwitch, lang.IntentRun, lang.IntentBuild, lang.IntentTables, lang.IntentAdd,
	lang.IntentFind, lang.IntentNewTable, lang.IntentPublish, lang.IntentMakePage, lang.IntentMyPage, lang.IntentOpenShop, lang.IntentCloseShop, lang.IntentQR,
	lang.IntentReady, lang.IntentDelivered, lang.IntentFronts, lang.IntentAddFront, lang.IntentFrontOn, lang.IntentFrontOff, lang.IntentInvoice,
	lang.IntentExpense, lang.IntentCashIn, lang.IntentCashOut, lang.IntentSold, lang.IntentReceived, lang.IntentCount, lang.IntentStock,
	lang.IntentTakeOff, lang.IntentChangeRow, lang.IntentDeleteRow, lang.IntentOwes, lang.IntentPaid, lang.IntentConnect, lang.IntentInvite,
	lang.IntentPlan, lang.IntentSignup}

// youIsBusiness says whether a message is a business's command: by its
// intent, in the person's language, or by a business's English words that
// no intent has (staff, riders, payroll).
func youIsBusiness(cmd string, m lang.Match, matched bool) bool {
	return matched && slices.Contains(youBusinessIntents, m.Intent) || youBusinessWords.MatchString(cmd)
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
		if s.PublicURL == "" {
			return c.say(ctx, s, c.t("you.chat.start_no_link"))
		}
		return c.say(ctx, s, c.t("you.chat.start", "link", strings.TrimRight(s.PublicURL, "/")+"/start-something"))
	}
	if done, err := s.waSupport(ctx, c); done || err != nil {
		return err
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
	// "how much, and for what?". Only a chat app marks a forward
	// (WhatsApp, Telegram, Slack); You's chat is on the web and in the app,
	// where nothing is forwarded, so this answers nothing there today. Kept
	// for when You's chat reaches a chat app.
	if done, err := s.waPayForward(ctx, c); done || err != nil {
		return err
	}
	// "sign out everywhere", as the notices of an account change say to send
	// (account.told.*): asked first, whoever read the words, then done.
	if u := c.data.Understand; u != nil && c.state == stateConfirming && slices.Contains(signOutWords, u.Command) && (cmd == "yes" || cmd == "no") {
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		if cmd == "no" {
			return c.say(ctx, s, c.t("wa.understood.left"))
		}
		c.understood = true
		return s.waSignOutEverywhere(ctx, c)
	}
	if slices.Contains(signOutWords, strings.TrimRight(cmd, " .!")) {
		c.understood, c.tapped = false, false
		return s.waSignOutEverywhere(ctx, c)
	}
	// The menus: a row pressed, a number, a step's answer, help.
	// "/smarto", and the same in plain words (saved_smarto_chat.go).
	if done, err := s.waSmarto(ctx, c, text); done || err != nil {
		return err
	}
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
		case c.data.SmartoGone != nil:
			return s.waSmartoGoneReply(ctx, c, cmd)
		}
	}
	// What a payment waits for (which bank, how much, whose account).
	if c.p.youHeld == "" && c.state != stateIdle {
		switch {
		case c.data.PayAsk != nil:
			return s.waPayAskReply(ctx, c, text, cmd)
		case c.data.PayWho != nil:
			return s.waPayWhoReply(ctx, c, text, cmd)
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
	// Paying an order or a share card from the wallet: before a saved
	// thing's name ("pay my share to @ada" is a friend, not a saved thing).
	if c.p.youHeld == "" {
		if done, err := s.youPaysChatWords(ctx, c, text); done || err != nil {
			return err
		}
	}
	// The model reads the message first, as in a business's chat
	// (chat_understand.go), with what You can do: a command in its own
	// shape is read by the commands below without it.
	if done, err := s.waUnderstandFirst(ctx, c, text); done || err != nil {
		return err
	}
	// The person's saved things and Smartos.
	handlers := []func(context.Context, *chat, string) (bool, error){
		s.waSmartWords, s.waSavedName, s.waSaveWords, s.waSavedReminders,
	}
	if c.p.youHeld == "" {
		// Paying and buying, from the wallet.
		handlers = append(handlers, s.waPayCommand, s.waPayPastedAccount, s.waAirtimeCommand, s.waBuyBillCommand)
	}
	for _, h := range handlers {
		if done, err := h(ctx, c, text); done || err != nil {
			return err
		}
	}
	if c.p.youHeld != "" {
		// On hold or closed: money asked for is answered with how the
		// wallet stands; nothing is paid or bought.
		_, _, pays := lang.MatchYouPay(text, c.lang.Match())
		if _, asked := lang.MatchYou(text, c.lang.Match()); asked || pays || youPayWords.MatchString(cmd) {
			if c.p.youHeld == "closed" {
				return c.say(ctx, s, c.t("you.chat.closed"))
			}
			return c.say(ctx, s, c.t("you.chat.on_hold"))
		}
	} else if done, err := s.youMoneyWords(ctx, c, text); done || err != nil {
		return err
	}
	if youPinWords.MatchString(cmd) {
		return c.say(ctx, s, c.t("you.chat.pin"))
	}
	if youOrderWords.MatchString(cmd) || matched && m.Intent == lang.IntentOrders {
		return c.say(ctx, s, c.t("you.chat.orders"))
	}
	if youIsBusiness(cmd, m, matched) {
		return c.say(ctx, s, c.t("you.chat.business"), whatsapp.Button{ID: youStartButton, Title: c.t("button.start_something")})
	}
	if matched && m.Intent == lang.IntentHelp {
		return s.sayMenu(ctx, c, chatMenuMsg{Line: c.t("menu.pick_topic")})
	}
	if matched && m.Intent == lang.IntentPerson {
		return s.supportAsk(ctx, c)
	}
	if matched && m.Intent == lang.IntentLanguage {
		return s.waLanguage(ctx, c, strings.TrimSpace(m.Arg))
	}
	c.unread = true
	// The model's own words for what it could not help with (a business's
	// work asked here), with the topics, as in a business's chat.
	if c.modelCannot != "" && c.state == stateIdle {
		if err := c.say(ctx, s, whatsapp.SafeText(c.modelCannot)); err != nil {
			return err
		}
		return s.sayMenu(ctx, c, chatMenuMsg{Line: c.t("menu.here_help")})
	}
	// A topic its words point to ("how do I pay?"), as its menu.
	if t, ok := s.topicByWords(ctx, c, text); ok && len(s.actionsOf(ctx, c, t.ID)) > 0 {
		return s.sayMenu(ctx, c, chatMenuMsg{Topic: t.ID, Line: c.t("menu.about", "topic", word(c.lang.Tag, topicWordID(t), t.Name))})
	}
	if err := c.say(ctx, s, c.t("wa.not_understood"), supportButton(c)); err != nil {
		return err
	}
	return s.sayMenu(ctx, c, chatMenuMsg{Line: c.t("menu.say_another")})
}
