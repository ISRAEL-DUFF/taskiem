package builder

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/israel-duff/taskiem/engine/capability"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/wd"
	"github.com/israel-duff/taskiem/templates"
)

// Context is what a tenant contributes to a prompt. The API fills it from
// the tenant's own tables, reading names and summaries only: connections
// by name and connector, variables by name, policies by name and summary.
// No field can hold a credential, a secret or a variable's value, so none
// can reach a prompt.
type Context struct {
	// Holds are the template replacement conditions that hold for the
	// business (templates.ReplaceWhen): retrieval offers a sheet
	// template's twin, never the sheet template, where no_sheets holds
	// (decision 0060). Never sent to the model.
	Holds       map[string]bool    `json:"-"`
	Connections []Connection       `json:"connections,omitempty"`
	Policies    []Policy           `json:"policies,omitempty"`
	Variables   []Variable         `json:"variables,omitempty"`
	Workflows   []ExistingWorkflow `json:"-"`
	// Tables are the tenant's data tables (decision 0033): names and
	// column types only, never rows.
	Tables []DataTable `json:"data_tables,omitempty"`
	// Roles are the roles the business's members hold, with how many hold
	// each (never who); Members is how many active members it has.
	Roles   []Role `json:"roles,omitempty"`
	Members int    `json:"members,omitempty"`
	// CallableWorkflows are the business's own workflows a template step
	// may use (decision 0048): their id, name, inputs, outputs and effect.
	CallableWorkflows []CallableWorkflow `json:"callable_workflows,omitempty"`
	// Startable are the business's published workflows a subflow step
	// may run as a child run (decision 0049): their id, name and inputs.
	Startable []StartableWorkflow `json:"startable_workflows,omitempty"`
	// AISteps says the business may use ai steps (decision 0050): the
	// deployment has a model, the plan includes AI, and the business has
	// not turned them off.
	AISteps bool `json:"ai_steps,omitempty"`
	// Schools says the business has the Schools area on (decision 0046):
	// its students, fees, clearance and the daily close are schools@1's.
	Schools bool `json:"schools,omitempty"`
	// Linked are the businesses linked to this one on Taskiem (business
	// links): their names and how it sees them (supplier, customer or
	// both), for link@1 and the link trigger.
	Linked []LinkedBusiness `json:"linked_businesses,omitempty"`
	// Saved are the business's saved things (saved objects S3): name and
	// kind only, never what they hold (build plan M6: not even a title,
	// which for a saved person is their name).
	Saved []SavedThing `json:"saved_things,omitempty"`
}

// SavedThing is one of the business's saved things, as the model is told
// it: what it is called and its kind, never a value.
type SavedThing struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	// A made-up kind's (kind custom): its name, and the fields a run
	// reads by key.
	KindName string   `json:"kind_name,omitempty"`
	Fields   []string `json:"fields,omitempty"`
}

// LinkedBusiness is a business linked to this one on Taskiem.
type LinkedBusiness struct {
	Name string `json:"name"`
	Role string `json:"role"`
}

// NamesLinked reports whether the goal names one of the linked
// businesses (a word of the goal starts one of their names' words).
func (c Context) NamesLinked(goal string) bool {
	split := func(s string) []string {
		return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	}
	words := split(goal)
	for _, l := range c.Linked {
		name := split(l.Name)
		if len(name) == 0 || len(name[0]) < 3 {
			continue
		}
		for _, w := range words {
			if w == name[0] || (len(w) >= 4 && strings.HasPrefix(name[0], w)) {
				return true
			}
		}
	}
	return false
}

// StartableWorkflow is one of the business's workflows a subflow step may
// run, as the prompt lists it.
type StartableWorkflow struct {
	ID     string          `json:"id"`
	Name   string          `json:"name"`
	Inputs json.RawMessage `json:"inputs,omitempty"`
}

// CallableWorkflow is one of the business's workflows another may use as
// a step, as the prompt lists it.
type CallableWorkflow struct {
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Inputs  json.RawMessage `json:"inputs"`
	Outputs []wd.Output     `json:"outputs"`
	Effect  string          `json:"effect"`
}

