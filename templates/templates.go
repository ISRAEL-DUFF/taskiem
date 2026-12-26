// Package templates is the SME template library (spec 11.1, docs/templates.md):
// ready workflows for small businesses ("every Friday, text my customers
// who owe me"), each a wd/v1 definition with named, typed, described
// parameters and a plain-language description. They are files in this
// directory, embedded in the binary, served by GET /v1/templates,
// instantiated into draft workflows by POST /v1/templates/{id}/instantiate,
// offered to the AI builder as retrieval context (templates first, then
// free drafting), and named by embed apps' allowed_templates.
//
// A template's definition marks parameters with {{name}}. Instantiation
// substitutes values by where the marker stands:
//
//   - a whole JSON string "{{name}}" becomes the typed value (a number
//     stays a number);
//   - inside an expression (a string starting with "="), the marker
//     becomes a CEL literal: strings quoted and escaped, so a value can
//     never change the expression around it;
//   - inside any other string, the value's text.
//
// Modifiers derive values: {{time:hour}} and {{time:minute}} from a time
// (HH:MM), {{day:cron}} from a weekday (0–6), {{amount:kobo}} from a naira
// amount (×100, an integer). No value may start with "=": a parameter is
// data, never an expression.
//
// Personal data (an owner's phone number, an accountant's email) is not a
// parameter: templates read it from tenant variables (env.*) and list the
// variables to create, so no definition carries it.
package templates

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/israel-duff/taskiem/engine/wd"
)

//go:embed library/*.json tables/*.json
var files embed.FS

// Param is one parameter a person fills in.
type Param struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"` // string | text | integer | number | boolean | time | weekday | connection
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Required    bool     `json:"required"`
	Default     any      `json:"default,omitempty"`
	Example     any      `json:"example"`
	Enum        []string `json:"enum,omitempty"`
	Pattern     string   `json:"pattern,omitempty"`
	Minimum     *float64 `json:"minimum,omitempty"`
	Maximum     *float64 `json:"maximum,omitempty"`
	MaxLength   int      `json:"max_length,omitempty"`
	// Connector, for a connection parameter: the connector it names a
	// connection of. Capability, instead: the capabilities its rail must
	// declare (decision 0044), for a connection a capability step uses;
	// any rail that can do them is offered.
	Connector  string   `json:"connector,omitempty"`
	Capability []string `json:"capability,omitempty"`
	// Picker is how a person chooses the value instead of typing an id
	// (no-technical-steps N8): sheet, sheet_tab, table, column, role,
	// whatsapp_template, whatsapp_language, slack_channel, or choice: one
	// of a connector's pickers, named by Choices ("mailchimp:audiences").
	// From names the parameter it depends on: a tab's spreadsheet, a
	// column's table, a language's template, a channel's Slack connection,
	// a choice's connection.
	Picker  string `json:"picker,omitempty"`
	From    string `json:"from,omitempty"`
	Choices string `json:"choices,omitempty"`

	re *regexp.Regexp
}

// Need is a connection or variable a template expects the tenant to have.
type Need struct {
	Name      string `json:"name"`
	Connector string `json:"connector,omitempty"`
	Why       string `json:"why"`
}

// Table is a data table a template works on. When the template is used,
// Taskiem makes the table for the business if it does not exist yet
// (docs/templates.md, "Tables a template makes"). Its name is a plain
// table name, or a marker naming a string parameter with the table picker
// ({{table}}), so the person may point the template at a table of their
// own instead.
type Table struct {
	// Known names a table shape in the registry (tables/*.json: customers,
	// staff), which gives the table its name, title, description and
	// columns where the template leaves them out, so templates, chat and
	// the AI builder read one definition (decision 0060, known tables).
	// It is resolved when the template is read and not kept, so a
	// template that names a known table pins exactly what it would have
	// written out.
	Known string `json:"known,omitempty"`
	// Front marks a known table a storefront's front makes (products,
	// menu: docs/spec/fronts.md §6). It is filled where the front is, so
	// chat does not offer it as a new table.
	Front bool `json:"front,omitempty"`
	// Assistant marks a known table the customer assistant's templates
	// make (conversations, assistant_allowed: decision 0078 V8), so chat
	// does not offer it as a new table either.
	Assistant   bool     `json:"assistant,omitempty"`
	Name        string   `json:"name"`
	Title       string   `json:"title,omitempty"`
	Description string   `json:"description,omitempty"`
	Columns     []Column `json:"columns"`
	// KeepDays and KeepWithConversations say how long the table keeps its
	// rows (data tables' row expiry, decision 0078 V5); neither keeps them
	// until deleted.
	KeepDays              *int `json:"keep_days,omitempty"`
	KeepWithConversations bool `json:"keep_with_conversations,omitempty"`
}

// Column is a column of a template's table, as the Tables page takes one.
type Column struct {
	Name     string `json:"name"`
	Title    string `json:"title,omitempty"`
	Type     string `json:"type"`
	Required bool   `json:"required,omitempty"`
	// Personal marks a column as personal data; left out, phone and email
	// columns are personal and the rest are not.
	Personal *bool `json:"personal,omitempty"`
}

// ColumnTypes are the data tables' column types (engine/datatables.Types;
// the API's test keeps them the same).
var ColumnTypes = []string{"text", "integer", "number", "boolean", "date", "datetime", "phone", "email", "json"}

var tableName = regexp.MustCompile(`^[a-z][a-z0-9_]{0,62}$`)

// reservedColumns are the columns every table already has.
var reservedColumns = map[string]bool{"id": true, "created_at": true, "updated_at": true}

