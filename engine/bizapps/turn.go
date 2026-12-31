package bizapps

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// A line that goes both ways (docs/contracts/app-v1.md, "More than one
// turn"; spec §9.2, phase A2): a company's system may ask one more thing,
// ask for its own PIN, say it will answer later, or say it does not know
// this customer. Taskiem asks the person in its own screens and sends the
// same command again, as its next turn, with what they gave.

// Limits of a request's turns.
const (
	// MaxAsks is how many more things one request may ask.
	MaxAsks = 3
	// MaxTurns is how often one request goes back and forth, wrong PINs
	// included: how many tries a PIN has is the company's to say.
	MaxTurns     = 12
	maxAskChoice = 20
	minWait      = time.Minute
	maxWait      = 24 * time.Hour
	maxAccount   = 40
)

// Ask is one more thing the company's system needs.
type Ask struct {
	// Text is the question, in words.
	Text  string   `json:"text"`
	Field AskField `json:"field"`
}

// AskField is what is asked: one of a few choices, or something typed.
type AskField struct {
	// Name is where the answer comes in input, next turn.
	Name    string      `json:"name"`
	Choices []AskChoice `json:"choices,omitempty"`
	// Schema of what is typed, when there are no choices: as a field of a
	// form is written.
	Schema json.RawMessage `json:"schema,omitempty"`
}

// AskChoice is one of the choices: its value goes back, the rest is shown.
type AskChoice struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Sub   string `json:"sub,omitempty"`
	Note  string `json:"note,omitempty"`
}

// PinAsk asks for the company's own PIN, or says the one given was wrong.
type PinAsk struct {
	// For is what the PIN is for, as pairs a person reads above it.
	For   string `json:"for"`
	Pairs []Pair `json:"pairs,omitempty"`
	// Error: "wrong", with how many tries the company says are left.
	Error     string `json:"error,omitempty"`
	TriesLeft *int   `json:"tries_left,omitempty"`
}

// Wait says the answer comes later, to POST /v1/app/answers/{request}.
type Wait struct {
	Text string `json:"text"`
	// For is how long, as "20m" or "3h".
	For string `json:"for,omitempty"`
	// Stop is the button that gives up, in the company's words.
	Stop string `json:"stop,omitempty"`
}

// Until is when a wait that starts now is over.
func (w Wait) Until(now time.Time) time.Time {
	d, err := time.ParseDuration(w.For)
	if err != nil {
		d = time.Hour
	}
	return now.Add(min(max(d, minWait), maxWait))
}

// LinkReply is what a company's system says while an account a person
// already has there is brought in (kind link).
type LinkReply struct {
	// SentTo is where the company sent its code, mostly hidden.
	SentTo string `json:"sent_to,omitempty"`
	Digits int    `json:"digits,omitempty"`
	// Pairs name the account it found, mostly hidden.
	Pairs []Pair `json:"pairs,omitempty"`
	// Error: "wrong", when the code is not the one it sent.
	Error     string `json:"error,omitempty"`
	TriesLeft *int   `json:"tries_left,omitempty"`
	// Account is the company's own number for the person: it is theirs.
	Account string `json:"account,omitempty"`
}

// Steps of bringing an account.
const (
	LinkStart = "start" // send the code
	LinkCode  = "code"  // here is the code they typed
)

// LinkStep is the link part of a request of kind link.
type LinkStep struct {
	Step string `json:"step"`
	Code string `json:"code,omitempty"`
}

