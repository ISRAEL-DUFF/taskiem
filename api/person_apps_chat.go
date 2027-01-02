package api

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/ai/understand"
	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Business apps in the Taskiem chat on You (docs/spec/business-apps.md
// §13): "/gorro", "/gorro balance", "/gorro save 5000 for rent", and plain
// words. The word after "/" is exact; the model reads the rest, told only
// of the apps this person added, each command as its company described it
// (data, never instructions), and can answer only with one of them. Words
// alone start only what answers at once, of an app that was named; anything
// else is shown first, or offered. Nothing an app answers is given to the
// model.

// appCard is a message of kind "app": its text, as JSON. What was answered
// stays as it was, with its time; only how a yes, or a workflow, stands is
// read again (fillApps).
type appCard struct {
	V int `json:"v"`
	// View: answer, sorry, form, confirm, pay, waiting, unknown, trouble,
	// pick, add, remove or help; and from an app that needs more: ask, pin, link
	// (it does not know them: bring the account you have) and code (the one
	// the company sent, to bring it).
	View    string    `json:"view"`
	Handle  string    `json:"handle"`
	Name    string    `json:"name"`
	Colour  string    `json:"colour,omitempty"`
	At      time.Time `json:"at"`
	Command string    `json:"command,omitempty"`
	// Title is the command, in words.
	Title string `json:"title,omitempty"`
	// Request is the request's number, for yes, no and asking again.
	Request *uuid.UUID `json:"request,omitempty"`
	// Reads: it changes nothing, so it may be asked again as it was.
	Reads  bool            `json:"reads,omitempty"`
	Answer *bizapps.Answer `json:"answer,omitempty"`
	// Full is the longer answer, of view full: never kept in the chat.
	Full    *bizapps.Full    `json:"full,omitempty"`
	Sorry   string           `json:"sorry,omitempty"`
	Buttons []bizapps.Button `json:"buttons,omitempty"`
	Form    map[string]any   `json:"form,omitempty"`
	Values  map[string]any   `json:"values,omitempty"`
	Pairs   []bizapps.Pair   `json:"pairs,omitempty"`
	// State, of confirm, waiting and unknown: asking, working, done, sorry,
	// trouble, unknown, lost (unknown for so long that it cannot be asked
	// about here again), cancelled or expired.
	State string `json:"state,omitempty"`
	// Trouble: down, slow, refused, nonsense, gone (the command), paused,
	// closed, stopped (by Taskiem, with why in Note) or unheard (stopped, for
	// it confirmed no payment for a week). A form's Note is
	// what did not fit in it.
	Trouble string          `json:"trouble,omitempty"`
	Note    string          `json:"note,omitempty"`
	Last    *bizapps.Answer `json:"last,omitempty"`
	LastAt  *time.Time      `json:"last_at,omitempty"`
	Help    *bizapps.Help   `json:"help,omitempty"`
	Options []appOption     `json:"options,omitempty"`
	App     *appOut         `json:"app,omitempty"`
	// Of ask, pin, link and code (person_apps_turns.go). Turn is which turn
	// of the request it was shown at: a card whose request went on is over.
	Turn int         `json:"turn,omitempty"`
	Ask  *appAskOut  `json:"ask,omitempty"`
	Pin  *appPinOut  `json:"pin,omitempty"`
	Code *appCodeOut `json:"code,omitempty"`
	// Tell is what kind of message it is, of view told: one the company
	// started (person_apps_tell.go). Its State and Until are an ask's.
	Tell *appTellOut `json:"tell,omitempty"`
	// Pay is a payment it asked for, of view pay (person_apps_pay.go). Its
	// State: asked, paying (on its way), telling, checking (the company has
	// not said it has it yet), later (it answers later), paid, untold (it
	// never said), declined, cancelled or expired.
	Pay *appPayOut `json:"pay,omitempty"`
	// Agree is a repeated payment, of view agree (they are asked to agree to
	// it) and of view repeat, with what Repeat says became of it
	// (person_apps_repeat.go).
	Agree  *appAgreeOut   `json:"agree,omitempty"`
	Repeat *appRepeatCard `json:"repeat,omitempty"`
	// Of waiting for the company's later answer: until when, and its own
	// word for giving up.
	Until *time.Time `json:"until,omitempty"`
	Stop  string     `json:"stop,omitempty"`
	// ClosesOn is the last day the app answers (2027-01-31), once its
	// business said so. View closing says that by itself, and staying that it
	// does not close after all.
	ClosesOn string `json:"closes_on,omitempty"`
	// Slow, of its home card and of a payment that is asked for: its system
	// confirms nothing for anyone now. They can pay, and it may take longer.
	Slow bool `json:"slow,omitempty"`
	// Words is the same in words, for an app too old to draw it.
	Words string `json:"words"`
}

// appOption is a command offered: pressed, it is asked with its values.
type appOption struct {
	Handle  string         `json:"handle"`
	Name    string         `json:"name"`
	Colour  string         `json:"colour,omitempty"`
	Command string         `json:"command"`
	Title   string         `json:"title"`
	About   string         `json:"about,omitempty"`
	Values  map[string]any `json:"values,omitempty"`
}

func newAppCard(a *personApp) appCard {
	return appCard{V: 1, Handle: a.Handle, Name: a.Doc.Name, Colour: a.Doc.Colour, At: time.Now().UTC(), ClosesOn: a.closes()}
}

// off is an app that answers nobody now, with the company's own phone and
// address: people can always reach the company itself.
func (c appCard) off(a *personApp) appCard {
	c.View, c.Trouble, c.Note = "trouble", a.Status, strOr(a.Note)
	c.Help = &a.Doc.Help
	return c
}

// pick is what the app does, to choose from.
func (c appCard) pick(a *personApp, values map[string]any) appCard {
	c.View = "pick"
	for _, x := range a.commands() {
		c.Options = append(c.Options, appOption{Handle: a.Handle, Name: a.Doc.Name, Colour: a.Doc.Colour, Command: x.Name, Title: x.Title, About: x.About, Values: values})
	}
	return c
}

// photoMark tells one photo from another in the same place of the same
// request: a preview's from the answer's.
func photoMark(link string) string {
	sum := sha256.Sum256([]byte(link))
	return hex.EncodeToString(sum[:6])
}

// shown is an answer with nothing on it that only Taskiem is to know: a
// photo is found by a token, and Open is offered where there is one.
func (c *appCard) shown() {
	id := ""
	if c.Request != nil {
		id = c.Request.String()
	}
	hide := func(r *bizapps.Reply) {
		for i, p := range r.Photos() {
			if p.Link != "" {
				p.Link, p.Token = "", id+"."+strconv.Itoa(i)+"."+photoMark(p.Link)
			}
		}
	}
	if c.Answer != nil && (c.Answer.Photo != nil || c.Answer.Open) {
		a := *c.Answer
		a.Open = a.Open && c.View == "answer" && c.Reads && id != ""
		if a.Photo != nil {
			p := *a.Photo
			if a.Photo = &p; id == "" {
				a.Photo = nil
			}
		}
		c.Answer = &a
		hide(&bizapps.Reply{Answer: &a})
	}
	if c.Full != nil {
		hide(&bizapps.Reply{Full: c.Full})
	}
	if c.Last != nil {
		l := *c.Last
		l.Photo, l.Open, c.Last = nil, false, &l
	}
}

// reply puts what the company said on the card. A button's values stay
// here: the phone is given a token that finds them, so what a company put
// on a button cannot be changed on the way.
func (c *appCard) reply(r bizapps.Reply) {
	raw, _ := json.Marshal(r)
	var own bizapps.Reply
	_ = json.Unmarshal(raw, &own)
	for i, b := range own.Buttons() {
		if b.Command != "" && c.Request != nil {
			b.Token = c.Request.String() + "." + strconv.Itoa(i)
		}
		if b.Share != nil && c.Request != nil {
			b.Token = c.Request.String() + "." + strconv.Itoa(i)
		}
		b.Input, b.Share = nil, b.Share.Known()
	}
	c.View = "answer"
	if own.Sorry != nil {
		c.View, c.Sorry, c.Buttons = "sorry", own.Sorry.Text, own.Sorry.Buttons
		return
	}
	if own.Full != nil {
		c.View, c.Full = "full", own.Full
		return
	}
	c.Answer = own.Answer
	if c.Answer == nil {
		c.Answer = &bizapps.Answer{Type: bizapps.TypeText, Text: "Done."}
	}
}

// inWords is the card in words.
func (c *appCard) inWords() string {
	var out []string
	switch c.View {
	case "answer", "confirm":
		if c.Answer != nil {
			out = append(out, c.Answer.Words())
		}
		if c.View == "confirm" {
			if c.Answer == nil {
				out = append(out, c.Title)
				for _, p := range c.Pairs {
					out = append(out, p.Label+": "+p.Value)
				}
			}
			out = append(out, "Update Taskiem to say yes or no.")
		}
	case "told":
		out = append(out, c.Answer.Words())
		if c.Tell.Yes != "" {
			out = append(out, "Update Taskiem to answer "+c.Tell.Yes+" or "+c.Tell.No+".")
		}
	case "full":
		out = append(out, c.Full.Title)
		for i := range c.Full.Sections {
			out = append(out, c.Full.Sections[i].Words())
		}
	case "sorry":
		out = append(out, c.Sorry)
	case "closing":
		out = append(out, c.Name+" closes its app on "+appDay(c.ClosesOn)+". You can use it until then.", "What you have with "+c.Name+" stays with "+c.Name+".")
	case "staying":
		out = append(out, c.Name+" is not closing its app after all.")
	case "trouble":
		switch c.Trouble {
		case "nonsense":
			out = append(out, c.Name+" sent something we could not show.")
		case "paused":
			out = append(out, c.Name+" has paused its app.")
		case "closed":
			out = append(out, c.Name+" has closed its app.")
		case "stopped":
			out = append(out, "Taskiem has paused "+c.Name+". "+c.Note)
		case "unheard":
			out = append(out, c.Name+" has not confirmed payments for a week, so we stopped its app.", "What you have there stays with "+c.Name+". Talk to them about your money.")
		case "gone":
			out = append(out, c.Name+" cannot do that now.")
		case appUnfinished:
			out = append(out, c.Name+" did not finish this. Some of it may have been done: ask "+c.Name+" before you try again.")
		default:
			out = append(out, c.Name+" is not answering now.")
		}
		for _, p := range c.Pairs {
			out = append(out, p.Label+": "+p.Value+".")
		}
	case "form":
		out = append(out, cmp.Or(c.Note, "It needs a few details first."), "Update Taskiem to fill them in.")
	case "unknown":
		out = append(out, "We do not know yet whether "+c.Name+" did this.")
	case "waiting":
		out = append(out, cmp.Or(c.Note, c.Name+" is working on it."))
	case "pay":
		out = append(out, c.appPayWords()...)
	case "agree", "repeat":
		out = append(out, c.agreeWords()...)
	case "ask":
		out = append(out, c.Ask.inWords()...)
	case "pin":
		out = append(out, "It asks for your "+c.Name+" PIN. Update Taskiem to enter it, and never write it in a chat.")
	case "not_yours":
		out = append(out, c.notYoursWords()...)
	case "link", "code":
		out = append(out, "Update Taskiem to bring your "+c.Name+" account here.")
	default:
		out = append(out, "Update Taskiem to use "+c.Name+" here.")
	}
	if c.Slow && c.View != "pay" {
		out = append(out, "It is slow to confirm payments right now. You can still pay.")
	}
	return strings.TrimSpace(c.Name + "\n" + strings.Join(out, "\n"))
}

// keepAppCard keeps a card in the person's Taskiem chat, and gives it as
// the message it is.
func (s *Server) keepAppCard(ctx context.Context, who appWho, card appCard) (TaskiemMessage, error) {
	if !who.inside() {
		return s.keepAppCardFor(ctx, who, card)
	}
	// Of a business: in the chat of who asked, else of all who use the app.
	readers := []uuid.UUID{who.by}
	if appInsideOf(ctx) == nil {
		tenant, err := s.appTenantOf(ctx, who.person, card.Handle)
		if err != nil {
			return TaskiemMessage{}, err
		}
		if readers, err = s.appReaders(ctx, tenant, who); err != nil {
			return TaskiemMessage{}, err
		}
	}
	var first TaskiemMessage
	for i, by := range readers {
		one, to := card, who
		to.by = by
		if err := s.pinNotTheirs(ctx, to, &one); err != nil {
			return first, err
		}
		m, err := s.keepAppCardFor(ctx, to, one)
		if err != nil {
			return first, err
		}
		if i == 0 || !first.kept {
			first = m
		}
	}
	return first, nil
}

func (s *Server) keepAppCardFor(ctx context.Context, who appWho, card appCard) (TaskiemMessage, error) {
	card.shown()
	card.Words = card.inWords()
	raw, err := json.Marshal(card)
	if err != nil {
		return TaskiemMessage{}, err
	}
	id := s.keepHistory(ctx, who.space, who.reader(), "web", false, "app", string(raw), nil)
	kept := id != uuid.Nil
	if !kept {
		id = uuid.Must(uuid.NewV7())
	}
	m := TaskiemMessage{ID: id, Channel: "web", Kind: "app", Text: string(raw), CreatedAt: time.Now().UTC(), kept: kept}
	if live := liveOf(ctx); live != nil && live.user == who.reader() {
		live.add(m)
	}
	return m, nil
}

// fillAppDays has the cards of an app say the day it closes as it is now:
// one set since, moved, or let go; and a home card, that its system confirms
// payments again.
func (s *Server) fillAppDays(ctx context.Context, person uuid.UUID, msgs []TaskiemMessage) error {
	var days map[string]string
	var held map[string]bool
	for i := range msgs {
		m := &msgs[i]
		var c appCard
		if m.Kind != "app" || m.Text == pii.Erased || json.Unmarshal([]byte(m.Text), &c) != nil {
			continue
		}
		if days == nil {
			apps, err := s.personApps(ctx, person)
			if err != nil {
				return err
			}
			days, held = map[string]string{}, map[string]bool{}
			for j := range apps {
				days[apps[j].Handle], held[apps[j].Handle] = apps[j].closes(), apps[j].Held
			}
		}
		day, has := days[c.Handle]
		again := has && c.Slow && !held[c.Handle]
		if !has || (day == c.ClosesOn || c.View == "staying") && !again {
			continue
		}
		if c.Slow = c.Slow && !again; c.View == "staying" {
			day = c.ClosesOn
		}
		if c.ClosesOn = day; day == "" && c.View == "closing" {
			c.View = "staying"
		}
		c.Words = c.inWords()
		raw, err := json.Marshal(c)
		if err != nil {
			return err
		}
		m.Text = string(raw)
	}
	return nil
}

// fillApps puts on each app card what is so now, where that can change: a
// yes that was given, a "yes?" that waited too long, a workflow that
// answered since. Everything else is as it was answered.
func (s *Server) fillApps(ctx context.Context, p *Principal, msgs []TaskiemMessage) error {
	if p == nil || p.UserID == uuid.Nil || !slices.ContainsFunc(msgs, func(m TaskiemMessage) bool { return m.Kind == "app" }) {
		return nil
	}
	ctx, person, err := s.customerOfChat(ctx, p)
	if err != nil {
		return err
	}
	if err := s.fillAppDays(ctx, person, msgs); err != nil {
		return err
	}
	type held struct {
		at   int
		card appCard
	}
	var cards, pays, agrees []held
	var ids []uuid.UUID
	for i, m := range msgs {
		if m.Kind != "app" || m.Text == pii.Erased {
			continue
		}
		var c appCard
		if json.Unmarshal([]byte(m.Text), &c) != nil {
			continue
		}
		if c.Agree != nil && (c.View == "agree" || c.View == "repeat" && c.Repeat != nil) {
			agrees = append(agrees, held{i, c})
			continue
		}
		if c.Request == nil {
			continue
		}
		if c.View == "pay" && c.Pay != nil {
			pays = append(pays, held{i, c})
			continue
		}
		if !slices.Contains([]string{"confirm", "waiting", "unknown", "ask", "pin", "link", "code", "told"}, c.View) {
			continue
		}
		if c.View == "told" && c.State == "" {
			continue // it asks nothing
		}
		cards = append(cards, held{i, c})
		ids = append(ids, *c.Request)
	}
	repeats := make([]*appCard, len(agrees))
	for i := range agrees {
		repeats[i] = &agrees[i].card
	}
	if err := s.fillAgreements(ctx, person, repeats); err != nil {
		return err
	}
	for i, c := range repeats {
		c.Words = c.inWords()
		raw, err := json.Marshal(c)
		if err != nil {
			return err
		}
		msgs[agrees[i].at].Text = string(raw)
	}
	at := make([]*appCard, len(pays))
	for i := range pays {
		at[i] = &pays[i].card
	}
	over, err := s.fillAppPays(ctx, p, at)
	if err != nil {
		return err
	}
	for i, c := range at {
		c.shown()
		c.Words = c.inWords()
		raw, err := json.Marshal(c)
		if err != nil {
			return err
		}
		m := &msgs[pays[i].at]
		if m.Text = string(raw); over[c] {
			if err := s.rekeepAppCard(ctx, p, m.ID, m.Text); err != nil {
				s.Logger.Warn("apps: keeping what a payment ended with", "err", err)
			}
		}
	}
	if len(cards) == 0 {
		return nil
	}
	type stands struct {
		tenant uuid.UUID
		state  string
		tries  int
		run    *uuid.UUID
		at     time.Time
		cust   *string
		reads  bool
		// as it is now, and at which turn
		nowIs string
		turn  int
		said  *bool
	}
	now := map[uuid.UUID]stands{}
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, tenant_id, state, tries, run_id, CASE WHEN state = 'asking' THEN COALESCE(needs_at, created_at) ELSE COALESCE(ended_at, created_at) END, customer_id, reads, `+appStateNow+`, turn, said FROM app_requests WHERE id = ANY ($1) AND person_id = $2`, ids, person)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id uuid.UUID
			var x stands
			if err := rows.Scan(&id, &x.tenant, &x.state, &x.tries, &x.run, &x.at, &x.cust, &x.reads, &x.nowIs, &x.turn, &x.said); err != nil {
				return err
			}
			now[id] = x
		}
		return rows.Err()
	}); err != nil {
		return err
	}
	for _, h := range cards {
		c, ended := h.card, false
		x, ok := now[*c.Request]
		switch {
		case ok && c.View == "told":
			c.State, c.Tell.Said = x.nowIs, x.said
		case !ok:
			c.State = "expired"
		case x.state == "asking" && time.Since(x.at) > appAskFor:
			c.State = "expired"
		case x.state == "working" && x.run == nil && time.Since(x.at) > appStuck:
			c.State = "unknown"
		default:
			c.State = x.state
		}
		if c.View == "told" {
			// As it stands, whatever became of it.
		} else if ok && (c.Turn > 0 || c.Until != nil) {
			// Asked for more, or promised for later: as it stands now.
			if c.State = x.nowIs; c.Turn > 0 && x.nowIs != "expired" && x.nowIs != "cancelled" && (x.nowIs != "needs" || appCardTurn(x.tries, x.turn) != c.Turn) {
				c.State = "answered"
			}
		} else if ok && c.State == "unknown" && time.Since(x.at) > appInputKept {
			c.State = "lost"
		}
		if c.View != "told" && c.State == "paying" {
			// It asked to be paid, on a card of its own.
			c.State = "done"
		}
		if ok && c.View != "told" && c.Turn == 0 && x.state == "working" && (c.State == "unknown" || c.State == "lost") {
			// Cut off after the yes, before any card said how it ended: this
			// one says so, and asks again under the same number.
			c.View, c.Answer, c.Pairs = "unknown", nil, nil
		}
		if ok && c.View == "waiting" && x.run != nil {
			if err := s.fillAppRun(ctx, p, x.tenant, *x.run, x.state, strOr(x.cust), x.reads, &c); err != nil {
				s.Logger.Warn("apps: reading a workflow's answer", "err", err)
			}
			ended = c.View != "waiting"
		}
		c.Words = c.inWords()
		raw, err := json.Marshal(c)
		if err != nil {
			return err
		}
		msgs[h.at].Text = string(raw)
		if ended {
			// Kept as it ended: the run and what was sealed go before the
			// chat does.
			if err := s.rekeepAppCard(ctx, p, msgs[h.at].ID, string(raw)); err != nil {
				s.Logger.Warn("apps: keeping a workflow's answer", "err", err)
			}
		}
	}
	return nil
}

// rekeepAppCard keeps a card again, as it is now.
func (s *Server) rekeepAppCard(ctx context.Context, p *Principal, id uuid.UUID, text string) error {
	return s.tenantTx(context.WithoutCancel(ctx), p.TenantID, func(tx pgx.Tx) error {
		sealed, err := s.sealMemberText(ctx, tx, p.TenantID, p.UserID, text)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE chat_history SET body = $2 WHERE id = $1 AND tenant_id = $3 AND user_id = $4 AND kind = 'app'`, id, sealed, p.TenantID, p.UserID)
		return err
	})
}

