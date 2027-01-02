// Package bizapps is a business's app in people's own Taskiem chat
// (docs/spec/business-apps.md; docs/contracts/app-v1.md; decision 0101): a
// company's /name, its commands, and the line to the company's own system
// that answers them.
//
// Taskiem is the socket and the service is the company's: nothing here
// keeps, adds up or decides anything of a company's. The package has the
// app's document and its checks (doc.go), the word it answers to
// (handle.go), the request a company's system is sent and its signature
// (request.go), the call itself (client.go), what may come back and how it
// is cut to what Taskiem draws (answer.go), and what is tried before an app
// is published (check.go).
package bizapps

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/internal/schemacheck"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/phone"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Version is the document's version, its "app".
const Version = "app/v1"

// Limits of a document.
const (
	MaxDocument  = 64 << 10
	MaxCommands  = 24
	MaxSays      = 8
	MaxFields    = 10
	maxName      = 40
	maxAbout     = 120
	maxSays      = 80
	maxTitle     = 40
	maxChoices   = 40
	maxFieldLong = 500
)

// What an app may ask to see of a person (spec §12.2). There is no word
// for anything else: contacts, chats, a balance.
const (
	SeesName    = "name"
	SeesPhone   = "phone"
	SeesEmail   = "email"
	SeesAccount = "wallet_account"
)

// Sees are they, in the order they are shown.
var Sees = []string{SeesName, SeesPhone, SeesEmail, SeesAccount}

// SeesOfBusiness are those a business has for an app to see: its own name,
// phone number and wallet, never one of its people's.
var SeesOfBusiness = []string{SeesName, SeesPhone, SeesAccount}

// Who may add an app.
const (
	ForPeople     = "people"
	ForBusinesses = "businesses"
)

// Colours an app's mark may have, drawn by Taskiem in light and dark.
var Colours = []string{"green", "teal", "blue", "purple", "pink", "red", "orange", "brown", "grey"}

// OwnCommands are Taskiem's inside every app.
var OwnCommands = []string{"help", "remove", "report", "settings"}

// Document is an app as its company writes it: app/v1.
type Document struct {
	App    string   `json:"app"`
	Handle string   `json:"handle"`
	Name   string   `json:"name"`
	About  string   `json:"about"`
	Colour string   `json:"colour,omitempty"`
	Sees   []string `json:"sees,omitempty"`
	// For is who may add it: people, businesses, or both. None said is
	// people alone.
	For        []string    `json:"for,omitempty"`
	Connection *Connection `json:"connection,omitempty"`
	Home       *Home       `json:"home,omitempty"`
	Commands   []Command   `json:"commands"`
	On         On          `json:"on,omitzero"`
	Help       Help        `json:"help,omitzero"`
	// Pin: the company checks a PIN of its own (pin.go).
	Pin *Pin `json:"pin,omitempty"`
	// Accounts: people may have an account with the company already, and
	// bring it (turn.go, kind link).
	Accounts bool `json:"accounts,omitempty"`
	// Pays: it may ask people to pay, into the company's own Taskiem
	// wallet (pay.go).
	Pays bool `json:"pays,omitempty"`
	// Plans are the repeated payments it offers (repeat.go).
	Plans []Plan `json:"plans,omitempty"`
}

// Connection is the company's own system: one address that answers, and
// one to try things on.
type Connection struct {
	URL     string `json:"url"`
	TestURL string `json:"test_url,omitempty"`
}

// Home names the command that answers "/name" alone.
type Home struct {
	Command string `json:"command"`
}

// Command is one thing the app does.
type Command struct {
	Name  string   `json:"name"`
	Title string   `json:"title,omitempty"`
	About string   `json:"about"`
	Says  []string `json:"says,omitempty"`
	// Input is its form, a JSON Schema of plain fields.
	Input json.RawMessage `json:"input,omitempty"`
	// AnswersAtOnce: the company says it only reads, so it is answered
	// without a yes first. A workflow's is worked out from its steps.
	AnswersAtOnce bool `json:"answers_at_once,omitempty"`
	// Workflow is the id of one of the business's customers' tools that
	// answers it, in place of the company's own system.
	Workflow string `json:"workflow,omitempty"`
	// Plan is the repeated payment the command offers, in place of an
	// answer: Taskiem asks the person to agree to it.
	Plan string `json:"plan,omitempty"`
}

