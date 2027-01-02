package wd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/israel-duff/taskiem/engine/expr"
)

// Made tools (decision 0073): a workflow started on demand declares itself
// a tool with a top-level tool block. What it is called, the command that
// calls it, who it is for and what it answers with. It is not part of what
// a run does (decide() never reads it). Who may use it is the workflow's
// own Roles. The rules here need nothing but the definition; the ones that
// need the platform (a reserved word, a step that moves money, care) are
// in engine/wdcheck, and the one that needs the business (a command
// another deployed workflow has) is checked when a version is published.

// Tool is a workflow's tool block.
type Tool struct {
	Name    string   `json:"name"`
	Command string   `json:"command"`
	About   string   `json:"about"`
	Says    []string `json:"says,omitempty"`
	Icon    string   `json:"icon,omitempty"`
	// For is who may call it: members (the default), customers, linked.
	For    string  `json:"for,omitempty"`
	Answer *Answer `json:"answer,omitempty"`
}

// Audience is For, members when left out.
func (t *Tool) Audience() string {
	if t == nil || t.For == "" {
		return ToolForMembers
	}
	return t.For
}

const (
	ToolForMembers   = "members"
	ToolForCustomers = "customers"
	ToolForLinked    = "linked"
)

// Answer is what a tool's run says when it ends (made tools §7): a text,
// a card, a list, or one of the screens of screens.go, drawn from the run's outputs by the API, never in the
// run. Its expressions read outputs and, in a list's item and actions,
// item; nothing else.
type Answer struct {
	Type string `json:"type"` // text | card | list | steps | people | progress | home
	// text (and, on people, progress and home, words under the title)
	Text string `json:"text,omitempty"`
	// card (Title too for the rest but home; Lines for people and progress;
	// Buttons for all)
	Title   string       `json:"title,omitempty"`
	Ref     string       `json:"ref,omitempty"`
	State   *AnswerState `json:"state,omitempty"`
	Lines   []AnswerLine `json:"lines,omitempty"`
	Amount  string       `json:"amount,omitempty"`
	Buttons []Button     `json:"buttons,omitempty"`
	// list (From and Item for steps and people)
	From    string      `json:"from,omitempty"`
	Item    *AnswerItem `json:"item,omitempty"`
	Empty   string      `json:"empty,omitempty"`
	Actions []Button    `json:"actions,omitempty"`
	// steps: every stage in order, and which one it is at
	Stages []string `json:"stages,omitempty"`
	Now    string   `json:"now,omitempty"`
	// people: what the business's own words for a state mean
	States map[string]string `json:"states,omitempty"`
	// progress: two numbers, in kobo with Money
	Value  string `json:"value,omitempty"`
	Target string `json:"target,omitempty"`
	Money  bool   `json:"money,omitempty"`
	// home
	Tiles []AnswerTile `json:"tiles,omitempty"`
	// On any of them: a picture over it, and a longer answer to open
	// (parts.go).
	Photo *AnswerPhoto `json:"photo,omitempty"`
	Full  *AnswerFull  `json:"full,omitempty"`
}

// AnswerState is a card's or a row's state pill. A step's and a person's
// state is one value, written by itself.
type AnswerState struct {
	Text string `json:"text"`
	Tone string `json:"tone,omitempty"`
	word bool
}

// UnmarshalJSON reads a pill, or a step's or a person's one value.
func (s *AnswerState) UnmarshalJSON(raw []byte) error {
	if bytes.HasPrefix(bytes.TrimSpace(raw), []byte(`"`)) {
		*s = AnswerState{word: true}
		return json.Unmarshal(raw, &s.Text)
	}
	type pill AnswerState
	return json.Unmarshal(raw, (*pill)(s))
}

// MarshalJSON writes it as it was read.
func (s AnswerState) MarshalJSON() ([]byte, error) {
	if s.word {
		return json.Marshal(s.Text)
	}
	type pill AnswerState
	return json.Marshal(pill(s))
}

