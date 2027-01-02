package api

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// A business app's form in WhatsApp (engine/whatsapp's flows_app.go): what
// a command needs filling in, then, when the company or the wallet asks for
// a PIN, what is about to happen with one box for it. Both PINs are entered
// here and nowhere in the chat: the company's is locked with the company's
// own key as it comes and passed on, as the phone does it; Taskiem's
// confirms the one payment, as payByPin does everywhere. Neither is kept.
//
// The form's row is in the person's money space. What was filled in waits
// there sealed, between its pages. WhatsApp waits 10 seconds for each
// answer: a company that takes longer is waited for here, and its answer
// comes as a card in the chat.

// waAppWait is how long the form waits for an answer.
var waAppWait = 8 * time.Second

// waAppForm is what a form is for, and what it has so far.
type waAppForm struct {
	// For: "command" (a command's fields), "answer" (one more question),
	// "pin" (the company's), "pay", or "agree" (to a repeated payment).
	For     string `json:"for"`
	Handle  string `json:"handle"`
	Command string `json:"command,omitempty"`
	// Request is the company's request that asked, of answer, pin and pay.
	Request string `json:"request,omitempty"`
	// Payment is the person's own prepared payment, of pay.
	Payment string `json:"payment,omitempty"`
	// Agreement is the repeated payment, of agree; PriceKobo its new price,
	// when that is what is agreed to; Card the card it was asked on.
	Agreement string         `json:"agreement,omitempty"`
	PriceKobo int64          `json:"price_kobo,omitempty"`
	Card      string         `json:"card,omitempty"`
	Values    map[string]any `json:"values,omitempty"`
	// Labels are the words of what was chosen from the company's lists.
	Labels map[string]string `json:"labels,omitempty"`
	// Pages are what each page sent asks for, by its screen.
	Pages map[string][]waAppField `json:"pages,omitempty"`
	Check *whatsapp.AppCheck      `json:"check,omitempty"`
}

// waAppField is a field of a page, with what its choices stand for.
type waAppField struct {
	Name     string        `json:"name"`
	Label    string        `json:"label"`
	Help     string        `json:"help,omitempty"`
	Kind     string        `json:"kind"`
	Required bool          `json:"required,omitempty"`
	Options  []waAppOption `json:"options,omitempty"`
}

type waAppOption struct {
	Value any    `json:"value"`
	Label string `json:"label"`
	Sub   string `json:"sub,omitempty"`
}

// errWaNoForm: it cannot be filled in here; Taskiem's own page can.
var errWaNoForm = errors.New("not a form for WhatsApp")

// --- its pages ---

// waFormPages sorts a form's fields into its two pages: those with nothing
// to wait for, then those whose choices depend on them.
func waFormPages(cm bizapps.Command, fields []whatsapp.Field) (first, more []whatsapp.Field, err error) {
	live := cm.Live()
	later := map[string]bool{}
	for _, f := range fields {
		if len(live[f.Name].After) > 0 {
			later[f.Name] = true
		}
	}
	for _, f := range fields {
		if f.Device != "" || slices.ContainsFunc(live[f.Name].After, func(n string) bool { return later[n] }) {
			return nil, nil, errWaNoForm
		}
		if later[f.Name] {
			more = append(more, f)
		} else {
			first = append(first, f)
		}
	}
	if len(first) == 0 || len(first) > whatsapp.AppSlots || len(more) > whatsapp.AppSlots || bizapps.AsksNumber(fields) != "" {
		return nil, nil, errWaNoForm
	}
	return first, more, nil
}

// waFormFields reads fields for a page, with the choices the company's
// system lists as they are now. A refusal of its own is a customerSendErr.
func (s *Server) waFormFields(ctx context.Context, who appWho, a *personApp, cm bizapps.Command, form map[string]any, fields []whatsapp.Field, values map[string]any, l lang.Tag) ([]waAppField, error) {
	live := cm.Live()
	props, _ := form["properties"].(map[string]any)
	out := make([]waAppField, len(fields))
	errs := make([]error, len(fields))
	var wg sync.WaitGroup
	for i, f := range fields {
		x := &out[i]
		x.Name, x.Label, x.Help, x.Required = f.Name, f.Title, f.Description, f.Required
		if x.Label == "" {
			x.Label = strings.ReplaceAll(f.Name, "_", " ")
		}
		x.Label = f.InNaira(x.Label)
		p, _ := props[f.Name].(map[string]any)
		format, _ := p["format"].(string)
		_, listed := live[f.Name]
		switch {
		case listed:
			wg.Go(func() {
				got, err := s.choicesOfApp(ctx, who, a, cm.Name, f.Name, values)
				if err != nil {
					errs[i] = err
					return
				}
				for _, c := range got.Choices {
					x.Options = append(x.Options, waAppOption{Value: c.Value, Label: c.Label, Sub: strings.Trim(c.Sub+" · "+c.Note, " ·")})
				}
				if len(x.Options) == 0 {
					errs[i] = customerSendErr{http.StatusConflict, got.Empty}
				}
			})
		case f.Type == "boolean" && len(f.Enum) == 0:
			x.Options = []waAppOption{{Value: true, Label: tr(l, "tg.app.yes")}, {Value: false, Label: tr(l, "tg.app.no")}}
		case len(f.Enum) > 0:
			for _, e := range f.Enum {
				x.Options = append(x.Options, waAppOption{Value: e, Label: fmt.Sprint(e)})
			}
		case f.Type == "integer" || f.Type == "number":
			x.Kind = whatsapp.AppNumber
		case format == "date":
			x.Kind = whatsapp.AppDate
		default:
			x.Kind = whatsapp.AppText
		}
	}
	wg.Wait()
	kept := out[:0]
	for i, x := range out {
		if errs[i] != nil {
			var no customerSendErr
			if !x.Required && errors.As(errs[i], &no) && no.code == http.StatusConflict {
				continue // there is nothing to choose, and nothing needs it
			}
			return nil, errs[i]
		}
		if x.Kind == "" {
			x.Options = slices.DeleteFunc(x.Options, func(o waAppOption) bool { return bizapps.Lends(o.Label, o.Sub) })
			if len(x.Options) == 0 {
				return nil, errWaNoForm
			}
			if x.Kind = whatsapp.AppRadio; len(x.Options) > whatsapp.AppRadios {
				x.Kind = whatsapp.AppList
			}
			// What was said already is first: a form cannot have it chosen.
			if v, ok := values[x.Name]; ok {
				if at := slices.IndexFunc(x.Options, func(o waAppOption) bool { return fmt.Sprint(o.Value) == fmt.Sprint(v) }); at > 0 {
					o := x.Options[at]
					x.Options = slices.Insert(slices.Delete(x.Options, at, at+1), 0, o)
				}
			}
		}
		kept = append(kept, x)
	}
	return kept, nil
}

