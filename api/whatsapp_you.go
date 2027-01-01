package api

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Business apps in WhatsApp (docs/spec/business-apps.md §6.7): "/gorro", or
// the name of an app the person added, written to Taskiem's own number, is
// answered as the Taskiem chat on You answers it, with WhatsApp's own
// buttons, lists and forms (whatsapp_cards.go, whatsapp_app_form.go). Only
// the apps are here: the rest of what is written is for the person's
// business, as it always was. A business's own number speaks for that
// business alone, so an app is never used there. An app answers here only
// once its company turned WhatsApp on (Your app › Share), and nothing of a
// loan or a debt, which Meta lets nobody do there.

// waYouChannel is Taskiem's number as You speaks through it.
type waYouChannel struct {
	*whatsapp.Platform
	s *Server
}

var _ chatChannel = waYouChannel{}

// Prefix: there is no business to name.
func (waYouChannel) Prefix(string) string { return "" }

// Send: a message has three buttons at most, or one that opens a page.
// More of them are a list, and a page beside buttons is told in words.
func (y waYouChannel) Send(ctx context.Context, addr string, m whatsapp.Message) (string, error) {
	m.Buttons = slices.Clone(m.Buttons)
	for i := range m.Buttons {
		m.Buttons[i].ID = youPrefix + m.Buttons[i].ID
	}
	if m.List != nil {
		l := *m.List
		l.Sections = slices.Clone(l.Sections)
		for i := range l.Sections {
			l.Sections[i].Rows = slices.Clone(l.Sections[i].Rows)
			for j := range l.Sections[i].Rows {
				l.Sections[i].Rows[j].ID = youPrefix + l.Sections[i].Rows[j].ID
			}
		}
		m.List = &l
	}
	if m.Link != nil && (len(m.Buttons) > 0 || m.List != nil) {
		if !strings.Contains(m.Text, m.Link.URL) {
			m.Text += "\n\n" + m.Link.Title + ": " + m.Link.URL
		}
		m.Link = nil
	}
	if n := len(m.Buttons); n > whatsapp.MaxButtons && m.List == nil {
		rows := make([]whatsapp.ListRow, 0, n)
		for _, b := range m.Buttons[:min(n, whatsapp.MaxListRows)] {
			rows = append(rows, whatsapp.ListRow{ID: b.ID, Title: b.Title})
		}
		m.List, m.Buttons = &whatsapp.List{Button: tr(y.s.chooseLang(ctx, uuid.Nil, addr, "").Tag, "wa.app.choose"), Sections: []whatsapp.ListSection{{Rows: rows}}}, nil
	}
	return y.Platform.Send(ctx, addr, m)
}

// waDoor is Taskiem's number as a place to use You from.
type waDoor struct {
	s  *Server
	wa *whatsapp.Platform
}

func (waDoor) name() string        { return "whatsapp" }
func (d waDoor) talk() chatChannel { return waYouChannel{d.wa, d.s} }

func (d waDoor) card(ctx context.Context, addr string, p *Principal, l lang.Tag, m TaskiemMessage, news string) error {
	return d.s.waCard(ctx, d.wa, addr, p, l, m, news)
}

// typedPIN: WhatsApp lets nobody delete what a person wrote, so they are
// asked to.
func (d waDoor) typedPIN(ctx context.Context, c *chat, request uuid.UUID) error {
	m := whatsapp.Message{Text: c.t("wa.pin_typed")}
	if request != uuid.Nil && !c.wa.Own() {
		m.Buttons = []whatsapp.Button{{ID: appPrefix + "q:" + request.String(), Title: c.t("wa.app.open_form")}}
	}
	_, err := d.wa.Send(unkept(ctx), c.addr, m)
	return err
}

