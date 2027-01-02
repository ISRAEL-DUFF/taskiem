package api

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// A business app's card on WhatsApp (docs/spec/business-apps.md §6.7): the
// picture Taskiem draws of the company's facts, up to three buttons under
// it, and the rest behind More, a list. What needs filling in or a PIN is a
// form of WhatsApp's own (whatsapp_app_form.go); where there is none, the
// button that opens Taskiem.
//
// Every card for WhatsApp is made here, so what WhatsApp may not show is
// left out here: an app whose company did not turn WhatsApp on, anything of
// a loan or a debt, and whole account, card and identity numbers.

// waAct is something a card can be pressed for.
type waAct struct {
	id, title, about string
}

// waCardOf is a card as WhatsApp has it.
type waCardOf struct {
	doorCard
	wa   *whatsapp.Platform
	addr string
}

// forWhatsApp is the card with nothing on it that WhatsApp may not show; ok is
// false when that is the whole of it.
func (c appCard) forWhatsApp(a *personApp) (appCard, bool) {
	if a != nil {
		if cm, ok := a.Doc.Command(c.Command); ok && cm.Lends() {
			return c, false
		}
	}
	words := []string{c.Title, c.Sorry, c.Note}
	if c.Ask != nil {
		words = append(words, c.Ask.Text)
	}
	if c.Pay != nil {
		words = append(words, c.Pay.For)
	}
	if c.Pin != nil {
		words = append(words, c.Pin.For)
	}
	if c.Agree != nil {
		words = append(words, c.Agree.For)
		if c.Agree.Price != nil {
			words = append(words, c.Agree.Price.Why)
		}
	}
	for _, p := range c.Pairs {
		words = append(words, p.Label, p.Value)
	}
	if bizapps.Lends(words...) {
		return c, false
	}
	var ok bool
	if c.Answer, ok = c.Answer.ForWhatsApp(); !ok {
		return c, false
	}
	c.Last = nil
	c.Title, c.Sorry, c.Note = bizapps.HideNumbers(c.Title), bizapps.HideNumbers(c.Sorry), bizapps.HideNumbers(c.Note)
	c.Pairs = waPairs(c.Pairs)
	if c.Ask != nil {
		x := *c.Ask
		x.Text = bizapps.HideNumbers(x.Text)
		c.Ask = &x
	}
	if c.Pay != nil {
		x := *c.Pay
		x.For = bizapps.HideNumbers(x.For)
		c.Pay = &x
	}
	if c.Agree != nil {
		x := *c.Agree
		x.For = bizapps.HideNumbers(x.For)
		if x.Price != nil {
			y := *x.Price
			y.Why = bizapps.HideNumbers(y.Why)
			x.Price = &y
		}
		c.Agree = &x
	}
	return c, true
}

func waPairs(ps []bizapps.Pair) []bizapps.Pair {
	out := make([]bizapps.Pair, len(ps))
	for i, p := range ps {
		out[i] = p
		out[i].Value = bizapps.HideNumbers(p.Value)
	}
	return out
}

