package wdcheck_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/expansion"
	"github.com/israel-duff/taskiem/engine/wdcheck"
	"github.com/israel-duff/taskiem/templates"
)

// toolDoc is a manual workflow with steps, outputs and a tool block.
func toolDoc(tool, steps, extra string) []byte {
	if extra != "" {
		extra = "," + extra
	}
	return []byte(`{"schema":"wd/v1","id":"wf_t","version":1,"name":"T","trigger":{"type":"manual"},
		"inputs":{"schema":{"type":"object","properties":{"who":{"type":"string"}}}},
		"tool":` + tool + `,"steps":` + steps + extra + `}`)
}

const (
	readStep  = `[{"id":"look","type":"http","config":{"method":"GET","url":"https://api.example.com/x"}}]`
	tellStep  = `[{"id":"tell","type":"connector","connector":"notify@1","action":"tell","input":{"message":"Hello"}}]`
	payStep   = `[{"id":"pay","type":"capability","uses":"pay_bank","connection":"rail","input":{"amount_kobo":100,"bank_code":"058","account_number":"0123456789","account_name":"Ada","narration":"Fuel"}}]`
	codeStep  = `[{"id":"calc","type":"code","config":{"language":"javascript","source":"export default function (i) { return {} }"}}]`
	longTool  = `{"name":"Leave left","command":"leave-left","about":"Days of leave left","answer":{"type":"text","text":"=outputs.x","full":{"title":"All","sections":[{"type":"text","text":"=outputs.x"}]}}}`
	plainTool = `{"name":"Leave left","command":"leave-left","about":"Days of leave left"}`
)

// The rules that need the platform (made tools §12): Taskiem's own words
// are refused, and a tool for customers may not pay.
func TestToolPlatformRules(t *testing.T) {
	reg := registry(t)
	for name, c := range map[string]struct {
		doc        []byte
		path, want string
	}{
		"a tool":                  {doc: toolDoc(plainTool, readStep, "")},
		"a reserved command":      {doc: toolDoc(`{"name":"I","command":"invoice","about":"x"}`, readStep, ""), path: "/tool/command", want: "Taskiem's own commands"},
		"run is reserved":         {doc: toolDoc(`{"name":"R","command":"run","about":"x"}`, readStep, ""), path: "/tool/command", want: "Taskiem's own commands"},
		"a phrase like a command": {doc: toolDoc(`{"name":"L","command":"leave-left","about":"x","says":["days left","run leave"]}`, readStep, ""), path: "/tool/says/1", want: "starts like one of Taskiem's own commands"},
		"customers may not pay": {doc: toolDoc(`{"name":"P","command":"refund-me","about":"x","for":"customers"}`, payStep, ""),
			path: "/steps/pay", want: "moves money"},
		"a longer answer of one that reads": {doc: toolDoc(longTool, readStep, `"outputs":[{"name":"x","type":"string","title":"X","description":"X","value":"=steps.look.output.x"}]`)},
		"a longer answer of one that tells": {doc: toolDoc(longTool, tellStep, `"outputs":[{"name":"x","type":"string","title":"X","description":"X","value":"=steps.tell.output.x"}]`),
			path: "/tool/answer/full", want: "only for a workflow that looks things up"},
	} {
		probs := wdcheck.Check(c.doc, reg)
		if c.want == "" {
			if len(probs) > 0 {
				t.Errorf("%s: %v", name, probs)
			}
			continue
		}
		if !slices.ContainsFunc(probs, func(p wdcheck.Problem) bool { return p.Path == c.path && strings.Contains(p.Message, c.want) }) {
			t.Errorf("%s: %v, want %s: %q", name, probs, c.path, c.want)
		}
	}
}

// Care is worked out from the steps, never declared (made tools §8).
func TestToolCare(t *testing.T) {
	reg := registry(t)
	find := expansion.Library(templates.Default())
	for name, c := range map[string]struct {
		doc     []byte
		level   string
		because []string
	}{
		"only reads: answers at once": {toolDoc(plainTool, readStep, ""), wdcheck.CareAnswers, nil},
		"tells someone: yes":          {toolDoc(plainTool, tellStep, ""), wdcheck.CareYes, []string{"tell"}},
		"code cannot be checked: yes": {toolDoc(plainTool, codeStep, ""), wdcheck.CareYes, []string{"calc"}},
		"pays: step-up":               {toolDoc(plainTool, payStep, ""), wdcheck.CareStepUp, []string{"pay"}},
		"a read inside a branch":      {toolDoc(plainTool, `[{"id":"b","type":"branch","config":{"paths":[{"name":"yes","when":"=true","steps":`+readStep+`}]}}]`, ""), wdcheck.CareAnswers, nil},
		"customers always say yes":    {toolDoc(`{"name":"L","command":"leave-left","about":"x","for":"customers"}`, readStep, ""), wdcheck.CareYes, nil},
		"a form asks a person: yes": {toolDoc(plainTool, `[{"id":"ask","type":"form","config":{"title":"Why?","schema":{"type":"object","properties":{"why":{"type":"string"}}},"to":{"email":"a@b.test"}}}]`, ""),
			wdcheck.CareYes, []string{"ask"}},
	} {
		got, err := wdcheck.ToolCare(c.doc, reg, find)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got.Level != c.level || !slices.Equal(got.Because, c.because) {
			t.Errorf("%s: %+v, want %s %v", name, got, c.level, c.because)
		}
	}
}

