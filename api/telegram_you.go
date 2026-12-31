package api

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/telegram"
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

// tgYouChannel is the bot as You speaks through it.
type tgYouChannel struct{ *telegram.Platform }

var _ chatChannel = tgYouChannel{}

// Prefix: there is no business to name.
func (tgYouChannel) Prefix(string) string { return "" }

func (y tgYouChannel) Send(ctx context.Context, addr string, m whatsapp.Message) (string, error) {
	m.Buttons = slices.Clone(m.Buttons)
	for i := range m.Buttons {
		m.Buttons[i].ID = youPrefix + m.Buttons[i].ID
	}
	return y.Platform.Send(ctx, addr, m)
}

// tgDoor is the bot as a place to use You from.
type tgDoor struct {
	s  *Server
	tg *telegram.Platform
}

func (tgDoor) name() string        { return "telegram" }
func (d tgDoor) talk() chatChannel { return tgYouChannel{d.tg} }

func (d tgDoor) card(ctx context.Context, addr string, p *Principal, l lang.Tag, m TaskiemMessage, news string) error {
	return d.s.tgCard(ctx, d.tg, addr, p, l, m, news)
}

// press: a company's phone number is sent as a contact, to call.
func (d tgDoor) press(ctx context.Context, c *chat, p *Principal, _ appWho, op, rest string) (bool, *appCard, error) {
	if op != "p" {
		return false, nil, nil
	}
	b, k, err := d.s.keptButton(ctx, p, rest)
	if err != nil || b.Call == "" {
		return true, nil, cmp.Or(err, error(errAppRequestGone))
	}
	chat, _ := telegram.ParseAddress(c.addr)
	return true, nil, d.tg.Client.SendContact(ctx, chat, b.Call, k.Name)
}

func (d tgDoor) typedPIN(ctx context.Context, c *chat, _ uuid.UUID) error {
	id, _ := telegram.ParseAddress(c.addr)
	words := "tg.pin_typed"
	if err := d.tg.Client.DeleteMessage(ctx, id, c.msgID); err != nil {
		d.s.Logger.Warn("telegram: a typed PIN could not be deleted", "err", err)
		words = "tg.pin_typed_left"
	}
	return d.s.waSay(unkept(ctx), d.tg, c.addr, "", c.t(words))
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
	d := tgDoor{s, tg}
	if done, err := s.pinGuard(ctx, c, d, user); done || err != nil {
		return true, err
	}
	switch {
	case strings.HasPrefix(c.in.Reply, appPrefix):
		return true, s.youPress(ctx, c, d, user, strings.TrimPrefix(c.in.Reply, appPrefix))
	case strings.HasPrefix(c.in.Reply, youPrefix):
		c.in.Reply = strings.TrimPrefix(c.in.Reply, youPrefix)
		return true, s.youTalk(ctx, c, d, user)
	case c.in.Type != "text" || c.in.Reply != "":
		return false, nil
	}
	if strings.EqualFold(c.raw, "/apps") {
		return true, s.tgHello(ctx, tg, c.addr, user, c.lang.Tag, false)
	}
	if len(c.tenants) == 0 {
		return false, nil // all of it is You's, once an invitation or a sign-up is not (tgTalkAll)
	}
	if yours, _, err := s.youWords(ctx, c, user, c.raw); err != nil {
		return true, s.chatSorry(ctx, c, err)
	} else if !yours {
		return false, nil
	}
	c.in.Text = c.raw
	return true, s.youTalk(ctx, c, d, user)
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
	return s.youTalk(ctx, c, tgDoor{s, tg}, user)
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
		rows[n] = append(rows[n], telegram.InlineButton{Text: cutRunes(a.Doc.Name, 30), Data: appPrefix + "h:" + a.Handle})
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
