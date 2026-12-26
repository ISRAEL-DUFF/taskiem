package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// /smarto in the chat (docs/spec/saved-smart-objects.md, "Smarto in the
// chat"): a person's Smartos seen, opened, made, added to, changed and
// removed by one word.
//
//	/smarto                          all of them
//	/smarto ade                      one
//	/smarto new tunde: 08031234567   made, of one thing known
//	/smarto add ade Opay 9128940507  something added
//	/smarto edit ade                 changed
//	/smarto delete ade               removed, after a Yes; its parts stay
//
// The same in plain words ("my smartos", "new smarto", "smarto ade"), for
// Slack, which keeps "/" for itself, and Telegram, whose "/" is taken off
// before the words are read. In the Taskiem chat on the web and in the app
// each is a card (a message of kind "smarto", its JSON as the text): the
// kept row names the Smarto, and what it holds is filled in, masked, each
// time the chat is read, so a card never shows what is no longer so. On
// the chat apps it is words. Nothing here goes to the AI.

// smartoShown is how many Smartos a list shows; the rest are on Saved.
const smartoShown = 50

// smartoSaid is how many a chat app's list names.
const smartoSaid = 20

var (
	smartoSlash = regexp.MustCompile(`(?is)^\s*/smartos?(?:@\w+)?(?:\s+(.*?))?\s*$`)
	smartoList  = regexp.MustCompile(`(?i)^\s*(?:(?:show|list|see|open|view)\s+(?:me\s+)?)?(?:all\s+)?(?:(?:my|our|the)\s+)?(?:smartos|smarto|smarto\s+list)\s*[?.!]?\s*$`)
	smartoNew   = regexp.MustCompile(`(?is)^\s*(?:new|make|create|add|start)\s+(?:(?:a|another)\s+)?(?:new\s+)?smarto(?:\s+(?:(?:for|called|named)\s+)?(.+?))?\s*$`)
	smartoVerb  = regexp.MustCompile(`(?is)^\s*(show|open|see|view|edit|change|update|delete|remove)\s+(?:me\s+)?(?:(?:my|our|the)\s+)?smarto\s+(.+?)\s*$`)
	smartoPlain = regexp.MustCompile(`(?is)^\s*smarto\s+(.+?)\s*$`)

	smartoAddTo   = regexp.MustCompile(`(?is)^(.+?)\s+(?:to|in|into|under)\s+@?([a-z0-9][a-z0-9_-]{0,31})$`)
	smartoAddName = regexp.MustCompile(`(?is)^(?:to\s+)?@?([a-z0-9][a-z0-9_-]{0,31})(?:'s)?(?:\s*[:,]\s*|\s+[-–]\s+|\s+)(.+)$`)
	smartoOnlyAt  = regexp.MustCompile(`(?i)^@([a-z0-9][a-z0-9_-]{0,31})$`)
)

// smartoVerbs are the words after /smarto that say what to do.
var smartoVerbs = map[string]string{
	"list": "list", "all": "list",
	"show": "one", "open": "one", "see": "one", "view": "one",
	"new": "new", "make": "new", "create": "new",
	"add": "add", "put": "add",
	"edit": "edit", "change": "edit", "update": "edit", "modify": "edit",
	"delete": "delete", "remove": "delete", "ungroup": "delete",
	"help": "help", "?": "help",
}

// smartoAsk is what a message asks of Smartos.
type smartoAsk struct {
	Do   string // list, one, new, add, edit, delete, help
	Rest string
	// Plain: said without "/", so words that name no Smarto are not one's.
	Plain bool
}

