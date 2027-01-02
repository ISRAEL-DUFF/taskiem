package bizapps

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Ready-made starts, and what Describe it drafts (docs/spec/business-apps.md
// §9.6): an app written as what each command does over a table of the
// business's, or, where the business has its own system, as its commands
// and forms alone. Taskiem writes the workflow of each command from it
// (startflow.go), so whose rows a person sees is never left to whoever
// wrote the start: a table of people's things is always read by who is
// asking, and by nothing they typed.

// What a command of a start does.
const (
	DoesShow   = "show"   // reads: the first row as a card, or the rows as a list
	DoesAdd    = "add"    // adds a row, theirs
	DoesChange = "change" // changes one row of theirs, named by its number
)

// Whose rows a table holds.
const (
	WhoseAsker = "asker" // what people add themselves: theirs by who they are to the business
	WhosePhone = "phone" // what the business writes about them: theirs by their phone number
	WhoseAll   = "all"   // the same for everybody: prices, opening days
)

// Start is an app before it is made.
type Start struct {
	ID    string `json:"id,omitempty"`
	Title string `json:"title,omitempty"`
	// Line says what the start is for, in the list of them.
	Line string `json:"line,omitempty"`
	Icon string `json:"icon,omitempty"`
	// System: only a system of the business's own can answer it, because
	// it keeps other people's money (§9.5).
	System   bool           `json:"system,omitempty"`
	About    string         `json:"about"`
	Home     string         `json:"home,omitempty"`
	Tables   []StartTable   `json:"tables"`
	Commands []StartCommand `json:"commands"`
}

// StartTable is a table a start makes. One that holds people's things gets
// their name, phone and a number of its own besides (Own).
type StartTable struct {
	Name    string        `json:"name"`
	Title   string        `json:"title"`
	Whose   string        `json:"whose"`
	Columns []StartColumn `json:"columns"`
}

// StartColumn is one of its columns, or a field of a form.
type StartColumn struct {
	Name     string   `json:"name"`
	Title    string   `json:"title"`
	Type     string   `json:"type"` // text, integer, number, boolean, date
	Money    bool     `json:"money,omitempty"`
	Required bool     `json:"required,omitempty"`
	Choices  []string `json:"choices,omitempty"`
	// Ask: the business is asked for the choices before the app is made,
	// in these words.
	Ask string `json:"ask,omitempty"`
}

// StartCommand is one of its commands.
type StartCommand struct {
	Name  string   `json:"name"`
	Title string   `json:"title,omitempty"`
	About string   `json:"about"`
	Says  []string `json:"says,omitempty"`
	Does  string   `json:"does"`
	Table string   `json:"table,omitempty"`
	// Asks are the columns the person fills in: what is written, or, for
	// show, what the rows must have.
	Asks []string `json:"asks,omitempty"`
	// Sets are columns written without asking.
	Sets map[string]string `json:"sets,omitempty"`
	// Leaves out rows whose column has the value.
	Without map[string]string `json:"without,omitempty"`
	// From is a date column: only today's rows and later ones.
	From string `json:"from,omitempty"`
	// Order is the column rows come by (created_at: as they were added), the
	// last first when Last.
	Order string `json:"order,omitempty"`
	Last  bool   `json:"last,omitempty"`
	// Free are columns no two rows may share: a day and a time.
	Free []string `json:"free,omitempty"`
	// Most is how many a person may have at once; 0 is any number.
	Most int `json:"most,omitempty"`
	// How it reads. List: rows, not one card. Head and Sub, State and Lines
	// are columns.
	List  bool     `json:"list,omitempty"`
	Head  string   `json:"head,omitempty"`
	Sub   string   `json:"sub,omitempty"`
	State string   `json:"state,omitempty"`
	Lines []string `json:"lines,omitempty"`
	// Tiles makes one row a home card: these of its columns are its
	// figures, the rest its words.
	Tiles []string `json:"tiles,omitempty"`
	// Empty is what is said when there is nothing; Done when it is done.
	Empty string `json:"empty,omitempty"`
	Done  string `json:"done,omitempty"`
	// Buttons start other commands of the app.
	Buttons []StartButton `json:"buttons,omitempty"`
	// Fields and Reads are a command only the business's own system can
	// answer: its form, and that it only reads.
	Fields []StartColumn `json:"fields,omitempty"`
	Reads  bool          `json:"reads,omitempty"`
}

// StartButton starts a command; Number gives it the row's number.
type StartButton struct {
	Label   string `json:"label"`
	Command string `json:"command"`
	Number  bool   `json:"number,omitempty"`
}

// Limits of a start.
const (
	maxStartTables  = 4
	maxStartColumns = 12
	maxStartChoices = 30
	maxStartLines   = 5
	maxStartAsks    = 8
)

// Columns every table of people's things has, made by Taskiem.
const (
	ColCustomer = "customer"
	ColName     = "name"
	ColPhone    = "phone"
	ColRef      = "ref"
)

var (
	startCols  = []string{ColCustomer, ColName, ColPhone, ColRef}
	startTypes = []string{"text", "integer", "number", "boolean", "date"}
	columnRe   = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)
	// startKept are names a table of the business's cannot use.
	startKept = []string{"id", "created_at", "updated_at"}
)

