package bizapps

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/israel-duff/taskiem/engine/people"
	"github.com/israel-duff/taskiem/engine/phone"
	"github.com/israel-duff/taskiem/engine/wd"
)

// What a company's system may answer (docs/contracts/app-v1.md, "The
// answer"), read and cut to what Taskiem draws. A company sends facts and
// Taskiem draws them, so no company can draw a screen of its own; and
// nothing it says is read as an instruction, by Taskiem or by the model.

// Answer types.
const (
	TypeText  = "text"
	TypeCard  = "card"
	TypeList  = "list"
	TypeSteps = "steps"
	TypeHome  = "home"
	// Of phase A2 (more.go).
	TypePeople   = "people"
	TypeProgress = "progress"
	TypeTerms    = "terms"
)

// Limits of an answer.
const (
	MaxResponse = 64 << 10
	maxText     = 600
	maxLine     = 80
	maxValue    = 40
	maxPairs    = wd.AnswerCardLines
	MaxRows     = 20
	maxSteps    = wd.AnswerSteps
	maxTiles    = wd.AnswerTiles
	maxButtons  = wd.AnswerCardButton
	maxLabel    = 24
)

// Answer is what a person is shown.
type Answer struct {
	Type     string    `json:"type"`
	Title    string    `json:"title,omitempty"`
	Sub      string    `json:"sub,omitempty"`
	Text     string    `json:"text,omitempty"`
	State    *State    `json:"state,omitempty"`
	Pairs    []Pair    `json:"pairs,omitempty"`
	Rows     []Row     `json:"rows,omitempty"`
	Empty    string    `json:"empty,omitempty"`
	Steps    []Step    `json:"steps,omitempty"`
	Tiles    []Tile    `json:"tiles,omitempty"`
	People   []Person  `json:"people,omitempty"`
	Progress *Progress `json:"progress,omitempty"`
	Terms    *Terms    `json:"terms,omitempty"`
	Buttons  []Button  `json:"buttons,omitempty"`
	Photo    *Photo    `json:"photo,omitempty"`
	// Open: the command has a longer answer, on a screen of its own (full.go).
	Open bool `json:"open,omitempty"`
}

// State is a word about the whole, with its tone: good, warn, bad or none.
type State struct {
	Text string `json:"text"`
	Tone string `json:"tone,omitempty"`
}

// Pair is a line of a card.
type Pair struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// Row is a line of a list.
type Row struct {
	Title  string  `json:"title"`
	Sub    string  `json:"sub,omitempty"`
	Value  string  `json:"value,omitempty"`
	State  *State  `json:"state,omitempty"`
	Button *Button `json:"button,omitempty"`
}

// Step is one step of a journey: done, now or next.
type Step struct {
	Title string `json:"title"`
	Sub   string `json:"sub,omitempty"`
	State string `json:"state"`
}

// Tile is one figure of a home card.
type Tile struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Sub   string `json:"sub,omitempty"`
}

// Button starts one of the app's own commands with values, calls a number,
// or opens a page of the company's own website.
type Button struct {
	Label   string         `json:"label"`
	Command string         `json:"command,omitempty"`
	Input   map[string]any `json:"input,omitempty"`
	Call    string         `json:"call,omitempty"`
	Link    string         `json:"link,omitempty"`
	// Share is a card the person may send in one of their own chats.
	Share *Share `json:"share,omitempty"`
	// Token presses it: set by Taskiem as the answer is kept, in place of
	// Input, which is not told to the phone.
	Token string `json:"token,omitempty"`
}