// Calls reports whether the company's own system answers the command.
func (c Command) Calls() bool { return c.Workflow == "" && c.Plan == "" }

// Label is the command in words.
func (c Command) Label() string {
	if c.Title != "" {
		return c.Title
	}
	w := strings.ReplaceAll(c.Name, "-", " ")
	return strings.ToUpper(w[:1]) + w[1:]
}

// On says what else the company's system wants to hear.
type On struct {
	Added   bool `json:"added,omitempty"`
	Removed bool `json:"removed,omitempty"`
}

// Help is how a person reaches the company itself.
type Help struct {
	Phone string `json:"phone,omitempty"`
	Email string `json:"email,omitempty"`
	Hours string `json:"hours,omitempty"`
}

// Problem is one thing wrong with a document: where, and a sentence.
type Problem struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

// ErrDocument wraps a document that cannot be read at all.
var ErrDocument = errors.New("bizapps: not an app document")

// Parse reads a document: its shape only (Problems says what is wrong with
// what it holds). A key it does not know is refused, so a mistyped one is
// not quietly nothing.
func Parse(raw []byte) (*Document, error) {
	if len(raw) > MaxDocument {
		return nil, fmt.Errorf("%w: it is over %d KB", ErrDocument, MaxDocument>>10)
	}
	d := &Document{}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(d); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrDocument, err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%w: there is more after it", ErrDocument)
	}
	return d, nil
}

// Command is the app's command by name.
func (d *Document) Command(name string) (Command, bool) {
	for _, c := range d.Commands {
		if c.Name == name {
			return c, true
		}
	}
	return Command{}, false
}

// IsFor reports whether people, or businesses, may add the app.
func (d *Document) IsFor(whom string) bool {
	if len(d.For) == 0 {
		return whom == ForPeople
	}
	return slices.Contains(d.For, whom)
}

// SeenOf is what the app asks to see of a person, or of a business.
func (d *Document) SeenOf(business bool) []string {
	if !business {
		return d.Sees
	}
	return slices.DeleteFunc(slices.Clone(d.Sees), func(x string) bool { return !slices.Contains(SeesOfBusiness, x) })
}

// HomeCommand is the command "/name" alone runs.
func (d *Document) HomeCommand() (Command, bool) {
	if d.Home == nil {
		return Command{}, false
	}
	return d.Command(d.Home.Command)
}

// CallsSystem reports whether a command is answered by the company's own
// system.
func (d *Document) CallsSystem() bool {
	return slices.ContainsFunc(d.Commands, Command.Calls)
}

// Host is the connection's web host, "" when there is none.
func (d *Document) Host() string {
	if d.Connection == nil {
		return ""
	}
	u, err := url.Parse(d.Connection.URL)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

var (
	commandRe = regexp.MustCompile(`^[a-z][a-z0-9-]{1,23}$`)
	fieldRe   = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)
	// secretWords are what no form of a company's may ask for (§9.7, 6):
	// its own PIN has its own screen, and the rest are nobody's to ask.
	secretWords = regexp.MustCompile(`(?i)(^|[^a-z0-9])(pin|pins|passcode|password|passwords|otp|one[ _-]?time[ _-]?(code|password|pin)|cvv2?|cvc|bvn|nin|card[ _-]?(number|no|details)|secret[ _-]?(code|word))($|[^a-z0-9])`)
	taskiemWord = regexp.MustCompile(`(?i)taskiem`)
	emailRe     = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
)

// AsksSecret reports whether words ask for a PIN, a one-time code, a
// password, a BVN, a NIN or a card's details.
func AsksSecret(words string) bool { return secretWords.MatchString(lang.Fold(words)) }