// waYou takes what a linked person writes or taps for their apps: false
// leaves the message to their business.
func (s *Server) waYou(ctx context.Context, c *chat, user uuid.UUID) (bool, error) {
	if c.wa == nil || c.ownApp || c.wa.Own() {
		return false, nil
	}
	d := waDoor{s, c.wa}
	if c.in.Flow != "" {
		// An app's form was closed: what became of it was said by the form,
		// or is a card of this chat already.
		tenant, _, err := whatsapp.ParseFlowToken(c.in.FlowToken())
		if err != nil {
			return false, nil //nolint:nilerr // not a form of ours: their business has it
		}
		space, err := s.moneySpaceOf(ctx, user)
		return err == nil && space != uuid.Nil && space == tenant, err
	}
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
	if w := strings.ToLower(strings.TrimSpace(c.in.Text)); w == "/apps" || w == "apps" {
		if len(c.tenants) > 0 {
			if tool, err := s.chatToolWord(ctx, c, user, "apps"); tool || err != nil {
				return false, err
			}
			if busy, err := s.chatBusy(ctx, c, user); busy || err != nil {
				return false, err
			}
		}
		return true, s.waMyApps(ctx, c, user, "")
	}
	yours, a, err := s.youWords(ctx, c, user, c.in.Text)
	switch {
	case err != nil:
		return true, s.chatSorry(ctx, c, err)
	case !yours:
		return false, nil
	case a != nil && !a.OnWhatsApp:
		// Its company did not choose to be here: it is not asked.
		return true, s.waOpenTaskiem(ctx, c.wa, c.addr, c.lang.Tag, c.t("wa.app.not_here", "name", whatsapp.SafeText(a.Doc.Name)), "/you/apps/"+a.Handle)
	case a != nil:
		// "/gorro loan": a word of a command WhatsApp may not have.
		_, rest, _ := strings.Cut(strings.TrimSpace(c.in.Text), " ")
		if bizapps.Lends(rest) {
			return true, s.waOpenTaskiem(ctx, c.wa, c.addr, c.lang.Tag, c.t("wa.app.elsewhere", "name", whatsapp.SafeText(a.Doc.Name)), "/you/taskiem")
		}
	}
	return true, s.youTalk(ctx, c, d, user)
}

// waOpenTaskiem says something with the button that opens it in Taskiem.
func (s *Server) waOpenTaskiem(ctx context.Context, wa *whatsapp.Platform, addr string, l lang.Tag, text, path string) error {
	m := whatsapp.Message{Text: text}
	if s.PublicURL != "" {
		m.Link = &whatsapp.LinkButton{Title: tr(l, "wa.app.open_taskiem"), URL: s.payrollURL(path)}
	}
	_, err := wa.Send(unkept(ctx), addr, m)
	return err
}

// waMyApps is "apps": those the person added that answer here, to choose
// from, after what is said first.
func (s *Server) waMyApps(ctx context.Context, c *chat, user uuid.UUID, first string) error {
	apps, err := s.personApps(ctx, user)
	if err != nil {
		return err
	}
	apps = slices.DeleteFunc(apps, func(a personApp) bool { return !a.OnWhatsApp || a.Status != "live" })
	if len(apps) == 0 {
		return s.waOpenTaskiem(ctx, c.wa, c.addr, c.lang.Tag, first+c.t("wa.app.none"), "/you/apps")
	}
	l := c.lang.Tag
	text := tr(l, "wa.app.one")
	if n := len(apps); n > 1 {
		text = tr(l, "wa.app.many", "count", strconv.Itoa(n))
	}
	rows := make([]whatsapp.ListRow, 0, whatsapp.MaxListRows)
	for _, a := range apps[:min(len(apps), whatsapp.MaxListRows)] {
		rows = append(rows, whatsapp.ListRow{ID: appPrefix + "h:" + a.Handle, Title: whatsapp.SafeText(a.Doc.Name), Description: bizapps.HideNumbers(waAbout(a.Doc.About))})
	}
	_, err = c.wa.Send(unkept(ctx), c.addr, whatsapp.Message{Text: first + text, List: &whatsapp.List{Button: tr(l, "wa.app.choose"), Sections: []whatsapp.ListSection{{Rows: rows}}}})
	return err
}

// waAbout is a company's line about itself or a command, "" when it is of a
// loan.
func waAbout(s string) string {
	if bizapps.Lends(s) {
		return ""
	}
	return whatsapp.SafeText(s)
}

// waRefusedHere is a press on something WhatsApp may not have.
func (s *Server) waRefusedHere(l lang.Tag, name string) error {
	return customerSendErr{http.StatusForbidden, tr(l, "wa.app.elsewhere", "name", whatsapp.SafeText(name))}
}