// Role is a membership role and how many active members hold it.
type Role struct {
	Name    string `json:"name"`
	Holders int    `json:"holders"`
}

// DataTable is a data table, reached with xenibase@1 actions on the
// connection named data_tables.
type DataTable struct {
	Name    string            `json:"name"`
	Title   string            `json:"title,omitempty"`
	Columns []DataTableColumn `json:"columns"`
	// Kept: Taskiem keeps the table (the money log); workflows read it
	// and never write it.
	Kept bool `json:"kept,omitempty"`
}

// DataTableColumn is a column's name and type.
type DataTableColumn struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Required bool   `json:"required,omitempty"`
}

// Connection is a tenant's connection, by name.
type Connection struct {
	Environment string `json:"environment"`
	Connector   string `json:"connector"` // connector id, e.g. paystack
	Name        string `json:"name"`
	Status      string `json:"status,omitempty"`
}

// Policy is an active approval policy. Document is the policy itself (who
// approves, from what data: no personal data), used by the dry run.
type Policy struct {
	Name     string          `json:"name"`
	Summary  string          `json:"summary"`
	Document json.RawMessage `json:"-"`
}

// Variable is a tenant variable (the `env` root), by name only.
type Variable struct {
	Environment string `json:"environment"`
	Name        string `json:"name"`
}

// ExistingWorkflow is one of the tenant's workflows, for similarity. Only
// its structure reaches a prompt (names, trigger type, step types and
// connector actions), never its inputs or expressions.
type ExistingWorkflow struct {
	Name       string
	Definition json.RawMessage
}

// manifestOnly hides connector handlers from the pipeline: the builder
// and the dry run see manifests (schemas, classes) and nothing they could
// execute, so no code path from engine/ai reaches a real provider.
type manifestOnly struct{ l connector.Lookup }

// ManifestOnly wraps l so the connectors it returns carry no handlers.
func ManifestOnly(l connector.Lookup) connector.Lookup {
	if m, ok := l.(manifestOnly); ok {
		return m
	}
	return manifestOnly{l}
}

func strip(c *connector.Connector) *connector.Connector {
	return &connector.Connector{Manifest: c.Manifest}
}

func (m manifestOnly) Get(ref string) (*connector.Connector, bool) {
	c, ok := m.l.Get(ref)
	if !ok {
		return nil, false
	}
	return strip(c), true
}

func (m manifestOnly) List() []*connector.Connector {
	list := m.l.List()
	out := make([]*connector.Connector, len(list))
	for i, c := range list {
		out[i] = strip(c)
	}
	return out
}

func (m manifestOnly) Pins() map[string]string { return m.l.Pins() }

// synonyms widen a goal's words to the vocabulary manifests use.
var synonyms = map[string][]string{
	"pay": {"payments", "transfer"}, "payment": {"payments", "transfer"}, "payout": {"payments", "transfer"},
	"payouts": {"payments", "transfer"}, "disburse": {"payments", "transfer"}, "disbursement": {"payments", "transfer"},
	"salary": {"payments", "transfer"}, "salaries": {"payments", "transfer"}, "refund": {"payments", "refund"},
	"transfer": {"payments"}, "send": {"send"}, "money": {"payments"}, "wallet": {"payments", "wallet"},
	"sms": {"messaging", "sms"}, "text": {"sms"}, "otp": {"messaging", "otp"}, "message": {"messaging"},
	"notify": {"messaging", "send"}, "alert": {"messaging", "send"}, "whatsapp": {"whatsapp", "messaging"},
	"kyc": {"identity", "verify"}, "bvn": {"identity", "bvn"}, "nin": {"identity", "nin"}, "verify": {"identity", "verify"},
	"identity": {"identity"}, "email": {"gmail", "email"}, "mail": {"gmail", "email"}, "sheet": {"googlesheets", "productivity"},
	"spreadsheet": {"googlesheets", "productivity"}, "database": {"database", "query"}, "sql": {"database", "query"},
	"file": {"storage"}, "upload": {"storage"}, "bucket": {"s3", "storage"}, "statement": {"open_banking"},
	"bank": {"open_banking", "payments"}, "airtime": {"airtime"}, "chat": {"slack", "telegram"},
	"books": {"accounting"}, "bookkeeping": {"accounting"}, "accounting": {"accounting"},
	// Invoices to customers are invoices@1's (rule 17) however they are
	// worded; "invoice" itself already names it.
	"billing": {"invoices"}, "owe": {"invoices"}, "owes": {"invoices"}, "owed": {"invoices"},
	// A school's fees, pupils, parents, terms, clearance and gate are the
	// schools record's (rule 22); "school" itself already names it.
	"fees": {"schools", "invoices"}, "pupil": {"schools"}, "pupils": {"schools"}, "students": {"schools"}, "student": {"schools"},
	"parents": {"schools"}, "guardians": {"schools"}, "bursar": {"schools"}, "term": {"schools"}, "clearance": {"schools"},
	"gate": {"schools"}, "resumption": {"schools"}, "proprietor": {"schools"}, "class": {"schools"}, "classes": {"schools"},
	// A shop's stock is the stock record's (rule 24); "stock" itself
	// already names it.
	"inventory": {"stock"}, "shelf": {"stock"}, "restock": {"stock"}, "reorder": {"stock"}, "stocktake": {"stock"}, "sold": {"stock"},
}