// waFormData is a page as it is sent.
func waFormData(title, button, problem string, fields []waAppField, values map[string]any) (map[string]any, error) {
	out := make([]whatsapp.AppField, len(fields))
	for i, f := range fields {
		out[i] = whatsapp.AppField{Kind: f.Kind, Label: f.Label, Help: f.Help, Required: f.Required}
		if v, ok := values[f.Name]; ok && f.Kind != whatsapp.AppList && f.Kind != whatsapp.AppRadio {
			out[i].Value = waFormValue(v)
		}
		for j, o := range f.Options {
			about := bizapps.HideNumbers(o.Sub)
			if utf8.RuneCountInString(o.Label) > 30 {
				about = strings.TrimSuffix(o.Label+" · "+about, " · ")
			}
			out[i].Options = append(out[i].Options, whatsapp.AppOption{ID: strconv.Itoa(j), Title: bizapps.HideNumbers(o.Label), Description: about})
		}
	}
	d, ok := whatsapp.AppForm(title, "", button, problem, out)
	if !ok {
		return nil, errWaNoForm
	}
	return d, nil
}

func waFormValue(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	return fmt.Sprint(v)
}

// taken puts a sent page's answers on the form; what cannot be read is
// said.
func (f *waAppForm) taken(screen string, form map[string]any, fields []whatsapp.Field, data map[string]any) string {
	page := f.Pages[screen]
	asked := make([]whatsapp.AppField, len(page))
	for i, x := range page {
		asked[i] = whatsapp.AppField{Kind: x.Kind}
	}
	if f.Values == nil {
		f.Values = map[string]any{}
	}
	if f.Labels == nil {
		f.Labels = map[string]string{}
	}
	var wrong []string
	for i, v := range whatsapp.AppValues(asked, data) {
		x := page[i]
		delete(f.Values, x.Name)
		delete(f.Labels, x.Name)
		v = strings.TrimSpace(v)
		if v == "" {
			if x.Required {
				wrong = append(wrong, x.Label+": fill this in.")
			}
			continue
		}
		if len(x.Options) > 0 {
			at, err := strconv.Atoi(v)
			if err != nil || at < 0 || at >= len(x.Options) {
				wrong = append(wrong, x.Label+": choose one of them.")
				continue
			}
			f.Values[x.Name] = x.Options[at].Value
			if o := x.Options[at]; fmt.Sprint(o.Value) != o.Label {
				f.Labels[x.Name] = o.Label
			}
			continue
		}
		at := slices.IndexFunc(fields, func(y whatsapp.Field) bool { return y.Name == x.Name })
		if at < 0 {
			continue
		}
		got, err := fields[at].Parse(v)
		if err != nil {
			// In the words the phone has for it; it stays on the page as typed.
			var given any = v
			if n, e := strconv.ParseFloat(strings.ReplaceAll(v, ",", ""), 64); e == nil && x.Kind == whatsapp.AppNumber {
				given = n
			}
			wrong = append(wrong, bizapps.InputWords(form, map[string]any{x.Name: given}, []string{"/" + x.Name + ": " + err.Error()})...)
			f.Values[x.Name] = v
			continue
		}
		f.Values[x.Name] = got
	}
	return strings.Join(wrong, " ")
}

// --- sending one ---