// Own is the table with the columns Taskiem adds: who it is about, first.
func (t StartTable) Own() []StartColumn {
	var out []StartColumn
	if t.Whose != WhoseAll {
		out = append(out, StartColumn{Name: ColRef, Title: "Number", Type: "text"}, StartColumn{Name: ColName, Title: "Name", Type: "text"}, StartColumn{Name: ColPhone, Title: "Phone", Type: "phone"})
	}
	out = append(out, t.Columns...)
	if t.Whose == WhoseAsker {
		out = append(out, StartColumn{Name: ColCustomer, Title: "Person (filled in by Taskiem)", Type: "text"})
	}
	return out
}

func (t StartTable) column(name string) (StartColumn, bool) {
	i := slices.IndexFunc(t.Own(), func(c StartColumn) bool { return c.Name == name })
	if i < 0 {
		return StartColumn{}, false
	}
	return t.Own()[i], true
}

// Table is one of its tables by name.
func (s *Start) Table(name string) (StartTable, bool) {
	i := slices.IndexFunc(s.Tables, func(t StartTable) bool { return t.Name == name })
	if i < 0 {
		return StartTable{}, false
	}
	return s.Tables[i], true
}

// AnswersAtOnce reports whether a command only reads.
func (c StartCommand) AnswersAtOnce() bool { return c.Does == DoesShow || c.Does == "" && c.Reads }

// StartAsk is a list the business is asked for before the app is made.
type StartAsk struct {
	Table  string   `json:"table"`
	Column string   `json:"column"`
	Title  string   `json:"title"`
	Now    []string `json:"now"`
}

// Asked are what the business is asked before it is made.
func (s *Start) Asked() []StartAsk {
	out := []StartAsk{}
	for _, t := range s.Tables {
		for _, c := range t.Columns {
			if c.Ask != "" {
				out = append(out, StartAsk{Table: t.Name, Column: c.Name, Title: c.Ask, Now: c.Choices})
			}
		}
	}
	return out
}

// Fill puts the business's own choices in, by "table.column".
func (s *Start) Fill(choices map[string][]string) []Problem {
	var out []Problem
	for i := range s.Tables {
		for j := range s.Tables[i].Columns {
			c := &s.Tables[i].Columns[j]
			got, ok := choices[s.Tables[i].Name+"."+c.Name]
			if !ok || c.Ask == "" {
				continue
			}
			var kept []string
			for _, v := range got {
				if v = strings.Join(strings.Fields(v), " "); v != "" && !slices.Contains(kept, v) {
					kept = append(kept, v)
				}
			}
			at := "/choices/" + s.Tables[i].Name + "." + c.Name
			switch {
			case len(kept) == 0:
				out = append(out, Problem{Path: at, Message: c.Ask + ": write at least one."})
			case len(kept) > maxStartChoices:
				out = append(out, Problem{Path: at, Message: fmt.Sprintf("%s: keep to %d.", c.Ask, maxStartChoices)})
			case slices.ContainsFunc(kept, func(v string) bool { return utf8.RuneCountInString(v) > 60 }):
				out = append(out, Problem{Path: at, Message: c.Ask + ": keep each to 60 letters."})
			}
			c.Choices = kept
		}
	}
	return out
}

