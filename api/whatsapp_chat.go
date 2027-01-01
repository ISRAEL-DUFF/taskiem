package api

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/ai/understand"
	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/channelwatch"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/reach"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/wdcheck"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// The platform number's conversation (spec 11.1–11.3, 11.5). Meta posts
// every inbound message to /channels/whatsapp on the edge, signed with the
// app secret. Each message is handled once (by its id), from a number
// bound to a person, in the tenant the number currently speaks to, with
// that person's roles there: the same permissions, policies, plan limits
// and audit as the web app.

// Chat session states (chat_sessions.state).
const (
	stateIdle       = "idle"
	stateCollecting = "collecting_input"
	stateConfirming = "awaiting_confirmation"
	stateStepUp     = "awaiting_approval_stepup"
)

const (
	waPendingTTL = 30 * time.Minute // a command being confirmed or filled in
	waHandoffTTL = 10 * time.Minute // a step-up link
)

// WhatsAppHooks receives Meta's webhooks: GET for the subscription
// handshake, POST for messages. "/" is Taskiem's app: the shared number
// and own numbers connected through it; "/n/{pnid}" is an own number on
// the tenant's own Meta app, verified with that app's secret; "/flows" and
// "/flows/{pnid}" are the WhatsApp Flows data endpoint (whatsapp_flows.go).
func (s *Server) WhatsAppHooks() http.Handler {
	r := chi.NewRouter()
	r.Get("/", s.waHandshake)
	r.Post("/", s.waReceive)
	r.Get("/n/{pnid}", s.waHandshake)
	r.Post("/n/{pnid}", s.waReceive)
	r.Post("/flows", s.waFlowsEndpoint)
	r.Post("/flows/{pnid}", s.waFlowsEndpoint)
	r.Post("/embedded-signup", s.waEmbeddedSignup)
	return r
}

// waHookPlatform is the number a webhook path is for: the shared number's
// app for "/", an own number on its own app for "/n/{pnid}"; nil if none.
func (s *Server) waHookPlatform(r *http.Request) *whatsapp.Platform {
	if s.WhatsApp == nil {
		return nil
	}
	pnid := chi.URLParam(r, "pnid")
	if pnid == "" {
		return s.WhatsApp
	}
	wa, err := s.WhatsApp.ForPhoneNumberID(r.Context(), pnid)
	if err != nil {
		s.Logger.Error("whatsapp: routing a webhook", "err", err)
		return nil
	}
	if wa == nil || !wa.OwnApp {
		return nil
	}
	return wa
}

func (s *Server) waHandshake(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	wa := s.waHookPlatform(r)
	if wa == nil || q.Get("hub.mode") != "subscribe" || wa.Config.VerifyToken == "" ||
		subtle.ConstantTimeCompare([]byte(q.Get("hub.verify_token")), []byte(wa.Config.VerifyToken)) != 1 {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	// Meta's challenge is a number; nothing else is echoed.
	challenge := q.Get("hub.challenge")
	if !challengeRe.MatchString(challenge) {
		writeErr(w, http.StatusBadRequest, "bad challenge")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.WriteString(w, challenge) //nolint:gosec // digits only, as text/plain
}

var challengeRe = regexp.MustCompile(`^[0-9A-Za-z_-]{1,128}$`)

func (s *Server) waReceive(w http.ResponseWriter, r *http.Request) {
	hook := s.waHookPlatform(r)
	if hook == nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		writeErr(w, http.StatusRequestEntityTooLarge, "too large")
		return
	}
	if !whatsapp.VerifySignature(hook.Config.AppSecret, body, r.Header.Get("X-Hub-Signature-256")) {
		writeErr(w, http.StatusUnauthorized, "bad signature")
		return
	}
	msgs, err := whatsapp.Parse(body)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "bad payload")
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 30*time.Second)
	defer cancel()
	// Template statuses (message_template_status_update) name the
	// WhatsApp Business Account, not a number: recorded in that account's
	// registry, the platform's or an own number's (docs/whatsapp.md#templates).
	if updates, err := whatsapp.ParseTemplateStatuses(body); err == nil {
		for _, u := range updates {
			if err := hook.ApplyTemplateStatus(ctx, u); err != nil {
				s.Logger.Error("whatsapp: recording a template status", "template", u.Name, "err", err)
			}
		}
	}
	// What became of replies to customers (delivered, read, failed),
	// for the numbers this app speaks for (customer_chat.go).
	if sts, err := whatsapp.ParseStatuses(body); err == nil && len(sts) > 0 {
		s.customerStatuses(ctx, hook, sts)
		s.followupStatuses(ctx, hook, sts)
		s.waChannel(ctx, hook, sts)
	}
	if !hook.Own() && len(msgs) > 0 {
		s.Channels.Came(ctx, channelwatch.WhatsApp)
	}
	for _, m := range msgs {
		if m.ID == "" {
			continue
		}
		// Messages are routed by the number they were sent to. A delivery
		// signed with one app's secret speaks only for that app's numbers:
		// Taskiem's app for the shared number and own numbers connected
		// through it; an own app for its own number.
		wa := hook
		if m.PhoneNumberID != hook.Config.PhoneNumberID {
			if hook.Own() {
				continue
			}
			if wa, err = s.WhatsApp.ForPhoneNumberID(ctx, m.PhoneNumberID); err != nil {
				s.Logger.Error("whatsapp: routing a message", "err", err)
				writeErr(w, http.StatusServiceUnavailable, "try again")
				return
			}
			if wa == nil || wa.OwnApp {
				continue // another number on the same app, or one that must come signed by its own app
			}
		}
		// At most once: a message is claimed before it is acted on, so a
		// retried delivery never repeats a command.
		fresh, err := wa.ClaimInbound(ctx, m.ID)
		if err != nil {
			s.Logger.Error("whatsapp: claiming a message", "err", err)
			writeErr(w, http.StatusServiceUnavailable, "try again")
			return
		}
		if !fresh {
			continue
		}
		if err := s.waHandle(ctx, wa, m); err != nil {
			s.Logger.Error("whatsapp: handling a message", "err", err)
		}
	}
	w.WriteHeader(http.StatusOK)
}

// waChannel tells from what became of the shared number's messages whether
// WhatsApp takes them: it says only here that an account is locked or not
// paid for, having accepted each at first.
func (s *Server) waChannel(ctx context.Context, hook *whatsapp.Platform, sts []whatsapp.StatusUpdate) {
	for _, st := range sts {
		switch {
		case hook.Own() || st.PhoneNumberID != hook.Config.PhoneNumberID:
		case st.Status != "failed":
			s.Channels.Sent(ctx, channelwatch.WhatsApp, nil)
		case st.Code != 0 && whatsapp.FaultCode(st.Code):
			s.Channels.Sent(ctx, channelwatch.WhatsApp, fmt.Errorf("whatsapp (code %d): %s", st.Code, st.Failure))
		}
	}
}

// chat is one inbound message being handled.
type chat struct {
	ch chatChannel // the channel it came in on; replies go out on it
	// wa is the WhatsApp number it was sent to, for what only WhatsApp has
	// (Flows, its media API, own numbers); nil on other channels.
	wa      *whatsapp.Platform
	addr    string // the sender: a WhatsApp number, or tg:<id> on Telegram
	in      whatsapp.Inbound
	p       *Principal // nil until resolved
	tenant  tenantRef
	tenants []tenantRef
	state   string
	data    chatData
	// lang is the language replies are in, and the commands understood.
	lang langChoice
	// note goes before the next reply (a voice note's transcript).
	note string
	// start is Telegram's "/start" with nothing after it, read as "help"
	// unless it resumes a business's updates (memberStopStart).
	start bool
	// areaState is which parts of Taskiem the business uses, read once for
	// a message (chatAreas).
	areaState areas.State
	// blocked is the draft waiting for a connection, while this message is
	// read (connect_links.go).
	blocked uuid.UUID
	// upload is a file sent on the web (a voice note or a photo), held in
	// memory while the message is read: fetchMedia answers it.
	upload []byte
	// heardID is the history's row of what the person sent, once kept
	// (recordHeard): a voice note's recording is kept on it
	// (chat_voice_note.go).
	heardID uuid.UUID
	// made is told of the record a confirmed action made (a sale), for a
	// voice command to know its record (voice_commands.go); nil elsewhere.
	made func(kind string, id uuid.UUID)
	// holdSend makes a confirmed action that would message someone make
	// its record only, the message held for a tap (a voice command, D12):
	// an invoice is made, not sent.
	holdSend bool
	// on is the day a sale, money spent or cash confirmed now was of, when
	// said to be another day's (a voice command's, voice_said.go); zero
	// for today.
	on time.Time
	// askWho is who a sale on credit was said to be to, when that is no
	// customer's own name: no one's, one only close to it, or more than
	// one's. A voice command asks who before it records the debt; newWho is
	// its answer Someone new: no one is looked for. whoLater: of several
	// the name fits, which is asked by the caller, from askWho, once the
	// sale is worked out.
	// creditTo: said to be on credit, with no one named.
	askWho           string
	creditTo         bool
	askNames         []string // the customers it is close to, best first
	newWho, whoLater bool
	// said is a voice command's words, not typed ones; tapped, that the
	// person tapped Yes to them. tapFirst is what to ask of a command that
	// acts with no question, not done until tapped; actedNow, that one was
	// done, tapped (chat_said.go).
	said, tapped, actedNow bool
	tapFirst               string
	// saidAt is when a voice command was said: a day or an hour in it is
	// told from then, however late it is tapped (chatNow). Zero for typed.
	saidAt time.Time
	// slip is the one in the Taskiem chat this message answers: what is done
	// shows on it, and only what it does not show is said
	// (chat_order_slip.go). payHow is how orders are paid, as said with
	// their answer: now, later, or one for each ("now,later").
	slip   uuid.UUID
	payHow string
	// shops are the businesses picked for the names this order's words
	// give, as the link of each (chat_order_shop.go).
	shops map[string]uuid.UUID
	// refused: what was confirmed could not be done, and the chat said why.
	refused bool
	// notSent: what was confirmed was to go to someone, and nothing went:
	// the chat said why. It can be sent again.
	notSent bool
	// guessed: nothing read what was said, and a topic its words point to
	// was shown instead (topicByWords).
	guessed bool
	// tables: said, and read by nothing (voice_ai.go), so it may be a
	// question over the business's tables.
	tables bool
	// plain is that its words are already the chat's own, made of what was
	// typed (chat_everyday.go): never read so again.
	plain bool
	// letGo is the list of found rows this message let go, so *change 2*
	// in another language, by its words or the model's routing, still
	// finds it (R6).
	letGo *chatFound
	// tools is the business's chat tools switch (chat_tools.go), and
	// toTaskiem that this message called Taskiem with "@Taskiem".
	tools, toTaskiem bool
	// savedChoice is which of two saved things of one name the person
	// picked, "mine" or "business", while the command waiting for it is
	// read again (saved_pick.go).
	savedChoice string
	// smartChoice is the part of a Smarto the person picked, while the
	// command waiting for it is read again; mainOffer the part to offer as
	// its kind's main one once the command is done (saved_smart_chat.go).
	smartChoice uuid.UUID
	mainOffer   *smartMainOffer
	// smartAll: "all of them" was answered to a share's which part.
	smartAll bool
	// riderPhone is which of a Smarto's phones the rider calls ("MTN
	// ••4567"), said when it has several and the place none of its own.
	riderPhone string
	// smartPrefer is the part a request points to among those that fit
	// (an MTN recharge: the MTN number; airtime_chat.go).
	smartPrefer func(smartPart) bool
	// understood is that this message is a command the model gave
	// (chat_understand.go): read once, never put to the model again.
	understood bool
	// modelTried: the model was given this message before the commands
	// read it (waUnderstandFirst), and is not asked again; modelCannot is
	// what it said when it could not help, said if nothing else does.
	modelTried  bool
	modelCannot string
	// waitingWas is what was waiting when this message let it go (a long
	// message under a card's question), for the model to be told.
	waitingWas string
	// typedSeen: the message was looked at as a typed command (chat_typed.go),
	// once, whatever reads it again; unread: nothing read it as a command.
	typedSeen, unread bool
	// uses are the person's uses of the menus' actions, read once for a
	// message (chat_menus.go).
	uses map[string]int
	// engine is the understanding engine's reading of a message no command
	// recognised (chat_engine.go), for the model's answer to stand beside.
	engine *engineReading
	// engineText is the words engine was read from (waUnderstandFirst),
	// so it is read again only for other words.
	engineText string
	// ownApp: a voice command said (or sorted) on a business's own
	// WhatsApp app, read in its own conversation: its rights are capped
	// as they are on that number (capOwnAppPrincipal).
	ownApp bool
}

// t is a message in the conversation's language.
func (c *chat) t(id string, kv ...string) string { return tr(c.lang.Tag, id, kv...) }