// form sends a card that needs filling in, or a company's PIN, as the form;
// false leaves the card to be sent with a link.
func (k *waCardOf) form(ctx context.Context) (bool, error) {
	c := k.c
	if k.a == nil || !k.asking() || k.wa.Config.FlowKey == nil {
		return false, nil
	}
	who := appWho{person: k.p.UserID, space: k.p.TenantID, lang: k.l}
	title := cutRunes(whatsapp.SafeText(c.Title), 80)
	switch c.View {
	case "form":
		j, err := k.s.appFormOf(ctx, who, k.a, c.Command)
		if err != nil {
			return false, nil //nolint:nilerr // the card says so itself
		}
		st := waAppForm{For: "command", Handle: c.Handle, Command: c.Command, Values: c.Values}
		data, err := k.s.waFirstPage(ctx, who, k.a, j, &st, title, c.Note)
		var no customerSendErr
		switch {
		case errors.Is(err, errWaNoForm):
			return false, nil
		case errors.As(err, &no):
			return true, k.s.waSay(unkept(ctx), k.wa, k.addr, "", "*"+whatsapp.SafeText(c.Name)+"*\n"+no.msg)
		case err != nil:
			return true, err
		}
		return k.send(ctx, whatsapp.FlowApp, whatsapp.ScreenAppDetails, data, st, "*"+whatsapp.SafeText(c.Name)+"*\n"+k.said(), k.t("tg.app.fill"))
	case "ask":
		if c.Ask == nil || c.Request == nil || len(c.Ask.Choices) > 0 {
			return false, nil
		}
		fields, err := waAskFields(c.Ask)
		if err != nil || bizapps.AsksNumber(fields) != "" {
			return false, nil //nolint:nilerr // Taskiem's own page has it
		}
		st := waAppForm{For: "answer", Handle: c.Handle, Request: c.Request.String()}
		page, err := k.s.waFormFields(ctx, who, k.a, bizapps.Command{}, c.Ask.Form, fields, nil, k.l)
		if err != nil {
			return false, nil //nolint:nilerr // as above
		}
		st.Pages = map[string][]waAppField{whatsapp.ScreenAppDetails: page}
		data, err := waFormData(whatsapp.SafeText(c.Ask.Text), k.t("wa.app.go_on"), "", page, nil)
		if err != nil {
			return false, nil //nolint:nilerr // as above
		}
		return k.send(ctx, whatsapp.FlowApp, whatsapp.ScreenAppDetails, data, st, "*"+whatsapp.SafeText(c.Name)+"*\n"+whatsapp.SafeText(c.Ask.Text), k.t("tg.app.answer"))
	case "pin":
		if c.Pin == nil || c.Request == nil {
			return false, nil
		}
		check := waPinCheck(*c, k.l)
		st := waAppForm{For: "pin", Handle: c.Handle, Request: c.Request.String(), Check: &check}
		return k.send(ctx, whatsapp.FlowAppPin, whatsapp.ScreenAppCheck, check.Data(waPinWrong(*c, k.l)), st, "*"+whatsapp.SafeText(c.Name)+"*\n"+k.said(), k.t("tg.app.pin_button"))
	}
	return false, nil
}

func waAskFields(a *appAskOut) ([]whatsapp.Field, error) {
	raw, err := json.Marshal(a.Form)
	if err != nil {
		return nil, err
	}
	fields, err := whatsapp.ToolFields(raw, nil)
	if err == nil && len(fields) != 1 {
		err = errWaNoForm
	}
	return fields, err
}

// waFirstPage makes a command's first page.
func (s *Server) waFirstPage(ctx context.Context, who appWho, a *personApp, j *appJob, st *waAppForm, title, note string) (map[string]any, error) {
	first, _, err := waFormPages(j.cmd, j.fields)
	if err != nil {
		return nil, err
	}
	page, err := s.waFormFields(ctx, who, a, j.cmd, j.form, first, st.Values, who.lang)
	if err != nil {
		return nil, err
	}
	if len(page) == 0 {
		return nil, errWaNoForm
	}
	st.Pages = map[string][]waAppField{whatsapp.ScreenAppDetails: page}
	return waFormData(title, tr(who.lang, "wa.app.go_on"), note, page, st.Values)
}

// appFormOf reads a command's form as it is now.
func (s *Server) appFormOf(ctx context.Context, who appWho, a *personApp, command string) (*appJob, error) {
	cm, ok := a.Doc.Command(command)
	if !ok {
		return nil, errAppCommandGone
	}
	j := &appJob{cmd: cm, input: map[string]any{}}
	return j, s.appDoorTx(ctx, who.person, a.Tenant, "app.look", nil, func(tx pgx.Tx) error { return s.appFormTx(ctx, tx, a, j) })
}