// Problems are what stops a start from being made, in plain words: a
// drafted one is held to them, and the ready-made ones are tested by them.
func (s *Start) Problems() []Problem {
	var out []Problem
	bad := func(path, format string, args ...any) {
		out = append(out, Problem{Path: path, Message: fmt.Sprintf(format, args...)})
	}
	columns := func(at string, cs []StartColumn, owned bool) {
		seen := map[string]bool{}
		for i, c := range cs {
			p := fmt.Sprintf("%s/%d", at, i)
			switch {
			case !columnRe.MatchString(c.Name) || slices.Contains(startKept, c.Name):
				bad(p+"/name", "%q cannot be a column's name: small letters, digits and _, starting with a letter; not id, created_at or updated_at.", c.Name)
			case owned && slices.Contains(startCols, c.Name):
				bad(p+"/name", "Taskiem adds %s itself: take it out.", c.Name)
			case seen[c.Name]:
				bad(p+"/name", "There are two called %s.", c.Name)
			}
			seen[c.Name] = true
			if n := utf8.RuneCountInString(c.Title); n == 0 || n > 40 {
				bad(p+"/title", "%s needs a title of up to 40 letters.", c.Name)
			}
			if AsksSecret(c.Title) || AsksSecret(strings.ReplaceAll(c.Name, "_", " ")) {
				bad(p+"/title", "No app may ask for %q.", c.Title)
			}
			if !slices.Contains(startTypes, c.Type) {
				bad(p+"/type", "%s is one of: %s.", c.Name, strings.Join(startTypes, ", "))
			}
			if c.Money && c.Type != "integer" && c.Type != "number" {
				bad(p+"/money", "%s is money, so it is a number.", c.Name)
			}
			if len(c.Choices) > 0 && c.Type != "text" || len(c.Choices) > maxStartChoices {
				bad(p+"/choices", "%s: choices are for a text column, %d at most.", c.Name, maxStartChoices)
			}
		}
	}
	if len(s.Tables) > maxStartTables {
		bad("/tables", "Keep to %d tables.", maxStartTables)
	}
	names := map[string]bool{}
	for i, t := range s.Tables {
		at := fmt.Sprintf("/tables/%d", i)
		if !columnRe.MatchString(t.Name) || names[t.Name] {
			bad(at+"/name", "%q cannot be a table's name: small letters, digits and _, each table its own.", t.Name)
		}
		names[t.Name] = true
		if n := utf8.RuneCountInString(t.Title); n == 0 || n > 60 {
			bad(at+"/title", "The table %s needs a title of up to 60 letters.", t.Name)
		}
		if t.Whose != WhoseAsker && t.Whose != WhosePhone && t.Whose != WhoseAll {
			bad(at+"/whose", "Say whose rows %s holds: asker, phone or all.", t.Name)
		}
		if len(t.Columns) == 0 || len(t.Columns) > maxStartColumns {
			bad(at+"/columns", "The table %s has 1 to %d columns.", t.Name, maxStartColumns)
		}
		columns(at+"/columns", t.Columns, t.Whose != WhoseAll)
	}
	for i, c := range s.Commands {
		at := fmt.Sprintf("/commands/%d", i)
		if c.Does == "" {
			columns(at+"/fields", c.Fields, false)
			if len(s.Tables) > 0 {
				bad(at+"/does", "%s must say what it does over a table: show, add or change.", c.Name)
			}
			continue
		}
		s.commandProblems(at, c, bad)
	}
	// What a document itself is held to: names, words, examples, home.
	d := s.Document("app-start", "App", nil)
	d.Help.Email = "help@example.com"
	for _, p := range d.Problems() {
		if p.Path != "/handle" && !strings.HasPrefix(p.Path, "/connection") {
			out = append(out, p)
		}
	}
	return out
}

