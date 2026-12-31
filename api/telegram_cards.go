package api

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"image"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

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
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// A business app's card on Telegram (docs/spec/business-apps.md §6.7): the
// picture Taskiem draws of the company's facts (engine/appcard), the
// company's name under it, and its buttons. What is answered by a tap is a
// button of the chat; what needs a form, a PIN or a payment opens a page
// inside Telegram. A card with nothing to draw is said in words.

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

// tgCard sends a card of the person's Taskiem chat to their Telegram.
// news, when it was not they who asked just now, is what is said of it
// ("tg.app.answered"): others see phones, so words alone then wait for a
// tap, and a picture says only whose it is.
func (s *Server) tgCard(ctx context.Context, tg *telegram.Platform, addr string, p *Principal, l lang.Tag, m TaskiemMessage, news string) error {
	c, ok := readAppCard(m)
	if !ok {
		return nil
	}
	a, err := s.addedApp(ctx, p.UserID, c.Handle)
	if err != nil && !errors.Is(err, errAppNotAdded) {
		return err
	}
	k := tgCardOf{s: s, p: p, l: l, m: m, c: &c, a: a}
	picture, err := k.picture(ctx)
	if err != nil {
		return err
	}
	head := "*" + whatsapp.SafeText(c.Name) + "*"
	rows := k.rows(ctx)
	switch {
	case picture == nil && news != "":
		return tg.SendCard(ctx, addr, nil, tr(l, news, "name", whatsapp.SafeText(c.Name)), [][]telegram.InlineButton{{{Text: tr(l, "tg.app.show"), Data: tgAppPrefix + "l:" + m.ID.String()}}})
	case picture == nil:
		return tg.SendCard(ctx, addr, nil, head+"\n"+k.words(), rows)
	case news != "":
		head = tr(l, news, "name", whatsapp.SafeText(c.Name))
	case a != nil && a.CheckedAt != nil:
		head += " · " + tr(l, "tg.app.checked")
	}
	if news == "" {
		if line := k.caption(); line != "" {
			head += "\n" + cutRunes(line, 700)
		}
	}
	return tg.SendCard(ctx, addr, picture, head, rows)
}

// tgCardOf is one card being put in the chat; a is nil for an app that is
// not the person's (any more).
type tgCardOf struct {
	s *Server
	p *Principal
	l lang.Tag
	m TaskiemMessage
	c *appCard
	a *personApp
}

func (k *tgCardOf) t(id string, kv ...string) string { return tr(k.l, id, kv...) }

// home: it is the app's home card.
func (k *tgCardOf) home() bool {
	return k.c.View == "answer" && k.a != nil && k.a.Doc.Home != nil && k.a.Doc.Home.Command == k.c.Command
}

// picture is the card drawn, nil when it is better said in words.
func (k *tgCardOf) picture(ctx context.Context) ([]byte, error) {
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
	default:
		return nil, nil
	}
	if c.Answer != nil && c.Answer.Photo != nil && c.Answer.Photo.Token != "" {
		got, err := k.s.appPhotoOf(ctx, k.p.UserID, c.Answer.Photo.Token)
		if err == nil {
			x.Photo, _, err = image.Decode(bytes.NewReader(got.Big))
		}
		if err != nil {
			k.s.Logger.Info("telegram: a card is sent without its photo", "err", err)
		}
	}
	png, err := x.PNG()
	if errors.Is(err, appcard.ErrWords) {
		return nil, nil
	}
	return png, err
}