// chatData is a session's tenant-scoped state.
type chatData struct {
	RemindAll   *chatRemindAll `json:"remind_all,omitempty"`
	Workflow    uuid.UUID      `json:"workflow,omitempty"`
	Name        string         `json:"name,omitempty"`
	Version     int            `json:"version,omitempty"`
	Environment string         `json:"environment,omitempty"`
	Index       int            `json:"index,omitempty"`
	Inputs      map[string]any `json:"inputs,omitempty"` // personal fields sealed
	Nonce       string         `json:"nonce,omitempty"`  // the start's idempotency key
	// LeftOut are the workflow's inputs chat did not ask: it runs without them.
	LeftOut []string `json:"left_out,omitempty"`
	// Tool is the command of the tool being called (tools_chat.go): the
	// run is the tool's, at its care.
	Tool string `json:"tool,omitempty"`
	// Button is the button pressed to open the tool (tools_buttons.go): a
	// once button is spent by the run it starts.
	Button uuid.UUID `json:"button,omitempty"`
	// Ask names what is waiting for an answer, new each time the session
	// is saved: a Yes button carries it (yesButton), so a Yes shown under
	// an earlier summary confirms nothing.
	Ask      string    `json:"ask,omitempty"`
	Run      uuid.UUID `json:"run,omitempty"`
	Step     string    `json:"step,omitempty"`
	Decision string    `json:"decision,omitempty"`
	// Flow is the hex SHA-256 of the flow token of the inputs Flow sent,
	// while the inputs are collected by a WhatsApp form.
	Flow string `json:"flow,omitempty"`
	// Build is an AI build being shown, completed or confirmed
	// (whatsapp_build.go).
	Build *waBuild `json:"build,omitempty"`
	// A data table row being added (whatsapp_tables.go): the table, its
	// title in Name, the values so far (personal columns sealed) and, while
	// several tables match, the ones offered for a numbered pick.
	Table uuid.UUID      `json:"table,omitempty"`
	Row   map[string]any `json:"row,omitempty"`
	Pick  []uuid.UUID    `json:"pick,omitempty"`
	// Booking is a booking change being confirmed (whatsapp_bookings.go).
	Booking *chatBooking `json:"booking,omitempty"`
	// Save is a saved thing said in words, waiting for Save (saved_words.go).
	Save *chatSave `json:"save,omitempty"`
	// PayWho is a payment to a name no saved account has, waiting for who
	// they are (payments_who.go).
	PayWho *chatPayWho `json:"pay_who,omitempty"`
	// PayAsk is a payment or a purchase waiting for the one thing it
	// needs (pay_ask.go).
	PayAsk *payAsk `json:"pay_ask,omitempty"`
	// Support is a message for a person at Taskiem (chat_support.go).
	Support *chatSupport `json:"support,omitempty"`
	// Void is an invoice to void, waiting for Yes (invoice_words.go).
	Void *chatVoid `json:"void,omitempty"`
	// NameBack is a Smarto left with one part, waiting for whether the
	// part takes its name (saved_smart_chat.go).
	NameBack *chatNameBack `json:"name_back,omitempty"`
	// SmartoGone is a Smarto to remove, waiting for Yes
	// (saved_smarto_chat.go).
	SmartoGone *chatSmartoGone `json:"smarto_gone,omitempty"`
	// SmartPick is a command waiting for which part of a Smarto
	// (saved_smart_chat.go).
	SmartPick *chatSmartPick `json:"smart_pick,omitempty"`
	// StopAuto is an automation asked about being stopped, by its name,
	// waiting for Yes (chat_office_do.go).
	StopAuto string `json:"stop_auto,omitempty"`
	// Share is a saved thing to share, waiting for Share (saved_chat_share.go).
	Share *chatShare `json:"share,omitempty"`
	// Shop is the storefront being set up, or a change to it being
	// confirmed (whatsapp_storefront.go).
	Shop *chatShop `json:"shop,omitempty"`
	// Invoice is an invoice being made (whatsapp_invoices.go).
	Invoice *chatInvoice `json:"invoice,omitempty"`
	// Money is cash or an expense being recorded (whatsapp_money.go).
	Money *chatMoney `json:"money,omitempty"`
	// Invite is an invitation the owner is confirming (chat_invites.go).
	Invite *chatInvite `json:"invite,omitempty"`
	// Task is a task said in chat, waiting for the giver's yes
	// (staff_tasks.go).
	Task *chatTask `json:"task,omitempty"`
	// Message is words to a customer, waiting for Send (chat_office_do.go).
	Message *chatMessage `json:"message,omitempty"`
	// Link is a link to another business being asked for (chat_links.go).
	Link *chatLink `json:"link,omitempty"`
	// TableMake is a data table being made, or a column added
	// (chat_tables_make.go).
	TableMake *chatTableMake `json:"table_make,omitempty"`
	// Found is the rows a find showed, and a change or removal being
	// prepared on one of them (chat_tables_rows.go).
	Found *chatFound `json:"found,omitempty"`
	// File is a file sent in chat being brought into a table
	// (chat_tables_files.go).
	File *chatFile `json:"file,omitempty"`
	// Debt is a notebook debt or a customer's payment being recorded
	// (chat_debtors.go).
	Debt *chatDebt `json:"debt,omitempty"`
	// School is a school word waiting: a pick among students, how a fees
	// payment was made, or a reminder or payment read back
	// (chat_school_words.go).
	School *chatSchool `json:"school,omitempty"`
	// Direct is when a lone "..." was sent: the next message goes to the
	// linked businesses it mentions (chat_direct.go).
	Direct *time.Time `json:"direct,omitempty"`
	// SendTo is a message naming linked businesses, waiting for whether it
	// is for them (chat_tools.go).
	SendTo *chatSendTo `json:"send_to,omitempty"`
	// SavedPick is a command waiting for which of two saved things of one
	// name (saved_pick.go).
	SavedPick *chatSavedPick `json:"saved_pick,omitempty"`
	// ShopPick is an order waiting for which of several businesses on
	// Taskiem of one name (chat_order_shop.go).
	ShopPick *chatShopPick `json:"shop_pick,omitempty"`
	// SupplierPick is things to deliver to a saved place, waiting for which
	// supplier (deliver_words.go).
	SupplierPick *chatSupplierPick `json:"supplier_pick,omitempty"`
	// ToolPick is two of the business's tools that fit a message, waiting
	// for a number (tools_read.go).
	ToolPick *chatToolPick `json:"tool_pick,omitempty"`
	// Understand is the model's help waiting on the person: a command to
	// confirm, or a question it asked (chat_understand.go).
	Understand *chatUnderstand `json:"understand,omitempty"`
	// Menu is a numbered menu waiting for a number, and Steps an action
	// asking for its values (chat_menus.go).
	Menu  *chatMenuState `json:"menu,omitempty"`
	Steps *chatSteps     `json:"steps,omitempty"`
	// Payroll is a change to the team or this month's payroll said in
	// words, waiting for yes or its reason (payroll_chat_words.go).
	Payroll *chatPayroll `json:"payroll,omitempty"`
}

// WhatsAppPublic, when set, answers a message to the shared number from a
// number bound to no one. It reports whether it handled the message.
// Tenants' own numbers have their customer menus built in
// (whatsapp_public.go).
type WhatsAppPublic func(ctx context.Context, number string, in whatsapp.Inbound) (bool, error)

var sixDigits = regexp.MustCompile(`^\s*(\d{6})\s*$`)

func (s *Server) waHandle(ctx context.Context, wa *whatsapp.Platform, in whatsapp.Inbound) error {
	number, err := whatsapp.FromWaID(in.From)
	if err != nil {
		return nil //nolint:nilerr // a sender id that is not a phone number: nothing to answer
	}
	if err := wa.Touch(ctx, number, true, false, nil); err != nil {
		return err
	}
	// Per number (spec 11.5): a compromised phone cannot flood.
	if !s.limiter("wa:"+number, 3*time.Second, 20).Allow() {
		if s.limiter("wa-warn:"+number, time.Minute, 1).Allow() {
			return s.waSay(ctx, wa, number, "", tr(s.chooseLang(ctx, wa.Tenant, number, "").Tag, "wa.too_fast"))
		}
		return nil
	}
	// Updates from a business for someone outside it (reach.go): the
	// message its link filled in, with the code.
	if m := reachCodeRe.FindStringSubmatch(in.Text); m != nil && in.Type == "text" {
		return s.reachStart(ctx, wa, reach.WhatsApp, number, m[1])
	}
	// A follow-up's Stop, on the business's own number (forms that sell
	// L4, forms_followup_wa.go).
	if in.Reply == whatsapp.FollowupStopPayload {
		_, _, err := s.followupStop(ctx, wa, number, in)
		return err
	}
	// An invoice's buttons, which its customer may use (invoice_chat.go).
	if in.Reply != "" {
		if done, err := s.invoicePress(ctx, wa, reach.WhatsApp, number, in.Reply); done || err != nil {
			return err
		}
		// A rider's buttons (dispatch.go).
		if done, err := s.riderPress(ctx, wa, reach.WhatsApp, number, in.Reply); done || err != nil {
			return err
		}
		// A rider's answer to a question asked of a voice note (VF8).
		if done, err := s.riderWordsPress(ctx, wa, reach.WhatsApp, number, in.Reply); done || err != nil {
			return err
		}
		// A supplier's Confirm and Change (whatsapp_purchases.go).
		if done, err := s.supplierPress(ctx, wa, reach.WhatsApp, number, in.Reply); done || err != nil {
			return err
		}
	}
	user, err := s.WhatsApp.UserOf(ctx, number)
	if err != nil {
		return err
	}
	// Someone else may hold this phone (ops_locks.go). On a business's own
	// number they may be its customer: converse asks there.
	if !wa.Own() {
		if locked, err := s.lockedChat(ctx, wa, number, user); locked || err != nil {
			return err
		}
	}
	// An owner agreeing to a field agent, or ending their sessions (agents.go).
	if done, err := s.waAgentMessage(ctx, wa, number, in); done || err != nil {
		return err
	}
	if user == uuid.Nil {
		return s.waUnbound(ctx, wa, number, in, false)
	}
	// A business's own number: someone with a Taskiem account who is not
	// on its team is there what anyone else is, a customer (or a rider, a
	// supplier), with no roles; nothing of their own businesses is reached
	// from that number.
	if wa.Own() {
		tenants, err := s.tenantsOf(ctx, user)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(tenants, func(t tenantRef) bool { return t.ID == wa.Tenant }) {
			return s.waUnbound(ctx, wa, number, in, true)
		}
	}
	return s.converse(ctx, &chat{ch: wa, wa: wa, addr: number, in: in}, user)
}

