package api

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/telegram"
	"github.com/israel-duff/taskiem/engine/wd"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// You on Telegram (docs/spec/business-apps.md §6.7): the person's own
// Taskiem chat, spoken from the bot. Someone in no business has it whole;
// someone in a business reaches it with an app's word ("/gorro", or an
// app they added, by name), since the rest of what they write is for the
// business. Both read the same history as the Taskiem chat on You, and run
// the same code: only how an app's card is drawn differs
// (telegram_cards.go), and what needs a form or a PIN opens a page inside
// Telegram (telegram_pages.go).

const (
	// tgAppPrefix starts the payload of an app card's button.
	tgAppPrefix = "ap:"
	// tgYouPrefix starts the payload of any other button of You, so that it
	// comes back to You and not to a business.
	tgYouPrefix = "ty:"
)

// tgTalkKey marks what is done from the bot's chat.
type tgTalkKey struct{}

// appOn is where the person is using an app: "telegram", its chat or its
// pages, or "app".
func appOn(ctx context.Context) string {
	if ctx.Value(tgTalkKey{}) != nil {
		return "telegram"
	}
	if p := principalFrom(ctx); p != nil && p.AuthMethod == miniAppMethod {
		return "telegram"
	}
	return "app"
}

// tgYouChannel is the bot as You speaks through it.
type tgYouChannel struct{ *telegram.Platform }

var _ chatChannel = tgYouChannel{}

// Prefix: there is no business to name.
func (tgYouChannel) Prefix(string) string { return "" }

func (y tgYouChannel) Send(ctx context.Context, addr string, m whatsapp.Message) (string, error) {
	m.Buttons = slices.Clone(m.Buttons)
	for i := range m.Buttons {
		m.Buttons[i].ID = tgYouPrefix + m.Buttons[i].ID
	}
	return y.Platform.Send(ctx, addr, m)
}

// tgRaw is what was typed, a command's "@bot" taken off.
func tgRaw(text, bot string) string {
	word, rest, _ := strings.Cut(text, " ")
	if !strings.HasPrefix(word, "/") {
		return text
	}
	return strings.TrimSpace(strings.TrimSuffix(word, "@"+bot) + " " + rest)
}

// tgYou takes what a linked person writes or taps for You whoever they
// are: false leaves the message to their business.
func (s *Server) tgYou(ctx context.Context, c *chat, user uuid.UUID) (bool, error) {
	tg, ok := c.ch.(*telegram.Platform)
	if !ok {
		return false, nil
	}
	if done, err := s.pinGuard(ctx, c, tg, user); done || err != nil {
		return true, err
	}
	switch {
	case strings.HasPrefix(c.in.Reply, tgAppPrefix):
		return true, s.tgPress(ctx, c, tg, user, strings.TrimPrefix(c.in.Reply, tgAppPrefix))
	case strings.HasPrefix(c.in.Reply, tgYouPrefix):
		c.in.Reply = strings.TrimPrefix(c.in.Reply, tgYouPrefix)
		return true, s.tgTalk(ctx, c, tg, user)
	case c.in.Type != "text" || c.in.Reply != "":
		return false, nil
	}
	if strings.EqualFold(c.raw, "/apps") {
		return true, s.tgHello(ctx, tg, c.addr, user, c.lang.Tag, false)
	}
	handle, _, slash := bizapps.ReadHandle(c.raw)
	if len(c.tenants) == 0 {
		return false, nil // all of it is You's, once an invitation or a sign-up is not (tgTalkAll)
	}
	if !slash {
		handle, _, _ = strings.Cut(c.raw, " ")
		handle = lang.Fold(strings.Trim(handle, ".,!?:;"))
		if len(handle) < 3 {
			return false, nil
		}
	}
	apps, err := s.personApps(ctx, user)
	if err != nil {
		return true, err
	}
	mine := slices.ContainsFunc(apps, func(a personApp) bool { return a.Handle == handle })
	switch {
	case slash && !mine:
		// Not one of theirs: a tool of their business has the word first.
		if tool, err := s.tgToolWord(ctx, c, user, handle); tool || err != nil {
			return false, err
		}
		if _, err := s.lookForApp(ctx, user, handle); errors.Is(err, errNoApp) {
			return false, nil
		} else if err != nil {
			return true, s.tgSorry(ctx, c, err)
		}
	case !slash && !mine:
		return false, nil
	case !slash:
		// A name alone may answer what the business just asked.
		if busy, err := s.tgBusy(ctx, c, user); busy || err != nil {
			return false, err
		}
	}
	c.in.Text = c.raw
	return true, s.tgTalk(ctx, c, tg, user)
}