// AnswerLine is one labelled line of a card.
type AnswerLine struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// AnswerItem is how each row of a list answer reads, each step of a list
// of steps (Title, Sub, State), and each person (Name, Sub, State, Turn).
type AnswerItem struct {
	Title string       `json:"title,omitempty"`
	Name  string       `json:"name,omitempty"`
	Sub   string       `json:"sub,omitempty"`
	State *AnswerState `json:"state,omitempty"`
	// Value is a row's figure, at its right, or Amount in kobo.
	Value  string `json:"value,omitempty"`
	Amount string `json:"amount,omitempty"`
	// Turn: it is this person's now.
	Turn string `json:"turn,omitempty"`
}

// AnswerTile is one figure of a home card: Value, or Amount in kobo.
type AnswerTile struct {
	Label  string `json:"label"`
	Value  string `json:"value,omitempty"`
	Amount string `json:"amount,omitempty"`
	Sub    string `json:"sub,omitempty"`
}

// Button is a button on an answer (or, later, a message). It does one
// thing: it fills the form of the tool it names with its inputs (it does
// not run it), calls a number, opens a page of the business's own website,
// or gives a card to share in a chat.
type Button struct {
	Label  string         `json:"label"`
	Tool   string         `json:"tool,omitempty"`
	Inputs map[string]any `json:"inputs,omitempty"`
	Once   bool           `json:"once,omitempty"`
	Call   string         `json:"call,omitempty"`
	Link   string         `json:"link,omitempty"`
	Share  *AnswerShare   `json:"share,omitempty"`
}

// The answer's limits (made tools §7).
const (
	AnswerTextMax    = 1500
	AnswerRowButtons = 2
	// The ones a company's own system's answer has too: engine/bizapps
	// reads them here, so that the two doors cannot drift apart.
	AnswerCardLines  = 8 // with the amount, which is one of them
	AnswerCardButton = 4
	AnswerSteps      = 10
	AnswerPeople     = 30
	AnswerTiles      = 4
	AnswerSections   = 10
	AnswerShareLines = 8
	AnswerShareBs    = 2
	// CustomerInputs is how many flat inputs a customers' tool may ask:
	// its form is WhatsApp's, ten fields at most.
	CustomerInputs = 10
)

var (
	toolCommand = regexp.MustCompile(`^[a-z][a-z0-9-]{1,23}$`)
	// answerExprs read only what the completed run gave back.
	answerExprs = expr.MustNewWithRoots("outputs", "item")
	// oneOutput is an expression that is one output, as it is.
	oneOutput = regexp.MustCompile(`^=\s*outputs\.([a-z][a-z0-9_]*)\s*$`)
)

// IsTool reports whether the definition declares itself a tool.
func (d *Definition) IsTool() bool { return d.Tool != nil }

// checkTool holds a tool block to the rules that need only the definition
// (made tools §5, §7, §11, §12).
func checkTool(d *Definition) []Problem {
	t := d.Tool
	if t == nil {
		return nil
	}
	var out []Problem
	add := func(path, format string, a ...any) {
		out = append(out, Problem{Path: path, Message: fmt.Sprintf(format, a...)})
	}
	if d.Trigger.Type != "manual" {
		add("/tool", "a tool is started by a person: its trigger must be manual, not %s", d.Trigger.Type)
	}
	if !toolCommand.MatchString(t.Command) {
		add("/tool/command", "a tool's command is 2 to 24 lowercase letters, digits and dashes, starting with a letter")
	}
	seen := map[string]bool{}
	for i, s := range t.Says {
		f := strings.Join(strings.Fields(strings.ToLower(s)), " ")
		if seen[f] {
			add(fmt.Sprintf("/tool/says/%d", i), "%q is said twice", s)
		}
		seen[f] = true
	}
	if t.For == ToolForLinked {
		add("/tool/for", "tools for linked businesses come later (made tools T7); use members or customers")
	}
	if t.Audience() == ToolForCustomers {
		out = append(out, customerInputs(d)...)
	}
	if t.Answer != nil {
		out = append(out, checkAnswer(d, t.Answer, "/tool/answer", false)...)
	}
	return out
}

