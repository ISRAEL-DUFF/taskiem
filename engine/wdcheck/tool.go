package wdcheck

import (
	"cmp"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/expansion"
	"github.com/israel-duff/taskiem/engine/expr"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/wd"
	"github.com/israel-duff/taskiem/templates"
)

// Care is how much a tool asks before it runs (decision 0073, made tools
// §8), worked out from its steps, never declared by its author.
type Care struct {
	// Level: answers (every step that reaches outside only reads: it
	// answers at once, with an echo of what was read), yes (anything else:
	// the summary and yes, as run does) or step_up (a step moves money out
	// of the business: yes, then a passkey or the hand-off link).
	Level string `json:"level"`
	// Because names the steps that set it, by id: the first that writes,
	// and every one that moves money.
	Because []string `json:"because,omitempty"`
	// If, for a members' tool that asks yes only because of top-level
	// steps that run when a condition over what it was asked holds
	// (`"when": "=has(trigger.body.done)"`: a list whose row button marks
	// a row), are those conditions: a call for which none holds answers
	// at once, as Otherwise says (For). Nothing else relaxes care.
	If        []string `json:"if,omitempty"`
	Otherwise string   `json:"otherwise,omitempty"`
}

// triggerOnly reads a step's condition: only the trigger, never a step's
// output, a setting or a saved thing, so it is known before the run.
var triggerOnly = expr.MustNewWithRoots("trigger")

// For is the care a call with input meets: Otherwise when every
// condition of If is false for it, else Level. A condition that cannot be
// read counts as true, so a doubt asks.
func (c Care) For(input map[string]any) string {
	if len(c.If) == 0 || c.Otherwise == "" {
		return c.Level
	}
	act := map[string]any{"trigger": map[string]any{"body": input}}
	for _, cond := range c.If {
		holds, err := triggerOnly.EvalBool(cond, act)
		if err != nil || holds {
			return c.Level
		}
	}
	return c.Otherwise
}

const (
	CareAnswers = "answers"
	CareYes     = "yes"
	CareStepUp  = "step_up"
)

// ToolCare works out a definition's care, its template steps expanded with
// find (a template step is judged by the steps it becomes). A
// customers' tool never answers without yes (made tools §11). No
// approval policy names a workflow's start, so none is read at start.
func ToolCare(doc []byte, reg connector.Lookup, find expansion.Templates) (Care, error) {
	def, err := expandedDef(doc, find)
	if err != nil {
		return Care{}, err
	}
	return careOf(def, reg), nil
}

func careOf(def *wd.Definition, reg connector.Lookup) Care {
	c := Care{Level: CareAnswers}
	def.Walk(func(st *wd.Step) {
		switch stepCare(st, reg) {
		case CareStepUp:
			if c.Level != CareStepUp {
				c.Because = nil
			}
			c.Level = CareStepUp
			c.Because = append(c.Because, st.ID)
		case CareYes:
			if c.Level == CareAnswers {
				c.Level = CareYes
				c.Because = []string{st.ID}
			}
		}
	})
	if def.Tool != nil && def.Tool.Audience() != wd.ToolForMembers && c.Level == CareAnswers {
		c.Level = CareYes
	}
	if c.Level == CareYes && def.Tool != nil && def.Tool.Audience() == wd.ToolForMembers {
		c.If, c.Otherwise = guardedYes(def, reg)
	}
	return c
}

// guardedYes are the conditions of the steps that make a members' tool
// ask yes, when each such step is a top-level one whose `when` reads only
// the trigger: then a call for which none holds runs nothing that writes,
// and answers at once. Nil when any step asks yes unconditionally (or
// inside another step, whose own condition is not read here).
func guardedYes(def *wd.Definition, reg connector.Lookup) ([]string, string) {
	top := map[*wd.Step]bool{}
	for _, st := range def.Steps {
		top[st] = true
	}
	var conds []string
	ok := true
	def.Walk(func(st *wd.Step) {
		if !ok || stepCare(st, reg) == CareAnswers {
			return
		}
		if !top[st] || st.When == "" {
			ok = false
			return
		}
		refs, err := triggerOnly.References(st.When)
		if err != nil || len(refs.Roots) == 0 {
			ok = false
			return
		}
		conds = append(conds, st.When)
	})
	if !ok || len(conds) == 0 {
		return nil, ""
	}
	return conds, CareAnswers
}