// fillAppRun fills in a card that waited for a workflow, once it ended.
func (s *Server) fillAppRun(ctx context.Context, p *Principal, tenant, run uuid.UUID, state, customer string, reads bool, c *appCard) error {
	reply, t, ended, err := s.appToolReply(ctx, tenant, customer, run, reads, false)
	if err != nil {
		return err
	}
	if !ended {
		if state != "needs" && state != "paying" {
			return nil
		}
		// It asks the person something on the way.
		_, person, err := s.customerOfChat(ctx, p)
		if err != nil {
			return err
		}
		apps, err := s.personApps(ctx, person)
		if err != nil {
			return err
		}
		for i := range apps {
			if apps[i].Tenant == tenant {
				if _, err := s.appRunAsks(ctx, &apps[i], *c.Request, c); err != nil {
					return err
				}
			}
		}
		if c.View == "pay" {
			_, err = s.fillAppPays(ctx, p, []*appCard{c})
		}
		if err == nil && !p.you {
			err = s.pinNotTheirs(ctx, appWho{person: person, space: p.TenantID, by: p.UserID}, c)
		}
		return err
	}
	if state == "working" {
		end := "done"
		if t != nil {
			end = "trouble"
		}
		j := &appJob{id: *c.Request, cust: bizapps.Customer{ID: customer}}
		if err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error { return s.keepAppAnswer(ctx, tx, tenant, j, end, reply, t, 0) }); err != nil {
			return err
		}
	}
	c.State = ""
	if t == nil || t.Kind != appUnfinished {
		c.Help = nil
	}
	if t != nil {
		c.View, c.Trouble = "trouble", t.Kind
		return nil //nolint:nilerr // told on the card, not to the caller
	}
	c.reply(reply)
	return nil
}