func TestReservedWords(t *testing.T) {
	for _, w := range []string{"invoice", "run", "yes", "help", "tools", "pay", "approvals", "every", "daily", "when", "debtors", "handover"} {
		if !wdcheck.ReservedCommand(w) {
			t.Errorf("%q not reserved", w)
		}
	}
	for _, w := range []string{"leave-left", "fuel", "restart"} {
		if wdcheck.ReservedCommand(w) {
			t.Errorf("%q reserved", w)
		}
	}
	if wdcheck.ReservedPhrase("days left") || !wdcheck.ReservedPhrase("run payroll") {
		t.Error("phrases")
	}
}

// Nobody finds another person's row by typing their number, to read it or to
// change it; what finds the row must say who is asking.
func TestTypedLookups(t *testing.T) {
	reg := registry(t)
	table := func(action, in string) string {
		return `[{"id":"s","type":"connector","connector":"xenibase@1","action":"` + action + `","connection":"data_tables","input":{"table":"bookings",` + in + `}}]`
	}
	const (
		typed = `{"column":"phone","op":"eq","value":"=trigger.body.phone"}`
		mine  = `{"column":"customer","op":"eq","value":"=trigger.customer.id"}`
	)
	for name, c := range map[string]struct {
		steps string
		bad   bool
	}{
		"reads by a typed number":               {table("read_rows", `"filters":[`+typed+`]`), true},
		"reads, and says who is asking":         {table("read_rows", `"filters":[`+typed+`,`+mine+`]`), false},
		"cancels by a typed number":             {table("update_rows", `"filters":[`+typed+`],"set":{"status":"Cancelled"}`), true},
		"who is asking only in what is written": {table("update_rows", `"filters":[`+typed+`],"set":{"by":"=trigger.customer.id"}`), true},
		"theirs, or whoever's number it is":     {table("update_rows", `"filters":[{"any":[`+typed+`,`+mine+`]}],"set":{"status":"x"}`), true},
		"everyone's but theirs":                 {table("read_rows", `"filters":[`+typed+`,{"column":"customer","op":"neq","value":"=trigger.customer.id"}]`), true},
		"changes theirs":                        {table("update_rows", `"filters":[`+typed+`,`+mine+`],"set":{"status":"x"}`), false},
		"deletes by a typed number":             {table("delete_rows", `"key":{"phone":"=trigger.body.phone"}`), true},
		"deletes by its own number":             {table("delete_rows", `"key":{"ref":"=trigger.body.ref"}`), false},
		"keeps a typed number in a new row":     {table("insert_rows", `"row":{"phone":"=trigger.body.phone"}`), false},
		"adds over the row with a typed number": {table("upsert_rows", `"row":{"phone":"=trigger.body.phone","x":1},"on_conflict":["phone"]`), true},
		"adds over their own":                   {table("upsert_rows", `"row":{"phone":"=trigger.body.phone","customer":"=trigger.customer.id"},"on_conflict":["customer"]`), false},
		"changes by http":                       {`[{"id":"s","type":"http","config":{"method":"DELETE","class":"idempotent_write","url":"='https://x.example/people/' + trigger.body.phone"}}]`, true},
		"changes by SQL":                        {`[{"id":"s","type":"connector","connector":"postgres@1","action":"execute","input":{"sql":"UPDATE m SET x = 1 WHERE phone = $1","params":["=trigger.body.phone"]}}]`, true},
		"adds by SQL":                           {`[{"id":"s","type":"connector","connector":"postgres@1","action":"execute","input":{"sql":"INSERT INTO m (phone) VALUES ($1)","params":["=trigger.body.phone"]}}]`, false},
	} {
		_, got, _, err := wdcheck.AppFit(toolDoc(`{"name":"L","command":"look-up","about":"x","for":"customers"}`, c.steps, ""), reg, expansion.Library(templates.Default()))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if (len(got) > 0) != c.bad {
			t.Errorf("%s: %+v", name, got)
		}
	}
}
