package api

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"image"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	_ "image/jpeg" // an answer's photo, as media.CleanLinkImage makes it
	_ "image/png"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/appcard"
	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/telegram"
	"github.com/israel-duff/taskiem/engine/wd"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// A person's own Taskiem chat, used from another chat app
// (docs/spec/business-apps.md §6.7): Telegram's bot (telegram_you.go) and
// WhatsApp (whatsapp_you.go). Both read the same history as the Taskiem
// chat on You and run the same code; what is here is what they share. How
// an app's card is drawn, and where a form or a PIN is filled in, is each
// one's own (youDoor).

const (
	// appPrefix starts the payload of an app card's button.
	appPrefix = "ap:"
	// youPrefix starts the payload of any other button of You, so that it
	// comes back to You and not to a business.
	youPrefix = "ty:"
)

// youDoor is one of the chat apps a person uses You from.
type youDoor interface {
	// name is the channel's: "telegram" or "whatsapp".
	name() string
	// talk is the chat as You speaks through it.
	talk() chatChannel
	// card sends an app's card. news, when it was not they who asked just
	// now, is what is said of it.
	card(ctx context.Context, addr string, p *Principal, l lang.Tag, m TaskiemMessage, news string) error
	// press does what only this chat's cards have on them; false leaves it
	// to youPressed.
	press(ctx context.Context, c *chat, p *Principal, who appWho, op, rest string) (bool, *appCard, error)
	// typedPIN answers a PIN written in the chat; request is what it was
	// likely for, uuid.Nil when that is not an app's.
	typedPIN(ctx context.Context, c *chat, request uuid.UUID) error
}

// talkKey marks what is done from another chat app, by its name.
type talkKey struct{}

// appOn is where the person is using an app: "telegram", its chat or its
// pages, "whatsapp", or "app".
func appOn(ctx context.Context) string {
	if on, _ := ctx.Value(talkKey{}).(string); on != "" {
		return on
	}
	if p := principalFrom(ctx); p != nil && p.AuthMethod == miniAppMethod {
		return "telegram"
	}
	return "app"
}

// chatToolWord reports whether a word starts a tool of the business the
// person is speaking to.
func (s *Server) chatToolWord(ctx context.Context, c *chat, user uuid.UUID, word string) (bool, error) {
	contact, err := c.ch.Contact(ctx, c.addr)
	if err != nil {
		return false, err
	}
	t := c.tenants[0].ID
	if contact.Tenant != nil && slices.ContainsFunc(c.tenants, func(x tenantRef) bool { return x.ID == *contact.Tenant }) {
		t = *contact.Tenant
	}
	found := false
	err = s.tenantTx(ctx, t, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM workflow_tools WHERE tenant_id = $1 AND command = $2 AND audience = $3)`, t, word, wd.ToolForMembers).Scan(&found)
	})
	return found, err
}

// chatBusy reports whether something is being asked of the person in this
// chat, by a business or by You.
func (s *Server) chatBusy(ctx context.Context, c *chat, user uuid.UUID) (bool, error) {
	ids := []uuid.UUID{}
	for _, t := range c.tenants {
		ids = append(ids, t.ID)
	}
	space, err := s.moneySpaceOf(ctx, user)
	if err != nil {
		return false, err
	}
	if space != uuid.Nil {
		ids = append(ids, space)
	}
	if len(ids) == 0 {
		return false, nil
	}
	busy := false
	err = db.InTenantTx(ctx, s.Store.Pool, ids, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM chat_sessions WHERE number = $1 AND user_id = $2 AND state <> $3 AND expires_at > now())`, c.addr, user, stateIdle).Scan(&busy)
	})
	return busy, err
}

// chatSorry says why something was refused; anything else is the caller's.
func (s *Server) chatSorry(ctx context.Context, c *chat, err error) error {
	var se customerSendErr
	if errors.As(err, &se) {
		return s.waSay(ctx, c.ch, c.addr, "", se.msg)
	}
	return err
}