// readSmarto reads the words; false when they are not about Smartos.
func readSmarto(text string) (smartoAsk, bool) {
	after := func(rest string, plain bool) smartoAsk {
		rest = strings.TrimSpace(rest)
		if rest == "" {
			return smartoAsk{Do: "list", Plain: plain}
		}
		word, more, _ := strings.Cut(rest, " ")
		if do := smartoVerbs[strings.ToLower(word)]; do != "" {
			more = strings.TrimSpace(more)
			if do == "one" && more == "" {
				do = "list"
			}
			return smartoAsk{Do: do, Rest: more, Plain: plain}
		}
		return smartoAsk{Do: "one", Rest: rest, Plain: plain}
	}
	if m := smartoSlash.FindStringSubmatch(text); m != nil {
		return after(m[1], false), true
	}
	if smartoList.MatchString(text) {
		return smartoAsk{Do: "list", Plain: true}, true
	}
	if m := smartoNew.FindStringSubmatch(text); m != nil {
		return smartoAsk{Do: "new", Rest: m[1], Plain: true}, true
	}
	if m := smartoVerb.FindStringSubmatch(text); m != nil {
		return smartoAsk{Do: smartoVerbs[strings.ToLower(m[1])], Rest: m[2], Plain: true}, true
	}
	if m := smartoPlain.FindStringSubmatch(text); m != nil {
		return after(m[1], true), true
	}
	return smartoAsk{}, false
}

// smartoCard is a smarto row's text. Kept: View, Open, ID, Owner, Name and
// Title; the rest is filled in as the card is read (fillSmartos).
type smartoCard struct {
	// View: list, one, new (make one), or add (a saved thing that becomes
	// a Smarto once something is added to it).
	View string `json:"view"`
	// Open is the sheet to open as the answer comes: new, edit or add.
	Open  string     `json:"open,omitempty"`
	ID    *uuid.UUID `json:"id,omitempty"`
	Owner string     `json:"owner,omitempty"` // mine or business
	Name  string     `json:"name,omitempty"`
	Title string     `json:"title,omitempty"`

	// Gone: removed since.
	Gone bool `json:"gone,omitempty"`
	// ToChange: the person may change it (a list: may make one).
	ToChange bool         `json:"to_change,omitempty"`
	Parts    []smartoPart `json:"parts,omitempty"`
	// Can is what it can be used for here: pay, airtime, deliver, invoice.
	Can []string `json:"can,omitempty"`
	// Words is the same in words, masked.
	Words string `json:"words,omitempty"`
	// Count and Smartos: a list's.
	Count   int         `json:"count,omitempty"`
	Smartos []smartoRow `json:"smartos,omitempty"`
}

// smartoPart is a part as a card shows it, masked.
type smartoPart struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Kind  string    `json:"kind"`
	Group string    `json:"group"` // account, phone, email, address, other
	Label string    `json:"label"`
	Hint  string    `json:"hint"`
	Main  bool      `json:"main"`
}

// smartoRow is a Smarto in a list.
type smartoRow struct {
	ID    uuid.UUID `json:"id"`
	Owner string    `json:"owner"`
	Name  string    `json:"name"`
	Title string    `json:"title"`
	Hint  string    `json:"hint"`
	Count int       `json:"count"`
}

// smartoGroup is the tile a part goes on.
func smartoGroup(p saved.Part) string {
	switch {
	case p.Gives(saved.NeedAccount):
		return "account"
	case p.Gives(saved.NeedPhone):
		return "phone"
	case p.Kind == saved.KindPerson:
		if email, _ := p.Details["email"].(string); email != "" {
			return "email"
		}
		if p.Gives(saved.NeedPlace) {
			return "address"
		}
	case p.Kind == saved.KindPlace:
		return "address"
	}
	return "other"
}

// smartoViewOwners are whose Smartos the person may see here, their own
// first.
func smartoViewOwners(p *Principal, own bool) []savedOwner {
	var out []savedOwner
	if own {
		out = append(out, savedOwner{person: p.UserID, by: p.UserID})
	}
	if p.TenantID != uuid.Nil {
		out = append(out, savedOwner{tenant: p.TenantID, by: p.UserID})
	}
	return out
}

// smartosOf are an owner's Smartos, by title, with their parts.
func (s *Server) smartosOf(ctx context.Context, o savedOwner) ([]savedRow, error) {
	var out []savedRow
	err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
		where, owner := ownerWhere(o)
		rows, err := tx.Query(ctx, `SELECT `+savedCols+` FROM saved_objects WHERE `+where+` AND kind = 'smart' ORDER BY lower(title), name`, owner)
		if err != nil {
			return err
		}
		if out, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (savedRow, error) { return scanSaved(r) }); err != nil {
			return err
		}
		ids := make([]uuid.UUID, 0, len(out))
		for _, x := range out {
			ids = append(ids, x.ID)
		}
		ps, err := partsOfTx(ctx, tx, ids)
		for i := range out {
			out[i].parts = ps[out[i].ID]
		}
		return err
	})
	return out, err
}