// send sends a form and keeps what it is for; false when WhatsApp did not
// take it (it is not published there, or their WhatsApp is old).
func (k *waCardOf) send(ctx context.Context, flow, screen string, data map[string]any, st waAppForm, body, button string) (bool, error) {
	tok, hash := whatsapp.NewFlowToken(k.p.TenantID)
	if err := k.s.tenantTx(ctx, k.p.TenantID, func(tx pgx.Tx) error {
		raw, err := k.s.sealWaApp(ctx, tx, k.p.TenantID, k.p.UserID, st)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO whatsapp_flows (token_hash, tenant_id, kind, number, phone_number_id, user_id, data, expires_at)
			VALUES ($1, $2, 'app', $3, $4, $5, $6, now() + $7::interval)`, hash, k.p.TenantID, k.addr, k.wa.Config.PhoneNumberID, k.p.UserID, raw, waPendingTTL.String())
		return err
	}); err != nil {
		return false, err
	}
	if _, err := k.wa.Client.SendFlow(ctx, k.addr, whatsapp.FlowMessage{Flow: flow, Token: tok, CTA: button, Screen: screen, Data: data, Body: body}); err != nil {
		k.s.Logger.Warn("whatsapp: sending an app's form", "err", err)
		k.s.waDropFlow(ctx, k.p.TenantID, hex.EncodeToString(hash))
		return false, nil
	}
	return true, nil
}

func (s *Server) sealWaApp(ctx context.Context, tx pgx.Tx, space, person uuid.UUID, st waAppForm) ([]byte, error) {
	raw, err := json.Marshal(st)
	if err != nil {
		return nil, err
	}
	env, err := s.sealMemberText(ctx, tx, space, person, string(raw))
	if err != nil {
		return nil, err
	}
	return json.Marshal(map[string]any{"form": env})
}

// --- the pages with a PIN ---

// waPinCheck is the page for the company's own PIN.
func waPinCheck(c appCard, l lang.Tag) whatsapp.AppCheck {
	name := whatsapp.SafeText(c.Name)
	label := tr(l, "wa.app.your_pin", "name", name)
	if utf8.RuneCountInString(label) > 20 {
		label = tr(l, "wa.app.a_pin")
	}
	title := c.Pin.For
	if title == "" {
		title = c.Title
	}
	return whatsapp.AppCheck{Title: title, Lines: waLines(waPairs(c.Pin.Pairs)), Label: label, Help: tr(l, "wa.app.pin_help", "name", cutRunes(name, 24)),
		Button: tr(l, "wa.app.go_on"), Digits: c.Pin.Digits}
}

func waPinWrong(c appCard, l lang.Tag) string {
	switch {
	case !c.Pin.Wrong:
		return ""
	case c.Pin.TriesLeft != nil:
		return tr(l, "wa.app.pin_wrong_left", "count", strconv.Itoa(*c.Pin.TriesLeft))
	}
	return tr(l, "wa.app.pin_wrong")
}

func waLines(ps []bizapps.Pair) string {
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.Label+": "+p.Value)
	}
	return strings.Join(out, "\n")
}

// waPayWhy is why a payment cannot be confirmed in the form.
type waPayWhy string

func (w waPayWhy) Error() string { return string(w) }

// waPayCheck prepares a payment an app asked for and makes the page that
// confirms it with the Taskiem PIN. A waPayWhy says why it cannot be.
func (s *Server) waPayCheck(ctx context.Context, p *Principal, c appCard, l lang.Tag) (whatsapp.AppCheck, payment, error) {
	var none whatsapp.AppCheck
	if p.youHeld != "" {
		return none, payment{}, waPayWhy(tr(l, "wa.app.pay_held"))
	}
	if !c.Pay.FromWallet {
		return none, payment{}, waPayWhy(tr(l, "wa.app.pay_bank"))
	}
	ctx = context.WithValue(ctx, ctxKey{}, p)
	no := func(err error) error {
		var pr payRefused
		if !errors.As(err, &pr) {
			return err
		}
		switch pr.code {
		case "no_pin", "pin_limit", "pin_locked", "pin_passkey_only":
			return waPayWhy(pinInTelegram(pr.code, pr.msg))
		}
		return waPayWhy(youPaysSay(l, pr))
	}
	x, err := s.youPaysPrepare(ctx, p, youPaysReq{App: &youPaysApp{PaymentID: c.Pay.ID}}, 0, "tools", "taskiem")
	if err != nil {
		return none, x, no(err)
	}
	if _, err := s.payPinCheck(ctx, p, x, false); err != nil {
		if e := s.youPaysDrop(context.WithoutCancel(ctx), p.TenantID, x.ID, "It could not be confirmed in WhatsApp."); e != nil {
			err = errors.Join(err, e)
		}
		return none, x, no(err)
	}
	from := tr(l, "wa.app.wallet")
	if rl, err := s.payRail(ctx, p.TenantID); err == nil && rl != nil {
		if have, ok := s.payBalance(ctx, p.TenantID, *rl); ok {
			from += ", " + invoicing.Naira(have)
		}
	}
	amount := invoicing.Naira(x.AmountKobo)
	lines := []bizapps.Pair{{Label: tr(l, "wa.app.to"), Value: whatsapp.SafeText(c.Pay.To)}, {Label: tr(l, "wa.app.for"), Value: whatsapp.SafeText(c.Pay.For)}, {Label: tr(l, "wa.app.from"), Value: from}}
	if x.Route == "wallet" {
		lines = append(lines, bizapps.Pair{Label: tr(l, "wa.app.fee"), Value: tr(l, "wa.app.free")})
	}
	said := waLines(lines)
	if c.Slow {
		said += "\n\n" + tr(l, "tg.app.slow_pay", "name", whatsapp.SafeText(c.Name))
	}
	return whatsapp.AppCheck{Title: amount, Lines: said, Label: tr(l, "wa.app.taskiem_pin"), Help: tr(l, "wa.app.taskiem_pin_help"),
		Button: tr(l, "tg.app.pay", "amount", amount), Digits: whatsapp.PinLength}, x, nil
}

// waPayApp answers Pay under a card: the form with the box for the Taskiem
// PIN, or why it is paid in Taskiem.
func (s *Server) waPayApp(ctx context.Context, wa *whatsapp.Platform, addr string, p *Principal, l lang.Tag, m TaskiemMessage, c appCard) error {
	if c.Pay == nil || c.Request == nil || c.State != "asked" {
		return s.waCard(ctx, wa, addr, p, l, m, "")
	}
	a, err := s.addedApp(ctx, p.UserID, c.Handle)
	if err != nil {
		return err
	}
	x, ok := c.forWhatsApp(a)
	if !ok || !a.OnWhatsApp {
		return s.waRefusedHere(l, c.Name)
	}
	away := func(why string) error {
		return s.waOpenTaskiem(ctx, wa, addr, l, tr(l, "wa.app.pay_there", "amount", invoicing.Naira(c.Pay.AmountKobo), "name", whatsapp.SafeText(c.Name), "why", why), "/you/taskiem")
	}
	if wa.Config.FlowKey == nil {
		return away("")
	}
	check, y, err := s.waPayCheck(ctx, p, x, l)
	var why waPayWhy
	if errors.As(err, &why) {
		return away(string(why))
	}
	if err != nil {
		return err
	}
	k := waCardOf{doorCard{s: s, p: p, l: l, m: m, c: &x, a: a}, wa, addr}
	st := waAppForm{For: "pay", Handle: c.Handle, Request: c.Request.String(), Payment: y.ID.String(), Check: &check}
	sent, err := k.send(ctx, whatsapp.FlowAppPin, whatsapp.ScreenAppCheck, check.Data(""), st,
		"*"+whatsapp.SafeText(c.Name)+"*\n"+tr(l, "wa.app.pay_form", "amount", invoicing.Naira(y.AmountKobo), "for", whatsapp.SafeText(x.Pay.For)), tr(l, "tg.app.pin_button"))
	if err == nil && !sent {
		if err := s.youPaysDrop(context.WithoutCancel(ctx), p.TenantID, y.ID, "WhatsApp did not take the form."); err != nil {
			return err
		}
		return away("")
	}
	return err
}

// --- what is sent back ---

// waAppNext is what a form's page led to: another page, or the end with a
// card for the chat.
type waAppNext struct {
	screen string
	data   map[string]any
	// card is for the chat, once the form is over; kept is its message when
	// the Taskiem chat has it already.
	card *appCard
	kept *TaskiemMessage
	// said is for the chat when nothing else is.
	said string
}

// waFlowApp answers a business app's form.
func (s *Server) waFlowApp(ctx context.Context, row flowRow, req whatsapp.FlowRequest) (any, int) {
	if row.user == nil || s.WhatsApp == nil {
		return nil, flowTokenInvalid
	}
	began := time.Now()
	l := s.chooseLang(ctx, uuid.Nil, row.number, "").Tag
	st, ok, err := s.waAppFormOf(ctx, row)
	if err != nil {
		s.Logger.Error("whatsapp: an app's form", "err", err)
		return nil, http.StatusInternalServerError
	}
	if !ok {
		return nil, flowTokenInvalid // what it held was erased
	}
	if shut, err := s.chatShut(ctx, *row.user, "whatsapp"); err != nil || shut {
		return nil, flowTokenInvalid
	}
	if req.Screen == whatsapp.ScreenAppCheck && st.Check == nil {
		return nil, flowTokenInvalid
	}
	if req.Screen == whatsapp.ScreenAppDone && req.Action == "data_exchange" {
		return s.waAppClosed(ctx, row, req.FlowToken), http.StatusOK
	}
	d := waDoor{s, s.WhatsApp}
	ctx = context.WithValue(ctx, talkKey{}, d.name())
	p, err := s.chatAppPrincipal(ctx, *row.user, d.name())
	if err != nil {
		s.Logger.Error("whatsapp: an app's form", "err", err)
		return nil, http.StatusInternalServerError
	}
	who := appWho{person: *row.user, space: p.TenantID, lang: l}
	a, err := s.addedApp(ctx, who.person, st.Handle)
	if err != nil || !a.OnWhatsApp {
		return nil, flowTokenInvalid
	}
	if req.Action != "data_exchange" {
		out, err := s.waAppAgain(st, req.Screen, a, l)
		if err != nil {
			return nil, flowTokenInvalid
		}
		return out, http.StatusOK
	}
	pin := req.Screen == whatsapp.ScreenAppCheck

	type result struct {
		next waAppNext
		err  error
	}
	got, late := make(chan result), make(chan struct{})
	s.background(ctx, "an app's form", func(ctx context.Context) {
		var r result
		if pin {
			r.next, r.err = s.waAppPin(ctx, p, who, st, req)
		} else {
			r.next, r.err = s.waAppFilled(ctx, row, p, who, a, &st, req)
		}
		select {
		case got <- r:
		case <-late:
			// The form was told to look in the chat.
			if r.err != nil {
				r.next = waAppNext{said: s.waAppSorry(l, r.err)}
			}
			s.waAppEnded(ctx, d, row, p, who, st, r.next)
		}
	})
	var r result
	select {
	case r = <-got:
	case <-time.After(waAppWait - time.Since(began)):
		close(late)
		if pin {
			return s.waAppClosed(ctx, row, req.FlowToken), http.StatusOK
		}
		return flowScreen(whatsapp.ScreenAppDone, whatsapp.AppDone(tr(l, "wa.app.sent", "name", whatsapp.SafeText(a.Doc.Name)), tr(l, "wa.app.sent_later", "name", whatsapp.SafeText(a.Doc.Name)), tr(l, "wa.app.back"))), http.StatusOK
	}
	if r.err != nil {
		out, err := s.waAppRefused(st, req, a, l, s.waAppSorry(l, r.err))
		if err != nil {
			return nil, flowTokenInvalid
		}
		return out, http.StatusOK
	}
	if r.next.screen != "" {
		return flowScreen(r.next.screen, r.next.data), http.StatusOK
	}
	s.background(ctx, "an app's form ended", func(ctx context.Context) { s.waAppEnded(ctx, d, row, p, who, st, r.next) })
	if pin {
		return s.waAppClosed(ctx, row, req.FlowToken), http.StatusOK
	}
	return flowScreen(whatsapp.ScreenAppDone, whatsapp.AppDone(tr(l, "wa.app.sent", "name", whatsapp.SafeText(a.Doc.Name)), tr(l, "wa.app.sent_now", "name", whatsapp.SafeText(a.Doc.Name)), tr(l, "wa.app.back"))), http.StatusOK
}

// waAppClosed ends a form.
func (s *Server) waAppClosed(ctx context.Context, row flowRow, token string) any {
	if err := s.setFlow(context.WithoutCancel(ctx), row, "done", map[string]any{}); err != nil {
		s.Logger.Error("whatsapp: closing an app's form", "err", err)
	}
	return flowDone(token)
}

// waAppFormOf opens what a form is for; false when it was erased.
func (s *Server) waAppFormOf(ctx context.Context, row flowRow) (waAppForm, bool, error) {
	var st waAppForm
	env, _ := row.data["form"].(map[string]any)
	if env == nil {
		return st, false, nil
	}
	var v any
	if err := s.tenantTx(ctx, row.tenant, func(tx pgx.Tx) error {
		var err error
		v, err = openText(ctx, s.Store.PII, tx, row.tenant, env)
		return err
	}); err != nil {
		return st, false, err
	}
	text, _ := v.(string)
	return st, json.Unmarshal([]byte(text), &st) == nil, nil
}

func (s *Server) keepWaApp(ctx context.Context, row flowRow, st waAppForm) error {
	return s.tenantTx(ctx, row.tenant, func(tx pgx.Tx) error {
		raw, err := s.sealWaApp(ctx, tx, row.tenant, *row.user, st)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE whatsapp_flows SET data = $3, updated_at = now() WHERE token_hash = $1 AND tenant_id = $2 AND status = 'open'`, row.hash, row.tenant, raw)
		return err
	})
}