// chatAppPrincipal is the person as the owner of their money space.
func (s *Server) chatAppPrincipal(ctx context.Context, user uuid.UUID, channel string) (*Principal, error) {
	space, err := s.moneySpace(ctx, user, true)
	if err != nil {
		return nil, err
	}
	var status string
	if err := s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT status FROM tenants WHERE id = $1`, space).Scan(&status)
	}); err != nil {
		return nil, err
	}
	p := youPrincipal(&Principal{UserID: user, AuthMethod: channel}, space)
	if status != "active" {
		p.youHeld = youSpaceStatus(status)
	}
	return p, nil
}

// youTalk hands a message to the person's Taskiem chat on You, and sends
// what it answers: words as it says them, an app's card drawn.
func (s *Server) youTalk(ctx context.Context, c *chat, d youDoor, user uuid.UUID) error {
	if c.in.Image != nil || c.in.Document != nil || c.in.Location != "" {
		return s.waSay(ctx, c.ch, c.addr, "", c.t("tg.you.words_only"))
	}
	p, err := s.chatAppPrincipal(ctx, user, d.name())
	if err != nil {
		return err
	}
	s.chatHooks()
	live := &webLive{user: user}
	ctx = context.WithValue(context.WithValue(ctx, talkKey{}, d.name()), webLiveKey{}, live)
	if err := s.converseYou(ctx, &chat{ch: d.talk(), addr: c.addr, in: c.in, raw: c.raw, msgID: c.msgID}, p); err != nil {
		return err
	}
	live.mu.Lock()
	said := slices.Clone(live.msgs)
	live.mu.Unlock()
	for _, m := range said {
		if m.Kind != "app" {
			continue
		}
		if err := d.card(ctx, c.addr, p, c.lang.Tag, m, ""); err != nil {
			return err
		}
	}
	return nil
}

// --- a PIN typed in the chat ---

// A PIN is never written in a chat: Taskiem's and a company's are entered
// on a page or in a form (§6.7). One written by mistake is deleted from the
// chat where the chat app lets us, kept nowhere, and not tried.
var (
	// The word before "pin", when there is one, is whose it is.
	pinNamed = regexp.MustCompile(`(?i)^\s*(?:(?:my|the|na|here is|here's)\s+)*(?:/?([\p{L}0-9]+)\s+)?pin\s*(?:is|na|:|=|-)?\s*[0-9]{4,6}\s*[.!]?\s*$`)
	pinAlone = regexp.MustCompile(`^\s*[0-9]{4,6}\s*$`)
)

func (s *Server) pinGuard(ctx context.Context, c *chat, d youDoor, user uuid.UUID) (bool, error) {
	request, typed, err := s.pinTyped(ctx, c, user)
	if err != nil || !typed {
		return false, err
	}
	return true, d.typedPIN(ctx, c, request)
}

// pinTyped reports whether a message is a PIN, and the request of an app's
// it may be for.
func (s *Server) pinTyped(ctx context.Context, c *chat, user uuid.UUID) (uuid.UUID, bool, error) {
	if c.in.Type != "text" || c.in.Reply != "" {
		return uuid.Nil, false, nil
	}
	raw := cmp.Or(c.raw, c.in.Text)
	named := false
	if m := pinNamed.FindStringSubmatch(raw); m != nil {
		// "safety pin 2000" is something sold.
		if whose := lang.Fold(m[1]); whose == "" || whose == "taskiem" || whose == "my" {
			named = true
		} else if apps, err := s.personApps(ctx, user); err != nil {
			return uuid.Nil, false, err
		} else {
			named = slices.ContainsFunc(apps, func(a personApp) bool { return a.Handle == whose || lang.Fold(a.Doc.Name) == whose })
		}
	}
	if !named && !pinAlone.MatchString(raw) {
		return uuid.Nil, false, nil
	}
	if !named {
		// A number alone: only when nothing asked for a number, and a PIN is
		// what the person was last asked for.
		if busy, err := s.chatBusy(ctx, c, user); busy || err != nil {
			return uuid.Nil, false, err
		}
	}
	request, waits, err := s.pinWaits(ctx, user)
	return request, err == nil && (named || waits), err
}

// pinWaits reports whether a page that asks for a PIN waits for the
// person: a company's PIN, or a payment to say yes to; and, of an app's,
// the request it is for.
func (s *Server) pinWaits(ctx context.Context, user uuid.UUID) (uuid.UUID, bool, error) {
	type need struct {
		id, tenant uuid.UUID
		env        map[string]any
	}
	var needs []need
	var pays uuid.UUID
	agrees := false
	if err := db.InPersonTx(ctx, s.Store.Pool, user, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT request_id FROM app_payments WHERE person_id = $1 AND state = 'asked' AND until > now() ORDER BY created_at DESC LIMIT 1`, user).Scan(&pays); err == nil || !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		var err error
		if agrees, err = pinWaitsAgree(ctx, tx, user); err != nil || agrees {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id, tenant_id, needs FROM app_requests WHERE person_id = $1 AND state = 'needs' AND needs_at > now() - $2::interval ORDER BY needs_at DESC`, user, appAskFor.String())
		if err != nil {
			return err
		}
		needs, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (need, error) {
			var n need
			return n, r.Scan(&n.id, &n.tenant, &n.env)
		})
		return err
	}); err != nil || pays != uuid.Nil || agrees {
		return pays, err == nil, err
	}
	for _, n := range needs {
		var x appNeeds
		if err := s.appDoorTx(ctx, user, n.tenant, "app.look", nil, func(tx pgx.Tx) error {
			s.openSealed(ctx, tx, n.tenant, n.env, &x)
			return nil
		}); err != nil {
			return uuid.Nil, false, err
		}
		if x.Pin != nil {
			return n.id, true, nil
		}
	}
	space, err := s.moneySpaceOf(ctx, user)
	if err != nil || space == uuid.Nil {
		return uuid.Nil, false, err
	}
	waits := false
	err = s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM payments WHERE status = 'prepared' AND created_at > now() - $1::interval)`, (15 * time.Minute).String()).Scan(&waits)
	})
	return uuid.Nil, waits, err
}

// --- an app card's buttons ---

// keptAppCard is a card of the person's Taskiem chat as it stands now.
func (s *Server) keptAppCard(ctx context.Context, p *Principal, id string) (TaskiemMessage, appCard, error) {
	var c appCard
	at, err := uuid.Parse(id)
	if err != nil {
		return TaskiemMessage{}, c, errAppRequestGone
	}
	got, err := s.slipAgain(ctx, p, at)
	if err != nil {
		return TaskiemMessage{}, c, err
	}
	if len(got) != 1 || got[0].Kind != "app" {
		return TaskiemMessage{}, c, errAppRequestGone
	}
	if err := s.fillApps(ctx, p, got); err != nil {
		return TaskiemMessage{}, c, err
	}
	c, ok := readAppCard(got[0])
	if !ok {
		return TaskiemMessage{}, c, errAppRequestGone
	}
	return got[0], c, nil
}

// youPress is a button of an app's card, by its payload. Each is checked as
// a press in the app is: the payload only names what was shown.
func (s *Server) youPress(ctx context.Context, c *chat, d youDoor, user uuid.UUID, payload string) error {
	op, rest, _ := strings.Cut(payload, ":")
	if op == "h" {
		c.in.Type, c.in.Reply, c.in.Text = "text", "", "/"+rest
		return s.youTalk(ctx, c, d, user)
	}
	p, err := s.chatAppPrincipal(ctx, user, d.name())
	if err != nil {
		return err
	}
	ctx = context.WithValue(ctx, talkKey{}, d.name())
	who := appWho{person: user, space: p.TenantID, lang: c.lang.Tag}
	card, err := s.youPressed(ctx, c, d, p, who, op, rest)
	if err != nil || card == nil {
		return s.chatSorry(ctx, c, err)
	}
	m, err := s.keepAppCard(ctx, who, *card)
	if err != nil {
		return err
	}
	return d.card(ctx, c.addr, p, c.lang.Tag, m, "")
}

// youPressed does what a button says; no card when it was answered here.
func (s *Server) youPressed(ctx context.Context, c *chat, d youDoor, p *Principal, who appWho, op, rest string) (*appCard, error) {
	give := func(card appCard, err error) (*appCard, error) {
		if err != nil {
			return nil, err
		}
		return &card, nil
	}
	if done, card, err := d.press(ctx, c, p, who, op, rest); done || err != nil {
		return card, err
	}
	switch op {
	case "b":
		return give(s.pressApp(ctx, who, rest))
	case "y":
		return give(s.confirmApp(ctx, who, rest))
	case "n":
		if err := s.cancelApp(ctx, who, rest); err != nil {
			return nil, err
		}
		return nil, s.waSay(ctx, c.ch, c.addr, "", c.t("tg.app.stopped"))
	case "t":
		yes, id, _ := strings.Cut(rest, ":")
		return give(s.sayAppAsk(ctx, who, id, yes == "y"))
	}
	id, n, _ := strings.Cut(rest, ":")
	at, _ := strconv.Atoi(n)
	m, k, err := s.keptAppCard(ctx, p, id)
	if err != nil {
		return nil, err
	}
	switch op {
	case actNo, actSkip, actUndo:
		if _, err := s.agreePress(ctx, p, k, op); err != nil {
			var pr payRefused
			if errors.As(err, &pr) {
				err = customerSendErr{pr.status, youPaysSay(who.lang, pr)}
			}
			return nil, err
		}
		if m, _, err = s.keptAppCard(ctx, p, id); err != nil {
			return nil, err
		}
		return nil, d.card(ctx, c.addr, p, c.lang.Tag, m, "")
	case "l": // as it stands now
		return nil, d.card(ctx, c.addr, p, c.lang.Tag, m, "")
	case "o":
		if at < 0 || at >= len(k.Options) {
			return nil, errAppRequestGone
		}
		o := k.Options[at]
		a, err := s.addedApp(ctx, who.person, o.Handle)
		if err != nil {
			return nil, err
		}
		return give(s.askApp(ctx, who, a, o.Command, o.Values))
	case "c":
		if k.Ask == nil || k.Request == nil || at < 0 || at >= len(k.Ask.Choices) {
			return nil, errAppRequestGone
		}
		return give(s.answerApp(ctx, who, k.Request.String(), k.Ask.Choices[at].Value))
	}
	return nil, customerSendErr{http.StatusNotFound, c.t("tg.button_expired")}
}

// keptButton is a button the company put on a kept card, by the card's id
// and its place: "id:2".
func (s *Server) keptButton(ctx context.Context, p *Principal, at string) (bizapps.Button, appCard, error) {
	id, n, _ := strings.Cut(at, ":")
	_, k, err := s.keptAppCard(ctx, p, id)
	if err != nil {
		return bizapps.Button{}, k, err
	}
	bs := k.companyButtons()
	if i, err := strconv.Atoi(n); err == nil && i >= 0 && i < len(bs) {
		return bs[i], k, nil
	}
	return bizapps.Button{}, k, errAppRequestGone
}

// addedApp is one of the person's own apps.
func (s *Server) addedApp(ctx context.Context, person uuid.UUID, handle string) (*personApp, error) {
	apps, err := s.personApps(ctx, person)
	if err != nil {
		return nil, err
	}
	if i := slices.IndexFunc(apps, func(a personApp) bool { return a.Handle == handle }); i >= 0 {
		return &apps[i], nil
	}
	return nil, errAppNotAdded
}

// --- what comes later, or was done on a page ---

// chatWhere is the chat an app's later word goes to beside the person's
// Taskiem chat: the one they last used the app in, while it is still
// theirs and in use. nil when there is none.
func (s *Server) chatWhere(ctx context.Context, person, tenant uuid.UUID) (youDoor, string) {
	if s.Telegram == nil && s.WhatsApp == nil {
		return nil, ""
	}
	var d youDoor
	addr := ""
	err := func() error {
		var on string
		if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT last_on FROM person_apps WHERE person_id = $1 AND tenant_id = $2`, person, tenant).Scan(&on)
		}); err != nil {
			return err
		}
		switch {
		case on == "telegram" && s.Telegram != nil:
			b, err := s.Telegram.Binding(ctx, person)
			if err != nil || b.TelegramID == 0 {
				return err
			}
			d, addr = tgDoor{s, s.Telegram}, telegram.Address(b.TelegramID)
		case on == "whatsapp" && s.WhatsApp != nil:
			var number *string
			if err := s.Store.Pool.QueryRow(ctx, `SELECT number FROM taskiem_wa_binding($1)`, person).Scan(&number); err != nil || number == nil {
				return err
			}
			// Outside the day after they last wrote, WhatsApp takes no card: it
			// waits in Taskiem, whose notification was sent.
			c, err := s.WhatsApp.Contact(ctx, *number)
			if err != nil || c.LastInbound == nil || time.Since(*c.LastInbound) >= whatsapp.Window {
				return err
			}
			d, addr = waDoor{s, s.WhatsApp}, *number
		default:
			return nil
		}
		shut, err := s.chatShut(ctx, person, on)
		if shut || err != nil {
			d = nil
		}
		return err
	}()
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			s.Logger.Warn("apps: where an app's word goes", "err", err)
		}
		return nil, ""
	}
	return d, addr
}