// tgToolWord reports whether a word starts a tool of the business the
// person is speaking to.
func (s *Server) tgToolWord(ctx context.Context, c *chat, user uuid.UUID, word string) (bool, error) {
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

// tgBusy reports whether something is being asked of the person in this
// chat, by a business or by You.
func (s *Server) tgBusy(ctx context.Context, c *chat, user uuid.UUID) (bool, error) {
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

// tgSorry says why something was refused; anything else is the caller's.
func (s *Server) tgSorry(ctx context.Context, c *chat, err error) error {
	var se customerSendErr
	if errors.As(err, &se) {
		return s.waSay(ctx, c.ch, c.addr, "", se.msg)
	}
	return err
}

// tgPrincipal is the person as the owner of their money space.
func (s *Server) tgPrincipal(ctx context.Context, user uuid.UUID) (*Principal, error) {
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
	p := youPrincipal(&Principal{UserID: user, AuthMethod: "telegram"}, space)
	if status != "active" {
		p.youHeld = youSpaceStatus(status)
	}
	return p, nil
}

// tgTalk hands a message to the person's Taskiem chat on You, and sends
// what it answers: words as it says them, an app's card drawn.
func (s *Server) tgTalk(ctx context.Context, c *chat, tg *telegram.Platform, user uuid.UUID) error {
	if c.in.Image != nil || c.in.Document != nil || c.in.Location != "" {
		return s.waSay(ctx, tg, c.addr, "", c.t("tg.you.words_only"))
	}
	p, err := s.tgPrincipal(ctx, user)
	if err != nil {
		return err
	}
	s.chatHooks()
	live := &webLive{user: user}
	ctx = context.WithValue(context.WithValue(ctx, tgTalkKey{}, true), webLiveKey{}, live)
	if err := s.converseYou(ctx, &chat{ch: tgYouChannel{tg}, addr: c.addr, in: c.in, raw: c.raw, msgID: c.msgID}, p); err != nil {
		return err
	}
	live.mu.Lock()
	said := slices.Clone(live.msgs)
	live.mu.Unlock()
	for _, m := range said {
		if m.Kind != "app" {
			continue
		}
		if err := s.tgCard(ctx, tg, c.addr, p, c.lang.Tag, m, ""); err != nil {
			return err
		}
	}
	return nil
}

// tgTalkAll is a linked person in no business: all of what they say is
// You's.
func (s *Server) tgTalkAll(ctx context.Context, c *chat, tg *telegram.Platform, user uuid.UUID) error {
	if c.start {
		s.tgMenu(ctx, tg, c.addr, c.lang.Tag)
		return s.tgHello(ctx, tg, c.addr, user, c.lang.Tag, false)
	}
	if _, _, slash := bizapps.ReadHandle(c.raw); slash || strings.HasPrefix(c.raw, "/smarto") {
		c.in.Text = c.raw
	}
	return s.tgTalk(ctx, c, tg, user)
}

// tgHello greets a person with the apps they have, each a tap away. first
// is right after they were linked: the chat's menu button is set too.
func (s *Server) tgHello(ctx context.Context, tg *telegram.Platform, addr string, user uuid.UUID, l lang.Tag, first bool) error {
	apps, err := s.personApps(ctx, user)
	if err != nil {
		return err
	}
	apps = slices.DeleteFunc(apps, func(a personApp) bool { return a.Status != "live" })
	name := ""
	if err := db.InPersonTx(ctx, s.Store.Pool, user, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, user).Scan(&name)
	}); err != nil {
		return err
	}
	name, _, _ = strings.Cut(whatsapp.SafeText(strings.TrimSpace(name)), " ")
	if first {
		s.tgMenu(ctx, tg, addr, l)
	}
	id := "tg.you.apps"
	switch {
	case len(apps) == 0:
		id = "tg.you.no_apps"
	case len(apps) == 1:
		id = "tg.you.one_app"
	}
	words := tr(l, id, "count", strconv.Itoa(len(apps)))
	if first {
		words = tr(l, "tg.you.hello", "name", name) + " " + words
	}
	var rows [][]telegram.InlineButton
	for i, a := range apps[:min(len(apps), 12)] {
		if i%3 == 0 {
			rows = append(rows, nil)
		}
		n := len(rows) - 1
		rows[n] = append(rows[n], telegram.InlineButton{Text: cutRunes(a.Doc.Name, 30), Data: tgAppPrefix + "h:" + a.Handle})
	}
	if u := s.tgPage("/tg/apps?find=1"); u != "" {
		rows = append(rows, []telegram.InlineButton{{Text: tr(l, "tg.you.find"), URL: u, WebApp: true}})
	}
	return tg.SendCard(ctx, addr, nil, words, rows)
}