// Problems are what is wrong with a document, in the order a person meets
// it; none when it may be published, as far as the document alone says.
func (d *Document) Problems() []Problem {
	var out []Problem
	bad := func(path, format string, args ...any) {
		out = append(out, Problem{Path: path, Message: fmt.Sprintf(format, args...)})
	}
	line := func(path, what, s string, longest int, need bool) {
		switch {
		case strings.TrimSpace(s) == "":
			if need {
				bad(path, "Write %s.", what)
			}
		case utf8.RuneCountInString(s) > longest:
			bad(path, "Make %s shorter: %d letters at most.", what, longest)
		case s != cleanLine(s):
			bad(path, "Write %s as plain words on one line.", what)
		case taskiemWord.MatchString(s):
			bad(path, "Take the word Taskiem out of %s: your app is yours, not Taskiem's.", what)
		}
	}
	if d.App != Version {
		bad("/app", "The document must say %q.", Version)
	}
	if m := HandleProblem(d.Handle); m != "" {
		bad("/handle", "%s", m)
	}
	line("/name", "the app's name", d.Name, maxName, true)
	line("/about", "what the app does", d.About, maxAbout, true)
	if d.Colour != "" && !slices.Contains(Colours, d.Colour) {
		bad("/colour", "Choose one of the colours: %s.", strings.Join(Colours, ", "))
	}
	for i, s := range d.Sees {
		if !slices.Contains(Sees, s) || slices.Index(d.Sees, s) != i {
			bad(fmt.Sprintf("/sees/%d", i), "An app may ask to see a person's %s, each once, and nothing else.", strings.ReplaceAll(strings.Join(Sees, ", "), "_", " "))
		}
	}
	for i, s := range d.For {
		if s != ForPeople && s != ForBusinesses || slices.Index(d.For, s) != i {
			bad(fmt.Sprintf("/for/%d", i), "An app is for people, for businesses, or for both, each said once.")
		}
	}
	d.connectionProblems(bad)
	if len(d.Commands) == 0 {
		bad("/commands", "Add at least one command.")
	}
	if len(d.Commands) > MaxCommands {
		bad("/commands", "Keep to %d commands.", MaxCommands)
	}
	seen := map[string]bool{}
	for i, c := range d.Commands {
		at := fmt.Sprintf("/commands/%d", i)
		switch {
		case !commandRe.MatchString(c.Name):
			bad(at+"/name", "A command is 2 to 24 small letters, digits or dashes, starting with a letter.")
		case slices.Contains(OwnCommands, c.Name):
			bad(at+"/name", "/%s %s is Taskiem's in every app; choose another word.", d.Handle, c.Name)
		case seen[c.Name]:
			bad(at+"/name", "Two commands are called %s.", c.Name)
		}
		seen[c.Name] = true
		line(at+"/title", "the command's name", c.Title, maxTitle, false)
		line(at+"/about", "what "+cmp.Or(c.Name, "the command")+" does, in one line", c.About, maxAbout, true)
		if len(c.Says) > MaxSays {
			bad(at+"/says", "Keep to %d examples of what people say.", MaxSays)
		}
		for j, s := range c.Says {
			line(fmt.Sprintf("%s/says/%d", at, j), "the example", s, maxSays, true)
		}
		if c.Plan != "" {
			if _, ok := d.Plan(c.Plan); !ok {
				bad(at+"/plan", "Choose one of your repeated payments for %s.", cmp.Or(c.Name, "the command"))
			}
			if c.Workflow != "" || len(c.Input) > 0 || c.AnswersAtOnce {
				bad(at, "%s offers a repeated payment, which Taskiem asks the person to agree to: take workflow, input and answers_at_once out.", c.Name)
			}
			continue
		}
		if c.Workflow != "" {
			if _, err := uuid.Parse(c.Workflow); err != nil {
				bad(at+"/workflow", "Choose one of your workflows that is a tool for customers.")
			}
			if len(c.Input) > 0 || c.AnswersAtOnce {
				bad(at, "%s is answered by a workflow, which has its own form and says itself whether it only reads: take input and answers_at_once out.", c.Name)
			}
			continue
		}
		if _, err := c.Fields(); err != nil {
			bad(at+"/input", "%s", err.Error())
		}
	}
	if d.Home != nil {
		h, ok := d.HomeCommand()
		switch {
		case !ok:
			bad("/home/command", "The home card names %q, which is not one of the commands.", d.Home.Command)
		case h.Plan != "":
			bad("/home/command", "The home card cannot be a repeated payment. Choose a command that only reads.")
		case h.Calls() && !h.AnswersAtOnce:
			bad("/home/command", "The home card is drawn without asking, so %s must be a command that only reads (answers at once).", h.Name)
		case h.needs():
			bad("/home/command", "The home card is drawn without asking, so %s cannot need anything filled in.", h.Name)
		}
	}
	if d.Help.Phone == "" && d.Help.Email == "" {
		bad("/help", "Say how a person reaches you: a phone number or an email.")
	}
	if d.Help.Phone != "" {
		if _, err := phone.Normalise(d.Help.Phone); err != nil {
			bad("/help/phone", "Write the phone number in full, like +2348031234567.")
		}
	}
	if d.Help.Email != "" && !emailRe.MatchString(d.Help.Email) {
		bad("/help/email", "Write the email in full, like help@yourcompany.com.")
	}
	d.pinProblems(bad, line)
	d.planProblems(bad)
	if d.Accounts && !d.CallsSystem() {
		bad("/accounts", "Your own system finds the account someone has with you, and no command of yours goes to one.")
	}
	line("/help/hours", "your hours", d.Help.Hours, 80, false)
	return out
}