// chatShut: the person's Telegram or WhatsApp may not be used now, because
// it was quiet for long and not proved again, or their account is locked.
func (s *Server) chatShut(ctx context.Context, person uuid.UUID, channel string) (shut bool, err error) {
	err = s.Store.Pool.QueryRow(ctx, `SELECT taskiem_binding_dormant($2, $1) OR taskiem_account_locked($1)`, person, channel).Scan(&shut)
	return shut, err
}

// chatLater sends a card that came later, or ended on a page, to the chat
// the person uses the app in.
func (s *Server) chatLater(ctx context.Context, who appWho, tenant uuid.UUID, m TaskiemMessage, news string) {
	d, addr := s.chatWhere(ctx, who.person, tenant)
	if d == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithValue(ctx, talkKey{}, d.name()), 30*time.Second)
	defer cancel()
	p := youPrincipal(&Principal{UserID: who.person, AuthMethod: d.name()}, who.space)
	if err := d.card(ctx, addr, p, s.chooseLang(ctx, uuid.Nil, addr, "").Tag, m, news); err != nil {
		s.Logger.Warn("apps: a later card was not sent", "on", d.name(), "err", err)
	}
}

// chatRequestLater is chatLater for a request whose card is in the
// person's Taskiem chat already, and says by itself what became of it: the
// chat is sent that card, as it stands now.
func (s *Server) chatRequestLater(ctx context.Context, person, tenant, request uuid.UUID, news string) {
	d, _ := s.chatWhere(ctx, person, tenant)
	if d == nil {
		return
	}
	space, err := s.moneySpaceOf(ctx, person)
	if err != nil || space == uuid.Nil {
		return
	}
	p := youPrincipal(&Principal{UserID: person, AuthMethod: d.name()}, space)
	m, err := s.requestCard(ctx, p, request)
	if err != nil || m == nil {
		if err != nil {
			s.Logger.Warn("apps: finding a request's card", "err", err)
		}
		return
	}
	got, _, err := s.keptAppCard(ctx, p, m.ID.String())
	if err != nil {
		return
	}
	s.chatLater(ctx, appWho{person: person, space: space}, tenant, got, news)
}