// waCard sends a card of the person's Taskiem chat to their WhatsApp. news,
// when it was not they who asked just now, is what is said of it: others
// see phones, so words alone then wait for a tap.
func (s *Server) waCard(ctx context.Context, wa *whatsapp.Platform, addr string, p *Principal, l lang.Tag, m TaskiemMessage, news string) error {
	ctx = unkept(ctx) // the card is in the Taskiem chat already
	c, ok := readAppCard(m)
	if !ok {
		return nil
	}
	a, err := s.addedApp(ctx, p.UserID, c.Handle)
	if err != nil && !errors.Is(err, errAppNotAdded) {
		return err
	}
	name := whatsapp.SafeText(c.Name)
	if a != nil && !a.OnWhatsApp {
		if news != "" {
			return nil // it waits in Taskiem
		}
		return s.waOpenTaskiem(ctx, wa, addr, l, tr(l, "wa.app.not_here", "name", name), "/you/apps/"+c.Handle)
	}
	c, ok = c.forWhatsApp(a)
	if !ok || a == nil && c.View != "add" && c.View != "remove" && c.View != "trouble" {
		if news != "" {
			return nil
		}
		return s.waOpenTaskiem(ctx, wa, addr, l, tr(l, "wa.app.elsewhere", "name", name), "/you/taskiem")
	}
	k := waCardOf{doorCard{s: s, p: p, l: l, m: m, c: &c, a: a}, wa, addr}
	if news == "" {
		if done, err := k.form(ctx); done || err != nil {
			return err
		}
	}
	picture, err := k.picture(ctx)
	if err != nil {
		return err
	}
	head := "*" + name + "*"
	send := func(m whatsapp.Message) error {
		_, err := wa.Send(ctx, addr, m)
		return err
	}
	switch {
	case picture == nil && news != "":
		return send(whatsapp.Message{Text: tr(l, news, "name", name), Buttons: []whatsapp.Button{{ID: appPrefix + "l:" + m.ID.String(), Title: tr(l, "tg.app.show")}}})
	case picture == nil:
		head += "\n" + cutRunes(k.said(), 900)
	case news != "":
		head = tr(l, news, "name", name)
	default:
		if a != nil && a.CheckedAt != nil {
			head += " · " + tr(l, "tg.app.checked")
		}
		if line := k.caption(); line != "" {
			head += "\n" + cutRunes(line, 700)
		}
	}
	out := whatsapp.Message{Text: head, Picture: picture}
	if words, path := k.opens(); path != "" && s.PublicURL != "" {
		out.Link = &whatsapp.LinkButton{Title: words, URL: s.payrollURL(path)}
		return send(out)
	}
	acts, menu := k.acts()
	switch {
	case len(acts) == 0:
	case picture == nil && !menu && (len(acts) > whatsapp.MaxButtons || slices.ContainsFunc(acts, func(x waAct) bool { return x.about != "" })):
		// A choice, and nothing else on the card: the list itself, which has
		// room for a line about each.
		out.List = k.list(acts, tr(l, "wa.app.choose"))
	case len(acts) <= whatsapp.MaxButtons:
		out.Buttons = waButtons(acts)
	case m.ID == uuid.Nil:
		out.Buttons = waButtons(acts[:whatsapp.MaxButtons])
	default:
		out.Buttons = append(waButtons(acts[:whatsapp.MaxButtons-1]), whatsapp.Button{ID: appPrefix + "m:" + m.ID.String(), Title: tr(l, "wa.app.more")})
	}
	return send(out)
}

func waButtons(acts []waAct) []whatsapp.Button {
	out := make([]whatsapp.Button, len(acts))
	for i, x := range acts {
		out[i] = whatsapp.Button{ID: appPrefix + x.id, Title: x.title}
	}
	return out
}

// list is what the card can be pressed for, as a list; a title too long for
// its line is whole under it.
func (k *waCardOf) list(acts []waAct, button string) *whatsapp.List {
	var rows []whatsapp.ListRow
	for _, x := range acts[:min(len(acts), whatsapp.MaxListRows)] {
		about := x.about
		if utf8.RuneCountInString(x.title) > 24 {
			about = strings.TrimSuffix(x.title+" · "+about, " · ")
		}
		rows = append(rows, whatsapp.ListRow{ID: appPrefix + x.id, Title: x.title, Description: about})
	}
	return &whatsapp.List{Button: button, Sections: []whatsapp.ListSection{{Title: whatsapp.SafeText(k.c.Name), Rows: rows}}}
}

// said is the card in words, as WhatsApp's forms and buttons are.
func (k *waCardOf) said() string {
	name := whatsapp.SafeText(k.c.Name)
	switch k.c.View {
	case "form":
		if k.c.Note == "" {
			return k.t("wa.app.form")
		}
	case "add":
		about, by := "", ""
		if k.c.App != nil {
			about, by = waAbout(k.c.App.About), whatsapp.SafeText(k.c.App.Company)
		}
		return strings.TrimSpace(k.t("wa.app.add", "about", about, "company", by, "name", name))
	case "pin":
		return k.t("wa.app.pin", "name", name)
	case "link", "code":
		return k.t("wa.app.link", "name", name)
	case "help":
		if h := plainHelp(k.c.Help); h != "" {
			return h
		}
		return k.t("tg.app.pick", "name", name)
	}
	return bizapps.HideNumbers(k.words())
}

// opens is the page of Taskiem a card leads to, when it is one that has
// nothing for WhatsApp.
func (k *waCardOf) opens() (words, path string) {
	open := k.t("wa.app.open_taskiem")
	switch k.c.View {
	case "remove":
		return open, "/you/apps"
	case "add", "form", "pin", "link", "code":
		return open, "/you/taskiem" // no form could be sent (form)
	case "ask":
		if k.asking() && len(k.c.Ask.Choices) == 0 || k.c.Ask != nil && len(k.c.Ask.Choices) > whatsapp.MaxListRows {
			return open, "/you/taskiem"
		}
	}
	return "", ""
}