// converse handles a message from a bound person on any channel: picks
// the tenant it speaks to, then the language, then what the message is
// (a decision, a form, a voice note, a command or a request in words).
func (s *Server) converse(ctx context.Context, c *chat, user uuid.UUID) error {
	var err error
	ch, number, in := c.ch, c.addr, c.in
	if locked, err := s.lockedChat(ctx, ch, number, user); locked || err != nil {
		return err
	}
	c.lang = s.chooseLang(ctx, ch.OwnTenant(), number, "")
	if c.tenants, err = s.tenantsOf(ctx, user); err != nil {
		return err
	}
	// A Slack DM reaches only the businesses that linked the person in
	// that workspace (slack_chat.go).
	if l, ok := ch.(interface{ linkedTenants() []uuid.UUID }); ok {
		linked := l.linkedTenants()
		c.tenants = slices.DeleteFunc(c.tenants, func(t tenantRef) bool { return !slices.Contains(linked, t.ID) })
	}
	// STOP and START to the businesses whose updates the person takes
	// (reach.go): theirs to say whatever else is going on, before
	// anything of their own businesses.
	if done, err := s.memberStopStart(ctx, c, user); done || err != nil {
		return err
	}
	// A dormant binding acts on nothing until it is proven again
	// (chat_dormant.go).
	if dormant, err := s.bindingGate(ctx, c, user); dormant || err != nil {
		return err
	}
	text := ""
	if in.Type == "text" {
		text = in.Text
	}
	// STOP AGENT, in Taskiem's own chat too (agents.go).
	if ch.Name() == "web" && strings.EqualFold(strings.TrimSpace(text), "stop agent") {
		return s.agentStop(ctx, ch, number, c.lang.Tag, user, "web")
	}
	// A key typed into the chat is never acted on or kept: the form is the
	// way (connect_links.go).
	if done, err := s.keyGuard(ctx, c, text); done || err != nil {
		return err
	}
	// An invitation's Join or No, and an owner's answer to a request to
	// join (chat_invites.go).
	// A tenant's own Meta app signs its deliveries with a secret the tenant
	// chose, so the sender it names is only as sure as that secret (F2):
	// nothing said there brings anyone in, makes a business, or changes
	// who holds which rights.
	ownApp := c.wa != nil && c.wa.OwnApp || c.ownApp
	if !ownApp && (strings.HasPrefix(in.Reply, invPrefix) || normalizeCommand(text) == "join") {
		if done, err := s.chatInviteMessage(ctx, &inviteChat{ch: ch, addr: number, user: user, lang: c.lang.Tag}, text, in.Reply); done || err != nil {
			return err
		}
	}
	// Another business, or one when none is left (chat_signup.go).
	// Only words and its own buttons: an approval tapped or a form sent
	// meanwhile goes where it always went.
	if !ownApp && ch.Name() != "web" && in.Flow == "" && in.Media == nil && in.Image == nil && in.Document == nil && (in.Reply == "" || strings.HasPrefix(in.Reply, "su:")) {
		sc := &signupChat{ch: ch, addr: number, user: user, lang: c.lang.Tag}
		if dm, ok := ch.(*slackDMChannel); ok {
			// Another business from Slack has the workspace's Slack too.
			team, slackUser, _ := parseSlackAddr(number)
			sc.slack = &slackSignup{team: team, user: slackUser, linked: dm.linked}
		}
		if done, err := s.chatSignupMessage(ctx, sc, text, in.Reply); done || err != nil {
			return err
		}
	}
	if wa := c.wa; wa != nil && wa.Own() {
		// A tenant's own number speaks for that tenant only.
		// Only its team gets this far (waHandle): anyone else is a
		// customer there.
		i := slices.IndexFunc(c.tenants, func(t tenantRef) bool { return t.ID == wa.Tenant })
		if i < 0 {
			return s.waSay(ctx, wa, number, "", c.t("wa.not_member"))
		}
		c.tenant, c.tenants = c.tenants[i], c.tenants[i:i+1]
	} else {
		if len(c.tenants) == 0 {
			if asksPerson(text, c.lang.Match()) || strings.HasPrefix(in.Reply, supportPrefix) {
				return s.waSay(ctx, ch, number, "", s.supportAway(c.lang.Tag))
			}
			if s.signupOn(ch) {
				return s.waSay(ctx, ch, number, "", c.t("signup.no_org"), whatsapp.Button{ID: "su:start", Title: c.t("signup.button_start")},
					whatsapp.Button{ID: "su:no", Title: c.t("signup.button_no")})
			}
			return s.waSay(ctx, ch, number, "", c.t("wa.no_org"))
		}
		contact, err := ch.Contact(ctx, number)
		if err != nil {
			return err
		}
		c.tenant = c.tenants[0]
		if contact.Tenant != nil {
			if i := slices.IndexFunc(c.tenants, func(t tenantRef) bool { return t.ID == *contact.Tenant }); i >= 0 {
				c.tenant = c.tenants[i]
			}
		}
		if contact.Tenant == nil || *contact.Tenant != c.tenant.ID {
			if err := ch.Touch(ctx, number, false, true, &c.tenant.ID); err != nil {
				return err
			}
		}
	}
	if c.p, err = s.principalOf(ctx, c.tenant.ID, user); err != nil {
		if asksPerson(text, c.lang.Match()) || strings.HasPrefix(in.Reply, supportPrefix) {
			return s.waSay(ctx, ch, number, "", s.supportAway(c.lang.Tag))
		}
		return s.waSay(ctx, ch, number, "", c.t("wa.cannot_act", "org", c.tenant.Name))
	}
	if ownApp {
		capOwnAppPrincipal(c.p)
	}
	// From here the conversation is with this business: what is said is
	// kept in its history (chat_history.go), and so are the replies.
	ctx = withChatTenant(ctx, c.tenant.ID)
	s.recordHeard(ctx, c)
	// The language of this tenant's conversation: chosen, detected from
	// what is written, or the tenant's default (languages.go).
	c.lang = s.chooseLang(ctx, c.tenant.ID, number, text)
	if c.lang.Detected {
		c.note = c.t("lang.detected", "language", langName(c.lang.Tag))
	}
	// The terms, asked once of an account from before them; agreed to by
	// the button or "I agree" (chat_dormant.go).
	if done, err := s.termsInChat(ctx, c, text); done || err != nil {
		return err
	}
	// A tapped approval button carries a signed decision token.
	if strings.HasPrefix(in.Reply, "tk1.") {
		return s.waDecide(ctx, c, in.Reply)
	}
	// So does a payment's Yes, match or No (whatsapp_matching.go), and
	// its Not for an invoice and the reasons (chat_money_in.go).
	if strings.HasPrefix(in.Reply, matchButtonPrefix) {
		return s.matchPress(ctx, c, in.Reply)
	}
	if strings.HasPrefix(in.Reply, explainButtonPrefix) {
		return s.explainPress(ctx, c, in.Reply)
	}
	// Taskiem's voice questions (voice_chat.go): a tapped answer, or a
	// reply to the question in words or a voice note.
	if strings.HasPrefix(in.Reply, voiceButtonPrefix) {
		return s.waVoicePress(ctx, c, in.Reply)
	}
	if done, err := s.waVoiceQuoted(ctx, c); done || err != nil {
		return err
	}
	if err := s.loadSession(ctx, c); err != nil {
		return err
	}
	// The next words after one of voice's questions are its answer.
	if done, err := s.waVoiceNext(ctx, c); done || err != nil {
		return err
	}
	// A tapped Yes names the summary it was shown under: one from under
	// an earlier summary confirms nothing, whatever is waiting now.
	if c.byVoice() && (in.Reply == yesPayNow || in.Reply == yesPayLater) {
		c.payHow = strings.TrimPrefix(in.Reply, yesPrefix)
		in.Reply, c.in.Reply = "yes", "yes"
	} else if yes, how, stale := staleYes(in.Reply, c.data.Ask); yes {
		if stale || c.state == stateIdle {
			if c.state == stateIdle {
				return c.say(ctx, s, c.t("wa.yes_stale_none"))
			}
			return c.say(ctx, s, c.t("wa.yes_stale"))
		}
		c.payHow = how
		in.Reply, c.in.Reply = "yes", "yes"
	}
	// Chat tools: the switch, and "@Taskiem" taken off (chat_tools.go).
	if err := s.chatToolsRead(ctx, c); err != nil {
		return err
	}
	// A template a new business was offered (chat_signup.go).
	if id, ok := strings.CutPrefix(in.Reply, signupTplPrefix); ok {
		return s.chatTemplateBuild(ctx, c, id)
	}
	// Anything but words ends a lone "..."'s wait (chat_direct.go), so a
	// voice note or a form is taken as it would be. A photo or a file
	// captioned "... @business", or sent with "@business" while the wait
	// lasts, goes straight to the business.
	waiting := c.data.Direct != nil && time.Since(*c.data.Direct) <= directWait
	if c.data.Direct != nil && (in.Image != nil || in.Document != nil || in.Media != nil || in.Flow != "") {
		if err := s.endDirectWait(ctx, c); err != nil {
			return err
		}
	}
	// What happened is asked for in words (chat_support.go).
	if c.data.Support != nil && c.state != stateIdle && (in.Image != nil || in.Document != nil || in.Media != nil) {
		return c.say(ctx, s, c.t("support.words_only"))
	}
	if in.Image != nil || in.Document != nil {
		caption, marked := cutDirect(in.Text)
		if !marked && waiting {
			caption, marked = strings.TrimSpace(in.Text), true
		}
		if marked && strings.Contains(caption, "@") {
			return s.waDirectFile(ctx, c, caption)
		}
		// With chat tools, a caption naming linked businesses is for them.
		if !marked {
			if to, err := s.toolsFileTo(ctx, c, in.Text); err != nil || to {
				var unsaid errFileNotSaidTo
				if errors.As(err, &unsaid) {
					return c.say(ctx, s, c.t("chat.direct.file_ask", "name", whatsapp.SafeText(unsaid.name)))
				}
				if err != nil {
					return err
				}
				return s.waDirectFile(ctx, c, strings.TrimSpace(in.Text))
			}
		}
	}
	// A location or a photo for the tool input being asked
	// (tools_device_chat.go).
	if done, err := s.toolDeviceAnswer(ctx, c); done || err != nil {
		return err
	}
	// A run's question of one choice answered by its button or its words
	// (forms_starter.go): before a code asked for, so a choice's word is
	// never taken as a code.
	if done, err := s.formChoiceAnswer(ctx, c, in.Text); done || err != nil {
		return err
	}
	// A location or a photo answering a form step, a code asked for, or
	// "send" for one waiting on its require_source (forms_chat.go).
	if done, err := s.formChatAnswer(ctx, c); done || err != nil {
		return err
	}
	// A completed WhatsApp form carries its flow token.
	if in.Flow != "" {
		return s.waFlowCompleted(ctx, c)
	}
	// A location shared: today's clock-in carries it (staff_clock.go).
	if in.Location != "" {
		if done, err := s.clockPlace(ctx, c); done || err != nil {
			return err
		}
	}
	// A photo: a product to add, or the logo the set-up asked for
	// (whatsapp_storefront.go).
	if in.Image != nil {
		// The photo a task asked for, after DONE (staff_tasks.go).
		if done, err := s.taskPhoto(ctx, c); done || err != nil {
			return err
		}
		return s.waPhoto(ctx, c)
	}
	// A file: a list brought into a table (chat_tables_files.go).
	if in.Document != nil {
		return s.waDocument(ctx, c)
	}
	// A voice note is a voice command where the business has voice on
	// (voice_chat.go); else transcribed (a beta) and read as if typed.
	if in.Media != nil {
		if done, err := s.waVoiceCommand(ctx, c); done || err != nil {
			return err
		}
		return s.waVoice(ctx, c)
	}
	return s.waCommand(ctx, c)
}