// waAppAgain is a page as it was sent.
func (s *Server) waAppAgain(st waAppForm, screen string, a *personApp, l lang.Tag) (any, error) {
	return s.waAppRefused(st, whatsapp.FlowRequest{Screen: screen}, a, l, "")
}

// waAppRefused is a page again, with what is wrong said on it.
func (s *Server) waAppRefused(st waAppForm, req whatsapp.FlowRequest, a *personApp, l lang.Tag, problem string) (any, error) {
	screen := req.Screen
	if screen == "" {
		if screen = whatsapp.ScreenAppDetails; st.Check != nil && st.Pages == nil {
			screen = whatsapp.ScreenAppCheck
		}
	}
	if screen == whatsapp.ScreenAppCheck {
		if st.Check == nil {
			return nil, errWaNoForm
		}
		return flowScreen(screen, st.Check.Data(problem)), nil
	}
	data, err := waFormData(waFormTitle(st, a), tr(l, "wa.app.go_on"), problem, st.Pages[screen], st.Values)
	if err != nil || len(st.Pages[screen]) == 0 {
		return nil, errWaNoForm
	}
	return flowScreen(screen, data), nil
}

func waFormTitle(st waAppForm, a *personApp) string {
	if cm, ok := a.Doc.Command(st.Command); ok {
		return whatsapp.SafeText(cm.Label())
	}
	return whatsapp.SafeText(a.Doc.Name)
}