// --- words ---

func (c *chat) appWho() appWho {
	if !c.p.you {
		return appWho{person: c.tenant.ID, space: c.tenant.ID, by: c.p.UserID, lang: c.lang.Tag}
	}
	return appWho{person: c.p.UserID, space: c.tenant.ID, lang: c.lang.Tag}
}

// sayApp keeps a card as the answer.
func (s *Server) sayApp(ctx context.Context, c *chat, card appCard, err error) error {
	var se customerSendErr
	if errors.As(err, &se) {
		return c.say(ctx, s, se.msg)
	}
	if err != nil {
		return err
	}
	if c.note != "" {
		note := c.note
		c.note = ""
		if err := s.waSay(ctx, c.ch, c.addr, c.tenant.Name, note); err != nil {
			return err
		}
	}
	_, err = s.keepAppCard(ctx, c.appWho(), card)
	return err
}

// waApps reads "/name …", and "name …" for an app the person added; false
// when the message starts with no app's word.
func (s *Server) waApps(ctx context.Context, c *chat, text string) (bool, error) {
	if c.in.Reply != "" || c.p == nil || !c.p.you {
		return false, nil
	}
	handle, rest, slash := bizapps.ReadHandle(text)
	if !slash {
		first, after, _ := strings.Cut(strings.TrimSpace(text), " ")
		first = lang.Fold(strings.Trim(first, ".,!?:;"))
		if len(first) < 3 {
			return false, nil
		}
		apps, err := s.personApps(ctx, c.p.UserID)
		if err != nil {
			return true, err
		}
		i := slices.IndexFunc(apps, func(a personApp) bool { return a.Handle == first })
		if i < 0 {
			return false, nil
		}
		handle, rest = first, strings.TrimSpace(after)
	}
	a, err := s.lookForApp(ctx, c.p.UserID, handle)
	var se customerSendErr
	if errors.As(err, &se) && se.code == http.StatusTooManyRequests {
		return true, c.say(ctx, s, se.msg)
	}
	if errors.As(err, &se) {
		return true, c.say(ctx, s, c.t("you.app.none", "handle", handle))
	}
	if err != nil {
		return true, err
	}
	card := newAppCard(a)
	if !a.Added {
		if a.Status != "live" {
			return true, s.sayApp(ctx, c, s.offApp(ctx, c.p.UserID, a, card), nil)
		}
		if no, isNo := a.insideCard(ctx); isNo {
			return true, s.sayApp(ctx, c, no, nil)
		}
		o := a.out()
		card.View, card.App = "add", &o
		return true, s.sayApp(ctx, c, card, nil)
	}
	return true, s.waAppOpen(ctx, c, a, rest)
}