// caption is what a picture is about, for who does not see it.
func (k *tgCardOf) caption() string {
	c := k.c
	if c.View == "pay" && c.Pay != nil {
		return whatsapp.SafeText(invoicing.Naira(c.Pay.AmountKobo) + " · " + c.Pay.For)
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
func (k *tgCardOf) words() string {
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
			return k.t("tg.app.asks_pay", "amount", invoicing.Naira(c.Pay.AmountKobo), "for", whatsapp.SafeText(c.Pay.For), "name", name)
		}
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

// page is a button that opens a page inside Telegram; no button where
// Telegram cannot open one.
func (k *tgCardOf) page(words, path string) []telegram.InlineButton {
	u := k.s.tgPage(path)
	if u == "" {
		return nil
	}
	return []telegram.InlineButton{{Text: words, URL: u, WebApp: true}}
}

func (k *tgCardOf) tap(words, payload string) telegram.InlineButton {
	return telegram.InlineButton{Text: words, Data: tgAppPrefix + payload}
}

// here is the page of this very card: the app's own, when the card was not
// kept (it is Telegram's alone, told later).
func (k *tgCardOf) here() string {
	if k.m.ID == uuid.Nil {
		return "/tg/app/" + k.c.Handle
	}
	return "/tg/card/" + k.m.ID.String()
}

// rows are the card's buttons.
func (k *tgCardOf) rows(ctx context.Context) [][]telegram.InlineButton {
	c := k.c
	req := ""
	if c.Request != nil {
		req = c.Request.String()
	}
	open := c.State == "" || c.State == "needs" || c.State == "asking" || c.State == "asked"
	switch c.View {
	case "answer", "sorry":
		out := k.company(ctx, true)
		if x := c.Answer; x != nil && (x.Open || len(x.Rows) > 6 || cardRowButtons(x)) {
			out = append(out, k.page(k.t("tg.app.see"), k.here()))
		}
		if k.home() {
			out = append(out, k.page(k.t("tg.app.open", "name", cutRunes(c.Name, 40)), "/tg/app/"+c.Handle))
		}
		return out
	case "form":
		return [][]telegram.InlineButton{k.page(k.t("tg.app.fill"), k.here())}
	case "add":
		return [][]telegram.InlineButton{k.page(k.t("tg.app.add_button", "name", cutRunes(c.Name, 40)), k.here())}
	case "pin":
		if !open {
			return nil
		}
		return [][]telegram.InlineButton{k.page(k.t("tg.app.pin_button"), k.here()), {k.tap(k.t("tg.app.no"), "n:"+req)}}
	case "link":
		return [][]telegram.InlineButton{k.page(k.t("tg.app.link_button"), k.here())}
	case "code":
		return [][]telegram.InlineButton{k.page(k.t("tg.app.code_button"), k.here())}
	case "confirm":
		if !open {
			return nil
		}
		return [][]telegram.InlineButton{{k.tap(k.t("tg.app.yes"), "y:"+req), k.tap(k.t("tg.app.no"), "n:"+req)}}
	case "unknown":
		if c.State == "lost" {
			return nil
		}
		return [][]telegram.InlineButton{{k.tap(k.t("tg.app.again"), "y:"+req)}}
	case "waiting":
		row := []telegram.InlineButton{k.tap(k.t("tg.app.look"), "l:"+k.m.ID.String())}
		if c.Stop != "" {
			row = append(row, k.tap(cutRunes(c.Stop, 40), "n:"+req))
		}
		return [][]telegram.InlineButton{row}
	case "pay":
		switch c.State {
		case "asked":
			return [][]telegram.InlineButton{k.page(k.t("tg.app.pay", "amount", invoicing.Naira(c.Pay.AmountKobo)), k.here()), {k.tap(k.t("tg.app.not_now"), "n:"+req)}}
		case "paid":
			out := k.company(ctx, false)
			if k.m.ID != uuid.Nil {
				out = append(out, k.page(k.t("tg.app.receipt"), k.here()))
			}
			return out
		}
		return [][]telegram.InlineButton{{k.tap(k.t("tg.app.look"), "l:"+k.m.ID.String())}}
	case "pick":
		var out [][]telegram.InlineButton
		for i, o := range c.Options[:min(len(c.Options), 12)] {
			b := k.tap(cutRunes(o.Title, 40), "o:"+k.m.ID.String()+":"+strconv.Itoa(i))
			out = append(out, []telegram.InlineButton{b})
		}
		return pairUp(out)
	case "ask":
		if !open || c.Ask == nil {
			return nil
		}
		if n := len(c.Ask.Choices); n == 0 || n > 8 {
			return [][]telegram.InlineButton{k.page(k.t("tg.app.answer"), k.here())}
		}
		var out [][]telegram.InlineButton
		for i, x := range c.Ask.Choices {
			out = append(out, []telegram.InlineButton{k.tap(cutRunes(x.Label, 40), "c:"+k.m.ID.String()+":"+strconv.Itoa(i))})
		}
		return pairUp(out)
	case "told":
		out := k.company(ctx, true)
		if c.Tell != nil && c.Tell.Yes != "" && c.State == "asking" {
			out = append(out, []telegram.InlineButton{k.tap(cutRunes(c.Tell.Yes, 40), "t:y:"+req), k.tap(cutRunes(c.Tell.No, 40), "t:n:"+req)})
		}
		return out
	case "help":
		return [][]telegram.InlineButton{k.page(k.t("tg.app.open", "name", cutRunes(c.Name, 40)), "/tg/app/"+c.Handle)}
	}
	return nil
}

// rowButtons: a list whose lines have buttons of their own.
func cardRowButtons(a *bizapps.Answer) bool {
	for _, r := range a.Rows {
		if r.Button != nil {
			return true
		}
	}
	return false
}

// company are the company's own buttons: one whose command needs filling in
// opens the page with its form; the others are answered in the chat.
func (k *tgCardOf) company(ctx context.Context, calls bool) [][]telegram.InlineButton {
	var out [][]telegram.InlineButton
	for i, b := range k.c.companyButtons() {
		words := cutRunes(b.Label, 40)
		switch {
		case b.Command != "" && b.Token != "":
			if k.fills(ctx, b.Token) {
				out = append(out, k.page(words, "/tg/app/"+k.c.Handle+"?b="+b.Token))
			} else {
				out = append(out, []telegram.InlineButton{k.tap(words, "b:"+b.Token)})
			}
		case b.Call != "" && calls && k.m.ID != uuid.Nil:
			out = append(out, []telegram.InlineButton{k.tap(words, "p:"+k.m.ID.String()+":"+strconv.Itoa(i))})
		case strings.HasPrefix(b.Link, "https://"):
			out = append(out, []telegram.InlineButton{{Text: words, URL: b.Link}})
		}
		// A card to share goes into Taskiem's chats: not from here.
	}
	return pairUp(out)
}

// fills reports whether pressing a button would ask for a form first. One
// that cannot be told is pressed, and says so itself.
func (k *tgCardOf) fills(ctx context.Context, token string) bool {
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

// pairUp puts two short buttons on a row.
func pairUp(rows [][]telegram.InlineButton) [][]telegram.InlineButton {
	var out [][]telegram.InlineButton
	short := func(r []telegram.InlineButton) bool { return len(r) == 1 && utf8.RuneCountInString(r[0].Text) <= 16 }
	for _, r := range rows {
		if n := len(out); len(r) == 1 && n > 0 && short(r) && short(out[n-1]) {
			out[n-1] = append(out[n-1], r[0])
			continue
		}
		if len(r) > 0 {
			out = append(out, r)
		}
	}
	return out
}

// --- what comes later, or was done on a page ---

// tgWhere is the Telegram chat an app's later word goes to: the person
// last used the app there, and it is still theirs and in use. "" when not.
func (s *Server) tgWhere(ctx context.Context, person, tenant uuid.UUID) string {
	if s.Telegram == nil {
		return ""
	}
	addr := ""
	err := func() error {
		var on string
		if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT last_on FROM person_apps WHERE person_id = $1 AND tenant_id = $2`, person, tenant).Scan(&on)
		}); err != nil || on != "telegram" {
			return err
		}
		b, err := s.Telegram.Binding(ctx, person)
		if err != nil || b.TelegramID == 0 {
			return err
		}
		if shut, err := s.tgShut(ctx, person); shut || err != nil {
			return err
		}
		addr = telegram.Address(b.TelegramID)
		return nil
	}()
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		s.Logger.Warn("telegram: where an app's word goes", "err", err)
	}
	return addr
}

// tgShut: the person's Telegram may not be used now, because it was quiet
// for long and not proved again, or their account is locked.
func (s *Server) tgShut(ctx context.Context, person uuid.UUID) (shut bool, err error) {
	err = s.Store.Pool.QueryRow(ctx, `SELECT taskiem_binding_dormant('telegram', $1) OR taskiem_account_locked($1)`, person).Scan(&shut)
	return shut, err
}

// tgLater sends a card that came later, or ended on a page, to the chat
// the person uses the app in.
func (s *Server) tgLater(ctx context.Context, who appWho, tenant uuid.UUID, m TaskiemMessage, news string) {
	addr := s.tgWhere(ctx, who.person, tenant)
	if addr == "" {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	p := youPrincipal(&Principal{UserID: who.person, AuthMethod: "telegram"}, who.space)
	if err := s.tgCard(ctx, s.Telegram, addr, p, s.chooseLang(ctx, uuid.Nil, addr, "").Tag, m, news); err != nil {
		s.Logger.Warn("telegram: a later card was not sent", "err", err)
	}
}

// tgRequestLater is tgLater for a request whose card is in the person's
// Taskiem chat already, and says by itself what became of it: the chat is
// sent that card, as it stands now.
func (s *Server) tgRequestLater(ctx context.Context, person, tenant, request uuid.UUID, news string) {
	if s.tgWhere(ctx, person, tenant) == "" {
		return
	}
	space, err := s.moneySpaceOf(ctx, person)
	if err != nil || space == uuid.Nil {
		return
	}
	p := youPrincipal(&Principal{UserID: person, AuthMethod: "telegram"}, space)
	m, err := s.requestCard(ctx, p, request)
	if err != nil || m == nil {
		if err != nil {
			s.Logger.Warn("telegram: finding a request's card", "err", err)
		}
		return
	}
	got, _, err := s.keptAppCard(ctx, p, m.ID.String())
	if err != nil {
		return
	}
	s.tgLater(ctx, appWho{person: person, space: space}, tenant, got, news)
}

// requestCard is the latest card of a request in the person's chat, among
// their last ones; nil when it is not there.
func (s *Server) requestCard(ctx context.Context, p *Principal, request uuid.UUID) (*TaskiemMessage, error) {
	var out *TaskiemMessage
	err := s.tenantTx(ctx, p.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+taskiemCols+` FROM chat_history WHERE tenant_id = $1 AND user_id = $2 AND kind = 'app' AND expires_at > now() ORDER BY created_at DESC, id DESC LIMIT 60`, p.TenantID, p.UserID)
		if err != nil {
			return err
		}
		got, err := s.taskiemRowsTx(ctx, tx, p, rows)
		for i := range got {
			if c, ok := readAppCard(got[i]); ok && c.Request != nil && *c.Request == request {
				out = &got[i]
				break
			}
		}
		return err
	})
	return out, err
}

// pageEnded sends what was finished on a page inside Telegram to the chat
// it was opened from. What was only looked at there stays there, and a
// payment is told when its company has answered it.
func (s *Server) pageEnded(ctx context.Context, who appWho, card appCard, m TaskiemMessage) {
	if p := principalFrom(ctx); p == nil || p.AuthMethod != miniAppMethod || card.Reads {
		return
	}
	switch card.View {
	case "answer", "sorry", "waiting", "unknown":
	default:
		return
	}
	s.background(ctx, "app ended on a page", func(ctx context.Context) {
		a, err := s.addedApp(ctx, who.person, card.Handle)
		if err != nil {
			return
		}
		s.tgLater(ctx, who, a.Tenant, m, "")
	})
}