// waAppSorry is why something was refused, for the form.
func (s *Server) waAppSorry(l lang.Tag, err error) string {
	var se customerSendErr
	if errors.As(err, &se) {
		return se.msg
	}
	var why waPayWhy
	if errors.As(err, &why) {
		return string(why)
	}
	s.Logger.Error("whatsapp: an app's form", "err", err)
	return tr(l, "wa.app.wrong")
}

// waAppFilled takes a page of fields: the next page, or the company is
// asked.
func (s *Server) waAppFilled(ctx context.Context, row flowRow, p *Principal, who appWho, a *personApp, st *waAppForm, req whatsapp.FlowRequest) (waAppNext, error) {
	again := func(problem string) (waAppNext, error) {
		data, err := waFormData(waFormTitle(*st, a), tr(who.lang, "wa.app.go_on"), problem, st.Pages[req.Screen], st.Values)
		return waAppNext{screen: req.Screen, data: data}, err
	}
	if len(st.Pages[req.Screen]) == 0 {
		return waAppNext{}, errAppRequestGone
	}
	if st.Command != "" && (st.For == "pin" || st.For == "pay") {
		// Back from the page with the PIN, to change what was filled in: what
		// was asked for with it is let go first.
		var no customerSendErr
		if err := s.cancelApp(ctx, who, st.Request); err != nil && !errors.As(err, &no) {
			return waAppNext{}, err
		} else if err != nil {
			return waAppNext{}, errAppRequestGone // it was paid, or is over
		}
		if y, err := uuid.Parse(st.Payment); err == nil {
			if err := s.youPaysDrop(ctx, who.space, y, "Changed in WhatsApp."); err != nil {
				return waAppNext{}, err
			}
		}
		st.For, st.Request, st.Payment, st.Check = "command", "", "", nil
		if err := s.keepWaApp(ctx, row, *st); err != nil {
			return waAppNext{}, err
		}
	}
	var card appCard
	switch st.For {
	case "answer":
		m, err := s.requestCard(ctx, p, uuid.MustParse(st.Request))
		if err != nil {
			return waAppNext{}, err
		}
		if m == nil {
			return waAppNext{}, errAppRequestGone
		}
		_, k, err := s.keptAppCard(ctx, p, m.ID.String())
		if err != nil || k.Ask == nil {
			return waAppNext{}, errAppRequestGone
		}
		fields, err := waAskFields(k.Ask)
		if err != nil {
			return waAppNext{}, errAppRequestGone
		}
		if wrong := st.taken(req.Screen, k.Ask.Form, fields, req.Data); wrong != "" {
			return again(wrong)
		}
		if card, err = s.answerApp(ctx, who, st.Request, st.Values[k.Ask.Name]); err != nil {
			return waAppNext{}, err
		}
	case "command":
		j, err := s.appFormOf(ctx, who, a, st.Command)
		if errors.Is(err, errAppCommandGone) {
			return waAppNext{}, errAppRequestGone
		}
		if err != nil {
			return waAppNext{}, err
		}
		if j.cmd.Lends() {
			return waAppNext{}, s.waRefusedHere(who.lang, a.Doc.Name)
		}
		if wrong := st.taken(req.Screen, j.form, j.fields, req.Data); wrong != "" {
			return again(wrong)
		}
		if _, more, err := waFormPages(j.cmd, j.fields); err != nil {
			return waAppNext{}, errAppRequestGone
		} else if req.Screen == whatsapp.ScreenAppDetails && len(more) > 0 {
			page, err := s.waFormFields(ctx, who, a, j.cmd, j.form, more, st.Values, who.lang)
			if err != nil {
				return waAppNext{}, err
			}
			if len(page) > 0 {
				st.Pages[whatsapp.ScreenAppMore] = page
				if err := s.keepWaApp(ctx, row, *st); err != nil {
					return waAppNext{}, err
				}
				data, err := waFormData(waFormTitle(*st, a), tr(who.lang, "wa.app.go_on"), "", page, st.Values)
				return waAppNext{screen: whatsapp.ScreenAppMore, data: data}, err
			}
		}
		if card, err = s.askAppAs(ctx, who, a, st.Command, st.Values, st.Labels); err != nil {
			return waAppNext{}, err
		}
		if card.View == "form" {
			note := card.Note
			if note == "" {
				note = tr(who.lang, "wa.app.not_fit")
			}
			return again(note)
		}
	default:
		return waAppNext{}, errAppRequestGone
	}
	return s.waAppCheckNext(ctx, row, p, who, a, st, card)
}