// asking: it still waits for the person.
func (k *waCardOf) asking() bool {
	switch k.c.State {
	case "", "needs", "asking", "asked":
		return true
	}
	return false
}

// acts are what the card can be pressed for, in order. menu says that more
// than three go behind More, rather than being the list themselves.
func (k *waCardOf) acts() (out []waAct, menu bool) {
	c, id := k.c, k.m.ID.String()
	req := ""
	if c.Request != nil {
		req = c.Request.String()
	}
	switch c.View {
	case "answer", "sorry":
		out = k.company(true)
		if x := c.Answer; x != nil && k.m.ID != uuid.Nil && (x.Open || len(x.Rows) > 6 || cardRowButtons(x)) {
			out = append(out, waAct{id: "s:" + id, title: k.t("wa.app.see")})
		}
		if k.home() {
			out = append(out, k.others(out)...)
			if len(out) > whatsapp.MaxListRows-1 {
				out = out[:whatsapp.MaxListRows-1]
			}
			out = append(out, waAct{id: "a", title: k.t("wa.app.another")})
		}
		return out, true
	case "told":
		if c.Tell != nil && c.Tell.Yes != "" && c.State == "asking" {
			out = append(out, waAct{id: "t:y:" + req, title: c.Tell.Yes}, waAct{id: "t:n:" + req, title: c.Tell.No})
		}
		return append(out, k.company(true)...), true
	case "confirm":
		if k.asking() {
			return []waAct{{id: "y:" + req, title: k.t("tg.app.yes")}, {id: "n:" + req, title: k.t("tg.app.no")}}, false
		}
	case "unknown":
		if c.State != "lost" {
			return []waAct{{id: "y:" + req, title: k.t("tg.app.again")}}, false
		}
	case "waiting":
		out = append(out, waAct{id: "l:" + id, title: k.t("tg.app.look")})
		if c.Stop != "" {
			out = append(out, waAct{id: "n:" + req, title: c.Stop})
		}
		return out, false
	case "pay":
		switch c.State {
		case "asked":
			pay := k.t("tg.app.pay", "amount", strings.TrimSuffix(invoicing.Naira(c.Pay.AmountKobo), ".00"))
			if utf8.RuneCountInString(pay) > 20 {
				pay = strings.TrimSpace(k.t("tg.app.pay", "amount", ""))
			}
			return []waAct{{id: "w:" + id, title: pay}, {id: "n:" + req, title: k.t("tg.app.not_now")}}, false
		case "paid":
			if k.m.ID != uuid.Nil {
				out = append(out, waAct{id: "r:" + id, title: k.t("tg.app.receipt")})
			}
			return append(out, k.company(false)...), true
		}
		return []waAct{{id: "l:" + id, title: k.t("tg.app.look")}}, false
	case "agree", "repeat":
		for _, x := range k.agreeActs() {
			out = append(out, waAct{id: x.op + ":" + id, title: x.words})
		}
		return out, false
	case "pick":
		for i, o := range c.Options {
			if k.lends(o.Command) || len(out) == whatsapp.MaxListRows {
				continue
			}
			out = append(out, waAct{id: "o:" + id + ":" + strconv.Itoa(i), title: o.Title, about: waAbout(o.About)})
		}
		return out, false
	case "ask":
		if !k.asking() || c.Ask == nil {
			return nil, false
		}
		for i, x := range c.Ask.Choices {
			out = append(out, waAct{id: "c:" + id + ":" + strconv.Itoa(i), title: x.Label, about: bizapps.HideNumbers(x.Sub)})
		}
		return out, false
	case "help":
		return append(k.others(nil), waAct{id: "h:" + c.Handle, title: k.t("tg.app.open", "name", c.Name)}), false
	}
	return nil, false
}

func (k *waCardOf) lends(command string) bool {
	if k.a == nil {
		return false
	}
	cm, ok := k.a.Doc.Command(command)
	return ok && cm.Lends()
}

// company are the company's own buttons, those of a loan left out.
func (k *waCardOf) company(calls bool) []waAct {
	var out []waAct
	for i, b := range k.c.companyButtons() {
		at := k.m.ID.String() + ":" + strconv.Itoa(i)
		switch {
		case bizapps.Lends(b.Label) || b.Command != "" && k.lends(b.Command):
		case b.Command != "" && b.Token != "":
			about := ""
			if cm, ok := k.a.Doc.Command(b.Command); ok {
				about = waAbout(cm.About)
			}
			out = append(out, waAct{id: "b:" + b.Token, title: b.Label, about: about})
		case k.m.ID == uuid.Nil:
		case b.Call != "" && calls:
			out = append(out, waAct{id: "p:" + at, title: b.Label})
		case strings.HasPrefix(b.Link, "https://"):
			out = append(out, waAct{id: "u:" + at, title: b.Label})
		}
		// A card to share goes into Taskiem's chats: not from here.
	}
	return out
}

