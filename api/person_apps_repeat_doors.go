package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/appcard"
	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Repeated payments in the other chat apps (docs/spec/business-apps.md
// §14.5): their cards drawn for Telegram and WhatsApp, and the yes. The yes
// needs the Taskiem PIN, so on Telegram it opens the page and on WhatsApp
// the form with the one box; skipping, undoing and saying no are taps.

// agreeAct is something a card of a repeated payment can be pressed for.
// op is its payload, before the card's id.
type agreeAct struct{ op, words string }

// The payloads: a yes, a no, skip, undo, add money, the plan, the receipt,
// and how it stands now.
const (
	actAgree, actNo, actSkip, actUndo = "g", "gn", "gs", "gu"
	actAdd, actPlan, actReceipt       = "ga", "gp", "gr"
	actLook                           = "l"
)

// openPrice: a new price waits for their answer.
func openPrice(c *appCard) bool {
	return c.View == "repeat" && c.Repeat.Moment == "price" && c.Agree.Price != nil && c.Agree.Price.Agreed == nil && !c.Agree.Price.Over &&
		c.Agree.State == "agreed" && c.Agree.Price.AmountKobo > c.Agree.AmountKobo
}

func (k *doorCard) agreeActs() []agreeAct {
	g := k.c.Agree
	if g == nil || k.m.ID == uuid.Nil || k.c.View == "repeat" && k.c.Repeat == nil {
		return nil
	}
	plan := agreeAct{actPlan, k.t("tg.app.plan")}
	look := agreeAct{actLook, k.t("tg.app.look")}
	if k.c.View == "agree" {
		switch g.State {
		case "asked":
			return []agreeAct{{actAgree, k.t("tg.app.agree")}, {actNo, k.t("tg.app.not_now")}}
		case "held":
			return []agreeAct{look}
		case "agreed":
			switch {
			case g.First != nil && g.First.State == "paying":
				return []agreeAct{look, plan}
			case g.First != nil && g.First.State == "paid" && g.First.Payment != nil:
				return []agreeAct{{actReceipt, k.t("tg.app.receipt")}, plan}
			case g.First != nil && g.First.State == "unpaid" && g.First.Why == repeatNoMoney:
				return []agreeAct{{actAdd, k.t("tg.app.add_money")}, plan}
			}
			return []agreeAct{plan}
		case "ended":
			return []agreeAct{plan}
		}
		return nil
	}
	if openPrice(k.c) {
		words := k.t("tg.app.agree_to", "amount", strings.TrimSuffix(invoicing.Naira(g.Price.AmountKobo), ".00"))
		if utf8.RuneCountInString(words) > 20 {
			words = k.t("tg.app.agree")
		}
		return []agreeAct{{actAgree, words}, {actNo, k.t("tg.app.not_agree")}}
	}
	d := k.c.Repeat.Payment
	if d == nil {
		return []agreeAct{plan}
	}
	var out []agreeAct
	switch {
	case d.State == "paid" && d.Payment != nil:
		out = append(out, agreeAct{actReceipt, k.t("tg.app.receipt")})
	case d.State == "paying":
		out = append(out, look)
	case d.Undo:
		out = append(out, agreeAct{actUndo, k.t("tg.app.undo")})
	case d.Skip:
		if d.State == "unpaid" && d.Why == repeatNoMoney || k.needs() > 0 {
			out = append(out, agreeAct{actAdd, k.t("tg.app.add_money")})
		}
		out = append(out, agreeAct{actSkip, k.t("tg.app.skip")})
	}
	return append(out, plan)
}

// needs is how much more the wallet needs for the payment a card tells of,
// when that is known.
func (k *doorCard) needs() int64 {
	r := k.c.Repeat
	if r == nil || r.Payment == nil || r.WalletKobo == nil || r.Payment.State != "told" && r.Payment.State != "planned" {
		return 0
	}
	return max(r.Payment.AmountKobo-*r.WalletKobo, 0)
}

// agreePicture puts a repeated payment on the picture of its card; false
// when how it stands is better said.
func (k *doorCard) agreePicture(x *appcard.Card) bool {
	c, g := k.c, k.c.Agree
	if g == nil {
		return false
	}
	x.Line = g.For
	pair := func(id, v string) { x.Pairs = append(x.Pairs, bizapps.Pair{Label: k.t(id), Value: v}) }
	often := g.Often
	if g.On != "" {
		often += ", " + g.On
	}
	each := invoicing.Naira(g.AmountKobo)
	if g.By == bizapps.ByAsk {
		each = k.t("tg.app.up_to", "amount", each)
	}
	if c.View == "agree" {
		if g.State != "asked" && g.State != "agreed" {
			return false
		}
		x.Amount, x.For = each, often
		if g.State == "agreed" {
			x.Stamp, x.Tone = k.t("tg.app.agreed"), "good"
		}
		if g.First != nil && g.First.AmountKobo > 0 {
			label := "tg.app.today"
			if s := g.First.State; s == "unpaid" || s == "missed" || s == "cancelled" {
				label = "tg.app.not_paid"
			}
			pair(label, invoicing.Naira(g.First.AmountKobo))
		}
		if g.Next != nil {
			pair("tg.app.next", appDay(g.Next.On))
		}
		pair("tg.app.until", appDay(g.Last))
		return true
	}
	if c.Repeat == nil {
		return false
	}
	if c.Repeat.Moment == "price" && g.Price != nil {
		if g.Price.Kept || g.Price.Over {
			return false
		}
		x.Line, x.Amount, x.For = k.t("tg.app.new_price"), invoicing.Naira(g.Price.AmountKobo), g.For
		pair("tg.app.starts", appDay(g.Price.From))
		if !g.Price.Started {
			pair("tg.app.pays_now", each)
		}
		return true
	}
	d := c.Repeat.Payment
	if d == nil || g.State != "agreed" {
		return false
	}
	x.Amount, x.For = invoicing.Naira(d.AmountKobo), d.For
	switch d.State {
	case "told", "planned": // the notice is sent just before it counts as told
		pair("tg.app.day", appDay(d.On))
		if c.Repeat.WalletKobo != nil {
			pair("tg.app.has", invoicing.Naira(*c.Repeat.WalletKobo))
		}
	case "paid":
		x.Stamp, x.Tone = k.t("tg.app.paid"), "good"
		pair("tg.app.until", appDay(d.Covers))
		if g.Next != nil {
			pair("tg.app.next", appDay(g.Next.On))
		}
	default:
		return false
	}
	return true
}

// agreeCaption is under that picture: what it is, and what a yes means.
func (k *doorCard) agreeCaption() string {
	c, g := k.c, k.c.Agree
	out := []string{}
	switch {
	case c.View == "agree":
		out = append(out, invoicing.Naira(g.AmountKobo)+" · "+g.For)
		switch {
		case g.State != "asked":
			return whatsapp.SafeText(strings.Join(out, "\n"))
		case g.By == bizapps.ByAsk:
			out = append(out, k.t("tg.app.promise_ask", "name", c.Name, "amount", invoicing.Naira(g.AmountKobo)))
		default:
			out = append(out, k.t("tg.app.promise"))
		}
		if g.Slow {
			out = append(out, k.t("tg.app.slow_pay", "name", c.Name))
		}
	case openPrice(c):
		out = append(out, invoicing.Naira(g.Price.AmountKobo)+" · "+g.For)
		if g.Price.Why != "" {
			out = append(out, c.Name+": "+g.Price.Why)
		}
		out = append(out, k.t("tg.app.promise_price", "day", appDay(g.Price.Before)))
	case c.Repeat.Payment != nil:
		out = append(out, invoicing.Naira(c.Repeat.Payment.AmountKobo)+" · "+g.For)
		if n := k.needs(); n > 0 {
			out = append(out, k.t("tg.app.need_more", "amount", invoicing.Naira(n)))
		}
		if g.Waiting {
			out = append(out, k.t("tg.app.waits", "name", c.Name))
		}
	}
	return whatsapp.SafeText(strings.Join(out, "\n"))
}

// agreePress does the taps of such a card that need no proof; false when
// the payload is none of them.
func (s *Server) agreePress(ctx context.Context, p *Principal, k appCard, op string) (bool, error) {
	switch op {
	case actNo, actSkip, actUndo:
	default:
		return false, nil
	}
	if k.Agree == nil {
		return true, errAppRequestGone
	}
	if op == actNo {
		if k.View == "repeat" {
			if !openPrice(&k) {
				return true, errAgreedBefore
			}
			g, _, err := s.myAgreement(ctx, p.UserID, k.Agree.ID.String())
			if err != nil {
				return true, err
			}
			return true, s.answerPrice(ctx, p.UserID, &g, k.Agree.Price.AmountKobo, false)
		}
		return true, s.declineOf(ctx, p.UserID, k.Agree.ID.String())
	}
	if k.Repeat == nil || k.Repeat.Payment == nil || k.Repeat.Payment.ID == nil {
		return true, errAppRequestGone
	}
	_, err := s.skipPayment(ctx, p.UserID, *k.Repeat.Payment.ID, op == actSkip)
	return true, err
}

// agreementCard is the latest card of a repeated payment in the person's
// chat, as it stands now; nil when it is not among their last ones.
func (s *Server) agreementCard(ctx context.Context, p *Principal, id uuid.UUID) (*TaskiemMessage, error) {
	m, err := s.lastAppCard(ctx, p, func(c appCard) bool { return c.Agree != nil && c.Agree.ID == id })
	if err != nil || m == nil {
		return nil, err
	}
	got, _, err := s.keptAppCard(ctx, p, m.ID.String())
	return &got, err
}

// agreedOnPage sends what was agreed on a page inside Telegram to the chat
// it was opened from.
func (s *Server) agreedOnPage(ctx context.Context, tenant, id uuid.UUID) {
	p := principalFrom(ctx)
	if p == nil || p.AuthMethod != miniAppMethod {
		return
	}
	s.background(ctx, "agreed on a page", func(ctx context.Context) {
		m, err := s.agreementCard(ctx, p, id)
		if err != nil || m == nil {
			if err != nil {
				s.warn("apps: the card of what was agreed", "err", err)
			}
			return
		}
		s.chatLater(ctx, appWho{person: p.UserID, space: p.TenantID}, tenant, *m, "")
	})
}

// --- WhatsApp's form for the yes ---

// waAgreeCheck is the page with the PIN box for a yes, or a waPayWhy that
// says why it cannot be given there.
func (s *Server) waAgreeCheck(ctx context.Context, p *Principal, k *doorCard, g *agreementRow) (whatsapp.AppCheck, error) {
	o := k.c.Agree
	amount := g.most()
	if k.c.View == "repeat" {
		amount = o.Price.AmountKobo
	}
	if _, err := s.agreePinFits(ctx, p, amount); err != nil {
		var pr payRefused
		if errors.As(err, &pr) {
			return whatsapp.AppCheck{}, waPayWhy(pinInTelegram(pr.code, pr.msg))
		}
		return whatsapp.AppCheck{}, err
	}
	often := o.Often
	if o.On != "" {
		often += ", " + o.On
	}
	line := func(id, v string) bizapps.Pair { return bizapps.Pair{Label: k.t(id), Value: whatsapp.SafeText(v)} }
	lines := []bizapps.Pair{line("wa.app.to", o.To), line("wa.app.for", o.For)}
	each := invoicing.Naira(amount)
	if k.c.View == "repeat" {
		lines = append(lines, line("tg.app.starts", appDay(o.Price.From)))
	} else {
		if each = invoicing.Naira(o.AmountKobo); o.By == bizapps.ByAsk {
			each = k.t("tg.app.up_to", "amount", each)
		}
		if o.First != nil && o.First.AmountKobo > 0 {
			lines = append(lines, line("tg.app.today", invoicing.Naira(o.First.AmountKobo)))
		}
	}
	lines = append(lines, line("tg.app.each", each+". "+often), line("tg.app.until", appDay(o.Last)), line("wa.app.from", k.t("wa.app.wallet")))
	later := k.t("wa.app.agree_later")
	if o.Slow {
		later = k.t("tg.app.slow_pay", "name", whatsapp.SafeText(k.c.Name)) + "\n\n" + later
	}
	return whatsapp.AppCheck{Title: k.t("wa.app.agree_title", "name", cutRunes(whatsapp.SafeText(k.c.Name), 40)), Lines: waLines(lines) + "\n\n" + later,
		Label: k.t("wa.app.taskiem_pin"), Help: k.t("wa.app.taskiem_pin_help"), Button: k.t("tg.app.agree"), Digits: whatsapp.PinLength}, nil
}

// waAgree answers Agree under a card: the form with the box for the Taskiem
// PIN, or why it is done in Taskiem.
func (d waDoor) waAgree(ctx context.Context, addr string, p *Principal, k waCardOf) error {
	s := d.s
	name := whatsapp.SafeText(k.c.Name)
	price := int64(0)
	switch {
	case openPrice(k.c):
		price = k.c.Agree.Price.AmountKobo
	case k.c.View != "agree" || k.c.Agree.State != "asked":
		return d.card(ctx, addr, p, k.l, k.m, "") // it was answered since
	}
	away := func(why string) error {
		return s.waOpenTaskiem(ctx, d.wa, addr, k.l, k.t("wa.app.agree_there", "name", name, "why", why), "/you/taskiem")
	}
	g, _, _, err := s.agreeReady(ctx, p, k.c.Agree.ID.String(), price)
	if err != nil {
		var pr payRefused
		if errors.As(err, &pr) {
			return customerSendErr{pr.status, youPaysSay(k.l, pr)}
		}
		return err
	}
	if d.wa.Config.FlowKey == nil {
		return away("")
	}
	check, err := s.waAgreeCheck(ctx, p, &k.doorCard, &g)
	var why waPayWhy
	if errors.As(err, &why) {
		return away(string(why))
	}
	if err != nil {
		return err
	}
	st := waAppForm{For: "agree", Handle: k.c.Handle, Agreement: g.ID.String(), PriceKobo: price, Card: k.m.ID.String(), Check: &check}
	sent, err := k.send(ctx, whatsapp.FlowAppPin, whatsapp.ScreenAppCheck, check.Data(""), st, "*"+name+"*\n"+k.t("wa.app.agree_form", "for", whatsapp.SafeText(k.c.Agree.For)), k.t("tg.app.pin_button"))
	if err == nil && !sent {
		return away("")
	}
	return err
}

// waAppAgreed takes the yes from that form.
func (s *Server) waAppAgreed(ctx context.Context, p *Principal, who appWho, st waAppForm, pin string, again func(string) waAppNext) (waAppNext, error) {
	ctx = context.WithValue(ctx, ctxKey{}, p)
	refused := func(err error) (waAppNext, error) {
		var pr payRefused
		switch {
		case errors.As(err, &pr) && pr.code == "pin_wrong":
			return again(pr.msg), nil
		case errors.As(err, &pr) && strings.HasPrefix(pr.code, "pin_"), errors.As(err, &pr) && pr.code == "no_pin":
			return waAppNext{}, waPayWhy(pinInTelegram(pr.code, pr.msg))
		case errors.As(err, &pr):
			return waAppNext{}, waPayWhy(youPaysSay(who.lang, pr))
		}
		return waAppNext{}, err
	}
	g, a, done, err := s.agreeReady(ctx, p, st.Agreement, st.PriceKobo)
	if err != nil {
		return refused(err)
	}
	if !done { // sent twice: agreed the first time
		target, amount := agreeTarget(g.ID), g.most()
		if st.PriceKobo > 0 {
			target, amount = priceTarget(g.ID, st.PriceKobo), st.PriceKobo
		}
		if _, err := s.agreePinFits(ctx, p, amount); err != nil {
			return refused(err)
		}
		r, err := http.NewRequestWithContext(ctx, http.MethodPost, "/v1/me/app-agreements/"+st.Agreement+"/agree", http.NoBody)
		if err != nil {
			return waAppNext{}, err
		}
		if err := s.pinRight(r, p, pin, target); err != nil {
			return refused(err)
		}
		if st.PriceKobo > 0 {
			err = s.answerPrice(ctx, p.UserID, &g, st.PriceKobo, true)
		} else {
			err = s.agreeTo(ctx, p.UserID, a, g.ID, payStepUpPIN)
		}
		if err != nil {
			return refused(err)
		}
	}
	m, k, err := s.keptAppCard(ctx, p, st.Card)
	if err != nil {
		return waAppNext{}, err
	}
	return waAppNext{card: &k, kept: &m}, nil
}

// pinWaitsAgree reports whether a yes to a repeated payment, which takes
// the Taskiem PIN, waits for the person.
func pinWaitsAgree(ctx context.Context, tx pgx.Tx, person uuid.UUID) (bool, error) {
	waits := false
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app_agreements WHERE person_id = $1 AND (state = 'asked' AND until > now() AND created_at > now() - $2::interval
		OR state = 'active' AND price_kobo > amount_kobo AND price_ok IS NULL))`, person, appAskFor.String()).Scan(&waits)
	return waits, err
}