// stepCare is one step's part in care. A step that reaches outside and
// only reads answers at once: a connector action of class read, an http
// GET or HEAD, a container marked read, an ai step. A step that writes,
// asks a person (a form, an approval), waits (for time, a signal or a
// call back), runs code (its host functions cannot be checked, so it
// counts as a write), or starts another workflow asks yes. One that moves
// money asks step-up. A step whose kind is not known counts as a write.
func stepCare(st *wd.Step, reg connector.Lookup) string {
	switch st.Type {
	case "branch", "parallel", "foreach", "transform", "ai":
		return CareAnswers
	case "connector", "capability", "http", "container", "subflow":
		if st.Type == "connector" && spendsMoney[st.Connector+"/"+st.Action] {
			return CareStepUp
		}
		if st.Type == "connector" && st.Connector == appConnector && st.Action == "call" && callReads(st) {
			return CareAnswers // it says it changes nothing
		}
		switch templates.StepEffect(st, reg) {
		case templates.EffectMovesMoney:
			return CareStepUp
		case templates.EffectWrite:
			return CareYes
		}
		return CareAnswers
	}
	// code, form, approval, wait, signal, callback, respond, and anything
	// not known.
	return CareYes
}

// spendsMoney are actions outside the payments connectors that spend the
// business's money all the same (airtime from its balance): a tool with one
// asks a passkey too.
var spendsMoney = map[string]bool{
	"africastalking@1/send_airtime": true,
}

// toolProblems are the tool rules that need the platform: a command or a
// phrase Taskiem's own commands use, in any language (made tools §12),
// a step that moves money in a tool for customers or linked businesses,
// and a longer answer, which is asked for again each time it is opened, of
// one that does more than read. def is the definition with its templates expanded.
func toolProblems(def *wd.Definition, reg connector.Lookup) []Problem {
	t := def.Tool
	if t == nil {
		return nil
	}
	var out []Problem
	if ReservedCommand(t.Command) {
		out = append(out, pr("/tool/command", fmt.Sprintf("%q is one of Taskiem's own commands; choose another word", t.Command)))
	}
	for i, s := range t.Says {
		if ReservedPhrase(s) {
			out = append(out, pr(fmt.Sprintf("/tool/says/%d", i), fmt.Sprintf("%q starts like one of Taskiem's own commands; choose other words", s)))
		}
	}
	if t.Audience() != wd.ToolForMembers {
		def.Walk(func(st *wd.Step) {
			if stepCare(st, reg) == CareStepUp {
				path := "/steps/" + st.ID
				if st.Origin != nil {
					top, _, _ := strings.Cut(st.Origin.Step, "__")
					path = "/steps/" + top
				}
				out = append(out, pr(path, "this step moves money, and only a member, with a passkey, may start a run that pays: a tool for customers cannot have it"))
			}
		})
	}
	if t.Answer != nil && t.Answer.Full != nil && !onlyReads(def, reg) {
		out = append(out, pr("/tool/answer/full", "Open runs the workflow again each time it is pressed, so it is only for a workflow that looks things up. This one changes something."))
	}
	return out
}

// extraReserved are English words Taskiem's chat reads in its own code,
// before or beside the reader's word lists (the money, stock, order and
// saving commands, tools and help): a tool may not take them either.
var extraReserved = []string{
	"tools", "tool", "help", "menu", "run", "yes", "no", "cancel", "stop", "status", "approvals", "approve", "reject",
	"pay", "paid", "transfer", "send", "invoice", "invoices", "bill", "bills", "balance", "receipt", "refund", "owes", "owe",
	"spent", "spend", "expense", "expenses", "cash", "sold", "sell", "sale", "sales", "received", "receive",
	"count", "stock", "take", "order", "orders", "customer", "customers", "product", "products", "price", "prices",
	"save", "saved", "smarto", "smartos", "remind", "reminder", "done", "can", "add", "invite", "link", "sign", "pin", "switch", "language",
	"tables", "find", "search", "publish", "build", "connect",
	// Building a workflow from words (the chat's build words).
	"create", "automate", "automatically", "every", "each", "whenever", "when", "daily", "weekly", "monthly", "once",
	"remind", "notify", "alert", "tell", "text", "sms", "whatsapp", "message", "email",
	// The built-in tools' own "/" words.
	"products", "sell", "handover", "services", "purchases", "students", "payment", "payments", "debtors", "clearance",
	"receipts", "money", "riders", "staff", "tasks", "schools", "fees", "attendance", "bookings", "clock", "briefing",
	// A route's own word: /v1/tools/buttons/{token} and its customers'
	// twin would take a tool called buttons.
	"buttons",
}