// others are what the app does that no button of the card says already.
func (k *waCardOf) others(said []waAct) []waAct {
	var out []waAct
	if k.a == nil {
		return nil
	}
	has := map[string]bool{}
	for _, b := range k.c.companyButtons() {
		has[b.Command] = true
	}
	for _, x := range k.a.commands() {
		if has[x.Name] || k.lends(x.Name) || len(said)+len(out) >= whatsapp.MaxListRows-1 {
			continue
		}
		out = append(out, waAct{id: "x:" + k.a.Handle + ":" + x.Name, title: x.Title, about: waAbout(x.About)})
	}
	return out
}

// press is what only WhatsApp's cards have: More, the app list, a form,
// paying, a page of the company's, and a number to call, which WhatsApp
// makes one to tap by itself.
func (d waDoor) press(ctx context.Context, c *chat, p *Principal, who appWho, op, rest string) (bool, *appCard, error) {
	s, l := d.s, c.lang.Tag
	say := func(m whatsapp.Message) error {
		_, err := d.wa.Send(unkept(ctx), c.addr, m)
		return err
	}
	switch op {
	case "a":
		return true, nil, s.waMyApps(ctx, c, p.UserID, "")
	case "b":
		// Drawn before the company changed what it does, or typed by hand.
		b, a, err := s.appButtonOf(ctx, p.UserID, rest)
		if err != nil {
			return true, nil, err
		}
		if cm, ok := a.Doc.Command(b.Command); ok && cm.Lends() {
			return true, nil, s.waRefusedHere(l, a.Doc.Name)
		}
		return d.gone(ctx, c, a)
	case "x":
		handle, command, _ := strings.Cut(rest, ":")
		a, err := s.addedApp(ctx, p.UserID, handle)
		if err != nil {
			return true, nil, err
		}
		if done, _, err := d.gone(ctx, c, a); done || err != nil {
			return true, nil, err
		}
		if cm, ok := a.Doc.Command(command); ok && cm.Lends() {
			return true, nil, s.waRefusedHere(l, a.Doc.Name)
		}
		card, err := s.askApp(ctx, who, a, command, nil)
		if err != nil {
			return true, nil, err
		}
		return true, &card, nil
	case "p", "u":
		b, k, err := s.keptButton(ctx, p, rest)
		if err != nil {
			return true, nil, err
		}
		if op == "p" && b.Call != "" {
			return true, nil, say(whatsapp.Message{Text: "*" + whatsapp.SafeText(k.Name) + "*\n" + b.Call})
		}
		if op == "u" && strings.HasPrefix(b.Link, "https://") {
			return true, nil, say(whatsapp.Message{Text: tr(l, "wa.app.page", "name", whatsapp.SafeText(k.Name)), Link: &whatsapp.LinkButton{Title: b.Label, URL: b.Link}})
		}
		return true, nil, errAppRequestGone
	case "q": // the card a PIN was typed for
		id, err := uuid.Parse(rest)
		if err != nil {
			return true, nil, errAppRequestGone
		}
		m, err := s.requestCard(ctx, p, id)
		if err != nil {
			return true, nil, err
		}
		if m == nil {
			return true, nil, errAppRequestGone
		}
		got, k, err := s.keptAppCard(ctx, p, m.ID.String())
		if err != nil {
			return true, nil, err
		}
		if k.View == "pay" && k.State == "asked" {
			return true, nil, s.waPayApp(ctx, d.wa, c.addr, p, l, got, k)
		}
		return true, nil, d.card(ctx, c.addr, p, l, got, "")
	case "y", "t", "o", "c":
		return d.mayGoOn(ctx, c, p, op, rest)
	case "m", "s", "r", "w", actAgree, actAdd, actPlan, actReceipt:
	default:
		return false, nil, nil
	}
	m, k, err := s.keptAppCard(ctx, p, rest)
	if err != nil {
		return true, nil, err
	}
	switch op {
	case "m":
		a, err := s.addedApp(ctx, p.UserID, k.Handle)
		if err != nil {
			return true, nil, err
		}
		if done, _, err := d.gone(ctx, c, a); done || err != nil {
			return true, nil, err
		}
		x, ok := k.forWhatsApp(a)
		if !ok {
			return true, nil, s.waRefusedHere(l, k.Name)
		}
		w := waCardOf{doorCard{s: s, p: p, l: l, m: m, c: &x, a: a}, d.wa, c.addr}
		acts, _ := w.acts()
		if len(acts) <= whatsapp.MaxButtons {
			return true, nil, d.card(ctx, c.addr, p, l, m, "") // it changed since
		}
		return true, nil, say(whatsapp.Message{Text: tr(l, "wa.app.more_of", "name", whatsapp.SafeText(k.Name)), List: w.list(acts[whatsapp.MaxButtons-1:], tr(l, "wa.app.choose"))})
	case "r":
		if k.Pay != nil && k.Pay.Payment != nil {
			return true, nil, s.waOpenTaskiem(ctx, d.wa, c.addr, l, tr(l, "wa.app.receipt", "amount", invoicing.Naira(k.Pay.AmountKobo), "name", whatsapp.SafeText(k.Name)), "/you/payments/"+k.Pay.Payment.String())
		}
	case "w":
		return true, nil, s.waPayApp(ctx, d.wa, c.addr, p, l, m, k)
	case actAdd:
		return true, nil, s.waOpenTaskiem(ctx, d.wa, c.addr, l, tr(l, "wa.app.add_there"), "/you/wallet")
	case actPlan:
		if k.Agree != nil {
			return true, nil, s.waOpenTaskiem(ctx, d.wa, c.addr, l, tr(l, "wa.app.plan_there", "name", whatsapp.SafeText(k.Name)), "/you/repeated-payments/"+k.Agree.ID.String())
		}
	case actReceipt:
		if k.Agree == nil {
			break
		}
		y := k.Agree.First
		if k.Repeat != nil {
			y = k.Repeat.Payment
		}
		if y != nil && y.Payment != nil {
			return true, nil, s.waOpenTaskiem(ctx, d.wa, c.addr, l, tr(l, "wa.app.receipt", "amount", invoicing.Naira(y.AmountKobo), "name", whatsapp.SafeText(k.Name)), "/you/payments/"+y.Payment.String())
		}
	case actAgree:
		a, err := s.addedApp(ctx, p.UserID, k.Handle)
		if err != nil {
			return true, nil, err
		}
		if done, _, err := d.gone(ctx, c, a); done || err != nil {
			return true, nil, err
		}
		x, ok := k.forWhatsApp(a)
		if !ok || x.Agree == nil {
			return true, nil, s.waRefusedHere(l, k.Name)
		}
		return true, nil, d.waAgree(ctx, c.addr, p, waCardOf{doorCard{s: s, p: p, l: l, m: m, c: &x, a: a}, d.wa, c.addr})
	}
	return true, nil, s.waOpenTaskiem(ctx, d.wa, c.addr, l, tr(l, "wa.app.all", "name", whatsapp.SafeText(k.Name)), "/you/taskiem")
}