// requestCard is the latest card of a request in the person's chat, among
// their last ones; nil when it is not there.
func (s *Server) requestCard(ctx context.Context, p *Principal, request uuid.UUID) (*TaskiemMessage, error) {
	return s.lastAppCard(ctx, p, func(c appCard) bool { return c.Request != nil && *c.Request == request })
}

// lastAppCard is the latest card like that among the person's last ones.
func (s *Server) lastAppCard(ctx context.Context, p *Principal, like func(appCard) bool) (*TaskiemMessage, error) {
	var out *TaskiemMessage
	err := s.tenantTx(ctx, p.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+taskiemCols+` FROM chat_history WHERE tenant_id = $1 AND user_id = $2 AND kind = 'app' AND expires_at > now() ORDER BY created_at DESC, id DESC LIMIT 60`, p.TenantID, p.UserID)
		if err != nil {
			return err
		}
		got, err := s.taskiemRowsTx(ctx, tx, p, rows)
		for i := range got {
			if c, ok := readAppCard(got[i]); ok && like(c) {
				out = &got[i]
				break
			}
		}
		return err
	})
	return out, err
}

// youWords reports whether what was written is for You though the person is
// in a business: an app's word, or the name of one they added, which is
// given too. text is what they wrote.
func (s *Server) youWords(ctx context.Context, c *chat, user uuid.UUID, text string) (bool, *personApp, error) {
	handle, _, slash := bizapps.ReadHandle(text)
	if !slash {
		handle, _, _ = strings.Cut(text, " ")
		handle = lang.Fold(strings.Trim(handle, ".,!?:;"))
		if len(handle) < 3 {
			return false, nil, nil
		}
	}
	apps, err := s.personApps(ctx, user)
	if err != nil {
		return false, nil, err
	}
	at := slices.IndexFunc(apps, func(a personApp) bool { return a.Handle == handle })
	mine := at >= 0
	switch {
	case slash && !mine:
		// Not one of theirs: a tool of their business has the word first.
		if len(c.tenants) > 0 {
			if tool, err := s.chatToolWord(ctx, c, user, handle); tool || err != nil {
				return false, nil, err
			}
		}
		if _, err := s.lookForApp(ctx, user, handle); errors.Is(err, errNoApp) {
			return false, nil, nil
		} else if err != nil {
			return false, nil, err
		}
	case !slash && !mine:
		return false, nil, nil
	case !slash:
		// A name alone may answer what the business just asked.
		if busy, err := s.chatBusy(ctx, c, user); busy || err != nil {
			return false, nil, err
		}
	}
	if mine {
		return true, &apps[at], nil
	}
	return true, nil, nil
}