// Reply is what came back: an answer, a no with a reason, or nothing to
// say (204).
type Reply struct {
	Answer *Answer `json:"answer,omitempty"`
	Sorry  *Sorry  `json:"sorry,omitempty"`
	// Not the end yet: one more thing is needed, the company's PIN is, the
	// answer comes later, or the company does not know this customer.
	Ask *Ask    `json:"ask,omitempty"`
	Pin *PinAsk `json:"pin,omitempty"`
	// Pay asks for a payment; Answer beside it says what it does (pay.go).
	Pay *PayAsk `json:"pay,omitempty"`
	// Agree asks them to agree to a repeated payment (repeat.go).
	Agree *AgreeAsk `json:"agree,omitempty"`
	Wait  *Wait     `json:"wait,omitempty"`
	Link  bool      `json:"link,omitempty"`
	// Linked answers a request of kind link.
	Linked *LinkReply `json:"linked,omitempty"`
	// Listed answers a request of kind choices.
	Listed *Choices `json:"listed,omitempty"`
	// Full answers a command asked for its longer answer.
	Full *Full `json:"full,omitempty"`
	// Called answers a request of kind call.
	Called *Called `json:"called,omitempty"`
	// Held is why what a workflow answered is not shown (words.go), Answer
	// then saying only that it was done: for the business alone.
	Held string `json:"-"`
	// Note is why a workflow's screen is a plain card instead, for the
	// business alone.
	Note string `json:"-"`
}

// Called is what a company's system answered one of its own workflows.
type Called struct {
	Data map[string]any `json:"data"`
}

// ReadCall reads a 200's body to a request of kind call: data for the
// workflow, or sorry with words for the person.
func ReadCall(raw []byte, doc *Document, links []string) (Reply, error) {
	var top struct {
		Data  json.RawMessage `json:"data"`
		Sorry json.RawMessage `json:"sorry"`
	}
	if len(raw) > MaxResponse || !utf8.Valid(raw) || json.Unmarshal(raw, &top) != nil {
		return Reply{}, fmt.Errorf("%w: it is not of the contract's shape", ErrAnswer)
	}
	if top.Sorry != nil {
		return ReadReply(raw, doc, links)
	}
	var data map[string]any
	if top.Data == nil || json.Unmarshal(top.Data, &data) != nil || data == nil {
		return Reply{}, fmt.Errorf("%w: a request of kind call is answered with data, an object, or sorry", ErrAnswer)
	}
	return Reply{Called: &Called{Data: data}}, nil
}

// Empty reports whether there was nothing to say.
func (r Reply) Empty() bool { return r == Reply{} }

// Ends reports whether the reply ends the request.
func (r Reply) Ends() bool {
	return r.Ask == nil && r.Pin == nil && r.Pay == nil && r.Agree == nil && r.Wait == nil && !r.Link
}

// Sorry is a no, with a reason and what else the person can do.
type Sorry struct {
	Text    string   `json:"text"`
	Buttons []Button `json:"buttons,omitempty"`
}

// ErrAnswer is an answer Taskiem cannot show; its message says what was
// wrong, for the company to put right.
var ErrAnswer = errors.New("bizapps: an answer Taskiem cannot show")

