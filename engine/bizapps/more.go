package bizapps

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"unicode/utf8"

	"github.com/israel-duff/taskiem/engine/wd"
)

// The rest of what an answer may hold (docs/contracts/app-v1.md, "The
// answer"; spec §8.4 and §7.5, phase A2): people and what each has done,
// how far along something is, terms to agree to, a card to share in a chat,
// and the choices of a form that only the company's system knows.

const (
	maxPeople  = wd.AnswerPeople
	maxLines   = 12
	maxChoice  = 50
	maxShareBs = 2
)

// Person is one of the people of an answer: an Ajo, a rota, who must agree.
type Person struct {
	Name string `json:"name"`
	Sub  string `json:"sub,omitempty"`
	// State: done, waiting, late, no, or none.
	State string `json:"state,omitempty"`
	// Turn: it is theirs now.
	Turn bool `json:"turn,omitempty"`
	// Word is the business's own word for the state ("Paid"), in what its
	// own people are shown (Taskiem's alone to give).
	Word string `json:"word,omitempty"`
}

// Progress is how far along something is.
type Progress struct {
	// Value is where it is and Target where it goes, in words.
	Value   string `json:"value"`
	Target  string `json:"target"`
	Percent int    `json:"percent"`
}

// Terms are what a person gets and gives, shown whole before they agree.
type Terms struct {
	Get  Pair `json:"get"`
	Give Pair `json:"give"`
	// Loan has every figure of a loan. It is read, checked to be whole, and
	// shown as get, give and the answer's pairs; it does not go further.
	Loan     *Loan  `json:"loan,omitempty"`
	Document *Paper `json:"document,omitempty"`
}

// Paper is a paper to read, on the company's own website.
type Paper struct {
	Label string `json:"label"`
	Link  string `json:"link"`
}

// Loan is a loan's whole cost. One with a figure missing is not shown.
type Loan struct {
	Received   string `json:"received"`
	Repaid     string `json:"repaid"`
	Interest   string `json:"interest"`
	Fees       string `json:"fees"`
	YearlyRate string `json:"yearly_rate"`
	Due        string `json:"due"`
	Late       string `json:"late"`
}

// Share is a card a person may send in one of their own chats. Who presses
// its buttons there is told to the company as anyone asking a command is;
// nothing is told of the chat.
type Share struct {
	Title    string    `json:"title"`
	Sub      string    `json:"sub,omitempty"`
	Pairs    []Pair    `json:"pairs,omitempty"`
	Progress *Progress `json:"progress,omitempty"`
	Buttons  []Button  `json:"buttons"`
}

// loanRe are words of a loan's terms: those are sent as a loan, whole.
var loanRe = regexp.MustCompile(`(?i)\b(loans?|borrow(ed|ing)?|lend(ing|er)?|interest|repay(ment|ments)?|credit limit)\b`)

func (r *reader) people(in []Person) []Person {
	if len(in) == 0 || len(in) > maxPeople {
		r.fail("answer.people has %d, and it is 1 to %d", len(in), maxPeople)
		return nil
	}
	out := make([]Person, 0, len(in))
	for i, p := range in {
		at := fmt.Sprintf("answer.people[%d]", i)
		if !slices.Contains([]string{"", "done", "waiting", "late", "no"}, p.State) {
			r.fail("%s.state is %q, and it is done, waiting, late or no", at, p.State)
		}
		out = append(out, Person{Name: r.text(at+".name", p.Name, maxTitle, true), Sub: r.text(at+".sub", p.Sub, maxLine, false), State: p.State, Turn: p.Turn})
	}
	return out
}

func (r *reader) progress(at string, p *Progress) *Progress {
	if p == nil {
		return nil
	}
	if p.Percent < 0 || p.Percent > 100 {
		r.fail("%s.percent is %d, and it is 0 to 100", at, p.Percent)
	}
	return &Progress{Value: r.figure(at+".value", "", p.Value), Target: r.figure(at+".target", "", p.Target), Percent: p.Percent}
}