// fillSmartos puts on each smarto card what is so now, for the person p in
// their Taskiem chat (or on You: you). Read outside the caller's
// transaction: a person's own things are under their own scope.
func (s *Server) fillSmartos(ctx context.Context, p *Principal, msgs []TaskiemMessage) error {
	at := slices.IndexFunc(msgs, func(m TaskiemMessage) bool { return m.Kind == "smarto" && m.Text != pii.Erased })
	if at < 0 || p == nil || p.UserID == uuid.Nil {
		return nil
	}
	var on areas.State
	you := p.you
	if !you {
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) (err error) {
			on, err = areas.Load(ctx, tx, p.TenantID)
			return err
		}); err != nil {
			return err
		}
	}
	owners := smartoViewOwners(p, true)
	if you {
		owners = owners[:1]
	}
	type held struct {
		o savedOwner
		x savedRow
	}
	var all []held
	byID := map[uuid.UUID]held{}
	for _, o := range owners {
		xs, err := s.smartosOf(ctx, o)
		if err != nil {
			return err
		}
		for _, x := range xs {
			all = append(all, held{o, x})
			byID[x.ID] = held{o, x}
		}
	}
	c := &chat{p: p, lang: s.chooseLang(ctx, p.TenantID, webAddr(p.UserID), "")}
	for i := at; i < len(msgs); i++ {
		if msgs[i].Kind != "smarto" {
			continue
		}
		var card smartoCard
		if json.Unmarshal([]byte(msgs[i].Text), &card) != nil {
			continue
		}
		switch card.View {
		case "list":
			card.ToChange = true // one's own, always
			card.Count = len(all)
			card.Smartos = []smartoRow{}
			for _, h := range all[:min(len(all), smartoShown)] {
				card.Smartos = append(card.Smartos, smartoRow{ID: h.x.ID, Owner: h.o.label(), Name: h.x.Name, Title: h.x.Title, Hint: h.x.Hint, Count: len(h.x.parts)})
			}
		case "one":
			if card.ID == nil {
				continue
			}
			h, ok := byID[*card.ID]
			if !ok {
				card.Gone = true
				break
			}
			card.Name, card.Title, card.Owner = h.x.Name, h.x.Title, h.o.label()
			card.ToChange = h.o.mine() || p.Can(PermSavedManage)
			card.Words = s.savedLines(c, h.x)
			gives := map[string]bool{}
			card.Parts = []smartoPart{}
			for _, q := range h.x.parts {
				e := q.enginePart()
				for _, n := range []string{saved.NeedAccount, saved.NeedPhone, saved.NeedPlace, saved.NeedPerson} {
					gives[n] = gives[n] || e.Gives(n)
				}
				card.Parts = append(card.Parts, smartoPart{ID: q.view.ID, Name: q.view.Name, Kind: q.view.Kind, Group: smartoGroup(e), Label: q.view.Label, Hint: q.chatHint(), Main: q.view.Main})
			}
			card.Can = nil
			pays := you || p.Can(PermMoneyPay)
			if gives[saved.NeedAccount] && pays {
				card.Can = append(card.Can, "pay")
			}
			if gives[saved.NeedPhone] && pays {
				card.Can = append(card.Can, "airtime")
			}
			if gives[saved.NeedPlace] && !you && p.Can(PermStorefrontManage) && on.On(areas.Links) {
				card.Can = append(card.Can, "deliver")
			}
			if gives[saved.NeedPerson] && !you && p.Can(PermInvoiceManage) && on.On(areas.Money) {
				card.Can = append(card.Can, "invoice")
			}
		}
		if t, err := smartoText(card); err == nil {
			msgs[i].Text = t
		}
	}
	return nil
}

// smartoText is a card as its row's text, its "&" and "<" as they are.
func smartoText(card smartoCard) (string, error) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	err := e.Encode(card)
	return strings.TrimSpace(b.String()), err
}