var stop = map[string]bool{"the": true, "and": true, "for": true, "with": true, "when": true, "then": true, "that": true,
	"this": true, "from": true, "into": true, "every": true, "each": true, "our": true, "their": true, "them": true,
	"workflow": true, "flow": true, "after": true, "before": true, "should": true, "want": true, "need": true}

// words splits text into lower-case keywords.
func words(s string) []string {
	f := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	var out []string
	for _, w := range f {
		if len(w) >= 3 && !stop[w] {
			out = append(out, w)
		}
	}
	return out
}

// Ranked is a connector and its retrieval score.
type Ranked struct {
	Ref   string
	Score int
}

// Rank scores every connector against the goal by keyword overlap (no
// vector database): a goal word naming the connector counts most, then its
// category, then its actions and triggers. Connectors the tenant has a
// connection for get a nudge. Ties keep ref order, so retrieval is
// deterministic.
func Rank(goal string, reg connector.Lookup, conns []Connection) []Ranked {
	terms := map[string]int{}
	for _, w := range words(goal) {
		terms[w] = max(terms[w], 2)
		for _, s := range synonyms[w] {
			terms[s] = max(terms[s], 1)
		}
	}
	have := map[string]bool{}
	for _, c := range conns {
		have[c.Connector] = true
	}
	var out []Ranked
	for _, c := range reg.List() {
		m := c.Manifest
		score := 0
		id := strings.ToLower(m.ID)
		name := strings.ToLower(m.Name)
		for t, wgt := range terms {
			switch {
			case t == id || t == name || (len(t) >= 4 && strings.Contains(id, t)):
				score += 10 * wgt
			case t == strings.ToLower(m.Category):
				score += 4 * wgt
			}
			for an, a := range m.Actions {
				if hit(t, an) || hit(t, a.Title) {
					score += 2 * wgt
				}
			}
			for tn := range m.Triggers {
				if hit(t, tn) {
					score += wgt
				}
			}
			if hit(t, m.Description) {
				score += wgt
			}
		}
		if score > 0 && have[m.ID] {
			score += 3
		}
		if score > 0 {
			out = append(out, Ranked{Ref: c.Ref(), Score: score})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Ref < out[j].Ref
	})
	return out
}

// namesApp reports whether the goal speaks of an app ("our app").
func namesApp(goal string) bool {
	for _, w := range words(goal) {
		if w == "app" {
			return true
		}
	}
	return false
}

func hit(term, text string) bool {
	for _, w := range words(text) {
		if w == term || (len(term) >= 4 && strings.HasPrefix(w, term)) {
			return true
		}
	}
	return false
}