// --- an app card, for a chat that cannot draw Taskiem's own ---

func readAppCard(m TaskiemMessage) (appCard, bool) {
	var c appCard
	if m.Kind != "app" || m.Text == pii.Erased || json.Unmarshal([]byte(m.Text), &c) != nil {
		return c, false
	}
	return c, true
}

// companyButtons are the buttons the company put on the card itself.
func (c *appCard) companyButtons() []bizapps.Button {
	if c.Answer != nil {
		return c.Answer.Buttons
	}
	return c.Buttons
}

// doorCard is one card being put in another chat app; a is nil for an app
// that is not the person's (any more).
type doorCard struct {
	s *Server
	p *Principal
	l lang.Tag
	m TaskiemMessage
	c *appCard
	a *personApp
}

func (k *doorCard) t(id string, kv ...string) string { return tr(k.l, id, kv...) }

// home: it is the app's home card.
func (k *doorCard) home() bool {
	return k.c.View == "answer" && k.a != nil && k.a.Doc.Home != nil && k.a.Doc.Home.Command == k.c.Command
}

// picture is the card drawn, nil when it is better said in words.
func (k *doorCard) picture(ctx context.Context) ([]byte, error) {
	c := k.c
	x := appcard.Card{Name: c.Name, Colour: c.Colour, Answer: c.Answer}
	if !k.home() {
		x.Line = c.Title
	}
	switch c.View {
	case "answer", "told":
	case "confirm":
		if c.Answer == nil {
			x.Pairs = c.Pairs
		}
	case "pay":
		if c.Pay == nil {
			return nil, nil
		}
		x.Amount, x.For = invoicing.Naira(c.Pay.AmountKobo), c.Pay.For
		switch c.State {
		case "asked":
		case "paid":
			x.Stamp, x.Tone = k.t("tg.app.paid"), "good"
		default:
			return nil, nil // how it stands is said
		}
	case "agree", "repeat":
		if !k.agreePicture(&x) {
			return nil, nil
		}
	default:
		return nil, nil
	}
	if c.Answer != nil && c.Answer.Photo != nil && c.Answer.Photo.Token != "" {
		got, err := k.s.appPhotoOf(ctx, k.p.UserID, c.Answer.Photo.Token)
		if err == nil {
			x.Photo, _, err = image.Decode(bytes.NewReader(got.Big))
		}
		if err != nil {
			k.s.Logger.Info("apps: a card is sent without its photo", "err", err)
		}
	}
	png, err := x.PNG()
	if errors.Is(err, appcard.ErrWords) {
		return nil, nil
	}
	return png, err
}