// keepSmarto keeps a card and gives it to the answer, filled in.
func (s *Server) keepSmarto(ctx context.Context, c *chat, card smartoCard) error {
	if c.note != "" {
		note := c.note
		c.note = ""
		if err := s.waSay(ctx, c.ch, c.addr, c.tenant.Name, note); err != nil {
			return err
		}
	}
	text, err := smartoText(card)
	if err != nil {
		return err
	}
	id := s.keepHistory(ctx, c.tenant.ID, c.p.UserID, "web", false, "smarto", text, nil)
	live := liveOf(ctx)
	if live == nil || live.user != c.p.UserID {
		return nil
	}
	if id == uuid.Nil {
		id = uuid.Must(uuid.NewV7())
	}
	m := []TaskiemMessage{{ID: id, Channel: "web", Kind: "smarto", Text: text, CreatedAt: time.Now().UTC()}}
	if err := s.fillSmartos(ctx, c.p, m); err != nil {
		return err
	}
	live.add(m[0])
	return nil
}

// smartoWord is how the command is typed where the person is: Slack keeps
// "/" for itself.
func smartoWord(c *chat) string {
	if c.ch != nil && c.ch.Name() == "slack" {
		return "smarto"
	}
	return "/smarto"
}

// waSmarto answers what is asked of Smartos; false when the words are not
// about them.
func (s *Server) waSmarto(ctx context.Context, c *chat, text string) (bool, error) {
	if c.p == nil || c.p.UserID == uuid.Nil {
		return false, nil
	}
	a, ok := readSmarto(text)
	if !ok || a.Plain && c.state != stateIdle {
		return false, nil
	}
	switch a.Do {
	case "list":
		return true, s.smartoListed(ctx, c)
	case "help":
		return true, c.say(ctx, s, c.t("wa.smarto.help", "cmd", smartoWord(c)))
	case "new":
		return true, s.smartoMake(ctx, c, a.Rest)
	case "add":
		return true, s.smartoAdd(ctx, c, a.Rest)
	}
	if a.Rest == "" {
		return true, s.smartoListed(ctx, c)
	}
	found, name, err := s.smartoFind(ctx, c, a.Rest)
	if err != nil {
		return true, err
	}
	if len(found) == 0 {
		// "smarto is great" is not a Smarto called is-great.
		if a.Plain && len(strings.Fields(a.Rest)) > 2 {
			return false, nil
		}
		return true, s.smartoNone(ctx, c, a.Rest, name)
	}
	if a.Do == "one" {
		return true, s.smartoShow(ctx, c, found, "")
	}
	f := found[0]
	if f.row.Kind != saved.KindSmart {
		return true, s.smartoOneThing(ctx, c, f, "")
	}
	if !f.mine && !c.p.Can(PermSavedManage) {
		return true, c.say(ctx, s, c.t("wa.smart.main_not_yours"))
	}
	if a.Do == "delete" {
		return true, s.smartoDeleteAsk(ctx, c, f)
	}
	return true, s.smartoShow(ctx, c, found[:1], "edit")
}

// smartoFind is what the words name among the person's saved things and
// their business's: by its name ("ade", "@bola-stores", "bola stores"),
// else a Smarto by its title. A Smarto comes before a plain saved thing.
func (s *Server) smartoFind(ctx context.Context, c *chat, words string) ([]savedFound, string, error) {
	words = strings.TrimRight(strings.TrimSpace(words), ".!?")
	name := savedNameOr(words)
	if name != "" {
		got, err := s.savedFind(ctx, c, name)
		if err != nil {
			return nil, name, err
		}
		slices.SortStableFunc(got, func(a, b savedFound) int {
			rank := func(f savedFound) int {
				if f.row.Kind == saved.KindSmart {
					return 0
				}
				return 1
			}
			return rank(a) - rank(b)
		})
		if len(got) > 0 {
			return got, name, nil
		}
	}
	title := strings.ToLower(strings.Join(strings.Fields(words), " "))
	var got []savedFound
	for _, o := range s.smartoOwners(c) {
		xs, err := s.smartosOf(ctx, o)
		if err != nil {
			return nil, name, err
		}
		for _, x := range xs {
			if strings.ToLower(x.Title) == title {
				got = append(got, savedFound{x, o.mine()})
			}
		}
	}
	return got, name, nil
}