// Template is one library entry.
type Template struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Summary     string   `json:"summary"`     // one line
	Description string   `json:"description"` // a paragraph, plain language
	Category    string   `json:"category"`
	Tags        []string `json:"tags"`
	// Keywords help retrieval match a goal's wording.
	Keywords   []string `json:"keywords,omitempty"`
	Connectors []string `json:"connectors"`
	// Variables are tenant variables the workflow reads (personal data
	// such as an owner's phone number lives there, not in parameters).
	Variables []Need  `json:"variables,omitempty"`
	Params    []Param `json:"params"`
	// Tables are the data tables the workflow reads and writes, made for
	// the business when the template is used if they do not exist.
	Tables     []Table         `json:"tables,omitempty"`
	Definition json.RawMessage `json:"definition"`
	// SupersededBy names the template that replaces this one: it is no
	// longer offered, but workflows made from it keep working and are
	// offered the upgrade.
	SupersededBy string `json:"superseded_by,omitempty"`
	// ReplacedWhere names the templates that replace this one for a
	// business where their condition holds (stock K5: the sheet-based
	// stock and sales templates, for a business keeping stock in a table
	// or recording sales by chat; decision 0060: every sheet template, for
	// a business with no Google Sheets connection). It is not offered to
	// that business; everyone else is offered it as before. One
	// replacement is written as an object, several as a list.
	ReplacedWhere Replacements `json:"replaced_where,omitempty"`
	// Product is the product the template works around (payrolla:
	// decision 0044). Retrieval offers the template only for a goal that
	// names the product, and then above the rest, so "salaries calculated
	// in Payrolla" meets Payrolla's templates, never one that pays the
	// staff itself.
	Product string `json:"product,omitempty"`
	// Requires are words a goal must name one of for retrieval to offer
	// the template, and which then add requiredBonus: the invoice
	// templates need "invoice" (or "bill"), so loans overdue in a
	// database never meet chase-overdue-invoices, and "send an invoice"
	// meets send-invoice although invoices are named in several
	// templates' titles.
	Requires []string `json:"requires,omitempty"`
	// Callable marks a template another workflow may use as a step
	// (decision 0047), with its run inputs and Outputs as its interface.
	Callable bool     `json:"callable,omitempty"`
	Outputs  []Output `json:"outputs,omitempty"`
	// Companion is a second workflow installed with a recipe (made tools
	// §13): a schedule that tells people, with a button to the recipe's
	// tool (the daily report, watch and act). It is filled with the same
	// parameter values, and is never a tool itself.
	Companion *Companion `json:"companion,omitempty"`
}

// Companion is a workflow installed alongside a recipe's tool.
type Companion struct {
	Name       string          `json:"name"`
	Definition json.RawMessage `json:"definition"`
}

// CommandParam is the parameter a recipe takes its tool's command from
// (type command), nil for a template that makes no tool.
func (t *Template) CommandParam() *Param {
	for i := range t.Params {
		if t.Params[i].Type == "command" {
			return &t.Params[i]
		}
	}
	return nil
}

// IsRecipe reports whether the template makes a tool (made tools §13): a
// recipe, whose command is chosen when it is installed.
func (t *Template) IsRecipe() bool { return t.CommandParam() != nil }

// ToolCommand is how a tool's command is written: 2 to 24 lower-case
// letters, digits and dashes, starting with a letter (engine/wd).
var ToolCommand = regexp.MustCompile(`^[a-z][a-z0-9-]{1,23}$`)

// roleName is how a workflow's role is written (wd/v1 roles).
var roleName = regexp.MustCompile(`^[a-z][a-z0-9_]{1,47}$`)

// CapabilityPrefix marks a capability among a template's connectors:
// capability:pay_bank is any rail that can pay bank accounts.
const CapabilityPrefix = "capability:"

// Library is the set of templates.
type Library struct {
	list []*Template
	byID map[string]*Template

	idxOnce sync.Once
	idx     *index
}

var (
	defaultOnce sync.Once
	defaultLib  *Library
	defaultErr  error
)

// Default is the embedded library. It panics if the embedded files are
// broken, which the package's tests rule out.
func Default() *Library {
	defaultOnce.Do(func() {
		defaultLib, defaultErr = Load(files)
	})
	if defaultErr != nil {
		panic(defaultErr)
	}
	return defaultLib
}

// IDPattern is what a template id looks like; it is the pattern embed
// apps' allowed_templates accept.
var IDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)

var paramName = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

// pickers are the choosers a parameter may name, with whether it needs
// From.
var pickers = map[string]bool{"sheet": false, "sheet_tab": true, "table": false, "column": true, "role": false, "whatsapp_template": false, "whatsapp_language": true,
	"slack_channel": true, "choice": true}

// choicesRe is a choice picker's connector and picker ("mailchimp:audiences").
var choicesRe = regexp.MustCompile(`^[a-z][a-z0-9_]*:[a-z][a-z0-9_]*$`)

var paramTypes = map[string]bool{"command": true, "roles": true, "string": true, "text": true, "integer": true, "number": true, "boolean": true, "time": true, "weekday": true, "connection": true}

