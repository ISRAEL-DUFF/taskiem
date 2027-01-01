package api

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/telegram"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// A business app's card on Telegram (docs/spec/business-apps.md §6.7): the
// picture Taskiem draws of the company's facts (engine/appcard), the
// company's name under it, and its buttons. What is answered by a tap is a
// button of the chat; what needs a form, a PIN or a payment opens a page
// inside Telegram. A card with nothing to draw is said in words.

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
	k := tgCardOf{doorCard{s: s, p: p, l: l, m: m, c: &c, a: a}}
	picture, err := k.picture(ctx)
	if err != nil {
		return err
	}
	head := "*" + whatsapp.SafeText(c.Name) + "*"
	rows := k.rows(ctx)
	switch {
	case picture == nil && news != "":
		return tg.SendCard(ctx, addr, nil, tr(l, news, "name", whatsapp.SafeText(c.Name)), [][]telegram.InlineButton{{{Text: tr(l, "tg.app.show"), Data: appPrefix + "l:" + m.ID.String()}}})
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

// tgCardOf is a card as Telegram has it.
type tgCardOf struct{ doorCard }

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
	return telegram.InlineButton{Text: words, Data: appPrefix + payload}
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
	case "agree", "repeat":
		var out [][]telegram.InlineButton
		for _, x := range k.agreeActs() {
			switch x.op {
			case actAgree, actAdd, actReceipt:
				out = append(out, k.page(x.words, k.here()))
			case actPlan:
				out = append(out, k.page(x.words, "/tg/plan/"+c.Agree.ID.String()))
			default:
				out = append(out, []telegram.InlineButton{k.tap(x.words, x.op+":"+k.m.ID.String())})
			}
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
		s.chatLater(ctx, who, a.Tenant, m, "")
	})
}