// waUnbound answers a number bound to no one: the code it was sent, if it
// sends that back; a tenant's customer menu on its own number; or how to
// link it. guest is a number that is bound, writing to the own number of
// a business its person is not on the team of: a customer, a rider or a
// supplier there like any other number, never linked or signed up again.
func (s *Server) waUnbound(ctx context.Context, wa *whatsapp.Platform, number string, in whatsapp.Inbound, guest bool) error {
	text := ""
	if in.Type == "text" {
		text = in.Text
	}
	l := s.chooseLang(ctx, wa.Tenant, number, text).Tag
	if m := sixDigits.FindStringSubmatch(in.Text); m != nil && !guest {
		var user *uuid.UUID
		if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_wa_otp_user_for($1, $2)`, number, m[1]).Scan(&user); err != nil {
			return err
		}
		if user != nil {
			if _, err := s.waVerifyCode(ctx, *user, m[1], "whatsapp", ""); err != nil {
				return s.waSay(ctx, wa, number, "", tr(l, "wa.code_failed", "reason", err.Error()))
			}
			return s.waSay(ctx, wa, number, "", tr(l, "wa.linked"))
		}
	}
	// Someone who cannot sign in may be asking (chat_support.go).
	if !guest && !wa.Own() && asksPerson(text, s.chooseLang(ctx, wa.Tenant, number, text).Match()) {
		return s.waSay(ctx, wa, number, "", s.supportAway(l))
	}
	// A rider's photo or location at the door (dispatch.go).
	if done, err := s.riderMedia(ctx, &chat{ch: wa, wa: wa, addr: number, in: in}, reach.WhatsApp); done || err != nil {
		return err
	}
	// A rider's voice note: their step words (voice_riders.go).
	if done, err := s.riderVoiceNote(ctx, wa, wa, reach.WhatsApp, number, in); done || err != nil {
		return err
	}
	// "Stop" typed to an invitation declines it, as its button does
	// (chat_invites.go); the reach book's STOP would otherwise answer
	// first and leave it waiting. The latest business's updates stop too,
	// when there are any: STOP is never less than the opt-out.
	if !wa.Own() && !guest && normalizeCommand(text) == "stop" {
		declined, err := s.chatInviteMessage(ctx, &inviteChat{ch: wa, addr: number, lang: l}, text, "")
		if err != nil {
			return err
		}
		if declined {
			if !s.Reach.Ready() {
				return nil
			}
			name, err := s.Reach.Stop(ctx, reach.WhatsApp, number)
			if err != nil || name == "" {
				return err
			}
			return s.waSay(ctx, wa, number, "", tr(l, "reach.stopped", "business", name))
		}
	}
	// STOP on the business's own number stops its follow-ups of forms
	// left half-filled (forms that sell L4), whatever else it stops.
	_, followed, err := s.followupStop(ctx, wa, number, in)
	if err != nil {
		return err
	}
	// A customer's STOP or START on the business's own number
	// (customer_chat.go), before the reach book's.
	if done, err := s.customerStopStart(ctx, wa, number, text); done || err != nil {
		return err
	}
	if followed {
		// Followed up, and no thread of theirs: told so, never a thread.
		return s.followupStopped(ctx, wa, number)
	}
	// DELETE: the recording of their latest kept voice note goes
	// (voice_customers.go).
	if done, err := s.customerDeleteWord(ctx, wa, number, text); done || err != nil {
		return err
	}
	if done, err := s.reachStopStart(ctx, wa, reach.WhatsApp, number, text); done || err != nil {
		return err
	}
	// A rider's off, on or busy (whatsapp_riders.go), and their words for
	// a delivery (dispatch.go).
	if done, err := s.riderWord(ctx, wa, reach.WhatsApp, number, text); done || err != nil {
		return err
	}
	if done, err := s.riderJobsWord(ctx, wa, reach.WhatsApp, number, text); done || err != nil {
		return err
	}
	if done, err := s.riderWrongWord(ctx, wa, reach.WhatsApp, number, text); done || err != nil {
		return err
	}
	if done, err := s.riderDeliveryWord(ctx, wa, reach.WhatsApp, number, text); done || err != nil {
		return err
	}
	if done, err := s.supplierWord(ctx, wa, reach.WhatsApp, number, text); done || err != nil {
		return err
	}
	// An offer's Link button tapped from a number no one is bound to (a
	// business's own WhatsApp number): the link to open signed in.
	if code, ok := strings.CutPrefix(in.Reply, linkOfferPrefix); ok && links.ValidCode(code) {
		return s.waSay(ctx, wa, number, "", tr(l, "link.offer_open", "url", s.linkCodeURL(code)))
	}
	// A key typed into the chat is never acted on or kept (connect_links.go).
	if done, err := s.keyGuard(ctx, &chat{ch: wa, wa: wa, addr: number, lang: langChoice{Tag: l}}, text); done || err != nil {
		return err
	}
	// An invitation to this number (chat_invites.go), before sign-up.
	if !wa.Own() {
		if done, err := s.chatInviteMessage(ctx, &inviteChat{ch: wa, addr: number, lang: l}, text, in.Reply); done || err != nil {
			return err
		}
	}
	// Signing up from chat (chat_signup.go): a sign-up under way, a word
	// or button that starts one.
	sc := &signupChat{ch: wa, addr: number, lang: l}
	if !guest {
		if done, err := s.chatSignupMessage(ctx, sc, text, in.Reply); done || err != nil {
			return err
		}
	}
	if wa.Own() {
		// The customer menu answers a customer who asks for it (its word,
		// or a choice of it under way); anything else a customer writes
		// to the business's own number is their conversation with it.
		if s.waPublicAsked(ctx, wa, number, in) {
			if done, err := s.waPublic(ctx, wa, number, in); done || err != nil {
				return err
			}
		}
		// "my orders": the customer's own orders link (orders_link.go);
		// the words stay in their thread.
		if err := s.ordersLinkOwn(ctx, wa, number, in); err != nil {
			s.Logger.Warn("customer chat: the orders link", "err", err)
		}
		if done, err := s.customerInbound(ctx, wa, number, in); done || err != nil {
			return err
		}
	} else if s.WhatsAppPublic != nil {
		if done, err := s.WhatsAppPublic(ctx, number, in); done || err != nil {
			return err
		}
	}
	// "my orders" from someone businesses reach here (orders_link.go).
	if !wa.Own() {
		if done, err := s.ordersLinkReach(ctx, wa, reach.WhatsApp, number, text); done || err != nil {
			return err
		}
	}
	if done, err := s.reachAbout(ctx, wa, reach.WhatsApp, number); done || err != nil {
		return err
	}
	if !s.limiter("wa-unbound:"+number, 10*time.Minute, 2).Allow() {
		return nil
	}
	if guest {
		// A rider or supplier of the business whose words were none of
		// theirs: their account's businesses are not reached from here.
		return s.waSay(ctx, wa, number, "", tr(l, "wa.not_member"))
	}
	if s.signupOn(wa) {
		return s.signupOffer(ctx, sc, text)
	}
	where := "Account"
	if s.PublicURL != "" {
		where = s.PublicURL + "/account"
	}
	return s.waSay(ctx, wa, number, "", tr(l, "wa.unbound", "where", where))
}

// waSay replies inside the conversation window from wa, in the tenant's
// name (on the shared number).
func (s *Server) waSay(ctx context.Context, ch chatChannel, addr, tenant, text string, buttons ...whatsapp.Button) error {
	_, err := ch.Send(ctx, addr, whatsapp.Message{Text: ch.Prefix(tenant) + text, Buttons: buttons})
	return err
}

func (c *chat) say(ctx context.Context, s *Server, text string, buttons ...whatsapp.Button) error {
	if c.note != "" {
		text, c.note = c.note+"\n\n"+text, ""
	}
	// A Yes is for what is waiting as it is shown, and nothing later.
	if c.data.Ask != "" {
		for i, b := range buttons {
			// (A voice command is read again at each answer, its question new
			// each time: how an order is paid stays as it is.)
			switch {
			case b.ID == "yes":
				buttons = slices.Clone(buttons)
				buttons[i].ID = yesPrefix + c.data.Ask
			case (b.ID == yesPayNow || b.ID == yesPayLater) && !c.byVoice():
				buttons = slices.Clone(buttons)
				buttons[i].ID = yesPrefix + c.data.Ask + ":" + strings.TrimPrefix(b.ID, yesPrefix)
			}
		}
	}
	return s.waSay(ctx, c.ch, c.addr, c.tenant.Name, text, buttons...)
}

// yesPrefix starts a Yes button's id; what follows names the summary it
// was shown under (chatData.Ask, or a public session's).
const yesPrefix = "yes:"

// newAsk is a fresh name for what a session waits on.
func newAsk() string {
	b := make([]byte, 9)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// staleYes reads a tapped Yes: stale when it was shown under something
// other than what is waiting now. A typed yes, and a button from before
// buttons carried a name, are for what is waiting. how is what a Yes that
// says how orders are paid says (chat_order_send.go): now, later, or, from
// the Taskiem chat's slip, one for each ("now,later").
func staleYes(reply, ask string) (yes bool, how string, stale bool) {
	tok, ok := strings.CutPrefix(reply, yesPrefix)
	if !ok {
		return false, "", false
	}
	tok, how, _ = strings.Cut(tok, ":")
	return true, how, ask == "" || subtle.ConstantTimeCompare([]byte(tok), []byte(ask)) != 1
}

// loadSession reads the number's session in its current tenant; an
// expired one is idle.
func (s *Server) loadSession(ctx context.Context, c *chat) error {
	c.state = stateIdle
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		var raw []byte
		err := tx.QueryRow(ctx, `SELECT state, data FROM chat_sessions WHERE tenant_id = $1 AND number = $2 AND user_id = $3 AND expires_at > now()`,
			c.tenant.ID, c.addr, c.p.UserID).Scan(&c.state, &raw)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		return json.Unmarshal(raw, &c.data)
	})
}

// saveSession stores the session's state; idle removes it.
func (s *Server) saveSession(ctx context.Context, c *chat, state string, data chatData, ttl time.Duration) error {
	if state != stateIdle {
		data.Ask = newAsk()
	}
	c.state, c.data = state, data
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		if state == stateIdle {
			_, err := tx.Exec(ctx, `DELETE FROM chat_sessions WHERE tenant_id = $1 AND number = $2`, c.tenant.ID, c.addr)
			return err
		}
		raw, _ := json.Marshal(data)
		// Never past the conversation window: after it, only templates.
		ttl = min(ttl, whatsapp.Window)
		_, err := tx.Exec(ctx, `INSERT INTO chat_sessions (tenant_id, number, user_id, state, data, expires_at) VALUES ($1, $2, $3, $4, $5, now() + $6::interval)
			ON CONFLICT (tenant_id, number) DO UPDATE SET user_id = EXCLUDED.user_id, state = EXCLUDED.state, data = EXCLUDED.data,
			  expires_at = EXCLUDED.expires_at, updated_at = now()`, c.tenant.ID, c.addr, c.p.UserID, state, raw, ttl.String())
		return err
	})
}

// normalizeCommand lowercases a message and drops punctuation at its ends.
func normalizeCommand(s string) string {
	return strings.Trim(strings.ToLower(strings.Join(strings.Fields(s), " ")), " ?!.")
}

func (s *Server) waCommand(ctx context.Context, c *chat) (err error) {
	// A payment asked about, its question answered (pay_ask.go).
	if p, ok := payGoOf(ctx); ok {
		return s.payAskGo(ctx, c, p)
	}
	if done, err := s.payAnsStale(ctx, c); done || err != nil {
		return err
	}
	if c.p != nil && c.p.you {
		// The Taskiem chat on You reads only what You has (you_chat.go).
		return s.waYouCommand(ctx, c)
	}
	// Something for a person at Taskiem (chat_support.go).
	if done, err := s.waSupport(ctx, c); done || err != nil {
		return err
	}
	text := c.in.Text
	if c.in.Reply != "" {
		text = c.in.Reply
	}
	// Orders about to be sent, answered (chat_order_send.go).
	if done, err := s.waOrderAnswer(ctx, c, text); done || err != nil {
		return err
	}
	// The gate's and a sales person's role work one screen, in chat too.
	if done, err := s.waConfined(ctx, c, text); done || err != nil {
		return err
	}
	// "@Tunde deliver Rivers Foods' order by 3pm" is a task for Tunde,
	// whatever command its words would be without the name.
	if c.state == stateIdle && c.in.Reply == "" && strings.HasPrefix(strings.TrimSpace(text), "@") {
		if done, err := s.waTaskWords(ctx, c, text, normalizeCommand(text)); done || err != nil {
			return err
		}
	}
	// Said in people's own words ("I buy fuel 5k"): read as the command it
	// is (chat_everyday.go). When no command of theirs is one, the model is
	// given what they typed, not that.
	typed := text
	if w := s.saleInFigures(ctx, c, text); w != text {
		c.in.Text, text = w, w
	}
	if n, ok, err := s.namedTyped(ctx, c); err != nil {
		return err
	} else if ok && n.Cmd == "" && n.More && n.Values != nil {
		// Something is missing: the chat's own questions ask for it, what
		// was given taken, and the answer typed is read as theirs.
		return s.modelPicked(ctx, c, understand.Result{Kind: understand.Action, ID: n.Action, Values: n.Values})
	} else if ok && n.Cmd == "" {
		return s.namedSays(ctx, c, n)
	} else if ok {
		// An order, a rider or a booking by name (chat_named.go): its own
		// command, under which one it is.
		c.note = n.About
		if n.Values != nil {
			// Its command acts there and then: asked first.
			return s.modelPicked(ctx, c, understand.Result{Kind: understand.Action, ID: n.Action, Values: n.Values})
		}
		c.in.Text, text = n.Cmd, n.Cmd
		// Taskiem's own words for theirs, which named no one with "@": its
		// command ("Buy … from @Bayo"), never a message to the business.
		c.toTaskiem = c.toTaskiem || !strings.Contains(typed, "@")
	} else if say, ok := s.everydayTyped(ctx, c, false); ok {
		c.in.Text, text = say, say
	} else if evMakeBill.MatchString(strings.TrimSpace(text)) {
		// "create an invoice for 60k": who it is for is asked, not taken for
		// something to build.
		if say, ok := s.everydayTyped(ctx, c, true); ok && invoiceNoOne.MatchString(say) {
			c.in.Text, text = say, say
		}
	}
	cmd := normalizeCommand(text)
	// A part of a Smarto offered as its main one: its buttons.
	if done, err := s.waSmartMainReply(ctx, c, c.in.Reply); done || err != nil {
		return err
	}
	// An account paid offered to a saved person: its buttons.
	if done, err := s.waAddToReply(ctx, c, c.in.Reply); done || err != nil {
		return err
	}
	// A part chosen twice that is not the main one: offered as it, once
	// the command is done.
	defer func() {
		if err == nil && c.mainOffer != nil {
			m := c.mainOffer
			c.mainOffer = nil
			err = s.sayMainOffer(ctx, c, m)
		}
	}()
	// Said, not typed, and it would act there and then: a tap first.
	if s.saidWaits(ctx, c, strings.TrimSpace(text), cmd) {
		return nil
	}
	// Commands in the person's language and in English (engine/lang);
	// yes, no and cancel are only ever matched from the word lists.
	m, matched := lang.MatchIntent(text, c.lang.Match())
	// A catalogue's command typed in full is a use of its action (most
	// used first, chat-menus.md §6.1), once it was read as that command.
	if id, ok := s.typedUse(ctx, c, text, m, matched); ok {
		defer func() {
			if err == nil && !c.unread {
				s.actionUsed(ctx, c, id)
			}
		}()
	}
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
	if c.state == stateConfirming && (c.data.Shop != nil || c.data.Money != nil) && plainYes[cmd] {
		cmd = "yes" // a sale's, or money's: nothing else it can mean
	}
	// This month's payroll: its words, its card's buttons, and a code
	// typed while one waits (payroll_runs_chat.go), before anything else
	// reads the message.
	if done, err := s.waPayroll(ctx, c, text, cmd); done || err != nil {
		return err
	}
	// Its settings and schedules (payroll_reports_chat.go; P4b-5).
	if done, err := s.waPayrollReports(ctx, c, text); done || err != nil {
		return err
	}
	// Something waiting for Yes or No, answered: the subject is closed, and
	// what was said before is not given to the model again (chat_window.go).
	if c.state == stateConfirming && answersConfirm[cmd] {
		defer s.clearWindow(ctx, c)
	}
	if cmd == "cancel" || cmd == "stop" {
		// Cancelled: the conversation starts afresh for the model too.
		s.clearWindow(ctx, c)
		if c.state == stateIdle {
			// An expense card not saved yet waits too: cancel is its no.
			if done, err := s.waExpenseCardReply(ctx, c, "no"); done || err != nil {
				return err
			}
			return c.say(ctx, s, c.t("wa.nothing_to_cancel"))
		}
		// An order shown before it is sent is written already: not sending
		// it leaves it a draft, and that is said; not when answered on its
		// slip, which then says "Not sent" itself, with the order to open.
		var draft string
		if pc := c.asksOrder(); pc != nil && c.slip == uuid.Nil {
			draft = s.keptDraft(ctx, c, pc.orders())
		}
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		if draft != "" {
			return c.say(ctx, s, draft)
		}
		if c.slip != uuid.Nil {
			return nil // the slip it was answered on says it
		}
		return c.say(ctx, s, c.t("wa.cancelled"))
	}
	// A reply quoting a money-in message: what the money was
	// (chat_money_in.go), whatever else the conversation is in the middle
	// of.
	if done, err := s.waMoneyInReply(ctx, c); done || err != nil {
		return err
	}
	// An automation asked about being stopped: yes or no, else a new
	// message (chat_office_do.go).
	if c.data.StopAuto != "" && c.state != stateIdle {
		if done, err := s.waStopAutoReply(ctx, c, cmd); done || err != nil {
			return err
		}
	}
	// The school's words: who owes, a student's balance, today's
	// collections, reminders, cash for school fees and the head's results
	// words, and what one of them waits for (chat_school_words.go).
	if done, err := s.waSchoolWords(ctx, c, text, cmd); done || err != nil {
		return err
	}
	// An offer's Link button (chat_links.go), whatever else the
	// conversation is in the middle of. Accept, Decline and Block on a
	// link request are signed tokens, taken by waDecide before this.
	if code, ok := strings.CutPrefix(text, linkOfferPrefix); ok {
		return s.waLinkOffer(ctx, c, code)
	}
	// A button on a tool's answer or a Tell me message (tools_buttons.go).
	if id, ok := strings.CutPrefix(text, buttonReplyPrefix); ok {
		return s.waToolButton(ctx, c, id)
	}
	// A Tell me message's button that opens a page (pages_notice.go).
	if id, ok := strings.CutPrefix(text, pageButtonPrefix); ok {
		return s.waPageButton(ctx, c, id)
	}
	// A row chosen from a tool's list answer (tools_rows.go).
	if ref, ok := strings.CutPrefix(text, rowReplyPrefix); ok {
		return s.waToolRow(ctx, c, ref)
	}
	// Pay on a bill's reminder (link_credit.go).
	if ref, ok := strings.CutPrefix(text, billPayPrefix); ok {
		return s.waBillPayPress(ctx, c, ref)
	}
	// Confirm on a payout the supplier's matching did not pair (bills.go).
	if strings.HasPrefix(text, billPairPrefix) {
		return s.waBillPairPress(ctx, c, text)
	}
	// An order card's answers, from the order desk (desk_work.go).
	if strings.HasPrefix(text, deskBtn) {
		return s.waDeskPress(ctx, c, text)
	}
	// A task's Done, Can't, I'll do it and Remind (staff_tasks.go).
	if strings.HasPrefix(text, taskPrefix) {
		return s.waTaskPress(ctx, c, text)
	}
	if c.data.Task != nil && c.state != stateIdle {
		return s.waTaskReply(ctx, c, cmd)
	}
	// A save offered after an action: words that answer none of it let it
	// go (saved_offer.go).
	if c.data.Save != nil && c.data.Save.Offer && c.state != stateIdle {
		switch {
		case c.in.Reply == offerSave:
			cmd = "yes"
		case c.in.Reply == offerMine:
			cmd = "mine"
		case c.in.Reply != "" && cmd != "cancel":
			// Another card's button (an earlier invoice's Send): not this.
			cmd = ""
		}
		if !saveOfferWord(cmd) {
			if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
				return err
			}
			c.state, c.data = stateIdle, chatData{}
		}
	}
	// A menu's row pressed, a number for a numbered menu, an answer to a
	// question, and help (chat_menus.go).
	// A forwarded message with account details, or a reply of "pay"
	// quoting one: the name checked and "how much, and for what?"
	// (payments_forward.go), whatever the conversation was in the middle
	// of.
	if done, err := s.waPayForward(ctx, c); done || err != nil {
		return err
	}
	// "/smarto", and the same in plain words (saved_smarto_chat.go).
	if done, err := s.waSmarto(ctx, c, text); done || err != nil {
		return err
	}
	if done, err := s.waMenuWords(ctx, c, text, cmd); done || err != nil {
		return err
	}
	// DONE, CAN'T, "my tasks", and "@Tunde count the float by 7am" from
	// those who give tasks, before "@" is read as a business; not in the
	// middle of something else, where "done" is that thing's word.
	if c.state == stateIdle {
		if done, err := s.waTaskWords(ctx, c, text, cmd); done || err != nil {
			return err
		}
	}
	// "save this as @name" replying to a linked business's message: saved,
	// not sent to them (saved_chat_share.go).
	if c.in.Quoted != "" && c.in.Reply == "" {
		if done, err := s.waSaveQuoted(ctx, c, c.in.Text); done || err != nil {
			return err
		}
	}
	// A reply quoting a linked business's message, into its conversation
	// (link_chat.go), whatever else the conversation is in the middle of.
	if done, err := s.waQuotedReply(ctx, c); done || err != nil {
		c.unread = true // not a command of Taskiem's (chat_typed.go)
		return err
	}
	// "..." first: a message straight to the linked businesses it
	// mentions (chat_direct.go), read by no command and no model.
	if done, err := s.waDirect(ctx, c); done || err != nil {
		c.unread = true // not a command of Taskiem's (chat_typed.go)
		return err
	}
	// A question about a saved thing ("what's @generator's last service
	// date?"): read before the words to linked businesses, since it starts
	// with its question word, not a business (saved_question.go).
	if c.state == stateIdle && c.in.Reply == "" {
		if done, err := s.waSavedQuestion(ctx, c, c.in.Text); done || err != nil {
			return err
		}
	}
	// With chat tools, a message naming linked businesses is for them,
	// unless it calls Taskiem (chat_tools.go).
	if done, err := s.toolsDirect(ctx, c); done || err != nil {
		c.unread = true // not a command of Taskiem's (chat_typed.go)
		return err
	}
	// A business's own tool by "/command" (tools_chat.go), before the
	// built-in tools' "/" links.
	if strings.HasPrefix(strings.TrimSpace(text), "/") {
		if done, err := s.waMadeTool(ctx, c, text); done || err != nil {
			c.unread = true // not a command of Taskiem's (chat_typed.go)
			return err
		}
		// A business's page by "/name": its short form (pages_chat.go).
		if done, err := s.waPage(ctx, c, text); done || err != nil {
			c.unread = true // not a command of Taskiem's (chat_typed.go)
			return err
		}
	}
	// "tools", "/products": links to the tools on the web (chat_tool_requests.go).
	// "/invoices", "my invoices": the invoices not paid, in the chat
	// (chat_invoices_list.go), before the tools' links.
	if c.state == stateIdle && c.p != nil && s.Invoices != nil && invoicesWords[cmd] && c.p.Can(PermInvoiceRead) && s.chatAreas(ctx, c).On(areas.Money) {
		return s.waInvoicesShow(ctx, c)
	}
	if done, err := s.waToolsCommand(ctx, c, cmd); done || err != nil {
		return err
	}
	// "how did we do this week?": the numbers, and a chart card in the
	// Taskiem conversation (chat_briefing.go).
	if done, err := s.waHowDidWeDo(ctx, c, cmd); done || err != nil {
		return err
	}
	// What sold, what came in, who paid; everyone who owes reminded; a
	// meter or an amount not said (chat_everyday_answers.go).
	if done, err := s.waEverydayAnswers(ctx, c, text, cmd); done || err != nil {
		return err
	}
	// "what did I spend this month?": the spending, and a spending card
	// in the Taskiem conversation (chat_spending.go).
	if done, err := s.waSpending(ctx, c, cmd); done || err != nil {
		return err
	}
	// "counter 750k": a price on the order waiting on them (trade_deals.go).
	if done, err := s.waDealCounter(ctx, c, cmd); done || err != nil {
		return err
	}
	// Accept or Decline on a linked business's order, All came on its
	// delivery (link_orders.go).
	if strings.HasPrefix(text, orderPrefix) {
		return s.waOrderPress(ctx, c, text)
	}
	// A new request while a question waits: the question is let go, never
	// answered by it (chat_let_go.go).
	if s.letsWaitingGo(ctx, c, text, cmd, text != typed) {
		return s.letWaitingGo(ctx, c)
	}
	if c.data.Understand != nil && c.state != stateIdle {
		return s.waUnderstandReply(ctx, c, text, cmd)
	}
	if c.data.Build != nil && c.state != stateIdle {
		return s.waBuildReply(ctx, c, text, cmd)
	}
	if c.data.Shop != nil && c.state != stateIdle && c.data.Shop.Action == "stock_category" {
		// A category's list: *more* pages it; anything else lets it go and
		// is read as a new message.
		if done, err := s.waStockCategoryReply(ctx, c, cmd); done || err != nil {
			return err
		}
	}
	if c.data.Shop != nil && c.state != stateIdle {
		return s.waShopReply(ctx, c, text, cmd)
	}
	if c.data.SendTo != nil && c.state != stateIdle {
		return s.waSendToReply(ctx, c, cmd)
	}
	if c.data.Invoice != nil && c.state != stateIdle {
		return s.waInvoiceReply(ctx, c, text, cmd)
	}
	if c.data.Money != nil && c.state != stateIdle {
		return s.waMoneyReply(ctx, c, text, cmd)
	}
	if c.data.Invite != nil && c.state != stateIdle {
		return s.waInviteReply(ctx, c, cmd)
	}
	if c.data.Link != nil && c.state != stateIdle {
		return s.waLinkReply(ctx, c, text, cmd)
	}
	if c.data.TableMake != nil && c.state != stateIdle {
		return s.waTableMakeReply(ctx, c, text, cmd)
	}
	if c.data.Debt != nil && c.state != stateIdle {
		return s.waDebtReply(ctx, c, text, cmd)
	}
	if c.data.PayAsk != nil && c.state != stateIdle {
		return s.waPayAskReply(ctx, c, text, cmd)
	}
	if c.data.PayWho != nil && c.state != stateIdle {
		return s.waPayWhoReply(ctx, c, text, cmd)
	}
	if c.data.File != nil && c.state != stateIdle {
		return s.waFileReply(ctx, c, text, cmd)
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
	if c.data.ShopPick != nil && c.state != stateIdle {
		if done, err := s.waShopPickReply(ctx, c, text, cmd); done || err != nil {
			return err
		}
	} else if strings.HasPrefix(c.in.Reply, shopPickPrefix) {
		return c.say(ctx, s, c.t("wa.yes_stale_none"))
	}
	if c.data.SupplierPick != nil && c.state != stateIdle {
		if done, err := s.waSupplierPickReply(ctx, c, cmd); done || err != nil {
			return err
		}
	}
	if c.data.ToolPick != nil && c.state != stateIdle {
		// A number picks a tool; anything else lets the pick go
		// (tools_read.go).
		if done, err := s.waToolPickReply(ctx, c, cmd); done || err != nil {
			return err
		}
	}
	if c.data.Found != nil && c.state != stateIdle {
		// A message that is not about the rows found lets them go and is
		// read as a new one.
		if done, err := s.waFoundReply(ctx, c, text, cmd); done || err != nil {
			return err
		}
	}
	table := c.data.Table != uuid.Nil || len(c.data.Pick) > 0
	switch c.state {
	case stateCollecting:
		if table {
			return s.waTableCollect(ctx, c, text)
		}
		return s.waCollect(ctx, c, text)
	case stateConfirming:
		if c.data.Void != nil {
			return s.waVoidReply(ctx, c, cmd)
		}
		if c.data.RemindAll != nil {
			return s.waRemindAllReply(ctx, c, cmd)
		}
		if c.data.Save != nil {
			return s.waSaveReply(ctx, c, cmd)
		}
		if c.data.NameBack != nil {
			return s.waNameBackReply(ctx, c, cmd)
		}
		if c.data.SmartoGone != nil {
			return s.waSmartoGoneReply(ctx, c, cmd)
		}
		if c.data.Share != nil {
			return s.waShareReply(ctx, c, cmd)
		}
		if c.data.Message != nil {
			return s.waMessageReply(ctx, c, cmd)
		}
		if c.data.Booking != nil {
			switch cmd {
			case "yes", "y", "confirm":
				return s.waBookingApply(ctx, c)
			case "no", "n":
				if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
					return err
				}
				return c.say(ctx, s, c.t("wa.booking.left"))
			}
			return c.say(ctx, s, c.t("wa.booking.confirm_reminder"), bookingButtons(c)...)
		}
		switch cmd {
		case "yes", "y", "confirm", "run it", "go":
			if table {
				return s.waTableInsert(ctx, c)
			}
			return s.waConfirm(ctx, c)
		case "no", "n":
			if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
				return err
			}
			if table {
				return c.say(ctx, s, c.t("wa.table.cancelled"))
			}
			return c.say(ctx, s, c.t("wa.cancelled_nothing_started"))
		}
		if table {
			return c.say(ctx, s, c.t("wa.table.confirm_reminder", "table", whatsapp.SafeText(c.data.Name)), addButtons(c)...)
		}
		return c.say(ctx, s, c.t("wa.confirm_reminder", "workflow", c.data.Name), confirmButtons(c)...)
	}
	if c.state == stateIdle {
		// The person's own words go to the model first; a command in its
		// own form is read by the commands below (chat_understand.go).
		// Said, the model comes last, and shows what it read (voice_ai.go);
		// but what it read of a number to pay or buy for is done here.
		// A payment typed that is never made ready (voice_pay_words.go).
		if done, err := s.waPayStops(ctx, c, text); done || err != nil {
			return err
		}
		if v, _ := c.ch.(*voiceChannel); !c.said || v != nil && v.meant {
			if done, err := s.waUnderstandFirst(ctx, c, typed); done || err != nil {
				return err
			}
		}
		// What the business turned off is not a command here: its words pass
		// on as ordinary chat (docs/spec/business-areas.md).
		on := s.chatAreas(ctx, c)
		// A saved thing by its name alone (saved_chat.go): "@mum"; one
		// saved in words (saved_words.go): "save mum: GTBank 0123456789".
		// "group @a and @b as @name", "ungroup @name" (saved_smart_chat.go).
		if done, err := s.waSmartWords(ctx, c, text); done || err != nil {
			return err
		}
		if done, err := s.waSavedName(ctx, c, text); done || err != nil {
			return err
		}
		if done, err := s.waSaveWords(ctx, c, text); done || err != nil {
			return err
		}
		// "share @our-account with Ada's Kitchen" (saved_chat_share.go).
		if done, err := s.waShareSaved(ctx, c, text); done || err != nil {
			return err
		}
		// "remind me when @car insurance is due", "my reminders": before a
		// workflow is built from "remind me" (saved_reminders.go).
		if done, err := s.waSavedReminders(ctx, c, text); done || err != nil {
			return err
		}
		// "pay my list", and a list pasted under "pay these": a batch
		// prepared, to check and pay with a passkey (payments_chat_list.go).
		if done, err := s.waPayList(ctx, c, text); done || err != nil {
			return err
		}
		// "send 45k to @bayo for a delivery": a payment prepared, to
		// confirm with a passkey (payments_chat.go).
		if done, err := s.waPayCommand(ctx, c, text); done || err != nil {
			return err
		}
		// Account details sent with nothing else ("9128940507 / Monie point
		// / Folami Aliat"): the name checked, and how much asked, or kept
		// in Saved (payments_pasted.go).
		if done, err := s.waPayPastedAccount(ctx, c, text); done || err != nil {
			return err
		}
		// "recharge N500 MTN airtime to @adeyemi" (airtime_chat.go).
		if done, err := s.waAirtimeCommand(ctx, c, text); done || err != nil {
			return err
		}
		// "pay light bill for @shop 10k", "renew DStv compact for @home"
		// (bills_chat.go).
		if done, err := s.waBuyBillCommand(ctx, c, text); done || err != nil {
			return err
		}
		// "save this as @name" with no message replied to: said how.
		if done, err := s.waSaveQuoted(ctx, c, text); done || err != nil {
			return err
		}
		// "deliver order P-7QX4KD to @warehouse": a saved place, whichever
		// areas the business uses, since a purchase from a linked supplier
		// is made from the links too (saved_deliver.go).
		if s.Purchases.Ready() && s.Stock.Ready() {
			if done, err := s.waDeliverToSaved(ctx, c, text); done || err != nil {
				return err
			}
			// "deliver 2 bags of rice to @ade" (deliver_words.go).
			if done, err := s.waDeliverItems(ctx, c, text); done || err != nil {
				return err
			}
		}
		if !on.On(areas.Storefront) {
			// no booking words
		} else if done, err := s.waBookingCommand(ctx, c, cmd); done || err != nil {
			return err
		}
		// "my prices", "what do i owe Dangote" (chat_shop_find.go).
		if done, err := s.waShopSaidCommand(ctx, c, text, cmd); done || err != nil {
			return err
		}
		// "payroll team", "voice minutes", "stop automation …"
		// (chat_office_do.go).
		if done, err := s.waOfficeSaidCommand(ctx, c, text, cmd); done || err != nil {
			return err
		}
		// A message to a linked business (link_chat.go): "ask Dangote …",
		// before the tables' "ask …": words naming no linked business pass on.
		if f := strings.Fields(text); len(f) > 1 && strings.EqualFold(f[0], "ask") && on.On(areas.Links) {
			if done, err := s.waAskLinked(ctx, c, strings.Join(f[1:], " ")); done || err != nil {
				return err
			}
		}
		// Questions over the tables that need no model ("how many
		// customers", "total balance") and "ask …" (chat_tables_ask.go),
		// before stock's "how many rice".
		if done, err := s.waAskCommand(ctx, c, text, cmd); done || err != nil {
			return err
		}
		if !on.On(areas.Stock) {
			// Stock's own words with the Stock part off: why they do nothing.
			if done, err := s.waStockPartOff(ctx, c, text, cmd); done || err != nil {
				return err
			}
		}
		if on.On(areas.Storefront) || on.On(areas.Stock) {
			// How a thing comes: "1 carton of Indomie is 40 pieces" (item_units.go).
			if done, err := s.waUnitCommand(ctx, c, text); done || err != nil {
				return err
			}
			if done, err := s.waShopCommand(ctx, c, text, cmd); done || err != nil {
				return err
			}
		}
		if on.On(areas.Storefront) {
			if done, err := s.waRidersCommand(ctx, c, text, cmd); done || err != nil {
				return err
			}
		}
		// What automations ran (VC5, automation_words.go).
		if done, err := s.waAutomationWords(ctx, c, text); done || err != nil {
			return err
		}
		if on.On(areas.Money) {
			// A linked supplier's bills (bills.go): "bill INV-0042" before the
			// invoice words, which need a name and an amount.
			if done, err := s.waBillCommand(ctx, c, text, cmd); done || err != nil {
				return err
			}
			// Sending, paying, voiding and asking about invoices in words
			// (VC3, invoice_words.go), before a new invoice is read.
			if done, err := s.waInvoiceWordsCommand(ctx, c, text); done || err != nil {
				return err
			}
			if done, err := s.waInvoiceCommand(ctx, c, text, cmd); done || err != nil {
				return err
			}
			// The debtor book: owes, paid, who owes me (chat_debtors.go).
			if done, err := s.waDebtCommand(ctx, c, text, cmd); done || err != nil {
				return err
			}
			if done, err := s.waMoneyCommand(ctx, c, text); done || err != nil {
				return err
			}
		}
		if done, err := s.waReceiveCommand(ctx, c, cmd); done || err != nil {
			return err
		}
		// Tables made and changed in chat (chat_tables_make.go).
		if done, err := s.waTableEditCommand(ctx, c, text, cmd); done || err != nil {
			return err
		}
		// The same in the person's language (English's are read above).
		if matched && m.Language != lang.EN && chatIntentOn(on, m.Intent) {
			switch m.Intent {
			case lang.IntentInvoice:
				if done, err := s.waInvoiceWords(ctx, c, m); done || err != nil {
					return err
				}
			case lang.IntentExpense, lang.IntentCashIn, lang.IntentCashOut:
				if done, err := s.waMoneyWords(ctx, c, m); done || err != nil {
					return err
				}
			case lang.IntentSold:
				// A sale in the person's language: what follows the sale
				// word is read as English's is (stock K2).
				if s.Stock.Ready() && m.Arg != "" {
					return s.waStockSale(ctx, c, m.Arg)
				}
			case lang.IntentCount:
				// A count, read as English's "count ..." (K4).
				if s.Stock.Ready() && m.Arg != "" {
					return s.waStockCount(ctx, c, m.Arg)
				}
			case lang.IntentStock:
				// An item's stock, or what is low (K5), read as English's
				// "how many …" and "stock".
				if s.Stock.Ready() {
					if m.Arg == "" {
						return s.waStockLow(ctx, c)
					}
					name, ok := stock.ParseHowMany("how many " + m.Arg)
					if !ok {
						name = m.Arg
					}
					return s.waStockShow(ctx, c, name)
				}
			case lang.IntentTakeOff:
				// Stock taken off with why (K5): an adjustment down.
				if s.Stock.Ready() && m.Arg != "" {
					return s.waStockAdjust(ctx, c, takeOff(m.Arg))
				}
			case lang.IntentReceived:
				// Goods received, read as English's "received ..." (K3).
				if s.Stock.Ready() && m.Arg != "" {
					if done, err := s.waReceived(ctx, c, m.Arg); done || err != nil {
						return err
					}
				}
			}
		}
		// Words that only looked like one ("I spend the whole day…") are
		// ordinary chat, which the model may still route.
		if matched && slices.Contains([]lang.Intent{lang.IntentInvoice, lang.IntentExpense, lang.IntentCashIn, lang.IntentCashOut, lang.IntentSold, lang.IntentReceived, lang.IntentCount, lang.IntentStock, lang.IntentTakeOff}, m.Intent) {
			matched = false
		}
		// A way into the web app for someone with no password (N6).
		if strings.HasPrefix(cmd, switchPrefix) {
			return s.waSwitch(ctx, c, cmd)
		}
		switch cmd {
		case "sign in", "signin", "log in", "login", "web link", "sign in link", "web app":
			// A link that opens the web app signed in (chat_signin.go).
			return s.waSignInLink(ctx, c)
		case "password", "set password", "set a password", "choose password", "choose a password", "change password", "new password":
			return s.waPasswordLink(ctx, c)
		case "sign out everywhere", "log out everywhere", "sign out all", "sign out of the web":
			return s.waSignOutEverywhere(ctx, c)
		case "pin", "chat pin", "set pin", "set my pin", "change pin":
			// The chat PIN, set from the chat by a person with no other
			// credential (chat_dormant.go).
			return s.waChatPin(ctx, c)
		case "plan", "my plan", "subscription", "trial":
			// The plan and paying for it (chat_doors.go).
			return s.waPlan(ctx, c)
		case "pay":
			// Typed alone where the plan has nothing to pay: paying people,
			// as the menu's Pay.
			if c.in.Reply == "" && !s.planToPay(ctx, c) && len(s.actionsOf(ctx, c, "pay")) > 0 {
				return s.topicMenu(ctx, c, "pay")
			}
			return s.waPay(ctx, c, "")
		case "plan:pay", "pay now", "pay for taskiem":
			return s.waPay(ctx, c, "")
		case "email", "my email", "add email", "add my email":
			return s.waEmail(ctx, c, "")
		}
		// Clocking in and out, and who is in (staff_clock.go).
		if done, err := s.waStaffClock(ctx, c, cmd); done || err != nil {
			return err
		}
		// "my week": one's own hours, sales, handovers and tasks (staff_figures.go).
		if done, err := s.waMyFigures(ctx, c, cmd); done || err != nil {
			return err
		}
		// Bringing someone in (chat_invites.go): "invite +234… as cashier",
		// or "add Tunde 0803 123 4567 as cashier" (a number and a role).
		if strings.HasPrefix(cmd, "invite ") ||
			(strings.HasPrefix(cmd, "add ") && strings.Contains(cmd, " as ") && phoneInRe.MatchString(cmd)) {
			return s.waInvite(ctx, c, text)
		}
		// "add Kemi as cashier": somebody for the team, with no number yet.
		if m := inviteRe.FindStringSubmatch(strings.TrimSpace(text)); m != nil && c.p.Can(PermMemberManage) && access.Roles[staffRole(m[2])] != nil {
			return c.say(ctx, s, c.t("wa.office.invite_phone", "name", whatsapp.SafeText(m[1]))+" "+c.t("invite.how"))
		}
		// Other businesses on Taskiem (chat_links.go).
		if on.On(areas.Links) {
			if done, err := s.waLinkCommand(ctx, c, text, cmd); done || err != nil {
				return err
			}
		}
		// An email of one's own, and paying with one (chat_doors.go).
		if f := strings.Fields(text); len(f) == 2 && strings.Contains(f[1], "@") {
			switch strings.ToLower(f[0]) {
			case "email":
				return s.waEmail(ctx, c, f[1])
			case "pay":
				return s.waPay(ctx, c, f[1])
			}
		}
		// A service connected from the chat (connect_links.go).
		if name, ok := strings.CutPrefix(cmd, "connect "); ok {
			return s.waConnect(ctx, c, name)
		}
		// "publish <workflow>": a draft published from chat (N6).
		if name, ok := strings.CutPrefix(cmd, "publish "); ok && name != "" {
			if done, err := s.waPublishWorkflow(ctx, c, name); done || err != nil {
				return err
			}
		}
	}
	if matched {
		if done, err := s.waIntent(ctx, c, m); done || err != nil {
			return err
		}
	}
	if u, ok := readVoiceUndo(text); ok && !matched && !c.said && c.state == stateIdle && u.of == "" && u.kind != "invoice" {
		// Undone by a tap where it is kept, or said by voice (VT4).
		if s.schoolOnly(ctx, c) {
			return c.say(ctx, s, c.t("wa.undo.how_school"))
		}
		return c.say(ctx, s, c.t("wa.undo.how"))
	}
	if goal, ok := waBuildGoal(text, cmd); ok && c.state == stateIdle {
		return s.waStartBuild(ctx, c, goal)
	}
	// A business's own tool by its plain command or a phrase it says,
	// after Taskiem's own words, building included, which always win
	// (tools_chat.go).
	if !matched {
		if done, err := s.waMadeTool(ctx, c, text); done || err != nil {
			c.unread = true // not a command of Taskiem's (chat_typed.go)
			return err
		}
		// A business's page by its name ("tickets"): its short form, after
		// Taskiem's own words and the business's tools (pages_chat.go).
		if done, err := s.waPage(ctx, c, text); done || err != nil {
			c.unread = true // not a command of Taskiem's (chat_typed.go)
			return err
		}
	}
	if c.state == stateStepUp {
		c.unread = true
		return c.say(ctx, s, c.t("wa.stepup_waiting", "step", whatsapp.SafeText(s.stepWords(ctx, c.tenant.ID, c.data.Run, c.data.Step))))
	}
	// Nothing below reads it as a command typed (chat_typed.go).
	c.unread = true
	// Not recognised: a typed request for a tool, read by the model, is
	// answered with its form, filled in (chat_tool_requests.go).
	if c.state == stateIdle && !matched && !c.understood && !c.said {
		if done, err := s.waToolRequest(ctx, c, text); done || err != nil {
			return err
		}
	}
	// Not recognised: in English, a question naming a table goes to the
	// model as one (chat_tables_ask.go). Said, everything voice's rules read
	// comes first: they answer what a table of the business's cannot.
	if c.state == stateIdle && !matched && !c.said {
		if done, err := s.waAskFallback(ctx, c, text, cmd); done || err != nil {
			return err
		}
	}
	// In a language other than English, the model may route it
	// (engine/ai/intent); it never confirms anything. With tools of the
	// business's own, the model below, which is told them beside every
	// command, reads it instead (tools_read.go).
	if c.state == stateIdle && !matched && !c.understood && !c.said && !s.hasModelTools(ctx, c) {
		if m := s.waModelIntent(ctx, c, typed); m.Intent != lang.IntentNone {
			if done, err := s.waIntent(ctx, c, m); done || err != nil {
				return err
			}
		}
	}
	// Still not recognised: the model reads the commands this person may
	// send and helps with the message (chat_understand.go). The whole list
	// comes only when they ask for help.
	// A topic's word alone, which nothing above read: its menu.
	if !c.understood {
		if done, err := s.menuTopicWord(ctx, c, cmd); done || err != nil {
			return err
		}
	}
	// The understanding engine first: an action the words say, every
	// value read, with no model (chat_engine.go).
	if c.state == stateIdle && !c.understood {
		if done, err := s.waEngine(ctx, c, text); done || err != nil {
			return err
		}
	}
	if c.state == stateIdle && !c.understood && !c.modelTried && !c.said {
		if done, err := s.waUnderstand(ctx, c, typed); done || err != nil {
			return err
		}
	}
	// Said in no command's shape, but with the parts of one: a thing
	// stocked, how many, the money (chat_everyday_loose.go). Shown for Yes,
	// as every record typed is. It guesses, so all that reads for sure, and
	// the model, come first.
	if c.state == stateIdle && !matched && !c.understood && c.modelCannot == "" {
		if say, ok := s.everydayTyped(ctx, c, true); ok {
			c.in.Text, c.plain = say, true
			return s.waCommand(ctx, c)
		}
	}
	// No model: the engine's action, asking for what the words left out.
	// Not when the model read the message and could not help: its words
	// are said, never the engine's unsure guess ("How much does Show
	// owe?").
	if c.state == stateIdle && !c.understood && c.modelCannot == "" {
		if done, err := s.waEngineRest(ctx, c); done || err != nil {
			return err
		}
	}
	// Asked for, and not something Taskiem can tell yet (chat_said.go).
	if c.state == stateIdle && !c.understood && c.modelCannot == "" {
		if done, err := s.waCannotYet(ctx, c, text); done || err != nil {
			return err
		}
	}
	// Said, and nothing else read it: a question over the tables.
	if c.tables && c.state == stateIdle && !matched && !c.understood {
		if done, err := s.waAskFallback(ctx, c, text, cmd); done || err != nil {
			return err
		}
	}
	// The words for changing language, in a language the chat is not in
	// ("èdè yoruba" once English was chosen).
	if c.state == stateIdle && !c.understood && c.modelCannot == "" {
		if m, ok := lang.MatchIntent(text, c.lang.On); ok && m.Intent == lang.IntentLanguage && strings.TrimSpace(m.Arg) != "" {
			if i, ok := lang.Find(m.Arg); ok && slices.Contains(c.lang.On, i.Tag) {
				return s.waLanguage(ctx, c, m.Arg)
			}
		}
	}
	// No model could read it: a topic its words point to, as its menu
	// (chat-menus.md §8.3).
	if c.state == stateIdle && !c.understood && c.modelCannot == "" {
		if t, ok := s.topicByWords(ctx, c, text); ok {
			c.guessed = true
			return s.sayMenu(ctx, c, chatMenuMsg{Topic: t.ID, Line: c.t("menu.about", "topic", word(c.lang.Tag, topicWordID(t), t.Name))})
		}
	}
	// In the Taskiem chat, the topics to choose from with the short answer.
	if c.modelCannot != "" && c.state == stateIdle {
		// The model's own words for what it could not help with.
		if c.cards() {
			if err := c.say(ctx, s, whatsapp.SafeText(c.modelCannot)); err != nil {
				return err
			}
			return s.sayMenu(ctx, c, chatMenuMsg{Line: c.t("menu.here_help")})
		}
		return c.say(ctx, s, whatsapp.SafeText(c.modelCannot)+"\n\n"+c.t("wa.not_understood_help"))
	}
	if c.cards() && c.state == stateIdle {
		if err := c.say(ctx, s, c.t("wa.not_understood")+otherLanguage(c, text), supportButton(c)); err != nil {
			return err
		}
		return s.sayMenu(ctx, c, chatMenuMsg{Line: c.t("menu.say_another")})
	}
	return c.say(ctx, s, notUnderstood(c)+otherLanguage(c, text), supportButton(c))
}

// otherLanguage is how to change the chat's language, when a message
// nothing could read is in another one than the person chose; said in
// that language, for whoever wrote it. "" otherwise.
func otherLanguage(c *chat, text string) string {
	t, ok := lang.Detect(text, c.lang.On)
	if !ok || t == c.lang.Tag {
		return ""
	}
	i, _ := lang.Lookup(t)
	return "\n\n" + tr(t, "lang.offer", "language", i.Native, "name", i.Names[1])
}

// waIntent does what a recognised command asks; false when it is not one
// to act on here (yes or no with nothing to confirm, run without a name).
func (s *Server) waIntent(ctx context.Context, c *chat, m lang.Match) (bool, error) {
	// A command of a part of Taskiem the business turned off is not one
	// (docs/spec/business-areas.md).
	if !chatIntentOn(s.chatAreas(ctx, c), m.Intent) {
		return false, nil
	}
	arg := strings.TrimSpace(m.Arg)
	switch m.Intent {
	case lang.IntentHelp:
		if arg == "" {
			return true, s.sayMenu(ctx, c, chatMenuMsg{Line: c.t("menu.pick_topic")})
		}
		return true, c.say(ctx, s, s.waHelp(c))
	case lang.IntentStatus:
		return true, s.waStatus(ctx, c)
	case lang.IntentApprovals:
		return true, s.waResendApprovals(ctx, c)
	case lang.IntentSwitch:
		return true, s.waSwitch(ctx, c, strings.ToLower(arg))
	case lang.IntentLanguage:
		return true, s.waLanguage(ctx, c, arg)
	// The ways in, in the person's language (chat_doors.go,
	// chat_invites.go, connect_links.go).
	case lang.IntentPlan:
		return true, s.waPlan(ctx, c)
	case lang.IntentPerson:
		return true, s.supportAsk(ctx, c)
	case lang.IntentConnect:
		if arg == "" {
			return false, nil
		}
		return true, s.waConnect(ctx, c, strings.ToLower(arg))
	case lang.IntentInvite:
		if arg == "" {
			return false, nil
		}
		return true, s.waInvite(ctx, c, "invite "+arg)
	case lang.IntentRun:
		if arg == "" {
			return false, nil
		}
		return true, s.waTrigger(ctx, c, strings.ToLower(arg))
	case lang.IntentBuild:
		// The English build words are read by waBuildGoal, as before.
		if c.state != stateIdle || m.Language == lang.EN {
			return false, nil
		}
		return true, s.waStartBuild(ctx, c, arg)
	case lang.IntentMakePage, lang.IntentMyPage, lang.IntentOrders, lang.IntentOpenShop, lang.IntentCloseShop, lang.IntentQR, lang.IntentReady, lang.IntentDelivered,
		lang.IntentFronts, lang.IntentAddFront, lang.IntentFrontOn, lang.IntentFrontOff, lang.IntentSellOnPage:
		// The storefront commands in any language: answered as their
		// English command (N6).
		if c.state != stateIdle {
			return false, nil
		}
		en := shopCommandOf(m.Intent, arg)
		if en == "" {
			return false, nil
		}
		return s.waShopCommand(ctx, c, en, normalizeCommand(en))
	case lang.IntentPublish:
		if arg == "" || c.state != stateIdle {
			return false, nil
		}
		return s.waPublishWorkflow(ctx, c, arg)
	case lang.IntentTables:
		return true, s.waTables(ctx, c)
	case lang.IntentAdd:
		return true, s.waTableAdd(ctx, c, arg)
	case lang.IntentFind:
		return true, s.waTableFind(ctx, c, arg)
	case lang.IntentNewTable:
		return true, s.waNewTable(ctx, c, arg)
	// A row of the list this message let go (chat_tables_rows.go), in any
	// language.
	case lang.IntentChangeRow, lang.IntentDeleteRow:
		n, ok := rowNumber(arg)
		if !ok || c.letGo == nil {
			return false, nil
		}
		op := "change"
		if m.Intent == lang.IntentDeleteRow {
			op = "delete"
		}
		return true, s.waRowStart(ctx, c, c.letGo, op, n)
	// The debtor book and questions over the tables, as the model routes
	// them: the argument is read as the English words are
	// (chat_debtors.go, chat_tables_ask.go), and every write still waits
	// for the person's yes.
	case lang.IntentOwes, lang.IntentPaid:
		if c.state != stateIdle || m.Language == lang.EN {
			return false, nil
		}
		if arg == "" {
			if m.Intent == lang.IntentPaid {
				return false, nil
			}
			arg = "who owes me"
		}
		return s.waDebtCommand(ctx, c, arg, normalizeCommand(arg))
	case lang.IntentAsk:
		if arg == "" || c.state != stateIdle {
			return false, nil
		}
		return true, s.waAsk(ctx, c, arg)
	}
	return false, nil
}

// rowNumber reads the number of a row in a list ("2", "#2").
func rowNumber(arg string) (int, bool) {
	n, err := strconv.Atoi(strings.Trim(arg, " #."))
	return n, err == nil
}

func (s *Server) waHelp(c *chat) string {
	lines := []string{c.t("wa.help.intro"), c.t("wa.help.status")}
	if c.p.Can(PermRunStart) {
		lines = append(lines, c.t("wa.help.run"))
	}
	if c.p.Can(PermApprovalDecide) {
		lines = append(lines, c.t("wa.help.approvals"))
	}
	if c.p.Can(PermWorkflowEdit) && s.AI != nil {
		lines = append(lines, c.t("wa.help.build"))
	}
	if c.p.Can(PermTableRead) {
		lines = append(lines, c.t("wa.help.tables"))
	}
	if c.p.Can(PermTableEdit) {
		lines = append(lines, c.t("wa.help.add"))
	}
	if c.p.Can(PermTableRead) {
		lines = append(lines, c.t("wa.help.find"), c.t("wa.help.ask"))
	}
	if c.p.Can(PermStorefrontManage) {
		lines = append(lines, c.t("wa.help.shop"), c.t("wa.help.shop_catalogue"), c.t("wa.help.fronts"))
	}
	if c.p.Can(PermOrders) {
		if s.Orders != nil {
			lines = append(lines, c.t("wa.help.shop_orders"))
		}
		if s.Riders.Ready() {
			lines = append(lines, c.t("wa.help.riders"))
		}
	}
	if c.p.Can(PermTableRead) && s.Stock.Ready() {
		lines = append(lines, c.t("wa.help.stock"))
		if c.p.Can(PermTableEdit) {
			lines = append(lines, c.t("wa.help.sales"), c.t("wa.help.counts"))
		}
		if c.p.Can(PermStorefrontManage) && s.Purchases.Ready() {
			lines = append(lines, c.t("wa.help.purchases"))
		}
	}
	if c.p.Can(PermStorefrontManage) && s.Orders != nil {
		lines = append(lines, c.t("wa.help.bookings"))
	}
	if c.p.Can(PermInvoiceManage) && s.Invoices != nil {
		lines = append(lines, c.t("wa.help.invoice"), c.t("wa.help.debts"))
	}
	if c.p.Can(PermChatTrade) {
		lines = append(lines, c.t("wa.help.direct"))
	}
	// Airtime, data and bills in words (airtime_chat.go, bills_chat.go):
	// the model's list too, so a recharge is read as one, never as Pay
	// someone (the founder, 22 December 2026).
	if c.p.Can(PermMoneyPay) {
		lines = append(lines, c.t("wa.help.buy"))
	}
	// Saved things by @name, for everyone (saved objects S1, S2).
	lines = append(lines, c.t("wa.help.saved"))
	if c.p.Can(PermInvoiceManage) {
		lines = append(lines, c.t("wa.help.money"))
	}
	if len(c.tenants) > 1 {
		lines = append(lines, c.t("wa.help.switch"))
	}
	if len(c.lang.On) > 1 {
		lines = append(lines, c.t("wa.help.language", "languages", langNames(c.lang.On)))
	}
	if s.voiceOn(c.lang.Channel) {
		lines = append(lines, c.t("wa.help.voice"))
	}
	if s.PublicURL != "" {
		lines = append(lines, c.t("wa.help.signin"))
	}
	lines = append(lines, c.t("wa.help.cancel"))
	return strings.Join(lines, "\n")
}

// waSwitch changes the tenant the number speaks to.
func (s *Server) waSwitch(ctx context.Context, c *chat, name string) error {
	// A business tapped under "Which business?": one of the person's own,
	// looked for in their list as a typed name is.
	if id, ok := strings.CutPrefix(name, switchPrefix); ok {
		name = ""
		for _, t := range c.tenants {
			if t.ID.String() == id {
				return s.waSwitchTo(ctx, c, t)
			}
		}
	}
	list := func() string {
		names := make([]string, len(c.tenants))
		for i, t := range c.tenants {
			names[i] = "• " + t.Name
		}
		return strings.Join(names, "\n")
	}
	if name == "" {
		return c.say(ctx, s, c.t("wa.switch.current", "org", c.tenant.Name, "list", list()))
	}
	var match []tenantRef
	for _, t := range c.tenants {
		n := strings.ToLower(t.Name)
		if n == name {
			match = []tenantRef{t}
			break
		}
		if strings.HasPrefix(n, name) {
			match = append(match, t)
		}
	}
	if len(match) != 1 {
		// Up to three to tap: the ones the name fits, else all of them.
		of := match
		if len(of) == 0 {
			of = c.tenants
		}
		var bs []whatsapp.Button
		if len(of) <= 3 {
			for _, t := range of {
				bs = append(bs, whatsapp.Button{ID: switchPrefix + t.ID.String(), Title: clipTitle(t.Name)})
			}
		}
		return c.say(ctx, s, c.t("wa.switch.which", "list", list()), bs...)
	}
	return s.waSwitchTo(ctx, c, match[0])
}

// switchPrefix starts the id of a button that switches business.
const switchPrefix = "switch:"

func (s *Server) waSwitchTo(ctx context.Context, c *chat, t tenantRef) error {
	// What was in progress belonged to the old tenant.
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	if err := c.ch.Touch(ctx, c.addr, false, true, &t.ID); err != nil {
		return err
	}
	c.tenant = t
	return c.say(ctx, s, c.t("wa.switch.done", "org", t.Name))
}

// waStatus answers "status" / "what failed today?": a read-only summary of
// the last 24 hours, as the person may see runs (run.read), redacted.
func (s *Server) waStatus(ctx context.Context, c *chat) error {
	if !c.p.Can(PermRunRead) {
		return c.say(ctx, s, c.t("wa.status.denied", "org", c.tenant.Name))
	}
	counts := map[string]int{}
	type failure struct {
		wf, env, status string
		at              time.Time
	}
	var fails []failure
	var waiting int
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT status, count(*) FROM runs WHERE started_at > now() - interval '24 hours'
			AND ($1 = '' OR environment = $1) GROUP BY status`, c.p.Environment)
		if err != nil {
			return err
		}
		for rows.Next() {
			var st string
			var n int
			if err := rows.Scan(&st, &n); err != nil {
				rows.Close()
				return err
			}
			counts[st] = n
		}
		rows.Close()
		rows, err = tx.Query(ctx, `SELECT w.name, r.environment, r.status, COALESCE(r.ended_at, r.started_at) FROM runs r JOIN workflows w ON w.id = r.workflow_id
			WHERE r.status IN ('failed', 'needs_reconciliation') AND COALESCE(r.ended_at, r.started_at) > now() - interval '24 hours'
			AND ($1 = '' OR r.environment = $1) ORDER BY 4 DESC LIMIT 5`, c.p.Environment)
		if err != nil {
			return err
		}
		fails, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (failure, error) {
			var f failure
			return f, r.Scan(&f.wf, &f.env, &f.status, &f.at)
		})
		if err != nil {
			return err
		}
		if c.p.Can(PermApprovalDecide) {
			waiting, err = openApprovalsFor(ctx, tx, c.p)
		}
		return err
	})
	if err != nil {
		return err
	}
	total := 0
	for _, n := range counts {
		total += n
	}
	var b strings.Builder
	if total == 0 {
		b.WriteString(c.t("wa.status.none"))
	} else {
		var parts []string
		for _, st := range []string{"completed", "failed", "needs_reconciliation", "running", "waiting", "queued", "cancelled"} {
			if n := counts[st]; n > 0 {
				parts = append(parts, fmt.Sprintf("%d %s", n, c.t("run.status."+st)))
			}
		}
		id := "wa.status.summary"
		if total == 1 {
			id = "wa.status.summary_one"
		}
		b.WriteString(c.t(id, "count", strconv.Itoa(total), "parts", strings.Join(parts, ", ")))
	}
	if len(fails) > 0 {
		b.WriteString("\n\n" + c.t("wa.status.failed_head"))
		for _, f := range fails {
			what := c.t("run.status.failed")
			if f.status == "needs_reconciliation" {
				what = c.t("run.status.needs_reconciliation")
			}
			b.WriteString("\n" + c.t("wa.status.failed_line", "workflow", whatsapp.SafeText(f.wf), "env", f.env, "what", what, "time", f.at.In(lagos()).Format("15:04")))
		}
	} else if total > 0 {
		b.WriteString("\n" + c.t("wa.status.nothing_failed"))
	}
	if waiting > 0 {
		b.WriteString("\n\n" + c.t("wa.status.waiting", "count", strconv.Itoa(waiting)))
	}
	if s.PublicURL != "" && total > 0 {
		b.WriteString("\n\n" + s.PublicURL + "/runs")
	}
	return c.say(ctx, s, b.String())
}