// mayGoOn stops a yes or a choice of an app that may not be used here since
// it was asked; false leaves it to be done.
func (d waDoor) mayGoOn(ctx context.Context, c *chat, p *Principal, op, rest string) (bool, *appCard, error) {
	s := d.s
	id, last, _ := strings.Cut(rest, ":")
	if op == "y" || op == "t" {
		if op == "t" {
			id = last
		}
		req, err := uuid.Parse(id)
		if err != nil {
			return true, nil, errAppRequestGone
		}
		m, err := s.requestCard(ctx, p, req)
		if err != nil || m == nil {
			return err != nil, nil, err // not among their last: it says so itself
		}
		id = m.ID.String()
	}
	_, k, err := s.keptAppCard(ctx, p, id)
	if err != nil {
		return true, nil, err
	}
	a, err := s.addedApp(ctx, p.UserID, k.Handle)
	if errors.Is(err, errAppNotAdded) {
		return false, nil, nil
	}
	if err != nil {
		return true, nil, err
	}
	if _, ok := k.forWhatsApp(a); !ok {
		return true, nil, s.waRefusedHere(c.lang.Tag, k.Name)
	}
	return d.gone(ctx, c, a)
}

// gone answers for an app whose company turned WhatsApp off since.
func (d waDoor) gone(ctx context.Context, c *chat, a *personApp) (bool, *appCard, error) {
	if a.OnWhatsApp {
		return false, nil, nil
	}
	return true, nil, d.s.waOpenTaskiem(ctx, d.wa, c.addr, c.lang.Tag, c.t("wa.app.not_here", "name", whatsapp.SafeText(a.Doc.Name)), "/you/apps/"+a.Handle)
}