// ReservedCommand reports whether word starts one of Taskiem's own
// commands in any language (engine/lang's word lists, which the reader
// uses), so a tool may not take it.
func ReservedCommand(word string) bool {
	w := lang.Fold(word)
	if w == "" {
		return false
	}
	for _, x := range extraReserved {
		if w == x {
			return true
		}
	}
	return lang.CommandWord(w)
}

// ReservedPhrase reports whether a tool's phrase would be read as one of
// Taskiem's own commands, in any language.
func ReservedPhrase(phrase string) bool {
	f := strings.Fields(lang.Fold(phrase))
	if len(f) == 0 {
		return false
	}
	for _, x := range extraReserved {
		if f[0] == x {
			return true
		}
	}
	_, ok := lang.MatchIntent(phrase, lang.Tags())
	return ok
}

// expandedDef loads doc with its template steps expanded with find.
func expandedDef(doc []byte, find expansion.Templates) (*wd.Definition, error) {
	def, err := wd.Load(doc)
	if err != nil || !def.HasTemplates() {
		return def, err
	}
	expanded, _, err := expansion.ExpandTemplates(doc, find)
	if err != nil {
		return nil, err
	}
	return wd.Load(expanded)
}

// AppFit is what a customers' tool is as a command of the business's app
// (docs/spec/business-apps.md §8.3, §10.2): whether every step of it only
// reads, so it answers without a yes once the app was added, and the steps
// that look somebody up by what was typed. Its template steps are expanded
// with find.
func AppFit(doc []byte, reg connector.Lookup, find expansion.Templates) (reads bool, typed []TypedLookup, steps AppSteps, err error) {
	def, err := expandedDef(doc, find)
	if err != nil {
		return false, nil, steps, err
	}
	return onlyReads(def, reg), TypedLookups(def, reg), appSteps(def), nil
}

// onlyReads is whether no step changes anything, nor waits for a person.
func onlyReads(def *wd.Definition, reg connector.Lookup) bool {
	reads := true
	def.Walk(func(st *wd.Step) { reads = reads && stepCare(st, reg) == CareAnswers })
	return reads
}

// typedPerson are inputs that say who somebody is: a phone number, an
// email, an account or a name.
var typedPerson = regexp.MustCompile(`(?i)(phone|mobile|msisdn|whatsapp|email|account|customer|member|bvn|nin|\bname\b|full_?name|user)`)

// bodyRef finds what a step reads from what was typed: trigger.body.phone,
// trigger.body["phone"].
var bodyRef = regexp.MustCompile(`trigger\.body(?:\.([A-Za-z_][A-Za-z0-9_]*)|\[\s*\\?["']([^"'\\]+)\\?["']\s*\])`)

// TypedLookup is a step that looks somebody up by what was typed.
type TypedLookup struct {
	Step  string // its name, or its id
	Field string // the input
}