// waAppOpen answers what came after an added app's word.
func (s *Server) waAppOpen(ctx context.Context, c *chat, a *personApp, rest string) error {
	card := newAppCard(a)
	word, more, _ := strings.Cut(rest, " ")
	word = strings.ToLower(strings.TrimRight(word, ".,!?:;"))
	switch {
	case rest == "":
		card, err := s.openApp(ctx, c.appWho(), a)
		return s.sayApp(ctx, c, card, err)
	case word == "remove" && more == "":
		card.View = "remove"
		return s.sayApp(ctx, c, card, nil)
	case (word == "help" || word == "settings" || word == "report") && more == "":
		o := a.out()
		card.View, card.App, card.Help = "help", &o, &a.Doc.Help
		return s.sayApp(ctx, c, card, nil)
	}
	if a.Status != "live" {
		return s.sayApp(ctx, c, s.offApp(ctx, c.appWho().person, a, card), nil)
	}
	if cm, ok := a.Doc.Command(word); ok {
		return s.waAppWords(ctx, c, a, cm, more)
	}
	// The rest in their own words: the model chooses among this app's
	// commands, and nothing else.
	c.onlyApp = a
	defer func() { c.onlyApp = nil }()
	got, err := s.askModel(ctx, c, rest)
	if err != nil {
		return err
	}
	if got != nil && got.res.Kind == understand.Tool && got.outcome != "refused" {
		return s.waAppProposed(ctx, c, got.res)
	}
	return s.sayApp(ctx, c, card.pick(a, nil), nil)
}