// Load reads every library/*.json file of fsys.
func Load(fsys fs.FS) (*Library, error) {
	names, err := fs.Glob(fsys, "library/*.json")
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	lib := &Library{byID: map[string]*Template{}}
	for _, n := range names {
		raw, err := fs.ReadFile(fsys, n)
		if err != nil {
			return nil, err
		}
		t, err := Parse(raw)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n, err)
		}
		if want := strings.TrimSuffix(path.Base(n), ".json"); t.ID != want {
			return nil, fmt.Errorf("%s: id %q must match the file name", n, t.ID)
		}
		if lib.byID[t.ID] != nil {
			return nil, fmt.Errorf("%s: duplicate id %q", n, t.ID)
		}
		lib.byID[t.ID] = t
		lib.list = append(lib.list, t)
	}
	for _, t := range lib.list {
		if s := t.SupersededBy; s != "" && (lib.byID[s] == nil || lib.byID[s].SupersededBy != "") {
			return nil, fmt.Errorf("%s: superseded_by %q is not a template that is offered", t.ID, s)
		}
		for _, r := range t.ReplacedWhere {
			if lib.byID[r.By] == nil || lib.byID[r.By].SupersededBy != "" || r.By == t.ID || !slices.Contains(ReplaceWhen, r.When) {
				return nil, fmt.Errorf("%s: replaced_where %+v names no template offered, or no condition known", t.ID, r)
			}
		}
		for _, req := range t.Requires {
			if len(Words(req)) == 0 {
				return nil, fmt.Errorf("%s: requires %q has no word retrieval compares", t.ID, req)
			}
		}
	}
	return lib, nil
}

// Parse reads one template, as a library file or a pinned copy holds it,
// and checks it.
func Parse(raw []byte) (*Template, error) {
	var t Template
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&t); err != nil {
		return nil, err
	}
	if err := t.resolveKnown(); err != nil {
		return nil, err
	}
	if err := t.check(); err != nil {
		return nil, err
	}
	return &t, nil
}

// Pinned is a template as a version pins it (its JSON, which Parse reads
// back, with its keys sorted) and that JSON's SHA-256, which tells a
// pinned copy from the library's however the copy was stored.
func (t *Template) Pinned() (raw, digest []byte, err error) {
	if raw, err = json.Marshal(t); err != nil {
		return nil, nil, err
	}
	var v any
	if err = json.Unmarshal(raw, &v); err != nil {
		return nil, nil, err
	}
	if raw, err = json.Marshal(v); err != nil {
		return nil, nil, err
	}
	sum := sha256.Sum256(raw)
	return raw, sum[:], nil
}

var marker = regexp.MustCompile(`\{\{\s*([a-z][a-z0-9_]*)(?::([a-z]+))?\s*\}\}`)

func (t *Template) check() error {
	if !IDPattern.MatchString(t.ID) {
		return fmt.Errorf("bad id %q", t.ID)
	}
	if t.Title == "" || t.Summary == "" || t.Description == "" || t.Category == "" || len(t.Definition) == 0 {
		return errors.New("title, summary, description, category and definition are required")
	}
	seen := map[string]bool{}
	for i := range t.Params {
		p := &t.Params[i]
		if !paramName.MatchString(p.Name) || seen[p.Name] {
			return fmt.Errorf("parameter %q: bad or duplicate name", p.Name)
		}
		seen[p.Name] = true
		if !paramTypes[p.Type] {
			return fmt.Errorf("parameter %q: unknown type %q", p.Name, p.Type)
		}
		if p.Title == "" || p.Description == "" {
			return fmt.Errorf("parameter %q: title and description are required", p.Name)
		}
		if p.Type == "connection" && (p.Connector == "") == (len(p.Capability) == 0) {
			return fmt.Errorf("parameter %q: a connection names a connector or the capabilities its rail needs, not both", p.Name)
		}
		if p.Type != "connection" && (p.Connector != "" || len(p.Capability) > 0) {
			return fmt.Errorf("parameter %q: only a connection names a connector or capabilities", p.Name)
		}
		if needsFrom, ok := pickers[p.Picker]; p.Picker != "" && (!ok || needsFrom != (p.From != "")) {
			return fmt.Errorf("parameter %q: picker %q (from %q) is not one Taskiem has", p.Name, p.Picker, p.From)
		}
		if (p.Picker == "choice") != (p.Choices != "") || p.Choices != "" && !choicesRe.MatchString(p.Choices) {
			return fmt.Errorf("parameter %q: a choice picker names its connector's picker in choices (mailchimp:audiences), and only it does", p.Name)
		}
		if p.Pattern != "" {
			re, err := regexp.Compile(p.Pattern)
			if err != nil {
				return fmt.Errorf("parameter %q: %w", p.Name, err)
			}
			p.re = re
		}
		if p.Example == nil {
			return fmt.Errorf("parameter %q: an example is required", p.Name)
		}
		if _, err := p.Coerce(p.Example); err != nil {
			return fmt.Errorf("parameter %q: example: %w", p.Name, err)
		}
		if p.Default != nil {
			if _, err := p.Coerce(p.Default); err != nil {
				return fmt.Errorf("parameter %q: default: %w", p.Name, err)
			}
		}
	}
	for _, p := range t.Params {
		if p.From != "" && !seen[p.From] {
			return fmt.Errorf("parameter %q: from %q is not a parameter", p.Name, p.From)
		}
	}
	used := map[string]bool{}
	marked := string(t.Definition)
	if t.Companion != nil {
		if t.Companion.Name == "" || len(t.Companion.Definition) == 0 {
			return errors.New("a companion has a name and a definition")
		}
		marked += string(t.Companion.Definition)
	}
	commands := 0
	for _, p := range t.Params {
		if p.Type == "command" {
			commands++
		}
	}
	if commands > 1 || t.Companion != nil && commands == 0 {
		return errors.New("a recipe has one command parameter, and only a recipe has a companion")
	}
	for _, m := range marker.FindAllStringSubmatch(marked, -1) {
		if !seen[m[1]] {
			return fmt.Errorf("the definition uses {{%s}}, which is not a parameter", m[1])
		}
		used[m[1]] = true
	}
	for _, tb := range t.Tables {
		if m := marker.FindStringSubmatch(tb.Name); m != nil && m[0] == tb.Name && seen[m[1]] {
			used[m[1]] = true // a table the person chooses
		}
	}
	for _, p := range t.Params {
		if !used[p.Name] {
			return fmt.Errorf("parameter %q is not used by the definition", p.Name)
		}
	}
	tables := map[string]bool{}
	for _, tb := range t.Tables {
		if m := marker.FindStringSubmatch(tb.Name); m != nil && m[0] == tb.Name {
			p, ok := t.Param(m[1])
			if !ok || p.Picker != "table" || m[2] != "" {
				return fmt.Errorf("table %q: the marker must name a parameter with the table picker", tb.Name)
			}
		} else if !tableName.MatchString(tb.Name) || strings.HasPrefix(tb.Name, "xb_") || strings.HasPrefix(tb.Name, "pg_") {
			return fmt.Errorf("table %q: the name must be lower-case letters, digits and underscores, starting with a letter", tb.Name)
		}
		if tables[tb.Name] {
			return fmt.Errorf("table %q is declared twice", tb.Name)
		}
		tables[tb.Name] = true
		if err := checkTable(tb); err != nil {
			return err
		}
	}
	return t.checkCallable()
}

