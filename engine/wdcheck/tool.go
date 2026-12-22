package wdcheck

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/expansion"
	"github.com/israel-duff/taskiem/engine/expr"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/moneyout"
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

// Children is how a step that runs another workflow is judged: the care
// of the steps of the version of workflow that would run (0: the one in
// use), or "" when it cannot be read. Such a step takes its child's care
// (security audit, finding ENG-4): a child that pays makes it step_up,
// and so does a child that cannot be read.
type Children func(workflow string, version int) string

// ToolCare works out a definition's care, its template steps expanded with
// find (a template step is judged by the steps it becomes) and its
// subflow steps judged by children (nil: none can be read). A customers'
// tool never answers without yes (made tools §11). No approval policy
// names a workflow's start, so none is read at start.
func ToolCare(doc []byte, reg connector.Lookup, find expansion.Templates, children Children) (Care, error) {
	def, err := expandedDef(doc, find)
	if err != nil {
		return Care{}, err
	}
	return careOf(def, reg, known(children)), nil
}

// StepsCare is the care of a definition's steps alone, tool or not: what
// a workflow another runs brings to it (Children).
func StepsCare(doc []byte, reg connector.Lookup, find expansion.Templates, children Children) (string, error) {
	return stepsCare(doc, reg, find, children, false)
}

// StepsCareForCustomers is StepsCare as a customers' tool reads a workflow
// it runs. That workflow is started on a stranger's word and must only
// read, so a step is not taken at its own word that it reads
// (saysItReads): it counts as a write, and the care is at least yes.
// children must read the workflows it runs in turn the same way.
func StepsCareForCustomers(doc []byte, reg connector.Lookup, find expansion.Templates, children Children) (string, error) {
	return stepsCare(doc, reg, find, children, true)
}

func stepsCare(doc []byte, reg connector.Lookup, find expansion.Templates, children Children, customers bool) (string, error) {
	def, err := expandedDef(doc, find)
	if err != nil {
		return "", err
	}
	level := CareAnswers
	children = known(children)
	def.Walk(func(st *wd.Step) {
		c := stepCare(st, reg, children)
		if customers && c == CareAnswers && saysItReads(st, reg) {
			c = CareYes
		}
		switch {
		case c == CareStepUp:
			level = CareStepUp
		case c == CareYes && level == CareAnswers:
			level = CareYes
		}
	})
	return level, nil
}

// saysItReads reports whether a step that counts as a read does so on
// its own word alone, with nothing of Taskiem's to hold it to that:
//
//   - an action of a connector Taskiem did not make (a business's own
//     x_, a publisher's p_). Its manifest gives each action its class,
//     and an action is code, with no request Taskiem can read a method
//     from, so one marked read may write. The money rules distrust such
//     a connector the same way (engine/moneyout);
//
//   - a container step, whose class is the step's own.
//
//   - a capability step that one of those connectors could provide. A
//     capability step names no connector: at the run it is whichever of
//     the environment's connections declares the capability
//     (engine/expansion), and a business's own connector may declare
//     one. The step is then that connector's code under another name.
//     reg is the business's connectors (its own and those it installed
//     with Taskiem's), so the step reads only while every connector in
//     it that declares the capability is Taskiem's. A connector added
//     later is seen when the run starts the workflow, where this is
//     asked again (runtime.Store.CustomersChild).
//
// An http step is read by its method (GET or HEAD), which the schema
// does not let it overrule, so it is taken as it is.
func saysItReads(st *wd.Step, reg connector.Lookup) bool {
	switch st.Type {
	case "connector":
		return !connector.BuiltIn(st.Connector)
	case "capability":
		for _, k := range reg.List() {
			if connector.BuiltIn(k.Manifest.ID) {
				continue
			}
			if _, ok := k.Manifest.Capabilities[st.Uses]; ok || (wd.IsWait(st.Uses) && expansion.CanWait(k.Manifest, st.Uses)) {
				return true
			}
		}
		return false
	case "container":
		return true
	}
	return false
}

// known is children, or a reader that can read none.
func known(children Children) Children {
	if children == nil {
		return func(string, int) string { return "" }
	}
	return children
}