// TypedLookups are the steps that read or change something kept by a phone
// number, an email, an account or a name that was typed, and not by who is
// asking (trigger.customer): in an app anyone in the world can start them,
// so anyone could type someone else's (docs/spec/business-apps.md §10.2).
// Who is asking must be in what finds the row: writing it beside does not
// count. A reference (an order's number) is not one, and keeping what was
// typed in a new row finds nobody. def is the definition with its templates
// expanded. It reads what a step names itself, not what an earlier step
// worked out from it.
func TypedLookups(def *wd.Definition, reg connector.Lookup) []TypedLookup {
	personal := map[string]bool{}
	if schema, _ := def.InputsSchema(); schema != nil {
		m, _ := schema.(map[string]any)
		props, _ := m["properties"].(map[string]any)
		for name, v := range props {
			p, _ := v.(map[string]any)
			category, _ := p["x-pii"].(string)
			personal[name] = category != "" && category != "other" && category != "address"
		}
	}
	var out []TypedLookup
	def.Walk(func(st *wd.Step) {
		switch st.Type {
		case "connector", "capability", "http", "container", "subflow":
		default:
			return
		}
		if st.Connector == appConnector {
			// The app's own steps always say who is asking.
			return
		}
		by, theirs := findsBy(st, stepCare(st, reg) == CareAnswers)
		if theirs {
			return
		}
		for _, m := range bodyRef.FindAllStringSubmatch(by, -1) {
			f := cmp.Or(m[1], m[2])
			if personal[f] || typedPerson.MatchString(f) {
				out = append(out, TypedLookup{Step: cmp.Or(st.Name, st.ID), Field: f})
				return
			}
		}
	})
	return out
}

const whoAsks = "trigger.customer"

// changesRows is SQL that finds rows to change; an insert finds none.
var changesRows = regexp.MustCompile(`(?i)\b(update|delete|merge)\b`)

// findKeys are the parts of an input that choose what a step works on.
var findKeys = []string{"filters", "filter", "key", "keys", "where", "match", "query", "criteria"}

// findsBy is what a step finds things by, as it is written, and whether that
// keeps it to who is asking.
func findsBy(st *wd.Step, reads bool) (by string, theirs bool) {
	var in map[string]any
	_ = json.Unmarshal(st.RawInput, &in)
	if fs, ok := in["filters"].([]any); ok {
		by := rawJSON(fs, in["key"])
		return by, slices.ContainsFunc(fs, keepsToAsker) || strings.Contains(rawJSON(in["key"]), whoAsks)
	}
	if st.Type == "http" {
		// Where it asks, and what it asks for; a body only when it reads.
		var c map[string]any
		_ = json.Unmarshal(st.RawConfig, &c)
		parts := []any{c["url"], c["query"], in["url"], in["query"]}
		if reads {
			parts = append(parts, c["body"], in)
		}
		by = rawJSON(parts...)
		return by, strings.Contains(by, whoAsks)
	}
	if reads {
		by = string(st.RawInput) + string(st.RawConfig)
		return by, strings.Contains(by, whoAsks)
	}
	if sql, ok := in["sql"].(string); ok {
		if !changesRows.MatchString(sql) {
			return "", false
		}
		by = string(st.RawInput)
		return by, strings.Contains(by, whoAsks)
	}
	var parts []any
	for _, k := range findKeys {
		parts = append(parts, in[k])
	}
	// Added, or changed when one like it is there already: by these columns.
	if on, ok := in["on_conflict"]; ok {
		rows, _ := in["rows"].([]any)
		for _, x := range append(rows, in["row"]) {
			row, _ := x.(map[string]any)
			for col, v := range row {
				if strings.Contains(rawJSON(on), col) {
					parts = append(parts, v)
				}
			}
		}
	}
	by = rawJSON(parts...)
	return by, strings.Contains(by, whoAsks)
}

// keepsToAsker reports whether a filter lets through only what is the
// asker's: it is for them, or every way through it is.
func keepsToAsker(f any) bool {
	m, _ := f.(map[string]any)
	if or, ok := m["any"].([]any); ok {
		return len(or) > 0 && !slices.ContainsFunc(or, func(x any) bool { return !keepsToAsker(x) })
	}
	switch m["op"] {
	case "eq", "in", "is":
		return strings.Contains(rawJSON(m["value"], m["values"]), whoAsks)
	}
	return false
}

func rawJSON(vs ...any) string {
	var b strings.Builder
	for _, v := range vs {
		if v != nil {
			raw, _ := json.Marshal(v)
			b.Write(raw)
			b.WriteByte(' ')
		}
	}
	return b.String()
}