// checkTable checks a table's columns.
func checkTable(tb Table) error {
	if len(tb.Columns) == 0 {
		return fmt.Errorf("table %q has no columns", tb.Name)
	}
	cols := map[string]bool{}
	for _, c := range tb.Columns {
		switch {
		case !tableName.MatchString(c.Name) || reservedColumns[c.Name]:
			return fmt.Errorf("table %q: the column name %q is not allowed", tb.Name, c.Name)
		case cols[c.Name]:
			return fmt.Errorf("table %q has the column %q twice", tb.Name, c.Name)
		case !slices.Contains(ColumnTypes, c.Type):
			return fmt.Errorf("table %q: the column %q has the unknown type %q", tb.Name, c.Name, c.Type)
		}
		cols[c.Name] = true
	}
	return nil
}

// TablesFor returns the template's tables with their names resolved from
// the parameter values (a {{table}} marker takes the chosen table's name),
// as Instantiate would see them: values that do not fit are ignored, since
// Instantiate refuses them first.
func (t *Template) TablesFor(values map[string]any) []Table {
	vals, _, err := t.Resolve(values)
	if err != nil {
		vals = map[string]any{}
	}
	out := make([]Table, 0, len(t.Tables))
	for _, tb := range t.Tables {
		if m := marker.FindStringSubmatch(tb.Name); m != nil && m[0] == tb.Name {
			name := ""
			if v, ok := vals[m[1]]; ok {
				name, _ = v.(string)
			} else if p, ok := t.Param(m[1]); ok {
				if v, err := p.Coerce(p.Example); err == nil {
					name, _ = v.(string)
				}
			}
			if !tableName.MatchString(name) {
				continue
			}
			tb.Name = name
		}
		out = append(out, tb)
	}
	return out
}

// List returns every template, in id order, superseded ones included
// (workflows made from them still load them).
func (l *Library) List() []*Template { return l.list }

// Offered returns the templates offered to people: every one not
// superseded, in id order.
func (l *Library) Offered() []*Template {
	var out []*Template
	for _, t := range l.list {
		if t.SupersededBy == "" {
			out = append(out, t)
		}
	}
	return out
}

// Get returns a template by id.
func (l *Library) Get(id string) (*Template, bool) {
	t, ok := l.byID[id]
	return t, ok
}

// Has reports whether id is a template.
func (l *Library) Has(id string) bool { _, ok := l.byID[id]; return ok }

// ParamError is a parameter value that does not fit.
type ParamError struct {
	Param   string `json:"param"`
	Message string `json:"message"`
}

func (e ParamError) Error() string { return e.Param + ": " + e.Message }

// ErrParams wraps the problems with a set of values.
type ErrParams []ParamError

func (e ErrParams) Error() string {
	msgs := make([]string, len(e))
	for i, p := range e {
		msgs[i] = p.Error()
	}
	return "template parameters: " + strings.Join(msgs, "; ")
}

var reTime = regexp.MustCompile(`^([01]?[0-9]|2[0-3]):([0-5][0-9])$`)

var weekdayNames = map[string]int{"sunday": 0, "sun": 0, "monday": 1, "mon": 1, "tuesday": 2, "tue": 2, "tues": 2, "wednesday": 3, "wed": 3,
	"thursday": 4, "thu": 4, "thur": 4, "thurs": 4, "friday": 5, "fri": 5, "saturday": 6, "sat": 6}