func (d *Document) pinProblems(bad func(path, format string, args ...any), line func(path, what, s string, longest int, need bool)) {
	p := d.Pin
	if p == nil {
		return
	}
	if d.Connection == nil {
		bad("/pin", "A PIN is opened and checked by your own system. Say where it answers, under Connection.")
	}
	line("/pin/why", "why you ask for a PIN", p.Why, maxAbout, true)
	if p.Digits < 4 || p.Digits > 8 {
		bad("/pin/digits", "A PIN has 4 to 8 digits.")
	}
	if _, err := p.Key.Public(); err != nil {
		bad("/pin/key", "Give the public half of a P-256 key, as a JWK with kty, crv, x and y.")
	}
	if f := p.Forgot; f != nil {
		c, ok := d.Command(f.Command)
		switch {
		case (f.Command == "") == (f.Link == ""):
			bad("/pin/forgot", "Choose one of your commands, or a page of yours, for someone who forgot their PIN.")
		case f.Command != "" && !ok:
			bad("/pin/forgot/command", "%q is not one of the commands.", f.Command)
		case f.Command != "" && c.needs():
			bad("/pin/forgot/command", "%s is opened with one press, so it cannot need anything filled in.", c.Name)
		case f.Link != "" && !strings.HasPrefix(f.Link, "https://"):
			bad("/pin/forgot/link", "Write the whole https:// address of the page.")
		}
	}
}

func (d *Document) connectionProblems(bad func(path, format string, args ...any)) {
	if d.Connection == nil {
		if d.CallsSystem() && len(d.Commands) > 0 {
			bad("/connection", "Say where your system answers, or choose a workflow for each command.")
		}
		return
	}
	for _, a := range []struct{ path, what, url string }{
		{"/connection/url", "Your system's address", d.Connection.URL},
		{"/connection/test_url", "The address to test on", d.Connection.TestURL},
	} {
		if a.url == "" && a.path == "/connection/test_url" {
			continue
		}
		u, err := url.Parse(a.url)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" || len(a.url) > 500 || !strings.Contains(u.Hostname(), ".") {
			bad(a.path, "%s must be a whole https:// web address, with no user name in it.", a.what)
		}
	}
}

// formID names a form's schema to the checker.
const formID = "https://schemas.taskiem.dev/app-input.json"

// needs reports whether the command's form has a field that must be filled.
func (c Command) needs() bool {
	fs, err := c.Fields()
	return err == nil && slices.ContainsFunc(fs, func(f whatsapp.Field) bool { return f.Required })
}