// waAppWords starts an app's command named exactly, the words after it read
// into its form: straight in when it has one field, else by the model.
func (s *Server) waAppWords(ctx context.Context, c *chat, a *personApp, cm bizapps.Command, words string) error {
	fields, err := s.appFieldsOf(ctx, c.appWho().person, a, cm)
	if err != nil {
		return s.sayApp(ctx, c, appCard{}, err)
	}
	words = strings.TrimSpace(words)
	var said map[string]string
	switch {
	case words == "" || len(fields) == 0:
	case len(fields) == 1:
		said = map[string]string{fields[0].Name: words}
	default:
		if s.limiter("wa-understand:"+c.tenant.ID.String()+":"+c.addr, time.Hour/understandPerHour, understandPerHour).Allow() {
			said = s.readToolWords(ctx, c.tenant.ID, c.p, c.lang.Tag, appToolInfo(a, cm, fields), words)
		}
	}
	card, err := s.askApp(ctx, c.appWho(), a, cm.Name, appValues(fields, said, c.lang.Tag))
	return s.sayApp(ctx, c, card, err)
}

// appValues are values heard, as the form takes them; one that does not
// fit is left for the person to fill in.
func appValues(fields []whatsapp.Field, said map[string]string, l lang.Tag) map[string]any {
	out := map[string]any{}
	for _, f := range fields {
		raw, ok := said[f.Name]
		if !ok {
			continue
		}
		if v, err := f.ParseIn(toolNumber(f, raw), l); err == nil {
			out[f.Name] = v
		}
	}
	return out
}