// customerInputs: a customers' tool is asked by WhatsApp's form only, so
// its inputs are flat (no objects or lists) and ten at most.
func customerInputs(d *Definition) []Problem {
	schema, _ := d.InputsSchema()
	s, _ := schema.(map[string]any)
	props, _ := s["properties"].(map[string]any)
	var out []Problem
	if len(props) > CustomerInputs {
		out = append(out, Problem{Path: "/inputs", Message: fmt.Sprintf("a tool for customers asks at most %d things, in WhatsApp's form; this asks %d", CustomerInputs, len(props))})
	}
	names := make([]string, 0, len(props))
	for k := range props {
		names = append(names, k)
	}
	slices.Sort(names)
	for _, k := range names {
		p, _ := props[k].(map[string]any)
		if typ, _ := p["type"].(string); typ == "object" || typ == "array" {
			out = append(out, Problem{Path: "/inputs/schema/properties/" + k, Message: "a tool for customers asks only plain fields, which a form can carry: not a group or a list"})
		}
	}
	return out
}

// checkAnswer holds an answer to its shape's limits, and its expressions
// to the outputs the workflow declares (public ones only, for customers).
// at is where it is; section, that it is a part of a longer answer.
func checkAnswer(d *Definition, a *Answer, at string, section bool) []Problem {
	var out []Problem
	add := func(path, format string, args ...any) {
		out = append(out, Problem{Path: path, Message: fmt.Sprintf(format, args...)})
	}
	if len(d.Outputs) == 0 {
		add(at, "a tool that answers declares outputs: the answer is drawn from what the run gives back")
		return out
	}
	outputs := map[string]Output{}
	for _, o := range d.Outputs {
		outputs[o.Name] = o
	}
	customers := d.Tool.Audience() != ToolForMembers
	// reads checks one of the answer's values: text, or an expression
	// over outputs (and item, where withItem).
	reads := func(path, v string, withItem bool) {
		if !strings.HasPrefix(v, "=") {
			return
		}
		refs, err := answerExprs.References(v)
		if err != nil {
			add(path, "%v", err)
			return
		}
		if refs.Roots["item"] && !withItem {
			add(path, "item is a list's row: only a list's item and actions read it")
		}
		paths, err := answerExprs.Paths(v, "outputs")
		if err != nil {
			add(path, "%v", err)
			return
		}
		for _, p := range paths {
			if len(p) < 2 {
				add(path, "an answer names the output it shows: outputs.<name>, not outputs as a whole")
				continue
			}
			o, ok := outputs[p[1]]
			switch {
			case !ok:
				add(path, "no output is called %q", p[1])
			case customers && !o.Public:
				add(path, "%q is not marked public, and a tool for customers shows only public outputs", p[1])
			}
		}
	}
	buttons := func(path string, bs []Button, max int, withItem bool) {
		if len(bs) > max {
			add(path, "at most %d buttons here, not %d", max, len(bs))
		}
		for i, b := range bs {
			bp := fmt.Sprintf("%s/%d", path, i)
			if checkButton(b, bp, withItem, add, reads); b.Tool == "" {
				continue
			}
			if !toolCommand.MatchString(b.Tool) {
				add(bp+"/tool", "a button names a tool by its command")
			}
			for k, v := range b.Inputs {
				if s, ok := v.(string); ok {
					reads(bp+"/inputs/"+k, s, withItem)
				}
			}
		}
	}
	// number checks a value that has to be a number: an output that is
	// shown as it is, is one.
	number := func(path, v string, withItem bool) {
		reads(path, v, withItem)
		if m := oneOutput.FindStringSubmatch(v); m != nil {
			if o, ok := outputs[m[1]]; ok && o.Type != "number" && o.Type != "integer" {
				add(path, "%q is %s, and this is a number", m[1], o.Type)
			}
		} else if !strings.HasPrefix(v, "=") && v != "" {
			if _, err := strconv.ParseFloat(v, 64); err != nil {
				add(path, "%q is not a number", v)
			}
		}
	}
	// figure checks a value or, in kobo, an amount.
	figure := func(path, value, amount string, withItem bool) {
		if value != "" && amount != "" {
			add(path, "give a value or an amount, not both")
		}
		reads(path+"/value", value, withItem)
		number(path+"/amount", amount, withItem)
	}
	// rows checks the list the answer's rows, steps or people come from.
	rows := func(what string) {
		o, ok := outputs[a.From]
		switch {
		case !ok:
			add(at+"/from", "no output is called %q", a.From)
		case o.Type != "list":
			add(at+"/from", "%s from an output of type list; %q is %s", what, a.From, o.Type)
		case customers && !o.Public:
			add(at+"/from", "%q is not marked public, and a tool for customers shows only public outputs", a.From)
		}
	}
	switch a.Type {
	case "text":
		if a.Text == "" {
			add(at+"/text", "a text answer says something")
		}
		if !strings.HasPrefix(a.Text, "=") && len([]rune(a.Text)) > AnswerTextMax {
			add(at+"/text", "an answer is at most %d characters", AnswerTextMax)
		}
		reads(at+"/text", a.Text, false)
	case "card":
		reads(at+"/title", a.Title, false)
		reads(at+"/ref", a.Ref, false)
		reads(at+"/amount", a.Amount, false)
		if a.State != nil {
			reads(at+"/state/text", a.State.Text, false)
		}
		if n := len(a.Lines); n > AnswerCardLines || n == AnswerCardLines && a.Amount != "" {
			add(at+"/lines", "a card has at most %d lines, the amount one of them", AnswerCardLines)
		}
		for i, l := range a.Lines {
			reads(fmt.Sprintf("%s/lines/%d/value", at, i), l.Value, false)
		}
		buttons(at+"/buttons", a.Buttons, AnswerCardButton, false)
	case "list":
		rows("a list answer's rows come")
		reads(at+"/title", a.Title, false)
		if a.Item == nil {
			add(at+"/item", "a list answer says how each row reads")
		} else {
			reads(at+"/item/title", a.Item.Title, true)
			reads(at+"/item/sub", a.Item.Sub, true)
			if a.Item.State != nil {
				reads(at+"/item/state/text", a.Item.State.Text, true)
			}
			figure(at+"/item", a.Item.Value, a.Item.Amount, true)
		}
		buttons(at+"/actions", a.Actions, AnswerRowButtons, true)
	case "steps", "people", "progress", "home":
		checkScreen(a, at, add, reads, number, figure, rows)
		for i, l := range a.Lines {
			reads(fmt.Sprintf("%s/lines/%d/value", at, i), l.Value, false)
		}
		buttons(at+"/buttons", a.Buttons, AnswerCardButton, false)
	}
	if a.Type == "text" || a.Type == "list" {
		buttons(at+"/buttons", a.Buttons, AnswerCardButton, false)
	}
	checkShares(a, at, add, reads, number, buttons)
	if a.Photo != nil {
		reads(at+"/photo/value", a.Photo.Value, false)
		reads(at+"/photo/words", a.Photo.Words, false)
		checkLink(a.Photo.Value, at+"/photo/value", add)
	}
	if f := a.Full; f != nil {
		if section {
			add(at+"/full", "a part of a longer answer does not open to another")
			return out
		}
		reads(at+"/full/title", f.Title, false)
		reads(at+"/full/sub", f.Sub, false)
		if n := len(f.Sections); n == 0 || n > AnswerSections {
			add(at+"/full/sections", "a longer answer has 1 to %d parts, not %d", AnswerSections, n)
		}
		for i := range f.Sections {
			out = append(out, checkAnswer(d, &f.Sections[i], fmt.Sprintf("%s/full/sections/%d", at, i), true)...)
		}
	}
	return out
}