// terms reads an answer's terms and its lines. Money lent is told whole or
// not at all.
func (r *reader) terms(a *Answer, t *Terms, lines []Pair) {
	if t == nil {
		r.fail("answer.terms is missing")
		return
	}
	pair := func(at string, p Pair) Pair {
		l := r.text(at+".label", p.Label, maxTitle, true)
		return Pair{Label: l, Value: r.figure(at+".value", l, p.Value)}
	}
	out := &Terms{}
	if l := t.Loan; l != nil {
		for _, f := range [][2]string{{"received", l.Received}, {"repaid", l.Repaid}, {"interest", l.Interest}, {"fees", l.Fees}, {"yearly_rate", l.YearlyRate}, {"due", l.Due}, {"late", l.Late}} {
			if cleanLine(f[1]) == "" {
				r.fail("answer.terms.loan.%s is empty; a loan is shown with every figure or not at all (say \"None\" when there is none)", f[0])
				return
			}
		}
		t.Get, t.Give = Pair{"You receive", l.Received}, Pair{"You repay in all", l.Repaid}
		lines = append([]Pair{{"Interest", l.Interest}, {"Fees", l.Fees}, {"Rate for a year", l.YearlyRate}, {"To be paid by", l.Due}, {"If you pay late", l.Late}}, lines...)
	} else {
		all := a.Title + " " + a.Sub + " " + a.Text + " " + t.Get.Label + " " + t.Give.Label
		for _, p := range lines {
			all += " " + p.Label
		}
		if loanRe.MatchString(all) {
			r.fail("these terms read as a loan's; send them as answer.terms.loan, with every figure")
			return
		}
	}
	if len(lines) > maxLines {
		r.fail("answer.pairs has %d with the loan's own, and %d is the most", len(lines), maxLines)
		return
	}
	out.Get, out.Give = pair("answer.terms.get", t.Get), pair("answer.terms.give", t.Give)
	for i, p := range lines {
		a.Pairs = append(a.Pairs, pair(fmt.Sprintf("answer.pairs[%d]", i), p))
	}
	if d := t.Document; d != nil {
		if !ownLink(d.Link, r.links) {
			r.fail("answer.terms.document opens a page that is not on a website you have proved is yours")
			return
		}
		out.Document = &Paper{Label: r.text("answer.terms.document.label", d.Label, maxTitle, true), Link: d.Link}
	}
	a.Terms = out
}

func (r *reader) share(at string, s *Share) *Share {
	out := &Share{Title: r.text(at+".title", s.Title, maxTitle, true), Sub: r.text(at+".sub", s.Sub, maxLine, false), Pairs: r.pairs(at+".pairs", s.Pairs), Progress: r.progress(at+".progress", s.Progress)}
	if len(s.Buttons) == 0 || len(s.Buttons) > maxShareBs {
		r.fail("%s.buttons has %d, and it is 1 or %d", at, len(s.Buttons), maxShareBs)
		return nil
	}
	for i, b := range s.Buttons {
		if b.Share != nil || b.Call != "" {
			r.fail("%s.buttons[%d] starts a command or opens a link", at, i)
			return nil
		}
	}
	out.Buttons = r.buttons(at+".buttons", s.Buttons)
	return out
}

// Known is the share as a person's app is told it: no values of its
// buttons, which stay with Taskiem.
func (s *Share) Known() *Share {
	if s == nil {
		return nil
	}
	out := *s
	out.Buttons = slices.Clone(s.Buttons)
	for i := range out.Buttons {
		out.Buttons[i].Input = nil
	}
	return &out
}

// --- choices of a form ---

// ChoicesAsk is the choices part of a request of kind choices: which list,
// and for which field of the command's form. Input has what is filled in
// so far.
type ChoicesAsk struct {
	Name  string `json:"name"`
	Field string `json:"field"`
}

// Choices is what a company's system lists.
type Choices struct {
	Choices []AskChoice `json:"choices"`
	// Empty is what to say when there are none.
	Empty string `json:"empty,omitempty"`
}