func careOf(def *wd.Definition, reg connector.Lookup, children Children) Care {
	c := Care{Level: CareAnswers}
	def.Walk(func(st *wd.Step) {
		switch stepCare(st, reg, children) {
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
		c.If, c.Otherwise = guardedYes(def, reg, children)
	}
	return c
}

// guardedYes are the conditions of the steps that make a members' tool
// ask yes, when each such step is a top-level one whose `when` reads only
// what the tool was asked (trigger.body): then a call for which none holds
// runs nothing that writes, and answers at once. Nil when any step asks
// yes unconditionally (or inside another step, whose own condition is not
// read here), or on a condition that reads anything else of the trigger:
// For knows only what was asked, and the run's trigger has more (the
// tool, the channel), so such a condition could be false here and true in
// the run (finding ENG-4).
func guardedYes(def *wd.Definition, reg connector.Lookup, children Children) ([]string, string) {
	top := map[*wd.Step]bool{}
	for _, st := range def.Steps {
		top[st] = true
	}
	var conds []string
	ok := true
	def.Walk(func(st *wd.Step) {
		if !ok || stepCare(st, reg, children) == CareAnswers {
			return
		}
		if !top[st] || st.When == "" {
			ok = false
			return
		}
		refs, err := triggerOnly.References(st.When)
		if err != nil || len(refs.Roots) == 0 || !readsOnlyBody(st.When) {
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

// readsOnlyBody reports whether every use of trigger in a condition is
// trigger.body: read from its text with string literals taken out, so a
// doubt (trigger alone, trigger["body"], another field) is not accepted.
func readsOnlyBody(cond string) bool {
	var b strings.Builder
	var quote byte
	for i := 0; i < len(cond); i++ {
		c := cond[i]
		switch {
		case quote != 0:
			if c == '\\' {
				i++
			} else if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
			b.WriteByte(' ')
		default:
			b.WriteByte(c)
		}
	}
	if quote != 0 {
		return false
	}
	text := b.String()
	ident := func(c byte) bool {
		return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
	}
	const word, body = "trigger", ".body"
	for from := 0; ; {
		i := strings.Index(text[from:], word)
		if i < 0 {
			return true
		}
		i += from
		from = i + len(word)
		if i > 0 && (ident(text[i-1]) || text[i-1] == '.') {
			continue // another name, or a field called trigger
		}
		rest := text[from:]
		if len(rest) > 0 && ident(rest[0]) {
			continue // another name
		}
		if !strings.HasPrefix(rest, body) || len(rest) > len(body) && ident(rest[len(body)]) {
			return false
		}
	}
}

// stepCare is one step's part in care. A step that reaches outside and
// only reads answers at once: a connector action of class read, an http
// GET or HEAD, a container marked read, an ai step. A step that writes,
// asks a person (a form, an approval), waits (for time, a signal or a
// call back), or runs code (its host functions cannot be checked, so it
// counts as a write) asks yes. One that moves money asks step-up: what
// the worker's own guard holds to an approval (engine/moneyout), so the
// check and the run agree. A step that starts another workflow takes that
// workflow's care, never less than yes; with children nil (the platform
// rules, which have no way to read one) it asks yes. A step whose kind is
// not known counts as a write.
func stepCare(st *wd.Step, reg connector.Lookup, children Children) string {
	switch st.Type {
	case "branch", "parallel", "foreach", "transform", "ai":
		return CareAnswers
	case "subflow":
		if children == nil {
			return CareYes
		}
		level := ""
		if st.Subflow != nil {
			level = children(st.Subflow.Workflow, st.Subflow.Version)
		}
		if level == CareAnswers || level == CareYes {
			return CareYes
		}
		return CareStepUp
	case "connector", "capability", "http", "container":
		if st.Type == "connector" && spendsMoney[st.Connector+"/"+st.Action] || moneyout.Step(st, reg) {
			return CareStepUp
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
// and a step that moves money in a tool for customers or linked
// businesses. def is the definition with its templates expanded.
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
			path := "/steps/" + st.ID
			if st.Origin != nil {
				top, _, _ := strings.Cut(st.Origin.Step, "__")
				path = "/steps/" + top
			}
			switch {
			case stepCare(st, reg, nil) == CareStepUp:
				out = append(out, pr(path, "this step moves money, and only a member, with a passkey, may start a run that pays: a tool for customers cannot have it"))
			case st.Type == "http" && templates.StepEffect(st, reg) != templates.EffectRead && carriesSecret(st):
				// A request that writes with a secret can be a payment by
				// another name (finding ENG-4).
				out = append(out, pr(path, "this step sends a request that writes with one of the business's secrets, which can be a payment: a tool for customers cannot have it"))
			}
		})
	}
	return out
}

// carriesSecret reports whether an http step is sent with something the
// business keeps secret: a secret read in its request, or a connection.
func carriesSecret(st *wd.Step) bool {
	if st.Connection != "" {
		return true
	}
	raw, err := json.Marshal(st.HTTP)
	return err != nil || strings.Contains(string(raw), "secrets")
}

// extraReserved are English words Taskiem's chat reads in its own code,
// before or beside the reader's word lists (the money, stock, order and
// saving commands, tools and help): a tool may not take them either.
var extraReserved = []string{
	"tools", "tool", "help", "menu", "run", "yes", "no", "cancel", "stop", "status", "approvals", "approve", "reject",
	"pay", "paid", "transfer", "send", "invoice", "invoices", "bill", "bills", "balance", "receipt", "refund", "owes", "owe",
	"spent", "spend", "expense", "expenses", "cash", "sold", "sell", "sale", "sales", "received", "receive",
	"count", "stock", "take", "order", "orders", "customer", "customers", "product", "products", "price", "prices",
	"save", "saved", "remind", "reminder", "done", "can", "add", "invite", "link", "sign", "pin", "switch", "language",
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