// openApprovalsFor counts open approvals the principal may decide.
func openApprovalsFor(ctx context.Context, tx pgx.Tx, p *Principal) (int, error) {
	var n int
	err := tx.QueryRow(ctx, `SELECT count(*) FROM approvals a WHERE a.status = 'open'
		AND (a.role IS NULL OR a.role = ANY ($1) OR 'owner' = ANY ($1) OR EXISTS (SELECT 1 FROM delegations g WHERE g.to_user = $2 AND a.role = ANY (g.roles)
		    AND g.revoked_at IS NULL AND g.starts_at <= now() AND g.ends_at > now()
		    AND EXISTS (SELECT 1 FROM memberships m WHERE m.user_id = g.from_user AND m.role IN (a.role, 'owner'))))
		AND NOT EXISTS (SELECT 1 FROM approval_decisions d WHERE d.run_id = a.run_id AND d.step_id = a.step_id AND d.level = a.level AND d.user_id = $2)`,
		p.Roles, p.UserID).Scan(&n)
	return n, err
}

var nonWord = regexp.MustCompile(`[^a-z0-9]+`)

func matchKey(s string) string {
	return strings.TrimSpace(nonWord.ReplaceAllString(strings.ToLower(s), " "))
}

type runnable struct {
	id      uuid.UUID
	name    string
	defID   string
	version int
	def     []byte
}