// waAppCheckNext goes from a card to the page with a PIN when it asks for
// one; else the form is over.
func (s *Server) waAppCheckNext(ctx context.Context, row flowRow, p *Principal, who appWho, a *personApp, st *waAppForm, card appCard) (waAppNext, error) {
	over := waAppNext{card: &card}
	_, ok := card.forWhatsApp(a)
	if !ok || card.Request == nil {
		return over, nil
	}
	next := *st
	next.Request = card.Request.String()
	if card.View != "pin" && card.View != "pay" {
		return over, nil
	}
	// Their Taskiem chat has it from here, should they leave the form. Read
	// back, a payment's card says what can be done with it now.
	m, err := s.keepAppCard(ctx, who, card)
	if err != nil {
		return over, err
	}
	over.kept = &m
	one := []TaskiemMessage{m}
	if err := s.fillApps(ctx, p, one); err != nil {
		return over, err
	}
	now, ok := readAppCard(one[0])
	if !ok {
		return over, nil
	}
	x, ok := now.forWhatsApp(a)
	if !ok {
		return over, nil
	}
	switch {
	case card.View == "pin" && card.Pin != nil:
		check := waPinCheck(x, who.lang)
		next.For, next.Check = "pin", &check
	case card.View == "pay" && card.Pay != nil && card.State == "asked":
		check, y, err := s.waPayCheck(ctx, p, x, who.lang)
		var why waPayWhy
		if errors.As(err, &why) {
			return over, nil // the card's Pay says why
		}
		if err != nil {
			return over, err
		}
		next.For, next.Check, next.Payment = "pay", &check, y.ID.String()
	default:
		return over, nil
	}
	if err := s.keepWaApp(ctx, row, next); err != nil {
		return over, err
	}
	*st = next
	problem := ""
	if card.View == "pin" {
		problem = waPinWrong(x, who.lang)
	}
	return waAppNext{screen: whatsapp.ScreenAppCheck, data: next.Check.Data(problem)}, nil
}