// ReadReply reads a 200's body. links are the web hosts the company has
// proved are its own; doc has the commands a button may start.
func ReadReply(raw []byte, doc *Document, links []string) (Reply, error) {
	wrong := func(format string, args ...any) (Reply, error) {
		return Reply{}, fmt.Errorf("%w: %s", ErrAnswer, fmt.Sprintf(format, args...))
	}
	if len(raw) > MaxResponse {
		return wrong("it is over %d KB", MaxResponse>>10)
	}
	if !utf8.Valid(raw) {
		return wrong("it is not UTF-8")
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil || top == nil {
		return wrong("it is not a JSON object")
	}
	r := reader{doc: doc, links: links}
	var pay *PayAsk
	if a, ok := top["pay"]; ok {
		if err := json.Unmarshal(a, &pay); err != nil {
			return wrong("pay is not of the contract's shape: %s", plainJSON(err))
		}
		if pay != nil {
			r.pay(pay)
			if _, no := top["sorry"]; no {
				r.fail("it answered pay and sorry together")
			}
			if _, says := top["answer"]; !says || r.wrong != "" {
				if r.wrong != "" {
					return wrong("%s", r.wrong)
				}
				return Reply{Pay: pay}, nil
			}
		}
	}
	if a, ok := top["answer"]; ok {
		var out Answer
		if err := json.Unmarshal(a, &out); err != nil {
			return wrong("the answer is not of the contract's shape: %s", plainJSON(err))
		}
		r.answer(&out)
		if r.wrong != "" {
			return wrong("%s", r.wrong)
		}
		return Reply{Answer: &out, Pay: pay}, nil
	}
	if a, ok := top["full"]; ok {
		var out Full
		if err := json.Unmarshal(a, &out); err != nil {
			return wrong("full is not of the contract's shape: %s", plainJSON(err))
		}
		if r.full(&out); r.wrong != "" {
			return wrong("%s", r.wrong)
		}
		return Reply{Full: &out}, nil
	}
	if a, ok := top["sorry"]; ok {
		var out Sorry
		if err := json.Unmarshal(a, &out); err != nil {
			return wrong("sorry is not of the contract's shape: %s", plainJSON(err))
		}
		out.Text = r.text("sorry.text", out.Text, maxText, true)
		out.Buttons = r.buttons("sorry.buttons", out.Buttons)
		if r.wrong != "" {
			return wrong("%s", r.wrong)
		}
		return Reply{Sorry: &out}, nil
	}
	read := func(k string, into any) bool {
		a, ok := top[k]
		if ok && json.Unmarshal(a, into) != nil {
			r.fail("%s is not of the contract's shape", k)
		}
		return ok
	}
	var out Reply
	switch {
	case read("ask", &out.Ask) && out.Ask != nil:
		r.ask(out.Ask)
	case read("pin", &out.Pin) && out.Pin != nil:
		r.pin(out.Pin)
	case read("agree", &out.Agree) && out.Agree != nil:
		r.agree(out.Agree)
	case read("wait", &out.Wait) && out.Wait != nil:
		r.wait(out.Wait)
	case read("link", &out.Link) && out.Link && (r.doc == nil || !r.doc.Accounts):
		r.fail("it asks for an account to be brought, and your app does not say people may have one with you (Connection)")
	}
	if r.wrong != "" {
		return wrong("%s", r.wrong)
	}
	if !out.Ends() {
		return out, nil
	}
	return wrong("it has neither answer nor sorry")
}

// ReadLink reads the body of a 200 to a request of kind link.
func ReadLink(raw []byte, doc *Document, links []string) (Reply, error) {
	var top struct {
		Link    *LinkReply      `json:"link"`
		Account string          `json:"account"`
		Sorry   json.RawMessage `json:"sorry"`
	}
	if len(raw) > MaxResponse || !utf8.Valid(raw) || json.Unmarshal(raw, &top) != nil {
		return Reply{}, fmt.Errorf("%w: it is not of the contract's shape", ErrAnswer)
	}
	if top.Sorry != nil {
		return ReadReply(raw, doc, links)
	}
	l := top.Link
	if top.Account != "" {
		l = &LinkReply{Account: top.Account}
	}
	if l == nil {
		return Reply{}, fmt.Errorf("%w: a request of kind link is answered with link, account or sorry", ErrAnswer)
	}
	r := reader{doc: doc, links: links}
	r.link(l)
	if r.wrong != "" {
		return Reply{}, fmt.Errorf("%w: %s", ErrAnswer, r.wrong)
	}
	return Reply{Linked: l}, nil
}

// reader reads one reply, keeping the first thing wrong with it.
type reader struct {
	doc   *Document
	links []string
	wrong string
	// section: a part of a longer answer, which may have no title.
	section bool
	// staff: for the business's own people, whose own words are not held to
	// what a customer may be asked or told.
	staff bool
}

func (r *reader) fail(format string, args ...any) {
	if r.wrong == "" {
		r.wrong = fmt.Sprintf(format, args...)
	}
}

// text is words of a company's as they are shown: plain, one line unless
// long, cut with "…" when over, and refused when they ask for a secret or
// an account to pay into is held back.
func (r *reader) text(at, s string, longest int, need bool) string {
	s = cleanLine(s)
	if s == "" {
		if need {
			r.fail("%s is empty", at)
		}
		return ""
	}
	if !r.staff {
		if asksForCode(s) {
			r.fail("%s asks the person for %s", at, neverAsked)
			return ""
		}
		s = holdAccount(s)
	}
	if utf8.RuneCountInString(s) > longest {
		s = strings.TrimSpace(string([]rune(s)[:longest-1])) + "…"
	}
	return s
}

// figure is a value: never cut, since half a figure is another figure.
func (r *reader) figure(at, label, s string) string {
	s = cleanLine(s)
	if s == "" {
		r.fail("%s is empty; say it in words when there is none", at)
		return ""
	}
	if n := utf8.RuneCountInString(s); n > maxValue {
		r.fail("%s has %d letters, and a value has %d at most, so that no figure is cut", at, n, maxValue)
		return ""
	}
	if r.staff {
		return s
	}
	if held := holdAccount(label + " " + s); held != label+" "+s {
		return strings.TrimPrefix(held, label+" ")
	}
	if asksForCode(label + " " + s) {
		r.fail("%s asks the person for %s", at, neverAsked)
		return ""
	}
	return s
}

func (r *reader) state(at string, s *State) *State {
	if s == nil || s.Text == "" {
		return nil
	}
	out := &State{Text: r.text(at, s.Text, maxLabel, false), Tone: s.Tone}
	if !slices.Contains([]string{"good", "warn", "bad"}, out.Tone) {
		out.Tone = ""
	}
	return out
}

func (r *reader) answer(a *Answer) {
	a.Title = r.text("answer.title", a.Title, maxTitle, a.Type != TypeText && !r.section)
	a.Photo = r.photo(a.Photo)
	a.Sub = r.text("answer.sub", a.Sub, maxLine, false)
	a.State = r.state("answer.state.text", a.State)
	a.Buttons = r.buttons("answer.buttons", a.Buttons)
	most := func(what string, n, at int) {
		if n > at {
			r.fail("answer.%s has %d, and %d is the most", what, n, at)
		}
	}
	// Only its own type's parts are read; the rest is let go.
	pairs, rows, steps, tiles, text, empty := a.Pairs, a.Rows, a.Steps, a.Tiles, a.Text, a.Empty
	persons, progress, terms := a.People, a.Progress, a.Terms
	a.Pairs, a.Rows, a.Steps, a.Tiles, a.Text, a.Empty = nil, nil, nil, nil, "", ""
	a.People, a.Progress, a.Terms = nil, nil, nil
	switch a.Type {
	case TypeText:
		a.Text = r.text("answer.text", text, maxText, true)
	case TypeCard:
		a.Text = r.text("answer.text", text, maxText, false)
		a.Pairs = r.pairs("answer.pairs", pairs)
	case TypeList:
		a.Empty = r.text("answer.empty", empty, maxLine, len(rows) == 0)
		most("rows", len(rows), MaxRows)
		for i, w := range rows {
			at := fmt.Sprintf("answer.rows[%d]", i)
			o := Row{Title: r.text(at+".title", w.Title, maxLine, true), Sub: r.text(at+".sub", w.Sub, maxLine, false), State: r.state(at+".state.text", w.State)}
			if w.Value != "" {
				o.Value = r.figure(at+".value", o.Title, w.Value)
			}
			if w.Button != nil {
				if bs := r.buttons(at+".button", []Button{*w.Button}); len(bs) == 1 {
					o.Button = &bs[0]
				}
			}
			a.Rows = append(a.Rows, o)
		}
	case TypeSteps:
		most("steps", len(steps), maxSteps)
		if len(steps) == 0 {
			r.fail("answer.steps is empty")
		}
		for i, s := range steps {
			at := fmt.Sprintf("answer.steps[%d]", i)
			if !slices.Contains([]string{"done", "now", "next"}, s.State) {
				r.fail("%s.state is %q, and it is done, now or next", at, s.State)
			}
			a.Steps = append(a.Steps, Step{Title: r.text(at+".title", s.Title, maxLine, true), Sub: r.text(at+".sub", s.Sub, maxLine, false), State: s.State})
		}
	case TypeHome:
		most("tiles", len(tiles), maxTiles)
		a.Text = r.text("answer.text", text, maxText, len(tiles) == 0)
		for i, t := range tiles {
			at := fmt.Sprintf("answer.tiles[%d]", i)
			l := r.text(at+".label", t.Label, maxLabel, true)
			a.Tiles = append(a.Tiles, Tile{Label: l, Value: r.figure(at+".value", l, t.Value), Sub: r.text(at+".sub", t.Sub, maxTitle, false)})
		}
	case TypePeople:
		a.Text = r.text("answer.text", text, maxText, false)
		a.People, a.Pairs = r.people(persons), r.pairs("answer.pairs", pairs)
	case TypeProgress:
		if progress == nil {
			r.fail("answer.progress is missing")
			return
		}
		a.Text = r.text("answer.text", text, maxText, false)
		a.Progress, a.Pairs = r.progress("answer.progress", progress), r.pairs("answer.pairs", pairs)
	case TypeTerms:
		a.Text = r.text("answer.text", text, maxText, false)
		r.terms(a, terms, pairs)
	default:
		r.fail("answer.type is %q, and it is text, card, list, steps, people, progress, terms or home", a.Type)
	}
}

func (r *reader) buttons(at string, bs []Button) []Button {
	if len(bs) > maxButtons {
		r.fail("%s has %d, and %d is the most", at, len(bs), maxButtons)
		return nil
	}
	var out []Button
	for i, b := range bs {
		here := fmt.Sprintf("%s[%d]", at, i)
		o := Button{Label: r.text(here+".label", b.Label, maxLabel, true)}
		switch {
		case b.Share != nil && b.Command == "" && b.Call == "" && b.Link == "":
			o.Share = r.share(here+".share", b.Share)
		case b.Command != "" && b.Call == "" && b.Link == "" && b.Share == nil:
			c, ok := r.doc.Command(b.Command)
			if !ok {
				r.fail("%s starts %q, which is not one of the app's commands", here, b.Command)
				continue
			}
			o.Command = b.Command
			if len(b.Input) > 0 && c.Calls() {
				fs, _ := c.Fields()
				for k := range b.Input {
					if !slices.ContainsFunc(fs, func(f field) bool { return f.Name == k }) {
						r.fail("%s fills %q, which the form of %s does not have", here, k, c.Name)
					}
				}
			}
			o.Input = b.Input
		case b.Call != "" && b.Command == "" && b.Link == "" && b.Share == nil:
			n, err := phone.Normalise(b.Call)
			if err != nil {
				r.fail("%s calls %q, which is not a phone number", here, b.Call)
				continue
			}
			o.Call = n
		case b.Link != "" && b.Command == "" && b.Call == "" && b.Share == nil:
			if !ownLink(b.Link, r.links) {
				r.fail("%s opens a page that is not on a website you have proved is yours", here)
				continue
			}
			o.Link = b.Link
		default:
			r.fail("%s does one thing: a command, a call, a link or a card to share", here)
			continue
		}
		out = append(out, o)
	}
	return out
}

// ownLink reports whether link is a whole https page on one of hosts, or on
// a name under one.
func ownLink(link string, hosts []string) bool {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" && u.Port() != "443" || len(link) > 500 {
		return false
	}
	return OnHosts(u.Hostname(), hosts)
}