// waTrigger answers "run <workflow>" (spec 11.1): the name is matched
// deterministically to a workflow deployed in prod that the person may
// start, its inputs collected field by field, then confirmed.
func (s *Server) waTrigger(ctx context.Context, c *chat, name string) error {
	if !c.p.Can(PermRunStart) {
		return c.say(ctx, s, c.t("wa.run.denied", "org", c.tenant.Name))
	}
	env, err := environment(c.p, "")
	if err != nil {
		return err
	}
	var all []runnable
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT w.id, w.name, wv.version, wv.definition FROM workflows w
			JOIN deployments d ON d.workflow_id = w.id AND d.environment = $1
			JOIN workflow_versions wv ON wv.workflow_id = w.id AND wv.version = d.version AND wv.state IN ('published', 'deprecated')
			ORDER BY w.name`, env)
		if err != nil {
			return err
		}
		all, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (runnable, error) {
			var x runnable
			return x, r.Scan(&x.id, &x.name, &x.version, &x.def)
		})
		return err
	})
	if err != nil {
		return err
	}
	key := matchKey(name)
	var exact, partial []runnable
	for _, x := range all {
		var head struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(x.def, &head)
		x.defID = head.ID
		n, id := matchKey(x.name), matchKey(x.defID)
		switch {
		case n == key || id == key:
			exact = append(exact, x)
		case strings.Contains(n, key) || strings.Contains(id, key):
			partial = append(partial, x)
		}
	}
	// Only workflows the person may start (decision 0073); one they may
	// not, when nothing else matches, is said with who may.
	var refused *runnable
	mine := func(list []runnable) []runnable {
		var out []runnable
		for _, x := range list {
			if roles, _ := startRolesOf(x.def); mayStart(c.p, roles) {
				out = append(out, x)
			} else if refused == nil {
				refused = &x
			}
		}
		return out
	}
	if len(exact) == 0 && len(partial) > 0 {
		// Called that very name, and not published: never another one that
		// only has the name in its own.
		draft := ""
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
			err := tx.QueryRow(ctx, `SELECT w.name FROM workflows w WHERE trim(regexp_replace(lower(w.name), '[^a-z0-9]+', ' ', 'g')) = $1 LIMIT 1`, key).Scan(&draft)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		}); err != nil {
			return err
		}
		if draft != "" {
			return c.say(ctx, s, c.t("wa.run.not_published", "workflow", whatsapp.SafeText(draft)))
		}
	}
	exact, partial = mine(exact), mine(partial)
	if len(exact) == 0 {
		exact = partial
	}
	switch {
	case len(exact) == 0 && refused != nil:
		roles, _ := startRolesOf(refused.def)
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
			return auditStartRefused(ctx, tx, c.ch.Name(), c.p, refused.id.String(), roles)
		}); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.run.not_yours", "workflow", refused.name, "roles", startRolesWords(roles)))
	case len(exact) == 0:
		return c.say(ctx, s, c.t("wa.run.no_match", "env", env, "name", fmt.Sprintf("%q", name)))
	case len(exact) > 1:
		names := make([]string, 0, 5)
		for _, x := range exact[:min(5, len(exact))] {
			names = append(names, "• "+x.name)
		}
		return c.say(ctx, s, c.t("wa.run.which", "list", strings.Join(names, "\n")))
	}
	x := exact[0]
	d, err := s.definitionFor(x.id, x.version, x.def)
	if err != nil {
		return err
	}
	data := chatData{Workflow: x.id, Name: x.name, Version: x.version, Environment: env, Inputs: map[string]any{}}
	var raw json.RawMessage
	if d.RawInputs != nil {
		raw = d.RawInputs.Schema
	}
	fields, err := whatsapp.InputFields(raw, d.RawTypes)
	if errors.Is(err, whatsapp.ErrInputsUnsupported) {
		return c.say(ctx, s, c.t("wa.run.unsupported_inputs", "workflow", x.name))
	}
	if err != nil {
		return err
	}
	// What it can take and chat does not ask is said before the yes.
	data.LeftOut = whatsapp.LeftOut(raw, d.RawTypes)
	if len(fields) > 0 {
		// A WhatsApp form where Flows are set up and the fields fit one;
		// otherwise field by field in chat.
		if sent, err := s.waSendInputsFlow(ctx, c, data, fields); err != nil || sent {
			return err
		}
		if err := s.saveSession(ctx, c, stateCollecting, data, waPendingTTL); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.run.needs_inputs", "workflow", x.name, "count", strconv.Itoa(len(fields)), "prompt", fields[0].PromptIn(c.lang.Tag)))
	}
	return s.waAskConfirm(ctx, c, data)
}

// waFields are the inputs to collect for the session's workflow.
func (s *Server) waFields(ctx context.Context, c *chat) ([]whatsapp.Field, error) {
	return s.waFieldsOf(ctx, c.tenant.ID, c.data.Workflow, c.data.Version)
}

// waFieldsOf are the required inputs of a workflow version.
func (s *Server) waFieldsOf(ctx context.Context, tenant, wf uuid.UUID, version int) ([]whatsapp.Field, error) {
	return s.fieldsOf(ctx, tenant, wf, version, whatsapp.InputFields)
}

// toolFieldsOf are a version's inputs the reader may fill from words: its
// required fields, then its optional ones a chat can carry
// (whatsapp.ToolFields).
func (s *Server) toolFieldsOf(ctx context.Context, tenant, wf uuid.UUID, version int) ([]whatsapp.Field, error) {
	return s.fieldsOf(ctx, tenant, wf, version, whatsapp.ToolFields)
}

func (s *Server) fieldsOf(ctx context.Context, tenant, wf uuid.UUID, version int, read func(json.RawMessage, map[string]json.RawMessage) ([]whatsapp.Field, error)) ([]whatsapp.Field, error) {
	var def []byte
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT definition FROM workflow_versions WHERE workflow_id = $1 AND version = $2`, wf, version).Scan(&def)
	}); err != nil {
		return nil, err
	}
	d, err := s.definitionFor(wf, version, def)
	if err != nil {
		return nil, err
	}
	var raw json.RawMessage
	if d.RawInputs != nil {
		raw = d.RawInputs.Schema
	}
	return read(raw, d.RawTypes)
}

