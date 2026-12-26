package wd

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/israel-duff/taskiem/engine/expr"
	"github.com/israel-duff/taskiem/engine/internal/schemacheck"
)

// Definition is a parsed, validated wd/v1 document.
type Definition struct {
	Schema      string   `json:"schema"`
	ID          string   `json:"id"`
	Version     int      `json:"version"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Trigger     Trigger  `json:"trigger"`
	Steps       []*Step  `json:"steps"`
	Settings    Settings `json:"settings"`
	RawInputs   *struct {
		Schema json.RawMessage `json:"schema"`
	} `json:"inputs,omitempty"`
	RawTypes map[string]json.RawMessage `json:"types,omitempty"`
	// Outputs make the workflow callable (decision 0048): what a template
	// step using it gets back, each an expression over its top-level
	// steps.
	Outputs []Output `json:"outputs,omitempty"`
	// Roles are who may start the workflow by hand (decision 0073):
	// members holding one of them, beside run.start; owners always may.
	// Empty: everyone with run.start.
	Roles []string `json:"roles,omitempty"`
	// Tool declares the workflow a tool in the chat (decision 0073): its
	// name, command and answer. Not part of what a run does.
	Tool *Tool `json:"tool,omitempty"`

	byID   map[string]*Step
	parent map[string]*Step // nested step id -> enclosing control (or on_error owner) step

	inputsOnce sync.Once
	inputs     *schemacheck.Schema
}

type Trigger struct {
	Type   string          `json:"type"`
	Config map[string]any  `json:"-"`
	RawCfg json.RawMessage `json:"config,omitempty"`
}

type Settings struct {
	Timeout        string `json:"timeout,omitempty"`
	ConcurrencyKey string `json:"concurrency_key,omitempty"`
	MaxConcurrency int    `json:"max_concurrency,omitempty"`
	Retention      string `json:"retention,omitempty"`
}

type Retry struct {
	Max         int    `json:"max"`
	Backoff     string `json:"backoff,omitempty"`
	Initial     string `json:"initial,omitempty"`
	MaxDelay    string `json:"max_delay,omitempty"`
	MaxDuration string `json:"max_duration,omitempty"`
}

type SubFlow struct {
	Steps []*Step `json:"steps"`
}

type Effect struct {
	IdempotencySeed string `json:"idempotency_seed,omitempty"`
	// ResendIfLost sends the step once more when its answer was lost,
	// for an action whose manifest allows it (a chat reply), instead of
	// parking it for a person (decision 0078 D11). A rare duplicate
	// message is the price; a second loss parks as before.
	ResendIfLost bool `json:"resend_if_lost,omitempty"`
}

// Expanded is the rail's mapping a capability step was expanded with
// (connector/v1 rule 16): Input maps the capability's input to the
// action's (roots input, steps), Output the action's output back to the
// capability's (roots input, output, steps). Steps names a composite's
// earlier steps by their expanded ids.
type Expanded struct {
	Uses   string            `json:"uses"`
	Input  map[string]any    `json:"-"`
	Output map[string]any    `json:"-"`
	Steps  map[string]string `json:"steps,omitempty"`
	RawIn  json.RawMessage   `json:"input"`
	RawOut json.RawMessage   `json:"output"`
}

type Compensate struct {
	Action string          `json:"action"`
	Input  map[string]any  `json:"-"`
	RawIn  json.RawMessage `json:"input,omitempty"`
}

// Step is one node. Type-specific settings are parsed into the matching field.
type Step struct {
	ID          string          `json:"id"`
	Type        string          `json:"type"`
	Name        string          `json:"name,omitempty"`
	Description string          `json:"description,omitempty"`
	Needs       []string        `json:"needs,omitempty"`
	When        string          `json:"when,omitempty"`
	Retry       *Retry          `json:"retry,omitempty"`
	Timeout     string          `json:"timeout,omitempty"`
	OnError     *SubFlow        `json:"on_error,omitempty"`
	Connector   string          `json:"connector,omitempty"`
	Action      string          `json:"action,omitempty"`
	Connection  string          `json:"connection,omitempty"`
	Effect      *Effect         `json:"effect,omitempty"`
	Compensate  *Compensate     `json:"compensate,omitempty"`
	RawInput    json.RawMessage `json:"input,omitempty"`
	RawConfig   json.RawMessage `json:"config,omitempty"`
	// Uses is a capability step's capability (pay_bank, await_settlement).
	Uses string `json:"uses,omitempty"`
	// Capability marks a connector step expanded from a capability step:
	// Input is then the capability's input, and Capability the rail's
	// mapping between it and the action (engine/expansion).
	Capability *Expanded `json:"capability,omitempty"`
	// Template and Params are a template step's callable template and its
	// parameters (decision 0047); its RawInput is the template's run
	// inputs.
	Template string         `json:"template,omitempty"`
	Params   map[string]any `json:"params,omitempty"`
	// Workflow is a template step's callable workflow of the business,
	// instead of a library template (decision 0048).
	Workflow string `json:"workflow,omitempty"`
	// Origin marks a step expanded from a template step (engine/expansion).
	Origin *Origin `json:"origin,omitempty"`

	Input     map[string]any   `json:"-"`
	HTTP      *HTTPConfig      `json:"-"`
	Code      *CodeConfig      `json:"-"`
	Container *ContainerConfig `json:"-"`
	Branch    *BranchConfig    `json:"-"`
	Parallel  *ParallelConfig  `json:"-"`
	Foreach   *ForeachConfig   `json:"-"`
	Wait      *WaitConfig      `json:"-"`
	Signal    *SignalConfig    `json:"-"`
	Approval  *ApprovalConfig  `json:"-"`
	Form      *FormConfig      `json:"-"`
	Transform *TransformConfig `json:"-"`
	Callback  *CallbackConfig  `json:"-"`
	Respond   *RespondConfig   `json:"-"`
	Subflow   *SubflowConfig   `json:"-"`
	AI        *AIConfig        `json:"-"`
}

// CallbackConfig is a callback step's wait: how long another system has
// to call the run back at the step's address (run.callbacks.<id>), and
// what happens when it does not.
type CallbackConfig struct {
	Timeout   string `json:"timeout,omitempty"`
	OnTimeout string `json:"on_timeout,omitempty"` // fail (default) | continue
}

// AIConfig is an ai step's question (decision 0050): the prompt (text or
// an expression), the answer's schema, an optional model, and the input
// fields whose personal data may reach the model as it is.
type AIConfig struct {
	Prompt       string          `json:"prompt"`
	OutputSchema json.RawMessage `json:"output_schema"`
	Model        string          `json:"model,omitempty"`
	PersonalData []string        `json:"personal_data,omitempty"`
	// System is the business's standing instruction for the step (who
	// it is, how it speaks), text or an expression; it goes after
	// Taskiem's own rules, which it cannot change (decision 0078 V4).
	System string `json:"system,omitempty"`
	// History is the conversation so far, a list of {role, text} turns
	// (role user or assistant), or an expression giving one; the last
	// AIMaxHistory turns are sent before the question.
	History json.RawMessage `json:"history,omitempty"`
	// MaxTokens bounds the answer (16 to 8192; the deployment's bound
	// when unset), so a spoken reply stays short.
	MaxTokens int `json:"max_tokens,omitempty"`
	// Fallback is the output when the model cannot answer (the budget is
	// used up, AI steps are off, the model refuses, its answer never
	// matches, or the provider is down on the last attempt): an object
	// matching output_schema, or an expression giving one.
	Fallback json.RawMessage `json:"fallback,omitempty"`
}

// AIMaxHistory is how many turns of history an ai step sends at most:
// the most recent ones.
const AIMaxHistory = 50

// SubflowConfig is a subflow step's child run: which workflow of the
// business, which version (0: the one published when the step starts),
// and whether the step waits for the child to end (the default).
type SubflowConfig struct {
	Workflow string `json:"workflow"`
	Version  int    `json:"version,omitempty"`
	Wait     *bool  `json:"wait,omitempty"`
}

// Waits reports whether the step waits for the child run to end.
func (c *SubflowConfig) Waits() bool { return c == nil || c.Wait == nil || *c.Wait }

// RespondConfig is a respond step's answer to the webhook call that
// started the run: a status, headers and a body, values or expressions.
type RespondConfig struct {
	Status  int            `json:"status,omitempty"`
	Headers map[string]any `json:"headers,omitempty"`
	Body    any            `json:"body"`
}

type HTTPConfig struct {
	Method            string         `json:"method"`
	URL               string         `json:"url"`
	Headers           map[string]any `json:"headers,omitempty"`
	Query             map[string]any `json:"query,omitempty"`
	Body              any            `json:"body,omitempty"`
	Class             string         `json:"class,omitempty"`
	IdempotencyHeader string         `json:"idempotency_header,omitempty"`
}

type CodeConfig struct {
	Language string      `json:"language"`
	Source   string      `json:"source,omitempty"`
	Module   string      `json:"module,omitempty"`
	Secrets  []string    `json:"secrets,omitempty"`
	Limits   *CodeLimits `json:"limits,omitempty"`
}

type CodeLimits struct {
	MemoryMB int    `json:"memory_mb,omitempty"`
	CPU      string `json:"cpu,omitempty"`
}

// The platform's ceilings on a code step's own limits: a definition may ask
// for less, never more.
const (
	MaxCodeMemoryMB = 256
	MaxCodeCPU      = 60 * time.Second
)

type BranchPath struct {
	Name  string  `json:"name"`
	When  string  `json:"when"`
	Steps []*Step `json:"steps"`
}

type BranchConfig struct {
	Paths   []BranchPath `json:"paths"`
	Default *SubFlow     `json:"default,omitempty"`
}

type ParallelConfig struct {
	Branches []struct {
		Name  string  `json:"name"`
		Steps []*Step `json:"steps"`
	} `json:"branches"`
	Join           string `json:"join,omitempty"`
	MaxConcurrency int    `json:"max_concurrency,omitempty"`
}

type ForeachConfig struct {
	Items          string  `json:"items"`
	MaxConcurrency int     `json:"max_concurrency,omitempty"`
	MaxItems       int     `json:"max_items,omitempty"`
	Steps          []*Step `json:"steps"`
}

type WaitConfig struct {
	Duration string `json:"duration,omitempty"`
	Until    string `json:"until,omitempty"`
}

type SignalConfig struct {
	Event       string `json:"event"`
	Correlation string `json:"correlation"`
	Timeout     string `json:"timeout,omitempty"`
	// Pages: a page's button may send this signal to a run waiting here
	// (docs/spec/pages.md §7), as whoever pressed it, after a Yes.
	Pages bool `json:"pages,omitempty"`
}

type ApprovalConfig struct {
	Policy    string          `json:"policy,omitempty"`
	Role      string          `json:"role,omitempty"`
	Count     int             `json:"count,omitempty"`
	Timeout   string          `json:"timeout,omitempty"`
	OnTimeout string          `json:"on_timeout,omitempty"`
	Subject   map[string]any  `json:"-"`
	RawSubj   json.RawMessage `json:"subject,omitempty"`
}

// FormConfig is a form step (docs/spec/forms.md 6.7): a one-time link to
// a person found in the run's data, and a wait for their answers, which
// are the step's output.
type FormConfig struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	// To is who is asked: a phone or email expression, a role of members
	// or one member (whose request opens in the app), or a link's person.
	To FormTo `json:"to"`
	// Via are the channels, in order: sms, email.
	Via []string `json:"via,omitempty"`
	// Verify asks for a code sent to the same phone or email first.
	Verify bool `json:"verify,omitempty"`
	// Schema is the questions, as an inputs schema.
	Schema    map[string]any  `json:"-"`
	RawSchema json.RawMessage `json:"schema"`
	// Prefill sets fields from the run (expressions).
	Prefill map[string]any `json:"-"`
	Timeout string         `json:"timeout,omitempty"`
	// Remind are durations after the link is sent to send it again.
	Remind []string `json:"remind,omitempty"`
	// OnTimeout is fail (the default) or continue (the step completes with
	// timed_out true).
	OnTimeout string `json:"on_timeout,omitempty"`
}

// FormTo is a form step's recipient, a person (docs/spec/device-fields.md
// §2): exactly one of a phone or an email (expressions over the run, asked
// by a one-time link), a role of members, one member (an id, or an
// expression giving one), or the person working a business link. Starter
// is the string "starter" written as `to` (made tools M4), parsed so the
// validator can refuse it in plain words.
type FormTo struct {
	Phone   string `json:"phone,omitempty"`
	Email   string `json:"email,omitempty"`
	Role    string `json:"role,omitempty"`
	Member  string `json:"member,omitempty"`
	Link    string `json:"link,omitempty"`
	Starter bool   `json:"-"`
}

type formToFields FormTo

// UnmarshalJSON reads an object, or the string "starter".
func (t *FormTo) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		*t = FormTo{Starter: s == "starter"}
		return nil
	}
	return json.Unmarshal(b, (*formToFields)(t))
}

// MarshalJSON writes "starter", or the object.
func (t FormTo) MarshalJSON() ([]byte, error) {
	if t.Starter {
		return json.Marshal("starter")
	}
	return json.Marshal(formToFields(t))
}

// Kind is which of the recipient's shapes is set: phone, email, role,
// member, link or starter; "" for none and "several" for more than one.
func (t FormTo) Kind() string {
	kind := ""
	for _, kv := range [][2]string{{"phone", t.Phone}, {"email", t.Email}, {"role", t.Role}, {"member", t.Member}, {"link", t.Link}} {
		if kv[1] == "" {
			continue
		}
		if kind != "" {
			return "several"
		}
		kind = kv[0]
	}
	if t.Starter {
		if kind != "" {
			return "several"
		}
		return "starter"
	}
	return kind
}

type TransformConfig struct {
	Output any `json:"-"`
}

// Load validates a WD document and parses it.
func Load(doc []byte) (*Definition, error) {
	if probs := Validate(doc); len(probs) > 0 {
		msgs := make([]string, len(probs))
		for i, p := range probs {
			msgs[i] = p.String()
		}
		return nil, fmt.Errorf("wd: invalid definition:\n  %s", strings.Join(msgs, "\n  "))
	}
	return parse(doc)
}

func parse(doc []byte) (*Definition, error) {
	var d Definition
	if err := json.Unmarshal(doc, &d); err != nil {
		return nil, err
	}
	if len(d.Trigger.RawCfg) > 0 {
		v, err := expr.DecodeJSON(d.Trigger.RawCfg)
		if err != nil {
			return nil, err
		}
		d.Trigger.Config, _ = v.(map[string]any)
	}
	d.byID = map[string]*Step{}
	d.parent = map[string]*Step{}
	if err := d.index(d.Steps, nil); err != nil {
		return nil, err
	}
	return &d, nil
}

func (d *Definition) index(steps []*Step, parent *Step) error {
	for _, s := range steps {
		if err := s.parse(); err != nil {
			return fmt.Errorf("step %s: %w", s.ID, err)
		}
		d.byID[s.ID] = s
		d.parent[s.ID] = parent
		for _, sub := range s.Children() {
			if err := d.index(sub, s); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Step) parse() error {
	if len(s.RawInput) > 0 {
		v, err := expr.DecodeJSON(s.RawInput)
		if err != nil {
			return err
		}
		s.Input, _ = v.(map[string]any)
	}
	if c := s.Capability; c != nil {
		for _, f := range []struct {
			raw json.RawMessage
			dst *map[string]any
		}{{c.RawIn, &c.Input}, {c.RawOut, &c.Output}} {
			v, err := expr.DecodeJSON(f.raw)
			if err != nil {
				return err
			}
			*f.dst, _ = v.(map[string]any)
		}
	}
	if s.Compensate != nil && len(s.Compensate.RawIn) > 0 {
		v, err := expr.DecodeJSON(s.Compensate.RawIn)
		if err != nil {
			return err
		}
		s.Compensate.Input, _ = v.(map[string]any)
	}
	if len(s.RawConfig) == 0 {
		return nil
	}
	var target any
	switch s.Type {
	case "http":
		s.HTTP = &HTTPConfig{}
		target = s.HTTP
	case "code":
		s.Code = &CodeConfig{}
		target = s.Code
	case "container":
		s.Container = &ContainerConfig{}
		target = s.Container
	case "branch":
		s.Branch = &BranchConfig{}
		target = s.Branch
	case "parallel":
		s.Parallel = &ParallelConfig{}
		target = s.Parallel
	case "foreach":
		s.Foreach = &ForeachConfig{}
		target = s.Foreach
	case "wait":
		s.Wait = &WaitConfig{}
		target = s.Wait
	case "signal":
		s.Signal = &SignalConfig{}
		target = s.Signal
	case "approval":
		s.Approval = &ApprovalConfig{}
		target = s.Approval
	case "form":
		s.Form = &FormConfig{}
		target = s.Form
	case "transform":
		v, err := expr.DecodeJSON(s.RawConfig)
		if err != nil {
			return err
		}
		s.Transform = &TransformConfig{Output: v.(map[string]any)["output"]}
		return nil
	case "callback":
		s.Callback = &CallbackConfig{}
		target = s.Callback
	case "subflow":
		s.Subflow = &SubflowConfig{}
		target = s.Subflow
	case "ai":
		s.AI = &AIConfig{}
		target = s.AI
	case "respond":
		v, err := expr.DecodeJSON(s.RawConfig)
		if err != nil {
			return err
		}
		m := v.(map[string]any)
		s.Respond = &RespondConfig{Body: m["body"]}
		if st, ok := m["status"].(int64); ok {
			s.Respond.Status = int(st)
		}
		s.Respond.Headers, _ = m["headers"].(map[string]any)
		return nil
	default:
		return nil
	}
	if err := json.Unmarshal(s.RawConfig, target); err != nil {
		return err
	}
	// Re-decode value-bearing fields so integers stay int64.
	raw, err := expr.DecodeJSON(s.RawConfig)
	if err != nil {
		return err
	}
	m, _ := raw.(map[string]any)
	switch s.Type {
	case "http":
		s.HTTP.Headers, _ = m["headers"].(map[string]any)
		s.HTTP.Query, _ = m["query"].(map[string]any)
		s.HTTP.Body = m["body"]
	case "approval":
		s.Approval.Subject, _ = m["subject"].(map[string]any)
	case "form":
		s.Form.Schema, _ = m["schema"].(map[string]any)
		s.Form.Prefill, _ = m["prefill"].(map[string]any)
	}
	return nil
}

// Origin is where an expanded step came from: the template, the template
// step it replaced (its id in the expanded definition), and its own id
// inside the template. ID is empty for a step the expansion added.
type Origin struct {
	Template string `json:"template"`
	Step     string `json:"step"`
	ID       string `json:"id,omitempty"`
}

// Key is the name a step's output has in its scope's results (a foreach
// iteration, a branch's or parallel branch's steps, a handled step's
// on_error outputs): its id, or for a step expanded from a template its id
// inside the template, so the template's own expressions read it as they
// were written.
func (s *Step) Key() string {
	if s.Origin != nil && s.Origin.ID != "" {
		return s.Origin.ID
	}
	return s.ID
}

// Children returns the nested scopes of a step, in definition order.
func (s *Step) Children() [][]*Step {
	var out [][]*Step
	if s.OnError != nil {
		out = append(out, s.OnError.Steps)
	}
	switch {
	case s.Branch != nil:
		for _, p := range s.Branch.Paths {
			out = append(out, p.Steps)
		}
		if s.Branch.Default != nil {
			out = append(out, s.Branch.Default.Steps)
		}
	case s.Parallel != nil:
		for _, b := range s.Parallel.Branches {
			out = append(out, b.Steps)
		}
	case s.Foreach != nil:
		out = append(out, s.Foreach.Steps)
	}
	return out
}

// Walk calls fn for every step, in any scope, parents before children,
// in definition order.
func (d *Definition) Walk(fn func(*Step)) {
	var walk func([]*Step)
	walk = func(steps []*Step) {
		for _, s := range steps {
			fn(s)
			for _, sub := range s.Children() {
				walk(sub)
			}
		}
	}
	walk(d.Steps)
}

// Step returns the step with the given id, in any scope.
func (d *Definition) Step(id string) *Step { return d.byID[id] }

// Parent returns the control step enclosing id, or nil at top level.
func (d *Definition) Parent(id string) *Step { return d.parent[id] }

// IsWrite reports whether the step may have external side effects; for
// connector steps this needs the manifest, so it reports false here.
func (s *Step) Queue() string {
	switch s.Type {
	case "code":
		return "sandbox"
	case "container":
		return "container"
	case "ai":
		return "ai"
	}
	return "connector"
}

var durRe = regexp.MustCompile(`([0-9]+)(ms|s|m|h|d)`)

// ParseDuration parses a WD duration ("90s", "1h30m", "7d").
func ParseDuration(s string) (time.Duration, error) {
	if s == "" || !durFull.MatchString(s) {
		return 0, fmt.Errorf("invalid duration %q", s)
	}
	var total time.Duration
	for _, m := range durRe.FindAllStringSubmatch(s, -1) {
		n, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil {
			return 0, err
		}
		unit := map[string]time.Duration{"ms": time.Millisecond, "s": time.Second, "m": time.Minute, "h": time.Hour, "d": 24 * time.Hour}[m[2]]
		total += time.Duration(n) * unit
	}
	return total, nil
}

var durFull = regexp.MustCompile(`^([0-9]+(ms|s|m|h|d))+$`)

// InputsSchema returns the inputs schema and the named types it may
// reference, as JSON-compatible values (for PII paths and validation).
func (d *Definition) InputsSchema() (schema any, types map[string]any) {
	types = map[string]any{}
	for k, raw := range d.RawTypes {
		if v, err := expr.DecodeJSON(raw); err == nil {
			types[k] = v
		}
	}
	if d.RawInputs != nil && len(d.RawInputs.Schema) > 0 {
		schema, _ = expr.DecodeJSON(d.RawInputs.Schema)
	}
	return schema, types
}

// ValidateInputs checks a run's input (trigger.body) against the inputs
// schema, resolving "#/types/..." references. No schema accepts anything.
func (d *Definition) ValidateInputs(body []byte) []string {
	d.inputsOnce.Do(func() {
		if d.RawInputs == nil || len(d.RawInputs.Schema) == 0 {
			return
		}
		var root map[string]any
		if err := json.Unmarshal(d.RawInputs.Schema, &root); err != nil {
			return
		}
		if len(d.RawTypes) > 0 {
			root["types"] = d.RawTypes
		}
		if props, ok := root["properties"].(map[string]any); ok {
			for name, kind := range DeviceInputs(d) {
				// A scan input takes the code typed, or as the phone read
				// it; a location, a photo and a signature their answers.
				props[name] = deviceInputSchema(kind)
			}
		}
		raw, _ := json.Marshal(root)
		d.inputs = schemacheck.New("https://schemas.taskiem.dev/inputs/"+d.ID+".json", raw)
	})
	if d.inputs == nil {
		return nil
	}
	if msgs := d.inputs.Validate(body); len(msgs) > 0 {
		return msgs
	}
	return d.scanInputProblems(body)
}