// Catalogue lists every connector in one line each, ordered by ref with
// actions and triggers sorted, so the text is byte-identical between
// requests and caches as a prompt prefix.
func Catalogue(reg connector.Lookup) string {
	var b strings.Builder
	b.WriteString("# Connector catalogue\n\nEvery connector available to this tenant: `ref` (what a step's `connector` field pins), name, category, then its actions as `name(class)` and its triggers. Detailed schemas for the connectors relevant to a request come with the request.\n\n")
	for _, c := range reg.List() {
		m := c.Manifest
		fmt.Fprintf(&b, "- %s: %s [%s]. Actions: ", c.Ref(), m.Name, m.Category)
		names := make([]string, 0, len(m.Actions))
		for n := range m.Actions {
			names = append(names, n)
		}
		sort.Strings(names)
		for i, n := range names {
			if i > 0 {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "%s(%s)", n, m.Actions[n].Class)
		}
		if len(m.Triggers) > 0 {
			tn := make([]string, 0, len(m.Triggers))
			for n := range m.Triggers {
				tn = append(tn, n)
			}
			sort.Strings(tn)
			b.WriteString(". Triggers: " + strings.Join(tn, ", "))
		}
		b.WriteString(".")
		if m.ID == "app" {
			b.WriteString(" Only in a tool for customers that the business's app uses; in any other workflow these steps are refused.")
		}
		b.WriteString("\n")
	}
	b.WriteString(capabilities(reg))
	b.WriteString(callableTemplates(reg))
	return b.String()
}

// callableTemplates lists the library's callable templates (decision
// 0047), which a "template" step uses inside a workflow (rule 18): the
// parameters a step fills, its run inputs, its outputs and its effect.
func callableTemplates(reg connector.Lookup) string {
	var b strings.Builder
	b.WriteString("\n# Callable templates\n\nReady, tested workflows a \"template\" step uses inside a workflow (rule 18). `id` (title): params (fill as values); input (* required; expressions over this workflow); output fields, read as steps.<step id>.output.<field>; what it does.\n\n")
	for _, t := range templates.Default().Offered() {
		if !t.Callable {
			continue
		}
		doc, err := t.Instantiate(t.Examples(), "")
		if err != nil {
			continue
		}
		def, err := wd.Load(doc)
		if err != nil || def.RawInputs == nil {
			continue
		}
		var params []string
		for _, p := range t.StepParams() {
			n := p.Name + ":" + p.Type
			if p.Required && p.Default == nil {
				n += "*"
			}
			params = append(params, n)
		}
		var inputs []string
		for _, f := range capability.Fields(def.RawInputs.Schema) {
			if len(f.Path) == 1 {
				n := f.Name()
				if f.Required {
					n += "*"
				}
				inputs = append(inputs, n)
			}
		}
		var outs []string
		for _, o := range t.Outputs {
			outs = append(outs, o.Name+":"+o.Type)
		}
		fmt.Fprintf(&b, "- %s (%s): params %s; input %s; output %s; %s.\n", t.ID, t.Title, orNone(params), orNone(inputs), strings.Join(outs, ", "), templates.EffectOf(def, reg).Words())
	}
	return b.String()
}

func orNone(list []string) string {
	if len(list) == 0 {
		return "none"
	}
	return strings.Join(list, ", ")
}