// ReadChoices reads the body of a 200 to a request of kind choices.
func ReadChoices(raw []byte, doc *Document, links []string) (Reply, error) {
	var top struct {
		Choices *[]AskChoice    `json:"choices"`
		Empty   string          `json:"empty"`
		Sorry   json.RawMessage `json:"sorry"`
	}
	if len(raw) > MaxResponse || !utf8.Valid(raw) || json.Unmarshal(raw, &top) != nil {
		return Reply{}, fmt.Errorf("%w: it is not of the contract's shape", ErrAnswer)
	}
	if top.Sorry != nil {
		return ReadReply(raw, doc, links)
	}
	if top.Choices == nil {
		return Reply{}, fmt.Errorf("%w: a request of kind choices is answered with choices or sorry", ErrAnswer)
	}
	r := reader{doc: doc, links: links}
	out := &Choices{Choices: *top.Choices, Empty: r.text("empty", top.Empty, maxLine, len(*top.Choices) == 0)}
	r.choices("choices", out.Choices, maxChoice)
	if r.wrong != "" {
		return Reply{}, fmt.Errorf("%w: %s", ErrAnswer, r.wrong)
	}
	return Reply{Listed: out}, nil
}

// choices reads a list to choose from, in place.
func (r *reader) choices(at string, cs []AskChoice, most int) {
	if len(cs) > most {
		r.fail("%s has %d, and %d is the most", at, len(cs), most)
		return
	}
	seen := map[string]bool{}
	for i := range cs {
		c, here := &cs[i], fmt.Sprintf("%s[%d]", at, i)
		if c.Value == "" || utf8.RuneCountInString(c.Value) > maxFieldLong || seen[c.Value] {
			r.fail("%s.value is empty, too long or there twice", here)
		}
		seen[c.Value] = true
		c.Label = r.text(here+".label", c.Label, maxTitle, true)
		c.Sub, c.Note = r.text(here+".sub", c.Sub, maxLine, false), r.text(here+".note", c.Note, maxLabel, false)
	}
}

// LiveField is a field whose choices the company's system lists.
type LiveField struct {
	Field string
	// List is the list's name, as the company calls it.
	List string
	// After are the fields it is asked again for when they change.
	After []string
}

// Live are the command's fields whose choices come from the company's
// system, by field.
func (c Command) Live() map[string]LiveField {
	var form struct {
		Properties map[string]struct {
			Choices any      `json:"choices"`
			After   []string `json:"choices_after"`
		} `json:"properties"`
	}
	if len(c.Input) == 0 || json.Unmarshal(c.Input, &form) != nil {
		return nil
	}
	out := map[string]LiveField{}
	for n, p := range form.Properties {
		if l, _ := p.Choices.(string); l != "" {
			out[n] = LiveField{Field: n, List: l, After: p.After}
		}
	}
	return out
}

var listRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,39}$`)

// liveProblem says what is wrong with a field's choices or choices_after.
func liveProblem(name string, p map[string]json.RawMessage, all map[string]map[string]json.RawMessage) error {
	list, ok := p["choices"]
	after, has := p["choices_after"]
	if !ok {
		if has {
			return fmt.Errorf("%s: choices_after goes with choices.", name) //nolint:revive,staticcheck // a sentence for a person
		}
		return nil
	}
	var l, t string
	_ = json.Unmarshal(p["type"], &t)
	if json.Unmarshal(list, &l) != nil || !listRe.MatchString(l) {
		return fmt.Errorf("%s: choices is the name your system knows the list by, in small letters, such as \"savings\". A list that never changes goes in enum.", name) //nolint:revive,staticcheck // a sentence for a person
	}
	if t != "string" || p["enum"] != nil || p["format"] != nil || p["default"] != nil || p["x-field"] != nil {
		return fmt.Errorf("%s: a field with choices from your system is a plain string, with no enum, format or default.", name) //nolint:revive,staticcheck // a sentence for a person
	}
	if has {
		var fs []string
		if json.Unmarshal(after, &fs) != nil || len(fs) == 0 {
			return fmt.Errorf("%s: choices_after lists the fields its choices depend on.", name) //nolint:revive,staticcheck // a sentence for a person
		}
		for _, f := range fs {
			if _, ok := all[f]; !ok || f == name {
				return fmt.Errorf("%s: its choices depend on %q, which is not another field of the form.", name, f) //nolint:revive,staticcheck // a sentence for a person
			}
		}
	}
	return nil
}