func (s *Start) commandProblems(at string, c StartCommand, bad func(path, format string, args ...any)) {
	t, ok := s.Table(c.Table)
	if !ok {
		bad(at+"/table", "%s works on the table %q, which the app does not make.", c.Name, c.Table)
		return
	}
	need := func(path, col string) StartColumn {
		x, ok := t.column(col)
		if !ok {
			bad(at+path, "%s names %q, which is not a column of %s.", c.Name, col, t.Name)
		}
		return x
	}
	if len(c.Asks) > maxStartAsks {
		bad(at+"/asks", "%s asks at most %d things.", c.Name, maxStartAsks)
	}
	for _, a := range c.Asks {
		x := need("/asks", a)
		own := slices.Contains(startCols, a) && t.Whose != WhoseAll
		if own && (a != ColRef || c.Does != DoesShow) || t.Whose == WhoseAll && x.Type == "phone" {
			bad(at+"/asks", "%s cannot ask for %s: Taskiem fills in who is asking.", c.Name, a)
		}
	}
	for col, v := range c.Sets {
		need("/sets", col)
		if slices.Contains(startCols, col) || strings.HasPrefix(v, "=") || slices.Contains(c.Asks, col) {
			bad(at+"/sets", "%s sets %s to plain words, and does not ask for it too.", c.Name, col)
		}
	}
	for col, v := range c.Without {
		if x := need("/without", col); x.Type != "text" || strings.HasPrefix(v, "=") {
			bad(at+"/without", "%s leaves out rows by a text column's words.", c.Name)
		}
	}
	if c.From != "" {
		if x := need("/from", c.From); x.Type != "date" {
			bad(at+"/from", "%s starts from a date column.", c.Name)
		}
	}
	if c.Order != "" && c.Order != "created_at" {
		need("/order", c.Order)
	}
	for _, col := range append([]string{c.Head, c.Sub, c.State}, c.Lines...) {
		if col != "" {
			if need("/lines", col); col == ColCustomer || col == ColPhone {
				bad(at+"/lines", "%s cannot show %s.", c.Name, col)
			}
		}
	}
	if len(c.Tiles) > maxTiles || len(c.Tiles) > 0 && (c.Does != DoesShow || c.List) {
		bad(at+"/tiles", "%s has figures, and a home card is one row with at most %d.", c.Name, maxTiles)
	}
	for _, col := range c.Tiles {
		if col != c.Sub && col != c.State && !slices.Contains(c.Lines, col) {
			bad(at+"/tiles", "%s has a figure, %s, that is not one of the columns it shows.", c.Name, col)
		}
	}
	if len(c.Lines) > maxStartLines {
		bad(at+"/lines", "%s shows at most %d lines.", c.Name, maxStartLines)
	}
	for _, x := range []struct{ path, words string }{{"/empty", c.Empty}, {"/done", c.Done}} {
		if utf8.RuneCountInString(x.words) > 120 || strings.HasPrefix(x.words, "=") {
			bad(at+x.path, "%s: keep it to plain words, 120 letters.", c.Name)
		}
	}
	switch c.Does {
	case DoesShow:
		if c.Head == "" {
			bad(at+"/head", "Say which column %s puts first.", c.Name)
		}
		if c.Empty == "" {
			bad(at+"/empty", "Say what %s answers when there is nothing.", c.Name)
		}
		if len(c.Sets) > 0 || len(c.Free) > 0 || c.Most > 0 {
			bad(at, "%s only shows: it sets nothing.", c.Name)
		}
	case DoesAdd, DoesChange:
		if t.Whose == WhoseAll {
			bad(at+"/table", "%s would change rows everybody sees. Give it a table of people's own things.", c.Name)
		}
		if c.Done == "" {
			bad(at+"/done", "Say what %s answers when it is done.", c.Name)
		}
		if c.Does == DoesChange && len(c.Sets)+len(c.Asks) == 0 {
			bad(at+"/sets", "Say what %s changes.", c.Name)
		}
		if c.Does == DoesChange && len(c.Free) > 0 || c.Most < 0 || c.Most > 50 {
			bad(at+"/free", "Only a command that adds keeps a time free, and at most 50 each.")
		}
		for _, o := range s.Commands {
			if c.Does == DoesChange && o.Table == c.Table && slices.ContainsFunc(o.Free, func(f string) bool { _, set := c.Sets[f]; return set || slices.Contains(c.Asks, f) }) {
				bad(at+"/asks", "%s would move a row onto one that %s keeps free. Have people cancel and add again.", c.Name, o.Name)
				break
			}
		}
	default:
		bad(at+"/does", "%s does one of: show, add, change.", c.Name)
	}
	for _, f := range c.Free {
		need("/free", f)
		if !slices.Contains(c.Asks, f) {
			bad(at+"/free", "%s keeps %s free, so it asks for it.", c.Name, f)
		}
	}
	if len(c.Buttons) > 3 || c.List && len(c.Buttons) > 1 {
		bad(at+"/buttons", "%s has at most 3 buttons on a card and one on a list's rows.", c.Name)
	}
	for _, b := range c.Buttons {
		j := slices.IndexFunc(s.Commands, func(o StartCommand) bool { return o.Name == b.Command })
		if n := utf8.RuneCountInString(b.Label); n == 0 || n > 20 {
			bad(at+"/buttons", "A button has 1 to 20 letters.")
		}
		switch {
		case j < 0:
			bad(at+"/buttons", "The button %q starts %q, which is not one of the commands.", b.Label, b.Command)
		case b.Number && (t.Whose == WhoseAll || s.Commands[j].Does != DoesChange):
			bad(at+"/buttons", "The button %q gives a number to %s, which takes none.", b.Label, b.Command)
		}
	}
}