// Fields are the command's form, checked: plain fields a chat and a phone
// can both ask, and none that asks for a secret. Its error is a sentence
// for whoever makes the app.
func (c Command) Fields() ([]whatsapp.Field, error) {
	if len(bytes.TrimSpace(c.Input)) == 0 {
		return nil, nil
	}
	var schema struct {
		Type       string                                `json:"type"`
		Required   []string                              `json:"required"`
		Properties map[string]map[string]json.RawMessage `json:"properties"`
	}
	dec := json.NewDecoder(bytes.NewReader(c.Input))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&schema); err != nil {
		return nil, errors.New("The form must be an object with properties and required, and nothing else.") //nolint:revive,staticcheck // a sentence for a person
	}
	if len(schema.Properties) > MaxFields {
		return nil, fmt.Errorf("Keep to %d fields in a form.", MaxFields) //nolint:revive,staticcheck // a sentence for a person
	}
	for _, r := range schema.Required {
		if _, ok := schema.Properties[r]; !ok {
			return nil, fmt.Errorf("The form says %q must be filled, and has no such field.", r) //nolint:revive,staticcheck // a sentence for a person
		}
	}
	for name, p := range schema.Properties {
		if err := fieldProblem(name, p); err != nil {
			return nil, err
		}
		if err := liveProblem(name, p, schema.Properties); err != nil {
			return nil, err
		}
	}
	raw := c.schema()
	if err := schemacheck.New(formID, raw).Check(); err != nil {
		return nil, errors.New("The form is not one Taskiem can check. Look at the example in the guide.") //nolint:revive,staticcheck // a sentence for a person
	}
	fs, err := whatsapp.ToolFields(raw, nil)
	if err != nil {
		return nil, errors.New("The form has something a chat cannot ask: use words, numbers, dates, yes or no, and choices.") //nolint:revive,staticcheck // a sentence for a person
	}
	return fs, nil
}

// fieldKeys are what a field may say.
var fieldKeys = []string{"type", "title", "description", "enum", "format", "minimum", "maximum", "minLength", "maxLength", "x-field", "default", "choices", "choices_after", "x-form"}

// OurField is the field of a form that speaks in Taskiem's name; "" when
// none does.
func OurField(fields []whatsapp.Field) string {
	for _, f := range fields {
		if taskiemWord.MatchString(f.Title) || taskiemWord.MatchString(f.Description) {
			return cmp.Or(f.Title, f.Name)
		}
	}
	return ""
}

func errOurName(field string) error {
	return fmt.Errorf("%s: take the word Taskiem out of the form: your app is yours, not Taskiem's.", field) //nolint:revive,staticcheck // a sentence for a person
}

// FormWords are the words a command's form shows: what each field is called,
// what is said about it, its choices and what it starts with.
func (c Command) FormWords() []string {
	var form struct {
		Properties map[string]struct {
			Title       string `json:"title"`
			Description string `json:"description"`
			Enum        []any  `json:"enum"`
			Default     any    `json:"default"`
		} `json:"properties"`
	}
	if len(c.Input) == 0 || json.Unmarshal(c.Input, &form) != nil {
		return nil
	}
	var out []string
	for _, name := range slices.Sorted(maps.Keys(form.Properties)) {
		p := form.Properties[name]
		for _, v := range append([]any{p.Title, p.Description, p.Default}, p.Enum...) {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, s)
			}
		}
	}
	return out
}