// tgMenu has the button beside the typing box open Taskiem's page.
func (s *Server) tgMenu(ctx context.Context, tg *telegram.Platform, addr string, l lang.Tag) {
	id, ok := telegram.ParseAddress(addr)
	u := s.tgPage("/tg/apps")
	if !ok || u == "" {
		return
	}
	if err := tg.Client.SetMenuButton(ctx, id, tr(l, "tg.you.open"), u); err != nil {
		s.Logger.Warn("telegram: setting the menu button", "err", err)
	}
}

// tgPage is a page that opens inside Telegram, "" on a server with no
// address of its own: Telegram opens https pages only.
func (s *Server) tgPage(path string) string {
	if !strings.HasPrefix(s.PublicURL, "https://") {
		return ""
	}
	return s.payrollURL(path)
}

// --- a PIN typed in the chat ---

// A PIN is never written in a chat: Taskiem's and a company's are entered
// on a page (§6.7). One written by mistake is deleted from the chat, kept
// nowhere, and not tried.
var (
	// The word before "pin", when there is one, is whose it is.
	pinNamed = regexp.MustCompile(`(?i)^\s*(?:(?:my|the|na|here is|here's)\s+)*(?:/?([\p{L}0-9]+)\s+)?pin\s*(?:is|na|:|=|-)?\s*[0-9]{4,6}\s*[.!]?\s*$`)
	pinAlone = regexp.MustCompile(`^\s*[0-9]{4,6}\s*$`)
)

func (s *Server) pinGuard(ctx context.Context, c *chat, tg *telegram.Platform, user uuid.UUID) (bool, error) {
	if c.in.Type != "text" || c.in.Reply != "" {
		return false, nil
	}
	named := false
	if m := pinNamed.FindStringSubmatch(c.raw); m != nil {
		// "safety pin 2000" is something sold.
		if whose := lang.Fold(m[1]); whose == "" || whose == "taskiem" || whose == "my" {
			named = true
		} else if apps, err := s.personApps(ctx, user); err != nil {
			return false, err
		} else {
			named = slices.ContainsFunc(apps, func(a personApp) bool { return a.Handle == whose || lang.Fold(a.Doc.Name) == whose })
		}
	}
	if !named {
		if !pinAlone.MatchString(c.raw) {
			return false, nil
		}
		// A number alone: only when nothing asked for a number, and a PIN is
		// what the person was last asked for.
		if busy, err := s.tgBusy(ctx, c, user); busy || err != nil {
			return false, err
		}
		if waits, err := s.pinWaits(ctx, user); !waits || err != nil {
			return false, err
		}
	}
	id, _ := telegram.ParseAddress(c.addr)
	words := "tg.pin_typed"
	if err := tg.Client.DeleteMessage(ctx, id, c.msgID); err != nil {
		s.Logger.Warn("telegram: a typed PIN could not be deleted", "err", err)
		words = "tg.pin_typed_left"
	}
	return true, s.waSay(unkept(ctx), tg, c.addr, "", c.t(words))
}