// Document is the app the start makes. workflows has each command's
// workflow; nil when the business's own system answers, its forms then in
// the document.
func (s *Start) Document(handle, name string, workflows map[string]string) *Document {
	d := &Document{App: Version, Handle: handle, Name: name, About: s.About, Sees: []string{SeesName, SeesPhone}, Commands: []Command{}}
	if s.Home != "" {
		d.Home = &Home{Command: s.Home}
	}
	for _, c := range s.Commands {
		x := Command{Name: c.Name, Title: c.Title, About: c.About, Says: c.Says}
		if wf := workflows[c.Name]; wf != "" {
			x.Workflow = wf
		} else {
			x.Input, x.AnswersAtOnce = s.form(c, true), c.AnswersAtOnce()
		}
		d.Commands = append(d.Commands, x)
	}
	return d
}

// form is a command's form as a JSON Schema; nil when it asks nothing.
// system: the last of the columns kept free is asked of the business's
// system, which knows what is free.
func (s *Start) form(c StartCommand, system bool) json.RawMessage {
	props, required := map[string]any{}, []string{}
	put := func(x StartColumn, must bool) {
		p := map[string]any{"title": x.Title, "type": map[string]string{"text": "string", "date": "string", "integer": "integer", "number": "number", "boolean": "boolean"}[x.Type]}
		switch {
		case x.Type == "date":
			p["format"] = "date"
		case system && len(c.Free) > 1 && x.Name == c.Free[len(c.Free)-1]:
			p["choices"], p["choices_after"] = x.Name, c.Free[:len(c.Free)-1]
		case len(x.Choices) > 0:
			p["enum"] = x.Choices
		case x.Type == "text":
			p["maxLength"] = 300
		case x.Money:
			p["minimum"], p["x-form"] = 1, map[string]any{"unit": "naira"}
		}
		props[x.Name] = p
		if must {
			required = append(required, x.Name)
		}
	}
	for _, x := range c.Fields {
		put(x, x.Required)
	}
	if t, ok := s.Table(c.Table); ok {
		if c.Does == DoesChange {
			put(StartColumn{Name: ColRef, Title: "Number", Type: "text"}, true)
		}
		for _, a := range c.Asks {
			x, _ := t.column(a)
			put(x, x.Required || c.Does == DoesShow || slices.Contains(c.Free, a))
		}
	}
	if len(props) == 0 {
		return nil
	}
	out := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		out["required"] = required
	}
	raw, _ := json.Marshal(out)
	return raw
}