// OnHosts reports whether host is one of hosts, or a name under one.
func OnHosts(host string, hosts []string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	return host != "" && slices.ContainsFunc(hosts, func(h string) bool {
		h = strings.ToLower(h)
		return h != "" && (host == h || strings.HasSuffix(host, "."+h))
	})
}

var (
	webScheme = regexp.MustCompile(`(?i)\bhttps?://`)
	digitsRe  = regexp.MustCompile(`[0-9](?:[ \-.]?[0-9]){9}`)
	// asksRe are words that ask a person for a secret. Ones a warning is
	// said of ("Never share your PIN") are let be.
	asksRe  = regexp.MustCompile(`(?i)^(enter|type|send|give|tell|share|reply with|input|provide|confirm|what is|what's)\b[^.!?\n]{0,40}\b(otp|pin|passcode|password|one[- ]time (pass)?code|verification code|cvv|bvn|nin|card (number|details))\b`)
	askVerb = regexp.MustCompile(`(?i)\b(enter|type|send|give|tell|share|reply with|input|provide|confirm|what is|what's)\b`)
	// warnsRe ends right before the asking word: a warning somewhere else in
	// the sentence ("Do not close this page, enter your PIN") warns of
	// something else.
	warnsRe = regexp.MustCompile(`(?i)\b(never|do not|don't|dont|not|no one|nobody|no staff)(\s+(from\s+[\p{L}0-9]+|ever|please|asks?|asked|asking|calls?|text|message|you|anyone|to|should|will|would|can|may|must|us|have|need))*\s*$`)
	orRe    = regexp.MustCompile(`(?i)\b(or|nor)\s*$`)
)