func fieldProblem(name string, p map[string]json.RawMessage) error {
	if name == "customer" {
		return errors.New("A form cannot have a field called customer: Taskiem says who is asking, and nobody types it.") //nolint:revive,staticcheck // a sentence for a person
	}
	if !fieldRe.MatchString(name) {
		return fmt.Errorf("%q cannot be a field's name: use small letters, digits and underscores.", name) //nolint:revive,staticcheck // a sentence for a person
	}
	for k := range p {
		if !slices.Contains(fieldKeys, k) {
			return fmt.Errorf("%s: a field cannot say %q.", name, k) //nolint:revive,staticcheck // a sentence for a person
		}
	}
	word := func(k string) string {
		var s string
		_ = json.Unmarshal(p[k], &s)
		return s
	}
	if !slices.Contains([]string{"string", "number", "integer", "boolean"}, word("type")) {
		return fmt.Errorf("%s: a field is a string, a number, an integer or a boolean.", name) //nolint:revive,staticcheck // a sentence for a person
	}
	if t := word("title"); t == "" || utf8.RuneCountInString(t) > maxTitle || t != cleanLine(t) {
		return fmt.Errorf("%s: give the field a title of up to %d letters, as the person reads it.", name, maxTitle) //nolint:revive,staticcheck // a sentence for a person
	}
	if utf8.RuneCountInString(word("description")) > maxAbout {
		return fmt.Errorf("%s: make the description shorter: %d letters at most.", name, maxAbout) //nolint:revive,staticcheck // a sentence for a person
	}
	if AsksSecret(strings.ReplaceAll(name, "_", " ")) || AsksSecret(word("title")) || AsksSecret(word("description")) {
		return fmt.Errorf("%s: a form cannot ask for a PIN, a password, a one-time code, a BVN, a NIN or a card.", name) //nolint:revive,staticcheck // a sentence for a person
	}
	if taskiemWord.MatchString(word("title")) || taskiemWord.MatchString(word("description")) {
		return errOurName(name)
	}
	if raw, ok := p["x-form"]; ok {
		var x map[string]any
		if json.Unmarshal(raw, &x) != nil || len(x) != 1 || x["unit"] != "naira" {
			return fmt.Errorf(`%s: x-form says one thing here, that the number is money: {"unit": "naira"}.`, name) //nolint:revive,staticcheck // a sentence for a person
		}
		if t := word("type"); t != "number" && t != "integer" || p["enum"] != nil {
			return fmt.Errorf("%s: only a number the person types can be an amount of money.", name) //nolint:revive,staticcheck // a sentence for a person
		}
	}
	if e, ok := p["enum"]; ok {
		var xs []any
		if json.Unmarshal(e, &xs) != nil || len(xs) == 0 || len(xs) > maxChoices {
			return fmt.Errorf("%s: list 1 to %d choices.", name, maxChoices) //nolint:revive,staticcheck // a sentence for a person
		}
		for _, x := range xs {
			if s, ok := x.(string); ok && (s == "" || utf8.RuneCountInString(s) > maxTitle || s != cleanLine(s)) {
				return fmt.Errorf("%s: each choice is up to %d letters on one line.", name, maxTitle) //nolint:revive,staticcheck // a sentence for a person
			} else if ok && taskiemWord.MatchString(s) {
				return errOurName(name)
			}
		}
	}
	return nil
}

// schema is the form as a schema an answer is checked with: nothing beside
// its fields, and no string longer than a form should send.
func (c Command) schema() json.RawMessage { return c.schemaWith(false) }

// schemaWith keeps where choices come from too, for the screen that asks.
func (c Command) schemaWith(live bool) json.RawMessage {
	if len(bytes.TrimSpace(c.Input)) == 0 {
		return json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`)
	}
	var m map[string]any
	if json.Unmarshal(c.Input, &m) != nil || m == nil {
		return json.RawMessage(`false`)
	}
	m["type"], m["additionalProperties"] = "object", false
	props, _ := m["properties"].(map[string]any)
	for _, v := range props {
		if p, _ := v.(map[string]any); p != nil && p["type"] == "string" && p["maxLength"] == nil && p["enum"] == nil {
			p["maxLength"] = maxFieldLong
		}
		if p, _ := v.(map[string]any); p != nil && !live {
			delete(p, "choices")
			delete(p, "choices_after")
		}
	}
	out, _ := json.Marshal(m)
	return out
}

// Schema is the command's form as the apps draw it; nil when it has none.
func (c Command) Schema() map[string]any {
	if len(bytes.TrimSpace(c.Input)) == 0 {
		return nil
	}
	var m map[string]any
	_ = json.Unmarshal(c.schemaWith(true), &m)
	return m
}

// InputProblems say what is wrong with a filled form; none when it fits.
func (c Command) InputProblems(input map[string]any) []string {
	raw, err := json.Marshal(input)
	if err != nil {
		return []string{"the form could not be read"}
	}
	return append(schemacheck.New(formID, c.schema()).Validate(raw), FormatProblems(c.Schema(), input)...)
}

type field = whatsapp.Field