// smartoOwners are whose Smartos show in this chat.
func (s *Server) smartoOwners(c *chat) []savedOwner {
	var out []savedOwner
	if !ownAppChat(c) {
		out = append(out, savedOwner{person: c.p.UserID, by: c.p.UserID})
	}
	if c.tenant.ID != uuid.Nil && !c.p.you {
		out = append(out, savedOwner{tenant: c.tenant.ID, by: c.p.UserID})
	}
	return out
}

// smartoListed shows them all.
func (s *Server) smartoListed(ctx context.Context, c *chat) error {
	if c.cards() {
		return s.keepSmarto(ctx, c, smartoCard{View: "list"})
	}
	var lines []string
	count, example := 0, ""
	for _, o := range s.smartoOwners(c) {
		xs, err := s.smartosOf(ctx, o)
		if err != nil {
			return err
		}
		for _, x := range xs {
			if count++; count > smartoSaid {
				continue
			}
			if example == "" {
				example = x.Name
			}
			lines = append(lines, "• "+whatsapp.SafeText(x.Title)+" (@"+x.Name+"): "+whatsapp.SafeText(x.Hint))
		}
	}
	if count == 0 {
		return c.say(ctx, s, c.t("wa.smarto.none_yet", "cmd", smartoWord(c)))
	}
	if count > smartoSaid {
		lines = append(lines, c.t("wa.smarto.more", "count", strconv.Itoa(count-smartoSaid)))
	}
	return c.say(ctx, s, c.t("wa.smarto.list", "count", strconv.Itoa(count), "lines", strings.Join(lines, "\n"), "cmd", smartoWord(c), "name", example))
}

// smartoShow shows what was found: a Smarto as its card, or in words with
// what can be done; a plain saved thing as it is, with how to make a
// Smarto of it. open is the sheet to open with the card.
func (s *Server) smartoShow(ctx context.Context, c *chat, found []savedFound, open string) error {
	if !c.cards() {
		n := 0
		return s.sayFound(ctx, c, found[0].row.Name, found, func(f savedFound) string {
			said := s.savedLines(c, f.row)
			if n++; n == len(found) {
				said += "\n\n" + s.smartoNext(c, found[0], open)
			}
			return said
		})
	}
	for _, f := range found {
		if f.row.Kind != saved.KindSmart {
			if err := s.smartoOneThing(ctx, c, f, open); err != nil {
				return err
			}
			continue
		}
		id := f.row.ID
		if err := s.keepSmarto(ctx, c, smartoCard{View: "one", Open: open, ID: &id, Owner: ownerWord(f.mine), Name: f.row.Name, Title: f.row.Title}); err != nil {
			return err
		}
	}
	return nil
}

// smartoNext is what to type next about f, on a chat app.
func (s *Server) smartoNext(c *chat, f savedFound, open string) string {
	args := []string{"name", f.row.Name, "cmd", smartoWord(c)}
	switch {
	case f.row.Kind != saved.KindSmart:
		return c.t("wa.smarto.one_thing", args...)
	case open == "add":
		return c.t("wa.smarto.add_how", args...)
	case open == "edit" && len(f.row.parts) > 0:
		return c.t("wa.smarto.edit_how", append(args, "part", f.row.parts[0].view.Name, "label", f.row.parts[0].view.Label)...)
	}
	return c.t("wa.smarto.one_tip", args...)
}

func ownerWord(mine bool) string {
	if mine {
		return "mine"
	}
	return "business"
}

// smartoOneThing: @name is one saved thing, a Smarto once something is
// added to it.
func (s *Server) smartoOneThing(ctx context.Context, c *chat, f savedFound, open string) error {
	lines := s.savedLines(c, f.row)
	grows := groupable(f.row.Kind) && (f.mine || c.p.Can(PermSavedManage))
	if grows && !c.cards() {
		lines += "\n\n" + s.smartoNext(c, f, "")
	}
	if err := c.say(ctx, s, lines); err != nil || !grows || !c.cards() {
		return err
	}
	id := f.row.ID
	return s.keepSmarto(ctx, c, smartoCard{View: "add", Open: open, ID: &id, Owner: ownerWord(f.mine), Name: f.row.Name, Title: f.row.Title})
}