// caption is what a picture is about, for who does not see it.
func (k *doorCard) caption() string {
	c := k.c
	if c.View == "pay" && c.Pay != nil {
		out := whatsapp.SafeText(invoicing.Naira(c.Pay.AmountKobo) + " · " + c.Pay.For)
		if c.Slow {
			out += "\n" + k.t("tg.app.slow_pay", "name", whatsapp.SafeText(c.Name))
		}
		return out
	}
	if c.Agree != nil && (c.View == "agree" || c.View == "repeat" && c.Repeat != nil) {
		return k.agreeCaption()
	}
	if c.Slow {
		return k.t("tg.app.slow")
	}
	if c.Answer == nil || k.home() {
		return ""
	}
	out := []string{}
	for _, w := range []string{c.Answer.Title, c.Answer.Sub} {
		if w != "" {
			out = append(out, w)
		}
	}
	return whatsapp.SafeText(strings.Join(out, " · "))
}

// words is the whole card in words, for one with no picture.
func (k *doorCard) words() string {
	c := k.c
	name := whatsapp.SafeText(c.Name)
	plain := func() string {
		return whatsapp.SafeText(strings.TrimSpace(strings.TrimPrefix(c.inWords(), c.Name+"\n")))
	}
	switch c.View {
	case "form":
		return cmp.Or(whatsapp.SafeText(c.Note), k.t("tg.app.form"))
	case "add":
		about, by := "", ""
		if c.App != nil {
			about, by = whatsapp.SafeText(c.App.About), whatsapp.SafeText(c.App.Company)
		}
		return k.t("tg.app.add", "about", about, "company", by, "name", name)
	case "remove":
		return k.t("tg.app.remove", "name", name)
	case "pin":
		return k.t("tg.app.pin", "name", name)
	case "link":
		return k.t("tg.app.link", "name", name)
	case "code":
		return k.t("tg.app.code", "name", name)
	case "pick":
		return k.t("tg.app.pick", "name", name)
	case "ask":
		if c.State == "" && c.Ask != nil || c.State == "needs" && c.Ask != nil {
			return whatsapp.SafeText(c.Ask.Text)
		}
		return k.t("tg.app.over")
	case "confirm":
		if c.Answer != nil {
			return whatsapp.SafeText(c.Answer.Words())
		}
		return whatsapp.SafeText(c.Title)
	case "told":
		return whatsapp.SafeText(c.Answer.Words())
	case "pay":
		if c.State == "asked" {
			out := k.t("tg.app.asks_pay", "amount", invoicing.Naira(c.Pay.AmountKobo), "for", whatsapp.SafeText(c.Pay.For), "name", name)
			if c.Slow {
				out += "\n" + k.t("tg.app.slow_pay", "name", name)
			}
			return out
		}
	case "agree", "repeat":
		out := slices.DeleteFunc(c.agreeWords(), func(w string) bool { return w == agreeUpdate })
		return whatsapp.SafeText(strings.Join(out, "\n"))
	case "help":
		out := []string{plainHelp(c.Help)}
		if out[0] == "" {
			out = nil
		}
		return strings.TrimSpace(strings.Join(append(out, k.t("tg.app.help", "name", name)), "\n"))
	}
	return plain()
}

func plainHelp(h *bizapps.Help) string {
	if h == nil {
		return ""
	}
	var out []string
	for _, w := range []string{h.Phone, h.Email, h.Hours} {
		if w != "" {
			out = append(out, w)
		}
	}
	return whatsapp.SafeText(strings.Join(out, "\n"))
}

// fills reports whether pressing a button would ask for a form first. One
// that cannot be told is pressed, and says so itself.
func (k *doorCard) fills(ctx context.Context, token string) bool {
	b, a, err := k.s.appButtonOf(ctx, k.p.UserID, token)
	if err != nil {
		return false
	}
	cm, ok := a.Doc.Command(b.Command)
	if !ok {
		return false
	}
	j := &appJob{cmd: cm, input: b.Input}
	if j.input == nil {
		j.input = map[string]any{}
	}
	if err := k.s.appDoorTx(ctx, k.p.UserID, a.Tenant, "app.look", nil, func(tx pgx.Tx) error { return k.s.appFormTx(ctx, tx, a, j) }); err != nil {
		return false
	}
	return len(j.probs) > 0
}