var (
	accountRe  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ./_-]{0,39}$`)
	linkCodeRe = regexp.MustCompile(`^[0-9]{4,8}$`)
)

// GoodCode reports whether a code a person typed could be one.
func GoodCode(s string) bool { return linkCodeRe.MatchString(s) }

func (r *reader) ask(a *Ask) {
	a.Text = r.text("ask.text", a.Text, maxLine, true)
	f := &a.Field
	if f.Name == "customer" || !fieldRe.MatchString(f.Name) {
		r.fail("ask.field.name is %q, which cannot be a field's name", f.Name)
		return
	}
	if AsksSecret(strings.ReplaceAll(f.Name, "_", " ")) || AsksSecret(a.Text) {
		r.fail("ask asks for a PIN, a password, a code, a BVN, a NIN or a card; your own PIN is asked with pin")
		return
	}
	if len(f.Choices) > 0 {
		f.Schema = nil
		if len(f.Choices) > maxAskChoice {
			r.fail("ask.field.choices has %d, and %d is the most", len(f.Choices), maxAskChoice)
			return
		}
		seen := map[string]bool{}
		for i := range f.Choices {
			c, at := &f.Choices[i], fmt.Sprintf("ask.field.choices[%d]", i)
			if c.Value == "" || utf8.RuneCountInString(c.Value) > maxFieldLong || seen[c.Value] {
				r.fail("%s.value is empty, too long or there twice", at)
			}
			seen[c.Value] = true
			c.Label = r.text(at+".label", c.Label, maxTitle, true)
			c.Sub, c.Note = r.text(at+".sub", c.Sub, maxLine, false), r.text(at+".note", c.Note, maxLabel, false)
		}
		return
	}
	var p map[string]json.RawMessage
	if json.Unmarshal(f.Schema, &p) != nil || p == nil {
		r.fail("ask.field has neither choices nor a schema")
		return
	}
	if p["title"] == nil {
		t, _ := json.Marshal(string([]rune(a.Text)[:min(maxTitle, utf8.RuneCountInString(a.Text))]))
		p["title"] = json.RawMessage(t)
		f.Schema, _ = json.Marshal(p)
	}
	if _, err := f.command().Fields(); err != nil {
		r.fail("ask.field: %s", err.Error())
	}
}

// command is the field as a form of one, to draw and check it with.
func (f AskField) command() Command {
	raw, _ := json.Marshal(map[string]any{"type": "object", "required": []string{f.Name}, "properties": map[string]json.RawMessage{f.Name: f.Schema}})
	return Command{Name: "ask", Input: raw}
}

// Form is the field as a form of one; nil when it is choices.
func (f AskField) Form() map[string]any {
	if len(f.Choices) > 0 {
		return nil
	}
	return f.command().Schema()
}

// Problems say what is wrong with an answer to it; none when it fits.
func (f AskField) Problems(v any) []string {
	if len(f.Choices) > 0 {
		if !slices.ContainsFunc(f.Choices, func(c AskChoice) bool { return c.Value == v }) {
			return []string{"Choose one of them."}
		}
		return nil
	}
	c, in := f.command(), map[string]any{f.Name: v}
	probs := c.InputProblems(in)
	if len(probs) == 0 {
		return nil
	}
	return InputWords(c.Schema(), in, probs)
}

// Said is an answer in the words the person chose it by.
func (f AskField) Said(v any) string {
	for _, c := range f.Choices {
		if c.Value == v {
			return c.Label
		}
	}
	return fmt.Sprint(v)
}

func (r *reader) pairs(at string, in []Pair) []Pair {
	if len(in) > maxPairs {
		r.fail("%s has %d, and %d is the most", at, len(in), maxPairs)
		return nil
	}
	var out []Pair
	for i, p := range in {
		here := fmt.Sprintf("%s[%d]", at, i)
		l := r.text(here+".label", p.Label, maxTitle, true)
		out = append(out, Pair{Label: l, Value: r.figure(here+".value", l, p.Value)})
	}
	return out
}

func (r *reader) tries(at, said string, left *int) (string, *int) {
	switch {
	case said == "":
		return "", nil
	case said != "wrong":
		r.fail("%s.error is %q, and it is wrong; use sorry for anything else", at, said)
	case left != nil && (*left < 1 || *left > 20):
		r.fail("%s.tries_left is %d; when there are none left, answer sorry", at, *left)
	}
	return said, left
}

func (r *reader) pin(p *PinAsk) {
	if r.doc == nil || r.doc.Pin == nil {
		r.fail("it asks for your PIN, and your app does not say it has one (Who and trust)")
		return
	}
	p.For = r.text("pin.for", p.For, maxLine, p.Error == "")
	p.Pairs = r.pairs("pin.pairs", p.Pairs)
	p.Error, p.TriesLeft = r.tries("pin", p.Error, p.TriesLeft)
}

func (r *reader) wait(w *Wait) {
	w.Text = r.text("wait.text", w.Text, maxLine, true)
	w.Stop = r.text("wait.stop", w.Stop, maxLabel, false)
	if w.For != "" {
		if d, err := time.ParseDuration(w.For); err != nil || d < minWait || d > maxWait {
			r.fail("wait.for is %q; say how long as \"20m\" or \"3h\", from a minute to a day", w.For)
		}
	}
}

// link reads a reply to a request of kind link.
func (r *reader) link(l *LinkReply) {
	if l.Account != "" {
		if !accountRe.MatchString(l.Account) || len(l.Account) > maxAccount {
			r.fail("account is up to %d letters, digits, spaces, dots, dashes, underscores or slashes", maxAccount)
		}
		*l = LinkReply{Account: l.Account}
		return
	}
	l.Error, l.TriesLeft = r.tries("link", l.Error, l.TriesLeft)
	if l.Error != "" {
		return
	}
	l.SentTo = r.text("link.sent_to", l.SentTo, maxLine, true)
	l.Pairs = r.pairs("link.pairs", l.Pairs)
	if l.Digits == 0 {
		l.Digits = 6
	}
	if l.Digits < 4 || l.Digits > 8 {
		r.fail("link.digits is %d, and a code has 4 to 8", l.Digits)
	}
}