// smartoNone: no Smarto has the name; making one is a tap away.
func (s *Server) smartoNone(ctx context.Context, c *chat, words, name string) error {
	said := c.t("wa.smarto.not_found", "name", whatsapp.SafeText(cutRunes(words, 40)))
	if name == "" {
		return c.say(ctx, s, said)
	}
	return c.say(ctx, s, said, whatsapp.Button{ID: "/smarto new " + name, Title: c.t("button.make_smarto")})
}

// smartoNameAnd parts "tunde: 08031234567", "tunde gtbank 0123456789" and
// "Tunde Bello" into who it is for and what is known: after a colon, or
// from the second word when a number or an email is said.
func smartoNameAnd(rest string) (name, details string) {
	rest = strings.TrimSpace(rest)
	if a, b, ok := strings.Cut(rest, ":"); ok && len([]rune(a)) <= saved.MaxTitle {
		return strings.TrimSpace(a), strings.TrimSpace(b)
	}
	word, more, ok := strings.Cut(rest, " ")
	if !ok {
		return rest, ""
	}
	digits := 0
	for _, r := range more {
		if unicode.IsDigit(r) {
			digits++
		}
	}
	if digits >= 3 || digits > 0 && strings.Contains(more, ",") || strings.Contains(strings.TrimPrefix(strings.TrimSpace(more), "@"), "@") {
		return strings.TrimRight(word, ","), strings.TrimSpace(more)
	}
	return rest, ""
}

// smartoMake makes a Smarto: with something known, asked to be kept as
// saving is; with a name alone, its sheet, or how to say it.
func (s *Server) smartoMake(ctx context.Context, c *chat, rest string) error {
	typed, details := smartoNameAnd(rest)
	name := savedNameOr(typed)
	if typed != "" && name == "" {
		_, err := saved.Name(typed)
		return c.say(ctx, s, saved.Plain(err))
	}
	if name != "" {
		// Where it would go: an owner who has the name already keeps it.
		o := s.chatSavedOwner(c, s.smartoToBusiness(c))
		found, err := s.savedFind(ctx, c, name)
		if err != nil {
			return err
		}
		if i := slices.IndexFunc(found, func(f savedFound) bool { return f.mine == o.mine() }); i >= 0 {
			if details != "" {
				return s.smartoSave(ctx, c, name, details, !found[i].mine)
			}
			if found[i].row.Kind == saved.KindSmart {
				if err := c.say(ctx, s, c.t("wa.smarto.already", "name", name)); err != nil {
					return err
				}
			}
			return s.smartoShow(ctx, c, found[i:i+1], "add")
		}
	}
	if details != "" {
		return s.smartoSave(ctx, c, name, details, s.smartoToBusiness(c))
	}
	if c.cards() {
		return s.keepSmarto(ctx, c, smartoCard{View: "new", Open: "new", Name: name, Title: smartoTitle(typed)})
	}
	if name == "" {
		name = "tunde"
	}
	return c.say(ctx, s, c.t("wa.smarto.new_how", "name", name, "cmd", smartoWord(c)))
}

// smartoTitle is a Smarto's title from the name typed: "tunde bello" is
// Tunde bello; what is typed with capitals stays as it is.
func smartoTitle(typed string) string {
	t := strings.TrimPrefix(strings.TrimSpace(typed), "@")
	if t == strings.ToLower(t) {
		return titleOf(t)
	}
	return t
}

// smartoToBusiness: a new one goes in the business's saved things for
// whoever may manage them, as anything saved in words does.
func (s *Server) smartoToBusiness(c *chat) bool { return !c.p.you && c.p.Can(PermSavedManage) }

// smartoAdd adds to a Smarto: a saved thing by its @name, new details, or,
// with neither said, its sheet or how to say it.
func (s *Server) smartoAdd(ctx context.Context, c *chat, rest string) error {
	if rest == "" {
		return s.smartoMake(ctx, c, "")
	}
	// Its name alone, or all of the words a title.
	found, name, err := s.smartoFind(ctx, c, strings.TrimPrefix(rest, "to "))
	if err != nil {
		return err
	}
	if len(found) > 0 {
		return s.smartoAddTo(ctx, c, found[0], "")
	}
	who, what := "", ""
	if m := smartoAddTo.FindStringSubmatch(rest); m != nil {
		who, what = m[2], m[1]
	}
	if who != "" {
		if found, _, err = s.smartoFind(ctx, c, who); err != nil {
			return err
		}
	}
	if len(found) == 0 {
		if m := smartoAddName.FindStringSubmatch(rest); m != nil {
			who, what = m[1], m[2]
			if found, _, err = s.smartoFind(ctx, c, who); err != nil {
				return err
			}
		}
	}
	if len(found) > 0 {
		return s.smartoAddTo(ctx, c, found[0], strings.TrimSpace(what))
	}
	// Nobody by that name yet: one made, when what is known came too.
	if n, d := smartoNameAnd(rest); d != "" && savedNameOr(n) != "" {
		return s.smartoMake(ctx, c, rest)
	}
	return s.smartoNone(ctx, c, rest, name)
}