// capabilities lists what rails can do in Taskiem's words (capability
// steps, decision 0044): each capability's input and output fields, and
// the rails that declare it.
func capabilities(reg connector.Lookup) string {
	var b strings.Builder
	b.WriteString("\n# Capabilities\n\nWhat a payments rail can do, the same on every rail: a \"capability\" step (rule 16) runs it on whichever rail its connection is. `name`: input fields (* required) -> output fields; the rails that can.\n\n")
	fields := func(raw json.RawMessage, req bool) string {
		var parts []string
		for _, f := range capability.Fields(raw) {
			if len(f.Path) != 1 {
				continue
			}
			n := f.Name()
			if req && f.Required {
				n += "*"
			}
			parts = append(parts, n)
		}
		return strings.Join(parts, ", ")
	}
	for _, n := range capability.Names() {
		spec, _ := capability.Get(n)
		var rails []string
		for _, c := range reg.List() {
			if _, ok := c.Manifest.Capabilities[n]; ok {
				rails = append(rails, c.Ref())
			}
		}
		if len(rails) == 0 {
			continue
		}
		sort.Strings(rails)
		fmt.Fprintf(&b, "- %s (%s): %s -> %s; %s.\n", n, spec.Title, fields(spec.Input, true), fields(spec.Output, false), strings.Join(rails, ", "))
	}
	b.WriteString("- await_settlement (" + capability.WaitTitle("await_settlement") + "): payout_id* and a step timeout -> status (settled, failed or unconfirmed), settled_at, reason; any rail above that pays.\n")
	b.WriteString("- await_reversal (" + capability.WaitTitle("await_reversal") + "): payout_id* and a step timeout -> status (reversed or none), reason.\n")
	b.WriteString("- await_payment (" + capability.WaitTitle("await_payment") + "): payment_id* (a collect_link's or collect_transfer's) and a step timeout -> status (paid, failed or unpaid), amount_kobo, paid_at; any rail above with collect_link or collect_transfer.\n")
	return b.String()
}

// detail is one connector's full description for a request.
func detail(c *connector.Connector) map[string]any {
	m := c.Manifest
	actions := map[string]any{}
	for n, a := range m.Actions {
		act := map[string]any{"title": a.Title, "class": a.Class, "input": a.Input, "output": a.Output}
		if a.Description != "" {
			act["description"] = a.Description
		}
		if a.Compensate != nil {
			act["compensate"] = *a.Compensate
		}
		if a.Reconcile != "" {
			act["reconcile"] = a.Reconcile
		}
		actions[n] = act
	}
	triggers := map[string]any{}
	for n, t := range m.Triggers {
		triggers[n] = map[string]any{"events": t.Events}
	}
	out := map[string]any{"ref": c.Ref(), "name": m.Name, "category": m.Category, "actions": actions}
	if m.Description != "" {
		out["description"] = m.Description
	}
	if len(triggers) > 0 {
		out["triggers"] = triggers
	}
	return out
}

// structure summarises a workflow for similarity: what it does, not what
// it handles. Inputs, expressions and constants are left out.
func structure(w ExistingWorkflow) (map[string]any, bool) {
	def, err := wd.Load(w.Definition)
	if err != nil {
		return nil, false
	}
	var steps []string
	var walk func(list []*wd.Step)
	walk = func(list []*wd.Step) {
		for _, st := range list {
			s := st.ID + ": " + st.Type
			if st.Type == "connector" {
				s += " " + st.Connector + "." + st.Action
			}
			if len(st.Needs) > 0 {
				s += " after " + strings.Join(st.Needs, ",")
			}
			steps = append(steps, s)
			for _, sub := range st.Children() {
				walk(sub)
			}
		}
	}
	walk(def.Steps)
	return map[string]any{"name": w.Name, "description": def.Description, "trigger": def.Trigger.Type, "steps": steps}, true
}

// similar picks up to n workflows sharing the most words with the goal.
func similar(goal string, list []ExistingWorkflow, n int) []map[string]any {
	terms := map[string]bool{}
	for _, w := range words(goal) {
		terms[w] = true
	}
	type scored struct {
		s     map[string]any
		score int
		name  string
	}
	var all []scored
	for _, w := range list {
		st, ok := structure(w)
		if !ok {
			continue
		}
		score := 0
		raw, _ := json.Marshal(st)
		for _, word := range words(string(raw)) {
			if terms[word] {
				score++
			}
		}
		if score > 0 {
			all = append(all, scored{st, score, w.Name})
		}
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].score != all[j].score {
			return all[i].score > all[j].score
		}
		return all[i].name < all[j].name
	})
	var out []map[string]any
	for i := 0; i < len(all) && i < n; i++ {
		out = append(out, all[i].s)
	}
	return out
}

// Detail is one connector's full description (actions with their schemas,
// classes, compensation and reconcile actions), as a prompt carries it.
func Detail(c *connector.Connector) map[string]any { return detail(c) }