var connName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,62}$`)

// sheetLink finds a spreadsheet id in a Google Sheets link.
var sheetLink = regexp.MustCompile(`/spreadsheets/d/([A-Za-z0-9_-]{20,})`)

// plainTab is a tab name a range may use without quotes.
var plainTab = regexp.MustCompile(`^[A-Za-z0-9_]+$|^'.*'$`)

// Coerce checks a value against the parameter and returns it in its
// canonical form: numbers as float64 or int64, a weekday as its lower-case
// English name, a time as HH:MM. Text a person typed (WhatsApp, a form)
// is accepted for every type.
func (p *Param) Coerce(v any) (any, error) {
	if s, ok := v.(string); ok {
		v = strings.TrimSpace(s)
		if strings.HasPrefix(v.(string), "=") {
			return nil, errors.New("a value cannot start with '='")
		}
	}
	// A spreadsheet is given by its link as often as by its id
	// (no-technical-steps N8): the id is taken from the link.
	if s, ok := v.(string); ok && (p.Name == "spreadsheet_id" || strings.HasSuffix(p.Name, "_spreadsheet_id")) {
		if m := sheetLink.FindStringSubmatch(s); m != nil {
			v = m[1]
		}
	}
	// A tab is chosen by its name; the whole tab is the range.
	if s, ok := v.(string); ok && p.Picker == "sheet_tab" && s != "" && !strings.Contains(s, "!") && !plainTab.MatchString(s) {
		v = "'" + strings.ReplaceAll(s, "'", "''") + "'"
	}
	switch p.Type {
	case "roles":
		// Who may start a recipe's tool (its workflow's roles): role names,
		// as a list or typed with commas ("owner, manager").
		var names []string
		switch x := v.(type) {
		case string:
			names = strings.Split(x, ",")
		case []string:
			names = x
		case []any:
			for _, e := range x {
				s, ok := e.(string)
				if !ok {
					return nil, errors.New("must be role names")
				}
				names = append(names, s)
			}
		default:
			return nil, errors.New("must be role names")
		}
		out := []any{}
		seen := map[string]bool{}
		for _, n := range names {
			n = strings.ReplaceAll(strings.ToLower(strings.TrimSpace(n)), " ", "_")
			if n == "" || seen[n] {
				continue
			}
			if !roleName.MatchString(n) {
				return nil, fmt.Errorf("%q is not a role's name", n)
			}
			seen[n] = true
			out = append(out, n)
		}
		if len(out) == 0 || len(out) > 20 {
			return nil, errors.New("must name 1 to 20 roles")
		}
		return out, nil
	case "command":
		// The word after "/": typed as a person says it ("Add Sale",
		// "/add sale") and written as a command (add-sale).
		s, ok := v.(string)
		if !ok {
			return nil, errors.New("must be a word")
		}
		s = strings.Join(strings.Fields(strings.ToLower(strings.TrimPrefix(s, "/"))), "-")
		if !ToolCommand.MatchString(s) {
			return nil, errors.New("must be 2 to 24 letters, digits and dashes, starting with a letter")
		}
		return s, nil
	case "string", "text":
		s, ok := v.(string)
		if !ok {
			return nil, errors.New("must be text")
		}
		if s == "" {
			if d, ok := p.Default.(string); ok && d == "" {
				return "", nil // optional, and left blank on purpose
			}
			return nil, errors.New("must not be empty")
		}
		limit := p.MaxLength
		if limit == 0 {
			limit = 200
			if p.Type == "text" {
				limit = 900
			}
		}
		if len([]rune(s)) > limit {
			return nil, fmt.Errorf("must be at most %d characters", limit)
		}
		if p.Type == "string" && strings.ContainsAny(s, "\n\r") {
			return nil, errors.New("must be one line")
		}
		if strings.Contains(s, "{{") {
			return nil, errors.New("must not contain {{")
		}
		if len(p.Enum) > 0 {
			for _, e := range p.Enum {
				if strings.EqualFold(e, s) {
					return e, nil
				}
			}
			return nil, fmt.Errorf("must be one of %s", strings.Join(p.Enum, ", "))
		}
		if p.re != nil && !p.re.MatchString(s) {
			return nil, errors.New("is not in the expected format")
		}
		return s, nil
	case "connection":
		s, ok := v.(string)
		if ok && s == "" && len(p.Capability) > 0 {
			return "", nil // the only connection whose rail can do it
		}
		if !ok || !connName.MatchString(s) {
			return nil, errors.New("must be a connection name (letters, digits, '.', '_' or '-')")
		}
		return s, nil
	case "integer", "number":
		var f float64
		switch x := v.(type) {
		case float64:
			f = x
		case int:
			f = float64(x)
		case int64:
			f = float64(x)
		case json.Number:
			n, err := x.Float64()
			if err != nil {
				return nil, errors.New("must be a number")
			}
			f = n
		case string:
			clean := strings.NewReplacer(",", "", "₦", "", "NGN", "", "ngn", "", " ", "").Replace(x)
			n, err := strconv.ParseFloat(clean, 64)
			if err != nil {
				return nil, errors.New("must be a number")
			}
			f = n
		default:
			return nil, errors.New("must be a number")
		}
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return nil, errors.New("must be a number")
		}
		if p.Type == "integer" && f != math.Trunc(f) {
			return nil, errors.New("must be a whole number")
		}
		if p.Minimum != nil && f < *p.Minimum {
			return nil, fmt.Errorf("must be at least %s", strconv.FormatFloat(*p.Minimum, 'f', -1, 64))
		}
		if p.Maximum != nil && f > *p.Maximum {
			return nil, fmt.Errorf("must be at most %s", strconv.FormatFloat(*p.Maximum, 'f', -1, 64))
		}
		if math.Abs(f) > 1e15 {
			return nil, errors.New("is too large")
		}
		if p.Type == "integer" {
			return int64(f), nil
		}
		return f, nil
	case "boolean":
		switch x := v.(type) {
		case bool:
			return x, nil
		case string:
			switch strings.ToLower(x) {
			case "yes", "y", "true", "on", "1":
				return true, nil
			case "no", "n", "false", "off", "0":
				return false, nil
			}
		}
		return nil, errors.New("must be yes or no")
	case "time":
		s, ok := v.(string)
		if !ok {
			return nil, errors.New("must be a time like 09:30")
		}
		s = normalizeTime(s)
		m := reTime.FindStringSubmatch(s)
		if m == nil {
			return nil, errors.New("must be a time like 09:30 (24-hour clock)")
		}
		h, _ := strconv.Atoi(m[1])
		return fmt.Sprintf("%02d:%s", h, m[2]), nil
	case "weekday":
		s, ok := v.(string)
		if !ok {
			return nil, errors.New("must be a day of the week")
		}
		d, ok := weekdayNames[strings.ToLower(strings.TrimSuffix(s, "s"))]
		if !ok {
			d, ok = weekdayNames[strings.ToLower(s)]
		}
		if !ok {
			return nil, errors.New("must be a day of the week, like Friday")
		}
		for name, n := range weekdayNames {
			if n == d && len(name) > 4 && name != "tues" && name != "thurs" {
				return name, nil
			}
		}
	}
	return nil, fmt.Errorf("unknown type %q", p.Type)
}

// normalizeTime accepts "9am", "9:30 pm", "21.30" as well as "21:30".
func normalizeTime(s string) string {
	s = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), " ", ""))
	s = strings.ReplaceAll(s, ".", ":")
	pm := strings.HasSuffix(s, "pm")
	am := strings.HasSuffix(s, "am")
	if !pm && !am {
		return s
	}
	s = strings.TrimSuffix(strings.TrimSuffix(s, "pm"), "am")
	h, m, _ := strings.Cut(s, ":")
	if m == "" {
		m = "00"
	}
	n, err := strconv.Atoi(h)
	if err != nil || n < 1 || n > 12 {
		return s
	}
	if pm && n != 12 {
		n += 12
	}
	if am && n == 12 {
		n = 0
	}
	return fmt.Sprintf("%d:%s", n, m)
}

// Resolve checks values against the template's parameters, fills
// defaults, and returns the canonical values with the required
// parameters still missing. Unknown names are refused.
func (t *Template) Resolve(values map[string]any) (map[string]any, []string, error) {
	out := map[string]any{}
	var errs ErrParams
	known := map[string]bool{}
	for i := range t.Params {
		p := &t.Params[i]
		known[p.Name] = true
		v, ok := values[p.Name]
		if !ok || v == nil || v == "" {
			if p.Default != nil {
				d, _ := p.Coerce(p.Default)
				out[p.Name] = d
			}
			continue
		}
		c, err := p.Coerce(v)
		if err != nil {
			errs = append(errs, ParamError{Param: p.Name, Message: err.Error()})
			continue
		}
		out[p.Name] = c
	}
	names := make([]string, 0, len(values))
	for k := range values {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		if !known[k] {
			errs = append(errs, ParamError{Param: k, Message: "is not a parameter of this template"})
		}
	}
	var missing []string
	for _, p := range t.Params {
		if _, ok := out[p.Name]; !ok && p.Required {
			missing = append(missing, p.Name)
		}
	}
	if len(errs) > 0 {
		return out, missing, errs
	}
	return out, missing, nil
}

// Examples returns every parameter's example value.
func (t *Template) Examples() map[string]any {
	out := map[string]any{}
	for _, p := range t.Params {
		out[p.Name] = p.Example
	}
	return out
}

// Param returns a parameter by name.
func (t *Template) Param(name string) (*Param, bool) {
	for i := range t.Params {
		if t.Params[i].Name == name {
			return &t.Params[i], true
		}
	}
	return nil, false
}

// Instantiate fills the template with values (checked by Resolve) and
// returns the definition, loaded by wd.Load. Every required parameter
// must have a value; name, when not empty, replaces the definition's
// name.
func (t *Template) Instantiate(values map[string]any, name string) ([]byte, error) {
	return t.fill(t.Definition, values, name)
}

// InstantiateCompanion fills a recipe's companion with the same values
// as its tool (Instantiate); nil when the template has none.
func (t *Template) InstantiateCompanion(values map[string]any) ([]byte, error) {
	if t.Companion == nil {
		return nil, nil
	}
	return t.fill(t.Companion.Definition, values, t.Companion.Name)
}

func (t *Template) fill(def json.RawMessage, values map[string]any, name string) ([]byte, error) {
	vals, missing, err := t.Resolve(values)
	if err != nil {
		return nil, err
	}
	if len(missing) > 0 {
		errs := make(ErrParams, len(missing))
		for i, m := range missing {
			errs[i] = ParamError{Param: m, Message: "is required"}
		}
		return nil, errs
	}
	// Optional parameters with neither a value nor a default take their
	// example, so the definition stays complete.
	for _, p := range t.Params {
		if _, ok := vals[p.Name]; !ok {
			vals[p.Name], _ = p.Coerce(p.Example)
		}
	}
	doc, err := substitute(def, func(name, mod string, inExpr, whole bool) (any, error) {
		p, _ := t.Param(name)
		return render(p, vals[name], mod, inExpr, whole)
	})
	if err != nil {
		return nil, err
	}
	if name = strings.TrimSpace(name); name != "" {
		if len(name) > 200 || strings.ContainsAny(name, "\n\r") {
			return nil, ErrParams{{Param: "name", Message: "must be one line of at most 200 characters"}}
		}
		if doc, err = setTop(doc, "name", name); err != nil {
			return nil, err
		}
	}
	if _, err := wd.Load(doc); err != nil {
		return nil, fmt.Errorf("the template did not produce a valid workflow: %w", err)
	}
	return doc, nil
}

type renderFunc func(name, mod string, inExpr, whole bool) (any, error)

// jsonString matches a JSON string literal in valid JSON.
var jsonString = regexp.MustCompile(`"(?:[^"\\]|\\.)*"`)