// waCollect takes the answer for the next input field.
func (s *Server) waCollect(ctx context.Context, c *chat, text string) error {
	fields, err := s.waFields(ctx, c)
	if err != nil {
		return err
	}
	if c.data.Flow != "" {
		// Writing instead of using the form: the form is dropped, and the
		// inputs are asked here one by one.
		data := c.data
		s.waDropFlow(ctx, c.tenant.ID, data.Flow)
		data.Flow, data.Index, data.Inputs = "", 0, map[string]any{}
		if err := s.saveSession(ctx, c, stateCollecting, data, waPendingTTL); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.run.form_closed", "prompt", fields[0].PromptIn(c.lang.Tag)))
	}
	if c.data.Index >= len(fields) {
		return s.waAskConfirm(ctx, c, c.data)
	}
	f := fields[c.data.Index]
	data := c.data
	if data.Inputs == nil {
		data.Inputs = map[string]any{}
	}
	if data.Tool != "" && savedRef(text) != "" {
		// A tool's input answered with a saved thing's @name: its own
		// words for it, looked up here (tools_read.go).
		v, note, err := s.toolValueOf(ctx, c.tenant.ID, c.p, c.lang.Tag, f, text)
		if err != nil {
			return err
		}
		if v == nil {
			return c.say(ctx, s, note+"\n\n"+f.PromptIn(c.lang.Tag))
		}
		return s.waCollected(ctx, c, data, fields, v)
	}
	v, perr := f.ParseIn(text, c.lang.Tag)
	if perr != nil {
		return c.say(ctx, s, c.t("wa.run.does_not_fit", "reason", perr.Error(), "prompt", f.PromptIn(c.lang.Tag)))
	}
	// Personal data waits sealed, like run history.
	if f.PII != "" {
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
			env, err := s.Store.PII.SealTx(ctx, tx, c.tenant.ID, f.PII, v)
			v = env
			return err
		})
		if err != nil {
			return err
		}
	}
	return s.waCollected(ctx, c, data, fields, v)
}