// waAppPin takes the page with a PIN. The PIN is on nothing that is kept.
func (s *Server) waAppPin(ctx context.Context, p *Principal, who appWho, st waAppForm, req whatsapp.FlowRequest) (waAppNext, error) {
	pin, _ := req.Data["pin"].(string)
	again := func(problem string) waAppNext {
		return waAppNext{screen: whatsapp.ScreenAppCheck, data: st.Check.Data(problem), said: problem}
	}
	if st.For == "pay" {
		return s.waAppPaid(ctx, p, who, st, pin, again)
	}
	if st.For == "agree" {
		return s.waAppAgreed(ctx, p, who, st, pin, again)
	}
	card, err := s.pinApp(ctx, who, st.Request, func(key bizapps.PinKey, number string) (string, error) { return bizapps.LockPIN(pin, key, number) })
	if err != nil {
		return waAppNext{}, err
	}
	if card.View == "pin" && card.Pin != nil && card.Pin.Wrong {
		if _, err := s.keepAppCard(ctx, who, card); err != nil {
			return waAppNext{}, err
		}
		return again(waPinWrong(card, who.lang)), nil
	}
	return waAppNext{card: &card}, nil
}

// waAppPaid confirms the one payment the form was made for. Its card comes
// when the company has answered to it, as from anywhere it is paid.
func (s *Server) waAppPaid(ctx context.Context, p *Principal, who appWho, st waAppForm, pin string, again func(string) waAppNext) (waAppNext, error) {
	r, err := http.NewRequestWithContext(context.WithValue(ctx, ctxKey{}, p), http.MethodPost, "/v1/me/payments/"+st.Payment+"/confirm", http.NoBody)
	if err != nil {
		return waAppNext{}, err
	}
	id, err := uuid.Parse(st.Payment)
	if err != nil {
		return waAppNext{}, errAppRequestGone
	}
	if p.youHeld != "" {
		return waAppNext{}, waPayWhy(tr(who.lang, "wa.app.pay_held"))
	}
	_, err = s.payByPin(r, id, pin, false, confirmIn{})
	var pr payRefused
	switch {
	case err == nil:
		return waAppNext{}, nil
	case errors.Is(err, errPayerOK):
		return waAppNext{}, err
	case errors.As(err, &pr) && pr.code == "not_prepared":
		// Sent twice: it was paid the first time, or is not to be paid now.
		var status string
		if e := s.tenantTx(ctx, p.TenantID, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT status FROM payments WHERE id = $1`, id).Scan(&status)
		}); e != nil {
			return waAppNext{}, e
		}
		if status != "cancelled" && status != "failed" {
			return waAppNext{}, nil
		}
		return waAppNext{}, waPayWhy(youPaysSay(who.lang, pr))
	case errors.As(err, &pr) && pr.code == "pin_wrong":
		return again(pr.msg), nil
	case errors.As(err, &pr):
		return waAppNext{}, waPayWhy(youPaysSay(who.lang, pr))
	case errors.Is(err, pgx.ErrNoRows):
		return waAppNext{}, errAppRequestGone
	}
	return waAppNext{}, err
}

// waAppEnded puts what a form led to in the chat: its card, or, when the
// form could not wait for it, what was to be on its next page.
func (s *Server) waAppEnded(ctx context.Context, d waDoor, row flowRow, p *Principal, who appWho, st waAppForm, next waAppNext) {
	err := func() error {
		if next.card != nil {
			m, err := next.kept, error(nil)
			if m == nil {
				var one TaskiemMessage
				one, err = s.keepAppCard(ctx, who, *next.card)
				m = &one
			}
			if err != nil {
				return err
			}
			return d.card(ctx, row.number, p, who.lang, *m, "")
		}
		if next.screen == whatsapp.ScreenAppMore {
			// The next page came too late: the form again, with what it has.
			return s.waSay(unkept(ctx), d.wa, row.number, "", tr(who.lang, "wa.app.slow"), whatsapp.Button{ID: appPrefix + "x:" + st.Handle + ":" + st.Command, Title: tr(who.lang, "tg.app.again")})
		}
		if next.screen == "" && next.said == "" {
			return nil
		}
		m := whatsapp.Message{Text: next.said}
		if m.Text == "" {
			m.Text = tr(who.lang, "wa.app.go_on_here")
		}
		if next.screen == whatsapp.ScreenAppCheck || st.Request != "" {
			m.Buttons = []whatsapp.Button{{ID: appPrefix + "q:" + st.Request, Title: tr(who.lang, "wa.app.open_form")}}
		}
		if st.For == "agree" {
			m.Buttons = []whatsapp.Button{{ID: appPrefix + actAgree + ":" + st.Card, Title: tr(who.lang, "wa.app.open_form")}}
		}
		if next.screen == whatsapp.ScreenAppDetails && next.said == "" {
			m = whatsapp.Message{Text: tr(who.lang, "wa.app.not_fit"), Buttons: []whatsapp.Button{{ID: appPrefix + "x:" + st.Handle + ":" + st.Command, Title: tr(who.lang, "tg.app.again")}}}
		}
		_, err := d.wa.Send(unkept(ctx), row.number, m)
		return err
	}()
	if err != nil && !errors.Is(err, whatsapp.ErrWindowClosed) {
		s.Logger.Warn("whatsapp: what an app's form led to was not sent", "err", err)
	}
}