// appFieldsOf is what words may fill in of a command's form, a workflow's
// read through the door.
func (s *Server) appFieldsOf(ctx context.Context, person uuid.UUID, a *personApp, cm bizapps.Command) ([]whatsapp.Field, error) {
	if cm.Workflow == "" {
		fs, err := cm.Fields()
		live := cm.Live()
		// A choice only the company's system lists is the person's to make,
		// on the form: neither words nor the model can name one.
		return slices.DeleteFunc(fs, func(f whatsapp.Field) bool { return live[f.Name].List != "" }), err
	}
	j := &appJob{cmd: cm}
	err := s.appDoorTx(ctx, person, a.Tenant, "app.look", nil, func(tx pgx.Tx) error { return s.appFormTx(ctx, tx, a, j) })
	if errors.Is(err, errAppCommandGone) {
		return nil, nil
	}
	return j.fields, err
}

// appToolInfo is an app's command as the model is told it.
func appToolInfo(a *personApp, cm bizapps.Command, fields []whatsapp.Field) understand.ToolInfo {
	about := cm.About
	if len(cm.Says) > 0 {
		about += " (people say: " + strings.Join(cm.Says, "; ") + ")"
	}
	t := toolInfoOf(toolRow{Command: a.Handle + "." + cm.Name, Name: a.Doc.Name + ": " + cm.Label(), About: about}, fields)
	return t
}