var sentences = regexp.MustCompile(`[.!?\n]+`)

// neverAsked is what no answer may ask a person for.
const neverAsked = "a PIN, a code, a password, a BVN or a card"

// asksForCode reports words that ask a person for a secret.
func asksForCode(s string) bool {
	for _, part := range sentences.Split(strings.ReplaceAll(s, "’", "'"), -1) {
		warned := false
		for _, at := range askVerb.FindAllStringIndex(part, -1) {
			before := part[:at[0]]
			// "Never share your PIN or tell it to anyone" is one warning.
			warned = warnsRe.MatchString(before) || warned && orRe.MatchString(before)
			if !warned && asksRe.MatchString(part[at[0]:]) {
				return true
			}
		}
	}
	return false
}

// holdAccount hides a bank account number written beside banking words:
// "pay to this account instead" is how people are robbed. A company's own
// customer number, with no such words, is left.
func holdAccount(s string) string {
	if !people.AsksForTransfer(s) {
		return s
	}
	return digitsRe.ReplaceAllStringFunc(s, lastFour)
}

// lastFour is a number shown by its last four alone.
func lastFour(d string) string { return "••••••" + d[len(d)-4:] }

// cleanLine is words as one plain line: no control or direction characters,
// no web scheme for a screen to make a link of, spaces as one.
func cleanLine(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t' || r == '\r':
			return ' '
		case unicode.IsControl(r), unicode.Is(unicode.Cf, r) && r != '\u200d', r == utf8.RuneError:
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(webScheme.ReplaceAllString(s, "")), " ")
}