// substitute replaces markers inside the JSON text's string literals,
// keeping the document's key order and layout (compacted).
func substitute(def json.RawMessage, fn renderFunc) ([]byte, error) {
	var ferr error
	out := jsonString.ReplaceAllFunc(def, func(lit []byte) []byte {
		if ferr != nil || !marker.Match(lit) {
			return lit
		}
		var s string
		if err := json.Unmarshal(lit, &s); err != nil {
			ferr = err
			return lit
		}
		var v any
		if m := marker.FindStringSubmatch(s); m != nil && m[0] == s {
			v, ferr = fn(m[1], m[2], false, true)
		} else {
			inExpr := strings.HasPrefix(s, "=")
			v = marker.ReplaceAllStringFunc(s, func(x string) string {
				m := marker.FindStringSubmatch(x)
				r, err := fn(m[1], m[2], inExpr, false)
				if err != nil {
					ferr = err
					return ""
				}
				return fmt.Sprint(r)
			})
		}
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(v); err != nil {
			ferr = err
		}
		return bytes.TrimRight(buf.Bytes(), "\n")
	})
	if ferr != nil {
		return nil, ferr
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, out); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// setTop replaces (or adds) a top-level key of a JSON object, keeping the
// order of the others.
func setTop(doc []byte, key string, value any) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(doc))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, errors.New("the definition is not an object")
	}
	val, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	buf.WriteByte('{')
	found := false
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		k, _ := tok.(string)
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, err
		}
		if buf.Len() > 1 {
			buf.WriteByte(',')
		}
		kb, _ := json.Marshal(k)
		buf.Write(kb)
		buf.WriteByte(':')
		if k == key {
			raw, found = val, true
		}
		buf.Write(raw)
	}
	if !found {
		if buf.Len() > 1 {
			buf.WriteByte(',')
		}
		kb, _ := json.Marshal(key)
		buf.Write(kb)
		buf.WriteByte(':')
		buf.Write(val)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// render turns a canonical value into what stands in the definition.
func render(p *Param, v any, mod string, inExpr, whole bool) (any, error) {
	switch mod {
	case "":
	case "hour", "minute":
		s, _ := v.(string)
		h, m, ok := strings.Cut(s, ":")
		if !ok {
			return nil, fmt.Errorf("{{%s:%s}} needs a time", p.Name, mod)
		}
		part := h
		if mod == "minute" {
			part = m
		}
		n, _ := strconv.Atoi(part)
		v = int64(n)
	case "cron":
		s, _ := v.(string)
		d, ok := weekdayNames[s]
		if !ok {
			return nil, fmt.Errorf("{{%s:cron}} needs a weekday", p.Name)
		}
		v = int64(d)
	case "kobo":
		f, ok := toFloat(v)
		if !ok {
			return nil, fmt.Errorf("{{%s:kobo}} needs a number", p.Name)
		}
		v = int64(math.Round(f * 100))
	default:
		return nil, fmt.Errorf("unknown modifier %q", mod)
	}
	if whole {
		return v, nil
	}
	if inExpr {
		return celLiteral(v), nil
	}
	switch x := v.(type) {
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64), nil
	}
	return fmt.Sprint(v), nil
}

func toFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int64:
		return float64(x), true
	}
	return 0, false
}

// celLiteral is v as a CEL literal.
func celLiteral(v any) string {
	switch x := v.(type) {
	case bool:
		return strconv.FormatBool(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		s := strconv.FormatFloat(x, 'f', -1, 64)
		if !strings.ContainsAny(s, ".e") {
			s += ".0"
		}
		return s
	case string:
		var b strings.Builder
		b.WriteByte('\'')
		for _, r := range x {
			switch {
			case r == '\'' || r == '\\':
				b.WriteByte('\\')
				b.WriteRune(r)
			case r == '\n':
				b.WriteString(`\n`)
			case r == '\r':
				b.WriteString(`\r`)
			case r == '\t':
				b.WriteString(`\t`)
			case !unicode.IsPrint(r) && r > 0xFFFF:
				fmt.Fprintf(&b, `\U%08x`, r)
			case !unicode.IsPrint(r):
				fmt.Fprintf(&b, `\u%04x`, r)
			default:
				b.WriteRune(r)
			}
		}
		b.WriteByte('\'')
		return b.String()
	}
	return "null"
}

// Known tables (decision 0060): table shapes Taskiem knows by name and
// purpose, defined once in tables/*.json and used by templates, chat and
// the AI builder. A known table is the business's own ordinary table, not
// a kept one.
var (
	knownOnce sync.Once
	knownByID map[string]Table
	knownList []Table
	knownErr  error
)

func loadKnown() {
	knownByID = map[string]Table{}
	names, err := fs.Glob(files, "tables/*.json")
	if err != nil {
		knownErr = err
		return
	}
	sort.Strings(names)
	for _, n := range names {
		raw, err := fs.ReadFile(files, n)
		if err != nil {
			knownErr = err
			return
		}
		var tb Table
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&tb); err != nil {
			knownErr = fmt.Errorf("%s: %w", n, err)
			return
		}
		if want := strings.TrimSuffix(path.Base(n), ".json"); tb.Name != want || tb.Known != "" || tb.Title == "" || tb.Description == "" {
			knownErr = fmt.Errorf("%s: a known table names itself as its file does, with a title and a description", n)
			return
		}
		if err := checkTable(tb); err != nil {
			knownErr = fmt.Errorf("%s: %w", n, err)
			return
		}
		knownByID[tb.Name] = tb
		knownList = append(knownList, tb)
	}
}