// appsToldMax is how many apps the model is told of.
const appsToldMax = 8

// appNamed reports whether a message names an app: its word, or its name.
func appNamed(a *personApp, text string) bool {
	in := " " + strings.Join(strings.FieldsFunc(lang.Fold(text), func(r rune) bool { return (r < 'a' || r > 'z') && (r < '0' || r > '9') }), " ") + " "
	name := strings.Join(strings.Fields(lang.Fold(a.Doc.Name)), " ")
	return strings.Contains(in, " "+a.Handle+" ") || name != "" && strings.Contains(in, " "+name+" ")
}

// chatApps are the apps the model is told of for this message: the one
// after "/", else those it names, else those used in the last 30 days.
func (s *Server) chatApps(ctx context.Context, c *chat) []personApp {
	if c.onlyApp != nil {
		return []personApp{*c.onlyApp}
	}
	all, err := s.personApps(ctx, c.appWho().person)
	if err != nil {
		s.Logger.Warn("apps: naming the apps for the model", "err", err)
		return nil
	}
	all = slices.DeleteFunc(all, func(a personApp) bool { return a.Status != "live" })
	named := slices.DeleteFunc(slices.Clone(all), func(a personApp) bool { return !appNamed(&a, c.in.Text) })
	if len(named) > 0 {
		return named[:min(len(named), appsToldMax)]
	}
	month := time.Now().AddDate(0, 0, -30)
	late := slices.DeleteFunc(all, func(a personApp) bool {
		last := a.AddedAt
		if a.LastUsed != nil {
			last = *a.LastUsed
		}
		return last.Before(month)
	})
	return late[:min(len(late), appsToldMax)]
}