func plainJSON(err error) string {
	var t *json.UnmarshalTypeError
	if errors.As(err, &t) {
		return fmt.Sprintf("%s is a %s", t.Field, t.Value)
	}
	return "it could not be read"
}

// Canonical is an answer as JSON with its keys in order, to compare two.
func (r Reply) Canonical() []byte {
	var b bytes.Buffer
	_ = json.NewEncoder(&b).Encode(r)
	return b.Bytes()
}

// Words is an answer in words, for a client that does not draw it, a chat
// app and a screen reader.
func (a *Answer) Words() string {
	var out []string
	add := func(parts ...string) {
		var kept []string
		for _, p := range parts {
			if p != "" {
				kept = append(kept, p)
			}
		}
		if len(kept) > 0 {
			out = append(out, strings.Join(kept, " · "))
		}
	}
	word := func(s *State) string {
		if s == nil {
			return ""
		}
		return s.Text
	}
	add(a.Title, word(a.State))
	add(a.Sub)
	add(a.Text)
	for _, t := range a.Tiles {
		add(t.Label+": "+t.Value, t.Sub)
	}
	if t := a.Terms; t != nil {
		add(t.Get.Label + ": " + t.Get.Value)
		add(t.Give.Label + ": " + t.Give.Value)
	}
	if p := a.Progress; p != nil {
		add(p.Value + " of " + p.Target)
	}
	for _, p := range a.Pairs {
		add(p.Label + ": " + p.Value)
	}
	for _, p := range a.People {
		add(map[string]string{"done": "✓ ", "waiting": "○ ", "late": "! ", "no": "✗ "}[p.State]+p.Name, p.Sub)
	}
	for _, r := range a.Rows {
		add(r.Title, r.Sub, r.Value, word(r.State))
	}
	if len(a.Rows) == 0 {
		add(a.Empty)
	}
	marks := map[string]string{"done": "✓", "now": "●", "next": "○"}
	for _, s := range a.Steps {
		add(marks[s.State]+" "+s.Title, s.Sub)
	}
	return strings.Join(out, "\n")
}