func (s *Server) smartoAddTo(ctx context.Context, c *chat, f savedFound, what string) error {
	if !f.mine && !c.p.Can(PermSavedManage) {
		return c.say(ctx, s, c.t("wa.smart.main_not_yours"))
	}
	if what == "" {
		return s.smartoShow(ctx, c, []savedFound{f}, "add")
	}
	if m := smartoOnlyAt.FindStringSubmatch(what); m != nil {
		return s.smartChange(ctx, c, f.row.Name, savedNameOr(m[1]), "add", "")
	}
	return s.smartoSave(ctx, c, f.row.Name, what, !f.mine)
}

// smartoSave asks to keep details under name, as "save name: details"
// does; with nothing by that name, a Smarto holding them is made.
func (s *Server) smartoSave(ctx context.Context, c *chat, name, details string, business bool) error {
	return s.saveSaid(ctx, c, name, details, business, true)
}

// chatSmartoGone is a Smarto to remove, waiting for Yes.
type chatSmartoGone struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Business bool      `json:"business"`
}

func (s *Server) smartoDeleteAsk(ctx context.Context, c *chat, f savedFound) error {
	names := make([]string, 0, len(f.row.parts))
	for _, p := range f.row.parts {
		names = append(names, "@"+p.view.Name)
	}
	if err := s.saveSession(ctx, c, stateConfirming, chatData{SmartoGone: &chatSmartoGone{ID: f.row.ID, Name: f.row.Name, Business: !f.mine}}, waPendingTTL); err != nil {
		return err
	}
	where := c.t("wa.saved.where_mine")
	if !f.mine {
		where = c.t("wa.saved.where_business", "org", c.tenant.Name)
	}
	return c.say(ctx, s, c.t("wa.smarto.delete_ask", "name", f.row.Name, "parts", strings.Join(names, ", "), "where", where), smartoGoneButtons(c)...)
}

func smartoGoneButtons(c *chat) []whatsapp.Button {
	return []whatsapp.Button{{ID: "yes", Title: c.t("button.yes")}, {ID: "no", Title: c.t("button.no")}}
}

// waSmartoGoneReply removes the Smarto on Yes; its parts stay saved.
func (s *Server) waSmartoGoneReply(ctx context.Context, c *chat, cmd string) error {
	g := c.data.SmartoGone
	switch cmd {
	case "yes", "y", "ok", "confirm", "delete", "remove":
	case "no", "n":
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.smart.kept", "name", g.Name))
	default:
		return c.say(ctx, s, c.t("wa.smarto.delete_reminder", "name", g.Name), smartoGoneButtons(c)...)
	}
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	if g.Business && !c.p.Can(PermSavedManage) {
		return c.say(ctx, s, c.t("wa.smart.main_not_yours"))
	}
	o := s.chatSavedOwner(c, g.Business)
	var names []string
	err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
		x, err := savedRowTx(ctx, tx, o, g.ID, true)
		if err != nil {
			return err
		}
		if x.Kind != saved.KindSmart {
			return pgx.ErrNoRows
		}
		ps, err := partsOfTx(ctx, tx, []uuid.UUID{x.ID})
		if err != nil {
			return err
		}
		for _, p := range ps[x.ID] {
			names = append(names, "@"+p.view.Name)
		}
		return s.ungroupTx(ctx, tx, savedWho{p: c.p, where: c.ch.Name()}, o, x, nil)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return c.say(ctx, s, c.t("wa.smart.not_smart", "name", g.Name))
	}
	if err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.smarto.deleted", "name", g.Name, "parts", strings.Join(names, ", ")))
}