// KnownTable returns a known table's shape by name.
func KnownTable(name string) (Table, bool) {
	knownOnce.Do(loadKnown)
	t, ok := knownByID[name]
	return t, ok
}

// KnownTables returns every known table, in name order. It panics if the
// embedded files are broken, which the package's tests rule out.
func KnownTables() []Table {
	knownOnce.Do(loadKnown)
	if knownErr != nil {
		panic(knownErr)
	}
	return knownList
}

// resolveKnown fills each table that names a known one: its name, title,
// description and columns where the template leaves them out. The link is
// not kept, so a template pins what it would have written out.
func (t *Template) resolveKnown() error {
	knownOnce.Do(loadKnown)
	if knownErr != nil {
		return knownErr
	}
	for i := range t.Tables {
		tb := &t.Tables[i]
		if tb.Known == "" {
			continue
		}
		kt, ok := knownByID[tb.Known]
		if !ok {
			return fmt.Errorf("table %q: %q is not a known table", tb.Name, tb.Known)
		}
		if tb.Name == "" {
			tb.Name = kt.Name
		}
		if tb.Title == "" {
			tb.Title = kt.Title
		}
		if tb.Description == "" {
			tb.Description = kt.Description
		}
		if len(tb.Columns) == 0 {
			tb.Columns = append([]Column(nil), kt.Columns...)
		}
		if tb.KeepDays == nil && !tb.KeepWithConversations {
			tb.KeepDays, tb.KeepWithConversations = kt.KeepDays, kt.KeepWithConversations
		}
		tb.Known = ""
	}
	return nil
}

// Replacement is a template that replaces another for some businesses.
type Replacement struct {
	By   string `json:"by"`
	When string `json:"when"`
}

// Replacements are a template's replacements: an object in the file when
// there is one (as every template had before decision 0060), a list when
// there are several. Either is read; one is written back as an object, so
// a template pins the same JSON it always did.
type Replacements []Replacement

// UnmarshalJSON reads an object or a list.
func (r *Replacements) UnmarshalJSON(b []byte) error {
	if t := bytes.TrimSpace(b); len(t) > 0 && t[0] == '{' {
		var one Replacement
		dec := json.NewDecoder(bytes.NewReader(t))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&one); err != nil {
			return err
		}
		*r = Replacements{one}
		return nil
	}
	var list []Replacement
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&list); err != nil {
		return err
	}
	*r = list
	return nil
}

// MarshalJSON writes one replacement as an object, several as a list.
func (r Replacements) MarshalJSON() ([]byte, error) {
	if len(r) == 1 {
		return json.Marshal(r[0])
	}
	return json.Marshal([]Replacement(r))
}

// By is the template that replaces t where holds, or "".
func (r Replacements) By(holds map[string]bool) string {
	for _, x := range r {
		if holds[x.When] {
			return x.By
		}
	}
	return ""
}

// The conditions a Replacement holds on.
const (
	WhenKeepsStock   = "keeps_stock"   // the business keeps stock items
	WhenRecordsSales = "records_sales" // sales are recorded by chat or the web
	WhenNoSheets     = "no_sheets"     // no Google Sheets connection (decision 0060)
	// WhenNoSheetsStock is no_sheets where Taskiem's stock is on, for the
	// sheet templates whose twins are stock's (sales-day-total,
	// low-stock-alert), which do nothing without it.
	WhenNoSheetsStock = "no_sheets_stock"
	// WhenAssistantsOff: Taskiem lets no assistant answer the business's
	// customers (off, a beta it is not in, or stopped): the assistant's
	// templates (category assistant) are not offered (decision 0078 V8).
	WhenAssistantsOff = "assistants_off"
)

// CategoryAssistant is the customer assistant's templates' category.
const CategoryAssistant = "assistant"

// Closed reports whether a template is not offered where holds hold.
func (t *Template) Closed(holds map[string]bool) bool {
	return t.Category == CategoryAssistant && holds[WhenAssistantsOff]
}

// ReplaceWhen are the conditions known.
var ReplaceWhen = []string{WhenKeepsStock, WhenRecordsSales, WhenNoSheets, WhenNoSheetsStock}

// For is the templates offered to a business for which the conditions in
// holds: those replaced there are left out, and a twin is listed just
// before the template it replaces where both are offered (a business with
// Google Sheets connected sees the sheet template after its table twin).
func For(list []*Template, holds map[string]bool) []*Template {
	out := make([]*Template, 0, len(list))
	byID := map[string]*Template{}
	for _, t := range list {
		byID[t.ID] = t
	}
	// A twin of a template offered here waits for that template.
	waits := map[string]bool{}
	for _, t := range list {
		if t.ReplacedWhere.By(holds) == "" {
			for _, r := range t.ReplacedWhere {
				if tw := byID[r.By]; tw != nil && tw.ReplacedWhere.By(holds) == "" {
					waits[tw.ID] = true
					break
				}
			}
		}
	}
	placed := map[string]bool{}
	for _, t := range list {
		if t.ReplacedWhere.By(holds) != "" || placed[t.ID] || waits[t.ID] || t.Closed(holds) {
			continue
		}
		// The first twin offered here goes before the template it
		// replaces elsewhere, unless it was listed already.
		for _, r := range t.ReplacedWhere {
			if tw := byID[r.By]; tw != nil && !placed[tw.ID] && tw.ReplacedWhere.By(holds) == "" {
				out = append(out, tw)
				placed[tw.ID] = true
				break
			}
		}
		out = append(out, t)
		placed[t.ID] = true
	}
	return out
}