// appModelTools are those apps' commands as the model is told them.
func (s *Server) appModelTools(ctx context.Context, c *chat) []understand.ToolInfo {
	var out []understand.ToolInfo
	for _, a := range s.chatApps(ctx, c) {
		for _, cm := range a.Doc.Commands {
			fields, err := s.appFieldsOf(ctx, c.appWho().person, &a, cm)
			if err != nil {
				continue
			}
			out = append(out, appToolInfo(&a, cm, fields))
		}
	}
	return out
}

// chatAppNamed is one of those apps and its command, by what the model was
// told ("gorro.balance").
func (s *Server) chatAppNamed(ctx context.Context, c *chat, command string) (*personApp, bizapps.Command, bool) {
	handle, name, ok := strings.Cut(command, ".")
	if !ok {
		return nil, bizapps.Command{}, false
	}
	for _, a := range s.chatApps(ctx, c) {
		if a.Handle != handle {
			continue
		}
		cm, ok := a.Doc.Command(name)
		return &a, cm, ok
	}
	return nil, bizapps.Command{}, false
}

// waAppProposed does what the model read of an app: asked, when the app was
// named and the model leans to one command (what changes things still says
// what will happen first); otherwise offered, to press.
func (s *Server) waAppProposed(ctx context.Context, c *chat, res understand.Result) error {
	a, cm, ok := s.chatAppNamed(ctx, c, res.ID)
	if !ok {
		return c.say(ctx, s, notUnderstood(c))
	}
	fields, err := s.appFieldsOf(ctx, c.appWho().person, a, cm)
	if err != nil {
		return s.sayApp(ctx, c, appCard{}, err)
	}
	values := appValues(fields, res.Values, c.lang.Tag)
	b, two, second := s.chatAppNamed(ctx, c, res.Pick)
	second = second && res.Pick != res.ID
	if !second && (c.onlyApp != nil || appNamed(a, c.in.Text)) {
		card, err := s.askApp(ctx, c.appWho(), a, cm.Name, values)
		return s.sayApp(ctx, c, card, err)
	}
	option := func(a *personApp, cm bizapps.Command, values map[string]any) appOption {
		return appOption{Handle: a.Handle, Name: a.Doc.Name, Colour: a.Doc.Colour, Command: cm.Name, Title: cm.Label(), About: cm.About, Values: values}
	}
	card := newAppCard(a)
	card.View, card.Options = "pick", []appOption{option(a, cm, values)}
	if second {
		// The second fits as well: the values were read for the first.
		card.Options = append(card.Options, option(b, two, nil))
	}
	return s.sayApp(ctx, c, card, nil)
}