// waCollected keeps the answer for the field being asked and asks the next
// one not yet given (a tool's reader may have filled some), or shows what
// will run.
func (s *Server) waCollected(ctx context.Context, c *chat, data chatData, fields []whatsapp.Field, v any) error {
	data.Inputs[fields[data.Index].Name] = v
	data.Index++
	// Fields a button filled in are not asked again.
	for data.Index < len(fields) {
		if _, filled := data.Inputs[fields[data.Index].Name]; !filled {
			break
		}
		data.Index++
	}
	if data.Index < len(fields) {
		if err := s.saveSession(ctx, c, stateCollecting, data, waPendingTTL); err != nil {
			return err
		}
		return c.say(ctx, s, fields[data.Index].PromptIn(c.lang.Tag))
	}
	return s.waAskConfirm(ctx, c, data)
}

func confirmButtons(c *chat) []whatsapp.Button { return confirmButtonsIn(c.lang.Tag) }

func confirmButtonsIn(l lang.Tag) []whatsapp.Button {
	return []whatsapp.Button{{ID: "yes", Title: tr(l, "button.yes_run")}, {ID: "cancel", Title: tr(l, "button.cancel")}}
}

// waAskConfirm summarises exactly what will run (spec 11.5) and waits for
// an explicit yes.
func (s *Server) waAskConfirm(ctx context.Context, c *chat, data chatData) error {
	if data.Tool != "" {
		// A tool that only reads starts at once, with the echo.
		if done, err := s.waToolReady(ctx, c, data); done || err != nil {
			return err
		}
	}
	data.Nonce = uuid.NewString()
	if err := s.saveSession(ctx, c, stateConfirming, data, waPendingTTL); err != nil {
		return err
	}
	lines, err := s.inputLines(ctx, c, data)
	if err != nil {
		return err
	}
	name := data.Name
	if data.Environment != "" && data.Environment != "prod" {
		name += " (" + data.Environment + ")" // a try-out, not the one in use
	}
	kv := []string{"workflow", name}
	msg := c.t("wa.run.confirm", kv...)
	if len(lines) > 0 {
		msg = c.t("wa.run.confirm_inputs", append(kv, "inputs", strings.Join(lines, "\n"))...)
	}
	if len(data.LeftOut) > 0 {
		msg += "\n\n" + c.t("wa.run.left_out", "names", whatsapp.SafeText(strings.Join(data.LeftOut, ", ")), "link", s.waLink(c, "/workflows/"+data.Workflow.String()+"?tab=runs"))
	}
	return c.say(ctx, s, msg, confirmButtons(c)...)
}

// inputLines are the answers given, each called what its question is
// called, for the words before a start.
func (s *Server) inputLines(ctx context.Context, c *chat, data chatData) ([]string, error) {
	lines, err := s.maskedLines(ctx, c.tenant.ID, chatInputWords(data.Inputs), 12)
	if err != nil || len(lines) == 0 {
		return lines, err
	}
	fields, err := s.toolFieldsOf(ctx, c.tenant.ID, data.Workflow, data.Version)
	if err != nil {
		return lines, nil // by their own names, then
	}
	return whatsapp.ByTitle(lines, fields), nil
}

// maskedLines renders a value for a message, sealed fields opened only to
// be masked.
func (s *Server) maskedLines(ctx context.Context, tenant uuid.UUID, v any, max int) ([]string, error) {
	var lines []string
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		lines = whatsapp.SummaryLines(v, func(env map[string]any) (any, error) { return s.Store.PII.OpenTx(ctx, tx, tenant, env) }, max)
		return nil
	})
	return lines, err
}

// waConfirm starts the confirmed run through the same checks as the API:
// run.start, the deployed version, the inputs schema and the plan limits.
func (s *Server) waConfirm(ctx context.Context, c *chat) error {
	data := c.data
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	if !c.p.Can(PermRunStart) {
		return c.say(ctx, s, c.t("wa.run.denied_now", "org", c.tenant.Name))
	}
	if data.Tool != "" {
		// A tool's run, held to its care and the workflow's roles as it is
		// deployed now (tools_chat.go).
		t, err := s.chatToolNow(ctx, c, data)
		if err != nil || t == nil {
			return err
		}
		if t.Asks() == wdcheck.CareStepUp {
			return c.say(ctx, s, c.t("wa.tool.step_up", "tool", t.Name))
		}
		return s.waToolRun(ctx, c, *t, data)
	}
	if !s.limiter("wa-run:"+c.addr, 20*time.Second, 3).Allow() {
		return c.say(ctx, s, c.t("wa.run.too_many"))
	}
	var input any
	var def []byte
	deployed := 0
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		var err error
		if deployed, err = deployedVersion(ctx, tx, data.Workflow, data.Environment); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT definition FROM workflow_versions WHERE workflow_id = $1 AND version = $2 AND state IN ('published', 'deprecated')`,
			data.Workflow, data.Version).Scan(&def); err != nil {
			return err
		}
		input, err = pii.Open(ctx, s.Store.PII, tx, c.tenant.ID, data.Inputs, pii.Taint{})
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) || err == nil && deployed != data.Version {
		return c.say(ctx, s, c.t("wa.run.changed", "workflow", data.Name))
	}
	if err != nil {
		return err
	}
	if input == nil {
		input = map[string]any{}
	}
	if roles, _ := startRolesOf(def); !mayStart(c.p, roles) {
		// The person's roles changed while they were asked.
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
			return auditStartRefused(ctx, tx, c.ch.Name(), c.p, data.Workflow.String(), roles)
		}); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.run.not_yours", "workflow", data.Name, "roles", startRolesWords(roles)))
	}
	raw, _ := json.Marshal(input)
	if probs := s.inputProblems(data.Workflow, data.Version, def, raw); len(probs) > 0 {
		return c.say(ctx, s, c.t("wa.run.bad_inputs", "workflow", data.Name, "problems", whatsapp.SafeText(strings.Join(s.problemsSaid(data.Workflow, data.Version, def, probs), "; "))))
	}
	ref, created, err := s.Store.StartRun(ctx, runtime.StartRequest{
		TenantID: c.tenant.ID, WorkflowID: data.Workflow, Version: data.Version, Environment: data.Environment,
		Trigger:   map[string]any{"type": "manual", "channel": c.ch.Name(), "body": input},
		StartedBy: c.p.Actor(), TriggerID: "whatsapp/" + data.Workflow.String(), DedupKey: data.Nonce,
	})
	if le, ok := runtime.IsLimit(err); ok {
		return c.say(ctx, s, c.t("wa.run.limit", "reason", le.Message))
	}
	if err != nil {
		return err
	}
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO whatsapp_run_watches (tenant_id, run_id, user_id, channel) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
			c.tenant.ID, ref.ID, c.p.UserID, c.ch.Name()); err != nil {
			return err
		}
		return waAudit(ctx, tx, c.ch.Name(), c.p, "run.start", ref.ID.String(), map[string]any{"workflow": data.Workflow, "version": data.Version,
			"environment": data.Environment, "created": created})
	})
	if err != nil {
		return err
	}
	msg := c.t("wa.run.started", "workflow", data.Name)
	if s.PublicURL != "" {
		msg += "\n" + s.PublicURL + "/runs/" + ref.ID.String()
	}
	return c.say(ctx, s, msg)
}

// shopCommandOf is the English storefront command an intent stands for;
// "" when it needs an argument it lacks.
func shopCommandOf(i lang.Intent, arg string) string {
	switch i {
	case lang.IntentMakePage:
		return "make my page"
	case lang.IntentMyPage:
		return "my page"
	case lang.IntentOrders:
		// "orders Snacks": one front's (chat_fronts.go).
		return strings.TrimSpace("orders " + strings.TrimSpace(arg))
	case lang.IntentFronts:
		return "fronts"
	case lang.IntentAddFront:
		if strings.TrimSpace(arg) == "" {
			return ""
		}
		return "add front " + strings.TrimSpace(arg)
	case lang.IntentSellOnPage:
		if strings.TrimSpace(arg) == "" {
			return ""
		}
		return "add a page for " + strings.TrimSpace(arg)
	case lang.IntentFrontOn, lang.IntentFrontOff:
		if strings.TrimSpace(arg) == "" {
			return ""
		}
		if i == lang.IntentFrontOn {
			return "front " + strings.TrimSpace(arg) + " on"
		}
		return "front " + strings.TrimSpace(arg) + " off"
	case lang.IntentOpenShop:
		return "open shop"
	case lang.IntentQR:
		return "qr"
	case lang.IntentCloseShop:
		return strings.TrimSpace("close shop " + arg)
	case lang.IntentReady, lang.IntentDelivered:
		ref := strings.ToUpper(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(arg), "order ")))
		if ref == "" {
			return ""
		}
		if i == lang.IntentReady {
			return "order " + ref + " ready"
		}
		return "order " + ref + " delivered"
	}
	return ""
}

// ownAppWithheld are the rights a person writing to a number on the
// tenant's own Meta app never exercises there (F2): its secret is the
// tenant's, so a delivery "from" a member proves no more than that someone
// holds it.
var ownAppWithheld = []string{PermMemberManage, PermRoleManage, PermSecretManage, PermConnectionManage, PermKeyManage}

// capOwnAppPrincipal withholds from p what changes who is in the business
// or what rights anyone holds, the owner role included.
func capOwnAppPrincipal(p *Principal) {
	perms := make(map[string]bool, len(p.Permissions))
	for k, v := range p.Permissions {
		if !slices.Contains(ownAppWithheld, k) {
			perms[k] = v
		}
	}
	p.Permissions = perms
	p.Roles = slices.DeleteFunc(slices.Clone(p.Roles), func(r string) bool { return r == "owner" })
}