// pinWaits reports whether a page that asks for a PIN waits for the
// person: a company's PIN, or a payment to say yes to.
func (s *Server) pinWaits(ctx context.Context, user uuid.UUID) (bool, error) {
	type need struct {
		tenant uuid.UUID
		env    map[string]any
	}
	var needs []need
	pays := false
	if err := db.InPersonTx(ctx, s.Store.Pool, user, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app_payments WHERE person_id = $1 AND state = 'asked' AND until > now())`, user).Scan(&pays); err != nil || pays {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT tenant_id, needs FROM app_requests WHERE person_id = $1 AND state = 'needs' AND needs_at > now() - $2::interval`, user, appAskFor.String())
		if err != nil {
			return err
		}
		needs, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (need, error) {
			var n need
			return n, r.Scan(&n.tenant, &n.env)
		})
		return err
	}); err != nil || pays {
		return pays, err
	}
	for _, n := range needs {
		var x appNeeds
		if err := s.appDoorTx(ctx, user, n.tenant, "app.look", nil, func(tx pgx.Tx) error {
			s.openSealed(ctx, tx, n.tenant, n.env, &x)
			return nil
		}); err != nil {
			return false, err
		}
		if x.Pin != nil {
			return true, nil
		}
	}
	space, err := s.moneySpaceOf(ctx, user)
	if err != nil || space == uuid.Nil {
		return false, err
	}
	err = s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM payments WHERE status = 'prepared' AND created_at > now() - $1::interval)`, (15 * time.Minute).String()).Scan(&pays)
	})
	return pays, err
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

// tgPress is a button of an app's card, by its payload. Each is checked as
// a press in the app is: the payload only names what was shown.
func (s *Server) tgPress(ctx context.Context, c *chat, tg *telegram.Platform, user uuid.UUID, payload string) error {
	op, rest, _ := strings.Cut(payload, ":")
	if op == "h" {
		c.in.Type, c.in.Reply, c.in.Text = "text", "", "/"+rest
		return s.tgTalk(ctx, c, tg, user)
	}
	p, err := s.tgPrincipal(ctx, user)
	if err != nil {
		return err
	}
	ctx = context.WithValue(ctx, tgTalkKey{}, true)
	who := appWho{person: user, space: p.TenantID, lang: c.lang.Tag}
	card, err := s.tgPressed(ctx, c, tg, p, who, op, rest)
	if err != nil || card == nil {
		return s.tgSorry(ctx, c, err)
	}
	m, err := s.keepAppCard(ctx, who, *card)
	if err != nil {
		return err
	}
	return s.tgCard(ctx, tg, c.addr, p, c.lang.Tag, m, "")
}

// tgPressed does what a button says; no card when it was answered here.
func (s *Server) tgPressed(ctx context.Context, c *chat, tg *telegram.Platform, p *Principal, who appWho, op, rest string) (*appCard, error) {
	give := func(card appCard, err error) (*appCard, error) {
		if err != nil {
			return nil, err
		}
		return &card, nil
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
		return nil, s.waSay(ctx, tg, c.addr, "", c.t("tg.app.stopped"))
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
	case "l": // as it stands now
		return nil, s.tgCard(ctx, tg, c.addr, p, c.lang.Tag, m, "")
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
	case "p":
		bs := k.companyButtons()
		if at < 0 || at >= len(bs) || bs[at].Call == "" {
			return nil, errAppRequestGone
		}
		chat, _ := telegram.ParseAddress(c.addr)
		return nil, tg.Client.SendContact(ctx, chat, bs[at].Call, k.Name)
	}
	return nil, customerSendErr{http.StatusNotFound, c.t("tg.button_expired")}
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
